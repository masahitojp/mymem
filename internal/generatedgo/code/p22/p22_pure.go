package p22

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p21"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn9410(m *base.Module) int32 {
	Fn9501(m, 17689320)
	return 17689324
}
func Fn25768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jH, c, g, jI, ea, eb, jJ, ec, jK, jL, aU, cp, aV, jM, jN, ed i
	var aW, ee, jO, jP, jQ, aX, ef, eg, eh, cq, ei, jR, ej, jS, af, cr i
	var ek, jT, el, em, en, eo, ep, eq, ag, V, cs, jU, jV, er, es, jW i
	var aA, et, eu, jX, jY, ev, ew, jZ, aY, ex, j0, ey, ez, j1, aB, eA i
	var eB, j2, j3, eC, j4, j5, aZ, j6, eD, ct, eE, j7, ah, a0, j8, a1 i
	var j9, eF, ka, kb, kc, kd, ai, ke, kf, eG, kg, kh, ki, kj, kk, kl i
	var eH, km, kn, eI, a2, eJ, ko, eK, kp, eL, kq, kr, cu, eM, eN, eO i
	var aj, eP, eQ, cv, eR, eS, ks, kt, eT, ku, kv, kw, eU, eV, eW, kx i
	var L, A, cw, eX, eY, eZ, cx, ak, ky, kz, kA, e0, kB, kC, kD, kE i
	var kF, e1, kG, kH, kI, W, kJ, kK, kL, e2, kM, kN, al, kO, kP, kQ i
	var kR, kS, kT, kU, kV, kW, kX, kY, e3, kZ, k0, k1, k2, a3, e4, k3 i
	var am, k4, k5, e5, k6, cy, k7, k8, k9, la, lb, e6, a4, cz, lc, ld i
	var le, C, e7, lf, lg, X, lh, li, e8, lj, lk, ll, lm, e9, fa, ln i
	var fb, lo, a5, a6, cA, fc, an, lp, lq, fd, lr, fe, ls, lt, ff, lu i
	var a7, lv, lw, fg, lx, l, a8, fh, cB, cC, fi, ly, fj, fk, fl, lz i
	var lA, lB, lC, lD, lE, fm, fn, lF, lG, a9, lH, lI, ba, fo, lJ, bb i
	var fp, lK, bc, fq, lL, lM, lN, lO, fr, lP, lQ, lR, lS, lT, fs, lU i
	var lV, bd, be, lW, lX, ft, fu, lY, lZ, l4, l5, l6, l7, bf, fv, l8 i
	var bg, fw, l9, bh, fx, ma, mb, mc, md, fy, me, mf, mg, mh, mi, mj i
	var fz, mk, cD, cE, fA, cF, ml, cG, cH, mm, mn, fB, fC, mo, mp, fD i
	var mq, mr, ms, fE, mt, fF, mu, fG, mv, fH, mw, cI, mx, my, mz, mA i
	var mB, fI, N, mC, mD, mE, mF, mG, mH, mI, mJ, cJ, fJ, aC, bi, mK i
	var mL, aD, mM, mN, mO, bj, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY i
	var mZ, m0, m1, m2, m3, m4, bk, m5, m6, m7, m8, m9, na, nb, nc, aE i
	var fK, nd, ne, fL, fM, nf, fN, cK, ng, nh, fO, fP, ni, cL, fQ, nj i
	var fR, cM, cN, nk, fS, nl, bl, fT, cO, cP, fU, nm, cQ, cR, fV, nn i
	var fW, fX, fY, no, np, fZ, o, nq, bm, bn, cS, nr, f0, f1, cT, f2 i
	var ns, nt, nu, nv, f3, f4, f5, cU, ao, nw, nx, f6, f7, cV, f8, ny i
	var nz, nA, nB, f9, ga, gb, cW, gc, nC, nD, nE, nF, gd, ge, nG, cX i
	var bo, gf, gg, bp, nH, nI, cY, nJ, gh, nK, nL, nM, nN, gi, gj, cZ i
	var nO, gk, nP, nQ, nR, nS, c0, nT, nU, gl, nV, nW, c1, nX, gm, nY i
	var nZ, gn, n0, c2, gp, aF, n1, n2, gq, gr, n3, n4, n5, gs, n6, gt i
	var bq, gu, n7, n8, ap, br, n9, e, oa, ob, oc, od, oe, of, og, oh i
	var oi, oj, ok, w, ol, gv, bs, O, om, on, oo, op, c3, oq, gw, or i
	var os, ot, ou, bt, ov, gx, ow, gy, ox, oy, oz, oA, oB, oC, oD, oE i
	var oF, oG, oH, oI, gz, gA, oJ, gB, oK, oL, oM, oN, gC, bu, gD, oO i
	var oP, gE, gF, oQ, gG, aG, gH, gI, bv, gJ, oR, c4, gK, gL, gM, oS i
	var gN, oT, oU, E, x, oV, oW, c5, bw, q, bx, oX, aq, gO, gP, oY i
	var ar, gQ, by, oZ, c6, gR, bz, o0, c7, gS, c8, bA, o1, bB, o2, c9 i
	var o3, o4, aH, gT, o5, o6, o7, da, gU, o8, o9, pa, bC, gV, pb, pc i
	var gW, pd, gX, db, pe, pf, pg, ph, pi, pj, pk, pl, pm, bD, gY, pn i
	var po, pp, pq, pr, ps, pt, G, pu, pv, dc, bE, r, bF, pw, as, gZ i
	var g0, px, at, g1, bG, py, dd, g2, bH, pz, de, g3, df, bI, pA, bJ i
	var pB, dg, pC, pD, Y, n, pE, pF, g4, pG, pH, pI, pJ, pK, pL, pM i
	var pN, dh, pO, pP, pQ, g5, pR, g6, aI, pS, pT, pU, pV, pW, pX, pY i
	var g7, pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, g8, g9, p9, ha, di i
	var hb, hc, hd, qa, he, dj, hf, hg, bK, hh, qb, qc, qd, qe, qf, hi i
	var hj, qg, qh, qi, qj, qk, ql, qm, qn, qo, dk, qp, hk, qq, qr, qs i
	var qt, qu, qv, qw, aJ, qx, hl, qy, qz, qA, qB, qC, hm, dl, qD, qE i
	var qF, qG, qH, qI, qJ, qK, qL, hn, dm, qM, ho, hp, bL, hq, qN, hr i
	var hs, ht, hu, hv, qO, qP, bM, qQ, hw, qR, hx, qS, qT, qU, qV, qW i
	var qX, qY, qZ, q0, q1, q2, q3, bN, q4, dn, q5, hy, do, hz, hA, q6 i
	var hB, dp, q7, hC, q8, q9, ra, rb, rc, rd, re, dq, hD, hE, rf, dr i
	var hF, bO, rg, hG, hH, rh, ds, hI, dt, hJ, hK, hL, ri, du, dv, hM i
	var au, hN, rj, dw, rk, hO, hP, rl, aK, rm, rn, ro, dx, rp, rq, rr i
	var rs, hQ, rt, ru, rv, rw, rx, bP, ry, bQ, rz, dy, rA, hR, bR, rB i
	var rC, rD, rE, rF, hS, rG, rH, rI, rJ, rK, rL, rM, hT, hU, rN, rO i
	var rP, rQ, dz, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3 i
	var r4, s, r5, bS, r6, r7, dA, r8, r9, sa, sb, sc, sd, Z, se, sf i
	var av, sg, hV, sh, si, sj, sk, sl, sm, sn, dB, so, sp, sq, sr, hW i
	var ss, hX, dC, hY, st, su, sv, sw, sx, sy, sz, sA, sB, sC, sD, sE i
	var sF, sG, dD, hZ, h0, sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR i
	var aw, sS, dE, sT, h1, sU, sV, bT, sW, bU, sX, dF, sY, h2, bV, sZ i
	var s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, ta, tb, bW, tc, bX, td i
	var dG, te, h3, bY, tf, tg, th, ti, h4, h5, tj, tk, tl, P, tm, bZ i
	var tn, to, tp, tq, tr, b0, ts, b1, tt, dH, tu, h6, b2, tv, tw, tx i
	var ty, h7, h8, tz, tA, tB, Q, tC, b3, tD, tE, tF, tG, tH, tI, tJ i
	var h9, aa, ia, tK, tL, tM, tN, tO, tP, tQ, tR, tS, ib, tT, ax, dI i
	var dJ, ic, tU, b4, dK, id, ie, ig, dL, ih, ii, dM, R, b5, ij, dN i
	var tV, tW, ik, dO, tX, dP, tY, il, tZ, b6, t0, im, t1, in, t2, t3 i
	var t4, t5, t6, t7, io, t8, t9, ua, ub, uc, ud, ip, ue, ab, iq, uf i
	var ir, is, ug, it, uh, ui, b7, dQ, uj, iu, uk, ul, um, un, uo, y i
	var dR, up, iv, uq, ur, b8, us, iw, ut, ix, uu, uv, uw, ux, uy, uz i
	var uA, uB, uC, uD, uE, uF, uG, uH, uI, uJ, uK, uL, uM, uN, uO, uP i
	var uQ, iy, aL, uR, uS, uT, ay, uU, uV, aM, iz, iA, iB, uW, dS, iC i
	var iD, iE, iF, uX, dT, iG, iH, b9, iI, uY, uZ, aN, aO, iJ, u0, aP i
	var iK, u1, iL, u2, iM, iN, u3, ca, iO, u4, iP, dU, iQ, u5, cb, dV i
	var u6, iR, u7, u8, u9, va, vb, vc, vd, ve, T, iS, iT, vf, iU, cc i
	var vg, iV, vh, vi, h, aQ, iW, iX, vj, aR, iY, iZ, vk, vl, i0, i1 i
	var vm, cd, i2, vn, i3, i4, vo, aS, i5, i6, vp, vq, i7, vr, vs, ce i
	var vt, i8, dW, i9, vu, az, cf, vv, cg, vw, ja, vx, dX, dY i
	var K, vy, vz, jb, jc, jd, vA, vB, dZ, vC, vD, d0, vE, vF, je, jf j
	var d1, vG, d2, aT, jg, ch, ac, vH, vI, vJ, jh, ji, vK, vL, vM, vN j
	var vO, ad, jj, vP, ci, ae, jk, jl, jm, d3, jn, jo, jp, jq, d4, jr j
	var cj, z, vQ, d5, t, js, vR, d6, vS, ck, cl, cm, vT, vU, vV, vW j
	var vX, vY, vZ, jt, v0, ju, v1, d7, v2, v3, v4, v5, v6, v7, v8, d8 j
	var v9, wa, wb, wc, wd, we, wf, wg, wh, cn, wi, wj, wk, wl, wm, jv j
	var wn, jw, d9, wo, wp, jx, wq, wr, jy, ws, wt, wu, wv, ww, wx, wy j
	var wz, wA, wB, jz, wC, wD, wE, wF, jA, wG, jB, wH, wI, wJ, wK, jC j
	var wL, jD, wM, wN, wO, wP, wQ, wR, wS, wT, wU, wV, wW, wX, wY, wZ j
	var w0, co, w1, w2 j
	var w3, jE, jF, w4, w5, w6, jG, w7, w8, w9, xa, xb, xc, xd, xe, xf d
	var xg, xh f
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kg, km, kE, lN, lR, l4, mc, mg, nY, ov, oz, o5, pi, pl, pG, pJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pX, p3, p5, p7, qq, qA, qQ, qS, q4, q8, rz, rB, rI, rT, r6, sc
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sm, so, sy, sK, sU, sX, sZ, s7, td, tf, tn, tt, tv, tD, tT, t0
	_, _, _, _, _, _, _ = t2, uk, us, uu, uI, uL, va
	jH = m.G0
	c = jH - 1632
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 300, 4)))
	jI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(jI)), 932, 4)))
	if ea == 0 {
		goto D
	}
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(ea)), 12, 4)))
	if eb == 0 {
		goto D
	}
	jJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(eb)), 400, 1))))
	if jJ&3 != 0 {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = 382422
	ec = 0
	Fn52178(m, 3999, ec, c+240)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto E
	}
	dX = c
	dY = ec
ad:
	m.G0 = dX + 1632
	return dY
D:
	jL = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 380, 4)))
	if jL == 0 {
		goto ae
	}
	aU = *I(p.Add(a, v(u(g))+224))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 8, 4)))
	aV = *I(p.Add(a, v(u(aU))+4))
	if cp == aV {
		goto ae
	}
	jM = *I(p.Add(a, u(aU)))
	jN = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 20, 4)))
	ed = jM + jN<<2
	aW = aV
	ee = 0
aU:
	jO = *I(p.Add(a, base.MemoryEA(m, v(u(ed+i(u(aW)>>6)&67108860)), 0, 4)))
	jP = *I(p.Add(a, base.MemoryEA(m, v(u(jO+aW&255<<2)), 0, 4)))
	jQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(jP)), 109, 1))))
	aX = ee + jQ
	ef = aW + 1
	if cp != ef {
		aW = ef
		ee = aX
		goto aU
	}
	eg = *I(p.Add(a, u(g)))
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(eg)), 28, 4)))
	cq = cp - aV
	ei = 0
	jR = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 556, 4)))
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(jR)), 24, 4)))
	jS = *I(p.Add(a, base.MemoryEA(m, v(u(eg)), 364, 4)))
	af = ei
	cr = eh ^ -1 + cq
aV:
	ek = aV + af
	jT = *I(p.Add(a, base.MemoryEA(m, v(u(ed+i(u(ek)>>6)&67108860)), 0, 4)))
	el = *I(p.Add(a, base.MemoryEA(m, v(u(jT+ek&255<<2)), 0, 4)))
	if u(af) < u(aX) {
		eo = cr
		goto aW
	}
	em = ei - aX + af
	if u(em) < u(cq-(aX+eh)) {
		goto aX
	}
	en = af
aY:
	eo = en
aW:
	ep = eo << 2
	*I(p.Add(a, base.MemoryEA(m, v(u(jS+ep)), 0, 4))) = el
	if ej == 0 {
		goto aZ
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ej+ep)), 0, 4))) = el
aZ:
	eq = af + 1
	if cq != eq {
		af = eq
		cr = cr + -1
		goto aV
	}
ae:
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1268)), 0, 8))) = K
	ag = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1276)), 0, 4))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1568)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1260, 8))) = K
	*I(p.Add(a, v(u(c))+1252)) = ag
	*J(p.Add(a, v(u(c))+1244)) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1560, 8))) = K
	*I(p.Add(a, v(u(c))+1552)) = ag
	*J(p.Add(a, v(u(c))+1544)) = K
	*I(p.Add(a, v(u(c))+1536)) = ag
	*J(p.Add(a, v(u(c))+1528)) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1576, 8))) = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1584, 1))) = b(ag)
	V = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(c))+1256)) = V
	*I(p.Add(a, v(u(c))+1240)) = V
	*I(p.Add(a, v(u(c))+1556)) = V
	*I(p.Add(a, v(u(c))+1540)) = V
	*I(p.Add(a, v(u(c))+1524)) = V
	cs = c + 1600
	*J(p.Add(a, base.MemoryEA(m, v(u(cs)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1592, 8))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1608, 4))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1612, 4))) = ag
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1616, 4))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1620, 8))) = 4575657221408423936
	Fn25765(m, cs, 10)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1628, 4))) = l1
	kb = 0
	*B(p.Add(a, v(u(c))+1239)) = b(kb)
	kc = Fn25881(m, l0, c+1240, c+1239)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	if kc != 0 {
		h = c
		aQ = 0
		goto F
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	ke = i(*B(p.Add(a, v(u(c))+1239)))
	if ke != 1 {
		goto a1
	}
	if ai == 0 {
		goto G
	}
	kf = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if kf == 0 {
		goto G
	}
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 244, 4)))
	if eG == 0 {
		goto G
	}
	kg = Fn9639(m, eG+56, 9329428, 98)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
G:
	ki = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 603, 1))) = b(ki)
	*I(p.Add(a, v(u(g))+568)) = 383080
	kj = Fn25645(m, g)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	h = c
	aQ = kj
F:
	iW = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 1600, 4))) = iW
	iX = *I(p.Add(a, v(u(h))+1564))
	if iX == iW {
		goto a2
	}
	vj = *I(p.Add(a, v(u(h))+1560))
	aR = vj + 56
	iY = iX
a3:
	iZ = aR + 16
	vk = *I(p.Add(a, base.MemoryEA(m, v(u(iZ)), 0, 4)))
	if vk == 0 {
		goto a4
	}
	*I(p.Add(a, u(iZ))) = 0
a4:
	vl = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	if vl == 0 {
		goto a5
	}
	*I(p.Add(a, u(aR))) = 0
a5:
	i0 = iY + -1
	if i0 != 0 {
		aR = aR + 80
		iY = i0
		goto a3
	}
	*I(p.Add(a, v(u(h))+1564)) = 0
a2:
	i1 = *I(p.Add(a, v(u(h))+1548))
	if i1 == 0 {
		goto a6
	}
	vm = *I(p.Add(a, v(u(h))+1544))
	cd = vm + 36
	i2 = i1
a7:
	vn = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	if vn == 0 {
		goto a8
	}
	*I(p.Add(a, u(cd))) = 0
a8:
	i3 = i2 + -1
	if i3 != 0 {
		cd = cd + 56
		i2 = i3
		goto a7
	}
	*I(p.Add(a, v(u(h))+1548)) = 0
a6:
	i4 = *I(p.Add(a, v(u(h))+1532))
	if i4 == 0 {
		goto a9
	}
	vo = *I(p.Add(a, v(u(h))+1528))
	aS = vo + 16
	i5 = i4
ba:
	i6 = aS + 16
	vp = *I(p.Add(a, base.MemoryEA(m, v(u(i6)), 0, 4)))
	if vp == 0 {
		goto bb
	}
	*I(p.Add(a, u(i6))) = 0
bb:
	vq = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	if vq == 0 {
		goto bc
	}
	*I(p.Add(a, u(aS))) = 0
bc:
	i7 = i5 + -1
	if i7 != 0 {
		aS = aS + 48
		i5 = i7
		goto ba
	}
	*I(p.Add(a, v(u(h))+1532)) = 0
a9:
	vr = *I(p.Add(a, v(u(h))+1264))
	if vr == 0 {
		goto bd
	}
	*I(p.Add(a, v(u(h))+1264)) = 0
bd:
	vs = *I(p.Add(a, v(u(h))+1248))
	if vs == 0 {
		dX = h
		dY = aQ
		goto ad
	}
	ce = h + 1240
	vt = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 8, 4)))
	if vt == 0 {
		goto be
	}
	i8 = 0
	dW = i8
	i9 = i8
bf:
	vu = *I(p.Add(a, v(u(ce))+4))
	az = vu + dW
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(az+12)), 0, 4)))
	if cf == 0 {
		goto bg
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(az+16)), 0, 4))) = cf
	vv = *I(p.Add(a, base.MemoryEA(m, v(u(az+20)), 0, 4)))
	Fn9018(m, cf, vv-cf)
	a = m.M
bg:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	if cg == 0 {
		goto bh
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(az+4)), 0, 4))) = cg
	vw = *I(p.Add(a, base.MemoryEA(m, v(u(az+8)), 0, 4)))
	Fn9018(m, cg, vw-cg)
	a = m.M
bh:
	ja = i9 + 1
	vx = *I(p.Add(a, v(u(ce))+8))
	if u(ja) < u(vx) {
		dW = dW + 64
		i9 = ja
		goto bf
	}
be:
	*I(p.Add(a, v(u(ce))+8)) = 0
	dX = h
	dY = aQ
	goto ad
E:
	return 0
aX:
	en = em
	goto aY
a0:
	jV = i(m.ExcTag)
	vy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	er = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1600, 4))) = er
	es = *I(p.Add(a, v(u(c))+1564))
	if es == er {
		goto bi
	}
	jW = *I(p.Add(a, v(u(c))+1560))
	aA = jW + 56
	et = es
bj:
	eu = aA + 16
	jX = *I(p.Add(a, base.MemoryEA(m, v(u(eu)), 0, 4)))
	if jX == 0 {
		goto bk
	}
	*I(p.Add(a, u(eu))) = 0
bk:
	jY = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	if jY == 0 {
		goto bl
	}
	*I(p.Add(a, u(aA))) = 0
bl:
	ev = et + -1
	if ev != 0 {
		aA = aA + 80
		et = ev
		goto bj
	}
	*I(p.Add(a, v(u(c))+1564)) = 0
bi:
	ew = *I(p.Add(a, v(u(c))+1548))
	if ew == 0 {
		goto bm
	}
	jZ = *I(p.Add(a, v(u(c))+1544))
	aY = jZ + 36
	ex = ew
bn:
	j0 = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	if j0 == 0 {
		goto bo
	}
	*I(p.Add(a, u(aY))) = 0
bo:
	ey = ex + -1
	if ey != 0 {
		aY = aY + 56
		ex = ey
		goto bn
	}
	*I(p.Add(a, v(u(c))+1548)) = 0
bm:
	ez = *I(p.Add(a, v(u(c))+1532))
	if ez == 0 {
		goto bp
	}
	j1 = *I(p.Add(a, v(u(c))+1528))
	aB = j1 + 16
	eA = ez
bq:
	eB = aB + 16
	j2 = *I(p.Add(a, base.MemoryEA(m, v(u(eB)), 0, 4)))
	if j2 == 0 {
		goto br
	}
	*I(p.Add(a, u(eB))) = 0
br:
	j3 = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	if j3 == 0 {
		goto bs
	}
	*I(p.Add(a, u(aB))) = 0
bs:
	eC = eA + -1
	if eC != 0 {
		aB = aB + 48
		eA = eC
		goto bq
	}
	*I(p.Add(a, v(u(c))+1532)) = 0
bp:
	j4 = *I(p.Add(a, v(u(c))+1264))
	if j4 == 0 {
		goto bt
	}
	*I(p.Add(a, v(u(c))+1264)) = 0
bt:
	j5 = *I(p.Add(a, v(u(c))+1248))
	if j5 == 0 {
		goto bu
	}
	aZ = c + 1240
	j6 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8, 4)))
	if j6 == 0 {
		goto bv
	}
	eD = 0
	ct = eD
	eE = eD
bw:
	j7 = *I(p.Add(a, v(u(aZ))+4))
	ah = j7 + ct
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ah+12)), 0, 4)))
	if a0 == 0 {
		goto bx
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah+16)), 0, 4))) = a0
	j8 = *I(p.Add(a, base.MemoryEA(m, v(u(ah+20)), 0, 4)))
	Fn9018(m, a0, j8-a0)
	a = m.M
bx:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if a1 == 0 {
		goto by
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah+4)), 0, 4))) = a1
	j9 = *I(p.Add(a, base.MemoryEA(m, v(u(ah+8)), 0, 4)))
	Fn9018(m, a1, j9-a1)
	a = m.M
by:
	eF = eE + 1
	ka = *I(p.Add(a, v(u(aZ))+8))
	if u(eF) < u(ka) {
		ct = ct + 64
		eE = eF
		goto bw
	}
bv:
	*I(p.Add(a, v(u(aZ))+8)) = 0
bu:
	{
		m.ExcTag = u(jV)
		m.ExcVals[0] = v(vy)
		m.ExcPending = 1
	}
	goto E
a:
	ve = i(m.ExcTag)
	w2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = c + 1240
	iS = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 360, 4))) = iS
	Fn25825(m, c+1556)
	a = m.M
	iT = *I(p.Add(a, v(u(T))+308))
	if iT == iS {
		goto bz
	}
	vf = *I(p.Add(a, v(u(T))+304))
	iU = iT
	cc = vf + 36
bA:
	vg = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 4)))
	if vg == 0 {
		goto bB
	}
	*I(p.Add(a, u(cc))) = 0
bB:
	iV = iU + -1
	if iV != 0 {
		iU = iV
		cc = cc + 56
		goto bA
	}
	*I(p.Add(a, v(u(T))+308)) = 0
bz:
	Fn25826(m, c+1524)
	a = m.M
	vh = *I(p.Add(a, v(u(T))+24))
	if vh == 0 {
		goto bC
	}
	*I(p.Add(a, v(u(T))+24)) = 0
bC:
	vi = *I(p.Add(a, v(u(T))+8))
	if vi == 0 {
		goto bD
	}
	Fn25769(m, T)
	a = m.M
bD:
	{
		m.ExcTag = u(ve)
		m.ExcVals[0] = v(w2)
		m.ExcPending = 1
	}
	goto E
a1:
	if ai == 0 {
		goto H
	}
	kl = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if kl == 0 {
		goto H
	}
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 244, 4)))
	if eH == 0 {
		goto H
	}
	km = Fn9639(m, eH+56, 9359890, 1)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
H:
	eI = *I(p.Add(a, v(u(c))+1572))
	if eI == 0 {
		goto bE
	}
	a2 = 0
	eJ = eI
bF:
	ko = *I(p.Add(a, v(u(c))+1560))
	eK = ko + a2*80
	vz = *J(p.Add(a, base.MemoryEA(m, v(u(eK)), 16, 8)))
	if base.I64_popcnt(vz) != 1 {
		cu = eJ
		goto bG
	}
	kp = *I(p.Add(a, u(eK)))
	jb = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+784)), 0, 8))) = jb
	*J(p.Add(a, v(u(c))+776)) = jb
	eL = 0
	Fn25762(m, l0, kp, c+776, eL, a2, eL, c+1240)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	kr = *I(p.Add(a, v(u(c))+1572))
	cu = kr
bG:
	eM = a2 + 1
	if u(eM) < u(cu) {
		a2 = eM
		eJ = cu
		goto bF
	}
bE:
	eN = *I(p.Add(a, v(u(c))+1532))
	if eN == 0 {
		goto bH
	}
	eO = *I(p.Add(a, v(u(c))+1528))
	aj = eO
bI:
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 32, 4)))
	if eP == 0 {
		goto bJ
	}
	eQ = *I(p.Add(a, v(u(aj))+28))
	cv = eQ
bK:
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 0, 4)))
	*I(p.Add(a, v(u(c))+776)) = eR
	eS = Fn25770(m, cs, c+776)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	if eS != 0 {
		goto bL
	}
	eT = -1
bM:
	ku = *I(p.Add(a, v(u(aj))+4))
	kv = *I(p.Add(a, u(aj)))
	Fn25762(m, l0, eR, ku, kv, eT, 1, c+1240)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	eU = cv + 4
	if eU != eQ+eP<<2 {
		cv = eU
		goto bK
	}
bJ:
	eV = aj + 48
	if eV != eO+eN*48 {
		aj = eV
		goto bI
	}
bH:
	eW = *I(p.Add(a, v(u(c))+1544))
	kx = *I(p.Add(a, v(u(c))+1548))
	L = eW
bN:
	if L == eW+kx*56 {
		goto bO
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	cw = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 116, 4))) = cw
	jc = 0
	*J(p.Add(a, v(u(A))+108)) = jc
	eX = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(A))+104)) = eX
	*I(p.Add(a, v(u(A))+100)) = cw
	*J(p.Add(a, v(u(A))+92)) = jc
	*I(p.Add(a, v(u(A))+88)) = eX
	eY = *I(p.Add(a, v(u(A))+80))
	if eY == cw {
		dU = A
		goto bP
	}
	eZ = *I(p.Add(a, v(u(A))+76))
	cx = eZ
bQ:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 4)))
	jd = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+784)), 0, 8))) = jd
	*J(p.Add(a, v(u(c))+776)) = jd
	*J(p.Add(a, v(u(c))+800)) = 1
	ky = *I(p.Add(a, u(L)))
	kz = *I(p.Add(a, base.MemoryEA(m, v(u(ky)), 28, 4)))
	w3 = Fn19052(m, l0, ak, kz)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	*D(p.Add(a, v(u(c))+792)) = w3
	e0 = 0
	*I(p.Add(a, v(u(c))+788)) = e0
	*J(p.Add(a, v(u(c))+780)) = 0
	kB = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(c))+776)) = kB
	*I(p.Add(a, v(u(c))+632)) = c + 776
	*I(p.Add(a, v(u(c))+1076)) = l1
	*I(p.Add(a, v(u(c))+1080)) = c + 632
	*I(p.Add(a, v(u(c))+412)) = e0
	*I(p.Add(a, v(u(c))+408)) = 14882
	kC = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	kD = *I(p.Add(a, base.MemoryEA(m, v(u(kC)), 300, 4)))
	vA = *J(p.Add(a, v(u(c))+408))
	*J(p.Add(a, v(u(c))+232)) = vA
	kE = m.T0[kD].(func(*base.Module, i, i, i, i) i)(m, ak, c+232, 2, c+1076)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+408)) = 1
	e1 = *I(p.Add(a, v(u(c))+1564))
	if u(e1) < 64 {
		goto bR
	}
	kG = *I(p.Add(a, v(u(l0))+12))
	Fn19048(m, c+408, kG, e1)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
bR:
	kI = *I(p.Add(a, v(u(c))+1572))
	W = kI
bS:
	kJ = *I(p.Add(a, v(u(c))+1564))
	if u(W) < u(kJ) {
		goto bT
	}
	vB = *J(p.Add(a, v(u(c))+408))
	*J(p.Add(a, v(u(c))+800)) = vB
	kK = *I(p.Add(a, u(L)))
	Fn25772(m, kK+104, c+776)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	e2 = cx + 4
	if e2 != eZ+eY<<2 {
		cx = e2
		goto bQ
	}
	kM = *I(p.Add(a, u(L)))
	dU = kM
bP:
	iQ = *I(p.Add(a, base.MemoryEA(m, v(u(dU)), 60, 4)))
	u5 = *I(p.Add(a, base.MemoryEA(m, v(u(dU)), 64, 4)))
	cb = iQ
bU:
	if cb != iQ+u5<<2 {
		goto bV
	}
	L = L + 56
	goto bN
bL:
	kt = *I(p.Add(a, base.MemoryEA(m, v(u(eS)), 12, 4)))
	eT = kt
	goto bM
bO:
	kZ = *I(p.Add(a, v(u(l1))+156))
	if kZ != 0 {
		goto r
	}
	k0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 432, 4)))
	if k0 != 0 {
		goto r
	}
	k1 = i(*B(p.Add(a, v(u(g))+385)))
	if k1 != 0 {
		goto r
	}
	k2 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 512, 4)))
	if k2 != 14814388 {
		goto r
	}
	C = 0
af:
	*J(p.Add(a, v(u(c))+1224)) = 1
	e7 = *I(p.Add(a, v(u(c))+1564))
	if u(e7) < 64 {
		goto bW
	}
	lf = *I(p.Add(a, v(u(l0))+12))
	Fn19048(m, c+1224, lf, e7)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
bW:
	X = 0
bX:
	lh = *I(p.Add(a, v(u(c))+1564))
	if u(lh) <= u(X) {
		goto bY
	}
	li = *I(p.Add(a, v(u(c))+1560))
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(li+X*80)), 0, 4)))
	*I(p.Add(a, v(u(c))+780)) = 0
	*I(p.Add(a, v(u(c))+776)) = 14883
	lj = *I(p.Add(a, base.MemoryEA(m, v(u(e8)), 0, 4)))
	lk = *I(p.Add(a, base.MemoryEA(m, v(u(lj)), 300, 4)))
	vD = *J(p.Add(a, v(u(c))+776))
	*J(p.Add(a, u(c))) = vD
	ll = m.T0[lk].(func(*base.Module, i, i, i, i) i)(m, e8, c, 2, c+408)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	if ll == 0 {
		goto ag
	}
	d0 = *J(p.Add(a, v(u(c))+1224))
	if d0&1 == 0 {
		goto bZ
	}
	*J(p.Add(a, v(u(c))+1224)) = d0 | j(1)<<(uint(base.I64_extend_i32_u(X+1))%64)
ag:
	X = X + 1
	goto bX
bT:
	kN = *I(p.Add(a, v(u(c))+1560))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(kN+W*80)), 0, 4)))
	if al == ak {
		goto i
	}
	kO = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 292, 4)))
	if kO == 0 {
		goto i
	}
	kP = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	kQ = *I(p.Add(a, base.MemoryEA(m, v(u(kP)), 116, 4)))
	kR = m.T0[kQ].(func(*base.Module, i) i)(m, al)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	if kR != 2 {
		goto i
	}
	kT = *I(p.Add(a, u(al)))
	kU = *I(p.Add(a, base.MemoryEA(m, v(u(kT)), 672, 4)))
	kV = m.T0[kU].(func(*base.Module, i) i)(m, al)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	if kV != 1 {
		goto i
	}
	kX = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 292, 4)))
	kY = *I(p.Add(a, v(u(ak))+292))
	if kX != kY {
		goto i
	}
	dZ = *J(p.Add(a, v(u(c))+408))
	if dZ&1 == 0 {
		goto b0
	}
	*J(p.Add(a, v(u(c))+408)) = dZ | j(1)<<(uint(base.I64_extend_i32_u(W+1))%64)
i:
	W = W + 1
	goto bS
b0:
	e3 = base.I32_wrap_i64(dZ) + i(u(W)>>3)&536870904
	vC = *J(p.Add(a, base.MemoryEA(m, v(u(e3)), 8, 8)))
	*J(p.Add(a, v(u(e3))+8)) = vC | j(1)<<(uint(base.I64_extend_i32_u(W&63))%64)
	goto i
r:
	a3 = *I(p.Add(a, v(u(g))+224))
	e4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 8, 4)))
	k3 = *I(p.Add(a, v(u(a3))+4))
	am = k3
b1:
	if e4 == am {
		goto ah
	}
	k4 = *I(p.Add(a, u(a3)))
	k5 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 20, 4)))
	e5 = 2
	k6 = *I(p.Add(a, base.MemoryEA(m, v(u(k4+k5<<(uint(e5)%32)+i(u(am)>>6)&67108860)), 0, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(k6+am&255<<(uint(e5)%32))), 0, 4)))
	k7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cy)), 98, 1))))
	switch k7 + -252 {
	case 0, 3:
		goto ah
	default:
	}
	k8 = *I(p.Add(a, v(u(cy))+80))
	k9 = *I(p.Add(a, v(u(cy))+44))
	la = *I(p.Add(a, base.MemoryEA(m, v(u(k9)), 88, 4)))
	lb = base.I32_div_u_s(k8, la)
	if u(lb) < 513 {
		am = am + 1
		goto b1
	}
ah:
	e6 = l1 + 344
	a4 = base.B2i32(e4 != am)
b2:
	if a4&1 != 0 {
		C = a4
		goto af
	}
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(e6)), 0, 4)))
	if cz == 0 {
		C = a4
		goto af
	}
	lc = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 100, 4)))
	ld = Fn14569(m, lc)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	e6 = cz + 212
	a4 = ld
	goto b2
bY:
	vF = *J(p.Add(a, v(u(c))+1224))
	*J(p.Add(a, v(u(c))+1576)) = vF
	*J(p.Add(a, v(u(c))+1224)) = 1
	fa = 0
	ln = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 524, 4)))
	fb = *I(p.Add(a, base.MemoryEA(m, v(u(ln)), 8, 4)))
	if fb != 0 {
		a6 = fa
		cA = fa
		goto b3
	}
	lo = *I(p.Add(a, v(u(l0))+1024))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(lo)), 4, 4)))
	a6 = base.B2i32(a5 == 7) | base.B2i32(a5 == 74)
	cA = base.B2i32(a5 == 4) | base.B2i32(a5 == 75)
b3:
	if a6 != 0 {
		goto b4
	}
	je = 0
	if cA == 0 {
		ci = je
		ae = je
		goto ai
	}
b4:
	jf = 0
	fc = *I(p.Add(a, v(u(l1))+344))
	if fc == 0 {
		aT = jf
		goto b5
	}
	an = fc
	d1 = 0
b6:
	lp = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 490, 1))))
	if lp != 0 {
		goto b7
	}
	lq = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 492, 1))))
	if lq != 1 {
		d2 = d1
		goto b8
	}
b7:
	fd = *I(p.Add(a, v(u(an))+100))
	lr = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(fd)), 1698, 1))) = b(lr)
	*J(p.Add(a, v(u(fd))+104)) = 0
	vG = *J(p.Add(a, v(u(an))+48))
	d2 = vG | d1
b8:
	fe = *I(p.Add(a, v(u(an))+212))
	if fe != 0 {
		an = fe
		d1 = d2
		goto b6
	}
	aT = d2
b5:
	ls = *I(p.Add(a, v(u(c))+1532))
	if ls == 0 {
		ci = jf
		ae = aT
		goto ai
	}
	jg = 0
	ch = jg
	ac = jg
b9:
	lt = *I(p.Add(a, v(u(c))+1528))
	ff = base.I32_wrap_i64(ch)
	lu = *I(p.Add(a, base.MemoryEA(m, v(u(lt+ff*48)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(lu)), 220, 4)))
	vH = *J(p.Add(a, base.MemoryEA(m, v(u(a7)), 48, 8)))
	if vH&aT == 0 {
		ad = ac
		goto l
	}
	lv = *I(p.Add(a, v(u(c))+1628))
	lw = *I(p.Add(a, base.MemoryEA(m, v(u(lv)), 344, 4)))
	fg = Fn23930(m, a7, lw, 0)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	if a6 == 0 {
		goto ca
	}
	if fg != 0 {
		ad = ac
		goto l
	}
aj:
	vO = *J(p.Add(a, v(u(a7))+48))
	ad = vO | ac
l:
	jj = ch + 1
	vP = j(*U(p.Add(a, v(u(c))+1532)))
	if v(jj) < v(vP) {
		ch = jj
		ac = ad
		goto b9
	}
	ci = ad
	ae = aT
ai:
	fG = *I(p.Add(a, v(u(l1))+76))
	mv = *I(p.Add(a, base.MemoryEA(m, v(u(fG)), 8, 4)))
	if mv != 0 {
		goto cb
	}
	jk = 0
	ck = jk
	cl = jk
ak:
	o = Fn25982(m, c+1076, l0)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	bm = 0
	*I(p.Add(a, v(u(c))+1072)) = bm
	cm = 0
	*J(p.Add(a, v(u(c))+1064)) = cm
	bn = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(c))+1060)) = bn
	*I(p.Add(a, v(u(c))+1056)) = bm
	*J(p.Add(a, v(u(c))+1048)) = cm
	*I(p.Add(a, v(u(c))+1044)) = bn
	*I(p.Add(a, v(u(c))+1040)) = bm
	*J(p.Add(a, v(u(c))+1032)) = cm
	*I(p.Add(a, v(u(c))+1028)) = bn
	*I(p.Add(a, v(u(c))+1024)) = bm
	*J(p.Add(a, v(u(c))+1016)) = cm
	*I(p.Add(a, v(u(c))+1012)) = bn
	cS = -1
	*I(p.Add(a, v(u(c))+1008)) = cS
	*I(p.Add(a, v(u(c))+1004)) = cS
	*I(p.Add(a, v(u(c))+1000)) = cS
	Fn26036(m, l0, c+1240, l1, o, c+1060, c+1008, c+1004, c+1000, c+1044, c+1028, c+1012)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto d
	}
	f0 = *I(p.Add(a, v(u(c))+1572))
	if f0 == 0 {
		goto cc
	}
	f1 = *I(p.Add(a, v(u(c))+1560))
	cT = f1
cd:
	f2 = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 0, 4)))
	*J(p.Add(a, v(u(c))+776)) = 4294967664
	ns = *I(p.Add(a, base.MemoryEA(m, v(u(f2)), 0, 4)))
	nt = *I(p.Add(a, base.MemoryEA(m, v(u(ns)), 300, 4)))
	vT = *J(p.Add(a, v(u(c))+776))
	*J(p.Add(a, v(u(c))+176)) = vT
	nu = m.T0[nt].(func(*base.Module, i, i, i, i) i)(m, f2, c+176, 2, 0)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto d
	}
	if nu != 0 {
		goto m
	}
	f3 = cT + 80
	if f3 != f1+f0*80 {
		cT = f3
		goto cd
	}
cc:
	f4 = *I(p.Add(a, v(u(c))+1548))
	if f4 == 0 {
		goto ce
	}
	f5 = *I(p.Add(a, v(u(c))+1544))
	cU = f5
cf:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 0, 4)))
	nw = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 136, 4)))
	nx = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 140, 4)))
	if nw != nx {
		goto al
	}
	f6 = *I(p.Add(a, v(u(ao))+80))
	if f6 == 0 {
		goto cg
	}
	f7 = *I(p.Add(a, v(u(ao))+76))
	cV = f7
ch:
	f8 = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 0, 4)))
	*J(p.Add(a, v(u(c))+776)) = 4294967664
	ny = *I(p.Add(a, base.MemoryEA(m, v(u(f8)), 0, 4)))
	nz = *I(p.Add(a, base.MemoryEA(m, v(u(ny)), 300, 4)))
	vU = *J(p.Add(a, v(u(c))+776))
	*J(p.Add(a, v(u(c))+168)) = vU
	nA = m.T0[nz].(func(*base.Module, i, i, i, i) i)(m, f8, c+168, 2, 0)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto d
	}
	if nA != 0 {
		goto m
	}
	f9 = cV + 4
	if f9 != f7+f6<<2 {
		cV = f9
		goto ch
	}
cg:
	ga = *I(p.Add(a, v(u(ao))+64))
	if ga == 0 {
		goto al
	}
	gb = *I(p.Add(a, v(u(ao))+60))
	cW = gb
ci:
	gc = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 0, 4)))
	*J(p.Add(a, v(u(c))+776)) = 4294967664
	nC = *I(p.Add(a, base.MemoryEA(m, v(u(gc)), 0, 4)))
	nD = *I(p.Add(a, base.MemoryEA(m, v(u(nC)), 300, 4)))
	vV = *J(p.Add(a, v(u(c))+776))
	*J(p.Add(a, v(u(c))+160)) = vV
	nE = m.T0[nD].(func(*base.Module, i, i, i, i) i)(m, gc, c+160, 2, 0)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto d
	}
	if nE != 0 {
		goto m
	}
	gd = cW + 4
	if gd != gb+ga<<2 {
		cW = gd
		goto ci
	}
al:
	ge = cU + 56
	if ge != f5+f4*56 {
		cU = ge
		goto cf
	}
ce:
	nG = *I(p.Add(a, v(u(c))+1628))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(nG)), 300, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 224, 4)))
	gf = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 4, 4)))
	gg = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 8, 4)))
	if gf == gg {
		goto cj
	}
	bp = gf
ck:
	nH = *I(p.Add(a, u(bo)))
	nI = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 20, 4)))
	cY = 2
	nJ = *I(p.Add(a, base.MemoryEA(m, v(u(nH+nI<<(uint(cY)%32)+i(u(bp)>>6)&67108860)), 0, 4)))
	gh = *I(p.Add(a, base.MemoryEA(m, v(u(nJ+bp&255<<(uint(cY)%32))), 0, 4)))
	*J(p.Add(a, v(u(c))+776)) = 4294967664
	nK = *I(p.Add(a, base.MemoryEA(m, v(u(gh)), 0, 4)))
	nL = *I(p.Add(a, base.MemoryEA(m, v(u(nK)), 300, 4)))
	vW = *J(p.Add(a, v(u(c))+776))
	*J(p.Add(a, v(u(c))+152)) = vW
	nM = m.T0[nL].(func(*base.Module, i, i, i, i) i)(m, gh, c+152, cY, 0)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto d
	}
	if nM != 0 {
		goto m
	}
	gi = bp + 1
	if gi != gg {
		bp = gi
		goto ck
	}
cj:
	gj = cX + 448
cl:
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(gj)), 0, 4)))
	if cZ == 0 {
		goto cm
	}
	nO = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 12, 4)))
	gk = *I(p.Add(a, base.MemoryEA(m, v(u(nO)), 0, 4)))
	*J(p.Add(a, v(u(c))+776)) = 4294967664
	nP = *I(p.Add(a, base.MemoryEA(m, v(u(gk)), 0, 4)))
	nQ = *I(p.Add(a, base.MemoryEA(m, v(u(nP)), 300, 4)))
	vX = *J(p.Add(a, v(u(c))+776))
	*J(p.Add(a, v(u(c))+144)) = vX
	nR = m.T0[nQ].(func(*base.Module, i, i, i, i) i)(m, gk, c+144, 2, 0)
	a = m.M
	nS = m.ExcPending
	if nS != 0 {
		goto d
	}
	if nR != 0 {
		goto m
	}
	gj = cZ
	goto cl
bZ:
	e9 = base.I32_wrap_i64(d0) + i(u(X)>>3)&536870904
	vE = *J(p.Add(a, base.MemoryEA(m, v(u(e9)), 8, 8)))
	*J(p.Add(a, v(u(e9))+8)) = vE | j(1)<<(uint(base.I64_extend_i32_u(X&63))%64)
	goto ag
ca:
	if fg != 0 {
		ad = ac
		goto l
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 100, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1800, 4)))
	if a8 == 0 {
		goto am
	}
	fh = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 132, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 144, 4)))
	if u(cB) <= u(fh) {
		fl = 0
		goto cn
	}
	cC = fh
	fi = 0
co:
	ly = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 0, 4)))
	fj = base.I32_popcnt(ly) + fi
	fk = cC + 4
	if u(fk) < u(cB) {
		cC = fk
		fi = fj
		goto co
	}
	fl = fj
cn:
	lz = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 0, 4)))
	lA = *I(p.Add(a, v(u(a8))+140))
	if u(base.I32_popcnt(lz&(lA^-1))+fl) < 2 {
		goto am
	}
	lB = *I(p.Add(a, v(u(l))+344))
	lC = Fn26230(m, l, lB)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	if lC != 0 {
		ad = ac
		goto l
	}
am:
	if base.I64_popcnt(aT) == 1 {
		goto aj
	}
	lE = *I(p.Add(a, v(u(c))+1244))
	fm = ff << 6
	fn = lE + fm
	lF = *I(p.Add(a, base.MemoryEA(m, v(u(fn)), 16, 4)))
	lG = *I(p.Add(a, v(u(fn))+12))
	a9 = lG
cp:
	if a9 == lF {
		goto cq
	}
	lH = *I(p.Add(a, v(u(c))+1544))
	lI = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(lH+i(u(lI)>>1)*56)), 0, 4)))
	fo = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 60, 4)))
	lJ = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 64, 4)))
	bb = fo
cr:
	if bb != fo+lJ<<2 {
		goto cs
	}
	fp = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 76, 4)))
	lK = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 80, 4)))
	bc = fp
ct:
	if bc != fp+lK<<2 {
		goto cu
	}
	a9 = a9 + 4
	goto cp
cv:
	cD = l + 276
	cE = *I(p.Add(a, v(u(l))+344))
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 12, 4)))
	if u(cF) <= u(fA) {
		goto an
	}
	ml = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 0, 4)))
	cG = fA
	cH = ml
cw:
	mm = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 4)))
	mn = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 0, 4)))
	if mm&mn == 0 {
		goto cx
	}
	fE = 1
cy:
	mt = *I(p.Add(a, v(u(l))+280))
	fF = i(u(mt+31)>>3) & 536870908
	if fF == 0 {
		goto cz
	}
	mu = *I(p.Add(a, v(u(l))+276))
	base.MemoryFill(m, mu, i(0), fF)
cz:
	if fE != 0 {
		ad = ac
		goto l
	}
	goto aj
n:
	mi = i(m.ExcTag)
	vN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	mj = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 280, 4)))
	fz = i(u(mj+31)>>3) & 536870908
	if fz == 0 {
		goto cA
	}
	mk = *I(p.Add(a, v(u(l))+276))
	base.MemoryFill(m, mk, i(0), fz)
cA:
	{
		m.ExcTag = u(mi)
		m.ExcVals[0] = v(vN)
		m.ExcPending = 1
	}
	goto a
cq:
	lT = *I(p.Add(a, v(u(c))+1244))
	fs = lT + fm
	lU = *I(p.Add(a, base.MemoryEA(m, v(u(fs)), 4, 4)))
	lV = *I(p.Add(a, u(fs)))
	bd = lV
cB:
	if bd != lU {
		goto cC
	}
	jh = j(1) << (uint(ch) % 64)
	be = 0
cD:
	lW = *I(p.Add(a, v(u(c))+1572))
	if u(lW) <= u(be) {
		goto cv
	}
	lX = *I(p.Add(a, v(u(c))+1560))
	ft = lX + be*80
	ji = *J(p.Add(a, base.MemoryEA(m, v(u(ft)), 8, 8)))
	if jh == ji {
		goto ao
	}
	if ji&jh == 0 {
		goto ao
	}
	fu = *I(p.Add(a, u(ft)))
	*J(p.Add(a, v(u(c))+776)) = 4294967628
	lY = *I(p.Add(a, base.MemoryEA(m, v(u(fu)), 0, 4)))
	lZ = *I(p.Add(a, base.MemoryEA(m, v(u(lY)), 300, 4)))
	vK = *J(p.Add(a, v(u(c))+776))
	*J(p.Add(a, v(u(c))+184)) = vK
	l4 = m.T0[lZ].(func(*base.Module, i, i, i, i) i)(m, fu, c+184, 6, l)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto n
	}
ao:
	be = be + 1
	goto cD
cs:
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	*J(p.Add(a, v(u(c))+776)) = 4294967628
	lP = *I(p.Add(a, base.MemoryEA(m, v(u(fr)), 0, 4)))
	lQ = *I(p.Add(a, base.MemoryEA(m, v(u(lP)), 300, 4)))
	vJ = *J(p.Add(a, v(u(c))+776))
	*J(p.Add(a, v(u(c))+216)) = vJ
	lR = m.T0[lQ].(func(*base.Module, i, i, i, i) i)(m, fr, c+216, 6, l)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto n
	}
	bb = bb + 4
	goto cr
cu:
	fq = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	*J(p.Add(a, v(u(c))+776)) = 4294967628
	lL = *I(p.Add(a, base.MemoryEA(m, v(u(fq)), 0, 4)))
	lM = *I(p.Add(a, base.MemoryEA(m, v(u(lL)), 300, 4)))
	vI = *J(p.Add(a, v(u(c))+776))
	*J(p.Add(a, v(u(c))+208)) = vI
	lN = m.T0[lM].(func(*base.Module, i, i, i, i) i)(m, fq, c+208, 6, l)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto n
	}
	bc = bc + 4
	goto ct
cC:
	l6 = *I(p.Add(a, v(u(c))+1544))
	l7 = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l6+i(u(l7)>>1)*56)), 0, 4)))
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 60, 4)))
	l8 = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 64, 4)))
	bg = fv
cE:
	if bg != fv+l8<<2 {
		goto cF
	}
	fw = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 76, 4)))
	l9 = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 80, 4)))
	bh = fw
cG:
	if bh != fw+l9<<2 {
		goto cH
	}
	bd = bd + 4
	goto cB
cF:
	fy = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	*J(p.Add(a, v(u(c))+776)) = 4294967628
	me = *I(p.Add(a, base.MemoryEA(m, v(u(fy)), 0, 4)))
	mf = *I(p.Add(a, base.MemoryEA(m, v(u(me)), 300, 4)))
	vM = *J(p.Add(a, v(u(c))+776))
	*J(p.Add(a, v(u(c))+200)) = vM
	mg = m.T0[mf].(func(*base.Module, i, i, i, i) i)(m, fy, c+200, 6, l)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto n
	}
	bg = bg + 4
	goto cE
cH:
	fx = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	*J(p.Add(a, v(u(c))+776)) = 4294967628
	ma = *I(p.Add(a, base.MemoryEA(m, v(u(fx)), 0, 4)))
	mb = *I(p.Add(a, base.MemoryEA(m, v(u(ma)), 300, 4)))
	vL = *J(p.Add(a, v(u(c))+776))
	*J(p.Add(a, v(u(c))+192)) = vL
	mc = m.T0[mb].(func(*base.Module, i, i, i, i) i)(m, fx, c+192, 6, l)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto n
	}
	bh = bh + 4
	goto cG
an:
	mo = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 0, 4)))
	mp = *I(p.Add(a, v(u(cD))+8))
	fD = -1
	mq = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 12, 4)))
	mr = *I(p.Add(a, base.MemoryEA(m, v(u(mq)), 0, 4)))
	ms = *I(p.Add(a, v(u(cE))+8))
	fE = base.B2i32(mo&(mp^fD)&mr&(ms^fD) != 0)
	goto cy
cx:
	fB = 4
	fC = cG + fB
	if u(fC) < u(cF) {
		cG = fC
		cH = cH + fB
		goto cw
	}
	goto an
cb:
	jl = 0
	fH = *I(p.Add(a, v(u(c))+1532))
	if fH == 0 {
		d4 = jl
		goto cI
	}
	mw = *I(p.Add(a, v(u(c))+1528))
	jm = 0
	cI = mw
	d3 = jm
	jn = jm
cJ:
	mx = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 0, 4)))
	my = *I(p.Add(a, base.MemoryEA(m, v(u(mx)), 220, 4)))
	mz = i(*B(p.Add(a, base.MemoryEA(m, v(u(my)), 493, 1))))
	if mz != 0 {
		goto cK
	}
	jo = 0
cL:
	jp = jo | jn
	jq = d3 + 1
	if base.I64_extend_i32_u(fH) != jq {
		cI = cI + 48
		d3 = jq
		jn = jp
		goto cJ
	}
	d4 = jp
cI:
	mA = *I(p.Add(a, v(u(c))+1572))
	if mA == 0 {
		cL = fG
		d6 = jl
		goto cM
	}
	jr = 0
	cj = jr
	z = jr
cN:
	mB = *I(p.Add(a, v(u(c))+1560))
	fI = mB + base.I32_wrap_i64(cj)*80
	N = *I(p.Add(a, base.MemoryEA(m, v(u(fI)), 0, 4)))
	mC = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	mD = *I(p.Add(a, base.MemoryEA(m, v(u(mC)), 116, 4)))
	mE = m.T0[mD].(func(*base.Module, i) i)(m, N)
	a = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	if mE != 2 {
		t = z
		goto f
	}
	mG = *I(p.Add(a, u(N)))
	mH = *I(p.Add(a, base.MemoryEA(m, v(u(mG)), 672, 4)))
	mI = m.T0[mH].(func(*base.Module, i) i)(m, N)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	cJ = 1
	switch mI + -4 {
	case 0:
		goto cO
	case 1:
		goto cP
	case 2:
		goto cQ
	case 3:
		aC = cJ
		bi = cJ
		goto s
	default:
		t = z
	case 5:
		goto I
	}
f:
	js = cj + 1
	vR = j(*U(p.Add(a, v(u(c))+1572)))
	if v(js) < v(vR) {
		cj = js
		z = t
		goto cN
	}
	ni = *I(p.Add(a, v(u(l1))+76))
	cL = ni
	d6 = t
cM:
	fQ = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 0, 4)))
	nj = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 4, 4)))
	fR = *I(p.Add(a, base.MemoryEA(m, v(u(nj)), 0, 4)))
	if fQ == fR {
		ck = d6
		cl = d4
		goto ak
	}
	cM = fQ
cR:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 4, 4)))
	nk = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 196, 4)))
	if nk != 0 {
		goto o
	}
	fS = *I(p.Add(a, v(u(cN))+164))
	if fS == -1 {
		goto o
	}
	nl = *I(p.Add(a, v(u(cN))+192))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(nl)), 100, 4)))
	fT = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 212, 4)))
	if fT == 0 {
		goto o
	}
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 340, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 0, 4)))
	fU = i(*H(p.Add(a, base.MemoryEA(m, v(u(fT)), 104, 2))))
	nm = i(*B(p.Add(a, base.MemoryEA(m, v(u(cP+i(u(fU)>>3))), 0, 1))))
	if i(u(nm)>>(uint(fU&7)%32))&1 == 0 {
		goto o
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(cO)), 12, 4)))
	if u(cQ) <= u(cP) {
		fY = 0
		goto cS
	}
	cR = cP
	fV = 0
cT:
	nn = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 0, 4)))
	fW = base.I32_popcnt(nn) + fV
	fX = cR + 4
	if u(fX) < u(cQ) {
		cR = fX
		fV = fW
		goto cT
	}
	fY = fW
cS:
	no = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 0, 4)))
	np = *I(p.Add(a, v(u(cO))+8))
	if base.I32_popcnt(no&(np^-1))+fY != 1 {
		goto o
	}
	vS = *J(p.Add(a, v(u(bl))+104))
	*J(p.Add(a, v(u(bl))+104)) = vS | j(1)<<(uint(base.I64_extend_i32_u(fS))%64)
o:
	fZ = *I(p.Add(a, u(cM)))
	if fZ != fR {
		cM = fZ
		goto cR
	}
	ck = d6
	cl = d4
	goto ak
cK:
	jo = j(1) << (uint(d3) % 64)
	goto cL
I:
	bk = *I(p.Add(a, u(fI)))
	m5 = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	m6 = *I(p.Add(a, base.MemoryEA(m, v(u(m5)), 672, 4)))
	m7 = m.T0[m6].(func(*base.Module, i) i)(m, bk)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	d5 = j(1)<<(uint(cj)%64) | z
	if m7 != 9 {
		t = d5
		goto f
	}
	m9 = *I(p.Add(a, u(bk)))
	na = *I(p.Add(a, base.MemoryEA(m, v(u(m9)), 676, 4)))
	nb = m.T0[na].(func(*base.Module, i, i) i)(m, bk, 0)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	aE = nb
cU:
	fK = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 196, 4)))
	if fK != 0 {
		aE = fK
		goto cU
	}
	nd = *I(p.Add(a, v(u(aE))+192))
	ne = *I(p.Add(a, base.MemoryEA(m, v(u(nd)), 168, 4)))
	fL = *I(p.Add(a, base.MemoryEA(m, v(u(ne)), 76, 4)))
	fM = *I(p.Add(a, base.MemoryEA(m, v(u(fL)), 0, 4)))
	nf = *I(p.Add(a, base.MemoryEA(m, v(u(fL)), 4, 4)))
	fN = *I(p.Add(a, base.MemoryEA(m, v(u(nf)), 0, 4)))
	if fM == fN {
		goto cV
	}
	cK = fM
cW:
	ng = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 4, 4)))
	nh = *I(p.Add(a, base.MemoryEA(m, v(u(ng)), 196, 4)))
	if nh == aE {
		t = d5
		goto f
	}
	fO = *I(p.Add(a, u(cK)))
	if fO != fN {
		cK = fO
		goto cW
	}
cV:
	fP = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 244, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(fP)), 8, 8))) = 0
	*I(p.Add(a, v(u(fP))+4)) = 1
	t = d5
	goto f
s:
	mK = *I(p.Add(a, u(N)))
	mL = *I(p.Add(a, base.MemoryEA(m, v(u(mK)), 676, 4)))
	aD = m.T0[mL].(func(*base.Module, i, i) i)(m, N, aC)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	mN = *I(p.Add(a, u(N)))
	mO = *I(p.Add(a, base.MemoryEA(m, v(u(mN)), 676, 4)))
	bj = m.T0[mO].(func(*base.Module, i, i) i)(m, N, aC^1)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	mQ = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	mR = *I(p.Add(a, base.MemoryEA(m, v(u(mQ)), 116, 4)))
	mS = m.T0[mR].(func(*base.Module, i) i)(m, bj)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	if mS != 2 {
		t = z
		goto f
	}
	mU = *I(p.Add(a, u(bj)))
	mV = *I(p.Add(a, base.MemoryEA(m, v(u(mU)), 672, 4)))
	mW = m.T0[mV].(func(*base.Module, i) i)(m, bj)
	a = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	if mW != 8 {
		t = z
		goto f
	}
	mY = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	mZ = *I(p.Add(a, base.MemoryEA(m, v(u(mY)), 188, 4)))
	vQ = m.T0[mZ].(func(*base.Module, i) j)(m, aD)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	if vQ != 0 {
		t = z
		goto f
	}
	m1 = *I(p.Add(a, u(aD)))
	m2 = *I(p.Add(a, base.MemoryEA(m, v(u(m1)), 128, 4)))
	jE = m.T0[m2].(func(*base.Module, i) d)(m, aD)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	m4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 106, 1))))
	if m4 != 0 {
		t = z
		goto f
	}
	if bi == 0 {
		goto cX
	}
	if base.F64_ge(jE, d(0)) != 0 {
		goto I
	}
	t = z
	goto f
cP:
	fJ = 0
	aC = fJ
	bi = fJ
	goto s
cO:
	aC = 0
	bi = 1
	goto s
cQ:
	aC = cJ
	bi = 0
	goto s
cX:
	if base.F64_gt(jE, d(0)) == 0 {
		t = z
		goto f
	}
	goto I
t:
	iJ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 92, 4)))
	if iJ == 0 {
		goto cY
	}
	u0 = *I(p.Add(a, v(u(o))+88))
	aP = u0 + 24
	iK = iJ
cZ:
	u1 = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	if u1 == 0 {
		goto c0
	}
	*I(p.Add(a, u(aP))) = 0
c0:
	iL = aP + -16
	u2 = *I(p.Add(a, base.MemoryEA(m, v(u(iL)), 0, 4)))
	if u2 == 0 {
		goto c1
	}
	*I(p.Add(a, u(iL))) = 0
c1:
	iM = iK + -1
	if iM != 0 {
		aP = aP + 64
		iK = iM
		goto cZ
	}
cY:
	iN = *I(p.Add(a, v(u(o))+76))
	if iN == 0 {
		h = aN
		aQ = aO
		goto F
	}
	u3 = *I(p.Add(a, v(u(o))+72))
	ca = u3 + 12
	iO = iN
c2:
	u4 = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 4)))
	if u4 == 0 {
		goto c3
	}
	*I(p.Add(a, u(ca))) = 0
c3:
	iP = iO + -1
	if iP == 0 {
		h = aN
		aQ = aO
		goto F
	}
	ca = ca + 48
	iO = iP
	goto c2
m:
	aN = c
	aO = 0
	goto t
u:
	iz = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 4)))
	if iz == 0 {
		goto c4
	}
	iA = 0
	*I(p.Add(a, v(u(e))+184)) = iA
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 208, 4))) = iA
	iB = 18399584
	*I(p.Add(a, v(u(e))+192)) = iB
	*I(p.Add(a, v(u(e))+188)) = iB
	uW = *I(p.Add(a, v(u(e))+200))
	*I(p.Add(a, v(u(e))+196)) = uW
	dS = iz
c5:
	iC = *I(p.Add(a, base.MemoryEA(m, v(u(dS)), 0, 4)))
	Fn9058(m, dS)
	a = m.M
	if iC != 0 {
		dS = iC
		goto c5
	}
c4:
	iD = *I(p.Add(a, v(u(e))+144))
	if iD == 0 {
		goto c6
	}
	iE = 0
	*I(p.Add(a, v(u(e))+144)) = iE
	*I(p.Add(a, v(u(e))+168)) = iE
	iF = 18399584
	*I(p.Add(a, v(u(e))+152)) = iF
	*I(p.Add(a, v(u(e))+148)) = iF
	uX = *I(p.Add(a, v(u(e))+160))
	*I(p.Add(a, v(u(e))+156)) = uX
	dT = iD
c7:
	iG = *I(p.Add(a, base.MemoryEA(m, v(u(dT)), 0, 4)))
	Fn9058(m, dT)
	a = m.M
	if iG != 0 {
		dT = iG
		goto c7
	}
c6:
	iH = *I(p.Add(a, v(u(e))+20))
	if iH == 0 {
		aN = c
		aO = aM
		goto t
	}
	b9 = iH
c8:
	iI = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 4)))
	uY = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 20, 4)))
	if -1 < uY {
		goto c9
	}
	uZ = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 24, 4)))
	Fn9058(m, uZ)
	a = m.M
c9:
	if iI == 0 {
		aN = c
		aO = aM
		goto t
	}
	b9 = iI
	goto c8
ap:
	aM = 0
	goto u
p:
	uU = *I(p.Add(a, v(u(c))+636))
	if -1 < uU {
		aM = ay
		goto u
	}
	uV = *I(p.Add(a, v(u(c))+640))
	Fn9058(m, uV)
	a = m.M
	aM = ay
	goto u
v:
	uR = i(*S(p.Add(a, v(u(s))+11)))
	if -1 < uR {
		ay = aL
		goto p
	}
	uS = *I(p.Add(a, u(s)))
	uT = *I(p.Add(a, v(u(s))+8))
	Fn9018(m, uS, uT&2147483647)
	a = m.M
	ay = aL
	goto p
w:
	aL = 0
	goto v
q:
	uQ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 603, 1))) = b(uQ)
	xd = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 64, 8)))
	*D(p.Add(a, v(u(g))+192)) = xd
	xe = *D(p.Add(a, v(u(y))+56))
	iy = base.I32_trunc_sat_f64_s(base.F64_nearest(xe))
	*J(p.Add(a, v(u(g))+200)) = base.I64_extend_i32_s(iy)
	if 1 < u(iy) {
		aL = y
		goto v
	}
	wZ = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 96, 8)))
	w0 = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 104, 8)))
	if v(wZ-w0) < 2 {
		aL = y
		goto v
	}
	*J(p.Add(a, v(u(g))+200)) = 2
	aL = y
	goto v
da:
	uN = i(*S(p.Add(a, v(u(c))+419)))
	if -1 < uN {
		goto q
	}
	uO = *I(p.Add(a, v(u(c))+408))
	uP = *I(p.Add(a, v(u(c))+416))
	Fn9018(m, uO, uP&2147483647)
	a = m.M
	goto q
d:
	uK = i(m.ExcTag)
	wY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	uL = Fn25798(m, o)
	a = m.M
	uM = m.ExcPending
	if uM != 0 {
		goto a
	}
	{
		m.ExcTag = u(uK)
		m.ExcVals[0] = v(wY)
		m.ExcPending = 1
	}
	goto a
cm:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 536, 4)))
	if c0 == 0 {
		goto db
	}
	*J(p.Add(a, v(u(c))+776)) = 4294967664
	nT = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 0, 4)))
	nU = *I(p.Add(a, base.MemoryEA(m, v(u(nT)), 300, 4)))
	vY = *J(p.Add(a, v(u(c))+776))
	*J(p.Add(a, v(u(c))+136)) = vY
	gl = 0
	nV = m.T0[nU].(func(*base.Module, i, i, i, i) i)(m, c0, c+136, 2, gl)
	a = m.M
	nW = m.ExcPending
	if nW != 0 {
		goto d
	}
	if nV != 0 {
		aN = c
		aO = gl
		goto t
	}
db:
	c1 = *I(p.Add(a, v(u(l0))+v(k[0])))
	if c1 == 0 {
		goto J
	}
	nX = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 0, 4)))
	if nX == 0 {
		goto J
	}
	gm = *I(p.Add(a, base.MemoryEA(m, v(u(c1)), 244, 4)))
	if gm == 0 {
		goto J
	}
	nY = Fn9639(m, gm+56, 9324746, 23)
	a = m.M
	nZ = m.ExcPending
	if nZ != 0 {
		goto d
	}
J:
	gn = *I(p.Add(a, v(u(c))+1532))
	if gn == 0 {
		goto dc
	}
	n0 = *I(p.Add(a, v(u(c))+1528))
	c2 = n0
	gp = gn * 48
dd:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 0, 4)))
	n1 = *I(p.Add(a, v(u(l0))+1024))
	n2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n1)), 97, 1))))
	if n2 != 0 {
		goto de
	}
	gq = 8988
df:
	gr = l0 + gq
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 1812, 4))) = gr
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 1820, 4))) = aF
	n3 = *I(p.Add(a, base.MemoryEA(m, v(u(gr)), 4, 4)))
	n4 = Fn20586(m, n3, aF)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto d
	}
	*I(p.Add(a, v(u(aF))+1816)) = n4
	gs = gp + -48
	if gs != 0 {
		c2 = c2 + 48
		gp = gs
		goto dd
	}
dc:
	n6 = *I(p.Add(a, v(u(l0))+1024))
	gt = *I(p.Add(a, base.MemoryEA(m, v(u(n6)), 932, 4)))
	if gt == 0 {
		goto dg
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(gt)), 12, 4)))
	if bq != 0 {
		goto dh
	}
dg:
	gu = 0
	jt = 3
	ap = gu
	br = gu
di:
	n9 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	e = Fn25774(m, c+776, l0, l1, c+1240, o, c+1060, c+1044, c+1028, c+1012, cl, ck, ae, ci, C&1, jt, n9, br, ap)
	a = m.M
	oa = m.ExcPending
	if oa != 0 {
		goto d
	}
	ob = *I(p.Add(a, v(u(c))+1532))
	if ob != 1 {
		goto dj
	}
	oc = Fn25775(m, e, 0)
	a = m.M
	od = m.ExcPending
	if od != 0 {
		goto g
	}
	if oc == 0 {
		goto h
	}
	oe = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	of = *I(p.Add(a, base.MemoryEA(m, v(u(oe)), 72, 4)))
	if of != 3 {
		goto h
	}
	goto ap
de:
	gq = 9000
	goto df
dh:
	n7 = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 428, 4)))
	n8 = *I(p.Add(a, v(u(bq))+412))
	vZ = *J(p.Add(a, v(u(bq))+400))
	jt = vZ
	ap = n7
	br = n8
	goto di
g:
	uH = i(m.ExcTag)
	wX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	uI = Fn25782(m, e)
	a = m.M
	uJ = m.ExcPending
	if uJ != 0 {
		goto d
	}
	{
		m.ExcTag = u(uH)
		m.ExcVals[0] = v(wX)
		m.ExcPending = 1
	}
	goto d
h:
	qm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	qn = *I(p.Add(a, base.MemoryEA(m, v(u(qm)), 72, 4)))
	if qn == 3 {
		goto ap
	}
	qo = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 568, 4)))
	if qo == 0 {
		goto dk
	}
	dk = *I(p.Add(a, v(u(l0))+v(k[0])))
	if dk == 0 {
		goto K
	}
	qp = *I(p.Add(a, base.MemoryEA(m, v(u(dk)), 0, 4)))
	if qp == 0 {
		goto K
	}
	hk = *I(p.Add(a, base.MemoryEA(m, v(u(dk)), 244, 4)))
	if hk == 0 {
		goto K
	}
	qq = Fn9639(m, hk+56, 9329936, 47)
	a = m.M
	qr = m.ExcPending
	if qr != 0 {
		goto g
	}
K:
	qs = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 603, 1))) = b(qs)
	qt = Fn25645(m, g)
	a = m.M
	qu = m.ExcPending
	if qu != 0 {
		goto g
	}
	aM = qt
	goto u
dj:
	og = Fn25776(m, c+1240, e)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto g
	}
	if og == 0 {
		goto h
	}
	oi = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	oj = *I(p.Add(a, base.MemoryEA(m, v(u(oi)), 72, 4)))
	if oj == 3 {
		goto h
	}
	ok = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 568, 4)))
	if ok != 0 {
		goto h
	}
	w = Fn26043(m, c+632, l0, c+1240)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto g
	}
	gv = e + 20
	bs = e + 8
	O = c + 416
dl:
	om = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = om
	Fn26058(m, 0, w)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto e
	}
	oo = *I(p.Add(a, u(l3)))
	Fn26059(m, l0, oo, c+1240, w)
	a = m.M
	op = m.ExcPending
	if op != 0 {
		goto e
	}
	c3 = *I(p.Add(a, v(u(l0))+v(k[0])))
	if c3 == 0 {
		goto x
	}
	oq = *I(p.Add(a, base.MemoryEA(m, v(u(c3)), 0, 4)))
	if oq == 0 {
		goto x
	}
	gw = *I(p.Add(a, base.MemoryEA(m, v(u(c3)), 244, 4)))
	if gw == 0 {
		goto x
	}
	or = Fn9639(m, gw+56, 9325419, 23)
	a = m.M
	os = m.ExcPending
	if os != 0 {
		goto e
	}
	Fn25867(m, c+408, c+1240)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto e
	}
	ou = *I(p.Add(a, v(u(c))+408))
	bt = i(*S(p.Add(a, v(u(c))+419)))
	ov = base.B2i32(bt < 0)
	if bt < 0 {
		goto dm
	}
	gx = c + 408
dn:
	ow = *I(p.Add(a, v(u(c))+412))
	if bt < 0 {
		goto do
	}
	gy = bt
dp:
	ox = Fn9639(m, or, gx, gy)
	a = m.M
	oy = m.ExcPending
	if oy != 0 {
		goto aq
	}
	oz = Fn9639(m, ox, 9329104, 47)
	a = m.M
	oA = m.ExcPending
	if oA != 0 {
		goto aq
	}
	oF = i(*S(p.Add(a, v(u(c))+419)))
	if -1 < oF {
		goto x
	}
	oG = *I(p.Add(a, v(u(c))+408))
	oH = *I(p.Add(a, v(u(c))+416))
	Fn9018(m, oG, oH&2147483647)
	a = m.M
x:
	if ap != 0 {
		goto dq
	}
	*I(p.Add(a, u(l3))) = -1
dq:
	ju = 3
	oI = *I(p.Add(a, v(u(l0))+1024))
	gz = *I(p.Add(a, base.MemoryEA(m, v(u(oI)), 932, 4)))
	if gz == 0 {
		d7 = ju
		goto ar
	}
	gA = *I(p.Add(a, base.MemoryEA(m, v(u(gz)), 12, 4)))
	if gA == 0 {
		d7 = ju
		goto ar
	}
	v1 = *J(p.Add(a, base.MemoryEA(m, v(u(gA)), 400, 8)))
	d7 = v1
ar:
	oJ = *I(p.Add(a, u(l3)))
	gB = Fn25774(m, c+408, l0, l1, c+1240, o, c+1060, c+1044, c+1028, c+1012, cl, ck, ae, ci, C&1, d7, oJ, br, ap)
	a = m.M
	oK = m.ExcPending
	if oK != 0 {
		goto e
	}
	v2 = *J(p.Add(a, base.MemoryEA(m, v(u(gB)), 0, 8)))
	*J(p.Add(a, u(e))) = v2
	oL = *I(p.Add(a, v(u(e))+24))
	oM = *I(p.Add(a, v(u(c))+432))
	if oL != oM {
		goto dr
	}
	oN = *I(p.Add(a, v(u(e))+28))
	if oN == 0 {
		goto L
	}
	gC = *I(p.Add(a, base.MemoryEA(m, v(u(gv)), 0, 4)))
	if gC == 0 {
		goto ds
	}
	bu = gC
dt:
	gD = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	oO = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 20, 4)))
	if -1 < oO {
		goto du
	}
	oP = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 24, 4)))
	Fn9058(m, oP)
	a = m.M
du:
	if gD != 0 {
		bu = gD
		goto dt
	}
ds:
	gE = *I(p.Add(a, v(u(e))+12))
	if gE == 0 {
		goto L
	}
	gF = gE << 2
	if gF == 0 {
		goto L
	}
	oQ = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	base.MemoryFill(m, oQ, i(0), gF)
L:
	gG = *I(p.Add(a, v(u(c))+416))
	*I(p.Add(a, v(u(e))+8)) = gG
	aG = *I(p.Add(a, v(u(c))+420))
	*I(p.Add(a, v(u(e))+12)) = aG
	gH = *I(p.Add(a, v(u(c))+436))
	*I(p.Add(a, v(u(e))+28)) = gH
	xg = *F(p.Add(a, v(u(c))+440))
	*F(p.Add(a, v(u(e))+32)) = xg
	gI = *I(p.Add(a, v(u(c))+428))
	*I(p.Add(a, v(u(e))+20)) = gI
	*J(p.Add(a, v(u(c))+416)) = 0
	if gH == 0 {
		goto as
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(gI)), 4, 4)))
	gJ = aG + -1
	if aG&gJ != 0 {
		goto dv
	}
	c4 = bv & gJ
at:
	*I(p.Add(a, base.MemoryEA(m, v(u(gG+c4<<2)), 0, 4))) = gv
	gK = 0
	*I(p.Add(a, v(u(c))+436)) = gK
	*I(p.Add(a, v(u(c))+428)) = gK
as:
	base.MemoryCopy(m, e+36, c+444, i(108))
	p5 = Fn15824(m, e+144, c+552)
	a = m.M
	p6 = m.ExcPending
	if p6 != 0 {
		goto e
	}
	p7 = Fn15824(m, e+184, c+592)
	a = m.M
	p8 = m.ExcPending
	if p8 != 0 {
		goto e
	}
	g8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 592, 4)))
	if g8 == 0 {
		goto dw
	}
	g9 = 0
	*I(p.Add(a, v(u(c))+592)) = g9
	p9 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 4)))
	*I(p.Add(a, v(u(c))+604)) = p9
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 616, 4))) = g9
	ha = 18399584
	*I(p.Add(a, v(u(c))+600)) = ha
	*I(p.Add(a, v(u(c))+596)) = ha
	di = g8
dx:
	hb = *I(p.Add(a, base.MemoryEA(m, v(u(di)), 0, 4)))
	Fn9058(m, di)
	a = m.M
	if hb != 0 {
		di = hb
		goto dx
	}
dw:
	hc = *I(p.Add(a, v(u(c))+552))
	if hc == 0 {
		goto dy
	}
	hd = 0
	*I(p.Add(a, v(u(c))+552)) = hd
	qa = *I(p.Add(a, v(u(c))+568))
	*I(p.Add(a, v(u(c))+564)) = qa
	*I(p.Add(a, v(u(c))+576)) = hd
	he = 18399584
	*I(p.Add(a, v(u(c))+560)) = he
	*I(p.Add(a, v(u(c))+556)) = he
	dj = hc
dz:
	hf = *I(p.Add(a, base.MemoryEA(m, v(u(dj)), 0, 4)))
	Fn9058(m, dj)
	a = m.M
	if hf != 0 {
		dj = hf
		goto dz
	}
dy:
	hg = *I(p.Add(a, v(u(c))+428))
	if hg == 0 {
		goto dA
	}
	bK = hg
dB:
	hh = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	qb = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 20, 4)))
	if -1 < qb {
		goto dC
	}
	qc = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 24, 4)))
	Fn9058(m, qc)
	a = m.M
dC:
	if hh != 0 {
		bK = hh
		goto dB
	}
dA:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1272, 8))) = 0
	qd = Fn25776(m, c+1240, e)
	a = m.M
	qe = m.ExcPending
	if qe != 0 {
		goto e
	}
	if qd == 0 {
		goto h
	}
	qj = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 568, 4)))
	if qj != 0 {
		goto h
	}
	qk = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	ql = *I(p.Add(a, base.MemoryEA(m, v(u(qk)), 72, 4)))
	if ql != 3 {
		goto dl
	}
	goto h
e:
	qf = i(m.ExcTag)
	wh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	hi = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 124, 4)))
	if hi == 0 {
		goto dD
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 128, 4))) = hi
dD:
	hj = 0
	*I(p.Add(a, v(u(w))+88)) = hj
	qg = *I(p.Add(a, v(u(w))+80))
	if qg == hj {
		goto dE
	}
	*I(p.Add(a, v(u(w))+80)) = 0
dE:
	qh = *I(p.Add(a, v(u(w))+28))
	if qh == 0 {
		goto dF
	}
	*I(p.Add(a, v(u(w))+28)) = 0
dF:
	qi = *I(p.Add(a, v(u(w))+12))
	if qi == 0 {
		goto dG
	}
	*I(p.Add(a, v(u(w))+12)) = 0
dG:
	{
		m.ExcTag = u(qf)
		m.ExcVals[0] = v(wh)
		m.ExcPending = 1
	}
	goto g
aq:
	oB = i(m.ExcTag)
	v0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	oC = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 419, 1))))
	if -1 < oC {
		goto dH
	}
	oD = *I(p.Add(a, v(u(c))+408))
	oE = *I(p.Add(a, v(u(c))+416))
	Fn9018(m, oD, oE&2147483647)
	a = m.M
dH:
	{
		m.ExcTag = u(oB)
		m.ExcVals[0] = v(v0)
		m.ExcPending = 1
	}
	goto e
dm:
	gx = ou
	goto dn
do:
	gy = ow
	goto dp
dr:
	xh = *F(p.Add(a, v(u(c))+440))
	*F(p.Add(a, v(u(e))+32)) = xh
	gL = *I(p.Add(a, v(u(e))+12))
	if gL == 0 {
		goto au
	}
	gM = gL << 2
	if gM == 0 {
		goto dI
	}
	oS = *I(p.Add(a, v(u(e))+8))
	base.MemoryFill(m, oS, i(0), gM)
dI:
	gN = 0
	*I(p.Add(a, v(u(e))+28)) = gN
	oT = *I(p.Add(a, v(u(e))+20))
	*I(p.Add(a, v(u(e))+20)) = gN
	oU = *I(p.Add(a, v(u(c))+428))
	E = oU
	x = oT
dJ:
	if x == 0 {
		goto av
	}
	oV = *I(p.Add(a, v(u(c))+436))
	if oV == 0 {
		goto dK
	}
	oW = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	c5 = c + 288
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	bx = base.I32_popcnt(q)
	if 1 < u(bx) {
		goto dL
	}
	aq = (q + -1) & bw
aw:
	gO = *I(p.Add(a, u(O)))
	gP = gO + aq<<2
	oY = *I(p.Add(a, base.MemoryEA(m, v(u(gP)), 0, 4)))
	ar = oY
dM:
	gQ = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if gQ != E {
		ar = gQ
		goto dM
	}
	if ar == c+428 {
		goto dN
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	if 1 < u(bx) {
		goto dO
	}
	c6 = by & (q + -1)
ax:
	if c6 == aq {
		goto ay
	}
dN:
	gR = *I(p.Add(a, u(E)))
	if gR == 0 {
		goto dP
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(gR)), 4, 4)))
	if 1 < u(bx) {
		goto dQ
	}
	c7 = bz & (q + -1)
az:
	if c7 == aq {
		goto ay
	}
dP:
	*I(p.Add(a, u(gP))) = 0
ay:
	gS = 0
	c8 = *I(p.Add(a, u(E)))
	if c8 == gS {
		c9 = gS
		goto aA
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 4, 4)))
	if 1 < u(bx) {
		goto dR
	}
	bB = bA & (q + -1)
aB:
	if bB == aq {
		c9 = c8
		goto aA
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(gO+bB<<2)), 0, 4))) = ar
	o2 = *I(p.Add(a, u(E)))
	c9 = o2
aA:
	*I(p.Add(a, u(ar))) = c9
	o3 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c5)), 8, 1))) = b(o3)
	*I(p.Add(a, u(c5))) = E
	*I(p.Add(a, u(E))) = 0
	*I(p.Add(a, v(u(c5))+4)) = c + 432
	o4 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	*I(p.Add(a, v(u(O))+20)) = o4 + -1
	aH = *I(p.Add(a, v(u(c))+288))
	v3 = *J(p.Add(a, base.MemoryEA(m, v(u(aH)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = v3
	gT = 16
	o5 = Fn25778(m, x+gT, aH+gT)
	a = m.M
	o6 = m.ExcPending
	if o6 != 0 {
		goto dS
	}
	v5 = *J(p.Add(a, base.MemoryEA(m, v(u(aH)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 8))) = v5
	gW = 56
	pd = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH+gW)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(x+gW)), 0, 1))) = b(pd)
	gX = 48
	v6 = *J(p.Add(a, base.MemoryEA(m, v(u(aH+gX)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+gX)), 0, 8))) = v6
	db = *I(p.Add(a, v(u(c))+288))
	if db == 0 {
		goto M
	}
	pe = i(*B(p.Add(a, v(u(c))+296)))
	if pe&1 == 0 {
		goto M
	}
	pf = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 20, 4)))
	if -1 < pf {
		goto M
	}
	pg = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 24, 4)))
	Fn9058(m, pg)
	a = m.M
M:
	ph = *I(p.Add(a, u(x)))
	pi = Fn25779(m, bs, x)
	a = m.M
	pj = m.ExcPending
	if pj != 0 {
		goto aC
	}
	E = oW
	x = ph
	goto dJ
dv:
	if u(bv) < u(aG) {
		c4 = bv
		goto at
	}
	oR = base.I32_rem_u_s(bv, aG)
	c4 = oR
	goto at
j:
	p2 = i(m.ExcTag)
	wg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	p3 = Fn25782(m, gB)
	a = m.M
	p4 = m.ExcPending
	if p4 != 0 {
		goto e
	}
	{
		m.ExcTag = u(p2)
		m.ExcVals[0] = v(wg)
		m.ExcPending = 1
	}
	goto e
au:
	pt = *I(p.Add(a, v(u(c))+428))
	G = pt
dT:
	pu = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 436, 4)))
	if pu == 0 {
		goto as
	}
	pv = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	dc = c + 288
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	bF = base.I32_popcnt(r)
	if 1 < u(bF) {
		goto dU
	}
	as = (r + -1) & bE
aD:
	gZ = *I(p.Add(a, u(O)))
	g0 = gZ + as<<2
	px = *I(p.Add(a, base.MemoryEA(m, v(u(g0)), 0, 4)))
	at = px
dV:
	g1 = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	if g1 != G {
		at = g1
		goto dV
	}
	if at == c+428 {
		goto dW
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	if 1 < u(bF) {
		goto dX
	}
	dd = bG & (r + -1)
aE:
	if dd == as {
		goto aF
	}
dW:
	g2 = *I(p.Add(a, u(G)))
	if g2 == 0 {
		goto dY
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(g2)), 4, 4)))
	if 1 < u(bF) {
		goto dZ
	}
	de = bH & (r + -1)
aG:
	if de == as {
		goto aF
	}
dY:
	*I(p.Add(a, u(g0))) = 0
aF:
	g3 = 0
	df = *I(p.Add(a, u(G)))
	if df == g3 {
		dg = g3
		goto aH
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(df)), 4, 4)))
	if 1 < u(bF) {
		goto d0
	}
	bJ = bI & (r + -1)
aI:
	if bJ == as {
		dg = df
		goto aH
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(gZ+bJ<<2)), 0, 4))) = at
	pB = *I(p.Add(a, u(G)))
	dg = pB
aH:
	*I(p.Add(a, u(at))) = dg
	pC = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(dc)), 8, 1))) = b(pC)
	*I(p.Add(a, u(dc))) = G
	*I(p.Add(a, u(G))) = 0
	*I(p.Add(a, v(u(dc))+4)) = c + 432
	pD = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	*I(p.Add(a, v(u(O))+20)) = pD + -1
	Y = *I(p.Add(a, v(u(c))+288))
	n = Fn25780(m, e+24)
	a = m.M
	pE = m.ExcPending
	if pE != 0 {
		goto y
	}
	d8 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = d8
	pF = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 16, 4)))
	v9 = *J(p.Add(a, v(u(Y))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+28)), 0, 8))) = d8
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 8))) = d8
	*J(p.Add(a, v(u(n))+8)) = v9
	*I(p.Add(a, v(u(n))+16)) = pF
	g4 = 16
	pG = Fn25778(m, n+g4, Y+g4)
	a = m.M
	pH = m.ExcPending
	if pH != 0 {
		goto d1
	}
	wc = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 8))) = wc
	g5 = 56
	pR = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y+g5)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n+g5)), 0, 1))) = b(pR)
	g6 = 48
	wd = *J(p.Add(a, base.MemoryEA(m, v(u(Y+g6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+g6)), 0, 8))) = wd
	aI = Y
d2:
	we = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	pS = Fn25781(m, bs, we)
	a = m.M
	pT = m.ExcPending
	if pT != 0 {
		g7 = aI
		goto aJ
	}
	*I(p.Add(a, v(u(n))+4)) = pS
	if aI == 0 {
		goto N
	}
	pU = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 1))))
	if pU&1 == 0 {
		goto N
	}
	pV = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 20, 4)))
	if -1 < pV {
		goto N
	}
	pW = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 24, 4)))
	Fn9058(m, pW)
	a = m.M
N:
	pX = Fn25779(m, bs, n)
	a = m.M
	pY = m.ExcPending
	if pY != 0 {
		g7 = n + 20
		goto aJ
	}
	G = pv
	goto dT
av:
	goto au
aC:
	pk = i(m.ExcTag)
	v7 = j(m.ExcVals[0])
	m.ExcPending = 0
	if pk == 0 {
		goto d3
	}
	m.ExcPending = 1
	goto j
dK:
	bC = x
d4:
	gV = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 4)))
	pb = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 20, 4)))
	if -1 < pb {
		goto d5
	}
	pc = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 24, 4)))
	Fn9058(m, pc)
	a = m.M
d5:
	if gV != 0 {
		bC = gV
		goto d4
	}
	goto av
dL:
	if u(bw) < u(q) {
		aq = bw
		goto aw
	}
	oX = base.I32_rem_u_s(bw, q)
	aq = oX
	goto aw
dO:
	if u(by) < u(q) {
		c6 = by
		goto ax
	}
	oZ = base.I32_rem_u_s(by, q)
	c6 = oZ
	goto ax
dQ:
	if u(bz) < u(q) {
		c7 = bz
		goto az
	}
	o0 = base.I32_rem_u_s(bz, q)
	c7 = o0
	goto az
dR:
	if u(bA) < u(q) {
		bB = bA
		goto aB
	}
	o1 = base.I32_rem_u_s(bA, q)
	bB = o1
	goto aB
dS:
	o7 = i(m.ExcTag)
	v4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4)))
	gU = 0
	*I(p.Add(a, v(u(c))+288)) = gU
	if da == gU {
		goto O
	}
	o8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 1))))
	if o8&1 == 0 {
		goto O
	}
	o9 = *I(p.Add(a, base.MemoryEA(m, v(u(da)), 20, 4)))
	if -1 < o9 {
		goto O
	}
	pa = *I(p.Add(a, base.MemoryEA(m, v(u(da)), 24, 4)))
	Fn9058(m, pa)
	a = m.M
O:
	{
		m.ExcTag = u(o7)
		m.ExcVals[0] = v(v4)
		m.ExcPending = 1
	}
	goto aC
d3:
	m.G0 = c
	pl = Fn9042(m, i(v7))
	a = m.M
	pm = m.ExcPending
	if pm != 0 {
		goto j
	}
	bD = x
d6:
	gY = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 4)))
	pn = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 20, 4)))
	if -1 < pn {
		goto d7
	}
	po = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 24, 4)))
	Fn9058(m, po)
	a = m.M
d7:
	if gY != 0 {
		bD = gY
		goto d6
	}
	Fn9045(m)
	a = m.M
	pp = m.ExcPending
	if pp != 0 {
		goto d8
	}
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	pq = i(m.ExcTag)
	v8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	pr = m.ExcPending
	if pr == 0 {
		{
			m.ExcTag = u(pq)
			m.ExcVals[0] = v(v8)
			m.ExcPending = 1
		}
		goto j
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	pZ = i(m.ExcTag)
	wf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	p0 = *I(p.Add(a, base.MemoryEA(m, v(u(g7)), 0, 4)))
	if -1 < p0 {
		goto d9
	}
	p1 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	Fn9058(m, p1)
	a = m.M
d9:
	{
		m.ExcTag = u(pZ)
		m.ExcVals[0] = v(wf)
		m.ExcPending = 1
	}
	goto j
dU:
	if u(bE) < u(r) {
		as = bE
		goto aD
	}
	pw = base.I32_rem_u_s(bE, r)
	as = pw
	goto aD
dX:
	if u(bG) < u(r) {
		dd = bG
		goto aE
	}
	py = base.I32_rem_u_s(bG, r)
	dd = py
	goto aE
dZ:
	if u(bH) < u(r) {
		de = bH
		goto aG
	}
	pz = base.I32_rem_u_s(bH, r)
	de = pz
	goto aG
d0:
	if u(bI) < u(r) {
		bJ = bI
		goto aI
	}
	pA = base.I32_rem_u_s(bI, r)
	bJ = pA
	goto aI
y:
	pN = i(m.ExcTag)
	wb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4)))
	if dh == 0 {
		goto P
	}
	pO = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 1))))
	if pO&1 == 0 {
		goto P
	}
	pP = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 20, 4)))
	if -1 < pP {
		goto P
	}
	pQ = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 24, 4)))
	Fn9058(m, pQ)
	a = m.M
P:
	{
		m.ExcTag = u(pN)
		m.ExcVals[0] = v(wb)
		m.ExcPending = 1
	}
	goto j
d1:
	pI = i(m.ExcTag)
	wa = j(m.ExcVals[0])
	m.ExcPending = 0
	if pI != 0 {
		m.ExcPending = 1
		goto y
	}
	m.G0 = c
	pJ = Fn9042(m, i(wa))
	a = m.M
	pK = m.ExcPending
	if pK != 0 {
		goto y
	}
	Fn9043(m)
	a = m.M
	pL = m.ExcPending
	if pL != 0 {
		goto y
	}
	pM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4)))
	aI = pM
	goto d2
dk:
	Fn25783(m, c+632, e)
	a = m.M
	qv = m.ExcPending
	if qv != 0 {
		goto g
	}
	qw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 480, 1))))
	if qw != 1 {
		goto ea
	}
	aJ = Fn13917(m, l0, g)
	a = m.M
	qx = m.ExcPending
	if qx != 0 {
		goto c
	}
	cn = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 88, 8))) = cn
	hl = *I(p.Add(a, v(u(l1))+92))
	qy = *I(p.Add(a, base.MemoryEA(m, v(u(hl)), 4, 4)))
	qz = *I(p.Add(a, base.MemoryEA(m, v(u(hl)), 8, 4)))
	*J(p.Add(a, v(u(aJ))+64)) = cn
	*J(p.Add(a, base.MemoryEA(m, v(u(aJ+72)), 0, 8))) = cn
	*D(p.Add(a, v(u(aJ))+56)) = base.F64_convert_i32_u(qz - qy)
	*J(p.Add(a, v(u(c))+400)) = cn
	wi = *J(p.Add(a, v(u(c))+400))
	*J(p.Add(a, v(u(c))+128)) = wi
	qA = Fn25784(m, e, aJ, c+632, c+128, 9359917)
	a = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto c
	}
ea:
	qC = *I(p.Add(a, v(u(c))+644))
	hm = *I(p.Add(a, v(u(c))+636))
	if hm < 0 {
		goto eb
	}
	dl = hm
ec:
	if dl != 0 {
		goto ed
	}
	qD = *I(p.Add(a, v(u(l0))+1024))
	Fn26679(m, c+408, qD)
	a = m.M
	qE = m.ExcPending
	if qE != 0 {
		goto c
	}
	qF = *I(p.Add(a, v(u(c))+412))
	if qF == 0 {
		goto ee
	}
	qG = *I(p.Add(a, v(u(c))+408))
	*I(p.Add(a, v(u(c))+16)) = qG
	Fn52178(m, 3889, 0, c+16)
	a = m.M
	qH = m.ExcPending
	if qH != 0 {
		goto c
	}
ef:
	ay = 0
	goto p
c:
	uE = i(m.ExcTag)
	wW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	uF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 636, 4)))
	if -1 < uF {
		goto eg
	}
	uG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 640, 4)))
	Fn9058(m, uG)
	a = m.M
eg:
	{
		m.ExcTag = u(uE)
		m.ExcVals[0] = v(wW)
		m.ExcPending = 1
	}
	goto g
ed:
	wl = *J(p.Add(a, v(u(l0))+3112))
	hn = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	*J(p.Add(a, v(u(l0))+3112)) = wl + base.I64_extend_i32_u(hn)
	dm = *I(p.Add(a, v(u(l0))+v(k[0])))
	if dm == 0 {
		goto z
	}
	qM = *I(p.Add(a, base.MemoryEA(m, v(u(dm)), 0, 4)))
	if qM == 0 {
		goto z
	}
	ho = *I(p.Add(a, base.MemoryEA(m, v(u(dm)), 244, 4)))
	if ho == 0 {
		goto z
	}
	hp = *I(p.Add(a, v(u(e))+20))
	if hp != 0 {
		goto eh
	}
	hv = 0
ei:
	*I(p.Add(a, v(u(c))+120)) = dl
	*I(p.Add(a, v(u(c))+116)) = hv
	*I(p.Add(a, v(u(c))+112)) = hn
	Fn18676(m, c+408, 9325535, c+112)
	a = m.M
	qO = m.ExcPending
	if qO != 0 {
		goto c
	}
	qP = *I(p.Add(a, v(u(c))+408))
	bM = i(*S(p.Add(a, v(u(c))+419)))
	qQ = base.B2i32(bM < 0)
	if bM < 0 {
		goto ej
	}
	hw = c + 408
ek:
	qR = *I(p.Add(a, v(u(c))+412))
	if bM < 0 {
		goto el
	}
	hx = bM
em:
	qS = Fn9639(m, ho+56, hw, hx)
	a = m.M
	qT = m.ExcPending
	if qT != 0 {
		goto en
	}
	qY = i(*S(p.Add(a, v(u(c))+419)))
	if -1 < qY {
		goto z
	}
	qZ = *I(p.Add(a, v(u(c))+408))
	q0 = *I(p.Add(a, v(u(c))+416))
	Fn9018(m, qZ, q0&2147483647)
	a = m.M
z:
	q1 = Fn25785(m, e)
	a = m.M
	q2 = m.ExcPending
	if q2 != 0 {
		goto c
	}
	if q1 == 0 {
		goto Q
	}
	q3 = *I(p.Add(a, v(u(c))+644))
	bN = *I(p.Add(a, v(u(c))+636))
	q4 = base.B2i32(bN < 0)
	if bN < 0 {
		goto eo
	}
	dn = bN
ep:
	if dn == 0 {
		goto Q
	}
	q5 = *I(p.Add(a, v(u(c))+640))
	if bN < 0 {
		goto eq
	}
	hy = c + 640
er:
	do = hy
	hz = dn << 2
es:
	hA = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 0, 4)))
	q6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(hA)), 0, 1))))
	if q6 == 21 {
		goto et
	}
	hB = hz + -4
	if hB == 0 {
		goto Q
	}
	do = do + 4
	hz = hB
	goto es
eb:
	dl = qC
	goto ec
ee:
	qI = *I(p.Add(a, v(u(l0))+1024))
	Fn26680(m, c+288, qI)
	a = m.M
	qJ = m.ExcPending
	if qJ != 0 {
		goto c
	}
	wj = *J(p.Add(a, v(u(c))+288))
	*J(p.Add(a, v(u(c))+392)) = wj
	qK = *I(p.Add(a, v(u(l0))+1024))
	wk = *J(p.Add(a, v(u(c))+392))
	*J(p.Add(a, v(u(c))+8)) = wk
	Fn26681(m, qK, c+8)
	a = m.M
	qL = m.ExcPending
	if qL != 0 {
		goto c
	}
	goto ef
eh:
	bL = hp
	hq = 0
eu:
	qN = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 28, 4)))
	hr = *I(p.Add(a, v(u(bL))+20))
	if hr < 0 {
		goto ev
	}
	hs = hr
ew:
	ht = hs + hq
	hu = *I(p.Add(a, u(bL)))
	if hu != 0 {
		bL = hu
		hq = ht
		goto eu
	}
	hv = ht
	goto ei
ev:
	hs = qN
	goto ew
en:
	qU = i(m.ExcTag)
	wm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	qV = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 419, 1))))
	if -1 < qV {
		goto ex
	}
	qW = *I(p.Add(a, v(u(c))+408))
	qX = *I(p.Add(a, v(u(c))+416))
	Fn9018(m, qW, qX&2147483647)
	a = m.M
ex:
	{
		m.ExcTag = u(qU)
		m.ExcVals[0] = v(wm)
		m.ExcPending = 1
	}
	goto c
ej:
	hw = qP
	goto ek
el:
	hx = qR
	goto em
Q:
	Fn25786(m, c+384, e)
	a = m.M
	re = m.ExcPending
	if re != 0 {
		goto c
	}
	dq = c + 632
	hD = c + 1240
	hE = 0
	rf = *I(p.Add(a, base.MemoryEA(m, v(u(dq)), 12, 4)))
	dr = *I(p.Add(a, v(u(dq))+4))
	if dr < hE {
		goto ey
	}
	hF = dr
ez:
	if hF != 1 {
		au = hE
		goto k
	}
	bO = 0
	rg = *I(p.Add(a, v(u(dq))+8))
	if dr < bO {
		goto eA
	}
	hG = c + 640
eB:
	hH = *I(p.Add(a, base.MemoryEA(m, v(u(hG)), 0, 4)))
	rh = i(*B(p.Add(a, base.MemoryEA(m, v(u(hH)), 0, 1))))
	if rh != 6 {
		au = bO
		goto k
	}
	jv = *J(p.Add(a, base.MemoryEA(m, v(u(hH)), 24, 8)))
	ds = base.I32_wrap_i64(jv)
	if ds&1 != 0 {
		goto eC
	}
	hI = *I(p.Add(a, base.MemoryEA(m, v(u(ds)), 0, 4)))
	if hI == 0 {
		goto R
	}
	dt = ds + 8
	hJ = hI
eD:
	wn = *J(p.Add(a, base.MemoryEA(m, v(u(dt)), 0, 8)))
	if base.B2i32(wn == 0) == 0 {
		au = bO
		goto k
	}
	hK = hJ + -1
	if hK == 0 {
		goto R
	}
	dt = dt + 8
	hJ = hK
	goto eD
eo:
	dn = q3
	goto ep
eq:
	hy = q5
	goto er
et:
	dp = *I(p.Add(a, v(u(l0))+v(k[0])))
	if dp == 0 {
		goto S
	}
	q7 = *I(p.Add(a, base.MemoryEA(m, v(u(dp)), 0, 4)))
	if q7 == 0 {
		goto S
	}
	hC = *I(p.Add(a, base.MemoryEA(m, v(u(dp)), 244, 4)))
	if hC == 0 {
		goto S
	}
	q8 = Fn9639(m, hC+56, 9329936, 47)
	a = m.M
	q9 = m.ExcPending
	if q9 != 0 {
		goto c
	}
S:
	ra = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 603, 1))) = b(ra)
	rb = *I(p.Add(a, base.MemoryEA(m, v(u(hA)), 100, 4)))
	*I(p.Add(a, v(u(g))+568)) = rb
	rc = Fn25645(m, g)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto c
	}
	ay = rc
	goto p
aK:
	dw = 0
	rk = *I(p.Add(a, v(u(l0))+1024))
	hO = *I(p.Add(a, base.MemoryEA(m, v(u(rk)), 932, 4)))
	if hO == dw {
		aK = dw
		goto aL
	}
	hP = *I(p.Add(a, base.MemoryEA(m, v(u(hO)), 12, 4)))
	if hP == 0 {
		aK = dw
		goto aL
	}
	rl = i(*B(p.Add(a, base.MemoryEA(m, v(u(hP)), 400, 1))))
	aK = i(u(rl&4) >> 2)
aL:
	d9 = *J(p.Add(a, v(u(c))+384))
	*J(p.Add(a, v(u(c))+376)) = d9
	rm = *I(p.Add(a, v(u(c))+1004))
	wo = *J(p.Add(a, v(u(c))+376))
	*J(p.Add(a, v(u(c))+104)) = wo
	rn = Fn25789(m, l0, c+1240, e, rm, C&1, aK, o, c+1060, c+104, l1, c+632)
	a = m.M
	ro = m.ExcPending
	if ro != 0 {
		goto c
	}
	if rn != 0 {
		ay = 0
		goto p
	}
	dx = *I(p.Add(a, v(u(g))+536))
	if dx != 0 {
		goto eE
	}
	hQ = 0
eF:
	Fn25790(m, l0, hQ, c+372, c+368)
	a = m.M
	rt = m.ExcPending
	if rt != 0 {
		goto c
	}
	ru = *I(p.Add(a, v(u(c))+372))
	Fn25791(m, l0, ru, l1, 1627132, c+632, e)
	a = m.M
	rv = m.ExcPending
	if rv != 0 {
		goto c
	}
	rw = *I(p.Add(a, v(u(l1))+156))
	if rw == 0 {
		goto T
	}
	rx = *I(p.Add(a, v(u(g))+512))
	if rx == 14814388 {
		goto T
	}
	bP = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+424)), 0, 4))) = bP
	jx = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+416)), 0, 8))) = jx
	*J(p.Add(a, v(u(c))+408)) = jx
	ry = *I(p.Add(a, v(u(c))+640))
	bQ = *I(p.Add(a, v(u(c))+636))
	rz = base.B2i32(bQ < bP)
	if bQ < bP {
		goto eG
	}
	dy = c + 640
eH:
	rA = *I(p.Add(a, v(u(c))+644))
	if bQ < bP {
		goto eI
	}
	hR = bQ
eJ:
	bR = dy
eK:
	if bR != dy+hR<<2 {
		goto eL
	}
	rB = Fn25778(m, c+632, c+408)
	a = m.M
	rC = m.ExcPending
	if rC != 0 {
		goto U
	}
	rD = *I(p.Add(a, v(u(c))+412))
	if -1 < rD {
		goto T
	}
	rE = *I(p.Add(a, v(u(c))+416))
	Fn9058(m, rE)
	a = m.M
T:
	hT = *I(p.Add(a, v(u(g))+512))
	hU = 14814388
	*B(p.Add(a, v(u(g))+525)) = b(base.B2i32(hT != hU))
	if hT == hU {
		goto aM
	}
	jy = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+340)), 0, 8))) = jy
	ws = *J(p.Add(a, v(u(c))+1272))
	*J(p.Add(a, v(u(c))+1272)) = ws | 8
	*J(p.Add(a, v(u(c))+352)) = d9
	*J(p.Add(a, v(u(c))+332)) = jy
	rN = *I(p.Add(a, v(u(c))+632))
	*I(p.Add(a, v(u(c))+328)) = rN
	rO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1572, 4)))
	rP = *I(p.Add(a, v(u(c))+1000))
	rQ = *I(p.Add(a, v(u(c))+1008))
	dz = Fn25778(m, c+328, c+632)
	a = m.M
	rR = m.ExcPending
	if rR != 0 {
		goto c
	}
	wt = *J(p.Add(a, v(u(c))+352))
	*J(p.Add(a, v(u(c))+88)) = wt
	Fn25793(m, c+408, l0, e, o, c+88, aK, rQ, rP, c+1240, c+1060, l1, rO, C&1, dz)
	a = m.M
	rS = m.ExcPending
	if rS != 0 {
		goto aN
	}
	rT = Fn25778(m, c+632, c+408)
	a = m.M
	rU = m.ExcPending
	if rU != 0 {
		goto eM
	}
	r1 = *I(p.Add(a, v(u(c))+412))
	if -1 < r1 {
		goto eN
	}
	r2 = *I(p.Add(a, v(u(c))+416))
	Fn9058(m, r2)
	a = m.M
eN:
	r3 = *I(p.Add(a, v(u(c))+332))
	if -1 < r3 {
		goto aM
	}
	r4 = *I(p.Add(a, base.MemoryEA(m, v(u(dz)), 8, 4)))
	Fn9058(m, r4)
	a = m.M
aM:
	s = Fn9646(m, c+316, 1516470)
	a = m.M
	r5 = m.ExcPending
	if r5 != 0 {
		goto c
	}
	bS = *I(p.Add(a, v(u(c))+368))
	if bS == 0 {
		goto eO
	}
	r6 = Fn7953(m, s, 126360, 20)
	a = m.M
	r7 = m.ExcPending
	if r7 != 0 {
		goto b
	}
eO:
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 576, 4)))
	if dA != 0 {
		goto eP
	}
	dB = bS
aO:
	so = Fn7953(m, s, 9359890, 1)
	a = m.M
	sp = m.ExcPending
	if sp != 0 {
		goto b
	}
	sq = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	sr = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if sr < 0 {
		goto eQ
	}
	hW = s
eR:
	Fn25791(m, l0, dB, l1, hW, c+632, e)
	a = m.M
	ss = m.ExcPending
	if ss != 0 {
		goto b
	}
	wx = *J(p.Add(a, v(u(c))+1272))
	*J(p.Add(a, v(u(c))+1272)) = wx | 32
	hX = *I(p.Add(a, v(u(c))+644))
	dC = *I(p.Add(a, v(u(c))+636))
	if dC < 0 {
		goto eS
	}
	hY = dC
eT:
	if hY == 0 {
		goto A
	}
	st = i(*B(p.Add(a, v(u(g))+385)))
	if st != 1 {
		dD = dC
		hZ = hX
		goto eU
	}
	*B(p.Add(a, v(u(c))+420)) = b(aK)
	*I(p.Add(a, v(u(c))+416)) = o
	*I(p.Add(a, v(u(c))+412)) = e
	*I(p.Add(a, v(u(c))+408)) = l0
	su = *I(p.Add(a, v(u(c))+1008))
	*I(p.Add(a, v(u(c))+424)) = su
	*I(p.Add(a, v(u(c))+444)) = l1
	*J(p.Add(a, v(u(c))+436)) = d9
	sv = *I(p.Add(a, v(u(c))+1000))
	*I(p.Add(a, v(u(c))+428)) = sv
	sw = C & 1
	*B(p.Add(a, v(u(c))+448)) = b(sw)
	*I(p.Add(a, v(u(c))+452)) = c + 632
	*I(p.Add(a, v(u(c))+432)) = c + 1060
	Fn25794(m, c+288, c+408)
	a = m.M
	sx = m.ExcPending
	if sx != 0 {
		goto b
	}
	sy = Fn25778(m, c+632, c+288)
	a = m.M
	sz = m.ExcPending
	if sz != 0 {
		goto eV
	}
	sD = *I(p.Add(a, v(u(c))+292))
	if -1 < sD {
		goto eW
	}
	sE = *I(p.Add(a, v(u(c))+296))
	Fn9058(m, sE)
	a = m.M
eW:
	sF = *I(p.Add(a, v(u(c))+644))
	sG = *I(p.Add(a, v(u(c))+636))
	dD = sG
	hZ = sF
eU:
	if dD < 0 {
		goto eX
	}
	h0 = dD
eY:
	if h0 == 0 {
		goto A
	}
	sH = *I(p.Add(a, v(u(g))+432))
	if sH == 0 {
		goto A
	}
	sI = *I(p.Add(a, v(u(c))+1008))
	Fn25795(m, c+408, l0, e, o, sI, l1, C&1, base.B2i32(ae != 0), c+632)
	a = m.M
	sJ = m.ExcPending
	if sJ != 0 {
		goto b
	}
	sK = Fn25778(m, c+632, c+408)
	a = m.M
	sL = m.ExcPending
	if sL != 0 {
		goto eZ
	}
	sP = *I(p.Add(a, v(u(c))+412))
	if -1 < sP {
		goto A
	}
	sQ = *I(p.Add(a, v(u(c))+416))
	Fn9058(m, sQ)
	a = m.M
A:
	sR = *I(p.Add(a, u(g)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(sR)), 524, 4)))
	sS = *I(p.Add(a, v(u(g))+432))
	if sS != 0 {
		goto V
	}
	wA = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 96, 8)))
	if wA != -1 {
		goto e0
	}
	wB = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 104, 8)))
	if wB == 0 {
		goto V
	}
e0:
	dE = *I(p.Add(a, v(u(l0))+v(k[0])))
	if dE == 0 {
		goto W
	}
	sT = *I(p.Add(a, base.MemoryEA(m, v(u(dE)), 0, 4)))
	if sT == 0 {
		goto W
	}
	h1 = *I(p.Add(a, base.MemoryEA(m, v(u(dE)), 244, 4)))
	if h1 == 0 {
		goto W
	}
	sU = Fn9639(m, h1+56, 1573947, 15)
	a = m.M
	sV = m.ExcPending
	if sV != 0 {
		goto b
	}
W:
	bT = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+424)), 0, 4))) = bT
	jz = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+416)), 0, 8))) = jz
	*J(p.Add(a, v(u(c))+408)) = jz
	sW = *I(p.Add(a, v(u(c))+640))
	bU = *I(p.Add(a, v(u(c))+636))
	sX = base.B2i32(bU < bT)
	if bU < bT {
		goto e1
	}
	dF = c + 640
e2:
	sY = *I(p.Add(a, v(u(c))+644))
	if bU < bT {
		goto e3
	}
	h2 = bU
e4:
	bV = dF
e5:
	if bV != dF+h2<<2 {
		goto e6
	}
	sZ = Fn25778(m, c+632, c+408)
	a = m.M
	s0 = m.ExcPending
	if s0 != 0 {
		goto X
	}
	s1 = *I(p.Add(a, v(u(c))+412))
	if -1 < s1 {
		goto V
	}
	s2 = *I(p.Add(a, v(u(c))+416))
	Fn9058(m, s2)
	a = m.M
V:
	if a6 == 0 {
		goto e7
	}
	bW = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+424)), 0, 4))) = bW
	jA = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+416)), 0, 8))) = jA
	*J(p.Add(a, v(u(c))+408)) = jA
	tc = *I(p.Add(a, v(u(c))+640))
	bX = *I(p.Add(a, v(u(c))+636))
	td = base.B2i32(bX < bW)
	if bX < bW {
		goto e8
	}
	dG = c + 640
e9:
	te = *I(p.Add(a, v(u(c))+644))
	if bX < bW {
		goto fa
	}
	h3 = bX
fb:
	bY = dG
fc:
	if bY != dG+h3<<2 {
		goto fd
	}
	tf = Fn25778(m, c+632, c+408)
	a = m.M
	tg = m.ExcPending
	if tg != 0 {
		goto Y
	}
	th = *I(p.Add(a, v(u(c))+412))
	if -1 < th {
		goto B
	}
	ti = *I(p.Add(a, v(u(c))+416))
	Fn9058(m, ti)
	a = m.M
B:
	tI = *I(p.Add(a, v(u(l0))+v(k[1])))
	tJ = *I(p.Add(a, base.MemoryEA(m, v(u(tI)), 72, 4)))
	if tJ == 3 {
		goto w
	}
	h9 = *I(p.Add(a, v(u(c))+644))
	aa = *I(p.Add(a, v(u(c))+636))
	if br == 0 {
		goto aP
	}
	if aa < 0 {
		goto fe
	}
	ia = aa
ff:
	if ia != 0 {
		goto aP
	}
	tK = *I(p.Add(a, v(u(l0))+1024))
	Fn26679(m, c+408, tK)
	a = m.M
	tL = m.ExcPending
	if tL != 0 {
		goto b
	}
	tM = *I(p.Add(a, v(u(c))+412))
	if tM == 0 {
		goto fg
	}
	tN = *I(p.Add(a, v(u(c))+408))
	*I(p.Add(a, v(u(c))+48)) = tN
	Fn52178(m, 3889, 0, c+48)
	a = m.M
	tO = m.ExcPending
	if tO != 0 {
		goto b
	}
	goto w
aQ:
	if hN != 0 {
		goto aK
	}
	Fn25788(m, l0, e, c+1240, o, c+384, c+632)
	a = m.M
	rj = m.ExcPending
	if rj != 0 {
		goto c
	}
	goto aK
k:
	hN = au
	goto aQ
ey:
	hF = rf
	goto ez
eA:
	hG = rg
	goto eB
R:
	hL = *I(p.Add(a, base.MemoryEA(m, v(u(hD)), 332, 4)))
	if hL != 0 {
		goto fh
	}
	hN = 1
	goto aQ
eC:
	if jv != 1 {
		au = bO
		goto k
	}
	goto R
fh:
	ri = *I(p.Add(a, v(u(hD))+320))
	du = ri + 16
	dv = hL*80 + -80
fi:
	jw = *J(p.Add(a, base.MemoryEA(m, v(u(du)), 0, 8)))
	hM = base.B2i32(0 < jw)
	if jw < 1 {
		au = hM
		goto k
	}
	if dv != 0 {
		du = du + 80
		dv = dv + -80
		goto fi
	}
	au = hM
	goto k
eE:
	wp = *J(p.Add(a, v(u(c))+1272))
	*J(p.Add(a, v(u(c))+1272)) = wp | 4
	rp = *I(p.Add(a, base.MemoryEA(m, v(u(dx)), 0, 4)))
	rq = *I(p.Add(a, base.MemoryEA(m, v(u(rp)), 224, 4)))
	m.T0[rq].(func(*base.Module, i))(m, dx)
	a = m.M
	rr = m.ExcPending
	if rr != 0 {
		goto c
	}
	rs = *I(p.Add(a, v(u(g))+536))
	hQ = rs
	goto eF
eG:
	dy = ry
	goto eH
eI:
	hR = rA
	goto eJ
fj:
	bR = bR + 4
	goto eK
U:
	rK = i(m.ExcTag)
	wr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	rL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4)))
	if -1 < rL {
		goto fk
	}
	rM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 416, 4)))
	Fn9058(m, rM)
	a = m.M
fk:
	{
		m.ExcTag = u(rK)
		m.ExcVals[0] = v(wr)
		m.ExcPending = 1
	}
	goto c
eL:
	rF = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 4)))
	hS = 1
	rG = Fn25792(m, l0, g, rF, C&hS, hS)
	a = m.M
	rH = m.ExcPending
	if rH != 0 {
		goto U
	}
	*J(p.Add(a, v(u(c))+360)) = 0
	wq = *J(p.Add(a, v(u(c))+360))
	*J(p.Add(a, v(u(c))+96)) = wq
	rI = Fn25784(m, e, rG, c+408, c+96, 9359917)
	a = m.M
	rJ = m.ExcPending
	if rJ != 0 {
		goto U
	}
	goto fj
aN:
	rY = i(m.ExcTag)
	wv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	rZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 4)))
	if -1 < rZ {
		goto fl
	}
	r0 = *I(p.Add(a, base.MemoryEA(m, v(u(dz)), 8, 4)))
	Fn9058(m, r0)
	a = m.M
fl:
	{
		m.ExcTag = u(rY)
		m.ExcVals[0] = v(wv)
		m.ExcPending = 1
	}
	goto c
eM:
	rV = i(m.ExcTag)
	wu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	rW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4)))
	if -1 < rW {
		goto fm
	}
	rX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 416, 4)))
	Fn9058(m, rX)
	a = m.M
fm:
	{
		m.ExcTag = u(rV)
		m.ExcVals[0] = v(wu)
		m.ExcPending = 1
	}
	goto aN
b:
	uA = i(m.ExcTag)
	wV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	uB = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < uB {
		goto fn
	}
	uC = *I(p.Add(a, u(s)))
	uD = *I(p.Add(a, v(u(s))+8))
	Fn9018(m, uC, uD&2147483647)
	a = m.M
fn:
	{
		m.ExcTag = u(uA)
		m.ExcVals[0] = v(wV)
		m.ExcPending = 1
	}
	goto c
eP:
	ww = *J(p.Add(a, v(u(c))+1272))
	*J(p.Add(a, v(u(c))+1272)) = ww | 16
	r8 = *I(p.Add(a, base.MemoryEA(m, v(u(dA)), 0, 4)))
	r9 = *I(p.Add(a, base.MemoryEA(m, v(u(r8)), 224, 4)))
	m.T0[r9].(func(*base.Module, i))(m, dA)
	a = m.M
	sa = m.ExcPending
	if sa != 0 {
		goto b
	}
	if bS != 0 {
		goto fo
	}
	sb = *I(p.Add(a, v(u(l1))+576))
	sc = Fn7953(m, s, 754327, 7)
	a = m.M
	sd = m.ExcPending
	if sd != 0 {
		goto b
	}
	dB = sb
	goto aO
fo:
	Z = Fn9798(m, 200)
	a = m.M
	se = m.ExcPending
	if se != 0 {
		goto b
	}
	if Z == 0 {
		goto fp
	}
	sf = *I(p.Add(a, v(u(l1))+576))
	av = Fn10092(m, Z, bS, sf)
	a = m.M
	sg = m.ExcPending
	if sg != 0 {
		goto b
	}
	hV = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 196, 4))) = hV
	*I(p.Add(a, u(av))) = 9761284
	*I(p.Add(a, v(u(av))+188)) = 14814388
	*I(p.Add(a, v(u(av))+184)) = hV
	*I(p.Add(a, v(u(av))+192)) = av + 188
fp:
	sh = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 103, 1))) = b(sh)
	Fn10081(m, Z)
	a = m.M
	si = m.ExcPending
	if si != 0 {
		goto b
	}
	sj = *I(p.Add(a, u(Z)))
	sk = *I(p.Add(a, base.MemoryEA(m, v(u(sj)), 248, 4)))
	m.T0[sk].(func(*base.Module, i))(m, Z)
	a = m.M
	sl = m.ExcPending
	if sl != 0 {
		goto b
	}
	sm = Fn7953(m, s, 754322, 12)
	a = m.M
	sn = m.ExcPending
	if sn != 0 {
		goto b
	}
	dB = Z
	goto aO
eQ:
	hW = sq
	goto eR
eS:
	hY = hX
	goto eT
eV:
	sA = i(m.ExcTag)
	wy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	sB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4)))
	if -1 < sB {
		goto fq
	}
	sC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 4)))
	Fn9058(m, sC)
	a = m.M
fq:
	{
		m.ExcTag = u(sA)
		m.ExcVals[0] = v(wy)
		m.ExcPending = 1
	}
	goto b
eX:
	h0 = hZ
	goto eY
eZ:
	sM = i(m.ExcTag)
	wz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	sN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4)))
	if -1 < sN {
		goto fr
	}
	sO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 416, 4)))
	Fn9058(m, sO)
	a = m.M
fr:
	{
		m.ExcTag = u(sM)
		m.ExcVals[0] = v(wz)
		m.ExcPending = 1
	}
	goto b
e1:
	dF = sW
	goto e2
e3:
	h2 = sY
	goto e4
fs:
	bV = bV + 4
	goto e5
X:
	s9 = i(m.ExcTag)
	wF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ta = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4)))
	if -1 < ta {
		goto ft
	}
	tb = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 416, 4)))
	Fn9058(m, tb)
	a = m.M
ft:
	{
		m.ExcTag = u(s9)
		m.ExcVals[0] = v(wF)
		m.ExcPending = 1
	}
	goto b
e6:
	s3 = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 4)))
	wC = *J(p.Add(a, v(u(aw))+96))
	wD = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 104, 8)))
	s4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 601, 1))))
	s5 = Fn25796(m, l0, s3, wC, wD, s4)
	a = m.M
	s6 = m.ExcPending
	if s6 != 0 {
		goto X
	}
	*J(p.Add(a, v(u(c))+280)) = 0
	wE = *J(p.Add(a, v(u(c))+280))
	*J(p.Add(a, v(u(c))+80)) = wE
	s7 = Fn25784(m, e, s5, c+408, c+80, 9359917)
	a = m.M
	s8 = m.ExcPending
	if s8 != 0 {
		goto X
	}
	goto fs
e7:
	if cA == 0 {
		goto B
	}
	b0 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+424)), 0, 4))) = b0
	jC = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+416)), 0, 8))) = jC
	*J(p.Add(a, v(u(c))+408)) = jC
	ts = *I(p.Add(a, v(u(c))+640))
	b1 = *I(p.Add(a, v(u(c))+636))
	tt = base.B2i32(b1 < b0)
	if b1 < b0 {
		goto fu
	}
	dH = c + 640
fv:
	tu = *I(p.Add(a, v(u(c))+644))
	if b1 < b0 {
		goto fw
	}
	h6 = b1
fx:
	b2 = dH
fy:
	if b2 != dH+h6<<2 {
		goto fz
	}
	tv = Fn25778(m, c+632, c+408)
	a = m.M
	tw = m.ExcPending
	if tw != 0 {
		goto Z
	}
	tx = *I(p.Add(a, v(u(c))+412))
	if -1 < tx {
		goto B
	}
	ty = *I(p.Add(a, v(u(c))+416))
	Fn9058(m, ty)
	a = m.M
	goto B
e8:
	dG = tc
	goto e9
fa:
	h3 = te
	goto fb
fA:
	bY = bY + 4
	goto fc
Y:
	tp = i(m.ExcTag)
	wK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	tq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4)))
	if -1 < tq {
		goto fB
	}
	tr = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 416, 4)))
	Fn9058(m, tr)
	a = m.M
fB:
	{
		m.ExcTag = u(tp)
		m.ExcVals[0] = v(wK)
		m.ExcPending = 1
	}
	goto b
fd:
	h4 = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 4)))
	h5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(h4)), 3, 1))))
	if h5 != -1 {
		goto fC
	}
	jB = 0
fD:
	P = Fn13915(m, l0, h4, ae, jB)
	a = m.M
	tm = m.ExcPending
	if tm != 0 {
		goto Y
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 96, 4)))
	jF = *D(p.Add(a, base.MemoryEA(m, v(u(bZ)), 56, 8)))
	*D(p.Add(a, v(u(P))+56)) = jF
	w4 = *D(p.Add(a, base.MemoryEA(m, v(u(bZ)), 80, 8)))
	*D(p.Add(a, v(u(P))+80)) = w4
	w5 = *D(p.Add(a, v(u(bZ))+72))
	*D(p.Add(a, v(u(P))+72)) = w5
	wH = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 104, 8)))
	wI = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 112, 8)))
	w6 = *D(p.Add(a, v(u(bZ))+64))
	*D(p.Add(a, v(u(P))+64)) = base.F64_add(base.F64_mul(jF, base.F64_mul(base.F64_convert_i32_u(base.I32_wrap_i64(base.I64_popcnt(wH&(wI^-1)))), d(0.1))), w6)
	*J(p.Add(a, v(u(c))+272)) = 0
	wJ = *J(p.Add(a, v(u(c))+272))
	*J(p.Add(a, v(u(c))+64)) = wJ
	tn = Fn25784(m, e, P, c+408, c+64, 9359917)
	a = m.M
	to = m.ExcPending
	if to != 0 {
		goto Y
	}
	goto fA
fC:
	tj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1528, 4)))
	tk = *I(p.Add(a, base.MemoryEA(m, v(u(tj+h5*48)), 0, 4)))
	tl = *I(p.Add(a, base.MemoryEA(m, v(u(tk)), 220, 4)))
	wG = *J(p.Add(a, base.MemoryEA(m, v(u(tl)), 48, 8)))
	jB = wG
	goto fD
fu:
	dH = ts
	goto fv
fw:
	h6 = tu
	goto fx
fE:
	b2 = b2 + 4
	goto fy
Z:
	tF = i(m.ExcTag)
	wP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	tG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4)))
	if -1 < tG {
		goto fF
	}
	tH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 416, 4)))
	Fn9058(m, tH)
	a = m.M
fF:
	{
		m.ExcTag = u(tF)
		m.ExcVals[0] = v(wP)
		m.ExcPending = 1
	}
	goto b
fz:
	h7 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
	h8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(h7)), 3, 1))))
	if h8 != -1 {
		goto fG
	}
	jD = 0
fH:
	Q = Fn13916(m, l0, h7, ae, jD)
	a = m.M
	tC = m.ExcPending
	if tC != 0 {
		goto Z
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 96, 4)))
	jG = *D(p.Add(a, base.MemoryEA(m, v(u(b3)), 56, 8)))
	*D(p.Add(a, v(u(Q))+56)) = jG
	w7 = *D(p.Add(a, base.MemoryEA(m, v(u(b3)), 80, 8)))
	*D(p.Add(a, v(u(Q))+80)) = w7
	w8 = *D(p.Add(a, v(u(b3))+72))
	*D(p.Add(a, v(u(Q))+72)) = w8
	wM = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 104, 8)))
	wN = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 112, 8)))
	w9 = *D(p.Add(a, v(u(b3))+64))
	*D(p.Add(a, v(u(Q))+64)) = base.F64_add(base.F64_mul(jG, base.F64_mul(base.F64_convert_i32_u(base.I32_wrap_i64(base.I64_popcnt(wM&(wN^-1)))), d(0.1))), w9)
	*J(p.Add(a, v(u(c))+264)) = 0
	wO = *J(p.Add(a, v(u(c))+264))
	*J(p.Add(a, v(u(c))+72)) = wO
	tD = Fn25784(m, e, Q, c+408, c+72, 9359917)
	a = m.M
	tE = m.ExcPending
	if tE != 0 {
		goto Z
	}
	goto fE
fG:
	tz = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1528, 4)))
	tA = *I(p.Add(a, base.MemoryEA(m, v(u(tz+h8*48)), 0, 4)))
	tB = *I(p.Add(a, base.MemoryEA(m, v(u(tA)), 220, 4)))
	wL = *J(p.Add(a, base.MemoryEA(m, v(u(tB)), 48, 8)))
	jD = wL
	goto fH
aP:
	ib = *I(p.Add(a, v(u(c))+640))
	tT = base.B2i32(aa < 0)
	if aa < 0 {
		goto fI
	}
	ax = c + 640
fJ:
	if aa < 0 {
		goto fK
	}
	dI = aa
fL:
	if dI == 0 {
		dM = ax
		goto aR
	}
	if aa < 0 {
		goto fM
	}
	dJ = c + 644
fN:
	ic = ax + dI<<2
	if dJ == ic {
		dM = ax
		goto aR
	}
	tU = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	b4 = dJ
	dK = tU
	id = ax
fO:
	ie = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 4)))
	xa = *D(p.Add(a, base.MemoryEA(m, v(u(ie)), 64, 8)))
	xb = *D(p.Add(a, base.MemoryEA(m, v(u(dK)), 64, 8)))
	ig = base.F64_lt(xa, xb)
	if ig != 0 {
		goto fP
	}
	dL = id
fQ:
	if ig != 0 {
		goto fR
	}
	ih = dK
fS:
	ii = b4 + 4
	if ii != ic {
		b4 = ii
		dK = ih
		id = dL
		goto fO
	}
	dM = dL
aR:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(dM)), 0, 4)))
	if ap == 0 {
		goto fT
	}
	b5 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+416)), 0, 4))) = b5
	*J(p.Add(a, v(u(c))+408)) = 0
	ij = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	dN = *I(p.Add(a, v(u(l0))+v(k[0])))
	if dN == b5 {
		dO = b5
		goto aS
	}
	tV = *I(p.Add(a, base.MemoryEA(m, v(u(dN)), 0, 4)))
	if tV == 0 {
		dO = b5
		goto aS
	}
	tW = *I(p.Add(a, base.MemoryEA(m, v(u(dN)), 244, 4)))
	if tW != 0 {
		goto fU
	}
	ik = 0
fV:
	dO = ik
aS:
	m.T0[ap].(func(*base.Module, i, i, i, i, i, i, i, i))(m, c+288, l0, c+1240, R, ij, ij, 1, dO)
	a = m.M
	tX = m.ExcPending
	if tX != 0 {
		goto aT
	}
	dP = *I(p.Add(a, v(u(l0))+v(k[0])))
	if dP == 0 {
		goto aa
	}
	tY = *I(p.Add(a, base.MemoryEA(m, v(u(dP)), 0, 4)))
	if tY == 0 {
		goto aa
	}
	il = *I(p.Add(a, base.MemoryEA(m, v(u(dP)), 244, 4)))
	if il == 0 {
		goto aa
	}
	tZ = *I(p.Add(a, v(u(c))+408))
	b6 = i(*S(p.Add(a, v(u(c))+419)))
	t0 = base.B2i32(b6 < 0)
	if b6 < 0 {
		goto fW
	}
	im = c + 408
fX:
	t1 = *I(p.Add(a, v(u(c))+412))
	if b6 < 0 {
		goto fY
	}
	in = b6
fZ:
	t2 = Fn9639(m, il+56, im, in)
	a = m.M
	t3 = m.ExcPending
	if t3 != 0 {
		goto aT
	}
aa:
	io = *I(p.Add(a, v(u(c))+288))
	if io != 1 {
		goto f0
	}
	t8 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(t8)
	t9 = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, u(l3))) = t9
f0:
	ua = i(*S(p.Add(a, v(u(c))+419)))
	if -1 < ua {
		goto f1
	}
	ub = *I(p.Add(a, v(u(c))+408))
	uc = *I(p.Add(a, v(u(c))+416))
	Fn9018(m, ub, uc&2147483647)
	a = m.M
f1:
	if io == 1 {
		goto w
	}
fT:
	if fb != 0 {
		y = R
		goto C
	}
	wT = *J(p.Add(a, v(u(l1))+552))
	if wT&131072 == 0 {
		y = R
		goto C
	}
	ud = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	ip = ud + -23
	if 13 < u(ip) {
		goto f2
	}
	if i(1)<<(uint(ip)%32)&12289 != 0 {
		y = R
		goto C
	}
f2:
	ue = m.G0
	ab = ue - 16
	m.G0 = ab
	iq = 1
	uf = *I(p.Add(a, v(u(l0))+1024))
	ir = *I(p.Add(a, base.MemoryEA(m, v(u(uf)), 932, 4)))
	if ir == 0 {
		b7 = iq
		goto ab
	}
	is = *I(p.Add(a, base.MemoryEA(m, v(u(ir)), 12, 4)))
	if is == 0 {
		b7 = iq
		goto ab
	}
	ug = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 15, 1))) = b(ug)
	*I(p.Add(a, v(u(ab))+8)) = ab + 15
	Fn25735(m, R, ab+8)
	a = m.M
	it = 1
	uh = i(*B(p.Add(a, v(u(ab))+15)))
	if uh != it {
		b7 = it
		goto ab
	}
	ui = i(*B(p.Add(a, base.MemoryEA(m, v(u(is)), 400, 1))))
	b7 = base.B2i32(ui&8 == 0)
ab:
	m.G0 = ab + 16
	if b7 == 0 {
		y = R
		goto C
	}
	dQ = *I(p.Add(a, v(u(l0))+v(k[0])))
	if dQ == 0 {
		goto ac
	}
	uj = *I(p.Add(a, base.MemoryEA(m, v(u(dQ)), 0, 4)))
	if uj == 0 {
		goto ac
	}
	iu = *I(p.Add(a, base.MemoryEA(m, v(u(dQ)), 244, 4)))
	if iu == 0 {
		goto ac
	}
	uk = Fn9639(m, iu+56, 9329889, 46)
	a = m.M
	ul = m.ExcPending
	if ul != 0 {
		goto b
	}
ac:
	um = *I(p.Add(a, v(u(g))+512))
	un = Fn25797(m, l0, g, R, base.B2i32(um == 14814388))
	a = m.M
	uo = m.ExcPending
	if uo != 0 {
		goto b
	}
	y = un
C:
	dR = *I(p.Add(a, v(u(l0))+v(k[0])))
	if dR == 0 {
		goto q
	}
	up = *I(p.Add(a, base.MemoryEA(m, v(u(dR)), 0, 4)))
	if up == 0 {
		goto q
	}
	iv = *I(p.Add(a, base.MemoryEA(m, v(u(dR)), 244, 4)))
	if iv == 0 {
		goto q
	}
	xc = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 64, 8)))
	*D(p.Add(a, v(u(c))+32)) = xc
	Fn18676(m, c+408, 9329296, c+32)
	a = m.M
	uq = m.ExcPending
	if uq != 0 {
		goto b
	}
	ur = *I(p.Add(a, v(u(c))+408))
	b8 = i(*S(p.Add(a, v(u(c))+419)))
	us = base.B2i32(b8 < 0)
	if b8 < 0 {
		goto f3
	}
	iw = c + 408
f4:
	ut = *I(p.Add(a, v(u(c))+412))
	if b8 < 0 {
		goto f5
	}
	ix = b8
f6:
	uu = Fn9639(m, iv+56, iw, ix)
	a = m.M
	uv = m.ExcPending
	if uv != 0 {
		goto f7
	}
	goto da
fe:
	ia = h9
	goto ff
fg:
	tP = *I(p.Add(a, v(u(l0))+1024))
	Fn26680(m, c+288, tP)
	a = m.M
	tQ = m.ExcPending
	if tQ != 0 {
		goto b
	}
	wQ = *J(p.Add(a, v(u(c))+288))
	*J(p.Add(a, v(u(c))+256)) = wQ
	tR = *I(p.Add(a, v(u(l0))+1024))
	wR = *J(p.Add(a, v(u(c))+256))
	*J(p.Add(a, v(u(c))+40)) = wR
	Fn26681(m, tR, c+40)
	a = m.M
	tS = m.ExcPending
	if tS != 0 {
		goto b
	}
	goto w
fI:
	ax = ib
	goto fJ
fK:
	dI = h9
	goto fL
fM:
	dJ = ib + 4
	goto fN
fP:
	dL = b4
	goto fQ
fR:
	ih = ie
	goto fS
fU:
	ik = c + 408
	goto fV
aT:
	t4 = i(m.ExcTag)
	wS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 419, 1))))
	if -1 < t5 {
		goto f8
	}
	t6 = *I(p.Add(a, v(u(c))+408))
	t7 = *I(p.Add(a, v(u(c))+416))
	Fn9018(m, t6, t7&2147483647)
	a = m.M
f8:
	{
		m.ExcTag = u(t4)
		m.ExcVals[0] = v(wS)
		m.ExcPending = 1
	}
	goto b
fW:
	im = tZ
	goto fX
fY:
	in = t1
	goto fZ
f7:
	uw = i(m.ExcTag)
	wU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ux = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 419, 1))))
	if -1 < ux {
		goto f9
	}
	uy = *I(p.Add(a, v(u(c))+408))
	uz = *I(p.Add(a, v(u(c))+416))
	Fn9018(m, uy, uz&2147483647)
	a = m.M
f9:
	{
		m.ExcTag = u(uw)
		m.ExcVals[0] = v(wU)
		m.ExcPending = 1
	}
	goto b
f3:
	iw = ur
	goto f4
f5:
	ix = ut
	goto f6
bV:
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 0, 4)))
	co = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+784)), 0, 8))) = co
	*J(p.Add(a, v(u(c))+776)) = co
	*J(p.Add(a, v(u(c))+800)) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+416)), 0, 8))) = co
	*J(p.Add(a, v(u(c))+408)) = co
	xf = Fn19052(m, l0, dV, c+408)
	a = m.M
	u6 = m.ExcPending
	if u6 != 0 {
		goto a
	}
	*D(p.Add(a, v(u(c))+792)) = xf
	iR = 0
	*I(p.Add(a, v(u(c))+788)) = iR
	*J(p.Add(a, v(u(c))+780)) = 0
	u7 = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(c))+776)) = u7
	*I(p.Add(a, v(u(c))+632)) = c + 776
	*I(p.Add(a, v(u(c))+1076)) = l1
	*I(p.Add(a, v(u(c))+1080)) = c + 632
	*I(p.Add(a, v(u(c))+412)) = iR
	*I(p.Add(a, v(u(c))+408)) = 14884
	u8 = *I(p.Add(a, base.MemoryEA(m, v(u(dV)), 0, 4)))
	u9 = *I(p.Add(a, base.MemoryEA(m, v(u(u8)), 300, 4)))
	w1 = *J(p.Add(a, v(u(c))+408))
	*J(p.Add(a, v(u(c))+224)) = w1
	va = m.T0[u9].(func(*base.Module, i, i, i, i) i)(m, dV, c+224, 2, c+1076)
	a = m.M
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	vc = *I(p.Add(a, u(L)))
	Fn25772(m, vc+88, c+776)
	a = m.M
	vd = m.ExcPending
	if vd != 0 {
		goto a
	}
	cb = cb + 4
	goto bU
}
func Fn58753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var co, lp, q, gm, gn, lq, lr, gp, ls, gq, gr, lt, lu, lv, lw, lx i
	var d1, ly, bB, lz, lA, gs, lB, lC, lD, a0, d2, cA, gt, gu, lE, lF i
	var lG, gv, gw, lH, lI, lJ, gx, lK, gy, lL, lM, cV, lN, gz, bH, lO i
	var gA, lP, lQ, gB, gC, lR, lS, gD, bS, gE, lT, lU, gF, lV, lW, z i
	var N, R, e, C, s, E, K, S, c, G, T, W, O, P, A, F i
	var Q, L, r, lX, lY, bT, lZ, ma, d3, mb, t, mc, md, me, mf, mg i
	var mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, bI, aE, bs, mr, ms, mt i
	var mu, mv, mw, mx, bU, bJ, w, my, mz, mA, mB, mC, mD, mE, mF, mG i
	var mH, mI, mJ, mK, mL, mM, mN, bK, aF, bt, mO, mP, mQ, mR, mS, mT i
	var mU, bV, bL, d4, mV, gG, a1, d5, gH, mW, mX, gI, ai, mY, mZ, m0 i
	var m1, m2, m3, m4, gJ, m5, d6, m6, m7, m8, m9, na, nb, nc, nd, ne i
	var dh, di, nf, dj, ng, nh, ni, gK, d7, gL, nj, cB, cC, nk, nl, nm i
	var cW, d8, nn, gM, d9, no, gN, ea, np, gO, nq, nr, gP, cp, ns, nt i
	var gQ, nu, dk, nv, gR, nw, nx, cD, ny, nz, nA, nB, gS, gT, nC, gU i
	var eb, nD, nE, ec, gV, gW, gX, nF, nG, gY, gZ, cX, nH, nI, bF, g0 i
	var g1, nJ, g2, nK, nL, nM, nN, ed, nO, ee, g3, nP, nQ, g4, g5, nR i
	var nS, cY, nT, nU, g6, g7, g8, ef, g9, dl, ha, nV, nW, nX, nY, nZ i
	var aG, hb, hc, eg, bM, a4, hd, n0, he, hf, hg, hh, n1, n2, x, n3 i
	var n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, bN, aH i
	var bu, oi, oj, ok, ol, om, on, oo, bW, bO, y, op, oq, or, os, ot i
	var ou, ov, ow, ox, oy, oz, oA, oB, oC, oD, bP, aI, bv, oE, oF, oG i
	var oH, oI, oJ, oK, bX, bQ, cq, oL, hi, oM, oN, eh, oO, ei, oP, hj i
	var oQ, hk, oR, hl, oS, ej, oT, dm, ek, oU, oV, hm, hn, oW, el, em i
	var oX, ho, cE, dn, hp, hq, hr, hs, ht, en, hu, oY, oZ, eo, br, ep i
	var o0, eq, o1, hv, o2, hw, o3, hx, o4, hy, o5, do, er, o6, o7, hz i
	var hA, o8, es, dp, o9, et, dq, dr, hB, bY, pa, pb, pc, pd, ds, dt i
	var cZ, pe, pf, pg, du, c0, eu, ph, hC, au, ev, ew, pi, pj, hD, pk i
	var hE, pl, hF, dv, pm, ex, dw, X, pn, po, hG, pp, pq, pr, ps, pt i
	var pu, pv, pw, px, py, pz, pA, pB, pC, pD, cr, pE, pF, pG, ey, dx i
	var pH, pI, hH, ez, hI, pJ, hJ, aq, hK, hL, hM, pK, hN, dy, pL, pM i
	var pN, pO, hO, dz, eA, pP, pQ, pR, pS, pT, eB, hP, ag, pU, pV, pW i
	var pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, bZ, qa, hQ i
	var qb, eC, cF, bC, qc, qd, bw, hR, eD, cs, hS, dA, qe, qf, qg, qh i
	var qi, c1, eE, qj, qk, ql, dB, qm, hT, bR, hU, hV, hW, qn, eF, qo i
	var eG, qp, qq, qr, eH, hX, hY, hZ, qs, qt, h0, h1, cG, h2, qu, eI i
	var h3, eJ, h4, qv, b0, h5, qw, eK, qx, h6, qy, h7, qz, h8, cH, qA i
	var eL, dC, h9, eM, eN, qB, qC, ia, qD, qE, eO, ib, qF, qG, ic, eP i
	var id, eQ, dD, qH, qI, qJ, ie, qK, ig, qL, ih, eR, qM, qN, qO, ii i
	var qP, qQ, ij, ik, il, im, in, io, ip, iq, ir, is, qR, qS, qT, it i
	var eS, qU, iu, qV, qW, iv, qX, qY, qZ, q0, q1, q2, eT, iw, ae, eU i
	var ix, iy, iz, q3, q4, cI, q5, q6, q7, q8, iA, iB, q9, aJ, ra, rb i
	var rc, rd, re, rf, rg, rh, ri, rj, rk, rl, rm, rn, ro, rp, b1, rq i
	var iC, eV, ct, eW, eX, cu, iD, rr, iE, rs, iF, rt, ru, iG, rv, iH i
	var rw, iI, eY, rx, ry, c2, rz, rA, rB, rC, c3, rD, rE, dE, iJ, rF i
	var eZ, rG, e0, rH, rI, rJ, b2, iK, b3, iL, rK, iM, rL, c4, iN, rM i
	var rN, iO, iP, rO, iQ, rP, iR, rQ, rR, rS, iS, iT, rT, e1, e2, iU i
	var iV, bG, iW, iX, rU, iY, e3, iZ, rV, i0, i1, rW, rX, rY, rZ, r0 i
	var r1, aw, af, r2, r3, r4, r5, r6, r7, r8, r9, sa, sb, sc, sd, se i
	var sf, sg, sh, b4, ar, si, sj, dF, i2, i3, i4, aj, sk, sl, sm, sn i
	var so, sp, sq, sr, ss, st, su, sv, sw, sx, sy, sz, b5, ax, ak, sA i
	var sB, sC, sD, sE, sF, sG, sH, sI, sJ, sK, sL, sM, sN, sO, sP, b6 i
	var ay, al, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0, s1, s2, s3 i
	var s4, s5, b7, az, am, s6, s7, s8, s9, ta, tb, tc, td, te, tf, tg i
	var th, ti, tj, tk, tl, b8, as, e4, tm, tn, cJ, an, to, tp, tq, tr i
	var ts, tt, tu, tv, tw, tx, ty, tz, tA, tB, tC, tD, b9, aA, ao, tE i
	var tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO, tP, tQ, tR, tS, tT, ca i
	var tU, e5, e6, e7, tV, tW, i5, tX, tY, tZ, t0, t1, i6, t2, t3, t4 i
	var cK, t5, e8, i7, t6, i8, e9, i9, av, t7, ap, t8, t9, ua, ub, uc i
	var ud, ue, uf, ug, uh, ui, uj, uk, ul, um, un, cb, ja, jb, dG, at i
	var uo, bx, up, uq, ur, us, ut, uu, uv, cc, aB, by, uw, ux, uy, uz i
	var uA, uB, uC, cd, jc, jd, fa, cL, uD, fb, je, uE, jf, fc, jg, jh i
	var cM, uF, fd, ji, uG, jj, fe, jk, jl, jm, ff, uH, fg, cv, dH, jn i
	var fh, jo, bz, jp, uI, jq, uJ, uK, cN, uL, uM, uN, uO, jr, js, uP i
	var jt, uQ, ju, uR, fi, uS, uT, uU, uV, uW, c5, c6, c7, jv, uX, uY i
	var fj, jw, jx, c8, uZ, u0, fk, u1, ac, dI, u2, jy, u3, u4, u5, u6 i
	var jz, u7, jA, u8, jB, u9, dJ, fl, va, vb, jC, jD, vc, vd, jE, jF i
	var ve, dK, fm, vf, vg, jG, dL, Z, vh, c9, fn, vi, vj, vk, vl, vm i
	var vn, vo, vp, vq, vr, vs, vt, vu, vv, vw, vx, vy, vz, vA, bD, vB i
	var vC, fo, vD, jH, vE, jI, vF, jJ, cO, vG, fp, dM, jK, fq, fr, vH i
	var vI, jL, vJ, vK, fs, jM, vL, vM, ft, jN, jO, aa, dN, vN, jP, vO i
	var jQ, vP, jR, fu, vQ, vR, vS, fv, vT, vU, fw, jS, dO, jT, fx, vV i
	var jU, jV, vW, jW, vX, vY, vZ, jX, fy, v0, jY, v1, v2, jZ, bE, v3 i
	var j0, fz, v4, v5, v6, v7, j1, v8, v9, j2, wa, wb, j3, wc, fA, j4 i
	var wd, j5, we, wf, fB, dP, fC, j6, j7, j8, j9, wg, wh, wi, ka, fD i
	var wj, kb, wk, wl, kc, wm, wn, aK, wo, wp, wq, wr, ws, wt, wu, wv i
	var ww, wx, wy, wz, wA, wB, wC, wD, ce, wE, kd, da, cP, fE, wF, wG i
	var wH, ke, cQ, wI, dQ, fF, kf, dR, kg, wJ, kh, wK, wL, wM, db, fG i
	var fH, dS, wN, cR, wO, wP, ki, wQ, kj, kk, kl, km, kn, dc, fI, wR i
	var ko, wS, wT, kp, cw, kq, fJ, kr, wU, ks, wV, fK, kt, ku, dT, fL i
	var dd, fM, bA, wW, wX, kv, kw, wY, kx, ky, fN, kz, wZ, w0, w1, kA i
	var kB, kC, kD, fO, w2, w3, w4, fP, w5, w6, cS, w7, w8, w9, xa, kE i
	var kF, xb, kG, kH, kI, kJ, xc, fQ, fR, fS, kK, xd, xe, kL, kM, kN i
	var xf, xg, xh, fT, fU, fV, fW, fX, fY, fZ, f0, f1, cx, kO, dU, f2 i
	var f3, f4, f5, f6, f7, f8, f9, ga, cy, gb, xi, kP, dV, kQ, xj, a7 i
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn i
	var bo, bp, bq, ab, aL, ad, aO, aP, aQ, aC, aR, aS, aM, f, aD, ah i
	var aN, aT, aU, aV, aW, aX, aY, aZ, xk, xl, xm, a2, gc, cT, kR, kS i
	var xn, xo, xp, kT, kU, xq, xr, xs, xt, xu, kV, xv, xw, xx, de, xy i
	var kW, xz, xA, xB, dW, xC, kX, xD, xE, xF, xG, xH, xI, xJ, kY, xK i
	var xL, xM, xN, xO, xP, xQ, xR, xS, dX, xT, dY, gd, ge, kZ, k0, xU i
	var k1, xV, k2, xW, a3, gf, cU, k3, k4, xX, xY, xZ, k5, k6, x0, x1 i
	var x2, x3, x4, k7, x5, x6, x7, df, x8, k8, x9, ya, k9, yb, dZ, yc i
	var yd, ye, yf, yg, yh, yi, yj, yk, gg, la, yl, lb, lc, ld, ym, cf i
	var cg, dg, yn, yo, yp, yq, yr, ys, yt, yu, Y, yv, yw, yx, le, lf i
	var gh, lg, yy, yz i
	var cz, ch, yA, yB, yC, yD, yE, yF, yG, g, yH, yI, yJ, yK, yL, yM j
	var yN, yO, yP, ci, yQ, yR, yS, yT, yU, yV, yW, yX, yY, yZ, y0, y1 j
	var y2, y3, y4, y5, y6, y7, l, y8, y9, za, zb, zc, zd, ze, zf, zg j
	var cj, zh, zi, zj, zk, zl, zm, zn, zo, zp, zq, zr, zs, zt, zu, zv j
	var zw, zx, zy, n, zz, zA, zB, zC, zD, zE, zF, zG, zH, ck, zI, zJ j
	var zK, zL, zM, zN, zO, zP, zQ, zR, zS, zT, zU, zV, zW, zX, zY, zZ j
	var o, z0, z1, z2, z3, z4, z5, z6, z7, z8, cl, z9, Aa, Ab, Ac, Ad j
	var Ae, Af, Ag, Ah, Ai, Aj, Ak, Al, Am, An, Ao, Ap, Aq, Ar, gi, d0 j
	var As, gj, gk, lh, At, Au, Av, Aw, Ax, a5, Ay, Az, AA, AB, AC, AD j
	var AE, AF, AG, a6, AH, AI, AJ, AK, AL, AM, AN, AO, AP, AQ, AR, li j
	var lj, lk, AS, cm, AT, AU, AV, AW, AX, AY, ll, lm, gl, ln, cn, AZ j
	var A0, A1, A2, A3, A4, A5, lo j
	var A6 d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lq, lt, lE, lH, nC, qR, q9, rY, t2, uP, vX, wa, wg, xb, xn, xq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xH, xQ, xX, x0, yh, ys, yw, yy, yA, yB, yC, yD, yE, AT, AU, AV
	_, _, _, _, _, _, _ = AW, AX, AZ, A0, A1, A2, A3
	co = 0
	cz = 0
	lp = m.G0
	q = lp - 4416
	m.G0 = q
	gm = q + 96
	*J(p.Add(a, base.MemoryEA(m, v(u(gm)), 0, 8))) = cz
	*I(p.Add(a, base.MemoryEA(m, v(u(q+104)), 0, 4))) = co
	gn = q + 108
	*I(p.Add(a, u(gm))) = gn
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 88, 8))) = cz
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 628, 4))) = co
	*J(p.Add(a, v(u(q))+620)) = cz
	*I(p.Add(a, v(u(q))+92)) = gn
	lq = 100
	lr = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(100), 4)))))
	gp = 1
	ls = lr + gp
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q, i(100), 4))), u(ls))
	gq = q + 640
	*J(p.Add(a, base.MemoryEA(m, v(u(gq)), 0, 8))) = cz
	*I(p.Add(a, base.MemoryEA(m, v(u(q+648)), 0, 4))) = co
	gr = q + 652
	*I(p.Add(a, u(gq))) = gr
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 632, 8))) = cz
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 1172, 4))) = co
	*J(p.Add(a, v(u(q))+1164)) = cz
	*I(p.Add(a, v(u(q))+636)) = gr
	lt = 644
	lu = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(644), 4)))))
	lv = lu + gp
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q, i(644), 4))), u(lv))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 1180, 4))) = co
	*B(p.Add(a, v(u(q))+1178)) = b(co)
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 1192, 4))) = co
	lw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 1))))
	if lw&64 != 0 {
		goto aX
	}
	Fn58989(m, 1471016, 518033, 2151)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		Y = q
		goto a
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	yy = Fn53157(m, gh+88)
	a = m.M
	yz = m.ExcPending
	if yz != 0 {
		goto af
	}
	m.G0 = gh + 4416
	return lg
ag:
	*J(p.Add(a, base.MemoryEA(m, v(u(le)), 0, 8))) = lo
	gh = lf
	lg = 10
	goto ae
a:
	yv = i(m.ExcTag)
	A5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = Y
	yw = Fn53157(m, Y+88)
	a = m.M
	yx = m.ExcPending
	if yx != 0 {
		goto af
	}
	{
		m.ExcTag = u(yv)
		m.ExcVals[0] = v(A5)
		m.ExcPending = 1
	}
af:
	return 0
aX:
	if l0&1 != 0 {
		le = l9
		lf = q
		lo = cz
		goto ag
	}
	d1 = l3 + 20
	ly = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(ly)), 48, 4)))
	lz = *I(p.Add(a, v(u(l3))+20))
	lA = *I(p.Add(a, base.MemoryEA(m, v(u(lz)), 48, 4)))
	gs = lA & 256
	if gs != 0 {
		goto aY
	}
	Fn58754(m, q+1280, bB+476, d1, d1)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		Y = q
		goto a
	}
ah:
	a0 = q + 88
	d2 = 1
	cA = 0
	ch = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(a0)), 544, 8))) = ch
	gt = q + 640
	*J(p.Add(a, base.MemoryEA(m, v(u(gt)), 0, 8))) = ch
	*J(p.Add(a, base.MemoryEA(m, v(u(a0)), 1120, 8))) = ch
	*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 1128, 1))) = b(d2)
	*I(p.Add(a, v(u(a0))+1084)) = cA
	*J(p.Add(a, v(u(a0))+1076)) = ch
	gu = q + 652
	*I(p.Add(a, v(u(a0))+548)) = gu
	*I(p.Add(a, base.MemoryEA(m, v(u(q+648)), 0, 4))) = cA
	*I(p.Add(a, u(gt))) = gu
	lE = 556
	lF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, a0, i(556), 4)))))
	lG = lF + d2
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, a0, i(556), 4))), u(lG))
	*J(p.Add(a, u(a0))) = ch
	gv = q + 96
	*J(p.Add(a, base.MemoryEA(m, v(u(gv)), 0, 8))) = ch
	*I(p.Add(a, v(u(a0))+540)) = cA
	*J(p.Add(a, v(u(a0))+532)) = ch
	*I(p.Add(a, base.MemoryEA(m, v(u(q+104)), 0, 4))) = cA
	gw = q + 108
	*I(p.Add(a, v(u(a0))+4)) = gw
	*I(p.Add(a, u(gv))) = gw
	lH = 12
	lI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, a0, i(12), 4)))))
	lJ = lI + d2
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, a0, i(12), 4))), u(lJ))
	*J(p.Add(a, v(u(a0))+1104)) = 12231
	*J(p.Add(a, v(u(a0))+1096)) = ch
	*H(p.Add(a, v(u(a0))+1088)) = h(cA)
	*B(p.Add(a, v(u(a0))+1090)) = b(cA)
	*I(p.Add(a, v(u(a0))+1112)) = a0
	Fn57559(m, a0)
	a = m.M
	if gs == 0 {
		goto aZ
	}
	gx = *I(p.Add(a, v(u(q))+1188))
	lK = i(*B(p.Add(a, base.MemoryEA(m, v(u(gx<<2)), 14862258, 1))))
	if lK != 1 {
		goto a0
	}
	*I(p.Add(a, v(u(q))+1188)) = 2
a0:
	gy = bB + 396
	if gx != 2 {
		bH = gy
		goto ai
	}
	lL = i(*B(p.Add(a, v(u(q))+1178)))
	if lL != 1 {
		goto a1
	}
	lM = *I(p.Add(a, v(u(q))+1180))
	cV = lM<<6&8128 + 18416584
	lN = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch lN + -1 {
	case 0, 1:
		goto a2
	case 2:
		goto a3
	case 3:
		goto a4
	case 4:
		goto a5
	default:
	}
	yA = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, cV, i(0), 8))), base.Ui64(j(1))))
I:
	gz = 0
	*I(p.Add(a, v(u(q))+1180)) = gz
	*B(p.Add(a, v(u(q))+1178)) = b(gz)
a1:
	*I(p.Add(a, v(u(q))+1188)) = 2
	bH = gy
ai:
	*I(p.Add(a, v(u(q))+84)) = 2197
	*I(p.Add(a, v(u(q))+80)) = 518033
	yF = *J(p.Add(a, v(u(q))+80))
	*J(p.Add(a, v(u(q))+64)) = yF
	Fn52839(m, bB+328, q+64)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		Y = q
		goto a
	}
	if l1 != 1 {
		goto a6
	}
	gA = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 4, 4)))
	if gA != 0 {
		bS = gA
		goto J
	}
	lP = Fn58958(m, bB, bH, 1)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		Y = q
		goto a
	}
	gB = *I(p.Add(a, v(u(bH))+4))
	if gB != 0 {
		bS = gB
		goto J
	}
	cf = bB
	cg = q
	dg = lP
K:
	yn = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, cf, i(328), 4))), u(yn))
	yo = base.AtomicLoad32_8u(m, cf, i(356))
	if yo != 1 {
		goto a7
	}
	yp = 0
	base.AtomicStore32_8(m, cf, i(356), yp)
	yq = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 332, 4)))
	Fn57688(m, yq)
	a = m.M
	yr = m.ExcPending
	if yr != 0 {
		Y = cg
		goto a
	}
	ys = 0
	yt = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[2])) = yt + 1
a7:
	Fn57561(m, cg+88)
	a = m.M
	yu = m.ExcPending
	if yu != 0 {
		Y = cg
		goto a
	}
	gh = cg
	lg = dg
	goto ae
aY:
	lC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 396, 4)))
	if lC != 0 {
		goto ah
	}
	Fn58896(m, bB)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		Y = q
		goto a
	}
	goto ah
aZ:
	bH = bB + 384
	goto ai
a5:
	yE = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, cV, i(0), 8))), base.Ui64(j(1))))
	goto I
a4:
	yD = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, cV, i(0), 8))), base.Ui64(j(1))))
	goto I
a3:
	yC = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, cV, i(0), 8))), base.Ui64(j(1))))
	goto I
a2:
	yB = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, cV, i(0), 8))), base.Ui64(j(1))))
	goto I
J:
	*I(p.Add(a, v(u(q))+76)) = 2246
	*I(p.Add(a, v(u(q))+72)) = 518033
	gE = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 1284, 4))) = gE
	lT = *I(p.Add(a, v(u(bS))+180))
	*I(p.Add(a, v(u(q))+1280)) = lT
	lU = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 232, 4)))
	yG = *J(p.Add(a, v(u(q))+72))
	*J(p.Add(a, v(u(q))+56)) = yG
	gF = 0
	lV = Fn53750(m, q+1280, bS+184, 2, lU, gF, q+56, q+88, gF)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		Y = q
		goto a
	}
	z = bB
	N = l1
	R = bS
	e = l3
	C = l4
	s = l5
	E = l7
	K = l8
	S = l9
	c = q
	G = d1
	T = bH
	W = gE
	O = lV
	P = l6 & 1
	A = l8 + 12
	F = l8 + 8
	Q = l6 << 4
	L = l7 + -6
a8:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 184, 4)))
	if N != 1 {
		goto a9
	}
	lX = 0
	lY = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	bT = r + -18
	lZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 42, 1))))
	ma = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 43, 1))))
	d3 = r + lZ<<8 + ma
	if u(lY+bT-d3) < 25 {
		ab = z
		aL = N
		ad = R
		aO = e
		aP = C
		aQ = s
		aC = lX
		aR = E
		aS = K
		aM = S
		f = c
		aD = G
		ah = T
		aN = W
		aT = O
		aU = P
		aV = A
		aW = F
		aX = Q
		aY = L
		aZ = r
		goto b
	}
	mb = 11
	*B(p.Add(a, base.MemoryEA(m, v(u(d3)), 2, 1))) = b(mb)
	t = d3 + 3
	g = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 360, 8)))
	if 4294967295 < v(g) {
		goto ba
	}
	if 127 < v(g) {
		goto bb
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(g)
	bJ = 1
f:
	w = t + bJ
	my = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(my)), 8, 8)))
	if 4294967295 < v(l) {
		goto bc
	}
	if 127 < v(l) {
		goto bd
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(l)
	bL = 1
g:
	d4 = w + bL
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1280, 4))) = d4
	mV = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 37, 2))))
	if mV&32736 == 0 {
		cB = d4
		goto be
	}
	gG = 0
	a1 = d4
	d5 = gG
	gH = gG
bf:
	mW = *I(p.Add(a, k[3]))
	if u(bT-a1+mW) < 5 {
		a7 = z
		a8 = N
		a9 = R
		ba = e
		bb = C
		bc = s
		bd = E
		be = K
		bf = S
		bg = c
		bh = G
		bi = T
		bj = W
		bk = O
		bl = P
		bm = A
		bn = F
		bo = Q
		bp = L
		bq = r
		goto c
	}
	mX = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	gI = mX + d5
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(gI+8)), 0, 4)))
	if 127 < u(ai) {
		goto bg
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 1))) = b(ai)
	gJ = 1
bh:
	m5 = *I(p.Add(a, v(u(c))+1280))
	d6 = m5 + gJ
	*I(p.Add(a, v(u(c))+1280)) = d6
	if u(ai+-1) <= 4294967293 {
		dj = d6
		goto aj
	}
	d7 = d6
bi:
	gL = gH + 1
	nj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	if u(gL) < u(i(u(nj)>>13)&1023) {
		a1 = d7
		d5 = d5 + 20
		gH = gL
		goto bf
	}
	cB = d7
be:
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	nk = i(*H(p.Add(a, base.MemoryEA(m, v(u(cC)), 60, 2))))
	if nk&1023 == 0 {
		cY = cB
		goto ak
	}
	nl = 0
	nm = *I(p.Add(a, k[3]))
	if u(bT-cB+nm) < 2 {
		ab = z
		aL = N
		ad = R
		aO = e
		aP = C
		aQ = s
		aC = nl
		aR = E
		aS = K
		aM = S
		f = c
		aD = G
		ah = T
		aN = W
		aT = O
		aU = P
		aV = A
		aW = F
		aX = Q
		aY = L
		aZ = r
		goto b
	}
	*I(p.Add(a, v(u(c))+1280)) = cB + 2
	cW = 0
	d8 = 1
bj:
	nn = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 68, 4)))
	gM = cW * 40
	d9 = nn + gM
	no = i(*B(p.Add(a, base.MemoryEA(m, v(u(d9)), 13, 1))))
	if no&4 == 0 {
		ee = d8
		goto Q
	}
	gN = 0
	ea = *I(p.Add(a, v(u(c))+1280))
	np = *I(p.Add(a, k[3]))
	if u(bT-ea+np) < 5 {
		ab = z
		aL = N
		ad = R
		aO = e
		aP = C
		aQ = s
		aC = gN
		aR = E
		aS = K
		aM = S
		f = c
		aD = G
		ah = T
		aN = W
		aT = O
		aU = P
		aV = A
		aW = F
		aX = Q
		aY = L
		aZ = r
		goto b
	}
	gO = cW + 1023
	*B(p.Add(a, base.MemoryEA(m, v(u(ea)), 1, 1))) = b(gO)
	nq = i(u(gO)>>8) | 128
	*B(p.Add(a, u(ea))) = b(nq)
	nr = *I(p.Add(a, v(u(c))+1280))
	gP = nr + 2
	*I(p.Add(a, v(u(c))+1280)) = gP
	cp = Fn58756(m, r, cC, cW, gP, d8&1)
	a = m.M
	*I(p.Add(a, v(u(c))+1280)) = cp
	if cp == 0 {
		ab = z
		aL = N
		ad = R
		aO = e
		aP = C
		aQ = s
		aC = gN
		aR = E
		aS = K
		aM = S
		f = c
		aD = G
		ah = T
		aN = W
		aT = O
		aU = P
		aV = A
		aW = F
		aX = Q
		aY = L
		aZ = r
		goto b
	}
	ns = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	nt = i(*H(p.Add(a, v(u(C))+2)))
	gQ = 20
	nu = *I(p.Add(a, base.MemoryEA(m, v(u(d9)), 32, 4)))
	dk = ns + nt*gQ + nu*gQ
	nv = i(*B(p.Add(a, v(u(d9))+5)))
	if nv&64 == 0 {
		goto bk
	}
	gR = c + 1280
	nw = 0
	nx = m.G0
	cD = nx - 16
	m.G0 = cD
	ny = *I(p.Add(a, base.MemoryEA(m, v(u(dk)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cD)), 12, 4))) = ny
	nz = *I(p.Add(a, u(dk)))
	*I(p.Add(a, v(u(cD))+8)) = nz
	nA = *I(p.Add(a, base.MemoryEA(m, v(u(gR)), 0, 4)))
	nB = *I(p.Add(a, k[3]))
	gS = r - nA + nB + -18
	gT = Fn54524(m, cD+8, nw)
	a = m.M
	if u(gS) < u(gT) {
		goto bl
	}
	nC = Fn54525(m, cD+8, gR)
	a = m.M
bl:
	m.G0 = cD + 16
	gU = 0
	if u(gT) <= u(gS) {
		ee = gU
		goto Q
	}
	ab = z
	aL = N
	ad = R
	aO = e
	aP = C
	aQ = s
	aC = gU
	aR = E
	aS = K
	aM = S
	f = c
	aD = G
	ah = T
	aN = W
	aT = O
	aU = P
	aV = A
	aW = F
	aX = Q
	aY = L
	aZ = r
b:
	if aC != 0 {
		goto bm
	}
	xk = Fn58752(m, aZ, f+88)
	a = m.M
	xl = m.ExcPending
	if xl != 0 {
		Y = f
		goto a
	}
	if xk != 0 {
		goto bn
	}
	Fn57561(m, f+88)
	a = m.M
	xm = m.ExcPending
	if xm != 0 {
		Y = f
		goto a
	}
	a2 = f + 88
	gc = 1
	cT = 0
	cm = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(a2)), 544, 8))) = cm
	kR = f + 640
	*J(p.Add(a, base.MemoryEA(m, v(u(kR)), 0, 8))) = cm
	*J(p.Add(a, base.MemoryEA(m, v(u(a2)), 1120, 8))) = cm
	*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 1128, 1))) = b(gc)
	*I(p.Add(a, v(u(a2))+1084)) = cT
	*J(p.Add(a, v(u(a2))+1076)) = cm
	kS = f + 652
	*I(p.Add(a, v(u(a2))+548)) = kS
	*I(p.Add(a, base.MemoryEA(m, v(u(f+648)), 0, 4))) = cT
	*I(p.Add(a, u(kR))) = kS
	xn = 556
	xo = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, a2, i(556), 4)))))
	xp = xo + gc
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, a2, i(556), 4))), u(xp))
	*J(p.Add(a, u(a2))) = cm
	kT = f + 96
	*J(p.Add(a, base.MemoryEA(m, v(u(kT)), 0, 8))) = cm
	*I(p.Add(a, v(u(a2))+540)) = cT
	*J(p.Add(a, v(u(a2))+532)) = cm
	*I(p.Add(a, base.MemoryEA(m, v(u(f+104)), 0, 4))) = cT
	kU = f + 108
	*I(p.Add(a, v(u(a2))+4)) = kU
	*I(p.Add(a, u(kT))) = kU
	xq = 12
	xr = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, a2, i(12), 4)))))
	xs = xr + gc
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, a2, i(12), 4))), u(xs))
	*J(p.Add(a, v(u(a2))+1104)) = 12231
	*J(p.Add(a, v(u(a2))+1096)) = cm
	*H(p.Add(a, v(u(a2))+1088)) = h(cT)
	*B(p.Add(a, v(u(a2))+1090)) = b(cT)
	*I(p.Add(a, v(u(a2))+1112)) = a2
	Fn57559(m, a2)
	a = m.M
	xt = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	xu = i(*B(p.Add(a, base.MemoryEA(m, v(u(xt)), 49, 1))))
	if xu&1 == 0 {
		goto al
	}
	kV = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1188, 4)))
	xv = i(*B(p.Add(a, base.MemoryEA(m, v(u(kV<<2)), 14862258, 1))))
	if xv != 1 {
		goto bo
	}
	*I(p.Add(a, v(u(f))+1188)) = 2
bo:
	if kV != 2 {
		goto al
	}
	xw = i(*B(p.Add(a, v(u(f))+1178)))
	if xw != 1 {
		goto bp
	}
	xx = *I(p.Add(a, v(u(f))+1180))
	de = xx<<6&8128 + 18416584
	xy = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch xy + -1 {
	case 0, 1:
		goto bq
	case 2:
		goto br
	case 3:
		goto bs
	case 4:
		goto bt
	default:
	}
	AT = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, de, i(0), 8))), base.Ui64(j(1))))
L:
	kW = 0
	*I(p.Add(a, v(u(f))+1180)) = kW
	*B(p.Add(a, v(u(f))+1178)) = b(kW)
bp:
	*I(p.Add(a, v(u(f))+1188)) = 2
al:
	xz = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 1284, 4))) = 224
	*I(p.Add(a, v(u(f))+1280)) = 338445
	AY = *J(p.Add(a, v(u(f))+1280))
	*J(p.Add(a, v(u(f))+24)) = AY
	Fn52839(m, xz+4, f+24)
	a = m.M
	xA = m.ExcPending
	if xA != 0 {
		Y = f
		goto a
	}
	Fn58969(m, ad, f+88)
	a = m.M
	xB = m.ExcPending
	if xB != 0 {
		Y = f
		goto a
	}
	dW = *I(p.Add(a, u(ah)))
	xC = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, dW, i(4), 4))), u(xC))
	kX = 56
	xD = base.AtomicLoad32_8u(m, dW, i(32))
	if xD != 1 {
		cf = ab
		cg = f
		dg = kX
		goto K
	}
	xE = 0
	base.AtomicStore32_8(m, dW, i(32), xE)
	xF = *I(p.Add(a, base.MemoryEA(m, v(u(dW)), 8, 4)))
	Fn57688(m, xF)
	a = m.M
	xG = m.ExcPending
	if xG != 0 {
		Y = f
		goto a
	}
	xH = 0
	xI = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[2])) = xI + 1
	cf = ab
	cg = f
	dg = kX
	goto K
a6:
	gC = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 8, 4)))
	if gC != 0 {
		bS = gC
		goto J
	}
	lR = Fn58958(m, bB, bH, 2)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		Y = q
		goto a
	}
	gD = *I(p.Add(a, v(u(bH))+8))
	if gD == 0 {
		cf = bB
		cg = q
		dg = lR
		goto K
	}
	bS = gD
	goto J
bu:
	yk = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 264, 4)))
	gg = *I(p.Add(a, v(u(ad))+180))
	if gg != 0 {
		goto bv
	}
	ld = 302309
bw:
	*I(p.Add(a, u(f))) = ld
	Fn52998(m, yk, 2, 3019, 439311, f)
	a = m.M
	ym = m.ExcPending
	if ym != 0 {
		Y = f
		goto a
	}
	cf = ab
	cg = f
	dg = 14
	goto K
c:
	ab = a7
	aL = a8
	ad = a9
	aO = ba
	aP = bb
	aQ = bc
	aC = 0
	aR = bd
	aS = be
	aM = bf
	f = bg
	aD = bh
	ah = bi
	aN = bj
	aT = bk
	aU = bl
	aV = bm
	aW = bn
	aX = bo
	aY = bp
	aZ = bq
	goto b
a9:
	nW = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 1))))
	if nW&64 != 0 {
		goto bx
	}
	Fn58989(m, 1471016, 518033, 1189)
	a = m.M
	nX = m.ExcPending
	if nX != 0 {
		Y = c
		goto a
	}
	goto ad
ba:
	mj = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(mj)
	ci = j(v(g) >> 32)
	if 549755813887 < v(g) {
		goto by
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 1, 1))) = b(ci)
	bI = 2
j:
	aE = t + bI
	bs = base.I32_wrap_i64(g)
	if 127 < u(bs) {
		goto bz
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))) = b(g)
	bU = 1
k:
	bJ = bU + bI
	goto f
bb:
	if !(16383 < v(g)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(t)), 1, 1))) = b(g)
		mc = i(u(base.I32_wrap_i64(g))>>8) | 128
		*B(p.Add(a, u(t))) = b(mc)
		bJ = 2
		goto f
	}
	if !(2097151 < v(g)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(t)), 2, 1))) = b(g)
		yH = j(v(g) >> 8)
		*B(p.Add(a, v(u(t))+1)) = b(yH)
		md = i(u(base.I32_wrap_i64(g))>>16) | 192
		*B(p.Add(a, u(t))) = b(md)
		bJ = 3
		goto f
	}
	if !(268435455 < v(g)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(t)), 3, 1))) = b(g)
		yI = j(v(g) >> 8)
		*B(p.Add(a, v(u(t))+2)) = b(yI)
		yJ = j(v(g) >> 16)
		*B(p.Add(a, v(u(t))+1)) = b(yJ)
		me = i(u(base.I32_wrap_i64(g))>>24) | 224
		*B(p.Add(a, u(t))) = b(me)
		bJ = 4
		goto f
	}
	if !(v(g) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(t)), 1, 1))) = b(g)
		mf = i(u(base.I32_wrap_i64(g))>>8) & 251
		*B(p.Add(a, u(t))) = b(mf)
		bJ = 2
		goto f
	}
	if !(v(g) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(t)), 2, 1))) = b(g)
		yK = j(v(g) >> 8)
		*B(p.Add(a, v(u(t))+1)) = b(yK)
		mg = i(u(base.I32_wrap_i64(g))>>16) & 253
		*B(p.Add(a, u(t))) = b(mg)
		bJ = 3
		goto f
	}
	if !(v(g) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(t)), 3, 1))) = b(g)
		mh = 254
		*B(p.Add(a, u(t))) = b(mh)
		yL = j(v(g) >> 8)
		*B(p.Add(a, v(u(t))+2)) = b(yL)
		yM = j(v(g) >> 16)
		*B(p.Add(a, v(u(t))+1)) = b(yM)
		bJ = 4
		goto f
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 1))) = b(g)
	mi = 240
	*B(p.Add(a, u(t))) = b(mi)
	yN = j(v(g) >> 8)
	*B(p.Add(a, v(u(t))+3)) = b(yN)
	yO = j(v(g) >> 16)
	*B(p.Add(a, v(u(t))+2)) = b(yO)
	yP = j(v(g) >> 24)
	*B(p.Add(a, v(u(t))+1)) = b(yP)
	bJ = 5
	goto f
by:
	if !(70368744177663 < v(g)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(t)), 2, 1))) = b(ci)
		mk = base.I32_wrap_i64(j(v(g)>>40)) | 128
		*B(p.Add(a, v(u(t))+1)) = b(mk)
		bI = 3
		goto j
	}
	if !(9007199254740991 < v(g)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(t)), 3, 1))) = b(ci)
		yQ = j(v(g) >> 40)
		*B(p.Add(a, v(u(t))+2)) = b(yQ)
		ml = base.I32_wrap_i64(j(v(g)>>48)) | 192
		*B(p.Add(a, v(u(t))+1)) = b(ml)
		bI = 4
		goto j
	}
	if !(1152921504606846975 < v(g)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 1))) = b(ci)
		yR = j(v(g) >> 40)
		*B(p.Add(a, v(u(t))+3)) = b(yR)
		yS = j(v(g) >> 48)
		*B(p.Add(a, v(u(t))+2)) = b(yS)
		mm = base.I32_wrap_i64(j(v(g)>>56)) | 224
		*B(p.Add(a, v(u(t))+1)) = b(mm)
		bI = 5
		goto j
	}
	if !(v(g) < 18446739675663040512) {
		*B(p.Add(a, base.MemoryEA(m, v(u(t)), 2, 1))) = b(ci)
		mn = base.I32_wrap_i64(j(v(g)>>40)) & 251
		*B(p.Add(a, v(u(t))+1)) = b(mn)
		bI = 3
		goto j
	}
	if !(v(g) < 18446181123756130304) {
		*B(p.Add(a, base.MemoryEA(m, v(u(t)), 3, 1))) = b(ci)
		yT = j(v(g) >> 40)
		*B(p.Add(a, v(u(t))+2)) = b(yT)
		mo = base.I32_wrap_i64(j(v(g)>>48)) & 253
		*B(p.Add(a, v(u(t))+1)) = b(mo)
		bI = 4
		goto j
	}
	if !(v(g) < 18374686479671623680) {
		*B(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 1))) = b(ci)
		mp = 254
		*B(p.Add(a, v(u(t))+1)) = b(mp)
		yU = j(v(g) >> 40)
		*B(p.Add(a, v(u(t))+3)) = b(yU)
		yV = j(v(g) >> 48)
		*B(p.Add(a, v(u(t))+2)) = b(yV)
		bI = 5
		goto j
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 5, 1))) = b(ci)
	mq = 240
	*B(p.Add(a, v(u(t))+1)) = b(mq)
	yW = j(v(g) >> 40)
	*B(p.Add(a, v(u(t))+4)) = b(yW)
	yX = j(v(g) >> 48)
	*B(p.Add(a, v(u(t))+3)) = b(yX)
	yY = j(v(g) >> 56)
	*B(p.Add(a, v(u(t))+2)) = b(yY)
	bI = 6
	goto j
bz:
	if !(16383 < u(bs)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 1, 1))) = b(g)
		mr = i(u(bs)>>8) | 128
		*B(p.Add(a, u(aE))) = b(mr)
		bU = 2
		goto k
	}
	if !(2097151 < u(bs)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 2, 1))) = b(g)
		yZ = j(v(g) >> 8)
		*B(p.Add(a, v(u(aE))+1)) = b(yZ)
		ms = i(u(bs)>>16) | 192
		*B(p.Add(a, u(aE))) = b(ms)
		bU = 3
		goto k
	}
	if !(268435455 < u(bs)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 3, 1))) = b(g)
		y0 = j(v(g) >> 8)
		*B(p.Add(a, v(u(aE))+2)) = b(y0)
		y1 = j(v(g) >> 16)
		*B(p.Add(a, v(u(aE))+1)) = b(y1)
		mt = i(u(bs)>>24) | 224
		*B(p.Add(a, u(aE))) = b(mt)
		bU = 4
		goto k
	}
	if !(u(bs) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 1, 1))) = b(g)
		mu = i(u(bs)>>8) & 251
		*B(p.Add(a, u(aE))) = b(mu)
		bU = 2
		goto k
	}
	if !(u(bs) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 2, 1))) = b(g)
		y2 = j(v(g) >> 8)
		*B(p.Add(a, v(u(aE))+1)) = b(y2)
		mv = i(u(bs)>>16) & 253
		*B(p.Add(a, u(aE))) = b(mv)
		bU = 3
		goto k
	}
	if !(u(bs) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 3, 1))) = b(g)
		mw = 254
		*B(p.Add(a, u(aE))) = b(mw)
		y3 = j(v(g) >> 8)
		*B(p.Add(a, v(u(aE))+2)) = b(y3)
		y4 = j(v(g) >> 16)
		*B(p.Add(a, v(u(aE))+1)) = b(y4)
		bU = 4
		goto k
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 1))) = b(g)
	mx = 240
	*B(p.Add(a, u(aE))) = b(mx)
	y5 = j(v(g) >> 8)
	*B(p.Add(a, v(u(aE))+3)) = b(y5)
	y6 = j(v(g) >> 16)
	*B(p.Add(a, v(u(aE))+2)) = b(y6)
	y7 = j(v(g) >> 24)
	*B(p.Add(a, v(u(aE))+1)) = b(y7)
	bU = 5
	goto k
bc:
	mG = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(mG)
	cj = j(v(l) >> 32)
	if 549755813887 < v(l) {
		goto bA
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(cj)
	bK = 2
l:
	aF = w + bK
	bt = base.I32_wrap_i64(l)
	if 127 < u(bt) {
		goto bB
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))) = b(l)
	bV = 1
m:
	bL = bV + bK
	goto g
bd:
	if !(16383 < v(l)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(l)
		mz = i(u(base.I32_wrap_i64(l))>>8) | 128
		*B(p.Add(a, u(w))) = b(mz)
		bL = 2
		goto g
	}
	if !(2097151 < v(l)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 2, 1))) = b(l)
		y8 = j(v(l) >> 8)
		*B(p.Add(a, v(u(w))+1)) = b(y8)
		mA = i(u(base.I32_wrap_i64(l))>>16) | 192
		*B(p.Add(a, u(w))) = b(mA)
		bL = 3
		goto g
	}
	if !(268435455 < v(l)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 3, 1))) = b(l)
		y9 = j(v(l) >> 8)
		*B(p.Add(a, v(u(w))+2)) = b(y9)
		za = j(v(l) >> 16)
		*B(p.Add(a, v(u(w))+1)) = b(za)
		mB = i(u(base.I32_wrap_i64(l))>>24) | 224
		*B(p.Add(a, u(w))) = b(mB)
		bL = 4
		goto g
	}
	if !(v(l) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(l)
		mC = i(u(base.I32_wrap_i64(l))>>8) & 251
		*B(p.Add(a, u(w))) = b(mC)
		bL = 2
		goto g
	}
	if !(v(l) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 2, 1))) = b(l)
		zb = j(v(l) >> 8)
		*B(p.Add(a, v(u(w))+1)) = b(zb)
		mD = i(u(base.I32_wrap_i64(l))>>16) & 253
		*B(p.Add(a, u(w))) = b(mD)
		bL = 3
		goto g
	}
	if !(v(l) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 3, 1))) = b(l)
		mE = 254
		*B(p.Add(a, u(w))) = b(mE)
		zc = j(v(l) >> 8)
		*B(p.Add(a, v(u(w))+2)) = b(zc)
		zd = j(v(l) >> 16)
		*B(p.Add(a, v(u(w))+1)) = b(zd)
		bL = 4
		goto g
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 1))) = b(l)
	mF = 240
	*B(p.Add(a, u(w))) = b(mF)
	ze = j(v(l) >> 8)
	*B(p.Add(a, v(u(w))+3)) = b(ze)
	zf = j(v(l) >> 16)
	*B(p.Add(a, v(u(w))+2)) = b(zf)
	zg = j(v(l) >> 24)
	*B(p.Add(a, v(u(w))+1)) = b(zg)
	bL = 5
	goto g
bA:
	if !(70368744177663 < v(l)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 2, 1))) = b(cj)
		mH = base.I32_wrap_i64(j(v(l)>>40)) | 128
		*B(p.Add(a, v(u(w))+1)) = b(mH)
		bK = 3
		goto l
	}
	if !(9007199254740991 < v(l)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 3, 1))) = b(cj)
		zh = j(v(l) >> 40)
		*B(p.Add(a, v(u(w))+2)) = b(zh)
		mI = base.I32_wrap_i64(j(v(l)>>48)) | 192
		*B(p.Add(a, v(u(w))+1)) = b(mI)
		bK = 4
		goto l
	}
	if !(1152921504606846975 < v(l)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 1))) = b(cj)
		zi = j(v(l) >> 40)
		*B(p.Add(a, v(u(w))+3)) = b(zi)
		zj = j(v(l) >> 48)
		*B(p.Add(a, v(u(w))+2)) = b(zj)
		mJ = base.I32_wrap_i64(j(v(l)>>56)) | 224
		*B(p.Add(a, v(u(w))+1)) = b(mJ)
		bK = 5
		goto l
	}
	if !(v(l) < 18446739675663040512) {
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 2, 1))) = b(cj)
		mK = base.I32_wrap_i64(j(v(l)>>40)) & 251
		*B(p.Add(a, v(u(w))+1)) = b(mK)
		bK = 3
		goto l
	}
	if !(v(l) < 18446181123756130304) {
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 3, 1))) = b(cj)
		zk = j(v(l) >> 40)
		*B(p.Add(a, v(u(w))+2)) = b(zk)
		mL = base.I32_wrap_i64(j(v(l)>>48)) & 253
		*B(p.Add(a, v(u(w))+1)) = b(mL)
		bK = 4
		goto l
	}
	if !(v(l) < 18374686479671623680) {
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 1))) = b(cj)
		mM = 254
		*B(p.Add(a, v(u(w))+1)) = b(mM)
		zl = j(v(l) >> 40)
		*B(p.Add(a, v(u(w))+3)) = b(zl)
		zm = j(v(l) >> 48)
		*B(p.Add(a, v(u(w))+2)) = b(zm)
		bK = 5
		goto l
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 5, 1))) = b(cj)
	mN = 240
	*B(p.Add(a, v(u(w))+1)) = b(mN)
	zn = j(v(l) >> 40)
	*B(p.Add(a, v(u(w))+4)) = b(zn)
	zo = j(v(l) >> 48)
	*B(p.Add(a, v(u(w))+3)) = b(zo)
	zp = j(v(l) >> 56)
	*B(p.Add(a, v(u(w))+2)) = b(zp)
	bK = 6
	goto l
bB:
	if !(16383 < u(bt)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 1, 1))) = b(l)
		mO = i(u(bt)>>8) | 128
		*B(p.Add(a, u(aF))) = b(mO)
		bV = 2
		goto m
	}
	if !(2097151 < u(bt)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 2, 1))) = b(l)
		zq = j(v(l) >> 8)
		*B(p.Add(a, v(u(aF))+1)) = b(zq)
		mP = i(u(bt)>>16) | 192
		*B(p.Add(a, u(aF))) = b(mP)
		bV = 3
		goto m
	}
	if !(268435455 < u(bt)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 3, 1))) = b(l)
		zr = j(v(l) >> 8)
		*B(p.Add(a, v(u(aF))+2)) = b(zr)
		zs = j(v(l) >> 16)
		*B(p.Add(a, v(u(aF))+1)) = b(zs)
		mQ = i(u(bt)>>24) | 224
		*B(p.Add(a, u(aF))) = b(mQ)
		bV = 4
		goto m
	}
	if !(u(bt) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 1, 1))) = b(l)
		mR = i(u(bt)>>8) & 251
		*B(p.Add(a, u(aF))) = b(mR)
		bV = 2
		goto m
	}
	if !(u(bt) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 2, 1))) = b(l)
		zt = j(v(l) >> 8)
		*B(p.Add(a, v(u(aF))+1)) = b(zt)
		mS = i(u(bt)>>16) & 253
		*B(p.Add(a, u(aF))) = b(mS)
		bV = 3
		goto m
	}
	if !(u(bt) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 3, 1))) = b(l)
		mT = 254
		*B(p.Add(a, u(aF))) = b(mT)
		zu = j(v(l) >> 8)
		*B(p.Add(a, v(u(aF))+2)) = b(zu)
		zv = j(v(l) >> 16)
		*B(p.Add(a, v(u(aF))+1)) = b(zv)
		bV = 4
		goto m
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 1))) = b(l)
	mU = 240
	*B(p.Add(a, u(aF))) = b(mU)
	zw = j(v(l) >> 8)
	*B(p.Add(a, v(u(aF))+3)) = b(zw)
	zx = j(v(l) >> 16)
	*B(p.Add(a, v(u(aF))+2)) = b(zx)
	zy = j(v(l) >> 24)
	*B(p.Add(a, v(u(aF))+1)) = b(zy)
	bV = 5
	goto m
aj:
	ng = 0
	nh = *I(p.Add(a, k[3]))
	if u(bT-dj+nh) < u(ai) {
		ab = z
		aL = N
		ad = R
		aO = e
		aP = C
		aQ = s
		aC = ng
		aR = E
		aS = K
		aM = S
		f = c
		aD = G
		ah = T
		aN = W
		aT = O
		aU = P
		aV = A
		aW = F
		aX = Q
		aY = L
		aZ = r
		goto b
	}
	if ai == 0 {
		goto bC
	}
	ni = *I(p.Add(a, base.MemoryEA(m, v(u(gI)), 0, 4)))
	base.MemoryCopy(m, dj, ni, ai)
bC:
	gK = dj + ai
	*I(p.Add(a, v(u(c))+1280)) = gK
	d7 = gK
	goto bi
M:
	*B(p.Add(a, base.MemoryEA(m, v(u(a1+di)), 0, 1))) = b(ai)
	nf = *I(p.Add(a, v(u(c))+1280))
	dj = nf + dh
	goto aj
am:
	dh = 3
	di = 2
	goto M
bD:
	nb = 240
	*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 1))) = b(nb)
	nc = i(u(ai) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 3, 1))) = b(nc)
	nd = i(u(ai) >> 16)
	*B(p.Add(a, v(u(a1))+2)) = b(nd)
	ne = i(u(ai) >> 24)
	*B(p.Add(a, v(u(a1))+1)) = b(ne)
	dh = 5
	di = 4
	goto M
an:
	dh = 4
	di = 3
	goto M
bE:
	if u(ai) < 4294836224 {
		goto bF
	}
	m6 = i(u(ai) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 1, 1))) = b(m6)
	m7 = i(u(ai)>>16) & 253
	*B(p.Add(a, u(a1))) = b(m7)
	goto am
bg:
	if !(16383 < u(ai)) {
		mY = i(u(ai)>>8) | 128
		*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 1))) = b(mY)
		dh = 2
		di = 1
		goto M
	}
	if !(2097151 < u(ai)) {
		mZ = i(u(ai) >> 8)
		*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 1, 1))) = b(mZ)
		m0 = i(u(ai)>>16) | 192
		*B(p.Add(a, u(a1))) = b(m0)
		goto am
	}
	if !(268435455 < u(ai)) {
		m1 = i(u(ai) >> 8)
		*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 2, 1))) = b(m1)
		m2 = i(u(ai) >> 16)
		*B(p.Add(a, v(u(a1))+1)) = b(m2)
		m3 = i(u(ai)>>24) | 224
		*B(p.Add(a, u(a1))) = b(m3)
		goto an
	}
	if u(ai) < 4294966272 {
		goto bE
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 1, 1))) = b(ai)
	m4 = i(u(ai)>>8) & 251
	*B(p.Add(a, u(a1))) = b(m4)
	gJ = 2
	goto bh
bF:
	if u(ai) < 4278190080 {
		goto bD
	}
	m8 = 254
	*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 1))) = b(m8)
	m9 = i(u(ai) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 2, 1))) = b(m9)
	na = i(u(ai) >> 16)
	*B(p.Add(a, v(u(a1))+1)) = b(na)
	goto an
ak:
	nT = 0
	nU = *I(p.Add(a, k[3]))
	if u(bT-cY+nU) < 2 {
		ab = z
		aL = N
		ad = R
		aO = e
		aP = C
		aQ = s
		aC = nT
		aR = E
		aS = K
		aM = S
		f = c
		aD = G
		ah = T
		aN = W
		aT = O
		aU = P
		aV = A
		aW = F
		aX = Q
		aY = L
		aZ = r
		goto b
	}
	g6 = i(*B(p.Add(a, v(u(r))+42)))
	g7 = i(*B(p.Add(a, v(u(r))+43)))
	*B(p.Add(a, base.MemoryEA(m, v(u(cY)), 1, 1))) = b(g7)
	*B(p.Add(a, u(cY))) = b(g6)
	g8 = 8
	ef = g7 | g6<<(uint(g8)%32)
	g9 = r + ef
	dl = cY - r + 2
	*B(p.Add(a, base.MemoryEA(m, v(u(g9)), 1, 1))) = b(dl)
	ha = i(u(dl) >> (uint(g8) % 32))
	*B(p.Add(a, u(g9))) = b(ha)
	*B(p.Add(a, v(u(r))+43)) = b(dl)
	*B(p.Add(a, v(u(r))+42)) = b(ha)
	Fn58758(m, r, ef, dl, c+88)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		Y = c
		goto a
	}
	ab = z
	aL = N
	ad = R
	aO = e
	aP = C
	aQ = s
	aC = ef
	aR = E
	aS = K
	aM = S
	f = c
	aD = G
	ah = T
	aN = W
	aT = O
	aU = P
	aV = A
	aW = F
	aX = Q
	aY = L
	aZ = r
	goto b
bG:
	nQ = *I(p.Add(a, v(u(c))+1280))
	g4 = nQ - cB
	g5 = 8
	nR = g4<<(uint(g5)%32) | i(u(g4&65280)>>(uint(g5)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(cB)), 0, 2))) = h(nR)
	nS = *I(p.Add(a, v(u(c))+1280))
	cY = nS
	goto ak
Q:
	g3 = cW + 1
	nP = *I(p.Add(a, v(u(cC))+60))
	if u(g3) < u(nP&1023) {
		cW = g3
		d8 = ee
		goto bj
	}
	goto bG
bk:
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(dk)), 8, 4)))
	if eb == -1 {
		goto bH
	}
	nD = i(*B(p.Add(a, v(u(cC))+48)))
	if nD&32 == 0 {
		cX = 768
		goto R
	}
	nE = *I(p.Add(a, v(u(cC))+68))
	ec = nE + gM
	gV = *I(p.Add(a, base.MemoryEA(m, v(u(ec)), 8, 4)))
	if gV&16711680 != 0 {
		goto ao
	}
	gW = 3072
	gX = gV & 255
	switch gX + -14 {
	case 0, 2:
		goto ao
	case 1:
		cX = gW
		goto R
	default:
	}
	if gX != 5 {
		cX = gW
		goto R
	}
ao:
	nF = i(*H(p.Add(a, base.MemoryEA(m, v(u(ec)), 12, 2))))
	nG = i(*B(p.Add(a, base.MemoryEA(m, v(u(ec+14)), 0, 1))))
	gY = i(u(nF|nG<<16)>>11) & 4095
	if gY != 0 {
		goto bI
	}
	gZ = 3072
bJ:
	cX = gZ
R:
	nH = 0
	nI = *I(p.Add(a, k[3]))
	if u(eb) < u(cX) {
		goto bK
	}
	bF = cX
bL:
	if u(bT-cp+nI) < u(bF+5) {
		ab = z
		aL = N
		ad = R
		aO = e
		aP = C
		aQ = s
		aC = nH
		aR = E
		aS = K
		aM = S
		f = c
		aD = G
		ah = T
		aN = W
		aT = O
		aU = P
		aV = A
		aW = F
		aX = Q
		aY = L
		aZ = r
		goto b
	}
	if 127 < u(bF) {
		goto bM
	}
	g0 = 1
	g1 = bF
bN:
	*B(p.Add(a, base.MemoryEA(m, v(u(cp)), 0, 1))) = b(g1)
	nJ = *I(p.Add(a, v(u(c))+1280))
	g2 = nJ + g0
	*I(p.Add(a, v(u(c))+1280)) = g2
	if bF == 0 {
		ed = bF
		goto ap
	}
	nK = *I(p.Add(a, u(dk)))
	base.MemoryCopy(m, g2, nK, bF)
	ed = bF
ap:
	nO = *I(p.Add(a, v(u(c))+1280))
	*I(p.Add(a, v(u(c))+1280)) = nO + ed
	ee = 0
	goto Q
bH:
	nL = 0
	nM = *I(p.Add(a, k[3]))
	if u(bT-cp+nM) < 5 {
		ab = z
		aL = N
		ad = R
		aO = e
		aP = C
		aQ = s
		aC = nL
		aR = E
		aS = K
		aM = S
		f = c
		aD = G
		ah = T
		aN = W
		aT = O
		aU = P
		aV = A
		aW = F
		aX = Q
		aY = L
		aZ = r
		goto b
	}
	nN = 65531
	*H(p.Add(a, base.MemoryEA(m, v(u(cp)), 0, 2))) = h(nN)
	ed = 2
	goto ap
bI:
	gZ = gY
	goto bJ
bK:
	bF = eb
	goto bL
bM:
	*B(p.Add(a, base.MemoryEA(m, v(u(cp)), 1, 1))) = b(bF)
	g0 = 2
	g1 = i(u(bF)>>8) | -128
	goto bN
bx:
	nY = 0
	nZ = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	aG = r + -18
	hb = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 42, 1))))
	hc = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 43, 1))))
	eg = hb<<8 | hc
	bM = r + eg
	if u(nZ+aG-bM) < 50 {
		ab = z
		aL = N
		ad = R
		aO = e
		aP = C
		aQ = s
		aC = nY
		aR = E
		aS = K
		aM = S
		f = c
		aD = G
		ah = T
		aN = W
		aT = O
		aU = P
		aV = A
		aW = F
		aX = Q
		aY = L
		aZ = r
		goto b
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	hd = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 48, 4)))
	if s != 0 {
		goto bO
	}
	hg = 14
	hh = 0
bP:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4388, 4))) = bM + 3
	n1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bM)), 3, 1))) = b(n1)
	n2 = hg | Q | 64
	*B(p.Add(a, v(u(bM))+2)) = b(n2)
	x = bM + 4
	n = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 360, 8)))
	if 4294967295 < v(n) {
		goto bQ
	}
	if 127 < v(n) {
		goto bR
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(n)
	bO = 1
h:
	y = x + bO
	o = *J(p.Add(a, v(u(a4))+8))
	if 4294967295 < v(o) {
		goto bS
	}
	if 127 < v(o) {
		goto bT
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(o)
	bQ = 1
i:
	cq = y + bQ
	oL = *I(p.Add(a, v(u(a4))+48))
	hi = 1
	oM = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+oL&hi)), 0, 1))))
	oN = oM & 240
	*B(p.Add(a, base.MemoryEA(m, v(u(cq)), 0, 1))) = b(oN)
	eh = *I(p.Add(a, v(u(e))+20))
	oO = i(*B(p.Add(a, base.MemoryEA(m, v(u(eh)), 49, 1))))
	if oO&128 != 0 {
		goto bU
	}
	ei = -3
bV:
	oP = *I(p.Add(a, base.MemoryEA(m, v(u(eh)), 52, 4)))
	hj = i(u(oP)>>10) & 1023
	oQ = i(*B(p.Add(a, v(u(e))+32)))
	if oQ&64 == 0 {
		goto bW
	}
	hk = -1
	oR = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	hl = oR & 1023
	if hl == 0 {
		el = hk
		goto S
	}
	oS = *I(p.Add(a, base.MemoryEA(m, v(u(eh)), 64, 4)))
	ej = 24
	oT = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	dm = oT
	ek = 0
bX:
	oU = i(*H(p.Add(a, base.MemoryEA(m, v(u(dm+8)), 0, 2))))
	if oU&4095 != 0 {
		goto aq
	}
	oV = *I(p.Add(a, base.MemoryEA(m, v(u(dm)), 0, 4)))
	if oV != oS+ei*ej+hj*ej+ej {
		goto aq
	}
	em = ek
bY:
	if em == 0 {
		ho = 0
		goto bZ
	}
	oX = *I(p.Add(a, base.MemoryEA(m, v(u(F+em<<2)), 0, 4)))
	ho = oX & 268435455
bZ:
	cE = E + ho
	Ar = j(*B(p.Add(a, base.MemoryEA(m, v(u(cE)), 1, 1))))
	dn = i(*B(p.Add(a, u(cE))))
	gi = Ar<<32 | base.I64_extend_i32_u(dn)&255<<40
	hp = i(*B(p.Add(a, base.MemoryEA(m, v(u(cE)), 5, 1))))
	hq = i(*B(p.Add(a, v(u(cE))+4)))
	hr = i(*B(p.Add(a, v(u(cE))+3)))
	hs = i(*B(p.Add(a, v(u(cE))+2)))
	ht = 0
	if hh == ht {
		en = ht
		goto b0
	}
	d0 = 255
	As = *J(p.Add(a, v(u(z))+48))
	en = base.B2i32(base.I64_extend_i32_u(hs)&d0<<24|base.I64_extend_i32_u(hr)&d0<<16|base.I64_extend_i32_u(hq)&d0<<8|base.I64_extend_i32_u(hp)&d0|gi != As)
b0:
	hu = cq + 1
	gj = j(v(gi) >> 32)
	if 549755813887 < v(gi) {
		goto b1
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(hu)), 0, 1))) = b(gj)
	eo = 1
ar:
	br = hu + eo
	*B(p.Add(a, base.MemoryEA(m, v(u(br)), 3, 1))) = b(hp)
	*B(p.Add(a, v(u(br))+2)) = b(hq)
	*B(p.Add(a, v(u(br))+1)) = b(hr)
	*B(p.Add(a, u(br))) = b(hs)
	ep = *I(p.Add(a, v(u(e))+20))
	o0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ep)), 49, 1))))
	if o0&128 != 0 {
		goto b2
	}
	eq = -3
b3:
	o1 = *I(p.Add(a, base.MemoryEA(m, v(u(ep)), 52, 4)))
	hv = i(u(o1)>>10) & 1023
	o2 = i(*B(p.Add(a, v(u(e))+32)))
	if o2&64 == 0 {
		goto b4
	}
	hw = -1
	o3 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	hx = o3 & 1023
	if hx == 0 {
		es = hw
		goto T
	}
	o4 = *I(p.Add(a, base.MemoryEA(m, v(u(ep)), 64, 4)))
	hy = 24
	o5 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	do = o5
	er = 0
b5:
	o6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(do+8)), 0, 2))))
	if o6&4095 != 0 {
		goto as
	}
	o7 = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 0, 4)))
	if o7 != o4+eq*hy+hv*hy+48 {
		goto as
	}
	dp = er
b6:
	if dp != 0 {
		goto b7
	}
	et = 0
b8:
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(A+dp<<2)), 0, 4)))
	if 0 <= dq {
		goto b9
	}
	dr = -1
U:
	hB = br + 4
	bY = E + et
	pa = i(*B(p.Add(a, base.MemoryEA(m, v(u(bY)), 6, 1))))
	pb = i(*B(p.Add(a, v(u(bY))+5)))
	pc = i(*B(p.Add(a, v(u(bY))+4)))
	pd = i(*B(p.Add(a, v(u(bY))+3)))
	ds = i(*B(p.Add(a, v(u(bY))+1)))
	gk = 255
	dt = i(*B(p.Add(a, u(bY))))
	lh = base.I64_extend_i32_u(ds)&gk<<8 | base.I64_extend_i32_u(dt)&gk<<16
	cZ = i(*B(p.Add(a, v(u(bY))+2)))
	if 127 < v(lh|base.I64_extend_i32_u(cZ)&gk) {
		goto ca
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(hB)), 0, 1))) = b(cZ)
	du = 1
V:
	c0 = hB + du
	*B(p.Add(a, base.MemoryEA(m, v(u(c0)), 3, 1))) = b(pa)
	*B(p.Add(a, v(u(c0))+2)) = b(pb)
	*B(p.Add(a, v(u(c0))+1)) = b(pc)
	*B(p.Add(a, u(c0))) = b(pd)
	eu = c0 + 4
	*I(p.Add(a, v(u(c))+v(k[4]))) = eu
	ph = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 37, 2))))
	if ph&32736 == 0 {
		hJ = dr
		aq = eu
		hK = bY
		goto cb
	}
	hC = 0
	au = eu
	ev = hC
	ew = hC
cc:
	pi = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 47, 1))))
	if pi&4 == 0 {
		dv = ev
		goto cd
	}
	pj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	hD = pj + ew
	pk = *I(p.Add(a, base.MemoryEA(m, v(u(hD)), 0, 4)))
	hE = *I(p.Add(a, base.MemoryEA(m, v(u(pk)), 16, 4)))
	pl = i(*H(p.Add(a, base.MemoryEA(m, v(u(hD+8)), 0, 2))))
	if pl&4095 != 0 {
		goto ce
	}
	hF = hE & 32767
cf:
	dv = hF
cd:
	if dv != 0 {
		goto cg
	}
	ex = 0
ch:
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(A+dv<<2)), 0, 4)))
	if 0 <= dw {
		goto ci
	}
	X = -1
W:
	pn = 0
	po = *I(p.Add(a, k[3]))
	if u(aG-au+po) < 5 {
		ab = z
		aL = N
		ad = R
		aO = e
		aP = C
		aQ = s
		aC = pn
		aR = E
		aS = K
		aM = S
		f = c
		aD = G
		ah = T
		aN = W
		aT = O
		aU = P
		aV = A
		aW = F
		aX = Q
		aY = L
		aZ = r
		goto b
	}
	hG = E + ex
	if 127 < u(X) {
		goto cj
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))) = b(X)
	cr = 1
E:
	pE = *I(p.Add(a, v(u(c))+v(k[4])))
	dx = pE + cr
ck:
	pH = 0
	pI = *I(p.Add(a, k[3]))
	if u(aG-dx+pI) < u(X) {
		ab = z
		aL = N
		ad = R
		aO = e
		aP = C
		aQ = s
		aC = pH
		aR = E
		aS = K
		aM = S
		f = c
		aD = G
		ah = T
		aN = W
		aT = O
		aU = P
		aV = A
		aW = F
		aX = Q
		aY = L
		aZ = r
		goto b
	}
	if X == 0 {
		goto cl
	}
	base.MemoryCopy(m, dx, hG, X)
cl:
	hH = dx + X
	*I(p.Add(a, v(u(c))+v(k[4]))) = hH
	ez = hH
cm:
	hI = ev + 1
	pJ = *I(p.Add(a, v(u(e))+36))
	if u(hI) < u(i(u(pJ)>>13)&1023) {
		au = ez
		ev = hI
		ew = ew + 12
		goto cc
	}
	hJ = X
	aq = ez
	hK = hG
cb:
	if hd&256 != 0 {
		goto cn
	}
	hL = 384
co:
	hM = z + hL
	*I(p.Add(a, v(u(c))+v(k[5]))) = hK
	*I(p.Add(a, v(u(c))+v(k[6]))) = hJ
	pK = 0
	hN = *I(p.Add(a, k[3]))
	if s == pK {
		jx = hN
		c8 = aq
		goto at
	}
	if u(aG-aq+hN) < 5 {
		a7 = z
		a8 = N
		a9 = R
		ba = e
		bb = C
		bc = s
		bd = E
		be = K
		bf = S
		bg = c
		bh = G
		bi = T
		bj = W
		bk = O
		bl = P
		bm = A
		bn = F
		bo = Q
		bp = L
		bq = r
		goto c
	}
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	pL = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 46, 1))))
	if pL&192 == 0 {
		goto X
	}
	pM = *I(p.Add(a, u(G)))
	pN = i(*H(p.Add(a, base.MemoryEA(m, v(u(pM)), 60, 2))))
	if pN&1023 == 0 {
		goto X
	}
	if dy == 0 {
		goto X
	}
	pO = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	hO = dy
	dz = pO
	eA = dy
cp:
	pP = i(*B(p.Add(a, base.MemoryEA(m, v(u(dz+41)), 0, 1))))
	if pP&32 == 0 {
		eB = eA
		goto cq
	}
	pQ = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 68, 4)))
	pR = i(*H(p.Add(a, base.MemoryEA(m, v(u(dz)), 0, 2))))
	pS = *I(p.Add(a, base.MemoryEA(m, v(u(pQ+pR*40)), 36, 4)))
	pT = *I(p.Add(a, base.MemoryEA(m, v(u(pS)), 8, 4)))
	eB = eA - base.B2i32(pT == 0)
cq:
	hP = hO + -1
	if hP != 0 {
		hO = hP
		dz = dz + 96
		eA = eB
		goto cp
	}
	ag = eB
cr:
	if 127 < u(ag) {
		goto cs
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))) = b(ag)
	bZ = 1
n:
	qa = *I(p.Add(a, v(u(c))+v(k[4])))
	hQ = qa + bZ
	*I(p.Add(a, v(u(c))+v(k[4]))) = hQ
	qb = *I(p.Add(a, v(u(s))+24))
	if qb == 0 {
		fj = hQ
		goto au
	}
	eC = 0
	cF = 1
ct:
	bC = *I(p.Add(a, v(u(c))+v(k[4])))
	qc = *I(p.Add(a, k[3]))
	if u(aG-bC+qc) < 5 {
		a7 = z
		a8 = N
		a9 = R
		ba = e
		bb = C
		bc = s
		bd = E
		be = K
		bf = S
		bg = c
		bh = G
		bi = T
		bj = W
		bk = O
		bl = P
		bm = A
		bn = F
		bo = Q
		bp = L
		bq = r
		goto c
	}
	qd = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	bw = qd + eC*96
	hR = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 40, 4)))
	eD = hR & 16384
	cs = i(*H(p.Add(a, u(bw))))
	hS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	dA = hR & 8192
	if dA == 0 {
		goto cu
	}
	if hS&12582912 == 0 {
		goto cv
	}
	qe = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 68, 4)))
	qf = *I(p.Add(a, base.MemoryEA(m, v(u(qe+cs*40)), 36, 4)))
	qg = *I(p.Add(a, base.MemoryEA(m, v(u(qf)), 8, 4)))
	if qg == 0 {
		c7 = cF
		goto F
	}
cv:
	bR = cs + 1023
cw:
	if 16383 < u(bR) {
		goto cx
	}
	hU = i(u(bR)>>8) | -128
	hV = 2
	hW = bR
cy:
	*B(p.Add(a, base.MemoryEA(m, v(u(bC)), 1, 1))) = b(hW)
	*B(p.Add(a, u(bC))) = b(hU)
	qn = *I(p.Add(a, v(u(c))+v(k[4])))
	eF = qn + hV
	*I(p.Add(a, v(u(c))+v(k[4]))) = eF
	if dA == 0 {
		b0 = bR
		h5 = eF
		goto av
	}
	qo = i(*H(p.Add(a, u(bw))))
	eG = Fn58756(m, r, a4, qo, eF, cF&1)
	a = m.M
	*I(p.Add(a, v(u(c))+v(k[4]))) = eG
	if eG == 0 {
		a7 = z
		a8 = N
		a9 = R
		ba = e
		bb = C
		bc = s
		bd = E
		be = K
		bf = S
		bg = c
		bh = G
		bi = T
		bj = W
		bk = O
		bl = P
		bm = A
		bn = F
		bo = Q
		bp = L
		bq = r
		goto c
	}
	qp = i(*B(p.Add(a, v(u(a4))+48)))
	if qp&32 == 0 {
		cG = 768
		goto Y
	}
	qq = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 68, 4)))
	qr = i(*H(p.Add(a, u(bw))))
	eH = qq + qr*40
	hX = *I(p.Add(a, base.MemoryEA(m, v(u(eH)), 8, 4)))
	if hX&16711680 != 0 {
		goto aw
	}
	hY = 3072
	hZ = hX & 255
	switch hZ + -14 {
	case 0, 2:
		goto aw
	case 1:
		cG = hY
		goto Y
	default:
	}
	if hZ != 5 {
		cG = hY
		goto Y
	}
aw:
	qs = i(*H(p.Add(a, base.MemoryEA(m, v(u(eH)), 12, 2))))
	qt = i(*B(p.Add(a, base.MemoryEA(m, v(u(eH+14)), 0, 1))))
	h0 = i(u(qs|qt<<16)>>11) & 4095
	if h0 != 0 {
		goto cz
	}
	h1 = 3072
cA:
	cG = h1
Y:
	h2 = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 48, 4)))
	qu = *I(p.Add(a, base.MemoryEA(m, v(u(h2)), 0, 4)))
	*I(p.Add(a, v(u(c))+v(k[5]))) = qu
	eI = *I(p.Add(a, base.MemoryEA(m, v(u(h2)), 8, 4)))
	if u(cG) < u(eI) {
		goto cB
	}
	h3 = eI
cC:
	if eI == -1 {
		goto cD
	}
	eJ = h3
cE:
	*I(p.Add(a, v(u(c))+v(k[6]))) = eJ
	h4 = 0
	qv = *I(p.Add(a, k[3]))
	if u(aG-eG+qv) < 15 {
		ab = z
		aL = N
		ad = R
		aO = e
		aP = C
		aQ = s
		aC = h4
		aR = E
		aS = K
		aM = S
		f = c
		aD = G
		ah = T
		aN = W
		aT = O
		aU = P
		aV = A
		aW = F
		aX = Q
		aY = L
		aZ = r
		goto b
	}
	eT = h4
	iw = bR
	ae = eJ
	eU = cG
cF:
	if eD == 0 {
		goto cG
	}
	ix = eU
	iy = eT
cH:
	iz = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 48, 4)))
	q3 = 0
	q4 = m.G0
	cI = q4 - 16
	m.G0 = cI
	q5 = *I(p.Add(a, base.MemoryEA(m, v(u(iz)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cI)), 12, 4))) = q5
	q6 = *I(p.Add(a, u(iz)))
	*I(p.Add(a, v(u(cI))+8)) = q6
	q7 = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[4]))), 0, 4)))
	q8 = *I(p.Add(a, k[3]))
	iA = r - q7 + q8 + -18
	iB = Fn54524(m, cI+8, q3)
	a = m.M
	if u(iA) < u(iB) {
		goto cI
	}
	q9 = Fn54525(m, cI+8, c+4388)
	a = m.M
cI:
	m.G0 = cI + 16
	if base.B2i32(u(iB) <= u(iA)) == 0 {
		a7 = z
		a8 = N
		a9 = R
		ba = e
		bb = C
		bc = s
		bd = E
		be = K
		bf = S
		bg = c
		bh = G
		bi = T
		bj = W
		bk = O
		bl = P
		bm = A
		bn = F
		bo = Q
		bp = L
		bq = r
		goto c
	}
	jm = ix
	ff = iy
cJ:
	if dA == 0 {
		c7 = ff
		goto F
	}
	uH = *I(p.Add(a, v(u(c))+v(k[4])))
	fg = jm
	cv = uH
	dH = ff
cK:
	jn = *I(p.Add(a, v(u(bw))+28))
	*I(p.Add(a, v(u(c))+v(k[5]))) = jn
	fh = *I(p.Add(a, v(u(bw))+36))
	if u(fg) < u(fh) {
		goto cL
	}
	jo = fh
cM:
	if fh == -1 {
		goto cN
	}
	bz = jo
cO:
	*I(p.Add(a, v(u(c))+v(k[6]))) = bz
	jp = 0
	uI = *I(p.Add(a, k[3]))
	if u(aG-cv+uI) < 15 {
		ab = z
		aL = N
		ad = R
		aO = e
		aP = C
		aQ = s
		aC = jp
		aR = E
		aS = K
		aM = S
		f = c
		aD = G
		ah = T
		aN = W
		aT = O
		aU = P
		aV = A
		aW = F
		aX = Q
		aY = L
		aZ = r
		goto b
	}
	if eD == 0 {
		goto cP
	}
	jq = bw + 28
	uJ = 0
	uK = m.G0
	cN = uK - 16
	m.G0 = cN
	uL = *I(p.Add(a, base.MemoryEA(m, v(u(jq)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cN)), 12, 4))) = uL
	uM = *I(p.Add(a, u(jq)))
	*I(p.Add(a, v(u(cN))+8)) = uM
	uN = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[4]))), 0, 4)))
	uO = *I(p.Add(a, k[3]))
	jr = r - uN + uO + -18
	js = Fn54524(m, cN+8, uJ)
	a = m.M
	if u(jr) < u(js) {
		goto cQ
	}
	uP = Fn54525(m, cN+8, c+4388)
	a = m.M
cQ:
	m.G0 = cN + 16
	if u(js) <= u(jr) {
		c7 = dH
		goto F
	}
	ab = z
	aL = N
	ad = R
	aO = e
	aP = C
	aQ = s
	aC = jp
	aR = E
	aS = K
	aM = S
	f = c
	aD = G
	ah = T
	aN = W
	aT = O
	aU = P
	aV = A
	aW = F
	aX = Q
	aY = L
	aZ = r
	goto b
bO:
	n0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+hd&1)), 0, 1))))
	he = i(u(n0&32) >> 5)
	if he != 0 {
		goto cR
	}
	hf = 12
cS:
	hg = hf
	hh = he
	goto bP
cR:
	hf = 13
	goto cS
bQ:
	oa = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(oa)
	ck = j(v(n) >> 32)
	if 549755813887 < v(n) {
		goto cT
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 1, 1))) = b(ck)
	bN = 2
o:
	aH = x + bN
	bu = base.I32_wrap_i64(n)
	if 127 < u(bu) {
		goto cU
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))) = b(n)
	bW = 1
p:
	bO = bW + bN
	goto h
bR:
	if !(16383 < v(n)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(x)), 1, 1))) = b(n)
		n3 = i(u(base.I32_wrap_i64(n))>>8) | 128
		*B(p.Add(a, u(x))) = b(n3)
		bO = 2
		goto h
	}
	if !(2097151 < v(n)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(x)), 2, 1))) = b(n)
		zz = j(v(n) >> 8)
		*B(p.Add(a, v(u(x))+1)) = b(zz)
		n4 = i(u(base.I32_wrap_i64(n))>>16) | 192
		*B(p.Add(a, u(x))) = b(n4)
		bO = 3
		goto h
	}
	if !(268435455 < v(n)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(x)), 3, 1))) = b(n)
		zA = j(v(n) >> 8)
		*B(p.Add(a, v(u(x))+2)) = b(zA)
		zB = j(v(n) >> 16)
		*B(p.Add(a, v(u(x))+1)) = b(zB)
		n5 = i(u(base.I32_wrap_i64(n))>>24) | 224
		*B(p.Add(a, u(x))) = b(n5)
		bO = 4
		goto h
	}
	if !(v(n) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(x)), 1, 1))) = b(n)
		n6 = i(u(base.I32_wrap_i64(n))>>8) & 251
		*B(p.Add(a, u(x))) = b(n6)
		bO = 2
		goto h
	}
	if !(v(n) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(x)), 2, 1))) = b(n)
		zC = j(v(n) >> 8)
		*B(p.Add(a, v(u(x))+1)) = b(zC)
		n7 = i(u(base.I32_wrap_i64(n))>>16) & 253
		*B(p.Add(a, u(x))) = b(n7)
		bO = 3
		goto h
	}
	if !(v(n) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(x)), 3, 1))) = b(n)
		n8 = 254
		*B(p.Add(a, u(x))) = b(n8)
		zD = j(v(n) >> 8)
		*B(p.Add(a, v(u(x))+2)) = b(zD)
		zE = j(v(n) >> 16)
		*B(p.Add(a, v(u(x))+1)) = b(zE)
		bO = 4
		goto h
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 1))) = b(n)
	n9 = 240
	*B(p.Add(a, u(x))) = b(n9)
	zF = j(v(n) >> 8)
	*B(p.Add(a, v(u(x))+3)) = b(zF)
	zG = j(v(n) >> 16)
	*B(p.Add(a, v(u(x))+2)) = b(zG)
	zH = j(v(n) >> 24)
	*B(p.Add(a, v(u(x))+1)) = b(zH)
	bO = 5
	goto h
cT:
	if !(70368744177663 < v(n)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(x)), 2, 1))) = b(ck)
		ob = base.I32_wrap_i64(j(v(n)>>40)) | 128
		*B(p.Add(a, v(u(x))+1)) = b(ob)
		bN = 3
		goto o
	}
	if !(9007199254740991 < v(n)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(x)), 3, 1))) = b(ck)
		zI = j(v(n) >> 40)
		*B(p.Add(a, v(u(x))+2)) = b(zI)
		oc = base.I32_wrap_i64(j(v(n)>>48)) | 192
		*B(p.Add(a, v(u(x))+1)) = b(oc)
		bN = 4
		goto o
	}
	if !(1152921504606846975 < v(n)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 1))) = b(ck)
		zJ = j(v(n) >> 40)
		*B(p.Add(a, v(u(x))+3)) = b(zJ)
		zK = j(v(n) >> 48)
		*B(p.Add(a, v(u(x))+2)) = b(zK)
		od = base.I32_wrap_i64(j(v(n)>>56)) | 224
		*B(p.Add(a, v(u(x))+1)) = b(od)
		bN = 5
		goto o
	}
	if !(v(n) < 18446739675663040512) {
		*B(p.Add(a, base.MemoryEA(m, v(u(x)), 2, 1))) = b(ck)
		oe = base.I32_wrap_i64(j(v(n)>>40)) & 251
		*B(p.Add(a, v(u(x))+1)) = b(oe)
		bN = 3
		goto o
	}
	if !(v(n) < 18446181123756130304) {
		*B(p.Add(a, base.MemoryEA(m, v(u(x)), 3, 1))) = b(ck)
		zL = j(v(n) >> 40)
		*B(p.Add(a, v(u(x))+2)) = b(zL)
		of = base.I32_wrap_i64(j(v(n)>>48)) & 253
		*B(p.Add(a, v(u(x))+1)) = b(of)
		bN = 4
		goto o
	}
	if !(v(n) < 18374686479671623680) {
		*B(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 1))) = b(ck)
		og = 254
		*B(p.Add(a, v(u(x))+1)) = b(og)
		zM = j(v(n) >> 40)
		*B(p.Add(a, v(u(x))+3)) = b(zM)
		zN = j(v(n) >> 48)
		*B(p.Add(a, v(u(x))+2)) = b(zN)
		bN = 5
		goto o
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 5, 1))) = b(ck)
	oh = 240
	*B(p.Add(a, v(u(x))+1)) = b(oh)
	zO = j(v(n) >> 40)
	*B(p.Add(a, v(u(x))+4)) = b(zO)
	zP = j(v(n) >> 48)
	*B(p.Add(a, v(u(x))+3)) = b(zP)
	zQ = j(v(n) >> 56)
	*B(p.Add(a, v(u(x))+2)) = b(zQ)
	bN = 6
	goto o
cU:
	if !(16383 < u(bu)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 1, 1))) = b(n)
		oi = i(u(bu)>>8) | 128
		*B(p.Add(a, u(aH))) = b(oi)
		bW = 2
		goto p
	}
	if !(2097151 < u(bu)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 2, 1))) = b(n)
		zR = j(v(n) >> 8)
		*B(p.Add(a, v(u(aH))+1)) = b(zR)
		oj = i(u(bu)>>16) | 192
		*B(p.Add(a, u(aH))) = b(oj)
		bW = 3
		goto p
	}
	if !(268435455 < u(bu)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 3, 1))) = b(n)
		zS = j(v(n) >> 8)
		*B(p.Add(a, v(u(aH))+2)) = b(zS)
		zT = j(v(n) >> 16)
		*B(p.Add(a, v(u(aH))+1)) = b(zT)
		ok = i(u(bu)>>24) | 224
		*B(p.Add(a, u(aH))) = b(ok)
		bW = 4
		goto p
	}
	if !(u(bu) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 1, 1))) = b(n)
		ol = i(u(bu)>>8) & 251
		*B(p.Add(a, u(aH))) = b(ol)
		bW = 2
		goto p
	}
	if !(u(bu) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 2, 1))) = b(n)
		zU = j(v(n) >> 8)
		*B(p.Add(a, v(u(aH))+1)) = b(zU)
		om = i(u(bu)>>16) & 253
		*B(p.Add(a, u(aH))) = b(om)
		bW = 3
		goto p
	}
	if !(u(bu) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 3, 1))) = b(n)
		on = 254
		*B(p.Add(a, u(aH))) = b(on)
		zV = j(v(n) >> 8)
		*B(p.Add(a, v(u(aH))+2)) = b(zV)
		zW = j(v(n) >> 16)
		*B(p.Add(a, v(u(aH))+1)) = b(zW)
		bW = 4
		goto p
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 1))) = b(n)
	oo = 240
	*B(p.Add(a, u(aH))) = b(oo)
	zX = j(v(n) >> 8)
	*B(p.Add(a, v(u(aH))+3)) = b(zX)
	zY = j(v(n) >> 16)
	*B(p.Add(a, v(u(aH))+2)) = b(zY)
	zZ = j(v(n) >> 24)
	*B(p.Add(a, v(u(aH))+1)) = b(zZ)
	bW = 5
	goto p
bS:
	ow = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(ow)
	cl = j(v(o) >> 32)
	if 549755813887 < v(o) {
		goto cV
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 1, 1))) = b(cl)
	bP = 2
q:
	aI = y + bP
	bv = base.I32_wrap_i64(o)
	if 127 < u(bv) {
		goto cW
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 1))) = b(o)
	bX = 1
r:
	bQ = bX + bP
	goto i
bT:
	if !(16383 < v(o)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(y)), 1, 1))) = b(o)
		op = i(u(base.I32_wrap_i64(o))>>8) | 128
		*B(p.Add(a, u(y))) = b(op)
		bQ = 2
		goto i
	}
	if !(2097151 < v(o)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(y)), 2, 1))) = b(o)
		z0 = j(v(o) >> 8)
		*B(p.Add(a, v(u(y))+1)) = b(z0)
		oq = i(u(base.I32_wrap_i64(o))>>16) | 192
		*B(p.Add(a, u(y))) = b(oq)
		bQ = 3
		goto i
	}
	if !(268435455 < v(o)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(y)), 3, 1))) = b(o)
		z1 = j(v(o) >> 8)
		*B(p.Add(a, v(u(y))+2)) = b(z1)
		z2 = j(v(o) >> 16)
		*B(p.Add(a, v(u(y))+1)) = b(z2)
		or = i(u(base.I32_wrap_i64(o))>>24) | 224
		*B(p.Add(a, u(y))) = b(or)
		bQ = 4
		goto i
	}
	if !(v(o) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(y)), 1, 1))) = b(o)
		os = i(u(base.I32_wrap_i64(o))>>8) & 251
		*B(p.Add(a, u(y))) = b(os)
		bQ = 2
		goto i
	}
	if !(v(o) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(y)), 2, 1))) = b(o)
		z3 = j(v(o) >> 8)
		*B(p.Add(a, v(u(y))+1)) = b(z3)
		ot = i(u(base.I32_wrap_i64(o))>>16) & 253
		*B(p.Add(a, u(y))) = b(ot)
		bQ = 3
		goto i
	}
	if !(v(o) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(y)), 3, 1))) = b(o)
		ou = 254
		*B(p.Add(a, u(y))) = b(ou)
		z4 = j(v(o) >> 8)
		*B(p.Add(a, v(u(y))+2)) = b(z4)
		z5 = j(v(o) >> 16)
		*B(p.Add(a, v(u(y))+1)) = b(z5)
		bQ = 4
		goto i
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 1))) = b(o)
	ov = 240
	*B(p.Add(a, u(y))) = b(ov)
	z6 = j(v(o) >> 8)
	*B(p.Add(a, v(u(y))+3)) = b(z6)
	z7 = j(v(o) >> 16)
	*B(p.Add(a, v(u(y))+2)) = b(z7)
	z8 = j(v(o) >> 24)
	*B(p.Add(a, v(u(y))+1)) = b(z8)
	bQ = 5
	goto i
cV:
	if !(70368744177663 < v(o)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(y)), 2, 1))) = b(cl)
		ox = base.I32_wrap_i64(j(v(o)>>40)) | 128
		*B(p.Add(a, v(u(y))+1)) = b(ox)
		bP = 3
		goto q
	}
	if !(9007199254740991 < v(o)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(y)), 3, 1))) = b(cl)
		z9 = j(v(o) >> 40)
		*B(p.Add(a, v(u(y))+2)) = b(z9)
		oy = base.I32_wrap_i64(j(v(o)>>48)) | 192
		*B(p.Add(a, v(u(y))+1)) = b(oy)
		bP = 4
		goto q
	}
	if !(1152921504606846975 < v(o)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 1))) = b(cl)
		Aa = j(v(o) >> 40)
		*B(p.Add(a, v(u(y))+3)) = b(Aa)
		Ab = j(v(o) >> 48)
		*B(p.Add(a, v(u(y))+2)) = b(Ab)
		oz = base.I32_wrap_i64(j(v(o)>>56)) | 224
		*B(p.Add(a, v(u(y))+1)) = b(oz)
		bP = 5
		goto q
	}
	if !(v(o) < 18446739675663040512) {
		*B(p.Add(a, base.MemoryEA(m, v(u(y)), 2, 1))) = b(cl)
		oA = base.I32_wrap_i64(j(v(o)>>40)) & 251
		*B(p.Add(a, v(u(y))+1)) = b(oA)
		bP = 3
		goto q
	}
	if !(v(o) < 18446181123756130304) {
		*B(p.Add(a, base.MemoryEA(m, v(u(y)), 3, 1))) = b(cl)
		Ac = j(v(o) >> 40)
		*B(p.Add(a, v(u(y))+2)) = b(Ac)
		oB = base.I32_wrap_i64(j(v(o)>>48)) & 253
		*B(p.Add(a, v(u(y))+1)) = b(oB)
		bP = 4
		goto q
	}
	if !(v(o) < 18374686479671623680) {
		*B(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 1))) = b(cl)
		oC = 254
		*B(p.Add(a, v(u(y))+1)) = b(oC)
		Ad = j(v(o) >> 40)
		*B(p.Add(a, v(u(y))+3)) = b(Ad)
		Ae = j(v(o) >> 48)
		*B(p.Add(a, v(u(y))+2)) = b(Ae)
		bP = 5
		goto q
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 5, 1))) = b(cl)
	oD = 240
	*B(p.Add(a, v(u(y))+1)) = b(oD)
	Af = j(v(o) >> 40)
	*B(p.Add(a, v(u(y))+4)) = b(Af)
	Ag = j(v(o) >> 48)
	*B(p.Add(a, v(u(y))+3)) = b(Ag)
	Ah = j(v(o) >> 56)
	*B(p.Add(a, v(u(y))+2)) = b(Ah)
	bP = 6
	goto q
cW:
	if !(16383 < u(bv)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 1, 1))) = b(o)
		oE = i(u(bv)>>8) | 128
		*B(p.Add(a, u(aI))) = b(oE)
		bX = 2
		goto r
	}
	if !(2097151 < u(bv)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 2, 1))) = b(o)
		Ai = j(v(o) >> 8)
		*B(p.Add(a, v(u(aI))+1)) = b(Ai)
		oF = i(u(bv)>>16) | 192
		*B(p.Add(a, u(aI))) = b(oF)
		bX = 3
		goto r
	}
	if !(268435455 < u(bv)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 3, 1))) = b(o)
		Aj = j(v(o) >> 8)
		*B(p.Add(a, v(u(aI))+2)) = b(Aj)
		Ak = j(v(o) >> 16)
		*B(p.Add(a, v(u(aI))+1)) = b(Ak)
		oG = i(u(bv)>>24) | 224
		*B(p.Add(a, u(aI))) = b(oG)
		bX = 4
		goto r
	}
	if !(u(bv) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 1, 1))) = b(o)
		oH = i(u(bv)>>8) & 251
		*B(p.Add(a, u(aI))) = b(oH)
		bX = 2
		goto r
	}
	if !(u(bv) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 2, 1))) = b(o)
		Al = j(v(o) >> 8)
		*B(p.Add(a, v(u(aI))+1)) = b(Al)
		oI = i(u(bv)>>16) & 253
		*B(p.Add(a, u(aI))) = b(oI)
		bX = 3
		goto r
	}
	if !(u(bv) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 3, 1))) = b(o)
		oJ = 254
		*B(p.Add(a, u(aI))) = b(oJ)
		Am = j(v(o) >> 8)
		*B(p.Add(a, v(u(aI))+2)) = b(Am)
		An = j(v(o) >> 16)
		*B(p.Add(a, v(u(aI))+1)) = b(An)
		bX = 4
		goto r
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 1))) = b(o)
	oK = 240
	*B(p.Add(a, u(aI))) = b(oK)
	Ao = j(v(o) >> 8)
	*B(p.Add(a, v(u(aI))+3)) = b(Ao)
	Ap = j(v(o) >> 16)
	*B(p.Add(a, v(u(aI))+2)) = b(Ap)
	Aq = j(v(o) >> 24)
	*B(p.Add(a, v(u(aI))+1)) = b(Aq)
	bX = 5
	goto r
bU:
	ei = -2
	goto bV
S:
	em = el
	goto bY
bW:
	hn = 0
	oW = Fn54283(m, e, hj+hi+ei, hn, hn)
	a = m.M
	el = oW
	goto S
aq:
	hm = ek + 1
	if hl != hm {
		dm = dm + 12
		ek = hm
		goto bX
	}
	el = hk
	goto S
b1:
	if !(63 < u(dn&255)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(cq)), 2, 1))) = b(gj)
		oY = dn | 128
		*B(p.Add(a, v(u(cq))+1)) = b(oY)
		eo = 2
		goto ar
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(cq)), 3, 1))) = b(gj)
	*B(p.Add(a, v(u(cq))+2)) = b(dn)
	oZ = 192
	*B(p.Add(a, v(u(cq))+1)) = b(oZ)
	eo = 3
	goto ar
b7:
	o9 = *I(p.Add(a, base.MemoryEA(m, v(u(F+dp<<2)), 0, 4)))
	et = o9 & 268435455
	goto b8
b2:
	eq = -2
	goto b3
T:
	dp = es
	goto b6
b4:
	hA = 0
	o8 = Fn54283(m, e, hv+2+eq, hA, hA)
	a = m.M
	es = o8
	goto T
as:
	hz = er + 1
	if hx != hz {
		do = do + 12
		er = hz
		goto b5
	}
	es = hw
	goto T
b9:
	if dq&536870912 != 0 {
		dr = -2
		goto U
	}
	if dq&268435456 != 0 {
		dr = -5
		goto U
	}
	dr = dq&268435455 - et
	goto U
ca:
	if !(16383 < v(lh)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(br)), 5, 1))) = b(cZ)
		pe = ds | 128
		*B(p.Add(a, v(u(br))+4)) = b(pe)
		du = 2
		goto V
	}
	if !(31 < u(dt&255)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(br)), 6, 1))) = b(cZ)
		*B(p.Add(a, v(u(br))+5)) = b(ds)
		pf = dt | 192
		*B(p.Add(a, v(u(br))+4)) = b(pf)
		du = 3
		goto V
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(br)), 7, 1))) = b(cZ)
	*B(p.Add(a, v(u(br))+6)) = b(ds)
	*B(p.Add(a, v(u(br))+5)) = b(dt)
	pg = 224
	*B(p.Add(a, v(u(br))+4)) = b(pg)
	du = 4
	goto V
ce:
	hF = i(u(hE) >> 16)
	goto cf
cg:
	pm = *I(p.Add(a, base.MemoryEA(m, v(u(F+dv<<2)), 0, 4)))
	ex = pm & 268435455
	goto ch
ci:
	if dw&536870912 != 0 {
		X = -2
		goto W
	}
	if dw&268435456 != 0 {
		X = -5
		goto W
	}
	X = dw&268435455 - ex
	goto W
cX:
	*B(p.Add(a, base.MemoryEA(m, v(u(au)), 1, 1))) = b(X)
	pF = i(u(X)>>8) & 251
	*B(p.Add(a, u(au))) = b(pF)
	pG = *I(p.Add(a, v(u(c))+v(k[4])))
	ey = pG + 2
	*I(p.Add(a, v(u(c))+v(k[4]))) = ey
	if X == -1 {
		ez = ey
		goto cm
	}
	dx = ey
	goto ck
cj:
	if !(16383 < u(X)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(au)), 1, 1))) = b(X)
		pp = i(u(X)>>8) | 128
		*B(p.Add(a, u(au))) = b(pp)
		cr = 2
		goto E
	}
	if !(2097151 < u(X)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(au)), 2, 1))) = b(X)
		pq = i(u(X) >> 8)
		*B(p.Add(a, v(u(au))+1)) = b(pq)
		pr = i(u(X)>>16) | 192
		*B(p.Add(a, u(au))) = b(pr)
		cr = 3
		goto E
	}
	if !(268435455 < u(X)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(au)), 3, 1))) = b(X)
		ps = i(u(X) >> 8)
		*B(p.Add(a, v(u(au))+2)) = b(ps)
		pt = i(u(X) >> 16)
		*B(p.Add(a, v(u(au))+1)) = b(pt)
		pu = i(u(X)>>24) | 224
		*B(p.Add(a, u(au))) = b(pu)
		cr = 4
		goto E
	}
	if 4294966271 < u(X) {
		goto cX
	}
	if !(u(X) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(au)), 2, 1))) = b(X)
		pv = i(u(X) >> 8)
		*B(p.Add(a, v(u(au))+1)) = b(pv)
		pw = i(u(X)>>16) & 253
		*B(p.Add(a, u(au))) = b(pw)
		cr = 3
		goto E
	}
	if !(u(X) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(au)), 3, 1))) = b(X)
		px = 254
		*B(p.Add(a, u(au))) = b(px)
		py = i(u(X) >> 8)
		*B(p.Add(a, v(u(au))+2)) = b(py)
		pz = i(u(X) >> 16)
		*B(p.Add(a, v(u(au))+1)) = b(pz)
		cr = 4
		goto E
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 1))) = b(X)
	pA = 240
	*B(p.Add(a, u(au))) = b(pA)
	pB = i(u(X) >> 8)
	*B(p.Add(a, v(u(au))+3)) = b(pB)
	pC = i(u(X) >> 16)
	*B(p.Add(a, v(u(au))+2)) = b(pC)
	pD = i(u(X) >> 24)
	*B(p.Add(a, v(u(au))+1)) = b(pD)
	cr = 5
	goto E
cn:
	hL = 396
	goto co
ax:
	if u(kO+aG-dU) < 2 {
		a7 = fT
		a8 = fU
		a9 = fV
		ba = fW
		bb = fX
		bc = fY
		bd = fZ
		be = f0
		bf = f1
		bg = cx
		bh = f2
		bi = f3
		bj = f4
		bk = f5
		bl = f6
		bm = f7
		bn = f8
		bo = f9
		bp = ga
		bq = cy
		goto c
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(dU)), 1, 1))) = b(hc)
	*B(p.Add(a, u(dU))) = b(hb)
	xi = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 4388, 4)))
	kP = xi + 2
	*I(p.Add(a, v(u(cx))+v(k[4]))) = kP
	dV = kP - cy
	*B(p.Add(a, v(u(bM))+1)) = b(dV)
	kQ = i(u(dV) >> 8)
	*B(p.Add(a, u(bM))) = b(kQ)
	*B(p.Add(a, base.MemoryEA(m, v(u(cy)), 43, 1))) = b(dV)
	*B(p.Add(a, v(u(cy))+42)) = b(kQ)
	Fn58758(m, cy, gb, dV, cx+88)
	a = m.M
	xj = m.ExcPending
	if xj != 0 {
		Y = cx
		goto a
	}
	ab = fT
	aL = fU
	ad = fV
	aO = fW
	aP = fX
	aQ = fY
	aC = gb
	aR = fZ
	aS = f0
	aM = f1
	f = cx
	aD = f2
	ah = f3
	aN = f4
	aT = f5
	aU = f6
	aV = f7
	aW = f8
	aX = f9
	aY = ga
	aZ = cy
	goto b
at:
	uZ = *I(p.Add(a, base.MemoryEA(m, v(u(hM)), 8, 4)))
	u0 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(uZ)), 12, 1))) = b(u0)
	if u(jx+aG-c8) < 5 {
		a7 = z
		a8 = N
		a9 = R
		ba = e
		bb = C
		bc = s
		bd = E
		be = K
		bf = S
		bg = c
		bh = G
		bi = T
		bj = W
		bk = O
		bl = P
		bm = A
		bn = F
		bo = Q
		bp = L
		bq = r
		goto c
	}
	fk = c8 + 2
	*I(p.Add(a, v(u(c))+v(k[4]))) = fk
	u1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(a4)), 53, 2))))
	if u1&4092 == 0 {
		kh = fk
		goto ay
	}
	ac = fk
	dI = 0
cY:
	u2 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 64, 4)))
	jy = u2 + dI*24
	u3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(jy)), 13, 1))))
	if u3&4 == 0 {
		dR = ac
		goto Z
	}
	u4 = *I(p.Add(a, k[3]))
	if u(aG-ac+u4) < 20 {
		a7 = z
		a8 = N
		a9 = R
		ba = e
		bb = C
		bc = s
		bd = E
		be = K
		bf = S
		bg = c
		bh = G
		bi = T
		bj = W
		bk = O
		bl = P
		bm = A
		bn = F
		bo = Q
		bp = L
		bq = r
		goto c
	}
	u5 = *I(p.Add(a, v(u(e))+20))
	u6 = *I(p.Add(a, base.MemoryEA(m, v(u(u5)), 64, 4)))
	jz = u6 + dI*24
	u7 = i(*B(p.Add(a, v(u(e))+32)))
	if u7&64 == 0 {
		goto cZ
	}
	jA = -1
	u8 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	jB = u8 & 1023
	if jB == 0 {
		dL = jA
		goto N
	}
	u9 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	dJ = u9
	fl = 0
c0:
	va = i(*H(p.Add(a, base.MemoryEA(m, v(u(dJ+8)), 0, 2))))
	if va&4095 != 0 {
		goto az
	}
	vb = *I(p.Add(a, base.MemoryEA(m, v(u(dJ)), 0, 4)))
	if vb != jz {
		goto az
	}
	Z = fl
aA:
	vh = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 47, 1))))
	if vh&4 == 0 {
		goto c1
	}
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(jy)), 16, 4)))
	fn = c9 & 32767
	if 127 < u(fn) {
		goto c2
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))) = b(c9)
	bD = 1
d:
	vB = *I(p.Add(a, v(u(c))+v(k[4])))
	*I(p.Add(a, v(u(c))+v(k[4]))) = vB + bD
	vC = *I(p.Add(a, v(u(e))+44))
	fo = vC & 67108864
	if fo == 0 {
		cO = Z
		goto c3
	}
	vD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	jH = vD + Z*12
	vE = *I(p.Add(a, base.MemoryEA(m, v(u(jH)), 0, 4)))
	jI = *I(p.Add(a, base.MemoryEA(m, v(u(vE)), 16, 4)))
	vF = i(*H(p.Add(a, base.MemoryEA(m, v(u(jH)), 8, 2))))
	if vF&4095 != 0 {
		goto c4
	}
	jJ = jI & 32767
c5:
	cO = jJ
c3:
	if cO != 0 {
		goto c6
	}
	fp = 0
c7:
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(A+cO<<2)), 0, 4)))
	if -1 < dM {
		goto c8
	}
	jK = -1
	*I(p.Add(a, v(u(c))+v(k[6]))) = jK
	jO = jK
c9:
	aa = jO
	dN = E + fp
aB:
	*I(p.Add(a, v(u(c))+v(k[5]))) = dN
	if fo == 0 {
		fu = Z
		goto da
	}
	vN = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	jP = vN + Z*12
	vO = *I(p.Add(a, base.MemoryEA(m, v(u(jP)), 0, 4)))
	jQ = *I(p.Add(a, base.MemoryEA(m, v(u(vO)), 16, 4)))
	vP = i(*H(p.Add(a, base.MemoryEA(m, v(u(jP)), 8, 2))))
	if vP&4095 != 0 {
		goto db
	}
	jR = jQ & 32767
dc:
	fu = jR
da:
	*I(p.Add(a, v(u(c))+1228)) = 156
	*I(p.Add(a, v(u(c))+1224)) = 340804
	AQ = *J(p.Add(a, v(u(c))+1224))
	*J(p.Add(a, v(u(c))+32)) = AQ
	Fn57954(m, e, K, fu, c+32)
	a = m.M
	vQ = m.ExcPending
	if vQ != 0 {
		Y = c
		goto a
	}
	vR = *I(p.Add(a, base.MemoryEA(m, v(u(A+fu<<2)), 0, 4)))
	if vR&1073741824 == 0 {
		goto dd
	}
	vS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(vS+Z*12)), 0, 4)))
	vT = i(*H(p.Add(a, base.MemoryEA(m, v(u(fv)), 12, 2))))
	vU = i(*B(p.Add(a, base.MemoryEA(m, v(u(fv+14)), 0, 1))))
	fw = vT | vU<<16
	jS = 0
	dO = *I(p.Add(a, v(u(a4))+48))
	if dO&32 == jS {
		jU = jS
		goto aC
	}
	jT = i(u(fw)>>11) & 4095
	if jT != 0 {
		goto de
	}
	fx = 3072
df:
	if u(fx) < 3092 {
		jU = fx
		goto aC
	}
	Fn58989(m, 356851, 518033, 1551)
	a = m.M
	vV = m.ExcPending
	if vV != 0 {
		Y = c
		goto a
	}
	goto ad
X:
	ag = dy
	goto cr
cs:
	if !(16383 < u(ag)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 1, 1))) = b(ag)
		pU = i(u(ag)>>8) | 128
		*B(p.Add(a, u(aq))) = b(pU)
		bZ = 2
		goto n
	}
	if !(2097151 < u(ag)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 2, 1))) = b(ag)
		pV = i(u(ag) >> 8)
		*B(p.Add(a, v(u(aq))+1)) = b(pV)
		pW = i(u(ag)>>16) | 192
		*B(p.Add(a, u(aq))) = b(pW)
		bZ = 3
		goto n
	}
	if !(268435455 < u(ag)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 3, 1))) = b(ag)
		pX = i(u(ag) >> 8)
		*B(p.Add(a, v(u(aq))+2)) = b(pX)
		pY = i(u(ag) >> 16)
		*B(p.Add(a, v(u(aq))+1)) = b(pY)
		pZ = i(u(ag)>>24) | 224
		*B(p.Add(a, u(aq))) = b(pZ)
		bZ = 4
		goto n
	}
	if !(u(ag) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 1, 1))) = b(ag)
		p0 = i(u(ag)>>8) & 251
		*B(p.Add(a, u(aq))) = b(p0)
		bZ = 2
		goto n
	}
	if !(u(ag) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 2, 1))) = b(ag)
		p1 = i(u(ag) >> 8)
		*B(p.Add(a, v(u(aq))+1)) = b(p1)
		p2 = i(u(ag)>>16) & 253
		*B(p.Add(a, u(aq))) = b(p2)
		bZ = 3
		goto n
	}
	if !(u(ag) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 3, 1))) = b(ag)
		p3 = 254
		*B(p.Add(a, u(aq))) = b(p3)
		p4 = i(u(ag) >> 8)
		*B(p.Add(a, v(u(aq))+2)) = b(p4)
		p5 = i(u(ag) >> 16)
		*B(p.Add(a, v(u(aq))+1)) = b(p5)
		bZ = 4
		goto n
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 1))) = b(ag)
	p6 = 240
	*B(p.Add(a, u(aq))) = b(p6)
	p7 = i(u(ag) >> 8)
	*B(p.Add(a, v(u(aq))+3)) = b(p7)
	p8 = i(u(ag) >> 16)
	*B(p.Add(a, v(u(aq))+2)) = b(p8)
	p9 = i(u(ag) >> 24)
	*B(p.Add(a, v(u(aq))+1)) = b(p9)
	bZ = 5
	goto n
au:
	jw = *I(p.Add(a, k[3]))
	if P != 0 {
		fT = z
		fU = N
		fV = R
		fW = e
		fX = C
		fY = s
		fZ = E
		f0 = K
		f1 = S
		cx = c
		kO = jw
		dU = fj
		f2 = G
		f3 = T
		f4 = W
		f5 = O
		f6 = P
		f7 = A
		f8 = F
		f9 = Q
		ga = L
		cy = r
		gb = eg
		goto ax
	}
	jx = jw
	c8 = fj
	goto at
dg:
	uY = *I(p.Add(a, v(u(c))+v(k[4])))
	fj = uY
	goto au
F:
	jv = eC + 1
	uX = *I(p.Add(a, v(u(s))+24))
	if u(jv) < u(uX) {
		eC = jv
		cF = c7
		goto ct
	}
	goto dg
G:
	*I(p.Add(a, v(u(c))+v(k[4]))) = c5
	c7 = c6
	goto F
aD:
	if ct == -1 {
		jm = eW
		ff = cu
		goto cJ
	}
	iD = 0
	rr = *I(p.Add(a, k[3]))
	if u(aG-eX+rr) < u(ct) {
		ab = z
		aL = N
		ad = R
		aO = e
		aP = C
		aQ = s
		aC = iD
		aR = E
		aS = K
		aM = S
		f = c
		aD = G
		ah = T
		aN = W
		aT = O
		aU = P
		aV = A
		aW = F
		aX = Q
		aY = L
		aZ = r
		goto b
	}
	iE = *I(p.Add(a, v(u(c))+v(k[5])))
	if ct == 0 {
		goto dh
	}
	base.MemoryCopy(m, eX, iE, ct)
dh:
	rs = *I(p.Add(a, v(u(c))+v(k[4])))
	iF = rs + ct
	*I(p.Add(a, v(u(c))+v(k[4]))) = iF
	if dA != 0 {
		fg = eW
		cv = iF
		dH = cu
		goto cK
	}
	rt = i(*B(p.Add(a, v(u(e))+47)))
	if rt&4 == 0 {
		eY = eV
		goto di
	}
	ru = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	iG = ru + eV*12
	rv = *I(p.Add(a, base.MemoryEA(m, v(u(iG)), 0, 4)))
	iH = *I(p.Add(a, base.MemoryEA(m, v(u(rv)), 16, 4)))
	rw = i(*H(p.Add(a, base.MemoryEA(m, v(u(iG)), 8, 2))))
	if rw&4095 != 0 {
		goto dj
	}
	iI = iH & 32767
dk:
	eY = iI
di:
	*I(p.Add(a, v(u(c))+1252)) = 156
	*I(p.Add(a, v(u(c))+1248)) = 340804
	Av = *J(p.Add(a, v(u(c))+1248))
	*J(p.Add(a, v(u(c))+40)) = Av
	Fn57954(m, e, K, eY, c+40)
	a = m.M
	rx = m.ExcPending
	if rx != 0 {
		Y = c
		goto a
	}
	ry = *I(p.Add(a, base.MemoryEA(m, v(u(A+eY<<2)), 0, 4)))
	if ry&1073741824 == 0 {
		c7 = cu
		goto F
	}
	c2 = *I(p.Add(a, v(u(c))+v(k[4])))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4412, 4))) = iE + ct + -20
	rz = *I(p.Add(a, k[3]))
	if u(aG-c2+rz) <= 5 {
		ab = z
		aL = N
		ad = R
		aO = e
		aP = C
		aQ = s
		aC = iD
		aR = E
		aS = K
		aM = S
		f = c
		aD = G
		ah = T
		aN = W
		aT = O
		aU = P
		aV = A
		aW = F
		aX = Q
		aY = L
		aZ = r
		goto b
	}
	rA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c2)), 0, 1))) = b(rA)
	rB = i(*H(p.Add(a, u(bw))))
	rC = *I(p.Add(a, v(u(s))+28))
	c3 = rC
dl:
	rD = i(*B(p.Add(a, base.MemoryEA(m, v(u(c3+41)), 0, 1))))
	if rD&32 != 0 {
		goto dm
	}
	rE = i(*H(p.Add(a, base.MemoryEA(m, v(u(c3)), 0, 2))))
	if rE == rB {
		goto dn
	}
dm:
	c3 = c3 + 96
	goto dl
cG:
	aJ = *I(p.Add(a, v(u(c))+v(k[4])))
	if 127 < u(ae) {
		goto do
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))) = b(ae)
	b1 = 1
s:
	rq = *I(p.Add(a, v(u(c))+v(k[4])))
	iC = rq + b1
	*I(p.Add(a, v(u(c))+v(k[4]))) = iC
	eV = iw
	ct = ae
	eW = eU
	eX = iC
	cu = eT
	goto aD
av:
	qw = *I(p.Add(a, v(u(e))+44))
	eK = qw & 67108864
	if eK == 0 {
		cH = b0
		goto dp
	}
	qx = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	h6 = qx + b0*12
	qy = *I(p.Add(a, base.MemoryEA(m, v(u(h6)), 0, 4)))
	h7 = *I(p.Add(a, base.MemoryEA(m, v(u(qy)), 16, 4)))
	qz = i(*H(p.Add(a, base.MemoryEA(m, v(u(h6)), 8, 2))))
	if qz&4095 != 0 {
		goto dq
	}
	h8 = h7 & 32767
dr:
	cH = h8
dp:
	if cH != 0 {
		goto ds
	}
	eL = 0
dt:
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(A+cH<<2)), 0, 4)))
	if -1 < dC {
		goto du
	}
	h9 = -1
	*I(p.Add(a, v(u(c))+v(k[6]))) = h9
	id = h9
dv:
	eQ = E + eL
	dD = id
aE:
	*I(p.Add(a, v(u(c))+v(k[5]))) = eQ
	qH = 0
	qI = *I(p.Add(a, k[3]))
	if u(aG-h5+qI) < 15 {
		ab = z
		aL = N
		ad = R
		aO = e
		aP = C
		aQ = s
		aC = qH
		aR = E
		aS = K
		aM = S
		f = c
		aD = G
		ah = T
		aN = W
		aT = O
		aU = P
		aV = A
		aW = F
		aX = Q
		aY = L
		aZ = r
		goto b
	}
	if eK == 0 {
		eR = b0
		goto dw
	}
	qJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	ie = qJ + b0*12
	qK = *I(p.Add(a, base.MemoryEA(m, v(u(ie)), 0, 4)))
	ig = *I(p.Add(a, base.MemoryEA(m, v(u(qK)), 16, 4)))
	qL = i(*H(p.Add(a, base.MemoryEA(m, v(u(ie)), 8, 2))))
	if qL&4095 != 0 {
		goto dx
	}
	ih = ig & 32767
dy:
	eR = ih
dw:
	*I(p.Add(a, v(u(c))+1252)) = 156
	*I(p.Add(a, v(u(c))+1248)) = 340804
	At = *J(p.Add(a, v(u(c))+1248))
	*J(p.Add(a, v(u(c))+48)) = At
	Fn57954(m, e, K, eR, c+48)
	a = m.M
	qM = m.ExcPending
	if qM != 0 {
		Y = c
		goto a
	}
	qN = *I(p.Add(a, base.MemoryEA(m, v(u(A+eR<<2)), 0, 4)))
	if qN&1073741824 != 0 {
		goto dz
	}
	eT = cF
	iw = b0
	ae = dD
	eU = 0
	goto cF
cu:
	if hS&67108864 == 0 {
		goto dA
	}
	qh = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	qi = *I(p.Add(a, base.MemoryEA(m, v(u(qh+cs*12)), 0, 4)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(qi)), 16, 4)))
	eE = c1 & 32767
	if 127 < u(eE) {
		goto dB
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 1))) = b(c1)
	dB = 1
aa:
	qm = *I(p.Add(a, v(u(c))+v(k[4])))
	hT = qm + dB
	*I(p.Add(a, v(u(c))+v(k[4]))) = hT
	b0 = cs
	h5 = hT
	goto av
dC:
	*B(p.Add(a, base.MemoryEA(m, v(u(bC)), 2, 1))) = b(c1)
	qk = 192
	*B(p.Add(a, u(bC))) = b(qk)
	ql = i(u(eE) >> 8)
	*B(p.Add(a, v(u(bC))+1)) = b(ql)
	dB = 3
	goto aa
dA:
	if 127 < u(cs) {
		bR = cs
		goto cw
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 1))) = b(cs)
	dB = 1
	goto aa
dB:
	if 16383 < u(eE) {
		goto dC
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(bC)), 1, 1))) = b(c1)
	qj = i(u(c1)>>8) | 128
	*B(p.Add(a, u(bC))) = b(qj)
	dB = 2
	goto aa
cx:
	*B(p.Add(a, base.MemoryEA(m, v(u(bC)), 2, 1))) = b(bR)
	hU = i(u(bR)>>16) | -64
	hV = 3
	hW = i(u(bR) >> 8)
	goto cy
cz:
	h1 = h0
	goto cA
cB:
	h3 = cG
	goto cC
cD:
	eJ = -1
	goto cE
dq:
	h8 = i(u(h7) >> 16)
	goto dr
ds:
	qA = *I(p.Add(a, base.MemoryEA(m, v(u(F+cH<<2)), 0, 4)))
	eL = qA & 268435455
	goto dt
du:
	if dC&536870912 != 0 {
		goto dD
	}
	if dC&268435456 != 0 {
		goto aF
	}
	eM = dC&268435455 - eL
	*I(p.Add(a, v(u(c))+v(k[6]))) = eM
	switch eM + 5 {
	case 0:
		goto aF
	default:
		id = eM
		goto dv
	case 3:
	}
dD:
	if eK == 0 {
		ia = cH
		goto dE
	}
	qB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	qC = i(*H(p.Add(a, base.MemoryEA(m, v(u(qB+cH<<1)), 0, 2))))
	ia = qC
dE:
	qD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	qE = *I(p.Add(a, base.MemoryEA(m, v(u(qD+ia*12)), 0, 4)))
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(qE)), 0, 4)))
	if eO != 0 {
		goto dF
	}
	ib = 0
	ic = ib
	eP = ib
dG:
	*I(p.Add(a, v(u(c))+v(k[6]))) = eP
	eQ = ic
	dD = eP
	goto aE
aF:
	eN = 0
	*I(p.Add(a, v(u(c))+v(k[6]))) = eN
	eQ = eN
	dD = eN
	goto aE
dF:
	qF = *I(p.Add(a, base.MemoryEA(m, v(u(eO)), 4, 4)))
	qG = *I(p.Add(a, base.MemoryEA(m, v(u(eO)), 8, 4)))
	ic = qF
	eP = qG
	goto dG
dx:
	ih = i(u(ig) >> 16)
	goto dy
dz:
	qO = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	ii = *I(p.Add(a, base.MemoryEA(m, v(u(qO+b0*12)), 0, 4)))
	qP = i(*H(p.Add(a, base.MemoryEA(m, v(u(ii)), 12, 2))))
	qQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ii+14)), 0, 1))))
	ij = qP | qQ<<16
	ik = 0
	il = *I(p.Add(a, v(u(a4))+48))
	if il&32 == ik {
		io = ik
		goto dH
	}
	im = i(u(ij)>>11) & 4095
	if im != 0 {
		goto dI
	}
	in = 3072
dJ:
	io = in
dH:
	ip = 0
	if 767 < u(dD) {
		goto dK
	}
	iq = c + 1280
dL:
	if en&1 != 0 {
		goto dM
	}
	ir = iq
dN:
	is = i(u(il)>>1) & 15
	if is != 0 {
		goto dO
	}
	Au = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, v(u(c))+1248)) = Au
dP:
	qW = *I(p.Add(a, v(u(c))+v(k[4])))
	iv = Fn58759(m, z, e, qW, ij<<21>>31&ir, io, c+1248, c+4384, c+4380, 0)
	a = m.M
	qX = m.ExcPending
	if qX != 0 {
		Y = c
		goto a
	}
	*I(p.Add(a, v(u(c))+v(k[4]))) = iv
	qY = *I(p.Add(a, base.MemoryEA(m, v(u(hM)), 8, 4)))
	qZ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(qY)), 12, 1))) = b(qZ)
	q0 = i(*B(p.Add(a, v(u(bM))+2)))
	q1 = q0 | 128
	*B(p.Add(a, v(u(bM))+2)) = b(q1)
	if eD != 0 {
		ix = 0
		iy = cF
		goto cH
	}
	q2 = *I(p.Add(a, v(u(c))+v(k[6])))
	eV = b0
	ct = q2
	eW = 0
	eX = iv
	cu = cF
	goto aD
dI:
	in = im
	goto dJ
dK:
	iq = ip
	goto dL
dM:
	ir = ip
	goto dN
dO:
	*I(p.Add(a, v(u(c))+1248)) = i(512) << (uint(is) % 32) & 130048
	qR = 0
	qS = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	qT = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	it = (qS | qT<<16) & 131071
	if it != 0 {
		goto dQ
	}
	eS = 147456
dR:
	*H(p.Add(a, v(u(c))+1252)) = h(eS)
	qU = i(*B(p.Add(a, v(u(c))+1254)))
	iu = 16
	qV = i(u(qU<<(uint(iu)%32)&16515072|eS) >> (uint(iu) % 32))
	*B(p.Add(a, v(u(c))+1254)) = b(qV)
	goto dP
dQ:
	eS = it | 131072
	goto dR
do:
	if !(16383 < u(ae)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 1, 1))) = b(ae)
		ra = i(u(ae)>>8) | 128
		*B(p.Add(a, u(aJ))) = b(ra)
		b1 = 2
		goto s
	}
	if !(2097151 < u(ae)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 2, 1))) = b(ae)
		rb = i(u(ae) >> 8)
		*B(p.Add(a, v(u(aJ))+1)) = b(rb)
		rc = i(u(ae)>>16) | 192
		*B(p.Add(a, u(aJ))) = b(rc)
		b1 = 3
		goto s
	}
	if !(268435455 < u(ae)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 3, 1))) = b(ae)
		rd = i(u(ae) >> 8)
		*B(p.Add(a, v(u(aJ))+2)) = b(rd)
		re = i(u(ae) >> 16)
		*B(p.Add(a, v(u(aJ))+1)) = b(re)
		rf = i(u(ae)>>24) | 224
		*B(p.Add(a, u(aJ))) = b(rf)
		b1 = 4
		goto s
	}
	if !(u(ae) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 1, 1))) = b(ae)
		rg = i(u(ae)>>8) & 251
		*B(p.Add(a, u(aJ))) = b(rg)
		b1 = 2
		goto s
	}
	if !(u(ae) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 2, 1))) = b(ae)
		rh = i(u(ae) >> 8)
		*B(p.Add(a, v(u(aJ))+1)) = b(rh)
		ri = i(u(ae)>>16) & 253
		*B(p.Add(a, u(aJ))) = b(ri)
		b1 = 3
		goto s
	}
	if !(u(ae) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 3, 1))) = b(ae)
		rj = 254
		*B(p.Add(a, u(aJ))) = b(rj)
		rk = i(u(ae) >> 8)
		*B(p.Add(a, v(u(aJ))+2)) = b(rk)
		rl = i(u(ae) >> 16)
		*B(p.Add(a, v(u(aJ))+1)) = b(rl)
		b1 = 4
		goto s
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 1))) = b(ae)
	rm = 240
	*B(p.Add(a, u(aJ))) = b(rm)
	rn = i(u(ae) >> 8)
	*B(p.Add(a, v(u(aJ))+3)) = b(rn)
	ro = i(u(ae) >> 16)
	*B(p.Add(a, v(u(aJ))+2)) = b(ro)
	rp = i(u(ae) >> 24)
	*B(p.Add(a, v(u(aJ))+1)) = b(rp)
	b1 = 5
	goto s
dj:
	iI = i(u(iH) >> 16)
	goto dk
dS:
	if b2 == 0 {
		goto H
	}
	iK = i(*H(p.Add(a, u(bw))))
	b3 = 0
	iL = *I(p.Add(a, v(u(s))+20))
	if iL == b3 {
		bG = b3
		goto e
	}
	rK = Fn28193(m, iL)
	a = m.M
	if rK == 0 {
		bG = b3
		goto e
	}
	iM = *I(p.Add(a, v(u(s))+24))
	if iM == 0 {
		bG = b3
		goto e
	}
	rL = *I(p.Add(a, v(u(s))+28))
	c4 = rL
	iN = iM
dT:
	rM = i(*B(p.Add(a, base.MemoryEA(m, v(u(c4+41)), 0, 1))))
	if rM&32 != 0 {
		goto dU
	}
	rN = i(*H(p.Add(a, base.MemoryEA(m, v(u(c4)), 0, 2))))
	if rN == iK {
		goto dV
	}
dU:
	iO = iN + -1
	if iO != 0 {
		c4 = c4 + 96
		iN = iO
		goto dT
	}
	bG = b3
e:
	iW = bG
dW:
	if iW == 0 {
		goto H
	}
	iX = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 8, 4)))
	if iX == 0 {
		goto dX
	}
	rU = *I(p.Add(a, v(u(b2))+4))
	iY = 0
	e3 = rU + 4
	iZ = iX << 3
dY:
	rV = *I(p.Add(a, base.MemoryEA(m, v(u(e3)), 0, 4)))
	i0 = rV + iY
	i1 = iZ + -8
	if i1 != 0 {
		iY = i0
		e3 = e3 + 8
		iZ = i1
		goto dY
	}
	if 100 < u(i0) {
		goto H
	}
dX:
	rW = *I(p.Add(a, u(G)))
	rX = i(*B(p.Add(a, base.MemoryEA(m, v(u(rW)), 48, 1))))
	if rX&30 != 0 {
		goto H
	}
	Aw = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	if Aw&562949953421312 != 0 {
		goto H
	}
	rY = Fn56806(m, c+4412, e, c+4396, c+1224, c+4400, c+4394, c+88)
	a = m.M
	rZ = m.ExcPending
	if rZ != 0 {
		Y = c
		goto a
	}
	r0 = i(*H(p.Add(a, v(u(c))+v(k[7]))))
	if r0 == 24 {
		goto dZ
	}
H:
	r1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c2)), 1, 1))) = b(r1)
	c5 = c2 + 2
	c6 = cu
	goto G
dn:
	dE = 0
	iJ = *I(p.Add(a, base.MemoryEA(m, v(u(c3+52)), 0, 4)))
	if iJ == dE {
		b2 = dE
		goto ab
	}
	rF = *I(p.Add(a, v(u(s))+20))
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(rF)), 1828, 4)))
	if eZ == 0 {
		b2 = dE
		goto ab
	}
	rG = *I(p.Add(a, base.MemoryEA(m, v(u(eZ)), 0, 4)))
	e0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(iJ)), 104, 2))))
	rH = i(*B(p.Add(a, base.MemoryEA(m, v(u(rG+i(u(e0)>>3))), 0, 1))))
	if i(u(rH)>>(uint(e0&7)%32))&1 == 0 {
		b2 = dE
		goto ab
	}
	rI = *I(p.Add(a, base.MemoryEA(m, v(u(eZ)), 36, 4)))
	rJ = *I(p.Add(a, base.MemoryEA(m, v(u(rI+e0<<2)), 0, 4)))
	b2 = rJ
ab:
	goto dS
dZ:
	aw = c2 + 1
	af = *I(p.Add(a, v(u(b2))+8))
	if 127 < u(af) {
		goto d0
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))) = b(af)
	b4 = 1
t:
	ar = aw + b4
	if af == 0 {
		c5 = ar
		c6 = cu
		goto G
	}
	si = *I(p.Add(a, k[3]))
	if u(aG-ar+si) < 20 {
		goto O
	}
	sj = *I(p.Add(a, v(u(c))+v(k[8])))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(sj)), 4, 4)))
	i2 = 24
	i3 = 65280
	i4 = 8
	aj = dF<<(uint(i2)%32) | dF&i3<<(uint(i4)%32) | (i(u(dF)>>(uint(i4)%32))&i3 | i(u(dF)>>(uint(i2)%32)))
	if 127 < u(aj) {
		goto d1
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))) = b(aj)
	b5 = 1
u:
	ax = ar + b5
	ak = *I(p.Add(a, v(u(c))+v(k[9])))
	if 127 < u(ak) {
		goto d2
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))) = b(ak)
	b6 = 1
v:
	ay = ax + b6
	al = *I(p.Add(a, v(u(c))+1224))
	if 127 < u(al) {
		goto d3
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))) = b(al)
	b7 = 1
w:
	az = ay + b7
	am = *I(p.Add(a, v(u(c))+v(k[10])))
	if 127 < u(am) {
		goto d4
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))) = b(am)
	b8 = 1
x:
	as = az + b8
	e4 = 0
d5:
	tm = *I(p.Add(a, k[3]))
	if u(aG-as+tm) < 10 {
		goto O
	}
	tn = *I(p.Add(a, v(u(b2))+4))
	cJ = tn + e4<<3
	an = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 0, 4)))
	if 127 < u(an) {
		goto d6
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))) = b(an)
	b9 = 1
y:
	aA = as + b9
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 4, 4)))
	if 127 < u(ao) {
		goto d7
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))) = b(ao)
	ca = 1
z:
	tU = *I(p.Add(a, k[3]))
	e5 = aA + ca
	e6 = *I(p.Add(a, v(u(cJ))+4))
	if u(tU+aG-e5) < u(e6) {
		goto O
	}
	if e6 == 0 {
		goto d8
	}
	e7 = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 52, 4)))
	tV = *I(p.Add(a, base.MemoryEA(m, v(u(e7)), 4, 4)))
	tW = *I(p.Add(a, base.MemoryEA(m, v(u(e7)), 156, 4)))
	i5 = *I(p.Add(a, v(u(e7))+24))
	tX = *I(p.Add(a, base.MemoryEA(m, v(u(i5)), 60, 4)))
	tY = *I(p.Add(a, v(u(i5))+56))
	tZ = *I(p.Add(a, base.MemoryEA(m, v(u(tV+tW+(tX-tY))), 0, 4)))
	t0 = *I(p.Add(a, u(cJ)))
	base.MemoryCopy(m, e5, tZ+t0, e6)
d8:
	t1 = *I(p.Add(a, v(u(cJ))+4))
	*I(p.Add(a, v(u(c))+1256)) = 0
	i6 = c + 1248
	*I(p.Add(a, v(u(c))+1252)) = i6
	*I(p.Add(a, v(u(c))+1248)) = i6
	t2 = Fn56805(m, c+4412, e, cJ, c+1248, c+88)
	a = m.M
	t3 = m.ExcPending
	if t3 != 0 {
		goto d9
	}
	av = e5 + t1
	t7 = *I(p.Add(a, k[3]))
	if u(aG-av+t7) < 5 {
		goto aG
	}
	ap = *I(p.Add(a, v(u(c))+1256))
	if 127 < u(ap) {
		goto ea
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))) = b(ap)
	cb = 1
A:
	ja = av + cb
	jb = *I(p.Add(a, v(u(c))+1252))
	if jb == c+1248 {
		fa = ja
		goto eb
	}
	dG = jb
	at = ja
ec:
	uo = *I(p.Add(a, k[3]))
	if u(aG-at+uo) < 10 {
		goto aG
	}
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(dG)), 64, 8)))
	bx = base.I32_wrap_i64(a5)
	if 127 < u(bx) {
		goto ed
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))) = b(a5)
	cc = 1
B:
	aB = at + cc
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(dG)), 80, 8)))
	by = base.I32_wrap_i64(a6)
	if 127 < u(by) {
		goto ee
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))) = b(a6)
	cd = 1
C:
	jc = aB + cd
	jd = *I(p.Add(a, v(u(dG))+4))
	if jd != c+1248 {
		dG = jd
		at = jc
		goto ec
	}
	fa = jc
eb:
	cL = c + 1248
	uD = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 8, 4)))
	if uD == 0 {
		goto aH
	}
	*I(p.Add(a, v(u(cL))+8)) = 0
	fb = *I(p.Add(a, v(u(cL))+4))
	je = *I(p.Add(a, base.MemoryEA(m, v(u(fb)), 0, 4)))
	uE = *I(p.Add(a, u(cL)))
	jf = *I(p.Add(a, base.MemoryEA(m, v(u(uE)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(je)), 4, 4))) = jf
	*I(p.Add(a, base.MemoryEA(m, v(u(jf)), 0, 4))) = je
	if fb == cL {
		goto aH
	}
	fc = fb
ef:
	jg = *I(p.Add(a, base.MemoryEA(m, v(u(fc)), 4, 4)))
	Fn9018(m, fc, 96)
	a = m.M
	if jg != cL {
		fc = jg
		goto ef
	}
aH:
	jh = e4 + 1
	if jh != af {
		as = fa
		e4 = jh
		goto d5
	}
	c5 = fa
	c6 = cu
	goto G
dV:
	iP = *I(p.Add(a, base.MemoryEA(m, v(u(c4+52)), 0, 4)))
	if iP == 0 {
		bG = b3
		goto e
	}
	rO = *I(p.Add(a, v(u(s))+20))
	iQ = *I(p.Add(a, base.MemoryEA(m, v(u(rO)), 1828, 4)))
	if iQ == 0 {
		bG = b3
		goto e
	}
	rP = *I(p.Add(a, base.MemoryEA(m, v(u(iQ)), 0, 4)))
	iR = i(*H(p.Add(a, base.MemoryEA(m, v(u(iP)), 104, 2))))
	rQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(rP+i(u(iR)>>3))), 0, 1))))
	if i(u(rQ)>>(uint(iR&7)%32))&1 == 0 {
		bG = b3
		goto e
	}
	rR = *I(p.Add(a, v(u(s))+16))
	rS = i(*B(p.Add(a, base.MemoryEA(m, v(u(rR)), 48, 1))))
	if rS&32 != 0 {
		iW = 1
		goto dW
	}
	iS = Fn58456(m, s, iK)
	a = m.M
	iT = *I(p.Add(a, base.MemoryEA(m, v(u(iS)), 8, 4)))
	if iT == 0 {
		bG = 1
		goto e
	}
	rT = *I(p.Add(a, v(u(iS))+4))
	e1 = rT
	e2 = iT<<3 + -8
eg:
	iU = *I(p.Add(a, base.MemoryEA(m, v(u(e1)), 0, 4)))
	iV = base.B2i32(767 < u(iU))
	if u(iU) < 768 {
		bG = iV
		goto e
	}
	if e2 != 0 {
		e1 = e1 + 8
		e2 = e2 + -8
		goto eg
	}
	bG = iV
	goto e
d0:
	if !(16383 < u(af)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 1, 1))) = b(af)
		r2 = i(u(af)>>8) | 128
		*B(p.Add(a, u(aw))) = b(r2)
		b4 = 2
		goto t
	}
	if !(2097151 < u(af)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 2, 1))) = b(af)
		r3 = i(u(af) >> 8)
		*B(p.Add(a, v(u(aw))+1)) = b(r3)
		r4 = i(u(af)>>16) | 192
		*B(p.Add(a, u(aw))) = b(r4)
		b4 = 3
		goto t
	}
	if !(268435455 < u(af)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 3, 1))) = b(af)
		r5 = i(u(af) >> 8)
		*B(p.Add(a, v(u(aw))+2)) = b(r5)
		r6 = i(u(af) >> 16)
		*B(p.Add(a, v(u(aw))+1)) = b(r6)
		r7 = i(u(af)>>24) | 224
		*B(p.Add(a, u(aw))) = b(r7)
		b4 = 4
		goto t
	}
	if !(u(af) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 1, 1))) = b(af)
		r8 = i(u(af)>>8) & 251
		*B(p.Add(a, u(aw))) = b(r8)
		b4 = 2
		goto t
	}
	if !(u(af) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 2, 1))) = b(af)
		r9 = i(u(af) >> 8)
		*B(p.Add(a, v(u(aw))+1)) = b(r9)
		sa = i(u(af)>>16) & 253
		*B(p.Add(a, u(aw))) = b(sa)
		b4 = 3
		goto t
	}
	if !(u(af) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 3, 1))) = b(af)
		sb = 254
		*B(p.Add(a, u(aw))) = b(sb)
		sc = i(u(af) >> 8)
		*B(p.Add(a, v(u(aw))+2)) = b(sc)
		sd = i(u(af) >> 16)
		*B(p.Add(a, v(u(aw))+1)) = b(sd)
		b4 = 4
		goto t
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 1))) = b(af)
	se = 240
	*B(p.Add(a, u(aw))) = b(se)
	sf = i(u(af) >> 8)
	*B(p.Add(a, v(u(aw))+3)) = b(sf)
	sg = i(u(af) >> 16)
	*B(p.Add(a, v(u(aw))+2)) = b(sg)
	sh = i(u(af) >> 24)
	*B(p.Add(a, v(u(aw))+1)) = b(sh)
	b4 = 5
	goto t
O:
	jl = 0
	*I(p.Add(a, v(u(c))+v(k[4]))) = jl
	ab = z
	aL = N
	ad = R
	aO = e
	aP = C
	aQ = s
	aC = jl
	aR = E
	aS = K
	aM = S
	f = c
	aD = G
	ah = T
	aN = W
	aT = O
	aU = P
	aV = A
	aW = F
	aX = Q
	aY = L
	aZ = r
	goto b
d1:
	if !(16383 < u(aj)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 1, 1))) = b(aj)
		sk = i(u(aj)>>8) | 128
		*B(p.Add(a, u(ar))) = b(sk)
		b5 = 2
		goto u
	}
	if !(2097151 < u(aj)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 2, 1))) = b(aj)
		sl = i(u(aj) >> 8)
		*B(p.Add(a, v(u(ar))+1)) = b(sl)
		sm = i(u(aj)>>16) | 192
		*B(p.Add(a, u(ar))) = b(sm)
		b5 = 3
		goto u
	}
	if !(268435455 < u(aj)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 3, 1))) = b(aj)
		sn = i(u(aj) >> 8)
		*B(p.Add(a, v(u(ar))+2)) = b(sn)
		so = i(u(aj) >> 16)
		*B(p.Add(a, v(u(ar))+1)) = b(so)
		sp = i(u(aj)>>24) | 224
		*B(p.Add(a, u(ar))) = b(sp)
		b5 = 4
		goto u
	}
	if !(u(aj) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 1, 1))) = b(aj)
		sq = i(u(aj)>>8) & 251
		*B(p.Add(a, u(ar))) = b(sq)
		b5 = 2
		goto u
	}
	if !(u(aj) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 2, 1))) = b(aj)
		sr = i(u(aj) >> 8)
		*B(p.Add(a, v(u(ar))+1)) = b(sr)
		ss = i(u(aj)>>16) & 253
		*B(p.Add(a, u(ar))) = b(ss)
		b5 = 3
		goto u
	}
	if !(u(aj) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 3, 1))) = b(aj)
		st = 254
		*B(p.Add(a, u(ar))) = b(st)
		su = i(u(aj) >> 8)
		*B(p.Add(a, v(u(ar))+2)) = b(su)
		sv = i(u(aj) >> 16)
		*B(p.Add(a, v(u(ar))+1)) = b(sv)
		b5 = 4
		goto u
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 1))) = b(aj)
	sw = 240
	*B(p.Add(a, u(ar))) = b(sw)
	sx = i(u(aj) >> 8)
	*B(p.Add(a, v(u(ar))+3)) = b(sx)
	sy = i(u(aj) >> 16)
	*B(p.Add(a, v(u(ar))+2)) = b(sy)
	sz = i(u(aj) >> 24)
	*B(p.Add(a, v(u(ar))+1)) = b(sz)
	b5 = 5
	goto u
d2:
	if !(16383 < u(ak)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 1, 1))) = b(ak)
		sA = i(u(ak)>>8) | 128
		*B(p.Add(a, u(ax))) = b(sA)
		b6 = 2
		goto v
	}
	if !(2097151 < u(ak)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 2, 1))) = b(ak)
		sB = i(u(ak) >> 8)
		*B(p.Add(a, v(u(ax))+1)) = b(sB)
		sC = i(u(ak)>>16) | 192
		*B(p.Add(a, u(ax))) = b(sC)
		b6 = 3
		goto v
	}
	if !(268435455 < u(ak)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 3, 1))) = b(ak)
		sD = i(u(ak) >> 8)
		*B(p.Add(a, v(u(ax))+2)) = b(sD)
		sE = i(u(ak) >> 16)
		*B(p.Add(a, v(u(ax))+1)) = b(sE)
		sF = i(u(ak)>>24) | 224
		*B(p.Add(a, u(ax))) = b(sF)
		b6 = 4
		goto v
	}
	if !(u(ak) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 1, 1))) = b(ak)
		sG = i(u(ak)>>8) & 251
		*B(p.Add(a, u(ax))) = b(sG)
		b6 = 2
		goto v
	}
	if !(u(ak) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 2, 1))) = b(ak)
		sH = i(u(ak) >> 8)
		*B(p.Add(a, v(u(ax))+1)) = b(sH)
		sI = i(u(ak)>>16) & 253
		*B(p.Add(a, u(ax))) = b(sI)
		b6 = 3
		goto v
	}
	if !(u(ak) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 3, 1))) = b(ak)
		sJ = 254
		*B(p.Add(a, u(ax))) = b(sJ)
		sK = i(u(ak) >> 8)
		*B(p.Add(a, v(u(ax))+2)) = b(sK)
		sL = i(u(ak) >> 16)
		*B(p.Add(a, v(u(ax))+1)) = b(sL)
		b6 = 4
		goto v
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 1))) = b(ak)
	sM = 240
	*B(p.Add(a, u(ax))) = b(sM)
	sN = i(u(ak) >> 8)
	*B(p.Add(a, v(u(ax))+3)) = b(sN)
	sO = i(u(ak) >> 16)
	*B(p.Add(a, v(u(ax))+2)) = b(sO)
	sP = i(u(ak) >> 24)
	*B(p.Add(a, v(u(ax))+1)) = b(sP)
	b6 = 5
	goto v
d3:
	if !(16383 < u(al)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 1, 1))) = b(al)
		sQ = i(u(al)>>8) | 128
		*B(p.Add(a, u(ay))) = b(sQ)
		b7 = 2
		goto w
	}
	if !(2097151 < u(al)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 2, 1))) = b(al)
		sR = i(u(al) >> 8)
		*B(p.Add(a, v(u(ay))+1)) = b(sR)
		sS = i(u(al)>>16) | 192
		*B(p.Add(a, u(ay))) = b(sS)
		b7 = 3
		goto w
	}
	if !(268435455 < u(al)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 3, 1))) = b(al)
		sT = i(u(al) >> 8)
		*B(p.Add(a, v(u(ay))+2)) = b(sT)
		sU = i(u(al) >> 16)
		*B(p.Add(a, v(u(ay))+1)) = b(sU)
		sV = i(u(al)>>24) | 224
		*B(p.Add(a, u(ay))) = b(sV)
		b7 = 4
		goto w
	}
	if !(u(al) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 1, 1))) = b(al)
		sW = i(u(al)>>8) & 251
		*B(p.Add(a, u(ay))) = b(sW)
		b7 = 2
		goto w
	}
	if !(u(al) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 2, 1))) = b(al)
		sX = i(u(al) >> 8)
		*B(p.Add(a, v(u(ay))+1)) = b(sX)
		sY = i(u(al)>>16) & 253
		*B(p.Add(a, u(ay))) = b(sY)
		b7 = 3
		goto w
	}
	if !(u(al) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 3, 1))) = b(al)
		sZ = 254
		*B(p.Add(a, u(ay))) = b(sZ)
		s0 = i(u(al) >> 8)
		*B(p.Add(a, v(u(ay))+2)) = b(s0)
		s1 = i(u(al) >> 16)
		*B(p.Add(a, v(u(ay))+1)) = b(s1)
		b7 = 4
		goto w
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 1))) = b(al)
	s2 = 240
	*B(p.Add(a, u(ay))) = b(s2)
	s3 = i(u(al) >> 8)
	*B(p.Add(a, v(u(ay))+3)) = b(s3)
	s4 = i(u(al) >> 16)
	*B(p.Add(a, v(u(ay))+2)) = b(s4)
	s5 = i(u(al) >> 24)
	*B(p.Add(a, v(u(ay))+1)) = b(s5)
	b7 = 5
	goto w
d4:
	if !(16383 < u(am)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(az)), 1, 1))) = b(am)
		s6 = i(u(am)>>8) | 128
		*B(p.Add(a, u(az))) = b(s6)
		b8 = 2
		goto x
	}
	if !(2097151 < u(am)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(az)), 2, 1))) = b(am)
		s7 = i(u(am) >> 8)
		*B(p.Add(a, v(u(az))+1)) = b(s7)
		s8 = i(u(am)>>16) | 192
		*B(p.Add(a, u(az))) = b(s8)
		b8 = 3
		goto x
	}
	if !(268435455 < u(am)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(az)), 3, 1))) = b(am)
		s9 = i(u(am) >> 8)
		*B(p.Add(a, v(u(az))+2)) = b(s9)
		ta = i(u(am) >> 16)
		*B(p.Add(a, v(u(az))+1)) = b(ta)
		tb = i(u(am)>>24) | 224
		*B(p.Add(a, u(az))) = b(tb)
		b8 = 4
		goto x
	}
	if !(u(am) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(az)), 1, 1))) = b(am)
		tc = i(u(am)>>8) & 251
		*B(p.Add(a, u(az))) = b(tc)
		b8 = 2
		goto x
	}
	if !(u(am) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(az)), 2, 1))) = b(am)
		td = i(u(am) >> 8)
		*B(p.Add(a, v(u(az))+1)) = b(td)
		te = i(u(am)>>16) & 253
		*B(p.Add(a, u(az))) = b(te)
		b8 = 3
		goto x
	}
	if !(u(am) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(az)), 3, 1))) = b(am)
		tf = 254
		*B(p.Add(a, u(az))) = b(tf)
		tg = i(u(am) >> 8)
		*B(p.Add(a, v(u(az))+2)) = b(tg)
		th = i(u(am) >> 16)
		*B(p.Add(a, v(u(az))+1)) = b(th)
		b8 = 4
		goto x
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 1))) = b(am)
	ti = 240
	*B(p.Add(a, u(az))) = b(ti)
	tj = i(u(am) >> 8)
	*B(p.Add(a, v(u(az))+3)) = b(tj)
	tk = i(u(am) >> 16)
	*B(p.Add(a, v(u(az))+2)) = b(tk)
	tl = i(u(am) >> 24)
	*B(p.Add(a, v(u(az))+1)) = b(tl)
	b8 = 5
	goto x
eh:
	cM = c + 1248
	uF = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 8, 4)))
	if uF == 0 {
		goto aI
	}
	*I(p.Add(a, v(u(cM))+8)) = 0
	fd = *I(p.Add(a, v(u(cM))+4))
	ji = *I(p.Add(a, base.MemoryEA(m, v(u(fd)), 0, 4)))
	uG = *I(p.Add(a, u(cM)))
	jj = *I(p.Add(a, base.MemoryEA(m, v(u(uG)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ji)), 4, 4))) = jj
	*I(p.Add(a, base.MemoryEA(m, v(u(jj)), 0, 4))) = ji
	if fd == cM {
		goto aI
	}
	fe = fd
ei:
	jk = *I(p.Add(a, base.MemoryEA(m, v(u(fe)), 4, 4)))
	Fn9018(m, fe, 96)
	a = m.M
	if jk != cM {
		fe = jk
		goto ei
	}
aI:
	goto O
d6:
	if !(16383 < u(an)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(as)), 1, 1))) = b(an)
		to = i(u(an)>>8) | 128
		*B(p.Add(a, u(as))) = b(to)
		b9 = 2
		goto y
	}
	if !(2097151 < u(an)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(as)), 2, 1))) = b(an)
		tp = i(u(an) >> 8)
		*B(p.Add(a, v(u(as))+1)) = b(tp)
		tq = i(u(an)>>16) | 192
		*B(p.Add(a, u(as))) = b(tq)
		b9 = 3
		goto y
	}
	if !(268435455 < u(an)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(as)), 3, 1))) = b(an)
		tr = i(u(an) >> 8)
		*B(p.Add(a, v(u(as))+2)) = b(tr)
		ts = i(u(an) >> 16)
		*B(p.Add(a, v(u(as))+1)) = b(ts)
		tt = i(u(an)>>24) | 224
		*B(p.Add(a, u(as))) = b(tt)
		b9 = 4
		goto y
	}
	if !(u(an) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(as)), 1, 1))) = b(an)
		tu = i(u(an)>>8) & 251
		*B(p.Add(a, u(as))) = b(tu)
		b9 = 2
		goto y
	}
	if !(u(an) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(as)), 2, 1))) = b(an)
		tv = i(u(an) >> 8)
		*B(p.Add(a, v(u(as))+1)) = b(tv)
		tw = i(u(an)>>16) & 253
		*B(p.Add(a, u(as))) = b(tw)
		b9 = 3
		goto y
	}
	if !(u(an) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(as)), 3, 1))) = b(an)
		tx = 254
		*B(p.Add(a, u(as))) = b(tx)
		ty = i(u(an) >> 8)
		*B(p.Add(a, v(u(as))+2)) = b(ty)
		tz = i(u(an) >> 16)
		*B(p.Add(a, v(u(as))+1)) = b(tz)
		b9 = 4
		goto y
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 1))) = b(an)
	tA = 240
	*B(p.Add(a, u(as))) = b(tA)
	tB = i(u(an) >> 8)
	*B(p.Add(a, v(u(as))+3)) = b(tB)
	tC = i(u(an) >> 16)
	*B(p.Add(a, v(u(as))+2)) = b(tC)
	tD = i(u(an) >> 24)
	*B(p.Add(a, v(u(as))+1)) = b(tD)
	b9 = 5
	goto y
d7:
	if !(16383 < u(ao)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 1, 1))) = b(ao)
		tE = i(u(ao)>>8) | 128
		*B(p.Add(a, u(aA))) = b(tE)
		ca = 2
		goto z
	}
	if !(2097151 < u(ao)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 2, 1))) = b(ao)
		tF = i(u(ao) >> 8)
		*B(p.Add(a, v(u(aA))+1)) = b(tF)
		tG = i(u(ao)>>16) | 192
		*B(p.Add(a, u(aA))) = b(tG)
		ca = 3
		goto z
	}
	if !(268435455 < u(ao)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 3, 1))) = b(ao)
		tH = i(u(ao) >> 8)
		*B(p.Add(a, v(u(aA))+2)) = b(tH)
		tI = i(u(ao) >> 16)
		*B(p.Add(a, v(u(aA))+1)) = b(tI)
		tJ = i(u(ao)>>24) | 224
		*B(p.Add(a, u(aA))) = b(tJ)
		ca = 4
		goto z
	}
	if !(u(ao) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 1, 1))) = b(ao)
		tK = i(u(ao)>>8) & 251
		*B(p.Add(a, u(aA))) = b(tK)
		ca = 2
		goto z
	}
	if !(u(ao) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 2, 1))) = b(ao)
		tL = i(u(ao) >> 8)
		*B(p.Add(a, v(u(aA))+1)) = b(tL)
		tM = i(u(ao)>>16) & 253
		*B(p.Add(a, u(aA))) = b(tM)
		ca = 3
		goto z
	}
	if !(u(ao) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 3, 1))) = b(ao)
		tN = 254
		*B(p.Add(a, u(aA))) = b(tN)
		tO = i(u(ao) >> 8)
		*B(p.Add(a, v(u(aA))+2)) = b(tO)
		tP = i(u(ao) >> 16)
		*B(p.Add(a, v(u(aA))+1)) = b(tP)
		ca = 4
		goto z
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 1))) = b(ao)
	tQ = 240
	*B(p.Add(a, u(aA))) = b(tQ)
	tR = i(u(ao) >> 8)
	*B(p.Add(a, v(u(aA))+3)) = b(tR)
	tS = i(u(ao) >> 16)
	*B(p.Add(a, v(u(aA))+2)) = b(tS)
	tT = i(u(ao) >> 24)
	*B(p.Add(a, v(u(aA))+1)) = b(tT)
	ca = 5
	goto z
d9:
	t4 = i(m.ExcTag)
	Ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cK = c + 1248
	t5 = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 8, 4)))
	if t5 == 0 {
		goto aJ
	}
	*I(p.Add(a, v(u(cK))+8)) = 0
	e8 = *I(p.Add(a, v(u(cK))+4))
	i7 = *I(p.Add(a, base.MemoryEA(m, v(u(e8)), 0, 4)))
	t6 = *I(p.Add(a, u(cK)))
	i8 = *I(p.Add(a, base.MemoryEA(m, v(u(t6)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(i7)), 4, 4))) = i8
	*I(p.Add(a, base.MemoryEA(m, v(u(i8)), 0, 4))) = i7
	if e8 == cK {
		goto aJ
	}
	e9 = e8
ej:
	i9 = *I(p.Add(a, base.MemoryEA(m, v(u(e9)), 4, 4)))
	Fn9018(m, e9, 96)
	a = m.M
	if i9 != cK {
		e9 = i9
		goto ej
	}
aJ:
	{
		m.ExcTag = u(t4)
		m.ExcVals[0] = v(Ax)
		m.ExcPending = 1
	}
	Y = c
	goto a
aG:
	goto eh
ea:
	if !(16383 < u(ap)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(av)), 1, 1))) = b(ap)
		t8 = i(u(ap)>>8) | 128
		*B(p.Add(a, u(av))) = b(t8)
		cb = 2
		goto A
	}
	if !(2097151 < u(ap)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(av)), 2, 1))) = b(ap)
		t9 = i(u(ap) >> 8)
		*B(p.Add(a, v(u(av))+1)) = b(t9)
		ua = i(u(ap)>>16) | 192
		*B(p.Add(a, u(av))) = b(ua)
		cb = 3
		goto A
	}
	if !(268435455 < u(ap)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(av)), 3, 1))) = b(ap)
		ub = i(u(ap) >> 8)
		*B(p.Add(a, v(u(av))+2)) = b(ub)
		uc = i(u(ap) >> 16)
		*B(p.Add(a, v(u(av))+1)) = b(uc)
		ud = i(u(ap)>>24) | 224
		*B(p.Add(a, u(av))) = b(ud)
		cb = 4
		goto A
	}
	if !(u(ap) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(av)), 1, 1))) = b(ap)
		ue = i(u(ap)>>8) & 251
		*B(p.Add(a, u(av))) = b(ue)
		cb = 2
		goto A
	}
	if !(u(ap) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(av)), 2, 1))) = b(ap)
		uf = i(u(ap) >> 8)
		*B(p.Add(a, v(u(av))+1)) = b(uf)
		ug = i(u(ap)>>16) & 253
		*B(p.Add(a, u(av))) = b(ug)
		cb = 3
		goto A
	}
	if !(u(ap) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(av)), 3, 1))) = b(ap)
		uh = 254
		*B(p.Add(a, u(av))) = b(uh)
		ui = i(u(ap) >> 8)
		*B(p.Add(a, v(u(av))+2)) = b(ui)
		uj = i(u(ap) >> 16)
		*B(p.Add(a, v(u(av))+1)) = b(uj)
		cb = 4
		goto A
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 1))) = b(ap)
	uk = 240
	*B(p.Add(a, u(av))) = b(uk)
	ul = i(u(ap) >> 8)
	*B(p.Add(a, v(u(av))+3)) = b(ul)
	um = i(u(ap) >> 16)
	*B(p.Add(a, v(u(av))+2)) = b(um)
	un = i(u(ap) >> 24)
	*B(p.Add(a, v(u(av))+1)) = b(un)
	cb = 5
	goto A
ed:
	if !(16383 < u(bx)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(at)), 1, 1))) = b(a5)
		up = i(u(bx)>>8) | 128
		*B(p.Add(a, u(at))) = b(up)
		cc = 2
		goto B
	}
	if !(2097151 < u(bx)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(at)), 2, 1))) = b(a5)
		Ay = j(v(a5) >> 8)
		*B(p.Add(a, v(u(at))+1)) = b(Ay)
		uq = i(u(bx)>>16) | 192
		*B(p.Add(a, u(at))) = b(uq)
		cc = 3
		goto B
	}
	if !(268435455 < u(bx)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(at)), 3, 1))) = b(a5)
		Az = j(v(a5) >> 8)
		*B(p.Add(a, v(u(at))+2)) = b(Az)
		AA = j(v(a5) >> 16)
		*B(p.Add(a, v(u(at))+1)) = b(AA)
		ur = i(u(bx)>>24) | 224
		*B(p.Add(a, u(at))) = b(ur)
		cc = 4
		goto B
	}
	if !(u(bx) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(at)), 1, 1))) = b(a5)
		us = i(u(bx)>>8) & 251
		*B(p.Add(a, u(at))) = b(us)
		cc = 2
		goto B
	}
	if !(u(bx) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(at)), 2, 1))) = b(a5)
		AB = j(v(a5) >> 8)
		*B(p.Add(a, v(u(at))+1)) = b(AB)
		ut = i(u(bx)>>16) & 253
		*B(p.Add(a, u(at))) = b(ut)
		cc = 3
		goto B
	}
	if !(u(bx) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(at)), 3, 1))) = b(a5)
		uu = 254
		*B(p.Add(a, u(at))) = b(uu)
		AC = j(v(a5) >> 8)
		*B(p.Add(a, v(u(at))+2)) = b(AC)
		AD = j(v(a5) >> 16)
		*B(p.Add(a, v(u(at))+1)) = b(AD)
		cc = 4
		goto B
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 1))) = b(a5)
	uv = 240
	*B(p.Add(a, u(at))) = b(uv)
	AE = j(v(a5) >> 8)
	*B(p.Add(a, v(u(at))+3)) = b(AE)
	AF = j(v(a5) >> 16)
	*B(p.Add(a, v(u(at))+2)) = b(AF)
	AG = j(v(a5) >> 24)
	*B(p.Add(a, v(u(at))+1)) = b(AG)
	cc = 5
	goto B
ee:
	if !(16383 < u(by)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 1, 1))) = b(a6)
		uw = i(u(by)>>8) | 128
		*B(p.Add(a, u(aB))) = b(uw)
		cd = 2
		goto C
	}
	if !(2097151 < u(by)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 2, 1))) = b(a6)
		AH = j(v(a6) >> 8)
		*B(p.Add(a, v(u(aB))+1)) = b(AH)
		ux = i(u(by)>>16) | 192
		*B(p.Add(a, u(aB))) = b(ux)
		cd = 3
		goto C
	}
	if !(268435455 < u(by)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 3, 1))) = b(a6)
		AI = j(v(a6) >> 8)
		*B(p.Add(a, v(u(aB))+2)) = b(AI)
		AJ = j(v(a6) >> 16)
		*B(p.Add(a, v(u(aB))+1)) = b(AJ)
		uy = i(u(by)>>24) | 224
		*B(p.Add(a, u(aB))) = b(uy)
		cd = 4
		goto C
	}
	if !(u(by) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 1, 1))) = b(a6)
		uz = i(u(by)>>8) & 251
		*B(p.Add(a, u(aB))) = b(uz)
		cd = 2
		goto C
	}
	if !(u(by) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 2, 1))) = b(a6)
		AK = j(v(a6) >> 8)
		*B(p.Add(a, v(u(aB))+1)) = b(AK)
		uA = i(u(by)>>16) & 253
		*B(p.Add(a, u(aB))) = b(uA)
		cd = 3
		goto C
	}
	if !(u(by) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 3, 1))) = b(a6)
		uB = 254
		*B(p.Add(a, u(aB))) = b(uB)
		AL = j(v(a6) >> 8)
		*B(p.Add(a, v(u(aB))+2)) = b(AL)
		AM = j(v(a6) >> 16)
		*B(p.Add(a, v(u(aB))+1)) = b(AM)
		cd = 4
		goto C
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 1))) = b(a6)
	uC = 240
	*B(p.Add(a, u(aB))) = b(uC)
	AN = j(v(a6) >> 8)
	*B(p.Add(a, v(u(aB))+3)) = b(AN)
	AO = j(v(a6) >> 16)
	*B(p.Add(a, v(u(aB))+2)) = b(AO)
	AP = j(v(a6) >> 24)
	*B(p.Add(a, v(u(aB))+1)) = b(AP)
	cd = 5
	goto C
cL:
	jo = fg
	goto cM
cN:
	bz = -1
	goto cO
cP:
	if 127 < u(bz) {
		goto ek
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(cv)), 0, 1))) = b(bz)
	ju = 1
el:
	uR = *I(p.Add(a, v(u(c))+v(k[4])))
	fi = uR + ju
	*I(p.Add(a, v(u(c))+v(k[4]))) = fi
	uS = 0
	uT = *I(p.Add(a, k[3]))
	if u(aG-fi+uT) < u(bz) {
		ab = z
		aL = N
		ad = R
		aO = e
		aP = C
		aQ = s
		aC = uS
		aR = E
		aS = K
		aM = S
		f = c
		aD = G
		ah = T
		aN = W
		aT = O
		aU = P
		aV = A
		aW = F
		aX = Q
		aY = L
		aZ = r
		goto b
	}
	if bz == 0 {
		goto em
	}
	base.MemoryCopy(m, fi, jn, bz)
em:
	uU = *I(p.Add(a, v(u(c))+v(k[4])))
	c5 = uU + bz
	c6 = dH
	goto G
en:
	*B(p.Add(a, base.MemoryEA(m, v(u(cv)), 1, 1))) = b(bz)
	uV = jt & 251
	*B(p.Add(a, u(cv))) = b(uV)
	uW = *I(p.Add(a, v(u(c))+v(k[4])))
	c5 = uW + 2
	c6 = dH
	goto G
ek:
	jt = i(u(bz) >> 8)
	if 16383 < u(bz) {
		goto en
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(cv)), 1, 1))) = b(bz)
	uQ = jt | 128
	*B(p.Add(a, u(cv))) = b(uQ)
	ju = 2
	goto el
ay:
	wK = i(*H(p.Add(a, base.MemoryEA(m, v(u(a4)), 60, 2))))
	if wK&1023 == 0 {
		kL = kh
		goto eo
	}
	wL = *I(p.Add(a, v(u(c))+v(k[6])))
	wM = *I(p.Add(a, v(u(c))+v(k[5])))
	db = 0
	fG = wL
	fH = 1
	dS = wM
ep:
	wN = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 68, 4)))
	cR = wN + db*40
	wO = i(*H(p.Add(a, base.MemoryEA(m, v(u(cR)), 12, 2))))
	wP = i(*B(p.Add(a, base.MemoryEA(m, v(u(cR+14)), 0, 1))))
	ki = wO | wP<<16
	if ki&1024 == 0 {
		fQ = fG
		fR = fH
		fS = dS
		goto aK
	}
	wQ = i(*B(p.Add(a, v(u(a4))+48)))
	if wQ&32 == 0 {
		dc = 768
		goto ac
	}
	kj = *I(p.Add(a, v(u(cR))+8))
	if kj&16711680 != 0 {
		goto aL
	}
	kk = 3072
	kl = kj & 255
	switch kl + -14 {
	case 0, 2:
		goto aL
	case 1:
		dc = kk
		goto ac
	default:
	}
	if kl != 5 {
		dc = kk
		goto ac
	}
aL:
	km = i(u(ki)>>11) & 4095
	if km != 0 {
		goto eq
	}
	kn = 3072
er:
	dc = kn
ac:
	fI = *I(p.Add(a, v(u(c))+v(k[4])))
	wR = *I(p.Add(a, k[3]))
	if u(aG-fI+wR) < 5 {
		a7 = z
		a8 = N
		a9 = R
		ba = e
		bb = C
		bc = s
		bd = E
		be = K
		bf = S
		bg = c
		bh = G
		bi = T
		bj = W
		bk = O
		bl = P
		bm = A
		bn = F
		bo = Q
		bp = L
		bq = r
		goto c
	}
	ko = db + 1023
	*B(p.Add(a, base.MemoryEA(m, v(u(fI)), 1, 1))) = b(ko)
	wS = i(u(ko)>>8) | 128
	*B(p.Add(a, u(fI))) = b(wS)
	wT = *I(p.Add(a, v(u(c))+v(k[4])))
	kp = wT + 2
	*I(p.Add(a, v(u(c))+v(k[4]))) = kp
	cw = Fn58756(m, r, a4, db, kp, fH&1)
	a = m.M
	*I(p.Add(a, v(u(c))+v(k[4]))) = cw
	if cw == 0 {
		a7 = z
		a8 = N
		a9 = R
		ba = e
		bb = C
		bc = s
		bd = E
		be = K
		bf = S
		bg = c
		bh = G
		bi = T
		bj = W
		bk = O
		bl = P
		bm = A
		bn = F
		bo = Q
		bp = L
		bq = r
		goto c
	}
	if s == 0 {
		goto es
	}
	kq = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	if kq != 0 {
		fJ = kq
		goto aM
	}
	*I(p.Add(a, v(u(c))+v(k[6]))) = -1
	ky = 0
	fN = dS
	kz = 1
et:
	wZ = *I(p.Add(a, k[3]))
	if u(aG-cw+wZ) < 5 {
		a7 = z
		a8 = N
		a9 = R
		ba = e
		bb = C
		bc = s
		bd = E
		be = K
		bf = S
		bg = c
		bh = G
		bi = T
		bj = W
		bk = O
		bl = P
		bm = A
		bn = F
		bo = Q
		bp = L
		bq = r
		goto c
	}
	w0 = i(*B(p.Add(a, v(u(cR))+5)))
	if w0&64 != 0 {
		kA = -1
		kB = ky
		kC = fN
		kD = kz
		goto aN
	}
	w1 = 65531
	*H(p.Add(a, base.MemoryEA(m, v(u(cw)), 0, 2))) = h(w1)
	kH = -1
	kI = 2
	kJ = fN
eu:
	xc = *I(p.Add(a, v(u(c))+v(k[4])))
	*I(p.Add(a, v(u(c))+v(k[4]))) = xc + kI
	fQ = kH
	fR = 0
	fS = kJ
aK:
	kK = db + 1
	xd = *I(p.Add(a, v(u(a4))+60))
	if u(kK) < u(xd&1023) {
		db = kK
		fG = fQ
		fH = fR
		dS = fS
		goto ep
	}
	xe = *I(p.Add(a, v(u(c))+v(k[4])))
	kL = xe
eo:
	kM = kL - c8
	kN = 8
	xf = kM<<(uint(kN)%32) | i(u(kM&65280)>>(uint(kN)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(c8)), 0, 2))) = h(xf)
	xg = *I(p.Add(a, k[3]))
	xh = *I(p.Add(a, v(u(c))+v(k[4])))
	fT = z
	fU = N
	fV = R
	fW = e
	fX = C
	fY = s
	fZ = E
	f0 = K
	f1 = S
	cx = c
	kO = xg
	dU = xh
	f2 = G
	f3 = T
	f4 = W
	f5 = O
	f6 = P
	f7 = A
	f8 = F
	f9 = Q
	ga = L
	cy = r
	gb = eg
	goto ax
ev:
	kh = dR
	goto ay
Z:
	kg = dI + 1
	wJ = *I(p.Add(a, v(u(a4))+52))
	if u(kg) < u(i(u(wJ)>>10)&1023) {
		ac = dR
		dI = kg
		goto cY
	}
	goto ev
ew:
	Z = fm
	goto aA
N:
	Z = dL
	goto aA
cZ:
	jD = -1
	vc = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	vd = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 47, 1))))
	if vd&4 != 0 {
		goto ex
	}
	jE = 10
ey:
	jF = i(u(vc)>>(uint(jE)%32)) & 1023
	if jF == 0 {
		dL = jD
		goto N
	}
	ve = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	dK = ve
	fm = 0
ez:
	vf = *I(p.Add(a, base.MemoryEA(m, v(u(dK)), 0, 4)))
	if jz != vf {
		goto eA
	}
	vg = i(*H(p.Add(a, base.MemoryEA(m, v(u(dK+8)), 0, 2))))
	if vg&4095 == 0 {
		goto ew
	}
eA:
	jG = fm + 1
	if jF != jG {
		dK = dK + 12
		fm = jG
		goto ez
	}
	dL = jD
	goto N
az:
	jC = fl + 1
	if jB != jC {
		dJ = dJ + 12
		fl = jC
		goto c0
	}
	dL = jA
	goto N
ex:
	jE = 20
	goto ey
c1:
	if 127 < u(Z) {
		goto eB
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))) = b(Z)
	bD = 1
	goto d
c2:
	if !(16383 < u(fn)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 1, 1))) = b(c9)
		vi = i(u(c9)>>8) | 128
		*B(p.Add(a, u(ac))) = b(vi)
		bD = 2
		goto d
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 2, 1))) = b(c9)
	vj = 192
	*B(p.Add(a, u(ac))) = b(vj)
	vk = i(u(fn) >> 8)
	*B(p.Add(a, v(u(ac))+1)) = b(vk)
	bD = 3
	goto d
eB:
	if !(16383 < u(Z)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 1, 1))) = b(Z)
		vl = i(u(Z)>>8) | 128
		*B(p.Add(a, u(ac))) = b(vl)
		bD = 2
		goto d
	}
	if !(2097151 < u(Z)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 2, 1))) = b(Z)
		vm = i(u(Z) >> 8)
		*B(p.Add(a, v(u(ac))+1)) = b(vm)
		vn = i(u(Z)>>16) | 192
		*B(p.Add(a, u(ac))) = b(vn)
		bD = 3
		goto d
	}
	if !(268435455 < u(Z)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 3, 1))) = b(Z)
		vo = i(u(Z) >> 8)
		*B(p.Add(a, v(u(ac))+2)) = b(vo)
		vp = i(u(Z) >> 16)
		*B(p.Add(a, v(u(ac))+1)) = b(vp)
		vq = i(u(Z)>>24) | 224
		*B(p.Add(a, u(ac))) = b(vq)
		bD = 4
		goto d
	}
	if !(u(Z) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 1, 1))) = b(Z)
		vr = i(u(Z)>>8) & 251
		*B(p.Add(a, u(ac))) = b(vr)
		bD = 2
		goto d
	}
	if !(u(Z) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 2, 1))) = b(Z)
		vs = i(u(Z) >> 8)
		*B(p.Add(a, v(u(ac))+1)) = b(vs)
		vt = i(u(Z)>>16) & 253
		*B(p.Add(a, u(ac))) = b(vt)
		bD = 3
		goto d
	}
	if !(u(Z) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 3, 1))) = b(Z)
		vu = 254
		*B(p.Add(a, u(ac))) = b(vu)
		vv = i(u(Z) >> 8)
		*B(p.Add(a, v(u(ac))+2)) = b(vv)
		vw = i(u(Z) >> 16)
		*B(p.Add(a, v(u(ac))+1)) = b(vw)
		bD = 4
		goto d
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 1))) = b(Z)
	vx = 240
	*B(p.Add(a, u(ac))) = b(vx)
	vy = i(u(Z) >> 8)
	*B(p.Add(a, v(u(ac))+3)) = b(vy)
	vz = i(u(Z) >> 16)
	*B(p.Add(a, v(u(ac))+2)) = b(vz)
	vA = i(u(Z) >> 24)
	*B(p.Add(a, v(u(ac))+1)) = b(vA)
	bD = 5
	goto d
c4:
	jJ = i(u(jI) >> 16)
	goto c5
c6:
	vG = *I(p.Add(a, base.MemoryEA(m, v(u(F+cO<<2)), 0, 4)))
	fp = vG & 268435455
	goto c7
c8:
	if dM&536870912 != 0 {
		goto eC
	}
	if dM&268435456 != 0 {
		goto aO
	}
	fq = dM&268435455 - fp
	*I(p.Add(a, v(u(c))+v(k[6]))) = fq
	switch fq + 5 {
	case 0:
		goto aO
	default:
		jO = fq
		goto c9
	case 3:
	}
eC:
	if fo == 0 {
		jL = cO
		goto eD
	}
	vH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	vI = i(*H(p.Add(a, base.MemoryEA(m, v(u(vH+cO<<1)), 0, 2))))
	jL = vI
eD:
	vJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	vK = *I(p.Add(a, base.MemoryEA(m, v(u(vJ+jL*12)), 0, 4)))
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(vK)), 0, 4)))
	if fs != 0 {
		goto eE
	}
	jM = 0
	ft = jM
	jN = jM
eF:
	*I(p.Add(a, v(u(c))+v(k[6]))) = ft
	aa = ft
	dN = jN
	goto aB
aO:
	fr = 0
	*I(p.Add(a, v(u(c))+v(k[6]))) = fr
	aa = fr
	dN = fr
	goto aB
eE:
	vL = *I(p.Add(a, base.MemoryEA(m, v(u(fs)), 4, 4)))
	vM = *I(p.Add(a, base.MemoryEA(m, v(u(fs)), 8, 4)))
	ft = vM
	jN = vL
	goto eF
db:
	jR = i(u(jQ) >> 16)
	goto dc
aP:
	if cP == -1 {
		cQ = da
		goto aQ
	}
	if fE == 3 {
		cQ = da
		goto aQ
	}
	wF = *I(p.Add(a, k[3]))
	if u(aG-da+wF) < u(cP) {
		a7 = z
		a8 = N
		a9 = R
		ba = e
		bb = C
		bc = s
		bd = E
		be = K
		bf = S
		bg = c
		bh = G
		bi = T
		bj = W
		bk = O
		bl = P
		bm = A
		bn = F
		bo = Q
		bp = L
		bq = r
		goto c
	}
	if cP == 0 {
		goto eG
	}
	wG = *I(p.Add(a, v(u(c))+v(k[5])))
	base.MemoryCopy(m, da, wG, cP)
eG:
	wH = *I(p.Add(a, v(u(c))+v(k[4])))
	ke = wH + cP
	*I(p.Add(a, v(u(c))+v(k[4]))) = ke
	cQ = ke
aQ:
	if fE == 1 {
		dR = cQ
		goto Z
	}
	wI = *I(p.Add(a, k[3]))
	if u(aG-cQ+wI) < 32 {
		a7 = z
		a8 = N
		a9 = R
		ba = e
		bb = C
		bc = s
		bd = E
		be = K
		bf = S
		bg = c
		bh = G
		bi = T
		bj = W
		bk = O
		bl = P
		bm = A
		bn = F
		bo = Q
		bp = L
		bq = r
		goto c
	}
	dQ = 0
eH:
	A6 = *D(p.Add(a, base.MemoryEA(m, v(u(c+1248+dQ)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(cQ+dQ)), 0, 8))) = A6
	fF = dQ + 8
	if fF != 32 {
		dQ = fF
		goto eH
	}
	kf = cQ + fF
	*I(p.Add(a, v(u(c))+v(k[4]))) = kf
	dR = kf
	goto Z
dd:
	aK = *I(p.Add(a, v(u(c))+v(k[4])))
	if 127 < u(aa) {
		goto eI
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))) = b(aa)
	ce = 1
D:
	wE = *I(p.Add(a, v(u(c))+v(k[4])))
	kd = wE + ce
	*I(p.Add(a, v(u(c))+v(k[4]))) = kd
	da = kd
	cP = aa
	fE = 1
	goto aP
aC:
	jV = 1
	if fw&1024 == 0 {
		fB = aa
		dP = jV
		fC = dO
		goto aR
	}
	vW = i(*B(p.Add(a, v(u(fv))+8)))
	if 2 < u(vW+-14) {
		fB = aa
		dP = jV
		fC = dO
		goto aR
	}
	jW = i(u(dO)>>1) & 15
	if jW != 0 {
		goto eJ
	}
	AR = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, v(u(c))+1224)) = AR
eK:
	v2 = *I(p.Add(a, v(u(e))+56))
	jZ = 0
	bE = Fn59055(m, jZ, 100, jZ)
	a = m.M
	v3 = m.ExcPending
	if v3 != 0 {
		Y = c
		goto a
	}
	if bE == 0 {
		j1 = aa
		goto eL
	}
	j0 = bE + 16
	li = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(j0)), 0, 8))) = li
	*J(p.Add(a, base.MemoryEA(m, v(u(bE)), 8, 8))) = li
	fz = bE + 24
	v4 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(fz)), 0, 4))) = v4
	*I(p.Add(a, u(j0))) = bE
	*I(p.Add(a, base.MemoryEA(m, v(u(bE)), 20, 4))) = bE
	v5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, fz, i(0), 4)))))
	v6 = v5 + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, fz, i(0), 4))), u(v6))
	v7 = *I(p.Add(a, v(u(c))+v(k[6])))
	j1 = v7
eL:
	v8 = Fn56659(m, z, e, c+4400, 0, dN, c+1224, j1, bE)
	a = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		Y = c
		goto a
	}
	j2 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4400, 4)))
	if 4 < u(j2) {
		goto eM
	}
	lj = -4503599627370497
	*J(p.Add(a, v(u(c))+1272)) = lj
	lk = 9218868437227405311
	*J(p.Add(a, v(u(c))+1264)) = lk
	*J(p.Add(a, v(u(c))+1256)) = lj
	*J(p.Add(a, v(u(c))+1248)) = lk
eN:
	j3 = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 20, 4)))
	Fn59059(m, bE)
	a = m.M
	wc = m.ExcPending
	if wc != 0 {
		Y = c
		goto a
	}
	if j3 == 0 {
		goto eO
	}
	fA = j3
eP:
	j4 = *I(p.Add(a, base.MemoryEA(m, v(u(fA)), 8, 4)))
	Fn59057(m, bE, fA)
	a = m.M
	wd = m.ExcPending
	if wd != 0 {
		Y = c
		goto a
	}
	if j4 != 0 {
		fA = j4
		goto eP
	}
eO:
	if fw&8386560 != 0 {
		goto eQ
	}
	j5 = 3
eR:
	we = *I(p.Add(a, v(u(a4))+48))
	wf = *I(p.Add(a, v(u(c))+v(k[6])))
	fB = wf
	dP = j5
	fC = we
aR:
	j6 = 0
	if en&1 != 0 {
		goto eS
	}
	j7 = c + 1280
eT:
	if 767 < u(fB) {
		goto eU
	}
	j8 = j7
eV:
	j9 = i(u(fC)>>1) & 15
	if j9 != 0 {
		goto eW
	}
	AS = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, v(u(c))+1224)) = AS
eX:
	wl = *I(p.Add(a, v(u(c))+v(k[4])))
	kc = Fn58759(m, z, e, wl, j8, jU, c+1224, c+4384, c+4380, dP)
	a = m.M
	wm = m.ExcPending
	if wm != 0 {
		Y = c
		goto a
	}
	*I(p.Add(a, v(u(c))+v(k[4]))) = kc
	wn = *I(p.Add(a, v(u(c))+v(k[6])))
	da = kc
	cP = wn
	fE = dP
	goto aP
de:
	fx = jT
	goto df
eJ:
	*I(p.Add(a, v(u(c))+1224)) = i(512) << (uint(jW) % 32) & 130048
	vX = 0
	vY = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	vZ = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	jX = (vY | vZ<<16) & 131071
	if jX != 0 {
		goto eY
	}
	fy = 147456
eZ:
	*H(p.Add(a, v(u(c))+1228)) = h(fy)
	v0 = i(*B(p.Add(a, v(u(c))+1230)))
	jY = 16
	v1 = i(u(v0<<(uint(jY)%32)&16515072|fy) >> (uint(jY) % 32))
	*B(p.Add(a, v(u(c))+1230)) = b(v1)
	goto eK
eY:
	fy = jX | 131072
	goto eZ
eM:
	wa = Fn35223(m, v2, v8, j2, 2, c+1248, 0)
	a = m.M
	wb = m.ExcPending
	if wb != 0 {
		Y = c
		goto a
	}
	goto eN
eQ:
	j5 = 2
	goto eR
eS:
	j7 = j6
	goto eT
eU:
	j8 = j6
	goto eV
eW:
	*I(p.Add(a, v(u(c))+1224)) = i(512) << (uint(j9) % 32) & 130048
	wg = 0
	wh = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	wi = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	ka = (wh | wi<<16) & 131071
	if ka != 0 {
		goto e0
	}
	fD = 147456
e1:
	*H(p.Add(a, v(u(c))+1228)) = h(fD)
	wj = i(*B(p.Add(a, v(u(c))+1230)))
	kb = 16
	wk = i(u(wj<<(uint(kb)%32)&16515072|fD) >> (uint(kb) % 32))
	*B(p.Add(a, v(u(c))+1230)) = b(wk)
	goto eX
e0:
	fD = ka | 131072
	goto e1
eI:
	if !(16383 < u(aa)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 1, 1))) = b(aa)
		wo = i(u(aa)>>8) | 128
		*B(p.Add(a, u(aK))) = b(wo)
		ce = 2
		goto D
	}
	if !(2097151 < u(aa)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 2, 1))) = b(aa)
		wp = i(u(aa) >> 8)
		*B(p.Add(a, v(u(aK))+1)) = b(wp)
		wq = i(u(aa)>>16) | 192
		*B(p.Add(a, u(aK))) = b(wq)
		ce = 3
		goto D
	}
	if !(268435455 < u(aa)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 3, 1))) = b(aa)
		wr = i(u(aa) >> 8)
		*B(p.Add(a, v(u(aK))+2)) = b(wr)
		ws = i(u(aa) >> 16)
		*B(p.Add(a, v(u(aK))+1)) = b(ws)
		wt = i(u(aa)>>24) | 224
		*B(p.Add(a, u(aK))) = b(wt)
		ce = 4
		goto D
	}
	if !(u(aa) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 1, 1))) = b(aa)
		wu = i(u(aa)>>8) & 251
		*B(p.Add(a, u(aK))) = b(wu)
		ce = 2
		goto D
	}
	if !(u(aa) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 2, 1))) = b(aa)
		wv = i(u(aa) >> 8)
		*B(p.Add(a, v(u(aK))+1)) = b(wv)
		ww = i(u(aa)>>16) & 253
		*B(p.Add(a, u(aK))) = b(ww)
		ce = 3
		goto D
	}
	if !(u(aa) < 4278190080) {
		*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 3, 1))) = b(aa)
		wx = 254
		*B(p.Add(a, u(aK))) = b(wx)
		wy = i(u(aa) >> 8)
		*B(p.Add(a, v(u(aK))+2)) = b(wy)
		wz = i(u(aa) >> 16)
		*B(p.Add(a, v(u(aK))+1)) = b(wz)
		ce = 4
		goto D
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 1))) = b(aa)
	wA = 240
	*B(p.Add(a, u(aK))) = b(wA)
	wB = i(u(aa) >> 8)
	*B(p.Add(a, v(u(aK))+3)) = b(wB)
	wC = i(u(aa) >> 16)
	*B(p.Add(a, v(u(aK))+2)) = b(wC)
	wD = i(u(aa) >> 24)
	*B(p.Add(a, v(u(aK))+1)) = b(wD)
	ce = 5
	goto D
eq:
	kn = km
	goto er
aN:
	fO = 0
	*B(p.Add(a, v(u(c))+1228)) = b(fO)
	*I(p.Add(a, v(u(c))+1224)) = fO
	*J(p.Add(a, v(u(c))+1232)) = 0
	w2 = i(*B(p.Add(a, v(u(c))+1229)))
	w3 = w2 & 252
	*B(p.Add(a, v(u(c))+1229)) = b(w3)
	w4 = *I(p.Add(a, v(u(c))+1240))
	*I(p.Add(a, v(u(c))+1240)) = w4 & -536870912
	if kD == fO {
		fP = kB
		goto e2
	}
	*I(p.Add(a, v(u(c))+1232)) = -1
	fP = c + 1224
e2:
	w5 = 0
	w6 = m.G0
	cS = w6 - 16
	m.G0 = cS
	w7 = *I(p.Add(a, base.MemoryEA(m, v(u(fP)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cS)), 12, 4))) = w7
	w8 = *I(p.Add(a, u(fP)))
	*I(p.Add(a, v(u(cS))+8)) = w8
	w9 = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[4]))), 0, 4)))
	xa = *I(p.Add(a, k[3]))
	kE = r - w9 + xa + -18
	kF = Fn54524(m, cS+8, w5)
	a = m.M
	if u(kE) < u(kF) {
		goto e3
	}
	xb = Fn54525(m, cS+8, c+4388)
	a = m.M
e3:
	m.G0 = cS + 16
	kG = 0
	if base.B2i32(u(kF) <= u(kE)) == kG {
		a7 = z
		a8 = N
		a9 = R
		ba = e
		bb = C
		bc = s
		bd = E
		be = K
		bf = S
		bg = c
		bh = G
		bi = T
		bj = W
		bk = O
		bl = P
		bm = A
		bn = F
		bo = Q
		bp = L
		bq = r
		goto c
	}
	fQ = kA
	fR = kG
	fS = kC
	goto aK
aS:
	if dT == -1 {
		ky = fL
		fN = dd
		kz = fM
		goto et
	}
	if u(dc) < u(dT) {
		goto e4
	}
	bA = dT
e5:
	*I(p.Add(a, v(u(c))+v(k[6]))) = bA
	wW = *I(p.Add(a, k[3]))
	if u(aG-cw+wW) < u(bA+5) {
		a7 = z
		a8 = N
		a9 = R
		ba = e
		bb = C
		bc = s
		bd = E
		be = K
		bf = S
		bg = c
		bh = G
		bi = T
		bj = W
		bk = O
		bl = P
		bm = A
		bn = F
		bo = Q
		bp = L
		bq = r
		goto c
	}
	wX = i(*B(p.Add(a, v(u(cR))+5)))
	if wX&64 == 0 {
		goto e6
	}
	kA = bA
	kB = fL
	kC = dd
	kD = fM
	goto aN
aT:
	dT = fG
	fL = 0
	dd = dS
	fM = 1
	goto aS
aM:
	kr = *I(p.Add(a, base.MemoryEA(m, v(u(fJ)), 8, 4)))
	if kr == 0 {
		goto aT
	}
	wU = i(*H(p.Add(a, v(u(fJ))+2)))
	ks = 20
	wV = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 32, 4)))
	fK = kr + wU*ks + wV*ks
	kt = *I(p.Add(a, base.MemoryEA(m, v(u(fK)), 0, 4)))
	*I(p.Add(a, v(u(c))+v(k[5]))) = kt
	ku = *I(p.Add(a, base.MemoryEA(m, v(u(fK)), 8, 4)))
	*I(p.Add(a, v(u(c))+v(k[6]))) = ku
	dT = ku
	fL = fK
	dd = kt
	fM = 0
	goto aS
es:
	if C == 0 {
		goto aT
	}
	fJ = C
	goto aM
e4:
	bA = dc
	goto e5
e6:
	if 127 < u(bA) {
		goto e7
	}
	kv = 1
	kw = bA
e8:
	*B(p.Add(a, base.MemoryEA(m, v(u(cw)), 0, 1))) = b(kw)
	wY = *I(p.Add(a, v(u(c))+v(k[4])))
	kx = wY + kv
	*I(p.Add(a, v(u(c))+v(k[4]))) = kx
	if bA == 0 {
		goto e9
	}
	base.MemoryCopy(m, kx, dd, bA)
e9:
	kH = bA
	kI = bA
	kJ = dd
	goto eu
e7:
	*B(p.Add(a, base.MemoryEA(m, v(u(cw)), 1, 1))) = b(bA)
	kv = 2
	kw = i(u(bA)>>8) | -128
	goto e8
bn:
	Fn57561(m, f+88)
	a = m.M
	xW = m.ExcPending
	if xW != 0 {
		Y = f
		goto a
	}
	a3 = f + 88
	gf = 1
	cU = 0
	cn = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(a3)), 544, 8))) = cn
	k3 = f + 640
	*J(p.Add(a, base.MemoryEA(m, v(u(k3)), 0, 8))) = cn
	*J(p.Add(a, base.MemoryEA(m, v(u(a3)), 1120, 8))) = cn
	*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 1128, 1))) = b(gf)
	*I(p.Add(a, v(u(a3))+1084)) = cU
	*J(p.Add(a, v(u(a3))+1076)) = cn
	k4 = f + 652
	*I(p.Add(a, v(u(a3))+548)) = k4
	*I(p.Add(a, base.MemoryEA(m, v(u(f+648)), 0, 4))) = cU
	*I(p.Add(a, u(k3))) = k4
	xX = 556
	xY = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, a3, i(556), 4)))))
	xZ = xY + gf
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, a3, i(556), 4))), u(xZ))
	*J(p.Add(a, u(a3))) = cn
	k5 = f + 96
	*J(p.Add(a, base.MemoryEA(m, v(u(k5)), 0, 8))) = cn
	*I(p.Add(a, v(u(a3))+540)) = cU
	*J(p.Add(a, v(u(a3))+532)) = cn
	*I(p.Add(a, base.MemoryEA(m, v(u(f+104)), 0, 4))) = cU
	k6 = f + 108
	*I(p.Add(a, v(u(a3))+4)) = k6
	*I(p.Add(a, u(k5))) = k6
	x0 = 12
	x1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, a3, i(12), 4)))))
	x2 = x1 + gf
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, a3, i(12), 4))), u(x2))
	*J(p.Add(a, v(u(a3))+1104)) = 12231
	*J(p.Add(a, v(u(a3))+1096)) = cn
	*H(p.Add(a, v(u(a3))+1088)) = h(cU)
	*B(p.Add(a, v(u(a3))+1090)) = b(cU)
	*I(p.Add(a, v(u(a3))+1112)) = a3
	Fn57559(m, a3)
	a = m.M
	x3 = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	x4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(x3)), 49, 1))))
	if x4&1 == 0 {
		goto aU
	}
	k7 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1188, 4)))
	x5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k7<<2)), 14862258, 1))))
	if x5 != 1 {
		goto fa
	}
	*I(p.Add(a, v(u(f))+1188)) = 2
fa:
	if k7 != 2 {
		goto aU
	}
	x6 = i(*B(p.Add(a, v(u(f))+1178)))
	if x6 != 1 {
		goto fb
	}
	x7 = *I(p.Add(a, v(u(f))+1180))
	df = x7<<6&8128 + 18416584
	x8 = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch x8 + -1 {
	case 0, 1:
		goto fc
	case 2:
		goto fd
	case 3:
		goto fe
	case 4:
		goto ff
	default:
	}
	AZ = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, df, i(0), 8))), base.Ui64(j(1))))
P:
	k8 = 0
	*I(p.Add(a, v(u(f))+1180)) = k8
	*B(p.Add(a, v(u(f))+1178)) = b(k8)
fb:
	*I(p.Add(a, v(u(f))+1188)) = 2
aU:
	x9 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 1284, 4))) = 224
	*I(p.Add(a, v(u(f))+1280)) = 338445
	A4 = *J(p.Add(a, v(u(f))+1280))
	*J(p.Add(a, v(u(f))+16)) = A4
	Fn52839(m, x9+4, f+16)
	a = m.M
	ya = m.ExcPending
	if ya != 0 {
		Y = f
		goto a
	}
	k9 = Fn58968(m, ab, ad, ah, f+88)
	a = m.M
	yb = m.ExcPending
	if yb != 0 {
		Y = f
		goto a
	}
	dZ = *I(p.Add(a, u(ah)))
	yc = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, dZ, i(4), 4))), u(yc))
	yd = base.AtomicLoad32_8u(m, dZ, i(32))
	if yd != 1 {
		goto fg
	}
	ye = 0
	base.AtomicStore32_8(m, dZ, i(32), ye)
	yf = *I(p.Add(a, base.MemoryEA(m, v(u(dZ)), 8, 4)))
	Fn57688(m, yf)
	a = m.M
	yg = m.ExcPending
	if yg != 0 {
		Y = f
		goto a
	}
	yh = 0
	yi = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[2])) = yi + 1
fg:
	yj = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 200, 4)))
	if k9 != 0 {
		z = ab
		N = aL
		R = ad
		e = aO
		C = aP
		s = aQ
		E = aR
		K = aS
		S = aM
		c = f
		G = aD
		T = ah
		W = yj
		O = k9
		P = aU
		A = aV
		F = aW
		Q = aX
		L = aY
		goto a8
	}
	goto bu
bm:
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 232, 4))) = aT
	Fn57561(m, f+88)
	a = m.M
	xJ = m.ExcPending
	if xJ != 0 {
		Y = f
		goto a
	}
	*I(p.Add(a, v(u(ad))+216)) = aC
	*I(p.Add(a, v(u(ad))+212)) = aN
	kY = 0
	*I(p.Add(a, v(u(ad))+208)) = kY
	ll = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 360, 8)))
	*J(p.Add(a, v(u(ad))+224)) = ll
	*J(p.Add(a, v(u(ab))+360)) = ll + 1
	xK = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	xL = *I(p.Add(a, base.MemoryEA(m, v(u(xK)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 368, 4))) = xL
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ab, i(328), 4))), u(kY))
	xM = base.AtomicLoad32_8u(m, ab, i(356))
	if xM != 1 {
		goto fh
	}
	xN = 0
	base.AtomicStore32_8(m, ab, i(356), xN)
	xO = *I(p.Add(a, v(u(ab))+332))
	Fn57688(m, xO)
	a = m.M
	xP = m.ExcPending
	if xP != 0 {
		Y = f
		goto a
	}
	xQ = 0
	xR = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[2])) = xR + 1
fh:
	xS = *I(p.Add(a, u(ah)))
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(xS)), 36, 4)))
	if u(dX+50800016) < 50800000 {
		goto fi
	}
	lm = 0
	xT = 0
	dY = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if dY == xT {
		gl = lm
		goto aV
	}
	gd = *I(p.Add(a, base.MemoryEA(m, v(u(dY)), 4, 4)))
	ge = *I(p.Add(a, u(dY)))
	if gd != ge {
		goto fj
	}
	k1 = 0
fk:
	if k1 != 0 {
		k2 = dX
		goto aW
	}
	gl = lm
aV:
	if aL == 1 {
		goto fl
	}
	ln = 0
fm:
	le = aM
	lf = f
	lo = ln | gl | base.I64_extend_i32_u(aN)<<16 | base.I64_extend_i32_u(aC)
	goto ag
bt:
	AX = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, de, i(0), 8))), base.Ui64(j(1))))
	goto L
bs:
	AW = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, de, i(0), 8))), base.Ui64(j(1))))
	goto L
br:
	AV = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, de, i(0), 8))), base.Ui64(j(1))))
	goto L
bq:
	AU = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, de, i(0), 8))), base.Ui64(j(1))))
	goto L
aW:
	gl = base.I64_extend_i32_u(k2) << 48
	goto aV
fi:
	xV = base.I32_rem_u_s(-17-dX, i(127))
	k2 = xV + 1
	goto aW
fj:
	kZ = Fn9494(m, ge, dX, (gd-ge)>>2)
	a = m.M
	if kZ != 0 {
		goto fn
	}
	k0 = gd
fo:
	xU = *I(p.Add(a, v(u(dY))+4))
	k1 = base.B2i32(k0 != xU)
	goto fk
fn:
	k0 = kZ
	goto fo
fl:
	ln = 36028797018963968
	goto fm
ff:
	A3 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, df, i(0), 8))), base.Ui64(j(1))))
	goto P
fe:
	A2 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, df, i(0), 8))), base.Ui64(j(1))))
	goto P
fd:
	A1 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, df, i(0), 8))), base.Ui64(j(1))))
	goto P
fc:
	A0 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, df, i(0), 8))), base.Ui64(j(1))))
	goto P
bv:
	la = 22346
	yl = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if gg == yl {
		goto fp
	}
	lb = 257851
fq:
	if u(gg+51200015) < 399999 {
		goto fr
	}
	lc = lb
fs:
	ld = lc
	goto bw
fp:
	lb = la
	goto fq
fr:
	lc = la
	goto fs
}
func Fn59135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var fB, nv, g, nw, ae, nx, fC, ny, bi, o, nz, cA, nA, e, cB, nB i
	var fD, nC, fE, fF, nD, cC, af, c, ag, f, cD, nE, fG, fH, fI, cE i
	var nF, fJ, aF, fK, bj, nG, cF, nH, fL, fM, fN, cG, nI, fO, bk, fP i
	var nJ, aG, cH, nK, nL, nM, fQ, cI, nN, fR, fS, fT, cJ, nO, fU, nP i
	var ah, fV, fW, bl, nQ, nR, nS, fX, fY, fZ, nT, bm, f0, nU, nV, f1 i
	var f2, bn, f3, f4, nW, cK, nX, f5, f6, f7, cL, nY, f8, cM, cN, nZ i
	var f9, ga, gb, cO, n0, gc, n1, cP, A, gd, ge, z, cQ, aH, n2, n3 i
	var gf, n4, n5, n6, cR, n7, gg, gh, gi, cS, n8, gj, n9, oa, ob, cT i
	var oc, gk, gl, gm, cU, od, gn, oe, gp, aI, of, cV, og, gq, gr, gs i
	var cW, oh, gt, oi, oj, cX, ok, gu, gv, gw, cY, ol, gx, cZ, om, gy i
	var gz, gA, c0, on, gB, bo, c1, aJ, c2, oo, gC, gD, gE, c3, op, gF i
	var oq, c4, or, gG, gH, gI, c5, os, gJ, ot, bp, c6, ou, gK, C, gL i
	var gM, gN, n, c7, ov, ow, ox, oy, oz, gO, oA, oB, oC, bq, oD, oE i
	var oF, oG, gP, gQ, br, c8, c9, gR, da, r, oH, oI, oJ, oK, oL, gS i
	var oM, oN, oO, bs, oP, oQ, oR, oS, db, dc, dd, oT, gT, gU, gV, de i
	var oU, gW, oV, df, gX, oW, oX, oY, oZ, o0, ai, gY, gZ, bt, o1, o2 i
	var o3, g0, g1, g2, o4, bu, g3, o5, o6, g4, g5, bv, g6, g7, o7, o8 i
	var o9, g8, bw, g9, dg, dh, ha, P, K, di, pa, pb, hb, hc, pc, bx i
	var hd, pd, pe, aj, he, hf, by, pf, pg, ph, hg, hh, hi, pi, bz, pj i
	var pk, hj, hk, hl, bA, hm, hn, pl, aK, pm, pn, po, ho, hp, pp, pq i
	var aL, hq, aM, Q, hr, pr, L, dj, ps, pt, dk, bB, pu, pv, hs, ht i
	var pw, aN, hu, px, py, ak, hv, hw, bC, pz, pA, pB, hx, hy, hz, pC i
	var bD, pD, pE, hA, hB, hC, bE, hD, hE, pF, aO, dl, pG, hF, hG, hH i
	var dm, pH, hI, pI, dn, pJ, pK, pL, do, pM, hJ, hK, hL, dp, pN, hM i
	var bF, pO, N, hN, pP, pQ, pR, pS, pT, al, hO, hP, bG, pU, pV, pW i
	var hQ, hR, hS, pX, bH, pY, pZ, hT, hU, hV, bI, hW, hX, p0, bJ, dq i
	var p1, hY, hZ, h0, dr, p2, h1, p3, h2, ds, p4, O, h3, p5, p6, p7 i
	var p8, dt, p9, h4, h5, h6, du, qa, h7, qb, am, h8, h9, bK, qc, qd i
	var qe, ia, ib, ic, qf, bL, qg, qh, id, ie, ig, bM, ih, ii, qi, bN i
	var qj, aP, qk, ql, ij, ik, aQ, il, dv, dw, im, qm, in, io, x, dx i
	var ip, qn, qo, iq, aR, ir, bO, is, an, it, qp, dy, dz, bP, iu, ao i
	var aS, iv, iw, aT, bQ, dA, bR, qq, dB, qr, ix, iy, iz, dC, qs, iA i
	var aU, iB, l, qt, iC, qu, qv, qw, aV, aW, iD, iE, D, bS, iF, qx i
	var iG, qy, qz, dD, iH, iI, iJ, iK, qA, iL, qB, qC, aX, aY, qD, dE i
	var qE, iM, iN, iO, dF, qF, iP, dG, qG, iQ, iR, dH, qH, iS, dI, dJ i
	var dK, dL, iT, iU, iV, qI, qJ, iW, iX, iY, dM, qK, bT, qL, iZ, qM i
	var dN, qN, i0, i1, i2, dO, qO, i3, i4, dP, qP, i5, i6, i7, dQ, qQ i
	var i8, y, dR, i9, qR, qS, ja, aZ, jb, bU, jc, ap, jd, qT, dS, dT i
	var bV, je, aq, a0, jf, jg, a1, bW, dU, bX, dV, jh, qU, qV, ji, a2 i
	var jj, bY, jk, ar, jl, qW, dW, dX, bZ, jm, as, a3, jn, jo, a4, b0 i
	var dY, b1, qX, qY, dZ, qZ, jp, jq, jr, d0, q0, js, jt, d1, q1, ju i
	var jv, jw, d2, q2, jx, jy, d3, d4, q3, q4, q5, jz, q6, q7, d5, q8 i
	var jA, jB, jC, d6, q9, jD, jE, ra, rb, d7, jF, d8, d9, ea, eb, jG i
	var jH, jI, rc, rd, re, jJ, ec, jK, rf, jL, jM, jN, jO, rg, jP, rh i
	var ri, jQ, jR, jS, ed, jT, rj, rk, jU, at, jV, jW, b2, rl, rm, rn i
	var jX, jY, jZ, ro, b3, rp, rq, j0, j1, j2, b4, j3, j4, rr, au, j5 i
	var ee, j6, rs, j7, j8, j9, ka, rt, ru, kb, rv, b5, kc, ef, rw, rx i
	var ry, av, kd, ke, b6, rz, rA, rB, kf, kg, kh, rC, b7, rD, rE, ki i
	var kj, kk, b8, kl, km, rF, R, eg, rG, kn, ko, kp, eh, rH, kq, kr i
	var rI, ks, rJ, aw, kt, ku, b9, rK, rL, rM, kv, kw, kx, rN, ca, rO i
	var rP, ky, kz, kA, cb, kB, kC, rQ, ax, rR, ay, kD, kE, cc, rS, rT i
	var rU, kF, kG, kH, rV, cd, rW, rX, kI, kJ, kK, ce, kL, kM, rY, cf i
	var rZ, ei, r0, kN, kO, kP, ej, r1, kQ, kR, r2, ek, r3, kS, kT, kU i
	var el, r4, kV, r5, em, r6, kW, kX, kY, en, r7, kZ, k0, r8, r9, sa i
	var eo, sb, k1, k2, k3, ep, sc, k4, a5, k5, S, eq, sd, k6, k7, k8 i
	var er, se, k9, sf, es, sg, la, lb, lc, et, sh, ld, V, le, si, sj i
	var sk, eu, sl, sm, sn, so, ev, sp, lf, lg, lh, ew, sq, li, sr, ex i
	var ss, lj, lk, ll, ey, st, lm, W, ln, su, sv, sw, ez, sx, sy, sz i
	var eA, sA, lo, lp, lq, eB, sB, lr, sC, eC, sD, ls, lt, lu, eD, sE i
	var lv, lw, lx, X, ly, sF, sG, sH, eE, sI, sJ, sK, lz, lA, eF, sL i
	var lB, lC, lD, eG, sM, lE, eH, sN, lF, lG, lH, eI, sO, lI, sP, sQ i
	var eJ, sR, lJ, lK, lL, eK, sS, lM, sT, sU, sV, eL, sW, lN, lO, lP i
	var eM, sX, lQ, a6, lR, Y, eN, a7, eO, sY, lS, lT, lU, eP, sZ, lV i
	var s0, eQ, s1, lW, lX, lY, eR, s2, lZ, a8, l4, Z, eS, s3, l5, l6 i
	var l7, eT, s4, l8, cg, l9, eU, s5, s6, s7, eV, s8, ma, mb, mc, eW i
	var s9, md, a9, me, q, ta, mf, tb, tc, td, ch, te, eX, tf, mg, mh i
	var mi, eY, tg, mj, th, eZ, ti, mk, ml, mm, e0, tj, mn, tk, e1, tl i
	var mo, mp, mq, e2, tm, mr, ba, ms, s, tn, mt, to, tp, tq, ci, tr i
	var e3, ts, mu, mv, mw, e4, tt, mx, tu, tv, e5, tw, my, mz, mA, e6 i
	var tx, mB, d, ty, mC, bb, tz, mD i
	var mE, t, az, w, cj, tA, e7, tB, mF, mG, tC, tD, tE, tF, tG, tH j
	var E, ck, mH, mI, tI, tJ, e8, tK, mJ, e9, tL, tM, mK, tN, tO, tP j
	var fa, tQ, tR, mL, tS, mM, mN, fb, tT, mO, mP, mQ, tU, tV, mR, aa j
	var fc, tW, mS, mT, tX, mU, fd, mV, mW, tY, tZ, mX, mY, fe, mZ, t0 j
	var m0, ff, fg, m1, m2, t1, t2, t3, t4, t5, t6, m3, t7, m4, t8, t9 j
	var aA, ua, F, ub, bc, fh, ab, uc, ud, ue, uf, ug, uh, ui, uj, uk j
	var ul, m5, um, un, aB, uo, G, up, bd, fi, ac, uq, ur, us, ut, uu j
	var uv, uw, ux, uy, uz, uA, uB, uC, uD, uE, cl, m6, fj, cm, uF, fk j
	var uG, uH, uI, uJ, uK, uL, uM, uN, uO, uP, uQ, uR, uS, uT, m7, uU j
	var m8, uV, uW, cn, m9, fl, co, na, fm, uX, cp, aC, fn, nb, be, fo j
	var nc, fp, nd, ne, nf, cq, uY, uZ, u0, ng, u1, fq, nh, u2, ni, u3 j
	var nj, u4, u5, u6, nk, u7, fr, nl, u8, u9, va, vb, vc, vd, ve, vf j
	var vg, cr, vh, fs, vi, bf, vj, bg, nm, cs, vk, ft, vl, ct, vm, fu j
	var vn, cu, vo, fv, vp, cv, vq, fw, vr, vs, vt, nn, vu, no, np, cw j
	var vv, fx, vw, cx, vx, aD, nq, nr, ad, aE, vy, ns, fy, bh, nt, cy j
	var vz, fz, vA, nu, vB, vC, cz, vD, fA, vE, vF j
	_, _ = ov, oH
	fB = 0
	nv = m.G0
	g = nv - 80
	m.G0 = g
	nw = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if fB < nw {
		goto R
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	nx = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 16, 4)))
	fC = i(*H(p.Add(a, base.MemoryEA(m, v(u(ae)), 24, 2))))
	if fC&17 != 0 {
		bi = fB
		goto S
	}
	if fC&2 == 0 {
		goto aZ
	}
	bi = ae + 26
S:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(nx)), 16, 4)))
	nz = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = nz
	cA = *I(p.Add(a, v(u(ae))+84))
	nA = *I(p.Add(a, v(u(l0))+16))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(nA)), 48, 4)))
	cB = Fn59136(m, l0)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto b
	}
	fD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	if fD < 1 {
		goto a0
	}
	*I(p.Add(a, u(l3))) = fD
R:
	m.G0 = g + 80
	return
aZ:
	ny = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 36, 4)))
	bi = ny
	goto S
b:
	return
a0:
	*J(p.Add(a, base.MemoryEA(m, v(u(cB)), 8, 8))) = 0
	mE = base.I64_extend_i32_s(l1)
	*J(p.Add(a, u(cB))) = mE
	nC = *I(p.Add(a, v(u(l0))+4))
	fE = *I(p.Add(a, base.MemoryEA(m, v(u(nC)), 104, 4)))
	if fE < 1 {
		goto T
	}
	fF = fE << 3
	if fF == 0 {
		goto T
	}
	nD = *I(p.Add(a, v(u(l0))+156))
	base.MemoryFill(m, nD, i(0), fF)
T:
	cC = e + -2
	af = e + -4
	c = cB
a1:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	az = *J(p.Add(a, base.MemoryEA(m, v(u(o+base.I32_wrap_i64(t)<<3)), 0, 8)))
	w = t + 1
	*J(p.Add(a, v(u(c))+8)) = w
	ag = base.I32_wrap_i64(az)
	f = ag & 16777215
	switch i(u(ag)>>24) + -1 {
	case 0:
		goto a2
	case 1:
		goto a3
	case 2:
		goto a4
	case 3:
		goto a5
	default:
		mC = 5
	case 5:
		goto a6
	case 6:
		d = c
		goto a
	case 7:
		goto a7
	case 8:
		goto a8
	case 9:
		goto a9
	case 10:
		goto ba
	case 11:
		goto bb
	case 12:
		goto bc
	case 13:
		bb = c
		goto j
	case 14:
		goto bd
	case 15:
		goto be
	case 16:
		goto bf
	case 17:
		goto bg
	case 18:
		goto bh
	case 19:
		goto bi
	case 20:
		goto bj
	case 21:
		goto bk
	case 22:
		goto bl
	case 23:
		goto bm
	case 24:
		goto bn
	case 25:
		goto bo
	case 26:
		goto bp
	case 27:
		goto bq
	case 28:
		goto br
	case 29:
		goto bs
	case 31:
		goto bt
	case 32:
		goto bu
	case 33:
		goto bv
	case 34:
		goto bw
	case 35:
		goto bx
	case 36:
		goto by
	case 37:
		goto bz
	case 38:
		goto bA
	case 39:
		goto bB
	case 40:
		goto bC
	case 41:
		goto bD
	case 42:
		goto bE
	case 43:
		goto bF
	case 44:
		goto bG
	case 45:
		goto bH
	case 46:
		goto bI
	case 47:
		goto bJ
	case 48:
		goto bK
	case 49:
		goto bL
	case 50:
		goto bM
	case 51:
		goto bN
	case 52:
		goto bO
	case 53:
		goto bP
	case 54:
		goto bQ
	case 55:
		goto bR
	case 56:
		goto bS
	case 57:
		goto bT
	}
bU:
	*I(p.Add(a, u(l3))) = mC
	bb = c
j:
	tz = 0
	*B(p.Add(a, v(u(l0))+106)) = b(tz)
	mD = bb
bV:
	*I(p.Add(a, v(u(l0))+152)) = mD
	goto R
U:
	mC = 66321
	goto bU
a:
	ty = *I(p.Add(a, u(l3)))
	if ty < 1 {
		c = d
		goto a1
	}
	bb = d
	goto j
bO:
	vF = *J(p.Add(a, u(c)))
	tu = Fn59140(m, l0, vF, l3)
	a = m.M
	tv = m.ExcPending
	if tv != 0 {
		goto b
	}
	if tu != base.B2i32(f != 0) {
		d = c
		goto a
	}
	e5 = *I(p.Add(a, v(u(l0))+148))
	tw = *I(p.Add(a, base.MemoryEA(m, v(u(e5)), 4, 4)))
	my = *I(p.Add(a, v(u(l0))+32))
	mz = tw - my
	mA = 0
	if mA < mz {
		goto bW
	}
	e6 = mA
bX:
	*I(p.Add(a, v(u(e5))+4)) = e6
	tx = *I(p.Add(a, base.MemoryEA(m, v(u(e5)), 16, 4)))
	mB = 3
	d = tx + e6<<(uint(mB)%32) - my<<(uint(mB)%32)
	goto a
bk:
	cz = *J(p.Add(a, u(c)))
	vD = *J(p.Add(a, v(u(l0))+96))
	if cz < vD {
		goto bY
	}
	tk = 1
	*B(p.Add(a, v(u(l0))+144)) = b(tk)
	e1 = *I(p.Add(a, v(u(l0))+148))
	tl = *I(p.Add(a, base.MemoryEA(m, v(u(e1)), 4, 4)))
	mo = *I(p.Add(a, v(u(l0))+32))
	mp = tl - mo
	mq = 0
	if mq < mp {
		goto bZ
	}
	e2 = mq
b0:
	*I(p.Add(a, v(u(e1))+4)) = e2
	tm = *I(p.Add(a, base.MemoryEA(m, v(u(e1)), 16, 4)))
	mr = 3
	d = tm + e2<<(uint(mr)%32) - mo<<(uint(mr)%32)
	goto a
bf:
	nu = *J(p.Add(a, u(c)))
	th = i(*B(p.Add(a, v(u(l0))+106)))
	if th == 0 {
		goto b1
	}
	vB = *J(p.Add(a, v(u(l0))+120))
	if nu != vB {
		goto V
	}
	d = c
	goto a
bR:
	cy = *J(p.Add(a, u(c)))
	vz = *J(p.Add(a, v(u(l0))+96))
	if cy < vz {
		goto b2
	}
	s7 = 1
	*B(p.Add(a, v(u(l0))+144)) = b(s7)
	eV = *I(p.Add(a, v(u(l0))+148))
	s8 = *I(p.Add(a, base.MemoryEA(m, v(u(eV)), 4, 4)))
	ma = *I(p.Add(a, v(u(l0))+32))
	mb = s8 - ma
	mc = 0
	if mc < mb {
		goto b3
	}
	eW = mc
b4:
	*I(p.Add(a, v(u(eV))+4)) = eW
	s9 = *I(p.Add(a, base.MemoryEA(m, v(u(eV)), 16, 4)))
	md = 3
	d = s9 + eW<<(uint(md)%32) - ma<<(uint(md)%32)
	goto a
bS:
	cx = *J(p.Add(a, u(c)))
	vx = *J(p.Add(a, v(u(l0))+96))
	if cx < vx {
		goto b5
	}
	s0 = 1
	*B(p.Add(a, v(u(l0))+144)) = b(s0)
	eQ = *I(p.Add(a, v(u(l0))+148))
	s1 = *I(p.Add(a, base.MemoryEA(m, v(u(eQ)), 4, 4)))
	lW = *I(p.Add(a, v(u(l0))+32))
	lX = s1 - lW
	lY = 0
	if lY < lX {
		goto b6
	}
	eR = lY
b7:
	*I(p.Add(a, v(u(eQ))+4)) = eR
	s2 = *I(p.Add(a, base.MemoryEA(m, v(u(eQ)), 16, 4)))
	lZ = 3
	d = s2 + eR<<(uint(lZ)%32) - lW<<(uint(lZ)%32)
	goto a
bT:
	cw = *J(p.Add(a, u(c)))
	vv = *J(p.Add(a, v(u(l0))+96))
	if cw < vv {
		goto b8
	}
	sV = 1
	*B(p.Add(a, v(u(l0))+144)) = b(sV)
	eL = *I(p.Add(a, v(u(l0))+148))
	sW = *I(p.Add(a, base.MemoryEA(m, v(u(eL)), 4, 4)))
	lN = *I(p.Add(a, v(u(l0))+32))
	lO = sW - lN
	lP = 0
	if lP < lO {
		goto b9
	}
	eM = lP
ca:
	*I(p.Add(a, v(u(eL))+4)) = eM
	sX = *I(p.Add(a, base.MemoryEA(m, v(u(eL)), 16, 4)))
	lQ = 3
	d = sX + eM<<(uint(lQ)%32) - lN<<(uint(lQ)%32)
	goto a
bh:
	nn = *J(p.Add(a, u(c)))
	vu = *J(p.Add(a, v(u(l0))+96))
	if nn < vu {
		goto cb
	}
	sQ = 1
	*B(p.Add(a, v(u(l0))+144)) = b(sQ)
	eJ = *I(p.Add(a, v(u(l0))+148))
	sR = *I(p.Add(a, base.MemoryEA(m, v(u(eJ)), 4, 4)))
	lJ = *I(p.Add(a, v(u(l0))+32))
	lK = sR - lJ
	lL = 0
	if lL < lK {
		goto cc
	}
	eK = lL
cd:
	*I(p.Add(a, v(u(eJ))+4)) = eK
	sS = *I(p.Add(a, base.MemoryEA(m, v(u(eJ)), 16, 4)))
	lM = 3
	d = sS + eK<<(uint(lM)%32) - lJ<<(uint(lM)%32)
	goto a
bi:
	vs = *J(p.Add(a, u(c)))
	vt = *J(p.Add(a, v(u(l0))+64))
	if vt <= vs {
		goto ce
	}
	eH = *I(p.Add(a, v(u(l0))+148))
	sN = *I(p.Add(a, base.MemoryEA(m, v(u(eH)), 4, 4)))
	lF = *I(p.Add(a, v(u(l0))+32))
	lG = sN - lF
	lH = 0
	if lH < lG {
		goto cf
	}
	eI = lH
cg:
	*I(p.Add(a, v(u(eH))+4)) = eI
	sO = *I(p.Add(a, base.MemoryEA(m, v(u(eH)), 16, 4)))
	lI = 3
	d = sO + eI<<(uint(lI)%32) - lF<<(uint(lI)%32)
	goto a
a9:
	cv = *J(p.Add(a, u(c)))
	vq = *J(p.Add(a, v(u(l0))+96))
	if cv < vq {
		goto ch
	}
	sC = 1
	*B(p.Add(a, v(u(l0))+144)) = b(sC)
	eC = *I(p.Add(a, v(u(l0))+148))
	sD = *I(p.Add(a, base.MemoryEA(m, v(u(eC)), 4, 4)))
	ls = *I(p.Add(a, v(u(l0))+32))
	lt = sD - ls
	lu = 0
	if lu < lt {
		goto ci
	}
	eD = lu
cj:
	*I(p.Add(a, v(u(eC))+4)) = eD
	sE = *I(p.Add(a, base.MemoryEA(m, v(u(eC)), 16, 4)))
	lv = 3
	d = sE + eD<<(uint(lv)%32) - ls<<(uint(lv)%32)
	goto a
bK:
	cu = *J(p.Add(a, u(c)))
	vo = *J(p.Add(a, v(u(l0))+96))
	if cu < vo {
		goto ck
	}
	sr = 1
	*B(p.Add(a, v(u(l0))+144)) = b(sr)
	ex = *I(p.Add(a, v(u(l0))+148))
	ss = *I(p.Add(a, base.MemoryEA(m, v(u(ex)), 4, 4)))
	lj = *I(p.Add(a, v(u(l0))+32))
	lk = ss - lj
	ll = 0
	if ll < lk {
		goto cl
	}
	ey = ll
cm:
	*I(p.Add(a, v(u(ex))+4)) = ey
	st = *I(p.Add(a, base.MemoryEA(m, v(u(ex)), 16, 4)))
	lm = 3
	d = st + ey<<(uint(lm)%32) - lj<<(uint(lm)%32)
	goto a
ba:
	ct = *J(p.Add(a, u(c)))
	vm = *J(p.Add(a, v(u(l0))+96))
	if ct < vm {
		goto cn
	}
	sf = 1
	*B(p.Add(a, v(u(l0))+144)) = b(sf)
	es = *I(p.Add(a, v(u(l0))+148))
	sg = *I(p.Add(a, base.MemoryEA(m, v(u(es)), 4, 4)))
	la = *I(p.Add(a, v(u(l0))+32))
	lb = sg - la
	lc = 0
	if lc < lb {
		goto co
	}
	et = lc
cp:
	*I(p.Add(a, v(u(es))+4)) = et
	sh = *I(p.Add(a, base.MemoryEA(m, v(u(es)), 16, 4)))
	ld = 3
	d = sh + et<<(uint(ld)%32) - la<<(uint(ld)%32)
	goto a
bb:
	cs = *J(p.Add(a, u(c)))
	vk = *J(p.Add(a, v(u(l0))+96))
	if cs < vk {
		goto cq
	}
	sa = 1
	*B(p.Add(a, v(u(l0))+144)) = b(sa)
	eo = *I(p.Add(a, v(u(l0))+148))
	sb = *I(p.Add(a, base.MemoryEA(m, v(u(eo)), 4, 4)))
	k1 = *I(p.Add(a, v(u(l0))+32))
	k2 = sb - k1
	k3 = 0
	if k3 < k2 {
		goto cr
	}
	ep = k3
cs:
	*I(p.Add(a, v(u(eo))+4)) = ep
	sc = *I(p.Add(a, base.MemoryEA(m, v(u(eo)), 16, 4)))
	k4 = 3
	d = sc + ep<<(uint(k4)%32) - k1<<(uint(k4)%32)
	goto a
bj:
	bf = *J(p.Add(a, u(c)))
	vj = *J(p.Add(a, v(u(l0))+96))
	if bf < vj {
		goto ct
	}
	r5 = 1
	*B(p.Add(a, v(u(l0))+144)) = b(r5)
	em = *I(p.Add(a, v(u(l0))+148))
	r6 = *I(p.Add(a, base.MemoryEA(m, v(u(em)), 4, 4)))
	kW = *I(p.Add(a, v(u(l0))+32))
	kX = r6 - kW
	kY = 0
	if kY < kX {
		goto cu
	}
	en = kY
cv:
	*I(p.Add(a, v(u(em))+4)) = en
	r7 = *I(p.Add(a, base.MemoryEA(m, v(u(em)), 16, 4)))
	kZ = 3
	d = r7 + en<<(uint(kZ)%32) - kW<<(uint(kZ)%32)
	goto a
bp:
	cr = *J(p.Add(a, u(c)))
	vh = *J(p.Add(a, v(u(l0))+96))
	if cr < vh {
		goto cw
	}
	rZ = 1
	*B(p.Add(a, v(u(l0))+144)) = b(rZ)
	ei = *I(p.Add(a, v(u(l0))+148))
	r0 = *I(p.Add(a, base.MemoryEA(m, v(u(ei)), 4, 4)))
	kN = *I(p.Add(a, v(u(l0))+32))
	kO = r0 - kN
	kP = 0
	if kP < kO {
		goto cx
	}
	ej = kP
cy:
	*I(p.Add(a, v(u(ei))+4)) = ej
	r1 = *I(p.Add(a, base.MemoryEA(m, v(u(ei)), 16, 4)))
	kQ = 3
	d = r1 + ej<<(uint(kQ)%32) - kN<<(uint(kQ)%32)
	goto a
bc:
	*J(p.Add(a, v(u(c))+8)) = az & 16777215
	d = c
	goto a
bd:
	rR = *I(p.Add(a, u(l3)))
	if 0 < rR {
		cf = c
		goto W
	}
	ay = *I(p.Add(a, v(u(l0))+148))
	kD = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	kE = *I(p.Add(a, v(u(l0))+32))
	cc = kD + kE
	if cc < 0 {
		goto cz
	}
	rS = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 4)))
	if cc <= rS {
		kG = cc
		kH = kD
		goto X
	}
cz:
	rT = Fn60656(m, ay, cc, l3)
	a = m.M
	rU = m.ExcPending
	if rU != 0 {
		goto b
	}
	if rT != 0 {
		goto cA
	}
	cd = 0
cB:
	rW = *I(p.Add(a, u(l3)))
	if rW < 1 {
		goto cC
	}
	*I(p.Add(a, u(l3))) = 66321
	cf = c
W:
	*J(p.Add(a, base.MemoryEA(m, v(u(cf)), 8, 8))) = az & 16777215
	d = cf
	goto a
bg:
	kr = 3
	rI = *I(p.Add(a, base.MemoryEA(m, v(u(o+-8+f<<(uint(kr)%32))), 0, 4)))
	ks = rI & 16777215
	vc = j(*I(p.Add(a, base.MemoryEA(m, v(u(c+ks<<(uint(kr)%32))), 16, 4))))
	vd = *J(p.Add(a, u(c)))
	if vd <= vc {
		d = c
		goto a
	}
	rJ = *I(p.Add(a, u(l3)))
	if 0 < rJ {
		ax = c
		goto Y
	}
	aw = *I(p.Add(a, v(u(l0))+148))
	kt = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	ku = *I(p.Add(a, v(u(l0))+32))
	b9 = kt + ku
	if b9 < 0 {
		goto cD
	}
	rK = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 4)))
	if b9 <= rK {
		kw = b9
		kx = kt
		goto Z
	}
cD:
	rL = Fn60656(m, aw, b9, l3)
	a = m.M
	rM = m.ExcPending
	if rM != 0 {
		goto b
	}
	if rL != 0 {
		goto cE
	}
	ca = 0
cF:
	rO = *I(p.Add(a, u(l3)))
	if rO < 1 {
		goto cG
	}
	*I(p.Add(a, u(l3))) = 66321
	ax = c
Y:
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 8))) = az & 16777215
	vf = *J(p.Add(a, u(ax)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ax+ks<<3)), 16, 8))) = vf
	d = ax
	goto a
bn:
	*J(p.Add(a, v(u(c))+8)) = t + 4
	kc = 3
	*J(p.Add(a, base.MemoryEA(m, v(u(c+f<<(uint(kc)%32))), 16, 8))) = 0
	ef = o + base.I32_wrap_i64(w)<<(uint(kc)%32)
	rw = *I(p.Add(a, base.MemoryEA(m, v(u(ef+16)), 0, 4)))
	rx = *I(p.Add(a, base.MemoryEA(m, v(u(ef+8)), 0, 4)))
	if rx != 0 {
		R = c
		goto r
	}
	ry = *I(p.Add(a, u(l3)))
	if 0 < ry {
		R = c
		goto r
	}
	u9 = *J(p.Add(a, base.MemoryEA(m, v(u(ef)), 0, 8)))
	av = *I(p.Add(a, v(u(l0))+148))
	kd = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	ke = *I(p.Add(a, v(u(l0))+32))
	b6 = kd + ke
	if b6 < 0 {
		goto cH
	}
	rz = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 4)))
	if b6 <= rz {
		kg = kd
		kh = b6
		goto aa
	}
cH:
	rA = Fn60656(m, av, b6, l3)
	a = m.M
	rB = m.ExcPending
	if rB != 0 {
		goto b
	}
	if rA != 0 {
		goto cI
	}
	b7 = 0
cJ:
	rD = *I(p.Add(a, u(l3)))
	if rD < 1 {
		goto cK
	}
	*I(p.Add(a, u(l3))) = 66321
	R = c
r:
	switch rw + 1 {
	case 0:
		goto cL
	case 1:
		goto cM
	default:
		d = R
		goto a
	}
bq:
	j5 = 3
	ee = o + f<<(uint(j5)%32)
	u6 = *J(p.Add(a, base.MemoryEA(m, v(u(ee)), 16, 8)))
	nk = *J(p.Add(a, base.MemoryEA(m, v(u(ee)), 24, 8)))
	j6 = c + 16
	rs = *I(p.Add(a, u(ee)))
	j7 = rs & 16777215
	j8 = j6 + j7<<(uint(j5)%32)
	u7 = *J(p.Add(a, base.MemoryEA(m, v(u(j8)), 0, 8)))
	fr = u7 + 1
	*J(p.Add(a, u(j8))) = fr
	j9 = base.I32_wrap_i64(nk)
	if j9 == -1 {
		goto cN
	}
	if v(nk&4294967295) <= v(fr) {
		d = c
		goto a
	}
cN:
	if fr < base.I64_extend32_s(u6) {
		goto cO
	}
	if j9 != -1 {
		goto cP
	}
	nl = *J(p.Add(a, u(c)))
	ka = j7<<3 + j6 + 8
	u8 = *J(p.Add(a, base.MemoryEA(m, v(u(ka)), 0, 8)))
	if nl == u8 {
		d = c
		goto a
	}
	*J(p.Add(a, u(ka))) = nl
cP:
	rt = Fn59138(m, l0, c, w, l3)
	a = m.M
	ru = m.ExcPending
	if ru != 0 {
		goto b
	}
	b5 = rt
ab:
	*J(p.Add(a, base.MemoryEA(m, v(u(b5)), 8, 8))) = base.I64_extend_i32_u(f + 4)
	d = b5
	goto a
bo:
	ni = t + 4
	*J(p.Add(a, v(u(c))+8)) = ni
	jQ = 16
	jR = 3
	jS = c + jQ + f<<(uint(jR)%32)
	*J(p.Add(a, base.MemoryEA(m, v(u(jS)), 0, 8))) = 0
	ed = o + base.I32_wrap_i64(w)<<(uint(jR)%32)
	u3 = *J(p.Add(a, base.MemoryEA(m, v(u(ed)), 0, 8)))
	nj = j(*U(p.Add(a, base.MemoryEA(m, v(u(ed+8)), 0, 4))))
	jT = *I(p.Add(a, base.MemoryEA(m, v(u(ed+jQ)), 0, 4)))
	if jT == -1 {
		goto cQ
	}
	if base.B2i32(nj == 0) == 0 {
		d = c
		goto a
	}
	if jT == 0 {
		au = c
		goto k
	}
	rj = *I(p.Add(a, u(l3)))
	if rj < 1 {
		goto ac
	}
	au = c
k:
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 8))) = u3&16777215 + 1
	d = au
	goto a
br:
	jJ = 3
	ec = o + f<<(uint(jJ)%32)
	u0 = *J(p.Add(a, base.MemoryEA(m, v(u(ec)), 16, 8)))
	ng = *J(p.Add(a, base.MemoryEA(m, v(u(ec)), 24, 8)))
	jK = c + 16
	rf = *I(p.Add(a, u(ec)))
	jL = rf & 16777215
	jM = jK + jL<<(uint(jJ)%32)
	u1 = *J(p.Add(a, base.MemoryEA(m, v(u(jM)), 0, 8)))
	fq = u1 + 1
	*J(p.Add(a, u(jM))) = fq
	jN = base.I32_wrap_i64(ng)
	if jN == -1 {
		goto cR
	}
	if v(ng&4294967295) <= v(fq) {
		d = c
		goto a
	}
cR:
	if base.I64_extend32_s(u0) <= fq {
		goto cS
	}
	*J(p.Add(a, v(u(c))+8)) = base.I64_extend_i32_u(f + 4)
	jO = *I(p.Add(a, v(u(l0))+232))
	*I(p.Add(a, v(u(l0))+232)) = jO + -1
	if 1 < jO {
		d = c
		goto a
	}
	Fn59137(m, l0, l3)
	a = m.M
	rg = m.ExcPending
	if rg != 0 {
		goto b
	}
	d = c
	goto a
bt:
	rd = *I(p.Add(a, v(u(l0))+156))
	re = *I(p.Add(a, v(u(l0))+148))
	uZ = j(*I(p.Add(a, base.MemoryEA(m, v(u(re)), 4, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(rd+f<<3)), 0, 8))) = uZ
	d = c
	goto a
bu:
	jE = *I(p.Add(a, v(u(l0))+148))
	ra = *I(p.Add(a, base.MemoryEA(m, v(u(jE)), 16, 4)))
	rb = *I(p.Add(a, v(u(l0))+156))
	d7 = 3
	jF = *I(p.Add(a, base.MemoryEA(m, v(u(rb+f<<(uint(d7)%32))), 0, 4)))
	d8 = *I(p.Add(a, v(u(l0))+32))
	d9 = ra + jF<<(uint(d7)%32) - d8<<(uint(d7)%32)
	if d9 == c {
		d = c
		goto a
	}
	if d8 < 1 {
		goto cT
	}
	ea = d9
	eb = c
	jG = d8
cU:
	uY = *J(p.Add(a, base.MemoryEA(m, v(u(eb)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ea)), 0, 8))) = uY
	jH = 8
	jI = jG + -1
	if jI != 0 {
		ea = ea + jH
		eb = eb + jH
		jG = jI
		goto cU
	}
cT:
	Fn60657(m, jE, jF)
	a = m.M
	rc = m.ExcPending
	if rc != 0 {
		goto b
	}
	d = d9
	goto a
bv:
	jt = c + f<<3
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(jt+16)), 0, 8)))
	if -1 < cp {
		goto cV
	}
	d1 = *I(p.Add(a, v(u(l0))+148))
	q1 = *I(p.Add(a, base.MemoryEA(m, v(u(d1)), 4, 4)))
	ju = *I(p.Add(a, v(u(l0))+32))
	jv = q1 - ju
	jw = 0
	if jw < jv {
		goto cW
	}
	d2 = jw
cX:
	*I(p.Add(a, v(u(d1))+4)) = d2
	q2 = *I(p.Add(a, base.MemoryEA(m, v(u(d1)), 16, 4)))
	jx = 3
	d = q2 + d2<<(uint(jx)%32) - ju<<(uint(jx)%32)
	goto a
bC:
	i4 = c + 16 + f<<3
	m7 = *J(p.Add(a, base.MemoryEA(m, v(u(i4)), 0, 8)))
	if -1 < m7 {
		goto cY
	}
	dP = *I(p.Add(a, v(u(l0))+148))
	qP = *I(p.Add(a, base.MemoryEA(m, v(u(dP)), 4, 4)))
	i5 = *I(p.Add(a, v(u(l0))+32))
	i6 = qP - i5
	i7 = 0
	if i7 < i6 {
		goto cZ
	}
	dQ = i7
c0:
	*I(p.Add(a, v(u(dP))+4)) = dQ
	qQ = *I(p.Add(a, base.MemoryEA(m, v(u(dP)), 16, 4)))
	i8 = 3
	d = qQ + dQ<<(uint(i8)%32) - i5<<(uint(i8)%32)
	goto a
bw:
	uT = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+f<<3)), 16, 8))) = uT
	d = c
	goto a
bx:
	*J(p.Add(a, v(u(c))+8)) = t + 2
	iZ = 3
	qM = *I(p.Add(a, base.MemoryEA(m, v(u(o+base.I32_wrap_i64(w)<<(uint(iZ)%32))), 0, 4)))
	uR = j(*I(p.Add(a, base.MemoryEA(m, v(u(c+qM&16777215<<(uint(iZ)%32))), 16, 4))))
	uS = *J(p.Add(a, u(c)))
	if uS <= uR {
		goto c1
	}
	*J(p.Add(a, v(u(c))+8)) = az & 16777215
	d = c
	goto a
by:
	qK = *I(p.Add(a, v(u(l0))+156))
	bT = qK + f<<3
	qL = *I(p.Add(a, v(u(l0))+148))
	uL = j(*I(p.Add(a, base.MemoryEA(m, v(u(qL)), 4, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 8))) = uL
	uM = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bT)), 8, 8))) = uM
	uN = *J(p.Add(a, v(u(l0))+88))
	*J(p.Add(a, base.MemoryEA(m, v(u(bT)), 16, 8))) = uN
	uO = *J(p.Add(a, v(u(l0))+96))
	*J(p.Add(a, base.MemoryEA(m, v(u(bT)), 24, 8))) = uO
	uP = *J(p.Add(a, v(u(l0))+72))
	*J(p.Add(a, v(u(l0))+88)) = uP
	uQ = *J(p.Add(a, v(u(l0))+80))
	*J(p.Add(a, v(u(l0))+96)) = uQ
	d = c
	goto a
bz:
	dG = *I(p.Add(a, v(u(l0))+148))
	qG = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 4, 4)))
	iQ = *I(p.Add(a, v(u(l0))+156))
	iR = f << 3
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(iQ+iR)), 0, 4)))
	if dH < qG {
		goto c2
	}
	iW = iQ
	iX = c
	iY = c
c3:
	dM = iW + iR
	uI = *J(p.Add(a, base.MemoryEA(m, v(u(dM)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(iY)), 0, 8))) = uI
	uJ = *J(p.Add(a, base.MemoryEA(m, v(u(dM)), 16, 8)))
	*J(p.Add(a, v(u(l0))+88)) = uJ
	uK = *J(p.Add(a, base.MemoryEA(m, v(u(dM)), 24, 8)))
	*J(p.Add(a, v(u(l0))+96)) = uK
	d = iX
	goto a
bA:
	cm = *J(p.Add(a, u(c)))
	uF = *J(p.Add(a, v(u(l0))+96))
	if uF <= cm {
		goto c4
	}
	fk = cm + 1
	*J(p.Add(a, u(c))) = fk
	aU = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(cm)<<1)), 0, 2))))
	if aU&64512 != 55296 {
		l = aU
		goto s
	}
	uG = *J(p.Add(a, v(u(l0))+96))
	if fk == uG {
		l = aU
		goto s
	}
	iB = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(fk)<<1)), 0, 2))))
	if iB&64512 != 56320 {
		l = aU
		goto s
	}
	*J(p.Add(a, u(c))) = cm + 2
	l = aU<<10 + iB + -56613888
s:
	if 55295 < u(l) {
		goto c5
	}
	qt = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>4)&268435454)), 11302144, 2))))
	aV = qt<<2 + l&31
l:
	aW = i(*H(p.Add(a, base.MemoryEA(m, v(u(aV<<1)), 11302144, 2))))
	if aW&8 != 0 {
		goto c6
	}
	if aW&2 == 0 {
		aX = l
		goto h
	}
	aY = l + base.I32_extend16_s(aW)>>7
m:
	if aY != f {
		goto ad
	}
	d = c
	goto a
bB:
	ql = *I(p.Add(a, base.MemoryEA(m, v(u(o+base.I32_wrap_i64(w)<<3)), 0, 4)))
	*J(p.Add(a, v(u(c))+8)) = t + 2
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 64, 8))) = 0
	*I(p.Add(a, v(u(g))+40)) = e
	uC = *J(p.Add(a, v(u(l0))+96))
	*J(p.Add(a, v(u(g))+56)) = uC
	uD = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(g))+48)) = uD
	ij = bi + f<<1
	ik = ql & 16777215
	aQ = 0
c7:
	if ik <= aQ {
		goto c8
	}
	il = 1
	dv = aQ + il
	dw = i(*H(p.Add(a, base.MemoryEA(m, v(u(ij+aQ<<(uint(il)%32))), 0, 2))))
	if dw&64512 != 55296 {
		goto t
	}
	if dv == ik {
		goto t
	}
	im = i(*H(p.Add(a, base.MemoryEA(m, v(u(ij+dv<<1)), 0, 2))))
	if im&64512 != 56320 {
		goto t
	}
	in = aQ + 2
	io = dw<<10 + im + -56613888
c9:
	x = g + 40
	dx = g + 64
	ip = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	if ip == 0 {
		goto da
	}
	qn = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 4)))
	qo = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	dy = ip
	dz = qn
	bP = qo
db:
	iu = 1
	ao = bP + iu
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4))) = ao
	aS = i(*H(p.Add(a, base.MemoryEA(m, v(u(dy+bP<<(uint(iu)%32))), 0, 2))))
	if aS&64512 != 55296 {
		aT = aS
		bQ = ao
		goto u
	}
	if ao == dz {
		aT = aS
		bQ = ao
		goto u
	}
	iv = i(*H(p.Add(a, base.MemoryEA(m, v(u(dy+ao<<1)), 0, 2))))
	if iv&64512 != 56320 {
		aT = aS
		bQ = ao
		goto u
	}
	iw = bP + 2
	*I(p.Add(a, v(u(x))+32)) = iw
	aT = aS<<10 + iv + -56613888
	bQ = iw
u:
	if bQ < dz {
		bR = aT
		goto ae
	}
	dA = aT
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(dx)), 0, 4))) = 0
	bR = dA
ae:
	if bR == io {
		aQ = in
		goto c7
	}
	if bR != -1 {
		goto ag
	}
	qq = 1
	*B(p.Add(a, v(u(l0))+144)) = b(qq)
ag:
	dB = *I(p.Add(a, v(u(l0))+148))
	qr = *I(p.Add(a, base.MemoryEA(m, v(u(dB)), 4, 4)))
	ix = *I(p.Add(a, v(u(l0))+32))
	iy = qr - ix
	iz = 0
	if iz < iy {
		goto dc
	}
	dC = iz
dd:
	*I(p.Add(a, v(u(dB))+4)) = dC
	qs = *I(p.Add(a, base.MemoryEA(m, v(u(dB)), 16, 4)))
	iA = 3
	d = qs + dC<<(uint(iA)%32) - ix<<(uint(iA)%32)
	goto a
bF:
	qj = *I(p.Add(a, v(u(l0))+156))
	aP = qj + f<<3
	qk = *I(p.Add(a, v(u(l0))+148))
	uw = j(*I(p.Add(a, base.MemoryEA(m, v(u(qk)), 4, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = uw
	ux = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 8))) = ux
	uy = *J(p.Add(a, v(u(l0))+88))
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 16, 8))) = uy
	uz = *J(p.Add(a, v(u(l0))+96))
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 24, 8))) = uz
	uA = *J(p.Add(a, v(u(l0))+40))
	*J(p.Add(a, v(u(l0))+88)) = uA
	uB = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(l0))+96)) = uB
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 32, 8))) = -1
	d = c
	goto a
bG:
	m5 = t + 2
	*J(p.Add(a, v(u(c))+8)) = m5
	ds = 3
	um = *J(p.Add(a, base.MemoryEA(m, v(u(o+base.I32_wrap_i64(w)<<(uint(ds)%32))), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = t + 3
	un = *J(p.Add(a, base.MemoryEA(m, v(u(o+base.I32_wrap_i64(m5)<<(uint(ds)%32))), 0, 8)))
	p4 = *I(p.Add(a, v(u(l0))+156))
	O = p4 + f<<(uint(ds)%32)
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 32, 8)))
	if -1 < aB {
		goto de
	}
	uo = *J(p.Add(a, u(c)))
	G = uo - base.I64_extend32_s(um)
	*J(p.Add(a, v(u(O))+32)) = G
	if G < 1 {
		goto ah
	}
	up = *J(p.Add(a, v(u(l0))+24))
	if up <= G {
		goto ah
	}
	h3 = e + base.I32_wrap_i64(G)<<1
	p5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(h3)), 0, 2))))
	if p5&64512 != 56320 {
		ac = G
		goto d
	}
	p6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(h3+-2)), 0, 2))))
	if p6&64512 != 55296 {
		ac = G
		goto d
	}
	fi = G + -1
df:
	*J(p.Add(a, v(u(O))+32)) = fi
	ac = fi
d:
	uq = *J(p.Add(a, u(c)))
	if uq-base.I64_extend32_s(un) <= ac {
		goto dg
	}
ai:
	ur = *J(p.Add(a, v(u(O))+16))
	*J(p.Add(a, v(u(l0))+88)) = ur
	us = *J(p.Add(a, v(u(O))+24))
	*J(p.Add(a, v(u(l0))+96)) = us
	dt = *I(p.Add(a, v(u(l0))+148))
	p9 = *I(p.Add(a, base.MemoryEA(m, v(u(dt)), 4, 4)))
	h4 = *I(p.Add(a, v(u(l0))+32))
	h5 = p9 - h4
	h6 = 0
	if h6 < h5 {
		goto dh
	}
	du = h6
di:
	*I(p.Add(a, v(u(dt))+4)) = du
	qa = *I(p.Add(a, base.MemoryEA(m, v(u(dt)), 16, 4)))
	h7 = 3
	d = qa + du<<(uint(h7)%32) - h4<<(uint(h7)%32)
	goto a
bH:
	ui = *J(p.Add(a, u(c)))
	uj = *J(p.Add(a, v(u(l0))+96))
	if ui == uj {
		goto dj
	}
	dq = *I(p.Add(a, v(u(l0))+148))
	p1 = *I(p.Add(a, base.MemoryEA(m, v(u(dq)), 4, 4)))
	hY = *I(p.Add(a, v(u(l0))+32))
	hZ = p1 - hY
	h0 = 0
	if h0 < hZ {
		goto dk
	}
	dr = h0
dl:
	*I(p.Add(a, v(u(dq))+4)) = dr
	p2 = *I(p.Add(a, base.MemoryEA(m, v(u(dq)), 16, 4)))
	h1 = 3
	d = p2 + dr<<(uint(h1)%32) - hY<<(uint(h1)%32)
	goto a
bI:
	m3 = t + 2
	*J(p.Add(a, v(u(c))+8)) = m3
	bF = 3
	t7 = *J(p.Add(a, base.MemoryEA(m, v(u(o+base.I32_wrap_i64(w)<<(uint(bF)%32))), 0, 8)))
	m4 = t + 3
	*J(p.Add(a, v(u(c))+8)) = m4
	t8 = *J(p.Add(a, base.MemoryEA(m, v(u(o+base.I32_wrap_i64(m3)<<(uint(bF)%32))), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = t + 4
	t9 = *J(p.Add(a, base.MemoryEA(m, v(u(o+base.I32_wrap_i64(m4)<<(uint(bF)%32))), 0, 8)))
	pO = *I(p.Add(a, v(u(l0))+156))
	N = pO + f<<(uint(bF)%32)
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 32, 8)))
	if -1 < aA {
		goto dm
	}
	ua = *J(p.Add(a, u(c)))
	F = ua - base.I64_extend32_s(t7)
	*J(p.Add(a, v(u(N))+32)) = F
	if F < 1 {
		goto aj
	}
	ub = *J(p.Add(a, v(u(l0))+24))
	if ub <= F {
		goto aj
	}
	hN = e + base.I32_wrap_i64(F)<<1
	pP = i(*H(p.Add(a, base.MemoryEA(m, v(u(hN)), 0, 2))))
	if pP&64512 != 56320 {
		ab = F
		goto e
	}
	pQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(hN+-2)), 0, 2))))
	if pQ&64512 != 55296 {
		ab = F
		goto e
	}
	fh = F + -1
dn:
	*J(p.Add(a, v(u(N))+32)) = fh
	ab = fh
e:
	uc = *J(p.Add(a, u(c)))
	if uc-base.I64_extend32_s(t8) <= ab {
		goto do
	}
ak:
	ud = *J(p.Add(a, v(u(N))+16))
	*J(p.Add(a, v(u(l0))+88)) = ud
	ue = *J(p.Add(a, v(u(N))+24))
	*J(p.Add(a, v(u(c))+8)) = t9 & 16777215
	*J(p.Add(a, v(u(l0))+96)) = ue
	d = c
	goto a
bJ:
	t3 = *J(p.Add(a, u(c)))
	t4 = *J(p.Add(a, v(u(l0))+96))
	if t3 == t4 {
		goto dp
	}
	dl = *I(p.Add(a, v(u(l0))+148))
	pG = *I(p.Add(a, base.MemoryEA(m, v(u(dl)), 4, 4)))
	hF = *I(p.Add(a, v(u(l0))+32))
	hG = pG - hF
	hH = 0
	if hH < hG {
		goto dq
	}
	dm = hH
dr:
	*I(p.Add(a, v(u(dl))+4)) = dm
	pH = *I(p.Add(a, base.MemoryEA(m, v(u(dl)), 16, 4)))
	hI = 3
	d = pH + dm<<(uint(hI)%32) - hF<<(uint(hI)%32)
	goto a
bL:
	pm = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 4, 4)))
	if pm <= f {
		ho = 0
		goto ds
	}
	pn = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 12, 4)))
	po = *I(p.Add(a, base.MemoryEA(m, v(u(pn+f<<2)), 0, 4)))
	ho = po
ds:
	mX = *J(p.Add(a, u(c)))
	hp = base.I32_wrap_i64(mX)
	mY = *J(p.Add(a, v(u(l0))+96))
	if base.I64_extend32_s(mX) < mY {
		goto dt
	}
	ht = hp
du:
	pw = 1
	*B(p.Add(a, v(u(l0))+144)) = b(pw)
	aN = ht
n:
	fg = *J(p.Add(a, v(u(c))+8))
	m1 = *J(p.Add(a, u(c)))
	m2 = base.I64_extend_i32_s(aN)
	if m1 != m2 {
		goto dv
	}
	*J(p.Add(a, v(u(c))+8)) = fg + 1
	d = c
	goto a
bN:
	if ag&1 == 0 {
		goto dw
	}
	o8 = 1
	*B(p.Add(a, v(u(l0))+144)) = b(o8)
	o9 = *I(p.Add(a, v(u(l0))+96))
	bx = o9
v:
	mV = *J(p.Add(a, u(c)))
	mW = base.I64_extend_i32_s(bx)
	if mV != mW {
		goto dx
	}
	*J(p.Add(a, v(u(c))+8)) = t + 2
	d = c
	goto a
bM:
	mR = j(*I(p.Add(a, base.MemoryEA(m, v(u(c+f<<3)), 16, 4))))
	aa = *J(p.Add(a, u(c)))
	if mR == aa {
		d = c
		goto a
	}
	fc = aa + -1
	*J(p.Add(a, u(c))) = fc
	df = e + base.I32_wrap_i64(fc)<<1
	gX = i(*H(p.Add(a, base.MemoryEA(m, v(u(df)), 0, 2))))
	if aa < 2 {
		goto al
	}
	if gX&-1024&65535 != 56320 {
		goto al
	}
	oW = i(*H(p.Add(a, base.MemoryEA(m, v(u(af+base.I32_wrap_i64(aa)<<1)), 0, 2))))
	if oW&64512 != 55296 {
		goto c
	}
	mT = -2
dy:
	*J(p.Add(a, u(c))) = mT + aa
c:
	o0 = *I(p.Add(a, u(l3)))
	if 0 < o0 {
		bb = c
		goto j
	}
	ai = *I(p.Add(a, v(u(l0))+148))
	gY = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	gZ = *I(p.Add(a, v(u(l0))+32))
	bt = gY + gZ
	if bt < 0 {
		goto dz
	}
	o1 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	if bt <= o1 {
		g1 = bt
		g2 = gY
		goto am
	}
dz:
	o2 = Fn60656(m, ai, bt, l3)
	a = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto b
	}
	if o2 != 0 {
		goto dA
	}
	bu = 0
dB:
	g3 = 0
	o5 = *I(p.Add(a, u(l3)))
	if g3 < o5 {
		goto U
	}
	o6 = *I(p.Add(a, v(u(l0))+32))
	g4 = o6 << 3
	g5 = bu - g4
	bv = g3
dC:
	tX = *J(p.Add(a, base.MemoryEA(m, v(u(g5+bv)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bu+bv)), 0, 8))) = tX
	g6 = bv + 8
	if 0-g4+g6 != 0 {
		bv = g6
		goto dC
	}
	g7 = *I(p.Add(a, v(u(l0))+232))
	*I(p.Add(a, v(u(l0))+232)) = g7 + -1
	if 1 < g7 {
		goto dD
	}
	Fn59137(m, l0, l3)
	a = m.M
	o7 = m.ExcPending
	if o7 != 0 {
		goto b
	}
dD:
	*J(p.Add(a, base.MemoryEA(m, v(u(g5)), 8, 8))) = t
	d = bu
	goto a
an:
	oV = 1
	*B(p.Add(a, v(u(l0))+106)) = b(oV)
	*J(p.Add(a, v(u(l0))+112)) = mE
	tU = *J(p.Add(a, v(u(l0))+120))
	tV = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(l0))+120)) = tV
	*J(p.Add(a, v(u(l0))+128)) = tU
	mD = c
	goto bV
be:
	ot = *I(p.Add(a, v(u(l0))+16))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ot)), 48, 4)))
	mM = *J(p.Add(a, u(c)))
	c6 = base.I32_wrap_i64(mM)
	mN = *J(p.Add(a, v(u(l0))+80))
	fb = base.I64_extend32_s(mM)
	if fb < mN {
		goto dE
	}
	ou = 1
	*B(p.Add(a, v(u(l0))+144)) = b(ou)
	gP = 0
dF:
	gQ = 0
	mO = *J(p.Add(a, v(u(l0))+72))
	if fb <= mO {
		db = gQ
		goto ao
	}
	br = c6
	mP = mO
dG:
	c8 = br + -1
	c9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(bp+c8<<1)), 0, 2))))
	if base.I64_extend_i32_s(c8) <= mP {
		goto w
	}
	if c9&64512 != 56320 {
		goto w
	}
	gR = i(*H(p.Add(a, base.MemoryEA(m, v(u(bp+-4+br<<1)), 0, 2))))
	if gR&64512 != 55296 {
		goto w
	}
	da = br + -2
	r = c9 + gR<<10 + -56613888
dH:
	oH = 11515332
	oI = *I(p.Add(a, base.MemoryEA(m, 11515332, 4, 4)))
	oJ = *I(p.Add(a, k[11]))
	oK = Fn59903(m, r, oJ)
	a = m.M
	if oI&oK != 0 {
		goto ap
	}
	if 55295 < u(r) {
		goto dI
	}
	oL = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(r)>>4)&268435454)), 11355840, 2))))
	bs = oL<<2 + r&31
x:
	oP = i(*H(p.Add(a, base.MemoryEA(m, v(u(bs<<1)), 11355840, 2))))
	if oP&31 == 16 {
		goto ap
	}
	oQ = *I(p.Add(a, base.MemoryEA(m, 0, 18525388, 4)))
	oR = Fn60258(m, oQ+156, r)
	a = m.M
	oS = m.ExcPending
	if oS != 0 {
		goto b
	}
	db = oR
ao:
	dc = db ^ gP
aq:
	if dc != base.B2i32(f != 0) {
		d = c
		goto a
	}
	dd = *I(p.Add(a, v(u(l0))+148))
	oT = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 4, 4)))
	gT = *I(p.Add(a, v(u(l0))+32))
	gU = oT - gT
	gV = 0
	if gV < gU {
		goto dJ
	}
	de = gV
dK:
	*I(p.Add(a, v(u(dd))+4)) = de
	oU = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 16, 4)))
	gW = 3
	d = oU + de<<(uint(gW)%32) - gT<<(uint(gW)%32)
	goto a
bs:
	mL = *J(p.Add(a, u(c)))
	tS = *J(p.Add(a, v(u(l0))+56))
	if mL <= tS {
		d = c
		goto a
	}
	oq = i(*H(p.Add(a, base.MemoryEA(m, v(u(cC+base.I32_wrap_i64(mL)<<1)), 0, 2))))
	if oq == 10 {
		d = c
		goto a
	}
	c4 = *I(p.Add(a, v(u(l0))+148))
	or = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 4, 4)))
	gG = *I(p.Add(a, v(u(l0))+32))
	gH = or - gG
	gI = 0
	if gI < gH {
		goto dL
	}
	c5 = gI
dM:
	*I(p.Add(a, v(u(c4))+4)) = c5
	os = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 16, 4)))
	gJ = 3
	d = os + c5<<(uint(gJ)%32) - gG<<(uint(gJ)%32)
	goto a
bE:
	fa = *J(p.Add(a, u(c)))
	tQ = *J(p.Add(a, v(u(l0))+56))
	if fa == tQ {
		d = c
		goto a
	}
	tR = *J(p.Add(a, v(u(l0))+64))
	if tR <= fa {
		goto dN
	}
	bo = i(*H(p.Add(a, base.MemoryEA(m, v(u(cC+base.I32_wrap_i64(fa)<<1)), 0, 2))))
	if bo&-8368 != 0 {
		aJ = 0
		goto o
	}
	c1 = 1
	if u(bo+-10) < 4 {
		aJ = c1
		goto o
	}
	if u(bo+-8232) < 2 {
		aJ = c1
		goto o
	}
	if bo == 133 {
		aJ = c1
		goto o
	}
	aJ = 0
o:
	if aJ != 0 {
		d = c
		goto a
	}
dN:
	c2 = *I(p.Add(a, v(u(l0))+148))
	oo = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 4, 4)))
	gC = *I(p.Add(a, v(u(l0))+32))
	gD = oo - gC
	gE = 0
	if gE < gD {
		goto dO
	}
	c3 = gE
dP:
	*I(p.Add(a, v(u(c2))+4)) = c3
	op = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 16, 4)))
	gF = 3
	d = op + c3<<(uint(gF)%32) - gC<<(uint(gF)%32)
	goto a
bl:
	tO = *J(p.Add(a, u(c)))
	tP = *J(p.Add(a, v(u(l0))+56))
	if tO == tP {
		d = c
		goto a
	}
	cZ = *I(p.Add(a, v(u(l0))+148))
	om = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 4, 4)))
	gy = *I(p.Add(a, v(u(l0))+32))
	gz = om - gy
	gA = 0
	if gA < gz {
		goto dQ
	}
	c0 = gA
dR:
	*I(p.Add(a, v(u(cZ))+4)) = c0
	on = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 16, 4)))
	gB = 3
	d = on + c0<<(uint(gB)%32) - gy<<(uint(gB)%32)
	goto a
bQ:
	mK = *J(p.Add(a, u(c)))
	tN = *J(p.Add(a, v(u(l0))+64))
	if mK < tN {
		goto dS
	}
	oi = 257
	*H(p.Add(a, v(u(l0))+144)) = h(oi)
	d = c
	goto a
bD:
	e9 = *J(p.Add(a, u(c)))
	tL = *J(p.Add(a, v(u(l0))+64))
	if e9 < tL {
		goto dT
	}
	oe = 257
	*H(p.Add(a, v(u(l0))+144)) = h(oe)
	d = c
	goto a
bP:
	e8 = *J(p.Add(a, u(c)))
	tK = *J(p.Add(a, v(u(l0))+64))
	mJ = tK + -1
	if e8 < mJ {
		goto ar
	}
	if e8 != mJ {
		goto dU
	}
	n9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(e8)<<1)), 0, 2))))
	if n9 != 10 {
		goto ar
	}
	oa = 257
	*H(p.Add(a, v(u(l0))+144)) = h(oa)
	d = c
	goto a
bm:
	E = *J(p.Add(a, u(c)))
	ck = *J(p.Add(a, v(u(l0))+64))
	mH = ck + -2
	if mH <= E {
		goto dV
	}
	cN = *I(p.Add(a, v(u(l0))+148))
	nZ = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 4, 4)))
	f9 = *I(p.Add(a, v(u(l0))+32))
	ga = nZ - f9
	gb = 0
	if gb < ga {
		goto dW
	}
	cO = gb
dX:
	*I(p.Add(a, v(u(cN))+4)) = cO
	n0 = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 16, 4)))
	gc = 3
	d = n0 + cO<<(uint(gc)%32) - f9<<(uint(gc)%32)
	goto a
a8:
	cM = c + f<<3
	tG = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cM+24)), 0, 8))) = tG
	tH = *J(p.Add(a, base.MemoryEA(m, v(u(cM+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cM+16)), 0, 8))) = tH
	d = c
	goto a
a7:
	tF = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f<<3+c+32)), 0, 8))) = tF
	d = c
	goto a
a3:
	if l2 == 0 {
		goto an
	}
	tD = *J(p.Add(a, u(c)))
	tE = *J(p.Add(a, v(u(l0))+96))
	if tD == tE {
		goto an
	}
	cK = *I(p.Add(a, v(u(l0))+148))
	nX = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 4, 4)))
	f5 = *I(p.Add(a, v(u(l0))+32))
	f6 = nX - f5
	f7 = 0
	if f7 < f6 {
		goto dY
	}
	cL = f7
dZ:
	*I(p.Add(a, v(u(cK))+4)) = cL
	nY = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 16, 4)))
	f8 = 3
	d = nY + cL<<(uint(f8)%32) - f5<<(uint(f8)%32)
	goto a
a6:
	nP = *I(p.Add(a, u(l3)))
	if 0 < nP {
		bb = c
		goto j
	}
	ah = *I(p.Add(a, v(u(l0))+148))
	fV = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	fW = *I(p.Add(a, v(u(l0))+32))
	bl = fV + fW
	if bl < 0 {
		goto d0
	}
	nQ = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	if bl <= nQ {
		fY = bl
		fZ = fV
		goto as
	}
d0:
	nR = Fn60656(m, ah, bl, l3)
	a = m.M
	nS = m.ExcPending
	if nS != 0 {
		goto b
	}
	if nR != 0 {
		goto d1
	}
	bm = 0
d2:
	f0 = 0
	nU = *I(p.Add(a, u(l3)))
	if f0 < nU {
		goto U
	}
	nV = *I(p.Add(a, v(u(l0))+32))
	f1 = nV << 3
	f2 = bm - f1
	bn = f0
d3:
	tC = *J(p.Add(a, base.MemoryEA(m, v(u(f2+bn)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bm+bn)), 0, 8))) = tC
	f3 = bn + 8
	if 0-f1+f3 != 0 {
		bn = f3
		goto d3
	}
	f4 = *I(p.Add(a, v(u(l0))+232))
	*I(p.Add(a, v(u(l0))+232)) = f4 + -1
	if 1 < f4 {
		goto d4
	}
	Fn59137(m, l0, l3)
	a = m.M
	nW = m.ExcPending
	if nW != 0 {
		goto b
	}
d4:
	*J(p.Add(a, base.MemoryEA(m, v(u(f2)), 8, 8))) = az & 16777215
	d = bm
	goto a
a5:
	mF = *J(p.Add(a, base.MemoryEA(m, v(u(o+base.I32_wrap_i64(w)<<3)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = t + 2
	mG = *J(p.Add(a, u(c)))
	bk = 1
	fP = e + base.I32_wrap_i64(mG)<<(uint(bk)%32)
	nJ = *I(p.Add(a, v(u(l0))+96))
	aG = fP
	cH = bi + f<<(uint(bk)%32)
d5:
	if u(fP+base.I32_wrap_i64(mF)&16777215<<(uint(bk)%32)) <= u(aG) {
		goto d6
	}
	if u(aG) < u(e+nJ<<(uint(bk)%32)) {
		goto d7
	}
	nK = 1
	*B(p.Add(a, v(u(l0))+144)) = b(nK)
d8:
	cI = *I(p.Add(a, v(u(l0))+148))
	nN = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 4, 4)))
	fR = *I(p.Add(a, v(u(l0))+32))
	fS = nN - fR
	fT = 0
	if fT < fS {
		goto d9
	}
	cJ = fT
ea:
	*I(p.Add(a, v(u(cI))+4)) = cJ
	nO = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 16, 4)))
	fU = 3
	d = nO + cJ<<(uint(fU)%32) - fR<<(uint(fU)%32)
	goto a
a4:
	cj = *J(p.Add(a, u(c)))
	tA = *J(p.Add(a, v(u(l0))+96))
	if tA <= cj {
		goto eb
	}
	e7 = cj + 1
	*J(p.Add(a, u(c))) = e7
	aF = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(cj)<<1)), 0, 2))))
	if aF&64512 != 55296 {
		bj = aF
		goto y
	}
	tB = *J(p.Add(a, v(u(l0))+96))
	if e7 == tB {
		bj = aF
		goto y
	}
	fK = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(e7)<<1)), 0, 2))))
	if fK&64512 != 56320 {
		bj = aF
		goto y
	}
	*J(p.Add(a, u(c))) = cj + 2
	bj = aF<<10 + fK + -56613888
y:
	if bj != f {
		goto at
	}
	d = c
	goto a
a2:
	cD = *I(p.Add(a, v(u(l0))+148))
	nE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 4, 4)))
	fG = *I(p.Add(a, v(u(l0))+32))
	fH = nE - fG
	fI = 0
	if fI < fH {
		goto ec
	}
	cE = fI
ed:
	*I(p.Add(a, v(u(cD))+4)) = cE
	nF = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 16, 4)))
	fJ = 3
	d = nF + cE<<(uint(fJ)%32) - fG<<(uint(fJ)%32)
	goto a
ec:
	cE = fH
	goto ed
at:
	cF = *I(p.Add(a, v(u(l0))+148))
	nH = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 4, 4)))
	fL = *I(p.Add(a, v(u(l0))+32))
	fM = nH - fL
	fN = 0
	if fN < fM {
		goto ee
	}
	cG = fN
ef:
	*I(p.Add(a, v(u(cF))+4)) = cG
	nI = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 16, 4)))
	fO = 3
	d = nI + cG<<(uint(fO)%32) - fL<<(uint(fO)%32)
	goto a
eb:
	nG = 1
	*B(p.Add(a, v(u(l0))+144)) = b(nG)
	goto at
ee:
	cG = fM
	goto ef
d7:
	nL = i(*H(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 2))))
	nM = i(*H(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 2))))
	fQ = 2
	if nM == nL {
		aG = aG + fQ
		cH = cH + fQ
		goto d5
	}
	goto d8
d6:
	*J(p.Add(a, u(c))) = mG + mF&16777215
	d = c
	goto a
d9:
	cJ = fS
	goto ea
as:
	*I(p.Add(a, v(u(ah))+4)) = fY
	nT = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 4)))
	bm = nT + fZ<<3
	goto d2
d1:
	fX = *I(p.Add(a, v(u(ah))+4))
	fY = fX + fW
	fZ = fX
	goto as
dY:
	cL = f6
	goto dZ
dV:
	if E < ck {
		goto eg
	}
	n1 = 257
	*H(p.Add(a, v(u(l0))+144)) = h(n1)
	d = c
	goto a
dW:
	cO = ga
	goto dX
eg:
	if E != ck+-1 {
		goto eh
	}
	cP = e + base.I32_wrap_i64(E)<<1
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(cP)), 0, 2))))
	if A&63488 != 55296 {
		z = A
		goto f
	}
	if A&1024 != 0 {
		goto ei
	}
	mI = E + 1
	if mI == ck {
		z = A
		goto f
	}
	gd = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(mI)<<1)), 0, 2))))
	if gd&64512 != 56320 {
		z = A
		goto f
	}
	z = A<<10 + gd + -56613888
f:
	if z&-8368 != 0 {
		aH = 0
		goto p
	}
	cQ = 1
	if u(z+-10) < 4 {
		aH = cQ
		goto p
	}
	if u(z+-8232) < 2 {
		aH = cQ
		goto p
	}
	if z == 133 {
		aH = cQ
		goto p
	}
	aH = 0
p:
	if aH == 0 {
		goto i
	}
	if z != 10 {
		goto au
	}
	tJ = *J(p.Add(a, v(u(l0))+56))
	if E <= tJ {
		goto au
	}
	n2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(cP+-2)), 0, 2))))
	if n2 == 13 {
		goto i
	}
au:
	n3 = 257
	*H(p.Add(a, v(u(l0))+144)) = h(n3)
	d = c
	goto a
i:
	cR = *I(p.Add(a, v(u(l0))+148))
	n7 = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 4, 4)))
	gg = *I(p.Add(a, v(u(l0))+32))
	gh = n7 - gg
	gi = 0
	if gi < gh {
		goto ej
	}
	cS = gi
ek:
	*I(p.Add(a, v(u(cR))+4)) = cS
	n8 = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 16, 4)))
	gj = 3
	d = n8 + cS<<(uint(gj)%32) - gg<<(uint(gj)%32)
	goto a
eh:
	if E != mH {
		goto i
	}
	gf = e + base.I32_wrap_i64(E)<<1
	n4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(gf)), 0, 2))))
	if n4 != 13 {
		goto i
	}
	n5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(gf+2)), 0, 2))))
	if n5 != 10 {
		goto i
	}
	n6 = 257
	*H(p.Add(a, v(u(l0))+144)) = h(n6)
	d = c
	goto a
ei:
	tI = *J(p.Add(a, v(u(l0))+56))
	if E <= tI {
		z = A
		goto f
	}
	ge = i(*H(p.Add(a, base.MemoryEA(m, v(u(cP+-2)), 0, 2))))
	if ge&64512 != 55296 {
		z = A
		goto f
	}
	z = A + ge<<10 + -56613888
	goto f
ej:
	cS = gh
	goto ek
ar:
	cT = *I(p.Add(a, v(u(l0))+148))
	oc = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 4, 4)))
	gk = *I(p.Add(a, v(u(l0))+32))
	gl = oc - gk
	gm = 0
	if gm < gl {
		goto el
	}
	cU = gm
em:
	*I(p.Add(a, v(u(cT))+4)) = cU
	od = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 16, 4)))
	gn = 3
	d = od + cU<<(uint(gn)%32) - gk<<(uint(gn)%32)
	goto a
dU:
	ob = 257
	*H(p.Add(a, v(u(l0))+144)) = h(ob)
	d = c
	goto a
el:
	cU = gl
	goto em
dT:
	gp = e + base.I32_wrap_i64(e9)<<1
	aI = i(*H(p.Add(a, base.MemoryEA(m, v(u(gp)), 0, 2))))
	if aI&57168 != 0 {
		goto av
	}
	if u(aI+-10) < 4 {
		goto aw
	}
	if u(aI+-8232) < 2 {
		goto aw
	}
	if aI != 133 {
		goto av
	}
aw:
	if aI != 10 {
		d = c
		goto a
	}
	tM = *J(p.Add(a, v(u(l0))+56))
	if e9 <= tM {
		d = c
		goto a
	}
	of = i(*H(p.Add(a, base.MemoryEA(m, v(u(gp+-2)), 0, 2))))
	if of != 13 {
		d = c
		goto a
	}
av:
	cV = *I(p.Add(a, v(u(l0))+148))
	og = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 4, 4)))
	gq = *I(p.Add(a, v(u(l0))+32))
	gr = og - gq
	gs = 0
	if gs < gr {
		goto en
	}
	cW = gs
eo:
	*I(p.Add(a, v(u(cV))+4)) = cW
	oh = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 16, 4)))
	gt = 3
	d = oh + cW<<(uint(gt)%32) - gq<<(uint(gt)%32)
	goto a
en:
	cW = gr
	goto eo
dS:
	oj = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(mK)<<1)), 0, 2))))
	if oj == 10 {
		d = c
		goto a
	}
	cX = *I(p.Add(a, v(u(l0))+148))
	ok = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 4, 4)))
	gu = *I(p.Add(a, v(u(l0))+32))
	gv = ok - gu
	gw = 0
	if gw < gv {
		goto ep
	}
	cY = gw
eq:
	*I(p.Add(a, v(u(cX))+4)) = cY
	ol = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 16, 4)))
	gx = 3
	d = ol + cY<<(uint(gx)%32) - gu<<(uint(gx)%32)
	goto a
ep:
	cY = gv
	goto eq
dQ:
	c0 = gz
	goto dR
dO:
	c3 = gD
	goto dP
dL:
	c5 = gH
	goto dM
dE:
	gK = bp + c6<<1
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(gK)), 0, 2))))
	if C&63488 != 55296 {
		n = C
		goto g
	}
	if C&1024 != 0 {
		goto er
	}
	gL = c6 + 1
	if mN == base.I64_extend_i32_s(gL) {
		n = C
		goto g
	}
	gM = i(*H(p.Add(a, base.MemoryEA(m, v(u(bp+gL<<1)), 0, 2))))
	if gM&64512 != 56320 {
		n = C
		goto g
	}
	n = C<<10 + gM + -56613888
g:
	c7 = 0
	ov = 11515332
	ow = *I(p.Add(a, base.MemoryEA(m, 11515332, 4, 4)))
	ox = *I(p.Add(a, k[11]))
	oy = Fn59903(m, n, ox)
	a = m.M
	if ow&oy != c7 {
		dc = c7
		goto aq
	}
	if 55295 < u(n) {
		goto es
	}
	oz = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>4)&268435454)), 11355840, 2))))
	bq = oz<<2 + n&31
z:
	oD = i(*H(p.Add(a, base.MemoryEA(m, v(u(bq<<1)), 11355840, 2))))
	if oD&31 == 16 {
		dc = c7
		goto aq
	}
	oE = *I(p.Add(a, base.MemoryEA(m, 0, 18525388, 4)))
	oF = Fn60258(m, oE+156, n)
	a = m.M
	oG = m.ExcPending
	if oG != 0 {
		goto b
	}
	gP = oF
	goto dF
er:
	tT = *J(p.Add(a, v(u(l0))+72))
	if fb <= tT {
		n = C
		goto g
	}
	gN = i(*H(p.Add(a, base.MemoryEA(m, v(u(gK+-2)), 0, 2))))
	if gN&64512 != 55296 {
		n = C
		goto g
	}
	n = C + gN<<10 + -56613888
	goto g
es:
	if 65535 < u(n) {
		goto et
	}
	if u(n) < 56320 {
		goto eu
	}
	gO = 0
ev:
	oA = i(*H(p.Add(a, base.MemoryEA(m, v(u(gO+i(u(n)>>4)&268435454)), 11355840, 2))))
	bq = oA<<2 + n&31
	goto z
et:
	if 1114111 < u(n) {
		bq = 4876
		goto z
	}
	oB = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>10)&4194302)), 11360000, 2))))
	oC = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>4)&126+oB<<1)), 11355840, 2))))
	bq = oC<<2 + n&31
	goto z
eu:
	gO = 640
	goto ev
ew:
	db = gQ
	goto ao
w:
	da = c8
	r = c9
	goto dH
ap:
	mQ = *J(p.Add(a, v(u(l0))+72))
	if mQ < base.I64_extend_i32_s(da) {
		br = da
		mP = mQ
		goto dG
	}
	goto ew
dI:
	if 65535 < u(r) {
		goto ex
	}
	if u(r) < 56320 {
		goto ey
	}
	gS = 0
ez:
	oM = i(*H(p.Add(a, base.MemoryEA(m, v(u(gS+i(u(r)>>4)&268435454)), 11355840, 2))))
	bs = oM<<2 + r&31
	goto x
ex:
	if 1114111 < u(r) {
		bs = 4876
		goto x
	}
	oN = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(r)>>10)&4194302)), 11360000, 2))))
	oO = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(r)>>4)&126+oN<<1)), 11355840, 2))))
	bs = oO<<2 + r&31
	goto x
ey:
	gS = 640
	goto ez
dJ:
	de = gU
	goto dK
al:
	if fc <= mR {
		goto c
	}
	if gX&65535 != 10 {
		goto c
	}
	oX = i(*H(p.Add(a, base.MemoryEA(m, v(u(df+-2)), 0, 2))))
	if oX != 13 {
		goto c
	}
	tW = j(*B(p.Add(a, base.MemoryEA(m, v(u(o+-16+base.I32_wrap_i64(w)<<3)), 3, 1))))
	if tW<<24 != 872415232 {
		goto c
	}
	mS = aa + -2
	*J(p.Add(a, u(c))) = mS
	if aa < 3 {
		goto c
	}
	oY = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(mS)<<1)), 0, 2))))
	if oY&-1024&65535 != 56320 {
		goto c
	}
	oZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(df+-4)), 0, 2))))
	if oZ&64512 != 55296 {
		goto c
	}
	mT = -3
	goto dy
am:
	*I(p.Add(a, v(u(ai))+4)) = g1
	o4 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 16, 4)))
	bu = o4 + g2<<3
	goto dB
dA:
	g0 = *I(p.Add(a, v(u(ai))+4))
	g1 = g0 + gZ
	g2 = g0
	goto am
dw:
	mU = *J(p.Add(a, u(c)))
	g8 = base.I32_wrap_i64(mU)
	fd = *J(p.Add(a, v(u(l0))+96))
	if fd <= base.I64_extend32_s(mU) {
		hc = g8
		goto ax
	}
	bw = g8
eA:
	g9 = 1
	dg = bw + g9
	dh = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+bw<<(uint(g9)%32))), 0, 2))))
	if dh&64512 != 55296 {
		goto A
	}
	if fd == base.I64_extend_i32_s(dg) {
		goto A
	}
	ha = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+dg<<1)), 0, 2))))
	if ha&64512 != 56320 {
		goto A
	}
	P = dh<<10 + ha + -56613888
	K = bw + 2
eB:
	if 41 < u(P&126) {
		goto B
	}
	if P == 10 {
		goto C
	}
	if P&-8368|ag&2 != 0 {
		goto B
	}
	if u(P+-10) < 4 {
		goto C
	}
	if u(P+-8232) < 2 {
		goto C
	}
	if P != 133 {
		goto B
	}
C:
	di = K + -1
	pa = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+di<<1)), 0, 2))))
	if pa&64512 != 56320 {
		goto ay
	}
	if K < 2 {
		goto ay
	}
	pb = i(*H(p.Add(a, base.MemoryEA(m, v(u(af+K<<1)), 0, 2))))
	if pb&64512 == 55296 {
		goto eC
	}
	hb = di
eD:
	bx = hb
	goto v
ay:
	bx = di
	goto v
ax:
	pc = 1
	*B(p.Add(a, v(u(l0))+144)) = b(pc)
	bx = hc
	goto v
eE:
	hc = K
	goto ax
A:
	P = dh
	K = dg
	goto eB
B:
	if base.I64_extend_i32_s(K) < fd {
		bw = K
		goto eA
	}
	goto eE
eC:
	hb = K + -2
	goto eD
dx:
	hd = 3
	pd = *I(p.Add(a, base.MemoryEA(m, v(u(o+base.I32_wrap_i64(w)<<(uint(hd)%32))), 0, 4)))
	*J(p.Add(a, u(c))) = mW
	*J(p.Add(a, base.MemoryEA(m, v(u(c+pd&16777215<<(uint(hd)%32))), 16, 8))) = mV
	pe = *I(p.Add(a, u(l3)))
	if 0 < pe {
		aK = c
		goto az
	}
	aj = *I(p.Add(a, v(u(l0))+148))
	he = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	hf = *I(p.Add(a, v(u(l0))+32))
	by = he + hf
	if by < 0 {
		goto eF
	}
	pf = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	if by <= pf {
		hh = by
		hi = he
		goto aA
	}
eF:
	pg = Fn60656(m, aj, by, l3)
	a = m.M
	ph = m.ExcPending
	if ph != 0 {
		goto b
	}
	if pg != 0 {
		goto eG
	}
	bz = 0
eH:
	pj = *I(p.Add(a, u(l3)))
	if pj < 1 {
		goto eI
	}
	*I(p.Add(a, u(l3))) = 66321
	aK = c
az:
	tZ = *J(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 8)))
	*J(p.Add(a, v(u(aK))+8)) = tZ + 1
	d = aK
	goto a
aA:
	*I(p.Add(a, v(u(aj))+4)) = hh
	pi = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	bz = pi + hi<<3
	goto eH
eG:
	hg = *I(p.Add(a, v(u(aj))+4))
	hh = hg + hf
	hi = hg
	goto aA
eI:
	pk = *I(p.Add(a, v(u(l0))+32))
	hj = pk << 3
	hk = bz - hj
	hl = 0
	bA = hl
eJ:
	tY = *J(p.Add(a, base.MemoryEA(m, v(u(hk+bA)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bz+bA)), 0, 8))) = tY
	hm = bA + 8
	if hl-hj+hm != 0 {
		bA = hm
		goto eJ
	}
	hn = *I(p.Add(a, v(u(l0))+232))
	*I(p.Add(a, v(u(l0))+232)) = hn + -1
	if 1 < hn {
		goto eK
	}
	Fn59137(m, l0, l3)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto b
	}
eK:
	*J(p.Add(a, base.MemoryEA(m, v(u(hk)), 8, 8))) = w
	aK = bz
	goto az
dt:
	pp = *I(p.Add(a, v(u(l0))+4))
	pq = *I(p.Add(a, base.MemoryEA(m, v(u(pp)), 88, 4)))
	aL = hp
	fe = mY
eL:
	hq = 1
	aM = aL + hq
	mZ = base.I64_extend_i32_s(aM)
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+aL<<(uint(hq)%32))), 0, 2))))
	if Q&64512 != 55296 {
		goto aB
	}
	if fe == mZ {
		goto aB
	}
	hr = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+aM<<1)), 0, 2))))
	if hr&64512 != 56320 {
		L = aM
		dj = Q
		goto aC
	}
	L = aL + 2
	dj = Q<<10 + hr + -56613888
aC:
	ps = Fn60258(m, ho, dj)
	a = m.M
	pt = m.ExcPending
	if pt != 0 {
		goto b
	}
	if ps == 0 {
		goto eM
	}
	t0 = *J(p.Add(a, v(u(l0))+96))
	dk = L
	m0 = base.I64_extend_i32_s(L)
	ff = t0
eN:
	if ff <= m0 {
		ht = dk
		goto du
	}
	aL = dk
	fe = ff
	goto eL
eM:
	bB = L + -1
	pu = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+bB<<1)), 0, 2))))
	if pu&64512 != 56320 {
		aN = bB
		goto n
	}
	if L < 2 {
		aN = bB
		goto n
	}
	pv = i(*H(p.Add(a, base.MemoryEA(m, v(u(af+L<<1)), 0, 2))))
	if pv&64512 == 55296 {
		goto eO
	}
	hs = bB
eP:
	aN = hs
	goto n
aB:
	if 255 < u(Q) {
		L = aM
		dj = Q
		goto aC
	}
	pr = i(*B(p.Add(a, base.MemoryEA(m, v(u(pq+f<<5+i(u(Q)>>3))), 0, 1))))
	if i(u(pr)>>(uint(Q&7)%32))&1 == 0 {
		aN = aL
		goto n
	}
	dk = aM
	m0 = mZ
	ff = fe
	goto eN
eO:
	hs = L + -2
	goto eP
dv:
	hu = 3
	px = *I(p.Add(a, base.MemoryEA(m, v(u(o+base.I32_wrap_i64(fg)<<(uint(hu)%32))), 0, 4)))
	*J(p.Add(a, u(c))) = m2
	*J(p.Add(a, base.MemoryEA(m, v(u(c+px&16777215<<(uint(hu)%32))), 16, 8))) = m1
	py = *I(p.Add(a, u(l3)))
	if 0 < py {
		aO = c
		goto aD
	}
	ak = *I(p.Add(a, v(u(l0))+148))
	hv = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	hw = *I(p.Add(a, v(u(l0))+32))
	bC = hv + hw
	if bC < 0 {
		goto eQ
	}
	pz = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	if bC <= pz {
		hy = bC
		hz = hv
		goto aE
	}
eQ:
	pA = Fn60656(m, ak, bC, l3)
	a = m.M
	pB = m.ExcPending
	if pB != 0 {
		goto b
	}
	if pA != 0 {
		goto eR
	}
	bD = 0
eS:
	pD = *I(p.Add(a, u(l3)))
	if pD < 1 {
		goto eT
	}
	*I(p.Add(a, u(l3))) = 66321
	aO = c
aD:
	t2 = *J(p.Add(a, base.MemoryEA(m, v(u(aO)), 8, 8)))
	*J(p.Add(a, v(u(aO))+8)) = t2 + 1
	d = aO
	goto a
aE:
	*I(p.Add(a, v(u(ak))+4)) = hy
	pC = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 16, 4)))
	bD = pC + hz<<3
	goto eS
eR:
	hx = *I(p.Add(a, v(u(ak))+4))
	hy = hx + hw
	hz = hx
	goto aE
eT:
	pE = *I(p.Add(a, v(u(l0))+32))
	hA = pE << 3
	hB = bD - hA
	hC = 0
	bE = hC
eU:
	t1 = *J(p.Add(a, base.MemoryEA(m, v(u(hB+bE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bD+bE)), 0, 8))) = t1
	hD = bE + 8
	if hC-hA+hD != 0 {
		bE = hD
		goto eU
	}
	hE = *I(p.Add(a, v(u(l0))+232))
	*I(p.Add(a, v(u(l0))+232)) = hE + -1
	if 1 < hE {
		goto eV
	}
	Fn59137(m, l0, l3)
	a = m.M
	pF = m.ExcPending
	if pF != 0 {
		goto b
	}
eV:
	*J(p.Add(a, base.MemoryEA(m, v(u(hB)), 8, 8))) = fg
	aO = bD
	goto aD
dp:
	pI = *I(p.Add(a, v(u(l0))+156))
	dn = pI + f<<3
	t5 = *J(p.Add(a, base.MemoryEA(m, v(u(dn)), 16, 8)))
	*J(p.Add(a, v(u(l0))+88)) = t5
	t6 = *J(p.Add(a, base.MemoryEA(m, v(u(dn)), 24, 8)))
	*J(p.Add(a, v(u(l0))+96)) = t6
	pJ = *I(p.Add(a, v(u(l0))+148))
	pK = *I(p.Add(a, u(dn)))
	Fn60657(m, pJ, pK)
	a = m.M
	pL = m.ExcPending
	if pL != 0 {
		goto b
	}
	do = *I(p.Add(a, v(u(l0))+148))
	pM = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 4, 4)))
	hJ = *I(p.Add(a, v(u(l0))+32))
	hK = pM - hJ
	hL = 0
	if hL < hK {
		goto eW
	}
	dp = hL
eX:
	*I(p.Add(a, v(u(do))+4)) = dp
	pN = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 16, 4)))
	hM = 3
	d = pN + dp<<(uint(hM)%32) - hJ<<(uint(hM)%32)
	goto a
dq:
	dm = hG
	goto dr
eW:
	dp = hK
	goto eX
do:
	pT = *I(p.Add(a, u(l3)))
	if 0 < pT {
		bJ = c
		goto aF
	}
	uf = *J(p.Add(a, v(u(c))+8))
	al = *I(p.Add(a, v(u(l0))+148))
	hO = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	hP = *I(p.Add(a, v(u(l0))+32))
	bG = hO + hP
	if bG < 0 {
		goto eY
	}
	pU = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	if bG <= pU {
		hR = bG
		hS = hO
		goto aG
	}
eY:
	pV = Fn60656(m, al, bG, l3)
	a = m.M
	pW = m.ExcPending
	if pW != 0 {
		goto b
	}
	if pV != 0 {
		goto eZ
	}
	bH = 0
e0:
	pY = *I(p.Add(a, u(l3)))
	if pY < 1 {
		goto e1
	}
	*I(p.Add(a, u(l3))) = 66321
	bJ = c
aF:
	uh = *J(p.Add(a, v(u(N))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 8))) = uh
	d = bJ
	goto a
aj:
	if F < 0 {
		goto ak
	}
	ab = F
	goto e
dm:
	if aA == 0 {
		*J(p.Add(a, v(u(N))+32)) = -1
		goto ak
	}
	bc = aA + -1
	*J(p.Add(a, v(u(N))+32)) = bc
	if aA == 1 {
		ab = bc
		goto e
	}
	pR = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(bc)<<1)), 0, 2))))
	if pR&-1024&65535 != 56320 {
		ab = bc
		goto e
	}
	pS = i(*H(p.Add(a, base.MemoryEA(m, v(u(af+base.I32_wrap_i64(aA)<<1)), 0, 2))))
	if pS&64512 != 55296 {
		ab = bc
		goto e
	}
	fh = aA + -2
	goto dn
aG:
	*I(p.Add(a, v(u(al))+4)) = hR
	pX = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 16, 4)))
	bH = pX + hS<<3
	goto e0
eZ:
	hQ = *I(p.Add(a, v(u(al))+4))
	hR = hQ + hP
	hS = hQ
	goto aG
e1:
	pZ = *I(p.Add(a, v(u(l0))+32))
	hT = pZ << 3
	hU = bH - hT
	hV = 0
	bI = hV
e2:
	ug = *J(p.Add(a, base.MemoryEA(m, v(u(hU+bI)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bH+bI)), 0, 8))) = ug
	hW = bI + 8
	if hV-hT+hW != 0 {
		bI = hW
		goto e2
	}
	hX = *I(p.Add(a, v(u(l0))+232))
	*I(p.Add(a, v(u(l0))+232)) = hX + -1
	if 1 < hX {
		goto e3
	}
	Fn59137(m, l0, l3)
	a = m.M
	p0 = m.ExcPending
	if p0 != 0 {
		goto b
	}
e3:
	*J(p.Add(a, base.MemoryEA(m, v(u(hU)), 8, 8))) = uf + -4
	bJ = bH
	goto aF
dj:
	p3 = *I(p.Add(a, v(u(l0))+156))
	h2 = p3 + f<<3
	uk = *J(p.Add(a, base.MemoryEA(m, v(u(h2)), 16, 8)))
	*J(p.Add(a, v(u(l0))+88)) = uk
	ul = *J(p.Add(a, base.MemoryEA(m, v(u(h2)), 24, 8)))
	*J(p.Add(a, v(u(l0))+96)) = ul
	d = c
	goto a
dk:
	dr = hZ
	goto dl
dg:
	qb = *I(p.Add(a, u(l3)))
	if 0 < qb {
		bN = c
		goto aH
	}
	ut = *J(p.Add(a, v(u(c))+8))
	am = *I(p.Add(a, v(u(l0))+148))
	h8 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	h9 = *I(p.Add(a, v(u(l0))+32))
	bK = h8 + h9
	if bK < 0 {
		goto e4
	}
	qc = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4)))
	if bK <= qc {
		ib = bK
		ic = h8
		goto aI
	}
e4:
	qd = Fn60656(m, am, bK, l3)
	a = m.M
	qe = m.ExcPending
	if qe != 0 {
		goto b
	}
	if qd != 0 {
		goto e5
	}
	bL = 0
e6:
	qg = *I(p.Add(a, u(l3)))
	if qg < 1 {
		goto e7
	}
	*I(p.Add(a, u(l3))) = 66321
	bN = c
aH:
	uv = *J(p.Add(a, v(u(O))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 8))) = uv
	d = bN
	goto a
ah:
	if G < 0 {
		goto ai
	}
	ac = G
	goto d
de:
	if aB == 0 {
		*J(p.Add(a, v(u(O))+32)) = -1
		goto ai
	}
	bd = aB + -1
	*J(p.Add(a, v(u(O))+32)) = bd
	if aB == 1 {
		ac = bd
		goto d
	}
	p7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(bd)<<1)), 0, 2))))
	if p7&-1024&65535 != 56320 {
		ac = bd
		goto d
	}
	p8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(af+base.I32_wrap_i64(aB)<<1)), 0, 2))))
	if p8&64512 != 55296 {
		ac = bd
		goto d
	}
	fi = aB + -2
	goto df
dh:
	du = h5
	goto di
aI:
	*I(p.Add(a, v(u(am))+4)) = ib
	qf = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 16, 4)))
	bL = qf + ic<<3
	goto e6
e5:
	ia = *I(p.Add(a, v(u(am))+4))
	ib = ia + h9
	ic = ia
	goto aI
e7:
	qh = *I(p.Add(a, v(u(l0))+32))
	id = qh << 3
	ie = bL - id
	ig = 0
	bM = ig
e8:
	uu = *J(p.Add(a, base.MemoryEA(m, v(u(ie+bM)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bL+bM)), 0, 8))) = uu
	ih = bM + 8
	if ig-id+ih != 0 {
		bM = ih
		goto e8
	}
	ii = *I(p.Add(a, v(u(l0))+232))
	*I(p.Add(a, v(u(l0))+232)) = ii + -1
	if 1 < ii {
		goto e9
	}
	Fn59137(m, l0, l3)
	a = m.M
	qi = m.ExcPending
	if qi != 0 {
		goto b
	}
e9:
	*J(p.Add(a, base.MemoryEA(m, v(u(ie)), 8, 8))) = ut + -3
	bN = bL
	goto aH
t:
	in = dv
	io = dw
	goto c9
c8:
	qm = *I(p.Add(a, v(u(g))+64))
	if qm != 0 {
		goto ag
	}
	uE = *J(p.Add(a, v(u(g))+48))
	*J(p.Add(a, u(c))) = uE
	d = c
	goto a
da:
	cl = *J(p.Add(a, v(u(x))+8))
	m6 = *J(p.Add(a, v(u(x))+16))
	if m6 <= cl {
		bR = -1
		goto ae
	}
	fj = cl + 1
	*J(p.Add(a, v(u(x))+8)) = fj
	iq = *I(p.Add(a, u(x)))
	aR = i(*H(p.Add(a, base.MemoryEA(m, v(u(iq+base.I32_wrap_i64(cl)<<1)), 0, 2))))
	if aR&64512 != 55296 {
		bO = aR
		goto D
	}
	if fj == m6 {
		bO = aR
		goto D
	}
	ir = i(*H(p.Add(a, base.MemoryEA(m, v(u(iq+base.I32_wrap_i64(fj)<<1)), 0, 2))))
	if ir&64512 != 56320 {
		bO = aR
		goto D
	}
	*J(p.Add(a, v(u(x))+8)) = cl + 2
	bO = aR<<10 + ir + -56613888
D:
	is = 0
	an = Fn59898(m, bO, dx, is)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 4))) = an
	if u(an) < 31 {
		goto fa
	}
	if an <= -1 {
		goto fb
	}
	dA = an
	goto af
fa:
	qp = *I(p.Add(a, base.MemoryEA(m, v(u(dx)), 0, 4)))
	dy = qp
	dz = an
	bP = is
	goto db
fb:
	it = an ^ -1
	*I(p.Add(a, v(u(x))+28)) = it
	dA = it
	goto af
dc:
	dC = iy
	goto dd
ad:
	dE = *I(p.Add(a, v(u(l0))+148))
	qE = *I(p.Add(a, base.MemoryEA(m, v(u(dE)), 4, 4)))
	iM = *I(p.Add(a, v(u(l0))+32))
	iN = qE - iM
	iO = 0
	if iO < iN {
		goto fc
	}
	dF = iO
fd:
	*I(p.Add(a, v(u(dE))+4)) = dF
	qF = *I(p.Add(a, base.MemoryEA(m, v(u(dE)), 16, 4)))
	iP = 3
	d = qF + dF<<(uint(iP)%32) - iM<<(uint(iP)%32)
	goto a
c4:
	qD = 1
	*B(p.Add(a, v(u(l0))+144)) = b(qD)
	goto ad
c5:
	if 65535 < u(l) {
		goto fe
	}
	if u(l) < 56320 {
		goto ff
	}
	iC = 0
fg:
	qu = i(*H(p.Add(a, base.MemoryEA(m, v(u(iC+i(u(l)>>4)&268435454)), 11302144, 2))))
	aV = qu<<2 + l&31
	goto l
fe:
	if u(l) <= 1114111 {
		goto fh
	}
	aV = 3596
	goto l
ff:
	iC = 640
	goto fg
fh:
	if !(u(l) <= 919551) {
		aV = 13368
		goto l
	}
	qv = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>10)&4194302)), 11306304, 2))))
	qw = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>4)&126+qv<<1)), 11302144, 2))))
	aV = qw<<2 + l&31
	goto l
fi:
	aY = 105
	goto m
h:
	aY = aX
	goto m
c6:
	iD = i(u(aW)>>3) & 8190
	iE = i(*T(p.Add(a, base.MemoryEA(m, v(u(iD)), 11298048, 2))))
	if -1 < iE {
		goto fj
	}
	if l == 73 {
		goto fi
	}
	if l == 304 {
		aX = l
		goto h
	}
fj:
	D = iE & 65535
	if D&512 != 0 {
		aX = l
		goto h
	}
	bS = iD + 11298050
	if aW&2 == 0 {
		goto aJ
	}
	if D&16 == 0 {
		goto aJ
	}
	iF = i(*B(p.Add(a, base.MemoryEA(m, v(u(D&15)), 11296144, 1))))
	if D&256 != 0 {
		goto fk
	}
	qx = i(*H(p.Add(a, base.MemoryEA(m, v(u(bS+iF<<1)), 0, 2))))
	dD = qx
fl:
	if D&1024 != 0 {
		goto fm
	}
	iH = dD
fn:
	aY = iH + l
	goto m
aJ:
	if D&2 == 0 {
		goto fo
	}
	iI = 1
fp:
	iJ = -1
	iK = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(j(iJ<<(uint(iI)%32))^j(iJ))&D)), 11296144, 1))))
	if D&256 != 0 {
		goto fq
	}
	qA = i(*H(p.Add(a, base.MemoryEA(m, v(u(bS+iK<<1)), 0, 2))))
	aY = qA
	goto m
fk:
	iG = bS + iF<<2
	qy = i(*H(p.Add(a, base.MemoryEA(m, v(u(iG)), 0, 2))))
	qz = i(*H(p.Add(a, base.MemoryEA(m, v(u(iG)), 2, 2))))
	dD = qy<<16 | qz
	goto fl
fm:
	iH = 0 - dD
	goto fn
fo:
	if D&1 == 0 {
		aX = l
		goto h
	}
	iI = 0
	goto fp
fq:
	iL = bS + iK<<2
	qB = i(*H(p.Add(a, base.MemoryEA(m, v(u(iL)), 0, 2))))
	qC = i(*H(p.Add(a, base.MemoryEA(m, v(u(iL)), 2, 2))))
	aX = qB<<16 | qC
	goto h
fc:
	dF = iN
	goto fd
c2:
	qH = *I(p.Add(a, base.MemoryEA(m, v(u(dG)), 16, 4)))
	iS = 3
	dI = *I(p.Add(a, v(u(l0))+32))
	dJ = qH + dH<<(uint(iS)%32) - dI<<(uint(iS)%32)
	if dI < 1 {
		goto fr
	}
	dK = dJ
	dL = c
	iT = dI
fs:
	uH = *J(p.Add(a, base.MemoryEA(m, v(u(dL)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(dK)), 0, 8))) = uH
	iU = 8
	iV = iT + -1
	if iV != 0 {
		dK = dK + iU
		dL = dL + iU
		iT = iV
		goto fs
	}
fr:
	Fn60657(m, dG, dH)
	a = m.M
	qI = m.ExcPending
	if qI != 0 {
		goto b
	}
	qJ = *I(p.Add(a, v(u(l0))+156))
	iW = qJ
	iX = dJ
	iY = dJ
	goto c3
c1:
	dN = *I(p.Add(a, v(u(l0))+148))
	qN = *I(p.Add(a, base.MemoryEA(m, v(u(dN)), 4, 4)))
	i0 = *I(p.Add(a, v(u(l0))+32))
	i1 = qN - i0
	i2 = 0
	if i2 < i1 {
		goto ft
	}
	dO = i2
fu:
	*I(p.Add(a, v(u(dN))+4)) = dO
	qO = *I(p.Add(a, base.MemoryEA(m, v(u(dN)), 16, 4)))
	i3 = 3
	d = qO + dO<<(uint(i3)%32) - i0<<(uint(i3)%32)
	goto a
ft:
	dO = i1
	goto fu
cY:
	uU = *J(p.Add(a, base.MemoryEA(m, v(u(i4+8)), 0, 8)))
	m8 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 64, 8))) = m8
	*J(p.Add(a, v(u(g))+56)) = uU
	*J(p.Add(a, v(u(g))+48)) = m7
	*I(p.Add(a, v(u(g))+40)) = e
	*J(p.Add(a, v(u(g))+24)) = m8
	*I(p.Add(a, u(g))) = e
	uV = *J(p.Add(a, v(u(l0))+96))
	*J(p.Add(a, v(u(g))+16)) = uV
	uW = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(g))+8)) = uW
fv:
	y = g + 40
	dR = g + 64
	i9 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	if i9 == 0 {
		goto fw
	}
	qR = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 28, 4)))
	qS = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	dS = i9
	dT = qR
	bV = qS
fx:
	je = 1
	aq = bV + je
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4))) = aq
	a0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(dS+bV<<(uint(je)%32))), 0, 2))))
	if a0&64512 != 55296 {
		a1 = a0
		bW = aq
		goto E
	}
	if aq == dT {
		a1 = a0
		bW = aq
		goto E
	}
	jf = i(*H(p.Add(a, base.MemoryEA(m, v(u(dS+aq<<1)), 0, 2))))
	if jf&64512 != 56320 {
		a1 = a0
		bW = aq
		goto E
	}
	jg = bV + 2
	*I(p.Add(a, v(u(y))+32)) = jg
	a1 = a0<<10 + jf + -56613888
	bW = jg
E:
	if bW < dT {
		bX = a1
		goto aK
	}
	dU = a1
aL:
	*I(p.Add(a, base.MemoryEA(m, v(u(dR)), 0, 4))) = 0
	bX = dU
aK:
	if bX == -1 {
		goto fy
	}
	dV = g + 24
	jh = *I(p.Add(a, v(u(g))+24))
	if jh == 0 {
		goto fz
	}
	qU = *I(p.Add(a, v(u(g))+28))
	qV = *I(p.Add(a, v(u(g))+32))
	dW = jh
	dX = qU
	bZ = qV
fA:
	jm = 1
	as = bZ + jm
	*I(p.Add(a, v(u(g))+32)) = as
	a3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(dW+bZ<<(uint(jm)%32))), 0, 2))))
	if a3&64512 != 55296 {
		a4 = a3
		b0 = as
		goto F
	}
	if as == dX {
		a4 = a3
		b0 = as
		goto F
	}
	jn = i(*H(p.Add(a, base.MemoryEA(m, v(u(dW+as<<1)), 0, 2))))
	if jn&64512 != 56320 {
		a4 = a3
		b0 = as
		goto F
	}
	jo = bZ + 2
	*I(p.Add(a, v(u(g))+32)) = jo
	a4 = a3<<10 + jn + -56613888
	b0 = jo
F:
	if b0 < dX {
		b1 = a4
		goto aM
	}
	dY = a4
aN:
	*I(p.Add(a, base.MemoryEA(m, v(u(dV)), 0, 4))) = 0
	b1 = dY
aM:
	if b1 != -1 {
		goto fB
	}
	qX = 1
	*B(p.Add(a, v(u(l0))+144)) = b(qX)
aO:
	dZ = *I(p.Add(a, v(u(l0))+148))
	qZ = *I(p.Add(a, base.MemoryEA(m, v(u(dZ)), 4, 4)))
	jp = *I(p.Add(a, v(u(l0))+32))
	jq = qZ - jp
	jr = 0
	if jr < jq {
		goto fC
	}
	d0 = jr
fD:
	*I(p.Add(a, v(u(dZ))+4)) = d0
	q0 = *I(p.Add(a, base.MemoryEA(m, v(u(dZ)), 16, 4)))
	js = 3
	d = q0 + d0<<(uint(js)%32) - jp<<(uint(js)%32)
	goto a
cZ:
	dQ = i6
	goto c0
fB:
	if b1 == bX {
		goto fv
	}
	goto aO
fy:
	qY = *I(p.Add(a, v(u(g))+24))
	if qY != 0 {
		goto aO
	}
	uX = *J(p.Add(a, v(u(g))+8))
	*J(p.Add(a, u(c))) = uX
	d = c
	goto a
fw:
	cn = *J(p.Add(a, v(u(y))+8))
	m9 = *J(p.Add(a, v(u(y))+16))
	if m9 <= cn {
		bX = -1
		goto aK
	}
	fl = cn + 1
	*J(p.Add(a, v(u(y))+8)) = fl
	ja = *I(p.Add(a, u(y)))
	aZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(ja+base.I32_wrap_i64(cn)<<1)), 0, 2))))
	if aZ&64512 != 55296 {
		bU = aZ
		goto G
	}
	if fl == m9 {
		bU = aZ
		goto G
	}
	jb = i(*H(p.Add(a, base.MemoryEA(m, v(u(ja+base.I32_wrap_i64(fl)<<1)), 0, 2))))
	if jb&64512 != 56320 {
		bU = aZ
		goto G
	}
	*J(p.Add(a, v(u(y))+8)) = cn + 2
	bU = aZ<<10 + jb + -56613888
G:
	jc = 0
	ap = Fn59898(m, bU, dR, jc)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 28, 4))) = ap
	if u(ap) < 31 {
		goto fE
	}
	if ap <= -1 {
		goto fF
	}
	dU = ap
	goto aL
fE:
	qT = *I(p.Add(a, base.MemoryEA(m, v(u(dR)), 0, 4)))
	dS = qT
	dT = ap
	bV = jc
	goto fx
fF:
	jd = ap ^ -1
	*I(p.Add(a, v(u(y))+28)) = jd
	dU = jd
	goto aL
fz:
	co = *J(p.Add(a, v(u(g))+8))
	na = *J(p.Add(a, v(u(g))+16))
	if na <= co {
		b1 = -1
		goto aM
	}
	fm = co + 1
	*J(p.Add(a, v(u(g))+8)) = fm
	ji = *I(p.Add(a, u(g)))
	a2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ji+base.I32_wrap_i64(co)<<1)), 0, 2))))
	if a2&64512 != 55296 {
		bY = a2
		goto H
	}
	if fm == na {
		bY = a2
		goto H
	}
	jj = i(*H(p.Add(a, base.MemoryEA(m, v(u(ji+base.I32_wrap_i64(fm)<<1)), 0, 2))))
	if jj&64512 != 56320 {
		bY = a2
		goto H
	}
	*J(p.Add(a, v(u(g))+8)) = co + 2
	bY = a2<<10 + jj + -56613888
H:
	jk = 0
	ar = Fn59898(m, bY, dV, jk)
	a = m.M
	*I(p.Add(a, v(u(g))+28)) = ar
	if u(ar) < 31 {
		goto fG
	}
	if ar <= -1 {
		goto fH
	}
	dY = ar
	goto aN
fG:
	qW = *I(p.Add(a, base.MemoryEA(m, v(u(dV)), 0, 4)))
	dW = qW
	dX = ar
	bZ = jk
	goto fA
fH:
	jl = ar ^ -1
	*I(p.Add(a, v(u(g))+28)) = jl
	dY = jl
	goto aN
fC:
	d0 = jq
	goto fD
cV:
	aC = *J(p.Add(a, u(c)))
	fn = *J(p.Add(a, base.MemoryEA(m, v(u(jt+24)), 0, 8)))
	if cp < fn {
		goto fI
	}
	cq = aC
I:
	*J(p.Add(a, u(c))) = cq
	d = c
	goto a
cW:
	d2 = jv
	goto cX
J:
	d5 = *I(p.Add(a, v(u(l0))+148))
	q8 = *I(p.Add(a, base.MemoryEA(m, v(u(d5)), 4, 4)))
	jA = *I(p.Add(a, v(u(l0))+32))
	jB = q8 - jA
	jC = 0
	if jC < jB {
		goto fJ
	}
	d6 = jC
fK:
	*I(p.Add(a, v(u(d5))+4)) = d6
	q9 = *I(p.Add(a, base.MemoryEA(m, v(u(d5)), 16, 4)))
	jD = 3
	d = q9 + d6<<(uint(jD)%32) - jA<<(uint(jD)%32)
	goto a
fI:
	nb = fn - cp
	be = nb + aC
	jy = 1
	fo = *J(p.Add(a, v(u(l0))+96))
	if fo < aC {
		goto fL
	}
	nc = fo
fM:
	d3 = e + base.I32_wrap_i64(cp)<<(uint(jy)%32)
	d4 = e + base.I32_wrap_i64(aC)<<(uint(jy)%32)
	fp = nc - aC
	nd = nb
fN:
	if fp != 0 {
		goto fO
	}
	q3 = 1
	*B(p.Add(a, v(u(l0))+144)) = b(q3)
	goto J
fL:
	nc = aC
	goto fM
fP:
	q6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(cC+base.I32_wrap_i64(fn)<<1)), 0, 2))))
	if q6&64512 != 55296 {
		cq = be
		goto I
	}
	if fo <= be {
		cq = be
		goto I
	}
	q7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(be)<<1)), 0, 2))))
	if q7&64512 == 56320 {
		goto J
	}
	cq = be
	goto I
fO:
	q4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(d3)), 0, 2))))
	q5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(d4)), 0, 2))))
	if q4 != q5 {
		goto J
	}
	jz = 2
	ne = -1
	nf = nd + ne
	if nf != 0 {
		d3 = d3 + jz
		d4 = d4 + jz
		fp = fp + ne
		nd = nf
		goto fN
	}
	goto fP
fJ:
	d6 = jB
	goto fK
cS:
	if jN != -1 {
		goto fQ
	}
	nh = *J(p.Add(a, u(c)))
	jP = jL<<3 + jK + 8
	u2 = *J(p.Add(a, base.MemoryEA(m, v(u(jP)), 0, 8)))
	if nh == u2 {
		d = c
		goto a
	}
	*J(p.Add(a, u(jP))) = nh
fQ:
	rh = Fn59138(m, l0, c, base.I64_extend_i32_u(f+4), l3)
	a = m.M
	ri = m.ExcPending
	if ri != 0 {
		goto b
	}
	d = rh
	goto a
ac:
	jU = 0
	at = *I(p.Add(a, v(u(l0))+148))
	jV = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	jW = *I(p.Add(a, v(u(l0))+32))
	b2 = jV + jW
	if b2 < jU {
		goto fR
	}
	rl = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4)))
	if b2 <= rl {
		jY = b2
		jZ = jV
		goto fS
	}
fR:
	rm = Fn60656(m, at, b2, l3)
	a = m.M
	rn = m.ExcPending
	if rn != 0 {
		goto b
	}
	if rm == 0 {
		b3 = jU
		goto fT
	}
	jX = *I(p.Add(a, v(u(at))+4))
	jY = jX + jW
	jZ = jX
fS:
	*I(p.Add(a, v(u(at))+4)) = jY
	ro = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 16, 4)))
	b3 = ro + jZ<<3
fT:
	rp = *I(p.Add(a, u(l3)))
	if rp < 1 {
		goto fU
	}
	*I(p.Add(a, u(l3))) = 66321
	au = c
	goto k
cQ:
	u4 = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(jS+8)), 0, 8))) = u4
	if base.B2i32(nj == 0) == 0 {
		d = c
		goto a
	}
	rk = *I(p.Add(a, u(l3)))
	if 0 < rk {
		au = c
		goto k
	}
	goto ac
fU:
	rq = *I(p.Add(a, v(u(l0))+32))
	j0 = rq << 3
	j1 = b3 - j0
	j2 = 0
	b4 = j2
fV:
	u5 = *J(p.Add(a, base.MemoryEA(m, v(u(j1+b4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b3+b4)), 0, 8))) = u5
	j3 = b4 + 8
	if j2-j0+j3 != 0 {
		b4 = j3
		goto fV
	}
	j4 = *I(p.Add(a, v(u(l0))+232))
	*I(p.Add(a, v(u(l0))+232)) = j4 + -1
	if 1 < j4 {
		goto fW
	}
	Fn59137(m, l0, l3)
	a = m.M
	rr = m.ExcPending
	if rr != 0 {
		goto b
	}
fW:
	*J(p.Add(a, base.MemoryEA(m, v(u(j1)), 8, 8))) = ni
	au = b3
	goto k
cO:
	kb = *I(p.Add(a, v(u(l0))+232))
	*I(p.Add(a, v(u(l0))+232)) = kb + -1
	if 1 < kb {
		b5 = c
		goto ab
	}
	Fn59137(m, l0, l3)
	a = m.M
	rv = m.ExcPending
	if rv != 0 {
		goto b
	}
	b5 = c
	goto ab
aa:
	*I(p.Add(a, v(u(av))+4)) = kh
	rC = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 16, 4)))
	b7 = rC + kg<<3
	goto cJ
cI:
	kf = *I(p.Add(a, v(u(av))+4))
	kg = kf
	kh = kf + ke
	goto aa
cK:
	rE = *I(p.Add(a, v(u(l0))+32))
	ki = rE << 3
	kj = b7 - ki
	kk = 0
	b8 = kk
fX:
	va = *J(p.Add(a, base.MemoryEA(m, v(u(kj+b8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b7+b8)), 0, 8))) = va
	kl = b8 + 8
	if kk-ki+kl != 0 {
		b8 = kl
		goto fX
	}
	km = *I(p.Add(a, v(u(l0))+232))
	*I(p.Add(a, v(u(l0))+232)) = km + -1
	if 1 < km {
		goto fY
	}
	Fn59137(m, l0, l3)
	a = m.M
	rF = m.ExcPending
	if rF != 0 {
		goto b
	}
fY:
	*J(p.Add(a, base.MemoryEA(m, v(u(kj)), 8, 8))) = u9&16777215 + 1
	R = b7
	goto r
cM:
	eg = *I(p.Add(a, v(u(l0))+148))
	rG = *I(p.Add(a, base.MemoryEA(m, v(u(eg)), 4, 4)))
	kn = *I(p.Add(a, v(u(l0))+32))
	ko = rG - kn
	kp = 0
	if kp < ko {
		goto fZ
	}
	eh = kp
f0:
	*I(p.Add(a, v(u(eg))+4)) = eh
	rH = *I(p.Add(a, base.MemoryEA(m, v(u(eg)), 16, 4)))
	kq = 3
	d = rH + eh<<(uint(kq)%32) - kn<<(uint(kq)%32)
	goto a
cL:
	vb = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f<<3+R+24)), 0, 8))) = vb
	d = R
	goto a
fZ:
	eh = ko
	goto f0
Z:
	*I(p.Add(a, v(u(aw))+4)) = kw
	rN = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 16, 4)))
	ca = rN + kx<<3
	goto cF
cE:
	kv = *I(p.Add(a, v(u(aw))+4))
	kw = kv + ku
	kx = kv
	goto Z
cG:
	rP = *I(p.Add(a, v(u(l0))+32))
	ky = rP << 3
	kz = ca - ky
	kA = 0
	cb = kA
f1:
	ve = *J(p.Add(a, base.MemoryEA(m, v(u(kz+cb)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ca+cb)), 0, 8))) = ve
	kB = cb + 8
	if kA-ky+kB != 0 {
		cb = kB
		goto f1
	}
	kC = *I(p.Add(a, v(u(l0))+232))
	*I(p.Add(a, v(u(l0))+232)) = kC + -1
	if 1 < kC {
		goto f2
	}
	Fn59137(m, l0, l3)
	a = m.M
	rQ = m.ExcPending
	if rQ != 0 {
		goto b
	}
f2:
	*J(p.Add(a, base.MemoryEA(m, v(u(kz)), 8, 8))) = w
	ax = ca
	goto Y
X:
	*I(p.Add(a, v(u(ay))+4)) = kG
	rV = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 16, 4)))
	cd = rV + kH<<3
	goto cB
cA:
	kF = *I(p.Add(a, v(u(ay))+4))
	kG = kF + kE
	kH = kF
	goto X
cC:
	rX = *I(p.Add(a, v(u(l0))+32))
	kI = rX << 3
	kJ = cd - kI
	kK = 0
	ce = kK
f3:
	vg = *J(p.Add(a, base.MemoryEA(m, v(u(kJ+ce)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cd+ce)), 0, 8))) = vg
	kL = ce + 8
	if kK-kI+kL != 0 {
		ce = kL
		goto f3
	}
	kM = *I(p.Add(a, v(u(l0))+232))
	*I(p.Add(a, v(u(l0))+232)) = kM + -1
	if 1 < kM {
		goto f4
	}
	Fn59137(m, l0, l3)
	a = m.M
	rY = m.ExcPending
	if rY != 0 {
		goto b
	}
f4:
	*J(p.Add(a, base.MemoryEA(m, v(u(kJ)), 8, 8))) = w
	cf = cd
	goto W
cw:
	fs = cr + 1
	*J(p.Add(a, u(c))) = fs
	kR = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(cr)<<1)), 0, 2))))
	if kR&64512 != 55296 {
		goto aP
	}
	vi = *J(p.Add(a, v(u(l0))+96))
	if fs == vi {
		goto aP
	}
	r2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(fs)<<1)), 0, 2))))
	if r2&64512 != 56320 {
		d = c
		goto a
	}
	*J(p.Add(a, u(c))) = cr + 2
	d = c
	goto a
cx:
	ej = kO
	goto cy
aP:
	if kR != 10 {
		d = c
		goto a
	}
	ek = *I(p.Add(a, v(u(l0))+148))
	r3 = *I(p.Add(a, base.MemoryEA(m, v(u(ek)), 4, 4)))
	kS = *I(p.Add(a, v(u(l0))+32))
	kT = r3 - kS
	kU = 0
	if kU < kT {
		goto f5
	}
	el = kU
f6:
	*I(p.Add(a, v(u(ek))+4)) = el
	r4 = *I(p.Add(a, base.MemoryEA(m, v(u(ek)), 16, 4)))
	kV = 3
	d = r4 + el<<(uint(kV)%32) - kS<<(uint(kV)%32)
	goto a
f5:
	el = kT
	goto f6
ct:
	bg = bf + 1
	*J(p.Add(a, u(c))) = bg
	nm = *J(p.Add(a, v(u(l0))+96))
	k0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(bf)<<1)), 0, 2))))
	if k0&64512 != 55296 {
		goto aQ
	}
	if bg == nm {
		goto aQ
	}
	r8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(bg)<<1)), 0, 2))))
	if r8&64512 != 56320 {
		d = c
		goto a
	}
	*J(p.Add(a, u(c))) = bf + 2
	d = c
	goto a
cu:
	en = kX
	goto cv
aQ:
	if k0 != 13 {
		d = c
		goto a
	}
	if nm <= bg {
		d = c
		goto a
	}
	r9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(bg)<<1)), 0, 2))))
	if r9 != 10 {
		d = c
		goto a
	}
	*J(p.Add(a, u(c))) = bf + 2
	d = c
	goto a
cq:
	ft = cs + 1
	*J(p.Add(a, u(c))) = ft
	a5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(cs)<<1)), 0, 2))))
	if a5&64512 != 55296 {
		S = a5
		goto K
	}
	vl = *J(p.Add(a, v(u(l0))+96))
	if ft == vl {
		S = a5
		goto K
	}
	k5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(ft)<<1)), 0, 2))))
	if k5&64512 != 56320 {
		S = a5
		goto K
	}
	*J(p.Add(a, u(c))) = cs + 2
	S = a5<<10 + k5 + -56613888
K:
	if S&-8368 != 0 {
		d = c
		goto a
	}
	if u(S+-10) < 4 {
		goto aR
	}
	if u(S+-8232) < 2 {
		goto aR
	}
	if S != 133 {
		d = c
		goto a
	}
aR:
	eq = *I(p.Add(a, v(u(l0))+148))
	sd = *I(p.Add(a, base.MemoryEA(m, v(u(eq)), 4, 4)))
	k6 = *I(p.Add(a, v(u(l0))+32))
	k7 = sd - k6
	k8 = 0
	if k8 < k7 {
		goto f7
	}
	er = k8
f8:
	*I(p.Add(a, v(u(eq))+4)) = er
	se = *I(p.Add(a, base.MemoryEA(m, v(u(eq)), 16, 4)))
	k9 = 3
	d = se + er<<(uint(k9)%32) - k6<<(uint(k9)%32)
	goto a
cr:
	ep = k2
	goto cs
f7:
	er = k7
	goto f8
cn:
	fu = ct + 1
	*J(p.Add(a, u(c))) = fu
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(ct)<<1)), 0, 2))))
	if V&64512 != 55296 {
		goto aS
	}
	vn = *J(p.Add(a, v(u(l0))+96))
	if fu == vn {
		goto aS
	}
	le = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(fu)<<1)), 0, 2))))
	if le&64512 != 56320 {
		eu = V
		goto aT
	}
	*J(p.Add(a, u(c))) = ct + 2
	eu = V<<10 + le + -56613888
aT:
	sl = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 12, 4)))
	sm = *I(p.Add(a, base.MemoryEA(m, v(u(sl+f<<2)), 0, 4)))
	sn = Fn60258(m, sm, eu)
	a = m.M
	so = m.ExcPending
	if so != 0 {
		goto b
	}
	if sn != 0 {
		d = c
		goto a
	}
f9:
	ev = *I(p.Add(a, v(u(l0))+148))
	sp = *I(p.Add(a, base.MemoryEA(m, v(u(ev)), 4, 4)))
	lf = *I(p.Add(a, v(u(l0))+32))
	lg = sp - lf
	lh = 0
	if lh < lg {
		goto ga
	}
	ew = lh
gb:
	*I(p.Add(a, v(u(ev))+4)) = ew
	sq = *I(p.Add(a, base.MemoryEA(m, v(u(ev)), 16, 4)))
	li = 3
	d = sq + ew<<(uint(li)%32) - lf<<(uint(li)%32)
	goto a
co:
	et = lb
	goto cp
aS:
	if 255 < u(V) {
		eu = V
		goto aT
	}
	si = *I(p.Add(a, v(u(l0))+4))
	sj = *I(p.Add(a, base.MemoryEA(m, v(u(si)), 88, 4)))
	sk = i(*B(p.Add(a, base.MemoryEA(m, v(u(sj+f<<5+i(u(V)>>3))), 0, 1))))
	if i(u(sk)>>(uint(V&7)%32))&1 != 0 {
		d = c
		goto a
	}
	goto f9
ga:
	ew = lg
	goto gb
ck:
	fv = cu + 1
	*J(p.Add(a, u(c))) = fv
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(cu)<<1)), 0, 2))))
	if W&64512 != 55296 {
		goto aU
	}
	vp = *J(p.Add(a, v(u(l0))+96))
	if fv == vp {
		goto aU
	}
	ln = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(fv)<<1)), 0, 2))))
	if ln&64512 != 56320 {
		ez = W
		goto aV
	}
	*J(p.Add(a, u(c))) = cu + 2
	ez = W<<10 + ln + -56613888
aV:
	sx = *I(p.Add(a, base.MemoryEA(m, 0, 18525388, 4)))
	sy = Fn60258(m, sx+f*152+4, ez)
	a = m.M
	sz = m.ExcPending
	if sz != 0 {
		goto b
	}
	if sy == 0 {
		d = c
		goto a
	}
gc:
	eA = *I(p.Add(a, v(u(l0))+148))
	sA = *I(p.Add(a, base.MemoryEA(m, v(u(eA)), 4, 4)))
	lo = *I(p.Add(a, v(u(l0))+32))
	lp = sA - lo
	lq = 0
	if lq < lp {
		goto gd
	}
	eB = lq
ge:
	*I(p.Add(a, v(u(eA))+4)) = eB
	sB = *I(p.Add(a, base.MemoryEA(m, v(u(eA)), 16, 4)))
	lr = 3
	d = sB + eB<<(uint(lr)%32) - lo<<(uint(lr)%32)
	goto a
cl:
	ey = lk
	goto cm
aU:
	if 255 < u(W) {
		ez = W
		goto aV
	}
	su = 0
	sv = *I(p.Add(a, base.MemoryEA(m, 0, 18525388, 4)))
	sw = i(*B(p.Add(a, base.MemoryEA(m, v(u(sv+f<<5+i(u(W)>>3))), 1980, 1))))
	if i(u(sw)>>(uint(W&7)%32))&1 == su {
		d = c
		goto a
	}
	goto gc
gd:
	eB = lp
	goto ge
ch:
	fw = cv + 1
	*J(p.Add(a, u(c))) = fw
	lw = ag & 8388607
	lx = ag & 8388608
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(cv)<<1)), 0, 2))))
	if X&64512 != 55296 {
		goto aW
	}
	vr = *J(p.Add(a, v(u(l0))+96))
	if fw == vr {
		goto aW
	}
	ly = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(fw)<<1)), 0, 2))))
	if ly&64512 != 56320 {
		eE = X
		goto aX
	}
	*J(p.Add(a, u(c))) = cv + 2
	eE = X<<10 + ly + -56613888
aX:
	sI = *I(p.Add(a, base.MemoryEA(m, 0, 18525388, 4)))
	sJ = Fn60258(m, sI+lw*152+4, eE)
	a = m.M
	sK = m.ExcPending
	if sK != 0 {
		goto b
	}
	lz = base.B2i32(sJ == 0)
gf:
	if lz != 0 {
		goto gg
	}
	lA = base.B2i32(lx == 0)
gh:
	if lA != 0 {
		d = c
		goto a
	}
	eF = *I(p.Add(a, v(u(l0))+148))
	sL = *I(p.Add(a, base.MemoryEA(m, v(u(eF)), 4, 4)))
	lB = *I(p.Add(a, v(u(l0))+32))
	lC = sL - lB
	lD = 0
	if lD < lC {
		goto gi
	}
	eG = lD
gj:
	*I(p.Add(a, v(u(eF))+4)) = eG
	sM = *I(p.Add(a, base.MemoryEA(m, v(u(eF)), 16, 4)))
	lE = 3
	d = sM + eG<<(uint(lE)%32) - lB<<(uint(lE)%32)
	goto a
ci:
	eD = lt
	goto cj
aW:
	if 255 < u(X) {
		eE = X
		goto aX
	}
	sF = 0
	sG = *I(p.Add(a, base.MemoryEA(m, 0, 18525388, 4)))
	sH = i(*B(p.Add(a, base.MemoryEA(m, v(u(sG+lw<<5+i(u(X)>>3))), 1980, 1))))
	lz = base.B2i32(i(u(sH)>>(uint(X&7)%32))&1 == sF)
	goto gf
gg:
	lA = i(u(lx) >> 23)
	goto gh
gi:
	eG = lC
	goto gj
ce:
	sP = 257
	*H(p.Add(a, v(u(l0))+144)) = h(sP)
	d = c
	goto a
cf:
	eI = lG
	goto cg
cb:
	no = Fn59139(m, l0, nn, l3)
	a = m.M
	sT = m.ExcPending
	if sT != 0 {
		goto b
	}
	*J(p.Add(a, u(c))) = no
	np = *J(p.Add(a, v(u(l0))+96))
	if no < np {
		d = c
		goto a
	}
	*J(p.Add(a, u(c))) = np
	sU = 1
	*B(p.Add(a, v(u(l0))+144)) = b(sU)
	d = c
	goto a
cc:
	eK = lK
	goto cd
b8:
	fx = cw + 1
	*J(p.Add(a, u(c))) = fx
	a6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(cw)<<1)), 0, 2))))
	if a6&64512 != 55296 {
		Y = a6
		goto L
	}
	vw = *J(p.Add(a, v(u(l0))+96))
	if fx == vw {
		Y = a6
		goto L
	}
	lR = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(fx)<<1)), 0, 2))))
	if lR&64512 != 56320 {
		Y = a6
		goto L
	}
	*J(p.Add(a, u(c))) = cw + 2
	Y = a6<<10 + lR + -56613888
L:
	if Y&-8368 != 0 {
		a7 = 0
		goto q
	}
	eN = 1
	if u(Y+-10) < 4 {
		a7 = eN
		goto q
	}
	if u(Y+-8232) < 2 {
		a7 = eN
		goto q
	}
	if Y == 133 {
		a7 = eN
		goto q
	}
	a7 = 0
q:
	if a7 != base.B2i32(f != 0) {
		d = c
		goto a
	}
	eO = *I(p.Add(a, v(u(l0))+148))
	sY = *I(p.Add(a, base.MemoryEA(m, v(u(eO)), 4, 4)))
	lS = *I(p.Add(a, v(u(l0))+32))
	lT = sY - lS
	lU = 0
	if lU < lT {
		goto gk
	}
	eP = lU
gl:
	*I(p.Add(a, v(u(eO))+4)) = eP
	sZ = *I(p.Add(a, base.MemoryEA(m, v(u(eO)), 16, 4)))
	lV = 3
	d = sZ + eP<<(uint(lV)%32) - lS<<(uint(lV)%32)
	goto a
b9:
	eM = lO
	goto ca
gk:
	eP = lT
	goto gl
b5:
	aD = cx + 1
	*J(p.Add(a, u(c))) = aD
	nq = *J(p.Add(a, v(u(l0))+96))
	a8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(cx)<<1)), 0, 2))))
	if a8&64512 != 55296 {
		Z = a8
		ad = aD
		goto M
	}
	if aD == nq {
		Z = a8
		ad = aD
		goto M
	}
	l4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(aD)<<1)), 0, 2))))
	if l4&64512 != 56320 {
		Z = a8
		ad = aD
		goto M
	}
	nr = cx + 2
	*J(p.Add(a, u(c))) = nr
	Z = a8<<10 + l4 + -56613888
	ad = nr
M:
	if Z&-8368 != 0 {
		goto gm
	}
	switch Z + -10 {
	case 0, 1, 2:
		d = c
		goto a
	case 3:
		goto gn
	default:
	}
	if u(Z+-8232) < 2 {
		d = c
		goto a
	}
	if Z == 133 {
		d = c
		goto a
	}
gm:
	eS = *I(p.Add(a, v(u(l0))+148))
	s3 = *I(p.Add(a, base.MemoryEA(m, v(u(eS)), 4, 4)))
	l5 = *I(p.Add(a, v(u(l0))+32))
	l6 = s3 - l5
	l7 = 0
	if l7 < l6 {
		goto gp
	}
	eT = l7
gq:
	*I(p.Add(a, v(u(eS))+4)) = eT
	s4 = *I(p.Add(a, base.MemoryEA(m, v(u(eS)), 16, 4)))
	l8 = 3
	d = s4 + eT<<(uint(l8)%32) - l5<<(uint(l8)%32)
	goto a
b6:
	eR = lX
	goto b7
gn:
	if nq <= ad {
		d = c
		goto a
	}
	aE = ad + 1
	*J(p.Add(a, u(c))) = aE
	cg = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(ad)<<1)), 0, 2))))
	if cg&64512 != 55296 {
		eU = cg
		fy = aE
		goto aY
	}
	vy = *J(p.Add(a, v(u(l0))+96))
	if aE == vy {
		eU = cg
		fy = aE
		goto aY
	}
	l9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(aE)<<1)), 0, 2))))
	if l9&64512 != 56320 {
		bh = aE
		goto gr
	}
	ns = ad + 2
	*J(p.Add(a, u(c))) = ns
	eU = cg<<10 + l9 + 9216
	fy = ns
aY:
	if eU&65535 == 10 {
		d = c
		goto a
	}
	bh = fy
gr:
	nt = bh + -1
	*J(p.Add(a, u(c))) = nt
	if bh < 2 {
		d = c
		goto a
	}
	s5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(nt)<<1)), 0, 2))))
	if s5&-1024&65535 != 56320 {
		d = c
		goto a
	}
	s6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(af+base.I32_wrap_i64(bh)<<1)), 0, 2))))
	if s6&64512 != 55296 {
		d = c
		goto a
	}
	*J(p.Add(a, u(c))) = bh + -2
	d = c
	goto a
gp:
	eT = l6
	goto gq
b2:
	fz = cy + 1
	*J(p.Add(a, u(c))) = fz
	a9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(cy)<<1)), 0, 2))))
	if a9&64512 != 55296 {
		q = a9
		goto N
	}
	vA = *J(p.Add(a, v(u(l0))+96))
	if fz == vA {
		q = a9
		goto N
	}
	me = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(fz)<<1)), 0, 2))))
	if me&64512 != 56320 {
		q = a9
		goto N
	}
	*J(p.Add(a, u(c))) = cy + 2
	q = a9<<10 + me + -56613888
N:
	if 55295 < u(q) {
		goto gs
	}
	ta = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>4)&268435454)), 11355840, 2))))
	ch = ta<<2 + q&31
O:
	te = i(*H(p.Add(a, base.MemoryEA(m, v(u(ch<<1)), 11355840, 2))))
	if base.B2i32(f != 0)^(base.B2i32(q == 9)|base.B2i32(te&31 == 12)) != 0 {
		d = c
		goto a
	}
	eX = *I(p.Add(a, v(u(l0))+148))
	tf = *I(p.Add(a, base.MemoryEA(m, v(u(eX)), 4, 4)))
	mg = *I(p.Add(a, v(u(l0))+32))
	mh = tf - mg
	mi = 0
	if mi < mh {
		goto gt
	}
	eY = mi
gu:
	*I(p.Add(a, v(u(eX))+4)) = eY
	tg = *I(p.Add(a, base.MemoryEA(m, v(u(eX)), 16, 4)))
	mj = 3
	d = tg + eY<<(uint(mj)%32) - mg<<(uint(mj)%32)
	goto a
b3:
	eW = mb
	goto b4
gs:
	if 65535 < u(q) {
		goto gv
	}
	if u(q) < 56320 {
		goto gw
	}
	mf = 0
gx:
	tb = i(*H(p.Add(a, base.MemoryEA(m, v(u(mf+i(u(q)>>4)&268435454)), 11355840, 2))))
	ch = tb<<2 + q&31
	goto O
gv:
	if 1114111 < u(q) {
		ch = 4876
		goto O
	}
	tc = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>10)&4194302)), 11360000, 2))))
	td = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(q)>>4)&126+tc<<1)), 11355840, 2))))
	ch = td<<2 + q&31
	goto O
gw:
	mf = 640
	goto gx
gt:
	eY = mh
	goto gu
V:
	eZ = *I(p.Add(a, v(u(l0))+148))
	ti = *I(p.Add(a, base.MemoryEA(m, v(u(eZ)), 4, 4)))
	mk = *I(p.Add(a, v(u(l0))+32))
	ml = ti - mk
	mm = 0
	if mm < ml {
		goto gy
	}
	e0 = mm
gz:
	*I(p.Add(a, v(u(eZ))+4)) = e0
	tj = *I(p.Add(a, base.MemoryEA(m, v(u(eZ)), 16, 4)))
	mn = 3
	d = tj + e0<<(uint(mn)%32) - mk<<(uint(mn)%32)
	goto a
b1:
	vC = *J(p.Add(a, v(u(l0))+88))
	if nu == vC {
		d = c
		goto a
	}
	goto V
gy:
	e0 = ml
	goto gz
bY:
	fA = cz + 1
	*J(p.Add(a, u(c))) = fA
	ba = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(cz)<<1)), 0, 2))))
	if ba&64512 != 55296 {
		s = ba
		goto P
	}
	vE = *J(p.Add(a, v(u(l0))+96))
	if fA == vE {
		s = ba
		goto P
	}
	ms = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+base.I32_wrap_i64(fA)<<1)), 0, 2))))
	if ms&64512 != 56320 {
		s = ba
		goto P
	}
	*J(p.Add(a, u(c))) = cz + 2
	s = ba<<10 + ms + -56613888
P:
	if 55295 < u(s) {
		goto gA
	}
	tn = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(s)>>4)&268435454)), 11355840, 2))))
	ci = tn<<2 + s&31
Q:
	tr = i(*H(p.Add(a, base.MemoryEA(m, v(u(ci<<1)), 11355840, 2))))
	if base.B2i32(f != 0)^base.B2i32(tr&31 == 9) != 0 {
		d = c
		goto a
	}
	e3 = *I(p.Add(a, v(u(l0))+148))
	ts = *I(p.Add(a, base.MemoryEA(m, v(u(e3)), 4, 4)))
	mu = *I(p.Add(a, v(u(l0))+32))
	mv = ts - mu
	mw = 0
	if mw < mv {
		goto gB
	}
	e4 = mw
gC:
	*I(p.Add(a, v(u(e3))+4)) = e4
	tt = *I(p.Add(a, base.MemoryEA(m, v(u(e3)), 16, 4)))
	mx = 3
	d = tt + e4<<(uint(mx)%32) - mu<<(uint(mx)%32)
	goto a
bZ:
	e2 = mp
	goto b0
gA:
	if 65535 < u(s) {
		goto gD
	}
	if u(s) < 56320 {
		goto gE
	}
	mt = 0
gF:
	to = i(*H(p.Add(a, base.MemoryEA(m, v(u(mt+i(u(s)>>4)&268435454)), 11355840, 2))))
	ci = to<<2 + s&31
	goto Q
gD:
	if 1114111 < u(s) {
		ci = 4876
		goto Q
	}
	tp = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(s)>>10)&4194302)), 11360000, 2))))
	tq = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(s)>>4)&126+tp<<1)), 11355840, 2))))
	ci = tq<<2 + s&31
	goto Q
gE:
	mt = 640
	goto gF
gB:
	e4 = mv
	goto gC
bW:
	e6 = mz
	goto bX
}
func Fn64771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var cT, fp, c, y, aZ, ai, a0, cU, fq, cV, cW, aj, fr, cX, cY, l i
	var fs, cZ, ft, c0, r, W, a1, a2, fu, c1, g, fv, fw, a3, c2, fx i
	var fy, c3, c4, c5, c6, c7, fz, ak, al, s, A, n, fA, fB, fC, fD i
	var fE, c8, e, c9, fF, C, fG, fH, a4, da, fI, a5, db, R, dc, a6 i
	var fJ, fK, fL, dd, X, fM, a7, a8, fN, fO, a9, de, am, df, ba, dg i
	var bb, fP, bc, bd, fQ, be, bf, fR, fS, fT, fU, fV, dh, fW, di, fX i
	var fY, fZ, f0, f1, bg, f2, f3, f4, an, f5, dj, dk, ao, f6, f7, f8 i
	var dl, f9, ga, gb, gc, gd, ge, gf, ap, gg, gh, gi, bh, gj, gk, gl i
	var gm, gn, gp, gq, gr, gs, aq, gt, gu, gv, bi, gw, gx, gy, gz, gA i
	var gB, gC, gD, gE, ar, gF, gG, gH, bj, gI, gJ, gK, gL, gM, gN, as i
	var gO, gP, gQ, gR, gS, gT, dm, gU, gV, gW, gX, gY, gZ, g0, at, g1 i
	var g2, g3, bk, g4, g5, g6, g7, g8, g9, ha, hb, hc, au, hd, he, hf i
	var bl, hg, hh, hi, hj, hk, hl, hm, hn, ho, av, hp, hq, hr, bm, hs i
	var ht, hu, hv, hw, hx, aw, hy, hz, hA, hB, dn, hC, hD, hE, hF, hG i
	var hH, hI, hJ, hK, hL, hM, hN, ax, hO, hP, hQ, bn, hR, hS, hT, hU i
	var hV, hW, ay, hX, hY, hZ, h0, h1, do, az, dp, h2, bo, aa, dq, dr i
	var ds, t, bp, h3, h4, aA, h5, h6, h7, h8, h9, ia, ib, aB, ic, id i
	var ie, bq, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, aC, ir, is i
	var it, br, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, aD, dt, iE, iF i
	var iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, aE, iQ, iR, iS, bs, iT i
	var iU, iV, iW, iX, iY, du, iZ, i0, i1, i2, i3, aF, i4, i5, i6, bt i
	var i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, dv, dw, jj, jk i
	var jl, jm, aG, jn, jo, jp, bu, jq, jr, js, jt, ju, jv, jw, jx, jy i
	var jz, aH, jA, jB, jC, bv, jD, jE, jF, jG, jH, jI, bw, dx, jJ, jK i
	var jL, dy, bx, dz, by, dA, dB, dC, aI, dD, jM, jN, jO, aJ, jP, jQ i
	var jR, bz, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, dE i
	var dF, j5, j6, j7, j8, aK, j9, ka, kb, bA, kc, kd, ke, kf, kg, kh i
	var ki, kj, kk, kl, aL, km, kn, ko, bB, kp, kq, kr, ks, kt, ku, bC i
	var dG, kv, kw, kx, dH, bD, dI, bE, dJ, dK, dL, aM, dM, ky, kz, kA i
	var aN, kB, kC, kD, bF, kE, kF, kG, kH, kI, kJ, kK, kL, kM, dN, kN i
	var kO, kP, bG, kQ, bH, kR, kS, kT, kU, bI, bJ, kV, kW, kX, bK, kY i
	var bL, kZ, k0, k1, k2, k3, k4, k5, k6, dO, k7, k8, k9, la, lb, bM i
	var lc, bN, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, bO, lp i
	var bP, lq, lr, ls, lt, lu, lv, E, lw, lx, ly, lz, lA, lB, lC, G i
	var bQ, lD, dP, dQ, dR, lE, lF, dS, dT, lG, lH, lI, dU, lJ, lK, lL i
	var bR, lM, bS, lN, lO, lP, lQ, bT, bU, lR, lS, lT, bV, lU, bW, lV i
	var lW, lX, lY, lZ, ma, mb, mc, dV, md, me, mf, mg, mh, bX, mi, bY i
	var mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, bZ, mv, b0, mw i
	var mx, my, mz, mA, mB, O, mC, mD, mE, mF, mG, mH, mI, b1, mJ, b2 i
	var mK, mL, mM, mN, mO, mP, mQ, b3, mR, mS, dW, dX, mT, mU, mV, mW i
	var dY, mX, mY, mZ, b4, m0, b5, m1, m2, m3, m4, b6, b7, m5, m6, m7 i
	var b8, m8, b9, m9, na, nb, nc, nd, ne, nf, ng, dZ, nh, ni, nj, nk i
	var nl, ca, nm, cb, nn, no, np, nq, nr, ns, nt, nu, nv, w, nw, nx i
	var ny, nz, nA, nB, nC, d0, nD, nE, o, cc, d1, nF, nG, nH, d2, nI i
	var nJ, nK, aO, d3, d4, d5, nL, nM, nN, cd, nO, ce, nP, nQ, nR, nS i
	var nT, nU, nV, nW, nX, cf, nY, cg, nZ, n0, n1, n2, n3, n4, q, n5 i
	var d6, n6, n7, n8, n9, oa, ob, oc, d7, od, oe, of, og, K, oh, oi i
	var ch, d8, oj, ci, d9, T, ea, cj, ok, ol, om, eb, Y, on, ck, cl i
	var oo, op, cm, ec, aP, ed, cn, ee, co, oq, cp, cq, or, cr, cs, os i
	var ot, ou, ef, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, eg, oG i
	var oH, oI, oJ, eh, oK, oL, oM, oN, oO, oP, oQ, oR, ei, oS, ej, oT i
	var oU, oV, oW, oX, oY, oZ, o0, o1, ek, o2, o3, o4, el, o5, o6, o7 i
	var em, o8, o9, pa, en, pb, pc, pd, eo, pe, pf, pg, ph, pi, pj, ep i
	var pk, pl, pm, eq, pn, po, pp, pq, pr, ps, er, pt, pu, pv, es, pw i
	var px, py, et, pz, pA, pB, eu, pC, pD, pE, ev, pF, pG, pH, ew, pI i
	var pJ, pK, ex, pL, pM, pN, ey, pO, pP, pQ, pR, pS, ez, eA, pT, pU i
	var eB, pV, pW, pX, eC, pY, pZ, p0, eD, p1, p2, p3, eE, p4, p5, p6 i
	var eF, p7, p8, p9, eG, qa, qb, qc, ct, qd, eH, qe, qf, qg, eI, qh i
	var qi, qj, eJ, qk, ql, qm, f, z, x, eK, qn, qo, qp, qq, qr, eL i
	var qs, qt, qu, qv, qw, eM, qx, aQ, qy, qz, qA, aR, eN, eO, qB, qC i
	var qD, qE, qF, qG, qH, eP, qI, qJ, qK, qL, qM, eQ, aS, ab, eR, qN i
	var eS, qO, qP, qQ, qR, cu, qS, cv, qT, L, qU, qV, cw, eT, qW, cx i
	var eU, V, eV, cy, qX, qY, qZ, eW, Z, q0, cz, cA, q1, q2, cB, eX i
	var aT, eY, cC, eZ, cD, q3, cE, cF, q4, cG, cH, q5, q6, q7, q8, q9 i
	var ra, rb, cI, aU i
	var rc, ac, rd, re, rf, ad, rg, rh, ri, cJ, rj, rk, rl, rm, rn, ro j
	var rp, rq, rr, rs, rt, e0, ru, rv, rw, rx, e1, ae, e2, af, ry, rz j
	var rA, e3, rB, rC, rD, e4, rE, rF, rG, rH, e5, rI, rJ, rK, e6, N j
	var cK, rL, cL, rM, rN, cM, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX j
	var rY, rZ j
	var e7, cN, e8, P, e9, fa, fb, r0, cO, fc, cP, fd, fe, ag, aV, ff d
	var aW, r1, fg, cQ, fh, Q, fi, fj, fk, r2, cR, fl, cS, fm, fn, ah d
	var aX, fo, aY, r3 d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fR, fU, n6, of, ov, oC, oI, oP, oY, o0, qo, qB, qE, q5, q8, ra
	cT = 0
	fp = m.G0
	c = fp - 848
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 28, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	a0 = *I(p.Add(a, v(u(l7))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 732, 4))) = a0
	if a0 == cT {
		goto X
	}
	base.MemoryFill(m, c+220, i(0), a0)
X:
	cU = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 736, 4))) = cU
	if y == cU {
		aj = cT
		goto t
	}
	fq = *I(p.Add(a, v(u(c))+732))
	cV = fq + 4
	if u(cV) <= u(aZ) {
		aj = cV
		goto t
	}
	cW = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(cW)
	aU = cW
f:
	m.G0 = c + 848
	return aU
t:
	*I(p.Add(a, u(l5))) = aZ - aj
	fr = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(fr)
	*I(p.Add(a, u(l4))) = ai + aj
	cX = *I(p.Add(a, u(l7)))
	cY = *I(p.Add(a, v(u(l7))+4))
	if cX != cY {
		goto Y
	}
	eO = 0
Z:
	aS = eO
	ab = 0
g:
	eR = 0
	qN = i(*B(p.Add(a, u(l11))))
	eS = base.B2i32(ab == eR) & qN
	if y == eR {
		goto u
	}
	if eS == 0 {
		goto u
	}
	if l10 == 0 {
		goto aa
	}
	qO = i(*H(p.Add(a, v(u(c))+738)))
	qP = qO | 2
	*H(p.Add(a, v(u(c))+738)) = h(qP)
aa:
	if aS&1 == 0 {
		goto ab
	}
	qQ = i(*H(p.Add(a, v(u(c))+738)))
	qR = qQ | 1
	*H(p.Add(a, v(u(c))+738)) = h(qR)
ab:
	cu = *I(p.Add(a, v(u(c))+732))
	if u(aj) < u(cu+4) {
		goto ac
	}
	qS = *I(p.Add(a, v(u(c))+736))
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = qS
	if cu == 0 {
		goto ad
	}
	base.MemoryCopy(m, ai+4, c+220, cu)
ad:
	cv = 0
	qT = i(*B(p.Add(a, u(l11))))
	if qT == cv {
		cI = cv
		goto h
	}
	aU = cv
	goto f
i:
	eQ = 0
	*B(p.Add(a, u(l11))) = b(eQ)
	aS = W
	ab = eQ
	goto g
ae:
	qB = Fn9629(m, C)
	a = m.M
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	qD = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	qE = Fn7951(m, l12+16, qD)
	a = m.M
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	qG = *I(p.Add(a, u(e)))
	qH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	eP = Fn9782(m, c+48, qG, qH)
	a = m.M
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
	qJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 51, 1))))
	if -1 < qJ {
		goto af
	}
	qK = *I(p.Add(a, v(u(l12))+40))
	qL = *I(p.Add(a, v(u(l12))+48))
	Fn9018(m, qK, qL&2147483647)
	a = m.M
af:
	rY = *J(p.Add(a, base.MemoryEA(m, v(u(eP)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l12+40)), 0, 8))) = rY
	qM = *I(p.Add(a, base.MemoryEA(m, v(u(eP+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l12+48)), 0, 4))) = qM
	aS = W
	ab = 4154
	goto g
Y:
	l = l12 + 28
	fs = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 16, 4)))
	cZ = c + 192
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	c0 = 0
	r = cX
	W = c0
	a1 = fs * l9 * 24
	a2 = c0
ag:
	fu = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4)))
	c1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(r+24)), 0, 2))))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(fu+c1<<2)), 0, 4)))
	fv = *I(p.Add(a, v(u(l7))+28))
	fw = *I(p.Add(a, u(l2)))
	a3 = 0
	*I(p.Add(a, v(u(c))+200)) = a3
	*B(p.Add(a, v(u(c))+196)) = b(a3)
	*I(p.Add(a, v(u(c))+192)) = a3
	c2 = r + 8
	fx = i(*B(p.Add(a, base.MemoryEA(m, v(u(c2)), 0, 1))))
	if fx != 0 {
		c3 = 1
		goto ah
	}
	fy = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+17)), 0, 1))))
	c3 = fy
ah:
	c4 = *I(p.Add(a, u(l5)))
	if u(c4) < 8 {
		goto i
	}
	if c3&1 != 0 {
		goto ai
	}
	c5 = 22
aj:
	if l10 != 0 {
		goto ak
	}
	c6 = 22
al:
	c7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(r+c6)), 0, 2))))
	if u(c4) < u(c7+2) {
		goto i
	}
	fz = *I(p.Add(a, u(l8)))
	ak = fz + a1
	al = base.B2i32(y != 0) & base.B2i32(u(fv) <= u(a2))
	if al != 0 {
		goto am
	}
	s = ak
an:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8))) = 0
	if al != 0 {
		goto ao
	}
	A = ak + 2
ap:
	*H(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 2))) = h(c7)
	if al != 0 {
		goto aq
	}
	n = ak + 8
ar:
	fA = *I(p.Add(a, u(l4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = fA
	fB = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	fC = *I(p.Add(a, base.MemoryEA(m, v(u(fB)), 168, 4)))
	fD = m.T0[fC].(func(*base.Module, i) i)(m, g)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	*H(p.Add(a, u(s))) = h(fD)
	if al != 0 {
		goto as
	}
	c8 = ak + 4
at:
	e = fw + ft*l3<<3 + c1<<3
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c8)), 0, 1))) = b(base.B2i32(c9 == 0))
	if c9 != 0 {
		goto au
	}
	fF = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if fF != 0 {
		goto av
	}
	C = Fn9626(m, c+48)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	fH = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	a4 = 0
	da = Fn64572(m, fH, 65536, a4, a4)
	a = m.M
	if da == a4 {
		goto aw
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(da)), 0, 8))) = 3
aw:
	fI = *I(p.Add(a, u(C)))
	a5 = 0
	db = Fn64572(m, fI, 2, a5, a5)
	a = m.M
	if db == a5 {
		goto ax
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(db)), 0, 8))) = 13966
ax:
	R = 58
ay:
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(R+i(k[12]))), 0, 1))))
	if dc == 47 {
		goto v
	}
	if dc == 92 {
		goto v
	}
	R = R + -1
	goto ay
az:
	eO = aR
	goto Z
ai:
	c5 = 20
	goto aj
ak:
	c6 = c5
	goto al
am:
	s = c + 192
	goto an
ao:
	A = cZ | 2
	goto ap
aq:
	n = c + 200
	goto ar
a:
	return 0
as:
	c8 = cZ | 4
	goto at
j:
	eN = r + 36
	if eN != cY {
		r = eN
		W = aR
		a1 = a1 + 24
		a2 = a2 + 1
		goto ag
	}
	goto az
au:
	f0 = *I(p.Add(a, u(g)))
	f1 = *I(p.Add(a, base.MemoryEA(m, v(u(f0)), 168, 4)))
	bg = m.T0[f1].(func(*base.Module, i) i)(m, g)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	switch bg + -1 {
	case 0:
		goto aA
	case 1:
		goto aB
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5, 6, 12, 13:
		goto w
	case 7:
		goto aF
	case 8:
		goto aG
	case 9:
		goto aH
	case 10:
		goto aI
	case 11:
		goto aJ
	case 14:
		goto aK
	default:
	}
	if bg == 246 {
		goto aL
	}
	if bg != 254 {
		goto w
	}
aK:
	f3 = *I(p.Add(a, u(g)))
	f4 = *I(p.Add(a, base.MemoryEA(m, v(u(f3)), 308, 4)))
	an = m.T0[f4].(func(*base.Module, i) i)(m, g)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	dj = i(*B(p.Add(a, u(c2))))
	dk = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+17)), 0, 1))))
	ao = i(*H(p.Add(a, u(A))))
	f6 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 152, 4)))
	if y != 0 {
		goto aM
	}
	az = 0
aN:
	dp = dj | dk
	h2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+5)), 0, 1))))
	bo = *I(p.Add(a, u(n)))
	aa = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 808, 4))) = aa
	*I(p.Add(a, v(u(c))+768)) = aa
	*I(p.Add(a, v(u(c))+752)) = aa
	if h2&1 != 0 {
		goto aO
	}
	dq = aa
aP:
	if dk&1 != 0 {
		goto aQ
	}
	dr = az
aR:
	if l10&1 != 0 {
		goto aS
	}
	ds = az
aT:
	if dj&1 != 0 {
		goto aU
	}
	t = ds
aV:
	bp = bo + t
	h3 = *I(p.Add(a, u(e)))
	h4 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aA = Fn28777(m, an, bp, ao, l6, h3, h4, f6, c+808, c+768, c+752)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	h6 = *I(p.Add(a, v(u(c))+752))
	h7 = *I(p.Add(a, u(e)))
	h8 = *I(p.Add(a, v(u(e))+4))
	if u(h7+h8) <= u(h6) {
		goto aW
	}
	if l10&dp != 0 {
		z = t
		x = 1074
		goto c
	}
	h9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 39, 1))))
	if -1 < h9 {
		goto aX
	}
	*I(p.Add(a, v(u(l12))+32)) = 6
	ia = *I(p.Add(a, v(u(l12))+28))
	aB = ia
aY:
	ic = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 6, 1))) = b(ic)
	id = i(*H(p.Add(a, base.MemoryEA(m, 0, 349242, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aB+4)), 0, 2))) = h(id)
	ie = *I(p.Add(a, k[13]))
	*I(p.Add(a, u(aB))) = ie
	bq = Fn9646(m, c+48, 1542765)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	Fn64772(m, e, bq)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto aZ
	}
	eC = 4153
	pY = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < pY {
		z = t
		x = eC
		goto c
	}
	pZ = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4)))
	p0 = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, pZ, p0&2147483647)
	a = m.M
	z = t
	x = eC
c:
	if x == 0 {
		goto a0
	}
	eK = x
a1:
	qn = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	qo = Fn7951(m, l12+16, qn)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	qq = *I(p.Add(a, u(e)))
	qr = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	eL = Fn9782(m, c+48, qq, qr)
	a = m.M
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	qt = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 51, 1))))
	if -1 < qt {
		goto a2
	}
	qu = *I(p.Add(a, v(u(l12))+40))
	qv = *I(p.Add(a, v(u(l12))+48))
	Fn9018(m, qu, qv&2147483647)
	a = m.M
a2:
	rX = *J(p.Add(a, base.MemoryEA(m, v(u(eL)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l12+40)), 0, 8))) = rX
	qw = *I(p.Add(a, base.MemoryEA(m, v(u(eL+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l12+48)), 0, 4))) = qw
	aS = W
	ab = eK
	goto g
av:
	if y == 0 {
		aR = W
		goto j
	}
	dh = 1
	fW = i(*H(p.Add(a, base.MemoryEA(m, v(u(r+26)), 0, 2))))
	di = c + 220 + fW
	fX = i(*B(p.Add(a, base.MemoryEA(m, v(u(di)), 0, 1))))
	fY = i(*H(p.Add(a, base.MemoryEA(m, v(u(r+28)), 0, 2))))
	fZ = i(j(fX) | j(dh<<(uint(fY)%32)))
	*B(p.Add(a, u(di))) = b(fZ)
	aR = dh
	goto j
v:
	a6 = 0
	if j(1)<<(uint(base.I64_extend_i32_u(R+-3))%64)&70368748896256 == 0 {
		X = a6
		goto k
	}
	fJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(R+i(k[14]))), 0, 1))))
	if fJ != 112 {
		X = a6
		goto k
	}
	fK = i(*B(p.Add(a, base.MemoryEA(m, v(u(R+i(k[15]))), 0, 1))))
	if fK != 108 {
		X = a6
		goto k
	}
	fL = i(*B(p.Add(a, base.MemoryEA(m, v(u(R+i(k[16]))), 0, 1))))
	if fL == 95 {
		goto a3
	}
	dd = 0
a4:
	X = dd
k:
	if X == 0 {
		goto x
	}
	fM = *I(p.Add(a, u(C)))
	a7 = 0
	a8 = Fn64572(m, fM, 512, a7, a7)
	a = m.M
	if a8 == a7 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4))) = X
	fN = Fn9478(m, X)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4))) = fN
x:
	fO = *I(p.Add(a, u(C)))
	a9 = 0
	de = Fn64572(m, fO, 128, a9, a9)
	a = m.M
	if de == a9 {
		goto a5
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(de)), 0, 8))) = 823
a5:
	am = 54
a6:
	df = i(*B(p.Add(a, base.MemoryEA(m, v(u(am+i(k[16]))), 0, 1))))
	if df == 47 {
		goto y
	}
	if df == 92 {
		goto y
	}
	ba = -1
	dg = am + ba
	if dg != ba {
		am = dg
		goto a6
	}
	bb = ba
a7:
	fP = *I(p.Add(a, u(C)))
	bc = 0
	bd = Fn64572(m, fP, 64, bc, bc)
	a = m.M
	if bd == bc {
		goto a8
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bd)), 4, 4))) = 53 - bb
	*I(p.Add(a, u(bd))) = bb + 516555
a8:
	fQ = *I(p.Add(a, u(C)))
	be = 0
	bf = Fn64572(m, fQ, 256, be, be)
	a = m.M
	if bf == be {
		goto a9
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bf)), 4, 4))) = 10
	*I(p.Add(a, u(bf))) = 40354
a9:
	*I(p.Add(a, v(u(c))+16)) = 1506971
	fR = Fn9627(m, C, 13966, c+16)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto ba
	}
	goto ae
a3:
	dd = 305676
	goto a4
ba:
	fT = i(m.ExcTag)
	rc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fU = Fn9629(m, C)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	{
		m.ExcTag = u(fT)
		m.ExcVals[0] = v(rc)
		m.ExcPending = 1
	}
	goto a
y:
	bb = am
	goto a7
a0:
	eM = *I(p.Add(a, u(l5)))
	qx = i(*H(p.Add(a, u(A))))
	aQ = z + qx
	if u(eM) < u(aQ) {
		goto i
	}
	*I(p.Add(a, u(l5))) = eM - aQ
	qy = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l4))) = qy + aQ
	qz = i(*H(p.Add(a, v(u(c))+736)))
	qA = qz + aQ
	*H(p.Add(a, v(u(c))+736)) = h(qA)
	aR = W
	goto j
b:
	z = 0
	x = f
	goto c
bb:
	eJ = 4153
	qk = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < qk {
		f = eJ
		goto b
	}
	ql = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	qm = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, ql, qm&2147483647)
	a = m.M
	f = eJ
	goto b
bc:
	eI = 4153
	qh = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < qh {
		f = eI
		goto b
	}
	qi = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	qj = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, qi, qj&2147483647)
	a = m.M
	f = eI
	goto b
bd:
	eH = 4153
	qe = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < qe {
		f = eH
		goto b
	}
	qf = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	qg = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, qf, qg&2147483647)
	a = m.M
	f = eH
	goto b
l:
	qd = 4
	*H(p.Add(a, u(A))) = h(qd)
	f = ct
	goto b
be:
	eG = 4153
	qa = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < qa {
		f = eG
		goto b
	}
	qb = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	qc = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, qb, qc&2147483647)
	a = m.M
	f = eG
	goto b
bf:
	eF = 4153
	p7 = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < p7 {
		f = eF
		goto b
	}
	p8 = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	p9 = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, p8, p9&2147483647)
	a = m.M
	f = eF
	goto b
bg:
	eE = 4153
	p4 = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < p4 {
		f = eE
		goto b
	}
	p5 = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	p6 = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, p5, p6&2147483647)
	a = m.M
	f = eE
	goto b
bh:
	eD = 4153
	p1 = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < p1 {
		f = eD
		goto b
	}
	p2 = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	p3 = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, p2, p3&2147483647)
	a = m.M
	f = eD
	goto b
bi:
	eB = 4153
	pV = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < pV {
		z = t
		x = eB
		goto c
	}
	pW = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4)))
	pX = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, pW, pX&2147483647)
	a = m.M
	z = t
	x = eB
	goto c
d:
	f = 4153
	goto b
z:
	pT = *I(p.Add(a, base.MemoryEA(m, v(u(eA)), 0, 4)))
	pU = *I(p.Add(a, base.MemoryEA(m, v(u(ez)), 0, 4)))
	Fn9018(m, pT, pU&2147483647)
	a = m.M
	goto d
bj:
	pS = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 819, 1))))
	if 0 <= pS {
		goto d
	}
	ez = c + 816
	eA = bs
	goto z
bk:
	pR = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 779, 1))))
	if pR < 0 {
		ez = c + 776
		eA = bt
		goto z
	}
	goto d
bl:
	ey = 4153
	pO = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < pO {
		f = ey
		goto b
	}
	pP = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	pQ = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, pP, pQ&2147483647)
	a = m.M
	f = ey
	goto b
bm:
	ex = 4153
	pL = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < pL {
		f = ex
		goto b
	}
	pM = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4)))
	pN = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, pM, pN&2147483647)
	a = m.M
	f = ex
	goto b
bn:
	ew = 4153
	pI = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < pI {
		f = ew
		goto b
	}
	pJ = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	pK = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, pJ, pK&2147483647)
	a = m.M
	f = ew
	goto b
bo:
	ev = 4153
	pF = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < pF {
		f = ev
		goto b
	}
	pG = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4)))
	pH = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, pG, pH&2147483647)
	a = m.M
	f = ev
	goto b
bp:
	eu = 4153
	pC = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < pC {
		f = eu
		goto b
	}
	pD = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	pE = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, pD, pE&2147483647)
	a = m.M
	f = eu
	goto b
bq:
	et = 4153
	pz = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < pz {
		f = et
		goto b
	}
	pA = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4)))
	pB = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, pA, pB&2147483647)
	a = m.M
	f = et
	goto b
br:
	es = 4153
	pw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 779, 1))))
	if -1 < pw {
		f = es
		goto b
	}
	px = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 4)))
	py = *I(p.Add(a, v(u(c))+776))
	Fn9018(m, px, py&2147483647)
	a = m.M
	f = es
	goto b
bs:
	er = 4153
	pt = i(*S(p.Add(a, v(u(c))+763)))
	if -1 < pt {
		f = er
		goto b
	}
	pu = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 4)))
	pv = *I(p.Add(a, v(u(c))+760))
	Fn9018(m, pu, pv&2147483647)
	a = m.M
	f = er
	goto b
bt:
	pq = i(*S(p.Add(a, v(u(c))+751)))
	if -1 < pq {
		goto d
	}
	pr = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 4)))
	ps = *I(p.Add(a, v(u(c))+748))
	Fn9018(m, pr, ps&2147483647)
	a = m.M
	goto d
bu:
	eq = 4153
	pn = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 779, 1))))
	if -1 < pn {
		f = eq
		goto b
	}
	po = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 4)))
	pp = *I(p.Add(a, v(u(c))+776))
	Fn9018(m, po, pp&2147483647)
	a = m.M
	f = eq
	goto b
bv:
	ep = 4153
	pk = i(*S(p.Add(a, v(u(c))+763)))
	if -1 < pk {
		f = ep
		goto b
	}
	pl = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 4)))
	pm = *I(p.Add(a, v(u(c))+760))
	Fn9018(m, pl, pm&2147483647)
	a = m.M
	f = ep
	goto b
bw:
	ph = i(*S(p.Add(a, v(u(c))+751)))
	if -1 < ph {
		goto d
	}
	pi = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 4)))
	pj = *I(p.Add(a, v(u(c))+748))
	Fn9018(m, pi, pj&2147483647)
	a = m.M
	goto d
bx:
	eo = 4153
	pe = i(*S(p.Add(a, v(u(c))+763)))
	if -1 < pe {
		f = eo
		goto b
	}
	pf = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
	pg = *I(p.Add(a, v(u(c))+760))
	Fn9018(m, pf, pg&2147483647)
	a = m.M
	f = eo
	goto b
by:
	en = 4153
	pb = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 779, 1))))
	if -1 < pb {
		f = en
		goto b
	}
	pc = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 4)))
	pd = *I(p.Add(a, v(u(c))+776))
	Fn9018(m, pc, pd&2147483647)
	a = m.M
	f = en
	goto b
bz:
	em = 4153
	o8 = i(*S(p.Add(a, v(u(c))+763)))
	if -1 < o8 {
		f = em
		goto b
	}
	o9 = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 0, 4)))
	pa = *I(p.Add(a, v(u(c))+760))
	Fn9018(m, o9, pa&2147483647)
	a = m.M
	f = em
	goto b
bA:
	el = 4153
	o5 = i(*S(p.Add(a, v(u(c))+751)))
	if -1 < o5 {
		f = el
		goto b
	}
	o6 = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 4)))
	o7 = *I(p.Add(a, v(u(c))+748))
	Fn9018(m, o6, o7&2147483647)
	a = m.M
	f = el
	goto b
bB:
	ek = 4153
	o2 = i(*S(p.Add(a, v(u(c))+751)))
	if -1 < o2 {
		f = ek
		goto b
	}
	o3 = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 4)))
	o4 = *I(p.Add(a, v(u(c))+748))
	Fn9018(m, o3, o4&2147483647)
	a = m.M
	f = ek
	goto b
bC:
	oM = i(*S(p.Add(a, v(u(c))+763)))
	if -1 < oM {
		goto bD
	}
	oN = *I(p.Add(a, v(u(c))+752))
	oO = *I(p.Add(a, v(u(c))+760))
	Fn9018(m, oN, oO&2147483647)
	a = m.M
bD:
	oP = Fn9629(m, K)
	a = m.M
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	oR = i(*B(p.Add(a, v(u(c))+824)))
	if oR != 1 {
		goto bE
	}
	ei = 0
	*I(p.Add(a, v(u(c))+820)) = ei
	*B(p.Add(a, v(u(c))+824)) = b(ei)
	oS = *I(p.Add(a, v(u(c))+808))
	Fn9058(m, oS)
	a = m.M
bE:
	ej = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = ej
	oT = *I(p.Add(a, base.MemoryEA(m, v(u(ej+-12)), 0, 4)))
	oU = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+oT)), 0, 4))) = oU
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = 9686584
	oV = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 47, 1))))
	if -1 < oV {
		goto bF
	}
	oW = *I(p.Add(a, v(u(q))+36))
	oX = *I(p.Add(a, v(u(q))+44))
	Fn9018(m, oW, oX&2147483647)
	a = m.M
bF:
	*I(p.Add(a, v(u(q))+4)) = 9686480
	oY = Fn8423(m, q+8)
	a = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	o0 = Fn8075(m, q+56)
	a = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	eK = 1235
	goto a1
aG:
	eh = 0
	oK = Fn64773(m, e, l6, g, base.B2i32(y != eh), s, l12)
	a = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	z = eh
	x = oK
	goto c
w:
	q = Fn15420(m, c+48)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	d6 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 824, 1))) = b(d6)
	*I(p.Add(a, v(u(c))+820)) = d6
	*I(p.Add(a, v(u(c))+816)) = 15060140
	*J(p.Add(a, v(u(c))+808)) = 0
	n6 = Fn28750(m, c+808, 64)
	a = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto A
	}
	n8 = *I(p.Add(a, u(g)))
	n9 = *I(p.Add(a, base.MemoryEA(m, v(u(n8)), 216, 4)))
	m.T0[n9].(func(*base.Module, i, i))(m, g, c+808)
	a = m.M
	oa = m.ExcPending
	if oa != 0 {
		goto e
	}
	ob = Fn9639(m, q, 1544295, 39)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto e
	}
	d7 = Fn11009(m, c+808)
	a = m.M
	od = m.ExcPending
	if od != 0 {
		goto e
	}
	oe = Fn9478(m, d7)
	a = m.M
	of = Fn9639(m, ob, d7, oe)
	a = m.M
	og = m.ExcPending
	if og != 0 {
		goto e
	}
	K = Fn9626(m, c+768)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto e
	}
	oi = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	ch = 0
	d8 = Fn64572(m, oi, 65536, ch, ch)
	a = m.M
	if d8 == ch {
		goto bG
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d8)), 0, 8))) = 3
bG:
	oj = *I(p.Add(a, u(K)))
	ci = 0
	d9 = Fn64572(m, oj, 2, ci, ci)
	a = m.M
	if d9 == ci {
		goto bH
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d9)), 0, 8))) = 13966
bH:
	T = 58
bI:
	ea = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+i(k[12]))), 0, 1))))
	if ea == 47 {
		goto B
	}
	if ea == 92 {
		goto B
	}
	T = T + -1
	goto bI
aI:
	mV = *I(p.Add(a, u(g)))
	mW = *I(p.Add(a, base.MemoryEA(m, v(u(mV)), 408, 4)))
	dY = m.T0[mW].(func(*base.Module, i, i) i)(m, g, l0)
	a = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	e5 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = e5
	*J(p.Add(a, v(u(c))+48)) = e5
	mY = *I(p.Add(a, u(e)))
	mZ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	b4 = Fn27274(m, l6, mY, mZ, c+808, dY, c+48)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	b5 = *I(p.Add(a, v(u(c))+48))
	if b4 != 0 {
		b6 = b5
		b7 = b4
		goto C
	}
	if b5 != 0 {
		b6 = b5
		b7 = b4
		goto C
	}
	m1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 1))))
	m2 = Fn65691(m, c+808, m1, c+48, i(u(dY&4)>>2))
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	m4 = *I(p.Add(a, v(u(c))+48))
	b6 = m4
	b7 = m2
C:
	if b7 != 0 {
		goto bJ
	}
	if b6 == 0 {
		goto bK
	}
bJ:
	m5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 39, 1))))
	if -1 < m5 {
		goto bL
	}
	*I(p.Add(a, v(u(l12))+32)) = 4
	m6 = *I(p.Add(a, v(u(l12))+28))
	b8 = m6
bM:
	m8 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(b8)), 4, 1))) = b(m8)
	*I(p.Add(a, u(b8))) = 1701669236
	b9 = Fn9646(m, c+768, 1547594)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	Fn64772(m, e, b9)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto bN
	}
	goto by
aH:
	lH = *I(p.Add(a, u(g)))
	lI = *I(p.Add(a, base.MemoryEA(m, v(u(lH)), 408, 4)))
	dU = m.T0[lI].(func(*base.Module, i, i) i)(m, g, l0)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	e4 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = e4
	*J(p.Add(a, v(u(c))+48)) = e4
	lK = *I(p.Add(a, u(e)))
	lL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	bR = Fn27275(m, l6, lK, lL, c+808, dU, c+48)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	bS = *I(p.Add(a, v(u(c))+48))
	if bR != 0 {
		bT = bS
		bU = bR
		goto D
	}
	if bS != 0 {
		bT = bS
		bU = bR
		goto D
	}
	lN = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 1))))
	lO = Fn65691(m, c+808, lN, c+48, i(u(dU&4)>>2))
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	lQ = *I(p.Add(a, v(u(c))+48))
	bT = lQ
	bU = lO
D:
	if bU != 0 {
		goto bO
	}
	if bT == 0 {
		goto bP
	}
bO:
	lR = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 39, 1))))
	if -1 < lR {
		goto bQ
	}
	*I(p.Add(a, v(u(l12))+32)) = 4
	lS = *I(p.Add(a, v(u(l12))+28))
	bV = lS
bR:
	lU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bV)), 4, 1))) = b(lU)
	*I(p.Add(a, u(bV))) = 1702125924
	bW = Fn9646(m, c+768, 1547539)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	Fn64772(m, e, bW)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto bS
	}
	goto bu
aJ:
	kL = *I(p.Add(a, u(g)))
	kM = *I(p.Add(a, base.MemoryEA(m, v(u(kL)), 408, 4)))
	dN = m.T0[kM].(func(*base.Module, i, i) i)(m, g, l0)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	e0 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = e0
	*J(p.Add(a, v(u(c))+48)) = e0
	kO = *I(p.Add(a, u(e)))
	kP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	bG = Fn27275(m, l6, kO, kP, c+808, dN, c+48)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	bH = *I(p.Add(a, v(u(c))+48))
	if bG != 0 {
		bI = bH
		bJ = bG
		goto E
	}
	if bH != 0 {
		bI = bH
		bJ = bG
		goto E
	}
	kR = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 1))))
	kS = Fn65691(m, c+808, kR, c+48, i(u(dN&4)>>2))
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	kU = *I(p.Add(a, v(u(c))+48))
	bI = kU
	bJ = kS
E:
	if bJ != 0 {
		goto bT
	}
	if bI == 0 {
		goto bU
	}
bT:
	kV = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 39, 1))))
	if -1 < kV {
		goto bV
	}
	*I(p.Add(a, v(u(l12))+32)) = 8
	kW = *I(p.Add(a, v(u(l12))+28))
	bK = kW
bW:
	kY = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bK)), 8, 1))) = b(kY)
	*J(p.Add(a, u(bK))) = 7308613718931431780
	bL = Fn9646(m, c+768, 1547554)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	Fn64772(m, e, bL)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto bX
	}
	goto br
aE:
	jZ = *I(p.Add(a, u(e)))
	j0 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	j1 = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 108, 4)))
	j2 = *I(p.Add(a, base.MemoryEA(m, v(u(j1)), 92, 4)))
	fg = m.T0[j2].(func(*base.Module, i, i, i, i, i) d)(m, l6, jZ, j0, c+752, c+768)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 808, 8))) = fg
	j4 = *I(p.Add(a, v(u(c))+768))
	if j4 != 0 {
		goto F
	}
	dE = *I(p.Add(a, v(u(c))+752))
	dF = *I(p.Add(a, u(e)))
	if dE == dF {
		goto F
	}
	j5 = *I(p.Add(a, v(u(e))+4))
	if dE-dF == j5 {
		goto bY
	}
F:
	j6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 39, 1))))
	if -1 < j6 {
		goto bZ
	}
	*I(p.Add(a, v(u(l12))+32)) = 6
	j7 = *I(p.Add(a, v(u(l12))+28))
	aK = j7
b0:
	j9 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 6, 1))) = b(j9)
	ka = i(*H(p.Add(a, base.MemoryEA(m, 0, 412663, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aK+4)), 0, 2))) = h(ka)
	kb = *I(p.Add(a, k[17]))
	*I(p.Add(a, u(aK))) = kb
	bA = Fn9646(m, c+48, 1546979)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	Fn64772(m, e, bA)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto b1
	}
	goto bo
aD:
	jd = *I(p.Add(a, u(e)))
	je = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	jf = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 108, 4)))
	jg = *I(p.Add(a, base.MemoryEA(m, v(u(jf)), 92, 4)))
	e7 = m.T0[jg].(func(*base.Module, i, i, i, i, i) d)(m, l6, jd, je, c+752, c+768)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 808, 8))) = e7
	ji = *I(p.Add(a, v(u(c))+768))
	if ji != 0 {
		goto G
	}
	dv = *I(p.Add(a, v(u(c))+752))
	dw = *I(p.Add(a, u(e)))
	if dv == dw {
		goto G
	}
	jj = *I(p.Add(a, v(u(e))+4))
	if dv-dw == jj {
		goto b2
	}
G:
	jk = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 39, 1))))
	if -1 < jk {
		goto b3
	}
	*I(p.Add(a, v(u(l12))+32)) = 5
	jl = *I(p.Add(a, v(u(l12))+28))
	aG = jl
b4:
	jn = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 5, 1))) = b(jn)
	jo = i(*B(p.Add(a, base.MemoryEA(m, 0, 99094, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aG+4)), 0, 1))) = b(jo)
	jp = *I(p.Add(a, k[18]))
	*I(p.Add(a, u(aG))) = jp
	bu = Fn9646(m, c+48, 1546979)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	Fn64772(m, e, bu)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto b5
	}
	goto bl
aL:
	dt = 0
	*I(p.Add(a, v(u(c))+68)) = dt
	*I(p.Add(a, v(u(c))+64)) = c + 68
	*I(p.Add(a, v(u(c))+56)) = 9
	*B(p.Add(a, v(u(c))+60)) = b(dt)
	*J(p.Add(a, v(u(c))+48)) = 1
	iE = *I(p.Add(a, u(e)))
	iF = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	iG = Fn28815(m, 20, iE, iF, l6, c+48)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	if iG != 0 {
		goto b6
	}
	iI = *I(p.Add(a, u(n)))
	iJ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 148, 4)))
	iK = i(*B(p.Add(a, v(u(g))+145)))
	iL = Fn28814(m, 28, c+48, iI, iJ, iK)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if iL == 0 {
		goto b7
	}
b6:
	iN = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 39, 1))))
	if -1 < iN {
		goto b8
	}
	*I(p.Add(a, v(u(l12))+32)) = 7
	iO = *I(p.Add(a, v(u(l12))+28))
	aE = iO
b9:
	iQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 7, 1))) = b(iQ)
	iR = *I(p.Add(a, base.MemoryEA(m, 0, 313879, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aE+3)), 0, 4))) = iR
	iS = *I(p.Add(a, k[19]))
	*I(p.Add(a, u(aE))) = iS
	bs = Fn9646(m, c+808, 1547000)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	Fn64772(m, e, bs)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto ca
	}
	goto bj
aM:
	h1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+18)), 0, 1))))
	if h1 != 0 {
		goto cb
	}
	do = 2
cc:
	az = do
	goto aN
aF:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 808, 4))) = 0
	hE = *I(p.Add(a, u(e)))
	hF = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	hG = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 1))))
	hH = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 108, 4)))
	hI = *I(p.Add(a, base.MemoryEA(m, v(u(hH)), 100, 4)))
	cJ = m.T0[hI].(func(*base.Module, i, i, i, i, i, i) j)(m, l6, hE, hF, hG, c+768, c+808)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	hK = *I(p.Add(a, v(u(c))+808))
	if hK == 0 {
		goto cd
	}
	hL = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 39, 1))))
	if -1 < hL {
		goto ce
	}
	*I(p.Add(a, v(u(l12))+32)) = 7
	hM = *I(p.Add(a, v(u(l12))+28))
	ax = hM
cf:
	hO = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 7, 1))) = b(hO)
	hP = *I(p.Add(a, base.MemoryEA(m, 0, 233792, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ax+3)), 0, 4))) = hP
	hQ = *I(p.Add(a, k[20]))
	*I(p.Add(a, u(ax))) = hQ
	bn = Fn9646(m, c+48, 1539294)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	Fn64772(m, e, bn)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto cg
	}
	goto bh
aC:
	dn = 0
	hC = Fn64773(m, e, l6, g, base.B2i32(y != dn), s, l12)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	z = dn
	x = hC
	goto c
aB:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 808, 4))) = 0
	gS = *I(p.Add(a, u(e)))
	gT = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	dm = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 1))))
	gU = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 108, 4)))
	gV = *I(p.Add(a, base.MemoryEA(m, v(u(gU)), 100, 4)))
	ad = m.T0[gV].(func(*base.Module, i, i, i, i, i, i) j)(m, l6, gS, gT, dm, c+768, c+808)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	gX = *I(p.Add(a, v(u(c))+808))
	if gX == 0 {
		goto ch
	}
	gY = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 39, 1))))
	if -1 < gY {
		goto ci
	}
	*I(p.Add(a, v(u(l12))+32)) = 7
	gZ = *I(p.Add(a, v(u(l12))+28))
	at = gZ
cj:
	g1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(at)), 7, 1))) = b(g1)
	g2 = *I(p.Add(a, base.MemoryEA(m, 0, 233792, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(at+3)), 0, 4))) = g2
	g3 = *I(p.Add(a, k[20]))
	*I(p.Add(a, u(at))) = g3
	bk = Fn9646(m, c+48, 1539294)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	Fn64772(m, e, bk)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto ck
	}
	goto be
aA:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 808, 4))) = 0
	f7 = *I(p.Add(a, u(e)))
	f8 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	dl = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 1))))
	f9 = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 108, 4)))
	ga = *I(p.Add(a, base.MemoryEA(m, v(u(f9)), 100, 4)))
	ac = m.T0[ga].(func(*base.Module, i, i, i, i, i, i) j)(m, l6, f7, f8, dl, c+768, c+808)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	gc = *I(p.Add(a, v(u(c))+808))
	if gc == 0 {
		goto cl
	}
	gd = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 39, 1))))
	if -1 < gd {
		goto cm
	}
	*I(p.Add(a, v(u(l12))+32)) = 7
	ge = *I(p.Add(a, v(u(l12))+28))
	ap = ge
cn:
	gg = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 7, 1))) = b(gg)
	gh = *I(p.Add(a, base.MemoryEA(m, 0, 233792, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap+3)), 0, 4))) = gh
	gi = *I(p.Add(a, k[20]))
	*I(p.Add(a, u(ap))) = gi
	bh = Fn9646(m, c+48, 1539294)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	Fn64772(m, e, bh)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto co
	}
	goto bb
cl:
	if dl == 0 {
		goto cp
	}
	if v(ac) < 256 {
		goto H
	}
	gq = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 39, 1))))
	if -1 < gq {
		goto cq
	}
	*I(p.Add(a, v(u(l12))+32)) = 7
	gr = *I(p.Add(a, v(u(l12))+28))
	aq = gr
cr:
	gt = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 7, 1))) = b(gt)
	gu = *I(p.Add(a, base.MemoryEA(m, 0, 233792, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aq+3)), 0, 4))) = gu
	gv = *I(p.Add(a, k[20]))
	*I(p.Add(a, u(aq))) = gv
	bi = Fn9646(m, c+48, 1545503)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	Fn64772(m, e, bi)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto cs
	}
	goto bc
cm:
	gf = 7
	*B(p.Add(a, v(u(l12))+39)) = b(gf)
	ap = l
	goto cn
co:
	gl = i(m.ExcTag)
	rd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gm = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < gm {
		goto ct
	}
	gn = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	gp = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, gn, gp&2147483647)
	a = m.M
ct:
	{
		m.ExcTag = u(gl)
		m.ExcVals[0] = v(rd)
		m.ExcPending = 1
	}
	goto a
H:
	*J(p.Add(a, v(u(s))+16)) = ac
	as = 0
	if y == as {
		f = as
		goto b
	}
	gO = i(*H(p.Add(a, u(s))))
	if gO != 8 {
		goto cu
	}
	gP = *I(p.Add(a, u(n)))
	*J(p.Add(a, base.MemoryEA(m, v(u(gP)), 0, 8))) = ac
	gQ = 8
	*H(p.Add(a, u(A))) = h(gQ)
	f = as
	goto b
cp:
	if 18446744073709551359 < v(ac+-128) {
		goto H
	}
	gC = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 39, 1))))
	if -1 < gC {
		goto cv
	}
	*I(p.Add(a, v(u(l12))+32)) = 7
	gD = *I(p.Add(a, v(u(l12))+28))
	ar = gD
cw:
	gF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 7, 1))) = b(gF)
	gG = *I(p.Add(a, base.MemoryEA(m, 0, 233792, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ar+3)), 0, 4))) = gG
	gH = *I(p.Add(a, k[20]))
	*I(p.Add(a, u(ar))) = gH
	bj = Fn9646(m, c+48, 1545512)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	Fn64772(m, e, bj)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto cx
	}
	goto bd
cq:
	gs = 7
	*B(p.Add(a, v(u(l12))+39)) = b(gs)
	aq = l
	goto cr
cs:
	gy = i(m.ExcTag)
	re = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gz = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < gz {
		goto cy
	}
	gA = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	gB = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, gA, gB&2147483647)
	a = m.M
cy:
	{
		m.ExcTag = u(gy)
		m.ExcVals[0] = v(re)
		m.ExcPending = 1
	}
	goto a
cv:
	gE = 7
	*B(p.Add(a, v(u(l12))+39)) = b(gE)
	ar = l
	goto cw
cx:
	gK = i(m.ExcTag)
	rf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gL = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < gL {
		goto cz
	}
	gM = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	gN = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, gM, gN&2147483647)
	a = m.M
cz:
	{
		m.ExcTag = u(gK)
		m.ExcVals[0] = v(rf)
		m.ExcPending = 1
	}
	goto a
cu:
	gR = *I(p.Add(a, u(n)))
	*U(p.Add(a, base.MemoryEA(m, v(u(gR)), 0, 4))) = u(ac)
	ct = as
	goto l
ch:
	if dm == 0 {
		goto cA
	}
	if v(ad) < 65536 {
		goto I
	}
	ha = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 39, 1))))
	if -1 < ha {
		goto cB
	}
	*I(p.Add(a, v(u(l12))+32)) = 7
	hb = *I(p.Add(a, v(u(l12))+28))
	au = hb
cC:
	hd = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(au)), 7, 1))) = b(hd)
	he = *I(p.Add(a, base.MemoryEA(m, 0, 233792, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(au+3)), 0, 4))) = he
	hf = *I(p.Add(a, k[20]))
	*I(p.Add(a, u(au))) = hf
	bl = Fn9646(m, c+48, 1545503)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	Fn64772(m, e, bl)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto cD
	}
	goto bf
ci:
	g0 = 7
	*B(p.Add(a, v(u(l12))+39)) = b(g0)
	at = l
	goto cj
ck:
	g6 = i(m.ExcTag)
	rg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	g7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < g7 {
		goto cE
	}
	g8 = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	g9 = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, g8, g9&2147483647)
	a = m.M
cE:
	{
		m.ExcTag = u(g6)
		m.ExcVals[0] = v(rg)
		m.ExcPending = 1
	}
	goto a
I:
	*J(p.Add(a, v(u(s))+16)) = ad
	aw = 0
	if y == aw {
		f = aw
		goto b
	}
	hy = i(*H(p.Add(a, u(s))))
	if hy != 8 {
		goto cF
	}
	hz = *I(p.Add(a, u(n)))
	*J(p.Add(a, base.MemoryEA(m, v(u(hz)), 0, 8))) = ad
	hA = 8
	*H(p.Add(a, u(A))) = h(hA)
	f = aw
	goto b
cA:
	if 18446744073709486079 < v(ad+-32768) {
		goto I
	}
	hm = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 39, 1))))
	if -1 < hm {
		goto cG
	}
	*I(p.Add(a, v(u(l12))+32)) = 7
	hn = *I(p.Add(a, v(u(l12))+28))
	av = hn
cH:
	hp = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(av)), 7, 1))) = b(hp)
	hq = *I(p.Add(a, base.MemoryEA(m, 0, 233792, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(av+3)), 0, 4))) = hq
	hr = *I(p.Add(a, k[20]))
	*I(p.Add(a, u(av))) = hr
	bm = Fn9646(m, c+48, 1545512)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	Fn64772(m, e, bm)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto cI
	}
	goto bg
cB:
	hc = 7
	*B(p.Add(a, v(u(l12))+39)) = b(hc)
	au = l
	goto cC
cD:
	hi = i(m.ExcTag)
	rh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	hj = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < hj {
		goto cJ
	}
	hk = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	hl = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, hk, hl&2147483647)
	a = m.M
cJ:
	{
		m.ExcTag = u(hi)
		m.ExcVals[0] = v(rh)
		m.ExcPending = 1
	}
	goto a
cG:
	ho = 7
	*B(p.Add(a, v(u(l12))+39)) = b(ho)
	av = l
	goto cH
cI:
	hu = i(m.ExcTag)
	ri = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	hv = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < hv {
		goto cK
	}
	hw = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	hx = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, hw, hx&2147483647)
	a = m.M
cK:
	{
		m.ExcTag = u(hu)
		m.ExcVals[0] = v(ri)
		m.ExcPending = 1
	}
	goto a
cF:
	hB = *I(p.Add(a, u(n)))
	*U(p.Add(a, base.MemoryEA(m, v(u(hB)), 0, 4))) = u(ad)
	ct = aw
	goto l
cd:
	*J(p.Add(a, v(u(s))+16)) = cJ
	ay = 0
	if y == ay {
		f = ay
		goto b
	}
	hX = i(*H(p.Add(a, u(s))))
	if hX != 8 {
		goto cL
	}
	hY = *I(p.Add(a, u(n)))
	*J(p.Add(a, base.MemoryEA(m, v(u(hY)), 0, 8))) = cJ
	hZ = 8
	*H(p.Add(a, u(A))) = h(hZ)
	f = ay
	goto b
ce:
	hN = 7
	*B(p.Add(a, v(u(l12))+39)) = b(hN)
	ax = l
	goto cf
cg:
	hT = i(m.ExcTag)
	rj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	hU = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < hU {
		goto cM
	}
	hV = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	hW = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, hV, hW&2147483647)
	a = m.M
cM:
	{
		m.ExcTag = u(hT)
		m.ExcVals[0] = v(rj)
		m.ExcPending = 1
	}
	goto a
cL:
	h0 = *I(p.Add(a, u(n)))
	*U(p.Add(a, base.MemoryEA(m, v(u(h0)), 0, 4))) = u(cJ)
	ct = ay
	goto l
cb:
	do = 1
	goto cc
aO:
	dq = az
	goto aP
aQ:
	dr = dq
	goto aR
aS:
	ds = dr
	goto aT
aU:
	t = aa
	goto aV
aW:
	im = *I(p.Add(a, v(u(c))+808))
	in = *I(p.Add(a, v(u(c))+768))
	if im|in == 0 {
		goto cN
	}
	io = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 39, 1))))
	if -1 < io {
		goto cO
	}
	*I(p.Add(a, v(u(l12))+32)) = 6
	ip = *I(p.Add(a, v(u(l12))+28))
	aC = ip
cP:
	ir = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 6, 1))) = b(ir)
	is = i(*H(p.Add(a, base.MemoryEA(m, 0, 349242, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aC+4)), 0, 2))) = h(is)
	it = *I(p.Add(a, k[13]))
	*I(p.Add(a, u(aC))) = it
	br = Fn9646(m, c+48, 1542906)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	Fn64772(m, e, br)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto cQ
	}
	goto bi
aX:
	ib = 6
	*B(p.Add(a, v(u(l12))+39)) = b(ib)
	aB = l
	goto aY
aZ:
	ii = i(m.ExcTag)
	rk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ij = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < ij {
		goto cR
	}
	ik = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4)))
	il = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, ik, il&2147483647)
	a = m.M
cR:
	{
		m.ExcTag = u(ii)
		m.ExcVals[0] = v(rk)
		m.ExcPending = 1
	}
	goto a
cN:
	if (dp^-1|base.B2i32(u(ao) <= u(aA)))&1 == 0 {
		goto cS
	}
	aD = aA
cT:
	*H(p.Add(a, u(A))) = h(aD)
	*I(p.Add(a, u(n))) = bp
	switch t {
	case 0:
		z = t
		x = t
		goto c
	case 1:
		goto cU
	default:
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 2))) = h(aD)
cV:
	z = t
	x = 0
	goto c
cO:
	iq = 6
	*B(p.Add(a, v(u(l12))+39)) = b(iq)
	aC = l
	goto cP
cQ:
	iw = i(m.ExcTag)
	rl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ix = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < ix {
		goto cW
	}
	iy = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4)))
	iz = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, iy, iz&2147483647)
	a = m.M
cW:
	{
		m.ExcTag = u(iw)
		m.ExcVals[0] = v(rl)
		m.ExcPending = 1
	}
	goto a
cS:
	iA = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 104, 1))))
	iB = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 108, 4)))
	iC = *I(p.Add(a, base.MemoryEA(m, v(u(iB)), 72, 4)))
	m.T0[iC].(func(*base.Module, i, i, i, i))(m, an, bp+aA, ao-aA, iA)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	aD = ao
	goto cT
cU:
	*B(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 1))) = b(aD)
	goto cV
b7:
	du = 0
	iZ = i(*B(p.Add(a, v(u(g))+144)))
	if iZ != 1 {
		f = du
		goto b
	}
	i0 = i(*B(p.Add(a, v(u(c))+60)))
	if i0&1 == 0 {
		f = du
		goto b
	}
	i1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 39, 1))))
	if -1 < i1 {
		goto cX
	}
	*I(p.Add(a, v(u(l12))+32)) = 7
	i2 = *I(p.Add(a, v(u(l12))+28))
	aF = i2
cY:
	i4 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 7, 1))) = b(i4)
	i5 = *I(p.Add(a, base.MemoryEA(m, 0, 313879, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aF+3)), 0, 4))) = i5
	i6 = *I(p.Add(a, k[19]))
	*I(p.Add(a, u(aF))) = i6
	bt = Fn9646(m, c+768, 1544169)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	Fn64772(m, e, bt)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto cZ
	}
	goto bk
b8:
	iP = 7
	*B(p.Add(a, v(u(l12))+39)) = b(iP)
	aE = l
	goto b9
ca:
	iV = i(m.ExcTag)
	rm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	iW = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 819, 1))))
	if -1 < iW {
		goto c0
	}
	iX = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	iY = *I(p.Add(a, v(u(c))+816))
	Fn9018(m, iX, iY&2147483647)
	a = m.M
c0:
	{
		m.ExcTag = u(iV)
		m.ExcVals[0] = v(rm)
		m.ExcPending = 1
	}
	goto a
cX:
	i3 = 7
	*B(p.Add(a, v(u(l12))+39)) = b(i3)
	aF = l
	goto cY
cZ:
	i9 = i(m.ExcTag)
	rn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ja = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 779, 1))))
	if -1 < ja {
		goto c1
	}
	jb = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	jc = *I(p.Add(a, v(u(c))+776))
	Fn9018(m, jb, jc&2147483647)
	a = m.M
c1:
	{
		m.ExcTag = u(i9)
		m.ExcVals[0] = v(rn)
		m.ExcPending = 1
	}
	goto a
b2:
	if base.F64_lt(e7, d(0)) == 0 {
		goto J
	}
	jw = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 1))))
	if jw&1 == 0 {
		goto J
	}
	jx = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 39, 1))))
	if -1 < jx {
		goto c2
	}
	*I(p.Add(a, v(u(l12))+32)) = 5
	jy = *I(p.Add(a, v(u(l12))+28))
	aH = jy
c3:
	jA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 5, 1))) = b(jA)
	jB = i(*B(p.Add(a, base.MemoryEA(m, 0, 99094, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aH+4)), 0, 1))) = b(jB)
	jC = *I(p.Add(a, k[18]))
	*I(p.Add(a, u(aH))) = jC
	bv = Fn9646(m, c+48, 1544136)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	Fn64772(m, e, bv)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto c4
	}
	goto bm
b3:
	jm = 5
	*B(p.Add(a, v(u(l12))+39)) = b(jm)
	aG = l
	goto b4
b5:
	js = i(m.ExcTag)
	ro = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	jt = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < jt {
		goto c5
	}
	ju = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	jv = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, ju, jv&2147483647)
	a = m.M
c5:
	{
		m.ExcTag = u(js)
		m.ExcVals[0] = v(ro)
		m.ExcPending = 1
	}
	goto a
J:
	bw = c + 808
	cN = d(3.4028234663852886e+38)
	e8 = d(0)
	P = *D(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 8)))
	if base.F64_ne(P, P) != 0 {
		aI = 1
		aW = e8
		goto m
	}
	dx = 2
	if base.F64_lt(P, d(0)) == 0 {
		goto c6
	}
	jJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 1))))
	if jJ&1 != 0 {
		aI = dx
		aW = e8
		goto m
	}
c6:
	jK = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 147, 1))))
	if jK != 0 {
		ag = cN
		aV = P
		goto K
	}
	jL = *I(p.Add(a, v(u(g))+96))
	dy = i(*B(p.Add(a, v(u(g))+145)))
	bx = jL - dy
	if u(bx) < 309 {
		dA = bx
		fb = d(1)
		goto c7
	}
	dz = bx
	e9 = d(1)
c8:
	fa = base.F64_mul(e9, d(1e+308))
	by = dz + -308
	if 308 < u(by) {
		dz = by
		e9 = fa
		goto c8
	}
	dA = by
	fb = fa
c7:
	dB = 3
	r0 = *D(p.Add(a, base.MemoryEA(m, v(u(dA<<(uint(dB)%32))), 9722720, 8)))
	cO = *D(p.Add(a, base.MemoryEA(m, v(u(dy<<(uint(dB)%32))), 9722720, 8)))
	fc = base.F64_add(base.F64_mul(fb, r0), base.F64_div(d(-1), cO))
	if base.F64_lt(cN, fc) != 0 {
		goto c9
	}
	cP = fc
da:
	if base.F64_eq(base.F64_abs(P), math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		ag = cP
		aV = P
		goto K
	}
	fd = base.F64_floor(P)
	fe = base.F64_add(fd, base.F64_div(base.F64_nearest(base.F64_mul(base.F64_sub(P, fd), cO)), cO))
	*D(p.Add(a, u(bw))) = fe
	ag = cP
	aV = fe
K:
	ff = base.F64_neg(ag)
	if base.F64_lt(aV, ff) != 0 {
		aI = dx
		aW = ff
		goto m
	}
	dC = 0
	if base.F64_gt(aV, ag) == dC {
		dD = dC
		goto db
	}
	aI = 1
	aW = ag
m:
	*D(p.Add(a, u(bw))) = aW
	dD = aI
db:
	if dD == 0 {
		goto dc
	}
	jM = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 39, 1))))
	if -1 < jM {
		goto dd
	}
	*I(p.Add(a, v(u(l12))+32)) = 5
	jN = *I(p.Add(a, v(u(l12))+28))
	aJ = jN
de:
	jP = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 5, 1))) = b(jP)
	jQ = i(*B(p.Add(a, base.MemoryEA(m, 0, 99094, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aJ+4)), 0, 1))) = b(jQ)
	jR = *I(p.Add(a, k[18]))
	*I(p.Add(a, u(aJ))) = jR
	bz = Fn9646(m, c+48, 1544089)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	Fn64772(m, e, bz)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto df
	}
	goto bn
c2:
	jz = 5
	*B(p.Add(a, v(u(l12))+39)) = b(jz)
	aH = l
	goto c3
c4:
	jF = i(m.ExcTag)
	rp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	jG = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < jG {
		goto dg
	}
	jH = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4)))
	jI = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, jH, jI&2147483647)
	a = m.M
dg:
	{
		m.ExcTag = u(jF)
		m.ExcVals[0] = v(rp)
		m.ExcPending = 1
	}
	goto a
dc:
	jY = *I(p.Add(a, u(n)))
	r1 = *D(p.Add(a, v(u(c))+808))
	*F(p.Add(a, base.MemoryEA(m, v(u(jY)), 0, 4))) = base.F32_demote_f64(r1)
	f = 0
	goto b
c9:
	cP = cN
	goto da
dd:
	jO = 5
	*B(p.Add(a, v(u(l12))+39)) = b(jO)
	aJ = l
	goto de
df:
	jU = i(m.ExcTag)
	rq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	jV = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < jV {
		goto dh
	}
	jW = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	jX = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, jW, jX&2147483647)
	a = m.M
dh:
	{
		m.ExcTag = u(jU)
		m.ExcVals[0] = v(rq)
		m.ExcPending = 1
	}
	goto a
bY:
	if base.F64_lt(fg, d(0)) == 0 {
		goto L
	}
	ki = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 1))))
	if ki&1 == 0 {
		goto L
	}
	kj = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 39, 1))))
	if -1 < kj {
		goto di
	}
	*I(p.Add(a, v(u(l12))+32)) = 6
	kk = *I(p.Add(a, v(u(l12))+28))
	aL = kk
dj:
	km = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 6, 1))) = b(km)
	kn = i(*H(p.Add(a, base.MemoryEA(m, 0, 412663, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aL+4)), 0, 2))) = h(kn)
	ko = *I(p.Add(a, k[17]))
	*I(p.Add(a, u(aL))) = ko
	bB = Fn9646(m, c+48, 1544204)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	Fn64772(m, e, bB)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto dk
	}
	goto bp
bZ:
	j8 = 6
	*B(p.Add(a, v(u(l12))+39)) = b(j8)
	aK = l
	goto b0
b1:
	ke = i(m.ExcTag)
	rr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	kf = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < kf {
		goto dl
	}
	kg = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4)))
	kh = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, kg, kh&2147483647)
	a = m.M
dl:
	{
		m.ExcTag = u(ke)
		m.ExcVals[0] = v(rr)
		m.ExcPending = 1
	}
	goto a
L:
	bC = c + 808
	cQ = d(1.7976931348623157e+308)
	fh = d(0)
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 8)))
	if base.F64_ne(Q, Q) != 0 {
		aM = 1
		aY = fh
		goto n
	}
	dG = 2
	if base.F64_lt(Q, d(0)) == 0 {
		goto dm
	}
	kv = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 1))))
	if kv&1 != 0 {
		aM = dG
		aY = fh
		goto n
	}
dm:
	kw = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 147, 1))))
	if kw != 0 {
		ah = cQ
		aX = Q
		goto M
	}
	kx = *I(p.Add(a, v(u(g))+96))
	dH = i(*B(p.Add(a, v(u(g))+145)))
	bD = kx - dH
	if u(bD) < 309 {
		dJ = bD
		fk = d(1)
		goto dn
	}
	dI = bD
	fi = d(1)
do:
	fj = base.F64_mul(fi, d(1e+308))
	bE = dI + -308
	if 308 < u(bE) {
		dI = bE
		fi = fj
		goto do
	}
	dJ = bE
	fk = fj
dn:
	dK = 3
	r2 = *D(p.Add(a, base.MemoryEA(m, v(u(dJ<<(uint(dK)%32))), 9722720, 8)))
	cR = *D(p.Add(a, base.MemoryEA(m, v(u(dH<<(uint(dK)%32))), 9722720, 8)))
	fl = base.F64_add(base.F64_mul(fk, r2), base.F64_div(d(-1), cR))
	if base.F64_lt(cQ, fl) != 0 {
		goto dp
	}
	cS = fl
dq:
	if base.F64_eq(base.F64_abs(Q), math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		ah = cS
		aX = Q
		goto M
	}
	fm = base.F64_floor(Q)
	fn = base.F64_add(fm, base.F64_div(base.F64_nearest(base.F64_mul(base.F64_sub(Q, fm), cR)), cR))
	*D(p.Add(a, u(bC))) = fn
	ah = cS
	aX = fn
M:
	fo = base.F64_neg(ah)
	if base.F64_lt(aX, fo) != 0 {
		aM = dG
		aY = fo
		goto n
	}
	dL = 0
	if base.F64_gt(aX, ah) == dL {
		dM = dL
		goto dr
	}
	aM = 1
	aY = ah
n:
	*D(p.Add(a, u(bC))) = aY
	dM = aM
dr:
	if dM == 0 {
		goto ds
	}
	ky = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 39, 1))))
	if -1 < ky {
		goto dt
	}
	*I(p.Add(a, v(u(l12))+32)) = 6
	kz = *I(p.Add(a, v(u(l12))+28))
	aN = kz
du:
	kB = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 6, 1))) = b(kB)
	kC = i(*H(p.Add(a, base.MemoryEA(m, 0, 412663, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aN+4)), 0, 2))) = h(kC)
	kD = *I(p.Add(a, k[17]))
	*I(p.Add(a, u(aN))) = kD
	bF = Fn9646(m, c+48, 1544089)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	Fn64772(m, e, bF)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto dv
	}
	goto bq
di:
	kl = 6
	*B(p.Add(a, v(u(l12))+39)) = b(kl)
	aL = l
	goto dj
dk:
	kr = i(m.ExcTag)
	rs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ks = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < ks {
		goto dw
	}
	kt = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	ku = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, kt, ku&2147483647)
	a = m.M
dw:
	{
		m.ExcTag = u(kr)
		m.ExcVals[0] = v(rs)
		m.ExcPending = 1
	}
	goto a
ds:
	kK = *I(p.Add(a, u(n)))
	r3 = *D(p.Add(a, v(u(c))+808))
	*D(p.Add(a, base.MemoryEA(m, v(u(kK)), 0, 8))) = r3
	f = 0
	goto b
dp:
	cS = cQ
	goto dq
dt:
	kA = 6
	*B(p.Add(a, v(u(l12))+39)) = b(kA)
	aN = l
	goto du
dv:
	kG = i(m.ExcTag)
	rt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	kH = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < kH {
		goto dx
	}
	kI = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4)))
	kJ = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, kI, kJ&2147483647)
	a = m.M
dx:
	{
		m.ExcTag = u(kG)
		m.ExcVals[0] = v(rt)
		m.ExcPending = 1
	}
	goto a
bU:
	k5 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 840, 4)))
	if k5 != 3 {
		E = c + 808
		goto N
	}
	base.MemoryCopy(m, c+768, c+808, i(40))
	k6 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6328, 1))) = b(k6)
	dO = *I(p.Add(a, v(u(l0))+1764))
	k7 = Fn28349(m, dO, c+768)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	if k7 == 0 {
		goto dy
	}
	k9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 39, 1))))
	if -1 < k9 {
		goto dz
	}
	*I(p.Add(a, v(u(l12))+32)) = 8
	la = *I(p.Add(a, v(u(l12))+28))
	bM = la
dA:
	lc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bM)), 8, 1))) = b(lc)
	*J(p.Add(a, u(bM))) = 7308613718931431780
	bN = Fn9646(m, c+752, 1546717)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	Fn64772(m, e, bN)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto dB
	}
	goto bs
bV:
	kX = 8
	*B(p.Add(a, v(u(l12))+39)) = b(kX)
	bK = l
	goto bW
bX:
	k1 = i(m.ExcTag)
	ru = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	k2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 779, 1))))
	if -1 < k2 {
		goto dC
	}
	k3 = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 4)))
	k4 = *I(p.Add(a, v(u(c))+776))
	Fn9018(m, k3, k4&2147483647)
	a = m.M
dC:
	{
		m.ExcTag = u(k1)
		m.ExcVals[0] = v(ru)
		m.ExcPending = 1
	}
	goto a
N:
	lw = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	lx = *I(p.Add(a, v(u(E))+12))
	ly = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	lz = *I(p.Add(a, u(E)))
	lA = *I(p.Add(a, v(u(E))+4))
	lB = *I(p.Add(a, v(u(E))+8))
	rx = j(*U(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 4))))
	e1 = base.I64_extend_i32_u(lw<<6|lx<<12|ly)<<24 | base.I64_extend_i32_u((lz*13+lA)<<5|lB)<<41 + rx
	lC = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 28, 1))))
	if lC != 0 {
		goto dD
	}
	ae = e1
dE:
	G = *I(p.Add(a, u(n)))
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 1))))
	e2 = 24
	af = ae >> (uint(e2) % 64)
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 1))) = b(af)
	ry = j(v(af) >> 8)
	*B(p.Add(a, v(u(G))+3)) = b(ry)
	rz = j(v(af) >> 16)
	*B(p.Add(a, v(u(G))+2)) = b(rz)
	rA = j(v(af) >> (uint(e2) % 64))
	*B(p.Add(a, v(u(G))+1)) = b(rA)
	lD = base.I32_wrap_i64(j(v(af)>>32)) ^ 128
	*B(p.Add(a, u(G))) = b(lD)
	if 6 < u(bQ) {
		goto o
	}
	dP = i(1) << (uint(bQ) % 32)
	if dP&6 != 0 {
		goto dF
	}
	if dP&24 != 0 {
		goto dG
	}
	if i(1)<<(uint(bQ)%32)&96 == 0 {
		goto o
	}
	e3 = base.I64_rem_s(ae, j(16777216))
	rB = j(v(e3) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 5, 1))) = b(rB)
	dQ = base.I32_wrap_i64(e3)
	dR = 8
	lE = dQ<<(uint(dR)%32) | i(u(dQ&65280)>>(uint(dR)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(G)), 6, 2))) = h(lE)
O:
	f = 0
	goto b
dy:
	lj = Fn27291(m, c+768, dO, c+752, c+48)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	if lj != 0 {
		goto dH
	}
	ll = *I(p.Add(a, v(u(c))+48))
	if ll == 0 {
		goto dI
	}
dH:
	lm = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 39, 1))))
	if -1 < lm {
		goto dJ
	}
	*I(p.Add(a, v(u(l12))+32)) = 8
	ln = *I(p.Add(a, v(u(l12))+28))
	bO = ln
dK:
	lp = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bO)), 8, 1))) = b(lp)
	*J(p.Add(a, u(bO))) = 7308613718931431780
	bP = Fn9646(m, c+740, 1546742)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	Fn64772(m, e, bP)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto dL
	}
	goto bt
dz:
	lb = 8
	*B(p.Add(a, v(u(l12))+39)) = b(lb)
	bM = l
	goto dA
dB:
	lf = i(m.ExcTag)
	rv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	lg = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 763, 1))))
	if -1 < lg {
		goto dM
	}
	lh = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 4)))
	li = *I(p.Add(a, v(u(c))+760))
	Fn9018(m, lh, li&2147483647)
	a = m.M
dM:
	{
		m.ExcTag = u(lf)
		m.ExcVals[0] = v(rv)
		m.ExcPending = 1
	}
	goto a
dI:
	E = c + 768
	goto N
dJ:
	lo = 8
	*B(p.Add(a, v(u(l12))+39)) = b(lo)
	bO = l
	goto dK
dL:
	ls = i(m.ExcTag)
	rw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	lt = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 751, 1))))
	if -1 < lt {
		goto dN
	}
	lu = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 4)))
	lv = *I(p.Add(a, v(u(c))+748))
	Fn9018(m, lu, lv&2147483647)
	a = m.M
dN:
	{
		m.ExcTag = u(ls)
		m.ExcVals[0] = v(rw)
		m.ExcPending = 1
	}
	goto a
dD:
	ae = 0 - e1
	goto dE
o:
	goto O
dG:
	rD = base.I64_rem_s(ae, j(16777216))
	dS = base.I32_div_s(base.I32_wrap_i64(rD), i(100))
	dT = 8
	lG = dS<<(uint(dT)%32) | i(u(dS&65280)>>(uint(dT)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(G)), 5, 2))) = h(lG)
	goto o
dF:
	rC = base.I64_rem_s(ae, j(16777216))
	lF = base.I32_div_s(base.I32_wrap_i64(rC), i(10000))
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 5, 1))) = b(lF)
	goto O
bP:
	mb = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 840, 4)))
	if mb != 3 {
		O = c + 808
		goto P
	}
	base.MemoryCopy(m, c+768, c+808, i(40))
	mc = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6328, 1))) = b(mc)
	dV = *I(p.Add(a, v(u(l0))+1764))
	md = Fn28349(m, dV, c+768)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	if md == 0 {
		goto dO
	}
	mf = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 39, 1))))
	if -1 < mf {
		goto dP
	}
	*I(p.Add(a, v(u(l12))+32)) = 4
	mg = *I(p.Add(a, v(u(l12))+28))
	bX = mg
dQ:
	mi = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bX)), 4, 1))) = b(mi)
	*I(p.Add(a, u(bX))) = 1702125924
	bY = Fn9646(m, c+752, 1546717)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	Fn64772(m, e, bY)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto dR
	}
	goto bv
bQ:
	lT = 4
	*B(p.Add(a, v(u(l12))+39)) = b(lT)
	bV = l
	goto bR
bS:
	lX = i(m.ExcTag)
	rE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	lY = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 779, 1))))
	if -1 < lY {
		goto dS
	}
	lZ = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 4)))
	ma = *I(p.Add(a, v(u(c))+776))
	Fn9018(m, lZ, ma&2147483647)
	a = m.M
dS:
	{
		m.ExcTag = u(lX)
		m.ExcVals[0] = v(rE)
		m.ExcPending = 1
	}
	goto a
P:
	mC = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	if mC != 0 {
		goto p
	}
	mD = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 4)))
	if mD != 0 {
		goto p
	}
	mE = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	if mE != 0 {
		goto p
	}
	mF = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 24, 4)))
	if mF == 0 {
		goto dT
	}
p:
	mG = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 39, 1))))
	if -1 < mG {
		goto dU
	}
	*I(p.Add(a, v(u(l12))+32)) = 4
	mH = *I(p.Add(a, v(u(l12))+28))
	b1 = mH
dV:
	mJ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(b1)), 4, 1))) = b(mJ)
	*I(p.Add(a, u(b1))) = 1702125924
	b2 = Fn9646(m, c+752, 1547573)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	Fn64772(m, e, b2)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto dW
	}
	goto bx
dO:
	mp = Fn27291(m, c+768, dV, c+752, c+48)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	if mp != 0 {
		goto dX
	}
	mr = *I(p.Add(a, v(u(c))+48))
	if mr == 0 {
		goto dY
	}
dX:
	ms = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 39, 1))))
	if -1 < ms {
		goto dZ
	}
	*I(p.Add(a, v(u(l12))+32)) = 4
	mt = *I(p.Add(a, v(u(l12))+28))
	bZ = mt
d0:
	mv = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bZ)), 4, 1))) = b(mv)
	*I(p.Add(a, u(bZ))) = 1702125924
	b0 = Fn9646(m, c+740, 1546742)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	Fn64772(m, e, b0)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto d1
	}
	goto bw
dP:
	mh = 4
	*B(p.Add(a, v(u(l12))+39)) = b(mh)
	bX = l
	goto dQ
dR:
	ml = i(m.ExcTag)
	rF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	mm = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 763, 1))))
	if -1 < mm {
		goto d2
	}
	mn = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 4)))
	mo = *I(p.Add(a, v(u(c))+760))
	Fn9018(m, mn, mo&2147483647)
	a = m.M
d2:
	{
		m.ExcTag = u(ml)
		m.ExcVals[0] = v(rF)
		m.ExcPending = 1
	}
	goto a
dY:
	O = c + 768
	goto P
dZ:
	mu = 4
	*B(p.Add(a, v(u(l12))+39)) = b(mu)
	bZ = l
	goto d0
d1:
	my = i(m.ExcTag)
	rG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	mz = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 751, 1))))
	if -1 < mz {
		goto d3
	}
	mA = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 4)))
	mB = *I(p.Add(a, v(u(c))+748))
	Fn9018(m, mA, mB&2147483647)
	a = m.M
d3:
	{
		m.ExcTag = u(my)
		m.ExcVals[0] = v(rG)
		m.ExcPending = 1
	}
	goto a
dT:
	mQ = *I(p.Add(a, u(O)))
	b3 = *I(p.Add(a, u(n)))
	mR = *I(p.Add(a, v(u(O))+4))
	mS = *I(p.Add(a, v(u(O))+8))
	dW = mR<<5 + mS
	*B(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 1))) = b(dW)
	dX = dW + mQ<<9
	mT = i(u(dX) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(b3)), 2, 1))) = b(mT)
	mU = i(u(dX) >> 8)
	*B(p.Add(a, v(u(b3))+1)) = b(mU)
	f = 0
	goto b
dU:
	mI = 4
	*B(p.Add(a, v(u(l12))+39)) = b(mI)
	b1 = l
	goto dV
dW:
	mM = i(m.ExcTag)
	rH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	mN = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 763, 1))))
	if -1 < mN {
		goto d4
	}
	mO = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
	mP = *I(p.Add(a, v(u(c))+760))
	Fn9018(m, mO, mP&2147483647)
	a = m.M
d4:
	{
		m.ExcTag = u(mM)
		m.ExcVals[0] = v(rH)
		m.ExcPending = 1
	}
	goto a
bK:
	nf = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 840, 4)))
	if nf == 3 {
		goto d5
	}
	w = c + 808
d6:
	nw = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	nx = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if nw|nx != 0 {
		goto Q
	}
	ny = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if ny != 0 {
		goto Q
	}
	nz = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	nA = *I(p.Add(a, v(u(w))+16))
	nB = *I(p.Add(a, v(u(w))+8))
	nC = *I(p.Add(a, v(u(w))+4))
	if nC != 0 {
		goto d7
	}
	d0 = nB * 24
d8:
	nD = *I(p.Add(a, v(u(w))+12))
	rK = j(*U(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4))))
	e6 = base.I64_extend_i32_s(nz|nA<<6|(d0+nD)<<12)<<24 + rK
	nE = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 1))))
	if nE != 0 {
		goto d9
	}
	N = e6
ea:
	o = *I(p.Add(a, u(n)))
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 144, 1))))
	if 6 < u(cc) {
		goto eb
	}
	d1 = i(1) << (uint(cc) % 32)
	if d1&6 != 0 {
		goto ec
	}
	if d1&24 != 0 {
		goto ed
	}
	if i(1)<<(uint(cc)%32)&96 != 0 {
		goto ee
	}
eb:
	cK = N >> 24
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 1))) = b(cK)
	rL = j(v(cK) >> 8)
	*B(p.Add(a, v(u(o))+1)) = b(rL)
	nF = i(u(base.I32_wrap_i64(cK))>>16) ^ 128
	*B(p.Add(a, u(o))) = b(nF)
q:
	f = 0
	goto b
bL:
	m7 = 4
	*B(p.Add(a, v(u(l12))+39)) = b(m7)
	b8 = l
	goto bM
bN:
	nb = i(m.ExcTag)
	rI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	nc = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 779, 1))))
	if -1 < nc {
		goto ef
	}
	nd = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 4)))
	ne = *I(p.Add(a, v(u(c))+776))
	Fn9018(m, nd, ne&2147483647)
	a = m.M
ef:
	{
		m.ExcTag = u(nb)
		m.ExcVals[0] = v(rI)
		m.ExcPending = 1
	}
	goto a
Q:
	nV = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 39, 1))))
	if -1 < nV {
		goto eg
	}
	*I(p.Add(a, v(u(l12))+32)) = 4
	nW = *I(p.Add(a, v(u(l12))+28))
	cf = nW
eh:
	nY = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(cf)), 4, 1))) = b(nY)
	*I(p.Add(a, u(cf))) = 1701669236
	cg = Fn9646(m, c+740, 1547518)
	a = m.M
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	Fn64772(m, e, cg)
	a = m.M
	n0 = m.ExcPending
	if n0 != 0 {
		goto ei
	}
	goto bB
R:
	nL = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 39, 1))))
	if -1 < nL {
		goto ej
	}
	*I(p.Add(a, v(u(l12))+32)) = 4
	nM = *I(p.Add(a, v(u(l12))+28))
	cd = nM
ek:
	nO = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(cd)), 4, 1))) = b(nO)
	*I(p.Add(a, u(cd))) = 1701669236
	ce = Fn9646(m, c+740, 1546742)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	Fn64772(m, e, ce)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto el
	}
	goto bA
d5:
	base.MemoryCopy(m, c+768, c+808, i(40))
	ng = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6328, 1))) = b(ng)
	dZ = *I(p.Add(a, v(u(l0))+1764))
	nh = Fn28349(m, dZ, c+768)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	if nh == 0 {
		goto em
	}
	nj = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 39, 1))))
	if -1 < nj {
		goto en
	}
	*I(p.Add(a, v(u(l12))+32)) = 4
	nk = *I(p.Add(a, v(u(l12))+28))
	ca = nk
eo:
	nm = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ca)), 4, 1))) = b(nm)
	*I(p.Add(a, u(ca))) = 1701669236
	cb = Fn9646(m, c+752, 1546717)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	Fn64772(m, e, cb)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto ep
	}
	goto bz
em:
	nt = Fn27291(m, c+768, dZ, c+752, c+48)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	if nt != 0 {
		goto R
	}
	nv = *I(p.Add(a, v(u(c))+48))
	if nv != 0 {
		goto R
	}
	w = c + 768
	goto d6
en:
	nl = 4
	*B(p.Add(a, v(u(l12))+39)) = b(nl)
	ca = l
	goto eo
ep:
	np = i(m.ExcTag)
	rJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	nq = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 763, 1))))
	if -1 < nq {
		goto eq
	}
	nr = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 0, 4)))
	ns = *I(p.Add(a, v(u(c))+760))
	Fn9018(m, nr, ns&2147483647)
	a = m.M
eq:
	{
		m.ExcTag = u(np)
		m.ExcVals[0] = v(rJ)
		m.ExcPending = 1
	}
	goto a
d7:
	d0 = 0
	goto d8
d9:
	N = 0 - e6
	goto ea
ee:
	rQ = j(v(N) >> 32)
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))) = b(rQ)
	nK = base.I32_wrap_i64(j(v(N)>>40)) ^ 128
	*B(p.Add(a, u(o))) = b(nK)
	aO = base.I32_wrap_i64(N)
	d3 = 24
	d4 = 65280
	d5 = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 4))) = aO<<(uint(d3)%32) | aO&d4<<(uint(d5)%32) | (i(u(aO)>>(uint(d5)%32))&d4 | i(u(aO)>>(uint(d3)%32)))
	goto q
ed:
	cM = N >> 24
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 1))) = b(cM)
	rO = j(v(cM) >> 8)
	*B(p.Add(a, v(u(o))+1)) = b(rO)
	rP = base.I64_rem_s(N, j(16777216))
	d2 = base.I32_div_s(base.I32_wrap_i64(rP), i(100))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 1))) = b(d2)
	nI = i(u(base.I32_wrap_i64(cM))>>16) ^ 128
	*B(p.Add(a, u(o))) = b(nI)
	nJ = i(u(d2) >> 8)
	*B(p.Add(a, v(u(o))+3)) = b(nJ)
	goto q
ec:
	cL = N >> 24
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 1))) = b(cL)
	rM = j(v(cL) >> 8)
	*B(p.Add(a, v(u(o))+1)) = b(rM)
	rN = base.I64_rem_s(N, j(16777216))
	nG = base.I32_div_s(base.I32_wrap_i64(rN), i(10000))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 3, 1))) = b(nG)
	nH = i(u(base.I32_wrap_i64(cL))>>16) ^ 128
	*B(p.Add(a, u(o))) = b(nH)
	goto q
ej:
	nN = 4
	*B(p.Add(a, v(u(l12))+39)) = b(nN)
	cd = l
	goto ek
el:
	nR = i(m.ExcTag)
	rR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	nS = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 751, 1))))
	if -1 < nS {
		goto er
	}
	nT = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 4)))
	nU = *I(p.Add(a, v(u(c))+748))
	Fn9018(m, nT, nU&2147483647)
	a = m.M
er:
	{
		m.ExcTag = u(nR)
		m.ExcVals[0] = v(rR)
		m.ExcPending = 1
	}
	goto a
eg:
	nX = 4
	*B(p.Add(a, v(u(l12))+39)) = b(nX)
	cf = l
	goto eh
ei:
	n1 = i(m.ExcTag)
	rS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 751, 1))))
	if -1 < n2 {
		goto es
	}
	n3 = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 4)))
	n4 = *I(p.Add(a, v(u(c))+748))
	Fn9018(m, n3, n4&2147483647)
	a = m.M
es:
	{
		m.ExcTag = u(n1)
		m.ExcVals[0] = v(rS)
		m.ExcPending = 1
	}
	goto a
A:
	oH = i(m.ExcTag)
	rW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	oI = Fn15421(m, q)
	a = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	{
		m.ExcTag = u(oH)
		m.ExcVals[0] = v(rW)
		m.ExcPending = 1
	}
	goto a
e:
	oE = i(m.ExcTag)
	rV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	oF = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 824, 1))))
	if oF != 1 {
		goto et
	}
	eg = 0
	*I(p.Add(a, v(u(c))+820)) = eg
	*B(p.Add(a, v(u(c))+824)) = b(eg)
	oG = *I(p.Add(a, v(u(c))+808))
	Fn9058(m, oG)
	a = m.M
et:
	{
		m.ExcTag = u(oE)
		m.ExcVals[0] = v(rV)
		m.ExcPending = 1
	}
	goto A
B:
	cj = 0
	if j(1)<<(uint(base.I64_extend_i32_u(T+-3))%64)&70368748896256 == 0 {
		Y = cj
		goto r
	}
	ok = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+i(k[14]))), 0, 1))))
	if ok != 112 {
		Y = cj
		goto r
	}
	ol = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+i(k[15]))), 0, 1))))
	if ol != 108 {
		Y = cj
		goto r
	}
	om = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+i(k[16]))), 0, 1))))
	if om == 95 {
		goto eu
	}
	eb = 0
ev:
	Y = eb
r:
	if Y == 0 {
		goto S
	}
	on = *I(p.Add(a, u(K)))
	ck = 0
	cl = Fn64572(m, on, 512, ck, ck)
	a = m.M
	if cl == ck {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cl)), 0, 4))) = Y
	oo = Fn9478(m, Y)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(cl)), 4, 4))) = oo
S:
	op = *I(p.Add(a, u(K)))
	cm = 0
	ec = Fn64572(m, op, 128, cm, cm)
	a = m.M
	if ec == cm {
		goto ew
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ec)), 0, 8))) = 911
ew:
	aP = 54
ex:
	ed = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP+i(k[16]))), 0, 1))))
	if ed == 47 {
		goto T
	}
	if ed == 92 {
		goto T
	}
	cn = -1
	ee = aP + cn
	if ee != cn {
		aP = ee
		goto ex
	}
	co = cn
ey:
	oq = *I(p.Add(a, u(K)))
	cp = 0
	cq = Fn64572(m, oq, 64, cp, cp)
	a = m.M
	if cq == cp {
		goto ez
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cq)), 4, 4))) = 53 - co
	*I(p.Add(a, u(cq))) = co + 516555
ez:
	or = *I(p.Add(a, u(K)))
	cr = 0
	cs = Fn64572(m, or, 256, cr, cr)
	a = m.M
	if cs == cr {
		goto eA
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cs)), 4, 4))) = 10
	*I(p.Add(a, u(cs))) = 40354
eA:
	Fn15195(m, c+752, q+4, c+740)
	a = m.M
	os = m.ExcPending
	if os != 0 {
		goto U
	}
	ot = *I(p.Add(a, v(u(c))+752))
	ou = i(*S(p.Add(a, v(u(c))+763)))
	if ou < 0 {
		goto eB
	}
	ef = c + 752
eC:
	*I(p.Add(a, v(u(c))+32)) = ef
	ov = Fn9627(m, K, 13966, c+32)
	a = m.M
	ow = m.ExcPending
	if ow != 0 {
		goto eD
	}
	goto bC
eu:
	eb = 305676
	goto ev
U:
	oB = i(m.ExcTag)
	rU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	oC = Fn9629(m, K)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto e
	}
	{
		m.ExcTag = u(oB)
		m.ExcVals[0] = v(rU)
		m.ExcPending = 1
	}
	goto e
T:
	co = aP
	goto ey
eB:
	ef = ot
	goto eC
eD:
	ox = i(m.ExcTag)
	rT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	oy = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 763, 1))))
	if -1 < oy {
		goto eE
	}
	oz = *I(p.Add(a, v(u(c))+752))
	oA = *I(p.Add(a, v(u(c))+760))
	Fn9018(m, oz, oA&2147483647)
	a = m.M
eE:
	{
		m.ExcTag = u(ox)
		m.ExcVals[0] = v(rT)
		m.ExcPending = 1
	}
	goto U
h:
	*I(p.Add(a, u(l5))) = aZ
	*I(p.Add(a, u(l4))) = ai
	aU = cI
	goto f
eF:
	ra = Fn9629(m, L)
	a = m.M
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	cI = 1815
	goto h
u:
	if eS != 0 {
		aU = 0
		goto f
	}
	cI = ab
	goto h
ac:
	L = Fn9626(m, c+48)
	a = m.M
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	qV = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	cw = 0
	eT = Fn64572(m, qV, 65536, cw, cw)
	a = m.M
	if eT == cw {
		goto eG
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(eT)), 0, 8))) = 3
eG:
	qW = *I(p.Add(a, u(L)))
	cx = 0
	eU = Fn64572(m, qW, 2, cx, cx)
	a = m.M
	if eU == cx {
		goto eH
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(eU)), 0, 8))) = 13645
eH:
	V = 58
eI:
	eV = i(*B(p.Add(a, base.MemoryEA(m, v(u(V+i(k[12]))), 0, 1))))
	if eV == 47 {
		goto eJ
	}
	if eV != 92 {
		V = V + -1
		goto eI
	}
eJ:
	cy = 0
	if j(1)<<(uint(base.I64_extend_i32_u(V+-3))%64)&70368748896256 == 0 {
		Z = cy
		goto s
	}
	qX = i(*B(p.Add(a, base.MemoryEA(m, v(u(V+i(k[14]))), 0, 1))))
	if qX != 112 {
		Z = cy
		goto s
	}
	qY = i(*B(p.Add(a, base.MemoryEA(m, v(u(V+i(k[15]))), 0, 1))))
	if qY != 108 {
		Z = cy
		goto s
	}
	qZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(V+i(k[16]))), 0, 1))))
	if qZ == 95 {
		goto eK
	}
	eW = 0
eL:
	Z = eW
s:
	if Z == 0 {
		goto V
	}
	q0 = *I(p.Add(a, u(L)))
	cz = 0
	cA = Fn64572(m, q0, 512, cz, cz)
	a = m.M
	if cA == cz {
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cA)), 0, 4))) = Z
	q1 = Fn9478(m, Z)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(cA)), 4, 4))) = q1
V:
	q2 = *I(p.Add(a, u(L)))
	cB = 0
	eX = Fn64572(m, q2, 128, cB, cB)
	a = m.M
	if eX == cB {
		goto eM
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(eX)), 0, 8))) = 948
eM:
	aT = 54
eN:
	eY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aT+i(k[16]))), 0, 1))))
	if eY == 47 {
		goto W
	}
	if eY == 92 {
		goto W
	}
	cC = -1
	eZ = aT + cC
	if eZ != cC {
		aT = eZ
		goto eN
	}
	cD = cC
eO:
	q3 = *I(p.Add(a, u(L)))
	cE = 0
	cF = Fn64572(m, q3, 64, cE, cE)
	a = m.M
	if cF == cE {
		goto eP
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cF)), 4, 4))) = 53 - cD
	*I(p.Add(a, u(cF))) = cD + 516555
eP:
	q4 = *I(p.Add(a, u(L)))
	cG = 0
	cH = Fn64572(m, q4, 256, cG, cG)
	a = m.M
	if cH == cG {
		goto eQ
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cH)), 4, 4))) = 10
	*I(p.Add(a, u(cH))) = 40354
eQ:
	*I(p.Add(a, u(c))) = 251933
	q5 = Fn9627(m, L, 13645, c)
	a = m.M
	q6 = m.ExcPending
	if q6 != 0 {
		goto eR
	}
	goto eF
eK:
	eW = 305676
	goto eL
eR:
	q7 = i(m.ExcTag)
	rZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q8 = Fn9629(m, L)
	a = m.M
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	{
		m.ExcTag = u(q7)
		m.ExcVals[0] = v(rZ)
		m.ExcPending = 1
	}
	goto a
W:
	cD = aT
	goto eO
}
func Fn65833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var kJ, kK, z, c, t, dP, w, dQ, T, x, n, d, e, fp, O, fq i
	var fr, U, V, fs, y, F, W, vy, kL, kM, kN, g6, kO, A, kP, ft i
	var fu, f, fv, P, kQ, vz, kR, kS, kT, o, g7, fw, g8, kU, g9, ba i
	var ha, kV, hb, kW, hc, kX, hd, kY, X, vA, dR, bb, vB, fx, vC, vD i
	var Y, dS, he, kZ, fy, k0, k1, k2, bc, k3, k4, k5, k6, k7, dT, bd i
	var vE, vF, k8, hf, be, vG, vH, k9, aA, fz, la, lb, lc, ld, le, bf i
	var lf, lg, lh, li, lj, dU, bg, vI, vJ, lk, hg, bh, vK, vL, ll, hh i
	var hi, dV, aB, aC, lm, dW, vM, ln, bi, bj, lo, lp, lq, lr, ls, lt i
	var bk, bl, lu, lv, lw, hj, lx, ly, hk, lz, hl, vN, vO, hm, vP, bm i
	var lA, lB, hn, vQ, fA, fB, ho, vR, lC, Z, dX, lD, fC, lE, lF, lG i
	var bn, lH, lI, lJ, lK, lL, dY, bo, vS, vT, lM, hp, bp, vU, vV, lN i
	var aD, fD, lO, lP, lQ, lR, lS, bq, lT, lU, lV, lW, lX, dZ, br, vW i
	var vX, lY, hq, bs, vY, vZ, lZ, hr, l5, l6, hs, bt, ht, fE, v0, v1 i
	var l7, d0, aa, aE, aF, l8, d1, v2, l9, bu, bv, ma, mb, mc, md, me i
	var mf, bw, bx, mg, mh, mi, mj, hu, hv, hw, v3, mk, ml, v4, hx, v5 i
	var by, hy, fF, hz, v6, mm, v7, mn, mo, fG, mp, mq, d2, mr, ms, mt i
	var mu, mv, d3, bz, v8, v9, mw, hA, bA, wa, wb, mx, wc, my, mz, mA i
	var mB, mC, mD, hB, mE, hC, bB, fH, wd, we, mF, d4, ab, hD, aG, aH i
	var mG, d5, wf, mH, bC, bD, mI, mJ, mK, mL, mM, mN, bE, bF, mO, mP i
	var mQ, mR, hE, hF, hG, wg, mS, mT, wh, hH, wi, bG, hI, fI, hJ, hK i
	var hL, hM, hN, wj, d6, fJ, fK, d7, d8, fL, mU, fM, wk, mV, hO, mW i
	var wl, G, hP, mX, hQ, fN, hR, d9, hS, mY, ea, wm, mZ, hT, wn, wo i
	var m0, ac, eb, hU, m1, fO, m2, m3, m4, bH, m5, m6, m7, m8, m9, ec i
	var bI, wp, wq, na, hV, bJ, wr, ws, nb, aI, fP, nc, nd, ne, nf, ng i
	var bK, nh, ni, nj, nk, nl, ed, bL, wt, wu, nm, hW, bM, wv, ww, nn i
	var hX, hY, no, np, wx, bN, nq, wy, nr, wz, ns, wA, hZ, bO, fQ, fR i
	var nt, nu, nv, nw, h0, nx, C, fS, g, fT, Q, ny, nz, nA, q, h1 i
	var fU, h2, nB, h3, bP, h4, nC, h5, nD, h6, nE, ad, ee, bQ, wB, fV i
	var wC, wD, ae, ef, h7, nF, fW, nG, nH, nI, bR, nJ, nK, nL, nM, nN i
	var eg, bS, wE, wF, nO, h8, bT, wG, wH, nP, aJ, fX, nQ, nR, nS, nT i
	var nU, bU, nV, nW, nX, nY, nZ, eh, bV, wI, wJ, n0, h9, bW, wK, wL i
	var n1, ia, ib, ei, aK, aL, n2, ej, wM, n3, bX, bY, n4, n5, n6, n7 i
	var n8, n9, bZ, b0, oa, ob, oc, ic, od, oe, id, of, ie, wN, wO, ig i
	var wP, b1, og, oh, ih, wQ, fY, fZ, ii, wR, oi, af, ek, oj, f0, ok i
	var ol, om, b2, on, oo, op, oq, or, el, b3, wS, wT, os, ij, b4, wU i
	var wV, ot, aM, f1, ou, ov, ow, ox, oy, b5, oz, oA, oB, oC, oD, em i
	var b6, wW, wX, oE, ik, b7, wY, wZ, oF, il, oG, oH, im, b8, in, f2 i
	var w0, w1, oI, en, ag, aN, aO, oJ, eo, w2, oK, b9, ca, oL, oM, oN i
	var oO, oP, oQ, cb, cc, oR, oS, oT, oU, io, ip, iq, w3, oV, oW, w4 i
	var ir, w5, cd, is, f3, it, w6, oX, w7, oY, oZ, f4, o0, o1, ep, o2 i
	var o3, o4, o5, o6, eq, ce, w8, w9, o7, iu, cf, xa, xb, o8, xc, o9 i
	var pa, pb, pc, pd, iv, pe, iw, cg, f5, xd, xe, pf, er, ah, ix, aP i
	var aQ, pg, es, xf, ph, ch, ci, pi, pj, pk, pl, pm, pn, cj, ck, po i
	var pp, pq, pr, iy, iz, iA, xg, ps, pt, xh, iB, xi, cl, iC, f6, iD i
	var iE, iF, iG, iH, xj, et, f7, f8, eu, ev, f9, pu, ga, iI, pv, K i
	var iJ, pw, iK, gb, iL, ew, iM, px, ex, xk, py, iN, xl, xm, pz, ai i
	var ey, iO, pA, gc, pB, pC, pD, cm, pE, pF, pG, pH, pI, ez, cn, xn i
	var xo, pJ, iP, co, xp, xq, pK, aR, gd, pL, pM, pN, pO, pP, cp, pQ i
	var pR, pS, pT, pU, eA, cq, xr, xs, pV, iQ, cr, xt, xu, pW, iR, iS i
	var pX, pY, xv, cs, pZ, xw, p0, xx, p1, iT, ct, ge, gf, p2, p3, p4 i
	var p5, iU, p6, D, gg, k, gh, R, p7, p8, p9, r, iV, gi, iW, qa i
	var iX, cu, iY, qb, iZ, qc, i0, qd, aj, eB, cv, xy, gj, xz, xA, ak i
	var eC, i1, qe, gk, qf, qg, qh, cw, qi, qj, qk, ql, qm, eD, cx, xB i
	var xC, qn, i2, cy, xD, xE, qo, aS, gl, qp, qq, qr, qs, qt, cz, qu i
	var qv, qw, qx, qy, eE, cA, xF, xG, qz, i3, cB, xH, xI, qA, i4, i5 i
	var eF, aT, aU, qB, eG, xJ, qC, cC, cD, qD, qE, qF, qG, qH, qI, cE i
	var cF, qJ, qK, qL, i6, qM, qN, i7, qO, i8, xK, xL, i9, xM, cG, qP i
	var qQ, ja, xN, gm, gn, jb, xO, qR, al, eH, qS, gp, qT, qU, qV, cH i
	var qW, qX, qY, qZ, q0, eI, cI, xP, xQ, q1, jc, cJ, xR, xS, q2, aV i
	var gq, q3, q4, q5, q6, q7, cK, q8, q9, ra, rb, rc, eJ, cL, xT, xU i
	var rd, jd, cM, xV, xW, re, je, rf, rg, jf, cN, jg, gr, xX, xY, rh i
	var eK, am, aW, aX, ri, eL, xZ, rj, cO, cP, rk, rl, rm, rn, ro, rp i
	var cQ, cR, rq, rr, rs, rt, jh, ji, jj, x0, ru, rv, x1, jk, x2, cS i
	var jl, gs, jm, x3, rw, x4, rx, ry, gt, rz, rA, eM, rB, rC, rD, rE i
	var rF, eN, cT, x5, x6, rG, jn, cU, x7, x8, rH, x9, rI, rJ, rK, rL i
	var rM, jo, rN, jp, cV, gu, ya, yb, rO, eO, an, jq, aY, aZ, rP, eP i
	var yc, rQ, cW, cX, rR, rS, rT, rU, rV, rW, cY, cZ, rX, rY, rZ, r0 i
	var jr, js, jt, yd, r1, r2, ye, ju, yf, c0, jv, gv, jw, jx, jy, jz i
	var jA, yg, eQ, gw, gx, eR, eS, gy, r3, gz, jB, r4, L, jC, r5, jD i
	var gA, jE, eT, jF, r6, eU, yh, r7, jG, yi, yj, r8, ao, eV, jH, r9 i
	var gB, sa, sb, sc, c1, sd, se, sf, sg, sh, eW, c2, yk, yl, si, jI i
	var c3, ym, yn, sj, a0, gC, sk, sl, sm, sn, so, c4, sp, sq, sr, ss i
	var st, eX, c5, yo, yp, su, jJ, c6, yq, yr, sv, jK, jL, sw, sx, ys i
	var c7, sy, yt, sz, yu, sA, jM, c8, gD, gE, sB, sC, sD, sE, jN, sF i
	var E, gF, l, gG, S, sG, sH, sI, s, jO, gH, jP, sJ, jQ, c9, jR i
	var sK, jS, sL, jT, sM, ap, eY, da, yv, gI, yw, yx, aq, eZ, jU, sN i
	var gJ, sO, sP, sQ, db, sR, sS, sT, sU, sV, e0, dc, yy, yz, sW, jV i
	var dd, yA, yB, sX, a1, gK, sY, sZ, s0, s1, s2, de, s3, s4, s5, s6 i
	var s7, e1, df, yC, yD, s8, jW, dg, yE, yF, s9, jX, jY, e2, a2, a3 i
	var ta, e3, yG, tb, dh, di, tc, td, te, tf, tg, th, dj, dk, ti, tj i
	var tk, jZ, tl, tm, j0, tn, j1, yH, yI, j2, yJ, dl, to, tp, j3, yK i
	var gL, gM, j4, yL, tq, ar, e4, tr, gN, ts, tt, tu, dm, tv, tw, tx i
	var ty, tz, e5, dn, yM, yN, tA, j5, do, yO, yP, tB, a4, gO, tC, tD i
	var tE, tF, tG, dp, tH, tI, tJ, tK, tL, e6, dq, yQ, yR, tM, j6, dr i
	var yS, yT, tN, j7, tO, tP, j8, ds, j9, gP, yU, yV, tQ, e7, as, a5 i
	var a6, tR, e8, yW, tS, dt, du, tT, tU, tV, tW, tX, tY, dv, dw, tZ i
	var t0, t1, t2, ka, kb, kc, yX, t3, t4, yY, kd, yZ, dx, ke, gQ, kf i
	var y0, t5, y1, t6, t7, gR, t8, t9, e9, ua, ub, uc, ud, ue, fa, dy i
	var y2, y3, uf, kg, dz, y4, y5, ug, y6, uh, ui, uj, uk, ul, kh, um i
	var ki, dA, gS, y7, y8, un, fb, at, kj, a7, a8, uo, fc, y9, up, dB i
	var dC, uq, ur, us, ut, uu, uv, dD, dE, uw, ux, uy, uz, kk, kl, km i
	var za, uA, uB, zb, kn, zc, dF, ko, gT, kp, kq, kr, ks, kt, zd, fd i
	var gU, gV, fe, ff, gW, uC, gX, ku, uD, N, kv, uE, kw, gY, kx, fg i
	var ky, uF, fh, ze, uG, kz, zf, zg, uH, au, fi, kA, uI, gZ, uJ, uK i
	var uL, dG, uM, uN, uO, uP, uQ, fj, dH, zh, zi, uR, kB, dI, zj, zk i
	var uS, a9, g0, uT, uU, uV, uW, uX, dJ, uY, uZ, u0, u1, u2, fk, dK i
	var zl, zm, u3, kC, dL, zn, zo, u4, kD, kE, u5, u6, zp, dM, u7, zq i
	var u8, zr, u9, kF, dN, g1, g2, va, av, aw, ax, ay, az, fl, dO, fm i
	var fn, fo, vb, vc, vd, ve, vf, vg, vh, vi i
	var zs, zt, zu, zv, zw, zx, zy, zz, zA, zB, zC, zD, zE, zF, zG, zH j
	var zI, zJ, zK, zL, zM, zN, zO, zP, zQ, zR, zS, zT, zU, zV, zW, zX j
	var zY, zZ, z0, z1, z2, z3, z4, z5, z6, z7, z8, z9, vj, g3, Aa, vk j
	var vl, kG, Ab, Ac, Ad, Ae, Af, Ag, Ah, Ai, Aj, Ak, Al, Am, An, Ao j
	var Ap, Aq, Ar, As, At, Au, Av, Aw, Ax, Ay, Az, AA, AB, AC, AD, vm j
	var AE, AF, AG, AH, AI, AJ, AK, AL, AM, AN, AO, AP, AQ, AR, AS, vn j
	var AT, AU, AV, AW, vo, g4, AX, vp, vq, kH, AY, AZ, A0, A1, A2, A3 j
	var A4, A5, A6, A7, A8, A9, Ba, Bb, Bc, Bd, Be, Bf, Bg, Bh, Bi, Bj j
	var Bk, Bl, Bm, Bn, Bo, Bp, Bq, vr, Br, Bs, Bt, Bu, Bv, Bw, Bx, By j
	var Bz, BA, BB, BC, BD, BE, BF, vs, BG, BH, BI, BJ, vt, g5, BK, vu j
	var vv, kI, BL, BM, BN, BO, BP, BQ, BR, BS, BT, BU, BV, BW, BX, BY j
	var BZ, B0, B1, B2, B3, B4, B5, B6, B7, B8, B9, Ca, Cb, Cc, Cd, vw j
	var Ce, Cf, Cg, Ch, Ci, Cj, Ck, Cl, Cm, Cn, Co, Cp, Cq, Cr, Cs, vx j
	var Ct, Cu, Cv, Cw j
	_, _, _, _, _, _, _, _, _, _, _, _ = vB, v6, wm, wB, w6, xk, xy, x3, yh, yv, y0, ze
	kJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	kK = 1
	if u(kK) < u(kJ) {
		goto by
	}
	z = kK
bz:
	c = l3 + l4
	t = c + -8
	dP = *I(p.Add(a, v(u(l0))+180))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(dP)), 4, 4)))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(dP)), 12, 4)))
	T = w + dQ
	x = *I(p.Add(a, u(dP)))
	n = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, v(u(l0))+12))
	e = n + d
	fp = x + (l3 - e)
	O = w - x + d
	fq = 0 - O
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	V = *I(p.Add(a, u(l2)))
	fs = *I(p.Add(a, v(u(l0))+192))
	y = *I(p.Add(a, v(u(l0))+92))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(dP)), 192, 4)))
	W = *I(p.Add(a, v(u(dP))+92))
	vy = *I(p.Add(a, v(u(l0))+200))
	switch vy + -5 {
	case 0:
		goto bA
	case 1:
		goto bB
	case 2:
		goto bC
	default:
	}
	if fr == 0 {
		goto A
	}
	if 29 < u(F) {
		goto A
	}
	kL = 0
bD:
	kM = kL + 64
	if u(kM) < u(i(4)<<(uint(F)%32)) {
		kL = kM
		goto bD
	}
A:
	kN = l3 + z
	if u(t) < u(kN) {
		av = l2
		aw = l3
		ax = c
		ay = U
		az = V
		goto a
	}
	g6 = -1
	kO = c + -3
	A = c + -32
	kP = 24 - F
	ft = 32 - fs
	fu = l3 + base.B2i32(fp == T)
	f = l3
	fv = U
	P = V
	kQ = kN
bE:
	vz = *I(p.Add(a, base.MemoryEA(m, v(u(fu)), 0, 4)))
	kR = vz * -1640531535
	kS = i(u(kR) >> (uint(kP) % 32))
	kT = *I(p.Add(a, base.MemoryEA(m, v(u(W+i(u(kS)>>6)&67108860)), 0, 4)))
	g7 = fu
	g8 = fu + 256
	g9 = kR
	ha = kQ
	hb = kT
	hc = kS ^ kT
	hd = z
	o = g7
	fw = g8
	kU = g9
	ba = ha
	kV = hb
	kW = hc
	kX = hd
bF:
	kY = y + i(u(kU)>>(uint(ft)%32))<<2
	X = *I(p.Add(a, base.MemoryEA(m, v(u(kY)), 0, 4)))
	vA = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	dR = o - n
	*I(p.Add(a, u(kY))) = dR
	bb = dR - P + 1
	if 4294967292 < u(bb-d) {
		goto B
	}
	vB = base.B2i32(u(bb) < u(d))
	if u(bb) < u(d) {
		goto bG
	}
	fx = n + bb
bH:
	vC = *I(p.Add(a, base.MemoryEA(m, v(u(fx)), 0, 4)))
	vD = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 4)))
	if vC != vD {
		goto B
	}
	Y = o + 5
	dS = fx + 4
	if u(bb) < u(d) {
		goto bI
	}
	he = c
bJ:
	kZ = Y + (he - dS)
	if u(kZ) < u(c) {
		goto bK
	}
	fy = c
bL:
	k0 = fy + -3
	if u(k0) <= u(Y) {
		dT = dS
		bd = Y
		goto C
	}
	k1 = *I(p.Add(a, base.MemoryEA(m, v(u(dS)), 0, 4)))
	k2 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if k1 != k2 {
		goto bM
	}
	bc = 0
bN:
	k3 = o + 9 + bc
	if u(k0) <= u(k3) {
		goto bO
	}
	k4 = bc + 4
	k5 = *I(p.Add(a, base.MemoryEA(m, v(u(fx+8+bc)), 0, 4)))
	k6 = *I(p.Add(a, base.MemoryEA(m, v(u(k3)), 0, 4)))
	if k5 == k6 {
		bc = k4
		goto bN
	}
	aA = i(u(base.I32_ctz(k6^k5))>>3) + k4
D:
	if dS+aA != he {
		hi = aA
		goto bP
	}
	fz = Y + aA
	la = c + -3
	if u(fz) < u(la) {
		goto bQ
	}
	dU = e
	bg = fz
bR:
	if u(c+-1) <= u(bg) {
		hg = dU
		bh = bg
		goto E
	}
	vI = i(*H(p.Add(a, base.MemoryEA(m, v(u(dU)), 0, 2))))
	vJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 2))))
	if vI != vJ {
		hg = dU
		bh = bg
		goto E
	}
	lk = 2
	hg = dU + lk
	bh = bg + lk
E:
	if u(c) <= u(bh) {
		ll = bh
		goto bS
	}
	vK = i(*B(p.Add(a, base.MemoryEA(m, v(u(hg)), 0, 1))))
	vL = i(*B(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 1))))
	ll = bh + base.B2i32(vK == vL)
bS:
	hh = ll - fz
F:
	hi = hh + aA
bP:
	dV = o + 1
	aB = dV - f
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(A) < u(dV) {
		goto bT
	}
	zs = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	lm = 8
	zt = *J(p.Add(a, base.MemoryEA(m, v(u(f+lm)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aC+lm)), 0, 8))) = zt
	*J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8))) = zs
	dW = *I(p.Add(a, v(u(l1))+12))
	if 16 < u(aB) {
		goto bU
	}
	*I(p.Add(a, v(u(l1))+12)) = dW + aB
	vM = *I(p.Add(a, v(u(l1))+4))
	bm = vM
G:
	lA = hi + 4
	lB = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4))) = lB
	*H(p.Add(a, base.MemoryEA(m, v(u(bm)), 4, 2))) = h(aB)
	hn = hi + lB
	if u(hn) <= 65535 {
		d6 = bm
		fJ = hn
		fK = lA
		d7 = fv
		d8 = P
		fL = dV
		goto o
	}
	fI = bm
	hJ = hn
	hK = lA
	hL = fv
	hM = dV
	hN = P
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 2
	wj = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (fI - wj) >> 3
	d6 = fI
	fJ = hJ
	fK = hK
	d7 = hL
	d8 = hN
	fL = hM
o:
	*H(p.Add(a, base.MemoryEA(m, v(u(d6)), 6, 2))) = h(fJ)
	mU = d6 + 8
	*I(p.Add(a, v(u(l1))+4)) = mU
	fM = fL + fK
	if u(t) < u(fM) {
		bO = fM
		fQ = d7
		fR = d8
		goto I
	}
	wk = *I(p.Add(a, base.MemoryEA(m, v(u(n+2+dR)), 0, 4)))
	mV = -1640531535
	hO = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(y+i(u(wk*mV)>>(uint(ft)%32))<<(uint(hO)%32))), 0, 4))) = dR + hO
	mW = fM + -2
	wl = *I(p.Add(a, base.MemoryEA(m, v(u(mW)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+i(u(wl*mV)>>(uint(ft)%32))<<(uint(hO)%32))), 0, 4))) = mW - n
	hP = fM
	hQ = mU
	hR = d8
	hS = d7
	G = hP
	mX = hQ
	fN = hR
	d9 = hS
bV:
	mY = G - n
	ea = mY - d9
	if 4294967292 < u(ea-d) {
		goto J
	}
	wm = base.B2i32(u(ea) < u(d))
	if u(ea) < u(d) {
		goto bW
	}
	mZ = n
bX:
	hT = mZ + ea
	wn = *I(p.Add(a, base.MemoryEA(m, v(u(hT)), 0, 4)))
	wo = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if wn != wo {
		goto J
	}
	m0 = 4
	ac = G + m0
	eb = hT + m0
	if u(ea) < u(d) {
		goto bY
	}
	hU = c
bZ:
	m1 = ac + (hU - eb)
	if u(m1) < u(c) {
		goto b0
	}
	fO = c
b1:
	m2 = fO + -3
	if u(m2) <= u(ac) {
		ec = eb
		bI = ac
		goto K
	}
	m3 = *I(p.Add(a, base.MemoryEA(m, v(u(eb)), 0, 4)))
	m4 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if m3 != m4 {
		goto b2
	}
	vc = 8
	bH = 0
b3:
	m5 = G + vc + bH
	if u(m2) <= u(m5) {
		goto b4
	}
	m6 = bH + 4
	m7 = *I(p.Add(a, base.MemoryEA(m, v(u(hT+vc+bH)), 0, 4)))
	m8 = *I(p.Add(a, base.MemoryEA(m, v(u(m5)), 0, 4)))
	if m7 == m8 {
		bH = m6
		goto b3
	}
	aI = i(u(base.I32_ctz(m8^m7))>>3) + m6
L:
	if eb+aI != hU {
		hY = aI
		goto b5
	}
	fP = ac + aI
	nc = c + -3
	if u(fP) < u(nc) {
		goto b6
	}
	ed = e
	bL = fP
b7:
	if u(c+-1) <= u(bL) {
		hW = ed
		bM = bL
		goto M
	}
	wt = i(*H(p.Add(a, base.MemoryEA(m, v(u(ed)), 0, 2))))
	wu = i(*H(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 2))))
	if wt != wu {
		hW = ed
		bM = bL
		goto M
	}
	nm = 2
	hW = ed + nm
	bM = bL + nm
M:
	if u(c) <= u(bM) {
		nn = bM
		goto b8
	}
	wv = i(*B(p.Add(a, base.MemoryEA(m, v(u(hW)), 0, 1))))
	ww = i(*B(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 1))))
	nn = bM + base.B2i32(wv == ww)
b8:
	hX = nn - fP
N:
	hY = hX + aI
b5:
	if u(A) < u(G) {
		bN = mX
		goto b9
	}
	z8 = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	no = *I(p.Add(a, v(u(l1))+12))
	np = 8
	z9 = *J(p.Add(a, base.MemoryEA(m, v(u(G+np)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(no+np)), 0, 8))) = z9
	*J(p.Add(a, base.MemoryEA(m, v(u(no)), 0, 8))) = z8
	wx = *I(p.Add(a, v(u(l1))+4))
	bN = wx
b9:
	nq = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 4))) = nq
	wy = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(bN)), 4, 2))) = h(wy)
	nr = hY + nq
	if u(nr) < 65536 {
		goto ca
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 2
	wz = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (bN - wz) >> 3
ca:
	*H(p.Add(a, base.MemoryEA(m, v(u(bN)), 6, 2))) = h(nr)
	ns = bN + 8
	*I(p.Add(a, v(u(l1))+4)) = ns
	wA = *I(p.Add(a, u(G)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+i(u(wA*-1640531535)>>(uint(ft)%32))<<2)), 0, 4))) = mY
	hZ = G + hY + 4
	if u(hZ) <= u(t) {
		hP = hZ
		hQ = ns
		hR = d9
		hS = fN
		G = hP
		mX = hQ
		fN = hR
		d9 = hS
		goto bV
	}
	bO = hZ
	fQ = fN
	fR = d9
I:
	nt = bO + z
	if u(nt) <= u(t) {
		fu = bO
		f = bO
		fv = fQ
		P = fR
		kQ = nt
		goto bE
	}
	fl = bO
	dO = l2
	fm = c
	fn = fQ
	fo = fR
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(dO)), 4, 4))) = fn
	*I(p.Add(a, u(dO))) = fo
	return fm - fl
by:
	z = kJ
	goto bz
a:
	fl = aw
	dO = av
	fm = ax
	fn = ay
	fo = az
	goto b
bA:
	if fr == 0 {
		goto O
	}
	if 29 < u(F) {
		goto O
	}
	sC = 0
cb:
	sD = sC + 64
	if u(sD) < u(i(4)<<(uint(F)%32)) {
		sC = sD
		goto cb
	}
O:
	sE = l3 + z
	if u(t) < u(sE) {
		av = l2
		aw = l3
		ax = c
		ay = U
		az = V
		goto a
	}
	jN = -1
	sF = c + -3
	E = c + -32
	vt = base.I64_extend_i32_u(56 - F)
	g5 = base.I64_extend_i32_u(64 - fs)
	gF = l3 + base.B2i32(fp == T)
	l = l3
	gG = U
	S = V
	sG = sE
cc:
	BK = *J(p.Add(a, base.MemoryEA(m, v(u(gF)), 0, 8)))
	vu = BK * -3523014627271114752
	sH = base.I32_wrap_i64(j(v(vu) >> (uint(vt) % 64)))
	sI = *I(p.Add(a, base.MemoryEA(m, v(u(W+i(u(sH)>>6)&67108860)), 0, 4)))
	jO = gF
	jP = gF + 256
	jQ = z
	jR = sG
	jS = sI
	jT = sI ^ sH
	kI = vu
	s = jO
	gH = jP
	sJ = jQ
	c9 = jR
	sK = jS
	sL = jT
	vv = kI
cd:
	sM = y + base.I32_wrap_i64(j(v(vv)>>(uint(g5)%64)))<<2
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(sM)), 0, 4)))
	eY = s - n
	*I(p.Add(a, u(sM))) = eY
	BL = *J(p.Add(a, base.MemoryEA(m, v(u(c9)), 0, 8)))
	da = eY - S + 1
	if 4294967292 < u(da-d) {
		goto P
	}
	yv = base.B2i32(u(da) < u(d))
	if u(da) < u(d) {
		goto ce
	}
	gI = n + da
cf:
	yw = *I(p.Add(a, base.MemoryEA(m, v(u(gI)), 0, 4)))
	yx = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 1, 4)))
	if yw != yx {
		goto P
	}
	aq = s + 5
	eZ = gI + 4
	if u(da) < u(d) {
		goto cg
	}
	jU = c
ch:
	sN = aq + (jU - eZ)
	if u(sN) < u(c) {
		goto ci
	}
	gJ = c
cj:
	sO = gJ + -3
	if u(sO) <= u(aq) {
		e0 = eZ
		dc = aq
		goto Q
	}
	sP = *I(p.Add(a, base.MemoryEA(m, v(u(eZ)), 0, 4)))
	sQ = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if sP != sQ {
		goto ck
	}
	db = 0
cl:
	sR = s + 9 + db
	if u(sO) <= u(sR) {
		goto cm
	}
	sS = db + 4
	sT = *I(p.Add(a, base.MemoryEA(m, v(u(gI+8+db)), 0, 4)))
	sU = *I(p.Add(a, base.MemoryEA(m, v(u(sR)), 0, 4)))
	if sT == sU {
		db = sS
		goto cl
	}
	a1 = i(u(base.I32_ctz(sU^sT))>>3) + sS
R:
	if eZ+a1 != jU {
		jY = a1
		goto cn
	}
	gK = aq + a1
	sY = c + -3
	if u(gK) < u(sY) {
		goto co
	}
	e1 = e
	df = gK
cp:
	if u(c+-1) <= u(df) {
		jW = e1
		dg = df
		goto S
	}
	yC = i(*H(p.Add(a, base.MemoryEA(m, v(u(e1)), 0, 2))))
	yD = i(*H(p.Add(a, base.MemoryEA(m, v(u(df)), 0, 2))))
	if yC != yD {
		jW = e1
		dg = df
		goto S
	}
	s8 = 2
	jW = e1 + s8
	dg = df + s8
S:
	if u(c) <= u(dg) {
		s9 = dg
		goto cq
	}
	yE = i(*B(p.Add(a, base.MemoryEA(m, v(u(jW)), 0, 1))))
	yF = i(*B(p.Add(a, base.MemoryEA(m, v(u(dg)), 0, 1))))
	s9 = dg + base.B2i32(yE == yF)
cq:
	jX = s9 - gK
T:
	jY = jX + a1
cn:
	e2 = s + 1
	a2 = e2 - l
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(E) < u(e2) {
		goto cr
	}
	BM = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	ta = 8
	BN = *J(p.Add(a, base.MemoryEA(m, v(u(l+ta)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a3+ta)), 0, 8))) = BN
	*J(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 8))) = BM
	e3 = *I(p.Add(a, v(u(l1))+12))
	if 16 < u(a2) {
		goto cs
	}
	*I(p.Add(a, v(u(l1))+12)) = e3 + a2
	yG = *I(p.Add(a, v(u(l1))+4))
	dl = yG
U:
	to = jY + 4
	tp = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(dl)), 0, 4))) = tp
	*H(p.Add(a, base.MemoryEA(m, v(u(dl)), 4, 2))) = h(a2)
	j3 = jY + tp
	if u(j3) <= 65535 {
		fd = dl
		gU = j3
		gV = to
		fe = gG
		ff = S
		gW = e2
		goto p
	}
	gT = dl
	kp = j3
	kq = to
	kr = gG
	ks = e2
	kt = S
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 2
	zd = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (gT - zd) >> 3
	fd = gT
	gU = kp
	gV = kq
	fe = kr
	ff = kt
	gW = ks
p:
	*H(p.Add(a, base.MemoryEA(m, v(u(fd)), 6, 2))) = h(gU)
	uC = fd + 8
	*I(p.Add(a, v(u(l1))+4)) = uC
	gX = gW + gV
	if u(t) < u(gX) {
		dN = gX
		g1 = fe
		g2 = ff
		goto W
	}
	Cs = *J(p.Add(a, base.MemoryEA(m, v(u(n+2+eY)), 0, 8)))
	vx = -3523014627271114752
	ku = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(y+base.I32_wrap_i64(j(v(Cs*vx)>>(uint(g5)%64)))<<(uint(ku)%32))), 0, 4))) = eY + ku
	uD = gX + -2
	Ct = *J(p.Add(a, base.MemoryEA(m, v(u(uD)), 0, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+base.I32_wrap_i64(j(v(Ct*vx)>>(uint(g5)%64)))<<(uint(ku)%32))), 0, 4))) = uD - n
	kv = gX
	kw = uC
	kx = ff
	ky = fe
	N = kv
	uE = kw
	gY = kx
	fg = ky
ct:
	uF = N - n
	fh = uF - fg
	if 4294967292 < u(fh-d) {
		goto X
	}
	ze = base.B2i32(u(fh) < u(d))
	if u(fh) < u(d) {
		goto cu
	}
	uG = n
cv:
	kz = uG + fh
	zf = *I(p.Add(a, base.MemoryEA(m, v(u(kz)), 0, 4)))
	zg = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if zf != zg {
		goto X
	}
	uH = 4
	au = N + uH
	fi = kz + uH
	if u(fh) < u(d) {
		goto cw
	}
	kA = c
cx:
	uI = au + (kA - fi)
	if u(uI) < u(c) {
		goto cy
	}
	gZ = c
cz:
	uJ = gZ + -3
	if u(uJ) <= u(au) {
		fj = fi
		dH = au
		goto Y
	}
	uK = *I(p.Add(a, base.MemoryEA(m, v(u(fi)), 0, 4)))
	uL = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if uK != uL {
		goto cA
	}
	vi = 8
	dG = 0
cB:
	uM = N + vi + dG
	if u(uJ) <= u(uM) {
		goto cC
	}
	uN = dG + 4
	uO = *I(p.Add(a, base.MemoryEA(m, v(u(kz+vi+dG)), 0, 4)))
	uP = *I(p.Add(a, base.MemoryEA(m, v(u(uM)), 0, 4)))
	if uO == uP {
		dG = uN
		goto cB
	}
	a9 = i(u(base.I32_ctz(uP^uO))>>3) + uN
Z:
	if fi+a9 != kA {
		kE = a9
		goto cD
	}
	g0 = au + a9
	uT = c + -3
	if u(g0) < u(uT) {
		goto cE
	}
	fk = e
	dK = g0
cF:
	if u(c+-1) <= u(dK) {
		kC = fk
		dL = dK
		goto aa
	}
	zl = i(*H(p.Add(a, base.MemoryEA(m, v(u(fk)), 0, 2))))
	zm = i(*H(p.Add(a, base.MemoryEA(m, v(u(dK)), 0, 2))))
	if zl != zm {
		kC = fk
		dL = dK
		goto aa
	}
	u3 = 2
	kC = fk + u3
	dL = dK + u3
aa:
	if u(c) <= u(dL) {
		u4 = dL
		goto cG
	}
	zn = i(*B(p.Add(a, base.MemoryEA(m, v(u(kC)), 0, 1))))
	zo = i(*B(p.Add(a, base.MemoryEA(m, v(u(dL)), 0, 1))))
	u4 = dL + base.B2i32(zn == zo)
cG:
	kD = u4 - g0
ab:
	kE = kD + a9
cD:
	if u(E) < u(N) {
		dM = uE
		goto cH
	}
	Cu = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	u5 = *I(p.Add(a, v(u(l1))+12))
	u6 = 8
	Cv = *J(p.Add(a, base.MemoryEA(m, v(u(N+u6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(u5+u6)), 0, 8))) = Cv
	*J(p.Add(a, base.MemoryEA(m, v(u(u5)), 0, 8))) = Cu
	zp = *I(p.Add(a, v(u(l1))+4))
	dM = zp
cH:
	u7 = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(dM)), 0, 4))) = u7
	zq = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(dM)), 4, 2))) = h(zq)
	u8 = kE + u7
	if u(u8) < 65536 {
		goto cI
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 2
	zr = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (dM - zr) >> 3
cI:
	*H(p.Add(a, base.MemoryEA(m, v(u(dM)), 6, 2))) = h(u8)
	u9 = dM + 8
	*I(p.Add(a, v(u(l1))+4)) = u9
	Cw = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+base.I32_wrap_i64(j(v(Cw*-3523014627271114752)>>(uint(g5)%64)))<<2)), 0, 4))) = uF
	kF = N + kE + 4
	if u(kF) <= u(t) {
		kv = kF
		kw = u9
		kx = fg
		ky = gY
		N = kv
		uE = kw
		gY = kx
		fg = ky
		goto ct
	}
	dN = kF
	g1 = gY
	g2 = fg
W:
	va = dN + z
	if u(va) <= u(t) {
		gF = dN
		l = dN
		gG = g1
		S = g2
		sG = va
		goto cc
	}
	fl = dN
	dO = l2
	fm = c
	fn = g1
	fo = g2
	goto b
bB:
	if fr == 0 {
		goto ac
	}
	if 29 < u(F) {
		goto ac
	}
	p3 = 0
cJ:
	p4 = p3 + 64
	if u(p4) < u(i(4)<<(uint(F)%32)) {
		p3 = p4
		goto cJ
	}
ac:
	p5 = l3 + z
	if u(t) < u(p5) {
		av = l2
		aw = l3
		ax = c
		ay = U
		az = V
		goto a
	}
	iU = -1
	p6 = c + -3
	D = c + -32
	vo = base.I64_extend_i32_u(56 - F)
	g4 = base.I64_extend_i32_u(64 - fs)
	gg = l3 + base.B2i32(fp == T)
	k = l3
	gh = U
	R = V
	p7 = p5
cK:
	AX = *J(p.Add(a, base.MemoryEA(m, v(u(gg)), 0, 8)))
	vp = AX * -3523014627193847808
	p8 = base.I32_wrap_i64(j(v(vp) >> (uint(vo) % 64)))
	p9 = *I(p.Add(a, base.MemoryEA(m, v(u(W+i(u(p8)>>6)&67108860)), 0, 4)))
	iV = gg
	iW = gg + 256
	iX = z
	iY = p7
	iZ = p9
	i0 = p9 ^ p8
	kH = vp
	r = iV
	gi = iW
	qa = iX
	cu = iY
	qb = iZ
	qc = i0
	vq = kH
cL:
	qd = y + base.I32_wrap_i64(j(v(vq)>>(uint(g4)%64)))<<2
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(qd)), 0, 4)))
	eB = r - n
	*I(p.Add(a, u(qd))) = eB
	AY = *J(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 8)))
	cv = eB - R + 1
	if 4294967292 < u(cv-d) {
		goto ad
	}
	xy = base.B2i32(u(cv) < u(d))
	if u(cv) < u(d) {
		goto cM
	}
	gj = n + cv
cN:
	xz = *I(p.Add(a, base.MemoryEA(m, v(u(gj)), 0, 4)))
	xA = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 4)))
	if xz != xA {
		goto ad
	}
	ak = r + 5
	eC = gj + 4
	if u(cv) < u(d) {
		goto cO
	}
	i1 = c
cP:
	qe = ak + (i1 - eC)
	if u(qe) < u(c) {
		goto cQ
	}
	gk = c
cR:
	qf = gk + -3
	if u(qf) <= u(ak) {
		eD = eC
		cx = ak
		goto ae
	}
	qg = *I(p.Add(a, base.MemoryEA(m, v(u(eC)), 0, 4)))
	qh = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if qg != qh {
		goto cS
	}
	cw = 0
cT:
	qi = r + 9 + cw
	if u(qf) <= u(qi) {
		goto cU
	}
	qj = cw + 4
	qk = *I(p.Add(a, base.MemoryEA(m, v(u(gj+8+cw)), 0, 4)))
	ql = *I(p.Add(a, base.MemoryEA(m, v(u(qi)), 0, 4)))
	if qk == ql {
		cw = qj
		goto cT
	}
	aS = i(u(base.I32_ctz(ql^qk))>>3) + qj
af:
	if eC+aS != i1 {
		i5 = aS
		goto cV
	}
	gl = ak + aS
	qp = c + -3
	if u(gl) < u(qp) {
		goto cW
	}
	eE = e
	cA = gl
cX:
	if u(c+-1) <= u(cA) {
		i3 = eE
		cB = cA
		goto ag
	}
	xF = i(*H(p.Add(a, base.MemoryEA(m, v(u(eE)), 0, 2))))
	xG = i(*H(p.Add(a, base.MemoryEA(m, v(u(cA)), 0, 2))))
	if xF != xG {
		i3 = eE
		cB = cA
		goto ag
	}
	qz = 2
	i3 = eE + qz
	cB = cA + qz
ag:
	if u(c) <= u(cB) {
		qA = cB
		goto cY
	}
	xH = i(*B(p.Add(a, base.MemoryEA(m, v(u(i3)), 0, 1))))
	xI = i(*B(p.Add(a, base.MemoryEA(m, v(u(cB)), 0, 1))))
	qA = cB + base.B2i32(xH == xI)
cY:
	i4 = qA - gl
ah:
	i5 = i4 + aS
cV:
	eF = r + 1
	aT = eF - k
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(D) < u(eF) {
		goto cZ
	}
	AZ = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	qB = 8
	A0 = *J(p.Add(a, base.MemoryEA(m, v(u(k+qB)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aU+qB)), 0, 8))) = A0
	*J(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 8))) = AZ
	eG = *I(p.Add(a, v(u(l1))+12))
	if 16 < u(aT) {
		goto c0
	}
	*I(p.Add(a, v(u(l1))+12)) = eG + aT
	xJ = *I(p.Add(a, v(u(l1))+4))
	cG = xJ
ai:
	qP = i5 + 4
	qQ = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(cG)), 0, 4))) = qQ
	*H(p.Add(a, base.MemoryEA(m, v(u(cG)), 4, 2))) = h(aT)
	ja = i5 + qQ
	if u(ja) <= 65535 {
		eQ = cG
		gw = ja
		gx = qP
		eR = gh
		eS = R
		gy = eF
		goto q
	}
	gv = cG
	jw = ja
	jx = qP
	jy = gh
	jz = eF
	jA = R
aj:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 2
	yg = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (gv - yg) >> 3
	eQ = gv
	gw = jw
	gx = jx
	eR = jy
	eS = jA
	gy = jz
q:
	*H(p.Add(a, base.MemoryEA(m, v(u(eQ)), 6, 2))) = h(gw)
	r3 = eQ + 8
	*I(p.Add(a, v(u(l1))+4)) = r3
	gz = gy + gx
	if u(t) < u(gz) {
		c8 = gz
		gD = eR
		gE = eS
		goto ak
	}
	BF = *J(p.Add(a, base.MemoryEA(m, v(u(n+2+eB)), 0, 8)))
	vs = -3523014627193847808
	jB = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(y+base.I32_wrap_i64(j(v(BF*vs)>>(uint(g4)%64)))<<(uint(jB)%32))), 0, 4))) = eB + jB
	r4 = gz + -2
	BG = *J(p.Add(a, base.MemoryEA(m, v(u(r4)), 0, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+base.I32_wrap_i64(j(v(BG*vs)>>(uint(g4)%64)))<<(uint(jB)%32))), 0, 4))) = r4 - n
	jC = gz
	jD = r3
	jE = eS
	jF = eR
	L = jC
	r5 = jD
	gA = jE
	eT = jF
c1:
	r6 = L - n
	eU = r6 - eT
	if 4294967292 < u(eU-d) {
		goto al
	}
	yh = base.B2i32(u(eU) < u(d))
	if u(eU) < u(d) {
		goto c2
	}
	r7 = n
c3:
	jG = r7 + eU
	yi = *I(p.Add(a, base.MemoryEA(m, v(u(jG)), 0, 4)))
	yj = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if yi != yj {
		goto al
	}
	r8 = 4
	ao = L + r8
	eV = jG + r8
	if u(eU) < u(d) {
		goto c4
	}
	jH = c
c5:
	r9 = ao + (jH - eV)
	if u(r9) < u(c) {
		goto c6
	}
	gB = c
c7:
	sa = gB + -3
	if u(sa) <= u(ao) {
		eW = eV
		c2 = ao
		goto am
	}
	sb = *I(p.Add(a, base.MemoryEA(m, v(u(eV)), 0, 4)))
	sc = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if sb != sc {
		goto c8
	}
	vg = 8
	c1 = 0
c9:
	sd = L + vg + c1
	if u(sa) <= u(sd) {
		goto da
	}
	se = c1 + 4
	sf = *I(p.Add(a, base.MemoryEA(m, v(u(jG+vg+c1)), 0, 4)))
	sg = *I(p.Add(a, base.MemoryEA(m, v(u(sd)), 0, 4)))
	if sf == sg {
		c1 = se
		goto c9
	}
	a0 = i(u(base.I32_ctz(sg^sf))>>3) + se
an:
	if eV+a0 != jH {
		jL = a0
		goto db
	}
	gC = ao + a0
	sk = c + -3
	if u(gC) < u(sk) {
		goto dc
	}
	eX = e
	c5 = gC
dd:
	if u(c+-1) <= u(c5) {
		jJ = eX
		c6 = c5
		goto ao
	}
	yo = i(*H(p.Add(a, base.MemoryEA(m, v(u(eX)), 0, 2))))
	yp = i(*H(p.Add(a, base.MemoryEA(m, v(u(c5)), 0, 2))))
	if yo != yp {
		jJ = eX
		c6 = c5
		goto ao
	}
	su = 2
	jJ = eX + su
	c6 = c5 + su
ao:
	if u(c) <= u(c6) {
		sv = c6
		goto de
	}
	yq = i(*B(p.Add(a, base.MemoryEA(m, v(u(jJ)), 0, 1))))
	yr = i(*B(p.Add(a, base.MemoryEA(m, v(u(c6)), 0, 1))))
	sv = c6 + base.B2i32(yq == yr)
de:
	jK = sv - gC
ap:
	jL = jK + a0
db:
	if u(D) < u(L) {
		c7 = r5
		goto df
	}
	BH = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	sw = *I(p.Add(a, v(u(l1))+12))
	sx = 8
	BI = *J(p.Add(a, base.MemoryEA(m, v(u(L+sx)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(sw+sx)), 0, 8))) = BI
	*J(p.Add(a, base.MemoryEA(m, v(u(sw)), 0, 8))) = BH
	ys = *I(p.Add(a, v(u(l1))+4))
	c7 = ys
df:
	sy = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c7)), 0, 4))) = sy
	yt = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c7)), 4, 2))) = h(yt)
	sz = jL + sy
	if u(sz) < 65536 {
		goto dg
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 2
	yu = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (c7 - yu) >> 3
dg:
	*H(p.Add(a, base.MemoryEA(m, v(u(c7)), 6, 2))) = h(sz)
	sA = c7 + 8
	*I(p.Add(a, v(u(l1))+4)) = sA
	BJ = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+base.I32_wrap_i64(j(v(BJ*-3523014627193847808)>>(uint(g4)%64)))<<2)), 0, 4))) = r6
	jM = L + jL + 4
	if u(jM) <= u(t) {
		jC = jM
		jD = sA
		jE = eT
		jF = gA
		L = jC
		r5 = jD
		gA = jE
		eT = jF
		goto c1
	}
	c8 = jM
	gD = gA
	gE = eT
ak:
	sB = c8 + z
	if u(sB) <= u(t) {
		gg = c8
		k = c8
		gh = gD
		R = gE
		p7 = sB
		goto cK
	}
	fl = c8
	dO = l2
	fm = c
	fn = gD
	fo = gE
	goto b
bC:
	if fr == 0 {
		goto aq
	}
	if 29 < u(F) {
		goto aq
	}
	nu = 0
dh:
	nv = nu + 64
	if u(nv) < u(i(4)<<(uint(F)%32)) {
		nu = nv
		goto dh
	}
aq:
	nw = l3 + z
	if u(t) < u(nw) {
		av = l2
		aw = l3
		ax = c
		ay = U
		az = V
		goto a
	}
	h0 = -1
	nx = c + -3
	C = c + -32
	vj = base.I64_extend_i32_u(56 - F)
	g3 = base.I64_extend_i32_u(64 - fs)
	fS = l3 + base.B2i32(fp == T)
	g = l3
	fT = U
	Q = V
	ny = nw
di:
	Aa = *J(p.Add(a, base.MemoryEA(m, v(u(fS)), 0, 8)))
	vk = Aa * -3523014627193167104
	nz = base.I32_wrap_i64(j(v(vk) >> (uint(vj) % 64)))
	nA = *I(p.Add(a, base.MemoryEA(m, v(u(W+i(u(nz)>>6)&67108860)), 0, 4)))
	h1 = fS
	h2 = fS + 256
	h3 = z
	h4 = ny
	h5 = nA
	h6 = nA ^ nz
	kG = vk
	q = h1
	fU = h2
	nB = h3
	bP = h4
	nC = h5
	nD = h6
	vl = kG
dj:
	nE = y + base.I32_wrap_i64(j(v(vl)>>(uint(g3)%64)))<<2
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(nE)), 0, 4)))
	ee = q - n
	*I(p.Add(a, u(nE))) = ee
	Ab = *J(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 8)))
	bQ = ee - Q + 1
	if 4294967292 < u(bQ-d) {
		goto ar
	}
	wB = base.B2i32(u(bQ) < u(d))
	if u(bQ) < u(d) {
		goto dk
	}
	fV = n + bQ
dl:
	wC = *I(p.Add(a, base.MemoryEA(m, v(u(fV)), 0, 4)))
	wD = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 4)))
	if wC != wD {
		goto ar
	}
	ae = q + 5
	ef = fV + 4
	if u(bQ) < u(d) {
		goto dm
	}
	h7 = c
dn:
	nF = ae + (h7 - ef)
	if u(nF) < u(c) {
		goto do
	}
	fW = c
dp:
	nG = fW + -3
	if u(nG) <= u(ae) {
		eg = ef
		bS = ae
		goto as
	}
	nH = *I(p.Add(a, base.MemoryEA(m, v(u(ef)), 0, 4)))
	nI = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if nH != nI {
		goto dq
	}
	bR = 0
dr:
	nJ = q + 9 + bR
	if u(nG) <= u(nJ) {
		goto ds
	}
	nK = bR + 4
	nL = *I(p.Add(a, base.MemoryEA(m, v(u(fV+8+bR)), 0, 4)))
	nM = *I(p.Add(a, base.MemoryEA(m, v(u(nJ)), 0, 4)))
	if nL == nM {
		bR = nK
		goto dr
	}
	aJ = i(u(base.I32_ctz(nM^nL))>>3) + nK
at:
	if ef+aJ != h7 {
		ib = aJ
		goto dt
	}
	fX = ae + aJ
	nQ = c + -3
	if u(fX) < u(nQ) {
		goto du
	}
	eh = e
	bV = fX
dv:
	if u(c+-1) <= u(bV) {
		h9 = eh
		bW = bV
		goto au
	}
	wI = i(*H(p.Add(a, base.MemoryEA(m, v(u(eh)), 0, 2))))
	wJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 2))))
	if wI != wJ {
		h9 = eh
		bW = bV
		goto au
	}
	n0 = 2
	h9 = eh + n0
	bW = bV + n0
au:
	if u(c) <= u(bW) {
		n1 = bW
		goto dw
	}
	wK = i(*B(p.Add(a, base.MemoryEA(m, v(u(h9)), 0, 1))))
	wL = i(*B(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 1))))
	n1 = bW + base.B2i32(wK == wL)
dw:
	ia = n1 - fX
av:
	ib = ia + aJ
dt:
	ei = q + 1
	aK = ei - g
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(C) < u(ei) {
		goto dx
	}
	Ac = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	n2 = 8
	Ad = *J(p.Add(a, base.MemoryEA(m, v(u(g+n2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aL+n2)), 0, 8))) = Ad
	*J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8))) = Ac
	ej = *I(p.Add(a, v(u(l1))+12))
	if 16 < u(aK) {
		goto dy
	}
	*I(p.Add(a, v(u(l1))+12)) = ej + aK
	wM = *I(p.Add(a, v(u(l1))+4))
	b1 = wM
aw:
	og = ib + 4
	oh = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 4))) = oh
	*H(p.Add(a, base.MemoryEA(m, v(u(b1)), 4, 2))) = h(aK)
	ih = ib + oh
	if u(ih) <= 65535 {
		et = b1
		f7 = ih
		f8 = og
		eu = fT
		ev = Q
		f9 = ei
		goto r
	}
	f6 = b1
	iD = ih
	iE = og
	iF = fT
	iG = ei
	iH = Q
ax:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 2
	xj = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (f6 - xj) >> 3
	et = f6
	f7 = iD
	f8 = iE
	eu = iF
	ev = iH
	f9 = iG
r:
	*H(p.Add(a, base.MemoryEA(m, v(u(et)), 6, 2))) = h(f7)
	pu = et + 8
	*I(p.Add(a, v(u(l1))+4)) = pu
	ga = f9 + f8
	if u(t) < u(ga) {
		ct = ga
		ge = eu
		gf = ev
		goto ay
	}
	AS = *J(p.Add(a, base.MemoryEA(m, v(u(n+2+ee)), 0, 8)))
	vn = -3523014627193167104
	iI = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(y+base.I32_wrap_i64(j(v(AS*vn)>>(uint(g3)%64)))<<(uint(iI)%32))), 0, 4))) = ee + iI
	pv = ga + -2
	AT = *J(p.Add(a, base.MemoryEA(m, v(u(pv)), 0, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+base.I32_wrap_i64(j(v(AT*vn)>>(uint(g3)%64)))<<(uint(iI)%32))), 0, 4))) = pv - n
	iJ = ga
	iK = pu
	iL = ev
	iM = eu
	K = iJ
	pw = iK
	gb = iL
	ew = iM
dz:
	px = K - n
	ex = px - ew
	if 4294967292 < u(ex-d) {
		goto az
	}
	xk = base.B2i32(u(ex) < u(d))
	if u(ex) < u(d) {
		goto dA
	}
	py = n
dB:
	iN = py + ex
	xl = *I(p.Add(a, base.MemoryEA(m, v(u(iN)), 0, 4)))
	xm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if xl != xm {
		goto az
	}
	pz = 4
	ai = K + pz
	ey = iN + pz
	if u(ex) < u(d) {
		goto dC
	}
	iO = c
dD:
	pA = ai + (iO - ey)
	if u(pA) < u(c) {
		goto dE
	}
	gc = c
dF:
	pB = gc + -3
	if u(pB) <= u(ai) {
		ez = ey
		cn = ai
		goto aA
	}
	pC = *I(p.Add(a, base.MemoryEA(m, v(u(ey)), 0, 4)))
	pD = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if pC != pD {
		goto dG
	}
	ve = 8
	cm = 0
dH:
	pE = K + ve + cm
	if u(pB) <= u(pE) {
		goto dI
	}
	pF = cm + 4
	pG = *I(p.Add(a, base.MemoryEA(m, v(u(iN+ve+cm)), 0, 4)))
	pH = *I(p.Add(a, base.MemoryEA(m, v(u(pE)), 0, 4)))
	if pG == pH {
		cm = pF
		goto dH
	}
	aR = i(u(base.I32_ctz(pH^pG))>>3) + pF
aB:
	if ey+aR != iO {
		iS = aR
		goto dJ
	}
	gd = ai + aR
	pL = c + -3
	if u(gd) < u(pL) {
		goto dK
	}
	eA = e
	cq = gd
dL:
	if u(c+-1) <= u(cq) {
		iQ = eA
		cr = cq
		goto aC
	}
	xr = i(*H(p.Add(a, base.MemoryEA(m, v(u(eA)), 0, 2))))
	xs = i(*H(p.Add(a, base.MemoryEA(m, v(u(cq)), 0, 2))))
	if xr != xs {
		iQ = eA
		cr = cq
		goto aC
	}
	pV = 2
	iQ = eA + pV
	cr = cq + pV
aC:
	if u(c) <= u(cr) {
		pW = cr
		goto dM
	}
	xt = i(*B(p.Add(a, base.MemoryEA(m, v(u(iQ)), 0, 1))))
	xu = i(*B(p.Add(a, base.MemoryEA(m, v(u(cr)), 0, 1))))
	pW = cr + base.B2i32(xt == xu)
dM:
	iR = pW - gd
aD:
	iS = iR + aR
dJ:
	if u(C) < u(K) {
		cs = pw
		goto dN
	}
	AU = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	pX = *I(p.Add(a, v(u(l1))+12))
	pY = 8
	AV = *J(p.Add(a, base.MemoryEA(m, v(u(K+pY)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(pX+pY)), 0, 8))) = AV
	*J(p.Add(a, base.MemoryEA(m, v(u(pX)), 0, 8))) = AU
	xv = *I(p.Add(a, v(u(l1))+4))
	cs = xv
dN:
	pZ = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(cs)), 0, 4))) = pZ
	xw = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(cs)), 4, 2))) = h(xw)
	p0 = iS + pZ
	if u(p0) < 65536 {
		goto dO
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 2
	xx = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (cs - xx) >> 3
dO:
	*H(p.Add(a, base.MemoryEA(m, v(u(cs)), 6, 2))) = h(p0)
	p1 = cs + 8
	*I(p.Add(a, v(u(l1))+4)) = p1
	AW = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+base.I32_wrap_i64(j(v(AW*-3523014627193167104)>>(uint(g3)%64)))<<2)), 0, 4))) = px
	iT = K + iS + 4
	if u(iT) <= u(t) {
		iJ = iT
		iK = p1
		iL = ew
		iM = gb
		K = iJ
		pw = iK
		gb = iL
		ew = iM
		goto dz
	}
	ct = iT
	ge = gb
	gf = ew
ay:
	p2 = ct + z
	if u(p2) <= u(t) {
		fS = ct
		g = ct
		fT = ge
		Q = gf
		ny = p2
		goto di
	}
	fl = ct
	dO = l2
	fm = c
	fn = ge
	fo = gf
	goto b
s:
	mE = hB + 4
	if u(o) <= u(f) {
		goto aE
	}
	if u(X) <= u(d) {
		goto aE
	}
	hC = mE
	bB = o + -1
	fH = n + g6 + X
dP:
	wd = i(*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 1))))
	we = i(*B(p.Add(a, base.MemoryEA(m, v(u(fH)), 0, 1))))
	if wd != we {
		goto dQ
	}
	mF = hC + 1
	if u(bB) <= u(f) {
		goto dR
	}
	if u(e) < u(fH) {
		hC = mF
		bB = bB + -1
		fH = fH + -1
		goto dP
	}
dR:
	d4 = mF
	ab = bB + 0
aF:
	hD = o - hz
	aG = ab - f
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(A) < u(ab) {
		goto dS
	}
	zU = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	mG = 8
	zV = *J(p.Add(a, base.MemoryEA(m, v(u(f+mG)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aH+mG)), 0, 8))) = zV
	*J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8))) = zU
	d5 = *I(p.Add(a, v(u(l1))+12))
	if 16 < u(aG) {
		goto dT
	}
	*I(p.Add(a, v(u(l1))+12)) = d5 + aG
	wf = *I(p.Add(a, v(u(l1))+4))
	bG = wf
aG:
	*I(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 4))) = hD + 3
	*H(p.Add(a, base.MemoryEA(m, v(u(bG)), 4, 2))) = h(aG)
	hI = d4 + -3
	if u(hI) <= 65535 {
		d6 = bG
		fJ = hI
		fK = d4
		d7 = P
		d8 = hD
		fL = ab
		goto o
	}
	fI = bG
	hJ = hI
	hK = d4
	hL = P
	hM = ab
	hN = hD
	goto H
dU:
	hB = i(u(base.I32_ctz(mq^mp)) >> 3)
	goto s
B:
	if kW&255 == 0 {
		goto dV
	}
	vQ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	fF = vQ
t:
	hz = n + X
	v6 = base.B2i32(u(X) < u(d))
	if u(X) < u(d) {
		goto dW
	}
	mm = hz
dX:
	v7 = *I(p.Add(a, base.MemoryEA(m, v(u(mm)), 0, 4)))
	if fF != v7 {
		goto aH
	}
	if u(X) < u(d) {
		goto aH
	}
	mn = 4
	mo = hz + mn
	fG = o + mn
	if u(fG) < u(kO) {
		goto dY
	}
	d3 = mo
	bz = fG
dZ:
	if u(c+g6) <= u(bz) {
		hA = d3
		bA = bz
		goto aI
	}
	v8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(d3)), 0, 2))))
	v9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 2))))
	if v8 != v9 {
		hA = d3
		bA = bz
		goto aI
	}
	mw = 2
	hA = d3 + mw
	bA = bz + mw
aI:
	if u(c) <= u(bA) {
		mx = bA
		goto d0
	}
	wa = i(*B(p.Add(a, base.MemoryEA(m, v(u(hA)), 0, 1))))
	wb = i(*B(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 1))))
	mx = bA + base.B2i32(wa == wb)
d0:
	hB = mx - fG
	goto s
bG:
	fx = w + (bb - O)
	goto bH
bI:
	he = x
	goto bJ
bM:
	aA = i(u(base.I32_ctz(k2^k1)) >> 3)
	goto D
C:
	if u(fy+-1) <= u(bd) {
		hf = dT
		be = bd
		goto aJ
	}
	vE = i(*H(p.Add(a, base.MemoryEA(m, v(u(dT)), 0, 2))))
	vF = i(*H(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 2))))
	if vE != vF {
		hf = dT
		be = bd
		goto aJ
	}
	k8 = 2
	hf = dT + k8
	be = bd + k8
aJ:
	if u(fy) <= u(be) {
		k9 = be
		goto d1
	}
	vG = i(*B(p.Add(a, base.MemoryEA(m, v(u(hf)), 0, 1))))
	vH = i(*B(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 1))))
	k9 = be + base.B2i32(vG == vH)
d1:
	aA = k9 - Y
	goto D
bK:
	fy = kZ
	goto bL
bO:
	k7 = 4
	dT = dS + bc + k7
	bd = Y + bc + k7
	goto C
d2:
	hh = i(u(base.I32_ctz(lc^lb)) >> 3)
	goto F
bQ:
	lb = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	lc = *I(p.Add(a, base.MemoryEA(m, v(u(fz)), 0, 4)))
	if lb != lc {
		goto d2
	}
	ld = 4
	le = Y + aA
	bf = 0
d3:
	lf = le + ld + bf
	if u(la) <= u(lf) {
		goto d4
	}
	lg = bf + 4
	lh = *I(p.Add(a, base.MemoryEA(m, v(u(e+ld+bf)), 0, 4)))
	li = *I(p.Add(a, base.MemoryEA(m, v(u(lf)), 0, 4)))
	if lh == li {
		bf = lg
		goto d3
	}
	hh = i(u(base.I32_ctz(li^lh))>>3) + lg
	goto F
d4:
	lj = 4
	dU = e + bf + lj
	bg = le + bf + lj
	goto bR
c:
	vO = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = vO + aB
	hm = *I(p.Add(a, v(u(l1))+4))
	if u(aB) < 65536 {
		bm = hm
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 1
	vP = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (hm - vP) >> 3
	bm = hm
	goto G
bT:
	if u(A) < u(f) {
		hj = f
		lx = aC
		goto d5
	}
	zA = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	lr = 8
	zB = *J(p.Add(a, base.MemoryEA(m, v(u(f+lr)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aC+lr)), 0, 8))) = zB
	*J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8))) = zA
	ls = A - f
	lt = aC + ls
	if ls < 17 {
		goto d6
	}
	bk = aC + 16
	bl = f + 32
d7:
	zC = *J(p.Add(a, base.MemoryEA(m, v(u(bl+-16)), 0, 8)))
	lu = 8
	zD = *J(p.Add(a, base.MemoryEA(m, v(u(bl+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bk+lu)), 0, 8))) = zD
	*J(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 8))) = zC
	zE = *J(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 8)))
	zF = *J(p.Add(a, base.MemoryEA(m, v(u(bl+lu)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bk+24)), 0, 8))) = zF
	*J(p.Add(a, base.MemoryEA(m, v(u(bk+16)), 0, 8))) = zE
	lv = 32
	lw = bk + lv
	if u(lw) < u(lt) {
		bk = lw
		bl = bl + lv
		goto d7
	}
d6:
	hj = A
	lx = lt
d5:
	if u(dV) <= u(hj) {
		goto c
	}
	ly = hj + -1
	hk = lx
d8:
	lz = 1
	hl = ly + lz
	vN = i(*B(p.Add(a, base.MemoryEA(m, v(u(hl)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(hk)), 0, 1))) = b(vN)
	if hl != o {
		ly = hl
		hk = hk + lz
		goto d8
	}
	goto c
bU:
	zu = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	ln = 24
	zv = *J(p.Add(a, base.MemoryEA(m, v(u(f+ln)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(dW+ln)), 0, 8))) = zv
	*J(p.Add(a, base.MemoryEA(m, v(u(dW)), 16, 8))) = zu
	if aB < 33 {
		goto c
	}
	bi = dW + 32
	bj = f + 48
d9:
	zw = *J(p.Add(a, base.MemoryEA(m, v(u(bj+-16)), 0, 8)))
	lo = 8
	zx = *J(p.Add(a, base.MemoryEA(m, v(u(bj+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bi+lo)), 0, 8))) = zx
	*J(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 8))) = zw
	zy = *J(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 8)))
	zz = *J(p.Add(a, base.MemoryEA(m, v(u(bj+lo)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bi+24)), 0, 8))) = zz
	*J(p.Add(a, base.MemoryEA(m, v(u(bi+16)), 0, 8))) = zy
	lp = 32
	lq = bi + lp
	if u(lq) < u(dW+aB) {
		bi = lq
		bj = bj + lp
		goto d9
	}
	goto c
dV:
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	fB = i(u(kV) >> 8)
	if u(fB) <= u(dQ) {
		fF = fA
		goto t
	}
	ho = w + fB
	vR = *I(p.Add(a, base.MemoryEA(m, v(u(ho)), 0, 4)))
	if vR != fA {
		fF = fA
		goto t
	}
	if u(d) < u(X) {
		fF = fA
		goto t
	}
	lC = 4
	Z = o + lC
	dX = ho + lC
	lD = Z + (x - dX)
	if u(lD) < u(c) {
		goto ea
	}
	fC = c
eb:
	lE = fC + -3
	if u(lE) <= u(Z) {
		dY = dX
		bo = Z
		goto aK
	}
	lF = *I(p.Add(a, base.MemoryEA(m, v(u(dX)), 0, 4)))
	lG = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if lF != lG {
		goto ec
	}
	vb = 8
	bn = 0
ed:
	lH = o + vb + bn
	if u(lE) <= u(lH) {
		goto ee
	}
	lI = bn + 4
	lJ = *I(p.Add(a, base.MemoryEA(m, v(u(ho+vb+bn)), 0, 4)))
	lK = *I(p.Add(a, base.MemoryEA(m, v(u(lH)), 0, 4)))
	if lJ == lK {
		bn = lI
		goto ed
	}
	aD = i(u(base.I32_ctz(lK^lJ))>>3) + lI
aL:
	if dX+aD != x {
		l5 = aD
		goto ef
	}
	fD = Z + aD
	lO = c + -3
	if u(fD) < u(lO) {
		goto eg
	}
	dZ = e
	br = fD
eh:
	if u(c+-1) <= u(br) {
		hq = dZ
		bs = br
		goto aM
	}
	vW = i(*H(p.Add(a, base.MemoryEA(m, v(u(dZ)), 0, 2))))
	vX = i(*H(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 2))))
	if vW != vX {
		hq = dZ
		bs = br
		goto aM
	}
	lY = 2
	hq = dZ + lY
	bs = br + lY
aM:
	if u(c) <= u(bs) {
		lZ = bs
		goto ei
	}
	vY = i(*B(p.Add(a, base.MemoryEA(m, v(u(hq)), 0, 1))))
	vZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 1))))
	lZ = bs + base.B2i32(vY == vZ)
ei:
	hr = lZ - fD
aN:
	l5 = hr + aD
ef:
	l6 = l5 + 4
	hs = dR - (fB + O)
	if u(f) < u(o) {
		goto ej
	}
	d0 = l6
	aa = o
aO:
	aE = aa - f
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(A) < u(aa) {
		goto ek
	}
	zG = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	l8 = 8
	zH = *J(p.Add(a, base.MemoryEA(m, v(u(f+l8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aF+l8)), 0, 8))) = zH
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = zG
	d1 = *I(p.Add(a, v(u(l1))+12))
	if 16 < u(aE) {
		goto el
	}
	*I(p.Add(a, v(u(l1))+12)) = d1 + aE
	v2 = *I(p.Add(a, v(u(l1))+4))
	by = v2
aP:
	*I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4))) = hs + 3
	*H(p.Add(a, base.MemoryEA(m, v(u(by)), 4, 2))) = h(aE)
	hy = d0 + -3
	if 65535 < u(hy) {
		fI = by
		hJ = hy
		hK = d0
		hL = P
		hM = aa
		hN = hs
		goto H
	}
	d6 = by
	fJ = hy
	fK = d0
	d7 = P
	d8 = hs
	fL = aa
	goto o
ec:
	aD = i(u(base.I32_ctz(lG^lF)) >> 3)
	goto aL
aK:
	if u(fC+-1) <= u(bo) {
		hp = dY
		bp = bo
		goto aQ
	}
	vS = i(*H(p.Add(a, base.MemoryEA(m, v(u(dY)), 0, 2))))
	vT = i(*H(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 2))))
	if vS != vT {
		hp = dY
		bp = bo
		goto aQ
	}
	lM = 2
	hp = dY + lM
	bp = bo + lM
aQ:
	if u(fC) <= u(bp) {
		lN = bp
		goto em
	}
	vU = i(*B(p.Add(a, base.MemoryEA(m, v(u(hp)), 0, 1))))
	vV = i(*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 1))))
	lN = bp + base.B2i32(vU == vV)
em:
	aD = lN - Z
	goto aL
ea:
	fC = lD
	goto eb
ee:
	lL = 4
	dY = dX + bn + lL
	bo = Z + bn + lL
	goto aK
en:
	hr = i(u(base.I32_ctz(lQ^lP)) >> 3)
	goto aN
eg:
	lP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	lQ = *I(p.Add(a, base.MemoryEA(m, v(u(fD)), 0, 4)))
	if lP != lQ {
		goto en
	}
	lR = 4
	lS = Z + aD
	bq = 0
eo:
	lT = lS + lR + bq
	if u(lO) <= u(lT) {
		goto ep
	}
	lU = bq + 4
	lV = *I(p.Add(a, base.MemoryEA(m, v(u(e+lR+bq)), 0, 4)))
	lW = *I(p.Add(a, base.MemoryEA(m, v(u(lT)), 0, 4)))
	if lV == lW {
		bq = lU
		goto eo
	}
	hr = i(u(base.I32_ctz(lW^lV))>>3) + lU
	goto aN
ep:
	lX = 4
	dZ = e + bq + lX
	br = lS + bq + lX
	goto eh
ej:
	bt = o + -1
	ht = l6
	fE = w + g6 + fB
eq:
	v0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 1))))
	v1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(fE)), 0, 1))))
	if v0 != v1 {
		goto er
	}
	l7 = ht + 1
	if u(bt) <= u(f) {
		goto es
	}
	if u(T) < u(fE) {
		bt = bt + -1
		ht = l7
		fE = fE + -1
		goto eq
	}
es:
	d0 = l7
	aa = bt + 0
	goto aO
er:
	d0 = ht
	aa = bt + 1
	goto aO
d:
	v4 = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = v4 + aE
	hx = *I(p.Add(a, v(u(l1))+4))
	if u(aE) < 65536 {
		by = hx
		goto aP
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 1
	v5 = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (hx - v5) >> 3
	by = hx
	goto aP
ek:
	if u(A) < u(f) {
		mj = aF
		hu = f
		goto et
	}
	zO = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	md = 8
	zP = *J(p.Add(a, base.MemoryEA(m, v(u(f+md)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aF+md)), 0, 8))) = zP
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = zO
	me = A - f
	mf = aF + me
	if me < 17 {
		goto eu
	}
	bw = aF + 16
	bx = f + 32
ev:
	zQ = *J(p.Add(a, base.MemoryEA(m, v(u(bx+-16)), 0, 8)))
	mg = 8
	zR = *J(p.Add(a, base.MemoryEA(m, v(u(bx+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bw+mg)), 0, 8))) = zR
	*J(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 8))) = zQ
	zS = *J(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 8)))
	zT = *J(p.Add(a, base.MemoryEA(m, v(u(bx+mg)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bw+24)), 0, 8))) = zT
	*J(p.Add(a, base.MemoryEA(m, v(u(bw+16)), 0, 8))) = zS
	mh = 32
	mi = bw + mh
	if u(mi) < u(mf) {
		bw = mi
		bx = bx + mh
		goto ev
	}
eu:
	mj = mf
	hu = A
et:
	if u(aa) <= u(hu) {
		goto d
	}
	hv = mj
	hw = hu
ew:
	v3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(hw)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(hv)), 0, 1))) = b(v3)
	mk = 1
	ml = hw + mk
	if ml != aa {
		hv = hv + mk
		hw = ml
		goto ew
	}
	goto d
el:
	zI = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	l9 = 24
	zJ = *J(p.Add(a, base.MemoryEA(m, v(u(f+l9)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d1+l9)), 0, 8))) = zJ
	*J(p.Add(a, base.MemoryEA(m, v(u(d1)), 16, 8))) = zI
	if aE < 33 {
		goto d
	}
	bu = d1 + 32
	bv = f + 48
ex:
	zK = *J(p.Add(a, base.MemoryEA(m, v(u(bv+-16)), 0, 8)))
	ma = 8
	zL = *J(p.Add(a, base.MemoryEA(m, v(u(bv+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bu+ma)), 0, 8))) = zL
	*J(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 8))) = zK
	zM = *J(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 8)))
	zN = *J(p.Add(a, base.MemoryEA(m, v(u(bv+ma)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bu+24)), 0, 8))) = zN
	*J(p.Add(a, base.MemoryEA(m, v(u(bu+16)), 0, 8))) = zM
	mb = 32
	mc = bu + mb
	if u(mc) < u(d1+aE) {
		bu = mc
		bv = bv + mb
		goto ex
	}
	goto d
aH:
	wc = base.B2i32(u(fw) <= u(ba))
	my = kX + wc
	mz = ba + my
	if u(t) < u(mz) {
		av = l2
		aw = f
		ax = c
		ay = fv
		az = P
		goto a
	}
	if u(fw) <= u(ba) {
		goto ey
	}
	mA = 0
ez:
	mB = vA * -1640531535
	mC = i(u(mB) >> (uint(kP) % 32))
	mD = *I(p.Add(a, base.MemoryEA(m, v(u(W+i(u(mC)>>6)&67108860)), 0, 4)))
	g7 = ba
	g8 = fw + mA
	g9 = mB
	ha = mz
	hb = mD
	hc = mD ^ mC
	hd = my
	o = g7
	fw = g8
	kU = g9
	ba = ha
	kV = hb
	kW = hc
	kX = hd
	goto bF
dW:
	mm = 14727812
	goto dX
dY:
	mp = *I(p.Add(a, base.MemoryEA(m, v(u(mo)), 0, 4)))
	mq = *I(p.Add(a, base.MemoryEA(m, v(u(fG)), 0, 4)))
	if mp != mq {
		goto dU
	}
	d2 = 0
eA:
	mr = n + 8 + X + d2
	ms = o + 8 + d2
	if u(kO) <= u(ms) {
		goto eB
	}
	mt = d2 + 4
	mu = *I(p.Add(a, base.MemoryEA(m, v(u(mr)), 0, 4)))
	mv = *I(p.Add(a, base.MemoryEA(m, v(u(ms)), 0, 4)))
	if mu == mv {
		d2 = mt
		goto eA
	}
	hB = i(u(base.I32_ctz(mv^mu))>>3) + mt
	goto s
eB:
	d3 = mr
	bz = o + d2 + 8
	goto dZ
ey:
	mA = 256
	goto ez
aE:
	d4 = mE
	ab = o
	goto aF
dQ:
	d4 = hC
	ab = bB + 1
	goto aF
e:
	wh = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = wh + aG
	hH = *I(p.Add(a, v(u(l1))+4))
	if u(aG) < 65536 {
		bG = hH
		goto aG
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 1
	wi = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (hH - wi) >> 3
	bG = hH
	goto aG
dS:
	if u(A) < u(f) {
		mR = aH
		hE = f
		goto eC
	}
	z2 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	mL = 8
	z3 = *J(p.Add(a, base.MemoryEA(m, v(u(f+mL)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aH+mL)), 0, 8))) = z3
	*J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8))) = z2
	mM = A - f
	mN = aH + mM
	if mM < 17 {
		goto eD
	}
	bE = aH + 16
	bF = f + 32
eE:
	z4 = *J(p.Add(a, base.MemoryEA(m, v(u(bF+-16)), 0, 8)))
	mO = 8
	z5 = *J(p.Add(a, base.MemoryEA(m, v(u(bF+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bE+mO)), 0, 8))) = z5
	*J(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 8))) = z4
	z6 = *J(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 8)))
	z7 = *J(p.Add(a, base.MemoryEA(m, v(u(bF+mO)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bE+24)), 0, 8))) = z7
	*J(p.Add(a, base.MemoryEA(m, v(u(bE+16)), 0, 8))) = z6
	mP = 32
	mQ = bE + mP
	if u(mQ) < u(mN) {
		bE = mQ
		bF = bF + mP
		goto eE
	}
eD:
	mR = mN
	hE = A
eC:
	if u(ab) <= u(hE) {
		goto e
	}
	hF = mR
	hG = hE
eF:
	wg = i(*B(p.Add(a, base.MemoryEA(m, v(u(hG)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(hF)), 0, 1))) = b(wg)
	mS = 1
	mT = hG + mS
	if mT != ab {
		hF = hF + mS
		hG = mT
		goto eF
	}
	goto e
dT:
	zW = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	mH = 24
	zX = *J(p.Add(a, base.MemoryEA(m, v(u(f+mH)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d5+mH)), 0, 8))) = zX
	*J(p.Add(a, base.MemoryEA(m, v(u(d5)), 16, 8))) = zW
	if aG < 33 {
		goto e
	}
	bC = d5 + 32
	bD = f + 48
eG:
	zY = *J(p.Add(a, base.MemoryEA(m, v(u(bD+-16)), 0, 8)))
	mI = 8
	zZ = *J(p.Add(a, base.MemoryEA(m, v(u(bD+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bC+mI)), 0, 8))) = zZ
	*J(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 8))) = zY
	z0 = *J(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 8)))
	z1 = *J(p.Add(a, base.MemoryEA(m, v(u(bD+mI)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bC+24)), 0, 8))) = z1
	*J(p.Add(a, base.MemoryEA(m, v(u(bC+16)), 0, 8))) = z0
	mJ = 32
	mK = bC + mJ
	if u(mK) < u(d5+aG) {
		bC = mK
		bD = bD + mJ
		goto eG
	}
	goto e
J:
	bO = G
	fQ = d9
	fR = fN
	goto I
bW:
	mZ = w + fq
	goto bX
bY:
	hU = x
	goto bZ
b2:
	aI = i(u(base.I32_ctz(m4^m3)) >> 3)
	goto L
K:
	if u(fO+-1) <= u(bI) {
		hV = ec
		bJ = bI
		goto aR
	}
	wp = i(*H(p.Add(a, base.MemoryEA(m, v(u(ec)), 0, 2))))
	wq = i(*H(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 2))))
	if wp != wq {
		hV = ec
		bJ = bI
		goto aR
	}
	na = 2
	hV = ec + na
	bJ = bI + na
aR:
	if u(fO) <= u(bJ) {
		nb = bJ
		goto eH
	}
	wr = i(*B(p.Add(a, base.MemoryEA(m, v(u(hV)), 0, 1))))
	ws = i(*B(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 1))))
	nb = bJ + base.B2i32(wr == ws)
eH:
	aI = nb - ac
	goto L
b0:
	fO = m1
	goto b1
b4:
	m9 = 4
	ec = eb + bH + m9
	bI = ac + bH + m9
	goto K
eI:
	hX = i(u(base.I32_ctz(ne^nd)) >> 3)
	goto N
b6:
	nd = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ne = *I(p.Add(a, base.MemoryEA(m, v(u(fP)), 0, 4)))
	if nd != ne {
		goto eI
	}
	nf = 4
	ng = ac + aI
	bK = 0
eJ:
	nh = ng + nf + bK
	if u(nc) <= u(nh) {
		goto eK
	}
	ni = bK + 4
	nj = *I(p.Add(a, base.MemoryEA(m, v(u(e+nf+bK)), 0, 4)))
	nk = *I(p.Add(a, base.MemoryEA(m, v(u(nh)), 0, 4)))
	if nj == nk {
		bK = ni
		goto eJ
	}
	hX = i(u(base.I32_ctz(nk^nj))>>3) + ni
	goto N
eK:
	nl = 4
	ed = e + bK + nl
	bL = ng + bK + nl
	goto b7
u:
	pe = iv + 4
	if u(q) <= u(g) {
		goto aS
	}
	if u(ad) <= u(d) {
		goto aS
	}
	iw = pe
	cg = q + -1
	f5 = n + h0 + ad
eL:
	xd = i(*B(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 1))))
	xe = i(*B(p.Add(a, base.MemoryEA(m, v(u(f5)), 0, 1))))
	if xd != xe {
		goto eM
	}
	pf = iw + 1
	if u(cg) <= u(g) {
		goto eN
	}
	if u(e) < u(f5) {
		iw = pf
		cg = cg + -1
		f5 = f5 + -1
		goto eL
	}
eN:
	er = pf
	ah = cg + 0
aT:
	ix = q - it
	aP = ah - g
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(C) < u(ah) {
		goto eO
	}
	AE = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	pg = 8
	AF = *J(p.Add(a, base.MemoryEA(m, v(u(g+pg)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aQ+pg)), 0, 8))) = AF
	*J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8))) = AE
	es = *I(p.Add(a, v(u(l1))+12))
	if 16 < u(aP) {
		goto eP
	}
	*I(p.Add(a, v(u(l1))+12)) = es + aP
	xf = *I(p.Add(a, v(u(l1))+4))
	cl = xf
aU:
	*I(p.Add(a, base.MemoryEA(m, v(u(cl)), 0, 4))) = ix + 3
	*H(p.Add(a, base.MemoryEA(m, v(u(cl)), 4, 2))) = h(aP)
	iC = er + -3
	if u(iC) <= 65535 {
		et = cl
		f7 = iC
		f8 = er
		eu = Q
		ev = ix
		f9 = ah
		goto r
	}
	f6 = cl
	iD = iC
	iE = er
	iF = Q
	iG = ah
	iH = ix
	goto ax
eQ:
	iv = i(u(base.I32_ctz(o1^o0)) >> 3)
	goto u
ar:
	if nD&255 == 0 {
		goto eR
	}
	wQ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	f3 = wQ
v:
	it = n + ad
	w6 = base.B2i32(u(ad) < u(d))
	if u(ad) < u(d) {
		goto eS
	}
	oX = it
eT:
	w7 = *I(p.Add(a, base.MemoryEA(m, v(u(oX)), 0, 4)))
	if f3 != w7 {
		goto aV
	}
	if u(ad) < u(d) {
		goto aV
	}
	oY = 4
	oZ = it + oY
	f4 = q + oY
	if u(f4) < u(nx) {
		goto eU
	}
	eq = oZ
	ce = f4
eV:
	if u(c+h0) <= u(ce) {
		iu = eq
		cf = ce
		goto aW
	}
	w8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(eq)), 0, 2))))
	w9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 2))))
	if w8 != w9 {
		iu = eq
		cf = ce
		goto aW
	}
	o7 = 2
	iu = eq + o7
	cf = ce + o7
aW:
	if u(c) <= u(cf) {
		o8 = cf
		goto eW
	}
	xa = i(*B(p.Add(a, base.MemoryEA(m, v(u(iu)), 0, 1))))
	xb = i(*B(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 1))))
	o8 = cf + base.B2i32(xa == xb)
eW:
	iv = o8 - f4
	goto u
dk:
	fV = w + (bQ - O)
	goto dl
dm:
	h7 = x
	goto dn
dq:
	aJ = i(u(base.I32_ctz(nI^nH)) >> 3)
	goto at
as:
	if u(fW+-1) <= u(bS) {
		h8 = eg
		bT = bS
		goto aX
	}
	wE = i(*H(p.Add(a, base.MemoryEA(m, v(u(eg)), 0, 2))))
	wF = i(*H(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 2))))
	if wE != wF {
		h8 = eg
		bT = bS
		goto aX
	}
	nO = 2
	h8 = eg + nO
	bT = bS + nO
aX:
	if u(fW) <= u(bT) {
		nP = bT
		goto eX
	}
	wG = i(*B(p.Add(a, base.MemoryEA(m, v(u(h8)), 0, 1))))
	wH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 1))))
	nP = bT + base.B2i32(wG == wH)
eX:
	aJ = nP - ae
	goto at
do:
	fW = nF
	goto dp
ds:
	nN = 4
	eg = ef + bR + nN
	bS = ae + bR + nN
	goto as
eY:
	ia = i(u(base.I32_ctz(nS^nR)) >> 3)
	goto av
du:
	nR = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	nS = *I(p.Add(a, base.MemoryEA(m, v(u(fX)), 0, 4)))
	if nR != nS {
		goto eY
	}
	nT = 4
	nU = ae + aJ
	bU = 0
eZ:
	nV = nU + nT + bU
	if u(nQ) <= u(nV) {
		goto e0
	}
	nW = bU + 4
	nX = *I(p.Add(a, base.MemoryEA(m, v(u(e+nT+bU)), 0, 4)))
	nY = *I(p.Add(a, base.MemoryEA(m, v(u(nV)), 0, 4)))
	if nX == nY {
		bU = nW
		goto eZ
	}
	ia = i(u(base.I32_ctz(nY^nX))>>3) + nW
	goto av
e0:
	nZ = 4
	eh = e + bU + nZ
	bV = nU + bU + nZ
	goto dv
f:
	wO = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = wO + aK
	ig = *I(p.Add(a, v(u(l1))+4))
	if u(aK) < 65536 {
		b1 = ig
		goto aw
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 1
	wP = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (ig - wP) >> 3
	b1 = ig
	goto aw
dx:
	if u(C) < u(g) {
		ic = g
		od = aL
		goto e1
	}
	Ak = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	n7 = 8
	Al = *J(p.Add(a, base.MemoryEA(m, v(u(g+n7)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aL+n7)), 0, 8))) = Al
	*J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8))) = Ak
	n8 = C - g
	n9 = aL + n8
	if n8 < 17 {
		goto e2
	}
	bZ = aL + 16
	b0 = g + 32
e3:
	Am = *J(p.Add(a, base.MemoryEA(m, v(u(b0+-16)), 0, 8)))
	oa = 8
	An = *J(p.Add(a, base.MemoryEA(m, v(u(b0+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bZ+oa)), 0, 8))) = An
	*J(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 8))) = Am
	Ao = *J(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 8)))
	Ap = *J(p.Add(a, base.MemoryEA(m, v(u(b0+oa)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bZ+24)), 0, 8))) = Ap
	*J(p.Add(a, base.MemoryEA(m, v(u(bZ+16)), 0, 8))) = Ao
	ob = 32
	oc = bZ + ob
	if u(oc) < u(n9) {
		bZ = oc
		b0 = b0 + ob
		goto e3
	}
e2:
	ic = C
	od = n9
e1:
	if u(ei) <= u(ic) {
		goto f
	}
	oe = ic + -1
	id = od
e4:
	of = 1
	ie = oe + of
	wN = i(*B(p.Add(a, base.MemoryEA(m, v(u(ie)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(id)), 0, 1))) = b(wN)
	if ie != q {
		oe = ie
		id = id + of
		goto e4
	}
	goto f
dy:
	Ae = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	n3 = 24
	Af = *J(p.Add(a, base.MemoryEA(m, v(u(g+n3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ej+n3)), 0, 8))) = Af
	*J(p.Add(a, base.MemoryEA(m, v(u(ej)), 16, 8))) = Ae
	if aK < 33 {
		goto f
	}
	bX = ej + 32
	bY = g + 48
e5:
	Ag = *J(p.Add(a, base.MemoryEA(m, v(u(bY+-16)), 0, 8)))
	n4 = 8
	Ah = *J(p.Add(a, base.MemoryEA(m, v(u(bY+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bX+n4)), 0, 8))) = Ah
	*J(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 8))) = Ag
	Ai = *J(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 8)))
	Aj = *J(p.Add(a, base.MemoryEA(m, v(u(bY+n4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bX+24)), 0, 8))) = Aj
	*J(p.Add(a, base.MemoryEA(m, v(u(bX+16)), 0, 8))) = Ai
	n5 = 32
	n6 = bX + n5
	if u(n6) < u(ej+aK) {
		bX = n6
		bY = bY + n5
		goto e5
	}
	goto f
eR:
	fY = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	fZ = i(u(nC) >> 8)
	if u(fZ) <= u(dQ) {
		f3 = fY
		goto v
	}
	ii = w + fZ
	wR = *I(p.Add(a, base.MemoryEA(m, v(u(ii)), 0, 4)))
	if wR != fY {
		f3 = fY
		goto v
	}
	if u(d) < u(ad) {
		f3 = fY
		goto v
	}
	oi = 4
	af = q + oi
	ek = ii + oi
	oj = af + (x - ek)
	if u(oj) < u(c) {
		goto e6
	}
	f0 = c
e7:
	ok = f0 + -3
	if u(ok) <= u(af) {
		el = ek
		b3 = af
		goto aY
	}
	ol = *I(p.Add(a, base.MemoryEA(m, v(u(ek)), 0, 4)))
	om = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if ol != om {
		goto e8
	}
	vd = 8
	b2 = 0
e9:
	on = q + vd + b2
	if u(ok) <= u(on) {
		goto fa
	}
	oo = b2 + 4
	op = *I(p.Add(a, base.MemoryEA(m, v(u(ii+vd+b2)), 0, 4)))
	oq = *I(p.Add(a, base.MemoryEA(m, v(u(on)), 0, 4)))
	if op == oq {
		b2 = oo
		goto e9
	}
	aM = i(u(base.I32_ctz(oq^op))>>3) + oo
aZ:
	if ek+aM != x {
		oG = aM
		goto fb
	}
	f1 = af + aM
	ou = c + -3
	if u(f1) < u(ou) {
		goto fc
	}
	em = e
	b6 = f1
fd:
	if u(c+-1) <= u(b6) {
		ik = em
		b7 = b6
		goto a0
	}
	wW = i(*H(p.Add(a, base.MemoryEA(m, v(u(em)), 0, 2))))
	wX = i(*H(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 2))))
	if wW != wX {
		ik = em
		b7 = b6
		goto a0
	}
	oE = 2
	ik = em + oE
	b7 = b6 + oE
a0:
	if u(c) <= u(b7) {
		oF = b7
		goto fe
	}
	wY = i(*B(p.Add(a, base.MemoryEA(m, v(u(ik)), 0, 1))))
	wZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 1))))
	oF = b7 + base.B2i32(wY == wZ)
fe:
	il = oF - f1
a1:
	oG = il + aM
fb:
	oH = oG + 4
	im = ee - (fZ + O)
	if u(g) < u(q) {
		goto ff
	}
	en = oH
	ag = q
a2:
	aN = ag - g
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(C) < u(ag) {
		goto fg
	}
	Aq = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	oJ = 8
	Ar = *J(p.Add(a, base.MemoryEA(m, v(u(g+oJ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aO+oJ)), 0, 8))) = Ar
	*J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8))) = Aq
	eo = *I(p.Add(a, v(u(l1))+12))
	if 16 < u(aN) {
		goto fh
	}
	*I(p.Add(a, v(u(l1))+12)) = eo + aN
	w2 = *I(p.Add(a, v(u(l1))+4))
	cd = w2
a3:
	*I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4))) = im + 3
	*H(p.Add(a, base.MemoryEA(m, v(u(cd)), 4, 2))) = h(aN)
	is = en + -3
	if 65535 < u(is) {
		f6 = cd
		iD = is
		iE = en
		iF = Q
		iG = ag
		iH = im
		goto ax
	}
	et = cd
	f7 = is
	f8 = en
	eu = Q
	ev = im
	f9 = ag
	goto r
e8:
	aM = i(u(base.I32_ctz(om^ol)) >> 3)
	goto aZ
aY:
	if u(f0+-1) <= u(b3) {
		ij = el
		b4 = b3
		goto a4
	}
	wS = i(*H(p.Add(a, base.MemoryEA(m, v(u(el)), 0, 2))))
	wT = i(*H(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 2))))
	if wS != wT {
		ij = el
		b4 = b3
		goto a4
	}
	os = 2
	ij = el + os
	b4 = b3 + os
a4:
	if u(f0) <= u(b4) {
		ot = b4
		goto fi
	}
	wU = i(*B(p.Add(a, base.MemoryEA(m, v(u(ij)), 0, 1))))
	wV = i(*B(p.Add(a, base.MemoryEA(m, v(u(b4)), 0, 1))))
	ot = b4 + base.B2i32(wU == wV)
fi:
	aM = ot - af
	goto aZ
e6:
	f0 = oj
	goto e7
fa:
	or = 4
	el = ek + b2 + or
	b3 = af + b2 + or
	goto aY
fj:
	il = i(u(base.I32_ctz(ow^ov)) >> 3)
	goto a1
fc:
	ov = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ow = *I(p.Add(a, base.MemoryEA(m, v(u(f1)), 0, 4)))
	if ov != ow {
		goto fj
	}
	ox = 4
	oy = af + aM
	b5 = 0
fk:
	oz = oy + ox + b5
	if u(ou) <= u(oz) {
		goto fl
	}
	oA = b5 + 4
	oB = *I(p.Add(a, base.MemoryEA(m, v(u(e+ox+b5)), 0, 4)))
	oC = *I(p.Add(a, base.MemoryEA(m, v(u(oz)), 0, 4)))
	if oB == oC {
		b5 = oA
		goto fk
	}
	il = i(u(base.I32_ctz(oC^oB))>>3) + oA
	goto a1
fl:
	oD = 4
	em = e + b5 + oD
	b6 = oy + b5 + oD
	goto fd
ff:
	b8 = q + -1
	in = oH
	f2 = w + h0 + fZ
fm:
	w0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 1))))
	w1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f2)), 0, 1))))
	if w0 != w1 {
		goto fn
	}
	oI = in + 1
	if u(b8) <= u(g) {
		goto fo
	}
	if u(T) < u(f2) {
		b8 = b8 + -1
		in = oI
		f2 = f2 + -1
		goto fm
	}
fo:
	en = oI
	ag = b8 + 0
	goto a2
fn:
	en = in
	ag = b8 + 1
	goto a2
g:
	w4 = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = w4 + aN
	ir = *I(p.Add(a, v(u(l1))+4))
	if u(aN) < 65536 {
		cd = ir
		goto a3
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 1
	w5 = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (ir - w5) >> 3
	cd = ir
	goto a3
fg:
	if u(C) < u(g) {
		oU = aO
		io = g
		goto fp
	}
	Ay = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	oO = 8
	Az = *J(p.Add(a, base.MemoryEA(m, v(u(g+oO)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aO+oO)), 0, 8))) = Az
	*J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8))) = Ay
	oP = C - g
	oQ = aO + oP
	if oP < 17 {
		goto fq
	}
	cb = aO + 16
	cc = g + 32
fr:
	AA = *J(p.Add(a, base.MemoryEA(m, v(u(cc+-16)), 0, 8)))
	oR = 8
	AB = *J(p.Add(a, base.MemoryEA(m, v(u(cc+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cb+oR)), 0, 8))) = AB
	*J(p.Add(a, base.MemoryEA(m, v(u(cb)), 0, 8))) = AA
	AC = *J(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 8)))
	AD = *J(p.Add(a, base.MemoryEA(m, v(u(cc+oR)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cb+24)), 0, 8))) = AD
	*J(p.Add(a, base.MemoryEA(m, v(u(cb+16)), 0, 8))) = AC
	oS = 32
	oT = cb + oS
	if u(oT) < u(oQ) {
		cb = oT
		cc = cc + oS
		goto fr
	}
fq:
	oU = oQ
	io = C
fp:
	if u(ag) <= u(io) {
		goto g
	}
	ip = oU
	iq = io
fs:
	w3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(iq)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ip)), 0, 1))) = b(w3)
	oV = 1
	oW = iq + oV
	if oW != ag {
		ip = ip + oV
		iq = oW
		goto fs
	}
	goto g
fh:
	As = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	oK = 24
	At = *J(p.Add(a, base.MemoryEA(m, v(u(g+oK)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(eo+oK)), 0, 8))) = At
	*J(p.Add(a, base.MemoryEA(m, v(u(eo)), 16, 8))) = As
	if aN < 33 {
		goto g
	}
	b9 = eo + 32
	ca = g + 48
ft:
	Au = *J(p.Add(a, base.MemoryEA(m, v(u(ca+-16)), 0, 8)))
	oL = 8
	Av = *J(p.Add(a, base.MemoryEA(m, v(u(ca+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b9+oL)), 0, 8))) = Av
	*J(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 8))) = Au
	Aw = *J(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 8)))
	Ax = *J(p.Add(a, base.MemoryEA(m, v(u(ca+oL)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b9+24)), 0, 8))) = Ax
	*J(p.Add(a, base.MemoryEA(m, v(u(b9+16)), 0, 8))) = Aw
	oM = 32
	oN = b9 + oM
	if u(oN) < u(eo+aN) {
		b9 = oN
		ca = ca + oM
		goto ft
	}
	goto g
aV:
	xc = base.B2i32(u(fU) <= u(bP))
	o9 = nB + xc
	pa = bP + o9
	if u(t) < u(pa) {
		av = l2
		aw = g
		ax = c
		ay = fT
		az = Q
		goto a
	}
	if u(fU) <= u(bP) {
		goto fu
	}
	pb = 0
fv:
	vm = Ab * -3523014627193167104
	pc = base.I32_wrap_i64(j(v(vm) >> (uint(vj) % 64)))
	pd = *I(p.Add(a, base.MemoryEA(m, v(u(W+i(u(pc)>>6)&67108860)), 0, 4)))
	h1 = bP
	h2 = fU + pb
	h3 = o9
	h4 = pa
	h5 = pd
	h6 = pd ^ pc
	kG = vm
	q = h1
	fU = h2
	nB = h3
	bP = h4
	nC = h5
	nD = h6
	vl = kG
	goto dj
eS:
	oX = 14727812
	goto eT
eU:
	o0 = *I(p.Add(a, base.MemoryEA(m, v(u(oZ)), 0, 4)))
	o1 = *I(p.Add(a, base.MemoryEA(m, v(u(f4)), 0, 4)))
	if o0 != o1 {
		goto eQ
	}
	ep = 0
fw:
	o2 = n + 8 + ad + ep
	o3 = q + 8 + ep
	if u(nx) <= u(o3) {
		goto fx
	}
	o4 = ep + 4
	o5 = *I(p.Add(a, base.MemoryEA(m, v(u(o2)), 0, 4)))
	o6 = *I(p.Add(a, base.MemoryEA(m, v(u(o3)), 0, 4)))
	if o5 == o6 {
		ep = o4
		goto fw
	}
	iv = i(u(base.I32_ctz(o6^o5))>>3) + o4
	goto u
fx:
	eq = o2
	ce = q + ep + 8
	goto eV
fu:
	pb = 256
	goto fv
aS:
	er = pe
	ah = q
	goto aT
eM:
	er = iw
	ah = cg + 1
	goto aT
h:
	xh = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = xh + aP
	iB = *I(p.Add(a, v(u(l1))+4))
	if u(aP) < 65536 {
		cl = iB
		goto aU
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 1
	xi = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (iB - xi) >> 3
	cl = iB
	goto aU
eO:
	if u(C) < u(g) {
		pr = aQ
		iy = g
		goto fy
	}
	AM = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	pl = 8
	AN = *J(p.Add(a, base.MemoryEA(m, v(u(g+pl)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aQ+pl)), 0, 8))) = AN
	*J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8))) = AM
	pm = C - g
	pn = aQ + pm
	if pm < 17 {
		goto fz
	}
	cj = aQ + 16
	ck = g + 32
fA:
	AO = *J(p.Add(a, base.MemoryEA(m, v(u(ck+-16)), 0, 8)))
	po = 8
	AP = *J(p.Add(a, base.MemoryEA(m, v(u(ck+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cj+po)), 0, 8))) = AP
	*J(p.Add(a, base.MemoryEA(m, v(u(cj)), 0, 8))) = AO
	AQ = *J(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 8)))
	AR = *J(p.Add(a, base.MemoryEA(m, v(u(ck+po)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cj+24)), 0, 8))) = AR
	*J(p.Add(a, base.MemoryEA(m, v(u(cj+16)), 0, 8))) = AQ
	pp = 32
	pq = cj + pp
	if u(pq) < u(pn) {
		cj = pq
		ck = ck + pp
		goto fA
	}
fz:
	pr = pn
	iy = C
fy:
	if u(ah) <= u(iy) {
		goto h
	}
	iz = pr
	iA = iy
fB:
	xg = i(*B(p.Add(a, base.MemoryEA(m, v(u(iA)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(iz)), 0, 1))) = b(xg)
	ps = 1
	pt = iA + ps
	if pt != ah {
		iz = iz + ps
		iA = pt
		goto fB
	}
	goto h
eP:
	AG = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	ph = 24
	AH = *J(p.Add(a, base.MemoryEA(m, v(u(g+ph)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(es+ph)), 0, 8))) = AH
	*J(p.Add(a, base.MemoryEA(m, v(u(es)), 16, 8))) = AG
	if aP < 33 {
		goto h
	}
	ch = es + 32
	ci = g + 48
fC:
	AI = *J(p.Add(a, base.MemoryEA(m, v(u(ci+-16)), 0, 8)))
	pi = 8
	AJ = *J(p.Add(a, base.MemoryEA(m, v(u(ci+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ch+pi)), 0, 8))) = AJ
	*J(p.Add(a, base.MemoryEA(m, v(u(ch)), 0, 8))) = AI
	AK = *J(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 8)))
	AL = *J(p.Add(a, base.MemoryEA(m, v(u(ci+pi)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ch+24)), 0, 8))) = AL
	*J(p.Add(a, base.MemoryEA(m, v(u(ch+16)), 0, 8))) = AK
	pj = 32
	pk = ch + pj
	if u(pk) < u(es+aP) {
		ch = pk
		ci = ci + pj
		goto fC
	}
	goto h
az:
	ct = K
	ge = ew
	gf = gb
	goto ay
dA:
	py = w + fq
	goto dB
dC:
	iO = x
	goto dD
dG:
	aR = i(u(base.I32_ctz(pD^pC)) >> 3)
	goto aB
aA:
	if u(gc+-1) <= u(cn) {
		iP = ez
		co = cn
		goto a5
	}
	xn = i(*H(p.Add(a, base.MemoryEA(m, v(u(ez)), 0, 2))))
	xo = i(*H(p.Add(a, base.MemoryEA(m, v(u(cn)), 0, 2))))
	if xn != xo {
		iP = ez
		co = cn
		goto a5
	}
	pJ = 2
	iP = ez + pJ
	co = cn + pJ
a5:
	if u(gc) <= u(co) {
		pK = co
		goto fD
	}
	xp = i(*B(p.Add(a, base.MemoryEA(m, v(u(iP)), 0, 1))))
	xq = i(*B(p.Add(a, base.MemoryEA(m, v(u(co)), 0, 1))))
	pK = co + base.B2i32(xp == xq)
fD:
	aR = pK - ai
	goto aB
dE:
	gc = pA
	goto dF
dI:
	pI = 4
	ez = ey + cm + pI
	cn = ai + cm + pI
	goto aA
fE:
	iR = i(u(base.I32_ctz(pN^pM)) >> 3)
	goto aD
dK:
	pM = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	pN = *I(p.Add(a, base.MemoryEA(m, v(u(gd)), 0, 4)))
	if pM != pN {
		goto fE
	}
	pO = 4
	pP = ai + aR
	cp = 0
fF:
	pQ = pP + pO + cp
	if u(pL) <= u(pQ) {
		goto fG
	}
	pR = cp + 4
	pS = *I(p.Add(a, base.MemoryEA(m, v(u(e+pO+cp)), 0, 4)))
	pT = *I(p.Add(a, base.MemoryEA(m, v(u(pQ)), 0, 4)))
	if pS == pT {
		cp = pR
		goto fF
	}
	iR = i(u(base.I32_ctz(pT^pS))>>3) + pR
	goto aD
fG:
	pU = 4
	eA = e + cp + pU
	cq = pP + cp + pU
	goto dL
w:
	rN = jo + 4
	if u(r) <= u(k) {
		goto a6
	}
	if u(aj) <= u(d) {
		goto a6
	}
	jp = rN
	cV = r + -1
	gu = n + iU + aj
fH:
	ya = i(*B(p.Add(a, base.MemoryEA(m, v(u(cV)), 0, 1))))
	yb = i(*B(p.Add(a, base.MemoryEA(m, v(u(gu)), 0, 1))))
	if ya != yb {
		goto fI
	}
	rO = jp + 1
	if u(cV) <= u(k) {
		goto fJ
	}
	if u(e) < u(gu) {
		jp = rO
		cV = cV + -1
		gu = gu + -1
		goto fH
	}
fJ:
	eO = rO
	an = cV + 0
a7:
	jq = r - jm
	aY = an - k
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(D) < u(an) {
		goto fK
	}
	Br = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	rP = 8
	Bs = *J(p.Add(a, base.MemoryEA(m, v(u(k+rP)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aZ+rP)), 0, 8))) = Bs
	*J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8))) = Br
	eP = *I(p.Add(a, v(u(l1))+12))
	if 16 < u(aY) {
		goto fL
	}
	*I(p.Add(a, v(u(l1))+12)) = eP + aY
	yc = *I(p.Add(a, v(u(l1))+4))
	c0 = yc
a8:
	*I(p.Add(a, base.MemoryEA(m, v(u(c0)), 0, 4))) = jq + 3
	*H(p.Add(a, base.MemoryEA(m, v(u(c0)), 4, 2))) = h(aY)
	jv = eO + -3
	if u(jv) <= 65535 {
		eQ = c0
		gw = jv
		gx = eO
		eR = R
		eS = jq
		gy = an
		goto q
	}
	gv = c0
	jw = jv
	jx = eO
	jy = R
	jz = an
	jA = jq
	goto aj
fM:
	jo = i(u(base.I32_ctz(rA^rz)) >> 3)
	goto w
ad:
	if qc&255 == 0 {
		goto fN
	}
	xN = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	gs = xN
x:
	jm = n + aj
	x3 = base.B2i32(u(aj) < u(d))
	if u(aj) < u(d) {
		goto fO
	}
	rw = jm
fP:
	x4 = *I(p.Add(a, base.MemoryEA(m, v(u(rw)), 0, 4)))
	if gs != x4 {
		goto a9
	}
	if u(aj) < u(d) {
		goto a9
	}
	rx = 4
	ry = jm + rx
	gt = r + rx
	if u(gt) < u(p6) {
		goto fQ
	}
	eN = ry
	cT = gt
fR:
	if u(c+iU) <= u(cT) {
		jn = eN
		cU = cT
		goto ba
	}
	x5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(eN)), 0, 2))))
	x6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(cT)), 0, 2))))
	if x5 != x6 {
		jn = eN
		cU = cT
		goto ba
	}
	rG = 2
	jn = eN + rG
	cU = cT + rG
ba:
	if u(c) <= u(cU) {
		rH = cU
		goto fS
	}
	x7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(jn)), 0, 1))))
	x8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cU)), 0, 1))))
	rH = cU + base.B2i32(x7 == x8)
fS:
	jo = rH - gt
	goto w
cM:
	gj = w + (cv - O)
	goto cN
cO:
	i1 = x
	goto cP
cS:
	aS = i(u(base.I32_ctz(qh^qg)) >> 3)
	goto af
ae:
	if u(gk+-1) <= u(cx) {
		i2 = eD
		cy = cx
		goto bb
	}
	xB = i(*H(p.Add(a, base.MemoryEA(m, v(u(eD)), 0, 2))))
	xC = i(*H(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 2))))
	if xB != xC {
		i2 = eD
		cy = cx
		goto bb
	}
	qn = 2
	i2 = eD + qn
	cy = cx + qn
bb:
	if u(gk) <= u(cy) {
		qo = cy
		goto fT
	}
	xD = i(*B(p.Add(a, base.MemoryEA(m, v(u(i2)), 0, 1))))
	xE = i(*B(p.Add(a, base.MemoryEA(m, v(u(cy)), 0, 1))))
	qo = cy + base.B2i32(xD == xE)
fT:
	aS = qo - ak
	goto af
cQ:
	gk = qe
	goto cR
cU:
	qm = 4
	eD = eC + cw + qm
	cx = ak + cw + qm
	goto ae
fU:
	i4 = i(u(base.I32_ctz(qr^qq)) >> 3)
	goto ah
cW:
	qq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	qr = *I(p.Add(a, base.MemoryEA(m, v(u(gl)), 0, 4)))
	if qq != qr {
		goto fU
	}
	qs = 4
	qt = ak + aS
	cz = 0
fV:
	qu = qt + qs + cz
	if u(qp) <= u(qu) {
		goto fW
	}
	qv = cz + 4
	qw = *I(p.Add(a, base.MemoryEA(m, v(u(e+qs+cz)), 0, 4)))
	qx = *I(p.Add(a, base.MemoryEA(m, v(u(qu)), 0, 4)))
	if qw == qx {
		cz = qv
		goto fV
	}
	i4 = i(u(base.I32_ctz(qx^qw))>>3) + qv
	goto ah
fW:
	qy = 4
	eE = e + cz + qy
	cA = qt + cz + qy
	goto cX
i:
	xL = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = xL + aT
	i9 = *I(p.Add(a, v(u(l1))+4))
	if u(aT) < 65536 {
		cG = i9
		goto ai
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 1
	xM = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (i9 - xM) >> 3
	cG = i9
	goto ai
cZ:
	if u(D) < u(k) {
		i6 = k
		qM = aU
		goto fX
	}
	A7 = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	qG = 8
	A8 = *J(p.Add(a, base.MemoryEA(m, v(u(k+qG)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aU+qG)), 0, 8))) = A8
	*J(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 8))) = A7
	qH = D - k
	qI = aU + qH
	if qH < 17 {
		goto fY
	}
	cE = aU + 16
	cF = k + 32
fZ:
	A9 = *J(p.Add(a, base.MemoryEA(m, v(u(cF+-16)), 0, 8)))
	qJ = 8
	Ba = *J(p.Add(a, base.MemoryEA(m, v(u(cF+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cE+qJ)), 0, 8))) = Ba
	*J(p.Add(a, base.MemoryEA(m, v(u(cE)), 0, 8))) = A9
	Bb = *J(p.Add(a, base.MemoryEA(m, v(u(cF)), 0, 8)))
	Bc = *J(p.Add(a, base.MemoryEA(m, v(u(cF+qJ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cE+24)), 0, 8))) = Bc
	*J(p.Add(a, base.MemoryEA(m, v(u(cE+16)), 0, 8))) = Bb
	qK = 32
	qL = cE + qK
	if u(qL) < u(qI) {
		cE = qL
		cF = cF + qK
		goto fZ
	}
fY:
	i6 = D
	qM = qI
fX:
	if u(eF) <= u(i6) {
		goto i
	}
	qN = i6 + -1
	i7 = qM
f0:
	qO = 1
	i8 = qN + qO
	xK = i(*B(p.Add(a, base.MemoryEA(m, v(u(i8)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(i7)), 0, 1))) = b(xK)
	if i8 != r {
		qN = i8
		i7 = i7 + qO
		goto f0
	}
	goto i
c0:
	A1 = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	qC = 24
	A2 = *J(p.Add(a, base.MemoryEA(m, v(u(k+qC)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(eG+qC)), 0, 8))) = A2
	*J(p.Add(a, base.MemoryEA(m, v(u(eG)), 16, 8))) = A1
	if aT < 33 {
		goto i
	}
	cC = eG + 32
	cD = k + 48
f1:
	A3 = *J(p.Add(a, base.MemoryEA(m, v(u(cD+-16)), 0, 8)))
	qD = 8
	A4 = *J(p.Add(a, base.MemoryEA(m, v(u(cD+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cC+qD)), 0, 8))) = A4
	*J(p.Add(a, base.MemoryEA(m, v(u(cC)), 0, 8))) = A3
	A5 = *J(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 8)))
	A6 = *J(p.Add(a, base.MemoryEA(m, v(u(cD+qD)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cC+24)), 0, 8))) = A6
	*J(p.Add(a, base.MemoryEA(m, v(u(cC+16)), 0, 8))) = A5
	qE = 32
	qF = cC + qE
	if u(qF) < u(eG+aT) {
		cC = qF
		cD = cD + qE
		goto f1
	}
	goto i
fN:
	gm = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	gn = i(u(qb) >> 8)
	if u(gn) <= u(dQ) {
		gs = gm
		goto x
	}
	jb = w + gn
	xO = *I(p.Add(a, base.MemoryEA(m, v(u(jb)), 0, 4)))
	if xO != gm {
		gs = gm
		goto x
	}
	if u(d) < u(aj) {
		gs = gm
		goto x
	}
	qR = 4
	al = r + qR
	eH = jb + qR
	qS = al + (x - eH)
	if u(qS) < u(c) {
		goto f2
	}
	gp = c
f3:
	qT = gp + -3
	if u(qT) <= u(al) {
		eI = eH
		cI = al
		goto bc
	}
	qU = *I(p.Add(a, base.MemoryEA(m, v(u(eH)), 0, 4)))
	qV = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if qU != qV {
		goto f4
	}
	vf = 8
	cH = 0
f5:
	qW = r + vf + cH
	if u(qT) <= u(qW) {
		goto f6
	}
	qX = cH + 4
	qY = *I(p.Add(a, base.MemoryEA(m, v(u(jb+vf+cH)), 0, 4)))
	qZ = *I(p.Add(a, base.MemoryEA(m, v(u(qW)), 0, 4)))
	if qY == qZ {
		cH = qX
		goto f5
	}
	aV = i(u(base.I32_ctz(qZ^qY))>>3) + qX
bd:
	if eH+aV != x {
		rf = aV
		goto f7
	}
	gq = al + aV
	q3 = c + -3
	if u(gq) < u(q3) {
		goto f8
	}
	eJ = e
	cL = gq
f9:
	if u(c+-1) <= u(cL) {
		jd = eJ
		cM = cL
		goto be
	}
	xT = i(*H(p.Add(a, base.MemoryEA(m, v(u(eJ)), 0, 2))))
	xU = i(*H(p.Add(a, base.MemoryEA(m, v(u(cL)), 0, 2))))
	if xT != xU {
		jd = eJ
		cM = cL
		goto be
	}
	rd = 2
	jd = eJ + rd
	cM = cL + rd
be:
	if u(c) <= u(cM) {
		re = cM
		goto ga
	}
	xV = i(*B(p.Add(a, base.MemoryEA(m, v(u(jd)), 0, 1))))
	xW = i(*B(p.Add(a, base.MemoryEA(m, v(u(cM)), 0, 1))))
	re = cM + base.B2i32(xV == xW)
ga:
	je = re - gq
bf:
	rf = je + aV
f7:
	rg = rf + 4
	jf = eB - (gn + O)
	if u(k) < u(r) {
		goto gb
	}
	eK = rg
	am = r
bg:
	aW = am - k
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(D) < u(am) {
		goto gc
	}
	Bd = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	ri = 8
	Be = *J(p.Add(a, base.MemoryEA(m, v(u(k+ri)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aX+ri)), 0, 8))) = Be
	*J(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8))) = Bd
	eL = *I(p.Add(a, v(u(l1))+12))
	if 16 < u(aW) {
		goto gd
	}
	*I(p.Add(a, v(u(l1))+12)) = eL + aW
	xZ = *I(p.Add(a, v(u(l1))+4))
	cS = xZ
bh:
	*I(p.Add(a, base.MemoryEA(m, v(u(cS)), 0, 4))) = jf + 3
	*H(p.Add(a, base.MemoryEA(m, v(u(cS)), 4, 2))) = h(aW)
	jl = eK + -3
	if 65535 < u(jl) {
		gv = cS
		jw = jl
		jx = eK
		jy = R
		jz = am
		jA = jf
		goto aj
	}
	eQ = cS
	gw = jl
	gx = eK
	eR = R
	eS = jf
	gy = am
	goto q
f4:
	aV = i(u(base.I32_ctz(qV^qU)) >> 3)
	goto bd
bc:
	if u(gp+-1) <= u(cI) {
		jc = eI
		cJ = cI
		goto bi
	}
	xP = i(*H(p.Add(a, base.MemoryEA(m, v(u(eI)), 0, 2))))
	xQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(cI)), 0, 2))))
	if xP != xQ {
		jc = eI
		cJ = cI
		goto bi
	}
	q1 = 2
	jc = eI + q1
	cJ = cI + q1
bi:
	if u(gp) <= u(cJ) {
		q2 = cJ
		goto ge
	}
	xR = i(*B(p.Add(a, base.MemoryEA(m, v(u(jc)), 0, 1))))
	xS = i(*B(p.Add(a, base.MemoryEA(m, v(u(cJ)), 0, 1))))
	q2 = cJ + base.B2i32(xR == xS)
ge:
	aV = q2 - al
	goto bd
f2:
	gp = qS
	goto f3
f6:
	q0 = 4
	eI = eH + cH + q0
	cI = al + cH + q0
	goto bc
gf:
	je = i(u(base.I32_ctz(q5^q4)) >> 3)
	goto bf
f8:
	q4 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q5 = *I(p.Add(a, base.MemoryEA(m, v(u(gq)), 0, 4)))
	if q4 != q5 {
		goto gf
	}
	q6 = 4
	q7 = al + aV
	cK = 0
gg:
	q8 = q7 + q6 + cK
	if u(q3) <= u(q8) {
		goto gh
	}
	q9 = cK + 4
	ra = *I(p.Add(a, base.MemoryEA(m, v(u(e+q6+cK)), 0, 4)))
	rb = *I(p.Add(a, base.MemoryEA(m, v(u(q8)), 0, 4)))
	if ra == rb {
		cK = q9
		goto gg
	}
	je = i(u(base.I32_ctz(rb^ra))>>3) + q9
	goto bf
gh:
	rc = 4
	eJ = e + cK + rc
	cL = q7 + cK + rc
	goto f9
gb:
	cN = r + -1
	jg = rg
	gr = w + iU + gn
gi:
	xX = i(*B(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 1))))
	xY = i(*B(p.Add(a, base.MemoryEA(m, v(u(gr)), 0, 1))))
	if xX != xY {
		goto gj
	}
	rh = jg + 1
	if u(cN) <= u(k) {
		goto gk
	}
	if u(T) < u(gr) {
		cN = cN + -1
		jg = rh
		gr = gr + -1
		goto gi
	}
gk:
	eK = rh
	am = cN + 0
	goto bg
gj:
	eK = jg
	am = cN + 1
	goto bg
j:
	x1 = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = x1 + aW
	jk = *I(p.Add(a, v(u(l1))+4))
	if u(aW) < 65536 {
		cS = jk
		goto bh
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 1
	x2 = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (jk - x2) >> 3
	cS = jk
	goto bh
gc:
	if u(D) < u(k) {
		rt = aX
		jh = k
		goto gl
	}
	Bl = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	rn = 8
	Bm = *J(p.Add(a, base.MemoryEA(m, v(u(k+rn)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aX+rn)), 0, 8))) = Bm
	*J(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8))) = Bl
	ro = D - k
	rp = aX + ro
	if ro < 17 {
		goto gm
	}
	cQ = aX + 16
	cR = k + 32
gn:
	Bn = *J(p.Add(a, base.MemoryEA(m, v(u(cR+-16)), 0, 8)))
	rq = 8
	Bo = *J(p.Add(a, base.MemoryEA(m, v(u(cR+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cQ+rq)), 0, 8))) = Bo
	*J(p.Add(a, base.MemoryEA(m, v(u(cQ)), 0, 8))) = Bn
	Bp = *J(p.Add(a, base.MemoryEA(m, v(u(cR)), 0, 8)))
	Bq = *J(p.Add(a, base.MemoryEA(m, v(u(cR+rq)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cQ+24)), 0, 8))) = Bq
	*J(p.Add(a, base.MemoryEA(m, v(u(cQ+16)), 0, 8))) = Bp
	rr = 32
	rs = cQ + rr
	if u(rs) < u(rp) {
		cQ = rs
		cR = cR + rr
		goto gn
	}
gm:
	rt = rp
	jh = D
gl:
	if u(am) <= u(jh) {
		goto j
	}
	ji = rt
	jj = jh
gp:
	x0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(jj)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ji)), 0, 1))) = b(x0)
	ru = 1
	rv = jj + ru
	if rv != am {
		ji = ji + ru
		jj = rv
		goto gp
	}
	goto j
gd:
	Bf = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	rj = 24
	Bg = *J(p.Add(a, base.MemoryEA(m, v(u(k+rj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(eL+rj)), 0, 8))) = Bg
	*J(p.Add(a, base.MemoryEA(m, v(u(eL)), 16, 8))) = Bf
	if aW < 33 {
		goto j
	}
	cO = eL + 32
	cP = k + 48
gq:
	Bh = *J(p.Add(a, base.MemoryEA(m, v(u(cP+-16)), 0, 8)))
	rk = 8
	Bi = *J(p.Add(a, base.MemoryEA(m, v(u(cP+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cO+rk)), 0, 8))) = Bi
	*J(p.Add(a, base.MemoryEA(m, v(u(cO)), 0, 8))) = Bh
	Bj = *J(p.Add(a, base.MemoryEA(m, v(u(cP)), 0, 8)))
	Bk = *J(p.Add(a, base.MemoryEA(m, v(u(cP+rk)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cO+24)), 0, 8))) = Bk
	*J(p.Add(a, base.MemoryEA(m, v(u(cO+16)), 0, 8))) = Bj
	rl = 32
	rm = cO + rl
	if u(rm) < u(eL+aW) {
		cO = rm
		cP = cP + rl
		goto gq
	}
	goto j
a9:
	x9 = base.B2i32(u(gi) <= u(cu))
	rI = qa + x9
	rJ = cu + rI
	if u(t) < u(rJ) {
		av = l2
		aw = k
		ax = c
		ay = gh
		az = R
		goto a
	}
	if u(gi) <= u(cu) {
		goto gr
	}
	rK = 0
gs:
	vr = AY * -3523014627193847808
	rL = base.I32_wrap_i64(j(v(vr) >> (uint(vo) % 64)))
	rM = *I(p.Add(a, base.MemoryEA(m, v(u(W+i(u(rL)>>6)&67108860)), 0, 4)))
	iV = cu
	iW = gi + rK
	iX = rI
	iY = rJ
	iZ = rM
	i0 = rM ^ rL
	kH = vr
	r = iV
	gi = iW
	qa = iX
	cu = iY
	qb = iZ
	qc = i0
	vq = kH
	goto cL
fO:
	rw = 14727812
	goto fP
fQ:
	rz = *I(p.Add(a, base.MemoryEA(m, v(u(ry)), 0, 4)))
	rA = *I(p.Add(a, base.MemoryEA(m, v(u(gt)), 0, 4)))
	if rz != rA {
		goto fM
	}
	eM = 0
gt:
	rB = n + 8 + aj + eM
	rC = r + 8 + eM
	if u(p6) <= u(rC) {
		goto gu
	}
	rD = eM + 4
	rE = *I(p.Add(a, base.MemoryEA(m, v(u(rB)), 0, 4)))
	rF = *I(p.Add(a, base.MemoryEA(m, v(u(rC)), 0, 4)))
	if rE == rF {
		eM = rD
		goto gt
	}
	jo = i(u(base.I32_ctz(rF^rE))>>3) + rD
	goto w
gu:
	eN = rB
	cT = r + eM + 8
	goto fR
gr:
	rK = 256
	goto gs
a6:
	eO = rN
	an = r
	goto a7
fI:
	eO = jp
	an = cV + 1
	goto a7
k:
	ye = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = ye + aY
	ju = *I(p.Add(a, v(u(l1))+4))
	if u(aY) < 65536 {
		c0 = ju
		goto a8
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 1
	yf = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (ju - yf) >> 3
	c0 = ju
	goto a8
fK:
	if u(D) < u(k) {
		r0 = aZ
		jr = k
		goto gv
	}
	Bz = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	rU = 8
	BA = *J(p.Add(a, base.MemoryEA(m, v(u(k+rU)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aZ+rU)), 0, 8))) = BA
	*J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8))) = Bz
	rV = D - k
	rW = aZ + rV
	if rV < 17 {
		goto gw
	}
	cY = aZ + 16
	cZ = k + 32
gx:
	BB = *J(p.Add(a, base.MemoryEA(m, v(u(cZ+-16)), 0, 8)))
	rX = 8
	BC = *J(p.Add(a, base.MemoryEA(m, v(u(cZ+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cY+rX)), 0, 8))) = BC
	*J(p.Add(a, base.MemoryEA(m, v(u(cY)), 0, 8))) = BB
	BD = *J(p.Add(a, base.MemoryEA(m, v(u(cZ)), 0, 8)))
	BE = *J(p.Add(a, base.MemoryEA(m, v(u(cZ+rX)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cY+24)), 0, 8))) = BE
	*J(p.Add(a, base.MemoryEA(m, v(u(cY+16)), 0, 8))) = BD
	rY = 32
	rZ = cY + rY
	if u(rZ) < u(rW) {
		cY = rZ
		cZ = cZ + rY
		goto gx
	}
gw:
	r0 = rW
	jr = D
gv:
	if u(an) <= u(jr) {
		goto k
	}
	js = r0
	jt = jr
gy:
	yd = i(*B(p.Add(a, base.MemoryEA(m, v(u(jt)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(js)), 0, 1))) = b(yd)
	r1 = 1
	r2 = jt + r1
	if r2 != an {
		js = js + r1
		jt = r2
		goto gy
	}
	goto k
fL:
	Bt = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	rQ = 24
	Bu = *J(p.Add(a, base.MemoryEA(m, v(u(k+rQ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(eP+rQ)), 0, 8))) = Bu
	*J(p.Add(a, base.MemoryEA(m, v(u(eP)), 16, 8))) = Bt
	if aY < 33 {
		goto k
	}
	cW = eP + 32
	cX = k + 48
gz:
	Bv = *J(p.Add(a, base.MemoryEA(m, v(u(cX+-16)), 0, 8)))
	rR = 8
	Bw = *J(p.Add(a, base.MemoryEA(m, v(u(cX+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cW+rR)), 0, 8))) = Bw
	*J(p.Add(a, base.MemoryEA(m, v(u(cW)), 0, 8))) = Bv
	Bx = *J(p.Add(a, base.MemoryEA(m, v(u(cX)), 0, 8)))
	By = *J(p.Add(a, base.MemoryEA(m, v(u(cX+rR)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(cW+24)), 0, 8))) = By
	*J(p.Add(a, base.MemoryEA(m, v(u(cW+16)), 0, 8))) = Bx
	rS = 32
	rT = cW + rS
	if u(rT) < u(eP+aY) {
		cW = rT
		cX = cX + rS
		goto gz
	}
	goto k
al:
	c8 = L
	gD = eT
	gE = gA
	goto ak
c2:
	r7 = w + fq
	goto c3
c4:
	jH = x
	goto c5
c8:
	a0 = i(u(base.I32_ctz(sc^sb)) >> 3)
	goto an
am:
	if u(gB+-1) <= u(c2) {
		jI = eW
		c3 = c2
		goto bj
	}
	yk = i(*H(p.Add(a, base.MemoryEA(m, v(u(eW)), 0, 2))))
	yl = i(*H(p.Add(a, base.MemoryEA(m, v(u(c2)), 0, 2))))
	if yk != yl {
		jI = eW
		c3 = c2
		goto bj
	}
	si = 2
	jI = eW + si
	c3 = c2 + si
bj:
	if u(gB) <= u(c3) {
		sj = c3
		goto gA
	}
	ym = i(*B(p.Add(a, base.MemoryEA(m, v(u(jI)), 0, 1))))
	yn = i(*B(p.Add(a, base.MemoryEA(m, v(u(c3)), 0, 1))))
	sj = c3 + base.B2i32(ym == yn)
gA:
	a0 = sj - ao
	goto an
c6:
	gB = r9
	goto c7
da:
	sh = 4
	eW = eV + c1 + sh
	c2 = ao + c1 + sh
	goto am
gB:
	jK = i(u(base.I32_ctz(sm^sl)) >> 3)
	goto ap
dc:
	sl = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	sm = *I(p.Add(a, base.MemoryEA(m, v(u(gC)), 0, 4)))
	if sl != sm {
		goto gB
	}
	sn = 4
	so = ao + a0
	c4 = 0
gC:
	sp = so + sn + c4
	if u(sk) <= u(sp) {
		goto gD
	}
	sq = c4 + 4
	sr = *I(p.Add(a, base.MemoryEA(m, v(u(e+sn+c4)), 0, 4)))
	ss = *I(p.Add(a, base.MemoryEA(m, v(u(sp)), 0, 4)))
	if sr == ss {
		c4 = sq
		goto gC
	}
	jK = i(u(base.I32_ctz(ss^sr))>>3) + sq
	goto ap
gD:
	st = 4
	eX = e + c4 + st
	c5 = so + c4 + st
	goto dd
y:
	um = kh + 4
	if u(s) <= u(l) {
		goto bk
	}
	if u(ap) <= u(d) {
		goto bk
	}
	ki = um
	dA = s + -1
	gS = n + jN + ap
gE:
	y7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dA)), 0, 1))))
	y8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(gS)), 0, 1))))
	if y7 != y8 {
		goto gF
	}
	un = ki + 1
	if u(dA) <= u(l) {
		goto gG
	}
	if u(e) < u(gS) {
		ki = un
		dA = dA + -1
		gS = gS + -1
		goto gE
	}
gG:
	fb = un
	at = dA + 0
bl:
	kj = s - kf
	a7 = at - l
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(E) < u(at) {
		goto gH
	}
	Ce = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	uo = 8
	Cf = *J(p.Add(a, base.MemoryEA(m, v(u(l+uo)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a8+uo)), 0, 8))) = Cf
	*J(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 8))) = Ce
	fc = *I(p.Add(a, v(u(l1))+12))
	if 16 < u(a7) {
		goto gI
	}
	*I(p.Add(a, v(u(l1))+12)) = fc + a7
	y9 = *I(p.Add(a, v(u(l1))+4))
	dF = y9
bm:
	*I(p.Add(a, base.MemoryEA(m, v(u(dF)), 0, 4))) = kj + 3
	*H(p.Add(a, base.MemoryEA(m, v(u(dF)), 4, 2))) = h(a7)
	ko = fb + -3
	if u(ko) <= 65535 {
		fd = dF
		gU = ko
		gV = fb
		fe = S
		ff = kj
		gW = at
		goto p
	}
	gT = dF
	kp = ko
	kq = fb
	kr = S
	ks = at
	kt = kj
	goto V
gJ:
	kh = i(u(base.I32_ctz(t9^t8)) >> 3)
	goto y
P:
	if sL&255 == 0 {
		goto gK
	}
	yK = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	gQ = yK
z:
	kf = n + ap
	y0 = base.B2i32(u(ap) < u(d))
	if u(ap) < u(d) {
		goto gL
	}
	t5 = kf
gM:
	y1 = *I(p.Add(a, base.MemoryEA(m, v(u(t5)), 0, 4)))
	if gQ != y1 {
		goto bn
	}
	if u(ap) < u(d) {
		goto bn
	}
	t6 = 4
	t7 = kf + t6
	gR = s + t6
	if u(gR) < u(sF) {
		goto gN
	}
	fa = t7
	dy = gR
gO:
	if u(c+jN) <= u(dy) {
		kg = fa
		dz = dy
		goto bo
	}
	y2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(fa)), 0, 2))))
	y3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(dy)), 0, 2))))
	if y2 != y3 {
		kg = fa
		dz = dy
		goto bo
	}
	uf = 2
	kg = fa + uf
	dz = dy + uf
bo:
	if u(c) <= u(dz) {
		ug = dz
		goto gP
	}
	y4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(kg)), 0, 1))))
	y5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dz)), 0, 1))))
	ug = dz + base.B2i32(y4 == y5)
gP:
	kh = ug - gR
	goto y
ce:
	gI = w + (da - O)
	goto cf
cg:
	jU = x
	goto ch
ck:
	a1 = i(u(base.I32_ctz(sQ^sP)) >> 3)
	goto R
Q:
	if u(gJ+-1) <= u(dc) {
		jV = e0
		dd = dc
		goto bp
	}
	yy = i(*H(p.Add(a, base.MemoryEA(m, v(u(e0)), 0, 2))))
	yz = i(*H(p.Add(a, base.MemoryEA(m, v(u(dc)), 0, 2))))
	if yy != yz {
		jV = e0
		dd = dc
		goto bp
	}
	sW = 2
	jV = e0 + sW
	dd = dc + sW
bp:
	if u(gJ) <= u(dd) {
		sX = dd
		goto gQ
	}
	yA = i(*B(p.Add(a, base.MemoryEA(m, v(u(jV)), 0, 1))))
	yB = i(*B(p.Add(a, base.MemoryEA(m, v(u(dd)), 0, 1))))
	sX = dd + base.B2i32(yA == yB)
gQ:
	a1 = sX - aq
	goto R
ci:
	gJ = sN
	goto cj
cm:
	sV = 4
	e0 = eZ + db + sV
	dc = aq + db + sV
	goto Q
gR:
	jX = i(u(base.I32_ctz(s0^sZ)) >> 3)
	goto T
co:
	sZ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	s0 = *I(p.Add(a, base.MemoryEA(m, v(u(gK)), 0, 4)))
	if sZ != s0 {
		goto gR
	}
	s1 = 4
	s2 = aq + a1
	de = 0
gS:
	s3 = s2 + s1 + de
	if u(sY) <= u(s3) {
		goto gT
	}
	s4 = de + 4
	s5 = *I(p.Add(a, base.MemoryEA(m, v(u(e+s1+de)), 0, 4)))
	s6 = *I(p.Add(a, base.MemoryEA(m, v(u(s3)), 0, 4)))
	if s5 == s6 {
		de = s4
		goto gS
	}
	jX = i(u(base.I32_ctz(s6^s5))>>3) + s4
	goto T
gT:
	s7 = 4
	e1 = e + de + s7
	df = s2 + de + s7
	goto cp
l:
	yI = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = yI + a2
	j2 = *I(p.Add(a, v(u(l1))+4))
	if u(a2) < 65536 {
		dl = j2
		goto U
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 1
	yJ = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (j2 - yJ) >> 3
	dl = j2
	goto U
cr:
	if u(E) < u(l) {
		jZ = l
		tl = a3
		goto gU
	}
	BU = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	tf = 8
	BV = *J(p.Add(a, base.MemoryEA(m, v(u(l+tf)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a3+tf)), 0, 8))) = BV
	*J(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 8))) = BU
	tg = E - l
	th = a3 + tg
	if tg < 17 {
		goto gV
	}
	dj = a3 + 16
	dk = l + 32
gW:
	BW = *J(p.Add(a, base.MemoryEA(m, v(u(dk+-16)), 0, 8)))
	ti = 8
	BX = *J(p.Add(a, base.MemoryEA(m, v(u(dk+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(dj+ti)), 0, 8))) = BX
	*J(p.Add(a, base.MemoryEA(m, v(u(dj)), 0, 8))) = BW
	BY = *J(p.Add(a, base.MemoryEA(m, v(u(dk)), 0, 8)))
	BZ = *J(p.Add(a, base.MemoryEA(m, v(u(dk+ti)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(dj+24)), 0, 8))) = BZ
	*J(p.Add(a, base.MemoryEA(m, v(u(dj+16)), 0, 8))) = BY
	tj = 32
	tk = dj + tj
	if u(tk) < u(th) {
		dj = tk
		dk = dk + tj
		goto gW
	}
gV:
	jZ = E
	tl = th
gU:
	if u(e2) <= u(jZ) {
		goto l
	}
	tm = jZ + -1
	j0 = tl
gX:
	tn = 1
	j1 = tm + tn
	yH = i(*B(p.Add(a, base.MemoryEA(m, v(u(j1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(j0)), 0, 1))) = b(yH)
	if j1 != s {
		tm = j1
		j0 = j0 + tn
		goto gX
	}
	goto l
cs:
	BO = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	tb = 24
	BP = *J(p.Add(a, base.MemoryEA(m, v(u(l+tb)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e3+tb)), 0, 8))) = BP
	*J(p.Add(a, base.MemoryEA(m, v(u(e3)), 16, 8))) = BO
	if a2 < 33 {
		goto l
	}
	dh = e3 + 32
	di = l + 48
gY:
	BQ = *J(p.Add(a, base.MemoryEA(m, v(u(di+-16)), 0, 8)))
	tc = 8
	BR = *J(p.Add(a, base.MemoryEA(m, v(u(di+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(dh+tc)), 0, 8))) = BR
	*J(p.Add(a, base.MemoryEA(m, v(u(dh)), 0, 8))) = BQ
	BS = *J(p.Add(a, base.MemoryEA(m, v(u(di)), 0, 8)))
	BT = *J(p.Add(a, base.MemoryEA(m, v(u(di+tc)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(dh+24)), 0, 8))) = BT
	*J(p.Add(a, base.MemoryEA(m, v(u(dh+16)), 0, 8))) = BS
	td = 32
	te = dh + td
	if u(te) < u(e3+a2) {
		dh = te
		di = di + td
		goto gY
	}
	goto l
gK:
	gL = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	gM = i(u(sK) >> 8)
	if u(gM) <= u(dQ) {
		gQ = gL
		goto z
	}
	j4 = w + gM
	yL = *I(p.Add(a, base.MemoryEA(m, v(u(j4)), 0, 4)))
	if yL != gL {
		gQ = gL
		goto z
	}
	if u(d) < u(ap) {
		gQ = gL
		goto z
	}
	tq = 4
	ar = s + tq
	e4 = j4 + tq
	tr = ar + (x - e4)
	if u(tr) < u(c) {
		goto gZ
	}
	gN = c
g0:
	ts = gN + -3
	if u(ts) <= u(ar) {
		e5 = e4
		dn = ar
		goto bq
	}
	tt = *I(p.Add(a, base.MemoryEA(m, v(u(e4)), 0, 4)))
	tu = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if tt != tu {
		goto g1
	}
	vh = 8
	dm = 0
g2:
	tv = s + vh + dm
	if u(ts) <= u(tv) {
		goto g3
	}
	tw = dm + 4
	tx = *I(p.Add(a, base.MemoryEA(m, v(u(j4+vh+dm)), 0, 4)))
	ty = *I(p.Add(a, base.MemoryEA(m, v(u(tv)), 0, 4)))
	if tx == ty {
		dm = tw
		goto g2
	}
	a4 = i(u(base.I32_ctz(ty^tx))>>3) + tw
br:
	if e4+a4 != x {
		tO = a4
		goto g4
	}
	gO = ar + a4
	tC = c + -3
	if u(gO) < u(tC) {
		goto g5
	}
	e6 = e
	dq = gO
g6:
	if u(c+-1) <= u(dq) {
		j6 = e6
		dr = dq
		goto bs
	}
	yQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(e6)), 0, 2))))
	yR = i(*H(p.Add(a, base.MemoryEA(m, v(u(dq)), 0, 2))))
	if yQ != yR {
		j6 = e6
		dr = dq
		goto bs
	}
	tM = 2
	j6 = e6 + tM
	dr = dq + tM
bs:
	if u(c) <= u(dr) {
		tN = dr
		goto g7
	}
	yS = i(*B(p.Add(a, base.MemoryEA(m, v(u(j6)), 0, 1))))
	yT = i(*B(p.Add(a, base.MemoryEA(m, v(u(dr)), 0, 1))))
	tN = dr + base.B2i32(yS == yT)
g7:
	j7 = tN - gO
bt:
	tO = j7 + a4
g4:
	tP = tO + 4
	j8 = eY - (gM + O)
	if u(l) < u(s) {
		goto g8
	}
	e7 = tP
	as = s
bu:
	a5 = as - l
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(E) < u(as) {
		goto g9
	}
	B0 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	tR = 8
	B1 = *J(p.Add(a, base.MemoryEA(m, v(u(l+tR)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a6+tR)), 0, 8))) = B1
	*J(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 8))) = B0
	e8 = *I(p.Add(a, v(u(l1))+12))
	if 16 < u(a5) {
		goto ha
	}
	*I(p.Add(a, v(u(l1))+12)) = e8 + a5
	yW = *I(p.Add(a, v(u(l1))+4))
	dx = yW
bv:
	*I(p.Add(a, base.MemoryEA(m, v(u(dx)), 0, 4))) = j8 + 3
	*H(p.Add(a, base.MemoryEA(m, v(u(dx)), 4, 2))) = h(a5)
	ke = e7 + -3
	if 65535 < u(ke) {
		gT = dx
		kp = ke
		kq = e7
		kr = S
		ks = as
		kt = j8
		goto V
	}
	fd = dx
	gU = ke
	gV = e7
	fe = S
	ff = j8
	gW = as
	goto p
g1:
	a4 = i(u(base.I32_ctz(tu^tt)) >> 3)
	goto br
bq:
	if u(gN+-1) <= u(dn) {
		j5 = e5
		do = dn
		goto bw
	}
	yM = i(*H(p.Add(a, base.MemoryEA(m, v(u(e5)), 0, 2))))
	yN = i(*H(p.Add(a, base.MemoryEA(m, v(u(dn)), 0, 2))))
	if yM != yN {
		j5 = e5
		do = dn
		goto bw
	}
	tA = 2
	j5 = e5 + tA
	do = dn + tA
bw:
	if u(gN) <= u(do) {
		tB = do
		goto hb
	}
	yO = i(*B(p.Add(a, base.MemoryEA(m, v(u(j5)), 0, 1))))
	yP = i(*B(p.Add(a, base.MemoryEA(m, v(u(do)), 0, 1))))
	tB = do + base.B2i32(yO == yP)
hb:
	a4 = tB - ar
	goto br
gZ:
	gN = tr
	goto g0
g3:
	tz = 4
	e5 = e4 + dm + tz
	dn = ar + dm + tz
	goto bq
hc:
	j7 = i(u(base.I32_ctz(tE^tD)) >> 3)
	goto bt
g5:
	tD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	tE = *I(p.Add(a, base.MemoryEA(m, v(u(gO)), 0, 4)))
	if tD != tE {
		goto hc
	}
	tF = 4
	tG = ar + a4
	dp = 0
hd:
	tH = tG + tF + dp
	if u(tC) <= u(tH) {
		goto he
	}
	tI = dp + 4
	tJ = *I(p.Add(a, base.MemoryEA(m, v(u(e+tF+dp)), 0, 4)))
	tK = *I(p.Add(a, base.MemoryEA(m, v(u(tH)), 0, 4)))
	if tJ == tK {
		dp = tI
		goto hd
	}
	j7 = i(u(base.I32_ctz(tK^tJ))>>3) + tI
	goto bt
he:
	tL = 4
	e6 = e + dp + tL
	dq = tG + dp + tL
	goto g6
g8:
	ds = s + -1
	j9 = tP
	gP = w + jN + gM
hf:
	yU = i(*B(p.Add(a, base.MemoryEA(m, v(u(ds)), 0, 1))))
	yV = i(*B(p.Add(a, base.MemoryEA(m, v(u(gP)), 0, 1))))
	if yU != yV {
		goto hg
	}
	tQ = j9 + 1
	if u(ds) <= u(l) {
		goto hh
	}
	if u(T) < u(gP) {
		ds = ds + -1
		j9 = tQ
		gP = gP + -1
		goto hf
	}
hh:
	e7 = tQ
	as = ds + 0
	goto bu
hg:
	e7 = j9
	as = ds + 1
	goto bu
m:
	yY = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = yY + a5
	kd = *I(p.Add(a, v(u(l1))+4))
	if u(a5) < 65536 {
		dx = kd
		goto bv
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 1
	yZ = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (kd - yZ) >> 3
	dx = kd
	goto bv
g9:
	if u(E) < u(l) {
		t2 = a6
		ka = l
		goto hi
	}
	B8 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	tW = 8
	B9 = *J(p.Add(a, base.MemoryEA(m, v(u(l+tW)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a6+tW)), 0, 8))) = B9
	*J(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 8))) = B8
	tX = E - l
	tY = a6 + tX
	if tX < 17 {
		goto hj
	}
	dv = a6 + 16
	dw = l + 32
hk:
	Ca = *J(p.Add(a, base.MemoryEA(m, v(u(dw+-16)), 0, 8)))
	tZ = 8
	Cb = *J(p.Add(a, base.MemoryEA(m, v(u(dw+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(dv+tZ)), 0, 8))) = Cb
	*J(p.Add(a, base.MemoryEA(m, v(u(dv)), 0, 8))) = Ca
	Cc = *J(p.Add(a, base.MemoryEA(m, v(u(dw)), 0, 8)))
	Cd = *J(p.Add(a, base.MemoryEA(m, v(u(dw+tZ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(dv+24)), 0, 8))) = Cd
	*J(p.Add(a, base.MemoryEA(m, v(u(dv+16)), 0, 8))) = Cc
	t0 = 32
	t1 = dv + t0
	if u(t1) < u(tY) {
		dv = t1
		dw = dw + t0
		goto hk
	}
hj:
	t2 = tY
	ka = E
hi:
	if u(as) <= u(ka) {
		goto m
	}
	kb = t2
	kc = ka
hl:
	yX = i(*B(p.Add(a, base.MemoryEA(m, v(u(kc)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(kb)), 0, 1))) = b(yX)
	t3 = 1
	t4 = kc + t3
	if t4 != as {
		kb = kb + t3
		kc = t4
		goto hl
	}
	goto m
ha:
	B2 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	tS = 24
	B3 = *J(p.Add(a, base.MemoryEA(m, v(u(l+tS)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e8+tS)), 0, 8))) = B3
	*J(p.Add(a, base.MemoryEA(m, v(u(e8)), 16, 8))) = B2
	if a5 < 33 {
		goto m
	}
	dt = e8 + 32
	du = l + 48
hm:
	B4 = *J(p.Add(a, base.MemoryEA(m, v(u(du+-16)), 0, 8)))
	tT = 8
	B5 = *J(p.Add(a, base.MemoryEA(m, v(u(du+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(dt+tT)), 0, 8))) = B5
	*J(p.Add(a, base.MemoryEA(m, v(u(dt)), 0, 8))) = B4
	B6 = *J(p.Add(a, base.MemoryEA(m, v(u(du)), 0, 8)))
	B7 = *J(p.Add(a, base.MemoryEA(m, v(u(du+tT)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(dt+24)), 0, 8))) = B7
	*J(p.Add(a, base.MemoryEA(m, v(u(dt+16)), 0, 8))) = B6
	tU = 32
	tV = dt + tU
	if u(tV) < u(e8+a5) {
		dt = tV
		du = du + tU
		goto hm
	}
	goto m
bn:
	y6 = base.B2i32(u(gH) <= u(c9))
	uh = sJ + y6
	ui = c9 + uh
	if u(t) < u(ui) {
		av = l2
		aw = l
		ax = c
		ay = gG
		az = S
		goto a
	}
	if u(gH) <= u(c9) {
		goto hn
	}
	uj = 0
ho:
	vw = BL * -3523014627271114752
	uk = base.I32_wrap_i64(j(v(vw) >> (uint(vt) % 64)))
	ul = *I(p.Add(a, base.MemoryEA(m, v(u(W+i(u(uk)>>6)&67108860)), 0, 4)))
	jO = c9
	jP = gH + uj
	jQ = uh
	jR = ui
	jS = ul
	jT = ul ^ uk
	kI = vw
	s = jO
	gH = jP
	sJ = jQ
	c9 = jR
	sK = jS
	sL = jT
	vv = kI
	goto cd
gL:
	t5 = 14727812
	goto gM
gN:
	t8 = *I(p.Add(a, base.MemoryEA(m, v(u(t7)), 0, 4)))
	t9 = *I(p.Add(a, base.MemoryEA(m, v(u(gR)), 0, 4)))
	if t8 != t9 {
		goto gJ
	}
	e9 = 0
hp:
	ua = n + 8 + ap + e9
	ub = s + 8 + e9
	if u(sF) <= u(ub) {
		goto hq
	}
	uc = e9 + 4
	ud = *I(p.Add(a, base.MemoryEA(m, v(u(ua)), 0, 4)))
	ue = *I(p.Add(a, base.MemoryEA(m, v(u(ub)), 0, 4)))
	if ud == ue {
		e9 = uc
		goto hp
	}
	kh = i(u(base.I32_ctz(ue^ud))>>3) + uc
	goto y
hq:
	fa = ua
	dy = s + e9 + 8
	goto gO
hn:
	uj = 256
	goto ho
bk:
	fb = um
	at = s
	goto bl
gF:
	fb = ki
	at = dA + 1
	goto bl
n:
	zb = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = zb + a7
	kn = *I(p.Add(a, v(u(l1))+4))
	if u(a7) < 65536 {
		dF = kn
		goto bm
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 1
	zc = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = (kn - zc) >> 3
	dF = kn
	goto bm
gH:
	if u(E) < u(l) {
		uz = a8
		kk = l
		goto hr
	}
	Cm = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	ut = 8
	Cn = *J(p.Add(a, base.MemoryEA(m, v(u(l+ut)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a8+ut)), 0, 8))) = Cn
	*J(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 8))) = Cm
	uu = E - l
	uv = a8 + uu
	if uu < 17 {
		goto hs
	}
	dD = a8 + 16
	dE = l + 32
ht:
	Co = *J(p.Add(a, base.MemoryEA(m, v(u(dE+-16)), 0, 8)))
	uw = 8
	Cp = *J(p.Add(a, base.MemoryEA(m, v(u(dE+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(dD+uw)), 0, 8))) = Cp
	*J(p.Add(a, base.MemoryEA(m, v(u(dD)), 0, 8))) = Co
	Cq = *J(p.Add(a, base.MemoryEA(m, v(u(dE)), 0, 8)))
	Cr = *J(p.Add(a, base.MemoryEA(m, v(u(dE+uw)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(dD+24)), 0, 8))) = Cr
	*J(p.Add(a, base.MemoryEA(m, v(u(dD+16)), 0, 8))) = Cq
	ux = 32
	uy = dD + ux
	if u(uy) < u(uv) {
		dD = uy
		dE = dE + ux
		goto ht
	}
hs:
	uz = uv
	kk = E
hr:
	if u(at) <= u(kk) {
		goto n
	}
	kl = uz
	km = kk
hu:
	za = i(*B(p.Add(a, base.MemoryEA(m, v(u(km)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(kl)), 0, 1))) = b(za)
	uA = 1
	uB = km + uA
	if uB != at {
		kl = kl + uA
		km = uB
		goto hu
	}
	goto n
gI:
	Cg = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	up = 24
	Ch = *J(p.Add(a, base.MemoryEA(m, v(u(l+up)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(fc+up)), 0, 8))) = Ch
	*J(p.Add(a, base.MemoryEA(m, v(u(fc)), 16, 8))) = Cg
	if a7 < 33 {
		goto n
	}
	dB = fc + 32
	dC = l + 48
hv:
	Ci = *J(p.Add(a, base.MemoryEA(m, v(u(dC+-16)), 0, 8)))
	uq = 8
	Cj = *J(p.Add(a, base.MemoryEA(m, v(u(dC+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(dB+uq)), 0, 8))) = Cj
	*J(p.Add(a, base.MemoryEA(m, v(u(dB)), 0, 8))) = Ci
	Ck = *J(p.Add(a, base.MemoryEA(m, v(u(dC)), 0, 8)))
	Cl = *J(p.Add(a, base.MemoryEA(m, v(u(dC+uq)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(dB+24)), 0, 8))) = Cl
	*J(p.Add(a, base.MemoryEA(m, v(u(dB+16)), 0, 8))) = Ck
	ur = 32
	us = dB + ur
	if u(us) < u(fc+a7) {
		dB = us
		dC = dC + ur
		goto hv
	}
	goto n
X:
	dN = N
	g1 = fg
	g2 = gY
	goto W
cu:
	uG = w + fq
	goto cv
cw:
	kA = x
	goto cx
cA:
	a9 = i(u(base.I32_ctz(uL^uK)) >> 3)
	goto Z
Y:
	if u(gZ+-1) <= u(dH) {
		kB = fj
		dI = dH
		goto bx
	}
	zh = i(*H(p.Add(a, base.MemoryEA(m, v(u(fj)), 0, 2))))
	zi = i(*H(p.Add(a, base.MemoryEA(m, v(u(dH)), 0, 2))))
	if zh != zi {
		kB = fj
		dI = dH
		goto bx
	}
	uR = 2
	kB = fj + uR
	dI = dH + uR
bx:
	if u(gZ) <= u(dI) {
		uS = dI
		goto hw
	}
	zj = i(*B(p.Add(a, base.MemoryEA(m, v(u(kB)), 0, 1))))
	zk = i(*B(p.Add(a, base.MemoryEA(m, v(u(dI)), 0, 1))))
	uS = dI + base.B2i32(zj == zk)
hw:
	a9 = uS - au
	goto Z
cy:
	gZ = uI
	goto cz
cC:
	uQ = 4
	fj = fi + dG + uQ
	dH = au + dG + uQ
	goto Y
hx:
	kD = i(u(base.I32_ctz(uV^uU)) >> 3)
	goto ab
cE:
	uU = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	uV = *I(p.Add(a, base.MemoryEA(m, v(u(g0)), 0, 4)))
	if uU != uV {
		goto hx
	}
	uW = 4
	uX = au + a9
	dJ = 0
hy:
	uY = uX + uW + dJ
	if u(uT) <= u(uY) {
		goto hz
	}
	uZ = dJ + 4
	u0 = *I(p.Add(a, base.MemoryEA(m, v(u(e+uW+dJ)), 0, 4)))
	u1 = *I(p.Add(a, base.MemoryEA(m, v(u(uY)), 0, 4)))
	if u0 == u1 {
		dJ = uZ
		goto hy
	}
	kD = i(u(base.I32_ctz(u1^u0))>>3) + uZ
	goto ab
hz:
	u2 = 4
	fk = e + dJ + u2
	dK = uX + dJ + u2
	goto cF
}
