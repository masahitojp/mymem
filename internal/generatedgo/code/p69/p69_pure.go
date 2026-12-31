package p69

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p68"
	"sync/atomic"
	p "unsafe"
)

func Fn18754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g0, c, dF, dG, dH, g1, g2, g3, dI, g4, g5, g6, g7, g8, g9, ar i
	var ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, dJ, hn, ho i
	var hp, dK, hq, hr, hs, ht, hu, hv, as, hw, hx, dL, dM, at, au, av i
	var dN, hy, ac, aw, dO, N, ax, ay, az, aA, dP, hz, aB, aC, r, hA i
	var dQ, dR, aD, aE, aF, dS, hB, ad, aG, dT, O, aH, aI, aJ, aK, dU i
	var hC, aL, aM, s, dV, hD, hE, dW, hF, hG, hH, P, hI, hJ, hK, hL i
	var hM, dX, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, dY, hZ i
	var h0, h1, h2, dZ, h3, h4, h5, h6, aN, h7, d0, h8, h9, d1, ia, ib i
	var ic, aO, id, ie, ig, ih, ii, ij, ik, il, im, in, io, d2, ip, iq i
	var ir, is, d3, it, iu, iv, iw, aP, ix, d4, iy, iz, iA, iB, iC, iD i
	var aQ, iE, iF, d5, d6, aR, aS, aT, d7, iG, ae, aU, d8, Q, aV, aW i
	var aX, aY, d9, iH, aZ, a0, t, iI, ea, eb, a1, a2, a3, ec, iJ, af i
	var a4, ed, R, a5, a6, a7, a8, ee, iK, a9, ba, w, iL, ef, S, bb i
	var bc, bd, be, eg, iM, bf, bg, G, eh, T, bh, bi, bj, bk, ei, iN i
	var bl, bm, x, iO, iP, iQ, iR, iS, bn, iT, iU, ej, ek, bo, bp, bq i
	var el, em, ag, br, en, U, bs, bt, bu, bv, eo, ep, bw, bx, y, iV i
	var eq, er, by, bz, bA, es, et, ah, bB, eu, V, bC, bD, bE, bF, ev i
	var ew, bG, bH, z, iW, ex, W, bI, bJ, bK, bL, ey, ez, bM, bN, H i
	var eA, X, bO, bP, bQ, bR, eB, eC, bS, bT, A, eD, iX, iY, f, iZ i
	var i0, i1, bU, i2, i3, eE, i4, bV, bW, bX, bY, eF, eG, i5, bZ, ai i
	var b0, i6, i7, i8, i9, aj, eH, ja, eI, jb, jc, jd, b1, eJ, b2, b3 i
	var b4, b5, eK, eL, je, b6, b7, b8, jf, jg, b9, eM, C, eN, eO, eP i
	var jh, ji, eQ, ca, eR, cb, cc, cd, ce, eS, eT, jj, cf, cg, ch, jk i
	var jl, ci, eU, o, eV, eW, eX, jm, jn, eY, cj, eZ, jo, jp, jq, ck i
	var e0, jr, js, jt, ju, jv, jw, jx, e1, e2, e3, e4, e5, e6, jy, jz i
	var jA, e7, e8, e9, fa, fb, fc, jB, jC, jD, jE, jF, fd, fe, cl, cm i
	var cn, ff, fg, jG, ak, co, cp, Y, cq, cr, cs, ct, fh, fi, jH, cu i
	var cv, E, jI, fj, jJ, al, fk, jK, fl, jL, cw, jM, am, fm, jN, fn i
	var K, fo, jO, jP, fp, an, cx, cy, cz, cA, fq, fr, jQ, cB, cC, L i
	var fs, ao, cD, cE, cF, cG, ft, fu, jR, cH, cI, F, fv, jS, fw, jT i
	var fx, jU, fy, jV, fz, jW, fA, jX, jY, fB, jZ, j0, fC, j1, e i
	var j2, j3, j4, j5, j6, j7, fD, j8, cJ, j9, ka, kb, fE, fF, cK, fG d
	var fH, fI, kc, kd, ke, fJ, fK, fL, kf, fM, cL, kg, fN, fO, cM, kh d
	var ki, fP, fQ, q, fR, kj, cN, kk, kl, km, fS, fT, cO, fU, fV, fW d
	var kn, ko, kp, fX, fY, fZ, kq, f0, cP, kr, f1, f2, cQ, f3, ks, kt d
	var ku, cR, f4, f5, kv, kw, kx, f6, cS, g, ky, f7, kz, kA, kB, cT d
	var kC, kD, kE, kF, kG, f8, cU, f9, cV, ga, kH, gb, gc, kI, kJ, kK d
	var kL, kM, gd, kN, kO, ge, gf, kP, gg, cW, kQ, gh, gi, cX, kR, cY d
	var kS, kT, gj, kU, kV, kW, kX, kY, cZ, gk, kZ, k0, gl, k1, k2, k3 d
	var k4, k5, gm, c0, h, gn, k6, c1, k7, k8, gp, k9, gq, la, c2, gr d
	var lb, Z, c3, gs, lc, gt, ap, k, gu, ld, c4, le, lf, lg, gv, gw d
	var c5, lh, gx, gy, li, gz, lj, gA, c6, lk, c7, ll, gB, lm, c8, gC d
	var gD, ln, aq, gE, gF, lo, gG, c9, l, lp, lq, gH, gI, lr, ls, gJ d
	var gK, n d
	var lt, lu, lv, da, db, dc, dd, gL, gM, lw, de, df, dg, dh, gN, gO j
	var lx, ly, lz, lA, lB, lC, lD, di, dj, dk, dl, gP, gQ, lE, dm, dn j
	var do, dp, gR, gS, lF, dq, dr, lG, lH, ds, dt, lI, lJ, lK, lL, lM j
	var du, gT, lN, gU, gV, dv, gW, lO, gX, aa, dw, gY, lP, gZ, ab, dx j
	var dy, dz, dA, lQ, lR, lS, lT, dB, dC, lU, lV, dD, dE, lW, lX, lY j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = hy, hz, hB, hC, iG, iH, iJ, iK, iM, iN, jG, jH, jQ, jR
	g0 = m.G0
	c = g0 - 832
	m.G0 = c
	dF = 1
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	switch dG + -1 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	case 4:
		goto O
	case 5, 6, 7:
		goto P
	case 8:
		goto Q
	case 9:
		goto R
	default:
		e = dF
	}
a:
	m.G0 = c + 832
	return e
n:
	j0 = i(*B(p.Add(a, v(u(c))+64)))
	if j0 != 1 {
		e = ar
		goto a
	}
	fC = 0
	*I(p.Add(a, v(u(c))+60)) = fC
	*B(p.Add(a, v(u(c))+64)) = b(fC)
	j1 = *I(p.Add(a, v(u(c))+48))
	Fn9058(m, j1)
	a = m.M
	e = ar
	goto a
c:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = n
	jY = i(*B(p.Add(a, v(u(c))+40)))
	if jY != 1 {
		goto n
	}
	fB = 0
	*I(p.Add(a, v(u(c))+36)) = fB
	*B(p.Add(a, v(u(c))+40)) = b(fB)
	jZ = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, jZ)
	a = m.M
	goto n
o:
	e = 0
	goto a
v:
	fA = c + 24
	jX = *I(p.Add(a, v(u(l0))+36))
	switch jX {
	case 0:
		goto S
	case 1:
		goto T
	default:
		gJ = d(0)
	}
U:
	gK = gJ
V:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = gK
	goto o
W:
	*J(p.Add(a, v(u(c))+24)) = base.I64_extend_i32_u(hV)
	fy = 1
	jV = i(*B(p.Add(a, v(u(c))+64)))
	if jV != fy {
		goto X
	}
	fz = 0
	*I(p.Add(a, v(u(c))+60)) = fz
	*B(p.Add(a, v(u(c))+64)) = b(fz)
	jW = *I(p.Add(a, v(u(c))+48))
	Fn9058(m, jW)
	a = m.M
X:
	if l2 != 0 {
		e = fy
		goto a
	}
	goto v
w:
	fx = c + 24
	jU = *I(p.Add(a, v(u(l0))+36))
	switch jU {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
		gH = d(0)
	}
aa:
	gI = gH
ab:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = gI
	goto o
ac:
	*J(p.Add(a, v(u(c))+24)) = lA
	fv = 1
	jS = i(*B(p.Add(a, v(u(c))+64)))
	if jS != fv {
		goto ad
	}
	fw = 0
	*I(p.Add(a, v(u(c))+60)) = fw
	*B(p.Add(a, v(u(c))+64)) = b(fw)
	jT = *I(p.Add(a, v(u(c))+48))
	Fn9058(m, jT)
	a = m.M
ad:
	if l2 != 0 {
		e = fv
		goto a
	}
	goto w
P:
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 98, 1))))
	if 19 < u(cj) {
		goto x
	}
	eZ = i(1) << (uint(cj) % 32)
	if eZ&397440 != 0 {
		goto ae
	}
	if eZ&17408 != 0 {
		goto af
	}
	if i(1)<<(uint(cj)%32)&526336 == 0 {
		goto x
	}
	jo = *I(p.Add(a, u(l1)))
	jp = *I(p.Add(a, base.MemoryEA(m, v(u(jo)), 140, 4)))
	du = m.T0[jp].(func(*base.Module, i) j)(m, l1)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = 2
	*I(p.Add(a, v(u(c))+56)) = 0
	*J(p.Add(a, v(u(c))+48)) = 0
	gT = 63
	lN = j(v(du) >> (uint(gT) % 64))
	*B(p.Add(a, v(u(c))+76)) = b(lN)
	gU = du >> (uint(gT) % 64)
	gV = du ^ gU - gU
	*I(p.Add(a, v(u(c))+72)) = base.I32_wrap_i64(gV) & 16777215
	ck = base.I32_wrap_i64(j(v(gV) >> 24))
	e0 = 63
	*I(p.Add(a, v(u(c))+68)) = ck & e0
	*I(p.Add(a, v(u(c))+64)) = i(u(ck)>>6) & e0
	*I(p.Add(a, v(u(c))+60)) = i(u(ck)>>12) & 1023
j:
	jB = *I(p.Add(a, u(l1)))
	jC = *I(p.Add(a, base.MemoryEA(m, v(u(jB)), 244, 4)))
	jD = m.T0[jC].(func(*base.Module, i) i)(m, l1)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto b
	}
	if jD != 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	default:
		l = d(1)
	}
d:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = l
	goto o
O:
	eD = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = eD
	*I(p.Add(a, v(u(c))+56)) = 9
	*B(p.Add(a, v(u(c))+60)) = b(eD)
	*J(p.Add(a, v(u(c))+48)) = 1
	*I(p.Add(a, v(u(c))+64)) = c + 68
	iX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	iY = *I(p.Add(a, base.MemoryEA(m, v(u(iX)), 152, 4)))
	f = m.T0[iY].(func(*base.Module, i, i) i)(m, l1, c+48)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto b
	}
	i0 = *I(p.Add(a, u(l1)))
	i1 = *I(p.Add(a, base.MemoryEA(m, v(u(i0)), 244, 4)))
	bU = m.T0[i1].(func(*base.Module, i) i)(m, l1)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto b
	}
	if bU != 0 {
		e = bU
		goto a
	}
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	default:
		k = d(1)
	}
e:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = k
	e = bU
	goto a
N:
	iO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	iP = *I(p.Add(a, base.MemoryEA(m, v(u(iO)), 128, 4)))
	ky = m.T0[iP].(func(*base.Module, i) d)(m, l1)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto b
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = ky
	iR = *I(p.Add(a, u(l1)))
	iS = *I(p.Add(a, base.MemoryEA(m, v(u(iR)), 244, 4)))
	bn = m.T0[iS].(func(*base.Module, i) i)(m, l1)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto b
	}
	if bn != 0 {
		e = bn
		goto a
	}
	switch l2 {
	case 0:
		goto am
	case 1:
		goto an
	case 2:
		goto ao
	default:
		h = d(1)
	}
f:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = h
	e = bn
	goto a
M:
	iz = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	iA = *I(p.Add(a, base.MemoryEA(m, v(u(iz)), 132, 4)))
	lD = m.T0[iA].(func(*base.Module, i) j)(m, l1)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = lD
	iC = *I(p.Add(a, u(l1)))
	iD = *I(p.Add(a, base.MemoryEA(m, v(u(iC)), 244, 4)))
	aQ = m.T0[iD].(func(*base.Module, i) i)(m, l1)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto b
	}
	if aQ != 0 {
		e = aQ
		goto a
	}
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	default:
		g = d(1)
	}
g:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = g
	e = aQ
	goto a
R:
	h9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 98, 1))))
	if h9 != 15 {
		goto as
	}
	d1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))) = b(d1)
	*I(p.Add(a, v(u(c))+60)) = 766
	*I(p.Add(a, v(u(c))+52)) = d1
	ia = *I(p.Add(a, v(u(l1))+44))
	*I(p.Add(a, v(u(c))+56)) = ia
	*I(p.Add(a, v(u(c))+48)) = c + 65
	ib = *I(p.Add(a, u(l1)))
	ic = *I(p.Add(a, base.MemoryEA(m, v(u(ib)), 144, 4)))
	aO = m.T0[ic].(func(*base.Module, i, i) i)(m, l1, c+48)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto q
	}
	ie = *I(p.Add(a, u(l1)))
	ig = *I(p.Add(a, base.MemoryEA(m, v(u(ie)), 244, 4)))
	ih = m.T0[ig].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto q
	}
	if ih != 0 {
		goto at
	}
	ij = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	ik = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	il = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 8, 4)))
	lA = Fn27602(m, l3, ij, ik, il, c+16, c+12, c+23)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto q
	}
	goto ac
Q:
	hE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 98, 1))))
	if hE != 15 {
		goto au
	}
	dW = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))) = b(dW)
	*I(p.Add(a, v(u(c))+60)) = 766
	*I(p.Add(a, v(u(c))+52)) = dW
	hF = *I(p.Add(a, v(u(l1))+44))
	*I(p.Add(a, v(u(c))+56)) = hF
	*I(p.Add(a, v(u(c))+48)) = c + 65
	hG = *I(p.Add(a, u(l1)))
	hH = *I(p.Add(a, base.MemoryEA(m, v(u(hG)), 144, 4)))
	P = m.T0[hH].(func(*base.Module, i, i) i)(m, l1, c+48)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto k
	}
	hJ = *I(p.Add(a, u(l1)))
	hK = *I(p.Add(a, base.MemoryEA(m, v(u(hJ)), 244, 4)))
	hL = m.T0[hK].(func(*base.Module, i) i)(m, l1)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto k
	}
	if hL != 0 {
		goto av
	}
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	hN = *I(p.Add(a, u(P)))
	hO = *I(p.Add(a, v(u(P))+4))
	hP = *I(p.Add(a, base.MemoryEA(m, v(u(dX)), 108, 4)))
	hQ = *I(p.Add(a, base.MemoryEA(m, v(u(hP)), 24, 4)))
	hR = m.T0[hQ].(func(*base.Module, i, i, i) i)(m, dX, hN, hO)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto k
	}
	hT = *I(p.Add(a, u(P)))
	hU = *I(p.Add(a, v(u(P))+8))
	hV = Fn27604(m, l3, hT, hR, hU)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto k
	}
	goto W
L:
	hr = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	hs = *I(p.Add(a, base.MemoryEA(m, v(u(hr)), 132, 4)))
	lv = m.T0[hs].(func(*base.Module, i) j)(m, l1)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = lv
	hu = *I(p.Add(a, u(l1)))
	hv = *I(p.Add(a, base.MemoryEA(m, v(u(hu)), 244, 4)))
	as = m.T0[hv].(func(*base.Module, i) i)(m, l1)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto b
	}
	if as != 0 {
		e = as
		goto a
	}
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	default:
		q = d(1)
	}
h:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = q
	e = as
	goto a
K:
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	g1 = *I(p.Add(a, base.MemoryEA(m, v(u(dH)), 0, 4)))
	g2 = *I(p.Add(a, v(u(l0))+24))
	g3 = *I(p.Add(a, base.MemoryEA(m, v(u(g2)), 0, 4)))
	if g1 != g3 {
		e = dF
		goto a
	}
	dI = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))) = b(dI)
	*I(p.Add(a, v(u(c))+60)) = 766
	*I(p.Add(a, v(u(c))+56)) = dH
	*I(p.Add(a, v(u(c))+52)) = dI
	*I(p.Add(a, v(u(c))+48)) = c + 65
	g4 = *I(p.Add(a, u(l1)))
	g5 = *I(p.Add(a, base.MemoryEA(m, v(u(g4)), 144, 4)))
	g6 = m.T0[g5].(func(*base.Module, i, i) i)(m, l1, c+48)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto l
	}
	g8 = *I(p.Add(a, u(l1)))
	g9 = *I(p.Add(a, base.MemoryEA(m, v(u(g8)), 244, 4)))
	ar = m.T0[g9].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto l
	}
	if ar != 0 {
		goto n
	}
	Fn28772(m, c+24, g6, 0, 42)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	default:
		n = d(1)
		goto c
	}
l:
	ho = i(m.ExcTag)
	lu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	hp = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))))
	if hp != 1 {
		goto aC
	}
	dK = 0
	*I(p.Add(a, v(u(c))+60)) = dK
	*B(p.Add(a, v(u(c))+64)) = b(dK)
	hq = *I(p.Add(a, v(u(c))+48))
	Fn9058(m, hq)
	a = m.M
aC:
	{
		m.ExcTag = u(ho)
		m.ExcVals[0] = v(lu)
		m.ExcPending = 1
	}
b:
	return 0
i:
	hl = i(m.ExcTag)
	lt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	hm = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if hm != 1 {
		goto aD
	}
	dJ = 0
	*I(p.Add(a, v(u(c))+36)) = dJ
	*B(p.Add(a, v(u(c))+40)) = b(dJ)
	hn = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, hn)
	a = m.M
	*J(p.Add(a, v(u(c))+24)) = 0
aD:
	{
		m.ExcTag = u(hl)
		m.ExcVals[0] = v(lt)
		m.ExcPending = 1
	}
	goto l
az:
	hi = *I(p.Add(a, v(u(l0))+36))
	switch hi {
	case 0:
		goto aE
	case 1:
		goto aF
	default:
		n = d(0)
		goto c
	}
aA:
	hf = *I(p.Add(a, v(u(l0))+36))
	switch hf {
	case 0:
		goto aG
	case 1:
		goto aH
	default:
		n = d(0)
		goto c
	}
aB:
	hc = *I(p.Add(a, v(u(l0))+36))
	switch hc {
	case 0:
	case 1:
		goto aI
	default:
		n = d(0)
		goto c
	}
	j3 = Fn18953(m, l0, c+24)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto i
	}
	n = j3
	goto c
aI:
	j2 = Fn18827(m, l0, c+24)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto i
	}
	n = j2
	goto c
aG:
	j5 = Fn18954(m, l0, c+24)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto i
	}
	n = j5
	goto c
aH:
	j4 = Fn18828(m, l0, c+24)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto i
	}
	n = j4
	goto c
aE:
	j7 = Fn18952(m, l0, c+24)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto i
	}
	n = j7
	goto c
aF:
	j6 = Fn18826(m, l0, c+24)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto i
	}
	n = j6
	goto c
aw:
	dV = c + 48
	hD = *I(p.Add(a, v(u(l0))+36))
	switch hD {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
		fP = d(0)
	}
aL:
	fQ = fP
aM:
	q = fQ
	goto h
ax:
	hA = *I(p.Add(a, v(u(l0))+36))
	switch hA {
	case 0:
		goto aN
	case 1:
		goto aO
	default:
		q = d(0)
		goto h
	}
ay:
	hx = *I(p.Add(a, v(u(l0))+36))
	switch hx {
	case 0:
	case 1:
		goto aP
	default:
		q = d(0)
		goto h
	}
	dO = c + 48
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if ax == 0 {
		r = N
		goto aQ
	}
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(dO)), 0, 8)))
	ay = ax
	az = N
aR:
	aA = i(u(ay) >> 1)
	dP = az + aA<<5
	dd = *J(p.Add(a, base.MemoryEA(m, v(u(dP)), 8, 8)))
	hz = base.B2i32(dd < dc)
	if dd < dc {
		goto aS
	}
	aB = az
aT:
	if dd < dc {
		goto aU
	}
	aC = aA
aV:
	if aC != 0 {
		ay = aC
		az = aB
		goto aR
	}
	r = aB
aQ:
	if r != N+ax<<5 {
		goto aW
	}
	j9 = *D(p.Add(a, v(u(l0))+16))
	fI = base.F64_sub(d(1), j9)
aX:
	q = fI
	goto h
aP:
	fD = d(0)
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if dL == 0 {
		cJ = fD
		goto y
	}
	da = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	dM = *I(p.Add(a, v(u(l0))+76))
	at = dM
	au = dL
aY:
	av = i(u(au) >> 1)
	dN = at + av<<4
	db = *J(p.Add(a, base.MemoryEA(m, v(u(dN)), 0, 8)))
	hy = base.B2i32(db < da)
	if db < da {
		goto aZ
	}
	ac = at
a0:
	if db < da {
		goto a1
	}
	aw = av
a2:
	if aw != 0 {
		at = ac
		au = aw
		goto aY
	}
	if ac == dM {
		cJ = fD
		goto y
	}
	j8 = *D(p.Add(a, base.MemoryEA(m, v(u(ac+-8)), 0, 8)))
	cJ = j8
y:
	q = cJ
	goto h
aZ:
	ac = dN + 16
	goto a0
a1:
	aw = au + (av ^ -1)
	goto a2
aS:
	aB = dP + 32
	goto aT
aU:
	aC = ay + (aA ^ -1)
	goto aV
aW:
	if r != N {
		goto a3
	}
	ka = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 8)))
	fF = ka
	cK = d(0)
a4:
	gL = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	gM = *J(p.Add(a, base.MemoryEA(m, v(u(dO)), 0, 8)))
	if gM <= gL {
		fH = cK
		goto a5
	}
	fG = base.F64_convert_i64_s(gL)
	lw = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	fH = base.F64_add(base.F64_mul(fF, base.F64_div(base.F64_sub(base.F64_convert_i64_s(gM), fG), base.F64_add(base.F64_sub(base.F64_convert_i64_s(lw), fG), d(1)))), cK)
a5:
	fI = fH
	goto aX
a3:
	kb = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	fE = *D(p.Add(a, base.MemoryEA(m, v(u(r+-16)), 0, 8)))
	fF = base.F64_sub(kb, fE)
	cK = fE
	goto a4
aN:
	dT = c + 48
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if aH == 0 {
		s = O
		goto a6
	}
	dg = *J(p.Add(a, base.MemoryEA(m, v(u(dT)), 0, 8)))
	aI = aH
	aJ = O
a7:
	aK = i(u(aI) >> 1)
	dU = aJ + aK<<5
	dh = *J(p.Add(a, base.MemoryEA(m, v(u(dU)), 8, 8)))
	hC = base.B2i32(dg < dh)
	if dg < dh {
		goto a8
	}
	aL = dU + 32
a9:
	if dg < dh {
		goto ba
	}
	aM = aI + (aK ^ -1)
bb:
	if aM != 0 {
		aI = aM
		aJ = aL
		goto a7
	}
	s = aL
a6:
	if s != O+aH<<5 {
		goto bc
	}
	cM = d(0)
z:
	q = cM
	goto h
aO:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if dQ == 0 {
		goto bd
	}
	de = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	dR = *I(p.Add(a, v(u(l0))+76))
	aD = dR
	aE = dQ
be:
	aF = i(u(aE) >> 1)
	dS = aD + aF<<4
	df = *J(p.Add(a, base.MemoryEA(m, v(u(dS)), 0, 8)))
	hB = base.B2i32(de < df)
	if de < df {
		goto bf
	}
	ad = dS + 16
bg:
	if de < df {
		goto bh
	}
	aG = aE + (aF ^ -1)
bi:
	if aG != 0 {
		aD = ad
		aE = aG
		goto be
	}
	if ad != dR {
		goto bj
	}
bd:
	kc = *D(p.Add(a, v(u(l0))+16))
	fJ = base.F64_sub(d(1), kc)
bk:
	q = fJ
	goto h
bj:
	kd = *D(p.Add(a, v(u(l0))+16))
	ke = *D(p.Add(a, base.MemoryEA(m, v(u(ad+-8)), 0, 8)))
	fJ = base.F64_sub(base.F64_sub(d(1), kd), ke)
	goto bk
bf:
	ad = aD
	goto bg
bh:
	aG = aF
	goto bi
a8:
	aL = aJ
	goto a9
ba:
	aM = aK
	goto bb
bc:
	if s != O {
		goto bl
	}
	fK = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 8)))
	fM = fK
	cL = fK
bm:
	kg = *D(p.Add(a, v(u(l0))+16))
	fN = base.F64_sub(base.F64_sub(d(1), kg), fM)
	gN = *J(p.Add(a, base.MemoryEA(m, v(u(dT)), 0, 8)))
	gO = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	if gO <= gN {
		goto bn
	}
	cM = base.F64_add(cL, fN)
	goto z
bl:
	fL = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8)))
	kf = *D(p.Add(a, base.MemoryEA(m, v(u(s+-16)), 0, 8)))
	fM = fL
	cL = base.F64_sub(fL, kf)
	goto bm
bn:
	lx = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	fO = base.F64_convert_i64_s(lx)
	cM = base.F64_add(base.F64_mul(base.F64_div(base.F64_sub(fO, base.F64_convert_i64_s(gN)), base.F64_add(base.F64_sub(fO, base.F64_convert_i64_s(gO)), d(1))), cL), fN)
	goto z
aJ:
	ki = Fn18981(m, l0, dV)
	a = m.M
	fP = ki
	goto aL
aK:
	kh = Fn18855(m, l0, dV)
	a = m.M
	fQ = kh
	goto aM
av:
	aN = 1
	h7 = i(*B(p.Add(a, v(u(c))+64)))
	if h7 != aN {
		e = aN
		goto a
	}
	d0 = 0
	*I(p.Add(a, v(u(c))+60)) = d0
	*B(p.Add(a, v(u(c))+64)) = b(d0)
	h8 = *I(p.Add(a, v(u(c))+48))
	Fn9058(m, h8)
	a = m.M
	e = aN
	goto a
au:
	h0 = *I(p.Add(a, u(l1)))
	h1 = *I(p.Add(a, base.MemoryEA(m, v(u(h0)), 132, 4)))
	lz = m.T0[h1].(func(*base.Module, i) j)(m, l1)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = lz
	dZ = 1
	h3 = *I(p.Add(a, u(l1)))
	h4 = *I(p.Add(a, base.MemoryEA(m, v(u(h3)), 244, 4)))
	h5 = m.T0[h4].(func(*base.Module, i) i)(m, l1)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto b
	}
	if l2 != 0 {
		e = dZ
		goto a
	}
	if h5 != 0 {
		e = dZ
		goto a
	}
	goto v
k:
	hX = i(m.ExcTag)
	ly = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	hY = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))))
	if hY != 1 {
		goto bo
	}
	dY = 0
	*I(p.Add(a, v(u(c))+60)) = dY
	*B(p.Add(a, v(u(c))+64)) = b(dY)
	hZ = *I(p.Add(a, v(u(c))+48))
	Fn9058(m, hZ)
	a = m.M
bo:
	{
		m.ExcTag = u(hX)
		m.ExcVals[0] = v(ly)
		m.ExcPending = 1
	}
	goto b
at:
	aP = 1
	ix = i(*B(p.Add(a, v(u(c))+64)))
	if ix != aP {
		e = aP
		goto a
	}
	d4 = 0
	*I(p.Add(a, v(u(c))+60)) = d4
	*B(p.Add(a, v(u(c))+64)) = b(d4)
	iy = *I(p.Add(a, v(u(c))+48))
	Fn9058(m, iy)
	a = m.M
	e = aP
	goto a
as:
	iq = *I(p.Add(a, u(l1)))
	ir = *I(p.Add(a, base.MemoryEA(m, v(u(iq)), 132, 4)))
	lC = m.T0[ir].(func(*base.Module, i) j)(m, l1)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = lC
	d3 = 1
	it = *I(p.Add(a, u(l1)))
	iu = *I(p.Add(a, base.MemoryEA(m, v(u(it)), 244, 4)))
	iv = m.T0[iu].(func(*base.Module, i) i)(m, l1)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto b
	}
	if l2 != 0 {
		e = d3
		goto a
	}
	if iv != 0 {
		e = d3
		goto a
	}
	goto w
q:
	in = i(m.ExcTag)
	lB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	io = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))))
	if io != 1 {
		goto bp
	}
	d2 = 0
	*I(p.Add(a, v(u(c))+60)) = d2
	*B(p.Add(a, v(u(c))+64)) = b(d2)
	ip = *I(p.Add(a, v(u(c))+48))
	Fn9058(m, ip)
	a = m.M
bp:
	{
		m.ExcTag = u(in)
		m.ExcVals[0] = v(lB)
		m.ExcPending = 1
	}
	goto b
ap:
	iL = *I(p.Add(a, v(u(l0))+36))
	switch iL {
	case 0:
		goto bq
	case 1:
		goto br
	default:
		g = d(0)
		goto g
	}
aq:
	iI = *I(p.Add(a, v(u(l0))+36))
	switch iI {
	case 0:
		goto bs
	case 1:
		goto bt
	default:
		g = d(0)
		goto g
	}
ar:
	iF = *I(p.Add(a, v(u(l0))+36))
	switch iF {
	case 0:
	case 1:
		goto bu
	default:
		g = d(0)
		goto g
	}
	d8 = c + 48
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if aV == 0 {
		t = Q
		goto bv
	}
	dk = *J(p.Add(a, base.MemoryEA(m, v(u(d8)), 0, 8)))
	aW = aV
	aX = Q
bw:
	aY = i(u(aW) >> 1)
	d9 = aX + aY<<5
	dl = *J(p.Add(a, base.MemoryEA(m, v(u(d9)), 8, 8)))
	iH = base.B2i32(v(dl) < v(dk))
	if v(dl) < v(dk) {
		goto bx
	}
	aZ = aX
by:
	if v(dl) < v(dk) {
		goto bz
	}
	a0 = aY
bA:
	if a0 != 0 {
		aW = a0
		aX = aZ
		goto bw
	}
	t = aZ
bv:
	if t != Q+aV<<5 {
		goto bB
	}
	kk = *D(p.Add(a, v(u(l0))+16))
	fW = base.F64_sub(d(1), kk)
bC:
	g = fW
	goto g
bu:
	fR = d(0)
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if d5 == 0 {
		cN = fR
		goto A
	}
	di = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	d6 = *I(p.Add(a, v(u(l0))+76))
	aR = d6
	aS = d5
bD:
	aT = i(u(aS) >> 1)
	d7 = aR + aT<<4
	dj = *J(p.Add(a, base.MemoryEA(m, v(u(d7)), 0, 8)))
	iG = base.B2i32(v(dj) < v(di))
	if v(dj) < v(di) {
		goto bE
	}
	ae = aR
bF:
	if v(dj) < v(di) {
		goto bG
	}
	aU = aT
bH:
	if aU != 0 {
		aR = ae
		aS = aU
		goto bD
	}
	if ae == d6 {
		cN = fR
		goto A
	}
	kj = *D(p.Add(a, base.MemoryEA(m, v(u(ae+-8)), 0, 8)))
	cN = kj
A:
	g = cN
	goto g
bE:
	ae = d7 + 16
	goto bF
bG:
	aU = aS + (aT ^ -1)
	goto bH
bx:
	aZ = d9 + 32
	goto by
bz:
	a0 = aW + (aY ^ -1)
	goto bA
bB:
	if t != Q {
		goto bI
	}
	kl = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 8)))
	fT = kl
	cO = d(0)
bJ:
	gP = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	gQ = *J(p.Add(a, base.MemoryEA(m, v(u(d8)), 0, 8)))
	if v(gQ) <= v(gP) {
		fV = cO
		goto bK
	}
	fU = base.F64_convert_i64_u(gP)
	lE = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	fV = base.F64_add(base.F64_mul(fT, base.F64_div(base.F64_sub(base.F64_convert_i64_u(gQ), fU), base.F64_add(base.F64_sub(base.F64_convert_i64_u(lE), fU), d(1)))), cO)
bK:
	fW = fV
	goto bC
bI:
	km = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8)))
	fS = *D(p.Add(a, base.MemoryEA(m, v(u(t+-16)), 0, 8)))
	fT = base.F64_sub(km, fS)
	cO = fS
	goto bJ
bs:
	ed = c + 48
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if a5 == 0 {
		w = R
		goto bL
	}
	do = *J(p.Add(a, base.MemoryEA(m, v(u(ed)), 0, 8)))
	a6 = a5
	a7 = R
bM:
	a8 = i(u(a6) >> 1)
	ee = a7 + a8<<5
	dp = *J(p.Add(a, base.MemoryEA(m, v(u(ee)), 8, 8)))
	iK = base.B2i32(v(do) < v(dp))
	if v(do) < v(dp) {
		goto bN
	}
	a9 = ee + 32
bO:
	if v(do) < v(dp) {
		goto bP
	}
	ba = a6 + (a8 ^ -1)
bQ:
	if ba != 0 {
		a6 = ba
		a7 = a9
		goto bM
	}
	w = a9
bL:
	if w != R+a5<<5 {
		goto bR
	}
	cQ = d(0)
B:
	g = cQ
	goto g
bt:
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if ea == 0 {
		goto bS
	}
	dm = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	eb = *I(p.Add(a, v(u(l0))+76))
	a1 = eb
	a2 = ea
bT:
	a3 = i(u(a2) >> 1)
	ec = a1 + a3<<4
	dn = *J(p.Add(a, base.MemoryEA(m, v(u(ec)), 0, 8)))
	iJ = base.B2i32(v(dm) < v(dn))
	if v(dm) < v(dn) {
		goto bU
	}
	af = ec + 16
bV:
	if v(dm) < v(dn) {
		goto bW
	}
	a4 = a2 + (a3 ^ -1)
bX:
	if a4 != 0 {
		a1 = af
		a2 = a4
		goto bT
	}
	if af != eb {
		goto bY
	}
bS:
	kn = *D(p.Add(a, v(u(l0))+16))
	fX = base.F64_sub(d(1), kn)
bZ:
	g = fX
	goto g
bY:
	ko = *D(p.Add(a, v(u(l0))+16))
	kp = *D(p.Add(a, base.MemoryEA(m, v(u(af+-8)), 0, 8)))
	fX = base.F64_sub(base.F64_sub(d(1), ko), kp)
	goto bZ
bU:
	af = a1
	goto bV
bW:
	a4 = a3
	goto bX
bN:
	a9 = a7
	goto bO
bP:
	ba = a8
	goto bQ
bR:
	if w != R {
		goto b0
	}
	fY = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 8)))
	f0 = fY
	cP = fY
b1:
	kr = *D(p.Add(a, v(u(l0))+16))
	f1 = base.F64_sub(base.F64_sub(d(1), kr), f0)
	gR = *J(p.Add(a, base.MemoryEA(m, v(u(ed)), 0, 8)))
	gS = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	if v(gS) <= v(gR) {
		goto b2
	}
	cQ = base.F64_add(cP, f1)
	goto B
b0:
	fZ = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 8)))
	kq = *D(p.Add(a, base.MemoryEA(m, v(u(w+-16)), 0, 8)))
	f0 = fZ
	cP = base.F64_sub(fZ, kq)
	goto b1
b2:
	lF = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	f2 = base.F64_convert_i64_u(lF)
	cQ = base.F64_add(base.F64_mul(base.F64_div(base.F64_sub(f2, base.F64_convert_i64_u(gR)), base.F64_add(base.F64_sub(f2, base.F64_convert_i64_u(gS)), d(1))), cP), f1)
	goto B
bq:
	eh = c + 48
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if bh == 0 {
		x = T
		goto b3
	}
	ds = *J(p.Add(a, base.MemoryEA(m, v(u(eh)), 0, 8)))
	bi = T
	bj = bh
b4:
	bk = i(u(bj) >> 1)
	ei = bi + bk<<5
	dt = *J(p.Add(a, base.MemoryEA(m, v(u(ei)), 8, 8)))
	iN = base.B2i32(v(dt) < v(ds))
	if v(dt) < v(ds) {
		goto b5
	}
	bl = bi
b6:
	if v(dt) < v(ds) {
		goto b7
	}
	bm = bk
b8:
	if bm != 0 {
		bi = bl
		bj = bm
		goto b4
	}
	x = bl
b3:
	f5 = d(0)
	if x == T+bh<<5 {
		cS = f5
		goto C
	}
	lI = *J(p.Add(a, base.MemoryEA(m, v(u(eh)), 0, 8)))
	lJ = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	if v(lI) < v(lJ) {
		cS = f5
		goto C
	}
	if x != T {
		goto b9
	}
	kv = *D(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 8)))
	f6 = kv
ca:
	lK = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 8)))
	cS = base.F64_div(f6, base.F64_convert_i64_u(lK))
C:
	g = cS
	goto g
br:
	ef = c + 48
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if bb == 0 {
		G = S
		goto cb
	}
	dq = *J(p.Add(a, base.MemoryEA(m, v(u(ef)), 0, 8)))
	bc = S
	bd = bb
cc:
	be = i(u(bd) >> 1)
	eg = bc + be<<4
	dr = *J(p.Add(a, base.MemoryEA(m, v(u(eg)), 0, 8)))
	iM = base.B2i32(v(dr) < v(dq))
	if v(dr) < v(dq) {
		goto cd
	}
	bf = bc
ce:
	if v(dr) < v(dq) {
		goto cf
	}
	bg = be
cg:
	if bg != 0 {
		bc = bf
		bd = bg
		goto cc
	}
	G = bf
cb:
	f3 = d(0)
	if G == S+bb<<4 {
		cR = f3
		goto r
	}
	lG = *J(p.Add(a, base.MemoryEA(m, v(u(ef)), 0, 8)))
	lH = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	if v(lG) < v(lH) {
		cR = f3
		goto r
	}
	if G != S {
		goto ch
	}
	ks = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8)))
	f4 = ks
ci:
	g = f4
	goto g
cd:
	bf = eg + 16
	goto ce
cf:
	bg = bd + (be ^ -1)
	goto cg
r:
	f4 = cR
	goto ci
ch:
	kt = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	ku = *D(p.Add(a, base.MemoryEA(m, v(u(G+-8)), 0, 8)))
	cR = base.F64_sub(kt, ku)
	goto r
b5:
	bl = ei + 32
	goto b6
b7:
	bm = bj + (bk ^ -1)
	goto b8
b9:
	kw = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	kx = *D(p.Add(a, base.MemoryEA(m, v(u(x+-16)), 0, 8)))
	f6 = base.F64_sub(kw, kx)
	goto ca
am:
	iW = *I(p.Add(a, v(u(l0))+36))
	switch iW {
	case 0:
		goto cj
	case 1:
		goto ck
	default:
		h = d(0)
		goto f
	}
an:
	iV = *I(p.Add(a, v(u(l0))+36))
	switch iV {
	case 0:
		goto cl
	case 1:
		goto cm
	default:
		h = d(0)
		goto f
	}
ao:
	iU = *I(p.Add(a, v(u(l0))+36))
	switch iU {
	case 0:
	case 1:
		goto cn
	default:
		h = d(0)
		goto f
	}
	en = c + 48
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if bs == 0 {
		y = U
		goto co
	}
	kC = *D(p.Add(a, base.MemoryEA(m, v(u(en)), 0, 8)))
	bt = bs
	bu = U
cp:
	bv = i(u(bt) >> 1)
	eo = bu + bv<<5
	kD = *D(p.Add(a, base.MemoryEA(m, v(u(eo)), 8, 8)))
	ep = base.F64_lt(kD, kC)
	if ep != 0 {
		goto cq
	}
	bw = bu
cr:
	if ep != 0 {
		goto cs
	}
	bx = bv
ct:
	if bx != 0 {
		bt = bx
		bu = bw
		goto cp
	}
	y = bw
co:
	if y != U+bs<<5 {
		goto cu
	}
	kE = *D(p.Add(a, v(u(l0))+16))
	gc = base.F64_sub(d(1), kE)
cv:
	h = gc
	goto f
cn:
	f7 = d(0)
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if ej == 0 {
		cT = f7
		goto D
	}
	kz = *D(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	ek = *I(p.Add(a, v(u(l0))+76))
	bo = ek
	bp = ej
cw:
	bq = i(u(bp) >> 1)
	el = bo + bq<<4
	kA = *D(p.Add(a, base.MemoryEA(m, v(u(el)), 0, 8)))
	em = base.F64_lt(kA, kz)
	if em != 0 {
		goto cx
	}
	ag = bo
cy:
	if em != 0 {
		goto cz
	}
	br = bq
cA:
	if br != 0 {
		bo = ag
		bp = br
		goto cw
	}
	if ag == ek {
		cT = f7
		goto D
	}
	kB = *D(p.Add(a, base.MemoryEA(m, v(u(ag+-8)), 0, 8)))
	cT = kB
D:
	h = cT
	goto f
cx:
	ag = el + 16
	goto cy
cz:
	br = bp + (bq ^ -1)
	goto cA
cq:
	bw = eo + 32
	goto cr
cs:
	bx = bt + (bv ^ -1)
	goto ct
cu:
	if y != U {
		goto cB
	}
	kF = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 8)))
	cU = d(0)
	f9 = kF
cC:
	cV = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	ga = *D(p.Add(a, base.MemoryEA(m, v(u(en)), 0, 8)))
	if base.F64_lt(cV, ga) == 0 {
		gb = cU
		goto cD
	}
	kH = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	gb = base.F64_add(base.F64_mul(f9, base.F64_div(base.F64_sub(ga, cV), base.F64_sub(kH, cV))), cU)
cD:
	gc = gb
	goto cv
cB:
	kG = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 8)))
	f8 = *D(p.Add(a, base.MemoryEA(m, v(u(y+-16)), 0, 8)))
	cU = f8
	f9 = base.F64_sub(kG, f8)
	goto cC
cl:
	eu = c + 48
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if bC == 0 {
		z = V
		goto cE
	}
	kN = *D(p.Add(a, base.MemoryEA(m, v(u(eu)), 0, 8)))
	bD = bC
	bE = V
cF:
	bF = i(u(bD) >> 1)
	ev = bE + bF<<5
	kO = *D(p.Add(a, base.MemoryEA(m, v(u(ev)), 8, 8)))
	ew = base.F64_lt(kN, kO)
	if ew != 0 {
		goto cG
	}
	bG = ev + 32
cH:
	if ew != 0 {
		goto cI
	}
	bH = bD + (bF ^ -1)
cJ:
	if bH != 0 {
		bD = bH
		bE = bG
		goto cF
	}
	z = bG
cE:
	if z != V+bC<<5 {
		goto cK
	}
	cY = d(0)
E:
	h = cY
	goto f
cm:
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if eq == 0 {
		goto cL
	}
	kI = *D(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	er = *I(p.Add(a, v(u(l0))+76))
	by = er
	bz = eq
cM:
	bA = i(u(bz) >> 1)
	es = by + bA<<4
	kJ = *D(p.Add(a, base.MemoryEA(m, v(u(es)), 0, 8)))
	et = base.F64_lt(kI, kJ)
	if et != 0 {
		goto cN
	}
	ah = es + 16
cO:
	if et != 0 {
		goto cP
	}
	bB = bz + (bA ^ -1)
cQ:
	if bB != 0 {
		by = ah
		bz = bB
		goto cM
	}
	if ah != er {
		goto cR
	}
cL:
	kK = *D(p.Add(a, v(u(l0))+16))
	gd = base.F64_sub(d(1), kK)
cS:
	h = gd
	goto f
cR:
	kL = *D(p.Add(a, v(u(l0))+16))
	kM = *D(p.Add(a, base.MemoryEA(m, v(u(ah+-8)), 0, 8)))
	gd = base.F64_sub(base.F64_sub(d(1), kL), kM)
	goto cS
cN:
	ah = by
	goto cO
cP:
	bB = bA
	goto cQ
cG:
	bG = bE
	goto cH
cI:
	bH = bF
	goto cJ
cK:
	if z != V {
		goto cT
	}
	ge = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 8)))
	gg = ge
	cW = ge
cU:
	kQ = *D(p.Add(a, v(u(l0))+16))
	gh = base.F64_sub(base.F64_sub(d(1), kQ), gg)
	gi = *D(p.Add(a, base.MemoryEA(m, v(u(eu)), 0, 8)))
	cX = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	if base.F64_lt(gi, cX) == 0 {
		goto cV
	}
	cY = base.F64_add(cW, gh)
	goto E
cT:
	gf = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 8)))
	kP = *D(p.Add(a, base.MemoryEA(m, v(u(z+-16)), 0, 8)))
	gg = gf
	cW = base.F64_sub(gf, kP)
	goto cU
cV:
	kR = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	cY = base.F64_add(base.F64_mul(base.F64_sub(d(1), base.F64_div(base.F64_sub(gi, cX), base.F64_sub(kR, cX))), cW), gh)
	goto E
cj:
	eA = c + 48
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if bO == 0 {
		A = X
		goto cW
	}
	kZ = *D(p.Add(a, base.MemoryEA(m, v(u(eA)), 0, 8)))
	bP = X
	bQ = bO
cX:
	bR = i(u(bQ) >> 1)
	eB = bP + bR<<5
	k0 = *D(p.Add(a, base.MemoryEA(m, v(u(eB)), 8, 8)))
	eC = base.F64_lt(k0, kZ)
	if eC != 0 {
		goto cY
	}
	bS = bP
cZ:
	if eC != 0 {
		goto c0
	}
	bT = bR
c1:
	if bT != 0 {
		bP = bS
		bQ = bT
		goto cX
	}
	A = bS
cW:
	gl = d(0)
	if A == X+bO<<5 {
		c0 = gl
		goto F
	}
	k1 = *D(p.Add(a, base.MemoryEA(m, v(u(eA)), 0, 8)))
	k2 = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	if base.F64_lt(k1, k2) != 0 {
		c0 = gl
		goto F
	}
	if A != X {
		goto c2
	}
	k3 = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 8)))
	gm = k3
c3:
	lL = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 8)))
	c0 = base.F64_div(gm, base.F64_convert_i64_u(lL))
F:
	h = c0
	goto f
ck:
	ex = c + 48
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if bI == 0 {
		H = W
		goto c4
	}
	kS = *D(p.Add(a, base.MemoryEA(m, v(u(ex)), 0, 8)))
	bJ = W
	bK = bI
c5:
	bL = i(u(bK) >> 1)
	ey = bJ + bL<<4
	kT = *D(p.Add(a, base.MemoryEA(m, v(u(ey)), 0, 8)))
	ez = base.F64_lt(kT, kS)
	if ez != 0 {
		goto c6
	}
	bM = bJ
c7:
	if ez != 0 {
		goto c8
	}
	bN = bL
c9:
	if bN != 0 {
		bJ = bM
		bK = bN
		goto c5
	}
	H = bM
c4:
	gj = d(0)
	if H == W+bI<<4 {
		cZ = gj
		goto s
	}
	kU = *D(p.Add(a, base.MemoryEA(m, v(u(ex)), 0, 8)))
	kV = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	if base.F64_lt(kU, kV) != 0 {
		cZ = gj
		goto s
	}
	if H != W {
		goto da
	}
	kW = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	gk = kW
db:
	h = gk
	goto f
c6:
	bM = ey + 16
	goto c7
c8:
	bN = bK + (bL ^ -1)
	goto c9
s:
	gk = cZ
	goto db
da:
	kX = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	kY = *D(p.Add(a, base.MemoryEA(m, v(u(H+-8)), 0, 8)))
	cZ = base.F64_sub(kX, kY)
	goto s
cY:
	bS = eB + 32
	goto cZ
c0:
	bT = bQ + (bR ^ -1)
	goto c1
c2:
	k4 = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 8)))
	k5 = *D(p.Add(a, base.MemoryEA(m, v(u(A+-16)), 0, 8)))
	gm = base.F64_sub(k4, k5)
	goto c3
aj:
	jd = *I(p.Add(a, v(u(l0))+36))
	switch jd {
	case 0:
		goto dc
	case 1:
		goto dd
	default:
		k = d(0)
		goto e
	}
ak:
	i8 = *I(p.Add(a, v(u(l0))+36))
	switch i8 {
	case 0:
		goto de
	case 1:
		goto df
	default:
		k = d(0)
		goto e
	}
al:
	i3 = *I(p.Add(a, v(u(l0))+36))
	switch i3 {
	case 0:
	case 1:
		goto dg
	default:
		k = d(0)
		goto e
	}
	k7 = Fn19011(m, l0, f)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto b
	}
	k = k7
	goto e
dg:
	gn = d(0)
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if eE == 0 {
		c1 = gn
		goto G
	}
	i4 = *I(p.Add(a, v(u(l0))+76))
	bV = eE
	bW = i4
dh:
	bX = i(u(bV) >> 1)
	bY = bW + bX<<6
	eF = i(*B(p.Add(a, base.MemoryEA(m, v(u(bY)), 12, 1))))
	eG = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	if eF != eG {
		goto di
	}
	i5 = Fn52037(m, bY, f, 0)
	a = m.M
	bZ = i(u(i5) >> 31)
dj:
	if bZ != 0 {
		goto dk
	}
	ai = bW
dl:
	if bZ != 0 {
		goto dm
	}
	b0 = bX
dn:
	if b0 != 0 {
		bV = b0
		bW = ai
		goto dh
	}
	i6 = *I(p.Add(a, v(u(l0))+76))
	if ai == i6 {
		c1 = gn
		goto G
	}
	k6 = *D(p.Add(a, base.MemoryEA(m, v(u(ai+-8)), 0, 8)))
	c1 = k6
G:
	k = c1
	goto e
di:
	bZ = base.B2i32(u(eG) < u(eF))
	goto dj
dk:
	ai = bY + 64
	goto dl
dm:
	b0 = bV + (bX ^ -1)
	goto dn
de:
	la = Fn19012(m, l0, f)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto b
	}
	k = la
	goto e
df:
	i9 = m.G0
	aj = i9 - 16
	m.G0 = aj
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	ja = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	eI = Fn18887(m, eH, eH+ja<<6, f, aj+15, aj+14)
	a = m.M
	k8 = *D(p.Add(a, v(u(l0))+16))
	gp = base.F64_sub(d(1), k8)
	jb = *I(p.Add(a, v(u(l0))+76))
	if eI == jb {
		gq = gp
		goto do
	}
	k9 = *D(p.Add(a, base.MemoryEA(m, v(u(eI+-8)), 0, 8)))
	gq = base.F64_sub(gp, k9)
do:
	m.G0 = aj + 16
	k = gq
	goto e
dc:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if eR != 0 {
		goto dp
	}
	ci = ca
	eU = 0
	o = ca
dq:
	c3 = d(0)
	if o == ci+eU<<7 {
		ap = c3
		goto t
	}
	eV = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	eW = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 1))))
	if eV != eW {
		goto dr
	}
	eX = 0
	jm = Fn52037(m, f, o, eX)
	a = m.M
	if jm < eX {
		ap = c3
		goto t
	}
	jn = *I(p.Add(a, v(u(l0))+76))
	eY = jn
ds:
	gs = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 112, 8)))
	if o == eY {
		gt = gs
		goto dt
	}
	lc = *D(p.Add(a, base.MemoryEA(m, v(u(o+-16)), 0, 8)))
	gt = base.F64_sub(gs, lc)
dt:
	lM = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 120, 8)))
	ap = base.F64_div(gt, base.F64_convert_i64_u(lM))
t:
	k = ap
	goto e
dd:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if eJ != 0 {
		goto du
	}
	b9 = b1
	eM = 0
	C = b1
dv:
	c2 = d(0)
	if C == b9+eM<<6 {
		Z = c2
		goto m
	}
	eN = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	eO = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 1))))
	if eN != eO {
		goto dw
	}
	eP = 0
	jh = Fn52037(m, f, C, eP)
	a = m.M
	if jh < eP {
		Z = c2
		goto m
	}
	ji = *I(p.Add(a, v(u(l0))+76))
	eQ = ji
dx:
	gr = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 56, 8)))
	if C == eQ {
		Z = gr
		goto m
	}
	lb = *D(p.Add(a, base.MemoryEA(m, v(u(C+-8)), 0, 8)))
	Z = base.F64_sub(gr, lb)
m:
	k = Z
	goto e
du:
	b2 = eJ
	b3 = b1
dy:
	b4 = i(u(b2) >> 1)
	b5 = b3 + b4<<6
	eK = i(*B(p.Add(a, base.MemoryEA(m, v(u(b5)), 12, 1))))
	eL = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	if eK != eL {
		goto dz
	}
	je = Fn52037(m, b5, f, 0)
	a = m.M
	b6 = i(u(je) >> 31)
dA:
	if b6 != 0 {
		goto dB
	}
	b7 = b3
dC:
	if b6 != 0 {
		goto dD
	}
	b8 = b4
dE:
	if b8 != 0 {
		b2 = b8
		b3 = b7
		goto dy
	}
	jf = *I(p.Add(a, v(u(l0))+80))
	jg = *I(p.Add(a, v(u(l0))+76))
	b9 = jg
	eM = jf
	C = b7
	goto dv
dz:
	b6 = base.B2i32(u(eL) < u(eK))
	goto dA
dB:
	b7 = b5 + 64
	goto dC
dD:
	b8 = b2 + (b4 ^ -1)
	goto dE
dw:
	if u(eO) < u(eN) {
		Z = c2
		goto m
	}
	eQ = b9
	goto dx
dp:
	cb = eR
	cc = ca
dF:
	cd = i(u(cb) >> 1)
	ce = cc + cd<<7
	eS = i(*B(p.Add(a, base.MemoryEA(m, v(u(ce)), 68, 1))))
	eT = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	if eS != eT {
		goto dG
	}
	jj = Fn52037(m, ce+56, f, 0)
	a = m.M
	cf = i(u(jj) >> 31)
dH:
	if cf != 0 {
		goto dI
	}
	cg = cc
dJ:
	if cf != 0 {
		goto dK
	}
	ch = cd
dL:
	if ch != 0 {
		cb = ch
		cc = cg
		goto dF
	}
	jk = *I(p.Add(a, v(u(l0))+80))
	jl = *I(p.Add(a, v(u(l0))+76))
	ci = jl
	eU = jk
	o = cg
	goto dq
dG:
	cf = base.B2i32(u(eT) < u(eS))
	goto dH
dI:
	cg = ce + 128
	goto dJ
dK:
	ch = cb + (cd ^ -1)
	goto dL
dr:
	if u(eW) < u(eV) {
		ap = c3
		goto t
	}
	eY = ci
	goto ds
p:
	e = 1
	goto a
af:
	jy = *I(p.Add(a, u(l1)))
	jz = *I(p.Add(a, base.MemoryEA(m, v(u(jy)), 136, 4)))
	dw = m.T0[jz].(func(*base.Module, i) j)(m, l1)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = 0
	gY = 63
	lP = j(v(dw) >> (uint(gY) % 64))
	*B(p.Add(a, v(u(c))+76)) = b(lP)
	gZ = dw >> (uint(gY) % 64)
	ab = dw ^ gZ - gZ
	*I(p.Add(a, v(u(c))+72)) = base.I32_wrap_i64(ab) & 16777215
	e7 = 31
	*I(p.Add(a, v(u(c))+56)) = base.I32_wrap_i64(j(v(ab)>>41)) & e7
	e8 = base.I32_wrap_i64(j(v(ab) >> 24))
	e9 = 63
	*I(p.Add(a, v(u(c))+68)) = e8 & e9
	*I(p.Add(a, v(u(c))+60)) = base.I32_wrap_i64(j(v(ab)>>36)) & e7
	*I(p.Add(a, v(u(c))+64)) = i(u(e8)>>6) & e9
	fa = base.I32_wrap_i64(j(v(ab) >> 46))
	fb = 13
	fc = base.I32_div_u_s(fa, fb)
	*I(p.Add(a, v(u(c))+48)) = fc
	*I(p.Add(a, v(u(c))+52)) = fa - fc*fb
	goto j
ae:
	jv = *I(p.Add(a, u(l1)))
	jw = *I(p.Add(a, base.MemoryEA(m, v(u(jv)), 136, 4)))
	dv = m.T0[jw].(func(*base.Module, i) j)(m, l1)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = 1
	gW = 63
	lO = j(v(dv) >> (uint(gW) % 64))
	*B(p.Add(a, v(u(c))+76)) = b(lO)
	gX = dv >> (uint(gW) % 64)
	aa = dv ^ gX - gX
	*I(p.Add(a, v(u(c))+72)) = base.I32_wrap_i64(aa) & 16777215
	e1 = 31
	*I(p.Add(a, v(u(c))+56)) = base.I32_wrap_i64(j(v(aa)>>41)) & e1
	e2 = base.I32_wrap_i64(j(v(aa) >> 24))
	e3 = 63
	*I(p.Add(a, v(u(c))+68)) = e2 & e3
	*I(p.Add(a, v(u(c))+60)) = base.I32_wrap_i64(j(v(aa)>>36)) & e1
	*I(p.Add(a, v(u(c))+64)) = i(u(e2)>>6) & e3
	e4 = base.I32_wrap_i64(j(v(aa) >> 46))
	e5 = 13
	e6 = base.I32_div_u_s(e4, e5)
	*I(p.Add(a, v(u(c))+48)) = e6
	*I(p.Add(a, v(u(c))+52)) = e4 - e6*e5
	goto j
x:
	if dG == 7 {
		goto dM
	}
	jr = Fn13072(m, l1, c+48, 0)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto b
	}
	if jr == 0 {
		goto j
	}
	goto p
dM:
	jt = Fn13076(m, l1, c+48)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto b
	}
	if jt != 0 {
		goto p
	}
	goto j
ag:
	jP = *I(p.Add(a, v(u(l0))+36))
	switch jP {
	case 0:
		goto dN
	case 1:
		goto dO
	default:
		l = d(0)
		goto d
	}
ah:
	jI = *I(p.Add(a, v(u(l0))+36))
	switch jI {
	case 0:
		goto dP
	case 1:
		goto dQ
	default:
		l = d(0)
		goto d
	}
ai:
	jF = *I(p.Add(a, v(u(l0))+36))
	switch jF {
	case 0:
	case 1:
		goto dR
	default:
		l = d(0)
		goto d
	}
	cp = c + 48
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if cq == 0 {
		E = Y
		goto dS
	}
	dz = Fn65705(m, cp)
	a = m.M
	cr = Y
	cs = cq
dT:
	ct = i(u(cs) >> 1)
	fh = 96
	fi = cr + ct*fh
	dA = Fn65705(m, fi+40)
	a = m.M
	jH = base.B2i32(dA < dz)
	if dA < dz {
		goto dU
	}
	cu = cr
dV:
	if dA < dz {
		goto dW
	}
	cv = ct
dX:
	if cv != 0 {
		cr = cu
		cs = cv
		goto dT
	}
	E = cu
dS:
	if E != Y+cq*96 {
		goto dY
	}
	le = *D(p.Add(a, v(u(l0))+16))
	gy = base.F64_sub(d(1), le)
dZ:
	l = gy
	goto d
dR:
	gu = d(0)
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if fd == 0 {
		c4 = gu
		goto H
	}
	dx = Fn65705(m, c+48)
	a = m.M
	fe = *I(p.Add(a, v(u(l0))+76))
	cl = fe
	cm = fd
d0:
	cn = i(u(cm) >> 1)
	ff = 48
	fg = cl + cn*ff
	dy = Fn65705(m, fg)
	a = m.M
	jG = base.B2i32(dy < dx)
	if dy < dx {
		goto d1
	}
	ak = cl
d2:
	if dy < dx {
		goto d3
	}
	co = cn
d4:
	if co != 0 {
		cl = ak
		cm = co
		goto d0
	}
	if ak == fe {
		c4 = gu
		goto H
	}
	ld = *D(p.Add(a, base.MemoryEA(m, v(u(ak+-8)), 0, 8)))
	c4 = ld
H:
	l = c4
	goto d
d1:
	ak = fg + ff
	goto d2
d3:
	co = cm + (cn ^ -1)
	goto d4
dU:
	cu = fi + fh
	goto dV
dW:
	cv = cs + (ct ^ -1)
	goto dX
dY:
	if E != Y {
		goto d5
	}
	lf = *D(p.Add(a, base.MemoryEA(m, v(u(Y)), 80, 8)))
	gw = lf
	c5 = d(0)
d6:
	lQ = Fn65705(m, E)
	a = m.M
	lR = Fn65705(m, cp)
	a = m.M
	if lR <= lQ {
		gx = c5
		goto d7
	}
	lh = Fn19043(m, E, cp)
	a = m.M
	gx = base.F64_add(base.F64_mul(gw, lh), c5)
d7:
	gy = gx
	goto dZ
d5:
	lg = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 80, 8)))
	gv = *D(p.Add(a, base.MemoryEA(m, v(u(E+-16)), 0, 8)))
	gw = base.F64_sub(lg, gv)
	c5 = gv
	goto d6
dP:
	cw = c + 48
	jM = m.G0
	am = jM - 16
	m.G0 = am
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	jN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	fn = 96
	K = Fn18998(m, fm, fm+jN*fn, cw, am+15, am+14)
	a = m.M
	fo = *I(p.Add(a, v(u(l0))+76))
	jO = *I(p.Add(a, v(u(l0))+80))
	if K != fo+jO*fn {
		goto d8
	}
	c8 = d(0)
I:
	m.G0 = am + 16
	l = c8
	goto d
dQ:
	fj = 48
	jJ = m.G0
	al = jJ - 16
	m.G0 = al
	fk = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	jK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	fl = Fn18872(m, fk, fk+jK*fj, c+fj, al+15, al+14)
	a = m.M
	li = *D(p.Add(a, v(u(l0))+16))
	gz = base.F64_sub(d(1), li)
	jL = *I(p.Add(a, v(u(l0))+76))
	if fl == jL {
		gA = gz
		goto d9
	}
	lj = *D(p.Add(a, base.MemoryEA(m, v(u(fl+-8)), 0, 8)))
	gA = base.F64_sub(gz, lj)
d9:
	m.G0 = al + 16
	l = gA
	goto d
d8:
	c6 = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 80, 8)))
	if K == fo {
		c7 = c6
		goto ea
	}
	lk = *D(p.Add(a, base.MemoryEA(m, v(u(K+-16)), 0, 8)))
	c7 = base.F64_sub(c6, lk)
ea:
	ll = *D(p.Add(a, v(u(l0))+16))
	gB = base.F64_sub(base.F64_sub(d(1), ll), c6)
	lS = Fn65705(m, cw)
	a = m.M
	lT = Fn65705(m, K)
	a = m.M
	if !(lT <= lS) {
		c8 = base.F64_add(c7, gB)
		goto I
	}
	lm = Fn19043(m, K, cw)
	a = m.M
	c8 = base.F64_add(base.F64_mul(base.F64_sub(d(1), lm), c7), gB)
	goto I
dN:
	fs = c + 48
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if cD == 0 {
		F = ao
		goto eb
	}
	dD = Fn65705(m, fs)
	a = m.M
	cE = cD
	cF = ao
ec:
	cG = i(u(cE) >> 1)
	ft = 96
	fu = cF + cG*ft
	dE = Fn65705(m, fu+40)
	a = m.M
	jR = base.B2i32(dE < dD)
	if dE < dD {
		goto ed
	}
	cH = cF
ee:
	if dE < dD {
		goto ef
	}
	cI = cG
eg:
	if cI != 0 {
		cE = cI
		cF = cH
		goto ec
	}
	F = cH
eb:
	gE = d(0)
	if F == ao+cD*96 {
		c9 = gE
		goto J
	}
	lW = Fn65705(m, fs)
	a = m.M
	lX = Fn65705(m, F)
	a = m.M
	if lW < lX {
		c9 = gE
		goto J
	}
	gF = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 80, 8)))
	if F == ao {
		gG = gF
		goto eh
	}
	lo = *D(p.Add(a, base.MemoryEA(m, v(u(F+-16)), 0, 8)))
	gG = base.F64_sub(gF, lo)
eh:
	lY = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 88, 8)))
	c9 = base.F64_div(gG, base.F64_convert_i64_u(lY))
J:
	l = c9
	goto d
dO:
	fp = c + 48
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if cx == 0 {
		L = an
		goto ei
	}
	dB = Fn65705(m, fp)
	a = m.M
	cy = cx
	cz = an
ej:
	cA = i(u(cy) >> 1)
	fq = 48
	fr = cz + cA*fq
	dC = Fn65705(m, fr)
	a = m.M
	jQ = base.B2i32(dC < dB)
	if dC < dB {
		goto ek
	}
	cB = cz
el:
	if dC < dB {
		goto em
	}
	cC = cA
en:
	if cC != 0 {
		cy = cC
		cz = cB
		goto ej
	}
	L = cB
ei:
	gC = d(0)
	if L == an+cx*48 {
		aq = gC
		goto u
	}
	lU = Fn65705(m, fp)
	a = m.M
	lV = Fn65705(m, L)
	a = m.M
	if lU < lV {
		aq = gC
		goto u
	}
	gD = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 8)))
	if L == an {
		aq = gD
		goto u
	}
	ln = *D(p.Add(a, base.MemoryEA(m, v(u(L+-8)), 0, 8)))
	aq = base.F64_sub(gD, ln)
u:
	l = aq
	goto d
ek:
	cB = fr + fq
	goto el
em:
	cC = cy + (cA ^ -1)
	goto en
ed:
	cH = fu + ft
	goto ee
ef:
	cI = cE + (cG ^ -1)
	goto eg
Y:
	lq = Fn18981(m, l0, fx)
	a = m.M
	gH = lq
	goto aa
Z:
	lp = Fn18855(m, l0, fx)
	a = m.M
	gI = lp
	goto ab
S:
	ls = Fn18981(m, l0, fA)
	a = m.M
	gJ = ls
	goto U
T:
	lr = Fn18855(m, l0, fA)
	a = m.M
	gK = lr
	goto V
}
func Fn21416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, c, ao, H, ap, l, h, w, K, aq, ar, as, at, L, au, av i
	var aw, N, ax, x, ay, az, aA, aB, O, aC, y, aD, aE, P, Q, aF i
	var aG, aH, aI, R, aJ, aK, S, T, aL, aM, aN, aO, aP, aQ, U, z i
	var aR, aS, V, aT, aU, n, aV, o, aW, A, aX, aY, aZ, e, W, a0 i
	var a1, q, a2, C, a3, a4, a5, d, X, a6, a7, Y, Z, r, a8, a9 i
	var ba, s, bb, D, bc, bd, be, f, bf, g, bg, aa, bh, bi, bj, bk i
	var ab, ac, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, E, ad, bv, bw i
	var bx, F, by, bz, bA, bB, bC, ae, bD, bE, af, bF, ag, bG, bH, bI i
	var bJ, bK, ah, bL, bM, bN, bO, ai, bP, bQ, bR, t i
	var G, bS, aj, bT, ak, al, am, bU, bV j
	_, _, _, _, _, _ = ay, aD, bj, bw, bz, bJ
	an = m.G0
	c = an - 1104
	m.G0 = c
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 932, 4)))
	if H != 0 {
		goto j
	}
	l = 0
k:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1168, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 1))))
	aq = *I(p.Add(a, u(w)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 4)))
	as = m.T0[ar].(func(*base.Module, i) i)(m, w)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	L = i(*B(p.Add(a, v(u(h))+96)))
	if as == 0 {
		goto l
	}
	if L&1 == 0 {
		goto m
	}
	if l == 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 394979
	Fn52178(m, 1235, 0, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	t = 1
e:
	m.G0 = c + 1104
	return t
j:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	l = base.B2i32(ap != 0)
	goto k
a:
	return 0
f:
	bQ = Fn21408(m, l0, l1, l2)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	t = bQ
	goto e
o:
	ah = 1
	*B(p.Add(a, v(u(l2))+26)) = b(ah)
	bL = 0
	*B(p.Add(a, v(u(l0))+v(k[0]))) = b(bL)
	*I(p.Add(a, v(u(c))+56)) = 10230660
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 72, 4)))
	bO = i(*B(p.Add(a, v(u(c))+96)))
	if bO != ah {
		goto p
	}
	ai = 0
	*I(p.Add(a, v(u(c))+92)) = ai
	*B(p.Add(a, v(u(c))+96)) = b(ai)
	bP = *I(p.Add(a, v(u(c))+80))
	Fn9058(m, bP)
	a = m.M
p:
	if bN != 3 {
		goto f
	}
	goto b
l:
	P = 1
	if L&P == 0 {
		goto q
	}
	Q = *I(p.Add(a, v(u(h))+1168))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 8, 4)))
	aH = m.T0[aG].(func(*base.Module, i) i)(m, Q)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto r
	}
	R = 99975
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = R
	Fn52178(m, 1235, 0, c+48)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
q:
	aK = *I(p.Add(a, v(u(l1))+1024))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 97, 1))))
	if l&S != 1 {
		U = S
		z = P
		goto t
	}
	T = *I(p.Add(a, v(u(h))+1168))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 4)))
	aN = m.T0[aM].(func(*base.Module, i) i)(m, T)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *I(p.Add(a, v(u(l1))+1024))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 97, 1))))
	U = aQ
	z = aN
t:
	if U&1 == 0 {
		goto h
	}
	if z == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 99943
	Fn52178(m, 3999, 0, c+32)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
m:
	if l == 0 {
		goto f
	}
	y = 0
	aD = Fn24115(m, l0, 1003, y, y, 394007, y)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto f
n:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	if av != 0 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 21923
	Fn52178(m, 1235, 0, c+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	N = 1
	*B(p.Add(a, v(u(l2))+26)) = b(N)
	t = N
	goto e
u:
	ax = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6292, 1))) = b(ax)
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 8))) = G
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 1))) = b(x)
	*I(p.Add(a, v(u(c))+92)) = x
	*I(p.Add(a, v(u(c))+88)) = 15060140
	*I(p.Add(a, v(u(c))+84)) = x
	*I(p.Add(a, v(u(c))+56)) = 10230660
	*I(p.Add(a, v(u(l2))+28)) = c + 56
	ay = Fn27413(m, l2, l0)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		goto o
	}
	aA = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = 10230660
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 1))))
	if aB != 1 {
		goto v
	}
	O = 0
	*I(p.Add(a, v(u(c))+92)) = O
	*B(p.Add(a, v(u(c))+96)) = b(O)
	aC = *I(p.Add(a, v(u(c))+80))
	Fn9058(m, aC)
	a = m.M
v:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
	goto a
r:
	R = 99863
	goto s
h:
	aS = base.B2i32(l0 != l1)
	if l0 != l1 {
		goto w
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	if V != 0 {
		n = V
		goto x
	}
	aT = *I(p.Add(a, v(u(l2))+12))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 540, 4)))
	n = aU
x:
	if K&1 != 0 {
		goto y
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Z = aV
	r = n
z:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 4)))
	a9 = m.T0[a8].(func(*base.Module, i) i)(m, r)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto A
	}
	g = r
i:
	bg = *I(p.Add(a, v(u(l0))+1024))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 1168, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 16, 4)))
	bj = m.T0[bi].(func(*base.Module, i, i) i)(m, aa, g)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto B
	}
	ab = *I(p.Add(a, v(u(l0))+1024))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 64, 4)))
	am = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 96, 8))) = am
	*J(p.Add(a, base.MemoryEA(m, v(u(ac+104)), 0, 8))) = am
	if z != 0 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = 7
	*I(p.Add(a, v(u(c))+56)) = 10230780
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	*I(p.Add(a, v(u(c))+72)) = bl
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 1168, 4)))
	*I(p.Add(a, v(u(c))+76)) = bm
	bn = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 1))) = b(bn)
	bo = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+68)) = bo
	*I(p.Add(a, v(u(c))+60)) = l0
	*I(p.Add(a, v(u(c))+64)) = l1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 85, 1))) = b(aS)
	bp = Fn21409(m, c+56)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	E = bp
D:
	if l0 != l1 {
		goto d
	}
	if E != 0 {
		goto d
	}
	if K&1 != 0 {
		goto d
	}
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 1))) = b(ad)
	*I(p.Add(a, v(u(c))+68)) = 1024
	*I(p.Add(a, v(u(c))+64)) = 15060140
	*I(p.Add(a, v(u(c))+60)) = ad
	*I(p.Add(a, v(u(c))+56)) = c + 73
	Fn21415(m, l1, l2, c+56)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto g
	}
	bw = Fn9813(m, c+56, 0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto g
	}
	F = 0
	by = *I(p.Add(a, v(u(c))+56))
	bz = Fn24115(m, l0, 1003, F, F, by, F)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto g
	}
	bE = i(*B(p.Add(a, v(u(c))+72)))
	if bE != 1 {
		goto d
	}
	af = 0
	*I(p.Add(a, v(u(c))+68)) = af
	*B(p.Add(a, v(u(c))+72)) = b(af)
	bF = *I(p.Add(a, v(u(c))+56))
	Fn9058(m, bF)
	a = m.M
d:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if E == 0 {
		goto E
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 52, 4)))
	m.T0[bG].(func(*base.Module, i, i))(m, g, l0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
c:
	bu = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	goto a
C:
	bs = Fn21411(m, l0, l1, l2)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto c
	}
	E = bs
	goto D
F:
	Fn10997(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	q = *I(p.Add(a, v(u(l0))+12))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	C = *I(p.Add(a, v(u(q))+4))
	if u(a2-C) < 40 {
		goto G
	}
	*I(p.Add(a, v(u(q))+4)) = C + 40
	d = C
H:
	if d == 0 {
		goto b
	}
	X = *I(p.Add(a, v(u(h))+1168))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 1))))
	if a6 == 0 {
		goto F
	}
	bT = *J(p.Add(a, v(u(X))+8))
	a7 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 1))) = b(a7)
	ak = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = ak
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = n
	*I(p.Add(a, v(u(d))+4)) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = bT
	Y = 10229376
	*I(p.Add(a, u(d))) = Y
	Z = Y
	r = d
	goto z
w:
	o = *I(p.Add(a, v(u(l0))+12))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	A = *I(p.Add(a, v(u(o))+4))
	if u(aW-A) < 32 {
		goto I
	}
	*I(p.Add(a, v(u(o))+4)) = A + 32
	e = A
J:
	if e == 0 {
		goto b
	}
	aj = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8))) = aj
	W = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e+20)), 0, 4))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 8))) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 1))) = b(W)
	*I(p.Add(a, u(e))) = 10269440
	a0 = *I(p.Add(a, v(u(l0))+1024))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 64, 4)))
	*I(p.Add(a, v(u(e))+4)) = a1
	g = e
	goto i
I:
	aX = Fn52150(m, o, 32)
	a = m.M
	aY = m.ExcPending
	if aY == 0 {
		e = aX
		goto J
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	a3 = Fn52150(m, q, 40)
	a = m.M
	a4 = m.ExcPending
	if a4 == 0 {
		d = a3
		goto H
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	s = *I(p.Add(a, v(u(l0))+12))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	D = *I(p.Add(a, v(u(s))+4))
	if u(bb-D) < 32 {
		goto K
	}
	*I(p.Add(a, v(u(s))+4)) = D + 32
	f = D
L:
	if f == 0 {
		goto b
	}
	al = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = al
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4))) = r
	*I(p.Add(a, u(f))) = 10229644
	*I(p.Add(a, v(u(f))+4)) = l2
	bf = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 1))) = b(bf)
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = al
	g = f
	goto i
K:
	bc = Fn52150(m, s, 32)
	a = m.M
	bd = m.ExcPending
	if bd == 0 {
		f = bc
		goto L
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	goto a
g:
	bB = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 1))))
	if bC != 1 {
		goto M
	}
	ae = 0
	*I(p.Add(a, v(u(c))+68)) = ae
	*B(p.Add(a, v(u(c))+72)) = b(ae)
	bD = *I(p.Add(a, v(u(c))+56))
	Fn9058(m, bD)
	a = m.M
M:
	{
		m.ExcTag = u(bB)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto a
E:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 44, 4)))
	bJ = m.T0[bI].(func(*base.Module, i, i) i)(m, g, l0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	t = 0
	goto e
}
func Fn22260(m *base.Module, l0 int32) {
	var a1 u
	a := m.M
	var a2, b, ag, ah, F, t, a3, ai, a4, a5, a6, a7, w, a8, aj, x i
	var ak, al, am, an, a9, ao, G, ba, y, H, z, K, A, ap, q, bb i
	var aq, L, ar, N, bc, bd, be, bf, c, bg, bh, bi, bj, as, bk, bl i
	var bm, bn, at, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA i
	var bB, bC, bD, bE, bF, n, g, bG, h, bH, bI, O, au, bJ, P, av i
	var l, aw, Q, bK, bL, bM, ax, o, bN, R, T, bO, bP, V, ay, C i
	var az, W, aA, X, bQ, Y, Z, bR, aa, ab, bS, bT, bU, bV, aB, aC i
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, D, aD, b8, aE i
	var b9, aF, r, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, aG, ac, ad i
	var ck, ae, aH, cl, aI, cm, cn, co, cp, aJ, cq, cr, cs, ct, cu, cv i
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, d, cI, cJ, cK i
	var cL, aK, cM, cN, cO, cP, aL, cQ, cR, cS, cT, cU, cV, cW, cX, cY i
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, aM, c9, da, db, dc, aN i
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds i
	var dt, du, e, dv, dw, dx, dy, aO, dz, dA, dB, dC, aP, dD, dE, dF i
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, aQ, dT, dU i
	var dV, dW, aR, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 i
	var ea, eb, ec, aS, ed, f, ee, ef, eg, eh, aT, ei, ej, ek, el, aU i
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB i
	var aV, eC, eD, eE, eF, aW, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP i
	var eQ, eR, eS, eT, eU, eV, aX, eW, eX, E, aY, eY, aZ, eZ, a0, s i
	var e0, e1 i
	var af, e2, e3, e4, e5, e6, e7, e8 j
	_, _, _, _, _, _, _ = a5, a6, bd, be, bW, bZ, cc
	a2 = m.G0
	b = a2 - 272
	m.G0 = b
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 264, 8))) = af
	ag = b + 264
	*I(p.Add(a, v(u(b))+260)) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(b+248)), 0, 8))) = af
	*J(p.Add(a, v(u(b))+240)) = af
	*I(p.Add(a, v(u(b))+256)) = 1065353216
	ah = l0 + 152
l:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if F != 0 {
		goto m
	}
	*I(p.Add(a, v(u(b))+236)) = b + 260
	t = l0 + 304
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if a3&15 != 0 {
		goto n
	}
	ai = 0
	a4 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(4), 4))), base.Ui32(ai), base.Ui32(i(10))))
	if a4 == ai {
		goto o
	}
n:
	a5 = Fn9547(m, t, 0)
	a = m.M
o:
	a6 = Fn9559(m, 17820816, 0)
	a = m.M
	a7 = *I(p.Add(a, v(u(b))+248))
	w = a7
p:
	if w != 0 {
		goto q
	}
	a8 = *I(p.Add(a, v(u(b))+252))
	if a8 == 0 {
		goto r
	}
	aj = *I(p.Add(a, v(u(b))+248))
	if aj == 0 {
		goto s
	}
	x = aj
t:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn9757(m, x+8)
	a = m.M
	Fn9018(m, x, 72)
	a = m.M
	if ak != 0 {
		x = ak
		goto t
	}
s:
	al = 0
	*I(p.Add(a, v(u(b))+248)) = al
	am = *I(p.Add(a, v(u(b))+244))
	if am == al {
		goto d
	}
	an = am << 2
	if an == 0 {
		goto d
	}
	a9 = *I(p.Add(a, v(u(b))+240))
	base.MemoryFill(m, a9, i(0), an)
d:
	*I(p.Add(a, v(u(b))+252)) = 0
r:
	ao = l0 + 124
u:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if G != 0 {
		goto v
	}
	ba = *I(p.Add(a, v(u(b))+248))
	y = ba
w:
	if y != 0 {
		goto x
	}
	H = l0 + 68
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if z != 0 {
		goto y
	}
	K = l0 + 12
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if A != 0 {
		goto z
	}
	ap = 17820816
A:
	a1++
	if a1&16383 == 0 {
		base.SpinRelax()
	}
	q = *I(p.Add(a, base.MemoryEA(m, 17820816, 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, 17820816, 4, 4)))
	aq = 0
	L = q & 2147483647
	if L == 1 {
		goto B
	}
	ar = q + -1
C:
	if L == 2147483647 {
		goto D
	}
	N = ar
E:
	bc = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ap, i(0), 4))), base.Ui32(q), base.Ui32(N)))
	if q != bc {
		goto A
	}
	if N != 0 {
		goto g
	}
	if bb != 0 {
		goto F
	}
	if -1 < q {
		goto g
	}
F:
	bd = Fn9368(m, ap, L)
	a = m.M
g:
	be = Fn9550(m, t)
	a = m.M
	bf = *I(p.Add(a, v(u(b))+260))
	n = bf
h:
	if n == ag {
		goto G
	}
	g = Fn22287(m, b+88, n+16)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	h = Fn9626(m, b+8)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	O = 0
	au = Fn64572(m, bI, 65536, O, O)
	a = m.M
	if au == O {
		goto H
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = 2
H:
	bJ = *I(p.Add(a, u(h)))
	P = 0
	av = Fn64572(m, bJ, 2, P, P)
	a = m.M
	if av == P {
		goto I
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = 13767
I:
	l = 38
J:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[1]))), 0, 1))))
	if aw == 47 {
		goto i
	}
	if aw == 92 {
		goto i
	}
	l = l + -1
	goto J
a:
	eX = i(m.ExcTag)
	e8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = b + 240
	aY = 0
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	Fn22281(m, eY)
	a = m.M
	aZ = *I(p.Add(a, u(E)))
	*I(p.Add(a, u(E))) = aY
	if aZ == aY {
		goto K
	}
	eZ = *I(p.Add(a, v(u(E))+4))
	Fn9018(m, aZ, eZ<<2)
	a = m.M
K:
	a0 = b + 260
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 264, 4)))
	if s == 0 {
		goto L
	}
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn15228(m, a0, e0)
	a = m.M
	e1 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	Fn15228(m, a0, e1)
	a = m.M
	Fn15483(m, s+16)
	a = m.M
	Fn9018(m, s, 40)
	a = m.M
L:
	{
		m.ExcTag = u(eX)
		m.ExcVals[0] = v(e8)
		m.ExcPending = 1
	}
	return
m:
	aX = F + 8
	Fn22295(m, b+88, b+240, aX, aX)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	ah = F
	goto l
q:
	f = Fn22292(m, b+88, w+8)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+232)) = 10268076
	*I(p.Add(a, v(u(b))+228)) = 13277
	*I(p.Add(a, v(u(b))+216)) = 10268152
	*I(p.Add(a, v(u(b))+212)) = 13278
	*I(p.Add(a, v(u(b))+204)) = l0
	*I(p.Add(a, v(u(b))+220)) = b + 240
	Fn22285(m, b+236, b+220, b+204, f)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto M
	}
	eB = *I(p.Add(a, v(u(b))+216))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(eB)), 4, 4)))
	if aV == 0 {
		goto N
	}
	eC = *I(p.Add(a, v(u(b))+204))
	m.T0[aV].(func(*base.Module, i))(m, eC)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto O
	}
N:
	eF = *I(p.Add(a, v(u(b))+232))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(eF)), 4, 4)))
	if aW == 0 {
		goto P
	}
	eG = *I(p.Add(a, v(u(b))+220))
	m.T0[aW].(func(*base.Module, i))(m, eG)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto Q
	}
P:
	eJ = i(*S(p.Add(a, v(u(b))+143)))
	if -1 < eJ {
		goto R
	}
	eK = *I(p.Add(a, v(u(b))+132))
	eL = *I(p.Add(a, v(u(b))+140))
	Fn9018(m, eK, eL&2147483647)
	a = m.M
R:
	eM = i(*S(p.Add(a, v(u(b))+131)))
	if -1 < eM {
		goto S
	}
	eN = *I(p.Add(a, v(u(b))+120))
	eO = *I(p.Add(a, v(u(b))+128))
	Fn9018(m, eN, eO&2147483647)
	a = m.M
S:
	eP = i(*S(p.Add(a, v(u(b))+111)))
	if -1 < eP {
		goto T
	}
	eQ = *I(p.Add(a, v(u(b))+100))
	eR = *I(p.Add(a, v(u(b))+108))
	Fn9018(m, eQ, eR&2147483647)
	a = m.M
T:
	eS = i(*S(p.Add(a, v(u(b))+99)))
	if -1 < eS {
		goto U
	}
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	eU = *I(p.Add(a, v(u(b))+96))
	Fn9018(m, eT, eU&2147483647)
	a = m.M
U:
	eV = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	w = eV
	goto p
v:
	aS = G + 8
	Fn22295(m, b+88, b+240, aS, aS)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ao = G
	goto u
x:
	e = Fn22292(m, b+88, y+8)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+200)) = 10268228
	*I(p.Add(a, v(u(b))+196)) = 13275
	*I(p.Add(a, v(u(b))+184)) = 10268304
	*I(p.Add(a, v(u(b))+180)) = 13276
	*I(p.Add(a, v(u(b))+172)) = l0
	*I(p.Add(a, v(u(b))+188)) = b + 240
	Fn22285(m, b+236, b+188, b+172, e)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto V
	}
	dS = *I(p.Add(a, v(u(b))+184))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(dS)), 4, 4)))
	if aQ == 0 {
		goto W
	}
	dT = *I(p.Add(a, v(u(b))+172))
	m.T0[aQ].(func(*base.Module, i))(m, dT)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto X
	}
W:
	dW = *I(p.Add(a, v(u(b))+200))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(dW)), 4, 4)))
	if aR == 0 {
		goto Y
	}
	dX = *I(p.Add(a, v(u(b))+188))
	m.T0[aR].(func(*base.Module, i))(m, dX)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto Z
	}
Y:
	d0 = i(*S(p.Add(a, v(u(b))+143)))
	if -1 < d0 {
		goto aa
	}
	d1 = *I(p.Add(a, v(u(b))+132))
	d2 = *I(p.Add(a, v(u(b))+140))
	Fn9018(m, d1, d2&2147483647)
	a = m.M
aa:
	d3 = i(*S(p.Add(a, v(u(b))+131)))
	if -1 < d3 {
		goto ab
	}
	d4 = *I(p.Add(a, v(u(b))+120))
	d5 = *I(p.Add(a, v(u(b))+128))
	Fn9018(m, d4, d5&2147483647)
	a = m.M
ab:
	d6 = i(*S(p.Add(a, v(u(b))+111)))
	if -1 < d6 {
		goto ac
	}
	d7 = *I(p.Add(a, v(u(b))+100))
	d8 = *I(p.Add(a, v(u(b))+108))
	Fn9018(m, d7, d8&2147483647)
	a = m.M
ac:
	d9 = i(*S(p.Add(a, v(u(b))+99)))
	if -1 < d9 {
		goto ad
	}
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	eb = *I(p.Add(a, v(u(b))+96))
	Fn9018(m, ea, eb&2147483647)
	a = m.M
ad:
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	y = ec
	goto w
y:
	d = Fn22282(m, b+88, z+8)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+84)) = 10268380
	*I(p.Add(a, v(u(b))+80)) = 13273
	*I(p.Add(a, v(u(b))+72)) = l0
	*I(p.Add(a, v(u(b))+68)) = 10268456
	*I(p.Add(a, v(u(b))+64)) = 13274
	*I(p.Add(a, v(u(b))+56)) = l0
	Fn22285(m, b+236, b+72, b+56, b+104)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto ae
	}
	c8 = *I(p.Add(a, v(u(b))+68))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 4, 4)))
	if aM == 0 {
		goto af
	}
	c9 = *I(p.Add(a, v(u(b))+56))
	m.T0[aM].(func(*base.Module, i))(m, c9)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto ag
	}
af:
	dc = *I(p.Add(a, v(u(b))+84))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(dc)), 4, 4)))
	if aN == 0 {
		goto ah
	}
	dd = *I(p.Add(a, v(u(b))+72))
	m.T0[aN].(func(*base.Module, i))(m, dd)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto ai
	}
ah:
	dg = i(*S(p.Add(a, v(u(b))+159)))
	if -1 < dg {
		goto aj
	}
	dh = *I(p.Add(a, v(u(b))+148))
	di = *I(p.Add(a, v(u(b))+156))
	Fn9018(m, dh, di&2147483647)
	a = m.M
aj:
	dj = i(*S(p.Add(a, v(u(b))+147)))
	if -1 < dj {
		goto ak
	}
	dk = *I(p.Add(a, v(u(b))+136))
	dl = *I(p.Add(a, v(u(b))+144))
	Fn9018(m, dk, dl&2147483647)
	a = m.M
ak:
	dm = i(*S(p.Add(a, v(u(b))+127)))
	if -1 < dm {
		goto al
	}
	dn = *I(p.Add(a, v(u(b))+116))
	do = *I(p.Add(a, v(u(b))+124))
	Fn9018(m, dn, do&2147483647)
	a = m.M
al:
	dp = i(*S(p.Add(a, v(u(b))+115)))
	if -1 < dp {
		goto am
	}
	dq = *I(p.Add(a, v(u(b))+104))
	dr = *I(p.Add(a, v(u(b))+112))
	Fn9018(m, dq, dr&2147483647)
	a = m.M
am:
	ds = i(*S(p.Add(a, v(u(b))+99)))
	if -1 < ds {
		H = z
		goto e
	}
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	du = *I(p.Add(a, v(u(b))+96))
	Fn9018(m, dt, du&2147483647)
	a = m.M
	H = z
	goto e
an:
	cl = *I(p.Add(a, v(u(b))+36))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 4, 4)))
	if aI == 0 {
		goto ao
	}
	cm = *I(p.Add(a, v(u(b))+24))
	m.T0[aI].(func(*base.Module, i))(m, cm)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto ap
	}
ao:
	cp = *I(p.Add(a, v(u(b))+52))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 4, 4)))
	if aJ == 0 {
		goto aq
	}
	cq = *I(p.Add(a, v(u(b))+40))
	m.T0[aJ].(func(*base.Module, i))(m, cq)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto ar
	}
aq:
	ct = i(*S(p.Add(a, v(u(b))+159)))
	if -1 < ct {
		goto as
	}
	cu = *I(p.Add(a, v(u(b))+148))
	cv = *I(p.Add(a, v(u(b))+156))
	Fn9018(m, cu, cv&2147483647)
	a = m.M
as:
	cw = i(*S(p.Add(a, v(u(b))+147)))
	if -1 < cw {
		goto at
	}
	cx = *I(p.Add(a, v(u(b))+136))
	cy = *I(p.Add(a, v(u(b))+144))
	Fn9018(m, cx, cy&2147483647)
	a = m.M
at:
	cz = i(*S(p.Add(a, v(u(b))+127)))
	if -1 < cz {
		goto au
	}
	cA = *I(p.Add(a, v(u(b))+116))
	cB = *I(p.Add(a, v(u(b))+124))
	Fn9018(m, cA, cB&2147483647)
	a = m.M
au:
	cC = i(*S(p.Add(a, v(u(b))+115)))
	if -1 < cC {
		goto av
	}
	cD = *I(p.Add(a, v(u(b))+104))
	cE = *I(p.Add(a, v(u(b))+112))
	Fn9018(m, cD, cE&2147483647)
	a = m.M
av:
	cF = i(*S(p.Add(a, v(u(b))+99)))
	if -1 < cF {
		K = A
		goto f
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	cH = *I(p.Add(a, v(u(b))+96))
	Fn9018(m, cG, cH&2147483647)
	a = m.M
	K = A
	goto f
z:
	c = Fn22282(m, b+88, A+8)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+52)) = 10268532
	*I(p.Add(a, v(u(b))+48)) = 13271
	*I(p.Add(a, v(u(b))+40)) = l0
	*I(p.Add(a, v(u(b))+36)) = 10268608
	*I(p.Add(a, v(u(b))+32)) = 13272
	*I(p.Add(a, v(u(b))+24)) = l0
	Fn22285(m, b+236, b+40, b+24, b+104)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto aw
	}
	goto an
B:
	ar = aq
	goto C
D:
	N = aq
	goto E
aw:
	bi = i(m.ExcTag)
	e2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 4, 4)))
	if as == 0 {
		goto ax
	}
	bk = *I(p.Add(a, v(u(b))+24))
	m.T0[as].(func(*base.Module, i))(m, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto ay
	}
ax:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 4, 4)))
	if at == 0 {
		goto az
	}
	bo = *I(p.Add(a, v(u(b))+40))
	m.T0[at].(func(*base.Module, i))(m, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto aA
	}
az:
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 71, 1))))
	if -1 < br {
		goto aB
	}
	bs = *I(p.Add(a, v(u(c))+60))
	bt = *I(p.Add(a, v(u(c))+68))
	Fn9018(m, bs, bt&2147483647)
	a = m.M
aB:
	bu = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < bu {
		goto aC
	}
	bv = *I(p.Add(a, v(u(c))+48))
	bw = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, bv, bw&2147483647)
	a = m.M
aC:
	bx = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < bx {
		goto aD
	}
	by = *I(p.Add(a, v(u(c))+28))
	bz = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, by, bz&2147483647)
	a = m.M
aD:
	bA = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < bA {
		goto aE
	}
	bB = *I(p.Add(a, v(u(c))+16))
	bC = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, bB, bC&2147483647)
	a = m.M
aE:
	bD = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < bD {
		goto aF
	}
	bE = *I(p.Add(a, u(c)))
	bF = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bE, bF&2147483647)
	a = m.M
aF:
	{
		m.ExcTag = u(bi)
		m.ExcVals[0] = v(e2)
		m.ExcPending = 1
	}
	goto a
ay:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	cc = Fn9629(m, h)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = i(*S(p.Add(a, v(u(b))+111)))
	if -1 < ce {
		goto aH
	}
	cf = *I(p.Add(a, v(u(b))+100))
	cg = *I(p.Add(a, v(u(b))+108))
	Fn9018(m, cf, cg&2147483647)
	a = m.M
aH:
	ch = i(*S(p.Add(a, v(u(b))+99)))
	if -1 < ch {
		goto aI
	}
	ci = *I(p.Add(a, u(g)))
	cj = *I(p.Add(a, v(u(b))+96))
	Fn9018(m, ci, cj&2147483647)
	a = m.M
aI:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if aG != 0 {
		goto aJ
	}
	ac = n
aK:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if base.B2i32(ac == ck) == 0 {
		ac = ad
		goto aK
	}
	n = ad
	goto h
G:
	D = b + 240
	aD = 0
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	Fn22281(m, b8)
	a = m.M
	aE = *I(p.Add(a, u(D)))
	*I(p.Add(a, u(D))) = aD
	if aE == aD {
		goto aL
	}
	b9 = *I(p.Add(a, v(u(D))+4))
	Fn9018(m, aE, b9<<2)
	a = m.M
aL:
	aF = b + 260
	r = *I(p.Add(a, v(u(b))+264))
	if r == 0 {
		goto aM
	}
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn15228(m, aF, ca)
	a = m.M
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	Fn15228(m, aF, cb)
	a = m.M
	Fn15483(m, r+16)
	a = m.M
	Fn9018(m, r, 40)
	a = m.M
aM:
	m.G0 = b + 272
	return
b:
	b1 = i(m.ExcTag)
	e4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	b2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 23, 1))))
	if -1 < b2 {
		goto aN
	}
	b3 = *I(p.Add(a, v(u(g))+12))
	b4 = *I(p.Add(a, v(u(g))+20))
	Fn9018(m, b3, b4&2147483647)
	a = m.M
aN:
	b5 = i(*S(p.Add(a, v(u(g))+11)))
	if -1 < b5 {
		goto aO
	}
	b6 = *I(p.Add(a, u(g)))
	b7 = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, b6, b7&2147483647)
	a = m.M
aO:
	{
		m.ExcTag = u(b1)
		m.ExcVals[0] = v(e4)
		m.ExcPending = 1
	}
	goto a
i:
	Q = 0
	if l == 28 {
		goto aP
	}
	if l != 18 {
		o = Q
		goto c
	}
aP:
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[2]))), 0, 1))))
	if bK != 112 {
		o = Q
		goto c
	}
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[3]))), 0, 1))))
	if bL != 108 {
		o = Q
		goto c
	}
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[4]))), 0, 1))))
	if bM == 95 {
		goto aQ
	}
	ax = 0
aR:
	o = ax
c:
	if o == 0 {
		goto j
	}
	bN = *I(p.Add(a, u(h)))
	R = 0
	T = Fn64572(m, bN, 512, R, R)
	a = m.M
	if T == R {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = o
	bO = Fn9478(m, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = bO
j:
	bP = *I(p.Add(a, u(h)))
	V = 0
	ay = Fn64572(m, bP, 128, V, V)
	a = m.M
	if ay == V {
		goto aS
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8))) = 1881
aS:
	C = 38
aT:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+i(k[1]))), 0, 1))))
	if az == 47 {
		goto k
	}
	if az == 92 {
		goto k
	}
	W = -1
	aA = C + W
	if aA != W {
		C = aA
		goto aT
	}
	X = W
aU:
	bQ = *I(p.Add(a, u(h)))
	Y = 0
	Z = Fn64572(m, bQ, 64, Y, Y)
	a = m.M
	if Z == Y {
		goto aV
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = 37 - X
	*I(p.Add(a, u(Z))) = X + 515360
aV:
	bR = *I(p.Add(a, u(h)))
	aa = 0
	ab = Fn64572(m, bR, 256, aa, aa)
	a = m.M
	if ab == aa {
		goto aW
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = 12
	*I(p.Add(a, u(ab))) = 147230
aW:
	bS = *I(p.Add(a, v(u(b))+100))
	bT = i(*S(p.Add(a, v(u(b))+111)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bV = i(*S(p.Add(a, v(u(b))+99)))
	if bV < 0 {
		goto aX
	}
	aB = g
aY:
	*I(p.Add(a, v(u(b))+4)) = aB
	if bT < 0 {
		goto aZ
	}
	aC = b + 100
a0:
	*I(p.Add(a, u(b))) = aC
	bW = Fn9627(m, h, 13767, b)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a1
	}
	goto aG
aQ:
	ax = 305676
	goto aR
a1:
	bY = i(m.ExcTag)
	e3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bZ = Fn9629(m, h)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	{
		m.ExcTag = u(bY)
		m.ExcVals[0] = v(e3)
		m.ExcPending = 1
	}
	goto b
k:
	X = C
	goto aU
aX:
	aB = bU
	goto aY
aZ:
	aC = bS
	goto a0
aJ:
	ae = aG
a2:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if aH != 0 {
		ae = aH
		goto a2
	}
	n = ae
	goto h
ap:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	cK = i(m.ExcTag)
	e5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 4, 4)))
	if aK == 0 {
		goto a3
	}
	cM = *I(p.Add(a, v(u(b))+56))
	m.T0[aK].(func(*base.Module, i))(m, cM)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a4
	}
a3:
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 4, 4)))
	if aL == 0 {
		goto a5
	}
	cQ = *I(p.Add(a, v(u(b))+72))
	m.T0[aL].(func(*base.Module, i))(m, cQ)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a6
	}
a5:
	cT = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 71, 1))))
	if -1 < cT {
		goto a7
	}
	cU = *I(p.Add(a, v(u(d))+60))
	cV = *I(p.Add(a, v(u(d))+68))
	Fn9018(m, cU, cV&2147483647)
	a = m.M
a7:
	cW = i(*S(p.Add(a, v(u(d))+59)))
	if -1 < cW {
		goto a8
	}
	cX = *I(p.Add(a, v(u(d))+48))
	cY = *I(p.Add(a, v(u(d))+56))
	Fn9018(m, cX, cY&2147483647)
	a = m.M
a8:
	cZ = i(*S(p.Add(a, v(u(d))+39)))
	if -1 < cZ {
		goto a9
	}
	c0 = *I(p.Add(a, v(u(d))+28))
	c1 = *I(p.Add(a, v(u(d))+36))
	Fn9018(m, c0, c1&2147483647)
	a = m.M
a9:
	c2 = i(*S(p.Add(a, v(u(d))+27)))
	if -1 < c2 {
		goto ba
	}
	c3 = *I(p.Add(a, v(u(d))+16))
	c4 = *I(p.Add(a, v(u(d))+24))
	Fn9018(m, c3, c4&2147483647)
	a = m.M
ba:
	c5 = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < c5 {
		goto bb
	}
	c6 = *I(p.Add(a, u(d)))
	c7 = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, c6, c7&2147483647)
	a = m.M
bb:
	{
		m.ExcTag = u(cK)
		m.ExcVals[0] = v(e5)
		m.ExcPending = 1
	}
	goto a
a4:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	dx = i(m.ExcTag)
	e6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(dy)), 4, 4)))
	if aO == 0 {
		goto bc
	}
	dz = *I(p.Add(a, v(u(b))+172))
	m.T0[aO].(func(*base.Module, i))(m, dz)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto bd
	}
bc:
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(dC)), 4, 4)))
	if aP == 0 {
		goto be
	}
	dD = *I(p.Add(a, v(u(b))+188))
	m.T0[aP].(func(*base.Module, i))(m, dD)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto bf
	}
be:
	dG = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 55, 1))))
	if -1 < dG {
		goto bg
	}
	dH = *I(p.Add(a, v(u(e))+44))
	dI = *I(p.Add(a, v(u(e))+52))
	Fn9018(m, dH, dI&2147483647)
	a = m.M
bg:
	dJ = i(*S(p.Add(a, v(u(e))+43)))
	if -1 < dJ {
		goto bh
	}
	dK = *I(p.Add(a, v(u(e))+32))
	dL = *I(p.Add(a, v(u(e))+40))
	Fn9018(m, dK, dL&2147483647)
	a = m.M
bh:
	dM = i(*S(p.Add(a, v(u(e))+23)))
	if -1 < dM {
		goto bi
	}
	dN = *I(p.Add(a, v(u(e))+12))
	dO = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, dN, dO&2147483647)
	a = m.M
bi:
	dP = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < dP {
		goto bj
	}
	dQ = *I(p.Add(a, u(e)))
	dR = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, dQ, dR&2147483647)
	a = m.M
bj:
	{
		m.ExcTag = u(dx)
		m.ExcVals[0] = v(e6)
		m.ExcPending = 1
	}
	goto a
bd:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	eg = i(m.ExcTag)
	e7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 216, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(eh)), 4, 4)))
	if aT == 0 {
		goto bk
	}
	ei = *I(p.Add(a, v(u(b))+204))
	m.T0[aT].(func(*base.Module, i))(m, ei)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto bl
	}
bk:
	el = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(el)), 4, 4)))
	if aU == 0 {
		goto bm
	}
	em = *I(p.Add(a, v(u(b))+220))
	m.T0[aU].(func(*base.Module, i))(m, em)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto bn
	}
bm:
	ep = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 55, 1))))
	if -1 < ep {
		goto bo
	}
	eq = *I(p.Add(a, v(u(f))+44))
	er = *I(p.Add(a, v(u(f))+52))
	Fn9018(m, eq, er&2147483647)
	a = m.M
bo:
	es = i(*S(p.Add(a, v(u(f))+43)))
	if -1 < es {
		goto bp
	}
	et = *I(p.Add(a, v(u(f))+32))
	eu = *I(p.Add(a, v(u(f))+40))
	Fn9018(m, et, eu&2147483647)
	a = m.M
bp:
	ev = i(*S(p.Add(a, v(u(f))+23)))
	if -1 < ev {
		goto bq
	}
	ew = *I(p.Add(a, v(u(f))+12))
	ex = *I(p.Add(a, v(u(f))+20))
	Fn9018(m, ew, ex&2147483647)
	a = m.M
bq:
	ey = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < ey {
		goto br
	}
	ez = *I(p.Add(a, u(f)))
	eA = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ez, eA&2147483647)
	a = m.M
br:
	{
		m.ExcTag = u(eg)
		m.ExcVals[0] = v(e7)
		m.ExcPending = 1
	}
	goto a
bl:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn26797(m *base.Module, l0 int32, l1 int32) int32 {
	var ad u
	a := m.M
	var bD, e, ae, bE, bF, bG, bH, az, bI, bJ, y, bK, bL, bM, bN, bO i
	var bP, bQ, bR, bS, bT, aA, D, bU, aB, af, aC, ag, bV, bW, bX, bY i
	var bZ, b0, b1, b2, z, ah, aD, ai, b3, b4, b5, b6, aE, b7, E, L i
	var aF, b8, b9, ca, aj, cb, cc, cd, aG, aH, ce, cf, cg, ch, ci, cj i
	var ck, ak, cl, cm, aI, cn, co, cp, N, cq, cr, cs, ct, cu, aJ, cv i
	var cw, cx, s, cy, O, l, aK, cz, cA, cB, cC, cD, cE, cF, cG, cH i
	var cI, cJ, cK, cL, P, aL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV i
	var cW, cX, cY, Q, aM, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 i
	var da, db, R, aN, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn i
	var do, aO, aP, dp, dq, dr, ds, dt, T, aQ, du, dv, dw, dx, dy, dz i
	var dA, dB, dC, dD, dE, dF, dG, V, aR, dH, dI, dJ, dK, dL, dM, dN i
	var dO, dP, dQ, dR, dS, dT, W, aS, dU, dV, dW, dX, dY, dZ, d0, d1 i
	var d2, d3, d4, d5, aT, d6, d7, aU, d8, d9, aV, ea, eb, ec, q, ed i
	var ee, al, ef, eg, eh, c, aW, aX, ei, aY, ej, ek, am, el, aZ, em i
	var an, en, a0, eo, ao, ep, a1, eq, ap, er, a2, es, a3, a4, aq, et i
	var a5, eu, ar, ev, a6, ew, as, ex, a7, ey, g, ez, eA, h, eB, eC i
	var eD, X, eE, a8, eF, a9, eG, eH, r, n, ba, eI, t, eJ, bb, bc i
	var A, G, eK, at, eL, eM, Y, eN, bd, eO, be, eP, Z, eQ, bf, eR i
	var bg, eS, eT, eU, bh, H, o, eV, au, bi, bj, eW, bk, eX, bl, bm i
	var bn, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, bo, e8, e9, w, fa i
	var C, aa, bp, bq, av, fb, br, ab, bs, fc, aw, fd, fe, ff, fg, fh i
	var bt, bu, K, fi, bv, ax, bw, ay, fj, fk, fl, fm, fn, fo, fp, fq i
	var fr, x, fs, bx, ft, fu, ac i
	var fv, by, bz, fw, fx, fy, fz, fA, fB j
	var bA d
	var bB, bC f
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bG, bW, b0, cj, cD, cJ, cQ, cW, c3, c9, dg, dm, dr, dy, dE, dL
	_, _, _, _, _, _, _, _, _, _ = dR, dY, d4, ed, eE, eN, eQ, fk, fl, fo
	bD = m.G0
	e = bD - 64
	m.G0 = e
	ae = 1
	bE = Fn26796(m, l0, l1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if bE != 0 {
		ac = ae
		goto g
	}
	bG = Fn9563(m, 17906760, 0)
	a = m.M
	bH = *I(p.Add(a, base.MemoryEA(m, 0, 17906796, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	y = Fn9782(m, e+40, bI, bJ)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	bL = Fn26798(m, bH, y)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto v
	}
	bR = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bR {
		goto w
	}
	bS = *I(p.Add(a, u(y)))
	bT = *I(p.Add(a, v(u(y))+8))
	Fn9018(m, bS, bT&2147483647)
	a = m.M
w:
	if bL == 0 {
		goto x
	}
	aA = 17906760
y:
	ad++
	if ad&16383 == 0 {
		base.SpinRelax()
	}
	D = *I(p.Add(a, base.MemoryEA(m, 17906760, 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, 17906760, 4, 4)))
	aB = 0
	af = D & 2147483647
	if af == 1 {
		goto z
	}
	aC = D + -1
A:
	if af == 2147483647 {
		goto B
	}
	ag = aC
C:
	bV = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aA, i(0), 4))), base.Ui32(D), base.Ui32(ag)))
	if D != bV {
		goto y
	}
	if ag != 0 {
		goto i
	}
	if bU != 0 {
		goto D
	}
	if -1 < D {
		goto i
	}
D:
	bW = Fn9368(m, aA, af)
	a = m.M
i:
	bX = *I(p.Add(a, v(u(l0))+20))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = bY
	Fn52178(m, 1476, 0, e+16)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	b0 = Fn28317(m, l1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	Fn24008(m, l1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	ac = ae
g:
	m.G0 = e + 64
	return ac
b:
	return 0
v:
	bN = i(m.ExcTag)
	fv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	bO = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bO {
		goto E
	}
	bP = *I(p.Add(a, u(y)))
	bQ = *I(p.Add(a, v(u(y))+8))
	Fn9018(m, bP, bQ&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(bN)
		m.ExcVals[0] = v(fv)
		m.ExcPending = 1
	}
	goto b
x:
	by = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1440, 8)))
	*J(p.Add(a, v(u(l1))+1440)) = by & -262145
	z = *I(p.Add(a, v(u(l0))+16))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aD = ah + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 344, 4))) = aD
	*I(p.Add(a, v(u(z))+340)) = aD
	bz = by & 262144
	ai = *I(p.Add(a, v(u(z))+4))
	if ai == 0 {
		E = z
		L = ah
		goto j
	}
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 1706, 1))))
	if b3&1 == 0 {
		E = z
		L = ah
		goto j
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 152, 4)))
	m.T0[b5].(func(*base.Module, i))(m, ai)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aE = *I(p.Add(a, v(u(l0))+16))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	E = aE
	L = b7
j:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 304, 4)))
	if aF == 0 {
		goto F
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 56, 4)))
	b9 = *I(p.Add(a, v(u(L))+128))
	base.MemoryCopy(m, b8, b9, aF)
F:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 356, 4)))
	if aj == 0 {
		goto k
	}
	if aj == 0 {
		goto k
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 236, 4)))
	base.MemoryFill(m, cb, i(255), aj)
k:
	cc = *I(p.Add(a, v(u(l0))+16))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 48, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	aH = *I(p.Add(a, v(u(l0))+20))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	cg = *I(p.Add(a, k[5]))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 24, 4)))
	cj = m.T0[ci].(func(*base.Module, i, i, i, i) i)(m, aG, ce, cf, cg)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(l0))+16))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 56, 4)))
	aI = 0
	cn = *I(p.Add(a, v(u(ak))+48))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 4, 4)))
	N = Fn14721(m, cl, cm, aI, cp, -1, aI)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if N == 137 {
		goto l
	}
	if N == 120 {
		goto l
	}
	if N != 0 {
		goto G
	}
	cr = *I(p.Add(a, v(u(l0))+20))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = cs
	Fn52178(m, 1476, 0, e)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
h:
	bt = 1
H:
	if bz == 0 {
		goto I
	}
	fB = *J(p.Add(a, v(u(l1))+1440))
	*J(p.Add(a, v(u(l1))+1440)) = fB | 262144
I:
	bu = 17906760
J:
	ad++
	if ad&16383 == 0 {
		base.SpinRelax()
	}
	K = *I(p.Add(a, base.MemoryEA(m, 17906760, 0, 4)))
	fi = *I(p.Add(a, base.MemoryEA(m, 17906760, 4, 4)))
	bv = 0
	ax = K & 2147483647
	if ax == 1 {
		goto K
	}
	bw = K + -1
L:
	if ax == 2147483647 {
		goto M
	}
	ay = bw
N:
	fj = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, bu, i(0), 4))), base.Ui32(K), base.Ui32(ay)))
	if K != fj {
		goto J
	}
	if ay != 0 {
		goto m
	}
	if fi != 0 {
		goto O
	}
	if -1 < K {
		goto m
	}
O:
	fk = Fn9368(m, bu, ax)
	a = m.M
m:
	if bt == 0 {
		goto P
	}
	fl = Fn28317(m, l1)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto b
	}
	Fn24008(m, l1)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto b
	}
	ac = ae
	goto g
z:
	aC = aB
	goto A
B:
	ag = aB
	goto C
n:
	ff = i(*S(p.Add(a, v(u(h))+11)))
	if -1 < ff {
		goto Q
	}
	fg = *I(p.Add(a, u(h)))
	fh = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, fg, fh&2147483647)
	a = m.M
Q:
	bt = 0
	goto H
d:
	bp = *I(p.Add(a, u(g)))
	bq = bp + aa<<2
	av = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4)))
	if av != 0 {
		goto R
	}
	fb = *I(p.Add(a, v(u(g))+12))
	*I(p.Add(a, u(o))) = fb
	*I(p.Add(a, v(u(g))+12)) = o
	*I(p.Add(a, u(bq))) = g + 12
	br = *I(p.Add(a, u(o)))
	if br == 0 {
		goto o
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 4, 4)))
	bs = C + -1
	if C&bs != 0 {
		goto S
	}
	aw = ab & bs
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(bp+aw<<2)), 0, 4))) = o
o:
	fe = *I(p.Add(a, v(u(g))+20))
	*I(p.Add(a, v(u(g))+20)) = fe + 1
	goto n
T:
	w = *I(p.Add(a, v(u(g))+4))
	if w&(w+-1) != 0 {
		goto U
	}
	C = w
	aa = (w + -1) & r
	goto d
a:
	e9 = i(m.ExcTag)
	fz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	if bz == 0 {
		goto V
	}
	fA = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1440, 8)))
	*J(p.Add(a, v(u(l1))+1440)) = fA | 262144
V:
	{
		m.ExcTag = u(e9)
		m.ExcVals[0] = v(fz)
		m.ExcPending = 1
	}
	goto b
l:
	s = *I(p.Add(a, v(u(l0))+16))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 48, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 4, 4)))
	l = *I(p.Add(a, v(u(l0))+20))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if aK == 0 {
		goto W
	}
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	cA = *I(p.Add(a, k[5]))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 24, 4)))
	cD = m.T0[cC].(func(*base.Module, i, i, i, i) i)(m, O, aK, cz, cA)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
X:
	cL = *I(p.Add(a, v(u(s))+48))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 8, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	if aL == 0 {
		goto Y
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	cN = *I(p.Add(a, k[5]))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 24, 4)))
	cQ = m.T0[cP].(func(*base.Module, i, i, i, i) i)(m, P, aL, cM, cN)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
Z:
	cY = *I(p.Add(a, v(u(s))+48))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 12, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	if aM == 0 {
		goto aa
	}
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	c0 = *I(p.Add(a, k[5]))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 24, 4)))
	c3 = m.T0[c2].(func(*base.Module, i, i, i, i) i)(m, Q, aM, cZ, c0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
ab:
	db = *I(p.Add(a, v(u(s))+48))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 16, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 4)))
	if aN == 0 {
		goto ac
	}
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	dd = *I(p.Add(a, k[5]))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(de)), 24, 4)))
	dg = m.T0[df].(func(*base.Module, i, i, i, i) i)(m, R, aN, dc, dd)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
ad:
	do = *I(p.Add(a, v(u(s))+48))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 20, 4)))
	aP = *I(p.Add(a, v(u(l))+8))
	if aP == -1 {
		goto ae
	}
	bA = base.F64_convert_i32_s(aP)
af:
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(dp)), 28, 4)))
	dr = m.T0[dq].(func(*base.Module, i, d) i)(m, aO, bA)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = *I(p.Add(a, v(u(s))+48))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(dt)), 24, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 52, 4)))
	if aQ == 0 {
		goto ag
	}
	du = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 4)))
	dv = *I(p.Add(a, k[5]))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(dw)), 24, 4)))
	dy = m.T0[dx].(func(*base.Module, i, i, i, i) i)(m, T, aQ, du, dv)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
ah:
	dG = *I(p.Add(a, v(u(s))+48))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 28, 4)))
	aR = *I(p.Add(a, v(u(l))+44))
	if aR == 0 {
		goto ai
	}
	dH = *I(p.Add(a, v(u(l))+48))
	dI = *I(p.Add(a, k[5]))
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(dJ)), 24, 4)))
	dL = m.T0[dK].(func(*base.Module, i, i, i, i) i)(m, V, aR, dH, dI)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
aj:
	dT = *I(p.Add(a, v(u(s))+48))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(dT)), 32, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 60, 4)))
	if aS == 0 {
		goto ak
	}
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 4)))
	dV = *I(p.Add(a, k[5]))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(dW)), 24, 4)))
	dY = m.T0[dX].(func(*base.Module, i, i, i, i) i)(m, W, aS, dU, dV)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
al:
	aT = *I(p.Add(a, v(u(l0))+16))
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 4)))
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 56, 4)))
	aU = Fn14820(m, d6, d7)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if aU == 0 {
		goto am
	}
	d9 = *I(p.Add(a, v(u(l0))+16))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(d9)), 4, 4)))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(ea)), 48, 4)))
	m.T0[eb].(func(*base.Module, i, i, i))(m, aV, aU, 0)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto h
G:
	cu = *I(p.Add(a, v(u(l0))+16))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 4, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 48, 4)))
	m.T0[cw].(func(*base.Module, i, i, i))(m, aJ, N, 0)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto h
W:
	cF = 0
	cG = *I(p.Add(a, k[5]))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 24, 4)))
	cJ = m.T0[cI].(func(*base.Module, i, i, i, i) i)(m, O, 9359917, cF, cG)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto X
Y:
	cS = 0
	cT = *I(p.Add(a, k[5]))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 24, 4)))
	cW = m.T0[cV].(func(*base.Module, i, i, i, i) i)(m, P, 9359917, cS, cT)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto Z
aa:
	c5 = 0
	c6 = *I(p.Add(a, k[5]))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(c7)), 24, 4)))
	c9 = m.T0[c8].(func(*base.Module, i, i, i, i) i)(m, Q, 9359917, c5, c6)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto ab
ac:
	di = 0
	dj = *I(p.Add(a, k[5]))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(dk)), 24, 4)))
	dm = m.T0[dl].(func(*base.Module, i, i, i, i) i)(m, R, 9359917, di, dj)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto ad
ae:
	bA = d(0)
	goto af
ag:
	dA = 0
	dB = *I(p.Add(a, k[5]))
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(dC)), 24, 4)))
	dE = m.T0[dD].(func(*base.Module, i, i, i, i) i)(m, T, 9359917, dA, dB)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto ah
ai:
	dN = 0
	dO = *I(p.Add(a, k[5]))
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(dP)), 24, 4)))
	dR = m.T0[dQ].(func(*base.Module, i, i, i, i) i)(m, V, 9359917, dN, dO)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto aj
ak:
	d0 = 0
	d1 = *I(p.Add(a, k[5]))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(d2)), 24, 4)))
	d4 = m.T0[d3].(func(*base.Module, i, i, i, i) i)(m, W, 9359917, d0, d1)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto al
am:
	q = *I(p.Add(a, v(u(l0))+20))
	ed = 0
	ee = *I(p.Add(a, k[6]))
	al = *I(p.Add(a, k[7]))
	if u(ee-al) < 48 {
		goto an
	}
	*I(p.Add(a, k[7])) = al + 48
	c = al
ao:
	if c == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = -4294967296
	aW = c + 8
	base.MemoryFill(m, aW, i(0), i(36))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ei = Fn9478(m, aX)
	a = m.M
	aY = Fn52155(m, 17906720, aX, ei)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = aY
	if aY == 0 {
		goto c
	}
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4))) = ek
	am = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if am != 0 {
		goto ap
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 9359917
aq:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	if an != 0 {
		goto ar
	}
	*I(p.Add(a, v(u(c))+12)) = 9359917
as:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	if ao != 0 {
		goto at
	}
	*I(p.Add(a, v(u(c))+20)) = 9359917
au:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 36, 4)))
	if ap != 0 {
		goto av
	}
	*I(p.Add(a, v(u(c))+24)) = 9359917
aw:
	a3 = *I(p.Add(a, v(u(q))+8))
	if a3 == -1 {
		goto ax
	}
	a4 = a3
ay:
	*I(p.Add(a, v(u(c))+4)) = a4
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	if aq != 0 {
		goto az
	}
	*I(p.Add(a, v(u(c))+28)) = 9359917
aA:
	ar = *I(p.Add(a, v(u(q))+44))
	if ar != 0 {
		goto aB
	}
	*I(p.Add(a, v(u(c))+16)) = 9359917
aC:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 60, 4)))
	if as != 0 {
		goto aD
	}
	*I(p.Add(a, v(u(c))+32)) = 9359917
aE:
	g = *I(p.Add(a, k[8]))
	ez = *I(p.Add(a, u(c)))
	eA = *I(p.Add(a, v(u(c))+8))
	h = Fn9782(m, e+28, ez, eA)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8))) = 4
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	eE = base.B2i32(X < 0)
	if X < 0 {
		goto aF
	}
	a8 = h
aG:
	eF = *I(p.Add(a, v(u(h))+4))
	if X < 0 {
		goto aH
	}
	a9 = X
aI:
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	m.T0[eG].(func(*base.Module, i, i, i, i, i))(m, eC, a8, a9, e+40, e+56)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto e
	}
	r = *I(p.Add(a, v(u(e))+40))
	n = *I(p.Add(a, v(u(g))+4))
	if n != 0 {
		goto aJ
	}
	H = 0
f:
	o = Fn26792(m)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = r
	au = 0
	*I(p.Add(a, u(o))) = au
	fw = *J(p.Add(a, u(h)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = fw
	bi = 16
	bj = h + 8
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+bi)), 0, 4))) = eW
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4))) = c
	*J(p.Add(a, u(h))) = 0
	*I(p.Add(a, u(bj))) = au
	*I(p.Add(a, v(u(e))+44)) = g + bi
	bB = *F(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	bk = 1
	*B(p.Add(a, v(u(e))+48)) = b(bk)
	eX = *I(p.Add(a, v(u(g))+20))
	bC = base.F32_convert_i32_u(eX + bk)
	if n == au {
		goto aK
	}
	if base.F32_lt(base.F32_mul(bB, base.F32_convert_i32_u(n)), bC) == 0 {
		C = n
		aa = H
		goto d
	}
aK:
	bl = n<<1 | (base.B2i32(u(n) < 3) | base.B2i32(n&(n+-1) != 0))
	bm = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(bC, bB)))
	if u(bm) < u(bl) {
		goto aL
	}
	bn = bm
aM:
	Fn26794(m, g, bn)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto aN
	}
	goto T
an:
	ef = Fn52150(m, 17906720, 48)
	a = m.M
	eg = m.ExcPending
	if eg == 0 {
		c = ef
		goto ao
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bo = 0
	Fn52178(m, 1041, bo, bo)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto h
ap:
	el = Fn9478(m, am)
	a = m.M
	aZ = Fn52155(m, 17906720, am, el)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = aZ
	if aZ == 0 {
		goto c
	}
	goto aq
ar:
	en = Fn9478(m, an)
	a = m.M
	a0 = Fn52155(m, 17906720, an, en)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = a0
	if a0 == 0 {
		goto c
	}
	goto as
at:
	ep = Fn9478(m, ao)
	a = m.M
	a1 = Fn52155(m, 17906720, ao, ep)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+20)) = a1
	if a1 == 0 {
		goto c
	}
	goto au
av:
	er = Fn9478(m, ap)
	a = m.M
	a2 = Fn52155(m, 17906720, ap, er)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+24)) = a2
	if a2 == 0 {
		goto c
	}
	goto aw
ax:
	a4 = 0
	goto ay
az:
	et = Fn9478(m, aq)
	a = m.M
	a5 = Fn52155(m, 17906720, aq, et)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+28)) = a5
	if a5 == 0 {
		goto c
	}
	goto aA
aB:
	ev = Fn9478(m, ar)
	a = m.M
	a6 = Fn52155(m, 17906720, ar, ev)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = a6
	if a6 == 0 {
		goto c
	}
	goto aC
aD:
	ex = Fn9478(m, as)
	a = m.M
	a7 = Fn52155(m, 17906720, as, ex)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+32)) = a7
	if a7 == 0 {
		goto c
	}
	goto aE
e:
	e4 = i(m.ExcTag)
	fy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	e5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < e5 {
		goto aO
	}
	e6 = *I(p.Add(a, u(h)))
	e7 = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, e6, e7&2147483647)
	a = m.M
aO:
	{
		m.ExcTag = u(e4)
		m.ExcVals[0] = v(fy)
		m.ExcPending = 1
	}
	goto a
aF:
	a8 = eD
	goto aG
aH:
	a9 = eF
	goto aI
aJ:
	ba = base.I32_popcnt(n)
	if 1 < u(ba) {
		goto aP
	}
	t = (n + -1) & r
q:
	eJ = *I(p.Add(a, u(g)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(eJ+t<<2)), 0, 4)))
	if bb == 0 {
		H = t
		goto f
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	if bc == 0 {
		H = t
		goto f
	}
	A = bc
aQ:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if G == r {
		goto aR
	}
	if 1 < u(ba) {
		goto aS
	}
	at = G & (n + -1)
r:
	if at == t {
		goto s
	}
	H = t
	goto f
aP:
	if u(r) < u(n) {
		t = r
		goto q
	}
	eI = base.I32_rem_u_s(r, n)
	t = eI
	goto q
aT:
	H = t
	goto f
s:
	bh = *I(p.Add(a, u(A)))
	if bh != 0 {
		A = bh
		goto aQ
	}
	goto aT
aR:
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 19, 1))))
	eN = base.B2i32(Y < 0)
	if Y < 0 {
		goto aU
	}
	bd = A + 8
aV:
	eO = *I(p.Add(a, v(u(A))+12))
	if Y < 0 {
		goto aW
	}
	be = Y
aX:
	eP = *I(p.Add(a, u(h)))
	Z = i(*S(p.Add(a, v(u(h))+11)))
	eQ = base.B2i32(Z < 0)
	if Z < 0 {
		goto aY
	}
	bf = h
aZ:
	eR = *I(p.Add(a, v(u(h))+4))
	if Z < 0 {
		goto a0
	}
	bg = Z
a1:
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	eT = m.T0[eS].(func(*base.Module, i, i, i, i, i) i)(m, eL, bd, be, bf, bg)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto e
	}
	if eT == 0 {
		goto n
	}
	goto s
aS:
	if u(G) < u(n) {
		at = G
		goto r
	}
	eK = base.I32_rem_u_s(G, n)
	at = eK
	goto r
aU:
	bd = eM
	goto aV
aW:
	be = eO
	goto aX
aY:
	bf = eP
	goto aZ
a0:
	bg = eR
	goto a1
aN:
	eZ = i(m.ExcTag)
	fx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4))) = 0
	e0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+44)), 4, 1))))
	if e0 != 1 {
		goto t
	}
	e1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 19, 1))))
	if -1 < e1 {
		goto t
	}
	e2 = *I(p.Add(a, v(u(o))+8))
	e3 = *I(p.Add(a, v(u(o))+16))
	Fn9018(m, e2, e3&2147483647)
	a = m.M
t:
	Fn9058(m, o)
	a = m.M
	{
		m.ExcTag = u(eZ)
		m.ExcVals[0] = v(fx)
		m.ExcPending = 1
	}
	goto e
aL:
	bn = bl
	goto aM
U:
	if !(u(w) <= u(r)) {
		C = w
		aa = r
		goto d
	}
	fa = base.I32_rem_u_s(r, w)
	C = w
	aa = fa
	goto d
R:
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	*I(p.Add(a, u(o))) = fd
	*I(p.Add(a, u(av))) = o
	goto o
S:
	if u(ab) < u(C) {
		aw = ab
		goto p
	}
	fc = base.I32_rem_u_s(ab, C)
	aw = fc
	goto p
K:
	bw = bv
	goto L
M:
	ay = bv
	goto N
P:
	fo = Fn28316(m, l1, 0)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto b
	}
	Fn24008(m, l1)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto b
	}
	fr = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if fr != 0 {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6056, 8))) = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 72, 4)))
	if u(fs+-3) < 2 {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 616, 8))) = 0
	*J(p.Add(a, v(u(x))+608)) = 1
	bx = 0
	*I(p.Add(a, v(u(x))+588)) = bx
	*B(p.Add(a, v(u(x))+76)) = b(bx)
	*I(p.Add(a, v(u(x))+72)) = 1
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 628, 4)))
	*I(p.Add(a, v(u(x))+624)) = ft
u:
	fu = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	ac = base.B2i32(fu != 0)
	goto g
}
func Fn27055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) int32 {
	a := m.M
	var a4, b, K, a5, a6, L, a7, N, a8, w, x, a9, ba, bb, bc, bd i
	var O, P, Q, be, bf, y, bg, bh, bi, bj, bk, bl, r, bm, R, T i
	var bn, bo, bp, bq, br, bs, bt, z, U, V, bu, bv, bw, bx, by, bz i
	var W, bA, bB, bC, A, bD, X, Y, bE, Z, bF, bG, bH, bI, bJ, bK i
	var aa, g, bL, bM, ab, s, ac, ad, e, ae, bN, bO, bP, bQ, bR, bS i
	var af, bT, bU, bV, bW, ag, bX, bY, bZ, b0, b1, ah, ai, b2, h, b3 i
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, aj, ak, al, ce, cf, am i
	var cg, ch, an, ci, ao, cj, ck, ap, cl, cm, aq, cn, co, ar, cp, cq i
	var cr, as, cs, ct, cu, cv, cw, at, cx, cy, cz, cA, cB, cC, cD, au i
	var c, cE, av, aw, ax, l, ay, cF, cG, cH, cI, cJ, cK, cL, az, cM i
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 i
	var c3, c4, c5, aA, c6, c7, c8, c9, da, db, aB, aC, dc, dd, de, df i
	var dg, dh, n, di, dj, o, dk, dl, dm, dn, do, dp, dq, dr, ds, dt i
	var du, dv, dw, aD, aE, dx, dy, C, dz, dA, dB, dC, dD, dE, dF, dG i
	var dH, dI, aF, dJ, dK, aG, dL, dM, dN, aH, f, dO, dP, D, t, aI i
	var dQ, dR, aJ, dS, dT, aK, dU, dV, aL, dW, dX, aM, dY, dZ, aN, d0 i
	var aO, d1, d2, d3, d4, aP, d5, d6, aQ, d7, d8, aR, d9, q, ea, eb i
	var ec, ed, ee, aS, ef, eg, eh, ei, ej, ek, el, em, en, eo, aT, aU i
	var ep, eq, er, es, et, eu, ev, ew, ex, ey, E, aV, ez, eA, aW, eB i
	var eC, F, eD, eE, eF, eG, aX, G, aY, eH, eI, aZ, eJ, eK, a0, eL i
	var eM, eN, a1, a2, eO, eP, eQ, eR, eS, eT, eU, H, eV, eW, d i
	var eX, eY, eZ, a3, e0, e1, e2, e3, e4 j
	_, _ = be, bD
	a4 = m.G0
	b = a4 - 576
	m.G0 = b
	K = 1
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 1))))
	if a5&K == 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 256, 4))) = l4
	Fn52178(m, 1215, 0, b+256)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	d = K
d:
	m.G0 = b + 576
	return d
s:
	L = 1
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 169, 1))))
	if a7 != L {
		goto t
	}
	N = 0
	Fn52178(m, 3978, N, N)
	a = m.M
	a8 = m.ExcPending
	if a8 == 0 {
		d = L
		goto d
	}
c:
	return 0
t:
	w = l2 + 112
	x = Fn21351(m, l12, l0, l4, w)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	if x != 0 {
		d = x
		goto d
	}
	if l10 == 0 {
		d = x
		goto d
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(l12)), 144, 1))))
	if ba != 1 {
		goto u
	}
	bb = *I(p.Add(a, v(u(l12))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(l14)), 0, 4))) = bb
v:
	if l9 == 0 {
		goto g
	}
	z = l8
	U = l9
w:
	V = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bv = *I(p.Add(a, u(l14)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 112, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 32, 4)))
	by = m.T0[bx].(func(*base.Module, i, i, i) i)(m, V, bu, bv)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto c
	}
	if by == 0 {
		goto x
	}
	W = U + -1
	if W == 0 {
		goto g
	}
	z = z + 48
	U = W
	goto w
u:
	bc = *I(p.Add(a, v(u(l1))+144))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l13)), 0, 4)))
	O = bd + 1
	*I(p.Add(a, u(l13))) = O
	P = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 376, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 248, 4))) = O
	if P != 0 {
		goto y
	}
	Q = 545186
z:
	*I(p.Add(a, v(u(b))+244)) = Q
	*I(p.Add(a, v(u(b))+240)) = l4
	be = Fn9423(m, b+352, 219, 50655, b+240)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto c
	}
	y = Fn28305(m, b+352)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l14)), 0, 4))) = y
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 8, 4)))
	bj = Fn9478(m, y)
	a = m.M
	bk = Fn52155(m, bi, y, bj)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l12))+72)) = bk
	r = *I(p.Add(a, u(l14)))
	bm = Fn9478(m, r)
	a = m.M
	*I(p.Add(a, v(u(l12))+76)) = bm
	R = Fn9478(m, r)
	a = m.M
	T = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 108, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 20, 4)))
	bp = m.T0[bo].(func(*base.Module, i, i, i, i, i) i)(m, T, r, r+R, 64, b+352)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	if R != bp {
		goto A
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 352, 4)))
	if br == 0 {
		goto v
	}
A:
	bs = *I(p.Add(a, u(l14)))
	*I(p.Add(a, v(u(b))+224)) = bs
	Fn52178(m, 1059, 0, b+224)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto c
	}
	d = 1
	goto d
y:
	Q = P
	goto z
g:
	bC = *I(p.Add(a, v(u(l12))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(l14)), 8, 4))) = bC
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	bD = base.B2i32(A == 2)
	if A == 2 {
		goto B
	}
	X = 84
C:
	eX = *J(p.Add(a, base.MemoryEA(m, v(u(l12+X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l14)), 20, 8))) = eX
	if A == 2 {
		goto D
	}
	Y = 100
E:
	eY = *J(p.Add(a, base.MemoryEA(m, v(u(l12+Y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l14)), 28, 8))) = eY
	eZ = *J(p.Add(a, v(u(l12))+136))
	*J(p.Add(a, base.MemoryEA(m, v(u(l14)), 40, 8))) = eZ
	bE = *I(p.Add(a, v(u(l12))+132))
	*I(p.Add(a, v(u(l14))+36)) = bE
	Z = l0 + 4
	bF = *I(p.Add(a, v(u(l12))+64))
	bG = Fn13441(m, Z, bF<<3)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l14))+12)) = bG
	bI = *I(p.Add(a, v(u(l12))+64))
	bJ = Fn13441(m, Z, bI<<3)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l14))+16)) = bJ
	aa = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+344)), 0, 4))) = aa
	a3 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+336)), 0, 8))) = a3
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 328, 8))) = a3
	g = aa
F:
	bL = *I(p.Add(a, v(u(l12))+124))
	if u(bL) <= u(g) {
		goto G
	}
	bM = *I(p.Add(a, v(u(l12))+60))
	ab = g << 2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(bM+ab)), 0, 4)))
	ac = w
H:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 352, 4))) = e
	if e == 0 {
		goto I
	}
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 112, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 32, 4)))
	bR = m.T0[bQ].(func(*base.Module, i, i, i) i)(m, ae, bN, bO)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		ac = ad
		goto H
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	if af == 0 {
		goto h
	}
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 40, 1))))
	if bT != 0 {
		goto h
	}
	bU = *I(p.Add(a, u(l14)))
	bV = *I(p.Add(a, v(u(s))+4))
	*I(p.Add(a, v(u(b))+36)) = bV
	*I(p.Add(a, v(u(b))+32)) = bU
	Fn52178(m, 3733, 0, b+32)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
b:
	H = 1
J:
	eV = *I(p.Add(a, v(u(b))+332))
	if -1 < eV {
		d = H
		goto d
	}
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 336, 4)))
	Fn9058(m, eW)
	a = m.M
	d = H
	goto d
x:
	bA = *I(p.Add(a, u(l14)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 4))) = bA
	Fn52178(m, 1826, 0, b+208)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto c
	}
	d = 1
	goto d
B:
	X = 92
	goto C
D:
	Y = 108
	goto E
e:
	H = 0
	goto J
K:
	if eQ == 0 {
		goto e
	}
	goto b
a:
	eS = i(m.ExcTag)
	e4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 332, 4)))
	if -1 < eT {
		goto L
	}
	eU = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 336, 4)))
	Fn9058(m, eU)
	a = m.M
L:
	{
		m.ExcTag = u(eS)
		m.ExcVals[0] = v(e4)
		m.ExcPending = 1
	}
	goto c
G:
	if l11 == 0 {
		goto e
	}
	if l5 == 0 {
		goto i
	}
	ck = *I(p.Add(a, v(u(l1))+144))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 108, 4)))
	if ap == 0 {
		goto M
	}
	cl = m.T0[ap].(func(*base.Module) i)(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl&32 == 0 {
		goto i
	}
M:
	aq = 0
	Fn52178(m, 1506, aq, aq)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto b
I:
	ao = 0
	Fn52178(m, 1215, ao, ao)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto b
h:
	ag = *I(p.Add(a, v(u(l14))+36))
	if ag == 3 {
		goto N
	}
	bX = *I(p.Add(a, v(u(l14))+40))
	if bX != 3 {
		goto j
	}
N:
	bY = i(*B(p.Add(a, v(u(e))+36)))
	if bY&1 == 0 {
		goto j
	}
	bZ = *I(p.Add(a, v(u(s))+4))
	b0 = *I(p.Add(a, u(l14)))
	*I(p.Add(a, v(u(b))+20)) = b0
	*I(p.Add(a, v(u(b))+16)) = bZ
	Fn52178(m, 1830, 0, b+16)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
j:
	switch ag + -3 {
	case 0, 2:
		goto O
	default:
	}
	ah = *I(p.Add(a, v(u(l14))+40))
	if 5 < u(ah) {
		goto f
	}
	if i(1)<<(uint(ah)%32)&44 == 0 {
		goto f
	}
O:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 100, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	h = ai
P:
	if h == ai+b2<<2 {
		goto f
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	b4 = *I(p.Add(a, v(u(e))+4))
	b5 = Fn27193(m, b3, b4)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		goto Q
	}
	b7 = *I(p.Add(a, v(u(e))+4))
	b8 = *I(p.Add(a, u(h)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 4)))
	ca = *I(p.Add(a, u(l14)))
	*I(p.Add(a, v(u(b))+8)) = ca
	*I(p.Add(a, v(u(b))+4)) = b9
	*I(p.Add(a, u(b))) = b7
	Fn52178(m, 3823, 0, b)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto b
f:
	Fn27059(m, b+328, b+352)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *I(p.Add(a, v(u(l14))+12))
	aj = g << 3
	ak = cd + aj
	al = *I(p.Add(a, v(u(s))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = al
	ce = Fn9478(m, al)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4))) = ce
	cf = *I(p.Add(a, v(u(l14))+16))
	am = cf + aj
	cg = *I(p.Add(a, v(u(l12))+120))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg+ab)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = an
	ci = Fn9478(m, an)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4))) = ci
	g = g + 1
	goto F
Q:
	h = h + 4
	goto P
i:
	co = *I(p.Add(a, v(u(l1))+144))
	ar = Fn27060(m, co, l2, l6, l7, l14)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if ar != 0 {
		goto R
	}
	cq = *I(p.Add(a, u(l14)))
	*I(p.Add(a, v(u(b))+52)) = l4
	*I(p.Add(a, v(u(b))+48)) = cq
	Fn52178(m, 1821, 0, b+48)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto b
R:
	as = *I(p.Add(a, k[9]))
	cs = *I(p.Add(a, v(u(l14))+20))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 112, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 32, 4)))
	cv = m.T0[cu].(func(*base.Module, i, i, i) i)(m, as, cs, l3)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		goto k
	}
	at = *I(p.Add(a, k[9]))
	cx = *I(p.Add(a, v(u(l14))+28))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 112, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 32, 4)))
	cA = m.T0[cz].(func(*base.Module, i, i, i) i)(m, at, cx, l4)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA != 0 {
		goto k
	}
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 336, 4)))
	cD = *I(p.Add(a, v(u(b))+332))
	if cD < 0 {
		goto S
	}
	au = b + 336
T:
	c = 0
U:
	cE = *I(p.Add(a, v(u(l14))+8))
	if u(cE) <= u(c) {
		goto V
	}
	av = c << 3
	aw = w
W:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	if l == 0 {
		goto X
	}
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	cG = *I(p.Add(a, v(u(l14))+16))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG+av)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 112, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 32, 4)))
	cK = m.T0[cJ].(func(*base.Module, i, i, i) i)(m, ay, cF, cH)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK != 0 {
		aw = ax
		goto W
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 88, 4)))
	if az == 0 {
		goto l
	}
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 40, 1))))
	if cM != 0 {
		goto l
	}
	cN = *I(p.Add(a, u(l14)))
	cO = *I(p.Add(a, v(u(l14))+16))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO+c<<3)), 0, 4)))
	*I(p.Add(a, v(u(b))+100)) = cP
	*I(p.Add(a, v(u(b))+96)) = cN
	Fn52178(m, 3733, 0, b+96)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto b
k:
	*I(p.Add(a, v(u(b))+300)) = 0
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	dh = *I(p.Add(a, v(u(l14))+20))
	n = Fn11138(m, b+352, dh)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = *I(p.Add(a, v(u(l14))+28))
	o = Fn11138(m, b+304, dj)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto m
	}
	dl = Fn46957(m, dg, n, o, b+300)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto Y
	}
	dt = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < dt {
		goto Z
	}
	du = *I(p.Add(a, u(o)))
	Fn9058(m, du)
	a = m.M
Z:
	dv = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < dv {
		goto aa
	}
	dw = *I(p.Add(a, u(n)))
	Fn9058(m, dw)
	a = m.M
aa:
	if dl != 0 {
		goto b
	}
	aD = 0
	*I(p.Add(a, v(u(b))+296)) = aD
	aE = *I(p.Add(a, v(u(b))+300))
	if aE == aD {
		goto n
	}
	dx = Fn46337(m, l0, aE, b+296)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx != 0 {
		goto b
	}
	C = *I(p.Add(a, v(u(b))+300))
	if C == 0 {
		goto n
	}
	dz = *I(p.Add(a, v(u(l1))+144))
	dA = *I(p.Add(a, v(u(b))+296))
	if dz == dA {
		goto ab
	}
n:
	dB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1443, 1))))
	if dB&4 != 0 {
		goto e
	}
	dC = *I(p.Add(a, v(u(l14))+28))
	*I(p.Add(a, v(u(b))+112)) = dC
	Fn52178(m, 1824, 0, b+112)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto b
S:
	au = cC
	goto T
V:
	dd = *I(p.Add(a, v(u(l1))+144))
	de = Fn27064(m, l0, dd, l2, l6, l7, ar, 0, l14)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if de == 0 {
		goto e
	}
	goto b
l:
	cW = *I(p.Add(a, v(u(l1))+144))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 372, 4)))
	if cX == 0 {
		goto o
	}
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(au+c<<2)), 0, 4)))
	Fn27062(m, b+352, cY)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	Fn27062(m, b+304, l)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *I(p.Add(a, v(u(l1))+144))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 372, 4)))
	c3 = m.T0[c2].(func(*base.Module, i, i, i) i)(m, b+352, b+304, 1)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 != 0 {
		goto o
	}
	c5 = *I(p.Add(a, v(u(l14))+12))
	aA = c << 3
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(c5+aA)), 0, 4)))
	c7 = *I(p.Add(a, v(u(l14))+16))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(c7+aA)), 0, 4)))
	c9 = *I(p.Add(a, u(l14)))
	*I(p.Add(a, v(u(b))+88)) = c9
	*I(p.Add(a, v(u(b))+84)) = c8
	*I(p.Add(a, v(u(b))+80)) = c6
	Fn52178(m, 3780, 0, b+80)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto b
X:
	cR = *I(p.Add(a, v(u(l14))+16))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR+c<<3)), 0, 4)))
	cT = *I(p.Add(a, u(l14)))
	cU = *I(p.Add(a, v(u(l14))+28))
	*I(p.Add(a, v(u(b))+72)) = cU
	*I(p.Add(a, v(u(b))+68)) = cT
	*I(p.Add(a, v(u(b))+64)) = cS
	Fn52178(m, 3734, 0, b+64)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto b
o:
	db = *I(p.Add(a, v(u(l14))+16))
	aB = db + av
	aC = *I(p.Add(a, v(u(l))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))) = aC
	dc = Fn9478(m, aC)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 4))) = dc
	c = c + 1
	goto U
m:
	dq = i(m.ExcTag)
	e1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	dr = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < dr {
		goto ac
	}
	ds = *I(p.Add(a, u(n)))
	Fn9058(m, ds)
	a = m.M
ac:
	{
		m.ExcTag = u(dq)
		m.ExcVals[0] = v(e1)
		m.ExcPending = 1
	}
	goto a
Y:
	dn = i(m.ExcTag)
	e0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	do = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < do {
		goto ad
	}
	dp = *I(p.Add(a, u(o)))
	Fn9058(m, dp)
	a = m.M
ad:
	{
		m.ExcTag = u(dn)
		m.ExcVals[0] = v(e0)
		m.ExcPending = 1
	}
	goto m
ab:
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(dE)), 232, 4)))
	dG = m.T0[dF].(func(*base.Module, i) i)(m, C)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if dG == 0 {
		goto p
	}
	dI = *I(p.Add(a, v(u(b))+296))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(dI)), 108, 4)))
	if aF == 0 {
		goto ae
	}
	dJ = m.T0[aF].(func(*base.Module) i)(m)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if dJ&32 == 0 {
		goto p
	}
ae:
	aG = 0
	Fn52178(m, 1506, aG, aG)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto b
p:
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 336, 4)))
	dN = *I(p.Add(a, v(u(b))+332))
	if dN < 0 {
		goto af
	}
	aH = b + 336
ag:
	f = 0
ah:
	dO = *I(p.Add(a, v(u(l14))+8))
	if u(dO) <= u(f) {
		goto ai
	}
	dP = *I(p.Add(a, v(u(l14))+16))
	D = f << 3
	t = *I(p.Add(a, base.MemoryEA(m, v(u(dP+D)), 0, 4)))
	aI = *I(p.Add(a, v(u(b))+300))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(dQ+-148)), 0, 4)))
	aJ = aI + dR
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(dS)), 112, 4)))
	aK = m.T0[dT].(func(*base.Module, i) i)(m, aJ)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+280)) = 0
	*I(p.Add(a, v(u(b))+272)) = aK
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	*I(p.Add(a, v(u(b))+276)) = dV
	aL = *I(p.Add(a, v(u(b))+300))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(dW+-148)), 0, 4)))
	aM = aL + dX
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(dY)), 112, 4)))
	aN = m.T0[dZ].(func(*base.Module, i) i)(m, aM)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	aO = b + 268
	*I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4))) = 0
	*I(p.Add(a, v(u(b))+260)) = aN
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	*I(p.Add(a, v(u(b))+264)) = d1
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(b+280)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+200)), 0, 4))) = d2
	d3 = *I(p.Add(a, u(aO)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 4))) = d3
	e2 = *J(p.Add(a, v(u(b))+272))
	*J(p.Add(a, v(u(b))+192)) = e2
	e3 = *J(p.Add(a, v(u(b))+260))
	*J(p.Add(a, v(u(b))+176)) = e3
	Fn27065(m, b+284, b+192, b+176, t)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	aP = *I(p.Add(a, v(u(b))+300))
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(d5+-148)), 0, 4)))
	aQ = aP + d6
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(d7)), 112, 4)))
	aR = m.T0[d8].(func(*base.Module, i) i)(m, aQ)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(b))+288))
	ea = *I(p.Add(a, v(u(b))+284))
	if ea != aR {
		goto q
	}
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 4, 4)))
	if q != eb {
		goto q
	}
	ec = *I(p.Add(a, u(l14)))
	ed = *I(p.Add(a, v(u(l14))+28))
	*I(p.Add(a, v(u(b))+136)) = ed
	*I(p.Add(a, v(u(b))+132)) = ec
	*I(p.Add(a, v(u(b))+128)) = t
	Fn52178(m, 3734, 0, b+128)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto b
af:
	aH = dM
	goto ag
ai:
	eO = *I(p.Add(a, v(u(l1))+144))
	eP = *I(p.Add(a, v(u(b))+300))
	eQ = Fn27066(m, l0, eO, eP, l14)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto K
q:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 32, 4)))
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(ef)), 200, 4)))
	eh = m.T0[eg].(func(*base.Module, i) i)(m, aS+32)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if eh == 0 {
		goto aj
	}
	ej = *I(p.Add(a, u(l14)))
	*I(p.Add(a, v(u(b))+148)) = t
	*I(p.Add(a, v(u(b))+144)) = ej
	Fn52178(m, 3733, 0, b+144)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto b
aj:
	el = *I(p.Add(a, v(u(l1))+144))
	em = *I(p.Add(a, base.MemoryEA(m, v(u(el)), 372, 4)))
	if em == 0 {
		goto r
	}
	en = *I(p.Add(a, base.MemoryEA(m, v(u(aH+f<<2)), 0, 4)))
	Fn27062(m, b+352, en)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	aT = *I(p.Add(a, u(q)))
	if aT != 0 {
		goto ak
	}
	aU = 0
al:
	ep = Fn27063(m, b+304, aU)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if ep != 0 {
		goto b
	}
	er = *I(p.Add(a, v(u(l1))+144))
	es = *I(p.Add(a, base.MemoryEA(m, v(u(er)), 372, 4)))
	et = m.T0[es].(func(*base.Module, i, i, i) i)(m, b+352, b+304, 1)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if et != 0 {
		goto r
	}
	ev = *I(p.Add(a, v(u(l14))+12))
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(ev+f<<3)), 0, 4)))
	ex = *I(p.Add(a, u(l14)))
	*I(p.Add(a, v(u(b))+168)) = ex
	*I(p.Add(a, v(u(b))+164)) = t
	*I(p.Add(a, v(u(b))+160)) = ew
	Fn52178(m, 3780, 0, b+160)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto b
r:
	E = *I(p.Add(a, u(q)))
	if E != 0 {
		goto am
	}
	aV = 0
an:
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 4)))
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(ez+-48)), 0, 4)))
	aW = aV + eA
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(eB)), 20, 4)))
	F = m.T0[eC].(func(*base.Module, i) i)(m, aW)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = *I(p.Add(a, v(u(l14))+16))
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	eG = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 11, 1))))
	if eG < 0 {
		goto ao
	}
	aX = F
ap:
	*I(p.Add(a, base.MemoryEA(m, v(u(eE+D)), 0, 4))) = aX
	G = *I(p.Add(a, u(q)))
	if G != 0 {
		goto aq
	}
	aY = 0
ar:
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(eH+-48)), 0, 4)))
	aZ = aY + eI
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(eJ)), 20, 4)))
	a0 = m.T0[eK].(func(*base.Module, i) i)(m, aZ)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = *I(p.Add(a, v(u(l14))+16))
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4)))
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(a0)), 11, 1))))
	if a1 < 0 {
		goto as
	}
	a2 = a1
at:
	*I(p.Add(a, base.MemoryEA(m, v(u(eM+D)), 4, 4))) = a2
	f = f + 1
	goto ah
ak:
	aU = aT + 32
	goto al
am:
	aV = E + 32
	goto an
ao:
	aX = eF
	goto ap
aq:
	aY = G + 32
	goto ar
as:
	a2 = eN
	goto at
}
func Fn27104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var A, cF, C, cG, cH, aC, cI, cJ, cK, cL, cM, cN, cO, aD, cP, cQ i
	var cR, j, x, cS, aE, cT, D, E, g, f, d, cU, aF, U, cV, cW i
	var cX, cY, cZ, aG, b, l, V, y, aH, aI, aJ, aK, W, aL, X, c0 i
	var aM, aN, c1, aO, c2, c3, c4, aP, c5, c6, Y, c7, c8, c9, aQ, da i
	var db, dc, dd, aR, aS, n, F, Z, aT, G, aa, H, aU, de, z, df i
	var ab, aV, aW, aX, dg, aY, aZ, a0, dh, ac, di, a1, a2, dj, dk, ad i
	var dl, dm, dn, a3, do, dp, dq, dr, a4, ds, dt, ae, du, dv, dw, a5 i
	var dx, dy, dz, dA, J, a6, dB, c, dC, dD, dE, a7, dF, dG, af, dH i
	var dI, dJ, a8, dK, dL, a9, dM, dN, ba, dO, dP, bb, bc, dQ, dR, dS i
	var dT, dU, ag, dV, dW, dX, bd, dY, dZ, be, d0, d1, bf, bg, d2, d3 i
	var d4, d5, bh, d6, d7, d8, d9, ea, eb, o, ec, ed, K, ee, bi, ef i
	var bj, eg, eh, ei, bk, bl, ej, ek, el, q, em, en, L, eo, bm, ep i
	var bn, eq, er, es, bo, bp, et, eu, ev, ew, bq, ex, br, ey, ez, eA i
	var eB, bs, eC, bt, eD, eE, bu, eF, bv, eG, eH, eI, eJ, eK, eL, eM i
	var h, eN, eO, eP, eQ, eR, bw, eS, e, eT, bx, eU, by, ah, bz, eV i
	var bA, eW, eX, bB, eY, eZ, e0, bC, e1, e2, ai, e3, e4, e5, bD, e6 i
	var e7, e8, e9, fa, bE, fb, aj, ak, fc, bF, fd, fe, al, ff, fg, fh i
	var bG, fi, fj, fk, fl, fm, fn, fo, fp, fq, am, fr, fs, ft, fu, fv i
	var bH, fw, fx, an, fy, fz, fA, fB, fC, bI, fD, fE, fF, bJ, fG, fH i
	var ao, fI, fJ, fK, bK, bL, bM, fL, fM, ap, bN, bO, bP, N, fN, bQ i
	var fO, fP, bR, fQ, fR, fS, bS, fT, fU, aq, fV, fW, fX, bT, fY, fZ i
	var f0, f1, f2, f3, bU, bV, f4, bW, bX, O, f5, ar, P, f6, bY, f7 i
	var f8, as, f9, ga, gb, bZ, gc, gd, ge, gf, gg, gh, gi, b0, b1, gj i
	var gk, gl, b2, gm, gn, gp, b3, gq, gr, at, gs, gt, gu, gv, gw, b4 i
	var gx, gy, au, gz, gA, gB, b5, b6, gC, b7, gD, b8, gE, gF, gG, b9 i
	var gH, gI, gJ, ca, gK, gL, r, gM, gN, Q, gO, cb, gP, cc, gQ, gR i
	var gS, cd, ce, gT, cf, gU, gV, gW, s, gX, gY, R, gZ, cg, g0, ch i
	var g1, g2, g3, ci, cj, g4, g5, g6, g7, ck, g8, g9, av, ha, hb, hc i
	var cl, hd, he, hf, hg, hh, cm, hi, hj, aw, hk, hl, hm, cn, hn, ho i
	var hp, hq, hr, hs, ax, T, ht, co, hu, hv, ay, hw, hx, hy, cp, hz i
	var hA, hB, hC, hD, hE, hF, hG, hH, hI, cq, hJ, hK, az, hL, hM, hN i
	var hO, hP, aA, hQ, hR, hS, cr, cs, hT, ct, hU, hV, hW, cu, hX, hY i
	var aB, hZ, h0, h1, h2, h3, cv, h4, cw, h5, cx, h6, h7, cy, h8, h9 i
	var ia, cz, cA, cB, cC, cD, cE, ib, ic, t, w i
	_, _, _, _, _ = df, ee, eo, gO, gZ
	A = 0
	cF = m.G0
	C = cF - 64
	m.G0 = C
	if l1 == A {
		t = C
		w = A
		goto c
	}
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 316, 4)))
	aC = m.T0[cH].(func(*base.Module, i) i)(m, l1)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	cK = *I(p.Add(a, u(aC)))
	cL = Fn28304(m, i(u(cJ-cK)>>2)*48)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 116, 4))) = cL
	cN = *I(p.Add(a, u(l1)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 316, 4)))
	aD = m.T0[cO].(func(*base.Module, i) i)(m, l1)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	cR = *I(p.Add(a, u(aD)))
	if cQ == cR {
		cz = l1
		cA = l3
		cB = l4
		cC = l7
		cD = C
		cE = A
		goto n
	}
	j = l0
	x = l1
	cS = l2
	aE = l3
	cT = l4
	D = l5
	E = l6
	g = l7
	f = l8
	d = C
	cU = A
	aF = l8 + 8
	U = 0
o:
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 316, 4)))
	cX = m.T0[cW].(func(*base.Module, i) i)(m, x)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(cZ+U<<2)), 0, 4)))
	b = aG + 32
	if aG != 0 {
		goto p
	}
	l = 0
q:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	y = *I(p.Add(a, v(u(f))+4))
	if y < 0 {
		goto r
	}
	aH = y
s:
	if aH != 0 {
		goto t
	}
	G = y
	aa = V
	H = 0
g:
	if G < 0 {
		goto u
	}
	aU = G
v:
	if u(aU) <= u(H) {
		goto w
	}
	de = *I(p.Add(a, v(u(f))+8))
	z = *I(p.Add(a, v(u(f))+4))
	df = base.B2i32(z < 0)
	if z < 0 {
		goto x
	}
	ab = f + 8
y:
	aV = H << 2
	aW = ab + aV
	aX = aW + 4
	dg = *I(p.Add(a, v(u(f))+12))
	if z < 0 {
		goto z
	}
	aY = z
A:
	aZ = aY << 2
	if aX == ab+aZ {
		ac = z
		goto B
	}
	a0 = aZ - aV + -4
	if a0 == 0 {
		goto C
	}
	base.MemoryCopy(m, aW, aX, a0)
C:
	dh = *I(p.Add(a, v(u(f))+4))
	ac = dh
B:
	if ac < 0 {
		goto D
	}
	*I(p.Add(a, v(u(f))+4)) = ac + -1
d:
	cx = U + 1
	h6 = *I(p.Add(a, u(x)))
	h7 = *I(p.Add(a, base.MemoryEA(m, v(u(h6)), 316, 4)))
	cy = m.T0[h7].(func(*base.Module, i) i)(m, x)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	h9 = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 4, 4)))
	ia = *I(p.Add(a, u(cy)))
	if u(cx) < u((h9-ia)>>2) {
		U = cx
		goto o
	}
	cz = x
	cA = aE
	cB = cT
	cC = g
	cD = d
	cE = cU
n:
	ib = Fn27114(m, cA, cz, cB)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cC)), 124, 4))) = ib
	t = cD
	w = cE
c:
	m.G0 = t + 64
	return w
a:
	return 0
p:
	l = b
	goto q
t:
	aI = 0
	aJ = y
	aK = V
	W = aI
	aL = i(u(y) >> 31)
	X = aI
E:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	if aL&1 != 0 {
		goto F
	}
	aM = aF
G:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+X)), 0, 4)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	if c1 != 2 {
		n = aJ
		F = aK
		goto H
	}
	aO = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	c2 = *I(p.Add(a, u(aN)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(c3+-48)), 0, 4)))
	aP = l + c4
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 20, 4)))
	Y = m.T0[c6].(func(*base.Module, i) i)(m, aP)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	c9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(Y)), 11, 1))))
	if c9 < 0 {
		goto I
	}
	aQ = Y
J:
	da = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 112, 4)))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(da)), 32, 4)))
	dc = m.T0[db].(func(*base.Module, i, i, i) i)(m, aO, c2, aQ)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	aR = *I(p.Add(a, v(u(f))+12))
	aS = *I(p.Add(a, v(u(f))+4))
	if dc == 0 {
		G = aS
		aa = aR
		H = W
		goto g
	}
	n = aS
	F = aR
H:
	Z = W + 1
	if n < 0 {
		goto K
	}
	aT = n
L:
	if u(Z) < u(aT) {
		aJ = n
		aK = F
		W = Z
		aL = i(u(n) >> 31)
		X = X + 4
		goto E
	}
	G = n
	aa = F
	H = Z
	goto g
r:
	aH = V
	goto s
F:
	aM = c0
	goto G
I:
	aQ = c8
	goto J
K:
	aT = F
	goto L
w:
	a1 = 0
	a2 = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(dj)), 84, 4)))
	ad = m.T0[dk].(func(*base.Module, i) i)(m, b)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	dn = i(*S(p.Add(a, base.MemoryEA(m, v(u(ad)), 11, 1))))
	if dn < 0 {
		goto M
	}
	a3 = ad
N:
	do = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 112, 4)))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 32, 4)))
	dq = m.T0[dp].(func(*base.Module, i, i, i) i)(m, a2, a3, cS)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq != 0 {
		J = a1
		goto O
	}
	a4 = *I(p.Add(a, k[9]))
	ds = *I(p.Add(a, u(b)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(ds)), 92, 4)))
	ae = m.T0[dt].(func(*base.Module, i) i)(m, b)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	dw = i(*S(p.Add(a, base.MemoryEA(m, v(u(ae)), 11, 1))))
	if dw < 0 {
		goto P
	}
	a5 = ae
Q:
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 112, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(dx)), 32, 4)))
	dz = m.T0[dy].(func(*base.Module, i, i, i) i)(m, a4, a5, aE)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	J = base.B2i32(dz == 0)
O:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 4)))
	*I(p.Add(a, v(u(g))+120)) = a6 + 1
	dB = *I(p.Add(a, v(u(g))+116))
	c = dB + a6*48
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	dD = *I(p.Add(a, u(b)))
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(dD+-48)), 0, 4)))
	a7 = b + dE
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(dF)), 20, 4)))
	af = m.T0[dG].(func(*base.Module, i) i)(m, a7)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	dJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(af)), 11, 1))))
	if dJ < 0 {
		goto R
	}
	a8 = af
S:
	dK = *I(p.Add(a, u(b)))
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(dK+-48)), 0, 4)))
	a9 = b + dL
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(dM)), 20, 4)))
	ba = m.T0[dN].(func(*base.Module, i) i)(m, a9)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 4, 4)))
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(ba)), 11, 1))))
	if bb < 0 {
		goto T
	}
	bc = bb
U:
	dQ = Fn52155(m, dC, a8, bc+1)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = dQ
	dS = *I(p.Add(a, v(u(j))+12))
	dT = *I(p.Add(a, u(b)))
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(dT)), 44, 4)))
	ag = m.T0[dU].(func(*base.Module, i) i)(m, b)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	dX = i(*S(p.Add(a, base.MemoryEA(m, v(u(ag)), 11, 1))))
	if dX < 0 {
		goto V
	}
	bd = ag
W:
	dY = *I(p.Add(a, u(b)))
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(dY)), 44, 4)))
	be = m.T0[dZ].(func(*base.Module, i) i)(m, b)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 4, 4)))
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(be)), 11, 1))))
	if bf < 0 {
		goto X
	}
	bg = bf
Y:
	d2 = Fn52155(m, dS, bd, bg+1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = d2
	d4 = *I(p.Add(a, u(b)))
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(d4)), 104, 4)))
	bh = m.T0[d5].(func(*base.Module, i) i)(m, b)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 4, 4)))
	d8 = *I(p.Add(a, u(bh)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = (d7 - d8) >> 2
	d9 = *I(p.Add(a, v(u(j))+12))
	ea = *I(p.Add(a, u(b)))
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(ea)), 84, 4)))
	o = m.T0[eb].(func(*base.Module, i) i)(m, b)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	ee = base.B2i32(K < 0)
	if K < 0 {
		goto Z
	}
	bi = o
aa:
	ef = *I(p.Add(a, v(u(o))+4))
	if K < 0 {
		goto ab
	}
	bj = K
ac:
	eg = Fn52155(m, d9, bi, bj+1)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = eg
	ei = *I(p.Add(a, v(u(o))+4))
	bk = i(*S(p.Add(a, v(u(o))+11)))
	if bk < 0 {
		goto ad
	}
	bl = bk
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = bl
	ej = *I(p.Add(a, v(u(j))+12))
	ek = *I(p.Add(a, u(b)))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(ek)), 92, 4)))
	q = m.T0[el].(func(*base.Module, i) i)(m, b)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	en = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	eo = base.B2i32(L < 0)
	if L < 0 {
		goto af
	}
	bm = q
ag:
	ep = *I(p.Add(a, v(u(q))+4))
	if L < 0 {
		goto ah
	}
	bn = L
ai:
	eq = Fn52155(m, ej, bm, bn+1)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = eq
	es = *I(p.Add(a, v(u(q))+4))
	bo = i(*S(p.Add(a, v(u(q))+11)))
	if bo < 0 {
		goto aj
	}
	bp = bo
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = bp
	et = *I(p.Add(a, u(b)))
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(et)), 68, 4)))
	ev = m.T0[eu].(func(*base.Module, i) i)(m, b)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	bq = ev + -1
	if 4 < u(bq) {
		br = a1
		goto al
	}
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(bq<<2)), 10818940, 4)))
	br = ex
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = br
	ey = *I(p.Add(a, u(b)))
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(ey)), 60, 4)))
	eA = m.T0[ez].(func(*base.Module, i) i)(m, b)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	bs = eA + -1
	if 4 < u(bs) {
		bt = 0
		goto am
	}
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(bs<<2)), 10818940, 4)))
	bt = eC
am:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = bt
	eD = *I(p.Add(a, u(b)))
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(eD)), 52, 4)))
	bu = m.T0[eE].(func(*base.Module, i) i)(m, b)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if u(bu+-1) < 3 {
		goto an
	}
	bv = 0
ao:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = bv
	eG = *I(p.Add(a, v(u(c))+8))
	eH = Fn28304(m, eG<<3)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = eH
	eJ = *I(p.Add(a, v(u(c))+8))
	eK = Fn28304(m, eJ<<3)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = eK
	eM = *I(p.Add(a, v(u(c))+8))
	if eM == 0 {
		goto d
	}
	h = 0
ap:
	eN = *I(p.Add(a, u(b)))
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(eN)), 104, 4)))
	eP = m.T0[eO].(func(*base.Module, i) i)(m, b)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(eP)), 0, 4)))
	bw = 2
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(eR+h<<(uint(bw)%32))), 0, 4)))
	e = eS + 4
	eT = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 136, 1))))
	if eT&bw == 0 {
		goto e
	}
	bx = *I(p.Add(a, v(u(D))+8))
	if bx == 0 {
		goto aq
	}
	eU = *I(p.Add(a, v(u(D))+4))
	by = bx << 2
	ah = eU
ar:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	eV = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 4, 4)))
	if eV != 1 {
		goto as
	}
	bA = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(eW)), 20, 4)))
	bB = m.T0[eX].(func(*base.Module, i) i)(m, e)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(eZ+-48)), 0, 4)))
	bC = bB + e0
	e1 = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 4)))
	e2 = *I(p.Add(a, base.MemoryEA(m, v(u(e1)), 20, 4)))
	ai = m.T0[e2].(func(*base.Module, i) i)(m, bC)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	e5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(ai)), 11, 1))))
	if e5 < 0 {
		goto at
	}
	bD = ai
au:
	e6 = *I(p.Add(a, u(bz)))
	e7 = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 112, 4)))
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(e7)), 32, 4)))
	e9 = m.T0[e8].(func(*base.Module, i, i, i) i)(m, bA, bD, e6)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if e9 == 0 {
		goto av
	}
as:
	bE = by + -4
	if bE != 0 {
		by = bE
		ah = ah + 4
		goto ar
	}
aq:
	if J == 0 {
		goto e
	}
	fb = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aj = fb
aw:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	if ak == 0 {
		goto ax
	}
	fc = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 72, 4)))
	if fc == 0 {
		goto ay
	}
	bF = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(fd)), 36, 4)))
	al = m.T0[fe].(func(*base.Module, i) i)(m, e)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	fg = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	fh = i(*S(p.Add(a, base.MemoryEA(m, v(u(al)), 11, 1))))
	if fh < 0 {
		goto az
	}
	bG = al
aA:
	fi = *I(p.Add(a, v(u(ak))+72))
	fj = *I(p.Add(a, base.MemoryEA(m, v(u(fi)), 40, 4)))
	fk = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 112, 4)))
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(fk)), 32, 4)))
	fm = m.T0[fl].(func(*base.Module, i, i, i) i)(m, bF, bG, fj)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if fm == 0 {
		goto e
	}
ay:
	fo = *I(p.Add(a, u(aj)))
	aj = fo
	goto aw
u:
	aU = aa
	goto v
x:
	ab = de
	goto y
z:
	aY = dg
	goto A
D:
	di = *I(p.Add(a, v(u(f))+12))
	*I(p.Add(a, v(u(f))+12)) = di + -1
	goto d
M:
	a3 = dm
	goto N
P:
	a5 = dv
	goto Q
R:
	a8 = dI
	goto S
T:
	bc = dP
	goto U
V:
	bd = dW
	goto W
X:
	bg = d1
	goto Y
Z:
	bi = ed
	goto aa
ab:
	bj = ef
	goto ac
ad:
	bl = ei
	goto ae
af:
	bm = en
	goto ag
ah:
	bn = ep
	goto ai
aj:
	bp = es
	goto ak
an:
	bv = 4 - bu
	goto ao
f:
	if J != 0 {
		goto b
	}
	g4 = *I(p.Add(a, v(u(g))+24))
	g5 = *I(p.Add(a, v(u(g))+12))
	if g4 != g5 {
		goto aB
	}
	g6 = *I(p.Add(a, v(u(g))+28))
	g7 = *I(p.Add(a, v(u(g))+16))
	if g6 == g7 {
		goto b
	}
aB:
	ck = *I(p.Add(a, k[9]))
	g8 = *I(p.Add(a, u(b)))
	g9 = *I(p.Add(a, base.MemoryEA(m, v(u(g8)), 84, 4)))
	av = m.T0[g9].(func(*base.Module, i) i)(m, b)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	hb = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	hc = i(*S(p.Add(a, base.MemoryEA(m, v(u(av)), 11, 1))))
	if hc < 0 {
		goto aC
	}
	cl = av
aD:
	hd = *I(p.Add(a, v(u(g))+24))
	he = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 112, 4)))
	hf = *I(p.Add(a, base.MemoryEA(m, v(u(he)), 32, 4)))
	hg = m.T0[hf].(func(*base.Module, i, i, i) i)(m, ck, cl, hd)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	if hg != 0 {
		goto b
	}
	cm = *I(p.Add(a, k[9]))
	hi = *I(p.Add(a, u(b)))
	hj = *I(p.Add(a, base.MemoryEA(m, v(u(hi)), 92, 4)))
	aw = m.T0[hj].(func(*base.Module, i) i)(m, b)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	hl = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	hm = i(*S(p.Add(a, base.MemoryEA(m, v(u(aw)), 11, 1))))
	if hm < 0 {
		goto aE
	}
	cn = aw
aF:
	hn = *I(p.Add(a, v(u(g))+28))
	ho = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 112, 4)))
	hp = *I(p.Add(a, base.MemoryEA(m, v(u(ho)), 32, 4)))
	hq = m.T0[hp].(func(*base.Module, i, i, i) i)(m, cm, cn, hn)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	if hq != 0 {
		goto b
	}
	hs = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ax = hs
aG:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	if T == 0 {
		goto aH
	}
	ht = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 72, 4)))
	if ht == 0 {
		goto aI
	}
	co = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	hu = *I(p.Add(a, u(e)))
	hv = *I(p.Add(a, base.MemoryEA(m, v(u(hu)), 36, 4)))
	ay = m.T0[hv].(func(*base.Module, i) i)(m, e)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	hx = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	hy = i(*S(p.Add(a, base.MemoryEA(m, v(u(ay)), 11, 1))))
	if hy < 0 {
		goto aJ
	}
	cp = ay
aK:
	hz = *I(p.Add(a, v(u(T))+4))
	hA = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 112, 4)))
	hB = *I(p.Add(a, base.MemoryEA(m, v(u(hA)), 32, 4)))
	hC = m.T0[hB].(func(*base.Module, i, i, i) i)(m, co, cp, hz)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	if hC == 0 {
		goto aL
	}
aI:
	hE = *I(p.Add(a, u(ax)))
	ax = hE
	goto aG
h:
	gT = *I(p.Add(a, v(u(c))+16))
	cf = gT + h<<3
	gU = *I(p.Add(a, v(u(j))+12))
	gV = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	gW = *I(p.Add(a, base.MemoryEA(m, v(u(gV)), 36, 4)))
	s = m.T0[gW].(func(*base.Module, i) i)(m, e)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	gY = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	gZ = base.B2i32(R < 0)
	if R < 0 {
		goto aM
	}
	cg = s
aN:
	g0 = *I(p.Add(a, v(u(s))+4))
	if R < 0 {
		goto aO
	}
	ch = R
aP:
	g1 = Fn52155(m, gU, cg, ch+1)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 4))) = g1
	g3 = *I(p.Add(a, v(u(s))+4))
	ci = i(*S(p.Add(a, v(u(s))+11)))
	if ci < 0 {
		goto aQ
	}
	cj = ci
aR:
	*I(p.Add(a, base.MemoryEA(m, v(u(cf)), 4, 4))) = cj
	goto f
i:
	gD = *I(p.Add(a, v(u(c))+12))
	b8 = gD + h<<3
	gE = *I(p.Add(a, v(u(j))+12))
	gF = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	gG = *I(p.Add(a, base.MemoryEA(m, v(u(gF)), 20, 4)))
	b9 = m.T0[gG].(func(*base.Module, i) i)(m, e)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	gI = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 4)))
	gJ = *I(p.Add(a, base.MemoryEA(m, v(u(gI+-48)), 0, 4)))
	ca = b9 + gJ
	gK = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 4)))
	gL = *I(p.Add(a, base.MemoryEA(m, v(u(gK)), 20, 4)))
	r = m.T0[gL].(func(*base.Module, i) i)(m, ca)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	gN = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	gO = base.B2i32(Q < 0)
	if Q < 0 {
		goto aS
	}
	cb = r
aT:
	gP = *I(p.Add(a, v(u(r))+4))
	if Q < 0 {
		goto aU
	}
	cc = Q
aV:
	gQ = Fn52155(m, gE, cb, cc+1)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 4))) = gQ
	gS = *I(p.Add(a, v(u(r))+4))
	cd = i(*S(p.Add(a, v(u(r))+11)))
	if cd < 0 {
		goto aW
	}
	ce = cd
aX:
	*I(p.Add(a, base.MemoryEA(m, v(u(b8)), 4, 4))) = ce
	if b7 != 0 {
		goto f
	}
	goto h
j:
	b7 = 0
	goto i
av:
	gk = *I(p.Add(a, u(e)))
	gl = *I(p.Add(a, base.MemoryEA(m, v(u(gk)), 20, 4)))
	b2 = m.T0[gl].(func(*base.Module, i) i)(m, e)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	gn = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
	gp = *I(p.Add(a, base.MemoryEA(m, v(u(gn+-48)), 0, 4)))
	b3 = b2 + gp
	gq = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 4)))
	gr = *I(p.Add(a, base.MemoryEA(m, v(u(gq)), 20, 4)))
	at = m.T0[gr].(func(*base.Module, i) i)(m, b3)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	gt = i(*S(p.Add(a, base.MemoryEA(m, v(u(at)), 11, 1))))
	gu = *I(p.Add(a, u(at)))
	gv = *I(p.Add(a, u(b)))
	gw = *I(p.Add(a, base.MemoryEA(m, v(u(gv+-48)), 0, 4)))
	b4 = l + gw
	gx = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 4)))
	gy = *I(p.Add(a, base.MemoryEA(m, v(u(gx)), 20, 4)))
	au = m.T0[gy].(func(*base.Module, i) i)(m, b4)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	gA = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	gB = i(*S(p.Add(a, base.MemoryEA(m, v(u(au)), 11, 1))))
	if gt < 0 {
		goto aY
	}
	b5 = at
aZ:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = b5
	if gB < 0 {
		goto a0
	}
	b6 = au
a1:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4))) = b6
	Fn52178(m, 1828, 0, d+48)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	t = d
	w = 1
	goto c
e:
	fM = i(*B(p.Add(a, v(u(D))+136)))
	if fM&4 == 0 {
		goto j
	}
	ap = 0
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 4, 4)))
	if bO == ap {
		O = ap
		goto k
	}
	bP = bN
	N = bO
a2:
	fN = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	if fN == 0 {
		goto l
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	fO = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	fP = *I(p.Add(a, base.MemoryEA(m, v(u(fO)), 20, 4)))
	bR = m.T0[fP].(func(*base.Module, i) i)(m, e)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	fR = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 4)))
	fS = *I(p.Add(a, base.MemoryEA(m, v(u(fR+-48)), 0, 4)))
	bS = bR + fS
	fT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 4)))
	fU = *I(p.Add(a, base.MemoryEA(m, v(u(fT)), 20, 4)))
	aq = m.T0[fU].(func(*base.Module, i) i)(m, bS)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	fW = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	fX = i(*S(p.Add(a, base.MemoryEA(m, v(u(aq)), 11, 1))))
	if fX < 0 {
		goto a3
	}
	bT = aq
a4:
	fY = *I(p.Add(a, v(u(N))+8))
	fZ = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 112, 4)))
	f0 = *I(p.Add(a, base.MemoryEA(m, v(u(fZ)), 32, 4)))
	f1 = m.T0[f0].(func(*base.Module, i, i, i) i)(m, bQ, bT, fY)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	if f1 != 0 {
		goto l
	}
	f3 = *I(p.Add(a, v(u(c))+12))
	bU = f3 + h<<3
	bV = *I(p.Add(a, v(u(N))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 4))) = bV
	f4 = Fn9478(m, bV)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(bU)), 4, 4))) = f4
	O = 1
k:
	if J == 0 {
		goto m
	}
	f5 = *I(p.Add(a, u(E)))
	ar = f5
a5:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	if P == 0 {
		goto m
	}
	f6 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	if f6 == 0 {
		goto a6
	}
	bY = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	f7 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f8 = *I(p.Add(a, base.MemoryEA(m, v(u(f7)), 36, 4)))
	as = m.T0[f8].(func(*base.Module, i) i)(m, e)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ga = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	gb = i(*S(p.Add(a, base.MemoryEA(m, v(u(as)), 11, 1))))
	if gb < 0 {
		goto a7
	}
	bZ = as
a8:
	gc = *I(p.Add(a, v(u(P))+8))
	gd = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 112, 4)))
	ge = *I(p.Add(a, base.MemoryEA(m, v(u(gd)), 32, 4)))
	gf = m.T0[ge].(func(*base.Module, i, i, i) i)(m, bY, bZ, gc)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	if gf == 0 {
		goto a9
	}
a6:
	gh = *I(p.Add(a, u(ar)))
	ar = gh
	goto a5
at:
	bD = e4
	goto au
ax:
	fp = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	fq = *I(p.Add(a, base.MemoryEA(m, v(u(fp)), 36, 4)))
	am = m.T0[fq].(func(*base.Module, i) i)(m, e)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	ft = i(*S(p.Add(a, base.MemoryEA(m, v(u(am)), 11, 1))))
	fu = *I(p.Add(a, u(b)))
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(fu+-48)), 0, 4)))
	bH = l + fv
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 4)))
	fx = *I(p.Add(a, base.MemoryEA(m, v(u(fw)), 20, 4)))
	an = m.T0[fx].(func(*base.Module, i) i)(m, bH)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = i(*S(p.Add(a, base.MemoryEA(m, v(u(an)), 11, 1))))
	fA = *I(p.Add(a, u(an)))
	fB = *I(p.Add(a, u(b)))
	fC = *I(p.Add(a, base.MemoryEA(m, v(u(fB)), 36, 4)))
	bI = m.T0[fC].(func(*base.Module, i) i)(m, b)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	fE = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	fF = *I(p.Add(a, base.MemoryEA(m, v(u(fE+-48)), 0, 4)))
	bJ = bI + fF
	fG = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4)))
	fH = *I(p.Add(a, base.MemoryEA(m, v(u(fG)), 20, 4)))
	ao = m.T0[fH].(func(*base.Module, i) i)(m, bJ)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	fJ = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	fK = i(*S(p.Add(a, base.MemoryEA(m, v(u(ao)), 11, 1))))
	if fz < 0 {
		goto ba
	}
	bK = an
bb:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = bK
	if ft < 0 {
		goto bc
	}
	bL = am
bd:
	*I(p.Add(a, v(u(d))+32)) = bL
	if fK < 0 {
		goto be
	}
	bM = ao
bf:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = bM
	Fn52178(m, 1829, 0, d+32)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	t = d
	w = 1
	goto c
az:
	bG = fg
	goto aA
ba:
	bK = fA
	goto bb
bc:
	bL = fs
	goto bd
be:
	bM = fJ
	goto bf
bg:
	O = ap
	goto k
l:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 4, 4)))
	if bX != 0 {
		bP = bW
		N = bX
		goto a2
	}
	goto bg
a3:
	bT = fW
	goto a4
a9:
	gi = *I(p.Add(a, v(u(c))+16))
	b0 = gi + h<<3
	b1 = *I(p.Add(a, v(u(P))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 4))) = b1
	gj = Fn9478(m, b1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b0)), 4, 4))) = gj
	if O != 0 {
		goto f
	}
	b7 = 1
	goto i
m:
	if O == 0 {
		goto j
	}
	goto h
a7:
	bZ = ga
	goto a8
aY:
	b5 = gu
	goto aZ
a0:
	b6 = gA
	goto a1
aS:
	cb = gN
	goto aT
aU:
	cc = gP
	goto aV
aW:
	ce = gS
	goto aX
aM:
	cg = gY
	goto aN
aO:
	ch = g0
	goto aP
aQ:
	cj = g3
	goto aR
b:
	cw = h + 1
	h5 = *I(p.Add(a, v(u(c))+8))
	if u(cw) < u(h5) {
		h = cw
		goto ap
	}
	goto d
aC:
	cl = hb
	goto aD
aE:
	cn = hl
	goto aF
aL:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 88, 4)))
	if ct == 0 {
		goto b
	}
	hU = i(*B(p.Add(a, base.MemoryEA(m, v(u(ct)), 40, 1))))
	if hU != 0 {
		goto b
	}
	hV = *I(p.Add(a, u(b)))
	hW = *I(p.Add(a, base.MemoryEA(m, v(u(hV+-48)), 0, 4)))
	cu = l + hW
	hX = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 4)))
	hY = *I(p.Add(a, base.MemoryEA(m, v(u(hX)), 20, 4)))
	aB = m.T0[hY].(func(*base.Module, i) i)(m, cu)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	h0 = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	h1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(aB)), 11, 1))))
	h2 = *I(p.Add(a, v(u(c))+16))
	h3 = *I(p.Add(a, base.MemoryEA(m, v(u(h2+h<<3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = h3
	if h1 < 0 {
		goto bh
	}
	cv = aB
bi:
	*I(p.Add(a, v(u(d))+16)) = cv
	Fn52178(m, 3733, 0, d+16)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	t = d
	w = 1
	goto c
aH:
	hF = *I(p.Add(a, v(u(c))+16))
	hG = *I(p.Add(a, base.MemoryEA(m, v(u(hF+h<<3)), 0, 4)))
	hH = *I(p.Add(a, u(b)))
	hI = *I(p.Add(a, base.MemoryEA(m, v(u(hH+-48)), 0, 4)))
	cq = l + hI
	hJ = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 0, 4)))
	hK = *I(p.Add(a, base.MemoryEA(m, v(u(hJ)), 20, 4)))
	az = m.T0[hK].(func(*base.Module, i) i)(m, cq)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	hM = i(*S(p.Add(a, base.MemoryEA(m, v(u(az)), 11, 1))))
	hN = *I(p.Add(a, u(az)))
	hO = *I(p.Add(a, u(b)))
	hP = *I(p.Add(a, base.MemoryEA(m, v(u(hO)), 92, 4)))
	aA = m.T0[hP].(func(*base.Module, i) i)(m, b)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	hR = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	hS = i(*S(p.Add(a, base.MemoryEA(m, v(u(aA)), 11, 1))))
	if hM < 0 {
		goto bj
	}
	cr = az
bk:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = cr
	*I(p.Add(a, u(d))) = hG
	if hS < 0 {
		goto bl
	}
	cs = aA
bm:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = cs
	Fn52178(m, 3734, 0, d)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	t = d
	w = 1
	goto c
aJ:
	cp = hx
	goto aK
bj:
	cr = hN
	goto bk
bl:
	cs = hR
	goto bm
bh:
	cv = h0
	goto bi
}
func Fn27130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, bG, c, bH, bI, o, bJ, aE, bK, aF, aG, aH, bL, z, A, bM i
	var Z, aI, bN, C, aJ, bO, bP, bQ, bR, bS, bT, bU, bV, bW, aK, bX i
	var aL, bY, D, aM, bZ, aN, aO, b0, q, b1, b2, b3, b4, b5, b6, aP i
	var aa, aQ, b7, d, l, b8, b9, ca, cb, r, ab, ac, cc, E, aR, cd i
	var ce, cf, cg, ch, ad, aS, ci, ae, aT, cj, F, ck, af, cl, cm, cn i
	var f, ag, co, cp, G, aU, cq, cr, K, cs, aV, L, ct, cu, cv, cw i
	var cx, ah, aW, ai, aX, cy, aY, cz, aZ, a0, cA, cB, cC, cD, aj, cE i
	var cF, cG, a1, cH, ak, al, cI, cJ, cK, cL, cM, a2, cN, cO, cP, cQ i
	var cR, cS, cT, cU, cV, am, cW, a3, a4, an, a5, cX, cY, cZ, c0, a6 i
	var a7, a8, ao, c1, c2, c3, a9, ba, c4, bb, ap, c5, c6, c7, bc, s i
	var bd, c8, N, O, c9, be, da, t, bf, db, dc, dd, de, df, dg, dh i
	var di, dj, dk, dl, bg, dm, g, aq, ar, dn, do, bh, dp, dq, dr, bi i
	var bj, ds, dt, bk, du, dv, dw, dx, dy, dz, dA, dB, dC, as, at, dD i
	var dE, P, bl, dF, dG, dH, dI, dJ, au, bm, dK, av, bn, dL, dM, dN i
	var bo, dO, n, aw, bp, dP, w, bq, dQ, dR, dS, dT, dU, dV, dW, dX i
	var dY, dZ, br, d0, Q, bs, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea i
	var eb, ec, bt, ed, R, ax, ay, ee, ef, eg, eh, ei, ej, ek, el, bu i
	var bv, em, en, eo, ep, eq, bw, az, er, es, et, eu, bx, ev, ew, x i
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, by, eG, y, eH, bz, bA, aA i
	var eI, eJ, eK, eL, bB, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW i
	var bC, bD, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, aB, e8, e9 i
	var fa, fb, fc, T, fd, V, fe, e, W, ff, X, fg, Y i
	var bE, bF, aC, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq j
	_, _, _, _, _, _, _ = cL, du, eg, e4, e6, e8, fa
	aD = 0
	bE = 0
	bG = m.G0
	c = bG - 192
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = bE
	*I(p.Add(a, v(u(c))+180)) = aD
	*J(p.Add(a, v(u(c))+172)) = bE
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(c))+168)) = bH
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	o = Fn9478(m, bI)
	a = m.M
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6224, 1))))
	if bJ&66 == aD {
		goto i
	}
	aE = *I(p.Add(a, v(u(l0))+1936))
	if aE == 999999 {
		goto v
	}
	if 80015 < u(aE) {
		goto i
	}
v:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if bK != 0 {
		goto w
	}
	Y = 0
g:
	m.G0 = c + 192
	return Y
i:
	aG = 0
	*I(p.Add(a, v(u(c))+164)) = aG
	bF = 0
	*J(p.Add(a, v(u(c))+156)) = bF
	*I(p.Add(a, v(u(c))+152)) = aG
	*J(p.Add(a, v(u(c))+144)) = bF
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	z = aH
x:
	if z == aH+bL<<2 {
		goto y
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if bM != 3 {
		goto z
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1684, 4)))
	if Z == 0 {
		goto j
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	C = aI
A:
	if C == aI+bN*28 {
		goto j
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bP = *I(p.Add(a, u(A)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 112, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 32, 4)))
	bS = m.T0[bR].(func(*base.Module, i, i, i) i)(m, aJ, bO, bP)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != 0 {
		C = C + 28
		goto A
	}
	Fn24838(m, c+144, A)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
z:
	z = z + 4
	goto x
w:
	aF = 0
	*I(p.Add(a, v(u(l2))+104)) = aF
	Y = aF
	goto g
b:
	W = *I(p.Add(a, v(u(c))+144))
	if W == 0 {
		goto B
	}
	*I(p.Add(a, v(u(c))+148)) = W
	ff = *I(p.Add(a, v(u(c))+152))
	Fn9018(m, W, ff-W)
	a = m.M
B:
	X = *I(p.Add(a, v(u(c))+156))
	if X == 0 {
		Y = e
		goto g
	}
	*I(p.Add(a, v(u(c))+160)) = X
	fg = *I(p.Add(a, v(u(c))+164))
	Fn9018(m, X, fg-X)
	a = m.M
	Y = e
	goto g
c:
	e = 1
	goto b
a:
	fc = i(m.ExcTag)
	fq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
	if T == 0 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = T
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4)))
	Fn9018(m, T, fd-T)
	a = m.M
C:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	if V == 0 {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = V
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	Fn9018(m, V, fe-V)
	a = m.M
D:
	{
		m.ExcTag = u(fc)
		m.ExcVals[0] = v(fq)
		m.ExcPending = 1
	}
	return 0
y:
	aK = 0
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1684, 4)))
	if bX == aK {
		s = aK
		goto e
	}
	aL = *I(p.Add(a, v(u(l2))+4))
	bY = *I(p.Add(a, v(u(l2))+8))
	D = aL
E:
	if D == aL+bY<<2 {
		goto F
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	if bZ != 1 {
		goto k
	}
	aN = *I(p.Add(a, v(u(l1))+1684))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 8, 4)))
	q = aO
G:
	if q == aO+b0*28 {
		goto k
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 4)))
	b3 = *I(p.Add(a, u(aM)))
	b4 = Fn27192(m, b2, b3)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == 0 {
		goto H
	}
	Fn24838(m, c+144, q)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
H:
	q = q + 28
	goto G
I:
	bV = *I(p.Add(a, u(A)))
	*I(p.Add(a, v(u(c))+48)) = bV
	Fn52178(m, 3821, 0, c+48)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto c
j:
	goto I
e:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 84, 4)))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	N = bd
J:
	if N == bd+c8<<2 {
		goto K
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	if c9 != 0 {
		goto L
	}
	be = *I(p.Add(a, v(u(c))+172))
	da = *I(p.Add(a, v(u(c))+176))
	t = be
M:
	if t == be+da<<2 {
		goto N
	}
	bf = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 0, 4)))
	dd = *I(p.Add(a, u(O)))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 112, 4)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(de)), 32, 4)))
	dg = m.T0[df].(func(*base.Module, i, i, i) i)(m, bf, dc, dd)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg != 0 {
		goto O
	}
	di = *I(p.Add(a, u(t)))
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(di)), 20, 1))) = b(dj)
L:
	N = N + 4
	goto J
F:
	aP = 0
	aa = *I(p.Add(a, v(u(l1))+1684))
	if aa == aP {
		s = aP
		goto e
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	d = aQ
	l = 0
P:
	if d == aQ+b7*28 {
		goto Q
	}
	b8 = *I(p.Add(a, v(u(l3))+12))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ca = Fn27012(m, l0, b8, b9, c+184)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	r = 1
	if ca != 0 {
		e = r
		goto b
	}
	ab = *I(p.Add(a, v(u(c))+144))
	ac = *I(p.Add(a, v(u(c))+148))
	if ab == ac {
		ae = ab
		aT = ac
		goto R
	}
	cc = *I(p.Add(a, u(d)))
	E = ab
S:
	aR = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 112, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 32, 4)))
	cg = m.T0[cf].(func(*base.Module, i, i, i) i)(m, aR, cc, cd)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg == 0 {
		aS = E
		goto T
	}
	ad = E + 4
	if ad != ac {
		E = ad
		goto S
	}
	aS = ad
T:
	ci = *I(p.Add(a, v(u(c))+148))
	ae = aS
	aT = ci
R:
	if ae == aT {
		goto U
	}
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if cj != 0 {
		am = l
		goto h
	}
U:
	F = *I(p.Add(a, v(u(l0))+12))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	af = *I(p.Add(a, v(u(F))+4))
	if u(ck-af) < 32 {
		goto V
	}
	*I(p.Add(a, v(u(F))+4)) = af + 32
	f = af
W:
	if f == 0 {
		e = r
		goto b
	}
	aC = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = aC
	ag = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 4))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = aC
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = aC
	co = 1
	*H(p.Add(a, v(u(f))+20)) = h(co)
	*I(p.Add(a, v(u(c))+80)) = f
	cp = *I(p.Add(a, v(u(l3))+16))
	G = *I(p.Add(a, u(d)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(aU) <= u(o+5) {
		K = ag
		goto l
	}
	cq = Fn9463(m, G, cp, o)
	a = m.M
	if cq != 0 {
		K = ag
		goto l
	}
	cr = Fn9463(m, G+o, 11021400, 5)
	a = m.M
	K = base.B2i32(cr == 0)
l:
	if K == 0 {
		ah = f
		aW = G
		ai = aU
		aX = l
		goto X
	}
	fh = Fn9458(m, G+o+5, c+56, 10)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aV = base.I32_wrap_i64(fh)
	if u(aV) < u(l) {
		goto Y
	}
	L = aV
Z:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	cu = *I(p.Add(a, v(u(l3))+16))
	if ct != cu {
		goto aa
	}
	cv = *I(p.Add(a, v(u(d))+4))
	cw = *I(p.Add(a, u(d)))
	cx = *I(p.Add(a, v(u(c))+80))
	ah = cx
	aW = cw
	ai = cv
	aX = L
X:
	cy = *I(p.Add(a, v(u(l0))+12))
	aY = Fn52155(m, cy, aW, ai)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = aY
	if aY != 0 {
		goto ab
	}
	aZ = 0
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4))) = aZ
	a0 = *I(p.Add(a, v(u(c))+80))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	if cA != 0 {
		ak = a0
		al = aX
		goto m
	}
	e = r
	goto b
k:
	D = D + 4
	goto E
Q:
	cW = *I(p.Add(a, v(u(c))+176))
	if cW == 0 {
		s = l
		goto e
	}
	a3 = *I(p.Add(a, v(u(l2))+8))
	a4 = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(c))+80)) = c + 168
	if a3 == 0 {
		goto ad
	}
	an = a4
ae:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 4, 4)))
	if cX != 1 {
		goto af
	}
	cY = *I(p.Add(a, u(a5)))
	cZ = Fn27194(m, c+80, cY)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ != 0 {
		goto c
	}
af:
	a6 = an + 4
	if a6 != a4+a3<<2 {
		an = a6
		goto ae
	}
ad:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	a8 = *I(p.Add(a, v(u(l2))+20))
	*I(p.Add(a, v(u(c))+80)) = c + 168
	if a7 == 0 {
		goto ag
	}
	ao = a8
ah:
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	c2 = Fn27195(m, c+80, c1)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 != 0 {
		goto c
	}
	a9 = ao + 4
	if a9 != a8+a7<<2 {
		ao = a9
		goto ah
	}
ag:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 116, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 0, 4)))
	*I(p.Add(a, v(u(c))+80)) = c + 168
	if ba == bb {
		s = l
		goto e
	}
	ap = ba
ai:
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	c6 = Fn27196(m, c+80, c5)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 != 0 {
		goto c
	}
	bc = *I(p.Add(a, u(ap)))
	if bc != bb {
		ap = bc
		goto ai
	}
	s = l
	goto e
h:
	d = d + 28
	l = am
	goto P
V:
	cl = Fn52150(m, F, 32)
	a = m.M
	cm = m.ExcPending
	if cm == 0 {
		f = cl
		goto W
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 20, 1))) = b(cI)
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 0, 4)))
	*I(p.Add(a, v(u(ak))+8)) = cK
	cL = Fn23854(m, c+168, c+80)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4)))
	cN = *I(p.Add(a, v(u(l3))+12))
	if a2 != cN {
		goto aj
	}
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	cP = *I(p.Add(a, v(u(l3))+16))
	if K^1|base.B2i32(cO == cP) != 0 {
		am = al
		goto h
	}
aj:
	cQ = *I(p.Add(a, v(u(c))+80))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 0, 4)))
	cS = Fn27012(m, l0, a2, cR, c+184)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if cS != 0 {
		e = r
		goto b
	}
	cU = *I(p.Add(a, v(u(c))+80))
	Fn24838(m, c+156, cU)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	am = al
	goto h
aa:
	cB = *I(p.Add(a, u(d)))
	fi = Fn9458(m, cB+o+5, c+56, 10)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *I(p.Add(a, v(u(l3))+28))
	aj = base.I32_wrap_i64(fi)
	cE = *I(p.Add(a, v(u(c))+80))
	cF = Fn27089(m, l0, cD, aj, cE, 1)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF != 0 {
		e = r
		goto b
	}
	if u(aj) < u(L) {
		goto ak
	}
	a1 = aj
al:
	cH = *I(p.Add(a, v(u(c))+80))
	ak = cH
	al = a1
	goto m
Y:
	L = l
	goto Z
ab:
	aZ = ai
	goto ac
ak:
	a1 = L
	goto al
K:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 100, 4)))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	g = bg
	aq = s
am:
	if g == bg+dm<<2 {
		goto an
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	if dn != 0 {
		bi = ar
		bj = aq
		goto ao
	}
	do = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	bh = aq + 1
	dp = Fn27089(m, l0, do, bh, ar, 0)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp != 0 {
		goto c
	}
	dr = *I(p.Add(a, u(g)))
	bi = dr
	bj = bh
ao:
	ds = Fn27191(m, bi)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bk = 1
	if ds != 0 {
		e = bk
		goto b
	}
	du = Fn23854(m, c+168, g)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4)))
	dx = *I(p.Add(a, u(g)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(dx)), 0, 4)))
	dz = Fn27012(m, l0, dw, dy, c+184)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if dz != 0 {
		e = bk
		goto b
	}
	dB = *I(p.Add(a, v(u(l3))+24))
	dC = *I(p.Add(a, v(u(l3))+12))
	if dB != dC {
		goto n
	}
	as = *I(p.Add(a, v(u(c))+144))
	at = *I(p.Add(a, v(u(c))+148))
	if as == at {
		av = as
		bn = at
		goto ap
	}
	dD = *I(p.Add(a, u(g)))
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(dD)), 0, 4)))
	P = as
aq:
	bl = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 112, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 32, 4)))
	dI = m.T0[dH].(func(*base.Module, i, i, i) i)(m, bl, dE, dF)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI == 0 {
		bm = P
		goto ar
	}
	au = P + 4
	if au != at {
		P = au
		goto aq
	}
	bm = au
ar:
	dK = *I(p.Add(a, v(u(c))+148))
	av = bm
	bn = dK
ap:
	if av == bn {
		goto n
	}
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if dL != 0 {
		goto as
	}
n:
	dM = *I(p.Add(a, u(g)))
	Fn24838(m, c+156, dM)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
as:
	g = g + 4
	aq = bj
	goto am
N:
	dk = *I(p.Add(a, u(O)))
	*I(p.Add(a, v(u(c))+32)) = dk
	Fn52178(m, 3821, 0, c+32)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto c
O:
	t = t + 4
	goto M
an:
	bo = *I(p.Add(a, v(u(c))+172))
	dO = *I(p.Add(a, v(u(c))+176))
	n = bo
at:
	if n == bo+dO<<2 {
		goto au
	}
	aw = *I(p.Add(a, v(u(l1))+1684))
	if aw == 0 {
		goto o
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 4)))
	w = bp
av:
	if w == bp+dP*28 {
		goto o
	}
	bq = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(dQ)), 0, 4)))
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 112, 4)))
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(dT)), 32, 4)))
	dV = m.T0[dU].(func(*base.Module, i, i, i) i)(m, bq, dR, dS)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if dV != 0 {
		goto p
	}
	dX = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 1))))
	if dX != 0 {
		goto p
	}
	dY = *I(p.Add(a, u(n)))
	dZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(dY)), 20, 1))))
	if dZ != 0 {
		goto q
	}
p:
	w = w + 28
	goto av
r:
	eb = *I(p.Add(a, u(l1)))
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(eb)), 332, 4)))
	if ec != 0 {
		goto s
	}
	bt = *I(p.Add(a, v(u(c))+172))
	ed = *I(p.Add(a, v(u(c))+176))
	R = bt
	ax = 1
aw:
	if R == bt+ed<<2 {
		goto s
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	ee = *I(p.Add(a, v(u(l0))+v(k[10])))
	ef = *I(p.Add(a, base.MemoryEA(m, 0, 17708508, 4)))
	*I(p.Add(a, v(u(c))+16)) = ef
	*I(p.Add(a, v(u(c))+20)) = ee
	*I(p.Add(a, v(u(c))+24)) = ax
	eg = Fn9423(m, c+80, 57, 47684, c+16)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4)))
	ej = Fn27012(m, l0, ei, c+80, c+184)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej != 0 {
		goto c
	}
	el = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 21, 1))) = b(el)
	bu = c + 80
	bv = Fn9478(m, bu)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 28, 4))) = bv
	em = *I(p.Add(a, v(u(l0))+12))
	en = Fn52155(m, em, bu, bv)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	*I(p.Add(a, v(u(ay))+24)) = en
	R = R + 4
	ax = ax + 1
	goto aw
au:
	fk = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 136, 8)))
	*J(p.Add(a, v(u(l2))+136)) = fk & -17179869185
	goto r
ax:
	fj = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 136, 8)))
	*J(p.Add(a, v(u(l2))+136)) = fj | 17179869184
	goto r
q:
	goto ax
o:
	br = *I(p.Add(a, v(u(l2))+100))
	d0 = *I(p.Add(a, v(u(l2))+104))
	Q = br
ay:
	if Q == br+d0<<2 {
		goto az
	}
	bs = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(d1)), 0, 4)))
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(d3)), 0, 4)))
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 112, 4)))
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(d5)), 32, 4)))
	d7 = m.T0[d6].(func(*base.Module, i, i, i) i)(m, bs, d2, d4)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if d7 != 0 {
		goto aA
	}
	d9 = *I(p.Add(a, u(n)))
	ea = i(*B(p.Add(a, base.MemoryEA(m, v(u(d9)), 20, 1))))
	if ea != 0 {
		goto q
	}
aA:
	Q = Q + 4
	goto ay
az:
	n = n + 4
	goto at
s:
	fl = j(*U(p.Add(a, v(u(l0))+1500)))
	ep = Fn15020(m, l0+776, c+184, fl)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if ep != 0 {
		goto c
	}
	bw = 0
	*I(p.Add(a, v(u(c))+76)) = bw
	*I(p.Add(a, v(u(c))+72)) = l0
	*I(p.Add(a, v(u(c))+68)) = bw
	az = *I(p.Add(a, v(u(l0))+1028))
	*I(p.Add(a, v(u(c))+80)) = az
	base.MemoryFill(m, c+84, i(0), i(40))
	er = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 184, 4)))
	*I(p.Add(a, v(u(c))+124)) = er
	*I(p.Add(a, v(u(az))+184)) = c + 80
	es = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4)))
	et = Fn46334(m, l0, es, 2, c+76)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto d
	}
	bx = 1
	if et != 0 {
		aB = bx
		goto t
	}
	ev = *I(p.Add(a, v(u(l0))+1028))
	ew = *I(p.Add(a, v(u(l3))+24))
	x = Fn11138(m, c+56, ew)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto d
	}
	ey = Fn46840(m, ev, x, c+68)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto aB
	}
	eD = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < eD {
		goto aC
	}
	eE = *I(p.Add(a, u(x)))
	Fn9058(m, eE)
	a = m.M
aC:
	if ey != 0 {
		aB = bx
		goto t
	}
	eF = 0
	*B(p.Add(a, v(u(c))+55)) = b(eF)
	by = *I(p.Add(a, v(u(c))+160))
	eG = *I(p.Add(a, v(u(c))+156))
	y = eG
aD:
	if y == by {
		goto aE
	}
	eH = *I(p.Add(a, v(u(l0))+1028))
	bz = *I(p.Add(a, v(u(c))+68))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aA = Fn11138(m, c+56, bA)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto d
	}
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(eH)), 132, 4)))
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(eK+-48)), 0, 4)))
	bB = bz + eL
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(eM)), 12, 4)))
	fn = m.T0[eN].(func(*base.Module, i) j)(m, bB)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto u
	}
	eP = Fn48359(m, eJ, fn, aA, c+55)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto u
	}
	eZ = i(*S(p.Add(a, v(u(c))+67)))
	if -1 < eZ {
		goto aF
	}
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	Fn9058(m, e0)
	a = m.M
aF:
	if eP != 0 {
		goto f
	}
	e1 = i(*B(p.Add(a, v(u(c))+55)))
	if e1 != 1 {
		y = y + 4
		goto aD
	}
	*I(p.Add(a, u(c))) = bA
	Fn52178(m, 3822, 0, c)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto d
	}
f:
	aB = base.B2i32(y != by)
t:
	e8 = Fn46843(m, c+80)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	fa = Fn46335(m, c+72)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	e = aB
	goto b
d:
	e3 = i(m.ExcTag)
	fp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e4 = Fn46843(m, c+80)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	e6 = Fn46335(m, c+72)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	{
		m.ExcTag = u(e3)
		m.ExcVals[0] = v(fp)
		m.ExcPending = 1
	}
	goto a
aB:
	eA = i(m.ExcTag)
	fm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eB = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < eB {
		goto aG
	}
	eC = *I(p.Add(a, u(x)))
	Fn9058(m, eC)
	a = m.M
aG:
	{
		m.ExcTag = u(eA)
		m.ExcVals[0] = v(fm)
		m.ExcPending = 1
	}
	goto d
aE:
	eU = *I(p.Add(a, v(u(l2))+104))
	if eU == 0 {
		goto aH
	}
	*I(p.Add(a, v(u(l2))+104)) = 0
aH:
	eV = *I(p.Add(a, v(u(c))+176))
	Fn27154(m, l2+96, eV)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto d
	}
	bC = *I(p.Add(a, v(u(c))+176))
	if bC == 0 {
		goto f
	}
	bD = bC << 2
	if bD == 0 {
		goto f
	}
	eX = *I(p.Add(a, v(u(l2))+100))
	eY = *I(p.Add(a, v(u(c))+172))
	base.MemoryCopy(m, eX, eY, bD)
	goto f
u:
	eR = i(m.ExcTag)
	fo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eS = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 67, 1))))
	if -1 < eS {
		goto aI
	}
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	Fn9058(m, eT)
	a = m.M
aI:
	{
		m.ExcTag = u(eR)
		m.ExcVals[0] = v(fo)
		m.ExcPending = 1
	}
	goto d
}
func Fn27143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var cf, e, cg, C, aq, ch, ci, cj, ck, cl, cm, cn, P, co, ar, a1 i
	var cp, as, Q, a2, R, cq, cr, cs, q, at, au, D, a3, a4, ct, a5 i
	var cu, cv, S, cw, cx, a6, t, a7, cy, T, a8, cz, a9, ba, cA, cB i
	var cC, cD, bb, w, bc, cE, V, bd, cF, be, bf, bg, cG, cH, cI, cJ i
	var cK, cL, cM, bh, W, cN, cO, cP, bi, bj, cQ, cR, cS, cT, av, cU i
	var cV, cW, cX, aw, ax, bk, bl, ay, y, E, bm, X, F, bn, cY, cZ i
	var az, c0, bo, c1, aA, c2, c3, Y, Z, aa, bp, bq, br, bs, aB, ab i
	var bt, c4, c5, c6, ac, bu, c7, c8, c9, da, db, dc, dd, de, ad, df i
	var dg, z, dh, bv, aC, di, bw, dj, dk, dl, G, K, bx, by, dm, dn i
	var aD, do, dp, dq, dr, ds, dt, du, L, dv, aE, dw, dx, dy, A, N i
	var dz, aF, dA, dB, dC, dD, bz, aG, dE, bA, dF, dG, bB, f, dH, dI i
	var bC, aH, dJ, g, dK, ae, dL, dM, dN, dO, dP, dQ, bD, dR, dS, dT i
	var dU, af, dV, dW, bE, dX, dY, dZ, O, bF, aI, d0, d1, d2, d3, d4 i
	var ag, d5, d6, d7, ah, aJ, d8, bG, d9, ea, eb, ec, ed, ee, ef, eg i
	var eh, ei, r, ej, bH, bI, ek, el, em, en, aK, eo, ep, eq, ai, er i
	var bJ, es, bK, aL, aM, aj, bL, aN, et, bM, eu, bN, ak, ev, aO, ew i
	var ex, ey, aP, aQ, al, bO, aR, ez, bP, eA, bQ, bR, aS, aT, bS, bT i
	var eB, eC, eD, bU, eE, bV, bW, eF, eG, eH, n, eI, eJ, eK, eL, bX i
	var eM, aU, eN, eO, eP, eQ, eR, bY, bZ, eS, eT, eU, eV, am, b0, eW i
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, b1, aV, aW, aX, aY, o i
	var l, e7, b2, x, b3, e8, an, b4, e9, b5, fa, fb, fc, fd, fe, ff i
	var ao, b6, fg, fh, fi, fj, d, c, fk, fl, fm, fn, fo, fp, b7, fq i
	var fr, b8, b9, aZ, fs, ft, fu, fv, ap, fw, ca, fx, fy, s i
	var cb, cc, cd, fz, fA, a0, fB, fC, fD, fE, fF, ce, fG j
	_, _, _, _, _, _, _, _, _, _, _ = cS, dd, df, dA, dT, d3, eb, eK, eY, fn, fu
	cf = m.G0
	e = cf - 1296
	m.G0 = e
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 64, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 32, 4)))
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ci)), 193, 1))))
	if cj&16 == 0 {
		goto w
	}
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 332, 4)))
	if cl == 0 {
		goto x
	}
w:
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4)))
	cn = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(cm)), 260, 1))) = b(cn)
x:
	P = *I(p.Add(a, v(u(l0))+12))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	ar = *I(p.Add(a, v(u(P))+4))
	a1 = 0
	cp = *I(p.Add(a, u(l2)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 364, 4)))
	cb = base.I64_extend_i32_u(as) * 36
	Q = base.I32_wrap_i64(cb)
	if u(Q+4) < u(Q) {
		goto y
	}
	a2 = (Q + 11) & -8
z:
	if base.I32_wrap_i64(j(v(cb)>>32)) != 0 {
		goto A
	}
	R = a2
B:
	if u(co-ar) < u(R) {
		goto C
	}
	*I(p.Add(a, v(u(P))+4)) = ar + R
	q = ar
D:
	at = -1
	if q == 0 {
		s = at
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = as
	if as == 0 {
		goto E
	}
	au = 0
F:
	D = q + au
	cc = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(D+32)), 0, 8))) = cc
	a3 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(D+20)), 0, 1))) = b(a3)
	*I(p.Add(a, base.MemoryEA(m, v(u(D+16)), 0, 4))) = a3
	*I(p.Add(a, base.MemoryEA(m, v(u(D+12)), 0, 4))) = 15060140
	*J(p.Add(a, base.MemoryEA(m, v(u(D+4)), 0, 8))) = cc
	a4 = au + 36
	if Q != a4 {
		au = a4
		goto F
	}
E:
	ct = *I(p.Add(a, v(u(l0))+12))
	a5 = *I(p.Add(a, u(l2)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 468, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 472, 4)))
	S = Fn27160(m, ct, cu+cv)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	if S != 0 {
		goto G
	}
	cx = *I(p.Add(a, u(l2)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 364, 4)))
	if a6 == 0 {
		s = at
		goto d
	}
	t = q + 20
	a7 = a6
H:
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if cy != 1 {
		goto I
	}
	T = 0
	*B(p.Add(a, u(t))) = b(T)
	*I(p.Add(a, base.MemoryEA(m, v(u(t+-4)), 0, 4))) = T
	a8 = t + -16
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	Fn9058(m, cz)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(t+-12)), 0, 4))) = T
	*I(p.Add(a, u(a8))) = T
I:
	a9 = -1
	ba = a7 + a9
	if ba != 0 {
		t = t + 36
		a7 = ba
		goto H
	}
	s = a9
d:
	m.G0 = e + 1296
	return s
C:
	cq = Fn52150(m, P, R)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto J
	}
	q = cq
	goto D
y:
	a2 = a1
	goto z
A:
	R = a1
	goto B
J:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
G:
	cA = *I(p.Add(a, v(u(l2))+4))
	cB = Fn14789(m, cA, l0, 1)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	if cB == 0 {
		goto K
	}
	cD = *I(p.Add(a, u(l2)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 364, 4)))
	if bb == 0 {
		s = at
		goto d
	}
	w = q + 20
	bc = bb
L:
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if cE != 1 {
		goto M
	}
	V = 0
	*B(p.Add(a, u(w))) = b(V)
	*I(p.Add(a, base.MemoryEA(m, v(u(w+-4)), 0, 4))) = V
	bd = w + -16
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	Fn9058(m, cF)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(w+-12)), 0, 4))) = V
	*I(p.Add(a, u(bd))) = V
M:
	be = -1
	bf = bc + be
	if bf != 0 {
		w = w + 36
		bc = bf
		goto L
	}
	s = be
	goto d
K:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 312, 4)))
	cI = m.T0[cH].(func(*base.Module, i) i)(m, bg)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto b
	}
	Fn27144(m, l0, l2, cI, l6)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 1))))
	if cL != 1 {
		goto f
	}
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 4, 4)))
	if bh == 0 {
		goto f
	}
	W = bh
N:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 392, 4)))
	m.T0[cO].(func(*base.Module, i))(m, W)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 20, 4)))
	if bi != 0 {
		W = bi
		goto N
	}
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6064, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6244, 4))) = 1
	bj = *I(p.Add(a, v(u(l1))+4))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 252, 4)))
	cS = m.T0[cR].(func(*base.Module, i, i) i)(m, bj, 16)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto b
	}
	av = *I(p.Add(a, v(u(l2))+4))
	cU = *I(p.Add(a, v(u(l1))+4))
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(cU)), 96, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 24, 8))) = cd
	cV = *I(p.Add(a, u(av)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 524, 4)))
	m.T0[cW].(func(*base.Module, i, j))(m, av, cd)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto b
	}
	fz = *J(p.Add(a, v(u(l0))+1432))
	aw = 0
	ax = q + 4
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	if bl == aw {
		bq = S
		br = aw
		bs = ax
		goto O
	}
	ay = bk + 4
	y = bl
	E = S
	bm = l3
	X = 0
	F = ax
P:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 132, 4)))
	if cY != 0 {
		goto g
	}
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 4, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 72, 4)))
	if az == 0 {
		goto Q
	}
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 168, 4)))
	if y != c0 {
		aA = X
		goto h
	}
	bo = 1
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 4)))
	if az != c1 {
		aA = bo
		goto h
	}
	fA = *J(p.Add(a, v(u(l0))+1432))
	*J(p.Add(a, v(u(l0))+1432)) = fA | 524288
	aA = bo
h:
	Fn13800(m, F, y, az)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto b
	}
	Y = E
	Z = aA
	aa = F + 36
i:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	if bp != 0 {
		ay = ay + 4
		y = bp
		E = Y
		bm = bn
		X = Z
		F = aa
		goto P
	}
	bq = Y
	br = Z
	bs = aa
O:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 144, 4)))
	ab = 0
	bt = Fn25284(m, l0, l1, ab, ab, ab, ab)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		d = 0
		c = aw
		goto a
	}
	if aB == 0 {
		goto R
	}
	c5 = *I(p.Add(a, u(l2)))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 444, 4)))
	if c6 == 64 {
		z = aB
		goto j
	}
	ac = 0
	bu = *I(p.Add(a, v(u(l2))+4))
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u(c7)), 380, 4)))
	c9 = m.T0[c8].(func(*base.Module, i) i)(m, bu)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		d = ac
		c = ac
		goto a
	}
	if c9 == 0 {
		z = aB
		goto j
	}
	db = *I(p.Add(a, u(l1)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 204, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = dc
	dd = Fn9423(m, e+96, 512, 1483063, e+16)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		d = ac
		c = ac
		goto a
	}
	ad = 0
	df = Fn24115(m, l0, 1105, ad, 1, e+96, ad)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		d = ad
		c = ad
		goto a
	}
R:
	z = 0
j:
	dh = *I(p.Add(a, u(l2)))
	bv = dh + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 344, 4))) = bv
	*I(p.Add(a, v(u(l2))+340)) = bv
	aC = *I(p.Add(a, v(u(l2))+4))
	if aC == 0 {
		goto k
	}
	di = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1706, 1))))
	if di&1 == 0 {
		goto k
	}
	bw = 0
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(dj)), 152, 4)))
	m.T0[dk].(func(*base.Module, i))(m, aC)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		d = bw
		c = bw
		goto a
	}
k:
	G = 0
	if z == G {
		bB = bt
		f = G
		goto S
	}
	K = Fn12388(m, e+96)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 100, 4))) = l1
	bx = *I(p.Add(a, u(l1)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 204, 4)))
	*I(p.Add(a, v(u(K))+20)) = by
	*I(p.Add(a, v(u(K))+16)) = by
	dm = *I(p.Add(a, v(u(bx))+196))
	*I(p.Add(a, v(u(K))+12)) = dm
	dn = i(*B(p.Add(a, v(u(C))+24)))
	if dn != 0 {
		goto T
	}
	aD = *I(p.Add(a, v(u(l0))+1016))
	*I(p.Add(a, v(u(l0))+1016)) = 1
	do = Fn25504(m, aq, l0)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto l
	}
	if do != 0 {
		goto m
	}
	a0 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8))) = a0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 8))) = a0
	dq = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 2))) = h(dq)
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8))) = a0
	dr = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 4))) = dr
	fB = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 364, 8)))
	*J(p.Add(a, v(u(e))+56)) = fB
	fC = *J(p.Add(a, v(u(e))+56))
	*J(p.Add(a, v(u(e))+8)) = fC
	ds = Fn26511(m, l0, e+8, K, e+64, z)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto l
	}
	if ds != 0 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+1016)) = aD
T:
	L = *I(p.Add(a, v(u(l0))+12))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aE = *I(p.Add(a, v(u(L))+4))
	if u(dv-aE) < 232 {
		goto U
	}
	*I(p.Add(a, v(u(L))+4)) = aE + 232
	A = aE
V:
	if A == 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4))) = l1
	*I(p.Add(a, v(u(e))+32)) = e + 64
	fE = *J(p.Add(a, v(u(e))+32))
	*J(p.Add(a, u(e))) = fE
	N = Fn25129(m, e+40, e)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		d = 0
		c = G
		goto a
	}
	aF = 0
	dA = Fn14583(m, A, l0, N, aF, z, -1, aF, 1, aF)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto W
	}
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	if dE == 0 {
		goto n
	}
	*I(p.Add(a, v(u(N))+8)) = 0
n:
	bA = 0
	dF = Fn13911(m, l0, bt, A, z, bA)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		d = bA
		c = A
		goto a
	}
	bB = dF
	f = A
S:
	dH = i(*B(p.Add(a, v(u(C))+24)))
	if dH != 0 {
		goto X
	}
	dI = 1
	*B(p.Add(a, v(u(C))+24)) = b(dI)
X:
	bC = 0
	aH = 1
	dJ = *I(p.Add(a, v(u(l0))+12))
	g = Fn13925(m, l0, dJ, bB, bC, aH)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		d = bC
		c = f
		goto a
	}
	ae = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1768, 4))) = ae
	if g == ae {
		aV = aH
		aW = ae
		goto e
	}
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(dL)), 8, 4)))
	dN = m.T0[dM].(func(*base.Module, i) i)(m, g)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		d = g
		c = f
		goto a
	}
	if dN == 0 {
		goto Y
	}
	aX = aH
	aY = ae
	o = g
	l = f
o:
	e7 = *I(p.Add(a, u(l2)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(e7)), 364, 4)))
	if b2 == 0 {
		goto Z
	}
	x = q + 20
	b3 = b2
aa:
	e8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if e8 != 1 {
		goto ab
	}
	an = 0
	*B(p.Add(a, u(x))) = b(an)
	*I(p.Add(a, base.MemoryEA(m, v(u(x+-4)), 0, 4))) = an
	b4 = x + -16
	e9 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 4)))
	Fn9058(m, e9)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(x+-12)), 0, 4))) = an
	*I(p.Add(a, u(b4))) = an
ab:
	b5 = b3 + -1
	if b5 != 0 {
		x = x + 36
		b3 = b5
		goto aa
	}
Z:
	*J(p.Add(a, v(u(l0))+1432)) = fz
	Fn23914(m, l1)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		d = o
		c = l
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.I64_extend_i32_u(aY)
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = 0
	fb = *I(p.Add(a, v(u(l2))+4))
	Fn14731(m, fb)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		d = o
		c = l
		goto a
	}
	fd = *I(p.Add(a, v(u(l2))+4))
	fe = Fn14789(m, fd, l0, 2)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		d = o
		c = l
		goto a
	}
	if fe != 0 {
		goto ac
	}
	ao = aX
ad:
	if -1 < ao {
		b9 = ao
		goto ae
	}
	b6 = *I(p.Add(a, v(u(l2))+4))
	fg = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
	fh = *I(p.Add(a, base.MemoryEA(m, v(u(fg)), 260, 4)))
	fi = m.T0[fh].(func(*base.Module, i, i) i)(m, b6, 41)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		d = o
		c = l
		goto a
	}
	if fi != 0 {
		goto af
	}
	b8 = ao
ag:
	b9 = b8
ae:
	aZ = 0
	*I(p.Add(a, v(u(l0))+v(k[11]))) = aZ
	if o == aZ {
		goto ah
	}
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(fs)), 0, 4)))
	fu = m.T0[ft].(func(*base.Module, i) i)(m, o)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto b
	}
ah:
	if aZ < b9 {
		goto ai
	}
	ap = 0
aj:
	if l == 0 {
		s = ap
		goto d
	}
	fw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 1))))
	if fw != 1 {
		goto ak
	}
	ca = 0
	*I(p.Add(a, v(u(l))+108)) = ca
	*B(p.Add(a, v(u(l))+112)) = b(ca)
	fx = *I(p.Add(a, v(u(l))+96))
	Fn9058(m, fx)
	a = m.M
	*J(p.Add(a, v(u(l))+96)) = 0
ak:
	fy = *I(p.Add(a, v(u(l))+12))
	if fy == 0 {
		s = ap
		goto d
	}
	*I(p.Add(a, v(u(l))+12)) = 0
	s = ap
	goto d
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = y
	Y = E + 4
	Z = X
	aa = F
	goto i
Q:
	c3 = i(*B(p.Add(a, v(u(y))+107)))
	if c3&8 == 0 {
		Y = E
		Z = X
		aa = F
		goto i
	}
	goto g
a:
	fk = i(m.ExcTag)
	fG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	if d == 0 {
		goto al
	}
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(fl)), 0, 4)))
	fn = m.T0[fm].(func(*base.Module, i) i)(m, d)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto b
	}
al:
	if c == 0 {
		goto p
	}
	fp = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 1))))
	if fp != 1 {
		goto am
	}
	b7 = 0
	*I(p.Add(a, v(u(c))+108)) = b7
	*B(p.Add(a, v(u(c))+112)) = b(b7)
	fq = *I(p.Add(a, v(u(c))+96))
	Fn9058(m, fq)
	a = m.M
	*J(p.Add(a, v(u(c))+96)) = 0
am:
	fr = *I(p.Add(a, v(u(c))+12))
	if fr == 0 {
		goto p
	}
	*I(p.Add(a, v(u(c))+12)) = 0
p:
	{
		m.ExcTag = u(fk)
		m.ExcVals[0] = v(fG)
		m.ExcPending = 1
	}
	goto b
m:
	*I(p.Add(a, v(u(l0))+1016)) = aD
	aG = 0
	aX = 1
	aY = aG
	o = aG
	l = aG
	goto o
l:
	du = i(m.ExcTag)
	fD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1016, 4))) = aD
	{
		m.ExcTag = u(du)
		m.ExcVals[0] = v(fD)
		m.ExcPending = 1
	}
	d = 0
	c = G
	goto a
U:
	dw = Fn52150(m, L, 232)
	a = m.M
	dx = m.ExcPending
	if dx == 0 {
		A = dw
		goto V
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		d = L
		c = G
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	dC = i(m.ExcTag)
	fF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	if dD == 0 {
		goto an
	}
	*I(p.Add(a, v(u(N))+8)) = 0
an:
	bz = 0
	{
		m.ExcTag = u(dC)
		m.ExcVals[0] = v(fF)
		m.ExcPending = 1
	}
	d = bz
	c = bz
	goto a
e:
	aX = aV
	aY = aW
	o = 0
	l = f
	goto o
Y:
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(dP)), 644, 4))) = 1
	Fn27139(m, l2, l3)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		d = g
		c = f
		goto a
	}
	bD = *I(p.Add(a, v(u(l2))+4))
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 4)))
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(dR)), 260, 4)))
	dT = m.T0[dS].(func(*base.Module, i, i) i)(m, bD, 49)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		d = g
		c = f
		goto a
	}
	af = 0
ao:
	dV = *I(p.Add(a, u(g)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(dV)), 12, 4)))
	bE = m.T0[dW].(func(*base.Module, i) i)(m, g)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		d = g
		c = f
		goto a
	}
	if bE != 0 {
		n = bE
		goto c
	}
	dY = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4)))))
	if dY == 0 {
		goto ap
	}
	Fn24151(m, l0)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		d = g
		c = f
		goto a
	}
	n = 1
c:
	eI = *I(p.Add(a, u(g)))
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(eI)), 0, 4)))
	eK = m.T0[eJ].(func(*base.Module, i) i)(m, g)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto b
	}
	bX = 0
	Fn23914(m, l1)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		d = bX
		c = f
		goto a
	}
	aU = *I(p.Add(a, v(u(l2))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(aU)), 24, 8))) = 0
	eN = *I(p.Add(a, u(aU)))
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(eN)), 528, 4)))
	eP = m.T0[eO].(func(*base.Module, i) i)(m, aU)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		d = bX
		c = f
		goto a
	}
	if 0 < n {
		am = n
		goto q
	}
	if eP == 0 {
		am = n
		goto q
	}
	eR = m.G1
	bY = 0
	bZ = *I(p.Add(a, v(u(l2))+4))
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(eR+496)), 0, 4)))
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 4)))
	eU = *I(p.Add(a, base.MemoryEA(m, v(u(eT)), 48, 4)))
	m.T0[eU].(func(*base.Module, i, i, i))(m, bZ, eS, bY)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		d = bY
		c = f
		goto a
	}
	am = 1
q:
	b0 = *I(p.Add(a, v(u(l2))+4))
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 4)))
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(eW)), 260, 4)))
	eY = m.T0[eX].(func(*base.Module, i, i) i)(m, b0, 50)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		d = 0
		c = f
		goto a
	}
	e0 = *I(p.Add(a, v(u(l2))+4))
	e1 = *I(p.Add(a, base.MemoryEA(m, v(u(e0)), 32, 4)))
	e2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e1)), 193, 1))))
	if e2&16 == 0 {
		goto aq
	}
	e3 = *I(p.Add(a, u(l1)))
	e4 = *I(p.Add(a, base.MemoryEA(m, v(u(e3)), 332, 4)))
	if e4 == 0 {
		aV = am
		aW = af
		goto e
	}
aq:
	e5 = Fn27161(m, l0)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		d = 0
		c = f
		goto a
	}
	if e5 != 0 {
		goto ar
	}
	b1 = am
as:
	aV = b1
	aW = af
	goto e
at:
	bW = *I(p.Add(a, v(u(l2))+4))
	eF = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 4)))
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(eF)), 48, 4)))
	m.T0[eG].(func(*base.Module, i, i, i))(m, bW, r, 0)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		d = g
		c = f
		goto a
	}
	n = r
	goto c
ap:
	O = 1
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 4, 4)))
	if bF&2 != 0 {
		n = O
		goto c
	}
	if bF&1 == 0 {
		goto r
	}
	ce = *J(p.Add(a, v(u(l0))+1432))
	if ce&16777216 == 0 {
		goto r
	}
	if ce&6291456 != 0 {
		n = O
		goto c
	}
r:
	aI = *I(p.Add(a, v(u(l2))+168))
	if aI == 0 {
		goto s
	}
	if br&1 == 0 {
		goto au
	}
	d0 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1701, 1))) = b(d0)
s:
	ag = ax
av:
	if ag == bs {
		goto aw
	}
	Fn13799(m, ag, 0)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		d = g
		c = f
		goto a
	}
	ag = ag + 36
	goto av
au:
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(d1)), 136, 4)))
	d3 = m.T0[d2].(func(*base.Module, i) i)(m, aI)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		d = g
		c = f
		goto a
	}
	goto s
aw:
	d6 = *I(p.Add(a, v(u(l0))+v(k[12])))
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(d6)), 72, 4)))
	if d7 == 3 {
		n = O
		goto c
	}
	ah = S
ax:
	if ah == bq {
		goto ay
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 132, 4)))
	if d8 != 0 {
		goto az
	}
	bG = 140
aA:
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+bG)), 0, 4)))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(d9)), 0, 4)))
	eb = Fn13080(m, ea, aJ, 0)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		d = g
		c = f
		goto a
	}
	ed = *I(p.Add(a, v(u(l0))+v(k[12])))
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(ed)), 72, 4)))
	if ee != 3 {
		ah = ah + 4
		goto ax
	}
	n = O
	goto c
ay:
	ef = Fn23998(m, l0, l2)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		d = g
		c = f
		goto a
	}
	if ef != 0 {
		n = O
		goto c
	}
	eh = *I(p.Add(a, v(u(l2))+4))
	ei = *I(p.Add(a, v(u(l2))+56))
	r = Fn14820(m, eh, ei)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		d = g
		c = f
		goto a
	}
	bH = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1701, 1))) = b(bH)
	if r == bH {
		goto aB
	}
	bI = *I(p.Add(a, v(u(l2))+4))
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(ek)), 116, 4)))
	em = m.T0[el].(func(*base.Module, i, i) i)(m, bI, r)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		d = g
		c = f
		goto a
	}
	aK = *I(p.Add(a, v(u(l2))+4))
	if em != 0 {
		goto aC
	}
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(eo)), 48, 4)))
	m.T0[ep].(func(*base.Module, i, i, i))(m, aK, r, 0)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		d = g
		c = f
		goto a
	}
	n = r
	goto c
az:
	bG = 132
	goto aA
aB:
	bU = *I(p.Add(a, v(u(l0))+v(k[12])))
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 644, 4)))
	bV = 1
	*I(p.Add(a, v(u(bU))+644)) = eE + bV
	af = af + bV
	goto ao
aC:
	ai = Fn14738(m, aK, r)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		d = g
		c = f
		goto a
	}
	bJ = 0
	if ai < bJ {
		goto at
	}
	es = *I(p.Add(a, v(u(l0))+1756))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(es)), 52, 4)))
	aL = 1586
	aM = 0
	aj = -40
aD:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(aj+i(k[13]))), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aj+i(k[14]))), 0, 4)))
	if aL < aN {
		goto t
	}
	if bL+aN <= aL {
		goto t
	}
	et = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 4, 4)))
	bM = 2
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(et+(aL-aN)<<(uint(bM)%32)+aM<<(uint(bM)%32))), 0, 4)))
	ak = eu
aE:
	if ai == 0 {
		goto aF
	}
	if ai == 64 {
		bS = ak
		bT = bJ
		goto aG
	}
	ev = *I(p.Add(a, v(u(l2))+160))
	aS = ak
	aT = ev
u:
	bS = aS
	bT = aT + ai*112
aG:
	eB = *I(p.Add(a, u(l1)))
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(eB)), 204, 4)))
	Fn14732(m, l2, bT, bS, 0, eC)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		d = g
		c = f
		goto a
	}
	n = r
	goto c
aH:
	ak = 433701
	goto aE
t:
	bN = aj + 4
	if bN != 0 {
		aM = bL + aM
		aj = bN
		goto aD
	}
	goto aH
aF:
	aO = *I(p.Add(a, v(u(l2))+160))
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 52, 4)))
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(ew)), 0, 4)))
	ey = i(*B(p.Add(a, base.MemoryEA(m, v(u(ex)), 101, 1))))
	if ey&2 == 0 {
		aS = ak
		aT = aO
		goto u
	}
	aP = 1569
	aQ = 0
	al = -40
aI:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(al+i(k[13]))), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(al+i(k[14]))), 0, 4)))
	if aP < aR {
		goto v
	}
	if bO+aR <= aP {
		goto v
	}
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 4, 4)))
	bP = 2
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(ez+(aP-aR)<<(uint(bP)%32)+aQ<<(uint(bP)%32))), 0, 4)))
	bR = eA
aJ:
	aS = bR
	aT = aO
	goto u
aK:
	bR = 433701
	goto aJ
v:
	bQ = al + 4
	if bQ != 0 {
		aQ = bO + aQ
		al = bQ
		goto aI
	}
	goto aK
ar:
	b1 = 1
	goto as
ac:
	ao = 1
	goto ad
af:
	b8 = 1
	goto ag
ai:
	ap = -1
	goto aj
}
func Fn29019(m *base.Module, l0 int32) int32 {
	a := m.M
	var b7, c, az, z, b8, aA, aB, b9, ca, cb, G, cc, cd, ce, cf, cg i
	var ch, ci, cj, d, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv i
	var cw, cx, cy, cz, aC, cA, n, aD, aE, aF, aG, aH, H, cB, aI, aJ i
	var aK, aL, f, cC, cD, cE, cF, cG, cH, cI, cJ, x, aM, cK, cL, aN i
	var K, cM, aO, aP, L, cN, cO, aQ, N, aR, aS, cP, O, cQ, aT, cR i
	var cS, cT, cU, cV, cW, cX, aU, P, e, cY, cZ, c0, c1, c2, Q, c3 i
	var c4, c5, c6, c7, c8, c9, da, l, db, dc, dd, de, df, dg, dh, di i
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, o i
	var aV, aW, aX, R, dy, aY, aZ, a0, a1, q, dz, dA, dB, dC, dD, dE i
	var dF, dG, y, a2, dH, dI, a3, T, dJ, a4, a5, U, dK, dL, a6, V i
	var a7, a8, dM, W, dN, a9, dO, dP, dQ, dR, dS, dT, ba, A, dU, bb i
	var bc, dV, dW, dX, dY, dZ, bd, r, be, bf, bg, bh, X, d0, bi, bj i
	var bk, bl, g, d1, d2, d3, d4, d5, C, bm, d6, d7, bn, Y, d8, bo i
	var bp, Z, d9, ea, bq, aa, br, bs, eb, ab, ec, bt, ed, ee, ef, eg i
	var ac, eh, ei, s, ej, bu, ek, h, el, em, en, bv, ad, bw, ae, eo i
	var bx, af, ag, ep, ah, eq, by, er, k, es, et, eu, bz, ai, bA, aj i
	var ev, bB, ak, al, ew, bC, bD, bE, am, D, bF, bG, bH, an, bI, bJ i
	var bK, bL, t, ex, bM, ey, ez, bN, ao, bO, bP, ap, eA, eB, bQ, aq i
	var ar, eC, bR, E, bS, bT, bU, as, bV, bW, bX, bY, w, eD, bZ, eE i
	var eF, b0, at, b1, b2, au, eG, eH, b3, av, aw, eI, b4, b5, eJ, eK i
	var ax i
	var eL, eM, eN, eO, ay, eP, eQ, eR, eS, eT, eU, eV, eW, eX, b6, eY j
	var eZ, e0, F j
	_, _ = b8, dU
	b7 = m.G0
	c = b7 - 128
	m.G0 = c
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	b8 = base.B2i32(z < 0)
	if z < 0 {
		goto r
	}
	aA = z
s:
	if aA == 0 {
		goto t
	}
	aB = l0 + 12
	if z < 0 {
		goto u
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = b9
	eL = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = eL
v:
	G = l0 + 24
	cc = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 35, 1))))
	if cc < 0 {
		goto w
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = cd
	eM = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = eM
x:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	d = Fn29020(m, c+68, c+56, c+40, ch, ci, cj)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto y
	}
	ct = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if -1 < ct {
		goto z
	}
	cu = *I(p.Add(a, v(u(c))+40))
	cv = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, cu, cv&2147483647)
	a = m.M
z:
	cw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 67, 1))))
	if -1 < cw {
		goto A
	}
	cx = *I(p.Add(a, v(u(c))+56))
	cy = *I(p.Add(a, v(u(c))+64))
	Fn9018(m, cx, cy&2147483647)
	a = m.M
A:
	Fn29021(m, c+32, d)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto b
	}
	aC = *I(p.Add(a, v(u(c))+32))
	if aC == -1 {
		goto g
	}
	ay = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 8))) = ay
	cA = i(*B(p.Add(a, v(u(l0))+44)))
	if cA != 0 {
		goto g
	}
	n = *I(p.Add(a, v(u(l0))+76))
	aD = *I(p.Add(a, v(u(l0))+80))
	if u(aD) <= u(n) {
		goto B
	}
	aE = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = aE
	*I(p.Add(a, v(u(n))+12)) = G
	*I(p.Add(a, v(u(n))+8)) = aE
	*J(p.Add(a, u(n))) = ay
	aT = n + 20
C:
	*I(p.Add(a, v(u(l0))+76)) = aT
g:
	cR = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
	if -1 < cR {
		goto D
	}
	cS = *I(p.Add(a, v(u(d))+12))
	cT = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, cS, cT&2147483647)
	a = m.M
D:
	cU = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < cU {
		goto E
	}
	cV = *I(p.Add(a, u(d)))
	cW = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, cV, cW&2147483647)
	a = m.M
E:
	if aC == -1 {
		goto c
	}
t:
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if cX == 0 {
		goto h
	}
	aU = l0 + 72
	P = l0
i:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if e == l0 {
		goto h
	}
	cY = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 19, 1))))
	if cY < 0 {
		goto F
	}
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = cZ
	eQ = *J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = eQ
G:
	Q = e + 20
	c3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 31, 1))))
	if c3 < 0 {
		goto H
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(e+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = c4
	eR = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = eR
I:
	c8 = *I(p.Add(a, v(u(l0))+36))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	l = Fn29020(m, c+68, c+16, c, c8, c9, da)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto J
	}
	dk = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < dk {
		goto K
	}
	dl = *I(p.Add(a, u(c)))
	dm = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, dl, dm&2147483647)
	a = m.M
K:
	dn = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < dn {
		goto L
	}
	do = *I(p.Add(a, v(u(c))+16))
	dp = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, do, dp&2147483647)
	a = m.M
L:
	Fn29021(m, c+32, l)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto d
	}
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if dr != -1 {
		goto M
	}
	ds = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 91, 1))))
	if -1 < ds {
		goto N
	}
	dt = *I(p.Add(a, v(u(c))+80))
	du = *I(p.Add(a, v(u(c))+88))
	Fn9018(m, dt, du&2147483647)
	a = m.M
N:
	dv = i(*S(p.Add(a, v(u(c))+79)))
	if -1 < dv {
		goto c
	}
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	dx = *I(p.Add(a, v(u(c))+76))
	Fn9018(m, dw, dx&2147483647)
	a = m.M
c:
	ax = 1
j:
	m.G0 = c + 128
	return ax
e:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aA = az
	goto s
u:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	Fn7948(m, c+56, ca, az)
	a = m.M
	cb = m.ExcPending
	if cb == 0 {
		goto v
	}
a:
	return 0
k:
	cp = i(m.ExcTag)
	eO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cq = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 67, 1))))
	if -1 < cq {
		goto O
	}
	cr = *I(p.Add(a, v(u(c))+56))
	cs = *I(p.Add(a, v(u(c))+64))
	Fn9018(m, cr, cs&2147483647)
	a = m.M
O:
	{
		m.ExcTag = u(cp)
		m.ExcVals[0] = v(eO)
		m.ExcPending = 1
	}
	goto a
w:
	ce = *I(p.Add(a, v(u(l0))+24))
	cf = *I(p.Add(a, v(u(l0))+28))
	Fn7948(m, c+40, ce, cf)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto k
	}
	goto x
y:
	cl = i(m.ExcTag)
	eN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cm = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if -1 < cm {
		goto P
	}
	cn = *I(p.Add(a, v(u(c))+40))
	co = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, cn, co&2147483647)
	a = m.M
P:
	{
		m.ExcTag = u(cl)
		m.ExcVals[0] = v(eN)
		m.ExcPending = 1
	}
	goto k
Q:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = ay
	aM = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4))) = aM
	*I(p.Add(a, v(u(x))+12)) = G
	*I(p.Add(a, v(u(x))+8)) = aM
	cK = *I(p.Add(a, v(u(f))+4))
	cL = *I(p.Add(a, v(u(l0))+76))
	aN = *I(p.Add(a, v(u(l0))+72))
	K = cL - aN
	cM = base.I32_div_s(K, i(-20))
	aO = cK + cM*20
	if K == 0 {
		goto R
	}
	base.MemoryCopy(m, aO, aN, K)
R:
	aP = x + 20
	*I(p.Add(a, v(u(l0))+76)) = aP
	L = *I(p.Add(a, v(u(l0))+72))
	*I(p.Add(a, v(u(f))+4)) = L
	*I(p.Add(a, v(u(l0))+72)) = aO
	*I(p.Add(a, v(u(f))+8)) = L
	cN = *I(p.Add(a, v(u(l0))+80))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	*I(p.Add(a, v(u(l0))+80)) = cO
	*I(p.Add(a, v(u(f))+12)) = cN
	*I(p.Add(a, u(f))) = L
	aQ = *I(p.Add(a, v(u(f))+4))
	N = *I(p.Add(a, v(u(f))+8))
	if aQ == N {
		goto S
	}
	aR = -20
	aS = N - aQ + aR
	cP = base.I32_rem_u_s(aS, i(20))
	*I(p.Add(a, v(u(f))+8)) = N + (cP - aS) + aR
S:
	O = *I(p.Add(a, u(f)))
	if O == 0 {
		goto T
	}
	cQ = *I(p.Add(a, v(u(f))+12))
	Fn9018(m, O, cQ-O)
	a = m.M
T:
	aT = aP
	goto C
b:
	cD = i(m.ExcTag)
	eP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cE = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
	if -1 < cE {
		goto U
	}
	cF = *I(p.Add(a, v(u(d))+12))
	cG = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, cF, cG&2147483647)
	a = m.M
U:
	cH = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < cH {
		goto V
	}
	cI = *I(p.Add(a, u(d)))
	cJ = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, cI, cJ&2147483647)
	a = m.M
V:
	{
		m.ExcTag = u(cD)
		m.ExcVals[0] = v(eP)
		m.ExcPending = 1
	}
	goto a
B:
	aF = l0 + 72
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	aH = base.I32_div_s(n-aG, i(20))
	H = aH + 1
	if u(H) < 214748365 {
		goto W
	}
	Fn29022(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	goto e
W:
	aI = base.I32_div_s(aD-aG, i(20))
	aJ = aI << 1
	if u(H) < u(aJ) {
		goto X
	}
	aK = H
Y:
	if u(aI) < 107374182 {
		goto Z
	}
	aL = 214748364
aa:
	f = Fn29023(m, c+104, aL, aH, aF)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	goto Q
X:
	aK = aJ
	goto Y
Z:
	aL = aK
	goto aa
h:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 67, 1))))
	dU = base.B2i32(A < 0)
	if A < 0 {
		goto ab
	}
	bb = A
ac:
	if bb == 0 {
		goto ad
	}
	bc = l0 + 56
	dV = *I(p.Add(a, v(u(l0))+48))
	if A < 0 {
		goto ae
	}
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 4))) = dW
	eX = *J(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = eX
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = dV
	Fn29026(m, c+32, c+104)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto f
	}
	bd = *I(p.Add(a, v(u(c))+32))
	if bd == -1 {
		goto ag
	}
	b6 = *J(p.Add(a, v(u(c))+32))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if u(be) <= u(r) {
		goto ah
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4))) = 0
	*J(p.Add(a, v(u(r))+8)) = 0
	*J(p.Add(a, u(r))) = b6
	bt = r + 20
ai:
	ed = 1
	*B(p.Add(a, v(u(l0))+68)) = b(ed)
	*I(p.Add(a, v(u(l0))+76)) = bt
ag:
	ee = i(*S(p.Add(a, v(u(c))+115)))
	if -1 < ee {
		goto aj
	}
	ef = *I(p.Add(a, v(u(c))+104))
	eg = *I(p.Add(a, v(u(c))+112))
	Fn9018(m, ef, eg&2147483647)
	a = m.M
aj:
	if bd == -1 {
		goto c
	}
ad:
	ac = l0 + 92
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	ei = *I(p.Add(a, v(u(l0))+72))
	s = base.I32_div_s(eh-ei, i(20))
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	bu = *I(p.Add(a, v(u(l0))+92))
	if u(s) <= u((ej-bu)>>3) {
		goto l
	}
	if 536870912 <= u(s) {
		goto m
	}
	ek = *I(p.Add(a, v(u(l0))+96))
	h = Fn29027(m, c+68, s, (ek-bu)>>3, ac)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	en = *I(p.Add(a, v(u(l0))+96))
	bv = *I(p.Add(a, v(u(l0))+92))
	ad = en - bv
	bw = em - ad
	if ad == 0 {
		goto ak
	}
	base.MemoryCopy(m, bw, bv, ad)
ak:
	ae = *I(p.Add(a, v(u(l0))+92))
	*I(p.Add(a, v(u(h))+4)) = ae
	*I(p.Add(a, v(u(l0))+92)) = bw
	eZ = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*I(p.Add(a, v(u(h))+8)) = ae
	eo = *I(p.Add(a, v(u(l0))+100))
	*J(p.Add(a, v(u(l0))+96)) = eZ
	*I(p.Add(a, v(u(h))+12)) = eo
	*I(p.Add(a, u(h))) = ae
	bx = *I(p.Add(a, v(u(h))+4))
	af = *I(p.Add(a, v(u(h))+8))
	if bx == af {
		goto al
	}
	*I(p.Add(a, v(u(h))+8)) = af + (bx-af+7)&-8
al:
	ag = *I(p.Add(a, u(h)))
	if ag == 0 {
		goto l
	}
	ep = *I(p.Add(a, v(u(h))+12))
	Fn9018(m, ag, ep-ag)
	a = m.M
l:
	ah = l0 + 104
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	by = *I(p.Add(a, v(u(l0))+104))
	if u(s) <= u((eq-by)>>3) {
		goto n
	}
	if 536870912 <= u(s) {
		goto o
	}
	er = *I(p.Add(a, v(u(l0))+108))
	k = Fn29029(m, c+68, s, (er-by)>>3, ah)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	eu = *I(p.Add(a, v(u(l0))+108))
	bz = *I(p.Add(a, v(u(l0))+104))
	ai = eu - bz
	bA = et - ai
	if ai == 0 {
		goto am
	}
	base.MemoryCopy(m, bA, bz, ai)
am:
	aj = *I(p.Add(a, v(u(l0))+104))
	*I(p.Add(a, v(u(k))+4)) = aj
	*I(p.Add(a, v(u(l0))+104)) = bA
	e0 = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*I(p.Add(a, v(u(k))+8)) = aj
	ev = *I(p.Add(a, v(u(l0))+112))
	*J(p.Add(a, v(u(l0))+108)) = e0
	*I(p.Add(a, v(u(k))+12)) = ev
	*I(p.Add(a, u(k))) = aj
	bB = *I(p.Add(a, v(u(k))+4))
	ak = *I(p.Add(a, v(u(k))+8))
	if bB == ak {
		goto an
	}
	*I(p.Add(a, v(u(k))+8)) = ak + (bB-ak+7)&-8
an:
	al = *I(p.Add(a, u(k)))
	if al == 0 {
		goto n
	}
	ew = *I(p.Add(a, v(u(k))+12))
	Fn9018(m, al, ew-al)
	a = m.M
n:
	bC = 0
	bD = *I(p.Add(a, v(u(l0))+72))
	bE = *I(p.Add(a, v(u(l0))+76))
	if bD == bE {
		ax = bC
		goto j
	}
	am = bD
ao:
	F = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	D = *I(p.Add(a, v(u(l0))+96))
	bF = *I(p.Add(a, v(u(l0))+100))
	if u(bF) <= u(D) {
		goto ap
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = F&4294967295 | 4294967296
	bR = D + 8
aq:
	*I(p.Add(a, v(u(l0))+96)) = bR
	E = *I(p.Add(a, v(u(l0))+108))
	bS = *I(p.Add(a, v(u(l0))+112))
	if u(bS) <= u(E) {
		goto ar
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = F
	b4 = E + 8
as:
	*I(p.Add(a, v(u(l0))+108)) = b4
	b5 = am + 20
	if b5 != bE {
		am = b5
		goto ao
	}
	ax = bC
	goto j
F:
	c0 = *I(p.Add(a, v(u(e))+8))
	c1 = *I(p.Add(a, v(u(e))+12))
	Fn7948(m, c+16, c0, c1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto G
p:
	dg = i(m.ExcTag)
	eT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dh = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < dh {
		goto at
	}
	di = *I(p.Add(a, v(u(c))+16))
	dj = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, di, dj&2147483647)
	a = m.M
at:
	{
		m.ExcTag = u(dg)
		m.ExcVals[0] = v(eT)
		m.ExcPending = 1
	}
	goto a
H:
	c5 = *I(p.Add(a, v(u(e))+20))
	c6 = *I(p.Add(a, v(u(e))+24))
	Fn7948(m, c, c5, c6)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto p
	}
	goto I
J:
	dc = i(m.ExcTag)
	eS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dd = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < dd {
		goto au
	}
	de = *I(p.Add(a, u(c)))
	df = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, de, df&2147483647)
	a = m.M
au:
	{
		m.ExcTag = u(dc)
		m.ExcVals[0] = v(eS)
		m.ExcPending = 1
	}
	goto p
q:
	*I(p.Add(a, v(u(l0))+76)) = a9
	dO = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 91, 1))))
	if -1 < dO {
		goto av
	}
	dP = *I(p.Add(a, v(u(c))+80))
	dQ = *I(p.Add(a, v(u(c))+88))
	Fn9018(m, dP, dQ&2147483647)
	a = m.M
av:
	dR = i(*S(p.Add(a, v(u(c))+79)))
	if -1 < dR {
		P = e
		goto i
	}
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	dT = *I(p.Add(a, v(u(c))+76))
	Fn9018(m, dS, dT&2147483647)
	a = m.M
	P = e
	goto i
aw:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	eW = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = eW
	a2 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4))) = a2
	*I(p.Add(a, v(u(y))+12)) = Q
	*I(p.Add(a, v(u(y))+8)) = 1
	dH = *I(p.Add(a, v(u(c))+108))
	dI = *I(p.Add(a, v(u(l0))+76))
	a3 = *I(p.Add(a, v(u(l0))+72))
	T = dI - a3
	dJ = base.I32_div_s(T, i(-20))
	a4 = dH + dJ*20
	if T == a2 {
		goto ax
	}
	base.MemoryCopy(m, a4, a3, T)
ax:
	a5 = y + 20
	*I(p.Add(a, v(u(l0))+76)) = a5
	U = *I(p.Add(a, v(u(l0))+72))
	*I(p.Add(a, v(u(l0))+72)) = a4
	dK = *I(p.Add(a, v(u(l0))+80))
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	*I(p.Add(a, v(u(l0))+80)) = dL
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = U
	*I(p.Add(a, v(u(c))+108)) = U
	*I(p.Add(a, v(u(c))+112)) = U
	*I(p.Add(a, v(u(c))+116)) = dK
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if a6 == V {
		goto ay
	}
	a7 = -20
	a8 = V - a6 + a7
	dM = base.I32_rem_u_s(a8, i(20))
	*I(p.Add(a, v(u(q))+8)) = V + (dM - a8) + a7
ay:
	W = *I(p.Add(a, u(q)))
	if W == 0 {
		goto az
	}
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	Fn9018(m, W, dN-W)
	a = m.M
az:
	a9 = a5
	goto q
d:
	dA = i(m.ExcTag)
	eV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dB = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 23, 1))))
	if -1 < dB {
		goto aA
	}
	dC = *I(p.Add(a, v(u(l))+12))
	dD = *I(p.Add(a, v(u(l))+20))
	Fn9018(m, dC, dD&2147483647)
	a = m.M
aA:
	dE = i(*S(p.Add(a, v(u(l))+11)))
	if -1 < dE {
		goto aB
	}
	dF = *I(p.Add(a, u(l)))
	dG = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, dF, dG&2147483647)
	a = m.M
aB:
	{
		m.ExcTag = u(dA)
		m.ExcVals[0] = v(eV)
		m.ExcPending = 1
	}
	goto a
M:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if !(u(aV) <= u(o)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4))) = 0
		*I(p.Add(a, v(u(o))+12)) = Q
		*I(p.Add(a, v(u(o))+8)) = 1
		eU = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
		*J(p.Add(a, u(o))) = eU
		a9 = o + 20
		goto q
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	aX = base.I32_div_s(o-aW, i(20))
	R = aX + 1
	if u(R) < 214748365 {
		goto aC
	}
	Fn29022(m)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto d
	}
	goto e
aC:
	aY = base.I32_div_s(aV-aW, i(20))
	aZ = aY << 1
	if u(R) < u(aZ) {
		goto aD
	}
	a0 = R
aE:
	if u(aY) < 107374182 {
		goto aF
	}
	a1 = 214748364
aG:
	q = Fn29023(m, c+104, a1, aX, aU)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto d
	}
	goto aw
aD:
	a0 = aZ
	goto aE
aF:
	a1 = a0
	goto aG
ab:
	bb = ba
	goto ac
ae:
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	Fn7948(m, c+104, dX, ba)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto af
aH:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = b6
	bm = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4))) = bm
	*J(p.Add(a, v(u(C))+8)) = 0
	d6 = *I(p.Add(a, v(u(g))+4))
	d7 = *I(p.Add(a, v(u(l0))+76))
	bn = *I(p.Add(a, v(u(l0))+72))
	Y = d7 - bn
	d8 = base.I32_div_s(Y, i(-20))
	bo = d6 + d8*20
	if Y == bm {
		goto aI
	}
	base.MemoryCopy(m, bo, bn, Y)
aI:
	bp = C + 20
	*I(p.Add(a, v(u(l0))+76)) = bp
	Z = *I(p.Add(a, v(u(l0))+72))
	*I(p.Add(a, v(u(g))+4)) = Z
	*I(p.Add(a, v(u(l0))+72)) = bo
	*I(p.Add(a, v(u(g))+8)) = Z
	d9 = *I(p.Add(a, v(u(l0))+80))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	*I(p.Add(a, v(u(l0))+80)) = ea
	*I(p.Add(a, v(u(g))+12)) = d9
	*I(p.Add(a, u(g))) = Z
	bq = *I(p.Add(a, v(u(g))+4))
	aa = *I(p.Add(a, v(u(g))+8))
	if bq == aa {
		goto aJ
	}
	br = -20
	bs = aa - bq + br
	eb = base.I32_rem_u_s(bs, i(20))
	*I(p.Add(a, v(u(g))+8)) = aa + (eb - bs) + br
aJ:
	ab = *I(p.Add(a, u(g)))
	if ab == 0 {
		goto aK
	}
	ec = *I(p.Add(a, v(u(g))+12))
	Fn9018(m, ab, ec-ab)
	a = m.M
aK:
	bt = bp
	goto ai
f:
	d2 = i(m.ExcTag)
	eY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 115, 1))))
	if -1 < d3 {
		goto aL
	}
	d4 = *I(p.Add(a, v(u(c))+104))
	d5 = *I(p.Add(a, v(u(c))+112))
	Fn9018(m, d4, d5&2147483647)
	a = m.M
aL:
	{
		m.ExcTag = u(d2)
		m.ExcVals[0] = v(eY)
		m.ExcPending = 1
	}
	goto a
ah:
	bf = l0 + 72
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	bh = base.I32_div_s(r-bg, i(20))
	X = bh + 1
	if u(X) < 214748365 {
		goto aM
	}
	Fn29022(m)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto f
	}
	goto e
aM:
	bi = base.I32_div_s(be-bg, i(20))
	bj = bi << 1
	if u(X) < u(bj) {
		goto aN
	}
	bk = X
aO:
	if u(bi) < 107374182 {
		goto aP
	}
	bl = 214748364
aQ:
	g = Fn29023(m, c+68, bl, bh, bf)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto f
	}
	goto aH
aN:
	bk = bj
	goto aO
aP:
	bl = bk
	goto aQ
m:
	Fn29032(m)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn29031(m)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bH = (D - bG) >> 3
	an = bH + 1
	if 536870912 <= u(an) {
		goto m
	}
	bI = bF - bG
	bJ = bI >> 2
	if u(an) < u(bJ) {
		goto aR
	}
	bK = an
aS:
	if u(bI) < 2147483640 {
		goto aT
	}
	bL = 536870911
aU:
	t = Fn29027(m, c+68, bL, bH, ac)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 8))) = F&4294967295 | 4294967296
	ey = *I(p.Add(a, v(u(c))+72))
	ez = *I(p.Add(a, v(u(l0))+96))
	bN = *I(p.Add(a, v(u(l0))+92))
	ao = ez - bN
	bO = ey - ao
	if ao == 0 {
		goto aV
	}
	base.MemoryCopy(m, bO, bN, ao)
aV:
	bP = bM + 8
	*I(p.Add(a, v(u(l0))+96)) = bP
	ap = *I(p.Add(a, v(u(l0))+92))
	*I(p.Add(a, v(u(l0))+92)) = bO
	eA = *I(p.Add(a, v(u(l0))+100))
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	*I(p.Add(a, v(u(l0))+100)) = eB
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = ap
	*I(p.Add(a, v(u(c))+72)) = ap
	*I(p.Add(a, v(u(c))+76)) = ap
	*I(p.Add(a, v(u(c))+80)) = eA
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	if bQ == aq {
		goto aW
	}
	*I(p.Add(a, v(u(t))+8)) = aq + (bQ-aq+7)&-8
aW:
	ar = *I(p.Add(a, u(t)))
	if ar == 0 {
		goto aX
	}
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	Fn9018(m, ar, eC-ar)
	a = m.M
aX:
	bR = bP
	goto aq
aR:
	bK = bJ
	goto aS
aT:
	bL = bK
	goto aU
ar:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bU = (E - bT) >> 3
	as = bU + 1
	if 536870912 <= u(as) {
		goto o
	}
	bV = bS - bT
	bW = bV >> 2
	if u(as) < u(bW) {
		goto aY
	}
	bX = as
aZ:
	if u(bV) < 2147483640 {
		goto a0
	}
	bY = 536870911
a1:
	w = Fn29029(m, c+68, bY, bU, ah)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 8))) = F
	eE = *I(p.Add(a, v(u(c))+72))
	eF = *I(p.Add(a, v(u(l0))+108))
	b0 = *I(p.Add(a, v(u(l0))+104))
	at = eF - b0
	b1 = eE - at
	if at == 0 {
		goto a2
	}
	base.MemoryCopy(m, b1, b0, at)
a2:
	b2 = bZ + 8
	*I(p.Add(a, v(u(l0))+108)) = b2
	au = *I(p.Add(a, v(u(l0))+104))
	*I(p.Add(a, v(u(l0))+104)) = b1
	eG = *I(p.Add(a, v(u(l0))+112))
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	*I(p.Add(a, v(u(l0))+112)) = eH
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = au
	*I(p.Add(a, v(u(c))+72)) = au
	*I(p.Add(a, v(u(c))+76)) = au
	*I(p.Add(a, v(u(c))+80)) = eG
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if b3 == av {
		goto a3
	}
	*I(p.Add(a, v(u(w))+8)) = av + (b3-av+7)&-8
a3:
	aw = *I(p.Add(a, u(w)))
	if aw == 0 {
		goto a4
	}
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	Fn9018(m, aw, eI-aw)
	a = m.M
a4:
	b4 = b2
	goto as
aY:
	bX = bW
	goto aZ
a0:
	bY = bX
	goto a1
}
func Fn30654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aF, b, aG, aH, aI, aJ, c, aK, aL, aM, aN, aO, aP, aQ, C, aR i
	var aS, aa, aT, aU, aV, aW, aX, aY, aZ, f, a0, ab, a1, a2, a3, a4 i
	var ac, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, x, E i
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, F, bv, bw i
	var bx, by, bz, e, bA, bB, bC, bD, bE, bF, bG, G, bH, bI, ad, bJ i
	var bK, bL, bM, bN, bO, bP, g, bQ, ae, bR, bS, bT, bU, af, bV, bW i
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, y, H, b8, b9, ca i
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, ag, co, cp i
	var cq, cr, cs, ct, cu, h, cv, ah, cw, cx, cy, cz, ai, cA, cB, cC i
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, z, K, cN, cO, cP, cQ i
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, aj, c3, c4, c5 i
	var c6, c7, c8, c9, k, da, ak, db, dc, dd, de, al, df, dg, dh, di i
	var dj, dk, dl, dm, dn, do, dp, dq, dr, o, ds, dt, du, dv, dw, dx i
	var dy, dz, dA, dB, dC, dD, dE, L, am, dF, dG, dH, N, an, dI, dJ i
	var dK, O, ao, dL, dM, dN, dO, dP, dQ, dR, q, P, ap, dS, dT, dU i
	var Q, aq, dV, dW, dX, R, ar, dY, dZ, d0, d1, d2, d3, as, d4, d5 i
	var d6, d7, d8, d9, ea, l, eb, at, ec, ed, ee, ef, au, eg, eh, ei i
	var ej, ek, el, em, en, eo, ep, eq, er, es, A, S, et, eu, ev, ew i
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, av, eJ, eK, eL i
	var eM, eN, eO, eP, n, eQ, aw, eR, eS, eT, eU, ax, eV, eW, eX, eY i
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, r, e8, e9, fa, fb, fc, fd i
	var fe, ff, fg, fh, fi, fj, fk, T, ay, fl, fm, fn, U, az, fo, fp i
	var fq, V, aA, fr, fs, ft, fu, fv, fw, fx, s, W, aB, fy, fz, fA i
	var X, aC, fB, fC, fD, Y, aD, fE, fF, fG, t, w, B, Z, fH, fI i
	var fJ, aE i
	var fK, fL, fM, fN d
	var fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3 j
	var f4, f5, f6 j
	_, _, _, _, _, _, _, _ = bn, bp, cd, cf, cS, cU, ey, eA
	aF = m.G0
	b = aF - 64
	m.G0 = b
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 16, 4)))
	aI = m.T0[aH].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	switch aI {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	F = Fn9036(m, 20)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn30681(m, F, l1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto u
	}
	Fn9040(m, F, 10755152, 16196)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = b + 64
	return aE
m:
	fH = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	fI = *I(p.Add(a, base.MemoryEA(m, v(u(fH)), 4, 4)))
	m.T0[fI].(func(*base.Module, i))(m, B)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	aE = Z
	goto p
j:
	if t == 0 {
		aE = w
		goto p
	}
	B = t
	Z = w
	goto m
k:
	W = *I(p.Add(a, v(u(b))+52))
	aB = 0
	*I(p.Add(a, v(u(b))+52)) = aB
	if W == aB {
		goto v
	}
	fy = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(fy)), 4, 4)))
	m.T0[fz].(func(*base.Module, i))(m, W)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
v:
	X = *I(p.Add(a, v(u(b))+56))
	aC = 0
	*I(p.Add(a, v(u(b))+56)) = aC
	if X == aC {
		goto w
	}
	fB = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	fC = *I(p.Add(a, base.MemoryEA(m, v(u(fB)), 4, 4)))
	m.T0[fC].(func(*base.Module, i))(m, X)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
w:
	Y = *I(p.Add(a, v(u(b))+60))
	aD = 0
	*I(p.Add(a, v(u(b))+60)) = aD
	if Y == aD {
		t = c
		w = s
		goto j
	}
	fE = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	fF = *I(p.Add(a, base.MemoryEA(m, v(u(fE)), 4, 4)))
	m.T0[fF].(func(*base.Module, i))(m, Y)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	t = c
	w = s
	goto j
n:
	fu = i(m.ExcTag)
	f6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if c == 0 {
		goto x
	}
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(fv)), 4, 4)))
	m.T0[fw].(func(*base.Module, i))(m, c)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
x:
	{
		m.ExcTag = u(fu)
		m.ExcVals[0] = v(f6)
		m.ExcPending = 1
	}
a:
	return 0
y:
	s = fi
	goto k
b:
	fk = i(m.ExcTag)
	f5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	ay = 0
	*I(p.Add(a, v(u(b))+52)) = ay
	if T == ay {
		goto z
	}
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(fl)), 4, 4)))
	m.T0[fm].(func(*base.Module, i))(m, T)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
z:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	az = 0
	*I(p.Add(a, v(u(b))+56)) = az
	if U == az {
		goto A
	}
	fo = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	fp = *I(p.Add(a, base.MemoryEA(m, v(u(fo)), 4, 4)))
	m.T0[fp].(func(*base.Module, i))(m, U)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
A:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	aA = 0
	*I(p.Add(a, v(u(b))+60)) = aA
	if V == aA {
		goto B
	}
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(fr)), 4, 4)))
	m.T0[fs].(func(*base.Module, i))(m, V)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
B:
	{
		m.ExcTag = u(fk)
		m.ExcVals[0] = v(f5)
		m.ExcPending = 1
	}
	goto n
q:
	as = *I(p.Add(a, v(u(b))+56))
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(d4)), 24, 4)))
	d6 = m.T0[d5].(func(*base.Module, i) i)(m, as)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto b
	}
	if d6 != 0 {
		goto C
	}
	d8 = *I(p.Add(a, v(u(b))+56))
	d9 = *I(p.Add(a, u(l0)))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(d9)), 0, 4)))
	l = m.T0[ea].(func(*base.Module, i, i, i) i)(m, l0, d8, l2)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto b
	}
	at = *I(p.Add(a, v(u(b))+52))
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(ec)), 24, 4)))
	ee = m.T0[ed].(func(*base.Module, i) i)(m, at)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto d
	}
	if ee == 0 {
		goto D
	}
	au = *I(p.Add(a, v(u(b))+60))
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(eg)), 24, 4)))
	ei = m.T0[eh].(func(*base.Module, i) i)(m, au)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto d
	}
	if ei != 0 {
		s = l
		goto k
	}
D:
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(ek)), 12, 4)))
	em = m.T0[el].(func(*base.Module, i) i)(m, l)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto d
	}
	if em != 2 {
		goto E
	}
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(eo)), 28, 4)))
	m.T0[ep].(func(*base.Module, i, i))(m, c, l)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto d
	}
F:
	eG = *I(p.Add(a, u(l)))
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(eG)), 4, 4)))
	m.T0[eH].(func(*base.Module, i))(m, l)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
C:
	av = *I(p.Add(a, v(u(b))+60))
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(eJ)), 24, 4)))
	eL = m.T0[eK].(func(*base.Module, i) i)(m, av)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto b
	}
	if eL != 0 {
		goto G
	}
	eN = *I(p.Add(a, v(u(b))+60))
	eO = *I(p.Add(a, u(l0)))
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(eO)), 0, 4)))
	n = m.T0[eP].(func(*base.Module, i, i, i) i)(m, l0, eN, l2)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto b
	}
	aw = *I(p.Add(a, v(u(b))+52))
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(eR)), 24, 4)))
	eT = m.T0[eS].(func(*base.Module, i) i)(m, aw)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto h
	}
	if eT == 0 {
		goto H
	}
	ax = *I(p.Add(a, v(u(b))+56))
	eV = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(eV)), 24, 4)))
	eX = m.T0[eW].(func(*base.Module, i) i)(m, ax)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto h
	}
	if eX != 0 {
		s = n
		goto k
	}
H:
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(eZ)), 12, 4)))
	e1 = m.T0[e0].(func(*base.Module, i) i)(m, n)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto h
	}
	if e1 != 1 {
		goto I
	}
	e3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e4 = *I(p.Add(a, base.MemoryEA(m, v(u(e3)), 28, 4)))
	m.T0[e4].(func(*base.Module, i, i))(m, c, n)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto h
	}
J:
	ff = *I(p.Add(a, u(n)))
	fg = *I(p.Add(a, base.MemoryEA(m, v(u(ff)), 4, 4)))
	m.T0[fg].(func(*base.Module, i))(m, n)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
G:
	fi = Fn30679(m, c)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto b
	}
	goto y
r:
	d1 = *I(p.Add(a, u(f)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(d1)), 4, 4)))
	m.T0[d2].(func(*base.Module, i))(m, f)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto q
t:
	e = Fn30682(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *I(p.Add(a, u(l1)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 24, 4)))
	bD = m.T0[bC].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto o
	}
	if bD == 0 {
		goto K
	}
	bF = Fn30683(m, e)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto o
	}
	B = e
	Z = bF
	goto m
s:
	c = Fn30678(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, u(l1)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 24, 4)))
	aN = m.T0[aM].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto n
	}
	if aN == 0 {
		goto L
	}
	aP = Fn30679(m, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto n
	}
	B = c
	Z = aP
	goto m
L:
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = C
	*I(p.Add(a, v(u(b))+56)) = C
	*I(p.Add(a, v(u(b))+52)) = C
	Fn30428(m, l1, b+60, b+56, b+52)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	fK = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	fL = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	Fn30431(m, fK, fL, b+60, b+56, b+52)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	aa = *I(p.Add(a, v(u(b))+52))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 24, 4)))
	aV = m.T0[aU].(func(*base.Module, i) i)(m, aa)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if aV != 0 {
		goto q
	}
	aX = *I(p.Add(a, v(u(b))+52))
	aY = *I(p.Add(a, u(l0)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	f = m.T0[aZ].(func(*base.Module, i, i, i) i)(m, l0, aX, l2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	ab = *I(p.Add(a, v(u(b))+60))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 24, 4)))
	a3 = m.T0[a2].(func(*base.Module, i) i)(m, ab)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto g
	}
	if a3 == 0 {
		goto M
	}
	ac = *I(p.Add(a, v(u(b))+56))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 24, 4)))
	a7 = m.T0[a6].(func(*base.Module, i) i)(m, ac)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto g
	}
	if a7 != 0 {
		s = f
		goto k
	}
M:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 12, 4)))
	bb = m.T0[ba].(func(*base.Module, i) i)(m, f)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto g
	}
	if bb != 3 {
		goto N
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 28, 4)))
	m.T0[be].(func(*base.Module, i, i))(m, c, f)
	a = m.M
	bf = m.ExcPending
	if bf == 0 {
		goto r
	}
g:
	br = i(m.ExcTag)
	fP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if f == 0 {
		goto O
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 4, 4)))
	m.T0[bt].(func(*base.Module, i))(m, f)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
O:
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(fP)
		m.ExcPending = 1
	}
	goto b
N:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	bh = *I(p.Add(a, v(u(f))+4))
	x = bh
P:
	if x == bg {
		goto r
	}
	E = Fn30455(m, b+8, x)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto g
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 28, 4)))
	m.T0[bk].(func(*base.Module, i, i))(m, c, E)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto Q
	}
	bp = Fn30680(m, E)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto g
	}
	x = x + 44
	goto P
Q:
	bm = i(m.ExcTag)
	fO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bn = Fn30680(m, E)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto g
	}
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(fO)
		m.ExcPending = 1
	}
	goto g
u:
	bx = i(m.ExcTag)
	fQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, F)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto R
	}
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(fQ)
		m.ExcPending = 1
	}
R:
	goto a
l:
	P = *I(p.Add(a, v(u(b))+52))
	ap = 0
	*I(p.Add(a, v(u(b))+52)) = ap
	if P == ap {
		goto S
	}
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(dS)), 4, 4)))
	m.T0[dT].(func(*base.Module, i))(m, P)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
S:
	Q = *I(p.Add(a, v(u(b))+56))
	aq = 0
	*I(p.Add(a, v(u(b))+56)) = aq
	if Q == aq {
		goto T
	}
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(dV)), 4, 4)))
	m.T0[dW].(func(*base.Module, i))(m, Q)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
T:
	R = *I(p.Add(a, v(u(b))+60))
	ar = 0
	*I(p.Add(a, v(u(b))+60)) = ar
	if R == ar {
		t = e
		w = q
		goto j
	}
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(dY)), 4, 4)))
	m.T0[dZ].(func(*base.Module, i))(m, R)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	t = e
	w = q
	goto j
o:
	dO = i(m.ExcTag)
	fZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if e == 0 {
		goto U
	}
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(dP)), 4, 4)))
	m.T0[dQ].(func(*base.Module, i))(m, e)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
U:
	{
		m.ExcTag = u(dO)
		m.ExcVals[0] = v(fZ)
		m.ExcPending = 1
	}
	goto a
K:
	G = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = G
	*I(p.Add(a, v(u(b))+56)) = G
	*I(p.Add(a, v(u(b))+52)) = G
	Fn30428(m, l1, b+60, b+56, b+52)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	fM = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	fN = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	Fn30431(m, fM, fN, b+60, b+56, b+52)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto c
	}
	ad = *I(p.Add(a, v(u(b))+52))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 24, 4)))
	bL = m.T0[bK].(func(*base.Module, i) i)(m, ad)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto c
	}
	if bL != 0 {
		goto V
	}
	bN = *I(p.Add(a, v(u(b))+52))
	bO = *I(p.Add(a, u(l0)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 4)))
	g = m.T0[bP].(func(*base.Module, i, i, i) i)(m, l0, bN, l2)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto c
	}
	ae = *I(p.Add(a, v(u(b))+60))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 24, 4)))
	bT = m.T0[bS].(func(*base.Module, i) i)(m, ae)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto e
	}
	if bT == 0 {
		goto W
	}
	af = *I(p.Add(a, v(u(b))+56))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 24, 4)))
	bX = m.T0[bW].(func(*base.Module, i) i)(m, af)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto e
	}
	if bX != 0 {
		q = g
		goto l
	}
W:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 12, 4)))
	b1 = m.T0[b0].(func(*base.Module, i) i)(m, g)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto e
	}
	if b1 != 3 {
		goto X
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 28, 4)))
	m.T0[b4].(func(*base.Module, i, i))(m, e, g)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto e
	}
Y:
	cl = *I(p.Add(a, u(g)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 4, 4)))
	m.T0[cm].(func(*base.Module, i))(m, g)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
V:
	ag = *I(p.Add(a, v(u(b))+56))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 24, 4)))
	cq = m.T0[cp].(func(*base.Module, i) i)(m, ag)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto c
	}
	if cq != 0 {
		goto Z
	}
	cs = *I(p.Add(a, v(u(b))+56))
	ct = *I(p.Add(a, u(l0)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 0, 4)))
	h = m.T0[cu].(func(*base.Module, i, i, i) i)(m, l0, cs, l2)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto c
	}
	ah = *I(p.Add(a, v(u(b))+52))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 24, 4)))
	cy = m.T0[cx].(func(*base.Module, i) i)(m, ah)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto f
	}
	if cy == 0 {
		goto aa
	}
	ai = *I(p.Add(a, v(u(b))+60))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 24, 4)))
	cC = m.T0[cB].(func(*base.Module, i) i)(m, ai)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto f
	}
	if cC != 0 {
		q = h
		goto l
	}
aa:
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 12, 4)))
	cG = m.T0[cF].(func(*base.Module, i) i)(m, h)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto f
	}
	if cG != 2 {
		goto ab
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 28, 4)))
	m.T0[cJ].(func(*base.Module, i, i))(m, e, h)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto f
	}
ac:
	c0 = *I(p.Add(a, u(h)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 4, 4)))
	m.T0[c1].(func(*base.Module, i))(m, h)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
Z:
	aj = *I(p.Add(a, v(u(b))+60))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(c3)), 24, 4)))
	c5 = m.T0[c4].(func(*base.Module, i) i)(m, aj)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto c
	}
	if c5 != 0 {
		goto ad
	}
	c7 = *I(p.Add(a, v(u(b))+60))
	c8 = *I(p.Add(a, u(l0)))
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 0, 4)))
	k = m.T0[c9].(func(*base.Module, i, i, i) i)(m, l0, c7, l2)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto c
	}
	ak = *I(p.Add(a, v(u(b))+52))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 24, 4)))
	dd = m.T0[dc].(func(*base.Module, i) i)(m, ak)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto i
	}
	if dd == 0 {
		goto ae
	}
	al = *I(p.Add(a, v(u(b))+56))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(df)), 24, 4)))
	dh = m.T0[dg].(func(*base.Module, i) i)(m, al)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto i
	}
	if dh != 0 {
		q = k
		goto l
	}
ae:
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(dj)), 12, 4)))
	dl = m.T0[dk].(func(*base.Module, i) i)(m, k)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto i
	}
	if dl != 1 {
		goto af
	}
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 28, 4)))
	m.T0[do].(func(*base.Module, i, i))(m, e, k)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto i
	}
ag:
	dz = *I(p.Add(a, u(k)))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(dz)), 4, 4)))
	m.T0[dA].(func(*base.Module, i))(m, k)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
ad:
	dC = Fn30683(m, e)
	a = m.M
	dD = m.ExcPending
	if dD == 0 {
		q = dC
		goto l
	}
c:
	dE = i(m.ExcTag)
	fY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	am = 0
	*I(p.Add(a, v(u(b))+52)) = am
	if L == am {
		goto ah
	}
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(dF)), 4, 4)))
	m.T0[dG].(func(*base.Module, i))(m, L)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
ah:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	an = 0
	*I(p.Add(a, v(u(b))+56)) = an
	if N == an {
		goto ai
	}
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(dI)), 4, 4)))
	m.T0[dJ].(func(*base.Module, i))(m, N)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
ai:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	ao = 0
	*I(p.Add(a, v(u(b))+60)) = ao
	if O == ao {
		goto aj
	}
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(dL)), 4, 4)))
	m.T0[dM].(func(*base.Module, i))(m, O)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
aj:
	{
		m.ExcTag = u(dE)
		m.ExcVals[0] = v(fY)
		m.ExcPending = 1
	}
	goto o
e:
	ch = i(m.ExcTag)
	fS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if g == 0 {
		goto ak
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 4, 4)))
	m.T0[cj].(func(*base.Module, i))(m, g)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
ak:
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(fS)
		m.ExcPending = 1
	}
	goto c
X:
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	b7 = *I(p.Add(a, v(u(g))+4))
	y = b7
al:
	if y == b6 {
		goto Y
	}
	H = Fn30508(m, b+8, y)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto e
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 28, 4)))
	m.T0[ca].(func(*base.Module, i, i))(m, e, H)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto am
	}
	cf = Fn30684(m, H)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto e
	}
	y = y + 44
	goto al
am:
	cc = i(m.ExcTag)
	fR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cd = Fn30684(m, H)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto e
	}
	{
		m.ExcTag = u(cc)
		m.ExcVals[0] = v(fR)
		m.ExcPending = 1
	}
	goto e
f:
	cW = i(m.ExcTag)
	fU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if h == 0 {
		goto an
	}
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 4, 4)))
	m.T0[cY].(func(*base.Module, i))(m, h)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
an:
	{
		m.ExcTag = u(cW)
		m.ExcVals[0] = v(fU)
		m.ExcPending = 1
	}
	goto c
ab:
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	cM = *I(p.Add(a, v(u(h))+4))
	z = cM
ao:
	if z == cL {
		goto ac
	}
	K = Fn30512(m, b+8, z)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto f
	}
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 28, 4)))
	m.T0[cP].(func(*base.Module, i, i))(m, e, K)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto ap
	}
	cU = Fn30511(m, K)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto f
	}
	z = z + 20
	goto ao
ap:
	cR = i(m.ExcTag)
	fT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cS = Fn30511(m, K)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto f
	}
	{
		m.ExcTag = u(cR)
		m.ExcVals[0] = v(fT)
		m.ExcPending = 1
	}
	goto f
i:
	dv = i(m.ExcTag)
	fX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if k == 0 {
		goto aq
	}
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(dw)), 4, 4)))
	m.T0[dx].(func(*base.Module, i))(m, k)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
aq:
	{
		m.ExcTag = u(dv)
		m.ExcVals[0] = v(fX)
		m.ExcPending = 1
	}
	goto c
af:
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	dr = *I(p.Add(a, v(u(k))+4))
	o = dr
ar:
	if o == dq {
		goto ag
	}
	fV = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = fV
	fW = *J(p.Add(a, base.MemoryEA(m, v(u(o+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = fW
	*I(p.Add(a, v(u(b))+8)) = 10841392
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(ds)), 28, 4)))
	m.T0[dt].(func(*base.Module, i, i))(m, e, b+8)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto i
	}
	o = o + 24
	goto ar
d:
	eC = i(m.ExcTag)
	f1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l == 0 {
		goto as
	}
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(eD)), 4, 4)))
	m.T0[eE].(func(*base.Module, i))(m, l)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
as:
	{
		m.ExcTag = u(eC)
		m.ExcVals[0] = v(f1)
		m.ExcPending = 1
	}
	goto b
E:
	er = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	es = *I(p.Add(a, v(u(l))+4))
	A = es
at:
	if A == er {
		goto F
	}
	S = Fn30459(m, b+8, A)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto d
	}
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(eu)), 28, 4)))
	m.T0[ev].(func(*base.Module, i, i))(m, c, S)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto au
	}
	eA = Fn30458(m, S)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto d
	}
	A = A + 20
	goto at
au:
	ex = i(m.ExcTag)
	f0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ey = Fn30458(m, S)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto d
	}
	{
		m.ExcTag = u(ex)
		m.ExcVals[0] = v(f0)
		m.ExcPending = 1
	}
	goto d
h:
	fb = i(m.ExcTag)
	f4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if n == 0 {
		goto av
	}
	fc = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(fc)), 4, 4)))
	m.T0[fd].(func(*base.Module, i))(m, n)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
av:
	{
		m.ExcTag = u(fb)
		m.ExcVals[0] = v(f4)
		m.ExcPending = 1
	}
	goto b
I:
	e6 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	e7 = *I(p.Add(a, v(u(n))+4))
	r = e7
aw:
	if r == e6 {
		goto J
	}
	f2 = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = f2
	f3 = *J(p.Add(a, base.MemoryEA(m, v(u(r+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = f3
	*I(p.Add(a, v(u(b))+8)) = 10841320
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e9 = *I(p.Add(a, base.MemoryEA(m, v(u(e8)), 28, 4)))
	m.T0[e9].(func(*base.Module, i, i))(m, c, b+8)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto h
	}
	r = r + 24
	goto aw
	goto a
}
func Fn40875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var as, c, at, n, au, d, av, P, o, q, aw, f, r, ax, s, Q i
	var ay, R, e, az, S, t, w, aA, g, x, aB, y, T, aC, V, W i
	var X, h, Y, aD, Z, z, aE, k, A, aF, C, aa, aG, ab, aH, ac i
	var D, E, aI, l, F, aJ, G, ad, aK, ae, af, H, aL, aM, aN, aO i
	var aP, aQ, aR, aS, K, ag, aT, ah, ai, aj, ak, L, al, aU, aV, N i
	var am, aW, an, ao, O, ap, aX, aq i
	var aY, aZ, ar, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc j
	_, _, _, _ = ax, aB, aF, aJ
	as = m.G0
	c = as - 80
	m.G0 = c
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if 1 < u(at) {
		goto e
	}
	n = Fn40796(m, l7)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = l7
	*I(p.Add(a, v(u(c))+72)) = n
	d = Fn40782(m, n)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	P = c + 8
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = o + 16
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	f = *I(p.Add(a, u(q)))
	r = *I(p.Add(a, v(u(q))+8))
	ax = base.B2i32(f == r)
	if f == r {
		goto f
	}
	s = f
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = s
	if f == r {
		goto h
	}
	Q = o + 20
i:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if ay&1 != 0 {
		goto j
	}
	R = 24
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = s + R
	e = Fn40797(m, c+16, c+8, l6)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	S = c + 8
	t = *I(p.Add(a, u(l1)))
	w = t + 16
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	g = *I(p.Add(a, u(w)))
	x = *I(p.Add(a, v(u(w))+8))
	aB = base.B2i32(g == x)
	if g == x {
		goto l
	}
	y = g
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = y
	if g == x {
		goto n
	}
	T = t + 20
o:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if aC&1 != 0 {
		goto p
	}
	V = 24
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4))) = y + V
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, u(d))) = W + 1
	X = d + 4
	aY = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(X+W<<3)), 0, 8))) = aY
r:
	h = *I(p.Add(a, u(l1)))
	Y = h + 64
	*I(p.Add(a, u(l1))) = Y
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if Y == aD {
		goto s
	}
	Z = c + 8
	z = h + 80
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 4)))
	k = *I(p.Add(a, u(z)))
	A = *I(p.Add(a, v(u(z))+8))
	aF = base.B2i32(k == A)
	if k == A {
		goto t
	}
	C = k
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = C
	if k == A {
		goto v
	}
	aa = h + 84
w:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if aG&1 != 0 {
		goto x
	}
	ab = 24
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = C + ab
	Fn40789(m, e, c+8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	ac = c + 8
	D = *I(p.Add(a, u(l1)))
	E = D + 16
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 4)))
	l = *I(p.Add(a, u(E)))
	F = *I(p.Add(a, v(u(E))+8))
	aJ = base.B2i32(l == F)
	if l == F {
		goto z
	}
	G = l
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = G
	if l == F {
		goto B
	}
	ad = D + 20
C:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if aK&1 != 0 {
		goto D
	}
	ae = 24
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = G + ae
	af = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = af + 1
	aZ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(X+af<<3)), 0, 8))) = aZ
	goto r
c:
	m.G0 = c + 80
	return
F:
	a9 = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = a9
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = H
	an = 8
	aq = 24
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(c+aq)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+an)), 0, 8))) = ba
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = bb
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+aq)), 0, 8))) = bc
	ao = 0
	*I(p.Add(a, v(u(c))+8)) = ao
	O = c + an
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if ap == ao {
		goto G
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	Fn40786(m, ap, aX)
	a = m.M
G:
	*I(p.Add(a, u(O))) = 0
	goto c
b:
	aV = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = c + 72
	am = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if am == 0 {
		goto H
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	Fn40786(m, am, aW)
	a = m.M
H:
	*I(p.Add(a, u(N))) = 0
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
a:
	return
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = n
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(l0))) = a4
	ah = 8
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(e+ah)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+ah)), 0, 8))) = a5
	ai = 16
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(e+ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+ai)), 0, 8))) = a6
	aj = 24
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(e+aj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+aj)), 0, 8))) = a7
	ak = 0
	*I(p.Add(a, v(u(c))+72)) = ak
	L = c + 72
	al = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if al == ak {
		goto I
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	Fn40786(m, al, aU)
	a = m.M
I:
	*I(p.Add(a, u(L))) = 0
	goto c
e:
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	a0 = j(v(ar) >> 35)
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = u(a0)
	*I(p.Add(a, v(u(c))+72)) = i(u(base.I32_wrap_i64(ar)) >> 3)
	H = Fn40798(m, l7)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = l7
	*I(p.Add(a, v(u(c))+8)) = H
	aM = Fn40778(m, H)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto d
	}
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = a1
	aO = 0
	*B(p.Add(a, v(u(c))+64)) = b(aO)
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, v(u(c))+48)) = a2
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = aP
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(c))) = aQ
	Fn40877(m, c+4, c, l3, l4, l5, c+72, aM, c+16, l6, l7)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto d
	}
	goto F
f:
	s = aw
	goto g
h:
	Q = o + 60
	goto i
j:
	R = 0
	goto k
l:
	y = aA
	goto m
n:
	T = t + 60
	goto o
p:
	V = 0
	goto q
t:
	C = aE
	goto u
v:
	aa = h + 124
	goto w
x:
	ab = 0
	goto y
z:
	G = aI
	goto A
B:
	ad = D + 60
	goto C
D:
	ae = 0
	goto E
d:
	aS = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	K = c + 8
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if ag == 0 {
		goto J
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	Fn40786(m, ag, aT)
	a = m.M
J:
	*I(p.Add(a, u(K))) = 0
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn40877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var dH, b, dI, dJ, dK, dL, bn, bo, dM, dN, aQ, bp, dO, aR, q, aS i
	var bq, br, bs, aT, aU, bt, bu, bv, L, g, ap, bw, h, s, e, aV i
	var aW, dP, aq, bx, by, bz, bA, dQ, dR, n, aX, T, aY, t, bB, bC i
	var bD, dS, ar, bE, bF, bG, bH, bI, bJ, dT, dU, bK, as, U, x, V i
	var dV, dW, dX, bL, dY, dZ, bM, d0, d1, at, au, y, aZ, d2, av, bN i
	var bO, bP, bQ, bR, bS, d3, d4, bT, a0, a1, aw, bU, r, d5, ax, bV i
	var bW, bX, bY, d6, d7, W, z, X, d8, d9, ea, eb, ec, ed, ee, bZ i
	var b0, a2, Y, N, b1, Z, ay, A, ef, az, b2, b3, b4, b5, eg, eh i
	var b6, a3, b7, b8, O, b9, aa, aA, P, ei, aB, ca, cb, cc, cd, ej i
	var ek, k, aC, B, el, aD, ce, cf, cg, ch, ci, cj, em, en, a4, ab i
	var ac, eo, ck, cl, cm, cn, f, C, c, a5, co, ep, aE, cp, cq, cr i
	var cs, eq, er, o, a6, aF, a7, w, ct, cu, cv, cw, es, aG, cx, cy i
	var cz, cA, cB, cC, et, eu, cD, aH, ad, E, ae, ev, ew, ex, cE, ey i
	var ez, cF, eA, eB, aI, aJ, F, a8, eC, aK, cG, cH, cI, cJ, cK, cL i
	var eD, eE, cM, a9, ba, bb, cN, af, cO, bc, Q, cP, ag, ah, R, eF i
	var aL, cQ, cR, cS, cT, eG, eH, cU, G, bd, eI, aM, cV, cW, cX, cY i
	var eJ, eK, ai, H, aj, eL, eM, eN, eO, eP, eQ, eR, l, K, aN, eS i
	var aO, cZ, c0, c1, c2, c3, c4, eT, eU, be, ak, al, eV, c5, c6, bf i
	var c7, c8, S, c9, am, an, ao, eW, aP, da, db, dc, dd, eX, eY, de i
	var eZ, e0, e1, e2, bg, df, e3, dg i
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj j
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, dh, di, fx j
	var fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN j
	var fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, dj, f1, f2 j
	var dk j
	var f3, dl, dm, f4, dn, do, f5, f6, f7, f8, dp, bh, f9, ga, gb, gc d
	var gd, bi, dq, ge, gf, gg, dr, bj, gh, gi, gj, gk, gl, ds, gm, gn d
	var dt, gp, gq, gr, gs, gt, gu, gv, gw, gx, du, dv, dw, dx, gy, gz d
	var gA, gB, dy, bk, gC, gD, gE, gF, gG, bl, dz, gH, dA, gI, gJ, gK d
	var gL, dB, bm, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, dC, gX d
	var gY, gZ, dD, dE, dF, dG d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dQ, dR, dT, dU, d3, d4, d6, d7, eg, eh, ej, ek, em, en, eo, eq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = er, et, eu, eD, eE, eG, eH, eJ, eK, eT, eU, eV, eX, eY
	dH = m.G0
	b = dH - 112
	m.G0 = b
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if u(dI) < u(l3) {
		goto A
	}
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = dJ
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(b))+48)) = dK
	Fn40875(m, b+56, b+52, b+48, l2, l3, l5, l8, l9)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+20)) = l9
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	bo = 40
	base.MemoryCopy(m, l6+bn*bo+8, b+56, bo)
	*I(p.Add(a, u(l6))) = bn + 1
	*I(p.Add(a, v(u(b))+16)) = 0
	Fn40803(m, l7, b+56)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto B
	}
	bg = b + 16
	df = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	if df == 0 {
		goto C
	}
	e3 = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 4, 4)))
	Fn40786(m, df, e3)
	a = m.M
C:
	*I(p.Add(a, u(bg))) = 0
D:
	m.G0 = b + 112
	return
A:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, u(l4)))
	aS = base.I32_div_u_s(l3, q)
	bq = l3 - aS*q
	if bq != 0 {
		goto E
	}
	L = i(u(aS)>>1) * q
h:
	g = aR + L<<6
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f3 = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	dl = *D(p.Add(a, u(l2)))
	dm = base.F64_sub(f3, dl)
	f4 = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	dn = *D(p.Add(a, v(u(l2))+8))
	do = base.F64_sub(f4, dn)
	if base.F64_lt(dm, do) != 0 {
		goto F
	}
	if g == ap {
		dv = dl
		dw = dm
		goto k
	}
	bw = aR
	h = ap
G:
	s = h + -64
	e = bw
H:
	if g == h {
		goto a
	}
	aV = (h - e) >> 6
	switch aV {
	case 0, 1:
		goto a
	case 2:
		goto I
	case 3:
		goto J
	default:
	}
	if 7 < aV {
		goto K
	}
	n = e
	aX = e + 64
L:
	if n == h+-64 {
		goto a
	}
	if n == h {
		goto i
	}
	T = aX
	aY = h
	t = n
M:
	if T == aY {
		goto N
	}
	f7 = *D(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	f8 = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	bB = base.F64_lt(f7, f8)
	if bB != 0 {
		goto O
	}
	bC = t
P:
	if bB != 0 {
		goto Q
	}
	bD = aY
R:
	T = T + 64
	aY = bD
	t = bC
	goto M
c:
	return
B:
	dN = i(m.ExcTag)
	e4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aQ = b + 16
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	if bp == 0 {
		goto S
	}
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	Fn40786(m, bp, dO)
	a = m.M
S:
	*I(p.Add(a, u(aQ))) = 0
	{
		m.ExcTag = u(dN)
		m.ExcVals[0] = v(e4)
		m.ExcPending = 1
	}
	goto c
E:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	if !(u(bq) < u(br)) {
		bs = 1
		L = i(u(aS+bs)>>(uint(bs)%32)) * q
		goto h
	}
	aT = l3 - br
	aU = base.I32_div_u_s(aT, q)
	bt = aT - aU*q
	if bt == 0 {
		bu = 1
		L = i(u(aU+bu)>>(uint(bu)%32)) * q
		goto h
	}
	if u(aT) < u(q) {
		bv = bt
		goto T
	}
	bv = i(u(aU+2)>>1) * q
T:
	L = bv
	goto h
l:
	*I(p.Add(a, v(u(b))+8)) = g
	eZ = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+12)) = eZ
	Fn40877(m, b+12, b+8, b+56, L, l4, l5, l6, l7, l8, l9)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+4)) = g
	e1 = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(b))) = e1
	Fn40877(m, b+4, b, b+16, l3-L, l4, l5, l6, l7, l8, l9)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto c
	}
	goto D
F:
	if g == ap {
		dE = dn
		dF = do
		goto m
	}
	cn = aR
	f = ap
U:
	C = f + -64
	c = cn
V:
	if g == f {
		goto b
	}
	a5 = (f - c) >> 6
	switch a5 {
	case 0, 1:
		goto b
	case 2:
		goto W
	case 3:
		goto X
	default:
	}
	if 7 < a5 {
		goto Y
	}
	o = c
	a6 = c + 72
Z:
	if o == f+-64 {
		goto b
	}
	if o == f {
		goto j
	}
	aF = a6
	a7 = f
	w = o
aa:
	ct = aF + -8
	if ct == a7 {
		goto ab
	}
	gA = *D(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8)))
	gB = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	cu = base.F64_lt(gA, gB)
	if cu != 0 {
		goto ac
	}
	cv = w
ad:
	if cu != 0 {
		goto ae
	}
	cw = a7
af:
	aF = aF + 64
	a7 = cw
	w = cv
	goto aa
k:
	cm = 24
	dh = *J(p.Add(a, base.MemoryEA(m, v(u(l2+cm)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = dh
	di = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = di
	*J(p.Add(a, base.MemoryEA(m, v(u(b+cm)), 0, 8))) = di
	fx = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = fx
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = dh
	dx = base.F64_add(dv, base.F64_mul(dw, d(0.5)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = dx
	fy = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = fy
	*D(p.Add(a, v(u(b))+16)) = dx
	goto l
ag:
	gx = *D(p.Add(a, v(u(l2))+16))
	du = *D(p.Add(a, u(l2)))
	dv = du
	dw = base.F64_sub(gx, du)
	goto k
a:
	goto ag
ah:
	if k == B {
		a4 = aC
		goto n
	}
	gr = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	gs = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	if base.F64_lt(gr, gs) == 0 {
		a4 = aC
		goto n
	}
	el = m.G0
	aD = el - 64
	m.G0 = aD
	ft = *J(p.Add(a, u(k)))
	fu = *J(p.Add(a, u(B)))
	*J(p.Add(a, u(k))) = fu
	ce = 8
	cf = k + ce
	fv = *J(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 8)))
	cg = B + ce
	fw = *J(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 8)))
	*J(p.Add(a, u(cf))) = fw
	*J(p.Add(a, u(B))) = ft
	*J(p.Add(a, u(cg))) = fv
	ch = k + 16
	base.MemoryCopy(m, aD+16, ch, i(48))
	ci = 16
	cj = B + ci
	em = Fn40750(m, ch, cj)
	a = m.M
	en = Fn40750(m, cj, aD+ci)
	a = m.M
	m.G0 = aD + 64
	a4 = aC + 1
n:
	if g == k {
		goto a
	}
	if a4 != 0 {
		goto o
	}
	if u(g) < u(k) {
		goto ai
	}
	ab = k + 64
aj:
	if ab == h {
		goto a
	}
	gt = *D(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	gu = *D(p.Add(a, base.MemoryEA(m, v(u(ab+-64)), 0, 8)))
	if base.F64_lt(gt, gu) == 0 {
		ab = ab + 64
		goto aj
	}
o:
	eo = base.B2i32(u(g) < u(k))
	if u(g) < u(k) {
		goto ak
	}
	ck = k + 64
al:
	if u(g) < u(k) {
		goto am
	}
	cl = h
an:
	bw = ck
	h = cl
	goto G
p:
	goto ah
q:
	if a3 == s {
		goto a
	}
	b7 = a3
	b8 = s
ao:
	dt = *D(p.Add(a, u(e)))
	O = b7
ap:
	gp = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	b9 = O + 64
	if base.F64_lt(dt, gp) == 0 {
		O = b9
		goto ap
	}
	aa = O + 0
	aA = b8
aq:
	P = aA + -64
	gq = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	if base.F64_lt(dt, gq) != 0 {
		aA = P
		goto aq
	}
	if u(P) <= u(aa) {
		goto ar
	}
	ei = m.G0
	aB = ei - 64
	m.G0 = aB
	fp = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	fq = *J(p.Add(a, u(P)))
	*J(p.Add(a, u(aa))) = fq
	ca = O + 8
	fr = *J(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 8)))
	cb = aA + -56
	fs = *J(p.Add(a, base.MemoryEA(m, v(u(cb)), 0, 8)))
	*J(p.Add(a, u(ca))) = fs
	*J(p.Add(a, u(P))) = fp
	*J(p.Add(a, u(cb))) = fr
	cc = O + 16
	base.MemoryCopy(m, aB+16, cc, i(48))
	cd = aA + -48
	ej = Fn40750(m, cc, cd)
	a = m.M
	ek = Fn40750(m, cd, aB+16)
	a = m.M
	m.G0 = aB + 64
	b7 = b9
	b8 = P
	goto ao
as:
	bZ = aw
	b0 = a0
	a2 = a1
	Y = as
at:
	ds = *D(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	N = bZ
au:
	gm = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	b1 = N + 64
	if base.F64_lt(gm, ds) != 0 {
		N = b1
		goto au
	}
	Z = N + 0
	ay = b0
av:
	A = ay + -64
	gn = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	if base.F64_lt(gn, ds) == 0 {
		ay = A
		goto av
	}
	if u(A) <= u(Z) {
		k = Z
		aC = a2
		B = Y
		goto p
	}
	ef = m.G0
	az = ef - 64
	m.G0 = az
	fl = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	fm = *J(p.Add(a, u(A)))
	*J(p.Add(a, u(Z))) = fm
	b2 = N + 8
	fn = *J(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 8)))
	b3 = ay + -56
	fo = *J(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 8)))
	*J(p.Add(a, u(b2))) = fo
	*J(p.Add(a, u(A))) = fl
	*J(p.Add(a, u(b3))) = fn
	b4 = N + 16
	base.MemoryCopy(m, az+16, b4, i(48))
	b5 = ay + -48
	eg = Fn40750(m, b4, b5)
	a = m.M
	eh = Fn40750(m, b5, az+16)
	a = m.M
	m.G0 = az + 64
	if Z == Y {
		goto aw
	}
	b6 = Y
ax:
	bZ = b1
	b0 = A
	a2 = a2 + 1
	Y = b6
	goto at
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = h + -64
	*I(p.Add(a, v(u(b))+56)) = e
	*I(p.Add(a, v(u(b))+16)) = e + 64
	W = b + 56
	z = b + 16
	X = b + 108
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	dr = *D(p.Add(a, base.MemoryEA(m, v(u(d8)), 0, 8)))
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(d9)), 0, 8)))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	gh = *D(p.Add(a, base.MemoryEA(m, v(u(ea)), 0, 8)))
	if base.F64_lt(bj, gh) != 0 {
		goto ay
	}
	if base.F64_lt(dr, bj) == 0 {
		goto d
	}
	Fn40881(m, z, X)
	a = m.M
	eb = *I(p.Add(a, u(z)))
	gi = *D(p.Add(a, base.MemoryEA(m, v(u(eb)), 0, 8)))
	ec = *I(p.Add(a, u(W)))
	gj = *D(p.Add(a, base.MemoryEA(m, v(u(ec)), 0, 8)))
	if base.F64_lt(gi, gj) == 0 {
		goto d
	}
	Fn40881(m, W, z)
	a = m.M
r:
	goto a
I:
	aW = h + -64
	f5 = *D(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8)))
	f6 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	if base.F64_lt(f5, f6) == 0 {
		goto a
	}
	dP = m.G0
	aq = dP - 64
	m.G0 = aq
	e5 = *J(p.Add(a, u(e)))
	e6 = *J(p.Add(a, u(aW)))
	*J(p.Add(a, u(e))) = e6
	bx = e + 8
	e7 = *J(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 8)))
	by = h + -56
	e8 = *J(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 8)))
	*J(p.Add(a, u(bx))) = e8
	*J(p.Add(a, u(aW))) = e5
	*J(p.Add(a, u(by))) = e7
	bz = e + 16
	base.MemoryCopy(m, aq+16, bz, i(48))
	bA = h + -48
	dQ = Fn40750(m, bz, bA)
	a = m.M
	dR = Fn40750(m, bA, aq+16)
	a = m.M
	m.G0 = aq + 64
	goto a
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = e
	as = e + aV<<5&-64
	*I(p.Add(a, v(u(b))+100)) = as
	U = b + 104
	x = b + 100
	V = b + 96
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	dp = *D(p.Add(a, base.MemoryEA(m, v(u(dV)), 0, 8)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(dW)), 0, 8)))
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	f9 = *D(p.Add(a, base.MemoryEA(m, v(u(dX)), 0, 8)))
	if base.F64_lt(bh, f9) != 0 {
		goto az
	}
	bL = 0
	if base.F64_lt(dp, bh) == bL {
		at = bL
		goto e
	}
	Fn40881(m, x, V)
	a = m.M
	dY = *I(p.Add(a, u(x)))
	ga = *D(p.Add(a, base.MemoryEA(m, v(u(dY)), 0, 8)))
	dZ = *I(p.Add(a, u(U)))
	gb = *D(p.Add(a, base.MemoryEA(m, v(u(dZ)), 0, 8)))
	if base.F64_lt(ga, gb) == 0 {
		at = 1
		goto e
	}
	Fn40881(m, U, x)
	a = m.M
	au = 1
s:
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	dq = *D(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	if base.F64_lt(bi, dq) != 0 {
		a0 = s
		a1 = au
		goto aA
	}
	y = h + -128
aB:
	if y == e {
		goto aC
	}
	ge = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	if base.F64_lt(ge, dq) == 0 {
		y = y + -64
		goto aB
	}
	aZ = y + 0
	d2 = m.G0
	av = d2 - 64
	m.G0 = av
	fd = *J(p.Add(a, u(e)))
	fe = *J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	*J(p.Add(a, u(e))) = fe
	bN = 8
	bO = e + bN
	ff = *J(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 8)))
	bP = y + bN
	fg = *J(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 8)))
	*J(p.Add(a, u(bO))) = fg
	*J(p.Add(a, u(aZ))) = fd
	*J(p.Add(a, u(bP))) = ff
	bQ = e + 16
	base.MemoryCopy(m, av+16, bQ, i(48))
	bR = 16
	bS = y + bR
	d3 = Fn40750(m, bQ, bS)
	a = m.M
	d4 = Fn40750(m, bS, av+bR)
	a = m.M
	m.G0 = av + 64
	if au != 0 {
		goto aD
	}
	bT = 1
aE:
	a0 = aZ
	a1 = bT
aA:
	aw = e + 64
	if u(aw) < u(a0) {
		goto as
	}
	k = aw
	aC = a1
	B = as
	goto p
i:
	bK = 64
	n = n + bK
	aX = aX + bK
	goto L
N:
	if t == n {
		goto i
	}
	dS = m.G0
	ar = dS - 64
	m.G0 = ar
	e9 = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	fa = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, u(n))) = fa
	bE = 8
	bF = n + bE
	fb = *J(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 8)))
	bG = t + bE
	fc = *J(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 8)))
	*J(p.Add(a, u(bF))) = fc
	*J(p.Add(a, u(t))) = e9
	*J(p.Add(a, u(bG))) = fb
	bH = n + 16
	base.MemoryCopy(m, ar+16, bH, i(48))
	bI = 16
	bJ = t + bI
	dT = Fn40750(m, bH, bJ)
	a = m.M
	dU = Fn40750(m, bJ, ar+bI)
	a = m.M
	m.G0 = ar + 64
	goto i
O:
	bC = T
	goto P
Q:
	bD = h
	goto R
e:
	au = at
	goto s
az:
	if base.F64_lt(dp, bh) != 0 {
		Fn40881(m, U, V)
		a = m.M
		au = 1
		goto s
	}
	Fn40881(m, U, x)
	a = m.M
	bM = 1
	d0 = *I(p.Add(a, u(V)))
	gc = *D(p.Add(a, base.MemoryEA(m, v(u(d0)), 0, 8)))
	d1 = *I(p.Add(a, u(x)))
	gd = *D(p.Add(a, base.MemoryEA(m, v(u(d1)), 0, 8)))
	if base.F64_lt(gc, gd) == 0 {
		at = bM
		goto e
	}
	Fn40881(m, x, V)
	a = m.M
	at = bM
	goto e
aC:
	bU = e + 64
	gf = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	if base.F64_lt(bi, gf) != 0 {
		a3 = bU
		goto q
	}
	r = bU
aF:
	if r == s {
		goto a
	}
	gg = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	if base.F64_lt(bi, gg) == 0 {
		goto aG
	}
	d5 = m.G0
	ax = d5 - 64
	m.G0 = ax
	fh = *J(p.Add(a, u(r)))
	fi = *J(p.Add(a, u(s)))
	*J(p.Add(a, u(r))) = fi
	bV = r + 8
	fj = *J(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 8)))
	bW = h + -56
	fk = *J(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 8)))
	*J(p.Add(a, u(bV))) = fk
	*J(p.Add(a, u(s))) = fh
	*J(p.Add(a, u(bW))) = fj
	bX = r + 16
	base.MemoryCopy(m, ax+16, bX, i(48))
	bY = h + -48
	d6 = Fn40750(m, bX, bY)
	a = m.M
	d7 = Fn40750(m, bY, ax+16)
	a = m.M
	m.G0 = ax + 64
	a3 = r + 64
	goto q
aD:
	bT = 2
	goto aE
aG:
	r = r + 64
	goto aF
d:
	goto r
ay:
	if base.F64_lt(dr, bj) != 0 {
		Fn40881(m, W, X)
		a = m.M
		goto r
	}
	Fn40881(m, W, z)
	a = m.M
	ed = *I(p.Add(a, u(X)))
	gk = *D(p.Add(a, base.MemoryEA(m, v(u(ed)), 0, 8)))
	ee = *I(p.Add(a, u(z)))
	gl = *D(p.Add(a, base.MemoryEA(m, v(u(ee)), 0, 8)))
	if base.F64_lt(gk, gl) == 0 {
		goto d
	}
	Fn40881(m, z, X)
	a = m.M
	goto d
aw:
	b6 = A
	goto ax
ar:
	if u(aa) <= u(g) {
		e = aa
		goto H
	}
	goto a
ai:
	ac = aw
aH:
	if ac == k {
		goto a
	}
	gv = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	gw = *D(p.Add(a, base.MemoryEA(m, v(u(ac+-64)), 0, 8)))
	if base.F64_lt(gv, gw) == 0 {
		ac = ac + 64
		goto aH
	}
	goto o
ak:
	ck = e
	goto al
am:
	cl = k
	goto an
m:
	dj = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = dj
	f1 = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = f1
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = dj
	de = 24
	f2 = *J(p.Add(a, base.MemoryEA(m, v(u(l2+de)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = f2
	dG = base.F64_add(dE, base.F64_mul(dF, d(0.5)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b+de)), 0, 8))) = dG
	dk = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = dk
	*J(p.Add(a, v(u(b))+16)) = dk
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = dG
	goto l
aI:
	gZ = *D(p.Add(a, v(u(l2))+24))
	dD = *D(p.Add(a, v(u(l2))+8))
	dE = dD
	dF = base.F64_sub(gZ, dD)
	goto m
b:
	goto aI
t:
	if bf == C {
		goto b
	}
	c7 = bf
	c8 = C
aJ:
	dC = *D(p.Add(a, v(u(c))+8))
	S = c7
aK:
	c9 = S + 64
	gX = *D(p.Add(a, base.MemoryEA(m, v(u(S+8)), 0, 8)))
	if base.F64_lt(dC, gX) == 0 {
		S = c9
		goto aK
	}
	am = S + 0
	an = c8
aL:
	ao = an + -64
	gY = *D(p.Add(a, base.MemoryEA(m, v(u(an+-56)), 0, 8)))
	if base.F64_lt(dC, gY) != 0 {
		an = ao
		goto aL
	}
	if u(ao) <= u(am) {
		goto u
	}
	eW = m.G0
	aP = eW - 64
	m.G0 = aP
	fX = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	fY = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	*J(p.Add(a, u(am))) = fY
	da = S + 8
	fZ = *J(p.Add(a, base.MemoryEA(m, v(u(da)), 0, 8)))
	db = an + -56
	f0 = *J(p.Add(a, base.MemoryEA(m, v(u(db)), 0, 8)))
	*J(p.Add(a, u(da))) = f0
	*J(p.Add(a, u(ao))) = fX
	*J(p.Add(a, u(db))) = fZ
	dc = S + 16
	base.MemoryCopy(m, aP+16, dc, i(48))
	dd = an + -48
	eX = Fn40750(m, dc, dd)
	a = m.M
	eY = Fn40750(m, dd, aP+16)
	a = m.M
	m.G0 = aP + 64
	c7 = c9
	c8 = ao
	goto aJ
v:
	if l == K {
		be = aN
		goto w
	}
	gR = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	gS = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	if base.F64_lt(gR, gS) == 0 {
		be = aN
		goto w
	}
	eS = m.G0
	aO = eS - 64
	m.G0 = aO
	fT = *J(p.Add(a, u(l)))
	fU = *J(p.Add(a, u(K)))
	*J(p.Add(a, u(l))) = fU
	cZ = 8
	c0 = l + cZ
	fV = *J(p.Add(a, base.MemoryEA(m, v(u(c0)), 0, 8)))
	c1 = K + cZ
	fW = *J(p.Add(a, base.MemoryEA(m, v(u(c1)), 0, 8)))
	*J(p.Add(a, u(c0))) = fW
	*J(p.Add(a, u(K))) = fT
	*J(p.Add(a, u(c1))) = fV
	c2 = l + 16
	base.MemoryCopy(m, aO+16, c2, i(48))
	c3 = 16
	c4 = K + c3
	eT = Fn40750(m, c2, c4)
	a = m.M
	eU = Fn40750(m, c4, aO+c3)
	a = m.M
	m.G0 = aO + 64
	be = aN + 1
w:
	if g == l {
		goto b
	}
	if be != 0 {
		goto x
	}
	if u(g) < u(l) {
		goto aM
	}
	ak = l + 72
aN:
	if ak+-8 == f {
		goto b
	}
	gT = *D(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	gU = *D(p.Add(a, base.MemoryEA(m, v(u(ak+-64)), 0, 8)))
	if base.F64_lt(gT, gU) == 0 {
		ak = ak + 64
		goto aN
	}
x:
	eV = base.B2i32(u(g) < u(l))
	if u(g) < u(l) {
		goto aO
	}
	c5 = l + 64
aP:
	if u(g) < u(l) {
		goto aQ
	}
	c6 = f
aR:
	cn = c5
	f = c6
	goto U
X:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = f + -64
	*I(p.Add(a, v(u(b))+56)) = c
	*I(p.Add(a, v(u(b))+16)) = c + 64
	ai = b + 56
	H = b + 16
	aj = b + 108
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	dB = *D(p.Add(a, base.MemoryEA(m, v(u(eL)), 8, 8)))
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bm = *D(p.Add(a, base.MemoryEA(m, v(u(eM)), 8, 8)))
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	gM = *D(p.Add(a, base.MemoryEA(m, v(u(eN)), 8, 8)))
	if base.F64_lt(bm, gM) != 0 {
		goto aS
	}
	if base.F64_lt(dB, bm) == 0 {
		goto f
	}
	Fn40881(m, H, aj)
	a = m.M
	eO = *I(p.Add(a, u(H)))
	gN = *D(p.Add(a, base.MemoryEA(m, v(u(eO)), 8, 8)))
	eP = *I(p.Add(a, u(ai)))
	gO = *D(p.Add(a, base.MemoryEA(m, v(u(eP)), 8, 8)))
	if base.F64_lt(gN, gO) == 0 {
		goto f
	}
	Fn40881(m, ai, H)
	a = m.M
y:
	goto b
W:
	gy = *D(p.Add(a, base.MemoryEA(m, v(u(f+-56)), 0, 8)))
	gz = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	if base.F64_lt(gy, gz) == 0 {
		goto b
	}
	co = f + -64
	ep = m.G0
	aE = ep - 64
	m.G0 = aE
	fz = *J(p.Add(a, u(c)))
	fA = *J(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 8)))
	*J(p.Add(a, u(c))) = fA
	cp = c + 8
	fB = *J(p.Add(a, base.MemoryEA(m, v(u(cp)), 0, 8)))
	cq = f + -56
	fC = *J(p.Add(a, base.MemoryEA(m, v(u(cq)), 0, 8)))
	*J(p.Add(a, u(cp))) = fC
	*J(p.Add(a, u(co))) = fz
	*J(p.Add(a, u(cq))) = fB
	cr = c + 16
	base.MemoryCopy(m, aE+16, cr, i(48))
	cs = f + -48
	eq = Fn40750(m, cr, cs)
	a = m.M
	er = Fn40750(m, cs, aE+16)
	a = m.M
	m.G0 = aE + 64
	goto b
Y:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = c
	aH = c + a5<<5&-64
	*I(p.Add(a, v(u(b))+100)) = aH
	ad = b + 104
	E = b + 100
	ae = b + 96
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	dy = *D(p.Add(a, base.MemoryEA(m, v(u(ev)), 8, 8)))
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(ew)), 8, 8)))
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	gC = *D(p.Add(a, base.MemoryEA(m, v(u(ex)), 8, 8)))
	if base.F64_lt(bk, gC) != 0 {
		goto aT
	}
	cE = 0
	if base.F64_lt(dy, bk) == cE {
		aI = cE
		goto g
	}
	Fn40881(m, E, ae)
	a = m.M
	ey = *I(p.Add(a, u(E)))
	gD = *D(p.Add(a, base.MemoryEA(m, v(u(ey)), 8, 8)))
	ez = *I(p.Add(a, u(ad)))
	gE = *D(p.Add(a, base.MemoryEA(m, v(u(ez)), 8, 8)))
	if base.F64_lt(gD, gE) == 0 {
		aI = 1
		goto g
	}
	Fn40881(m, ad, E)
	a = m.M
	aJ = 1
z:
	bl = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	dz = *D(p.Add(a, base.MemoryEA(m, v(u(aH)), 8, 8)))
	if base.F64_lt(bl, dz) != 0 {
		a9 = C
		ba = aJ
		goto aU
	}
	F = f + -128
aV:
	if F == c {
		goto aW
	}
	gH = *D(p.Add(a, base.MemoryEA(m, v(u(F+8)), 0, 8)))
	if base.F64_lt(gH, dz) == 0 {
		F = F + -64
		goto aV
	}
	a8 = F + 0
	eC = m.G0
	aK = eC - 64
	m.G0 = aK
	fH = *J(p.Add(a, u(c)))
	fI = *J(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 8)))
	*J(p.Add(a, u(c))) = fI
	cG = 8
	cH = c + cG
	fJ = *J(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 8)))
	cI = F + cG
	fK = *J(p.Add(a, base.MemoryEA(m, v(u(cI)), 0, 8)))
	*J(p.Add(a, u(cH))) = fK
	*J(p.Add(a, u(a8))) = fH
	*J(p.Add(a, u(cI))) = fJ
	cJ = c + 16
	base.MemoryCopy(m, aK+16, cJ, i(48))
	cK = 16
	cL = F + cK
	eD = Fn40750(m, cJ, cL)
	a = m.M
	eE = Fn40750(m, cL, aK+cK)
	a = m.M
	m.G0 = aK + 64
	if aJ != 0 {
		goto aX
	}
	cM = 1
aY:
	a9 = a8
	ba = cM
aU:
	bb = c + 64
	if u(a9) <= u(bb) {
		l = bb
		K = aH
		aN = ba
		goto v
	}
	cN = bb
	af = aH
	cO = a9
	bc = ba
aZ:
	dA = *D(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 8)))
	Q = cN
a0:
	cP = Q + 64
	gI = *D(p.Add(a, base.MemoryEA(m, v(u(Q+8)), 0, 8)))
	if base.F64_lt(gI, dA) != 0 {
		Q = cP
		goto a0
	}
	ag = Q + 0
	ah = cO
a1:
	R = ah + -64
	gJ = *D(p.Add(a, base.MemoryEA(m, v(u(ah+-56)), 0, 8)))
	if base.F64_lt(gJ, dA) == 0 {
		ah = R
		goto a1
	}
	if u(R) <= u(ag) {
		l = ag
		K = af
		aN = bc
		goto v
	}
	eF = m.G0
	aL = eF - 64
	m.G0 = aL
	fL = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	fM = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	*J(p.Add(a, u(ag))) = fM
	cQ = Q + 8
	fN = *J(p.Add(a, base.MemoryEA(m, v(u(cQ)), 0, 8)))
	cR = ah + -56
	fO = *J(p.Add(a, base.MemoryEA(m, v(u(cR)), 0, 8)))
	*J(p.Add(a, u(cQ))) = fO
	*J(p.Add(a, u(R))) = fL
	*J(p.Add(a, u(cR))) = fN
	cS = Q + 16
	base.MemoryCopy(m, aL+16, cS, i(48))
	cT = ah + -48
	eG = Fn40750(m, cS, cT)
	a = m.M
	eH = Fn40750(m, cT, aL+16)
	a = m.M
	m.G0 = aL + 64
	if ag == af {
		goto a2
	}
	cU = af
a3:
	cN = cP
	af = cU
	cO = R
	bc = bc + 1
	goto aZ
j:
	cD = 64
	o = o + cD
	a6 = a6 + cD
	goto Z
ab:
	if w == o {
		goto j
	}
	es = m.G0
	aG = es - 64
	m.G0 = aG
	fD = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	fE = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, u(o))) = fE
	cx = 8
	cy = o + cx
	fF = *J(p.Add(a, base.MemoryEA(m, v(u(cy)), 0, 8)))
	cz = w + cx
	fG = *J(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 8)))
	*J(p.Add(a, u(cy))) = fG
	*J(p.Add(a, u(w))) = fD
	*J(p.Add(a, u(cz))) = fF
	cA = o + 16
	base.MemoryCopy(m, aG+16, cA, i(48))
	cB = 16
	cC = w + cB
	et = Fn40750(m, cA, cC)
	a = m.M
	eu = Fn40750(m, cC, aG+cB)
	a = m.M
	m.G0 = aG + 64
	goto j
ac:
	cv = ct
	goto ad
ae:
	cw = f
	goto af
g:
	aJ = aI
	goto z
aT:
	if base.F64_lt(dy, bk) != 0 {
		Fn40881(m, ad, ae)
		a = m.M
		aJ = 1
		goto z
	}
	Fn40881(m, ad, E)
	a = m.M
	cF = 1
	eA = *I(p.Add(a, u(ae)))
	gF = *D(p.Add(a, base.MemoryEA(m, v(u(eA)), 8, 8)))
	eB = *I(p.Add(a, u(E)))
	gG = *D(p.Add(a, base.MemoryEA(m, v(u(eB)), 8, 8)))
	if base.F64_lt(gF, gG) == 0 {
		aI = cF
		goto g
	}
	Fn40881(m, E, ae)
	a = m.M
	aI = cF
	goto g
aW:
	gK = *D(p.Add(a, base.MemoryEA(m, v(u(f+-56)), 0, 8)))
	if base.F64_lt(bl, gK) == 0 {
		goto a4
	}
	bf = c + 64
	goto t
aX:
	cM = 2
	goto aY
a2:
	cU = R
	goto a3
a4:
	G = c + 128
a5:
	bd = G + -64
	if bd == C {
		goto b
	}
	gL = *D(p.Add(a, base.MemoryEA(m, v(u(G+-56)), 0, 8)))
	if base.F64_lt(bl, gL) != 0 {
		eI = m.G0
		aM = eI - 64
		m.G0 = aM
		fP = *J(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 8)))
		fQ = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
		*J(p.Add(a, u(bd))) = fQ
		dg = -56
		cV = G + dg
		fR = *J(p.Add(a, base.MemoryEA(m, v(u(cV)), 0, 8)))
		cW = f + dg
		fS = *J(p.Add(a, base.MemoryEA(m, v(u(cW)), 0, 8)))
		*J(p.Add(a, u(cV))) = fS
		*J(p.Add(a, u(C))) = fP
		*J(p.Add(a, u(cW))) = fR
		cX = G + -48
		base.MemoryCopy(m, aM+16, cX, i(48))
		cY = f + -48
		eJ = Fn40750(m, cX, cY)
		a = m.M
		eK = Fn40750(m, cY, aM+16)
		a = m.M
		m.G0 = aM + 64
		bf = G
		goto t
	}
	G = G + 64
	goto a5
f:
	goto y
aS:
	if base.F64_lt(dB, bm) != 0 {
		Fn40881(m, ai, aj)
		a = m.M
		goto y
	}
	Fn40881(m, ai, H)
	a = m.M
	eQ = *I(p.Add(a, u(aj)))
	gP = *D(p.Add(a, base.MemoryEA(m, v(u(eQ)), 8, 8)))
	eR = *I(p.Add(a, u(H)))
	gQ = *D(p.Add(a, base.MemoryEA(m, v(u(eR)), 8, 8)))
	if base.F64_lt(gP, gQ) == 0 {
		goto f
	}
	Fn40881(m, H, aj)
	a = m.M
	goto f
aM:
	al = c + 72
a6:
	if al+-8 == l {
		goto b
	}
	gV = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	gW = *D(p.Add(a, base.MemoryEA(m, v(u(al+-64)), 0, 8)))
	if base.F64_lt(gV, gW) == 0 {
		al = al + 64
		goto a6
	}
	goto x
aO:
	c5 = c
	goto aP
aQ:
	c6 = l
	goto aR
u:
	if u(am) <= u(g) {
		c = am
		goto V
	}
	goto b
	goto u
}
func Fn40922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var ab, c, ac, f, ad, e, ae, q, r, af, s, d, ag, t, ah, w i
	var x, y, z, A, C, g, D, ai, E, aj, F, ak, G, al, H, K i
	var L, N, h, am, an, ao, ap, aq, ar, as, at, k, O, au, P, Q i
	var R, S, l, T, av, aw, n, V, ax, W, X, o, Y, ay, Z i
	var aa, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL j
	ab = m.G0
	c = ab - 80
	m.G0 = c
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if 1 < u(ac) {
		goto e
	}
	f = Fn40796(m, l7)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = l7
	*I(p.Add(a, v(u(c))+72)) = f
	e = Fn40782(m, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	*I(p.Add(a, v(u(c))+8)) = r
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 1))))
	if af != 0 {
		goto f
	}
	s = 24
g:
	*I(p.Add(a, v(u(c))+12)) = r + s
	d = Fn40797(m, c+16, c+8, l6)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	t = *I(p.Add(a, u(l1)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 1))))
	w = e + 4
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = w + x<<3
	z = *I(p.Add(a, v(u(t))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = z
	if ah != 0 {
		goto h
	}
	A = 24
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = z + A
	C = x
j:
	g = *I(p.Add(a, u(l1)))
	D = g + 32
	*I(p.Add(a, u(l1))) = D
	*I(p.Add(a, u(e))) = C + 1
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if D == ai {
		goto k
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 4)))
	*I(p.Add(a, v(u(c))+8)) = E
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 1))))
	if aj != 0 {
		goto l
	}
	F = 24
m:
	*I(p.Add(a, v(u(c))+12)) = E + F
	Fn40789(m, d, c+8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	G = *I(p.Add(a, u(l1)))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 28, 1))))
	H = *I(p.Add(a, u(e)))
	K = w + H<<3
	L = *I(p.Add(a, v(u(G))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = L
	if al != 0 {
		goto n
	}
	N = 24
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = L + N
	C = H
	goto j
c:
	m.G0 = c + 80
	return
p:
	aI = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = aI
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = h
	W = 8
	Z = 24
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(c+Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+W)), 0, 8))) = aJ
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = aK
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+Z)), 0, 8))) = aL
	X = 0
	*I(p.Add(a, v(u(c))+8)) = X
	o = c + W
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if Y == X {
		goto q
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	Fn40786(m, Y, ay)
	a = m.M
q:
	*I(p.Add(a, u(o))) = 0
	goto c
b:
	aw = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = c + 72
	V = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if V == 0 {
		goto r
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Fn40786(m, V, ax)
	a = m.M
r:
	*I(p.Add(a, u(n))) = 0
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
a:
	return
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = f
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, u(l0))) = aD
	P = 8
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(d+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+P)), 0, 8))) = aE
	Q = 16
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(d+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+Q)), 0, 8))) = aF
	R = 24
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(d+R)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+R)), 0, 8))) = aG
	S = 0
	*I(p.Add(a, v(u(c))+72)) = S
	l = c + 72
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if T == S {
		goto s
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn40786(m, T, av)
	a = m.M
s:
	*I(p.Add(a, u(l))) = 0
	goto c
e:
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	az = j(v(aa) >> 35)
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = u(az)
	*I(p.Add(a, v(u(c))+72)) = i(u(base.I32_wrap_i64(aa)) >> 3)
	h = Fn40798(m, l7)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = l7
	*I(p.Add(a, v(u(c))+8)) = h
	an = Fn40778(m, h)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = aA
	ap = 0
	*B(p.Add(a, v(u(c))+64)) = b(ap)
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, v(u(c))+48)) = aB
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = aq
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(c))) = ar
	Fn40924(m, c+4, c, l3, l4, l5, c+72, an, c+16, l6, l7)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	goto p
f:
	s = 0
	goto g
h:
	A = 0
	goto i
l:
	F = 0
	goto m
n:
	N = 0
	goto o
d:
	at = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	k = c + 8
	O = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if O == 0 {
		goto t
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	Fn40786(m, O, au)
	a = m.M
t:
	*I(p.Add(a, u(k))) = 0
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn40924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var eh, c, ei, ej, ek, el, bq, br, em, en, aX, bs, eo, aY, Q, aZ i
	var bt, bu, bv, a0, a1, bw, bx, by, ae, n, ay, bz, l, w, f, a2 i
	var G, ep, bA, bB, bC, eq, bD, bE, az, er, es, et, eu, ev, ew, ex i
	var o, a3, ah, a4, r, bF, bG, bH, ey, bI, bJ, bK, bL, ez, bM, bN i
	var aA, eA, eB, eC, eD, eE, eF, bO, eG, bP, aB, ai, aa, aj, eH, eI i
	var eJ, bQ, eK, eL, bR, eM, eN, aC, aD, T, H, eO, bS, bT, bU, bV i
	var eP, bW, bX, aE, eQ, eR, eS, eT, eU, eV, bY, eW, bZ, a5, a6, aF i
	var b0, s, eX, b1, b2, b3, eY, b4, b5, aG, eZ, e0, e1, e2, e3, e4 i
	var e5, ak, ab, al, e6, e7, e8, e9, fa, fb, fc, b6, b7, a7, am, U i
	var b8, K, an, z, fd, b9, ca, cb, fe, cc, cd, aH, ff, fg, fh, fi i
	var fj, fk, fl, ce, a8, cf, cg, V, ch, L, ao, C, fm, ci, cj, ck i
	var fn, cl, cm, aI, fo, fp, fq, fr, fs, ft, fu, g, aJ, x, fv, cn i
	var co, cp, cq, fw, cr, cs, aK, fx, fy, fz, fA, fB, fC, ct, fD, a9 i
	var ap, aq, fE, cu, cv, cw, cx, k, A, e, ba, R, fF, cy, cz, cA i
	var fG, cB, cC, aL, fH, fI, fJ, fK, fL, fM, fN, q, bb, aM, bc, t i
	var cD, cE, cF, cG, fO, cH, cI, cJ, cK, fP, cL, cM, aN, fQ, fR, fS i
	var fT, fU, fV, cN, fW, cO, aO, ar, ac, as, fX, fY, fZ, cP, f0, f1 i
	var cQ, f2, f3, aP, aQ, W, N, f4, cR, cS, cT, cU, f5, cV, cW, aR i
	var f6, f7, f8, f9, ga, gb, cX, gc, cY, bd, be, bf, cZ, at, c0, bg i
	var X, c1, O, af, E, gd, c2, c3, c4, ge, c5, c6, aS, gf, gg, gh i
	var gi, gj, gk, gl, c7, S, Y, gm, c8, c9, da, gn, db, dc, aT, gp i
	var gq, gr, gs, gt, gu, gv, au, ad, av, gw, gx, gy, gz, gA, gB, gC i
	var h, y, aU, gD, dd, de, df, dg, gE, dh, di, aV, gF, gG, gH, gI i
	var gJ, gK, dj, gL, bh, aw, ax, gM, dk, dl, bi, dm, dn, Z, do, P i
	var ag, F, gN, dp, dq, dr, gO, ds, dt, aW, gP, gQ, gR, gS, gT, gU i
	var gV, du, gW, gX, gY, gZ, bj, dv, g0, dw, dx, dy, dz, dA, dB, dC i
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ i
	var g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg j
	var hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, dR, dS, hu j
	var hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK j
	var hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, dT, hY, hZ j
	var dU j
	var h0, dV, dW, h1, dX, dY, h2, h3, h4, h5, dZ, bk, h6, h7, h8, h9 d
	var ia, bl, d0, ib, ic, id, d1, bm, ie, ig, ih, ii, ij, d2, ik, il d
	var d3, im, in, io, ip, iq, ir, is, it, iu, d4, d5, d6, d7, iv, iw d
	var ix, iy, d8, bn, iz, iA, iB, iC, iD, bo, d9, iE, ea, iF, iG, iH d
	var iI, eb, bp, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, ec, iU d
	var iV, iW, ed, ee, ef, eg d
	_, _ = fE, gM
	eh = m.G0
	c = eh - 112
	m.G0 = c
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if u(ei) < u(l3) {
		goto A
	}
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = ej
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(c))+48)) = ek
	Fn40922(m, c+56, c+52, c+48, l2, l3, l5, l8, l9)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+20)) = l9
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	br = 40
	base.MemoryCopy(m, l6+bq*br+8, c+56, br)
	*I(p.Add(a, u(l6))) = bq + 1
	*I(p.Add(a, v(u(c))+16)) = 0
	Fn40803(m, l7, c+56)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto B
	}
	bj = c + 16
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	if dv == 0 {
		goto C
	}
	g0 = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 4, 4)))
	Fn40786(m, dv, g0)
	a = m.M
C:
	*I(p.Add(a, u(bj))) = 0
D:
	m.G0 = c + 112
	return
A:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Q = *I(p.Add(a, u(l4)))
	aZ = base.I32_div_u_s(l3, Q)
	bt = l3 - aZ*Q
	if bt != 0 {
		goto E
	}
	ae = i(u(aZ)>>1) * Q
h:
	n = aY + ae<<5
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h0 = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	dV = *D(p.Add(a, u(l2)))
	dW = base.F64_sub(h0, dV)
	h1 = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	dX = *D(p.Add(a, v(u(l2))+8))
	dY = base.F64_sub(h1, dX)
	if base.F64_lt(dW, dY) != 0 {
		goto F
	}
	if n == ay {
		d5 = dV
		d6 = dW
		goto k
	}
	bz = aY
	l = ay
G:
	w = l + -32
	f = bz
H:
	if n == l {
		goto a
	}
	a2 = (l - f) >> 5
	switch a2 {
	case 0, 1:
		goto a
	case 2:
		goto I
	case 3:
		goto J
	default:
	}
	if 7 < a2 {
		goto K
	}
	o = f
	a3 = f + 32
L:
	if o == l+-32 {
		goto a
	}
	if o == l {
		goto i
	}
	ah = a3
	a4 = l
	r = o
M:
	if ah == a4 {
		goto N
	}
	h4 = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	h5 = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	bF = base.F64_lt(h4, h5)
	if bF != 0 {
		goto O
	}
	bG = r
P:
	if bF != 0 {
		goto Q
	}
	bH = a4
R:
	ah = ah + 32
	a4 = bH
	r = bG
	goto M
c:
	return
B:
	en = i(m.ExcTag)
	g1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aX = c + 16
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	if bs == 0 {
		goto S
	}
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 4, 4)))
	Fn40786(m, bs, eo)
	a = m.M
S:
	*I(p.Add(a, u(aX))) = 0
	{
		m.ExcTag = u(en)
		m.ExcVals[0] = v(g1)
		m.ExcPending = 1
	}
	goto c
E:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	if !(u(bt) < u(bu)) {
		bv = 1
		ae = i(u(aZ+bv)>>(uint(bv)%32)) * Q
		goto h
	}
	a0 = l3 - bu
	a1 = base.I32_div_u_s(a0, Q)
	bw = a0 - a1*Q
	if bw == 0 {
		bx = 1
		ae = i(u(a1+bx)>>(uint(bx)%32)) * Q
		goto h
	}
	if u(a0) < u(Q) {
		by = bw
		goto T
	}
	by = i(u(a1+2)>>1) * Q
T:
	ae = by
	goto h
l:
	*I(p.Add(a, v(u(c))+8)) = n
	gW = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(c))+12)) = gW
	Fn40924(m, c+12, c+8, c+56, ae, l4, l5, l6, l7, l8, l9)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+4)) = n
	gY = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(c))) = gY
	Fn40924(m, c+4, c, c+16, l3-ae, l4, l5, l6, l7, l8, l9)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto c
	}
	goto D
F:
	if n == ay {
		ee = dX
		ef = dY
		goto m
	}
	cx = aY
	k = ay
U:
	A = k + -32
	e = cx
V:
	if n == k {
		goto b
	}
	ba = (k - e) >> 5
	switch ba {
	case 0, 1:
		goto b
	case 2:
		goto W
	case 3:
		goto X
	default:
	}
	if 7 < ba {
		goto Y
	}
	q = e
	bb = e + 40
Z:
	if q == k+-32 {
		goto b
	}
	if q == k {
		goto j
	}
	aM = bb
	bc = k
	t = q
aa:
	cD = aM + -8
	if cD == bc {
		goto ab
	}
	ix = *D(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8)))
	iy = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	cE = base.F64_lt(ix, iy)
	if cE != 0 {
		goto ac
	}
	cF = t
ad:
	if cE != 0 {
		goto ae
	}
	cG = bc
af:
	aM = aM + 32
	bc = cG
	t = cF
	goto aa
k:
	cw = 24
	dR = *J(p.Add(a, base.MemoryEA(m, v(u(l2+cw)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = dR
	dS = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = dS
	*J(p.Add(a, base.MemoryEA(m, v(u(c+cw)), 0, 8))) = dS
	hu = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = hu
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = dR
	d7 = base.F64_add(d5, base.F64_mul(d6, d(0.5)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = d7
	hv = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = hv
	*D(p.Add(a, v(u(c))+16)) = d7
	goto l
ag:
	iu = *D(p.Add(a, v(u(l2))+16))
	d4 = *D(p.Add(a, u(l2)))
	d5 = d4
	d6 = base.F64_sub(iu, d4)
	goto k
a:
	goto ag
ah:
	if g == x {
		a9 = aJ
		goto n
	}
	io = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	ip = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	if base.F64_lt(io, ip) == 0 {
		a9 = aJ
		goto n
	}
	fv = m.G0
	hq = *J(p.Add(a, u(g)))
	hr = *J(p.Add(a, u(x)))
	*J(p.Add(a, u(g))) = hr
	cn = 8
	co = g + cn
	hs = *J(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 8)))
	cp = x + cn
	ht = *J(p.Add(a, base.MemoryEA(m, v(u(cp)), 0, 8)))
	*J(p.Add(a, u(co))) = ht
	*J(p.Add(a, u(x))) = hq
	*J(p.Add(a, u(cp))) = hs
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	*I(p.Add(a, v(u(g))+16)) = fw
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	*I(p.Add(a, v(u(g))+20)) = cs
	aK = fv - 32
	dE = 28
	fx = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+dE)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aK+dE)), 0, 1))) = b(fx)
	fy = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 24, 4))) = fy
	fz = *I(p.Add(a, v(u(x))+16))
	if cs == fz {
		goto ai
	}
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 4))) = fA
	dF = 28
	fB = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+dF)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+dF)), 0, 1))) = b(fB)
ai:
	*I(p.Add(a, v(u(x))+20)) = cr
	*I(p.Add(a, v(u(x))+16)) = cq
	if cq == cr {
		goto aj
	}
	fC = *I(p.Add(a, v(u(aK))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4))) = fC
	ct = 28
	fD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK+ct)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(x+ct)), 0, 1))) = b(fD)
aj:
	a9 = aJ + 1
n:
	if n == g {
		goto a
	}
	if a9 != 0 {
		goto o
	}
	if u(n) < u(g) {
		goto ak
	}
	ap = g + 32
al:
	if ap == l {
		goto a
	}
	iq = *D(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	ir = *D(p.Add(a, base.MemoryEA(m, v(u(ap+-32)), 0, 8)))
	if base.F64_lt(iq, ir) == 0 {
		ap = ap + 32
		goto al
	}
o:
	fE = base.B2i32(u(n) < u(g))
	if u(n) < u(g) {
		goto am
	}
	cu = g + 32
an:
	if u(n) < u(g) {
		goto ao
	}
	cv = l
ap:
	bz = cu
	l = cv
	goto G
p:
	goto ah
q:
	if a8 == w {
		goto a
	}
	cf = a8
	cg = w
aq:
	d3 = *D(p.Add(a, u(f)))
	V = cf
ar:
	im = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	ch = V + 32
	if base.F64_lt(d3, im) == 0 {
		V = ch
		goto ar
	}
	L = V + 0
	ao = cg
as:
	C = ao + -32
	in = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	if base.F64_lt(d3, in) != 0 {
		ao = C
		goto as
	}
	if u(C) <= u(L) {
		goto at
	}
	fm = m.G0
	hm = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	hn = *J(p.Add(a, u(C)))
	*J(p.Add(a, u(L))) = hn
	ci = V + 8
	ho = *J(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 8)))
	cj = ao + -24
	hp = *J(p.Add(a, base.MemoryEA(m, v(u(cj)), 0, 8)))
	*J(p.Add(a, u(ci))) = hp
	*J(p.Add(a, u(C))) = hm
	*J(p.Add(a, u(cj))) = ho
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 4)))
	fn = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	*I(p.Add(a, v(u(L))+16)) = fn
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	*I(p.Add(a, v(u(L))+20)) = cm
	aI = fm - 32
	dD = 28
	fo = i(*B(p.Add(a, base.MemoryEA(m, v(u(V+dD)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aI+dD)), 0, 1))) = b(fo)
	fp = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aI)), 24, 4))) = fp
	fq = *I(p.Add(a, v(u(C))+16))
	if cm == fq {
		goto au
	}
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(V+24)), 0, 4))) = fr
	fs = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao+-4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(V+28)), 0, 1))) = b(fs)
au:
	*I(p.Add(a, v(u(C))+20)) = cl
	*I(p.Add(a, v(u(C))+16)) = ck
	if ck == cl {
		goto av
	}
	ft = *I(p.Add(a, v(u(aI))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4))) = ft
	fu = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI+28)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ao+-4)), 0, 1))) = b(fu)
av:
	cf = ch
	cg = C
	goto aq
aw:
	b6 = aF
	b7 = a5
	a7 = a6
	am = aB
ax:
	d2 = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	U = b6
ay:
	ik = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	b8 = U + 32
	if base.F64_lt(ik, d2) != 0 {
		U = b8
		goto ay
	}
	K = U + 0
	an = b7
az:
	z = an + -32
	il = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	if base.F64_lt(il, d2) == 0 {
		an = z
		goto az
	}
	if u(z) <= u(K) {
		g = K
		aJ = a7
		x = am
		goto p
	}
	fd = m.G0
	hi = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	hj = *J(p.Add(a, u(z)))
	*J(p.Add(a, u(K))) = hj
	b9 = U + 8
	hk = *J(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 8)))
	ca = an + -24
	hl = *J(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 8)))
	*J(p.Add(a, u(b9))) = hl
	*J(p.Add(a, u(z))) = hi
	*J(p.Add(a, u(ca))) = hk
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	*I(p.Add(a, v(u(K))+16)) = fe
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 20, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	*I(p.Add(a, v(u(K))+20)) = cd
	aH = fd - 32
	dC = 28
	ff = i(*B(p.Add(a, base.MemoryEA(m, v(u(U+dC)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aH+dC)), 0, 1))) = b(ff)
	fg = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 24, 4))) = fg
	fh = *I(p.Add(a, v(u(z))+16))
	if cd == fh {
		goto aA
	}
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(U+24)), 0, 4))) = fi
	fj = i(*B(p.Add(a, base.MemoryEA(m, v(u(an+-4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(U+28)), 0, 1))) = b(fj)
aA:
	*I(p.Add(a, v(u(z))+20)) = cc
	*I(p.Add(a, v(u(z))+16)) = cb
	if cb == cc {
		goto aB
	}
	fk = *I(p.Add(a, v(u(aH))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4))) = fk
	fl = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH+28)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(an+-4)), 0, 1))) = b(fl)
aB:
	if K == am {
		goto aC
	}
	ce = am
aD:
	b6 = b8
	b7 = z
	a7 = a7 + 1
	am = ce
	goto ax
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = l + -32
	*I(p.Add(a, v(u(c))+56)) = f
	*I(p.Add(a, v(u(c))+16)) = f + 32
	ak = c + 56
	ab = c + 16
	al = c + 108
	e6 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	d1 = *D(p.Add(a, base.MemoryEA(m, v(u(e6)), 0, 8)))
	e7 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	bm = *D(p.Add(a, base.MemoryEA(m, v(u(e7)), 0, 8)))
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	ie = *D(p.Add(a, base.MemoryEA(m, v(u(e8)), 0, 8)))
	if base.F64_lt(bm, ie) != 0 {
		goto aE
	}
	if base.F64_lt(d1, bm) == 0 {
		goto d
	}
	Fn40928(m, ab, al)
	a = m.M
	e9 = *I(p.Add(a, u(ab)))
	ig = *D(p.Add(a, base.MemoryEA(m, v(u(e9)), 0, 8)))
	fa = *I(p.Add(a, u(ak)))
	ih = *D(p.Add(a, base.MemoryEA(m, v(u(fa)), 0, 8)))
	if base.F64_lt(ig, ih) == 0 {
		goto d
	}
	Fn40928(m, ak, ab)
	a = m.M
r:
	goto a
I:
	G = l + -32
	h2 = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	h3 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(h2, h3) == 0 {
		goto a
	}
	ep = m.G0
	g2 = *J(p.Add(a, u(f)))
	g3 = *J(p.Add(a, u(G)))
	*J(p.Add(a, u(f))) = g3
	bA = f + 8
	g4 = *J(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 8)))
	bB = l + -24
	g5 = *J(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 8)))
	*J(p.Add(a, u(bA))) = g5
	*J(p.Add(a, u(G))) = g2
	*J(p.Add(a, u(bB))) = g4
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	*I(p.Add(a, v(u(f))+16)) = eq
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	*I(p.Add(a, v(u(f))+20)) = bE
	az = ep - 32
	dw = 28
	er = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+dw)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(az+dw)), 0, 1))) = b(er)
	es = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 24, 4))) = es
	et = *I(p.Add(a, v(u(G))+16))
	if bE == et {
		goto aF
	}
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 4))) = eu
	ev = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+-4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+28)), 0, 1))) = b(ev)
aF:
	*I(p.Add(a, v(u(G))+20)) = bD
	*I(p.Add(a, v(u(G))+16)) = bC
	if bC == bD {
		goto aG
	}
	ew = *I(p.Add(a, v(u(az))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4))) = ew
	ex = i(*B(p.Add(a, base.MemoryEA(m, v(u(az+28)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l+-4)), 0, 1))) = b(ex)
aG:
	goto a
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = f
	aB = f + a2<<4&-32
	*I(p.Add(a, v(u(c))+100)) = aB
	ai = c + 104
	aa = c + 100
	aj = c + 96
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	dZ = *D(p.Add(a, base.MemoryEA(m, v(u(eH)), 0, 8)))
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(eI)), 0, 8)))
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	h6 = *D(p.Add(a, base.MemoryEA(m, v(u(eJ)), 0, 8)))
	if base.F64_lt(bk, h6) != 0 {
		goto aH
	}
	bQ = 0
	if base.F64_lt(dZ, bk) == bQ {
		aC = bQ
		goto e
	}
	Fn40928(m, aa, aj)
	a = m.M
	eK = *I(p.Add(a, u(aa)))
	h7 = *D(p.Add(a, base.MemoryEA(m, v(u(eK)), 0, 8)))
	eL = *I(p.Add(a, u(ai)))
	h8 = *D(p.Add(a, base.MemoryEA(m, v(u(eL)), 0, 8)))
	if base.F64_lt(h7, h8) == 0 {
		aC = 1
		goto e
	}
	Fn40928(m, ai, aa)
	a = m.M
	aD = 1
s:
	bl = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	d0 = *D(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
	if base.F64_lt(bl, d0) != 0 {
		a5 = w
		a6 = aD
		goto aI
	}
	T = l + -64
aJ:
	if T == f {
		goto aK
	}
	ib = *D(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	if base.F64_lt(ib, d0) == 0 {
		T = T + -32
		goto aJ
	}
	H = T + 0
	eO = m.G0
	ha = *J(p.Add(a, u(f)))
	hb = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, u(f))) = hb
	bS = 8
	bT = f + bS
	hc = *J(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 8)))
	bU = T + bS
	hd = *J(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 8)))
	*J(p.Add(a, u(bT))) = hd
	*J(p.Add(a, u(H))) = ha
	*J(p.Add(a, u(bU))) = hc
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	*I(p.Add(a, v(u(f))+16)) = eP
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 20, 4)))
	*I(p.Add(a, v(u(f))+20)) = bX
	aE = eO - 32
	dz = 28
	eQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+dz)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aE+dz)), 0, 1))) = b(eQ)
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 24, 4))) = eR
	eS = *I(p.Add(a, v(u(H))+16))
	if bX == eS {
		goto aL
	}
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 4))) = eT
	dA = 28
	eU = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+dA)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+dA)), 0, 1))) = b(eU)
aL:
	*I(p.Add(a, v(u(H))+20)) = bW
	*I(p.Add(a, v(u(H))+16)) = bV
	if bV == bW {
		goto aM
	}
	eV = *I(p.Add(a, v(u(aE))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 24, 4))) = eV
	bY = 28
	eW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE+bY)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(T+bY)), 0, 1))) = b(eW)
aM:
	if aD != 0 {
		goto aN
	}
	bZ = 1
aO:
	a5 = H
	a6 = bZ
aI:
	aF = f + 32
	if u(aF) < u(a5) {
		goto aw
	}
	g = aF
	aJ = a6
	x = aB
	goto p
i:
	bP = 32
	o = o + bP
	a3 = a3 + bP
	goto L
N:
	if r == o {
		goto i
	}
	ey = m.G0
	g6 = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	g7 = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, u(o))) = g7
	bI = 8
	bJ = o + bI
	g8 = *J(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 8)))
	bK = r + bI
	g9 = *J(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 8)))
	*J(p.Add(a, u(bJ))) = g9
	*J(p.Add(a, u(r))) = g6
	*J(p.Add(a, u(bK))) = g8
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	*I(p.Add(a, v(u(o))+16)) = ez
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	*I(p.Add(a, v(u(o))+20)) = bN
	aA = ey - 32
	dx = 28
	eA = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+dx)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aA+dx)), 0, 1))) = b(eA)
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 24, 4))) = eB
	eC = *I(p.Add(a, v(u(r))+16))
	if bN == eC {
		goto aP
	}
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+24)), 0, 4))) = eD
	dy = 28
	eE = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+dy)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o+dy)), 0, 1))) = b(eE)
aP:
	*I(p.Add(a, v(u(r))+20)) = bM
	*I(p.Add(a, v(u(r))+16)) = bL
	if bL == bM {
		goto aQ
	}
	eF = *I(p.Add(a, v(u(aA))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4))) = eF
	bO = 28
	eG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA+bO)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+bO)), 0, 1))) = b(eG)
aQ:
	goto i
O:
	bG = ah
	goto P
Q:
	bH = l
	goto R
e:
	aD = aC
	goto s
aH:
	if base.F64_lt(dZ, bk) != 0 {
		Fn40928(m, ai, aj)
		a = m.M
		aD = 1
		goto s
	}
	Fn40928(m, ai, aa)
	a = m.M
	bR = 1
	eM = *I(p.Add(a, u(aj)))
	h9 = *D(p.Add(a, base.MemoryEA(m, v(u(eM)), 0, 8)))
	eN = *I(p.Add(a, u(aa)))
	ia = *D(p.Add(a, base.MemoryEA(m, v(u(eN)), 0, 8)))
	if base.F64_lt(h9, ia) == 0 {
		aC = bR
		goto e
	}
	Fn40928(m, aa, aj)
	a = m.M
	aC = bR
	goto e
aK:
	b0 = f + 32
	ic = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	if base.F64_lt(bl, ic) != 0 {
		a8 = b0
		goto q
	}
	s = b0
aR:
	if s == w {
		goto a
	}
	id = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	if base.F64_lt(bl, id) == 0 {
		goto aS
	}
	eX = m.G0
	he = *J(p.Add(a, u(s)))
	hf = *J(p.Add(a, u(w)))
	*J(p.Add(a, u(s))) = hf
	b1 = s + 8
	hg = *J(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 8)))
	b2 = l + -24
	hh = *J(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 8)))
	*J(p.Add(a, u(b1))) = hh
	*J(p.Add(a, u(w))) = he
	*J(p.Add(a, u(b2))) = hg
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	*I(p.Add(a, v(u(s))+16)) = eY
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	*I(p.Add(a, v(u(s))+20)) = b5
	aG = eX - 32
	dB = 28
	eZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+dB)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aG+dB)), 0, 1))) = b(eZ)
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 24, 4))) = e0
	e1 = *I(p.Add(a, v(u(w))+16))
	if b5 == e1 {
		goto aT
	}
	e2 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s+24)), 0, 4))) = e2
	e3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+-4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s+28)), 0, 1))) = b(e3)
aT:
	*I(p.Add(a, v(u(w))+20)) = b4
	*I(p.Add(a, v(u(w))+16)) = b3
	if b3 == b4 {
		goto aU
	}
	e4 = *I(p.Add(a, v(u(aG))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4))) = e4
	e5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG+28)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l+-4)), 0, 1))) = b(e5)
aU:
	a8 = s + 32
	goto q
aN:
	bZ = 2
	goto aO
aS:
	s = s + 32
	goto aR
d:
	goto r
aE:
	if base.F64_lt(d1, bm) != 0 {
		Fn40928(m, ak, al)
		a = m.M
		goto r
	}
	Fn40928(m, ak, ab)
	a = m.M
	fb = *I(p.Add(a, u(al)))
	ii = *D(p.Add(a, base.MemoryEA(m, v(u(fb)), 0, 8)))
	fc = *I(p.Add(a, u(ab)))
	ij = *D(p.Add(a, base.MemoryEA(m, v(u(fc)), 0, 8)))
	if base.F64_lt(ii, ij) == 0 {
		goto d
	}
	Fn40928(m, ab, al)
	a = m.M
	goto d
aC:
	ce = z
	goto aD
at:
	if u(L) <= u(n) {
		f = L
		goto H
	}
	goto a
ak:
	aq = aF
aV:
	if aq == g {
		goto a
	}
	is = *D(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	it = *D(p.Add(a, base.MemoryEA(m, v(u(aq+-32)), 0, 8)))
	if base.F64_lt(is, it) == 0 {
		aq = aq + 32
		goto aV
	}
	goto o
am:
	cu = f
	goto an
ao:
	cv = g
	goto ap
m:
	dT = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = dT
	hY = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = hY
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = dT
	du = 24
	hZ = *J(p.Add(a, base.MemoryEA(m, v(u(l2+du)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = hZ
	eg = base.F64_add(ee, base.F64_mul(ef, d(0.5)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c+du)), 0, 8))) = eg
	dU = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = dU
	*J(p.Add(a, v(u(c))+16)) = dU
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = eg
	goto l
aW:
	iW = *D(p.Add(a, v(u(l2))+24))
	ed = *D(p.Add(a, v(u(l2))+8))
	ee = ed
	ef = base.F64_sub(iW, ed)
	goto m
b:
	goto aW
t:
	if bi == A {
		goto b
	}
	dm = bi
	dn = A
aX:
	ec = *D(p.Add(a, v(u(e))+8))
	Z = dm
aY:
	do = Z + 32
	iU = *D(p.Add(a, base.MemoryEA(m, v(u(Z+8)), 0, 8)))
	if base.F64_lt(ec, iU) == 0 {
		Z = do
		goto aY
	}
	P = Z + 0
	ag = dn
aZ:
	F = ag + -32
	iV = *D(p.Add(a, base.MemoryEA(m, v(u(ag+-24)), 0, 8)))
	if base.F64_lt(ec, iV) != 0 {
		ag = F
		goto aZ
	}
	if u(F) <= u(P) {
		goto u
	}
	gN = m.G0
	hU = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	hV = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, u(P))) = hV
	dp = Z + 8
	hW = *J(p.Add(a, base.MemoryEA(m, v(u(dp)), 0, 8)))
	dq = ag + -24
	hX = *J(p.Add(a, base.MemoryEA(m, v(u(dq)), 0, 8)))
	*J(p.Add(a, u(dp))) = hX
	*J(p.Add(a, u(F))) = hU
	*J(p.Add(a, u(dq))) = hW
	dr = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	gO = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	*I(p.Add(a, v(u(P))+16)) = gO
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 20, 4)))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	*I(p.Add(a, v(u(P))+20)) = dt
	aW = gN - 32
	dQ = 28
	gP = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z+dQ)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aW+dQ)), 0, 1))) = b(gP)
	gQ = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aW)), 24, 4))) = gQ
	gR = *I(p.Add(a, v(u(F))+16))
	if dt == gR {
		goto a0
	}
	gS = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z+24)), 0, 4))) = gS
	gT = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag+-4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Z+28)), 0, 1))) = b(gT)
a0:
	*I(p.Add(a, v(u(F))+20)) = ds
	*I(p.Add(a, v(u(F))+16)) = dr
	if dr == ds {
		goto a1
	}
	gU = *I(p.Add(a, v(u(aW))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4))) = gU
	gV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW+28)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ag+-4)), 0, 1))) = b(gV)
a1:
	dm = do
	dn = F
	goto aX
v:
	if h == y {
		bh = aU
		goto w
	}
	iO = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	iP = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if base.F64_lt(iO, iP) == 0 {
		bh = aU
		goto w
	}
	gD = m.G0
	hQ = *J(p.Add(a, u(h)))
	hR = *J(p.Add(a, u(y)))
	*J(p.Add(a, u(h))) = hR
	dd = 8
	de = h + dd
	hS = *J(p.Add(a, base.MemoryEA(m, v(u(de)), 0, 8)))
	df = y + dd
	hT = *J(p.Add(a, base.MemoryEA(m, v(u(df)), 0, 8)))
	*J(p.Add(a, u(de))) = hT
	*J(p.Add(a, u(y))) = hQ
	*J(p.Add(a, u(df))) = hS
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	gE = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	*I(p.Add(a, v(u(h))+16)) = gE
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	*I(p.Add(a, v(u(h))+20)) = di
	aV = gD - 32
	dO = 28
	gF = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+dO)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aV+dO)), 0, 1))) = b(gF)
	gG = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aV)), 24, 4))) = gG
	gH = *I(p.Add(a, v(u(y))+16))
	if di == gH {
		goto a2
	}
	gI = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+24)), 0, 4))) = gI
	dP = 28
	gJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+dP)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h+dP)), 0, 1))) = b(gJ)
a2:
	*I(p.Add(a, v(u(y))+20)) = dh
	*I(p.Add(a, v(u(y))+16)) = dg
	if dg == dh {
		goto a3
	}
	gK = *I(p.Add(a, v(u(aV))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4))) = gK
	dj = 28
	gL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV+dj)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y+dj)), 0, 1))) = b(gL)
a3:
	bh = aU + 1
w:
	if n == h {
		goto b
	}
	if bh != 0 {
		goto x
	}
	if u(n) < u(h) {
		goto a4
	}
	aw = h + 40
a5:
	if aw+-8 == k {
		goto b
	}
	iQ = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
	iR = *D(p.Add(a, base.MemoryEA(m, v(u(aw+-32)), 0, 8)))
	if base.F64_lt(iQ, iR) == 0 {
		aw = aw + 32
		goto a5
	}
x:
	gM = base.B2i32(u(n) < u(h))
	if u(n) < u(h) {
		goto a6
	}
	dk = h + 32
a7:
	if u(n) < u(h) {
		goto a8
	}
	dl = k
a9:
	cx = dk
	k = dl
	goto U
X:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = k + -32
	*I(p.Add(a, v(u(c))+56)) = e
	*I(p.Add(a, v(u(c))+16)) = e + 32
	au = c + 56
	ad = c + 16
	av = c + 108
	gw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	eb = *D(p.Add(a, base.MemoryEA(m, v(u(gw)), 8, 8)))
	gx = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bp = *D(p.Add(a, base.MemoryEA(m, v(u(gx)), 8, 8)))
	gy = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	iJ = *D(p.Add(a, base.MemoryEA(m, v(u(gy)), 8, 8)))
	if base.F64_lt(bp, iJ) != 0 {
		goto ba
	}
	if base.F64_lt(eb, bp) == 0 {
		goto f
	}
	Fn40928(m, ad, av)
	a = m.M
	gz = *I(p.Add(a, u(ad)))
	iK = *D(p.Add(a, base.MemoryEA(m, v(u(gz)), 8, 8)))
	gA = *I(p.Add(a, u(au)))
	iL = *D(p.Add(a, base.MemoryEA(m, v(u(gA)), 8, 8)))
	if base.F64_lt(iK, iL) == 0 {
		goto f
	}
	Fn40928(m, au, ad)
	a = m.M
y:
	goto b
W:
	iv = *D(p.Add(a, base.MemoryEA(m, v(u(k+-24)), 0, 8)))
	iw = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_lt(iv, iw) == 0 {
		goto b
	}
	R = k + -32
	fF = m.G0
	hw = *J(p.Add(a, u(e)))
	hx = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	*J(p.Add(a, u(e))) = hx
	cy = e + 8
	hy = *J(p.Add(a, base.MemoryEA(m, v(u(cy)), 0, 8)))
	cz = k + -24
	hz = *J(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 8)))
	*J(p.Add(a, u(cy))) = hz
	*J(p.Add(a, u(R))) = hw
	*J(p.Add(a, u(cz))) = hy
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	fG = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	*I(p.Add(a, v(u(e))+16)) = fG
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 20, 4)))
	*I(p.Add(a, v(u(e))+20)) = cC
	aL = fF - 32
	dG = 28
	fH = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+dG)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aL+dG)), 0, 1))) = b(fH)
	fI = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 24, 4))) = fI
	fJ = *I(p.Add(a, v(u(R))+16))
	if cC == fJ {
		goto bb
	}
	fK = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4))) = fK
	fL = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+-4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+28)), 0, 1))) = b(fL)
bb:
	*I(p.Add(a, v(u(R))+20)) = cB
	*I(p.Add(a, v(u(R))+16)) = cA
	if cA == cB {
		goto bc
	}
	fM = *I(p.Add(a, v(u(aL))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 24, 4))) = fM
	fN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL+28)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k+-4)), 0, 1))) = b(fN)
bc:
	goto b
Y:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = e
	aO = e + ba<<4&-32
	*I(p.Add(a, v(u(c))+100)) = aO
	ar = c + 104
	ac = c + 100
	as = c + 96
	fX = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	d8 = *D(p.Add(a, base.MemoryEA(m, v(u(fX)), 8, 8)))
	fY = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bn = *D(p.Add(a, base.MemoryEA(m, v(u(fY)), 8, 8)))
	fZ = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	iz = *D(p.Add(a, base.MemoryEA(m, v(u(fZ)), 8, 8)))
	if base.F64_lt(bn, iz) != 0 {
		goto bd
	}
	cP = 0
	if base.F64_lt(d8, bn) == cP {
		aP = cP
		goto g
	}
	Fn40928(m, ac, as)
	a = m.M
	f0 = *I(p.Add(a, u(ac)))
	iA = *D(p.Add(a, base.MemoryEA(m, v(u(f0)), 8, 8)))
	f1 = *I(p.Add(a, u(ar)))
	iB = *D(p.Add(a, base.MemoryEA(m, v(u(f1)), 8, 8)))
	if base.F64_lt(iA, iB) == 0 {
		aP = 1
		goto g
	}
	Fn40928(m, ar, ac)
	a = m.M
	aQ = 1
z:
	bo = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	d9 = *D(p.Add(a, base.MemoryEA(m, v(u(aO)), 8, 8)))
	if base.F64_lt(bo, d9) != 0 {
		bd = A
		be = aQ
		goto be
	}
	W = k + -64
bf:
	if W == e {
		goto bg
	}
	iE = *D(p.Add(a, base.MemoryEA(m, v(u(W+8)), 0, 8)))
	if base.F64_lt(iE, d9) == 0 {
		W = W + -32
		goto bf
	}
	N = W + 0
	f4 = m.G0
	hE = *J(p.Add(a, u(e)))
	hF = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	*J(p.Add(a, u(e))) = hF
	cR = 8
	cS = e + cR
	hG = *J(p.Add(a, base.MemoryEA(m, v(u(cS)), 0, 8)))
	cT = W + cR
	hH = *J(p.Add(a, base.MemoryEA(m, v(u(cT)), 0, 8)))
	*J(p.Add(a, u(cS))) = hH
	*J(p.Add(a, u(N))) = hE
	*J(p.Add(a, u(cT))) = hG
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	f5 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 4)))
	*I(p.Add(a, v(u(e))+16)) = f5
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	*I(p.Add(a, v(u(e))+20)) = cW
	aR = f4 - 32
	dJ = 28
	f6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+dJ)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aR+dJ)), 0, 1))) = b(f6)
	f7 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aR)), 24, 4))) = f7
	f8 = *I(p.Add(a, v(u(N))+16))
	if cW == f8 {
		goto bh
	}
	f9 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4))) = f9
	dK = 28
	ga = i(*B(p.Add(a, base.MemoryEA(m, v(u(W+dK)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+dK)), 0, 1))) = b(ga)
bh:
	*I(p.Add(a, v(u(N))+20)) = cV
	*I(p.Add(a, v(u(N))+16)) = cU
	if cU == cV {
		goto bi
	}
	gb = *I(p.Add(a, v(u(aR))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 24, 4))) = gb
	cX = 28
	gc = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR+cX)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(W+cX)), 0, 1))) = b(gc)
bi:
	if aQ != 0 {
		goto bj
	}
	cY = 1
bk:
	bd = N
	be = cY
be:
	bf = e + 32
	if u(bd) <= u(bf) {
		h = bf
		y = aO
		aU = be
		goto v
	}
	cZ = bf
	at = aO
	c0 = bd
	bg = be
bl:
	ea = *D(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 8)))
	X = cZ
bm:
	c1 = X + 32
	iF = *D(p.Add(a, base.MemoryEA(m, v(u(X+8)), 0, 8)))
	if base.F64_lt(iF, ea) != 0 {
		X = c1
		goto bm
	}
	O = X + 0
	af = c0
bn:
	E = af + -32
	iG = *D(p.Add(a, base.MemoryEA(m, v(u(af+-24)), 0, 8)))
	if base.F64_lt(iG, ea) == 0 {
		af = E
		goto bn
	}
	if u(E) <= u(O) {
		h = O
		y = at
		aU = bg
		goto v
	}
	gd = m.G0
	hI = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	hJ = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, u(O))) = hJ
	c2 = X + 8
	hK = *J(p.Add(a, base.MemoryEA(m, v(u(c2)), 0, 8)))
	c3 = af + -24
	hL = *J(p.Add(a, base.MemoryEA(m, v(u(c3)), 0, 8)))
	*J(p.Add(a, u(c2))) = hL
	*J(p.Add(a, u(E))) = hI
	*J(p.Add(a, u(c3))) = hK
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	ge = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	*I(p.Add(a, v(u(O))+16)) = ge
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	*I(p.Add(a, v(u(O))+20)) = c6
	aS = gd - 32
	dL = 28
	gf = i(*B(p.Add(a, base.MemoryEA(m, v(u(X+dL)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aS+dL)), 0, 1))) = b(gf)
	gg = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 24, 4))) = gg
	gh = *I(p.Add(a, v(u(E))+16))
	if c6 == gh {
		goto bo
	}
	gi = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(X+24)), 0, 4))) = gi
	gj = i(*B(p.Add(a, base.MemoryEA(m, v(u(af+-4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(X+28)), 0, 1))) = b(gj)
bo:
	*I(p.Add(a, v(u(E))+20)) = c5
	*I(p.Add(a, v(u(E))+16)) = c4
	if c4 == c5 {
		goto bp
	}
	gk = *I(p.Add(a, v(u(aS))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 4))) = gk
	gl = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS+28)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(af+-4)), 0, 1))) = b(gl)
bp:
	if O == at {
		goto bq
	}
	c7 = at
br:
	cZ = c1
	at = c7
	c0 = E
	bg = bg + 1
	goto bl
j:
	cO = 32
	q = q + cO
	bb = bb + cO
	goto Z
ab:
	if t == q {
		goto j
	}
	fO = m.G0
	hA = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	hB = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, u(q))) = hB
	cH = 8
	cI = q + cH
	hC = *J(p.Add(a, base.MemoryEA(m, v(u(cI)), 0, 8)))
	cJ = t + cH
	hD = *J(p.Add(a, base.MemoryEA(m, v(u(cJ)), 0, 8)))
	*J(p.Add(a, u(cI))) = hD
	*J(p.Add(a, u(t))) = hA
	*J(p.Add(a, u(cJ))) = hC
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	fP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	*I(p.Add(a, v(u(q))+16)) = fP
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	*I(p.Add(a, v(u(q))+20)) = cM
	aN = fO - 32
	dH = 28
	fQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+dH)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aN+dH)), 0, 1))) = b(fQ)
	fR = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aN)), 24, 4))) = fR
	fS = *I(p.Add(a, v(u(t))+16))
	if cM == fS {
		goto bs
	}
	fT = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+24)), 0, 4))) = fT
	dI = 28
	fU = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+dI)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q+dI)), 0, 1))) = b(fU)
bs:
	*I(p.Add(a, v(u(t))+20)) = cL
	*I(p.Add(a, v(u(t))+16)) = cK
	if cK == cL {
		goto bt
	}
	fV = *I(p.Add(a, v(u(aN))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4))) = fV
	cN = 28
	fW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN+cN)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t+cN)), 0, 1))) = b(fW)
bt:
	goto j
ac:
	cF = cD
	goto ad
ae:
	cG = k
	goto af
g:
	aQ = aP
	goto z
bd:
	if base.F64_lt(d8, bn) != 0 {
		Fn40928(m, ar, as)
		a = m.M
		aQ = 1
		goto z
	}
	Fn40928(m, ar, ac)
	a = m.M
	cQ = 1
	f2 = *I(p.Add(a, u(as)))
	iC = *D(p.Add(a, base.MemoryEA(m, v(u(f2)), 8, 8)))
	f3 = *I(p.Add(a, u(ac)))
	iD = *D(p.Add(a, base.MemoryEA(m, v(u(f3)), 8, 8)))
	if base.F64_lt(iC, iD) == 0 {
		aP = cQ
		goto g
	}
	Fn40928(m, ac, as)
	a = m.M
	aP = cQ
	goto g
bg:
	iH = *D(p.Add(a, base.MemoryEA(m, v(u(k+-24)), 0, 8)))
	if base.F64_lt(bo, iH) == 0 {
		goto bu
	}
	bi = e + 32
	goto t
bj:
	cY = 2
	goto bk
bq:
	c7 = E
	goto br
bu:
	S = e + 64
bv:
	Y = S + -32
	if Y == A {
		goto b
	}
	iI = *D(p.Add(a, base.MemoryEA(m, v(u(S+-24)), 0, 8)))
	if base.F64_lt(bo, iI) == 0 {
		goto bw
	}
	gm = m.G0
	hM = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	hN = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, u(Y))) = hN
	dM = -24
	c8 = S + dM
	hO = *J(p.Add(a, base.MemoryEA(m, v(u(c8)), 0, 8)))
	c9 = k + dM
	hP = *J(p.Add(a, base.MemoryEA(m, v(u(c9)), 0, 8)))
	*J(p.Add(a, u(c8))) = hP
	*J(p.Add(a, u(A))) = hM
	*J(p.Add(a, u(c9))) = hO
	da = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 16, 4)))
	gn = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	*I(p.Add(a, v(u(Y))+16)) = gn
	db = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 20, 4)))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	*I(p.Add(a, v(u(Y))+20)) = dc
	aT = gm - 32
	gp = i(*B(p.Add(a, base.MemoryEA(m, v(u(S+-4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aT+28)), 0, 1))) = b(gp)
	gq = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aT)), 24, 4))) = gq
	gr = *I(p.Add(a, v(u(A))+16))
	if dc == gr {
		goto bx
	}
	gs = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(S+-8)), 0, 4))) = gs
	dN = -4
	gt = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+dN)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(S+dN)), 0, 1))) = b(gt)
bx:
	*I(p.Add(a, v(u(A))+20)) = db
	*I(p.Add(a, v(u(A))+16)) = da
	if da == db {
		goto by
	}
	gu = *I(p.Add(a, v(u(aT))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4))) = gu
	gv = i(*B(p.Add(a, base.MemoryEA(m, v(u(aT+28)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k+-4)), 0, 1))) = b(gv)
by:
	bi = S
	goto t
bw:
	S = S + 32
	goto bv
f:
	goto y
ba:
	if base.F64_lt(eb, bp) != 0 {
		Fn40928(m, au, av)
		a = m.M
		goto y
	}
	Fn40928(m, au, ad)
	a = m.M
	gB = *I(p.Add(a, u(av)))
	iM = *D(p.Add(a, base.MemoryEA(m, v(u(gB)), 8, 8)))
	gC = *I(p.Add(a, u(ad)))
	iN = *D(p.Add(a, base.MemoryEA(m, v(u(gC)), 8, 8)))
	if base.F64_lt(iM, iN) == 0 {
		goto f
	}
	Fn40928(m, ad, av)
	a = m.M
	goto f
a4:
	ax = e + 40
bz:
	if ax+-8 == h {
		goto b
	}
	iS = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
	iT = *D(p.Add(a, base.MemoryEA(m, v(u(ax+-32)), 0, 8)))
	if base.F64_lt(iS, iT) == 0 {
		ax = ax + 32
		goto bz
	}
	goto x
a6:
	dk = e
	goto a7
a8:
	dl = h
	goto a9
u:
	if u(P) <= u(n) {
		e = P
		goto V
	}
	goto b
	goto u
}
func Fn46126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, k, A, h, V, W, X, dl, dm, bE, Y, dn, do, bF, dp i
	var dq, dr, ds, dt, du, Z, bG, B, aa, ab, ac, ad, ae, bH, af, dv i
	var dw, bI, ag, dx, dy, bJ, dz, dA, C, D, ah, dB, ai, dC, dD, bK i
	var aj, dE, dF, bL, bM, dG, dH, bN, bO, bP, ak, al, E, am, an, ao i
	var ap, aq, dI, dJ, bQ, ar, dK, dL, bR, dM, dN, F, l, dO, as, dP i
	var dQ, bS, at, dR, dS, bT, dT, dU, bU, bV, au, n, bW, bX, av, bY i
	var r, bZ, aw, ax, dV, dW, b0, ay, dX, dY, b1, b2, dZ, b3, b4, az i
	var b5, aA, aB, aC, d0, d1, b6, aD, d2, d3, b7, d4, d5, G, H, aE i
	var aF, aG, b8, aH, d6, b9, ca, aI, cb, s, cc, aJ, aK, d7, d8, cd i
	var aL, d9, ea, ce, cf, eb, cg, ch, aM, ci, aN, aO, ec, ed, cj, ee i
	var ef, ck, eg, eh, cl, t, cm, aP, aQ, cn, co, cp, cq, cr, aR, cs i
	var aS, aT, ei, ej, ct, cu, aU, ek, el, cv, cw, em, cx, cy, f, aV i
	var en, J, eo, cz, cA, aW, cB, cC, aX, ep, eq, cD, aY, er, es, cE i
	var et, eu, K, cF, aZ, a0, a1, L, a2, ev, a3, cG, cH, a4, ew, ex i
	var cI, ey, ez, cJ, eA, eB, cK, a5, j, eC, cL, eD, cM, eE, eF, eG i
	var eH, eI, w, cN, a6, a7, eJ, eK, cO, a8, eL, eM, cP, eN, eO, a9 i
	var d, eP, eQ, cQ, ba, eR, eS, cR, eT, eU, o, bb, eV, eW, cS, bc i
	var eX, eY, cT, eZ, e0, cU, bd, e1, e2, cV, be, bf, e3, e4, cW, e5 i
	var e6, q, cX, bg, e7, e8, cY, bh, bi, e9, fa, cZ, fb, fc, bj, N i
	var O, fd, fe, c0, bk, ff, fg, c1, x, bl, fh, fi, c2, fj, fk, c3 i
	var bm, fl, fm, c4, P, bn, fn, fo, c5, fp, fq, bo, bp, fr, e, bq i
	var c6, br, fs, ft, c7, fu, fv, c8, bs, fw, fx, y, Q, bt, bu, bv i
	var fy, fz, c9, fA, fB, da, fC, fD, db, bw, bx, by, fE, fF, dc, fG i
	var fH, dd, fI, fJ, z, R, S, fK, fL, bz, bA, T, bB, fM, fN, de i
	var fO, fP, df, fQ, fR, dg, bC, U, bD, fS, fT, dh, fU, fV, di, fW i
	var fX, g, fY, dj, fZ, dk, f0, f1, f2, f3 i
	b = l0
	c = l1
	k = l2
	A = l3
c:
	h = (c - b) >> 2
	switch h {
	case 0, 1:
		goto b
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	default:
	}
	if 23 < h {
		goto n
	}
	Z = b + 4
	bG = base.B2i32(b == c) | base.B2i32(Z == c)
	if A&1 == 0 {
		goto o
	}
	if bG != 0 {
		goto b
	}
	aa = Z
	ac = b
	ae = 0
	B = aa
	ab = ac
	ad = ae
p:
	bH = 0
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	if af == bH {
		bI = bH
		goto q
	}
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(dv+-164)), 0, 4)))
	bI = af + dw
q:
	ag = *I(p.Add(a, u(ab)))
	if ag != 0 {
		goto r
	}
	bJ = 0
s:
	dz = Fn46286(m, bI, bJ)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if dz == 0 {
		goto t
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	D = ad
u:
	ah = b + D
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ah+4)), 0, 4))) = dB
	if D != 0 {
		goto v
	}
	bN = b
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 4))) = C
t:
	bO = 4
	bP = B + bO
	if bP != c {
		aa = bP
		ac = B
		ae = ad + bO
		B = aa
		ab = ac
		ad = ae
		goto p
	}
b:
	return
k:
	Fn46289(m, b, b+4, c+-4)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto b
m:
	Fn46288(m, b, b+4, b+8, b+12, c+-4)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	return
l:
	Fn46287(m, b, b+4, b+8, c+-4)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	return
j:
	V = 0
	W = c + -4
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if X == V {
		bE = V
		goto x
	}
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(dl+-164)), 0, 4)))
	bE = X + dm
x:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if Y == 0 {
		bF = V
		goto y
	}
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(dn+-164)), 0, 4)))
	bF = Y + do
y:
	dp = Fn46286(m, bE, bF)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp == 0 {
		goto b
	}
	dr = *I(p.Add(a, u(b)))
	ds = *I(p.Add(a, u(W)))
	*I(p.Add(a, u(b))) = ds
	*I(p.Add(a, u(W))) = dr
	return
a:
	return
n:
	if k != 0 {
		goto z
	}
	if b == c {
		goto b
	}
	au = i(u(h+-2) >> 1)
	n = au
A:
	if au < n {
		goto f
	}
	bW = 1
	bX = n << (uint(bW) % 32)
	av = bX | bW
	bY = 2
	r = b + av<<(uint(bY)%32)
	bZ = bX + bY
	if h <= bZ {
		az = r
		b5 = av
		goto B
	}
	aw = 0
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if ax == aw {
		b0 = aw
		goto C
	}
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(dV+-164)), 0, 4)))
	b0 = ax + dW
C:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if ay == 0 {
		b1 = aw
		goto D
	}
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(dX+-164)), 0, 4)))
	b1 = ay + dY
D:
	b2 = Fn46286(m, b0, b1)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if b2 != 0 {
		goto E
	}
	b3 = av
F:
	if b2 != 0 {
		goto G
	}
	b4 = r
H:
	az = b4
	b5 = b3
B:
	aA = b + n<<2
	aB = 0
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	if aC == aB {
		b6 = aB
		goto I
	}
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(d0+-164)), 0, 4)))
	b6 = aC + d1
I:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	if aD == 0 {
		b7 = aB
		goto J
	}
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(d2+-164)), 0, 4)))
	b7 = aD + d3
J:
	d4 = Fn46286(m, b6, b7)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if d4 != 0 {
		goto f
	}
	G = *I(p.Add(a, u(aA)))
	aE = az
	aG = b5
	aH = aA
	H = aE
	aF = aG
	b8 = aH
K:
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 4))) = d6
	if au < aF {
		goto L
	}
	b9 = 1
	ca = aF << (uint(b9) % 32)
	aI = ca | b9
	cb = 2
	s = b + aI<<(uint(cb)%32)
	cc = ca + cb
	if h <= cc {
		aM = s
		ci = aI
		goto M
	}
	aJ = 0
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if aK == aJ {
		cd = aJ
		goto N
	}
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(d7+-164)), 0, 4)))
	cd = aK + d8
N:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if aL == 0 {
		ce = aJ
		goto O
	}
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(d9+-164)), 0, 4)))
	ce = aL + ea
O:
	cf = Fn46286(m, cd, ce)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if cf != 0 {
		goto P
	}
	cg = aI
Q:
	if cf != 0 {
		goto R
	}
	ch = s
S:
	aM = ch
	ci = cg
M:
	aN = 0
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	if aO == aN {
		cj = aN
		goto T
	}
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(ec+-164)), 0, 4)))
	cj = aO + ed
T:
	if G == 0 {
		ck = aN
		goto U
	}
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(ee+-164)), 0, 4)))
	ck = G + ef
U:
	eg = Fn46286(m, cj, ck)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg == 0 {
		aE = aM
		aG = ci
		aH = H
		H = aE
		aF = aG
		b8 = aH
		goto K
	}
L:
	*I(p.Add(a, u(H))) = G
f:
	if n != 0 {
		n = n + -1
		goto A
	}
	cl = c
	t = h
V:
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aP = b
	aQ = 0
W:
	cn = 1
	co = aQ << (uint(cn) % 32)
	cp = co | cn
	cq = 2
	cr = aP + aQ<<(uint(cq)%32)
	aR = cr + 4
	cs = co + cq
	if cs < t {
		goto X
	}
	f = aR
	aV = cp
Y:
	en = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4))) = en
	if aV <= i(u(t+-2)>>1) {
		aP = f
		aQ = aV
		goto W
	}
	J = cl + -4
	if f != J {
		goto Z
	}
	*I(p.Add(a, u(f))) = cm
d:
	if 2 < t {
		cl = J
		t = t + -1
		goto V
	}
	goto b
o:
	if bG != 0 {
		goto b
	}
	al = b
	am = Z
	ao = b + -4
	ak = al
	E = am
	an = ao
aa:
	ap = 0
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	if aq == ap {
		bQ = ap
		goto ab
	}
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(dI+-164)), 0, 4)))
	bQ = aq + dJ
ab:
	ar = *I(p.Add(a, u(ak)))
	if ar == 0 {
		bR = ap
		goto ac
	}
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(dK+-164)), 0, 4)))
	bR = ar + dL
ac:
	dM = Fn46286(m, bQ, bR)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if dM == 0 {
		goto ad
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	l = an
ae:
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4))) = dO
	as = 0
	if F == as {
		bS = as
		goto af
	}
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(dP+-164)), 0, 4)))
	bS = F + dQ
af:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if at == 0 {
		bT = as
		goto ag
	}
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(dR+-164)), 0, 4)))
	bT = at + dS
ag:
	dT = Fn46286(m, bS, bT)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT != 0 {
		l = l + -4
		goto ae
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4))) = F
ad:
	bU = 4
	bV = E + bU
	if bV != c {
		al = E
		am = bV
		ao = an + bU
		ak = al
		E = am
		an = ao
		goto aa
	}
	goto b
r:
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(dx+-164)), 0, 4)))
	bJ = ag + dy
	goto s
ah:
	bN = b + bM + 4
	goto w
v:
	ai = 0
	if C == ai {
		bK = ai
		goto ai
	}
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(dC+-164)), 0, 4)))
	bK = C + dD
ai:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ah+-4)), 0, 4)))
	if aj == 0 {
		bL = ai
		goto aj
	}
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(dE+-164)), 0, 4)))
	bL = aj + dF
aj:
	bM = D + -4
	dG = Fn46286(m, bK, bL)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if dG != 0 {
		D = bM
		goto u
	}
	goto ah
z:
	cK = -4
	a5 = c + cK
	j = b + h<<1&cK
	if u(h) < 129 {
		goto ak
	}
	Fn46289(m, b, j, a5)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	cL = j + -4
	Fn46289(m, b+4, cL, c+-8)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	cM = j + 4
	Fn46289(m, b+8, cM, c+-12)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	Fn46289(m, cL, j, cM)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	*I(p.Add(a, u(b))) = eH
	*I(p.Add(a, u(j))) = eG
al:
	w = k + -1
	cN = A & 1
	if cN != 0 {
		goto g
	}
	a6 = 0
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	if a7 == a6 {
		cO = a6
		goto am
	}
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	eK = *I(p.Add(a, base.MemoryEA(m, v(u(eJ+-164)), 0, 4)))
	cO = a7 + eK
am:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if a8 == 0 {
		cP = a6
		goto an
	}
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(eL+-164)), 0, 4)))
	cP = a8 + eM
an:
	eN = Fn46286(m, cO, cP)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN != 0 {
		goto g
	}
	a9 = 0
	d = *I(p.Add(a, u(b)))
	if d == a9 {
		cQ = a9
		goto ao
	}
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(eP+-164)), 0, 4)))
	cQ = d + eQ
ao:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	if ba == 0 {
		cR = a9
		goto ap
	}
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(eR+-164)), 0, 4)))
	cR = ba + eS
ap:
	eT = Fn46286(m, cQ, cR)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if eT != 0 {
		goto aq
	}
	o = b + 4
ar:
	if u(c) <= u(o) {
		q = o
		goto h
	}
	bb = 0
	if d == bb {
		cS = bb
		goto as
	}
	eV = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	eW = *I(p.Add(a, base.MemoryEA(m, v(u(eV+-164)), 0, 4)))
	cS = d + eW
as:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if bc == 0 {
		cT = bb
		goto at
	}
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(eX+-164)), 0, 4)))
	cT = bc + eY
at:
	eZ = Fn46286(m, cS, cT)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if eZ == 0 {
		o = o + 4
		goto ar
	}
	q = o
h:
	if u(c) <= u(q) {
		bj = c
		goto au
	}
	cX = c
av:
	bg = 0
	if d == bg {
		cY = bg
		goto aw
	}
	e7 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(e7+-164)), 0, 4)))
	cY = d + e8
aw:
	bh = cX + -4
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	if bi == 0 {
		cZ = bg
		goto ax
	}
	e9 = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(e9+-164)), 0, 4)))
	cZ = bi + fa
ax:
	fb = Fn46286(m, cY, cZ)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	if fb != 0 {
		cX = bh
		goto av
	}
	bj = bh
au:
	if u(bj) <= u(q) {
		bo = q
		goto ay
	}
	N = q
	O = bj
az:
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, u(N))) = fe
	*I(p.Add(a, u(O))) = fd
	c0 = N
aA:
	bk = 0
	if d == bk {
		c1 = bk
		goto aB
	}
	ff = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	fg = *I(p.Add(a, base.MemoryEA(m, v(u(ff+-164)), 0, 4)))
	c1 = d + fg
aB:
	x = c0 + 4
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if bl == 0 {
		c2 = bk
		goto aC
	}
	fh = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(fh+-164)), 0, 4)))
	c2 = bl + fi
aC:
	fj = Fn46286(m, c1, c2)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	if fj == 0 {
		c0 = x
		goto aA
	}
	c3 = O
aD:
	bm = 0
	if d == bm {
		c4 = bm
		goto aE
	}
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	fm = *I(p.Add(a, base.MemoryEA(m, v(u(fl+-164)), 0, 4)))
	c4 = d + fm
aE:
	P = c3 + -4
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if bn == 0 {
		c5 = bm
		goto aF
	}
	fn = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	fo = *I(p.Add(a, base.MemoryEA(m, v(u(fn+-164)), 0, 4)))
	c5 = bn + fo
aF:
	fp = Fn46286(m, c4, c5)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	if fp != 0 {
		c3 = P
		goto aD
	}
	if u(x) < u(P) {
		N = x
		O = P
		goto az
	}
	bo = x
ay:
	bp = bo + -4
	if b == bp {
		goto aG
	}
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	*I(p.Add(a, u(b))) = fr
aG:
	*I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4))) = d
	b = bo
	k = w
	A = 0
	goto c
E:
	b3 = bZ
	goto F
G:
	b4 = r + 4
	goto H
P:
	cg = cc
	goto Q
R:
	ch = s + 4
	goto S
X:
	aS = 0
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	if aT == aS {
		ct = aS
		goto aH
	}
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(ei+-164)), 0, 4)))
	ct = aT + ej
aH:
	cu = cr + 8
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 4)))
	if aU == 0 {
		cv = aS
		goto aI
	}
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(ek+-164)), 0, 4)))
	cv = aU + el
aI:
	cw = Fn46286(m, ct, cv)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if cw != 0 {
		goto aJ
	}
	cx = cp
aK:
	if cw != 0 {
		goto aL
	}
	cy = aR
aM:
	f = cy
	aV = cx
	goto Y
aJ:
	cx = cs
	goto aK
aL:
	cy = cu
	goto aM
Z:
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	*I(p.Add(a, u(f))) = eo
	*I(p.Add(a, u(J))) = cm
	cz = 2
	cA = (f - b + 4) >> (uint(cz) % 32)
	if cA < cz {
		goto d
	}
	aW = 0
	cB = i(u(cA+-2) >> 1)
	cC = b + cB<<2
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 0, 4)))
	if aX == aW {
		cD = aW
		goto aN
	}
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(ep+-164)), 0, 4)))
	cD = aX + eq
aN:
	aY = *I(p.Add(a, u(f)))
	if aY == 0 {
		cE = aW
		goto aO
	}
	er = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	es = *I(p.Add(a, base.MemoryEA(m, v(u(er+-164)), 0, 4)))
	cE = aY + es
aO:
	et = Fn46286(m, cD, cE)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if et == 0 {
		goto d
	}
	K = *I(p.Add(a, u(f)))
	aZ = f
	a1 = cB
	a2 = cC
	cF = aZ
	a0 = a1
	L = a2
aP:
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cF)), 0, 4))) = ev
	if a0 == 0 {
		goto aQ
	}
	a3 = 0
	cG = i(u(a0+-1) >> 1)
	cH = b + cG<<2
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 4)))
	if a4 == a3 {
		cI = a3
		goto aR
	}
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(ew+-164)), 0, 4)))
	cI = a4 + ex
aR:
	if K == 0 {
		cJ = a3
		goto aS
	}
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(ey+-164)), 0, 4)))
	cJ = K + ez
aS:
	eA = Fn46286(m, cI, cJ)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if eA != 0 {
		aZ = L
		a1 = cG
		a2 = cH
		cF = aZ
		a0 = a1
		L = a2
		goto aP
	}
aQ:
	*I(p.Add(a, u(L))) = K
	goto d
ak:
	Fn46289(m, j, b, a5)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto al
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	bq = 0
aT:
	c6 = 0
	br = *I(p.Add(a, base.MemoryEA(m, v(u(b+bq+4)), 0, 4)))
	if br == c6 {
		c7 = c6
		goto aU
	}
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4)))
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(fs+-164)), 0, 4)))
	c7 = br + ft
aU:
	if e != 0 {
		goto aV
	}
	c8 = 0
aW:
	bs = bq + 4
	fw = Fn46286(m, c7, c8)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	if fw != 0 {
		bq = bs
		goto aT
	}
	y = b + bs
	if bs != 4 {
		goto aX
	}
	Q = c
aY:
	if u(Q) <= u(y) {
		z = Q
		goto i
	}
	bt = 0
	bu = Q + -4
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	if bv == bt {
		c9 = bt
		goto aZ
	}
	fy = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4)))
	fz = *I(p.Add(a, base.MemoryEA(m, v(u(fy+-164)), 0, 4)))
	c9 = bv + fz
aZ:
	if e == 0 {
		da = bt
		goto a0
	}
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	fB = *I(p.Add(a, base.MemoryEA(m, v(u(fA+-164)), 0, 4)))
	da = e + fB
a0:
	fC = Fn46286(m, c9, da)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	if fC == 0 {
		Q = bu
		goto aY
	}
	z = bu
i:
	if u(y) < u(z) {
		goto a1
	}
	g = y + -4
a2:
	if b == g {
		goto a3
	}
	fY = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, u(b))) = fY
a3:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = e
	if u(y) < u(z) {
		goto e
	}
	dj = Fn46290(m, b, g)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	dk = g + 4
	f0 = Fn46290(m, dk, c)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if f0 == 0 {
		goto a4
	}
	if dj == 0 {
		c = g
		k = w
		goto c
	}
	goto b
aq:
	cU = b
a5:
	bd = 0
	if d == bd {
		cV = bd
		goto a6
	}
	e1 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e2 = *I(p.Add(a, base.MemoryEA(m, v(u(e1+-164)), 0, 4)))
	cV = d + e2
a6:
	be = cU + 4
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	if bf == 0 {
		cW = bd
		goto a7
	}
	e3 = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	e4 = *I(p.Add(a, base.MemoryEA(m, v(u(e3+-164)), 0, 4)))
	cW = bf + e4
a7:
	e5 = Fn46286(m, cV, cW)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if e5 == 0 {
		cU = be
		goto a5
	}
	q = be
	goto h
aV:
	fu = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(fu+-164)), 0, 4)))
	c8 = e + fv
	goto aW
aX:
	db = c
a8:
	bw = 0
	bx = db + -4
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4)))
	if by == bw {
		dc = bw
		goto a9
	}
	fE = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4)))
	fF = *I(p.Add(a, base.MemoryEA(m, v(u(fE+-164)), 0, 4)))
	dc = by + fF
a9:
	if e == 0 {
		dd = bw
		goto ba
	}
	fG = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	fH = *I(p.Add(a, base.MemoryEA(m, v(u(fG+-164)), 0, 4)))
	dd = e + fH
ba:
	fI = Fn46286(m, dc, dd)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	if fI == 0 {
		db = bx
		goto a8
	}
	z = bx
	goto i
a1:
	R = y
	S = z
bb:
	fK = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	fL = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, u(R))) = fL
	*I(p.Add(a, u(S))) = fK
	bz = R
bc:
	bA = 0
	T = bz + 4
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if bB == bA {
		de = bA
		goto bd
	}
	fM = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	fN = *I(p.Add(a, base.MemoryEA(m, v(u(fM+-164)), 0, 4)))
	de = bB + fN
bd:
	if e == 0 {
		df = bA
		goto be
	}
	fO = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	fP = *I(p.Add(a, base.MemoryEA(m, v(u(fO+-164)), 0, 4)))
	df = e + fP
be:
	fQ = Fn46286(m, de, df)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	if fQ != 0 {
		bz = T
		goto bc
	}
	dg = S
bf:
	bC = 0
	U = dg + -4
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if bD == bC {
		dh = bC
		goto bg
	}
	fS = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 4)))
	fT = *I(p.Add(a, base.MemoryEA(m, v(u(fS+-164)), 0, 4)))
	dh = bD + fT
bg:
	if e == 0 {
		di = bC
		goto bh
	}
	fU = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	fV = *I(p.Add(a, base.MemoryEA(m, v(u(fU+-164)), 0, 4)))
	di = e + fV
bh:
	fW = Fn46286(m, dh, di)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	if fW == 0 {
		dg = U
		goto bf
	}
	if u(T) < u(U) {
		R = T
		S = U
		goto bb
	}
	g = bz + 0
	goto a2
e:
	Fn46126(m, b, g, w, cN)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	b = g + 4
	k = w
	A = 0
	goto c
a4:
	if dj != 0 {
		b = dk
		k = w
		goto c
	}
	goto e
	goto e
}
func Fn53005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var br, b, ak, al, bs, bt, am, bu, an, ao, c, ap, bv, bw, aq, ar i
	var as, bx, at, R, by, bz, bA, au, bB, bC, bD, bE, bF, bG, bH, bI i
	var av, aw, bJ, bK, o, bL, bM, ax, bN, ay, az, bO, aA, aB, bP, bQ i
	var aC, bR, bS, bT, bU, bV, s, bW, bX, t, aD, aE, S, bY, aF, aG i
	var w, aH, bZ, b0, b1, b2, b3, x, y, z, aI, T, aJ, aK, b4, b5 i
	var b6, aL, b7, b8, b9, ca, cb, cc, A, cd, ce, g, cf, C, aM, W i
	var aN, cg, ch, h, ci, aO, cj, ck, cl, cm, aP, q, r, aQ, cn, co i
	var X, cp, aR, E, aS, Y, aT, aU, cq, cr, cs, ct, cu, cv, cw, cx i
	var cy, aV, aW, aX, cz, Z, aY, cA, cB, cC, aZ, cD, cE, cF, cG, cH i
	var cI, cJ, G, cK, e, a0, K, aa, a1, ab, a2, cL, cM, cN, cO, cP i
	var cQ, cR, ac, a3, a4, a5, ad, ae, cS, a6, cT, L, a7, af, a8, a9 i
	var cU, ba, cV, cW, cX, cY, ag, ah, cZ, c0, c1, c2, bb, c3, c4, bc i
	var ai, bd, be, c5, N, bf, aj, bg, bh, bi, c6, c7, c8, c9, l, da i
	var db, dc, dd, de, df, dg, dh, di, O, dj, dk, dl, dm, dn, do, dp i
	var dq, dr, ds, dt, du, dv, bj, dw, dx i
	var dy, dz, dA, dB, dC, P, n, bk, bl, dD, dE, dF, dG, dH, bm, dI j
	var bn j
	var bo, bp, bq, Q d
	var dJ, dK f
	_, _, _, _, _, _ = b5, cs, cB, cV, c7, do
	br = m.G0
	b = br - 432
	m.G0 = b
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if ak == 0 {
		goto v
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 44, 4)))
	if al != 0 {
		am = al
		goto w
	}
v:
	bs = m.G1
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs+384)), 0, 4)))
	am = bt
w:
	Fn52817(m, l0, am)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 216, 4))) = 867859
	c = *I(p.Add(a, v(u(an))+4))
	ap = l1 & 4
	if ap == 0 {
		goto x
	}
	if l2 != 0 {
		goto y
	}
	bv = 0
	bw = i(*B(p.Add(a, base.MemoryEA(m, 0, 14853684, 1))))
	if bw&1 == bv {
		goto z
	}
y:
	*I(p.Add(a, v(u(ao))+216)) = 166565
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 4)))
	if aq&2 == 0 {
		goto A
	}
	if l2 != 0 {
		goto B
	}
	ar = 3
C:
	R = ar
e:
	by = Fn55778(m, c, R, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *I(p.Add(a, v(u(l0))+504))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 12, 4)))
	if by != 10 {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 216, 4))) = 867859
z:
	dy = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c, i(376), 8)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 416, 8))) = dy
	dz = *J(p.Add(a, base.MemoryEA(m, v(u(b+416)), 0, 8)))
	dA = base.I64_div_s(dz, j(1000000))
	*U(p.Add(a, v(u(l0))+132)) = u(dA)
x:
	if l1&16 == 0 {
		goto f
	}
	if l1&2 != 0 {
		goto E
	}
	Fn53886(m, c, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 1))))
	if bC&1 != 0 {
		goto F
	}
G:
	Fn58989(m, 460106, 518332, 17529)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	Fn58989(m, 0, 518332, 17281)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = b + 432
	return bj
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 216, 4))) = 9359917
	bj = 168
	goto h
A:
	if aq&4 != 0 {
		R = 1
		goto e
	}
	if l2 != 0 {
		goto H
	}
	as = 3
I:
	bx = i(*B(p.Add(a, base.MemoryEA(m, 0, 14870612, 1))))
	if bx != 0 {
		goto J
	}
	at = 1
K:
	R = at
	goto e
B:
	ar = 0
	goto C
H:
	as = 0
	goto I
J:
	at = as
	goto K
f:
	bT = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(108), 4)))))
	bU = *I(p.Add(a, v(u(l0))+8))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 372, 4)))
	bW = *I(p.Add(a, v(u(l0))+504))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 16, 4)))
	t = bT + bX<<30>>31
	if u(t) <= u(s) {
		x = t
		y = s
		goto i
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	if aD == 0 {
		w = t
		goto L
	}
	aE = t
	S = aD
M:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 44, 4)))
	aF = bY<<7>>31 + aE
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 348, 4)))
	if aG != 0 {
		aE = aF
		S = aG
		goto M
	}
	w = aF
L:
	if u(w) <= u(s) {
		x = w
		y = s
		goto i
	}
	aH = 0
	bZ = Fn56190(m, c, aH, aH)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *I(p.Add(a, v(u(l0))+8))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 372, 4)))
	x = w - base.B2i32(bZ == 1)
	y = b3
i:
	if y == x {
		goto N
	}
	z = 50
O:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[15]))), 0, 1))))
	if aI == 47 {
		goto j
	}
	if aI == 92 {
		goto j
	}
	T = -1
	aJ = z + T
	if aJ != T {
		z = aJ
		goto O
	}
	aK = T
P:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+408)), 0, 4))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(b+404)), 0, 4))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(b+400)), 0, 4))) = b4
	*J(p.Add(a, base.MemoryEA(m, v(u(b+392)), 0, 8))) = 11050
	*I(p.Add(a, base.MemoryEA(m, v(u(b+384)), 0, 4))) = 1048576
	*I(p.Add(a, base.MemoryEA(m, v(u(b+380)), 0, 4))) = aK + 518333
	*I(p.Add(a, base.MemoryEA(m, v(u(b+376)), 0, 4))) = 64
	*J(p.Add(a, base.MemoryEA(m, v(u(b+368)), 0, 8))) = 17622
	*I(p.Add(a, base.MemoryEA(m, v(u(b+360)), 0, 4))) = 128
	*I(p.Add(a, base.MemoryEA(m, v(u(b+356)), 0, 4))) = 11149128
	*I(p.Add(a, base.MemoryEA(m, v(u(b+352)), 0, 4))) = 512
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 8))) = 1
	*I(p.Add(a, v(u(b))+336)) = 65536
	b5 = Fn16056(m, 1, b+336)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
N:
	aL = l1 & 2
	if aL != 0 {
		goto Q
	}
	Fn53886(m, c, 1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
Q:
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 1))))
	if b8&1 == 0 {
		goto R
	}
	b9 = *I(p.Add(a, v(u(l0))+8))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 372, 4)))
	if cb == 0 {
		goto k
	}
	cc = *I(p.Add(a, v(u(c))+100))
	A = 0
S:
	cd = *I(p.Add(a, u(l0)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 640, 4)))
	g = m.T0[ce].(func(*base.Module, i, i) i)(m, l0, A)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if g != 0 {
		goto T
	}
	C = 50
U:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+i(k[15]))), 0, 1))))
	if aM == 47 {
		goto l
	}
	if aM == 92 {
		goto l
	}
	W = -1
	aN = C + W
	if aN != W {
		C = aN
		goto U
	}
	aY = W
V:
	cA = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+228)), 0, 4))) = 1259976
	*I(p.Add(a, base.MemoryEA(m, v(u(b+224)), 0, 4))) = cA
	*J(p.Add(a, base.MemoryEA(m, v(u(b+216)), 0, 8))) = 11051
	*I(p.Add(a, base.MemoryEA(m, v(u(b+208)), 0, 4))) = 1048576
	*I(p.Add(a, base.MemoryEA(m, v(u(b+204)), 0, 4))) = aY + 518333
	*I(p.Add(a, base.MemoryEA(m, v(u(b+200)), 0, 4))) = 64
	*J(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8))) = 17644
	*I(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 4))) = 128
	*I(p.Add(a, base.MemoryEA(m, v(u(b+180)), 0, 4))) = 11149128
	*I(p.Add(a, base.MemoryEA(m, v(u(b+176)), 0, 4))) = 512
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 8))) = 1
	*I(p.Add(a, v(u(b))+160)) = 65536
	cB = Fn16056(m, 1, b+160)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
k:
	if aL != 0 {
		goto W
	}
	Fn53889(m, c, 1)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
W:
	cH = 0
	cI = *I(p.Add(a, base.MemoryEA(m, 0, 18514680, 4)))
	if 3 < u(cI) {
		goto d
	}
	if l1&32 == 0 {
		goto X
	}
	cJ = *I(p.Add(a, v(u(l0))+504))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 12, 4)))
	if G == 0 {
		goto Y
	}
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 500, 4)))
	if cK != 91118598 {
		goto Z
	}
	e = *I(p.Add(a, v(u(G))+300))
	if e == 0 {
		goto aa
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if a0 == c {
		goto ab
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 100, 4)))
	if e == K {
		goto ac
	}
	aa = 0
	a1 = K
ad:
	ab = aa + 1
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 348, 4)))
	if e != a2 {
		aa = ab
		a1 = a2
		goto ad
	}
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 60, 4)))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 0, 4)))
	cN = i(*B(p.Add(a, base.MemoryEA(m, v(u(cM)), 8, 1))))
	if cN != 8 {
		l = ab
		goto b
	}
	if ab == 0 {
		goto m
	}
	l = aa + 0
b:
	*I(p.Add(a, v(u(l0))+268)) = l
X:
	if l1&64 == 0 {
		goto d
	}
	da = *I(p.Add(a, v(u(l0))+8))
	db = *I(p.Add(a, base.MemoryEA(m, v(u(da)), 172, 4)))
	if db == 0 {
		goto d
	}
	bm = Fn53009(m, c, 1)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if bm != 0 {
		bn = bm
		goto ae
	}
	dd = *I(p.Add(a, v(u(l0))+504))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 4, 4)))
	Fn53896(m, de)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	Fn52867(m, l0)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *I(p.Add(a, v(u(l0))+504))
	di = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(di)), 284, 4)))
	dj = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, O, i(0), 4))), u(dj))
	dk = base.AtomicLoad32_8u(m, O, i(28))
	if dk != 1 {
		goto af
	}
	dl = 0
	base.AtomicStore32_8(m, O, i(28), dl)
	dm = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	Fn57688(m, dm)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = 0
	dp = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[16])) = dp + 1
af:
	dI = Fn53009(m, c, 1)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bn = dI
ae:
	*J(p.Add(a, v(u(l0))+88)) = bn
d:
	dr = *I(p.Add(a, v(u(l0))+504))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(dr)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ds)), 216, 4))) = 9359917
	bj = cH
	goto h
n:
	if ap != 0 {
		n = P
		goto o
	}
	if P != 0 {
		n = P
		goto o
	}
	bJ = *I(p.Add(a, v(u(l0))+4))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 4, 4)))
	n = base.I64_extend_i32_u(base.B2i32(bK != 1))
o:
	*J(p.Add(a, v(u(l0))+104)) = 0
	*J(p.Add(a, v(u(l0))+96)) = n
	o = l0 + 48
	bL = 0
	bM = *I(p.Add(a, v(u(c))+48))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 8))) = n
	ax = i(u(bM)>>1) & 15
	bN = *I(p.Add(a, base.MemoryEA(m, 0, 18514668, 4)))
	if ax != 0 {
		goto ag
	}
	ay = bN & 131071
ah:
	bk = base.I64_extend_i32_u(ay)
	*J(p.Add(a, v(u(o))+16)) = bk * base.I64_extend_i32_u(av)
	bl = bk * base.I64_extend_i32_u(aw)
	*J(p.Add(a, u(o))) = bl
	if n == 0 {
		az = bL
		goto ai
	}
	dD = base.I64_div_u_s(bl, n)
	az = base.I32_wrap_i64(dD)
ai:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 64, 4))) = az
	if l1&130 != 128 {
		goto p
	}
	bO = *I(p.Add(a, base.MemoryEA(m, 0, 18514680, 4)))
	if u(bO) < 4 {
		goto aj
	}
	*J(p.Add(a, v(u(l0))+80)) = 0
p:
	*I(p.Add(a, v(u(l0))+128)) = 0
	bS = *I(p.Add(a, v(u(l0))+280))
	*I(p.Add(a, v(u(l0))+140)) = bS + 4
	goto f
F:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4)))
	bH = *I(p.Add(a, v(u(c))+248))
	dC = *J(p.Add(a, v(u(c))+240))
	Fn53889(m, c, 1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	av = bG
	aw = bH
	P = dC
	goto n
E:
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 1))))
	if bD&1 == 0 {
		goto G
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4)))
	bF = *I(p.Add(a, v(u(c))+248))
	dB = *J(p.Add(a, v(u(c))+240))
	av = bE
	aw = bF
	P = dB
	goto n
ag:
	ay = i(512) << (uint(ax) % 32) & 130048
	goto ah
aj:
	aA = *I(p.Add(a, v(u(l0))+8))
	if aA == 0 {
		goto ak
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 44, 4)))
	if aB != 0 {
		aC = aB
		goto al
	}
ak:
	bP = m.G1
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP+384)), 0, 4)))
	aC = bQ
al:
	Fn53007(m, c, o, aC)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto p
j:
	aK = z
	goto P
R:
	Fn58989(m, 460106, 518332, 17629)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	goto k
c:
	aZ = A + 1
	cD = *I(p.Add(a, v(u(l0))+8))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 372, 4)))
	if u(aZ) < u(cF) {
		A = aZ
		goto S
	}
	goto am
l:
	aY = C
	goto V
T:
	cg = *I(p.Add(a, v(u(l0))+8))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 160, 4)))
	h = ch + A*112
	ci = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 2))))
	if ci&1152 == 0 {
		goto an
	}
	Q = d(-1)
q:
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 80, 8))) = Q
	if g != cc {
		goto ao
	}
	*D(p.Add(a, v(u(l0))+144)) = Q
ao:
	if l1&8 == 0 {
		goto c
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 88, 4)))
	if cl == 0 {
		goto c
	}
	cm = *I(p.Add(a, v(u(h))+60))
	if cm == 0 {
		goto c
	}
	aP = *I(p.Add(a, v(u(h))+16))
	if aP == 0 {
		goto c
	}
	q = 1
	r = 0
	aQ = aP
ap:
	cn = i(*H(p.Add(a, v(u(h))+4)))
	if cn&1152 == 0 {
		goto aq
	}
	co = *I(p.Add(a, v(u(h))+88))
	*I(p.Add(a, base.MemoryEA(m, v(u(co+r)), 0, 4))) = 1065353216
	Z = aQ
ar:
	if u(q) < u(Z) {
		q = q + 1
		r = r + 4
		aQ = Z
		goto ap
	}
	goto c
an:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 376, 4)))
	if aO == 0 {
		Q = d(0)
		goto q
	}
	cj = *I(p.Add(a, base.MemoryEA(m, 0, 18406536, 4)))
	dE = *J(p.Add(a, u(g)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 424, 8))) = dE
	ck = *I(p.Add(a, v(u(g))+24))
	*I(p.Add(a, v(u(b))+416)) = ck
	bo = d(1)
	dF = Fn53008(m, cj, b+416)
	a = m.M
	bp = base.F64_div(base.F64_convert_i64_u(dF), base.F64_convert_i32_u(aO))
	if base.F64_gt(bp, bo) != 0 {
		goto as
	}
	bq = bp
at:
	Q = bq
	goto q
as:
	bq = bo
	goto at
aq:
	X = q + -1
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	aR = i(u(cp)>>13) & 1023
	if u(X) < u(aR) {
		goto au
	}
	E = 50
av:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+i(k[15]))), 0, 1))))
	if aS == 47 {
		goto r
	}
	if aS == 92 {
		goto r
	}
	Y = -1
	aT = E + Y
	if aT != Y {
		E = aT
		goto av
	}
	aU = Y
aw:
	cq = *I(p.Add(a, v(u(g))+12))
	cr = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+320)), 0, 4))) = 1259976
	*I(p.Add(a, base.MemoryEA(m, v(u(b+316)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(b+312)), 0, 4))) = aR
	*I(p.Add(a, base.MemoryEA(m, v(u(b+308)), 0, 4))) = cr
	*I(p.Add(a, base.MemoryEA(m, v(u(b+304)), 0, 4))) = cq
	*J(p.Add(a, base.MemoryEA(m, v(u(b+296)), 0, 8))) = 11052
	*I(p.Add(a, base.MemoryEA(m, v(u(b+288)), 0, 4))) = 1048576
	*I(p.Add(a, base.MemoryEA(m, v(u(b+284)), 0, 4))) = aU + 518333
	*I(p.Add(a, base.MemoryEA(m, v(u(b+280)), 0, 4))) = 64
	*J(p.Add(a, base.MemoryEA(m, v(u(b+272)), 0, 8))) = 17684
	*I(p.Add(a, base.MemoryEA(m, v(u(b+264)), 0, 4))) = 128
	*I(p.Add(a, base.MemoryEA(m, v(u(b+260)), 0, 4))) = 11149128
	*I(p.Add(a, base.MemoryEA(m, v(u(b+256)), 0, 4))) = 512
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 248, 8))) = 1
	*I(p.Add(a, v(u(b))+240)) = 65536
	cs = Fn16056(m, 1, b+240)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto c
au:
	cu = *I(p.Add(a, v(u(g))+20))
	dG = *J(p.Add(a, base.MemoryEA(m, v(u(cu)), 240, 8)))
	dJ = Fn53004(m, g, X, dG)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *I(p.Add(a, v(u(h))+88))
	*F(p.Add(a, base.MemoryEA(m, v(u(cw+r)), 0, 4))) = dJ
	dH = *J(p.Add(a, v(u(l0))+96))
	dK = Fn53004(m, g, X, dH)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *I(p.Add(a, v(u(h))+60))
	aV = base.I32_trunc_sat_f32_u(dK)
	aW = 2
	if u(aW) < u(aV) {
		goto ax
	}
	aX = aW
ay:
	*I(p.Add(a, base.MemoryEA(m, v(u(cy+r)), 0, 4))) = i(u(aX) >> 1)
	cz = *I(p.Add(a, v(u(h))+16))
	Z = cz
	goto ar
r:
	aU = E
	goto aw
ax:
	aX = aV
	goto ay
Z:
	Fn58989(m, 842062, 518332, 17742)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn58989(m, 34051, 518332, 17741)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	c9 = *I(p.Add(a, v(u(G))+304))
	l = c9
	goto b
ab:
	ac = *I(p.Add(a, v(u(l0))+8))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 20, 4)))
	if a4 == 0 {
		goto s
	}
	a5 = *I(p.Add(a, v(u(a3))+12))
	if a5 == 0 {
		goto az
	}
	ad = 0
	ae = a4
aA:
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if cS == e {
		l = ad
		goto b
	}
	a6 = ad + 1
	if a5 != a6 {
		ad = a6
		ae = ae + 4
		goto aA
	}
az:
	cT = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 47, 1))))
	if cT&1 != 0 {
		goto s
	}
	L = 50
aB:
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+i(k[15]))), 0, 1))))
	if a7 == 47 {
		goto t
	}
	if a7 == 92 {
		goto t
	}
	af = -1
	a8 = L + af
	if a8 != af {
		L = a8
		goto aB
	}
	a9 = af
aC:
	cU = *I(p.Add(a, v(u(e))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+144)), 0, 4))) = cU
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = 11043
	ba = 128
	*I(p.Add(a, base.MemoryEA(m, v(u(b+ba)), 0, 4))) = 1048576
	*I(p.Add(a, base.MemoryEA(m, v(u(b+124)), 0, 4))) = a9 + 518333
	*I(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 4))) = 64
	*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = 17252
	*I(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 4))) = ba
	*I(p.Add(a, base.MemoryEA(m, v(u(b+100)), 0, 4))) = 11149128
	*I(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 4))) = 512
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = 1
	*I(p.Add(a, v(u(b))+80)) = 65536
	cV = Fn16056(m, 1, b+80)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
s:
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 372, 4)))
	if cY == 0 {
		goto aD
	}
	ag = 0
	ah = 56
aE:
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 160, 4)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ+ah)), 0, 4)))
	c1 = Fn53981(m, c, c0, 1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if e == c1 {
		l = ag
		goto b
	}
	bb = ag + 1
	c3 = *I(p.Add(a, u(ac)))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(c3)), 372, 4)))
	if u(bb) < u(c4) {
		ag = bb
		ah = ah + 112
		goto aE
	}
aD:
	bc = *I(p.Add(a, v(u(c))+100))
	if bc == 0 {
		goto g
	}
	ai = bc
aF:
	if e == ai {
		goto aG
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 348, 4)))
	if bd == 0 {
		goto g
	}
	ai = bd
	goto aF
m:
	Fn58989(m, 1083635, 518332, 17233)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 60, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 0, 4)))
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(cP)), 8, 1))))
	if cQ != 8 {
		l = 0
		goto b
	}
	goto m
t:
	a9 = L
	goto aC
aG:
	be = -1
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 47, 1))))
	if c5&1 != 0 {
		l = be
		goto b
	}
	N = 50
aH:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(N+i(k[15]))), 0, 1))))
	if bf == 47 {
		goto u
	}
	if bf == 92 {
		goto u
	}
	aj = -1
	bg = N + aj
	if bg != aj {
		N = bg
		goto aH
	}
	bh = aj
aI:
	bi = 64
	c6 = *I(p.Add(a, v(u(e))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+bi)), 0, 4))) = c6
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = 11049
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = 1048576
	*I(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 4))) = bh + 518333
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = bi
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = 17275
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 128
	*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = 11149128
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = 512
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 2
	*I(p.Add(a, u(b))) = 65536
	c7 = Fn16056(m, 1, b)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	l = be
	goto b
u:
	bh = N
	goto aI
}
func Fn53823(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, ax, c8, c, c9, da, db, G, y, K, ac, dc, a6, a7, dd, de i
	var df, ay, az, e, dg, L, a8, aA, f, dh, N, a9, di, ba, dj, bb i
	var O, bc, bd, be, bf, dk, ad, ae, dl, z, P, af, ag, ah, ai, dm i
	var dn, do, dp, bg, aB, aC, Q, bh, bi, dq, bj, dr, bk, aD, bl, r i
	var t, bm, bn, bo, bp, ds, R, aj, dt, A, T, ak, al, am, an, du i
	var dv, dw, dx, x, bq, dy, aE, aF, br, dz, dA, dB, bs, dC, dD, bt i
	var dE, dF, dG, dH, ao, dI, dJ, bu, dK, dL, dM, dN, bv, dO, dP, bw i
	var dQ, aG, aH, bx, dR, dS, dT, g, by, dU, dV, dW, dX, dY, aI, aJ i
	var bz, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed i
	var ee, ef, bA, bB, eg, eh, ei, ej, ek, aK, aL, el, em, en, eo, W i
	var ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, s, o i
	var q, eD, eE, eF, l, n, eG, eH, eI, ap, aq, eJ i
	var ar, aM, eK, w, bC, bD, bE, bF, bG, bH, bI, bJ, eL, eM, aN, bK j
	var eN, bL, bM, bN, aO, bO, eO, bP, bQ, eP, bR, bS, X, eQ, eR, bT j
	var aP, bU, eS, bV, bW, bX, aQ, bY, eT, bZ, b0, aR, b1, Y, as, C j
	var b2, b3, b4, b5, b6, b7, b8, aS, eU, b9, ca, eV, at, cb, cc, cd j
	var ce, aT, cf, eW, cg, ch, ci, aU, cj, eX, ck, cl, aV, cm, Z, au j
	var D, cn, co, cp, cq, cr, cs, ct, aW, eY, cu, cv, cw, aX, cx, eZ j
	var cy, cz, cA, aY, cB, e0, cC, cD, aZ, cE, aa, av, E, cF, cG, cH j
	var cI, cJ, cK, cL, a0, e1, e2, cM, cN, a1, e3, e4, cO, a2, cP, e5 j
	var cQ, cR, cS, a3, cT, e6, cU, cV, a4, cW, ab, aw, F, cX, cY, cZ j
	var c0, c1, c2, c3, a5, e7, c4, c5, c6, e8, e9, c7, fa, fb, fc, fd j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = dn, dv, dz, dD, dE, dR, dZ, ea, ec, ej, el, et, eA, eH
	d = l0
	ax = 0
	c8 = m.G0
	c = c8 - 576
	m.G0 = c
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 37, 1))))
	if c9&16 != 0 {
		goto d
	}
	da = base.AtomicLoad32_8u(m, i(0), i(14853744))
	if da != 1 {
		goto d
	}
	db = i(*B(p.Add(a, v(u(d))+33)))
	if db&2 != 0 {
		goto s
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 4)))
	ar = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(200), 8)))))
	y = base.I32_wrap_i64(ar)
	K = base.I32_wrap_i64(j(v(ar) >> 32))
	ac = base.I32_wrap_i64(j(v(ar) >> 48))
	dc = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(216), 4)))))
	if dc == 0 {
		goto h
	}
	aM = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(208), 8)))))
	if base.I32_wrap_i64(aM) != y {
		goto i
	}
	a6 = 65535
	if base.I32_wrap_i64(j(v(aM)>>32))&a6 != K&a6 {
		goto i
	}
	a7 = 255
	if base.I32_wrap_i64(j(v(aM)>>48))&a7 == ac&a7 {
		goto h
	}
i:
	Fn53830(m, l1, 0)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto j
	}
h:
	if K&65535 != 0 {
		goto t
	}
	if y == 0 {
		goto d
	}
t:
	de = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 54, 1))))
	df = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 55, 1))))
	ay = de<<8 | df
	if ay == 0 {
		goto d
	}
	az = ay << 3
	e = Fn9055(m, az+16)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		s = d
		o = ax
		q = ax
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = az
	L = e + 16
	a8 = (az+-1)&-8 + 8
	if a8 == 0 {
		goto u
	}
	base.MemoryFill(m, L, i(0), a8)
u:
	aA = ay << 2
	f = Fn9055(m, aA+16)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		s = d
		o = e
		q = ax
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = aA
	N = f + 16
	a9 = (aA+-1)&-4 + 4
	if a9 == 0 {
		goto v
	}
	base.MemoryFill(m, N, i(0), a9)
v:
	eK = *J(p.Add(a, u(d)))
	w = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 66, 8)))
	bC = 56
	bD = 65280
	bE = 40
	bF = 16711680
	bG = 24
	bH = 4278190080
	bI = 8
	if eK == w<<(uint(bC)%64)|w&bD<<(uint(bE)%64)|(w&bF<<(uint(bG)%64)|w&bH<<(uint(bI)%64))|(j(v(w)>>(uint(bI)%64))&bH|j(v(w)>>(uint(bG)%64))&bF|(j(v(w)>>(uint(bE)%64))&bD|j(v(w)>>(uint(bC)%64)))) {
		goto w
	}
	Fn58989(m, 1435977, 518928, 1475)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto x
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eJ = i(m.ExcTag)
	fd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, aq)
	a = m.M
	Fn9058(m, ap)
	a = m.M
	{
		m.ExcTag = u(eJ)
		m.ExcVals[0] = v(fd)
		m.ExcPending = 1
	}
j:
	return
a:
	eG = i(m.ExcTag)
	fc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eH = Fn53826(m, c+160)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		ap = l
		aq = n
		goto f
	}
	{
		m.ExcTag = u(eG)
		m.ExcVals[0] = v(fc)
		m.ExcPending = 1
	}
	ap = l
	aq = n
	goto f
b:
	eD = i(m.ExcTag)
	fb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn53829(m, s)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto y
	}
	{
		m.ExcTag = u(eD)
		m.ExcVals[0] = v(fb)
		m.ExcPending = 1
	}
	l = o
	n = q
	goto a
s:
	Fn58989(m, 1411894, 518928, 1432)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 576
	return
w:
	ba = 0
	dj = i(*S(p.Add(a, v(u(G))+42)))
	if dj < ba {
		goto A
	}
	bb = 101
B:
	O = G + bb
	bc = i(*H(p.Add(a, base.MemoryEA(m, v(u(O+-2)), 0, 2))))
	bd = 8
	be = bc<<(uint(bd)%32) | i(u(bc)>>(uint(bd)%32))
	bf = be & 65535
	dk = 0
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	ae = O & (dk - ad)
	dl = i(*S(p.Add(a, base.MemoryEA(m, v(u(ae)), 42, 1))))
	if dl <= -1 {
		goto C
	}
	z = bf
k:
	if u(z) < u(ad) {
		goto D
	}
	P = *I(p.Add(a, v(u(ae))+34))
	af = *I(p.Add(a, v(u(ae))+4))
	ag = 24
	ah = 65280
	ai = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 4))) = af<<(uint(ag)%32) | af&ah<<(uint(ai)%32) | (i(u(af)>>(uint(ai)%32))&ah | i(u(af)>>(uint(ag)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = O
	*I(p.Add(a, v(u(c))+132)) = (ad + -1) & O
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = P<<(uint(ag)%32) | P&ah<<(uint(ai)%32) | (i(u(P)>>(uint(ai)%32))&ah | i(u(P)>>(uint(ag)%32)))
	dm = *I(p.Add(a, k[17]))
	dn = Fn9386(m, dm, 1557723, c+128)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		s = P
		o = e
		q = f
		goto b
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto E
	}
	goto e
x:
	ap = e
	aq = f
	goto f
A:
	bb = 99
	goto B
C:
	if be&65535 == 0 {
		z = ba
		goto k
	}
	z = (ad + -1) & (O + bf)
	goto k
D:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = 429496729600
	bg = c + 164
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 564, 4))) = bg
	bJ = 0
	eL = *J(p.Add(a, u(d)))
	eM = j(*U(p.Add(a, v(u(d))+24)))
	aB = 14870720
	aN = bJ
	bK = bJ
F:
	eN = *J(p.Add(a, base.MemoryEA(m, v(u(aB+base.I32_wrap_i64(j(v(eM)>>(uint(aN)%64)))&255<<6)), 0, 8)))
	bL = eN ^ bK
	bM = aN + 8
	if bM != 64 {
		aB = aB + 8
		aN = bM
		bK = bL
		goto F
	}
	bN = 0
	aC = 14870720
	aO = bN
	bO = bN
G:
	eO = *J(p.Add(a, base.MemoryEA(m, v(u(aC+base.I32_wrap_i64(j(v(bL^eL)>>(uint(aO)%64)))&255<<6)), 0, 8)))
	bP = eO ^ bO
	bQ = aO + 8
	if bQ != 64 {
		aC = aC + 8
		aO = bQ
		bO = bP
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 572, 4))) = 321
	*I(p.Add(a, v(u(c))+568)) = 340902
	eP = *J(p.Add(a, v(u(c))+568))
	*J(p.Add(a, v(u(c))+120)) = eP
	if z != 0 {
		goto H
	}
	Q = 0
I:
	bh = (base.B2i32(y != 0) + K) & 65535
	bi = Fn59087(m, Q, d, bg, bh, c+120, c+160)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto J
	}
	*I(p.Add(a, v(u(c))+564)) = bi
	bj = K & 65535
	bR = base.I64_extend_i32_u(base.I32_wrap_i64(bP))
	bS = Fn53825(m, Q, bi, bj, y, bR, d)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto K
	}
	bk = 0
	aD = ac & 1
	if aD == bk {
		bl = bk
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = bS
	bl = 1
L:
	r = Q
	X = bS
	t = bl
l:
	bm = i(*H(p.Add(a, base.MemoryEA(m, v(u(r+-2)), 0, 2))))
	bn = 8
	bo = bm<<(uint(bn)%32) | i(u(bm)>>(uint(bn)%32))
	bp = bo & 65535
	ds = 0
	R = *I(p.Add(a, k[18]))
	aj = (ds - R) & r
	dt = i(*S(p.Add(a, base.MemoryEA(m, v(u(aj)), 42, 1))))
	if -1 < dt {
		A = bp
		goto m
	}
	if bo&65535 != 0 {
		goto M
	}
	A = 0
m:
	if u(A) < u(R) {
		goto N
	}
	T = *I(p.Add(a, v(u(aj))+34))
	ak = *I(p.Add(a, v(u(aj))+4))
	al = 24
	am = 65280
	an = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 4))) = ak<<(uint(al)%32) | ak&am<<(uint(an)%32) | (i(u(ak)>>(uint(an)%32))&am | i(u(ak)>>(uint(al)%32)))
	*I(p.Add(a, v(u(c))+96)) = A
	*I(p.Add(a, v(u(c))+104)) = r
	*I(p.Add(a, v(u(c))+100)) = (R + -1) & r
	*I(p.Add(a, v(u(c))+108)) = T<<(uint(al)%32) | T&am<<(uint(an)%32) | (i(u(T)>>(uint(an)%32))&am | i(u(T)>>(uint(al)%32)))
	du = *I(p.Add(a, k[17]))
	dv = Fn9386(m, du, 1557723, c+96)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		s = T
		o = e
		q = f
		goto b
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto O
	}
	goto e
E:
	ap = e
	aq = f
	goto f
J:
	l = e
	n = f
	goto a
H:
	Q = ae + z
	goto I
K:
	l = e
	n = f
	goto a
g:
	cc = *J(p.Add(a, u(d)))
	cd = j(*U(p.Add(a, v(u(d))+24)))
	if l2 != 0 {
		goto P
	}
	ce = 0
	aG = 14870720
	aT = ce
	cf = ce
Q:
	eW = *J(p.Add(a, base.MemoryEA(m, v(u(aG+base.I32_wrap_i64(j(v(cd)>>(uint(aT)%64)))&255<<6)), 0, 8)))
	cg = eW ^ cf
	ch = aT + 8
	if ch != 64 {
		aG = aG + 8
		aT = ch
		cf = cg
		goto Q
	}
	ci = 0
	aH = 14870720
	aU = ci
	cj = ci
R:
	eX = *J(p.Add(a, base.MemoryEA(m, v(u(aH+base.I32_wrap_i64(j(v(cg^cc)>>(uint(aU)%64)))&255<<6)), 0, 8)))
	ck = eX ^ cj
	cl = aU + 8
	if cl != 64 {
		aH = aH + 8
		aU = cl
		cj = ck
		goto R
	}
	bx = c + 48
	aV = *J(p.Add(a, base.MemoryEA(m, 0, 18406616, 8)))
	cm = 0
	Z = 4294967295
	au = ck & Z
	D = 32
	cn = j(v(au) >> (uint(D) % 64))
	co = j(v(aV) >> (uint(D) % 64))
	cp = au & Z
	cq = aV & Z
	cr = cp * cq
	cs = j(v(cr)>>(uint(D)%64)) + cp*co
	ct = cs&Z + cn*cq
	*J(p.Add(a, base.MemoryEA(m, v(u(bx)), 8, 8))) = cm*aV + cm*au + cn*co + j(v(cs)>>(uint(D)%64)) + j(v(ct)>>(uint(D)%64))
	*J(p.Add(a, u(bx))) = ct<<(uint(D)%64) | cr&Z
	dR = 0
	dS = *I(p.Add(a, base.MemoryEA(m, 0, 18406624, 4)))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(dS)), 0, 4)))
	aW = *J(p.Add(a, k[19]))
	eY = *J(p.Add(a, v(u(c))+56))
	cu = au - aW*eY
	if v(cu) < v(aW) {
		goto S
	}
	cv = aW
T:
	g = dT + base.I32_wrap_i64(cu-cv)*192
	by = 536870912
	dU = 0
	dV = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(by), base.Ui32(dU)))
	if dV != by {
		goto U
	}
	dW = m.G1
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(dW+376)), 0, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(16), 4))), u(dX))
	dY = 1
	base.AtomicStore32_8(m, g, i(5), dY)
n:
	ed = 1542
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 2))) = h(ed)
	*I(p.Add(a, v(u(g))+44)) = 518928
V:
	ee = base.AtomicLoad32_8u(m, i(0), i(14853744))
	if ee != 1 {
		goto o
	}
	ef = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(216), 4)))))
	if ef == 0 {
		goto p
	}
	a1 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(208), 8)))))
	if base.I32_wrap_i64(a1) != y {
		goto q
	}
	bA = 65535
	if base.I32_wrap_i64(j(v(a1)>>32))&bA != K&bA {
		goto q
	}
	bB = 255
	if base.I32_wrap_i64(j(v(a1)>>48))&bB == ac&bB {
		goto p
	}
q:
	if l2 == 0 {
		goto o
	}
	Fn58989(m, 377350, 518928, 1571)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		s = d
		o = e
		q = f
		goto b
	}
	goto e
W:
	Fn53643(m, ao)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto X
	}
	goto g
M:
	A = (R + -1) & (r + bp)
	goto m
N:
	if A != 0 {
		goto Y
	}
	x = 0
Z:
	if (R+-1)&x&-5 != 112 {
		goto aa
	}
	if ac&1 != 0 {
		bq = t
		goto ab
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N+t<<2)), 0, 4))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(L+t<<3)), 0, 8))) = X
	bq = t + 1
ab:
	dy = base.AtomicLoad32_8u(m, i(0), i(14853744))
	if dy != 1 {
		goto g
	}
	eQ = *J(p.Add(a, u(d)))
	eR = j(*U(p.Add(a, v(u(d))+24)))
	bT = 0
	aE = 14870720
	aP = bT
	bU = bT
ac:
	eS = *J(p.Add(a, base.MemoryEA(m, v(u(aE+base.I32_wrap_i64(j(v(eR)>>(uint(aP)%64)))&255<<6)), 0, 8)))
	bV = eS ^ bU
	bW = aP + 8
	if bW != 64 {
		aE = aE + 8
		aP = bW
		bU = bV
		goto ac
	}
	bX = 0
	aF = 14870720
	aQ = bX
	bY = bX
ad:
	eT = *J(p.Add(a, base.MemoryEA(m, v(u(aF+base.I32_wrap_i64(j(v(bV^eQ)>>(uint(aQ)%64)))&255<<6)), 0, 8)))
	bZ = eT ^ bY
	b0 = aQ + 8
	if b0 != 64 {
		aF = aF + 8
		aQ = b0
		bY = bZ
		goto ad
	}
	br = c + 64
	aR = *J(p.Add(a, base.MemoryEA(m, 0, 18406616, 8)))
	b1 = 0
	Y = 4294967295
	as = bZ & Y
	C = 32
	b2 = j(v(as) >> (uint(C) % 64))
	b3 = j(v(aR) >> (uint(C) % 64))
	b4 = as & Y
	b5 = aR & Y
	b6 = b4 * b5
	b7 = j(v(b6)>>(uint(C)%64)) + b4*b3
	b8 = b7&Y + b2*b5
	*J(p.Add(a, base.MemoryEA(m, v(u(br)), 8, 8))) = b1*aR + b1*as + b2*b3 + j(v(b7)>>(uint(C)%64)) + j(v(b8)>>(uint(C)%64))
	*J(p.Add(a, u(br))) = b8<<(uint(C)%64) | b6&Y
	dz = 0
	dA = *I(p.Add(a, base.MemoryEA(m, 0, 18406624, 4)))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(dA)), 0, 4)))
	aS = *J(p.Add(a, k[19]))
	eU = *J(p.Add(a, v(u(c))+72))
	b9 = as - aS*eU
	if v(b9) < v(aS) {
		goto ae
	}
	ca = aS
af:
	bs = dB + base.I32_wrap_i64(b9-ca)*192
	dC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bs, i(132), 4)))))
	if dC != 0 {
		goto g
	}
	dD = 0
	bt = *I(p.Add(a, k[20]))
	*I(p.Add(a, k[20])) = bt + 1
	dE = 0
	dF = *I(p.Add(a, k[21]))
	dG = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	dH = base.I32_rem_u_s(bt, dG)
	ao = Fn53650(m, dF+dH*9120)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto ag
	}
	dJ = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 21, 1))) = b(dJ)
	bu = 0
	dK = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, bs+132, i(0), 4))), base.Ui32(bu), base.Ui32(ao)))
	if dK == bu {
		goto g
	}
	dL = i(*B(p.Add(a, v(u(ao))+21)))
	if dL != 5 {
		goto W
	}
	Fn58989(m, 946559, 501420, 692)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto ah
	}
	goto e
O:
	l = e
	n = f
	goto a
aa:
	*I(p.Add(a, v(u(c))+572)) = 321
	*I(p.Add(a, v(u(c))+568)) = 340902
	dN = *I(p.Add(a, v(u(c))+564))
	eV = *J(p.Add(a, v(u(c))+568))
	*J(p.Add(a, v(u(c))+88)) = eV
	bv = Fn59087(m, x, d, dN, bh, c+88, c+160)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto ai
	}
	*I(p.Add(a, v(u(c))+564)) = bv
	at = Fn53825(m, x, bv, bj, y, bR, d)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto aj
	}
	if X == at {
		r = x
		X = at
		goto l
	}
	if aD != 0 {
		goto ak
	}
	bw = r
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(N+t<<2)), 0, 4))) = bw
	if aD != 0 {
		goto am
	}
	cb = X
an:
	*J(p.Add(a, base.MemoryEA(m, v(u(L+t<<3)), 0, 8))) = cb
	r = x
	X = at
	t = t + 1
	goto l
Y:
	x = aj + A
	goto Z
ae:
	ca = 0
	goto af
ag:
	l = e
	n = f
	goto a
ah:
	l = e
	n = f
	goto a
ai:
	l = e
	n = f
	goto a
aj:
	l = e
	n = f
	goto a
ak:
	bw = x
	goto al
am:
	cb = at
	goto an
X:
	l = e
	n = f
	goto a
c:
	eA = Fn53826(m, c+160)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		s = d
		o = e
		q = f
		goto b
	}
	Fn9058(m, f)
	a = m.M
	Fn9058(m, e)
	a = m.M
	goto d
U:
	d3 = base.AtomicLoad32_8u(m, g, i(5))
	if d3 != 1 {
		goto c
	}
	d4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(16), 4)))))
	d5 = m.G1
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(d5+376)), 0, 4)))
	if d4 != d6 {
		goto c
	}
	d7 = 0
	d8 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	if d8 == d7 {
		goto ao
	}
	d9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	if d9 != -268435456 {
		goto ap
	}
ao:
	ea = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(i(536870912))))
	goto n
P:
	cw = 0
	aI = 14870720
	aX = cw
	cx = cw
aq:
	eZ = *J(p.Add(a, base.MemoryEA(m, v(u(aI+base.I32_wrap_i64(j(v(cd)>>(uint(aX)%64)))&255<<6)), 0, 8)))
	cy = eZ ^ cx
	cz = aX + 8
	if cz != 64 {
		aI = aI + 8
		aX = cz
		cx = cy
		goto aq
	}
	cA = 0
	aJ = 14870720
	aY = cA
	cB = cA
ar:
	e0 = *J(p.Add(a, base.MemoryEA(m, v(u(aJ+base.I32_wrap_i64(j(v(cy^cc)>>(uint(aY)%64)))&255<<6)), 0, 8)))
	cC = e0 ^ cB
	cD = aY + 8
	if cD != 64 {
		aJ = aJ + 8
		aY = cD
		cB = cC
		goto ar
	}
	bz = c + 16
	aZ = *J(p.Add(a, base.MemoryEA(m, 0, 18406616, 8)))
	cE = 0
	aa = 4294967295
	av = cC & aa
	E = 32
	cF = j(v(av) >> (uint(E) % 64))
	cG = j(v(aZ) >> (uint(E) % 64))
	cH = av & aa
	cI = aZ & aa
	cJ = cH * cI
	cK = j(v(cJ)>>(uint(E)%64)) + cH*cG
	cL = cK&aa + cF*cI
	*J(p.Add(a, base.MemoryEA(m, v(u(bz)), 8, 8))) = cE*aZ + cE*av + cF*cG + j(v(cK)>>(uint(E)%64)) + j(v(cL)>>(uint(E)%64))
	*J(p.Add(a, u(bz))) = cL<<(uint(E)%64) | cJ&aa
	dZ = 0
	d0 = *I(p.Add(a, base.MemoryEA(m, 0, 18406624, 4)))
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(d0)), 0, 4)))
	a0 = *J(p.Add(a, k[19]))
	*I(p.Add(a, v(u(c))+572)) = 1540
	*I(p.Add(a, v(u(c))+568)) = 518928
	e1 = *J(p.Add(a, v(u(c))+568))
	*J(p.Add(a, v(u(c))+40)) = e1
	e2 = *J(p.Add(a, v(u(c))+24))
	cM = av - a0*e2
	if v(cM) < v(a0) {
		goto as
	}
	cN = a0
at:
	Fn58611(m, d1+base.I32_wrap_i64(cM-cN)*192, 0, c+40)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto au
	}
	goto V
S:
	cv = 0
	goto T
au:
	l = e
	n = f
	goto a
as:
	cN = 0
	goto at
ap:
	eb = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	if -536870912 < eb {
		goto c
	}
	ec = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(i(1))))
	goto n
o:
	Fn53829(m, d)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto av
	}
	goto c
p:
	eh = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(216), 4)))))
	if eh != 0 {
		goto aw
	}
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 352, 4)))
	ej = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ei, i(0), 4))), base.Ui32(i(1))))
aw:
	ek = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(224), 4))), u(ek))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l1, i(208), 8))), v(ar))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(216), 4))), u(d))
	e3 = *J(p.Add(a, u(d)))
	e4 = j(*U(p.Add(a, v(u(d))+24)))
	cO = 0
	aK = 14870720
	a2 = cO
	cP = cO
ax:
	e5 = *J(p.Add(a, base.MemoryEA(m, v(u(aK+base.I32_wrap_i64(j(v(e4)>>(uint(a2)%64)))&255<<6)), 0, 8)))
	cQ = e5 ^ cP
	cR = a2 + 8
	if cR != 64 {
		aK = aK + 8
		a2 = cR
		cP = cQ
		goto ax
	}
	cS = 0
	aL = 14870720
	a3 = cS
	cT = cS
ay:
	e6 = *J(p.Add(a, base.MemoryEA(m, v(u(aL+base.I32_wrap_i64(j(v(cQ^e3)>>(uint(a3)%64)))&255<<6)), 0, 8)))
	cU = e6 ^ cT
	cV = a3 + 8
	if cV != 64 {
		aL = aL + 8
		a3 = cV
		cT = cU
		goto ay
	}
	a4 = *J(p.Add(a, k[22]))
	cW = 0
	ab = 4294967295
	aw = cU & ab
	F = 32
	cX = j(v(aw) >> (uint(F) % 64))
	cY = j(v(a4) >> (uint(F) % 64))
	cZ = aw & ab
	c0 = a4 & ab
	c1 = cZ * c0
	c2 = j(v(c1)>>(uint(F)%64)) + cZ*cY
	c3 = c2&ab + cX*c0
	*J(p.Add(a, v(u(c))+8)) = cW*a4 + cW*aw + cX*cY + j(v(c2)>>(uint(F)%64)) + j(v(c3)>>(uint(F)%64))
	*J(p.Add(a, u(c))) = c3<<(uint(F)%64) | c1&ab
	el = 0
	em = *I(p.Add(a, k[23]))
	en = *I(p.Add(a, base.MemoryEA(m, v(u(em)), 0, 4)))
	a5 = *J(p.Add(a, k[19]))
	e7 = *J(p.Add(a, v(u(c))+8))
	c4 = aw - a5*e7
	if v(c4) < v(a5) {
		goto az
	}
	c5 = a5
aA:
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(en+base.I32_wrap_i64(c4-c5)*192)), 128, 4)))
	W = 0
aB:
	if u(W) < u(bq) {
		goto aC
	}
	Fn53829(m, d)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		s = d
		o = e
		q = f
		goto b
	}
	eq = *I(p.Add(a, base.MemoryEA(m, 0, 18427048, 4)))
	if -1 < eq {
		goto c
	}
	er = 0
	c6 = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, er, i(18451576), 8))), base.Ui64(j(1))))
	e8 = *J(p.Add(a, base.MemoryEA(m, 0, 18451584, 8)))
	if c6 < e8 {
		goto c
	}
	*J(p.Add(a, k[24])) = c6 + 1
	goto c
az:
	c5 = 0
	goto aA
aC:
	e9 = *J(p.Add(a, base.MemoryEA(m, v(u(L+W<<3)), 0, 8)))
	es = *I(p.Add(a, base.MemoryEA(m, v(u(N+W<<2)), 0, 4)))
	et = Fn53862(m, eo, e9, es)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		s = d
		o = e
		q = f
		goto b
	}
	ev = 0
	ew = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427052, 1))))
	if ew&2 == ev {
		goto r
	}
	ex = 0
	c7 = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, ex, i(18451768), 8))), base.Ui64(j(1))))
	fa = *J(p.Add(a, base.MemoryEA(m, 0, 18451776, 8)))
	if c7 < fa {
		goto r
	}
	*J(p.Add(a, k[25])) = c7 + 1
r:
	W = W + 1
	goto aB
av:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		s = d
		o = e
		q = f
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	goto j
y:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		l = o
		n = q
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bI, c, D, aA, E, aB, F, aC, G, bJ, aD, K, bK, aE, L, bL i
	var aF, l, N, g, bM, aG, bN, aH, aI, bO, O, n, aJ, bP, bQ, bR i
	var aK, aL, aM, o, aN, aO, aP, P, aQ, aR, aS, Q, R, S, aT, aU i
	var aV, aW, aX, bS, aY, aZ, a0, a1, bT, a2, T, a3, bU, d, bV, a4 i
	var bW, bX, bY, a5, bZ, b0, b1, a6, e, b2, a7, W, b3, b4, b5, b6 i
	var b7, a8, b8, b9, ca, q, X, a9, Y, ba, Z, aa, bb, bc, bd, ab i
	var be, cb, ac, bf, cc, ad, ae, bg, bh, r, f, s, t, bi, af, ag i
	var bj, bk, bl, ah, bm, cd, ce, bn, ai, cf, bo, cg, ch, aj, ak, bp i
	var ci, cj, al, w, ck, bq, cl, cm, cn, co, cp, cq, cr, cs, ct, cu i
	var cv, br, cw, cx, x, am, cy, cz, cA, bs, cB, bt, cC, cD, cE, an i
	var bu, cF, ao, bv, cG, y, cH, z, cI, cJ, ap, cK, cL, cM, bw, cN i
	var bx, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 i
	var by, aq, c3, c4, c5, bz, c6, bA, c7, c8, c9, A, da, C, db, dc i
	var ar, dd, de, df, bB, dg, bC, dh, di, dj, dk, dl, dm, dn, do, dp i
	var dq, dr, ds, dt, du, dv, dw, dx, as, at, au, dy, dz, bD, av, dA i
	var dB, dC, bE, dD, bF, dE, dF, dG, dH, dI, aw, ax, ay i
	var dJ, dK, dL, az, bG, dM, bH, dN, dO, dP, dQ, dR, dS, dT, dU, dV j
	var dW, dX, dY, dZ, d0, d1 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bP, cl, cn, cq, cs, cI, cR, cT, cW, cZ, c1, db, dk, dm, dp, ds
	_, _, _ = dv, dy, dH
	bI = m.G0
	c = bI - 49600
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 49572, 4))) = l1
	base.MemoryFill(m, c+33176, i(0), i(16384))
	D = 56
j:
	*J(p.Add(a, base.MemoryEA(m, v(u(c+33176+D)), 0, 8))) = 0
	aA = D + 64
	if aA != 16440 {
		D = aA
		goto j
	}
	*I(p.Add(a, v(u(c))+v(k[26]))) = 0
	base.MemoryFill(m, c+16784, i(0), i(16384))
	E = 56
k:
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16784+E)), 0, 8))) = 0
	aB = E + 64
	if aB != 16440 {
		E = aB
		goto k
	}
	*I(p.Add(a, v(u(c))+v(k[27]))) = 0
	base.MemoryFill(m, c+392, i(0), i(16384))
	F = 56
l:
	*J(p.Add(a, base.MemoryEA(m, v(u(c+392+F)), 0, 8))) = 0
	aC = F + 64
	if aC != 16440 {
		F = aC
		goto l
	}
	*I(p.Add(a, v(u(c))+v(k[28]))) = 0
	G = 56
m:
	bJ = *I(p.Add(a, v(u(c))+v(k[27])))
	switch bJ + -3 {
	default:
	}
	dJ = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, c+16784+G, i(0), 8))), v(dJ))
	aD = G + 64
	if aD != 16440 {
		G = aD
		goto m
	}
	K = 56
n:
	bK = *I(p.Add(a, v(u(c))+v(k[26])))
	switch bK + -3 {
	default:
	}
	dK = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, c+33176+K, i(0), 8))), v(dK))
	aE = K + 64
	if aE != 16440 {
		K = aE
		goto n
	}
	L = 56
o:
	bL = *I(p.Add(a, v(u(c))+v(k[28])))
	switch bL + -3 {
	default:
	}
	dL = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, c+392+L, i(0), 8))), v(dL))
	aF = L + 64
	if aF != 16440 {
		L = aF
		goto o
	}
	l = 0
	*I(p.Add(a, v(u(c))+388)) = l
	az = 0
	*J(p.Add(a, v(u(c))+380)) = az
	*I(p.Add(a, v(u(c))+376)) = l
	*J(p.Add(a, v(u(c))+368)) = az
	*I(p.Add(a, v(u(c))+364)) = l
	*J(p.Add(a, v(u(c))+356)) = az
	N = l
p:
	if u(N) < u(l2) {
		goto q
	}
	g = Fn58196(m, c+192, l2)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto e
	}
	aG = *I(p.Add(a, v(u(c))+v(k[29])))
	*I(p.Add(a, v(u(c))+168)) = aG
	*J(p.Add(a, v(u(c))+160)) = 0
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 20, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 48, 4)))
	aI = 1
	bO = aH & aI
	*B(p.Add(a, v(u(c))+172)) = b(bO)
	O = c + 176
	n = aH & 255
	aJ = i(u(n)>>(uint(aI)%32)) & 15
	if aJ != 0 {
		goto r
	}
	bG = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	aM = base.I32_wrap_i64(bG) & 131071
	o = base.I32_wrap_i64(j(v(bG) >> 32))
s:
	aN = n & 32
	if n&128 != 0 {
		goto t
	}
	aO = i(u(aN) >> 5)
u:
	aP = o & 131071
	if aP == 16384 {
		Q = 0
		goto v
	}
	P = 10
	aQ = 0
w:
	aR = aQ + 64
	aS = 1
	if u(aS<<(uint(P)%32)) < u(aP) {
		P = P + aS
		aQ = aR
		goto w
	}
	Q = aR
v:
	if aO != 0 {
		goto x
	}
	R = Q
y:
	if o&131072 == 0 {
		aW = R
		goto z
	}
	S = 10
	aT = 0
A:
	aU = aT + 2
	aV = 1
	if u(aV<<(uint(S)%32)) < u(aM) {
		S = S + aV
		aT = aU
		goto A
	}
	aW = aU | R
z:
	aX = aW | n<<4&3072
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+182)), 0, 1))))
	aY = i(u(aX)>>6) & 15
	if aY != 0 {
		goto B
	}
	aZ = 16384
C:
	a0 = aZ & 130560
	a1 = bS<<16&-131072 | a0
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	a2 = i(u(aX)>>1) & 15
	if a2 != 0 {
		goto D
	}
	T = a1 & 16645632
	a3 = a0
E:
	*H(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 2))) = h(T)
	bU = i(u(T) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+182)), 0, 1))) = b(bU)
	*I(p.Add(a, u(O))) = a3 | bT&-131072
	*J(p.Add(a, v(u(c))+184)) = -4294967296
	*I(p.Add(a, v(u(c))+20)) = 11194696
	*I(p.Add(a, v(u(c))+16)) = 24096
	d = Fn9012(m, 28)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = c + 356
	*I(p.Add(a, v(u(d))+20)) = c + 16784
	*I(p.Add(a, v(u(d))+16)) = c + 392
	*I(p.Add(a, v(u(d))+12)) = c + 49572
	*I(p.Add(a, v(u(d))+8)) = c + 368
	*I(p.Add(a, v(u(d))+4)) = c + 380
	*I(p.Add(a, u(d))) = c + 33176
	*I(p.Add(a, v(u(c))+8)) = d
	a4 = Fn58223(m, g, l0, c+160, c+8)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto F
	}
	b7 = *I(p.Add(a, v(u(c))+20))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 4, 4)))
	if a8 == 0 {
		goto G
	}
	b8 = *I(p.Add(a, v(u(c))+8))
	m.T0[a8].(func(*base.Module, i))(m, b8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto H
	}
G:
	if a4 != 10 {
		al = a4
		goto I
	}
	q = *I(p.Add(a, v(u(c))+372))
	X = *I(p.Add(a, v(u(c))+368))
	a9 = q - X
	Y = a9 >> 2
	if u(l2) <= u(Y) {
		goto J
	}
	ba = *I(p.Add(a, v(u(c))+376))
	Z = l2 - Y
	if u((ba-q)>>2) < u(Z) {
		goto K
	}
	aa = Z << 2
	if aa == 0 {
		goto L
	}
	base.MemoryFill(m, q, i(0), aa)
L:
	*I(p.Add(a, v(u(c))+372)) = q + aa
f:
	r = *I(p.Add(a, v(u(c))+360))
	f = *I(p.Add(a, v(u(c))+356))
	s = r - f
	t = s >> 2
	if u(l2) <= u(t) {
		goto M
	}
	bi = *I(p.Add(a, v(u(c))+364))
	af = l2 - t
	if u((bi-r)>>2) < u(af) {
		goto N
	}
	ag = af << 2
	if ag == 0 {
		goto O
	}
	base.MemoryFill(m, r, i(0), ag)
O:
	*I(p.Add(a, v(u(c))+360)) = r + ag
g:
	ci = Fn58222(m, g, l2)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	al = ci
I:
	if al != 121 {
		br = al
		goto P
	}
	w = Fn52838(m, c+8, 2, 13526)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 11150336
	bq = w + 4
	cl = Fn9639(m, bq, 1230696, 59)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto h
	}
	cn = Fn9639(m, bq, 1298457, 36)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto h
	}
	cs = Fn59015(m, w)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = Fn58222(m, g, 0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	br = cu
P:
	cw = *I(p.Add(a, v(u(c))+384))
	cx = *I(p.Add(a, v(u(c))+380))
	x = cx
Q:
	if x != cw {
		goto R
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 49576, 8))) = 0
	*I(p.Add(a, v(u(c))+20)) = 11194776
	*I(p.Add(a, v(u(c))+16)) = 24097
	*I(p.Add(a, v(u(c))+8)) = c + 49576
	am = 56
S:
	dO = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c+16784+am, i(0), 8)))))
	cy = *I(p.Add(a, v(u(c))+16))
	m.T0[cy].(func(*base.Module, i, j))(m, c+8, dO)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto T
	}
	bs = am + 64
	if bs != 16440 {
		am = bs
		goto S
	}
	cB = *I(p.Add(a, v(u(c))+20))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 4, 4)))
	if bt == 0 {
		goto U
	}
	cC = *I(p.Add(a, v(u(c))+8))
	m.T0[bt].(func(*base.Module, i))(m, cC)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto V
	}
U:
	dP = *J(p.Add(a, v(u(c))+v(k[30])))
	if dP == 0 {
		by = br
		goto W
	}
	y = Fn52838(m, c+8, 1, 13648)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 11150416
	z = y + 4
	cI = Fn9639(m, z, 1527269, 6)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 49592, 8))) = 0
	*I(p.Add(a, v(u(c))+v(k[31]))) = 11194776
	*I(p.Add(a, v(u(c))+v(k[32]))) = 24097
	*I(p.Add(a, v(u(c))+v(k[30]))) = c + 49592
	ap = 0
X:
	dQ = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c+16840+ap, i(0), 8)))))
	cK = *I(p.Add(a, v(u(c))+v(k[32])))
	m.T0[cK].(func(*base.Module, i, j))(m, c+49576, dQ)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto Y
	}
	bw = ap + 64
	if bw != 16384 {
		ap = bw
		goto X
	}
	cN = *I(p.Add(a, v(u(c))+v(k[31])))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 4, 4)))
	if bx == 0 {
		goto Z
	}
	cO = *I(p.Add(a, v(u(c))+v(k[30])))
	m.T0[bx].(func(*base.Module, i))(m, cO)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto aa
	}
Z:
	dR = *J(p.Add(a, v(u(c))+v(k[33])))
	cR = Fn8127(m, z, dR)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	cT = Fn9639(m, z, 1517566, 19)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
	cV = *I(p.Add(a, v(u(c))+v(k[29])))
	cW = Fn54261(m, z, cV+12)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto b
	}
	c1 = Fn59015(m, y)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	by = 19
W:
	*J(p.Add(a, v(u(c))+v(k[30]))) = 0
	*I(p.Add(a, v(u(c))+20)) = 11194776
	*I(p.Add(a, v(u(c))+16)) = 24097
	*I(p.Add(a, v(u(c))+8)) = c + 49576
	aq = 56
ab:
	dT = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c+392+aq, i(0), 8)))))
	c3 = *I(p.Add(a, v(u(c))+16))
	m.T0[c3].(func(*base.Module, i, j))(m, c+8, dT)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto ac
	}
	bz = aq + 64
	if bz != 16440 {
		aq = bz
		goto ab
	}
	c6 = *I(p.Add(a, v(u(c))+20))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(c6)), 4, 4)))
	if bA == 0 {
		goto ad
	}
	c7 = *I(p.Add(a, v(u(c))+8))
	m.T0[bA].(func(*base.Module, i))(m, c7)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto ae
	}
ad:
	dU = *J(p.Add(a, v(u(c))+v(k[30])))
	if dU == 0 {
		bD = by
		goto af
	}
	A = Fn52838(m, c+8, 1, 13649)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 11150416
	C = A + 4
	db = Fn9639(m, C, 1527269, 6)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 49592, 8))) = 0
	*I(p.Add(a, v(u(c))+v(k[31]))) = 11194776
	*I(p.Add(a, v(u(c))+v(k[32]))) = 24097
	*I(p.Add(a, v(u(c))+v(k[30]))) = c + 49592
	ar = 0
ag:
	dV = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c+448+ar, i(0), 8)))))
	dd = *I(p.Add(a, v(u(c))+v(k[32])))
	m.T0[dd].(func(*base.Module, i, j))(m, c+49576, dV)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto ah
	}
	bB = ar + 64
	if bB != 16384 {
		ar = bB
		goto ag
	}
	dg = *I(p.Add(a, v(u(c))+v(k[31])))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(dg)), 4, 4)))
	if bC == 0 {
		goto ai
	}
	dh = *I(p.Add(a, v(u(c))+v(k[30])))
	m.T0[bC].(func(*base.Module, i))(m, dh)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto aj
	}
ai:
	dW = *J(p.Add(a, v(u(c))+v(k[33])))
	dk = Fn8127(m, C, dW)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto c
	}
	dm = Fn9639(m, C, 1517645, 28)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto c
	}
	do = *I(p.Add(a, v(u(c))+v(k[29])))
	dp = Fn54261(m, C, do+12)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto c
	}
	dy = Fn59015(m, A)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto d
	}
	bD = 55
af:
	*J(p.Add(a, v(u(c))+v(k[30]))) = 0
	*I(p.Add(a, v(u(c))+20)) = 11194776
	*I(p.Add(a, v(u(c))+16)) = 24097
	*I(p.Add(a, v(u(c))+8)) = c + 49576
	av = 56
ak:
	d0 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c+33176+av, i(0), 8)))))
	dA = *I(p.Add(a, v(u(c))+16))
	m.T0[dA].(func(*base.Module, i, j))(m, c+8, d0)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto al
	}
	bE = av + 64
	if bE != 16440 {
		av = bE
		goto ak
	}
	dD = *I(p.Add(a, v(u(c))+20))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(dD)), 4, 4)))
	if bF == 0 {
		goto am
	}
	dE = *I(p.Add(a, v(u(c))+8))
	m.T0[bF].(func(*base.Module, i))(m, dE)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto an
	}
am:
	d1 = *J(p.Add(a, v(u(c))+v(k[30])))
	*U(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = u(d1)
	dH = Fn58181(m, g)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto d
	}
	aw = *I(p.Add(a, v(u(c))+356))
	if aw == 0 {
		goto ao
	}
	*I(p.Add(a, v(u(c))+360)) = aw
	Fn9058(m, aw)
	a = m.M
ao:
	ax = *I(p.Add(a, v(u(c))+368))
	if ax == 0 {
		goto ap
	}
	*I(p.Add(a, v(u(c))+372)) = ax
	Fn9058(m, ax)
	a = m.M
ap:
	ay = *I(p.Add(a, v(u(c))+380))
	if ay == 0 {
		goto aq
	}
	*I(p.Add(a, v(u(c))+384)) = ay
	Fn9058(m, ay)
	a = m.M
aq:
	m.G0 = c + 49600
	return bD
e:
	dx = i(m.ExcTag)
	dZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 356, 4)))
	if as == 0 {
		goto ar
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 360, 4))) = as
	Fn9058(m, as)
	a = m.M
ar:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 368, 4)))
	if at == 0 {
		goto as
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 372, 4))) = at
	Fn9058(m, at)
	a = m.M
as:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4)))
	if au == 0 {
		goto at
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 384, 4))) = au
	Fn9058(m, au)
	a = m.M
at:
	{
		m.ExcTag = u(dx)
		m.ExcVals[0] = v(dZ)
		m.ExcPending = 1
	}
d:
	return 0
a:
	du = i(m.ExcTag)
	dY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dv = Fn58181(m, g)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto e
	}
	{
		m.ExcTag = u(du)
		m.ExcVals[0] = v(dY)
		m.ExcPending = 1
	}
	goto e
q:
	a6 = 0
	e = Fn59055(m, a6, 4096, a6)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto au
	}
	if e == 0 {
		goto av
	}
	a7 = e + 16
	bH = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 8))) = bH
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = bH
	W = e + 24
	b3 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = b3
	*I(p.Add(a, u(a7))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = e
	b4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, W, i(0), 4)))))
	b5 = b4 + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, W, i(0), 4))), u(b5))
av:
	*I(p.Add(a, v(u(c))+192)) = e
	Fn55413(m, c+380, c+192)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto e
	}
	N = N + 1
	goto p
r:
	bP = 0
	bQ = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	bR = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	aK = (bQ | bR<<16) & 131071
	if aK != 0 {
		goto aw
	}
	aL = 147456
ax:
	aM = i(512) << (uint(aJ) % 32) & 130048
	o = aL
	goto s
aw:
	aL = aK | 131072
	goto ax
t:
	aO = base.B2i32(aN != 0) & i(u(o&131072)>>17)
	goto u
x:
	R = Q | 33
	goto y
B:
	aZ = i(512) << (uint(aY) % 32)
	goto C
D:
	T = a1 | 131072
	a3 = i(512) << (uint(a2) % 32) & 130048
	goto E
F:
	bX = i(m.ExcTag)
	dM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 4, 4)))
	if a5 == 0 {
		goto ay
	}
	bZ = *I(p.Add(a, v(u(c))+8))
	m.T0[a5].(func(*base.Module, i))(m, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto az
	}
ay:
	{
		m.ExcTag = u(bX)
		m.ExcVals[0] = v(dM)
		m.ExcPending = 1
	}
	goto a
az:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	goto e
H:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if u(Y) <= u(l2) {
		goto f
	}
	*I(p.Add(a, v(u(c))+372)) = X + l2<<2
	goto f
K:
	bb = ba - X
	bc = bb >> 1
	if u(l2) < u(bc) {
		goto aA
	}
	bd = l2
aB:
	if u(bb) < 2147483644 {
		goto aC
	}
	ab = 1073741823
aD:
	be = Fn55381(m, c+368, ab, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ac = be + a9
	bf = *I(p.Add(a, v(u(c))+368))
	cc = *I(p.Add(a, v(u(c))+372))
	ad = Z << 2
	if ad == 0 {
		goto aE
	}
	base.MemoryFill(m, ac, i(0), ad)
aE:
	ae = cc - bf
	bg = ac - ae
	if ae == 0 {
		goto aF
	}
	base.MemoryCopy(m, bg, bf, ae)
aF:
	*I(p.Add(a, v(u(c))+376)) = be + ab<<2
	*I(p.Add(a, v(u(c))+372)) = ac + ad
	bh = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+368)) = bg
	if bh == 0 {
		goto f
	}
	Fn9058(m, bh)
	a = m.M
	goto f
aA:
	bd = bc
	goto aB
aC:
	ab = bd
	goto aD
i:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if u(t) <= u(l2) {
		goto g
	}
	*I(p.Add(a, v(u(c))+360)) = f + l2<<2
	goto g
N:
	bj = bi - f
	bk = bj >> 1
	if u(l2) < u(bk) {
		goto aG
	}
	bl = l2
aH:
	if u(bj) < 2147483644 {
		goto aI
	}
	ah = 1073741823
aJ:
	if u(ah) < 1073741824 {
		goto aK
	}
	bm = Fn9036(m, 4)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4))) = 9706648
	Fn9040(m, bm, 9706704, 3542)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto i
aK:
	bn = ah << 2
	ai = Fn9055(m, bn)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ai != 0 {
		goto aL
	}
	bo = Fn9036(m, 4)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4))) = 9706628
	Fn9040(m, bo, 9706744, 3542)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto i
aG:
	bl = bk
	goto aH
aI:
	ah = bl
	goto aJ
aL:
	aj = ai + s
	ak = af << 2
	if ak == 0 {
		goto aM
	}
	base.MemoryFill(m, aj, i(0), ak)
aM:
	bp = aj - t<<2
	if s == 0 {
		goto aN
	}
	base.MemoryCopy(m, bp, f, s)
aN:
	*I(p.Add(a, v(u(c))+364)) = ai + bn
	*I(p.Add(a, v(u(c))+360)) = aj + ak
	*I(p.Add(a, v(u(c))+356)) = bp
	if f == 0 {
		goto g
	}
	Fn9058(m, f)
	a = m.M
	goto g
h:
	cp = i(m.ExcTag)
	dN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cq = Fn59015(m, w)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	{
		m.ExcTag = u(cp)
		m.ExcVals[0] = v(dN)
		m.ExcPending = 1
	}
	goto a
R:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 20, 4)))
	Fn59059(m, an)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if bu == 0 {
		goto aO
	}
	ao = bu
aP:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4)))
	Fn59057(m, an, ao)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if bv != 0 {
		ao = bv
		goto aP
	}
aO:
	x = x + 4
	goto Q
T:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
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
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cY = i(m.ExcTag)
	dS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cZ = Fn59015(m, y)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	{
		m.ExcTag = u(cY)
		m.ExcVals[0] = v(dS)
		m.ExcPending = 1
	}
	goto a
Y:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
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
ac:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dr = i(m.ExcTag)
	dX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ds = Fn59015(m, A)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	{
		m.ExcTag = u(dr)
		m.ExcVals[0] = v(dX)
		m.ExcPending = 1
	}
	goto a
ah:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58385(m *base.Module, l0 int32) int32 {
	a := m.M
	var ay, bl, c, az, bm, d, bn, aA, N, bo, bp, ah, bq, R, br, T i
	var aB, aC, aD, bs, bt, ai, U, aE, aj, aF, aG, aH, bu, aI, W, bv i
	var bw, ak, aJ, bx, by, bz, bA, bB, bC, bD, f, bE, al, X, bF, bG i
	var bH, am, bI, bJ, bK, bL, an, bM, bN, ao, bO, bP, bQ, bR, bS, ap i
	var bT, bU, bV, s, bW, Y, aK, aL, aM, bX, bY, aq, Z, aN, ar, aO i
	var aP, aQ, bZ, aR, as, aS, b0, b1, at, aT, b2, b3, b4, b5, b6, b7 i
	var b8, b9, ca, cb, cc, O, aU, aV, cd, aW, aX, ce, cf, cg, ch, ci i
	var cj, t, E, ck, cl, cm, au, av, cn, co, cp, cq, w, x, cr, cs i
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, aY, cD, cE, cF, cG, cH i
	var cI, cJ, cK, cL, cM, cN, cO, aZ, P, a0, cP, a1, a2, cQ, cR, cS i
	var cT, cU, cV, F, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, aa, c6 i
	var c7, c8, a3, e, g, c9, da, db, dc, dd, de, ab, a4, a5, a6, df i
	var dg, dh, di, dj, dk, n, a7, o, y, h, q, G, dl, dm, dn, do i
	var dp, dq, ac, a8, a9, ba, dr, ds, dt, du, dv, dw, r, dx, dy, dz i
	var dA, Q, dB, ad, bb, dC, z, A, dD, ae, bc, C, dE, bd, dF, l i
	var dG, be, dH, dI, dJ, H, dK, dL, dM, dN, dO, K, dP, aw, dQ, dR i
	var bf, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 i
	var d4, d5, d6, af, d7, d8, ax, d9, bg, ea, bh, ag, eb, ec, ed, ee j
	var ef, eg, eh, ei, ej, ek, bi, L, el, em, en, eo, ep, eq, er, es j
	var et, eu, ev, ew, ex, ey, ez, eA, bj, D, bk j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = by, bG, bK, bR, b3, cd, ce, cl, cs, cx, cI, cK, cP, cQ, cX, c2
	_, _, _, _, _, _, _, _ = dL, dN, dQ, dU, dW, dY, d0, d2
	ay = 0
	bl = m.G0
	c = bl - 8592
	m.G0 = c
	az = *I(p.Add(a, base.MemoryEA(m, 0, 18459480, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 168, 4)))
	*I(p.Add(a, v(u(az))+168)) = bm + 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if d == 0 {
		goto u
	}
	bn = *I(p.Add(a, v(u(l0))+44))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 48, 4)))
	d4 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 320, 8)))
	N = *I(p.Add(a, v(u(d))+40))
	d5 = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 408, 8)))
	d6 = *J(p.Add(a, v(u(N))+360))
	af = d4 + (d5 - d6)
	d7 = base.I64_rem_u_s(af, j(100))
	if d7 != 0 {
		goto h
	}
	d8 = Fn7923(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		t = ay
		E = ay
		goto g
	}
	ax = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(296), 8)))))
	d9 = *J(p.Add(a, v(u(d))+304))
	bg = base.I64_div_u_s(d8, j(1000000000))
	if v(bg) <= v(ax+d9) {
		goto h
	}
	ea = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, d, i(296), 8))), base.Ui64(ax), base.Ui64(bg)))
	if ea != ax {
		goto h
	}
	bp = *I(p.Add(a, v(u(d))+40))
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(bp)), 48, 8)))
	ag = *J(p.Add(a, v(u(d))+320))
	if base.B2i32(ag == 0) == 0 {
		goto v
	}
	ah = 0
w:
	bq = i(*B(p.Add(a, v(u(d))+312)))
	if bq != 1 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 4))) = 11200428
	R = Fn15420(m, c+236)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 376, 8))) = 12884917014
	T = 15126
	aB = 0
	aC = *I(p.Add(a, k[34]))
	if aC == aB {
		goto l
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 52, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	if bs == 0 {
		goto l
	}
	bt = Fn11504(m, aD, T)
	a = m.M
	W = bt
m:
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ag
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = ah
	*J(p.Add(a, u(c))) = bh
	*J(p.Add(a, v(u(c))+8)) = af
	bv = Fn9423(m, c+400, 8192, W, c)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		t = R
		E = W
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+88)) = 0
	if u(bv+-1) <= 8190 {
		goto y
	}
	ak = 0
	aZ = ak
	P = ak
	a0 = ak
z:
	cP = base.B2i32(base.I32_extend8_s(P) < 0)
	if base.I32_extend8_s(P) < 0 {
		goto A
	}
	a1 = c + 88
B:
	if base.I32_extend8_s(P) < 0 {
		goto C
	}
	a2 = P & 255
D:
	cQ = Fn9639(m, R, a1, a2)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto E
	}
	cZ = i(*S(p.Add(a, v(u(c))+99)))
	if -1 < cZ {
		goto F
	}
	c0 = *I(p.Add(a, v(u(c))+88))
	c1 = *I(p.Add(a, v(u(c))+96))
	Fn9018(m, c0, c1&2147483647)
	a = m.M
F:
	*I(p.Add(a, v(u(c))+232)) = 11150376
	c2 = Fn59015(m, c+232)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
h:
	c4 = *I(p.Add(a, v(u(d))+36))
	switch c4 + -1 {
	case 0:
		goto G
	case 1:
		goto n
	default:
	}
H:
	dz = Fn58407(m, d, l0)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	Q = dz
I:
	dB = *I(p.Add(a, v(u(d))+228))
	Fn9058(m, dB)
	a = m.M
	ad = 0
	*I(p.Add(a, v(u(d))+228)) = ad
	bb = *I(p.Add(a, v(u(d))+164))
	if bb == ad {
		goto J
	}
	Fn54401(m, bb, 1)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+164)) = 0
J:
	z = 0
	*I(p.Add(a, v(u(d))+184)) = z
	*I(p.Add(a, v(u(d))+104)) = z
	*I(p.Add(a, v(u(d))+96)) = z
	*B(p.Add(a, v(u(d))+180)) = b(z)
	*I(p.Add(a, v(u(d))+224)) = z
	*I(p.Add(a, v(u(d))+216)) = z
	*I(p.Add(a, v(u(d))+176)) = 8
	A = *I(p.Add(a, v(u(d))+284))
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	ae = A + dD
	bc = *I(p.Add(a, v(u(A))+20))
	if bc == z {
		l = ad
		goto o
	}
	C = bc
K:
	if u(ae) < u(C) {
		goto p
	}
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	if u(C+dE) < u(ae) {
		goto p
	}
	l = C
o:
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	if ae == l+dG {
		goto j
	}
	be = ae - l
	*I(p.Add(a, v(u(l))+40)) = be
	if A == l {
		goto j
	}
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	if be != dH {
		goto j
	}
	Fn59057(m, A, l)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
j:
	Fn59059(m, A)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+56)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 296, 4))) = Q
	if Q == 10 {
		goto q
	}
	if Q != 14 {
		goto L
	}
	H = Fn52838(m, c+400, 1, 12866)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 156, 4))) = 432
	*I(p.Add(a, v(u(H))+152)) = 510527
	*I(p.Add(a, u(H))) = 11200404
	dL = Fn9639(m, H+4, 1302946, 71)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto M
	}
	d2 = Fn59017(m, H)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cW = i(m.ExcTag)
	ej = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cX = Fn15421(m, F)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	{
		m.ExcTag = u(cW)
		m.ExcVals[0] = v(ej)
		m.ExcPending = 1
	}
a:
	return 0
N:
	cM = *I(p.Add(a, v(u(c))+92))
	cN = *I(p.Add(a, v(u(c))+88))
	cO = i(*B(p.Add(a, v(u(c))+99)))
	aZ = cM
	P = cO
	a0 = cN
	goto z
O:
	cu = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 395, 1))))
	if -1 < cu {
		goto P
	}
	cv = *I(p.Add(a, v(u(c))+384))
	cw = *I(p.Add(a, v(u(c))+392))
	Fn9018(m, cv, cw&2147483647)
	a = m.M
P:
	*I(p.Add(a, v(u(c))+232)) = 11150376
	cx = Fn59015(m, c+232)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		F = s
		goto e
	}
	cz = i(*S(p.Add(a, v(u(c))+87)))
	if -1 < cz {
		goto Q
	}
	cA = *I(p.Add(a, v(u(c))+76))
	cB = *I(p.Add(a, v(u(c))+84))
	Fn9018(m, cA, cB&2147483647)
	a = m.M
Q:
	cC = 1
	*B(p.Add(a, v(u(d))+312)) = b(cC)
	aY = *I(p.Add(a, k[35]))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = aY
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(aY+-12)), 0, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+cD)), 0, 4))) = cE
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = 9686584
	cF = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 47, 1))))
	if -1 < cF {
		goto R
	}
	cG = *I(p.Add(a, v(u(f))+36))
	cH = *I(p.Add(a, v(u(f))+44))
	Fn9018(m, cG, cH&2147483647)
	a = m.M
R:
	*I(p.Add(a, v(u(f))+4)) = 9686480
	cI = Fn8423(m, f+8)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		F = s
		goto e
	}
	cK = Fn8075(m, f+56)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		F = s
		goto e
	}
	goto h
b:
	cr = i(m.ExcTag)
	eh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cs = Fn15421(m, x)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		F = w
		goto e
	}
	{
		m.ExcTag = u(cr)
		m.ExcVals[0] = v(eh)
		m.ExcPending = 1
	}
	goto a
k:
	cn = i(m.ExcTag)
	eg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	co = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 87, 1))))
	if -1 < co {
		goto S
	}
	cp = *I(p.Add(a, v(u(c))+76))
	cq = *I(p.Add(a, v(u(c))+84))
	Fn9018(m, cp, cq&2147483647)
	a = m.M
S:
	{
		m.ExcTag = u(cn)
		m.ExcVals[0] = v(eg)
		m.ExcPending = 1
	}
	w = au
	x = av
	goto b
g:
	ck = i(m.ExcTag)
	ef = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cl = Fn15421(m, t)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		au = t
		av = E
		goto k
	}
	{
		m.ExcTag = u(ck)
		m.ExcVals[0] = v(ef)
		m.ExcPending = 1
	}
	au = t
	av = E
	goto k
r:
	cd = base.B2i32(base.I32_extend8_s(O) < 0)
	if base.I32_extend8_s(O) < 0 {
		goto T
	}
	aW = c + 384
U:
	if base.I32_extend8_s(O) < 0 {
		goto V
	}
	aX = O & 255
W:
	ce = Fn9639(m, s, aW, aX)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto X
	}
	goto O
Y:
	ca = *I(p.Add(a, v(u(c))+388))
	cb = *I(p.Add(a, v(u(c))+384))
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 395, 1))))
	O = cc
	aU = ca
	aV = cb
	goto r
u:
	Fn58989(m, 206882, 510527, 316)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	eb = base.I64_div_u_s(af*100, ag)
	ah = base.I32_wrap_i64(eb)
	goto w
x:
	f = Fn15420(m, c+88)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 328, 4)))
	if 4 < u(al) {
		goto Z
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(al<<2)), 11197808, 4)))
	bF = Fn9478(m, X)
	a = m.M
	bG = Fn9639(m, f, X, bF)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto aa
	}
	an = X
ab:
	bM = *I(p.Add(a, v(u(d))+40))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 472, 4)))
	if bN == 0 {
		ap = an
		goto ac
	}
	ao = Fn9639(m, f, 1547640, 7)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto ad
	}
	bP = *I(p.Add(a, v(u(d))+40))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 472, 4)))
	bR = Fn28425(m, ao, bQ)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto ae
	}
	ap = ao
ac:
	Fn15195(m, c+76, f+4, c+400)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 4))) = 11200428
	bU = *I(p.Add(a, v(u(c))+76))
	bV = i(*S(p.Add(a, v(u(c))+87)))
	s = Fn15420(m, c+236)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto ag
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 376, 8))) = 12884917013
	Y = 15125
	aK = 0
	aL = *I(p.Add(a, k[34]))
	if aL == aK {
		goto s
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 52, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	if bX == 0 {
		goto s
	}
	bY = Fn11504(m, aM, Y)
	a = m.M
	as = bY
t:
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = ag
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = ah
	if bV < 0 {
		goto ah
	}
	aS = c + 76
ai:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 4))) = aS
	*J(p.Add(a, v(u(c))+32)) = bh
	*J(p.Add(a, v(u(c))+40)) = af
	b0 = Fn9423(m, c+400, 8192, as, c+32)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		t = s
		E = f
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+392)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 384, 8))) = 0
	if u(b0+-1) <= 8190 {
		goto aj
	}
	at = 0
	O = at
	aU = at
	aV = at
	goto r
l:
	ai = aB
	U = -40
ak:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(k[13]))), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(k[14]))), 0, 4)))
	if T < aj {
		goto al
	}
	if T < aE+aj {
		goto am
	}
al:
	aF = U + 4
	if aF != 0 {
		ai = aE + ai
		U = aF
		goto ak
	}
	W = 0
	goto m
am:
	aG = 0
	aH = ai + T - aj
	if aH < aG {
		aI = aG
		goto an
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(aH*24+i(k[36]))), 0, 4)))
	aI = bu
an:
	W = aI
	goto m
y:
	aJ = c + 400
	bx = Fn9478(m, aJ)
	a = m.M
	by = Fn7953(m, c+88, aJ, bx)
	a = m.M
	bz = m.ExcPending
	if bz == 0 {
		goto N
	}
	bA = i(m.ExcTag)
	ec = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 1))))
	if -1 < bB {
		goto ao
	}
	bC = *I(p.Add(a, v(u(c))+88))
	bD = *I(p.Add(a, v(u(c))+96))
	Fn9018(m, bC, bD&2147483647)
	a = m.M
ao:
	{
		m.ExcTag = u(bA)
		m.ExcVals[0] = v(ec)
		m.ExcPending = 1
	}
	F = R
	goto e
Z:
	am = Fn9639(m, f, 1521511, 6)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto ap
	}
	bJ = *I(p.Add(a, v(u(d))+328))
	bK = Fn8119(m, am, bJ)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto aq
	}
	an = am
	goto ab
aa:
	w = X
	x = f
	goto b
ap:
	w = al
	x = f
	goto b
aq:
	w = am
	x = f
	goto b
ad:
	w = an
	x = f
	goto b
ae:
	w = ao
	x = f
	goto b
af:
	w = ap
	x = f
	goto b
ag:
	au = ap
	av = f
	goto k
s:
	aq = aK
	Z = -40
ar:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(Z+i(k[13]))), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(Z+i(k[14]))), 0, 4)))
	if Y < ar {
		goto as
	}
	if Y < aN+ar {
		goto at
	}
as:
	aO = Z + 4
	if aO != 0 {
		aq = aN + aq
		Z = aO
		goto ar
	}
	as = 0
	goto t
at:
	aP = 0
	aQ = aq + Y - ar
	if aQ < aP {
		aR = aP
		goto au
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(aQ*24+i(k[36]))), 0, 4)))
	aR = bZ
au:
	as = aR
	goto t
ah:
	aS = bU
	goto ai
aj:
	aT = c + 400
	b2 = Fn9478(m, aT)
	a = m.M
	b3 = Fn7953(m, c+384, aT, b2)
	a = m.M
	b4 = m.ExcPending
	if b4 == 0 {
		goto Y
	}
	b5 = i(m.ExcTag)
	ed = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 395, 1))))
	if -1 < b6 {
		goto av
	}
	b7 = *I(p.Add(a, v(u(c))+384))
	b8 = *I(p.Add(a, v(u(c))+392))
	Fn9018(m, b7, b8&2147483647)
	a = m.M
av:
	{
		m.ExcTag = u(b5)
		m.ExcVals[0] = v(ed)
		m.ExcPending = 1
	}
	t = s
	E = f
	goto g
X:
	cg = i(m.ExcTag)
	ee = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ch = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 395, 1))))
	if -1 < ch {
		goto aw
	}
	ci = *I(p.Add(a, v(u(c))+384))
	cj = *I(p.Add(a, v(u(c))+392))
	Fn9018(m, ci, cj&2147483647)
	a = m.M
aw:
	{
		m.ExcTag = u(cg)
		m.ExcVals[0] = v(ee)
		m.ExcPending = 1
	}
	t = s
	E = f
	goto g
T:
	aW = aV
	goto U
V:
	aX = aU
	goto W
E:
	cS = i(m.ExcTag)
	ei = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cT = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 1))))
	if -1 < cT {
		goto ax
	}
	cU = *I(p.Add(a, v(u(c))+88))
	cV = *I(p.Add(a, v(u(c))+96))
	Fn9018(m, cU, cV&2147483647)
	a = m.M
ax:
	{
		m.ExcTag = u(cS)
		m.ExcVals[0] = v(ei)
		m.ExcPending = 1
	}
	F = R
	goto e
A:
	a1 = a0
	goto B
C:
	a2 = aZ
	goto D
q:
	m.G0 = c + 8592
	return l0
ay:
	*I(p.Add(a, v(u(d))+36)) = 3
	goto H
n:
	dx = Fn58395(m, d, l0)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+36)) = 1
	Q = dx
	goto I
G:
	ek = *J(p.Add(a, v(u(N))+408))
	c5 = *I(p.Add(a, v(u(d))+284))
	aa = Fn58792(m, N, ek, c+64, c5)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+56)) = aa
	if aa == 0 {
		*J(p.Add(a, v(u(N))+408)) = 0
		c7 = *I(p.Add(a, v(u(d))+4))
		*I(p.Add(a, v(u(l0))+56)) = c7
		*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 296, 4))) = 10
		goto q
	}
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	*J(p.Add(a, v(u(d))+48)) = bi
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 2, 1))))
	if c8&64 != 0 {
		goto az
	}
	a3 = 3
aA:
	e = aa + a3
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if g == 255 {
		goto aB
	}
	if -1 < base.I32_extend8_s(g) {
		n = g
		goto c
	}
	if 191 < u(g) {
		goto aC
	}
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	n = g<<8&16128 | c9
c:
	bk = base.I64_extend_i32_u(n)
aD:
	*J(p.Add(a, v(u(d))+64)) = bk
	if v(bi) < 36028797018963968 {
		goto ay
	}
	*I(p.Add(a, v(u(d))+36)) = 2
	goto n
aB:
	a7 = 1
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	L = base.I64_extend_i32_u(o) & 255
	if 0 <= o {
		D = L
		y = a7
		goto f
	}
	if 4294967231 < u(o) {
		goto aE
	}
	el = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	D = L<<8&16128 | el
	y = 2
f:
	h = e + a7 + y
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	G = q & 255
	if -1 < q {
		r = G
		goto d
	}
	if 4294967231 < u(q) {
		goto aF
	}
	dl = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 1))))
	r = G<<8&16128 | dl
d:
	bk = D<<32 | base.I64_extend_i32_u(r)
	goto aD
az:
	a3 = 4
	goto aA
aC:
	if !(223 < u(g)) {
		da = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
		db = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
		n = da<<8 | g<<16&2031616 | db
		goto c
	}
	if !(239 < u(g)) {
		dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
		dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
		de = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
		n = dc<<16 | g<<24&251658240 | dd<<8 | de
		goto c
	}
	if !(247 < u(g)) {
		ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 4)))
		a4 = 24
		a5 = 65280
		a6 = 8
		n = ab<<(uint(a4)%32) | ab&a5<<(uint(a6)%32) | (i(u(ab)>>(uint(a6)%32))&a5 | i(u(ab)>>(uint(a4)%32)))
		goto c
	}
	if !(251 < u(g)) {
		df = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
		n = g<<8 | df | -1024
		goto c
	}
	if g != 254 {
		dg = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
		dh = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
		n = g<<16 | dg<<8 | dh | -131072
		goto c
	}
	di = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	n = di<<16 | dj<<8 | dk | -16777216
	goto c
aE:
	if !(4294967263 < u(o)) {
		em = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
		en = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
		D = em<<8 | L<<16&2031616 | en
		y = 3
		goto f
	}
	if 4294967279 < u(o) {
		goto aG
	}
	eo = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	ep = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	eq = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	bj = eo<<16 | L<<24&251658240 | ep<<8 | eq
aH:
	D = bj
	y = 4
	goto f
aG:
	if !(4294967287 < u(o)) {
		er = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
		es = j(*B(p.Add(a, v(u(e))+2)))
		et = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
		eu = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))))
		D = er<<16 | es<<24 | et<<8 | eu
		y = 5
		goto f
	}
	if !(4294967291 < u(o)) {
		ev = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
		D = L<<8 | ev | 4294966272
		y = 2
		goto f
	}
	if !(4294967293 < u(o)) {
		ew = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
		ex = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
		D = L<<16 | ew<<8 | ex | 4294836224
		y = 3
		goto f
	}
	ey = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	ez = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	eA = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	bj = ey<<16 | ez<<8 | eA | 4278190080
	goto aH
aF:
	if !(4294967263 < u(q)) {
		dm = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 1))))
		dn = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))))
		r = dm<<8 | G<<16&2031616 | dn
		goto d
	}
	if !(4294967279 < u(q)) {
		do = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 1))))
		dp = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))))
		dq = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 3, 1))))
		r = do<<16 | G<<24&251658240 | dp<<8 | dq
		goto d
	}
	if !(4294967287 < u(q)) {
		ac = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 4)))
		a8 = 24
		a9 = 65280
		ba = 8
		r = ac<<(uint(a8)%32) | ac&a9<<(uint(ba)%32) | (i(u(ac)>>(uint(ba)%32))&a9 | i(u(ac)>>(uint(a8)%32)))
		goto d
	}
	if !(4294967291 < u(q)) {
		dr = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 1))))
		r = G<<8 | dr | -1024
		goto d
	}
	if !(4294967293 < u(q)) {
		ds = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 1))))
		dt = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))))
		r = G<<16 | ds<<8 | dt | -131072
		goto d
	}
	du = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 1))))
	dv = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))))
	dw = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 3, 1))))
	r = du<<16 | dv<<8 | dw | -16777216
	goto d
aI:
	l = ad
	goto o
p:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	Fn59057(m, A, C)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if bd != 0 {
		C = bd
		goto K
	}
	goto aI
L:
	K = Fn52838(m, c+400, 1, 12867)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 156, 4))) = 437
	*I(p.Add(a, v(u(K))+152)) = 510527
	*I(p.Add(a, u(K))) = 11200404
	aw = K + 4
	dQ = Fn9639(m, aw, 1476474, 7)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto i
	}
	bf = Fn59013(m, Q)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto i
	}
	dT = Fn9478(m, bf)
	a = m.M
	dU = Fn9639(m, aw, bf, dT)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto i
	}
	dW = Fn9639(m, aw, 1239731, 14)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto i
	}
	d0 = Fn59017(m, K)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.ExcPending = 0
	m.G0 = c
	dN = Fn59017(m, H)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.ExcPending = 0
	m.G0 = c
	dY = Fn59017(m, K)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58485(m *base.Module, l0 int32, l1 int32) {
	var f u
	a := m.M
	var bv, d, r, ad, ae, bw, e, bx, by, bz, bA, bB, bC, bD, bE, bF i
	var bG, s, bH, t, w, af, ag, ah, bI, bJ, x, bK, bL, bM, ai, aj i
	var ak, bN, al, bO, bP, bQ, bR, am, bS, an, y, ao, ap, bT, bU, z i
	var bV, bW, bX, aq, ar, bY, h, as, bZ, A, at, b0, b1, b2, C, b3 i
	var b4, b5, b6, b7, b8, au, b9, ca, cb, av, cc, aw, D, ax, ay, cd i
	var ce, E, cf, cg, ch, az, aA, ci, l, aB, cj, F, aC, ck, cl, cm i
	var G, cn, co, cp, cq, cr, cs, aD, ct, aE, cu, aF, H, aG, aH, cv i
	var cw, K, cx, cy, cz, aI, aJ, cA, cB, cC, cD, cE, cF, cG, cH, cI i
	var cJ, aK, cK, cL, cM, cN, cO, cP, cQ, L, aL, cR, aM, aN, N, aO i
	var cS, aP, aQ, O, aR, cT, aS, aT, P, aU, cU, aV, aW, Q, aX, cV i
	var aY, aZ, R, a0, cW, a1, a2, S, a3, cX, a4, a5, T, a6, cY, a7 i
	var a8, W, a9, cZ, ba, bb, X, bc, c0, bd, be, c1, c2, c3, c4, bf i
	var bg, c5, c6, c7, c8, c9, da, bh, db, dc, dd, de, df, dg, dh, di i
	var dj, dk, dl, dm, dn, do, dp, dq, Y, bi, dr, ds, dt, bj, du, dv i
	var dw, dx, dy, dz, dA, dB, dC, Z, dD, dE, dF, dG, dH, dI, dJ, dK i
	var c, bk, dL, dM, q, dN, dO, o, g, bl, dP, dQ, dR, bm i
	var n, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 j
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em j
	var en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, bn j
	var eC, aa, eD, bo, bp, eE, eF, eG, eH, eI, bq, eJ, ab, eK, br, bs j
	var bt, eL, eM, eN, eO, eP, b, eQ, bu, eR, eS, eT, eU, eV, eW, ac j
	var eX, eY, eZ, e0 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = bI, bM, bO, bT, bW, bX, b1, cd, cf, cg, cl, cv, cx, cz
	bv = m.G0
	d = bv - 4208
	m.G0 = d
	base.MemoryFill(m, d+24, i(0), i(4096))
	r = 56
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24+r)), 0, 8))) = 0
	ad = r + 64
	if ad != 4152 {
		r = ad
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4120, 4))) = 0
	base.MemoryFill(m, d+4128, i(0), i(40))
	if 337 <= l0 {
		goto f
	}
	ae = l0 * 24
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 14862396, 1))))
	if bw&2 == 0 {
		goto g
	}
	n = 0
	e = 0
	switch l0 + -253 {
	case 0:
		goto h
	case 1:
		goto i
	case 2, 3, 4, 5, 6, 7, 8, 10, 19, 20, 22, 23, 24, 25, 26, 27, 28, 29, 42, 51:
		goto d
	case 9:
		goto j
	case 11:
		goto k
	case 12:
		goto l
	case 13:
		goto m
	case 14:
		goto n
	case 15:
		goto o
	case 16:
		goto p
	case 17:
		goto q
	case 18:
		goto r
	case 21:
		goto s
	case 30:
		goto t
	case 31:
		goto u
	case 32:
		goto v
	case 33, 34, 35, 36, 37, 38, 39, 40, 41:
		c = e
		b = n
		goto a
	case 43:
		goto w
	case 44:
		goto x
	case 45:
		goto y
	case 46:
		goto z
	case 47:
		goto A
	case 48:
		goto B
	case 49:
		goto C
	case 50:
		goto D
	case 52:
		goto E
	case 53:
		goto F
	default:
	}
	switch l0 + -22 {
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
	case 5, 6:
		goto d
	case 7:
		goto L
	case 8:
		goto M
	case 9:
		goto N
	case 10:
		goto O
	case 11:
		goto P
	case 12:
		goto Q
	case 13:
		goto R
	case 14:
		goto S
	case 15:
		goto T
	case 16:
		goto U
	case 17:
		goto V
	case 18:
		goto W
	case 19:
		goto X
	case 20:
		goto Y
	case 21:
		goto Z
	case 22:
		goto aa
	case 23:
		goto ab
	case 24:
		goto ac
	case 25:
		goto ad
	default:
	}
	switch l0 + -145 {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	default:
	case 5:
		goto ah
	case 6:
		goto ai
	case 7:
		goto aj
	case 8:
		goto ak
	case 22:
		goto al
	case 25:
		goto am
	case 42:
		goto an
	case 43:
		goto ao
	case 44:
		goto ap
	case 45:
		goto aq
	case 46:
		goto ar
	case 47:
		goto as
	case 48:
		goto at
	case 49:
		goto au
	case 50:
		goto av
	case 51:
		goto aw
	case 52:
		goto ax
	case 53:
		goto ay
	case 54:
		goto az
	}
d:
	Fn58989(m, 0, 510573, 2002)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 897066, 510573, 1626)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 811844, 510573, 1448)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	switch l1 + -1 {
	case 0:
		goto aA
	case 1:
		goto aB
	case 2:
		goto aC
	default:
	case 4:
		goto aD
	}
c:
	m.G0 = d + 4208
	return
M:
	dK = 0
	eP = j(*U(p.Add(a, base.MemoryEA(m, 0, 18471944, 4))))
	c = dK
	b = eP
	goto a
i:
	dI = 0
	eO = j(*U(p.Add(a, base.MemoryEA(m, 0, 18407540, 4))))
	c = dI
	b = eO
	goto a
h:
	dH = 0
	eN = j(*U(p.Add(a, base.MemoryEA(m, 0, 18407532, 4))))
	c = dH
	b = eN
	goto a
aw:
	dF = 0
	dG = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	eM = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, dG, i(1704), 8)))))
	c = dF
	b = eM
	goto a
av:
	dD = 0
	dE = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	eL = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, dE, i(1696), 8)))))
	c = dD
	b = eL
	goto a
ar:
	dC = 0
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	eI = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, Z, i(2856), 8)))))
	bq = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, Z, i(64), 8)))))
	if -1 < bq {
		ab = bq
		goto aE
	}
	eJ = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, Z, i(72), 8)))))
	ab = eJ
aE:
	eK = base.I64_div_u_s(ab, j(496))
	br = ab + eK<<4 + 12
	bs = br - eI
	if v(br) < v(bs) {
		goto aF
	}
	bt = bs
aG:
	c = dC
	b = bt
	goto a
ao:
	dA = 0
	dB = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	eH = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, dB, i(2856), 8)))))
	c = dA
	b = eH
	goto a
au:
	eG = Fn53696(m)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto b
	}
	c = e
	b = eG
	goto a
at:
	eF = Fn53695(m)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto b
	}
	c = e
	b = eF
	goto a
as:
	dw = 0
	dx = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	eE = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, dx, i(448), 8)))))
	c = dw
	b = eE
	goto a
aq:
	du = 0
	dv = *I(p.Add(a, base.MemoryEA(m, 0, 18408980, 4)))
	bo = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, dv, i(40), 8)))))
	if bo == 9223372036854775807 {
		goto aH
	}
	bp = bo & -512
aI:
	c = du
	b = bp
	goto a
ap:
	dt = 0
	bj = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	bn = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, bj, i(64), 8)))))
	if -1 < bn {
		aa = bn
		goto aJ
	}
	eC = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, bj, i(72), 8)))))
	aa = eC
aJ:
	eD = base.I64_div_u_s(aa, j(496))
	c = dt
	b = aa + eD<<4 + 12
	goto a
an:
	dr = 0
	ds = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	eB = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, ds, i(896), 8)))))
	c = dr
	b = eB
	goto a
s:
	Y = 0
	bi = *I(p.Add(a, base.MemoryEA(m, 0, 18459480, 4)))
	if bi == Y {
		c = Y
		b = n
		goto a
	}
	eA = j(*U(p.Add(a, base.MemoryEA(m, v(u(bi)), 168, 4))))
	c = Y
	b = eA
	goto a
r:
	dp = 0
	dq = *I(p.Add(a, base.MemoryEA(m, 0, 18410876, 4)))
	ez = j(*U(p.Add(a, base.MemoryEA(m, v(u(dq)), 0, 4))))
	c = dp
	b = ez
	goto a
q:
	dn = 0
	do = *I(p.Add(a, base.MemoryEA(m, 0, 18410876, 4)))
	ey = base.AtomicLoad64_32u(m, do, i(28))
	c = dn
	b = ey
	goto a
p:
	dl = 0
	dm = *I(p.Add(a, base.MemoryEA(m, 0, 18410876, 4)))
	ex = base.AtomicLoad64_32u(m, dm, i(52))
	c = dl
	b = ex
	goto a
o:
	dj = 0
	dk = *I(p.Add(a, base.MemoryEA(m, 0, 18410876, 4)))
	ew = base.AtomicLoad64_32u(m, dk, i(48))
	c = dj
	b = ew
	goto a
n:
	dh = 0
	di = *I(p.Add(a, base.MemoryEA(m, 0, 18410876, 4)))
	ev = base.AtomicLoad64_32u(m, di, i(44))
	c = dh
	b = ev
	goto a
m:
	df = 0
	dg = *I(p.Add(a, base.MemoryEA(m, 0, 18410876, 4)))
	eu = base.AtomicLoad64_32u(m, dg, i(40))
	c = df
	b = eu
	goto a
l:
	dd = 0
	de = *I(p.Add(a, base.MemoryEA(m, 0, 18410876, 4)))
	et = base.AtomicLoad64_32u(m, de, i(36))
	c = dd
	b = et
	goto a
k:
	db = 0
	dc = *I(p.Add(a, base.MemoryEA(m, 0, 18410876, 4)))
	es = base.AtomicLoad64_32u(m, dc, i(32))
	c = db
	b = es
	goto a
j:
	bh = 0
	er = base.AtomicLoad64_32u(m, bh, i(18405944))
	c = bh
	b = er
	goto a
am:
	c9 = Fn58488(m)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto b
	}
	c = e
	b = base.I64_extend_i32_u(c9)
	goto a
al:
	c7 = 0
	c8 = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	eq = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c8, i(112), 8)))))
	c = c7
	b = eq
	goto a
J:
	c6 = 0
	ep = j(*U(p.Add(a, base.MemoryEA(m, 0, 18472348, 4))))
	c = c6
	b = ep
	goto a
K:
	bf = 0
	bg = *I(p.Add(a, base.MemoryEA(m, 0, 18472348, 4)))
	if bg == bf {
		c = bf
		b = n
		goto a
	}
	c5 = 0
	em = *J(p.Add(a, k[37]))
	en = base.I64_div_s(em, j(1000))
	eo = base.I64_div_s(en, base.I64_extend_i32_u(bg))
	c = c5
	b = eo
	goto a
I:
	c3 = 0
	c4 = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	ek = *J(p.Add(a, base.MemoryEA(m, v(u(c4)), 98536, 8)))
	el = base.I64_div_s(ek, j(1000000))
	c = c3
	b = el
	goto a
H:
	c2 = 0
	ei = *J(p.Add(a, base.MemoryEA(m, 0, 18472216, 8)))
	ej = base.I64_div_s(ei, j(1000))
	c = c2
	b = ej
	goto a
G:
	c1 = 0
	eh = j(*I(p.Add(a, base.MemoryEA(m, 0, 18472480, 4))))
	c = c1
	b = eh
	goto a
F:
	X = 39672
	bc = 0
aK:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(X+i(k[38]))), 0, 4)))
	bd = c0 + bc
	be = X + 64
	if be != 43768 {
		X = be
		bc = bd
		goto aK
	}
	c = 0
	b = base.I64_extend_i32_u(bd)
	goto a
E:
	W = 35508
	a9 = 0
aL:
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(W+i(k[38]))), 0, 4)))
	ba = cZ + a9
	bb = W + 64
	if bb != 39604 {
		W = bb
		a9 = ba
		goto aL
	}
	c = 0
	b = base.I64_extend_i32_u(ba)
	goto a
D:
	T = 23016
	a6 = 0
aM:
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(T+i(k[38]))), 0, 4)))
	a7 = cY + a6
	a8 = T + 64
	if a8 != 27112 {
		T = a8
		a6 = a7
		goto aM
	}
	c = 0
	b = base.I64_extend_i32_u(a7)
	goto a
C:
	S = 27180
	a3 = 0
aN:
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(k[38]))), 0, 4)))
	a4 = cX + a3
	a5 = S + 64
	if a5 != 31276 {
		S = a5
		a3 = a4
		goto aN
	}
	c = 0
	b = base.I64_extend_i32_u(a4)
	goto a
B:
	R = 31344
	a0 = 0
aO:
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(R+i(k[38]))), 0, 4)))
	a1 = cW + a0
	a2 = R + 64
	if a2 != 35440 {
		R = a2
		a0 = a1
		goto aO
	}
	c = 0
	b = base.I64_extend_i32_u(a1)
	goto a
A:
	Q = 18852
	aX = 0
aP:
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(Q+i(k[38]))), 0, 4)))
	aY = cV + aX
	aZ = Q + 64
	if aZ != 22948 {
		Q = aZ
		aX = aY
		goto aP
	}
	c = 0
	b = base.I64_extend_i32_u(aY)
	goto a
z:
	P = 6360
	aU = 0
aQ:
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(k[38]))), 0, 4)))
	aV = cU + aU
	aW = P + 64
	if aW != 10456 {
		P = aW
		aU = aV
		goto aQ
	}
	c = 0
	b = base.I64_extend_i32_u(aV)
	goto a
y:
	O = 10524
	aR = 0
aR:
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(O+i(k[38]))), 0, 4)))
	aS = cT + aR
	aT = O + 64
	if aT != 14620 {
		O = aT
		aR = aS
		goto aR
	}
	c = 0
	b = base.I64_extend_i32_u(aS)
	goto a
x:
	N = 14688
	aO = 0
aS:
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(N+i(k[38]))), 0, 4)))
	aP = cS + aO
	aQ = N + 64
	if aQ != 18784 {
		N = aQ
		aO = aP
		goto aS
	}
	c = 0
	b = base.I64_extend_i32_u(aP)
	goto a
w:
	L = 2196
	aL = 0
aT:
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(L+i(k[38]))), 0, 4)))
	aM = cR + aL
	aN = L + 64
	if aN != 6292 {
		L = aN
		aL = aM
		goto aT
	}
	c = 0
	b = base.I64_extend_i32_u(aM)
	goto a
L:
	cQ = 0
	eg = j(*U(p.Add(a, base.MemoryEA(m, 0, 14870616, 4))))
	c = cQ
	b = eg
	goto a
v:
	cP = 0
	ef = j(*U(p.Add(a, base.MemoryEA(m, 0, 14870640, 4))))
	c = cP
	b = ef
	goto a
u:
	cO = 0
	ee = j(*U(p.Add(a, base.MemoryEA(m, 0, 18471416, 4))))
	c = cO
	b = ee
	goto a
t:
	cN = 0
	ed = j(*U(p.Add(a, base.MemoryEA(m, 0, 18471284, 4))))
	c = cN
	b = ed
	goto a
az:
	cM = 0
	ec = j(*U(p.Add(a, base.MemoryEA(m, 0, 18470748, 4))))
	c = cM
	b = ec
	goto a
ay:
	cL = 0
	eb = j(*U(p.Add(a, base.MemoryEA(m, 0, 18470616, 4))))
	c = cL
	b = eb
	goto a
ax:
	cK = 0
	ea = j(*U(p.Add(a, base.MemoryEA(m, 0, 18471152, 4))))
	c = cK
	b = ea
	goto a
ak:
	d9 = j(*I(p.Add(a, base.MemoryEA(m, 0, 18471020, 4))))
	c = 1
	b = d9
	goto a
aj:
	d8 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, i(0), i(18411776), 8)))))
	c = 1
	b = d8
	goto a
ai:
	aK = 0
	d7 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, aK, i(18411768), 8)))))
	c = aK
	b = d7
	goto a
ah:
	cJ = 0
	d6 = *J(p.Add(a, base.MemoryEA(m, 0, 18470888, 8)))
	c = cJ
	b = d6
	goto a
ag:
	cI = 0
	d5 = j(*U(p.Add(a, base.MemoryEA(m, 0, 18424820, 4))))
	c = cI
	b = d5
	goto a
af:
	cH = 0
	d4 = j(*U(p.Add(a, base.MemoryEA(m, 0, 18424828, 4))))
	c = cH
	b = d4
	goto a
ae:
	cG = 0
	d3 = j(*U(p.Add(a, base.MemoryEA(m, 0, 18424824, 4))))
	c = cG
	b = d3
	goto a
ad:
	cF = 0
	d2 = j(*U(p.Add(a, base.MemoryEA(m, 0, 18470484, 4))))
	c = cF
	b = d2
	goto a
ac:
	cE = 0
	d1 = j(*U(p.Add(a, base.MemoryEA(m, 0, 18472076, 4))))
	c = cE
	b = d1
	goto a
ab:
	Fn53698(m, d+24)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	d0 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(4128), 8)))))
	c = e
	b = d0
	goto a
aa:
	Fn53698(m, d+24)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	dZ = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(4136), 8)))))
	c = e
	b = dZ
	goto a
Z:
	Fn53698(m, d+24)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	dY = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(4144), 8)))))
	c = e
	b = dY
	goto a
Y:
	aE = 0
	cu = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if cu == aE {
		c = aE
		b = n
		goto a
	}
	aF = 0
	H = 8880
	aG = aF
	aH = aF
aU:
	f++
	if f&8191 == 0 {
		base.SpinRelax()
	}
	cv = 0
	cw = *I(p.Add(a, k[21]))
	K = cw + H
	cx = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, K+136, i(0), 4)))))
	cy = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, K+72, i(0), 4)))))
	cz = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, K, i(0), 4)))))
	aI = cy + aH
	aJ = aG + 1
	cA = *I(p.Add(a, k[39]))
	if u(aJ) < u(cA) {
		H = H + 9120
		aG = aJ
		aH = aI
		goto aU
	}
	c = 0
	b = base.I64_extend_i32_u(aI)
	goto a
X:
	l = d + 12
	aB = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d+20)), 0, 4))) = aB
	cj = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if cj == aB {
		goto aV
	}
	F = 9036
	aC = 0
aW:
	f++
	if f&8191 == 0 {
		base.SpinRelax()
	}
	ck = *I(p.Add(a, u(l)))
	cl = 0
	cm = *I(p.Add(a, k[21]))
	G = cm + F
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(k[40]))), 0, 4)))
	*I(p.Add(a, u(l))) = ck + cn
	co = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, G, i(0), 4)))))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(G+i(k[41]))), 0, 4)))
	*I(p.Add(a, v(u(l))+8)) = cp + cq
	cr = *I(p.Add(a, v(u(l))+4))
	cs = *I(p.Add(a, k[18]))
	*I(p.Add(a, v(u(l))+4)) = cr + co*cs
	aD = aC + 1
	ct = *I(p.Add(a, k[39]))
	if u(aD) < u(ct) {
		F = F + 9120
		aC = aD
		goto aW
	}
aV:
	dX = j(*U(p.Add(a, v(u(d))+20)))
	c = e
	b = dX
	goto a
W:
	av = 0
	cc = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if cc == av {
		c = av
		b = n
		goto a
	}
	aw = 0
	D = 8880
	ax = aw
	ay = aw
aX:
	f++
	if f&8191 == 0 {
		base.SpinRelax()
	}
	cd = 0
	ce = *I(p.Add(a, k[21]))
	E = ce + D
	cf = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E+136, i(0), 4)))))
	cg = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E+72, i(0), 4)))))
	ch = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E, i(0), 4)))))
	az = ch + ay
	aA = ax + 1
	ci = *I(p.Add(a, k[39]))
	if u(aA) < u(ci) {
		D = D + 9120
		ax = aA
		ay = az
		goto aX
	}
	c = 0
	b = base.I64_extend_i32_u(az)
	goto a
V:
	h = d + 12
	as = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d+20)), 0, 4))) = as
	bZ = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if bZ == as {
		goto aY
	}
	A = 9036
	at = 0
aZ:
	f++
	if f&8191 == 0 {
		base.SpinRelax()
	}
	b0 = *I(p.Add(a, u(h)))
	b1 = 0
	b2 = *I(p.Add(a, k[21]))
	C = b2 + A
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(k[40]))), 0, 4)))
	*I(p.Add(a, u(h))) = b0 + b3
	b4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4)))))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(k[41]))), 0, 4)))
	*I(p.Add(a, v(u(h))+8)) = b5 + b6
	b7 = *I(p.Add(a, v(u(h))+4))
	b8 = *I(p.Add(a, k[18]))
	*I(p.Add(a, v(u(h))+4)) = b7 + b4*b8
	au = at + 1
	b9 = *I(p.Add(a, k[39]))
	if u(au) < u(b9) {
		A = A + 9120
		at = au
		goto aZ
	}
aY:
	ca = *I(p.Add(a, v(u(d))+16))
	cb = *I(p.Add(a, v(u(d))+12))
	c = e
	b = base.I64_extend_i32_u(ca + cb)
	goto a
U:
	am = 0
	bS = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if bS == am {
		c = am
		b = n
		goto a
	}
	an = 0
	y = 8880
	ao = an
	ap = an
a0:
	f++
	if f&8191 == 0 {
		base.SpinRelax()
	}
	bT = 0
	bU = *I(p.Add(a, k[21]))
	z = bU + y
	bV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z+136, i(0), 4)))))
	bW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z+72, i(0), 4)))))
	bX = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4)))))
	aq = bV + ap
	ar = ao + 1
	bY = *I(p.Add(a, k[39]))
	if u(ar) < u(bY) {
		y = y + 9120
		ao = ar
		ap = aq
		goto a0
	}
	c = 0
	b = base.I64_extend_i32_u(aq)
	goto a
T:
	s = 0
	bH = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if bH == s {
		al = s
		goto a1
	}
	t = 0
	w = 8880
	af = t
	ag = t
	ah = t
a2:
	f++
	if f&8191 == 0 {
		base.SpinRelax()
	}
	bI = 0
	bJ = *I(p.Add(a, k[21]))
	x = bJ + w
	bK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x+136, i(0), 4)))))
	bL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x+72, i(0), 4)))))
	bM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4)))))
	ai = bK + af
	aj = bL + ag
	ak = ah + 1
	bN = *I(p.Add(a, k[39]))
	if u(ak) < u(bN) {
		w = w + 9120
		af = ai
		ag = aj
		ah = ak
		goto a2
	}
	al = aj + ai
a1:
	bO = 0
	bP = *I(p.Add(a, k[42]))
	bQ = *I(p.Add(a, k[18]))
	bR = base.I32_div_u_s(bP, bQ)
	c = s
	b = base.I64_extend_i32_u(bR - al)
	goto a
S:
	bD = 0
	bE = *I(p.Add(a, base.MemoryEA(m, 0, 18514184, 4)))
	bF = *I(p.Add(a, k[18]))
	bG = base.I32_div_u_s(bE, bF)
	c = bD
	b = base.I64_extend_i32_u(bG)
	goto a
R:
	Fn53698(m, d+24)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	dW = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 4168, 8)))
	c = e
	b = dW
	goto a
Q:
	Fn53698(m, d+24)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	dV = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(4160), 8)))))
	c = e
	b = dV
	goto a
P:
	bA = 0
	dU = j(*U(p.Add(a, base.MemoryEA(m, 0, 18471680, 4))))
	c = bA
	b = dU
	goto a
O:
	bz = 0
	dT = j(*U(p.Add(a, base.MemoryEA(m, 0, 18471548, 4))))
	c = bz
	b = dT
	goto a
N:
	Fn53698(m, d+24)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	dS = Fn58487(m, d+24)
	a = m.M
	by = m.ExcPending
	if by == 0 {
		c = e
		b = dS
		goto a
	}
b:
	return
aH:
	bp = 0
	goto aI
aF:
	bt = 0
	goto aG
aC:
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>3)&536870908)), 18427020, 4)))
	if i(u(dP)>>(uint(l0)%32))&1 != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0*96)), 18427152, 8))) = 0
	goto c
aD:
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>3)&536870908)), 18427020, 4)))
	if i(u(dN)>>(uint(l0)%32))&1 == 0 {
		goto c
	}
	dO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae+i(k[43]))), 0, 1))))
	if dO&8 == 0 {
		goto a3
	}
	o = l0 * 96
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, o, i(18427096), 8))), v(b))
	eS = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 18427104, 8)))
	if b <= eS {
		goto a4
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(o+i(k[44]))), 0, 8))) = b
a4:
	eT = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 18427112, 8)))
	if eT <= b {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(o+i(k[45]))), 0, 8))) = b
	goto c
aB:
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(l0)>>3)&536870908)), 18427020, 4)))
	if i(u(dL)>>(uint(l0)%32))&1 == 0 {
		goto c
	}
	Fn58485(m, l0, 5)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto b
	}
	q = l0 * 96
	bu = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, q, i(18427096), 8)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 18427152, 8))) = bu
	eR = *J(p.Add(a, v(u(q))+v(k[46])))
	*J(p.Add(a, v(u(q))+v(k[46]))) = bu + eR
	goto c
aA:
	bk = l0 * 96
	eQ = *J(p.Add(a, base.MemoryEA(m, v(u(bk)), 18427120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bk)), 18427144, 8))) = b - eQ
	goto c
a3:
	g = l0 * 96
	eU = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 18427120, 8)))
	eV = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 18427144, 8)))
	eW = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 18427152, 8)))
	ac = b - (eU + eV) + eW
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, g, i(18427096), 8))), v(ac))
	eX = *J(p.Add(a, v(u(g))+v(k[44])))
	if ac <= eX {
		goto a5
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g+i(k[44]))), 0, 8))) = ac
a5:
	if c == 0 {
		goto c
	}
	bm = g + i(k[47])
	bl = g + 18427072
	eY = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, bl, i(24), 8)))))
	eZ = *J(p.Add(a, base.MemoryEA(m, v(u(bm)), 40, 8)))
	if eZ <= eY {
		goto c
	}
	e0 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, bl, i(24), 8)))))
	*J(p.Add(a, v(u(bm))+40)) = e0
	goto c
}
func Fn58810(m *base.Module, l0 int32) {
	a := m.M
	var g, bx, c, ar, by, bz, as, at, bA, bB, au, bC, av, aw, bD, bE i
	var bF, d, S, y, ax, ay, bG, bH, bI, az, aA, bJ, bK, bL, T, bM i
	var bN, bO, bP, bQ, bR, bS, n, bT, aB, aC, bU, bV, aD, bW, aE, aF i
	var bX, bY, bZ, z, e, W, A, aG, aH, b0, b1, b2, aI, aJ, b3, b4 i
	var b5, X, b6, b7, b8, aK, N, aL, aM, aN, aO, O, aP, aQ, aR, P i
	var b9, aS, ca, cb, Y, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, aT i
	var cm, cn, Q, co, cp, cq, cr, aU, cs, ct, aV, Z, cu, aW, aX, F i
	var aa, cv, cw, ab, cx, cy, cz, cA, cB, cC, cD, G, cE, cF, cG, cH i
	var cI, cJ, cK, aY, aZ, cL, cM, cN, ac, a0, R, ad, a1, cO, cP, a2 i
	var cQ, cR, cS, a3, cT, ae, cU, af, ag, cV, a4, cW, a5, cX, cY, l i
	var cZ, a6, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd i
	var de, df, dg, dh, di, dj, dk, dl, dm, K, dn, do, dp, dq, dr, ds i
	var dt, C, a7, ah, du, dv, ai, dw, a8, a9, aj, dx, ba, bb, bc, bd i
	var ak, dy, al, am, dz, dA, an, dB, dC, be, bf, dD, dE, bg, dF, dG i
	var dH, dI, ao, bh, dJ, dK, dL, dM, bi, dN, dO, dP, dQ, dR, dS, L i
	var dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, o, d3, d4, d5, d6, d7 i
	var D, d8, bj, d9, f, ap, E, bk, bl, ea, eb, ec, bm, bn, ed, ee i
	var ef, eg, aq, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et i
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD i
	var w, q, eE, r, bo, bp, bq, br, bs, bt, bu, bv, x, s, eF, eG j
	var eH, eI, eJ, eK, bw, eL, eM, eN, eO, eP, eQ, eR, t, eS, eT j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bA, bD, bG, bJ, bU, bX, b0, b3, cq, cv, cx, cA, cC, cJ, cM, cU
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cV, da, dd, df, dh, dj, dl, ds, du, dw, dz, dB, dH, dL, dP, dR
	_, _, _, _, _, _ = dY, d0, ea, ed, ey, eB
	g = 0
	w = 0
	bx = m.G0
	c = bx - 2496
	m.G0 = c
	ar = *I(p.Add(a, base.MemoryEA32(m, 0, 18516460, 18516464)))
	by = *I(p.Add(a, base.MemoryEA32(m, u(ar), 380, 384)))
	*I(p.Add(a, base.MemoryEA32(m, u(ar), 384, 388))) = by
	*I(p.Add(a, base.MemoryEA32(m, u(c), 1340, 1344))) = g
	*J(p.Add(a, v(u(c))+1332)) = w
	bz = *I(p.Add(a, k[48]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(14870668), 4))), u(bz))
	as = c + 200
	*J(p.Add(a, base.MemoryEA32(m, u(as), 0, 8))) = w
	*I(p.Add(a, base.MemoryEA32(m, u(c+208), 0, 4))) = g
	at = c + 212
	*I(p.Add(a, u(as))) = at
	*J(p.Add(a, v(u(c))+192)) = w
	*I(p.Add(a, v(u(c))+732)) = g
	*J(p.Add(a, v(u(c))+724)) = w
	*I(p.Add(a, v(u(c))+196)) = at
	bA = 204
	bB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(204), 4)))))
	au = 1
	bC = bB + au
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(204), 4))), u(bC))
	av = c + 744
	*J(p.Add(a, base.MemoryEA32(m, u(av), 0, 8))) = w
	*I(p.Add(a, base.MemoryEA32(m, u(c+752), 0, 4))) = g
	aw = c + 756
	*I(p.Add(a, u(av))) = aw
	*J(p.Add(a, v(u(c))+736)) = w
	*I(p.Add(a, v(u(c))+1276)) = g
	*J(p.Add(a, v(u(c))+1268)) = w
	*I(p.Add(a, v(u(c))+740)) = aw
	bD = 748
	bE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(748), 4)))))
	bF = bE + au
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(748), 4))), u(bF))
	*I(p.Add(a, v(u(c))+1284)) = g
	*B(p.Add(a, v(u(c))+1282)) = b(g)
	*I(p.Add(a, v(u(c))+1296)) = g
	d = c + 192
	S = 1
	y = 0
	q = 0
	*J(p.Add(a, base.MemoryEA32(m, u(d), 544, 552))) = q
	ax = c + 744
	*J(p.Add(a, base.MemoryEA32(m, u(ax), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA32(m, u(d), 1120, 1128))) = q
	*B(p.Add(a, base.MemoryEA32(m, u(d), 1128, 1129))) = b(S)
	*I(p.Add(a, v(u(d))+1084)) = y
	*J(p.Add(a, v(u(d))+1076)) = q
	ay = c + 756
	*I(p.Add(a, v(u(d))+548)) = ay
	*I(p.Add(a, base.MemoryEA32(m, u(c+752), 0, 4))) = y
	*I(p.Add(a, u(ax))) = ay
	bG = 556
	bH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	bI = bH + S
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(bI))
	*J(p.Add(a, u(d))) = q
	az = c + 200
	*J(p.Add(a, base.MemoryEA32(m, u(az), 0, 8))) = q
	*I(p.Add(a, v(u(d))+540)) = y
	*J(p.Add(a, v(u(d))+532)) = q
	*I(p.Add(a, base.MemoryEA32(m, u(c+208), 0, 4))) = y
	aA = c + 212
	*I(p.Add(a, v(u(d))+4)) = aA
	*I(p.Add(a, u(az))) = aA
	bJ = 12
	bK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	bL = bK + S
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(bL))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = q
	*H(p.Add(a, v(u(d))+1088)) = h(y)
	*B(p.Add(a, v(u(d))+1090)) = b(y)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*J(p.Add(a, v(u(c))+180)) = 21474836480
	*I(p.Add(a, base.MemoryEA32(m, u(c), 1348, 1352))) = 78
	*I(p.Add(a, v(u(c))+1344)) = 500776
	eE = *J(p.Add(a, v(u(c))+1344))
	*J(p.Add(a, v(u(c))+16)) = eE
	T = 0
	bM = Fn53750(m, c+180, 18514668, 2, T, T, c+16, c+192, T)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	bO = *I(p.Add(a, base.MemoryEA32(m, u(bM), 184, 188)))
	bP = *I(p.Add(a, k[18]))
	r = *J(p.Add(a, base.MemoryEA32(m, u(bO+bP+-476), 0, 8)))
	Fn57561(m, c+192)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	bR = *I(p.Add(a, k[49]))
	bo = 56
	bp = 65280
	bq = 40
	br = 16711680
	bs = 24
	bt = 4278190080
	bu = 8
	bv = r<<(uint(bo)%64) | r&bp<<(uint(bq)%64) | (r&br<<(uint(bs)%64) | r&bt<<(uint(bu)%64)) | (j(v(r)>>(uint(bu)%64))&bt | j(v(r)>>(uint(bs)%64))&br | (j(v(r)>>(uint(bq)%64))&bp | j(v(r)>>(uint(bo)%64))))
	Fn58811(m, bR+80, bv)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	n = 0
	bT = *I(p.Add(a, base.MemoryEA32(m, 0, 18516648, 18516652)))
	x = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, bT, i(112), 8))), v(x))
	aB = c + 1352
	*J(p.Add(a, base.MemoryEA32(m, u(aB), 0, 8))) = x
	*I(p.Add(a, base.MemoryEA32(m, u(c+1360), 0, 4))) = n
	aC = c + 1364
	*I(p.Add(a, u(aB))) = aC
	*J(p.Add(a, v(u(c))+1344)) = x
	*I(p.Add(a, base.MemoryEA32(m, u(c), 1884, 1888))) = n
	*J(p.Add(a, v(u(c))+1876)) = x
	*I(p.Add(a, v(u(c))+1348)) = aC
	bU = 1356
	bV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1356), 4)))))
	aD = 1
	bW = bV + aD
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1356), 4))), u(bW))
	aE = c + 1896
	*J(p.Add(a, base.MemoryEA32(m, u(aE), 0, 8))) = x
	*I(p.Add(a, base.MemoryEA32(m, u(c+1904), 0, 4))) = n
	aF = c + 1908
	*I(p.Add(a, u(aE))) = aF
	*J(p.Add(a, base.MemoryEA32(m, u(c), 1888, 1896))) = x
	*I(p.Add(a, base.MemoryEA32(m, u(c), 2428, 2432))) = n
	*J(p.Add(a, v(u(c))+2420)) = x
	*I(p.Add(a, v(u(c))+1892)) = aF
	bX = 1900
	bY = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1900), 4)))))
	bZ = bY + aD
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1900), 4))), u(bZ))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 2436, 2440))) = n
	*B(p.Add(a, v(u(c))+2434)) = b(n)
	*I(p.Add(a, base.MemoryEA32(m, u(c), 2448, 2452))) = n
	z = n
r:
	if 127 < u(z) {
		goto s
	}
	e = c + 1344
	W = 1
	A = 0
	s = 0
	*J(p.Add(a, base.MemoryEA32(m, u(e), 544, 552))) = s
	aG = c + 1896
	*J(p.Add(a, base.MemoryEA32(m, u(aG), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA32(m, u(e), 1120, 1128))) = s
	*B(p.Add(a, base.MemoryEA32(m, u(e), 1128, 1129))) = b(W)
	*I(p.Add(a, v(u(e))+1084)) = A
	*J(p.Add(a, v(u(e))+1076)) = s
	aH = c + 1908
	*I(p.Add(a, v(u(e))+548)) = aH
	*I(p.Add(a, base.MemoryEA32(m, u(c+1904), 0, 4))) = A
	*I(p.Add(a, u(aG))) = aH
	b0 = 556
	b1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	b2 = b1 + W
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(b2))
	*J(p.Add(a, u(e))) = s
	aI = c + 1352
	*J(p.Add(a, base.MemoryEA32(m, u(aI), 0, 8))) = s
	*I(p.Add(a, v(u(e))+540)) = A
	*J(p.Add(a, v(u(e))+532)) = s
	*I(p.Add(a, base.MemoryEA32(m, u(c+1360), 0, 4))) = A
	aJ = c + 1364
	*I(p.Add(a, v(u(e))+4)) = aJ
	*I(p.Add(a, u(aI))) = aJ
	b3 = 12
	b4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	b5 = b4 + W
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(b5))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = s
	*H(p.Add(a, v(u(e))+1088)) = h(A)
	*B(p.Add(a, v(u(e))+1090)) = b(A)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	*J(p.Add(a, base.MemoryEA32(m, u(c), 2484, 2492))) = 21474836480
	*I(p.Add(a, v(u(c))+184)) = 78
	*I(p.Add(a, v(u(c))+180)) = 500776
	eF = *J(p.Add(a, v(u(c))+180))
	*J(p.Add(a, u(c))) = eF
	X = 0
	b6 = Fn53750(m, c+2484, 18514668, 2, X, X, c, c+1344, X)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *I(p.Add(a, base.MemoryEA32(m, u(b6), 184, 188)))
	aK = b8 + z<<3
	N = *I(p.Add(a, base.MemoryEA32(m, u(aK), 60, 64)))
	aL = 24
	aM = 65280
	aN = 8
	aO = N<<(uint(aL)%32) | N&aM<<(uint(aN)%32) | (i(u(N)>>(uint(aN)%32))&aM | i(u(N)>>(uint(aL)%32)))
	if aO == -1 {
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA32(m, u(aK+56), 0, 4)))
	aP = 24
	aQ = 65280
	aR = 8
	P = O<<(uint(aP)%32) | O&aQ<<(uint(aR)%32) | (i(u(O)>>(uint(aR)%32))&aQ | i(u(O)>>(uint(aP)%32)))
	if 50799999 < u(P+50800016) {
		aS = P
		goto t
	}
	b9 = base.I32_rem_u_s(-17-P, i(127))
	aS = b9 + 1
t:
	ca = Fn58704(m, aS)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca != 0 {
		goto g
	}
	Y = Fn58807(m, z, P, aO)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c), 2492, 2496))) = Y
	cd = *I(p.Add(a, base.MemoryEA32(m, u(Y), 0, 4)))
	if cd == z {
		goto u
	}
	Fn58989(m, 71482, 513647, 491)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	eA = i(m.ExcTag)
	eT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eB = Fn53157(m, c+192)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c), 192, 196))) = c + 1332
	Fn53167(m, c+192)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto f
	}
	{
		m.ExcTag = u(eA)
		m.ExcVals[0] = v(eT)
		m.ExcPending = 1
	}
f:
	return
a:
	ex = i(m.ExcTag)
	eS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ey = Fn53157(m, c+1344)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto b
	}
	{
		m.ExcTag = u(ex)
		m.ExcVals[0] = v(eS)
		m.ExcPending = 1
	}
	goto b
s:
	ck = *I(p.Add(a, k[50]))
	Fn52827(m, ck)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aT = *I(p.Add(a, k[50]))
	cm = *I(p.Add(a, base.MemoryEA32(m, u(aT), 4, 8)))
	cn = *I(p.Add(a, u(aT)))
	Q = cn
v:
	if Q != cm {
		goto w
	}
	co = *I(p.Add(a, k[50]))
	Fn52836(m, co)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = Fn53157(m, c+1344)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aU = *I(p.Add(a, k[51]))
	cs = *I(p.Add(a, base.MemoryEA32(m, u(aU), 380, 384)))
	ct = *I(p.Add(a, base.MemoryEA32(m, u(aU), 384, 388)))
	if cs == ct {
		goto j
	}
	aV = c + 184
	Z = 0
x:
	cu = *I(p.Add(a, k[48]))
	if u(Z) < u(cu) {
		goto y
	}
	aW = *I(p.Add(a, v(u(c))+1332))
	aX = *I(p.Add(a, v(u(c))+1336))
	if aW == aX {
		goto z
	}
	F = aW
A:
	aa = *I(p.Add(a, base.MemoryEA32(m, u(F), 0, 4)))
	*I(p.Add(a, v(u(c))+1344)) = aa
	if aa == 0 {
		goto B
	}
	cv = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, aa, i(4), 4))), base.Ui32(i(1))))
B:
	cw = *I(p.Add(a, base.MemoryEA32(m, u(F+4), 0, 4)))
	*I(p.Add(a, v(u(c))+1348)) = cw
	ab = *I(p.Add(a, base.MemoryEA32(m, u(F+8), 0, 4)))
	*I(p.Add(a, v(u(c))+1352)) = ab
	if ab == 0 {
		goto C
	}
	cx = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ab, i(4), 4))), base.Ui32(i(1))))
C:
	Fn59064(m, c+1344, 4)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto D
	}
	G = *I(p.Add(a, v(u(c))+1352))
	if G == 0 {
		goto k
	}
	cE = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, G, i(4), 4))), base.Ui32(i(-1))))
	if cE != 0 {
		goto k
	}
	cF = *I(p.Add(a, base.MemoryEA32(m, u(G), 0, 4)))
	cG = *I(p.Add(a, base.MemoryEA32(m, u(cF), 8, 12)))
	m.T0[cG].(func(*base.Module, i))(m, G)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto f
	}
	Fn7929(m, G)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
k:
	cJ = Fn8033(m, c+1344)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aY = F + 12
	if aY != aX {
		F = aY
		goto A
	}
z:
	aZ = Fn52838(m, c+28, 3, 13776)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA32(m, u(aZ), 0, 4))) = 11150376
	cM = Fn59015(m, aZ)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	ac = *I(p.Add(a, k[51]))
	a0 = *I(p.Add(a, base.MemoryEA32(m, u(ac), 384, 388)))
	R = *I(p.Add(a, v(u(ac))+380))
	if a0 == R {
		goto l
	}
	ad = R
	a1 = (a0 - R) >> 2
E:
	cO = *I(p.Add(a, base.MemoryEA32(m, u(ad), 0, 4)))
	cP = *I(p.Add(a, base.MemoryEA32(m, u(cO), 56, 60)))
	if cP == 0 {
		goto F
	}
	a2 = a1 + -1
	if a2 == 0 {
		goto l
	}
	ad = ad + 4
	a1 = a2
	goto E
g:
	Fn57561(m, c+1344)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	z = z + 1
	goto r
u:
	cf = *I(p.Add(a, k[51]))
	Fn58808(m, cf+380, c+2492)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *I(p.Add(a, k[52]))
	*I(p.Add(a, v(u(c))+180)) = Y
	Fn58812(m, ch+68, c+180)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto g
w:
	o = *I(p.Add(a, base.MemoryEA32(m, u(Q), 0, 4)))
	d3 = *I(p.Add(a, base.MemoryEA32(m, u(o), 28, 32)))
	d4 = *I(p.Add(a, base.MemoryEA32(m, u(d3), 12, 16)))
	d5 = *I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4)))
	d6 = *I(p.Add(a, base.MemoryEA32(m, u(l0), 4, 8)))
	*I(p.Add(a, v(u(c))+184)) = 401
	*I(p.Add(a, v(u(c))+180)) = 338445
	eR = *J(p.Add(a, v(u(c))+180))
	*J(p.Add(a, v(u(c))+8)) = eR
	Fn58611(m, d4, 0, c+8)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	D = 0
G:
	if 127 < u(D) {
		goto m
	}
	d8 = *I(p.Add(a, u(o)))
	bj = Fn58803(m, d8, D)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if bj == -1 {
		goto m
	}
	f = c + 1344
	ap = 1
	E = 0
	t = 0
	*J(p.Add(a, base.MemoryEA32(m, u(f), 544, 552))) = t
	bk = c + 1896
	*J(p.Add(a, base.MemoryEA32(m, u(bk), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA32(m, u(f), 1120, 1128))) = t
	*B(p.Add(a, base.MemoryEA32(m, u(f), 1128, 1129))) = b(ap)
	*I(p.Add(a, v(u(f))+1084)) = E
	*J(p.Add(a, v(u(f))+1076)) = t
	bl = c + 1908
	*I(p.Add(a, v(u(f))+548)) = bl
	*I(p.Add(a, base.MemoryEA32(m, u(c+1904), 0, 4))) = E
	*I(p.Add(a, u(bk))) = bl
	ea = 556
	eb = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(556), 4)))))
	ec = eb + ap
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(556), 4))), u(ec))
	*J(p.Add(a, u(f))) = t
	bm = c + 1352
	*J(p.Add(a, base.MemoryEA32(m, u(bm), 0, 8))) = t
	*I(p.Add(a, v(u(f))+540)) = E
	*J(p.Add(a, v(u(f))+532)) = t
	*I(p.Add(a, base.MemoryEA32(m, u(c+1360), 0, 4))) = E
	bn = c + 1364
	*I(p.Add(a, v(u(f))+4)) = bn
	*I(p.Add(a, u(bm))) = bn
	ed = 12
	ee = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4)))))
	ef = ee + ap
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4))), u(ef))
	*J(p.Add(a, v(u(f))+1104)) = 12231
	*J(p.Add(a, v(u(f))+1096)) = t
	*H(p.Add(a, v(u(f))+1088)) = h(E)
	*B(p.Add(a, v(u(f))+1090)) = b(E)
	*I(p.Add(a, v(u(f))+1112)) = f
	Fn57559(m, f)
	a = m.M
	eg = *I(p.Add(a, u(o)))
	aq = Fn58807(m, D, eg, bj)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c), 2492, 2496))) = aq
	ei = *I(p.Add(a, base.MemoryEA32(m, u(aq), 0, 4)))
	if ei == D {
		goto H
	}
	Fn58989(m, 71482, 513647, 527)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto e
j:
	d0 = Fn53157(m, c+192)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+1344)) = c + 1332
	Fn53167(m, c+1344)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	m.G0 = c + 2496
	return
y:
	cR = 0
	cS = *I(p.Add(a, k[53]))
	a3 = Fn53168(m, c+1344, cS, cR)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto b
	}
	ae = *I(p.Add(a, v(u(c))+1352))
	*I(p.Add(a, v(u(c))+180)) = ae
	if ae == 0 {
		goto I
	}
	cU = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ae, i(4), 4))), base.Ui32(i(1))))
I:
	af = *I(p.Add(a, v(u(c))+1356))
	*I(p.Add(a, v(u(c))+184)) = af
	ag = *I(p.Add(a, v(u(c))+1360))
	*I(p.Add(a, v(u(c))+188)) = ag
	if ag == 0 {
		goto J
	}
	cV = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ag, i(4), 4))), base.Ui32(i(1))))
J:
	a4 = Fn9012(m, 4)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto c
	}
	a5 = Fn8057(m, a4)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto K
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c), 2484, 2488))) = a5
	l = Fn9012(m, 48)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA32(m, u(l), 0, 4))) = a5
	eI = *J(p.Add(a, v(u(c))+1352))
	*J(p.Add(a, base.MemoryEA32(m, u(l), 12, 20))) = eI
	eJ = *J(p.Add(a, v(u(c))+1360))
	*J(p.Add(a, base.MemoryEA32(m, u(l), 20, 28))) = eJ
	*J(p.Add(a, base.MemoryEA32(m, u(l), 40, 48))) = bv
	*I(p.Add(a, v(u(l))+32)) = l0
	*I(p.Add(a, v(u(l))+28)) = 24249
	eK = *J(p.Add(a, base.MemoryEA32(m, u(a3), 0, 8)))
	*J(p.Add(a, v(u(l))+4)) = eK
	*I(p.Add(a, v(u(c))+2484)) = 0
	bw = 0
	*J(p.Add(a, v(u(c))+1352)) = bw
	*J(p.Add(a, v(u(c))+1360)) = bw
	a6 = Fn9533(m, c+2492, 0, 24250, l)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto n
	}
	if a6 == 0 {
		goto L
	}
	Fn8001(m, a6, 476932)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto n
	}
	goto e
D:
	cz = i(m.ExcTag)
	eG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cA = Fn53173(m, c+1348)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = Fn8033(m, c+1344)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	{
		m.ExcTag = u(cz)
		m.ExcVals[0] = v(eG)
		m.ExcPending = 1
	}
	goto b
l:
	*I(p.Add(a, v(u(ac))+384)) = R
	goto j
F:
	Fn58989(m, 1084733, 513647, 558)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
	goto e
M:
	dj = Fn8048(m, c+2492)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = Fn8028(m, c+1364)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(c))+1360))
	if K == 0 {
		goto o
	}
	dn = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, K, i(4), 4))), base.Ui32(i(-1))))
	if dn != 0 {
		goto o
	}
	do = *I(p.Add(a, base.MemoryEA32(m, u(K), 0, 4)))
	dp = *I(p.Add(a, base.MemoryEA32(m, u(do), 8, 12)))
	m.T0[dp].(func(*base.Module, i))(m, K)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto f
	}
	Fn7929(m, K)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
o:
	ds = Fn8033(m, c+1352)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(c))+1336))
	a7 = *I(p.Add(a, v(u(c))+1340))
	if u(a7) <= u(C) {
		goto N
	}
	ah = *I(p.Add(a, v(u(c))+180))
	*I(p.Add(a, base.MemoryEA32(m, u(C), 0, 4))) = ah
	if ah == 0 {
		goto O
	}
	du = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ah, i(4), 4))), base.Ui32(i(1))))
O:
	dv = *I(p.Add(a, v(u(c))+184))
	*I(p.Add(a, base.MemoryEA32(m, u(C), 4, 8))) = dv
	ai = *I(p.Add(a, v(u(c))+188))
	*I(p.Add(a, base.MemoryEA32(m, u(C), 8, 12))) = ai
	if ai == 0 {
		goto P
	}
	dw = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ai, i(4), 4))), base.Ui32(i(1))))
P:
	bi = C + 12
Q:
	*I(p.Add(a, v(u(c))+1336)) = bi
	Fn59063(m, c+180)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto d
	}
	L = *I(p.Add(a, v(u(c))+188))
	if L == 0 {
		goto p
	}
	dT = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, L, i(4), 4))), base.Ui32(i(-1))))
	if dT != 0 {
		goto p
	}
	dU = *I(p.Add(a, base.MemoryEA32(m, u(L), 0, 4)))
	dV = *I(p.Add(a, base.MemoryEA32(m, u(dU), 8, 12)))
	m.T0[dV].(func(*base.Module, i))(m, L)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto f
	}
	Fn7929(m, L)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
p:
	dY = Fn8033(m, c+180)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	Z = Z + 1
	goto x
c:
	dc = i(m.ExcTag)
	eO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dd = Fn53173(m, aV)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = Fn8033(m, c+180)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = Fn53174(m, a3)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	{
		m.ExcTag = u(dc)
		m.ExcVals[0] = v(eO)
		m.ExcPending = 1
	}
	goto b
K:
	cY = i(m.ExcTag)
	eH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, a4, 4)
	a = m.M
	{
		m.ExcTag = u(cY)
		m.ExcVals[0] = v(eH)
		m.ExcPending = 1
	}
	goto c
L:
	Fn8050(m, c+2492)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto q
	}
	if af == 0 {
		goto R
	}
	c7 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, af, i(0), 4)))))
	if c7 == 1 {
		goto M
	}
R:
	Fn58989(m, 975403, 340155, 312)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto q
	}
	goto e
h:
	c4 = i(m.ExcTag)
	eM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn53170(m, c+2484, 0)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto c
	}
	{
		m.ExcTag = u(c4)
		m.ExcVals[0] = v(eM)
		m.ExcPending = 1
	}
	goto c
n:
	c2 = i(m.ExcTag)
	eL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn58814(m, l)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto h
	}
	{
		m.ExcTag = u(c2)
		m.ExcVals[0] = v(eL)
		m.ExcPending = 1
	}
	goto h
q:
	c9 = i(m.ExcTag)
	eN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	da = Fn8048(m, c+2492)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto c
	}
	{
		m.ExcTag = u(c9)
		m.ExcVals[0] = v(eN)
		m.ExcPending = 1
	}
	goto c
d:
	dO = i(m.ExcTag)
	eQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dP = Fn53173(m, aV)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = Fn8033(m, c+180)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	{
		m.ExcTag = u(dO)
		m.ExcVals[0] = v(eQ)
		m.ExcPending = 1
	}
	goto b
N:
	a8 = *I(p.Add(a, v(u(c))+1332))
	a9 = base.I32_div_s(C-a8, i(12))
	aj = a9 + 1
	if u(aj) < 357913942 {
		goto S
	}
	Fn53258(m)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto d
	}
	goto e
S:
	ba = base.I32_div_s(a7-a8, i(12))
	bb = ba << 1
	if u(aj) < u(bb) {
		goto T
	}
	bc = aj
U:
	if u(ba) < 178956970 {
		goto V
	}
	bd = 357913941
W:
	ak = Fn53255(m, c+1344, bd, a9, c+1332)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto d
	}
	al = *I(p.Add(a, v(u(c))+1352))
	am = *I(p.Add(a, v(u(c))+180))
	*I(p.Add(a, base.MemoryEA32(m, u(al), 0, 4))) = am
	if am == 0 {
		goto X
	}
	dz = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, am, i(4), 4))), base.Ui32(i(1))))
X:
	dA = *I(p.Add(a, v(u(c))+184))
	*I(p.Add(a, base.MemoryEA32(m, u(al), 4, 8))) = dA
	an = *I(p.Add(a, v(u(c))+188))
	*I(p.Add(a, base.MemoryEA32(m, u(al), 8, 12))) = an
	if an == 0 {
		goto Y
	}
	dB = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, an, i(4), 4))), base.Ui32(i(1))))
Y:
	dC = *I(p.Add(a, v(u(c))+1352))
	*I(p.Add(a, v(u(c))+1352)) = dC + 12
	be = *I(p.Add(a, v(u(c))+1332))
	bf = *I(p.Add(a, v(u(c))+1336))
	dD = *I(p.Add(a, v(u(c))+1348))
	dE = base.I32_div_s(bf-be, i(-12))
	bg = dD + dE*12
	Fn53256(m, c+1332, be, bf, bg)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto Z
	}
	ao = *I(p.Add(a, v(u(c))+1332))
	*I(p.Add(a, base.MemoryEA32(m, u(ak), 0, 4))) = ao
	*I(p.Add(a, v(u(c))+1348)) = ao
	*I(p.Add(a, v(u(c))+1332)) = bg
	bh = *I(p.Add(a, v(u(c))+1352))
	*I(p.Add(a, v(u(c))+1352)) = ao
	*I(p.Add(a, v(u(c))+1336)) = bh
	dJ = *I(p.Add(a, v(u(c))+1340))
	dK = *I(p.Add(a, v(u(c))+1356))
	*I(p.Add(a, v(u(c))+1340)) = dK
	*I(p.Add(a, v(u(c))+1356)) = dJ
	dL = Fn53257(m, ak)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto d
	}
	bi = bh
	goto Q
T:
	bc = bb
	goto U
V:
	bd = bc
	goto W
Z:
	dG = i(m.ExcTag)
	eP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dH = Fn53257(m, ak)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto d
	}
	{
		m.ExcTag = u(dG)
		m.ExcVals[0] = v(eP)
		m.ExcPending = 1
	}
	goto d
m:
	ep = *I(p.Add(a, v(u(o))+28))
	Fn52833(m, ep)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	er = i(*B(p.Add(a, v(u(o))+8)))
	if er != 0 {
		goto i
	}
	es = Fn52829(m, o)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if es != 0 {
		goto i
	}
	eu = *I(p.Add(a, v(u(l0))+4))
	ev = *I(p.Add(a, u(l0)))
	if d6-d5 != eu-ev {
		goto i
	}
	Fn52835(m, o)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
i:
	Q = Q + 4
	goto v
H:
	ek = *I(p.Add(a, v(u(o))+28))
	*I(p.Add(a, v(u(c))+180)) = aq
	Fn58812(m, ek, c+180)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = *I(p.Add(a, k[51]))
	Fn58808(m, em+380, c+2492)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	Fn57561(m, c+1344)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	D = D + 1
	goto G
}
func Fn65885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Jj, iW, cK, cL, cM, fj, qc, iX, iY, Jk, qd, qe, Jl, qf, fk, qg i
	var qh, iZ, i0, qi, i1, qj, fl, fm, ad, qk, ql, qm, qn, qo, i2, i3 i
	var qp, fn, qq, i4, Jm, i5, qr, i6, i7, i8, qs, qt, c, l, aJ, n i
	var q, k, aK, aL, X, Y, d, aM, aN, ae, af, e, ag, w, Z, i9 i
	var r, ah, x, W, aa, ja, aO, qu, Jn, Jo, cN, qv, qw, qx, qy, cO i
	var qz, qA, qB, qC, qD, aP, cP, Jp, Jq, qE, aQ, jb, Jr, Js, qF, jc i
	var ai, Jt, fo, aj, y, Ju, qG, jd, qH, Jv, qI, qJ, qK, je, fp, fq i
	var Jw, fr, cQ, fs, qL, qM, qN, Jx, Jy, qO, jf, qP, qQ, qR, jg, qS i
	var qT, Jz, JA, jh, ji, aR, qU, qV, qW, qX, qY, qZ, jj, JB, JC, ft i
	var q0, JD, q1, fu, jk, jl, JE, JF, cR, q2, q3, JG, JH, q4, jm, q5 i
	var q6, q7, jn, q8, q9, ra, JI, JJ, JK, cS, rb, JL, rc, fv, cT, jo i
	var JM, rd, re, rf, rg, rh, ri, rj, rk, rl, cU, jp, rm, rn, ro, fw i
	var jq, cV, rp, rq, jr, rr, rs, rt, ru, rv, js, aS, jt, ju, JN, JO i
	var rw, rx, fx, ry, jv, rz, rA, rB, aT, cW, JP, JQ, rC, aU, jw, JR i
	var JS, rD, aV, fy, rE, jx, JT, fz, ak, z, JU, rF, jy, rG, JV, rH i
	var rI, rJ, jz, fA, fB, JW, fC, cX, fD, rK, rL, rM, JX, JY, rN, jA i
	var rO, rP, rQ, jB, rR, rS, JZ, J0, jC, jD, aW, rT, rU, rV, rW, rX i
	var rY, jE, J1, J2, fE, rZ, J3, r0, fF, jF, jG, J4, J5, cY, r1, r2 i
	var J6, J7, r3, jH, r4, r5, r6, jI, r7, r8, r9, J8, J9, Ka, cZ, sa i
	var Kb, sb, fG, fH, jJ, sc, Kc, sd, se, jK, sf, sg, c0, jL, sh, si i
	var sj, fI, jM, c1, sk, sl, jN, sm, sn, so, sp, sq, jO, aX, jP, jQ i
	var Kd, Ke, sr, ss, fJ, st, jR, su, sv, sw, aY, c2, Kf, Kg, sx, aZ i
	var jS, Kh, Ki, sy, a0, fK, sz, jT, Kj, fL, al, A, Kk, sA, jU, sB i
	var Kl, sC, sD, sE, jV, fM, fN, Km, fO, c3, fP, sF, sG, sH, sI, Kn i
	var Ko, sJ, jW, sK, sL, sM, jX, sN, sO, Kp, Kq, jY, jZ, a1, sP, sQ i
	var sR, sS, sT, sU, j0, Kr, Ks, fQ, sV, Kt, sW, fR, j1, j2, Ku, Kv i
	var c4, sX, sY, sZ, Kw, Kx, s0, j3, s1, s2, s3, j4, s4, s5, s6, Ky i
	var Kz, KA, c5, s7, KB, s8, fS, fT, j5, KC, s9, ta, tb, tc, c6, j6 i
	var td, te, tf, tg, fU, j7, c7, th, ti, j8, tj, tk, tl, tm, tn, j9 i
	var a2, ka, kb, KD, KE, to, tp, fV, tq, kc, tr, ts, tt, a3, c8, KF i
	var KG, tu, a4, kd, KH, KI, tv, a5, fW, tw, ke, KJ, fX, am, C, KK i
	var tx, kf, ty, KL, tz, tA, tB, kg, fY, fZ, KM, f0, c9, f1, tC, tD i
	var tE, tF, kh, tG, tH, tI, ki, tJ, tK, KN, KO, kj, kk, a6, tL, tM i
	var tN, tO, tP, tQ, kl, KP, f2, tR, tS, f3, km, kn, KQ, KR, da, tT i
	var tU, tV, ko, tW, tX, tY, kp, tZ, t0, t1, KS, db, t2, KT, t3, f4 i
	var dc, kq, KU, t4, t5, t6, t7, t8, t9, ua, ub, uc, dd, kr, ud, ue i
	var uf, f5, ks, de, ug, uh, kt, ui, uj, uk, ul, um, ku, a7, kv, kw i
	var KV, KW, un, uo, f6, up, kx, uq, ur, us, a8, df, KX, KY, ut, a9 i
	var ky, KZ, K0, uu, ba, f7, uv, kz, K1, f8, an, D, K2, uw, kA, ux i
	var K3, uy, uz, uA, kB, f9, ga, K4, gb, dg, gc, uB, uC, uD, uE, kC i
	var uF, uG, uH, kD, uI, uJ, K5, K6, kE, kF, bb, uK, uL, uM, uN, uO i
	var uP, kG, K7, gd, uQ, uR, ge, kH, kI, K8, K9, dh, uS, uT, uU, kJ i
	var uV, uW, uX, kK, uY, uZ, u0, La, di, u1, Lb, u2, gf, gg, kL, u3 i
	var Lc, u4, u5, kM, u6, u7, dj, kN, u8, u9, va, gh, kO, dk, vb, vc i
	var kP, vd, ve, vf, vg, vh, kQ, bc, kR, kS, Ld, Le, vi, vj, gi, vk i
	var kT, vl, vm, vn, bd, dl, Lf, Lg, vo, be, kU, Lh, Li, vp, bf, gj i
	var vq, kV, Lj, gk, ao, E, Lk, vr, kW, vs, Ll, vt, vu, vv, kX, gl i
	var gm, Lm, gn, dm, gp, vw, vx, vy, vz, vA, kY, vB, vC, vD, kZ, vE i
	var vF, Ln, Lo, k0, k1, bg, vG, vH, vI, vJ, vK, vL, k2, Lp, gq, vM i
	var vN, gr, k3, k4, Lq, Lr, dn, vO, vP, vQ, vR, k5, vS, vT, vU, k6 i
	var vV, vW, vX, Ls, do, vY, Lt, vZ, gs, gt, k7, Lu, v0, v1, v2, v3 i
	var dp, k8, v4, v5, v6, v7, gu, k9, dq, v8, v9, la, wa, wb, wc, wd i
	var we, lb, bh, lc, ld, Lv, Lw, wf, wg, gv, wh, le, wi, wj, wk, bi i
	var dr, Lx, Ly, wl, bj, lf, Lz, LA, wm, bk, gw, wn, lg, LB, gx, ap i
	var F, LC, wo, lh, wp, LD, wq, wr, ws, li, gy, gz, LE, gA, ds, gB i
	var wt, wu, wv, ww, lj, wx, wy, wz, lk, wA, wB, LF, LG, ll, lm, bl i
	var wC, wD, wE, wF, wG, wH, ln, LH, gC, wI, wJ, gD, lo, lp, LI, LJ i
	var dt, wK, wL, wM, lq, wN, wO, wP, lr, wQ, wR, wS, LK, du, wT, LL i
	var wU, gE, dv, ls, LM, wV, wW, wX, wY, wZ, w0, w1, w2, w3, dw, lt i
	var w4, w5, w6, gF, lu, dx, w7, w8, lv, w9, xa, xb, xc, xd, lw, bm i
	var lx, ly, LN, LO, xe, xf, gG, xg, lz, xh, xi, xj, bn, dy, LP, LQ i
	var xk, bo, lA, LR, LS, xl, bp, gH, xm, lB, LT, gI, aq, G, LU, xn i
	var lC, xo, LV, xp, xq, xr, lD, gJ, gK, LW, gL, dz, gM, xs, xt, xu i
	var xv, lE, xw, xx, xy, lF, xz, xA, LX, LY, lG, lH, bq, xB, xC, xD i
	var xE, xF, xG, lI, LZ, gN, xH, xI, gO, lJ, lK, L0, L2, dA, xJ, xK i
	var xL, lL, xM, xN, xO, lM, xP, xQ, xR, L5, dB, xS, L8, xT, gP, gQ i
	var lN, xU, Ma, xV, xW, lO, xX, xY, dC, lP, xZ, x0, x1, gR, lQ, dD i
	var x2, x3, lR, x4, x5, x6, x7, x8, lS, br, lT, lU, Mb, Mc, x9, ya i
	var gS, yb, lV, yc, yd, ye, bs, dE, Md, Me, yf, bt, lW, Mf, Mg, yg i
	var bu, gT, yh, lX, Mh, gU, ar, K, Mi, yi, lY, yj, Mj, yk, yl, ym i
	var lZ, gV, gW, Mk, gX, dF, gY, yn, yo, yp, yq, yr, l5, ys, yt, yu i
	var l6, yv, yw, Ml, Mm, l7, l8, bv, yx, yy, yz, yA, yB, yC, l9, Mn i
	var gZ, yD, yE, g0, ma, mb, Mo, Mp, dG, yF, yG, yH, yI, mc, yJ, yK i
	var yL, md, yM, yN, yO, Mq, dH, yP, Mr, yQ, g1, g2, me, Ms, yR, yS i
	var yT, yU, dI, mf, yV, yW, yX, yY, g3, mg, dJ, yZ, y0, mh, y1, y2 i
	var y3, y4, y5, mi, bw, mj, mk, Mt, Mu, y6, y7, g4, y8, ml, y9, za i
	var zb, bx, dK, Mv, Mw, zc, by, mm, Mx, My, zd, bz, g5, ze, mn, o i
	var Mz, g6, mo, MA, mp, g, as, at, bA, mq, f, MB, MC, dL, zf, zg i
	var zh, bB, zi, zj, zk, zl, bC, dM, MD, ME, zm, bD, mr, MF, MG, ms i
	var zn, mt, zo, ab, ac, au, MH, g7, av, L, MI, zp, mu, zq, MJ, zr i
	var zs, zt, mv, g8, g9, MK, ha, dN, hb, zu, zv, zw, ML, MM, zx, mw i
	var zy, zz, zA, mx, zB, zC, MN, MO, my, mz, bE, zD, zE, zF, zG, zH i
	var mA, MP, MQ, hc, zI, MR, zJ, hd, mB, mC, MS, MT, dO, zK, zL, MU i
	var MV, zM, mD, zN, zO, zP, mE, zQ, zR, zS, MW, MX, MY, dP, zT, MZ i
	var zU, he, dQ, mF, M0, zV, zW, zX, zY, zZ, z0, z1, z2, z3, dR, mG i
	var z4, z5, z6, hf, mH, dS, z7, z8, mI, z9, Aa, Ab, mJ, bF, mK, mL i
	var M1, M2, Ac, Ad, hg, Ae, mM, Af, Ag, Ah, bG, dT, M3, M4, Ai, bH i
	var mN, M5, M6, Aj, bI, hh, Ak, mO, M7, hi, aw, N, M8, Al, mP, Am i
	var M9, An, Ao, Ap, mQ, hj, hk, Na, hl, dU, hm, Aq, Ar, As, Nb, Nc i
	var At, mR, Au, Av, Aw, mS, Ax, Ay, Nd, Ne, mT, mU, bJ, Az, AA, AB i
	var AC, AD, mV, Nf, Ng, hn, AE, Nh, AF, ho, mW, mX, Ni, Nj, dV, AG i
	var AH, Nk, Nl, AI, mY, AJ, AK, AL, mZ, AM, AN, AO, Nm, Nn, No, dW i
	var AP, Np, AQ, hp, hq, m0, AR, Nq, AS, AT, m1, AU, AV, dX, m2, AW i
	var AX, AY, hr, m3, dY, AZ, A0, m4, A1, A2, A3, m5, bK, m6, m7, Nr i
	var Ns, A4, A5, hs, A6, m8, A7, A8, A9, bL, dZ, Nt, Nu, Ba, bM, m9 i
	var Nv, Nw, Bb, bN, ht, Bc, na, Nx, hu, ax, O, Ny, Bd, nb, Be, Nz i
	var Bf, Bg, Bh, nc, hv, hw, NA, hx, d0, hy, Bi, Bj, Bk, Bl, NB, NC i
	var Bm, nd, Bn, Bo, Bp, ne, Bq, Br, ND, NE, nf, ng, bO, Bs, Bt, Bu i
	var Bv, Bw, nh, NF, NG, hz, Bx, NH, By, hA, ni, nj, NI, NJ, d1, Bz i
	var BA, BB, NK, NL, BC, nk, BD, BE, BF, nl, BG, BH, BI, NM, NN, NO i
	var d2, BJ, NP, BK, hB, hC, nm, NQ, BL, BM, BN, BO, d3, nn, BP, BQ i
	var BR, BS, hD, no, d4, BT, BU, np, BV, BW, BX, nq, bP, nr, ns, NR i
	var NS, BY, BZ, hE, B0, nt, B1, B2, B3, bQ, d5, NT, NU, B4, bR, nu i
	var NV, NW, B5, bS, hF, B6, nv, NX, hG, ay, P, NY, B7, nw, B8, NZ i
	var B9, Ca, Cb, nx, hH, hI, N0, hJ, d6, hK, Cc, Cd, Ce, Cf, ny, Cg i
	var Ch, Ci, nz, Cj, Ck, N1, N2, nA, nB, bT, Cl, Cm, Cn, Co, Cp, nC i
	var N3, hL, Cq, Cr, hM, nD, nE, N4, N5, d7, Cs, Ct, Cu, nF, Cv, Cw i
	var Cx, nG, Cy, Cz, CA, N6, d8, CB, N7, CC, hN, d9, nH, N8, CD, CE i
	var CF, CG, CH, CI, CJ, CK, CL, ea, nI, CM, CN, CO, hO, nJ, eb, CP i
	var CQ, nK, CR, CS, CT, nL, bU, nM, nN, N9, Oa, CU, CV, hP, CW, nO i
	var CX, CY, CZ, bV, ec, Ob, Oc, C0, bW, nP, Od, Oe, C1, bX, hQ, C2 i
	var nQ, Of, hR, az, Q, Og, C3, nR, C4, Oh, C5, C6, C7, nS, hS, hT i
	var Oi, hU, ed, hV, C8, C9, Da, Db, nT, Dc, Dd, De, nU, Df, Dg, Oj i
	var Ok, nV, nW, bY, Dh, Di, Dj, Dk, Dl, nX, Ol, hW, Dm, Dn, hX, nY i
	var nZ, Om, On, ee, Do, Dp, Dq, n0, Dr, Ds, Dt, n1, Du, Dv, Dw, Oo i
	var ef, Dx, Op, Dy, hY, hZ, n2, Dz, Oq, DA, DB, n3, DC, DD, eg, n4 i
	var DE, DF, DG, h0, n5, eh, DH, DI, n6, DJ, DK, DL, n7, bZ, n8, n9 i
	var Or, Os, DM, DN, h1, DO, oa, DP, DQ, DR, b0, ei, Ot, Ou, DS, b1 i
	var ob, Ov, Ow, DT, b2, h2, DU, oc, Ox, h3, aA, R, Oy, DV, od, DW i
	var Oz, DX, DY, DZ, oe, h4, h5, OA, h6, ej, h7, D0, D1, D2, D3, D4 i
	var of, D5, D6, D7, og, D8, D9, OB, OC, oh, oi, b3, Ea, Eb, Ec, Ed i
	var Ee, oj, OD, h8, Ef, Eg, h9, ok, ol, OE, OF, ek, Eh, Ei, Ej, Ek i
	var om, El, Em, En, on, Eo, Ep, Eq, OG, el, Er, OH, Es, ia, ib, oo i
	var OI, Et, Eu, Ev, Ew, em, op, Ex, Ey, Ez, EA, ic, oq, en, EB, EC i
	var or, ED, EE, EF, os, b4, ot, ou, OJ, OK, EG, EH, id, EI, ov, EJ i
	var EK, EL, b5, eo, OL, OM, EM, b6, ow, ON, OO, EN, b7, ie, EO, ox i
	var OP, ig, aB, S, OQ, EP, oy, EQ, OR, ER, ES, ET, oz, ih, ii, OS i
	var ij, ep, ik, EU, EV, EW, EX, oA, EY, EZ, E0, oB, E1, E2, OT, OU i
	var oC, oD, b8, E3, E4, E5, E6, E7, oE, OV, il, E8, E9, im, oF, oG i
	var OW, OX, eq, Fa, Fb, Fc, oH, Fd, Fe, Ff, oI, Fg, Fh, Fi, OY, er i
	var Fj, OZ, Fk, in, es, oJ, O0, Fl, Fm, Fn, Fo, Fp, Fq, Fr, Fs, Ft i
	var et, oK, Fu, Fv, Fw, io, oL, eu, Fx, Fy, oM, Fz, FA, FB, oN, b9 i
	var oO, oP, O1, O2, FC, FD, ip, FE, oQ, FF, FG, FH, ca, ev, O3, O4 i
	var FI, cb, oR, O5, O6, FJ, cc, iq, FK, oS, O7, ir, aC, T, O8, FL i
	var oT, FM, O9, FN, FO, FP, oU, is, it, Pa, iu, ew, iv, FQ, FR, FS i
	var FT, oV, FU, FV, FW, oW, FX, FY, Pb, Pc, oX, oY, cd, FZ, F0, F1 i
	var F2, F3, oZ, Pd, iw, F4, F5, ix, o0, o1, Pe, Pf, ex, F6, F7, F8 i
	var o2, F9, Ga, Gb, o3, Gc, Gd, Ge, Pg, ey, Gf, Ph, Gg, iy, iz, o4 i
	var Gh, Pi, Gi, Gj, o5, Gk, Gl, ez, o6, Gm, Gn, Go, iA, o7, eA, Gp i
	var Gq, o8, Gr, Gs, Gt, o9, ce, pa, pb, Pj, Pk, Gu, Gv, iB, Gw, pc i
	var Gx, Gy, Gz, cf, eB, Pl, Pm, GA, cg, pd, Pn, Po, GB, ch, iC, GC i
	var pe, Pp, iD, aD, V, Pq, GD, pf, GE, Pr, GF, GG, GH, pg, iE, iF i
	var Ps, iG, eC, iH, GI, GJ, GK, GL, GM, ph, GN, GO, GP, pi, GQ, GR i
	var Pt, Pu, pj, pk, ci, GS, GT, GU, GV, GW, pl, Pv, iI, GX, GY, iJ i
	var pm, pn, Pw, Px, eD, GZ, G1, G2, G3, po, G4, G5, G6, pp, G7, G8 i
	var G9, Py, eE, Ha, Pz, Hb, iK, iL, pq, PA, Hc, Hd, He, Hf, eF, pr i
	var Hg, Hh, Hi, Hj, iM, ps, eG, Hk, Hl, pt, Hm, Hn, Ho, pu, cj, pv i
	var pw, PB, PC, Hp, Hq, iN, Hr, px, Hs, Ht, Hu, ck, eH, PD, PE, Hv i
	var cl, py, PF, PG, Hw, cm, iO, Hx, pz, s, Hy, pA, pB, pC, pD, aE i
	var eI, cn, iP, pE, eJ, PH, Hz, PI, pF, HA, pG, pH, pI, pJ, co, pK i
	var iQ, pL, aF, aG, HB, eK, PJ, HC, cp, cq, HD, HE, HF, HG, HH, HI i
	var cr, cs, HJ, HK, HL, pM, HM, pN, pO, PK, HN, HO, PL, pP, PM, aH i
	var HP, PN, HQ, PO, iR, HR, HS, HT, HU, pQ, HV, HW, iS, pR, PP, pS i
	var HX, iT, t, pT, HY, pU, aI, pV, ct, pW, PQ, PR, eL, pX, HZ, H0 i
	var H1, H2, eM, H3, H4, H5, H6, H7, cu, eN, PS, PT, H8, cv, pY, PU i
	var PV, H9, iU, Ia, Ib, PW, cw, Ic, PX, Id, PY, Ie, cx, eO, eP, cy i
	var cz, eQ, cA, cB, cC, eR, eS, cD, cE, cF, eT, eU, cG, eV, cH, cI i
	var cJ, eW, eX, eY, eZ, e0, pZ, If, Ig, Ih, p0, p1, Ii, Ij, iV, p2 i
	var Ik, Il, p3, Im, In, Io i
	var Ip, p4, PZ, P0, Iq, Ir, Is, e1, It, Iu, e2, Iv, Iw, Ix, p5, e3 j
	var Iy, Iz, P1, P2, P3, P4, P5, P6, P7, P8, P9, Qa, Qb, Qc, IA, IB j
	var e4, IC, ID, Qd, Qe, Qf, Qg, Qh, Qi, Qj, Qk, Ql, Qm, Qn, Qo, e5 j
	var IE, IF, Qp, Qq, Qr, Qs, Qt, Qu, Qv, Qw, Qx, Qy, Qz, QA, IG, p6 j
	var e6, IH, II, QB, QC, QD, QE, QF, QG, QH, QI, QJ, QK, QL, QM, IJ j
	var IK, e7, IL, IM, QN, QO, QP, QQ, QR, QS, QT, QU, QV, QW, QX, QY j
	var e8, IN, IO, QZ, Q0, Q1, Q2, Q3, Q4, Q5, Q6, Q7, Q8, Q9, Ra, IP j
	var p7, e9, IQ, IR, IS, IT, fa, IU, IV, fb, IW, IX, IY, p8, fc, IZ j
	var I0, Rb, Rc, Rd, Re, Rf, Rg, Rh, Ri, Rj, Rk, Rl, Rm, I1, I2, fd j
	var I3, I4, Rn, Ro, Rp, Rq, Rr, Rs, Rt, Ru, Rv, Rw, Rx, Ry, fe, I5 j
	var I6, Rz, RA, RB, RC, RD, RE, RF, RG, RH, RI, RJ, RK, I7, p9, ff j
	var I8, I9, RL, RM, RN, RO, RP, RQ, RR, RS, RT, RU, RV, RW, Ja, Jb j
	var fg, Jc, Jd, RX, RY, RZ, R0, R1, R2, R3, R4, R5, R6, R7, R8, fh j
	var Je, Jf, R9, Sa, Sb, Sc, Sd, Se, Sf, Sg, Sh, Si, Sj, Sk, Jg, qa j
	var fi, Jh, Sl, Sm, Sn, So, Sp, Sq, Sr, Ss, St, Su, Sv, Sw, Sx, Sy j
	var Ji, qb, Sz, SA, SB, SC j
	_ = Mz
	Jj = m.G0
	iW = Jj - 16
	m.G0 = iW
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	cL = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4))) = 0
	cM = *I(p.Add(a, v(u(l0))+4))
	fj = *I(p.Add(a, v(u(l0))+12))
	qc = cM + fj
	iX = l3 + base.B2i32(l3 == qc)
	iY = iX - cM
	Jk = *I(p.Add(a, v(u(l0))+184))
	qd = i(1) << (uint(Jk) % 32)
	if u(qd) < u(iY-fj) {
		goto bn
	}
	qe = fj
bo:
	Jl = *I(p.Add(a, v(u(l0))+24))
	if Jl != 0 {
		goto bp
	}
	qf = qe
bq:
	fk = iY - qf
	qg = base.B2i32(u(fk) < u(cL))
	qh = base.B2i32(u(fk) < u(cK))
	iZ = *I(p.Add(a, v(u(l0))+196))
	i0 = 4
	qi = *I(p.Add(a, v(u(l0))+200))
	if u(i0) < u(qi) {
		goto br
	}
	i1 = i0
bs:
	qj = 6
	if u(i1) < u(qj) {
		goto bt
	}
	fl = qj
bu:
	fm = *I(p.Add(a, v(u(l0))+28))
	ad = l3 + l4
	qk = ad + -15
	ql = cM + fm
	qm = qk - ql
	qn = 8
	if u(qm) < u(qn) {
		goto bv
	}
	qo = qn
bw:
	i2 = ad + -16
	if u(i2) < u(ql) {
		goto bx
	}
	i3 = qo
by:
	if u(fm+i3) <= u(fm) {
		goto bz
	}
	qp = *I(p.Add(a, v(u(l0))+36))
	Ip = base.I64_extend_i32_u(56 - qp)
	p4 = *J(p.Add(a, v(u(l0))+80))
	fn = fm
	qq = i3
bA:
	i4 = cM + fn
	switch fl + -5 {
	case 0:
		goto bB
	case 1:
		goto bC
	default:
	}
	Jm = *I(p.Add(a, base.MemoryEA(m, v(u(i4)), 0, 4)))
	i5 = i(u(Jm*-1640531535^base.I32_wrap_i64(p4)) >> (uint(24-qp) % 32))
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+44+fn&7<<2)), 0, 4))) = i5
	qr = qq + -1
	if qr != 0 {
		fn = fn + 1
		qq = qr
		goto bA
	}
bz:
	if u(fk) < u(cL) {
		goto bD
	}
	i6 = cL
bE:
	if u(fk) < u(cK) {
		goto bF
	}
	i7 = cK
bG:
	if u(i2) <= u(iX) {
		pZ = l2
		If = l3
		Ig = iW
		Ih = cK
		p0 = cL
		p1 = qg
		Ii = qh
		Ij = ad
		iV = i6
		p2 = i7
		goto bH
	}
	if u(i0) < u(iZ) {
		goto bI
	}
	i8 = 4
bJ:
	qs = 6
	if u(i8) < u(qs) {
		goto bK
	}
	qt = qs
bL:
	c = l0
	l = l1
	aJ = l2
	n = l3
	q = ad + -3
	k = iW
	aK = cK
	aL = cL
	X = cM
	Y = qc
	d = iX
	aM = qg
	aN = qh
	ae = iZ
	af = fl
	e = ad
	ag = qk
	w = i2
	Z = i6
	i9 = i7
	r = qt
	ah = l0 + 44
	x = ad + -32
	W = ad + -1
	aa = fl + -4
bM:
	ja = 0
	aO = ja - Z
	qu = d + 1
	if Z == ja {
		ai = ja
		goto B
	}
	Jn = *I(p.Add(a, base.MemoryEA(m, v(u(qu-Z)), 0, 4)))
	Jo = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 4)))
	if Jn != Jo {
		ai = 0
		goto B
	}
	cN = d + 5
	qv = cN + aO
	if u(cN) < u(q) {
		goto bN
	}
	aP = cN
	cP = qv
bO:
	if u(W) <= u(aP) {
		aQ = aP
		jb = cP
		goto C
	}
	Jp = i(*H(p.Add(a, base.MemoryEA(m, v(u(cP)), 0, 2))))
	Jq = i(*H(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 2))))
	if Jp != Jq {
		aQ = aP
		jb = cP
		goto C
	}
	qE = 2
	aQ = aP + qE
	jb = cP + qE
C:
	if u(e) <= u(aQ) {
		qF = aQ
		goto bP
	}
	Jr = i(*B(p.Add(a, base.MemoryEA(m, v(u(jb)), 0, 1))))
	Js = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 1))))
	qF = aQ + base.B2i32(Jr == Js)
bP:
	jc = qF - cN
D:
	ai = jc + 4
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = 999999999
	switch aa {
	default:
	case 1:
		goto bQ
	case 2:
		goto bR
	}
	switch r + -4 {
	default:
	case 1:
		goto bS
	case 2:
		goto bT
	}
	Jt = m.G0
	fo = Jt - 256
	m.G0 = fo
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	y = d - aj
	Ju = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	qG = i(1) << (uint(Ju) % 32)
	jd = *I(p.Add(a, v(u(c))+16))
	if u(qG) < u(y-jd) {
		goto bU
	}
	qH = jd
bV:
	Jv = *I(p.Add(a, v(u(c))+24))
	qI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4)))
	qJ = 4
	if u(qI) < u(qJ) {
		goto bW
	}
	qK = qJ
bX:
	Iq = *J(p.Add(a, v(u(c))+80))
	je = *I(p.Add(a, v(u(c))+36))
	fp = *I(p.Add(a, v(u(c))+40))
	fq = *I(p.Add(a, v(u(c))+92))
	Jw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4)))
	if Jw != 0 {
		goto bY
	}
	fr = c + 44
	cQ = *I(p.Add(a, v(u(c))+28))
	if 385 <= u(y-cQ) {
		goto bZ
	}
	fu = cQ
	jk = fp
	jl = fq
E:
	if u(y) <= u(fu) {
		goto b0
	}
	JE = *I(p.Add(a, v(u(c))+4))
	JF = *I(p.Add(a, v(u(c))+36))
	cR = fu
b1:
	q2 = fr + cR&7<<2
	q3 = *I(p.Add(a, base.MemoryEA(m, v(u(q2)), 0, 4)))
	JG = *I(p.Add(a, base.MemoryEA(m, v(u(JE+8+cR)), 0, 4)))
	JH = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, u(q2))) = i(u(JG*-1640531535^JH) >> (uint(24-JF) % 32))
	q4 = i(u(q3)>>4) & 268435440
	jm = jk + q4
	q5 = 15
	q6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(jm)), 0, 1))))
	if q6&q5 == 1 {
		goto b2
	}
	q7 = 0
b3:
	jn = q7 + (q6+-1)&15
	*B(p.Add(a, u(jm))) = b(jn)
	*B(p.Add(a, base.MemoryEA(m, v(u(jm+jn)), 0, 1))) = b(q3)
	q8 = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(jl+q4<<(uint(q8)%32)+jn<<(uint(q8)%32))), 0, 4))) = cR
	q9 = cR + 1
	if u(q9) < u(y) {
		cR = q9
		goto b1
	}
b0:
	*I(p.Add(a, v(u(c))+28)) = y
	ra = fr + y&7<<2
	JI = *I(p.Add(a, base.MemoryEA(m, v(u(ra)), 0, 4)))
	JJ = *I(p.Add(a, base.MemoryEA(m, v(u(aj+y)), 8, 4)))
	*I(p.Add(a, u(ra))) = i(u(JJ*-1640531535^base.I32_wrap_i64(Iq)) >> (uint(24-je) % 32))
	cS = JI
b4:
	if Jv != 0 {
		goto b5
	}
	rb = qH
b6:
	JL = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, v(u(c))+88)) = JL + cS
	rc = i(u(cS)>>4) & 268435440
	fv = fp + rc
	cT = i(*B(p.Add(a, base.MemoryEA(m, v(u(fv)), 0, 1))))
	jo = 20
	Ir = 0
b7:
	JM = *I(p.Add(a, base.MemoryEA(m, v(u(fv+jo+-8)), 0, 4)))
	rd = JM ^ cS&255*16843009
	re = -2139062144
	Is = Ir<<4 | base.I64_extend_i32_u(i(u((rd|re+-16843009|rd)&re*2113665)>>28))
	rf = jo + -4
	if 7 < u(rf) {
		jo = rf
		Ir = Is
		goto b7
	}
	rg = fq + rc<<2
	rh = base.I32_wrap_i64(Is)
	ri = 65535
	if rh&ri == ri {
		cV = 0
		goto f
	}
	rj = rh ^ -1
	rk = 15
	rl = 0
	e1 = base.I64_extend_i32_u(i(j(i(u(rj&65535)>>(uint(cT&rk)%32)))|j(rj<<(uint((rl-cT)&rk)%32)))) & 65535
	cU = rl
	jp = i(1) << (uint(qK) % 32)
b8:
	if e1 == 0 {
		goto b9
	}
	rm = base.I32_ctz(base.I32_wrap_i64(e1))
ca:
	rn = (rm + cT) & 15
	if rn == 0 {
		fw = cU
		jq = jp
		goto cb
	}
	ro = *I(p.Add(a, base.MemoryEA(m, v(u(rg+rn<<2)), 0, 4)))
	if u(ro) < u(rb) {
		cV = cU
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(fo+cU<<2)), 0, 4))) = ro
	fw = cU + 1
	jq = jp + -1
cb:
	It = (e1 + -1) & e1
	if It == 0 {
		cV = fw
		goto f
	}
	if jq != 0 {
		e1 = It
		cU = fw
		jp = jq
		goto b8
	}
	cV = fw
f:
	rp = 15
	if cT&rp == 1 {
		goto cc
	}
	rq = 0
cd:
	jr = rq + (cT+-1)&15
	*B(p.Add(a, u(fv))) = b(jr)
	*B(p.Add(a, base.MemoryEA(m, v(u(fv+jr)), 0, 1))) = b(cS)
	rr = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = rr + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(rg+jr<<2)), 0, 4))) = rr
	if cV != 0 {
		goto ce
	}
	jx = 3
F:
	m.G0 = fo + 256
	o = jx
a:
	Mz = base.B2i32(u(ai) < u(o))
	if u(ai) < u(o) {
		goto cf
	}
	g6 = ai
cg:
	if u(g6) < 4 {
		goto ch
	}
	if u(ai) < u(o) {
		goto ci
	}
	mo = qu
cj:
	MA = *I(p.Add(a, v(u(k))+12))
	if u(ai) < u(o) {
		goto ck
	}
	mp = 1
cl:
	if u(w) <= u(d) {
		pB = mp
		pC = g6
		pD = mo
		goto g
	}
	g = d
	as = mp
	at = g6
	bA = mo
	mq = d + 9
cm:
	f = g + 1
	if as != 0 {
		goto cn
	}
	ab = 0
	ac = at
	au = bA
c:
	*I(p.Add(a, v(u(k))+8)) = 999999999
	switch aa {
	default:
	case 1:
		goto co
	case 2:
		goto cp
	}
	switch r + -4 {
	default:
	case 1:
		goto cq
	case 2:
		goto cr
	}
	MH = m.G0
	g7 = MH - 256
	m.G0 = g7
	av = *I(p.Add(a, v(u(c))+4))
	L = f - av
	MI = *I(p.Add(a, v(u(c))+184))
	zp = i(1) << (uint(MI) % 32)
	mu = *I(p.Add(a, v(u(c))+16))
	if u(zp) < u(L-mu) {
		goto cs
	}
	zq = mu
ct:
	MJ = *I(p.Add(a, v(u(c))+24))
	zr = *I(p.Add(a, v(u(c))+196))
	zs = 4
	if u(zr) < u(zs) {
		goto cu
	}
	zt = zs
cv:
	IR = *J(p.Add(a, v(u(c))+80))
	mv = *I(p.Add(a, v(u(c))+36))
	g8 = *I(p.Add(a, v(u(c))+40))
	g9 = *I(p.Add(a, v(u(c))+92))
	MK = *I(p.Add(a, v(u(c))+220))
	if MK != 0 {
		goto cw
	}
	ha = c + 44
	dN = *I(p.Add(a, v(u(c))+28))
	if 385 <= u(L-dN) {
		goto cx
	}
	hd = dN
	mB = g8
	mC = g9
G:
	if u(L) <= u(hd) {
		goto cy
	}
	MS = *I(p.Add(a, v(u(c))+4))
	MT = *I(p.Add(a, v(u(c))+36))
	dO = hd
cz:
	zK = ha + dO&7<<2
	zL = *I(p.Add(a, base.MemoryEA(m, v(u(zK)), 0, 4)))
	MU = *I(p.Add(a, base.MemoryEA(m, v(u(MS+8+dO)), 0, 4)))
	MV = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, u(zK))) = i(u(MU*-1640531535^MV) >> (uint(24-MT) % 32))
	zM = i(u(zL)>>4) & 268435440
	mD = mB + zM
	zN = 15
	zO = i(*B(p.Add(a, base.MemoryEA(m, v(u(mD)), 0, 1))))
	if zO&zN == 1 {
		goto cA
	}
	zP = 0
cB:
	mE = zP + (zO+-1)&15
	*B(p.Add(a, u(mD))) = b(mE)
	*B(p.Add(a, base.MemoryEA(m, v(u(mD+mE)), 0, 1))) = b(zL)
	zQ = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(mC+zM<<(uint(zQ)%32)+mE<<(uint(zQ)%32))), 0, 4))) = dO
	zR = dO + 1
	if u(zR) < u(L) {
		dO = zR
		goto cz
	}
cy:
	*I(p.Add(a, v(u(c))+28)) = L
	zS = ha + L&7<<2
	MW = *I(p.Add(a, base.MemoryEA(m, v(u(zS)), 0, 4)))
	MX = *I(p.Add(a, base.MemoryEA(m, v(u(av+L)), 8, 4)))
	*I(p.Add(a, u(zS))) = i(u(MX*-1640531535^base.I32_wrap_i64(IR)) >> (uint(24-mv) % 32))
	dP = MW
cC:
	if MJ != 0 {
		goto cD
	}
	zT = zq
cE:
	MZ = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, v(u(c))+88)) = MZ + dP
	zU = i(u(dP)>>4) & 268435440
	he = g8 + zU
	dQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(he)), 0, 1))))
	mF = 20
	IS = 0
cF:
	M0 = *I(p.Add(a, base.MemoryEA(m, v(u(he+mF+-8)), 0, 4)))
	zV = M0 ^ dP&255*16843009
	zW = -2139062144
	IT = IS<<4 | base.I64_extend_i32_u(i(u((zV|zW+-16843009|zV)&zW*2113665)>>28))
	zX = mF + -4
	if 7 < u(zX) {
		mF = zX
		IS = IT
		goto cF
	}
	zY = g9 + zU<<2
	zZ = base.I32_wrap_i64(IT)
	z0 = 65535
	if zZ&z0 == z0 {
		dS = 0
		goto h
	}
	z1 = zZ ^ -1
	z2 = 15
	z3 = 0
	fa = base.I64_extend_i32_u(i(j(i(u(z1&65535)>>(uint(dQ&z2)%32)))|j(z1<<(uint((z3-dQ)&z2)%32)))) & 65535
	dR = z3
	mG = i(1) << (uint(zt) % 32)
cG:
	if fa == 0 {
		goto cH
	}
	z4 = base.I32_ctz(base.I32_wrap_i64(fa))
cI:
	z5 = (z4 + dQ) & 15
	if z5 == 0 {
		hf = dR
		mH = mG
		goto cJ
	}
	z6 = *I(p.Add(a, base.MemoryEA(m, v(u(zY+z5<<2)), 0, 4)))
	if u(z6) < u(zT) {
		dS = dR
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g7+dR<<2)), 0, 4))) = z6
	hf = dR + 1
	mH = mG + -1
cJ:
	IU = (fa + -1) & fa
	if IU == 0 {
		dS = hf
		goto h
	}
	if mH != 0 {
		fa = IU
		dR = hf
		mG = mH
		goto cG
	}
	dS = hf
h:
	z7 = 15
	if dQ&z7 == 1 {
		goto cK
	}
	z8 = 0
cL:
	mI = z8 + (dQ+-1)&15
	*B(p.Add(a, u(he))) = b(mI)
	*B(p.Add(a, base.MemoryEA(m, v(u(he+mI)), 0, 1))) = b(dP)
	z9 = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = z9 + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(zY+mI<<2)), 0, 4))) = z9
	if dS != 0 {
		goto cM
	}
	mO = 3
H:
	m.G0 = g7 + 256
	s = mO
b:
	if u(s) < 4 {
		pB = ab
		pC = ac
		pD = au
		goto g
	}
	Hy = 2
	pA = *I(p.Add(a, v(u(k))+8))
	if s<<(uint(Hy)%32)+base.I32_clz(pA)+-31 <= base.I32_clz(ab)+ac<<(uint(Hy)%32)+-27 {
		pB = ab
		pC = ac
		pD = au
		goto g
	}
	if u(f) < u(w) {
		g = f
		as = pA
		at = s
		bA = f
		mq = mq + 1
		goto cm
	}
	aE = f
	eI = s
	cn = pA
cN:
	if 4 <= u(cn) {
		goto cO
	}
	co = aE
	pK = eI
	iQ = i9
	pL = Z
cP:
	aF = co - n
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if u(x) < u(co) {
		goto cQ
	}
	Sl = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	HB = 8
	Sm = *J(p.Add(a, base.MemoryEA(m, v(u(n+HB)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aG+HB)), 0, 8))) = Sm
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = Sl
	eK = *I(p.Add(a, v(u(l))+12))
	if 16 < u(aF) {
		goto cR
	}
	*I(p.Add(a, v(u(l))+12)) = eK + aF
	PJ = *I(p.Add(a, v(u(l))+4))
	aH = PJ
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4))) = cn
	*H(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 2))) = h(aF)
	HP = pK + -3
	if u(HP) < 65536 {
		goto cS
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 4))) = 2
	PN = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4))) = (aH - PN) >> 3
cS:
	*H(p.Add(a, base.MemoryEA(m, v(u(aH)), 6, 2))) = h(HP)
	HQ = aH + 8
	*I(p.Add(a, v(u(l))+4)) = HQ
	PO = *I(p.Add(a, v(u(c))+220))
	if PO == 0 {
		goto cT
	}
	iR = *I(p.Add(a, v(u(c))+28))
	HR = X + iR
	HS = ag - HR
	HT = 8
	if u(HS) < u(HT) {
		goto cU
	}
	HU = HT
cV:
	if u(w) < u(HR) {
		goto cW
	}
	pQ = HU
cX:
	if u(iR+pQ) <= u(iR) {
		goto cY
	}
	HV = *I(p.Add(a, v(u(c))+36))
	Ji = base.I64_extend_i32_u(56 - HV)
	qb = *J(p.Add(a, v(u(c))+80))
	HW = pQ
	iS = iR
cZ:
	pR = X + iS
	switch af + -5 {
	case 0:
		goto c0
	case 1:
		goto c1
	default:
	}
	PP = *I(p.Add(a, base.MemoryEA(m, v(u(pR)), 0, 4)))
	pS = i(u(PP*-1640531535^base.I32_wrap_i64(qb)) >> (uint(24-HV) % 32))
J:
	if !(u(ae) <= 4) {
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah+iS&7<<2)), 0, 4))) = pS
	HX = HW + -1
	if HX != 0 {
		HW = HX
		iS = iS + 1
		goto cZ
	}
cY:
	*I(p.Add(a, v(u(c))+220)) = 0
cT:
	iT = co + pK
	if iQ == 0 {
		goto K
	}
	if u(w) < u(iT) {
		goto K
	}
	pT = iT
	pU = HQ
	pV = iQ
	pW = pL
	t = pT
	HY = pU
	aI = pV
	ct = pW
c2:
	PQ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	PR = *I(p.Add(a, base.MemoryEA(m, v(u(t-aI)), 0, 4)))
	if PQ == PR {
		goto c3
	}
	eO = c
	eP = l
	cy = aJ
	cz = t
	eQ = q
	cA = k
	cB = aK
	cC = aL
	eR = X
	eS = Y
	cD = t
	cE = aM
	cF = aN
	eT = ae
	eU = af
	cG = e
	eV = ag
	cH = w
	cI = ct
	cJ = aI
	eW = r
	eX = ah
	eY = x
	eZ = W
	e0 = aa
d:
	if u(cD) < u(cH) {
		c = eO
		l = eP
		aJ = cy
		n = cz
		q = eQ
		k = cA
		aK = cB
		aL = cC
		X = eR
		Y = eS
		d = cD
		aM = cE
		aN = cF
		ae = eT
		af = eU
		e = cG
		ag = eV
		w = cH
		Z = cI
		i9 = cJ
		r = eW
		ah = eX
		x = eY
		W = eZ
		aa = e0
		goto bM
	}
	pZ = cy
	If = cz
	Ig = cA
	Ih = cB
	p0 = cC
	p1 = cE
	Ii = cF
	Ij = cG
	iV = cI
	p2 = cJ
bH:
	if p1 != 0 {
		goto c4
	}
	Ik = 0
c5:
	if iV != 0 {
		goto c6
	}
	Il = Ik
c7:
	*I(p.Add(a, base.MemoryEA(m, v(u(pZ)), 0, 4))) = Il
	if Ii != 0 {
		goto c8
	}
	p3 = 0
c9:
	if iV != 0 {
		goto da
	}
	Im = p3
db:
	if p1 != 0 {
		goto dc
	}
	In = p3
dd:
	if p2 != 0 {
		goto de
	}
	Io = In
df:
	*I(p.Add(a, base.MemoryEA(m, v(u(pZ)), 4, 4))) = Io
	m.G0 = Ig + 16
	return Ij - If
bn:
	qe = iY - qd
	goto bo
bp:
	qf = fj
	goto bq
br:
	i1 = qi
	goto bs
bt:
	fl = i1
	goto bu
bv:
	qo = qm
	goto bw
bx:
	i3 = 0
	goto by
bC:
	P0 = *J(p.Add(a, base.MemoryEA(m, v(u(i4)), 0, 8)))
	i5 = base.I32_wrap_i64(j(v(P0*-3523014627193847808^p4) >> (uint(Ip) % 64)))
	goto A
bB:
	PZ = *J(p.Add(a, base.MemoryEA(m, v(u(i4)), 0, 8)))
	i5 = base.I32_wrap_i64(j(v(PZ*-3523014627271114752^p4) >> (uint(Ip) % 64)))
	goto A
bD:
	i6 = 0
	goto bE
bF:
	i7 = 0
	goto bG
bI:
	i8 = iZ
	goto bJ
bK:
	qt = i8
	goto bL
dg:
	jc = i(u(base.I32_ctz(qx^qw)) >> 3)
	goto D
bN:
	qw = *I(p.Add(a, base.MemoryEA(m, v(u(qv)), 0, 4)))
	qx = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 4)))
	if qw != qx {
		goto dg
	}
	qy = d + 9
	cO = 0
dh:
	qz = qy + cO
	if u(q) <= u(qz) {
		goto di
	}
	qA = cO + 4
	qB = *I(p.Add(a, base.MemoryEA(m, v(u(qy+aO+cO)), 0, 4)))
	qC = *I(p.Add(a, base.MemoryEA(m, v(u(qz)), 0, 4)))
	if qB == qC {
		cO = qA
		goto dh
	}
	jc = i(u(base.I32_ctz(qC^qB))>>3) + qA
	goto D
di:
	qD = d + cO + 9
	aP = qD
	cP = qD + aO
	goto bO
bR:
	switch r + -4 {
	default:
	case 1:
		goto dj
	case 2:
		goto dk
	}
	LB = m.G0
	gx = LB - 256
	m.G0 = gx
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	F = d - ap
	LC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	wo = i(1) << (uint(LC) % 32)
	lh = *I(p.Add(a, v(u(c))+16))
	if u(wo) < u(F-lh) {
		goto dl
	}
	wp = lh
dm:
	LD = *I(p.Add(a, v(u(c))+24))
	wq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4)))
	wr = 4
	if u(wq) < u(wr) {
		goto dn
	}
	ws = wr
do:
	II = *J(p.Add(a, v(u(c))+80))
	li = *I(p.Add(a, v(u(c))+36))
	gy = *I(p.Add(a, v(u(c))+40))
	gz = *I(p.Add(a, v(u(c))+92))
	LE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4)))
	if LE != 0 {
		goto dp
	}
	gA = c + 44
	ds = *I(p.Add(a, v(u(c))+28))
	if 385 <= u(F-ds) {
		goto dq
	}
	gD = ds
	lo = gy
	lp = gz
L:
	if u(F) <= u(gD) {
		goto dr
	}
	LI = *I(p.Add(a, v(u(c))+4))
	LJ = *I(p.Add(a, v(u(c))+36))
	dt = gD
ds:
	wK = gA + dt&7<<2
	wL = *I(p.Add(a, base.MemoryEA(m, v(u(wK)), 0, 4)))
	QH = *J(p.Add(a, base.MemoryEA(m, v(u(LI+8+dt)), 0, 8)))
	QI = *J(p.Add(a, v(u(c))+80))
	QJ = j(v(QH*-3523014627193847808^QI) >> (uint(base.I64_extend_i32_u(56-LJ)) % 64))
	*U(p.Add(a, u(wK))) = u(QJ)
	wM = i(u(wL)>>4) & 268435440
	lq = lo + wM
	wN = 15
	wO = i(*B(p.Add(a, base.MemoryEA(m, v(u(lq)), 0, 1))))
	if wO&wN == 1 {
		goto dt
	}
	wP = 0
du:
	lr = wP + (wO+-1)&15
	*B(p.Add(a, u(lq))) = b(lr)
	*B(p.Add(a, base.MemoryEA(m, v(u(lq+lr)), 0, 1))) = b(wL)
	wQ = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(lp+wM<<(uint(wQ)%32)+lr<<(uint(wQ)%32))), 0, 4))) = dt
	wR = dt + 1
	if u(wR) < u(F) {
		dt = wR
		goto ds
	}
dr:
	*I(p.Add(a, v(u(c))+28)) = F
	wS = gA + F&7<<2
	LK = *I(p.Add(a, base.MemoryEA(m, v(u(wS)), 0, 4)))
	QK = *J(p.Add(a, base.MemoryEA(m, v(u(ap+F)), 8, 8)))
	QL = j(v(QK*-3523014627193847808^II) >> (uint(base.I64_extend_i32_u(56-li)) % 64))
	*U(p.Add(a, u(wS))) = u(QL)
	du = LK
dv:
	if LD != 0 {
		goto dw
	}
	wT = wp
dx:
	LL = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, v(u(c))+88)) = LL + du
	wU = i(u(du)>>4) & 268435440
	gE = gy + wU
	dv = i(*B(p.Add(a, base.MemoryEA(m, v(u(gE)), 0, 1))))
	ls = 20
	IJ = 0
dy:
	LM = *I(p.Add(a, base.MemoryEA(m, v(u(gE+ls+-8)), 0, 4)))
	wV = LM ^ du&255*16843009
	wW = -2139062144
	IK = IJ<<4 | base.I64_extend_i32_u(i(u((wV|wW+-16843009|wV)&wW*2113665)>>28))
	wX = ls + -4
	if 7 < u(wX) {
		ls = wX
		IJ = IK
		goto dy
	}
	wY = gz + wU<<2
	wZ = base.I32_wrap_i64(IK)
	w0 = 65535
	if wZ&w0 == w0 {
		dx = 0
		goto i
	}
	w1 = wZ ^ -1
	w2 = 15
	w3 = 0
	dw = w3
	e7 = base.I64_extend_i32_u(i(j(i(u(w1&65535)>>(uint(dv&w2)%32)))|j(w1<<(uint((w3-dv)&w2)%32)))) & 65535
	lt = i(1) << (uint(ws) % 32)
dz:
	if e7 == 0 {
		goto dA
	}
	w4 = base.I32_ctz(base.I32_wrap_i64(e7))
dB:
	w5 = (w4 + dv) & 15
	if w5 == 0 {
		gF = dw
		lu = lt
		goto dC
	}
	w6 = *I(p.Add(a, base.MemoryEA(m, v(u(wY+w5<<2)), 0, 4)))
	if u(w6) < u(wT) {
		dx = dw
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(gx+dw<<2)), 0, 4))) = w6
	gF = dw + 1
	lu = lt + -1
dC:
	IL = (e7 + -1) & e7
	if IL == 0 {
		dx = gF
		goto i
	}
	if lu != 0 {
		dw = gF
		e7 = IL
		lt = lu
		goto dz
	}
	dx = gF
i:
	w7 = 15
	if dv&w7 == 1 {
		goto dD
	}
	w8 = 0
dE:
	lv = w8 + (dv+-1)&15
	*B(p.Add(a, u(gE))) = b(lv)
	*B(p.Add(a, base.MemoryEA(m, v(u(gE+lv)), 0, 1))) = b(du)
	w9 = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = w9 + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(wY+lv<<2)), 0, 4))) = w9
	if dx != 0 {
		goto dF
	}
	lB = 3
M:
	m.G0 = gx + 256
	o = lB
	goto a
bQ:
	switch r + -4 {
	default:
	case 1:
		goto dG
	case 2:
		goto dH
	}
	KJ = m.G0
	fX = KJ - 256
	m.G0 = fX
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	C = d - am
	KK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	tx = i(1) << (uint(KK) % 32)
	kf = *I(p.Add(a, v(u(c))+16))
	if u(tx) < u(C-kf) {
		goto dI
	}
	ty = kf
dJ:
	KL = *I(p.Add(a, v(u(c))+24))
	tz = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4)))
	tA = 4
	if u(tz) < u(tA) {
		goto dK
	}
	tB = tA
dL:
	Iz = *J(p.Add(a, v(u(c))+80))
	kg = *I(p.Add(a, v(u(c))+36))
	fY = *I(p.Add(a, v(u(c))+40))
	fZ = *I(p.Add(a, v(u(c))+92))
	KM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4)))
	if KM != 0 {
		goto dM
	}
	f0 = c + 44
	c9 = *I(p.Add(a, v(u(c))+28))
	if 385 <= u(C-c9) {
		goto dN
	}
	f3 = c9
	km = fY
	kn = fZ
N:
	if u(C) <= u(f3) {
		goto dO
	}
	KQ = *I(p.Add(a, v(u(c))+4))
	KR = *I(p.Add(a, v(u(c))+36))
	da = f3
dP:
	tT = f0 + da&7<<2
	tU = *I(p.Add(a, base.MemoryEA(m, v(u(tT)), 0, 4)))
	P7 = *J(p.Add(a, base.MemoryEA(m, v(u(KQ+8+da)), 0, 8)))
	P8 = *J(p.Add(a, v(u(c))+80))
	P9 = j(v(P7*-3523014627271114752^P8) >> (uint(base.I64_extend_i32_u(56-KR)) % 64))
	*U(p.Add(a, u(tT))) = u(P9)
	tV = i(u(tU)>>4) & 268435440
	ko = km + tV
	tW = 15
	tX = i(*B(p.Add(a, base.MemoryEA(m, v(u(ko)), 0, 1))))
	if tX&tW == 1 {
		goto dQ
	}
	tY = 0
dR:
	kp = tY + (tX+-1)&15
	*B(p.Add(a, u(ko))) = b(kp)
	*B(p.Add(a, base.MemoryEA(m, v(u(ko+kp)), 0, 1))) = b(tU)
	tZ = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(kn+tV<<(uint(tZ)%32)+kp<<(uint(tZ)%32))), 0, 4))) = da
	t0 = da + 1
	if u(t0) < u(C) {
		da = t0
		goto dP
	}
dO:
	*I(p.Add(a, v(u(c))+28)) = C
	t1 = f0 + C&7<<2
	KS = *I(p.Add(a, base.MemoryEA(m, v(u(t1)), 0, 4)))
	Qa = *J(p.Add(a, base.MemoryEA(m, v(u(am+C)), 8, 8)))
	Qb = j(v(Qa*-3523014627271114752^Iz) >> (uint(base.I64_extend_i32_u(56-kg)) % 64))
	*U(p.Add(a, u(t1))) = u(Qb)
	db = KS
dS:
	if KL != 0 {
		goto dT
	}
	t2 = ty
dU:
	KT = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, v(u(c))+88)) = KT + db
	t3 = i(u(db)>>4) & 268435440
	f4 = fY + t3
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(f4)), 0, 1))))
	kq = 20
	IA = 0
dV:
	KU = *I(p.Add(a, base.MemoryEA(m, v(u(f4+kq+-8)), 0, 4)))
	t4 = KU ^ db&255*16843009
	t5 = -2139062144
	IB = IA<<4 | base.I64_extend_i32_u(i(u((t4|t5+-16843009|t4)&t5*2113665)>>28))
	t6 = kq + -4
	if 7 < u(t6) {
		kq = t6
		IA = IB
		goto dV
	}
	t7 = fZ + t3<<2
	t8 = base.I32_wrap_i64(IB)
	t9 = 65535
	if t8&t9 == t9 {
		de = 0
		goto j
	}
	ua = t8 ^ -1
	ub = 15
	uc = 0
	dd = uc
	e4 = base.I64_extend_i32_u(i(j(i(u(ua&65535)>>(uint(dc&ub)%32)))|j(ua<<(uint((uc-dc)&ub)%32)))) & 65535
	kr = i(1) << (uint(tB) % 32)
dW:
	if e4 == 0 {
		goto dX
	}
	ud = base.I32_ctz(base.I32_wrap_i64(e4))
dY:
	ue = (ud + dc) & 15
	if ue == 0 {
		f5 = dd
		ks = kr
		goto dZ
	}
	uf = *I(p.Add(a, base.MemoryEA(m, v(u(t7+ue<<2)), 0, 4)))
	if u(uf) < u(t2) {
		de = dd
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(fX+dd<<2)), 0, 4))) = uf
	f5 = dd + 1
	ks = kr + -1
dZ:
	IC = (e4 + -1) & e4
	if IC == 0 {
		de = f5
		goto j
	}
	if ks != 0 {
		dd = f5
		e4 = IC
		kr = ks
		goto dW
	}
	de = f5
j:
	ug = 15
	if dc&ug == 1 {
		goto d0
	}
	uh = 0
d1:
	kt = uh + (dc+-1)&15
	*B(p.Add(a, u(f4))) = b(kt)
	*B(p.Add(a, base.MemoryEA(m, v(u(f4+kt)), 0, 1))) = b(db)
	ui = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = ui + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(t7+kt<<2)), 0, 4))) = ui
	if de != 0 {
		goto d2
	}
	kz = 3
O:
	m.G0 = fX + 256
	o = kz
	goto a
bT:
	Kj = m.G0
	fL = Kj - 256
	m.G0 = fL
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	A = d - al
	Kk = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	sA = i(1) << (uint(Kk) % 32)
	jU = *I(p.Add(a, v(u(c))+16))
	if u(sA) < u(A-jU) {
		goto d3
	}
	sB = jU
d4:
	Kl = *I(p.Add(a, v(u(c))+24))
	sC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4)))
	sD = 6
	if u(sC) < u(sD) {
		goto d5
	}
	sE = sD
d6:
	Iw = *J(p.Add(a, v(u(c))+80))
	jV = *I(p.Add(a, v(u(c))+36))
	fM = *I(p.Add(a, v(u(c))+40))
	fN = *I(p.Add(a, v(u(c))+92))
	Km = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4)))
	if Km != 0 {
		goto d7
	}
	fO = c + 44
	c3 = *I(p.Add(a, v(u(c))+28))
	if 385 <= u(A-c3) {
		goto d8
	}
	fR = c3
	j1 = fM
	j2 = fN
P:
	if u(A) <= u(fR) {
		goto d9
	}
	Ku = *I(p.Add(a, v(u(c))+4))
	Kv = *I(p.Add(a, v(u(c))+36))
	c4 = fR
ea:
	sX = 2
	sY = fO + c4&7<<(uint(sX)%32)
	sZ = *I(p.Add(a, base.MemoryEA(m, v(u(sY)), 0, 4)))
	Kw = *I(p.Add(a, base.MemoryEA(m, v(u(Ku+8+c4)), 0, 4)))
	Kx = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, u(sY))) = i(u(Kw*-1640531535^Kx) >> (uint(24-Kv) % 32))
	s0 = i(u(sZ)>>(uint(sX)%32)) & 1073741760
	j3 = j1 + s0
	s1 = 63
	s2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(j3)), 0, 1))))
	if s2&s1 == 1 {
		goto eb
	}
	s3 = 0
ec:
	j4 = s3 + (s2+-1)&63
	*B(p.Add(a, u(j3))) = b(j4)
	*B(p.Add(a, base.MemoryEA(m, v(u(j3+j4)), 0, 1))) = b(sZ)
	s4 = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(j2+s0<<(uint(s4)%32)+j4<<(uint(s4)%32))), 0, 4))) = c4
	s5 = c4 + 1
	if u(s5) < u(A) {
		c4 = s5
		goto ea
	}
d9:
	*I(p.Add(a, v(u(c))+28)) = A
	s6 = fO + A&7<<2
	Ky = *I(p.Add(a, base.MemoryEA(m, v(u(s6)), 0, 4)))
	Kz = *I(p.Add(a, base.MemoryEA(m, v(u(al+A)), 8, 4)))
	*I(p.Add(a, u(s6))) = i(u(Kz*-1640531535^base.I32_wrap_i64(Iw)) >> (uint(24-jV) % 32))
	c5 = Ky
ed:
	if Kl != 0 {
		goto ee
	}
	s7 = sB
ef:
	KB = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, v(u(c))+88)) = KB + c5
	s8 = i(u(c5)>>2) & 1073741760
	fS = fM + s8
	fT = i(*B(p.Add(a, base.MemoryEA(m, v(u(fS)), 0, 1))))
	j5 = 68
	Ix = 0
eg:
	KC = *I(p.Add(a, base.MemoryEA(m, v(u(fS+j5+-8)), 0, 4)))
	s9 = KC ^ c5&255*16843009
	ta = -2139062144
	p5 = Ix<<4 | base.I64_extend_i32_u(i(u((s9|ta+-16843009|s9)&ta*2113665)>>28))
	tb = j5 + -4
	if 7 < u(tb) {
		j5 = tb
		Ix = p5
		goto eg
	}
	tc = fN + s8<<2
	if p5 == -1 {
		c7 = 0
		goto k
	}
	e3 = base.I64_rotr(p5^-1, base.I64_extend_i32_u(fT))
	c6 = 0
	j6 = i(1) << (uint(sE) % 32)
eh:
	td = base.I32_wrap_i64(e3)
	if td != 0 {
		goto ei
	}
	te = base.I32_ctz(base.I32_wrap_i64(j(v(e3)>>32))) ^ 32
ej:
	tf = (te + fT) & 63
	if tf == 0 {
		fU = c6
		j7 = j6
		goto ek
	}
	tg = *I(p.Add(a, base.MemoryEA(m, v(u(tc+tf<<2)), 0, 4)))
	if u(tg) < u(s7) {
		c7 = c6
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(fL+c6<<2)), 0, 4))) = tg
	fU = c6 + 1
	j7 = j6 + -1
ek:
	Iy = (e3 + -1) & e3
	if Iy == 0 {
		c7 = fU
		goto k
	}
	if j7 != 0 {
		e3 = Iy
		c6 = fU
		j6 = j7
		goto eh
	}
	c7 = fU
k:
	th = 63
	if fT&th == 1 {
		goto el
	}
	ti = 0
em:
	j8 = ti + (fT+-1)&63
	*B(p.Add(a, u(fS))) = b(j8)
	*B(p.Add(a, base.MemoryEA(m, v(u(fS+j8)), 0, 1))) = b(c5)
	tj = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = tj + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(tc+j8<<2)), 0, 4))) = tj
	if c7 != 0 {
		goto en
	}
	ke = 3
Q:
	m.G0 = fL + 256
	o = ke
	goto a
bS:
	JT = m.G0
	fz = JT - 256
	m.G0 = fz
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	z = d - ak
	JU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	rF = i(1) << (uint(JU) % 32)
	jy = *I(p.Add(a, v(u(c))+16))
	if u(rF) < u(z-jy) {
		goto eo
	}
	rG = jy
ep:
	JV = *I(p.Add(a, v(u(c))+24))
	rH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4)))
	rI = 5
	if u(rH) < u(rI) {
		goto eq
	}
	rJ = rI
er:
	Iu = *J(p.Add(a, v(u(c))+80))
	jz = *I(p.Add(a, v(u(c))+36))
	fA = *I(p.Add(a, v(u(c))+40))
	fB = *I(p.Add(a, v(u(c))+92))
	JW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4)))
	if JW != 0 {
		goto es
	}
	fC = c + 44
	cX = *I(p.Add(a, v(u(c))+28))
	if 385 <= u(z-cX) {
		goto et
	}
	fF = cX
	jF = fA
	jG = fB
R:
	if u(z) <= u(fF) {
		goto eu
	}
	J4 = *I(p.Add(a, v(u(c))+4))
	J5 = *I(p.Add(a, v(u(c))+36))
	cY = fF
ev:
	r1 = fC + cY&7<<2
	r2 = *I(p.Add(a, base.MemoryEA(m, v(u(r1)), 0, 4)))
	J6 = *I(p.Add(a, base.MemoryEA(m, v(u(J4+8+cY)), 0, 4)))
	J7 = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, u(r1))) = i(u(J6*-1640531535^J7) >> (uint(24-J5) % 32))
	r3 = i(u(r2)>>3) & 536870880
	jH = jF + r3
	r4 = 31
	r5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(jH)), 0, 1))))
	if r5&r4 == 1 {
		goto ew
	}
	r6 = 0
ex:
	jI = r6 + (r5+-1)&31
	*B(p.Add(a, u(jH))) = b(jI)
	*B(p.Add(a, base.MemoryEA(m, v(u(jH+jI)), 0, 1))) = b(r2)
	r7 = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(jG+r3<<(uint(r7)%32)+jI<<(uint(r7)%32))), 0, 4))) = cY
	r8 = cY + 1
	if u(r8) < u(z) {
		cY = r8
		goto ev
	}
eu:
	*I(p.Add(a, v(u(c))+28)) = z
	r9 = fC + z&7<<2
	J8 = *I(p.Add(a, base.MemoryEA(m, v(u(r9)), 0, 4)))
	J9 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+z)), 8, 4)))
	*I(p.Add(a, u(r9))) = i(u(J9*-1640531535^base.I32_wrap_i64(Iu)) >> (uint(24-jz) % 32))
	cZ = J8
ey:
	if JV != 0 {
		goto ez
	}
	sa = rG
eA:
	Kb = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, v(u(c))+88)) = Kb + cZ
	sb = i(u(cZ)>>3) & 536870880
	fG = fA + sb
	fH = i(*B(p.Add(a, base.MemoryEA(m, v(u(fG)), 0, 1))))
	jJ = 36
	sc = 0
eB:
	Kc = *I(p.Add(a, base.MemoryEA(m, v(u(fG+jJ+-8)), 0, 4)))
	sd = Kc ^ cZ&255*16843009
	se = -2139062144
	jK = sc<<4 | i(u((sd|se+-16843009|sd)&se*2113665)>>28)
	sf = jJ + -4
	if 7 < u(sf) {
		jJ = sf
		sc = jK
		goto eB
	}
	sg = fB + sb<<2
	if jK == -1 {
		c1 = 0
		goto l
	}
	e2 = base.I64_extend_i32_u(base.I32_rotr(jK^-1, fH))
	c0 = 0
	jL = i(1) << (uint(rJ) % 32)
eC:
	if e2 == 0 {
		goto eD
	}
	sh = base.I32_ctz(base.I32_wrap_i64(e2))
eE:
	si = (sh + fH) & 31
	if si == 0 {
		fI = c0
		jM = jL
		goto eF
	}
	sj = *I(p.Add(a, base.MemoryEA(m, v(u(sg+si<<2)), 0, 4)))
	if u(sj) < u(sa) {
		c1 = c0
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(fz+c0<<2)), 0, 4))) = sj
	fI = c0 + 1
	jM = jL + -1
eF:
	Iv = (e2 + -1) & e2
	if Iv == 0 {
		c1 = fI
		goto l
	}
	if jM != 0 {
		e2 = Iv
		c0 = fI
		jL = jM
		goto eC
	}
	c1 = fI
l:
	sk = 31
	if fH&sk == 1 {
		goto eG
	}
	sl = 0
eH:
	jN = sl + (fH+-1)&31
	*B(p.Add(a, u(fG))) = b(jN)
	*B(p.Add(a, base.MemoryEA(m, v(u(fG+jN)), 0, 1))) = b(cZ)
	sm = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = sm + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(sg+jN<<2)), 0, 4))) = sm
	if c1 != 0 {
		goto eI
	}
	jT = 3
S:
	m.G0 = fz + 256
	o = jT
	goto a
bU:
	qH = y - qG
	goto bV
bW:
	qK = qI
	goto bX
bY:
	JK = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, v(u(c))+28)) = y
	cS = i(u(JK*-1640531535^base.I32_wrap_i64(Iq)) >> (uint(24-je) % 32))
	goto b4
bZ:
	if 4294967199 < u(cQ) {
		jh = fp
		ji = fq
		goto eJ
	}
	fs = 0
eK:
	qL = cQ + fs
	qM = fr + qL&7<<2
	qN = *I(p.Add(a, base.MemoryEA(m, v(u(qM)), 0, 4)))
	Jx = *I(p.Add(a, base.MemoryEA(m, v(u(aj+8+cQ+fs)), 0, 4)))
	Jy = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, u(qM))) = i(u(Jx*-1640531535^Jy) >> (uint(24-je) % 32))
	qO = i(u(qN)>>4) & 268435440
	jf = fp + qO
	qP = 15
	qQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(jf)), 0, 1))))
	if qQ&qP == 1 {
		goto eL
	}
	qR = 0
eM:
	jg = qR + (qQ+-1)&15
	*B(p.Add(a, u(jf))) = b(jg)
	*B(p.Add(a, base.MemoryEA(m, v(u(jf+jg)), 0, 1))) = b(qN)
	qS = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(fq+qO<<(uint(qS)%32)+jg<<(uint(qS)%32))), 0, 4))) = qL
	qT = fs + 1
	if qT != 96 {
		fs = qT
		goto eK
	}
	Jz = *I(p.Add(a, v(u(c))+40))
	JA = *I(p.Add(a, v(u(c))+92))
	jh = Jz
	ji = JA
eJ:
	aR = y + -32
	qU = 1
	qV = d + qU
	qW = aj + aR
	qX = qV - qW + qU
	qY = 8
	if u(qX) < u(qY) {
		goto eN
	}
	qZ = qY
eO:
	if u(qV) < u(qW) {
		goto eP
	}
	jj = qZ
eQ:
	if u(aR+jj) <= u(aR) {
		fu = aR
		jk = jh
		jl = ji
		goto E
	}
	JB = *I(p.Add(a, v(u(c))+36))
	JC = *I(p.Add(a, v(u(c))+80))
	ft = aR
	q0 = jj
eR:
	JD = *I(p.Add(a, base.MemoryEA(m, v(u(aj+ft)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(fr+ft&7<<2)), 0, 4))) = i(u(JD*-1640531535^JC) >> (uint(24-JB) % 32))
	q1 = q0 + -1
	if q1 != 0 {
		ft = ft + 1
		q0 = q1
		goto eR
	}
	fu = aR
	jk = jh
	jl = ji
	goto E
eL:
	qR = qP
	goto eM
eN:
	qZ = qX
	goto eO
eP:
	jj = 0
	goto eQ
b2:
	q7 = q5
	goto b3
b5:
	rb = jd
	goto b6
b9:
	rm = 0
	goto ca
cc:
	rq = rp
	goto cd
ce:
	rs = -3
	rt = 4
	ru = 3
	rv = e + rs
	js = 0
	aS = ru
eS:
	jt = *I(p.Add(a, base.MemoryEA(m, v(u(fo+js<<2)), 0, 4)))
	ju = aj + jt
	JN = *I(p.Add(a, base.MemoryEA(m, v(u(ju+aS+-3)), 0, 4)))
	JO = *I(p.Add(a, base.MemoryEA(m, v(u(d+rs+aS)), 0, 4)))
	if JN != JO {
		fy = aS
		goto T
	}
	if u(d) < u(rv) {
		goto eT
	}
	aT = d
	cW = ju
eU:
	if u(e+-1) <= u(aT) {
		aU = aT
		jw = cW
		goto U
	}
	JP = i(*H(p.Add(a, base.MemoryEA(m, v(u(cW)), 0, 2))))
	JQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 2))))
	if JP != JQ {
		aU = aT
		jw = cW
		goto U
	}
	rC = 2
	aU = aT + rC
	jw = cW + rC
U:
	if u(e) <= u(aU) {
		rD = aU
		goto eV
	}
	JR = i(*B(p.Add(a, base.MemoryEA(m, v(u(jw)), 0, 1))))
	JS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))))
	rD = aU + base.B2i32(JR == JS)
eV:
	aV = rD - d
V:
	if u(aV) <= u(aS) {
		fy = aS
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k+12)), 0, 4))) = y + ru - jt
	if d+aV == e {
		jx = aV
		goto F
	}
	fy = aV
T:
	rE = js + 1
	if rE != cV {
		js = rE
		aS = fy
		goto eS
	}
	jx = fy
	goto F
eT:
	rw = *I(p.Add(a, base.MemoryEA(m, v(u(ju)), 0, 4)))
	rx = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if rw != rx {
		goto eW
	}
	fx = 0
eX:
	ry = aj + rt + jt + fx
	jv = d + rt + fx
	if u(rv) <= u(jv) {
		aT = jv
		cW = ry
		goto eU
	}
	rz = fx + 4
	rA = *I(p.Add(a, base.MemoryEA(m, v(u(ry)), 0, 4)))
	rB = *I(p.Add(a, base.MemoryEA(m, v(u(jv)), 0, 4)))
	if rA == rB {
		fx = rz
		goto eX
	}
	aV = i(u(base.I32_ctz(rB^rA))>>3) + rz
	goto V
eW:
	aV = i(u(base.I32_ctz(rx^rw)) >> 3)
	goto V
eo:
	rG = z - rF
	goto ep
eq:
	rJ = rH
	goto er
es:
	Ka = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, v(u(c))+28)) = z
	cZ = i(u(Ka*-1640531535^base.I32_wrap_i64(Iu)) >> (uint(24-jz) % 32))
	goto ey
et:
	if 4294967199 < u(cX) {
		jC = fA
		jD = fB
		goto eY
	}
	fD = 0
eZ:
	rK = cX + fD
	rL = fC + rK&7<<2
	rM = *I(p.Add(a, base.MemoryEA(m, v(u(rL)), 0, 4)))
	JX = *I(p.Add(a, base.MemoryEA(m, v(u(ak+8+cX+fD)), 0, 4)))
	JY = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, u(rL))) = i(u(JX*-1640531535^JY) >> (uint(24-jz) % 32))
	rN = i(u(rM)>>3) & 536870880
	jA = fA + rN
	rO = 31
	rP = i(*B(p.Add(a, base.MemoryEA(m, v(u(jA)), 0, 1))))
	if rP&rO == 1 {
		goto e0
	}
	rQ = 0
e1:
	jB = rQ + (rP+-1)&31
	*B(p.Add(a, u(jA))) = b(jB)
	*B(p.Add(a, base.MemoryEA(m, v(u(jA+jB)), 0, 1))) = b(rM)
	rR = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(fB+rN<<(uint(rR)%32)+jB<<(uint(rR)%32))), 0, 4))) = rK
	rS = fD + 1
	if rS != 96 {
		fD = rS
		goto eZ
	}
	JZ = *I(p.Add(a, v(u(c))+40))
	J0 = *I(p.Add(a, v(u(c))+92))
	jC = JZ
	jD = J0
eY:
	aW = z + -32
	rT = 1
	rU = d + rT
	rV = ak + aW
	rW = rU - rV + rT
	rX = 8
	if u(rW) < u(rX) {
		goto e2
	}
	rY = rX
e3:
	if u(rU) < u(rV) {
		goto e4
	}
	jE = rY
e5:
	if u(aW+jE) <= u(aW) {
		fF = aW
		jF = jC
		jG = jD
		goto R
	}
	J1 = *I(p.Add(a, v(u(c))+36))
	J2 = *I(p.Add(a, v(u(c))+80))
	fE = aW
	rZ = jE
e6:
	J3 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+fE)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(fC+fE&7<<2)), 0, 4))) = i(u(J3*-1640531535^J2) >> (uint(24-J1) % 32))
	r0 = rZ + -1
	if r0 != 0 {
		fE = fE + 1
		rZ = r0
		goto e6
	}
	fF = aW
	jF = jC
	jG = jD
	goto R
e0:
	rQ = rO
	goto e1
e2:
	rY = rW
	goto e3
e4:
	jE = 0
	goto e5
ew:
	r6 = r4
	goto ex
ez:
	sa = jy
	goto eA
eD:
	sh = 0
	goto eE
eG:
	sl = sk
	goto eH
eI:
	sn = -3
	so = 4
	sp = 3
	sq = e + sn
	jO = 0
	aX = sp
e7:
	jP = *I(p.Add(a, base.MemoryEA(m, v(u(fz+jO<<2)), 0, 4)))
	jQ = ak + jP
	Kd = *I(p.Add(a, base.MemoryEA(m, v(u(jQ+aX+-3)), 0, 4)))
	Ke = *I(p.Add(a, base.MemoryEA(m, v(u(d+sn+aX)), 0, 4)))
	if Kd != Ke {
		fK = aX
		goto W
	}
	if u(d) < u(sq) {
		goto e8
	}
	aY = d
	c2 = jQ
e9:
	if u(e+-1) <= u(aY) {
		aZ = aY
		jS = c2
		goto X
	}
	Kf = i(*H(p.Add(a, base.MemoryEA(m, v(u(c2)), 0, 2))))
	Kg = i(*H(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 2))))
	if Kf != Kg {
		aZ = aY
		jS = c2
		goto X
	}
	sx = 2
	aZ = aY + sx
	jS = c2 + sx
X:
	if u(e) <= u(aZ) {
		sy = aZ
		goto fa
	}
	Kh = i(*B(p.Add(a, base.MemoryEA(m, v(u(jS)), 0, 1))))
	Ki = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 1))))
	sy = aZ + base.B2i32(Kh == Ki)
fa:
	a0 = sy - d
Y:
	if u(a0) <= u(aX) {
		fK = aX
		goto W
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k+12)), 0, 4))) = z + sp - jP
	if d+a0 == e {
		jT = a0
		goto S
	}
	fK = a0
W:
	sz = jO + 1
	if sz != c1 {
		jO = sz
		aX = fK
		goto e7
	}
	jT = fK
	goto S
e8:
	sr = *I(p.Add(a, base.MemoryEA(m, v(u(jQ)), 0, 4)))
	ss = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if sr != ss {
		goto fb
	}
	fJ = 0
fc:
	st = ak + so + jP + fJ
	jR = d + so + fJ
	if u(sq) <= u(jR) {
		aY = jR
		c2 = st
		goto e9
	}
	su = fJ + 4
	sv = *I(p.Add(a, base.MemoryEA(m, v(u(st)), 0, 4)))
	sw = *I(p.Add(a, base.MemoryEA(m, v(u(jR)), 0, 4)))
	if sv == sw {
		fJ = su
		goto fc
	}
	a0 = i(u(base.I32_ctz(sw^sv))>>3) + su
	goto Y
fb:
	a0 = i(u(base.I32_ctz(ss^sr)) >> 3)
	goto Y
d3:
	sB = A - sA
	goto d4
d5:
	sE = sC
	goto d6
d7:
	KA = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, v(u(c))+28)) = A
	c5 = i(u(KA*-1640531535^base.I32_wrap_i64(Iw)) >> (uint(24-jV) % 32))
	goto ed
d8:
	if 4294967199 < u(c3) {
		jY = fM
		jZ = fN
		goto fd
	}
	fP = 0
fe:
	sF = c3 + fP
	sG = 2
	sH = fO + sF&7<<(uint(sG)%32)
	sI = *I(p.Add(a, base.MemoryEA(m, v(u(sH)), 0, 4)))
	Kn = *I(p.Add(a, base.MemoryEA(m, v(u(al+8+c3+fP)), 0, 4)))
	Ko = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, u(sH))) = i(u(Kn*-1640531535^Ko) >> (uint(24-jV) % 32))
	sJ = i(u(sI)>>(uint(sG)%32)) & 1073741760
	jW = fM + sJ
	sK = 63
	sL = i(*B(p.Add(a, base.MemoryEA(m, v(u(jW)), 0, 1))))
	if sL&sK == 1 {
		goto ff
	}
	sM = 0
fg:
	jX = sM + (sL+-1)&63
	*B(p.Add(a, u(jW))) = b(jX)
	*B(p.Add(a, base.MemoryEA(m, v(u(jW+jX)), 0, 1))) = b(sI)
	sN = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(fN+sJ<<(uint(sN)%32)+jX<<(uint(sN)%32))), 0, 4))) = sF
	sO = fP + 1
	if sO != 96 {
		fP = sO
		goto fe
	}
	Kp = *I(p.Add(a, v(u(c))+40))
	Kq = *I(p.Add(a, v(u(c))+92))
	jY = Kp
	jZ = Kq
fd:
	a1 = A + -32
	sP = 1
	sQ = d + sP
	sR = al + a1
	sS = sQ - sR + sP
	sT = 8
	if u(sS) < u(sT) {
		goto fh
	}
	sU = sT
fi:
	if u(sQ) < u(sR) {
		goto fj
	}
	j0 = sU
fk:
	if u(a1+j0) <= u(a1) {
		fR = a1
		j1 = jY
		j2 = jZ
		goto P
	}
	Kr = *I(p.Add(a, v(u(c))+36))
	Ks = *I(p.Add(a, v(u(c))+80))
	fQ = a1
	sV = j0
fl:
	Kt = *I(p.Add(a, base.MemoryEA(m, v(u(al+fQ)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(fO+fQ&7<<2)), 0, 4))) = i(u(Kt*-1640531535^Ks) >> (uint(24-Kr) % 32))
	sW = sV + -1
	if sW != 0 {
		fQ = fQ + 1
		sV = sW
		goto fl
	}
	fR = a1
	j1 = jY
	j2 = jZ
	goto P
ff:
	sM = sK
	goto fg
fh:
	sU = sS
	goto fi
fj:
	j0 = 0
	goto fk
eb:
	s3 = s1
	goto ec
ee:
	s7 = jU
	goto ef
ei:
	te = base.I32_ctz(td)
	goto ej
el:
	ti = th
	goto em
en:
	tk = -3
	tl = 4
	tm = 3
	tn = e + tk
	j9 = 0
	a2 = tm
fm:
	ka = *I(p.Add(a, base.MemoryEA(m, v(u(fL+j9<<2)), 0, 4)))
	kb = al + ka
	KD = *I(p.Add(a, base.MemoryEA(m, v(u(kb+a2+-3)), 0, 4)))
	KE = *I(p.Add(a, base.MemoryEA(m, v(u(d+tk+a2)), 0, 4)))
	if KD != KE {
		fW = a2
		goto Z
	}
	if u(d) < u(tn) {
		goto fn
	}
	a3 = d
	c8 = kb
fo:
	if u(e+-1) <= u(a3) {
		a4 = a3
		kd = c8
		goto aa
	}
	KF = i(*H(p.Add(a, base.MemoryEA(m, v(u(c8)), 0, 2))))
	KG = i(*H(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 2))))
	if KF != KG {
		a4 = a3
		kd = c8
		goto aa
	}
	tu = 2
	a4 = a3 + tu
	kd = c8 + tu
aa:
	if u(e) <= u(a4) {
		tv = a4
		goto fp
	}
	KH = i(*B(p.Add(a, base.MemoryEA(m, v(u(kd)), 0, 1))))
	KI = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 1))))
	tv = a4 + base.B2i32(KH == KI)
fp:
	a5 = tv - d
ab:
	if u(a5) <= u(a2) {
		fW = a2
		goto Z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k+12)), 0, 4))) = A + tm - ka
	if d+a5 == e {
		ke = a5
		goto Q
	}
	fW = a5
Z:
	tw = j9 + 1
	if tw != c7 {
		j9 = tw
		a2 = fW
		goto fm
	}
	ke = fW
	goto Q
fn:
	to = *I(p.Add(a, base.MemoryEA(m, v(u(kb)), 0, 4)))
	tp = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if to != tp {
		goto fq
	}
	fV = 0
fr:
	tq = al + tl + ka + fV
	kc = d + tl + fV
	if u(tn) <= u(kc) {
		a3 = kc
		c8 = tq
		goto fo
	}
	tr = fV + 4
	ts = *I(p.Add(a, base.MemoryEA(m, v(u(tq)), 0, 4)))
	tt = *I(p.Add(a, base.MemoryEA(m, v(u(kc)), 0, 4)))
	if ts == tt {
		fV = tr
		goto fr
	}
	a5 = i(u(base.I32_ctz(tt^ts))>>3) + tr
	goto ab
fq:
	a5 = i(u(base.I32_ctz(tp^to)) >> 3)
	goto ab
dH:
	Lj = m.G0
	gk = Lj - 256
	m.G0 = gk
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	E = d - ao
	Lk = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	vr = i(1) << (uint(Lk) % 32)
	kW = *I(p.Add(a, v(u(c))+16))
	if u(vr) < u(E-kW) {
		goto fs
	}
	vs = kW
ft:
	Ll = *I(p.Add(a, v(u(c))+24))
	vt = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4)))
	vu = 6
	if u(vt) < u(vu) {
		goto fu
	}
	vv = vu
fv:
	IF = *J(p.Add(a, v(u(c))+80))
	kX = *I(p.Add(a, v(u(c))+36))
	gl = *I(p.Add(a, v(u(c))+40))
	gm = *I(p.Add(a, v(u(c))+92))
	Lm = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4)))
	if Lm != 0 {
		goto fw
	}
	gn = c + 44
	dm = *I(p.Add(a, v(u(c))+28))
	if 385 <= u(E-dm) {
		goto fx
	}
	gr = dm
	k3 = gl
	k4 = gm
ac:
	if u(E) <= u(gr) {
		goto fy
	}
	Lq = *I(p.Add(a, v(u(c))+4))
	Lr = *I(p.Add(a, v(u(c))+36))
	dn = gr
fz:
	vO = 2
	vP = gn + dn&7<<(uint(vO)%32)
	vQ = *I(p.Add(a, base.MemoryEA(m, v(u(vP)), 0, 4)))
	Qv = *J(p.Add(a, base.MemoryEA(m, v(u(Lq+8+dn)), 0, 8)))
	Qw = *J(p.Add(a, v(u(c))+80))
	Qx = j(v(Qv*-3523014627271114752^Qw) >> (uint(base.I64_extend_i32_u(56-Lr)) % 64))
	*U(p.Add(a, u(vP))) = u(Qx)
	vR = i(u(vQ)>>(uint(vO)%32)) & 1073741760
	k5 = k3 + vR
	vS = 63
	vT = i(*B(p.Add(a, base.MemoryEA(m, v(u(k5)), 0, 1))))
	if vT&vS == 1 {
		goto fA
	}
	vU = 0
fB:
	k6 = vU + (vT+-1)&63
	*B(p.Add(a, u(k5))) = b(k6)
	*B(p.Add(a, base.MemoryEA(m, v(u(k5+k6)), 0, 1))) = b(vQ)
	vV = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(k4+vR<<(uint(vV)%32)+k6<<(uint(vV)%32))), 0, 4))) = dn
	vW = dn + 1
	if u(vW) < u(E) {
		dn = vW
		goto fz
	}
fy:
	*I(p.Add(a, v(u(c))+28)) = E
	vX = gn + E&7<<2
	Ls = *I(p.Add(a, base.MemoryEA(m, v(u(vX)), 0, 4)))
	Qy = *J(p.Add(a, base.MemoryEA(m, v(u(ao+E)), 8, 8)))
	Qz = j(v(Qy*-3523014627271114752^IF) >> (uint(base.I64_extend_i32_u(56-kX)) % 64))
	*U(p.Add(a, u(vX))) = u(Qz)
	do = Ls
fC:
	if Ll != 0 {
		goto fD
	}
	vY = vs
fE:
	Lt = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, v(u(c))+88)) = Lt + do
	vZ = i(u(do)>>2) & 1073741760
	gs = gl + vZ
	gt = i(*B(p.Add(a, base.MemoryEA(m, v(u(gs)), 0, 1))))
	k7 = 68
	IG = 0
fF:
	Lu = *I(p.Add(a, base.MemoryEA(m, v(u(gs+k7+-8)), 0, 4)))
	v0 = Lu ^ do&255*16843009
	v1 = -2139062144
	p6 = IG<<4 | base.I64_extend_i32_u(i(u((v0|v1+-16843009|v0)&v1*2113665)>>28))
	v2 = k7 + -4
	if 7 < u(v2) {
		k7 = v2
		IG = p6
		goto fF
	}
	v3 = gm + vZ<<2
	if p6 == -1 {
		dq = 0
		goto m
	}
	dp = 0
	e6 = base.I64_rotr(p6^-1, base.I64_extend_i32_u(gt))
	k8 = i(1) << (uint(vv) % 32)
fG:
	v4 = base.I32_wrap_i64(e6)
	if v4 != 0 {
		goto fH
	}
	v5 = base.I32_ctz(base.I32_wrap_i64(j(v(e6)>>32))) ^ 32
fI:
	v6 = (v5 + gt) & 63
	if v6 == 0 {
		gu = dp
		k9 = k8
		goto fJ
	}
	v7 = *I(p.Add(a, base.MemoryEA(m, v(u(v3+v6<<2)), 0, 4)))
	if u(v7) < u(vY) {
		dq = dp
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(gk+dp<<2)), 0, 4))) = v7
	gu = dp + 1
	k9 = k8 + -1
fJ:
	IH = (e6 + -1) & e6
	if IH == 0 {
		dq = gu
		goto m
	}
	if k9 != 0 {
		dp = gu
		e6 = IH
		k8 = k9
		goto fG
	}
	dq = gu
m:
	v8 = 63
	if gt&v8 == 1 {
		goto fK
	}
	v9 = 0
fL:
	la = v9 + (gt+-1)&63
	*B(p.Add(a, u(gs))) = b(la)
	*B(p.Add(a, base.MemoryEA(m, v(u(gs+la)), 0, 1))) = b(do)
	wa = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = wa + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(v3+la<<2)), 0, 4))) = wa
	if dq != 0 {
		goto fM
	}
	lg = 3
ad:
	m.G0 = gk + 256
	o = lg
	goto a
dG:
	K1 = m.G0
	f8 = K1 - 256
	m.G0 = f8
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	D = d - an
	K2 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	uw = i(1) << (uint(K2) % 32)
	kA = *I(p.Add(a, v(u(c))+16))
	if u(uw) < u(D-kA) {
		goto fN
	}
	ux = kA
fO:
	K3 = *I(p.Add(a, v(u(c))+24))
	uy = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4)))
	uz = 5
	if u(uy) < u(uz) {
		goto fP
	}
	uA = uz
fQ:
	ID = *J(p.Add(a, v(u(c))+80))
	kB = *I(p.Add(a, v(u(c))+36))
	f9 = *I(p.Add(a, v(u(c))+40))
	ga = *I(p.Add(a, v(u(c))+92))
	K4 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4)))
	if K4 != 0 {
		goto fR
	}
	gb = c + 44
	dg = *I(p.Add(a, v(u(c))+28))
	if 385 <= u(D-dg) {
		goto fS
	}
	ge = dg
	kH = f9
	kI = ga
ae:
	if u(D) <= u(ge) {
		goto fT
	}
	K8 = *I(p.Add(a, v(u(c))+4))
	K9 = *I(p.Add(a, v(u(c))+36))
	dh = ge
fU:
	uS = gb + dh&7<<2
	uT = *I(p.Add(a, base.MemoryEA(m, v(u(uS)), 0, 4)))
	Qj = *J(p.Add(a, base.MemoryEA(m, v(u(K8+8+dh)), 0, 8)))
	Qk = *J(p.Add(a, v(u(c))+80))
	Ql = j(v(Qj*-3523014627271114752^Qk) >> (uint(base.I64_extend_i32_u(56-K9)) % 64))
	*U(p.Add(a, u(uS))) = u(Ql)
	uU = i(u(uT)>>3) & 536870880
	kJ = kH + uU
	uV = 31
	uW = i(*B(p.Add(a, base.MemoryEA(m, v(u(kJ)), 0, 1))))
	if uW&uV == 1 {
		goto fV
	}
	uX = 0
fW:
	kK = uX + (uW+-1)&31
	*B(p.Add(a, u(kJ))) = b(kK)
	*B(p.Add(a, base.MemoryEA(m, v(u(kJ+kK)), 0, 1))) = b(uT)
	uY = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(kI+uU<<(uint(uY)%32)+kK<<(uint(uY)%32))), 0, 4))) = dh
	uZ = dh + 1
	if u(uZ) < u(D) {
		dh = uZ
		goto fU
	}
fT:
	*I(p.Add(a, v(u(c))+28)) = D
	u0 = gb + D&7<<2
	La = *I(p.Add(a, base.MemoryEA(m, v(u(u0)), 0, 4)))
	Qm = *J(p.Add(a, base.MemoryEA(m, v(u(an+D)), 8, 8)))
	Qn = j(v(Qm*-3523014627271114752^ID) >> (uint(base.I64_extend_i32_u(56-kB)) % 64))
	*U(p.Add(a, u(u0))) = u(Qn)
	di = La
fX:
	if K3 != 0 {
		goto fY
	}
	u1 = ux
fZ:
	Lb = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, v(u(c))+88)) = Lb + di
	u2 = i(u(di)>>3) & 536870880
	gf = f9 + u2
	gg = i(*B(p.Add(a, base.MemoryEA(m, v(u(gf)), 0, 1))))
	kL = 36
	u3 = 0
f0:
	Lc = *I(p.Add(a, base.MemoryEA(m, v(u(gf+kL+-8)), 0, 4)))
	u4 = Lc ^ di&255*16843009
	u5 = -2139062144
	kM = u3<<4 | i(u((u4|u5+-16843009|u4)&u5*2113665)>>28)
	u6 = kL + -4
	if 7 < u(u6) {
		kL = u6
		u3 = kM
		goto f0
	}
	u7 = ga + u2<<2
	if kM == -1 {
		dk = 0
		goto n
	}
	dj = 0
	e5 = base.I64_extend_i32_u(base.I32_rotr(kM^-1, gg))
	kN = i(1) << (uint(uA) % 32)
f1:
	if e5 == 0 {
		goto f2
	}
	u8 = base.I32_ctz(base.I32_wrap_i64(e5))
f3:
	u9 = (u8 + gg) & 31
	if u9 == 0 {
		gh = dj
		kO = kN
		goto f4
	}
	va = *I(p.Add(a, base.MemoryEA(m, v(u(u7+u9<<2)), 0, 4)))
	if u(va) < u(u1) {
		dk = dj
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f8+dj<<2)), 0, 4))) = va
	gh = dj + 1
	kO = kN + -1
f4:
	IE = (e5 + -1) & e5
	if IE == 0 {
		dk = gh
		goto n
	}
	if kO != 0 {
		dj = gh
		e5 = IE
		kN = kO
		goto f1
	}
	dk = gh
n:
	vb = 31
	if gg&vb == 1 {
		goto f5
	}
	vc = 0
f6:
	kP = vc + (gg+-1)&31
	*B(p.Add(a, u(gf))) = b(kP)
	*B(p.Add(a, base.MemoryEA(m, v(u(gf+kP)), 0, 1))) = b(di)
	vd = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = vd + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(u7+kP<<2)), 0, 4))) = vd
	if dk != 0 {
		goto f7
	}
	kV = 3
af:
	m.G0 = f8 + 256
	o = kV
	goto a
dI:
	ty = C - tx
	goto dJ
dK:
	tB = tz
	goto dL
dM:
	*I(p.Add(a, v(u(c))+28)) = C
	Qc = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	db = base.I32_wrap_i64(j(v(Qc*-3523014627271114752^Iz) >> (uint(base.I64_extend_i32_u(56-kg)) % 64)))
	goto dS
dN:
	if 4294967199 < u(c9) {
		kj = fY
		kk = fZ
		goto f8
	}
	f1 = 0
f9:
	tC = c9 + f1
	tD = f0 + tC&7<<2
	tE = *I(p.Add(a, base.MemoryEA(m, v(u(tD)), 0, 4)))
	P1 = *J(p.Add(a, base.MemoryEA(m, v(u(am+8+c9+f1)), 0, 8)))
	P2 = *J(p.Add(a, v(u(c))+80))
	P3 = j(v(P1*-3523014627271114752^P2) >> (uint(base.I64_extend_i32_u(56-kg)) % 64))
	*U(p.Add(a, u(tD))) = u(P3)
	tF = i(u(tE)>>4) & 268435440
	kh = fY + tF
	tG = 15
	tH = i(*B(p.Add(a, base.MemoryEA(m, v(u(kh)), 0, 1))))
	if tH&tG == 1 {
		goto ga
	}
	tI = 0
gb:
	ki = tI + (tH+-1)&15
	*B(p.Add(a, u(kh))) = b(ki)
	*B(p.Add(a, base.MemoryEA(m, v(u(kh+ki)), 0, 1))) = b(tE)
	tJ = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(fZ+tF<<(uint(tJ)%32)+ki<<(uint(tJ)%32))), 0, 4))) = tC
	tK = f1 + 1
	if tK != 96 {
		f1 = tK
		goto f9
	}
	KN = *I(p.Add(a, v(u(c))+40))
	KO = *I(p.Add(a, v(u(c))+92))
	kj = KN
	kk = KO
f8:
	a6 = C + -32
	tL = 1
	tM = d + tL
	tN = am + a6
	tO = tM - tN + tL
	tP = 8
	if u(tO) < u(tP) {
		goto gc
	}
	tQ = tP
gd:
	if u(tM) < u(tN) {
		goto ge
	}
	kl = tQ
gf:
	if u(a6+kl) <= u(a6) {
		f3 = a6
		km = kj
		kn = kk
		goto N
	}
	KP = *I(p.Add(a, v(u(c))+36))
	P4 = *J(p.Add(a, v(u(c))+80))
	f2 = a6
	tR = kl
gg:
	P5 = *J(p.Add(a, base.MemoryEA(m, v(u(am+f2)), 0, 8)))
	P6 = j(v(P5*-3523014627271114752^P4) >> (uint(base.I64_extend_i32_u(56-KP)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(f0+f2&7<<2)), 0, 4))) = u(P6)
	tS = tR + -1
	if tS != 0 {
		f2 = f2 + 1
		tR = tS
		goto gg
	}
	f3 = a6
	km = kj
	kn = kk
	goto N
ga:
	tI = tG
	goto gb
gc:
	tQ = tO
	goto gd
ge:
	kl = 0
	goto gf
dQ:
	tY = tW
	goto dR
dT:
	t2 = kf
	goto dU
dX:
	ud = 0
	goto dY
d0:
	uh = ug
	goto d1
d2:
	uj = -3
	uk = 4
	ul = 3
	um = e + uj
	ku = 0
	a7 = ul
gh:
	kv = *I(p.Add(a, base.MemoryEA(m, v(u(fX+ku<<2)), 0, 4)))
	kw = am + kv
	KV = *I(p.Add(a, base.MemoryEA(m, v(u(kw+a7+-3)), 0, 4)))
	KW = *I(p.Add(a, base.MemoryEA(m, v(u(d+uj+a7)), 0, 4)))
	if KV != KW {
		f7 = a7
		goto ag
	}
	if u(d) < u(um) {
		goto gi
	}
	a8 = d
	df = kw
gj:
	if u(e+-1) <= u(a8) {
		a9 = a8
		ky = df
		goto ah
	}
	KX = i(*H(p.Add(a, base.MemoryEA(m, v(u(df)), 0, 2))))
	KY = i(*H(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 2))))
	if KX != KY {
		a9 = a8
		ky = df
		goto ah
	}
	ut = 2
	a9 = a8 + ut
	ky = df + ut
ah:
	if u(e) <= u(a9) {
		uu = a9
		goto gk
	}
	KZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ky)), 0, 1))))
	K0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 1))))
	uu = a9 + base.B2i32(KZ == K0)
gk:
	ba = uu - d
ai:
	if u(ba) <= u(a7) {
		f7 = a7
		goto ag
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k+12)), 0, 4))) = C + ul - kv
	if d+ba == e {
		kz = ba
		goto O
	}
	f7 = ba
ag:
	uv = ku + 1
	if uv != de {
		ku = uv
		a7 = f7
		goto gh
	}
	kz = f7
	goto O
gi:
	un = *I(p.Add(a, base.MemoryEA(m, v(u(kw)), 0, 4)))
	uo = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if un != uo {
		goto gl
	}
	f6 = 0
gm:
	up = am + uk + kv + f6
	kx = d + uk + f6
	if u(um) <= u(kx) {
		a8 = kx
		df = up
		goto gj
	}
	uq = f6 + 4
	ur = *I(p.Add(a, base.MemoryEA(m, v(u(up)), 0, 4)))
	us = *I(p.Add(a, base.MemoryEA(m, v(u(kx)), 0, 4)))
	if ur == us {
		f6 = uq
		goto gm
	}
	ba = i(u(base.I32_ctz(us^ur))>>3) + uq
	goto ai
gl:
	ba = i(u(base.I32_ctz(uo^un)) >> 3)
	goto ai
fN:
	ux = D - uw
	goto fO
fP:
	uA = uy
	goto fQ
fR:
	*I(p.Add(a, v(u(c))+28)) = D
	Qo = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	di = base.I32_wrap_i64(j(v(Qo*-3523014627271114752^ID) >> (uint(base.I64_extend_i32_u(56-kB)) % 64)))
	goto fX
fS:
	if 4294967199 < u(dg) {
		kE = f9
		kF = ga
		goto gn
	}
	gc = 0
gp:
	uB = dg + gc
	uC = gb + uB&7<<2
	uD = *I(p.Add(a, base.MemoryEA(m, v(u(uC)), 0, 4)))
	Qd = *J(p.Add(a, base.MemoryEA(m, v(u(an+8+dg+gc)), 0, 8)))
	Qe = *J(p.Add(a, v(u(c))+80))
	Qf = j(v(Qd*-3523014627271114752^Qe) >> (uint(base.I64_extend_i32_u(56-kB)) % 64))
	*U(p.Add(a, u(uC))) = u(Qf)
	uE = i(u(uD)>>3) & 536870880
	kC = f9 + uE
	uF = 31
	uG = i(*B(p.Add(a, base.MemoryEA(m, v(u(kC)), 0, 1))))
	if uG&uF == 1 {
		goto gq
	}
	uH = 0
gr:
	kD = uH + (uG+-1)&31
	*B(p.Add(a, u(kC))) = b(kD)
	*B(p.Add(a, base.MemoryEA(m, v(u(kC+kD)), 0, 1))) = b(uD)
	uI = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ga+uE<<(uint(uI)%32)+kD<<(uint(uI)%32))), 0, 4))) = uB
	uJ = gc + 1
	if uJ != 96 {
		gc = uJ
		goto gp
	}
	K5 = *I(p.Add(a, v(u(c))+40))
	K6 = *I(p.Add(a, v(u(c))+92))
	kE = K5
	kF = K6
gn:
	bb = D + -32
	uK = 1
	uL = d + uK
	uM = an + bb
	uN = uL - uM + uK
	uO = 8
	if u(uN) < u(uO) {
		goto gs
	}
	uP = uO
gt:
	if u(uL) < u(uM) {
		goto gu
	}
	kG = uP
gv:
	if u(bb+kG) <= u(bb) {
		ge = bb
		kH = kE
		kI = kF
		goto ae
	}
	K7 = *I(p.Add(a, v(u(c))+36))
	Qg = *J(p.Add(a, v(u(c))+80))
	gd = bb
	uQ = kG
gw:
	Qh = *J(p.Add(a, base.MemoryEA(m, v(u(an+gd)), 0, 8)))
	Qi = j(v(Qh*-3523014627271114752^Qg) >> (uint(base.I64_extend_i32_u(56-K7)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(gb+gd&7<<2)), 0, 4))) = u(Qi)
	uR = uQ + -1
	if uR != 0 {
		gd = gd + 1
		uQ = uR
		goto gw
	}
	ge = bb
	kH = kE
	kI = kF
	goto ae
gq:
	uH = uF
	goto gr
gs:
	uP = uN
	goto gt
gu:
	kG = 0
	goto gv
fV:
	uX = uV
	goto fW
fY:
	u1 = kA
	goto fZ
f2:
	u8 = 0
	goto f3
f5:
	vc = vb
	goto f6
f7:
	ve = -3
	vf = 4
	vg = 3
	vh = e + ve
	kQ = 0
	bc = vg
gx:
	kR = *I(p.Add(a, base.MemoryEA(m, v(u(f8+kQ<<2)), 0, 4)))
	kS = an + kR
	Ld = *I(p.Add(a, base.MemoryEA(m, v(u(kS+bc+-3)), 0, 4)))
	Le = *I(p.Add(a, base.MemoryEA(m, v(u(d+ve+bc)), 0, 4)))
	if Ld != Le {
		gj = bc
		goto aj
	}
	if u(d) < u(vh) {
		goto gy
	}
	bd = d
	dl = kS
gz:
	if u(e+-1) <= u(bd) {
		be = bd
		kU = dl
		goto ak
	}
	Lf = i(*H(p.Add(a, base.MemoryEA(m, v(u(dl)), 0, 2))))
	Lg = i(*H(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 2))))
	if Lf != Lg {
		be = bd
		kU = dl
		goto ak
	}
	vo = 2
	be = bd + vo
	kU = dl + vo
ak:
	if u(e) <= u(be) {
		vp = be
		goto gA
	}
	Lh = i(*B(p.Add(a, base.MemoryEA(m, v(u(kU)), 0, 1))))
	Li = i(*B(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 1))))
	vp = be + base.B2i32(Lh == Li)
gA:
	bf = vp - d
al:
	if u(bf) <= u(bc) {
		gj = bc
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k+12)), 0, 4))) = D + vg - kR
	if d+bf == e {
		kV = bf
		goto af
	}
	gj = bf
aj:
	vq = kQ + 1
	if vq != dk {
		kQ = vq
		bc = gj
		goto gx
	}
	kV = gj
	goto af
gy:
	vi = *I(p.Add(a, base.MemoryEA(m, v(u(kS)), 0, 4)))
	vj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if vi != vj {
		goto gB
	}
	gi = 0
gC:
	vk = an + vf + kR + gi
	kT = d + vf + gi
	if u(vh) <= u(kT) {
		bd = kT
		dl = vk
		goto gz
	}
	vl = gi + 4
	vm = *I(p.Add(a, base.MemoryEA(m, v(u(vk)), 0, 4)))
	vn = *I(p.Add(a, base.MemoryEA(m, v(u(kT)), 0, 4)))
	if vm == vn {
		gi = vl
		goto gC
	}
	bf = i(u(base.I32_ctz(vn^vm))>>3) + vl
	goto al
gB:
	bf = i(u(base.I32_ctz(vj^vi)) >> 3)
	goto al
fs:
	vs = E - vr
	goto ft
fu:
	vv = vt
	goto fv
fw:
	*I(p.Add(a, v(u(c))+28)) = E
	QA = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	do = base.I32_wrap_i64(j(v(QA*-3523014627271114752^IF) >> (uint(base.I64_extend_i32_u(56-kX)) % 64)))
	goto fC
fx:
	if 4294967199 < u(dm) {
		k0 = gl
		k1 = gm
		goto gD
	}
	gp = 0
gE:
	vw = dm + gp
	vx = 2
	vy = gn + vw&7<<(uint(vx)%32)
	vz = *I(p.Add(a, base.MemoryEA(m, v(u(vy)), 0, 4)))
	Qp = *J(p.Add(a, base.MemoryEA(m, v(u(ao+8+dm+gp)), 0, 8)))
	Qq = *J(p.Add(a, v(u(c))+80))
	Qr = j(v(Qp*-3523014627271114752^Qq) >> (uint(base.I64_extend_i32_u(56-kX)) % 64))
	*U(p.Add(a, u(vy))) = u(Qr)
	vA = i(u(vz)>>(uint(vx)%32)) & 1073741760
	kY = gl + vA
	vB = 63
	vC = i(*B(p.Add(a, base.MemoryEA(m, v(u(kY)), 0, 1))))
	if vC&vB == 1 {
		goto gF
	}
	vD = 0
gG:
	kZ = vD + (vC+-1)&63
	*B(p.Add(a, u(kY))) = b(kZ)
	*B(p.Add(a, base.MemoryEA(m, v(u(kY+kZ)), 0, 1))) = b(vz)
	vE = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(gm+vA<<(uint(vE)%32)+kZ<<(uint(vE)%32))), 0, 4))) = vw
	vF = gp + 1
	if vF != 96 {
		gp = vF
		goto gE
	}
	Ln = *I(p.Add(a, v(u(c))+40))
	Lo = *I(p.Add(a, v(u(c))+92))
	k0 = Ln
	k1 = Lo
gD:
	bg = E + -32
	vG = 1
	vH = d + vG
	vI = ao + bg
	vJ = vH - vI + vG
	vK = 8
	if u(vJ) < u(vK) {
		goto gH
	}
	vL = vK
gI:
	if u(vH) < u(vI) {
		goto gJ
	}
	k2 = vL
gK:
	if u(bg+k2) <= u(bg) {
		gr = bg
		k3 = k0
		k4 = k1
		goto ac
	}
	Lp = *I(p.Add(a, v(u(c))+36))
	Qs = *J(p.Add(a, v(u(c))+80))
	gq = bg
	vM = k2
gL:
	Qt = *J(p.Add(a, base.MemoryEA(m, v(u(ao+gq)), 0, 8)))
	Qu = j(v(Qt*-3523014627271114752^Qs) >> (uint(base.I64_extend_i32_u(56-Lp)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(gn+gq&7<<2)), 0, 4))) = u(Qu)
	vN = vM + -1
	if vN != 0 {
		gq = gq + 1
		vM = vN
		goto gL
	}
	gr = bg
	k3 = k0
	k4 = k1
	goto ac
gF:
	vD = vB
	goto gG
gH:
	vL = vJ
	goto gI
gJ:
	k2 = 0
	goto gK
fA:
	vU = vS
	goto fB
fD:
	vY = kW
	goto fE
fH:
	v5 = base.I32_ctz(v4)
	goto fI
fK:
	v9 = v8
	goto fL
fM:
	wb = -3
	wc = 4
	wd = 3
	we = e + wb
	lb = 0
	bh = wd
gM:
	lc = *I(p.Add(a, base.MemoryEA(m, v(u(gk+lb<<2)), 0, 4)))
	ld = ao + lc
	Lv = *I(p.Add(a, base.MemoryEA(m, v(u(ld+bh+-3)), 0, 4)))
	Lw = *I(p.Add(a, base.MemoryEA(m, v(u(d+wb+bh)), 0, 4)))
	if Lv != Lw {
		gw = bh
		goto am
	}
	if u(d) < u(we) {
		goto gN
	}
	bi = d
	dr = ld
gO:
	if u(e+-1) <= u(bi) {
		bj = bi
		lf = dr
		goto an
	}
	Lx = i(*H(p.Add(a, base.MemoryEA(m, v(u(dr)), 0, 2))))
	Ly = i(*H(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 2))))
	if Lx != Ly {
		bj = bi
		lf = dr
		goto an
	}
	wl = 2
	bj = bi + wl
	lf = dr + wl
an:
	if u(e) <= u(bj) {
		wm = bj
		goto gP
	}
	Lz = i(*B(p.Add(a, base.MemoryEA(m, v(u(lf)), 0, 1))))
	LA = i(*B(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 1))))
	wm = bj + base.B2i32(Lz == LA)
gP:
	bk = wm - d
ao:
	if u(bk) <= u(bh) {
		gw = bh
		goto am
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k+12)), 0, 4))) = E + wd - lc
	if d+bk == e {
		lg = bk
		goto ad
	}
	gw = bk
am:
	wn = lb + 1
	if wn != dq {
		lb = wn
		bh = gw
		goto gM
	}
	lg = gw
	goto ad
gN:
	wf = *I(p.Add(a, base.MemoryEA(m, v(u(ld)), 0, 4)))
	wg = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if wf != wg {
		goto gQ
	}
	gv = 0
gR:
	wh = ao + wc + lc + gv
	le = d + wc + gv
	if u(we) <= u(le) {
		bi = le
		dr = wh
		goto gO
	}
	wi = gv + 4
	wj = *I(p.Add(a, base.MemoryEA(m, v(u(wh)), 0, 4)))
	wk = *I(p.Add(a, base.MemoryEA(m, v(u(le)), 0, 4)))
	if wj == wk {
		gv = wi
		goto gR
	}
	bk = i(u(base.I32_ctz(wk^wj))>>3) + wi
	goto ao
gQ:
	bk = i(u(base.I32_ctz(wg^wf)) >> 3)
	goto ao
dk:
	Mh = m.G0
	gU = Mh - 256
	m.G0 = gU
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	K = d - ar
	Mi = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	yi = i(1) << (uint(Mi) % 32)
	lY = *I(p.Add(a, v(u(c))+16))
	if u(yi) < u(K-lY) {
		goto gS
	}
	yj = lY
gT:
	Mj = *I(p.Add(a, v(u(c))+24))
	yk = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4)))
	yl = 6
	if u(yk) < u(yl) {
		goto gU
	}
	ym = yl
gV:
	IO = *J(p.Add(a, v(u(c))+80))
	lZ = *I(p.Add(a, v(u(c))+36))
	gV = *I(p.Add(a, v(u(c))+40))
	gW = *I(p.Add(a, v(u(c))+92))
	Mk = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4)))
	if Mk != 0 {
		goto gW
	}
	gX = c + 44
	dF = *I(p.Add(a, v(u(c))+28))
	if 385 <= u(K-dF) {
		goto gX
	}
	g0 = dF
	ma = gV
	mb = gW
ap:
	if u(K) <= u(g0) {
		goto gY
	}
	Mo = *I(p.Add(a, v(u(c))+4))
	Mp = *I(p.Add(a, v(u(c))+36))
	dG = g0
gZ:
	yF = 2
	yG = gX + dG&7<<(uint(yF)%32)
	yH = *I(p.Add(a, base.MemoryEA(m, v(u(yG)), 0, 4)))
	Q5 = *J(p.Add(a, base.MemoryEA(m, v(u(Mo+8+dG)), 0, 8)))
	Q6 = *J(p.Add(a, v(u(c))+80))
	Q7 = j(v(Q5*-3523014627193847808^Q6) >> (uint(base.I64_extend_i32_u(56-Mp)) % 64))
	*U(p.Add(a, u(yG))) = u(Q7)
	yI = i(u(yH)>>(uint(yF)%32)) & 1073741760
	mc = ma + yI
	yJ = 63
	yK = i(*B(p.Add(a, base.MemoryEA(m, v(u(mc)), 0, 1))))
	if yK&yJ == 1 {
		goto g0
	}
	yL = 0
g1:
	md = yL + (yK+-1)&63
	*B(p.Add(a, u(mc))) = b(md)
	*B(p.Add(a, base.MemoryEA(m, v(u(mc+md)), 0, 1))) = b(yH)
	yM = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(mb+yI<<(uint(yM)%32)+md<<(uint(yM)%32))), 0, 4))) = dG
	yN = dG + 1
	if u(yN) < u(K) {
		dG = yN
		goto gZ
	}
gY:
	*I(p.Add(a, v(u(c))+28)) = K
	yO = gX + K&7<<2
	Mq = *I(p.Add(a, base.MemoryEA(m, v(u(yO)), 0, 4)))
	Q8 = *J(p.Add(a, base.MemoryEA(m, v(u(ar+K)), 8, 8)))
	Q9 = j(v(Q8*-3523014627193847808^IO) >> (uint(base.I64_extend_i32_u(56-lZ)) % 64))
	*U(p.Add(a, u(yO))) = u(Q9)
	dH = Mq
g2:
	if Mj != 0 {
		goto g3
	}
	yP = yj
g4:
	Mr = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, v(u(c))+88)) = Mr + dH
	yQ = i(u(dH)>>2) & 1073741760
	g1 = gV + yQ
	g2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g1)), 0, 1))))
	me = 68
	IP = 0
g5:
	Ms = *I(p.Add(a, base.MemoryEA(m, v(u(g1+me+-8)), 0, 4)))
	yR = Ms ^ dH&255*16843009
	yS = -2139062144
	p7 = IP<<4 | base.I64_extend_i32_u(i(u((yR|yS+-16843009|yR)&yS*2113665)>>28))
	yT = me + -4
	if 7 < u(yT) {
		me = yT
		IP = p7
		goto g5
	}
	yU = gW + yQ<<2
	if p7 == -1 {
		dJ = 0
		goto o
	}
	dI = 0
	e9 = base.I64_rotr(p7^-1, base.I64_extend_i32_u(g2))
	mf = i(1) << (uint(ym) % 32)
g6:
	yV = base.I32_wrap_i64(e9)
	if yV != 0 {
		goto g7
	}
	yW = base.I32_ctz(base.I32_wrap_i64(j(v(e9)>>32))) ^ 32
g8:
	yX = (yW + g2) & 63
	if yX == 0 {
		g3 = dI
		mg = mf
		goto g9
	}
	yY = *I(p.Add(a, base.MemoryEA(m, v(u(yU+yX<<2)), 0, 4)))
	if u(yY) < u(yP) {
		dJ = dI
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(gU+dI<<2)), 0, 4))) = yY
	g3 = dI + 1
	mg = mf + -1
g9:
	IQ = (e9 + -1) & e9
	if IQ == 0 {
		dJ = g3
		goto o
	}
	if mg != 0 {
		dI = g3
		e9 = IQ
		mf = mg
		goto g6
	}
	dJ = g3
o:
	yZ = 63
	if g2&yZ == 1 {
		goto ha
	}
	y0 = 0
hb:
	mh = y0 + (g2+-1)&63
	*B(p.Add(a, u(g1))) = b(mh)
	*B(p.Add(a, base.MemoryEA(m, v(u(g1+mh)), 0, 1))) = b(dH)
	y1 = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = y1 + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(yU+mh<<2)), 0, 4))) = y1
	if dJ != 0 {
		goto hc
	}
	mn = 3
aq:
	m.G0 = gU + 256
	o = mn
	goto a
dj:
	LT = m.G0
	gI = LT - 256
	m.G0 = gI
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	G = d - aq
	LU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	xn = i(1) << (uint(LU) % 32)
	lC = *I(p.Add(a, v(u(c))+16))
	if u(xn) < u(G-lC) {
		goto hd
	}
	xo = lC
he:
	LV = *I(p.Add(a, v(u(c))+24))
	xp = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4)))
	xq = 5
	if u(xp) < u(xq) {
		goto hf
	}
	xr = xq
hg:
	IM = *J(p.Add(a, v(u(c))+80))
	lD = *I(p.Add(a, v(u(c))+36))
	gJ = *I(p.Add(a, v(u(c))+40))
	gK = *I(p.Add(a, v(u(c))+92))
	LW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4)))
	if LW != 0 {
		goto hh
	}
	gL = c + 44
	dz = *I(p.Add(a, v(u(c))+28))
	if 385 <= u(G-dz) {
		goto hi
	}
	gO = dz
	lJ = gJ
	lK = gK
ar:
	if u(G) <= u(gO) {
		goto hj
	}
	L0 = *I(p.Add(a, v(u(c))+4))
	L2 = *I(p.Add(a, v(u(c))+36))
	dA = gO
hk:
	xJ = gL + dA&7<<2
	xK = *I(p.Add(a, base.MemoryEA(m, v(u(xJ)), 0, 4)))
	QT = *J(p.Add(a, base.MemoryEA(m, v(u(L0+8+dA)), 0, 8)))
	QU = *J(p.Add(a, v(u(c))+80))
	QV = j(v(QT*-3523014627193847808^QU) >> (uint(base.I64_extend_i32_u(56-L2)) % 64))
	*U(p.Add(a, u(xJ))) = u(QV)
	xL = i(u(xK)>>3) & 536870880
	lL = lJ + xL
	xM = 31
	xN = i(*B(p.Add(a, base.MemoryEA(m, v(u(lL)), 0, 1))))
	if xN&xM == 1 {
		goto hl
	}
	xO = 0
hm:
	lM = xO + (xN+-1)&31
	*B(p.Add(a, u(lL))) = b(lM)
	*B(p.Add(a, base.MemoryEA(m, v(u(lL+lM)), 0, 1))) = b(xK)
	xP = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(lK+xL<<(uint(xP)%32)+lM<<(uint(xP)%32))), 0, 4))) = dA
	xQ = dA + 1
	if u(xQ) < u(G) {
		dA = xQ
		goto hk
	}
hj:
	*I(p.Add(a, v(u(c))+28)) = G
	xR = gL + G&7<<2
	L5 = *I(p.Add(a, base.MemoryEA(m, v(u(xR)), 0, 4)))
	QW = *J(p.Add(a, base.MemoryEA(m, v(u(aq+G)), 8, 8)))
	QX = j(v(QW*-3523014627193847808^IM) >> (uint(base.I64_extend_i32_u(56-lD)) % 64))
	*U(p.Add(a, u(xR))) = u(QX)
	dB = L5
hn:
	if LV != 0 {
		goto ho
	}
	xS = xo
hp:
	L8 = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, v(u(c))+88)) = L8 + dB
	xT = i(u(dB)>>3) & 536870880
	gP = gJ + xT
	gQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(gP)), 0, 1))))
	lN = 36
	xU = 0
hq:
	Ma = *I(p.Add(a, base.MemoryEA(m, v(u(gP+lN+-8)), 0, 4)))
	xV = Ma ^ dB&255*16843009
	xW = -2139062144
	lO = xU<<4 | i(u((xV|xW+-16843009|xV)&xW*2113665)>>28)
	xX = lN + -4
	if 7 < u(xX) {
		lN = xX
		xU = lO
		goto hq
	}
	xY = gK + xT<<2
	if lO == -1 {
		dD = 0
		goto p
	}
	dC = 0
	e8 = base.I64_extend_i32_u(base.I32_rotr(lO^-1, gQ))
	lP = i(1) << (uint(xr) % 32)
hr:
	if e8 == 0 {
		goto hs
	}
	xZ = base.I32_ctz(base.I32_wrap_i64(e8))
ht:
	x0 = (xZ + gQ) & 31
	if x0 == 0 {
		gR = dC
		lQ = lP
		goto hu
	}
	x1 = *I(p.Add(a, base.MemoryEA(m, v(u(xY+x0<<2)), 0, 4)))
	if u(x1) < u(xS) {
		dD = dC
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(gI+dC<<2)), 0, 4))) = x1
	gR = dC + 1
	lQ = lP + -1
hu:
	IN = (e8 + -1) & e8
	if IN == 0 {
		dD = gR
		goto p
	}
	if lQ != 0 {
		dC = gR
		e8 = IN
		lP = lQ
		goto hr
	}
	dD = gR
p:
	x2 = 31
	if gQ&x2 == 1 {
		goto hv
	}
	x3 = 0
hw:
	lR = x3 + (gQ+-1)&31
	*B(p.Add(a, u(gP))) = b(lR)
	*B(p.Add(a, base.MemoryEA(m, v(u(gP+lR)), 0, 1))) = b(dB)
	x4 = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = x4 + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(xY+lR<<2)), 0, 4))) = x4
	if dD != 0 {
		goto hx
	}
	lX = 3
as:
	m.G0 = gI + 256
	o = lX
	goto a
dl:
	wp = F - wo
	goto dm
dn:
	ws = wq
	goto do
dp:
	*I(p.Add(a, v(u(c))+28)) = F
	QM = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	du = base.I32_wrap_i64(j(v(QM*-3523014627193847808^II) >> (uint(base.I64_extend_i32_u(56-li)) % 64)))
	goto dv
dq:
	if 4294967199 < u(ds) {
		ll = gy
		lm = gz
		goto hy
	}
	gB = 0
hz:
	wt = ds + gB
	wu = gA + wt&7<<2
	wv = *I(p.Add(a, base.MemoryEA(m, v(u(wu)), 0, 4)))
	QB = *J(p.Add(a, base.MemoryEA(m, v(u(ap+8+ds+gB)), 0, 8)))
	QC = *J(p.Add(a, v(u(c))+80))
	QD = j(v(QB*-3523014627193847808^QC) >> (uint(base.I64_extend_i32_u(56-li)) % 64))
	*U(p.Add(a, u(wu))) = u(QD)
	ww = i(u(wv)>>4) & 268435440
	lj = gy + ww
	wx = 15
	wy = i(*B(p.Add(a, base.MemoryEA(m, v(u(lj)), 0, 1))))
	if wy&wx == 1 {
		goto hA
	}
	wz = 0
hB:
	lk = wz + (wy+-1)&15
	*B(p.Add(a, u(lj))) = b(lk)
	*B(p.Add(a, base.MemoryEA(m, v(u(lj+lk)), 0, 1))) = b(wv)
	wA = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(gz+ww<<(uint(wA)%32)+lk<<(uint(wA)%32))), 0, 4))) = wt
	wB = gB + 1
	if wB != 96 {
		gB = wB
		goto hz
	}
	LF = *I(p.Add(a, v(u(c))+40))
	LG = *I(p.Add(a, v(u(c))+92))
	ll = LF
	lm = LG
hy:
	bl = F + -32
	wC = 1
	wD = d + wC
	wE = ap + bl
	wF = wD - wE + wC
	wG = 8
	if u(wF) < u(wG) {
		goto hC
	}
	wH = wG
hD:
	if u(wD) < u(wE) {
		goto hE
	}
	ln = wH
hF:
	if u(bl+ln) <= u(bl) {
		gD = bl
		lo = ll
		lp = lm
		goto L
	}
	LH = *I(p.Add(a, v(u(c))+36))
	QE = *J(p.Add(a, v(u(c))+80))
	gC = bl
	wI = ln
hG:
	QF = *J(p.Add(a, base.MemoryEA(m, v(u(ap+gC)), 0, 8)))
	QG = j(v(QF*-3523014627193847808^QE) >> (uint(base.I64_extend_i32_u(56-LH)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(gA+gC&7<<2)), 0, 4))) = u(QG)
	wJ = wI + -1
	if wJ != 0 {
		gC = gC + 1
		wI = wJ
		goto hG
	}
	gD = bl
	lo = ll
	lp = lm
	goto L
hA:
	wz = wx
	goto hB
hC:
	wH = wF
	goto hD
hE:
	ln = 0
	goto hF
dt:
	wP = wN
	goto du
dw:
	wT = lh
	goto dx
dA:
	w4 = 0
	goto dB
dD:
	w8 = w7
	goto dE
dF:
	xa = -3
	xb = 4
	xc = 3
	xd = e + xa
	lw = 0
	bm = xc
hH:
	lx = *I(p.Add(a, base.MemoryEA(m, v(u(gx+lw<<2)), 0, 4)))
	ly = ap + lx
	LN = *I(p.Add(a, base.MemoryEA(m, v(u(ly+bm+-3)), 0, 4)))
	LO = *I(p.Add(a, base.MemoryEA(m, v(u(d+xa+bm)), 0, 4)))
	if LN != LO {
		gH = bm
		goto at
	}
	if u(d) < u(xd) {
		goto hI
	}
	bn = d
	dy = ly
hJ:
	if u(e+-1) <= u(bn) {
		bo = bn
		lA = dy
		goto au
	}
	LP = i(*H(p.Add(a, base.MemoryEA(m, v(u(dy)), 0, 2))))
	LQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 2))))
	if LP != LQ {
		bo = bn
		lA = dy
		goto au
	}
	xk = 2
	bo = bn + xk
	lA = dy + xk
au:
	if u(e) <= u(bo) {
		xl = bo
		goto hK
	}
	LR = i(*B(p.Add(a, base.MemoryEA(m, v(u(lA)), 0, 1))))
	LS = i(*B(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 1))))
	xl = bo + base.B2i32(LR == LS)
hK:
	bp = xl - d
av:
	if u(bp) <= u(bm) {
		gH = bm
		goto at
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k+12)), 0, 4))) = F + xc - lx
	if d+bp == e {
		lB = bp
		goto M
	}
	gH = bp
at:
	xm = lw + 1
	if xm != dx {
		lw = xm
		bm = gH
		goto hH
	}
	lB = gH
	goto M
hI:
	xe = *I(p.Add(a, base.MemoryEA(m, v(u(ly)), 0, 4)))
	xf = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if xe != xf {
		goto hL
	}
	gG = 0
hM:
	xg = ap + xb + lx + gG
	lz = d + xb + gG
	if u(xd) <= u(lz) {
		bn = lz
		dy = xg
		goto hJ
	}
	xh = gG + 4
	xi = *I(p.Add(a, base.MemoryEA(m, v(u(xg)), 0, 4)))
	xj = *I(p.Add(a, base.MemoryEA(m, v(u(lz)), 0, 4)))
	if xi == xj {
		gG = xh
		goto hM
	}
	bp = i(u(base.I32_ctz(xj^xi))>>3) + xh
	goto av
hL:
	bp = i(u(base.I32_ctz(xf^xe)) >> 3)
	goto av
hd:
	xo = G - xn
	goto he
hf:
	xr = xp
	goto hg
hh:
	*I(p.Add(a, v(u(c))+28)) = G
	QY = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	dB = base.I32_wrap_i64(j(v(QY*-3523014627193847808^IM) >> (uint(base.I64_extend_i32_u(56-lD)) % 64)))
	goto hn
hi:
	if 4294967199 < u(dz) {
		lG = gJ
		lH = gK
		goto hN
	}
	gM = 0
hO:
	xs = dz + gM
	xt = gL + xs&7<<2
	xu = *I(p.Add(a, base.MemoryEA(m, v(u(xt)), 0, 4)))
	QN = *J(p.Add(a, base.MemoryEA(m, v(u(aq+8+dz+gM)), 0, 8)))
	QO = *J(p.Add(a, v(u(c))+80))
	QP = j(v(QN*-3523014627193847808^QO) >> (uint(base.I64_extend_i32_u(56-lD)) % 64))
	*U(p.Add(a, u(xt))) = u(QP)
	xv = i(u(xu)>>3) & 536870880
	lE = gJ + xv
	xw = 31
	xx = i(*B(p.Add(a, base.MemoryEA(m, v(u(lE)), 0, 1))))
	if xx&xw == 1 {
		goto hP
	}
	xy = 0
hQ:
	lF = xy + (xx+-1)&31
	*B(p.Add(a, u(lE))) = b(lF)
	*B(p.Add(a, base.MemoryEA(m, v(u(lE+lF)), 0, 1))) = b(xu)
	xz = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(gK+xv<<(uint(xz)%32)+lF<<(uint(xz)%32))), 0, 4))) = xs
	xA = gM + 1
	if xA != 96 {
		gM = xA
		goto hO
	}
	LX = *I(p.Add(a, v(u(c))+40))
	LY = *I(p.Add(a, v(u(c))+92))
	lG = LX
	lH = LY
hN:
	bq = G + -32
	xB = 1
	xC = d + xB
	xD = aq + bq
	xE = xC - xD + xB
	xF = 8
	if u(xE) < u(xF) {
		goto hR
	}
	xG = xF
hS:
	if u(xC) < u(xD) {
		goto hT
	}
	lI = xG
hU:
	if u(bq+lI) <= u(bq) {
		gO = bq
		lJ = lG
		lK = lH
		goto ar
	}
	LZ = *I(p.Add(a, v(u(c))+36))
	QQ = *J(p.Add(a, v(u(c))+80))
	gN = bq
	xH = lI
hV:
	QR = *J(p.Add(a, base.MemoryEA(m, v(u(aq+gN)), 0, 8)))
	QS = j(v(QR*-3523014627193847808^QQ) >> (uint(base.I64_extend_i32_u(56-LZ)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(gL+gN&7<<2)), 0, 4))) = u(QS)
	xI = xH + -1
	if xI != 0 {
		gN = gN + 1
		xH = xI
		goto hV
	}
	gO = bq
	lJ = lG
	lK = lH
	goto ar
hP:
	xy = xw
	goto hQ
hR:
	xG = xE
	goto hS
hT:
	lI = 0
	goto hU
hl:
	xO = xM
	goto hm
ho:
	xS = lC
	goto hp
hs:
	xZ = 0
	goto ht
hv:
	x3 = x2
	goto hw
hx:
	x5 = -3
	x6 = 4
	x7 = 3
	x8 = e + x5
	lS = 0
	br = x7
hW:
	lT = *I(p.Add(a, base.MemoryEA(m, v(u(gI+lS<<2)), 0, 4)))
	lU = aq + lT
	Mb = *I(p.Add(a, base.MemoryEA(m, v(u(lU+br+-3)), 0, 4)))
	Mc = *I(p.Add(a, base.MemoryEA(m, v(u(d+x5+br)), 0, 4)))
	if Mb != Mc {
		gT = br
		goto aw
	}
	if u(d) < u(x8) {
		goto hX
	}
	bs = d
	dE = lU
hY:
	if u(e+-1) <= u(bs) {
		bt = bs
		lW = dE
		goto ax
	}
	Md = i(*H(p.Add(a, base.MemoryEA(m, v(u(dE)), 0, 2))))
	Me = i(*H(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 2))))
	if Md != Me {
		bt = bs
		lW = dE
		goto ax
	}
	yf = 2
	bt = bs + yf
	lW = dE + yf
ax:
	if u(e) <= u(bt) {
		yg = bt
		goto hZ
	}
	Mf = i(*B(p.Add(a, base.MemoryEA(m, v(u(lW)), 0, 1))))
	Mg = i(*B(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 1))))
	yg = bt + base.B2i32(Mf == Mg)
hZ:
	bu = yg - d
ay:
	if u(bu) <= u(br) {
		gT = br
		goto aw
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k+12)), 0, 4))) = G + x7 - lT
	if d+bu == e {
		lX = bu
		goto as
	}
	gT = bu
aw:
	yh = lS + 1
	if yh != dD {
		lS = yh
		br = gT
		goto hW
	}
	lX = gT
	goto as
hX:
	x9 = *I(p.Add(a, base.MemoryEA(m, v(u(lU)), 0, 4)))
	ya = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if x9 != ya {
		goto h0
	}
	gS = 0
h1:
	yb = aq + x6 + lT + gS
	lV = d + x6 + gS
	if u(x8) <= u(lV) {
		bs = lV
		dE = yb
		goto hY
	}
	yc = gS + 4
	yd = *I(p.Add(a, base.MemoryEA(m, v(u(yb)), 0, 4)))
	ye = *I(p.Add(a, base.MemoryEA(m, v(u(lV)), 0, 4)))
	if yd == ye {
		gS = yc
		goto h1
	}
	bu = i(u(base.I32_ctz(ye^yd))>>3) + yc
	goto ay
h0:
	bu = i(u(base.I32_ctz(ya^x9)) >> 3)
	goto ay
gS:
	yj = K - yi
	goto gT
gU:
	ym = yk
	goto gV
gW:
	*I(p.Add(a, v(u(c))+28)) = K
	Ra = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	dH = base.I32_wrap_i64(j(v(Ra*-3523014627193847808^IO) >> (uint(base.I64_extend_i32_u(56-lZ)) % 64)))
	goto g2
gX:
	if 4294967199 < u(dF) {
		l7 = gV
		l8 = gW
		goto h2
	}
	gY = 0
h3:
	yn = dF + gY
	yo = 2
	yp = gX + yn&7<<(uint(yo)%32)
	yq = *I(p.Add(a, base.MemoryEA(m, v(u(yp)), 0, 4)))
	QZ = *J(p.Add(a, base.MemoryEA(m, v(u(ar+8+dF+gY)), 0, 8)))
	Q0 = *J(p.Add(a, v(u(c))+80))
	Q1 = j(v(QZ*-3523014627193847808^Q0) >> (uint(base.I64_extend_i32_u(56-lZ)) % 64))
	*U(p.Add(a, u(yp))) = u(Q1)
	yr = i(u(yq)>>(uint(yo)%32)) & 1073741760
	l5 = gV + yr
	ys = 63
	yt = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if yt&ys == 1 {
		goto h4
	}
	yu = 0
h5:
	l6 = yu + (yt+-1)&63
	*B(p.Add(a, u(l5))) = b(l6)
	*B(p.Add(a, base.MemoryEA(m, v(u(l5+l6)), 0, 1))) = b(yq)
	yv = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(gW+yr<<(uint(yv)%32)+l6<<(uint(yv)%32))), 0, 4))) = yn
	yw = gY + 1
	if yw != 96 {
		gY = yw
		goto h3
	}
	Ml = *I(p.Add(a, v(u(c))+40))
	Mm = *I(p.Add(a, v(u(c))+92))
	l7 = Ml
	l8 = Mm
h2:
	bv = K + -32
	yx = 1
	yy = d + yx
	yz = ar + bv
	yA = yy - yz + yx
	yB = 8
	if u(yA) < u(yB) {
		goto h6
	}
	yC = yB
h7:
	if u(yy) < u(yz) {
		goto h8
	}
	l9 = yC
h9:
	if u(bv+l9) <= u(bv) {
		g0 = bv
		ma = l7
		mb = l8
		goto ap
	}
	Mn = *I(p.Add(a, v(u(c))+36))
	Q2 = *J(p.Add(a, v(u(c))+80))
	gZ = bv
	yD = l9
ia:
	Q3 = *J(p.Add(a, base.MemoryEA(m, v(u(ar+gZ)), 0, 8)))
	Q4 = j(v(Q3*-3523014627193847808^Q2) >> (uint(base.I64_extend_i32_u(56-Mn)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(gX+gZ&7<<2)), 0, 4))) = u(Q4)
	yE = yD + -1
	if yE != 0 {
		gZ = gZ + 1
		yD = yE
		goto ia
	}
	g0 = bv
	ma = l7
	mb = l8
	goto ap
h4:
	yu = ys
	goto h5
h6:
	yC = yA
	goto h7
h8:
	l9 = 0
	goto h9
g0:
	yL = yJ
	goto g1
g3:
	yP = lY
	goto g4
g7:
	yW = base.I32_ctz(yV)
	goto g8
ha:
	y0 = yZ
	goto hb
hc:
	y2 = -3
	y3 = 4
	y4 = 3
	y5 = e + y2
	mi = 0
	bw = y4
ib:
	mj = *I(p.Add(a, base.MemoryEA(m, v(u(gU+mi<<2)), 0, 4)))
	mk = ar + mj
	Mt = *I(p.Add(a, base.MemoryEA(m, v(u(mk+bw+-3)), 0, 4)))
	Mu = *I(p.Add(a, base.MemoryEA(m, v(u(d+y2+bw)), 0, 4)))
	if Mt != Mu {
		g5 = bw
		goto az
	}
	if u(d) < u(y5) {
		goto ic
	}
	bx = d
	dK = mk
id:
	if u(e+-1) <= u(bx) {
		by = bx
		mm = dK
		goto aA
	}
	Mv = i(*H(p.Add(a, base.MemoryEA(m, v(u(dK)), 0, 2))))
	Mw = i(*H(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 2))))
	if Mv != Mw {
		by = bx
		mm = dK
		goto aA
	}
	zc = 2
	by = bx + zc
	mm = dK + zc
aA:
	if u(e) <= u(by) {
		zd = by
		goto ie
	}
	Mx = i(*B(p.Add(a, base.MemoryEA(m, v(u(mm)), 0, 1))))
	My = i(*B(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 1))))
	zd = by + base.B2i32(Mx == My)
ie:
	bz = zd - d
aB:
	if u(bz) <= u(bw) {
		g5 = bw
		goto az
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k+12)), 0, 4))) = K + y4 - mj
	if d+bz == e {
		mn = bz
		goto aq
	}
	g5 = bz
az:
	ze = mi + 1
	if ze != dJ {
		mi = ze
		bw = g5
		goto ib
	}
	mn = g5
	goto aq
ic:
	y6 = *I(p.Add(a, base.MemoryEA(m, v(u(mk)), 0, 4)))
	y7 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if y6 != y7 {
		goto ig
	}
	g4 = 0
ih:
	y8 = ar + y3 + mj + g4
	ml = d + y3 + g4
	if u(y5) <= u(ml) {
		bx = ml
		dK = y8
		goto id
	}
	y9 = g4 + 4
	za = *I(p.Add(a, base.MemoryEA(m, v(u(y8)), 0, 4)))
	zb = *I(p.Add(a, base.MemoryEA(m, v(u(ml)), 0, 4)))
	if za == zb {
		g4 = y9
		goto ih
	}
	bz = i(u(base.I32_ctz(zb^za))>>3) + y9
	goto aB
ig:
	bz = i(u(base.I32_ctz(y7^y6)) >> 3)
	goto aB
q:
	co = pI
	pK = pJ
	iQ = Z
	pL = cn + -3
	goto cP
r:
	pI = pG
	pJ = pH
	goto q
ch:
	HA = d - n
	*I(p.Add(a, v(u(c))+220)) = base.B2i32(2047 < u(HA))
	eO = c
	eP = l
	cy = aJ
	cz = n
	eQ = q
	cA = k
	cB = aK
	cC = aL
	eR = X
	eS = Y
	cD = d + i(u(HA)>>8) + 1
	cE = aM
	cF = aN
	eT = ae
	eU = af
	cG = e
	eV = ag
	cH = w
	cI = Z
	cJ = i9
	eW = r
	eX = ah
	eY = x
	eZ = W
	e0 = aa
	goto d
cf:
	g6 = o
	goto cg
ci:
	mo = d
	goto cj
ck:
	mp = MA
	goto cl
g:
	aE = pD
	eI = pC
	cn = pB
	goto cN
cn:
	if Z == 0 {
		ab = as
		ac = at
		au = bA
		goto c
	}
	MB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	MC = *I(p.Add(a, base.MemoryEA(m, v(u(f+aO)), 0, 4)))
	if MB != MC {
		ab = as
		ac = at
		au = bA
		goto c
	}
	dL = g + 5
	zf = dL + aO
	if u(dL) < u(q) {
		goto ii
	}
	bC = dL
	dM = zf
ij:
	if u(W) <= u(bC) {
		bD = bC
		mr = dM
		goto aC
	}
	MD = i(*H(p.Add(a, base.MemoryEA(m, v(u(dM)), 0, 2))))
	ME = i(*H(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 2))))
	if MD != ME {
		bD = bC
		mr = dM
		goto aC
	}
	zm = 2
	bD = bC + zm
	mr = dM + zm
aC:
	if u(e) <= u(bD) {
		ms = bD
		goto aD
	}
	MF = i(*B(p.Add(a, base.MemoryEA(m, v(u(mr)), 0, 1))))
	MG = i(*B(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 1))))
	ms = bD + base.B2i32(MF == MG)
aD:
	zn = ms - dL
	if 4294967291 < u(zn) {
		ab = as
		ac = at
		au = bA
		goto c
	}
	mt = zn + 4
ik:
	zo = 3
	if mt*zo <= at*zo+base.I32_clz(as)+-30 {
		ab = as
		ac = at
		au = bA
		goto c
	}
	ab = 1
	ac = mt
	au = f
	goto c
ii:
	zg = *I(p.Add(a, base.MemoryEA(m, v(u(zf)), 0, 4)))
	zh = *I(p.Add(a, base.MemoryEA(m, v(u(dL)), 0, 4)))
	if zg != zh {
		mt = i(u(base.I32_ctz(zh^zg))>>3) | 4
		goto ik
	}
	bB = mq
il:
	zi = bB + aO
	if u(q) <= u(bB) {
		bC = bB
		dM = zi
		goto ij
	}
	zj = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	zk = bB + 4
	zl = *I(p.Add(a, base.MemoryEA(m, v(u(zi)), 0, 4)))
	if zj == zl {
		bB = zk
		goto il
	}
	ms = zk + i(u(base.I32_ctz(zj^zl))>>3) + -4
	goto aD
cp:
	switch r + -4 {
	default:
	case 1:
		goto im
	case 2:
		goto in
	}
	OP = m.G0
	ig = OP - 256
	m.G0 = ig
	aB = *I(p.Add(a, v(u(c))+4))
	S = f - aB
	OQ = *I(p.Add(a, v(u(c))+184))
	EP = i(1) << (uint(OQ) % 32)
	oy = *I(p.Add(a, v(u(c))+16))
	if u(EP) < u(S-oy) {
		goto io
	}
	EQ = oy
ip:
	OR = *I(p.Add(a, v(u(c))+24))
	ER = *I(p.Add(a, v(u(c))+196))
	ES = 4
	if u(ER) < u(ES) {
		goto iq
	}
	ET = ES
ir:
	I9 = *J(p.Add(a, v(u(c))+80))
	oz = *I(p.Add(a, v(u(c))+36))
	ih = *I(p.Add(a, v(u(c))+40))
	ii = *I(p.Add(a, v(u(c))+92))
	OS = *I(p.Add(a, v(u(c))+220))
	if OS != 0 {
		goto is
	}
	ij = c + 44
	ep = *I(p.Add(a, v(u(c))+28))
	if 385 <= u(S-ep) {
		goto it
	}
	im = ep
	oF = ih
	oG = ii
aE:
	if u(S) <= u(im) {
		goto iu
	}
	OW = *I(p.Add(a, v(u(c))+4))
	OX = *I(p.Add(a, v(u(c))+36))
	eq = im
iv:
	Fa = ij + eq&7<<2
	Fb = *I(p.Add(a, base.MemoryEA(m, v(u(Fa)), 0, 4)))
	RR = *J(p.Add(a, base.MemoryEA(m, v(u(OW+8+eq)), 0, 8)))
	RS = *J(p.Add(a, v(u(c))+80))
	RT = j(v(RR*-3523014627193847808^RS) >> (uint(base.I64_extend_i32_u(56-OX)) % 64))
	*U(p.Add(a, u(Fa))) = u(RT)
	Fc = i(u(Fb)>>4) & 268435440
	oH = oF + Fc
	Fd = 15
	Fe = i(*B(p.Add(a, base.MemoryEA(m, v(u(oH)), 0, 1))))
	if Fe&Fd == 1 {
		goto iw
	}
	Ff = 0
ix:
	oI = Ff + (Fe+-1)&15
	*B(p.Add(a, u(oH))) = b(oI)
	*B(p.Add(a, base.MemoryEA(m, v(u(oH+oI)), 0, 1))) = b(Fb)
	Fg = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(oG+Fc<<(uint(Fg)%32)+oI<<(uint(Fg)%32))), 0, 4))) = eq
	Fh = eq + 1
	if u(Fh) < u(S) {
		eq = Fh
		goto iv
	}
iu:
	*I(p.Add(a, v(u(c))+28)) = S
	Fi = ij + S&7<<2
	OY = *I(p.Add(a, base.MemoryEA(m, v(u(Fi)), 0, 4)))
	RU = *J(p.Add(a, base.MemoryEA(m, v(u(aB+S)), 8, 8)))
	RV = j(v(RU*-3523014627193847808^I9) >> (uint(base.I64_extend_i32_u(56-oz)) % 64))
	*U(p.Add(a, u(Fi))) = u(RV)
	er = OY
iy:
	if OR != 0 {
		goto iz
	}
	Fj = EQ
iA:
	OZ = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, v(u(c))+88)) = OZ + er
	Fk = i(u(er)>>4) & 268435440
	in = ih + Fk
	es = i(*B(p.Add(a, base.MemoryEA(m, v(u(in)), 0, 1))))
	oJ = 20
	Ja = 0
iB:
	O0 = *I(p.Add(a, base.MemoryEA(m, v(u(in+oJ+-8)), 0, 4)))
	Fl = O0 ^ er&255*16843009
	Fm = -2139062144
	Jb = Ja<<4 | base.I64_extend_i32_u(i(u((Fl|Fm+-16843009|Fl)&Fm*2113665)>>28))
	Fn = oJ + -4
	if 7 < u(Fn) {
		oJ = Fn
		Ja = Jb
		goto iB
	}
	Fo = ii + Fk<<2
	Fp = base.I32_wrap_i64(Jb)
	Fq = 65535
	if Fp&Fq == Fq {
		eu = 0
		goto s
	}
	Fr = Fp ^ -1
	Fs = 15
	Ft = 0
	et = Ft
	fg = base.I64_extend_i32_u(i(j(i(u(Fr&65535)>>(uint(es&Fs)%32)))|j(Fr<<(uint((Ft-es)&Fs)%32)))) & 65535
	oK = i(1) << (uint(ET) % 32)
iC:
	if fg == 0 {
		goto iD
	}
	Fu = base.I32_ctz(base.I32_wrap_i64(fg))
iE:
	Fv = (Fu + es) & 15
	if Fv == 0 {
		io = et
		oL = oK
		goto iF
	}
	Fw = *I(p.Add(a, base.MemoryEA(m, v(u(Fo+Fv<<2)), 0, 4)))
	if u(Fw) < u(Fj) {
		eu = et
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ig+et<<2)), 0, 4))) = Fw
	io = et + 1
	oL = oK + -1
iF:
	Jc = (fg + -1) & fg
	if Jc == 0 {
		eu = io
		goto s
	}
	if oL != 0 {
		et = io
		fg = Jc
		oK = oL
		goto iC
	}
	eu = io
s:
	Fx = 15
	if es&Fx == 1 {
		goto iG
	}
	Fy = 0
iH:
	oM = Fy + (es+-1)&15
	*B(p.Add(a, u(in))) = b(oM)
	*B(p.Add(a, base.MemoryEA(m, v(u(in+oM)), 0, 1))) = b(er)
	Fz = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = Fz + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(Fo+oM<<2)), 0, 4))) = Fz
	if eu != 0 {
		goto iI
	}
	oS = 3
aF:
	m.G0 = ig + 256
	s = oS
	goto b
co:
	switch r + -4 {
	default:
	case 1:
		goto iJ
	case 2:
		goto iK
	}
	NX = m.G0
	hG = NX - 256
	m.G0 = hG
	ay = *I(p.Add(a, v(u(c))+4))
	P = f - ay
	NY = *I(p.Add(a, v(u(c))+184))
	B7 = i(1) << (uint(NY) % 32)
	nw = *I(p.Add(a, v(u(c))+16))
	if u(B7) < u(P-nw) {
		goto iL
	}
	B8 = nw
iM:
	NZ = *I(p.Add(a, v(u(c))+24))
	B9 = *I(p.Add(a, v(u(c))+196))
	Ca = 4
	if u(B9) < u(Ca) {
		goto iN
	}
	Cb = Ca
iO:
	I0 = *J(p.Add(a, v(u(c))+80))
	nx = *I(p.Add(a, v(u(c))+36))
	hH = *I(p.Add(a, v(u(c))+40))
	hI = *I(p.Add(a, v(u(c))+92))
	N0 = *I(p.Add(a, v(u(c))+220))
	if N0 != 0 {
		goto iP
	}
	hJ = c + 44
	d6 = *I(p.Add(a, v(u(c))+28))
	if 385 <= u(P-d6) {
		goto iQ
	}
	hM = d6
	nD = hH
	nE = hI
aG:
	if u(P) <= u(hM) {
		goto iR
	}
	N4 = *I(p.Add(a, v(u(c))+4))
	N5 = *I(p.Add(a, v(u(c))+36))
	d7 = hM
iS:
	Cs = hJ + d7&7<<2
	Ct = *I(p.Add(a, base.MemoryEA(m, v(u(Cs)), 0, 4)))
	Rh = *J(p.Add(a, base.MemoryEA(m, v(u(N4+8+d7)), 0, 8)))
	Ri = *J(p.Add(a, v(u(c))+80))
	Rj = j(v(Rh*-3523014627271114752^Ri) >> (uint(base.I64_extend_i32_u(56-N5)) % 64))
	*U(p.Add(a, u(Cs))) = u(Rj)
	Cu = i(u(Ct)>>4) & 268435440
	nF = nD + Cu
	Cv = 15
	Cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(nF)), 0, 1))))
	if Cw&Cv == 1 {
		goto iT
	}
	Cx = 0
iU:
	nG = Cx + (Cw+-1)&15
	*B(p.Add(a, u(nF))) = b(nG)
	*B(p.Add(a, base.MemoryEA(m, v(u(nF+nG)), 0, 1))) = b(Ct)
	Cy = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(nE+Cu<<(uint(Cy)%32)+nG<<(uint(Cy)%32))), 0, 4))) = d7
	Cz = d7 + 1
	if u(Cz) < u(P) {
		d7 = Cz
		goto iS
	}
iR:
	*I(p.Add(a, v(u(c))+28)) = P
	CA = hJ + P&7<<2
	N6 = *I(p.Add(a, base.MemoryEA(m, v(u(CA)), 0, 4)))
	Rk = *J(p.Add(a, base.MemoryEA(m, v(u(ay+P)), 8, 8)))
	Rl = j(v(Rk*-3523014627271114752^I0) >> (uint(base.I64_extend_i32_u(56-nx)) % 64))
	*U(p.Add(a, u(CA))) = u(Rl)
	d8 = N6
iV:
	if NZ != 0 {
		goto iW
	}
	CB = B8
iX:
	N7 = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, v(u(c))+88)) = N7 + d8
	CC = i(u(d8)>>4) & 268435440
	hN = hH + CC
	d9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(hN)), 0, 1))))
	nH = 20
	I1 = 0
iY:
	N8 = *I(p.Add(a, base.MemoryEA(m, v(u(hN+nH+-8)), 0, 4)))
	CD = N8 ^ d8&255*16843009
	CE = -2139062144
	I2 = I1<<4 | base.I64_extend_i32_u(i(u((CD|CE+-16843009|CD)&CE*2113665)>>28))
	CF = nH + -4
	if 7 < u(CF) {
		nH = CF
		I1 = I2
		goto iY
	}
	CG = hI + CC<<2
	CH = base.I32_wrap_i64(I2)
	CI = 65535
	if CH&CI == CI {
		eb = 0
		goto t
	}
	CJ = CH ^ -1
	CK = 15
	CL = 0
	ea = CL
	fd = base.I64_extend_i32_u(i(j(i(u(CJ&65535)>>(uint(d9&CK)%32)))|j(CJ<<(uint((CL-d9)&CK)%32)))) & 65535
	nI = i(1) << (uint(Cb) % 32)
iZ:
	if fd == 0 {
		goto i0
	}
	CM = base.I32_ctz(base.I32_wrap_i64(fd))
i1:
	CN = (CM + d9) & 15
	if CN == 0 {
		hO = ea
		nJ = nI
		goto i2
	}
	CO = *I(p.Add(a, base.MemoryEA(m, v(u(CG+CN<<2)), 0, 4)))
	if u(CO) < u(CB) {
		eb = ea
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(hG+ea<<2)), 0, 4))) = CO
	hO = ea + 1
	nJ = nI + -1
i2:
	I3 = (fd + -1) & fd
	if I3 == 0 {
		eb = hO
		goto t
	}
	if nJ != 0 {
		ea = hO
		fd = I3
		nI = nJ
		goto iZ
	}
	eb = hO
t:
	CP = 15
	if d9&CP == 1 {
		goto i3
	}
	CQ = 0
i4:
	nK = CQ + (d9+-1)&15
	*B(p.Add(a, u(hN))) = b(nK)
	*B(p.Add(a, base.MemoryEA(m, v(u(hN+nK)), 0, 1))) = b(d8)
	CR = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = CR + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(CG+nK<<2)), 0, 4))) = CR
	if eb != 0 {
		goto i5
	}
	nQ = 3
aH:
	m.G0 = hG + 256
	s = nQ
	goto b
cr:
	Nx = m.G0
	hu = Nx - 256
	m.G0 = hu
	ax = *I(p.Add(a, v(u(c))+4))
	O = f - ax
	Ny = *I(p.Add(a, v(u(c))+184))
	Bd = i(1) << (uint(Ny) % 32)
	nb = *I(p.Add(a, v(u(c))+16))
	if u(Bd) < u(O-nb) {
		goto i6
	}
	Be = nb
i7:
	Nz = *I(p.Add(a, v(u(c))+24))
	Bf = *I(p.Add(a, v(u(c))+196))
	Bg = 6
	if u(Bf) < u(Bg) {
		goto i8
	}
	Bh = Bg
i9:
	IX = *J(p.Add(a, v(u(c))+80))
	nc = *I(p.Add(a, v(u(c))+36))
	hv = *I(p.Add(a, v(u(c))+40))
	hw = *I(p.Add(a, v(u(c))+92))
	NA = *I(p.Add(a, v(u(c))+220))
	if NA != 0 {
		goto ja
	}
	hx = c + 44
	d0 = *I(p.Add(a, v(u(c))+28))
	if 385 <= u(O-d0) {
		goto jb
	}
	hA = d0
	ni = hv
	nj = hw
aI:
	if u(O) <= u(hA) {
		goto jc
	}
	NI = *I(p.Add(a, v(u(c))+4))
	NJ = *I(p.Add(a, v(u(c))+36))
	d1 = hA
jd:
	Bz = 2
	BA = hx + d1&7<<(uint(Bz)%32)
	BB = *I(p.Add(a, base.MemoryEA(m, v(u(BA)), 0, 4)))
	NK = *I(p.Add(a, base.MemoryEA(m, v(u(NI+8+d1)), 0, 4)))
	NL = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, u(BA))) = i(u(NK*-1640531535^NL) >> (uint(24-NJ) % 32))
	BC = i(u(BB)>>(uint(Bz)%32)) & 1073741760
	nk = ni + BC
	BD = 63
	BE = i(*B(p.Add(a, base.MemoryEA(m, v(u(nk)), 0, 1))))
	if BE&BD == 1 {
		goto je
	}
	BF = 0
jf:
	nl = BF + (BE+-1)&63
	*B(p.Add(a, u(nk))) = b(nl)
	*B(p.Add(a, base.MemoryEA(m, v(u(nk+nl)), 0, 1))) = b(BB)
	BG = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(nj+BC<<(uint(BG)%32)+nl<<(uint(BG)%32))), 0, 4))) = d1
	BH = d1 + 1
	if u(BH) < u(O) {
		d1 = BH
		goto jd
	}
jc:
	*I(p.Add(a, v(u(c))+28)) = O
	BI = hx + O&7<<2
	NM = *I(p.Add(a, base.MemoryEA(m, v(u(BI)), 0, 4)))
	NN = *I(p.Add(a, base.MemoryEA(m, v(u(ax+O)), 8, 4)))
	*I(p.Add(a, u(BI))) = i(u(NN*-1640531535^base.I32_wrap_i64(IX)) >> (uint(24-nc) % 32))
	d2 = NM
jg:
	if Nz != 0 {
		goto jh
	}
	BJ = Be
ji:
	NP = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, v(u(c))+88)) = NP + d2
	BK = i(u(d2)>>2) & 1073741760
	hB = hv + BK
	hC = i(*B(p.Add(a, base.MemoryEA(m, v(u(hB)), 0, 1))))
	nm = 68
	IY = 0
jj:
	NQ = *I(p.Add(a, base.MemoryEA(m, v(u(hB+nm+-8)), 0, 4)))
	BL = NQ ^ d2&255*16843009
	BM = -2139062144
	p8 = IY<<4 | base.I64_extend_i32_u(i(u((BL|BM+-16843009|BL)&BM*2113665)>>28))
	BN = nm + -4
	if 7 < u(BN) {
		nm = BN
		IY = p8
		goto jj
	}
	BO = hw + BK<<2
	if p8 == -1 {
		d4 = 0
		goto u
	}
	fc = base.I64_rotr(p8^-1, base.I64_extend_i32_u(hC))
	d3 = 0
	nn = i(1) << (uint(Bh) % 32)
jk:
	BP = base.I32_wrap_i64(fc)
	if BP != 0 {
		goto jl
	}
	BQ = base.I32_ctz(base.I32_wrap_i64(j(v(fc)>>32))) ^ 32
jm:
	BR = (BQ + hC) & 63
	if BR == 0 {
		hD = d3
		no = nn
		goto jn
	}
	BS = *I(p.Add(a, base.MemoryEA(m, v(u(BO+BR<<2)), 0, 4)))
	if u(BS) < u(BJ) {
		d4 = d3
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(hu+d3<<2)), 0, 4))) = BS
	hD = d3 + 1
	no = nn + -1
jn:
	IZ = (fc + -1) & fc
	if IZ == 0 {
		d4 = hD
		goto u
	}
	if no != 0 {
		fc = IZ
		d3 = hD
		nn = no
		goto jk
	}
	d4 = hD
u:
	BT = 63
	if hC&BT == 1 {
		goto jo
	}
	BU = 0
jp:
	np = BU + (hC+-1)&63
	*B(p.Add(a, u(hB))) = b(np)
	*B(p.Add(a, base.MemoryEA(m, v(u(hB+np)), 0, 1))) = b(d2)
	BV = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = BV + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(BO+np<<2)), 0, 4))) = BV
	if d4 != 0 {
		goto jq
	}
	nv = 3
aJ:
	m.G0 = hu + 256
	s = nv
	goto b
cq:
	M7 = m.G0
	hi = M7 - 256
	m.G0 = hi
	aw = *I(p.Add(a, v(u(c))+4))
	N = f - aw
	M8 = *I(p.Add(a, v(u(c))+184))
	Al = i(1) << (uint(M8) % 32)
	mP = *I(p.Add(a, v(u(c))+16))
	if u(Al) < u(N-mP) {
		goto jr
	}
	Am = mP
js:
	M9 = *I(p.Add(a, v(u(c))+24))
	An = *I(p.Add(a, v(u(c))+196))
	Ao = 5
	if u(An) < u(Ao) {
		goto jt
	}
	Ap = Ao
ju:
	IV = *J(p.Add(a, v(u(c))+80))
	mQ = *I(p.Add(a, v(u(c))+36))
	hj = *I(p.Add(a, v(u(c))+40))
	hk = *I(p.Add(a, v(u(c))+92))
	Na = *I(p.Add(a, v(u(c))+220))
	if Na != 0 {
		goto jv
	}
	hl = c + 44
	dU = *I(p.Add(a, v(u(c))+28))
	if 385 <= u(N-dU) {
		goto jw
	}
	ho = dU
	mW = hj
	mX = hk
aK:
	if u(N) <= u(ho) {
		goto jx
	}
	Ni = *I(p.Add(a, v(u(c))+4))
	Nj = *I(p.Add(a, v(u(c))+36))
	dV = ho
jy:
	AG = hl + dV&7<<2
	AH = *I(p.Add(a, base.MemoryEA(m, v(u(AG)), 0, 4)))
	Nk = *I(p.Add(a, base.MemoryEA(m, v(u(Ni+8+dV)), 0, 4)))
	Nl = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, u(AG))) = i(u(Nk*-1640531535^Nl) >> (uint(24-Nj) % 32))
	AI = i(u(AH)>>3) & 536870880
	mY = mW + AI
	AJ = 31
	AK = i(*B(p.Add(a, base.MemoryEA(m, v(u(mY)), 0, 1))))
	if AK&AJ == 1 {
		goto jz
	}
	AL = 0
jA:
	mZ = AL + (AK+-1)&31
	*B(p.Add(a, u(mY))) = b(mZ)
	*B(p.Add(a, base.MemoryEA(m, v(u(mY+mZ)), 0, 1))) = b(AH)
	AM = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(mX+AI<<(uint(AM)%32)+mZ<<(uint(AM)%32))), 0, 4))) = dV
	AN = dV + 1
	if u(AN) < u(N) {
		dV = AN
		goto jy
	}
jx:
	*I(p.Add(a, v(u(c))+28)) = N
	AO = hl + N&7<<2
	Nm = *I(p.Add(a, base.MemoryEA(m, v(u(AO)), 0, 4)))
	Nn = *I(p.Add(a, base.MemoryEA(m, v(u(aw+N)), 8, 4)))
	*I(p.Add(a, u(AO))) = i(u(Nn*-1640531535^base.I32_wrap_i64(IV)) >> (uint(24-mQ) % 32))
	dW = Nm
jB:
	if M9 != 0 {
		goto jC
	}
	AP = Am
jD:
	Np = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, v(u(c))+88)) = Np + dW
	AQ = i(u(dW)>>3) & 536870880
	hp = hj + AQ
	hq = i(*B(p.Add(a, base.MemoryEA(m, v(u(hp)), 0, 1))))
	m0 = 36
	AR = 0
jE:
	Nq = *I(p.Add(a, base.MemoryEA(m, v(u(hp+m0+-8)), 0, 4)))
	AS = Nq ^ dW&255*16843009
	AT = -2139062144
	m1 = AR<<4 | i(u((AS|AT+-16843009|AS)&AT*2113665)>>28)
	AU = m0 + -4
	if 7 < u(AU) {
		m0 = AU
		AR = m1
		goto jE
	}
	AV = hk + AQ<<2
	if m1 == -1 {
		dY = 0
		goto v
	}
	fb = base.I64_extend_i32_u(base.I32_rotr(m1^-1, hq))
	dX = 0
	m2 = i(1) << (uint(Ap) % 32)
jF:
	if fb == 0 {
		goto jG
	}
	AW = base.I32_ctz(base.I32_wrap_i64(fb))
jH:
	AX = (AW + hq) & 31
	if AX == 0 {
		hr = dX
		m3 = m2
		goto jI
	}
	AY = *I(p.Add(a, base.MemoryEA(m, v(u(AV+AX<<2)), 0, 4)))
	if u(AY) < u(AP) {
		dY = dX
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(hi+dX<<2)), 0, 4))) = AY
	hr = dX + 1
	m3 = m2 + -1
jI:
	IW = (fb + -1) & fb
	if IW == 0 {
		dY = hr
		goto v
	}
	if m3 != 0 {
		fb = IW
		dX = hr
		m2 = m3
		goto jF
	}
	dY = hr
v:
	AZ = 31
	if hq&AZ == 1 {
		goto jJ
	}
	A0 = 0
jK:
	m4 = A0 + (hq+-1)&31
	*B(p.Add(a, u(hp))) = b(m4)
	*B(p.Add(a, base.MemoryEA(m, v(u(hp+m4)), 0, 1))) = b(dW)
	A1 = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = A1 + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(AV+m4<<2)), 0, 4))) = A1
	if dY != 0 {
		goto jL
	}
	na = 3
aL:
	m.G0 = hi + 256
	s = na
	goto b
cs:
	zq = L - zp
	goto ct
cu:
	zt = zr
	goto cv
cw:
	MY = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, v(u(c))+28)) = L
	dP = i(u(MY*-1640531535^base.I32_wrap_i64(IR)) >> (uint(24-mv) % 32))
	goto cC
cx:
	if 4294967199 < u(dN) {
		my = g8
		mz = g9
		goto jM
	}
	hb = 0
jN:
	zu = dN + hb
	zv = ha + zu&7<<2
	zw = *I(p.Add(a, base.MemoryEA(m, v(u(zv)), 0, 4)))
	ML = *I(p.Add(a, base.MemoryEA(m, v(u(av+8+dN+hb)), 0, 4)))
	MM = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, u(zv))) = i(u(ML*-1640531535^MM) >> (uint(24-mv) % 32))
	zx = i(u(zw)>>4) & 268435440
	mw = g8 + zx
	zy = 15
	zz = i(*B(p.Add(a, base.MemoryEA(m, v(u(mw)), 0, 1))))
	if zz&zy == 1 {
		goto jO
	}
	zA = 0
jP:
	mx = zA + (zz+-1)&15
	*B(p.Add(a, u(mw))) = b(mx)
	*B(p.Add(a, base.MemoryEA(m, v(u(mw+mx)), 0, 1))) = b(zw)
	zB = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(g9+zx<<(uint(zB)%32)+mx<<(uint(zB)%32))), 0, 4))) = zu
	zC = hb + 1
	if zC != 96 {
		hb = zC
		goto jN
	}
	MN = *I(p.Add(a, v(u(c))+40))
	MO = *I(p.Add(a, v(u(c))+92))
	my = MN
	mz = MO
jM:
	bE = L + -32
	zD = g + 2
	zE = av + bE
	zF = zD - zE + 1
	zG = 8
	if u(zF) < u(zG) {
		goto jQ
	}
	zH = zG
jR:
	if u(zD) < u(zE) {
		goto jS
	}
	mA = zH
jT:
	if u(bE+mA) <= u(bE) {
		hd = bE
		mB = my
		mC = mz
		goto G
	}
	MP = *I(p.Add(a, v(u(c))+36))
	MQ = *I(p.Add(a, v(u(c))+80))
	hc = bE
	zI = mA
jU:
	MR = *I(p.Add(a, base.MemoryEA(m, v(u(av+hc)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ha+hc&7<<2)), 0, 4))) = i(u(MR*-1640531535^MQ) >> (uint(24-MP) % 32))
	zJ = zI + -1
	if zJ != 0 {
		hc = hc + 1
		zI = zJ
		goto jU
	}
	hd = bE
	mB = my
	mC = mz
	goto G
jO:
	zA = zy
	goto jP
jQ:
	zH = zF
	goto jR
jS:
	mA = 0
	goto jT
cA:
	zP = zN
	goto cB
cD:
	zT = mu
	goto cE
cH:
	z4 = 0
	goto cI
cK:
	z8 = z7
	goto cL
cM:
	Aa = 3
	Ab = e + -3
	mJ = 0
	bF = Aa
jV:
	mK = *I(p.Add(a, base.MemoryEA(m, v(u(g7+mJ<<2)), 0, 4)))
	mL = av + mK
	M1 = *I(p.Add(a, base.MemoryEA(m, v(u(mL+bF+-3)), 0, 4)))
	M2 = *I(p.Add(a, base.MemoryEA(m, v(u(g+-2+bF)), 0, 4)))
	if M1 != M2 {
		hh = bF
		goto aM
	}
	if u(f) < u(Ab) {
		goto jW
	}
	bG = f
	dT = mL
jX:
	if u(e+-1) <= u(bG) {
		bH = bG
		mN = dT
		goto aN
	}
	M3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(dT)), 0, 2))))
	M4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 2))))
	if M3 != M4 {
		bH = bG
		mN = dT
		goto aN
	}
	Ai = 2
	bH = bG + Ai
	mN = dT + Ai
aN:
	if u(e) <= u(bH) {
		Aj = bH
		goto jY
	}
	M5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(mN)), 0, 1))))
	M6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 1))))
	Aj = bH + base.B2i32(M5 == M6)
jY:
	bI = Aj - f
aO:
	if u(bI) <= u(bF) {
		hh = bF
		goto aM
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4))) = L + Aa - mK
	if f+bI == e {
		mO = bI
		goto H
	}
	hh = bI
aM:
	Ak = mJ + 1
	if Ak != dS {
		mJ = Ak
		bF = hh
		goto jV
	}
	mO = hh
	goto H
jW:
	Ac = *I(p.Add(a, base.MemoryEA(m, v(u(mL)), 0, 4)))
	Ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if Ac != Ad {
		goto jZ
	}
	hg = 0
j0:
	Ae = av + 4 + mK + hg
	mM = g + 5 + hg
	if u(Ab) <= u(mM) {
		bG = mM
		dT = Ae
		goto jX
	}
	Af = hg + 4
	Ag = *I(p.Add(a, base.MemoryEA(m, v(u(Ae)), 0, 4)))
	Ah = *I(p.Add(a, base.MemoryEA(m, v(u(mM)), 0, 4)))
	if Ag == Ah {
		hg = Af
		goto j0
	}
	bI = i(u(base.I32_ctz(Ah^Ag))>>3) + Af
	goto aO
jZ:
	bI = i(u(base.I32_ctz(Ad^Ac)) >> 3)
	goto aO
jr:
	Am = N - Al
	goto js
jt:
	Ap = An
	goto ju
jv:
	No = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, v(u(c))+28)) = N
	dW = i(u(No*-1640531535^base.I32_wrap_i64(IV)) >> (uint(24-mQ) % 32))
	goto jB
jw:
	if 4294967199 < u(dU) {
		mT = hj
		mU = hk
		goto j1
	}
	hm = 0
j2:
	Aq = dU + hm
	Ar = hl + Aq&7<<2
	As = *I(p.Add(a, base.MemoryEA(m, v(u(Ar)), 0, 4)))
	Nb = *I(p.Add(a, base.MemoryEA(m, v(u(aw+8+dU+hm)), 0, 4)))
	Nc = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, u(Ar))) = i(u(Nb*-1640531535^Nc) >> (uint(24-mQ) % 32))
	At = i(u(As)>>3) & 536870880
	mR = hj + At
	Au = 31
	Av = i(*B(p.Add(a, base.MemoryEA(m, v(u(mR)), 0, 1))))
	if Av&Au == 1 {
		goto j3
	}
	Aw = 0
j4:
	mS = Aw + (Av+-1)&31
	*B(p.Add(a, u(mR))) = b(mS)
	*B(p.Add(a, base.MemoryEA(m, v(u(mR+mS)), 0, 1))) = b(As)
	Ax = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(hk+At<<(uint(Ax)%32)+mS<<(uint(Ax)%32))), 0, 4))) = Aq
	Ay = hm + 1
	if Ay != 96 {
		hm = Ay
		goto j2
	}
	Nd = *I(p.Add(a, v(u(c))+40))
	Ne = *I(p.Add(a, v(u(c))+92))
	mT = Nd
	mU = Ne
j1:
	bJ = N + -32
	Az = g + 2
	AA = aw + bJ
	AB = Az - AA + 1
	AC = 8
	if u(AB) < u(AC) {
		goto j5
	}
	AD = AC
j6:
	if u(Az) < u(AA) {
		goto j7
	}
	mV = AD
j8:
	if u(bJ+mV) <= u(bJ) {
		ho = bJ
		mW = mT
		mX = mU
		goto aK
	}
	Nf = *I(p.Add(a, v(u(c))+36))
	Ng = *I(p.Add(a, v(u(c))+80))
	hn = bJ
	AE = mV
j9:
	Nh = *I(p.Add(a, base.MemoryEA(m, v(u(aw+hn)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(hl+hn&7<<2)), 0, 4))) = i(u(Nh*-1640531535^Ng) >> (uint(24-Nf) % 32))
	AF = AE + -1
	if AF != 0 {
		hn = hn + 1
		AE = AF
		goto j9
	}
	ho = bJ
	mW = mT
	mX = mU
	goto aK
j3:
	Aw = Au
	goto j4
j5:
	AD = AB
	goto j6
j7:
	mV = 0
	goto j8
jz:
	AL = AJ
	goto jA
jC:
	AP = mP
	goto jD
jG:
	AW = 0
	goto jH
jJ:
	A0 = AZ
	goto jK
jL:
	A2 = 3
	A3 = e + -3
	m5 = 0
	bK = A2
ka:
	m6 = *I(p.Add(a, base.MemoryEA(m, v(u(hi+m5<<2)), 0, 4)))
	m7 = aw + m6
	Nr = *I(p.Add(a, base.MemoryEA(m, v(u(m7+bK+-3)), 0, 4)))
	Ns = *I(p.Add(a, base.MemoryEA(m, v(u(g+-2+bK)), 0, 4)))
	if Nr != Ns {
		ht = bK
		goto aP
	}
	if u(f) < u(A3) {
		goto kb
	}
	bL = f
	dZ = m7
kc:
	if u(e+-1) <= u(bL) {
		bM = bL
		m9 = dZ
		goto aQ
	}
	Nt = i(*H(p.Add(a, base.MemoryEA(m, v(u(dZ)), 0, 2))))
	Nu = i(*H(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 2))))
	if Nt != Nu {
		bM = bL
		m9 = dZ
		goto aQ
	}
	Ba = 2
	bM = bL + Ba
	m9 = dZ + Ba
aQ:
	if u(e) <= u(bM) {
		Bb = bM
		goto kd
	}
	Nv = i(*B(p.Add(a, base.MemoryEA(m, v(u(m9)), 0, 1))))
	Nw = i(*B(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 1))))
	Bb = bM + base.B2i32(Nv == Nw)
kd:
	bN = Bb - f
aR:
	if u(bN) <= u(bK) {
		ht = bK
		goto aP
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4))) = N + A2 - m6
	if f+bN == e {
		na = bN
		goto aL
	}
	ht = bN
aP:
	Bc = m5 + 1
	if Bc != dY {
		m5 = Bc
		bK = ht
		goto ka
	}
	na = ht
	goto aL
kb:
	A4 = *I(p.Add(a, base.MemoryEA(m, v(u(m7)), 0, 4)))
	A5 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if A4 != A5 {
		goto ke
	}
	hs = 0
kf:
	A6 = aw + 4 + m6 + hs
	m8 = g + 5 + hs
	if u(A3) <= u(m8) {
		bL = m8
		dZ = A6
		goto kc
	}
	A7 = hs + 4
	A8 = *I(p.Add(a, base.MemoryEA(m, v(u(A6)), 0, 4)))
	A9 = *I(p.Add(a, base.MemoryEA(m, v(u(m8)), 0, 4)))
	if A8 == A9 {
		hs = A7
		goto kf
	}
	bN = i(u(base.I32_ctz(A9^A8))>>3) + A7
	goto aR
ke:
	bN = i(u(base.I32_ctz(A5^A4)) >> 3)
	goto aR
i6:
	Be = O - Bd
	goto i7
i8:
	Bh = Bf
	goto i9
ja:
	NO = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, v(u(c))+28)) = O
	d2 = i(u(NO*-1640531535^base.I32_wrap_i64(IX)) >> (uint(24-nc) % 32))
	goto jg
jb:
	if 4294967199 < u(d0) {
		nf = hv
		ng = hw
		goto kg
	}
	hy = 0
kh:
	Bi = d0 + hy
	Bj = 2
	Bk = hx + Bi&7<<(uint(Bj)%32)
	Bl = *I(p.Add(a, base.MemoryEA(m, v(u(Bk)), 0, 4)))
	NB = *I(p.Add(a, base.MemoryEA(m, v(u(ax+8+d0+hy)), 0, 4)))
	NC = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, u(Bk))) = i(u(NB*-1640531535^NC) >> (uint(24-nc) % 32))
	Bm = i(u(Bl)>>(uint(Bj)%32)) & 1073741760
	nd = hv + Bm
	Bn = 63
	Bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(nd)), 0, 1))))
	if Bo&Bn == 1 {
		goto ki
	}
	Bp = 0
kj:
	ne = Bp + (Bo+-1)&63
	*B(p.Add(a, u(nd))) = b(ne)
	*B(p.Add(a, base.MemoryEA(m, v(u(nd+ne)), 0, 1))) = b(Bl)
	Bq = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(hw+Bm<<(uint(Bq)%32)+ne<<(uint(Bq)%32))), 0, 4))) = Bi
	Br = hy + 1
	if Br != 96 {
		hy = Br
		goto kh
	}
	ND = *I(p.Add(a, v(u(c))+40))
	NE = *I(p.Add(a, v(u(c))+92))
	nf = ND
	ng = NE
kg:
	bO = O + -32
	Bs = g + 2
	Bt = ax + bO
	Bu = Bs - Bt + 1
	Bv = 8
	if u(Bu) < u(Bv) {
		goto kk
	}
	Bw = Bv
kl:
	if u(Bs) < u(Bt) {
		goto km
	}
	nh = Bw
kn:
	if u(bO+nh) <= u(bO) {
		hA = bO
		ni = nf
		nj = ng
		goto aI
	}
	NF = *I(p.Add(a, v(u(c))+36))
	NG = *I(p.Add(a, v(u(c))+80))
	hz = bO
	Bx = nh
ko:
	NH = *I(p.Add(a, base.MemoryEA(m, v(u(ax+hz)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(hx+hz&7<<2)), 0, 4))) = i(u(NH*-1640531535^NG) >> (uint(24-NF) % 32))
	By = Bx + -1
	if By != 0 {
		hz = hz + 1
		Bx = By
		goto ko
	}
	hA = bO
	ni = nf
	nj = ng
	goto aI
ki:
	Bp = Bn
	goto kj
kk:
	Bw = Bu
	goto kl
km:
	nh = 0
	goto kn
je:
	BF = BD
	goto jf
jh:
	BJ = nb
	goto ji
jl:
	BQ = base.I32_ctz(BP)
	goto jm
jo:
	BU = BT
	goto jp
jq:
	BW = 3
	BX = e + -3
	nq = 0
	bP = BW
kp:
	nr = *I(p.Add(a, base.MemoryEA(m, v(u(hu+nq<<2)), 0, 4)))
	ns = ax + nr
	NR = *I(p.Add(a, base.MemoryEA(m, v(u(ns+bP+-3)), 0, 4)))
	NS = *I(p.Add(a, base.MemoryEA(m, v(u(g+-2+bP)), 0, 4)))
	if NR != NS {
		hF = bP
		goto aS
	}
	if u(f) < u(BX) {
		goto kq
	}
	bQ = f
	d5 = ns
kr:
	if u(e+-1) <= u(bQ) {
		bR = bQ
		nu = d5
		goto aT
	}
	NT = i(*H(p.Add(a, base.MemoryEA(m, v(u(d5)), 0, 2))))
	NU = i(*H(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 2))))
	if NT != NU {
		bR = bQ
		nu = d5
		goto aT
	}
	B4 = 2
	bR = bQ + B4
	nu = d5 + B4
aT:
	if u(e) <= u(bR) {
		B5 = bR
		goto ks
	}
	NV = i(*B(p.Add(a, base.MemoryEA(m, v(u(nu)), 0, 1))))
	NW = i(*B(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 1))))
	B5 = bR + base.B2i32(NV == NW)
ks:
	bS = B5 - f
aU:
	if u(bS) <= u(bP) {
		hF = bP
		goto aS
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4))) = O + BW - nr
	if f+bS == e {
		nv = bS
		goto aJ
	}
	hF = bS
aS:
	B6 = nq + 1
	if B6 != d4 {
		nq = B6
		bP = hF
		goto kp
	}
	nv = hF
	goto aJ
kq:
	BY = *I(p.Add(a, base.MemoryEA(m, v(u(ns)), 0, 4)))
	BZ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if BY != BZ {
		goto kt
	}
	hE = 0
ku:
	B0 = ax + 4 + nr + hE
	nt = g + 5 + hE
	if u(BX) <= u(nt) {
		bQ = nt
		d5 = B0
		goto kr
	}
	B1 = hE + 4
	B2 = *I(p.Add(a, base.MemoryEA(m, v(u(B0)), 0, 4)))
	B3 = *I(p.Add(a, base.MemoryEA(m, v(u(nt)), 0, 4)))
	if B2 == B3 {
		hE = B1
		goto ku
	}
	bS = i(u(base.I32_ctz(B3^B2))>>3) + B1
	goto aU
kt:
	bS = i(u(base.I32_ctz(BZ^BY)) >> 3)
	goto aU
iK:
	Ox = m.G0
	h3 = Ox - 256
	m.G0 = h3
	aA = *I(p.Add(a, v(u(c))+4))
	R = f - aA
	Oy = *I(p.Add(a, v(u(c))+184))
	DV = i(1) << (uint(Oy) % 32)
	od = *I(p.Add(a, v(u(c))+16))
	if u(DV) < u(R-od) {
		goto kv
	}
	DW = od
kw:
	Oz = *I(p.Add(a, v(u(c))+24))
	DX = *I(p.Add(a, v(u(c))+196))
	DY = 6
	if u(DX) < u(DY) {
		goto kx
	}
	DZ = DY
ky:
	I6 = *J(p.Add(a, v(u(c))+80))
	oe = *I(p.Add(a, v(u(c))+36))
	h4 = *I(p.Add(a, v(u(c))+40))
	h5 = *I(p.Add(a, v(u(c))+92))
	OA = *I(p.Add(a, v(u(c))+220))
	if OA != 0 {
		goto kz
	}
	h6 = c + 44
	ej = *I(p.Add(a, v(u(c))+28))
	if 385 <= u(R-ej) {
		goto kA
	}
	h9 = ej
	ok = h4
	ol = h5
aV:
	if u(R) <= u(h9) {
		goto kB
	}
	OE = *I(p.Add(a, v(u(c))+4))
	OF = *I(p.Add(a, v(u(c))+36))
	ek = h9
kC:
	Eh = 2
	Ei = h6 + ek&7<<(uint(Eh)%32)
	Ej = *I(p.Add(a, base.MemoryEA(m, v(u(Ei)), 0, 4)))
	RF = *J(p.Add(a, base.MemoryEA(m, v(u(OE+8+ek)), 0, 8)))
	RG = *J(p.Add(a, v(u(c))+80))
	RH = j(v(RF*-3523014627271114752^RG) >> (uint(base.I64_extend_i32_u(56-OF)) % 64))
	*U(p.Add(a, u(Ei))) = u(RH)
	Ek = i(u(Ej)>>(uint(Eh)%32)) & 1073741760
	om = ok + Ek
	El = 63
	Em = i(*B(p.Add(a, base.MemoryEA(m, v(u(om)), 0, 1))))
	if Em&El == 1 {
		goto kD
	}
	En = 0
kE:
	on = En + (Em+-1)&63
	*B(p.Add(a, u(om))) = b(on)
	*B(p.Add(a, base.MemoryEA(m, v(u(om+on)), 0, 1))) = b(Ej)
	Eo = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ol+Ek<<(uint(Eo)%32)+on<<(uint(Eo)%32))), 0, 4))) = ek
	Ep = ek + 1
	if u(Ep) < u(R) {
		ek = Ep
		goto kC
	}
kB:
	*I(p.Add(a, v(u(c))+28)) = R
	Eq = h6 + R&7<<2
	OG = *I(p.Add(a, base.MemoryEA(m, v(u(Eq)), 0, 4)))
	RI = *J(p.Add(a, base.MemoryEA(m, v(u(aA+R)), 8, 8)))
	RJ = j(v(RI*-3523014627271114752^I6) >> (uint(base.I64_extend_i32_u(56-oe)) % 64))
	*U(p.Add(a, u(Eq))) = u(RJ)
	el = OG
kF:
	if Oz != 0 {
		goto kG
	}
	Er = DW
kH:
	OH = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, v(u(c))+88)) = OH + el
	Es = i(u(el)>>2) & 1073741760
	ia = h4 + Es
	ib = i(*B(p.Add(a, base.MemoryEA(m, v(u(ia)), 0, 1))))
	oo = 68
	I7 = 0
kI:
	OI = *I(p.Add(a, base.MemoryEA(m, v(u(ia+oo+-8)), 0, 4)))
	Et = OI ^ el&255*16843009
	Eu = -2139062144
	p9 = I7<<4 | base.I64_extend_i32_u(i(u((Et|Eu+-16843009|Et)&Eu*2113665)>>28))
	Ev = oo + -4
	if 7 < u(Ev) {
		oo = Ev
		I7 = p9
		goto kI
	}
	Ew = h5 + Es<<2
	if p9 == -1 {
		en = 0
		goto w
	}
	em = 0
	ff = base.I64_rotr(p9^-1, base.I64_extend_i32_u(ib))
	op = i(1) << (uint(DZ) % 32)
kJ:
	Ex = base.I32_wrap_i64(ff)
	if Ex != 0 {
		goto kK
	}
	Ey = base.I32_ctz(base.I32_wrap_i64(j(v(ff)>>32))) ^ 32
kL:
	Ez = (Ey + ib) & 63
	if Ez == 0 {
		ic = em
		oq = op
		goto kM
	}
	EA = *I(p.Add(a, base.MemoryEA(m, v(u(Ew+Ez<<2)), 0, 4)))
	if u(EA) < u(Er) {
		en = em
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h3+em<<2)), 0, 4))) = EA
	ic = em + 1
	oq = op + -1
kM:
	I8 = (ff + -1) & ff
	if I8 == 0 {
		en = ic
		goto w
	}
	if oq != 0 {
		em = ic
		ff = I8
		op = oq
		goto kJ
	}
	en = ic
w:
	EB = 63
	if ib&EB == 1 {
		goto kN
	}
	EC = 0
kO:
	or = EC + (ib+-1)&63
	*B(p.Add(a, u(ia))) = b(or)
	*B(p.Add(a, base.MemoryEA(m, v(u(ia+or)), 0, 1))) = b(el)
	ED = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = ED + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(Ew+or<<2)), 0, 4))) = ED
	if en != 0 {
		goto kP
	}
	ox = 3
aW:
	m.G0 = h3 + 256
	s = ox
	goto b
iJ:
	Of = m.G0
	hR = Of - 256
	m.G0 = hR
	az = *I(p.Add(a, v(u(c))+4))
	Q = f - az
	Og = *I(p.Add(a, v(u(c))+184))
	C3 = i(1) << (uint(Og) % 32)
	nR = *I(p.Add(a, v(u(c))+16))
	if u(C3) < u(Q-nR) {
		goto kQ
	}
	C4 = nR
kR:
	Oh = *I(p.Add(a, v(u(c))+24))
	C5 = *I(p.Add(a, v(u(c))+196))
	C6 = 5
	if u(C5) < u(C6) {
		goto kS
	}
	C7 = C6
kT:
	I4 = *J(p.Add(a, v(u(c))+80))
	nS = *I(p.Add(a, v(u(c))+36))
	hS = *I(p.Add(a, v(u(c))+40))
	hT = *I(p.Add(a, v(u(c))+92))
	Oi = *I(p.Add(a, v(u(c))+220))
	if Oi != 0 {
		goto kU
	}
	hU = c + 44
	ed = *I(p.Add(a, v(u(c))+28))
	if 385 <= u(Q-ed) {
		goto kV
	}
	hX = ed
	nY = hS
	nZ = hT
aX:
	if u(Q) <= u(hX) {
		goto kW
	}
	Om = *I(p.Add(a, v(u(c))+4))
	On = *I(p.Add(a, v(u(c))+36))
	ee = hX
kX:
	Do = hU + ee&7<<2
	Dp = *I(p.Add(a, base.MemoryEA(m, v(u(Do)), 0, 4)))
	Rt = *J(p.Add(a, base.MemoryEA(m, v(u(Om+8+ee)), 0, 8)))
	Ru = *J(p.Add(a, v(u(c))+80))
	Rv = j(v(Rt*-3523014627271114752^Ru) >> (uint(base.I64_extend_i32_u(56-On)) % 64))
	*U(p.Add(a, u(Do))) = u(Rv)
	Dq = i(u(Dp)>>3) & 536870880
	n0 = nY + Dq
	Dr = 31
	Ds = i(*B(p.Add(a, base.MemoryEA(m, v(u(n0)), 0, 1))))
	if Ds&Dr == 1 {
		goto kY
	}
	Dt = 0
kZ:
	n1 = Dt + (Ds+-1)&31
	*B(p.Add(a, u(n0))) = b(n1)
	*B(p.Add(a, base.MemoryEA(m, v(u(n0+n1)), 0, 1))) = b(Dp)
	Du = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(nZ+Dq<<(uint(Du)%32)+n1<<(uint(Du)%32))), 0, 4))) = ee
	Dv = ee + 1
	if u(Dv) < u(Q) {
		ee = Dv
		goto kX
	}
kW:
	*I(p.Add(a, v(u(c))+28)) = Q
	Dw = hU + Q&7<<2
	Oo = *I(p.Add(a, base.MemoryEA(m, v(u(Dw)), 0, 4)))
	Rw = *J(p.Add(a, base.MemoryEA(m, v(u(az+Q)), 8, 8)))
	Rx = j(v(Rw*-3523014627271114752^I4) >> (uint(base.I64_extend_i32_u(56-nS)) % 64))
	*U(p.Add(a, u(Dw))) = u(Rx)
	ef = Oo
k0:
	if Oh != 0 {
		goto k1
	}
	Dx = C4
k2:
	Op = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, v(u(c))+88)) = Op + ef
	Dy = i(u(ef)>>3) & 536870880
	hY = hS + Dy
	hZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(hY)), 0, 1))))
	n2 = 36
	Dz = 0
k3:
	Oq = *I(p.Add(a, base.MemoryEA(m, v(u(hY+n2+-8)), 0, 4)))
	DA = Oq ^ ef&255*16843009
	DB = -2139062144
	n3 = Dz<<4 | i(u((DA|DB+-16843009|DA)&DB*2113665)>>28)
	DC = n2 + -4
	if 7 < u(DC) {
		n2 = DC
		Dz = n3
		goto k3
	}
	DD = hT + Dy<<2
	if n3 == -1 {
		eh = 0
		goto x
	}
	eg = 0
	fe = base.I64_extend_i32_u(base.I32_rotr(n3^-1, hZ))
	n4 = i(1) << (uint(C7) % 32)
k4:
	if fe == 0 {
		goto k5
	}
	DE = base.I32_ctz(base.I32_wrap_i64(fe))
k6:
	DF = (DE + hZ) & 31
	if DF == 0 {
		h0 = eg
		n5 = n4
		goto k7
	}
	DG = *I(p.Add(a, base.MemoryEA(m, v(u(DD+DF<<2)), 0, 4)))
	if u(DG) < u(Dx) {
		eh = eg
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(hR+eg<<2)), 0, 4))) = DG
	h0 = eg + 1
	n5 = n4 + -1
k7:
	I5 = (fe + -1) & fe
	if I5 == 0 {
		eh = h0
		goto x
	}
	if n5 != 0 {
		eg = h0
		fe = I5
		n4 = n5
		goto k4
	}
	eh = h0
x:
	DH = 31
	if hZ&DH == 1 {
		goto k8
	}
	DI = 0
k9:
	n6 = DI + (hZ+-1)&31
	*B(p.Add(a, u(hY))) = b(n6)
	*B(p.Add(a, base.MemoryEA(m, v(u(hY+n6)), 0, 1))) = b(ef)
	DJ = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = DJ + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(DD+n6<<2)), 0, 4))) = DJ
	if eh != 0 {
		goto la
	}
	oc = 3
aY:
	m.G0 = hR + 256
	s = oc
	goto b
iL:
	B8 = P - B7
	goto iM
iN:
	Cb = B9
	goto iO
iP:
	*I(p.Add(a, v(u(c))+28)) = P
	Rm = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	d8 = base.I32_wrap_i64(j(v(Rm*-3523014627271114752^I0) >> (uint(base.I64_extend_i32_u(56-nx)) % 64)))
	goto iV
iQ:
	if 4294967199 < u(d6) {
		nA = hH
		nB = hI
		goto lb
	}
	hK = 0
lc:
	Cc = d6 + hK
	Cd = hJ + Cc&7<<2
	Ce = *I(p.Add(a, base.MemoryEA(m, v(u(Cd)), 0, 4)))
	Rb = *J(p.Add(a, base.MemoryEA(m, v(u(ay+8+d6+hK)), 0, 8)))
	Rc = *J(p.Add(a, v(u(c))+80))
	Rd = j(v(Rb*-3523014627271114752^Rc) >> (uint(base.I64_extend_i32_u(56-nx)) % 64))
	*U(p.Add(a, u(Cd))) = u(Rd)
	Cf = i(u(Ce)>>4) & 268435440
	ny = hH + Cf
	Cg = 15
	Ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(ny)), 0, 1))))
	if Ch&Cg == 1 {
		goto ld
	}
	Ci = 0
le:
	nz = Ci + (Ch+-1)&15
	*B(p.Add(a, u(ny))) = b(nz)
	*B(p.Add(a, base.MemoryEA(m, v(u(ny+nz)), 0, 1))) = b(Ce)
	Cj = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(hI+Cf<<(uint(Cj)%32)+nz<<(uint(Cj)%32))), 0, 4))) = Cc
	Ck = hK + 1
	if Ck != 96 {
		hK = Ck
		goto lc
	}
	N1 = *I(p.Add(a, v(u(c))+40))
	N2 = *I(p.Add(a, v(u(c))+92))
	nA = N1
	nB = N2
lb:
	bT = P + -32
	Cl = g + 2
	Cm = ay + bT
	Cn = Cl - Cm + 1
	Co = 8
	if u(Cn) < u(Co) {
		goto lf
	}
	Cp = Co
lg:
	if u(Cl) < u(Cm) {
		goto lh
	}
	nC = Cp
li:
	if u(bT+nC) <= u(bT) {
		hM = bT
		nD = nA
		nE = nB
		goto aG
	}
	N3 = *I(p.Add(a, v(u(c))+36))
	Re = *J(p.Add(a, v(u(c))+80))
	hL = bT
	Cq = nC
lj:
	Rf = *J(p.Add(a, base.MemoryEA(m, v(u(ay+hL)), 0, 8)))
	Rg = j(v(Rf*-3523014627271114752^Re) >> (uint(base.I64_extend_i32_u(56-N3)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(hJ+hL&7<<2)), 0, 4))) = u(Rg)
	Cr = Cq + -1
	if Cr != 0 {
		hL = hL + 1
		Cq = Cr
		goto lj
	}
	hM = bT
	nD = nA
	nE = nB
	goto aG
ld:
	Ci = Cg
	goto le
lf:
	Cp = Cn
	goto lg
lh:
	nC = 0
	goto li
iT:
	Cx = Cv
	goto iU
iW:
	CB = nw
	goto iX
i0:
	CM = 0
	goto i1
i3:
	CQ = CP
	goto i4
i5:
	CS = 3
	CT = e + -3
	nL = 0
	bU = CS
lk:
	nM = *I(p.Add(a, base.MemoryEA(m, v(u(hG+nL<<2)), 0, 4)))
	nN = ay + nM
	N9 = *I(p.Add(a, base.MemoryEA(m, v(u(nN+bU+-3)), 0, 4)))
	Oa = *I(p.Add(a, base.MemoryEA(m, v(u(g+-2+bU)), 0, 4)))
	if N9 != Oa {
		hQ = bU
		goto aZ
	}
	if u(f) < u(CT) {
		goto ll
	}
	bV = f
	ec = nN
lm:
	if u(e+-1) <= u(bV) {
		bW = bV
		nP = ec
		goto a0
	}
	Ob = i(*H(p.Add(a, base.MemoryEA(m, v(u(ec)), 0, 2))))
	Oc = i(*H(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 2))))
	if Ob != Oc {
		bW = bV
		nP = ec
		goto a0
	}
	C0 = 2
	bW = bV + C0
	nP = ec + C0
a0:
	if u(e) <= u(bW) {
		C1 = bW
		goto ln
	}
	Od = i(*B(p.Add(a, base.MemoryEA(m, v(u(nP)), 0, 1))))
	Oe = i(*B(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 1))))
	C1 = bW + base.B2i32(Od == Oe)
ln:
	bX = C1 - f
a1:
	if u(bX) <= u(bU) {
		hQ = bU
		goto aZ
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4))) = P + CS - nM
	if f+bX == e {
		nQ = bX
		goto aH
	}
	hQ = bX
aZ:
	C2 = nL + 1
	if C2 != eb {
		nL = C2
		bU = hQ
		goto lk
	}
	nQ = hQ
	goto aH
ll:
	CU = *I(p.Add(a, base.MemoryEA(m, v(u(nN)), 0, 4)))
	CV = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if CU != CV {
		goto lo
	}
	hP = 0
lp:
	CW = ay + 4 + nM + hP
	nO = g + 5 + hP
	if u(CT) <= u(nO) {
		bV = nO
		ec = CW
		goto lm
	}
	CX = hP + 4
	CY = *I(p.Add(a, base.MemoryEA(m, v(u(CW)), 0, 4)))
	CZ = *I(p.Add(a, base.MemoryEA(m, v(u(nO)), 0, 4)))
	if CY == CZ {
		hP = CX
		goto lp
	}
	bX = i(u(base.I32_ctz(CZ^CY))>>3) + CX
	goto a1
lo:
	bX = i(u(base.I32_ctz(CV^CU)) >> 3)
	goto a1
kQ:
	C4 = Q - C3
	goto kR
kS:
	C7 = C5
	goto kT
kU:
	*I(p.Add(a, v(u(c))+28)) = Q
	Ry = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	ef = base.I32_wrap_i64(j(v(Ry*-3523014627271114752^I4) >> (uint(base.I64_extend_i32_u(56-nS)) % 64)))
	goto k0
kV:
	if 4294967199 < u(ed) {
		nV = hS
		nW = hT
		goto lq
	}
	hV = 0
lr:
	C8 = ed + hV
	C9 = hU + C8&7<<2
	Da = *I(p.Add(a, base.MemoryEA(m, v(u(C9)), 0, 4)))
	Rn = *J(p.Add(a, base.MemoryEA(m, v(u(az+8+ed+hV)), 0, 8)))
	Ro = *J(p.Add(a, v(u(c))+80))
	Rp = j(v(Rn*-3523014627271114752^Ro) >> (uint(base.I64_extend_i32_u(56-nS)) % 64))
	*U(p.Add(a, u(C9))) = u(Rp)
	Db = i(u(Da)>>3) & 536870880
	nT = hS + Db
	Dc = 31
	Dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(nT)), 0, 1))))
	if Dd&Dc == 1 {
		goto ls
	}
	De = 0
lt:
	nU = De + (Dd+-1)&31
	*B(p.Add(a, u(nT))) = b(nU)
	*B(p.Add(a, base.MemoryEA(m, v(u(nT+nU)), 0, 1))) = b(Da)
	Df = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(hT+Db<<(uint(Df)%32)+nU<<(uint(Df)%32))), 0, 4))) = C8
	Dg = hV + 1
	if Dg != 96 {
		hV = Dg
		goto lr
	}
	Oj = *I(p.Add(a, v(u(c))+40))
	Ok = *I(p.Add(a, v(u(c))+92))
	nV = Oj
	nW = Ok
lq:
	bY = Q + -32
	Dh = g + 2
	Di = az + bY
	Dj = Dh - Di + 1
	Dk = 8
	if u(Dj) < u(Dk) {
		goto lu
	}
	Dl = Dk
lv:
	if u(Dh) < u(Di) {
		goto lw
	}
	nX = Dl
lx:
	if u(bY+nX) <= u(bY) {
		hX = bY
		nY = nV
		nZ = nW
		goto aX
	}
	Ol = *I(p.Add(a, v(u(c))+36))
	Rq = *J(p.Add(a, v(u(c))+80))
	hW = bY
	Dm = nX
ly:
	Rr = *J(p.Add(a, base.MemoryEA(m, v(u(az+hW)), 0, 8)))
	Rs = j(v(Rr*-3523014627271114752^Rq) >> (uint(base.I64_extend_i32_u(56-Ol)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(hU+hW&7<<2)), 0, 4))) = u(Rs)
	Dn = Dm + -1
	if Dn != 0 {
		hW = hW + 1
		Dm = Dn
		goto ly
	}
	hX = bY
	nY = nV
	nZ = nW
	goto aX
ls:
	De = Dc
	goto lt
lu:
	Dl = Dj
	goto lv
lw:
	nX = 0
	goto lx
kY:
	Dt = Dr
	goto kZ
k1:
	Dx = nR
	goto k2
k5:
	DE = 0
	goto k6
k8:
	DI = DH
	goto k9
la:
	DK = 3
	DL = e + -3
	n7 = 0
	bZ = DK
lz:
	n8 = *I(p.Add(a, base.MemoryEA(m, v(u(hR+n7<<2)), 0, 4)))
	n9 = az + n8
	Or = *I(p.Add(a, base.MemoryEA(m, v(u(n9+bZ+-3)), 0, 4)))
	Os = *I(p.Add(a, base.MemoryEA(m, v(u(g+-2+bZ)), 0, 4)))
	if Or != Os {
		h2 = bZ
		goto a2
	}
	if u(f) < u(DL) {
		goto lA
	}
	b0 = f
	ei = n9
lB:
	if u(e+-1) <= u(b0) {
		b1 = b0
		ob = ei
		goto a3
	}
	Ot = i(*H(p.Add(a, base.MemoryEA(m, v(u(ei)), 0, 2))))
	Ou = i(*H(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 2))))
	if Ot != Ou {
		b1 = b0
		ob = ei
		goto a3
	}
	DS = 2
	b1 = b0 + DS
	ob = ei + DS
a3:
	if u(e) <= u(b1) {
		DT = b1
		goto lC
	}
	Ov = i(*B(p.Add(a, base.MemoryEA(m, v(u(ob)), 0, 1))))
	Ow = i(*B(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 1))))
	DT = b1 + base.B2i32(Ov == Ow)
lC:
	b2 = DT - f
a4:
	if u(b2) <= u(bZ) {
		h2 = bZ
		goto a2
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4))) = Q + DK - n8
	if f+b2 == e {
		oc = b2
		goto aY
	}
	h2 = b2
a2:
	DU = n7 + 1
	if DU != eh {
		n7 = DU
		bZ = h2
		goto lz
	}
	oc = h2
	goto aY
lA:
	DM = *I(p.Add(a, base.MemoryEA(m, v(u(n9)), 0, 4)))
	DN = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if DM != DN {
		goto lD
	}
	h1 = 0
lE:
	DO = az + 4 + n8 + h1
	oa = g + 5 + h1
	if u(DL) <= u(oa) {
		b0 = oa
		ei = DO
		goto lB
	}
	DP = h1 + 4
	DQ = *I(p.Add(a, base.MemoryEA(m, v(u(DO)), 0, 4)))
	DR = *I(p.Add(a, base.MemoryEA(m, v(u(oa)), 0, 4)))
	if DQ == DR {
		h1 = DP
		goto lE
	}
	b2 = i(u(base.I32_ctz(DR^DQ))>>3) + DP
	goto a4
lD:
	b2 = i(u(base.I32_ctz(DN^DM)) >> 3)
	goto a4
kv:
	DW = R - DV
	goto kw
kx:
	DZ = DX
	goto ky
kz:
	*I(p.Add(a, v(u(c))+28)) = R
	RK = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	el = base.I32_wrap_i64(j(v(RK*-3523014627271114752^I6) >> (uint(base.I64_extend_i32_u(56-oe)) % 64)))
	goto kF
kA:
	if 4294967199 < u(ej) {
		oh = h4
		oi = h5
		goto lF
	}
	h7 = 0
lG:
	D0 = ej + h7
	D1 = 2
	D2 = h6 + D0&7<<(uint(D1)%32)
	D3 = *I(p.Add(a, base.MemoryEA(m, v(u(D2)), 0, 4)))
	Rz = *J(p.Add(a, base.MemoryEA(m, v(u(aA+8+ej+h7)), 0, 8)))
	RA = *J(p.Add(a, v(u(c))+80))
	RB = j(v(Rz*-3523014627271114752^RA) >> (uint(base.I64_extend_i32_u(56-oe)) % 64))
	*U(p.Add(a, u(D2))) = u(RB)
	D4 = i(u(D3)>>(uint(D1)%32)) & 1073741760
	of = h4 + D4
	D5 = 63
	D6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(of)), 0, 1))))
	if D6&D5 == 1 {
		goto lH
	}
	D7 = 0
lI:
	og = D7 + (D6+-1)&63
	*B(p.Add(a, u(of))) = b(og)
	*B(p.Add(a, base.MemoryEA(m, v(u(of+og)), 0, 1))) = b(D3)
	D8 = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(h5+D4<<(uint(D8)%32)+og<<(uint(D8)%32))), 0, 4))) = D0
	D9 = h7 + 1
	if D9 != 96 {
		h7 = D9
		goto lG
	}
	OB = *I(p.Add(a, v(u(c))+40))
	OC = *I(p.Add(a, v(u(c))+92))
	oh = OB
	oi = OC
lF:
	b3 = R + -32
	Ea = g + 2
	Eb = aA + b3
	Ec = Ea - Eb + 1
	Ed = 8
	if u(Ec) < u(Ed) {
		goto lJ
	}
	Ee = Ed
lK:
	if u(Ea) < u(Eb) {
		goto lL
	}
	oj = Ee
lM:
	if u(b3+oj) <= u(b3) {
		h9 = b3
		ok = oh
		ol = oi
		goto aV
	}
	OD = *I(p.Add(a, v(u(c))+36))
	RC = *J(p.Add(a, v(u(c))+80))
	h8 = b3
	Ef = oj
lN:
	RD = *J(p.Add(a, base.MemoryEA(m, v(u(aA+h8)), 0, 8)))
	RE = j(v(RD*-3523014627271114752^RC) >> (uint(base.I64_extend_i32_u(56-OD)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(h6+h8&7<<2)), 0, 4))) = u(RE)
	Eg = Ef + -1
	if Eg != 0 {
		h8 = h8 + 1
		Ef = Eg
		goto lN
	}
	h9 = b3
	ok = oh
	ol = oi
	goto aV
lH:
	D7 = D5
	goto lI
lJ:
	Ee = Ec
	goto lK
lL:
	oj = 0
	goto lM
kD:
	En = El
	goto kE
kG:
	Er = od
	goto kH
kK:
	Ey = base.I32_ctz(Ex)
	goto kL
kN:
	EC = EB
	goto kO
kP:
	EE = 3
	EF = e + -3
	os = 0
	b4 = EE
lO:
	ot = *I(p.Add(a, base.MemoryEA(m, v(u(h3+os<<2)), 0, 4)))
	ou = aA + ot
	OJ = *I(p.Add(a, base.MemoryEA(m, v(u(ou+b4+-3)), 0, 4)))
	OK = *I(p.Add(a, base.MemoryEA(m, v(u(g+-2+b4)), 0, 4)))
	if OJ != OK {
		ie = b4
		goto a5
	}
	if u(f) < u(EF) {
		goto lP
	}
	b5 = f
	eo = ou
lQ:
	if u(e+-1) <= u(b5) {
		b6 = b5
		ow = eo
		goto a6
	}
	OL = i(*H(p.Add(a, base.MemoryEA(m, v(u(eo)), 0, 2))))
	OM = i(*H(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 2))))
	if OL != OM {
		b6 = b5
		ow = eo
		goto a6
	}
	EM = 2
	b6 = b5 + EM
	ow = eo + EM
a6:
	if u(e) <= u(b6) {
		EN = b6
		goto lR
	}
	ON = i(*B(p.Add(a, base.MemoryEA(m, v(u(ow)), 0, 1))))
	OO = i(*B(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 1))))
	EN = b6 + base.B2i32(ON == OO)
lR:
	b7 = EN - f
a7:
	if u(b7) <= u(b4) {
		ie = b4
		goto a5
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4))) = R + EE - ot
	if f+b7 == e {
		ox = b7
		goto aW
	}
	ie = b7
a5:
	EO = os + 1
	if EO != en {
		os = EO
		b4 = ie
		goto lO
	}
	ox = ie
	goto aW
lP:
	EG = *I(p.Add(a, base.MemoryEA(m, v(u(ou)), 0, 4)))
	EH = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if EG != EH {
		goto lS
	}
	id = 0
lT:
	EI = aA + 4 + ot + id
	ov = g + 5 + id
	if u(EF) <= u(ov) {
		b5 = ov
		eo = EI
		goto lQ
	}
	EJ = id + 4
	EK = *I(p.Add(a, base.MemoryEA(m, v(u(EI)), 0, 4)))
	EL = *I(p.Add(a, base.MemoryEA(m, v(u(ov)), 0, 4)))
	if EK == EL {
		id = EJ
		goto lT
	}
	b7 = i(u(base.I32_ctz(EL^EK))>>3) + EJ
	goto a7
lS:
	b7 = i(u(base.I32_ctz(EH^EG)) >> 3)
	goto a7
in:
	Pp = m.G0
	iD = Pp - 256
	m.G0 = iD
	aD = *I(p.Add(a, v(u(c))+4))
	V = f - aD
	Pq = *I(p.Add(a, v(u(c))+184))
	GD = i(1) << (uint(Pq) % 32)
	pf = *I(p.Add(a, v(u(c))+16))
	if u(GD) < u(V-pf) {
		goto lU
	}
	GE = pf
lV:
	Pr = *I(p.Add(a, v(u(c))+24))
	GF = *I(p.Add(a, v(u(c))+196))
	GG = 6
	if u(GF) < u(GG) {
		goto lW
	}
	GH = GG
lX:
	Jf = *J(p.Add(a, v(u(c))+80))
	pg = *I(p.Add(a, v(u(c))+36))
	iE = *I(p.Add(a, v(u(c))+40))
	iF = *I(p.Add(a, v(u(c))+92))
	Ps = *I(p.Add(a, v(u(c))+220))
	if Ps != 0 {
		goto lY
	}
	iG = c + 44
	eC = *I(p.Add(a, v(u(c))+28))
	if 385 <= u(V-eC) {
		goto lZ
	}
	iJ = eC
	pm = iE
	pn = iF
a8:
	if u(V) <= u(iJ) {
		goto l0
	}
	Pw = *I(p.Add(a, v(u(c))+4))
	Px = *I(p.Add(a, v(u(c))+36))
	eD = iJ
l1:
	GZ = 2
	G1 = iG + eD&7<<(uint(GZ)%32)
	G2 = *I(p.Add(a, base.MemoryEA(m, v(u(G1)), 0, 4)))
	Sf = *J(p.Add(a, base.MemoryEA(m, v(u(Pw+8+eD)), 0, 8)))
	Sg = *J(p.Add(a, v(u(c))+80))
	Sh = j(v(Sf*-3523014627193847808^Sg) >> (uint(base.I64_extend_i32_u(56-Px)) % 64))
	*U(p.Add(a, u(G1))) = u(Sh)
	G3 = i(u(G2)>>(uint(GZ)%32)) & 1073741760
	po = pm + G3
	G4 = 63
	G5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(po)), 0, 1))))
	if G5&G4 == 1 {
		goto l2
	}
	G6 = 0
l3:
	pp = G6 + (G5+-1)&63
	*B(p.Add(a, u(po))) = b(pp)
	*B(p.Add(a, base.MemoryEA(m, v(u(po+pp)), 0, 1))) = b(G2)
	G7 = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(pn+G3<<(uint(G7)%32)+pp<<(uint(G7)%32))), 0, 4))) = eD
	G8 = eD + 1
	if u(G8) < u(V) {
		eD = G8
		goto l1
	}
l0:
	*I(p.Add(a, v(u(c))+28)) = V
	G9 = iG + V&7<<2
	Py = *I(p.Add(a, base.MemoryEA(m, v(u(G9)), 0, 4)))
	Si = *J(p.Add(a, base.MemoryEA(m, v(u(aD+V)), 8, 8)))
	Sj = j(v(Si*-3523014627193847808^Jf) >> (uint(base.I64_extend_i32_u(56-pg)) % 64))
	*U(p.Add(a, u(G9))) = u(Sj)
	eE = Py
l4:
	if Pr != 0 {
		goto l5
	}
	Ha = GE
l6:
	Pz = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, v(u(c))+88)) = Pz + eE
	Hb = i(u(eE)>>2) & 1073741760
	iK = iE + Hb
	iL = i(*B(p.Add(a, base.MemoryEA(m, v(u(iK)), 0, 1))))
	pq = 68
	Jg = 0
l7:
	PA = *I(p.Add(a, base.MemoryEA(m, v(u(iK+pq+-8)), 0, 4)))
	Hc = PA ^ eE&255*16843009
	Hd = -2139062144
	qa = Jg<<4 | base.I64_extend_i32_u(i(u((Hc|Hd+-16843009|Hc)&Hd*2113665)>>28))
	He = pq + -4
	if 7 < u(He) {
		pq = He
		Jg = qa
		goto l7
	}
	Hf = iF + Hb<<2
	if qa == -1 {
		eG = 0
		goto y
	}
	eF = 0
	fi = base.I64_rotr(qa^-1, base.I64_extend_i32_u(iL))
	pr = i(1) << (uint(GH) % 32)
l8:
	Hg = base.I32_wrap_i64(fi)
	if Hg != 0 {
		goto l9
	}
	Hh = base.I32_ctz(base.I32_wrap_i64(j(v(fi)>>32))) ^ 32
ma:
	Hi = (Hh + iL) & 63
	if Hi == 0 {
		iM = eF
		ps = pr
		goto mb
	}
	Hj = *I(p.Add(a, base.MemoryEA(m, v(u(Hf+Hi<<2)), 0, 4)))
	if u(Hj) < u(Ha) {
		eG = eF
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(iD+eF<<2)), 0, 4))) = Hj
	iM = eF + 1
	ps = pr + -1
mb:
	Jh = (fi + -1) & fi
	if Jh == 0 {
		eG = iM
		goto y
	}
	if ps != 0 {
		eF = iM
		fi = Jh
		pr = ps
		goto l8
	}
	eG = iM
y:
	Hk = 63
	if iL&Hk == 1 {
		goto mc
	}
	Hl = 0
md:
	pt = Hl + (iL+-1)&63
	*B(p.Add(a, u(iK))) = b(pt)
	*B(p.Add(a, base.MemoryEA(m, v(u(iK+pt)), 0, 1))) = b(eE)
	Hm = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = Hm + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(Hf+pt<<2)), 0, 4))) = Hm
	if eG != 0 {
		goto me
	}
	pz = 3
a9:
	m.G0 = iD + 256
	s = pz
	goto b
im:
	O7 = m.G0
	ir = O7 - 256
	m.G0 = ir
	aC = *I(p.Add(a, v(u(c))+4))
	T = f - aC
	O8 = *I(p.Add(a, v(u(c))+184))
	FL = i(1) << (uint(O8) % 32)
	oT = *I(p.Add(a, v(u(c))+16))
	if u(FL) < u(T-oT) {
		goto mf
	}
	FM = oT
mg:
	O9 = *I(p.Add(a, v(u(c))+24))
	FN = *I(p.Add(a, v(u(c))+196))
	FO = 5
	if u(FN) < u(FO) {
		goto mh
	}
	FP = FO
mi:
	Jd = *J(p.Add(a, v(u(c))+80))
	oU = *I(p.Add(a, v(u(c))+36))
	is = *I(p.Add(a, v(u(c))+40))
	it = *I(p.Add(a, v(u(c))+92))
	Pa = *I(p.Add(a, v(u(c))+220))
	if Pa != 0 {
		goto mj
	}
	iu = c + 44
	ew = *I(p.Add(a, v(u(c))+28))
	if 385 <= u(T-ew) {
		goto mk
	}
	ix = ew
	o0 = is
	o1 = it
ba:
	if u(T) <= u(ix) {
		goto ml
	}
	Pe = *I(p.Add(a, v(u(c))+4))
	Pf = *I(p.Add(a, v(u(c))+36))
	ex = ix
mm:
	F6 = iu + ex&7<<2
	F7 = *I(p.Add(a, base.MemoryEA(m, v(u(F6)), 0, 4)))
	R3 = *J(p.Add(a, base.MemoryEA(m, v(u(Pe+8+ex)), 0, 8)))
	R4 = *J(p.Add(a, v(u(c))+80))
	R5 = j(v(R3*-3523014627193847808^R4) >> (uint(base.I64_extend_i32_u(56-Pf)) % 64))
	*U(p.Add(a, u(F6))) = u(R5)
	F8 = i(u(F7)>>3) & 536870880
	o2 = o0 + F8
	F9 = 31
	Ga = i(*B(p.Add(a, base.MemoryEA(m, v(u(o2)), 0, 1))))
	if Ga&F9 == 1 {
		goto mn
	}
	Gb = 0
mo:
	o3 = Gb + (Ga+-1)&31
	*B(p.Add(a, u(o2))) = b(o3)
	*B(p.Add(a, base.MemoryEA(m, v(u(o2+o3)), 0, 1))) = b(F7)
	Gc = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(o1+F8<<(uint(Gc)%32)+o3<<(uint(Gc)%32))), 0, 4))) = ex
	Gd = ex + 1
	if u(Gd) < u(T) {
		ex = Gd
		goto mm
	}
ml:
	*I(p.Add(a, v(u(c))+28)) = T
	Ge = iu + T&7<<2
	Pg = *I(p.Add(a, base.MemoryEA(m, v(u(Ge)), 0, 4)))
	R6 = *J(p.Add(a, base.MemoryEA(m, v(u(aC+T)), 8, 8)))
	R7 = j(v(R6*-3523014627193847808^Jd) >> (uint(base.I64_extend_i32_u(56-oU)) % 64))
	*U(p.Add(a, u(Ge))) = u(R7)
	ey = Pg
mp:
	if O9 != 0 {
		goto mq
	}
	Gf = FM
mr:
	Ph = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, v(u(c))+88)) = Ph + ey
	Gg = i(u(ey)>>3) & 536870880
	iy = is + Gg
	iz = i(*B(p.Add(a, base.MemoryEA(m, v(u(iy)), 0, 1))))
	o4 = 36
	Gh = 0
ms:
	Pi = *I(p.Add(a, base.MemoryEA(m, v(u(iy+o4+-8)), 0, 4)))
	Gi = Pi ^ ey&255*16843009
	Gj = -2139062144
	o5 = Gh<<4 | i(u((Gi|Gj+-16843009|Gi)&Gj*2113665)>>28)
	Gk = o4 + -4
	if 7 < u(Gk) {
		o4 = Gk
		Gh = o5
		goto ms
	}
	Gl = it + Gg<<2
	if o5 == -1 {
		eA = 0
		goto z
	}
	ez = 0
	fh = base.I64_extend_i32_u(base.I32_rotr(o5^-1, iz))
	o6 = i(1) << (uint(FP) % 32)
mt:
	if fh == 0 {
		goto mu
	}
	Gm = base.I32_ctz(base.I32_wrap_i64(fh))
mv:
	Gn = (Gm + iz) & 31
	if Gn == 0 {
		iA = ez
		o7 = o6
		goto mw
	}
	Go = *I(p.Add(a, base.MemoryEA(m, v(u(Gl+Gn<<2)), 0, 4)))
	if u(Go) < u(Gf) {
		eA = ez
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ir+ez<<2)), 0, 4))) = Go
	iA = ez + 1
	o7 = o6 + -1
mw:
	Je = (fh + -1) & fh
	if Je == 0 {
		eA = iA
		goto z
	}
	if o7 != 0 {
		ez = iA
		fh = Je
		o6 = o7
		goto mt
	}
	eA = iA
z:
	Gp = 31
	if iz&Gp == 1 {
		goto mx
	}
	Gq = 0
my:
	o8 = Gq + (iz+-1)&31
	*B(p.Add(a, u(iy))) = b(o8)
	*B(p.Add(a, base.MemoryEA(m, v(u(iy+o8)), 0, 1))) = b(ey)
	Gr = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = Gr + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(Gl+o8<<2)), 0, 4))) = Gr
	if eA != 0 {
		goto mz
	}
	pe = 3
bb:
	m.G0 = ir + 256
	s = pe
	goto b
io:
	EQ = S - EP
	goto ip
iq:
	ET = ER
	goto ir
is:
	*I(p.Add(a, v(u(c))+28)) = S
	RW = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	er = base.I32_wrap_i64(j(v(RW*-3523014627193847808^I9) >> (uint(base.I64_extend_i32_u(56-oz)) % 64)))
	goto iy
it:
	if 4294967199 < u(ep) {
		oC = ih
		oD = ii
		goto mA
	}
	ik = 0
mB:
	EU = ep + ik
	EV = ij + EU&7<<2
	EW = *I(p.Add(a, base.MemoryEA(m, v(u(EV)), 0, 4)))
	RL = *J(p.Add(a, base.MemoryEA(m, v(u(aB+8+ep+ik)), 0, 8)))
	RM = *J(p.Add(a, v(u(c))+80))
	RN = j(v(RL*-3523014627193847808^RM) >> (uint(base.I64_extend_i32_u(56-oz)) % 64))
	*U(p.Add(a, u(EV))) = u(RN)
	EX = i(u(EW)>>4) & 268435440
	oA = ih + EX
	EY = 15
	EZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(oA)), 0, 1))))
	if EZ&EY == 1 {
		goto mC
	}
	E0 = 0
mD:
	oB = E0 + (EZ+-1)&15
	*B(p.Add(a, u(oA))) = b(oB)
	*B(p.Add(a, base.MemoryEA(m, v(u(oA+oB)), 0, 1))) = b(EW)
	E1 = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ii+EX<<(uint(E1)%32)+oB<<(uint(E1)%32))), 0, 4))) = EU
	E2 = ik + 1
	if E2 != 96 {
		ik = E2
		goto mB
	}
	OT = *I(p.Add(a, v(u(c))+40))
	OU = *I(p.Add(a, v(u(c))+92))
	oC = OT
	oD = OU
mA:
	b8 = S + -32
	E3 = g + 2
	E4 = aB + b8
	E5 = E3 - E4 + 1
	E6 = 8
	if u(E5) < u(E6) {
		goto mE
	}
	E7 = E6
mF:
	if u(E3) < u(E4) {
		goto mG
	}
	oE = E7
mH:
	if u(b8+oE) <= u(b8) {
		im = b8
		oF = oC
		oG = oD
		goto aE
	}
	OV = *I(p.Add(a, v(u(c))+36))
	RO = *J(p.Add(a, v(u(c))+80))
	il = b8
	E8 = oE
mI:
	RP = *J(p.Add(a, base.MemoryEA(m, v(u(aB+il)), 0, 8)))
	RQ = j(v(RP*-3523014627193847808^RO) >> (uint(base.I64_extend_i32_u(56-OV)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(ij+il&7<<2)), 0, 4))) = u(RQ)
	E9 = E8 + -1
	if E9 != 0 {
		il = il + 1
		E8 = E9
		goto mI
	}
	im = b8
	oF = oC
	oG = oD
	goto aE
mC:
	E0 = EY
	goto mD
mE:
	E7 = E5
	goto mF
mG:
	oE = 0
	goto mH
iw:
	Ff = Fd
	goto ix
iz:
	Fj = oy
	goto iA
iD:
	Fu = 0
	goto iE
iG:
	Fy = Fx
	goto iH
iI:
	FA = 3
	FB = e + -3
	oN = 0
	b9 = FA
mJ:
	oO = *I(p.Add(a, base.MemoryEA(m, v(u(ig+oN<<2)), 0, 4)))
	oP = aB + oO
	O1 = *I(p.Add(a, base.MemoryEA(m, v(u(oP+b9+-3)), 0, 4)))
	O2 = *I(p.Add(a, base.MemoryEA(m, v(u(g+-2+b9)), 0, 4)))
	if O1 != O2 {
		iq = b9
		goto bc
	}
	if u(f) < u(FB) {
		goto mK
	}
	ca = f
	ev = oP
mL:
	if u(e+-1) <= u(ca) {
		cb = ca
		oR = ev
		goto bd
	}
	O3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ev)), 0, 2))))
	O4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 2))))
	if O3 != O4 {
		cb = ca
		oR = ev
		goto bd
	}
	FI = 2
	cb = ca + FI
	oR = ev + FI
bd:
	if u(e) <= u(cb) {
		FJ = cb
		goto mM
	}
	O5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(oR)), 0, 1))))
	O6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cb)), 0, 1))))
	FJ = cb + base.B2i32(O5 == O6)
mM:
	cc = FJ - f
be:
	if u(cc) <= u(b9) {
		iq = b9
		goto bc
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4))) = S + FA - oO
	if f+cc == e {
		oS = cc
		goto aF
	}
	iq = cc
bc:
	FK = oN + 1
	if FK != eu {
		oN = FK
		b9 = iq
		goto mJ
	}
	oS = iq
	goto aF
mK:
	FC = *I(p.Add(a, base.MemoryEA(m, v(u(oP)), 0, 4)))
	FD = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if FC != FD {
		goto mN
	}
	ip = 0
mO:
	FE = aB + 4 + oO + ip
	oQ = g + 5 + ip
	if u(FB) <= u(oQ) {
		ca = oQ
		ev = FE
		goto mL
	}
	FF = ip + 4
	FG = *I(p.Add(a, base.MemoryEA(m, v(u(FE)), 0, 4)))
	FH = *I(p.Add(a, base.MemoryEA(m, v(u(oQ)), 0, 4)))
	if FG == FH {
		ip = FF
		goto mO
	}
	cc = i(u(base.I32_ctz(FH^FG))>>3) + FF
	goto be
mN:
	cc = i(u(base.I32_ctz(FD^FC)) >> 3)
	goto be
mf:
	FM = T - FL
	goto mg
mh:
	FP = FN
	goto mi
mj:
	*I(p.Add(a, v(u(c))+28)) = T
	R8 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	ey = base.I32_wrap_i64(j(v(R8*-3523014627193847808^Jd) >> (uint(base.I64_extend_i32_u(56-oU)) % 64)))
	goto mp
mk:
	if 4294967199 < u(ew) {
		oX = is
		oY = it
		goto mP
	}
	iv = 0
mQ:
	FQ = ew + iv
	FR = iu + FQ&7<<2
	FS = *I(p.Add(a, base.MemoryEA(m, v(u(FR)), 0, 4)))
	RX = *J(p.Add(a, base.MemoryEA(m, v(u(aC+8+ew+iv)), 0, 8)))
	RY = *J(p.Add(a, v(u(c))+80))
	RZ = j(v(RX*-3523014627193847808^RY) >> (uint(base.I64_extend_i32_u(56-oU)) % 64))
	*U(p.Add(a, u(FR))) = u(RZ)
	FT = i(u(FS)>>3) & 536870880
	oV = is + FT
	FU = 31
	FV = i(*B(p.Add(a, base.MemoryEA(m, v(u(oV)), 0, 1))))
	if FV&FU == 1 {
		goto mR
	}
	FW = 0
mS:
	oW = FW + (FV+-1)&31
	*B(p.Add(a, u(oV))) = b(oW)
	*B(p.Add(a, base.MemoryEA(m, v(u(oV+oW)), 0, 1))) = b(FS)
	FX = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(it+FT<<(uint(FX)%32)+oW<<(uint(FX)%32))), 0, 4))) = FQ
	FY = iv + 1
	if FY != 96 {
		iv = FY
		goto mQ
	}
	Pb = *I(p.Add(a, v(u(c))+40))
	Pc = *I(p.Add(a, v(u(c))+92))
	oX = Pb
	oY = Pc
mP:
	cd = T + -32
	FZ = g + 2
	F0 = aC + cd
	F1 = FZ - F0 + 1
	F2 = 8
	if u(F1) < u(F2) {
		goto mT
	}
	F3 = F2
mU:
	if u(FZ) < u(F0) {
		goto mV
	}
	oZ = F3
mW:
	if u(cd+oZ) <= u(cd) {
		ix = cd
		o0 = oX
		o1 = oY
		goto ba
	}
	Pd = *I(p.Add(a, v(u(c))+36))
	R0 = *J(p.Add(a, v(u(c))+80))
	iw = cd
	F4 = oZ
mX:
	R1 = *J(p.Add(a, base.MemoryEA(m, v(u(aC+iw)), 0, 8)))
	R2 = j(v(R1*-3523014627193847808^R0) >> (uint(base.I64_extend_i32_u(56-Pd)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(iu+iw&7<<2)), 0, 4))) = u(R2)
	F5 = F4 + -1
	if F5 != 0 {
		iw = iw + 1
		F4 = F5
		goto mX
	}
	ix = cd
	o0 = oX
	o1 = oY
	goto ba
mR:
	FW = FU
	goto mS
mT:
	F3 = F1
	goto mU
mV:
	oZ = 0
	goto mW
mn:
	Gb = F9
	goto mo
mq:
	Gf = oT
	goto mr
mu:
	Gm = 0
	goto mv
mx:
	Gq = Gp
	goto my
mz:
	Gs = 3
	Gt = e + -3
	o9 = 0
	ce = Gs
mY:
	pa = *I(p.Add(a, base.MemoryEA(m, v(u(ir+o9<<2)), 0, 4)))
	pb = aC + pa
	Pj = *I(p.Add(a, base.MemoryEA(m, v(u(pb+ce+-3)), 0, 4)))
	Pk = *I(p.Add(a, base.MemoryEA(m, v(u(g+-2+ce)), 0, 4)))
	if Pj != Pk {
		iC = ce
		goto bf
	}
	if u(f) < u(Gt) {
		goto mZ
	}
	cf = f
	eB = pb
m0:
	if u(e+-1) <= u(cf) {
		cg = cf
		pd = eB
		goto bg
	}
	Pl = i(*H(p.Add(a, base.MemoryEA(m, v(u(eB)), 0, 2))))
	Pm = i(*H(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 2))))
	if Pl != Pm {
		cg = cf
		pd = eB
		goto bg
	}
	GA = 2
	cg = cf + GA
	pd = eB + GA
bg:
	if u(e) <= u(cg) {
		GB = cg
		goto m1
	}
	Pn = i(*B(p.Add(a, base.MemoryEA(m, v(u(pd)), 0, 1))))
	Po = i(*B(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 1))))
	GB = cg + base.B2i32(Pn == Po)
m1:
	ch = GB - f
bh:
	if u(ch) <= u(ce) {
		iC = ce
		goto bf
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4))) = T + Gs - pa
	if f+ch == e {
		pe = ch
		goto bb
	}
	iC = ch
bf:
	GC = o9 + 1
	if GC != eA {
		o9 = GC
		ce = iC
		goto mY
	}
	pe = iC
	goto bb
mZ:
	Gu = *I(p.Add(a, base.MemoryEA(m, v(u(pb)), 0, 4)))
	Gv = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if Gu != Gv {
		goto m2
	}
	iB = 0
m3:
	Gw = aC + 4 + pa + iB
	pc = g + 5 + iB
	if u(Gt) <= u(pc) {
		cf = pc
		eB = Gw
		goto m0
	}
	Gx = iB + 4
	Gy = *I(p.Add(a, base.MemoryEA(m, v(u(Gw)), 0, 4)))
	Gz = *I(p.Add(a, base.MemoryEA(m, v(u(pc)), 0, 4)))
	if Gy == Gz {
		iB = Gx
		goto m3
	}
	ch = i(u(base.I32_ctz(Gz^Gy))>>3) + Gx
	goto bh
m2:
	ch = i(u(base.I32_ctz(Gv^Gu)) >> 3)
	goto bh
lU:
	GE = V - GD
	goto lV
lW:
	GH = GF
	goto lX
lY:
	*I(p.Add(a, v(u(c))+28)) = V
	Sk = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	eE = base.I32_wrap_i64(j(v(Sk*-3523014627193847808^Jf) >> (uint(base.I64_extend_i32_u(56-pg)) % 64)))
	goto l4
lZ:
	if 4294967199 < u(eC) {
		pj = iE
		pk = iF
		goto m4
	}
	iH = 0
m5:
	GI = eC + iH
	GJ = 2
	GK = iG + GI&7<<(uint(GJ)%32)
	GL = *I(p.Add(a, base.MemoryEA(m, v(u(GK)), 0, 4)))
	R9 = *J(p.Add(a, base.MemoryEA(m, v(u(aD+8+eC+iH)), 0, 8)))
	Sa = *J(p.Add(a, v(u(c))+80))
	Sb = j(v(R9*-3523014627193847808^Sa) >> (uint(base.I64_extend_i32_u(56-pg)) % 64))
	*U(p.Add(a, u(GK))) = u(Sb)
	GM = i(u(GL)>>(uint(GJ)%32)) & 1073741760
	ph = iE + GM
	GN = 63
	GO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ph)), 0, 1))))
	if GO&GN == 1 {
		goto m6
	}
	GP = 0
m7:
	pi = GP + (GO+-1)&63
	*B(p.Add(a, u(ph))) = b(pi)
	*B(p.Add(a, base.MemoryEA(m, v(u(ph+pi)), 0, 1))) = b(GL)
	GQ = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(iF+GM<<(uint(GQ)%32)+pi<<(uint(GQ)%32))), 0, 4))) = GI
	GR = iH + 1
	if GR != 96 {
		iH = GR
		goto m5
	}
	Pt = *I(p.Add(a, v(u(c))+40))
	Pu = *I(p.Add(a, v(u(c))+92))
	pj = Pt
	pk = Pu
m4:
	ci = V + -32
	GS = g + 2
	GT = aD + ci
	GU = GS - GT + 1
	GV = 8
	if u(GU) < u(GV) {
		goto m8
	}
	GW = GV
m9:
	if u(GS) < u(GT) {
		goto na
	}
	pl = GW
nb:
	if u(ci+pl) <= u(ci) {
		iJ = ci
		pm = pj
		pn = pk
		goto a8
	}
	Pv = *I(p.Add(a, v(u(c))+36))
	Sc = *J(p.Add(a, v(u(c))+80))
	iI = ci
	GX = pl
nc:
	Sd = *J(p.Add(a, base.MemoryEA(m, v(u(aD+iI)), 0, 8)))
	Se = j(v(Sd*-3523014627193847808^Sc) >> (uint(base.I64_extend_i32_u(56-Pv)) % 64))
	*U(p.Add(a, base.MemoryEA(m, v(u(iG+iI&7<<2)), 0, 4))) = u(Se)
	GY = GX + -1
	if GY != 0 {
		iI = iI + 1
		GX = GY
		goto nc
	}
	iJ = ci
	pm = pj
	pn = pk
	goto a8
m6:
	GP = GN
	goto m7
m8:
	GW = GU
	goto m9
na:
	pl = 0
	goto nb
l2:
	G6 = G4
	goto l3
l5:
	Ha = pf
	goto l6
l9:
	Hh = base.I32_ctz(Hg)
	goto ma
mc:
	Hl = Hk
	goto md
me:
	Hn = 3
	Ho = e + -3
	pu = 0
	cj = Hn
nd:
	pv = *I(p.Add(a, base.MemoryEA(m, v(u(iD+pu<<2)), 0, 4)))
	pw = aD + pv
	PB = *I(p.Add(a, base.MemoryEA(m, v(u(pw+cj+-3)), 0, 4)))
	PC = *I(p.Add(a, base.MemoryEA(m, v(u(g+-2+cj)), 0, 4)))
	if PB != PC {
		iO = cj
		goto bi
	}
	if u(f) < u(Ho) {
		goto ne
	}
	ck = f
	eH = pw
nf:
	if u(e+-1) <= u(ck) {
		cl = ck
		py = eH
		goto bj
	}
	PD = i(*H(p.Add(a, base.MemoryEA(m, v(u(eH)), 0, 2))))
	PE = i(*H(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 2))))
	if PD != PE {
		cl = ck
		py = eH
		goto bj
	}
	Hv = 2
	cl = ck + Hv
	py = eH + Hv
bj:
	if u(e) <= u(cl) {
		Hw = cl
		goto ng
	}
	PF = i(*B(p.Add(a, base.MemoryEA(m, v(u(py)), 0, 1))))
	PG = i(*B(p.Add(a, base.MemoryEA(m, v(u(cl)), 0, 1))))
	Hw = cl + base.B2i32(PF == PG)
ng:
	cm = Hw - f
bk:
	if u(cm) <= u(cj) {
		iO = cj
		goto bi
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4))) = V + Hn - pv
	if f+cm == e {
		pz = cm
		goto a9
	}
	iO = cm
bi:
	Hx = pu + 1
	if Hx != eG {
		pu = Hx
		cj = iO
		goto nd
	}
	pz = iO
	goto a9
ne:
	Hp = *I(p.Add(a, base.MemoryEA(m, v(u(pw)), 0, 4)))
	Hq = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if Hp != Hq {
		goto nh
	}
	iN = 0
ni:
	Hr = aD + 4 + pv + iN
	px = g + 5 + iN
	if u(Ho) <= u(px) {
		ck = px
		eH = Hr
		goto nf
	}
	Hs = iN + 4
	Ht = *I(p.Add(a, base.MemoryEA(m, v(u(Hr)), 0, 4)))
	Hu = *I(p.Add(a, base.MemoryEA(m, v(u(px)), 0, 4)))
	if Ht == Hu {
		iN = Hs
		goto ni
	}
	cm = i(u(base.I32_ctz(Hu^Ht))>>3) + Hs
	goto bk
nh:
	cm = i(u(base.I32_ctz(Hq^Hp)) >> 3)
	goto bk
cO:
	if u(aE) <= u(n) {
		pG = aE
		pH = eI
		goto r
	}
	if u(aE-cn+3) <= u(Y) {
		pG = aE
		pH = eI
		goto r
	}
	iP = aE
	pE = eI
nj:
	eJ = iP + -1
	PH = i(*B(p.Add(a, base.MemoryEA(m, v(u(eJ)), 0, 1))))
	Hz = iP + (2 - cn)
	PI = i(*B(p.Add(a, base.MemoryEA(m, v(u(Hz)), 0, 1))))
	if PH != PI {
		pG = iP
		pH = pE
		goto r
	}
	pF = pE + 1
	if u(eJ) <= u(n) {
		pI = eJ
		pJ = pF
		goto q
	}
	if u(Y) < u(Hz) {
		iP = eJ
		pE = pF
		goto nj
	}
	pI = eJ
	pJ = pF
	goto q
e:
	PL = *I(p.Add(a, v(u(l))+12))
	*I(p.Add(a, v(u(l))+12)) = PL + aF
	pP = *I(p.Add(a, v(u(l))+4))
	if u(aF) < 65536 {
		aH = pP
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 4))) = 1
	PM = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4))) = (pP - PM) >> 3
	aH = pP
	goto I
cQ:
	if u(x) < u(n) {
		pM = n
		HM = aG
		goto nk
	}
	St = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	HG = 8
	Su = *J(p.Add(a, base.MemoryEA(m, v(u(n+HG)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aG+HG)), 0, 8))) = Su
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = St
	HH = x - n
	HI = aG + HH
	if HH < 17 {
		goto nl
	}
	cr = n + 32
	cs = aG + 16
nm:
	Sv = *J(p.Add(a, base.MemoryEA(m, v(u(cr+-16)), 0, 8)))
	HJ = 8
	Sw = *J(p.Add(a, base.MemoryEA(m, v(u(cr+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cs+HJ)), 0, 8))) = Sw
	*J(p.Add(a, base.MemoryEA(m, v(u(cs)), 0, 8))) = Sv
	Sx = *J(p.Add(a, base.MemoryEA(m, v(u(cr)), 0, 8)))
	Sy = *J(p.Add(a, base.MemoryEA(m, v(u(cr+HJ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cs+24)), 0, 8))) = Sy
	*J(p.Add(a, base.MemoryEA(m, v(u(cs+16)), 0, 8))) = Sx
	HK = 32
	HL = cs + HK
	if u(HL) < u(HI) {
		cr = cr + HK
		cs = HL
		goto nm
	}
nl:
	pM = x
	HM = HI
nk:
	if u(co) <= u(pM) {
		goto e
	}
	pN = pM
	pO = HM
nn:
	PK = i(*B(p.Add(a, base.MemoryEA(m, v(u(pN)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(pO)), 0, 1))) = b(PK)
	HN = 1
	HO = pN + HN
	if HO != co {
		pN = HO
		pO = pO + HN
		goto nn
	}
	goto e
cR:
	Sn = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	HC = 24
	So = *J(p.Add(a, base.MemoryEA(m, v(u(n+HC)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(eK+HC)), 0, 8))) = So
	*J(p.Add(a, base.MemoryEA(m, v(u(eK)), 16, 8))) = Sn
	if aF < 33 {
		goto e
	}
	cp = n + 48
	cq = eK + 32
no:
	Sp = *J(p.Add(a, base.MemoryEA(m, v(u(cp+-16)), 0, 8)))
	HD = 8
	Sq = *J(p.Add(a, base.MemoryEA(m, v(u(cp+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cq+HD)), 0, 8))) = Sq
	*J(p.Add(a, base.MemoryEA(m, v(u(cq)), 0, 8))) = Sp
	Sr = *J(p.Add(a, base.MemoryEA(m, v(u(cp)), 0, 8)))
	Ss = *J(p.Add(a, base.MemoryEA(m, v(u(cp+HD)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cq+24)), 0, 8))) = Ss
	*J(p.Add(a, base.MemoryEA(m, v(u(cq+16)), 0, 8))) = Sr
	HE = 32
	HF = cq + HE
	if u(HF) < u(eK+aF) {
		cp = cp + HE
		cq = HF
		goto no
	}
	goto e
cU:
	HU = HS
	goto cV
cW:
	pQ = 0
	goto cX
c1:
	SA = *J(p.Add(a, base.MemoryEA(m, v(u(pR)), 0, 8)))
	pS = base.I32_wrap_i64(j(v(SA*-3523014627193847808^qb) >> (uint(Ji) % 64)))
	goto J
c0:
	Sz = *J(p.Add(a, base.MemoryEA(m, v(u(pR)), 0, 8)))
	pS = base.I32_wrap_i64(j(v(Sz*-3523014627271114752^qb) >> (uint(Ji) % 64)))
	goto J
K:
	eO = c
	eP = l
	cy = aJ
	cz = iT
	eQ = q
	cA = k
	cB = aK
	cC = aL
	eR = X
	eS = Y
	cD = iT
	cE = aM
	cF = aN
	eT = ae
	eU = af
	cG = e
	eV = ag
	cH = w
	cI = pL
	cJ = iQ
	eW = r
	eX = ah
	eY = x
	eZ = W
	e0 = aa
	goto d
c3:
	eL = t + 4
	pX = 0 - aI
	HZ = eL + pX
	if u(eL) < u(q) {
		goto np
	}
	cu = eL
	eN = HZ
nq:
	if u(W) <= u(cu) {
		cv = cu
		pY = eN
		goto bl
	}
	PS = i(*H(p.Add(a, base.MemoryEA(m, v(u(eN)), 0, 2))))
	PT = i(*H(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 2))))
	if PS != PT {
		cv = cu
		pY = eN
		goto bl
	}
	H8 = 2
	cv = cu + H8
	pY = eN + H8
bl:
	if u(e) <= u(cv) {
		H9 = cv
		goto nr
	}
	PU = i(*B(p.Add(a, base.MemoryEA(m, v(u(pY)), 0, 1))))
	PV = i(*B(p.Add(a, base.MemoryEA(m, v(u(cv)), 0, 1))))
	H9 = cv + base.B2i32(PU == PV)
nr:
	iU = H9 - eL
bm:
	if u(x) < u(t) {
		cw = HY
		goto ns
	}
	SB = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	Ia = *I(p.Add(a, v(u(l))+12))
	Ib = 8
	SC = *J(p.Add(a, base.MemoryEA(m, v(u(t+Ib)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Ia+Ib)), 0, 8))) = SC
	*J(p.Add(a, base.MemoryEA(m, v(u(Ia)), 0, 8))) = SB
	PW = *I(p.Add(a, v(u(l))+4))
	cw = PW
ns:
	Ic = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(cw)), 0, 4))) = Ic
	PX = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(cw)), 4, 2))) = h(PX)
	Id = iU + Ic
	if u(Id) < 65536 {
		goto nt
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 4))) = 2
	PY = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4))) = (cw - PY) >> 3
nt:
	*H(p.Add(a, base.MemoryEA(m, v(u(cw)), 6, 2))) = h(Id)
	Ie = cw + 8
	*I(p.Add(a, v(u(l))+4)) = Ie
	cx = t + iU + 4
	if ct != 0 {
		goto nu
	}
	eO = c
	eP = l
	cy = aJ
	cz = cx
	eQ = q
	cA = k
	cB = aK
	cC = aL
	eR = X
	eS = Y
	cD = cx
	cE = aM
	cF = aN
	eT = ae
	eU = af
	cG = e
	eV = ag
	cH = w
	cI = aI
	cJ = ct
	eW = r
	eX = ah
	eY = x
	eZ = W
	e0 = aa
	goto d
nv:
	iU = i(u(base.I32_ctz(H1^H0)) >> 3)
	goto bm
np:
	H0 = *I(p.Add(a, base.MemoryEA(m, v(u(HZ)), 0, 4)))
	H1 = *I(p.Add(a, base.MemoryEA(m, v(u(eL)), 0, 4)))
	if H0 != H1 {
		goto nv
	}
	H2 = t + 8
	eM = 0
nw:
	H3 = H2 + eM
	if u(q) <= u(H3) {
		goto nx
	}
	H4 = eM + 4
	H5 = *I(p.Add(a, base.MemoryEA(m, v(u(H2+pX+eM)), 0, 4)))
	H6 = *I(p.Add(a, base.MemoryEA(m, v(u(H3)), 0, 4)))
	if H5 == H6 {
		eM = H4
		goto nw
	}
	iU = i(u(base.I32_ctz(H6^H5))>>3) + H4
	goto bm
nx:
	H7 = t + eM + 8
	cu = H7
	eN = H7 + pX
	goto nq
nu:
	if u(cx) <= u(w) {
		pT = cx
		pU = Ie
		pV = ct
		pW = aI
		t = pT
		HY = pU
		aI = pV
		ct = pW
		goto c2
	}
	eO = c
	eP = l
	cy = aJ
	cz = cx
	eQ = q
	cA = k
	cB = aK
	cC = aL
	eR = X
	eS = Y
	cD = cx
	cE = aM
	cF = aN
	eT = ae
	eU = af
	cG = e
	eV = ag
	cH = w
	cI = aI
	cJ = ct
	eW = r
	eX = ah
	eY = x
	eZ = W
	e0 = aa
	goto d
c4:
	Ik = p0
	goto c5
c6:
	Il = iV
	goto c7
c8:
	p3 = Ih
	goto c9
da:
	Im = p0
	goto db
dc:
	In = Im
	goto dd
de:
	Io = p2
	goto df
}
