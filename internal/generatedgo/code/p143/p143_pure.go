package p143

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p142"
	"sync/atomic"
	p "unsafe"
)

func Fn3663(m *base.Module) {
	var a, b, c, d, e, f, g, h, j, k, l, n, o, q, r, s i
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I i
	var J, K, L, M, N, O, P, Q, R, S, T, U, V, W, X, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao i
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU i
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba i
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq i
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG i
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW i
	var bX, bY, bZ, b0, b1, b2 i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a, c, e, g, j, l, o, r, t, v, x, z, B, D, F, H
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = J, L, N, P, R, T, V, X, Z, ab, ad, af, ah, aj, al, an
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ap, ar, at, av, ax, az, aB, aD, aF, aH, aJ, aL, aN, aP, aR, aT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aV, aX, aZ, a1, a3, a5, a7, a9, bb, bd, bf, bh, bj, bl, bn, bp
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = br, bt, bv, bx, bz, bB, bD, bF, bH, bJ, bL, bN, bP, bR, bT, bV
	_, _, _ = bX, bZ, b1
	a = Fn3093(m, 9511180)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn3093(m, 9511648)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn3093(m, 9511804)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn3093(m, 9512116)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn3093(m, 9512740)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn3093(m, 9513208)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn3093(m, 9513364)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn3093(m, 9511336)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn3093(m, 9512272)
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn3093(m, 9512896)
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn3093(m, 9513676)
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn4123(m, 759460, 32770, 1004458)
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn4123(m, 33996, 32770, 1004458)
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn3093(m, 9511024)
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn4123(m, 806629, 32770, 1004589)
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn4123(m, 160302, 32770, 1004589)
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn3093(m, 9511960)
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn3093(m, 9512584)
	M = m.ExcPending
	if M != 0 {
		goto a
	}
	N = Fn4123(m, 1057976, 32770, 1004755)
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn4123(m, 1057308, 32770, 1004755)
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn3093(m, 9511492)
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn3093(m, 9512428)
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn4123(m, 1008447, 32770, 948715)
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn4123(m, 535118, 32770, 948715)
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn3093(m, 9513052)
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn4123(m, 1008587, 32770, 1058044)
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn4123(m, 535279, 32770, 1058044)
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn3093(m, 9513520)
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn4123(m, 251689, 32770, 251499)
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn3093(m, 9483996)
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn3093(m, 9483840)
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn3093(m, 9484308)
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn3093(m, 9484464)
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn3093(m, 9484620)
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn3093(m, 9484152)
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn3093(m, 9484776)
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn3093(m, 9487116)
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn3093(m, 9489300)
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn3093(m, 9487584)
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn3093(m, 9487896)
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn3093(m, 9488364)
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn4123(m, 251594, 32770, 251591)
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn3093(m, 9488832)
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn4123(m, 488006, 32770, 488003)
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn4123(m, 1035390, 32770, 1004634)
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn4123(m, 1035223, 32770, 1004634)
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = Fn3093(m, 9485088)
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn3093(m, 9484932)
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn3093(m, 9485400)
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn3093(m, 9485556)
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn3093(m, 9485712)
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn3093(m, 9485244)
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn3093(m, 9485868)
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = Fn3093(m, 9487272)
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = Fn3093(m, 9489456)
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = Fn3093(m, 9488052)
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = Fn3093(m, 9488520)
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = Fn4123(m, 251702, 32770, 251699)
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = Fn3093(m, 9488988)
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = Fn4123(m, 488044, 32770, 488041)
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = Fn4123(m, 1064166, 32770, 1004887)
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = Fn4123(m, 1064145, 32770, 1004887)
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = Fn3093(m, 9486180)
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = Fn3093(m, 9486024)
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = Fn3093(m, 9486492)
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = Fn3093(m, 9486648)
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = Fn3093(m, 9486804)
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = Fn3093(m, 9486336)
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = Fn3093(m, 9486960)
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = Fn3093(m, 9487428)
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = Fn3093(m, 9489612)
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = Fn3093(m, 9487740)
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = Fn3093(m, 9488208)
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = Fn3093(m, 9488676)
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = Fn4123(m, 251644, 32770, 251641)
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = Fn3093(m, 9489144)
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = Fn4123(m, 488025, 32770, 488022)
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = Fn4123(m, 1041415, 32770, 1004676)
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = Fn4123(m, 1040838, 32770, 1004676)
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = Fn3093(m, 0)
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = Fn3093(m, 0)
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = Fn3093(m, 0)
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = Fn3093(m, 0)
	b2 = m.ExcPending
	if b2 == 0 {
		return
	}
a:
	return
}
func Fn4086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, ab, aS, ac, aT j
	var x, y, aU, aV, aW, aX, ad, ae, af, k, z, ag, ah, c, l, ai i
	var aj, aY, aZ, ak, al, am, a0, a1, A, e, C, D, an, ao, ap, aq i
	var ar, as, Q, R, E, F, S, T, a2, n, at, au, av, aw, a3, a4 i
	var ax, ay, a5, a6, az, U, a7, a8, o, aA, aB, q, G, f, H, K i
	var V, W, r, L, a9, s, aC, aD, aE, g, ba, bb, aF, bc, bd, X i
	var Y, N, t, O, be, w, aG, aH, aI, h, bf, bg, aJ, bh, bi, aK i
	var Z, aL, aM, bj, P, aN, aO, aP, d, bk, bl, aQ, aa i
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	ab = aR + base.I64_extend_i32_u(l3)
	if 68719476704 < v(ab) {
		ae = -1
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 4)))
	y = *I(p.Add(a, v(u(l0))+372))
	*J(p.Add(a, v(u(l0))+56)) = ab
	aU = *I(p.Add(a, v(u(l0))+368))
	if aU != 0 {
		goto g
	}
	aV = *I(p.Add(a, v(u(l0))+364))
	k = aV
h:
	z = *I(p.Add(a, v(u(l0))+12))
	ag = k & 15
	if ag != 0 {
		goto i
	}
	A = l3
	e = k
	C = l2
	D = l1
j:
	an = 24
	ao = 65280
	ap = 8
	aq = z<<(uint(an)%32) | z&ao<<(uint(ap)%32) | (i(u(z)>>(uint(ap)%32))&ao | i(u(z)>>(uint(an)%32)))
	if (D|C)&3 == 0 {
		goto k
	}
	ar = l0 + 380
	as = l0 + 16
	Q = aq
	R = A
	E = 0
	F = e
	S = C
	T = D
l:
	if R == 0 {
		aa = F
		goto b
	}
	if E != 0 {
		aw = Q
		goto m
	}
	m.T0[y].(func(*base.Module, i, i, i))(m, l0, as, x)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	n = Q + 1
	at = 24
	au = 65280
	av = 8
	*I(p.Add(a, v(u(l0))+12)) = n<<(uint(at)%32) | n&au<<(uint(av)%32) | (i(u(n)>>(uint(av)%32))&au | i(u(n)>>(uint(at)%32)))
	aw = n
m:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(as+E)), 0, 1))))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	ax = a3 ^ a4
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))) = b(ax)
	*B(p.Add(a, base.MemoryEA(m, v(u(ar+F)), 0, 1))) = b(ax)
	ay = F + 1
	if ay != 48 {
		az = ay
		goto n
	}
	a5 = *I(p.Add(a, v(u(l0))+356))
	m.T0[a5].(func(*base.Module, i, i, i, i))(m, l0+64, l0+96, ar, 48)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	az = 0
n:
	U = 1
	Q = aw
	R = R + -1
	E = (E + U) & 15
	F = az
	S = S + U
	T = T + U
	goto l
o:
	*I(p.Add(a, v(u(l0))+368)) = 0
	aS = *J(p.Add(a, v(u(l0))+64))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 380, 8))) = aS
	ac = 0
	*J(p.Add(a, v(u(l0))+64)) = ac
	af = l0 + 72
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+388)), 0, 8))) = aT
	*J(p.Add(a, u(af))) = ac
	k = 16
	goto h
c:
	return ae
g:
	if l3 != 0 {
		goto o
	}
	aW = *I(p.Add(a, v(u(l0))+360))
	m.T0[aW].(func(*base.Module, i, i))(m, l0+64, l0+96)
	a = m.M
	aX = m.ExcPending
	if aX == 0 {
		ad = 0
		*I(p.Add(a, v(u(l0))+368)) = ad
		ae = ad
		goto c
	}
a:
	return 0
d:
	return 0
p:
	*I(p.Add(a, v(u(l0))+364)) = am
	goto d
i:
	ah = l0 + 380
	c = 0
	l = ag
q:
	ai = l1 + c
	aj = l2 + c
	if l == 0 {
		goto r
	}
	if l3 != c {
		aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+16+l)), 0, 1))))
		aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
		ak = aY ^ aZ
		*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))) = b(ak)
		*B(p.Add(a, base.MemoryEA(m, v(u(ah+k+c)), 0, 1))) = b(ak)
		al = 1
		c = c + al
		l = (l + al) & 15
		goto q
	}
r:
	am = k + c
	if l != 0 {
		goto p
	}
	a0 = *I(p.Add(a, v(u(l0))+356))
	m.T0[a0].(func(*base.Module, i, i, i, i))(m, l0+64, l0+96, ah, am)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	A = l3 - c
	e = 0
	C = aj
	D = ai
	goto j
b:
	*I(p.Add(a, v(u(l0))+364)) = aa
	goto d
k:
	if e == 0 {
		o = e
		goto e
	}
	if u(A) < 16 {
		o = e
		goto e
	}
	a7 = *I(p.Add(a, v(u(l0))+356))
	m.T0[a7].(func(*base.Module, i, i, i, i))(m, l0+64, l0+96, l0+380, e)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	o = 0
e:
	aA = l0 + 96
	aB = l0 + 64
	q = l0 + 16
	G = aq
	f = A
	H = C
	K = D
s:
	if u(f) < 3072 {
		goto t
	}
	V = 3072
	W = G
	r = H
	L = K
u:
	if V == 0 {
		goto v
	}
	m.T0[y].(func(*base.Module, i, i, i))(m, l0, q, x)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	s = W + 1
	aC = 24
	aD = 65280
	aE = 8
	*I(p.Add(a, v(u(l0))+12)) = s<<(uint(aC)%32) | s&aD<<(uint(aE)%32) | (i(u(s)>>(uint(aE)%32))&aD | i(u(s)>>(uint(aC)%32)))
	g = 0
w:
	if g == 16 {
		goto x
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(q+g)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(L+g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+g)), 0, 4))) = ba ^ bb
	g = g + 4
	goto w
t:
	X = f & 4080
	if X == 0 {
		aK = G
		Z = f
		aL = H
		aM = K
		goto f
	}
	Y = G
	N = f
	t = H
	O = K
y:
	if u(N) < 16 {
		goto z
	}
	m.T0[y].(func(*base.Module, i, i, i))(m, l0, q, x)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	w = Y + 1
	aG = 24
	aH = 65280
	aI = 8
	*I(p.Add(a, v(u(l0))+12)) = w<<(uint(aG)%32) | w&aH<<(uint(aI)%32) | (i(u(w)>>(uint(aI)%32))&aH | i(u(w)>>(uint(aG)%32)))
	h = 0
A:
	if h == 16 {
		goto B
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(q+h)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(O+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t+h)), 0, 4))) = bf ^ bg
	h = h + 4
	goto A
v:
	bc = *I(p.Add(a, v(u(l0))+356))
	m.T0[bc].(func(*base.Module, i, i, i, i))(m, aB, aA, r+-3072, 3072)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	G = W
	f = f + -3072
	H = r
	K = L
	goto s
x:
	aF = 16
	V = V + -16
	W = s
	r = r + aF
	L = L + aF
	goto u
f:
	if Z == 0 {
		aa = o
		goto b
	}
	m.T0[y].(func(*base.Module, i, i, i))(m, l0, q, x)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	P = aK + 1
	aN = 24
	aO = 65280
	aP = 8
	*I(p.Add(a, v(u(l0))+12)) = P<<(uint(aN)%32) | P&aO<<(uint(aP)%32) | (i(u(P)>>(uint(aP)%32))&aO | i(u(P)>>(uint(aN)%32)))
	d = 0
C:
	if Z == d {
		goto D
	}
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+d+16)), 0, 1))))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM+d)), 0, 1))))
	aQ = bk ^ bl
	*B(p.Add(a, base.MemoryEA(m, v(u(aL+d)), 0, 1))) = b(aQ)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+o+d+380)), 0, 1))) = b(aQ)
	d = d + 1
	goto C
z:
	bh = *I(p.Add(a, v(u(l0))+356))
	m.T0[bh].(func(*base.Module, i, i, i, i))(m, aB, aA, t-X, X)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aK = Y
	Z = N
	aL = t
	aM = O
	goto f
B:
	aJ = 16
	Y = w
	N = N + -16
	t = t + aJ
	O = O + aJ
	goto y
D:
	aa = o + d
	goto b
}
func Fn8800(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bd, c, be, U, V, o, W, X, Y, Z, q, r, bf, aa, ab, ac i
	var ad, bg, ae, af, bh, bi, bj, ag, s, ah, ai, aj, t, w, bk, bl i
	var ak, al, bm, bn, d, am, e, an, ao, ap, aq, x, y, bo, bp, ar i
	var as, bq, at, f, au, av, aw, ax, z, A, br, bs, ay, az, bt, bu i
	var aA, g, aB, aC, aD, aE, C, D, bv, bw, aF, aG, aH, bx, by, bz i
	var E, aI, bA, bB, aJ, aK, aL, aM, F, G, bC, bD, aN, aO, bE, bF i
	var k, aP, l, aQ, aR, aS, aT, K, L, bG, bH, aU, aV, bI, aW, n i
	var aX, aY, aZ, a0, N, O, bJ, bK, a1, a2, bL, bM, a3, bN, bO, bP i
	var bQ, bR, a4, P, a5, a6, a7, a8, Q, R, bS, a9, ba, bb, bc, bT i
	var bU i
	var S, T j
	_ = bx
	bd = m.G0
	c = bd - 16
	m.G0 = c
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	U = 1
	*I(p.Add(a, v(u(l1))+20)) = be + U
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	*I(p.Add(a, v(u(c))+8)) = l1
	V = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, v(u(l1))+4))
	W = o + U
	X = *I(p.Add(a, v(u(l1))+8))
	if u(W) <= u(X) {
		ab = V
		ac = o
		ad = W
		goto e
	}
	Y = X << 1
	Z = o + 993
	if u(Z) < u(Y) {
		goto f
	}
	q = Z
g:
	*I(p.Add(a, v(u(l1))+8)) = q
	r = Fn9061(m, V, q)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = r
	if r == 0 {
		goto b
	}
	aa = *I(p.Add(a, v(u(l1))+4))
	ab = r
	ac = aa
	ad = aa + 1
e:
	*I(p.Add(a, v(u(l1))+4)) = ad
	bg = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(ab+ac)), 0, 1))) = b(bg)
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if af != 1 {
		goto c
	}
	if ae != 0 {
		goto c
	}
	bh = *I(p.Add(a, v(u(l1))+4))
	g = bh
h:
	aB = *I(p.Add(a, u(l1)))
	aC = *I(p.Add(a, v(u(l1))+8))
	if u(g+3) <= u(aC) {
		aF = g
		aG = aB
		goto i
	}
	aD = aC << 1
	aE = g + 995
	if u(aE) < u(aD) {
		goto j
	}
	C = aE
k:
	*I(p.Add(a, v(u(l1))+8)) = C
	D = Fn9061(m, aB, C)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = D
	if D == 0 {
		goto b
	}
	bw = *I(p.Add(a, v(u(l1))+4))
	aF = bw
	aG = D
i:
	aH = aG + aF
	bx = 0
	by = i(*H(p.Add(a, base.MemoryEA(m, 0, 1378229, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 2))) = h(by)
	bz = i(*B(p.Add(a, base.MemoryEA(m, 0, 1378231, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aH+2)), 0, 1))) = b(bz)
	E = *I(p.Add(a, v(u(l1))+4))
	aI = E + 3
	*I(p.Add(a, v(u(l1))+4)) = aI
	bA = i(*B(p.Add(a, v(u(l0))+24)))
	if bA != 0 {
		goto l
	}
	bB = *I(p.Add(a, v(u(l0))+12))
	if bB == 0 {
		goto d
	}
l:
	aJ = *I(p.Add(a, u(l1)))
	aK = *I(p.Add(a, v(u(l1))+8))
	if u(E+4) <= u(aK) {
		aN = aJ
		aO = aI
		goto m
	}
	aL = aK << 1
	aM = E + 996
	if u(aM) < u(aL) {
		goto n
	}
	F = aM
o:
	*I(p.Add(a, v(u(l1))+8)) = F
	G = Fn9061(m, aJ, F)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = G
	if G == 0 {
		goto b
	}
	bD = *I(p.Add(a, v(u(l1))+4))
	aN = G
	aO = bD
m:
	bE = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(aN+aO)), 0, 1))) = b(bE)
	bF = *I(p.Add(a, v(u(l1))+4))
	k = bF + 1
	*I(p.Add(a, v(u(l1))+4)) = k
	T = *J(p.Add(a, v(u(l0))+16))
	if v(T) < 4294967296 {
		n = k
		goto p
	}
	aP = *I(p.Add(a, u(l1)))
	l = base.I32_wrap_i64(j(v(T) >> 32))
	aQ = k + l
	aR = *I(p.Add(a, v(u(l1))+8))
	if u(aQ) <= u(aR) {
		aU = k
		aV = aP
		goto q
	}
	aS = aR << 1
	aT = aQ + 992
	if u(aT) < u(aS) {
		goto r
	}
	K = aT
s:
	*I(p.Add(a, v(u(l1))+8)) = K
	L = Fn9061(m, aP, K)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = L
	if L == 0 {
		goto b
	}
	bH = *I(p.Add(a, v(u(l1))+4))
	aU = bH
	aV = L
q:
	if l == 0 {
		goto t
	}
	base.MemoryCopy(m, aV+aU, base.I32_wrap_i64(T), l)
t:
	bI = *I(p.Add(a, v(u(l1))+4))
	aW = bI + l
	*I(p.Add(a, v(u(l1))+4)) = aW
	n = aW
p:
	aX = *I(p.Add(a, u(l1)))
	aY = *I(p.Add(a, v(u(l1))+8))
	if u(n+1) <= u(aY) {
		a1 = n
		a2 = aX
		goto u
	}
	aZ = aY << 1
	a0 = n + 993
	if u(a0) < u(aZ) {
		goto v
	}
	N = a0
w:
	*I(p.Add(a, v(u(l1))+8)) = N
	O = Fn9061(m, aX, N)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = O
	if O == 0 {
		goto b
	}
	bK = *I(p.Add(a, v(u(l1))+4))
	a1 = bK
	a2 = O
u:
	bL = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(a2+a1)), 0, 1))) = b(bL)
	bM = *I(p.Add(a, v(u(l1))+4))
	a3 = 1
	*I(p.Add(a, v(u(l1))+4)) = bM + a3
	bN = i(*B(p.Add(a, v(u(l0))+24)))
	if bN != a3 {
		goto x
	}
	Fn8801(m, c+8)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
d:
	bR = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = bR + -1
	a4 = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, v(u(l1))+4))
	a5 = P + 1
	a6 = *I(p.Add(a, v(u(l1))+8))
	if u(a5) <= u(a6) {
		ba = a4
		bb = P
		bc = a5
		goto y
	}
	a7 = a6 << 1
	a8 = P + 993
	if u(a8) < u(a7) {
		goto z
	}
	Q = a8
A:
	*I(p.Add(a, v(u(l1))+8)) = Q
	R = Fn9061(m, a4, Q)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = R
	if R == 0 {
		goto b
	}
	a9 = *I(p.Add(a, v(u(l1))+4))
	ba = R
	bb = a9
	bc = a9 + 1
y:
	*I(p.Add(a, v(u(l1))+4)) = bc
	bT = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(ba+bb)), 0, 1))) = b(bT)
	m.G0 = c + 16
	return
b:
	Fn9185(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = Y
	goto g
a:
	return
c:
	if af == 0 {
		goto B
	}
	Fn8730(m, ae, l1, 3, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
C:
	ag = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, v(u(l1))+4))
	ah = *I(p.Add(a, v(u(l1))+8))
	if u(s+1) <= u(ah) {
		ak = ag
		al = s
		goto D
	}
	ai = ah << 1
	aj = s + 993
	if u(aj) < u(ai) {
		goto E
	}
	t = aj
F:
	*I(p.Add(a, v(u(l1))+8)) = t
	w = Fn9061(m, ag, t)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = w
	if w == 0 {
		goto b
	}
	bl = *I(p.Add(a, v(u(l1))+4))
	ak = w
	al = bl
D:
	bm = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(ak+al)), 0, 1))) = b(bm)
	bn = *I(p.Add(a, v(u(l1))+4))
	d = bn + 1
	*I(p.Add(a, v(u(l1))+4)) = d
	S = *J(p.Add(a, v(u(l0))+16))
	if v(S) < 4294967296 {
		f = d
		goto G
	}
	am = *I(p.Add(a, u(l1)))
	e = base.I32_wrap_i64(j(v(S) >> 32))
	an = d + e
	ao = *I(p.Add(a, v(u(l1))+8))
	if u(an) <= u(ao) {
		ar = d
		as = am
		goto H
	}
	ap = ao << 1
	aq = an + 992
	if u(aq) < u(ap) {
		goto I
	}
	x = aq
J:
	*I(p.Add(a, v(u(l1))+8)) = x
	y = Fn9061(m, am, x)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = y
	if y == 0 {
		goto b
	}
	bp = *I(p.Add(a, v(u(l1))+4))
	ar = bp
	as = y
H:
	if e == 0 {
		goto K
	}
	base.MemoryCopy(m, as+ar, base.I32_wrap_i64(S), e)
K:
	bq = *I(p.Add(a, v(u(l1))+4))
	at = bq + e
	*I(p.Add(a, v(u(l1))+4)) = at
	f = at
G:
	au = *I(p.Add(a, u(l1)))
	av = *I(p.Add(a, v(u(l1))+8))
	if u(f+1) <= u(av) {
		ay = f
		az = au
		goto L
	}
	aw = av << 1
	ax = f + 993
	if u(ax) < u(aw) {
		goto M
	}
	z = ax
N:
	*I(p.Add(a, v(u(l1))+8)) = z
	A = Fn9061(m, au, z)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = A
	if A == 0 {
		goto b
	}
	bs = *I(p.Add(a, v(u(l1))+4))
	ay = bs
	az = A
L:
	bt = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(az+ay)), 0, 1))) = b(bt)
	bu = *I(p.Add(a, v(u(l1))+4))
	aA = bu + 1
	*I(p.Add(a, v(u(l1))+4)) = aA
	g = aA
	goto h
B:
	Fn8801(m, c+8)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto C
E:
	t = ai
	goto F
I:
	x = ap
	goto J
M:
	z = aw
	goto N
j:
	C = aD
	goto k
n:
	F = aL
	goto o
r:
	K = aS
	goto s
v:
	N = aZ
	goto w
x:
	bP = *I(p.Add(a, v(u(l0))+12))
	Fn8730(m, bP, l1, 3, 1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto d
z:
	Q = a7
	goto A
}
func Fn9289(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aY, c, aZ, an, ao, ap, D, a0, a1, aq, ar, a2, l, K, f, d i
	var U, h, E, e, a3, V, as, a4, at, a5, a6, W, au, F, av, G i
	var aw, ax, H, ay, n, X, az, Y, aA, aB, aC, Z, aa, aD, ab, aE i
	var L, aF, k, ac, o, a7, a8, aG, a9, x, N, O, ba, g, ad, aH i
	var bb, bc, aI, P, q, bd, be, ae, af, y, bf, bg, aJ, aK, aL, bh i
	var ag, bi, Q, bj, aM, ah, aN, aO, bk, bl, bm, aP, ai, aQ, aj, aR i
	var z, bn, aS, aT, ak, aU, A, R, aV, bo, bp, C, al, aW, am, aX i
	var bq, br, r, s, t, w, T, bs, J, j i
	aY = m.G0
	c = aY - 8208
	m.G0 = c
	if l0 != 0 {
		goto q
	}
	aZ = m.G1
	an = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(aZ+an)), 0, 4))) = an
	j = 0
a:
	m.G0 = c + 8208
	return j
q:
	ao = 4097
	ap = Fn9462(m, l0, 0, ao)
	a = m.M
	if ap != 0 {
		goto r
	}
	D = ao
s:
	if D == 0 {
		a0 = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(a0+28)), 0, 4))) = 44
		j = 0
		goto a
	}
	if u(D) < 4096 {
		goto t
	}
	a1 = m.G1
	J = a1 + 28
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4))) = 37
u:
	j = 0
	goto a
r:
	D = ap - l0
	goto s
t:
	aq = 4096 - D
	ar = D + 1
	if ar == 0 {
		goto v
	}
	base.MemoryCopy(m, c+4096+aq, l0, ar)
v:
	a2 = m.G1
	l = a2 + 28
	K = 0
	f = aq
	d = K
	U = K
	h = K
	E = K
g:
	e = c + 4096 + f
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if a3 != 47 {
		goto w
	}
	V = 1
	as = f + V
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4096+as)), 0, 1))))
	at = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(at)
	if a4 != at {
		W = V
		goto i
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+(c+4096)+2)), 0, 1))))
	if a5 == 47 {
		W = V
		goto i
	}
	a6 = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(a6)
	W = 2
i:
	r = as
	s = W
	t = 0
	w = 0
c:
	T = r
x:
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4096+T)), 0, 1))))
	if bs == 47 {
		T = T + 1
		goto x
	}
	f = T + 0
	d = s
	h = t
	E = w
	goto g
w:
	if e&3 == 0 {
		n = e
		goto d
	}
	au = i(*B(p.Add(a, u(e))))
	if au != 0 {
		goto y
	}
	ac = e
j:
	o = ac - e
	if o|E == 0 {
		goto z
	}
	if o != 1 {
		goto k
	}
	a7 = i(*B(p.Add(a, u(e))))
	if a7 != 46 {
		goto k
	}
	r = f + 1
	s = d
	t = h
	w = E
	goto c
z:
	aO = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 1))) = b(aO)
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if bk == 47 {
		am = d
		goto l
	}
	bl = Fn9204(m, c+4096, 4097)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto h
	}
	if bl == 0 {
		j = aO
		goto a
	}
	aP = Fn9478(m, c+4096)
	a = m.M
	if h != 0 {
		goto A
	}
	A = aP
	R = 0
B:
	aV = d - R
	if d == R {
		C = A
		goto m
	}
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+(c+4096)+-1)), 0, 1))))
	if bo == 47 {
		C = A
		goto m
	}
	bp = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(c+4096+A)), 0, 1))) = b(bp)
	C = A + 1
m:
	al = aV + C
	if u(al+-4095) < 4294963200 {
		J = l
		goto e
	}
	aW = aV + 1
	if aW == 0 {
		goto C
	}
	base.MemoryCopy(m, c+C, c+R, aW)
C:
	if C == 0 {
		am = al
		goto l
	}
	base.MemoryCopy(m, c, c+4096, C)
	am = al
l:
	if l1 == 0 {
		goto D
	}
	aX = am + 1
	if aX != 0 {
		goto E
	}
	j = l1
	goto a
b:
	ac = k
	goto j
d:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	az = -2139062144
	if (16843008-X|X)&az != az {
		ab = n
		goto n
	}
	Y = n
	aA = X
F:
	aB = aA ^ 791621423
	aC = -2139062144
	if (16843008-aB|aB)&aC != aC {
		ab = Y
		goto n
	}
	Z = Y + 4
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aD = -2139062144
	if (16843008-aa|aa)&aD == aD {
		Y = Z
		aA = aa
		goto F
	}
	ab = Z
n:
	aE = ab + -1
G:
	L = aE + 1
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if aF == 0 {
		k = L
		goto b
	}
	if aF != 47 {
		aE = L
		goto G
	}
	k = L
	goto b
H:
	F = e + 1
	if F&3 != 0 {
		goto I
	}
	n = F
	goto d
y:
	if au != 47 {
		goto H
	}
	ac = e
	goto j
I:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if av == 0 {
		k = F
		goto b
	}
	if av == 47 {
		k = F
		goto b
	}
	G = e + 2
	if G&3 == 0 {
		n = G
		goto d
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if aw == 0 {
		k = G
		goto b
	}
	if aw == 47 {
		k = G
		goto b
	}
	ax = 3
	H = e + ax
	if H&ax == 0 {
		n = H
		goto d
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if ay == 0 {
		k = H
		goto b
	}
	if ay == 47 {
		k = H
		goto b
	}
	n = e + 4
	goto d
k:
	if d != 0 {
		goto J
	}
	x = o
	N = f
o:
	O = x + d
	if 4095 < u(O) {
		J = l
		goto e
	}
	if x == 0 {
		goto K
	}
	base.MemoryCopy(m, c+d, c+4096+N, x)
K:
	ba = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 1))) = b(ba)
	g = N + x
	ad = 1
	if o != 2 {
		P = ad
		goto f
	}
	aH = g + (c + 4096)
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH+-2)), 0, 1))))
	if bb != 46 {
		P = ad
		goto f
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH+-1)), 0, 1))))
	if bc != 46 {
		P = ad
		goto f
	}
	if u(h*3) < u(d) {
		goto L
	}
	r = g
	s = O
	t = h + 1
	w = E
	goto c
J:
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+c+-1)), 0, 1))))
	if a8 == 47 {
		x = o
		N = f
		goto o
	}
	if f == 0 {
		J = l
		goto e
	}
	aG = f + -1
	a9 = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(c+4096+aG)), 0, 1))) = b(a9)
	x = o + 1
	N = aG
	goto o
M:
	ag = U + 1
	if ag != 40 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 32
	j = 0
	goto a
O:
	if o != 0 {
		goto P
	}
	aL = d
Q:
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+4096+g)), 0, 1))))
	r = g
	s = aL
	t = h
	w = bh
	goto c
p:
	ae = d
R:
	af = 0
	if ae != 0 {
		goto S
	}
	r = g
	s = 0
	t = h
	w = af
	goto c
f:
	q = Fn9212(m, c, c+4096, g)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto h
	}
	if q == g {
		J = l
		goto e
	}
	if q != 0 {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 44
	j = 0
	goto a
L:
	aI = 0
	if E == aI {
		goto p
	}
	P = aI
	goto f
h:
	return 0
T:
	if -1 < q {
		goto M
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if be != 28 {
		goto u
	}
	if P != 0 {
		goto O
	}
	goto p
U:
	if y != 0 {
		goto V
	}
	r = g
	s = 1
	t = h
	w = af
	goto c
S:
	y = ae + -1
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+c)), 0, 1))))
	if bf != 47 {
		ae = y
		goto R
	}
	goto U
V:
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if bg&255 != 47 {
		goto W
	}
	aJ = 2
X:
	if y != 1 {
		goto Y
	}
	aK = aJ
Z:
	r = g
	s = aK
	t = h
	w = af
	goto c
W:
	aJ = y
	goto X
Y:
	aK = y
	goto Z
P:
	aL = O
	goto Q
N:
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+(c+4096)+-1)), 0, 1))))
	if bi != 47 {
		aM = g
		goto aa
	}
	Q = g
ab:
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4096+Q)), 0, 1))))
	if bj == 47 {
		Q = Q + 1
		goto ab
	}
	aM = Q + 0
aa:
	ah = aM - q
	if q == 0 {
		f = ah
		U = ag
		goto g
	}
	aN = c + 4096
	base.MemoryCopy(m, aN+ah, aN, q)
	f = ah
	U = ag
	goto g
A:
	ai = aP
	aQ = h
	aj = 0
ac:
	aR = aQ + -1
	z = ai
ad:
	if u(z) < 2 {
		aS = base.B2i32(ai != 0)
		goto ae
	}
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4095+z)), 0, 1))))
	if bn != 47 {
		z = z + -1
		goto ad
	}
	aS = z + 0
ae:
	aT = aj + 2
	if u(aT) < u(d) {
		goto af
	}
	ak = aT
ag:
	aU = aS - base.B2i32(1 < u(z))
	if aR != 0 {
		ai = aU
		aQ = aR
		aj = ak
		goto ac
	}
	A = aU
	R = ak
	goto B
af:
	ak = aj + 3
	goto ag
D:
	bq = Fn9474(m, c)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto h
	}
	j = bq
	goto a
E:
	base.MemoryCopy(m, l1, c, aX)
	j = l1
	goto a
}
func Fn9706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a7, h, an, ao, w, l, c, x, y, ap, a8, aq, ar, as, z, at i
	var au, av, aw, ax, ay, az, a9, aA, aB, ba, aC, aD, aE, A, aF, aG i
	var aH, aI, aJ, aK, bb, bc, bd, be, n, d, e, bf, bg, C, aL, bh i
	var D, aM, bi, E, F, bj, G, aN, o, aO, H, aP, K, bk, L, N i
	var bl, O, P, bm, bn, bo, bp, bq, br, q, aQ, bs, bt, aR, bu, bv i
	var aS, aT, r, aU, bw, bx, aV, f, by, bz, Q, aW, bA, R, aX, bB i
	var T, U, bC, V, aY, s, aZ, W, a0, X, bD, Y, Z, bE, aa, ab i
	var bF, bG, bH, bI, bJ, bK, bL, g, bM, bN, ac, a1, bO, ad, a2, bP i
	var ae, af, bQ, ag, a3, t, a4, ah, a5, ai, bR, aj, ak, bS, al, am i
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, a6 i
	var b2, b3, b4 j
	_, _, _, _, _, _, _, _, _ = bm, bp, bF, bI, bK, bT, bW, bY, b0
	a7 = m.G0
	h = a7 - 16
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l2
	an = 1018334
	ao = i(*S(p.Add(a, base.MemoryEA(m, 1018334, 0, 1))))
	w = ao & 255
	if w != 0 {
		goto i
	}
	d = l2
b:
	if d != 0 {
		goto j
	}
	e = Fn9626(m, h)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	C = 0
	aL = Fn64572(m, bg, 65536, C, C)
	a = m.M
	if aL == C {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8))) = 1
k:
	bh = *I(p.Add(a, u(e)))
	D = 0
	aM = Fn64572(m, bh, 2, D, D)
	a = m.M
	if aM == D {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8))) = 10153
l:
	bi = *I(p.Add(a, u(e)))
	E = 0
	F = Fn64572(m, bi, 512, E, E)
	a = m.M
	if F == E {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 6
	*I(p.Add(a, u(F))) = 224781
m:
	bj = *I(p.Add(a, u(e)))
	G = 0
	aN = Fn64572(m, bj, 128, G, G)
	a = m.M
	if aN == G {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8))) = 12129
n:
	o = 26
o:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[0]))), 0, 1))))
	if aO == 47 {
		goto d
	}
	if aO == 92 {
		goto d
	}
	H = -1
	aP = o + H
	if aP != H {
		o = aP
		goto o
	}
	K = H
p:
	bk = *I(p.Add(a, u(e)))
	L = 0
	N = Fn64572(m, bk, 64, L, L)
	a = m.M
	if N == L {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = 25 - K
	*I(p.Add(a, u(N))) = K + 517038
q:
	bl = *I(p.Add(a, u(e)))
	O = 0
	P = Fn64572(m, bl, 256, O, O)
	a = m.M
	if P == O {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = 26
	*I(p.Add(a, u(P))) = 534685
r:
	bm = Fn9627(m, e, 10153, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto s
	}
	b0 = Fn9629(m, e)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
e:
	a6 = 1
t:
	m.G0 = h + 16
	return a6
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d + 2
	br = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	q = d
u:
	if u(q) <= u(l2) {
		goto v
	}
	aQ = q + -1
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 1))))
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(br+1+bs)), 0, 1))))
	if bt&8 != 0 {
		q = aQ
		goto u
	}
v:
	aR = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(aR)
	bu = *I(p.Add(a, u(l0)))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 1))))
	if bv == aR {
		goto w
	}
	aS = *I(p.Add(a, u(l1)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 1))))
	if aT == 0 {
		goto f
	}
	r = aS + 1
	aU = aT
x:
	bw = *I(p.Add(a, k[1]))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(bw+aU&255)), 1, 1))))
	if bx&8 != 0 {
		goto y
	}
	a6 = 0
	goto t
i:
	l = 0
	c = Fn9469(m, l2, ao)
	a = m.M
	if c == l {
		n = l
		goto c
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, 1018334, 1, 1))))
	if x != 0 {
		goto z
	}
	d = c
	goto b
c:
	d = n
	goto b
z:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if y == 0 {
		n = l
		goto c
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, 1018334, 2, 1))))
	if ap != 0 {
		goto A
	}
	a8 = i(*B(p.Add(a, u(c))))
	aq = 8
	ar = a8<<(uint(aq)%32) | y
	as = w<<(uint(aq)%32) | x
	if ar != as {
		goto B
	}
	d = c
	goto b
A:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if az == 0 {
		n = l
		goto c
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, 1018334, 3, 1))))
	if a9 != 0 {
		goto C
	}
	aA = 8
	aB = 16
	ba = i(*B(p.Add(a, u(c))))
	aC = 24
	aD = az<<(uint(aA)%32) | y<<(uint(aB)%32) | ba<<(uint(aC)%32)
	aE = x<<(uint(aB)%32) | w<<(uint(aC)%32) | ap<<(uint(aA)%32)
	if aD != aE {
		goto D
	}
	d = c
	goto b
B:
	z = c
	at = ar
E:
	au = z + 1
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+2)), 0, 1))))
	aw = av & 255
	if aw == 0 {
		goto F
	}
	ax = at<<8&65280 | aw
	if ax != as {
		z = au
		at = ax
		goto E
	}
F:
	if av&255 != 0 {
		goto G
	}
	ay = 0
H:
	d = ay
	goto b
G:
	ay = au
	goto H
C:
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	if bb == 0 {
		n = l
		goto c
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, 1018334, 4, 1))))
	if bc != 0 {
		goto I
	}
	bd = Fn9490(m, c, an)
	a = m.M
	d = bd
	goto b
D:
	A = c
	aF = aD
J:
	aG = A + 1
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+3)), 0, 1))))
	aI = aH & 255
	if aI == 0 {
		goto K
	}
	aJ = (aF | aI) << 8
	if aJ != aE {
		A = aG
		aF = aJ
		goto J
	}
K:
	if aH&255 != 0 {
		goto L
	}
	aK = 0
M:
	d = aK
	goto b
L:
	aK = aG
	goto M
I:
	be = Fn9491(m, c, an)
	a = m.M
	n = be
	goto c
a:
	return 0
d:
	K = o
	goto p
s:
	bo = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	bp = Fn9629(m, e)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto a
w:
	g = Fn9626(m, h)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ac = 0
	a1 = Fn64572(m, bN, 65536, ac, ac)
	a = m.M
	if a1 == ac {
		goto N
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8))) = 1
N:
	bO = *I(p.Add(a, u(g)))
	ad = 0
	a2 = Fn64572(m, bO, 2, ad, ad)
	a = m.M
	if a2 == ad {
		goto O
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 8))) = 10154
O:
	bP = *I(p.Add(a, u(g)))
	ae = 0
	af = Fn64572(m, bP, 512, ae, ae)
	a = m.M
	if af == ae {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4))) = 6
	*I(p.Add(a, u(af))) = 224781
P:
	bQ = *I(p.Add(a, u(g)))
	ag = 0
	a3 = Fn64572(m, bQ, 128, ag, ag)
	a = m.M
	if a3 == ag {
		goto Q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 8))) = 12138
Q:
	t = 26
R:
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[0]))), 0, 1))))
	if a4 == 47 {
		goto g
	}
	if a4 == 92 {
		goto g
	}
	ah = -1
	a5 = t + ah
	if a5 != ah {
		t = a5
		goto R
	}
	ai = ah
S:
	bR = *I(p.Add(a, u(g)))
	aj = 0
	ak = Fn64572(m, bR, 64, aj, aj)
	a = m.M
	if ak == aj {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4))) = 25 - ai
	*I(p.Add(a, u(ak))) = ai + 517038
T:
	bS = *I(p.Add(a, u(g)))
	al = 0
	am = Fn64572(m, bS, 256, al, al)
	a = m.M
	if am == al {
		goto U
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4))) = 26
	*I(p.Add(a, u(am))) = 534685
U:
	bT = Fn9627(m, g, 10154, 0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto V
	}
	bY = Fn9629(m, g)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto e
f:
	f = Fn9626(m, h)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Q = 0
	aW = Fn64572(m, bz, 65536, Q, Q)
	a = m.M
	if aW == Q {
		goto W
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8))) = 1
W:
	bA = *I(p.Add(a, u(f)))
	R = 0
	aX = Fn64572(m, bA, 2, R, R)
	a = m.M
	if aX == R {
		goto X
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8))) = 10155
X:
	bB = *I(p.Add(a, u(f)))
	T = 0
	U = Fn64572(m, bB, 512, T, T)
	a = m.M
	if U == T {
		goto Y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4))) = 6
	*I(p.Add(a, u(U))) = 224781
Y:
	bC = *I(p.Add(a, u(f)))
	V = 0
	aY = Fn64572(m, bC, 128, V, V)
	a = m.M
	if aY == V {
		goto Z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8))) = 12143
Z:
	s = 26
aa:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[0]))), 0, 1))))
	if aZ == 47 {
		goto h
	}
	if aZ == 92 {
		goto h
	}
	W = -1
	a0 = s + W
	if a0 != W {
		s = a0
		goto aa
	}
	X = W
ab:
	bD = *I(p.Add(a, u(f)))
	Y = 0
	Z = Fn64572(m, bD, 64, Y, Y)
	a = m.M
	if Z == Y {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = 25 - X
	*I(p.Add(a, u(Z))) = X + 517038
ac:
	bE = *I(p.Add(a, u(f)))
	aa = 0
	ab = Fn64572(m, bE, 256, aa, aa)
	a = m.M
	if ab == aa {
		goto ad
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = 26
	*I(p.Add(a, u(ab))) = 534685
ad:
	bF = Fn9627(m, f, 10155, 0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto ae
	}
	bK = Fn9629(m, f)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto e
y:
	*I(p.Add(a, u(l1))) = r
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if aV != 0 {
		r = r + 1
		aU = aV
		goto x
	}
	goto f
h:
	X = s
	goto ab
ae:
	bH = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	bI = Fn9629(m, f)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	{
		m.ExcTag = u(bH)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto a
g:
	ai = t
	goto S
V:
	bV = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	bW = Fn9629(m, g)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	{
		m.ExcTag = u(bV)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto a
}
func Fn15966(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aV, b, aW, aX, f, aY, aZ, t, al, a0, w, am, a1, a2, x, y i
	var an, a3, a4, a5, ao, ap, a6, a7, a8, a9, z, A, g, aq, C, ba i
	var ar, bb, as, at, bc, bd, be, bf, c, bg, bh, D, au, bi, E, av i
	var bj, F, G, bk, H, aw, h, ax, K, ay, L, bl, N, O, bm, P i
	var Q, bn, bo, bp, bq, br, bs, bt, bu, bv, e, R, l, az, S, bw i
	var aA, bx, aB, aC, by, bz, bA, aD, T, U, n, aE, V, bB, aF, bC i
	var aG, aH, bD, bE, W, o, aI, X, bF, aJ, bG, aK, aL, bH, bI, d i
	var bJ, bK, Y, aM, bL, Z, aN, bM, aa, ab, bN, ac, aO, q, aP, ad i
	var aQ, ae, bO, af, ag, bP, ah, ai, bQ, bR, bS, bT, r, aj, s, aR i
	var ak, bU, aS, bV, aT, aU, bW, bX, bY, bZ, b0, b1, b2, b3, b4 i
	var b5, b6 j
	_, _, _, _, _, _, _, _, _ = a4, be, bp, bs, bH, bW, bZ, b1, b3
	aV = m.G0
	b = aV - 112
	m.G0 = b
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 72, 4)))
	if aX != 3 {
		goto j
	}
	f = Fn9626(m, b+96)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = 0
	al = Fn64572(m, aZ, 65536, t, t)
	a = m.M
	if al == t {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = 3
k:
	a0 = *I(p.Add(a, u(f)))
	w = 0
	am = Fn64572(m, a0, 2, w, w)
	a = m.M
	if am == w {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = 10914
l:
	a1 = *I(p.Add(a, v(u(l0))+v(k[2])))
	a2 = *I(p.Add(a, u(f)))
	x = 0
	y = Fn64572(m, a2, 524288, x, x)
	a = m.M
	if y == x {
		goto m
	}
	an = a1 + 76
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = an
	a3 = Fn9478(m, an)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = a3
m:
	a4 = Fn9629(m, f)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	return
j:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 652, 4)))
	ap = *I(p.Add(a, v(u(l1))+20))
	if l2 != 2 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = ao
	*I(p.Add(a, v(u(b))+32)) = ap
	Fn52178(m, 1698, 0, b+32)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = 0
	a8 = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 52, 4)))
	z = 1698
	A = a7
	g = -40
o:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[3]))), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[4]))), 0, 4)))
	if z < C {
		goto c
	}
	if aq+C <= z {
		goto c
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 4, 4)))
	ar = 2
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba+(z-C)<<(uint(ar)%32)+A<<(uint(ar)%32))), 0, 4)))
	at = bb
p:
	bc = *I(p.Add(a, v(u(l1))+20))
	bd = *I(p.Add(a, v(u(l1))+652))
	*I(p.Add(a, v(u(b))+20)) = bd
	*I(p.Add(a, v(u(b))+16)) = bc
	be = Fn16042(m, 17823484, l0, 11, at, b+16)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	c = Fn9626(m, b+96)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	D = 0
	au = Fn64572(m, bh, 65536, D, D)
	a = m.M
	if au == D {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = 3
q:
	bi = *I(p.Add(a, u(c)))
	E = 0
	av = Fn64572(m, bi, 2, E, E)
	a = m.M
	if av == E {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = 10925
r:
	bj = *I(p.Add(a, u(c)))
	F = 0
	G = Fn64572(m, bj, 1024, F, F)
	a = m.M
	if G == F {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = 15
	*I(p.Add(a, u(G))) = 441699
s:
	bk = *I(p.Add(a, u(c)))
	H = 0
	aw = Fn64572(m, bk, 128, H, H)
	a = m.M
	if aw == H {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = 1611
t:
	h = 43
u:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[5]))), 0, 1))))
	if ax == 47 {
		goto d
	}
	if ax == 92 {
		goto d
	}
	K = -1
	ay = h + K
	if ay != K {
		h = ay
		goto u
	}
	L = K
v:
	bl = *I(p.Add(a, u(c)))
	N = 0
	O = Fn64572(m, bl, 64, N, N)
	a = m.M
	if O == N {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = 42 - L
	*I(p.Add(a, u(O))) = L + 510906
w:
	bm = *I(p.Add(a, u(c)))
	P = 0
	Q = Fn64572(m, bm, 256, P, P)
	a = m.M
	if Q == P {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = 18
	*I(p.Add(a, u(Q))) = 210972
x:
	bn = *I(p.Add(a, v(u(l1))+20))
	bo = *I(p.Add(a, v(u(l1))+652))
	*I(p.Add(a, v(u(b))+4)) = bo
	*I(p.Add(a, u(b))) = bn
	bp = Fn9627(m, c, 10925, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto y
	}
	b3 = Fn9629(m, c)
	a = m.M
	b4 = m.ExcPending
	if b4 == 0 {
		goto b
	}
a:
	return
n:
	bu = *I(p.Add(a, v(u(l0))+1756))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 52, 4)))
	if l2 != 0 {
		goto z
	}
	e = 1002
A:
	R = 0
	l = -40
B:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[3]))), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[4]))), 0, 4)))
	if e < S {
		goto e
	}
	if az+S <= e {
		goto e
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 4, 4)))
	aA = 2
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw+(e-S)<<(uint(aA)%32)+R<<(uint(aA)%32))), 0, 4)))
	aC = bx
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = aC
	*I(p.Add(a, v(u(b))+84)) = ao
	*I(p.Add(a, v(u(b))+80)) = ap
	Fn52178(m, 1045, 0, b+80)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = 0
	bA = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 52, 4)))
	T = 1045
	U = bz
	n = -40
D:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[3]))), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[4]))), 0, 4)))
	if T < V {
		goto f
	}
	if aE+V <= T {
		goto f
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	aF = 2
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB+(T-V)<<(uint(aF)%32)+U<<(uint(aF)%32))), 0, 4)))
	aH = bC
E:
	bD = *I(p.Add(a, v(u(l1))+20))
	bE = *I(p.Add(a, v(u(l1))+652))
	W = 0
	o = -40
F:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[3]))), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[4]))), 0, 4)))
	if e < X {
		goto g
	}
	if aI+X <= e {
		goto g
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	aJ = 2
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF+(e-X)<<(uint(aJ)%32)+W<<(uint(aJ)%32))), 0, 4)))
	aL = bG
G:
	*I(p.Add(a, v(u(b))+72)) = aL
	*I(p.Add(a, v(u(b))+68)) = bE
	*I(p.Add(a, v(u(b))+64)) = bD
	bH = Fn16042(m, 17823484, l0, 11, aH, b+64)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	d = Fn9626(m, b+96)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Y = 0
	aM = Fn64572(m, bK, 65536, Y, Y)
	a = m.M
	if aM == Y {
		goto H
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8))) = 3
H:
	bL = *I(p.Add(a, u(d)))
	Z = 0
	aN = Fn64572(m, bL, 2, Z, Z)
	a = m.M
	if aN == Z {
		goto I
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8))) = 10926
I:
	bM = *I(p.Add(a, u(d)))
	aa = 0
	ab = Fn64572(m, bM, 1024, aa, aa)
	a = m.M
	if ab == aa {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = 15
	*I(p.Add(a, u(ab))) = 441699
J:
	bN = *I(p.Add(a, u(d)))
	ac = 0
	aO = Fn64572(m, bN, 128, ac, ac)
	a = m.M
	if aO == ac {
		goto K
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8))) = 1627
K:
	q = 43
L:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[5]))), 0, 1))))
	if aP == 47 {
		goto h
	}
	if aP == 92 {
		goto h
	}
	ad = -1
	aQ = q + ad
	if aQ != ad {
		q = aQ
		goto L
	}
	ae = ad
M:
	bO = *I(p.Add(a, u(d)))
	af = 0
	ag = Fn64572(m, bO, 64, af, af)
	a = m.M
	if ag == af {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4))) = 42 - ae
	*I(p.Add(a, u(ag))) = ae + 510906
N:
	bP = *I(p.Add(a, u(d)))
	ah = 0
	ai = Fn64572(m, bP, 256, ah, ah)
	a = m.M
	if ai == ah {
		goto O
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4))) = 18
	*I(p.Add(a, u(ai))) = 210972
O:
	bQ = *I(p.Add(a, v(u(l1))+20))
	bR = *I(p.Add(a, v(u(l1))+652))
	bS = *I(p.Add(a, k[6]))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 52, 4)))
	if l2 != 0 {
		goto P
	}
	r = 1002
Q:
	aj = 0
	s = -40
R:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[3]))), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[4]))), 0, 4)))
	if r < ak {
		goto i
	}
	if aR+ak <= r {
		goto i
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 4, 4)))
	aS = 2
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU+(r-ak)<<(uint(aS)%32)+aj<<(uint(aS)%32))), 0, 4)))
	aU = bV
S:
	*I(p.Add(a, v(u(b))+56)) = aU
	*I(p.Add(a, v(u(b))+52)) = bR
	*I(p.Add(a, v(u(b))+48)) = bQ
	bW = Fn9627(m, d, 10926, b+48)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto T
	}
	b1 = Fn9629(m, d)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
U:
	at = 433701
	goto p
c:
	as = g + 4
	if as != 0 {
		A = aq + A
		g = as
		goto o
	}
	goto U
d:
	L = h
	goto v
y:
	br = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bs = Fn9629(m, c)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(b5)
		m.ExcPending = 1
	}
	goto a
z:
	e = 1003
	goto A
V:
	aC = 433701
	goto C
e:
	aB = l + 4
	if aB != 0 {
		R = az + R
		l = aB
		goto B
	}
	goto V
W:
	aH = 433701
	goto E
f:
	aG = n + 4
	if aG != 0 {
		U = aE + U
		n = aG
		goto D
	}
	goto W
X:
	aL = 433701
	goto G
g:
	aK = o + 4
	if aK != 0 {
		W = aI + W
		o = aK
		goto F
	}
	goto X
h:
	ae = q
	goto M
P:
	r = 1003
	goto Q
Y:
	aU = 433701
	goto S
i:
	aT = s + 4
	if aT != 0 {
		aj = aR + aj
		s = aT
		goto R
	}
	goto Y
T:
	bY = i(m.ExcTag)
	b6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bZ = Fn9629(m, d)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	{
		m.ExcTag = u(bY)
		m.ExcVals[0] = v(b6)
		m.ExcPending = 1
	}
	goto a
}
func Fn16078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, b, s, t, d, c, w, g, h, V, x, y, W, X, z, A i
	var Y, C, Z, D, aa, ab, ac, ad, E, n, k, ae, af, ag, ah, ai i
	var aj, ak, al, F, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, G, aM i
	var aN, aO, aP, aQ, l, aR, H, J, aS, aT, K, o, aU, L, aV, aW i
	var aX, N, aY, aZ, a0, q, r, a1, a2, a3, a4, a5, a6, a7, a8, a9 i
	var ba, bb, bc, bd, O, be, bf, bg, bh, bi, f, bj, bk, P, bl, e i
	var Q, R, bm, bn, bo, T i
	var bp, bq j
	_, _, _, _ = aA, aD, aG, a8
	U = m.G0
	b = U - 144
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 128, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t == 0 {
		goto l
	}
	d = s
	c = t
m:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 49, 1))))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, v(u(l0))+4))
	if g != h {
		goto n
	}
	if w&1 == 0 {
		goto o
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 136, 4)))
	switch V + -1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		e = d
	}
c:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if R != 0 {
		d = Q
		c = R
		goto m
	}
l:
	T = 0
r:
	m.G0 = b + 144
	return T
b:
	T = 1
	goto r
s:
	bm = i(*S(p.Add(a, v(u(b))+143)))
	if -1 < bm {
		goto b
	}
	bn = *I(p.Add(a, v(u(b))+132))
	bo = *I(p.Add(a, v(u(b))+140))
	Fn9018(m, bn, bo&2147483647)
	a = m.M
	goto b
n:
	if w&1 != 0 {
		goto t
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if ab != 0 {
		goto f
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 53, 1))))
	if ac != 0 {
		goto f
	}
	ad = i(*B(p.Add(a, v(u(c))+50)))
	if ad != 1 {
		goto u
	}
f:
	E = 0
	n = h
v:
	if E&1 != 0 {
		e = d
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 48, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, k)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto g
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	Fn15659(m, b+132, ai, 859189, 23)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 1))))
	if ak != 1 {
		goto h
	}
	al = i(*B(p.Add(a, v(u(c))+50)))
	if al == 0 {
		goto h
	}
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	ao = *I(p.Add(a, u(c)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 112, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 32, 4)))
	ar = m.T0[aq].(func(*base.Module, i, i, i) i)(m, F, an, ao)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto g
	}
	at = *I(p.Add(a, u(l2)))
	au = *I(p.Add(a, v(u(l2))+8))
	*I(p.Add(a, v(u(b))+104)) = au
	*I(p.Add(a, v(u(b))+100)) = at
	*I(p.Add(a, v(u(b))+96)) = 1529262
	Fn52178(m, 4064, 0, b+96)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
o:
	D = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = D
	*I(p.Add(a, v(u(b))+32)) = D
	Fn52178(m, 4057, 0, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
q:
	X = *I(p.Add(a, v(u(l2))+132))
	if d == X {
		e = d
		goto c
	}
	z = *I(p.Add(a, v(u(c))+40))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 40, 4)))
	if u(z) <= u(C) {
		e = A
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = z
	*I(p.Add(a, v(u(b))+16)) = C
	Fn52178(m, 4062, 0, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
p:
	x = *I(p.Add(a, v(u(c))+40))
	if u(x) < 3 {
		e = d
		goto c
	}
	y = x + -1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = y
	*I(p.Add(a, u(b))) = y
	Fn52178(m, 4057, 0, b)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		goto b
	}
a:
	return 0
t:
	q = h
w:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 48, 4)))
	a3 = m.T0[a2].(func(*base.Module, i) i)(m, r)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		goto x
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 4, 4)))
	Fn16079(m, b+132, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn7953(m, b+132, 1535569, 8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto i
	}
	ba = *I(p.Add(a, u(l2)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 143, 1))))
	bd = *I(p.Add(a, v(u(l2))+8))
	*I(p.Add(a, v(u(b))+56)) = bd
	*I(p.Add(a, v(u(b))+52)) = ba
	if bc < 0 {
		goto y
	}
	O = b + 132
z:
	*I(p.Add(a, v(u(b))+48)) = O
	Fn52178(m, 4064, 0, b+48)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto i
	}
	goto s
A:
	aY = i(*S(p.Add(a, v(u(b))+143)))
	if -1 < aY {
		goto b
	}
	aZ = *I(p.Add(a, v(u(b))+132))
	a0 = *I(p.Add(a, v(u(b))+140))
	Fn9018(m, aZ, a0&2147483647)
	a = m.M
	goto b
u:
	aT = i(*B(p.Add(a, v(u(c))+52)))
	if aT != 1 {
		e = d
		goto c
	}
	K = *I(p.Add(a, v(u(c))+40))
	o = h
B:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 8, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	if K != aV {
		goto j
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 52, 1))))
	if aW != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4))) = K
	Fn52178(m, 4059, 0, b+128)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
C:
	if l == H {
		e = d
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = l
	*I(p.Add(a, v(u(b))+80)) = l
	Fn52178(m, 4057, 0, b+80)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
g:
	l = *I(p.Add(a, v(u(c))+40))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 40, 4)))
	J = n + 4
	if J != g {
		E = base.B2i32(l == H)
		n = J
		goto v
	}
	goto C
h:
	aw = *I(p.Add(a, v(u(l1))+1024))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	Fn16079(m, b+132, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = i(*B(p.Add(a, v(u(c))+49)))
	if az != 1 {
		goto D
	}
	aA = Fn7953(m, b+132, 1535569, 8)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto d
	}
e:
	aI = *I(p.Add(a, u(l2)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 143, 1))))
	aL = *I(p.Add(a, v(u(l2))+8))
	*I(p.Add(a, v(u(b))+120)) = aL
	*I(p.Add(a, v(u(b))+116)) = aI
	if aK < 0 {
		goto E
	}
	G = b + 132
F:
	*I(p.Add(a, v(u(b))+112)) = G
	Fn52178(m, 4064, 0, b+112)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		goto A
	}
d:
	aN = i(m.ExcTag)
	bp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 143, 1))))
	if -1 < aO {
		goto G
	}
	aP = *I(p.Add(a, v(u(b))+132))
	aQ = *I(p.Add(a, v(u(b))+140))
	Fn9018(m, aP, aQ&2147483647)
	a = m.M
G:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(bp)
		m.ExcPending = 1
	}
	goto a
D:
	aC = i(*B(p.Add(a, v(u(c))+51)))
	if aC != 1 {
		goto H
	}
	aD = Fn7953(m, b+132, 1531622, 9)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto d
	}
	goto e
H:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 53, 1))))
	if aF != 1 {
		goto e
	}
	aG = Fn7953(m, b+132, 1530095, 15)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto d
	}
	goto e
E:
	G = aJ
	goto F
j:
	N = o + 4
	if N != g {
		o = N
		goto B
	}
	e = d
	goto c
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = f
	*I(p.Add(a, v(u(b))+72)) = f
	*I(p.Add(a, v(u(b))+68)) = f
	*I(p.Add(a, v(u(b))+64)) = f
	Fn52178(m, 4056, 0, b+64)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
x:
	f = *I(p.Add(a, v(u(c))+40))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 40, 4)))
	if f == bk {
		goto k
	}
	P = q + 4
	if P == g {
		e = d
		goto c
	}
	q = P
	goto w
i:
	bf = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 143, 1))))
	if -1 < bg {
		goto I
	}
	bh = *I(p.Add(a, v(u(b))+132))
	bi = *I(p.Add(a, v(u(b))+140))
	Fn9018(m, bh, bi&2147483647)
	a = m.M
I:
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
	goto a
y:
	O = bb
	goto z
	goto k
}
func Fn16796(m *base.Module, l0 int32) {
	a := m.M
	var a5, c, a6, a7, R, S, a8, aj, a9, ba, bb, bc, bd, e, T, ak i
	var al, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, am, bp, bq, br i
	var U, an, bs, ao, ap, bt, bu, bv, bw, bx, by, bz, bA, aq, bB, bC i
	var bD, bE, bF, bG, f, V, ar, as, bH, bI, bJ, bK, bL, bM, bN, bO i
	var bP, at, W, au, bQ, av, aw, bR, ax, bS, bT, n, bU, bV, bW, bX i
	var g, X, ay, az, bY, bZ, b0, b1, b2, b3, aA, b4, b5, D, b6, aB i
	var aC, b7, E, F, b8, b9, ca, aD, aE, aF, t, w, aG, aH, Y, cb i
	var o, cc, G, k, Z, aa, cd, q, ce, H, ab, l, ac, r, aI, cf i
	var ad, s, aJ, cg, K, ae, ch, aK, aL, x, aM, y, aN, L, N, O i
	var z, ci, aO, aP, cj, af, aQ, ck, aR, aS, aT, ag, aU, cl, aV, aW i
	var cm, cn, co, cp, cq, aX, cr, cs, ct, cu, cv, cw, h, ah, aY, aZ i
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, a0, a1, cH, cI, cJ, cK i
	var cL, a2, a3, cM, cN, cO, cP i
	var A, P, C, Q j
	var ai, a4 d
	_, _, _, _ = bv, co, cJ, cO
	a5 = m.G0
	c = a5 - 112
	m.G0 = c
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	switch a6 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	case 4:
		goto t
	}
	cq = *I(p.Add(a, v(u(l0))+116))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 0, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 128, 4)))
	ai = m.T0[cs].(func(*base.Module, i) d)(m, aX)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *I(p.Add(a, v(u(l0))+116))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 4)))
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(cv)), 106, 1))))
	if cw != 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+112))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if ah == 0 {
		goto u
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 106, 1))))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	if aY&aZ&255 == 0 {
		goto c
	}
	cx = aZ & (aY ^ -1)
	*B(p.Add(a, u(ah))) = b(cx)
d:
	a1 = *I(p.Add(a, v(u(l0))+112))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 28, 4)))
	cJ = m.T0[cI].(func(*base.Module, i, d) i)(m, a1, ai)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
b:
	m.G0 = c + 112
	return
l:
	a3 = *I(p.Add(a, v(u(l0))+112))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 32, 4)))
	cO = m.T0[cN].(func(*base.Module, i, j, i) i)(m, a3, C, a2&1)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto b
e:
	cL = i(*B(p.Add(a, v(u(l0))+107)))
	a2 = cL
	goto l
t:
	aw = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = aw
	*I(p.Add(a, v(u(c))+64)) = 9
	*B(p.Add(a, v(u(c))+68)) = b(aw)
	*J(p.Add(a, v(u(c))+56)) = 1
	*I(p.Add(a, v(u(c))+72)) = c + 76
	bR = *I(p.Add(a, v(u(l0))+116))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 152, 4)))
	n = m.T0[bT].(func(*base.Module, i, i) i)(m, ax, c+56)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *I(p.Add(a, v(u(l0))+116))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 4)))
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(bW)), 106, 1))))
	if bX != 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+112))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if X == 0 {
		goto v
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 106, 1))))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if ay&az&255 == 0 {
		goto f
	}
	bY = az & (ay ^ -1)
	*B(p.Add(a, u(X))) = b(bY)
g:
	aW = *I(p.Add(a, v(u(l0))+112))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 40, 4)))
	co = m.T0[cn].(func(*base.Module, i, i) i)(m, aW, n)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto b
s:
	bA = *I(p.Add(a, v(u(l0))+116))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 132, 4)))
	C = m.T0[bC].(func(*base.Module, i) j)(m, aq)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *I(p.Add(a, v(u(l0))+116))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 4)))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(bF)), 106, 1))))
	if bG != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+112))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if V == 0 {
		goto w
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if ar&as&255 == 0 {
		goto h
	}
	bH = as & (ar ^ -1)
	*B(p.Add(a, u(V))) = b(bH)
	goto e
r:
	a7 = *I(p.Add(a, v(u(l0))+116))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 98, 1))))
	if 19 < u(S) {
		goto m
	}
	if i(1)<<(uint(S)%32)&949376 == 0 {
		goto m
	}
	a8 = *I(p.Add(a, u(R)))
	if S == 11 {
		goto x
	}
	aj = 136
y:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8+aj)), 0, 4)))
	A = m.T0[a9].(func(*base.Module, i) j)(m, R)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *I(p.Add(a, v(u(l0))+116))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(bc)), 106, 1))))
	if bd != 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+112))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if T == 0 {
		goto z
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if ak&al&255 == 0 {
		goto i
	}
	be = al & (ak ^ -1)
	*B(p.Add(a, u(T))) = b(be)
j:
	ap = *I(p.Add(a, v(u(l0))+112))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 36, 4)))
	bv = m.T0[bu].(func(*base.Module, i, j) i)(m, ap, A)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
m:
	bx = i(*B(p.Add(a, v(u(l0))+98)))
	if bx != 245 {
		goto A
	}
	Fn16797(m, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
x:
	aj = 140
	goto y
a:
	return
i:
	bk = *I(p.Add(a, u(e)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 168, 4)))
	bm = m.T0[bl].(func(*base.Module, i) i)(m, e)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *I(p.Add(a, u(e)))
	if bm == 11 {
		goto B
	}
	am = 60
C:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo+am)), 0, 4)))
	P = m.T0[bp].(func(*base.Module, i) j)(m, e)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = i(*B(p.Add(a, v(u(l0))+107)))
	if br != 1 {
		goto D
	}
	U = base.B2i32(v(P) < v(A)) - base.B2i32(v(A) < v(P))
E:
	an = 0
	bs = i(*B(p.Add(a, v(u(l0))+211)))
	if bs != 0 {
		goto F
	}
	ao = base.B2i32(an < U)
G:
	if ao != 1 {
		goto b
	}
	goto j
z:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if bf != 1 {
		goto H
	}
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))))
	if bg == 0 {
		goto i
	}
	bh = 0
	*B(p.Add(a, v(u(e))+17)) = b(bh)
	goto j
H:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 1690, 1))))
	if bj != 0 {
		goto j
	}
	goto i
B:
	am = 56
	goto C
D:
	U = base.B2i32(P < A) - base.B2i32(A < P)
	goto E
F:
	ao = base.B2i32(U < an)
	goto G
A:
	Fn16798(m, l0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
h:
	bN = *I(p.Add(a, u(f)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 52, 4)))
	Q = m.T0[bO].(func(*base.Module, i) j)(m, f)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	at = i(*B(p.Add(a, v(u(l0))+107)))
	if at != 1 {
		goto I
	}
	W = base.B2i32(v(Q) < v(C)) - base.B2i32(v(C) < v(Q))
J:
	au = 0
	bQ = i(*B(p.Add(a, v(u(l0))+211)))
	if bQ != 0 {
		goto K
	}
	av = base.B2i32(au < W)
L:
	if av != 1 {
		goto b
	}
	a2 = at
	goto l
w:
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if bI != 1 {
		goto M
	}
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 17, 1))))
	if bJ == 0 {
		goto h
	}
	bK = 0
	*B(p.Add(a, v(u(f))+17)) = b(bK)
	goto e
M:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(bL)), 1690, 1))))
	if bM != 0 {
		goto e
	}
	goto h
I:
	W = base.B2i32(Q < C) - base.B2i32(C < Q)
	goto J
K:
	av = base.B2i32(W < au)
	goto L
f:
	aA = 0
	*I(p.Add(a, v(u(c))+20)) = aA
	*I(p.Add(a, v(u(c))+8)) = 9
	*B(p.Add(a, v(u(c))+12)) = b(aA)
	*J(p.Add(a, u(c))) = 1
	*I(p.Add(a, v(u(c))+16)) = c + 20
	b4 = *I(p.Add(a, u(g)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 72, 4)))
	D = m.T0[b5].(func(*base.Module, i, i) i)(m, g, c)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if aB != aC {
		goto N
	}
	b7 = *I(p.Add(a, v(u(D))+4))
	E = 8
	F = 9
	b8 = base.I32_div_s(b7+E, F)
	b9 = *I(p.Add(a, v(u(n))+4))
	ca = base.I32_div_s(b9+E, F)
	aD = *I(p.Add(a, u(D)))
	aE = base.I32_div_s(aD+E, F)
	aF = 2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	aG = *I(p.Add(a, u(n)))
	aH = base.I32_div_s(aG+E, F)
	Y = w + aH<<(uint(aF)%32)
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if cb != 0 {
		k = w
		Z = aH
		goto O
	}
	if aG < 1 {
		G = w
		goto n
	}
	o = w + 4
P:
	if u(Y) <= u(o) {
		G = o
		goto n
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if cc == 0 {
		o = o + 4
		goto P
	}
	G = o
n:
	k = G
	Z = (Y - G) >> 2
O:
	aa = t + aE<<(uint(aF)%32)
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if cd != 0 {
		ab = aE
		l = t
		goto Q
	}
	if aD < 1 {
		H = t
		goto o
	}
	q = t + 4
R:
	if u(aa) <= u(q) {
		H = q
		goto o
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if ce == 0 {
		q = q + 4
		goto R
	}
	H = q
o:
	ab = (aa - H) >> 2
	l = H
Q:
	if ab <= Z {
		goto S
	}
	af = 1
p:
	aQ = af
T:
	ck = i(*B(p.Add(a, v(u(n))+12)))
	if ck == aQ {
		goto U
	}
	aR = -1
V:
	aS = aR
W:
	ag = aS
X:
	aU = 0
	cl = i(*B(p.Add(a, v(u(l0))+211)))
	if cl != 0 {
		goto Y
	}
	aV = base.B2i32(aU < ag)
Z:
	if aV != 1 {
		goto b
	}
	goto g
v:
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if bZ != 1 {
		goto aa
	}
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 17, 1))))
	if b0 == 0 {
		goto f
	}
	b1 = 0
	*B(p.Add(a, v(u(g))+17)) = b(b1)
	goto g
aa:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b2)), 1690, 1))))
	if b3 != 0 {
		goto g
	}
	goto f
N:
	if u(aC) < u(aB) {
		goto ab
	}
	aT = 1
ac:
	ag = aT
	goto X
S:
	if ab != Z {
		goto q
	}
	ac = ca<<2 + -4
ad:
	r = Y + ac
	aI = base.B2i32(u(r) < u(k))
	if u(r) < u(k) {
		goto ae
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if cf == 0 {
		ac = ac + -4
		goto ad
	}
ae:
	ad = b8<<2 + -4
af:
	s = aa + ad
	aJ = base.B2i32(u(s) < u(l))
	if u(s) < u(l) {
		goto ag
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if cg == 0 {
		ad = ad + -4
		goto af
	}
ag:
	if u(k) <= u(r) {
		goto ah
	}
	L = k
	N = l
	O = aI
	z = aJ
k:
	if O != 0 {
		goto ai
	}
	if z != 0 {
		goto q
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aO = L
	aP = ci
aj:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	af = base.B2i32(cj < aP)
	goto p
q:
	aQ = 0
	goto T
ai:
	if z != 0 {
		goto ak
	}
	af = 1
	goto p
ah:
	if u(s) < u(l) {
		L = k
		N = l
		O = aI
		z = aJ
		goto k
	}
	K = k
	ae = l
al:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if ch != aK {
		aO = K
		aP = aK
		goto aj
	}
	aL = 4
	x = ae + aL
	aM = base.B2i32(u(s) < u(x))
	y = K + aL
	aN = base.B2i32(u(r) < u(y))
	if u(r) < u(y) {
		L = y
		N = x
		O = aN
		z = aM
		goto k
	}
	if u(x) <= u(s) {
		K = y
		ae = x
		goto al
	}
	L = y
	N = x
	O = aN
	z = aM
	goto k
ak:
	aS = 0
	goto W
U:
	aR = 1
	goto V
ab:
	aT = -1
	goto ac
Y:
	aV = base.B2i32(ag < aU)
	goto Z
c:
	cD = *I(p.Add(a, u(h)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 48, 4)))
	a4 = m.T0[cE].(func(*base.Module, i) d)(m, h)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = i(*B(p.Add(a, v(u(l0))+211)))
	if cG != 0 {
		goto am
	}
	a0 = base.F64_le(ai, a4) ^ 1
an:
	if a0 != 1 {
		goto b
	}
	goto d
u:
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if cy != 1 {
		goto ao
	}
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 17, 1))))
	if cz == 0 {
		goto c
	}
	cA = 0
	*B(p.Add(a, v(u(h))+17)) = b(cA)
	goto d
ao:
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(cB)), 1690, 1))))
	if cC != 0 {
		goto d
	}
	goto c
am:
	a0 = base.F64_lt(ai, a4)
	goto an
}
func Fn19405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, d, aE, aF, aG, Y, Z, aH, aI, c, aJ, aa, aK, aL, R, ab i
	var S, ac, ad, aM, ae, aN, D, af, aO, aP, aQ, ag, T, aR, aS, aT i
	var ah, ai, aU, E, aV, aW, aX, w, U, F, V, W, aY, X, aZ, aj i
	var a0, a1, ak, a2, a3, a4, a5, a6, G, a7, a8, a9, l, K, x, L i
	var N, ba, O, bb, al, bc, bd, am, be, bf, an, bg, bh, bi, bj, bk i
	var P, bl, bm, bn, g, y, n, z, A, bo, C, bp, ao, bq, br, ap i
	var bs, bt, aq, bu, bv, ar, bw, bx, by, bz, bA, Q, bB, bC, bD, f i
	var o, k, q, r, bE, s, bF, as, bG, bH, at, bI, bJ, au, bK, bL i
	var av, bM, bN, aw, bO, bP, bQ, bR, e i
	var t, bS, bT, ax, ay, az, aA, aB, aC j
	aD = m.G0
	d = aD - 32
	m.G0 = d
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	aG = *I(p.Add(a, v(u(l3))+24))
	Y = aF - aG
	if 4294967290 < u(Y+-7) {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aE
	Z = 0
	Fn52178(m, 1582, Z, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	e = Z
a:
	m.G0 = d + 32
	return e
d:
	switch Y + -2 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	default:
		e = 0
		goto a
	}
b:
	return 0
i:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	Q = Fn9693(m, 160, bA, 9685386)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	if Q == 0 {
		e = Q
		goto a
	}
	aC = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = aC
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = aC
	bC = *I(p.Add(a, v(u(l3))+20))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	f = 2
	o = bC + bD<<(uint(f)%32)
	k = *I(p.Add(a, v(u(l3))+24))
	q = 6
	r = 67108860
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(k)>>(uint(q)%32))&r)), 0, 4)))
	s = 255
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE+k&s<<(uint(f)%32))), 0, 4)))
	as = k + 1
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(as)>>(uint(q)%32))&r)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG+as&s<<(uint(f)%32))), 0, 4)))
	at = k + f
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(at)>>(uint(q)%32))&r)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI+at&s<<(uint(f)%32))), 0, 4)))
	au = k + 3
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(au)>>(uint(q)%32))&r)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK+au&s<<(uint(f)%32))), 0, 4)))
	av = k + 4
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(av)>>(uint(q)%32))&r)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM+av&s<<(uint(f)%32))), 0, 4)))
	aw = k + 5
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(aw)>>(uint(q)%32))&r)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO+aw&s<<(uint(f)%32))), 0, 4)))
	bQ = Fn19408(m, Q, d+16, bF, bH, bJ, bL, bN, bP)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 4))) = 10051584
	e = Q
	goto a
h:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	P = Fn9693(m, 160, bk, 9685386)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if P == 0 {
		e = P
		goto a
	}
	aB = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = aB
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = aB
	bm = *I(p.Add(a, v(u(l3))+20))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = 2
	y = bm + bn<<(uint(g)%32)
	n = *I(p.Add(a, v(u(l3))+24))
	z = 6
	A = 67108860
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(y+i(u(n)>>(uint(z)%32))&A)), 0, 4)))
	C = 255
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo+n&C<<(uint(g)%32))), 0, 4)))
	ao = n + 1
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(y+i(u(ao)>>(uint(z)%32))&A)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq+ao&C<<(uint(g)%32))), 0, 4)))
	ap = n + g
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(y+i(u(ap)>>(uint(z)%32))&A)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs+ap&C<<(uint(g)%32))), 0, 4)))
	aq = n + 3
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(y+i(u(aq)>>(uint(z)%32))&A)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu+aq&C<<(uint(g)%32))), 0, 4)))
	ar = n + 4
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(y+i(u(ar)>>(uint(z)%32))&A)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw+ar&C<<(uint(g)%32))), 0, 4)))
	by = Fn19407(m, P, d+16, bp, br, bt, bv, bx)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4))) = 10051584
	e = P
	goto a
g:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	G = Fn9693(m, 160, a6, 9685386)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	if G == 0 {
		e = G
		goto a
	}
	aA = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = aA
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = aA
	a8 = *I(p.Add(a, v(u(l3))+20))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	l = 2
	K = a8 + a9<<(uint(l)%32)
	x = *I(p.Add(a, v(u(l3))+24))
	L = 6
	N = 67108860
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(x)>>(uint(L)%32))&N)), 0, 4)))
	O = 255
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba+x&O<<(uint(l)%32))), 0, 4)))
	al = x + 1
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(al)>>(uint(L)%32))&N)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc+al&O<<(uint(l)%32))), 0, 4)))
	am = x + l
	be = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(am)>>(uint(L)%32))&N)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be+am&O<<(uint(l)%32))), 0, 4)))
	an = x + 3
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(an)>>(uint(L)%32))&N)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg+an&O<<(uint(l)%32))), 0, 4)))
	bi = Fn17414(m, G, d+16, bb, bd, bf, bh)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4))) = 10051584
	e = G
	goto a
f:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	E = Fn9693(m, 160, aU, 9685386)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if E == 0 {
		e = E
		goto a
	}
	az = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = az
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = az
	aW = *I(p.Add(a, v(u(l3))+20))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	w = 2
	U = aW + aX<<(uint(w)%32)
	F = *I(p.Add(a, v(u(l3))+24))
	V = 6
	W = 67108860
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(F)>>(uint(V)%32))&W)), 0, 4)))
	X = 255
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY+F&X<<(uint(w)%32))), 0, 4)))
	aj = F + 1
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(aj)>>(uint(V)%32))&W)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0+aj&X<<(uint(w)%32))), 0, 4)))
	ak = F + w
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(U+i(u(ak)>>(uint(V)%32))&W)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2+ak&X<<(uint(w)%32))), 0, 4)))
	a4 = Fn19406(m, E, d+16, aZ, a1, a3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4))) = 10051584
	e = E
	goto a
e:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, aI, 9685386)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if c == 0 {
		e = c
		goto a
	}
	aa = d + 24
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = t
	aK = *I(p.Add(a, v(u(l3))+20))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	R = 2
	ab = aK + aL<<(uint(R)%32)
	S = *I(p.Add(a, v(u(l3))+24))
	ac = 6
	ad = 67108860
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ab+i(u(S)>>(uint(ac)%32))&ad)), 0, 4)))
	ae = 255
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+S&ae<<(uint(R)%32))), 0, 4)))
	D = 1
	af = S + D
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(ab+i(u(af)>>(uint(ac)%32))&ad)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO+af&ae<<(uint(R)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = bS
	aQ = 12
	bT = *J(p.Add(a, u(aa)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aQ)), 0, 8))) = bT
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	ag = 15060140
	*I(p.Add(a, v(u(c))+44)) = ag
	T = 0
	*B(p.Add(a, v(u(c))+40)) = b(T)
	*I(p.Add(a, v(u(c))+36)) = T
	*I(p.Add(a, v(u(c))+32)) = ag
	*I(p.Add(a, v(u(c))+28)) = T
	*J(p.Add(a, v(u(c))+20)) = t
	*I(p.Add(a, u(c))) = 9948048
	aR = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(aR)
	aS = 256
	*H(p.Add(a, v(u(c))+96)) = h(aS)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = t
	*B(p.Add(a, v(u(c))+76)) = b(D)
	*J(p.Add(a, v(u(c))+68)) = t
	*B(p.Add(a, v(u(c))+64)) = b(D)
	*J(p.Add(a, v(u(c))+56)) = t
	aT = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aT&4096 != 0 {
		goto j
	}
	ah = 3
k:
	*I(p.Add(a, v(u(c))+52)) = ah
	ax = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = ax
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = ax
	ay = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ay
	ai = 1
	*I(p.Add(a, v(u(c))+136)) = ai
	*B(p.Add(a, v(u(c))+132)) = b(ai)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = aP
	*I(p.Add(a, v(u(c))+120)) = aN
	*I(p.Add(a, u(c))) = 10051584
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ay
	e = c
	goto a
j:
	ah = D
	goto k
}
func Fn20610(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a8, c, h, a9, ba, L, bb, bc, N, bd, ae, be, bf, f, bg, af i
	var bh, O, ag, P, ah, ai, aj, e, bi, ak, bj, al, Q, bk, x, am i
	var bl, bm, bn, an, bo, l, ao, bp, ap, aq, ar, as, bq, y, z, n i
	var R, br, A, C, at, S, au, av, o, bs, bt, aw, D, bu, bv, ax i
	var E, T, ay, bw, bx, by, U, bz, q, F, az, aA, aB, bA, bB, bC i
	var bD, bE, bF, r, s, aC, bG, bH, bI, bJ, bK, bL, bM, t, bN, bO i
	var aD, bP, w, aE, bQ, aF, aG, aH, bR, bS, V, G, aI, aJ, bT, bU i
	var bV, bW, bX, bY, W, X, H, aK, Y, bZ, aL, b0, aM, aN, b1, b2 i
	var b3, b4, b5, b6, b7, aO, b8, b9, aP, ca, g, cb, aQ, cc, Z, aa i
	var aR, aS, cd, aT, ce, cf, aU, cg, aV, ch, ab, ac, aW, aX i
	var ci, d, aY, aZ, a0, a1, a2, K, cj, ck, cl, cm, cn, co, cp, ad j
	var cq, a3, a4, a5, cr, cs, ct, cu, cv, cw, cx, cy, a6, a7, cz, cA j
	var cB, cC, cD j
	_ = bU
	a8 = m.G0
	c = a8 - 48
	m.G0 = c
	h = 0
r:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	if u(a9) <= u(h) {
		goto s
	}
	ba = *I(p.Add(a, v(u(l0))+112))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(ba+h<<2)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 28, 4)))
	N = m.T0[bc].(func(*base.Module, i) i)(m, L)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto f
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	f = Fn13858(m, be+4, bf<<3)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		g = 0
		goto a
	}
	if f == 0 {
		goto d
	}
	af = *I(p.Add(a, v(u(l1))+68))
	if af == 0 {
		goto t
	}
	bh = *I(p.Add(a, v(u(l1))+8))
	O = bh + 88
	ag = af
	P = f
u:
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = ci
	ah = ag + -1
	if ah != 0 {
		O = O + 136
		ag = ah
		P = P + 8
		goto u
	}
t:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	aj = ai
	e = ai
	d = 0
v:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	if u(aj+bi<<4) <= u(e) {
		goto w
	}
	ak = e + 8
	D = 0
x:
	bu = *I(p.Add(a, v(u(l1))+68))
	if u(bu) <= u(D) {
		goto y
	}
	bv = *I(p.Add(a, v(u(l1))+8))
	ax = D * 136
	E = *I(p.Add(a, base.MemoryEA(m, v(u(bv+ax)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 4)))
	if T != 0 {
		goto z
	}
	ay = *I(p.Add(a, v(u(E))+20))
	bw = Fn9478(m, ay)
	a = m.M
	r = ay
	s = bw
c:
	aC = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 112, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 12, 4)))
	bK = m.T0[bJ].(func(*base.Module, i, i, i, i, i) i)(m, aC, bG, bH, r, s)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		g = f
		goto a
	}
	if bK == 0 {
		goto A
	}
B:
	D = D + 1
	goto x
g:
	h = h + 1
	goto r
d:
	cD = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	*J(p.Add(a, v(u(l0))+128)) = cD | j(1)<<(uint(base.I64_extend_i32_u(h))%64)
	goto g
e:
	aV = *I(p.Add(a, v(u(l1))+68))
	if aV == 0 {
		goto d
	}
	ch = *I(p.Add(a, v(u(l1))+8))
	ab = ch + 88
	ac = f
	aW = aV
C:
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = cC
	aX = aW + -1
	if aX != 0 {
		ab = ab + 136
		ac = ac + 8
		aW = aX
		goto C
	}
	goto d
D:
	cd = i(*B(p.Add(a, v(u(c))+24)))
	if cd != 1 {
		goto E
	}
	aT = 0
	*I(p.Add(a, v(u(c))+20)) = aT
	*B(p.Add(a, v(u(c))+24)) = b(aT)
	ce = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, ce)
	a = m.M
E:
	cf = i(*B(p.Add(a, v(u(c))+44)))
	if cf != 1 {
		goto e
	}
	aU = 0
	*I(p.Add(a, v(u(c))+40)) = aU
	*B(p.Add(a, v(u(c))+44)) = b(aU)
	cg = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, cg)
	a = m.M
	goto e
s:
	m.G0 = c + 48
	return
f:
	return
a:
	cb = i(m.ExcTag)
	cA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if g == 0 {
		goto h
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	if aQ == 0 {
		goto h
	}
	cc = *I(p.Add(a, v(u(l1))+8))
	Z = cc + 88
	aa = g
	aR = aQ
F:
	cB = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = cB
	aS = aR + -1
	if aS != 0 {
		Z = Z + 136
		aa = aa + 8
		aR = aS
		goto F
	}
h:
	{
		m.ExcTag = u(cb)
		m.ExcVals[0] = v(cA)
		m.ExcPending = 1
	}
	goto f
y:
	V = *I(p.Add(a, v(u(l1))+4))
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(G)
	*I(p.Add(a, v(u(c))+40)) = G
	aI = 15060140
	*I(p.Add(a, v(u(c))+36)) = aI
	a7 = 0
	*J(p.Add(a, v(u(c))+28)) = a7
	*B(p.Add(a, v(u(c))+24)) = b(G)
	*I(p.Add(a, v(u(c))+20)) = G
	*I(p.Add(a, v(u(c))+16)) = aI
	*J(p.Add(a, v(u(c))+8)) = a7
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(ae<<3)), 14775920, 4)))
	bT = Fn9478(m, aJ)
	a = m.M
	bU = Fn28764(m, c+8, aJ, bT)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	Fn20612(m, V, c+28, ak, e)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 1756, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 52, 4)))
	W = 3128
	X = 0
	H = -40
G:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(k[3]))), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(k[4]))), 0, 4)))
	if W < Y {
		goto i
	}
	if aK+Y <= W {
		goto i
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 4, 4)))
	aL = 2
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ+(W-Y)<<(uint(aL)%32)+X<<(uint(aL)%32))), 0, 4)))
	aN = b0
H:
	b1 = Fn11009(m, c+28)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	b3 = Fn11009(m, c+8)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+4)) = b3
	*I(p.Add(a, u(c))) = b1
	Fn25222(m, V, 1, 3128, aN, c)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	goto D
w:
	bj = *I(p.Add(a, v(u(l1))+68))
	if bj == 0 {
		goto I
	}
	al = 0
	Q = 88
J:
	bk = *I(p.Add(a, v(u(l1))+8))
	x = bk + Q
	am = x + -88
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(x+-84)), 0, 4)))
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(bl)), 48, 8)))
	switch ae + -10 {
	case 0:
		goto K
	case 1:
		goto L
	default:
		K = 0
	}
j:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 524, 4)))
	if bn == 0 {
		goto k
	}
	an = *I(p.Add(a, v(u(l1))+68))
	if an == 0 {
		goto k
	}
	bo = *I(p.Add(a, v(u(l1))+8))
	l = bo + 88
	ao = an
M:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l+-84)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 524, 4)))
	if ap == 0 {
		goto l
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 520, 4)))
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 64, 8)))
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 120, 8)))
	if cj&ck == 0 {
		goto l
	}
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	cm = *J(p.Add(a, v(u(aq))+32))
	*J(p.Add(a, u(l))) = cl | K&(cm^-1)
l:
	ar = ao + -1
	if ar != 0 {
		l = l + 136
		ao = ar
		goto M
	}
k:
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, u(x))) = cn | K
	as = al + 1
	bq = *I(p.Add(a, v(u(l1))+68))
	if u(as) < u(bq) {
		al = as
		Q = Q + 136
		goto J
	}
I:
	y = *I(p.Add(a, v(u(l1))+68))
	if y != 0 {
		goto N
	}
	aw = 0
O:
	if aw == 0 {
		goto g
	}
	goto e
L:
	a1 = 0
	if aY&d == a1 {
		goto P
	}
	a2 = d ^ -1
Q:
	K = a2
	goto j
K:
	aZ = 0
	if aY&d == aZ {
		goto R
	}
	a0 = aZ
S:
	K = a0
	goto j
R:
	a0 = d
	goto S
P:
	a2 = a1
	goto Q
N:
	z = *I(p.Add(a, v(u(l1))+8))
	n = 0
T:
	R = z + n*136
	co = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 88, 8)))
	if co == 0 {
		S = n
		goto m
	}
	br = *I(p.Add(a, v(u(R))+4))
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(br)), 48, 8)))
	A = z + 88
	C = 0
U:
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	if ad&cp == 0 {
		goto n
	}
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(R+88)), 0, 8)))
	a3 = cq | ad
	*J(p.Add(a, u(A))) = a3
	if u(n) <= u(C) {
		goto n
	}
	if a3 != ad {
		goto V
	}
n:
	at = C + 1
	if y != at {
		A = A + 136
		C = at
		goto U
	}
	S = n
m:
	au = S + 1
	if u(au) < u(y) {
		n = au
		goto T
	}
	av = 136
	o = z + av
W:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(o+-132)), 0, 4)))
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(bs)), 48, 8)))
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(o+-48)), 0, 8)))
	bt = base.B2i32(a4&a5 != 0)
	if a4&a5 != 0 {
		goto X
	}
	if u(o) < u(z+y*av) {
		o = o + 136
		goto W
	}
X:
	aw = bt
	goto O
V:
	S = C + -1
	goto m
A:
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 48, 8)))
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 8)))
	if cr&cs != 0 {
		a6 = d
		goto Y
	}
	bM = *I(p.Add(a, v(u(l1))+8))
	t = bM + ax
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 88, 8)))
	*J(p.Add(a, v(u(t))+88)) = ct | d
	bN = *I(p.Add(a, v(u(t))+4))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 524, 4)))
	if bO == 0 {
		goto o
	}
	aD = *I(p.Add(a, v(u(l1))+68))
	if aD == 0 {
		goto o
	}
	bP = *I(p.Add(a, v(u(l1))+8))
	w = bP + 88
	aE = aD
Z:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(w+-84)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 524, 4)))
	if aF == 0 {
		goto p
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 520, 4)))
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(aG)), 64, 8)))
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 120, 8)))
	if cu&cv == 0 {
		goto p
	}
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	cx = *J(p.Add(a, v(u(aG))+32))
	*J(p.Add(a, u(w))) = cw | d&(cx^-1)
p:
	aH = aE + -1
	if aH != 0 {
		w = w + 136
		aE = aH
		goto Z
	}
o:
	bR = *I(p.Add(a, v(u(t))+4))
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(bR)), 48, 8)))
	a6 = cy | d
Y:
	bS = *I(p.Add(a, v(u(N))+4))
	aj = bS
	e = e + 16
	d = a6
	goto v
z:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 8, 4)))
	U = m.T0[by].(func(*base.Module, i) i)(m, T)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		g = f
		goto a
	}
	q = *I(p.Add(a, v(u(E))+20))
	F = Fn9478(m, q)
	a = m.M
	if U == 0 {
		r = q
		s = F
		goto c
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if az == 0 {
		r = q
		s = F
		goto c
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if aA == 0 {
		r = q
		s = F
		goto c
	}
	aB = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bB = *I(p.Add(a, u(U)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 112, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 12, 4)))
	bE = m.T0[bD].(func(*base.Module, i, i, i, i, i) i)(m, aB, bA, aA, bB, az)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		g = f
		goto a
	}
	if bE != 0 {
		goto B
	}
	r = q
	s = F
	goto c
b:
	b6 = i(m.ExcTag)
	cz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if b7 != 1 {
		goto aa
	}
	aO = 0
	*I(p.Add(a, v(u(c))+20)) = aO
	*B(p.Add(a, v(u(c))+24)) = b(aO)
	b8 = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, b8)
	a = m.M
aa:
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if b9 != 1 {
		goto ab
	}
	aP = 0
	*I(p.Add(a, v(u(c))+40)) = aP
	*B(p.Add(a, v(u(c))+44)) = b(aP)
	ca = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, ca)
	a = m.M
ab:
	{
		m.ExcTag = u(b6)
		m.ExcVals[0] = v(cz)
		m.ExcPending = 1
	}
	g = f
	goto a
q:
	aN = 433701
	goto H
i:
	aM = H + 4
	if aM != 0 {
		X = aK + X
		H = aM
		goto G
	}
	goto q
	goto q
}
func Fn20718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ap, c, k, aq, ar, as, t, G, at, au, av, K, aw, ax, ay, az i
	var aA, L, aB, aC, y, r, l, aD, aE, N, aF, aG, aH, aI, O, aJ i
	var aK, P, aL, Q, R, aM, q, n, e, S, z, aN, aO, aP, T, aQ i
	var aR, A, aS, aT, U, V, aU, aV, W, aW, aX, aY, aZ, a0, a1, X i
	var a2, a3, Y, a4, Z, aa, a5, a6, a7, a8, a9, ab, ac, ad, ae, ba i
	var af, bb, bc, bd, be, bf, s, bg, bh, bi, ag, ah, ai, bj, aj, bk i
	var g, ak, d, bl, bm, C, bn, bo, w, bp, D, bq, br, bs, E, bt i
	var bu, bv, o, bw, bx, F, by, bz, bA, f i
	var al, am, an, ao, x j
	ap = m.G0
	c = ap - 96
	m.G0 = c
	k = 1
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ar = Fn16390(m, aq, 20000, c+72)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		f = k
		goto b
	}
	t = l0 + 68
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if G == 0 {
		goto l
	}
	at = Fn10068(m, G, l1, t)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		f = k
		goto b
	}
l:
	av = *I(p.Add(a, v(u(l0))+36))
	K = l0 + 36
	aw = Fn20719(m, l1, K, 963669)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 9359917
	*I(p.Add(a, u(c))) = 963669
	Fn52178(m, 1362, 0, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	f = k
b:
	m.G0 = c + 96
	return f
a:
	return 0
m:
	az = Fn20719(m, l1, K, 764914)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto n
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if L != 0 {
		goto o
	}
	aB = *I(p.Add(a, v(u(l1))+4))
	Fn24163(m, aB, l0+52, 1149, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	f = k
	goto b
d:
	if E == 0 {
		f = C
		goto b
	}
	bt = *I(p.Add(a, v(u(c))+92))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1352, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1108, 4)))
	o = Fn20721(m, E, bu, bv, r, 1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 124, 4))) = ah
	*I(p.Add(a, v(u(o))+120)) = ai
	*I(p.Add(a, v(u(o))+108)) = base.I32_wrap_i64(j(v(al) >> 32))
	*I(p.Add(a, v(u(o))+104)) = ak
	*I(p.Add(a, v(u(o))+112)) = bt
	bx = *I(p.Add(a, v(u(l))+1272))
	F = *I(p.Add(a, v(u(c))+92))
	*I(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 4))) = F
	*I(p.Add(a, v(u(o))+116)) = L
	*I(p.Add(a, u(o))) = 10275788
	*I(p.Add(a, v(u(l))+1272)) = F + 220
	by = *I(p.Add(a, v(u(l))+1264))
	*I(p.Add(a, v(u(l))+1264)) = by + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 220, 4))) = 0
	bz = Fn23236(m, l, y, o)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	f = bz
	goto b
p:
	bq = Fn52150(m, w, 128)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto q
	}
	E = bq
	goto d
e:
	f = 1
	goto b
f:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aj = Fn9693(m, 248, bj, 9685386)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if aj == 0 {
		goto e
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = x
	g = 0
	ak = base.I32_wrap_i64(al)
	d = Fn13127(m, aj, c+72, g, g, ak)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 152, 8))) = x
	*I(p.Add(a, u(d))) = 9921212
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 208, 2))) = h(g)
	*I(p.Add(a, v(u(d))+204)) = g
	*B(p.Add(a, v(u(d))+200)) = b(g)
	*I(p.Add(a, v(u(d))+196)) = g
	bl = 65535
	*H(p.Add(a, v(u(d))+192)) = h(bl)
	*I(p.Add(a, v(u(d))+188)) = g
	*B(p.Add(a, v(u(d))+184)) = b(g)
	*I(p.Add(a, v(u(d))+180)) = g
	*J(p.Add(a, v(u(d))+172)) = -1
	*I(p.Add(a, v(u(d))+48)) = 2
	*J(p.Add(a, base.MemoryEA(m, v(u(d+160)), 0, 8))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(d+168)), 0, 4))) = g
	bm = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 244, 1))) = b(bm)
	*J(p.Add(a, v(u(d))+236)) = 4
	*I(p.Add(a, v(u(d))+228)) = -1
	C = 1
	*I(p.Add(a, v(u(d))+216)) = C
	*I(p.Add(a, v(u(d))+212)) = 9933540
	*I(p.Add(a, u(d))) = 9932856
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = d
	bn = Fn10068(m, d, l1, c+92)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		f = C
		goto b
	}
	w = *I(p.Add(a, v(u(l1))+8))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	D = *I(p.Add(a, v(u(w))+4))
	if u(bp-D) < 128 {
		goto p
	}
	*I(p.Add(a, v(u(w))+4)) = D + 128
	E = D
	goto d
g:
	ag = 0
	ah = ag
	ai = ag
	goto f
n:
	q = *I(p.Add(a, v(u(l1))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1024, 4)))
	if av != 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8964, 4)))
	S = e + 52
r:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if z != 0 {
		goto s
	}
	U = n
t:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 1108, 4)))
	if V == 0 {
		goto c
	}
	aU = *I(p.Add(a, v(u(l0))+44))
	aV = *I(p.Add(a, v(u(l0))+48))
	W = Fn23435(m, V, aU, aV, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if W == 0 {
		goto c
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if aX != 0 {
		goto u
	}
	aY = *I(p.Add(a, v(u(l1))+4))
	Fn24163(m, aY, l0+52, 1149, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	f = k
	goto b
o:
	y = *I(p.Add(a, v(u(l1))+4))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 1024, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1084, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1280, 4)))
	if aD != 2 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 915668
	*I(p.Add(a, v(u(c))+16)) = 764914
	Fn52178(m, 1363, 0, c+16)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	f = k
	goto b
v:
	N = 1
	aF = *I(p.Add(a, v(u(l))+1276))
	if aF != N {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 1515169
	*I(p.Add(a, v(u(c))+32)) = 764914
	Fn52178(m, 1362, 0, c+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	f = N
	goto b
w:
	al = *J(p.Add(a, v(u(l0))+44))
	aH = *I(p.Add(a, v(u(r))+8))
	if aH != 0 {
		goto h
	}
	aI = i(*B(p.Add(a, v(u(r))+1041)))
	if aI&1 != 0 {
		goto h
	}
	O = *I(p.Add(a, v(u(r))+20))
	if O == 0 {
		goto g
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	if aJ == 0 {
		goto g
	}
h:
	aK = *I(p.Add(a, v(u(y))+12))
	P = *I(p.Add(a, v(u(l0))+60))
	aL = *I(p.Add(a, v(u(l0))+64))
	Q = aL - P
	R = Fn52155(m, aK, P, Q)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if R != 0 {
		ah = Q
		ai = R
		goto f
	}
	goto e
i:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1084, 4)))
	ba = *I(p.Add(a, v(u(q))+12))
	af = Fn9898(m, 120, ba, 9685386)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if af == 0 {
		f = k
		goto b
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 4)))
	bd = *I(p.Add(a, u(t)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 1352, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1108, 4)))
	s = Fn20721(m, af, be, bf, n, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 116, 4))) = ac
	*I(p.Add(a, v(u(s))+112)) = ad
	*I(p.Add(a, v(u(s))+108)) = bd
	*I(p.Add(a, v(u(s))+104)) = bc
	*I(p.Add(a, u(s))) = 10275680
	bh = Fn23236(m, ae, q, s)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	f = bh
	goto b
j:
	ab = 0
	ac = ab
	ad = ab
	goto i
c:
	an = *J(p.Add(a, v(u(l0))+36))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = an
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 980, 4)))
	a7 = *I(p.Add(a, v(u(l0))+68))
	ao = *J(p.Add(a, v(u(l0))+44))
	*J(p.Add(a, v(u(c))+40)) = ao
	*J(p.Add(a, v(u(c))+48)) = an
	*J(p.Add(a, v(u(c))+56)) = ao
	a8 = Fn20720(m, q, c+48, c+40, a6, a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	f = a8
	goto b
x:
	aO = *I(p.Add(a, v(u(q))+1024))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 1096, 4)))
	if aP != 2 {
		goto y
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 648, 4))) = T
	aQ = *I(p.Add(a, v(u(e))+632))
	aR = *I(p.Add(a, v(u(e))+636))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 652, 4))) = T + aQ + aR
y:
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4))) = A
	*I(p.Add(a, v(u(e))+44)) = A
	*I(p.Add(a, v(u(e))+52)) = A
	*I(p.Add(a, v(u(e))+56)) = 14814388
	*I(p.Add(a, v(u(e))+48)) = e + 52
	*I(p.Add(a, v(u(e))+60)) = e + 56
	Fn52153(m, e+4)
	a = m.M
	am = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+636)), 0, 8))) = am
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 628, 8))) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 644, 4))) = 1
	aS = *I(p.Add(a, v(u(l1))+4))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 1024, 4)))
	U = aT
	goto t
s:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 220, 4)))
	if aN != 4119 {
		S = z + 236
		goto r
	}
	goto x
u:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if a0 != 0 {
		goto k
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1041, 1))))
	if a1&1 != 0 {
		goto k
	}
	X = *I(p.Add(a, v(u(n))+20))
	if X == 0 {
		goto j
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 20, 4)))
	if a2 == 0 {
		goto j
	}
k:
	a3 = *I(p.Add(a, v(u(q))+12))
	Y = *I(p.Add(a, v(u(l0))+60))
	a4 = *I(p.Add(a, v(u(l0))+64))
	Z = a4 - Y
	aa = Fn52155(m, a3, Y, Z)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if aa == 0 {
		f = k
		goto b
	}
	ac = Z
	ad = aa
	goto i
q:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn21378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, Q, c, t, d, w, R, n, T, x, y, U, V, W, z, X i
	var Y, Z, aa, ab, ac, ad, ae, A, e, f, g, af, ag, ah, o, ai i
	var aj, C, D, ak, al, am, an, ao, ap, aq, E, h, ar, as, at, au i
	var av, aw, ax, q, ay, r, az, F, aA, s, aB, G, aC, aD, k, aE i
	var K, aF, L, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS i
	var aT, aU, aV, N, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 i
	var a8, a9, ba, bb, bc, bd, O, be i
	var P, bf, bg, bh, bi, bj, bk, bl, bm j
	_, _, _, _, _ = U, ac, ap, aE, aG
	l = 0
	Q = m.G0
	c = Q - 336
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 4))) = l
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 320, 8))) = P
	t = c + 312
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = l
	*J(p.Add(a, v(u(c))+304)) = P
	d = l
h:
	if u(d) < u(l1) {
		goto i
	}
	w = Fn21385(m, l4, c+320)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = i(*S(p.Add(a, v(u(c))+315)))
	if w != 0 {
		z = n
		goto j
	}
	T = *I(p.Add(a, v(u(c))+308))
	if n < 0 {
		goto k
	}
	x = n
l:
	if x != 0 {
		goto m
	}
	y = c + 320
n:
	U = Fn9696(m, l5, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = i(*B(p.Add(a, v(u(c))+315)))
	z = W
j:
	if -1 < base.I32_extend8_s(z) {
		goto o
	}
	X = *I(p.Add(a, v(u(c))+304))
	Y = *I(p.Add(a, v(u(c))+312))
	Fn9018(m, X, Y&2147483647)
	a = m.M
o:
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 331, 1))))
	if -1 < Z {
		goto p
	}
	aa = *I(p.Add(a, v(u(c))+320))
	ab = *I(p.Add(a, v(u(c))+328))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
p:
	m.G0 = c + 336
	return w
q:
	a4 = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < a4 {
		goto r
	}
	a5 = *I(p.Add(a, v(u(c))+32))
	a6 = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, a5, a6&2147483647)
	a = m.M
r:
	a7 = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < a7 {
		goto s
	}
	a8 = *I(p.Add(a, v(u(c))+16))
	a9 = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, a8, a9&2147483647)
	a = m.M
s:
	ba = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < ba {
		goto t
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bc = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, bb, bc&2147483647)
	a = m.M
t:
	bd = i(*B(p.Add(a, v(u(c))+64)))
	if bd != 1 {
		goto u
	}
	O = 0
	*I(p.Add(a, v(u(c))+60)) = O
	*B(p.Add(a, v(u(c))+64)) = b(O)
	be = *I(p.Add(a, v(u(c))+48))
	Fn9058(m, be)
	a = m.M
u:
	d = d + 1
	goto h
a:
	aX = i(m.ExcTag)
	bm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 315, 1))))
	if -1 < aY {
		goto v
	}
	aZ = *I(p.Add(a, v(u(c))+304))
	a0 = *I(p.Add(a, v(u(c))+312))
	Fn9018(m, aZ, a0&2147483647)
	a = m.M
v:
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 331, 1))))
	if -1 < a1 {
		goto w
	}
	a2 = *I(p.Add(a, v(u(c))+320))
	a3 = *I(p.Add(a, v(u(c))+328))
	Fn9018(m, a2, a3&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(bm)
		m.ExcPending = 1
	}
	return 0
i:
	if u(l1) < 4 {
		goto c
	}
	if d != 2 {
		goto c
	}
	*I(p.Add(a, u(c))) = l1 + -2
	ac = Fn9423(m, c+48, 256, 1430734, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(c))+324))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 331, 1))))
	if A < 0 {
		goto x
	}
	e = A
y:
	f = Fn9478(m, c+48)
	a = m.M
	g = Fn14961(m, c+32, e+f, c+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ah = i(*S(p.Add(a, v(u(c))+43)))
	if ah < 0 {
		goto z
	}
	o = g
A:
	if e == 0 {
		goto d
	}
	if e == 0 {
		goto d
	}
	ai = *I(p.Add(a, v(u(c))+320))
	aj = i(*S(p.Add(a, v(u(c))+331)))
	if aj < 0 {
		goto B
	}
	C = c + 320
C:
	base.MemoryCopy(m, o, C, e)
d:
	D = o + e
	if f == 0 {
		goto e
	}
	if f == 0 {
		goto e
	}
	base.MemoryCopy(m, D, c+48, f)
e:
	ak = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(D+f)), 0, 1))) = b(ak)
	al = i(*S(p.Add(a, v(u(c))+315)))
	if -1 < al {
		goto D
	}
	am = *I(p.Add(a, v(u(c))+304))
	an = *I(p.Add(a, v(u(c))+312))
	Fn9018(m, am, an&2147483647)
	a = m.M
D:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	*I(p.Add(a, u(t))) = ao
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, v(u(c))+304)) = bf
E:
	ap = Fn7953(m, c+320, 1530029, 4)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
F:
	E = 0
	*B(p.Add(a, v(u(c))+64)) = b(E)
	*I(p.Add(a, v(u(c))+60)) = E
	*I(p.Add(a, v(u(c))+56)) = 15060140
	*J(p.Add(a, v(u(c))+48)) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0+d<<2)), 0, 4)))
	if l3 == 0 {
		goto G
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	at = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 2))))
	Fn22561(m, c+48, l2, ar, as, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
H:
	aw = *I(p.Add(a, v(u(c))+48))
	ax = *I(p.Add(a, v(u(c))+52))
	q = Fn9782(m, c+4, aw, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	r = Fn7949(m, q, 0, 1476967, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto f
	}
	F = r + 8
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = aA
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(c))+16)) = bg
	*J(p.Add(a, u(r))) = 0
	*I(p.Add(a, u(F))) = 0
	s = Fn7953(m, c+16, 1475708, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto g
	}
	G = s + 8
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = aC
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, v(u(c))+32)) = bh
	*J(p.Add(a, u(s))) = 0
	*I(p.Add(a, u(G))) = 0
	aD = *I(p.Add(a, v(u(c))+32))
	k = i(*S(p.Add(a, v(u(c))+43)))
	aE = base.B2i32(k < 0)
	if k < 0 {
		goto I
	}
	K = c + 32
J:
	aF = *I(p.Add(a, v(u(c))+36))
	if k < 0 {
		goto K
	}
	L = k
L:
	aG = Fn7953(m, c+320, K, L)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto M
	}
	goto q
k:
	x = T
	goto l
m:
	y = c + 304
	goto n
c:
	if d == 0 {
		goto F
	}
	goto E
x:
	e = ae
	goto y
z:
	o = ag
	goto A
B:
	C = ai
	goto C
b:
	aU = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))))
	if aV != 1 {
		goto N
	}
	N = 0
	*I(p.Add(a, v(u(c))+60)) = N
	*B(p.Add(a, v(u(c))+64)) = b(N)
	aW = *I(p.Add(a, v(u(c))+48))
	Fn9058(m, aW)
	a = m.M
N:
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto a
G:
	Fn22564(m, h, l2, c+48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	goto H
f:
	aQ = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < aR {
		goto O
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aT = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, aS, aT&2147483647)
	a = m.M
O:
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
	goto b
g:
	aM = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < aN {
		goto P
	}
	aO = *I(p.Add(a, v(u(c))+16))
	aP = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, aO, aP&2147483647)
	a = m.M
P:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	goto f
M:
	aI = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < aJ {
		goto Q
	}
	aK = *I(p.Add(a, v(u(c))+32))
	aL = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
Q:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto g
I:
	K = aD
	goto J
K:
	L = aF
	goto L
}
func Fn23099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, U, V, c, W, X, d, Y, Z, e, aa, ab, ac, ad, ae i
	var af, ag, ah, ai, aj, f, ak, al, g, am, an, ao, ap, aq, ar, as i
	var at, au, av, aw, ax, ay, az, aA, aB, aC, r, aD, aE, aF, aG, aH i
	var aI, s, aJ, aK, aL, t, aM, aN, w, aO, aP, k, aQ, aR, aS, x i
	var aT, aU, y, aV, aW, z, aX, A, aY, B, aZ, a0, a1, a2, a3, a4 i
	var a5, C, a6, a7, l, a8, a9, ba, D, bb, bc, n, bd, be, bf, E i
	var bg, bh, o, bi, bj, bk, F, bl, bm, bn, G, bo, bp, bq, H, K i
	var L, N, O, P, Q, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB i
	var q, bC, bD, bE, bF, h, bG, bH, R i
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR j
	_, _ = bA, bG
	T = m.G0
	b = T - 112
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	U = Fn23097(m, l0, l1, l2, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if U != 0 {
		R = 8
		goto j
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = c
	base.MemoryFill(m, b+68, i(0), i(40))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = W
	*I(p.Add(a, v(u(c))+184)) = b + 64
	*I(p.Add(a, v(u(b))+60)) = 0
	if l1 != 1 {
		goto k
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = Fn11138(m, b+20, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	e = Fn11138(m, b+48, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto e
	}
	ab = Fn47050(m, c, d, e, b+60)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto l
	}
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < az {
		goto m
	}
	aA = *I(p.Add(a, u(e)))
	Fn9058(m, aA)
	a = m.M
m:
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aB {
		goto n
	}
	aC = *I(p.Add(a, u(d)))
	Fn9058(m, aC)
	a = m.M
n:
	if ab == 0 {
		goto f
	}
o:
	h = 8
d:
	bG = Fn46843(m, b+64)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	R = h
j:
	m.G0 = b + 112
	return R
c:
	return 0
g:
	bC = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < bC {
		goto p
	}
	bD = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, bD)
	a = m.M
p:
	bE = i(*S(p.Add(a, v(u(b))+59)))
	if -1 < bE {
		h = q
		goto d
	}
	bF = *I(p.Add(a, v(u(b))+48))
	Fn9058(m, bF)
	a = m.M
	h = q
	goto d
b:
	bz = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bA = Fn46843(m, b+64)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto c
	}
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto c
f:
	r = *I(p.Add(a, v(u(b))+60))
	if r != 0 {
		goto q
	}
	h = 2
	goto d
k:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = Fn11138(m, b+20, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	g = Fn11138(m, b+48, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto h
	}
	an = Fn47051(m, c, f, g, b+60)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto r
	}
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < av {
		goto s
	}
	aw = *I(p.Add(a, u(g)))
	Fn9058(m, aw)
	a = m.M
s:
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ax {
		goto t
	}
	ay = *I(p.Add(a, u(f)))
	Fn9058(m, ay)
	a = m.M
t:
	if an != 0 {
		goto o
	}
	goto f
e:
	ag = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ah {
		goto u
	}
	ai = *I(p.Add(a, u(d)))
	Fn9058(m, ai)
	a = m.M
u:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto b
l:
	ad = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ae {
		goto v
	}
	af = *I(p.Add(a, u(e)))
	Fn9058(m, af)
	a = m.M
v:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto e
h:
	as = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < at {
		goto w
	}
	au = *I(p.Add(a, u(f)))
	Fn9058(m, au)
	a = m.M
w:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
	goto b
r:
	ap = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aq {
		goto x
	}
	ar = *I(p.Add(a, u(g)))
	Fn9058(m, ar)
	a = m.M
x:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto h
q:
	Fn23153(m, r, b+20)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+48)) = 0
	aE = *I(p.Add(a, v(u(b))+60))
	Fn23154(m, l0, aE, b+48)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+8)) = 0
	aG = *I(p.Add(a, v(u(b))+60))
	Fn23157(m, l0, aG, b+8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, v(u(b))+60))
	s = Fn23081(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if s != 0 {
		goto y
	}
	q = 8
	goto g
z:
	q = br
	goto g
i:
	bw = i(m.ExcTag)
	bQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < bx {
		goto A
	}
	by = *I(p.Add(a, v(u(b))+48))
	Fn9058(m, by)
	a = m.M
A:
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(bQ)
		m.ExcPending = 1
	}
	goto b
a:
	bt = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < bu {
		goto B
	}
	bv = *I(p.Add(a, v(u(b))+8))
	Fn9058(m, bv)
	a = m.M
B:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
	goto i
y:
	aK = *I(p.Add(a, v(u(l2))+4))
	aL = *I(p.Add(a, u(l2)))
	t = *I(p.Add(a, v(u(b))+60))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+-48)), 0, 4)))
	w = t + aN
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 20, 4)))
	k = m.T0[aP].(func(*base.Module, i) i)(m, w)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	aS = *I(p.Add(a, u(k)))
	x = *I(p.Add(a, v(u(b))+60))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT+-48)), 0, 4)))
	y = x + aU
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 20, 4)))
	z = m.T0[aW].(func(*base.Module, i) i)(m, y)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	aY = *I(p.Add(a, v(u(z))+4))
	B = *I(p.Add(a, v(u(b))+60))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 120, 4)))
	bM = m.T0[a0].(func(*base.Module, i) j)(m, B)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = i(*S(p.Add(a, v(u(b))+59)))
	a3 = *I(p.Add(a, v(u(b))+48))
	a4 = i(*S(p.Add(a, v(u(b))+19)))
	a5 = *I(p.Add(a, v(u(b))+8))
	C = *I(p.Add(a, v(u(b))+60))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 64, 4)))
	l = m.T0[a7].(func(*base.Module, i) i)(m, C)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	ba = *I(p.Add(a, u(l)))
	D = *I(p.Add(a, v(u(b))+60))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 128, 4)))
	n = m.T0[bc].(func(*base.Module, i) i)(m, D)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	bf = *I(p.Add(a, u(n)))
	E = *I(p.Add(a, v(u(b))+60))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 132, 4)))
	o = m.T0[bh].(func(*base.Module, i) i)(m, E)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	bk = *I(p.Add(a, u(o)))
	F = *I(p.Add(a, v(u(b))+60))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 164, 4)))
	bN = m.T0[bm].(func(*base.Module, i, i) j)(m, F, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(b))+60))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 172, 4)))
	bO = m.T0[bp].(func(*base.Module, i, i) j)(m, G, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if aR < 0 {
		goto C
	}
	H = k
D:
	if A < 0 {
		goto E
	}
	K = A
F:
	if a4 < 0 {
		goto G
	}
	L = b + 8
H:
	if a2 < 0 {
		goto I
	}
	N = b + 48
J:
	if a9 < 0 {
		goto K
	}
	O = l
L:
	if be < 0 {
		goto M
	}
	P = n
N:
	if bj < 0 {
		goto O
	}
	Q = o
P:
	br = Fn23085(m, l0, l1, aL, aK, H, K, l3, bM, L, N, O, b+20, P, Q, bN, bO, s)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto z
C:
	H = aS
	goto D
E:
	K = aY
	goto F
G:
	L = a5
	goto H
I:
	N = a3
	goto J
K:
	O = ba
	goto L
M:
	P = bf
	goto N
O:
	Q = bk
	goto P
}
func Fn26641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, c, C, D, n, E, F, G, e, H, K, L, o, N, O, f i
	var P, Q, R, T, U, V, W, X, Y, Z, aa, q, r, ab, ac, ad i
	var s, ae, af, ag, ah, ai, aj, t, w, d, x, ak, al, am, an, ao i
	var ap, aq, g, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD i
	var aE, aF, h, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS i
	var aT, k, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 i
	var l, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm i
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC i
	var bD, bE, bF, bG, y, z, bH, bI, bJ i
	var bK, bL, bM, bN, bO j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = H, Q, T, W, Z, ac, ae, ah, al, as, aA, aH, aO, aV, a2, a9
	_, _, _, _, _, _, _ = bi, bm, br, bw, by, bF, bI
	A = m.G0
	c = A - 32
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn26637(m, C, l1, l2, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = 1
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 1))))
	if E != 0 {
		e = n
		goto d
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 117, 1))))
	if F != 0 {
		e = n
		goto d
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 118, 1))))
	if G != 1 {
		goto e
	}
	e = 0
d:
	H = Fn28764(m, l3, 997320, 11)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 118, 1))))
	if L != 0 {
		goto h
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if o != 1 {
		f = o
		goto i
	}
h:
	Fn26630(m, l0, l1, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = O
i:
	P = i(*B(p.Add(a, v(u(l1))+116)))
	if P != 1 {
		goto f
	}
	if f != 0 {
		goto f
	}
	Q = Fn28764(m, l3, 1529429, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = Fn28764(m, l3, 1017055, 8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = i(*B(p.Add(a, v(u(l1))+24)))
	if V != 1 {
		goto b
	}
	W = Fn28764(m, l3, 1016980, 17)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	ag = i(*B(p.Add(a, v(u(l1))+25)))
	if ag != 1 {
		goto e
	}
	ah = Fn28764(m, l3, 954829, 24)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 4)))
	if aj == 0 {
		goto g
	}
	t = *I(p.Add(a, v(u(l1))+128))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if w == 0 {
		goto g
	}
	d = w
	x = t
j:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 53, 1))))
	if ak != 1 {
		goto k
	}
	al = Fn28764(m, l3, 1555618, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(d))+40))
	Fn7985(m, c+12, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if aq < 0 {
		goto l
	}
	g = c + 12
m:
	ar = Fn9478(m, g)
	a = m.M
	as = Fn28764(m, l3, g, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto n
	}
	bC = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < bC {
		goto o
	}
	bD = *I(p.Add(a, v(u(c))+12))
	bE = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, bD, bE&2147483647)
	a = m.M
o:
	bF = Fn28764(m, l3, 825891, 18)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if z != 0 {
		d = z
		x = y
		goto j
	}
g:
	bH = i(*B(p.Add(a, v(u(l1))+26)))
	if bH != 1 {
		goto p
	}
	bI = Fn28764(m, l3, 954885, 21)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
p:
	m.G0 = c + 32
	return
a:
	return
f:
	Y = *I(p.Add(a, v(u(l1))+84))
	if Y == 0 {
		goto q
	}
	Z = Fn28764(m, l3, 1529939, 4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(q)
	*I(p.Add(a, v(u(c))+24)) = q
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = r
	bK = *J(p.Add(a, v(u(l1))+80))
	*J(p.Add(a, v(u(c))+12)) = bK
	ab = *I(p.Add(a, v(u(l0))+4))
	ac = Fn44023(m, ab, r, c+12, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
q:
	s = 1
	if e^s|base.B2i32(f != s) != 0 {
		goto b
	}
	ae = Fn28764(m, l3, 1494519, 6)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
k:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 55, 1))))
	if ay != 0 {
		goto r
	}
	az = i(*B(p.Add(a, v(u(d))+50)))
	if az != 1 {
		goto s
	}
r:
	aA = Fn28764(m, l3, 1529276, 8)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, v(u(d))+40))
	Fn7985(m, c+12, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if aF < 0 {
		goto t
	}
	h = c + 12
u:
	aG = Fn9478(m, h)
	a = m.M
	aH = Fn28764(m, l3, h, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto v
	}
	bt = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < bt {
		goto w
	}
	bu = *I(p.Add(a, v(u(c))+12))
	bv = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, bu, bv&2147483647)
	a = m.M
w:
	bw = Fn28764(m, l3, 811963, 7)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = Fn28764(m, l3, 997320, 11)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
x:
	Fn26631(m, l0, d, l3)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn26632(m, l0, d, l3)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto c
l:
	g = ap
	goto m
n:
	au = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < av {
		goto y
	}
	aw = *I(p.Add(a, v(u(c))+12))
	ax = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
	goto a
s:
	aN = i(*B(p.Add(a, v(u(d))+51)))
	if aN != 1 {
		goto z
	}
	aO = Fn28764(m, l3, 1531625, 6)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, v(u(d))+40))
	Fn7985(m, c+12, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if aT < 0 {
		goto A
	}
	k = c + 12
B:
	aU = Fn9478(m, k)
	a = m.M
	aV = Fn28764(m, l3, k, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto C
	}
	bo = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < bo {
		goto D
	}
	bp = *I(p.Add(a, v(u(c))+12))
	bq = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, bp, bq&2147483647)
	a = m.M
D:
	br = Fn28764(m, l3, 811963, 7)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto c
t:
	h = aE
	goto u
v:
	aJ = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < aK {
		goto E
	}
	aL = *I(p.Add(a, v(u(c))+12))
	aM = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aL, aM&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(bM)
		m.ExcPending = 1
	}
	goto a
z:
	a1 = i(*B(p.Add(a, v(u(d))+49)))
	if a1 != 1 {
		goto c
	}
	a2 = Fn28764(m, l3, 1535572, 5)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *I(p.Add(a, v(u(d))+40))
	Fn7985(m, c+12, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if a7 < 0 {
		goto F
	}
	l = c + 12
G:
	a8 = Fn9478(m, l)
	a = m.M
	a9 = Fn28764(m, l3, l, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto H
	}
	bf = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < bf {
		goto I
	}
	bg = *I(p.Add(a, v(u(c))+12))
	bh = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, bg, bh&2147483647)
	a = m.M
I:
	bi = Fn28764(m, l3, 811963, 7)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = i(*B(p.Add(a, v(u(d))+44)))
	if bk != 0 {
		goto J
	}
	bl = i(*B(p.Add(a, v(u(d))+46)))
	if bl != 1 {
		goto c
	}
J:
	bm = Fn28764(m, l3, 997320, 11)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto x
A:
	k = aS
	goto B
C:
	aX = i(m.ExcTag)
	bN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < aY {
		goto K
	}
	aZ = *I(p.Add(a, v(u(c))+12))
	a0 = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aZ, a0&2147483647)
	a = m.M
K:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(bN)
		m.ExcPending = 1
	}
	goto a
F:
	l = a6
	goto G
H:
	bb = i(m.ExcTag)
	bO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < bc {
		goto L
	}
	bd = *I(p.Add(a, v(u(c))+12))
	be = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, bd, be&2147483647)
	a = m.M
L:
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(bO)
		m.ExcPending = 1
	}
	goto a
}
func Fn26801(m *base.Module, l0 int32, l1 int32) int32 {
	var ar u
	a := m.M
	var as, c, P, at, au, av, h, aw, Q, D, ax, ay, az, aA, aB, E i
	var aC, R, aD, aE, aF, aG, aH, aI, aJ, F, aK, aL, T, aM, aN, aO i
	var t, aP, V, aQ, W, aR, aS, aT, aU, X, aV, aW, Y, aX, aY, Z i
	var aZ, aa, a0, ab, a1, a2, a3, k, a4, a5, l, a6, e, a7, a8, a9 i
	var ba, bb, w, x, d, y, bc, n, ac, ad, bd, o, ae, z, be, G i
	var q, bf, H, bg, A, bh, r, af, bi, C, bj, K, ag, bk, ah, bl i
	var bm, bn, bo, bp, bq, br, ai, bs, aj, bt, bu, bv, f, ak, s, bw i
	var al, L, am, N, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, an i
	var bI, bJ, bK, g, bL, ao, bM, bN, O i
	var ap, aq, bO, bP, bQ, bR j
	_, _, _, _, _, _ = av, aI, by, bz, bB, bI
	as = m.G0
	c = as - 48
	m.G0 = c
	P = 1
	at = Fn26796(m, l0, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at != 0 {
		O = P
		goto d
	}
	av = Fn9563(m, 17906760, 0)
	a = m.M
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1440, 8)))
	*J(p.Add(a, v(u(l1))+1440)) = ap & -262145
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Q = aw + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 344, 4))) = Q
	*I(p.Add(a, v(u(h))+340)) = Q
	aq = ap & 262144
	D = *I(p.Add(a, v(u(h))+4))
	if D == 0 {
		E = h
		goto e
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1706, 1))))
	if ax&1 == 0 {
		E = h
		goto e
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 152, 4)))
	m.T0[az].(func(*base.Module, i))(m, D)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, v(u(l0))+16))
	E = aB
e:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 48, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 24, 4)))
	aI = m.T0[aH].(func(*base.Module, i, i, i, i) i)(m, R, aD, aE, aF)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+16))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 56, 4)))
	T = 0
	aM = *I(p.Add(a, v(u(F))+48))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	t = Fn14721(m, aK, aL, T, aO, -1, T)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if t == 0 {
		goto q
	}
	if t == 120 {
		goto f
	}
	if t == 137 {
		goto f
	}
	V = 0
	aQ = *I(p.Add(a, v(u(l0))+16))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 48, 4)))
	m.T0[aS].(func(*base.Module, i, i, i))(m, W, t, V)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	f = V
c:
	if aq == 0 {
		goto r
	}
	bR = *J(p.Add(a, v(u(l1))+1440))
	*J(p.Add(a, v(u(l1))+1440)) = bR | 262144
r:
	ak = 17906760
s:
	ar++
	if ar&16383 == 0 {
		base.SpinRelax()
	}
	s = *I(p.Add(a, base.MemoryEA(m, 17906760, 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, 17906760, 4, 4)))
	al = 0
	L = s & 2147483647
	if L == 1 {
		goto t
	}
	am = s + -1
u:
	if L == 2147483647 {
		goto v
	}
	N = am
w:
	bx = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ak, i(0), 4))), base.Ui32(s), base.Ui32(N)))
	if s != bx {
		goto s
	}
	if N != 0 {
		goto g
	}
	if bw != 0 {
		goto x
	}
	if -1 < s {
		goto g
	}
x:
	by = Fn9368(m, ak, L)
	a = m.M
g:
	if f != 0 {
		goto y
	}
	bz = Fn28317(m, l1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
h:
	Fn24008(m, l1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	bE = *I(p.Add(a, v(u(l0))+20))
	bF = *I(p.Add(a, v(u(l0))+24))
	bG = Fn26800(m, l1, bE, bF)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	if bG == 0 {
		goto z
	}
	an = 0
	bI = Fn24115(m, l1, 1105, an, 1, 382397, an)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
z:
	if f == 0 {
		O = P
		goto d
	}
	bK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if bK != 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6056, 8))) = 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4)))
	if u(bL+-3) < 2 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 616, 8))) = 0
	*J(p.Add(a, v(u(g))+608)) = 1
	ao = 0
	*I(p.Add(a, v(u(g))+588)) = ao
	*B(p.Add(a, v(u(g))+76)) = b(ao)
	*I(p.Add(a, v(u(g))+72)) = 1
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 628, 4)))
	*I(p.Add(a, v(u(g))+624)) = bM
i:
	bN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	O = base.B2i32(bN != 0)
d:
	m.G0 = c + 48
	return O
b:
	return 0
a:
	bv = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if aq == 0 {
		goto A
	}
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1440, 8)))
	*J(p.Add(a, v(u(l1))+1440)) = bQ | 262144
A:
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
	goto b
q:
	Y = *I(p.Add(a, v(u(l0))+16))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 56, 4)))
	Z = Fn14822(m, aX, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if Z == 0 {
		goto B
	}
	aa = 0
	a0 = *I(p.Add(a, v(u(l0))+16))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 48, 4)))
	m.T0[a2].(func(*base.Module, i, i, i))(m, ab, Z, aa)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	f = aa
	goto c
f:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if aU != 0 {
		f = 1
		goto c
	}
	X = 0
	aV = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = aV
	Fn52178(m, 1477, X, c+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	f = X
	goto c
B:
	k = *I(p.Add(a, base.MemoryEA(m, 0, 17906796, 4)))
	a4 = *I(p.Add(a, v(u(l0))+20))
	a5 = *I(p.Add(a, v(u(l0))+24))
	l = Fn9782(m, c+24, a4, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	e = Fn26798(m, k, l)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto C
	}
	if e == 0 {
		goto D
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	x = *I(p.Add(a, u(e)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	y = base.I32_popcnt(d)
	if 1 < u(y) {
		goto E
	}
	n = (d + -1) & w
j:
	ac = *I(p.Add(a, u(k)))
	ad = ac + n<<2
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	o = bd
F:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if ae != e {
		o = ae
		goto F
	}
	if o == k+12 {
		goto G
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if 1 < u(y) {
		goto H
	}
	G = z & (d + -1)
k:
	if G == n {
		A = x
		goto I
	}
G:
	if x == 0 {
		goto J
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if 1 < u(y) {
		goto K
	}
	H = q & (d + -1)
l:
	if H == n {
		r = q
		af = x
		goto m
	}
J:
	*I(p.Add(a, u(ad))) = 0
	bg = *I(p.Add(a, u(e)))
	A = bg
I:
	if A != 0 {
		goto L
	}
	K = 0
n:
	*I(p.Add(a, u(o))) = K
	ag = 0
	*I(p.Add(a, u(e))) = ag
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	*I(p.Add(a, v(u(k))+20)) = bk + -1
	ah = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(ah)
	*I(p.Add(a, v(u(c))+36)) = ag
	*I(p.Add(a, v(u(c))+40)) = k + 16
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+40)), 4, 1))))
	if bl != ah {
		goto o
	}
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 19, 1))))
	if -1 < bm {
		goto o
	}
	bn = *I(p.Add(a, v(u(e))+8))
	bo = *I(p.Add(a, v(u(e))+16))
	Fn9018(m, bn, bo&2147483647)
	a = m.M
o:
	Fn9058(m, e)
	a = m.M
D:
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bp {
		goto M
	}
	bq = *I(p.Add(a, u(l)))
	br = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, bq, br&2147483647)
	a = m.M
M:
	ai = 1
	if e != 0 {
		f = ai
		goto c
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if bs&1 != 0 {
		f = ai
		goto c
	}
	aj = 0
	bt = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = bt
	Fn52178(m, 1477, aj, c)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	f = aj
	goto c
C:
	a8 = i(m.ExcTag)
	bO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < a9 {
		goto N
	}
	ba = *I(p.Add(a, u(l)))
	bb = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, ba, bb&2147483647)
	a = m.M
N:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bO)
		m.ExcPending = 1
	}
	goto a
E:
	if u(w) < u(d) {
		n = w
		goto j
	}
	bc = base.I32_rem_u_s(w, d)
	n = bc
	goto j
m:
	if 1 < u(y) {
		goto O
	}
	C = r & (d + -1)
p:
	if C == n {
		K = af
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac+C<<2)), 0, 4))) = o
	bj = *I(p.Add(a, u(e)))
	K = bj
	goto n
H:
	if u(z) < u(d) {
		G = z
		goto k
	}
	be = base.I32_rem_u_s(z, d)
	G = be
	goto k
K:
	if u(q) < u(d) {
		H = q
		goto l
	}
	bf = base.I32_rem_u_s(q, d)
	H = bf
	goto l
L:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	r = bh
	af = A
	goto m
O:
	if u(r) < u(d) {
		C = r
		goto p
	}
	bi = base.I32_rem_u_s(r, d)
	C = bi
	goto p
t:
	am = al
	goto u
v:
	N = al
	goto w
y:
	bB = Fn28316(m, l1, 0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	goto h
	goto h
}
func Fn27009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, c, al, F, am, an, ao, ap, A, aq, ar, as, G, at, C, au i
	var av, aw, ax, ay, h, H, az, aA, K, L, aB, N, f, O, d, q i
	var aC, aD, P, Q, aE, R, aF, aG, r, aH, aI, aJ, aK, S, T, U i
	var V, aL, aM, aN, s, aO, aP, aQ, aR, W, D, aS, X, E, aT, aU i
	var Y, l, aV, aW, Z, t, aX, aY, aZ, a0, a1, a2, aa, n, a3, a4 i
	var ab, w, a5, a6, a7, a8, a9, ac, ba, bb, ad, ae, bc, af, bd, be i
	var bf, bg, x, bh, bi, g, bj, bk, bl, bm, bn, bo, bp, ag, bq, br i
	var bs, bt, bu, y, bv, e, bw, ah, bx, z, by, o i
	var ai, bz, bA, aj j
	_, _, _ = aZ, a7, bs
	ak = m.G0
	c = ak - 128
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = 9975884
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = 0
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 204, 4)))
	if F&-2 != 2 {
		goto q
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(F<<2)), 14841520, 4)))
	*I(p.Add(a, u(c))) = am
	Fn52178(m, 1399, 0, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	o = 1
e:
	m.G0 = c + 128
	return o
q:
	ao = Fn43760(m, l0, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto c
	}
	if l1 == 0 {
		goto k
	}
	A = l1
r:
	aq = Fn16048(m, 17823484, A, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto s
	}
	*I(p.Add(a, v(u(c))+16)) = 835893
	Fn52178(m, 1580, 0, c+16)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		goto c
	}
a:
	return 0
k:
	if l3 != 0 {
		W = 0
		goto l
	}
	at = *I(p.Add(a, v(u(l0))+64))
	if at == 0 {
		goto t
	}
	if l1 == 0 {
		goto m
	}
	d = l1
	q = 0
n:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 172, 4)))
	if aC != 0 {
		goto d
	}
	aD = *I(p.Add(a, v(u(d))+156))
	if aD != 0 {
		goto d
	}
	P = *I(p.Add(a, v(u(d))+100))
	if P == 0 {
		goto d
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if Q == 0 {
		goto d
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 332, 4)))
	if aE == 0 {
		goto d
	}
	R = *I(p.Add(a, u(d)))
	if R == 0 {
		goto u
	}
	d = R
	goto n
s:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if G != 0 {
		A = G
		goto r
	}
	goto k
l:
	*I(p.Add(a, v(u(c))+116)) = 0
	*J(p.Add(a, v(u(c))+108)) = 0
	D = *I(p.Add(a, v(u(l0))+1028))
	*I(p.Add(a, v(u(c))+60)) = D
	base.MemoryFill(m, c+64, i(0), i(40))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 184, 4)))
	*I(p.Add(a, v(u(c))+104)) = aS
	*I(p.Add(a, v(u(D))+184)) = c + 60
	*I(p.Add(a, v(u(c))+48)) = c + 52
	ai = 0
	*J(p.Add(a, v(u(c))+52)) = ai
	*I(p.Add(a, v(u(c))+36)) = c + 40
	*J(p.Add(a, v(u(c))+40)) = ai
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6944, 4)))
	if X == 0 {
		goto v
	}
	*I(p.Add(a, v(u(c))+124)) = X
v:
	*I(p.Add(a, v(u(l0))+v(k[7]))) = c + 120
	E = Fn27011(m, l0, l1, l2, l3, 0, c+35, c+48, c+36, c+108)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto w
	}
	a1 = *I(p.Add(a, v(u(l0))+v(k[7])))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4)))
	*I(p.Add(a, v(u(l0))+v(k[7]))) = a2
	aa = c + 36
	n = *I(p.Add(a, v(u(c))+40))
	if n == 0 {
		goto x
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn25118(m, aa, a3)
	a = m.M
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Fn25118(m, aa, a4)
	a = m.M
	Fn25124(m, n+16)
	a = m.M
	Fn9018(m, n, 48)
	a = m.M
x:
	ab = c + 48
	w = *I(p.Add(a, v(u(c))+52))
	if w == 0 {
		goto y
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Fn25119(m, ab, a5)
	a = m.M
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	Fn25119(m, ab, a6)
	a = m.M
	Fn9018(m, w, 20)
	a = m.M
y:
	a7 = Fn46843(m, c+60)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	if l3 != 0 {
		g = E
		goto i
	}
	a9 = *I(p.Add(a, v(u(l0))+64))
	if a9 == 0 {
		g = E
		goto i
	}
	ac = l0 + 6388
	ba = Fn23836(m, ac, l0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	ad = E | ba
	ae = *I(p.Add(a, v(u(l0))+56))
	if ae == 0 {
		goto j
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	if bc != 0 {
		goto j
	}
	if W == 0 {
		goto j
	}
	af = 0
	Fn15023(m, l0+776, af, af)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	Fn23834(m, ac, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	g = ad
i:
	if g != 0 {
		goto o
	}
	bj = *I(p.Add(a, v(u(l0))+1024))
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(bj)), 1026, 1))))
	if bk != 1 {
		goto f
	}
	bl = i(*B(p.Add(a, v(u(l0))+1442)))
	if bl&24 == 0 {
		goto z
	}
	bm = *I(p.Add(a, v(u(l0))+v(k[8])))
	*I(p.Add(a, v(u(l0))+v(k[8]))) = bm | 1
z:
	bn = *I(p.Add(a, v(u(l0))+1640))
	if bn != 1 {
		goto f
	}
	bo = i(*B(p.Add(a, v(u(l0))+v(k[9]))))
	if bo&2 == 0 {
		goto f
	}
	bp = i(*B(p.Add(a, v(u(l0))+v(k[10]))))
	if bp != 1 {
		goto f
	}
	ag = 1
	bq = *I(p.Add(a, v(u(l0))+1032))
	br = *I(p.Add(a, v(u(l0))+1036))
	bs = Fn26993(m, l0, ag, bq, br, ag)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
f:
	*J(p.Add(a, v(u(l0))+v(k[11]))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if u(bw+-3) < 2 {
		goto o
	}
	aj = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 608, 8))) = aj
	ah = 0
	*I(p.Add(a, v(u(e))+588)) = ah
	*B(p.Add(a, v(u(e))+76)) = b(ah)
	*I(p.Add(a, v(u(e))+72)) = 1
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 628, 4)))
	*I(p.Add(a, v(u(e))+624)) = bx
	*J(p.Add(a, base.MemoryEA(m, v(u(e+616)), 0, 8))) = aj
o:
	z = *I(p.Add(a, v(u(c))+108))
	if z == 0 {
		o = g
		goto e
	}
	*I(p.Add(a, v(u(c))+112)) = z
	by = *I(p.Add(a, v(u(c))+116))
	Fn9018(m, z, by-z)
	a = m.M
	o = g
	goto e
g:
	aO = Fn26995(m, l0, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto c
	}
	aQ = Fn27010(m, l0, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		o = 1
		goto e
	}
	W = s
	goto l
m:
	s = 0
	goto g
t:
	C = 0
	au = *I(p.Add(a, v(u(l0))+1500))
	av = Fn23949(m, l0, l1, C, au, C, C)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto c
	}
	ax = Fn26994(m, l0, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto c
	}
	if l1 == 0 {
		goto m
	}
	h = l1
	H = 0
A:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 172, 4)))
	if az != 0 {
		f = 1
		goto h
	}
	aA = *I(p.Add(a, v(u(h))+156))
	if aA != 0 {
		f = 1
		goto h
	}
	K = *I(p.Add(a, v(u(h))+100))
	if K == 0 {
		f = 1
		goto h
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if L == 0 {
		f = 1
		goto h
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 332, 4)))
	if aB != 0 {
		goto B
	}
	N = 1
C:
	f = N
h:
	O = *I(p.Add(a, u(h)))
	if O != 0 {
		h = O
		H = f
		goto A
	}
	s = f
	goto g
B:
	N = H
	goto C
p:
	V = 1
	aL = *I(p.Add(a, v(u(l0))+1500))
	aM = Fn23878(m, l0, 0, V, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		o = V
		goto e
	}
	s = U
	goto g
u:
	if q&1 == 0 {
		s = q
		goto g
	}
	U = q
	goto p
d:
	aF = *I(p.Add(a, v(u(d))+12))
	aG = *I(p.Add(a, v(u(d))+16))
	r = Fn23898(m, l0, aF, aG, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+100)) = r
	if r == 0 {
		goto c
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1808, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 644, 4))) = aI
	aJ = Fn23899(m, l0, r, 21)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto c
	}
	S = 1
	T = *I(p.Add(a, u(d)))
	if T != 0 {
		d = T
		q = S
		goto n
	}
	U = S
	goto p
b:
	bu = i(m.ExcTag)
	bA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	if y == 0 {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = y
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	Fn9018(m, y, bv-y)
	a = m.M
D:
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(bA)
		m.ExcPending = 1
	}
	goto a
w:
	aU = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = c + 36
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if l == 0 {
		goto E
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn25118(m, Y, aV)
	a = m.M
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn25118(m, Y, aW)
	a = m.M
	Fn25124(m, l+16)
	a = m.M
	Fn9018(m, l, 48)
	a = m.M
E:
	Z = c + 48
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if t == 0 {
		goto F
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn25119(m, Z, aX)
	a = m.M
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	Fn25119(m, Z, aY)
	a = m.M
	Fn9018(m, t, 20)
	a = m.M
F:
	aZ = Fn46843(m, c+60)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
	goto b
j:
	bf = *I(p.Add(a, v(u(c))+112))
	bg = *I(p.Add(a, v(u(c))+108))
	x = bg
G:
	if x == bf {
		g = ad
		goto i
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn15034(m, l0+776, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	x = x + 4
	goto G
}
func Fn31954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var au, c, av, aw, ax, ay, az, aA, L, aB, t, w, x, aC, aD, N i
	var O, aE, y, z, A, P, Q, aF, aG, g, R, e, C, S, T, U i
	var n, D, aH, aI, aJ, aK, V, W, X, aL, aM, Y, aN, Z, aO, aP i
	var aa, aQ, ab, E, aR, aS, aT, aU, o, aV, aW, aX, aY, ac, aZ, a0 i
	var a1, ad, f, F, ae, af, ag, a2, a3, k, a4, a5, G, ah, ai, a6 i
	var a7, a8, aj, K, a9, ak, ba, al, bb, am, bc, bd, be, bf, bg, bh i
	var bi, bj, q, an, bk, r, bl, bm, bn, bo, l, bp, bq, br, bs, d i
	var bt, ao, bu, bv, bw, bx, by, s, bz, ap, bA, aq, bB, bC, ar, bD i
	var bE, as, bF i
	var at, bG, bH j
	_, _ = bt, bw
	au = m.G0
	c = au - 416
	m.G0 = c
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if av != 1 {
		goto g
	}
	aw = *I(p.Add(a, v(u(l2))+80))
	ax = *I(p.Add(a, v(u(l2))+84))
	if u(aw+1) < u(ax) {
		goto b
	}
g:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 88, 1))))
	if ay != 1 {
		goto h
	}
	az = *I(p.Add(a, v(u(l5))+80))
	aA = *I(p.Add(a, v(u(l5))+84))
	if u(az+1) < u(aA) {
		goto b
	}
h:
	L = *I(p.Add(a, v(u(l2))+16))
	if -1 < L {
		goto i
	}
	t = l1 + 4
j:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4))) = w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	*I(p.Add(a, v(u(c))+408)) = x
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aD = *I(p.Add(a, v(u(l5))+12))
	N = aC + aD*44
	O = *I(p.Add(a, v(u(l5))+16))
	if -1 < O {
		goto k
	}
	y = N + 4
l:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	*I(p.Add(a, v(u(c))+404)) = A
	*I(p.Add(a, v(u(c))+400)) = z
	P = *I(p.Add(a, u(l5)))
	Q = *I(p.Add(a, u(l2)))
	aF = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(c))+396)) = aF
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	*I(p.Add(a, v(u(c))+392)) = aG
	g = 0
	*I(p.Add(a, v(u(c))+388)) = g
	*I(p.Add(a, v(u(c))+384)) = g
	*I(p.Add(a, v(u(c))+380)) = g
	R = c + 408
	e = c + 388
	C = c + 384
	S = c + 380
	T = c + 396
	U = c + 392
	n = 24
	D = l5 + n
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aI = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aH + (g-aI)*n
	aJ = *I(p.Add(a, u(R)))
	aK = *I(p.Add(a, v(u(l2))+76))
	V = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = aJ + (g-aK)*n + V
	W = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = W + V
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = W
m:
	X = *I(p.Add(a, u(e)))
	aL = *I(p.Add(a, u(S)))
	if X == aL {
		goto d
	}
	aM = Fn30875(m, Q, X+-24, l2+n, D, l9)
	a = m.M
	if aM == 0 {
		goto d
	}
	Y = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = Y + -24
	*I(p.Add(a, u(C))) = Y
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Z = 1
	*I(p.Add(a, u(T))) = aN + Z
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, u(U))) = aO + Z
	goto m
b:
	m.G0 = c + 416
	return 1
i:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	t = aB + L*24
	goto j
k:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 28, 4)))
	y = aE + O*24
	goto l
n:
	aa = 1
	*B(p.Add(a, v(u(c))+376)) = b(aa)
	*I(p.Add(a, v(u(c))+372)) = w
	*I(p.Add(a, v(u(c))+368)) = x
	aQ = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+364)) = aQ
	Fn30981(m, c+364, aa)
	a = m.M
	ab = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+388)) = ab
	*I(p.Add(a, v(u(c))+384)) = ab + -24
	E = l2 + 24
	Fn30981(m, c+364, 1)
	a = m.M
o:
	aR = *I(p.Add(a, v(u(c))+384))
	aS = *I(p.Add(a, v(u(c))+380))
	if aR == aS {
		goto b
	}
	aT = *I(p.Add(a, v(u(c))+388))
	aU = Fn30875(m, 0-Q, aT+-24, E, D, l9)
	a = m.M
	if aU != 0 {
		goto b
	}
	o = 0
	*B(p.Add(a, v(u(c))+360)) = b(o)
	aV = 1
	*B(p.Add(a, v(u(c))+356)) = b(aV)
	*I(p.Add(a, v(u(c))+352)) = w
	*I(p.Add(a, v(u(c))+348)) = x
	aW = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+344)) = aW
	aX = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+332)) = aX
	*I(p.Add(a, v(u(c))+328)) = l2
	aY = *I(p.Add(a, v(u(c))+384))
	ac = -24
	*I(p.Add(a, v(u(c))+340)) = aY + ac
	aZ = *I(p.Add(a, v(u(c))+388))
	*I(p.Add(a, v(u(c))+336)) = aZ + ac
	a0 = *I(p.Add(a, v(u(l5))+72))
	*I(p.Add(a, v(u(c))+324)) = a0
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 92, 4)))
	*I(p.Add(a, v(u(c))+320)) = a1
	*I(p.Add(a, v(u(c))+316)) = o
	*I(p.Add(a, v(u(c))+312)) = o
	*I(p.Add(a, v(u(c))+308)) = o
	ad = c + 400
	f = c + 316
	F = c + 312
	ae = c + 308
	af = c + 324
	ag = c + 320
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a3 = *I(p.Add(a, v(u(l5))+72))
	k = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = a2 + a3*k
	a4 = *I(p.Add(a, u(ad)))
	a5 = *I(p.Add(a, v(u(l5))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = a4 + a5*k + k
	G = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = G + k
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = G
	ah = G
p:
	ai = *I(p.Add(a, u(f)))
	a6 = *I(p.Add(a, u(ae)))
	if ai == a6 {
		aj = ah
		goto q
	}
	a7 = Fn30875(m, P, ai, l5+k, E, l9)
	a = m.M
	if a7 != 0 {
		goto r
	}
	a8 = *I(p.Add(a, u(F)))
	aj = a8
q:
	*I(p.Add(a, u(f))) = aj
	al = 1
	*B(p.Add(a, v(u(c))+304)) = b(al)
	*I(p.Add(a, v(u(c))+300)) = A
	*I(p.Add(a, v(u(c))+296)) = z
	bb = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+292)) = bb
	Fn29670(m, c+292, al)
	a = m.M
	am = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+316)) = am
	*I(p.Add(a, v(u(c))+312)) = am + 24
	Fn29670(m, c+292, 1)
	a = m.M
s:
	bc = *I(p.Add(a, v(u(c))+312))
	bd = *I(p.Add(a, v(u(c))+308))
	if bc == bd {
		goto e
	}
	be = *I(p.Add(a, v(u(c))+316))
	bf = Fn30875(m, 0-P, be, D, E, l9)
	a = m.M
	if bf != 0 {
		goto e
	}
	if l0 != l3 {
		goto a
	}
	bg = *I(p.Add(a, v(u(l2))+12))
	bh = *I(p.Add(a, v(u(l5))+12))
	if bg != bh {
		goto a
	}
	bi = *I(p.Add(a, v(u(l2))+16))
	bj = *I(p.Add(a, v(u(l5))+16))
	if bi != bj {
		goto a
	}
	if l6 == 0 {
		goto t
	}
	q = *I(p.Add(a, v(u(c))+324))
	an = *I(p.Add(a, v(u(c))+396))
	if l7 == 0 {
		goto u
	}
	if an < q {
		r = q
		goto f
	}
u:
	if an < q {
		goto a
	}
	s = q
c:
	bz = *I(p.Add(a, v(u(c))+316))
	ap = 24
	*I(p.Add(a, v(u(c))+316)) = bz + ap
	bA = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+312)) = bA + ap
	aq = 1
	*I(p.Add(a, v(u(c))+324)) = s + aq
	Fn29670(m, c+292, aq)
	a = m.M
	bB = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+320)) = bB + 1
	goto s
d:
	aP = *I(p.Add(a, u(C)))
	*I(p.Add(a, u(e))) = aP
	goto n
r:
	K = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = K + 24
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ak = 1
	*I(p.Add(a, u(af))) = a9 + ak
	*I(p.Add(a, u(F))) = K
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = ba + ak
	ah = K
	goto p
e:
	bC = *I(p.Add(a, v(u(c))+388))
	ar = -24
	*I(p.Add(a, v(u(c))+388)) = bC + ar
	bD = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+384)) = bD + ar
	bE = *I(p.Add(a, v(u(c))+396))
	as = 1
	*I(p.Add(a, v(u(c))+396)) = bE + as
	Fn30981(m, c+364, as)
	a = m.M
	bF = *I(p.Add(a, v(u(c))+392))
	*I(p.Add(a, v(u(c))+392)) = bF + 1
	goto o
a:
	l = 0
	*B(p.Add(a, v(u(c))+288)) = b(l)
	*B(p.Add(a, v(u(c))+284)) = b(l)
	*I(p.Add(a, v(u(c))+280)) = A
	*I(p.Add(a, v(u(c))+276)) = z
	bp = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+272)) = bp
	bq = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+268)) = bq
	br = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+264)) = br
	bs = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+260)) = bs
	*I(p.Add(a, v(u(c))+256)) = l5
	d = c + 8
	at = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = at
	*J(p.Add(a, v(u(d))+8)) = at
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 2))) = h(l)
	*I(p.Add(a, v(u(d))+32)) = -1
	*B(p.Add(a, v(u(d))+28)) = b(l)
	*I(p.Add(a, v(u(d))+24)) = l
	*I(p.Add(a, u(d))) = 10841320
	bt = Fn31138(m, c+48)
	a = m.M
	ao = -1
	*I(p.Add(a, v(u(c))+68)) = ao
	*I(p.Add(a, v(u(c))+52)) = l0
	*I(p.Add(a, v(u(c))+172)) = ao
	*I(p.Add(a, v(u(c))+156)) = l3
	bu = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+64)) = bu
	bG = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+56)) = bG
	bv = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+168)) = bv
	bH = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+160)) = bH
	bw = Fn31124(m, c+328, c+256, d, l8, l9, l10)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto v
	}
	by = *I(p.Add(a, v(u(c))+324))
	s = by
	goto c
f:
	bl = *I(p.Add(a, v(u(c))+320))
	bm = *I(p.Add(a, v(u(c))+392))
	if bl == bm+1 {
		s = r
		goto c
	}
	bn = *I(p.Add(a, v(u(c))+396))
	if bn != 0 {
		goto a
	}
	bo = *I(p.Add(a, v(u(l2))+84))
	if bo+-2 <= r {
		s = r
		goto c
	}
	goto a
t:
	if l7 == 0 {
		goto a
	}
	bk = *I(p.Add(a, v(u(c))+324))
	r = bk
	goto f
v:
	return 0
}
func Fn31965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var aw, c, ax, ay, az, aA, aB, aC, aD, aE, O, P, aF, s, t, w i
	var aG, aH, Q, R, aI, x, y, z, S, T, aJ, aK, A, U, e, C i
	var V, W, X, g, D, aL, aM, aN, aO, E, Y, Z, aP, aQ, aR, aa i
	var F, aS, ab, aT, ac, aU, ad, ae, G, aV, aW, aX, aY, n, aZ, a0 i
	var a1, a2, a3, a4, a5, af, f, K, ag, ah, ai, a6, a7, k, a8, a9 i
	var L, aj, ak, ba, bb, bc, al, N, bd, am, be, an, bf, ao, bg, bh i
	var bi, bj, bk, bl, bm, bn, o, ap, bo, q, bp, bq, br, bs, l, bt i
	var bu, bv, bw, d, bx, aq, by, bz, bA, bB, bC, r, bD, ar, bE, as i
	var bF, bG, at, bH, bI, au, bJ i
	var av, bK, bL j
	_, _ = bx, bA
	aw = m.G0
	c = aw - 416
	m.G0 = c
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if ax != 1 {
		goto f
	}
	ay = *I(p.Add(a, v(u(l2))+80))
	az = *I(p.Add(a, v(u(l2))+84))
	if u(ay+1) < u(az) {
		goto b
	}
f:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 88, 1))))
	if aA != 1 {
		goto g
	}
	aB = *I(p.Add(a, v(u(l5))+80))
	aC = *I(p.Add(a, v(u(l5))+84))
	if u(aB+1) < u(aC) {
		goto b
	}
g:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aE = *I(p.Add(a, v(u(l2))+12))
	O = aD + aE*44
	P = *I(p.Add(a, v(u(l2))+16))
	if -1 < P {
		goto h
	}
	s = O + 4
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4))) = w
	*I(p.Add(a, v(u(c))+408)) = t
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aH = *I(p.Add(a, v(u(l5))+12))
	Q = aG + aH*44
	R = *I(p.Add(a, v(u(l5))+16))
	if -1 < R {
		goto j
	}
	x = Q + 4
k:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	*I(p.Add(a, v(u(c))+404)) = z
	*I(p.Add(a, v(u(c))+400)) = y
	S = *I(p.Add(a, u(l5)))
	T = *I(p.Add(a, u(l2)))
	aJ = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(c))+396)) = aJ
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	*I(p.Add(a, v(u(c))+392)) = aK
	A = 0
	*I(p.Add(a, v(u(c))+388)) = A
	*I(p.Add(a, v(u(c))+384)) = A
	*I(p.Add(a, v(u(c))+380)) = A
	U = c + 408
	e = c + 388
	C = c + 384
	V = c + 380
	W = c + 396
	X = c + 392
	g = 24
	D = l5 + g
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aM = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aL + aM*g
	aN = *I(p.Add(a, u(U)))
	aO = *I(p.Add(a, v(u(l2))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = aN + aO*g + g
	E = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = E + g
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = E
	Y = E
l:
	Z = *I(p.Add(a, u(e)))
	aP = *I(p.Add(a, u(V)))
	if Z == aP {
		aa = Y
		goto m
	}
	aQ = Fn30875(m, T, Z, l2+g, D, l9)
	a = m.M
	if aQ != 0 {
		goto n
	}
	aR = *I(p.Add(a, u(C)))
	aa = aR
m:
	*I(p.Add(a, u(e))) = aa
	ac = 1
	*B(p.Add(a, v(u(c))+376)) = b(ac)
	*I(p.Add(a, v(u(c))+372)) = w
	*I(p.Add(a, v(u(c))+368)) = t
	aU = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+364)) = aU
	Fn29670(m, c+364, ac)
	a = m.M
	ad = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+388)) = ad
	ae = 24
	*I(p.Add(a, v(u(c))+384)) = ad + ae
	G = l2 + ae
	Fn29670(m, c+364, 1)
	a = m.M
o:
	aV = *I(p.Add(a, v(u(c))+384))
	aW = *I(p.Add(a, v(u(c))+380))
	if aV == aW {
		goto b
	}
	aX = *I(p.Add(a, v(u(c))+388))
	aY = Fn30875(m, 0-T, aX, G, D, l9)
	a = m.M
	if aY != 0 {
		goto b
	}
	n = 0
	*B(p.Add(a, v(u(c))+360)) = b(n)
	aZ = 1
	*B(p.Add(a, v(u(c))+356)) = b(aZ)
	*I(p.Add(a, v(u(c))+352)) = w
	*I(p.Add(a, v(u(c))+348)) = t
	a0 = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+344)) = a0
	a1 = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+340)) = a1
	a2 = *I(p.Add(a, v(u(c))+388))
	*I(p.Add(a, v(u(c))+336)) = a2
	a3 = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+332)) = a3
	*I(p.Add(a, v(u(c))+328)) = l2
	a4 = *I(p.Add(a, v(u(l5))+72))
	*I(p.Add(a, v(u(c))+324)) = a4
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 92, 4)))
	*I(p.Add(a, v(u(c))+320)) = a5
	*I(p.Add(a, v(u(c))+316)) = n
	*I(p.Add(a, v(u(c))+312)) = n
	*I(p.Add(a, v(u(c))+308)) = n
	af = c + 400
	f = c + 316
	K = c + 312
	ag = c + 308
	ah = c + 324
	ai = c + 320
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	a7 = *I(p.Add(a, v(u(l5))+72))
	k = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = a6 + a7*k
	a8 = *I(p.Add(a, u(af)))
	a9 = *I(p.Add(a, v(u(l5))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))) = a8 + a9*k + k
	L = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = L + k
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = L
	aj = L
p:
	ak = *I(p.Add(a, u(f)))
	ba = *I(p.Add(a, u(ag)))
	if ak == ba {
		al = aj
		goto q
	}
	bb = Fn30875(m, S, ak, l5+k, G, l9)
	a = m.M
	if bb != 0 {
		goto r
	}
	bc = *I(p.Add(a, u(K)))
	al = bc
q:
	*I(p.Add(a, u(f))) = al
	an = 1
	*B(p.Add(a, v(u(c))+304)) = b(an)
	*I(p.Add(a, v(u(c))+300)) = z
	*I(p.Add(a, v(u(c))+296)) = y
	bf = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+292)) = bf
	Fn29670(m, c+292, an)
	a = m.M
	ao = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+316)) = ao
	*I(p.Add(a, v(u(c))+312)) = ao + 24
	Fn29670(m, c+292, 1)
	a = m.M
s:
	bg = *I(p.Add(a, v(u(c))+312))
	bh = *I(p.Add(a, v(u(c))+308))
	if bg == bh {
		goto d
	}
	bi = *I(p.Add(a, v(u(c))+316))
	bj = Fn30875(m, 0-S, bi, D, G, l9)
	a = m.M
	if bj != 0 {
		goto d
	}
	if l0 != l3 {
		goto a
	}
	bk = *I(p.Add(a, v(u(l2))+12))
	bl = *I(p.Add(a, v(u(l5))+12))
	if bk != bl {
		goto a
	}
	bm = *I(p.Add(a, v(u(l2))+16))
	bn = *I(p.Add(a, v(u(l5))+16))
	if bm != bn {
		goto a
	}
	if l6 == 0 {
		goto t
	}
	o = *I(p.Add(a, v(u(c))+324))
	ap = *I(p.Add(a, v(u(c))+396))
	if l7 == 0 {
		goto u
	}
	if ap < o {
		q = o
		goto e
	}
u:
	if ap < o {
		goto a
	}
	r = o
c:
	bD = *I(p.Add(a, v(u(c))+316))
	ar = 24
	*I(p.Add(a, v(u(c))+316)) = bD + ar
	bE = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+312)) = bE + ar
	as = 1
	*I(p.Add(a, v(u(c))+324)) = r + as
	Fn29670(m, c+292, as)
	a = m.M
	bF = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+320)) = bF + 1
	goto s
b:
	m.G0 = c + 416
	return 1
h:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 28, 4)))
	s = aF + P*24
	goto i
j:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 28, 4)))
	x = aI + R*24
	goto k
n:
	F = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = F + 24
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	ab = 1
	*I(p.Add(a, u(W))) = aS + ab
	*I(p.Add(a, u(C))) = F
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, u(X))) = aT + ab
	Y = F
	goto l
r:
	N = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = N + 24
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	am = 1
	*I(p.Add(a, u(ah))) = bd + am
	*I(p.Add(a, u(K))) = N
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	*I(p.Add(a, u(ai))) = be + am
	aj = N
	goto p
d:
	bG = *I(p.Add(a, v(u(c))+388))
	at = 24
	*I(p.Add(a, v(u(c))+388)) = bG + at
	bH = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+384)) = bH + at
	bI = *I(p.Add(a, v(u(c))+396))
	au = 1
	*I(p.Add(a, v(u(c))+396)) = bI + au
	Fn29670(m, c+364, au)
	a = m.M
	bJ = *I(p.Add(a, v(u(c))+392))
	*I(p.Add(a, v(u(c))+392)) = bJ + 1
	goto o
a:
	l = 0
	*B(p.Add(a, v(u(c))+288)) = b(l)
	*B(p.Add(a, v(u(c))+284)) = b(l)
	*I(p.Add(a, v(u(c))+280)) = z
	*I(p.Add(a, v(u(c))+276)) = y
	bt = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+272)) = bt
	bu = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+268)) = bu
	bv = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+264)) = bv
	bw = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+260)) = bw
	*I(p.Add(a, v(u(c))+256)) = l5
	d = c + 8
	av = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = av
	*J(p.Add(a, v(u(d))+8)) = av
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 2))) = h(l)
	*I(p.Add(a, v(u(d))+32)) = -1
	*B(p.Add(a, v(u(d))+28)) = b(l)
	*I(p.Add(a, v(u(d))+24)) = l
	*I(p.Add(a, u(d))) = 10841320
	bx = Fn31138(m, c+48)
	a = m.M
	aq = -1
	*I(p.Add(a, v(u(c))+68)) = aq
	*I(p.Add(a, v(u(c))+52)) = l0
	*I(p.Add(a, v(u(c))+172)) = aq
	*I(p.Add(a, v(u(c))+156)) = l3
	by = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+64)) = by
	bK = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+56)) = bK
	bz = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+168)) = bz
	bL = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+160)) = bL
	bA = Fn31264(m, c+328, c+256, d, l8, l9, l10)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto v
	}
	bC = *I(p.Add(a, v(u(c))+324))
	r = bC
	goto c
e:
	bp = *I(p.Add(a, v(u(c))+320))
	bq = *I(p.Add(a, v(u(c))+392))
	if bp == bq+1 {
		r = q
		goto c
	}
	br = *I(p.Add(a, v(u(c))+396))
	if br != 0 {
		goto a
	}
	bs = *I(p.Add(a, v(u(l2))+84))
	if bs+-2 <= q {
		r = q
		goto c
	}
	goto a
t:
	if l7 == 0 {
		goto a
	}
	bo = *I(p.Add(a, v(u(c))+324))
	q = bo
	goto e
v:
	return 0
}
func Fn32422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var av, c, aw, ax, ay, az, aA, aB, L, aC, r, s, t, aD, aE, N i
	var O, aF, w, x, y, P, Q, aG, aH, z, R, e, A, S, T, U i
	var g, C, aI, aJ, aK, aL, D, V, W, aM, aN, aO, X, E, aP, Y i
	var aQ, Z, aR, aa, ab, F, aS, aT, aU, aV, k, aW, aX, aY, aZ, a0 i
	var a1, a2, ac, f, G, ad, ae, af, a3, a4, K, a5, a6, ag, ah, ai i
	var a7, a8, aj, a9, ak, ba, bb, al, bc, am, bd, be, bf, bg, bh, bi i
	var bj, bk, n, an, bl, o, bm, bn, bo, bp, l, bq, br, bs, ao, bt i
	var d, bu, ap, bv, bw, bx, by, bz, q, bA, aq, bB, ar, bC, bD, as i
	var bE, bF, at, bG i
	var au, bH, bI j
	_, _ = bu, bx
	av = m.G0
	c = av - 416
	m.G0 = c
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if aw != 1 {
		goto g
	}
	ax = *I(p.Add(a, v(u(l2))+80))
	ay = *I(p.Add(a, v(u(l2))+84))
	if u(ax+1) < u(ay) {
		goto b
	}
g:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 88, 1))))
	if az != 1 {
		goto h
	}
	aA = *I(p.Add(a, v(u(l5))+80))
	aB = *I(p.Add(a, v(u(l5))+84))
	if u(aA+1) < u(aB) {
		goto b
	}
h:
	L = *I(p.Add(a, v(u(l2))+16))
	if -1 < L {
		goto i
	}
	r = l1 + 4
j:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4))) = t
	*I(p.Add(a, v(u(c))+408)) = s
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aE = *I(p.Add(a, v(u(l5))+12))
	N = aD + aE*44
	O = *I(p.Add(a, v(u(l5))+16))
	if -1 < O {
		goto k
	}
	w = N + 4
l:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	*I(p.Add(a, v(u(c))+404)) = x
	y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	*I(p.Add(a, v(u(c))+400)) = y
	P = *I(p.Add(a, u(l5)))
	Q = *I(p.Add(a, u(l2)))
	aG = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(c))+396)) = aG
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	*I(p.Add(a, v(u(c))+392)) = aH
	z = 0
	*I(p.Add(a, v(u(c))+388)) = z
	*I(p.Add(a, v(u(c))+384)) = z
	*I(p.Add(a, v(u(c))+380)) = z
	R = c + 408
	e = c + 388
	A = c + 384
	S = c + 380
	T = c + 396
	U = c + 392
	g = 24
	C = l5 + g
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aJ = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aI + aJ*g
	aK = *I(p.Add(a, u(R)))
	aL = *I(p.Add(a, v(u(l2))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = aK + aL*g + g
	D = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = D + g
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = D
	V = D
m:
	W = *I(p.Add(a, u(e)))
	aM = *I(p.Add(a, u(S)))
	if W == aM {
		X = V
		goto n
	}
	aN = Fn30875(m, Q, W, l2+g, C, l9)
	a = m.M
	if aN != 0 {
		goto o
	}
	aO = *I(p.Add(a, u(A)))
	X = aO
n:
	*I(p.Add(a, u(e))) = X
	Z = 1
	*B(p.Add(a, v(u(c))+376)) = b(Z)
	*I(p.Add(a, v(u(c))+372)) = t
	*I(p.Add(a, v(u(c))+368)) = s
	aR = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+364)) = aR
	Fn29670(m, c+364, Z)
	a = m.M
	aa = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+388)) = aa
	ab = 24
	*I(p.Add(a, v(u(c))+384)) = aa + ab
	F = l2 + ab
	Fn29670(m, c+364, 1)
	a = m.M
p:
	aS = *I(p.Add(a, v(u(c))+384))
	aT = *I(p.Add(a, v(u(c))+380))
	if aS == aT {
		goto b
	}
	aU = *I(p.Add(a, v(u(c))+388))
	aV = Fn30875(m, 0-Q, aU, F, C, l9)
	a = m.M
	if aV != 0 {
		goto b
	}
	k = 0
	*B(p.Add(a, v(u(c))+360)) = b(k)
	aW = 1
	*B(p.Add(a, v(u(c))+356)) = b(aW)
	*I(p.Add(a, v(u(c))+352)) = t
	*I(p.Add(a, v(u(c))+348)) = s
	aX = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+344)) = aX
	aY = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+340)) = aY
	aZ = *I(p.Add(a, v(u(c))+388))
	*I(p.Add(a, v(u(c))+336)) = aZ
	a0 = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+332)) = a0
	*I(p.Add(a, v(u(c))+328)) = l2
	a1 = *I(p.Add(a, v(u(l5))+72))
	*I(p.Add(a, v(u(c))+324)) = a1
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 92, 4)))
	*I(p.Add(a, v(u(c))+320)) = a2
	*I(p.Add(a, v(u(c))+316)) = k
	*I(p.Add(a, v(u(c))+312)) = k
	*I(p.Add(a, v(u(c))+308)) = k
	ac = c + 400
	f = c + 316
	G = c + 312
	ad = c + 308
	ae = c + 324
	af = c + 320
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a4 = *I(p.Add(a, v(u(l5))+72))
	K = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = a3 + (k-a4)*K
	a5 = *I(p.Add(a, u(ac)))
	a6 = *I(p.Add(a, v(u(l5))+76))
	ag = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = a5 + (k-a6)*K + ag
	ah = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = ah + ag
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = ah
q:
	ai = *I(p.Add(a, u(f)))
	a7 = *I(p.Add(a, u(ad)))
	if ai == a7 {
		goto d
	}
	a8 = Fn30875(m, P, ai+-24, l5+K, F, l9)
	a = m.M
	if a8 == 0 {
		goto d
	}
	aj = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = aj + -24
	*I(p.Add(a, u(G))) = aj
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	ak = 1
	*I(p.Add(a, u(ae))) = a9 + ak
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = ba + ak
	goto q
b:
	m.G0 = c + 416
	return 1
i:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	r = aC + L*24
	goto j
k:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 28, 4)))
	w = aF + O*24
	goto l
o:
	E = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = E + 24
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Y = 1
	*I(p.Add(a, u(T))) = aP + Y
	*I(p.Add(a, u(A))) = E
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, u(U))) = aQ + Y
	V = E
	goto m
r:
	al = 1
	*B(p.Add(a, v(u(c))+304)) = b(al)
	*I(p.Add(a, v(u(c))+300)) = x
	*I(p.Add(a, v(u(c))+296)) = y
	bc = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+292)) = bc
	Fn30981(m, c+292, al)
	a = m.M
	am = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+316)) = am
	*I(p.Add(a, v(u(c))+312)) = am + -24
	Fn30981(m, c+292, 1)
	a = m.M
s:
	bd = *I(p.Add(a, v(u(c))+312))
	be = *I(p.Add(a, v(u(c))+308))
	if bd == be {
		goto e
	}
	bf = *I(p.Add(a, v(u(c))+316))
	bg = Fn30875(m, 0-P, bf+-24, C, F, l9)
	a = m.M
	if bg != 0 {
		goto e
	}
	if l0 != l3 {
		goto a
	}
	bh = *I(p.Add(a, v(u(l2))+12))
	bi = *I(p.Add(a, v(u(l5))+12))
	if bh != bi {
		goto a
	}
	bj = *I(p.Add(a, v(u(l2))+16))
	bk = *I(p.Add(a, v(u(l5))+16))
	if bj != bk {
		goto a
	}
	if l6 == 0 {
		goto t
	}
	n = *I(p.Add(a, v(u(c))+324))
	an = *I(p.Add(a, v(u(c))+396))
	if l7 == 0 {
		goto u
	}
	if an < n {
		o = n
		goto f
	}
u:
	if an < n {
		goto a
	}
	q = n
c:
	bA = *I(p.Add(a, v(u(c))+316))
	aq = -24
	*I(p.Add(a, v(u(c))+316)) = bA + aq
	bB = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+312)) = bB + aq
	ar = 1
	*I(p.Add(a, v(u(c))+324)) = q + ar
	Fn30981(m, c+292, ar)
	a = m.M
	bC = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+320)) = bC + 1
	goto s
d:
	bb = *I(p.Add(a, u(G)))
	*I(p.Add(a, u(f))) = bb
	goto r
e:
	bD = *I(p.Add(a, v(u(c))+388))
	as = 24
	*I(p.Add(a, v(u(c))+388)) = bD + as
	bE = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+384)) = bE + as
	bF = *I(p.Add(a, v(u(c))+396))
	at = 1
	*I(p.Add(a, v(u(c))+396)) = bF + at
	Fn29670(m, c+364, at)
	a = m.M
	bG = *I(p.Add(a, v(u(c))+392))
	*I(p.Add(a, v(u(c))+392)) = bG + 1
	goto p
a:
	l = 0
	*B(p.Add(a, v(u(c))+288)) = b(l)
	*B(p.Add(a, v(u(c))+284)) = b(l)
	*I(p.Add(a, v(u(c))+280)) = x
	*I(p.Add(a, v(u(c))+276)) = y
	bq = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+272)) = bq
	br = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+260)) = br
	bs = *I(p.Add(a, v(u(c))+312))
	ao = -24
	*I(p.Add(a, v(u(c))+268)) = bs + ao
	bt = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+264)) = bt + ao
	*I(p.Add(a, v(u(c))+256)) = l5
	d = c + 8
	au = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = au
	*J(p.Add(a, v(u(d))+8)) = au
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 2))) = h(l)
	*I(p.Add(a, v(u(d))+32)) = -1
	*B(p.Add(a, v(u(d))+28)) = b(l)
	*I(p.Add(a, v(u(d))+24)) = l
	*I(p.Add(a, u(d))) = 10841320
	bu = Fn31138(m, c+48)
	a = m.M
	ap = -1
	*I(p.Add(a, v(u(c))+68)) = ap
	*I(p.Add(a, v(u(c))+52)) = l0
	*I(p.Add(a, v(u(c))+172)) = ap
	*I(p.Add(a, v(u(c))+156)) = l3
	bv = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+64)) = bv
	bH = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+56)) = bH
	bw = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+168)) = bw
	bI = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+160)) = bI
	bx = Fn32427(m, c+328, c+256, d, l8, l9, l10)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto v
	}
	bz = *I(p.Add(a, v(u(c))+324))
	q = bz
	goto c
f:
	bm = *I(p.Add(a, v(u(c))+320))
	bn = *I(p.Add(a, v(u(c))+392))
	if bm == bn+1 {
		q = o
		goto c
	}
	bo = *I(p.Add(a, v(u(c))+396))
	if bo != 0 {
		goto a
	}
	bp = *I(p.Add(a, v(u(l2))+84))
	if bp+-2 <= o {
		q = o
		goto c
	}
	goto a
t:
	if l7 == 0 {
		goto a
	}
	bl = *I(p.Add(a, v(u(c))+324))
	o = bl
	goto f
v:
	return 0
}
func Fn35514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var aD, c, K, aE, aF, aG, aH, L, aI, aJ, r, s, aK, aL, N, O i
	var aM, t, w, x, P, Q, aN, aO, y, R, d, z, S, T, U, f i
	var A, aP, aQ, aR, aS, C, V, W, aT, aU, aV, X, D, aW, Y, aX i
	var o, aY, Z, aa, E, aZ, a0, a1, a2, g, a3, a4, a5, a6, a7, a8 i
	var a9, ab, e, F, ac, ad, ae, ba, bb, G, bc, bd, af, ag, ah, be i
	var bf, ai, bg, aj, bh, bi, ak, bj, al, bk, bl, bm, bn, bo, bp, bq i
	var br, am, an, bs, bt, k, bu, bv, bw, ao, bx, l, by, ap, bz, bA i
	var bB, bC, bD, aq, ar, bE, as, q, bF, at, bG, bH, au, av, aw, bI i
	var bJ, ax, ay, bK, bL, az, bM, bN, aA, bO, bP, aB, bQ, bR, aC, bS i
	var n i
	var bT, bU, bV, bW, bX j
	_, _, _ = by, bC, bF
	aD = m.G0
	c = aD - 352
	m.G0 = c
	K = 1
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aE != K {
		goto g
	}
	aF = *I(p.Add(a, v(u(l2))+64))
	aG = *I(p.Add(a, v(u(l2))+68))
	if u(aF+1) < u(aG) {
		n = K
		goto b
	}
g:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if aH != 1 {
		goto h
	}
	L = 1
	aI = *I(p.Add(a, v(u(l5))+64))
	aJ = *I(p.Add(a, v(u(l5))+68))
	if u(aI+L) < u(aJ) {
		n = L
		goto b
	}
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 4))) = r
	s = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(c))+344)) = s
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aL = *I(p.Add(a, v(u(l5))+12))
	N = aK + aL*44
	O = *I(p.Add(a, v(u(l5))+16))
	if -1 < O {
		goto i
	}
	t = N + 4
j:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, v(u(c))+340)) = w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	*I(p.Add(a, v(u(c))+336)) = x
	P = *I(p.Add(a, u(l5)))
	Q = *I(p.Add(a, u(l2)))
	aN = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+332)) = aN
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+328)) = aO
	y = 0
	*I(p.Add(a, v(u(c))+324)) = y
	*I(p.Add(a, v(u(c))+320)) = y
	*I(p.Add(a, v(u(c))+316)) = y
	R = c + 344
	d = c + 324
	z = c + 320
	S = c + 316
	T = c + 332
	U = c + 328
	f = 24
	A = l5 + f
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aQ = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aP + aQ*f
	aR = *I(p.Add(a, u(R)))
	aS = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = aR + aS*f + f
	C = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = C + f
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = C
	V = C
k:
	W = *I(p.Add(a, u(d)))
	aT = *I(p.Add(a, u(S)))
	if W == aT {
		X = V
		goto l
	}
	aU = Fn29510(m, Q, W, l2+f, A, l9)
	a = m.M
	if aU != 0 {
		goto m
	}
	aV = *I(p.Add(a, u(z)))
	X = aV
l:
	*I(p.Add(a, u(d))) = X
	o = 1
	*B(p.Add(a, v(u(c))+312)) = b(o)
	*I(p.Add(a, v(u(c))+308)) = r
	*I(p.Add(a, v(u(c))+304)) = s
	aY = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+300)) = aY
	Fn29670(m, c+300, o)
	a = m.M
	Z = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+324)) = Z
	aa = 24
	*I(p.Add(a, v(u(c))+320)) = Z + aa
	E = l2 + aa
	Fn29670(m, c+300, 1)
	a = m.M
n:
	aZ = *I(p.Add(a, v(u(c))+320))
	a0 = *I(p.Add(a, v(u(c))+316))
	if aZ == a0 {
		n = o
		goto b
	}
	a1 = *I(p.Add(a, v(u(c))+324))
	a2 = Fn29510(m, 0-Q, a1, E, A, l9)
	a = m.M
	if a2 != 0 {
		n = o
		goto b
	}
	g = 0
	*B(p.Add(a, v(u(c))+296)) = b(g)
	a3 = 1
	*B(p.Add(a, v(u(c))+292)) = b(a3)
	*I(p.Add(a, v(u(c))+288)) = r
	*I(p.Add(a, v(u(c))+284)) = s
	a4 = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+280)) = a4
	a5 = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+276)) = a5
	a6 = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+272)) = a6
	a7 = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+268)) = a7
	*I(p.Add(a, v(u(c))+264)) = l2
	a8 = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+260)) = a8
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = a9
	*I(p.Add(a, v(u(c))+252)) = g
	*I(p.Add(a, v(u(c))+248)) = g
	*I(p.Add(a, v(u(c))+244)) = g
	ab = c + 336
	e = c + 252
	F = c + 248
	ac = c + 244
	ad = c + 260
	ae = c + 256
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	bb = *I(p.Add(a, v(u(l5))+56))
	G = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = ba + (g-bb)*G
	bc = *I(p.Add(a, u(ab)))
	bd = *I(p.Add(a, v(u(l5))+60))
	af = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = bc + (g-bd)*G + af
	ag = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = ag + af
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = ag
o:
	ah = *I(p.Add(a, u(e)))
	be = *I(p.Add(a, u(ac)))
	if ah == be {
		goto c
	}
	bf = Fn29510(m, P, ah+-24, l5+G, E, l9)
	a = m.M
	if bf == 0 {
		goto c
	}
	ai = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = ai + -24
	*I(p.Add(a, u(F))) = ai
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	aj = 1
	*I(p.Add(a, u(ad))) = bg + aj
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	*I(p.Add(a, u(ae))) = bh + aj
	goto o
b:
	m.G0 = c + 352
	return n
i:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 28, 4)))
	t = aM + O*24
	goto j
m:
	D = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = D + 24
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Y = 1
	*I(p.Add(a, u(T))) = aW + Y
	*I(p.Add(a, u(z))) = D
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, u(U))) = aX + Y
	V = D
	goto k
p:
	n = 0
	goto b
q:
	ak = 1
	*B(p.Add(a, v(u(c))+240)) = b(ak)
	*I(p.Add(a, v(u(c))+236)) = w
	*I(p.Add(a, v(u(c))+232)) = x
	bj = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bj
	Fn30981(m, c+228, ak)
	a = m.M
	al = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = al
	*I(p.Add(a, v(u(c))+248)) = al + -24
	Fn30981(m, c+228, 1)
	a = m.M
r:
	bk = *I(p.Add(a, v(u(c))+248))
	bl = *I(p.Add(a, v(u(c))+244))
	if bk == bl {
		goto d
	}
	bm = *I(p.Add(a, v(u(c))+252))
	bn = Fn29510(m, 0-P, bm+-24, A, E, l9)
	a = m.M
	if bn != 0 {
		goto d
	}
	if l0 != l3 {
		goto a
	}
	bo = *I(p.Add(a, v(u(l2))+12))
	bp = *I(p.Add(a, v(u(l5))+12))
	if bo != bp {
		goto a
	}
	bq = *I(p.Add(a, v(u(l2))+16))
	br = *I(p.Add(a, v(u(l5))+16))
	if bq != br {
		goto a
	}
	if l6 == 0 {
		goto s
	}
	am = *I(p.Add(a, v(u(c))+260))
	an = *I(p.Add(a, v(u(c))+332))
	if l7 == 0 {
		goto t
	}
	if an < am {
		goto e
	}
t:
	if an < am {
		goto a
	}
f:
	bL = *I(p.Add(a, v(u(c))+252))
	az = -24
	*I(p.Add(a, v(u(c))+252)) = bL + az
	bM = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bM + az
	bN = *I(p.Add(a, v(u(c))+260))
	aA = 1
	*I(p.Add(a, v(u(c))+260)) = bN + aA
	Fn30981(m, c+228, aA)
	a = m.M
	bO = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bO + 1
	goto r
c:
	bi = *I(p.Add(a, u(F)))
	*I(p.Add(a, u(e))) = bi
	goto q
d:
	bP = *I(p.Add(a, v(u(c))+324))
	aB = 24
	*I(p.Add(a, v(u(c))+324)) = bP + aB
	bQ = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+320)) = bQ + aB
	bR = *I(p.Add(a, v(u(c))+332))
	aC = 1
	*I(p.Add(a, v(u(c))+332)) = bR + aC
	Fn29670(m, c+300, aC)
	a = m.M
	bS = *I(p.Add(a, v(u(c))+328))
	*I(p.Add(a, v(u(c))+328)) = bS + 1
	goto n
a:
	k = 0
	*B(p.Add(a, v(u(c))+224)) = b(k)
	*B(p.Add(a, v(u(c))+220)) = b(k)
	*I(p.Add(a, v(u(c))+216)) = w
	*I(p.Add(a, v(u(c))+212)) = x
	bu = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+208)) = bu
	bv = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+196)) = bv
	bw = *I(p.Add(a, v(u(c))+248))
	ao = -24
	*I(p.Add(a, v(u(c))+204)) = bw + ao
	bx = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+200)) = bx + ao
	*I(p.Add(a, v(u(c))+192)) = l5
	l = c + 32
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 2))) = h(k)
	*I(p.Add(a, v(u(l))+24)) = -1
	*B(p.Add(a, v(u(l))+20)) = b(k)
	*I(p.Add(a, v(u(l))+16)) = k
	by = Fn29511(m, c+64)
	a = m.M
	ap = -1
	*I(p.Add(a, v(u(c))+84)) = ap
	*I(p.Add(a, v(u(c))+68)) = l0
	*I(p.Add(a, v(u(c))+148)) = ap
	*I(p.Add(a, v(u(c))+132)) = l3
	bz = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+80)) = bz
	bT = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+72)) = bT
	bA = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+144)) = bA
	bU = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+136)) = bU
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 20, 4)))
	bC = Fn35402(m, c+264, c+192, l, l8, l9, l10)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto u
	}
	aq = 8
	ar = c + aq
	bE = m.G0
	as = 16
	q = bE - as
	m.G0 = q
	Fn35353(m, q+aq, l10)
	a = m.M
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = bV
	bF = Fn35354(m, ar, bB)
	a = m.M
	m.G0 = q + as
	at = *I(p.Add(a, v(u(l10))+4))
	bG = *I(p.Add(a, v(u(l10))+16))
	bH = *I(p.Add(a, v(u(l10))+20))
	au = bG + bH
	av = base.I32_div_u_s(au, i(25))
	aw = at + av<<2
	bI = *I(p.Add(a, v(u(l10))+8))
	if bI != at {
		goto v
	}
	ax = 0
w:
	*I(p.Add(a, v(u(c))+4)) = ax
	*I(p.Add(a, u(c))) = aw
	bW = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+16)) = bW
	bX = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = bX
	ay = Fn35352(m, c+16)
	a = m.M
	if ay == 0 {
		goto x
	}
	bK = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(bK)
x:
	if ay != 0 {
		goto p
	}
	goto f
e:
	bs = *I(p.Add(a, v(u(c))+256))
	bt = *I(p.Add(a, v(u(c))+328))
	if bs == bt+1 {
		goto f
	}
	goto a
s:
	if l7 == 0 {
		goto a
	}
	goto e
u:
	return 0
v:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	ax = bJ + (au-av*25)*160
	goto w
}
func Fn35618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var aD, c, K, aE, aF, aG, aH, L, aI, aJ, aK, aL, N, r, s, O i
	var aM, t, w, x, P, Q, aN, aO, y, R, d, z, S, T, U, f i
	var A, aP, aQ, aR, aS, C, V, W, aT, aU, aV, X, D, aW, Y, aX i
	var o, aY, Z, aa, E, aZ, a0, a1, a2, g, a3, a4, a5, a6, a7, a8 i
	var a9, ab, e, F, ac, ad, ae, ba, bb, G, bc, bd, af, ag, ah, be i
	var bf, ai, bg, aj, bh, bi, ak, bj, al, bk, bl, bm, bn, bo, bp, bq i
	var br, am, an, bs, bt, k, bu, bv, bw, ao, bx, l, by, ap, bz, bA i
	var bB, bC, bD, aq, ar, bE, as, q, bF, at, bG, bH, au, av, aw, bI i
	var bJ, ax, ay, bK, bL, az, bM, bN, aA, bO, bP, aB, bQ, bR, aC, bS i
	var n i
	var bT, bU, bV, bW, bX j
	_, _, _ = by, bC, bF
	aD = m.G0
	c = aD - 352
	m.G0 = c
	K = 1
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aE != K {
		goto g
	}
	aF = *I(p.Add(a, v(u(l2))+64))
	aG = *I(p.Add(a, v(u(l2))+68))
	if u(aF+1) < u(aG) {
		n = K
		goto b
	}
g:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if aH != 1 {
		goto h
	}
	L = 1
	aI = *I(p.Add(a, v(u(l5))+64))
	aJ = *I(p.Add(a, v(u(l5))+68))
	if u(aI+L) < u(aJ) {
		n = L
		goto b
	}
h:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aL = *I(p.Add(a, v(u(l2))+12))
	N = aK + aL*20
	r = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 4))) = s
	*I(p.Add(a, v(u(c))+344)) = r
	O = *I(p.Add(a, v(u(l5))+16))
	if -1 < O {
		goto i
	}
	t = l4 + 4
j:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, v(u(c))+340)) = w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	*I(p.Add(a, v(u(c))+336)) = x
	P = *I(p.Add(a, u(l5)))
	Q = *I(p.Add(a, u(l2)))
	aN = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+332)) = aN
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+328)) = aO
	y = 0
	*I(p.Add(a, v(u(c))+324)) = y
	*I(p.Add(a, v(u(c))+320)) = y
	*I(p.Add(a, v(u(c))+316)) = y
	R = c + 344
	d = c + 324
	z = c + 320
	S = c + 316
	T = c + 332
	U = c + 328
	f = 24
	A = l5 + f
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aQ = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aP + aQ*f
	aR = *I(p.Add(a, u(R)))
	aS = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = aR + aS*f + f
	C = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = C + f
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = C
	V = C
k:
	W = *I(p.Add(a, u(d)))
	aT = *I(p.Add(a, u(S)))
	if W == aT {
		X = V
		goto l
	}
	aU = Fn29510(m, Q, W, l2+f, A, l9)
	a = m.M
	if aU != 0 {
		goto m
	}
	aV = *I(p.Add(a, u(z)))
	X = aV
l:
	*I(p.Add(a, u(d))) = X
	o = 1
	*B(p.Add(a, v(u(c))+312)) = b(o)
	*I(p.Add(a, v(u(c))+308)) = s
	*I(p.Add(a, v(u(c))+304)) = r
	aY = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+300)) = aY
	Fn29670(m, c+300, o)
	a = m.M
	Z = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+324)) = Z
	aa = 24
	*I(p.Add(a, v(u(c))+320)) = Z + aa
	E = l2 + aa
	Fn29670(m, c+300, 1)
	a = m.M
n:
	aZ = *I(p.Add(a, v(u(c))+320))
	a0 = *I(p.Add(a, v(u(c))+316))
	if aZ == a0 {
		n = o
		goto b
	}
	a1 = *I(p.Add(a, v(u(c))+324))
	a2 = Fn29510(m, 0-Q, a1, E, A, l9)
	a = m.M
	if a2 != 0 {
		n = o
		goto b
	}
	g = 0
	*B(p.Add(a, v(u(c))+296)) = b(g)
	a3 = 1
	*B(p.Add(a, v(u(c))+292)) = b(a3)
	*I(p.Add(a, v(u(c))+288)) = s
	*I(p.Add(a, v(u(c))+284)) = r
	a4 = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+280)) = a4
	a5 = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+276)) = a5
	a6 = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+272)) = a6
	a7 = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+268)) = a7
	*I(p.Add(a, v(u(c))+264)) = l2
	a8 = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+260)) = a8
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = a9
	*I(p.Add(a, v(u(c))+252)) = g
	*I(p.Add(a, v(u(c))+248)) = g
	*I(p.Add(a, v(u(c))+244)) = g
	ab = c + 336
	e = c + 252
	F = c + 248
	ac = c + 244
	ad = c + 260
	ae = c + 256
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	bb = *I(p.Add(a, v(u(l5))+56))
	G = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = ba + (g-bb)*G
	bc = *I(p.Add(a, u(ab)))
	bd = *I(p.Add(a, v(u(l5))+60))
	af = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = bc + (g-bd)*G + af
	ag = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = ag + af
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = ag
o:
	ah = *I(p.Add(a, u(e)))
	be = *I(p.Add(a, u(ac)))
	if ah == be {
		goto c
	}
	bf = Fn29510(m, P, ah+-24, l5+G, E, l9)
	a = m.M
	if bf == 0 {
		goto c
	}
	ai = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = ai + -24
	*I(p.Add(a, u(F))) = ai
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	aj = 1
	*I(p.Add(a, u(ad))) = bg + aj
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	*I(p.Add(a, u(ae))) = bh + aj
	goto o
b:
	m.G0 = c + 352
	return n
i:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	t = aM + O*24
	goto j
m:
	D = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = D + 24
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Y = 1
	*I(p.Add(a, u(T))) = aW + Y
	*I(p.Add(a, u(z))) = D
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, u(U))) = aX + Y
	V = D
	goto k
p:
	n = 0
	goto b
q:
	ak = 1
	*B(p.Add(a, v(u(c))+240)) = b(ak)
	*I(p.Add(a, v(u(c))+236)) = w
	*I(p.Add(a, v(u(c))+232)) = x
	bj = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bj
	Fn30981(m, c+228, ak)
	a = m.M
	al = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = al
	*I(p.Add(a, v(u(c))+248)) = al + -24
	Fn30981(m, c+228, 1)
	a = m.M
r:
	bk = *I(p.Add(a, v(u(c))+248))
	bl = *I(p.Add(a, v(u(c))+244))
	if bk == bl {
		goto d
	}
	bm = *I(p.Add(a, v(u(c))+252))
	bn = Fn29510(m, 0-P, bm+-24, A, E, l9)
	a = m.M
	if bn != 0 {
		goto d
	}
	if l0 != l3 {
		goto a
	}
	bo = *I(p.Add(a, v(u(l2))+12))
	bp = *I(p.Add(a, v(u(l5))+12))
	if bo != bp {
		goto a
	}
	bq = *I(p.Add(a, v(u(l2))+16))
	br = *I(p.Add(a, v(u(l5))+16))
	if bq != br {
		goto a
	}
	if l6 == 0 {
		goto s
	}
	am = *I(p.Add(a, v(u(c))+260))
	an = *I(p.Add(a, v(u(c))+332))
	if l7 == 0 {
		goto t
	}
	if an < am {
		goto e
	}
t:
	if an < am {
		goto a
	}
f:
	bL = *I(p.Add(a, v(u(c))+252))
	az = -24
	*I(p.Add(a, v(u(c))+252)) = bL + az
	bM = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bM + az
	bN = *I(p.Add(a, v(u(c))+260))
	aA = 1
	*I(p.Add(a, v(u(c))+260)) = bN + aA
	Fn30981(m, c+228, aA)
	a = m.M
	bO = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bO + 1
	goto r
c:
	bi = *I(p.Add(a, u(F)))
	*I(p.Add(a, u(e))) = bi
	goto q
d:
	bP = *I(p.Add(a, v(u(c))+324))
	aB = 24
	*I(p.Add(a, v(u(c))+324)) = bP + aB
	bQ = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+320)) = bQ + aB
	bR = *I(p.Add(a, v(u(c))+332))
	aC = 1
	*I(p.Add(a, v(u(c))+332)) = bR + aC
	Fn29670(m, c+300, aC)
	a = m.M
	bS = *I(p.Add(a, v(u(c))+328))
	*I(p.Add(a, v(u(c))+328)) = bS + 1
	goto n
a:
	k = 0
	*B(p.Add(a, v(u(c))+224)) = b(k)
	*B(p.Add(a, v(u(c))+220)) = b(k)
	*I(p.Add(a, v(u(c))+216)) = w
	*I(p.Add(a, v(u(c))+212)) = x
	bu = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+208)) = bu
	bv = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+196)) = bv
	bw = *I(p.Add(a, v(u(c))+248))
	ao = -24
	*I(p.Add(a, v(u(c))+204)) = bw + ao
	bx = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+200)) = bx + ao
	*I(p.Add(a, v(u(c))+192)) = l5
	l = c + 32
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 2))) = h(k)
	*I(p.Add(a, v(u(l))+24)) = -1
	*B(p.Add(a, v(u(l))+20)) = b(k)
	*I(p.Add(a, v(u(l))+16)) = k
	by = Fn29511(m, c+64)
	a = m.M
	ap = -1
	*I(p.Add(a, v(u(c))+84)) = ap
	*I(p.Add(a, v(u(c))+68)) = l0
	*I(p.Add(a, v(u(c))+148)) = ap
	*I(p.Add(a, v(u(c))+132)) = l3
	bz = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+80)) = bz
	bT = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+72)) = bT
	bA = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+144)) = bA
	bU = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+136)) = bU
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 20, 4)))
	bC = Fn35402(m, c+264, c+192, l, l8, l9, l10)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto u
	}
	aq = 8
	ar = c + aq
	bE = m.G0
	as = 16
	q = bE - as
	m.G0 = q
	Fn35353(m, q+aq, l10)
	a = m.M
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = bV
	bF = Fn35354(m, ar, bB)
	a = m.M
	m.G0 = q + as
	at = *I(p.Add(a, v(u(l10))+4))
	bG = *I(p.Add(a, v(u(l10))+16))
	bH = *I(p.Add(a, v(u(l10))+20))
	au = bG + bH
	av = base.I32_div_u_s(au, i(25))
	aw = at + av<<2
	bI = *I(p.Add(a, v(u(l10))+8))
	if bI != at {
		goto v
	}
	ax = 0
w:
	*I(p.Add(a, v(u(c))+4)) = ax
	*I(p.Add(a, u(c))) = aw
	bW = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+16)) = bW
	bX = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = bX
	ay = Fn35352(m, c+16)
	a = m.M
	if ay == 0 {
		goto x
	}
	bK = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(bK)
x:
	if ay != 0 {
		goto p
	}
	goto f
e:
	bs = *I(p.Add(a, v(u(c))+256))
	bt = *I(p.Add(a, v(u(c))+328))
	if bs == bt+1 {
		goto f
	}
	goto a
s:
	if l7 == 0 {
		goto a
	}
	goto e
u:
	return 0
v:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	ax = bJ + (au-av*25)*160
	goto w
}
func Fn35810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ae, bq, c, K, aN, br, bs, bt, bu, A, e, bv, bw, k, aO, af i
	var ag, g, f, bx, by, bz, bA, bB, bC, aP, bD, bE, aQ, bF, bG, aR i
	var aS, bH, bI, aT, aU, aV, ah, bJ, aW, aX, ai, aY, bK, bL, bM, aZ i
	var bN, bO, a0, a1, a2, bP, a3, bQ, a4, L, bR, bS, bT, bU, aj, ak i
	var al, bV, n, bW, bX, bY, bZ, N, a5, O, am, an, ao, b0, o, b1 i
	var b2, b3, b4, P, a6, Q, ap, b5, b6, b7, b8, aq, ar, b9, q, ca i
	var cb, cc, cd, R, S, a7, T, as, at, ce, r, cf, cg, ch, ci, C i
	var au, U, a8, av, E, cj, ck, s, cl, a9, cm, cn, ba, bb, co, cp i
	var F, cq, cr, cs, ct, cu, cv, aw, bc, cw, bd, V, cx, cy, cz, cA i
	var ax, ay, az, cB, t, cC, cD, cE, cF, W, be, X, aA, aB, aC, cG i
	var w, cH, cI, cJ, cK, Y, bf, Z, aD, cL, cM, cN, cO, aE, aF, cP i
	var x, cQ, cR, cS, cT, aa, ab, bg, ac, aG, aH, cU, y, cV, cW, cX i
	var cY, G, ad, aI, aJ, H, cZ, c0, l, aK, c1, c2, c3, c4, bh, c5 i
	var bi, c6, c7, aL, bj, bk, z, bl, c8, bm, bn, c9, h, bo, bp i
	var aM, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do j
	var dp, dq, dr, ds, dt j
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ d
	ae = 0
	bq = m.G0
	c = bq - 224
	m.G0 = c
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4)))
	if K == ae {
		h = ae
		goto a
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 80, 1))))
	if br != 1 {
		goto t
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bt = *I(p.Add(a, v(u(aN))+56))
	if bs == bt {
		goto u
	}
t:
	bu = Fn30044(m, l0)
	a = m.M
	if base.B2i32(bu == 2) == 0 {
		h = ae
		goto a
	}
u:
	A = 0
	e = c + 200
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	k = l3 + 56
	aO = Fn30044(m, l0)
	a = m.M
	af = base.B2i32(aO == 2)
	ag = 0
	aM = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aM
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = aM
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = aM
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 192, 4)))
	f = *I(p.Add(a, v(u(k))+188))
	bx = *I(p.Add(a, v(u(k))+164))
	by = *I(p.Add(a, v(u(k))+168))
	if bx|by != 0 {
		goto v
	}
	bz = *I(p.Add(a, u(k)))
	if bz != 2 {
		goto w
	}
	*I(p.Add(a, u(e))) = 2
	bA = i(*B(p.Add(a, v(u(k))+153)))
	if bA != 0 {
		goto x
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	bB = Fn29628(m, f, af)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = bB
	bC = Fn29628(m, g, ag)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = bC
	aP = l3 + 64
	bD = Fn30018(m, bv, aP)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(bD)
	bE = Fn30018(m, bw, aP)
	a = m.M
	aQ = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(g != aQ))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != aQ))
	*B(p.Add(a, v(u(e))+10)) = b(bE)
e:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 209, 1))))
	aY = *I(p.Add(a, u(l0)))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 80, 1))))
	if bK != 1 {
		F = 0
		goto b
	}
	bL = *I(p.Add(a, v(u(l0))+4))
	bM = *I(p.Add(a, v(u(aY))+56))
	if bL != bM {
		F = 0
		goto b
	}
	aZ = 0
	bN = i(*B(p.Add(a, v(u(e))+8)))
	if bN&1 == aZ {
		F = aZ
		goto b
	}
	bO = i(*B(p.Add(a, v(u(e))+10)))
	if bO&1 != 0 {
		F = 0
		goto b
	}
	base.MemoryCopy(m, c+40, l2, i(160))
	a0 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = a0
	a1 = 1
	*I(p.Add(a, v(u(c))+128)) = a1
	if ai&a1 == a0 {
		goto y
	}
	*I(p.Add(a, v(u(c))+136)) = 1
	a2 = 4
	*I(p.Add(a, v(u(c))+72)) = a2
	bP = i(*B(p.Add(a, v(u(e))+11)))
	if bP != 0 {
		goto z
	}
	a3 = a2
A:
	*I(p.Add(a, v(u(c))+56)) = a3
B:
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(l3+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = dc
	bb = 104
	dd = *J(p.Add(a, base.MemoryEA(m, v(u(l3+bb)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bb)), 0, 8))) = dd
	bo = 112
	de = *J(p.Add(a, base.MemoryEA(m, v(u(l3+bo)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bo)), 0, 8))) = de
	df = *J(p.Add(a, base.MemoryEA(m, v(u(l3+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = df
	dg = *J(p.Add(a, base.MemoryEA(m, v(u(l3+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = dg
	co = 0
	*B(p.Add(a, v(u(c))+132)) = b(co)
	dh = *J(p.Add(a, v(u(l3))+64))
	*J(p.Add(a, v(u(c))+40)) = dh
	di = *J(p.Add(a, v(u(l3))+96))
	*J(p.Add(a, v(u(c))+96)) = di
	dj = *J(p.Add(a, v(u(l3))+120))
	*J(p.Add(a, v(u(c))+160)) = dj
	Fn35744(m, l5, c+40)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto n
	}
	F = 1
b:
	cq = Fn30044(m, l0)
	a = m.M
	if base.B2i32(cq == 2) == 0 {
		h = A
		goto a
	}
	if K == 1 {
		goto C
	}
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if cr != 1 {
		h = A
		goto a
	}
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if cs&1 == 0 {
		goto o
	}
	h = A
a:
	m.G0 = c + 224
	return h
v:
	aV = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == aV))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == aV))
	ah = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == ah))
	bJ = base.B2i32(f == ah)
	*B(p.Add(a, v(u(e))+9)) = b(bJ)
	*I(p.Add(a, v(u(e))+4)) = 1
	if f == ah {
		goto D
	}
	aW = 1
E:
	if aO == 2 {
		goto F
	}
	aX = 1
G:
	*I(p.Add(a, u(e))) = aX
	goto e
w:
	bH = Fn29628(m, f, af)
	a = m.M
	*I(p.Add(a, u(e))) = bH
	bI = Fn29628(m, g, ag)
	a = m.M
	aT = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == aT))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == aT))
	*I(p.Add(a, v(u(e))+4)) = bI
	aU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == aU))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(f == aU))
	goto e
x:
	bF = Fn29628(m, g, ag)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = bF
	bG = Fn29628(m, f, af)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = bG
	aR = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(f != aR))
	aS = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != aS))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(g != aS))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(g != aR))
	goto e
D:
	aW = 3
	goto E
F:
	aX = aW
	goto G
y:
	da = *J(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = da
	db = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, v(u(c))+24)) = db
	bQ = i(*B(p.Add(a, v(u(e))+11)))
	if bQ != 1 {
		goto H
	}
	a4 = c + 24
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if bR != 0 {
		goto I
	}
	bS = *I(p.Add(a, v(u(l1))+12))
	Fn30269(m, l1, bS, l1+16)
	a = m.M
	bT = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bT)
I:
	bU = *I(p.Add(a, v(u(l1))+16))
	aj = bU + -24
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	al = 0
	bV = m.G0
	n = bV - 16
	m.G0 = n
	bW = Fn29296(m, ak, L)
	a = m.M
	if bW != 0 {
		N = al
		goto f
	}
	bX = Fn29296(m, ak, aj)
	a = m.M
	if bX != 0 {
		N = al
		goto f
	}
	bY = Fn29296(m, L, aj)
	a = m.M
	if bY != 0 {
		N = al
		goto f
	}
	du = Fn30095(m, L, ak, a4)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = du
	dv = Fn30095(m, L, aj, a4)
	a = m.M
	*D(p.Add(a, u(n))) = dv
	bZ = Fn30049(m, n+8, n)
	a = m.M
	N = bZ
f:
	m.G0 = n + 16
	a5 = c + 24
	O = *I(p.Add(a, v(u(l1))+8))
	am = *I(p.Add(a, v(u(l1))+12))
	an = *I(p.Add(a, v(u(l0))+12))
	ao = 0
	b0 = m.G0
	o = b0 - 16
	m.G0 = o
	b1 = Fn29296(m, an, O)
	a = m.M
	if b1 != 0 {
		P = ao
		goto g
	}
	b2 = Fn29296(m, an, am)
	a = m.M
	if b2 != 0 {
		P = ao
		goto g
	}
	b3 = Fn29296(m, O, am)
	a = m.M
	if b3 != 0 {
		P = ao
		goto g
	}
	dw = Fn30095(m, O, an, a5)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = dw
	dx = Fn30095(m, O, am, a5)
	a = m.M
	*D(p.Add(a, u(o))) = dx
	b4 = Fn30049(m, o+8, o)
	a = m.M
	P = b4
g:
	m.G0 = o + 16
	a6 = c + 24
	Q = *I(p.Add(a, v(u(l1))+8))
	ap = *I(p.Add(a, v(u(l1))+12))
	b5 = i(*B(p.Add(a, v(u(l1))+32)))
	if b5 != 0 {
		goto J
	}
	b6 = *I(p.Add(a, v(u(l1))+12))
	Fn30269(m, l1, b6, l1+16)
	a = m.M
	b7 = 1
	*B(p.Add(a, v(u(l1))+32)) = b(b7)
J:
	b8 = *I(p.Add(a, v(u(l1))+16))
	aq = b8 + -24
	ar = 0
	b9 = m.G0
	q = b9 - 16
	m.G0 = q
	ca = Fn29296(m, aq, Q)
	a = m.M
	if ca != 0 {
		R = ar
		goto h
	}
	cb = Fn29296(m, aq, ap)
	a = m.M
	if cb != 0 {
		R = ar
		goto h
	}
	cc = Fn29296(m, Q, ap)
	a = m.M
	if cc != 0 {
		R = ar
		goto h
	}
	dy = Fn30095(m, Q, aq, a6)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = dy
	dz = Fn30095(m, Q, ap, a6)
	a = m.M
	*D(p.Add(a, u(q))) = dz
	cd = Fn30049(m, q+8, q)
	a = m.M
	R = cd
h:
	m.G0 = q + 16
	au = N
	U = P
	a8 = 3
	av = R
K:
	E = c + 16
	if au != 0 {
		goto p
	}
	if U != av {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 17179869188
c:
	cj = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+72)) = cj
	ck = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+136)) = ck
	*I(p.Add(a, v(u(c))+12)) = a8
	s = c + 40
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4))) = cl
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4)))
	cm = base.B2i32(a9 != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 92, 1))) = b(cm)
	if a9 != 3 {
		goto L
	}
	*I(p.Add(a, v(u(s))+32)) = 4
L:
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 96, 4)))
	switch cn + -2 {
	case 0:
		goto M
	case 1:
		ba = 4
		goto q
	default:
	}
N:
	goto B
z:
	a3 = 3
	goto A
H:
	S = 0
	a7 = c + 24
	T = *I(p.Add(a, v(u(l1))+8))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ce = m.G0
	r = ce - 16
	m.G0 = r
	cf = Fn29296(m, at, T)
	a = m.M
	if cf != 0 {
		C = S
		goto i
	}
	cg = Fn29296(m, at, as)
	a = m.M
	if cg != 0 {
		C = S
		goto i
	}
	ch = Fn29296(m, T, as)
	a = m.M
	if ch != 0 {
		C = S
		goto i
	}
	dA = Fn30095(m, T, at, a7)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = dA
	dB = Fn30095(m, T, as, a7)
	a = m.M
	*D(p.Add(a, u(r))) = dB
	ci = Fn30049(m, r+8, r)
	a = m.M
	C = ci
i:
	m.G0 = r + 16
	au = C
	U = C
	a8 = 4
	av = S
	goto K
p:
	if av*U == -1 {
		goto O
	}
	if au == -1 {
		goto P
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 8589934593
	goto c
O:
	if U == -1 {
		goto Q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 8589934593
	goto c
P:
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 4294967298
	goto c
Q:
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 4294967298
	goto c
q:
	*I(p.Add(a, v(u(s))+96)) = ba
	goto N
M:
	ba = 1
	goto q
n:
	return 0
o:
	base.MemoryCopy(m, c+40, l2, i(160))
	cv = *I(p.Add(a, u(k)))
	if u(cv) < 2 {
		goto R
	}
	aw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 1))) = b(aw)
	if ai&aw != 0 {
		goto S
	}
	bc = aw
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = bc
U:
	aL = base.B2i32(K != 1)
	bj = l3 + aL<<4
	dm = *J(p.Add(a, base.MemoryEA(m, v(u(bj+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = dm
	bk = 104
	z = l3 + aL*56
	dn = *J(p.Add(a, base.MemoryEA(m, v(u(z+bk)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bk)), 0, 8))) = dn
	bp = 112
	do = *J(p.Add(a, base.MemoryEA(m, v(u(z+bp)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bp)), 0, 8))) = do
	dp = *J(p.Add(a, base.MemoryEA(m, v(u(z+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = dp
	dq = *J(p.Add(a, base.MemoryEA(m, v(u(z+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = dq
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = 0
	*I(p.Add(a, v(u(c))+128)) = 2
	dr = *J(p.Add(a, base.MemoryEA(m, v(u(bj)), 64, 8)))
	*J(p.Add(a, v(u(c))+40)) = dr
	ds = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 96, 8)))
	*J(p.Add(a, v(u(c))+96)) = ds
	dt = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 120, 8)))
	*J(p.Add(a, v(u(c))+160)) = dt
	if K != 1 {
		goto V
	}
	bl = c + 211
W:
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 1))))
	bm = 3
	*I(p.Add(a, v(u(c))+72)) = bm
	if c8&1 != 0 {
		goto X
	}
	bn = 4
Y:
	*I(p.Add(a, v(u(c))+56)) = bn
	Fn35744(m, l5, c+40)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto n
	}
	h = F | (aL&ai ^ 1)
	goto a
C:
	ct = i(*B(p.Add(a, v(u(e))+9)))
	if ct != 1 {
		h = A
		goto a
	}
	cu = i(*B(p.Add(a, v(u(e))+10)))
	if cu&1 != 0 {
		h = A
		goto a
	}
	goto o
R:
	dk = *J(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = dk
	dl = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = dl
	cw = i(*B(p.Add(a, v(u(e))+11)))
	if cw != 1 {
		goto Z
	}
	bd = c + 24
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cx = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if cx != 0 {
		goto aa
	}
	cy = *I(p.Add(a, v(u(l1))+12))
	Fn30269(m, l1, cy, l1+16)
	a = m.M
	cz = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cz)
aa:
	cA = *I(p.Add(a, v(u(l1))+16))
	ax = cA + -24
	ay = *I(p.Add(a, v(u(l0))+8))
	az = 0
	cB = m.G0
	t = cB - 16
	m.G0 = t
	cC = Fn29296(m, ay, V)
	a = m.M
	if cC != 0 {
		W = az
		goto j
	}
	cD = Fn29296(m, ay, ax)
	a = m.M
	if cD != 0 {
		W = az
		goto j
	}
	cE = Fn29296(m, V, ax)
	a = m.M
	if cE != 0 {
		W = az
		goto j
	}
	dC = Fn30095(m, V, ay, bd)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = dC
	dD = Fn30095(m, V, ax, bd)
	a = m.M
	*D(p.Add(a, u(t))) = dD
	cF = Fn30049(m, t+8, t)
	a = m.M
	W = cF
j:
	m.G0 = t + 16
	be = c + 24
	X = *I(p.Add(a, v(u(l1))+8))
	aA = *I(p.Add(a, v(u(l1))+12))
	aB = *I(p.Add(a, v(u(l0))+8))
	aC = 0
	cG = m.G0
	w = cG - 16
	m.G0 = w
	cH = Fn29296(m, aB, X)
	a = m.M
	if cH != 0 {
		Y = aC
		goto k
	}
	cI = Fn29296(m, aB, aA)
	a = m.M
	if cI != 0 {
		Y = aC
		goto k
	}
	cJ = Fn29296(m, X, aA)
	a = m.M
	if cJ != 0 {
		Y = aC
		goto k
	}
	dE = Fn30095(m, X, aB, be)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = dE
	dF = Fn30095(m, X, aA, be)
	a = m.M
	*D(p.Add(a, u(w))) = dF
	cK = Fn30049(m, w+8, w)
	a = m.M
	Y = cK
k:
	m.G0 = w + 16
	bf = c + 24
	Z = *I(p.Add(a, v(u(l1))+8))
	aD = *I(p.Add(a, v(u(l1))+12))
	cL = i(*B(p.Add(a, v(u(l1))+32)))
	if cL != 0 {
		goto ab
	}
	cM = *I(p.Add(a, v(u(l1))+12))
	Fn30269(m, l1, cM, l1+16)
	a = m.M
	cN = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cN)
ab:
	cO = *I(p.Add(a, v(u(l1))+16))
	aE = cO + -24
	aF = 0
	cP = m.G0
	x = cP - 16
	m.G0 = x
	cQ = Fn29296(m, aE, Z)
	a = m.M
	if cQ != 0 {
		aa = aF
		goto l
	}
	cR = Fn29296(m, aE, aD)
	a = m.M
	if cR != 0 {
		aa = aF
		goto l
	}
	cS = Fn29296(m, Z, aD)
	a = m.M
	if cS != 0 {
		aa = aF
		goto l
	}
	dG = Fn30095(m, Z, aE, bf)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = dG
	dH = Fn30095(m, Z, aD, bf)
	a = m.M
	*D(p.Add(a, u(x))) = dH
	cT = Fn30049(m, x+8, x)
	a = m.M
	aa = cT
l:
	m.G0 = x + 16
	ad = Y
	aI = aa
	aJ = W
ac:
	H = c + 16
	if aJ != 0 {
		goto r
	}
	if ad != aI {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 17179869188
d:
	cZ = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = cZ
	c0 = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = c0
	*I(p.Add(a, v(u(c))+12)) = 0
	l = c + 40
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	if u(aK+-1) < 2 {
		goto ad
	}
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	if 1 < u(c1+-1) {
		goto ae
	}
ad:
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	*I(p.Add(a, v(u(l))+16)) = c2
ae:
	c3 = base.B2i32(aK != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 92, 1))) = b(c3)
	if aK != 3 {
		goto af
	}
	*I(p.Add(a, v(u(l))+32)) = 4
af:
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	switch c4 + -2 {
	case 0:
		goto ag
	case 1:
		bh = 4
		goto s
	default:
	}
ah:
	c5 = *I(p.Add(a, v(u(c))+72))
	bi = 4
	c6 = *I(p.Add(a, v(u(c))+136))
	c7 = base.B2i32(c5 == bi) & base.B2i32(c6 == bi)
	*B(p.Add(a, v(u(c))+132)) = b(c7)
	goto U
S:
	bc = 4
	goto T
Z:
	ab = 0
	bg = c + 24
	ac = *I(p.Add(a, v(u(l1))+8))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aH = *I(p.Add(a, v(u(l0))+8))
	cU = m.G0
	y = cU - 16
	m.G0 = y
	cV = Fn29296(m, aH, ac)
	a = m.M
	if cV != 0 {
		G = ab
		goto m
	}
	cW = Fn29296(m, aH, aG)
	a = m.M
	if cW != 0 {
		G = ab
		goto m
	}
	cX = Fn29296(m, ac, aG)
	a = m.M
	if cX != 0 {
		G = ab
		goto m
	}
	dI = Fn30095(m, ac, aH, bg)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = dI
	dJ = Fn30095(m, ac, aG, bg)
	a = m.M
	*D(p.Add(a, u(y))) = dJ
	cY = Fn30049(m, y+8, y)
	a = m.M
	G = cY
m:
	m.G0 = y + 16
	ad = G
	aI = ab
	aJ = G
	goto ac
r:
	if aI*ad == -1 {
		goto ai
	}
	if aJ == -1 {
		goto aj
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 8589934593
	goto d
ai:
	if ad == -1 {
		goto ak
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 8589934593
	goto d
aj:
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 4294967298
	goto d
ak:
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 4294967298
	goto d
s:
	*I(p.Add(a, v(u(l))+96)) = bh
	goto ah
ag:
	bh = 1
	goto s
V:
	bl = c + 223
	goto W
X:
	bn = bm
	goto Y
}
func Fn36282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var at, c, au, av, aw, ax, ay, az, K, aA, t, w, x, aB, aC, L i
	var N, aD, y, z, A, O, P, aE, aF, k, Q, e, C, R, S, T i
	var n, D, aG, aH, aI, aJ, U, V, W, aK, aL, X, aM, Y, aN, aO i
	var Z, aP, aa, E, aQ, aR, aS, aT, g, aU, aV, aW, aX, o, aY, aZ i
	var a0, ab, f, F, ac, ad, ae, a1, a2, G, a3, a4, af, ag, a5, a6 i
	var ah, a7, ai, a8, a9, aj, ba, ak, bb, bc, bd, be, bf, bg, bh, bi i
	var q, al, bj, r, bk, bl, bm, bn, l, bo, bp, bq, am, br, d, bs i
	var an, bt, bu, bv, bw, bx, s, by, ao, bz, ap, bA, bB, aq, bC, bD i
	var ar, bE i
	var as, bF, bG j
	_, _ = bs, bv
	at = m.G0
	c = at - 416
	m.G0 = c
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if au != 1 {
		goto h
	}
	av = *I(p.Add(a, v(u(l2))+80))
	aw = *I(p.Add(a, v(u(l2))+84))
	if u(av+1) < u(aw) {
		goto b
	}
h:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 88, 1))))
	if ax != 1 {
		goto i
	}
	ay = *I(p.Add(a, v(u(l5))+80))
	az = *I(p.Add(a, v(u(l5))+84))
	if u(ay+1) < u(az) {
		goto b
	}
i:
	K = *I(p.Add(a, v(u(l2))+16))
	if -1 < K {
		goto j
	}
	t = l1 + 4
k:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4))) = w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	*I(p.Add(a, v(u(c))+408)) = x
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aC = *I(p.Add(a, v(u(l5))+12))
	L = aB + aC*44
	N = *I(p.Add(a, v(u(l5))+16))
	if -1 < N {
		goto l
	}
	y = L + 4
m:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	*I(p.Add(a, v(u(c))+404)) = z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	*I(p.Add(a, v(u(c))+400)) = A
	O = *I(p.Add(a, u(l5)))
	P = *I(p.Add(a, u(l2)))
	aE = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(c))+396)) = aE
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	*I(p.Add(a, v(u(c))+392)) = aF
	k = 0
	*I(p.Add(a, v(u(c))+388)) = k
	*I(p.Add(a, v(u(c))+384)) = k
	*I(p.Add(a, v(u(c))+380)) = k
	Q = c + 408
	e = c + 388
	C = c + 384
	R = c + 380
	S = c + 396
	T = c + 392
	n = 24
	D = l5 + n
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aH = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aG + (k-aH)*n
	aI = *I(p.Add(a, u(Q)))
	aJ = *I(p.Add(a, v(u(l2))+76))
	U = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = aI + (k-aJ)*n + U
	V = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = V + U
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = V
n:
	W = *I(p.Add(a, u(e)))
	aK = *I(p.Add(a, u(R)))
	if W == aK {
		goto d
	}
	aL = Fn30875(m, P, W+-24, l2+n, D, l9)
	a = m.M
	if aL == 0 {
		goto d
	}
	X = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = X + -24
	*I(p.Add(a, u(C))) = X
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	Y = 1
	*I(p.Add(a, u(S))) = aM + Y
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, u(T))) = aN + Y
	goto n
b:
	m.G0 = c + 416
	return 1
j:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	t = aA + K*24
	goto k
l:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 28, 4)))
	y = aD + N*24
	goto m
o:
	Z = 1
	*B(p.Add(a, v(u(c))+376)) = b(Z)
	*I(p.Add(a, v(u(c))+372)) = w
	*I(p.Add(a, v(u(c))+368)) = x
	aP = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+364)) = aP
	Fn30981(m, c+364, Z)
	a = m.M
	aa = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+388)) = aa
	*I(p.Add(a, v(u(c))+384)) = aa + -24
	E = l2 + 24
	Fn30981(m, c+364, 1)
	a = m.M
p:
	aQ = *I(p.Add(a, v(u(c))+384))
	aR = *I(p.Add(a, v(u(c))+380))
	if aQ == aR {
		goto b
	}
	aS = *I(p.Add(a, v(u(c))+388))
	aT = Fn30875(m, 0-P, aS+-24, E, D, l9)
	a = m.M
	if aT != 0 {
		goto b
	}
	g = 0
	*B(p.Add(a, v(u(c))+360)) = b(g)
	aU = 1
	*B(p.Add(a, v(u(c))+356)) = b(aU)
	*I(p.Add(a, v(u(c))+352)) = w
	*I(p.Add(a, v(u(c))+348)) = x
	aV = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+344)) = aV
	aW = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+332)) = aW
	*I(p.Add(a, v(u(c))+328)) = l2
	aX = *I(p.Add(a, v(u(c))+384))
	o = -24
	*I(p.Add(a, v(u(c))+340)) = aX + o
	aY = *I(p.Add(a, v(u(c))+388))
	*I(p.Add(a, v(u(c))+336)) = aY + o
	aZ = *I(p.Add(a, v(u(l5))+72))
	*I(p.Add(a, v(u(c))+324)) = aZ
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 92, 4)))
	*I(p.Add(a, v(u(c))+320)) = a0
	*I(p.Add(a, v(u(c))+316)) = g
	*I(p.Add(a, v(u(c))+312)) = g
	*I(p.Add(a, v(u(c))+308)) = g
	ab = c + 400
	f = c + 316
	F = c + 312
	ac = c + 308
	ad = c + 324
	ae = c + 320
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	a2 = *I(p.Add(a, v(u(l5))+72))
	G = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = a1 + (g-a2)*G
	a3 = *I(p.Add(a, u(ab)))
	a4 = *I(p.Add(a, v(u(l5))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = a3 + (g-a4)*G + o
	af = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = af + o
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = af
q:
	ag = *I(p.Add(a, u(f)))
	a5 = *I(p.Add(a, u(ac)))
	if ag == a5 {
		goto e
	}
	a6 = Fn30875(m, O, ag+-24, l5+G, E, l9)
	a = m.M
	if a6 == 0 {
		goto e
	}
	ah = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = ah + -24
	*I(p.Add(a, u(F))) = ah
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	ai = 1
	*I(p.Add(a, u(ad))) = a7 + ai
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	*I(p.Add(a, u(ae))) = a8 + ai
	goto q
d:
	aO = *I(p.Add(a, u(C)))
	*I(p.Add(a, u(e))) = aO
	goto o
r:
	aj = 1
	*B(p.Add(a, v(u(c))+304)) = b(aj)
	*I(p.Add(a, v(u(c))+300)) = z
	*I(p.Add(a, v(u(c))+296)) = A
	ba = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+292)) = ba
	Fn30981(m, c+292, aj)
	a = m.M
	ak = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+316)) = ak
	*I(p.Add(a, v(u(c))+312)) = ak + -24
	Fn30981(m, c+292, 1)
	a = m.M
s:
	bb = *I(p.Add(a, v(u(c))+312))
	bc = *I(p.Add(a, v(u(c))+308))
	if bb == bc {
		goto f
	}
	bd = *I(p.Add(a, v(u(c))+316))
	be = Fn30875(m, 0-O, bd+-24, D, E, l9)
	a = m.M
	if be != 0 {
		goto f
	}
	if l0 != l3 {
		goto a
	}
	bf = *I(p.Add(a, v(u(l2))+12))
	bg = *I(p.Add(a, v(u(l5))+12))
	if bf != bg {
		goto a
	}
	bh = *I(p.Add(a, v(u(l2))+16))
	bi = *I(p.Add(a, v(u(l5))+16))
	if bh != bi {
		goto a
	}
	if l6 == 0 {
		goto t
	}
	q = *I(p.Add(a, v(u(c))+324))
	al = *I(p.Add(a, v(u(c))+396))
	if l7 == 0 {
		goto u
	}
	if al < q {
		r = q
		goto g
	}
u:
	if al < q {
		goto a
	}
	s = q
c:
	by = *I(p.Add(a, v(u(c))+316))
	ao = -24
	*I(p.Add(a, v(u(c))+316)) = by + ao
	bz = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+312)) = bz + ao
	ap = 1
	*I(p.Add(a, v(u(c))+324)) = s + ap
	Fn30981(m, c+292, ap)
	a = m.M
	bA = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+320)) = bA + 1
	goto s
e:
	a9 = *I(p.Add(a, u(F)))
	*I(p.Add(a, u(f))) = a9
	goto r
f:
	bB = *I(p.Add(a, v(u(c))+388))
	aq = -24
	*I(p.Add(a, v(u(c))+388)) = bB + aq
	bC = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+384)) = bC + aq
	bD = *I(p.Add(a, v(u(c))+396))
	ar = 1
	*I(p.Add(a, v(u(c))+396)) = bD + ar
	Fn30981(m, c+364, ar)
	a = m.M
	bE = *I(p.Add(a, v(u(c))+392))
	*I(p.Add(a, v(u(c))+392)) = bE + 1
	goto p
a:
	l = 0
	*B(p.Add(a, v(u(c))+288)) = b(l)
	*B(p.Add(a, v(u(c))+284)) = b(l)
	*I(p.Add(a, v(u(c))+280)) = z
	*I(p.Add(a, v(u(c))+276)) = A
	bo = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+272)) = bo
	bp = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+260)) = bp
	bq = *I(p.Add(a, v(u(c))+312))
	am = -24
	*I(p.Add(a, v(u(c))+268)) = bq + am
	br = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+264)) = br + am
	*I(p.Add(a, v(u(c))+256)) = l5
	d = c + 8
	as = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = as
	*J(p.Add(a, v(u(d))+8)) = as
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 2))) = h(l)
	*I(p.Add(a, v(u(d))+32)) = -1
	*B(p.Add(a, v(u(d))+28)) = b(l)
	*I(p.Add(a, v(u(d))+24)) = l
	*I(p.Add(a, u(d))) = 10841320
	bs = Fn31138(m, c+48)
	a = m.M
	an = -1
	*I(p.Add(a, v(u(c))+68)) = an
	*I(p.Add(a, v(u(c))+52)) = l0
	*I(p.Add(a, v(u(c))+172)) = an
	*I(p.Add(a, v(u(c))+156)) = l3
	bt = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+64)) = bt
	bF = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+56)) = bF
	bu = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+168)) = bu
	bG = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+160)) = bG
	bv = Fn31216(m, c+328, c+256, d, l8, l9, l10)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto v
	}
	bx = *I(p.Add(a, v(u(c))+324))
	s = bx
	goto c
g:
	bk = *I(p.Add(a, v(u(c))+320))
	bl = *I(p.Add(a, v(u(c))+392))
	if bk == bl+1 {
		s = r
		goto c
	}
	bm = *I(p.Add(a, v(u(c))+396))
	if bm != 0 {
		goto a
	}
	bn = *I(p.Add(a, v(u(l2))+84))
	if bn+-2 <= r {
		s = r
		goto c
	}
	goto a
t:
	if l7 == 0 {
		goto a
	}
	bj = *I(p.Add(a, v(u(c))+324))
	r = bj
	goto g
v:
	return 0
}
func Fn36662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, b, o, q, r, s, k, c, t, w, T, U, V, W, X, Y i
	var Z, aa, ab, ac, e, ad, ae, af, ag, ah, ai, aj, ak, al, am, l i
	var x, f, n, an, y, z, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var A, B, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 i
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, g, h i
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv i
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, C i
	var bH, bI, E, bJ, F, G, bK, bL, H, bM, K, bN j
	var L, bO, N, bP, O, P, bQ, Q, bR, R d
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aK, aM, aS, aY, a6, be, bm, bo, bq, bs, bw, by, bA
	S = m.G0
	b = S - 144
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	q = *I(p.Add(a, v(u(l1))+8))
	if o == q {
		goto g
	}
	r = 0
	s = o
	k = q
	c = r
h:
	if u((s-k)>>2) <= u(c) {
		C = r
		goto i
	}
	t = c << 2
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k+t)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 7 {
		goto j
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 664, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = Z
	Fn52178(m, 3072, 0, b+64)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	C = 1
i:
	m.G0 = b + 144
	return C
g:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 664, 4)))
	bE = m.T0[bD].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = bE
	Fn52178(m, 3072, 0, b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto d
j:
	ac = *I(p.Add(a, v(u(l1))+8))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(ac+t)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	ae = *I(p.Add(a, v(u(e))+8))
	if 15 < u(ad-ae) {
		goto k
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 664, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = ah
	Fn52178(m, 3072, 0, b+16)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		goto d
	}
a:
	return 0
k:
	ak = Fn36670(m, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn23643(m, ak, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	l = c + -1
	x = 0
	f = x
	n = x
l:
	an = *I(p.Add(a, v(u(e))+12))
	y = *I(p.Add(a, v(u(e))+8))
	if u((an-y)>>2) <= u(n) {
		goto m
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+f)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, z)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 7 {
		goto n
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 664, 4)))
	au = m.T0[at].(func(*base.Module, i) i)(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = au
	Fn52178(m, 3072, 0, b+32)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto d
e:
	bA = Fn23508(m, b+112)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	f = f + 4
	n = n + 1
	goto l
m:
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 4))) = A
	E = 0
	*J(p.Add(a, v(u(b))+116)) = E
	B = 10277712
	*I(p.Add(a, v(u(b))+112)) = B
	bJ = *J(p.Add(a, v(u(b))+128))
	F = -9007199254740992
	G = 2199023255579
	*J(p.Add(a, v(u(b))+128)) = bJ&F | G
	*I(p.Add(a, v(u(b))+104)) = A
	*J(p.Add(a, v(u(b))+84)) = E
	*I(p.Add(a, v(u(b))+80)) = B
	bK = *J(p.Add(a, v(u(b))+96))
	*J(p.Add(a, v(u(b))+96)) = bK&F | G
	if c != 0 {
		goto o
	}
	aO = Fn36671(m, l2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	aQ = Fn36673(m, aO, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	aS = Fn23509(m, b+112, aQ)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	aU = Fn36671(m, l2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	aW = Fn36674(m, aU)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	aY = Fn23509(m, b+80, aW)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
f:
	bL = *J(p.Add(a, v(u(b))+128))
	H = bL | 2199023255552
	*J(p.Add(a, v(u(b))+128)) = H
	L = d(0)
	g = *I(p.Add(a, v(u(b))+120))
	if g == 0 {
		N = L
		goto p
	}
	bO = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	N = bO
p:
	bM = *J(p.Add(a, v(u(b))+96))
	K = bM | 2199023255552
	*J(p.Add(a, v(u(b))+96)) = K
	h = *I(p.Add(a, v(u(b))+88))
	if h == 0 {
		O = L
		goto q
	}
	bP = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	O = bP
q:
	if base.F64_ne(N, O) != 0 {
		goto r
	}
	*J(p.Add(a, v(u(b))+128)) = H
	P = d(0)
	if g == 0 {
		Q = P
		goto s
	}
	bQ = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	Q = bQ
s:
	*J(p.Add(a, v(u(b))+96)) = K
	if h == 0 {
		R = P
		goto t
	}
	bR = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	R = bR
t:
	if base.F64_eq(Q, R) != 0 {
		goto u
	}
r:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 664, 4)))
	bi = m.T0[bh].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+48)) = bi
	Fn52178(m, 3072, 0, b+48)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	bw = Fn23508(m, b+80)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = Fn23508(m, b+112)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto d
n:
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8)))
	*J(p.Add(a, v(u(b))+128)) = bH&-9007199254740992 | 2199023255579
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 4))) = 0
	*J(p.Add(a, v(u(b))+116)) = 0
	*I(p.Add(a, v(u(b))+112)) = 10277712
	ax = *I(p.Add(a, v(u(e))+8))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+f)), 0, 4)))
	az = Fn36666(m, l0, ay, b+112)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	if az != 0 {
		goto v
	}
	if c != 0 {
		goto w
	}
	aB = Fn36671(m, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	Fn23634(m, aB, b+112)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	goto e
v:
	aM = Fn23508(m, b+112)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto d
c:
	aJ = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aK = Fn23508(m, b+112)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto a
w:
	aE = Fn36670(m, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	aG = Fn36672(m, aE, l)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	Fn23634(m, aG, b+112)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	goto e
u:
	bq = Fn23508(m, b+80)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = Fn23508(m, b+112)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *I(p.Add(a, v(u(l1))+8))
	bv = *I(p.Add(a, v(u(l1))+12))
	s = bv
	k = bu
	c = c + 1
	goto h
b:
	bl = i(m.ExcTag)
	bN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bm = Fn23508(m, b+80)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn23508(m, b+112)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(bN)
		m.ExcPending = 1
	}
	goto a
o:
	a0 = Fn36670(m, l2)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	a2 = Fn36672(m, a0, l)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = Fn36673(m, a2, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	a6 = Fn23509(m, b+112, a4)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	a8 = Fn36670(m, l2)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	ba = Fn36672(m, a8, l)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	bc = Fn36674(m, ba)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	be = Fn23509(m, b+80, bc)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn38079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var au, c, F, av, aw, ax, ay, G, az, aA, aB, aC, H, n, o, aD i
	var aE, K, L, aF, q, r, s, N, O, aG, aH, t, P, d, w, Q i
	var R, S, f, x, aI, aJ, aK, aL, y, T, U, aM, aN, aO, V, z i
	var aP, W, aQ, l, aR, X, Y, A, aS, aT, aU, aV, g, aW, aX, aY i
	var aZ, a0, a1, a2, Z, e, C, aa, ab, ac, a3, a4, D, a5, a6, ad i
	var ae, af, a7, a8, ag, a9, ah, ba, bb, ai, bc, aj, bd, be, bf, bg i
	var bh, bi, bj, bk, ak, al, bl, bm, E, bn, bo, bp, am, bq, an, ao i
	var br, bs, bt, bu, bv, bw, bx, by, bz, h, bA, bB, bC, bD, bE, ap i
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, aq, bP, bQ, ar, bR, bS i
	var as, bT, bU, at, bV, k i
	var bW, bX j
	_ = bv
	au = m.G0
	c = au - 336
	m.G0 = c
	F = 1
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if av != F {
		goto h
	}
	aw = *I(p.Add(a, v(u(l2))+64))
	ax = *I(p.Add(a, v(u(l2))+68))
	if u(aw+1) < u(ax) {
		k = F
		goto b
	}
h:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if ay != 1 {
		goto i
	}
	G = 1
	az = *I(p.Add(a, v(u(l5))+64))
	aA = *I(p.Add(a, v(u(l5))+68))
	if u(az+G) < u(aA) {
		k = G
		goto b
	}
i:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aC = *I(p.Add(a, v(u(l2))+12))
	H = aB + aC*20
	n = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 4))) = o
	*I(p.Add(a, v(u(c))+328)) = n
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aE = *I(p.Add(a, v(u(l5))+12))
	K = aD + aE*44
	L = *I(p.Add(a, v(u(l5))+16))
	if -1 < L {
		goto j
	}
	q = K + 4
k:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	*I(p.Add(a, v(u(c))+324)) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	*I(p.Add(a, v(u(c))+320)) = s
	N = *I(p.Add(a, u(l5)))
	O = *I(p.Add(a, u(l2)))
	aG = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+316)) = aG
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+312)) = aH
	t = 0
	*I(p.Add(a, v(u(c))+308)) = t
	*I(p.Add(a, v(u(c))+304)) = t
	*I(p.Add(a, v(u(c))+300)) = t
	P = c + 328
	d = c + 308
	w = c + 304
	Q = c + 300
	R = c + 316
	S = c + 312
	f = 24
	x = l5 + f
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aJ = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aI + aJ*f
	aK = *I(p.Add(a, u(P)))
	aL = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = aK + aL*f + f
	y = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = y + f
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = y
	T = y
l:
	U = *I(p.Add(a, u(d)))
	aM = *I(p.Add(a, u(Q)))
	if U == aM {
		V = T
		goto m
	}
	aN = Fn29510(m, O, U, l2+f, x, l9)
	a = m.M
	if aN != 0 {
		goto n
	}
	aO = *I(p.Add(a, u(w)))
	V = aO
m:
	*I(p.Add(a, u(d))) = V
	l = 1
	*B(p.Add(a, v(u(c))+296)) = b(l)
	*I(p.Add(a, v(u(c))+292)) = o
	*I(p.Add(a, v(u(c))+288)) = n
	aR = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+284)) = aR
	Fn29670(m, c+284, l)
	a = m.M
	X = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+308)) = X
	Y = 24
	*I(p.Add(a, v(u(c))+304)) = X + Y
	A = l2 + Y
	Fn29670(m, c+284, 1)
	a = m.M
o:
	aS = *I(p.Add(a, v(u(c))+304))
	aT = *I(p.Add(a, v(u(c))+300))
	if aS == aT {
		k = l
		goto b
	}
	aU = *I(p.Add(a, v(u(c))+308))
	aV = Fn29510(m, 0-O, aU, A, x, l9)
	a = m.M
	if aV != 0 {
		k = l
		goto b
	}
	g = 0
	*B(p.Add(a, v(u(c))+280)) = b(g)
	aW = 1
	*B(p.Add(a, v(u(c))+276)) = b(aW)
	*I(p.Add(a, v(u(c))+272)) = o
	*I(p.Add(a, v(u(c))+268)) = n
	aX = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+264)) = aX
	aY = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+260)) = aY
	aZ = *I(p.Add(a, v(u(c))+308))
	*I(p.Add(a, v(u(c))+256)) = aZ
	a0 = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+252)) = a0
	*I(p.Add(a, v(u(c))+248)) = l2
	a1 = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+244)) = a1
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+240)) = a2
	*I(p.Add(a, v(u(c))+236)) = g
	*I(p.Add(a, v(u(c))+232)) = g
	*I(p.Add(a, v(u(c))+228)) = g
	Z = c + 320
	e = c + 236
	C = c + 232
	aa = c + 228
	ab = c + 244
	ac = c + 240
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	a4 = *I(p.Add(a, v(u(l5))+56))
	D = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = a3 + (g-a4)*D
	a5 = *I(p.Add(a, u(Z)))
	a6 = *I(p.Add(a, v(u(l5))+60))
	ad = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = a5 + (g-a6)*D + ad
	ae = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = ae + ad
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = ae
p:
	af = *I(p.Add(a, u(e)))
	a7 = *I(p.Add(a, u(aa)))
	if af == a7 {
		goto d
	}
	a8 = Fn29510(m, N, af+-24, l5+D, A, l9)
	a = m.M
	if a8 == 0 {
		goto d
	}
	ag = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = ag + -24
	*I(p.Add(a, u(C))) = ag
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ah = 1
	*I(p.Add(a, u(ab))) = a9 + ah
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = ba + ah
	goto p
b:
	m.G0 = c + 336
	return k
j:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 28, 4)))
	q = aF + L*24
	goto k
n:
	z = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = z + 24
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	W = 1
	*I(p.Add(a, u(R))) = aP + W
	*I(p.Add(a, u(w))) = z
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, u(S))) = aQ + W
	T = z
	goto l
q:
	k = 0
	goto b
r:
	ai = 1
	*B(p.Add(a, v(u(c))+224)) = b(ai)
	*I(p.Add(a, v(u(c))+220)) = r
	*I(p.Add(a, v(u(c))+216)) = s
	bc = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = bc
	Fn30981(m, c+212, ai)
	a = m.M
	aj = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+236)) = aj
	*I(p.Add(a, v(u(c))+232)) = aj + -24
	Fn30981(m, c+212, 1)
	a = m.M
s:
	bd = *I(p.Add(a, v(u(c))+232))
	be = *I(p.Add(a, v(u(c))+228))
	if bd == be {
		goto e
	}
	bf = *I(p.Add(a, v(u(c))+236))
	bg = Fn29510(m, 0-N, bf+-24, x, A, l9)
	a = m.M
	if bg != 0 {
		goto e
	}
	if l0 != l3 {
		goto a
	}
	bh = *I(p.Add(a, v(u(l2))+12))
	bi = *I(p.Add(a, v(u(l5))+12))
	if bh != bi {
		goto a
	}
	bj = *I(p.Add(a, v(u(l2))+16))
	bk = *I(p.Add(a, v(u(l5))+16))
	if bj != bk {
		goto a
	}
	if l6 == 0 {
		goto t
	}
	ak = *I(p.Add(a, v(u(c))+244))
	al = *I(p.Add(a, v(u(c))+316))
	if l7 == 0 {
		goto u
	}
	if al < ak {
		goto f
	}
u:
	if al < ak {
		goto a
	}
g:
	bO = *I(p.Add(a, v(u(c))+236))
	aq = -24
	*I(p.Add(a, v(u(c))+236)) = bO + aq
	bP = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = bP + aq
	bQ = *I(p.Add(a, v(u(c))+244))
	ar = 1
	*I(p.Add(a, v(u(c))+244)) = bQ + ar
	Fn30981(m, c+212, ar)
	a = m.M
	bR = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = bR + 1
	goto s
d:
	bb = *I(p.Add(a, u(C)))
	*I(p.Add(a, u(e))) = bb
	goto r
e:
	bS = *I(p.Add(a, v(u(c))+308))
	as = 24
	*I(p.Add(a, v(u(c))+308)) = bS + as
	bT = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+304)) = bT + as
	bU = *I(p.Add(a, v(u(c))+316))
	at = 1
	*I(p.Add(a, v(u(c))+316)) = bU + at
	Fn29670(m, c+284, at)
	a = m.M
	bV = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+312)) = bV + 1
	goto o
a:
	E = 0
	*B(p.Add(a, v(u(c))+208)) = b(E)
	*B(p.Add(a, v(u(c))+204)) = b(E)
	*I(p.Add(a, v(u(c))+200)) = r
	*I(p.Add(a, v(u(c))+196)) = s
	bn = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+192)) = bn
	bo = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+180)) = bo
	bp = *I(p.Add(a, v(u(c))+232))
	am = -24
	*I(p.Add(a, v(u(c))+188)) = bp + am
	bq = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+184)) = bq + am
	*I(p.Add(a, v(u(c))+176)) = l5
	an = Fn29490(m, c+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 160, 4))) = E
	ao = -1
	*I(p.Add(a, v(u(c))+60)) = ao
	*I(p.Add(a, v(u(c))+44)) = l0
	*I(p.Add(a, v(u(c))+124)) = ao
	*I(p.Add(a, v(u(c))+108)) = l3
	br = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+56)) = br
	bW = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+48)) = bW
	bs = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+120)) = bs
	bX = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+112)) = bX
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 4, 4)))
	bu = *I(p.Add(a, u(l10)))
	bv = Fn38085(m, c+248, c+176, an, l8, l9, l10)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto v
	}
	bx = *I(p.Add(a, v(u(l10))+4))
	*I(p.Add(a, v(u(c))+4)) = bx
	by = *I(p.Add(a, u(l10)))
	*I(p.Add(a, u(c))) = by + (bt - bu)
	bz = *I(p.Add(a, u(c)))
	h = bz
w:
	bA = *I(p.Add(a, v(u(c))+4))
	if h == bA {
		goto x
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(h+32)), 0, 4)))
	switch bB + -1 {
	case 0, 2:
		goto y
	case 1:
		goto z
	case 3:
		goto A
	default:
	}
c:
	h = h + 168
	goto w
f:
	bl = *I(p.Add(a, v(u(c))+240))
	bm = *I(p.Add(a, v(u(c))+312))
	if bl == bm+1 {
		goto g
	}
	goto a
t:
	if l7 == 0 {
		goto a
	}
	goto f
v:
	return 0
B:
	if bN != 0 {
		goto q
	}
	goto g
x:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(bM)), 9, 1))))
	goto B
y:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(h+88)), 0, 4)))
	if bK != 0 {
		goto c
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	Fn37979(m, bL)
	a = m.M
	goto c
A:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	Fn38103(m, bI)
	a = m.M
	bJ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 8, 1))) = b(bJ)
	goto c
z:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 4, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 4, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(h+104)), 0, 4)))
	ap = bD + bE*44
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 32, 4)))
	bG = *I(p.Add(a, v(u(ap))+28))
	if bF != bG {
		goto c
	}
	bH = *I(p.Add(a, u(l11)))
	Fn37903(m, bH)
	a = m.M
	goto c
}
func Fn38396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ae, bs, c, K, aN, bt, bu, bv, bw, A, e, bx, by, k, aO, af i
	var ag, g, f, bz, bA, bB, bC, bD, bE, aP, bF, bG, aQ, bH, bI, aR i
	var aS, bJ, bK, aT, aU, aV, ah, bL, aW, aX, ai, aY, bM, bN, bO, aZ i
	var bP, bQ, a0, a1, a2, bR, a3, bS, a4, L, bT, bU, bV, bW, aj, ak i
	var al, bX, n, bY, bZ, b0, b1, N, a5, a6, O, am, an, ao, b2, o i
	var b3, b4, b5, b6, P, a7, Q, ap, b7, b8, b9, ca, aq, ar, cb, q i
	var cc, cd, ce, cf, R, S, a8, a9, T, as, at, cg, r, ch, ci, cj i
	var ck, C, au, U, ba, av, E, cl, cm, s, cn, bb, co, cp, bc, bd i
	var cq, cr, cs, F, ct, cu, cv, cw, cx, cy, aw, be, cz, bf, V, cA i
	var cB, cC, cD, ax, ay, az, cE, t, cF, cG, cH, cI, W, bg, bh, X i
	var aA, aB, aC, cJ, w, cK, cL, cM, cN, Y, bi, Z, aD, cO, cP, cQ i
	var cR, aE, aF, cS, x, cT, cU, cV, cW, aa, ab, bj, bk, ac, aG, aH i
	var cX, y, cY, cZ, c0, c1, G, ad, aI, aJ, H, c2, c3, l, aK, c4 i
	var c5, c6, c7, bl, c8, bm, c9, da, aL, bn, z, bo, bp, db, bq, br i
	var dc, dd, h i
	var aM, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds j
	var dt, du, dv, dw, dx j
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN d
	_, _ = cr, dc
	ae = 0
	bs = m.G0
	c = bs - 224
	m.G0 = c
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4)))
	if K == ae {
		h = ae
		goto a
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 80, 1))))
	if bt != 1 {
		goto t
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bv = *I(p.Add(a, v(u(aN))+56))
	if bu == bv {
		goto u
	}
t:
	bw = Fn30044(m, l0)
	a = m.M
	if base.B2i32(bw == 2) == 0 {
		h = ae
		goto a
	}
u:
	A = 0
	e = c + 200
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	k = l3 + 56
	aO = Fn30044(m, l0)
	a = m.M
	af = base.B2i32(aO == 2)
	ag = 0
	aM = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aM
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = aM
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = aM
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 192, 4)))
	f = *I(p.Add(a, v(u(k))+188))
	bz = *I(p.Add(a, v(u(k))+164))
	bA = *I(p.Add(a, v(u(k))+168))
	if bz|bA != 0 {
		goto v
	}
	bB = *I(p.Add(a, u(k)))
	if bB != 2 {
		goto w
	}
	*I(p.Add(a, u(e))) = 2
	bC = i(*B(p.Add(a, v(u(k))+153)))
	if bC != 0 {
		goto x
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	bD = Fn29628(m, f, af)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = bD
	bE = Fn29628(m, g, ag)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = bE
	aP = l3 + 64
	bF = Fn30018(m, bx, aP)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(bF)
	bG = Fn30018(m, by, aP)
	a = m.M
	aQ = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(g != aQ))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != aQ))
	*B(p.Add(a, v(u(e))+10)) = b(bG)
e:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 209, 1))))
	aY = *I(p.Add(a, u(l0)))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 80, 1))))
	if bM != 1 {
		F = 0
		goto b
	}
	bN = *I(p.Add(a, v(u(l0))+4))
	bO = *I(p.Add(a, v(u(aY))+56))
	if bN != bO {
		F = 0
		goto b
	}
	aZ = 0
	bP = i(*B(p.Add(a, v(u(e))+8)))
	if bP&1 == aZ {
		F = aZ
		goto b
	}
	bQ = i(*B(p.Add(a, v(u(e))+10)))
	if bQ&1 != 0 {
		F = 0
		goto b
	}
	base.MemoryCopy(m, c+32, l2, i(168))
	a0 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = a0
	a1 = 1
	*I(p.Add(a, v(u(c))+120)) = a1
	if ai&a1 == a0 {
		goto y
	}
	*I(p.Add(a, v(u(c))+128)) = 1
	a2 = 4
	*I(p.Add(a, v(u(c))+64)) = a2
	bR = i(*B(p.Add(a, v(u(e))+11)))
	if bR != 0 {
		goto z
	}
	a3 = a2
A:
	*I(p.Add(a, v(u(c))+48)) = a3
B:
	dg = *J(p.Add(a, base.MemoryEA(m, v(u(l3+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = dg
	bd = 104
	dh = *J(p.Add(a, base.MemoryEA(m, v(u(l3+bd)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = dh
	di = *J(p.Add(a, base.MemoryEA(m, v(u(l3+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bd)), 0, 8))) = di
	dj = *J(p.Add(a, base.MemoryEA(m, v(u(l3+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = dj
	dk = *J(p.Add(a, base.MemoryEA(m, v(u(l3+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = dk
	cq = 0
	*B(p.Add(a, v(u(c))+124)) = b(cq)
	dl = *J(p.Add(a, v(u(l3))+64))
	*J(p.Add(a, v(u(c))+32)) = dl
	dm = *J(p.Add(a, v(u(l3))+96))
	*J(p.Add(a, v(u(c))+88)) = dm
	dn = *J(p.Add(a, v(u(l3))+120))
	*J(p.Add(a, v(u(c))+152)) = dn
	cr = Fn38401(m, l5, c+32)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto n
	}
	F = 1
b:
	ct = Fn30044(m, l0)
	a = m.M
	if base.B2i32(ct == 2) == 0 {
		h = A
		goto a
	}
	if K == 1 {
		goto C
	}
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if cu != 1 {
		h = A
		goto a
	}
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if cv&1 == 0 {
		goto o
	}
	h = A
a:
	m.G0 = c + 224
	return h
v:
	aV = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == aV))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == aV))
	ah = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == ah))
	bL = base.B2i32(f == ah)
	*B(p.Add(a, v(u(e))+9)) = b(bL)
	*I(p.Add(a, v(u(e))+4)) = 1
	if f == ah {
		goto D
	}
	aW = 1
E:
	if aO == 2 {
		goto F
	}
	aX = 1
G:
	*I(p.Add(a, u(e))) = aX
	goto e
w:
	bJ = Fn29628(m, f, af)
	a = m.M
	*I(p.Add(a, u(e))) = bJ
	bK = Fn29628(m, g, ag)
	a = m.M
	aT = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == aT))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == aT))
	*I(p.Add(a, v(u(e))+4)) = bK
	aU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == aU))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(f == aU))
	goto e
x:
	bH = Fn29628(m, g, ag)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = bH
	bI = Fn29628(m, f, af)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = bI
	aR = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(f != aR))
	aS = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != aS))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(g != aS))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(g != aR))
	goto e
D:
	aW = 3
	goto E
F:
	aX = aW
	goto G
y:
	de = *J(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = de
	df = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, v(u(c))+16)) = df
	bS = i(*B(p.Add(a, v(u(e))+11)))
	if bS != 1 {
		goto H
	}
	a4 = c + 16
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if bT != 0 {
		goto I
	}
	bU = *I(p.Add(a, v(u(l1))+12))
	Fn30269(m, l1, bU, l1+16)
	a = m.M
	bV = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bV)
I:
	bW = *I(p.Add(a, v(u(l1))+16))
	aj = bW + -24
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	al = 0
	bX = m.G0
	n = bX - 16
	m.G0 = n
	bY = Fn29296(m, ak, L)
	a = m.M
	if bY != 0 {
		N = al
		goto f
	}
	bZ = Fn29296(m, ak, aj)
	a = m.M
	if bZ != 0 {
		N = al
		goto f
	}
	b0 = Fn29296(m, L, aj)
	a = m.M
	if b0 != 0 {
		N = al
		goto f
	}
	dy = Fn30095(m, L, ak, a4)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = dy
	dz = Fn30095(m, L, aj, a4)
	a = m.M
	*D(p.Add(a, u(n))) = dz
	b1 = Fn30049(m, n+8, n)
	a = m.M
	N = b1
f:
	m.G0 = n + 16
	a5 = 16
	a6 = c + a5
	O = *I(p.Add(a, v(u(l1))+8))
	am = *I(p.Add(a, v(u(l1))+12))
	an = *I(p.Add(a, v(u(l0))+12))
	ao = 0
	b2 = m.G0
	o = b2 - a5
	m.G0 = o
	b3 = Fn29296(m, an, O)
	a = m.M
	if b3 != 0 {
		P = ao
		goto g
	}
	b4 = Fn29296(m, an, am)
	a = m.M
	if b4 != 0 {
		P = ao
		goto g
	}
	b5 = Fn29296(m, O, am)
	a = m.M
	if b5 != 0 {
		P = ao
		goto g
	}
	dA = Fn30095(m, O, an, a6)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = dA
	dB = Fn30095(m, O, am, a6)
	a = m.M
	*D(p.Add(a, u(o))) = dB
	b6 = Fn30049(m, o+8, o)
	a = m.M
	P = b6
g:
	m.G0 = o + 16
	a7 = c + 16
	Q = *I(p.Add(a, v(u(l1))+8))
	ap = *I(p.Add(a, v(u(l1))+12))
	b7 = i(*B(p.Add(a, v(u(l1))+32)))
	if b7 != 0 {
		goto J
	}
	b8 = *I(p.Add(a, v(u(l1))+12))
	Fn30269(m, l1, b8, l1+16)
	a = m.M
	b9 = 1
	*B(p.Add(a, v(u(l1))+32)) = b(b9)
J:
	ca = *I(p.Add(a, v(u(l1))+16))
	aq = ca + -24
	ar = 0
	cb = m.G0
	q = cb - 16
	m.G0 = q
	cc = Fn29296(m, aq, Q)
	a = m.M
	if cc != 0 {
		R = ar
		goto h
	}
	cd = Fn29296(m, aq, ap)
	a = m.M
	if cd != 0 {
		R = ar
		goto h
	}
	ce = Fn29296(m, Q, ap)
	a = m.M
	if ce != 0 {
		R = ar
		goto h
	}
	dC = Fn30095(m, Q, aq, a7)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = dC
	dD = Fn30095(m, Q, ap, a7)
	a = m.M
	*D(p.Add(a, u(q))) = dD
	cf = Fn30049(m, q+8, q)
	a = m.M
	R = cf
h:
	m.G0 = q + 16
	au = N
	U = P
	ba = 3
	av = R
K:
	E = c + 8
	if au != 0 {
		goto p
	}
	if U != av {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 17179869188
c:
	cl = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+64)) = cl
	cm = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+128)) = cm
	*I(p.Add(a, v(u(c))+4)) = ba
	s = c + 32
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4))) = cn
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4)))
	co = base.B2i32(bb != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 92, 1))) = b(co)
	if bb != 3 {
		goto L
	}
	*I(p.Add(a, v(u(s))+32)) = 4
L:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 96, 4)))
	switch cp + -2 {
	case 0:
		goto M
	case 1:
		bc = 4
		goto q
	default:
	}
N:
	goto B
z:
	a3 = 3
	goto A
H:
	S = 0
	a8 = 16
	a9 = c + a8
	T = *I(p.Add(a, v(u(l1))+8))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	cg = m.G0
	r = cg - a8
	m.G0 = r
	ch = Fn29296(m, at, T)
	a = m.M
	if ch != 0 {
		C = S
		goto i
	}
	ci = Fn29296(m, at, as)
	a = m.M
	if ci != 0 {
		C = S
		goto i
	}
	cj = Fn29296(m, T, as)
	a = m.M
	if cj != 0 {
		C = S
		goto i
	}
	dE = Fn30095(m, T, at, a9)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = dE
	dF = Fn30095(m, T, as, a9)
	a = m.M
	*D(p.Add(a, u(r))) = dF
	ck = Fn30049(m, r+8, r)
	a = m.M
	C = ck
i:
	m.G0 = r + 16
	au = C
	U = C
	ba = 4
	av = S
	goto K
p:
	if av*U == -1 {
		goto O
	}
	if au == -1 {
		goto P
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 8589934593
	goto c
O:
	if U == -1 {
		goto Q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 8589934593
	goto c
P:
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 4294967298
	goto c
Q:
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 4294967298
	goto c
q:
	*I(p.Add(a, v(u(s))+96)) = bc
	goto N
M:
	bc = 1
	goto q
n:
	return 0
o:
	base.MemoryCopy(m, c+32, l2, i(168))
	cy = *I(p.Add(a, u(k)))
	if u(cy) < 2 {
		goto R
	}
	aw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 1))) = b(aw)
	if ai&aw != 0 {
		goto S
	}
	be = aw
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = be
U:
	aL = base.B2i32(K != 1)
	bn = l3 + aL<<4
	dq = *J(p.Add(a, base.MemoryEA(m, v(u(bn+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = dq
	z = l3 + aL*56
	bo = 104
	dr = *J(p.Add(a, base.MemoryEA(m, v(u(z+bo)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = dr
	ds = *J(p.Add(a, base.MemoryEA(m, v(u(z+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bo)), 0, 8))) = ds
	dt = *J(p.Add(a, base.MemoryEA(m, v(u(z+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = dt
	du = *J(p.Add(a, base.MemoryEA(m, v(u(z+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = du
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = 0
	*I(p.Add(a, v(u(c))+120)) = 2
	dv = *J(p.Add(a, base.MemoryEA(m, v(u(bn)), 64, 8)))
	*J(p.Add(a, v(u(c))+32)) = dv
	dw = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 96, 8)))
	*J(p.Add(a, v(u(c))+88)) = dw
	dx = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 120, 8)))
	*J(p.Add(a, v(u(c))+152)) = dx
	if K != 1 {
		goto V
	}
	bp = c + 211
W:
	db = i(*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 1))))
	bq = 3
	*I(p.Add(a, v(u(c))+64)) = bq
	if db&1 != 0 {
		goto X
	}
	br = 4
Y:
	*I(p.Add(a, v(u(c))+48)) = br
	dc = Fn38401(m, l5, c+32)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto n
	}
	h = F | (aL&ai ^ 1)
	goto a
C:
	cw = i(*B(p.Add(a, v(u(e))+9)))
	if cw != 1 {
		h = A
		goto a
	}
	cx = i(*B(p.Add(a, v(u(e))+10)))
	if cx&1 != 0 {
		h = A
		goto a
	}
	goto o
R:
	do = *J(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = do
	dp = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = dp
	cz = i(*B(p.Add(a, v(u(e))+11)))
	if cz != 1 {
		goto Z
	}
	bf = c + 16
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if cA != 0 {
		goto aa
	}
	cB = *I(p.Add(a, v(u(l1))+12))
	Fn30269(m, l1, cB, l1+16)
	a = m.M
	cC = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cC)
aa:
	cD = *I(p.Add(a, v(u(l1))+16))
	ax = cD + -24
	ay = *I(p.Add(a, v(u(l0))+8))
	az = 0
	cE = m.G0
	t = cE - 16
	m.G0 = t
	cF = Fn29296(m, ay, V)
	a = m.M
	if cF != 0 {
		W = az
		goto j
	}
	cG = Fn29296(m, ay, ax)
	a = m.M
	if cG != 0 {
		W = az
		goto j
	}
	cH = Fn29296(m, V, ax)
	a = m.M
	if cH != 0 {
		W = az
		goto j
	}
	dG = Fn30095(m, V, ay, bf)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = dG
	dH = Fn30095(m, V, ax, bf)
	a = m.M
	*D(p.Add(a, u(t))) = dH
	cI = Fn30049(m, t+8, t)
	a = m.M
	W = cI
j:
	m.G0 = t + 16
	bg = 16
	bh = c + bg
	X = *I(p.Add(a, v(u(l1))+8))
	aA = *I(p.Add(a, v(u(l1))+12))
	aB = *I(p.Add(a, v(u(l0))+8))
	aC = 0
	cJ = m.G0
	w = cJ - bg
	m.G0 = w
	cK = Fn29296(m, aB, X)
	a = m.M
	if cK != 0 {
		Y = aC
		goto k
	}
	cL = Fn29296(m, aB, aA)
	a = m.M
	if cL != 0 {
		Y = aC
		goto k
	}
	cM = Fn29296(m, X, aA)
	a = m.M
	if cM != 0 {
		Y = aC
		goto k
	}
	dI = Fn30095(m, X, aB, bh)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = dI
	dJ = Fn30095(m, X, aA, bh)
	a = m.M
	*D(p.Add(a, u(w))) = dJ
	cN = Fn30049(m, w+8, w)
	a = m.M
	Y = cN
k:
	m.G0 = w + 16
	bi = c + 16
	Z = *I(p.Add(a, v(u(l1))+8))
	aD = *I(p.Add(a, v(u(l1))+12))
	cO = i(*B(p.Add(a, v(u(l1))+32)))
	if cO != 0 {
		goto ab
	}
	cP = *I(p.Add(a, v(u(l1))+12))
	Fn30269(m, l1, cP, l1+16)
	a = m.M
	cQ = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cQ)
ab:
	cR = *I(p.Add(a, v(u(l1))+16))
	aE = cR + -24
	aF = 0
	cS = m.G0
	x = cS - 16
	m.G0 = x
	cT = Fn29296(m, aE, Z)
	a = m.M
	if cT != 0 {
		aa = aF
		goto l
	}
	cU = Fn29296(m, aE, aD)
	a = m.M
	if cU != 0 {
		aa = aF
		goto l
	}
	cV = Fn29296(m, Z, aD)
	a = m.M
	if cV != 0 {
		aa = aF
		goto l
	}
	dK = Fn30095(m, Z, aE, bi)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = dK
	dL = Fn30095(m, Z, aD, bi)
	a = m.M
	*D(p.Add(a, u(x))) = dL
	cW = Fn30049(m, x+8, x)
	a = m.M
	aa = cW
l:
	m.G0 = x + 16
	ad = Y
	aI = aa
	aJ = W
ac:
	H = c + 8
	if aJ != 0 {
		goto r
	}
	if ad != aI {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 17179869188
d:
	c2 = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = c2
	c3 = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = c3
	*I(p.Add(a, v(u(c))+4)) = 0
	l = c + 32
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	if u(aK+-1) < 2 {
		goto ad
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	if 1 < u(c4+-1) {
		goto ae
	}
ad:
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(l))+16)) = c5
ae:
	c6 = base.B2i32(aK != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 92, 1))) = b(c6)
	if aK != 3 {
		goto af
	}
	*I(p.Add(a, v(u(l))+32)) = 4
af:
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	switch c7 + -2 {
	case 0:
		goto ag
	case 1:
		bl = 4
		goto s
	default:
	}
ah:
	c8 = *I(p.Add(a, v(u(c))+64))
	bm = 4
	c9 = *I(p.Add(a, v(u(c))+128))
	da = base.B2i32(c8 == bm) & base.B2i32(c9 == bm)
	*B(p.Add(a, v(u(c))+124)) = b(da)
	goto U
S:
	be = 4
	goto T
Z:
	ab = 0
	bj = 16
	bk = c + bj
	ac = *I(p.Add(a, v(u(l1))+8))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aH = *I(p.Add(a, v(u(l0))+8))
	cX = m.G0
	y = cX - bj
	m.G0 = y
	cY = Fn29296(m, aH, ac)
	a = m.M
	if cY != 0 {
		G = ab
		goto m
	}
	cZ = Fn29296(m, aH, aG)
	a = m.M
	if cZ != 0 {
		G = ab
		goto m
	}
	c0 = Fn29296(m, ac, aG)
	a = m.M
	if c0 != 0 {
		G = ab
		goto m
	}
	dM = Fn30095(m, ac, aH, bk)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = dM
	dN = Fn30095(m, ac, aG, bk)
	a = m.M
	*D(p.Add(a, u(y))) = dN
	c1 = Fn30049(m, y+8, y)
	a = m.M
	G = c1
m:
	m.G0 = y + 16
	ad = G
	aI = ab
	aJ = G
	goto ac
r:
	if aI*ad == -1 {
		goto ai
	}
	if aJ == -1 {
		goto aj
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 8589934593
	goto d
ai:
	if ad == -1 {
		goto ak
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 8589934593
	goto d
aj:
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 4294967298
	goto d
ak:
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 4294967298
	goto d
s:
	*I(p.Add(a, v(u(l))+96)) = bl
	goto ah
ag:
	bl = 1
	goto s
V:
	bp = c + 223
	goto W
X:
	br = bq
	goto Y
}
func Fn38927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ae, bs, c, K, aN, bt, bu, bv, bw, A, e, bx, by, k, aO, af i
	var ag, g, f, bz, bA, bB, bC, bD, bE, aP, bF, bG, aQ, bH, bI, aR i
	var aS, bJ, bK, aT, aU, aV, ah, bL, aW, aX, ai, aY, bM, bN, bO, aZ i
	var bP, bQ, a0, a1, a2, bR, a3, bS, a4, L, bT, bU, bV, bW, aj, ak i
	var al, bX, n, bY, bZ, b0, b1, N, a5, a6, O, am, an, ao, b2, o i
	var b3, b4, b5, b6, P, a7, Q, ap, b7, b8, b9, ca, aq, ar, cb, q i
	var cc, cd, ce, cf, R, S, a8, a9, T, as, at, cg, r, ch, ci, cj i
	var ck, C, au, U, ba, av, E, cl, cm, s, cn, bb, co, cp, bc, bd i
	var cq, cr, cs, F, ct, cu, cv, cw, cx, cy, aw, be, cz, bf, V, cA i
	var cB, cC, cD, ax, ay, az, cE, t, cF, cG, cH, cI, W, bg, bh, X i
	var aA, aB, aC, cJ, w, cK, cL, cM, cN, Y, bi, Z, aD, cO, cP, cQ i
	var cR, aE, aF, cS, x, cT, cU, cV, cW, aa, ab, bj, bk, ac, aG, aH i
	var cX, y, cY, cZ, c0, c1, G, ad, aI, aJ, H, c2, c3, l, aK, c4 i
	var c5, c6, c7, bl, c8, bm, c9, da, aL, bn, z, bo, bp, db, bq, br i
	var dc, dd, h i
	var aM, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds j
	var dt, du, dv, dw, dx j
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN d
	_, _ = cr, dc
	ae = 0
	bs = m.G0
	c = bs - 224
	m.G0 = c
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4)))
	if K == ae {
		h = ae
		goto a
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 80, 1))))
	if bt != 1 {
		goto t
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bv = *I(p.Add(a, v(u(aN))+56))
	if bu == bv {
		goto u
	}
t:
	bw = Fn30044(m, l0)
	a = m.M
	if base.B2i32(bw == 2) == 0 {
		h = ae
		goto a
	}
u:
	A = 0
	e = c + 200
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	k = l3 + 56
	aO = Fn30044(m, l0)
	a = m.M
	af = base.B2i32(aO == 2)
	ag = 0
	aM = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aM
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = aM
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = aM
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 192, 4)))
	f = *I(p.Add(a, v(u(k))+188))
	bz = *I(p.Add(a, v(u(k))+164))
	bA = *I(p.Add(a, v(u(k))+168))
	if bz|bA != 0 {
		goto v
	}
	bB = *I(p.Add(a, u(k)))
	if bB != 2 {
		goto w
	}
	*I(p.Add(a, u(e))) = 2
	bC = i(*B(p.Add(a, v(u(k))+153)))
	if bC != 0 {
		goto x
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	bD = Fn29628(m, f, af)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = bD
	bE = Fn29628(m, g, ag)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = bE
	aP = l3 + 64
	bF = Fn30018(m, bx, aP)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(bF)
	bG = Fn30018(m, by, aP)
	a = m.M
	aQ = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(g != aQ))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != aQ))
	*B(p.Add(a, v(u(e))+10)) = b(bG)
e:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 209, 1))))
	aY = *I(p.Add(a, u(l0)))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 80, 1))))
	if bM != 1 {
		F = 0
		goto b
	}
	bN = *I(p.Add(a, v(u(l0))+4))
	bO = *I(p.Add(a, v(u(aY))+56))
	if bN != bO {
		F = 0
		goto b
	}
	aZ = 0
	bP = i(*B(p.Add(a, v(u(e))+8)))
	if bP&1 == aZ {
		F = aZ
		goto b
	}
	bQ = i(*B(p.Add(a, v(u(e))+10)))
	if bQ&1 != 0 {
		F = 0
		goto b
	}
	base.MemoryCopy(m, c+32, l2, i(168))
	a0 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = a0
	a1 = 1
	*I(p.Add(a, v(u(c))+120)) = a1
	if ai&a1 == a0 {
		goto y
	}
	*I(p.Add(a, v(u(c))+128)) = 1
	a2 = 4
	*I(p.Add(a, v(u(c))+64)) = a2
	bR = i(*B(p.Add(a, v(u(e))+11)))
	if bR != 0 {
		goto z
	}
	a3 = a2
A:
	*I(p.Add(a, v(u(c))+48)) = a3
B:
	dg = *J(p.Add(a, base.MemoryEA(m, v(u(l3+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = dg
	bd = 104
	dh = *J(p.Add(a, base.MemoryEA(m, v(u(l3+bd)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = dh
	di = *J(p.Add(a, base.MemoryEA(m, v(u(l3+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bd)), 0, 8))) = di
	dj = *J(p.Add(a, base.MemoryEA(m, v(u(l3+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = dj
	dk = *J(p.Add(a, base.MemoryEA(m, v(u(l3+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = dk
	cq = 0
	*B(p.Add(a, v(u(c))+124)) = b(cq)
	dl = *J(p.Add(a, v(u(l3))+64))
	*J(p.Add(a, v(u(c))+32)) = dl
	dm = *J(p.Add(a, v(u(l3))+96))
	*J(p.Add(a, v(u(c))+88)) = dm
	dn = *J(p.Add(a, v(u(l3))+120))
	*J(p.Add(a, v(u(c))+152)) = dn
	cr = Fn38931(m, l5, c+32)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto n
	}
	F = 1
b:
	ct = Fn30044(m, l0)
	a = m.M
	if base.B2i32(ct == 2) == 0 {
		h = A
		goto a
	}
	if K == 1 {
		goto C
	}
	cu = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if cu != 1 {
		h = A
		goto a
	}
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if cv&1 == 0 {
		goto o
	}
	h = A
a:
	m.G0 = c + 224
	return h
v:
	aV = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == aV))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == aV))
	ah = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == ah))
	bL = base.B2i32(f == ah)
	*B(p.Add(a, v(u(e))+9)) = b(bL)
	*I(p.Add(a, v(u(e))+4)) = 1
	if f == ah {
		goto D
	}
	aW = 1
E:
	if aO == 2 {
		goto F
	}
	aX = 1
G:
	*I(p.Add(a, u(e))) = aX
	goto e
w:
	bJ = Fn29628(m, f, af)
	a = m.M
	*I(p.Add(a, u(e))) = bJ
	bK = Fn29628(m, g, ag)
	a = m.M
	aT = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == aT))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == aT))
	*I(p.Add(a, v(u(e))+4)) = bK
	aU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == aU))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(f == aU))
	goto e
x:
	bH = Fn29628(m, g, ag)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = bH
	bI = Fn29628(m, f, af)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = bI
	aR = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(f != aR))
	aS = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != aS))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(g != aS))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(g != aR))
	goto e
D:
	aW = 3
	goto E
F:
	aX = aW
	goto G
y:
	de = *J(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = de
	df = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, v(u(c))+16)) = df
	bS = i(*B(p.Add(a, v(u(e))+11)))
	if bS != 1 {
		goto H
	}
	a4 = c + 16
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if bT != 0 {
		goto I
	}
	bU = *I(p.Add(a, v(u(l1))+12))
	Fn30269(m, l1, bU, l1+16)
	a = m.M
	bV = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bV)
I:
	bW = *I(p.Add(a, v(u(l1))+16))
	aj = bW + -24
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	al = 0
	bX = m.G0
	n = bX - 16
	m.G0 = n
	bY = Fn29296(m, ak, L)
	a = m.M
	if bY != 0 {
		N = al
		goto f
	}
	bZ = Fn29296(m, ak, aj)
	a = m.M
	if bZ != 0 {
		N = al
		goto f
	}
	b0 = Fn29296(m, L, aj)
	a = m.M
	if b0 != 0 {
		N = al
		goto f
	}
	dy = Fn30095(m, L, ak, a4)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = dy
	dz = Fn30095(m, L, aj, a4)
	a = m.M
	*D(p.Add(a, u(n))) = dz
	b1 = Fn30049(m, n+8, n)
	a = m.M
	N = b1
f:
	m.G0 = n + 16
	a5 = 16
	a6 = c + a5
	O = *I(p.Add(a, v(u(l1))+8))
	am = *I(p.Add(a, v(u(l1))+12))
	an = *I(p.Add(a, v(u(l0))+12))
	ao = 0
	b2 = m.G0
	o = b2 - a5
	m.G0 = o
	b3 = Fn29296(m, an, O)
	a = m.M
	if b3 != 0 {
		P = ao
		goto g
	}
	b4 = Fn29296(m, an, am)
	a = m.M
	if b4 != 0 {
		P = ao
		goto g
	}
	b5 = Fn29296(m, O, am)
	a = m.M
	if b5 != 0 {
		P = ao
		goto g
	}
	dA = Fn30095(m, O, an, a6)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = dA
	dB = Fn30095(m, O, am, a6)
	a = m.M
	*D(p.Add(a, u(o))) = dB
	b6 = Fn30049(m, o+8, o)
	a = m.M
	P = b6
g:
	m.G0 = o + 16
	a7 = c + 16
	Q = *I(p.Add(a, v(u(l1))+8))
	ap = *I(p.Add(a, v(u(l1))+12))
	b7 = i(*B(p.Add(a, v(u(l1))+32)))
	if b7 != 0 {
		goto J
	}
	b8 = *I(p.Add(a, v(u(l1))+12))
	Fn30269(m, l1, b8, l1+16)
	a = m.M
	b9 = 1
	*B(p.Add(a, v(u(l1))+32)) = b(b9)
J:
	ca = *I(p.Add(a, v(u(l1))+16))
	aq = ca + -24
	ar = 0
	cb = m.G0
	q = cb - 16
	m.G0 = q
	cc = Fn29296(m, aq, Q)
	a = m.M
	if cc != 0 {
		R = ar
		goto h
	}
	cd = Fn29296(m, aq, ap)
	a = m.M
	if cd != 0 {
		R = ar
		goto h
	}
	ce = Fn29296(m, Q, ap)
	a = m.M
	if ce != 0 {
		R = ar
		goto h
	}
	dC = Fn30095(m, Q, aq, a7)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = dC
	dD = Fn30095(m, Q, ap, a7)
	a = m.M
	*D(p.Add(a, u(q))) = dD
	cf = Fn30049(m, q+8, q)
	a = m.M
	R = cf
h:
	m.G0 = q + 16
	au = N
	U = P
	ba = 3
	av = R
K:
	E = c + 8
	if au != 0 {
		goto p
	}
	if U != av {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 17179869188
c:
	cl = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+64)) = cl
	cm = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+128)) = cm
	*I(p.Add(a, v(u(c))+4)) = ba
	s = c + 32
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4))) = cn
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4)))
	co = base.B2i32(bb != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 92, 1))) = b(co)
	if bb != 3 {
		goto L
	}
	*I(p.Add(a, v(u(s))+32)) = 4
L:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 96, 4)))
	switch cp + -2 {
	case 0:
		goto M
	case 1:
		bc = 4
		goto q
	default:
	}
N:
	goto B
z:
	a3 = 3
	goto A
H:
	S = 0
	a8 = 16
	a9 = c + a8
	T = *I(p.Add(a, v(u(l1))+8))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	cg = m.G0
	r = cg - a8
	m.G0 = r
	ch = Fn29296(m, at, T)
	a = m.M
	if ch != 0 {
		C = S
		goto i
	}
	ci = Fn29296(m, at, as)
	a = m.M
	if ci != 0 {
		C = S
		goto i
	}
	cj = Fn29296(m, T, as)
	a = m.M
	if cj != 0 {
		C = S
		goto i
	}
	dE = Fn30095(m, T, at, a9)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = dE
	dF = Fn30095(m, T, as, a9)
	a = m.M
	*D(p.Add(a, u(r))) = dF
	ck = Fn30049(m, r+8, r)
	a = m.M
	C = ck
i:
	m.G0 = r + 16
	au = C
	U = C
	ba = 4
	av = S
	goto K
p:
	if av*U == -1 {
		goto O
	}
	if au == -1 {
		goto P
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 8589934593
	goto c
O:
	if U == -1 {
		goto Q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 8589934593
	goto c
P:
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 4294967298
	goto c
Q:
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 4294967298
	goto c
q:
	*I(p.Add(a, v(u(s))+96)) = bc
	goto N
M:
	bc = 1
	goto q
n:
	return 0
o:
	base.MemoryCopy(m, c+32, l2, i(168))
	cy = *I(p.Add(a, u(k)))
	if u(cy) < 2 {
		goto R
	}
	aw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 1))) = b(aw)
	if ai&aw != 0 {
		goto S
	}
	be = aw
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = be
U:
	aL = base.B2i32(K != 1)
	bn = l3 + aL<<4
	dq = *J(p.Add(a, base.MemoryEA(m, v(u(bn+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = dq
	z = l3 + aL*56
	bo = 104
	dr = *J(p.Add(a, base.MemoryEA(m, v(u(z+bo)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = dr
	ds = *J(p.Add(a, base.MemoryEA(m, v(u(z+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bo)), 0, 8))) = ds
	dt = *J(p.Add(a, base.MemoryEA(m, v(u(z+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = dt
	du = *J(p.Add(a, base.MemoryEA(m, v(u(z+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = du
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = 0
	*I(p.Add(a, v(u(c))+120)) = 2
	dv = *J(p.Add(a, base.MemoryEA(m, v(u(bn)), 64, 8)))
	*J(p.Add(a, v(u(c))+32)) = dv
	dw = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 96, 8)))
	*J(p.Add(a, v(u(c))+88)) = dw
	dx = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 120, 8)))
	*J(p.Add(a, v(u(c))+152)) = dx
	if K != 1 {
		goto V
	}
	bp = c + 211
W:
	db = i(*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 1))))
	bq = 3
	*I(p.Add(a, v(u(c))+64)) = bq
	if db&1 != 0 {
		goto X
	}
	br = 4
Y:
	*I(p.Add(a, v(u(c))+48)) = br
	dc = Fn38931(m, l5, c+32)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto n
	}
	h = F | (aL&ai ^ 1)
	goto a
C:
	cw = i(*B(p.Add(a, v(u(e))+9)))
	if cw != 1 {
		h = A
		goto a
	}
	cx = i(*B(p.Add(a, v(u(e))+10)))
	if cx&1 != 0 {
		h = A
		goto a
	}
	goto o
R:
	do = *J(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = do
	dp = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = dp
	cz = i(*B(p.Add(a, v(u(e))+11)))
	if cz != 1 {
		goto Z
	}
	bf = c + 16
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if cA != 0 {
		goto aa
	}
	cB = *I(p.Add(a, v(u(l1))+12))
	Fn30269(m, l1, cB, l1+16)
	a = m.M
	cC = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cC)
aa:
	cD = *I(p.Add(a, v(u(l1))+16))
	ax = cD + -24
	ay = *I(p.Add(a, v(u(l0))+8))
	az = 0
	cE = m.G0
	t = cE - 16
	m.G0 = t
	cF = Fn29296(m, ay, V)
	a = m.M
	if cF != 0 {
		W = az
		goto j
	}
	cG = Fn29296(m, ay, ax)
	a = m.M
	if cG != 0 {
		W = az
		goto j
	}
	cH = Fn29296(m, V, ax)
	a = m.M
	if cH != 0 {
		W = az
		goto j
	}
	dG = Fn30095(m, V, ay, bf)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = dG
	dH = Fn30095(m, V, ax, bf)
	a = m.M
	*D(p.Add(a, u(t))) = dH
	cI = Fn30049(m, t+8, t)
	a = m.M
	W = cI
j:
	m.G0 = t + 16
	bg = 16
	bh = c + bg
	X = *I(p.Add(a, v(u(l1))+8))
	aA = *I(p.Add(a, v(u(l1))+12))
	aB = *I(p.Add(a, v(u(l0))+8))
	aC = 0
	cJ = m.G0
	w = cJ - bg
	m.G0 = w
	cK = Fn29296(m, aB, X)
	a = m.M
	if cK != 0 {
		Y = aC
		goto k
	}
	cL = Fn29296(m, aB, aA)
	a = m.M
	if cL != 0 {
		Y = aC
		goto k
	}
	cM = Fn29296(m, X, aA)
	a = m.M
	if cM != 0 {
		Y = aC
		goto k
	}
	dI = Fn30095(m, X, aB, bh)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = dI
	dJ = Fn30095(m, X, aA, bh)
	a = m.M
	*D(p.Add(a, u(w))) = dJ
	cN = Fn30049(m, w+8, w)
	a = m.M
	Y = cN
k:
	m.G0 = w + 16
	bi = c + 16
	Z = *I(p.Add(a, v(u(l1))+8))
	aD = *I(p.Add(a, v(u(l1))+12))
	cO = i(*B(p.Add(a, v(u(l1))+32)))
	if cO != 0 {
		goto ab
	}
	cP = *I(p.Add(a, v(u(l1))+12))
	Fn30269(m, l1, cP, l1+16)
	a = m.M
	cQ = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cQ)
ab:
	cR = *I(p.Add(a, v(u(l1))+16))
	aE = cR + -24
	aF = 0
	cS = m.G0
	x = cS - 16
	m.G0 = x
	cT = Fn29296(m, aE, Z)
	a = m.M
	if cT != 0 {
		aa = aF
		goto l
	}
	cU = Fn29296(m, aE, aD)
	a = m.M
	if cU != 0 {
		aa = aF
		goto l
	}
	cV = Fn29296(m, Z, aD)
	a = m.M
	if cV != 0 {
		aa = aF
		goto l
	}
	dK = Fn30095(m, Z, aE, bi)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = dK
	dL = Fn30095(m, Z, aD, bi)
	a = m.M
	*D(p.Add(a, u(x))) = dL
	cW = Fn30049(m, x+8, x)
	a = m.M
	aa = cW
l:
	m.G0 = x + 16
	ad = Y
	aI = aa
	aJ = W
ac:
	H = c + 8
	if aJ != 0 {
		goto r
	}
	if ad != aI {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 17179869188
d:
	c2 = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = c2
	c3 = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = c3
	*I(p.Add(a, v(u(c))+4)) = 0
	l = c + 32
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	if u(aK+-1) < 2 {
		goto ad
	}
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	if 1 < u(c4+-1) {
		goto ae
	}
ad:
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(l))+16)) = c5
ae:
	c6 = base.B2i32(aK != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 92, 1))) = b(c6)
	if aK != 3 {
		goto af
	}
	*I(p.Add(a, v(u(l))+32)) = 4
af:
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	switch c7 + -2 {
	case 0:
		goto ag
	case 1:
		bl = 4
		goto s
	default:
	}
ah:
	c8 = *I(p.Add(a, v(u(c))+64))
	bm = 4
	c9 = *I(p.Add(a, v(u(c))+128))
	da = base.B2i32(c8 == bm) & base.B2i32(c9 == bm)
	*B(p.Add(a, v(u(c))+124)) = b(da)
	goto U
S:
	be = 4
	goto T
Z:
	ab = 0
	bj = 16
	bk = c + bj
	ac = *I(p.Add(a, v(u(l1))+8))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aH = *I(p.Add(a, v(u(l0))+8))
	cX = m.G0
	y = cX - bj
	m.G0 = y
	cY = Fn29296(m, aH, ac)
	a = m.M
	if cY != 0 {
		G = ab
		goto m
	}
	cZ = Fn29296(m, aH, aG)
	a = m.M
	if cZ != 0 {
		G = ab
		goto m
	}
	c0 = Fn29296(m, ac, aG)
	a = m.M
	if c0 != 0 {
		G = ab
		goto m
	}
	dM = Fn30095(m, ac, aH, bk)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = dM
	dN = Fn30095(m, ac, aG, bk)
	a = m.M
	*D(p.Add(a, u(y))) = dN
	c1 = Fn30049(m, y+8, y)
	a = m.M
	G = c1
m:
	m.G0 = y + 16
	ad = G
	aI = ab
	aJ = G
	goto ac
r:
	if aI*ad == -1 {
		goto ai
	}
	if aJ == -1 {
		goto aj
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 8589934593
	goto d
ai:
	if ad == -1 {
		goto ak
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 8589934593
	goto d
aj:
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 4294967298
	goto d
ak:
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 4294967298
	goto d
s:
	*I(p.Add(a, v(u(l))+96)) = bl
	goto ah
ag:
	bl = 1
	goto s
V:
	bp = c + 223
	goto W
X:
	br = bq
	goto Y
}
func Fn39053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ae, bq, c, K, aN, br, bs, bt, bu, A, e, bv, bw, k, aO, af i
	var ag, g, f, bx, by, bz, bA, bB, bC, aP, bD, bE, aQ, bF, bG, aR i
	var aS, bH, bI, aT, aU, aV, ah, bJ, aW, aX, ai, aY, bK, bL, bM, aZ i
	var bN, bO, a0, a1, a2, bP, a3, bQ, a4, L, bR, bS, bT, bU, aj, ak i
	var al, bV, n, bW, bX, bY, bZ, N, a5, O, am, an, ao, b0, o, b1 i
	var b2, b3, b4, P, a6, Q, ap, b5, b6, b7, b8, aq, ar, b9, q, ca i
	var cb, cc, cd, R, S, a7, T, as, at, ce, r, cf, cg, ch, ci, C i
	var au, U, a8, av, E, cj, ck, s, cl, a9, cm, cn, ba, bb, co, cp i
	var cq, F, cr, cs, ct, cu, cv, cw, aw, bc, cx, bd, V, cy, cz, cA i
	var cB, ax, ay, az, cC, t, cD, cE, cF, cG, W, be, X, aA, aB, aC i
	var cH, w, cI, cJ, cK, cL, Y, bf, Z, aD, cM, cN, cO, cP, aE, aF i
	var cQ, x, cR, cS, cT, cU, aa, ab, bg, ac, aG, aH, cV, y, cW, cX i
	var cY, cZ, G, ad, aI, aJ, H, c0, c1, l, aK, c2, c3, c4, c5, bh i
	var c6, bi, c7, c8, aL, bj, bk, z, bl, c9, bm, bn, da, db, h, bo i
	var bp i
	var aM, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq j
	var dr, ds, dt, du, dv j
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL d
	_, _ = cp, da
	ae = 0
	bq = m.G0
	c = bq - 224
	m.G0 = c
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4)))
	if K == ae {
		h = ae
		goto a
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 80, 1))))
	if br != 1 {
		goto t
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bt = *I(p.Add(a, v(u(aN))+56))
	if bs == bt {
		goto u
	}
t:
	bu = Fn30044(m, l0)
	a = m.M
	if base.B2i32(bu == 2) == 0 {
		h = ae
		goto a
	}
u:
	A = 0
	e = c + 200
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	k = l3 + 56
	aO = Fn30044(m, l0)
	a = m.M
	af = base.B2i32(aO == 2)
	ag = 0
	aM = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aM
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = aM
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = aM
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 192, 4)))
	f = *I(p.Add(a, v(u(k))+188))
	bx = *I(p.Add(a, v(u(k))+164))
	by = *I(p.Add(a, v(u(k))+168))
	if bx|by != 0 {
		goto v
	}
	bz = *I(p.Add(a, u(k)))
	if bz != 2 {
		goto w
	}
	*I(p.Add(a, u(e))) = 2
	bA = i(*B(p.Add(a, v(u(k))+153)))
	if bA != 0 {
		goto x
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	bB = Fn29628(m, f, af)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = bB
	bC = Fn29628(m, g, ag)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = bC
	aP = l3 + 64
	bD = Fn30018(m, bv, aP)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(bD)
	bE = Fn30018(m, bw, aP)
	a = m.M
	aQ = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(g != aQ))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != aQ))
	*B(p.Add(a, v(u(e))+10)) = b(bE)
e:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 209, 1))))
	aY = *I(p.Add(a, u(l0)))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 80, 1))))
	if bK != 1 {
		F = 0
		goto b
	}
	bL = *I(p.Add(a, v(u(l0))+4))
	bM = *I(p.Add(a, v(u(aY))+56))
	if bL != bM {
		F = 0
		goto b
	}
	aZ = 0
	bN = i(*B(p.Add(a, v(u(e))+8)))
	if bN&1 == aZ {
		F = aZ
		goto b
	}
	bO = i(*B(p.Add(a, v(u(e))+10)))
	if bO&1 != 0 {
		F = 0
		goto b
	}
	base.MemoryCopy(m, c+40, l2, i(160))
	a0 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = a0
	a1 = 1
	*I(p.Add(a, v(u(c))+128)) = a1
	if ai&a1 == a0 {
		goto y
	}
	*I(p.Add(a, v(u(c))+136)) = 1
	a2 = 4
	*I(p.Add(a, v(u(c))+72)) = a2
	bP = i(*B(p.Add(a, v(u(e))+11)))
	if bP != 0 {
		goto z
	}
	a3 = a2
A:
	*I(p.Add(a, v(u(c))+56)) = a3
B:
	de = *J(p.Add(a, base.MemoryEA(m, v(u(l3+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = de
	bb = 104
	df = *J(p.Add(a, base.MemoryEA(m, v(u(l3+bb)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bb)), 0, 8))) = df
	bo = 112
	dg = *J(p.Add(a, base.MemoryEA(m, v(u(l3+bo)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bo)), 0, 8))) = dg
	dh = *J(p.Add(a, base.MemoryEA(m, v(u(l3+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = dh
	di = *J(p.Add(a, base.MemoryEA(m, v(u(l3+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = di
	co = 0
	*B(p.Add(a, v(u(c))+132)) = b(co)
	dj = *J(p.Add(a, v(u(l3))+64))
	*J(p.Add(a, v(u(c))+40)) = dj
	dk = *J(p.Add(a, v(u(l3))+96))
	*J(p.Add(a, v(u(c))+96)) = dk
	dl = *J(p.Add(a, v(u(l3))+120))
	*J(p.Add(a, v(u(c))+160)) = dl
	cp = Fn30000(m, l5, c+40)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto n
	}
	F = 1
b:
	cr = Fn30044(m, l0)
	a = m.M
	if base.B2i32(cr == 2) == 0 {
		h = A
		goto a
	}
	if K == 1 {
		goto C
	}
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if cs != 1 {
		h = A
		goto a
	}
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if ct&1 == 0 {
		goto o
	}
	h = A
a:
	m.G0 = c + 224
	return h
v:
	aV = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == aV))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == aV))
	ah = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == ah))
	bJ = base.B2i32(f == ah)
	*B(p.Add(a, v(u(e))+9)) = b(bJ)
	*I(p.Add(a, v(u(e))+4)) = 1
	if f == ah {
		goto D
	}
	aW = 1
E:
	if aO == 2 {
		goto F
	}
	aX = 1
G:
	*I(p.Add(a, u(e))) = aX
	goto e
w:
	bH = Fn29628(m, f, af)
	a = m.M
	*I(p.Add(a, u(e))) = bH
	bI = Fn29628(m, g, ag)
	a = m.M
	aT = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == aT))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == aT))
	*I(p.Add(a, v(u(e))+4)) = bI
	aU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == aU))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(f == aU))
	goto e
x:
	bF = Fn29628(m, g, ag)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = bF
	bG = Fn29628(m, f, af)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = bG
	aR = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(f != aR))
	aS = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != aS))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(g != aS))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(g != aR))
	goto e
D:
	aW = 3
	goto E
F:
	aX = aW
	goto G
y:
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = dc
	dd = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, v(u(c))+24)) = dd
	bQ = i(*B(p.Add(a, v(u(e))+11)))
	if bQ != 1 {
		goto H
	}
	a4 = c + 24
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if bR != 0 {
		goto I
	}
	bS = *I(p.Add(a, v(u(l1))+12))
	Fn30269(m, l1, bS, l1+16)
	a = m.M
	bT = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bT)
I:
	bU = *I(p.Add(a, v(u(l1))+16))
	aj = bU + -24
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	al = 0
	bV = m.G0
	n = bV - 16
	m.G0 = n
	bW = Fn29296(m, ak, L)
	a = m.M
	if bW != 0 {
		N = al
		goto f
	}
	bX = Fn29296(m, ak, aj)
	a = m.M
	if bX != 0 {
		N = al
		goto f
	}
	bY = Fn29296(m, L, aj)
	a = m.M
	if bY != 0 {
		N = al
		goto f
	}
	dw = Fn30095(m, L, ak, a4)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = dw
	dx = Fn30095(m, L, aj, a4)
	a = m.M
	*D(p.Add(a, u(n))) = dx
	bZ = Fn30049(m, n+8, n)
	a = m.M
	N = bZ
f:
	m.G0 = n + 16
	a5 = c + 24
	O = *I(p.Add(a, v(u(l1))+8))
	am = *I(p.Add(a, v(u(l1))+12))
	an = *I(p.Add(a, v(u(l0))+12))
	ao = 0
	b0 = m.G0
	o = b0 - 16
	m.G0 = o
	b1 = Fn29296(m, an, O)
	a = m.M
	if b1 != 0 {
		P = ao
		goto g
	}
	b2 = Fn29296(m, an, am)
	a = m.M
	if b2 != 0 {
		P = ao
		goto g
	}
	b3 = Fn29296(m, O, am)
	a = m.M
	if b3 != 0 {
		P = ao
		goto g
	}
	dy = Fn30095(m, O, an, a5)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = dy
	dz = Fn30095(m, O, am, a5)
	a = m.M
	*D(p.Add(a, u(o))) = dz
	b4 = Fn30049(m, o+8, o)
	a = m.M
	P = b4
g:
	m.G0 = o + 16
	a6 = c + 24
	Q = *I(p.Add(a, v(u(l1))+8))
	ap = *I(p.Add(a, v(u(l1))+12))
	b5 = i(*B(p.Add(a, v(u(l1))+32)))
	if b5 != 0 {
		goto J
	}
	b6 = *I(p.Add(a, v(u(l1))+12))
	Fn30269(m, l1, b6, l1+16)
	a = m.M
	b7 = 1
	*B(p.Add(a, v(u(l1))+32)) = b(b7)
J:
	b8 = *I(p.Add(a, v(u(l1))+16))
	aq = b8 + -24
	ar = 0
	b9 = m.G0
	q = b9 - 16
	m.G0 = q
	ca = Fn29296(m, aq, Q)
	a = m.M
	if ca != 0 {
		R = ar
		goto h
	}
	cb = Fn29296(m, aq, ap)
	a = m.M
	if cb != 0 {
		R = ar
		goto h
	}
	cc = Fn29296(m, Q, ap)
	a = m.M
	if cc != 0 {
		R = ar
		goto h
	}
	dA = Fn30095(m, Q, aq, a6)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = dA
	dB = Fn30095(m, Q, ap, a6)
	a = m.M
	*D(p.Add(a, u(q))) = dB
	cd = Fn30049(m, q+8, q)
	a = m.M
	R = cd
h:
	m.G0 = q + 16
	au = N
	U = P
	a8 = 3
	av = R
K:
	E = c + 16
	if au != 0 {
		goto p
	}
	if U != av {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 17179869188
c:
	cj = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+72)) = cj
	ck = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+136)) = ck
	*I(p.Add(a, v(u(c))+12)) = a8
	s = c + 40
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4))) = cl
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4)))
	cm = base.B2i32(a9 != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 92, 1))) = b(cm)
	if a9 != 3 {
		goto L
	}
	*I(p.Add(a, v(u(s))+32)) = 4
L:
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 96, 4)))
	switch cn + -2 {
	case 0:
		goto M
	case 1:
		ba = 4
		goto q
	default:
	}
N:
	goto B
z:
	a3 = 3
	goto A
H:
	S = 0
	a7 = c + 24
	T = *I(p.Add(a, v(u(l1))+8))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ce = m.G0
	r = ce - 16
	m.G0 = r
	cf = Fn29296(m, at, T)
	a = m.M
	if cf != 0 {
		C = S
		goto i
	}
	cg = Fn29296(m, at, as)
	a = m.M
	if cg != 0 {
		C = S
		goto i
	}
	ch = Fn29296(m, T, as)
	a = m.M
	if ch != 0 {
		C = S
		goto i
	}
	dC = Fn30095(m, T, at, a7)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = dC
	dD = Fn30095(m, T, as, a7)
	a = m.M
	*D(p.Add(a, u(r))) = dD
	ci = Fn30049(m, r+8, r)
	a = m.M
	C = ci
i:
	m.G0 = r + 16
	au = C
	U = C
	a8 = 4
	av = S
	goto K
p:
	if av*U == -1 {
		goto O
	}
	if au == -1 {
		goto P
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 8589934593
	goto c
O:
	if U == -1 {
		goto Q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 8589934593
	goto c
P:
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 4294967298
	goto c
Q:
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 4294967298
	goto c
q:
	*I(p.Add(a, v(u(s))+96)) = ba
	goto N
M:
	ba = 1
	goto q
n:
	return 0
o:
	base.MemoryCopy(m, c+40, l2, i(160))
	cw = *I(p.Add(a, u(k)))
	if u(cw) < 2 {
		goto R
	}
	aw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 1))) = b(aw)
	if ai&aw != 0 {
		goto S
	}
	bc = aw
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = bc
U:
	aL = base.B2i32(K != 1)
	bj = l3 + aL<<4
	do = *J(p.Add(a, base.MemoryEA(m, v(u(bj+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = do
	bk = 104
	z = l3 + aL*56
	dp = *J(p.Add(a, base.MemoryEA(m, v(u(z+bk)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bk)), 0, 8))) = dp
	bp = 112
	dq = *J(p.Add(a, base.MemoryEA(m, v(u(z+bp)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bp)), 0, 8))) = dq
	dr = *J(p.Add(a, base.MemoryEA(m, v(u(z+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = dr
	ds = *J(p.Add(a, base.MemoryEA(m, v(u(z+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = ds
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = 0
	*I(p.Add(a, v(u(c))+128)) = 2
	dt = *J(p.Add(a, base.MemoryEA(m, v(u(bj)), 64, 8)))
	*J(p.Add(a, v(u(c))+40)) = dt
	du = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 96, 8)))
	*J(p.Add(a, v(u(c))+96)) = du
	dv = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 120, 8)))
	*J(p.Add(a, v(u(c))+160)) = dv
	if K != 1 {
		goto V
	}
	bl = c + 211
W:
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 1))))
	bm = 3
	*I(p.Add(a, v(u(c))+72)) = bm
	if c9&1 != 0 {
		goto X
	}
	bn = 4
Y:
	*I(p.Add(a, v(u(c))+56)) = bn
	da = Fn30000(m, l5, c+40)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto n
	}
	h = F | (aL&ai ^ 1)
	goto a
C:
	cu = i(*B(p.Add(a, v(u(e))+9)))
	if cu != 1 {
		h = A
		goto a
	}
	cv = i(*B(p.Add(a, v(u(e))+10)))
	if cv&1 != 0 {
		h = A
		goto a
	}
	goto o
R:
	dm = *J(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = dm
	dn = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = dn
	cx = i(*B(p.Add(a, v(u(e))+11)))
	if cx != 1 {
		goto Z
	}
	bd = c + 24
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if cy != 0 {
		goto aa
	}
	cz = *I(p.Add(a, v(u(l1))+12))
	Fn30269(m, l1, cz, l1+16)
	a = m.M
	cA = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cA)
aa:
	cB = *I(p.Add(a, v(u(l1))+16))
	ax = cB + -24
	ay = *I(p.Add(a, v(u(l0))+8))
	az = 0
	cC = m.G0
	t = cC - 16
	m.G0 = t
	cD = Fn29296(m, ay, V)
	a = m.M
	if cD != 0 {
		W = az
		goto j
	}
	cE = Fn29296(m, ay, ax)
	a = m.M
	if cE != 0 {
		W = az
		goto j
	}
	cF = Fn29296(m, V, ax)
	a = m.M
	if cF != 0 {
		W = az
		goto j
	}
	dE = Fn30095(m, V, ay, bd)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = dE
	dF = Fn30095(m, V, ax, bd)
	a = m.M
	*D(p.Add(a, u(t))) = dF
	cG = Fn30049(m, t+8, t)
	a = m.M
	W = cG
j:
	m.G0 = t + 16
	be = c + 24
	X = *I(p.Add(a, v(u(l1))+8))
	aA = *I(p.Add(a, v(u(l1))+12))
	aB = *I(p.Add(a, v(u(l0))+8))
	aC = 0
	cH = m.G0
	w = cH - 16
	m.G0 = w
	cI = Fn29296(m, aB, X)
	a = m.M
	if cI != 0 {
		Y = aC
		goto k
	}
	cJ = Fn29296(m, aB, aA)
	a = m.M
	if cJ != 0 {
		Y = aC
		goto k
	}
	cK = Fn29296(m, X, aA)
	a = m.M
	if cK != 0 {
		Y = aC
		goto k
	}
	dG = Fn30095(m, X, aB, be)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = dG
	dH = Fn30095(m, X, aA, be)
	a = m.M
	*D(p.Add(a, u(w))) = dH
	cL = Fn30049(m, w+8, w)
	a = m.M
	Y = cL
k:
	m.G0 = w + 16
	bf = c + 24
	Z = *I(p.Add(a, v(u(l1))+8))
	aD = *I(p.Add(a, v(u(l1))+12))
	cM = i(*B(p.Add(a, v(u(l1))+32)))
	if cM != 0 {
		goto ab
	}
	cN = *I(p.Add(a, v(u(l1))+12))
	Fn30269(m, l1, cN, l1+16)
	a = m.M
	cO = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cO)
ab:
	cP = *I(p.Add(a, v(u(l1))+16))
	aE = cP + -24
	aF = 0
	cQ = m.G0
	x = cQ - 16
	m.G0 = x
	cR = Fn29296(m, aE, Z)
	a = m.M
	if cR != 0 {
		aa = aF
		goto l
	}
	cS = Fn29296(m, aE, aD)
	a = m.M
	if cS != 0 {
		aa = aF
		goto l
	}
	cT = Fn29296(m, Z, aD)
	a = m.M
	if cT != 0 {
		aa = aF
		goto l
	}
	dI = Fn30095(m, Z, aE, bf)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = dI
	dJ = Fn30095(m, Z, aD, bf)
	a = m.M
	*D(p.Add(a, u(x))) = dJ
	cU = Fn30049(m, x+8, x)
	a = m.M
	aa = cU
l:
	m.G0 = x + 16
	ad = Y
	aI = aa
	aJ = W
ac:
	H = c + 16
	if aJ != 0 {
		goto r
	}
	if ad != aI {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 17179869188
d:
	c0 = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = c0
	c1 = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = c1
	*I(p.Add(a, v(u(c))+12)) = 0
	l = c + 40
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	if u(aK+-1) < 2 {
		goto ad
	}
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	if 1 < u(c2+-1) {
		goto ae
	}
ad:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	*I(p.Add(a, v(u(l))+16)) = c3
ae:
	c4 = base.B2i32(aK != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 92, 1))) = b(c4)
	if aK != 3 {
		goto af
	}
	*I(p.Add(a, v(u(l))+32)) = 4
af:
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	switch c5 + -2 {
	case 0:
		goto ag
	case 1:
		bh = 4
		goto s
	default:
	}
ah:
	c6 = *I(p.Add(a, v(u(c))+72))
	bi = 4
	c7 = *I(p.Add(a, v(u(c))+136))
	c8 = base.B2i32(c6 == bi) & base.B2i32(c7 == bi)
	*B(p.Add(a, v(u(c))+132)) = b(c8)
	goto U
S:
	bc = 4
	goto T
Z:
	ab = 0
	bg = c + 24
	ac = *I(p.Add(a, v(u(l1))+8))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aH = *I(p.Add(a, v(u(l0))+8))
	cV = m.G0
	y = cV - 16
	m.G0 = y
	cW = Fn29296(m, aH, ac)
	a = m.M
	if cW != 0 {
		G = ab
		goto m
	}
	cX = Fn29296(m, aH, aG)
	a = m.M
	if cX != 0 {
		G = ab
		goto m
	}
	cY = Fn29296(m, ac, aG)
	a = m.M
	if cY != 0 {
		G = ab
		goto m
	}
	dK = Fn30095(m, ac, aH, bg)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = dK
	dL = Fn30095(m, ac, aG, bg)
	a = m.M
	*D(p.Add(a, u(y))) = dL
	cZ = Fn30049(m, y+8, y)
	a = m.M
	G = cZ
m:
	m.G0 = y + 16
	ad = G
	aI = ab
	aJ = G
	goto ac
r:
	if aI*ad == -1 {
		goto ai
	}
	if aJ == -1 {
		goto aj
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 8589934593
	goto d
ai:
	if ad == -1 {
		goto ak
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 8589934593
	goto d
aj:
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 4294967298
	goto d
ak:
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 4294967298
	goto d
s:
	*I(p.Add(a, v(u(l))+96)) = bh
	goto ah
ag:
	bh = 1
	goto s
V:
	bl = c + 223
	goto W
X:
	bn = bm
	goto Y
}
func Fn39120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var az, c, o, R, e, f, q, S, aA, r, s, aB, T, aC, U, aD i
	var aE, aF, aG, aH, V, aI, aJ, A, C, E, F, W, X, aK, aL, G i
	var Y, g, K, Z, aa, ab, aM, aN, t, aO, aP, L, ac, ad, aQ, aR i
	var aS, ae, N, aT, af, aU, y, aV, ag, aW, aX, aY, aZ, z, a0, a1 i
	var a2, a3, a4, a5, a6, ah, k, O, ai, aj, ak, a7, a8, w, a9, ba i
	var P, al, am, bb, bc, bd, an, Q, be, ao, bf, ap, bg, aq, bh, bi i
	var bj, bk, x, bl, bm, bn, bo, bp, ar, bq, br, bs, bt, bu, bv, bw i
	var as, bx, l, at, au, by, bz, bA, bB, bC, av, bD, bE, aw, bF, bG i
	var ax, bH, bI, ay, bJ, n i
	var bK, bL, bM, bN, bO, bP, bQ, bR d
	var bS, bT j
	_, _ = bp, bu
	az = m.G0
	c = az - 320
	m.G0 = c
	o = 1
	R = 24
	e = l1 + R
	f = l2 + R
	bK = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bL = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bK, bL) != 0 {
		q = o
		goto b
	}
	bM = *D(p.Add(a, u(e)))
	bN = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bM, bN) != 0 {
		q = o
		goto b
	}
	bO = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bP = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(bO, bP) != 0 {
		q = o
		goto b
	}
	bQ = *D(p.Add(a, v(u(e))+8))
	bR = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(bQ, bR) != 0 {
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
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, v(u(l0))+20))
	aB = *I(p.Add(a, v(u(l0))+16))
	T = *I(p.Add(a, v(u(l0))+12))
	aC = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, v(u(l0))+4))
	aD = *I(p.Add(a, u(l0)))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aE != S {
		goto g
	}
	aF = *I(p.Add(a, v(u(l1))+64))
	aG = *I(p.Add(a, v(u(l1))+68))
	if u(aF+1) < u(aG) {
		n = S
		goto a
	}
g:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aH != 1 {
		goto h
	}
	V = 1
	aI = *I(p.Add(a, v(u(l2))+64))
	aJ = *I(p.Add(a, v(u(l2))+68))
	if u(aI+V) < u(aJ) {
		n = V
		goto a
	}
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 4))) = C
	*I(p.Add(a, v(u(c))+312)) = A
	E = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	*I(p.Add(a, v(u(c))+308)) = F
	*I(p.Add(a, v(u(c))+304)) = E
	W = *I(p.Add(a, u(l2)))
	X = *I(p.Add(a, u(l1)))
	aK = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+300)) = aK
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+296)) = aL
	G = 0
	*I(p.Add(a, v(u(c))+292)) = G
	*I(p.Add(a, v(u(c))+288)) = G
	*I(p.Add(a, v(u(c))+284)) = G
	Y = c + 312
	g = c + 292
	K = c + 288
	Z = c + 284
	aa = c + 300
	ab = c + 296
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aN = *I(p.Add(a, v(u(l1))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aM + aN*t
	aO = *I(p.Add(a, u(Y)))
	aP = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = aO + aP*t + t
	L = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = L + t
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = L
	ac = L
i:
	ad = *I(p.Add(a, u(g)))
	aQ = *I(p.Add(a, u(Z)))
	if ad == aQ {
		ae = ac
		goto j
	}
	aR = Fn29510(m, X, ad, l1+t, f, s)
	a = m.M
	if aR != 0 {
		goto k
	}
	aS = *I(p.Add(a, u(K)))
	ae = aS
j:
	*I(p.Add(a, u(g))) = ae
	y = 1
	*B(p.Add(a, v(u(c))+280)) = b(y)
	*I(p.Add(a, v(u(c))+276)) = C
	*I(p.Add(a, v(u(c))+272)) = A
	aV = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+268)) = aV
	Fn29670(m, c+268, y)
	a = m.M
	ag = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+292)) = ag
	*I(p.Add(a, v(u(c))+288)) = ag + 24
	Fn29670(m, c+268, 1)
	a = m.M
l:
	aW = *I(p.Add(a, v(u(c))+288))
	aX = *I(p.Add(a, v(u(c))+284))
	if aW == aX {
		n = y
		goto a
	}
	aY = *I(p.Add(a, v(u(c))+292))
	aZ = Fn29510(m, 0-X, aY, e, f, s)
	a = m.M
	if aZ != 0 {
		n = y
		goto a
	}
	z = 0
	*B(p.Add(a, v(u(c))+264)) = b(z)
	a0 = 1
	*B(p.Add(a, v(u(c))+260)) = b(a0)
	*I(p.Add(a, v(u(c))+256)) = C
	*I(p.Add(a, v(u(c))+252)) = A
	a1 = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+248)) = a1
	a2 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+244)) = a2
	a3 = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+240)) = a3
	a4 = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+236)) = a4
	*I(p.Add(a, v(u(c))+232)) = l1
	a5 = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+228)) = a5
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+224)) = a6
	*I(p.Add(a, v(u(c))+220)) = z
	*I(p.Add(a, v(u(c))+216)) = z
	*I(p.Add(a, v(u(c))+212)) = z
	ah = c + 304
	k = c + 220
	O = c + 216
	ai = c + 212
	aj = c + 228
	ak = c + 224
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	a8 = *I(p.Add(a, v(u(l2))+56))
	w = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a7 + a8*w
	a9 = *I(p.Add(a, u(ah)))
	ba = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = a9 + ba*w + w
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + w
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = P
	al = P
m:
	am = *I(p.Add(a, u(k)))
	bb = *I(p.Add(a, u(ai)))
	if am == bb {
		an = al
		goto n
	}
	bc = Fn29510(m, W, am, l2+w, e, s)
	a = m.M
	if bc != 0 {
		goto o
	}
	bd = *I(p.Add(a, u(O)))
	an = bd
n:
	*I(p.Add(a, u(k))) = an
	ap = 1
	*B(p.Add(a, v(u(c))+208)) = b(ap)
	*I(p.Add(a, v(u(c))+204)) = F
	*I(p.Add(a, v(u(c))+200)) = E
	bg = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+196)) = bg
	Fn29670(m, c+196, ap)
	a = m.M
	aq = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+220)) = aq
	*I(p.Add(a, v(u(c))+216)) = aq + 24
	Fn29670(m, c+196, 1)
	a = m.M
p:
	bh = *I(p.Add(a, v(u(c))+216))
	bi = *I(p.Add(a, v(u(c))+212))
	if bh == bi {
		goto e
	}
	bj = *I(p.Add(a, v(u(c))+220))
	bk = Fn29510(m, 0-W, bj, f, e, s)
	a = m.M
	if bk != 0 {
		goto e
	}
	x = 0
	*B(p.Add(a, v(u(c))+192)) = b(x)
	*B(p.Add(a, v(u(c))+188)) = b(x)
	*I(p.Add(a, v(u(c))+184)) = F
	*I(p.Add(a, v(u(c))+180)) = E
	bl = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+176)) = bl
	bm = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+172)) = bm
	bn = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, v(u(c))+168)) = bn
	bo = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+164)) = bo
	*I(p.Add(a, v(u(c))+160)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(x)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(x)
	*I(p.Add(a, v(u(c))+16)) = x
	bp = Fn29511(m, c+32)
	a = m.M
	ar = -1
	*I(p.Add(a, v(u(c))+52)) = ar
	*I(p.Add(a, v(u(c))+36)) = aD
	*I(p.Add(a, v(u(c))+116)) = ar
	*I(p.Add(a, v(u(c))+100)) = aC
	bq = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+48)) = bq
	bS = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = bS
	br = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+112)) = br
	bT = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = bT
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bt = *I(p.Add(a, u(r)))
	bu = Fn29491(m, c+232, c+160, c, aB, s, r)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto q
	}
	bw = *I(p.Add(a, u(r)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	bx = *I(p.Add(a, v(u(r))+4))
	l = bw + (bs - bt)
r:
	if l == bx {
		goto s
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l+32)), 0, 4)))
	if at == 2 {
		goto c
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l+96)), 0, 4)))
	if au == 2 {
		goto c
	}
	switch at + -1 {
	case 0, 2:
		goto f
	default:
	}
	switch au + -1 {
	case 0, 2:
		goto f
	default:
	}
d:
	l = l + 160
	goto r
a:
	m.G0 = c + 320
	return n
k:
	N = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = N + 24
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	af = 1
	*I(p.Add(a, u(aa))) = aT + af
	*I(p.Add(a, u(K))) = N
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	*I(p.Add(a, u(ab))) = aU + af
	ac = N
	goto i
t:
	n = 0
	goto a
o:
	Q = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = Q + 24
	be = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	ao = 1
	*I(p.Add(a, u(aj))) = be + ao
	*I(p.Add(a, u(O))) = Q
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	*I(p.Add(a, u(ak))) = bf + ao
	al = Q
	goto m
e:
	bG = *I(p.Add(a, v(u(c))+292))
	ax = 24
	*I(p.Add(a, v(u(c))+292)) = bG + ax
	bH = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = bH + ax
	bI = *I(p.Add(a, v(u(c))+300))
	ay = 1
	*I(p.Add(a, v(u(c))+300)) = bI + ay
	Fn29670(m, c+268, ay)
	a = m.M
	bJ = *I(p.Add(a, v(u(c))+296))
	*I(p.Add(a, v(u(c))+296)) = bJ + 1
	goto l
q:
	return 0
s:
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 9, 1))))
	if bB != 0 {
		goto t
	}
	bC = *I(p.Add(a, v(u(c))+220))
	av = 24
	*I(p.Add(a, v(u(c))+220)) = bC + av
	bD = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+216)) = bD + av
	bE = *I(p.Add(a, v(u(c))+228))
	aw = 1
	*I(p.Add(a, v(u(c))+228)) = bE + aw
	Fn29670(m, c+196, aw)
	a = m.M
	bF = *I(p.Add(a, v(u(c))+224))
	*I(p.Add(a, v(u(c))+224)) = bF + 1
	goto p
c:
	bA = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(as)), 9, 1))) = b(bA)
	goto d
f:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l+88)), 0, 4)))
	if by != 0 {
		goto d
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l+152)), 0, 4)))
	if bz != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn40381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aJ, c, o, R, e, f, q, S, aK, T, r, aL, U, aM, V, aN i
	var aO, aP, aQ, aR, W, aS, aT, X, aU, C, E, F, Y, aV, G, K i
	var L, Z, aa, aW, aX, s, ab, g, N, ac, ad, ae, aY, aZ, O, a0 i
	var a1, af, ag, ah, a2, a3, ai, a4, aj, a5, a6, y, a7, ak, a8, a9 i
	var ba, bb, l, bc, bd, be, bf, z, bg, bh, bi, al, k, P, am, an i
	var ao, bj, bk, Q, bl, bm, ap, aq, bn, bo, ar, bp, as, bq, br, at i
	var bs, au, bt, bu, bv, bw, t, bx, by, bz, av, bA, w, bB, aw, bC i
	var bD, bE, ax, x, bF, bG, ay, A, bH, az, bI, bJ, aA, aB, aC, bK i
	var bL, aD, aE, bM, bN, aF, bO, bP, aG, bQ, bR, aH, bS, bT, aI, bU i
	var n i
	var bV, bW, bX, bY, bZ, b0, b1, b2 d
	var b3, b4, b5, b6, b7 j
	_, _ = bB, bH
	aJ = m.G0
	c = aJ - 336
	m.G0 = c
	o = 1
	R = 24
	e = l1 + R
	f = l2 + R
	bV = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bV, bW) != 0 {
		q = o
		goto b
	}
	bX = *D(p.Add(a, u(e)))
	bY = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bX, bY) != 0 {
		q = o
		goto b
	}
	bZ = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b0 = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(bZ, b0) != 0 {
		q = o
		goto b
	}
	b1 = *D(p.Add(a, v(u(e))+8))
	b2 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b1, b2) != 0 {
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
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	T = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	aL = *I(p.Add(a, v(u(l0))+16))
	U = *I(p.Add(a, v(u(l0))+12))
	aM = *I(p.Add(a, v(u(l0))+8))
	V = *I(p.Add(a, v(u(l0))+4))
	aN = *I(p.Add(a, u(l0)))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aO != S {
		goto f
	}
	aP = *I(p.Add(a, v(u(l1))+64))
	aQ = *I(p.Add(a, v(u(l1))+68))
	if u(aP+1) < u(aQ) {
		n = S
		goto a
	}
f:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aR != 1 {
		goto g
	}
	W = 1
	aS = *I(p.Add(a, v(u(l2))+64))
	aT = *I(p.Add(a, v(u(l2))+68))
	if u(aS+W) < u(aT) {
		n = W
		goto a
	}
g:
	X = *I(p.Add(a, v(u(l1))+16))
	if -1 < X {
		goto h
	}
	C = V + 4
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 4))) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(c))+328)) = F
	Y = *I(p.Add(a, v(u(l2))+16))
	if -1 < Y {
		goto j
	}
	G = U + 4
k:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	*I(p.Add(a, v(u(c))+324)) = K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	*I(p.Add(a, v(u(c))+320)) = L
	Z = *I(p.Add(a, u(l2)))
	aa = *I(p.Add(a, u(l1)))
	aW = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+316)) = aW
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+312)) = aX
	s = 0
	*I(p.Add(a, v(u(c))+308)) = s
	*I(p.Add(a, v(u(c))+304)) = s
	*I(p.Add(a, v(u(c))+300)) = s
	ab = c + 328
	g = c + 308
	N = c + 304
	ac = c + 300
	ad = c + 316
	ae = c + 312
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	aZ = *I(p.Add(a, v(u(l1))+56))
	O = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aY + (s-aZ)*O
	a0 = *I(p.Add(a, u(ab)))
	a1 = *I(p.Add(a, v(u(l1))+60))
	af = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = a0 + (s-a1)*O + af
	ag = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = ag + af
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = ag
l:
	ah = *I(p.Add(a, u(g)))
	a2 = *I(p.Add(a, u(ac)))
	if ah == a2 {
		goto c
	}
	a3 = Fn29510(m, aa, ah+-24, l1+O, f, r)
	a = m.M
	if a3 == 0 {
		goto c
	}
	ai = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = ai + -24
	*I(p.Add(a, u(N))) = ai
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	aj = 1
	*I(p.Add(a, u(ad))) = a4 + aj
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	*I(p.Add(a, u(ae))) = a5 + aj
	goto l
a:
	m.G0 = c + 336
	return n
h:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 28, 4)))
	C = aU + X*24
	goto i
j:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 28, 4)))
	G = aV + Y*24
	goto k
m:
	y = 1
	*B(p.Add(a, v(u(c))+296)) = b(y)
	*I(p.Add(a, v(u(c))+292)) = E
	*I(p.Add(a, v(u(c))+288)) = F
	a7 = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+284)) = a7
	Fn30981(m, c+284, y)
	a = m.M
	ak = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+308)) = ak
	*I(p.Add(a, v(u(c))+304)) = ak + -24
	Fn30981(m, c+284, 1)
	a = m.M
n:
	a8 = *I(p.Add(a, v(u(c))+304))
	a9 = *I(p.Add(a, v(u(c))+300))
	if a8 == a9 {
		n = y
		goto a
	}
	ba = *I(p.Add(a, v(u(c))+308))
	bb = Fn29510(m, 0-aa, ba+-24, e, f, r)
	a = m.M
	if bb != 0 {
		n = y
		goto a
	}
	l = 0
	*B(p.Add(a, v(u(c))+280)) = b(l)
	bc = 1
	*B(p.Add(a, v(u(c))+276)) = b(bc)
	*I(p.Add(a, v(u(c))+272)) = E
	*I(p.Add(a, v(u(c))+268)) = F
	bd = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+264)) = bd
	be = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+252)) = be
	*I(p.Add(a, v(u(c))+248)) = l1
	bf = *I(p.Add(a, v(u(c))+304))
	z = -24
	*I(p.Add(a, v(u(c))+260)) = bf + z
	bg = *I(p.Add(a, v(u(c))+308))
	*I(p.Add(a, v(u(c))+256)) = bg + z
	bh = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+244)) = bh
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+240)) = bi
	*I(p.Add(a, v(u(c))+236)) = l
	*I(p.Add(a, v(u(c))+232)) = l
	*I(p.Add(a, v(u(c))+228)) = l
	al = c + 320
	k = c + 236
	P = c + 232
	am = c + 228
	an = c + 244
	ao = c + 240
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bk = *I(p.Add(a, v(u(l2))+56))
	Q = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bj + (l-bk)*Q
	bl = *I(p.Add(a, u(al)))
	bm = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = bl + (l-bm)*Q + z
	ap = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ap + z
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = ap
o:
	aq = *I(p.Add(a, u(k)))
	bn = *I(p.Add(a, u(am)))
	if aq == bn {
		goto d
	}
	bo = Fn29510(m, Z, aq+-24, l2+Q, e, r)
	a = m.M
	if bo == 0 {
		goto d
	}
	ar = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ar + -24
	*I(p.Add(a, u(P))) = ar
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	as = 1
	*I(p.Add(a, u(an))) = bp + as
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, u(ao))) = bq + as
	goto o
c:
	a6 = *I(p.Add(a, u(N)))
	*I(p.Add(a, u(g))) = a6
	goto m
p:
	n = 0
	goto a
q:
	at = 1
	*B(p.Add(a, v(u(c))+224)) = b(at)
	*I(p.Add(a, v(u(c))+220)) = K
	*I(p.Add(a, v(u(c))+216)) = L
	bs = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = bs
	Fn30981(m, c+212, at)
	a = m.M
	au = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+236)) = au
	*I(p.Add(a, v(u(c))+232)) = au + -24
	Fn30981(m, c+212, 1)
	a = m.M
r:
	bt = *I(p.Add(a, v(u(c))+232))
	bu = *I(p.Add(a, v(u(c))+228))
	if bt == bu {
		goto e
	}
	bv = *I(p.Add(a, v(u(c))+236))
	bw = Fn29510(m, 0-Z, bv+-24, f, e, r)
	a = m.M
	if bw != 0 {
		goto e
	}
	t = 0
	*B(p.Add(a, v(u(c))+208)) = b(t)
	*B(p.Add(a, v(u(c))+204)) = b(t)
	*I(p.Add(a, v(u(c))+200)) = K
	*I(p.Add(a, v(u(c))+196)) = L
	bx = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+192)) = bx
	by = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+180)) = by
	bz = *I(p.Add(a, v(u(c))+232))
	av = -24
	*I(p.Add(a, v(u(c))+188)) = bz + av
	bA = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+184)) = bA + av
	*I(p.Add(a, v(u(c))+176)) = l2
	w = c + 32
	*H(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 2))) = h(t)
	*I(p.Add(a, v(u(w))+24)) = -1
	*B(p.Add(a, v(u(w))+20)) = b(t)
	*I(p.Add(a, v(u(w))+16)) = t
	bB = Fn35543(m, c+64)
	a = m.M
	aw = -1
	*I(p.Add(a, v(u(c))+84)) = aw
	*I(p.Add(a, v(u(c))+68)) = aN
	*I(p.Add(a, v(u(c))+140)) = aw
	*I(p.Add(a, v(u(c))+124)) = aM
	bC = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+80)) = bC
	b3 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+72)) = b3
	bD = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+136)) = bD
	b4 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+128)) = b4
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	ax = c + 8
	x = Fn40694(m, c+248, c+176, w, aL, r, T)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto s
	}
	bG = m.G0
	ay = 16
	A = bG - ay
	m.G0 = A
	Fn35556(m, A+8, x)
	a = m.M
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = b5
	bH = Fn35557(m, ax, bE)
	a = m.M
	m.G0 = A + ay
	az = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	aA = bI + bJ
	aB = base.I32_div_u_s(aA, i(28))
	aC = az + aB<<2
	bK = *I(p.Add(a, v(u(x))+8))
	if bK != az {
		goto t
	}
	aD = 0
u:
	*I(p.Add(a, v(u(c))+4)) = aD
	*I(p.Add(a, u(c))) = aC
	b6 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+16)) = b6
	b7 = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = b7
	aE = Fn35555(m, c+16)
	a = m.M
	if aE == 0 {
		goto v
	}
	bM = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))) = b(bM)
v:
	if aE != 0 {
		goto p
	}
	bN = *I(p.Add(a, v(u(c))+236))
	aF = -24
	*I(p.Add(a, v(u(c))+236)) = bN + aF
	bO = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = bO + aF
	bP = *I(p.Add(a, v(u(c))+244))
	aG = 1
	*I(p.Add(a, v(u(c))+244)) = bP + aG
	Fn30981(m, c+212, aG)
	a = m.M
	bQ = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = bQ + 1
	goto r
d:
	br = *I(p.Add(a, u(P)))
	*I(p.Add(a, u(k))) = br
	goto q
e:
	bR = *I(p.Add(a, v(u(c))+308))
	aH = -24
	*I(p.Add(a, v(u(c))+308)) = bR + aH
	bS = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+304)) = bS + aH
	bT = *I(p.Add(a, v(u(c))+316))
	aI = 1
	*I(p.Add(a, v(u(c))+316)) = bT + aI
	Fn30981(m, c+284, aI)
	a = m.M
	bU = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+312)) = bU + 1
	goto n
s:
	return 0
t:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	aD = bL + (aA-aB*28)*144
	goto u
}
func Fn42026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cr, z, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, aI, aJ, cC, P i
	var aK, cD, cE, Q, aL, cF, cG, R, aM, cH, ac, cI, S, aN, cJ, bg i
	var aO, bh, bi, bj, bk, aP, ad, bl, bm, bn, aQ, ae, bo, bp, aR, bq i
	var br, af, bs, bt, bu, bv, cK, T, aS, cL, cM, U, aT, cN, ag, cO i
	var V, aU, cP, cQ, W, aV, cR, cS, X, aW, cT, bw, ah, cU, cV, cW i
	var cX, cY i
	var bx, cZ, by, ai, Y, bz, aX, g, c0, aj, ak, c1, c2, c3, c4, e d
	var n, c5, al, am, c6, c7, c8, c9, o, da, an, ao, db, dc, dd, de d
	var b, q, bA, w, bB, r, bC, bD, bE, k, aY, ap, bF, bG, Z, B d
	var df, dg, aq, ar, dh, di, dj, dk, c, H, bH, bI, bJ, bK, bL, bM d
	var bN, bO, K, bP, bQ, bR, aZ, a0, a1, a2, dl, bS, dm, bT, bU, bV d
	var dn, L, bW, bX, N, bY, as, bZ, b0, aa, b1, b2, a3, do, dp, h d
	var at, b3, s, dq, au, av, dr, ds, dt, du, C, dv, aw, ax, dw, dx d
	var dy, dz, A, y, b4, x, b5, t, b6, b7, b8, l, a4, ay, b9, ca d
	var f, dA, az, aA, dB, dC, dD, dE, E, dF, aB, aC, dG, dH, dI, dJ d
	var F, cb, dK, aD, aE, dL, dM, dN, dO, G, a5, a6, cc, dP, cd, ce d
	var dQ, dR d
	var cf, aF, ab, a7, O, cg, ch, ci, cj, a8, ck, cl, cm, a9, ba, bb j
	var cn, co, bc, bd, aG, be, cp, bf, cq, aH, dS j
	_, _ = cX, cY
	cr = m.G0
	z = cr - 32
	m.G0 = z
	cs = base.AtomicLoad32_8u(m, i(0), i(18372544))
	if cs&1 != 0 {
		goto o
	}
	ct = Fn8947(m, 18372544)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct == 0 {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372536, 8))) = 4614256656552045848
	Fn8949(m, 18372544)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
o:
	cw = base.AtomicLoad32_8u(m, i(0), i(18372560))
	if cw&1 != 0 {
		goto p
	}
	cx = Fn8947(m, 18372560)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx == 0 {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372552, 8))) = 4618760256179416344
	Fn8949(m, 18372560)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
p:
	bx = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	cZ = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if base.F64_lt(base.F64_abs(cZ), d(1e-12)) == 0 {
		goto q
	}
	if base.F64_lt(base.F64_abs(bx), d(1e-12)) == 0 {
		goto q
	}
	cf = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = cf
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = cf
n:
	m.G0 = z + 32
	return
a:
	return
q:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = bx
	by = *D(p.Add(a, u(l1)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = by
	cA = 0
	ai = *D(p.Add(a, base.MemoryEA(m, 0, 18372536, 8)))
	Y = *D(p.Add(a, base.MemoryEA(m, 0, 18372552, 8)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bz = by
	aI = cA
y:
	aX = bz
	aJ = 0
z:
	g = *D(p.Add(a, u(l4)))
	cC = m.G0
	P = cC - 16
	m.G0 = P
	aK = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(aK) {
		goto A
	}
	if u(aK) < 1045430272 {
		e = g
		goto b
	}
	c0 = Fn11985(m, g, d(0), 0)
	a = m.M
	e = c0
b:
	m.G0 = P + 16
	n = base.F64_mul(aX, d(0.5))
	cE = m.G0
	Q = cE - 16
	m.G0 = Q
	aL = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(aL) {
		goto B
	}
	if u(aL) < 1044816030 {
		o = d(1)
		goto c
	}
	c5 = Fn11982(m, n, d(0))
	a = m.M
	o = c5
c:
	m.G0 = Q + 16
	cG = m.G0
	R = cG - 16
	m.G0 = R
	aM = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(aM) {
		goto C
	}
	if u(aM) < 1044816030 {
		b = d(1)
		goto d
	}
	da = Fn11982(m, g, d(0))
	a = m.M
	b = da
d:
	m.G0 = R + 16
	q = base.F64_mul(o, b)
	aF = base.I64_reinterpret_f64(q)
	ac = base.I32_wrap_i64(j(v(aF)>>32)) & 2147483647
	if u(ac) < 1072693248 {
		goto D
	}
	if ac+-1072693248|base.I32_wrap_i64(aF) != 0 {
		goto E
	}
	if -1 < aF {
		goto F
	}
	bA = d(3.141592653589793)
G:
	Z = bA
k:
	B = base.F64_sub(d(1), base.F64_mul(q, q))
	df = Fn9793(m, B, d(1.5))
	a = m.M
	cI = m.G0
	S = cI - 16
	m.G0 = S
	aN = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(aN) {
		goto H
	}
	if u(aN) < 1045430272 {
		c = n
		goto e
	}
	dg = Fn11985(m, n, d(0), 0)
	a = m.M
	c = dg
e:
	m.G0 = S + 16
	H = base.F64_div(Z, df)
	bH = base.F64_add(base.F64_mul(b, base.F64_mul(c, base.F64_mul(c, H))), base.F64_div(base.F64_mul(o, base.F64_mul(e, e)), B))
	bI = base.F64_add(base.F64_mul(e, base.F64_mul(e, base.F64_mul(o, base.F64_mul(b, H)))), base.F64_div(base.F64_mul(c, base.F64_mul(c, base.F64_mul(b, b))), B))
	bJ = base.F64_mul(e, H)
	bK = base.F64_mul(base.F64_sub(base.F64_div(base.F64_mul(c, base.F64_mul(e, b)), B), base.F64_mul(o, base.F64_mul(base.F64_mul(b, base.F64_mul(b, bJ)), c))), d(0.5))
	bL = base.F64_sub(base.F64_div(base.F64_mul(b, base.F64_mul(e, base.F64_mul(c, o))), B), base.F64_mul(bJ, c))
	bM = base.F64_add(bL, bL)
	bN = base.F64_mul(e, base.F64_mul(B, H))
	bO = base.F64_mul(c, base.F64_mul(b, base.F64_mul(B, base.F64_add(H, H))))
	if cB != 1 {
		bQ = bO
		bR = bN
		aZ = bM
		a0 = bH
		a1 = bI
		a2 = bK
		goto I
	}
	K = d(0.5)
	bP = *D(p.Add(a, u(l0)))
	bQ = base.F64_mul(base.F64_add(base.F64_mul(aX, bP), bO), K)
	bR = base.F64_mul(base.F64_add(g, bN), K)
	aZ = base.F64_mul(bM, K)
	a0 = base.F64_mul(base.F64_add(bH, d(1)), K)
	a1 = base.F64_mul(base.F64_add(bI, bP), K)
	a2 = base.F64_mul(bK, K)
I:
	dl = *D(p.Add(a, u(l1)))
	bS = base.F64_sub(bQ, dl)
	dm = *D(p.Add(a, u(l2)))
	bT = base.F64_sub(bR, dm)
	bU = base.F64_sub(base.F64_mul(aZ, a2), base.F64_mul(a0, a1))
	bV = base.F64_div(base.F64_sub(base.F64_mul(bS, a2), base.F64_mul(bT, a1)), bU)
	*D(p.Add(a, u(l4))) = base.F64_sub(g, bV)
	dn = *D(p.Add(a, u(l3)))
	L = base.F64_div(base.F64_sub(base.F64_mul(bT, aZ), base.F64_mul(bS, a0)), bU)
	ab = base.I64_reinterpret_f64(ai)
	a7 = ab << 1
	if a7 == 0 {
		goto r
	}
	if base.F64_ne(ai, ai) != 0 {
		goto r
	}
	O = base.I64_reinterpret_f64(L)
	bg = 2047
	aO = base.I32_wrap_i64(j(v(O)>>52)) & bg
	if aO != bg {
		goto J
	}
r:
	bW = base.F64_mul(L, ai)
	N = base.F64_div(bW, bW)
l:
	bY = base.F64_sub(dn, N)
	*D(p.Add(a, u(l3))) = bY
	if base.F64_gt(base.F64_abs(bV), d(1e-12)) != 0 {
		goto s
	}
	if base.F64_gt(base.F64_abs(N), d(1e-12)) != 0 {
		goto s
	}
	bu = aJ
K:
	as = *D(p.Add(a, u(l4)))
	if base.F64_gt(as, Y) == 0 {
		aa = as
		goto L
	}
	bZ = base.F64_sub(as, Y)
	b0 = base.F64_sub(as, base.F64_add(bZ, bZ))
	*D(p.Add(a, u(l4))) = b0
	aa = b0
L:
	if base.F64_lt(aa, base.F64_neg(Y)) == 0 {
		a3 = aa
		goto M
	}
	b1 = base.F64_add(Y, aa)
	b2 = base.F64_sub(aa, base.F64_add(b1, b1))
	*D(p.Add(a, u(l4))) = b2
	a3 = b2
M:
	bv = *I(p.Add(a, v(u(l0))+8))
	if base.F64_lt(base.F64_abs(base.F64_sub(base.F64_abs(a3), Y)), d(1e-12)) == 0 {
		goto N
	}
	if bv == 0 {
		goto O
	}
N:
	do = *D(p.Add(a, u(l3)))
	h = a3
	at = do
P:
	b3 = d(0)
	s = base.F64_mul(at, d(0.5))
	cK = m.G0
	T = cK - 16
	m.G0 = T
	aS = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(s))>>32)) & 2147483647
	if 1072243195 < u(aS) {
		goto Q
	}
	if u(aS) < 1044816030 {
		C = d(1)
		goto f
	}
	dq = Fn11982(m, s, d(0))
	a = m.M
	C = dq
f:
	m.G0 = T + 16
	cM = m.G0
	U = cM - 16
	m.G0 = U
	aT = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(aT) {
		goto R
	}
	if u(aT) < 1044816030 {
		A = d(1)
		goto g
	}
	dv = Fn11982(m, h, d(0))
	a = m.M
	A = dv
g:
	m.G0 = U + 16
	y = base.F64_mul(C, A)
	aH = base.I64_reinterpret_f64(y)
	ag = base.I32_wrap_i64(j(v(aH)>>32)) & 2147483647
	if u(ag) < 1072693248 {
		goto S
	}
	if ag+-1072693248|base.I32_wrap_i64(aH) != 0 {
		goto T
	}
	if -1 < aH {
		goto U
	}
	b4 = d(3.141592653589793)
V:
	f = b4
m:
	if base.F64_eq(f, d(0)) != 0 {
		a5 = b3
		a6 = b3
		goto W
	}
	cO = m.G0
	V = cO - 16
	m.G0 = V
	aU = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(aU) {
		goto X
	}
	if u(aU) < 1045430272 {
		E = f
		goto h
	}
	dA = Fn11985(m, f, d(0), 0)
	a = m.M
	E = dA
h:
	m.G0 = V + 16
	cQ = m.G0
	W = cQ - 16
	m.G0 = W
	aV = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(aV) {
		goto Y
	}
	if u(aV) < 1045430272 {
		F = h
		goto i
	}
	dF = Fn11985(m, h, d(0), 0)
	a = m.M
	F = dF
i:
	m.G0 = W + 16
	cb = base.F64_div(d(1), E)
	cS = m.G0
	X = cS - 16
	m.G0 = X
	aW = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(s))>>32)) & 2147483647
	if 1072243195 < u(aW) {
		goto Z
	}
	if u(aW) < 1045430272 {
		G = s
		goto j
	}
	dK = Fn11985(m, s, d(0), 0)
	a = m.M
	G = dK
j:
	m.G0 = X + 16
	a5 = base.F64_mul(cb, base.F64_mul(G, base.F64_mul(A, base.F64_add(f, f))))
	a6 = base.F64_mul(base.F64_mul(F, f), cb)
W:
	if bv != 1 {
		cd = a5
		ce = a6
		goto aa
	}
	cc = d(0.5)
	dP = *D(p.Add(a, u(l0)))
	cd = base.F64_mul(base.F64_add(base.F64_mul(at, dP), a5), cc)
	ce = base.F64_mul(base.F64_add(h, a6), cc)
aa:
	dQ = *D(p.Add(a, u(l1)))
	if base.F64_gt(base.F64_abs(base.F64_sub(dQ, cd)), d(1e-12)) != 0 {
		goto ab
	}
	dR = *D(p.Add(a, u(l2)))
	if base.F64_gt(base.F64_abs(base.F64_sub(dR, ce)), d(1e-12)) == 0 {
		goto ac
	}
ab:
	bw = aI + 1
	if bw != 21 {
		bz = at
		aI = bw
		goto y
	}
	goto n
ac:
	if aI != 20 {
		goto n
	}
	if bu != 10 {
		goto n
	}
	ah = Fn41819(m, z+16, -53)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8))) = 390842024123
	*I(p.Add(a, v(u(z))+4)) = 579902
	*I(p.Add(a, u(z))) = 245596
	Fn41820(m, ah, z)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if !(u(aK) < 2146435072) {
		e = base.F64_sub(g, g)
		goto b
	}
	cD = Fn11984(m, g, P)
	a = m.M
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	ak = *D(p.Add(a, u(P)))
	switch cD & 3 {
	default:
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	}
	c1 = Fn11985(m, ak, aj, 1)
	a = m.M
	e = c1
	goto b
ag:
	c4 = Fn11982(m, ak, aj)
	a = m.M
	e = base.F64_neg(c4)
	goto b
af:
	c3 = Fn11985(m, ak, aj, 1)
	a = m.M
	e = base.F64_neg(c3)
	goto b
ae:
	c2 = Fn11982(m, ak, aj)
	a = m.M
	e = c2
	goto b
B:
	if !(u(aL) < 2146435072) {
		o = base.F64_sub(n, n)
		goto c
	}
	cF = Fn11984(m, n, Q)
	a = m.M
	al = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	am = *D(p.Add(a, u(Q)))
	switch cF & 3 {
	default:
	case 1:
		goto ah
	case 2:
		goto ai
	case 3:
		goto aj
	}
	c6 = Fn11982(m, am, al)
	a = m.M
	o = c6
	goto c
aj:
	c9 = Fn11985(m, am, al, 1)
	a = m.M
	o = c9
	goto c
ai:
	c8 = Fn11982(m, am, al)
	a = m.M
	o = base.F64_neg(c8)
	goto c
ah:
	c7 = Fn11985(m, am, al, 1)
	a = m.M
	o = base.F64_neg(c7)
	goto c
C:
	if !(u(aM) < 2146435072) {
		b = base.F64_sub(g, g)
		goto d
	}
	cH = Fn11984(m, g, R)
	a = m.M
	an = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	ao = *D(p.Add(a, u(R)))
	switch cH & 3 {
	default:
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	}
	db = Fn11982(m, ao, an)
	a = m.M
	b = db
	goto d
am:
	de = Fn11985(m, ao, an, 1)
	a = m.M
	b = de
	goto d
al:
	dd = Fn11982(m, ao, an)
	a = m.M
	b = base.F64_neg(dd)
	goto d
ak:
	dc = Fn11985(m, ao, an, 1)
	a = m.M
	b = base.F64_neg(dc)
	goto d
D:
	if 1071644671 < u(ac) {
		goto an
	}
	if u(ac) < 1012924417 {
		bG = d(1.5707963267948966)
		goto t
	}
	w = base.F64_mul(q, q)
	Z = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(q, base.F64_div(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), q), d(1.5707963267948966))
	goto k
E:
	Z = base.F64_div(d(0), base.F64_sub(q, q))
	goto k
F:
	bA = d(0)
	goto G
t:
	Z = bG
	goto k
an:
	if !(-1 < aF) {
		bB = d(1)
		r = base.F64_mul(base.F64_add(q, bB), d(0.5))
		bC = base.F64_sqrt(r)
		bD = base.F64_sub(d(1.5707963267948966), base.F64_add(bC, base.F64_add(base.F64_mul(bC, base.F64_div(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bB))), d(-6.123233995736766e-17))))
		Z = base.F64_add(bD, bD)
		goto k
	}
	bE = d(1)
	k = base.F64_mul(base.F64_sub(bE, q), d(0.5))
	aY = base.F64_sqrt(k)
	ap = base.F64_reinterpret_i64(base.I64_reinterpret_f64(aY) & -4294967296)
	bF = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bE)), aY), base.F64_div(base.F64_sub(k, base.F64_mul(ap, ap)), base.F64_add(aY, ap))), ap)
	bG = base.F64_add(bF, bF)
	goto t
H:
	if !(u(aN) < 2146435072) {
		c = base.F64_sub(n, n)
		goto e
	}
	cJ = Fn11984(m, n, S)
	a = m.M
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 8)))
	ar = *D(p.Add(a, u(S)))
	switch cJ & 3 {
	default:
	case 1:
		goto ao
	case 2:
		goto ap
	case 3:
		goto aq
	}
	dh = Fn11985(m, ar, aq, 1)
	a = m.M
	c = dh
	goto e
aq:
	dk = Fn11982(m, ar, aq)
	a = m.M
	c = base.F64_neg(dk)
	goto e
ap:
	dj = Fn11985(m, ar, aq, 1)
	a = m.M
	c = base.F64_neg(dj)
	goto e
ao:
	di = Fn11982(m, ar, aq)
	a = m.M
	c = di
	goto e
J:
	cg = O << 1
	if v(a7) < v(cg) {
		goto ar
	}
	if cg == a7 {
		goto as
	}
	bX = L
at:
	N = bX
	goto l
ar:
	bh = base.I32_wrap_i64(j(v(ab)>>52)) & 2047
	if aO != 0 {
		goto au
	}
	bi = 0
	ch = O << 12
	if ch < 0 {
		aP = bi
		goto av
	}
	ci = ch
	bj = bi
aw:
	bk = bj + -1
	cj = ci << 1
	if -1 < cj {
		ci = cj
		bj = bk
		goto aw
	}
	aP = bk
av:
	a8 = O << (uint(base.I64_extend_i32_u(1-aP)) % 64)
	ad = aP
ax:
	if bh != 0 {
		goto ay
	}
	bl = 0
	ck = ab << 12
	if ck < 0 {
		aQ = bl
		goto az
	}
	cl = ck
	bm = bl
aA:
	bn = bm + -1
	cm = cl << 1
	if -1 < cm {
		cl = cm
		bm = bn
		goto aA
	}
	aQ = bn
az:
	a9 = ab << (uint(base.I64_extend_i32_u(1-aQ)) % 64)
	ae = aQ
aB:
	if ad <= ae {
		bc = a8
		aR = ad
		goto u
	}
	ba = a8
	bo = ad
aC:
	bb = ba - a9
	if bb < 0 {
		cn = ba
		goto v
	}
	if bb != 0 {
		cn = bb
		goto v
	}
	N = base.F64_mul(L, d(0))
	goto l
as:
	bX = base.F64_mul(L, d(0))
	goto at
au:
	a8 = O&4503599627370495 | 4503599627370496
	ad = aO
	goto ax
ay:
	a9 = ab&4503599627370495 | 4503599627370496
	ae = bh
	goto aB
u:
	bd = bc - a9
	if bd < 0 {
		aG = bc
		goto w
	}
	if bd != 0 {
		aG = bd
		goto w
	}
	N = base.F64_mul(L, d(0))
	goto l
aD:
	bc = co
	aR = ae
	goto u
v:
	co = cn << 1
	bp = bo + -1
	if ae < bp {
		ba = co
		bo = bp
		goto aC
	}
	goto aD
w:
	if v(aG) <= 4503599627370495 {
		goto aE
	}
	af = aR
	bf = aG
aF:
	if af < 1 {
		goto aG
	}
	cq = bf + -4503599627370496 | base.I64_extend_i32_u(af)<<52
aH:
	N = base.F64_reinterpret_i64(cq | O&j(-9223372036854775807-1))
	goto l
aE:
	be = aG
	bq = aR
aI:
	br = bq + -1
	cp = be << 1
	if v(be) < 2251799813685248 {
		be = cp
		bq = br
		goto aI
	}
	af = br
	bf = cp
	goto aF
aG:
	cq = j(v(bf) >> (uint(base.I64_extend_i32_u(1-af)) % 64))
	goto aH
s:
	bs = 11
	bt = aJ + 1
	if bt != bs {
		aX = bY
		aJ = bt
		goto z
	}
	bu = bs
	goto K
O:
	*J(p.Add(a, u(l3))) = 0
	dp = *D(p.Add(a, u(l4)))
	h = dp
	at = d(0)
	goto P
Q:
	if !(u(aS) < 2146435072) {
		C = base.F64_sub(s, s)
		goto f
	}
	cL = Fn11984(m, s, T)
	a = m.M
	au = *D(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 8)))
	av = *D(p.Add(a, u(T)))
	switch cL & 3 {
	default:
	case 1:
		goto aJ
	case 2:
		goto aK
	case 3:
		goto aL
	}
	dr = Fn11982(m, av, au)
	a = m.M
	C = dr
	goto f
aL:
	du = Fn11985(m, av, au, 1)
	a = m.M
	C = du
	goto f
aK:
	dt = Fn11982(m, av, au)
	a = m.M
	C = base.F64_neg(dt)
	goto f
aJ:
	ds = Fn11985(m, av, au, 1)
	a = m.M
	C = base.F64_neg(ds)
	goto f
R:
	if !(u(aT) < 2146435072) {
		A = base.F64_sub(h, h)
		goto g
	}
	cN = Fn11984(m, h, U)
	a = m.M
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 8)))
	ax = *D(p.Add(a, u(U)))
	switch cN & 3 {
	default:
	case 1:
		goto aM
	case 2:
		goto aN
	case 3:
		goto aO
	}
	dw = Fn11982(m, ax, aw)
	a = m.M
	A = dw
	goto g
aO:
	dz = Fn11985(m, ax, aw, 1)
	a = m.M
	A = dz
	goto g
aN:
	dy = Fn11982(m, ax, aw)
	a = m.M
	A = base.F64_neg(dy)
	goto g
aM:
	dx = Fn11985(m, ax, aw, 1)
	a = m.M
	A = base.F64_neg(dx)
	goto g
S:
	if 1071644671 < u(ag) {
		goto aP
	}
	if u(ag) < 1012924417 {
		ca = d(1.5707963267948966)
		goto x
	}
	x = base.F64_mul(y, y)
	f = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(y, base.F64_div(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), y), d(1.5707963267948966))
	goto m
T:
	f = base.F64_div(d(0), base.F64_sub(y, y))
	goto m
U:
	b4 = d(0)
	goto V
x:
	f = ca
	goto m
aP:
	if !(-1 < aH) {
		b5 = d(1)
		t = base.F64_mul(base.F64_add(y, b5), d(0.5))
		b6 = base.F64_sqrt(t)
		b7 = base.F64_sub(d(1.5707963267948966), base.F64_add(b6, base.F64_add(base.F64_mul(b6, base.F64_div(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), b5))), d(-6.123233995736766e-17))))
		f = base.F64_add(b7, b7)
		goto m
	}
	b8 = d(1)
	l = base.F64_mul(base.F64_sub(b8, y), d(0.5))
	a4 = base.F64_sqrt(l)
	ay = base.F64_reinterpret_i64(base.I64_reinterpret_f64(a4) & -4294967296)
	b9 = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), b8)), a4), base.F64_div(base.F64_sub(l, base.F64_mul(ay, ay)), base.F64_add(a4, ay))), ay)
	ca = base.F64_add(b9, b9)
	goto x
X:
	if !(u(aU) < 2146435072) {
		E = base.F64_sub(f, f)
		goto h
	}
	cP = Fn11984(m, f, V)
	a = m.M
	az = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	aA = *D(p.Add(a, u(V)))
	switch cP & 3 {
	default:
	case 1:
		goto aQ
	case 2:
		goto aR
	case 3:
		goto aS
	}
	dB = Fn11985(m, aA, az, 1)
	a = m.M
	E = dB
	goto h
aS:
	dE = Fn11982(m, aA, az)
	a = m.M
	E = base.F64_neg(dE)
	goto h
aR:
	dD = Fn11985(m, aA, az, 1)
	a = m.M
	E = base.F64_neg(dD)
	goto h
aQ:
	dC = Fn11982(m, aA, az)
	a = m.M
	E = dC
	goto h
Y:
	if !(u(aV) < 2146435072) {
		F = base.F64_sub(h, h)
		goto i
	}
	cR = Fn11984(m, h, W)
	a = m.M
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	aC = *D(p.Add(a, u(W)))
	switch cR & 3 {
	default:
	case 1:
		goto aT
	case 2:
		goto aU
	case 3:
		goto aV
	}
	dG = Fn11985(m, aC, aB, 1)
	a = m.M
	F = dG
	goto i
aV:
	dJ = Fn11982(m, aC, aB)
	a = m.M
	F = base.F64_neg(dJ)
	goto i
aU:
	dI = Fn11985(m, aC, aB, 1)
	a = m.M
	F = base.F64_neg(dI)
	goto i
aT:
	dH = Fn11982(m, aC, aB)
	a = m.M
	F = dH
	goto i
Z:
	if !(u(aW) < 2146435072) {
		G = base.F64_sub(s, s)
		goto j
	}
	cT = Fn11984(m, s, X)
	a = m.M
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	aE = *D(p.Add(a, u(X)))
	switch cT & 3 {
	default:
	case 1:
		goto aW
	case 2:
		goto aX
	case 3:
		goto aY
	}
	dL = Fn11985(m, aE, aD, 1)
	a = m.M
	G = dL
	goto j
aY:
	dO = Fn11982(m, aE, aD)
	a = m.M
	G = base.F64_neg(dO)
	goto j
aX:
	dN = Fn11985(m, aE, aD, 1)
	a = m.M
	G = base.F64_neg(dN)
	goto j
aW:
	dM = Fn11982(m, aE, aD)
	a = m.M
	G = dM
	goto j
ad:
	cW = i(m.ExcTag)
	dS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = z
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = 10891920
	cX = Fn8971(m, ah+8)
	a = m.M
	cY = Fn8959(m, ah)
	a = m.M
	{
		m.ExcTag = u(cW)
		m.ExcVals[0] = v(dS)
		m.ExcPending = 1
	}
	goto a
}
func Fn43212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aO, c, V, e, f, aP, g, W, y, X, E, q, r, z, aQ, aR i
	var aS, aT, aU, aV, aW, aX, Y, aY, aZ, a0, a1, Z, aa, F, G, a2 i
	var a3, ab, K, L, ac, ad, a4, a5, N, ae, k, O, af, ag, ah, a6 i
	var a7, s, a8, a9, P, ai, aj, ba, bb, bc, ak, Q, bd, al, be, A i
	var bf, am, bg, bh, bi, bj, C, bk, bl, bm, bn, bo, an, bp, bq, ao i
	var l, R, ap, aq, ar, br, bs, t, bt, bu, S, as, at, bv, bw, bx i
	var au, T, by, av, bz, aw, bA, ax, bB, bC, bD, bE, w, bF, bG, bH i
	var bI, x, bJ, ay, bK, bL, bM, bN, bO, bP, bQ, bR, az, bS, n, bT i
	var aA, aB, bU, bV, bW, bX, bY, bZ, b0, aC, b1, b2, aD, b3, b4, aE i
	var b5, b6, aF, b7, o i
	var aG, aH, aI, U, aJ, b8, aK, aL, aM, aN, b9, ca, cb, cc d
	var cd, ce, cf, cg, ch, ci j
	_, _ = bJ, bO
	aO = m.G0
	c = aO - 400
	m.G0 = c
	V = 24
	e = l1 + V
	f = l2 + V
	aP = m.G0
	g = aP - 16
	m.G0 = g
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aG
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aI
	if base.F64_lt(base.F64_sub(aH, aG), d(6.283185307179586)) == 0 {
		goto c
	}
	U = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aJ = base.F64_sub(U, aI)
	if base.F64_lt(aJ, d(6.283185307179586)) == 0 {
		goto c
	}
	b8 = Fn29993(m, g+8, g)
	a = m.M
	aK = *D(p.Add(a, v(u(g))+8))
	aL = base.F64_add(b8, aK)
	if base.F64_gt(aL, aH) == 0 {
		goto c
	}
	aM = base.F64_add(aJ, base.F64_add(aL, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aM, U)), d(3.141592653589793)) != 0 {
		goto f
	}
	aN = aM
g:
	if base.F64_lt(aN, aK) != 0 {
		y = 1
		goto d
	}
c:
	W = 1
	b9 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b9, ca) != 0 {
		y = W
		goto d
	}
	cb = *D(p.Add(a, v(u(e))+8))
	cc = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(cb, cc) != 0 {
		y = W
		goto d
	}
	y = 0
d:
	m.G0 = g + 16
	if y != 0 {
		o = 1
		goto a
	}
	X = 1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	z = *I(p.Add(a, v(u(l0))+16))
	aQ = *I(p.Add(a, v(u(l0))+12))
	aR = *I(p.Add(a, v(u(l0))+8))
	aS = *I(p.Add(a, v(u(l0))+4))
	aT = *I(p.Add(a, u(l0)))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aU != X {
		goto h
	}
	aV = *I(p.Add(a, v(u(l1))+64))
	aW = *I(p.Add(a, v(u(l1))+68))
	if u(aV+1) < u(aW) {
		o = X
		goto a
	}
h:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aX != 1 {
		goto i
	}
	Y = 1
	aY = *I(p.Add(a, v(u(l2))+64))
	aZ = *I(p.Add(a, v(u(l2))+68))
	if u(aY+Y) < u(aZ) {
		o = Y
		goto a
	}
i:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	a1 = *I(p.Add(a, v(u(l1))+12))
	Z = 20
	aa = a0 + a1*Z
	F = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = G
	*I(p.Add(a, v(u(c))+392)) = F
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	a3 = *I(p.Add(a, v(u(l2))+12))
	ab = a2 + a3*Z
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	*I(p.Add(a, v(u(c))+388)) = L
	*I(p.Add(a, v(u(c))+384)) = K
	ac = *I(p.Add(a, u(l2)))
	ad = *I(p.Add(a, u(l1)))
	a4 = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+380)) = a4
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+376)) = a5
	N = 0
	*I(p.Add(a, v(u(c))+372)) = N
	*I(p.Add(a, v(u(c))+368)) = N
	*I(p.Add(a, v(u(c))+364)) = N
	ae = c + 392
	k = c + 372
	O = c + 368
	af = c + 364
	ag = c + 380
	ah = c + 376
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	a7 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a6 + a7*s
	a8 = *I(p.Add(a, u(ae)))
	a9 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = a8 + a9*s + s
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + s
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = P
	ai = P
j:
	aj = *I(p.Add(a, u(k)))
	ba = *I(p.Add(a, u(af)))
	if aj == ba {
		ak = ai
		goto k
	}
	bb = Fn29994(m, ad, aj, l1+s, f, r)
	a = m.M
	if bb != 0 {
		goto l
	}
	bc = *I(p.Add(a, u(O)))
	ak = bc
k:
	*I(p.Add(a, u(k))) = ak
	A = 1
	*B(p.Add(a, v(u(c))+360)) = b(A)
	*I(p.Add(a, v(u(c))+356)) = G
	*I(p.Add(a, v(u(c))+352)) = F
	bf = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+348)) = bf
	Fn30113(m, c+348, A)
	a = m.M
	am = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+372)) = am
	*I(p.Add(a, v(u(c))+368)) = am + 24
	Fn30113(m, c+348, 1)
	a = m.M
m:
	bg = *I(p.Add(a, v(u(c))+368))
	bh = *I(p.Add(a, v(u(c))+364))
	if bg == bh {
		o = A
		goto a
	}
	bi = *I(p.Add(a, v(u(c))+372))
	bj = Fn29994(m, 0-ad, bi, e, f, r)
	a = m.M
	if bj != 0 {
		o = A
		goto a
	}
	C = 0
	*B(p.Add(a, v(u(c))+312)) = b(C)
	bk = 1
	*B(p.Add(a, v(u(c))+308)) = b(bk)
	*I(p.Add(a, v(u(c))+304)) = G
	*I(p.Add(a, v(u(c))+300)) = F
	bl = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+296)) = bl
	bm = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+292)) = bm
	bn = *I(p.Add(a, v(u(c))+372))
	*I(p.Add(a, v(u(c))+288)) = bn
	bo = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+284)) = bo
	*I(p.Add(a, v(u(c))+280)) = l1
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = cd
	an = z + 8
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = ce
	bp = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+276)) = bp
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+272)) = bq
	*I(p.Add(a, v(u(c))+268)) = C
	*I(p.Add(a, v(u(c))+264)) = C
	*I(p.Add(a, v(u(c))+260)) = C
	ao = c + 384
	l = c + 268
	R = c + 264
	ap = c + 260
	aq = c + 276
	ar = c + 272
	br = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bs = *I(p.Add(a, v(u(l2))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = br + bs*t
	bt = *I(p.Add(a, u(ao)))
	bu = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = bt + bu*t + t
	S = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = S + t
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = S
	as = S
n:
	at = *I(p.Add(a, u(l)))
	bv = *I(p.Add(a, u(ap)))
	if at == bv {
		au = as
		goto o
	}
	bw = Fn29994(m, ac, at, l2+t, e, r)
	a = m.M
	if bw != 0 {
		goto p
	}
	bx = *I(p.Add(a, u(R)))
	au = bx
o:
	*I(p.Add(a, u(l))) = au
	aw = 1
	*B(p.Add(a, v(u(c))+256)) = b(aw)
	*I(p.Add(a, v(u(c))+252)) = L
	*I(p.Add(a, v(u(c))+248)) = K
	bA = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+244)) = bA
	Fn30113(m, c+244, aw)
	a = m.M
	ax = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+268)) = ax
	*I(p.Add(a, v(u(c))+264)) = ax + 24
	Fn30113(m, c+244, 1)
	a = m.M
q:
	bB = *I(p.Add(a, v(u(c))+264))
	bC = *I(p.Add(a, v(u(c))+260))
	if bB == bC {
		goto e
	}
	bD = *I(p.Add(a, v(u(c))+268))
	bE = Fn29994(m, 0-ac, bD, f, e, r)
	a = m.M
	if bE != 0 {
		goto e
	}
	w = 0
	*B(p.Add(a, v(u(c))+208)) = b(w)
	*B(p.Add(a, v(u(c))+204)) = b(w)
	*I(p.Add(a, v(u(c))+200)) = L
	*I(p.Add(a, v(u(c))+196)) = K
	bF = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+192)) = bF
	bG = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+188)) = bG
	bH = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+184)) = bH
	bI = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+180)) = bI
	*I(p.Add(a, v(u(c))+176)) = l2
	cf = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = cf
	cg = *J(p.Add(a, u(an)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = cg
	x = c + 16
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 2))) = h(w)
	*I(p.Add(a, v(u(x))+24)) = -1
	*B(p.Add(a, v(u(x))+20)) = b(w)
	*I(p.Add(a, v(u(x))+16)) = w
	bJ = Fn29995(m, c+48)
	a = m.M
	ay = -1
	*I(p.Add(a, v(u(c))+68)) = ay
	*I(p.Add(a, v(u(c))+52)) = aT
	*I(p.Add(a, v(u(c))+132)) = ay
	*I(p.Add(a, v(u(c))+116)) = aR
	bK = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+64)) = bK
	ch = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+56)) = ch
	bL = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+128)) = bL
	ci = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+120)) = ci
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bN = *I(p.Add(a, u(q)))
	bO = Fn39649(m, c+280, c+176, x, z, r, q)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto r
	}
	bQ = *I(p.Add(a, u(q)))
	bR = *I(p.Add(a, v(u(q))+4))
	*I(p.Add(a, v(u(c))+12)) = bR
	*I(p.Add(a, v(u(c))+8)) = bQ + (bM - bN)
	az = c + 8
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	n = bS
s:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	if n == bT {
		goto t
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4)))
	if aA == 2 {
		goto u
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(n+96)), 0, 4)))
	if aB != 2 {
		goto v
	}
u:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn37903(m, bU)
	a = m.M
b:
	n = n + 160
	goto s
a:
	m.G0 = c + 400
	return o
f:
	aN = U
	goto g
l:
	Q = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = Q + 24
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	al = 1
	*I(p.Add(a, u(ag))) = bd + al
	*I(p.Add(a, u(O))) = Q
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	*I(p.Add(a, u(ah))) = be + al
	ai = Q
	goto j
w:
	o = 0
	goto a
p:
	T = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = T + 24
	by = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	av = 1
	*I(p.Add(a, u(aq))) = by + av
	*I(p.Add(a, u(R))) = T
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	*I(p.Add(a, u(ar))) = bz + av
	as = T
	goto n
e:
	b4 = *I(p.Add(a, v(u(c))+372))
	aE = 24
	*I(p.Add(a, v(u(c))+372)) = b4 + aE
	b5 = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+368)) = b5 + aE
	b6 = *I(p.Add(a, v(u(c))+380))
	aF = 1
	*I(p.Add(a, v(u(c))+380)) = b6 + aF
	Fn30113(m, c+348, aF)
	a = m.M
	b7 = *I(p.Add(a, v(u(c))+376))
	*I(p.Add(a, v(u(c))+376)) = b7 + 1
	goto m
r:
	return 0
x:
	if bZ != 0 {
		goto w
	}
	b0 = *I(p.Add(a, v(u(c))+268))
	aC = 24
	*I(p.Add(a, v(u(c))+268)) = b0 + aC
	b1 = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+264)) = b1 + aC
	b2 = *I(p.Add(a, v(u(c))+276))
	aD = 1
	*I(p.Add(a, v(u(c))+276)) = b2 + aD
	Fn30113(m, c+244, aD)
	a = m.M
	b3 = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = b3 + 1
	goto q
t:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bY)), 9, 1))))
	goto x
v:
	switch aA + -1 {
	case 0, 2:
		goto y
	default:
	}
	switch aB + -1 {
	case 0, 2:
	default:
		goto b
	}
y:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(n+88)), 0, 4)))
	if bV != 0 {
		goto b
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(n+152)), 0, 4)))
	if bW != 0 {
		goto b
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn37978(m, bX)
	a = m.M
	goto b
}
func Fn45789(m *base.Module, l0 int32) {
	a := m.M
	var c, aQ, b, E, t, an, w, F, aR, q, ao, ap, aS, aT, x, aq i
	var G, aU, r, ar, as, aV, H, l, K, aW, at, y, au, av, s, aw i
	var aX, z, f, aY, A, aZ, a0, a1, a2, a3, ax, a4, ay, az, a5, a6 i
	var d, a7, a8, L, aA, a9, N, aB, g, aC, O, ba, bb, bc, aD, n i
	var bd, P, Q, be, bf, R, aE, C, aF, S, aG, T, bg, U, V, bh i
	var W, X, bi, bj, bk, bl, bm, e, bn, bo, Y, aH, bp, Z, aI, h i
	var aJ, aa, bq, br, bs, aK, o, bt, ab, ac, bu, bv, ad, aL, D, aM i
	var ae, aN, af, bw, ag, ah, bx, ai, aj, by, bz, bA, bB, bC, bD, bE i
	var bF, bG, aO, ak, aP, al, am, bH i
	var bI, bJ j
	_, _, _, _, _, _, _, _ = aR, aU, bi, bl, by, bB, bD, bF
	c = 0
	aQ = m.G0
	b = aQ - 48
	m.G0 = b
	E = *I(p.Add(a, base.MemoryEA(m, 18381844, 4, 4)))
	if E == c {
		goto b
	}
	t = 18381848
	an = t
	w = E
p:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	aR = base.B2i32(F < c)
	if F < c {
		goto q
	}
	q = w
r:
	if F < c {
		goto s
	}
	ao = 0
t:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(w+ao)), 0, 4)))
	if ap != 0 {
		an = q
		w = ap
		goto p
	}
	if q != t {
		goto u
	}
v:
	x = E
	aq = t
w:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	aU = base.B2i32(G < c)
	if G < c {
		goto x
	}
	r = x
y:
	if G < c {
		goto z
	}
	ar = 0
A:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x+ar)), 0, 4)))
	if as != 0 {
		x = as
		aq = r
		goto w
	}
	if r == t {
		goto b
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	if c < aV {
		goto b
	}
	H = r + 24
h:
	l = H
i:
	K = 18382896
	aW = 0
	at = *I(p.Add(a, base.MemoryEA(m, 0, 18381848, 4)))
	if at == aW {
		z = K
		goto c
	}
	y = at
	au = 18381848
B:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	if av < 0 {
		goto C
	}
	s = y
D:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(y+i(u(av)>>29)&4)), 0, 4)))
	if aw != 0 {
		y = aw
		au = s
		goto B
	}
	if s == 18381848 {
		z = K
		goto c
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	if 0 < aX {
		z = K
		goto c
	}
	z = s + 24
c:
	if l == z {
		goto E
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	if f == 0 {
		goto d
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1710, 1))))
	if aY == 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 7988, 4)))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 1496, 1))))
	if aZ != 1 {
		goto d
	}
	a0 = 0
	a1 = *I(p.Add(a, k[12]))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 12908, 4))) = a1
	a2 = *I(p.Add(a, k[13]))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 12936, 4))) = a2
	a3 = *I(p.Add(a, k[14]))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 14160, 4))) = base.B2i32(a3 != a0)
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 9677, 1))))
	if a4 != 1 {
		az = ax
		goto F
	}
	ay = ax | 8
	*I(p.Add(a, v(u(l0))+8)) = ay
	az = ay
F:
	a5 = Fn45793(m, 1, 0, f, az)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		goto e
	}
	d = Fn9626(m, b+32)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	L = 0
	aA = Fn64572(m, a8, 65536, L, L)
	a = m.M
	if aA == L {
		goto G
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8))) = 1
G:
	a9 = *I(p.Add(a, u(d)))
	N = 0
	aB = Fn64572(m, a9, 2, N, N)
	a = m.M
	if aB == N {
		goto H
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8))) = 11025
H:
	g = 35
I:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[15]))), 0, 1))))
	if aC == 47 {
		goto j
	}
	if aC == 92 {
		goto j
	}
	g = g + -1
	goto I
b:
	H = 18382896
	goto h
q:
	q = an
	goto r
s:
	ao = 4
	goto t
u:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	if c < aS {
		goto v
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	H = aT
	goto h
x:
	r = aq
	goto y
z:
	ar = 4
	goto A
C:
	s = au
	goto D
e:
	aO = *I(p.Add(a, v(u(l))+4))
	if aO == 0 {
		goto J
	}
	ak = aO
K:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if aP != 0 {
		ak = aP
		goto K
	}
	l = ak
	goto i
L:
	bF = Fn9629(m, d)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto e
M:
	bD = Fn9629(m, e)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto e
E:
	m.G0 = b + 48
	return
d:
	e = Fn9626(m, b+32)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Y = 0
	aH = Fn64572(m, bo, 65536, Y, Y)
	a = m.M
	if aH == Y {
		goto N
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8))) = 3
N:
	bp = *I(p.Add(a, u(e)))
	Z = 0
	aI = Fn64572(m, bp, 2, Z, Z)
	a = m.M
	if aI == Z {
		goto O
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8))) = 11025
O:
	h = 35
P:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[15]))), 0, 1))))
	if aJ == 47 {
		goto k
	}
	if aJ == 92 {
		goto k
	}
	h = h + -1
	goto P
a:
	return
j:
	O = 0
	if (g+-3)&-5 != 17 {
		n = O
		goto f
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[16]))), 0, 1))))
	if ba != 112 {
		n = O
		goto f
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[17]))), 0, 1))))
	if bb != 108 {
		n = O
		goto f
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[18]))), 0, 1))))
	if bc == 95 {
		goto Q
	}
	aD = 0
R:
	n = aD
f:
	if n == 0 {
		goto l
	}
	bd = *I(p.Add(a, u(d)))
	P = 0
	Q = Fn64572(m, bd, 512, P, P)
	a = m.M
	if Q == P {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = n
	be = Fn9478(m, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = be
l:
	bf = *I(p.Add(a, u(d)))
	R = 0
	aE = Fn64572(m, bf, 128, R, R)
	a = m.M
	if aE == R {
		goto S
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8))) = 534
S:
	C = 31
T:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+i(k[18]))), 0, 1))))
	if aF == 47 {
		goto m
	}
	if aF == 92 {
		goto m
	}
	S = -1
	aG = C + S
	if aG != S {
		C = aG
		goto T
	}
	T = S
U:
	bg = *I(p.Add(a, u(d)))
	U = 0
	V = Fn64572(m, bg, 64, U, U)
	a = m.M
	if V == U {
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = 30 - T
	*I(p.Add(a, u(V))) = T + 519067
V:
	bh = *I(p.Add(a, u(d)))
	W = 0
	X = Fn64572(m, bh, 256, W, W)
	a = m.M
	if X == W {
		goto W
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4))) = 13
	*I(p.Add(a, u(X))) = 165301
W:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = f + 1516
	bi = Fn9627(m, d, 11025, b+16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto X
	}
	goto L
Q:
	aD = 305676
	goto R
X:
	bk = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bl = Fn9629(m, d)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto a
m:
	T = C
	goto U
k:
	aa = 0
	if (h+-3)&-5 != 17 {
		o = aa
		goto g
	}
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[16]))), 0, 1))))
	if bq != 112 {
		o = aa
		goto g
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[17]))), 0, 1))))
	if br != 108 {
		o = aa
		goto g
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[18]))), 0, 1))))
	if bs == 95 {
		goto Y
	}
	aK = 0
Z:
	o = aK
g:
	if o == 0 {
		goto n
	}
	bt = *I(p.Add(a, u(e)))
	ab = 0
	ac = Fn64572(m, bt, 512, ab, ab)
	a = m.M
	if ac == ab {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = o
	bu = Fn9478(m, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = bu
n:
	bv = *I(p.Add(a, u(e)))
	ad = 0
	aL = Fn64572(m, bv, 128, ad, ad)
	a = m.M
	if aL == ad {
		goto aa
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8))) = 538
aa:
	D = 31
ab:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+i(k[18]))), 0, 1))))
	if aM == 47 {
		goto o
	}
	if aM == 92 {
		goto o
	}
	ae = -1
	aN = D + ae
	if aN != ae {
		D = aN
		goto ab
	}
	af = ae
ac:
	bw = *I(p.Add(a, u(e)))
	ag = 0
	ah = Fn64572(m, bw, 64, ag, ag)
	a = m.M
	if ah == ag {
		goto ad
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4))) = 30 - af
	*I(p.Add(a, u(ah))) = af + 519067
ad:
	bx = *I(p.Add(a, u(e)))
	ai = 0
	aj = Fn64572(m, bx, 256, ai, ai)
	a = m.M
	if aj == ai {
		goto ae
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4))) = 13
	*I(p.Add(a, u(aj))) = 165301
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = f + 1516
	by = Fn9627(m, e, 11025, b)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto af
	}
	goto M
Y:
	aK = 305676
	goto Z
af:
	bA = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bB = Fn9629(m, e)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	{
		m.ExcTag = u(bA)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto a
o:
	af = D
	goto ac
J:
	al = l
ag:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if base.B2i32(al == bH) == 0 {
		al = am
		goto ag
	}
	l = am
	goto i
}
func Fn47725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, c, s, ad, ae, af, K, ag, ah, t, ai, aj, ak, w, al, am i
	var L, an, ao, ap, aq, ar, N, as, at, q, au, av, aw, ax, ay, az i
	var O, aA, aB, aC, aD, g, aE, A, aF, d, aG, aH, aI, P, aJ, aK i
	var C, aL, e, aM, aN, aO, Q, f, R, T, aP, x, r, V, W, X i
	var aQ, aR, aS, aT, l, D, aU, Y, E, F, aV, G, Z, aW, aX, aY i
	var aZ, a0, a1, a2, n, a3, a4, a5, a6, a7, aa, a8, a9, o, ba, bb i
	var bc, bd, be, bf, bg, y, bh, bi, bj, ab, z, bk, bl, bm i
	var bn, bo, bp, bq, br, bs, bt j
	_, _, _, _, _ = ai, a0, a8, bi, bl
	ac = m.G0
	c = ac - 128
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = s
	base.MemoryFill(m, c+76, i(0), i(40))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = ad
	*I(p.Add(a, v(u(s))+184)) = c + 72
	*I(p.Add(a, v(u(c))+68)) = 0
	*J(p.Add(a, v(u(c))+60)) = 0
	ae = Fn46817(m, s, c+60, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	if ae != 0 {
		ab = 1
		goto e
	}
	*J(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+48)) = c + 52
	K = c + 16
	ag = *I(p.Add(a, v(u(c))+64))
	ah = *I(p.Add(a, v(u(c))+60))
	t = ah
i:
	if t != ag {
		goto j
	}
	ai = Fn47710(m, c+8, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = 0
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = ak
f:
	if g == l0+4 {
		goto k
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	aF = *I(p.Add(a, v(u(l1))+12))
	d = Fn16235(m, 424, aF, 9685386)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	if d != 0 {
		goto l
	}
	l = 0
g:
	D = *I(p.Add(a, v(u(c))+124))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = D
	if D == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4))) = l + 8
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = c + 124
	*I(p.Add(a, v(u(c))+124)) = l
	aU = *I(p.Add(a, v(u(c))+120))
	*I(p.Add(a, v(u(c))+120)) = aU + 1
	Y = *I(p.Add(a, v(u(g))+4))
	if Y != 0 {
		goto n
	}
	E = g
o:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if base.B2i32(E == aV) == 0 {
		E = F
		goto o
	}
	g = F
	goto f
e:
	z = *I(p.Add(a, v(u(c))+60))
	if z == 0 {
		goto p
	}
	*I(p.Add(a, v(u(c))+64)) = z
	bk = *I(p.Add(a, v(u(c))+68))
	Fn9018(m, z, bk-z)
	a = m.M
p:
	bl = Fn46843(m, c+72)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	m.G0 = c + 128
	return ab
d:
	bg = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	if y == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = y
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	Fn9018(m, y, bh-y)
	a = m.M
q:
	bi = Fn46843(m, c+72)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(bt)
		m.ExcPending = 1
	}
b:
	return 0
r:
	be = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < be {
		goto s
	}
	bf = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, bf)
	a = m.M
s:
	t = t + 4
	goto i
h:
	a8 = Fn47715(m, c+8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	o = *I(p.Add(a, v(u(c))+52))
	if o == 0 {
		goto t
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn47502(m, ba)
	a = m.M
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	Fn47502(m, bb)
	a = m.M
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 35, 1))))
	if -1 < bc {
		goto u
	}
	bd = *I(p.Add(a, v(u(o))+24))
	Fn9058(m, bd)
	a = m.M
u:
	Fn9018(m, o, 40)
	a = m.M
t:
	ab = aa
	goto e
v:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aa = base.B2i32(a7 != 0)
	goto h
a:
	a2 = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if n == 0 {
		goto w
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn47502(m, a3)
	a = m.M
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Fn47502(m, a4)
	a = m.M
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 35, 1))))
	if -1 < a5 {
		goto x
	}
	a6 = *I(p.Add(a, v(u(n))+24))
	Fn9058(m, a6)
	a = m.M
x:
	Fn9018(m, n, 40)
	a = m.M
w:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bs)
		m.ExcPending = 1
	}
	goto d
j:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+-48)), 0, 4)))
	L = w + am
	an = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 12, 4)))
	bn = m.T0[ao].(func(*base.Module, i) j)(m, L)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, u(w)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+-48)), 0, 4)))
	N = w + ar
	as = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 20, 4)))
	q = m.T0[at].(func(*base.Module, i) i)(m, N)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = bn
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if av < 0 {
		goto y
	}
	bo = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = bo
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = aw
z:
	O = c + 8
	Fn47501(m, c+120, c+48, O, O)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto A
	}
	goto r
y:
	ax = *I(p.Add(a, u(q)))
	ay = *I(p.Add(a, v(u(q))+4))
	Fn16351(m, K, ax, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto z
A:
	aB = i(m.ExcTag)
	bp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < aC {
		goto B
	}
	aD = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, aD)
	a = m.M
B:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(bp)
		m.ExcPending = 1
	}
	goto a
c:
	aZ = i(m.ExcTag)
	br = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a0 = Fn47715(m, c+8)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(br)
		m.ExcPending = 1
	}
	goto a
k:
	bq = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 1500, 4))))
	aW = Fn15020(m, l1+776, c+120, bq)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	if aW != 0 {
		aa = 1
		goto h
	}
	Fn47720(m, l0, c+8)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	goto v
l:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 416, 8))) = 0
	base.MemoryFill(m, d, i(0), i(413))
	if A == 0 {
		l = 0
		goto g
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+-48)), 0, 4)))
	P = A + aI
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 20, 4)))
	C = m.T0[aK].(func(*base.Module, i) i)(m, P)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	e = d + 20
	aM = 2
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 11, 1))))
	if aO < 0 {
		goto C
	}
	Q = C
D:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))) = b(aM)
	f = 0
E:
	R = e + f
	if f == 192 {
		goto F
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[19]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(R+7)), 0, 1))) = b(T)
	if T != 0 {
		f = f + 1
		goto E
	}
G:
	*H(p.Add(a, v(u(e))+2)) = h(f)
	x = 0
	r = f + 8
H:
	V = e + r
	if x == 192 {
		goto I
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+x)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(W)
	X = 1
	if W != 0 {
		x = x + X
		r = r + X
		goto H
	}
J:
	aR = r + -5
	*H(p.Add(a, u(e))) = h(aR)
	aS = i(*H(p.Add(a, v(u(e))+2)))
	aT = r - aS + -8
	*H(p.Add(a, v(u(e))+4)) = h(aT)
	*I(p.Add(a, v(u(d))+420)) = 205
	*I(p.Add(a, v(u(d))+416)) = 510380
	*I(p.Add(a, v(u(d))+16)) = 0
	*J(p.Add(a, u(d))) = 4294967306
	l = d
	goto g
C:
	Q = aN
	goto D
F:
	aP = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(R+7)), 0, 1))) = b(aP)
	goto G
I:
	aQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(aQ)
	goto J
n:
	G = Y
K:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if Z != 0 {
		G = Z
		goto K
	}
	g = G
	goto f
	goto b
}
func Fn51965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, b, q, r, s, T, U, V, W, X, t, h, Y, w, Z, aa i
	var ab, ac, k, x, ad, ae, e, af, ag, ah, ai, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD i
	var aE, aF, aG, aH, d, aI, y, aJ, aK, z, aL, aM, A, aN, aO, B i
	var aP, aQ, C, aR, aS, D, aT, aU, E, aV, aW, F, aX, aY, G, aZ i
	var a0, H, a1, a2, K, a3, a4, a5, a6, a7, a8, l, a9, L, ba, bb i
	var bc, n, bd, N, f, be, O, bf, bg, bh, o, bi, g, bj, bk, bl i
	var P, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, c i
	var Q, R j
	_ = Z
	S = m.G0
	b = S - 96
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 68, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 228, 4)))
	if s != 0 {
		t = s
		goto e
	}
	T = Fn25541(m, q, r+228, b+92)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		c = 0
		goto b
	}
	V = *I(p.Add(a, v(u(l1))+1024))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 68, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 228, 4)))
	t = X
e:
	h = 0
	if l2 == h {
		w = h
		goto f
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = Y
f:
	Z = Fn51982(m, t, w)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(l1))+1024))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 68, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 228, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = k
	x = Fn9478(m, k)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = x
	ad = Fn28110(m, b+84, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		c = h
		goto b
	}
	e = 0
	*I(p.Add(a, v(u(b))+80)) = e
	*I(p.Add(a, v(u(b))+56)) = e
	*I(p.Add(a, v(u(b))+48)) = l0
	Q = 0
	*J(p.Add(a, v(u(b))+72)) = Q
	*J(p.Add(a, v(u(b))+64)) = Q
	*I(p.Add(a, v(u(b))+52)) = l1
	af = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(b))+60)) = af
	ag = Fn51970(m, b+48, 11139144, 11139152)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		c = e
		goto b
	}
	ai = Fn51970(m, b+48, 11139160, 11139168)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		c = e
		goto b
	}
	ak = Fn51970(m, b+48, 11139176, 11139184)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		c = e
		goto b
	}
	am = Fn51970(m, b+48, 11139192, 11139200)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		c = e
		goto b
	}
	ao = Fn51970(m, b+48, 11139208, 11139216)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		c = e
		goto b
	}
	aq = Fn51970(m, b+48, 11139224, 11139232)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		c = e
		goto b
	}
	as = Fn51970(m, b+48, 11139240, 11139248)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		c = e
		goto b
	}
	au = Fn51970(m, b+48, 11139256, 11139264)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		c = e
		goto b
	}
	aw = Fn51970(m, b+48, 11139272, 11139280)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		c = e
		goto b
	}
	ay = Fn51970(m, b+48, 11139288, 11139296)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		c = e
		goto b
	}
	aA = Fn51970(m, b+48, 11139304, 11139312)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		c = e
		goto b
	}
	aC = Fn51970(m, b+48, 11139320, 11139328)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		c = e
		goto b
	}
	aE = Fn51970(m, b+48, 11139336, 11139344)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		c = e
		goto b
	}
	aG = Fn51972(m, b+48, 14840796, 11139136)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		c = e
		goto b
	}
	d = 0
	*I(p.Add(a, v(u(b))+44)) = d
	*I(p.Add(a, v(u(b))+20)) = d
	*I(p.Add(a, v(u(b))+12)) = l0
	R = 0
	*J(p.Add(a, v(u(b))+36)) = R
	*J(p.Add(a, v(u(b))+28)) = R
	*I(p.Add(a, v(u(b))+16)) = l1
	aI = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(b))+24)) = aI
	y = 11139168
	aJ = Fn51970(m, b+12, y, y)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		c = d
		goto b
	}
	z = 11139184
	aL = Fn51970(m, b+12, z, z)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		c = d
		goto b
	}
	A = 11139200
	aN = Fn51970(m, b+12, A, A)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		c = d
		goto b
	}
	B = 11139216
	aP = Fn51970(m, b+12, B, B)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		c = d
		goto b
	}
	C = 11139232
	aR = Fn51970(m, b+12, C, C)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		c = d
		goto b
	}
	D = 11139248
	aT = Fn51970(m, b+12, D, D)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		c = d
		goto b
	}
	E = 11139264
	aV = Fn51970(m, b+12, E, E)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		c = d
		goto b
	}
	F = 11139280
	aX = Fn51970(m, b+12, F, F)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		c = d
		goto b
	}
	G = 11139296
	aZ = Fn51970(m, b+12, G, G)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		c = d
		goto b
	}
	H = 11139312
	a1 = Fn51970(m, b+12, H, H)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		c = d
		goto b
	}
	K = 11139328
	a3 = Fn51970(m, b+12, K, K)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		c = d
		goto b
	}
	a5 = Fn51976(m, b+48, 11139136)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = a5
	a7 = Fn24365(m, b+24, b+4)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		c = d
		goto b
	}
	*I(p.Add(a, v(u(b))+8)) = x
	*I(p.Add(a, v(u(b))+4)) = k
	l = Fn51974(m, b+12, 11139152, b+4)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(b))+40))
	if L != 0 {
		goto g
	}
	*I(p.Add(a, v(u(b))+40)) = l
	N = l
h:
	if l2 == 0 {
		g = N
		goto d
	}
	f = Fn51973(m, b+12, 11139200, l2)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if f == 0 {
		c = d
		goto b
	}
	O = *I(p.Add(a, v(u(b))+40))
	if O != 0 {
		goto i
	}
	*I(p.Add(a, v(u(b))+40)) = f
	g = f
d:
	if l3 == 0 {
		goto c
	}
	if g != 0 {
		goto j
	}
	*I(p.Add(a, v(u(b))+40)) = l3
c:
	bn = Fn51975(m, b+12, 11139200)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		c = d
		goto b
	}
	bp = Fn51975(m, b+12, 11139184)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 0 {
		c = d
		goto b
	}
	br = Fn51975(m, b+12, 11139232)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		c = d
		goto b
	}
	bt = Fn51975(m, b+12, 11139344)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 0 {
		c = d
		goto b
	}
	bv = Fn51977(m, b+12)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(bx)), 4, 4))) = 29
	c = bv
b:
	m.G0 = b + 96
	return c
a:
	return 0
g:
	ba = *I(p.Add(a, v(u(b))+16))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 12, 4)))
	bc = *I(p.Add(a, v(u(b))+12))
	n = Fn24362(m, bb, bc, L, l)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+40)) = n
	if n == 0 {
		c = d
		goto b
	}
	N = n
	goto h
i:
	bf = *I(p.Add(a, v(u(b))+16))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 12, 4)))
	bh = *I(p.Add(a, v(u(b))+12))
	o = Fn24362(m, bg, bh, O, f)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+40)) = o
	if o == 0 {
		c = d
		goto b
	}
	g = o
	goto d
j:
	bj = *I(p.Add(a, v(u(b))+16))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 12, 4)))
	bl = *I(p.Add(a, v(u(b))+12))
	P = Fn24362(m, bk, bl, g, l3)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+40)) = P
	if P == 0 {
		c = d
		goto b
	}
	goto c
	goto c
}
func Fn52370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bn, c, an, ao, e, bo, bp, bq, br, bs, bt, ap, bu, bv, bw, bx i
	var by, f, bz, bA, bB, bC, bD, aq, bE, bF, bG, bH, bI, bJ, bK, bL i
	var bM, bN, bO, bP, bQ, bR, bS, bT, ar, as, at, bU, bV, bW, bX, bY i
	var au, bZ, av, b0, aw, ax, ay, S, az, aA, T, F, V, G, W, X i
	var aB, b1, aC, b2, aD, aE, Y, aF, aG, aH, b3, Z, aI, aa, aJ, b4 i
	var H, K, aK, aL, ab, aM, ac, b5, L, y, aN, b6, b7, b8, b9, ca i
	var aO, ad, cb, aP, cc, aQ, aR, aS, aT, w, ae, aU, cd, aV, N, aW i
	var ce, cf, cg, ch, ci, cj, ck, cl, af, cm, aX, aY, aZ, cn, g, x i
	var a0, s, t, ag, a1, ah, co, cp, z, ai, cq, a2, aj, a3, n, o i
	var a4, cr, cs, ct, cu, cv, cw, O, cx, cy, cz, cA, cB, P i
	var cC, cD, cE, cF, cG, a5, a6, a7, a8, a9, ba, bb, bc, bd, h, l j
	var Q, be, bf, A, C, q, r, bg, bh, bi, bj, bk, bl, cH j
	var E, cI, bm, ak, al, R, am d
	_, _, _ = bq, bv, cy
	bn = m.G0
	c = bn - 128
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = 0
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	ao = an & 127
	if l2 != 0 {
		goto t
	}
	e = 14844908
u:
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if bo != 0 {
		goto i
	}
	if an&125 == 12 {
		goto v
	}
	if 5 < u(ao+-3) {
		goto i
	}
v:
	bp = *I(p.Add(a, u(l0)))
	bq = 0
	br = *I(p.Add(a, base.MemoryEA(m, 0, 18399636, 4)))
	*I(p.Add(a, u(c))) = br
	*I(p.Add(a, v(u(c))+4)) = bp
	bs = *I(p.Add(a, k[20]))
	m.T0[bs].(func(*base.Module, i, i, i))(m, 1, 74, c)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	P = 5
g:
	m.G0 = c + 128
	return P
i:
	if l1 == 0 {
		goto e
	}
	if l3 == 0 {
		f = l1
		goto j
	}
	ap = *I(p.Add(a, v(u(l0))+16))
	if ap != 0 {
		f = ap
		goto j
	}
	bu = *I(p.Add(a, u(l0)))
	bv = 0
	bw = *I(p.Add(a, base.MemoryEA(m, 0, 18399636, 4)))
	*I(p.Add(a, v(u(c))+16)) = bw
	*I(p.Add(a, v(u(c))+20)) = bu
	bx = *I(p.Add(a, k[20]))
	m.T0[bx].(func(*base.Module, i, i, i))(m, 1, 75, c+16)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	P = 10
	goto g
t:
	e = l2
	goto u
a:
	return 0
f:
	cx = *I(p.Add(a, u(l0)))
	cy = 0
	cz = *I(p.Add(a, base.MemoryEA(m, 0, 18399636, 4)))
	*I(p.Add(a, v(u(c))+32)) = cz
	*I(p.Add(a, v(u(c))+36)) = e
	*I(p.Add(a, v(u(c))+40)) = cx
	cA = *I(p.Add(a, k[20]))
	m.T0[cA].(func(*base.Module, i, i, i))(m, 1, 77, c+32)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	P = O
	goto g
d:
	O = 13
	goto f
e:
	cu = *I(p.Add(a, u(l0)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	Fn52358(m, cu, cv)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	P = 0
	goto g
j:
	bz = 0
	*B(p.Add(a, v(u(c))+115)) = b(bz)
	switch ao + -2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7, 14:
		goto D
	case 8:
		goto E
	default:
	case 10:
		goto F
	case 11:
		goto G
	case 12:
		goto H
	case 13:
		goto I
	}
b:
	ct = *I(p.Add(a, v(u(c))+116))
	if ct == 0 {
		goto e
	}
	O = 9
	goto f
x:
	cH = Fn52377(m, e, l3, l0, c+116)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = u(cH)
	goto b
I:
	af = *I(p.Add(a, v(u(l0))+20))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	aX = Fn9478(m, e)
	a = m.M
	aY = c + 124
	aZ = 0
	cn = m.G0
	g = cn - 16
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4))) = aZ
	if aX != 0 {
		goto J
	}
	bj = ba
	bk = 0
	bl = -1
K:
	m.G0 = g + 16
	*J(p.Add(a, u(f))) = (bk | bj) & bl
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	if cr != 0 {
		goto d
	}
	goto b
G:
	aO = *I(p.Add(a, v(u(l0))+20))
	ad = c + 116
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	if cb == 0 {
		goto k
	}
	aP = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = aP
	cc = i(*B(p.Add(a, u(e))))
	if cc != 0 {
		goto L
	}
	a7 = 0
M:
	*I(p.Add(a, u(ad))) = 0
	a8 = a7
N:
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = a8
	cf = *I(p.Add(a, v(u(c))+116))
	if cf == 0 {
		goto e
	}
	cg = Fn9461(m, e, c+124, 10)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 1))))
	if cj != 0 {
		goto d
	}
	a9 = base.I64_extend_i32_s(cg)
	ck = *I(p.Add(a, v(u(l0))+20))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 4)))
	if base.B2i32(j(v(j(v(a9)>>1))>>(uint(base.I64_extend_i32_u(cl+-1))%64)) == 0) == 0 {
		goto d
	}
	*J(p.Add(a, u(f))) = a9
	goto e
F:
	av = *I(p.Add(a, v(u(l0))+20))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if b0 != 0 {
		goto O
	}
	y = 0
l:
	if y != 0 {
		goto P
	}
	aN = Fn9460(m, e, c+124, 10)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 1))))
	if b8 != 0 {
		goto d
	}
	b9 = *I(p.Add(a, v(u(l0))+20))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 4)))
	if u(ca) <= u(aN) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = aN
	goto b
E:
	if e == 14844908 {
		goto b
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, bX)
	a = m.M
	bY = *I(p.Add(a, base.MemoryEA(m, 0, 18401536, 4)))
	au = Fn52209(m, bY, e, 16)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*I(p.Add(a, u(f))) = au
	if au != 0 {
		goto b
	}
	O = 8
	goto f
D:
	if e == 14844908 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = e
	goto b
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = e + 1000
	E = Fn65650(m, e, c+120, c+124)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *I(p.Add(a, v(u(c))+120))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 1))))
	if bP != 0 {
		goto Q
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	if bQ == 0 {
		goto R
	}
Q:
	bR = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(c))+64)) = bR
	bS = *I(p.Add(a, base.MemoryEA(m, 0, 14844900, 4)))
	m.T0[bS].(func(*base.Module, i, i, i))(m, 1, 84, c+64)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+116)) = 13
	am = d(0)
m:
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = am
	goto b
C:
	cG = Fn52376(m, e, l3, l0, c+116)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = cG
	goto b
B:
	cF = Fn52377(m, e, l3, l0, c+116)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = cF
	goto b
A:
	cE = Fn52376(m, e, l3, l0, c+116)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = u(cE)
	goto b
z:
	cD = Fn52377(m, e, l3, l0, c+116)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = u(cD)
	goto b
y:
	cC = Fn52376(m, e, l3, l0, c+116)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = u(cC)
	goto b
w:
	if l4 == 0 {
		goto S
	}
	bA = Fn52372(m, e, c+115)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aq = bA
T:
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(aq)
	bE = i(*B(p.Add(a, v(u(c))+115)))
	if bE != 1 {
		goto b
	}
	bF = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(c))+48)) = bF
	*I(p.Add(a, v(u(c))+52)) = e
	bG = *I(p.Add(a, base.MemoryEA(m, 0, 14844900, 4)))
	m.T0[bG].(func(*base.Module, i, i, i))(m, 2, 76, c+48)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
S:
	bC = Fn52373(m, e, c+115)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aq = bC
	goto T
R:
	if l3 == 0 {
		goto n
	}
	ar = *I(p.Add(a, v(u(l0))+12))
	cI = *D(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	if base.F64_gt(cI, E) == 0 {
		goto n
	}
	*D(p.Add(a, u(ar))) = E
n:
	bm = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	as = base.F64_ne(ak, d(0)) & base.F64_gt(E, ak)
	if as != 0 {
		goto U
	}
	al = E
V:
	at = base.F64_lt(al, bm)
	if at != 0 {
		goto W
	}
	R = al
X:
	if as != 0 {
		goto Y
	}
	if at == 0 {
		am = R
		goto m
	}
Y:
	bU = *I(p.Add(a, u(l0)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = R
	*I(p.Add(a, v(u(c))+80)) = bU
	*D(p.Add(a, v(u(c))+88)) = E
	bV = *I(p.Add(a, base.MemoryEA(m, 0, 14844900, 4)))
	m.T0[bV].(func(*base.Module, i, i, i))(m, 2, 83, c+80)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	am = R
	goto m
U:
	al = ak
	goto V
W:
	R = bm
	goto X
P:
	if 0 <= y {
		goto Z
	}
	O = 3
	goto f
O:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	if ax != 0 {
		goto aa
	}
	ay = 0
	ab = ay
	aM = ay
ab:
	ac = 0
	if ab == ac {
		L = ac
		goto h
	}
	b5 = i(*B(p.Add(a, u(e))))
	if b5 == 0 {
		L = ac
		goto h
	}
	if ab != 1 {
		L = -1
		goto h
	}
	L = aM + 1
h:
	y = L
	goto l
aa:
	S = 0
	az = *I(p.Add(a, base.MemoryEA(m, 44, 15078284, 4)))
	aA = i(*B(p.Add(a, u(e))))
	T = ax
	F = S
	V = S
	G = S
ac:
	if aA&255 != 0 {
		goto ad
	}
	aG = e
	aH = T
ae:
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	Z = aG
	aI = b3
af:
	if aI&255 != 0 {
		goto ag
	}
	aa = Z
ah:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if aJ == 32 {
		goto ai
	}
	if aJ == 0 {
		goto aj
	}
	H = F
	K = V
o:
	aK = G + 1
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aw+aK<<2)), 0, 4)))
	if aL != 0 {
		T = aL
		F = H
		V = K
		G = aK
		goto ac
	}
	ab = H
	aM = K
	goto ab
ad:
	W = e
	X = T
	aB = aA
ak:
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(az+aB&255)), 0, 1))))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(az+aC)), 0, 1))))
	if b1 != b2 {
		Z = W
		aI = aC
		goto af
	}
	aD = 1
	aE = X + aD
	Y = W + aD
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if aF != 0 {
		W = Y
		X = aE
		aB = aF
		goto ak
	}
	aG = Y
	aH = aE
	goto ae
ag:
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if b4 != 0 {
		H = F
		K = V
		goto o
	}
	H = F + 1
	K = G
	goto o
ai:
	aa = aa + 1
	goto ah
aj:
	y = G + 1
	goto l
Z:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = y + -1
	goto b
k:
	a8 = 0
	goto N
L:
	aQ = e
	aR = aP
	a5 = 0
	aS = e
al:
	aT = aR + 1
	*I(p.Add(a, u(ad))) = aT
	w = aS
am:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if ae == 0 {
		N = w
		goto p
	}
	if ae == 44 {
		goto q
	}
	if ae == 61 {
		goto q
	}
	w = w + 1
	goto am
an:
	a7 = a6
	goto M
p:
	aW = Fn52319(m, aQ, aO, 8)
	a = m.M
	if aW < 1 {
		goto k
	}
	a6 = j(1)<<(uint(base.I64_extend_i32_u(aW+-1))%64) | a5
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if ce != 0 {
		aQ = N
		aR = aT
		a5 = a6
		aS = N
		goto al
	}
	goto an
ao:
	aU = w + 1
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))))
	if cd != 0 {
		goto ap
	}
	aV = w
aq:
	N = aV
	goto p
q:
	goto ao
ap:
	aV = aU
	goto aq
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = e
	x = e + aX
	a0 = Fn52323(m, af, g+12, x)
	a = m.M
	if 1 <= a0 {
		goto ar
	}
	bc = 0
	n = e
	o = aZ
	q = bc
	r = bc
c:
	*I(p.Add(a, u(aY))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 4))) = x - n
	a4 = o
	bg = q
	bh = r
as:
	if a4&1 != 0 {
		goto at
	}
	bi = ba
au:
	bj = bi
	bk = bg
	bl = bh ^ -1
	goto K
ar:
	bd = 0
	s = e
	t = 0
	h = bd
	l = bd
	ag = a0
av:
	if ag != cm {
		goto aw
	}
	a1 = 1
	if t&a1 == 0 {
		A = h
		C = l
		z = a1
		goto r
	}
	n = s
	o = 1
	q = h
	r = l
	goto c
ax:
	n = aj
	o = z
	q = A
	r = C
	goto c
r:
	ai = *I(p.Add(a, v(u(g))+12))
	if u(ai) < u(x) {
		goto ay
	}
	a4 = z
	bg = A
	bh = C
	goto as
aw:
	Q = j(1) << (uint(base.I64_extend_i32_u(ag+-1)) % 64)
	if Q&(h|l) != 0 {
		n = s
		o = t
		q = h
		r = l
		goto c
	}
	ah = *I(p.Add(a, v(u(g))+12))
	if u(x) <= u(ah) {
		n = s
		o = t
		q = h
		r = l
		goto c
	}
	*I(p.Add(a, v(u(g))+12)) = ah + 1
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	if co != 61 {
		n = s
		o = t
		q = h
		r = l
		goto c
	}
	cp = Fn52323(m, 14844856, g+12, x)
	a = m.M
	switch cp {
	case 0:
		n = s
		o = t
		q = h
		r = l
		goto c
	case 1:
		goto s
	case 2:
		goto az
	default:
	}
	if Q&bb == 0 {
		goto s
	}
az:
	be = Q | h
	bf = l
aA:
	A = be
	C = bf
	z = t
	goto r
s:
	be = h
	bf = Q | l
	goto aA
ay:
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	if cq != 44 {
		n = s
		o = z
		q = A
		r = C
		goto c
	}
	a2 = 1
	aj = ai + a2
	*I(p.Add(a, v(u(g))+12)) = aj
	a3 = Fn52323(m, af, g+12, x)
	a = m.M
	if a2 <= a3 {
		s = aj
		t = z
		h = A
		l = C
		ag = a3
		goto av
	}
	goto ax
at:
	bi = bb
	goto au
}
func Fn52498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aR, h, g, aS, c, ai, aT, k, aU, aj, ak, s, t, aV, U, z i
	var al, aW, V, W, aX, X, am, aY, an, aZ, ao, a0, ap, aq, w, d i
	var a1, ar, as, a2, A, at, a3, au, a4, av, aw, r, a5, a6, l, x i
	var a7, C, ax, a8, a9, Y, D, e, ba, Z, ay, bb, bc, aa, az, ab i
	var bd, aA, aB, be, aC, bf, bg, E, G, H, aD, bh, K, aE, L, n i
	var N, O, bi, y, P, bj, bk, bl, bm, bn, ac, Q, aF, o, aG, bo i
	var q, R, aH, aI, ad, bp, aJ, T, aK, bq, ae, br, aL, bs, af, ag i
	var ah, bt, aM, aN i
	var bu, aO, bv, bw j
	var aP, aQ, bx f
	aR = m.G0
	h = aR - 16
	m.G0 = h
	g = Fn12247(m, l1, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto e
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto p
	}
	w = 0
b:
	d = Fn9012(m, 32)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto e
	}
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aO = 0
	*J(p.Add(a, u(l3))) = aO
	ar = 8
	as = l3 + ar
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	A = 0
	*I(p.Add(a, u(as))) = A
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, u(l4))) = aO
	at = l4 + ar
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	*I(p.Add(a, u(at))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = g
	*I(p.Add(a, u(d))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = bu
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = a2
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 8))) = bv
	*I(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 4))) = a3
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = l1
	aP = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	au = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))) = b(au)
	a4 = *I(p.Add(a, v(u(l1))+12))
	aQ = base.F32_convert_i32_u(a4 + au)
	if c == A {
		goto q
	}
	if base.F32_lt(base.F32_mul(aP, base.F32_convert_i32_u(c)), aQ) == 0 {
		q = c
		R = w
		goto c
	}
q:
	av = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	aw = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(aQ, aP)))
	if u(aw) < u(av) {
		goto r
	}
	r = aw
s:
	if r == 1 {
		l = 2
		goto f
	}
	if r&(r+-1) != 0 {
		goto t
	}
	l = r
f:
	x = *I(p.Add(a, v(u(l1))+4))
	if u(x) < u(l) {
		e = l
		goto u
	}
	if u(x) <= u(l) {
		goto a
	}
	a7 = *I(p.Add(a, v(u(l1))+12))
	bx = *F(p.Add(a, v(u(l1))+16))
	C = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(a7), bx)))
	if u(x) < 3 {
		goto g
	}
	if 1 < u(base.I32_popcnt(x)) {
		goto g
	}
	if u(C) < 2 {
		goto v
	}
	ax = i(1) << (uint(32-base.I32_clz(C+-1)) % 32)
w:
	Y = ax
x:
	if u(Y) < u(l) {
		goto y
	}
	D = Y
z:
	if u(x) <= u(D) {
		goto a
	}
	if D == 0 {
		goto A
	}
	e = D
u:
	if u(e) < 1073741824 {
		goto B
	}
	Fn9770(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(aM)
	*I(p.Add(a, u(l0))) = aN
	m.G0 = h + 16
	return
p:
	ai = base.I32_popcnt(c)
	if 1 < u(ai) {
		goto C
	}
	k = (c + -1) & g
i:
	aU = *I(p.Add(a, u(l1)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(aU+k<<2)), 0, 4)))
	if aj == 0 {
		w = k
		goto b
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	if ak == 0 {
		w = k
		goto b
	}
	s = ak
D:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t == g {
		goto E
	}
	if 1 < u(ai) {
		goto F
	}
	U = t & (c + -1)
j:
	if U != k {
		w = k
		goto b
	}
G:
	aq = *I(p.Add(a, u(s)))
	if aq != 0 {
		s = aq
		goto D
	}
	w = k
	goto b
C:
	if u(g) < u(c) {
		k = g
		goto i
	}
	aT = base.I32_rem_u_s(g, c)
	k = aT
	goto i
E:
	z = s + 8
	al = 0
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if V < al {
		goto H
	}
	W = V
I:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if X < 0 {
		goto J
	}
	am = X
K:
	if W != am {
		ap = al
		goto L
	}
	aY = *I(p.Add(a, u(z)))
	if V < 0 {
		goto M
	}
	an = z
N:
	aZ = *I(p.Add(a, u(l2)))
	if X < 0 {
		goto O
	}
	ao = l2
P:
	a0 = Fn9463(m, an, ao, W)
	a = m.M
	ap = base.B2i32(a0 == 0)
L:
	if ap == 0 {
		goto G
	}
	aM = 0
	aN = s
	goto h
F:
	if u(t) < u(c) {
		U = t
		goto j
	}
	aV = base.I32_rem_u_s(t, c)
	U = aV
	goto j
H:
	W = aW
	goto I
J:
	am = aX
	goto K
M:
	an = aY
	goto N
O:
	ao = aZ
	goto P
c:
	aH = *I(p.Add(a, u(l1)))
	aI = aH + R<<2
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if ad != 0 {
		goto Q
	}
	bp = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, u(d))) = bp
	*I(p.Add(a, v(u(l1))+8)) = d
	*I(p.Add(a, u(aI))) = l1 + 8
	aJ = *I(p.Add(a, u(d)))
	if aJ == 0 {
		goto k
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 4)))
	aK = q + -1
	if q&aK != 0 {
		goto R
	}
	ae = T & aK
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(aH+ae<<2)), 0, 4))) = d
k:
	aL = 1
	bs = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = bs + aL
	af = 0
	*I(p.Add(a, v(u(h))+4)) = af
	ag = h + 4
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = af
	if ah == af {
		goto S
	}
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 1))))
	if bt != 1 {
		goto T
	}
	Fn15483(m, ah+8)
	a = m.M
T:
	Fn9018(m, ah, 32)
	a = m.M
S:
	aM = aL
	aN = d
	goto h
a:
	o = *I(p.Add(a, v(u(l1))+4))
	aG = o + -1
	if o&aG != 0 {
		goto U
	}
	q = o
	R = aG & g
	goto c
V:
	aC = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = ay
	if aC == 0 {
		E = ay
		goto W
	}
	bf = *I(p.Add(a, v(u(l1))+4))
	Fn9018(m, aC, bf<<2)
	a = m.M
	bg = *I(p.Add(a, u(l1)))
	E = bg
W:
	*I(p.Add(a, v(u(l1))+4)) = e
	if Z == 0 {
		goto X
	}
	base.MemoryFill(m, E, i(0), Z)
X:
	G = *I(p.Add(a, v(u(l1))+8))
	if G == 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	aD = base.I32_popcnt(e)
	if 1 < u(aD) {
		goto Y
	}
	K = H & (e + -1)
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(E+K<<2)), 0, 4))) = l1 + 8
	aE = *I(p.Add(a, u(G)))
	if aE == 0 {
		goto a
	}
	L = K
	n = aE
	N = G
Z:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if 1 < u(aD) {
		goto aa
	}
	y = O & (e + -1)
n:
	if y != L {
		goto ab
	}
	ac = L
	Q = n
o:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if aF != 0 {
		L = ac
		n = aF
		N = Q
		goto Z
	}
	goto a
A:
	aA = *I(p.Add(a, u(l1)))
	aB = 0
	*I(p.Add(a, u(l1))) = aB
	if aA == aB {
		goto ac
	}
	be = *I(p.Add(a, v(u(l1))+4))
	Fn9018(m, aA, be<<2)
	a = m.M
ac:
	*I(p.Add(a, v(u(l1))+4)) = 0
	goto a
d:
	bc = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	aa = h + 4
	az = 0
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	*I(p.Add(a, u(aa))) = az
	if ab == az {
		goto ad
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 1))))
	if bd != 1 {
		goto ae
	}
	Fn15483(m, ab+8)
	a = m.M
ae:
	Fn9018(m, ab, 32)
	a = m.M
ad:
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
	goto e
r:
	r = av
	goto s
t:
	a5 = Fn7927(m, r)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto d
	}
	l = a5
	goto f
g:
	a8 = Fn7927(m, C)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto d
	}
	Y = a8
	goto x
v:
	ax = C
	goto w
y:
	D = l
	goto z
B:
	Z = e << 2
	ay = Fn9012(m, Z)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto d
	}
	goto V
Y:
	if u(H) < u(e) {
		K = H
		goto m
	}
	bh = base.I32_rem_u_s(H, e)
	K = bh
	goto m
aa:
	if u(O) < u(e) {
		y = O
		goto n
	}
	bi = base.I32_rem_u_s(O, e)
	y = bi
	goto n
ab:
	P = E + y<<2
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if bj == 0 {
		*I(p.Add(a, u(P))) = N
		ac = y
		Q = n
		goto o
	}
	bk = *I(p.Add(a, u(n)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = bk
	bl = *I(p.Add(a, u(P)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	*I(p.Add(a, u(n))) = bm
	bn = *I(p.Add(a, u(P)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4))) = n
	ac = L
	Q = N
	goto o
U:
	if !(u(o) <= u(g)) {
		q = o
		R = g
		goto c
	}
	bo = base.I32_rem_u_s(g, o)
	q = o
	R = bo
	goto c
Q:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(d))) = br
	*I(p.Add(a, u(ad))) = d
	goto k
R:
	if u(T) < u(q) {
		ae = T
		goto l
	}
	bq = base.I32_rem_u_s(T, q)
	ae = bq
	goto l
}
func Fn53544(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var K, at, c, t, au, l, av, n, aw, ax, ay, az, aA, o, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, d, w, L, aO, N i
	var aP, O, aQ, x, P, aR, aS, q, y, aT, z, aU, Q, R, T, r i
	var aV, U, aW, aX, k, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 i
	var e, V, a9, W, ba, A, X, bb, Y, bc, bd, Z, f, g, aa, be i
	var ab, ac, bf, ad, ae, C, af, ag, bg, ah, ai, aj, ak, bh, al, am i
	var an, bi, ao, ap, h, bj, bk, bl, bm, bn, bo, bp, bq, br, aq, bs i
	var bt, s, ar, as, D, E, bu, bv, bw, bx, by, bz, bA, bB, bC, bD i
	var bE, bF, bG, bH, bI, bJ, bK, F, bL, bM, bN, bO, bP, G, bQ, bR j
	var bS, bT, H, bU, bV j
	K = l6
	at = m.G0
	c = at - 64
	m.G0 = c
	t = l0 + 48
	Fn8039(m, t)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l2
	*J(p.Add(a, v(u(c))+8)) = l1
	l = Fn9646(m, c+20, l3)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	n = c + 32
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(l4)), 11, 1))))
	if aw < 0 {
		goto g
	}
	bE = *J(p.Add(a, u(l4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = bE
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l4+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = ax
h:
	o = c + 44
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(l5)), 11, 1))))
	if aB < 0 {
		goto i
	}
	bF = *J(p.Add(a, u(l5)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = bF
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = aC
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))) = b(K)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if u(w) <= u(d) {
		goto k
	}
	bI = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = bI
	L = 8
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+L)), 0, 4))) = aO
	N = l + L
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+20)), 0, 4))) = aP
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 8))) = bJ
	O = c + 40
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 4))) = aQ
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = bK
	x = 0
	*I(p.Add(a, u(N))) = x
	F = 0
	*J(p.Add(a, u(l))) = F
	*I(p.Add(a, u(O))) = x
	*J(p.Add(a, u(n))) = F
	P = c + 52
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+44)), 0, 4))) = aR
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 8))) = bL
	*J(p.Add(a, u(o))) = F
	*I(p.Add(a, u(P))) = x
	aS = i(*B(p.Add(a, v(u(c))+56)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 1))) = b(aS)
	E = d + 56
c:
	*I(p.Add(a, v(u(l0))+40)) = E
	bu = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < bu {
		goto l
	}
	bv = *I(p.Add(a, v(u(c))+44))
	bw = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, bv, bw&2147483647)
	a = m.M
l:
	bx = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < bx {
		goto m
	}
	by = *I(p.Add(a, v(u(c))+32))
	bz = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, by, bz&2147483647)
	a = m.M
m:
	bA = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < bA {
		goto n
	}
	bB = *I(p.Add(a, u(l)))
	bC = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, bB, bC&2147483647)
	a = m.M
n:
	Fn8040(m, t)
	a = m.M
	bD = m.ExcPending
	if bD == 0 {
		m.G0 = c + 64
		return
	}
a:
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	e = U + y
	bO = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = bO
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	G = 0
	*J(p.Add(a, u(l))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 8))) = bP
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(n))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = bQ
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 8))) = bR
	V = 8
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+V)), 0, 4))) = a9
	W = l + V
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	A = 0
	*I(p.Add(a, u(W))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(e+20)), 0, 4))) = ba
	X = c + 40
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, u(X))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 4))) = bb
	Y = c + 52
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+44)), 0, 4))) = bc
	*I(p.Add(a, u(Y))) = A
	*J(p.Add(a, u(o))) = G
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 1))) = b(K)
	bd = base.I32_div_s(y, i(-56))
	Z = e + bd*56
	if q == d {
		s = q
		ar = w
		goto p
	}
	f = q
	g = Z
q:
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = bS
	aa = 8
	be = *I(p.Add(a, base.MemoryEA(m, v(u(f+aa)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+aa)), 0, 4))) = be
	ab = 20
	ac = f + ab
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+ab)), 0, 4))) = bf
	ad = 12
	ae = f + ad
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+ad)), 0, 8))) = bT
	C = 0
	*I(p.Add(a, u(ac))) = C
	H = 0
	*J(p.Add(a, u(ae))) = H
	af = 32
	ag = f + af
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+af)), 0, 4))) = bg
	ah = 24
	ai = f + ah
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+ah)), 0, 8))) = bU
	*J(p.Add(a, u(ai))) = H
	*I(p.Add(a, u(ag))) = C
	aj = 44
	ak = f + aj
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+aj)), 0, 4))) = bh
	al = 36
	am = f + al
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+al)), 0, 8))) = bV
	*J(p.Add(a, u(am))) = H
	*I(p.Add(a, u(ak))) = C
	an = 48
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+an)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+an)), 0, 1))) = b(bi)
	ao = 56
	ap = f + ao
	if ap != d {
		f = ap
		g = g + ao
		goto q
	}
	h = q
r:
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 47, 1))))
	if -1 < bj {
		goto s
	}
	bk = *I(p.Add(a, v(u(h))+36))
	bl = *I(p.Add(a, v(u(h))+44))
	Fn9018(m, bk, bl&2147483647)
	a = m.M
s:
	bm = i(*S(p.Add(a, v(u(h))+35)))
	if -1 < bm {
		goto t
	}
	bn = *I(p.Add(a, v(u(h))+24))
	bo = *I(p.Add(a, v(u(h))+32))
	Fn9018(m, bn, bo&2147483647)
	a = m.M
t:
	bp = i(*S(p.Add(a, v(u(h))+23)))
	if -1 < bp {
		goto u
	}
	bq = *I(p.Add(a, v(u(h))+12))
	br = *I(p.Add(a, v(u(h))+20))
	Fn9018(m, bq, br&2147483647)
	a = m.M
u:
	aq = h + 56
	if aq != d {
		h = aq
		goto r
	}
	bs = *I(p.Add(a, v(u(l0))+44))
	bt = *I(p.Add(a, v(u(l0))+36))
	s = bt
	ar = bs
p:
	*I(p.Add(a, v(u(l0))+36)) = Z
	as = 56
	D = e + as
	*I(p.Add(a, v(u(l0))+40)) = D
	*I(p.Add(a, v(u(l0))+44)) = U + r*as
	if s == 0 {
		E = D
		goto c
	}
	Fn9018(m, s, ar-s)
	a = m.M
	E = D
	goto c
b:
	a7 = i(m.ExcTag)
	bN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn8040(m, t)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(bN)
		m.ExcPending = 1
	}
	goto a
e:
	aK = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < aL {
		goto v
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aN = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, aM, aN&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto b
g:
	ay = *I(p.Add(a, u(l4)))
	az = *I(p.Add(a, v(u(l4))+4))
	Fn7948(m, n, ay, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto e
	}
	goto h
i:
	aD = *I(p.Add(a, u(l5)))
	aE = *I(p.Add(a, v(u(l5))+4))
	Fn7948(m, o, aD, aE)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		goto j
	}
	aG = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < aH {
		goto w
	}
	aI = *I(p.Add(a, v(u(c))+32))
	aJ = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(bG)
		m.ExcPending = 1
	}
	goto e
k:
	q = *I(p.Add(a, v(u(l0))+36))
	y = d - q
	aT = base.I32_div_s(y, i(56))
	z = aT + 1
	if u(z) < 76695845 {
		goto x
	}
	Fn53545(m)
	a = m.M
	aU = m.ExcPending
	if aU == 0 {
		goto d
	}
f:
	aX = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	k = c + 8
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 47, 1))))
	if -1 < aY {
		goto y
	}
	aZ = *I(p.Add(a, v(u(k))+36))
	a0 = *I(p.Add(a, v(u(k))+44))
	Fn9018(m, aZ, a0&2147483647)
	a = m.M
y:
	a1 = i(*S(p.Add(a, v(u(k))+35)))
	if -1 < a1 {
		goto z
	}
	a2 = *I(p.Add(a, v(u(k))+24))
	a3 = *I(p.Add(a, v(u(k))+32))
	Fn9018(m, a2, a3&2147483647)
	a = m.M
z:
	a4 = i(*S(p.Add(a, v(u(k))+23)))
	if -1 < a4 {
		goto A
	}
	a5 = *I(p.Add(a, v(u(k))+12))
	a6 = *I(p.Add(a, v(u(k))+20))
	Fn9018(m, a5, a6&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(bM)
		m.ExcPending = 1
	}
	goto b
x:
	Q = base.I32_div_s(w-q, i(56))
	R = Q << 1
	if u(z) < u(R) {
		goto B
	}
	T = z
C:
	if u(Q) < 38347922 {
		goto D
	}
	r = 76695844
E:
	if u(r) < 76695845 {
		goto F
	}
	Fn9770(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto f
	}
	goto d
F:
	U = Fn9012(m, r*56)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto f
	}
	goto o
B:
	T = R
	goto C
D:
	r = T
	goto E
}
func Fn53579(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, c, K, k, L, o, e, q, N, r, s, O, t, P, Q, R i
	var T, U, V, W, X, Y, w, Z, x, y, d, aa, ab, n, z, ac i
	var A, f, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq i
	var ar, C, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF i
	var aG, D, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU i
	var aV, aW, aX, aY, l, aZ, g, a0, a1, E, a2, a3, a4, a5, a6, a7 i
	var a8, a9, F, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm i
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC i
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN j
	_, _, _, _, _, _, _, _, _, _, _ = L, P, X, a0, a4, a6, a8, bc, be, bh, br
	G = m.G0
	c = G - 192
	m.G0 = c
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	L = base.B2i32(k < 0)
	if k < 0 {
		goto g
	}
	o = k
h:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if r < 0 {
		goto i
	}
	s = r
j:
	if u(o) <= u(s) {
		goto k
	}
	O = *I(p.Add(a, u(l1)))
	if k < 0 {
		goto l
	}
	t = l1
m:
	P = Fn57587(m, t, 0, c+12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if R == 6 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = 0
	T = Fn53499(m, l1, 1, c+176)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	if T == 0 {
		goto o
	}
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	Fn15182(m, V+88, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
p:
	w = *I(p.Add(a, u(e)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if x < 0 {
		goto q
	}
	y = x
r:
	d = Fn7955(m, c+164, c+176, y, -1, c+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if n < 0 {
		goto s
	}
	z = n
t:
	if u(z) < 5 {
		goto f
	}
	ac = *I(p.Add(a, u(d)))
	if n < 0 {
		goto u
	}
	A = d
v:
	f = Fn9646(m, c+12, A)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn53182(m, 1, f)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto w
	}
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < am {
		goto x
	}
	an = *I(p.Add(a, u(f)))
	ao = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, an, ao&2147483647)
	a = m.M
x:
	if ae == 0 {
		goto y
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	ar = i(*H(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 2))))
	*H(p.Add(a, v(u(c))+12)) = h(ar)
	C = c + 16
	as = i(*S(p.Add(a, v(u(d))+11)))
	if as < 0 {
		goto z
	}
	bE = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = bE
	at = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = at
A:
	Fn53633(m, ap, c+12)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto B
	}
	aU = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < aU {
		goto e
	}
	aV = *I(p.Add(a, v(u(c))+16))
	aW = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, aV, aW&2147483647)
	a = m.M
e:
	bI = Fn7923(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8)))
	if bI-bJ < 10000000000 {
		goto f
	}
	l = Fn52838(m, c+12, 3, 12205)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 11150376
	g = l + 4
	a0 = Fn9639(m, g, 1539976, 20)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	E = *I(p.Add(a, v(u(e))+4))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	a3 = *I(p.Add(a, u(E)))
	a4 = Fn8123(m, g, (a2-a3)>>4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	a6 = Fn9639(m, g, 151799, 11)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	a8 = Fn9639(m, g, 1527349, 5)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(e))+12))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	bb = *I(p.Add(a, u(F)))
	bc = Fn8123(m, g, (ba-bb)>>4)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	be = Fn9639(m, g, 151113, 11)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	br = Fn59015(m, l)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto c
	}
	bN = Fn7923(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto c
	}
	bu = *I(p.Add(a, v(u(e))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 8))) = bN
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	bw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 1))) = b(bw)
f:
	bx = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bx {
		goto C
	}
	by = *I(p.Add(a, u(d)))
	bz = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, by, bz&2147483647)
	a = m.M
C:
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 187, 1))))
	if -1 < bA {
		goto D
	}
	bB = *I(p.Add(a, v(u(c))+176))
	bC = *I(p.Add(a, v(u(c))+184))
	Fn9018(m, bB, bC&2147483647)
	a = m.M
D:
	m.G0 = c + 192
	return
d:
	bn = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 187, 1))))
	if -1 < bo {
		goto E
	}
	bp = *I(p.Add(a, v(u(c))+176))
	bq = *I(p.Add(a, v(u(c))+184))
	Fn9018(m, bp, bq&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(bn)
		m.ExcVals[0] = v(bM)
		m.ExcPending = 1
	}
c:
	return
a:
	bj = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < bk {
		goto F
	}
	bl = *I(p.Add(a, u(d)))
	bm = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bl, bm&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
	goto d
n:
	Fn58989(m, 823672, 512239, 11398)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn58989(m, 1468440, 512239, 11397)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	o = K
	goto h
i:
	s = N
	goto j
l:
	t = O
	goto m
o:
	X = Fn9696(m, c+176, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	goto p
q:
	y = Z
	goto r
s:
	z = ab
	goto t
u:
	A = ac
	goto v
w:
	ag = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ah {
		goto G
	}
	ai = *I(p.Add(a, u(f)))
	aj = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
G:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto a
y:
	aC = Fn53372(m, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto e
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	aF = *I(p.Add(a, v(u(e))+8))
	aG = i(*H(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 2))))
	*H(p.Add(a, v(u(c))+12)) = h(aG)
	D = c + 16
	aH = i(*S(p.Add(a, v(u(d))+11)))
	if aH < 0 {
		goto H
	}
	bG = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = bG
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = aI
I:
	Fn53633(m, aE, c+12)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto J
	}
	aR = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < aR {
		goto e
	}
	aS = *I(p.Add(a, v(u(c))+16))
	aT = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, aS, aT&2147483647)
	a = m.M
	goto e
z:
	au = *I(p.Add(a, u(d)))
	av = *I(p.Add(a, v(u(d))+4))
	Fn7948(m, C, au, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto A
B:
	ay = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < az {
		goto K
	}
	aA = *I(p.Add(a, v(u(c))+16))
	aB = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
K:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(bF)
		m.ExcPending = 1
	}
	goto a
H:
	aJ = *I(p.Add(a, u(d)))
	aK = *I(p.Add(a, v(u(d))+4))
	Fn7948(m, D, aJ, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto I
J:
	aN = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < aO {
		goto L
	}
	aP = *I(p.Add(a, v(u(c))+16))
	aQ = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, aP, aQ&2147483647)
	a = m.M
L:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto a
b:
	bg = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bh = Fn59015(m, l)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto a
}
func Fn53802(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) {
	var l u
	a := m.M
	var aV, d, aW, Q, n, s, aX, aY, R, S, aZ, T, a0, a1, a2, W i
	var a3, X, a4, Y, Z, t, a5, a6, aa, ab, a7, ac, a8, a9, ba, ad i
	var bb, ae, bc, e, w, z, bd, A, af, C, D, ag, x, ah, be, ai i
	var o, bf, E, aj, ak, al, am, an, g, bg, bh, bi, ao, ap, F, c i
	var bj, G, bk, y, aq, ar, as, bl, at, bm, bn, bo, H, au, bp, av i
	var aw, ax, q, f, bq, ay, br, az, aA, bs, bt, bu, bv, bw, bx, by i
	var bz, aB, bA, bB, aC, aD, aE, bC, K, L i
	var bD, bE, bF, aF, N, aG, bG, aH, aI, aJ, aK, aL, aM, h, aN, aO j
	var aP, O, P, bH, bI, bJ, bK, bL, aQ, aR, aS, aT, bM, r, aU, bN j
	var bO j
	_, _, _, _, _, _, _ = bx, bD, bE, bF, bJ, bK, bO
	aV = m.G0
	d = aV - 16
	m.G0 = d
	aW = m.G1
	Q = aW + 508
	n = l4
	s = 0
m:
	aX = m.G1
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX+504)), 0, 1))))
	if aY != 0 {
		goto e
	}
	R = m.G1
	S = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(R+504)), 0, 1))) = b(S)
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(R+512)), 0, 1))))
	if aZ&S != 0 {
		goto e
	}
	T = m.G1
	a0 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(T+512)), 0, 1))) = b(a0)
	a1 = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(T+508)), 0, 4))) = a1
e:
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	W = n + a2<<6
	a3 = 64
	bD = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, W, i(64), 8))), base.Ui64(j(1))))
	X = W + a3
	a4 = base.AtomicLoad32_8u(m, n, i(8))
	if a4 != 1 {
		e = n
		w = X
		goto n
	}
	Y = n
	Z = X
o:
	bE = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, Z, i(0), 8))), base.Ui64(j(1))))
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Y, i(12), 4)))))
	a5 = m.G1
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5+504)), 0, 1))))
	if a6 != 0 {
		goto f
	}
	aa = m.G1
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aa+504)), 0, 1))) = b(ab)
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa+512)), 0, 1))))
	if a7&ab != 0 {
		goto f
	}
	ac = m.G1
	a8 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ac+512)), 0, 1))) = b(a8)
	a9 = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ac+508)), 0, 4))) = a9
f:
	ba = i(*B(p.Add(a, u(Q))))
	ad = t + ba<<6
	bb = 64
	bF = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, ad, i(64), 8))), base.Ui64(j(1))))
	ae = ad + bb
	bc = base.AtomicLoad32_8u(m, t, i(8))
	if bc != 0 {
		Y = t
		Z = ae
		goto o
	}
	e = t
	w = ae
n:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	bd = *I(p.Add(a, u(e)))
	aF = 0
	A = 14870720
	N = aF
	aG = aF
p:
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(A+base.I32_wrap_i64(j(v(l1)>>(uint(N)%64)))&255<<6)), 0, 8)))
	aH = bG ^ aG
	aI = N + 8
	if aI != 64 {
		A = A + 8
		N = aI
		aG = aH
		goto p
	}
	af = z + -1
	C = af & base.I32_wrap_i64(aH)
	if u(C+z) <= u(C) {
		goto b
	}
	D = C
	ag = z
q:
	l++
	if l&8191 == 0 {
		base.SpinRelax()
	}
	x = bd + D&af<<4
	aJ = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, x, i(0), 8)))))
	if aJ == l1 {
		goto c
	}
	if aJ != -1 {
		goto r
	}
	aK = -1
	aL = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, x, i(0), 8))), base.Ui64(aK), base.Ui64(l1)))
	if aL == aK {
		goto c
	}
	if aL == l1 {
		goto c
	}
r:
	ah = ag + -1
	if ah != 0 {
		D = D + 1
		ag = ah
		goto q
	}
b:
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	if ai == 0 {
		goto s
	}
	K = ai
	L = s
g:
	bO = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, w, i(0), 8))), base.Ui64(j(1))))
	n = K
	s = L
	goto m
t:
	aC = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), base.Ui32(i(0)), base.Ui32(g)))
	if aC != 0 {
		goto u
	}
	K = g
	L = 1
	goto g
v:
	bK = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, w, i(0), 8))), base.Ui64(j(1))))
	if l5&s != 1 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 890
	*I(p.Add(a, v(u(d))+8)) = 339857
	bL = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, u(d))) = bL
	Fn52839(m, l0+12, d)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4)))))
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ao, i(12), 4)))))
	if ap == 0 {
		goto h
	}
	F = ap
	c = ao
w:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if bj == 0 {
		goto i
	}
	G = 0
x:
	bk = *I(p.Add(a, u(c)))
	y = bk + G<<4
	aQ = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, y, i(0), 8)))))
	if aQ != -1 {
		aT = aQ
		goto y
	}
	aR = -1
	aS = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, y, i(0), 8))), base.Ui64(aR), base.Ui64(j(-2))))
	if aS == aR {
		goto j
	}
	aT = aS
y:
	bM = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, y, i(8), 8)))))
	aq = 0
	r = bM
z:
	ar = base.B2i32(r != 9223372036854775806) | aq
	if ar&1 == 0 {
		goto A
	}
	as = 0
	Fn53802(m, l0, aT, r, as, F, as)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
A:
	aU = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, y, i(8), 8))), base.Ui64(r), base.Ui64(j(9223372036854775805))))
	if aU == r {
		goto j
	}
	aq = ar
	r = aU
	goto z
c:
	aM = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, x, i(8), 8)))))
	if aM == 9223372036854775805 {
		goto b
	}
	h = aM
B:
	l++
	if l&8191 == 0 {
		base.SpinRelax()
	}
	if l3 == 0 {
		O = l2
		goto k
	}
	if 9223372036854775805 < h {
		O = l2
		goto k
	}
	aN = h + l2
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if be != 0 {
		goto C
	}
	aO = aN
D:
	if h == 0-l2 {
		goto E
	}
	aP = aN
F:
	O = aP
k:
	P = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, x, i(8), 8))), base.Ui64(h), base.Ui64(O)))
	if P == h {
		goto v
	}
	if P != 9223372036854775805 {
		h = P
		goto B
	}
	goto b
C:
	aO = 9223372036854775806
	goto D
E:
	aP = aO
	goto F
s:
	o = *I(p.Add(a, v(u(e))+4))
	if u(o) < 1025 {
		goto G
	}
	bf = *I(p.Add(a, u(e)))
	E = bf + 8
	aj = 0
	ak = o
H:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	bH = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, E, i(0), 8)))))
	al = aj + base.B2i32(bH == 9223372036854775806)
	am = ak + -1
	if am != 0 {
		E = E + 16
		aj = al
		ak = am
		goto H
	}
	if u(i(u(o*3)>>2)) < u(al) {
		an = o
		goto I
	}
G:
	an = o << 1
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = an
	g = Fn53717(m, d+8)
	a = m.M
	bg = m.ExcPending
	if bg == 0 {
		goto t
	}
	bh = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bJ = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, w, i(0), 8))), base.Ui64(j(1))))
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
a:
	return
J:
	aB = Fn9036(m, 4)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))) = 9706628
	Fn9040(m, aB, 9706744, 3542)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn58989(m, 1414654, 339857, 914)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = d + 16
	return
h:
	bs = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4))), u(bs))
	bt = base.AtomicLoad32_8u(m, l0, i(40))
	if bt != 1 {
		goto d
	}
	bu = 0
	base.AtomicStore32_8(m, l0, i(40), bu)
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Fn57688(m, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = 0
	by = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[21])) = by + 1
	goto d
i:
	bn = 1
	base.AtomicStore32_8(m, c, i(8), bn)
	bo = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(c), base.Ui32(F)))
	if bo != c {
		goto K
	}
	H = 0
l:
	bN = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, c+64+H<<6, i(0), 8)))))
	if bN == 0 {
		goto L
	}
	au = Fn9143(m)
	a = m.M
	if au != 0 {
		goto M
	}
N:
	goto l
j:
	at = G + 1
	bm = *I(p.Add(a, v(u(c))+4))
	if u(at) < u(bm) {
		G = at
		goto x
	}
	goto i
O:
	aw = *I(p.Add(a, u(c)))
	ax = 0
	*I(p.Add(a, u(c))) = ax
	if aw == ax {
		goto P
	}
	Fn9058(m, aw+-16)
	a = m.M
P:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = Fn9055(m, 12)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if f == 0 {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = q
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, u(f))) = ay
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4))) = f
	br = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	*I(p.Add(a, v(u(q))+8)) = br + 1
	*I(p.Add(a, u(q))) = f
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4)))))
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, az, i(12), 4)))))
	if aA != 0 {
		F = aA
		c = az
		goto w
	}
	goto h
L:
	av = H + 1
	if av != 256 {
		H = av
		goto l
	}
	goto O
M:
	bp = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bp+28)), 0, 4))) = au
	goto N
u:
	aD = 0
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, u(g))) = aD
	if aE == aD {
		goto Q
	}
	Fn9058(m, aE+-16)
	a = m.M
Q:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(g+-4)), 0, 4)))
	Fn9058(m, g-bC)
	a = m.M
	K = aC
	L = s
	goto g
}
func Fn54164(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, b, O, P, y, Q, R, d, T, e, r, z, A, B, f, U i
	var V, W, X, Y, C, g, Z, aa, ab, ac, ad, ae, h, af, ag, ah i
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, k, at, au, av, aw i
	var ax, ay, az, aA, aB, aC, aD, aE, aF, s, aG, D, E, c, F, t i
	var aH, aI, G, aJ, w, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU i
	var aV, H, aW, x, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, J, q i
	var a7, K, L, a8, a9, ba, l, bb, bc, bd, be, bf, bg, bh, bi, bj i
	var bk, bl, n, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, o, bw, bx i
	var by, bz, bA, bB, bC i
	var bD, bE, bF, bG, bH, bI, bJ, bK j
	_, _, _, _, _ = ag, au, a0, a7, bc
	N = m.G0
	b = N - 16
	m.G0 = b
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+-148)), 0, 4)))
	y = l0 + P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 64, 4)))
	d = m.T0[R].(func(*base.Module, i) i)(m, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	r = i(u(e)>>1) & 15
	if e&32 == 0 {
		goto i
	}
	z = 192
	if e&z == z {
		goto b
	}
	if e&1 == 0 {
		goto b
	}
	if 5 < u(r) {
		goto b
	}
	if r != 0 {
		goto j
	}
	A = 2
k:
	f = A
l:
	U = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 232, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto m
	}
	Y = *I(p.Add(a, v(u(l1))+48))
	C = i(u(Y)>>1) & 15
	if C == 0 {
		goto n
	}
	g = Fn11138(m, b, 361187)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn46405(m, d, g, b+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto o
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < a9 {
		goto p
	}
	ba = *I(p.Add(a, u(g)))
	Fn9058(m, ba)
	a = m.M
p:
	if aa|base.B2i32(a8 == 0) != 0 {
		goto d
	}
	l = Fn11138(m, b, 361187)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = Fn27152(m, d, l, i(1)<<(uint(C+-1)%32))
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto q
	}
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bh {
		goto d
	}
	bi = *I(p.Add(a, u(l)))
	Fn9058(m, bi)
	a = m.M
d:
	bj = *I(p.Add(a, u(l0)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 172, 4)))
	m.T0[bk].(func(*base.Module, i, i))(m, l0, f)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	n = Fn11138(m, b, 388819)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 40, 4)))
	bp = m.T0[bo].(func(*base.Module, i, i) i)(m, d, n)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto r
	}
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bu {
		goto s
	}
	bv = *I(p.Add(a, u(n)))
	Fn9058(m, bv)
	a = m.M
s:
	if bp == 0 {
		goto c
	}
	o = Fn11138(m, b, 388819)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn54165(m, d, o, f)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto t
	}
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bB {
		goto c
	}
	bC = *I(p.Add(a, u(o)))
	Fn9058(m, bC)
	a = m.M
c:
	m.G0 = b + 16
	return
a:
	return
u:
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aC {
		goto v
	}
	aD = *I(p.Add(a, u(h)))
	Fn9058(m, aD)
	a = m.M
v:
	aE = *I(p.Add(a, u(l0)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 308, 4)))
	s = m.T0[aF].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if D == E {
		goto d
	}
	c = D
w:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = F + 32
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 32, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 72, 4)))
	G = m.T0[aI].(func(*base.Module, i) i)(m, t)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto e
	}
	w = Fn11138(m, b, 361309)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto e
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 40, 4)))
	aN = m.T0[aM].(func(*base.Module, i, i) i)(m, G, w)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto x
	}
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < aS {
		goto y
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Fn9058(m, aT)
	a = m.M
y:
	if aN == 0 {
		goto f
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 72, 4)))
	H = m.T0[aV].(func(*base.Module, i) i)(m, t)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto g
	}
	x = Fn11138(m, b, 361309)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto g
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 44, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i, i) i)(m, H, x)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto z
	}
	a5 = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < a5 {
		goto f
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn9058(m, a6)
	a = m.M
f:
	J = c + 4
	q = *I(p.Add(a, v(u(s))+4))
	a7 = base.B2i32(c == q)
	if c == q {
		goto A
	}
	K = J
B:
	if c == q {
		goto C
	}
	L = J
D:
	if L != E {
		c = K
		goto w
	}
	goto d
E:
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aA {
		goto c
	}
	aB = *I(p.Add(a, u(k)))
	Fn9058(m, aB)
	a = m.M
	goto c
b:
	Fn58989(m, 1419036, 500725, 444)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	B = 192
	if e&B == B {
		goto b
	}
	if r != 0 {
		goto b
	}
	f = e&1 | 4
	goto l
j:
	A = 3
	goto k
m:
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 168, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == f {
		goto c
	}
	ap = *I(p.Add(a, u(l0)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 196, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto h
	}
	k = Fn11138(m, b, 100086)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto h
	}
	au = Fn46350(m, ar, k, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto F
	}
	goto E
n:
	h = Fn11138(m, b, 361187)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn27152(m, d, h, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto G
	}
	goto u
o:
	ac = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ad {
		goto H
	}
	ae = *I(p.Add(a, u(g)))
	Fn9058(m, ae)
	a = m.M
H:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto a
G:
	ai = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aj {
		goto I
	}
	ak = *I(p.Add(a, u(h)))
	Fn9058(m, ak)
	a = m.M
I:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
	goto a
F:
	aw = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ax {
		goto J
	}
	ay = *I(p.Add(a, u(k)))
	Fn9058(m, ay)
	a = m.M
J:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(bF)
		m.ExcPending = 1
	}
	goto a
h:
	goto a
x:
	aP = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < aQ {
		goto K
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Fn9058(m, aR)
	a = m.M
K:
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(bG)
		m.ExcPending = 1
	}
	goto a
e:
	goto a
z:
	a2 = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < a3 {
		goto L
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn9058(m, a4)
	a = m.M
L:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto a
g:
	goto a
A:
	K = c
	goto B
C:
	L = q
	goto D
q:
	be = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bf {
		goto M
	}
	bg = *I(p.Add(a, u(l)))
	Fn9058(m, bg)
	a = m.M
M:
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto a
r:
	br = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bs = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bs {
		goto N
	}
	bt = *I(p.Add(a, u(n)))
	Fn9058(m, bt)
	a = m.M
N:
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto a
t:
	by = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bz = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bz {
		goto O
	}
	bA = *I(p.Add(a, u(o)))
	Fn9058(m, bA)
	a = m.M
O:
	{
		m.ExcTag = u(by)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn54393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64 {
	a := m.M
	var aI, c, f, Q, ad, ae, aJ, aK, aL, af, ag, aM, aN, aO, aP, d i
	var R, s, ah, ai, aQ, aR, aS, aj, ak, aT, aU, aV, aW, al, aX, aY i
	var aZ, am, a0, an, a1, e, S, t, ao, ap, a2, a3, a4, aq, ar, a5 i
	var a6, a7, a8, T, a9, ba, bb, bc, bd, as, V, be, O, bf, bg, W i
	var w, n, o, x, q, z, at, A, y, P, r, X, au, av, bh, aw i
	var bi, bj, bk, ax, bl, bm, bn, bo, bp, bq, br, ay, az, aA, aB, Y i
	var bs, C, D, E, F, G, bt, bu, bv i
	var g, Z, k, bw, l, bx, K, aC, aa, ab, aD, aE, by, L, aF, aG j
	var aH, ac, bz, N, bA j
	_, _, _, _, _, _, _, _ = aJ, aM, aQ, aT, a2, a5, bq, bu
	aI = m.G0
	c = aI - 9264
	m.G0 = c
	base.MemoryFill(m, c+5264, i(255), i(4000))
	base.MemoryFill(m, c+1264, i(255), i(4000))
	base.MemoryFill(m, c+1176, i(0), i(63))
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1248)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1240, 8))) = g
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1260, 4))) = f
	Q = 1
	*B(p.Add(a, v(u(c))+1256)) = b(Q)
	ad = c + 48
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = f
	ae = c + 60
	*I(p.Add(a, u(ad))) = ae
	*J(p.Add(a, v(u(c))+40)) = g
	*I(p.Add(a, v(u(c))+580)) = f
	*J(p.Add(a, v(u(c))+572)) = g
	*I(p.Add(a, v(u(c))+44)) = ae
	aJ = 52
	aK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(52), 4)))))
	aL = aK + Q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(52), 4))), u(aL))
	af = c + 592
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+600)), 0, 4))) = f
	ag = c + 604
	*I(p.Add(a, u(af))) = ag
	*J(p.Add(a, v(u(c))+584)) = g
	*I(p.Add(a, v(u(c))+1124)) = f
	*J(p.Add(a, v(u(c))+1116)) = g
	*I(p.Add(a, v(u(c))+588)) = ag
	aM = 596
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(596), 4)))))
	aO = aN + Q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(596), 4))), u(aO))
	*I(p.Add(a, v(u(c))+1132)) = f
	*B(p.Add(a, v(u(c))+1130)) = b(f)
	*I(p.Add(a, v(u(c))+1144)) = f
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(aP)), 240, 8)))
	d = c + 40
	R = 1
	s = 0
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = k
	ah = c + 592
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = k
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(R)
	*I(p.Add(a, v(u(d))+1084)) = s
	*J(p.Add(a, v(u(d))+1076)) = k
	ai = c + 604
	*I(p.Add(a, v(u(d))+548)) = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(c+600)), 0, 4))) = s
	*I(p.Add(a, u(ah))) = ai
	aQ = 556
	aR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aS = aR + R
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aS))
	*J(p.Add(a, u(d))) = k
	aj = c + 48
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = k
	*I(p.Add(a, v(u(d))+540)) = s
	*J(p.Add(a, v(u(d))+532)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = s
	ak = c + 60
	*I(p.Add(a, v(u(d))+4)) = ak
	*I(p.Add(a, u(aj))) = ak
	aT = 12
	aU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aV = aU + R
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aV))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = k
	*H(p.Add(a, v(u(d))+1088)) = h(s)
	*B(p.Add(a, v(u(d))+1090)) = b(s)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*I(p.Add(a, v(u(c))+1248)) = c + 5264
	aW = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
	if aW == 0 {
		goto j
	}
	al = 0
	Fn54348(m, l0, al, l1, l2, 1025, c+1176, al, 507200, 5072, c+40)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, v(u(c))+1184))
	aZ = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	an = base.B2i32(aY&(aZ+-1)&-5 != 112)
k:
	Fn57561(m, c+40)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	e = c + 40
	S = 1
	t = 0
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 8))) = l
	ao = c + 592
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1120, 8))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1128, 1))) = b(S)
	*I(p.Add(a, v(u(e))+1084)) = t
	*J(p.Add(a, v(u(e))+1076)) = l
	ap = c + 604
	*I(p.Add(a, v(u(e))+548)) = ap
	*I(p.Add(a, base.MemoryEA(m, v(u(c+600)), 0, 4))) = t
	*I(p.Add(a, u(ao))) = ap
	a2 = 556
	a3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	a4 = a3 + S
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(a4))
	*J(p.Add(a, u(e))) = l
	aq = c + 48
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = l
	*I(p.Add(a, v(u(e))+540)) = t
	*J(p.Add(a, v(u(e))+532)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = t
	ar = c + 60
	*I(p.Add(a, v(u(e))+4)) = ar
	*I(p.Add(a, u(aq))) = ar
	a5 = 12
	a6 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	a7 = a6 + S
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(a7))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = l
	*H(p.Add(a, v(u(e))+1088)) = h(t)
	*B(p.Add(a, v(u(e))+1090)) = b(t)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	*I(p.Add(a, v(u(c))+1248)) = c + 1264
	a8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 2, 2))))
	if a8 == 0 {
		goto l
	}
	T = 0
	Fn54348(m, l0, T, l3, l4, 1025, c+1176, T, 507200, 5108, c+40)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	switch l4 + -3 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		O = T
	}
d:
	Fn57561(m, c+40)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = 1
	*B(p.Add(a, v(u(c))+23)) = b(bg)
	W = 0
	w = W
	n = an
	o = O
	x = 1000000
	K = 0
	q = W
	z = W
o:
	at = w << 4
	A = c + 5264 + at
	y = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if y == -1 {
		goto p
	}
	P = c + 1264 + at
	r = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if r != -1 {
		goto q
	}
p:
	X = i(*B(p.Add(a, v(u(c))+23)))
	if X != 1 {
		aa = K
		goto f
	}
	au = w<<4 + -16
	av = c + 5264 + au
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 4)))
	aw = c + 1264 + au
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 4)))
	if bh != bi {
		goto g
	}
	bj = *I(p.Add(a, u(av)))
	bk = *I(p.Add(a, u(aw)))
	if bj != bk {
		goto g
	}
	aa = base.I64_extend_i32_u(n&o) & 1
f:
	ax = 1
	ab = aa << (uint(base.I64_extend_i32_u(base.B2i32(u(x+ax) < u(w))&(X^ax))) % 64)
	aD = base.I64_div_s(Z, j(2))
	if ab <= aD {
		L = ab
		goto c
	}
	if X != 0 {
		L = ab
		goto c
	}
	if v(Z+1) < 3 {
		goto r
	}
	aE = aD
s:
	L = aE
c:
	bq = Fn53157(m, c+40)
	a = m.M
	br = m.ExcPending
	if br == 0 {
		m.G0 = c + 9264
		return L
	}
a:
	bt = i(m.ExcTag)
	bA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bu = Fn53157(m, c+40)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto t
	}
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(bA)
		m.ExcPending = 1
	}
t:
	return 0
j:
	*I(p.Add(a, v(u(c))+36)) = 5086
	*I(p.Add(a, v(u(c))+32)) = 507200
	am = 0
	bw = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+8)) = bw
	Fn54360(m, 1, l0, 1025, c+1176, am, c+8, c+40)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	an = am
	goto k
l:
	*I(p.Add(a, v(u(c))+28)) = 5138
	*I(p.Add(a, v(u(c))+24)) = 507200
	V = 0
	bx = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = bx
	Fn54360(m, V, l0, 1025, c+1176, V, c, c+40)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	O = V
	goto d
m:
	bc = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	bd = *I(p.Add(a, v(u(c))+1184))
	as = (bc + -1) & bd
	O = base.B2i32(as != 99) & base.B2i32(as != 101)
	goto d
n:
	ba = *I(p.Add(a, v(u(c))+1224))
	bb = i(*H(p.Add(a, v(u(l3))+2)))
	O = base.B2i32(u(bb) <= u(ba))
	goto d
b:
	w = w + 1
	n = C
	o = D
	x = E
	K = N
	q = F
	z = G
	goto o
h:
	C = n
	D = o
	E = x
	N = K
	F = q
	G = 0
	goto b
u:
	if z&1 == 0 {
		goto h
	}
	bz = Fn54394(m, l0, A, P, K, c+23)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	C = n
	D = o
	E = x
	N = bz
	F = q
	G = 1
	goto b
e:
	C = n
	D = o
	E = w
	N = ac
	F = Y
	G = 1
	goto b
v:
	if (q^-1|z)&1 != 0 {
		goto u
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if u(y) < u(aB) {
		goto w
	}
	if 1 < u(r) {
		aH = 0
		goto i
	}
	goto h
x:
	aF = 0
	ay = 1
	if u(y) < u(r) {
		goto y
	}
	az = 0
	C = az
	D = az
	E = x
	N = aF
	F = ay
	G = z
	goto b
q:
	if (q|base.B2i32(y == r))&1 != 0 {
		goto v
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	if bl != bm {
		goto z
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	if bn == bo {
		goto x
	}
z:
	if 3 < u(l5) {
		L = 10
		goto c
	}
	by = Fn54393(m, l0, l1, l2, l3, l4, l5+1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	L = by
	goto c
g:
	aC = 1
	aa = base.I64_extend_i32_u(o)&aC + base.I64_extend_i32_u(n)&aC + K
	goto f
r:
	aE = Z
	goto s
y:
	aA = r + (y ^ -1)
	if aA == 0 {
		C = n
		D = o
		E = x
		N = aF
		F = ay
		G = z
		goto b
	}
	ac = base.I64_extend_i32_u(aA)
	Y = 1
	goto e
i:
	ac = aH + base.I64_extend_i32_u(r+-1)
	Y = q
	goto e
w:
	aG = base.I64_extend_i32_u(aB - y)
	if u(r) < 2 {
		ac = aG
		Y = q
		goto e
	}
	aH = aG
	goto i
}
func Fn56298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var aX, Y, aY, Z, aa, x, ab, y, aZ, a0, z, A, d, a1, n, ac i
	var C, ad, D, a2, a3, E, F, o, a4, a5, G, ae, af, a6, ag, J i
	var ah, a7, ai, aj, ak, al, am, an, g, ao, h, q, ap, a8, a9, r i
	var aq, ar, as, K, L, N, c, O, e, ba, bb, bc, bd, be, bf, bg i
	var l, bh, bi, bj, bk, bl, bm, bn, bo, at, au, av, aw, ax, ay, bp i
	var bq, az, k, aA, aB, aC, br, bs, s, bt, aD, f, aE, bu, bv, bw i
	var bx, aF, by, bz, P, bA, Q, aG, aH, R, bB, bC, S, T, aI, bD i
	var bE, bF, aJ, aK, aL, bG, aM, bH, bI, aN, t, bJ, aO, bK, bL, bM i
	var aP, aQ, bN, aR, bO, V, w, aS, W, X, bP, aT, aU, aV, bQ, aW i
	var bR, bS, bT j
	_ = bE
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 52, 4)))
	Y = 1023
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 60, 4)))
	Z = (i(u(aX)>>10)&Y + aY&Y) << 2
	aa = (Z + 7) & 16376
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 20, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	bR = j(*U(p.Add(a, v(u(x))+28)))
	if v(base.I64_extend_i32_u(aa)+base.I64_extend_i32_u(ab)) <= v(bR) {
		z = x
		A = ab
		goto d
	}
	y = Fn59052(m, l7, Z)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if y != 0 {
		goto m
	}
	d = 0
n:
	a1 = *I(p.Add(a, v(u(l4))+52))
	n = i(u(a1)>>10) & 1023
	ac = (n + 7) & 2040
	C = *I(p.Add(a, v(u(l7))+20))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	bS = j(*U(p.Add(a, v(u(C))+28)))
	if v(base.I64_extend_i32_u(ac)+base.I64_extend_i32_u(ad)) <= v(bS) {
		E = ad
		F = C
		goto e
	}
	D = Fn59052(m, l7, n)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if D != 0 {
		goto o
	}
	o = 0
p:
	if n == 0 {
		goto q
	}
	base.MemoryFill(m, o, i(0), n)
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = o
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a5 = i(*H(p.Add(a, v(u(l4))+53)))
	if a5&4080 == 0 {
		goto r
	}
	G = d
	ae = 3
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = -1
	af = ae + 1
	a6 = *I(p.Add(a, v(u(l4))+52))
	if u(af) < u(i(u(a6)>>10)&1023) {
		G = G + 4
		ae = af
		goto s
	}
r:
	ag = *I(p.Add(a, v(u(l4))+60))
	if ag&1023 == 0 {
		ak = ag
		goto t
	}
	J = d
	ah = 0
u:
	a7 = *I(p.Add(a, v(u(l4))+52))
	*I(p.Add(a, base.MemoryEA(m, v(u(J+i(u(a7)>>8)&4092)), 0, 4))) = -1
	ai = ah + 1
	aj = *I(p.Add(a, v(u(l4))+60))
	if u(ai) < u(aj&1023) {
		J = J + 4
		ah = ai
		goto u
	}
	ak = aj
t:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 112, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	if am == 0 {
		aM = ak
		goto v
	}
	an = 0
	g = am
	ao = al
	h = an
	q = an
w:
	ap = 0
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 88, 4)))
	if a8 == ap {
		r = ap
		goto x
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 92, 1))))
	r = a9 ^ 1
x:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if ar == 0 {
		goto f
	}
	as = 4
	K = as
	L = o
	N = d
	c = ar
	O = aq + as
	e = 0
y:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	if ba == 0 {
		goto g
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 1))))
	if bb != 0 {
		goto g
	}
	if r&1 == 0 {
		goto h
	}
	bc = *I(p.Add(a, v(u(g))+72))
	if bc != c {
		goto h
	}
	bd = *I(p.Add(a, v(u(l4))+52))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+i(u(bd)>>8)&4092+q<<2)), 0, 4))) = e
c:
	aJ = 1
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4)))
	if aL != 0 {
		g = aL
		ao = aK
		h = h + (r^-1)&aJ
		q = q + r&aJ
		goto w
	}
	bG = *I(p.Add(a, v(u(l4))+60))
	aM = bG
v:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 364, 4)))
	aN = 1023
	t = bI - aM&aN
	bJ = *I(p.Add(a, v(u(l4))+52))
	aO = i(u(bJ)>>10) & aN
	if u(aO) <= u(t+3) {
		V = aO
		w = t
		goto z
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 364, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 60, 4)))
	aP = 1023
	aQ = bL - bM&aP
	bN = *I(p.Add(a, v(u(l3))+52))
	if u(aQ+3) < u(i(u(bN)>>10)&aP) {
		goto A
	}
	aR = -1
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+t<<2)), 0, 4))) = aR
	bO = *I(p.Add(a, v(u(l4))+52))
	V = i(u(bO)>>10) & 1023
	w = t + 1
z:
	if u(V) <= u(w) {
		goto C
	}
	aS = V
	W = w
	X = d + w<<2
D:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 52, 4)))
	aT = 10
	aU = 1023
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = W + (i(u(bP)>>(uint(aT)%32))&aU - aS)
	aV = W + 1
	bQ = *I(p.Add(a, v(u(l4))+52))
	aW = i(u(bQ)>>(uint(aT)%32)) & aU
	if u(aV) < u(aW) {
		aS = aW
		W = aV
		X = X + 4
		goto D
	}
C:
	return d
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 4))) = A + aa
	d = z + A
	goto n
m:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	z = y
	A = a0
	goto d
a:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4))) = E + ac
	o = F + E
	goto p
o:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	E = a3
	F = D
	goto e
f:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 48, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	s = bs + h*20
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	aD = 2
	f = *I(p.Add(a, base.MemoryEA(m, v(u(bt+h<<(uint(aD)%32)+q<<(uint(aD)%32))), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if aE == 0 {
		goto E
	}
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))))
	if bu&bv != 0 {
		goto i
	}
j:
	by = *I(p.Add(a, u(f)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 108, 4)))
	P = m.T0[bz].(func(*base.Module, i) i)(m, f)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(l7))+20))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 4)))
	aH = (P + 7) & -8
	bT = j(*U(p.Add(a, v(u(Q))+28)))
	if v(base.I64_extend_i32_u(aG)+base.I64_extend_i32_u(aH)) <= v(bT) {
		S = aG
		T = Q
		goto k
	}
	R = Fn59052(m, l7, P)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if R != 0 {
		goto F
	}
	aI = 0
G:
	bD = *I(p.Add(a, v(u(f))+4))
	bE = Fn58084(m, s, aI, 1, bD, P, br&1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto c
l:
	aB = 4
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if aC != 0 {
		K = K + 24
		L = L + 1
		N = N + aB
		c = aC
		O = O + aB
		e = aA
		goto y
	}
	goto f
h:
	aA = e + 1
	goto l
g:
	be = *I(p.Add(a, v(u(g))+72))
	if be != c {
		aA = e
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N-e<<2)), 0, 4))) = h
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 64, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 64, 4)))
	l = 0
	bh = *I(p.Add(a, u(c)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 168, 4)))
	bj = m.T0[bi].(func(*base.Module, i) i)(m, c)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 15 {
		k = l
		goto b
	}
	bl = *I(p.Add(a, u(c)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 344, 4)))
	bn = m.T0[bm].(func(*base.Module, i, i) i)(m, c, g)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 2 {
		k = l
		goto b
	}
	at = bf + h*24
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4)))
	av = bg + e*-24 + K
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+4)), 0, 4)))
	if (au^aw)&255 != 0 {
		k = l
		goto b
	}
	ax = 8
	ay = 65535
	if u(i(u(au)>>(uint(ax)%32))&ay) < u(i(u(aw)>>(uint(ax)%32))&ay) {
		k = l
		goto b
	}
	bp = *I(p.Add(a, v(u(at))+4))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	az = bp ^ bq
	if az&2147418112 == 0 {
		k = l
		goto b
	}
	k = base.B2i32(az&-2147418369 == 0)
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(L-e)), 0, 1))) = b(k)
	goto c
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = -1
	aF = 0
	*B(p.Add(a, v(u(s))+4)) = b(aF)
	*I(p.Add(a, u(s))) = aF
	goto c
E:
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if bw != 1 {
		goto j
	}
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 17, 1))))
	if bx != 1 {
		goto j
	}
	goto i
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 4))) = S + aH
	aI = T + S
	goto G
F:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 40, 4)))
	S = bC
	T = R
	goto k
A:
	aR = aQ
	goto B
}
func Fn56636(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ao, c, ap, D, aq, E, ar, as, F, G, n, K, e, at, au, L i
	var av, aw, ax, ay, N, az, w, O, aA, P, aB, aC, aD, aE, d, x i
	var g, Q, R, aF, aG, aH, S, T, aI, aJ, aK, W, aL, aM, aN, o i
	var aO, X, Y, r, aP, aQ, aR, Z, aS, aT, aa, y, ab, aU, ac, ad i
	var s, aV, ae, t, af, aW, ag, z, aX, ah, aY, aZ, a0, a1, a2, a3 i
	var a4, a5, a6, a7, a8, ai, aj, ak, al, a9, ba, bb, bc, A, am, bd i
	var an, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, C, bq, br i
	var q i
	var bs, l, f, bt, bu, bv, bw, bx, by, bz j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = at, aw, aD, aF, aI, a0, bg, bl, bn, bq, bt, bu, bv, bw, bx
	ao = m.G0
	c = ao - 1216
	m.G0 = c
	Fn53413(m, c+1188, l1, c+1199)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	D = 31
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1199, 1))))
	if aq != 1 {
		q = D
		goto c
	}
	E = Fn53406(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if E == 0 {
		q = D
		goto c
	}
	*I(p.Add(a, v(u(c))+1184)) = 4437
	*I(p.Add(a, v(u(c))+1180)) = 513745
	bs = *J(p.Add(a, v(u(c))+1180))
	*J(p.Add(a, v(u(c))+32)) = bs
	Fn52839(m, 18410812, c+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	F = c + 604
	G = c + 60
	n = 0
i:
	if u(E) <= u(n) {
		goto j
	}
	K = c + 48
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = l
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = e
	*I(p.Add(a, u(K))) = G
	*J(p.Add(a, v(u(c))+40)) = l
	*I(p.Add(a, v(u(c))+580)) = e
	*J(p.Add(a, v(u(c))+572)) = l
	*I(p.Add(a, v(u(c))+44)) = G
	at = 52
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(52), 4)))))
	L = 1
	av = au + L
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(52), 4))), u(av))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+600)), 0, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+592)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 8))) = l
	*I(p.Add(a, v(u(c))+1124)) = e
	*J(p.Add(a, v(u(c))+1116)) = l
	*I(p.Add(a, v(u(c))+592)) = F
	*I(p.Add(a, v(u(c))+588)) = F
	aw = 596
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(596), 4)))))
	ay = ax + L
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(596), 4))), u(ay))
	*I(p.Add(a, v(u(c))+1132)) = e
	*B(p.Add(a, v(u(c))+1130)) = b(e)
	*I(p.Add(a, v(u(c))+1144)) = e
	if l0 == e {
		goto e
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	if N == 0 {
		goto e
	}
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, N, i(6288), 4)))))
	if az == 0 {
		goto e
	}
	w = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(18410812), 4))), u(w))
	O = 12
	aA = base.AtomicLoad32_8u(m, w, i(18410840))
	if aA != 1 {
		C = O
		goto f
	}
	P = 0
	base.AtomicStore32_8(m, P, i(18410840), P)
	aB = *I(p.Add(a, base.MemoryEA(m, 0, 18410816, 4)))
	Fn57688(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = 0
	aE = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[21])) = aE + 1
	C = O
f:
	bq = Fn53157(m, c+40)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	q = C
c:
	m.G0 = c + 1216
	return q
a:
	return 0
g:
	bn = Fn53157(m, c+40)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *I(p.Add(a, v(u(c))+1188))
	n = bp&131071 + n
	goto i
b:
	bk = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bl = Fn53157(m, c+40)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
	goto a
h:
	bi = 0
	*B(p.Add(a, v(u(c))+1128)) = b(bi)
	Fn57561(m, c+40)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	goto g
j:
	A = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, A, i(18410812), 4))), u(A))
	am = 10
	bd = base.AtomicLoad32_8u(m, A, i(18410840))
	if bd != 1 {
		q = am
		goto c
	}
	an = 0
	base.AtomicStore32_8(m, an, i(18410840), an)
	be = *I(p.Add(a, base.MemoryEA(m, 0, 18410816, 4)))
	Fn57688(m, be)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = 0
	bh = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[21])) = bh + 1
	q = am
	goto c
e:
	d = c + 40
	x = 1
	g = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = f
	Q = c + 592
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(x)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = f
	R = c + 604
	*I(p.Add(a, v(u(d))+548)) = R
	*I(p.Add(a, base.MemoryEA(m, v(u(c+600)), 0, 4))) = g
	*I(p.Add(a, u(Q))) = R
	aF = 556
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aH = aG + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aH))
	*J(p.Add(a, u(d))) = f
	S = c + 48
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = f
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = g
	T = c + 60
	*I(p.Add(a, v(u(d))+4)) = T
	*I(p.Add(a, u(S))) = T
	aI = 12
	aJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aK = aJ + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aK))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = f
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	W = *I(p.Add(a, v(u(c))+1140))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(W<<2)), 14862258, 1))))
	if aL != 1 {
		goto k
	}
	*I(p.Add(a, v(u(c))+1140)) = 2
k:
	if W != 2 {
		goto l
	}
	aM = i(*B(p.Add(a, v(u(c))+1130)))
	if aM != 1 {
		goto m
	}
	aN = *I(p.Add(a, v(u(c))+1132))
	o = aN<<6&8128 + 18416584
	aO = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch aO + -1 {
	case 0, 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	default:
	}
	bt = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
d:
	X = 0
	*I(p.Add(a, v(u(c))+1132)) = X
	*B(p.Add(a, v(u(c))+1130)) = b(X)
m:
	*I(p.Add(a, v(u(c))+1140)) = 2
l:
	Y = 1
	*B(p.Add(a, v(u(c))+1128)) = b(Y)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1204, 4))) = 4463
	*I(p.Add(a, v(u(c))+1200)) = 513745
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1208, 4))) = l1
	r = 0
	aP = *I(p.Add(a, v(u(c))+1188))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1212, 4))) = n&(r-aP&131071) + Y
	by = *J(p.Add(a, v(u(c))+1200))
	*J(p.Add(a, v(u(c))+24)) = by
	aQ = Fn53750(m, c+1208, c+1188, 2, r, r, c+24, c+40, r)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 184, 4)))
	aS = i(*H(p.Add(a, v(u(c))+1192)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+1194)), 0, 1))))
	aa = (aS | aT<<16) & 131071
	if aa == 0 {
		goto h
	}
	y = Z
	ab = aa
r:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if aU != 0 {
		goto s
	}
	ac = ab + -1
	if ac == 0 {
		goto h
	}
	y = y + 1
	ab = ac
	goto r
q:
	bx = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
	goto d
p:
	bw = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
	goto d
o:
	bv = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
	goto d
n:
	bu = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, o, i(0), 8))), base.Ui64(j(1))))
	goto d
s:
	ad = Z + 94
	s = 2
t:
	aV = *I(p.Add(a, v(u(c))+1188))
	ae = aV & 131071
	if u(ae) <= u(s) {
		goto u
	}
	t = s + n
	af = base.I32_rem_u_s(t, ae)
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+i(u(af)>>1))), 0, 1))))
	ag = i(u(aW) >> (uint(af<<2&4) % 32))
	if ag&8 == 0 {
		goto v
	}
	z = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, z, i(18410812), 4))), u(z))
	aX = base.AtomicLoad32_8u(m, z, i(18410840))
	if aX != 1 {
		goto w
	}
	ah = 0
	base.AtomicStore32_8(m, ah, i(18410840), ah)
	aY = *I(p.Add(a, base.MemoryEA(m, 0, 18410816, 4)))
	Fn57688(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = 0
	a1 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[21])) = a1 + 1
w:
	a2 = 0
	*B(p.Add(a, v(u(c))+1128)) = b(a2)
	Fn57561(m, c+40)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	*I(p.Add(a, v(u(c))+20)) = t
	*I(p.Add(a, v(u(c))+16)) = l1
	Fn52998(m, a4, 2, 1817, 234352, c+16)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	C = 39
	goto f
u:
	bb = 0
	*B(p.Add(a, v(u(c))+1128)) = b(bb)
	Fn57561(m, c+40)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	goto g
v:
	if ag&4 == 0 {
		goto x
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	*I(p.Add(a, v(u(c))+4)) = t
	*I(p.Add(a, u(c))) = l1
	Fn52998(m, a6, 1, 1817, 60983, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	a8 = *I(p.Add(a, v(u(c))+1188))
	ai = base.I32_rem_u_s(t, a8&131071)
	aj = 1
	ak = ad + i(u(ai)>>(uint(aj)%32))
	al = 4
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	Fn57541(m, ak, i(j(al<<(uint(ai<<2&al)%32))^j(i(-1)))&a9, aj, c+40)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
x:
	s = s + 1
	goto t
	goto a
}
func Fn56709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Z, c, aa, k, ab, ac, f, ad, ae, C, af, ag, ah, D, r, ai i
	var d, E, l, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av i
	var F, g, aw, s, ax, t, G, K, o, L, w, ay, n, N, O, az i
	var aA, P, aB, q, aC, Q, aD, x, aE, aF, aG, aH, aI, aJ, aK, aL i
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 i
	var a2, a3, a4, y, R, a5, S, a6, T, a7, a8, a9, z, ba, bb, bc i
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs i
	var bt, bu, bv, bw, bx, by, bz, bA, U, V, bB, bC, bD, bE, bF, bG i
	var bH, bI, A, bJ, bK, W, bL, X, bM, bN, bO, bP, Y i
	var bQ, e, bR, bS, bT j
	_, _ = af, ay
	Z = m.G0
	c = Z - 96
	m.G0 = c
	if l1 != 0 {
		goto d
	}
	k = 0
	e = 0
e:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = ab
	ac = *I(p.Add(a, v(u(l3))+4))
	*I(p.Add(a, v(u(c))+80)) = ac
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 48, 4)))
	C = i(u(ae)>>1) & 15
	if C != 0 {
		goto f
	}
	bR = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, v(u(c))+72)) = bR
g:
	d = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 17, 1))))
	ak = i(*B(p.Add(a, v(u(l))+16)))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 18, 1))))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 19, 1))))
	if aj|ak|al|am == 0 {
		goto h
	}
	Fn57541(m, l+16, 0, 4, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
h:
	*I(p.Add(a, v(u(c))+68)) = f
	*I(p.Add(a, v(u(c))+64)) = d
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	ap = Fn56735(m, c+60, d, base.B2i32(ao == 3))
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto c
	}
	Fn56710(m, c+60, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, v(u(c))+60))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 184, 4)))
	au = *I(p.Add(a, v(u(c))+64))
	Fn57541(m, at+40, 1, 4, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(c))+60))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 46, 1))))
	if aw&192 == 0 {
		P = F
		goto i
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 356, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 60, 4)))
	if ax != 10 {
		goto b
	}
	t = *I(p.Add(a, v(u(s))+36))
	if t == 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if G == 0 {
		goto b
	}
	K = t + 4
	o = G
	L = K
j:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	ay = base.B2i32(u(w) < u(g))
	if u(w) < u(g) {
		goto k
	}
	n = o
l:
	if u(w) < u(g) {
		goto m
	}
	N = 0
n:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o+N)), 0, 4)))
	if O != 0 {
		o = O
		L = n
		goto j
	}
	if n == K {
		goto b
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	if u(g) < u(az) {
		goto b
	}
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 65624, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = bS
b:
	aA = *I(p.Add(a, v(u(c))+60))
	P = aA
i:
	*I(p.Add(a, v(u(c))+56)) = g
	*I(p.Add(a, v(u(c))+52)) = E
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 184, 4)))
	q = Fn56748(m, c+60, e, c+84, c+80)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, v(u(c))+48)) = Q
	aD = *I(p.Add(a, v(u(l0))+24))
	x = Fn56740(m, c+60, base.B2i32(aD == 3))
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+44)) = 0
	*I(p.Add(a, v(u(c))+40)) = f
	*I(p.Add(a, v(u(c))+36)) = d
	*I(p.Add(a, v(u(c))+32)) = x
	Fn56711(m, x+12, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn56712(m, c+32, e)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn56713(m, c+32, e)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, v(u(c))+32))
	aJ = *I(p.Add(a, v(u(c))+36))
	Fn57541(m, aI+40, k, 4, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, v(u(c))+32))
	aM = *I(p.Add(a, v(u(c))+36))
	Fn57541(m, aL+44, k, 4, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, v(u(c))+32))
	aP = *I(p.Add(a, v(u(c))+60))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	aR = *I(p.Add(a, v(u(c))+36))
	Fn57541(m, aO+48, aQ, 4, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, v(u(c))+32))
	aU = *I(p.Add(a, v(u(c))+36))
	Fn57541(m, aT+52, q, 2, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *I(p.Add(a, v(u(c))+32))
	aX = *I(p.Add(a, v(u(c))+36))
	Fn57541(m, aW+56, 1, 4, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn54500(m, aB+64, x, d)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn56714(m, c+60, e)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, v(u(c))+60))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 184, 4)))
	a3 = *I(p.Add(a, v(u(c))+64))
	Fn57541(m, a2+54, q, 4, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if Q == 0 {
		X = q
		goto o
	}
	y = 1
	R = q
p:
	*I(p.Add(a, v(u(c))+28)) = f
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, v(u(c))+20)) = 0
	a5 = *I(p.Add(a, v(u(l0))+24))
	S = Fn56755(m, c+20, d, base.B2i32(a5 == 3))
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if S == 0 {
		goto c
	}
	T = Fn56756(m, c+20, c+84, c+48)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn56715(m, c+20, e)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, v(u(l0))+24))
	z = Fn56740(m, c+60, base.B2i32(a9 == 3))
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+44)) = 0
	*I(p.Add(a, v(u(c))+40)) = f
	*I(p.Add(a, v(u(c))+36)) = d
	*I(p.Add(a, v(u(c))+32)) = z
	Fn56711(m, z+12, d)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn56712(m, c+32, e)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn56713(m, c+32, e)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *I(p.Add(a, v(u(c))+32))
	bf = *I(p.Add(a, v(u(c))+36))
	Fn57541(m, be+40, k, 4, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *I(p.Add(a, v(u(c))+32))
	bi = *I(p.Add(a, v(u(c))+36))
	Fn57541(m, bh+44, k, 4, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *I(p.Add(a, v(u(c))+32))
	bl = *I(p.Add(a, v(u(c))+20))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 4, 4)))
	bn = *I(p.Add(a, v(u(c))+36))
	Fn57541(m, bk+48, bm, 4, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *I(p.Add(a, v(u(c))+32))
	bq = *I(p.Add(a, v(u(c))+36))
	Fn57541(m, bp+52, T, 2, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *I(p.Add(a, v(u(c))+32))
	bt = *I(p.Add(a, v(u(c))+36))
	Fn57541(m, bs+56, 1, 4, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *I(p.Add(a, v(u(c))+60))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 184, 4)))
	bx = *I(p.Add(a, v(u(c))+32))
	by = *I(p.Add(a, v(u(c))+36))
	Fn54500(m, bw+64, bx, by)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 184, 4)))
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(bA)), 24, 2))))
	V = 8
	if (U<<(uint(V)%32)|i(u(U)>>(uint(V)%32)))&65535 != 23 {
		goto q
	}
	if y&3 != 0 {
		goto r
	}
	Fn56650(m, l0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *I(p.Add(a, v(u(l0))+12))
	bD = *I(p.Add(a, v(u(l0))+8))
	bE = *I(p.Add(a, v(u(l0))+16))
	bF = *I(p.Add(a, u(l3)))
	bG = Fn56642(m, bD, bE, bF)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*I(p.Add(a, u(l2))) = bC + bG
	bI = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = 353
	*I(p.Add(a, v(u(c))+88)) = 504256
	bT = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, v(u(c))+8)) = bT
	A = 0
	bJ = Fn53750(m, c+52, c+72, 2, A, A, c+8, bI, A)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+60)) = bJ
r:
	W = T + R
	bL = *I(p.Add(a, v(u(c))+48))
	if bL != 0 {
		y = y + 1
		R = W
		goto p
	}
	X = W
o:
	Fn56689(m, l2, E, g, 1, d)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *I(p.Add(a, u(l2)))
	Fn57541(m, bN+16, X, 4, d)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Y = 10
s:
	m.G0 = c + 96
	return Y
d:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 360, 4)))
	bQ = *J(p.Add(a, v(u(l1))+48))
	k = aa + -1
	e = bQ
	goto e
f:
	*I(p.Add(a, v(u(c))+72)) = i(512) << (uint(C) % 32) & 130048
	af = 0
	ag = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	ah = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	D = (ag | ah<<16) & 131071
	if D != 0 {
		goto t
	}
	r = 147456
u:
	*H(p.Add(a, v(u(c))+76)) = h(r)
	ai = i(u(r) >> 16)
	*B(p.Add(a, v(u(c))+78)) = b(ai)
	goto g
t:
	r = D | 131072
	goto u
a:
	return 0
c:
	Y = 14
	goto s
k:
	n = L
	goto l
m:
	N = 4
	goto n
q:
	Fn58989(m, 1010026, 512001, 1046)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn60920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var R u
	a := m.M
	var aZ, e, b, c, S, a0, al, T, V, w, am, an, ao, a1, a2, a3 i
	var ap, W, a4, a5, a6, a7, aq, a8, a9, ba, bb, X, ar, as, x, at i
	var au, av, y, bc, bd, be, z, A, bf, bg, bh, C, n, bi, aw, Y i
	var ax, Z, bj, bk, bl, ay, az, o, k, q, E, aA, bm, aB, bn, bo i
	var bp, bq, br, bs, aC, bt, bu, bv, bw, bx, by, bz, bA, F, aD, aE i
	var aF, bB, G, bC, aG, bD, g, bE, bF, bG, bH, r, bI, bJ, bK, bL i
	var bM, bN, aH, aI, bO, bP, bQ, bR, aa, ab, ac, K, ad, L, aJ, aK i
	var N, aL, aM, aN, aO, bS, ae, bT, bU, bV, O, s, bW, aP, af, aQ i
	var ag, bX, bY, bZ, b0, ah i
	var ai, b1, b2, t, aR, b3, aS, aT, P, b4, b5 j
	var aj, b6, b7, b8, b9, ca, aU, aV, aW, aX, ak, l, Q d
	var aY f
	_, _, _, _, _ = a7, bk, bw, bL, bY
	aZ = m.G0
	e = aZ - 352
	m.G0 = e
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = base.F64_convert_i32_u(l1)
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 4)))
	a0 = *I(p.Add(a, v(u(c))+412))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	V = *I(p.Add(a, v(u(l0))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 2))) = h(V)
	w = base.I32_reinterpret_f32(base.F32_convert_i32_u(l1))
	am = 24
	an = 65280
	ao = 8
	*I(p.Add(a, u(e))) = w<<(uint(am)%32) | w&an<<(uint(ao)%32) | (i(u(w)>>(uint(ao)%32))&an | i(u(w)>>(uint(am)%32)))
	if V == 0 {
		goto j
	}
	a1 = *I(p.Add(a, u(l0)))
	base.MemoryCopy(m, e|6, a1, V)
j:
	a2 = Fn61062(m, b, al, T, e, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ap = a2 + -4
	W = a0 + al*68
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 602, 1))))
	if a4 == 1 {
		a5 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 732, 4)))
		a6 = *I(p.Add(a, v(u(l2))+4))
		a7 = Fn9559(m, a5+a6*36, 0)
		a = m.M
	}
	aq = 0
	a8 = *I(p.Add(a, v(u(c))+124))
	a9 = *I(p.Add(a, v(u(l2))+4))
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(a8+a9<<3)), 0, 8)))
	ba = Fn61151(m, b, W, T, ap, 1, ai)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		z = aq
		A = aq
		goto b
	}
k:
	X = 1
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 308, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ar+as+(-4-S))), 0, 4)))
	at = 24
	au = 65280
	av = 8
	y = x<<(uint(at)%32) | x&au<<(uint(av)%32) | (i(u(x)>>(uint(av)%32))&au | i(u(x)>>(uint(at)%32)))
	if y < X {
		z = y
		A = X
		goto b
	}
	b1 = *J(p.Add(a, v(u(b))+224))
	bc = *I(p.Add(a, v(u(b))+4))
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(bc)), 40, 8)))
	if v(b1) < v(b2) {
		z = y
		A = X
		goto b
	}
	bd = Fn61167(m, b, W, ar, as, 8, ai)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto k
	}
	z = y
	A = 0
b:
	bf = i(*B(p.Add(a, v(u(c))+602)))
	if bf != 1 {
		goto c
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 732, 4)))
	bh = *I(p.Add(a, v(u(l2))+4))
	C = bg + bh*36
l:
	R++
	if R&16383 == 0 {
		base.SpinRelax()
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	aw = 0
	Y = n & 2147483647
	if Y == 1 {
		goto m
	}
	ax = n + -1
n:
	if Y == 2147483647 {
		goto o
	}
	Z = ax
p:
	bj = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4))), base.Ui32(n), base.Ui32(Z)))
	if n != bj {
		goto l
	}
	if Z != 0 {
		goto c
	}
	if bi != 0 {
		goto q
	}
	if -1 < n {
		goto c
	}
q:
	bk = Fn9368(m, C, Y)
	a = m.M
c:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 300, 4)))
	*I(p.Add(a, v(u(b))+300)) = bl | 2
	if A == 0 {
		Q = d(1)
		goto d
	}
	ay = -4 - S
	az = z
	o = T
	k = ap
	q = W
	t = ai
	aj = d(1)
	E = 0
r:
	if k == 0 {
		goto s
	}
	aA = *I(p.Add(a, v(u(l2))+8))
	bm = *I(p.Add(a, v(u(b))+168))
	aB = 1
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 308, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 112, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 12, 4)))
	bq = m.T0[bp].(func(*base.Module, i, i, i, i, i) i)(m, aA, bm+aB, bn-S+-5, o+aB, k+-1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		Q = aj
		goto d
	}
s:
	if -1 < az {
		goto t
	}
	if E != 0 {
		goto f
	}
	bs = *I(p.Add(a, u(b)))
	aC = bs + 344
	aR = *J(p.Add(a, v(u(b))+224))
	bt = i(*B(p.Add(a, v(u(c))+602)))
	if bt == 1 {
		bu = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 732, 4)))
		bv = *I(p.Add(a, v(u(l2))+4))
		bw = Fn9559(m, bu+bv*36, 0)
		a = m.M
	}
	bx = Fn61168(m, b, aC, aR)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aa = bx
	ab = o + k
	ac = 0
	K = aC
	P = aR
	l = aj
	ad = 0
g:
	L = aa
u:
	aJ = *I(p.Add(a, v(u(b))+168))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 308, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+aK+ay)), 0, 4)))
	aL = 24
	aM = 65280
	aN = 8
	aO = N<<(uint(aL)%32) | N&aM<<(uint(aN)%32) | (i(u(N)>>(uint(aN)%32))&aM | i(u(N)>>(uint(aL)%32)))
	if aO < 1 {
		ae = L
		goto h
	}
	if L != 0 {
		ae = L
		goto h
	}
	b4 = *J(p.Add(a, v(u(b))+224))
	bS = *I(p.Add(a, v(u(b))+4))
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(bS)), 40, 8)))
	if v(b5) <= v(b4) {
		goto v
	}
	ae = 0
h:
	bT = i(*B(p.Add(a, v(u(c))+602)))
	if bT != 1 {
		goto e
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 732, 4)))
	bV = *I(p.Add(a, v(u(l2))+4))
	O = bU + bV*36
w:
	R++
	if R&16383 == 0 {
		base.SpinRelax()
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	aP = 0
	af = s & 2147483647
	if af == 1 {
		goto x
	}
	aQ = s + -1
y:
	if af == 2147483647 {
		goto z
	}
	ag = aQ
A:
	bX = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, O, i(0), 4))), base.Ui32(s), base.Ui32(ag)))
	if s != bX {
		goto w
	}
	if ag != 0 {
		goto e
	}
	if bW != 0 {
		goto B
	}
	if -1 < s {
		goto e
	}
B:
	bY = Fn9368(m, O, af)
	a = m.M
e:
	if ae != 0 {
		Q = l
		goto d
	}
	if base.F64_ne(l, d(0)) != 0 {
		az = aO
		o = ab
		k = ac
		q = K
		t = P
		aj = l
		E = ad
		goto r
	}
	Q = l
d:
	*D(p.Add(a, v(u(l0))+8)) = Q
	ah = 0
i:
	m.G0 = e + 352
	return ah
a:
	return 0
m:
	ax = aw
	goto n
o:
	Z = aw
	goto p
f:
	ah = 1
	goto i
t:
	bz = *I(p.Add(a, v(u(b))+168))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 308, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(bz+bA+ay)), 0, 4)))
	aD = 24
	aE = 65280
	aF = 8
	aY = base.F32_reinterpret_i32(F<<(uint(aD)%32) | F&aE<<(uint(aF)%32) | (i(u(F)>>(uint(aF)%32))&aE | i(u(F)>>(uint(aD)%32))))
	if base.F32_eq(aY, f(0)) != 0 {
		ah = E
		goto i
	}
	b3 = *J(p.Add(a, v(u(b))+224))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = b3
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 312, 4)))
	G = Fn52312(m, l2+16, e, 0, bB)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if G == 0 {
		goto f
	}
	aG = *I(p.Add(a, v(u(l2))+288))
	if aG == 0 {
		goto C
	}
	g = G + aG
D:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	if bE&2147483647 != 1 {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = 0
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = l0
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = base.F64_promote_f32(aY)
	b9 = *D(p.Add(a, v(u(l0))+8))
	bG = *I(p.Add(a, u(l2)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 4, 4)))
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 8)))
	r = E + 1
	aT = base.I64_extend_i32_u(r)
	if v(aS) <= v(aT) {
		aU = d(0)
		goto G
	}
	ca = Fn9283(m, base.F64_div(base.F64_convert_i64_u(aS-aT), base.F64_convert_i32_u(r)))
	a = m.M
	aU = ca
G:
	aV = d(0)
	aW = base.F64_mul(b9, aU)
	if base.F64_lt(aW, aV) != 0 {
		goto H
	}
	aX = aW
I:
	bI = i(*B(p.Add(a, v(u(c))+602)))
	if bI == 1 {
		bJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 732, 4)))
		bK = *I(p.Add(a, v(u(l2))+4))
		bL = Fn9559(m, bJ+bK*36, 0)
		a = m.M
	}
	if 2000000 < u(r) {
		goto J
	}
	ak = aX
K:
	bM = Fn61071(m, b)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aH = *I(p.Add(a, v(u(b))+308))
	aI = *I(p.Add(a, v(u(b))+168))
	if bM != 0 {
		goto L
	}
	bO = Fn61167(m, b, q, aI, aH, 8, t)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aa = bO
	ab = o
	ac = k
	K = q
	P = t
	l = ak
	ad = r
	goto g
C:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	g = bD
	goto D
E:
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	bF = *I(p.Add(a, v(u(g))+16))
	b7 = *D(p.Add(a, base.MemoryEA(m, v(u(bF)), 8, 8)))
	b8 = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, v(u(g))+8)) = base.F64_add(base.F64_mul(b6, b7), b8)
	goto F
H:
	aX = aV
	goto I
J:
	ak = d(0)
	goto K
L:
	bQ = Fn61151(m, b, q, aI, aH, 8, t)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aa = bQ
	ab = o
	ac = k
	K = q
	P = t
	l = ak
	ad = r
	goto g
v:
	bZ = Fn61167(m, b, K, aJ, aK, 8, P)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	L = bZ
	goto u
x:
	aQ = aP
	goto y
z:
	ag = aP
	goto A
}
func Fn61144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var o u
	a := m.M
	var ay, d, f, c, az, aA, aB, aC, W, aD, X, aE, aF, aG, aH, Y i
	var aI, aJ, aK, aL, aM, aN, aO, Z, aa, aP, aQ, aR, aS, aT, aU, e i
	var q, aV, aW, aX, aY, aZ, a0, g, F, w, ab, a1, a2, a3, a4, a5 i
	var ac, a6, a7, G, K, L, ad, ae, a8, a9, ba, x, r, bb, af, N i
	var ag, O, bc, bd, be, ah, bf, bg, bh, bi, bj, bk, bl, ai, bm, bn i
	var bo, y, s, bp, aj, P, ak, Q, bq, br, al, bs, bt, bu, bv, bw i
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, z, t, bJ, am i
	var R, an, S, bK, bL, bM, T, V, ao, A, C, ap, bN, aq, l, ar i
	var bO, bP, as, at, bQ, D, au, av, E, bR, bS, bT, bU, bV, bW, bX i
	var bY, bZ, aw, b0, b1, b2, b3, b4, b5, n i
	var b6, b7, b8, b9, ca, cb, ax, cc, cd, ce, cf j
	_, _, _, _ = a0, bd, br, bL
	ay = m.G0
	d = ay - 16
	m.G0 = d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn61150(m, l0, l2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if -1 < c {
		goto m
	}
	aA = m.G1
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+496)), 0, 4)))
	n = aB
c:
	m.G0 = d + 16
	return n
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4))) = l5
	aC = *I(p.Add(a, v(u(l0))+300))
	*I(p.Add(a, v(u(l0))+300)) = aC & 1025
	W = c * 68
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 412, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 565, 1))))
	if X&1 == 0 {
		goto n
	}
	aE = X & 254
	*B(p.Add(a, v(u(l0))+565)) = b(aE)
	aF = *I(p.Add(a, v(u(l0))+168))
	aG = *I(p.Add(a, u(l0)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 324, 4)))
	Y = aF + aH
	if l4 == 0 {
		goto o
	}
	base.MemoryCopy(m, Y, l3, l4)
o:
	aI = *I(p.Add(a, u(l0)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 412, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+c*68)), 32, 4)))
	aL = i(*H(p.Add(a, v(u(l0))+328)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = aK + aL*28
	e = l4
	q = Y
p:
	aV = *I(p.Add(a, v(u(l0))+336))
	if aV != 2 {
		goto q
	}
	aW = Fn61077(m, l0, 0, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto b
	}
q:
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 602, 1))))
	if aY == 1 {
		aZ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 732, 4)))
		a0 = Fn9559(m, aZ+c*36, 0)
		a = m.M
	}
	g = aD + W
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l5<<2+i(k[22]))), 0, 4)))
	if F&259 != 0 {
		goto r
	}
	w = 2224
s:
	ab = *I(p.Add(a, u(l0)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 412, 4)))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1+c*68)), 8, 1))))
	if a2 != 2 {
		goto t
	}
	a3 = Fn61202(m, l0, c, q, w, F)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if -1 < a3 {
		goto d
	}
	a5 = m.G1
	ac = a5 + 496
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if a6 == 137 {
		goto u
	}
	a7 = *I(p.Add(a, u(l0)))
	K = a7
j:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 456, 4)))
	ad = Fn9478(m, L)
	a = m.M
	if 64 < u(ad) {
		goto v
	}
	ae = L
w:
	*I(p.Add(a, u(d))) = ae
	Fn52178(m, 126, 64, d)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*I(p.Add(a, u(ac))) = 126
x:
	a9 = i(*B(p.Add(a, v(u(f))+602)))
	if a9 != 1 {
		goto b
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 732, 4)))
	x = ba + c*36
y:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	af = 0
	N = r & 2147483647
	if N == 1 {
		goto z
	}
	ag = r + -1
A:
	if N == 2147483647 {
		goto B
	}
	O = ag
C:
	bc = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4))), base.Ui32(r), base.Ui32(O)))
	if r != bc {
		goto y
	}
	if O != 0 {
		goto b
	}
	if bb != 0 {
		goto D
	}
	if -1 < r {
		goto b
	}
D:
	bd = Fn9368(m, x, N)
	a = m.M
b:
	b4 = m.G1
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4+496)), 0, 4)))
	n = b5
	goto c
a:
	return 0
n:
	aM = *I(p.Add(a, v(u(l0))+168))
	aN = *I(p.Add(a, u(l0)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 324, 4)))
	Z = aM + aO
	aa = Fn61063(m, l0, c, Z, l3, l4, d+12)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+324)) = aa
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	aR = *I(p.Add(a, u(l0)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 412, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS+W)), 32, 4)))
	aU = base.I32_div_s(aQ-aT, i(28))
	*H(p.Add(a, v(u(l0))+328)) = h(aU)
	e = aa
	q = Z
	goto p
r:
	w = e
	goto s
d:
	bH = i(*B(p.Add(a, v(u(f))+602)))
	if bH != 1 {
		goto f
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 732, 4)))
	z = bI + c*36
E:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	am = 0
	R = t & 2147483647
	if R == 1 {
		goto F
	}
	an = t + -1
G:
	if R == 2147483647 {
		goto H
	}
	S = an
I:
	bK = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4))), base.Ui32(t), base.Ui32(S)))
	if t != bK {
		goto E
	}
	if S != 0 {
		goto f
	}
	if bJ != 0 {
		goto J
	}
	if -1 < t {
		goto f
	}
J:
	bL = Fn9368(m, z, R)
	a = m.M
f:
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 1))))
	if bM&8 == 0 {
		E = e
		goto g
	}
	T = *I(p.Add(a, v(u(d))+12))
	if T == 0 {
		E = e
		goto g
	}
	cd = *J(p.Add(a, v(u(l0))+224))
	if cd == -1 {
		E = e
		goto g
	}
	V = *I(p.Add(a, v(u(l0))+168))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	if ao == T {
		av = V
		goto K
	}
	A = ao
	C = V
L:
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(A+14)), 0, 2))))
	if ap&16 != 0 {
		goto M
	}
	l = C
N:
	if ap&41 == 0 {
		goto O
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if ar == 255 {
		goto P
	}
	as = ar
	at = 1
Q:
	D = l + at + as
k:
	au = A + 28
	if au != T {
		A = au
		C = D
		goto L
	}
	av = D
K:
	E = av - V
g:
	bR = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 566, 1))) = b(bR)
	*I(p.Add(a, v(u(l0))+312)) = E
	if l1 != 0 {
		goto R
	}
	ce = *J(p.Add(a, v(u(l0))+224))
	if ce != -1 {
		n = 0
		goto c
	}
	bS = m.G1
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS+496)), 0, 4)))
	n = bT
	goto c
t:
	be = *I(p.Add(a, v(u(ab))+124))
	ah = c << 3
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(be+ah)), 0, 8)))
	bf = Fn61151(m, l0, g, q, w, F, b8)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		goto d
	}
l:
	b9 = *J(p.Add(a, v(u(l0))+224))
	bh = *I(p.Add(a, v(u(l0))+4))
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(bh)), 40, 8)))
	if v(b9) < v(ca) {
		goto S
	}
	if l5 != 0 {
		goto h
	}
	bi = *I(p.Add(a, v(u(d))+12))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	bk = i(*H(p.Add(a, v(u(g))+4)))
	if bi != bj+bk*28 {
		goto h
	}
S:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 568, 4)))
	if bl == 0 {
		goto e
	}
	ai = Fn61066(m, l0, c, l1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if ai == 0 {
		goto h
	}
	if ai != 2 {
		goto e
	}
	*J(p.Add(a, v(u(l0))+224)) = -1
	bn = i(*B(p.Add(a, v(u(f))+602)))
	if bn != 1 {
		goto i
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 732, 4)))
	y = bo + c*36
T:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	aj = 0
	P = s & 2147483647
	if P == 1 {
		goto U
	}
	ak = s + -1
V:
	if P == 2147483647 {
		goto W
	}
	Q = ak
X:
	bq = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4))), base.Ui32(s), base.Ui32(Q)))
	if s != bq {
		goto T
	}
	if Q != 0 {
		goto i
	}
	if bp != 0 {
		goto Y
	}
	if -1 < s {
		goto i
	}
Y:
	br = Fn9368(m, y, P)
	a = m.M
i:
	al = 120
	bs = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bs+496)), 0, 4))) = al
	n = al
	goto c
u:
	G = *I(p.Add(a, u(l0)))
	b6 = *J(p.Add(a, v(u(l0))+224))
	if b6 != -1 {
		K = G
		goto j
	}
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 8)))
	if b7 == 0 {
		goto x
	}
	K = G
	goto j
v:
	ae = L + ad + -64
	goto w
z:
	ag = af
	goto A
B:
	O = af
	goto C
e:
	ax = *J(p.Add(a, v(u(l0))+224))
	if ax == -1 {
		goto d
	}
	bF = *I(p.Add(a, v(u(l0))+4))
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(bF)), 40, 8)))
	if v(ax) < v(cc) {
		goto d
	}
	*J(p.Add(a, v(u(l0))+224)) = -1
	bG = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bG+496)), 0, 4))) = 120
	goto d
Z:
	*J(p.Add(a, v(u(l0))+224)) = -1
	bE = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bE+496)), 0, 4))) = 120
	goto e
h:
	bt = *I(p.Add(a, v(u(l0))+168))
	bu = *I(p.Add(a, v(u(l0))+308))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l5<<2+i(k[23]))), 0, 4)))
	bw = *I(p.Add(a, u(l0)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 124, 4)))
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(bx+ah)), 0, 8)))
	by = Fn61167(m, l0, g, bt, bu, bv, cb)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto e
	}
	if l5 != 0 {
		goto l
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	bB = *I(p.Add(a, v(u(l0))+168))
	bC = Fn55796(m, bA, q, bB, w, 1, d+4)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		goto l
	}
	goto Z
U:
	ak = aj
	goto V
W:
	Q = aj
	goto X
F:
	an = am
	goto G
H:
	S = am
	goto I
M:
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	aq = C + 1
	if bN == 0 {
		D = aq
		goto k
	}
	l = aq
	goto N
O:
	bQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(A+16)), 0, 2))))
	D = l + bQ
	goto k
P:
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))))
	as = bO<<8 | bP
	at = 3
	goto Q
R:
	cf = *J(p.Add(a, v(u(l0))+224))
	bU = *I(p.Add(a, v(u(l0))+204))
	bV = m.T0[bU].(func(*base.Module, i, j, i) i)(m, l0, cf, l1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		bX = *I(p.Add(a, v(u(l0))+300))
		*I(p.Add(a, v(u(l0))+300)) = bX | 2
		n = 0
		goto c
	}
	*J(p.Add(a, v(u(l0))+224)) = -1
	if e == 0 {
		goto aa
	}
	bY = *I(p.Add(a, v(u(l0))+168))
	base.MemoryCopy(m, bY, q, e)
aa:
	*I(p.Add(a, v(u(l0))+312)) = e
	bZ = *I(p.Add(a, u(l0)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 296, 4)))
	if aw == 0 {
		goto ab
	}
	b0 = *I(p.Add(a, v(u(l0))+168))
	base.MemoryFill(m, b0+e, i(0), aw)
ab:
	b1 = *I(p.Add(a, u(l0)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 296, 4)))
	*I(p.Add(a, v(u(l0))+308)) = b2 + e
	if l5 != 3 {
		goto b
	}
	b3 = *I(p.Add(a, v(u(l0))+300))
	*I(p.Add(a, v(u(l0))+300)) = b3 | 16
	goto b
}
func Fn64995(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, c, h, t, w, N, x, O, P, Q, k, f, R, S, T, y i
	var g, z, U, V, W, X, A, Y, n, Z, aa, C, ab, ac, ad, ae i
	var af, D, o, ag, ah, ai, E, aj, ak, al, am, an, F, ao, ap, aq i
	var ar, as, l, q, at, G, au, r, s, av, aw, ax, H, d, J, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 i
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk i
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA i
	var K, bB, bC, bD, bE, bF, e i
	var bG j
	_, _, _, _ = ad, al, aq, bD
	L = m.G0
	c = L - 32
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = h
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 896, 4)))
	if t != 0 {
		x = t
		goto d
	}
	w = Fn28607(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, v(u(h))+896)) = w
	x = w
d:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	P = *I(p.Add(a, v(u(l0))+8))
	Q = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 64, 4)))
	f = 0
	*B(p.Add(a, v(u(c))+23)) = b(f)
	R = Fn64948(m, c+24, 1041, c+23)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		e = f
		goto b
	}
	T = i(*B(p.Add(a, v(u(c))+23)))
	if T != 0 {
		goto e
	}
	y = 17820756
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	if z == 0 {
		goto g
	}
	U = *I(p.Add(a, u(k)))
	if U != 0 {
		goto h
	}
g:
	*I(p.Add(a, v(u(c))+16)) = g
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	W = m.T0[V].(func(*base.Module, i, i) i)(m, 220006, c+12)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		e = f
		goto b
	}
	A = *I(p.Add(a, v(u(c))+12))
	if A == 0 {
		e = f
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	n = m.T0[Y].(func(*base.Module, i, i) i)(m, 0, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto i
	}
	if n == 0 {
		goto j
	}
	D = 0
	*B(p.Add(a, v(u(k))+4)) = b(D)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 780, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4260, 4)))
	ah = Fn64790(m, ag, P, Q, D, O)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto k
	}
	*I(p.Add(a, v(u(h))+888)) = o
	*I(p.Add(a, v(u(k))+20)) = o
	*I(p.Add(a, u(k))) = n
	E = *I(p.Add(a, v(u(c))+12))
	if E == 0 {
		goto c
	}
	aj = *I(p.Add(a, v(u(c))+16))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, E)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto l
	}
c:
	l = *I(p.Add(a, v(u(k))+12))
	if l != 0 {
		goto m
	}
	q = Fn9012(m, 48)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.MemoryFill(m, q, i(0), i(48))
	*I(p.Add(a, v(u(k))+12)) = q
	G = 0
	*I(p.Add(a, v(u(c))+12)) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = G
	s = q
n:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aw = m.T0[av].(func(*base.Module, i, i) i)(m, 222673, c+12)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		e = f
		goto b
	}
	H = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = H
	d = s
	J = H
o:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if ay != 0 {
		goto p
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	aA = m.T0[az].(func(*base.Module, i, i, i) i)(m, 1069624, J, c+28)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		e = f
		goto b
	}
	aC = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(d))+4)) = aC
p:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if aD != 0 {
		goto q
	}
	aE = *I(p.Add(a, v(u(c))+12))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	aG = m.T0[aF].(func(*base.Module, i, i, i) i)(m, 1069039, aE, c+28)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		e = f
		goto b
	}
	aI = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(d))+8)) = aI
q:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if aJ != 0 {
		goto r
	}
	aK = *I(p.Add(a, v(u(c))+12))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	aM = m.T0[aL].(func(*base.Module, i, i, i) i)(m, 1069246, aK, c+28)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		e = f
		goto b
	}
	aO = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(d))+12)) = aO
r:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if aP != 0 {
		goto s
	}
	aQ = *I(p.Add(a, v(u(c))+12))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	aS = m.T0[aR].(func(*base.Module, i, i, i) i)(m, 1069339, aQ, c+28)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		e = f
		goto b
	}
	aU = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(d))+16)) = aU
s:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if aV != 0 {
		goto t
	}
	aW = *I(p.Add(a, v(u(c))+12))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	aY = m.T0[aX].(func(*base.Module, i, i, i) i)(m, 1069275, aW, c+28)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		e = f
		goto b
	}
	a0 = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(d))+20)) = a0
t:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if a1 != 0 {
		goto u
	}
	a2 = *I(p.Add(a, v(u(c))+12))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	a4 = m.T0[a3].(func(*base.Module, i, i, i) i)(m, 1069406, a2, c+28)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		e = f
		goto b
	}
	a6 = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(d))+24)) = a6
u:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if a7 != 0 {
		goto v
	}
	a8 = *I(p.Add(a, v(u(c))+12))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	ba = m.T0[a9].(func(*base.Module, i, i, i) i)(m, 1069371, a8, c+28)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		e = f
		goto b
	}
	bc = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(d))+28)) = bc
v:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if bd != 0 {
		goto w
	}
	be = *I(p.Add(a, v(u(c))+12))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	bg = m.T0[bf].(func(*base.Module, i, i, i) i)(m, 1069534, be, c+28)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		e = f
		goto b
	}
	bi = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(d))+32)) = bi
w:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	if bj != 0 {
		goto x
	}
	bk = *I(p.Add(a, v(u(c))+12))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	bm = m.T0[bl].(func(*base.Module, i, i, i) i)(m, 1069476, bk, c+28)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		e = f
		goto b
	}
	bo = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(d))+36)) = bo
x:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if bp != 0 {
		goto y
	}
	bq = *I(p.Add(a, v(u(c))+12))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	bs = m.T0[br].(func(*base.Module, i, i, i) i)(m, 1069442, bq, c+28)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		e = f
		goto b
	}
	bu = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(d))+40)) = bu
y:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if bv != 0 {
		goto z
	}
	bw = *I(p.Add(a, v(u(c))+12))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	by = m.T0[bx].(func(*base.Module, i, i, i) i)(m, 1069203, bw, c+28)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		e = f
		goto b
	}
	bA = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(d))+44)) = bA
z:
	*I(p.Add(a, v(u(h))+708)) = 2
	*I(p.Add(a, v(u(h))+692)) = 0
	e = 3
b:
	m.G0 = c + 32
	return e
a:
	return 0
e:
	y = 17697880
	goto f
k:
	K = *I(p.Add(a, v(u(c))+12))
	if K == 0 {
		goto A
	}
	bB = *I(p.Add(a, v(u(c))+16))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 8, 4)))
	bD = m.T0[bC].(func(*base.Module, i) i)(m, K)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto B
	}
A:
	e = 0
	goto b
h:
	*I(p.Add(a, v(u(h))+888)) = z
	goto c
i:
	aa = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if C == 0 {
		goto C
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	ad = m.T0[ac].(func(*base.Module, i) i)(m, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto D
	}
C:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(bG)
		m.ExcPending = 1
	}
	goto a
D:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	F = *I(p.Add(a, v(u(c))+12))
	if F == 0 {
		e = f
		goto b
	}
	ao = *I(p.Add(a, v(u(c))+16))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, F)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto E
	}
	e = f
	goto b
l:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	r = 0
	*I(p.Add(a, v(u(c))+12)) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = r
	if au != 0 {
		d = l
		J = r
		goto o
	}
	s = l
	goto n
B:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn65222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aM, g, h, aN, d, ae, aO, k, aP, af, ag, s, t, aQ, U, A i
	var ah, aR, V, W, aS, X, ai, aT, aj, aU, ak, aV, al, am, w, c i
	var aW, Y, an, ao, ap, x, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 i
	var aq, ar, a7, as, at, r, a8, a9, l, y, ba, C, au, bb, bc, Z i
	var D, e, bd, aa, av, be, bf, bg, bh, bi, bj, aw, ax, bk, ay, bl i
	var bm, E, G, H, az, bn, K, aA, n, L, N, O, bo, z, P, bp i
	var bq, br, bs, bt, Q, ab, aB, o, aC, bu, q, R, aD, aE, ac, bv i
	var aF, T, aG, bw, ad, bx, aH, by, aI, aJ i
	var bz, bA, bB j
	var aK, aL, bC f
	aM = m.G0
	g = aM - 16
	m.G0 = g
	h = Fn12247(m, l1, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if d != 0 {
		goto r
	}
	w = 0
c:
	c = Fn9012(m, 24)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = h
	Y = 0
	*I(p.Add(a, u(c))) = Y
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(Y)
	*I(p.Add(a, v(u(g))+8)) = l1
	an = 8
	ao = c + an
	ap = g + an
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if aX < Y {
		goto s
	}
	bz = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = bz
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(x+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = aY
t:
	aq = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = aq
	aK = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	ar = 1
	*B(p.Add(a, v(u(g))+12)) = b(ar)
	a7 = *I(p.Add(a, v(u(l1))+12))
	aL = base.F32_convert_i32_u(a7 + ar)
	if d == aq {
		goto u
	}
	if base.F32_lt(base.F32_mul(aK, base.F32_convert_i32_u(d)), aL) == 0 {
		q = d
		R = w
		goto d
	}
u:
	as = d<<1 | (base.B2i32(u(d) < 3) | base.B2i32(d&(d+-1) != 0))
	at = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(aL, aK)))
	if u(at) < u(as) {
		goto v
	}
	r = at
w:
	if r == 1 {
		l = 2
		goto f
	}
	if r&(r+-1) != 0 {
		goto x
	}
	l = r
f:
	y = *I(p.Add(a, v(u(l1))+4))
	if u(y) < u(l) {
		e = l
		goto y
	}
	if u(y) <= u(l) {
		goto a
	}
	ba = *I(p.Add(a, v(u(l1))+12))
	bC = *F(p.Add(a, v(u(l1))+16))
	C = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(ba), bC)))
	if u(y) < 3 {
		goto g
	}
	if 1 < u(base.I32_popcnt(y)) {
		goto g
	}
	if u(C) < 2 {
		goto z
	}
	au = i(1) << (uint(32-base.I32_clz(C+-1)) % 32)
A:
	Z = au
B:
	if u(Z) < u(l) {
		goto C
	}
	D = Z
D:
	if u(y) <= u(D) {
		goto a
	}
	if D == 0 {
		goto E
	}
	e = D
y:
	if u(e) < 1073741824 {
		goto F
	}
	Fn9770(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(aI)
	*I(p.Add(a, u(l0))) = aJ
	m.G0 = g + 16
	return
r:
	ae = base.I32_popcnt(d)
	if 1 < u(ae) {
		goto G
	}
	k = (d + -1) & h
i:
	aP = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(aP+k<<2)), 0, 4)))
	if af == 0 {
		w = k
		goto c
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if ag == 0 {
		w = k
		goto c
	}
	s = ag
H:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t == h {
		goto I
	}
	if 1 < u(ae) {
		goto J
	}
	U = t & (d + -1)
j:
	if U != k {
		w = k
		goto c
	}
K:
	am = *I(p.Add(a, u(s)))
	if am != 0 {
		s = am
		goto H
	}
	w = k
	goto c
G:
	if u(h) < u(d) {
		k = h
		goto i
	}
	aO = base.I32_rem_u_s(h, d)
	k = aO
	goto i
I:
	A = s + 8
	ah = 0
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if V < ah {
		goto L
	}
	W = V
M:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if X < 0 {
		goto N
	}
	ai = X
O:
	if W != ai {
		al = ah
		goto P
	}
	aT = *I(p.Add(a, u(A)))
	if V < 0 {
		goto Q
	}
	aj = A
R:
	aU = *I(p.Add(a, u(l2)))
	if X < 0 {
		goto S
	}
	ak = l2
T:
	aV = Fn9463(m, aj, ak, W)
	a = m.M
	al = base.B2i32(aV == 0)
P:
	if al == 0 {
		goto K
	}
	aI = 0
	aJ = s
	goto h
J:
	if u(t) < u(d) {
		U = t
		goto j
	}
	aQ = base.I32_rem_u_s(t, d)
	U = aQ
	goto j
L:
	W = aR
	goto M
N:
	ai = aS
	goto O
Q:
	aj = aT
	goto R
S:
	ak = aU
	goto T
s:
	aZ = *I(p.Add(a, u(x)))
	a0 = *I(p.Add(a, v(u(x))+4))
	Fn7948(m, ao, aZ, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 == 0 {
		goto t
	}
	a2 = i(m.ExcTag)
	bA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = 0
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 1))))
	if a3 != 1 {
		goto k
	}
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < a4 {
		goto k
	}
	a5 = *I(p.Add(a, v(u(c))+8))
	a6 = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, a5, a6&2147483647)
	a = m.M
k:
	Fn9018(m, c, 24)
	a = m.M
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bA)
		m.ExcPending = 1
	}
	goto b
d:
	aD = *I(p.Add(a, u(l1)))
	aE = aD + R<<2
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	if ac != 0 {
		goto U
	}
	bv = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, u(c))) = bv
	*I(p.Add(a, v(u(l1))+8)) = c
	*I(p.Add(a, u(aE))) = l1 + 8
	aF = *I(p.Add(a, u(c)))
	if aF == 0 {
		goto l
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	aG = q + -1
	if q&aG != 0 {
		goto V
	}
	ad = T & aG
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(aD+ad<<2)), 0, 4))) = c
l:
	aH = 1
	by = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = by + aH
	aI = aH
	aJ = c
	goto h
a:
	o = *I(p.Add(a, v(u(l1))+4))
	aC = o + -1
	if o&aC != 0 {
		goto W
	}
	q = o
	R = aC & h
	goto d
X:
	ay = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = av
	if ay == 0 {
		E = av
		goto Y
	}
	bl = *I(p.Add(a, v(u(l1))+4))
	Fn9018(m, ay, bl<<2)
	a = m.M
	bm = *I(p.Add(a, u(l1)))
	E = bm
Y:
	*I(p.Add(a, v(u(l1))+4)) = e
	if aa == 0 {
		goto Z
	}
	base.MemoryFill(m, E, i(0), aa)
Z:
	G = *I(p.Add(a, v(u(l1))+8))
	if G == 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	az = base.I32_popcnt(e)
	if 1 < u(az) {
		goto aa
	}
	K = H & (e + -1)
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(E+K<<2)), 0, 4))) = l1 + 8
	aA = *I(p.Add(a, u(G)))
	if aA == 0 {
		goto a
	}
	n = aA
	L = G
	N = K
ab:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if 1 < u(az) {
		goto ac
	}
	z = O & (e + -1)
o:
	if z != N {
		goto ad
	}
	Q = n
	ab = N
p:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if aB != 0 {
		n = aB
		L = Q
		N = ab
		goto ab
	}
	goto a
E:
	aw = *I(p.Add(a, u(l1)))
	ax = 0
	*I(p.Add(a, u(l1))) = ax
	if aw == ax {
		goto ae
	}
	bk = *I(p.Add(a, v(u(l1))+4))
	Fn9018(m, aw, bk<<2)
	a = m.M
ae:
	*I(p.Add(a, v(u(l1))+4)) = 0
	goto a
e:
	bf = i(m.ExcTag)
	bB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = 0
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 1))))
	if bg != 1 {
		goto q
	}
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < bh {
		goto q
	}
	bi = *I(p.Add(a, v(u(c))+8))
	bj = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, bi, bj&2147483647)
	a = m.M
q:
	Fn9018(m, c, 24)
	a = m.M
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(bB)
		m.ExcPending = 1
	}
	goto b
v:
	r = as
	goto w
x:
	a8 = Fn7927(m, r)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto e
	}
	l = a8
	goto f
g:
	bb = Fn7927(m, C)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto e
	}
	Z = bb
	goto B
z:
	au = C
	goto A
C:
	D = l
	goto D
F:
	aa = e << 2
	av = Fn9012(m, aa)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto e
	}
	goto X
aa:
	if u(H) < u(e) {
		K = H
		goto n
	}
	bn = base.I32_rem_u_s(H, e)
	K = bn
	goto n
ac:
	if u(O) < u(e) {
		z = O
		goto o
	}
	bo = base.I32_rem_u_s(O, e)
	z = bo
	goto o
ad:
	P = E + z<<2
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if bp == 0 {
		*I(p.Add(a, u(P))) = L
		Q = n
		ab = z
		goto p
	}
	bq = *I(p.Add(a, u(n)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = bq
	br = *I(p.Add(a, u(P)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4)))
	*I(p.Add(a, u(n))) = bs
	bt = *I(p.Add(a, u(P)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4))) = n
	Q = L
	ab = N
	goto p
W:
	if !(u(o) <= u(h)) {
		q = o
		R = h
		goto d
	}
	bu = base.I32_rem_u_s(h, o)
	q = o
	R = bu
	goto d
U:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(c))) = bx
	*I(p.Add(a, u(ac))) = c
	goto l
V:
	if u(T) < u(q) {
		ad = T
		goto m
	}
	bw = base.I32_rem_u_s(T, q)
	ad = bw
	goto m
}
func Fn65983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aa, aM, q, aN, O, P, ab, ac, ad, ae, Q, aO, af, aP, r, s i
	var aQ, aR, ag, l, ah, ai, aj, aS, R, ak, al, aT, am, an, t, S i
	var T, aU, aV, aW, ao, w, aX, aY, ap, aq, f, ar, aZ, a0, n, as i
	var at, U, a1, V, au, c, a2, o, a3, x, av, a4, y, g, W, z i
	var X, a5, aw, a6, a7, ax, a8, a9, ba, Y, d, b, h i
	var bb, bc, bd, be, A, bf, C, D, bg, bh, bi, bj, bk, bl, bm, bn j
	var bo, bp, ay, az, aA, aB, bq, E, F, G, aC, br, aD, bs, aE, bt j
	var aF, aG, bu, Z, aH, aI, aJ, aK, K, L, e, N, bv, aL, bw j
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 29956, 4)))
	if u(aa+-3) < 2 {
		goto l
	}
	aM = *I(p.Add(a, v(u(l0))+v(k[24])))
	O = aM
m:
	ad = O
	ae = O
n:
	if l4 == ae {
		goto o
	}
	return -72
p:
	if u(l4) < u(q) {
		goto q
	}
	P = q
r:
	ab = 1
	if u(ab) < u(P) {
		goto s
	}
	ac = ab
t:
	ad = q
	ae = ac
	goto n
l:
	q = *I(p.Add(a, v(u(l0))+v(k[24])))
	aN = *I(p.Add(a, v(u(l0))+v(k[25])))
	if aN == 0 {
		goto p
	}
	O = q
	goto m
q:
	P = l4
	goto r
s:
	ac = P
	goto t
o:
	if l2 == 0 {
		goto g
	}
	Q = *I(p.Add(a, v(u(l0))+v(k[26])))
	if l1 == Q {
		goto g
	}
	*I(p.Add(a, v(u(l0))+v(k[27]))) = Q
	*I(p.Add(a, v(u(l0))+v(k[26]))) = l1
	aO = *I(p.Add(a, v(u(l0))+v(k[28])))
	*I(p.Add(a, v(u(l0))+v(k[28]))) = l1
	*I(p.Add(a, v(u(l0))+v(k[29]))) = l1 + (aO - Q)
g:
	bb = *J(p.Add(a, v(u(l0))+v(k[30])))
	*J(p.Add(a, v(u(l0))+v(k[30]))) = bb + base.I64_extend_i32_u(l4)
	switch aa {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3, 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto c
	default:
		d = -1
	}
a:
	return d
b:
	return c
c:
	Y = 0
	*I(p.Add(a, v(u(l0))+v(k[31]))) = Y
	*I(p.Add(a, v(u(l0))+v(k[24]))) = Y
	d = Y
	goto a
z:
	if l4 == 0 {
		goto A
	}
	base.MemoryCopy(m, l0-l4+95792, l3, l4)
A:
	*I(p.Add(a, v(u(l0))+v(k[31]))) = 7
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 95788, 4)))
	*I(p.Add(a, v(u(l0))+v(k[24]))) = ba
	return 0
y:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30068, 4)))
	if a8 == 0 {
		goto c
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = l0 + i(k[32])
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	if v(Z) < 32 {
		goto B
	}
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	aI = *J(p.Add(a, v(u(h))+8))
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 8)))
	K = -4417276706812531889
	L = 31
	e = -7046029288634856825
	N = -8796714831421723037
	aL = ((((base.I64_rotl(aH, j(7))+base.I64_rotl(aI, j(1))+base.I64_rotl(aJ, j(12))+base.I64_rotl(aK, j(18))^base.I64_rotl(aI*K, L)*e)*e+N^base.I64_rotl(aH*K, L)*e)*e+N^base.I64_rotl(aJ*K, L)*e)*e+N^base.I64_rotl(aK*K, L)*e)*e + N
C:
	bw = Fn65813(m, aL+Z, l0+30008, base.I32_wrap_i64(Z))
	a = m.M
	if a9 == base.I32_wrap_i64(bw) {
		goto c
	}
	return -22
x:
	aX = *I(p.Add(a, v(u(l0))+v(k[25])))
	switch aX {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
		d = -20
		goto a
	}
w:
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 2))))
	ak = 1
	al = R & ak
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 2, 1))))
	am = aT<<16 | R
	an = 3
	t = i(u(am) >> (uint(an) % 32))
	S = -20
	T = i(u(R)>>(uint(ak)%32)) & an
	switch T + -1 {
	case 0:
		goto G
	default:
	case 2:
		d = S
		goto a
	}
	aV = *I(p.Add(a, v(u(l0))+v(k[33])))
	if u(aV) < u(t) {
		d = S
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30092, 4))) = t
	*I(p.Add(a, v(u(l0))+v(k[25]))) = T
	*I(p.Add(a, v(u(l0))+v(k[24]))) = t
	if u(am) < 8 {
		goto H
	}
I:
	w = al + 3
d:
	*I(p.Add(a, v(u(l0))+v(k[31]))) = w
	return 0
v:
	ah = l0 + 95784
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30056, 4)))
	if l4 == 0 {
		goto J
	}
	base.MemoryCopy(m, ah+(ai-l4), l3, l4)
J:
	aj = Fn65981(m, l0, ah, ai)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto K
	}
	if 4294967176 < u(aj) {
		d = aj
		goto a
	}
	*I(p.Add(a, v(u(l0))+v(k[31]))) = 2
	*I(p.Add(a, v(u(l0))+v(k[24]))) = 3
	return 0
u:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30060, 4)))
	if af != 0 {
		goto h
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if aP&-16 != 407710288 {
		goto h
	}
	if l4 == 0 {
		goto L
	}
	base.MemoryCopy(m, l0+95784, l3, l4)
L:
	*I(p.Add(a, v(u(l0))+v(k[31]))) = 6
	*I(p.Add(a, v(u(l0))+v(k[24]))) = 8 - l4
	return 0
h:
	if af != 0 {
		goto M
	}
	r = 5
N:
	if u(l4) < u(r) {
		l = -72
		goto O
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3+r+-1)), 0, 1))))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(s&3<<2)), 14731184, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(s)>>4)&12)), 14731200, 4)))
	ag = s & 32
	l = aQ + r + aR + base.B2i32(ag == 0) + base.B2i32(u(s) < 64)&i(u(ag)>>5)
O:
	*I(p.Add(a, v(u(l0))+v(k[34]))) = l
	if 4294967176 < u(l) {
		d = l
		goto a
	}
	if l4 == 0 {
		goto P
	}
	base.MemoryCopy(m, l0+95784, l3, l4)
P:
	*I(p.Add(a, v(u(l0))+v(k[31]))) = 1
	*I(p.Add(a, v(u(l0))+v(k[24]))) = l - l4
	return 0
M:
	r = 1
	goto N
K:
	return 0
H:
	if al == 0 {
		goto Q
	}
	aW = *I(p.Add(a, v(u(l0))+v(k[35])))
	if aW == 0 {
		goto R
	}
	*I(p.Add(a, v(u(l0))+v(k[24]))) = 4
	w = 5
	goto d
G:
	aU = *I(p.Add(a, v(u(l0))+v(k[33])))
	if aU == 0 {
		d = S
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30092, 4))) = t
	*I(p.Add(a, v(u(l0))+v(k[25]))) = T
	*I(p.Add(a, v(u(l0))+v(k[24]))) = 1
	goto I
Q:
	*I(p.Add(a, v(u(l0))+v(k[24]))) = 3
	w = 2
	goto d
R:
	ao = 0
	*I(p.Add(a, v(u(l0))+v(k[24]))) = ao
	w = ao
	goto d
i:
	bc = *J(p.Add(a, v(u(l0))+v(k[36])))
	*J(p.Add(a, v(u(l0))+v(k[36]))) = bc + base.I64_extend_i32_u(c)
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30068, 4)))
	if a2 == 0 {
		aw = au
		goto S
	}
	b = l0 + i(k[32])
	if l1 == 0 {
		goto e
	}
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(b))) = bd + base.I64_extend_i32_u(c)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	if 31 < u(o+c) {
		goto T
	}
	if c == 0 {
		goto U
	}
	base.MemoryCopy(m, l0+29968+o+40, l1, c)
U:
	a3 = *I(p.Add(a, v(u(b))+72))
	*I(p.Add(a, v(u(b))+72)) = a3 + c
e:
	a5 = *I(p.Add(a, v(u(l0))+v(k[24])))
	aw = a5
S:
	*I(p.Add(a, v(u(l0))+v(k[26]))) = l1 + c
	if aw != 0 {
		goto b
	}
	a6 = *I(p.Add(a, v(u(l0))+v(k[31])))
	if a6 != 4 {
		goto V
	}
	aG = *J(p.Add(a, v(u(l0))+v(k[37])))
	if aG == -1 {
		goto W
	}
	bu = *J(p.Add(a, v(u(l0))+v(k[36])))
	if bu != aG {
		d = -20
		goto a
	}
W:
	a7 = *I(p.Add(a, v(u(l0))+v(k[35])))
	if a7 == 0 {
		goto X
	}
	*I(p.Add(a, v(u(l0))+v(k[31]))) = 5
	*I(p.Add(a, v(u(l0))+v(k[24]))) = 4
	goto b
Y:
	V = 0
	*I(p.Add(a, v(u(l0))+v(k[24]))) = V
	au = V
	c = V
	goto i
j:
	a1 = *I(p.Add(a, v(u(l0))+v(k[33])))
	if u(U) <= u(a1) {
		au = at
		c = U
		goto i
	}
	return -20
f:
	as = 0
	*I(p.Add(a, v(u(l0))+v(k[24]))) = as
	if 4294967176 < u(n) {
		d = n
		goto a
	}
	at = as
	U = n
	goto j
F:
	a0 = Fn65991(m, l0, l1, l2, l3, l4, 1)
	a = m.M
	n = a0
	goto f
E:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 30092, 4)))
	if u(f) <= u(l2) {
		goto Z
	}
	ar = -70
aa:
	*I(p.Add(a, v(u(l0))+v(k[24]))) = 0
	return ar
D:
	if !(u(l4) <= u(l2)) {
		return -70
	}
	if l1 != 0 {
		goto ab
	}
	if l4 == 0 {
		ap = ad
		goto k
	}
	return -74
k:
	aq = ap - l4
	*I(p.Add(a, v(u(l0))+v(k[24]))) = aq
	at = aq
	U = l4
	goto j
ab:
	if l4 == 0 {
		goto ac
	}
	base.MemoryCopy(m, l1, l3, l4)
ac:
	if !(u(l4) <= 4294967176) {
		return l4
	}
	aY = *I(p.Add(a, v(u(l0))+v(k[24])))
	ap = aY
	goto k
ad:
	if f == 0 {
		n = f
		goto f
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	base.MemoryFill(m, l1, aZ, f)
	n = f
	goto f
Z:
	if l1 != 0 {
		goto ad
	}
	if f == 0 {
		goto Y
	}
	ar = -74
	goto aa
T:
	x = l1 + c
	if o == 0 {
		y = l1
		goto ae
	}
	av = 32 - o
	if av == 0 {
		goto af
	}
	base.MemoryCopy(m, l0+30008+o, l1, av)
af:
	a4 = *I(p.Add(a, v(u(b))+72))
	*I(p.Add(a, v(u(b))+72)) = 0
	be = *J(p.Add(a, v(u(b))+40))
	A = -4417276706812531889
	bf = *J(p.Add(a, v(u(b))+8))
	C = 31
	D = -7046029288634856825
	*J(p.Add(a, v(u(b))+8)) = base.I64_rotl(be*A+bf, C) * D
	bg = *J(p.Add(a, v(u(b))+48))
	bh = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+16)) = base.I64_rotl(bg*A+bh, C) * D
	bi = *J(p.Add(a, v(u(b))+56))
	bj = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+24)) = base.I64_rotl(bi*A+bj, C) * D
	bk = *J(p.Add(a, v(u(b))+64))
	bl = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, v(u(b))+32)) = base.I64_rotl(bk*A+bl, C) * D
	y = l1 - a4 + 32
ae:
	if u(x) < u(y+32) {
		z = y
		goto ag
	}
	bm = *J(p.Add(a, v(u(b))+32))
	bn = *J(p.Add(a, v(u(b))+24))
	bo = *J(p.Add(a, v(u(b))+16))
	bp = *J(p.Add(a, v(u(b))+8))
	g = y
	ay = bm
	az = bn
	aA = bo
	aB = bp
ah:
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	E = -4417276706812531889
	F = 31
	G = -7046029288634856825
	aC = base.I64_rotl(bq*E+aB, F) * G
	*J(p.Add(a, v(u(b))+8)) = aC
	br = *J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8)))
	aD = base.I64_rotl(br*E+aA, F) * G
	*J(p.Add(a, v(u(b))+16)) = aD
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8)))
	aE = base.I64_rotl(bs*E+az, F) * G
	*J(p.Add(a, v(u(b))+24)) = aE
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 8)))
	aF = base.I64_rotl(bt*E+ay, F) * G
	*J(p.Add(a, v(u(b))+32)) = aF
	W = g + 32
	if u(W) <= u(x+-32) {
		g = W
		ay = aF
		az = aE
		aA = aD
		aB = aC
		goto ah
	}
	z = W
ag:
	if u(x) <= u(z) {
		goto e
	}
	X = x - z
	if X == 0 {
		goto ai
	}
	base.MemoryCopy(m, l0+30008, z, X)
ai:
	*I(p.Add(a, v(u(b))+72)) = X
	goto e
V:
	*I(p.Add(a, v(u(l0))+v(k[24]))) = 3
	*I(p.Add(a, v(u(l0))+v(k[31]))) = 2
	goto b
X:
	ax = 0
	*I(p.Add(a, v(u(l0))+v(k[31]))) = ax
	*I(p.Add(a, v(u(l0))+v(k[24]))) = ax
	goto b
B:
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	aL = bv + 2870177450012600261
	goto C
}
