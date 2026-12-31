package p162

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p161"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn516(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, Y, O, Z, aa, ab, B, ac, f, c, ad, l, ae, af, ag, d i
	var s, C, t, ah, b, ai, w, P, Q, aj, D, ak, al, E, x, F i
	var am, R, an, ao, ap, aq, ar, as, S, y, e, T, U, n, G, g i
	var at, au, V, av, K, j, L, W, aw, ax, ay, N, z, A, az, aA i
	var aB, aC, aD, aE, aF, aG, X, aH, aI, o, q, aJ, aK, aL i
	_, _ = af, ar
	r = Fn3230(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if l0 != 0 {
		goto g
	}
	O = 0
	o = O
	q = O
b:
	Fn3734(m, q, 531720, 2306)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn3734(m, 0, 531720, 2307)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn3229(m, r)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		return o
	}
a:
	return 0
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 116, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 40, 4)))
	B = 0
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 860, 4)))
	f = ac + 26
	c = Fn3731(m, f*60, 531720, 2206)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if c == 0 {
		o = B
		q = c
		goto b
	}
	if r == 0 {
		o = B
		q = c
		goto b
	}
	l = Fn3731(m, f<<1, 531720, 2210)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if l == 0 {
		o = B
		q = c
		goto b
	}
	af = Fn2576(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = 0
h:
	if d != 1560 {
		goto i
	}
	s = 9
	C = l + 52
	t = 0
j:
	ah = *I(p.Add(a, v(u(l0))+860))
	if u(ah) <= u(s+-9) {
		goto k
	}
	b = c + t
	ai = *I(p.Add(a, v(u(l0))+856))
	w = ai + t
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+1568)), 0, 2))) = h(P)
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(w+24)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+1564)), 0, 4))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(b+1560)), 0, 4))) = aj
	*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))) = h(P)
	if Q != 0 {
		goto l
	}
	E = 0
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+1572)), 0, 4))) = E
	x = 0
	F = 9361956
n:
	if x != 14 {
		goto o
	}
	R = -1
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+1576)), 0, 4))) = R
	an = Fn4151(m, D)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+1584)), 0, 4))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(b+1580)), 0, 4))) = an
	ap = Fn4151(m, D)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+1616)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(b+1608)), 0, 8))) = -4294966524
	*I(p.Add(a, base.MemoryEA(m, v(u(b+1592)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+1588)), 0, 4))) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(b+1600)), 0, 8))) = 3315714752512
	*I(p.Add(a, base.MemoryEA(m, v(u(b+1596)), 0, 4))) = i(u(ab^-1)>>3) & 1
	s = s + 1
	C = C + 2
	t = t + 60
	goto j
i:
	A = c + d
	base.MemoryCopy(m, A, d+9370976, i(60))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[0]))), 0, 4)))
	if az == 0 {
		goto e
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[1]))), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0+716+aA<<2)), 0, 4)))
	if aB != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A+36)), 0, 4))) = 0
c:
	d = d + 60
	goto h
k:
	ar = Fn2578(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	S = 0
	y = S
	e = S
q:
	if y != 29 {
		goto r
	}
	T = 26
	if u(T) < u(f) {
		goto s
	}
	U = T
t:
	n = c + 1568
	G = U + -26
	g = e
u:
	if G == 0 {
		goto v
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(n+28)), 0, 4)))
	if at == 0 {
		K = g
		goto f
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4)))
	if au != 0 {
		K = g
		goto f
	}
	V = 1
	av = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l+g<<(uint(V)%32))), 0, 2))) = h(av)
	K = g + V
f:
	n = n + 60
	G = G + -1
	g = K
	goto u
l:
	ak = Fn4151(m, Q)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	E = ak
	goto m
o:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if E == am {
		R = x
		goto p
	}
	x = x + 1
	F = F + 8
	goto n
v:
	*I(p.Add(a, v(u(l0))+840)) = l
	*I(p.Add(a, v(u(l0))+828)) = f
	*I(p.Add(a, v(u(l0))+836)) = c
	*I(p.Add(a, v(u(l0))+832)) = g
	o = 1
	q = 0
	goto b
r:
	j = c + 40
	L = f
w:
	if L == 0 {
		z = e
		goto d
	}
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(j+-32)), 0, 2))))
	aw = i(*H(p.Add(a, base.MemoryEA(m, v(u(y<<1+i(k[2]))), 0, 2))))
	if W != aw {
		goto x
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(j+-4)), 0, 4)))
	if ax == 0 {
		z = e
		goto d
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if ay != 0 {
		z = e
		goto d
	}
	N = 1
	*I(p.Add(a, u(j))) = N
	*H(p.Add(a, base.MemoryEA(m, v(u(l+e<<(uint(N)%32))), 0, 2))) = h(W)
	z = e + N
d:
	y = y + 1
	e = z
	goto q
s:
	U = f
	goto t
x:
	j = j + 60
	L = L + -1
	goto w
e:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[3]))), 0, 4)))
	aD = Fn3224(m, r, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(A+36)), 0, 4))) = 0
		goto c
	}
	aF = *I(p.Add(a, u(l0)))
	aG = *I(p.Add(a, v(u(l0))+560))
	X = Fn3352(m, aF, r, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if X != 0 {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A+36)), 0, 4))) = 0
y:
	Fn3351(m, X)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var at, au, av, y, r, aw, cZ, g4, c0, g5, g6, P, aa, ad, ax, ay i
	var ae, g7, g8, az, g9, ha, aA, hb, hc, aB, c1, hd, he, Q, k, s i
	var c2, aC, c3, c4, hf, c5, aD, c6, c7, hg, hh, aE, l, t, c8, aF i
	var c9, da, hi, db, aG, dc, dd, hj, hk, aH, hl, hm, hn, ho, hp, hq i
	var hr, hs, af, g, de, h, b, df, dg, dh, aI, aJ, di, dj, aK, aL i
	var aM, dk, dl, aN, aO, aP, aQ, dm, dn, aR, aS, aT, aU, aV, do, dp i
	var aW, aX, aY, aZ, a0, a1, dq, dr, a2, a3, a4, a5, a6, a7, a8, ds i
	var dt, a9, ba, bb, bc, bd, be, du, dv, bf, bg, bh, bi, bj, dw, dx i
	var bk, bl, bm, bn, dy, dz, bo, bp, bq, dA, dB, br, bs, dC, dD, bt i
	var dE, dF, dG, dH, bu, bv, dI, dJ, bw, bx, by, dK, dL, bz, bA, bB i
	var bC, dM, dN, bD, bE, bF, bG, bH, dO, dP, bI, bJ, bK, bL, bM, bN i
	var dQ, dR, bO, bP, bQ, bR, bS, bT, bU, dS, dT, bV, bW, bX, bY, bZ i
	var b0, dU, dV, b1, b2, b3, b4, b5, dW, dX, b6, b7, b8, b9, dY, dZ i
	var ca, cb, cc, d0, d1, cd, ce, d2, d3, cf, d4, R, cg, z, w, ch i
	var d5, ht, d6, hu, hv, S, ab, ag, ci, cj, ah, hw, hx, ck, hy, hz i
	var cl, hA, hB, cm, d7, hC, hD, d8, d9, ea, cn, ai, T, aj, q, eb i
	var ec, ed, n, ee, ef, eg, co, A, x, cp, eh, hE, ei, hF, hG, V i
	var ac, ak, cq, cr, al, hH, hI, cs, hJ, hK, ct, hL, hM, cu, ej, hN i
	var hO, ek, o, el, am, B, C, D, cv, W, cw, cx, cy, cz, cA, E i
	var F, G, an, cB, ao, X, em, en, eo, ep, eq, er, es, et, eu, cC i
	var ev, cD, ew, cE, ex, cF, ey, cG, ez, cH, eA, H, J, K, cI, Y i
	var cJ, cK, cL, cM, eB, eC, eD, eE, L, N, O, cN, Z, cO, cP, cQ i
	var cR, eF, eG, cS, eH, eI, ap, hP, eJ i
	var hQ, hR, eK, hS, hT, hU, hV, c, eL, e, eM, hW, hX, eN, hY, hZ j
	var eO, h0, h1, eP, h2, h3, eQ, h4, h5, eR, h6, h7, eS, h8, h9, eT j
	var ia, ib, eU, ic, id, eV, ie, ig, eW, ih, ii, eX, ij, ik, eY, il j
	var im, eZ, in, io, e0, ip, iq, e1, ir, is, e2, it, iu, e3, iv, iw j
	var e4, ix, iy, e5, iz, iA, e6, iB, iC, e7, iD, iE, e8, iF, iG, e9 j
	var iH, iI, fa, iJ, iK, fb, iL, iM, fc, iN, iO, fd, iP, iQ, fe, iR j
	var iS, ff, iT, iU, fg, iV, iW, fh, iX, iY, fi, iZ, i0, fj, i1, i2 j
	var fk, i3, i4, fl, i5, i6, fm, i7, i8, fn, i9, ja, fo, jb, jc, fp j
	var jd, je, fq, jf, jg, fr, jh, ji, fs, jj, jk, ft, jl, jm, fu, jn j
	var jo, fv, jp, jq, fw, jr, js, fx, jt, ju, fy, jv, jw, fz, jx, jy j
	var fA, jz, jA, fB, jB, jC, fC, jD, jE, fD, jF, jG, fE, jH, jI, fF j
	var jJ, jK, fG, jL, jM, fH, jN, jO, fI, jP, jQ, fJ, jR, jS, fK, jT j
	var jU, fL, jV, jW, fM, jX, jY, jZ, j0, d, fN, f, fO, j1, j2, fP j
	var j3, j4, fQ, j5, j6, fR, j7, j8, fS, j9, ka, fT, kb, kc, fU, kd j
	var ke, fV, kf, kg, fW, kh, ki, fX, kj, kk, fY, kl, km, fZ, kn, ko j
	var f0, kp, kq, f1, kr, ks, f2, kt, ku, f3, kv, kw, f4, kx, ky, f5 j
	var kz, kA, f6, kB, kC, f7, kD, kE, f8, kF, kG, f9, kH, kI, ga, kJ j
	var kK, gb, kL, kM, gc, kN, kO, gd, kP, kQ, ge, kR, kS, gf, kT, kU j
	var gg, kV, kW, gh, kX, kY, gi, kZ, k0, gj, k1, k2, gk, k3, k4, gl j
	var k5, k6, gm, k7, k8, gn, k9, la, gp, lb, lc, gq, ld, le, gr, lf j
	var lg, gs, lh, li, gt, lj, lk, gu, ll, lm, gv, ln, lo, gw, lp, lq j
	var gx, lr, ls, gy, lt, lu, gz, lv, lw, gA, lx, ly, gB, lz, lA, gC j
	var lB, lC, gD, lD, lE, gE, lF, lG, gF, lH, lI, gG, lJ, lK, gH, lL j
	var lM, gI, lN, lO, gJ, lP, lQ, gK, lR, lS, gL, lT, lU, gM, lV, lW j
	var gN, lX, lY, gO, cT, cU, lZ, l7, gP, l8, l9, gQ, ma, mb, aq, gR j
	var mc, md, gS, me, mf, gT, cV, cW, mg, mh, gU, mi, mj, gV, mk, ml j
	var ar, gW, mm, mn, gX, mo, mp, gY, cX, cY, mq, mr, gZ, ms, mt, g0 j
	var mu, mv, as, g1, mw, mx, g2, my, mz, g3 j
	_, _, _, _, _, _, _, _, _, _, _ = g4, hl, hm, hn, ho, hp, hq, hr, hs, ht, hE
	if 7 < l3 {
		goto o
	}
	at = l4 + l3
	au = l5 + l3
	if at < au {
		goto p
	}
	av = au
	y = l1
	r = at
	aw = l2
q:
	cZ = 0
	if cZ < av {
		goto r
	}
	g4 = Fn1426(m, l0, y, r, 0)
	a = m.M
b:
	return
o:
	Q = l3 << 2
	k = l1 + Q
	s = l3 - l4
	if -1 < s {
		goto f
	}
	c2 = 2
	aC = l4<<(uint(c2)%32) - s<<(uint(c2)%32) + k + -4
	c3 = s + -1
s:
	c4 = c3 + 1
	if c4 == 0 {
		goto f
	}
	hf = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	if hf == 0 {
		aC = aC + -4
		c3 = c4
		goto s
	}
	aE = -1
g:
	l = l2 + Q
	t = l5 - l3
	if -1 < t {
		goto h
	}
	c8 = 2
	aF = l5<<(uint(c8)%32) - t<<(uint(c8)%32) + l2 + -4
	c9 = t + -1
t:
	da = c9 + 1
	if da == 0 {
		goto h
	}
	hi = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	if hi == 0 {
		aF = aF + -4
		c9 = da
		goto t
	}
	aH = -1
i:
	switch aE*3 + aH + 4 {
	case 0:
		goto u
	case 1, 2:
		goto v
	case 3, 4, 5, 6:
		goto w
	case 7, 8:
		goto x
	default:
		af = 1
	}
e:
	g = l3 << 1
	if l3 != 8 {
		goto y
	}
	de = g << 2
	h = l6 + de
	b = l6 + 32
	hQ = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))))
	hR = j(*U(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))))
	eK = hQ * hR
	*U(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = u(eK)
	hS = j(*U(p.Add(a, u(b))))
	hT = j(*U(p.Add(a, base.MemoryEA(m, v(u(l6)), 4, 4))))
	hU = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))))
	hV = j(*U(p.Add(a, u(l6))))
	c = 32
	eL = hU*hV + j(v(eK)>>(uint(c)%64))
	e = 4294967295
	eM = hS*hT + eL&e
	*U(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = u(eM)
	hW = j(*U(p.Add(a, u(b))))
	hX = j(*U(p.Add(a, base.MemoryEA(m, v(u(l6)), 8, 4))))
	df = base.I32_wrap_i64(j(v(eM) >> (uint(c) % 64)))
	dg = df + base.I32_wrap_i64(j(v(eL)>>(uint(c)%64)))
	eN = hW*hX + base.I64_extend_i32_u(dg)
	hY = j(*U(p.Add(a, v(u(b))+4)))
	hZ = j(*U(p.Add(a, v(u(l6))+4)))
	eO = eN&e + hY*hZ
	h0 = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))))
	h1 = j(*U(p.Add(a, u(l6))))
	eP = eO&e + h0*h1
	*U(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = u(eP)
	h2 = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))))
	h3 = j(*U(p.Add(a, u(l6))))
	dh = base.I32_wrap_i64(j(v(eN) >> (uint(c) % 64)))
	aI = dh + base.B2i32(u(dg) < u(df))
	aJ = aI + base.I32_wrap_i64(j(v(eO)>>(uint(c)%64)))
	di = aJ + base.I32_wrap_i64(j(v(eP)>>(uint(c)%64)))
	eQ = h2*h3 + base.I64_extend_i32_u(di)
	h4 = j(*U(p.Add(a, v(u(b))+8)))
	h5 = j(*U(p.Add(a, v(u(l6))+4)))
	eR = eQ&e + h4*h5
	h6 = j(*U(p.Add(a, v(u(b))+4)))
	h7 = j(*U(p.Add(a, v(u(l6))+8)))
	eS = eR&e + h6*h7
	h8 = j(*U(p.Add(a, u(b))))
	h9 = j(*U(p.Add(a, base.MemoryEA(m, v(u(l6)), 12, 4))))
	eT = eS&e + h8*h9
	*U(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = u(eT)
	ia = j(*U(p.Add(a, u(b))))
	ib = j(*U(p.Add(a, base.MemoryEA(m, v(u(l6)), 16, 4))))
	dj = base.B2i32(u(aJ) < u(aI)) + base.B2i32(u(aI) < u(dh)) + base.B2i32(u(di) < u(aJ))
	aK = dj + base.I32_wrap_i64(j(v(eQ)>>(uint(c)%64)))
	aL = aK + base.I32_wrap_i64(j(v(eR)>>(uint(c)%64)))
	aM = aL + base.I32_wrap_i64(j(v(eS)>>(uint(c)%64)))
	dk = aM + base.I32_wrap_i64(j(v(eT)>>(uint(c)%64)))
	eU = ia*ib + base.I64_extend_i32_u(dk)
	ic = j(*U(p.Add(a, v(u(b))+4)))
	id = j(*U(p.Add(a, v(u(l6))+12)))
	eV = eU&e + ic*id
	ie = j(*U(p.Add(a, v(u(b))+8)))
	ig = j(*U(p.Add(a, v(u(l6))+8)))
	eW = eV&e + ie*ig
	ih = j(*U(p.Add(a, v(u(b))+12)))
	ii = j(*U(p.Add(a, v(u(l6))+4)))
	eX = eW&e + ih*ii
	ij = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))))
	ik = j(*U(p.Add(a, u(l6))))
	eY = eX&e + ij*ik
	*U(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = u(eY)
	il = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))))
	im = j(*U(p.Add(a, u(l6))))
	dl = base.B2i32(u(aL) < u(aK)) + base.B2i32(u(aK) < u(dj)) + base.B2i32(u(aM) < u(aL)) + base.B2i32(u(dk) < u(aM))
	aN = dl + base.I32_wrap_i64(j(v(eU)>>(uint(c)%64)))
	aO = aN + base.I32_wrap_i64(j(v(eV)>>(uint(c)%64)))
	aP = aO + base.I32_wrap_i64(j(v(eW)>>(uint(c)%64)))
	aQ = aP + base.I32_wrap_i64(j(v(eX)>>(uint(c)%64)))
	dm = aQ + base.I32_wrap_i64(j(v(eY)>>(uint(c)%64)))
	eZ = il*im + base.I64_extend_i32_u(dm)
	in = j(*U(p.Add(a, v(u(b))+16)))
	io = j(*U(p.Add(a, v(u(l6))+4)))
	e0 = eZ&e + in*io
	ip = j(*U(p.Add(a, v(u(b))+12)))
	iq = j(*U(p.Add(a, v(u(l6))+8)))
	e1 = e0&e + ip*iq
	ir = j(*U(p.Add(a, v(u(b))+8)))
	is = j(*U(p.Add(a, v(u(l6))+12)))
	e2 = e1&e + ir*is
	it = j(*U(p.Add(a, v(u(b))+4)))
	iu = j(*U(p.Add(a, v(u(l6))+16)))
	e3 = e2&e + it*iu
	iv = j(*U(p.Add(a, u(b))))
	iw = j(*U(p.Add(a, base.MemoryEA(m, v(u(l6)), 20, 4))))
	e4 = e3&e + iv*iw
	*U(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4))) = u(e4)
	ix = j(*U(p.Add(a, u(b))))
	iy = j(*U(p.Add(a, base.MemoryEA(m, v(u(l6)), 24, 4))))
	dn = base.B2i32(u(aO) < u(aN)) + base.B2i32(u(aN) < u(dl)) + base.B2i32(u(aP) < u(aO)) + base.B2i32(u(aQ) < u(aP)) + base.B2i32(u(dm) < u(aQ))
	aR = dn + base.I32_wrap_i64(j(v(eZ)>>(uint(c)%64)))
	aS = aR + base.I32_wrap_i64(j(v(e0)>>(uint(c)%64)))
	aT = aS + base.I32_wrap_i64(j(v(e1)>>(uint(c)%64)))
	aU = aT + base.I32_wrap_i64(j(v(e2)>>(uint(c)%64)))
	aV = aU + base.I32_wrap_i64(j(v(e3)>>(uint(c)%64)))
	do = aV + base.I32_wrap_i64(j(v(e4)>>(uint(c)%64)))
	e5 = ix*iy + base.I64_extend_i32_u(do)
	iz = j(*U(p.Add(a, v(u(b))+4)))
	iA = j(*U(p.Add(a, v(u(l6))+20)))
	e6 = e5&e + iz*iA
	iB = j(*U(p.Add(a, v(u(b))+8)))
	iC = j(*U(p.Add(a, v(u(l6))+16)))
	e7 = e6&e + iB*iC
	iD = j(*U(p.Add(a, v(u(b))+12)))
	iE = j(*U(p.Add(a, v(u(l6))+12)))
	e8 = e7&e + iD*iE
	iF = j(*U(p.Add(a, v(u(b))+16)))
	iG = j(*U(p.Add(a, v(u(l6))+8)))
	e9 = e8&e + iF*iG
	iH = j(*U(p.Add(a, v(u(b))+20)))
	iI = j(*U(p.Add(a, v(u(l6))+4)))
	fa = e9&e + iH*iI
	iJ = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))))
	iK = j(*U(p.Add(a, u(l6))))
	fb = fa&e + iJ*iK
	*U(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4))) = u(fb)
	iL = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))))
	iM = j(*U(p.Add(a, u(l6))))
	dp = base.B2i32(u(aS) < u(aR)) + base.B2i32(u(aR) < u(dn)) + base.B2i32(u(aT) < u(aS)) + base.B2i32(u(aU) < u(aT)) + base.B2i32(u(aV) < u(aU)) + base.B2i32(u(do) < u(aV))
	aW = dp + base.I32_wrap_i64(j(v(e5)>>(uint(c)%64)))
	aX = aW + base.I32_wrap_i64(j(v(e6)>>(uint(c)%64)))
	aY = aX + base.I32_wrap_i64(j(v(e7)>>(uint(c)%64)))
	aZ = aY + base.I32_wrap_i64(j(v(e8)>>(uint(c)%64)))
	a0 = aZ + base.I32_wrap_i64(j(v(e9)>>(uint(c)%64)))
	a1 = a0 + base.I32_wrap_i64(j(v(fa)>>(uint(c)%64)))
	dq = a1 + base.I32_wrap_i64(j(v(fb)>>(uint(c)%64)))
	fc = iL*iM + base.I64_extend_i32_u(dq)
	iN = j(*U(p.Add(a, v(u(b))+24)))
	iO = j(*U(p.Add(a, v(u(l6))+4)))
	fd = fc&e + iN*iO
	iP = j(*U(p.Add(a, v(u(b))+20)))
	iQ = j(*U(p.Add(a, v(u(l6))+8)))
	fe = fd&e + iP*iQ
	iR = j(*U(p.Add(a, v(u(b))+16)))
	iS = j(*U(p.Add(a, v(u(l6))+12)))
	ff = fe&e + iR*iS
	iT = j(*U(p.Add(a, v(u(b))+12)))
	iU = j(*U(p.Add(a, v(u(l6))+16)))
	fg = ff&e + iT*iU
	iV = j(*U(p.Add(a, v(u(b))+8)))
	iW = j(*U(p.Add(a, v(u(l6))+20)))
	fh = fg&e + iV*iW
	iX = j(*U(p.Add(a, v(u(b))+4)))
	iY = j(*U(p.Add(a, v(u(l6))+24)))
	fi = fh&e + iX*iY
	iZ = j(*U(p.Add(a, u(b))))
	i0 = j(*U(p.Add(a, base.MemoryEA(m, v(u(l6)), 28, 4))))
	fj = fi&e + iZ*i0
	*U(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4))) = u(fj)
	i1 = j(*U(p.Add(a, v(u(b))+4)))
	i2 = j(*U(p.Add(a, v(u(l6))+28)))
	dr = base.B2i32(u(aX) < u(aW)) + base.B2i32(u(aW) < u(dp)) + base.B2i32(u(aY) < u(aX)) + base.B2i32(u(aZ) < u(aY)) + base.B2i32(u(a0) < u(aZ)) + base.B2i32(u(a1) < u(a0)) + base.B2i32(u(dq) < u(a1))
	a2 = dr + base.I32_wrap_i64(j(v(fc)>>(uint(c)%64)))
	a3 = a2 + base.I32_wrap_i64(j(v(fd)>>(uint(c)%64)))
	a4 = a3 + base.I32_wrap_i64(j(v(fe)>>(uint(c)%64)))
	a5 = a4 + base.I32_wrap_i64(j(v(ff)>>(uint(c)%64)))
	a6 = a5 + base.I32_wrap_i64(j(v(fg)>>(uint(c)%64)))
	a7 = a6 + base.I32_wrap_i64(j(v(fh)>>(uint(c)%64)))
	a8 = a7 + base.I32_wrap_i64(j(v(fi)>>(uint(c)%64)))
	ds = a8 + base.I32_wrap_i64(j(v(fj)>>(uint(c)%64)))
	fk = i1*i2 + base.I64_extend_i32_u(ds)
	i3 = j(*U(p.Add(a, v(u(b))+8)))
	i4 = j(*U(p.Add(a, v(u(l6))+24)))
	fl = fk&e + i3*i4
	i5 = j(*U(p.Add(a, v(u(b))+12)))
	i6 = j(*U(p.Add(a, v(u(l6))+20)))
	fm = fl&e + i5*i6
	i7 = j(*U(p.Add(a, v(u(b))+16)))
	i8 = j(*U(p.Add(a, v(u(l6))+16)))
	fn = fm&e + i7*i8
	i9 = j(*U(p.Add(a, v(u(b))+20)))
	ja = j(*U(p.Add(a, v(u(l6))+12)))
	fo = fn&e + i9*ja
	jb = j(*U(p.Add(a, v(u(b))+24)))
	jc = j(*U(p.Add(a, v(u(l6))+8)))
	fp = fo&e + jb*jc
	jd = j(*U(p.Add(a, v(u(b))+28)))
	je = j(*U(p.Add(a, v(u(l6))+4)))
	fq = fp&e + jd*je
	*U(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4))) = u(fq)
	jf = j(*U(p.Add(a, v(u(b))+28)))
	jg = j(*U(p.Add(a, v(u(l6))+8)))
	dt = base.B2i32(u(a3) < u(a2)) + base.B2i32(u(a2) < u(dr)) + base.B2i32(u(a4) < u(a3)) + base.B2i32(u(a5) < u(a4)) + base.B2i32(u(a6) < u(a5)) + base.B2i32(u(a7) < u(a6)) + base.B2i32(u(a8) < u(a7)) + base.B2i32(u(ds) < u(a8))
	a9 = dt + base.I32_wrap_i64(j(v(fk)>>(uint(c)%64)))
	ba = a9 + base.I32_wrap_i64(j(v(fl)>>(uint(c)%64)))
	bb = ba + base.I32_wrap_i64(j(v(fm)>>(uint(c)%64)))
	bc = bb + base.I32_wrap_i64(j(v(fn)>>(uint(c)%64)))
	bd = bc + base.I32_wrap_i64(j(v(fo)>>(uint(c)%64)))
	be = bd + base.I32_wrap_i64(j(v(fp)>>(uint(c)%64)))
	du = be + base.I32_wrap_i64(j(v(fq)>>(uint(c)%64)))
	fr = jf*jg + base.I64_extend_i32_u(du)
	jh = j(*U(p.Add(a, v(u(b))+24)))
	ji = j(*U(p.Add(a, v(u(l6))+12)))
	fs = fr&e + jh*ji
	jj = j(*U(p.Add(a, v(u(b))+20)))
	jk = j(*U(p.Add(a, v(u(l6))+16)))
	ft = fs&e + jj*jk
	jl = j(*U(p.Add(a, v(u(b))+16)))
	jm = j(*U(p.Add(a, v(u(l6))+20)))
	fu = ft&e + jl*jm
	jn = j(*U(p.Add(a, v(u(b))+12)))
	jo = j(*U(p.Add(a, v(u(l6))+24)))
	fv = fu&e + jn*jo
	jp = j(*U(p.Add(a, v(u(b))+8)))
	jq = j(*U(p.Add(a, v(u(l6))+28)))
	fw = fv&e + jp*jq
	*U(p.Add(a, base.MemoryEA(m, v(u(h)), 36, 4))) = u(fw)
	jr = j(*U(p.Add(a, v(u(b))+12)))
	js = j(*U(p.Add(a, v(u(l6))+28)))
	dv = base.B2i32(u(ba) < u(a9)) + base.B2i32(u(a9) < u(dt)) + base.B2i32(u(bb) < u(ba)) + base.B2i32(u(bc) < u(bb)) + base.B2i32(u(bd) < u(bc)) + base.B2i32(u(be) < u(bd)) + base.B2i32(u(du) < u(be))
	bf = dv + base.I32_wrap_i64(j(v(fr)>>(uint(c)%64)))
	bg = bf + base.I32_wrap_i64(j(v(fs)>>(uint(c)%64)))
	bh = bg + base.I32_wrap_i64(j(v(ft)>>(uint(c)%64)))
	bi = bh + base.I32_wrap_i64(j(v(fu)>>(uint(c)%64)))
	bj = bi + base.I32_wrap_i64(j(v(fv)>>(uint(c)%64)))
	dw = bj + base.I32_wrap_i64(j(v(fw)>>(uint(c)%64)))
	fx = jr*js + base.I64_extend_i32_u(dw)
	jt = j(*U(p.Add(a, v(u(b))+16)))
	ju = j(*U(p.Add(a, v(u(l6))+24)))
	fy = fx&e + jt*ju
	jv = j(*U(p.Add(a, v(u(b))+20)))
	jw = j(*U(p.Add(a, v(u(l6))+20)))
	fz = fy&e + jv*jw
	jx = j(*U(p.Add(a, v(u(b))+24)))
	jy = j(*U(p.Add(a, v(u(l6))+16)))
	fA = fz&e + jx*jy
	jz = j(*U(p.Add(a, v(u(b))+28)))
	jA = j(*U(p.Add(a, v(u(l6))+12)))
	fB = fA&e + jz*jA
	*U(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4))) = u(fB)
	jB = j(*U(p.Add(a, v(u(b))+28)))
	jC = j(*U(p.Add(a, v(u(l6))+16)))
	dx = base.B2i32(u(bg) < u(bf)) + base.B2i32(u(bf) < u(dv)) + base.B2i32(u(bh) < u(bg)) + base.B2i32(u(bi) < u(bh)) + base.B2i32(u(bj) < u(bi)) + base.B2i32(u(dw) < u(bj))
	bk = dx + base.I32_wrap_i64(j(v(fx)>>(uint(c)%64)))
	bl = bk + base.I32_wrap_i64(j(v(fy)>>(uint(c)%64)))
	bm = bl + base.I32_wrap_i64(j(v(fz)>>(uint(c)%64)))
	bn = bm + base.I32_wrap_i64(j(v(fA)>>(uint(c)%64)))
	dy = bn + base.I32_wrap_i64(j(v(fB)>>(uint(c)%64)))
	fC = jB*jC + base.I64_extend_i32_u(dy)
	jD = j(*U(p.Add(a, v(u(b))+24)))
	jE = j(*U(p.Add(a, v(u(l6))+20)))
	fD = fC&e + jD*jE
	jF = j(*U(p.Add(a, v(u(b))+20)))
	jG = j(*U(p.Add(a, v(u(l6))+24)))
	fE = fD&e + jF*jG
	jH = j(*U(p.Add(a, v(u(b))+16)))
	jI = j(*U(p.Add(a, v(u(l6))+28)))
	fF = fE&e + jH*jI
	*U(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 4))) = u(fF)
	jJ = j(*U(p.Add(a, v(u(b))+20)))
	jK = j(*U(p.Add(a, v(u(l6))+28)))
	dz = base.B2i32(u(bl) < u(bk)) + base.B2i32(u(bk) < u(dx)) + base.B2i32(u(bm) < u(bl)) + base.B2i32(u(bn) < u(bm)) + base.B2i32(u(dy) < u(bn))
	bo = dz + base.I32_wrap_i64(j(v(fC)>>(uint(c)%64)))
	bp = bo + base.I32_wrap_i64(j(v(fD)>>(uint(c)%64)))
	bq = bp + base.I32_wrap_i64(j(v(fE)>>(uint(c)%64)))
	dA = bq + base.I32_wrap_i64(j(v(fF)>>(uint(c)%64)))
	fG = jJ*jK + base.I64_extend_i32_u(dA)
	jL = j(*U(p.Add(a, v(u(b))+24)))
	jM = j(*U(p.Add(a, v(u(l6))+24)))
	fH = fG&e + jL*jM
	jN = j(*U(p.Add(a, v(u(b))+28)))
	jO = j(*U(p.Add(a, v(u(l6))+20)))
	fI = fH&e + jN*jO
	*U(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 4))) = u(fI)
	jP = j(*U(p.Add(a, v(u(b))+28)))
	jQ = j(*U(p.Add(a, v(u(l6))+24)))
	dB = base.B2i32(u(bp) < u(bo)) + base.B2i32(u(bo) < u(dz)) + base.B2i32(u(bq) < u(bp)) + base.B2i32(u(dA) < u(bq))
	br = dB + base.I32_wrap_i64(j(v(fG)>>(uint(c)%64)))
	bs = br + base.I32_wrap_i64(j(v(fH)>>(uint(c)%64)))
	dC = bs + base.I32_wrap_i64(j(v(fI)>>(uint(c)%64)))
	fJ = jP*jQ + base.I64_extend_i32_u(dC)
	jR = j(*U(p.Add(a, v(u(b))+24)))
	jS = j(*U(p.Add(a, v(u(l6))+28)))
	fK = fJ&e + jR*jS
	*U(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4))) = u(fK)
	jT = j(*U(p.Add(a, v(u(b))+28)))
	jU = j(*U(p.Add(a, v(u(l6))+28)))
	dD = base.B2i32(u(bs) < u(br)) + base.B2i32(u(br) < u(dB)) + base.B2i32(u(dC) < u(bs))
	bt = dD + base.I32_wrap_i64(j(v(fJ)>>(uint(c)%64)))
	dE = bt + base.I32_wrap_i64(j(v(fK)>>(uint(c)%64)))
	fL = jT*jU + base.I64_extend_i32_u(dE)
	*U(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 4))) = u(fL)
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 60, 4))) = base.B2i32(u(dE) < u(bt)) + base.B2i32(u(bt) < u(dD)) + base.I32_wrap_i64(j(v(fL)>>(uint(c)%64)))
	jV = j(*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))))
	jW = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))))
	fM = jV * jW
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = u(fM)
	jX = j(*U(p.Add(a, u(l2))))
	jY = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))))
	jZ = j(*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))))
	j0 = j(*U(p.Add(a, u(l1))))
	d = 32
	fN = jZ*j0 + j(v(fM)>>(uint(d)%64))
	f = 4294967295
	fO = jX*jY + fN&f
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = u(fO)
	j1 = j(*U(p.Add(a, u(l2))))
	j2 = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))))
	dF = base.I32_wrap_i64(j(v(fO) >> (uint(d) % 64)))
	dG = dF + base.I32_wrap_i64(j(v(fN)>>(uint(d)%64)))
	fP = j1*j2 + base.I64_extend_i32_u(dG)
	j3 = j(*U(p.Add(a, v(u(l2))+4)))
	j4 = j(*U(p.Add(a, v(u(l1))+4)))
	fQ = fP&f + j3*j4
	j5 = j(*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))))
	j6 = j(*U(p.Add(a, u(l1))))
	fR = fQ&f + j5*j6
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = u(fR)
	j7 = j(*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4))))
	j8 = j(*U(p.Add(a, u(l1))))
	dH = base.I32_wrap_i64(j(v(fP) >> (uint(d) % 64)))
	bu = dH + base.B2i32(u(dG) < u(dF))
	bv = bu + base.I32_wrap_i64(j(v(fQ)>>(uint(d)%64)))
	dI = bv + base.I32_wrap_i64(j(v(fR)>>(uint(d)%64)))
	fS = j7*j8 + base.I64_extend_i32_u(dI)
	j9 = j(*U(p.Add(a, v(u(l2))+8)))
	ka = j(*U(p.Add(a, v(u(l1))+4)))
	fT = fS&f + j9*ka
	kb = j(*U(p.Add(a, v(u(l2))+4)))
	kc = j(*U(p.Add(a, v(u(l1))+8)))
	fU = fT&f + kb*kc
	kd = j(*U(p.Add(a, u(l2))))
	ke = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))))
	fV = fU&f + kd*ke
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = u(fV)
	kf = j(*U(p.Add(a, u(l2))))
	kg = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))))
	dJ = base.B2i32(u(bv) < u(bu)) + base.B2i32(u(bu) < u(dH)) + base.B2i32(u(dI) < u(bv))
	bw = dJ + base.I32_wrap_i64(j(v(fS)>>(uint(d)%64)))
	bx = bw + base.I32_wrap_i64(j(v(fT)>>(uint(d)%64)))
	by = bx + base.I32_wrap_i64(j(v(fU)>>(uint(d)%64)))
	dK = by + base.I32_wrap_i64(j(v(fV)>>(uint(d)%64)))
	fW = kf*kg + base.I64_extend_i32_u(dK)
	kh = j(*U(p.Add(a, v(u(l2))+4)))
	ki = j(*U(p.Add(a, v(u(l1))+12)))
	fX = fW&f + kh*ki
	kj = j(*U(p.Add(a, v(u(l2))+8)))
	kk = j(*U(p.Add(a, v(u(l1))+8)))
	fY = fX&f + kj*kk
	kl = j(*U(p.Add(a, v(u(l2))+12)))
	km = j(*U(p.Add(a, v(u(l1))+4)))
	fZ = fY&f + kl*km
	kn = j(*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))))
	ko = j(*U(p.Add(a, u(l1))))
	f0 = fZ&f + kn*ko
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = u(f0)
	kp = j(*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))))
	kq = j(*U(p.Add(a, u(l1))))
	dL = base.B2i32(u(bx) < u(bw)) + base.B2i32(u(bw) < u(dJ)) + base.B2i32(u(by) < u(bx)) + base.B2i32(u(dK) < u(by))
	bz = dL + base.I32_wrap_i64(j(v(fW)>>(uint(d)%64)))
	bA = bz + base.I32_wrap_i64(j(v(fX)>>(uint(d)%64)))
	bB = bA + base.I32_wrap_i64(j(v(fY)>>(uint(d)%64)))
	bC = bB + base.I32_wrap_i64(j(v(fZ)>>(uint(d)%64)))
	dM = bC + base.I32_wrap_i64(j(v(f0)>>(uint(d)%64)))
	f1 = kp*kq + base.I64_extend_i32_u(dM)
	kr = j(*U(p.Add(a, v(u(l2))+16)))
	ks = j(*U(p.Add(a, v(u(l1))+4)))
	f2 = f1&f + kr*ks
	kt = j(*U(p.Add(a, v(u(l2))+12)))
	ku = j(*U(p.Add(a, v(u(l1))+8)))
	f3 = f2&f + kt*ku
	kv = j(*U(p.Add(a, v(u(l2))+8)))
	kw = j(*U(p.Add(a, v(u(l1))+12)))
	f4 = f3&f + kv*kw
	kx = j(*U(p.Add(a, v(u(l2))+4)))
	ky = j(*U(p.Add(a, v(u(l1))+16)))
	f5 = f4&f + kx*ky
	kz = j(*U(p.Add(a, u(l2))))
	kA = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))))
	f6 = f5&f + kz*kA
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = u(f6)
	kB = j(*U(p.Add(a, u(l2))))
	kC = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	dN = base.B2i32(u(bA) < u(bz)) + base.B2i32(u(bz) < u(dL)) + base.B2i32(u(bB) < u(bA)) + base.B2i32(u(bC) < u(bB)) + base.B2i32(u(dM) < u(bC))
	bD = dN + base.I32_wrap_i64(j(v(f1)>>(uint(d)%64)))
	bE = bD + base.I32_wrap_i64(j(v(f2)>>(uint(d)%64)))
	bF = bE + base.I32_wrap_i64(j(v(f3)>>(uint(d)%64)))
	bG = bF + base.I32_wrap_i64(j(v(f4)>>(uint(d)%64)))
	bH = bG + base.I32_wrap_i64(j(v(f5)>>(uint(d)%64)))
	dO = bH + base.I32_wrap_i64(j(v(f6)>>(uint(d)%64)))
	f7 = kB*kC + base.I64_extend_i32_u(dO)
	kD = j(*U(p.Add(a, v(u(l2))+4)))
	kE = j(*U(p.Add(a, v(u(l1))+20)))
	f8 = f7&f + kD*kE
	kF = j(*U(p.Add(a, v(u(l2))+8)))
	kG = j(*U(p.Add(a, v(u(l1))+16)))
	f9 = f8&f + kF*kG
	kH = j(*U(p.Add(a, v(u(l2))+12)))
	kI = j(*U(p.Add(a, v(u(l1))+12)))
	ga = f9&f + kH*kI
	kJ = j(*U(p.Add(a, v(u(l2))+16)))
	kK = j(*U(p.Add(a, v(u(l1))+8)))
	gb = ga&f + kJ*kK
	kL = j(*U(p.Add(a, v(u(l2))+20)))
	kM = j(*U(p.Add(a, v(u(l1))+4)))
	gc = gb&f + kL*kM
	kN = j(*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))))
	kO = j(*U(p.Add(a, u(l1))))
	gd = gc&f + kN*kO
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = u(gd)
	kP = j(*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4))))
	kQ = j(*U(p.Add(a, u(l1))))
	dP = base.B2i32(u(bE) < u(bD)) + base.B2i32(u(bD) < u(dN)) + base.B2i32(u(bF) < u(bE)) + base.B2i32(u(bG) < u(bF)) + base.B2i32(u(bH) < u(bG)) + base.B2i32(u(dO) < u(bH))
	bI = dP + base.I32_wrap_i64(j(v(f7)>>(uint(d)%64)))
	bJ = bI + base.I32_wrap_i64(j(v(f8)>>(uint(d)%64)))
	bK = bJ + base.I32_wrap_i64(j(v(f9)>>(uint(d)%64)))
	bL = bK + base.I32_wrap_i64(j(v(ga)>>(uint(d)%64)))
	bM = bL + base.I32_wrap_i64(j(v(gb)>>(uint(d)%64)))
	bN = bM + base.I32_wrap_i64(j(v(gc)>>(uint(d)%64)))
	dQ = bN + base.I32_wrap_i64(j(v(gd)>>(uint(d)%64)))
	ge = kP*kQ + base.I64_extend_i32_u(dQ)
	kR = j(*U(p.Add(a, v(u(l2))+24)))
	kS = j(*U(p.Add(a, v(u(l1))+4)))
	gf = ge&f + kR*kS
	kT = j(*U(p.Add(a, v(u(l2))+20)))
	kU = j(*U(p.Add(a, v(u(l1))+8)))
	gg = gf&f + kT*kU
	kV = j(*U(p.Add(a, v(u(l2))+16)))
	kW = j(*U(p.Add(a, v(u(l1))+12)))
	gh = gg&f + kV*kW
	kX = j(*U(p.Add(a, v(u(l2))+12)))
	kY = j(*U(p.Add(a, v(u(l1))+16)))
	gi = gh&f + kX*kY
	kZ = j(*U(p.Add(a, v(u(l2))+8)))
	k0 = j(*U(p.Add(a, v(u(l1))+20)))
	gj = gi&f + kZ*k0
	k1 = j(*U(p.Add(a, v(u(l2))+4)))
	k2 = j(*U(p.Add(a, v(u(l1))+24)))
	gk = gj&f + k1*k2
	k3 = j(*U(p.Add(a, u(l2))))
	k4 = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))))
	gl = gk&f + k3*k4
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = u(gl)
	k5 = j(*U(p.Add(a, v(u(l2))+4)))
	k6 = j(*U(p.Add(a, v(u(l1))+28)))
	dR = base.B2i32(u(bJ) < u(bI)) + base.B2i32(u(bI) < u(dP)) + base.B2i32(u(bK) < u(bJ)) + base.B2i32(u(bL) < u(bK)) + base.B2i32(u(bM) < u(bL)) + base.B2i32(u(bN) < u(bM)) + base.B2i32(u(dQ) < u(bN))
	bO = dR + base.I32_wrap_i64(j(v(ge)>>(uint(d)%64)))
	bP = bO + base.I32_wrap_i64(j(v(gf)>>(uint(d)%64)))
	bQ = bP + base.I32_wrap_i64(j(v(gg)>>(uint(d)%64)))
	bR = bQ + base.I32_wrap_i64(j(v(gh)>>(uint(d)%64)))
	bS = bR + base.I32_wrap_i64(j(v(gi)>>(uint(d)%64)))
	bT = bS + base.I32_wrap_i64(j(v(gj)>>(uint(d)%64)))
	bU = bT + base.I32_wrap_i64(j(v(gk)>>(uint(d)%64)))
	dS = bU + base.I32_wrap_i64(j(v(gl)>>(uint(d)%64)))
	gm = k5*k6 + base.I64_extend_i32_u(dS)
	k7 = j(*U(p.Add(a, v(u(l2))+8)))
	k8 = j(*U(p.Add(a, v(u(l1))+24)))
	gn = gm&f + k7*k8
	k9 = j(*U(p.Add(a, v(u(l2))+12)))
	la = j(*U(p.Add(a, v(u(l1))+20)))
	gp = gn&f + k9*la
	lb = j(*U(p.Add(a, v(u(l2))+16)))
	lc = j(*U(p.Add(a, v(u(l1))+16)))
	gq = gp&f + lb*lc
	ld = j(*U(p.Add(a, v(u(l2))+20)))
	le = j(*U(p.Add(a, v(u(l1))+12)))
	gr = gq&f + ld*le
	lf = j(*U(p.Add(a, v(u(l2))+24)))
	lg = j(*U(p.Add(a, v(u(l1))+8)))
	gs = gr&f + lf*lg
	lh = j(*U(p.Add(a, v(u(l2))+28)))
	li = j(*U(p.Add(a, v(u(l1))+4)))
	gt = gs&f + lh*li
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = u(gt)
	lj = j(*U(p.Add(a, v(u(l2))+28)))
	lk = j(*U(p.Add(a, v(u(l1))+8)))
	dT = base.B2i32(u(bP) < u(bO)) + base.B2i32(u(bO) < u(dR)) + base.B2i32(u(bQ) < u(bP)) + base.B2i32(u(bR) < u(bQ)) + base.B2i32(u(bS) < u(bR)) + base.B2i32(u(bT) < u(bS)) + base.B2i32(u(bU) < u(bT)) + base.B2i32(u(dS) < u(bU))
	bV = dT + base.I32_wrap_i64(j(v(gm)>>(uint(d)%64)))
	bW = bV + base.I32_wrap_i64(j(v(gn)>>(uint(d)%64)))
	bX = bW + base.I32_wrap_i64(j(v(gp)>>(uint(d)%64)))
	bY = bX + base.I32_wrap_i64(j(v(gq)>>(uint(d)%64)))
	bZ = bY + base.I32_wrap_i64(j(v(gr)>>(uint(d)%64)))
	b0 = bZ + base.I32_wrap_i64(j(v(gs)>>(uint(d)%64)))
	dU = b0 + base.I32_wrap_i64(j(v(gt)>>(uint(d)%64)))
	gu = lj*lk + base.I64_extend_i32_u(dU)
	ll = j(*U(p.Add(a, v(u(l2))+24)))
	lm = j(*U(p.Add(a, v(u(l1))+12)))
	gv = gu&f + ll*lm
	ln = j(*U(p.Add(a, v(u(l2))+20)))
	lo = j(*U(p.Add(a, v(u(l1))+16)))
	gw = gv&f + ln*lo
	lp = j(*U(p.Add(a, v(u(l2))+16)))
	lq = j(*U(p.Add(a, v(u(l1))+20)))
	gx = gw&f + lp*lq
	lr = j(*U(p.Add(a, v(u(l2))+12)))
	ls = j(*U(p.Add(a, v(u(l1))+24)))
	gy = gx&f + lr*ls
	lt = j(*U(p.Add(a, v(u(l2))+8)))
	lu = j(*U(p.Add(a, v(u(l1))+28)))
	gz = gy&f + lt*lu
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = u(gz)
	lv = j(*U(p.Add(a, v(u(l2))+12)))
	lw = j(*U(p.Add(a, v(u(l1))+28)))
	dV = base.B2i32(u(bW) < u(bV)) + base.B2i32(u(bV) < u(dT)) + base.B2i32(u(bX) < u(bW)) + base.B2i32(u(bY) < u(bX)) + base.B2i32(u(bZ) < u(bY)) + base.B2i32(u(b0) < u(bZ)) + base.B2i32(u(dU) < u(b0))
	b1 = dV + base.I32_wrap_i64(j(v(gu)>>(uint(d)%64)))
	b2 = b1 + base.I32_wrap_i64(j(v(gv)>>(uint(d)%64)))
	b3 = b2 + base.I32_wrap_i64(j(v(gw)>>(uint(d)%64)))
	b4 = b3 + base.I32_wrap_i64(j(v(gx)>>(uint(d)%64)))
	b5 = b4 + base.I32_wrap_i64(j(v(gy)>>(uint(d)%64)))
	dW = b5 + base.I32_wrap_i64(j(v(gz)>>(uint(d)%64)))
	gA = lv*lw + base.I64_extend_i32_u(dW)
	lx = j(*U(p.Add(a, v(u(l2))+16)))
	ly = j(*U(p.Add(a, v(u(l1))+24)))
	gB = gA&f + lx*ly
	lz = j(*U(p.Add(a, v(u(l2))+20)))
	lA = j(*U(p.Add(a, v(u(l1))+20)))
	gC = gB&f + lz*lA
	lB = j(*U(p.Add(a, v(u(l2))+24)))
	lC = j(*U(p.Add(a, v(u(l1))+16)))
	gD = gC&f + lB*lC
	lD = j(*U(p.Add(a, v(u(l2))+28)))
	lE = j(*U(p.Add(a, v(u(l1))+12)))
	gE = gD&f + lD*lE
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = u(gE)
	lF = j(*U(p.Add(a, v(u(l2))+28)))
	lG = j(*U(p.Add(a, v(u(l1))+16)))
	dX = base.B2i32(u(b2) < u(b1)) + base.B2i32(u(b1) < u(dV)) + base.B2i32(u(b3) < u(b2)) + base.B2i32(u(b4) < u(b3)) + base.B2i32(u(b5) < u(b4)) + base.B2i32(u(dW) < u(b5))
	b6 = dX + base.I32_wrap_i64(j(v(gA)>>(uint(d)%64)))
	b7 = b6 + base.I32_wrap_i64(j(v(gB)>>(uint(d)%64)))
	b8 = b7 + base.I32_wrap_i64(j(v(gC)>>(uint(d)%64)))
	b9 = b8 + base.I32_wrap_i64(j(v(gD)>>(uint(d)%64)))
	dY = b9 + base.I32_wrap_i64(j(v(gE)>>(uint(d)%64)))
	gF = lF*lG + base.I64_extend_i32_u(dY)
	lH = j(*U(p.Add(a, v(u(l2))+24)))
	lI = j(*U(p.Add(a, v(u(l1))+20)))
	gG = gF&f + lH*lI
	lJ = j(*U(p.Add(a, v(u(l2))+20)))
	lK = j(*U(p.Add(a, v(u(l1))+24)))
	gH = gG&f + lJ*lK
	lL = j(*U(p.Add(a, v(u(l2))+16)))
	lM = j(*U(p.Add(a, v(u(l1))+28)))
	gI = gH&f + lL*lM
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = u(gI)
	lN = j(*U(p.Add(a, v(u(l2))+20)))
	lO = j(*U(p.Add(a, v(u(l1))+28)))
	dZ = base.B2i32(u(b7) < u(b6)) + base.B2i32(u(b6) < u(dX)) + base.B2i32(u(b8) < u(b7)) + base.B2i32(u(b9) < u(b8)) + base.B2i32(u(dY) < u(b9))
	ca = dZ + base.I32_wrap_i64(j(v(gF)>>(uint(d)%64)))
	cb = ca + base.I32_wrap_i64(j(v(gG)>>(uint(d)%64)))
	cc = cb + base.I32_wrap_i64(j(v(gH)>>(uint(d)%64)))
	d0 = cc + base.I32_wrap_i64(j(v(gI)>>(uint(d)%64)))
	gJ = lN*lO + base.I64_extend_i32_u(d0)
	lP = j(*U(p.Add(a, v(u(l2))+24)))
	lQ = j(*U(p.Add(a, v(u(l1))+24)))
	gK = gJ&f + lP*lQ
	lR = j(*U(p.Add(a, v(u(l2))+28)))
	lS = j(*U(p.Add(a, v(u(l1))+20)))
	gL = gK&f + lR*lS
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = u(gL)
	lT = j(*U(p.Add(a, v(u(l2))+28)))
	lU = j(*U(p.Add(a, v(u(l1))+24)))
	d1 = base.B2i32(u(cb) < u(ca)) + base.B2i32(u(ca) < u(dZ)) + base.B2i32(u(cc) < u(cb)) + base.B2i32(u(d0) < u(cc))
	cd = d1 + base.I32_wrap_i64(j(v(gJ)>>(uint(d)%64)))
	ce = cd + base.I32_wrap_i64(j(v(gK)>>(uint(d)%64)))
	d2 = ce + base.I32_wrap_i64(j(v(gL)>>(uint(d)%64)))
	gM = lT*lU + base.I64_extend_i32_u(d2)
	lV = j(*U(p.Add(a, v(u(l2))+24)))
	lW = j(*U(p.Add(a, v(u(l1))+28)))
	gN = gM&f + lV*lW
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = u(gN)
	lX = j(*U(p.Add(a, v(u(l2))+28)))
	lY = j(*U(p.Add(a, v(u(l1))+28)))
	d3 = base.B2i32(u(ce) < u(cd)) + base.B2i32(u(cd) < u(d1)) + base.B2i32(u(d2) < u(ce))
	cf = d3 + base.I32_wrap_i64(j(v(gM)>>(uint(d)%64)))
	d4 = cf + base.I32_wrap_i64(j(v(gN)>>(uint(d)%64)))
	gO = lX*lY + base.I64_extend_i32_u(d4)
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = u(gO)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = base.B2i32(u(d4) < u(cf)) + base.B2i32(u(cf) < u(d3)) + base.I32_wrap_i64(j(v(gO)>>(uint(d)%64)))
	R = l0 + de
	if l4 < l5 {
		goto z
	}
	cg = l5
	z = k
	w = l4
	ch = l
A:
	d5 = 0
	if d5 < cg {
		goto B
	}
	ht = Fn1426(m, R, z, w, 0)
	a = m.M
c:
	d8 = 64 - (l5+l4)<<2
	if d8 == 0 {
		goto a
	}
	d9 = 2
	base.MemoryFill(m, R+l4<<(uint(d9)%32)+l5<<(uint(d9)%32), i(0), d8)
a:
	el = g << 2
	am = l6 + el
	if 1 <= g {
		goto C
	}
	cA = 0
D:
	if af != 0 {
		goto E
	}
	if 1 <= g {
		goto F
	}
	eA = 0
G:
	eC = cA - eA
H:
	eD = 2
	eE = l0 + l3<<(uint(eD)%32)
	if 1 <= g {
		goto I
	}
	eF = 0
J:
	eG = eF + eC
	if eG == 0 {
		goto j
	}
	cS = l0 + l3*12
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(cS)), 0, 4)))
	eI = eH + eG
	*I(p.Add(a, u(cS))) = eI
	if u(eH) <= u(eI) {
		goto j
	}
	ap = cS + 4
K:
	hP = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	eJ = hP + 1
	*I(p.Add(a, u(ap))) = eJ
	if eJ == 0 {
		ap = ap + 4
		goto K
	}
j:
	return
p:
	av = at
	y = l2
	r = au
	aw = l1
	goto q
r:
	c0 = l0 + r<<2
	g5 = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	g6 = Fn1426(m, l0, y, r, g5)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c0)), 0, 4))) = g6
	P = av
	aa = cZ
L:
	if u(P) < 2 {
		goto b
	}
	ad = c0 + aa
	ax = 4
	ay = l0 + aa
	ae = aw + aa
	g7 = *I(p.Add(a, base.MemoryEA(m, v(u(ae+ax)), 0, 4)))
	g8 = Fn1425(m, ay+ax, y, r, g7)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+ax)), 0, 4))) = g8
	if P == 2 {
		goto b
	}
	az = 8
	g9 = *I(p.Add(a, base.MemoryEA(m, v(u(ae+az)), 0, 4)))
	ha = Fn1425(m, ay+az, y, r, g9)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+az)), 0, 4))) = ha
	if u(P) < 4 {
		goto b
	}
	aA = 12
	hb = *I(p.Add(a, base.MemoryEA(m, v(u(ae+aA)), 0, 4)))
	hc = Fn1425(m, ay+aA, y, r, hb)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+aA)), 0, 4))) = hc
	if P == 4 {
		goto b
	}
	aB = 16
	c1 = aa + aB
	hd = *I(p.Add(a, base.MemoryEA(m, v(u(ae+aB)), 0, 4)))
	he = Fn1425(m, c1+l0, y, r, hd)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+aB)), 0, 4))) = he
	P = P + -4
	aa = c1
	goto L
k:
	af = 1
	goto e
x:
	hr = Fn1467(m, l6, l1, k, l4, s)
	a = m.M
	hs = Fn1467(m, l6+Q, l, l2, l5, t)
	a = m.M
	goto k
w:
	hp = Fn1467(m, l6, l1, k, l4, s)
	a = m.M
	hq = Fn1467(m, l6+Q, l2, l, l5, l3-l5)
	a = m.M
	af = 0
	goto e
v:
	hn = Fn1467(m, l6, k, l1, l4, l4-l3)
	a = m.M
	ho = Fn1467(m, l6+Q, l, l2, l5, t)
	a = m.M
	af = 0
	goto e
u:
	hl = Fn1467(m, l6, k, l1, l4, l4-l3)
	a = m.M
	hm = Fn1467(m, l6+Q, l2, l, l5, l3-l5)
	a = m.M
	goto k
f:
	if s < 1 {
		goto l
	}
	c5 = 2
	aD = s<<(uint(c5)%32) + l4<<(uint(c5)%32) + l1 + -4
	c6 = s + 1
M:
	c7 = c6 + -1
	if c7 < 1 {
		goto l
	}
	hg = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	if hg == 0 {
		aD = aD + -4
		c6 = c7
		goto M
	}
	aE = 1
	goto g
l:
	hh = Fn1397(m, l1, k, l4)
	a = m.M
	aE = hh
	goto g
h:
	if t < 1 {
		goto m
	}
	db = 2
	aG = t<<(uint(db)%32) + l5<<(uint(db)%32) + l + -4
	dc = t + 1
N:
	dd = dc + -1
	if dd < 1 {
		goto m
	}
	hj = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	if hj == 0 {
		aG = aG + -4
		dc = dd
		goto N
	}
	aH = 1
	goto i
m:
	hk = Fn1397(m, l, l2, l5)
	a = m.M
	aH = hk
	goto i
y:
	ea = 2
	cn = g << (uint(ea) % 32)
	ai = 0
	T = l6 + l3<<4
	Fn1468(m, l6+cn, l6, l6+l3<<(uint(ea)%32), l3, ai, ai, T)
	a = m.M
	Fn1468(m, l0, l1, l2, l3, ai, ai, T)
	a = m.M
	if l5 < l4 {
		goto O
	}
	aj = l5
P:
	q = i(u(l3) >> 1)
	if aj != q {
		goto Q
	}
	eb = l0 + cn
	Fn1468(m, eb, k, l, q, l4-q, l5-q, T)
	a = m.M
	ec = l3 & 2147483646
	ed = (g - ec) << 2
	if ed == 0 {
		goto a
	}
	base.MemoryFill(m, eb+ec<<2, i(0), ed)
	goto a
z:
	cg = l4
	z = l
	w = l5
	ch = k
	goto A
B:
	d6 = R + w<<2
	hu = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 0, 4)))
	hv = Fn1426(m, R, z, w, hu)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d6)), 0, 4))) = hv
	S = cg
	ab = d5
R:
	if u(S) < 2 {
		goto c
	}
	ag = d6 + ab
	ci = 4
	cj = R + ab
	ah = ch + ab
	hw = *I(p.Add(a, base.MemoryEA(m, v(u(ah+ci)), 0, 4)))
	hx = Fn1425(m, cj+ci, z, w, hw)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ag+ci)), 0, 4))) = hx
	if S == 2 {
		goto c
	}
	ck = 8
	hy = *I(p.Add(a, base.MemoryEA(m, v(u(ah+ck)), 0, 4)))
	hz = Fn1425(m, cj+ck, z, w, hy)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ag+ck)), 0, 4))) = hz
	if u(S) < 4 {
		goto c
	}
	cl = 12
	hA = *I(p.Add(a, base.MemoryEA(m, v(u(ah+cl)), 0, 4)))
	hB = Fn1425(m, cj+cl, z, w, hA)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ag+cl)), 0, 4))) = hB
	if S == 4 {
		goto c
	}
	cm = 16
	d7 = ab + cm
	hC = *I(p.Add(a, base.MemoryEA(m, v(u(ah+cm)), 0, 4)))
	hD = Fn1425(m, d7+R, z, w, hC)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ag+cm)), 0, 4))) = hD
	S = S + -4
	ab = d7
	goto R
Q:
	n = l0 + cn
	if aj <= q {
		goto S
	}
	Fn1470(m, n, k, l, q, l4-q, l5-q, T)
	a = m.M
	ee = (g - (l4 + l5)) << 2
	if ee == 0 {
		goto a
	}
	ef = 2
	base.MemoryFill(m, n+l4<<(uint(ef)%32)+l5<<(uint(ef)%32), i(0), ee)
	goto a
O:
	aj = l4
	goto P
S:
	eg = l3 << 3
	if eg == 0 {
		goto T
	}
	base.MemoryFill(m, n, i(0), eg)
T:
	if 15 < l4 {
		goto n
	}
	if 16 <= l5 {
		goto n
	}
	if l4 < l5 {
		goto U
	}
	co = l5
	A = k
	x = l4
	cp = l
V:
	eh = 0
	if eh < co {
		goto W
	}
	hE = Fn1426(m, n, A, x, 0)
	a = m.M
d:
	goto a
n:
	ek = q
X:
	o = i(u(ek) >> 1)
	if aj <= o {
		goto Y
	}
	Fn1470(m, n, k, l, o, l4-o, l5-o, T)
	a = m.M
	goto a
U:
	co = l4
	A = l
	x = l5
	cp = k
	goto V
W:
	ei = n + x<<2
	hF = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 0, 4)))
	hG = Fn1426(m, n, A, x, hF)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ei)), 0, 4))) = hG
	V = co
	ac = eh
Z:
	if u(V) < 2 {
		goto d
	}
	ak = ei + ac
	cq = 4
	cr = n + ac
	al = cp + ac
	hH = *I(p.Add(a, base.MemoryEA(m, v(u(al+cq)), 0, 4)))
	hI = Fn1425(m, cr+cq, A, x, hH)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ak+cq)), 0, 4))) = hI
	if V == 2 {
		goto d
	}
	cs = 8
	hJ = *I(p.Add(a, base.MemoryEA(m, v(u(al+cs)), 0, 4)))
	hK = Fn1425(m, cr+cs, A, x, hJ)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ak+cs)), 0, 4))) = hK
	if u(V) < 4 {
		goto d
	}
	ct = 12
	hL = *I(p.Add(a, base.MemoryEA(m, v(u(al+ct)), 0, 4)))
	hM = Fn1425(m, cr+ct, A, x, hL)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ak+ct)), 0, 4))) = hM
	if V == 4 {
		goto d
	}
	cu = 16
	ej = ac + cu
	hN = *I(p.Add(a, base.MemoryEA(m, v(u(al+cu)), 0, 4)))
	hO = Fn1425(m, ej+n, A, x, hN)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ak+cu)), 0, 4))) = hO
	V = V + -4
	ac = ej
	goto Z
aa:
	Fn1468(m, n, k, l, o, l4-o, l5-o, T)
	a = m.M
	goto a
Y:
	if l4 == o {
		goto ab
	}
	if l5 != o {
		ek = o
		goto X
	}
ab:
	goto aa
C:
	B = l6
	C = l0
	D = l0 + el
	cT = 0
	cv = g
ac:
	if 3 < u(cv) {
		goto ad
	}
	cU = cT
	W = 0
ae:
	if g&3<<2 == W {
		goto af
	}
	lZ = j(*U(p.Add(a, base.MemoryEA(m, v(u(C+W)), 0, 4))))
	l7 = j(*U(p.Add(a, base.MemoryEA(m, v(u(D+W)), 0, 4))))
	gP = cU + lZ + l7
	*U(p.Add(a, base.MemoryEA(m, v(u(B+W)), 0, 4))) = u(gP)
	cU = j(v(gP) >> 32)
	W = W + 4
	goto ae
ad:
	l8 = j(*U(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))))
	l9 = j(*U(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))))
	gQ = cT + l8 + l9
	*U(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4))) = u(gQ)
	cw = 4
	ma = j(*U(p.Add(a, base.MemoryEA(m, v(u(D+cw)), 0, 4))))
	mb = j(*U(p.Add(a, base.MemoryEA(m, v(u(C+cw)), 0, 4))))
	aq = 32
	gR = ma + mb + j(v(gQ)>>(uint(aq)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(B+cw)), 0, 4))) = u(gR)
	cx = 8
	mc = j(*U(p.Add(a, base.MemoryEA(m, v(u(D+cx)), 0, 4))))
	md = j(*U(p.Add(a, base.MemoryEA(m, v(u(C+cx)), 0, 4))))
	gS = mc + md + j(v(gR)>>(uint(aq)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(B+cx)), 0, 4))) = u(gS)
	cy = 12
	me = j(*U(p.Add(a, base.MemoryEA(m, v(u(D+cy)), 0, 4))))
	mf = j(*U(p.Add(a, base.MemoryEA(m, v(u(C+cy)), 0, 4))))
	gT = me + mf + j(v(gS)>>(uint(aq)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(B+cy)), 0, 4))) = u(gT)
	cz = 16
	B = B + cz
	C = C + cz
	D = D + cz
	cT = j(v(gT) >> (uint(aq) % 64))
	cv = cv + -4
	goto ac
af:
	cA = base.I32_wrap_i64(cU)
	goto D
E:
	if 1 <= g {
		goto ag
	}
	eB = 0
ah:
	eC = eB + cA
	goto H
F:
	E = am
	F = l6
	G = am
	an = 0
	cB = g
ai:
	if 3 < u(cB) {
		goto aj
	}
	ao = an
	X = 0
ak:
	if g&3<<2 == X {
		eA = ao
		goto G
	}
	em = *I(p.Add(a, base.MemoryEA(m, v(u(F+X)), 0, 4)))
	en = em - ao
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(G+X)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(E+X)), 0, 4))) = en - eo
	ao = base.B2i32(u(en) < u(eo)) + base.B2i32(u(em) < u(ao))
	X = X + 4
	goto ak
aj:
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	eq = ep - an
	er = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = eq - er
	if u(ep) < u(an) {
		goto al
	}
	es = 0
am:
	et = 4
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(F+et)), 0, 4)))
	cC = es - base.B2i32(u(eq) < u(er)) + eu
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(G+et)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(E+4)), 0, 4))) = cC - ev
	cD = 8
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(F+cD)), 0, 4)))
	cE = ew - base.B2i32(u(cC) < u(ev)) - base.B2i32(u(eu) < u(cC))
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(G+cD)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(E+cD)), 0, 4))) = cE - ex
	cF = 12
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(F+cF)), 0, 4)))
	cG = ey - base.B2i32(u(cE) < u(ex)) - base.B2i32(u(ew) < u(cE))
	ez = *I(p.Add(a, base.MemoryEA(m, v(u(G+cF)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(E+cF)), 0, 4))) = cG - ez
	cH = 16
	E = E + cH
	F = F + cH
	G = G + cH
	an = base.B2i32(u(ey) < u(cG)) + base.B2i32(u(cG) < u(ez))
	cB = cB + -4
	goto ai
al:
	es = -1
	goto am
ag:
	H = am
	J = am
	K = l6
	cV = 0
	cI = g
an:
	if 3 < u(cI) {
		goto ao
	}
	cW = cV
	Y = 0
ap:
	if g&3<<2 == Y {
		goto aq
	}
	mg = j(*U(p.Add(a, base.MemoryEA(m, v(u(J+Y)), 0, 4))))
	mh = j(*U(p.Add(a, base.MemoryEA(m, v(u(K+Y)), 0, 4))))
	gU = cW + mg + mh
	*U(p.Add(a, base.MemoryEA(m, v(u(H+Y)), 0, 4))) = u(gU)
	cW = j(v(gU) >> 32)
	Y = Y + 4
	goto ap
ao:
	mi = j(*U(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4))))
	mj = j(*U(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))))
	gV = cV + mi + mj
	*U(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = u(gV)
	cJ = 4
	mk = j(*U(p.Add(a, base.MemoryEA(m, v(u(K+cJ)), 0, 4))))
	ml = j(*U(p.Add(a, base.MemoryEA(m, v(u(J+cJ)), 0, 4))))
	ar = 32
	gW = mk + ml + j(v(gV)>>(uint(ar)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(H+cJ)), 0, 4))) = u(gW)
	cK = 8
	mm = j(*U(p.Add(a, base.MemoryEA(m, v(u(K+cK)), 0, 4))))
	mn = j(*U(p.Add(a, base.MemoryEA(m, v(u(J+cK)), 0, 4))))
	gX = mm + mn + j(v(gW)>>(uint(ar)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(H+cK)), 0, 4))) = u(gX)
	cL = 12
	mo = j(*U(p.Add(a, base.MemoryEA(m, v(u(K+cL)), 0, 4))))
	mp = j(*U(p.Add(a, base.MemoryEA(m, v(u(J+cL)), 0, 4))))
	gY = mo + mp + j(v(gX)>>(uint(ar)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(H+cL)), 0, 4))) = u(gY)
	cM = 16
	H = H + cM
	J = J + cM
	K = K + cM
	cV = j(v(gY) >> (uint(ar) % 64))
	cI = cI + -4
	goto an
aq:
	eB = base.I32_wrap_i64(cW)
	goto ah
I:
	L = eE
	N = eE
	O = l6 + g<<(uint(eD)%32)
	cX = 0
	cN = g
ar:
	if 3 < u(cN) {
		goto as
	}
	cY = cX
	Z = 0
at:
	if g&3<<2 == Z {
		goto au
	}
	mq = j(*U(p.Add(a, base.MemoryEA(m, v(u(N+Z)), 0, 4))))
	mr = j(*U(p.Add(a, base.MemoryEA(m, v(u(O+Z)), 0, 4))))
	gZ = cY + mq + mr
	*U(p.Add(a, base.MemoryEA(m, v(u(L+Z)), 0, 4))) = u(gZ)
	cY = j(v(gZ) >> 32)
	Z = Z + 4
	goto at
as:
	ms = j(*U(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))))
	mt = j(*U(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))))
	g0 = cX + ms + mt
	*U(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = u(g0)
	cO = 4
	mu = j(*U(p.Add(a, base.MemoryEA(m, v(u(O+cO)), 0, 4))))
	mv = j(*U(p.Add(a, base.MemoryEA(m, v(u(N+cO)), 0, 4))))
	as = 32
	g1 = mu + mv + j(v(g0)>>(uint(as)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(L+cO)), 0, 4))) = u(g1)
	cP = 8
	mw = j(*U(p.Add(a, base.MemoryEA(m, v(u(O+cP)), 0, 4))))
	mx = j(*U(p.Add(a, base.MemoryEA(m, v(u(N+cP)), 0, 4))))
	g2 = mw + mx + j(v(g1)>>(uint(as)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(L+cP)), 0, 4))) = u(g2)
	cQ = 12
	my = j(*U(p.Add(a, base.MemoryEA(m, v(u(O+cQ)), 0, 4))))
	mz = j(*U(p.Add(a, base.MemoryEA(m, v(u(N+cQ)), 0, 4))))
	g3 = my + mz + j(v(g2)>>(uint(as)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(L+cQ)), 0, 4))) = u(g3)
	cR = 16
	L = L + cR
	N = N + cR
	O = O + cR
	cX = j(v(g3) >> (uint(as) % 64))
	cN = cN + -4
	goto ar
au:
	eF = base.I32_wrap_i64(cY)
	goto J
}
func Fn1805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var X, aO, aP, aQ, aR, Y, aS, o, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, Z, a6, a7, a8, a9, aa, ba, c, bb, d, bc i
	var ab, ac, ad, ae, bd, b, k, w, l, be, af, ag, ah, q, g, x i
	var y, ai, bf, z, bg, bh, bi, aj, ak, bj, bk, bl, h, bm, bn, r i
	var bo, bp, bq, br, A, al, bs, bt, bu, bv, bw, bx, C, by, e, bz i
	var D, am, bA, E, bB, an, ao, bC, F, G, H, bD, J, bE, ap, bF i
	var K, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, L, bT i
	var aq, bU, bV, N, ar, bW, bX, as, f, n, bY, at, bZ, au, b0, b1 i
	var av, b2, aw, b3, b4, ax, b5, ay, az, O, s, b6, P, b7, b8, Q i
	var b9, ca, cb, aA, cc, aB, aC, aD, cd, aE, ce, cf, cg, ch, ci, cj i
	var ck, aF, j, cl, cm, R, cn, co, cp, cq, cr, cs, ct, cu, S, aG i
	var cv, aH, cw, T, aI, aJ, aK, U, V, cx, cy, aL, cz, cA, t, cB i
	var cC, aM, cD, aN, W, cE, cF, cG i
	_, _, _ = bf, bC, bF
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if X == 0 {
		goto h
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if aO == 0 {
		goto h
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if aP != 0 {
		goto n
	}
h:
	Fn2571(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn2573(m, 526140, 230, 239440)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Y = 0
	Fn2574(m, 10, 101, Y, Y)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	return 0
n:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if aT == 0 {
		goto c
	}
	aU = *I(p.Add(a, v(u(l0))+12))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4)))
	if aV == 0 {
		goto c
	}
	aW = *I(p.Add(a, v(u(l0))+16))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4)))
	if aX == 0 {
		goto c
	}
	aY = *I(p.Add(a, v(u(l0))+8))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 12, 4)))
	if aZ != 0 {
		goto c
	}
	a0 = *I(p.Add(a, v(u(l0))+12))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 12, 4)))
	if a1 != 0 {
		goto c
	}
	a2 = *I(p.Add(a, v(u(l0))+16))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 12, 4)))
	if base.B2i32(a3 != 0) == 0 {
		goto o
	}
c:
	Fn2571(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn2573(m, 526140, 241, 239440)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Z = 0
	Fn2574(m, 10, 112, Z, Z)
	a = m.M
	a6 = m.ExcPending
	if a6 == 0 {
		return 0
	}
a:
	return 0
o:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if a7 != 0 {
		goto p
	}
	Fn2571(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn2573(m, 526140, 245, 239440)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aa = 0
	Fn2574(m, 10, 111, aa, aa)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	return 0
p:
	c = Fn1365(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	d = Fn1365(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ab = 0
	if c == ab {
		t = ab
		goto d
	}
	ac = 0
	if d == ac {
		t = ac
		goto d
	}
	if l1 != 0 {
		b = l1
		goto q
	}
	ad = 0
	ae = Fn1416(m, ad)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if ae == 0 {
		t = ad
		goto d
	}
	b = ae
q:
	k = *I(p.Add(a, v(u(l0))+12))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	l = w + -1
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 1))))
	if be&4 == 0 {
		goto r
	}
	af = *I(p.Add(a, v(u(k))+8))
	ag = 0
	if ag < af {
		goto s
	}
	ah = ag
t:
	q = 0
	g = q
	x = q
	y = q
	ai = q
u:
	if ah == g {
		goto v
	}
	bf = base.B2i32(l == g)
	if l == g {
		goto w
	}
	z = ai
x:
	bg = *I(p.Add(a, u(k)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg+x)), 0, 4)))
	bi = Fn1357(m, bh)
	a = m.M
	if l == g {
		goto y
	}
	aj = 0
z:
	g = g + 1
	x = x + 4
	y = (z^-1)&32 + y + aj
	ai = z
	goto u
i:
	if W == l1 {
		goto A
	}
	Fn1420(m, W)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
A:
	Fn1360(m, c)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	Fn1360(m, d)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	return aN
d:
	Fn2571(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	Fn2573(m, 526140, 347, 239440)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aM = 0
	Fn2574(m, 10, 524291, aM, aM)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aN = 0
	W = t
	goto i
e:
	bm = *I(p.Add(a, v(u(l0))+12))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 4, 4)))
	if h < 128 {
		goto b
	}
	r = bn + 2
	bo = Fn1370(m, c, r)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		goto b
	}
	bq = Fn1370(m, d, r)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		goto b
	}
B:
	A = *I(p.Add(a, v(u(l0))+12))
	if l4 == 0 {
		goto C
	}
	al = *I(p.Add(a, v(u(l0))+68))
	if l6 != 1 {
		goto D
	}
	bs = Fn3563(m, c, A, al, l4, l5, l7, l8, l9)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		goto b
	}
j:
	C = 0
	by = m.G0
	e = by - 16
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if bz != 0 {
		K = C
		goto f
	}
	D = *I(p.Add(a, v(u(c))+4))
	if D == 0 {
		K = C
		goto f
	}
	am = *I(p.Add(a, u(c)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if bA == C {
		goto E
	}
	E = 0
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = E
	bB = *I(p.Add(a, v(u(e))+12))
	*I(p.Add(a, v(u(e))+12)) = E ^ -1
	an = 1
	if an < D {
		goto G
	}
	ao = an
H:
	bC = *I(p.Add(a, v(u(e))+12))
	F = ao + -1
	G = am + 4
	H = bB & 1
I:
	if F == 0 {
		K = H
		goto f
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if bD != 0 {
		goto J
	}
	J = -1
K:
	*I(p.Add(a, v(u(e))+12)) = J
	bE = *I(p.Add(a, v(u(e))+12))
	ap = -1
	*I(p.Add(a, v(u(e))+12)) = J ^ ap
	bF = *I(p.Add(a, v(u(e))+12))
	F = F + ap
	G = G + 4
	H = bE & H
	goto I
r:
	if w != 0 {
		goto L
	}
	h = 0
	goto e
s:
	ah = af
	goto t
v:
	if w != 0 {
		goto M
	}
	ak = 0
N:
	h = ak
	goto e
w:
	z = -1
	goto x
y:
	aj = bi
	goto z
M:
	ak = y
	goto N
L:
	bj = *I(p.Add(a, u(k)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj+l<<2)), 0, 4)))
	bl = Fn1357(m, bk)
	a = m.M
	h = bl + l<<5
	goto e
b:
	t = b
	goto d
O:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, v(u(c))+16)) = bG | 4
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, v(u(d))+16)) = bH | 4
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 1))))
	if bI&1 == 0 {
		goto P
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	bK = *I(p.Add(a, v(u(l0))+8))
	bL = Fn1466(m, l0+76, bJ, bK, b)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		goto b
	}
P:
	bN = *I(p.Add(a, v(u(l0))+12))
	bO = Fn1436(m, d, c, bN)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 0 {
		goto b
	}
	bQ = *I(p.Add(a, v(u(l0))+12))
	bR = Fn1436(m, c, d, bQ)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		goto b
	}
	L = 0
	if h < L {
		N = L
		goto k
	}
	bT = *I(p.Add(a, v(u(d))+4))
	aq = i(u(h) >> 5)
	if bT <= aq {
		N = L
		goto k
	}
	bU = *I(p.Add(a, u(d)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU+aq<<2)), 0, 4)))
	N = i(u(bV)>>(uint(h)%32)) & 1
k:
	ar = 0
	bW = m.G0
	bX = *I(p.Add(a, v(u(d))+4))
	as = *I(p.Add(a, v(u(c))+4))
	f = bW - 16
	if N != 0 {
		goto Q
	}
	n = ar
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = n
	bY = *I(p.Add(a, v(u(f))+12))
	at = bY & (bX ^ as)
	*I(p.Add(a, v(u(c))+4)) = as ^ at
	bZ = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, v(u(d))+4)) = bZ ^ at
	au = *I(p.Add(a, v(u(c))+12))
	b0 = *I(p.Add(a, v(u(d))+12))
	*I(p.Add(a, v(u(f))+12)) = n
	b1 = *I(p.Add(a, v(u(f))+12))
	av = b1 & (b0 ^ au)
	*I(p.Add(a, v(u(c))+12)) = au ^ av
	b2 = *I(p.Add(a, v(u(d))+12))
	*I(p.Add(a, v(u(d))+12)) = b2 ^ av
	aw = *I(p.Add(a, v(u(c))+16))
	b3 = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(f))+12)) = n
	b4 = *I(p.Add(a, v(u(f))+12))
	ax = (b3 ^ aw) & b4 & 4
	*I(p.Add(a, v(u(c))+16)) = aw ^ ax
	b5 = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(d))+16)) = b5 ^ ax
	ay = 0
	if ay < r {
		goto S
	}
	az = ay
T:
	O = az
	s = ar
U:
	if O == 0 {
		goto V
	}
	b6 = *I(p.Add(a, u(d)))
	P = b6 + s
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	b8 = *I(p.Add(a, u(c)))
	Q = b8 + s
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, v(u(f))+12)) = n
	ca = *I(p.Add(a, v(u(f))+12))
	cb = *I(p.Add(a, u(Q)))
	aA = ca & (b7 ^ b9)
	*I(p.Add(a, u(Q))) = cb ^ aA
	cc = *I(p.Add(a, u(P)))
	*I(p.Add(a, u(P))) = cc ^ aA
	O = O + -1
	s = s + 4
	goto U
C:
	bw = Fn1680(m, c, A, 0, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		goto b
	}
	goto j
D:
	bu = Fn1681(m, c, A, al, l4, l5, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		goto b
	}
	goto j
W:
	if K != 0 {
		goto B
	}
	goto O
f:
	goto W
E:
	E = -1
	goto F
G:
	ao = D
	goto H
J:
	J = 0
	goto K
V:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	aC = *I(p.Add(a, v(u(l0))+8))
	aD = *I(p.Add(a, v(u(l0))+16))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 20, 4)))
	if aE == 0 {
		goto X
	}
	ce = m.T0[aE].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l0, o, aD, c, aC, b, aB)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		goto b
	}
Y:
	ci = *I(p.Add(a, v(u(l0))+12))
	cj = Fn1434(m, 0, o, o, ci, b)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		goto b
	}
	aF = *I(p.Add(a, v(u(l0))+12))
	j = Fn1365(m)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	Fn1421(m, b)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	R = Fn1423(m, b)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if R == 0 {
		goto g
	}
	co = Fn1373(m, j, 2)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co == 0 {
		goto g
	}
	cq = Fn1439(m, R, aF, j)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq == 0 {
		goto g
	}
	cs = Fn1667(m, j, c, R, aF, b, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs != 0 {
		S = j
		goto Z
	}
g:
	Fn1363(m, j)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	S = 0
Z:
	if b == 0 {
		goto l
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if aG == 0 {
		goto aa
	}
	*I(p.Add(a, v(u(b))+36)) = aG + -1
ab:
	if S == 0 {
		goto b
	}
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Fn1360(m, cz)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = S
	aN = 1
	W = b
	goto i
Q:
	n = -1
	goto R
S:
	az = r
	goto T
X:
	cg = Fn1667(m, o, aD, c, aC, b, aB)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg == 0 {
		goto b
	}
	goto Y
l:
	goto ab
aa:
	cv = *I(p.Add(a, v(u(b))+24))
	aH = cv + -1
	*I(p.Add(a, v(u(b))+24)) = aH
	cw = *I(p.Add(a, v(u(b))+20))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(cw+aH<<2)), 0, 4)))
	aI = *I(p.Add(a, v(u(b))+32))
	if u(aI) <= u(T) {
		goto m
	}
	aJ = *I(p.Add(a, v(u(b))+12))
	aK = T - aI
	*I(p.Add(a, v(u(b))+12)) = aJ + aK
	U = aK
	V = (aJ + -1) & 15
ac:
	if U == 0 {
		goto m
	}
	if V != 0 {
		goto ad
	}
	cx = *I(p.Add(a, v(u(b))+4))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = cy
	aL = 15
ae:
	U = U + 1
	V = aL
	goto ac
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = T
	goto l
ad:
	aL = V + -1
	goto ae
}
func Fn2922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, b, V, W, t, X, Y, Z, aa, w, x, d, ab, ac, ad, ae i
	var af, y, ag, ah, z, h, A, ai, aj, ak, al, B, am, j, an, C i
	var f, c, g, ao, ap, aq, ar, as, k, at, D, au, av, E, aw, F i
	var ax, l, G, ay, az, aA, n, aB, aC, aD, aE, H, aF, aG, J, aH i
	var o, q, aI, aJ, aK, r, aL, aM, aN, K, aO, aP, aQ, aR, L, aS i
	var N, s, aT, aU, aV, O, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 i
	var a6, P, a7, Q, R, a8, a9, ba, bb, bc, bd, be, S, bf, bg, T i
	var bh, bi, e i
	_, _, _, _, _, _ = Z, ai, aJ, aP, a2, bb
	U = m.G0
	b = U - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	if l0 != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn2573(m, 529822, 217, 37674)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 6, 786690, t, t)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = -2
b:
	m.G0 = b + 16
	return e
j:
	Fn3353(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 2048
	Z = Fn2576(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if w == 0 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if x != 0 {
		z = x
		h = w
		goto k
	}
	d = Fn3230(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	ac = *I(p.Add(a, v(u(l0))+16))
	ad = Fn3225(m, d, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto d
	}
	af = *I(p.Add(a, v(u(l0))+16))
	y = Fn2987(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4))) = y
	if y == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+72)) = d
	ah = *I(p.Add(a, v(u(l0))+16))
	z = d
	h = ah
k:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 56, 4)))
	if A == 0 {
		goto f
	}
	if A == h {
		goto f
	}
	ai = Fn2580(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn2573(m, 529822, 253, 37674)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	B = 0
	Fn2574(m, 6, 786691, B, B)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	Fn3353(m, l0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	T = 0
	*I(p.Add(a, u(l0))) = T
	bh = *I(p.Add(a, v(u(b))+12))
	Fn2977(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi == 0 {
		e = T
		goto b
	}
a:
	return 0
l:
	bb = Fn2580(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn2573(m, 529822, 260, 37674)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	S = 0
	Fn2574(m, 6, 134, S, S)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto e
m:
	Q = *I(p.Add(a, v(u(r))+92))
	if Q != 0 {
		goto n
	}
	e = 1
	goto b
d:
	a2 = Fn2580(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn3229(m, d)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn2573(m, 529822, 241, 37674)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	P = 0
	Fn2574(m, 6, 134, P, P)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto e
o:
	aP = Fn2578(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = c
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	L = *I(p.Add(a, v(u(c))+12))
	if L != 0 {
		goto p
	}
	N = 0
q:
	s = m.T0[aR].(func(*base.Module, i) i)(m, N)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = s
	if s != 0 {
		goto r
	}
	Fn2571(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn2573(m, 529822, 347, 37674)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	O = 0
	Fn2574(m, 6, 134, O, O)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto e
c:
	aJ = Fn2578(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if r == 0 {
		goto s
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 96, 4)))
	if aL != 0 {
		goto m
	}
s:
	Fn2571(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn2573(m, 529822, 371, 37674)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	K = 0
	Fn2574(m, 6, 150, K, K)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	e = -2
	goto b
f:
	j = Fn2972(m, h, 11)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if j == 0 {
		goto l
	}
	C = 0
	f = 1
	c = C
	g = C
t:
	if 2 < u(f) {
		goto g
	}
	if g != 0 {
		goto g
	}
	Fn2913(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, v(u(b))+12))
	Fn2977(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = 0
	if f != 1 {
		goto u
	}
	ar = *I(p.Add(a, v(u(l0))+4))
	as = *I(p.Add(a, v(u(l0))+8))
	k = Fn2916(m, ar, j, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if k != 0 {
		goto v
	}
	D = 0
	o = D
	q = D
h:
	f = f + 1
	c = o
	g = q
	goto t
g:
	if g != 0 {
		goto o
	}
	Fn2913(m, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto c
i:
	ay = *I(p.Add(a, v(u(l0))+16))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	aA = *I(p.Add(a, v(u(l0))+8))
	n = Fn2973(m, G, az, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = n
	if n != 0 {
		goto w
	}
	J = 0
x:
	Fn2977(m, n)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	o = l
	q = J
	goto h
u:
	av = *I(p.Add(a, v(u(l0))+16))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 20, 4)))
	aw = *I(p.Add(a, v(u(l0))+8))
	F = Fn2920(m, E, j, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if F == 0 {
		goto c
	}
	l = F
	G = E
	goto i
v:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = k
	G = au
	goto i
w:
	aC = *I(p.Add(a, v(u(l0))+72))
	aD = *I(p.Add(a, v(u(l0))+4))
	aE = *I(p.Add(a, v(u(l0))+8))
	H = Fn3228(m, aC, aD, b+12, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, v(u(b))+12))
	if aG != 0 {
		o = l
		q = H
		goto h
	}
	J = H
	goto x
p:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 108, 4)))
	N = aS
	goto q
r:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	aY = m.T0[aX].(func(*base.Module, i, i, i) i)(m, s, g, l1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, v(u(b))+12))
	Fn2977(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	e = base.B2i32(aY != 0)
	goto b
n:
	R = m.T0[Q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if 0 < R {
		goto y
	}
	*I(p.Add(a, u(l0))) = 0
y:
	a9 = *I(p.Add(a, v(u(b))+12))
	Fn2977(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	e = R
	goto b
}
func Fn3350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var D, am, an, g, E, ao, o, q, r, F, G, ap, aq, H, ar, J i
	var c, as, K, at, k, L, N, l, s, au, av, aw, ax, O, ay, t i
	var P, az, w, Q, aA, aB, R, aC, aD, aE, S, aF, T, V, W, X i
	var e, d, x, h, f, y, Y, aG, aH, aI, aJ, j, n, Z, aa, ab i
	var aK, aL, ac, aM, aN, ad, ae, af, ag, aO, aP, aQ, aR, z, aS, b i
	var ah, A, C, ai, aT, aU, aj, aV, aW, ak, aX, aY, al, aZ, a0, a1 i
	var a2 i
	_, _ = aG, aT
	if l5 != -1 {
		J = l3
		c = l5
		goto d
	}
	if l1 == 0 {
		g = l3
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if D != 0 {
		goto q
	}
	am = *I(p.Add(a, u(l1)))
	o = l3
	q = am
r:
	if q != -1 {
		J = o
		c = q
		goto d
	}
	r = o
f:
	if l2 != 0 {
		goto s
	}
	F = 0
	G = 1
	e = F
	d = -1
	x = G
	h = r
	f = F
	y = G
g:
	if e != 0 {
		goto b
	}
	if y == 0 {
		goto b
	}
	if h == 0 {
		goto b
	}
	if l1 == 0 {
		goto h
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if Y == 0 {
		goto h
	}
	aG = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, Y, i(24), 4))), base.Ui32(i(1))))
	aH = *I(p.Add(a, v(u(l1))+56))
	j = aH
t:
	if j == 0 {
		goto i
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	Z = 0
	if x|base.B2i32(n == Z) == Z {
		goto u
	}
	if n != 0 {
		goto v
	}
	aa = d
w:
	ab = aa
x:
	ae = ab
	af = base.B2i32(f == 0)
	ag = j
y:
	aO = Fn3731(m, 92, 531420, 297)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b = aO
	ah = ae
	A = af
	C = ag
z:
	if e == 0 {
		goto j
	}
	ai = 0
	if A|base.B2i32(b == ai) == ai {
		goto j
	}
	aT = Fn2430(m, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
j:
	if b == 0 {
		goto A
	}
	if l4 == 0 {
		goto k
	}
	aj = Fn3747(m, l4, 531420, 310)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = aj
	if aj != 0 {
		goto k
	}
	Fn3734(m, b, 531420, 312)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
A:
	Fn2977(m, C)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
i:
	return 0
d:
	if l2 != 0 {
		l = l2
		s = 0
		goto l
	}
	if l1 == 0 {
		goto B
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 1))))
	if as&1 != 0 {
		k = J
		goto C
	}
B:
	K = Fn4140(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if l1 == 0 {
		t = K
		goto m
	}
	k = K
C:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if L == 0 {
		goto D
	}
	l = L
	s = k
l:
	au = Fn2429(m, l)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		w = l
		Q = s
		goto n
	}
	Fn2571(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn2573(m, 531420, 219, 41585)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	O = 0
	Fn2574(m, 6, 524326, O, O)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	return 0
e:
	if g != 0 {
		goto E
	}
	r = 0
	goto f
q:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	g = an
	goto e
E:
	E = Fn3256(m, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if E == 0 {
		r = g
		goto f
	}
	o = g
	q = E
	goto r
a:
	return 0
s:
	Fn2571(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn2573(m, 531420, 192, 41585)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	H = 0
	Fn2574(m, 6, 156, H, H)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	return 0
F:
	if l1 == 0 {
		goto o
	}
	R = 1
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 1))))
	if aC&R == 0 {
		goto o
	}
	aD = Fn3345(m, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	V = 0
	W = aD
	X = R
G:
	e = 0
	d = c
	x = V
	h = t
	f = W
	y = X
	goto g
n:
	aA = Fn2519(m, w, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	e = w
	d = c
	x = 0
	h = Q
	f = aA
	y = 1
	goto g
m:
	P = Fn2518(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if P == 0 {
		goto F
	}
	w = P
	Q = t
	goto n
D:
	N = *I(p.Add(a, v(u(l1))+12))
	if N == 0 {
		t = k
		goto m
	}
	l = N
	s = k
	goto l
o:
	S = Fn3346(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	T = 0
	V = T
	W = S
	X = base.B2i32(S == T)
	goto G
H:
	Fn2571(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn2573(m, 531420, 295, 41585)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 6, 156, z, z)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b = 0
	ah = d
	A = 1
	C = z
	goto z
b:
	ad = 0
	if f == ad {
		goto H
	}
	ae = d
	af = ad
	ag = 0
	goto y
h:
	aI = Fn2980(m, l0, h, l4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	j = aI
	goto t
I:
	Fn2571(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn2573(m, 531420, 284, 41585)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	ac = 0
	Fn2574(m, 6, 786691, ac, ac)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn2977(m, j)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	return 0
u:
	if d != n {
		goto I
	}
	ab = d
	goto x
v:
	aa = n
	goto w
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = e
	*I(p.Add(a, v(u(b))+60)) = ah
	*I(p.Add(a, v(u(b))+16)) = C
	*I(p.Add(a, v(u(b))+12)) = h
	*I(p.Add(a, v(u(b))+4)) = l0
	*I(p.Add(a, v(u(b))+64)) = f
	ak = 0
	*I(p.Add(a, u(b))) = ak
	if l1 == ak {
		goto p
	}
	aX = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(28), 4))), base.Ui32(i(1))))
	if 0 < aX {
		goto p
	}
	Fn3351(m, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto i
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = l1
	if A != 0 {
		goto c
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if al == 0 {
		goto c
	}
	aZ = m.T0[al].(func(*base.Module, i) i)(m, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if 0 < aZ {
		goto c
	}
	*I(p.Add(a, v(u(b))+64)) = 0
	Fn3351(m, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	return 0
c:
	return b
}
func Fn4206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var g, X, c, q, Y, Z, z, aa, A, ab, ac, C, ad, ae, r, af i
	var D, ag, ah, s, ai, aj, ak, al, am, e, E, an, ao, t, ap, d i
	var aq, ar, as, at, au, h, av, aw, ax, ay, w, F, az, aA, G, aB i
	var x, H, J, aC, K, aD, aE, aF, aG, aH, L, aI, aJ, N, aK, f i
	var aL, O, aM, aN, aO, aP, aQ, aR, aS, aT, aU, P, Q, R, S, T i
	var aV, j, y, U, V, W, k, l, n, o, aW, aX, aY, aZ, a0 i
	g = 0
	X = m.G0
	c = X - 1120
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1116, 4))) = g
	*I(p.Add(a, v(u(c))+1112)) = g
	if l6 == g {
		D = g
		goto f
	}
	q = Fn2799(m, l6)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	if l6 != 0 {
		goto j
	}
	z = 0
k:
	if z == 0 {
		goto b
	}
	if l6 != 0 {
		goto l
	}
	A = 0
m:
	if 16 < A {
		goto b
	}
	ab = Fn9478(m, q)
	a = m.M
	if l6 != 0 {
		goto n
	}
	C = 0
o:
	if 4294966270 < u(ab+C<<1+-989) {
		D = q
		goto f
	}
b:
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 531341, 344, 313229)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 9, 113, r, r)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	y = r
g:
	U = y
	V = 0
p:
	W = 0
	k = W
	l = U
	n = V
	o = W
c:
	Fn3737(m, c+16, 64)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn3737(m, c, 16)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn2714(m, l)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn3737(m, c+80, 1024)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn3736(m, o, n, 531341, 422)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.G0 = c + 1120
	return k
f:
	if l0|l1 != 0 {
		goto q
	}
	Fn2571(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn2573(m, 531341, 350, 313229)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 15, 109, s, s)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		y = s
		goto g
	}
a:
	return 0
j:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 12, 4)))
	z = Z
	goto k
l:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 12, 4)))
	A = aa
	goto m
n:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 12, 4)))
	C = ac
	goto o
q:
	if l0 == 0 {
		goto r
	}
	aj = m.T0[l0].(func(*base.Module, i, i) i)(m, l5, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = aj
s:
	E = 0
	if E < e {
		goto t
	}
	Fn2571(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn2573(m, 531341, 356, 313229)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 9, 524301, t, t)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	y = t
	goto g
r:
	al = m.T0[l1].(func(*base.Module, i, i, i) i)(m, l5, 0, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	e = al
	goto s
t:
	d = Fn3730(m, e+32, 531341, 361)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if d == 0 {
		U = E
		V = e
		goto p
	}
	*I(p.Add(a, v(u(c))+1108)) = d
	if l0 == 0 {
		goto u
	}
	ar = m.T0[l0].(func(*base.Module, i, i) i)(m, l5, c+1108)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	h = ar
v:
	*I(p.Add(a, v(u(c))+1116)) = h
	if l6 == 0 {
		goto w
	}
	if l7 != 0 {
		x = l7
		H = l8
		goto h
	}
	if l9 != 0 {
		goto x
	}
	av = Fn4194(m, c+80, 1024, 1, l10)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	w = av
y:
	F = 0
	if F < w {
		x = c + 80
		H = w
		goto h
	}
	Fn2571(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn2573(m, 531341, 374, 313229)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	G = 0
	Fn2574(m, 9, 111, G, G)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	j = F
d:
	k = 0
	l = j
	n = e
	o = d
	goto c
u:
	at = m.T0[l1].(func(*base.Module, i, i, i) i)(m, l5, c+1108, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	h = at
	goto v
e:
	k = O
	l = f
	n = e
	o = d
	goto c
i:
	T = Fn4207(m, l4, l3, c+80, d, R)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+1116)) = T
	k = base.B2i32(0 < T)
	l = S
	n = e
	o = d
	goto c
w:
	Q = 0
	*B(p.Add(a, v(u(c))+80)) = b(Q)
	R = h
	S = Q
	goto i
h:
	J = 0
	if l6 != 0 {
		goto z
	}
	K = 0
A:
	aD = Fn4485(m, c, K)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD < 1 {
		j = J
		goto d
	}
	aF = Fn2778(m, l6, 9490676, c, x, H, 1, c+16, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		j = J
		goto d
	}
	if x != c+80 {
		goto B
	}
	Fn3737(m, c+80, 1024)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
B:
	L = 0
	*B(p.Add(a, v(u(c))+80)) = b(L)
	Fn4195(m, c+80, 10)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if l6 != 0 {
		goto C
	}
	N = 0
D:
	Fn4196(m, c+80, D, N, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	f = Fn2713(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if f == 0 {
		j = L
		goto d
	}
	O = 0
	aM = Fn2735(m, f, l6, O, c+16, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto e
	}
	aO = Fn2725(m, f, d, c+1112, d, h)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto e
	}
	aQ = *I(p.Add(a, v(u(c))+1112))
	aR = Fn2730(m, f, d+aQ, c+1116)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto e
	}
	aT = *I(p.Add(a, v(u(c))+1116))
	aU = *I(p.Add(a, v(u(c))+1112))
	P = aT + aU
	*I(p.Add(a, v(u(c))+1116)) = P
	R = P
	S = f
	goto i
x:
	ax = m.T0[l9].(func(*base.Module, i, i, i, i) i)(m, c+80, 1024, 1, l10)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	w = ax
	goto y
z:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 12, 4)))
	K = aC
	goto A
C:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 12, 4)))
	N = aJ
	goto D
}
func Fn6067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, d, k, S, e, T, U, V, o, W, f, X, Y, q, Z, D i
	var E, aa, ab, r, ac, ad, ae, F, G, af, ag, ah, ai, s, aj, K i
	var ak, al, t, am, an, L, ao, ap, l, aq, ar, as, w, at, au, N i
	var av, O, aw, P, x, g, ax, y, Q, ay, n, az, aA, aB, z, aC i
	var aD, aE, aF, aG, aH, A, aI, aJ, aK, C, aL, c i
	var aM, aN j
	R = m.G0
	d = R - 16
	m.G0 = d
	k = 1
	if l1 == 0 {
		c = k
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if S == 0 {
		c = k
		goto b
	}
	e = Fn3819(m, l1, 356095)
	a = m.M
	if e == 0 {
		goto e
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if T == 5 {
		goto i
	}
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 525907, 81, 132481)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 57, 103, o, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = o
b:
	m.G0 = d + 16
	return c
e:
	G = Fn3819(m, l1, 294005)
	a = m.M
	if G == 0 {
		goto c
	}
	af = Fn3847(m, G, d+12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn2573(m, 525907, 105, 132481)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 57, 103, s, s)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = s
	goto b
i:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if f&1 != 0 {
		goto k
	}
	if 4294967282 < u(f+-17) {
		goto l
	}
k:
	Fn2571(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn2573(m, 525907, 85, 132481)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 57, 118, q, q)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		c = q
		goto b
	}
a:
	return 0
l:
	D = *I(p.Add(a, v(u(e))+8))
	if D == 0 {
		F = f
		goto f
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if E&1 == 0 {
		goto m
	}
	Fn2571(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn2573(m, 525907, 91, 132481)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 57, 120, r, r)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	c = r
	goto b
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = F
	goto e
m:
	if f == 0 {
		goto n
	}
	base.MemoryCopy(m, l0+40, D, f)
n:
	ad = E | 8
	*B(p.Add(a, u(l0))) = b(ad)
	ae = *I(p.Add(a, v(u(e))+12))
	F = ae
	goto f
c:
	l = Fn3819(m, l1, 492698)
	a = m.M
	if l == 0 {
		goto g
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if aq == 5 {
		goto o
	}
	Fn2571(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn2573(m, 525907, 122, 132481)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 57, 103, w, w)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = w
	goto b
j:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if 4294967288 < u(K+-14) {
		goto p
	}
	Fn2571(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn2573(m, 525907, 110, 132481)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 57, 109, t, t)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = t
	goto b
p:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	L = 15 - K
	if an == L {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = L
	ao = i(*B(p.Add(a, u(l0))))
	ap = ao & 251
	*B(p.Add(a, u(l0))) = b(ap)
	goto c
h:
	Fn2571(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn2573(m, 525907, 127, 132481)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	C = 0
	Fn2574(m, 57, 115, C, C)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	c = C
	goto b
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 0
	goto h
g:
	n = Fn3819(m, l1, 460606)
	a = m.M
	if n == 0 {
		c = k
		goto b
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if az == 5 {
		goto q
	}
	Fn2571(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn2573(m, 525907, 136, 132481)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 57, 103, z, z)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = z
	goto b
o:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	N = *I(p.Add(a, v(u(l))+8))
	if au != 13 {
		goto d
	}
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(N+5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+45)), 0, 8))) = aM
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = aN
	*I(p.Add(a, v(u(l0))+16)) = 13
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 51, 1))))
	O = 8
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))))
	P = av<<(uint(O)%32) | aw
	if u(P) < u(O) {
		goto d
	}
	x = P + -8
	g = *I(p.Add(a, v(u(l0))+8))
	ax = i(*B(p.Add(a, u(l0))))
	if ax&1 != 0 {
		y = x
		goto r
	}
	if u(x) < u(g) {
		goto d
	}
	y = x - g
r:
	Q = 8
	ay = y<<(uint(Q)%32) | i(u(y&65280)>>(uint(Q)%32))
	*H(p.Add(a, v(u(l0))+51)) = h(ay)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = g
	if g == 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+20)) = g
	goto g
q:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	if aD == 4 {
		aE = *I(p.Add(a, v(u(n))+8))
		aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = aF
		c = k
		goto b
	}
	Fn2571(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn2573(m, 525907, 140, 132481)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	A = 0
	Fn2574(m, 57, 109, A, A)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	c = A
	goto b
}
func Fn7895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, am, b, B, d, C, an, ao, ap, D, e, aq, bo, j, k, bp i
	var ar, as, at, au, E, av, F, G, H, aw, J, ax, K, L, N, ay i
	var az, O, aA, f, aB, bq, l, n, br, aC, aD, aE, aF, P, aG, aH i
	var Q, y, o, aI, g, q, bs, aJ, aK, aL, aM, R, aN, S, T, aO i
	var U, aP, V, W, X, aQ, aR, Y, aS, h, aT, bt, r, s, bu, aU i
	var aV, aW, aX, Z, aY, aa, aZ, a0, t, a1, ab, ac, a2, a3, a4, a5 i
	var a6, z, a7, bv, w, a8, x, bw, a9, ba, bb, bc, c, ad, A, bx i
	var bd, be, bf, bg, bh, ae, bi, af, bj, ag, ah, ai, aj, ak, bk, bl i
	var bm, bn i
	_, _, _, _, _ = bp, br, bs, bu, bw
	if l0 == l1 {
		bn = l2
		goto d
	}
	al = l1 - l0
	am = 2
	b = al >> (uint(am) % 32)
	if b < am {
		goto e
	}
	B = i(u(b+-2) >> 1)
	d = B
f:
	if u(B) < u(d) {
		goto c
	}
	C = 2
	an = l0 + d<<(uint(C)%32)
	ao = 1
	ap = d << (uint(ao) % 32)
	D = ap | ao
	e = l0 + D<<(uint(C)%32)
	aq = ap + C
	if aq < b {
		goto g
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	au = e
	E = bo
	av = D
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if E < F {
		goto c
	}
	H = au
	J = an
	K = E
	N = av
	G = H
	aw = J
	ax = K
	L = N
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4))) = ax
	if B < L {
		goto j
	}
	ay = 1
	az = L << (uint(ay) % 32)
	O = az | ay
	aA = 2
	f = l0 + O<<(uint(aA)%32)
	aB = az + aA
	if aB < b {
		goto k
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aF = f
	P = bq
	aG = O
l:
	if F <= P {
		H = aF
		J = G
		K = P
		N = aG
		G = H
		aw = J
		ax = K
		L = N
		goto i
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = F
c:
	if 0 < d {
		d = d + -1
		goto f
	}
e:
	if l1 == l2 {
		aZ = l1
		goto m
	}
	aH = l0 + 8
	Q = l0 + 4
	y = l1
n:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aI <= o {
		goto a
	}
	*I(p.Add(a, u(y))) = aI
	*I(p.Add(a, u(l0))) = o
	if b < 2 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if al != 8 {
		goto o
	}
	aM = Q
	R = g
	aN = 1
p:
	if R < o {
		goto a
	}
	T = aM
	U = l0
	V = R
	X = aN
	S = T
	aO = U
	aP = V
	W = X
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4))) = aP
	if i(u(b+-2)>>1) < W {
		goto r
	}
	aQ = 1
	aR = W << (uint(aQ) % 32)
	Y = aR | aQ
	aS = 2
	h = l0 + Y<<(uint(aS)%32)
	aT = aR + aS
	if aT < b {
		goto s
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aX = h
	Z = bt
	aY = Y
t:
	if o <= Z {
		T = aX
		U = S
		V = Z
		X = aY
		S = T
		aO = U
		aP = V
		W = X
		goto q
	}
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = o
a:
	aa = y + 4
	if aa != l2 {
		y = aa
		goto n
	}
	aZ = aa
m:
	if b < 2 {
		goto u
	}
	a0 = l1
	t = b
v:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ab = l0
	ac = 0
w:
	a2 = 1
	a3 = ac << (uint(a2) % 32)
	a4 = a3 | a2
	a5 = 2
	a6 = ab + ac<<(uint(a5)%32)
	z = a6 + 4
	a7 = a3 + a5
	if a7 < t {
		goto x
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bc = bv
	c = z
	ad = a4
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = bc
	if ad <= i(u(t+-2)>>1) {
		ab = c
		ac = ad
		goto w
	}
	A = a0 + -4
	if c != A {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = a1
b:
	if 2 < t {
		a0 = A
		t = t + -1
		goto v
	}
u:
	bn = aZ
d:
	return bn
g:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	bp = base.B2i32(j < k)
	if j < k {
		goto A
	}
	ar = e
B:
	if j < k {
		goto C
	}
	as = D
D:
	if k < j {
		goto E
	}
	at = k
F:
	au = ar
	E = at
	av = as
	goto h
A:
	ar = e + 4
	goto B
C:
	as = aq
	goto D
E:
	at = j
	goto F
k:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	br = base.B2i32(l < n)
	if l < n {
		goto G
	}
	aC = f
H:
	if l < n {
		goto I
	}
	aD = O
J:
	if n < l {
		goto K
	}
	aE = n
L:
	aF = aC
	P = aE
	aG = aD
	goto l
G:
	aC = f + 4
	goto H
I:
	aD = aB
	goto J
K:
	aE = l
	goto L
o:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	bs = base.B2i32(g < q)
	if g < q {
		goto M
	}
	aJ = 1
N:
	if g < q {
		goto O
	}
	aK = Q
P:
	if q < g {
		goto Q
	}
	aL = q
R:
	aM = aK
	R = aL
	aN = aJ
	goto p
M:
	aJ = 2
	goto N
O:
	aK = aH
	goto P
Q:
	aL = g
	goto R
s:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	bu = base.B2i32(r < s)
	if r < s {
		goto S
	}
	aU = h
T:
	if r < s {
		goto U
	}
	aV = Y
V:
	if s < r {
		goto W
	}
	aW = s
X:
	aX = aU
	Z = aW
	aY = aV
	goto t
S:
	aU = h + 4
	goto T
U:
	aV = aT
	goto V
W:
	aW = r
	goto X
x:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	a8 = a6 + 8
	x = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	bw = base.B2i32(w < x)
	if w < x {
		goto Y
	}
	a9 = a4
Z:
	if w < x {
		goto aa
	}
	ba = z
ab:
	if x < w {
		goto ac
	}
	bb = x
ad:
	bc = bb
	c = ba
	ad = a9
	goto y
Y:
	a9 = a7
	goto Z
aa:
	ba = a8
	goto ab
ac:
	bb = w
	goto ad
z:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = bx
	*I(p.Add(a, u(A))) = a1
	bd = 2
	be = (c - l0 + 4) >> (uint(bd) % 32)
	if be < bd {
		goto b
	}
	bf = i(u(be+-2) >> 1)
	bg = l0 + bf<<2
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	ae = *I(p.Add(a, u(c)))
	if ae <= bh {
		goto b
	}
	af = bh
	ag = c
	ai = bg
	ak = bf
	bi = af
	bj = ag
	ah = ai
	aj = ak
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4))) = bi
	if aj == 0 {
		goto af
	}
	bk = i(u(aj+-1) >> 1)
	bl = l0 + bk<<2
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	if bm < ae {
		af = bm
		ag = ah
		ai = bl
		ak = bk
		bi = af
		bj = ag
		ah = ai
		aj = ak
		goto ae
	}
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = ae
	goto b
}
func Fn7900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, am, b, B, d, C, an, ao, ap, D, e, aq, bo, j, k, bp i
	var ar, as, at, au, E, av, F, G, H, aw, J, ax, K, L, N, ay i
	var az, O, aA, f, aB, bq, l, n, br, aC, aD, aE, aF, P, aG, aH i
	var Q, y, o, aI, g, q, bs, aJ, aK, aL, aM, R, aN, S, T, aO i
	var U, aP, V, W, X, aQ, aR, Y, aS, h, aT, bt, r, s, bu, aU i
	var aV, aW, aX, Z, aY, aa, aZ, a0, t, a1, ab, ac, a2, a3, a4, a5 i
	var a6, z, a7, bv, w, a8, x, bw, a9, ba, bb, bc, c, ad, A, bx i
	var bd, be, bf, bg, bh, ae, bi, af, bj, ag, ah, ai, aj, ak, bk, bl i
	var bm, bn i
	_, _, _, _, _ = bp, br, bs, bu, bw
	if l0 == l1 {
		bn = l2
		goto d
	}
	al = l1 - l0
	am = 2
	b = al >> (uint(am) % 32)
	if b < am {
		goto e
	}
	B = i(u(b+-2) >> 1)
	d = B
f:
	if u(B) < u(d) {
		goto c
	}
	C = 2
	an = l0 + d<<(uint(C)%32)
	ao = 1
	ap = d << (uint(ao) % 32)
	D = ap | ao
	e = l0 + D<<(uint(C)%32)
	aq = ap + C
	if aq < b {
		goto g
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	au = e
	E = bo
	av = D
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if u(E) < u(F) {
		goto c
	}
	H = au
	J = an
	K = E
	N = av
	G = H
	aw = J
	ax = K
	L = N
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4))) = ax
	if B < L {
		goto j
	}
	ay = 1
	az = L << (uint(ay) % 32)
	O = az | ay
	aA = 2
	f = l0 + O<<(uint(aA)%32)
	aB = az + aA
	if aB < b {
		goto k
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aF = f
	P = bq
	aG = O
l:
	if u(F) <= u(P) {
		H = aF
		J = G
		K = P
		N = aG
		G = H
		aw = J
		ax = K
		L = N
		goto i
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = F
c:
	if 0 < d {
		d = d + -1
		goto f
	}
e:
	if l1 == l2 {
		aZ = l1
		goto m
	}
	aH = l0 + 8
	Q = l0 + 4
	y = l1
n:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(aI) <= u(o) {
		goto a
	}
	*I(p.Add(a, u(y))) = aI
	*I(p.Add(a, u(l0))) = o
	if b < 2 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if al != 8 {
		goto o
	}
	aM = Q
	R = g
	aN = 1
p:
	if u(R) < u(o) {
		goto a
	}
	T = aM
	U = l0
	V = R
	X = aN
	S = T
	aO = U
	aP = V
	W = X
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4))) = aP
	if i(u(b+-2)>>1) < W {
		goto r
	}
	aQ = 1
	aR = W << (uint(aQ) % 32)
	Y = aR | aQ
	aS = 2
	h = l0 + Y<<(uint(aS)%32)
	aT = aR + aS
	if aT < b {
		goto s
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aX = h
	Z = bt
	aY = Y
t:
	if u(o) <= u(Z) {
		T = aX
		U = S
		V = Z
		X = aY
		S = T
		aO = U
		aP = V
		W = X
		goto q
	}
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = o
a:
	aa = y + 4
	if aa != l2 {
		y = aa
		goto n
	}
	aZ = aa
m:
	if b < 2 {
		goto u
	}
	a0 = l1
	t = b
v:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ab = l0
	ac = 0
w:
	a2 = 1
	a3 = ac << (uint(a2) % 32)
	a4 = a3 | a2
	a5 = 2
	a6 = ab + ac<<(uint(a5)%32)
	z = a6 + 4
	a7 = a3 + a5
	if a7 < t {
		goto x
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bc = bv
	c = z
	ad = a4
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = bc
	if ad <= i(u(t+-2)>>1) {
		ab = c
		ac = ad
		goto w
	}
	A = a0 + -4
	if c != A {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = a1
b:
	if 2 < t {
		a0 = A
		t = t + -1
		goto v
	}
u:
	bn = aZ
d:
	return bn
g:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	bp = base.B2i32(u(j) < u(k))
	if u(j) < u(k) {
		goto A
	}
	ar = e
B:
	if u(j) < u(k) {
		goto C
	}
	as = D
D:
	if u(k) < u(j) {
		goto E
	}
	at = k
F:
	au = ar
	E = at
	av = as
	goto h
A:
	ar = e + 4
	goto B
C:
	as = aq
	goto D
E:
	at = j
	goto F
k:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	br = base.B2i32(u(l) < u(n))
	if u(l) < u(n) {
		goto G
	}
	aC = f
H:
	if u(l) < u(n) {
		goto I
	}
	aD = O
J:
	if u(n) < u(l) {
		goto K
	}
	aE = n
L:
	aF = aC
	P = aE
	aG = aD
	goto l
G:
	aC = f + 4
	goto H
I:
	aD = aB
	goto J
K:
	aE = l
	goto L
o:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	bs = base.B2i32(u(g) < u(q))
	if u(g) < u(q) {
		goto M
	}
	aJ = 1
N:
	if u(g) < u(q) {
		goto O
	}
	aK = Q
P:
	if u(q) < u(g) {
		goto Q
	}
	aL = q
R:
	aM = aK
	R = aL
	aN = aJ
	goto p
M:
	aJ = 2
	goto N
O:
	aK = aH
	goto P
Q:
	aL = g
	goto R
s:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	bu = base.B2i32(u(r) < u(s))
	if u(r) < u(s) {
		goto S
	}
	aU = h
T:
	if u(r) < u(s) {
		goto U
	}
	aV = Y
V:
	if u(s) < u(r) {
		goto W
	}
	aW = s
X:
	aX = aU
	Z = aW
	aY = aV
	goto t
S:
	aU = h + 4
	goto T
U:
	aV = aT
	goto V
W:
	aW = r
	goto X
x:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	a8 = a6 + 8
	x = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	bw = base.B2i32(u(w) < u(x))
	if u(w) < u(x) {
		goto Y
	}
	a9 = a4
Z:
	if u(w) < u(x) {
		goto aa
	}
	ba = z
ab:
	if u(x) < u(w) {
		goto ac
	}
	bb = x
ad:
	bc = bb
	c = ba
	ad = a9
	goto y
Y:
	a9 = a7
	goto Z
aa:
	ba = a8
	goto ab
ac:
	bb = w
	goto ad
z:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = bx
	*I(p.Add(a, u(A))) = a1
	bd = 2
	be = (c - l0 + 4) >> (uint(bd) % 32)
	if be < bd {
		goto b
	}
	bf = i(u(be+-2) >> 1)
	bg = l0 + bf<<2
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	ae = *I(p.Add(a, u(c)))
	if u(ae) <= u(bh) {
		goto b
	}
	af = bh
	ag = c
	ai = bg
	ak = bf
	bi = af
	bj = ag
	ah = ai
	aj = ak
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4))) = bi
	if aj == 0 {
		goto af
	}
	bk = i(u(aj+-1) >> 1)
	bl = l0 + bk<<2
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	if u(bm) < u(ae) {
		af = bm
		ag = ah
		ai = bl
		ak = bk
		bi = af
		bj = ag
		ah = ai
		aj = ak
		goto ae
	}
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = ae
	goto b
}
func Fn7905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, am, b, B, d, C, an, ao, ap, D, e, aq, bo, j, k, bp i
	var ar, as, at, au, E, av, F, G, H, aw, J, ax, K, L, N, ay i
	var az, O, aA, f, aB, bq, l, n, br, aC, aD, aE, aF, P, aG, aH i
	var Q, y, o, aI, g, q, bs, aJ, aK, aL, aM, R, aN, S, T, aO i
	var U, aP, V, W, X, aQ, aR, Y, aS, h, aT, bt, r, s, bu, aU i
	var aV, aW, aX, Z, aY, aa, aZ, a0, t, a1, ab, ac, a2, a3, a4, a5 i
	var a6, z, a7, bv, w, a8, x, bw, a9, ba, bb, bc, c, ad, A, bx i
	var bd, be, bf, bg, bh, ae, bi, af, bj, ag, ah, ai, aj, ak, bk, bl i
	var bm, bn i
	_, _, _, _, _ = bp, br, bs, bu, bw
	if l0 == l1 {
		bn = l2
		goto d
	}
	al = l1 - l0
	am = 2
	b = al >> (uint(am) % 32)
	if b < am {
		goto e
	}
	B = i(u(b+-2) >> 1)
	d = B
f:
	if u(B) < u(d) {
		goto c
	}
	C = 2
	an = l0 + d<<(uint(C)%32)
	ao = 1
	ap = d << (uint(ao) % 32)
	D = ap | ao
	e = l0 + D<<(uint(C)%32)
	aq = ap + C
	if aq < b {
		goto g
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	au = e
	E = bo
	av = D
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if u(E) < u(F) {
		goto c
	}
	H = au
	J = an
	K = E
	N = av
	G = H
	aw = J
	ax = K
	L = N
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4))) = ax
	if B < L {
		goto j
	}
	ay = 1
	az = L << (uint(ay) % 32)
	O = az | ay
	aA = 2
	f = l0 + O<<(uint(aA)%32)
	aB = az + aA
	if aB < b {
		goto k
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aF = f
	P = bq
	aG = O
l:
	if u(F) <= u(P) {
		H = aF
		J = G
		K = P
		N = aG
		G = H
		aw = J
		ax = K
		L = N
		goto i
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = F
c:
	if 0 < d {
		d = d + -1
		goto f
	}
e:
	if l1 == l2 {
		aZ = l1
		goto m
	}
	aH = l0 + 8
	Q = l0 + 4
	y = l1
n:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(aI) <= u(o) {
		goto a
	}
	*I(p.Add(a, u(y))) = aI
	*I(p.Add(a, u(l0))) = o
	if b < 2 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if al != 8 {
		goto o
	}
	aM = Q
	R = g
	aN = 1
p:
	if u(R) < u(o) {
		goto a
	}
	T = aM
	U = l0
	V = R
	X = aN
	S = T
	aO = U
	aP = V
	W = X
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4))) = aP
	if i(u(b+-2)>>1) < W {
		goto r
	}
	aQ = 1
	aR = W << (uint(aQ) % 32)
	Y = aR | aQ
	aS = 2
	h = l0 + Y<<(uint(aS)%32)
	aT = aR + aS
	if aT < b {
		goto s
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aX = h
	Z = bt
	aY = Y
t:
	if u(o) <= u(Z) {
		T = aX
		U = S
		V = Z
		X = aY
		S = T
		aO = U
		aP = V
		W = X
		goto q
	}
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = o
a:
	aa = y + 4
	if aa != l2 {
		y = aa
		goto n
	}
	aZ = aa
m:
	if b < 2 {
		goto u
	}
	a0 = l1
	t = b
v:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ab = l0
	ac = 0
w:
	a2 = 1
	a3 = ac << (uint(a2) % 32)
	a4 = a3 | a2
	a5 = 2
	a6 = ab + ac<<(uint(a5)%32)
	z = a6 + 4
	a7 = a3 + a5
	if a7 < t {
		goto x
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bc = bv
	c = z
	ad = a4
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = bc
	if ad <= i(u(t+-2)>>1) {
		ab = c
		ac = ad
		goto w
	}
	A = a0 + -4
	if c != A {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = a1
b:
	if 2 < t {
		a0 = A
		t = t + -1
		goto v
	}
u:
	bn = aZ
d:
	return bn
g:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	bp = base.B2i32(u(j) < u(k))
	if u(j) < u(k) {
		goto A
	}
	ar = e
B:
	if u(j) < u(k) {
		goto C
	}
	as = D
D:
	if u(k) < u(j) {
		goto E
	}
	at = k
F:
	au = ar
	E = at
	av = as
	goto h
A:
	ar = e + 4
	goto B
C:
	as = aq
	goto D
E:
	at = j
	goto F
k:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	br = base.B2i32(u(l) < u(n))
	if u(l) < u(n) {
		goto G
	}
	aC = f
H:
	if u(l) < u(n) {
		goto I
	}
	aD = O
J:
	if u(n) < u(l) {
		goto K
	}
	aE = n
L:
	aF = aC
	P = aE
	aG = aD
	goto l
G:
	aC = f + 4
	goto H
I:
	aD = aB
	goto J
K:
	aE = l
	goto L
o:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	bs = base.B2i32(u(g) < u(q))
	if u(g) < u(q) {
		goto M
	}
	aJ = 1
N:
	if u(g) < u(q) {
		goto O
	}
	aK = Q
P:
	if u(q) < u(g) {
		goto Q
	}
	aL = q
R:
	aM = aK
	R = aL
	aN = aJ
	goto p
M:
	aJ = 2
	goto N
O:
	aK = aH
	goto P
Q:
	aL = g
	goto R
s:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	bu = base.B2i32(u(r) < u(s))
	if u(r) < u(s) {
		goto S
	}
	aU = h
T:
	if u(r) < u(s) {
		goto U
	}
	aV = Y
V:
	if u(s) < u(r) {
		goto W
	}
	aW = s
X:
	aX = aU
	Z = aW
	aY = aV
	goto t
S:
	aU = h + 4
	goto T
U:
	aV = aT
	goto V
W:
	aW = r
	goto X
x:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	a8 = a6 + 8
	x = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	bw = base.B2i32(u(w) < u(x))
	if u(w) < u(x) {
		goto Y
	}
	a9 = a4
Z:
	if u(w) < u(x) {
		goto aa
	}
	ba = z
ab:
	if u(x) < u(w) {
		goto ac
	}
	bb = x
ad:
	bc = bb
	c = ba
	ad = a9
	goto y
Y:
	a9 = a7
	goto Z
aa:
	ba = a8
	goto ab
ac:
	bb = w
	goto ad
z:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = bx
	*I(p.Add(a, u(A))) = a1
	bd = 2
	be = (c - l0 + 4) >> (uint(bd) % 32)
	if be < bd {
		goto b
	}
	bf = i(u(be+-2) >> 1)
	bg = l0 + bf<<2
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	ae = *I(p.Add(a, u(c)))
	if u(ae) <= u(bh) {
		goto b
	}
	af = bh
	ag = c
	ai = bg
	ak = bf
	bi = af
	bj = ag
	ah = ai
	aj = ak
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4))) = bi
	if aj == 0 {
		goto af
	}
	bk = i(u(aj+-1) >> 1)
	bl = l0 + bk<<2
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	if u(bm) < u(ae) {
		af = bm
		ag = ah
		ai = bl
		ak = bk
		bi = af
		bj = ag
		ah = ai
		aj = ak
		goto ae
	}
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = ae
	goto b
}
func Fn7982(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var am, an, o, f, ao, ap, aq, q, ar, as, g, at, r, s, t, w i
	var au, av, j, aw, x, y, z, A, ax, ay, k, az, C, D, E, l i
	var aA, F, G, I, J, aB, aC, d, aD, K, L, N, aE, O, P, Q i
	var R, aF, aG, n, aH, S, T, U, e, aI, V, W, X, aJ, Y, Z i
	var aa, ab, aK, aL, c, aM, ac, ad, ae, aN, af, ag, ah, aO, ai, aj i
	var ak, al, aP, aQ i
	if 999999 < u(l1) {
		if 99999999 < u(l1) {
			n = base.I32_div_u_s(l1, i(100000000))
			if 999999999 < u(l1) {
				c = 1
				aM = i(*H(p.Add(a, base.MemoryEA(m, v(u(n<<(uint(c)%32))), 9685504, 2))))
				*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(aM)
				ac = l1 - n*100000000
				ad = 1000000
				ae = base.I32_div_u_s(ac, ad)
				aN = i(*H(p.Add(a, base.MemoryEA(m, v(u(ae<<(uint(c)%32))), 9685504, 2))))
				*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 2))) = h(aN)
				af = ac - ae*ad
				ag = 10000
				ah = base.I32_div_u_s(af, ag)
				aO = i(*H(p.Add(a, base.MemoryEA(m, v(u(ah<<(uint(c)%32))), 9685504, 2))))
				*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(aO)
				ai = af - ah*ag
				aj = 65535
				ak = 100
				al = base.I32_div_u_s(ai&aj, ak)
				aP = i(*H(p.Add(a, base.MemoryEA(m, v(u(al<<(uint(c)%32))), 9685504, 2))))
				*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 2))) = h(aP)
				aQ = i(*H(p.Add(a, base.MemoryEA(m, v(u((ai-al*ak)&aj<<(uint(c)%32))), 9685504, 2))))
				*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 2))) = h(aQ)
				return l0 + 10
			}
			aH = n | 48
			*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(aH)
			S = base.I32_rem_u_s(l1, i(100000000))
			T = 1000000
			U = base.I32_div_u_s(S, T)
			e = 1
			aI = i(*H(p.Add(a, base.MemoryEA(m, v(u(U<<(uint(e)%32))), 9685504, 2))))
			*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 2))) = h(aI)
			V = S - U*T
			W = 10000
			X = base.I32_div_u_s(V, W)
			aJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(X<<(uint(e)%32))), 9685504, 2))))
			*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 2))) = h(aJ)
			Y = V - X*W
			Z = 65535
			aa = 100
			ab = base.I32_div_u_s(Y&Z, aa)
			aK = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab<<(uint(e)%32))), 9685504, 2))))
			*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 2))) = h(aK)
			aL = i(*H(p.Add(a, base.MemoryEA(m, v(u((Y-ab*aa)&Z<<(uint(e)%32))), 9685504, 2))))
			*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 7, 2))) = h(aL)
			return l0 + 9
		}
		k = base.I32_div_u_s(l1, i(1000000))
		if 9999999 < u(l1) {
			d = 1
			aD = i(*H(p.Add(a, base.MemoryEA(m, v(u(k<<(uint(d)%32))), 9685504, 2))))
			*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(aD)
			K = l1 - k*1000000
			L = 10000
			N = base.I32_div_u_s(K, L)
			aE = i(*H(p.Add(a, base.MemoryEA(m, v(u(N<<(uint(d)%32))), 9685504, 2))))
			*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 2))) = h(aE)
			O = K - N*L
			P = 65535
			Q = 100
			R = base.I32_div_u_s(O&P, Q)
			aF = i(*H(p.Add(a, base.MemoryEA(m, v(u(R<<(uint(d)%32))), 9685504, 2))))
			*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(aF)
			aG = i(*H(p.Add(a, base.MemoryEA(m, v(u((O-R*Q)&P<<(uint(d)%32))), 9685504, 2))))
			*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 2))) = h(aG)
			return l0 + 8
		}
		az = k + 48
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(az)
		C = base.I32_rem_u_s(l1, i(1000000))
		D = 10000
		E = base.I32_div_u_s(C, D)
		l = 1
		aA = i(*H(p.Add(a, base.MemoryEA(m, v(u(E<<(uint(l)%32))), 9685504, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 2))) = h(aA)
		F = C - E*D
		G = 65535
		I = 100
		J = base.I32_div_u_s(F&G, I)
		aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(J<<(uint(l)%32))), 9685504, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 2))) = h(aB)
		aC = i(*H(p.Add(a, base.MemoryEA(m, v(u((F-J*I)&G<<(uint(l)%32))), 9685504, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 2))) = h(aC)
		return l0 + 7
	}
	if 9999 < u(l1) {
		g = base.I32_div_u_s(l1, i(10000))
		if 99999 < u(l1) {
			j = 1
			aw = i(*H(p.Add(a, base.MemoryEA(m, v(u(g<<(uint(j)%32))), 9685504, 2))))
			*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(aw)
			x = l1 - g*10000
			y = 65535
			z = 100
			A = base.I32_div_u_s(x&y, z)
			ax = i(*H(p.Add(a, base.MemoryEA(m, v(u(A<<(uint(j)%32))), 9685504, 2))))
			*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 2))) = h(ax)
			ay = i(*H(p.Add(a, base.MemoryEA(m, v(u((x-A*z)&y<<(uint(j)%32))), 9685504, 2))))
			*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(ay)
			return l0 + 6
		}
		at = g | 48
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(at)
		r = base.I32_rem_u_s(l1, i(10000))
		s = 100
		t = base.I32_div_u_s(r, s)
		w = 1
		au = i(*H(p.Add(a, base.MemoryEA(m, v(u(t<<(uint(w)%32))), 9685504, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 2))) = h(au)
		av = i(*H(p.Add(a, base.MemoryEA(m, v(u((r-t*s)&65535<<(uint(w)%32))), 9685504, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 2))) = h(av)
		return l0 + 5
	}
	if 99 < u(l1) {
		o = l1 & 65535
		f = base.I32_div_u_s(o, i(100))
		if 999 < u(l1) {
			q = 1
			ar = i(*H(p.Add(a, base.MemoryEA(m, v(u(f<<(uint(q)%32))), 9685504, 2))))
			*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(ar)
			as = i(*H(p.Add(a, base.MemoryEA(m, v(u((l1-f*100)&65535<<(uint(q)%32))), 9685504, 2))))
			*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 2))) = h(as)
			return l0 + 4
		}
		ao = f | 48
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(ao)
		ap = base.I32_rem_u_s(o, i(100))
		aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(ap<<1)), 9685504, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 2))) = h(aq)
		return l0 + 3
	}
	if 9 < u(l1) {
		an = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1<<1)), 9685504, 2))))
		*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(an)
		return l0 + 2
	}
	am = l1 | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(am)
	return l0 + 1
}
func Fn9329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aH, c, ac, ad, ae, af, aI, aJ, C, aK, z, aL, aM, q, ag, aN i
	var aO, ah, aP, aQ, aR, aS, D, r, e, aT, ai, aU, aV, aW, aX, f i
	var aj, aY, aZ, a0, a1, a2, a3, ak, a4, a5, al, am, E, a6, d, U i
	var a7, an, ao, ap, g, a8, A, V, a9, ba, bb, bc, bd, be, bf, bg i
	var W, bh, bi, X, bj, bk, Y, bl, bm, bn, F, bo, bp, bq, br, bs i
	var aq, Z, bt, bu, bv, G, s, t, w, K, L, bw, x, ar, bx, by i
	var as, bz, bA, bB, bC, N, bD, aa, at, au, o, av, O, l, n, k i
	var aw, ax, P, ay, Q, az, R, ab, aA, S, aB, T, aC, aD, aE, aF i
	var bE, bF, bG, y i
	var aG, bH, bI j
	_, _, _, _, _, _ = aL, aQ, aW, bu, bA, bF
	aH = m.G0
	c = aH - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = l0
	*I(p.Add(a, v(u(c))+52)) = 2
	ac = 256
	ad = Fn9462(m, l1, 0, ac)
	a = m.M
	if ad != 0 {
		goto o
	}
	ae = ac
p:
	af = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = ae + af
	*I(p.Add(a, v(u(c))+16)) = l1
	*I(p.Add(a, v(u(c))+12)) = 12
	aG = 0
	*J(p.Add(a, v(u(c))+24)) = aG
	aI = m.G1
	*I(p.Add(a, v(u(c))+8)) = c + 52
	aJ = Fn9478(m, l1)
	a = m.M
	C = aI + 28
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = z
	*J(p.Add(a, v(u(c))+44)) = aG
	*J(p.Add(a, v(u(c))+36)) = 2
	*I(p.Add(a, v(u(c))+20)) = aJ + af
	*I(p.Add(a, v(u(c))+32)) = c + 8
	aL = base.B2i32(l3 == z)
	if l3 == z {
		goto q
	}
	base.MemoryFill(m, l2, i(0), l3)
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 2
	aM = m.G0
	q = aM - 32
	m.G0 = q
	ag = Fn9172(m, 3, 1, 6, q+28)
	a = m.M
	if ag == 0 {
		goto r
	}
	aN = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aN+28)), 0, 4))) = ag
	D = -1
g:
	m.G0 = q + 32
	if D < 0 {
		y = z
		goto a
	}
	r = D
s:
	e = Fn9358(m, r, 238545)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	if e != 0 {
		goto t
	}
	ai = Fn9118(m, r)
	a = m.M
	if ai != 0 {
		goto u
	}
h:
	y = 0
a:
	m.G0 = c + 64
	return y
o:
	ae = ad - l1
	goto p
r:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	ah = Fn9163(m, aO, 1)
	a = m.M
	if ah != 0 {
		aP = *I(p.Add(a, v(u(q))+28))
		aQ = Fn9096(m, aP)
		a = m.M
		aR = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(aR+28)), 0, 4))) = ah
		D = -1
		goto g
	}
	aS = *I(p.Add(a, v(u(q))+28))
	D = aS
	goto g
b:
	bF = Fn9373(m, e)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
	goto h
i:
	*I(p.Add(a, u(C))) = 29
	goto b
v:
	bD = *I(p.Add(a, u(l4)))
	if bD == 0 {
		goto d
	}
	if u(l3) < 4 {
		goto d
	}
	aa = i(u(l3) >> 2)
	at = 3
	au = aa & at
	if u(aa+-1) < u(at) {
		aA = 0
		goto w
	}
	o = l2
	av = 0
x:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	l = 24
	n = 65280
	k = 8
	*I(p.Add(a, u(o))) = O<<(uint(l)%32) | O&n<<(uint(k)%32) | (i(u(O)>>(uint(k)%32))&n | i(u(O)>>(uint(l)%32)))
	aw = 4
	ax = o + aw
	P = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	*I(p.Add(a, u(ax))) = P<<(uint(l)%32) | P&n<<(uint(k)%32) | (i(u(P)>>(uint(k)%32))&n | i(u(P)>>(uint(l)%32)))
	ay = o + k
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	*I(p.Add(a, u(ay))) = Q<<(uint(l)%32) | Q&n<<(uint(k)%32) | (i(u(Q)>>(uint(k)%32))&n | i(u(Q)>>(uint(l)%32)))
	az = o + 12
	R = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	*I(p.Add(a, u(az))) = R<<(uint(l)%32) | R&n<<(uint(k)%32) | (i(u(R)>>(uint(k)%32))&n | i(u(R)>>(uint(l)%32)))
	ab = av + aw
	if aa&1073741820 != ab {
		o = o + 16
		av = ab
		goto x
	}
	aA = ab
w:
	if au == 0 {
		goto d
	}
	S = l2 + aA<<2
	aB = au
y:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	aC = 24
	aD = 65280
	aE = 8
	*I(p.Add(a, u(S))) = T<<(uint(aC)%32) | T&aD<<(uint(aE)%32) | (i(u(T)>>(uint(aE)%32))&aD | i(u(T)>>(uint(aC)%32)))
	aF = aB + -1
	if aF != 0 {
		S = S + 4
		aB = aF
		goto y
	}
d:
	bE = *I(p.Add(a, u(l2)))
	if bE == 2 {
		y = e
		goto a
	}
	goto i
t:
	aV = *I(p.Add(a, v(u(c))+60))
	if 256 < aV {
		y = e
		goto a
	}
	aW = 9720752
	aX = m.G0
	f = aX - 112
	m.G0 = f
	base.MemoryFill(m, f+2, i(0), i(110))
	aj = i(*H(p.Add(a, base.MemoryEA(m, 9720752, 0, 2))))
	if aj&65535 != 1 {
		goto z
	}
	aY = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(aY)
	aZ = i(*H(p.Add(a, base.MemoryEA(m, 9720752, 2, 2))))
	a0 = Fn9318(m, aZ)
	a = m.M
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 2))) = h(a0)
	a1 = *I(p.Add(a, base.MemoryEA(m, 9720752, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 6, 4))) = a1
A:
	ak = Fn9182(m, r, f+2)
	a = m.M
	if ak != 0 {
		goto B
	}
	al = 0
C:
	m.G0 = f + 112
	if -1 < al {
		goto D
	}
	am = *I(p.Add(a, u(C)))
	switch am + -2 {
	case 0, 12:
		goto E
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto b
	default:
	}
	if am != 44 {
		goto b
	}
E:
	*I(p.Add(a, u(C))) = aK
	y = e
	goto a
c:
	return 0
u:
	aU = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aU+28)), 0, 4))) = ai
	goto h
D:
	E = c + 24
	a6 = m.G0
	d = a6 - 128
	m.G0 = d
	U = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	if U != 0 {
		goto F
	}
	a7 = m.G1
	an = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(a7+an)), 0, 4))) = an
	F = -1
e:
	m.G0 = d + 128
	if F < 0 {
		goto b
	}
	bo = Fn9393(m, l2, l3, 1, e)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	if bo != 0 {
		goto v
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if -1 < bq {
		goto G
	}
	br = *I(p.Add(a, u(e)))
	Z = br
j:
	if i(u(Z)>>5)&1 != 0 {
		goto b
	}
	bt = *I(p.Add(a, u(l4)))
	if bt != 0 {
		goto i
	}
	bu = Fn9373(m, e)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto c
	}
	*I(p.Add(a, u(l4))) = 1
	G = *I(p.Add(a, v(u(c))+52))
	s = 24
	t = 65280
	w = 8
	*I(p.Add(a, v(u(c))+52)) = G<<(uint(s)%32) | G&t<<(uint(w)%32) | (i(u(G)>>(uint(w)%32))&t | i(u(G)>>(uint(s)%32)))
	K = *I(p.Add(a, v(u(c))+56))
	*I(p.Add(a, v(u(c))+56)) = K<<(uint(s)%32) | K&t<<(uint(w)%32) | (i(u(K)>>(uint(w)%32))&t | i(u(K)>>(uint(s)%32)))
	L = *I(p.Add(a, v(u(c))+60))
	*I(p.Add(a, v(u(c))+60)) = L<<(uint(s)%32) | L&t<<(uint(w)%32) | (i(u(L)>>(uint(w)%32))&t | i(u(L)>>(uint(s)%32)))
	if l3 == z {
		goto H
	}
	base.MemoryFill(m, l2, i(0), l3)
H:
	*I(p.Add(a, u(l2))) = 2
	bw = m.G0
	x = bw - 32
	m.G0 = x
	ar = Fn9172(m, 3, 1, 6, x+28)
	a = m.M
	if ar == 0 {
		goto I
	}
	bx = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bx+28)), 0, 4))) = ar
	N = -1
k:
	m.G0 = x + 32
	if 0 <= N {
		r = N
		goto s
	}
	y = 0
	goto a
l:
	al = -1
	goto C
J:
	a5 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(a5+28)), 0, 4))) = 65535
	goto l
z:
	if aj&65535 != 3 {
		goto J
	}
	a2 = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(a2)
	base.MemoryCopy(m, f+4, i(9720754), i(22))
	a3 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+26)), 0, 1))) = b(a3)
	goto A
B:
	a4 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(a4+28)), 0, 4))) = ak
	goto l
F:
	ao = 0
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	g = *I(p.Add(a, u(E)))
	if g != 0 {
		goto K
	}
	a8 = Fn9146(m, r, U, ap, ao, d+124)
	a = m.M
	Y = a8
L:
	if Y == 0 {
		goto M
	}
	bl = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bl+28)), 0, 4))) = Y
	F = -1
	goto e
f:
	bn = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bn+28)), 0, 4))) = 65535
	F = -1
	goto e
K:
	A = *I(p.Add(a, v(u(E))+4))
	base.MemoryFill(m, d+14, i(0), i(110))
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if u(A) < 16 {
		goto m
	}
	if V&65535 != 1 {
		goto m
	}
	a9 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 1))) = b(a9)
	ba = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 2))))
	bb = Fn9318(m, ba)
	a = m.M
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 2))) = h(bb)
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 18, 4))) = bc
n:
	bk = Fn9183(m, r, U, ap, ao, d+14, d+124)
	a = m.M
	Y = bk
	goto L
m:
	if u(A) < 32 {
		goto N
	}
	if V&65535 == 2 {
		bd = 2
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 1))) = b(bd)
		be = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 2))))
		bf = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
		bg = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
		W = 16
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 38, 4))) = base.I32_rotr(bg, W)
		*I(p.Add(a, v(u(d))+34)) = base.I32_rotr(bf, W)
		bH = *J(p.Add(a, base.MemoryEA(m, v(u(g+W)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d+26)), 0, 8))) = bH
		bh = Fn9318(m, be)
		a = m.M
		*H(p.Add(a, v(u(d))+16)) = h(bh)
		bI = *J(p.Add(a, v(u(g))+8))
		*J(p.Add(a, v(u(d))+18)) = bI
		goto n
	}
N:
	if u(A) < 3 {
		goto f
	}
	if V&65535 != 3 {
		goto f
	}
	bi = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 1))) = b(bi)
	X = A + -2
	if 107 < u(X) {
		goto f
	}
	if X == 0 {
		goto O
	}
	base.MemoryCopy(m, d+16, g+2, X)
O:
	bj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+14+A)), 0, 1))) = b(bj)
	goto n
M:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 124, 4)))
	F = bm
	goto e
G:
	bs = Fn9369(m, e)
	a = m.M
	aq = *I(p.Add(a, u(e)))
	if bs == 0 {
		Z = aq
		goto j
	}
	Fn9370(m, e)
	a = m.M
	Z = aq
	goto j
I:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 4)))
	as = Fn9163(m, by, 1)
	a = m.M
	if as != 0 {
		bz = *I(p.Add(a, v(u(x))+28))
		bA = Fn9096(m, bz)
		a = m.M
		bB = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(bB+28)), 0, 4))) = as
		N = -1
		goto k
	}
	bC = *I(p.Add(a, v(u(x))+28))
	N = bC
	goto k
}
func Fn13191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, V, W, k, X, l, Y, n, Z, o, aa, q, r, ab, s, ac i
	var t, ad, w, ae, x, y, z, af, ag, A, ah, ai, C, D, aj, ak i
	var E, al, F, am, e, G, H, K, an, L, ao, f, ap, N, aq, O i
	var P, Q, ar, as, c, R, g, d i
	var at, S, au, T, av, aw, ax j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch h {
	case 0:
		goto c
	case 1, 2, 3, 8, 9:
		goto h
	case 4, 5:
		goto i
	case 6:
		goto j
	case 7, 12, 17, 18:
		goto k
	case 10, 14:
		goto l
	case 11, 19:
		goto m
	case 13:
		goto n
	case 15:
		goto d
	case 16:
		goto o
	default:
	}
	switch h + -245 {
	case 0:
		goto p
	case 1:
		goto c
	case 2, 3, 8, 9:
		goto d
	case 4, 5, 6, 7:
		goto q
	case 10:
		goto r
	default:
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	c = V
a:
	R = 2
	switch c {
	case 0:
		goto e
	case 1, 2, 3, 8, 9, 13, 16:
		g = R
		goto f
	case 4, 5:
		goto s
	case 6, 7, 10, 11, 12, 14, 15, 17, 18, 19:
		goto g
	default:
	}
	switch c + -244 {
	case 0:
		g = R
		goto f
	case 1, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto g
	case 2:
		goto e
	default:
	}
	g = -1
f:
	d = g
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 4))) = d
	return 0
j:
	aq = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(aq)
	O = 15
	*B(p.Add(a, v(u(l0))+98)) = b(O)
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	*I(p.Add(a, v(u(l0))+44)) = P
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l0))+48)) = ax
	Q = 65535
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 88, 4)))
	as = base.I32_rem_u_s(Q, ar)
	*I(p.Add(a, v(u(l0))+80)) = as ^ Q
	c = O
	goto a
m:
	ap = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(ap)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	N = 11
	*B(p.Add(a, v(u(l0))+98)) = b(N)
	*I(p.Add(a, v(u(l0))+80)) = 17
	c = N
	goto a
l:
	ao = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(ao)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	f = 10
	*B(p.Add(a, v(u(l0))+98)) = b(f)
	*I(p.Add(a, v(u(l0))+80)) = f
	c = f
	goto a
k:
	an = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(an)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	L = 12
	*B(p.Add(a, v(u(l0))+98)) = b(L)
	*I(p.Add(a, v(u(l0))+80)) = 26
	c = L
	goto a
q:
	al = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(al)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	*I(p.Add(a, v(u(l0))+44)) = F
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l0))+48)) = aw
	am = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 88, 4)))
	e = 0 - am
	*I(p.Add(a, v(u(l0))+80)) = e
	if 65535 < u(e) {
		goto t
	}
	G = 15
	*B(p.Add(a, v(u(l0))+98)) = b(G)
	c = G
	goto a
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 2
	*I(p.Add(a, v(u(l0))+44)) = 16044356
	D = 245
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(D)
	aj = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(aj)
	*I(p.Add(a, v(u(l0))+80)) = -1
	ak = *I(p.Add(a, base.MemoryEA(m, 12, 16044356, 4)))
	if ak&4096 != 0 {
		goto u
	}
	E = 3
v:
	*I(p.Add(a, v(u(l0))+52)) = E
	c = D
	goto a
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 2
	*I(p.Add(a, v(u(l0))+44)) = 15060140
	A = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(A)
	ah = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(ah)
	*I(p.Add(a, v(u(l0))+80)) = 16777216
	ai = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if ai&4096 != 0 {
		goto w
	}
	C = 3
x:
	*I(p.Add(a, v(u(l0))+52)) = C
	c = A
	goto a
d:
	ae = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(ae)
	x = 15
	*B(p.Add(a, v(u(l0))+98)) = b(x)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	*I(p.Add(a, v(u(l0))+44)) = y
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, v(u(l0))+48)) = av
	z = 65535
	af = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 88, 4)))
	ag = base.I32_rem_u_s(z, af)
	*I(p.Add(a, v(u(l0))+80)) = ag ^ z
	c = x
	goto a
i:
	ad = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(ad)
	w = 5
	*B(p.Add(a, v(u(l0))+98)) = b(w)
	*I(p.Add(a, v(u(l0))+80)) = 23
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	c = w
	goto a
c:
	ab = 30
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(ab)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	s = 246
	*B(p.Add(a, v(u(l0))+98)) = b(s)
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	au = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	T = base.I64_extend_i32_u(ac^67) * au
	if base.I32_wrap_i64(j(v(T)>>32)) != 0 {
		goto y
	}
	t = base.I32_wrap_i64(T)
z:
	*I(p.Add(a, v(u(l0))+80)) = t
	c = s
	goto a
n:
	Z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(Z)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	o = 13
	*B(p.Add(a, v(u(l0))+98)) = b(o)
	aa = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))) = b(aa)
	q = *I(p.Add(a, base.MemoryEA(m, 88, 15078284, 4)))
	if 1073741823 < u(q) {
		goto A
	}
	r = q << 2
B:
	*I(p.Add(a, v(u(l0))+80)) = r
	c = o
	goto a
o:
	Y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))) = b(Y)
	*I(p.Add(a, v(u(l0))+80)) = 64
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	n = 16
	*B(p.Add(a, v(u(l0))+98)) = b(n)
	c = n
	goto a
h:
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(W)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	k = 8
	*B(p.Add(a, v(u(l0))+98)) = b(k)
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))) = b(X)
	at = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	S = at * 21
	if base.I32_wrap_i64(j(v(S)>>32)) != 0 {
		goto C
	}
	l = base.I32_wrap_i64(S)
D:
	*I(p.Add(a, v(u(l0))+80)) = l
	c = k
	goto a
C:
	l = -1
	goto D
A:
	r = -1
	goto B
y:
	t = -1
	goto z
w:
	C = 1
	goto x
u:
	E = 1
	goto v
t:
	if !(16777215 < u(e)) {
		H = 250
		*B(p.Add(a, v(u(l0))+98)) = b(H)
		c = H
		goto a
	}
	K = 251
	*B(p.Add(a, v(u(l0))+98)) = b(K)
	c = K
	goto a
g:
	d = 0
	goto b
s:
	d = 1
	goto b
e:
	d = 4
	goto b
}
func Fn15199(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, c, d, ac, e, ad, z, A, C, D, E, t, F, n, w, k i
	var l, g, f, ae, G, af, H, h, K, L, ag, ah, ai, aj, N, ak i
	var al, x, O, am, an, ao, ap, aq, P, ar, Q, as, at, au, av, aw i
	var ax, ay, az, aA, R, aB, y, T, aC, U, V, W, aD, aE, aF, aG i
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, X, Y, Z, aa, o i
	var q, r, s, aS, aT, aU, aV, aW, aX i
	var aY, aZ, a0, a1, a2 j
	_, _, _, _, _, _, _, _, _, _ = ae, ag, ai, ap, ay, aG, aI, aO, aQ, aV
	ab = m.G0
	c = ab - 336
	m.G0 = c
	d = Fn15194(m, c+184)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	e = Fn15194(m, c+36)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if A < 0 {
		goto i
	}
	C = l1
j:
	D = 8
	E = e + D
	t = 0
	F = z
	n = A
	w = C
	k = t
	l = t
	g = t
	f = t
k:
	ae = base.B2i32(base.I32_extend8_s(n) < 0)
	if base.I32_extend8_s(n) < 0 {
		goto l
	}
	G = l1
m:
	af = *I(p.Add(a, v(u(l1))+4))
	if base.I32_extend8_s(n) < 0 {
		goto n
	}
	H = n & 255
o:
	if w == G+H {
		goto p
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if (l|g)&1 != 0 {
		goto f
	}
	if h != 96 {
		goto f
	}
	Y = k ^ 1
	Z = f
q:
	aa = 0
	o = Y
	q = aa
	r = aa
	s = Z
c:
	aS = *I(p.Add(a, u(l1)))
	aT = i(*B(p.Add(a, v(u(l1))+11)))
	F = aS
	n = aT
	w = w + 1
	k = o
	l = q
	g = r
	f = s
	goto k
d:
	return
a:
	aU = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aV = Fn15197(m, d)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto d
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto d
i:
	C = z
	goto j
g:
	Y = 0
	Z = X
	goto q
r:
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = a0
	a1 = *J(p.Add(a, v(u(c))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = a1
	aX = 32
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c+aX)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = aA
	R = 20
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(c+R)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+R)), 0, 4))) = aB
	y = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = y
	T = y + -12
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+aC)), 0, 4))) = U
	V = 9686584
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = V
	W = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(e))+8)) = W
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 55, 1))))
	if -1 < aD {
		goto s
	}
	aE = *I(p.Add(a, v(u(e))+44))
	aF = *I(p.Add(a, v(u(e))+52))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
s:
	*I(p.Add(a, v(u(e))+12)) = 9686480
	aG = Fn8423(m, e+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn8075(m, e+64)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = y
	aK = *I(p.Add(a, u(T)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aK)), 0, 4))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = V
	*I(p.Add(a, v(u(d))+8)) = W
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 55, 1))))
	if -1 < aL {
		goto t
	}
	aM = *I(p.Add(a, v(u(d))+44))
	aN = *I(p.Add(a, v(u(d))+52))
	Fn9018(m, aM, aN&2147483647)
	a = m.M
t:
	*I(p.Add(a, v(u(d))+12)) = 9686480
	aO = Fn8423(m, d+16)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn8075(m, d+64)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.G0 = c + 336
	return
b:
	ax = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ay = Fn15197(m, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto a
p:
	if f != 0 {
		goto h
	}
	N = 12
	Fn15195(m, c+24, d+N, c+N)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if x < 0 {
		goto u
	}
	O = x
v:
	if -1 < x {
		goto w
	}
	am = *I(p.Add(a, v(u(c))+24))
	an = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, am, an&2147483647)
	a = m.M
w:
	if O == 0 {
		goto h
	}
	ao = 37
	*B(p.Add(a, v(u(c))+24)) = b(ao)
	ap = Fn9639(m, E, c+24, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
h:
	P = 12
	Fn15195(m, c+24, d+P, c+P)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	Q = 12
	Fn15195(m, c+Q, e+Q, c+335)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto x
	}
	goto r
l:
	G = F
	goto m
n:
	H = af
	goto o
f:
	if (k|g)&1 != 0 {
		goto y
	}
	if h == 39 {
		K = 0
		o = K
		q = l ^ 1
		r = K
		s = f
		goto c
	}
y:
	if (k|l)&1 != 0 {
		goto e
	}
	if h != 34 {
		goto z
	}
	L = 0
	o = L
	q = L
	r = g ^ 1
	s = f
	goto c
e:
	if f != 0 {
		goto A
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(h)
	ag = Fn9639(m, d+D, c+24, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	o = k
	q = l
	r = g
	s = 0
	goto c
z:
	if g&1 != 0 {
		goto e
	}
	if h == 32 {
		X = f
		goto g
	}
	if h != 64 {
		goto e
	}
	X = f + 1
	goto g
A:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(h)
	ai = Fn9639(m, E, c+24, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	o = k
	q = l
	r = g
	s = f
	goto c
u:
	O = al
	goto v
x:
	at = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < au {
		goto B
	}
	av = *I(p.Add(a, v(u(c))+24))
	aw = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, av, aw&2147483647)
	a = m.M
B:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto b
}
func Fn16453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var b9, l, e, b, f, y, g, aD, h, n, z, o, A, aE, aF, aG i
	var aH, aI, aJ, aK, aL, aM, ca, cb, C, aN, R, cc, S, T, cd, ae i
	var U, D, q, E, F, aO, aP, aQ, aR, aS, aT, aU, aV, aW, ce, cf i
	var j, aX, cg, aY, aZ, a0, a1, a2, V, W, X, a3, af, ag, G, H i
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, ch, ci, k, bd, cj, be, ah i
	var ai, bf, bg, ck, bh, bi, bj, bk, aj, ak, al, bl, J, K, bm, bn i
	var bo, bp, bq, br, bs, bt, bu, cl, cm, r, Y, am, bv, bw, bx, by i
	var cn, co, cp, bz, bA, bB, an, ao, ap, bC, L, N, bD, bE, bF, bG i
	var bH, bI, bJ, bK, bL, cq, cr, s, Z, aq, bM, bN, bO, O, d, P i
	var c, t, bP, cs, ar, bQ, as, at, bR, ct, au, bS, aa, bT, bU, bV i
	var av, ab, aw, bW, bX, w, cu, x, ax, bY, ay, cv, bZ, b0, az, ac i
	var aA, cw, aB, cx, b1, Q, b2, b3, b4, ad, b5, b6, b7, b8, aC i
	b9 = m.G0
	l = b9 - 16
	m.G0 = l
	if l5 == 0 {
		goto a
	}
	e = l0
	b = l1
	f = l2
	y = l4
	g = l5
k:
	if y <= l7 {
		goto h
	}
	if g <= l7 {
		goto h
	}
	if y == 0 {
		goto a
	}
	aD = 0
	h = aD
	n = aD - y
l:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = e + h
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if aE == aF {
		goto m
	}
	C = base.B2i32(u(aE) < u(aF))
b:
	if C != 0 {
		goto n
	}
	aN = n + 1
	if aN != 0 {
		h = h + 4
		n = aN
		goto l
	}
a:
	m.G0 = l + 16
	return
n:
	bh = 0 - n
	if g <= bh {
		goto o
	}
	bi = 2
	bj = base.I32_div_s(g, bi)
	bk = b + bj<<(uint(bi)%32)
	if o != b {
		goto p
	}
	bv = b
	bw = b
	bx = o
q:
	O = bj
	d = bk
	P = (bv - bw) >> 2
	c = bx
r:
	t = l + 4
	if c != b {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = d
	*I(p.Add(a, u(t))) = d
i:
	b2 = P + O
	b3 = g - O
	b4 = 0 - (P + n)
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if g-b2-n <= b2 {
		goto t
	}
	Fn16453(m, o, c, ad, l3, P, O, l6, l7)
	a = m.M
	b5 = ad
	b6 = d
	b7 = f
	b8 = b4
	aC = b3
u:
	if aC != 0 {
		e = b5
		b = b6
		f = b7
		y = b8
		g = aC
		goto k
	}
	goto a
h:
	if g < y {
		goto v
	}
	if e == b {
		goto a
	}
	R = 0
w:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(e+R)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l6+R)), 0, 4))) = cc
	S = R + 4
	if e+S != b {
		R = S
		goto w
	}
	U = e
	D = b
	q = l6
x:
	if D == f {
		goto y
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if aO == aP {
		goto z
	}
	j = base.B2i32(u(aO) < u(aP))
c:
	if j != 0 {
		goto A
	}
	aX = q
B:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = cg
	if j != 0 {
		goto C
	}
	aY = 0
D:
	aZ = 4
	if j != 0 {
		goto E
	}
	a0 = aZ
F:
	a1 = q + a0
	if l6+S == a1 {
		goto a
	}
	U = U + aZ
	D = D + aY
	q = a1
	goto x
m:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 1, 1))))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 1, 1))))
	if aG != aH {
		C = base.B2i32(u(aG) < u(aH))
		goto b
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 2, 1))))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 2, 1))))
	if aI != aJ {
		C = base.B2i32(u(aI) < u(aJ))
		goto b
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 3, 1))))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 3, 1))))
	if aK != aL {
		C = base.B2i32(u(aK) < u(aL))
		goto b
	}
	aM = 4
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	cb = Fn9463(m, z+aM, A+aM, ca+-4)
	a = m.M
	C = i(u(cb) >> 31)
	goto b
G:
	V = b
	W = l6 + ae
	X = f + -4
H:
	if V == e {
		goto I
	}
	a3 = -4
	af = V + a3
	ag = W + a3
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if a4 == a5 {
		goto J
	}
	k = base.B2i32(u(a4) < u(a5))
d:
	if k != 0 {
		goto K
	}
	bd = ag
L:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = cj
	if k != 0 {
		goto M
	}
	be = V
N:
	if k != 0 {
		goto O
	}
	ah = ag
P:
	if ah == l6 {
		goto a
	}
	V = be
	W = ah
	X = X + -4
	goto H
v:
	if b == f {
		goto a
	}
	T = 0
Q:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(b+T)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l6+T)), 0, 4))) = cd
	ae = T + 4
	if b+ae != f {
		T = ae
		goto Q
	}
	goto G
y:
	a2 = l6 - q + S
	if a2 == 0 {
		goto a
	}
	base.MemoryCopy(m, U, q, a2)
	goto a
z:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 1, 1))))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 1, 1))))
	if aQ != aR {
		j = base.B2i32(u(aQ) < u(aR))
		goto c
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 2, 1))))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 2, 1))))
	if aS != aT {
		j = base.B2i32(u(aS) < u(aT))
		goto c
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 3, 1))))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 3, 1))))
	if aU != aV {
		j = base.B2i32(u(aU) < u(aV))
		goto c
	}
	aW = 4
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	cf = Fn9463(m, E+aW, F+aW, ce+-4)
	a = m.M
	j = i(u(cf) >> 31)
	goto c
A:
	aX = D
	goto B
C:
	aY = 4
	goto D
E:
	a0 = 0
	goto F
I:
	ai = 0
R:
	bf = ai + -4
	bg = W + bf
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(X+ai)), 0, 4))) = ck
	if bg != l6 {
		ai = bf
		goto R
	}
	goto a
J:
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 1, 1))))
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 1, 1))))
	if a6 != a7 {
		k = base.B2i32(u(a6) < u(a7))
		goto d
	}
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 2, 1))))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 2, 1))))
	if a8 != a9 {
		k = base.B2i32(u(a8) < u(a9))
		goto d
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 3, 1))))
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 3, 1))))
	if ba != bb {
		k = base.B2i32(u(ba) < u(bb))
		goto d
	}
	bc = 4
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ci = Fn9463(m, G+bc, H+bc, ch+-4)
	a = m.M
	k = i(u(ci) >> 31)
	goto d
K:
	bd = af
	goto L
M:
	be = af
	goto N
O:
	ah = W
	goto P
o:
	if n != -1 {
		goto S
	}
	by = e + h
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4)))
	co = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(by))) = co
	*I(p.Add(a, u(b))) = cn
	goto a
p:
	aj = (b - e - h) >> 2
	ak = o
T:
	al = i(u(aj) >> 1)
	bl = ak + al<<2
	J = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if bm == bn {
		goto U
	}
	r = base.B2i32(u(bm) < u(bn))
e:
	if r != 0 {
		goto V
	}
	Y = bl + 4
W:
	if r != 0 {
		goto X
	}
	am = aj + (al ^ -1)
Y:
	if am != 0 {
		aj = am
		ak = Y
		goto T
	}
	bv = Y
	bw = e + h
	bx = Y
	goto q
U:
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 1, 1))))
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 1, 1))))
	if bo != bp {
		r = base.B2i32(u(bo) < u(bp))
		goto e
	}
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 2, 1))))
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 2, 1))))
	if bq != br {
		r = base.B2i32(u(bq) < u(br))
		goto e
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 3, 1))))
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 3, 1))))
	if bs != bt {
		r = base.B2i32(u(bs) < u(bt))
		goto e
	}
	bu = 4
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	cm = Fn9463(m, J+bu, K+bu, cl+-4)
	a = m.M
	r = i(u(cm) >> 31)
	goto e
V:
	Y = ak
	goto W
X:
	am = al
	goto Y
S:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = cp
	bz = 2
	bA = base.I32_div_s(bh, bz)
	bB = e + bA<<(uint(bz)%32) + h
	if f != b {
		goto Z
	}
	bM = f
	bN = f
	bO = b
aa:
	O = (bN - bM) >> 2
	d = bO
	P = bA
	c = bB
	goto r
Z:
	an = (f - b) >> 2
	ao = b
ab:
	ap = i(u(an) >> 1)
	bC = ao + ap<<2
	L = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if bD == bE {
		goto ac
	}
	s = base.B2i32(u(bD) < u(bE))
f:
	if s != 0 {
		goto ad
	}
	Z = ao
ae:
	if s != 0 {
		goto af
	}
	aq = ap
ag:
	if aq != 0 {
		an = aq
		ao = Z
		goto ab
	}
	bM = b
	bN = Z
	bO = Z
	goto aa
ac:
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 1, 1))))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 1, 1))))
	if bF != bG {
		s = base.B2i32(u(bF) < u(bG))
		goto f
	}
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 2, 1))))
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 2, 1))))
	if bH != bI {
		s = base.B2i32(u(bH) < u(bI))
		goto f
	}
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 3, 1))))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 3, 1))))
	if bJ != bK {
		s = base.B2i32(u(bJ) < u(bK))
		goto f
	}
	bL = 4
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(l+12)), 0, 4)))
	cr = Fn9463(m, L+bL, N+bL, cq+-4)
	a = m.M
	s = i(u(cr) >> 31)
	goto f
ad:
	Z = bC + 4
	goto ae
af:
	aq = an + (ap ^ -1)
	goto ag
s:
	if b == d {
		*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = b
		*I(p.Add(a, u(t))) = c
		goto i
	}
	bP = c + 4
	if bP != b {
		goto ah
	}
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ar = d - b
	if ar == 0 {
		goto ai
	}
	base.MemoryCopy(m, c, bP, ar)
ai:
	bQ = c + ar
	*I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 4))) = cs
	Q = bQ
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = d
	*I(p.Add(a, u(t))) = Q
	goto i
ah:
	if b+4 != d {
		goto aj
	}
	as = d + -4
	at = as - c
	bR = d - at
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if as == c {
		goto j
	}
	if at == 0 {
		goto j
	}
	base.MemoryCopy(m, bR, c, at)
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = ct
	Q = bR
	goto g
aj:
	au = b - c
	bS = 2
	aa = au >> (uint(bS) % 32)
	bT = d - b
	bU = bT >> (uint(bS) % 32)
	if aa == bU {
		goto ak
	}
	av = aa
	aw = bU
	bV = av
	ab = aw
al:
	bW = base.I32_rem_s(bV, ab)
	if bW != 0 {
		av = ab
		aw = bW
		bV = av
		ab = aw
		goto al
	}
	bX = c + ab<<2
am:
	w = bX + -4
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ax = w + au
	ay = w
	x = ax
	bY = ay
an:
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 4))) = cv
	bZ = 2
	b0 = (d - x) >> (uint(bZ) % 32)
	if aa < b0 {
		goto ao
	}
	az = c + (aa-b0)<<(uint(bZ)%32)
ap:
	if az != w {
		ax = az
		ay = x
		x = ax
		bY = ay
		goto an
	}
	*I(p.Add(a, u(x))) = cu
	if w != c {
		bX = w
		goto am
	}
	Q = c + bT
	goto g
ak:
	ac = 0
aq:
	aA = c + ac
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	aB = b + ac
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	*I(p.Add(a, u(aA))) = cx
	*I(p.Add(a, u(aB))) = cw
	if aA+4 == b {
		Q = b
		goto g
	}
	b1 = 4
	if aB+b1 != d {
		ac = ac + b1
		goto aq
	}
	Q = b
	goto g
ao:
	az = x + au
	goto ap
t:
	Fn16453(m, ad, d, f, l3, b4, b3, l6, l7)
	a = m.M
	b5 = o
	b6 = c
	b7 = ad
	b8 = P
	aC = O
	goto u
}
func Fn18242(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, q, ak, f, E, al, am, an, ao, ap, aq, ar, as, at, c, F i
	var G, r, au, g, H, av, aw, ax, ay, az, aA, aB, aC, aD, d, J i
	var aE, K, aF, aG, aH, aI, aJ, aK, aL, L, aM, aN, aO, N, aP, aQ i
	var aR, aS, O, P, aT, aU, aV, Q, aW, s, t, R, S, aX, aY, aZ i
	var a0, h, w, a1, a2, a3, a4, a5, T, V, a6, a7, a8, k, a9, ba i
	var l, x, W, bb, bc, e, bd, X, be, Y, Z, y, aa, ab, z, n i
	var A, ac, ad, bf, bg, bh, C, bi, ae, bj, bk, bl, af, bm, D i
	var o, ag, ah, bn, ai, bo j
	_ = a4
	aj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(aj)
	q = *I(p.Add(a, v(u(l0))+44))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	if q == E {
		goto d
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	an = Fn9471(m, al, am)
	a = m.M
	if an != 0 {
		goto e
	}
d:
	ao = *I(p.Add(a, u(f)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 144, 4)))
	aq = m.T0[ap].(func(*base.Module, i, i) i)(m, f, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = aq
f:
	if c != 0 {
		goto g
	}
	F = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(F)
	if F == 0 {
		goto b
	}
c:
	return 0
e:
	as = Fn11996(m, q, f, l1)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		c = as
		goto f
	}
a:
	return 0
b:
	bk = *I(p.Add(a, v(u(l0))+44))
	bl = i(*B(p.Add(a, v(u(l0))+40)))
	if bl != 1 {
		goto h
	}
	af = 0
	*I(p.Add(a, v(u(l0))+36)) = af
	*B(p.Add(a, v(u(l0))+40)) = b(af)
	bm = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, bm)
	a = m.M
h:
	D = 0
	*B(p.Add(a, v(u(l0))+40)) = b(D)
	*I(p.Add(a, v(u(l0))+36)) = D
	*I(p.Add(a, v(u(l0))+28)) = D
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = bk
	return l0 + 24
g:
	G = l0 + 180
	r = *I(p.Add(a, v(u(l0))+44))
	au = *I(p.Add(a, v(u(l0))+116))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	if r == H {
		goto i
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	ax = Fn9471(m, av, aw)
	a = m.M
	if ax != 0 {
		goto j
	}
i:
	ay = *I(p.Add(a, u(g)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 144, 4)))
	aA = m.T0[az].(func(*base.Module, i, i) i)(m, g, G)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = aA
k:
	if d != 0 {
		goto l
	}
	J = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(J)
	if J != 0 {
		goto c
	}
	goto b
j:
	aC = Fn11996(m, r, g, G)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = aC
	goto k
l:
	aE = *I(p.Add(a, v(u(l0))+116))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 132, 4)))
	o = m.T0[aG].(func(*base.Module, i) j)(m, K)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, v(u(l0))+116))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 106, 1))))
	if aK != 0 {
		goto m
	}
	aL = m.G1
	L = aL + 384
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 8964, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 72, 4)))
	if aO != 3 {
		goto n
	}
m:
	N = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(N)
	if N != 0 {
		goto c
	}
	goto b
n:
	if -1 < o {
		goto o
	}
	aP = *I(p.Add(a, v(u(l0))+116))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 107, 1))))
	if aR == 0 {
		aS = 1
		*B(p.Add(a, v(u(l0))+106)) = b(aS)
		goto c
	}
o:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	P = *I(p.Add(a, u(c)))
	aT = *I(p.Add(a, v(u(c))+4))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 108, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 12, 4)))
	Q = m.T0[aV].(func(*base.Module, i, i, i) i)(m, O, P, P+aT)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(c))+4))
	ag = 2147483647
	if v(o) < v(ag) {
		goto p
	}
	ah = ag
q:
	t = base.I32_wrap_i64(ah)
	if u(Q) < u(t) {
		goto r
	}
	if base.B2i32(o == 0) == 0 {
		goto s
	}
	h = 0
t:
	w = l0 + 160
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if u(h) < u(a1) {
		goto u
	}
	a2 = Fn28750(m, w, h)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto c
	}
u:
	a4 = Fn28758(m, w, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+164)) = h
	return w
r:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	V = *I(p.Add(a, u(d)))
	a6 = *I(p.Add(a, v(u(d))+4))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 108, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 12, 4)))
	k = m.T0[a8].(func(*base.Module, i, i, i) i)(m, T, V, V+a6)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *I(p.Add(a, v(u(l0))+44))
	bn = j(*U(p.Add(a, base.MemoryEA(m, v(u(ba)), 88, 4))))
	l = t - Q
	ai = bn*base.I64_extend_i32_u(l) + base.I64_extend_i32_u(s)
	x = *I(p.Add(a, v(u(d))+4))
	W = *I(p.Add(a, u(L)))
	bo = j(*U(p.Add(a, base.MemoryEA(m, v(u(W)), 1504, 4))))
	if v(bo) < v(ai) {
		goto v
	}
	if k == 0 {
		goto b
	}
	e = Fn18237(m, c, l1, l0+160, base.I32_wrap_i64(ai))
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if e != 0 {
		goto w
	}
	X = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(X)
	if X != 0 {
		goto c
	}
	goto b
p:
	ah = o
	goto q
s:
	R = *I(p.Add(a, v(u(c))+8))
	S = *I(p.Add(a, u(c)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 108, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 16, 4)))
	aZ = m.T0[aY].(func(*base.Module, i, i, i, i) i)(m, R, S, S+s, t)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	h = aZ
	goto t
v:
	bb = Fn18164(m, l0, W, 487878)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	return bb
w:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Y = be + s
	Z = *I(p.Add(a, u(d)))
	if u(l) < u(k) {
		n = Y
		A = l
		goto x
	}
	y = Y
	aa = l
y:
	if x == 0 {
		goto z
	}
	base.MemoryCopy(m, y, Z, x)
z:
	ab = y + x
	z = aa - k
	if u(k) <= u(z) {
		y = ab
		aa = z
		goto y
	}
	n = ab
	A = z
x:
	if A == 0 {
		ae = n
		goto A
	}
	ac = *I(p.Add(a, v(u(d))+8))
	ad = *I(p.Add(a, u(d)))
	bf = *I(p.Add(a, v(u(d))+4))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 108, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 16, 4)))
	C = m.T0[bh].(func(*base.Module, i, i, i, i) i)(m, ac, ad, ad+bf, A)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if C == 0 {
		goto B
	}
	base.MemoryCopy(m, n, Z, C)
B:
	ae = n + C
A:
	bj = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = ae - bj
	return e
}
func Fn19329(m *base.Module, l0 int32) int32 {
	a := m.M
	var X, c, Y, r, Z, s, aa, ab, ac, ad, ae, f, af, ag, ah, g i
	var t, ai, aj, ak, al, n, am, an, ao, ap, aq, ar, as, at, au, av i
	var aw, ax, w, x, ay, az, aA, y, z, A, aB, C, E, F, G, H i
	var o, K, L, aC, N, O, h, aD, aE, aF, aG, P, Q, aH, R, aI i
	var aJ, aK, aL, aM, k, aN, S, aO, aP, T, aQ, l, aR, aS, aT, aU i
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, e, a4, a5, a6, a7, q i
	var a8, a9, ba j
	var bb, U, V, W d
	_ = ay
	X = m.G0
	c = X - 16
	m.G0 = c
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1482, 1))))
	if Y != 0 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+8)) = 6
	q = 0
h:
	m.G0 = c + 16
	return q
l:
	r = l0 + 752
	Z = *I(p.Add(a, v(u(l0))+1200))
	if Z == 0 {
		goto i
	}
	s = *I(p.Add(a, v(u(l0))+1232))
	if s == 0 {
		goto i
	}
	Fn18651(m, l0+392, s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
i:
	ab = Fn18655(m, r)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if ab != 0 {
		q = 1
		goto h
	}
	*I(p.Add(a, v(u(l0))+32)) = 0
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1488, 4)))
	ae = *I(p.Add(a, v(u(l0))+1484))
	f = *I(p.Add(a, v(u(l0))+24))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 32, 4)))
	m.T0[ag].(func(*base.Module, i))(m, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	g = l0 + 392
m:
	t = *I(p.Add(a, v(u(l0))+24))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 4)))
	ak = m.T0[aj].(func(*base.Module, i) i)(m, t)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	switch ak + 1 {
	case 0:
		goto n
	default:
	case 2:
		goto f
	}
	a8 = *J(p.Add(a, v(u(l0))+744))
	Fn20687(m, g, a8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, v(u(l0))+4))
	av = Fn18657(m, r, au, base.B2i32(ad == 0)&base.B2i32(ae&-2 == 2))
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	switch av + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		goto m
	}
c:
	return 0
b:
	a4 = *I(p.Add(a, u(f)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 36, 4)))
	m.T0[a5].(func(*base.Module, i))(m, f)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto q
	}
	q = e
	goto h
g:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2624, 4)))
	switch a1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
d:
	e = 0
	goto b
f:
	e = 1
	goto b
a:
	aW = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 36, 4)))
	m.T0[aY].(func(*base.Module, i))(m, f)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto u
	}
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto c
p:
	aT = *I(p.Add(a, v(u(l0))+4))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 1496, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aU
	Fn52178(m, 1037, 1024, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto f
o:
	ax = i(*B(p.Add(a, v(u(l0))+1481)))
	if ax != 0 {
		goto v
	}
	w = *I(p.Add(a, v(u(l0))+1484))
	if w == 0 {
		goto g
	}
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1492, 1))) = b(x)
	ay = Fn18644(m, l0+1496, l0+40, base.B2i32(w == x))
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto g
n:
	n = 0
	*B(p.Add(a, v(u(l0))+1482)) = b(n)
	am = *I(p.Add(a, v(u(l0))+1200))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 12, 4)))
	if an != 0 {
		goto w
	}
	ao = *I(p.Add(a, v(u(l0))+1484))
	if !(u(ao+-1) < 2) {
		*I(p.Add(a, v(u(l0))+8)) = 6
		e = n
		goto b
	}
w:
	ap = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1492, 1))) = b(ap)
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2624, 4)))
	switch aq {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
e:
	e = n
	goto b
y:
	as = i(*B(p.Add(a, v(u(l0))+1493)))
	if as != 1 {
		goto A
	}
	*I(p.Add(a, v(u(l0))+8)) = 2
	goto e
z:
	ar = *I(p.Add(a, v(u(l0))+1484))
	if ar != 0 {
		goto B
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	goto e
x:
	*I(p.Add(a, v(u(l0))+8)) = 0
	goto e
B:
	*I(p.Add(a, v(u(l0))+8)) = 2
	goto e
A:
	*I(p.Add(a, v(u(l0))+8)) = 1
	goto e
v:
	aA = *I(p.Add(a, v(u(l0))+1484))
	y = l0 + 1408
	z = 0
	bb = *D(p.Add(a, v(u(l0))+1448))
	A = base.I32_trunc_sat_f64_u(bb)
	aB = *I(p.Add(a, v(u(l0))+1200))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 4)))
	E = A - C
	if u(A) < u(E) {
		goto C
	}
	F = E
D:
	U = base.F64_mul(base.F64_convert_i32_u(C), d(0.9))
	V = d(1)
	if base.F64_gt(U, V) != 0 {
		goto E
	}
	W = V
F:
	G = base.I32_trunc_sat_f64_u(base.F64_ceil(base.F64_div(base.F64_convert_i32_u(F), W)))
	H = 1
	if u(H) < u(G) {
		goto G
	}
	o = H
H:
	K = 128
	if u(o) < u(K) {
		goto I
	}
	L = K
J:
	Fn16611(m, y, i(1)<<(uint(z-base.I32_clz(L+-1))%32))
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+1416))
	if N == 0 {
		goto j
	}
	O = *I(p.Add(a, v(u(l0))+1412))
	h = O
K:
	aD = Fn18644(m, h+560, g, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto k
	}
	aF = Fn18644(m, h, l0+40, base.B2i32(aA == 1))
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto k
	}
	P = h + 1120
	if P == O+N*1120 {
		goto j
	}
	h = P
	goto K
C:
	F = z
	goto D
E:
	W = U
	goto F
G:
	o = G
	goto H
I:
	L = o
	goto J
j:
	a9 = *J(p.Add(a, v(u(l0))+744))
	R = *I(p.Add(a, v(u(l0))+24))
	aI = *I(p.Add(a, v(u(l0))+4))
L:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 12, 4)))
	aL = m.T0[aK].(func(*base.Module, i) i)(m, R)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	k = 1
	switch aL + k {
	case 0:
		goto M
	default:
	case 2:
		e = k
		goto b
	}
	Fn20687(m, g, a9)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	S = 0
	aO = Fn19331(m, aI, y, 1, g, l0+1240, S, S, l0+1456)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		e = k
		goto b
	}
	goto L
N:
	Q = 0
	Fn52178(m, 1878, Q, Q)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto f
k:
	goto N
M:
	T = *I(p.Add(a, v(u(l0))+1412))
	aQ = *I(p.Add(a, v(u(l0))+1416))
	l = T
O:
	if l == T+aQ*1120 {
		goto g
	}
	aR = Fn18645(m, l+560)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		e = k
		goto b
	}
	l = l + 1120
	goto O
u:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a3 = i(*B(p.Add(a, v(u(l0))+1493)))
	if a3 != 1 {
		goto P
	}
	*I(p.Add(a, v(u(l0))+8)) = 2
	goto d
t:
	a2 = *I(p.Add(a, v(u(l0))+1484))
	if a2 != 0 {
		goto Q
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	goto d
r:
	*I(p.Add(a, v(u(l0))+8)) = 0
	goto d
Q:
	*I(p.Add(a, v(u(l0))+8)) = 2
	goto d
P:
	*I(p.Add(a, v(u(l0))+8)) = 1
	goto d
q:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn20234(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, ae, c, af, ag, ah, ai, aj, C, ak, D, s, al, k, E, am i
	var an, ao, ap, aq, ar, as, at, au, d, F, av, aw, G, ax, t, H i
	var l, ay, n, K, az, aA, aB, aC, aD, aE, aF, aG, aH, f, L, aI i
	var aJ, N, aK, aL, O, aM, w, P, aN, aO, aP, aQ, Q, aR, aS, R i
	var aT, x, S, aU, aV, aW, aX, y, T, aY, U, aZ, a0, g, o, a1 i
	var a2, a3, V, a4, W, X, Y, a5, a6, a7, a8, a9, ba, bb, bc, Z i
	var bd, be, bf, bg, bh, q, bi, bj, bk, aa, bl, z, bm, bn, ab, bo i
	var bp, A, h, bq, e, br, ac, bs, r i
	var bt, bu j
	_, _, _, _ = a2, a6, ba, bf
	ad = 0
	ae = m.G0
	c = ae - 112
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(ad)
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if af != 0 {
		goto g
	}
	ag = *I(p.Add(a, v(u(l0))+116))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	ai = Fn20222(m, l0, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	if ai == 0 {
		goto l
	}
	C = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(C)
	if C == 0 {
		goto e
	}
h:
	r = 0
f:
	m.G0 = c + 112
	return r
m:
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(H)
	*I(p.Add(a, v(u(c))+24)) = H
	*J(p.Add(a, v(u(c))+12)) = 0
	l = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, v(u(c))+20)) = l
	ay = *I(p.Add(a, v(u(l0))+116))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	if l == K {
		goto n
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	aB = Fn9471(m, az, aA)
	a = m.M
	if aB != 0 {
		goto o
	}
n:
	aC = *I(p.Add(a, u(n)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 144, 4)))
	aE = m.T0[aD].(func(*base.Module, i, i) i)(m, n, c+12)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	f = aE
p:
	if f != 0 {
		goto q
	}
	L = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(L)
	if L == 0 {
		goto r
	}
i:
	e = 0
c:
	br = i(*B(p.Add(a, v(u(c))+28)))
	if br != 1 {
		r = e
		goto f
	}
	ac = 0
	*I(p.Add(a, v(u(c))+24)) = ac
	*B(p.Add(a, v(u(c))+28)) = b(ac)
	bs = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, bs)
	a = m.M
	r = e
	goto f
e:
	av = *I(p.Add(a, v(u(l0))+44))
	aw = i(*B(p.Add(a, v(u(l0))+40)))
	if aw != 1 {
		goto s
	}
	G = 0
	*I(p.Add(a, v(u(l0))+36)) = G
	*B(p.Add(a, v(u(l0))+40)) = b(G)
	ax = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, ax)
	a = m.M
s:
	t = 0
	*B(p.Add(a, v(u(l0))+40)) = b(t)
	*I(p.Add(a, v(u(l0))+36)) = t
	*I(p.Add(a, v(u(l0))+28)) = t
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = av
	r = l0 + 24
	goto f
g:
	s = *I(p.Add(a, v(u(l0))+44))
	al = *I(p.Add(a, v(u(l0))+116))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	if s == E {
		goto t
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	ao = Fn9471(m, am, an)
	a = m.M
	if ao != 0 {
		goto u
	}
t:
	ap = *I(p.Add(a, u(k)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 144, 4)))
	ar = m.T0[aq].(func(*base.Module, i, i) i)(m, k, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	d = ar
v:
	if d != 0 {
		goto m
	}
	F = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(F)
	if F != 0 {
		goto h
	}
	goto e
l:
	ak = *I(p.Add(a, v(u(l0))+172))
	if ak != 0 {
		goto g
	}
	D = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(D)
	if D != 0 {
		goto h
	}
	goto e
d:
	return 0
u:
	at = Fn11996(m, s, k, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	d = at
	goto v
j:
	if h == 0 {
		e = A
		goto c
	}
	*I(p.Add(a, v(u(c))+4)) = h
	bq = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, h, bq-h)
	a = m.M
	e = A
	goto c
k:
	bp = *I(p.Add(a, u(c)))
	A = g
	h = bp
	goto j
b:
	bm = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if bn != 1 {
		goto w
	}
	ab = 0
	*I(p.Add(a, v(u(c))+24)) = ab
	*B(p.Add(a, v(u(c))+28)) = b(ab)
	bo = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, bo)
	a = m.M
w:
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
	goto d
o:
	aG = Fn11996(m, l, n, c+12)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	f = aG
	goto p
r:
	bj = *I(p.Add(a, v(u(l0))+44))
	bk = i(*B(p.Add(a, v(u(l0))+40)))
	if bk != 1 {
		goto x
	}
	aa = 0
	*I(p.Add(a, v(u(l0))+36)) = aa
	*B(p.Add(a, v(u(l0))+40)) = b(aa)
	bl = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, bl)
	a = m.M
x:
	z = 0
	*B(p.Add(a, v(u(l0))+40)) = b(z)
	*I(p.Add(a, v(u(l0))+36)) = z
	*I(p.Add(a, v(u(l0))+28)) = z
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = bj
	e = l0 + 24
	goto c
q:
	aI = Fn20233(m, d, l0+160)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI != 0 {
		goto y
	}
	N = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(N)
	if N != 0 {
		goto i
	}
	aK = *I(p.Add(a, v(u(l0))+44))
	aL = i(*B(p.Add(a, v(u(l0))+40)))
	if aL != 1 {
		goto z
	}
	O = 0
	*I(p.Add(a, v(u(l0))+36)) = O
	*B(p.Add(a, v(u(l0))+40)) = b(O)
	aM = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, aM)
	a = m.M
z:
	w = 0
	*B(p.Add(a, v(u(l0))+40)) = b(w)
	*I(p.Add(a, v(u(l0))+36)) = w
	*I(p.Add(a, v(u(l0))+28)) = w
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = aK
	e = l0 + 24
	goto c
y:
	P = *I(p.Add(a, v(u(l0))+172))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 116, 4)))
	aP = m.T0[aO].(func(*base.Module, i) i)(m, P)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if aP == 22 {
		goto A
	}
	Q = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Q)
	if Q != 0 {
		goto i
	}
	aR = *I(p.Add(a, v(u(l0))+44))
	aS = i(*B(p.Add(a, v(u(l0))+40)))
	if aS != 1 {
		goto B
	}
	R = 0
	*I(p.Add(a, v(u(l0))+36)) = R
	*B(p.Add(a, v(u(l0))+40)) = b(R)
	aT = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, aT)
	a = m.M
B:
	x = 0
	*B(p.Add(a, v(u(l0))+40)) = b(x)
	*I(p.Add(a, v(u(l0))+36)) = x
	*I(p.Add(a, v(u(l0))+28)) = x
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = aR
	e = l0 + 24
	goto c
A:
	*I(p.Add(a, v(u(c))+8)) = 0
	*J(p.Add(a, u(c))) = 0
	S = *I(p.Add(a, v(u(l0))+172))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 732, 4)))
	m.T0[aV].(func(*base.Module, i, i))(m, S, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, v(u(c))+4))
	y = *I(p.Add(a, u(c)))
	if aX-y == 12 {
		goto C
	}
	A = d
	h = y
	goto j
a:
	bh = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if q == 0 {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = q
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn9018(m, q, bi-q)
	a = m.M
D:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bt)
		m.ExcPending = 1
	}
	goto b
C:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aY = *I(p.Add(a, v(u(l0))+164))
	U = *I(p.Add(a, v(u(l0))+160))
	aZ = base.I32_div_s(aY-U, i(24))
	if u(T) < u(aZ) {
		goto E
	}
	Fn20231(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	g = l0 + 200
	o = U + T*24
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if a1 != 0 {
		goto F
	}
	a2 = Fn28758(m, g, f)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto k
F:
	V = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4))) = V
	a4 = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4))) = a4
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if X != 0 {
		goto G
	}
	Y = -1
H:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	a6 = Fn28764(m, g, W, Y-W+a5)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	ba = Fn28764(m, g, a8, a9)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	Z = bc + base.B2i32(X == 0)
	bd = *I(p.Add(a, u(d)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	bf = Fn28764(m, g, Z, bd+be-Z)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto k
G:
	Y = V
	goto H
}
func Fn22537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, c, d, Q, R, T, U, V, W, X, f, o, g, q, Y, Z i
	var aa, h, r, ab, ac, ad, ae, af, ag, ah, s, ai, aj, ak, al, am i
	var an, t, ao, ap, aq, l, ar, w, x, as, at, au, n, y, av, z i
	var aw, ax, ay, A, az, aA, aB, aC, C, aD, aE, aF, aG, aH, aI, D i
	var aJ, aK, aL, E, F, aM, aN, G, aO, e, aP, aQ, aR, aS, aT, aU i
	var aV, aW, aX, aY, H, aZ, a0, a1, K, a2, a3, a4, a5, L, a6, a7 i
	var a8, a9, ba, bb, N, bc, bd, be, O i
	var bf, bg, bh j
	_, _, _, _, _ = V, ad, ag, aA, a3
	P = m.G0
	c = P - 48
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 4)))
	Q = Fn14572(m, l3, 392301, 297416)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 56, 4)))
	V = Fn21535(m, Q, 37170, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, u(d)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 52, 4)))
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	O = l0 + i(k[4])
	g = l0 + 6936
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	if q == o {
		goto c
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if Y == 0 {
		goto c
	}
	Fn20658(m, c+8, g, 0, 116054, 128)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	aa = *I(p.Add(a, v(u(l1))+104))
	if aa == 0 {
		goto g
	}
	h = f
	r = 0
h:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 40, 4)))
	ad = Fn17265(m, c+8, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto i
	}
	s = r + 1
	ai = *I(p.Add(a, v(u(l1))+104))
	if u(s) < u(ai) {
		h = h + 24
		r = s
		goto h
	}
g:
	aj = i(*B(p.Add(a, v(u(c))+8)))
	if aj&1 == 0 {
		goto j
	}
	ak = *I(p.Add(a, v(u(c))+12))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	am = i(*B(p.Add(a, v(u(c))+10)))
	an = i(*B(p.Add(a, v(u(c))+9)))
	if an != 0 {
		goto k
	}
	t = 2
l:
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 10214465, 1))))
	Fn20663(m, ak, al, am, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto m
	}
j:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	if l == 0 {
		goto b
	}
	ar = *I(p.Add(a, v(u(d))+8))
	if ar == 0 {
		goto b
	}
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if x == w {
		n = l
		goto d
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if as == 0 {
		n = l
		goto d
	}
	Fn20658(m, c+32, g, 0, 157812, 128)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, v(u(d))+68))
	n = au
d:
	y = 0
	*B(p.Add(a, v(u(c))+24)) = b(y)
	*I(p.Add(a, v(u(c))+20)) = y
	*J(p.Add(a, v(u(c))+8)) = 0
	av = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+16)) = av
	z = 0
	Fn22562(m, c+32, z, c+8, n, f, z)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto n
	}
	aC = i(*B(p.Add(a, v(u(c))+24)))
	if aC != 1 {
		goto o
	}
	C = 0
	*I(p.Add(a, v(u(c))+20)) = C
	*B(p.Add(a, v(u(c))+24)) = b(C)
	aD = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, aD)
	a = m.M
o:
	aE = i(*B(p.Add(a, v(u(c))+32)))
	if aE&1 == 0 {
		goto b
	}
	aF = *I(p.Add(a, v(u(c))+36))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	aH = i(*B(p.Add(a, v(u(c))+34)))
	aI = i(*B(p.Add(a, v(u(c))+33)))
	if aI != 0 {
		goto p
	}
	D = 2
q:
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 10214465, 1))))
	Fn20663(m, aF, aG, aH, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto r
	}
b:
	E = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if F == E {
		goto e
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if aM == 0 {
		goto e
	}
	Fn20658(m, c+32, g, 0, 424663, 128)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
e:
	G = 0
	*B(p.Add(a, v(u(c))+24)) = b(G)
	*I(p.Add(a, v(u(c))+20)) = G
	*J(p.Add(a, v(u(c))+8)) = 0
	aO = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+16)) = aO
	e = *I(p.Add(a, v(u(d))+64))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	aS = i(*B(p.Add(a, v(u(e))+1)))
	aT = i(*B(p.Add(a, u(e))))
	Fn22561(m, c+8, f+aP*24, aQ, aR, aS|aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto f
	}
	aV = i(*B(p.Add(a, v(u(c))+32)))
	if aV&1 == 0 {
		goto s
	}
	aW = *I(p.Add(a, v(u(c))+36))
	aX = *I(p.Add(a, v(u(c))+8))
	aY = *I(p.Add(a, v(u(c))+12))
	H = 1
	Fn20661(m, aW, 0, aX, aY, H, H)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto f
	}
s:
	a5 = i(*B(p.Add(a, v(u(c))+24)))
	if a5 != 1 {
		goto t
	}
	L = 0
	*I(p.Add(a, v(u(c))+20)) = L
	*B(p.Add(a, v(u(c))+24)) = b(L)
	a6 = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, a6)
	a = m.M
t:
	a7 = i(*B(p.Add(a, v(u(c))+32)))
	if a7&1 == 0 {
		goto u
	}
	a8 = *I(p.Add(a, v(u(c))+36))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	ba = i(*B(p.Add(a, v(u(c))+34)))
	bb = i(*B(p.Add(a, v(u(c))+33)))
	if bb != 0 {
		goto v
	}
	N = 2
w:
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 10214465, 1))))
	Fn20663(m, a8, a9, ba, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto x
	}
u:
	m.G0 = c + 48
	return
a:
	return
i:
	af = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ag = Fn10058(m, c+8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto a
m:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	t = 3
	goto l
n:
	ax = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if ay != 1 {
		goto y
	}
	A = 0
	*I(p.Add(a, v(u(c))+20)) = A
	*B(p.Add(a, v(u(c))+24)) = b(A)
	az = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, az)
	a = m.M
y:
	aA = Fn10058(m, c+32)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto a
r:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	D = 3
	goto q
f:
	a0 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if a1 != 1 {
		goto z
	}
	K = 0
	*I(p.Add(a, v(u(c))+20)) = K
	*B(p.Add(a, v(u(c))+24)) = b(K)
	a2 = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, a2)
	a = m.M
z:
	a3 = Fn10058(m, c+32)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto a
x:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	N = 3
	goto w
}
func Fn23809(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, aa, b, e, E, ab, ac, ad, ae, F, G, H, af, ag, ah, ai i
	var aj, l, ak, al, am, K, an, ao, ap, L, aq, ar, as, at, au, av i
	var aw, ax, ay, az, N, aA, aB, aC, aD, aE, aF, aG, aH, c, aI, aJ i
	var n, O, aK, o, P, d, Q, q, aL, aM, aN, R, f, aO, r, s i
	var aP, aQ, t, T, g, U, w, V, x, aR, y, z, aS, A, C, aT i
	var aU, aV, aW, aX, aY, aZ, h, a0, a1, a2, W, X, a3, a4, Y, a5 i
	var a6, a7, a8, Z i
	var a9, ba, bb j
	_, _, _, _, _, _, _, _, _ = ac, al, aD, aG, aT, aW, aY, a0, a5
	D = 0
	aa = m.G0
	b = aa - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	E = 1
	ab = i(base.AtomicRmwXchgLane(p.Add(a, base.AtomicEA(m, D, i(17902480), 1)), 255, base.Ui32(E)))
	if ab&E == D {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	ac = Fn7950(m, b, 1249054, 70)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto e
	}
	ae = *I(p.Add(a, v(u(b))+4))
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if F < 0 {
		goto k
	}
	G = F
l:
	H = Fn52206(m, G+1, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = H
	a3 = *I(p.Add(a, u(b)))
	a4 = i(*S(p.Add(a, v(u(b))+11)))
	if a4 < 0 {
		goto m
	}
	Y = b
n:
	a5 = Fn9465(m, H, Y)
	a = m.M
	a6 = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < a6 {
		goto o
	}
	a7 = *I(p.Add(a, u(b)))
	a8 = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, a7, a8&2147483647)
	a = m.M
o:
	Z = 8
p:
	m.G0 = b + 16
	return Z
j:
	l = Fn26321(m, 0, 14776684, 9)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if l == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 18380640
	al = Fn9559(m, 18380644, 0)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 1
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	ao = m.T0[an].(func(*base.Module) i)(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	L = 2
	if ao != 0 {
		h = L
		goto c
	}
	if e == 0 {
		goto f
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 800, 4)))
	if aq != 0 {
		goto r
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 808, 4)))
	if ar == 0 {
		goto f
	}
r:
	as = Fn45387(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	au = *I(p.Add(a, v(u(e))+800))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 804, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 808, 4)))
	ax = Fn45392(m, as, 20821, au, av, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax != 0 {
		h = L
		goto c
	}
f:
	az = *I(p.Add(a, v(u(K))+4))
	N = m.T0[az].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if N != 0 {
		goto s
	}
	h = 0
c:
	a0 = Fn20357(m, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn26325(m, 0, l)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	W = h
t:
	X = 0
	base.AtomicStore32_8(m, X, i(17902480), X)
	Z = W
	goto p
e:
	ag = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < ah {
		goto u
	}
	ai = *I(p.Add(a, u(b)))
	aj = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
a:
	return 0
k:
	G = ae
	goto l
q:
	c = Fn9626(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = 0
	O = Fn64572(m, aJ, 65536, n, n)
	a = m.M
	if O == n {
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = 1
v:
	aK = *I(p.Add(a, u(c)))
	o = 0
	P = Fn64572(m, aK, 2, o, o)
	a = m.M
	if P == o {
		goto w
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = 10381
w:
	d = 45
x:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[5]))), 0, 1))))
	if Q == 47 {
		goto g
	}
	if Q == 92 {
		goto g
	}
	d = d + -1
	goto x
b:
	aF = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aG = Fn20357(m, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto a
s:
	aB = Fn45387(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = Fn45395(m, aB, 20821)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	h = N
	goto c
g:
	q = 0
	if j(1)<<(uint(base.I64_extend_i32_u(d+-3))%64)&138543104 == 0 {
		f = q
		goto d
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[6]))), 0, 1))))
	if aL != 112 {
		f = q
		goto d
	}
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[7]))), 0, 1))))
	if aM != 108 {
		f = q
		goto d
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[8]))), 0, 1))))
	if aN == 95 {
		goto y
	}
	R = 0
z:
	f = R
d:
	if f == 0 {
		goto h
	}
	aO = *I(p.Add(a, u(c)))
	r = 0
	s = Fn64572(m, aO, 512, r, r)
	a = m.M
	if s == r {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = f
	aP = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = aP
h:
	aQ = *I(p.Add(a, u(c)))
	t = 0
	T = Fn64572(m, aQ, 128, t, t)
	a = m.M
	if T == t {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = 206
A:
	g = 41
B:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[8]))), 0, 1))))
	if U == 47 {
		goto i
	}
	if U == 92 {
		goto i
	}
	w = -1
	V = g + w
	if V != w {
		g = V
		goto B
	}
	x = w
C:
	aR = *I(p.Add(a, u(c)))
	y = 0
	z = Fn64572(m, aR, 64, y, y)
	a = m.M
	if z == y {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 40 - x
	*I(p.Add(a, u(z))) = x + 510950
D:
	aS = *I(p.Add(a, u(c)))
	A = 0
	C = Fn64572(m, aS, 256, A, A)
	a = m.M
	if C == A {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 23
	*I(p.Add(a, u(C))) = 69530
E:
	aT = Fn9627(m, c, 10381, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto F
	}
	aY = Fn9629(m, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	W = 1
	goto t
y:
	R = 305676
	goto z
F:
	aV = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aW = Fn9629(m, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto a
i:
	x = g
	goto C
m:
	Y = a3
	goto n
}
func Fn24062(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int32 {
	a := m.M
	var f, ag, b, q, r, ah, ai, aj, g, ak, Q, al, am, an, ao, ap i
	var aq, h, ar, R, as, at, S, T, au, V, l, c, av, aw, s, W i
	var ax, t, X, ay, w, Y, n, Z, x, aa, y, az, z, A, aA, C i
	var D, aB, aC, aD, aE, aF, d, aG, aH, E, ab, aI, F, ac, aJ, G i
	var ad, o, ae, H, af, K, aK, L, N, aL, O, P, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, e i
	var aV, aW j
	_, _, _, _, _, _, _, _ = am, ar, aB, aE, aM, aP, aR, aT
	f = 0
	ag = m.G0
	b = ag - 64
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 4)))
	if q&2 == f {
		e = f
		goto b
	}
	*I(p.Add(a, v(u(l0))+688)) = q & -7
	r = *I(p.Add(a, v(u(l0))+4))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8964, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 72, 4)))
	if ai == 3 {
		e = f
		goto b
	}
	aj = i(*B(p.Add(a, v(u(r))+v(k[9]))))
	if aj != 0 {
		e = f
		goto b
	}
	g = r + 3128
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if ak&15 != 0 {
		goto e
	}
	Q = 0
	al = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(Q), base.Ui32(i(10))))
	if al == Q {
		goto f
	}
e:
	am = Fn9547(m, g, 0)
	a = m.M
f:
	an = *I(p.Add(a, v(u(l0))+4))
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, an, i(6288), 4)))))
	if ao != 0 {
		h = 0
		goto g
	}
	ap = *I(p.Add(a, v(u(l0))+4))
	aq = 1053
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ap, i(6288), 4))), u(aq))
	h = l1
g:
	ar = Fn9550(m, g)
	a = m.M
	if h != 0 {
		goto h
	}
	e = 0
b:
	m.G0 = b + 64
	return e
h:
	R = *I(p.Add(a, v(u(l0))+4))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8964, 4)))
	*I(p.Add(a, v(u(l0))+8)) = as
	*I(p.Add(a, v(u(R))+v(k[10]))) = l0 + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = l3
	*J(p.Add(a, v(u(b))+32)) = l2
	Fn52178(m, h, 0, b+32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+4))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8964, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	V = 0
	*I(p.Add(a, u(T))) = V
	*I(p.Add(a, v(u(S))+v(k[10]))) = au
	l = -1
	if q&4 == V {
		e = l
		goto b
	}
	switch h + -4081 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		e = l
		goto b
	}
a:
	return 0
k:
	aT = Fn9629(m, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	e = l
	goto b
i:
	d = Fn9626(m, b+48)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	E = 0
	ab = Fn64572(m, aH, 65536, E, E)
	a = m.M
	if ab == E {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = 1
l:
	aI = *I(p.Add(a, u(d)))
	F = 0
	ac = Fn64572(m, aI, 2, F, F)
	a = m.M
	if ac == F {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = 13832
m:
	aJ = *I(p.Add(a, u(d)))
	G = 0
	ad = Fn64572(m, aJ, 128, G, G)
	a = m.M
	if ad == G {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = 338
n:
	o = 29
o:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[11]))), 0, 1))))
	if ae == 47 {
		goto c
	}
	if ae == 92 {
		goto c
	}
	H = -1
	af = o + H
	if af != H {
		o = af
		goto o
	}
	K = H
p:
	aK = *I(p.Add(a, u(d)))
	L = 0
	N = Fn64572(m, aK, 64, L, L)
	a = m.M
	if N == L {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = 28 - K
	*I(p.Add(a, u(N))) = K + 506235
q:
	aL = *I(p.Add(a, u(d)))
	O = 0
	P = Fn64572(m, aL, 256, O, O)
	a = m.M
	if P == O {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = 14
	*I(p.Add(a, u(P))) = 210907
r:
	*J(p.Add(a, v(u(b))+24)) = l3
	*J(p.Add(a, v(u(b))+16)) = l2
	aM = Fn9627(m, d, 13832, b+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto s
	}
	aR = Fn9629(m, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	e = l
	goto b
j:
	c = Fn9626(m, b+48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = 0
	W = Fn64572(m, aw, 65536, s, s)
	a = m.M
	if W == s {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = 1
t:
	ax = *I(p.Add(a, u(c)))
	t = 0
	X = Fn64572(m, ax, 2, t, t)
	a = m.M
	if X == t {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = 13833
u:
	ay = *I(p.Add(a, u(c)))
	w = 0
	Y = Fn64572(m, ay, 128, w, w)
	a = m.M
	if Y == w {
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = 335
v:
	n = 29
w:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[11]))), 0, 1))))
	if Z == 47 {
		goto d
	}
	if Z == 92 {
		goto d
	}
	x = -1
	aa = n + x
	if aa != x {
		n = aa
		goto w
	}
	y = x
x:
	az = *I(p.Add(a, u(c)))
	z = 0
	A = Fn64572(m, az, 64, z, z)
	a = m.M
	if A == z {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 28 - y
	*I(p.Add(a, u(A))) = y + 506235
y:
	aA = *I(p.Add(a, u(c)))
	C = 0
	D = Fn64572(m, aA, 256, C, C)
	a = m.M
	if D == C {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 14
	*I(p.Add(a, u(D))) = 210907
z:
	*J(p.Add(a, v(u(b))+8)) = l3
	*J(p.Add(a, u(b))) = l2
	aB = Fn9627(m, c, 13833, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto A
	}
	goto k
d:
	y = n
	goto x
A:
	aD = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aE = Fn9629(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto a
c:
	K = o
	goto p
s:
	aO = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aP = Fn9629(m, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto a
}
func Fn24123(m *base.Module, l0 int32) {
	a := m.M
	var ak, c, al, am, an, e, ao, A, ap, aq, f, ar, C, as, at, au i
	var D, E, av, aw, ax, ay, F, az, aA, aB, aC, aD, aE, aF, aG, aH i
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, G, aR, aS, aT, aU, H, r i
	var aV, aW, aX, aY, s, aZ, a0, a1, a2, a3, a4, g, a5, K, a6, a7 i
	var a8, a9, ba, L, bb, bc, N, O, bd, be, bf, bg, h, bh, bi, P i
	var bj, t, bk, bl, bm, Q, bn, bo, R, bp, bq, br, bs, bt, bu, bv i
	var S, bw, T, bx, by, bz, V, l, W, bA, bB, n, bC, bD, X, bE i
	var d, Y, w, Z, x, bF, aa, bG, o, ab, ac, y, bH, q, ad, ae i
	var af, bI, bJ, ag, bK, ah, bL, bM, bN, bO, bP, ai, aj i
	var bQ, bR, bS, bT, bU, bV, z, bW, bX, bY j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aq, at, a3, a4, a7, a8, bd, bi, bq, by, bz, bI, bM, bN, bO
	ak = m.G0
	c = ak - 16
	m.G0 = c
	al = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6208, 4)))
	Fn20554(m, al, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = l0 + 3268
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if ao&15 != 0 {
		goto e
	}
	A = 0
	ap = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(A), base.Ui32(i(10))))
	if ap == A {
		goto f
	}
e:
	aq = Fn9547(m, e, 0)
	a = m.M
f:
	f = l0 + 3128
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if ar&15 != 0 {
		goto g
	}
	C = 0
	as = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(C), base.Ui32(i(10))))
	if as == C {
		goto h
	}
g:
	at = Fn9547(m, f, 0)
	a = m.M
h:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6536, 4)))
	if au == 1 {
		goto i
	}
	D = 2
j:
	*I(p.Add(a, v(u(l0))+v(k[12]))) = D
	E = *I(p.Add(a, v(u(l0))+v(k[13])))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 16, 4)))
	ax = m.T0[aw].(func(*base.Module, i) i)(m, E)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 1 {
		goto k
	}
	F = *I(p.Add(a, v(u(l0))+v(k[13])))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 16, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, F)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto c
	}
k:
	aD = Fn24124(m, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 5216, 4)))
	if aG == 0 {
		goto c
	}
	aH = Fn24124(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 12, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 5216, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 144, 4)))
	aM = Fn24124(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 12, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 5216, 4)))
	m.T0[aL].(func(*base.Module, i))(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	G = Fn24124(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	Fn28731(m, aS+5216)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *I(p.Add(a, v(u(G))+12))
	H = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aU)), 5216, 4))) = H
	r = *I(p.Add(a, v(u(l0))+v(k[13])))
	if r == H {
		goto c
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 84, 4)))
	aX = m.T0[aW].(func(*base.Module, i) i)(m, r)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.AtomicStore32_8(m, l0, i(3296), aX)
	s = *I(p.Add(a, v(u(l0))+v(k[13])))
	if s == 0 {
		goto c
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 108, 4)))
	a1 = m.T0[a0].(func(*base.Module, i) i)(m, s)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3300), 4))), u(a1))
c:
	a3 = Fn9550(m, f)
	a = m.M
	a4 = Fn9550(m, e)
	a = m.M
	g = l0 + 3156
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if a5&15 != 0 {
		goto l
	}
	K = 0
	a6 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(K), base.Ui32(i(10))))
	if a6 == K {
		goto m
	}
l:
	a7 = Fn9547(m, g, 0)
	a = m.M
m:
	a8 = Fn9550(m, g)
	a = m.M
	Fn29139(m, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn24120(m, l0+3304)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+v(k[12])))
	if L == 1 {
		goto d
	}
	if 2 < L {
		goto d
	}
	Fn24119(m, l0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
d:
	Fn14987(m, l0+776)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	N = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = N
	*I(p.Add(a, v(u(c))+8)) = 14089
	O = 8
	bd = Fn26360(m, l0, c+O, 1, O, N)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = i(*B(p.Add(a, v(u(l0))+v(k[14]))))
	Fn26363(m, l0, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+v(k[15])))
	if h == 0 {
		goto n
	}
	Fn52411(m, h+4)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 4)))
	Fn9058(m, h)
	a = m.M
n:
	P = *I(p.Add(a, v(u(l0))+1180))
	if P == 0 {
		goto o
	}
	Fn45656(m, P)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+1180))
	if t == 0 {
		goto p
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 16, 4)))
	m.T0[bl].(func(*base.Module, i))(m, t)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
p:
	*I(p.Add(a, v(u(l0))+1180)) = 0
o:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9232, 4)))
	if Q == 0 {
		goto q
	}
	bn = Fn28590(m, Q)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn9018(m, bn, 20)
	a = m.M
q:
	R = 0
	*I(p.Add(a, v(u(l0))+v(k[16]))) = R
	bp = *I(p.Add(a, v(u(l0))+v(k[17])))
	if bp == R {
		goto r
	}
	bq = Fn65054(m, l0, l0+9208)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
r:
	bs = m.G1
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs+384)), 0, 4)))
	if bt == l0 {
		*I(p.Add(a, v(u(l0))+v(k[18]))) = 0
		bu = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(bu+384)), 0, 4))) = 0
		bv = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(bv+380)), 0, 4))) = 0
	}
	S = 17820884
	bw = i(*B(p.Add(a, base.MemoryEA(m, 17820884, 0, 1))))
	if bw&15 != 0 {
		goto s
	}
	T = 0
	bx = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, S, i(4), 4))), base.Ui32(T), base.Ui32(i(10))))
	if bx == T {
		goto t
	}
s:
	by = Fn9547(m, S, 0)
	a = m.M
t:
	bz = 17704448
	V = l0 + 2024
	l = 0
u:
	ai = l + i(k[19])
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(V+l)), 0, 8)))
	*J(p.Add(a, u(ai))) = bQ + bR
	W = l + 8
	if W != 392 {
		l = W
		goto u
	}
	bA = *I(p.Add(a, base.MemoryEA(m, 17704448, 392, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 392, 4)))
	*I(p.Add(a, k[20])) = bA + bB
	n = 0
v:
	aj = n + i(k[21])
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l0+2420+n)), 0, 4)))
	*I(p.Add(a, u(aj))) = bC + bD
	X = n + 4
	if X != 640 {
		n = X
		goto v
	}
	bE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6932), 4)))))
	if bE == 0 {
		goto b
	}
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6932), 4)))))
	if d == 0 {
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 3768, 4)))
	w = *I(p.Add(a, v(u(d))+3764))
	Z = *I(p.Add(a, v(u(d))+3760))
	x = *I(p.Add(a, v(u(d))+3752))
	if x == 0 {
		goto b
	}
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 3088, 1))))
	if bF != 0 {
		goto b
	}
	aa = x + 2024
	if Y != 0 {
		y = Y
		goto w
	}
	if w == 0 {
		goto x
	}
	bG = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 1))) = b(bG)
	o = 0
y:
	ab = w + 40 + o
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(aa+o)), 0, 8)))
	*J(p.Add(a, u(ab))) = bS + bT
	ac = o + 8
	if ac != 392 {
		o = ac
		goto y
	}
x:
	if Z == 0 {
		goto b
	}
	y = Z
w:
	bH = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 1))) = b(bH)
	q = 0
z:
	ad = y + 40 + q
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(aa+q)), 0, 8)))
	*J(p.Add(a, u(ad))) = bU + bV
	ae = q + 8
	if ae != 392 {
		q = ae
		goto z
	}
b:
	af = 1
	*B(p.Add(a, v(u(l0))+3088)) = b(af)
	bI = Fn9550(m, 17820884)
	a = m.M
	*I(p.Add(a, v(u(l0))+v(k[12]))) = 4
	bJ = i(*B(p.Add(a, v(u(l0))+72)))
	if bJ != af {
		goto A
	}
	z = 0
	*J(p.Add(a, v(u(l0))+736)) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+744)), 0, 8))) = z
	bW = *J(p.Add(a, v(u(l0))+752))
	if bW == z {
		goto B
	}
	ag = 17707080
	bK = i(*B(p.Add(a, base.MemoryEA(m, 17707080, 0, 1))))
	if bK&15 != 0 {
		goto C
	}
	ah = 0
	bL = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ag, i(4), 4))), base.Ui32(ah), base.Ui32(i(10))))
	if bL == ah {
		goto D
	}
C:
	bM = Fn9547(m, ag, 0)
	a = m.M
D:
	bN = 0
	bX = *J(p.Add(a, k[22]))
	bY = *J(p.Add(a, v(u(l0))+752))
	*J(p.Add(a, k[22])) = bX - bY
	bO = Fn9550(m, 17707080)
	a = m.M
B:
	bP = 0
	*B(p.Add(a, v(u(l0))+72)) = b(bP)
	*J(p.Add(a, v(u(l0))+752)) = 0
A:
	m.G0 = c + 16
	return
a:
	return
i:
	D = 3
	goto j
}
func Fn26042(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, w, al, am, g, S, x, an, ao, ap, aq, y, l, z, T, U i
	var V, n, ar, as, at, au, b, c, f, A, B, C, av, aw, ax, ay i
	var W, X, h, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL i
	var D, E, Y, Z, aa, ab, F, k, G, H, K, L, N, aM, aN, q i
	var O, ac, aO, ad, ae, af, ag, ah, d i
	var aP, aQ, aR, aS, aT, aU, r, aV, aW, aX, P, ai, aY, s, aZ, a0 j
	var a1, a2, a3, Q, a4, a5, aj, a6, a7, a8, o, a9, ba, bb, bc, bd j
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, R, bq, br, t j
	var bs, bt, bu, ak, bv j
	e = 1
	switch (l1 - l0) >> 3 {
	case 0, 1:
		d = e
		goto a
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	default:
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	E = *I(p.Add(a, v(u(l0))+8))
	Y = *I(p.Add(a, u(l0)))
	if E < Y {
		goto m
	}
	if E <= D {
		goto b
	}
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	bq = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+16)) = bq
	*J(p.Add(a, v(u(l0))+8)) = R
	if Y <= base.I32_wrap_i64(R) {
		goto b
	}
	br = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(l0))+8)) = br
	*J(p.Add(a, u(l0))) = R
b:
	Z = l0 + 24
	if Z == l1 {
		d = e
		goto a
	}
	aa = 0
	F = l0 + 16
	G = Z
	K = aa
	N = aa
	ab = F
	k = G
	H = K
	L = N
n:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if aN <= aM {
		af = L
		goto g
	}
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	q = H
o:
	O = l0 + q
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(O+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(O+24)), 0, 8))) = bv
	if q != -16 {
		goto p
	}
	ad = l0
q:
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = ak
	ae = L + 1
	if ae != 8 {
		af = ae
		goto g
	}
	return base.B2i32(k+8 == l1)
a:
	return d
l:
	b = l0 + 8
	c = l0 + 16
	f = l0 + 24
	A = l1 + -8
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if C < av {
		goto r
	}
	if C <= B {
		h = B
		goto c
	}
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(b))) = a6
	*J(p.Add(a, u(c))) = aj
	aw = *I(p.Add(a, u(b)))
	ax = *I(p.Add(a, u(l0)))
	if aw < ax {
		goto s
	}
	h = base.I32_wrap_i64(aj)
c:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if h <= az {
		goto f
	}
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(c))) = bd
	*J(p.Add(a, u(f))) = bc
	aA = *I(p.Add(a, u(c)))
	aB = *I(p.Add(a, u(b)))
	if aB <= aA {
		goto f
	}
	be = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	bf = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(b))) = bf
	*J(p.Add(a, u(c))) = be
	aC = *I(p.Add(a, u(b)))
	aD = *I(p.Add(a, u(l0)))
	if aD <= aC {
		goto f
	}
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bh = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(l0))) = bh
	*J(p.Add(a, u(b))) = bg
f:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aF = *I(p.Add(a, u(f)))
	if aF <= aE {
		goto d
	}
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, u(f))) = bj
	*J(p.Add(a, u(A))) = bi
	aG = *I(p.Add(a, u(f)))
	aH = *I(p.Add(a, u(c)))
	if aH <= aG {
		goto d
	}
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	bl = *J(p.Add(a, u(f)))
	*J(p.Add(a, u(c))) = bl
	*J(p.Add(a, u(f))) = bk
	aI = *I(p.Add(a, u(c)))
	aJ = *I(p.Add(a, u(b)))
	if aJ <= aI {
		goto d
	}
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	bn = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(b))) = bn
	*J(p.Add(a, u(c))) = bm
	aK = *I(p.Add(a, u(b)))
	aL = *I(p.Add(a, u(l0)))
	if aL <= aK {
		goto d
	}
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bp = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(l0))) = bp
	*J(p.Add(a, u(b))) = bo
d:
	return 1
k:
	y = l1 + -8
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	z = *I(p.Add(a, v(u(l0))+8))
	T = *I(p.Add(a, u(l0)))
	if z < T {
		goto t
	}
	if z <= l {
		n = l
		goto e
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	ai = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+16)) = ai
	*J(p.Add(a, v(u(l0))+8)) = P
	U = base.I32_wrap_i64(ai)
	if T <= base.I32_wrap_i64(P) {
		n = U
		goto e
	}
	aY = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(l0))+8)) = aY
	*J(p.Add(a, u(l0))) = P
	n = U
e:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if n <= ar {
		d = e
		goto a
	}
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = a3
	*J(p.Add(a, u(y))) = a2
	as = *I(p.Add(a, v(u(l0))+16))
	at = *I(p.Add(a, v(u(l0))+8))
	if at <= as {
		d = e
		goto a
	}
	Q = *J(p.Add(a, v(u(l0))+16))
	a4 = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+16)) = a4
	*J(p.Add(a, v(u(l0))+8)) = Q
	au = *I(p.Add(a, u(l0)))
	if au <= base.I32_wrap_i64(Q) {
		d = e
		goto a
	}
	a5 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(l0))+8)) = a5
	*J(p.Add(a, u(l0))) = Q
	return 1
j:
	g = l1 + -8
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	an = *I(p.Add(a, u(l0)))
	if x < an {
		goto u
	}
	if x <= S {
		d = e
		goto a
	}
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = aS
	*J(p.Add(a, u(g))) = aR
	ao = *I(p.Add(a, v(u(l0))+8))
	ap = *I(p.Add(a, u(l0)))
	if ap <= ao {
		d = e
		goto a
	}
	aT = *J(p.Add(a, v(u(l0))+8))
	aU = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(l0))+8)) = aU
	*J(p.Add(a, u(l0))) = aT
	return 1
i:
	w = l1 + -8
	al = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if am <= al {
		d = e
		goto a
	}
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, u(l0))) = aQ
	*J(p.Add(a, u(w))) = aP
	return 1
u:
	r = *J(p.Add(a, u(l0)))
	if !(x <= S) {
		aV = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
		*J(p.Add(a, u(l0))) = aV
		*J(p.Add(a, u(g))) = r
		return 1
	}
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = r
	*J(p.Add(a, u(l0))) = aW
	aq = *I(p.Add(a, u(g)))
	if base.I32_wrap_i64(r) <= aq {
		d = e
		goto a
	}
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = aX
	*J(p.Add(a, u(g))) = r
	return 1
t:
	s = *J(p.Add(a, u(l0)))
	V = base.I32_wrap_i64(s)
	if z <= l {
		goto v
	}
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = s
	*J(p.Add(a, u(l0))) = aZ
w:
	n = V
	goto e
v:
	a0 = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+8)) = s
	*J(p.Add(a, u(l0))) = a0
	if V <= l {
		n = l
		goto e
	}
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = s
	*J(p.Add(a, v(u(l0))+8)) = a1
	goto w
r:
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if C <= B {
		goto x
	}
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(l0))) = a9
	*J(p.Add(a, u(c))) = o
	h = base.I32_wrap_i64(o)
	goto c
s:
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	a8 = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(l0))) = a8
	*J(p.Add(a, u(b))) = a7
	ay = *I(p.Add(a, u(c)))
	h = ay
	goto c
x:
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = ba
	*J(p.Add(a, u(b))) = o
	W = *I(p.Add(a, u(c)))
	X = base.I32_wrap_i64(o)
	if X <= W {
		h = W
		goto c
	}
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(b))) = bb
	*J(p.Add(a, u(c))) = o
	h = X
	goto c
m:
	t = *J(p.Add(a, u(l0)))
	if !(E <= D) {
		bs = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		*J(p.Add(a, v(u(l0))+16)) = t
		*J(p.Add(a, u(l0))) = bs
		goto b
	}
	bt = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+8)) = t
	*J(p.Add(a, u(l0))) = bt
	if base.I32_wrap_i64(t) <= D {
		goto b
	}
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = t
	*J(p.Add(a, v(u(l0))+8)) = bu
	goto b
y:
	d = 1
	goto a
g:
	ag = 8
	ah = k + ag
	if ah != l1 {
		F = k
		G = ah
		K = H + ag
		N = af
		ab = F
		k = G
		H = K
		L = N
		goto n
	}
	goto y
h:
	ad = l0 + ac + 24
	goto q
p:
	ac = q + -8
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(O+8)), 0, 4)))
	if base.I32_wrap_i64(ak) < aO {
		q = ac
		goto o
	}
	goto h
	goto h
}
func Fn26733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ah, ai, aj, ak, al, am, an, ao, A, ap, d, aq, g, C, D i
	var E, F, ar, G, o, H, k, as, at, l, au, q, av, aw, ax, e i
	var ay, az, aA, aB, aC, aD, aE, K, L, N, O, aF, aG, aH, aI, aJ i
	var P, aK, c, Q, r, aL, R, aM, h, S, T, V, aN, W, X, s i
	var Y, aO, aP, n, aQ, t, aR, aS, aT, f, aU, aV, aW, aX, Z, aa i
	var ab, ac, aY, aZ, a0, a1, a2, a3, a4, a5, ad, ae i
	var w, a6, x, y, af, a7, ag, a8 j
	z = m.G0
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 116, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 12 {
		goto d
	}
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 672, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 14 {
		goto e
	}
	A = Fn9798(m, 200)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	d = Fn10072(m, A)
	a = m.M
	aq = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(aq)
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 1))) = b(g)
	*B(p.Add(a, v(u(d))+104)) = b(g)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 172, 4))) = g
	C = 1
	*I(p.Add(a, v(u(d))+80)) = C
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 1))) = b(C)
	D = 14814388
	*I(p.Add(a, v(u(d))+164)) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4))) = g
	*I(p.Add(a, u(d))) = 9761284
	*I(p.Add(a, v(u(d))+188)) = D
	*I(p.Add(a, v(u(d))+184)) = g
	*I(p.Add(a, v(u(d))+168)) = d + 164
	*I(p.Add(a, v(u(d))+192)) = d + 188
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if F != 0 {
		goto f
	}
	O = 0
	y = 0
g:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if O != aF {
		goto h
	}
	*I(p.Add(a, v(u(l0))+84)) = 10
h:
	aG = *I(p.Add(a, v(u(d))+172))
	switch aG {
	case 0:
		ae = 0
		goto c
	case 1:
		goto i
	default:
	}
	*J(p.Add(a, v(u(d))+144)) = y
	aJ = 1
	*B(p.Add(a, v(u(d))+103)) = b(aJ)
	return d
b:
	return 0
c:
	return ae
d:
	a4 = Fn25722(m, l0, l1, l2, l3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto j
	}
	ad = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4))) = ad
	return ad
a:
	return 0
e:
	P = Fn9798(m, 184)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	af = 0
	c = Fn12990(m, P)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = af
	Q = 1
	*I(p.Add(a, v(u(c))+136)) = Q
	*B(p.Add(a, v(u(c))+132)) = b(Q)
	r = 0
	*I(p.Add(a, v(u(c))+128)) = r
	*I(p.Add(a, v(u(c))+112)) = r
	aL = 8
	*B(p.Add(a, v(u(c))+98)) = b(aL)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = af
	a7 = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	ag = a7 * 21
	if base.I32_wrap_i64(j(v(ag)>>32)) != 0 {
		goto k
	}
	R = base.I32_wrap_i64(ag)
l:
	*I(p.Add(a, v(u(c))+80)) = R
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = 14814388
	aM = 8
	*B(p.Add(a, v(u(c))+98)) = b(aM)
	h = 0
	*B(p.Add(a, v(u(c))+160)) = b(h)
	*B(p.Add(a, v(u(c))+104)) = b(h)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = h
	S = 1
	*I(p.Add(a, v(u(c))+80)) = S
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(S)
	*I(p.Add(a, u(c))) = 9760504
	*I(p.Add(a, v(u(c))+168)) = c + 164
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	if V == h {
		ac = h
		goto m
	}
	aN = m.G1
	W = T
	X = 0
	s = V
n:
	Y = Fn26733(m, s, l1, l2, l3)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if Y == 0 {
		goto b
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aN+380)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	t = *I(p.Add(a, v(u(n))+4))
	if u(aQ-t) < 8 {
		goto o
	}
	*I(p.Add(a, v(u(n))+4)) = t + 8
	f = t
p:
	if f != 0 {
		goto q
	}
	aU = *I(p.Add(a, v(u(c))+168))
	*I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4))) = 0
r:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 84, 4)))
	Z = X + base.B2i32(aX == 10)
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	if ab != 0 {
		W = aa
		X = Z
		s = ab
		goto n
	}
	ac = Z
m:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if ac != aY {
		goto s
	}
	*I(p.Add(a, v(u(l0))+84)) = 10
s:
	aZ = 1
	*B(p.Add(a, v(u(c))+103)) = b(aZ)
	a0 = *I(p.Add(a, u(l0)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 188, 4)))
	a8 = m.T0[a1].(func(*base.Module, i) j)(m, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = 1
	*B(p.Add(a, v(u(c))+176)) = b(a3)
	*J(p.Add(a, v(u(c))+144)) = a8
	return c
f:
	ar = m.G1
	G = E
	o = F
	H = 0
	w = 0
t:
	k = Fn26733(m, o, l1, l2, l3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if k == 0 {
		x = w
		goto u
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(ar+380)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	q = *I(p.Add(a, v(u(l))+4))
	if u(au-q) < 8 {
		goto v
	}
	*I(p.Add(a, v(u(l))+4)) = q + 8
	e = q
w:
	if e != 0 {
		goto x
	}
	ay = *I(p.Add(a, v(u(d))+168))
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4))) = 0
y:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 188, 4)))
	a6 = m.T0[aC].(func(*base.Module, i) j)(m, k)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	x = a6 | w
u:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 84, 4)))
	K = H + base.B2i32(aE == 10)
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if N != 0 {
		G = L
		o = N
		H = K
		w = x
		goto t
	}
	O = K
	y = x
	goto g
v:
	av = Fn52150(m, l, 8)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		e = av
		goto w
	}
	m.ExcPending = 0
	m.G0 = z
	Fn8954(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = k
	az = *I(p.Add(a, v(u(d))+168))
	*I(p.Add(a, v(u(d))+168)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4))) = e
	aA = *I(p.Add(a, v(u(d))+172))
	*I(p.Add(a, v(u(d))+172)) = aA + 1
	goto y
i:
	*J(p.Add(a, v(u(d))+144)) = y
	aH = *I(p.Add(a, v(u(d))+164))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	return aI
k:
	R = -1
	goto l
o:
	aR = Fn52150(m, n, 8)
	a = m.M
	aS = m.ExcPending
	if aS == 0 {
		f = aR
		goto p
	}
	m.ExcPending = 0
	m.G0 = z
	Fn8954(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = Y
	aV = *I(p.Add(a, v(u(c))+168))
	*I(p.Add(a, v(u(c))+168)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4))) = f
	aW = *I(p.Add(a, v(u(c))+172))
	*I(p.Add(a, v(u(c))+172)) = aW + 1
	goto r
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4))) = 10
	ae = l0
	goto c
}
func Fn26902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, ah, y, ai, d, e, c, z, aj, ak, A, al, j, am, C, an i
	var ao, ap, D, E, aq, ar, F, as, G, at, au, av, aw, ax, ay, H i
	var az, aA, aB, aC, J, aD, K, aE, aF, aG, aH, aI, aJ, aK, aL, aM i
	var aN, L, aO, aP, aQ, aR, N, O, P, aS, aT, aU, Q, aV, aW, aX i
	var aY, aZ, a0, a1, R, l, a2, S, a3, a4, a5, a6, a7, a8, T, a9 i
	var U, ba, bb, bc, bd, be, bf, V, W, X, Y, bg, bh, bi, bj, n i
	var f, o, bk, bl, bm, bn, bo, bp, q, Z, aa, ab, ac, bq, br, bs i
	var bt, r, g, s, bu, bv, bw, bx, by, bz, t, ad, ae, af, ag, bA i
	var bB, bC, bD, bE, h, w, bF, bG, bH, bI, bJ, bK, bL i
	_, _, _, _, _, _, _, _, _ = aw, aB, aH, aZ, a6, bd, bi, bs, bC
	x = 0
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 128, 4)))
	if y == x {
		d = x
		goto i
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	d = ai
i:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1724, 4)))
	if z != 0 {
		A = z
		goto j
	}
	aj = Fn26320(m, l0, 17710116)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	A = aj
j:
	al = *I(p.Add(a, v(u(l1))+16))
	if al == 8 {
		goto k
	}
	j = *I(p.Add(a, v(u(l1))+8))
	if d == 0 {
		goto b
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if am == 0 {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	an = Fn9478(m, C)
	a = m.M
	ao = Fn9478(m, d)
	a = m.M
	ap = Fn15754(m, c, C, an, d, ao)
	a = m.M
	if ap != 0 {
		goto l
	}
b:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 304, 4)))
	if E == 0 {
		goto m
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 4)))
	ar = *I(p.Add(a, v(u(D))+128))
	base.MemoryCopy(m, aq, ar, E)
m:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	at = Fn9478(m, F)
	a = m.M
	au = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 24, 4)))
	aw = m.T0[av].(func(*base.Module, i, i, i, i) i)(m, G, F, at, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, v(u(l2))+48))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 24, 4)))
	aB = m.T0[aA].(func(*base.Module, i, i, i, i) i)(m, H, 838778, 2, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	aD = *I(p.Add(a, v(u(l2))+48))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 8, 4)))
	aE = Fn9478(m, J)
	a = m.M
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 24, 4)))
	aH = m.T0[aG].(func(*base.Module, i, i, i, i) i)(m, K, J, aE, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn26892(m, l0, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto c
	}
l:
	return 0
a:
	return 0
c:
	return 1
k:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 192, 1))))
	if aL&8 != 0 {
		goto d
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	if d == 0 {
		goto e
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if aN == 0 {
		goto e
	}
	L = *I(p.Add(a, u(l1)))
	aO = Fn9478(m, L)
	a = m.M
	aP = Fn9478(m, d)
	a = m.M
	aQ = Fn15754(m, c, L, aO, d, aP)
	a = m.M
	if aQ != 0 {
		goto d
	}
e:
	aR = *I(p.Add(a, u(e)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(aR<<2+i(k[23]))), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 304, 4)))
	if P == 0 {
		goto n
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 4)))
	aT = *I(p.Add(a, v(u(O))+128))
	base.MemoryCopy(m, aS, aT, P)
n:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	aV = *I(p.Add(a, u(l1)))
	aW = *I(p.Add(a, v(u(l1))+4))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 24, 4)))
	aZ = m.T0[aY].(func(*base.Module, i, i, i, i) i)(m, Q, aV, aW, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, u(e)))
	if a1 != 0 {
		goto o
	}
	R = 780750
p:
	if aM == e {
		goto q
	}
	l = N
r:
	a2 = *I(p.Add(a, v(u(l2))+48))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 4, 4)))
	a3 = Fn9478(m, l)
	a = m.M
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 24, 4)))
	a6 = m.T0[a5].(func(*base.Module, i, i, i, i) i)(m, S, l, a3, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *I(p.Add(a, v(u(l1))+8))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 16, 4)))
	a9 = *I(p.Add(a, v(u(l2))+48))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 8, 4)))
	ba = Fn9478(m, T)
	a = m.M
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 24, 4)))
	bd = m.T0[bc].(func(*base.Module, i, i, i, i) i)(m, U, T, ba, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *I(p.Add(a, v(u(l2))+48))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 12, 4)))
	W = *I(p.Add(a, v(u(e))+48))
	if W != 0 {
		goto s
	}
	X = 838778
t:
	if W != 0 {
		goto u
	}
	Y = 2
v:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 24, 4)))
	bi = m.T0[bh].(func(*base.Module, i, i, i, i) i)(m, V, X, Y, c)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l2))+48))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if o == 0 {
		goto w
	}
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	bm = bk & (bl ^ -1)
	*B(p.Add(a, u(o))) = b(bm)
	bn = *I(p.Add(a, v(u(l2))+48))
	q = bn
f:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	aa = *I(p.Add(a, v(u(e))+56))
	if aa != 0 {
		goto x
	}
	ab = 838778
y:
	if aa != 0 {
		goto z
	}
	ac = 2
A:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 24, 4)))
	bs = m.T0[br].(func(*base.Module, i, i, i, i) i)(m, Z, ab, ac, c)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l2))+48))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if s == 0 {
		goto B
	}
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 106, 1))))
	bw = bu & (bv ^ -1)
	*B(p.Add(a, u(s))) = b(bw)
	bx = *I(p.Add(a, v(u(l2))+48))
	t = bx
g:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	ae = *I(p.Add(a, v(u(e))+32))
	if ae != 0 {
		goto C
	}
	af = 838778
D:
	if ae != 0 {
		goto E
	}
	ag = 2
F:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 24, 4)))
	bC = m.T0[bB].(func(*base.Module, i, i, i, i) i)(m, ad, af, ag, c)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *I(p.Add(a, v(u(l2))+48))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 20, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if w == 0 {
		goto G
	}
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 106, 1))))
	bH = bF & (bG ^ -1)
	*B(p.Add(a, u(w))) = b(bH)
h:
	bK = Fn26892(m, l0, l2)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 0 {
		goto c
	}
d:
	return 0
o:
	R = N
	goto p
q:
	l = R
	goto r
s:
	X = 801962
	goto t
u:
	Y = 3
	goto v
w:
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if bo != 1 {
		q = n
		goto f
	}
	bp = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 17, 1))) = b(bp)
	q = n
	goto f
x:
	ab = 801962
	goto y
z:
	ac = 3
	goto A
B:
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if by != 1 {
		t = r
		goto g
	}
	bz = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 17, 1))) = b(bz)
	t = r
	goto g
C:
	af = 801962
	goto D
E:
	ag = 3
	goto F
G:
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if bI != 1 {
		goto h
	}
	bJ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 17, 1))) = b(bJ)
	goto h
}
func Fn27023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, c, bD, bE, aC, bF, aD, bG, y, bH, aE, d, bI, bJ, aF, bK i
	var bL, bM, bN, bO, aG, bP, bQ, aH, bR, bS, bT, bU, bV, aI, bW, bX i
	var aJ, R, bY, bZ, aK, b0, aL, T, b1, b2, b3, b4, b5, b6, b7, b8 i
	var b9, ca, cb, cc, cd, U, ce, cf, V, cg, aM, aN, r, aO, aP, z i
	var ch, ci, W, cj, ck, cl, aQ, cm, cn, co, cp, aR, cq, cr, X, cs i
	var ct, cu, aS, cv, cw, cx, cy, Y, cz, cA, cB, cC, cD, cE, cF, cG i
	var cH, aT, E, cI, aU, aV, cJ, cK, cL, cM, A, cN, cO, e, Z, aW i
	var aa, aX, ab, aY, ac, aZ, ad, a0, a1, ae, a2, af, a3, s, g, h i
	var C, cP, F, ag, G, ah, a4, a5, a6, a7, ai, aj, H, J, a8, a9 i
	var ba, ak, al, K, bb, bc, bd, be, am, t, l, cQ, cR, f, an, bf i
	var bg, ao, bh, ap, bi, bj, aq, bk, ar, bl, as, at, bm, au, bn, bo i
	var w, n, o, D, cS, L, av, N, aw, bp, bq, br, bs, ax, ay, O i
	var P, bt, bu, bv, az, aA, Q, bw, bx, by, bz, aB, x, q, cT, bA i
	var cU, cV, cW, cX, bB, cY, cZ, c0, c1, c2, c3 i
	var c4, c5, c6 j
	_, _, _ = cI, cW, c0
	bC = m.G0
	c = bC - 416
	m.G0 = c
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 324, 4)))
	aC = m.T0[bE].(func(*base.Module, i) i)(m, l3)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	bG = *I(p.Add(a, u(aC)))
	y = bG
o:
	if y == aD {
		goto f
	}
	bH = 0
	aE = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if bJ < bH {
		goto p
	}
	aF = d
q:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 112, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 32, 4)))
	bM = m.T0[bL].(func(*base.Module, i, i, i) i)(m, aE, aF, l1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 0 {
		goto r
	}
	bO = 0
	aG = *I(p.Add(a, k[24]))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
	if bQ < bO {
		goto s
	}
	aH = d + 12
t:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 112, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 32, 4)))
	bT = m.T0[bS].(func(*base.Module, i, i, i) i)(m, aG, aH, l2)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		goto j
	}
r:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	aI = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4))) = aI
	bW = *I(p.Add(a, u(d)))
	bX = i(*S(p.Add(a, v(u(d))+11)))
	if bX < aI {
		goto u
	}
	aJ = d
v:
	R = Fn11138(m, c+208, aJ)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	aK = d + 12
	b0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
	if b0 < 0 {
		goto w
	}
	aL = aK
x:
	T = Fn11138(m, c, aL)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto k
	}
	b2 = Fn46958(m, bV, R, T, c+412)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto y
	}
	ca = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < ca {
		goto z
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Fn9058(m, cb)
	a = m.M
z:
	cc = i(*S(p.Add(a, v(u(c))+219)))
	if -1 < cc {
		goto A
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	Fn9058(m, cd)
	a = m.M
A:
	if b2 != 0 {
		goto f
	}
	U = *I(p.Add(a, v(u(c))+412))
	if U == 0 {
		goto j
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 320, 4)))
	V = m.T0[cf].(func(*base.Module, i) i)(m, U)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	if aM == aN {
		goto B
	}
	r = aM
C:
	aO = *I(p.Add(a, k[24]))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	z = aP + 32
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 32, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 84, 4)))
	W = m.T0[ci].(func(*base.Module, i) i)(m, z)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	cl = i(*S(p.Add(a, base.MemoryEA(m, v(u(W)), 11, 1))))
	if cl < 0 {
		goto D
	}
	aQ = W
E:
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 112, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 32, 4)))
	co = m.T0[cn].(func(*base.Module, i, i, i) i)(m, aO, aQ, l1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co != 0 {
		goto g
	}
	aR = *I(p.Add(a, k[24]))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 92, 4)))
	X = m.T0[cr].(func(*base.Module, i) i)(m, z)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	cu = i(*S(p.Add(a, base.MemoryEA(m, v(u(X)), 11, 1))))
	if cu < 0 {
		goto F
	}
	aS = X
G:
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 112, 4)))
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 32, 4)))
	cx = m.T0[cw].(func(*base.Module, i, i, i) i)(m, aR, aS, l2)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx != 0 {
		goto g
	}
	Y = Fn11138(m, c+208, 9359917)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *I(p.Add(a, u(z)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 48, 4)))
	m.T0[cB].(func(*base.Module, i, i))(m, z, Y)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto H
	}
	cG = i(*S(p.Add(a, v(u(c))+219)))
	if -1 < cG {
		goto g
	}
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Fn9058(m, cH)
	a = m.M
g:
	aT = r + 4
	E = *I(p.Add(a, v(u(V))+4))
	cI = base.B2i32(r == E)
	if r == E {
		goto I
	}
	aU = aT
J:
	if r == E {
		goto K
	}
	aV = aT
L:
	if aV != aN {
		r = aU
		goto C
	}
B:
	cJ = *I(p.Add(a, v(u(l0))+1028))
	cK = *I(p.Add(a, v(u(c))+412))
	cL = Fn46964(m, cJ, cK)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL != 0 {
		goto f
	}
	A = c + 208
	cN = *I(p.Add(a, u(d)))
	cO = i(*S(p.Add(a, v(u(d))+11)))
	if cO < 0 {
		goto M
	}
	e = d
N:
	Z = 192
	if (e^A)&3 == 0 {
		goto O
	}
	aj = e
	H = Z
	J = A
l:
	if H == 0 {
		am = J
		goto h
	}
	a8 = aj
	a9 = H
	ba = J
P:
	ak = a8
	al = a9
	K = ba
Q:
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(bb)
	if bb != 0 {
		goto R
	}
	t = K
	l = al
b:
	if l == 0 {
		goto S
	}
	base.MemoryFill(m, t, i(0), l)
S:
	cQ = *I(p.Add(a, v(u(d))+12))
	cR = i(*S(p.Add(a, v(u(d))+23)))
	if cR < 0 {
		goto T
	}
	f = aK
U:
	an = 192
	if (f^c)&3 == 0 {
		goto V
	}
	ay = f
	O = an
	P = c
m:
	if O == 0 {
		aB = P
		goto i
	}
	bt = ay
	bu = O
	bv = P
W:
	az = bt
	aA = bu
	Q = bv
X:
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(bw)
	if bw != 0 {
		goto Y
	}
	x = Q
	q = aA
c:
	if q == 0 {
		goto Z
	}
	base.MemoryFill(m, x, i(0), q)
Z:
	cT = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if cT != 2 {
		goto aa
	}
	bA = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 108, 4)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 48, 4)))
	cW = m.T0[cV].(func(*base.Module, i, i) i)(m, bA, c+208)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bB = *I(p.Add(a, k[25]))
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 108, 4)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 48, 4)))
	c0 = m.T0[cZ].(func(*base.Module, i, i) i)(m, bB, c)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
aa:
	Fn25364(m, l0, c+208, c)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Fn23919(m, l0, c+208, c, 0)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
j:
	y = y + 4
	goto o
a:
	return 0
f:
	m.G0 = c + 416
	return base.B2i32(y != aD)
p:
	aF = bI
	goto q
s:
	aH = bP
	goto t
u:
	aJ = bW
	goto v
k:
	b7 = i(m.ExcTag)
	c5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 219, 1))))
	if -1 < b8 {
		goto ab
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	Fn9058(m, b9)
	a = m.M
ab:
	{
		m.ExcTag = u(b7)
		m.ExcVals[0] = v(c5)
		m.ExcPending = 1
	}
	goto a
w:
	aL = bZ
	goto x
y:
	b4 = i(m.ExcTag)
	c4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < b5 {
		goto ac
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Fn9058(m, b6)
	a = m.M
ac:
	{
		m.ExcTag = u(b4)
		m.ExcVals[0] = v(c4)
		m.ExcPending = 1
	}
	goto k
D:
	aQ = ck
	goto E
F:
	aS = ct
	goto G
H:
	cD = i(m.ExcTag)
	c6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cE = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 219, 1))))
	if -1 < cE {
		goto ad
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Fn9058(m, cF)
	a = m.M
ad:
	{
		m.ExcTag = u(cD)
		m.ExcVals[0] = v(c6)
		m.ExcPending = 1
	}
	goto a
I:
	aU = r
	goto J
K:
	aV = E
	goto L
M:
	e = cN
	goto N
h:
	t = am
	l = 0
	goto b
O:
	if e&3 != 0 {
		goto ae
	}
	s = e
	g = Z
	h = A
	C = 1
d:
	if C == 0 {
		am = h
		goto h
	}
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if cP != 0 {
		goto af
	}
	t = h
	l = g
	goto b
ae:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(aW)
	if aW == 0 {
		t = A
		l = Z
		goto b
	}
	aa = c + 209
	aX = 191
	ab = e + 1
	if ab&3 == 0 {
		goto ag
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))) = b(aY)
	if aY == 0 {
		t = aa
		l = aX
		goto b
	}
	ac = c + 210
	aZ = 190
	ad = e + 2
	if ad&3 == 0 {
		goto ah
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))) = b(a0)
	if a0 == 0 {
		t = ac
		l = aZ
		goto b
	}
	a1 = 3
	ae = c + 211
	a2 = 189
	af = e + a1
	if af&a1 == 0 {
		goto ai
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))) = b(a3)
	if a3 == 0 {
		t = ae
		l = a2
		goto b
	}
	s = e + 4
	g = 188
	h = c + 212
	C = 1
	goto d
ag:
	s = ab
	g = aX
	h = aa
	C = 1
	goto d
ah:
	s = ad
	g = aZ
	h = ac
	C = 1
	goto d
ai:
	s = af
	g = a2
	h = ae
	C = 1
	goto d
af:
	if u(g) < 4 {
		aj = s
		H = g
		J = h
		goto l
	}
	F = s
	ag = g
	G = h
aj:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	a4 = -2139062144
	if (16843008-ah|ah)&a4 != a4 {
		a8 = F
		a9 = ag
		ba = G
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = ah
	a5 = 4
	a6 = G + a5
	a7 = F + a5
	ai = ag + -4
	if 3 < u(ai) {
		F = a7
		ag = ai
		G = a6
		goto aj
	}
	aj = a7
	H = ai
	J = a6
	goto l
ak:
	am = bd
	goto h
R:
	bc = 1
	bd = K + bc
	be = al + -1
	if be != 0 {
		ak = ak + bc
		al = be
		K = bd
		goto Q
	}
	goto ak
T:
	f = cQ
	goto U
i:
	x = aB
	q = 0
	goto c
V:
	if f&3 != 0 {
		goto al
	}
	w = f
	n = an
	o = c
	D = 1
e:
	if D == 0 {
		aB = o
		goto i
	}
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if cS != 0 {
		goto am
	}
	x = o
	q = n
	goto c
al:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	*B(p.Add(a, u(c))) = b(bf)
	if bf == 0 {
		x = c
		q = an
		goto c
	}
	bg = 1
	ao = c + bg
	bh = 191
	ap = f + bg
	if ap&3 == 0 {
		goto an
	}
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))) = b(bi)
	if bi == 0 {
		x = ao
		q = bh
		goto c
	}
	bj = 2
	aq = c + bj
	bk = 190
	ar = f + bj
	if ar&3 == 0 {
		goto ao
	}
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))) = b(bl)
	if bl == 0 {
		x = aq
		q = bk
		goto c
	}
	as = 3
	at = c + as
	bm = 189
	au = f + as
	if au&as == 0 {
		goto ap
	}
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))) = b(bn)
	if bn == 0 {
		x = at
		q = bm
		goto c
	}
	bo = 4
	w = f + bo
	n = 188
	o = c + bo
	D = 1
	goto e
an:
	w = ap
	n = bh
	o = ao
	D = 1
	goto e
ao:
	w = ar
	n = bk
	o = aq
	D = 1
	goto e
ap:
	w = au
	n = bm
	o = at
	D = 1
	goto e
am:
	if u(n) < 4 {
		ay = w
		O = n
		P = o
		goto m
	}
	L = w
	av = n
	N = o
aq:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	bp = -2139062144
	if (16843008-aw|aw)&bp != bp {
		bt = L
		bu = av
		bv = N
		goto W
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = aw
	bq = 4
	br = N + bq
	bs = L + bq
	ax = av + -4
	if 3 < u(ax) {
		L = bs
		av = ax
		N = br
		goto aq
	}
	ay = bs
	O = ax
	P = br
	goto m
n:
	aB = by
	goto i
Y:
	bx = 1
	by = Q + bx
	bz = aA + -1
	if bz != 0 {
		az = az + bx
		aA = bz
		Q = by
		goto X
	}
	goto n
	goto n
}
func Fn27132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var al, b, f, z, am, A, C, an, D, d, ao, ap, E, aq, F, l i
	var n, ar, as, at, au, G, av, aw, ax, ay, K, L, g, az, aA, N i
	var aB, e, aC, aD, aE, aF, aG, O, aH, aI, aJ, aK, aL, aM, aN, aO i
	var P, Q, aP, R, aQ, aR, aS, aT, S, T, aU, o, U, V, aV, aW i
	var aX, W, aY, aZ, a0, a1, X, Y, a2, q, a3, Z, a4, aa, a5, ab i
	var ac, a6, ad, r, k, s, a7, a8, a9, ba, t, bb, ae, af, bc, ag i
	var c i
	var bd, w, x, ah, ai, be, y, aj, ak j
	_ = ax
	al = m.G0
	b = al - 64
	m.G0 = b
	f = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 332, 4)))
	if am != 0 {
		c = f
		goto a
	}
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 136, 8)))
	if bd&17179869760 != 0 {
		c = f
		goto a
	}
	A = *I(p.Add(a, v(u(l2))+104))
	if A == 0 {
		q = z
		goto i
	}
	C = *I(p.Add(a, v(u(l2))+100))
	an = m.G1
	D = b + 40
	d = C
j:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 20, 1))))
	if ap != 1 {
		goto e
	}
	w = *J(p.Add(a, v(u(l2))+136))
	if w&4 == 0 {
		y = w
		goto g
	}
	E = *I(p.Add(a, v(u(l2))+112))
	aq = *I(p.Add(a, v(u(l2))+116))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if E == F {
		y = w
		goto g
	}
	l = E
k:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(an+384)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 12, 4)))
	at = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 2))) = h(at)
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = as
	au = *I(p.Add(a, u(d)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	ah = 4294967616
	*J(p.Add(a, v(u(b))+24)) = ah
	av = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 300, 4)))
	*J(p.Add(a, v(u(b))+16)) = ah
	ax = m.T0[aw].(func(*base.Module, i, i, i, i) i)(m, G, b+16, 2, b+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	K = *I(p.Add(a, v(u(b))+36))
	L = *I(p.Add(a, u(D)))
	if K == L {
		goto l
	}
	g = K
m:
	az = *I(p.Add(a, v(u(b))+32))
	aA = *I(p.Add(a, v(u(b))+52))
	N = 2
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(az+aA<<(uint(N)%32)+i(u(g)>>6)&67108860)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(aB+g&255<<(uint(N)%32))), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 116, 4)))
	aE = m.T0[aD].(func(*base.Module, i) i)(m, e)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE != 1 {
		goto f
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4)))
	if aG == 0 {
		goto f
	}
	O = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aH = *I(p.Add(a, v(u(e))+140))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 112, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 32, 4)))
	aL = m.T0[aK].(func(*base.Module, i, i, i) i)(m, O, aH, aI)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if aL != 0 {
		goto f
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	aO = i(*B(p.Add(a, v(u(e))+98)))
	if aN != aO {
		goto c
	}
f:
	P = g + 1
	if L != P {
		g = P
		goto m
	}
l:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if Q == 0 {
		goto n
	}
	aP = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 4)))
	ai = 4294967788
	*J(p.Add(a, v(u(b))+24)) = ai
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 300, 4)))
	*J(p.Add(a, v(u(b))+8)) = ai
	aS = m.T0[aR].(func(*base.Module, i, i, i, i) i)(m, R, b+8, 2, Q)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if aS != 0 {
		goto c
	}
n:
	S = *I(p.Add(a, u(l)))
	if S != F {
		l = S
		goto k
	}
	be = *J(p.Add(a, v(u(l2))+136))
	y = be
g:
	if y&256 == 0 {
		goto e
	}
	T = *I(p.Add(a, v(u(l2))+24))
	if T == 0 {
		goto e
	}
	aU = *I(p.Add(a, v(u(l2))+20))
	o = aU
	U = T << 2
o:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	if 1 < u(aV) {
		goto p
	}
	aW = *I(p.Add(a, u(V)))
	aX = *I(p.Add(a, u(d)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 8, 4)))
	aj = 4294967788
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = aj
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 300, 4)))
	*J(p.Add(a, u(b))) = aj
	a0 = m.T0[aZ].(func(*base.Module, i, i, i, i) i)(m, W, b, 2, aW)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	if a0 != 0 {
		goto c
	}
p:
	X = U + -4
	if X != 0 {
		o = o + 4
		U = X
		goto o
	}
e:
	Y = d + 4
	if Y != C+A<<2 {
		d = Y
		goto j
	}
	a2 = *I(p.Add(a, u(l0)))
	q = a2
i:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 320, 4)))
	if Z != 0 {
		goto q
	}
	aa = 0
r:
	if a3 != aa {
		c = f
		goto a
	}
	a5 = *I(p.Add(a, v(u(q))+300))
	if a5 == 0 {
		c = f
		goto a
	}
	ab = 0
	ac = *I(p.Add(a, v(u(l2))+112))
	a6 = *I(p.Add(a, v(u(l2))+116))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	if ac == ad {
		c = ab
		goto a
	}
	r = ac
s:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 72, 4)))
	if s == 0 {
		goto d
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 168, 4)))
	a9 = m.T0[a8].(func(*base.Module, i) i)(m, s)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	if a9 != 255 {
		goto d
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 1))))
	bb = *I(p.Add(a, v(u(k))+72))
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(bb)), 224, 8)))
	ae = base.I32_wrap_i64(j(v(ak) >> 32))
	af = ae & 255
	if t != af {
		goto h
	}
	if ae&1 == 0 {
		goto h
	}
	bc = *I(p.Add(a, v(u(k))+100))
	if bc != base.I32_wrap_i64(ak) {
		goto c
	}
d:
	ag = *I(p.Add(a, u(r)))
	if ag != ad {
		r = ag
		goto s
	}
	c = ab
a:
	m.G0 = b + 64
	return c
c:
	c = 1
	goto a
b:
	return 0
q:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 24, 4)))
	aa = a4
	goto r
h:
	if t == af {
		goto d
	}
	if t != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn28631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, am, e, U, an, c, ao, g, ap, V, aq, ar, as, at, au, av i
	var aw, F, W, G, q, K, w, ax, ay, x, az, L, aA, aB, l, y i
	var aC, N, O, aD, aE, s, aF, aG, aH, aI, aJ, aK, aL, aM, P, X i
	var n, z, Q, A, Y, aN, R, Z, aa, C, aO, aP, ab, aQ, aR, aS i
	var aT, aU, r, f, ac, aV, aW, aX, aY, aZ, d, a0, ad, a1, a2, ae i
	var a3, a4, a5, a6, a7, a8, af, ag, a9, S, T, ba, t, D, ah, bb i
	var ai, aj, ak, bc, bd, be, bf, bg, bh, bi, o i
	var al, bj j
	_, _, _, _, _, _, _, _, _, _, _ = ar, as, au, aJ, aK, aR, aS, aU, a4, a5, a7
	E = 0
	am = m.G0
	e = am - 16
	m.G0 = e
	U = Fn28611(m, l0, E, e+11)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if U == -1 {
		o = E
		goto b
	}
	c = Fn52206(m, 24, 48)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	g = Fn52206(m, 40, 48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = g
	if g != 0 {
		goto h
	}
g:
	V = 2008
	if l0 == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = V
	aq = *I(p.Add(a, base.MemoryEA(m, 14841856, 0, 4)))
	ar = Fn9472(m, l0+85, aq)
	a = m.M
	as = Fn9472(m, l0+597, 1081172)
	a = m.M
j:
	if c == 0 {
		goto k
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn52152(m, av)
	a = m.M
	aw = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, aw)
	a = m.M
	Fn9058(m, c)
	a = m.M
k:
	o = E
b:
	m.G0 = e + 16
	return o
a:
	return 0
h:
	al = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 8))) = al
	*J(p.Add(a, v(u(g))+12)) = 35184372097024
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g+28)), 0, 1))) = b(F)
	W = 18399584
	*I(p.Add(a, v(u(g))+8)) = W
	*I(p.Add(a, v(u(g))+4)) = W
	*I(p.Add(a, u(g))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4))) = F
	*I(p.Add(a, v(u(g))+32)) = 4192
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l2
	*J(p.Add(a, v(u(c))+8)) = al
	G = l2 << 2
	q = U
	K = c
l:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = w
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if ax == 0 {
		goto m
	}
	ay = i(*B(p.Add(a, v(u(e))+11)))
	if ay&1 == 0 {
		goto n
	}
m:
	bj = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+8)) = bj + 1
	x = *I(p.Add(a, v(u(c))+4))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	L = *I(p.Add(a, v(u(x))+4))
	if u(az-L) < 16 {
		goto o
	}
	*I(p.Add(a, v(u(x))+4)) = L + 16
	l = L
p:
	if l == 0 {
		goto q
	}
	y = *I(p.Add(a, v(u(c))+4))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	N = *I(p.Add(a, v(u(y))+4))
	O = (G + 11 + q) & -8
	if u(aC-N) < u(O) {
		goto r
	}
	*I(p.Add(a, v(u(y))+4)) = N + O
	s = N
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = s
	if s != 0 {
		goto t
	}
q:
	if c == 0 {
		goto u
	}
	aF = *I(p.Add(a, v(u(c))+4))
	Fn52152(m, aF)
	a = m.M
	aG = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, aG)
	a = m.M
	Fn9058(m, c)
	a = m.M
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = 2008
	aH = 0
	aI = *I(p.Add(a, base.MemoryEA(m, 0, 14841856, 4)))
	aJ = Fn9465(m, l0+85, aI)
	a = m.M
	aK = 0
	aL = i(*H(p.Add(a, k[26])))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+601)), 0, 2))) = h(aL)
	aM = *I(p.Add(a, k[27]))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 597, 4))) = aM
	o = aH
	goto b
i:
	*I(p.Add(a, base.MemoryEA(m, 0, 18366164, 4))) = V
	at = *I(p.Add(a, base.MemoryEA(m, 14841856, 0, 4)))
	au = Fn9472(m, 18366176, at)
	a = m.M
	goto j
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 0
	if u(q) < 2 {
		goto e
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 699, 1))))
	if bf&1 == 0 {
		goto v
	}
	Fn28604(m, l0, q)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
e:
	o = c
	goto b
w:
	if c == 0 {
		goto x
	}
	bd = *I(p.Add(a, v(u(c))+4))
	Fn52152(m, bd)
	a = m.M
	be = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, be)
	a = m.M
	Fn9058(m, c)
	a = m.M
x:
	o = 0
	goto b
o:
	aA = Fn52150(m, x, 16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	l = aA
	goto p
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = l
	P = s + G + 4
	if l2 == 0 {
		ai = P
		aj = s
		goto f
	}
	X = P + q + -1
	n = P
	z = q
	Q = 0
	A = l1 + 32
	Y = l2
y:
	if z == 0 {
		goto z
	}
	aN = *I(p.Add(a, v(u(e))+12))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 1))))
	if R == 253 {
		goto A
	}
	Z = 9
B:
	if R == 252 {
		goto C
	}
	aa = Z
D:
	if u(R) < 252 {
		goto E
	}
	C = aa
F:
	if u(C) <= u(z) {
		goto G
	}
z:
	if c == 0 {
		goto H
	}
	aO = *I(p.Add(a, v(u(c))+4))
	Fn52152(m, aO)
	a = m.M
	aP = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, aP)
	a = m.M
	Fn9058(m, c)
	a = m.M
H:
	ab = 2027
	if l0 == 0 {
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = ab
	aQ = *I(p.Add(a, base.MemoryEA(m, 14841932, 0, 4)))
	aR = Fn9472(m, l0+85, aQ)
	a = m.M
	aS = Fn9472(m, l0+597, 1081172)
	a = m.M
J:
	o = 0
	goto b
r:
	aD = Fn52150(m, y, O)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	s = aD
	goto s
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(aj+G)), 0, 4))) = ai
	ak = Fn28611(m, l0, 0, e+11)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if ak != -1 {
		q = ak
		K = l
		goto l
	}
	goto w
K:
	bb = *I(p.Add(a, v(u(l))+4))
	ai = t
	aj = bb
	goto f
G:
	r = e + 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if 250 < u(ac) {
		goto L
	}
	*I(p.Add(a, u(r))) = f + 1
	aV = i(*B(p.Add(a, u(f))))
	d = aV
c:
	a0 = *I(p.Add(a, v(u(l))+4))
	ad = a0 + Q
	if d != -1 {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = 0
	t = n
	D = C
d:
	ah = Y + -1
	if ah != 0 {
		n = t
		z = z - D
		Q = Q + 4
		A = A + 84
		Y = ah
		goto y
	}
	goto K
A:
	Z = 4
	goto B
C:
	aa = 3
	goto D
E:
	C = 1
	goto F
I:
	*I(p.Add(a, base.MemoryEA(m, 0, 18366164, 4))) = ab
	aT = *I(p.Add(a, base.MemoryEA(m, 14841932, 0, 4)))
	aU = Fn9472(m, 18366176, aT)
	a = m.M
	goto J
L:
	switch ac + -251 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	default:
	}
	*I(p.Add(a, u(r))) = f + 9
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 4)))
	d = aZ
	goto c
P:
	*I(p.Add(a, u(r))) = f + 4
	aX = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 2))))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))))
	d = aX | aY<<16
	goto c
O:
	*I(p.Add(a, u(r))) = f + 3
	aW = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 2))))
	d = aW
	goto c
N:
	*I(p.Add(a, u(r))) = f + 1
	d = -1
	goto c
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = n
	if u(X) < u(n) {
		goto Q
	}
	if u(d) <= u(X-n) {
		goto R
	}
Q:
	if c == 0 {
		goto S
	}
	a1 = *I(p.Add(a, v(u(c))+4))
	Fn52152(m, a1)
	a = m.M
	a2 = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, a2)
	a = m.M
	Fn9058(m, c)
	a = m.M
S:
	ae = 2027
	if l0 == 0 {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = ae
	a3 = *I(p.Add(a, base.MemoryEA(m, 14841932, 0, 4)))
	a4 = Fn9472(m, l0+85, a3)
	a = m.M
	a5 = Fn9472(m, l0+597, 1081172)
	a = m.M
U:
	o = 0
	goto b
R:
	if d == 0 {
		goto V
	}
	a8 = *I(p.Add(a, v(u(e))+12))
	base.MemoryCopy(m, n, a8, d)
V:
	af = n + d
	ag = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))) = b(ag)
	a9 = *I(p.Add(a, v(u(e))+12))
	*I(p.Add(a, v(u(e))+12)) = a9 + d
	S = d + C
	T = af + 1
	if l1 == ag {
		t = T
		D = S
		goto d
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if u(d) <= u(ba) {
		t = T
		D = S
		goto d
	}
	*I(p.Add(a, u(A))) = d
	t = T
	D = S
	goto d
T:
	*I(p.Add(a, base.MemoryEA(m, 0, 18366164, 4))) = ae
	a6 = *I(p.Add(a, base.MemoryEA(m, 14841932, 0, 4)))
	a7 = Fn9472(m, 18366176, a6)
	a = m.M
	goto U
v:
	bh = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 716, 4))) = bh
	bi = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 3, 2))))
	*I(p.Add(a, v(u(l0))+708)) = bi
	goto e
}
func Fn28966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var as, c, t, n, R, w, d, T, o, g, at, U, au, av, x, aw i
	var ax, V, ay, y, z, az, aA, A, aB, e, W, X, h, aC, Y, aD i
	var aE, C, Z, aF, aG, D, aa, E, ab, q, F, ac, ad, ae, af, k i
	var aH, r, ag, aI, G, aJ, ah, aK, aL, H, ai, K, aj, s, L, ak i
	var al, am, an, N, aM, ao, aN, aO, aP, l, aQ, ap, aR, aS, O, P i
	var aq, f, aT, aU, aV, aW, aX, aY, aZ, a0, a1, Q, a2 i
	var ar, a3, a4, a5 j
	_, _ = az, aV
	as = m.G0
	c = as - 16
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if t == n {
		w = t
		goto m
	}
	R = t + 1
	*I(p.Add(a, u(l1))) = R
	w = R
m:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	*I(p.Add(a, u(c))) = l0
	if w != n {
		goto n
	}
	Q = n
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 11
	a2 = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = Q - a2
a:
	m.G0 = c + 16
	return
n:
	d = w
	T = n
o:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if o == 92 {
		goto p
	}
	if o != 34 {
		goto q
	}
	*I(p.Add(a, u(l1))) = d + 1
	g = *I(p.Add(a, u(c)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	U = *I(p.Add(a, v(u(g))+12))
	if 0 < at-U {
		x = U
		goto r
	}
	Fn17613(m, g, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *I(p.Add(a, v(u(g))+12))
	x = av
r:
	*I(p.Add(a, v(u(g))+12)) = x + 1
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(aw)
	ar = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+8)) = ar + 1
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if ax != 0 {
		goto a
	}
	V = *I(p.Add(a, u(c)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4)))
	y = base.I32_wrap_i64(ar)
	z = ay + (y ^ -1)
	*I(p.Add(a, v(u(V))+12)) = z
	if l3 == 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 3
	az = Fn7950(m, l2+16, z, y)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	goto a
f:
	aY = Fn28964(m, l2, f)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if aY != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = 16
	a0 = *I(p.Add(a, u(l1)))
	a1 = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = a0 - a1
	goto a
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = e
	*I(p.Add(a, v(u(l0))+24)) = 9
	goto a
s:
	f = Fn52206(m, 20, 16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto u
	}
	if f == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = 0
	aV = Fn9782(m, f+8, z, y)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto v
	}
	goto f
c:
	P = *I(p.Add(a, u(l1)))
	aq = *I(p.Add(a, v(u(l1))+8))
	if P != aq {
		d = P
		T = aq
		goto o
	}
	Q = P
	goto e
q:
	if 31 < u(o) {
		goto w
	}
	if o == 0 {
		Q = d
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 12
	aO = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = d - aO
	goto a
p:
	A = d + 1
	*I(p.Add(a, u(l1))) = A
	aB = *I(p.Add(a, v(u(l1))+4))
	e = d - aB
	if A == T {
		goto g
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 10041792, 1))))
	if X == 0 {
		goto x
	}
	*I(p.Add(a, u(l1))) = d + 2
	h = *I(p.Add(a, u(c)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	Y = *I(p.Add(a, v(u(h))+12))
	if 0 < aC-Y {
		C = Y
		goto y
	}
	Fn17613(m, h, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aE = *I(p.Add(a, v(u(h))+12))
	C = aE
y:
	*I(p.Add(a, v(u(h))+12)) = C + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(X)
	a3 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+8)) = a3 + 1
	goto c
b:
	return
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = e
	*I(p.Add(a, v(u(l0))+24)) = 10
	goto a
x:
	if W != 117 {
		goto g
	}
	*I(p.Add(a, u(l1))) = d + 2
	Z = 0
	aF = *I(p.Add(a, u(l1)))
	aG = *I(p.Add(a, v(u(l1))+8))
	D = Z
	aa = Z
z:
	E = aF + D
	if E == aG {
		goto h
	}
	ab = -48
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if u((q+ab)&255) < 10 {
		F = ab
		goto i
	}
	if 6 <= u((q+-65)&255) {
		goto A
	}
	F = -55
i:
	ac = 1
	*I(p.Add(a, u(l1))) = E + ac
	ad = 4
	ae = aa<<(uint(ad)%32) + q + F
	af = D + ac
	if af != ad {
		D = af
		aa = ae
		goto z
	}
	k = ae
B:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if aH != 0 {
		goto a
	}
	if k&-2048 != 55296 {
		ao = k
		goto j
	}
	if 56319 < u(k) {
		goto t
	}
	r = *I(p.Add(a, u(l1)))
	ag = *I(p.Add(a, v(u(l1))+8))
	if r == ag {
		goto d
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if aI != 92 {
		goto d
	}
	G = r + 1
	*I(p.Add(a, u(l1))) = G
	if G == ag {
		goto d
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if aJ == 117 {
		goto C
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = e
	*I(p.Add(a, v(u(l0))+24)) = 9
	goto a
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = e
	*I(p.Add(a, v(u(l0))+24)) = 8
	k = 0
	goto B
A:
	if 6 <= u((q+-97)&255) {
		goto h
	}
	F = -87
	goto i
j:
	Fn17629(m, c, ao)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	goto c
C:
	*I(p.Add(a, u(l1))) = r + 2
	ah = 0
	aK = *I(p.Add(a, u(l1)))
	aL = *I(p.Add(a, v(u(l1))+8))
	H = ah
	ai = ah
D:
	K = aK + H
	if K == aL {
		goto k
	}
	aj = -48
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if u((s+aj)&255) < 10 {
		L = aj
		goto l
	}
	if 6 <= u((s+-65)&255) {
		goto E
	}
	L = -55
l:
	ak = 1
	*I(p.Add(a, u(l1))) = K + ak
	al = 4
	am = ai<<(uint(al)%32) + s + L
	an = H + ak
	if an != al {
		H = an
		ai = am
		goto D
	}
	N = am
F:
	aM = *I(p.Add(a, v(u(l0))+24))
	if aM != 0 {
		goto a
	}
	if 4294966271 < u(N+-57344) {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = e
	*I(p.Add(a, v(u(l0))+24)) = 9
	goto a
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = e
	*I(p.Add(a, v(u(l0))+24)) = 8
	N = 0
	goto F
E:
	if 6 <= u((s+-97)&255) {
		goto k
	}
	L = -87
	goto l
G:
	ao = k<<10 + N + -56613888
	goto j
w:
	*I(p.Add(a, u(l1))) = d + 1
	aP = i(*B(p.Add(a, u(d))))
	l = *I(p.Add(a, u(c)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	ap = *I(p.Add(a, v(u(l))+12))
	if 0 < aQ-ap {
		O = ap
		goto H
	}
	Fn17613(m, l, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	aS = *I(p.Add(a, v(u(l))+12))
	O = aS
H:
	*I(p.Add(a, v(u(l))+12)) = O + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(aP)
	a4 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+8)) = a4 + 1
	goto c
u:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aX = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, f)
	a = m.M
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto b
}
func Fn30292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var au, c, av, Q, j, o, aw, R, k, q, S, T, ax, U, l, V i
	var x, W, ay, X, n, Y, Z, y, az, aa, r, z, aA, A, ab, aB i
	var aC, ac, aD, ad, C, aE, ae, aF, af, s, aG, ag, E, aH, aI, ah i
	var F, ai, G, aJ, aj, t, aK, ak, H, aL, aM, al, I, am, K, w i
	var aN, aO, aP, aQ, aR, an, L, aS, aT, aU, ao, N, aV, aW, ap, O i
	var aX, aY, aZ, aq, P, a0, f i
	var a1, a2, a3, e, g, h, a4, a5, ar, as, a6, a7, a8, a9, ba, bb d
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, at, bn, bo d
	au = m.G0
	c = au - 80
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = 4614256656552045848
	*J(p.Add(a, v(u(c))+64)) = 4609753056924675352
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, v(u(c))+56)) = a1
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(c))+48)) = a2
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(c))+40)) = a3
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, v(u(c))+32)) = e
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	av = m.G0
	Q = 16
	j = av - Q
	m.G0 = j
	a4 = Fn29860(m, c+48, c+56)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8))) = a4
	*J(p.Add(a, u(j))) = 0
	o = Fn29370(m, j+8, j)
	a = m.M
	m.G0 = j + Q
	aw = m.G0
	R = 16
	k = aw - R
	m.G0 = k
	a5 = Fn29860(m, c+40, c+56)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = a5
	*J(p.Add(a, u(k))) = 0
	q = Fn29370(m, k+8, k)
	a = m.M
	m.G0 = k + R
	ar = *D(p.Add(a, v(u(c))+56))
	if base.F64_le(ar, d(0)) != 0 {
		goto i
	}
	as = d(-3.141592653589793)
j:
	*D(p.Add(a, v(u(c))+24)) = base.F64_add(ar, as)
	S = 1
	T = 0
	if o != 0 {
		x = T
		W = S
		goto k
	}
	ax = m.G0
	U = 16
	l = ax - U
	m.G0 = l
	a6 = Fn29860(m, c+48, c+24)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = a6
	*J(p.Add(a, u(l))) = 0
	V = Fn29370(m, l+8, l)
	a = m.M
	m.G0 = l + U
	x = V
	W = V
k:
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(W)
	if q != 0 {
		Z = S
		y = T
		goto l
	}
	ay = m.G0
	X = 16
	n = ay - X
	m.G0 = n
	a7 = Fn29860(m, c+40, c+24)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = a7
	*J(p.Add(a, u(n))) = 0
	Y = Fn29370(m, n+8, n)
	a = m.M
	m.G0 = n + X
	Z = Y
	y = Y
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(Z)
	az = m.G0
	aa = 16
	r = az - aa
	m.G0 = r
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = base.F64_sub(a8, a9)
	Fn29844(m, r+8)
	a = m.M
	ba = *D(p.Add(a, v(u(r))+8))
	m.G0 = r + aa
	*D(p.Add(a, v(u(c))+16)) = ba
	z = 16
	aA = m.G0
	A = aA - z
	m.G0 = A
	ab = Fn29441(m, c+z, c+72, A+15)
	a = m.M
	m.G0 = A + z
	*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))) = b(ab)
	if ab == 0 {
		goto c
	}
	aB = i(*B(p.Add(a, u(l4))))
	aC = i(*B(p.Add(a, u(l5))))
	ac = (aB | aC) & 1
	*B(p.Add(a, u(l5))) = b(ac)
	*B(p.Add(a, u(l4))) = b(ac)
	*D(p.Add(a, v(u(c))+8)) = base.F64_abs(e)
	aD = m.G0
	ad = 16
	C = aD - ad
	m.G0 = C
	aE = Fn29441(m, c+8, c+64, C+15)
	a = m.M
	m.G0 = C + ad
	if aE == 0 {
		goto c
	}
	ae = 1
	*B(p.Add(a, u(l5))) = b(ae)
	*B(p.Add(a, u(l4))) = b(ae)
c:
	aF = m.G0
	af = 16
	s = aF - af
	m.G0 = s
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = base.F64_sub(bb, bc)
	Fn29844(m, s+8)
	a = m.M
	bd = *D(p.Add(a, v(u(s))+8))
	m.G0 = s + af
	if base.F64_ne(bd, d(0)) != 0 {
		goto d
	}
	be = *D(p.Add(a, v(u(l1))+16))
	*D(p.Add(a, v(u(c))+8)) = be
	aG = m.G0
	ag = 16
	E = aG - ag
	m.G0 = E
	aH = Fn29441(m, c+8, c+64, E+15)
	a = m.M
	m.G0 = E + ag
	bf = *D(p.Add(a, v(u(l1))+16))
	*D(p.Add(a, v(u(c))+8)) = bf
	bg = *D(p.Add(a, v(u(c))+64))
	*D(p.Add(a, u(c))) = base.F64_neg(bg)
	aI = m.G0
	ah = 16
	F = aI - ah
	m.G0 = F
	ai = Fn29441(m, c+8, c, F+15)
	a = m.M
	m.G0 = F + ah
	if aH != 0 {
		goto m
	}
	if ai == 0 {
		goto d
	}
m:
	if ai != 0 {
		goto n
	}
	G = base.F64_lt(h, e)
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 1))) = b(G)
	f = G
b:
	m.G0 = c + 80
	return f
i:
	as = d(3.141592653589793)
	goto j
d:
	aJ = m.G0
	aj = 16
	t = aJ - aj
	m.G0 = t
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = base.F64_sub(bh, bi)
	Fn29844(m, t+8)
	a = m.M
	bj = *D(p.Add(a, v(u(t))+8))
	m.G0 = t + aj
	if base.F64_ne(bj, d(0)) != 0 {
		goto e
	}
	bk = *D(p.Add(a, v(u(l2))+16))
	*D(p.Add(a, v(u(c))+8)) = bk
	aK = m.G0
	ak = 16
	H = aK - ak
	m.G0 = H
	aL = Fn29441(m, c+8, c+64, H+15)
	a = m.M
	m.G0 = H + ak
	bl = *D(p.Add(a, v(u(l2))+16))
	*D(p.Add(a, v(u(c))+8)) = bl
	bm = *D(p.Add(a, v(u(c))+64))
	*D(p.Add(a, u(c))) = base.F64_neg(bm)
	aM = m.G0
	al = 16
	I = aM - al
	m.G0 = I
	am = Fn29441(m, c+8, c, I+15)
	a = m.M
	m.G0 = I + al
	if aL != 0 {
		goto p
	}
	if am == 0 {
		goto e
	}
p:
	if am != 0 {
		goto q
	}
	K = base.F64_lt(g, e)
r:
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 1))) = b(K)
	f = K
	goto b
n:
	G = base.F64_gt(h, e)
	goto o
e:
	w = 0
	aN = i(*B(p.Add(a, u(l4))))
	if aN != 1 {
		f = w
		goto b
	}
	aO = i(*B(p.Add(a, u(l5))))
	if aO&1 == 0 {
		f = w
		goto b
	}
	aP = i(*B(p.Add(a, u(l6))))
	if aP != 0 {
		goto s
	}
	if base.F64_le(g, e) == 0 {
		goto t
	}
	if base.F64_ge(h, e) != 0 {
		goto u
	}
t:
	if base.F64_ge(g, e) == 0 {
		goto a
	}
	if base.F64_le(h, e) == 0 {
		goto a
	}
	if x&y == 0 {
		goto f
	}
a:
	f = 1
	goto b
q:
	K = base.F64_gt(g, e)
	goto r
s:
	at = *D(p.Add(a, v(u(c))+72))
	if base.F64_le(base.F64_sub(base.F64_sub(at, g), h), at) == 0 {
		goto v
	}
	if o&base.F64_le(g, e) != 0 {
		goto g
	}
	if q&base.F64_le(h, e) != 0 {
		goto g
	}
	aR = m.G0
	an = 16
	L = aR - an
	m.G0 = L
	aS = Fn29441(m, c+32, c+64, L+15)
	a = m.M
	m.G0 = L + an
	if aS == 0 {
		goto w
	}
g:
	aT = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 1))) = b(aT)
	goto a
f:
	aQ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 1))) = b(aQ)
	goto a
u:
	if x&y != 0 {
		goto a
	}
	goto f
v:
	if o&base.F64_ge(g, e) != 0 {
		goto h
	}
	if q&base.F64_ge(h, e) != 0 {
		goto h
	}
	bo = *D(p.Add(a, v(u(c))+64))
	*D(p.Add(a, v(u(c))+8)) = base.F64_neg(bo)
	aW = m.G0
	ap = 16
	O = aW - ap
	m.G0 = O
	aX = Fn29441(m, c+32, c+8, O+15)
	a = m.M
	m.G0 = O + ap
	if aX == 0 {
		goto x
	}
h:
	aY = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 1))) = b(aY)
	goto a
w:
	if o|q != 0 {
		goto a
	}
	bn = *D(p.Add(a, v(u(c))+64))
	*D(p.Add(a, v(u(c))+8)) = base.F64_neg(bn)
	aU = m.G0
	ao = 16
	N = aU - ao
	m.G0 = N
	aV = Fn29441(m, c+32, c+8, N+15)
	a = m.M
	m.G0 = N + ao
	if aV == 0 {
		goto a
	}
	f = w
	goto b
x:
	if o|q != 0 {
		goto a
	}
	aZ = m.G0
	aq = 16
	P = aZ - aq
	m.G0 = P
	a0 = Fn29441(m, c+32, c+64, P+15)
	a = m.M
	m.G0 = P + aq
	if a0 != 0 {
		f = w
		goto b
	}
	goto a
	goto a
}
func Fn30302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var au, c, av, Q, j, o, aw, R, k, q, S, T, ax, U, l, V i
	var x, W, ay, X, n, Y, Z, y, az, aa, r, z, aA, A, ab, aB i
	var aC, ac, aD, ad, C, aE, ae, aF, af, s, aG, ag, E, aH, aI, ah i
	var F, ai, G, aJ, aj, t, aK, ak, H, aL, aM, al, I, am, K, w i
	var aN, aO, aP, aQ, aR, an, L, aS, aT, aU, ao, N, aV, aW, ap, O i
	var aX, aY, aZ, aq, P, a0, f i
	var a1, a2, a3, e, g, h, a4, a5, ar, as, a6, a7, a8, a9, ba, bb d
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, at, bn, bo d
	au = m.G0
	c = au - 80
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = 4614256656552045848
	*J(p.Add(a, v(u(c))+64)) = 4609753056924675352
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, v(u(c))+56)) = a1
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(c))+48)) = a2
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(c))+40)) = a3
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(c))+32)) = e
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	av = m.G0
	Q = 16
	j = av - Q
	m.G0 = j
	a4 = Fn29860(m, c+48, c+56)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8))) = a4
	*J(p.Add(a, u(j))) = 0
	o = Fn29370(m, j+8, j)
	a = m.M
	m.G0 = j + Q
	aw = m.G0
	R = 16
	k = aw - R
	m.G0 = k
	a5 = Fn29860(m, c+40, c+56)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = a5
	*J(p.Add(a, u(k))) = 0
	q = Fn29370(m, k+8, k)
	a = m.M
	m.G0 = k + R
	ar = *D(p.Add(a, v(u(c))+56))
	if base.F64_le(ar, d(0)) != 0 {
		goto i
	}
	as = d(-3.141592653589793)
j:
	*D(p.Add(a, v(u(c))+24)) = base.F64_add(ar, as)
	S = 1
	T = 0
	if o != 0 {
		x = T
		W = S
		goto k
	}
	ax = m.G0
	U = 16
	l = ax - U
	m.G0 = l
	a6 = Fn29860(m, c+48, c+24)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = a6
	*J(p.Add(a, u(l))) = 0
	V = Fn29370(m, l+8, l)
	a = m.M
	m.G0 = l + U
	x = V
	W = V
k:
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(W)
	if q != 0 {
		Z = S
		y = T
		goto l
	}
	ay = m.G0
	X = 16
	n = ay - X
	m.G0 = n
	a7 = Fn29860(m, c+40, c+24)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = a7
	*J(p.Add(a, u(n))) = 0
	Y = Fn29370(m, n+8, n)
	a = m.M
	m.G0 = n + X
	Z = Y
	y = Y
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(Z)
	az = m.G0
	aa = 16
	r = az - aa
	m.G0 = r
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = base.F64_sub(a8, a9)
	Fn29844(m, r+8)
	a = m.M
	ba = *D(p.Add(a, v(u(r))+8))
	m.G0 = r + aa
	*D(p.Add(a, v(u(c))+16)) = ba
	z = 16
	aA = m.G0
	A = aA - z
	m.G0 = A
	ab = Fn29441(m, c+z, c+72, A+15)
	a = m.M
	m.G0 = A + z
	*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))) = b(ab)
	if ab == 0 {
		goto c
	}
	aB = i(*B(p.Add(a, u(l4))))
	aC = i(*B(p.Add(a, u(l5))))
	ac = (aB | aC) & 1
	*B(p.Add(a, u(l5))) = b(ac)
	*B(p.Add(a, u(l4))) = b(ac)
	*D(p.Add(a, v(u(c))+8)) = base.F64_abs(e)
	aD = m.G0
	ad = 16
	C = aD - ad
	m.G0 = C
	aE = Fn29441(m, c+8, c+64, C+15)
	a = m.M
	m.G0 = C + ad
	if aE == 0 {
		goto c
	}
	ae = 1
	*B(p.Add(a, u(l5))) = b(ae)
	*B(p.Add(a, u(l4))) = b(ae)
c:
	aF = m.G0
	af = 16
	s = aF - af
	m.G0 = s
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = base.F64_sub(bb, bc)
	Fn29844(m, s+8)
	a = m.M
	bd = *D(p.Add(a, v(u(s))+8))
	m.G0 = s + af
	if base.F64_ne(bd, d(0)) != 0 {
		goto d
	}
	be = *D(p.Add(a, v(u(l1))+16))
	*D(p.Add(a, v(u(c))+8)) = be
	aG = m.G0
	ag = 16
	E = aG - ag
	m.G0 = E
	aH = Fn29441(m, c+8, c+64, E+15)
	a = m.M
	m.G0 = E + ag
	bf = *D(p.Add(a, v(u(l1))+16))
	*D(p.Add(a, v(u(c))+8)) = bf
	bg = *D(p.Add(a, v(u(c))+64))
	*D(p.Add(a, u(c))) = base.F64_neg(bg)
	aI = m.G0
	ah = 16
	F = aI - ah
	m.G0 = F
	ai = Fn29441(m, c+8, c, F+15)
	a = m.M
	m.G0 = F + ah
	if aH != 0 {
		goto m
	}
	if ai == 0 {
		goto d
	}
m:
	if ai != 0 {
		goto n
	}
	G = base.F64_lt(h, e)
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 1))) = b(G)
	f = G
b:
	m.G0 = c + 80
	return f
i:
	as = d(3.141592653589793)
	goto j
d:
	aJ = m.G0
	aj = 16
	t = aJ - aj
	m.G0 = t
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = base.F64_sub(bh, bi)
	Fn29844(m, t+8)
	a = m.M
	bj = *D(p.Add(a, v(u(t))+8))
	m.G0 = t + aj
	if base.F64_ne(bj, d(0)) != 0 {
		goto e
	}
	bk = *D(p.Add(a, v(u(l2))+16))
	*D(p.Add(a, v(u(c))+8)) = bk
	aK = m.G0
	ak = 16
	H = aK - ak
	m.G0 = H
	aL = Fn29441(m, c+8, c+64, H+15)
	a = m.M
	m.G0 = H + ak
	bl = *D(p.Add(a, v(u(l2))+16))
	*D(p.Add(a, v(u(c))+8)) = bl
	bm = *D(p.Add(a, v(u(c))+64))
	*D(p.Add(a, u(c))) = base.F64_neg(bm)
	aM = m.G0
	al = 16
	I = aM - al
	m.G0 = I
	am = Fn29441(m, c+8, c, I+15)
	a = m.M
	m.G0 = I + al
	if aL != 0 {
		goto p
	}
	if am == 0 {
		goto e
	}
p:
	if am != 0 {
		goto q
	}
	K = base.F64_lt(g, e)
r:
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 1))) = b(K)
	f = K
	goto b
n:
	G = base.F64_gt(h, e)
	goto o
e:
	w = 0
	aN = i(*B(p.Add(a, u(l4))))
	if aN != 1 {
		f = w
		goto b
	}
	aO = i(*B(p.Add(a, u(l5))))
	if aO&1 == 0 {
		f = w
		goto b
	}
	aP = i(*B(p.Add(a, u(l6))))
	if aP != 0 {
		goto s
	}
	if base.F64_le(g, e) == 0 {
		goto t
	}
	if base.F64_ge(h, e) != 0 {
		goto u
	}
t:
	if base.F64_ge(g, e) == 0 {
		goto a
	}
	if base.F64_le(h, e) == 0 {
		goto a
	}
	if x&y == 0 {
		goto f
	}
a:
	f = 1
	goto b
q:
	K = base.F64_gt(g, e)
	goto r
s:
	at = *D(p.Add(a, v(u(c))+72))
	if base.F64_le(base.F64_sub(base.F64_sub(at, g), h), at) == 0 {
		goto v
	}
	if base.F64_le(g, e)&o != 0 {
		goto g
	}
	if base.F64_le(h, e)&q != 0 {
		goto g
	}
	aR = m.G0
	an = 16
	L = aR - an
	m.G0 = L
	aS = Fn29441(m, c+32, c+64, L+15)
	a = m.M
	m.G0 = L + an
	if aS == 0 {
		goto w
	}
g:
	aT = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 1))) = b(aT)
	goto a
f:
	aQ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 1))) = b(aQ)
	goto a
u:
	if x&y != 0 {
		goto a
	}
	goto f
v:
	if base.F64_ge(g, e)&o != 0 {
		goto h
	}
	if base.F64_ge(h, e)&q != 0 {
		goto h
	}
	bo = *D(p.Add(a, v(u(c))+64))
	*D(p.Add(a, v(u(c))+8)) = base.F64_neg(bo)
	aW = m.G0
	ap = 16
	O = aW - ap
	m.G0 = O
	aX = Fn29441(m, c+32, c+8, O+15)
	a = m.M
	m.G0 = O + ap
	if aX == 0 {
		goto x
	}
h:
	aY = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 1))) = b(aY)
	goto a
w:
	if o|q != 0 {
		goto a
	}
	bn = *D(p.Add(a, v(u(c))+64))
	*D(p.Add(a, v(u(c))+8)) = base.F64_neg(bn)
	aU = m.G0
	ao = 16
	N = aU - ao
	m.G0 = N
	aV = Fn29441(m, c+32, c+8, N+15)
	a = m.M
	m.G0 = N + ao
	if aV == 0 {
		goto a
	}
	f = w
	goto b
x:
	if o|q != 0 {
		goto a
	}
	aZ = m.G0
	aq = 16
	P = aZ - aq
	m.G0 = P
	a0 = Fn29441(m, c+32, c+64, P+15)
	a = m.M
	m.G0 = P + aq
	if a0 != 0 {
		f = w
		goto b
	}
	goto a
	goto a
}
func Fn33809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var au, c, av, Q, j, o, aw, R, k, q, S, T, ax, U, l, V i
	var x, W, ay, X, n, Y, Z, y, az, aa, r, z, aA, A, ab, aB i
	var aC, ac, aD, ad, C, aE, ae, aF, af, s, aG, ag, E, aH, aI, ah i
	var F, ai, G, aJ, aj, t, aK, ak, H, aL, aM, al, I, am, K, w i
	var aN, aO, aP, aQ, aR, an, L, aS, aT, aU, ao, N, aV, aW, ap, O i
	var aX, aY, aZ, aq, P, a0, f i
	var a1, a2, a3, e, g, h, a4, a5, ar, as, a6, a7, a8, a9, ba, bb d
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, at, bn, bo d
	au = m.G0
	c = au - 80
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = 4614256656552045848
	*J(p.Add(a, v(u(c))+64)) = 4609753056924675352
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, v(u(c))+56)) = a1
	a2 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(c))+48)) = a2
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(c))+40)) = a3
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(c))+32)) = e
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	av = m.G0
	Q = 16
	j = av - Q
	m.G0 = j
	a4 = Fn29860(m, c+48, c+56)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8))) = a4
	*J(p.Add(a, u(j))) = 0
	o = Fn29370(m, j+8, j)
	a = m.M
	m.G0 = j + Q
	aw = m.G0
	R = 16
	k = aw - R
	m.G0 = k
	a5 = Fn29860(m, c+40, c+56)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = a5
	*J(p.Add(a, u(k))) = 0
	q = Fn29370(m, k+8, k)
	a = m.M
	m.G0 = k + R
	ar = *D(p.Add(a, v(u(c))+56))
	if base.F64_le(ar, d(0)) != 0 {
		goto i
	}
	as = d(-3.141592653589793)
j:
	*D(p.Add(a, v(u(c))+24)) = base.F64_add(ar, as)
	S = 1
	T = 0
	if o != 0 {
		x = T
		W = S
		goto k
	}
	ax = m.G0
	U = 16
	l = ax - U
	m.G0 = l
	a6 = Fn29860(m, c+48, c+24)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = a6
	*J(p.Add(a, u(l))) = 0
	V = Fn29370(m, l+8, l)
	a = m.M
	m.G0 = l + U
	x = V
	W = V
k:
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(W)
	if q != 0 {
		Z = S
		y = T
		goto l
	}
	ay = m.G0
	X = 16
	n = ay - X
	m.G0 = n
	a7 = Fn29860(m, c+40, c+24)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = a7
	*J(p.Add(a, u(n))) = 0
	Y = Fn29370(m, n+8, n)
	a = m.M
	m.G0 = n + X
	Z = Y
	y = Y
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(Z)
	az = m.G0
	aa = 16
	r = az - aa
	m.G0 = r
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = base.F64_sub(a8, a9)
	Fn29844(m, r+8)
	a = m.M
	ba = *D(p.Add(a, v(u(r))+8))
	m.G0 = r + aa
	*D(p.Add(a, v(u(c))+16)) = ba
	z = 16
	aA = m.G0
	A = aA - z
	m.G0 = A
	ab = Fn29441(m, c+z, c+72, A+15)
	a = m.M
	m.G0 = A + z
	*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))) = b(ab)
	if ab == 0 {
		goto c
	}
	aB = i(*B(p.Add(a, u(l4))))
	aC = i(*B(p.Add(a, u(l5))))
	ac = (aB | aC) & 1
	*B(p.Add(a, u(l5))) = b(ac)
	*B(p.Add(a, u(l4))) = b(ac)
	*D(p.Add(a, v(u(c))+8)) = base.F64_abs(e)
	aD = m.G0
	ad = 16
	C = aD - ad
	m.G0 = C
	aE = Fn29441(m, c+8, c+64, C+15)
	a = m.M
	m.G0 = C + ad
	if aE == 0 {
		goto c
	}
	ae = 1
	*B(p.Add(a, u(l5))) = b(ae)
	*B(p.Add(a, u(l4))) = b(ae)
c:
	aF = m.G0
	af = 16
	s = aF - af
	m.G0 = s
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = base.F64_sub(bb, bc)
	Fn29844(m, s+8)
	a = m.M
	bd = *D(p.Add(a, v(u(s))+8))
	m.G0 = s + af
	if base.F64_ne(bd, d(0)) != 0 {
		goto d
	}
	be = *D(p.Add(a, v(u(l1))+16))
	*D(p.Add(a, v(u(c))+8)) = be
	aG = m.G0
	ag = 16
	E = aG - ag
	m.G0 = E
	aH = Fn29441(m, c+8, c+64, E+15)
	a = m.M
	m.G0 = E + ag
	bf = *D(p.Add(a, v(u(l1))+16))
	*D(p.Add(a, v(u(c))+8)) = bf
	bg = *D(p.Add(a, v(u(c))+64))
	*D(p.Add(a, u(c))) = base.F64_neg(bg)
	aI = m.G0
	ah = 16
	F = aI - ah
	m.G0 = F
	ai = Fn29441(m, c+8, c, F+15)
	a = m.M
	m.G0 = F + ah
	if aH != 0 {
		goto m
	}
	if ai == 0 {
		goto d
	}
m:
	if ai != 0 {
		goto n
	}
	G = base.F64_lt(h, e)
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 1))) = b(G)
	f = G
b:
	m.G0 = c + 80
	return f
i:
	as = d(3.141592653589793)
	goto j
d:
	aJ = m.G0
	aj = 16
	t = aJ - aj
	m.G0 = t
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = base.F64_sub(bh, bi)
	Fn29844(m, t+8)
	a = m.M
	bj = *D(p.Add(a, v(u(t))+8))
	m.G0 = t + aj
	if base.F64_ne(bj, d(0)) != 0 {
		goto e
	}
	bk = *D(p.Add(a, v(u(l2))+16))
	*D(p.Add(a, v(u(c))+8)) = bk
	aK = m.G0
	ak = 16
	H = aK - ak
	m.G0 = H
	aL = Fn29441(m, c+8, c+64, H+15)
	a = m.M
	m.G0 = H + ak
	bl = *D(p.Add(a, v(u(l2))+16))
	*D(p.Add(a, v(u(c))+8)) = bl
	bm = *D(p.Add(a, v(u(c))+64))
	*D(p.Add(a, u(c))) = base.F64_neg(bm)
	aM = m.G0
	al = 16
	I = aM - al
	m.G0 = I
	am = Fn29441(m, c+8, c, I+15)
	a = m.M
	m.G0 = I + al
	if aL != 0 {
		goto p
	}
	if am == 0 {
		goto e
	}
p:
	if am != 0 {
		goto q
	}
	K = base.F64_lt(g, e)
r:
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 1))) = b(K)
	f = K
	goto b
n:
	G = base.F64_gt(h, e)
	goto o
e:
	w = 0
	aN = i(*B(p.Add(a, u(l4))))
	if aN != 1 {
		f = w
		goto b
	}
	aO = i(*B(p.Add(a, u(l5))))
	if aO&1 == 0 {
		f = w
		goto b
	}
	aP = i(*B(p.Add(a, u(l6))))
	if aP != 0 {
		goto s
	}
	if base.F64_le(g, e) == 0 {
		goto t
	}
	if base.F64_ge(h, e) != 0 {
		goto u
	}
t:
	if base.F64_ge(g, e) == 0 {
		goto a
	}
	if base.F64_le(h, e) == 0 {
		goto a
	}
	if x&y == 0 {
		goto f
	}
a:
	f = 1
	goto b
q:
	K = base.F64_gt(g, e)
	goto r
s:
	at = *D(p.Add(a, v(u(c))+72))
	if base.F64_le(base.F64_sub(base.F64_sub(at, g), h), at) == 0 {
		goto v
	}
	if base.F64_le(g, e)&o != 0 {
		goto g
	}
	if base.F64_le(h, e)&q != 0 {
		goto g
	}
	aR = m.G0
	an = 16
	L = aR - an
	m.G0 = L
	aS = Fn29441(m, c+32, c+64, L+15)
	a = m.M
	m.G0 = L + an
	if aS == 0 {
		goto w
	}
g:
	aT = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 1))) = b(aT)
	goto a
f:
	aQ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 1))) = b(aQ)
	goto a
u:
	if x&y != 0 {
		goto a
	}
	goto f
v:
	if base.F64_ge(g, e)&o != 0 {
		goto h
	}
	if base.F64_ge(h, e)&q != 0 {
		goto h
	}
	bo = *D(p.Add(a, v(u(c))+64))
	*D(p.Add(a, v(u(c))+8)) = base.F64_neg(bo)
	aW = m.G0
	ap = 16
	O = aW - ap
	m.G0 = O
	aX = Fn29441(m, c+32, c+8, O+15)
	a = m.M
	m.G0 = O + ap
	if aX == 0 {
		goto x
	}
h:
	aY = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 1))) = b(aY)
	goto a
w:
	if o|q != 0 {
		goto a
	}
	bn = *D(p.Add(a, v(u(c))+64))
	*D(p.Add(a, v(u(c))+8)) = base.F64_neg(bn)
	aU = m.G0
	ao = 16
	N = aU - ao
	m.G0 = N
	aV = Fn29441(m, c+32, c+8, N+15)
	a = m.M
	m.G0 = N + ao
	if aV == 0 {
		goto a
	}
	f = w
	goto b
x:
	if o|q != 0 {
		goto a
	}
	aZ = m.G0
	aq = 16
	P = aZ - aq
	m.G0 = P
	a0 = Fn29441(m, c+32, c+64, P+15)
	a = m.M
	m.G0 = P + aq
	if a0 != 0 {
		f = w
		goto b
	}
	goto a
	goto a
}
func Fn38630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, r, P, Q, d, s, R, t, w, S, x, T, U, y, o, V i
	var e, W, j, X, Y, Z, aa, ab, ac, ad, ae, af, ag, f, z, ah i
	var A, ai, aj, ak, g, al, k, am, an, ao, ap, aq, ar, as, at, au i
	var av, h, C, l, D, aw, ax, ay, az, E, aA, aB, aC, aD, aE, aF i
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, F i
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, G, a9 i
	var ba, H, q, bb, bc, bd, J, be, bf, bg, bh, bi, bj, K, bk, bl i
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB i
	var bC, bD, n, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, L, bP i
	var bQ, bR, N, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 i
	var b5, b6, b7, b8, b9, ca, cb, O, cc, cd, ce, cf, cg, ch, ci, cj i
	var ck, cl, cm, cn i
	_, _, _ = W, al, bl
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r != 0 {
		goto q
	}
	d = 1
r:
	*I(p.Add(a, v(u(l0))+20)) = l2 + 100
	s = -4
	if u(s) < u(c+s) {
		goto s
	}
	if c != 4 {
		goto d
	}
	R = *I(p.Add(a, v(u(l2))+16))
	if R != 0 {
		goto d
	}
	t = *I(p.Add(a, v(u(l0))+8))
	w = *I(p.Add(a, v(u(l0))+12))
	if t != w {
		goto t
	}
	x = 1
u:
	if x == 0 {
		goto d
	}
	Fn38644(m, l0, l1, l2, l3, l4, l5, l6, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 152, 4)))
	if U != 2 {
		goto d
	}
	*I(p.Add(a, u(l0))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = 3
	return
q:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	d = base.B2i32(P != Q)
	goto r
d:
	return
s:
	y = l2 + 96
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = o
	V = *I(p.Add(a, u(l0)))
	switch V + -1 {
	case 0:
		goto v
	default:
		l = o
	case 2:
		goto w
	}
h:
	if c != 2 {
		goto x
	}
	D = l
y:
	aw = *I(p.Add(a, v(u(l0))+12))
	ax = *I(p.Add(a, v(u(l0))+8))
	Fn29393(m, l0, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if E == 70 {
		goto z
	}
	if E != 48 {
		goto A
	}
z:
	aA = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aA)
B:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 152, 4)))
	if aD != 1 {
		goto j
	}
	aE = Fn37831(m, l2, y, l5)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE == 0 {
		goto j
	}
	aG = *I(p.Add(a, v(u(l2))+88))
	if 1 < u(aG+-1) {
		goto k
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	if aH&1 == 0 {
		goto k
	}
	aI = *I(p.Add(a, v(u(l1))+12))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 1))))
	if aJ != 70 {
		goto C
	}
	aK = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aK)
c:
	a8 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(a8)
a:
	*I(p.Add(a, v(u(l0))+28)) = c
	*I(p.Add(a, v(u(l0))+24)) = l2
	goto d
t:
	S = Fn29698(m, t, w, l2+36)
	a = m.M
	x = S
	goto u
b:
	return
x:
	switch c + -1 {
	case 0, 2:
		goto D
	default:
		goto a
	}
w:
	switch c + -2 {
	case 0:
		goto E
	case 1:
		goto d
	default:
		C = 0
	}
F:
	*I(p.Add(a, u(l0))) = 0
	l = C
	goto h
v:
	e = *I(p.Add(a, v(u(l0))+4))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	j = 0
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if X != Y {
		f = j
		goto e
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if Z != aa {
		f = j
		goto e
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	if ab == ac {
		goto G
	}
	ad = Fn29699(m, l2+120)
	a = m.M
	if ad == 0 {
		f = j
		goto e
	}
	ae = *I(p.Add(a, v(u(e))+112))
	af = *I(p.Add(a, v(u(l2))+112))
	if ae+1 != af {
		f = j
		goto e
	}
G:
	ag = Fn29651(m, e, l2)
	a = m.M
	f = ag
e:
	if f != 0 {
		goto H
	}
	z = 0
	*I(p.Add(a, u(l0))) = z
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 6, 1))))
	if A == 70 {
		goto I
	}
	if A != 48 {
		goto J
	}
I:
	ai = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ai)
K:
	l = z
	goto h
H:
	if c != 2 {
		l = o
		goto h
	}
	*I(p.Add(a, u(l0))) = 0
	D = 1
	goto y
J:
	aj = i(*B(p.Add(a, v(u(l1))+6)))
	if 246 < u((aj+-58)&255) {
		goto L
	}
	ak = 49
	*B(p.Add(a, v(u(l1))+6)) = b(ak)
L:
	goto K
E:
	g = *I(p.Add(a, v(u(l0))+4))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	k = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if am != an {
		h = k
		goto f
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 108, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if ao != ap {
		h = k
		goto f
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	if aq == ar {
		goto M
	}
	as = Fn29699(m, l2+120)
	a = m.M
	if as == 0 {
		h = k
		goto f
	}
	at = *I(p.Add(a, v(u(g))+112))
	au = *I(p.Add(a, v(u(l2))+112))
	if at+1 != au {
		h = k
		goto f
	}
M:
	av = Fn29651(m, g, l2)
	a = m.M
	h = av
f:
	C = h
	goto F
A:
	aB = i(*B(p.Add(a, u(l1))))
	if 246 < u((aB+-58)&255) {
		goto N
	}
	aC = 49
	*B(p.Add(a, u(l1))) = b(aC)
N:
	goto B
j:
	if D|base.B2i32(ax != aw) != 0 {
		goto c
	}
	aS = *I(p.Add(a, v(u(l2))+152))
	if aS == 1 {
		goto c
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if aT&1 != 0 {
		goto c
	}
	aU = *I(p.Add(a, v(u(l1))+12))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 6, 1))))
	if F == 70 {
		goto O
	}
	if F != 48 {
		goto P
	}
O:
	aV = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aV)
Q:
	if d == 0 {
		goto c
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	aZ = *I(p.Add(a, v(u(l2))+104))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aY+aZ*20)), 4, 4)))
	a1 = Fn29384(m, l5, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if a1 == 0 {
		goto c
	}
	a3 = *I(p.Add(a, v(u(l1))+12))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 7, 1))))
	if a4 != 70 {
		goto R
	}
	a5 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(a5)
S:
	goto c
k:
	aN = *I(p.Add(a, v(u(l1))+12))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 1, 1))))
	if aO != 70 {
		goto T
	}
	aP = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aP)
U:
	goto c
C:
	aL = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((aL+-58)&255) {
		goto V
	}
	aM = 48
	*B(p.Add(a, v(u(l1))+4)) = b(aM)
V:
	goto c
T:
	aQ = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((aQ+-58)&255) {
		goto W
	}
	aR = 48
	*B(p.Add(a, v(u(l1))+1)) = b(aR)
W:
	goto U
P:
	aW = i(*B(p.Add(a, v(u(l1))+6)))
	if 246 < u((aW+-58)&255) {
		goto X
	}
	aX = 49
	*B(p.Add(a, v(u(l1))+6)) = b(aX)
X:
	goto Q
R:
	a6 = i(*B(p.Add(a, v(u(l1))+7)))
	if 245 < u((a6+-58)&255) {
		goto Y
	}
	a7 = 48
	*B(p.Add(a, v(u(l1))+7)) = b(a7)
Y:
	goto S
D:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 156, 1))))
	a9 = *I(p.Add(a, v(u(l0))+8))
	ba = *I(p.Add(a, v(u(l0))+12))
	if a9 != ba {
		goto Z
	}
	H = *I(p.Add(a, u(l0)))
	if H == 0 {
		goto aa
	}
	if G&1 != 0 {
		goto l
	}
aa:
	if H != 0 {
		goto m
	}
	q = 1
	bb = *I(p.Add(a, v(u(l2))+152))
	if bb == q {
		n = q
		goto i
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if bc&1 != 0 {
		n = q
		goto i
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(bd)), 6, 1))))
	if J == 70 {
		goto ab
	}
	if J != 48 {
		goto ac
	}
ab:
	be = 1
	*B(p.Add(a, v(u(l1))+9)) = b(be)
ad:
	n = 1
i:
	bE = *I(p.Add(a, v(u(l2))+16))
	if bE != 2 {
		goto ae
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 1))))
	if bG != 70 {
		goto af
	}
	bH = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bH)
ag:
	if d == 0 {
		goto a
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	bL = *I(p.Add(a, v(u(l2))+104))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bK+bL*20)), 4, 4)))
	bN = Fn29384(m, l5, bM)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	if bN != 0 {
		goto n
	}
	goto a
l:
	bh = *I(p.Add(a, v(u(l2))+96))
	bi = *I(p.Add(a, v(u(l0))+8))
	bj = *I(p.Add(a, v(u(l0))+12))
	K = Fn29701(m, bi, bj, l2+36)
	a = m.M
	bk = *I(p.Add(a, v(u(l0))+12))
	if K == bk {
		goto o
	}
	bl = Fn29702(m, l0+8, K)
	a = m.M
	bm = *I(p.Add(a, v(u(l0))+8))
	bn = *I(p.Add(a, v(u(l0))+12))
	if bm != bn {
		goto o
	}
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = bh
o:
	bo = *I(p.Add(a, v(u(l2))+152))
	if bo != 2 {
		goto ah
	}
	if c != 3 {
		goto a
	}
	bp = Fn29383(m, l5, l2)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	if bp == 0 {
		goto a
	}
	br = *I(p.Add(a, v(u(l2))+88))
	if 1 < u(br+-1) {
		goto p
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	if bs&1 == 0 {
		goto p
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(bt)), 4, 1))))
	if bu != 70 {
		goto ai
	}
	bv = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bv)
aj:
	goto a
m:
	n = 0
	goto i
Z:
	if G&1 != 0 {
		goto l
	}
	goto m
ac:
	bf = i(*B(p.Add(a, v(u(l1))+6)))
	if 246 < u((bf+-58)&255) {
		goto ak
	}
	bg = 49
	*B(p.Add(a, v(u(l1))+6)) = b(bg)
ak:
	goto ad
ah:
	bD = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(bD)
	goto a
p:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(by)), 1, 1))))
	if bz != 70 {
		goto al
	}
	bA = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bA)
am:
	goto a
ai:
	bw = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((bw+-58)&255) {
		goto an
	}
	bx = 48
	*B(p.Add(a, v(u(l1))+4)) = b(bx)
an:
	goto aj
al:
	bB = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((bB+-58)&255) {
		goto ao
	}
	bC = 48
	*B(p.Add(a, v(u(l1))+1)) = b(bC)
ao:
	goto am
n:
	cj = *I(p.Add(a, v(u(l1))+12))
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(cj)), 7, 1))))
	if ck != 70 {
		goto ap
	}
	cl = 1
	*B(p.Add(a, v(u(l1))+9)) = b(cl)
aq:
	goto a
ae:
	L = Fn37831(m, l2, y, l5)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	bQ = *I(p.Add(a, v(u(l2))+88))
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	N = base.B2i32(u(bQ+-1) < 2) & bR
	if L == 0 {
		goto ar
	}
	if N == 0 {
		goto as
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(bS)), 4, 1))))
	if bT != 70 {
		goto at
	}
	bU = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bU)
g:
	if d == 0 {
		goto a
	}
	O = 1
	if n&(base.B2i32(c == 3)|(L^O)) != O {
		goto a
	}
	cc = *I(p.Add(a, v(u(l2))+152))
	if cc == 1 {
		goto a
	}
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if cd&1 != 0 {
		goto a
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	cf = *I(p.Add(a, v(u(l2))+104))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(ce+cf*20)), 4, 4)))
	ch = Fn29384(m, l5, cg)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	if ch == 0 {
		goto a
	}
	goto n
af:
	bI = i(*B(p.Add(a, u(l1))))
	if 245 < u((bI+-58)&255) {
		goto au
	}
	bJ = 48
	*B(p.Add(a, u(l1))) = b(bJ)
au:
	goto ag
ar:
	if N == 0 {
		goto av
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b2)), 3, 1))))
	if b3 != 70 {
		goto aw
	}
	b4 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(b4)
ax:
	goto g
as:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(bX)), 1, 1))))
	if bY != 70 {
		goto ay
	}
	bZ = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bZ)
az:
	goto g
at:
	bV = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((bV+-58)&255) {
		goto aA
	}
	bW = 48
	*B(p.Add(a, v(u(l1))+4)) = b(bW)
aA:
	goto g
ay:
	b0 = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((b0+-58)&255) {
		goto aB
	}
	b1 = 48
	*B(p.Add(a, v(u(l1))+1)) = b(b1)
aB:
	goto az
av:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 1))))
	if b8 != 70 {
		goto aC
	}
	b9 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(b9)
aD:
	goto g
aw:
	b5 = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((b5+-58)&255) {
		goto aE
	}
	b6 = 48
	*B(p.Add(a, v(u(l1))+3)) = b(b6)
aE:
	goto ax
aC:
	ca = i(*B(p.Add(a, u(l1))))
	if 245 < u((ca+-58)&255) {
		goto aF
	}
	cb = 48
	*B(p.Add(a, u(l1))) = b(cb)
aF:
	goto aD
ap:
	cm = i(*B(p.Add(a, v(u(l1))+7)))
	if 245 < u((cm+-58)&255) {
		goto aG
	}
	cn = 48
	*B(p.Add(a, v(u(l1))+7)) = b(cn)
aG:
	goto aq
}
func Fn38873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, r, P, Q, d, s, R, t, w, S, x, T, U, y, o, V i
	var e, W, j, X, Y, Z, aa, ab, ac, ad, ae, af, ag, f, z, ah i
	var A, ai, aj, ak, g, al, k, am, an, ao, ap, aq, ar, as, at, au i
	var av, h, C, l, D, aw, ax, ay, az, E, aA, aB, aC, aD, aE, aF i
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, F i
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, G, a9 i
	var ba, H, q, bb, bc, bd, J, be, bf, bg, bh, bi, bj, K, bk, bl i
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB i
	var bC, bD, n, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, L, bP i
	var bQ, bR, N, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 i
	var b5, b6, b7, b8, b9, ca, cb, O, cc, cd, ce, cf, cg, ch, ci, cj i
	var ck, cl, cm, cn i
	_, _, _ = W, al, bl
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if r != 0 {
		goto q
	}
	d = 1
r:
	*I(p.Add(a, v(u(l0))+20)) = l2 + 100
	s = -4
	if u(s) < u(c+s) {
		goto s
	}
	if c != 4 {
		goto d
	}
	R = *I(p.Add(a, v(u(l2))+16))
	if R != 0 {
		goto d
	}
	t = *I(p.Add(a, v(u(l0))+8))
	w = *I(p.Add(a, v(u(l0))+12))
	if t != w {
		goto t
	}
	x = 1
u:
	if x == 0 {
		goto d
	}
	Fn38887(m, l0, l1, l2, l3, l4, l5, l6, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 152, 4)))
	if U != 2 {
		goto d
	}
	*I(p.Add(a, u(l0))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = 3
	return
q:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	d = base.B2i32(P != Q)
	goto r
d:
	return
s:
	y = l2 + 96
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = o
	V = *I(p.Add(a, u(l0)))
	switch V + -1 {
	case 0:
		goto v
	default:
		l = o
	case 2:
		goto w
	}
h:
	if c != 2 {
		goto x
	}
	D = l
y:
	aw = *I(p.Add(a, v(u(l0))+12))
	ax = *I(p.Add(a, v(u(l0))+8))
	Fn29346(m, l0, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if E == 70 {
		goto z
	}
	if E != 48 {
		goto A
	}
z:
	aA = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aA)
B:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 152, 4)))
	if aD != 1 {
		goto j
	}
	aE = Fn37794(m, l2, y, l5)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE == 0 {
		goto j
	}
	aG = *I(p.Add(a, v(u(l2))+88))
	if 1 < u(aG+-1) {
		goto k
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	if aH&1 == 0 {
		goto k
	}
	aI = *I(p.Add(a, v(u(l1))+12))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 1))))
	if aJ != 70 {
		goto C
	}
	aK = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aK)
c:
	a8 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(a8)
a:
	*I(p.Add(a, v(u(l0))+28)) = c
	*I(p.Add(a, v(u(l0))+24)) = l2
	goto d
t:
	S = Fn30137(m, t, w, l2+36)
	a = m.M
	x = S
	goto u
b:
	return
x:
	switch c + -1 {
	case 0, 2:
		goto D
	default:
		goto a
	}
w:
	switch c + -2 {
	case 0:
		goto E
	case 1:
		goto d
	default:
		C = 0
	}
F:
	*I(p.Add(a, u(l0))) = 0
	l = C
	goto h
v:
	e = *I(p.Add(a, v(u(l0))+4))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	j = 0
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if X != Y {
		f = j
		goto e
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if Z != aa {
		f = j
		goto e
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	if ab == ac {
		goto G
	}
	ad = Fn29699(m, l2+120)
	a = m.M
	if ad == 0 {
		f = j
		goto e
	}
	ae = *I(p.Add(a, v(u(e))+112))
	af = *I(p.Add(a, v(u(l2))+112))
	if ae+1 != af {
		f = j
		goto e
	}
G:
	ag = Fn30112(m, e, l2)
	a = m.M
	f = ag
e:
	if f != 0 {
		goto H
	}
	z = 0
	*I(p.Add(a, u(l0))) = z
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 6, 1))))
	if A == 70 {
		goto I
	}
	if A != 48 {
		goto J
	}
I:
	ai = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ai)
K:
	l = z
	goto h
H:
	if c != 2 {
		l = o
		goto h
	}
	*I(p.Add(a, u(l0))) = 0
	D = 1
	goto y
J:
	aj = i(*B(p.Add(a, v(u(l1))+6)))
	if 246 < u((aj+-58)&255) {
		goto L
	}
	ak = 49
	*B(p.Add(a, v(u(l1))+6)) = b(ak)
L:
	goto K
E:
	g = *I(p.Add(a, v(u(l0))+4))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	k = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if am != an {
		h = k
		goto f
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 108, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if ao != ap {
		h = k
		goto f
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	if aq == ar {
		goto M
	}
	as = Fn29699(m, l2+120)
	a = m.M
	if as == 0 {
		h = k
		goto f
	}
	at = *I(p.Add(a, v(u(g))+112))
	au = *I(p.Add(a, v(u(l2))+112))
	if at+1 != au {
		h = k
		goto f
	}
M:
	av = Fn30112(m, g, l2)
	a = m.M
	h = av
f:
	C = h
	goto F
A:
	aB = i(*B(p.Add(a, u(l1))))
	if 246 < u((aB+-58)&255) {
		goto N
	}
	aC = 49
	*B(p.Add(a, u(l1))) = b(aC)
N:
	goto B
j:
	if D|base.B2i32(ax != aw) != 0 {
		goto c
	}
	aS = *I(p.Add(a, v(u(l2))+152))
	if aS == 1 {
		goto c
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if aT&1 != 0 {
		goto c
	}
	aU = *I(p.Add(a, v(u(l1))+12))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 6, 1))))
	if F == 70 {
		goto O
	}
	if F != 48 {
		goto P
	}
O:
	aV = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aV)
Q:
	if d == 0 {
		goto c
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	aZ = *I(p.Add(a, v(u(l2))+104))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aY+aZ*20)), 4, 4)))
	a1 = Fn29337(m, l5, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if a1 == 0 {
		goto c
	}
	a3 = *I(p.Add(a, v(u(l1))+12))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 7, 1))))
	if a4 != 70 {
		goto R
	}
	a5 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(a5)
S:
	goto c
k:
	aN = *I(p.Add(a, v(u(l1))+12))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 1, 1))))
	if aO != 70 {
		goto T
	}
	aP = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aP)
U:
	goto c
C:
	aL = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((aL+-58)&255) {
		goto V
	}
	aM = 48
	*B(p.Add(a, v(u(l1))+4)) = b(aM)
V:
	goto c
T:
	aQ = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((aQ+-58)&255) {
		goto W
	}
	aR = 48
	*B(p.Add(a, v(u(l1))+1)) = b(aR)
W:
	goto U
P:
	aW = i(*B(p.Add(a, v(u(l1))+6)))
	if 246 < u((aW+-58)&255) {
		goto X
	}
	aX = 49
	*B(p.Add(a, v(u(l1))+6)) = b(aX)
X:
	goto Q
R:
	a6 = i(*B(p.Add(a, v(u(l1))+7)))
	if 245 < u((a6+-58)&255) {
		goto Y
	}
	a7 = 48
	*B(p.Add(a, v(u(l1))+7)) = b(a7)
Y:
	goto S
D:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 156, 1))))
	a9 = *I(p.Add(a, v(u(l0))+8))
	ba = *I(p.Add(a, v(u(l0))+12))
	if a9 != ba {
		goto Z
	}
	H = *I(p.Add(a, u(l0)))
	if H == 0 {
		goto aa
	}
	if G&1 != 0 {
		goto l
	}
aa:
	if H != 0 {
		goto m
	}
	q = 1
	bb = *I(p.Add(a, v(u(l2))+152))
	if bb == q {
		n = q
		goto i
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if bc&1 != 0 {
		n = q
		goto i
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(bd)), 6, 1))))
	if J == 70 {
		goto ab
	}
	if J != 48 {
		goto ac
	}
ab:
	be = 1
	*B(p.Add(a, v(u(l1))+9)) = b(be)
ad:
	n = 1
i:
	bE = *I(p.Add(a, v(u(l2))+16))
	if bE != 2 {
		goto ae
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 1))))
	if bG != 70 {
		goto af
	}
	bH = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bH)
ag:
	if d == 0 {
		goto a
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	bL = *I(p.Add(a, v(u(l2))+104))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bK+bL*20)), 4, 4)))
	bN = Fn29337(m, l5, bM)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	if bN != 0 {
		goto n
	}
	goto a
l:
	bh = *I(p.Add(a, v(u(l2))+96))
	bi = *I(p.Add(a, v(u(l0))+8))
	bj = *I(p.Add(a, v(u(l0))+12))
	K = Fn30139(m, bi, bj, l2+36)
	a = m.M
	bk = *I(p.Add(a, v(u(l0))+12))
	if K == bk {
		goto o
	}
	bl = Fn30140(m, l0+8, K)
	a = m.M
	bm = *I(p.Add(a, v(u(l0))+8))
	bn = *I(p.Add(a, v(u(l0))+12))
	if bm != bn {
		goto o
	}
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = bh
o:
	bo = *I(p.Add(a, v(u(l2))+152))
	if bo != 2 {
		goto ah
	}
	if c != 3 {
		goto a
	}
	bp = Fn29336(m, l5, l2)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	if bp == 0 {
		goto a
	}
	br = *I(p.Add(a, v(u(l2))+88))
	if 1 < u(br+-1) {
		goto p
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	if bs&1 == 0 {
		goto p
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(bt)), 4, 1))))
	if bu != 70 {
		goto ai
	}
	bv = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bv)
aj:
	goto a
m:
	n = 0
	goto i
Z:
	if G&1 != 0 {
		goto l
	}
	goto m
ac:
	bf = i(*B(p.Add(a, v(u(l1))+6)))
	if 246 < u((bf+-58)&255) {
		goto ak
	}
	bg = 49
	*B(p.Add(a, v(u(l1))+6)) = b(bg)
ak:
	goto ad
ah:
	bD = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(bD)
	goto a
p:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(by)), 1, 1))))
	if bz != 70 {
		goto al
	}
	bA = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bA)
am:
	goto a
ai:
	bw = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((bw+-58)&255) {
		goto an
	}
	bx = 48
	*B(p.Add(a, v(u(l1))+4)) = b(bx)
an:
	goto aj
al:
	bB = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((bB+-58)&255) {
		goto ao
	}
	bC = 48
	*B(p.Add(a, v(u(l1))+1)) = b(bC)
ao:
	goto am
n:
	cj = *I(p.Add(a, v(u(l1))+12))
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(cj)), 7, 1))))
	if ck != 70 {
		goto ap
	}
	cl = 1
	*B(p.Add(a, v(u(l1))+9)) = b(cl)
aq:
	goto a
ae:
	L = Fn37794(m, l2, y, l5)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	bQ = *I(p.Add(a, v(u(l2))+88))
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	N = base.B2i32(u(bQ+-1) < 2) & bR
	if L == 0 {
		goto ar
	}
	if N == 0 {
		goto as
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(bS)), 4, 1))))
	if bT != 70 {
		goto at
	}
	bU = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bU)
g:
	if d == 0 {
		goto a
	}
	O = 1
	if n&(base.B2i32(c == 3)|(L^O)) != O {
		goto a
	}
	cc = *I(p.Add(a, v(u(l2))+152))
	if cc == 1 {
		goto a
	}
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if cd&1 != 0 {
		goto a
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	cf = *I(p.Add(a, v(u(l2))+104))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(ce+cf*20)), 4, 4)))
	ch = Fn29337(m, l5, cg)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	if ch == 0 {
		goto a
	}
	goto n
af:
	bI = i(*B(p.Add(a, u(l1))))
	if 245 < u((bI+-58)&255) {
		goto au
	}
	bJ = 48
	*B(p.Add(a, u(l1))) = b(bJ)
au:
	goto ag
ar:
	if N == 0 {
		goto av
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b2)), 3, 1))))
	if b3 != 70 {
		goto aw
	}
	b4 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(b4)
ax:
	goto g
as:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(bX)), 1, 1))))
	if bY != 70 {
		goto ay
	}
	bZ = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bZ)
az:
	goto g
at:
	bV = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((bV+-58)&255) {
		goto aA
	}
	bW = 48
	*B(p.Add(a, v(u(l1))+4)) = b(bW)
aA:
	goto g
ay:
	b0 = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((b0+-58)&255) {
		goto aB
	}
	b1 = 48
	*B(p.Add(a, v(u(l1))+1)) = b(b1)
aB:
	goto az
av:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 1))))
	if b8 != 70 {
		goto aC
	}
	b9 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(b9)
aD:
	goto g
aw:
	b5 = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((b5+-58)&255) {
		goto aE
	}
	b6 = 48
	*B(p.Add(a, v(u(l1))+3)) = b(b6)
aE:
	goto ax
aC:
	ca = i(*B(p.Add(a, u(l1))))
	if 245 < u((ca+-58)&255) {
		goto aF
	}
	cb = 48
	*B(p.Add(a, u(l1))) = b(cb)
aF:
	goto aD
ap:
	cm = i(*B(p.Add(a, v(u(l1))+7)))
	if 245 < u((cm+-58)&255) {
		goto aG
	}
	cn = 48
	*B(p.Add(a, v(u(l1))+7)) = b(cn)
aG:
	goto aq
}
func Fn40089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cP, c, bZ, bj, cQ, b0, bk, cR, bl, cS, bm, cT, cU, af, bn, cV i
	var V, ag, b1, cW, ah, bo, cX, cY, ai, bp, cZ, aD, c0, aj, bq, c1 i
	var c2, ak, br, c3, c4, al, bs, c5, c6, b2, bt, c7, aE, c8, am, bu i
	var c9, da, an, bv, db, dc, ao, bw, dd, de, ap, bx, df, dg, aq, by i
	var dh, di, ar, bz, dj, bA, b3, b4, aF, as, aG, bB, bC, b5, b6, aH i
	var at, aI, bD, dk, bE, dl, dm, au, bF, dn, do, av, bG, dp, dq, aw i
	var bH, dr, W, ax, b7 i
	var ay, b8, aJ, aK, b9, bI, ca, bJ, cb j
	var ds, cc, bK, dt, aL, bL, cd, h, ce, du, dv, X, dw, dx, dy, dz d
	var aM, L, N, x, bM, y, cf, cg, dA, dB, ch, ci, bN, bO, e, dC d
	var aN, aO, dD, dE, dF, dG, F, dH, aP, aQ, dI, dJ, dK, dL, O, b d
	var cj, z, ck, o, cl, cm, cn, k, bP, aR, co, cp, A, dM, aS, aT d
	var dN, dO, dP, dQ, Y, cq, bQ, cr, cs, ct, dR, aU, aV, dS, dT, dU d
	var dV, P, cu, dW, aW, aX, dX, dY, dZ, d0, G, cv, d1, bR, cw, l d
	var d2, cx, B, cy, q, cz, cA, cB, n, bS, aY, cC, cD, Q, f, d3 d
	var aZ, a0, d4, d5, d6, d7, R, cE, r, d8, a1, a2, d9, ea, eb, ec d
	var Z, ed, a3, a4, ee, ef, eg, eh, aa, cF, ei, a5, a6, ej, ek, el d
	var em, S, g, en, a7, a8, eo, ep, eq, er, H, es, a9, ba, et, eu d
	var ev, ew, I, cG, az, ex, ey, ez, aA, eA, bT, s, bb, eB, cH, bU d
	var K, aB, eC, eD, eE, aC, eF, bV, t, ae, eG, bc, bd, eH, eI, eJ d
	var eK, ab, eL, w, eM, be, bf, eN, eO, eP, eQ, ac, eR, bg, bh, eS d
	var eT, eU, eV, ad, cI, T, U, C, bW, E, cJ, cK, eW, eX, cL, cM d
	var bX, bi, cN, bY, cO d
	cP = m.G0
	c = cP - 48
	m.G0 = c
	ay = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = ay
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = ay
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = ay
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = ay
	ds = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	cc = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = ay
	bK = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	dt = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
	*J(p.Add(a, v(u(c))+32)) = 4609753056924675352
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*D(p.Add(a, v(u(c))+24)) = cc
	bL = base.F64_div(base.F64_sub(bK, dt), bK)
	if base.F64_gt(aL, d(1.5707963267948966)) == 0 {
		goto G
	}
	cd = d(3.141592653589793)
H:
	*D(p.Add(a, v(u(c))+24)) = base.F64_neg(cc)
	bj = 1
	h = base.F64_sub(cd, aL)
I:
	ce = base.F64_sub(d(1), bL)
	cQ = m.G0
	b0 = 16
	bk = cQ - b0
	m.G0 = bk
	cR = Fn29441(m, c+24, c+32, bk+15)
	a = m.M
	m.G0 = bk + b0
	if cR == 0 {
		goto J
	}
	du = *D(p.Add(a, v(u(c))+24))
	e = du
y:
	cW = m.G0
	ah = cW - 16
	m.G0 = ah
	bo = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(bo) {
		goto K
	}
	if u(bo) < 1044816030 {
		F = d(1)
		goto c
	}
	dC = Fn11982(m, e, d(0))
	a = m.M
	F = dC
c:
	m.G0 = ah + 16
	cY = m.G0
	ai = cY - 16
	m.G0 = ai
	bp = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(bp) {
		goto L
	}
	if u(bp) < 1045430272 {
		O = h
		goto d
	}
	dH = Fn11985(m, h, d(0), 0)
	a = m.M
	O = dH
d:
	m.G0 = ai + 16
	b = base.F64_mul(F, O)
	*D(p.Add(a, v(u(c))+16)) = b
	aJ = base.I64_reinterpret_f64(b)
	aD = base.I32_wrap_i64(j(v(aJ)>>32)) & 2147483647
	if u(aD) < 1072693248 {
		goto M
	}
	if aD+-1072693248|base.I32_wrap_i64(aJ) != 0 {
		goto N
	}
	if -1 < aJ {
		goto O
	}
	cj = d(3.141592653589793)
P:
	A = cj
s:
	c0 = m.G0
	aj = c0 - 16
	m.G0 = aj
	bq = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(A))>>32)) & 2147483647
	if 1072243195 < u(bq) {
		goto Q
	}
	if u(bq) < 1045430272 {
		Y = A
		goto e
	}
	dM = Fn11985(m, A, d(0), 0)
	a = m.M
	Y = dM
e:
	m.G0 = aj + 16
	*D(p.Add(a, v(u(c))+8)) = Y
	cq = d(1)
	bQ = base.F64_mul(base.F64_mul(bL, base.F64_sub(cq, base.F64_mul(b, b))), d(0.25))
	cr = base.F64_mul(bL, b)
	cs = base.F64_sub(base.F64_sub(cq, base.F64_add(bQ, bQ)), base.F64_mul(cr, b))
	ct = base.F64_div(bQ, cs)
	c2 = m.G0
	ak = c2 - 16
	m.G0 = ak
	br = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(br) {
		goto R
	}
	if u(br) < 1044816030 {
		P = d(1)
		goto f
	}
	dR = Fn11982(m, h, d(0))
	a = m.M
	P = dR
f:
	m.G0 = ak + 16
	cu = base.F64_mul(F, P)
	c4 = m.G0
	al = c4 - 16
	m.G0 = al
	bs = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(bs) {
		goto S
	}
	if u(bs) < 1045430272 {
		G = e
		goto g
	}
	dW = Fn11985(m, e, d(0), 0)
	a = m.M
	G = dW
g:
	m.G0 = al + 16
	c6 = m.G0
	b2 = 16
	bt = c6 - b2
	m.G0 = bt
	c7 = Fn29441(m, c+8, c+40, bt+15)
	a = m.M
	m.G0 = bt + b2
	if c7 != 0 {
		l = d(1)
		goto u
	}
	cv = d(1)
	d1 = *D(p.Add(a, v(u(c))+8))
	bR = base.F64_div(G, d1)
	if base.F64_gt(bR, cv) != 0 {
		l = cv
		goto u
	}
	cw = d(-1)
	if base.F64_lt(bR, cw) != 0 {
		l = cw
		goto u
	}
	l = bR
u:
	d2 = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aK = base.I64_reinterpret_f64(l)
	aE = base.I32_wrap_i64(j(v(aK)>>32)) & 2147483647
	if u(aE) < 1072693248 {
		goto T
	}
	if aE+-1072693248|base.I32_wrap_i64(aK) != 0 {
		goto U
	}
	if -1 < aK {
		goto V
	}
	cx = d(3.141592653589793)
W:
	Q = cx
t:
	f = base.F64_div(d2, base.F64_mul(bK, cs))
	c8 = m.G0
	am = c8 - 16
	m.G0 = am
	bu = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(bu) {
		goto X
	}
	if u(bu) < 1045430272 {
		R = f
		goto h
	}
	d3 = Fn11985(m, f, d(0), 0)
	a = m.M
	R = d3
h:
	m.G0 = am + 16
	cE = base.F64_sub(Q, f)
	r = base.F64_add(cE, cE)
	da = m.G0
	an = da - 16
	m.G0 = an
	bv = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(bv) {
		goto Y
	}
	if u(bv) < 1045430272 {
		Z = r
		goto i
	}
	d8 = Fn11985(m, r, d(0), 0)
	a = m.M
	Z = d8
i:
	m.G0 = an + 16
	dc = m.G0
	ao = dc - 16
	m.G0 = ao
	bw = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(bw) {
		goto Z
	}
	if u(bw) < 1044816030 {
		aa = d(1)
		goto j
	}
	ed = Fn11982(m, f, d(0))
	a = m.M
	aa = ed
j:
	m.G0 = ao + 16
	cF = base.F64_add(ct, ct)
	de = m.G0
	ap = de - 16
	m.G0 = ap
	bx = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(bx) {
		goto aa
	}
	if u(bx) < 1044816030 {
		S = d(1)
		goto k
	}
	ei = Fn11982(m, r, d(0))
	a = m.M
	S = ei
k:
	m.G0 = ap + 16
	g = base.F64_sub(f, base.F64_mul(R, base.F64_mul(base.F64_sub(d(1), base.F64_mul(cF, S)), base.F64_mul(cF, base.F64_sub(base.F64_mul(S, aa), base.F64_mul(Z, R))))))
	dg = m.G0
	aq = dg - 16
	m.G0 = aq
	by = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(by) {
		goto ab
	}
	if u(by) < 1045430272 {
		H = g
		goto l
	}
	en = Fn11985(m, g, d(0), 0)
	a = m.M
	H = en
l:
	m.G0 = aq + 16
	di = m.G0
	ar = di - 16
	m.G0 = ar
	bz = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(bz) {
		goto ac
	}
	if u(bz) < 1044816030 {
		I = d(1)
		goto m
	}
	es = Fn11982(m, g, d(0))
	a = m.M
	I = es
m:
	m.G0 = ar + 16
	cG = base.F64_mul(G, H)
	az = base.F64_sub(base.F64_mul(cu, I), cG)
	if base.F64_eq(az, az)&base.F64_eq(b, b) != 0 {
		goto ad
	}
	s = base.F64_add(b, az)
a:
	*D(p.Add(a, v(u(l0))+16)) = s
	bB = l0 + 16
	if bj == 0 {
		goto ae
	}
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 8)))
	if base.F64_ne(bb, d(0)) != 0 {
		goto af
	}
	eB = *D(p.Add(a, u(l4)))
	if base.F64_ge(eB, d(0)) != 0 {
		goto ag
	}
	cH = d(-3.141592653589793)
ah:
	bU = cH
z:
	*D(p.Add(a, u(bB))) = bU
ae:
	K = base.F64_mul(O, H)
	aB = base.F64_sub(base.F64_mul(F, I), base.F64_mul(cG, P))
	if base.F64_eq(aB, aB)&base.F64_eq(K, K) != 0 {
		goto ai
	}
	t = base.F64_add(K, aB)
b:
	*D(p.Add(a, u(l0))) = base.F64_add(ds, base.F64_sub(t, base.F64_mul(cr, g)))
	bD = 16
	dk = m.G0
	bE = dk - bD
	m.G0 = bE
	dl = Fn29441(m, c+bD, c+40, bE+15)
	a = m.M
	m.G0 = bE + bD
	if dl != 0 {
		goto aj
	}
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 8)))
	dm = m.G0
	au = dm - 16
	m.G0 = au
	bF = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(ae))>>32)) & 2147483647
	if 1072243195 < u(bF) {
		goto ak
	}
	if u(bF) < 1045430272 {
		ab = ae
		goto n
	}
	eG = Fn11985(m, ae, d(0), 0)
	a = m.M
	ab = eG
n:
	m.G0 = au + 16
	eL = *D(p.Add(a, v(u(c))+16))
	cI = base.F64_div(base.F64_mul(base.F64_add(base.F64_mul(G, I), base.F64_mul(cu, H)), ab), eL)
al:
	T = base.F64_div(cI, ce)
	cb = base.I64_reinterpret_f64(T)
	W = base.I32_wrap_i64(j(v(cb)>>32)) & 2147483647
	if u(W) < 1141899264 {
		goto am
	}
	if base.F64_ne(T, T) != 0 {
		bX = T
		goto v
	}
	bi = base.F64_copysign(d(1.5707963267948966), T)
A:
	if bj != 0 {
		goto an
	}
	cN = bi
ao:
	*D(p.Add(a, v(u(l0))+8)) = cN
	bY = *D(p.Add(a, u(l0)))
	if base.F64_gt(bY, d(3.141592653589793)) == 0 {
		goto ap
	}
	cO = d(-6.283185307179586)
aq:
	*D(p.Add(a, u(l0))) = base.F64_add(bY, cO)
ar:
	m.G0 = c + 48
	return
G:
	bZ = 0
	if base.F64_lt(aL, d(-1.5707963267948966)) == bZ {
		bj = bZ
		h = aL
		goto I
	}
	cd = d(-3.141592653589793)
	goto H
J:
	dv = *D(p.Add(a, v(u(c))+32))
	*D(p.Add(a, v(u(c))+16)) = base.F64_neg(dv)
	bl = 16
	cS = m.G0
	bm = cS - bl
	m.G0 = bm
	cT = Fn29441(m, c+24, c+bl, bm+15)
	a = m.M
	m.G0 = bm + bl
	X = *D(p.Add(a, v(u(c))+24))
	if cT != 0 {
		e = X
		goto y
	}
	cU = m.G0
	af = cU - 16
	m.G0 = af
	bn = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(X))>>32)) & 2147483647
	if 1072243195 < u(bn) {
		goto as
	}
	if u(bn) < 1044381696 {
		aM = X
		goto w
	}
	dw = Fn11988(m, X, d(0), 0)
	a = m.M
	aM = dw
w:
	m.G0 = af + 16
	L = base.F64_mul(ce, aM)
	b8 = base.I64_reinterpret_f64(L)
	V = base.I32_wrap_i64(j(v(b8)>>32)) & 2147483647
	if u(V) < 1141899264 {
		goto at
	}
	if base.F64_ne(L, L) != 0 {
		bN = L
		goto x
	}
	bO = base.F64_copysign(d(1.5707963267948966), L)
B:
	e = bO
	goto y
as:
	if !(u(bn) < 2146435072) {
		aM = base.F64_sub(X, X)
		goto w
	}
	cV = Fn11984(m, X, af)
	a = m.M
	dx = *D(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	dy = *D(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 8)))
	dz = Fn11988(m, dx, dy, cV&1)
	a = m.M
	aM = dz
	goto w
x:
	bO = bN
	goto B
at:
	if 1071382527 < u(V) {
		goto au
	}
	if 1044381696 <= u(V) {
		x = L
		ag = -1
		goto q
	}
	bN = L
	goto x
q:
	bM = base.F64_mul(x, x)
	y = base.F64_mul(bM, bM)
	cf = base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	cg = base.F64_mul(bM, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(V) {
		goto av
	}
	bO = base.F64_sub(x, base.F64_mul(x, base.F64_add(cf, cg)))
	goto B
au:
	N = base.F64_abs(L)
	if 1072889855 < u(V) {
		goto aw
	}
	if 1072037887 < u(V) {
		goto ax
	}
	x = base.F64_div(base.F64_add(base.F64_add(N, N), d(-1)), base.F64_add(N, d(2)))
	ag = 0
	goto q
aw:
	if 1073971199 < u(V) {
		goto ay
	}
	x = base.F64_div(base.F64_add(N, d(-1.5)), base.F64_add(base.F64_mul(N, d(1.5)), d(1)))
	ag = 2
	goto q
ax:
	x = base.F64_div(base.F64_add(N, d(-1)), base.F64_add(N, d(1)))
	ag = 1
	goto q
ay:
	x = base.F64_div(d(-1), N)
	ag = 3
	goto q
av:
	b1 = ag << 3
	dA = *D(p.Add(a, base.MemoryEA(m, v(u(b1)), 9826080, 8)))
	dB = *D(p.Add(a, base.MemoryEA(m, v(u(b1)), 9826112, 8)))
	ch = base.F64_sub(dA, base.F64_sub(base.F64_sub(base.F64_mul(x, base.F64_add(cf, cg)), dB), x))
	if b8 < 0 {
		goto az
	}
	ci = ch
aA:
	bN = ci
	goto x
az:
	ci = base.F64_neg(ch)
	goto aA
K:
	if !(u(bo) < 2146435072) {
		F = base.F64_sub(e, e)
		goto c
	}
	cX = Fn11984(m, e, ah)
	a = m.M
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 8)))
	aO = *D(p.Add(a, u(ah)))
	switch cX & 3 {
	default:
	case 1:
		goto aB
	case 2:
		goto aC
	case 3:
		goto aD
	}
	dD = Fn11982(m, aO, aN)
	a = m.M
	F = dD
	goto c
aD:
	dG = Fn11985(m, aO, aN, 1)
	a = m.M
	F = dG
	goto c
aC:
	dF = Fn11982(m, aO, aN)
	a = m.M
	F = base.F64_neg(dF)
	goto c
aB:
	dE = Fn11985(m, aO, aN, 1)
	a = m.M
	F = base.F64_neg(dE)
	goto c
L:
	if !(u(bp) < 2146435072) {
		O = base.F64_sub(h, h)
		goto d
	}
	cZ = Fn11984(m, h, ai)
	a = m.M
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 8)))
	aQ = *D(p.Add(a, u(ai)))
	switch cZ & 3 {
	default:
	case 1:
		goto aE
	case 2:
		goto aF
	case 3:
		goto aG
	}
	dI = Fn11985(m, aQ, aP, 1)
	a = m.M
	O = dI
	goto d
aG:
	dL = Fn11982(m, aQ, aP)
	a = m.M
	O = base.F64_neg(dL)
	goto d
aF:
	dK = Fn11985(m, aQ, aP, 1)
	a = m.M
	O = base.F64_neg(dK)
	goto d
aE:
	dJ = Fn11982(m, aQ, aP)
	a = m.M
	O = dJ
	goto d
M:
	if 1071644671 < u(aD) {
		goto aH
	}
	if u(aD) < 1012924417 {
		cp = d(1.5707963267948966)
		goto C
	}
	z = base.F64_mul(b, b)
	A = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(b, base.F64_div(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), b), d(1.5707963267948966))
	goto s
N:
	A = base.F64_div(d(0), base.F64_sub(b, b))
	goto s
O:
	cj = d(0)
	goto P
C:
	A = cp
	goto s
aH:
	if !(-1 < aJ) {
		ck = d(1)
		o = base.F64_mul(base.F64_add(b, ck), d(0.5))
		cl = base.F64_sqrt(o)
		cm = base.F64_sub(d(1.5707963267948966), base.F64_add(cl, base.F64_add(base.F64_mul(cl, base.F64_div(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), ck))), d(-6.123233995736766e-17))))
		A = base.F64_add(cm, cm)
		goto s
	}
	cn = d(1)
	k = base.F64_mul(base.F64_sub(cn, b), d(0.5))
	bP = base.F64_sqrt(k)
	aR = base.F64_reinterpret_i64(base.I64_reinterpret_f64(bP) & -4294967296)
	co = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), cn)), bP), base.F64_div(base.F64_sub(k, base.F64_mul(aR, aR)), base.F64_add(bP, aR))), aR)
	cp = base.F64_add(co, co)
	goto C
Q:
	if !(u(bq) < 2146435072) {
		Y = base.F64_sub(A, A)
		goto e
	}
	c1 = Fn11984(m, A, aj)
	a = m.M
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 8)))
	aT = *D(p.Add(a, u(aj)))
	switch c1 & 3 {
	default:
	case 1:
		goto aI
	case 2:
		goto aJ
	case 3:
		goto aK
	}
	dN = Fn11985(m, aT, aS, 1)
	a = m.M
	Y = dN
	goto e
aK:
	dQ = Fn11982(m, aT, aS)
	a = m.M
	Y = base.F64_neg(dQ)
	goto e
aJ:
	dP = Fn11985(m, aT, aS, 1)
	a = m.M
	Y = base.F64_neg(dP)
	goto e
aI:
	dO = Fn11982(m, aT, aS)
	a = m.M
	Y = dO
	goto e
R:
	if !(u(br) < 2146435072) {
		P = base.F64_sub(h, h)
		goto f
	}
	c3 = Fn11984(m, h, ak)
	a = m.M
	aU = *D(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 8)))
	aV = *D(p.Add(a, u(ak)))
	switch c3 & 3 {
	default:
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	}
	dS = Fn11982(m, aV, aU)
	a = m.M
	P = dS
	goto f
aN:
	dV = Fn11985(m, aV, aU, 1)
	a = m.M
	P = dV
	goto f
aM:
	dU = Fn11982(m, aV, aU)
	a = m.M
	P = base.F64_neg(dU)
	goto f
aL:
	dT = Fn11985(m, aV, aU, 1)
	a = m.M
	P = base.F64_neg(dT)
	goto f
S:
	if !(u(bs) < 2146435072) {
		G = base.F64_sub(e, e)
		goto g
	}
	c5 = Fn11984(m, e, al)
	a = m.M
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 8)))
	aX = *D(p.Add(a, u(al)))
	switch c5 & 3 {
	default:
	case 1:
		goto aO
	case 2:
		goto aP
	case 3:
		goto aQ
	}
	dX = Fn11985(m, aX, aW, 1)
	a = m.M
	G = dX
	goto g
aQ:
	d0 = Fn11982(m, aX, aW)
	a = m.M
	G = base.F64_neg(d0)
	goto g
aP:
	dZ = Fn11985(m, aX, aW, 1)
	a = m.M
	G = base.F64_neg(dZ)
	goto g
aO:
	dY = Fn11982(m, aX, aW)
	a = m.M
	G = dY
	goto g
T:
	if 1071644671 < u(aE) {
		goto aR
	}
	if u(aE) < 1012924417 {
		cD = d(1.5707963267948966)
		goto D
	}
	B = base.F64_mul(l, l)
	Q = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(l, base.F64_div(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), l), d(1.5707963267948966))
	goto t
U:
	Q = base.F64_div(d(0), base.F64_sub(l, l))
	goto t
V:
	cx = d(0)
	goto W
D:
	Q = cD
	goto t
aR:
	if !(-1 < aK) {
		cy = d(1)
		q = base.F64_mul(base.F64_add(l, cy), d(0.5))
		cz = base.F64_sqrt(q)
		cA = base.F64_sub(d(1.5707963267948966), base.F64_add(cz, base.F64_add(base.F64_mul(cz, base.F64_div(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), cy))), d(-6.123233995736766e-17))))
		Q = base.F64_add(cA, cA)
		goto t
	}
	cB = d(1)
	n = base.F64_mul(base.F64_sub(cB, l), d(0.5))
	bS = base.F64_sqrt(n)
	aY = base.F64_reinterpret_i64(base.I64_reinterpret_f64(bS) & -4294967296)
	cC = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), cB)), bS), base.F64_div(base.F64_sub(n, base.F64_mul(aY, aY)), base.F64_add(bS, aY))), aY)
	cD = base.F64_add(cC, cC)
	goto D
X:
	if !(u(bu) < 2146435072) {
		R = base.F64_sub(f, f)
		goto h
	}
	c9 = Fn11984(m, f, am)
	a = m.M
	aZ = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 8)))
	a0 = *D(p.Add(a, u(am)))
	switch c9 & 3 {
	default:
	case 1:
		goto aS
	case 2:
		goto aT
	case 3:
		goto aU
	}
	d4 = Fn11985(m, a0, aZ, 1)
	a = m.M
	R = d4
	goto h
aU:
	d7 = Fn11982(m, a0, aZ)
	a = m.M
	R = base.F64_neg(d7)
	goto h
aT:
	d6 = Fn11985(m, a0, aZ, 1)
	a = m.M
	R = base.F64_neg(d6)
	goto h
aS:
	d5 = Fn11982(m, a0, aZ)
	a = m.M
	R = d5
	goto h
Y:
	if !(u(bv) < 2146435072) {
		Z = base.F64_sub(r, r)
		goto i
	}
	db = Fn11984(m, r, an)
	a = m.M
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 8)))
	a2 = *D(p.Add(a, u(an)))
	switch db & 3 {
	default:
	case 1:
		goto aV
	case 2:
		goto aW
	case 3:
		goto aX
	}
	d9 = Fn11985(m, a2, a1, 1)
	a = m.M
	Z = d9
	goto i
aX:
	ec = Fn11982(m, a2, a1)
	a = m.M
	Z = base.F64_neg(ec)
	goto i
aW:
	eb = Fn11985(m, a2, a1, 1)
	a = m.M
	Z = base.F64_neg(eb)
	goto i
aV:
	ea = Fn11982(m, a2, a1)
	a = m.M
	Z = ea
	goto i
Z:
	if !(u(bw) < 2146435072) {
		aa = base.F64_sub(f, f)
		goto j
	}
	dd = Fn11984(m, f, ao)
	a = m.M
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 8)))
	a4 = *D(p.Add(a, u(ao)))
	switch dd & 3 {
	default:
	case 1:
		goto aY
	case 2:
		goto aZ
	case 3:
		goto a0
	}
	ee = Fn11982(m, a4, a3)
	a = m.M
	aa = ee
	goto j
a0:
	eh = Fn11985(m, a4, a3, 1)
	a = m.M
	aa = eh
	goto j
aZ:
	eg = Fn11982(m, a4, a3)
	a = m.M
	aa = base.F64_neg(eg)
	goto j
aY:
	ef = Fn11985(m, a4, a3, 1)
	a = m.M
	aa = base.F64_neg(ef)
	goto j
aa:
	if !(u(bx) < 2146435072) {
		S = base.F64_sub(r, r)
		goto k
	}
	df = Fn11984(m, r, ap)
	a = m.M
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 8)))
	a6 = *D(p.Add(a, u(ap)))
	switch df & 3 {
	default:
	case 1:
		goto a1
	case 2:
		goto a2
	case 3:
		goto a3
	}
	ej = Fn11982(m, a6, a5)
	a = m.M
	S = ej
	goto k
a3:
	em = Fn11985(m, a6, a5, 1)
	a = m.M
	S = em
	goto k
a2:
	el = Fn11982(m, a6, a5)
	a = m.M
	S = base.F64_neg(el)
	goto k
a1:
	ek = Fn11985(m, a6, a5, 1)
	a = m.M
	S = base.F64_neg(ek)
	goto k
ab:
	if !(u(by) < 2146435072) {
		H = base.F64_sub(g, g)
		goto l
	}
	dh = Fn11984(m, g, aq)
	a = m.M
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 8)))
	a8 = *D(p.Add(a, u(aq)))
	switch dh & 3 {
	default:
	case 1:
		goto a4
	case 2:
		goto a5
	case 3:
		goto a6
	}
	eo = Fn11985(m, a8, a7, 1)
	a = m.M
	H = eo
	goto l
a6:
	er = Fn11982(m, a8, a7)
	a = m.M
	H = base.F64_neg(er)
	goto l
a5:
	eq = Fn11985(m, a8, a7, 1)
	a = m.M
	H = base.F64_neg(eq)
	goto l
a4:
	ep = Fn11982(m, a8, a7)
	a = m.M
	H = ep
	goto l
ac:
	if !(u(bz) < 2146435072) {
		I = base.F64_sub(g, g)
		goto m
	}
	dj = Fn11984(m, g, ar)
	a = m.M
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 8)))
	ba = *D(p.Add(a, u(ar)))
	switch dj & 3 {
	default:
	case 1:
		goto a7
	case 2:
		goto a8
	case 3:
		goto a9
	}
	et = Fn11982(m, ba, a9)
	a = m.M
	I = et
	goto m
a9:
	ew = Fn11985(m, ba, a9, 1)
	a = m.M
	I = ew
	goto m
a8:
	ev = Fn11982(m, ba, a9)
	a = m.M
	I = base.F64_neg(ev)
	goto m
a7:
	eu = Fn11985(m, ba, a9, 1)
	a = m.M
	I = base.F64_neg(eu)
	goto m
ad:
	b9 = base.I64_reinterpret_f64(az)
	bA = base.I32_wrap_i64(j(v(b9) >> 32))
	b3 = base.I32_wrap_i64(b9)
	if bA+-1072693248|b3 == 0 {
		ex = Fn11980(m, b)
		a = m.M
		s = ex
		goto a
	}
	b4 = i(u(bA)>>30) & 2
	bI = base.I64_reinterpret_f64(b)
	aF = b4 | base.I32_wrap_i64(j(v(bI)>>63))
	as = base.I32_wrap_i64(j(v(bI)>>32)) & 2147483647
	if as|base.I32_wrap_i64(bI) != 0 {
		goto ba
	}
	switch aF {
	default:
		bT = b
	case 2:
		goto bb
	case 3:
		goto bc
	}
E:
	s = bT
	goto a
ba:
	aG = bA & 2147483647
	if aG|b3 != 0 {
		goto bd
	}
	s = base.F64_copysign(d(1.5707963267948966), b)
	goto a
bc:
	s = d(-3.141592653589793)
	goto a
bb:
	s = d(3.141592653589793)
	goto a
bd:
	if aG != 2146435072 {
		goto be
	}
	if as == 2146435072 {
		ey = *D(p.Add(a, base.MemoryEA(m, v(u(aF<<3)), 9826144, 8)))
		s = ey
		goto a
	}
	eA = *D(p.Add(a, base.MemoryEA(m, v(u(aF<<3)), 9826176, 8)))
	bT = eA
	goto E
be:
	if as == 2146435072 {
		goto bf
	}
	if u(as) <= u(aG+67108864) {
		goto bg
	}
bf:
	s = base.F64_copysign(d(1.5707963267948966), b)
	goto a
bg:
	if b4 == 0 {
		goto bh
	}
	if u(as+67108864) < u(aG) {
		aA = d(0)
		goto bi
	}
bh:
	ez = Fn11980(m, base.F64_abs(base.F64_div(b, az)))
	a = m.M
	aA = ez
bi:
	switch aF {
	default:
		bT = aA
		goto E
	case 1:
		goto bj
	case 2:
		goto bk
	case 3:
	}
	s = base.F64_add(base.F64_add(aA, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
bk:
	s = base.F64_sub(d(3.141592653589793), base.F64_add(aA, d(-1.2246467991473532e-16)))
	goto a
bj:
	s = base.F64_neg(aA)
	goto a
af:
	if base.F64_gt(bb, d(0)) == 0 {
		goto bl
	}
	bU = base.F64_sub(d(3.141592653589793), bb)
	goto z
ag:
	cH = d(3.141592653589793)
	goto ah
bl:
	bU = base.F64_sub(d(-3.141592653589793), bb)
	goto z
ai:
	ca = base.I64_reinterpret_f64(aB)
	bC = base.I32_wrap_i64(j(v(ca) >> 32))
	b5 = base.I32_wrap_i64(ca)
	if bC+-1072693248|b5 == 0 {
		eC = Fn11980(m, K)
		a = m.M
		t = eC
		goto b
	}
	b6 = i(u(bC)>>30) & 2
	bJ = base.I64_reinterpret_f64(K)
	aH = b6 | base.I32_wrap_i64(j(v(bJ)>>63))
	at = base.I32_wrap_i64(j(v(bJ)>>32)) & 2147483647
	if at|base.I32_wrap_i64(bJ) != 0 {
		goto bm
	}
	switch aH {
	default:
		bV = K
	case 2:
		goto bn
	case 3:
		goto bo
	}
F:
	t = bV
	goto b
bm:
	aI = bC & 2147483647
	if aI|b5 != 0 {
		goto bp
	}
	t = base.F64_copysign(d(1.5707963267948966), K)
	goto b
bo:
	t = d(-3.141592653589793)
	goto b
bn:
	t = d(3.141592653589793)
	goto b
bp:
	if aI != 2146435072 {
		goto bq
	}
	if at == 2146435072 {
		eD = *D(p.Add(a, base.MemoryEA(m, v(u(aH<<3)), 9826144, 8)))
		t = eD
		goto b
	}
	eF = *D(p.Add(a, base.MemoryEA(m, v(u(aH<<3)), 9826176, 8)))
	bV = eF
	goto F
bq:
	if at == 2146435072 {
		goto br
	}
	if u(at) <= u(aI+67108864) {
		goto bs
	}
br:
	t = base.F64_copysign(d(1.5707963267948966), K)
	goto b
bs:
	if b6 == 0 {
		goto bt
	}
	if u(at+67108864) < u(aI) {
		aC = d(0)
		goto bu
	}
bt:
	eE = Fn11980(m, base.F64_abs(base.F64_div(K, aB)))
	a = m.M
	aC = eE
bu:
	switch aH {
	default:
		bV = aC
		goto F
	case 1:
		goto bv
	case 2:
		goto bw
	case 3:
	}
	t = base.F64_add(base.F64_add(aC, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto b
bw:
	t = base.F64_sub(d(3.141592653589793), base.F64_add(aC, d(-1.2246467991473532e-16)))
	goto b
bv:
	t = base.F64_neg(aC)
	goto b
aj:
	w = base.F64_sub(base.F64_sub(base.F64_add(Q, Q), g), Q)
	do = m.G0
	av = do - 16
	m.G0 = av
	bG = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(w))>>32)) & 2147483647
	if 1072243195 < u(bG) {
		goto bx
	}
	if u(bG) < 1045430272 {
		ac = w
		goto o
	}
	eM = Fn11985(m, w, d(0), 0)
	a = m.M
	ac = eM
o:
	m.G0 = av + 16
	dq = m.G0
	aw = dq - 16
	m.G0 = aw
	bH = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(w))>>32)) & 2147483647
	if 1072243195 < u(bH) {
		goto by
	}
	if u(bH) < 1044816030 {
		ad = d(1)
		goto p
	}
	eR = Fn11982(m, w, d(0))
	a = m.M
	ad = eR
p:
	m.G0 = aw + 16
	cI = base.F64_div(ad, base.F64_abs(ac))
	goto al
ak:
	if !(u(bF) < 2146435072) {
		ab = base.F64_sub(ae, ae)
		goto n
	}
	dn = Fn11984(m, ae, au)
	a = m.M
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 8)))
	bd = *D(p.Add(a, u(au)))
	switch dn & 3 {
	default:
	case 1:
		goto bz
	case 2:
		goto bA
	case 3:
		goto bB
	}
	eH = Fn11985(m, bd, bc, 1)
	a = m.M
	ab = eH
	goto n
bB:
	eK = Fn11982(m, bd, bc)
	a = m.M
	ab = base.F64_neg(eK)
	goto n
bA:
	eJ = Fn11985(m, bd, bc, 1)
	a = m.M
	ab = base.F64_neg(eJ)
	goto n
bz:
	eI = Fn11982(m, bd, bc)
	a = m.M
	ab = eI
	goto n
bx:
	if !(u(bG) < 2146435072) {
		ac = base.F64_sub(w, w)
		goto o
	}
	dp = Fn11984(m, w, av)
	a = m.M
	be = *D(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 8)))
	bf = *D(p.Add(a, u(av)))
	switch dp & 3 {
	default:
	case 1:
		goto bC
	case 2:
		goto bD
	case 3:
		goto bE
	}
	eN = Fn11985(m, bf, be, 1)
	a = m.M
	ac = eN
	goto o
bE:
	eQ = Fn11982(m, bf, be)
	a = m.M
	ac = base.F64_neg(eQ)
	goto o
bD:
	eP = Fn11985(m, bf, be, 1)
	a = m.M
	ac = base.F64_neg(eP)
	goto o
bC:
	eO = Fn11982(m, bf, be)
	a = m.M
	ac = eO
	goto o
by:
	if !(u(bH) < 2146435072) {
		ad = base.F64_sub(w, w)
		goto p
	}
	dr = Fn11984(m, w, aw)
	a = m.M
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 8)))
	bh = *D(p.Add(a, u(aw)))
	switch dr & 3 {
	default:
	case 1:
		goto bF
	case 2:
		goto bG
	case 3:
		goto bH
	}
	eS = Fn11982(m, bh, bg)
	a = m.M
	ad = eS
	goto p
bH:
	eV = Fn11985(m, bh, bg, 1)
	a = m.M
	ad = eV
	goto p
bG:
	eU = Fn11982(m, bh, bg)
	a = m.M
	ad = base.F64_neg(eU)
	goto p
bF:
	eT = Fn11985(m, bh, bg, 1)
	a = m.M
	ad = base.F64_neg(eT)
	goto p
v:
	bi = bX
	goto A
am:
	if 1071382527 < u(W) {
		goto bI
	}
	if 1044381696 <= u(W) {
		C = T
		ax = -1
		goto r
	}
	bX = T
	goto v
r:
	bW = base.F64_mul(C, C)
	E = base.F64_mul(bW, bW)
	cJ = base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	cK = base.F64_mul(bW, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(W) {
		goto bJ
	}
	bi = base.F64_sub(C, base.F64_mul(C, base.F64_add(cJ, cK)))
	goto A
bI:
	U = base.F64_abs(T)
	if 1072889855 < u(W) {
		goto bK
	}
	if 1072037887 < u(W) {
		goto bL
	}
	C = base.F64_div(base.F64_add(base.F64_add(U, U), d(-1)), base.F64_add(U, d(2)))
	ax = 0
	goto r
bK:
	if 1073971199 < u(W) {
		goto bM
	}
	C = base.F64_div(base.F64_add(U, d(-1.5)), base.F64_add(base.F64_mul(U, d(1.5)), d(1)))
	ax = 2
	goto r
bL:
	C = base.F64_div(base.F64_add(U, d(-1)), base.F64_add(U, d(1)))
	ax = 1
	goto r
bM:
	C = base.F64_div(d(-1), U)
	ax = 3
	goto r
bJ:
	b7 = ax << 3
	eW = *D(p.Add(a, base.MemoryEA(m, v(u(b7)), 9826080, 8)))
	eX = *D(p.Add(a, base.MemoryEA(m, v(u(b7)), 9826112, 8)))
	cL = base.F64_sub(eW, base.F64_sub(base.F64_sub(base.F64_mul(C, base.F64_add(cJ, cK)), eX), C))
	if cb < 0 {
		goto bN
	}
	cM = cL
bO:
	bX = cM
	goto v
bN:
	cM = base.F64_neg(cL)
	goto bO
an:
	cN = base.F64_neg(bi)
	goto ao
ap:
	if base.F64_le(bY, d(-3.141592653589793)) == 0 {
		goto ar
	}
	cO = d(6.283185307179586)
	goto aq
}
func Fn41072(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aC, c, Q, e, f, aD, k, R, s, aE, E, t, S, aF, aG, aH i
	var aI, aJ, aK, aL, aM, aN, aO, aP, T, w, U, aQ, F, V, W, X i
	var aR, Y, Z, aa, ab, ac, x, y, G, ad, ae, aS, af, l, aT, K i
	var ag, o, z, aU, aV, aW, aX, L, ah, ai, aj, aY, ak, al, N, A i
	var am, an, aZ, ao, n, a0, O, ap, q, C, a1, r, a2, aq, g, a3 i
	var ar, a4, a5, as i
	var at, au, av, P, aw, a6, ax, ay, az, aA, a7, a8, a9, ba, bb, bc d
	var bd, be d
	var bf, bg, bh, bi, aB, bj, bk j
	_, _ = a3, a4
	aC = m.G0
	c = aC - 336
	m.G0 = c
	Q = 24
	e = l1 + Q
	f = l2 + Q
	aD = m.G0
	k = aD - 16
	m.G0 = k
	at = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = at
	au = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, u(k))) = av
	if base.F64_lt(base.F64_sub(au, at), d(6.283185307179586)) == 0 {
		goto b
	}
	P = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	aw = base.F64_sub(P, av)
	if base.F64_lt(aw, d(6.283185307179586)) == 0 {
		goto b
	}
	a6 = Fn29993(m, k+8, k)
	a = m.M
	ax = *D(p.Add(a, v(u(k))+8))
	ay = base.F64_add(a6, ax)
	if base.F64_gt(ay, au) == 0 {
		goto b
	}
	az = base.F64_add(aw, base.F64_add(ay, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(az, P)), d(3.141592653589793)) != 0 {
		goto e
	}
	aA = az
f:
	if base.F64_lt(aA, ax) != 0 {
		s = 1
		goto c
	}
b:
	R = 1
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_lt(a7, a8) != 0 {
		s = R
		goto c
	}
	a9 = *D(p.Add(a, v(u(e))+16))
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if base.F64_gt(a9, ba) != 0 {
		s = R
		goto c
	}
	s = 0
c:
	m.G0 = k + 16
	if s != 0 {
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	E = *I(p.Add(a, v(u(l0))+20))
	t = *I(p.Add(a, v(u(l0))+16))
	S = *I(p.Add(a, v(u(l0))+12))
	aF = *I(p.Add(a, v(u(l0))+8))
	aG = *I(p.Add(a, v(u(l0))+4))
	aH = *I(p.Add(a, u(l0)))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if aI != 1 {
		goto g
	}
	aJ = *I(p.Add(a, v(u(l1))+80))
	aK = *I(p.Add(a, v(u(l1))+84))
	if u(aJ+1) < u(aK) {
		goto a
	}
g:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if aL != 1 {
		goto h
	}
	aM = *I(p.Add(a, v(u(l2))+80))
	aN = *I(p.Add(a, v(u(l2))+84))
	if u(aM+1) < u(aN) {
		goto a
	}
h:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	aP = *I(p.Add(a, v(u(l1))+12))
	T = aO + aP*20
	w = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	U = *I(p.Add(a, v(u(l2))+16))
	if -1 < U {
		goto i
	}
	F = S + 4
j:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	W = *I(p.Add(a, v(u(l1))+72))
	X = 24
	aR = *I(p.Add(a, v(u(l1))+76))
	Y = aR * X
	Z = w + Y
	aa = *I(p.Add(a, u(l2)))
	ab = *I(p.Add(a, u(l1)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	x = *I(p.Add(a, v(u(F))+4))
	y = W * X
	G = W
k:
	if Y != y {
		goto l
	}
	K = Z
m:
	ag = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 1))) = b(ag)
	*I(p.Add(a, v(u(c))+328)) = V
	*I(p.Add(a, v(u(c))+324)) = w
	*I(p.Add(a, v(u(c))+320)) = K
	Fn30113(m, c+320, ag)
	a = m.M
	Fn30113(m, c+320, 1)
	a = m.M
	o = K
	z = G
n:
	if o == Z {
		goto a
	}
	aU = Fn32925(m, 0-ab, o, e, f, E)
	a = m.M
	if aU != 0 {
		goto a
	}
	aV = 0
	*B(p.Add(a, v(u(c))+288)) = b(aV)
	aW = 1
	*B(p.Add(a, v(u(c))+284)) = b(aW)
	*I(p.Add(a, v(u(c))+280)) = V
	*I(p.Add(a, v(u(c))+276)) = w
	aX = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+272)) = aX
	L = 24
	ah = o + L
	*I(p.Add(a, v(u(c))+268)) = ah
	*I(p.Add(a, v(u(c))+264)) = o
	*I(p.Add(a, v(u(c))+260)) = z
	*I(p.Add(a, v(u(c))+256)) = l1
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8))) = bf
	ai = t + 8
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = bg
	aj = *I(p.Add(a, v(u(l2))+72))
	aY = *I(p.Add(a, v(u(l2))+76))
	ak = aY * L
	al = x + ak
	N = aj
	A = aj * L
o:
	if ak != A {
		goto p
	}
	O = al
q:
	ap = 1
	*B(p.Add(a, v(u(c))+252)) = b(ap)
	*I(p.Add(a, v(u(c))+248)) = ac
	*I(p.Add(a, v(u(c))+244)) = x
	*I(p.Add(a, v(u(c))+240)) = O
	Fn30113(m, c+240, ap)
	a = m.M
	q = O
	C = N
r:
	Fn30113(m, c+240, 1)
	a = m.M
	if q == al {
		goto d
	}
	a1 = Fn32925(m, 0-aa, q, f, e, E)
	a = m.M
	if a1 != 0 {
		goto d
	}
	r = 0
	*B(p.Add(a, v(u(c))+208)) = b(r)
	*B(p.Add(a, v(u(c))+204)) = b(r)
	*I(p.Add(a, v(u(c))+200)) = ac
	*I(p.Add(a, v(u(c))+196)) = x
	a2 = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+192)) = a2
	aq = q + 24
	*I(p.Add(a, v(u(c))+188)) = aq
	*I(p.Add(a, v(u(c))+184)) = q
	*I(p.Add(a, v(u(c))+180)) = C
	*I(p.Add(a, v(u(c))+176)) = l2
	bh = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = bh
	bi = *J(p.Add(a, u(ai)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = bi
	g = c + 8
	aB = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = aB
	*J(p.Add(a, v(u(g))+8)) = aB
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 2))) = h(r)
	*I(p.Add(a, v(u(g))+32)) = -1
	*B(p.Add(a, v(u(g))+28)) = b(r)
	*I(p.Add(a, v(u(g))+24)) = r
	*I(p.Add(a, u(g))) = 10841392
	a3 = Fn32926(m, c+48)
	a = m.M
	ar = -1
	*I(p.Add(a, v(u(c))+68)) = ar
	*I(p.Add(a, v(u(c))+64)) = z
	*I(p.Add(a, v(u(c))+52)) = aH
	*I(p.Add(a, v(u(c))+132)) = ar
	*I(p.Add(a, v(u(c))+128)) = C
	*I(p.Add(a, v(u(c))+116)) = aF
	bj = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+56)) = bj
	bk = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+120)) = bk
	a4 = Fn41403(m, c+256, c+176, g, t, E, aE)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto s
	}
	q = aq
	C = C + 1
	goto r
a:
	m.G0 = c + 336
	return
e:
	aA = P
	goto f
i:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 28, 4)))
	F = aQ + U*24
	goto j
l:
	ad = w + y
	ae = ad + 24
	aS = m.G0
	af = 32
	l = aS - af
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = 10841392
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(ae)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = bb
	bc = *D(p.Add(a, v(u(ae))+8))
	*D(p.Add(a, v(u(l))+16)) = bc
	aT = Fn32948(m, ab, l+8, e, f)
	a = m.M
	m.G0 = l + af
	if aT == 0 {
		K = ad
		goto m
	}
	y = y + 24
	G = G + 1
	goto k
p:
	am = x + A
	an = am + 24
	aZ = m.G0
	ao = 32
	n = aZ - ao
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = 10841392
	bd = *D(p.Add(a, base.MemoryEA(m, v(u(an)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = bd
	be = *D(p.Add(a, v(u(an))+8))
	*D(p.Add(a, v(u(n))+16)) = be
	a0 = Fn32948(m, aa, n+8, f, e)
	a = m.M
	m.G0 = n + ao
	if a0 == 0 {
		O = am
		goto q
	}
	N = N + 1
	A = A + 24
	goto o
d:
	as = 1
	Fn30113(m, c+320, as)
	a = m.M
	o = ah
	z = z + as
	goto n
s:
	return
}
func Fn41091(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aC, c, Q, e, f, aD, k, R, s, aE, E, t, aF, aG, S, aH i
	var aI, aJ, aK, aL, aM, aN, aO, aP, T, w, U, aQ, F, V, W, X i
	var aR, Y, Z, aa, ab, ac, x, y, G, ad, ae, aS, af, l, aT, K i
	var ag, o, z, aU, aV, aW, aX, L, ah, ai, aj, aY, ak, al, A, N i
	var am, an, aZ, ao, n, a0, O, ap, q, C, a1, r, a2, aq, g, a3 i
	var ar, a4, a5, as i
	var at, au, av, P, aw, a6, ax, ay, az, aA, a7, a8, a9, ba, bb, bc d
	var bd, be d
	var bf, bg, bh, bi, aB, bj, bk j
	_, _ = a3, a4
	aC = m.G0
	c = aC - 336
	m.G0 = c
	Q = 24
	e = l1 + Q
	f = l2 + Q
	aD = m.G0
	k = aD - 16
	m.G0 = k
	at = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = at
	au = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, u(k))) = av
	if base.F64_lt(base.F64_sub(au, at), d(6.283185307179586)) == 0 {
		goto b
	}
	P = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	aw = base.F64_sub(P, av)
	if base.F64_lt(aw, d(6.283185307179586)) == 0 {
		goto b
	}
	a6 = Fn29993(m, k+8, k)
	a = m.M
	ax = *D(p.Add(a, v(u(k))+8))
	ay = base.F64_add(a6, ax)
	if base.F64_gt(ay, au) == 0 {
		goto b
	}
	az = base.F64_add(aw, base.F64_add(ay, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(az, P)), d(3.141592653589793)) != 0 {
		goto e
	}
	aA = az
f:
	if base.F64_lt(aA, ax) != 0 {
		s = 1
		goto c
	}
b:
	R = 1
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_lt(a7, a8) != 0 {
		s = R
		goto c
	}
	a9 = *D(p.Add(a, v(u(e))+16))
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
	if base.F64_gt(a9, ba) != 0 {
		s = R
		goto c
	}
	s = 0
c:
	m.G0 = k + 16
	if s != 0 {
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	E = *I(p.Add(a, v(u(l0))+20))
	t = *I(p.Add(a, v(u(l0))+16))
	aF = *I(p.Add(a, v(u(l0))+12))
	aG = *I(p.Add(a, v(u(l0))+8))
	S = *I(p.Add(a, v(u(l0))+4))
	aH = *I(p.Add(a, u(l0)))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if aI != 1 {
		goto g
	}
	aJ = *I(p.Add(a, v(u(l1))+80))
	aK = *I(p.Add(a, v(u(l1))+84))
	if u(aJ+1) < u(aK) {
		goto a
	}
g:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if aL != 1 {
		goto h
	}
	aM = *I(p.Add(a, v(u(l2))+80))
	aN = *I(p.Add(a, v(u(l2))+84))
	if u(aM+1) < u(aN) {
		goto a
	}
h:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	aP = *I(p.Add(a, v(u(l2))+12))
	T = aO + aP*44
	w = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	U = *I(p.Add(a, v(u(l2))+16))
	if -1 < U {
		goto i
	}
	F = T + 4
j:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	W = *I(p.Add(a, v(u(l1))+72))
	X = 24
	aR = *I(p.Add(a, v(u(l1))+76))
	Y = aR * X
	Z = w + Y
	aa = *I(p.Add(a, u(l2)))
	ab = *I(p.Add(a, u(l1)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	x = *I(p.Add(a, v(u(F))+4))
	y = W * X
	G = W
k:
	if Y != y {
		goto l
	}
	K = Z
m:
	ag = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 1))) = b(ag)
	*I(p.Add(a, v(u(c))+328)) = V
	*I(p.Add(a, v(u(c))+324)) = w
	*I(p.Add(a, v(u(c))+320)) = K
	Fn30113(m, c+320, ag)
	a = m.M
	Fn30113(m, c+320, 1)
	a = m.M
	o = K
	z = G
n:
	if o == Z {
		goto a
	}
	aU = Fn32925(m, 0-ab, o, e, f, E)
	a = m.M
	if aU != 0 {
		goto a
	}
	aV = 0
	*B(p.Add(a, v(u(c))+288)) = b(aV)
	aW = 1
	*B(p.Add(a, v(u(c))+284)) = b(aW)
	*I(p.Add(a, v(u(c))+280)) = V
	*I(p.Add(a, v(u(c))+276)) = w
	aX = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+272)) = aX
	L = 24
	ah = o + L
	*I(p.Add(a, v(u(c))+268)) = ah
	*I(p.Add(a, v(u(c))+264)) = o
	*I(p.Add(a, v(u(c))+260)) = z
	*I(p.Add(a, v(u(c))+256)) = l1
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8))) = bf
	ai = t + 8
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = bg
	aj = *I(p.Add(a, v(u(l2))+72))
	aY = *I(p.Add(a, v(u(l2))+76))
	ak = aY * L
	al = x + ak
	A = aj * L
	N = aj
o:
	if ak != A {
		goto p
	}
	O = al
q:
	ap = 1
	*B(p.Add(a, v(u(c))+252)) = b(ap)
	*I(p.Add(a, v(u(c))+248)) = ac
	*I(p.Add(a, v(u(c))+244)) = x
	*I(p.Add(a, v(u(c))+240)) = O
	Fn30113(m, c+240, ap)
	a = m.M
	q = O
	C = N
r:
	Fn30113(m, c+240, 1)
	a = m.M
	if q == al {
		goto d
	}
	a1 = Fn32925(m, 0-aa, q, f, e, E)
	a = m.M
	if a1 != 0 {
		goto d
	}
	r = 0
	*B(p.Add(a, v(u(c))+208)) = b(r)
	*B(p.Add(a, v(u(c))+204)) = b(r)
	*I(p.Add(a, v(u(c))+200)) = ac
	*I(p.Add(a, v(u(c))+196)) = x
	a2 = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+192)) = a2
	aq = q + 24
	*I(p.Add(a, v(u(c))+188)) = aq
	*I(p.Add(a, v(u(c))+184)) = q
	*I(p.Add(a, v(u(c))+180)) = C
	*I(p.Add(a, v(u(c))+176)) = l2
	bh = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = bh
	bi = *J(p.Add(a, u(ai)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = bi
	g = c + 8
	aB = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = aB
	*J(p.Add(a, v(u(g))+8)) = aB
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 2))) = h(r)
	*I(p.Add(a, v(u(g))+32)) = -1
	*B(p.Add(a, v(u(g))+28)) = b(r)
	*I(p.Add(a, v(u(g))+24)) = r
	*I(p.Add(a, u(g))) = 10841392
	a3 = Fn32926(m, c+48)
	a = m.M
	ar = -1
	*I(p.Add(a, v(u(c))+68)) = ar
	*I(p.Add(a, v(u(c))+64)) = z
	*I(p.Add(a, v(u(c))+52)) = aH
	*I(p.Add(a, v(u(c))+132)) = ar
	*I(p.Add(a, v(u(c))+128)) = C
	*I(p.Add(a, v(u(c))+116)) = aG
	bj = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+56)) = bj
	bk = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+120)) = bk
	a4 = Fn41403(m, c+256, c+176, g, t, E, aE)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto s
	}
	q = aq
	C = C + 1
	goto r
a:
	m.G0 = c + 336
	return
e:
	aA = P
	goto f
i:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	F = aQ + U*24
	goto j
l:
	ad = w + y
	ae = ad + 24
	aS = m.G0
	af = 32
	l = aS - af
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = 10841392
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(ae)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = bb
	bc = *D(p.Add(a, v(u(ae))+8))
	*D(p.Add(a, v(u(l))+16)) = bc
	aT = Fn32948(m, ab, l+8, e, f)
	a = m.M
	m.G0 = l + af
	if aT == 0 {
		K = ad
		goto m
	}
	y = y + 24
	G = G + 1
	goto k
p:
	am = x + A
	an = am + 24
	aZ = m.G0
	ao = 32
	n = aZ - ao
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = 10841392
	bd = *D(p.Add(a, base.MemoryEA(m, v(u(an)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = bd
	be = *D(p.Add(a, v(u(an))+8))
	*D(p.Add(a, v(u(n))+16)) = be
	a0 = Fn32948(m, aa, n+8, f, e)
	a = m.M
	m.G0 = n + ao
	if a0 == 0 {
		O = am
		goto q
	}
	A = A + 24
	N = N + 1
	goto o
d:
	as = 1
	Fn30113(m, c+320, as)
	a = m.M
	o = ah
	z = z + as
	goto n
s:
	return
}
func Fn42482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b1, aq, b2, b3, b4, b5, b6, b7, b8, b9, aT, ca, W, aU, cb, cc i
	var X, aV, cd, ce, Y, aW, cf, cg, Z, aX, ch, ci, aa, aY, cj, ck i
	var ab, aZ, cl, cm, ac, a0, cn, ad, bl, co, bm, E, ae, bn, cp, af i
	var a1, cq, cr, ag, a2, cs, ct, ah, a3, cu, cv, ai, a4, cw, F, aj i
	var bo, cx, cy, ak, a5, cz, cA, al, a6, cB, G, am, bp i
	var bq, br, bs, bt, bu, bv, ar, bw, bx, cC, cD, cE, cF, b, cG, as d
	var at, cH, cI, cJ, cK, t, R, cL, au, av, cM, cN, cO, cP, H, cQ d
	var aw, ax, cR, cS, cT, cU, I, S, cV, ay, az, cW, cX, cY, cZ, K d
	var T, c0, aA, aB, c1, c2, c3, c4, L, a7, a8, aC, c, U, c5, aD d
	var aE, c6, c7, c8, c9, N, da, aF, aG, db, dc, dd, de, w, df, aH d
	var dg, dh, di, by, bz, bA, dj, dk, an, a9, dl, dm, dn, do, dp, bB d
	var dq, bC, e, x, h, ba, l, bD, bE, dr, ds, bF, bG, bb, bc, bH d
	var V, dt, aI, aJ, du, dv, dw, dx, n, dy, dz, aK, aL, dA, dB, dC d
	var dD, O, f, dE, dF, dG, dH, ao, bd, ap, dI, bI, dJ, aM, aN, dK d
	var dL, dM, dN, y, bJ, z, A, o, be, q, bK, bL, dO, dP, bM, bN d
	var bf, aO, bO, dQ, bP, g, bQ, bR, dR, dS, dT, dU, aP, aQ, dV, dW d
	var dX, dY, P, dZ, aR, aS, d0, d1, d2, d3, Q, d4, B, C, r, bg d
	var s, bS, bT, d5, d6, bU, bV, bh, bi, bW d
	var bj, bk, d7, bX, bY, bZ, b0 j
	_ = co
	b1 = m.G0
	aq = b1 - 16
	m.G0 = aq
	b2 = base.AtomicLoad32_8u(m, i(0), i(18374928))
	if b2&1 != 0 {
		goto v
	}
	b3 = Fn8947(m, 18374928)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto n
	}
	if b3 == 0 {
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374920, 8))) = 4605249457297304856
	Fn8949(m, 18374928)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto n
	}
v:
	b6 = base.AtomicLoad32_8u(m, i(0), i(18374944))
	if b6&1 != 0 {
		goto w
	}
	b7 = Fn8947(m, 18374944)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto n
	}
	if b7 == 0 {
		goto w
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374936, 8))) = 4609753056924675352
	Fn8949(m, 18374944)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto n
	}
w:
	bq = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 8)))
	br = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 8)))
	bs = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	bt = *D(p.Add(a, v(u(l0))+312))
	bu = *D(p.Add(a, v(u(l0))+328))
	bv = *D(p.Add(a, v(u(l0))+320))
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 8)))
	bw = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	bx = *D(p.Add(a, v(u(l0))+336))
	cC = *D(p.Add(a, v(u(l0))+360))
	cD = *D(p.Add(a, v(u(l0))+344))
	cE = *D(p.Add(a, v(u(l0))+304))
	cF = *D(p.Add(a, v(u(l0))+296))
	aT = -49
	b = base.F64_div(bs, bt)
A:
	ca = m.G0
	W = ca - 16
	m.G0 = W
	aU = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(aU) {
		goto B
	}
	if u(aU) < 1045430272 {
		t = b
		goto a
	}
	cG = Fn11985(m, b, d(0), 0)
	a = m.M
	t = cG
a:
	m.G0 = W + 16
	R = base.F64_mul(b, d(3))
	cc = m.G0
	X = cc - 16
	m.G0 = X
	aV = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(R))>>32)) & 2147483647
	if 1072243195 < u(aV) {
		goto C
	}
	if u(aV) < 1045430272 {
		H = R
		goto b
	}
	cL = Fn11985(m, R, d(0), 0)
	a = m.M
	H = cL
b:
	m.G0 = X + 16
	ce = m.G0
	Y = ce - 16
	m.G0 = Y
	aW = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(aW) {
		goto D
	}
	if u(aW) < 1044816030 {
		I = d(1)
		goto c
	}
	cQ = Fn11982(m, b, d(0))
	a = m.M
	I = cQ
c:
	m.G0 = Y + 16
	S = base.F64_add(b, b)
	cg = m.G0
	Z = cg - 16
	m.G0 = Z
	aX = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(S))>>32)) & 2147483647
	if 1072243195 < u(aX) {
		goto E
	}
	if u(aX) < 1045430272 {
		K = S
		goto d
	}
	cV = Fn11985(m, S, d(0), 0)
	a = m.M
	K = cV
d:
	m.G0 = Z + 16
	T = base.F64_mul(b, d(4))
	ci = m.G0
	aa = ci - 16
	m.G0 = aa
	aY = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(T))>>32)) & 2147483647
	if 1072243195 < u(aY) {
		goto F
	}
	if u(aY) < 1045430272 {
		L = T
		goto e
	}
	c0 = Fn11985(m, T, d(0), 0)
	a = m.M
	L = c0
e:
	m.G0 = aa + 16
	a7 = base.F64_mul(t, t)
	a8 = d(1)
	aC = base.F64_mul(base.F64_mul(base.F64_mul(bq, br), I), base.F64_sqrt(base.F64_div(base.F64_add(base.F64_mul(cD, a7), a8), base.F64_mul(base.F64_add(base.F64_mul(cC, a7), a8), base.F64_add(base.F64_mul(bx, a7), a8)))))
	c = base.F64_div(base.F64_sub(base.F64_add(base.F64_mul(base.F64_neg(cE), L), base.F64_add(base.F64_mul(base.F64_neg(cF), K), base.F64_add(bs, base.F64_div(base.F64_mul(bw, aC), ar)))), base.F64_mul(base.F64_div(aC, ar), base.F64_add(base.F64_mul(bv, t), base.F64_mul(bu, H)))), bt)
	if base.F64_ge(base.F64_abs(base.F64_sub(c, b)), d(1e-07)) == 0 {
		goto G
	}
	if aT != 0 {
		aT = aT + 1
		b = c
		goto A
	}
G:
	U = base.F64_mul(c, d(-3))
	ck = m.G0
	ab = ck - 16
	m.G0 = ab
	aZ = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(U))>>32)) & 2147483647
	if 1072243195 < u(aZ) {
		goto H
	}
	if u(aZ) < 1045430272 {
		N = U
		goto f
	}
	c5 = Fn11985(m, U, d(0), 0)
	a = m.M
	N = c5
f:
	m.G0 = ab + 16
	cm = m.G0
	ac = cm - 16
	m.G0 = ac
	a0 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(a0) {
		goto I
	}
	if u(a0) < 1045430272 {
		w = c
		goto g
	}
	da = Fn11985(m, c, d(0), 0)
	a = m.M
	w = da
g:
	m.G0 = ac + 16
	df = *D(p.Add(a, base.MemoryEA(m, 0, 18374920, 8)))
	aH = base.F64_mul(base.F64_sqrt(base.F64_add(base.F64_div(base.F64_div(base.F64_mul(aC, aC), ar), ar), d(1))), base.F64_add(base.F64_sub(bw, base.F64_mul(bv, w)), base.F64_mul(bu, N)))
	bj = base.I64_reinterpret_f64(aH)
	ad = base.I32_wrap_i64(j(v(bj)>>52)) & 2047
	if 63 <= u(ad+-969) {
		goto J
	}
	bl = ad
K:
	co = 0
	di = *D(p.Add(a, k[28]))
	by = *D(p.Add(a, k[29]))
	bz = base.F64_add(base.F64_mul(aH, di), by)
	bA = base.F64_sub(bz, by)
	dj = *D(p.Add(a, k[30]))
	dk = *D(p.Add(a, k[31]))
	an = base.F64_add(base.F64_mul(bA, dj), base.F64_add(base.F64_mul(bA, dk), aH))
	a9 = base.F64_mul(an, an)
	dl = *D(p.Add(a, k[32]))
	dm = *D(p.Add(a, k[33]))
	dn = *D(p.Add(a, k[34]))
	do = *D(p.Add(a, k[35]))
	bk = base.I64_reinterpret_f64(bz)
	bm = base.I32_wrap_i64(bk) << 4 & 2032
	dp = *D(p.Add(a, base.MemoryEA(m, v(u(bm)), 9729496, 8)))
	bB = base.F64_add(base.F64_mul(base.F64_mul(a9, a9), base.F64_add(base.F64_mul(an, dl), dm)), base.F64_add(base.F64_mul(a9, base.F64_add(base.F64_mul(an, dn), do)), base.F64_add(dp, an)))
	d7 = *J(p.Add(a, base.MemoryEA(m, v(u(bm+i(k[36]))), 0, 8)))
	bX = d7 + bk<<45
	if bl != 0 {
		goto L
	}
	dq = Fn11977(m, bB, bX, bk)
	a = m.M
	e = dq
h:
	bY = base.I64_reinterpret_f64(e)
	E = base.I32_wrap_i64(j(v(bY)>>32)) & 2147483647
	if u(E) < 1141899264 {
		goto M
	}
	if base.F64_ne(e, e) != 0 {
		bb = e
		goto r
	}
	bc = base.F64_copysign(d(1.5707963267948966), e)
x:
	bH = base.F64_sub(bc, df)
	V = base.F64_add(bH, bH)
	cp = m.G0
	af = cp - 16
	m.G0 = af
	a1 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(V))>>32)) & 2147483647
	if 1072243195 < u(a1) {
		goto N
	}
	if u(a1) < 1045430272 {
		n = V
		goto i
	}
	dt = Fn11985(m, V, d(0), 0)
	a = m.M
	n = dt
i:
	m.G0 = af + 16
	dy = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	cr = m.G0
	ag = cr - 16
	m.G0 = ag
	a2 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(a2) {
		goto O
	}
	if u(a2) < 1044816030 {
		O = d(1)
		goto j
	}
	dz = Fn11982(m, c, d(0))
	a = m.M
	O = dz
j:
	m.G0 = ag + 16
	if base.F64_lt(base.F64_abs(O), d(1e-07)) != 0 {
		goto P
	}
	f = c
Q:
	ct = m.G0
	ah = ct - 16
	m.G0 = ah
	a3 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(a3) {
		goto R
	}
	if u(a3) < 1044381696 {
		ao = f
		goto s
	}
	dE = Fn11988(m, f, d(0), 0)
	a = m.M
	ao = dE
s:
	m.G0 = ah + 16
	bd = d(1)
	ap = base.F64_mul(n, n)
	dI = *D(p.Add(a, v(u(l0))+384))
	bI = *D(p.Add(a, v(u(l0))+352))
	cv = m.G0
	ai = cv - 16
	m.G0 = ai
	a4 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(a4) {
		goto S
	}
	if u(a4) < 1044816030 {
		y = d(1)
		goto k
	}
	dJ = Fn11982(m, f, d(0))
	a = m.M
	y = dJ
k:
	m.G0 = ai + 16
	bJ = d(1)
	z = base.F64_div(base.F64_sub(base.F64_mul(base.F64_mul(ao, base.F64_sub(bd, base.F64_mul(dy, ap))), dI), base.F64_div(base.F64_mul(base.F64_mul(br, n), base.F64_sqrt(base.F64_sub(base.F64_mul(base.F64_add(base.F64_mul(bx, base.F64_mul(w, w)), bd), base.F64_sub(bd, ap)), base.F64_mul(ap, bI)))), y)), base.F64_sub(bJ, base.F64_mul(ap, base.F64_add(bI, bJ))))
	bZ = base.I64_reinterpret_f64(z)
	F = base.I32_wrap_i64(j(v(bZ)>>32)) & 2147483647
	if u(F) < 1141899264 {
		goto T
	}
	if base.F64_ne(z, z) != 0 {
		bf = z
		goto t
	}
	aO = base.F64_copysign(d(1.5707963267948966), z)
y:
	if base.F64_ge(y, d(0)) != 0 {
		goto U
	}
	bO = d(-2)
V:
	dQ = *D(p.Add(a, base.MemoryEA(m, 0, 18374936, 8)))
	if base.F64_ge(aO, d(0)) != 0 {
		goto W
	}
	bP = d(-1)
X:
	g = base.F64_add(aO, base.F64_mul(base.F64_mul(bO, dQ), bP))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_sub(g, base.F64_mul(bq, f))
	bQ = *D(p.Add(a, v(u(l0))+376))
	if base.F64_lt(base.F64_abs(bQ), d(1e-07)) == 0 {
		goto Y
	}
	bR = *D(p.Add(a, v(u(l1))+32))
	dR = *D(p.Add(a, v(u(l1))+24))
	*D(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 8))) = base.F64_div(n, base.F64_sqrt(base.F64_add(base.F64_mul(bR, bR), base.F64_mul(ap, dR))))
	dS = Fn42012(m, aq+8)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto n
	}
	bW = dS
Z:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = bW
	m.G0 = aq + 16
	return
n:
	return
B:
	if !(u(aU) < 2146435072) {
		t = base.F64_sub(b, b)
		goto a
	}
	cb = Fn11984(m, b, W)
	a = m.M
	as = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	at = *D(p.Add(a, u(W)))
	switch cb & 3 {
	default:
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	}
	cH = Fn11985(m, at, as, 1)
	a = m.M
	t = cH
	goto a
ac:
	cK = Fn11982(m, at, as)
	a = m.M
	t = base.F64_neg(cK)
	goto a
ab:
	cJ = Fn11985(m, at, as, 1)
	a = m.M
	t = base.F64_neg(cJ)
	goto a
aa:
	cI = Fn11982(m, at, as)
	a = m.M
	t = cI
	goto a
C:
	if !(u(aV) < 2146435072) {
		H = base.F64_sub(R, R)
		goto b
	}
	cd = Fn11984(m, R, X)
	a = m.M
	au = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	av = *D(p.Add(a, u(X)))
	switch cd & 3 {
	default:
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	}
	cM = Fn11985(m, av, au, 1)
	a = m.M
	H = cM
	goto b
af:
	cP = Fn11982(m, av, au)
	a = m.M
	H = base.F64_neg(cP)
	goto b
ae:
	cO = Fn11985(m, av, au, 1)
	a = m.M
	H = base.F64_neg(cO)
	goto b
ad:
	cN = Fn11982(m, av, au)
	a = m.M
	H = cN
	goto b
D:
	if !(u(aW) < 2146435072) {
		I = base.F64_sub(b, b)
		goto c
	}
	cf = Fn11984(m, b, Y)
	a = m.M
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8)))
	ax = *D(p.Add(a, u(Y)))
	switch cf & 3 {
	default:
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	}
	cR = Fn11982(m, ax, aw)
	a = m.M
	I = cR
	goto c
ai:
	cU = Fn11985(m, ax, aw, 1)
	a = m.M
	I = cU
	goto c
ah:
	cT = Fn11982(m, ax, aw)
	a = m.M
	I = base.F64_neg(cT)
	goto c
ag:
	cS = Fn11985(m, ax, aw, 1)
	a = m.M
	I = base.F64_neg(cS)
	goto c
E:
	if !(u(aX) < 2146435072) {
		K = base.F64_sub(S, S)
		goto d
	}
	ch = Fn11984(m, S, Z)
	a = m.M
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 8)))
	az = *D(p.Add(a, u(Z)))
	switch ch & 3 {
	default:
	case 1:
		goto aj
	case 2:
		goto ak
	case 3:
		goto al
	}
	cW = Fn11985(m, az, ay, 1)
	a = m.M
	K = cW
	goto d
al:
	cZ = Fn11982(m, az, ay)
	a = m.M
	K = base.F64_neg(cZ)
	goto d
ak:
	cY = Fn11985(m, az, ay, 1)
	a = m.M
	K = base.F64_neg(cY)
	goto d
aj:
	cX = Fn11982(m, az, ay)
	a = m.M
	K = cX
	goto d
F:
	if !(u(aY) < 2146435072) {
		L = base.F64_sub(T, T)
		goto e
	}
	cj = Fn11984(m, T, aa)
	a = m.M
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 8)))
	aB = *D(p.Add(a, u(aa)))
	switch cj & 3 {
	default:
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	}
	c1 = Fn11985(m, aB, aA, 1)
	a = m.M
	L = c1
	goto e
ao:
	c4 = Fn11982(m, aB, aA)
	a = m.M
	L = base.F64_neg(c4)
	goto e
an:
	c3 = Fn11985(m, aB, aA, 1)
	a = m.M
	L = base.F64_neg(c3)
	goto e
am:
	c2 = Fn11982(m, aB, aA)
	a = m.M
	L = c2
	goto e
H:
	if !(u(aZ) < 2146435072) {
		N = base.F64_sub(U, U)
		goto f
	}
	cl = Fn11984(m, U, ab)
	a = m.M
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 8)))
	aE = *D(p.Add(a, u(ab)))
	switch cl & 3 {
	default:
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto ar
	}
	c6 = Fn11985(m, aE, aD, 1)
	a = m.M
	N = c6
	goto f
ar:
	c9 = Fn11982(m, aE, aD)
	a = m.M
	N = base.F64_neg(c9)
	goto f
aq:
	c8 = Fn11985(m, aE, aD, 1)
	a = m.M
	N = base.F64_neg(c8)
	goto f
ap:
	c7 = Fn11982(m, aE, aD)
	a = m.M
	N = c7
	goto f
I:
	if !(u(a0) < 2146435072) {
		w = base.F64_sub(c, c)
		goto g
	}
	cn = Fn11984(m, c, ac)
	a = m.M
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 8)))
	aG = *D(p.Add(a, u(ac)))
	switch cn & 3 {
	default:
	case 1:
		goto as
	case 2:
		goto at
	case 3:
		goto au
	}
	db = Fn11985(m, aG, aF, 1)
	a = m.M
	w = db
	goto g
au:
	de = Fn11982(m, aG, aF)
	a = m.M
	w = base.F64_neg(de)
	goto g
at:
	dd = Fn11985(m, aG, aF, 1)
	a = m.M
	w = base.F64_neg(dd)
	goto g
as:
	dc = Fn11982(m, aG, aF)
	a = m.M
	w = dc
	goto g
J:
	if !(969 <= u(ad)) {
		e = d(1)
		goto h
	}
	if u(ad) < 1033 {
		bl = 0
		goto K
	}
	if bj == -4503599627370496 {
		e = d(0)
		goto h
	}
	if ad == 2047 {
		e = base.F64_add(aH, d(1))
		goto h
	}
	if !(-1 < bj) {
		dg = Fn9792(m, 0)
		a = m.M
		e = dg
		goto h
	}
	dh = Fn9791(m, 0)
	a = m.M
	e = dh
	goto h
L:
	bC = base.F64_reinterpret_i64(bX)
	e = base.F64_add(base.F64_mul(bC, bB), bC)
	goto h
r:
	bc = bb
	goto x
M:
	if 1071382527 < u(E) {
		goto av
	}
	if 1044381696 <= u(E) {
		h = e
		ae = -1
		goto o
	}
	bb = e
	goto r
o:
	ba = base.F64_mul(h, h)
	l = base.F64_mul(ba, ba)
	bD = base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	bE = base.F64_mul(ba, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(E) {
		goto aw
	}
	bc = base.F64_sub(h, base.F64_mul(h, base.F64_add(bD, bE)))
	goto x
av:
	x = base.F64_abs(e)
	if 1072889855 < u(E) {
		goto ax
	}
	if 1072037887 < u(E) {
		goto ay
	}
	h = base.F64_div(base.F64_add(base.F64_add(x, x), d(-1)), base.F64_add(x, d(2)))
	ae = 0
	goto o
ax:
	if 1073971199 < u(E) {
		goto az
	}
	h = base.F64_div(base.F64_add(x, d(-1.5)), base.F64_add(base.F64_mul(x, d(1.5)), d(1)))
	ae = 2
	goto o
ay:
	h = base.F64_div(base.F64_add(x, d(-1)), base.F64_add(x, d(1)))
	ae = 1
	goto o
az:
	h = base.F64_div(d(-1), x)
	ae = 3
	goto o
aw:
	bn = ae << 3
	dr = *D(p.Add(a, base.MemoryEA(m, v(u(bn)), 9826080, 8)))
	ds = *D(p.Add(a, base.MemoryEA(m, v(u(bn)), 9826112, 8)))
	bF = base.F64_sub(dr, base.F64_sub(base.F64_sub(base.F64_mul(h, base.F64_add(bD, bE)), ds), h))
	if bY < 0 {
		goto aA
	}
	bG = bF
aB:
	bb = bG
	goto r
aA:
	bG = base.F64_neg(bF)
	goto aB
N:
	if !(u(a1) < 2146435072) {
		n = base.F64_sub(V, V)
		goto i
	}
	cq = Fn11984(m, V, af)
	a = m.M
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 8)))
	aJ = *D(p.Add(a, u(af)))
	switch cq & 3 {
	default:
	case 1:
		goto aC
	case 2:
		goto aD
	case 3:
		goto aE
	}
	du = Fn11985(m, aJ, aI, 1)
	a = m.M
	n = du
	goto i
aE:
	dx = Fn11982(m, aJ, aI)
	a = m.M
	n = base.F64_neg(dx)
	goto i
aD:
	dw = Fn11985(m, aJ, aI, 1)
	a = m.M
	n = base.F64_neg(dw)
	goto i
aC:
	dv = Fn11982(m, aJ, aI)
	a = m.M
	n = dv
	goto i
O:
	if !(u(a2) < 2146435072) {
		O = base.F64_sub(c, c)
		goto j
	}
	cs = Fn11984(m, c, ag)
	a = m.M
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 8)))
	aL = *D(p.Add(a, u(ag)))
	switch cs & 3 {
	default:
	case 1:
		goto aF
	case 2:
		goto aG
	case 3:
		goto aH
	}
	dA = Fn11982(m, aL, aK)
	a = m.M
	O = dA
	goto j
aH:
	dD = Fn11985(m, aL, aK, 1)
	a = m.M
	O = dD
	goto j
aG:
	dC = Fn11982(m, aL, aK)
	a = m.M
	O = base.F64_neg(dC)
	goto j
aF:
	dB = Fn11985(m, aL, aK, 1)
	a = m.M
	O = base.F64_neg(dB)
	goto j
P:
	f = base.F64_add(c, d(-1e-07))
	goto Q
R:
	if !(u(a3) < 2146435072) {
		ao = base.F64_sub(f, f)
		goto s
	}
	cu = Fn11984(m, f, ah)
	a = m.M
	dF = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	dG = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 8)))
	dH = Fn11988(m, dF, dG, cu&1)
	a = m.M
	ao = dH
	goto s
S:
	if !(u(a4) < 2146435072) {
		y = base.F64_sub(f, f)
		goto k
	}
	cw = Fn11984(m, f, ai)
	a = m.M
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 8)))
	aN = *D(p.Add(a, u(ai)))
	switch cw & 3 {
	default:
	case 1:
		goto aI
	case 2:
		goto aJ
	case 3:
		goto aK
	}
	dK = Fn11982(m, aN, aM)
	a = m.M
	y = dK
	goto k
aK:
	dN = Fn11985(m, aN, aM, 1)
	a = m.M
	y = dN
	goto k
aJ:
	dM = Fn11982(m, aN, aM)
	a = m.M
	y = base.F64_neg(dM)
	goto k
aI:
	dL = Fn11985(m, aN, aM, 1)
	a = m.M
	y = base.F64_neg(dL)
	goto k
t:
	aO = bf
	goto y
T:
	if 1071382527 < u(F) {
		goto aL
	}
	if 1044381696 <= u(F) {
		o = z
		aj = -1
		goto p
	}
	bf = z
	goto t
p:
	be = base.F64_mul(o, o)
	q = base.F64_mul(be, be)
	bK = base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	bL = base.F64_mul(be, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(F) {
		goto aM
	}
	aO = base.F64_sub(o, base.F64_mul(o, base.F64_add(bK, bL)))
	goto y
aL:
	A = base.F64_abs(z)
	if 1072889855 < u(F) {
		goto aN
	}
	if 1072037887 < u(F) {
		goto aO
	}
	o = base.F64_div(base.F64_add(base.F64_add(A, A), d(-1)), base.F64_add(A, d(2)))
	aj = 0
	goto p
aN:
	if 1073971199 < u(F) {
		goto aP
	}
	o = base.F64_div(base.F64_add(A, d(-1.5)), base.F64_add(base.F64_mul(A, d(1.5)), d(1)))
	aj = 2
	goto p
aO:
	o = base.F64_div(base.F64_add(A, d(-1)), base.F64_add(A, d(1)))
	aj = 1
	goto p
aP:
	o = base.F64_div(d(-1), A)
	aj = 3
	goto p
aM:
	bo = aj << 3
	dO = *D(p.Add(a, base.MemoryEA(m, v(u(bo)), 9826080, 8)))
	dP = *D(p.Add(a, base.MemoryEA(m, v(u(bo)), 9826112, 8)))
	bM = base.F64_sub(dO, base.F64_sub(base.F64_sub(base.F64_mul(o, base.F64_add(bK, bL)), dP), o))
	if bZ < 0 {
		goto aQ
	}
	bN = bM
aR:
	bf = bN
	goto t
aQ:
	bN = base.F64_neg(bM)
	goto aR
U:
	bO = math.Float64frombits(v(0x8000000000000000))
	goto V
W:
	bP = d(1)
	goto X
Y:
	dT = *D(p.Add(a, v(u(l0))+384))
	cy = m.G0
	ak = cy - 16
	m.G0 = ak
	a5 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(a5) {
		goto aS
	}
	if u(a5) < 1045430272 {
		P = g
		goto l
	}
	dU = Fn11985(m, g, d(0), 0)
	a = m.M
	P = dU
l:
	m.G0 = ak + 16
	cA = m.G0
	al = cA - 16
	m.G0 = al
	a6 = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(a6) {
		goto aT
	}
	if u(a6) < 1044816030 {
		Q = d(1)
		goto m
	}
	dZ = Fn11982(m, g, d(0))
	a = m.M
	Q = dZ
m:
	m.G0 = al + 16
	d4 = *D(p.Add(a, v(u(l1))+32))
	B = base.F64_div(base.F64_sub(base.F64_mul(ao, Q), base.F64_mul(dT, P)), base.F64_mul(bQ, d4))
	b0 = base.I64_reinterpret_f64(B)
	G = base.I32_wrap_i64(j(v(b0)>>32)) & 2147483647
	if u(G) < 1141899264 {
		goto aU
	}
	if base.F64_ne(B, B) != 0 {
		bh = B
		goto u
	}
	bi = base.F64_copysign(d(1.5707963267948966), B)
z:
	bW = bi
	goto Z
aS:
	if !(u(a5) < 2146435072) {
		P = base.F64_sub(g, g)
		goto l
	}
	cz = Fn11984(m, g, ak)
	a = m.M
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 8)))
	aQ = *D(p.Add(a, u(ak)))
	switch cz & 3 {
	default:
	case 1:
		goto aV
	case 2:
		goto aW
	case 3:
		goto aX
	}
	dV = Fn11985(m, aQ, aP, 1)
	a = m.M
	P = dV
	goto l
aX:
	dY = Fn11982(m, aQ, aP)
	a = m.M
	P = base.F64_neg(dY)
	goto l
aW:
	dX = Fn11985(m, aQ, aP, 1)
	a = m.M
	P = base.F64_neg(dX)
	goto l
aV:
	dW = Fn11982(m, aQ, aP)
	a = m.M
	P = dW
	goto l
aT:
	if !(u(a6) < 2146435072) {
		Q = base.F64_sub(g, g)
		goto m
	}
	cB = Fn11984(m, g, al)
	a = m.M
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 8)))
	aS = *D(p.Add(a, u(al)))
	switch cB & 3 {
	default:
	case 1:
		goto aY
	case 2:
		goto aZ
	case 3:
		goto a0
	}
	d0 = Fn11982(m, aS, aR)
	a = m.M
	Q = d0
	goto m
a0:
	d3 = Fn11985(m, aS, aR, 1)
	a = m.M
	Q = d3
	goto m
aZ:
	d2 = Fn11982(m, aS, aR)
	a = m.M
	Q = base.F64_neg(d2)
	goto m
aY:
	d1 = Fn11985(m, aS, aR, 1)
	a = m.M
	Q = base.F64_neg(d1)
	goto m
u:
	bi = bh
	goto z
aU:
	if 1071382527 < u(G) {
		goto a1
	}
	if 1044381696 <= u(G) {
		r = B
		am = -1
		goto q
	}
	bh = B
	goto u
q:
	bg = base.F64_mul(r, r)
	s = base.F64_mul(bg, bg)
	bS = base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	bT = base.F64_mul(bg, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(G) {
		goto a2
	}
	bi = base.F64_sub(r, base.F64_mul(r, base.F64_add(bS, bT)))
	goto z
a1:
	C = base.F64_abs(B)
	if 1072889855 < u(G) {
		goto a3
	}
	if 1072037887 < u(G) {
		goto a4
	}
	r = base.F64_div(base.F64_add(base.F64_add(C, C), d(-1)), base.F64_add(C, d(2)))
	am = 0
	goto q
a3:
	if 1073971199 < u(G) {
		goto a5
	}
	r = base.F64_div(base.F64_add(C, d(-1.5)), base.F64_add(base.F64_mul(C, d(1.5)), d(1)))
	am = 2
	goto q
a4:
	r = base.F64_div(base.F64_add(C, d(-1)), base.F64_add(C, d(1)))
	am = 1
	goto q
a5:
	r = base.F64_div(d(-1), C)
	am = 3
	goto q
a2:
	bp = am << 3
	d5 = *D(p.Add(a, base.MemoryEA(m, v(u(bp)), 9826080, 8)))
	d6 = *D(p.Add(a, base.MemoryEA(m, v(u(bp)), 9826112, 8)))
	bU = base.F64_sub(d5, base.F64_sub(base.F64_sub(base.F64_mul(r, base.F64_add(bS, bT)), d6), r))
	if b0 < 0 {
		goto a6
	}
	bV = bU
a7:
	bh = bV
	goto u
a6:
	bV = base.F64_neg(bU)
	goto a7
}
func Fn43966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, ag, c, P, ah, ai, d, aj, ak, t, Q, q, al, R, g, S i
	var w, am, an, ao, T, l, ap, x, y, aq, ar, z, U, r, V, A i
	var W, C, as, D, E, at, F, G, au, av, aw, X, K, f, ax, Y i
	var ay, s, L, N, Z, aa, az, aA, aB, aC, o, ab, aD, ac, aE, aF i
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV i
	var ad, e, aW, n, aX, aY, aZ, a0, a1, a2, ae i
	var a3, af j
	_, _, _, _, _ = aA, aF, aI, aK, aT
	O = 0
	ag = m.G0
	c = ag - 176
	m.G0 = c
	P = l0 + 8
	ah = Fn52084(m, P, 1, 0, O, O)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto j
	}
	d = Fn9626(m, c+32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = 0
	Q = Fn64572(m, ak, 65536, t, t)
	a = m.M
	if Q == t {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 1
k:
	q = 0
	al = *I(p.Add(a, u(d)))
	R = Fn64572(m, al, 2, q, q)
	a = m.M
	if R == q {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = 10907
l:
	g = q
m:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[37]))), 0, 1))))
	if S == 47 {
		goto c
	}
	if S == 92 {
		goto c
	}
	g = g + -1
	goto m
d:
	m.G0 = c + 176
	return ae
n:
	aT = Fn9629(m, d)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = m.G1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aV+384)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8964, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if aW == 3 {
		goto o
	}
p:
	aY = *I(p.Add(a, v(u(l0))+140))
	aZ = Fn52187(m, aY)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, u(X)))
	*I(p.Add(a, v(u(c))+8)) = f
	*I(p.Add(a, v(u(c))+4)) = a1
	*I(p.Add(a, u(c))) = aZ
	Fn52178(m, 1026, 16, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ae = 1
	goto d
j:
	aK = Fn52071(m, P)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = aM
		aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
		aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
		aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
		aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
		aR = *I(p.Add(a, v(u(l0))+28))
		*I(p.Add(a, v(u(l0))+24)) = aR
		*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = base.I64_extend_i32_u(aQ - aO)
		aS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
		ae = base.B2i32(aS != 0)
		goto d
	}
a:
	return 0
c:
	w = 0
	if g != -8 {
		l = w
		goto b
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[38]))), 0, 1))))
	if am != 112 {
		l = w
		goto b
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[39]))), 0, 1))))
	if an != 108 {
		l = w
		goto b
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[40]))), 0, 1))))
	if ao == 95 {
		goto q
	}
	T = 0
r:
	l = T
b:
	if l == 0 {
		goto e
	}
	ap = *I(p.Add(a, u(d)))
	x = 0
	y = Fn64572(m, ap, 512, x, x)
	a = m.M
	if y == x {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = l
	aq = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = aq
e:
	ar = *I(p.Add(a, u(d)))
	z = 0
	U = Fn64572(m, ar, 128, z, z)
	a = m.M
	if U == z {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = 175
s:
	r = 34
t:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[41]))), 0, 1))))
	if V == 47 {
		goto f
	}
	if V == 92 {
		goto f
	}
	A = -1
	W = r + A
	if W != A {
		r = W
		goto t
	}
	C = A
u:
	as = *I(p.Add(a, u(d)))
	D = 0
	E = Fn64572(m, as, 64, D, D)
	a = m.M
	if E == D {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = 33 - C
	*I(p.Add(a, u(E))) = C + 511564
v:
	at = *I(p.Add(a, u(d)))
	F = 0
	G = Fn64572(m, at, 256, F, F)
	a = m.M
	if G == F {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = 5
	*I(p.Add(a, u(G))) = 289622
w:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	av = Fn52187(m, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto g
	}
	X = m.G4
	K = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	f = c + 48
	ax = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(ax)
	Y = K + -120
	if 89 < u(Y) {
		goto x
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(Y<<2)), 11141184, 4)))
	s = f
	L = ay
	N = 127
y:
	if N == 0 {
		goto z
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(Z)
	aa = 1
	if Z != 0 {
		s = s + aa
		L = L + aa
		N = N + -1
		goto y
	}
h:
	aB = i(*B(p.Add(a, u(f))))
	if aB == 0 {
		goto A
	}
	aC = Fn9471(m, f, 276951)
	a = m.M
	if aC != 0 {
		goto i
	}
A:
	o = 0
B:
	ab = f + o
	if 127 == o {
		goto C
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[42]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))) = b(aD)
	ac = o + 1
	if ac != 14 {
		o = ac
		goto B
	}
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = f
	*I(p.Add(a, v(u(c))+20)) = K
	*I(p.Add(a, v(u(c))+16)) = av
	aF = Fn9627(m, d, 10907, c+16)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto g
	}
	goto n
q:
	T = 305676
	goto r
g:
	aH = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aI = Fn9629(m, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto a
f:
	C = r
	goto u
x:
	aA = Fn9475(m, K, f, 128)
	a = m.M
	goto h
z:
	az = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(az)
	goto h
C:
	aE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))) = b(aE)
	goto i
D:
	aX = 0
	*B(p.Add(a, v(u(ad))+v(k[43]))) = b(aX)
	goto p
o:
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 600, 4))) = n
	*I(p.Add(a, v(u(e))+588)) = n
	*B(p.Add(a, v(u(e))+76)) = b(n)
	*H(p.Add(a, v(u(e))+68)) = h(n)
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 608, 8))) = af
	*I(p.Add(a, v(u(e))+72)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(e+616)), 0, 8))) = af
	*I(p.Add(a, base.MemoryEA(m, v(u(e+624)), 0, 4))) = n
	goto D
}
func Fn45298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ai, c, r, aj, L, ak, al, am, an, l, ao, ap, aq, ar, as, d i
	var at, k, t, N, w, n, e, o, O, au, P, av, Q, R, s, q i
	var T, g, aw, ax, ay, az, aA, x, V, y, aB, W, aC, aD, aE, X i
	var aF, aG, z, A, C, aH, Y, aI, Z, D, aJ, aa, ab, aK, aL, aM i
	var aN, h, aO, aP, aQ, aR, aS, aT, aU, aV, aW, ac, aX, f, aY, aZ i
	var ad, E, a0, ae, a1, a2, F, a3, af, a4, a5, a6, ag, G, ah, H i
	var K, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl i
	var bm, bn, bo, bp, bq, br, bs, bt j
	_, _, _, _ = al, ay, aX, bk
	ai = m.G0
	c = ai - 80
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 144
	*I(p.Add(a, v(u(c))+56)) = 510835
	r = l0 + 4
	*I(p.Add(a, v(u(c))+52)) = r
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if aj&15 != 0 {
		goto g
	}
	L = 0
	ak = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(4), 4))), base.Ui32(L), base.Ui32(i(10))))
	if ak == L {
		goto h
	}
g:
	al = Fn9547(m, r, 0)
	a = m.M
h:
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, v(u(l0))+32)) = bm + 1
	am = 0
	an = *I(p.Add(a, base.MemoryEA(m, 0, 18381664, 4)))
	l = an + l2*12
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if ao < am {
		goto i
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = ap
	bn = *J(p.Add(a, u(l)))
	*J(p.Add(a, v(u(c))+40)) = bn
j:
	d = Fn45295(m, c+16, l1, c+40)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	k = l0 + 40
	t = l0 + 44
	N = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if N != 0 {
		goto k
	}
	s = t
	q = t
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 4))) = s
	T = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if T != 0 {
		Y = T
		goto l
	}
	g = Fn9012(m, 44)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 1))) = b(ax)
	*I(p.Add(a, v(u(c))+68)) = k
	*I(p.Add(a, v(u(c))+64)) = g
	ay = Fn16108(m, g+16, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto m
	}
	W = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4))) = W
	aC = 1
	*B(p.Add(a, v(u(c))+72)) = b(aC)
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	*J(p.Add(a, u(g))) = 0
	*I(p.Add(a, v(u(g))+8)) = aD
	*I(p.Add(a, u(q))) = g
	aE = *I(p.Add(a, u(k)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	if X == W {
		goto n
	}
	*I(p.Add(a, u(k))) = X
n:
	aF = *I(p.Add(a, v(u(k))+4))
	Fn13373(m, aF, g)
	a = m.M
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	*I(p.Add(a, v(u(k))+8)) = aG + 1
	z = 0
	*I(p.Add(a, v(u(c))+64)) = z
	A = c + 64
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, u(A))) = z
	if C == z {
		goto o
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 1))))
	if aH != 1 {
		goto p
	}
	Fn45297(m, C+16)
	a = m.M
p:
	Fn9018(m, C, 44)
	a = m.M
o:
	Y = g
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 40, 4))) = l3
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	Z = 1
	*I(p.Add(a, v(u(l4))+8)) = aI | Z
	D = *I(p.Add(a, v(u(l4))+4))
	if D&Z == 0 {
		aa = D
		goto q
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(D&-2)), 0, 4)))
	aa = aJ
q:
	ab = 17711136
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = ab
	aK = Fn9478(m, ab)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = aK
	bp = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+8)) = bp
	Fn66128(m, l4+32, c+8, aa)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bq = *J(p.Add(a, v(u(l0))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 40, 8))) = bq
	aM = *I(p.Add(a, v(u(l4))+8))
	*I(p.Add(a, v(u(l4))+8)) = aM | 2
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	h = aN
d:
	if h != l0+44 {
		goto r
	}
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
	if -1 < aO {
		goto s
	}
	aP = *I(p.Add(a, v(u(d))+12))
	aQ = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, aP, aQ&2147483647)
	a = m.M
s:
	aR = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < aR {
		goto t
	}
	aS = *I(p.Add(a, u(d)))
	aT = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aS, aT&2147483647)
	a = m.M
t:
	aU = i(*S(p.Add(a, v(u(c))+51)))
	if -1 < aU {
		goto u
	}
	aV = *I(p.Add(a, v(u(c))+40))
	aW = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, aV, aW&2147483647)
	a = m.M
u:
	ac = *I(p.Add(a, v(u(c))+52))
	if ac == 0 {
		goto v
	}
	aX = Fn9550(m, ac)
	a = m.M
v:
	m.G0 = c + 80
	return
e:
	bj = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bk = Fn12971(m, c+52)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto w
	}
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(bt)
		m.ExcPending = 1
	}
w:
	return
i:
	aq = *I(p.Add(a, u(l)))
	ar = *I(p.Add(a, v(u(l))+4))
	Fn7948(m, c+40, aq, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto e
	}
	goto j
c:
	bf = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if -1 < bg {
		goto x
	}
	bh = *I(p.Add(a, v(u(c))+40))
	bi = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, bh, bi&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(bs)
		m.ExcPending = 1
	}
	goto e
a:
	a8 = i(m.ExcTag)
	br = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
	if -1 < a9 {
		goto y
	}
	ba = *I(p.Add(a, v(u(d))+12))
	bb = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, ba, bb&2147483647)
	a = m.M
y:
	bc = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bc {
		goto z
	}
	bd = *I(p.Add(a, u(d)))
	be = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bd, be&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(br)
		m.ExcPending = 1
	}
	goto c
k:
	n = t
	o = N
	w = n
	e = o
f:
	O = e + 16
	au = Fn45296(m, d, O)
	a = m.M
	if -1 < base.I32_extend8_s(au) {
		goto A
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if P != 0 {
		n = e
		o = P
		w = n
		e = o
		goto f
	}
	s = e
	q = e
	goto b
B:
	s = e
	q = Q
	goto b
A:
	av = Fn45296(m, O, d)
	a = m.M
	if -1 < base.I32_extend8_s(av) {
		s = e
		q = w
		goto b
	}
	Q = e + 4
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if R != 0 {
		n = Q
		o = R
		w = n
		e = o
		goto f
	}
	goto B
m:
	aA = i(m.ExcTag)
	bo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = c + 64
	V = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, u(x))) = V
	if y == V {
		goto C
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 1))))
	if aB != 1 {
		goto D
	}
	Fn45297(m, y+16)
	a = m.M
D:
	Fn9018(m, y, 44)
	a = m.M
C:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(bo)
		m.ExcPending = 1
	}
	goto a
r:
	f = Fn45302(m, l4+16)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	ad = 1
	*I(p.Add(a, v(u(f))+8)) = aZ | ad
	E = *I(p.Add(a, v(u(f))+4))
	if E&ad == 0 {
		ae = E
		goto E
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(E&-2)), 0, 4)))
	ae = a0
E:
	Fn66129(m, f+16, h+16, ae)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(f))+8)) = a2 | 2
	F = *I(p.Add(a, v(u(f))+4))
	if F&1 == 0 {
		af = F
		goto F
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(F&-2)), 0, 4)))
	af = a3
F:
	Fn66129(m, f+20, h+28, af)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = a5
	a6 = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(f))+8)) = a6 | 4
	ag = *I(p.Add(a, v(u(h))+4))
	if ag == 0 {
		goto G
	}
	G = ag
H:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if ah != 0 {
		G = ah
		goto H
	}
	h = G
	goto d
G:
	H = h
I:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if base.B2i32(H == a7) == 0 {
		H = K
		goto I
	}
	h = K
	goto d
}
func Fn45993(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ai, d, b, aj, ak, q, U, al, r, V, e, W, s, am, an, ao i
	var X, g, ap, t, w, aq, ar, x, Y, l, Z, y, aa, z, as, A i
	var C, at, D, E, au, av, aw, ax, ay, c, az, aA, F, ab, aB, G i
	var ac, f, ad, H, aC, aD, aE, ae, h, aF, K, L, aG, aH, N, af i
	var n, ag, O, ah, P, aI, Q, R, aJ, S, T, aK, aL, aM, aN, aO i
	var aP, aQ, aR, aS i
	var o, aT, aU j
	_, _, _, _, _, _ = au, ax, aK, aN, aP, aR
	ai = m.G0
	d = ai - 32
	m.G0 = d
	if 4 < u(l1) {
		goto b
	}
	o = base.I64_extend_i32_u(l1 + 10442)
	if l2 == 0 {
		goto k
	}
	b = Fn9626(m, d+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = 0
	U = Fn64572(m, ak, 65536, q, q)
	a = m.M
	if U == q {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = 2
l:
	al = *I(p.Add(a, u(b)))
	r = 0
	V = Fn64572(m, al, 2, r, r)
	a = m.M
	if V == r {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = o
m:
	e = 47
n:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[44]))), 0, 1))))
	if W == 47 {
		goto e
	}
	if W == 92 {
		goto e
	}
	e = e + -1
	goto n
b:
	m.G0 = d + 32
	return
o:
	aR = Fn9629(m, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
k:
	c = Fn9626(m, d+16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	F = 0
	ab = Fn64572(m, aA, 65536, F, F)
	a = m.M
	if ab == F {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = 2
p:
	aB = *I(p.Add(a, u(c)))
	G = 0
	ac = Fn64572(m, aB, 2, G, G)
	a = m.M
	if ac == G {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = o
q:
	f = 47
r:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[44]))), 0, 1))))
	if ad == 47 {
		goto f
	}
	if ad == 92 {
		goto f
	}
	f = f + -1
	goto r
a:
	return
e:
	s = 0
	if j(1)<<(uint(base.I64_extend_i32_u(e+-3))%64)&620627099648 == 0 {
		g = s
		goto c
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[45]))), 0, 1))))
	if am != 112 {
		g = s
		goto c
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[46]))), 0, 1))))
	if an != 108 {
		g = s
		goto c
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[47]))), 0, 1))))
	if ao == 95 {
		goto s
	}
	X = 0
t:
	g = X
c:
	if g == 0 {
		goto g
	}
	ap = *I(p.Add(a, u(b)))
	t = 0
	w = Fn64572(m, ap, 512, t, t)
	a = m.M
	if w == t {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = g
	aq = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = aq
g:
	ar = *I(p.Add(a, u(b)))
	x = 0
	Y = Fn64572(m, ar, 128, x, x)
	a = m.M
	if Y == x {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = 62
u:
	l = 43
v:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[47]))), 0, 1))))
	if Z == 47 {
		goto h
	}
	if Z == 92 {
		goto h
	}
	y = -1
	aa = l + y
	if aa != y {
		l = aa
		goto v
	}
	z = y
w:
	as = *I(p.Add(a, u(b)))
	A = 0
	C = Fn64572(m, as, 64, A, A)
	a = m.M
	if C == A {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 42 - z
	*I(p.Add(a, u(C))) = z + 508350
x:
	at = *I(p.Add(a, u(b)))
	D = 0
	E = Fn64572(m, at, 256, D, D)
	a = m.M
	if E == D {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = 18
	*I(p.Add(a, u(E))) = 350198
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = l2
	au = Fn9627(m, b, o, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto z
	}
	goto o
s:
	X = 305676
	goto t
z:
	aw = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ax = Fn9629(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
h:
	z = l
	goto w
f:
	H = 0
	if j(1)<<(uint(base.I64_extend_i32_u(f+-3))%64)&620627099648 == 0 {
		h = H
		goto d
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[45]))), 0, 1))))
	if aC != 112 {
		h = H
		goto d
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[46]))), 0, 1))))
	if aD != 108 {
		h = H
		goto d
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[47]))), 0, 1))))
	if aE == 95 {
		goto A
	}
	ae = 0
B:
	h = ae
d:
	if h == 0 {
		goto i
	}
	aF = *I(p.Add(a, u(c)))
	K = 0
	L = Fn64572(m, aF, 512, K, K)
	a = m.M
	if L == K {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = h
	aG = Fn9478(m, h)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = aG
i:
	aH = *I(p.Add(a, u(c)))
	N = 0
	af = Fn64572(m, aH, 128, N, N)
	a = m.M
	if af == N {
		goto C
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = 64
C:
	n = 43
D:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[47]))), 0, 1))))
	if ag == 47 {
		goto j
	}
	if ag == 92 {
		goto j
	}
	O = -1
	ah = n + O
	if ah != O {
		n = ah
		goto D
	}
	P = O
E:
	aI = *I(p.Add(a, u(c)))
	Q = 0
	R = Fn64572(m, aI, 64, Q, Q)
	a = m.M
	if R == Q {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = 42 - P
	*I(p.Add(a, u(R))) = P + 508350
F:
	aJ = *I(p.Add(a, u(c)))
	S = 0
	T = Fn64572(m, aJ, 256, S, S)
	a = m.M
	if T == S {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = 18
	*I(p.Add(a, u(T))) = 350198
G:
	aK = Fn9627(m, c, o, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto H
	}
	aP = Fn9629(m, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
A:
	ae = 305676
	goto B
H:
	aM = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aN = Fn9629(m, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto a
j:
	P = n
	goto E
}
func Fn46391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, b, A, B, C, D, E, F, G, H, K, h, k, L, N, O i
	var P, Q, R, e, T, U, V, l, W, q, X, Y, Z, aa, r, ab i
	var ac, ad, ae, af, ag, c, ah, ai, aj, ak, al, am, an, ao, s, ap i
	var f, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, t, aC, g i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, w i
	var aS, n, x, aT, y, d, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 i
	var a4, a5, o, a6, a7 i
	var a8, a9, ba, bb, bc, bd, be, bf, bg j
	_, _, _, _, _, _ = E, X, af, al, aG, aQ
	z = m.G0
	b = z - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 60, 4)))
	a8 = m.T0[B].(func(*base.Module, i) j)(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if a8 != 1 {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, 0, 14840756, 4)))
	E = Fn23156(m, b+8, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	w = 0
	aS = *I(p.Add(a, v(u(b))+12))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if n < w {
		goto g
	}
	x = n
h:
	if x == 0 {
		o = w
		goto d
	}
	aT = *I(p.Add(a, v(u(b))+8))
	if n < 0 {
		goto i
	}
	y = b + 8
j:
	d = Fn9646(m, b+32, y)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn22158(m, b+24, l2, d, d)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto k
	}
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < a3 {
		goto l
	}
	a4 = *I(p.Add(a, u(d)))
	a5 = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, a4, a5&2147483647)
	a = m.M
l:
	o = 0
d:
	a6 = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < a6 {
		goto m
	}
	a7 = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, a7)
	a = m.M
m:
	m.G0 = b + 80
	return o
a:
	a0 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < a1 {
		goto n
	}
	a2 = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, a2)
	a = m.M
n:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
e:
	return 0
f:
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 60, 4)))
	a9 = m.T0[H].(func(*base.Module, i) j)(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if a9 == -1 {
		goto o
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = h
	k = 0
	base.MemoryFill(m, b+36, i(0), i(40))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 184, 4)))
	*I(p.Add(a, v(u(h))+184)) = b + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = L
	N = *I(p.Add(a, u(l1)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 60, 4)))
	ba = m.T0[O].(func(*base.Module, i) j)(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		c = k
		goto b
	}
	Q = Fn46966(m, h, ba, b+24)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		c = k
		goto b
	}
	if Q != 0 {
		q = k
		goto p
	}
	e = *I(p.Add(a, v(u(b))+24))
	if e != 0 {
		goto q
	}
	T = *I(p.Add(a, u(l1)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 60, 4)))
	bb = m.T0[U].(func(*base.Module, i) j)(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		c = k
		goto b
	}
	l = 0
	*J(p.Add(a, u(b))) = bb
	Fn52178(m, 3508, l, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		c = l
		goto b
	}
	q = l
p:
	X = Fn46843(m, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		c = q
		goto b
	}
	o = 1
	goto d
r:
	aN = *I(p.Add(a, u(e)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 8, 4)))
	m.T0[aO].(func(*base.Module, i))(m, e)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto e
	}
	aQ = Fn46843(m, b+32)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto c
o:
	an = *I(p.Add(a, u(l1)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 28, 4)))
	s = m.T0[ao].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	f = Fn11138(m, b+32, 439765)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 40, 4)))
	at = m.T0[as].(func(*base.Module, i, i) i)(m, s, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto s
	}
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ay {
		goto t
	}
	az = *I(p.Add(a, u(f)))
	Fn9058(m, az)
	a = m.M
t:
	if at == 0 {
		goto c
	}
	aA = *I(p.Add(a, u(l1)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 28, 4)))
	t = m.T0[aB].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	g = Fn11138(m, b+32, 439765)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 52, 4)))
	aG = m.T0[aF].(func(*base.Module, i, i, i) i)(m, t, g, b+8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto u
	}
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aL {
		goto c
	}
	aM = *I(p.Add(a, u(g)))
	Fn9058(m, aM)
	a = m.M
	goto c
b:
	ah = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if c == 0 {
		goto v
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	m.T0[aj].(func(*base.Module, i))(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto e
	}
v:
	al = Fn46843(m, b+32)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
q:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+-48)), 0, 4)))
	r = e + aa
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 20, 4)))
	ad = m.T0[ac].(func(*base.Module, i) i)(m, r)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		c = e
		goto b
	}
	af = Fn12400(m, b+8, ad)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		c = e
		goto b
	}
	goto r
s:
	av = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aw {
		goto w
	}
	ax = *I(p.Add(a, u(f)))
	Fn9058(m, ax)
	a = m.M
w:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto a
u:
	aI = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aJ {
		goto x
	}
	aK = *I(p.Add(a, u(g)))
	Fn9058(m, aK)
	a = m.M
x:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto a
g:
	x = aS
	goto h
i:
	y = aT
	goto j
k:
	aW = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aX {
		goto y
	}
	aY = *I(p.Add(a, u(d)))
	aZ = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aY, aZ&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto a
}
func Fn48087(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, s, c, x, y, z, A, e, B, f, C, t, D, E, F i
	var G, H, K, L, N, O, P, Q, g, R, h, T, U, V, W, X i
	var Y, Z, aa, ab, ac, ad, ae, k, af, l, ag, ah, ai, aj, ak, al i
	var am, an, ao, ap, aq, ar, n, as, o, at, au, av, aw, ax, ay, az i
	var aA, aB, aC, aD, aE, q, aF, aG, aH, aI, aJ, aK, aL, d, aM, aN i
	var aO, aP, aQ, aR, aS, aT i
	var r, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 j
	_ = z
	w = m.G0
	b = w - 32
	m.G0 = b
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = r
	*I(p.Add(a, v(u(l0))+4)) = 11028624
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	*I(p.Add(a, v(u(l0))+20)) = l0 + 24
	*I(p.Add(a, v(u(l0))+32)) = l0 + 36
	s = l0 + 44
	base.MemoryFill(m, s, i(0), i(38))
	*I(p.Add(a, u(l0))) = 11030088
	c = l0 + 4
	x = Fn46601(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn12400(m, l0+8, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = Fn11138(m, b+20, 930166)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = Fn11138(m, b+8, 930166)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	t = 0
	Fn48023(m, c, t, e, f, t)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto f
	}
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < N {
		goto g
	}
	O = *I(p.Add(a, u(f)))
	Fn9058(m, O)
	a = m.M
g:
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < P {
		goto h
	}
	Q = *I(p.Add(a, u(e)))
	Fn9058(m, Q)
	a = m.M
h:
	g = Fn11138(m, b+20, 768225)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = Fn11138(m, b+8, 768225)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	Fn48023(m, c, 1, g, h, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto i
	}
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ab {
		goto j
	}
	ac = *I(p.Add(a, u(h)))
	Fn9058(m, ac)
	a = m.M
j:
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ad {
		goto k
	}
	ae = *I(p.Add(a, u(g)))
	Fn9058(m, ae)
	a = m.M
k:
	k = Fn11138(m, b+20, 780104)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	l = Fn11138(m, b+8, 1554332)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	Fn48023(m, c, 2, k, l, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto l
	}
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < ao {
		goto m
	}
	ap = *I(p.Add(a, u(l)))
	Fn9058(m, ap)
	a = m.M
m:
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aq {
		goto n
	}
	ar = *I(p.Add(a, u(k)))
	Fn9058(m, ar)
	a = m.M
n:
	n = Fn11138(m, b+20, 750930)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	o = Fn11138(m, b+8, 1554684)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto e
	}
	Fn48023(m, c, 3, n, o, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto o
	}
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aB {
		goto p
	}
	aC = *I(p.Add(a, u(o)))
	Fn9058(m, aC)
	a = m.M
p:
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aD {
		goto q
	}
	aE = *I(p.Add(a, u(n)))
	Fn9058(m, aE)
	a = m.M
q:
	q = Fn11138(m, b+20, 150601)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn25388(m, s, q)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto r
	}
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aS {
		goto s
	}
	aT = *I(p.Add(a, u(q)))
	Fn9058(m, aT)
	a = m.M
s:
	m.G0 = b + 32
	return l0
a:
	aK = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11030136
	aL = m.G0
	d = aL - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11028624
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < aM {
		goto t
	}
	aN = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, aN)
	a = m.M
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l0 + 56
	Fn23093(m, d+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + 44
	Fn23093(m, d+12)
	a = m.M
	aO = *I(p.Add(a, v(u(c))+32))
	Fn46651(m, l0+32, aO)
	a = m.M
	aP = *I(p.Add(a, v(u(c))+20))
	Fn46652(m, l0+20, aP)
	a = m.M
	*I(p.Add(a, u(c))) = 11028864
	aQ = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < aQ {
		goto u
	}
	aR = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, aR)
	a = m.M
u:
	m.G0 = d + 16
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	return 0
b:
	H = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < K {
		goto v
	}
	L = *I(p.Add(a, u(e)))
	Fn9058(m, L)
	a = m.M
v:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto a
f:
	E = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < F {
		goto w
	}
	G = *I(p.Add(a, u(f)))
	Fn9058(m, G)
	a = m.M
w:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto b
c:
	Y = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < Z {
		goto x
	}
	aa = *I(p.Add(a, u(g)))
	Fn9058(m, aa)
	a = m.M
x:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto a
i:
	V = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < W {
		goto y
	}
	X = *I(p.Add(a, u(h)))
	Fn9058(m, X)
	a = m.M
y:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto c
d:
	al = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < am {
		goto z
	}
	an = *I(p.Add(a, u(k)))
	Fn9058(m, an)
	a = m.M
z:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto a
l:
	ai = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aj {
		goto A
	}
	ak = *I(p.Add(a, u(l)))
	Fn9058(m, ak)
	a = m.M
A:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto d
e:
	ay = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < az {
		goto B
	}
	aA = *I(p.Add(a, u(n)))
	Fn9058(m, aA)
	a = m.M
B:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto a
o:
	av = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aw {
		goto C
	}
	ax = *I(p.Add(a, u(o)))
	Fn9058(m, ax)
	a = m.M
C:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto e
r:
	aH = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aI {
		goto D
	}
	aJ = *I(p.Add(a, u(q)))
	Fn9058(m, aJ)
	a = m.M
D:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
}
func Fn51912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, af, c, L, ag, N, O, ah, ai, aj, P, ak, Q, al, R, S i
	var n, T, am, U, r, s, an, V, W, e, ao, ap, t, X, aq, w i
	var Y, f, Z, x, ar, as, at, aa, l, au, y, z, av, aw, A, ab i
	var o, ac, C, ad, D, ax, E, F, ay, G, K, az, aA, aB, aC, aD i
	var aE, aF, aG, aH, aI, aJ, q, aK, aL i
	var g, ae, aM, aN j
	_, _, _, _, _ = aA, aD, aG, aI, aK
	d = 0
	af = m.G0
	c = af - 704
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 1))) = b(d)
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+648)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+656)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = g
	*J(p.Add(a, v(u(c))+48)) = 8796093024256
	L = 18399584
	*I(p.Add(a, v(u(c))+44)) = L
	*I(p.Add(a, v(u(c))+40)) = L
	*J(p.Add(a, v(u(c))+32)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = d
	*I(p.Add(a, v(u(c))+68)) = 4192
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 640, 8))) = g
	*I(p.Add(a, v(u(c))+632)) = d
	*I(p.Add(a, v(u(c))+104)) = d
	*B(p.Add(a, v(u(c))+102)) = b(d)
	*H(p.Add(a, v(u(c))+100)) = h(d)
	*I(p.Add(a, v(u(c))+88)) = 14814388
	*I(p.Add(a, v(u(c))+92)) = c + 88
	*I(p.Add(a, base.MemoryEA(m, v(u(c+672)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 684, 4))) = d
	*J(p.Add(a, v(u(c))+676)) = 1
	*I(p.Add(a, v(u(c))+84)) = d
	*I(p.Add(a, v(u(c))+76)) = d
	*I(p.Add(a, v(u(c))+80)) = c + 84
	*J(p.Add(a, v(u(c))+664)) = g
	*I(p.Add(a, v(u(c))+620)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 692, 8))) = g
	*B(p.Add(a, v(u(c))+108)) = b(d)
	*I(p.Add(a, v(u(c))+688)) = l0
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	N = Fn9478(m, l1)
	a = m.M
	O = Fn52155(m, ag, l1, N)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = 10271696
	if O != 0 {
		goto i
	}
	ae = 0
j:
	*J(p.Add(a, v(u(c))+20)) = ae | base.I64_extend_i32_u(O)
	ai = Fn25018(m, c+32, c+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	P = 0
	if ai == P {
		q = P
		goto b
	}
	ak = 0
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18389944, 4)))
	al = *I(p.Add(a, v(u(c))+632))
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18389948, 4)))
	S = (R - Q) >> 2
	if S == ak {
		goto e
	}
	n = Q
	T = S
k:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if am != al {
		goto l
	}
	r = n
m:
	if r != 0 {
		goto n
	}
	s = R
o:
	an = 0
	V = *I(p.Add(a, k[48]))
	W = base.B2i32(s == V)
	if l2 == an {
		q = W
		goto b
	}
	if s != V {
		q = W
		goto b
	}
	e = Fn9626(m, c+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = 0
	X = Fn64572(m, ap, 65536, t, t)
	a = m.M
	if X == t {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = 1
p:
	aq = *I(p.Add(a, u(e)))
	w = 0
	Y = Fn64572(m, aq, 2, w, w)
	a = m.M
	if Y == w {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = 13178
q:
	f = 46
r:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[49]))), 0, 1))))
	if Z == 47 {
		goto f
	}
	if Z == 92 {
		goto f
	}
	f = f + -1
	goto r
b:
	aK = Fn25010(m, c+32)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	m.G0 = c + 704
	return q
s:
	aI = Fn9629(m, e)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	q = 1
	goto b
a:
	aF = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aG = Fn25010(m, c+32)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
c:
	return 0
i:
	ae = base.I64_extend_i32_u(N) << 32
	goto j
e:
	r = 0
	goto m
l:
	U = T + -1
	if U != 0 {
		n = n + 4
		T = U
		goto k
	}
	goto e
n:
	s = r
	goto o
f:
	x = 0
	if j(1)<<(uint(base.I64_extend_i32_u(f+-3))%64)&309506080768 == 0 {
		l = x
		goto d
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[50]))), 0, 1))))
	if ar != 112 {
		l = x
		goto d
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[51]))), 0, 1))))
	if as != 108 {
		l = x
		goto d
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[52]))), 0, 1))))
	if at == 95 {
		goto t
	}
	aa = 0
u:
	l = aa
d:
	if l == 0 {
		goto g
	}
	au = *I(p.Add(a, u(e)))
	y = 0
	z = Fn64572(m, au, 512, y, y)
	a = m.M
	if z == y {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = l
	av = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = av
g:
	aw = *I(p.Add(a, u(e)))
	A = 0
	ab = Fn64572(m, aw, 128, A, A)
	a = m.M
	if ab == A {
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = 493
v:
	o = 42
w:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[52]))), 0, 1))))
	if ac == 47 {
		goto h
	}
	if ac == 92 {
		goto h
	}
	C = -1
	ad = o + C
	if ad != C {
		o = ad
		goto w
	}
	D = C
x:
	ax = *I(p.Add(a, u(e)))
	E = 0
	F = Fn64572(m, ax, 64, E, E)
	a = m.M
	if F == E {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 41 - D
	*I(p.Add(a, u(F))) = D + 507855
y:
	ay = *I(p.Add(a, u(e)))
	G = 0
	K = Fn64572(m, ay, 256, G, G)
	a = m.M
	if K == G {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = 24
	*I(p.Add(a, u(K))) = 372807
z:
	az = *I(p.Add(a, v(u(c))+632))
	*I(p.Add(a, v(u(c))+8)) = c + 108
	*I(p.Add(a, v(u(c))+4)) = az
	*I(p.Add(a, u(c))) = l1
	aA = Fn9627(m, e, 13178, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto A
	}
	goto s
t:
	aa = 305676
	goto u
A:
	aC = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aD = Fn9629(m, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto a
h:
	D = o
	goto x
}
func Fn52009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, c, ai, aj, e, ak, x, al, am, y, an, ao, f, ap, z, aq i
	var q, A, ar, C, as, D, at, au, E, t, av, aw, ax, F, ay, az i
	var G, K, aA, aB, L, aC, aD, g, aE, N, aF, r, O, aG, P, aH i
	var Q, aI, aJ, R, w, aK, aL, aM, T, aN, aO, V, W, X, d, Y i
	var s, Z, aP, l, aa, n, ab, ac, aQ, aR, ad, ae, aS, aT, aU, af i
	var o, ag i
	var aV, aW, aX, aY j
	_ = aR
	ah = m.G0
	c = ah - 544
	m.G0 = c
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18398240), 4)))))
	if ai == -1 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c), 16, 20))) = 22515
	*I(p.Add(a, base.MemoryEA32(m, u(c), 540, 544))) = c + 16
	Fn7918(m, 18398240, c+540, 22516)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
i:
	e = Fn65209(m, c+540, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	if l1&32 == 0 {
		goto j
	}
	x = *I(p.Add(a, base.MemoryEA32(m, 0, 23988284, 23988288)))
	al = Fn65231(m, x+52, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	y = Fn65226(m, x, al, l2, l3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if y != 0 {
		o = y
		goto b
	}
	ao = *I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4)))
	f = Fn9646(m, c+16, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	z = 0
	aq = *I(p.Add(a, base.MemoryEA32(m, u(f), 4, 8)))
	q = i(*S(p.Add(a, base.MemoryEA32(m, u(f), 11, 12))))
	if q < z {
		goto k
	}
	A = q
l:
	if A != 4 {
		D = z
		goto m
	}
	ar = *I(p.Add(a, u(f)))
	if q < 0 {
		goto n
	}
	C = f
o:
	as = *I(p.Add(a, base.MemoryEA32(m, u(C), 0, 4)))
	D = base.B2i32(as == 946238581)
m:
	if -1 < q {
		goto p
	}
	at = *I(p.Add(a, u(f)))
	au = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, at, au&2147483647)
	a = m.M
p:
	if D == 0 {
		goto e
	}
	E = *I(p.Add(a, k[53]))
	t = Fn65210(m, c+16, 1057771, 7)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn65231(m, E+52, t)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto f
	}
	F = Fn65226(m, E, aw, l2, l3)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto f
	}
	X = *I(p.Add(a, base.MemoryEA32(m, u(t), 0, 4)))
	if X == 0 {
		d = F
		goto c
	}
	Fn9016(m, X)
	a = m.M
	d = F
c:
	if l2&16 == 0 {
		o = d
		goto b
	}
	if d != 0 {
		o = d
		goto b
	}
	Y = 16
	s = c + Y
	Z = 0
	aP = m.G0
	l = aP - Y
	m.G0 = l
	aa = *I(p.Add(a, base.MemoryEA32(m, 0, 18390044, 18390048)))
	if aa == Z {
		goto q
	}
	n = Z
r:
	ab = s + n
	if n == 511 {
		goto s
	}
	ac = i(*B(p.Add(a, base.MemoryEA32(m, u(aa+n), 0, 1))))
	*B(p.Add(a, base.MemoryEA32(m, u(ab), 0, 1))) = b(ac)
	if ac != 0 {
		n = n + 1
		goto r
	}
g:
	ad = Fn52068(m, s, s, 0)
	a = m.M
	m.G0 = l + 16
	ae = 0
	aS = i(*H(p.Add(a, k[54])))
	*H(p.Add(a, base.MemoryEA32(m, u(ad+8), 0, 2))) = h(aS)
	aX = *J(p.Add(a, k[55]))
	*J(p.Add(a, base.MemoryEA32(m, u(ad), 0, 8))) = aX
	*I(p.Add(a, base.MemoryEA32(m, u(c), 0, 4))) = l0
	*I(p.Add(a, base.MemoryEA32(m, u(c), 4, 8))) = c + 16
	Fn52178(m, 22, ae, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	o = ae
b:
	ag = *I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4)))
	if ag != 0 {
		Fn9016(m, ag)
		a = m.M
	}
	m.G0 = c + 544
	return o
d:
	return 0
a:
	aU = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = *I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4)))
	if af != 0 {
		Fn9016(m, af)
		a = m.M
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto d
e:
	d = 0
	goto c
j:
	if l1&16 == 0 {
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA32(m, 0, 23988284, 23988288)))
	aA = Fn65231(m, K+72, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	L = Fn65226(m, K, aA, l2, l3)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if L != 0 {
		o = L
		goto b
	}
	aD = *I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4)))
	g = Fn9646(m, c+16, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	N = 0
	aF = *I(p.Add(a, base.MemoryEA32(m, u(g), 4, 8)))
	r = i(*S(p.Add(a, base.MemoryEA32(m, u(g), 11, 12))))
	if r < N {
		goto t
	}
	O = r
u:
	if O != 4 {
		Q = N
		goto v
	}
	aG = *I(p.Add(a, u(g)))
	if r < 0 {
		goto w
	}
	P = g
x:
	aH = *I(p.Add(a, base.MemoryEA32(m, u(P), 0, 4)))
	Q = base.B2i32(aH == 946238581)
v:
	if -1 < r {
		goto y
	}
	aI = *I(p.Add(a, u(g)))
	aJ = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
y:
	if Q == 0 {
		goto e
	}
	R = *I(p.Add(a, k[53]))
	w = Fn65210(m, c+16, 1057771, 7)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn65231(m, R+72, w)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto h
	}
	T = Fn65226(m, R, aL, l2, l3)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto h
	}
	W = *I(p.Add(a, base.MemoryEA32(m, u(w), 0, 4)))
	if W == 0 {
		d = T
		goto c
	}
	Fn9016(m, W)
	a = m.M
	d = T
	goto c
k:
	A = aq
	goto l
n:
	C = ar
	goto o
f:
	az = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	G = *I(p.Add(a, base.MemoryEA32(m, u(t), 0, 4)))
	if G != 0 {
		Fn9016(m, G)
		a = m.M
	}
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto a
t:
	O = aF
	goto u
w:
	P = aG
	goto x
h:
	aO = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = *I(p.Add(a, base.MemoryEA32(m, u(w), 0, 4)))
	if V != 0 {
		Fn9016(m, V)
		a = m.M
	}
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto a
q:
	*I(p.Add(a, base.MemoryEA32(m, u(l), 8, 12))) = 0
	*I(p.Add(a, v(u(l))+4)) = 1089362
	*I(p.Add(a, u(l))) = 1089853
	aR = Fn52296(m, s, 388203, l)
	a = m.M
	goto g
s:
	aQ = 0
	*B(p.Add(a, base.MemoryEA32(m, u(ab), 0, 1))) = b(aQ)
	goto g
}
func Fn52205(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, y, ap, aq, ar, O, as, at, h, au, P, av, aw, ax, ay, az i
	var d, e, z, Q, aA, aB, R, S, aC, aD, aE, aF, T, U, aG, l i
	var aH, aI, aJ, aK, aL, aM, aN, aO, c, b, k, V, aP, aQ, W, X i
	var aR, aS, aT, aU, Y, Z, aV, n, aW, aX, aY, aZ, a0, a1, a2, a3 i
	var A, a4, a5, a6, a7, a8, a9, aa, ba, bb, bc, bd, ab, ac, be, ad i
	var ae, bf, bg, af, ag, ah, B, o, C, D, E, F, G, H, bh, bi i
	var bj, s, K, ai, bk, bl, L, aj, ak, al, am, f i
	var bm, bn, bo, bp, bq, br, t, bs, bt, bu, an, bv, bw, bx, q, by j
	var bz, bA, bB, bC, bD, bE, bF, bG, ao, bH, bI, bJ, r, bK, bL, bM j
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, w, bW, bX, N, bY, bZ, x j
	var b0, b1, b2, b3 j
	g = 1
	switch (l1 - l0) >> 3 {
	case 0, 1:
		f = g
		goto a
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	default:
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ac = *I(p.Add(a, u(l0)))
	be = Fn9471(m, ab, ac)
	a = m.M
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ae = Fn9471(m, ad, ab)
	a = m.M
	if be < 0 {
		goto m
	}
	if -1 < ae {
		goto b
	}
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	bY = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+16)) = bY
	*J(p.Add(a, v(u(l0))+8)) = N
	bf = Fn9471(m, base.I32_wrap_i64(N), ac)
	a = m.M
	if -1 < bf {
		goto b
	}
	bZ = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(l0))+8)) = bZ
	*J(p.Add(a, u(l0))) = N
b:
	af = l0 + 24
	if af == l1 {
		f = g
		goto a
	}
	ag = 0
	B = l0 + 16
	C = af
	E = ag
	G = ag
	ah = B
	o = C
	D = E
	F = G
n:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bi = Fn9471(m, H, bh)
	a = m.M
	if -1 < bi {
		ak = F
		goto g
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	s = D
o:
	K = l0 + s
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(K+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(K+24)), 0, 8))) = b3
	if s != -16 {
		goto p
	}
	L = l0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = bj
	*I(p.Add(a, u(L))) = H
	aj = F + 1
	if aj != 8 {
		ak = aj
		goto g
	}
	return base.B2i32(o+8 == l1)
a:
	return f
l:
	c = l0 + 8
	b = l0 + 16
	k = l0 + 24
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aQ = Fn9471(m, V, aP)
	a = m.M
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	X = Fn9471(m, W, V)
	a = m.M
	if aQ < 0 {
		goto r
	}
	if -1 < X {
		n = W
		goto c
	}
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(c))) = bH
	*J(p.Add(a, u(b))) = ao
	aR = *I(p.Add(a, u(c)))
	aS = *I(p.Add(a, u(l0)))
	aT = Fn9471(m, aR, aS)
	a = m.M
	if aT <= -1 {
		goto s
	}
	n = base.I32_wrap_i64(ao)
c:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aX = Fn9471(m, aW, n)
	a = m.M
	if -1 < aX {
		goto e
	}
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(b))) = bO
	*J(p.Add(a, u(k))) = bN
	aY = *I(p.Add(a, u(b)))
	aZ = *I(p.Add(a, u(c)))
	a0 = Fn9471(m, aY, aZ)
	a = m.M
	if -1 < a0 {
		goto e
	}
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	bQ = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(c))) = bQ
	*J(p.Add(a, u(b))) = bP
	a1 = *I(p.Add(a, u(c)))
	a2 = *I(p.Add(a, u(l0)))
	a3 = Fn9471(m, a1, a2)
	a = m.M
	if -1 < a3 {
		goto e
	}
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bS = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(l0))) = bS
	*J(p.Add(a, u(c))) = bR
e:
	A = l1 + -8
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	a6 = Fn9471(m, a4, a5)
	a = m.M
	if -1 < a6 {
		f = g
		goto a
	}
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, u(k))) = bU
	*J(p.Add(a, u(A))) = bT
	a7 = *I(p.Add(a, u(k)))
	a8 = *I(p.Add(a, u(b)))
	a9 = Fn9471(m, a7, a8)
	a = m.M
	if -1 < a9 {
		f = g
		goto a
	}
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	w = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(b))) = w
	*J(p.Add(a, u(k))) = bV
	aa = base.I32_wrap_i64(w)
	ba = *I(p.Add(a, u(c)))
	bb = Fn9471(m, aa, ba)
	a = m.M
	if -1 < bb {
		f = g
		goto a
	}
	bW = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+16)) = bW
	*J(p.Add(a, v(u(l0))+8)) = w
	bc = *I(p.Add(a, u(l0)))
	bd = Fn9471(m, aa, bc)
	a = m.M
	if -1 < bd {
		f = g
		goto a
	}
	bX = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(l0))+8)) = bX
	*J(p.Add(a, u(l0))) = w
	return 1
k:
	d = l0 + 8
	e = l0 + 16
	z = l1 + -8
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aB = Fn9471(m, Q, aA)
	a = m.M
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	S = Fn9471(m, R, Q)
	a = m.M
	if aB < 0 {
		goto t
	}
	if -1 < S {
		l = R
		goto d
	}
	an = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(d))) = bv
	*J(p.Add(a, u(e))) = an
	aC = *I(p.Add(a, u(d)))
	aD = *I(p.Add(a, u(l0)))
	aE = Fn9471(m, aC, aD)
	a = m.M
	if aE <= -1 {
		goto u
	}
	l = base.I32_wrap_i64(an)
d:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aI = Fn9471(m, aH, l)
	a = m.M
	if -1 < aI {
		goto f
	}
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, u(e))) = bC
	*J(p.Add(a, u(z))) = bB
	aJ = *I(p.Add(a, u(e)))
	aK = *I(p.Add(a, u(d)))
	aL = Fn9471(m, aJ, aK)
	a = m.M
	if -1 < aL {
		goto f
	}
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	bE = *J(p.Add(a, u(e)))
	*J(p.Add(a, u(d))) = bE
	*J(p.Add(a, u(e))) = bD
	aM = *I(p.Add(a, u(d)))
	aN = *I(p.Add(a, u(l0)))
	aO = Fn9471(m, aM, aN)
	a = m.M
	if -1 < aO {
		goto f
	}
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bG = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(l0))) = bG
	*J(p.Add(a, u(d))) = bF
f:
	return 1
j:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	as = *I(p.Add(a, u(l0)))
	at = Fn9471(m, O, as)
	a = m.M
	h = l1 + -8
	au = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	P = Fn9471(m, au, O)
	a = m.M
	if at < 0 {
		goto v
	}
	if -1 < P {
		f = g
		goto a
	}
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = bp
	*J(p.Add(a, u(h))) = bo
	av = *I(p.Add(a, v(u(l0))+8))
	aw = *I(p.Add(a, u(l0)))
	ax = Fn9471(m, av, aw)
	a = m.M
	if -1 < ax {
		f = g
		goto a
	}
	bq = *J(p.Add(a, v(u(l0))+8))
	br = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(l0))+8)) = br
	*J(p.Add(a, u(l0))) = bq
	return 1
i:
	y = l1 + -8
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ar = Fn9471(m, ap, aq)
	a = m.M
	if -1 < ar {
		f = g
		goto a
	}
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, u(l0))) = bn
	*J(p.Add(a, u(y))) = bm
	return 1
v:
	t = *J(p.Add(a, u(l0)))
	if !(-1 < P) {
		bs = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		*J(p.Add(a, u(l0))) = bs
		*J(p.Add(a, u(h))) = t
		return 1
	}
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = t
	*J(p.Add(a, u(l0))) = bt
	ay = *I(p.Add(a, u(h)))
	az = Fn9471(m, ay, base.I32_wrap_i64(t))
	a = m.M
	if -1 < az {
		f = g
		goto a
	}
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = bu
	*J(p.Add(a, u(h))) = t
	return 1
t:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if -1 < S {
		goto w
	}
	by = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(l0))) = by
	*J(p.Add(a, u(e))) = q
	l = base.I32_wrap_i64(q)
	goto d
u:
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bx = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(l0))) = bx
	*J(p.Add(a, u(d))) = bw
	aF = *I(p.Add(a, u(e)))
	l = aF
	goto d
w:
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, u(l0))) = bz
	*J(p.Add(a, u(d))) = q
	T = *I(p.Add(a, u(e)))
	U = base.I32_wrap_i64(q)
	aG = Fn9471(m, T, U)
	a = m.M
	if -1 < aG {
		l = T
		goto d
	}
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(d))) = bA
	*J(p.Add(a, u(e))) = q
	l = U
	goto d
r:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if -1 < X {
		goto x
	}
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = bK
	*J(p.Add(a, u(b))) = r
	n = base.I32_wrap_i64(r)
	goto c
s:
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bJ = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(l0))) = bJ
	*J(p.Add(a, u(c))) = bI
	aU = *I(p.Add(a, u(b)))
	n = aU
	goto c
x:
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(l0))) = bL
	*J(p.Add(a, u(c))) = r
	Y = *I(p.Add(a, u(b)))
	Z = base.I32_wrap_i64(r)
	aV = Fn9471(m, Y, Z)
	a = m.M
	if -1 < aV {
		n = Y
		goto c
	}
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(c))) = bM
	*J(p.Add(a, u(b))) = r
	n = Z
	goto c
m:
	x = *J(p.Add(a, u(l0)))
	if !(-1 < ae) {
		b0 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		*J(p.Add(a, v(u(l0))+16)) = x
		*J(p.Add(a, u(l0))) = b0
		goto b
	}
	b1 = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+8)) = x
	*J(p.Add(a, u(l0))) = b1
	bg = Fn9471(m, ad, base.I32_wrap_i64(x))
	a = m.M
	if -1 < bg {
		goto b
	}
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = x
	*J(p.Add(a, v(u(l0))+8)) = b2
	goto b
y:
	f = 1
	goto a
g:
	al = 8
	am = o + al
	if am != l1 {
		B = o
		C = am
		E = D + al
		G = ak
		ah = B
		o = C
		D = E
		F = G
		goto n
	}
	goto y
h:
	L = l0 + ai + 24
	goto q
p:
	ai = s + -8
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(K+8)), 0, 4)))
	bl = Fn9471(m, H, bk)
	a = m.M
	if bl < 0 {
		s = ai
		goto o
	}
	goto h
	goto h
}
func Fn52379(m *base.Module, l0 int32) {
	a := m.M
	var aj, b, E, F, c, G, n, ak, H, al, am, an, ao, o, ap, aq i
	var ar, as, K, q, g, r, L, at, au, N, s, e, av, t, aw, ax i
	var ay, O, P, az, aA, aB, Q, aC, R, T, aD, aE, aF, U, h, V i
	var aG, aH, aI, w, W, aJ, aK, X, f, aL, Y, d, k, aM, x, y i
	var Z, aN, aa, l, ab, z, aO, aP, aQ, ac, ad, aR, aS, ae, aT, aU i
	var af, A, ag, aV, aW, aX, aY, aZ, a0, a1, a2, C, D, ah, a3, a4 i
	var a5, a6, ai i
	var a7 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = al, an, ar, at, aw, ay, az, aC, aD, aH, aJ, aP, aR, aT, aV, aX
	_, _, _ = a0, a3, a5
	aj = m.G0
	b = aj - 80
	m.G0 = b
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if E == 0 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, 0, 9720784, 4)))
	c = l0
	G = E
j:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if n == 0 {
		goto f
	}
	if 255 < n {
		goto f
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = n
	if ak != 0 {
		goto k
	}
	H = 1555544
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = H
	al = Fn9414(m, 172961, b+64)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	o = 6
m:
	ap = *I(p.Add(a, u(c)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	if aq == 0 {
		w = o
		goto d
	}
	ar = Fn9414(m, 1409361, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	K = *I(p.Add(a, u(c)))
	q = K
	g = o + K + 2
n:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if r == 95 {
		L = 45
		goto o
	}
	if r == 0 {
		goto p
	}
	L = base.I32_extend8_s(r)
o:
	at = Fn9415(m, L, F)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	N = 1
	q = q + N
	g = g + N
	goto n
e:
	m.G0 = b + 80
	return
f:
	an = Fn9414(m, 1555544, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	o = 2
	goto m
k:
	H = 1553880
	goto l
a:
	return
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if f == 0 {
		goto g
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if aL == 0 {
		goto g
	}
	Y = Fn9478(m, f)
	a = m.M
	if u(Y) < 58 {
		ag = f
		goto q
	}
	d = f
r:
	k = d + 57
s:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if aM == 32 {
		y = k
		goto t
	}
	x = k + -1
	if u(d) < u(x) {
		k = x
		goto s
	}
	y = x
t:
	if y != d {
		l = y
		ab = 1
		goto u
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	aN = base.B2i32(Z == 32)
	if Z == 32 {
		goto v
	}
	aa = 56
w:
	l = d + aa
	ab = aN
u:
	if d == l {
		ad = d
		goto x
	}
	z = d
y:
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	aP = Fn9417(m, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ac = z + 1
	if ac != l {
		z = ac
		goto y
	}
	ad = l
x:
	aR = Fn9417(m, 10)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ae = 22
z:
	aT = Fn9417(m, 32)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	af = ae + -1
	if af != 0 {
		ae = af
		goto z
	}
	A = ad + ab
	if 58 <= u(f+Y-A) {
		d = A
		goto r
	}
	ag = A
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = ag
	aV = Fn9414(m, 202486, b+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
g:
	aX = Fn9417(m, 10)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if aZ&127 != 2 {
		goto c
	}
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	if a7 == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 9359917
	*I(p.Add(a, u(b))) = 22
	a0 = Fn9414(m, 1409195, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, u(c)))
	C = a2
A:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if D == 95 {
		ah = 45
		goto B
	}
	if D == 0 {
		goto C
	}
	ah = base.I32_extend8_s(D)
B:
	a3 = Fn9415(m, ah, F)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	C = C + 1
	goto A
d:
	W = w + -22
D:
	aJ = Fn9417(m, 32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	X = W + 1
	if X != 0 {
		W = X
		goto D
	}
	goto b
p:
	s = *I(p.Add(a, u(c)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if e == 0 {
		goto E
	}
	av = *I(p.Add(a, v(u(c))+24))
	t = av & 127
	if 16 < u(t) {
		goto h
	}
	if i(1)<<(uint(t)%32)&112128 != 0 {
		goto F
	}
	if t != 2 {
		goto h
	}
E:
	aw = Fn9417(m, 32)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	h = g - s + 1
i:
	if u(h) < 23 {
		goto G
	}
	V = *I(p.Add(a, v(u(c))+8))
	if V == 0 {
		goto b
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if aG == 0 {
		goto b
	}
	aH = Fn9417(m, 10)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	w = 0
	goto d
h:
	aC = base.B2i32(e == 1)
	if e == 1 {
		goto H
	}
	R = 9359917
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = R
	if e == 1 {
		goto J
	}
	T = 9359917
K:
	*I(p.Add(a, v(u(b))+32)) = T
	aD = Fn9414(m, 1514043, b+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(c))+28))
	if aF == 1 {
		goto L
	}
	U = 3
M:
	h = U - s + g
	goto i
F:
	ay = base.B2i32(e == 1)
	if e == 1 {
		goto N
	}
	O = 9359917
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = O
	if e == 1 {
		goto P
	}
	P = 9359917
Q:
	*I(p.Add(a, v(u(b))+48)) = P
	az = Fn9414(m, 1514032, b+48)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, v(u(c))+28))
	if aB == 1 {
		goto R
	}
	Q = 6
S:
	h = Q - s + g
	goto i
N:
	O = 747386
	goto O
P:
	P = 747484
	goto Q
R:
	Q = 8
	goto S
H:
	R = 747386
	goto I
J:
	T = 747484
	goto K
L:
	U = 5
	goto M
G:
	if h == 22 {
		goto b
	}
	w = h
	goto d
v:
	aa = 0
	goto w
c:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if ai != 0 {
		c = c + 72
		G = ai
		goto j
	}
	goto e
C:
	a5 = Fn9419(m, 1455409)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn53147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, c, K, L, N, O, P, e, Q, R, T, U, V, W, X, s i
	var Y, Z, t, aa, ab, w, ac, ad, ae, af, ag, ah, k, ai, aj, ak i
	var x, al, f, am, an, ao, ap, aq, ar, as, at, au, av, g, aw, ax i
	var ay, az, aA, aB, aC, aD, aE, aF, h, aG, aH, aI, aJ, aK, aL, aM i
	var aN, aO, aP, aQ, aR, y, aS, aT, z, aU, aV, o, A, aW, C, aX i
	var aY, q, D, aZ, a0, E, a1, a2, F, r, a3, a4, l, a5, a6, a7 i
	var a8, a9, ba, bb, G, bc, bd, be, bf, bg, bh, bi, bj, n, bk, bl i
	var bm, bn, d i
	var bo, bp, bq, br, bs, bt j
	_, _ = az, aJ
	H = m.G0
	c = H - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = -1
	K = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if K != 0 {
		d = 187
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 72, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	e = Fn11138(m, c+32, 459957)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	R = Fn46405(m, O, e, c+44)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto i
	}
	X = *I(p.Add(a, v(u(c))+44))
	s = -1
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if s < Y {
		goto j
	}
	Z = *I(p.Add(a, u(e)))
	Fn9058(m, Z)
	a = m.M
j:
	t = 197
	if R|base.B2i32(X == s) != 0 {
		d = t
		goto c
	}
	aa = Fn57675(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa != 0 {
		goto k
	}
	w = 0
	Fn52178(m, 3185, w, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	d = 168
c:
	m.G0 = c + 48
	return d
i:
	U = i(m.ExcTag)
	bo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < V {
		goto l
	}
	W = *I(p.Add(a, u(e)))
	Fn9058(m, W)
	a = m.M
l:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(bo)
		m.ExcPending = 1
	}
b:
	return 0
e:
	goto b
k:
	ad = *I(p.Add(a, v(u(c))+44))
	ae = Fn53374(m, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae == 0 {
		d = t
		goto c
	}
	ag = *I(p.Add(a, u(l2)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 60, 4)))
	k = m.T0[ah].(func(*base.Module, i) i)(m, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 64, 4)))
	x = m.T0[ak].(func(*base.Module, i) i)(m, l3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+32)) = 0
	f = Fn11138(m, c+16, 263085)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto d
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 40, 4)))
	ap = m.T0[ao].(func(*base.Module, i, i) i)(m, k, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto m
	}
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < au {
		goto n
	}
	av = *I(p.Add(a, u(f)))
	Fn9058(m, av)
	a = m.M
n:
	if ap == 0 {
		goto f
	}
	g = Fn11138(m, c+16, 263085)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto d
	}
	ax = *I(p.Add(a, u(k)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 52, 4)))
	az = m.T0[ay].(func(*base.Module, i, i, i) i)(m, k, g, c+32)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto o
	}
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aE {
		goto f
	}
	aF = *I(p.Add(a, u(g)))
	Fn9058(m, aF)
	a = m.M
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+16)) = 0
	h = Fn11138(m, c+4, 263085)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 52, 4)))
	aJ = m.T0[aI].(func(*base.Module, i, i, i) i)(m, x, h, c+16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto p
	}
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aO {
		goto q
	}
	aP = *I(p.Add(a, u(h)))
	Fn9058(m, aP)
	a = m.M
q:
	aQ = *I(p.Add(a, v(u(c))+16))
	aR = i(*S(p.Add(a, v(u(c))+27)))
	if aR < 0 {
		goto r
	}
	y = c + 16
s:
	aS = Fn52809(m, y)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 10 {
		goto t
	}
	z = 0
	Fn52178(m, 3184, z, z)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	n = 168
g:
	bk = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < bk {
		goto u
	}
	bl = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, bl)
	a = m.M
u:
	bm = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < bm {
		d = n
		goto c
	}
	bn = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, bn)
	a = m.M
	d = n
	goto c
d:
	bh = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < bi {
		goto v
	}
	bj = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, bj)
	a = m.M
v:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bt)
		m.ExcPending = 1
	}
	goto b
m:
	ar = i(m.ExcTag)
	bp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < as {
		goto w
	}
	at = *I(p.Add(a, u(f)))
	Fn9058(m, at)
	a = m.M
w:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(bp)
		m.ExcPending = 1
	}
	goto d
o:
	aB = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aC {
		goto x
	}
	aD = *I(p.Add(a, u(g)))
	Fn9058(m, aD)
	a = m.M
x:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
	goto d
y:
	n = bc
	goto g
a:
	be = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < bf {
		goto z
	}
	bg = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, bg)
	a = m.M
z:
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(bs)
		m.ExcPending = 1
	}
	goto d
p:
	aL = i(m.ExcTag)
	br = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aM {
		goto A
	}
	aN = *I(p.Add(a, u(h)))
	Fn9058(m, aN)
	a = m.M
A:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(br)
		m.ExcPending = 1
	}
	goto a
t:
	aV = *I(p.Add(a, v(u(c))+36))
	o = i(*S(p.Add(a, v(u(c))+43)))
	if o < 0 {
		goto B
	}
	A = o
C:
	if A == 0 {
		q = 1
		goto D
	}
	aW = *I(p.Add(a, v(u(c))+32))
	if o < 0 {
		goto E
	}
	C = c + 32
F:
	aX = Fn52808(m, C)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	q = aX
D:
	D = 0
	aZ = *I(p.Add(a, v(u(c))+16))
	a0 = i(*S(p.Add(a, v(u(c))+27)))
	if a0 < D {
		goto G
	}
	E = c + 16
H:
	a1 = Fn52808(m, E)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	F = a1 ^ 1
	if q != F {
		n = D
		goto g
	}
	r = Fn52812(m, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = m.G0
	l = a4 - 16
	m.G0 = l
	Fn14679(m, l1, 0, l0, l+8)
	a = m.M
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 225, 1))))
	if a5 != 0 {
		goto h
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1442, 1))))
	if a6&24 == 0 {
		goto h
	}
	Fn14679(m, l1, 1, l0, l+8)
	a = m.M
h:
	a7 = 1
	*B(p.Add(a, v(u(r))+225)) = b(a7)
	m.G0 = l + 16
	Fn58918(m, r, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, v(u(c))+44))
	ba = Fn53332(m, l1, a9, q&F, l3)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	G = 0
	bc = Fn52799(m, ba, G, G)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto y
r:
	y = aQ
	goto s
B:
	A = aV
	goto C
E:
	C = aW
	goto F
G:
	E = aZ
	goto H
}
func Fn53352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, aB, d, Q, aC, aD, R, S, x, c, aE, T, aF, aG, U, V i
	var W, l, n, aH, aI, y, X, z, Y, Z, aa, aJ, ab, A, ac, ad i
	var ae, aK, aL, aM, aN, aO, aP, aQ, aR, o, af, e, q, ag, C, aS i
	var D, ah, ai, f, aT, aU, aV, aW, aj, ak, al, am, an, aX, ao, r i
	var g, ap, aq, E, ar, aY, F, as, aZ, a0, a1, at, s, h, au, av i
	var G, aw, a2, H, ax, a3, a4, a5, K, L, ay, N, O, az, a6, t i
	var a7 i
	var P, aA, w, a8, a9, ba, bb, bc j
	_, _, _ = aC, aM, a0
	k = 0
	aB = m.G0
	d = aB - 16
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(k)
	*I(p.Add(a, v(u(l0))+20)) = k
	*I(p.Add(a, v(u(l0))+16)) = l2
	*I(p.Add(a, v(u(l0))+12)) = 11150844
	*I(p.Add(a, v(u(l0))+8)) = k
	*J(p.Add(a, u(l0))) = 0
	base.AtomicStore32_8(m, l0, i(24), k)
	Q = l0 + 12
	aC = Fn53353(m, Q)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = 0
	R = 0
	*B(p.Add(a, v(u(l0))+32)) = b(R)
	*I(p.Add(a, v(u(l0))+28)) = R
	S = l0 + 36
	base.MemoryFill(m, S, i(0), i(72))
	P = 10
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8))) = P
	aA = 0
	*J(p.Add(a, v(u(l0))+144)) = aA
	*J(p.Add(a, v(u(l0))+136)) = P
	*J(p.Add(a, v(u(l0))+128)) = aA
	*J(p.Add(a, v(u(l0))+120)) = P
	if l1 == 0 {
		goto d
	}
	x = 0
g:
	c = Fn9055(m, 120)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
	T = Fn9036(m, 4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = 9706628
	Fn9040(m, T, 9706744, 3542)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a6 = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if t == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = t
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, t, a7-t)
	a = m.M
j:
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
i:
	return 0
d:
	m.G0 = d + 16
	return l0
c:
	*I(p.Add(a, v(u(l0))+4)) = O
	az = x + 1
	if u(az) < u(l1) {
		x = az
		goto g
	}
	goto d
f:
	L = K + q
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = c
	ay = L - ag<<2
	if q == 0 {
		goto k
	}
	base.MemoryCopy(m, ay, e, q)
k:
	*I(p.Add(a, v(u(l0))+8)) = K + f<<2
	N = L + 4
	*I(p.Add(a, v(u(l0))+4)) = N
	*I(p.Add(a, u(l0))) = ay
	if e == 0 {
		O = N
		goto c
	}
	Fn9018(m, e, D)
	a = m.M
	O = N
	goto c
a:
	aW = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l0 + 88
	aj = d + 4
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if al == 0 {
		goto l
	}
	Fn14958(m, ak, al)
	a = m.M
	am = *I(p.Add(a, u(aj)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4)))
	Fn9018(m, an, aX-an)
	a = m.M
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l0 + 72
	ao = d + 8
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if g == 0 {
		goto m
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if g == ap {
		F = g
		as = r
		goto n
	}
	aq = ap
o:
	E = aq + -84
	Fn53567(m, E)
	a = m.M
	if E != g {
		aq = E
		goto o
	}
	ar = *I(p.Add(a, u(ao)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	F = aY
	as = ar
n:
	*I(p.Add(a, v(u(r))+4)) = g
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 8, 4)))
	Fn9018(m, F, aZ-F)
	a = m.M
m:
	a0 = Fn8038(m, l0+48)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = S
	at = d + 12
	s = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if h == 0 {
		goto p
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if h == au {
		H = h
		ax = s
		goto q
	}
	av = au
r:
	G = av + -56
	Fn53547(m, G)
	a = m.M
	if G != h {
		av = G
		goto r
	}
	aw = *I(p.Add(a, u(at)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	H = a2
	ax = aw
q:
	*I(p.Add(a, v(u(s))+4)) = h
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 4)))
	Fn9018(m, H, a3-H)
	a = m.M
p:
	Fn53359(m, Q)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto s
	}
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto b
h:
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = w
	*I(p.Add(a, u(c))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = w
	U = 1065353216
	*I(p.Add(a, v(u(c))+20)) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = w
	V = c + 44
	base.MemoryFill(m, V, i(0), i(65))
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+116)), 0, 1))) = b(W)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = W
	l = c + 24
	n = c + 4
	Fn53123(m, c+88, 19, 512239, 2014)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto t
	}
	o = *I(p.Add(a, v(u(l0))+4))
	af = *I(p.Add(a, v(u(l0))+8))
	if u(af) <= u(o) {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = c
	O = o + 4
	goto c
t:
	aI = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if y == 0 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = y
	Fn9058(m, y)
	a = m.M
v:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if X == 0 {
		goto w
	}
	z = X
x:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Fn9018(m, z, 16)
	a = m.M
	if Y != 0 {
		z = Y
		goto x
	}
w:
	Z = *I(p.Add(a, u(l)))
	aa = 0
	*I(p.Add(a, u(l))) = aa
	if Z == aa {
		goto y
	}
	aJ = *I(p.Add(a, v(u(l))+4))
	Fn9018(m, Z, aJ<<2)
	a = m.M
y:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if ab == 0 {
		goto z
	}
	A = ab
A:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn9018(m, A, 16)
	a = m.M
	if ac != 0 {
		A = ac
		goto A
	}
z:
	ad = *I(p.Add(a, u(n)))
	ae = 0
	*I(p.Add(a, u(n))) = ae
	if ad == ae {
		goto B
	}
	aK = *I(p.Add(a, v(u(n))+4))
	Fn9018(m, ad, aK<<2)
	a = m.M
B:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	aL = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	if aL != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = d
	aM = Fn9042(m, i(a9))
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn9058(m, c)
	a = m.M
	Fn9045(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aP = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9043(m)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		{
			m.ExcTag = u(aP)
			m.ExcVals[0] = v(ba)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	e = *I(p.Add(a, u(l0)))
	q = o - e
	ag = q >> 2
	C = ag + 1
	if u(C) < 1073741824 {
		goto D
	}
	Fn53356(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto e
D:
	D = af - e
	ah = D >> 1
	if u(C) < u(ah) {
		goto E
	}
	ai = C
F:
	if u(D) < 2147483644 {
		goto G
	}
	f = 1073741823
H:
	if f == 0 {
		K = 0
		goto f
	}
	if u(f) < 1073741824 {
		goto I
	}
	Fn9770(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto e
E:
	ai = ah
	goto F
G:
	f = ai
	goto H
I:
	aU = Fn9012(m, f<<2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	K = aU
	goto f
s:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54717(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, Z, e, d, aa, N, l, ab, ac, ad, n, O, P, ae, af, o i
	var q, c, ag, ah, Q, ai, R, aj, S, ak, r, T, s, al, am, t i
	var w, f, x, V, y, an, ao, z, A, g, C, W, X, ap, aq, D i
	var E, F, ar, as, at, h, au, k, av, aw, ax, ay, az, aA i
	var Y, aB, aC, aD, G, H, K, aE, aF, aG j
	L = 0
	Z = m.G0
	e = Z - 32
	m.G0 = e
	d = Fn59055(m, L, 512, L)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	N = d + 16
	Y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = Y
	l = d + 24
	ab = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = ab
	*I(p.Add(a, u(N))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = d
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4)))))
	ad = ac + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), u(ad))
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	aB = j(*U(p.Add(a, v(u(n))+28)))
	if v(base.I64_extend_i32_u(O)+336) <= v(aB) {
		o = O
		q = n
		goto e
	}
	P = Fn59052(m, d, 336)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 40, 4)))
	o = af
	q = P
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4))) = o + 336
	c = q + o
	base.MemoryFill(m, c, i(0), i(336))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 328, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = 545
	*I(p.Add(a, v(u(e))+24)) = 505868
	aC = *J(p.Add(a, v(u(e))+24))
	*J(p.Add(a, v(u(e))+8)) = aC
	Fn58606(m, c, e+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+20)) = 548
	*I(p.Add(a, v(u(e))+16)) = 505868
	aD = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, u(e))) = aD
	Fn58606(m, c+72, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Q = 0
	*B(p.Add(a, v(u(c))+204)) = b(Q)
	*I(p.Add(a, v(u(c))+200)) = Q
	G = 0
	*J(p.Add(a, v(u(c))+176)) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(c+189)), 0, 8))) = G
	Fn53123(m, c+176, 22, 505868, 550)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	R = 0
	*B(p.Add(a, v(u(c))+172)) = b(R)
	*I(p.Add(a, v(u(c))+168)) = R
	H = 0
	*J(p.Add(a, v(u(c))+144)) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(c+157)), 0, 8))) = H
	Fn53123(m, c+144, 23, 505868, 552)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	S = 0
	*B(p.Add(a, v(u(c))+236)) = b(S)
	*I(p.Add(a, v(u(c))+232)) = S
	K = 0
	*J(p.Add(a, v(u(c))+208)) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(c+221)), 0, 8))) = K
	Fn53123(m, c+208, 24, 505868, 554)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(d))+20))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	aE = j(*U(p.Add(a, v(u(r))+28)))
	if v(base.I64_extend_i32_u(T)+16) <= v(aE) {
		t = r
		w = T
		goto b
	}
	s = Fn59052(m, d, 16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	f = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = 23251
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = d
	*I(p.Add(a, v(u(f))+8)) = 23252
	*I(p.Add(a, u(f))) = 23253
	*I(p.Add(a, v(u(c))+272)) = f
	x = *I(p.Add(a, v(u(d))+20))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	aF = j(*U(p.Add(a, v(u(x))+28)))
	if v(base.I64_extend_i32_u(V)+16) <= v(aF) {
		z = x
		A = V
		goto c
	}
	y = Fn59052(m, d, 16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if y != 0 {
		goto h
	}
	g = 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = 23252
	*I(p.Add(a, u(g))) = 23253
	*I(p.Add(a, v(u(g))+4)) = 23251
	*I(p.Add(a, v(u(c))+268)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = 0
	C = *I(p.Add(a, v(u(d))+20))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	aG = j(*U(p.Add(a, v(u(C))+28)))
	if v(base.I64_extend_i32_u(W)+64) <= v(aG) {
		D = C
		E = W
		goto j
	}
	X = Fn59052(m, d, 64)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4)))
	D = X
	E = aq
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4))) = E + 64
	F = D + E
	base.MemoryFill(m, F, i(0), i(64))
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = l0
	*I(p.Add(a, v(u(c))+264)) = F
	ar = Fn57687(m, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 60, 4))) = ar
	h = *I(p.Add(a, v(u(c))+272))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = m.T0[au].(func(*base.Module, i, i) i)(m, h, 20)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = 24
	*I(p.Add(a, u(k))) = h
	*J(p.Add(a, v(u(k))+8)) = 8589934592
	aw = *I(p.Add(a, u(h)))
	ax = m.T0[aw].(func(*base.Module, i, i) i)(m, h, 48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+244)) = k
	*I(p.Add(a, v(u(k))+4)) = ax
	Fn54715(m, c)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		*J(p.Add(a, v(u(c))+320)) = 0
		*I(p.Add(a, v(u(c))+312)) = 1
		aA = *I(p.Add(a, v(u(c))+272))
		*I(p.Add(a, v(u(c))+316)) = aA
		m.G0 = e + 32
		return c
	}
a:
	return 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4))) = w + 16
	f = t + w
	goto g
f:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	t = s
	w = am
	goto b
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 4))) = A + 16
	g = z + A
	goto i
h:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	z = y
	A = ao
	goto c
}
func Fn55205(m *base.Module, l0 int32) {
	var r u
	a := m.M
	var a3, b, s, Y, t, Z, k, aa, ab, w, a4, f, a5, a6, ac, ad i
	var a7, a8, a9, ae, ba, bb, bc, bd, be, af, g, x, bf, y, ag, bg i
	var z, ah, bh, bi, ai, bj, A, aj, bk, bl, bm, bn, bo, bp, d, ak i
	var bq, br, bs, al, bt, bu, bv, bw, bx, am, by, an, bz, bA, ao, c i
	var C, ap, D, bB, bC, bD, aq, bE, bF, bG, bH, E, bI, bJ, bK, bL i
	var bM, ar, F, as, at, bN, bO, l, au, av, aw, G, H, ax, ay, K i
	var bP, az, bQ, aA, bR, aB, L, aC, aD, bS, bT, n, aE, aF, aG, N i
	var O, aH, aI, P, bU, aJ, bV, aK, o, Q, bW, R, aL, bX, S, aM i
	var bY, e, aN, bZ, b0, b1, aO, aP, b2, b3, b4, b5, aQ, aR, b6, b7 i
	var b8, aS, b9, aT, ca, aU, T, aV, aW, cb, cc, q, aX, aY, aZ, V i
	var W, a0, a1, X, cd, a2, ce i
	var cf, cg, ch, ci, cj, h, ck, cl, cm j
	_, _, _, _, _ = bo, bp, bQ, bV, ce
	a3 = m.G0
	b = a3 - 112
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Y = s + 668
	t = 0
i:
	Z = Y + t
	k = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	if aa == 0 {
		goto b
	}
	ab = b + 104
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(k+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = cf
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8))) = cg
	w = k + 32
	Fn55253(m, w, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	f = *I(p.Add(a, u(Z)))
	Fn55199(m, f+88, f+16)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ac = 8
	ch = *J(p.Add(a, u(ab)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+ac)), 0, 8))) = ch
	*I(p.Add(a, v(u(b))+92)) = 11160008
	*I(p.Add(a, v(u(b))+88)) = 23357
	*I(p.Add(a, v(u(b))+84)) = f + ac
	*I(p.Add(a, v(u(b))+80)) = a6
	ci = *J(p.Add(a, v(u(b))+96))
	*J(p.Add(a, u(b))) = ci
	ad = Fn55259(m, w, b, b+80)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4))) = ad
	a9 = *I(p.Add(a, v(u(b))+92))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 4, 4)))
	if ae == 0 {
		af = ad
		goto j
	}
	ba = *I(p.Add(a, v(u(b))+80))
	m.T0[ae].(func(*base.Module, i))(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto k
	}
	bd = *I(p.Add(a, v(u(l0))+8))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	af = be
j:
	if af == 10 {
		goto l
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	bf = *I(p.Add(a, u(g)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	Fn59059(m, y)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if ag == 0 {
		goto m
	}
	z = ag
n:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	Fn59057(m, y, z)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if ah != 0 {
		z = ah
		goto n
	}
m:
	bi = *I(p.Add(a, v(u(g))+4))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	aj = 10
	bk = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, A, i(0), 4))), base.Ui32(aj), base.Ui32(i(63))))
	if bk != aj {
		goto o
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 52, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl+bj<<2)), 0, 4)))
	*I(p.Add(a, v(u(A))+4)) = bm
o:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 664, 4)))
	bo = 0
	bp = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, bn, i(0), 4))), base.Ui32(i(10)), base.Ui32(i(63))))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 792, 4)))
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(204), 4)))))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	bs = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bq+ak&br<<3, i(0), 4)))))
	if bs+(ak^-1) < 1 {
		goto p
	}
q:
	r++
	if r&16383 == 0 {
		base.SpinRelax()
	}
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(204), 4)))))
	bt = *I(p.Add(a, v(u(d))+64))
	bu = *I(p.Add(a, v(u(d))+68))
	bv = 0
	bw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bt+al&bu<<3, i(0), 4)))))
	if bv < bw+(al^-1) {
		goto q
	}
p:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	am = bx
r:
	Fn55198(m, x, am)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(g))+12))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if bz != 0 {
		am = an
		goto r
	}
c:
	m.G0 = b + 112
	return
s:
	c = b + 24
	C = 0
t:
	ap = Y + C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 108, 4)))
	if u(bB) < 2 {
		goto d
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = h
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 660, 4)))
	*I(p.Add(a, v(u(b))+68)) = bC
	*I(p.Add(a, v(u(b))+64)) = D + 8
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 664, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 24, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	bF = *I(p.Add(a, u(aq)))
	*I(p.Add(a, v(u(b))+72)) = (bE - bF) >> 2 * 6
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = h
	*I(p.Add(a, v(u(b))+16)) = 0
	*J(p.Add(a, v(u(b))+56)) = h
	*I(p.Add(a, v(u(b))+20)) = b + 64
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 4)))
	E = Fn55749(m, b+16, bH, D+88)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4))) = E
	if E == 10 {
		goto u
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn55201(m, bK, E)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 0
	aU = *I(p.Add(a, v(u(c))+8))
	T = *I(p.Add(a, v(u(c))+4))
	aV = (aU - T) >> 2
	if u(aV) < 3 {
		V = aU
		W = T
		a0 = aV
		goto w
	}
	aW = T
x:
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	Fn9058(m, cb)
	a = m.M
	cc = *I(p.Add(a, v(u(c))+4))
	q = cc + 4
	*I(p.Add(a, v(u(c))+4)) = q
	aX = *I(p.Add(a, v(u(c))+8))
	aY = 2
	aZ = (aX - q) >> (uint(aY) % 32)
	if u(aY) < u(aZ) {
		aW = q
		goto x
	}
	V = aX
	W = q
	a0 = aZ
w:
	switch a0 + -1 {
	case 0:
		a1 = 256
		goto e
	case 1:
		goto y
	default:
	}
z:
	if W == V {
		goto A
	}
	X = W
B:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Fn9058(m, cd)
	a = m.M
	a2 = X + 4
	if a2 != V {
		X = a2
		goto B
	}
A:
	ce = Fn55183(m, c)
	a = m.M
	goto c
b:
	ao = t + 20
	if ao != 120 {
		t = ao
		goto i
	}
	goto s
a:
	return
k:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn55251(m, w)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	*J(p.Add(a, v(u(f))+24)) = cj + base.I64_extend_i32_u(aa)
	goto b
C:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	bW = *I(p.Add(a, u(o)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 20, 4)))
	Fn59059(m, R)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if aL == 0 {
		goto D
	}
	S = aL
E:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	Fn59057(m, R, S)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if aM != 0 {
		S = aM
		goto E
	}
D:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 792, 4)))
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(204), 4)))))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 68, 4)))
	b1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bZ+aN&b0<<3, i(0), 4)))))
	aO = b1 + (aN ^ -1)
	if aO < 1 {
		aR = aO
		goto F
	}
G:
	r++
	if r&16383 == 0 {
		base.SpinRelax()
	}
	aP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(204), 4)))))
	b2 = *I(p.Add(a, v(u(e))+64))
	b3 = *I(p.Add(a, v(u(e))+68))
	b4 = 0
	b5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b2+aP&b3<<3, i(0), 4)))))
	aQ = b5 + (aP ^ -1)
	if b4 < aQ {
		goto G
	}
	aR = aQ
F:
	if aR != 0 {
		goto f
	}
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 816, 1))))
	if b6 == 3 {
		goto f
	}
	Fn58989(m, 771109, 505913, 892)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aK = C + 20
	if aK != 120 {
		C = aK
		goto t
	}
	goto C
u:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
	bR = *I(p.Add(a, u(ap)))
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(bR)), 24, 8)))
	*J(p.Add(a, u(aA))) = cl + cm
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 0
	aB = *I(p.Add(a, v(u(c))+8))
	L = *I(p.Add(a, v(u(c))+4))
	aC = (aB - L) >> 2
	if u(aC) < 3 {
		N = aB
		O = L
		aH = aC
		goto H
	}
	aD = L
I:
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	Fn9058(m, bS)
	a = m.M
	bT = *I(p.Add(a, v(u(c))+4))
	n = bT + 4
	*I(p.Add(a, v(u(c))+4)) = n
	aE = *I(p.Add(a, v(u(c))+8))
	aF = 2
	aG = (aE - n) >> (uint(aF) % 32)
	if u(aF) < u(aG) {
		aD = n
		goto I
	}
	N = aE
	O = n
	aH = aG
H:
	switch aH + -1 {
	case 0:
		aI = 256
		goto g
	case 1:
		goto J
	default:
	}
K:
	if O == N {
		goto L
	}
	P = O
M:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Fn9058(m, bU)
	a = m.M
	aJ = P + 4
	if aJ != N {
		P = aJ
		goto M
	}
L:
	bV = Fn55183(m, c)
	a = m.M
	goto d
v:
	bM = i(m.ExcTag)
	ck = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 0
	ar = *I(p.Add(a, v(u(c))+8))
	F = *I(p.Add(a, v(u(c))+4))
	as = (ar - F) >> 2
	if u(as) < 3 {
		G = ar
		H = F
		ax = as
		goto N
	}
	at = F
O:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	Fn9058(m, bN)
	a = m.M
	bO = *I(p.Add(a, v(u(c))+4))
	l = bO + 4
	*I(p.Add(a, v(u(c))+4)) = l
	au = *I(p.Add(a, v(u(c))+8))
	av = 2
	aw = (au - l) >> (uint(av) % 32)
	if u(av) < u(aw) {
		at = l
		goto O
	}
	G = au
	H = l
	ax = aw
N:
	switch ax + -1 {
	case 0:
		ay = 256
		goto h
	case 1:
		goto P
	default:
	}
Q:
	if H == G {
		goto R
	}
	K = H
S:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	Fn9058(m, bP)
	a = m.M
	az = K + 4
	if az != G {
		K = az
		goto S
	}
R:
	bQ = Fn55183(m, c)
	a = m.M
	{
		m.ExcTag = u(bM)
		m.ExcVals[0] = v(ck)
		m.ExcPending = 1
	}
	goto a
h:
	*I(p.Add(a, v(u(c))+16)) = ay
	goto Q
P:
	ay = 512
	goto h
g:
	*I(p.Add(a, v(u(c))+16)) = aI
	goto K
J:
	aI = 512
	goto g
f:
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	aS = b8
T:
	Fn55198(m, Q, aS)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aT = *I(p.Add(a, v(u(o))+12))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	if ca != 0 {
		aS = aT
		goto T
	}
	goto c
e:
	*I(p.Add(a, v(u(c))+16)) = a1
	goto z
y:
	a1 = 512
	goto e
}
func Fn55570(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var af, c, ag, K, ah, ai, aj, f, ak, al, am, L, g, an, ao, ap i
	var aq, ar, as, l, at, au, av, aw, ax, ay, n, az, aA, aB, aC, aD i
	var aE, o, aF, aG, aH, aI, aJ, aK, q, aL, aM, aN, aO, aP, aQ, aR i
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, N, a2, a3, a4, a5, a6 i
	var a7, a8, a9, ba, bb, bc, O, bd, be, bf, bg, bh, bi, bj, bk, bl i
	var d, bm, P, bn, r, bo, e, Q, z, R, T, s, V, W, X, t i
	var A, Y, Z, aa, w, C, ab, D, bp, x, E, bq, y, ac, F, ad i
	var G, ae, br, bs, bt, bu, bv, bw, bx, by i
	var bz, bA, bB, bC, bD, bE, bF j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ao, ar, au, ax, aA, aD, aG, aJ, aM, aP, aR, aT, aV, aX, aZ, a7
	_, _ = bi, bw
	af = m.G0
	c = af - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = 1500
	*I(p.Add(a, v(u(c))+168)) = 514833
	bz = *J(p.Add(a, v(u(c))+168))
	*J(p.Add(a, v(u(c))+8)) = bz
	Fn52839(m, l0, c+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	K = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6756, 4))) = K
	*I(p.Add(a, v(u(l0))+v(k[56]))) = K
	*J(p.Add(a, v(u(l0))+v(k[57]))) = 0
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 6771, 1))))
	if -1 < ah {
		goto g
	}
	*I(p.Add(a, v(u(l0))+v(k[58]))) = 10
	ai = *I(p.Add(a, v(u(l0))+v(k[59])))
	f = ai
h:
	ak = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 10, 1))) = b(ak)
	al = i(*H(p.Add(a, base.MemoryEA(m, 0, 412266, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 2))) = h(al)
	bA = *J(p.Add(a, k[60]))
	*J(p.Add(a, u(f))) = bA
	am = *I(p.Add(a, v(u(l0))+v(k[61])))
	*I(p.Add(a, v(u(l0))+v(k[61]))) = am + 1
	L = *I(p.Add(a, v(u(l0))+v(k[62])))
	switch L + -1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	default:
		N = L
	}
n:
	if N != 0 {
		goto o
	}
	a2 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(a2))
	a3 = base.AtomicLoad32_8u(m, l0, i(28))
	if a3 != 1 {
		goto c
	}
	a4 = 0
	base.AtomicStore32_8(m, l0, i(28), a4)
	a5 = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = 0
	a8 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[63])) = a8 + 1
c:
	m.G0 = c + 176
	return
a:
	return
g:
	aj = 10
	*B(p.Add(a, v(u(l0))+v(k[64]))) = b(aj)
	f = l0 + 6760
	goto h
b:
	a1 = *I(p.Add(a, v(u(l0))+v(k[62])))
	N = a1
	goto n
p:
	aZ = Fn59015(m, g)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
q:
	aX = Fn59015(m, l)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
r:
	aV = Fn59015(m, n)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
s:
	aT = Fn59015(m, o)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
m:
	q = Fn52838(m, c+16, 3, 13459)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 11150376
	aM = Fn9639(m, q+4, 925785, 28)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto t
	}
	aR = Fn59015(m, q)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
l:
	o = Fn52838(m, c+16, 3, 13459)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 11150376
	aG = Fn9639(m, o+4, 752521, 33)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto u
	}
	goto s
k:
	n = Fn52838(m, c+16, 3, 13459)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 11150376
	aA = Fn9639(m, n+4, 752725, 33)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto v
	}
	goto r
j:
	l = Fn52838(m, c+16, 3, 13459)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 11150376
	au = Fn9639(m, l+4, 752623, 33)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto w
	}
	goto q
i:
	g = Fn52838(m, c+16, 3, 13459)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150376
	ao = Fn9639(m, g+4, 781618, 28)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		goto p
	}
	aq = i(m.ExcTag)
	bB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = Fn59015(m, g)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(bB)
		m.ExcPending = 1
	}
	goto a
w:
	aw = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = Fn59015(m, l)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	goto a
v:
	aC = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aD = Fn59015(m, n)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto a
u:
	aI = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aJ = Fn59015(m, o)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
	goto a
t:
	aO = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aP = Fn59015(m, q)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(bF)
		m.ExcPending = 1
	}
	goto a
o:
	Fn55571(m, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn55521(m, c+16, l1, l2, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *I(p.Add(a, v(u(c))+52))
	bc = *I(p.Add(a, v(u(l0))+v(k[62])))
	if bb == bc {
		goto x
	}
	O = 1
	*B(p.Add(a, v(u(l0))+v(k[65]))) = b(O)
	bd = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(bd))
	be = base.AtomicLoad32_8u(m, l0, i(28))
	if be != O {
		goto c
	}
	bf = 0
	base.AtomicStore32_8(m, l0, i(28), bf)
	bg = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = 0
	bj = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[63])) = bj + 1
	goto c
x:
	bk = 0
	*B(p.Add(a, v(u(l0))+v(k[65]))) = b(bk)
	bl = i(*B(p.Add(a, v(u(c))+56)))
	*B(p.Add(a, v(u(l0))+v(k[66]))) = b(bl)
	d = l0 + 32
	Fn55521(m, c+16, l1, l2, d)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if P != 0 {
		goto y
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	t = bn
d:
	*I(p.Add(a, v(u(l0))+60)) = t + 1
	A = 0
	Y = *I(p.Add(a, v(u(d))+4))
	if Y == A {
		G = A
		goto e
	}
	Z = *I(p.Add(a, v(u(d))+8))
	if Z == 0 {
		G = A
		goto e
	}
	aa = *I(p.Add(a, u(d)))
	w = 1
	C = aa
	ab = 0
	D = 32
z:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if bp != 0 {
		goto A
	}
	x = ab
B:
	if u(Y) <= u(w) {
		goto C
	}
	if u(D) < u(Z) {
		w = w + 1
		C = C + 4
		ab = x
		D = D + 32
		goto z
	}
C:
	if x != 0 {
		goto D
	}
	ae = 0
E:
	*I(p.Add(a, v(u(l0))+64)) = ae
	br = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(br))
	bs = base.AtomicLoad32_8u(m, l0, i(28))
	if bs != 1 {
		goto F
	}
	bt = 0
	base.AtomicStore32_8(m, l0, i(28), bt)
	bu = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, bu)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = 0
	bx = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[63])) = bx + 1
F:
	Fn55569(m, d)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto c
y:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	bo = *I(p.Add(a, u(d)))
	e = 0
	Q = P
	z = bo
G:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if R != -1 {
		goto f
	}
	if u(r) <= u(e) {
		goto f
	}
	T = Q + -1
	if T != 0 {
		e = e + 32
		Q = T
		z = z + 4
		goto G
	}
	t = r
	goto d
f:
	if u(r) <= u(e) {
		t = r
		goto d
	}
	s = 0
H:
	if i(u(R)>>(uint(s)%32))&1 != 0 {
		goto I
	}
	X = s
J:
	t = X + e
	goto d
K:
	X = V
	goto J
I:
	V = 32
	W = s + 1
	if W != V {
		s = W
		goto H
	}
	goto K
e:
	ae = G
	goto E
A:
	x = w
	goto B
D:
	E = x + -1
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(aa+E<<2)), 0, 4)))
	y = 0
	ac = E
L:
	if i(u(bq)>>(uint(y)%32))&1 != 0 {
		goto M
	}
	F = ac
N:
	ad = y + 1
	if ad != 32 {
		y = ad
		ac = F
		goto L
	}
	G = F + E<<5 + 1
	goto e
M:
	F = y
	goto N
}
func Fn56648(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, V, b, W, X, y, Y, k, c, Z, z, l, aa, ab, ac, ad i
	var ae, af, e, A, C, D, E, n, ag, ah, o, ai, F, f, G, g i
	var H, K, L, aj, ak, h, al, am, d, an, N, ao, ap, aq, q, ar i
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, r, aG i
	var O, aH, P, s, aI, Q, aJ, aK, aL, t, R, aM, w, S, aN, aO i
	var aP, aQ, aR, aS, aT, aU, aV i
	var T, aW j
	_, _, _, _, _, _, _, _, _, _, _ = ad, ao, as, au, aw, aA, aD, aH, aJ, aK, aT
	x = 0
	V = m.G0
	b = V - 160
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 8))) = 0
	W = *I(p.Add(a, v(u(l0))+16))
	X = *I(p.Add(a, v(u(l0))+8))
	y = X + -20
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = W + y
	Y = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = Y - y
	k = l0 + 52
	c = Fn59055(m, x, 40000, x)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	z = c + 16
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = T
	l = c + 24
	aa = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = aa
	*I(p.Add(a, u(z))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4)))))
	ac = ab + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), u(ac))
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = c
	*I(p.Add(a, v(u(l0))+88)) = 23864
	*I(p.Add(a, v(u(l0))+84)) = 23865
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = c
	ad = Fn66531(m, k, 15, 1068516, 56)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(l0))+12))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 4)))
	A = 24
	C = 65280
	D = 8
	*I(p.Add(a, v(u(l0))+48)) = e<<(uint(A)%32) | e&C<<(uint(D)%32) | (i(u(e)>>(uint(D)%32))&C | i(u(e)>>(uint(A)%32)))
	E = *I(p.Add(a, v(u(l0))+28))
	if E == -1 {
		goto c
	}
	n = E
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
	ag = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(b))+8)) = ag
	ah = *I(p.Add(a, u(l0)))
	o = Fn53740(m, b+8, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = o
	if o == 0 {
		goto f
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 64, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	G = *I(p.Add(a, v(u(l0))+32))
	if G == 12 {
		goto g
	}
	g = G + 4
h:
	*I(p.Add(a, v(u(l0))+32)) = g
	*I(p.Add(a, v(u(l0))+52)) = F + g
	H = 24
	K = 65280
	L = 8
	*I(p.Add(a, v(u(l0))+28)) = f<<(uint(H)%32) | f&K<<(uint(L)%32) | (i(u(f)>>(uint(L)%32))&K | i(u(f)>>(uint(H)%32)))
	aj = *I(p.Add(a, u(l0)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	*I(p.Add(a, v(u(l0))+56)) = ak&131071 - g
	h = Fn66532(m, k, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	if h == -5 {
		goto c
	}
	if h != 1 {
		goto j
	}
	am = *I(p.Add(a, v(u(l0))+28))
	if am == -1 {
		goto c
	}
j:
	d = Fn52838(m, b+8, 1, 12455)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150416
	N = d + 4
	ao = Fn9639(m, N, 1525971, 34)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = n
	aq = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, u(b))) = aq
	q = Fn59032(m, N, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = Fn9639(m, q, 1528216, 10)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	au = Fn8117(m, q, h)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	aw = Fn9639(m, q, 1476966, 2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	ay = Fn53084(m, d, l0+76)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aA = Fn53381(m, ay, 1475708)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aT = Fn59015(m, d)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn58989(m, 0, 518164, 223)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
k:
	Fn58989(m, 0, 501420, 1051)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn58989(m, 1082461, 501420, 1021)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn58989(m, 0, 501420, 1051)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn58989(m, 1082461, 501420, 1021)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 206836, 518164, 261)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	aI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(16), 4)))))
	if aI == 0 {
		goto l
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 21, 1))))
	if u(Q+-1) < 2 {
		goto o
	}
	if Q != 5 {
		goto k
	}
o:
	aJ = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, s, i(16), 4))), base.Ui32(i(1))))
	aK = Fn66533(m, k)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+108))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	Fn59059(m, t)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if R == 0 {
		goto p
	}
	w = R
q:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	Fn59057(m, t, w)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if S != 0 {
		w = S
		goto q
	}
p:
	m.G0 = b + 160
	return 10
g:
	g = 38
	goto h
i:
	aF = *I(p.Add(a, v(u(l0))+68))
	if aF == 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+112))
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(16), 4)))))
	if aG == 0 {
		goto n
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 21, 1))))
	if u(O+-1) < 2 {
		goto r
	}
	if O != 5 {
		goto m
	}
r:
	aH = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, r, i(16), 4))), base.Ui32(i(1))))
	*I(p.Add(a, v(u(l0))+32)) = 12
	P = *I(p.Add(a, v(u(l0))+28))
	if P != -1 {
		n = P
		goto e
	}
	goto c
b:
	aC = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aD = Fn59015(m, d)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto a
}
func Fn57393(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, c, Q, R, T, V, W, X, h, s, Y, Z, t, aa, w, ab i
	var ac, ad, ae, af, ag, x, ah, l, ai, y, aj, ak, al, am, an, ao i
	var z, f, ap, aq, ar, as, at, au, av, aw, ax, ay, az, A, C, aA i
	var aB, aC, e, aD, D, E, aE, aF, F, aG, aH, G, aI, aJ, aK, n i
	var H, aL, K, d, aM, o, L, aN, aO, aP, N, aQ, g, q, aR, O i
	var aS, aT, aU, aV, r i
	var aW, aX, aY j
	_, _, _, _, _ = al, at, aA, aI, aU
	P = m.G0
	c = P - 80
	m.G0 = c
	Q = Fn57395(m, l0, 911843)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = 1474
	*I(p.Add(a, v(u(c))+72)) = 518255
	aW = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+48)) = aW
	Fn52839(m, 18411944, c+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, 0, 18416169, 1))))
	if V != 0 {
		goto g
	}
	W = 0
	X = *I(p.Add(a, k[67]))
	h = i(*S(p.Add(a, k[68])))
	if h < W {
		goto h
	}
	s = h
i:
	if s == 0 {
		goto j
	}
	Y = 0
	Z = *I(p.Add(a, k[69]))
	if h < Y {
		goto k
	}
	t = 18411976
l:
	*I(p.Add(a, v(u(c))+32)) = t
	Fn52178(m, 3850, 0, c+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	g = 1
d:
	q = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q, i(18411944), 4))), u(q))
	aR = base.AtomicLoad32_8u(m, q, i(18411972))
	if aR != 1 {
		r = g
		goto e
	}
	O = 0
	base.AtomicStore32_8(m, O, i(18411972), O)
	aS = *I(p.Add(a, k[70]))
	Fn57688(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 0
	aV = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[63])) = aV + 1
	r = g
e:
	m.G0 = c + 80
	return r
c:
	r = 1
	goto e
a:
	return 0
g:
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 18416172, 4)))
	ad = Fn52798(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if ac != af {
		goto m
	}
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 18416176, 4)))
	if ag == l0 {
		goto n
	}
m:
	x = 0
	Fn52178(m, 3851, x, x)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
j:
	w = 0
	Fn52178(m, 3849, w, w)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
h:
	s = X
	goto i
k:
	t = Z
	goto l
n:
	l = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(18411944), 4))), u(l))
	ai = base.AtomicLoad32_8u(m, l, i(18411972))
	if ai != 1 {
		goto o
	}
	y = 0
	base.AtomicStore32_8(m, y, i(18411972), y)
	aj = *I(p.Add(a, k[70]))
	Fn57688(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = 0
	am = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[63])) = am + 1
o:
	*I(p.Add(a, v(u(c))+68)) = 1517
	*I(p.Add(a, v(u(c))+64)) = 518255
	aX = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+24)) = aX
	an = *I(p.Add(a, k[71]))
	Fn52839(m, an+1224, c+24)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	z = 0
	*B(p.Add(a, k[72])) = b(z)
	f = *I(p.Add(a, k[71]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(1224), 4))), u(z))
	ap = base.AtomicLoad32_8u(m, f, i(1252))
	if ap != 1 {
		goto p
	}
	aq = 0
	base.AtomicStore32_8(m, f, i(1252), aq)
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1228, 4)))
	Fn57688(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = 0
	au = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[63])) = au + 1
p:
	*I(p.Add(a, v(u(c))+60)) = 1520
	*I(p.Add(a, v(u(c))+56)) = 518255
	aY = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+16)) = aY
	Fn52839(m, 18411944, c+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn57385(m, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto c
	}
	Fn57388(m, 18416108)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn57691(m, 18416200)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	A = 0
	*B(p.Add(a, base.MemoryEA(m, 0, 18416181, 1))) = b(A)
	*I(p.Add(a, base.MemoryEA(m, 0, 18416200, 4))) = A
	C = *I(p.Add(a, k[73]))
	if C == -1 {
		goto q
	}
	aA = Fn57604(m, C)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*I(p.Add(a, k[73])) = -1
q:
	aC = 0
	e = i(*S(p.Add(a, k[74])))
	aD = *I(p.Add(a, k[67]))
	D = i(*S(p.Add(a, k[68])))
	if D < aC {
		goto r
	}
	E = D
s:
	if E == 0 {
		n = e
		goto f
	}
	aE = 0
	aF = *I(p.Add(a, k[75]))
	if e < aE {
		goto t
	}
	F = e
u:
	if F == 0 {
		n = e
		goto f
	}
	aG = 0
	aH = *I(p.Add(a, k[76]))
	if e < aG {
		goto v
	}
	G = 18411988
w:
	aI = Fn57601(m, G, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = i(*B(p.Add(a, k[74])))
	n = aK
f:
	if -1 < base.I32_extend8_s(n) {
		goto x
	}
	H = 0
	aL = *I(p.Add(a, k[76]))
	*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))) = b(H)
	*I(p.Add(a, k[75])) = H
y:
	d = 0
	*I(p.Add(a, k[77])) = d
	*I(p.Add(a, k[78])) = d
	*B(p.Add(a, k[79])) = b(d)
	aM = *I(p.Add(a, k[67]))
	o = i(*S(p.Add(a, k[68])))
	if o < d {
		goto z
	}
	L = o
A:
	if L == 0 {
		g = d
		goto d
	}
	aN = i(*B(p.Add(a, k[80])))
	if aN&1 != 0 {
		g = d
		goto d
	}
	aO = 0
	aP = *I(p.Add(a, k[69]))
	if o < aO {
		goto B
	}
	N = 18411976
C:
	*I(p.Add(a, u(c))) = N
	Fn52178(m, 3850, 0, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
r:
	E = aD
	goto s
t:
	F = aF
	goto u
v:
	G = aH
	goto w
x:
	K = 0
	*B(p.Add(a, k[74])) = b(K)
	*B(p.Add(a, k[76])) = b(K)
	goto y
z:
	L = aM
	goto A
B:
	N = aP
	goto C
}
func Fn58055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var as u
	a := m.M
	var at, c, au, e, d, O, av, aw, ax, l, x, P, Q, ay, az, aA i
	var R, S, aB, aC, aD, T, aE, aF, aG, V, aH, aI, W, X, aJ, Y i
	var y, z, A, aK, aL, q, aM, aN, aO, Z, aa, ab, aP, aQ, aR, r i
	var C, ac, D, ad, aS, E, aT, ae, aU, F, G, af, ag, K, ah, aV i
	var aW, ai, aX, aj, aY, g, ak, o, aZ, a0, a1, a2, al, am, a3, a4 i
	var a5, a6, a7, an, a8, a9, ba, ao, n, bb, bc, bd, be, bf, bg, s i
	var t, bh, bi, bj, L, w, ap, bk, N, aq, bl i
	var ar, f j
	_, _, _, _ = ay, aB, aM, aP
	at = m.G0
	c = at - 528
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 524, 4))) = 0
	*I(p.Add(a, v(u(c))+112)) = 100
	*I(p.Add(a, v(u(c))+108)) = c + 112
	base.MemoryFill(m, c+16, i(0), i(63))
	ar = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = ar
	*J(p.Add(a, v(u(c))+80)) = ar
	*I(p.Add(a, v(u(c))+100)) = 0
	au = 1
	*B(p.Add(a, v(u(c))+96)) = b(au)
	*I(p.Add(a, v(u(c))+44)) = l3
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 380, 4)))
	d = e + 8
	if l0 == 33 {
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if O == 0 {
		goto d
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1144, 1))))
	if av != 1 {
		goto k
	}
d:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1112, 4)))
	if aw != 12231 {
		goto l
	}
	Fn57561(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
l:
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1145, 1))) = b(l)
	f = 0
	*J(p.Add(a, u(e))) = f
	x = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = f
	P = e + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(x)
	*I(p.Add(a, v(u(d))+1084)) = l
	*J(p.Add(a, v(u(d))+1076)) = f
	Q = e + 572
	*I(p.Add(a, v(u(d))+548)) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(e+568)), 0, 4))) = l
	*I(p.Add(a, u(P))) = Q
	ay = 556
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aA = az + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aA))
	*J(p.Add(a, u(d))) = f
	R = e + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = f
	*I(p.Add(a, v(u(d))+540)) = l
	*J(p.Add(a, v(u(d))+532)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4))) = l
	S = e + 28
	*I(p.Add(a, v(u(d))+4)) = S
	*I(p.Add(a, u(R))) = S
	aB = 12
	aC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aD = aC + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aD))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = f
	*H(p.Add(a, v(u(d))+1088)) = h(l)
	*B(p.Add(a, v(u(d))+1090)) = b(l)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	T = *I(p.Add(a, v(u(e))+1108))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(T<<2)), 14862258, 1))))
	if aE != 1 {
		goto m
	}
	*I(p.Add(a, v(u(e))+1108)) = 2
m:
	if T != 2 {
		goto n
	}
	aF = i(*B(p.Add(a, v(u(d))+1090)))
	if aF != 1 {
		goto e
	}
	aG = *I(p.Add(a, v(u(d))+1092))
	Fn57557(m, 18416520, aG)
	a = m.M
	V = 0
	*I(p.Add(a, v(u(d))+1092)) = V
	*B(p.Add(a, v(u(d))+1090)) = b(V)
	aH = *I(p.Add(a, v(u(d))+1100))
	if aH != 2 {
		goto e
	}
	*I(p.Add(a, v(u(d))+1100)) = 0
e:
	*I(p.Add(a, v(u(e))+1108)) = 2
n:
	Fn54359(m, l1, 0, l2, 4, c+16, 506572, 2688, d, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = 0
	if l0 != 33 {
		goto f
	}
	W = 0
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if X == W {
		D = W
		goto g
	}
	aJ = *I(p.Add(a, k[81]))
	Y = X
	y = aJ
	z = 9016
	A = 1
o:
	as++
	if as&4095 == 0 {
		base.SpinRelax()
	}
	aK = 0
	aL = i(*B(p.Add(a, k[82])))
	if aL == aK {
		goto p
	}
	r = 0
	C = Y
	ac = y
q:
	if u(C) <= u(A) {
		D = r
		goto g
	}
	if r == 0 {
		Y = C
		y = ac
		z = z + 9120
		A = A + 1
		goto o
	}
	D = r
g:
	if D != 0 {
		s = 45
		goto c
	}
	ad = Fn54364(m, 3, c+16, c+108, c+524, l2, c+12, c+8, l3, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if ad != 1000 {
		g = ad
		goto b
	}
	E = Fn54370(m, 3, c+16, c+108, c+524, l2, c+12, c+8, l3, d)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if E != 10 {
		g = E
		goto b
	}
	ae = *I(p.Add(a, v(u(l1))+20))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 48, 4)))
	if aU&32768 == 0 {
		g = E
		goto b
	}
	F = 10
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 408, 4)))
	if G == 0 {
		g = F
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if af == ag {
		g = F
		goto b
	}
	K = af
r:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 284, 1))))
	if aV != 1 {
		goto s
	}
	aW = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 285, 1))) = b(aW)
s:
	ai = K + 4
	if ai != ag {
		K = ai
		goto r
	}
	g = F
b:
	ak = *I(p.Add(a, v(u(c))+8))
	if ak == 0 {
		goto t
	}
	o = *I(p.Add(a, v(u(l1))+380))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1112, 4)))
	if aZ != 12231 {
		al = o
		am = ak
		goto u
	}
	Fn57561(m, o+8)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, v(u(l1))+380))
	a2 = *I(p.Add(a, v(u(c))+8))
	al = a1
	am = a2
u:
	a3 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1145, 1))) = b(a3)
	*J(p.Add(a, u(o))) = 0
	a4 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(al)), 1144, 1))) = b(a4)
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 44, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 48, 4)))
	a7 = *I(p.Add(a, v(u(c))+108))
	an = Fn58049(m, a6, l2, am, a7, c+524, l1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, v(u(c))+8))
	Fn54518(m, l2, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ao = 10
	if an == ao {
		L = ao
		goto h
	}
	s = an
c:
	t = *I(p.Add(a, v(u(l1))+380))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1112, 4)))
	if bh != 12231 {
		goto v
	}
	Fn57561(m, t+8)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
v:
	bj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 1145, 1))) = b(bj)
	*J(p.Add(a, u(t))) = 0
	L = s
h:
	w = *I(p.Add(a, v(u(c))+524))
	if w == 0 {
		goto i
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	Fn59059(m, w)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if ap == 0 {
		goto i
	}
	N = ap
w:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	Fn59057(m, w, N)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if aq != 0 {
		N = aq
		goto w
	}
i:
	m.G0 = c + 528
	return L
f:
	aj = Fn54364(m, 3, c+16, c+108, c+524, l2, c+12, c+8, l3, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aj != 10 {
		s = aj
		goto c
	}
	g = 10
	goto b
k:
	*I(p.Add(a, v(u(c))+24)) = O
	*I(p.Add(a, v(u(c))+20)) = l1
	*I(p.Add(a, v(u(c))+16)) = l1
	aX = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, v(u(c))+32)) = aX
	*I(p.Add(a, v(u(c))+8)) = 0
	goto f
a:
	return 0
p:
	q = y + z
	aM = 0
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q+-64, i(0), 4)))))
	aO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4)))))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[83]))), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[84]))), 0, 4)))
	if u(Z) < u(aa) {
		goto x
	}
	ab = aa
y:
	aP = 0
	aQ = *I(p.Add(a, k[85]))
	aR = *I(p.Add(a, k[81]))
	r = base.B2i32(u(aN+aO) < u(i(u(ab)>>2)))
	C = aQ
	ac = aR
	goto q
x:
	ab = Z
	goto y
t:
	if g != 10 {
		s = g
		goto c
	}
	n = *I(p.Add(a, v(u(l1))+380))
	if l0 == 33 {
		goto j
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1144, 1))))
	if bb != 0 {
		goto j
	}
	bc = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, u(n))) = bc
	bd = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(n))+4)) = bd
z:
	L = 10
	goto h
j:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1112, 4)))
	if be != 12231 {
		goto A
	}
	Fn57561(m, n+8)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
A:
	bg = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1145, 1))) = b(bg)
	*J(p.Add(a, u(n))) = 0
	goto z
}
func Fn58337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ad, g, k, ae, af, t, ag, F, ah, G, J, c, K, w, l, n i
	var ai, aj, L, f, x, N, ak, O, P, o, d, Q, al, am, R, S i
	var T, an, ao, U, y, q, r, z, V, W, ap, aq, X, ar, A, C i
	var s, D, as, at, au, e, av, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, Y, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT i
	var aU, aV, aW, Z, aX, aa, ab, ac, E, aY, aZ i
	var a0 j
	_, _, _, _, _, _, _, _, _, _, _ = at, aw, az, aB, aD, aF, aH, aJ, aM, aR, aU
	ad = m.G0
	g = ad - 160
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 4))) = -65538
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 1))))
	if ae == 8 {
		goto g
	}
	if l5 != 0 {
		goto h
	}
	ab = 0
	ac = l1
i:
	if u(l1+l2) < u(ac) {
		goto j
	}
	E = ab
k:
	*H(p.Add(a, v(u(l0))+4)) = h(E)
	*H(p.Add(a, v(u(l0))+2)) = h(E)
	m.G0 = g + 160
	return
l:
	Fn58989(m, 861844, 512284, 2293)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn58989(m, 294813, 512284, 2442)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	t = l4 + l5
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 60, 4)))
	F = 12
	ah = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	J = g + F
	c = k
	K = ah
	w = l1
	l = ag
	n = l4
m:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 1))))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	f = L & 255
	if aj != f {
		goto n
	}
	x = 0
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	if N&256 == x {
		goto o
	}
	o = x
	d = 0
c:
	Q = f + -14
	switch Q {
	case 0, 2:
		goto d
	case 1:
		goto p
	default:
	}
	if f == 5 {
		goto d
	}
p:
	if 2 < u(Q) {
		goto q
	}
d:
	al = i(*B(p.Add(a, v(u(l3))+33)))
	if al&16 == 0 {
		goto r
	}
	q = d + l5
	r = l5
	z = d
e:
	V = base.B2i32(f != 6) & base.B2i32(N&255 == 15)
	if o != 0 {
		A = w
		goto s
	}
	if V != 0 {
		goto t
	}
	W = r
u:
	ap = *I(p.Add(a, v(u(l3))+20))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 48, 4)))
	X = Fn58084(m, c, w, 0, n+z, W, aq&1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if u(l1+l2) < u(X) {
		goto v
	}
	A = X
s:
	if V != 0 {
		goto w
	}
	C = q
x:
	s = n + C
	if u(s) <= u(t) {
		goto f
	}
	D = Fn52838(m, g+8, 2, 12853)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = 11150336
	at = Fn9639(m, J, 1511031, 50)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	e = Fn54261(m, J, l3+F)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	aw = Fn9639(m, e, 1524434, 10)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	ay = *I(p.Add(a, v(u(l3))+20))
	az = Fn54262(m, e, ay+20)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	aB = Fn9639(m, e, 1519697, 25)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = Fn8123(m, e, C)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	aF = Fn9639(m, e, 1510230, 39)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	Y = s - t
	aH = Fn8121(m, e, Y)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	aJ = Fn9639(m, e, 1027013, 38)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	aR = Fn59015(m, D)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn59095(m, G, l4, l5)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn9415(m, 10, G)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if o != 0 {
		goto f
	}
	aW = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))) = b(aW)
	Z = c + 8
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	*I(p.Add(a, u(Z))) = aX - Y
f:
	aa = K + 1
	if u(s) < u(t) {
		c = c + 20
		K = aa
		w = A
		l = l + 12
		n = s
		goto m
	}
	ab = aa
	ac = A
	goto i
g:
	if l5 != 6 {
		goto l
	}
	*I(p.Add(a, v(u(k))+8)) = 6
	af = 0
	*B(p.Add(a, v(u(k))+4)) = b(af)
	*I(p.Add(a, u(k))) = l4
	E = 1
	goto k
n:
	Fn58989(m, 392263, 512284, 2304)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if ak == 0 {
		o = x
		d = 1
		goto c
	}
	O = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))) = b(O)
	P = 1
	o = P
	d = P
	goto c
y:
	Fn58989(m, 1431298, 512284, 2334)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 2))))
	U = ao & 4095
	if U != 0 {
		y = U
		goto z
	}
	y = i(u(L)>>8) & 65535
z:
	q = d + y
	r = y
	z = d
	goto e
r:
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 2))))
	R = am & 4095
	if R != 0 {
		goto A
	}
	if u(f+-17) <= 4294967293 {
		goto y
	}
A:
	if f == 15 {
		goto B
	}
	S = R
C:
	T = d | 2
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+d)), 0, 2))))
	q = S + T
	r = an
	z = T
	goto e
B:
	S = 25
	goto C
v:
	Fn58989(m, 294813, 512284, 2403)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	W = r + 2
	goto u
a:
	return
w:
	C = q + 2
	goto x
b:
	aL = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	aM = Fn59015(m, D)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto a
}
func Fn58844(m *base.Module) {
	a := m.M
	var f, ab, c, D, E, ac, ad, F, ae, G, K, af, ag, ah, d, r i
	var g, L, N, ai, aj, ak, O, P, al, am, an, ao, ap, Q, aq, R i
	var ar, s, S, as, at, au, t, av, aw, ax, ay, w, az, aA, l, T i
	var aB, x, aC, y, aD, V, W, aE, o, aF, aG, aH, z, A, q, X i
	var Y, Z, aa, C, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR i
	var n, e, aS, aT, aU, aV j
	_, _, _, _, _, _ = ac, af, ai, al, aO, aQ
	f = 0
	ab = m.G0
	c = ab - 1184
	m.G0 = c
	D = c + 40
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = f
	E = c + 52
	*I(p.Add(a, u(D))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 572, 4))) = f
	*J(p.Add(a, v(u(c))+564)) = n
	*I(p.Add(a, v(u(c))+36)) = E
	ac = 44
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(44), 4)))))
	F = 1
	ae = ad + F
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(44), 4))), u(ae))
	G = c + 584
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+592)), 0, 4))) = f
	K = c + 596
	*I(p.Add(a, u(G))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 576, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1116, 4))) = f
	*J(p.Add(a, v(u(c))+1108)) = n
	*I(p.Add(a, v(u(c))+580)) = K
	af = 588
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(588), 4)))))
	ah = ag + F
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(588), 4))), u(ah))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1124, 4))) = f
	*B(p.Add(a, v(u(c))+1122)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1136, 4))) = f
	d = c + 32
	r = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	L = c + 584
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(r)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	N = c + 596
	*I(p.Add(a, v(u(d))+548)) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(c+592)), 0, 4))) = g
	*I(p.Add(a, u(L))) = N
	ai = 556
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	ak = aj + r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(ak))
	*J(p.Add(a, u(d))) = e
	O = c + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = g
	P = c + 52
	*I(p.Add(a, v(u(d))+4)) = P
	*I(p.Add(a, u(O))) = P
	al = 12
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	an = am + r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(an))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	ao = 0
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 18406000, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1180, 4))) = 383
	*I(p.Add(a, v(u(c))+1176)) = 505796
	aS = *J(p.Add(a, v(u(c))+1176))
	*J(p.Add(a, v(u(c))+24)) = aS
	Q = ap + 128
	Fn58611(m, Q, ao, c+24)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	R = Fn53755(m, c+32, 8)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = 128
	s = 0
	S = Fn53298(m, s, s, 46, s, c+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	if at == 5 {
		goto e
	}
	Fn58989(m, 838536, 505796, 389)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aQ = Fn53157(m, c+32)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto d
	}
	m.G0 = c + 1184
	return
a:
	aN = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aO = Fn53157(m, c+32)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto d
	}
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
d:
	return
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 184, 4)))
	Fn57541(m, t+24, 7, 2, c+32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = 0
	ax = *I(p.Add(a, k[86]))
	Fn57541(m, t+ax+-190, aw, 4, c+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+1168)) = 21474836480
	*I(p.Add(a, v(u(c))+1180)) = 78
	*I(p.Add(a, v(u(c))+1176)) = 500776
	aT = *J(p.Add(a, v(u(c))+1176))
	*J(p.Add(a, v(u(c))+16)) = aT
	w = 0
	az = Fn53750(m, c+1168, 18514668, 2, w, w, c+16, c+32, w)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 184, 4)))
	T = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 38, 4))) = T
	aB = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 45, 1))) = b(aB)
	*I(p.Add(a, base.MemoryEA(m, v(u(l+41)), 0, 4))) = T
	base.MemoryFill(m, l+56, i(255), i(2048))
	x = l + 2104
	aC = *I(p.Add(a, k[86]))
	y = t + aC + -8
	if u(x) <= u(y) {
		goto f
	}
	Fn58989(m, 1452068, 505796, 415)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
f:
	V = l + 38
	W = y - x
	if W == 0 {
		goto g
	}
	base.MemoryFill(m, x, i(0), W)
g:
	Fn57544(m, V, y-V, c+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+1168)) = 21474836480
	*I(p.Add(a, v(u(c))+1180)) = 78
	*I(p.Add(a, v(u(c))+1176)) = 500776
	aU = *J(p.Add(a, v(u(c))+1176))
	*J(p.Add(a, v(u(c))+8)) = aU
	o = 0
	aF = Fn53750(m, c+1168, 18514668, 2, o, o, c+8, c+32, o)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 184, 4)))
	z = aH + 63
	A = o
h:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(z+-3)), 0, 4)))
	X = 24
	Y = 65280
	Z = 8
	if q<<(uint(X)%32)|q&Y<<(uint(Z)%32)|(i(u(q)>>(uint(Z)%32))&Y|i(u(q)>>(uint(X)%32))) == -1 {
		C = A
		goto i
	}
	aa = A + 1
	if aa != 128 {
		z = z + 8
		A = aa
		goto h
	}
	C = -1
i:
	aI = Fn58800(m, 0, 18514668, -2, C, c+32)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if C == 0 {
		goto j
	}
	Fn58989(m, 966680, 505796, 428)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
j:
	if aI == 6 {
		goto k
	}
	Fn58989(m, 838580, 505796, 429)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
k:
	Fn57561(m, c+32)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn59913(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x, y, z, A, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad i
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at i
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ i
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf i
	var bg, bh, bi, bj, bk, bl, bm, bn i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 0 < c {
		goto b
	}
	b = 0
	Fn60617(m, 11328912, b, 1114112, b, 24740, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	m.T0[f].(func(*base.Module, i, i))(m, e, 9)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, v(u(l0))+4))
	m.T0[j].(func(*base.Module, i, i))(m, h, 10)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, v(u(l0))+4))
	m.T0[n].(func(*base.Module, i, i))(m, l, 14)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, v(u(l0))+4))
	m.T0[r].(func(*base.Module, i, i))(m, q, 28)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+4))
	m.T0[w].(func(*base.Module, i, i))(m, t, 32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, v(u(l0))+4))
	m.T0[z].(func(*base.Module, i, i))(m, y, 133)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, v(u(l0))+4))
	m.T0[C].(func(*base.Module, i, i))(m, B, 134)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, v(u(l0))+4))
	m.T0[F].(func(*base.Module, i, i))(m, E, 127)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, v(u(l0))+4))
	m.T0[J].(func(*base.Module, i, i))(m, H, 8202)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, v(u(l0))+4))
	m.T0[N].(func(*base.Module, i, i))(m, L, 8208)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, v(u(l0))+4))
	m.T0[Q].(func(*base.Module, i, i))(m, P, 8298)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, v(u(l0))+4))
	m.T0[T].(func(*base.Module, i, i))(m, S, 8304)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, v(u(l0))+4))
	m.T0[W].(func(*base.Module, i, i))(m, V, 65279)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, u(l0)))
	Z = *I(p.Add(a, v(u(l0))+4))
	m.T0[Z].(func(*base.Module, i, i))(m, Y, 65280)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, u(l0)))
	ac = *I(p.Add(a, v(u(l0))+4))
	m.T0[ac].(func(*base.Module, i, i))(m, ab, 160)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, u(l0)))
	af = *I(p.Add(a, v(u(l0))+4))
	m.T0[af].(func(*base.Module, i, i))(m, ae, 161)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, u(l0)))
	ai = *I(p.Add(a, v(u(l0))+4))
	m.T0[ai].(func(*base.Module, i, i))(m, ah, 8199)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, v(u(l0))+4))
	m.T0[al].(func(*base.Module, i, i))(m, ak, 8200)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, u(l0)))
	ao = *I(p.Add(a, v(u(l0))+4))
	m.T0[ao].(func(*base.Module, i, i))(m, an, 8239)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, u(l0)))
	ar = *I(p.Add(a, v(u(l0))+4))
	m.T0[ar].(func(*base.Module, i, i))(m, aq, 8240)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, u(l0)))
	au = *I(p.Add(a, v(u(l0))+4))
	m.T0[au].(func(*base.Module, i, i))(m, at, 97)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, u(l0)))
	ax = *I(p.Add(a, v(u(l0))+4))
	m.T0[ax].(func(*base.Module, i, i))(m, aw, 123)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, u(l0)))
	aA = *I(p.Add(a, v(u(l0))+4))
	m.T0[aA].(func(*base.Module, i, i))(m, az, 65)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, u(l0)))
	aD = *I(p.Add(a, v(u(l0))+4))
	m.T0[aD].(func(*base.Module, i, i))(m, aC, 91)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, u(l0)))
	aG = *I(p.Add(a, v(u(l0))+4))
	m.T0[aG].(func(*base.Module, i, i))(m, aF, 65345)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, u(l0)))
	aJ = *I(p.Add(a, v(u(l0))+4))
	m.T0[aJ].(func(*base.Module, i, i))(m, aI, 65371)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, u(l0)))
	aM = *I(p.Add(a, v(u(l0))+4))
	m.T0[aM].(func(*base.Module, i, i))(m, aL, 65313)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, u(l0)))
	aP = *I(p.Add(a, v(u(l0))+4))
	m.T0[aP].(func(*base.Module, i, i))(m, aO, 65339)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *I(p.Add(a, u(l0)))
	aS = *I(p.Add(a, v(u(l0))+4))
	m.T0[aS].(func(*base.Module, i, i))(m, aR, 103)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *I(p.Add(a, u(l0)))
	aV = *I(p.Add(a, v(u(l0))+4))
	m.T0[aV].(func(*base.Module, i, i))(m, aU, 71)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, u(l0)))
	aY = *I(p.Add(a, v(u(l0))+4))
	m.T0[aY].(func(*base.Module, i, i))(m, aX, 65351)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, u(l0)))
	a1 = *I(p.Add(a, v(u(l0))+4))
	m.T0[a1].(func(*base.Module, i, i))(m, a0, 65319)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *I(p.Add(a, u(l0)))
	a4 = *I(p.Add(a, v(u(l0))+4))
	m.T0[a4].(func(*base.Module, i, i))(m, a3, 8288)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *I(p.Add(a, u(l0)))
	a7 = *I(p.Add(a, v(u(l0))+4))
	m.T0[a7].(func(*base.Module, i, i))(m, a6, 65520)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, u(l0)))
	ba = *I(p.Add(a, v(u(l0))+4))
	m.T0[ba].(func(*base.Module, i, i))(m, a9, 65532)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *I(p.Add(a, u(l0)))
	bd = *I(p.Add(a, v(u(l0))+4))
	m.T0[bd].(func(*base.Module, i, i))(m, bc, 917504)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *I(p.Add(a, u(l0)))
	bg = *I(p.Add(a, v(u(l0))+4))
	m.T0[bg].(func(*base.Module, i, i))(m, bf, 921600)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *I(p.Add(a, u(l0)))
	bj = *I(p.Add(a, v(u(l0))+4))
	m.T0[bj].(func(*base.Module, i, i))(m, bi, 847)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *I(p.Add(a, u(l0)))
	bm = *I(p.Add(a, v(u(l0))+4))
	m.T0[bm].(func(*base.Module, i, i))(m, bl, 848)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn60529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var aO, r, ac, O, ad, y, P, Q, q, g, e, c, ae, al, aP, R i
	var af, S, am, z, aQ, U, an, ao, k, ap, ag, aq, aR, s, A, C i
	var V, W, X, Y, Z, t, f, l, w, D, ar, n, b, as, aS, aT i
	var ah, aU, at, aV, aW, aX, E, F, au, x, av, d, aw, ax, ai, ay i
	var az, aA, aY, aB, aZ, a0, aj, aC, aD, aE, aF, a1, aG, a2, a3, G i
	var aH, o, ak, J, a4, aa, aI, aJ, K, a5, ab, aK, aL, L, N, a6 i
	var aM, a7, aN i
	aO = m.G0
	r = aO - 16
	m.G0 = r
	ac = 11296416
	if l0 == 1 {
		O = ac
		goto f
	}
	if l0 < 0 {
		goto w
	}
	if l0&2147483646 == 2 {
		goto m
	}
	O = ac
f:
	ad = l1 & 16384
	y = l6
	P = l6
	Q = 0
n:
	if y < l7 {
		goto x
	}
	t = P
	f = Q
	l = y
	w = 0
y:
	if l7 <= l {
		goto z
	}
	D = l + 1
	if w&64512 != 55296 {
		n = D
		b = w
		goto g
	}
	if l7 <= D {
		n = D
		b = w
		goto g
	}
	ar = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4+D<<1)), 0, 2))))
	if ar&64512 != 56320 {
		n = D
		b = w
		goto g
	}
	n = l + 2
	b = w<<10 + ar + -56613888
g:
	as = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = as
	if l0 < as {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4))) = n
	*I(p.Add(a, v(u(l5))+16)) = l
	aS = Fn59894(m, b, 24992, l5, r+12, l0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	ak = aS
B:
	if ak < 0 {
		y = n
		P = t
		Q = f
		goto n
	}
	J = l - t
	if J < 1 {
		goto o
	}
	if l8 == 0 {
		goto C
	}
	Fn59312(m, l8, J)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
C:
	if ad != 0 {
		goto o
	}
	if u(f^2147483647) < u(J) {
		goto p
	}
	aa = J + f
	if l3 < aa {
		N = aa
		goto h
	}
	aI = J << 1
	if aI == 0 {
		N = aa
		goto h
	}
	aJ = 1
	base.MemoryCopy(m, l2+f<<(uint(aJ)%32), l4+t<<(uint(aJ)%32), aI)
	N = aa
h:
	if N < 0 {
		goto p
	}
	a6 = *I(p.Add(a, v(u(r))+12))
	aM = Fn60528(m, l2, N, l3, ak, a6, n-l, l1, l8)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	if 0 <= aM {
		y = n
		P = n
		Q = aM
		goto n
	}
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4))) = 8
q:
	aN = 0
D:
	m.G0 = r + 16
	return aN
m:
	O = 11296800
	goto f
w:
	if l1&7 == 0 {
		O = ac
		goto f
	}
	goto m
x:
	q = y
	g = P
	e = Q
E:
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4+q<<1)), 0, 2))))
	if 382 < u(c) {
		goto F
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+c)), 0, 1))))
	if ae == 128 {
		W = q
		X = g
		Y = e
		Z = c
		goto c
	}
	al = q + 1
	if ae == 0 {
		s = al
		A = g
		C = e
		V = c
		goto d
	}
	S = al
	am = base.I32_extend8_s(ae)
G:
	z = S + (g ^ -1)
	if z < 1 {
		goto r
	}
	if l8 == 0 {
		goto H
	}
	Fn59312(m, l8, z)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
H:
	if ad != 0 {
		goto r
	}
	if u(e^2147483647) < u(z) {
		goto s
	}
	U = z + e
	if l3 < U {
		k = U
		goto i
	}
	an = z << 1
	if an == 0 {
		k = U
		goto i
	}
	ao = 1
	base.MemoryCopy(m, l2+e<<(uint(ao)%32), l4+g<<(uint(ao)%32), an)
	k = U
i:
	if k < 0 {
		goto s
	}
	ap = am + c
	if l3 <= k {
		goto I
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(l2+k<<1)), 0, 2))) = h(ap)
J:
	ag = k + 1
K:
	if l8 == 0 {
		goto L
	}
	aq = 1
	Fn59315(m, l8, aq, aq)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
L:
	if -1 < ag {
		s = S
		A = S
		C = ag
		V = ap
		goto d
	}
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4))) = 8
	goto q
c:
	t = X
	f = Y
	l = W
	w = Z
	goto y
M:
	W = s
	X = A
	Y = C
	Z = V & 65535
	goto c
d:
	if s < l7 {
		q = s
		g = A
		e = C
		goto E
	}
	goto M
F:
	if 55295 < u(c) {
		W = q
		X = g
		Y = e
		Z = c
		goto c
	}
	aP = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(c)>>4)&4094)), 11302144, 2))))
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(aP<<3+c&31<<1)), 11302144, 2))))
	if R&8 != 0 {
		W = q
		X = g
		Y = e
		Z = c
		goto c
	}
	af = q + 1
	if u(R) < 128 {
		s = af
		A = g
		C = e
		V = c
		goto d
	}
	if R&2 == 0 {
		s = af
		A = g
		C = e
		V = c
		goto d
	}
	S = af
	am = base.I32_extend16_s(R) >> 7
	goto G
r:
	k = e
	goto i
b:
	return 0
I:
	if k == 2147483647 {
		ag = -1
		goto K
	}
	goto J
o:
	N = f
	goto h
z:
	K = l - t
	if K < 1 {
		goto t
	}
	if l8 == 0 {
		goto N
	}
	Fn59312(m, l8, K)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
N:
	if ad != 0 {
		goto t
	}
	if u(f^2147483647) < u(K) {
		goto O
	}
	ab = K + f
	if l3 < ab {
		L = ab
		goto j
	}
	aK = K << 1
	if aK == 0 {
		L = ab
		goto j
	}
	aL = 1
	base.MemoryCopy(m, l2+f<<(uint(aL)%32), l4+t<<(uint(aL)%32), aK)
	L = ab
j:
	if -1 < L {
		aN = L
		goto D
	}
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4))) = 8
	goto q
A:
	ah = r + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = 0
	if 55295 < u(b) {
		goto P
	}
	aU = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(b)>>4)&268435454)), 11302144, 2))))
	E = aU<<2 + b&31
e:
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(E<<1)), 11302144, 2))))
	if F&8 != 0 {
		goto Q
	}
	if F&2 == 0 {
		G = b
		goto k
	}
	G = b + base.I32_extend16_s(F)>>7
k:
	if G == b {
		goto R
	}
	aH = 0
S:
	o = G ^ aH
a:
	ak = o
	goto B
P:
	if 65535 < u(b) {
		goto T
	}
	if u(b) < 56320 {
		goto U
	}
	at = 0
V:
	aV = i(*H(p.Add(a, base.MemoryEA(m, v(u(at+i(u(b)>>4)&268435454)), 11302144, 2))))
	E = aV<<2 + b&31
	goto e
T:
	if u(b) <= 1114111 {
		goto W
	}
	E = 3596
	goto e
U:
	at = 640
	goto V
W:
	if !(u(b) <= 919551) {
		E = 13368
		goto e
	}
	aW = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(b)>>10)&4194302)), 11306304, 2))))
	aX = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(b)>>4)&126+aW<<1)), 11302144, 2))))
	E = aX<<2 + b&31
	goto e
u:
	o = 105
	goto a
X:
	o = b ^ -1
	goto a
Q:
	au = i(u(F)>>3) & 8190
	x = au + 11298050
	av = i(*T(p.Add(a, base.MemoryEA(m, v(u(au)), 11298048, 2))))
	d = av & 65535
	if -1 < av {
		goto Y
	}
	if l1&7 != 0 {
		goto Z
	}
	if b == 73 {
		goto u
	}
	if b == 304 {
		*I(p.Add(a, u(ah))) = 11296400
		o = 2
		goto a
	}
l:
	if d&512 == 0 {
		goto aa
	}
	o = b ^ -1
	goto a
ab:
	if b == 304 {
		goto u
	}
	goto l
Y:
	if d&128 == 0 {
		goto l
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(d&127)), 11296144, 1))))
	ax = 2
	if d&256 != 0 {
		goto ac
	}
	ai = x + aw<<1
ad:
	ay = i(*H(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 2))))
	az = i(u(ay)>>4) & 15
	if az == 0 {
		goto l
	}
	*I(p.Add(a, u(ah))) = ai + ay&15<<1 + 2
	o = az
	goto a
Z:
	if b != 73 {
		goto ab
	}
	o = 305
	goto a
ac:
	ai = x + aw<<(uint(ax)%32) + ax
	goto ad
aa:
	if F&2 == 0 {
		goto v
	}
	if d&16 == 0 {
		goto v
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(d&15)), 11296144, 1))))
	if d&256 != 0 {
		goto ae
	}
	aY = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+aA<<1)), 0, 2))))
	aj = aY
af:
	if d&1024 != 0 {
		goto ag
	}
	aC = aj
ah:
	o = aC + b
	goto a
v:
	if d&2 == 0 {
		goto ai
	}
	aD = 1
aj:
	aE = -1
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(j(aE<<(uint(aD)%32))^j(aE))&d)), 11296144, 1))))
	if d&256 != 0 {
		goto ak
	}
	a1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+aF<<1)), 0, 2))))
	G = a1
	goto k
ae:
	aB = x + aA<<2
	aZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 2))))
	a0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aB)), 2, 2))))
	aj = aZ<<16 | a0
	goto af
ag:
	aC = 0 - aj
	goto ah
ai:
	if d&1 == 0 {
		goto X
	}
	aD = 0
	goto aj
ak:
	aG = x + aF<<2
	a2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 2))))
	a3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(aG)), 2, 2))))
	G = a2<<16 | a3
	goto k
R:
	aH = -1
	goto S
t:
	L = f
	goto j
}
func Fn60907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ae, f, af, ag, ah, H, ai, t, l, e, aj, ak, n, al, am, c i
	var w, d, an, J, ao, ap, aq, K, L, ar, as, N, at, x, au, av i
	var aw, ax, ay, az, aA, aB, aC, aD, aE, y, O, P, z, g, h, A i
	var aF, aG, o, aH, aI, aJ, Q, R, T, U, C, aK, D, E, V, aL i
	var aM, W, aN, aO, aP, X, Y, aQ, aR, aS, F, Z, q, j, aa, ab i
	var aT, ac, aU, aV, aW, aX, ad, aY, aZ, r, G, s i
	ae = m.G0
	f = ae - 16
	m.G0 = f
	af = *I(p.Add(a, base.MemoryEA(m, 0, 14888004, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if ag == 32 {
		H = 1
		goto l
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 4)))
	H = base.B2i32(ah != 0)
l:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 1))) = b(t)
	*I(p.Add(a, v(u(l4))+4)) = H
	*I(p.Add(a, v(u(l4))+8)) = t
	*I(p.Add(a, u(l4))) = t
	l = ai
m:
	if u(l2) <= u(l) {
		goto n
	}
	e = l
o:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 40, 4)))
	n = m.T0[ak].(func(*base.Module, i, i, i, i) i)(m, l0, f+4, e, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
	if am&7 != 0 {
		g = e
		goto c
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if c == 95 {
		g = e
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 4)))
	d = *I(p.Add(a, k[87]))
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if c != an {
		goto p
	}
	if w == 0 {
		goto h
	}
	J = 3
	*I(p.Add(a, u(l4))) = J
	*I(p.Add(a, u(l1))) = e + 1
	s = J
d:
	m.G0 = f + 16
	return s & 255
e:
	*I(p.Add(a, u(l4))) = r
	*I(p.Add(a, u(l1))) = G
	s = r
	goto d
q:
	r = 4
	G = q
	goto e
i:
	aT = *I(p.Add(a, k[88]))
	if u(j) < u(aT) {
		ad = ab
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = aa
	*I(p.Add(a, v(u(f))+8)) = Z
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 18527588, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 296, 4)))
	aV = Fn52314(m, ac, f+8, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if aV == 0 {
		goto s
	}
	aX = i(*B(p.Add(a, v(u(l4))+13)))
	ad = aX
r:
	if ad&255 == 0 {
		goto j
	}
	aY = *I(p.Add(a, k[89]))
	if u(j) < u(aY) {
		goto f
	}
j:
	if j == 0 {
		l = q
		goto m
	}
	goto q
t:
	aP = 65
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 1))) = b(aP)
	X = *I(p.Add(a, u(l3)))
	Y = h - X
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = Y
	aQ = i(*B(p.Add(a, u(h))))
	aR = *I(p.Add(a, k[87]))
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 1))))
	F = base.B2i32(aQ == aS)
	*B(p.Add(a, v(u(l4))+13)) = b(F)
	Z = X
	q = h + F
	j = A
	aa = Y
	ab = F
	goto i
n:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 4)))
	if aN != 0 {
		goto u
	}
	aO = *I(p.Add(a, u(l4)))
	s = aO
	goto d
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = g
	if u(g) < u(l2) {
		goto v
	}
	D = g
	E = g
	V = 0
w:
	aL = 65
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 1))) = b(aL)
	aM = 0
	*B(p.Add(a, v(u(l4))+13)) = b(aM)
	W = E - D
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = W
	Z = D
	q = E
	j = V
	aa = W
	ab = 0
	goto i
x:
	g = z
	goto c
b:
	return 0
a:
	if n != 0 {
		goto y
	}
	O = 1
z:
	if 0 < n {
		goto A
	}
	P = O
B:
	z = e + P
	if u(z) < u(l2) {
		e = z
		goto o
	}
	goto x
g:
	*B(p.Add(a, v(u(l4))+20)) = b(c)
	aE = i(*B(p.Add(a, u(d))))
	y = 0
	*B(p.Add(a, v(u(l4))+12)) = b(y)
	*I(p.Add(a, v(u(l4))+8)) = y
	*I(p.Add(a, v(u(l4))+4)) = base.B2i32(w != y) | base.B2i32(aE == 32)
	goto a
h:
	ao = i(*S(p.Add(a, v(u(d))+5)))
	if c == ao {
		goto k
	}
	ap = i(*S(p.Add(a, v(u(d))+6)))
	if c == ap {
		goto k
	}
	aq = i(*S(p.Add(a, v(u(d))+10)))
	if c != aq {
		goto C
	}
k:
	*I(p.Add(a, u(l1))) = e + 1
	K = i(*B(p.Add(a, u(e))))
	L = *I(p.Add(a, k[87]))
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 10, 1))))
	if K != ar {
		N = K
		goto D
	}
	*I(p.Add(a, v(u(l4))+24)) = 1
	as = i(*B(p.Add(a, u(e))))
	N = as
D:
	at = i(*S(p.Add(a, v(u(L))+6)))
	if N == at {
		goto E
	}
	x = 2
F:
	*I(p.Add(a, u(l4))) = x
	s = x
	goto d
p:
	if w != 0 {
		goto g
	}
	goto h
C:
	au = i(*B(p.Add(a, v(u(l4))+20)))
	if au != 32 {
		goto g
	}
	av = i(*S(p.Add(a, u(d))))
	if c != av {
		goto G
	}
	*I(p.Add(a, v(u(l4))+4)) = 1
	goto a
E:
	x = 3
	goto F
G:
	aw = i(*S(p.Add(a, v(u(d))+1)))
	if c == aw {
		*I(p.Add(a, v(u(l4))+4)) = 0
		goto a
	}
	ax = i(*S(p.Add(a, v(u(d))+2)))
	if c == ax {
		*I(p.Add(a, v(u(l4))+4)) = -1
		goto a
	}
	ay = i(*S(p.Add(a, v(u(d))+3)))
	if c == ay {
		az = *I(p.Add(a, v(u(l4))+8))
		*I(p.Add(a, v(u(l4))+8)) = az + 1
		goto a
	}
	aA = i(*S(p.Add(a, v(u(d))+4)))
	if c == aA {
		aB = *I(p.Add(a, v(u(l4))+8))
		*I(p.Add(a, v(u(l4))+8)) = aB + -1
		goto a
	}
	aC = i(*S(p.Add(a, v(u(d))+7)))
	if c != aC {
		goto g
	}
	aD = i(*B(p.Add(a, v(u(l4))+12)))
	*B(p.Add(a, v(u(l4))+12)) = b(base.B2i32(aD == 0))
	goto a
y:
	O = 0 - n
	goto z
A:
	P = n
	goto B
v:
	h = g
	A = 0
H:
	aF = *I(p.Add(a, v(u(l0))+108))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 40, 4)))
	o = m.T0[aG].(func(*base.Module, i, i, i, i) i)(m, l0, f+4, h, l2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	aI = i(*B(p.Add(a, v(u(f))+4)))
	if aI&7 != 0 {
		goto I
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if aJ&255 != 95 {
		goto t
	}
I:
	Q = 1
	R = A + Q
	if o != 0 {
		goto J
	}
	T = Q
K:
	if 0 < o {
		goto L
	}
	U = T
M:
	C = h + U
	if u(C) < u(l2) {
		h = C
		A = R
		goto H
	}
	aK = *I(p.Add(a, u(l3)))
	D = aK
	E = C
	V = R
	goto w
J:
	T = 0 - o
	goto K
L:
	U = o
	goto M
u:
	r = 3
	G = l
	goto e
f:
	r = 1
	G = q
	goto e
s:
	aZ = *I(p.Add(a, k[89]))
	if u(aZ) <= u(j) {
		goto j
	}
	goto f
	goto f
}
func Fn62416(m *base.Module, l0 int32, l1 int32) int32 {
	var Y u
	a := m.M
	var Z, aa, b, x, c, ab, y, ac, ad, z, ae, f, af, ag, ah, ai i
	var A, C, aj, ak, d, D, q, al, am, an, E, g, h, F, r, G i
	var H, K, L, ao, ap, N, O, aq, ar, e, P, s, as, at, au, Q i
	var l, n, R, t, S, T, V, av, aw, o i
	var w, W, ax, X j
	_, _, _, _ = aj, ao, aq, av
	Z = 0
	aa = m.G0
	b = aa - 320
	m.G0 = b
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if x == Z {
		goto e
	}
	c = x
l:
	Y++
	if Y&16383 == 0 {
		base.SpinRelax()
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if ab != l1 {
		goto m
	}
	y = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(16), 4))), u(y))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	if ac != 1 {
		o = y
		goto a
	}
	ad = i(base.AtomicRmwOrU32(U(p.Add(a, base.AtomicEA(m, c, i(8), 4))), base.Ui32(i(-2147483648))))
	if ad&2147483647 == 0 {
		goto f
	}
	z = 8
n:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 8))) = 250000000
	ae = m.G0
	f = ae - 16
	m.G0 = f
	w = *J(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8)))
	if w < 1 {
		goto g
	}
	W = base.I64_div_u_s(w, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = W
	ax = W*3294967296 + w
	*U(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = u(ax)
	af = m.G1
o:
	ag = Fn9094(m, f, f)
	a = m.M
	if ag != -1 {
		goto g
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(af+28)), 0, 4)))
	if ah == 27 {
		goto o
	}
g:
	m.G0 = f + 16
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(8), 4)))))
	A = ai & 2147483647
	if A == 0 {
		goto f
	}
	C = z + -1
	if C != 0 {
		z = C
		goto n
	}
	*I(p.Add(a, v(u(b))+176)) = l1
	*I(p.Add(a, v(u(b))+180)) = A
	aj = Fn9423(m, b+192, 128, 494285, b+176)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	d = 63
p:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[90]))), 0, 1))))
	if D == 47 {
		goto h
	}
	if D == 92 {
		goto h
	}
	d = d + -1
	goto p
a:
	m.G0 = b + 320
	return o
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = l1
	aq = Fn9423(m, b+192, 128, 495566, b+80)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	e = 63
q:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[90]))), 0, 1))))
	if P == 47 {
		goto i
	}
	if P == 92 {
		goto i
	}
	e = e + -1
	goto q
m:
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	if O != 0 {
		c = O
		goto l
	}
	goto e
f:
	X = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = X
	N = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = X
	o = N
	goto a
b:
	return 0
h:
	q = 0
	if j(1)<<(uint(base.I64_extend_i32_u(d+-3))%64)&17188323328 == 0 {
		g = q
		goto c
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[91]))), 0, 1))))
	if al != 112 {
		g = q
		goto c
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[92]))), 0, 1))))
	if am != 108 {
		g = q
		goto c
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[93]))), 0, 1))))
	if an == 95 {
		goto r
	}
	E = 0
s:
	g = E
c:
	h = 59
t:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[93]))), 0, 1))))
	if F == 47 {
		goto j
	}
	if F == 92 {
		goto j
	}
	r = -1
	G = h + r
	if G != r {
		h = G
		goto t
	}
	H = r
u:
	*J(p.Add(a, base.MemoryEA(m, v(u(b+152)), 0, 8))) = 11071
	*I(p.Add(a, base.MemoryEA(m, v(u(b+144)), 0, 4))) = 1048576
	*I(p.Add(a, base.MemoryEA(m, v(u(b+140)), 0, 4))) = H + 510992
	*I(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 4))) = 64
	K = 128
	*J(p.Add(a, base.MemoryEA(m, v(u(b+K)), 0, 8))) = 213
	*I(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 4))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(b+116)), 0, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 4))) = 512
	*J(p.Add(a, v(u(b))+104)) = 1
	*I(p.Add(a, v(u(b))+96)) = 65536
	*I(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 4))) = b + 192
	L = 1
	ao = Fn16056(m, L, b+96)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	o = L
	goto a
r:
	E = 305676
	goto s
j:
	H = h
	goto u
i:
	s = 0
	if j(1)<<(uint(base.I64_extend_i32_u(e+-3))%64)&17188323328 == 0 {
		l = s
		goto d
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[91]))), 0, 1))))
	if as != 112 {
		l = s
		goto d
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[92]))), 0, 1))))
	if at != 108 {
		l = s
		goto d
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[93]))), 0, 1))))
	if au == 95 {
		goto v
	}
	Q = 0
w:
	l = Q
d:
	n = 59
x:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[93]))), 0, 1))))
	if R == 47 {
		goto k
	}
	if R == 92 {
		goto k
	}
	t = -1
	S = n + t
	if S != t {
		n = S
		goto x
	}
	T = t
y:
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = 11071
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = 1048576
	*I(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 4))) = T + 510992
	V = 64
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = 229
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 128
	*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = 512
	*J(p.Add(a, v(u(b))+8)) = 1
	*I(p.Add(a, u(b))) = 65536
	*I(p.Add(a, base.MemoryEA(m, v(u(b+V)), 0, 4))) = b + 192
	av = Fn16056(m, 1, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	o = 2
	goto a
v:
	Q = 305676
	goto w
k:
	T = n
	goto y
}
func Fn65139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var q, e, h, g, r, s, t, w, d, f, x, y, k, l, z, A i
	var a, B, C, D, c, n i
	var o, E, F, G j
	q = m.G0
	e = q - 48
	m.G0 = e
	h = 1
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if g == 0 {
		n = h
		goto e
	}
	r = *I(p.Add(b, base.MemoryEA(m, v(u(g)), 0, 4)))
	s = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, g)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if t == 0 {
		c = h
		goto b
	}
	d = 1
	if 131071 < l3 {
		goto f
	}
	if 511 < l3 {
		goto g
	}
	if 31 < l3 {
		goto h
	}
	o = l3 + -1
	if v(o) <= 7 {
		goto i
	}
	if l3 != 16 {
		c = d
		goto b
	}
	a = 4
a:
	B = Fn22758(m, g, l1, l2, a, l4, l5, l6, l7, l8)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	c = B
b:
	n = c
e:
	m.G0 = e + 48
	return n
d:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a = 1
	goto a
c:
	if l2 != 0 {
		a = f
		goto a
	}
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 36, 8))) = 0
	x = *I(p.Add(b, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(b, v(u(e))+8)) = x
	E = *J(p.Add(b, base.MemoryEA(m, v(u(l5)), 4, 8)))
	*J(p.Add(b, v(u(e))+12)) = E
	F = *J(p.Add(b, base.MemoryEA(m, v(u(l5)), 12, 8)))
	*J(p.Add(b, v(u(e))+20)) = F
	G = *J(p.Add(b, base.MemoryEA(m, v(u(l5)), 20, 8)))
	*J(p.Add(b, v(u(e))+28)) = G
	y = *I(p.Add(b, base.MemoryEA(m, v(u(l5)), 36, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 44, 4))) = y
	k = *I(p.Add(b, v(u(l5))+32))
	switch k {
	case 0:
		goto l
	case 1, 2, 3:
		l = k
		goto m
	default:
	}
	l = -2
m:
	*I(p.Add(b, v(u(e))+40)) = l
l:
	z = Fn22758(m, g, l1, 0, f, l4, e+8, 40, l7, l8)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	c = z
	goto b
n:
	f = 11
	goto c
o:
	a = 254
	goto a
p:
	a = 253
	goto a
q:
	a = 251
	goto a
r:
	a = 249
	goto a
s:
	a = 247
	goto a
t:
	a = 245
	goto a
u:
	a = 243
	goto a
v:
	f = 19
	goto c
w:
	f = 17
	goto c
x:
	a = 15
	goto a
y:
	a = 13
	goto a
z:
	a = 9
	goto a
A:
	a = 5
	goto a
B:
	a = 3
	goto a
C:
	a = 2
	goto a
f:
	if 33554431 < l3 {
		goto D
	}
	if 2097151 < l3 {
		goto E
	}
	if 524287 < l3 {
		goto F
	}
	if l3 == 131072 {
		goto w
	}
	if l3 != 262144 {
		c = d
		goto b
	}
	f = 18
	goto c
g:
	if 8191 < l3 {
		goto G
	}
	if 2047 < l3 {
		goto H
	}
	if l3 == 512 {
		goto z
	}
	if l3 != 1024 {
		c = d
		goto b
	}
	f = 10
	goto c
h:
	if 127 < l3 {
		goto I
	}
	if l3 == 32 {
		goto A
	}
	if l3 != 64 {
		c = d
		goto b
	}
	a = 6
	goto a
i:
	switch base.I32_wrap_i64(o) {
	default:
		a = 0
		goto a
	case 1:
		goto k
	case 2, 4, 5, 6:
		c = d
		goto b
	case 3:
		goto C
	case 7:
		goto B
	}
I:
	if l3 == 128 {
		f = 7
		goto c
	}
	if l3 != 256 {
		c = d
		goto b
	}
	a = 8
	goto a
G:
	if 32767 < l3 {
		goto J
	}
	if l3 == 8192 {
		goto y
	}
	if l3 != 16384 {
		c = d
		goto b
	}
	f = 14
	goto c
H:
	if l3 == 2048 {
		goto n
	}
	if l3 != 4096 {
		c = d
		goto b
	}
	f = 12
	goto c
J:
	if l3 == 32768 {
		goto x
	}
	if l3 != 65536 {
		c = d
		goto b
	}
	a = 16
	goto a
D:
	if 536870911 < l3 {
		goto K
	}
	if 134217727 < l3 {
		goto L
	}
	if l3 == 33554432 {
		goto s
	}
	if l3 != 67108864 {
		c = d
		goto b
	}
	a = 248
	goto a
E:
	if 8388607 < l3 {
		goto M
	}
	if l3 == 2097152 {
		goto u
	}
	if l3 != 4194304 {
		c = d
		goto b
	}
	a = 244
	goto a
F:
	if l3 == 524288 {
		goto v
	}
	if l3 != 1048576 {
		c = d
		goto b
	}
	a = 20
	goto a
M:
	if l3 == 8388608 {
		goto t
	}
	if l3 != 16777216 {
		c = d
		goto b
	}
	a = 246
	goto a
K:
	if 2147483647 < l3 {
		goto N
	}
	if l3 == 536870912 {
		goto q
	}
	if l3 != 1073741824 {
		c = d
		goto b
	}
	a = 252
	goto a
L:
	if l3 == 134217728 {
		goto r
	}
	if l3 != 268435456 {
		c = d
		goto b
	}
	a = 250
	goto a
N:
	if l3 == 2147483648 {
		goto p
	}
	if l3 == 4294967296 {
		goto o
	}
	if l3 != 8589934592 {
		c = d
		goto b
	}
	a = 255
	goto a
j:
	return 0
}
func Fn65342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var aG, Y, aH, aI, q, g, G, h, Z, j, A, aa, ab, ac, k, aJ i
	var aK, r, aL, ad, ae, H, J, K, af, ag, ah, ai, aj, L, ak, aM i
	var aN, aO, aP, al, s, l, n, am, an, t, w, C, x, D, y, e i
	var aQ, aR, aS, aT, aU, aV, aW, aX, ao, N, aY, aZ, O, P, ap, aq i
	var ar, c, o, z, a0, a1, a2, a3, a4, a5, a6, a7, as, at, au, Q i
	var a8, f, R, a9, ba, E, bb, bc, bd, be, bf, bg, bh, bi, bj, av i
	var bk, aw, bl, S, b, ax, T, U, V, ay, az, aA, aB, aC, W, bm i
	var bn, bo, bp, bq, br, bs, F, aD, bt, bu, bv, bw, bx, by, bz, bA i
	var bB, aE, aF, X, d i
	aG = 0
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 23988280, 4)))
	if Y == aG {
		goto k
	}
	aH = m.T0[Y].(func(*base.Module, i) i)(m, l8)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto c
	}
k:
	q = l1
	g = l3
	G = -1
l:
	if g == l4 {
		X = q
		goto d
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	Z = base.B2i32(l6 == h)
	if l7 == h {
		t = q
		w = g
		C = h
		x = G
		D = Z
		goto e
	}
	if l6 == h {
		t = q
		w = g
		C = h
		x = G
		D = Z
		goto e
	}
	j = q
	A = g
	aa = h
m:
	ab = A + 1
	if ab == l4 {
		goto n
	}
	ac = ab
o:
	if l5 == aa {
		goto p
	}
	k = A
q:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 4)))
	r = m.T0[aK].(func(*base.Module, i, i, i) i)(m, l0, k, l4)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if r == 0 {
		goto r
	}
	ad = 1
	ae = j + r
	if u(l2) < u(ae) {
		d = ad
		goto b
	}
	H = 0
	if r == H {
		L = H
		goto g
	}
	J = j
	K = k
	af = r
s:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if ag != ah {
		goto t
	}
	ai = 1
	aj = af + -1
	if aj != 0 {
		J = J + ai
		K = K + ai
		af = aj
		goto s
	}
	L = H
g:
	if L != 0 {
		d = ad
		goto b
	}
	s = ae
	l = k + r
u:
	if l == l4 {
		X = s
		goto d
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	am = base.B2i32(l6 == n)
	an = 1
	if l7 == n {
		t = s
		w = l
		C = n
		x = an
		D = am
		goto e
	}
	if l6 != n {
		j = s
		A = l
		aa = n
		goto m
	}
	t = s
	w = l
	C = n
	x = an
	D = am
e:
	if D == 0 {
		O = t
		P = w
		ap = C
		goto v
	}
	y = t
	e = w + 1
w:
	if y == l2 {
		d = x
		goto b
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	aS = m.T0[aR].(func(*base.Module, i, i, i) i)(m, l0, y, l2)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto x
	}
	ao = 1
y:
	N = y + ao
	if u(l4) <= u(e) {
		goto z
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if l6 == aY {
		y = N
		e = e + 1
		goto w
	}
z:
	if e == l4 {
		X = N
		goto d
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	O = N
	P = e
	ap = aZ
v:
	if l7 != ap&255 {
		q = O
		g = P
		G = x
		goto l
	}
	aq = 0
	ar = P + 1
	if ar == l4 {
		d = aq
		goto b
	}
	c = O
	o = ar
A:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if l7 == z {
		at = c
		goto B
	}
	if l6 != z {
		goto C
	}
	if c == l2 {
		goto c
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4)))
	a2 = m.T0[a1].(func(*base.Module, i, i, i) i)(m, l0, c, l2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto D
	}
	as = 1
E:
	at = c + as
B:
	au = o + 1
	if au == l4 {
		d = aq
		goto b
	}
	c = at
	o = au
	goto A
c:
	return -1
a:
	return 0
b:
	return d
d:
	d = base.B2i32(X != l2)
	goto b
r:
	if j != l2 {
		goto F
	}
	return 1
n:
	ac = A
	goto o
p:
	k = ac
	goto q
t:
	L = ag - ah
	goto g
F:
	ak = *I(p.Add(a, v(u(l0))+48))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak+aM)), 0, 1))))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak+aO)), 0, 1))))
	if aN != aP {
		d = 1
		goto b
	}
	al = 1
	s = j + al
	l = k + al
	goto u
x:
	aU = *I(p.Add(a, v(u(l0))+108))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4)))
	aW = m.T0[aV].(func(*base.Module, i, i, i) i)(m, l0, y, l2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ao = aW
	goto y
C:
	if c == l2 {
		goto c
	}
	if l5 != z {
		f = o
		R = z
		goto h
	}
	Q = o + 1
	if Q == l4 {
		f = o
		R = z
		goto h
	}
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	f = Q
	R = a8
h:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 4, 4)))
	E = m.T0[ba].(func(*base.Module, i, i, i) i)(m, l0, f, l4)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *I(p.Add(a, v(u(l0))+108))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 4, 4)))
	be = m.T0[bd].(func(*base.Module, i, i, i) i)(m, l0, f, l4)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		av = 1
		goto G
	}
	bg = *I(p.Add(a, v(u(l0))+108))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 4, 4)))
	bi = m.T0[bh].(func(*base.Module, i, i, i) i)(m, l0, f, l4)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	av = bi
G:
	bk = *I(p.Add(a, v(u(l0))+48))
	aw = 255
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk+R&aw)), 0, 1))))
	S = c
H:
	if u(l2) <= u(S) {
		goto c
	}
	b = S
I:
	if E == 0 {
		goto J
	}
	ax = b + E
	if u(l2) < u(ax) {
		goto f
	}
	T = 0
	if E == T {
		W = T
		goto i
	}
	U = b
	V = f
	ay = E
K:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if az != aA {
		goto L
	}
	aB = 1
	aC = ay + -1
	if aC != 0 {
		U = U + aB
		V = V + aB
		ay = aC
		goto K
	}
	W = T
i:
	if W == 0 {
		F = ax
		goto j
	}
f:
	bu = *I(p.Add(a, v(u(l0))+108))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 4, 4)))
	bw = m.T0[bv].(func(*base.Module, i, i, i) i)(m, l0, b, l2)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != 0 {
		goto M
	}
	aE = 1
N:
	aF = b + aE
	if u(l2) <= u(aF) {
		goto c
	}
	b = aF
	goto I
D:
	a4 = *I(p.Add(a, v(u(l0))+108))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 4, 4)))
	a6 = m.T0[a5].(func(*base.Module, i, i, i) i)(m, l0, c, l2)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	as = a6
	goto E
j:
	aD = Fn65342(m, l0, F, l2, f+av, l4, l5, l6, l7, l8+1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if aD < 1 {
		d = aD
		goto b
	}
	if F == l2 {
		goto c
	}
	S = F
	goto H
J:
	bm = *I(p.Add(a, v(u(l0))+108))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 4, 4)))
	bo = m.T0[bn].(func(*base.Module, i, i, i) i)(m, l0, b, l2)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		goto f
	}
	bq = *I(p.Add(a, v(u(l0))+48))
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(bq+br)), 0, 1))))
	if bs != bl&aw {
		goto f
	}
	F = b + 1
	goto j
L:
	W = az - aA
	goto i
M:
	by = *I(p.Add(a, v(u(l0))+108))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 4, 4)))
	bA = m.T0[bz].(func(*base.Module, i, i, i) i)(m, l0, b, l2)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aE = bA
	goto N
}
func Fn65604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, j, D, d, f, e, k, q, R, T, U, E, V, F, W, X i
	var Y, r, Z, aa, ab, b, c, l, s, ac, G, ad, J, ae, af, t i
	var ag, ah, ai, g, n, K, L, N, O, P, Q, aj, ak, al, am, an i
	var w, ao, ap, aq, ar, ay, as, at, az, o, aA, au, av, aB, x, aw i
	var y, z, A, C, ax i
	h = l3 + l4
	j = l1 + l2
	if l2 == 0 {
		A = l1
		C = l3
		goto c
	}
	if l4 == 0 {
		A = l1
		C = l3
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	d = l1
	f = 0
	e = l3
h:
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	q = k & 255
	if k <= -1 {
		goto i
	}
	b = q
	c = 1
a:
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	s = l & 255
	if -1 < l {
		g = s
		n = 1
		goto d
	}
	if 4294967263 < u(l) {
		goto j
	}
	if u(l) < 4294967234 {
		goto b
	}
	if u(h) < u(e+2) {
		goto b
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if ac&192 != 128 {
		goto b
	}
	g = ac&63 | s<<6&1984
	n = 2
d:
	if c < 1 {
		goto b
	}
	if n != 0 {
		goto k
	}
b:
	K = h - e
	L = j - d
	if K < L {
		goto l
	}
	N = L
m:
	O = 0
	if N == O {
		w = O
		goto e
	}
	P = d
	Q = e
	aj = N
n:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if ak != al {
		goto o
	}
	am = 1
	an = aj + -1
	if an != 0 {
		P = P + am
		Q = Q + am
		aj = an
		goto n
	}
	w = O
e:
	if w != 0 {
		goto p
	}
	ao = L - K
q:
	return ao
c:
	if l5 != 0 {
		goto r
	}
	ax = j - A
s:
	return C - h + ax
t:
	A = z
	C = y
	goto c
i:
	if 4294967263 < u(k) {
		goto u
	}
	R = 0
	if u(k) < 4294967234 {
		b = f
		c = R
		goto a
	}
	if u(d+2) <= u(j) {
		goto v
	}
	b = f
	c = -102
	goto a
u:
	if 4294967279 < u(k) {
		goto w
	}
	if u(d+3) <= u(j) {
		goto x
	}
	b = f
	c = -103
	goto a
v:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if T&192 != 128 {
		b = f
		c = R
		goto a
	}
	b = T&63 | q<<6&1984
	c = 2
	goto a
w:
	if u(d+4) <= u(j) {
		goto y
	}
	b = f
	c = -104
	goto a
x:
	U = 0
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 2))))
	if E&49344 != 32896 {
		b = f
		c = U
		goto a
	}
	V = q << 12 & 61440
	F = V | E<<6&4032
	W = F | i(u(E)>>8)&63
	if u(F) < 2048 {
		b = W
		c = U
		goto a
	}
	if u(V) < 57344 {
		goto z
	}
	X = 3
A:
	if 55295 < u(F) {
		goto B
	}
	Y = 3
C:
	b = W
	c = Y
	goto a
z:
	X = 0
	goto A
B:
	Y = X
	goto C
y:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if r&-1061109512 != -2139062032 {
		b = f
		c = 0
		goto a
	}
	Z = 4
	aa = r<<(uint(Z)%32)&258048 | q<<18&1835008
	if u(aa+-1114112) < 4293918720 {
		goto D
	}
	ab = Z
E:
	b = i(u(r)>>10)&4032 | i(u(r)>>24)&63 | aa
	c = ab
	goto a
D:
	ab = 0
	goto E
k:
	ap = *I(p.Add(a, v(u(l0))+12))
	aq = 65533
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if u(ar) < u(b) {
		o = aq
		goto f
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ay+i(u(b)>>6)&67108860)), 0, 4)))
	if as != 0 {
		goto F
	}
	o = b
f:
	if u(ar) < u(g) {
		x = aq
		goto g
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(aA+i(u(g)>>6)&32764)), 0, 4)))
	if au != 0 {
		goto G
	}
	x = g
g:
	if o == x {
		goto H
	}
	if u(x) < u(o) {
		goto I
	}
	aw = -1
J:
	return aw
j:
	if 4294967279 < u(l) {
		goto K
	}
	if u(h) < u(e+3) {
		goto b
	}
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))))
	if G&49344 != 32896 {
		goto b
	}
	ad = s << 12 & 61440
	J = ad | G<<6&4032
	if u(J) < 2048 {
		goto b
	}
	if u(ad) < 57344 {
		goto L
	}
	ae = 3
M:
	if 55295 < u(J) {
		goto N
	}
	af = 3
O:
	g = J | i(u(G)>>8)&63
	n = af
	goto d
K:
	if u(h) < u(e+4) {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if t&-1061109512 != -2139062032 {
		goto b
	}
	ag = 4
	ah = t<<(uint(ag)%32)&258048 | s<<18&1835008
	if u(ah+-1114112) < 4293918720 {
		goto P
	}
	ai = ag
Q:
	g = i(u(t)>>10)&4032 | i(u(t)>>24)&63 | ah
	n = ai
	goto d
L:
	ae = 0
	goto M
N:
	af = ae
	goto O
P:
	ai = 0
	goto Q
l:
	N = K
	goto m
o:
	w = ak - al
	goto e
p:
	ao = w
	goto q
F:
	if ap&32768 != 0 {
		goto R
	}
	at = 8
S:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(as+b&255*12+at)), 0, 4)))
	o = az
	goto f
R:
	at = 4
	goto S
G:
	if ap&32768 != 0 {
		goto T
	}
	av = 8
U:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(au+g&255*12+av)), 0, 4)))
	x = aB
	goto g
T:
	av = 4
	goto U
H:
	y = e + n
	z = d + c
	if u(j) <= u(z) {
		A = z
		C = y
		goto c
	}
	if u(y) < u(h) {
		d = z
		f = o
		e = y
		goto h
	}
	goto t
I:
	aw = 1
	goto J
r:
	ax = 0
	goto s
}
func Fn65659(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var aB, X, k, n, z, o, A, Y, c, l, f, b, Z, aa, ab, C i
	var ac, ad, ae, aC, D, q, af, E, r, F, s, aD, ag, G, H, t i
	var J, K, w, aE, ah, ai, L, d, e, aj, N, ak, O, P, al, aF i
	var am, g, x, y, Q, an, aG, R, ao, S, aH, ap, T, aI, aq, h i
	var ar, as, V, at i
	var aJ, au, av, aw, ax, W, ay, az, aA j
	aB = m.G0
	X = aB - 16
	if l1 != 0 {
		goto k
	}
	k = l0
l:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if n == 9 {
		goto c
	}
	if n == 32 {
		goto c
	}
	if n == 0 {
		goto m
	}
	c = X + 12
	l = k
	f = n
	b = k + 65535
n:
	if f != 45 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = -1
	Z = l + 1
	if Z == b {
		h = c
		goto a
	}
	C = Z
	ac = 8
	ad = 368547758
	ae = 92233720
p:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	D = aC
	q = C
	af = ac
	E = ad
	r = ae
q:
	if D&255 != 48 {
		goto r
	}
	F = q
s:
	s = F + 1
	if s != b {
		goto t
	}
	V = 0
	at = b
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = at
	if f == 45 {
		goto v
	}
	aA = base.I64_extend_i32_u(V)
w:
	return aA
d:
	V = ar
	at = as
	goto u
b:
	*I(p.Add(a, u(l2))) = 34
	if f == 45 {
		goto x
	}
	az = -1
y:
	return az
e:
	return ay
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 33
	ay = 0
	goto e
k:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l0 == z {
		h = l1
		goto a
	}
	o = l0
z:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if A == 32 {
		goto A
	}
	if A != 9 {
		c = l1
		l = o
		f = A
		b = z
		goto n
	}
A:
	Y = o + 1
	if Y != z {
		o = Y
		goto z
	}
	h = l1
	goto a
m:
	h = X + 12
	goto a
c:
	k = k + 1
	goto l
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if aa != 43 {
		D = aa
		q = l
		af = 15
		E = 737095516
		r = 184467440
		goto q
	}
	ab = l + 1
	if ab == b {
		h = c
		goto a
	}
	C = ab
	ac = 15
	ad = 737095516
	ae = 184467440
	goto p
f:
	if u(b) < u(H) {
		goto B
	}
	J = H
C:
	if t == J {
		d = G
		e = t
		goto D
	}
	K = G
	w = t
E:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	ah = (aE + -48) & 255
	if 9 < u(ah) {
		ar = K
		as = w
		goto d
	}
	ai = K*10 + ah
	L = w + 1
	if L != J {
		K = ai
		w = L
		goto E
	}
	d = ai
	e = L
D:
	if e == b {
		ar = d
		as = e
		goto d
	}
	aj = e + 9
	if u(b) < u(aj) {
		goto F
	}
	N = aj
G:
	ak = 0
	O = ak
	P = ak
H:
	al = e + O
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	am = (aF + -48) & 255
	if 9 < u(am) {
		Q = al
		an = P
		goto I
	}
	g = P*10 + am
	x = O + 1
	y = e + x
	if y != N {
		O = x
		P = g
		goto H
	}
	if N != b {
		goto J
	}
	if x == 9 {
		goto g
	}
	Q = y
	an = g
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = Q
	aJ = j(*U(p.Add(a, base.MemoryEA(m, v(u((Q-e)<<2)), 14720672, 4))))
	au = aJ*base.I64_extend_i32_u(d) + base.I64_extend_i32_u(an)
	if f == 45 {
		goto K
	}
	av = au
L:
	return av
r:
	ag = D + -48
	if 9 < u(ag&255) {
		h = c
		goto a
	}
	G = ag & 255
	H = q + 9
	t = q + 1
	goto f
M:
	G = 0
	H = F + 10
	t = s
	goto f
t:
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if aD == 48 {
		F = s
		goto s
	}
	goto M
B:
	J = b
	goto C
F:
	N = b
	goto G
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = S
	W = base.I64_extend_i32_u(g)*10 + base.I64_extend_i32_u(d)*10000000000 + base.I64_extend_i32_u(R)&255
	if f != 45 {
		ay = W
		goto e
	}
	if 9223372036854775808 < v(W) {
		goto b
	}
	return 0 - W
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = y
	aw = base.I64_extend_i32_u(d)*1000000000 + base.I64_extend_i32_u(g)
	if f == 45 {
		goto N
	}
	ax = aw
O:
	return ax
J:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	R = aG + -48
	if 9 < u(R&255) {
		goto g
	}
	ao = e + x
	S = ao + 1
	if S == b {
		goto h
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	ap = aH + -48
	if 9 < u(ap&255) {
		goto h
	}
	T = ao + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = T
	if T == b {
		goto P
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if u((aI+-48)&255) < 10 {
		goto b
	}
	if u(d) <= u(r) {
		goto i
	}
	goto b
K:
	av = 0 - au
	goto L
i:
	aq = ap + R*10
	if d != r {
		goto j
	}
	if u(E) < u(g) {
		goto b
	}
	if g != E {
		goto j
	}
	if u(af) < u(aq&255) {
		goto b
	}
j:
	return base.I64_extend_i32_u(g)*100 + base.I64_extend_i32_u(d)*100000000000 + base.I64_extend_i32_u(aq)&255
P:
	if u(r) < u(d) {
		goto b
	}
	goto i
N:
	ax = 0 - aw
	goto O
x:
	az = j(-9223372036854775807 - 1)
	goto y
v:
	aA = base.I64_extend_i32_s(0 - V)
	goto w
}
func Fn66435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, h, at, x, l, y, aW, bS, bT, au, aX, K, av, aY, aZ, o i
	var a0, a1, L, N, a2, q, a3, a4, aw, ax, ay, bU, bV, bW, bX, bY i
	var bZ, b0, b1, a5, j, O, b2, b3, P, Q, az, R, T, a6, z, a7 i
	var a8, a9, U, V, W, b4, ba, bb, bc, A, r, bd, be, b5, s, k i
	var aA, aB, aC, b6, b7, b8, b9, aD, aE, bf, bg, bh, bi, bj, ca, bk i
	var e, d, bl, bm, X, Y, Z, aF, bn, bo, aG, aH, C, D, n, bp i
	var cb, cc, aI, bq, aa, aJ, br, aK, t, bs, ab, ac, bt, E, bu, bv i
	var ad, ae, af, cd, ce, cf, cg, bw, bx, by, aL, w, ag, aM, bz, bA i
	var bB, aN, ch, ah, f, ci, cj, F, ai, aO, aj, ak, bC, G, bD, bE i
	var bF, al, am, an, bG, bH, ao, ap, aq, aP, bI, bJ, bK, aQ, ck, bL i
	var bM, H, g, bN, ar, cl, aR, aS, aT, cm, cn, co, cp, aU, aV, bO i
	var bP, bQ, bR, c, as i
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if J <= -1 {
		goto k
	}
	h = 0
	if l0 == l1 {
		e = h
		goto b
	}
	at = l0 + 1
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if 64 < x {
		bb = at
		bc = x
		goto l
	}
	if x <= 48 {
		goto A
	}
	K = x
	av = at
B:
	if u(K) < 58 {
		aZ = K
		o = av
		goto m
	}
	A = K
	r = av
c:
	bd = A & 255
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(bd)), 14735424, 1))))
	if bd != 118 {
		s = be
		k = r
		goto n
	}
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	if b5 != 0 {
		e = h
		goto b
	}
	s = be
	k = r
n:
	if base.I32_extend8_s(s) <= -1 {
		goto C
	}
	bi = k
	bj = s
D:
	ca = *I(p.Add(a, u(l3)))
	bk = ca + 1
	*I(p.Add(a, u(l3))) = bk
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 14, 1))) = b(bj)
	*I(p.Add(a, u(l2))) = bk
	e = bi
b:
	return e
k:
	d = 0
	if l0 == l1 {
		c = d
		goto a
	}
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if u((bl+-58)&255) < 247 {
		c = d
		goto a
	}
	bm = bl + -48
	if l0+1 == l1 {
		aG = bm
		goto o
	}
	X = -8
	Y = bm
E:
	Z = l0 + X
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(Z+9)), 0, 1))))
	if u((aF+-58)&255) < 246 {
		goto F
	}
	if X == 0 {
		aG = Y
		goto o
	}
	bn = Y*10 + aF + -48
	bo = X + 1
	if l0+bo+9 != l1 {
		X = bo
		Y = bn
		goto E
	}
	aG = bn
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = aG
	as = 0
e:
	return as
l:
	A = bc
	r = bb
	goto c
f:
	if O&255 != 46 {
		bb = j
		bc = O
		goto l
	}
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	b3 = b2 | 32
	*B(p.Add(a, v(u(l2))+12)) = b(b3)
	if j == l1 {
		e = h
		goto b
	}
	P = j + 1
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	az = Q + -48
	if 9 < u(az&255) {
		goto G
	}
	if P == l1 {
		U = Q
		V = P
		W = az
		goto g
	}
	R = 0
	T = az
H:
	a6 = j + R
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(a6+1)), 0, 1))))
	if u((z+-58)&255) < 246 {
		goto I
	}
	if R == 8 {
		U = z
		V = j + 10
		W = T
		goto g
	}
	a7 = T*10 + z + -48
	a8 = 1
	a9 = R + a8
	if j+a9+a8 != l1 {
		R = a9
		T = a7
		goto H
	}
	U = z
	V = l1
	W = a7
g:
	*I(p.Add(a, v(u(l2))+8)) = W
	A = U
	r = V
	goto c
J:
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	b0 = bZ | 32
	*B(p.Add(a, v(u(l2))+12)) = b(b0)
	if l == l1 {
		e = h
		goto b
	}
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	a5 = 1
	*I(p.Add(a, u(l3))) = J + a5
	*I(p.Add(a, v(u(l2))+4)) = -2 - J
	j = l + a5
	O = b1
	goto f
m:
	a0 = aZ & 255
	a1 = a0 + -48
	if o == l1 {
		aw = a0
		ax = o
		ay = a1
		goto p
	}
	L = 0
	N = a1
K:
	a2 = o + L
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 1))))
	if u((q+-58)&255) < 246 {
		goto L
	}
	if L != 8 {
		goto M
	}
	aw = q
	ax = o + 9
	ay = N
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = ay
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	bV = bU | 32
	*B(p.Add(a, v(u(l2))+12)) = b(bV)
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 14735424, 1))))
	s = bW
	k = ax
	goto n
N:
	aY = y & 255
	if aY == 42 {
		goto J
	}
	if aY != 48 {
		j = l
		O = y
		goto f
	}
	aZ = y
	o = l
	goto m
A:
	l = at
	y = x
O:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(y&255)), 14735424, 1))))
	if aW&224 != 192 {
		goto N
	}
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	bT = bS | aW&31
	*B(p.Add(a, v(u(l2))+12)) = b(bT)
	if l == l1 {
		e = h
		goto b
	}
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	aX = l + 1
	if au < 49 {
		l = aX
		y = au
		goto O
	}
	K = au
	av = aX
	goto B
L:
	if q == 36 {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = N
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	bY = bX | 32
	*B(p.Add(a, v(u(l2))+12)) = b(bY)
	j = a2 + 1
	O = q
	goto f
Q:
	aw = q
	ax = l1
	ay = a3
	goto p
M:
	a3 = N*10 + q + -48
	a4 = L + 1
	if o+a4 != l1 {
		L = a4
		N = a3
		goto K
	}
	goto Q
P:
	if J != 0 {
		return 0
	}
	*I(p.Add(a, u(l3))) = -1
	goto k
G:
	if Q != 42 {
		goto R
	}
	if P == l1 {
		e = h
		goto b
	}
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1, 1))))
	ba = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l3))) = ba + 1
	*I(p.Add(a, v(u(l2))+8)) = -2 - ba
	A = b4
	r = j + 2
	goto c
I:
	U = z
	V = a6 + 2
	W = T
	goto g
R:
	*I(p.Add(a, v(u(l2))+8)) = 0
	A = Q
	r = P
	goto c
C:
	if 191 < u(s&255) {
		e = h
		goto b
	}
	if k == l1 {
		e = h
		goto b
	}
	aA = k + 1
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	aC = s & 63
	if aC != 0 {
		goto q
	}
	if aB&255 != 104 {
		goto q
	}
	b6 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 13, 1))) = b(b6)
	if aA == l1 {
		e = h
		goto b
	}
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))))
	aD = k + 2
	aE = b7
r:
	bf = aE & 255
	if bf == 118 {
		e = h
		goto b
	}
	bg = 0
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(bf)), 14735424, 1))))
	if bh < bg {
		e = bg
		goto b
	}
	bi = aD
	bj = bh
	goto D
q:
	if aC != 2 {
		goto s
	}
	if aB&255 != 108 {
		goto s
	}
	b8 = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 13, 1))) = b(b8)
	if aA == l1 {
		e = h
		goto b
	}
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))))
	aD = k + 2
	aE = b9
	goto r
s:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 13, 1))) = b(aC)
	aD = aA
	aE = aB
	goto r
a:
	as = c
	goto e
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = Y
	if aF != 36 {
		c = d
		goto a
	}
	if Z+10 == l1 {
		c = d
		goto a
	}
	aH = Z + 11
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(Z+10)), 0, 1))))
	if 64 < C {
		bL = C
		bM = aH
		goto t
	}
	if C <= 48 {
		goto S
	}
	aa = C
	aJ = aH
T:
	if u(aa) < 58 {
		aK = aa
		t = aJ
		goto u
	}
	H = aa
	g = aJ
d:
	bN = H & 255
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(bN)), 14735424, 1))))
	if bN != 118 {
		goto U
	}
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	if cl != 0 {
		c = d
		goto a
	}
U:
	if base.I32_extend8_s(ar) <= -1 {
		goto V
	}
	bQ = g
	bR = ar
W:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 14, 1))) = b(bR)
	c = bQ
	goto a
t:
	H = bL
	g = bM
	goto d
h:
	if ah&255 != 46 {
		bL = ah
		bM = f
		goto t
	}
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	cj = ci | 32
	*B(p.Add(a, v(u(l2))+12)) = b(cj)
	if f == l1 {
		c = d
		goto a
	}
	F = f + 1
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	aO = ai + -48
	if 9 < u(aO&255) {
		goto X
	}
	if F == l1 {
		al = ai
		am = aO
		an = F
		goto i
	}
	aj = 0
	ak = aO
Y:
	bC = f + aj
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(bC+1)), 0, 1))))
	if u((G+-58)&255) < 246 {
		goto Z
	}
	if aj == 8 {
		al = G
		am = ak
		an = f + 10
		goto i
	}
	bD = ak*10 + G + -48
	bE = 1
	bF = aj + bE
	if f+bF+bE != l1 {
		aj = bF
		ak = bD
		goto Y
	}
	al = G
	am = bD
	an = l1
i:
	*I(p.Add(a, v(u(l2))+8)) = am
	H = al
	g = an
	goto d
aa:
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	cg = cf | 32
	*B(p.Add(a, v(u(l2))+12)) = b(cg)
	if n == l1 {
		c = d
		goto a
	}
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if u((bw+-58)&255) < 247 {
		c = d
		goto a
	}
	bx = bw + -48
	by = n + 1
	if by == l1 {
		aN = bx
		goto v
	}
	aL = -8
	w = by
	ag = bx
ab:
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if u((aM+-58)&255) < 246 {
		goto ac
	}
	if aL == 0 {
		aN = ag
		goto v
	}
	bz = 1
	bA = ag*10 + aM + -48
	bB = w + bz
	if bB != l1 {
		aL = aL + bz
		w = bB
		ag = bA
		goto ab
	}
	aN = bA
v:
	*I(p.Add(a, v(u(l2))+4)) = aN ^ -1
	as = 0
	goto e
u:
	bs = aK&255 + -48
	if t != l1 {
		goto ad
	}
	ad = aK
	ae = t
	af = bs
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = af
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	ce = cd | 32
	*B(p.Add(a, v(u(l2))+12)) = b(ce)
	ah = ad
	f = ae
	goto h
ae:
	br = D & 255
	if br == 42 {
		goto aa
	}
	if br != 48 {
		ah = D
		f = n
		goto h
	}
	aK = D
	t = n
	goto u
S:
	D = C
	n = aH
af:
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(D&255)), 14735424, 1))))
	if bp&224 != 192 {
		goto ae
	}
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	cc = cb | bp&31
	*B(p.Add(a, v(u(l2))+12)) = b(cc)
	if n == l1 {
		c = d
		goto a
	}
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	bq = n + 1
	if aI < 49 {
		D = aI
		n = bq
		goto af
	}
	aa = aI
	aJ = bq
	goto T
ad:
	ab = 0
	ac = bs
ag:
	bt = t + ab
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 1))))
	if u((E+-58)&255) < 246 {
		goto ah
	}
	if ab == 8 {
		ad = E
		ae = t + 9
		af = ac
		goto j
	}
	bu = ac*10 + E + -48
	bv = ab + 1
	if t+bv != l1 {
		ab = bv
		ac = bu
		goto ag
	}
	ad = E
	ae = l1
	af = bu
	goto j
ah:
	ad = E
	ae = bt + 1
	af = ac
	goto j
ac:
	*I(p.Add(a, v(u(l2))+4)) = ag ^ -1
	if aM != 36 {
		c = d
		goto a
	}
	if w+1 == l1 {
		c = d
		goto a
	}
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+1)), 0, 1))))
	ah = ch
	f = w + 2
	goto h
X:
	if ai != 42 {
		goto ai
	}
	if F == l1 {
		c = d
		goto a
	}
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if u((bG+-58)&255) < 247 {
		c = d
		goto a
	}
	bH = bG + -48
	if f+2 == l1 {
		aQ = bH
		goto w
	}
	ao = bH
	ap = -8
aj:
	aq = f + ap
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(aq+10)), 0, 1))))
	if u((aP+-58)&255) < 246 {
		goto ak
	}
	if ap == 0 {
		aQ = ao
		goto w
	}
	bI = 10
	bJ = ao*bI + aP + -48
	bK = ap + 1
	if f+bK+bI != l1 {
		ao = bJ
		ap = bK
		goto aj
	}
	aQ = bJ
w:
	*I(p.Add(a, v(u(l2))+8)) = aQ ^ -1
	as = 0
	goto e
Z:
	al = G
	am = ak
	an = bC + 2
	goto i
ai:
	*I(p.Add(a, v(u(l2))+8)) = 0
	H = ai
	g = F
	goto d
ak:
	*I(p.Add(a, v(u(l2))+8)) = ao ^ -1
	if aP != 36 {
		c = d
		goto a
	}
	if aq+11 == l1 {
		c = d
		goto a
	}
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq+11)), 0, 1))))
	H = ck
	g = aq + 12
	goto d
V:
	if 191 < u(ar&255) {
		c = d
		goto a
	}
	if g == l1 {
		c = d
		goto a
	}
	aR = g + 1
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	aT = ar & 63
	if aT != 0 {
		goto x
	}
	if aS&255 != 104 {
		goto x
	}
	cm = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 13, 1))) = b(cm)
	if aR == l1 {
		c = d
		goto a
	}
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	aU = g + 2
	aV = cn
y:
	bO = aV & 255
	if bO == 118 {
		c = d
		goto a
	}
	bP = i(*S(p.Add(a, base.MemoryEA(m, v(u(bO)), 14735424, 1))))
	if bP < 0 {
		c = d
		goto a
	}
	bQ = aU
	bR = bP
	goto W
x:
	if aT != 2 {
		goto z
	}
	if aS&255 != 108 {
		goto z
	}
	co = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 13, 1))) = b(co)
	if aR == l1 {
		c = d
		goto a
	}
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	aU = g + 2
	aV = cp
	goto y
z:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 13, 1))) = b(aT)
	aU = aR
	aV = aS
	goto y
}
