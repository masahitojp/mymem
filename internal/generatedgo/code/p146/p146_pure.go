package p146

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p145"
	"sync/atomic"
	p "unsafe"
)

func Fn2105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, Q, al, am, R, an, r, S, T, ao, s, ap, aq, U, ar, as i
	var b, at, au, av, V, aw, ax, n, ay, k, az, o, aA, t, aB, aC i
	var aD, w, aE, e, aF, aG, x, aH, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV, y, aW, aX, aY, aZ, a0, a1, z, a2, A i
	var l, a3, W, X, Y, q, h, C, D, Z, a4, E, a5, a6, a7, aa i
	var ab, a8, a9, ba, j, bb, F, bc, bd, be, bf, G, bg, bh, bi, bj i
	var bk, H, bl, bm, bn, bo, bp, J, bq, br, bs, bt, bu, bv, K, bw i
	var f, bx, by, bz, L, bA, bB, bC, bD, bE, ac, bF, bG, bH, bI, bJ i
	var ad, bK, bL, bM, bN, bO, ae, bP, bQ, bR, c, d, af, bS, ag, bT i
	var N, ah, ai, aj, O, P, bU, bV, ak, bW, bX i
	_ = a4
	if l3 == 0 {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	if g == 0 {
		goto d
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	if l2 == 0 {
		goto d
	}
	if Q != 0 {
		goto k
	}
d:
	Fn2571(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn2573(m, 526117, 457, 355026)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	R = 0
	Fn2574(m, 16, 124, R, R)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	return -1
k:
	r = 0
	S = *I(p.Add(a, v(u(l3))+12))
	if S == r {
		s = r
		goto f
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if T == 0 {
		s = r
		goto f
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	s = i(u(ao^-1)>>2) & 1
f:
	if s != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn2573(m, 526117, 462, 355026)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	U = 0
	Fn2574(m, 16, 159, U, U)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		return -1
	}
a:
	return 0
l:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 48, 4)))
	b = Fn1416(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if b != 0 {
		goto m
	}
	Fn2571(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn2573(m, 526117, 468, 355026)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	V = 0
	Fn2574(m, 16, 524291, V, V)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	return -1
m:
	Fn1421(m, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	n = Fn1423(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	k = Fn1423(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	o = Fn1423(m, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	t = Fn1423(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if t != 0 {
		goto n
	}
	Fn2571(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn2573(m, 526117, 477, 355026)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 16, 524291, w, w)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = w
	d = -1
b:
	if b == 0 {
		goto g
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if af == 0 {
		goto o
	}
	*I(p.Add(a, v(u(b))+36)) = af + -1
p:
	Fn1420(m, b)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn2033(m, c)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	return d
n:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if e != 0 {
		goto q
	}
	Fn2571(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn2573(m, 526117, 483, 355026)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 16, 524304, x, x)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	c = x
	d = -1
	goto b
q:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	if aJ == 0 {
		goto c
	}
	aK = *I(p.Add(a, u(l2)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 4)))
	if aL != 0 {
		goto c
	}
	aM = *I(p.Add(a, u(l2)))
	aN = Fn1388(m, aM, e)
	a = m.M
	if -1 < aN {
		goto c
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	if aP == 0 {
		goto c
	}
	aQ = *I(p.Add(a, v(u(l2))+4))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 12, 4)))
	if aR != 0 {
		goto c
	}
	aS = *I(p.Add(a, v(u(l2))+4))
	aT = Fn1388(m, aS, e)
	a = m.M
	if aT < 0 {
		goto r
	}
c:
	Fn2571(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn2573(m, 526117, 488, 355026)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 16, 156, y, y)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	c = 0
	d = y
	goto b
r:
	aX = *I(p.Add(a, v(u(l2))+4))
	aY = Fn2075(m, g, k, aX, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto s
	}
	Fn2571(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn2573(m, 526117, 494, 355026)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 16, 524291, z, z)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	c = z
	d = -1
	goto b
s:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	l = A + -1
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if a3&4 == 0 {
		goto t
	}
	W = *I(p.Add(a, v(u(e))+8))
	X = 0
	if X < W {
		goto u
	}
	Y = X
v:
	q = 0
	h = q
	C = q
	D = q
	Z = q
w:
	if Y == h {
		goto x
	}
	a4 = base.B2i32(l == h)
	if l == h {
		goto y
	}
	E = Z
z:
	a5 = *I(p.Add(a, u(e)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5+C)), 0, 4)))
	a7 = Fn1357(m, a6)
	a = m.M
	if l == h {
		goto A
	}
	aa = 0
B:
	h = h + 1
	C = C + 4
	D = (E^-1)&32 + D + aa
	Z = E
	goto w
h:
	bc = Fn1374(m, l0, F, o)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		goto C
	}
	Fn2571(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn2573(m, 526117, 505, 355026)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	G = 0
	Fn2574(m, 16, 524291, G, G)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	c = G
	d = -1
	goto b
e:
	if l1<<3 <= j {
		F = l1
		goto h
	}
	bb = base.I32_div_s(j+7, i(8))
	F = bb
	goto h
t:
	if A != 0 {
		goto D
	}
	j = 0
	goto e
u:
	Y = W
	goto v
x:
	if A != 0 {
		goto E
	}
	ab = 0
F:
	j = ab
	goto e
y:
	E = -1
	goto z
A:
	aa = a7
	goto B
E:
	ab = D
	goto F
D:
	a8 = *I(p.Add(a, u(e)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8+l<<2)), 0, 4)))
	ba = Fn1357(m, a9)
	a = m.M
	j = ba + l<<5
	goto e
C:
	if F<<3 <= j {
		goto i
	}
	bh = Fn1477(m, o, o, 8-j&7)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn2573(m, 526117, 510, 355026)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	H = 0
	Fn2574(m, 16, 524291, H, H)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	c = H
	d = -1
	goto b
i:
	bm = Fn1447(m, n, o, k, e, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		goto G
	}
	Fn2571(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn2573(m, 526117, 515, 355026)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	J = 0
	Fn2574(m, 16, 524291, J, J)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	c = J
	d = -1
	goto b
G:
	br = *I(p.Add(a, u(l2)))
	bs = Fn1447(m, k, br, k, e, b)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		goto H
	}
	Fn2571(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn2573(m, 526117, 520, 355026)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	K = 0
	Fn2574(m, 16, 524291, K, K)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	c = K
	d = -1
	goto b
H:
	f = Fn2036(m, g)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if f != 0 {
		goto I
	}
	Fn2571(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn2573(m, 526117, 525, 355026)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	L = 0
	Fn2574(m, 16, 524304, L, L)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	c = L
	d = -1
	goto b
I:
	bB = Fn2073(m, g, f, n, Q, k, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto J
	}
	Fn2571(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn2573(m, 526117, 529, 355026)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ac = 0
	Fn2574(m, 16, 524304, ac, ac)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	c = f
	d = -1
	goto b
J:
	bG = Fn2068(m, g, f, t, 0, b)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		goto K
	}
	Fn2571(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn2573(m, 526117, 534, 355026)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ad = 0
	Fn2574(m, 16, 524304, ad, ad)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	c = f
	d = -1
	goto b
K:
	bL = Fn1440(m, n, t, e, b)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		goto L
	}
	Fn2571(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn2573(m, 526117, 539, 355026)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ae = 0
	Fn2574(m, 16, 524291, ae, ae)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	c = f
	d = -1
	goto b
L:
	bQ = *I(p.Add(a, u(l2)))
	bR = Fn1388(m, n, bQ)
	a = m.M
	c = f
	d = base.B2i32(bR == 0)
	goto b
g:
	goto p
o:
	bS = *I(p.Add(a, v(u(b))+24))
	ag = bS + -1
	*I(p.Add(a, v(u(b))+24)) = ag
	bT = *I(p.Add(a, v(u(b))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(bT+ag<<2)), 0, 4)))
	ah = *I(p.Add(a, v(u(b))+32))
	if u(ah) <= u(N) {
		goto j
	}
	ai = *I(p.Add(a, v(u(b))+12))
	aj = N - ah
	*I(p.Add(a, v(u(b))+12)) = ai + aj
	O = aj
	P = (ai + -1) & 15
M:
	if O == 0 {
		goto j
	}
	if P != 0 {
		goto N
	}
	bU = *I(p.Add(a, v(u(b))+4))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = bV
	ak = 15
O:
	O = O + 1
	P = ak
	goto M
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = N
	goto g
N:
	ak = P + -1
	goto O
}
func Fn2583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, b, ae, af, C, ag, ah, ai, aj, j, D, ak, al, am, an, k i
	var ao, E, ap, aq, ar, as, l, at, n, au, F, e, c, f, av, aw i
	var ax, ay, az, o, aA, G, aB, aC, H, aD, J, aE, q, K, aF, aG i
	var aH, r, aI, aJ, aK, aL, L, aM, aN, N, aO, s, t, aP, aQ, aR i
	var aS, aT, O, g, aU, aV, aW, P, aX, aY, aZ, a0, Q, a1, R, w i
	var a2, a3, a4, x, a5, S, y, T, a6, a7, a8, a9, U, ba, bb, bc i
	var bd, be, bf, z, bg, V, W, bh, bi, bj, X, Y, Z, aa, A, bk i
	var bl, bm, bn, bo, B, bp, bq, br, ab, bs, d, bt, ac, bu, bv, h i
	_, _, _, _, _, _ = ai, ak, ap, aQ, aY, bl
	ad = m.G0
	b = ad - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	if l0 != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn2573(m, 524254, 43, 85623)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	C = 0
	Fn2574(m, 6, 150, C, C)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	h = -2
c:
	m.G0 = b + 32
	return h
l:
	Fn3353(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	ai = Fn2576(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if j == 0 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if D != 0 {
		goto m
	}
	ak = Fn2580(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn2573(m, 524254, 57, 85623)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 6, 154, k, k)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = k
b:
	Fn3353(m, l0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 0
	ac = d
n:
	bu = *I(p.Add(a, v(u(b))+28))
	Fn2977(m, bu)
	a = m.M
	bv = m.ExcPending
	if bv == 0 {
		h = ac
		goto c
	}
a:
	return 0
e:
	h = 1
	goto c
o:
	Fn2571(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn2573(m, 524254, 219, 85623)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ab = 0
	Fn2574(m, 6, 134, ab, ab)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	d = -1
	goto b
p:
	bl = Fn2580(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn2573(m, 524254, 75, 85623)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	B = 0
	Fn2574(m, 6, 134, B, B)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	d = B
	goto b
q:
	X = *I(p.Add(a, u(l0)))
	if X == 1024 {
		goto r
	}
	if X != 512 {
		goto o
	}
	Y = *I(p.Add(a, v(u(g))+76))
	if Y != 0 {
		aa = Y
		goto f
	}
	goto e
s:
	aY = Fn2578(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = c
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	Q = *I(p.Add(a, v(u(c))+12))
	if Q != 0 {
		goto t
	}
	R = 0
u:
	w = m.T0[a0].(func(*base.Module, i) i)(m, R)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = w
	if w != 0 {
		goto v
	}
	Fn2571(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn2573(m, 524254, 160, 85623)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 6, 134, x, x)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	d = x
	goto b
d:
	aQ = Fn2578(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, v(u(b))+28))
	Fn2977(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	O = 0
	*I(p.Add(a, v(u(b))+28)) = O
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if g == O {
		goto w
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 4)))
	if aU != 0 {
		goto q
	}
w:
	Fn2571(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn2573(m, 524254, 204, 85623)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	P = 0
	Fn2574(m, 6, 150, P, P)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	h = -2
	goto c
m:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 56, 4)))
	if E == 0 {
		goto g
	}
	if E == j {
		goto g
	}
	ap = Fn2580(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn2573(m, 524254, 67, 85623)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 6, 786691, l, l)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = l
	goto b
g:
	n = Fn2972(m, j, 13)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if n == 0 {
		goto p
	}
	F = 0
	e = 1
	c = F
	f = F
x:
	if 2 < u(e) {
		goto h
	}
	if f != 0 {
		goto h
	}
	Fn2584(m, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, v(u(b))+28))
	Fn2977(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = 0
	if e != 1 {
		goto y
	}
	ay = *I(p.Add(a, v(u(l0))+4))
	az = *I(p.Add(a, v(u(l0))+8))
	o = Fn2585(m, ay, n, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if o != 0 {
		goto z
	}
	G = 0
	s = G
	t = G
i:
	e = e + 1
	c = s
	f = t
	goto x
h:
	if f != 0 {
		goto s
	}
	Fn2584(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto d
j:
	aF = *I(p.Add(a, v(u(l0))+16))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 12, 4)))
	aH = *I(p.Add(a, v(u(l0))+8))
	r = Fn2973(m, K, aG, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = r
	if r != 0 {
		goto A
	}
	N = 0
B:
	Fn2977(m, r)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	s = q
	t = N
	goto i
y:
	aC = *I(p.Add(a, v(u(l0))+16))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 20, 4)))
	aD = *I(p.Add(a, v(u(l0))+8))
	J = Fn2586(m, H, n, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if J == 0 {
		goto d
	}
	q = J
	K = H
	goto j
z:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	q = o
	K = aB
	goto j
A:
	aJ = *I(p.Add(a, v(u(l0))+72))
	aK = *I(p.Add(a, v(u(l0))+4))
	aL = *I(p.Add(a, v(u(l0))+8))
	L = Fn3228(m, aJ, aK, b+28, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, v(u(b))+28))
	if aN != 0 {
		s = q
		t = L
		goto i
	}
	N = L
	goto B
t:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 108, 4)))
	R = a1
	goto u
v:
	S = *I(p.Add(a, v(u(c))+8))
	if S != 0 {
		goto C
	}
	y = 9359917
D:
	if l1 == 1024 {
		goto E
	}
	if l1 != 512 {
		goto F
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if T != 0 {
		V = T
		goto k
	}
	Fn2571(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn2573(m, 524254, 168, 85623)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(b))+4)) = y
	*I(p.Add(a, u(b))) = a8
	Fn2574(m, 6, 235, 173924, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	d = -2
	goto b
C:
	y = S
	goto D
k:
	W = m.T0[V].(func(*base.Module, i, i, i) i)(m, w, f, l2)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if W < 1 {
		d = W
		goto b
	}
	bi = *I(p.Add(a, v(u(b))+28))
	Fn2977(m, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto e
F:
	Fn2571(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn2573(m, 524254, 185, 85623)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 6, 134, z, z)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	d = z
	goto b
E:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if U != 0 {
		V = U
		goto k
	}
	Fn2571(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn2573(m, 524254, 177, 85623)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(b))+20)) = y
	*I(p.Add(a, v(u(b))+16)) = bc
	Fn2574(m, 6, 235, 173943, b+16)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	d = -2
	goto b
f:
	A = m.T0[aa].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if 0 < A {
		ac = A
		goto n
	}
	d = A
	goto b
r:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 84, 4)))
	if Z == 0 {
		goto e
	}
	aa = Z
	goto f
}
func Fn2637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, o, c, d, e, q, r, K, s, L, t, N, af, O, P, f i
	var l, Q, aB, aC, ag, aD, aE, aF, R, aG, ah, aH, ai, aj, w, x i
	var y, z, A, ak, C, al, am, an, ao, h, S, g, T, aI, aJ, aK i
	var aL, aM, U, V, W, X, aN, ap, aq, D, E, F, G, H, ar, as i
	var J, at, au, av, aw, j, Y, b, Z, aO, aP, aQ, aR, aS, aa, ab i
	var ac, k, ad, aT, aU, aV, aW, aX, ax, aY, ay, aZ, az, aA, n i
	ae = -1
	if l0 == 0 {
		n = ae
		goto a
	}
	if l2 == 0 {
		n = ae
		goto a
	}
	if l1 == 128 {
		goto b
	}
	if l1 == 256 {
		goto b
	}
	if l1 == 192 {
		goto b
	}
	return -2
a:
	return n
b:
	if l1 != 128 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 240, 4))) = 10
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = 24
	d = 65280
	e = 8
	q = o<<(uint(c)%32) | o&d<<(uint(e)%32) | (i(u(o)>>(uint(e)%32))&d | i(u(o)>>(uint(c)%32)))
	*I(p.Add(a, u(l2))) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	K = r<<(uint(c)%32) | r&d<<(uint(e)%32) | (i(u(r)>>(uint(e)%32))&d | i(u(r)>>(uint(c)%32)))
	*I(p.Add(a, v(u(l2))+4)) = K
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	L = s<<(uint(c)%32) | s&d<<(uint(e)%32) | (i(u(s)>>(uint(e)%32))&d | i(u(s)>>(uint(c)%32)))
	*I(p.Add(a, v(u(l2))+8)) = L
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	N = t<<(uint(c)%32) | t&d<<(uint(e)%32) | (i(u(t)>>(uint(e)%32))&d | i(u(t)>>(uint(c)%32)))
	*I(p.Add(a, v(u(l2))+12)) = N
	if l1 != 128 {
		goto e
	}
	af = q
	O = 9479440
	P = -160
f:
	f = l2 + P
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f+172)), 0, 4)))
	Q = 1020
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>14)&Q)), 9475347, 1))))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>6)&Q)), 9476370, 1))))
	ag = 16
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l&255<<2)), 9477393, 1))))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>22)&Q)), 9478416, 1))))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	R = aB<<24 ^ af ^ aC<<(uint(ag)%32) ^ aD<<8 ^ aE ^ aF
	*I(p.Add(a, base.MemoryEA(m, v(u(f+176)), 0, 4))) = R
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(f+164)), 0, 4)))
	ah = aG ^ R
	*I(p.Add(a, base.MemoryEA(m, v(u(f+180)), 0, 4))) = ah
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(f+168)), 0, 4)))
	ai = aH ^ ah
	*I(p.Add(a, base.MemoryEA(m, v(u(f+184)), 0, 4))) = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(f+188)), 0, 4))) = ai ^ l
	aj = P + ag
	if aj != 0 {
		af = R
		O = O + 4
		P = aj
		goto f
	}
g:
	n = 0
	goto a
d:
	if l1 == 192 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 240, 4))) = 12
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 240, 4))) = 14
	goto c
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	x = 24
	y = 65280
	z = 8
	*I(p.Add(a, v(u(l2))+16)) = w<<(uint(x)%32) | w&y<<(uint(z)%32) | (i(u(w)>>(uint(z)%32))&y | i(u(w)>>(uint(x)%32)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ak = A<<(uint(x)%32) | A&y<<(uint(z)%32) | (i(u(A)>>(uint(z)%32))&y | i(u(A)>>(uint(x)%32)))
	*I(p.Add(a, v(u(l2))+20)) = ak
	if l1 != 192 {
		goto h
	}
	C = -168
	al = q
	am = N
	an = K
	ao = L
	h = ak
	S = 9479440
i:
	g = l2 + C
	T = 1020
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(h)>>14)&T)), 9475347, 1))))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(h)>>6)&T)), 9476370, 1))))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(h&255<<2)), 9477393, 1))))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(h)>>22)&T)), 9478416, 1))))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	U = aI<<24 ^ al ^ aJ<<16 ^ aK<<8 ^ aL ^ aM
	*I(p.Add(a, base.MemoryEA(m, v(u(g+192)), 0, 4))) = U
	V = an ^ U
	*I(p.Add(a, base.MemoryEA(m, v(u(g+196)), 0, 4))) = V
	W = ao ^ V
	*I(p.Add(a, base.MemoryEA(m, v(u(g+200)), 0, 4))) = W
	X = am ^ W
	*I(p.Add(a, base.MemoryEA(m, v(u(g+204)), 0, 4))) = X
	if C == 0 {
		goto g
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(g+184)), 0, 4)))
	ap = aN ^ X
	*I(p.Add(a, base.MemoryEA(m, v(u(g+208)), 0, 4))) = ap
	aq = ap ^ h
	*I(p.Add(a, base.MemoryEA(m, v(u(g+212)), 0, 4))) = aq
	C = C + 24
	al = U
	am = X
	an = V
	ao = W
	h = aq
	S = S + 4
	goto i
h:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	E = 24
	F = 65280
	G = 8
	*I(p.Add(a, v(u(l2))+24)) = D<<(uint(E)%32) | D&F<<(uint(G)%32) | (i(u(D)>>(uint(G)%32))&F | i(u(D)>>(uint(E)%32)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	ar = H<<(uint(E)%32) | H&F<<(uint(G)%32) | (i(u(H)>>(uint(G)%32))&F | i(u(H)>>(uint(E)%32)))
	*I(p.Add(a, v(u(l2))+28)) = ar
	as = 0
	if l1 != 256 {
		n = as
		goto a
	}
	J = -192
	at = q
	au = N
	av = K
	aw = L
	j = ar
	Y = 9479440
j:
	b = l2 + J
	Z = 1020
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(j)>>14)&Z)), 9475347, 1))))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(j)>>6)&Z)), 9476370, 1))))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(j&255<<2)), 9477393, 1))))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(j)>>22)&Z)), 9478416, 1))))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aa = aO<<24 ^ at ^ aP<<16 ^ aQ<<8 ^ aR ^ aS
	*I(p.Add(a, base.MemoryEA(m, v(u(b+224)), 0, 4))) = aa
	ab = av ^ aa
	*I(p.Add(a, base.MemoryEA(m, v(u(b+228)), 0, 4))) = ab
	ac = aw ^ ab
	*I(p.Add(a, base.MemoryEA(m, v(u(b+232)), 0, 4))) = ac
	k = au ^ ac
	*I(p.Add(a, base.MemoryEA(m, v(u(b+236)), 0, 4))) = k
	if J == 0 {
		n = as
		goto a
	}
	ad = 1020
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(k)>>22)&ad)), 9475347, 1))))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(b+208)), 0, 4)))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(k)>>14)&ad)), 9476370, 1))))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(k)>>6)&ad)), 9477393, 1))))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(k&255<<2)), 9478416, 1))))
	ax = aT<<24 ^ aU ^ aV<<16 ^ aW<<8 ^ aX
	*I(p.Add(a, base.MemoryEA(m, v(u(b+240)), 0, 4))) = ax
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(b+212)), 0, 4)))
	ay = aY ^ ax
	*I(p.Add(a, base.MemoryEA(m, v(u(b+244)), 0, 4))) = ay
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(b+216)), 0, 4)))
	az = aZ ^ ay
	*I(p.Add(a, base.MemoryEA(m, v(u(b+248)), 0, 4))) = az
	aA = az ^ j
	*I(p.Add(a, base.MemoryEA(m, v(u(b+252)), 0, 4))) = aA
	J = J + 32
	at = aa
	au = k
	av = ab
	aw = ac
	j = aA
	Y = Y + 4
	goto j
}
func Fn3919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var as, b, at, h, au, k, av, T, G, aw, ax, ay, r, s, B, U i
	var V, W, X, l, az, Y, n, c, d, aA, Z, H, aB, aC, aD, t i
	var C, aa, ab, g, aE, aF, aG, aH, aI, aJ, aK, aL, w, x, aM, ac i
	var e, aN, ad, aO, aP, aQ, aR, o, aS, K, ae, af, q, L, aT, aU i
	var aV, D, aW, aX, aY, aZ, a0, a1, a2, a3, ag, a4, ah, ai, a5, a6 i
	var a7, a8, aj, f, a9, ba, E, bb, y, bc, bd, be, bf, bg, bh, ak i
	var bi, bj, bk, bl, al, N, bm, am, bn, bo, bp, bq, br, bs, bt, bu i
	var z, bv, F, bw, bx, an, O, by, ao, bz, P, bA, bB, bC, ap, bD i
	var Q, bE, bF, bG, bH, aq, bI, A, bJ, bK, R, bL, S i
	var ar j
	_, _, _, _, _, _ = a1, a7, a9, bg, br, bx
	as = m.G0
	b = as - 48
	m.G0 = b
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = Fn1530(m, l1, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if h == 0 {
		goto s
	}
	k = 0
t:
	if h != 0 {
		goto u
	}
	T = -1
v:
	if T <= k {
		S = 1
		goto f
	}
	G = 0
	if h == G {
		r = G
		goto g
	}
	if k < 0 {
		r = G
		goto g
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if aw <= k {
		r = 0
		goto g
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+k<<2)), 0, 4)))
	r = ay
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	U = *I(p.Add(a, v(u(r))+4))
	V = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = V
	*I(p.Add(a, v(u(b))+40)) = V
	W = Fn9469(m, U, 46)
	a = m.M
	if W != 0 {
		goto w
	}
	X = U
x:
	l = Fn1530(m, l1, B)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if l == 0 {
		goto y
	}
	Y = 0
	n = Y
	c = X
	d = Y
z:
	if l != 0 {
		goto A
	}
	Z = -1
B:
	if Z <= n {
		goto C
	}
	H = 0
	if l == H {
		t = H
		goto h
	}
	if n < 0 {
		t = H
		goto h
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if aB <= n {
		t = 0
		goto h
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC+n<<2)), 0, 4)))
	t = aD
h:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	aa = *I(p.Add(a, v(u(t))+4))
	ab = Fn9469(m, aa, 46)
	a = m.M
	if ab != 0 {
		goto D
	}
	g = aa
E:
	aE = Fn9471(m, g, 11974)
	a = m.M
	if aE != 0 {
		goto F
	}
	w = C
	x = d
c:
	n = n + 1
	c = w
	d = x
	goto z
f:
	m.G0 = b + 48
	return S
s:
	Fn2571(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn2573(m, 528539, 412, 85824)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	R = 0
	Fn2574(m, 15, 105, R, R)
	a = m.M
	bL = m.ExcPending
	if bL == 0 {
		S = R
		goto f
	}
a:
	return 0
G:
	S = 0
	goto f
u:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	T = av
	goto v
w:
	X = W + 1
	goto x
d:
	goto G
b:
	if -1 < A {
		k = k + 1
		goto t
	}
	goto d
m:
	aq = 0
	Fn2574(m, 15, 786691, aq, aq)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	A = -1
	goto b
y:
	Fn2571(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn2573(m, 528539, 328, 488285)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = B
	Fn2574(m, 15, 105, 444667, b)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto d
C:
	aM = *I(p.Add(a, v(u(b))+40))
	if aM == 0 {
		goto H
	}
	ac = *I(p.Add(a, v(u(b))+44))
	e = Fn3499(m, s, 16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ad = 0
	*I(p.Add(a, v(u(b))+16)) = ad
	if e == ad {
		goto I
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aP = Fn9564(m, aO)
	a = m.M
	if aP == 0 {
		goto J
	}
I:
	Fn2571(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn2573(m, 528539, 211, 374190)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto m
A:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Z = aA
	goto B
F:
	aF = Fn9471(m, g, 488200)
	a = m.M
	if aF != 0 {
		goto K
	}
	aG = Fn3921(m, g, C, b+44)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		w = c
		x = d
		goto c
	}
	goto d
D:
	g = ab + 1
	goto E
K:
	aI = Fn9471(m, g, 407169)
	a = m.M
	if aI == 0 {
		w = c
		x = C
		goto c
	}
	aJ = Fn9471(m, g, 374204)
	a = m.M
	if aJ != 0 {
		w = c
		x = d
		goto c
	}
	aK = Fn3921(m, g, C, b+40)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto d
	}
	w = c
	x = d
	goto c
H:
	an = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = an
	ar = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = ar
	*J(p.Add(a, v(u(b))+16)) = ar
	if c == an {
		goto L
	}
	O = Fn3747(m, c, 528539, 369)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+16)) = O
	if O == 0 {
		goto M
	}
	if d != 0 {
		goto i
	}
M:
	if O != 0 {
		goto j
	}
n:
	Q = 0
o:
	Fn3924(m, b+16)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	A = Q
	goto b
J:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if o == 0 {
		goto p
	}
	if o != 0 {
		goto N
	}
	K = -1
O:
	ae = 0
	if ae < K {
		goto P
	}
	af = ae
Q:
	q = 0
R:
	if af == q {
		goto p
	}
	L = 0
	if o == L {
		D = L
		goto k
	}
	if q < 0 {
		D = L
		goto k
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if aT <= q {
		D = 0
		goto k
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU+q<<2)), 0, 4)))
	D = aV
k:
	aW = Fn3957(m, D)
	a = m.M
	aX = Fn9471(m, aW, c)
	a = m.M
	if aX != 0 {
		q = q + 1
		goto R
	}
	F = 0
l:
	bw = *I(p.Add(a, u(e)))
	bx = Fn9562(m, bw)
	a = m.M
	A = F
	goto b
p:
	aY = Fn3933(m, s)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto S
	}
	a0 = *I(p.Add(a, u(e)))
	a1 = Fn9562(m, a0)
	a = m.M
	Fn2571(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn2573(m, 528539, 224, 374190)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto m
N:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	K = aS
	goto O
P:
	af = K
	goto Q
S:
	ag = Fn3936(m, s, c, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if ag != 0 {
		f = ag
		goto q
	}
	ah = 0
	ai = Fn3939(m, s, c, ah, ah, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if ai != 0 {
		f = ai
		goto q
	}
	a6 = *I(p.Add(a, u(e)))
	a7 = Fn9562(m, a6)
	a = m.M
	if ac == 0 {
		goto T
	}
	Fn2549(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
T:
	if ac != 0 {
		goto U
	}
	aj = -1
V:
	A = aj
	goto b
q:
	if d == 0 {
		goto W
	}
	a9 = Fn3943(m, f, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
W:
	E = Fn3922(m, f, 0, B, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if E != 1 {
		goto X
	}
	y = 0
	bc = Fn3951(m, f, 1, y)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		z = y
		goto e
	}
	be = Fn3945(m, f, b+16, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto Y
	}
	bg = Fn3929(m, f, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	z = y
e:
	Fn3930(m, f)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	F = z
	goto l
U:
	aj = 0
	goto V
X:
	if 0 < E {
		F = E
		goto l
	}
	z = E
	goto e
Y:
	ak = *I(p.Add(a, v(u(b))+16))
	if ak == f {
		goto r
	}
	bi = Fn3951(m, ak, 1, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 0 {
		goto r
	}
	bk = *I(p.Add(a, v(u(b))+16))
	Fn3930(m, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	z = y
	goto e
r:
	al = *I(p.Add(a, v(u(e))+4))
	if al != 0 {
		am = al
		goto Z
	}
	N = Fn4780(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+4)) = N
	if N == 0 {
		goto aa
	}
	am = N
Z:
	bn = *I(p.Add(a, v(u(b))+16))
	bo = Fn4792(m, am, bn)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		F = 1
		goto l
	}
aa:
	bq = *I(p.Add(a, v(u(b))+16))
	br = Fn3929(m, bq, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *I(p.Add(a, v(u(b))+16))
	Fn3930(m, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	z = y
	goto e
j:
	P = Fn3922(m, 0, b+16, B, l1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if P < 1 {
		Q = P
		goto o
	}
	bB = *I(p.Add(a, v(u(b))+20))
	bC = *I(p.Add(a, v(u(b))+28))
	if bB|bC == 0 {
		Q = P
		goto o
	}
	ap = Fn3935(m, s, b+16)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if ap != 0 {
		A = ap
		goto b
	}
	goto n
i:
	ao = Fn3747(m, d, 528539, 374)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+20)) = ao
	if ao == 0 {
		goto n
	}
	goto j
L:
	if d == 0 {
		goto j
	}
	goto i
	goto i
}
func Fn9668(m *base.Module) int32 {
	a := m.M
	var as, at, b, au, ab, c, av, aw, l, ac, ax, n, ad, ay, o, q i
	var az, r, ae, f, af, s, ag, t, aA, w, x, aB, y, z, aC, aD i
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, d, aN, aO, A, ah, aP, C i
	var ai, aQ, D, E, aR, F, aj, g, ak, G, al, H, aS, K, L, aT i
	var N, O, aU, aV, aW, aX, aY, am, aZ, e, a0, a1, P, an, a2, Q i
	var ao, a3, R, S, a4, T, ap, h, aq, U, ar, V, a5, W, X, a6 i
	var Y, Z, a7, a8, a9, ba, bb, bc, bd, be, bf, aa i
	var bg, bh, bi j
	_, _, _, _, _, _, _, _, _ = aC, aF, aH, aU, aX, a7, ba, bc, be
	as = 0
	at = m.G0
	b = at - 576
	m.G0 = b
	au = i(*B(p.Add(a, base.MemoryEA(m, 0, 17638384, 1))))
	if au != 0 {
		ab = as
		goto f
	}
	*I(p.Add(a, k[0])) = 4210
	*I(p.Add(a, k[1])) = 4211
	*I(p.Add(a, k[2])) = 4212
	ab = 1
f:
	if ab != 0 {
		goto g
	}
	c = Fn9626(m, b+64)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = 0
	ac = Fn64572(m, aw, 65536, l, l)
	a = m.M
	if ac == l {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = 2
h:
	ax = *I(p.Add(a, u(c)))
	n = 0
	ad = Fn64572(m, ax, 2, n, n)
	a = m.M
	if ad == n {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = 13245
i:
	ay = *I(p.Add(a, u(c)))
	o = 0
	q = Fn64572(m, ay, 512, o, o)
	a = m.M
	if q == o {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = 6
	*I(p.Add(a, u(q))) = 224781
j:
	az = *I(p.Add(a, u(c)))
	r = 0
	ae = Fn64572(m, az, 128, r, r)
	a = m.M
	if ae == r {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = 7151
k:
	f = 26
l:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[3]))), 0, 1))))
	if af == 47 {
		goto b
	}
	if af == 92 {
		goto b
	}
	s = -1
	ag = f + s
	if ag != s {
		f = ag
		goto l
	}
	t = s
m:
	aA = *I(p.Add(a, u(c)))
	w = 0
	x = Fn64572(m, aA, 64, w, w)
	a = m.M
	if x == w {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = 25 - t
	*I(p.Add(a, u(x))) = t + 517038
n:
	aB = *I(p.Add(a, u(c)))
	y = 0
	z = Fn64572(m, aB, 256, y, y)
	a = m.M
	if z == y {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 8
	*I(p.Add(a, u(z))) = 304652
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = 126521
	aC = Fn9627(m, c, 13245, b+32)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto p
	}
	aH = Fn9629(m, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
g:
	Fn65202(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.MemoryFill(m, b+64, i(0), i(512))
	aK = *I(p.Add(a, base.MemoryEA(m, 0, 17707716, 4)))
	aL = Fn52387(m, aK, b+64)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto q
	}
	d = Fn9626(m, b+48)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	A = 0
	ah = Fn64572(m, aO, 65536, A, A)
	a = m.M
	if ah == A {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = 1
r:
	aP = *I(p.Add(a, u(d)))
	C = 0
	ai = Fn64572(m, aP, 2, C, C)
	a = m.M
	if ai == C {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = 11272
s:
	aQ = *I(p.Add(a, u(d)))
	D = 0
	E = Fn64572(m, aQ, 512, D, D)
	a = m.M
	if E == D {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = 6
	*I(p.Add(a, u(E))) = 224781
t:
	aR = *I(p.Add(a, u(d)))
	F = 0
	aj = Fn64572(m, aR, 128, F, F)
	a = m.M
	if aj == F {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = 7155
u:
	g = 26
v:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[3]))), 0, 1))))
	if ak == 47 {
		goto c
	}
	if ak == 92 {
		goto c
	}
	G = -1
	al = g + G
	if al != G {
		g = al
		goto v
	}
	H = G
w:
	aS = *I(p.Add(a, u(d)))
	K = 0
	L = Fn64572(m, aS, 64, K, K)
	a = m.M
	if L == K {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = 25 - H
	*I(p.Add(a, u(L))) = H + 517038
x:
	aT = *I(p.Add(a, u(d)))
	N = 0
	O = Fn64572(m, aT, 256, N, N)
	a = m.M
	if O == N {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = 8
	*I(p.Add(a, u(O))) = 304652
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = b + 64
	aU = Fn9627(m, d, 11272, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto z
	}
	be = Fn9629(m, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aa = 1
d:
	m.G0 = b + 576
	return aa
a:
	return 0
b:
	t = f
	goto m
p:
	aE = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aF = Fn9629(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto a
q:
	am = 0
	aZ = *I(p.Add(a, k[4]))
	if aZ == am {
		aa = am
		goto d
	}
	e = Fn9626(m, b+48)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	P = 0
	an = Fn64572(m, a1, 65536, P, P)
	a = m.M
	if an == P {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = 2
A:
	a2 = *I(p.Add(a, u(e)))
	Q = 0
	ao = Fn64572(m, a2, 2, Q, Q)
	a = m.M
	if ao == Q {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = 11070
B:
	a3 = *I(p.Add(a, u(e)))
	R = 0
	S = Fn64572(m, a3, 512, R, R)
	a = m.M
	if S == R {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4))) = 6
	*I(p.Add(a, u(S))) = 224781
C:
	a4 = *I(p.Add(a, u(e)))
	T = 0
	ap = Fn64572(m, a4, 128, T, T)
	a = m.M
	if ap == T {
		goto D
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = 7160
D:
	h = 26
E:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[3]))), 0, 1))))
	if aq == 47 {
		goto e
	}
	if aq == 92 {
		goto e
	}
	U = -1
	ar = h + U
	if ar != U {
		h = ar
		goto E
	}
	V = U
F:
	a5 = *I(p.Add(a, u(e)))
	W = 0
	X = Fn64572(m, a5, 64, W, W)
	a = m.M
	if X == W {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4))) = 25 - V
	*I(p.Add(a, u(X))) = V + 517038
G:
	a6 = *I(p.Add(a, u(e)))
	Y = 0
	Z = Fn64572(m, a6, 256, Y, Y)
	a = m.M
	if Z == Y {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = 8
	*I(p.Add(a, u(Z))) = 304652
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 428608
	a7 = Fn9627(m, e, 11070, b+16)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto I
	}
	bc = Fn9629(m, e)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aa = 0
	goto d
c:
	H = g
	goto w
z:
	aW = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aX = Fn9629(m, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto a
e:
	V = h
	goto F
I:
	a9 = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ba = Fn9629(m, e)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto a
}
func Fn11638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aT, c, aU, aV, P, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 i
	var a7, a8, Q, a9, ba, t, w, l, R, x, bb, S, bc, T, V, bd i
	var be, bf, bg, bh, bi, bj, bk, bl, bm, W, bn, bo, bp, X, bq, br i
	var bs, bt, bu, bv, bw, Y, bx, Z, by, aa, ab, bz, ac, bA, bB, bC i
	var bD, ad, bE, bF, bG, ae, d, bH, e, bI, af, ag, ah, ai, bJ, bK i
	var bL, bM, bN, bO, bP, aj, y, bQ, ak, bR, bS, z, A, n, al, C i
	var bT, am, bU, an, ao, ap, bV, bW, bX, aq, bY, f, bZ, ar, as, at i
	var au, b0, b1, b2, b3, b4, b5, b6, av, D, b7, b8, aw, b9, ca, E i
	var F, o, ax, G, cb, ay, cc, az, aA, aB, cd, aC, g i
	var aD, ce, cf, cg, aE, h, ch, aF, q, aG, aH, H, K, aI, aJ, r j
	var aK, aL, aM, aN, L, aO, N, O, aP, aQ, s, aR, aS j
	_, _, _, _ = bM, bN, b3, b4
	aT = m.G0
	c = aT - 224
	m.G0 = c
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if aU == 11 {
		goto k
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 232, 4)))
	aY = m.T0[aX].(func(*base.Module, i, i, i) i)(m, P, l1, 32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto d
	}
	a0 = *I(p.Add(a, v(u(l0))+116))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	a3 = Fn11591(m, a1, a2, l0+196, c+176)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		goto l
	}
	a5 = *I(p.Add(a, v(u(l0))+116))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 4, 4)))
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 106, 1))))
	if a7 != 0 {
		goto d
	}
	a8 = m.G1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(a8+384)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 1756, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 52, 4)))
	t = 1441
	w = 0
	l = -40
m:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[5]))), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[6]))), 0, 4)))
	if t < x {
		goto f
	}
	if R+x <= t {
		goto f
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 4, 4)))
	S = 2
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb+(t-x)<<(uint(S)%32)+w<<(uint(S)%32))), 0, 4)))
	V = bc
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 312099
	Fn25222(m, Q, 1, 1441, V, c+64)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
d:
	aC = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aC)
	g = aC
b:
	m.G0 = c + 224
	return g
k:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 236, 4)))
	bs = m.T0[br].(func(*base.Module, i, i) i)(m, X, l1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		goto d
	}
	bu = *I(p.Add(a, v(u(l0))+116))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 4, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	Y = Fn11591(m, bv, bw, l0+196, c+176)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+106)) = b(Y)
	if Y == 0 {
		goto o
	}
	g = 1
	goto b
a:
	return 0
l:
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 1))))
	if be != 1 {
		goto p
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 1))))
	bg = bf ^ 1
	*B(p.Add(a, v(u(c))+216)) = b(bg)
p:
	bh = i(*B(p.Add(a, v(u(l0))+98)))
	switch bh + -10 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
c:
	bk = m.G1
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk+384)), 0, 4)))
	bm = *I(p.Add(a, v(u(l0))+188))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = 0
	base.MemoryCopy(m, c+72, c+176, i(48))
	W = Fn65708(m, l1, bm, c+72, c+136)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn27277(m, bl, c+136)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+106)) = b(W)
	g = W
	goto b
s:
	V = 433701
	goto n
f:
	T = l + 4
	if T != 0 {
		w = R + w
		l = T
		goto m
	}
	goto s
r:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if bj != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l1))+32)) = 1
	goto c
q:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if bi != 1 {
		goto c
	}
	aD = 0
	*J(p.Add(a, v(u(l1))+12)) = aD
	*I(p.Add(a, v(u(l1))+32)) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+20)), 0, 8))) = aD
	goto c
o:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 1))))
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 1))))
	if by != 1 {
		ac = Z
		goto t
	}
	aa = 1
	ab = Z ^ aa
	bz = ab & aa
	*B(p.Add(a, v(u(c))+216)) = b(bz)
	ac = ab
t:
	ce = *J(p.Add(a, v(u(c))+192))
	bA = *I(p.Add(a, v(u(c))+184))
	bB = *I(p.Add(a, v(u(c))+188))
	cf = *J(p.Add(a, v(u(c))+200))
	cg = *J(p.Add(a, v(u(c))+208))
	aE = ((ce+base.I64_extend_i32_u((bA*24+bB)*60))*60+cf)*1000000 + cg
	if ac&1 != 0 {
		goto u
	}
	h = aE
v:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ad = 60
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	ch = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))))
	aF = base.I64_extend_i32_u(((bC*24+bD)*ad+bE)*ad+bF)*1000000 + ch
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 1))))
	if bG != 0 {
		goto w
	}
	q = aF
x:
	if q < 1 {
		goto y
	}
	if 0 < h {
		goto z
	}
y:
	if -1 < q {
		goto e
	}
	if -1 < h {
		goto e
	}
z:
	aG = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = aG
	ae = c + 48
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = aG
	aH = base.I64_div_s(h, j(1000000))
	*J(p.Add(a, v(u(c))+120)) = aH
	*J(p.Add(a, v(u(c))+48)) = aH
	d = c + 136
	bH = m.G0
	e = bH - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 0
	base.MemoryFill(m, d, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = 2
	H = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 8)))
	K = *J(p.Add(a, u(ae)))
	if K < 0 {
		goto A
	}
	if -1 < H {
		aJ = H
		r = K
		goto B
	}
A:
	bI = 1
	*B(p.Add(a, v(u(d))+28)) = b(bI)
	aI = 0
	aJ = aI - H
	r = aI - K
B:
	if r < 3020400 {
		goto C
	}
	*I(p.Add(a, v(u(d))+20)) = 59
	*J(p.Add(a, v(u(d))+12)) = 253403071302
	y = 1
D:
	m.G0 = e + 16
	*B(p.Add(a, v(u(l0))+106)) = b(y)
	if y == 0 {
		goto e
	}
	bQ = m.G1
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(bQ+384)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 1756, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 52, 4)))
	z = 1441
	A = 0
	n = -40
E:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[5]))), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[6]))), 0, 4)))
	if z < C {
		goto g
	}
	if al+C <= z {
		goto g
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 4, 4)))
	am = 2
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT+(z-C)<<(uint(am)%32)+A<<(uint(am)%32))), 0, 4)))
	ao = bU
F:
	*I(p.Add(a, u(c))) = 397532
	ap = 1
	Fn25222(m, ak, ap, 1441, ao, c)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	g = ap
	goto b
u:
	h = 0 - aE
	goto v
e:
	bW = *I(p.Add(a, v(u(c))+176))
	bX = *I(p.Add(a, v(u(c))+180))
	if bW|bX != 0 {
		goto G
	}
	aM = h + q
	aN = 1000000
	L = base.I64_div_s(aM, aN)
	aO = (aM - L*aN) * 1000
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = aO
	aq = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = aO
	*J(p.Add(a, v(u(c))+136)) = L
	*J(p.Add(a, v(u(c))+32)) = L
	bY = m.G0
	f = bY - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = 0
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	N = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 8)))
	O = *J(p.Add(a, u(aq)))
	if O < 0 {
		goto H
	}
	if -1 < N {
		aQ = N
		s = O
		goto I
	}
H:
	bZ = 1
	*B(p.Add(a, v(u(l1))+28)) = b(bZ)
	aP = 0
	aQ = aP - N
	s = aP - O
I:
	if s < 3020400 {
		goto J
	}
	*I(p.Add(a, v(u(l1))+20)) = 59
	*J(p.Add(a, v(u(l1))+12)) = 253403071302
	D = 1
K:
	m.G0 = f + 16
	*B(p.Add(a, v(u(l0))+106)) = b(D)
	if D != 0 {
		goto h
	}
	g = 0
	goto b
w:
	q = 0 - aF
	goto x
C:
	aK = 3600
	aL = base.I64_div_s(r, aK)
	*U(p.Add(a, v(u(d))+12)) = u(aL)
	af = base.I32_wrap_i64(r - aL*aK)
	ag = 60
	ah = base.I32_div_u_s(af, ag)
	*I(p.Add(a, v(u(d))+16)) = ah
	*I(p.Add(a, v(u(d))+20)) = af - ah*ag
	ai = base.I32_wrap_i64(aJ)
	bJ = m.G1
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ+384)), 0, 4)))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(bK)), 1436, 1))))
	if bL&1 == 0 {
		goto L
	}
	bM = Fn65695(m, d, ai, e+12)
	a = m.M
M:
	bO = Fn65671(m, d)
	a = m.M
	if bO != 0 {
		goto N
	}
	bP = *I(p.Add(a, v(u(e))+12))
	aj = bP
O:
	y = base.B2i32(aj != 0)
	goto D
L:
	bN = Fn65693(m, d, ai, e+12)
	a = m.M
	goto M
N:
	*J(p.Add(a, v(u(d))+16)) = 253403070523
	*J(p.Add(a, v(u(d))+8)) = 3599182594048
	*I(p.Add(a, v(u(d))+24)) = 0
	aj = 1
	goto O
P:
	ao = 433701
	goto F
g:
	an = n + 4
	if an != 0 {
		A = al + A
		n = an
		goto E
	}
	goto P
h:
	b8 = m.G1
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(b8+384)), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 1756, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 52, 4)))
	E = 1441
	F = 0
	o = -40
Q:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[5]))), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[6]))), 0, 4)))
	if E < G {
		goto i
	}
	if ax+G <= E {
		goto i
	}
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 4, 4)))
	ay = 2
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb+(E-G)<<(uint(ay)%32)+F<<(uint(ay)%32))), 0, 4)))
	aA = cc
R:
	*I(p.Add(a, v(u(c))+16)) = 397532
	aB = 1
	Fn25222(m, aw, aB, 1441, aA, c+16)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	g = aB
	goto b
G:
	b7 = 1
	*B(p.Add(a, v(u(l0))+106)) = b(b7)
	goto h
J:
	aR = 3600
	aS = base.I64_div_s(s, aR)
	*U(p.Add(a, v(u(l1))+12)) = u(aS)
	ar = base.I32_wrap_i64(s - aS*aR)
	as = 60
	at = base.I32_div_u_s(ar, as)
	*I(p.Add(a, v(u(l1))+16)) = at
	*I(p.Add(a, v(u(l1))+20)) = ar - at*as
	au = base.I32_wrap_i64(aQ)
	b0 = m.G1
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0+384)), 0, 4)))
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b1)), 1436, 1))))
	if b2&1 == 0 {
		goto S
	}
	b3 = Fn65695(m, l1, au, f+12)
	a = m.M
T:
	b5 = Fn65671(m, l1)
	a = m.M
	if b5 != 0 {
		goto U
	}
	b6 = *I(p.Add(a, v(u(f))+12))
	av = b6
V:
	D = base.B2i32(av != 0)
	goto K
S:
	b4 = Fn65693(m, l1, au, f+12)
	a = m.M
	goto T
U:
	*J(p.Add(a, v(u(l1))+16)) = 253403070523
	*J(p.Add(a, v(u(l1))+8)) = 3599182594048
	*I(p.Add(a, v(u(l1))+24)) = 0
	av = 1
	goto V
j:
	aA = 433701
	goto R
i:
	az = o + 4
	if az != 0 {
		F = ax + F
		o = az
		goto Q
	}
	goto j
	goto j
}
func Fn13388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a5, c, a6, a7, A, a8, a9, ba, U, bb, V, ai, C, aj, bc, bd i
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, ak, bp, al, bq, br i
	var bs, bt, bu, bv, am, W, D, an, bw, bx, X, by, bz, ao, bA, bB i
	var Y, bC, bD, bE, ap, bF, bG, bH, bI, bJ, aq, bK, Z, ar, bL, bM i
	var bN, bO, bP, bQ, as, bR, bS, bT, bU, f, g, bV, E, bW, F, bX i
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, at, au, G, b7, b8, av, b9 i
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, aw, ck, cl, ax, cm, r i
	var ay, cn, co, H, cp, cq, cr, cs, s, ct, az, aA, cu, K, L, cv i
	var cw, cx, aB, aC, aD, t, w, aE, aF, aa, cy, l, cz, N, h, ab i
	var ac, cA, n, cB, O, ad, k, ae, o, aG, cC, af, q, aH, cD, P i
	var ag, cE, aI, aJ, x, aK, y, aL, Q, R, S, z, cF, aM, aN, cG i
	var ah, aO, cH, aP, aQ, aR, cI, cJ, cK, cL, cM, cN, cO, aS, T, cP i
	var aT, cQ, cR, aU, cS, e i
	var aV, aW, aX, aY, aZ, a0, a1, cT, a2 j
	var a3, a4 d
	_, _, _ = bL, bN, bT
	a5 = m.G0
	c = a5 - 1664
	m.G0 = c
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 84, 4)))
	A = m.T0[a7].(func(*base.Module, i) i)(m, l1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 84, 4)))
	U = m.T0[ba].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if A != U {
		goto o
	}
	aj = A
p:
	bc = *I(p.Add(a, u(l1)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 168, 4)))
	be = m.T0[bd].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 11 {
		goto i
	}
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 98, 1))))
	if bg != 11 {
		goto i
	}
	bh = *I(p.Add(a, u(l1)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 56, 4)))
	aV = m.T0[bi].(func(*base.Module, i) j)(m, l1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *I(p.Add(a, u(l2)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 140, 4)))
	aW = m.T0[bl].(func(*base.Module, i) j)(m, l2)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	e = base.B2i32(aW < aV) - base.B2i32(aV < aW)
b:
	m.G0 = c + 1664
	return e
a:
	return 0
o:
	V = 3
	if A == V {
		C = V
		goto e
	}
	if U == 3 {
		C = V
		goto e
	}
	switch A + -2 {
	case 0, 2:
		goto q
	default:
		C = 1
	}
e:
	aj = C
	goto p
q:
	if (U+-2)&-3 != 0 {
		goto r
	}
	ai = 4
s:
	C = ai
	goto e
r:
	ai = 1
	goto s
i:
	bn = *I(p.Add(a, u(l1)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 168, 4)))
	ak = m.T0[bo].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if 12 < u(ak) {
		goto d
	}
	if i(1)<<(uint(ak)%32)&5248 == 0 {
		goto d
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 98, 1))))
	if 19 < u(al) {
		goto d
	}
	if i(1)<<(uint(al)%32)&949376 == 0 {
		goto d
	}
	bq = *I(p.Add(a, u(l1)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 60, 4)))
	aX = m.T0[br].(func(*base.Module, i) j)(m, l1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *I(p.Add(a, u(l2)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 136, 4)))
	aY = m.T0[bu].(func(*base.Module, i) j)(m, l2)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	e = base.B2i32(aY < aX) - base.B2i32(aX < aY)
	goto b
d:
	am = 0
	switch aj {
	case 0:
		goto t
	default:
	case 2:
		e = am
		goto b
	case 4:
		goto u
	}
	cI = *I(p.Add(a, u(l2)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 128, 4)))
	a3 = m.T0[cJ].(func(*base.Module, i) d)(m, l2)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
	if cL != 0 {
		e = am
		goto b
	}
	cM = *I(p.Add(a, u(l1)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 48, 4)))
	a4 = m.T0[cN].(func(*base.Module, i) d)(m, l1)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if base.F64_lt(a4, a3) != 0 {
		goto v
	}
	aS = base.F64_gt(a4, a3)
w:
	e = aS
	goto b
f:
	cP = i(*B(p.Add(a, v(u(c))+104)))
	if cP != 1 {
		goto x
	}
	aT = 0
	*I(p.Add(a, v(u(c))+100)) = aT
	*B(p.Add(a, v(u(c))+104)) = b(aT)
	cQ = *I(p.Add(a, v(u(c))+88))
	Fn9058(m, cQ)
	a = m.M
x:
	cR = i(*B(p.Add(a, v(u(c))+124)))
	if cR != 1 {
		e = T
		goto b
	}
	aU = 0
	*I(p.Add(a, v(u(c))+120)) = aU
	*B(p.Add(a, v(u(c))+124)) = b(aU)
	cS = *I(p.Add(a, v(u(c))+108))
	Fn9058(m, cS)
	a = m.M
	e = T
	goto b
u:
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 916, 4))) = r
	ay = 9
	*I(p.Add(a, v(u(c))+904)) = ay
	*B(p.Add(a, v(u(c))+908)) = b(r)
	a2 = 1
	*J(p.Add(a, v(u(c))+896)) = a2
	*I(p.Add(a, v(u(c))+912)) = c + 916
	*I(p.Add(a, v(u(c))+148)) = r
	*I(p.Add(a, v(u(c))+144)) = c + 148
	*I(p.Add(a, v(u(c))+136)) = ay
	*B(p.Add(a, v(u(c))+140)) = b(r)
	*J(p.Add(a, v(u(c))+128)) = a2
	cn = *I(p.Add(a, u(l2)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 152, 4)))
	H = m.T0[co].(func(*base.Module, i, i) i)(m, l2, c+896)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
	if cq != 0 {
		e = r
		goto b
	}
	cr = *I(p.Add(a, u(l1)))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 72, 4)))
	s = m.T0[cs].(func(*base.Module, i, i) i)(m, l1, c+128)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 1))))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if az != aA {
		goto y
	}
	cu = *I(p.Add(a, v(u(H))+4))
	K = 8
	L = 9
	cv = base.I32_div_s(cu+K, L)
	cw = *I(p.Add(a, v(u(s))+4))
	cx = base.I32_div_s(cw+K, L)
	aB = *I(p.Add(a, u(H)))
	aC = base.I32_div_s(aB+K, L)
	aD = 2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	aE = *I(p.Add(a, u(s)))
	aF = base.I32_div_s(aE+K, L)
	aa = w + aF<<(uint(aD)%32)
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if cy != 0 {
		h = w
		ab = aF
		goto z
	}
	if aE < 1 {
		N = w
		goto j
	}
	l = w + 4
A:
	if u(aa) <= u(l) {
		N = l
		goto j
	}
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if cz == 0 {
		l = l + 4
		goto A
	}
	N = l
j:
	h = N
	ab = (aa - N) >> 2
z:
	ac = t + aC<<(uint(aD)%32)
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if cA != 0 {
		ad = aC
		k = t
		goto B
	}
	if aB < 1 {
		O = t
		goto k
	}
	n = t + 4
C:
	if u(ac) <= u(n) {
		O = n
		goto k
	}
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if cB == 0 {
		n = n + 4
		goto C
	}
	O = n
k:
	ad = (ac - O) >> 2
	k = O
B:
	if ad <= ab {
		goto D
	}
	ah = 1
l:
	aO = ah
E:
	cH = i(*B(p.Add(a, v(u(s))+12)))
	if cH == aO {
		goto F
	}
	aP = -1
G:
	aQ = aP
H:
	e = aQ
	goto b
t:
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 1))) = b(W)
	D = 766
	*I(p.Add(a, v(u(c))+120)) = D
	an = 15060140
	*I(p.Add(a, v(u(c))+116)) = an
	*I(p.Add(a, v(u(c))+112)) = D
	*I(p.Add(a, v(u(c))+108)) = c + 896
	*B(p.Add(a, v(u(c))+104)) = b(W)
	*I(p.Add(a, v(u(c))+100)) = D
	*I(p.Add(a, v(u(c))+96)) = an
	*I(p.Add(a, v(u(c))+92)) = D
	*I(p.Add(a, v(u(c))+88)) = c + 128
	bw = *I(p.Add(a, u(l2)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 144, 4)))
	X = m.T0[bx].(func(*base.Module, i, i) i)(m, l2, c+108)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
	if bz != 0 {
		T = W
		goto f
	}
	ao = c + 88
	bA = *I(p.Add(a, u(l1)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 76, 4)))
	Y = m.T0[bB].(func(*base.Module, i, i, i) i)(m, l1, ao, ao)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto c
	}
	bD = *I(p.Add(a, u(l1)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 168, 4)))
	ap = m.T0[bE].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto c
	}
	if 12 < u(ap) {
		goto m
	}
	if i(1)<<(uint(ap)%32)&5248 == 0 {
		goto m
	}
	bG = *I(p.Add(a, u(l1)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 168, 4)))
	bI = m.T0[bH].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto c
	}
	aq = bI + -7
	if 5 < u(aq) {
		Z = -2
		goto I
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(aq<<2)), 9950808, 4)))
	Z = bK
I:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	bL = Fn9850(m, l0, Y, Z, ar, c+48)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto c
	}
	bN = Fn9850(m, l0, X, Z, ar, c+8)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto c
	}
	bP = *I(p.Add(a, v(u(c))+40))
	if bP != 3 {
		goto J
	}
	bQ = m.G1
	as = *I(p.Add(a, base.MemoryEA(m, v(u(bQ+384)), 0, 4)))
	bR = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(as)), 6328, 1))) = b(bR)
	bS = *I(p.Add(a, v(u(as))+1764))
	bT = Fn28349(m, bS, c+8)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto c
	}
J:
	f = c + 48
	g = c + 8
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	E = 100
	bW = *I(p.Add(a, u(f)))
	F = 10000
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	aZ = 1000000
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	bZ = *I(p.Add(a, v(u(f))+12))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	a0 = base.I64_extend_i32_u(bV*E+bW*F+bX)*aZ + base.I64_extend_i32_u(bY*E+bZ*F+b0)
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	b2 = *I(p.Add(a, u(g)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	b5 = *I(p.Add(a, v(u(g))+12))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	a1 = base.I64_extend_i32_u(b1*E+b2*F+b3)*aZ + base.I64_extend_i32_u(b4*E+b5*F+b6)
	if v(a0) < v(a1) {
		G = -1
		goto g
	}
	if v(a1) < v(a0) {
		G = 1
		goto g
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	if u(at) < u(au) {
		G = -1
		goto g
	}
	G = base.B2i32(u(au) < u(at))
g:
	T = G
	goto f
c:
	ci = i(m.ExcTag)
	cT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))))
	if cj != 1 {
		goto K
	}
	aw = 0
	*I(p.Add(a, v(u(c))+100)) = aw
	*B(p.Add(a, v(u(c))+104)) = b(aw)
	ck = *I(p.Add(a, v(u(c))+88))
	Fn9058(m, ck)
	a = m.M
K:
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 1))))
	if cl != 1 {
		goto L
	}
	ax = 0
	*I(p.Add(a, v(u(c))+120)) = ax
	*B(p.Add(a, v(u(c))+124)) = b(ax)
	cm = *I(p.Add(a, v(u(c))+108))
	Fn9058(m, cm)
	a = m.M
L:
	{
		m.ExcTag = u(ci)
		m.ExcVals[0] = v(cT)
		m.ExcPending = 1
	}
	goto a
m:
	b7 = *I(p.Add(a, u(l1)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 308, 4)))
	av = m.T0[b8].(func(*base.Module, i) i)(m, l1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto c
	}
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 112, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 12, 4)))
	cg = m.T0[cf].(func(*base.Module, i, i, i, i, i) i)(m, av, ca, cb, cc, cd)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto c
	}
	T = cg
	goto f
y:
	if u(aA) < u(az) {
		goto M
	}
	aR = 1
N:
	e = aR
	goto b
D:
	if ad != ab {
		goto n
	}
	ae = cx<<2 + -4
O:
	o = aa + ae
	aG = base.B2i32(u(o) < u(h))
	if u(o) < u(h) {
		goto P
	}
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if cC == 0 {
		ae = ae + -4
		goto O
	}
P:
	af = cv<<2 + -4
Q:
	q = ac + af
	aH = base.B2i32(u(q) < u(k))
	if u(q) < u(k) {
		goto R
	}
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if cD == 0 {
		af = af + -4
		goto Q
	}
R:
	if u(h) <= u(o) {
		goto S
	}
	Q = h
	R = k
	S = aG
	z = aH
h:
	if S != 0 {
		goto T
	}
	if z != 0 {
		goto n
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aM = Q
	aN = cF
U:
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	ah = base.B2i32(cG < aN)
	goto l
n:
	aO = 0
	goto E
T:
	if z != 0 {
		goto V
	}
	ah = 1
	goto l
S:
	if u(q) < u(k) {
		Q = h
		R = k
		S = aG
		z = aH
		goto h
	}
	P = h
	ag = k
W:
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if cE != aI {
		aM = P
		aN = aI
		goto U
	}
	aJ = 4
	x = ag + aJ
	aK = base.B2i32(u(q) < u(x))
	y = P + aJ
	aL = base.B2i32(u(o) < u(y))
	if u(o) < u(y) {
		Q = y
		R = x
		S = aL
		z = aK
		goto h
	}
	if u(x) <= u(q) {
		P = y
		ag = x
		goto W
	}
	Q = y
	R = x
	S = aL
	z = aK
	goto h
V:
	aQ = 0
	goto H
F:
	aP = 1
	goto G
M:
	aR = -1
	goto N
v:
	aS = -1
	goto w
}
func Fn13948(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, c, j, E, F, G, H, J, K, L, N, O, P, Q, R, S i
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 i
	var k, a5, a6, a7, a8, a9, ba, bb, bc, l, e, bd, be, bf, bg, bh i
	var bi, bj, bk, bl, bm, n, o, bn, f, q, bo, bp, r, s, t, bq i
	var g, w, br, bs, x, y, z, bt, h, A, bu, bv, C, d, bw, bx i
	D = m.G0
	c = D - 16
	m.G0 = c
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	switch j {
	case 0:
		goto f
	case 1, 13, 14, 15, 19, 20, 22, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 39, 40, 41, 43, 44, 45:
		l = j
		goto e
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
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 10:
		goto o
	case 11:
		goto p
	case 12:
		goto q
	case 16:
		goto r
	case 17:
		goto s
	case 18:
		goto t
	case 21:
		goto u
	case 23:
		goto v
	default:
	case 34:
		goto w
	case 38:
		goto x
	case 42:
		goto y
	}
c:
	m.G0 = c + 16
	return
e:
	e = 100
	switch l&255 + -13 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
		goto c
	case 12:
		goto C
	case 13:
		goto D
	case 14:
		goto E
	case 15:
		goto F
	case 16, 17, 18, 20, 22, 23, 25, 26, 27, 28, 30, 31, 32:
		goto G
	case 19:
		goto H
	case 29:
		d = e
		goto d
	}
b:
	bc = i(*B(p.Add(a, u(l0))))
	l = bc
	goto e
x:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = a9
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	Fn13961(m, ba, c+4)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
u:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 1))))
	if a4 != 1 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if k == 0 {
		goto b
	}
	a5 = *I(p.Add(a, u(l1)))
	a6 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(a6)
	*I(p.Add(a, v(u(c))+4)) = a5
	*I(p.Add(a, v(u(c))+8)) = c + 15
	Fn13962(m, k, c+4)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
y:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = a0
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	Fn13961(m, a1, c+4)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
v:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aV
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	Fn13961(m, aW, c+4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
w:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aR
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	Fn13961(m, aS, c+4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
t:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aN
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	Fn13961(m, aO, c+4)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
s:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aJ
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	Fn13961(m, aK, c+4)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
r:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aF
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	Fn13961(m, aG, c+4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
q:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 12, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aB
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	Fn13961(m, aC, c+4)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
p:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = av
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	Fn13961(m, aw, c+4)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
o:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = ar
	as = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	Fn13961(m, as, c+4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
n:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = an
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	Fn13961(m, ao, c+4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
m:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aj
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	Fn13961(m, ak, c+4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
l:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = af
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	Fn13961(m, ag, c+4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
k:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = ab
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	Fn13961(m, ac, c+4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
j:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = X
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Fn13961(m, Y, c+4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = T
	U = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	Fn13961(m, U, c+4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
h:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Fn13961(m, Q, c+4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
g:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	Fn13961(m, L, c+4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn13961(m, G, c+4)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto b
	}
a:
	return
d:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4)))
	Fn13948(m, bw, l1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto c
G:
	d = 96
	goto d
B:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if z == 0 {
		goto c
	}
	bt = *I(p.Add(a, v(u(y))+4))
	h = bt
	A = z << 2
I:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn13948(m, bu, l1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	C = A + -4
	if C != 0 {
		h = h + 4
		A = C
		goto I
	}
	goto c
A:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if t == 0 {
		goto c
	}
	bq = *I(p.Add(a, v(u(s))+4))
	g = bq
	w = t << 2
J:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn13948(m, br, l1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	x = w + -4
	if x != 0 {
		g = g + 4
		w = x
		goto J
	}
	goto c
z:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if o == 0 {
		goto c
	}
	bn = *I(p.Add(a, v(u(n))+4))
	f = bn
	q = o << 2
K:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn13948(m, bo, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	r = q + -4
	if r != 0 {
		f = f + 4
		q = r
		goto K
	}
	goto c
H:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13948(m, bl, l1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	d = 108
	goto d
F:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13948(m, bj, l1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	d = e
	goto d
E:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13948(m, bh, l1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	d = e
	goto d
D:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13948(m, bf, l1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	d = e
	goto d
C:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13948(m, bd, l1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	d = e
	goto d
}
func Fn13962(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, c, j, E, F, G, H, J, K, L, N, O, P, Q, R, S i
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 i
	var k, a5, a6, a7, a8, a9, ba, bb, bc, l, e, bd, be, bf, bg, bh i
	var bi, bj, bk, bl, bm, n, o, bn, f, q, bo, bp, r, s, t, bq i
	var g, w, br, bs, x, y, z, bt, h, A, bu, bv, C, d, bw, bx i
	D = m.G0
	c = D - 16
	m.G0 = c
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	switch j {
	case 0:
		goto f
	case 1, 13, 14, 15, 19, 20, 22, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 39, 40, 41, 43, 44, 45:
		l = j
		goto e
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
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 10:
		goto o
	case 11:
		goto p
	case 12:
		goto q
	case 16:
		goto r
	case 17:
		goto s
	case 18:
		goto t
	case 21:
		goto u
	case 23:
		goto v
	default:
	case 34:
		goto w
	case 38:
		goto x
	case 42:
		goto y
	}
c:
	m.G0 = c + 16
	return
e:
	e = 100
	switch l&255 + -13 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
		goto c
	case 12:
		goto C
	case 13:
		goto D
	case 14:
		goto E
	case 15:
		goto F
	case 16, 17, 18, 20, 22, 23, 25, 26, 27, 28, 30, 31, 32:
		goto G
	case 19:
		goto H
	case 29:
		d = e
		goto d
	}
b:
	bc = i(*B(p.Add(a, u(l0))))
	l = bc
	goto e
x:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = a9
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	Fn13961(m, ba, c+4)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
u:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 1))))
	if a4 != 1 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if k == 0 {
		goto b
	}
	a5 = *I(p.Add(a, u(l1)))
	a6 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(a6)
	*I(p.Add(a, v(u(c))+4)) = a5
	*I(p.Add(a, v(u(c))+8)) = c + 15
	Fn13962(m, k, c+4)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
y:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = a0
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	Fn13961(m, a1, c+4)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
v:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aV
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	Fn13961(m, aW, c+4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
w:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aR
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	Fn13961(m, aS, c+4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
t:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aN
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	Fn13961(m, aO, c+4)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
s:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aJ
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	Fn13961(m, aK, c+4)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
r:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aF
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	Fn13961(m, aG, c+4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
q:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 12, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aB
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	Fn13961(m, aC, c+4)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
p:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = av
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	Fn13961(m, aw, c+4)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
o:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = ar
	as = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	Fn13961(m, as, c+4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
n:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = an
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	Fn13961(m, ao, c+4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
m:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aj
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	Fn13961(m, ak, c+4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
l:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = af
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	Fn13961(m, ag, c+4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
k:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = ab
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	Fn13961(m, ac, c+4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
j:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = X
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Fn13961(m, Y, c+4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = T
	U = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	Fn13961(m, U, c+4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
h:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Fn13961(m, Q, c+4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
g:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	Fn13961(m, L, c+4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn13961(m, G, c+4)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto b
	}
a:
	return
d:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 4)))
	Fn13962(m, bw, l1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto c
G:
	d = 96
	goto d
B:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if z == 0 {
		goto c
	}
	bt = *I(p.Add(a, v(u(y))+4))
	h = bt
	A = z << 2
I:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn13962(m, bu, l1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	C = A + -4
	if C != 0 {
		h = h + 4
		A = C
		goto I
	}
	goto c
A:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if t == 0 {
		goto c
	}
	bq = *I(p.Add(a, v(u(s))+4))
	g = bq
	w = t << 2
J:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn13962(m, br, l1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	x = w + -4
	if x != 0 {
		g = g + 4
		w = x
		goto J
	}
	goto c
z:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if o == 0 {
		goto c
	}
	bn = *I(p.Add(a, v(u(n))+4))
	f = bn
	q = o << 2
K:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn13962(m, bo, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	r = q + -4
	if r != 0 {
		f = f + 4
		q = r
		goto K
	}
	goto c
H:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13962(m, bl, l1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	d = 108
	goto d
F:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13962(m, bj, l1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	d = e
	goto d
E:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13962(m, bh, l1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	d = e
	goto d
D:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13962(m, bf, l1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	d = e
	goto d
C:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	Fn13962(m, bd, l1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	d = e
	goto d
}
func Fn14618(m *base.Module, l0 int32) int32 {
	a := m.M
	var ac, g, ad, ae, af, ag, ah, ai, d, e, aj, ak, w, x, al, n i
	var y, k, am, an, ao, z, ap, aq, ar, as, A, at, au, C, D, av i
	var c, aw, f, ax, l, E, F, ay, G, K, L, N, az, aA, o, aB i
	var aC, O, P, Q, R, aD, S, T, U, V, W, aE, q, aF, aG, aH i
	var aI, r, aJ, aK, aL, aM, X, aN, aO, aP, s, aQ, aR, aS, aT, Y i
	var t, aU, aV, aW, aX, Z, aY, aZ, a0, a1, aa i
	var a2, a3, a4, a5, a6, a7, ab, a8, a9 j
	_, _, _, _, _ = ar, aH, aL, aS, aW
	ac = m.G0
	g = ac - 16
	m.G0 = g
	Fn14615(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn52206(m, 184, 48)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = ae
	ag = *I(p.Add(a, v(u(l0))+4))
	ah = *I(p.Add(a, v(u(l0))+8))
	ai = *I(p.Add(a, v(u(l0))+12))
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	a3 = *J(p.Add(a, v(u(l0))+120))
	d = l0 + 20
	e = l0 + 96
	aj = Fn14571(m, ag, ah, ai, a2, a3, d, e, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	if x == 0 {
		goto f
	}
	al = *I(p.Add(a, v(u(w))+8))
	n = al
	y = x << 2
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1697, 1))))
	if am != 1 {
		goto c
	}
	an = 0
	*B(p.Add(a, v(u(k))+1697)) = b(an)
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1706, 1))))
	if ao != 1 {
		goto c
	}
	z = *I(p.Add(a, v(u(k))+4))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 260, 4)))
	ar = m.T0[aq].(func(*base.Module, i, i) i)(m, z, 8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
c:
	A = y + -4
	if A != 0 {
		n = n + 4
		y = A
		goto g
	}
f:
	if aj != 0 {
		aa = 1
		goto h
	}
	at = *I(p.Add(a, v(u(l0))+4))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 12, 4)))
	C = *I(p.Add(a, v(u(l0))+8))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	c = Fn14619(m, g, au, D, D+av<<2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+96))
	if f == 0 {
		goto d
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	if ax == 0 {
		goto d
	}
	l = *I(p.Add(a, v(u(l0))+80))
	if l == 0 {
		goto i
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	F = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, v(u(c))+4)) = 0
	ay = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = ay
	G = c + 12
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, u(G))) = 0
	L = *I(p.Add(a, v(u(l0))+136))
	N = *I(p.Add(a, u(c)))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 1))))
	if az != 1 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+140)) = 9957664
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4))) = L
	*I(p.Add(a, v(u(l0))+176)) = d
	*I(p.Add(a, v(u(l0))+172)) = f
	*I(p.Add(a, v(u(l0))+168)) = K
	*I(p.Add(a, v(u(l0))+164)) = E
	*I(p.Add(a, v(u(l0))+160)) = F
	*I(p.Add(a, v(u(l0))+156)) = N
	a4 = *J(p.Add(a, v(u(l))+8))
	*J(p.Add(a, v(u(l0))+148)) = a4
k:
	Y = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = l0 + 140
	if Y == 0 {
		goto e
	}
	t = Y
l:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	aW = m.T0[aV].(func(*base.Module, i) i)(m, t)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 0
b:
	Z = *I(p.Add(a, v(u(l0))+16))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 8, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i) i)(m, Z)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	aa = a0
h:
	m.G0 = g + 16
	return aa
a:
	return 0
d:
	P = *I(p.Add(a, v(u(l0))+80))
	if P == 0 {
		goto m
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	R = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, v(u(c))+4)) = 0
	aD = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = aD
	S = c + 12
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, u(S))) = 0
	U = l0 + 140
	V = *I(p.Add(a, v(u(l0))+136))
	W = *I(p.Add(a, u(c)))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 1))))
	if aE != 1 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4))) = T
	*I(p.Add(a, v(u(l0))+172)) = Q
	*I(p.Add(a, v(u(l0))+168)) = R
	*I(p.Add(a, v(u(l0))+164)) = W
	*I(p.Add(a, v(u(l0))+160)) = V
	*I(p.Add(a, v(u(l0))+152)) = e
	*I(p.Add(a, v(u(l0))+148)) = d
	*I(p.Add(a, v(u(l0))+140)) = 9957856
	q = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = U
	if q == 0 {
		goto b
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	aH = m.T0[aG].(func(*base.Module, i) i)(m, q)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
i:
	aA = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 2))) = h(aA)
	o = 0
	*I(p.Add(a, v(u(l0))+172)) = o
	*I(p.Add(a, v(u(l0))+148)) = f
	*I(p.Add(a, v(u(l0))+140)) = 9957380
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(c))+4)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = o
	aB = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+144)) = aB
	*J(p.Add(a, v(u(l0))+164)) = a7
	*J(p.Add(a, v(u(l0))+156)) = a6
	aC = *I(p.Add(a, v(u(l0))+136))
	*I(p.Add(a, v(u(l0))+152)) = aC
	O = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = l0 + 140
	if O == o {
		goto e
	}
	t = O
	goto l
j:
	*I(p.Add(a, v(u(l0))+140)) = 9957760
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4))) = L
	*I(p.Add(a, v(u(l0))+176)) = d
	*I(p.Add(a, v(u(l0))+172)) = f
	*I(p.Add(a, v(u(l0))+168)) = K
	*I(p.Add(a, v(u(l0))+164)) = E
	*I(p.Add(a, v(u(l0))+160)) = F
	*I(p.Add(a, v(u(l0))+156)) = N
	a5 = *J(p.Add(a, v(u(l))+8))
	*J(p.Add(a, v(u(l0))+148)) = a5
	goto k
m:
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 8))) = ab
	*I(p.Add(a, v(u(l0))+148)) = e
	*I(p.Add(a, v(u(l0))+140)) = 9957436
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(c))+4)) = ab
	X = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = X
	aN = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+144)) = aN
	aO = *I(p.Add(a, v(u(l0))+136))
	*I(p.Add(a, v(u(l0))+172)) = aO
	*J(p.Add(a, v(u(l0))+160)) = a9
	*J(p.Add(a, v(u(l0))+152)) = a8
	aP = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+184)), 0, 2))) = h(aP)
	s = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = l0 + 140
	if s == X {
		goto b
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	aS = m.T0[aR].(func(*base.Module, i) i)(m, s)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4))) = T
	*I(p.Add(a, v(u(l0))+172)) = Q
	*I(p.Add(a, v(u(l0))+168)) = R
	*I(p.Add(a, v(u(l0))+164)) = W
	*I(p.Add(a, v(u(l0))+160)) = V
	*I(p.Add(a, v(u(l0))+152)) = e
	*I(p.Add(a, v(u(l0))+148)) = d
	*I(p.Add(a, v(u(l0))+140)) = 9957952
	r = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = U
	if r == 0 {
		goto b
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	aL = m.T0[aK].(func(*base.Module, i) i)(m, r)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15168(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aV, c, aW, aX, aY, X, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 i
	var r, a9, ba, h, bb, bc, k, s, g, bd, f, be, bf, bg, bh, bi i
	var bj, bk, bl, Y, bm, bn, bo, Z, aa, bp, ab, t, w, ac, ad, bq i
	var br, ae, af, ag, ah, x, bs, ai, bt, aj, bu, ak, bv, al, am, an i
	var y, bw, l, ao, bx, by, bz, bA, bB, ap, aq, ar, n, z, as, at i
	var bC, au, av, bD, bE, aw, A, ax, C, D, bF, E, bG, ay, bH, bI i
	var az, bJ, bK, bL, bM, bN, bO, d, aA, F, aB, aC, bP, bQ, o, aD i
	var aE, aF, G, H, aG, aH, K, bR, aI, aJ, L, N, bS, bT, bU, bV i
	var bW, aK, bX, bY, bZ, b0, b1, b2, b3, e, aL, O, aM, aN, b4, b5 i
	var q, aO, aP, aQ, P, Q, aR, aS, R, b6, aT, aU, T, V, b7, b8 i
	var b9 i
	var ca, cb, cc, W, cd j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bg, bm, bn, bo, bs, bJ, bL, bN, bT, bY, b0, b2, b8
	aV = m.G0
	c = aV - 96
	m.G0 = c
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if aW != 1 {
		goto c
	}
	aX = *I(p.Add(a, base.MemoryEA(m, 0, 17821776, 4)))
	Fn15515(m, c+32, l1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	X = Fn15069(m, aX, c+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto i
	}
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < a4 {
		goto j
	}
	a5 = *I(p.Add(a, v(u(c))+32))
	a6 = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, a5, a6&2147483647)
	a = m.M
j:
	if X == 0 {
		goto c
	}
	a7 = *I(p.Add(a, v(u(l0))+8))
	a8 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 1))) = b(a8)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 20, 4)))
	a9 = *I(p.Add(a, v(u(l0))+4))
	ba = *I(p.Add(a, v(u(l0))+8))
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17821780, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	bc = *I(p.Add(a, v(u(h))+12))
	k = base.I32_div_s(bb-bc, i(272))
	*I(p.Add(a, u(c))) = k
	s = i(u(k+3) >> 2)
	g = Fn9014(m, s)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if s == 0 {
		goto k
	}
	base.MemoryFill(m, g, i(0), s)
k:
	*I(p.Add(a, v(u(c))+12)) = 0
	*I(p.Add(a, v(u(c))+8)) = g
	f = Fn9012(m, 20)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = g
	*I(p.Add(a, u(f))) = 9960248
	*J(p.Add(a, v(u(f))+4)) = 4294967297
	*I(p.Add(a, v(u(c))+12)) = f
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = W
	*I(p.Add(a, v(u(c))+28)) = f
	*I(p.Add(a, v(u(c))+24)) = g
	*I(p.Add(a, v(u(c))+16)) = k
	*J(p.Add(a, v(u(c))+32)) = W
	Y = 1
	bm = 4
	bn = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(Y)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = f
	*I(p.Add(a, v(u(c))+68)) = g
	bo = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(Y)))
	*I(p.Add(a, v(u(c))+60)) = k
	Z = *I(p.Add(a, v(u(h))+16))
	aa = *I(p.Add(a, v(u(h))+12))
	bp = base.I32_div_s(Z-aa, i(272))
	if Z == aa {
		goto m
	}
	ab = 0
	t = ab
	w = ab
n:
	ac = 2
	ad = g + i(u(w)>>(uint(ac)%32))
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	br = bq & i(j(i(3)<<(uint(t&6)%32))^j(i(-1)))
	*B(p.Add(a, u(ad))) = b(br)
	ae = w + 1
	if bp != ae {
		t = t + ac
		w = ae
		goto n
	}
m:
	af = c + 12
	ag = c + 72
	ah = c + 28
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = f
	*I(p.Add(a, v(u(c))+76)) = k
	*I(p.Add(a, v(u(c))+84)) = g
	x = 1
	bs = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(x)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = r
	ai = g + i(u(r)>>2)
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	aj = r << (uint(x) % 32) & 6
	bu = i(j(bt&i(j(i(3)<<(uint(aj)%32))^j(i(-1)))) | j(x<<(uint(aj)%32)))
	*B(p.Add(a, u(ai))) = b(bu)
	ak = c + 88
	Fn15210(m, c+32, c+92)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	al = *I(p.Add(a, v(u(c))+52))
	if al == 0 {
		goto o
	}
	am = al
p:
	an = *I(p.Add(a, v(u(c))+36))
	y = *I(p.Add(a, v(u(c))+48))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(an+i(u(y)>>8)&16777212)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(bw+y&1023<<2)), 0, 4)))
	*I(p.Add(a, v(u(c))+52)) = am + -1
	ao = y + 1
	*I(p.Add(a, v(u(c))+48)) = ao
	if u(ao) < 2048 {
		goto q
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	Fn9018(m, bx, 4096)
	a = m.M
	by = *I(p.Add(a, v(u(c))+36))
	*I(p.Add(a, v(u(c))+36)) = by + 4
	bz = *I(p.Add(a, v(u(c))+48))
	*I(p.Add(a, v(u(c))+48)) = bz + -1024
q:
	if l != a9 {
		goto r
	}
	bA = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 1))) = b(bA)
r:
	bB = *I(p.Add(a, v(u(h))+12))
	ap = bB + l*272
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	ar = ap + 4
	if aq == ar {
		goto s
	}
	n = aq
t:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	*I(p.Add(a, v(u(c))+92)) = z
	as = z << 1 & 6
	at = i(3) << (uint(as) % 32)
	bC = *I(p.Add(a, v(u(c))+84))
	au = bC + i(u(z)>>2)
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	if at&av != 0 {
		goto u
	}
	bD = i(j(av&i(j(at)^j(i(-1)))) | j(i(1)<<(uint(as)%32)))
	*B(p.Add(a, u(au))) = b(bD)
	Fn15210(m, c+32, c+92)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
u:
	aw = *I(p.Add(a, v(u(n))+4))
	if aw == 0 {
		goto v
	}
	A = aw
w:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if ax != 0 {
		A = ax
		goto w
	}
	E = A
x:
	if E != ar {
		n = E
		goto t
	}
s:
	bG = *I(p.Add(a, v(u(c))+84))
	ay = bG + i(u(l)>>2)
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	bI = i(j(bH) | j(i(3)<<(uint(l<<1&6)%32)))
	*B(p.Add(a, u(ay))) = b(bI)
	az = *I(p.Add(a, v(u(c))+52))
	if az != 0 {
		am = az
		goto p
	}
o:
	bJ = Fn15203(m, ak)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	bL = Fn15203(m, ag)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	bN = Fn15203(m, ah)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	d = c + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 0
	aA = *I(p.Add(a, v(u(d))+8))
	F = *I(p.Add(a, v(u(d))+4))
	aB = (aA - F) >> 2
	if u(aB) < 3 {
		G = aA
		H = F
		aG = aB
		goto y
	}
	aC = F
z:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	Fn9018(m, bP, 4096)
	a = m.M
	bQ = *I(p.Add(a, v(u(d))+4))
	o = bQ + 4
	*I(p.Add(a, v(u(d))+4)) = o
	aD = *I(p.Add(a, v(u(d))+8))
	aE = 2
	aF = (aD - o) >> (uint(aE) % 32)
	if u(aE) < u(aF) {
		aC = o
		goto z
	}
	G = aD
	H = o
	aG = aF
y:
	switch aG + -1 {
	case 0:
		aH = 512
		goto e
	case 1:
		goto A
	default:
	}
B:
	if H == G {
		goto f
	}
	K = H
C:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	Fn9018(m, bR, 4096)
	a = m.M
	aI = K + 4
	if aI != G {
		K = aI
		goto C
	}
	aJ = *I(p.Add(a, v(u(d))+4))
	L = *I(p.Add(a, v(u(d))+8))
	if aJ == L {
		goto f
	}
	*I(p.Add(a, v(u(d))+8)) = L + (aJ-L+3)&-4
f:
	N = *I(p.Add(a, u(d)))
	if N == 0 {
		goto D
	}
	bS = *I(p.Add(a, v(u(d))+12))
	Fn9018(m, N, bS-N)
	a = m.M
D:
	bT = Fn15203(m, af)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	bV = *I(p.Add(a, v(u(l0))+8))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 1))))
	if bW == 0 {
		goto c
	}
	aK = 1
E:
	m.G0 = c + 96
	return aK
b:
	bX = i(m.ExcTag)
	cd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bY = Fn15203(m, ak)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = Fn15203(m, ag)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = Fn15203(m, ah)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	e = c + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = 0
	aL = *I(p.Add(a, v(u(e))+8))
	O = *I(p.Add(a, v(u(e))+4))
	aM = (aL - O) >> 2
	if u(aM) < 3 {
		P = aL
		Q = O
		aR = aM
		goto F
	}
	aN = O
G:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	Fn9018(m, b4, 4096)
	a = m.M
	b5 = *I(p.Add(a, v(u(e))+4))
	q = b5 + 4
	*I(p.Add(a, v(u(e))+4)) = q
	aO = *I(p.Add(a, v(u(e))+8))
	aP = 2
	aQ = (aO - q) >> (uint(aP) % 32)
	if u(aP) < u(aQ) {
		aN = q
		goto G
	}
	P = aO
	Q = q
	aR = aQ
F:
	switch aR + -1 {
	case 0:
		aS = 512
		goto g
	case 1:
		goto H
	default:
	}
I:
	if Q == P {
		goto h
	}
	R = Q
J:
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	Fn9018(m, b6, 4096)
	a = m.M
	aT = R + 4
	if aT != P {
		R = aT
		goto J
	}
	aU = *I(p.Add(a, v(u(e))+4))
	T = *I(p.Add(a, v(u(e))+8))
	if aU == T {
		goto h
	}
	*I(p.Add(a, v(u(e))+8)) = T + (aU-T+3)&-4
h:
	V = *I(p.Add(a, u(e)))
	if V == 0 {
		goto K
	}
	b7 = *I(p.Add(a, v(u(e))+12))
	Fn9018(m, V, b7-V)
	a = m.M
K:
	b8 = Fn15203(m, af)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	{
		m.ExcTag = u(bX)
		m.ExcVals[0] = v(cd)
		m.ExcPending = 1
	}
a:
	return 0
c:
	aK = 0
	goto E
i:
	a0 = i(m.ExcTag)
	ca = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < a1 {
		goto L
	}
	a2 = *I(p.Add(a, v(u(c))+32))
	a3 = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, a2, a3&2147483647)
	a = m.M
L:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(ca)
		m.ExcPending = 1
	}
	goto a
d:
	goto a
l:
	bf = i(m.ExcTag)
	cb = j(m.ExcVals[0])
	m.ExcPending = 0
	if bf != 0 {
		m.ExcPending = 1
		goto d
	}
	m.G0 = c
	bg = Fn9042(m, i(cb))
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto d
	}
	Fn9016(m, g)
	a = m.M
	Fn9045(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bj = i(m.ExcTag)
	cc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	bk = m.ExcPending
	if bk == 0 {
		{
			m.ExcTag = u(bj)
			m.ExcVals[0] = v(cc)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	C = n
N:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if C != bF {
		C = D
		goto N
	}
	E = D
	goto x
e:
	*I(p.Add(a, v(u(d))+16)) = aH
	goto B
A:
	aH = 1024
	goto e
g:
	*I(p.Add(a, v(u(e))+16)) = aS
	goto I
H:
	aS = 1024
	goto g
}
func Fn17866(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ap, c, aq, g, o, ar, y, z, h, A, as, C, at, au, av, aw i
	var ax, ay, az, D, k, E, F, G, H, K, aA, q, L, N, l, O i
	var aB, P, aC, aD, aE, aF, aG, aH, aI, Q, r, R, aJ, T, aK, aL i
	var d, s, U, aM, aN, t, V, aO, aP, n, aQ, w, aR, W, aS, X i
	var aT, Y, Z, aU, aV, aW, e, aX, aY, aZ, a0, a1, a2, a3, a4, a5 i
	var a6, a7, a8, a9, ba, x, aa, bb, ab, ac, bc, ad, bd, ae, be, bf i
	var bg, bh, bi, bj, bk, af, ag, bl, bm, ah, bn, bo, bp, bq, br, bs i
	var bt, ai, aj, ak, bu, al, am, bv, bw, bx, f, by, bz, bA, bB, bC i
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS i
	var bT, bU, bV, bW i
	var bX, an, bY, bZ, b0, b1, ao, b2, b3 j
	_, _ = aN, aQ
	ap = m.G0
	c = ap - 64
	m.G0 = c
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 90, 1))))
	if aq != 1 {
		goto f
	}
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	o = *I(p.Add(a, v(u(l1))+4))
	ar = i(*B(p.Add(a, v(u(l0))+89)))
	if ar != 1 {
		d = g
		s = o
		goto c
	}
	if g < 0 {
		goto g
	}
	y = g
h:
	if y == 0 {
		H = g
		K = o
		goto i
	}
	z = i(u(g) >> 31)
	h = 0
j:
	A = *I(p.Add(a, v(u(l0))+12))
	as = *I(p.Add(a, u(l1)))
	if z&1 != 0 {
		goto k
	}
	C = l1
l:
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(C+h)), 0, 1))))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 20, 4)))
	aw = m.T0[av].(func(*base.Module, i, i) i)(m, A, at)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, u(l1)))
	az = i(*S(p.Add(a, v(u(l1))+11)))
	if az < 0 {
		goto m
	}
	D = l1
n:
	*B(p.Add(a, base.MemoryEA(m, v(u(D+h)), 0, 1))) = b(aw)
	k = i(*S(p.Add(a, v(u(l1))+11)))
	E = h + 1
	F = *I(p.Add(a, v(u(l1))+4))
	if k < 0 {
		goto o
	}
	G = k
p:
	if u(E) < u(G) {
		z = i(u(k) >> 31)
		h = E
		goto j
	}
	H = k
	K = F
i:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if q < 0 {
		goto q
	}
	L = q
r:
	if L == 0 {
		d = H
		s = K
		goto c
	}
	N = i(u(q) >> 31)
	l = 0
s:
	O = *I(p.Add(a, v(u(l0))+12))
	aB = *I(p.Add(a, u(l2)))
	if N&1 != 0 {
		goto t
	}
	P = l2
u:
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(P+l)), 0, 1))))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 20, 4)))
	aF = m.T0[aE].(func(*base.Module, i, i) i)(m, O, aC)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, u(l2)))
	aI = i(*S(p.Add(a, v(u(l2))+11)))
	if aI < 0 {
		goto v
	}
	Q = l2
w:
	*B(p.Add(a, base.MemoryEA(m, v(u(Q+l)), 0, 1))) = b(aF)
	r = i(*S(p.Add(a, v(u(l2))+11)))
	R = l + 1
	aJ = *I(p.Add(a, v(u(l2))+4))
	if r < 0 {
		goto x
	}
	T = r
y:
	if u(R) < u(T) {
		N = i(u(r) >> 31)
		l = R
		goto s
	}
	aK = *I(p.Add(a, v(u(l1))+4))
	aL = i(*B(p.Add(a, v(u(l1))+11)))
	d = aL
	s = aK
c:
	U = l0 + 8
	aM = *I(p.Add(a, u(l1)))
	aN = base.B2i32(base.I32_extend8_s(d) < 0)
	if base.I32_extend8_s(d) < 0 {
		goto z
	}
	t = l1
A:
	if base.I32_extend8_s(d) < 0 {
		goto B
	}
	V = d & 255
C:
	Fn17873(m, c+24, U, t, t+V)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	aQ = base.B2i32(n < 0)
	if n < 0 {
		goto D
	}
	w = l2
E:
	aR = *I(p.Add(a, v(u(l2))+4))
	if n < 0 {
		goto F
	}
	W = n
G:
	Fn17873(m, c+8, U, w, w+W)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto d
	}
	X = c + 32
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = aT
	Y = 0
	*I(p.Add(a, u(X))) = Y
	Z = c + 16
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	*I(p.Add(a, u(Z))) = Y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 4))) = aU
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = bX
	an = 0
	*J(p.Add(a, v(u(c))+24)) = an
	bY = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+8)) = an
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 8))) = bY
	Fn17874(m, l0+44, c+40)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto H
	}
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 63, 1))))
	if -1 < bL {
		goto I
	}
	bM = *I(p.Add(a, v(u(c))+52))
	bN = *I(p.Add(a, v(u(c))+60))
	Fn9018(m, bM, bN&2147483647)
	a = m.M
I:
	bO = i(*S(p.Add(a, v(u(c))+51)))
	if -1 < bO {
		goto J
	}
	bP = *I(p.Add(a, v(u(c))+40))
	bQ = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, bP, bQ&2147483647)
	a = m.M
J:
	bR = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < bR {
		goto K
	}
	bS = *I(p.Add(a, v(u(c))+8))
	bT = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, bS, bT&2147483647)
	a = m.M
K:
	bU = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < bU {
		goto b
	}
	bV = *I(p.Add(a, v(u(c))+24))
	bW = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, bV, bW&2147483647)
	a = m.M
b:
	m.G0 = c + 64
	return
f:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if x < 0 {
		goto L
	}
	aa = x
M:
	if aa != 1 {
		goto e
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if ab < 0 {
		goto N
	}
	ac = ab
O:
	if ac != 1 {
		goto e
	}
	bc = i(*B(p.Add(a, v(u(l0))+89)))
	if bc != 1 {
		goto P
	}
	ad = *I(p.Add(a, v(u(l0))+12))
	bd = *I(p.Add(a, u(l1)))
	if x < 0 {
		goto Q
	}
	ae = l1
R:
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 20, 4)))
	bh = m.T0[bg].(func(*base.Module, i, i) i)(m, ad, be)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *I(p.Add(a, u(l1)))
	bk = i(*S(p.Add(a, v(u(l1))+11)))
	if bk < 0 {
		goto S
	}
	af = l1
T:
	*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))) = b(bh)
	ag = *I(p.Add(a, v(u(l0))+12))
	bl = *I(p.Add(a, u(l2)))
	bm = i(*S(p.Add(a, v(u(l2))+11)))
	if bm < 0 {
		goto U
	}
	ah = l2
V:
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 20, 4)))
	bq = m.T0[bp].(func(*base.Module, i, i) i)(m, ag, bn)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *I(p.Add(a, u(l2)))
	bt = i(*S(p.Add(a, v(u(l2))+11)))
	if bt < 0 {
		goto W
	}
	ai = l2
X:
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))) = b(bq)
P:
	b1 = *J(p.Add(a, u(l1)))
	ao = 0
	*J(p.Add(a, u(l1))) = ao
	aj = 8
	ak = l1 + aj
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	al = 0
	*I(p.Add(a, u(ak))) = al
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = bu
	am = l2 + aj
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	*I(p.Add(a, u(am))) = al
	b2 = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l2))) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 4))) = bv
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = b1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 8))) = b2
	Fn17874(m, l0+44, c+40)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto Y
	}
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 63, 1))))
	if -1 < bF {
		goto Z
	}
	bG = *I(p.Add(a, v(u(c))+52))
	bH = *I(p.Add(a, v(u(c))+60))
	Fn9018(m, bG, bH&2147483647)
	a = m.M
Z:
	bI = i(*S(p.Add(a, v(u(c))+51)))
	if -1 < bI {
		goto b
	}
	bJ = *I(p.Add(a, v(u(c))+40))
	bK = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, bJ, bK&2147483647)
	a = m.M
	goto b
g:
	y = o
	goto h
k:
	C = as
	goto l
a:
	return
m:
	D = ay
	goto n
o:
	G = F
	goto p
q:
	L = aA
	goto r
t:
	P = aB
	goto u
v:
	Q = aH
	goto w
x:
	T = aJ
	goto y
z:
	t = aM
	goto A
B:
	V = s
	goto C
d:
	a6 = i(m.ExcTag)
	b0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < a7 {
		goto aa
	}
	a8 = *I(p.Add(a, v(u(c))+24))
	a9 = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, a8, a9&2147483647)
	a = m.M
aa:
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(b0)
		m.ExcPending = 1
	}
	goto a
D:
	w = aP
	goto E
F:
	W = aR
	goto G
H:
	aW = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = c + 40
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))))
	if -1 < aX {
		goto ab
	}
	aY = *I(p.Add(a, v(u(e))+12))
	aZ = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, aY, aZ&2147483647)
	a = m.M
ab:
	a0 = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < a0 {
		goto ac
	}
	a1 = *I(p.Add(a, u(e)))
	a2 = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, a1, a2&2147483647)
	a = m.M
ac:
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < a3 {
		goto ad
	}
	a4 = *I(p.Add(a, v(u(c))+8))
	a5 = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, a4, a5&2147483647)
	a = m.M
ad:
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto d
e:
	Fn17875(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aa = ba
	goto M
N:
	ac = bb
	goto O
Q:
	ae = bd
	goto R
S:
	af = bj
	goto T
U:
	ah = bl
	goto V
W:
	ai = bs
	goto X
Y:
	bx = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	f = c + 40
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 23, 1))))
	if -1 < by {
		goto ae
	}
	bz = *I(p.Add(a, v(u(f))+12))
	bA = *I(p.Add(a, v(u(f))+20))
	Fn9018(m, bz, bA&2147483647)
	a = m.M
ae:
	bB = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < bB {
		goto af
	}
	bC = *I(p.Add(a, u(f)))
	bD = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bC, bD&2147483647)
	a = m.M
af:
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto a
}
func Fn19003(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, b, q, ax, ay, r, az, y, G, s, H, K, t, L, z, aA i
	var A, aB, g, aC, aD, aE, o, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO, aP, N, aQ, aR, aS, aT, aU, O, P, Q, C, R, k, aV, aW i
	var aX, aY, aZ, a0, T, a1, l, a2, a3, a4, a5, a6, a7, n, a8, a9 i
	var ba, bb, bc, bd, be, bf, bg, bh, bi, V, w, W, bj, bk, bl, bm i
	var bn, bo, bp, bq, br, bs, bt, c, bu, bv, bw, bx, by, bz, bA, bB i
	var X, bC, bD, e, bE, bF, bG, bH, bI, bJ, bK, bL, Y, bM, bN, bO i
	var Z, bP, aa, f, bQ, bR, bS, bT, bU, bV, bW, bX, ab, bY, bZ, b0 i
	var b1, b2, b3, ac, b4, ad, ae, b5, af, b6, b7, b8, b9, ca, h i
	var cb, cc, ag, ah, cd, ce, ai, aj, ak, E, cf, cg, al, am, an, x j
	var ch, ci, ao, ap, aq, F j
	var ar, cj, ck, as, at, cl, cm, au, av d
	aw = m.G0
	b = aw - 176
	m.G0 = b
	q = 1
	ax = Fn18721(m, l0, l1, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		h = q
		goto c
	}
	r = Fn9646(m, b, 113420)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	y = l1 + 12
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 4, 4)))
	if G == 0 {
		goto d
	}
	s = G
	H = y
j:
	K = Fn28863(m, s, s+16, r)
	a = m.M
	if K != 0 {
		goto k
	}
	t = s
l:
	if K != 0 {
		goto m
	}
	L = 0
n:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(s+L)), 0, 4)))
	if z != 0 {
		s = z
		H = t
		goto j
	}
	if t == y {
		goto d
	}
	aA = Fn28863(m, z, r, t+16)
	a = m.M
	if aA == 0 {
		A = t
		goto o
	}
d:
	A = y
o:
	if A != l1+12 {
		goto p
	}
	g = 0
q:
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aC {
		goto r
	}
	aD = *I(p.Add(a, u(r)))
	aE = *I(p.Add(a, v(u(r))+8))
	Fn9018(m, aD, aE&2147483647)
	a = m.M
r:
	if g != 0 {
		goto s
	}
	o = Fn9646(m, b, 113420)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn18711(m, l2, o)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto t
	}
	b8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < b8 {
		h = q
		goto c
	}
	b9 = *I(p.Add(a, u(o)))
	ca = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, b9, ca&2147483647)
	a = m.M
	h = q
c:
	m.G0 = b + 176
	return h
a:
	return 0
k:
	t = H
	goto l
m:
	L = 4
	goto n
p:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	g = aB
	goto q
s:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 4)))
	aN = m.T0[aM].(func(*base.Module, i) i)(m, g)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 7 {
		goto u
	}
	Fn18714(m, l2, g, 16)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	h = q
	goto c
t:
	aH = i(m.ExcTag)
	cb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aI {
		goto v
	}
	aJ = *I(p.Add(a, u(o)))
	aK = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(cb)
		m.ExcPending = 1
	}
	goto a
u:
	N = l0 + 72
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	aR = *I(p.Add(a, v(u(g))+8))
	aS = Fn18992(m, N, (aQ-aR)>>2)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		h = q
		goto c
	}
	aU = *I(p.Add(a, v(u(g))+12))
	O = *I(p.Add(a, v(u(g))+8))
	if aU == O {
		goto e
	}
	P = 0
	Q = O
	C = P
	R = P
w:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(Q+C)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 8, 4)))
	aX = m.T0[aW].(func(*base.Module, i) i)(m, k)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 7 {
		goto x
	}
	Fn18714(m, l2, k, 16)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
b:
	h = 1
	goto c
e:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if ae != 0 {
		goto y
	}
	Fn18709(m, l2, 36)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	h = q
	goto c
x:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	T = *I(p.Add(a, v(u(k))+8))
	if 15 < u(a0-T) {
		goto z
	}
	Fn18714(m, l2, k, 18)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
z:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 8, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, l)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 4 {
		goto A
	}
	Fn18714(m, l2, l, 16)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
A:
	a7 = *I(p.Add(a, v(u(k))+8))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 12, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 8, 4)))
	ba = m.T0[a9].(func(*base.Module, i) i)(m, n)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 3 {
		goto B
	}
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	ah = cc
C:
	V = *I(p.Add(a, v(u(k))+8))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	bj = Fn18726(m, l0, W, b+136, l2)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 0 {
		goto b
	}
	bl = Fn18726(m, l0, w, b+96, l2)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		goto b
	}
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	if base.F64_lt(ar, d(0)) != 0 {
		goto D
	}
	if base.F64_gt(ar, d(1)) == 0 {
		goto E
	}
D:
	Fn18714(m, l2, l, 25)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
B:
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	if bc != 0 {
		goto f
	}
	bd = *I(p.Add(a, u(n)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 8, 4)))
	bf = m.T0[be].(func(*base.Module, i) i)(m, n)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 2 {
		goto f
	}
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	if 0 < ag {
		ah = ag
		goto C
	}
	Fn18714(m, l2, n, 26)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
f:
	Fn18714(m, l2, n, 16)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
E:
	bo = Fn18693(m, l2, b+136)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		goto F
	}
	Fn18714(m, l2, W, 28)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
F:
	br = Fn18693(m, l2, b+96)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		goto G
	}
	Fn18714(m, l2, w, 28)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
G:
	c = b + 136
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	switch bu {
	case 0:
		goto H
	case 1, 3:
		goto I
	case 2:
		goto J
	default:
		ak = 0
	}
K:
	E = ak
g:
	e = b + 96
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	switch bE {
	case 0:
		goto L
	case 1, 3:
		goto M
	case 2:
		goto N
	default:
		an = 0
	}
O:
	x = an
h:
	if x <= E {
		goto P
	}
	Fn18714(m, l2, w, 31)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
P:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if Z != 0 {
		goto Q
	}
	cj = *D(p.Add(a, v(u(l))+8))
	at = cj
R:
	base.MemoryCopy(m, b+40, b+136, i(40))
	base.MemoryCopy(m, b, b+96, i(40))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = ah
	*D(p.Add(a, v(u(b))+80)) = at
	b2 = Fn18993(m, N, b)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 != 0 {
		goto b
	}
	ac = R + 1
	b4 = *I(p.Add(a, v(u(g))+12))
	ad = *I(p.Add(a, v(u(g))+8))
	if u((b4-ad)>>2) <= u(ac) {
		goto e
	}
	Q = ad
	C = C + 4
	R = ac
	goto w
J:
	by = *I(p.Add(a, v(u(c))+20))
	bz = *I(p.Add(a, v(u(c))+16))
	bA = *I(p.Add(a, v(u(c))+8))
	bB = *I(p.Add(a, v(u(c))+4))
	if bB != 0 {
		goto S
	}
	X = bA * 24
T:
	bC = *I(p.Add(a, v(u(c))+12))
	ce = j(*U(p.Add(a, v(u(c))+24)))
	ai = base.I64_extend_i32_s(by|bz<<6|(X+bC)<<12)<<24 + ce
	bD = i(*B(p.Add(a, v(u(c))+28)))
	if bD != 0 {
		goto U
	}
	aj = ai
V:
	ak = aj
	goto K
I:
	cd = Fn65699(m, c)
	a = m.M
	E = cd
	goto g
H:
	bv = *I(p.Add(a, u(c)))
	bw = *I(p.Add(a, v(u(c))+4))
	bx = *I(p.Add(a, v(u(c))+8))
	E = base.I64_extend_i32_u((bv*13+bw)<<5|bx) << 41
	goto g
S:
	X = 0
	goto T
U:
	aj = 0 - ai
	goto V
N:
	bI = *I(p.Add(a, v(u(e))+20))
	bJ = *I(p.Add(a, v(u(e))+16))
	bK = *I(p.Add(a, v(u(e))+8))
	bL = *I(p.Add(a, v(u(e))+4))
	if bL != 0 {
		goto W
	}
	Y = bK * 24
X:
	bM = *I(p.Add(a, v(u(e))+12))
	cg = j(*U(p.Add(a, v(u(e))+24)))
	al = base.I64_extend_i32_s(bI|bJ<<6|(Y+bM)<<12)<<24 + cg
	bN = i(*B(p.Add(a, v(u(e))+28)))
	if bN != 0 {
		goto Y
	}
	am = al
Z:
	an = am
	goto O
M:
	cf = Fn65699(m, e)
	a = m.M
	x = cf
	goto h
L:
	bF = *I(p.Add(a, u(e)))
	bG = *I(p.Add(a, v(u(e))+4))
	bH = *I(p.Add(a, v(u(e))+8))
	x = base.I64_extend_i32_u((bF*13+bG)<<5|bH) << 41
	goto h
W:
	Y = 0
	goto X
Y:
	am = 0 - al
	goto Z
Q:
	bP = *I(p.Add(a, v(u(l0))+76))
	aa = bP + Z*96
	f = aa + -56
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	switch bQ {
	case 0:
		goto aa
	case 1, 3:
		goto ab
	case 2:
		goto ac
	default:
		aq = 0
	}
ad:
	F = aq
i:
	if F < x {
		goto ae
	}
	Fn18714(m, l2, w, 30)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
ae:
	ck = *D(p.Add(a, base.MemoryEA(m, v(u(aa+-16)), 0, 8)))
	as = *D(p.Add(a, v(u(l))+8))
	if base.F64_ge(ck, as) == 0 {
		at = as
		goto R
	}
	Fn18714(m, l2, l, 32)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
ac:
	bU = *I(p.Add(a, v(u(f))+20))
	bV = *I(p.Add(a, v(u(f))+16))
	bW = *I(p.Add(a, v(u(f))+8))
	bX = *I(p.Add(a, v(u(f))+4))
	if bX != 0 {
		goto af
	}
	ab = bW * 24
ag:
	bY = *I(p.Add(a, v(u(f))+12))
	ci = j(*U(p.Add(a, v(u(f))+24)))
	ao = base.I64_extend_i32_s(bU|bV<<6|(ab+bY)<<12)<<24 + ci
	bZ = i(*B(p.Add(a, v(u(f))+28)))
	if bZ != 0 {
		goto ah
	}
	ap = ao
ai:
	aq = ap
	goto ad
ab:
	ch = Fn65699(m, f)
	a = m.M
	F = ch
	goto i
aa:
	bR = *I(p.Add(a, u(f)))
	bS = *I(p.Add(a, v(u(f))+4))
	bT = *I(p.Add(a, v(u(f))+8))
	F = base.I64_extend_i32_u((bR*13+bS)<<5|bT) << 41
	goto i
af:
	ab = 0
	goto ag
ah:
	ap = 0 - ao
	goto ai
y:
	af = 1
	b6 = *I(p.Add(a, v(u(l0))+76))
	cl = *D(p.Add(a, base.MemoryEA(m, v(u(b6+ae*96+-16)), 0, 8)))
	cm = *D(p.Add(a, v(u(l0))+16))
	au = base.F64_add(base.F64_promote_f32(base.F32_demote_f64(base.F64_add(cl, cm))), d(-1))
	av = d(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) != af {
		h = 0
		goto c
	}
	Fn18709(m, l2, 34)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	h = af
	goto c
}
func Fn22295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ai, aR, d, aS, aj, e, c, ak, aT, k, aU, al, am, s, t, aV i
	var R, z, an, aW, T, U, aX, V, ao, aY, ap, aZ, aq, a0, ar, as i
	var w, g, a1, at, a2, a3, a4, W, au, X, a5, av, a6, aw, ax, r i
	var a7, a8, l, x, a9, A, ay, ba, bb, Y, C, h, bc, Z, az, bd i
	var be, aa, aA, ab, bf, aB, aC, bg, aD, bh, bi, D, E, G, aE, bj i
	var H, aF, n, J, K, L, bk, y, N, bl, bm, bn, bo, bp, O, ac i
	var aG, o, aH, bq, q, P, aI, aJ, ad, br, aK, Q, aL, bs, ae, bt i
	var aM, bu, af, ag, ah, bv, aN, aO i
	var bw, bx j
	var aP, aQ, by f
	_ = a2
	ai = 0
	aR = m.G0
	d = aR - 16
	m.G0 = d
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if aj < ai {
		goto p
	}
	e = aj
q:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto r
	}
	w = ai
b:
	g = Fn9012(m, 72)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = e
	at = 0
	*I(p.Add(a, u(g))) = at
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(at)
	*I(p.Add(a, v(u(d))+8)) = l1
	*I(p.Add(a, v(u(d))+4)) = g
	a2 = Fn22292(m, g+8, l3)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto s
	}
	aP = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	av = 1
	*B(p.Add(a, v(u(d))+12)) = b(av)
	a6 = *I(p.Add(a, v(u(l1))+12))
	aQ = base.F32_convert_i32_u(a6 + av)
	if c == 0 {
		goto t
	}
	if base.F32_lt(base.F32_mul(aP, base.F32_convert_i32_u(c)), aQ) == 0 {
		q = c
		P = w
		goto c
	}
t:
	aw = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	ax = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(aQ, aP)))
	if u(ax) < u(aw) {
		goto u
	}
	r = ax
v:
	if r == 1 {
		l = 2
		goto f
	}
	if r&(r+-1) != 0 {
		goto w
	}
	l = r
f:
	x = *I(p.Add(a, v(u(l1))+4))
	if u(x) < u(l) {
		h = l
		goto x
	}
	if u(x) <= u(l) {
		goto a
	}
	a9 = *I(p.Add(a, v(u(l1))+12))
	by = *F(p.Add(a, v(u(l1))+16))
	A = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(a9), by)))
	if u(x) < 3 {
		goto g
	}
	if 1 < u(base.I32_popcnt(x)) {
		goto g
	}
	if u(A) < 2 {
		goto y
	}
	ay = i(1) << (uint(32-base.I32_clz(A+-1)) % 32)
z:
	Y = ay
A:
	if u(Y) < u(l) {
		goto B
	}
	C = Y
C:
	if u(x) <= u(C) {
		goto a
	}
	if C == 0 {
		goto D
	}
	h = C
x:
	if u(h) < 1073741824 {
		goto E
	}
	Fn9770(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	e = aS
	goto q
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(aO)
	*I(p.Add(a, u(l0))) = aN
	m.G0 = d + 16
	return
r:
	ak = base.I32_popcnt(c)
	if 1 < u(ak) {
		goto F
	}
	k = (c + -1) & e
i:
	aU = *I(p.Add(a, u(l1)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aU+k<<2)), 0, 4)))
	if al == 0 {
		w = k
		goto b
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if am == 0 {
		w = k
		goto b
	}
	s = am
G:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if t == e {
		goto H
	}
	if 1 < u(ak) {
		goto I
	}
	R = t & (c + -1)
j:
	if R != k {
		w = k
		goto b
	}
J:
	as = *I(p.Add(a, u(s)))
	if as != 0 {
		s = as
		goto G
	}
	w = k
	goto b
F:
	if u(e) < u(c) {
		k = e
		goto i
	}
	aT = base.I32_rem_u_s(e, c)
	k = aT
	goto i
H:
	z = s + 8
	an = 0
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if T < an {
		goto K
	}
	U = T
L:
	aX = *I(p.Add(a, v(u(l2))+4))
	V = i(*S(p.Add(a, v(u(l2))+11)))
	if V < 0 {
		goto M
	}
	ao = V
N:
	if U != ao {
		ar = an
		goto O
	}
	aY = *I(p.Add(a, u(z)))
	if T < 0 {
		goto P
	}
	ap = z
Q:
	aZ = *I(p.Add(a, u(l2)))
	if V < 0 {
		goto R
	}
	aq = l2
S:
	a0 = Fn9463(m, ap, aq, U)
	a = m.M
	ar = base.B2i32(a0 == 0)
O:
	if ar == 0 {
		goto J
	}
	aN = s
	aO = 0
	goto h
I:
	if u(t) < u(c) {
		R = t
		goto j
	}
	aV = base.I32_rem_u_s(t, c)
	R = aV
	goto j
K:
	U = aW
	goto L
M:
	ao = aX
	goto N
P:
	ap = aY
	goto Q
R:
	aq = aZ
	goto S
e:
	return
s:
	a4 = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	W = d + 4
	au = 0
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	*I(p.Add(a, u(W))) = au
	if X == au {
		goto T
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 1))))
	if a5 != 1 {
		goto U
	}
	Fn9757(m, X+8)
	a = m.M
U:
	Fn9018(m, X, 72)
	a = m.M
T:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
	goto e
c:
	aI = *I(p.Add(a, u(l1)))
	aJ = aI + P<<2
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	if ad != 0 {
		goto V
	}
	br = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, u(g))) = br
	*I(p.Add(a, v(u(l1))+8)) = g
	*I(p.Add(a, u(aJ))) = l1 + 8
	aK = *I(p.Add(a, u(g)))
	if aK == 0 {
		goto k
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4)))
	aL = q + -1
	if q&aL != 0 {
		goto W
	}
	ae = Q & aL
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(aI+ae<<2)), 0, 4))) = g
k:
	aM = 1
	bu = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = bu + aM
	af = 0
	*I(p.Add(a, v(u(d))+4)) = af
	ag = d + 4
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = af
	if ah == af {
		goto X
	}
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 1))))
	if bv != 1 {
		goto Y
	}
	Fn9757(m, ah+8)
	a = m.M
Y:
	Fn9018(m, ah, 72)
	a = m.M
X:
	aN = g
	aO = aM
	goto h
a:
	o = *I(p.Add(a, v(u(l1))+4))
	aH = o + -1
	if o&aH != 0 {
		goto Z
	}
	q = o
	P = aH & e
	goto c
aa:
	aD = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = az
	if aD == 0 {
		D = az
		goto ab
	}
	bh = *I(p.Add(a, v(u(l1))+4))
	Fn9018(m, aD, bh<<2)
	a = m.M
	bi = *I(p.Add(a, u(l1)))
	D = bi
ab:
	*I(p.Add(a, v(u(l1))+4)) = h
	if Z == 0 {
		goto ac
	}
	base.MemoryFill(m, D, i(0), Z)
ac:
	E = *I(p.Add(a, v(u(l1))+8))
	if E == 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	aE = base.I32_popcnt(h)
	if 1 < u(aE) {
		goto ad
	}
	H = G & (h + -1)
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(D+H<<2)), 0, 4))) = l1 + 8
	aF = *I(p.Add(a, u(E)))
	if aF == 0 {
		goto a
	}
	n = aF
	J = E
	K = H
ae:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if 1 < u(aE) {
		goto af
	}
	y = L & (h + -1)
n:
	if y != K {
		goto ag
	}
	O = n
	ac = K
o:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if aG != 0 {
		n = aG
		J = O
		K = ac
		goto ae
	}
	goto a
D:
	aB = *I(p.Add(a, u(l1)))
	aC = 0
	*I(p.Add(a, u(l1))) = aC
	if aB == aC {
		goto ah
	}
	bg = *I(p.Add(a, v(u(l1))+4))
	Fn9018(m, aB, bg<<2)
	a = m.M
ah:
	*I(p.Add(a, v(u(l1))+4)) = 0
	goto a
d:
	be = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aa = d + 4
	aA = 0
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	*I(p.Add(a, u(aa))) = aA
	if ab == aA {
		goto ai
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 1))))
	if bf != 1 {
		goto aj
	}
	Fn9757(m, ab+8)
	a = m.M
aj:
	Fn9018(m, ab, 72)
	a = m.M
ai:
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	goto e
u:
	r = aw
	goto v
w:
	a7 = Fn7927(m, r)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto d
	}
	l = a7
	goto f
g:
	ba = Fn7927(m, A)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto d
	}
	Y = ba
	goto A
y:
	ay = A
	goto z
B:
	C = l
	goto C
E:
	Z = h << 2
	az = Fn9012(m, Z)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto d
	}
	goto aa
ad:
	if u(G) < u(h) {
		H = G
		goto m
	}
	bj = base.I32_rem_u_s(G, h)
	H = bj
	goto m
af:
	if u(L) < u(h) {
		y = L
		goto n
	}
	bk = base.I32_rem_u_s(L, h)
	y = bk
	goto n
ag:
	N = D + y<<2
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if bl == 0 {
		*I(p.Add(a, u(N))) = J
		O = n
		ac = y
		goto o
	}
	bm = *I(p.Add(a, u(n)))
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4))) = bm
	bn = *I(p.Add(a, u(N)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	*I(p.Add(a, u(n))) = bo
	bp = *I(p.Add(a, u(N)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4))) = n
	O = J
	ac = K
	goto o
Z:
	if !(u(o) <= u(e)) {
		q = o
		P = e
		goto c
	}
	bq = base.I32_rem_u_s(e, o)
	q = o
	P = bq
	goto c
V:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(g))) = bt
	*I(p.Add(a, u(ad))) = g
	goto k
W:
	if u(Q) < u(q) {
		ae = Q
		goto l
	}
	bs = base.I32_rem_u_s(Q, q)
	ae = bs
	goto l
}
func Fn24778(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, c, r, ad, ae, af, ag, ah, ai, C, aj, ak, al, am, D, y i
	var E, F, G, an, z, s, H, K, L, ao, ap, N, O, P, Q, aq i
	var ar, as, at, au, n, av, R, aw, ax, ay, az, T, aA, aB, aC, t i
	var aD, aE, aF, f, aG, aH, aI, U, aJ, aK, g, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, o, aZ, a0, a1, a2, a3, a4 i
	var a5, a6, V, a7, a8, a9, ba, bb, bc, bd, W, be, X, bf, bg, bh i
	var bi, h, bj, bk, bl, bm, bn, bo, bp, bq, k, Y, w, br, e, bs i
	var Z, bt, bu, bv, bw, d, l, aa, x, bx, q i
	var by, bz, A, bA, bB, bC, ab j
	ac = m.G0
	c = ac - 96
	m.G0 = c
	r = 1
	ad = Fn15141(m, l1, r)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	if ad != 0 {
		q = r
		goto d
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	Fn15659(m, c+76, af, 859213, 20)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))))
	if ah != 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+64)) = 859213
	Fn52178(m, 1227, 0, c+64)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	q = r
d:
	m.G0 = c + 96
	return q
c:
	return 0
i:
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	al = Fn28781(m, C, aj, ak, c+92, c+91)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	if al == 0 {
		goto j
	}
	D = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	if D == y {
		P = c + 76
		goto k
	}
	E = D - y
	F = 3
	if u(E) < u(F) {
		goto l
	}
	G = F
m:
	an = *I(p.Add(a, v(u(l0))+16))
	z = an + y
	s = c + 76
	H = G
n:
	K = 1
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(L&15)), 10108264, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s+K)), 0, 1))) = b(ao)
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(L)>>4))), 10108264, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(ap)
	N = s + 2
	O = H + -1
	if O != 0 {
		z = z + K
		s = N
		H = O
		goto n
	}
	P = N
k:
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(Q)
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	*I(p.Add(a, u(c))) = aq
	*I(p.Add(a, v(u(c))+4)) = c + 76
	Fn52178(m, 1300, Q, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	q = r
	goto d
j:
	as = Fn22698(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 88, 4)))
	n = Fn9013(m, 12, 9685386)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if n != 0 {
		goto o
	}
	R = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = R
	*I(p.Add(a, v(u(c))+16)) = R
	Fn52178(m, 1037, 1024, c+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = 1
b:
	l = *I(p.Add(a, v(u(c))+92))
	aa = 0
	*I(p.Add(a, v(u(c))+92)) = aa
	if l == aa {
		q = d
		goto d
	}
	if l == 0 {
		goto p
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if x == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = x
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	Fn9018(m, x, bx-x)
	a = m.M
q:
	Fn9018(m, l, 12)
	a = m.M
p:
	q = d
	goto d
l:
	G = E
	goto m
g:
	d = 1
	goto b
e:
	*J(p.Add(a, v(u(l1))+1440)) = A
	d = X
	goto b
r:
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bu {
		goto e
	}
	bv = *I(p.Add(a, u(h)))
	bw = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, bv, bw&2147483647)
	a = m.M
	goto e
s:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6056, 8))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if u(bs+-3) < 2 {
		goto e
	}
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 608, 8))) = ab
	Z = 0
	*I(p.Add(a, v(u(e))+588)) = Z
	*B(p.Add(a, v(u(e))+76)) = b(Z)
	*I(p.Add(a, v(u(e))+72)) = 1
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 628, 4)))
	*I(p.Add(a, v(u(e))+624)) = bt
	*J(p.Add(a, base.MemoryEA(m, v(u(e+616)), 0, 8))) = ab
	goto e
a:
	bq = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	Y = 0
	*I(p.Add(a, v(u(c))+92)) = Y
	if k == Y {
		goto h
	}
	if k == 0 {
		goto h
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if w == 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = w
	br = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	Fn9018(m, w, br-w)
	a = m.M
t:
	Fn9018(m, k, 12)
	a = m.M
h:
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	goto c
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = 0
	*J(p.Add(a, u(n))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = n
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	ay = Fn24779(m, n, ax, au)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	T = 1
	if ay != 0 {
		d = T
		goto b
	}
	aA = *I(p.Add(a, v(u(l1))+1500))
	aB = Fn23148(m, l1, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		d = T
		goto b
	}
	t = 1
	aD = *I(p.Add(a, v(u(l1))+1500))
	aE = Fn23878(m, l1, 0, t, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		d = t
		goto b
	}
	f = l0 + 16
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aH = Fn24780(m, l1, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		d = t
		goto b
	}
	U = Fn22698(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *I(p.Add(a, u(f)))
	g = Fn9646(m, c+76, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn22723(m, U, g)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto u
	}
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aS {
		goto v
	}
	aT = *I(p.Add(a, u(g)))
	aU = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aT, aU&2147483647)
	a = m.M
v:
	if aM == 0 {
		goto w
	}
	aV = *I(p.Add(a, u(f)))
	*I(p.Add(a, v(u(c))+48)) = aV
	Fn52178(m, 3650, 0, c+48)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	d = t
	goto b
u:
	aO = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aP {
		goto x
	}
	aQ = *I(p.Add(a, u(g)))
	aR = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto a
w:
	aX = *I(p.Add(a, v(u(l1))+1028))
	aY = *I(p.Add(a, u(f)))
	o = Fn11138(m, c+76, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = Fn46323(m, aX, o, c+91)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto y
	}
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < a5 {
		goto z
	}
	a6 = *I(p.Add(a, u(o)))
	Fn9058(m, a6)
	a = m.M
z:
	if a0 != 0 {
		goto g
	}
	V = 1
	a7 = i(*B(p.Add(a, v(u(c))+91)))
	if a7 != V {
		goto A
	}
	a8 = *I(p.Add(a, u(f)))
	*I(p.Add(a, v(u(c))+32)) = a8
	Fn52178(m, 3650, 0, c+32)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	d = V
	goto b
y:
	a2 = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < a3 {
		goto B
	}
	a4 = *I(p.Add(a, u(o)))
	Fn9058(m, a4)
	a = m.M
B:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
	goto a
A:
	ba = *I(p.Add(a, v(u(c))+92))
	*I(p.Add(a, v(u(c))+92)) = 0
	bb = *I(p.Add(a, v(u(l0))+24))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	bd = *I(p.Add(a, v(u(l0))+32))
	W = Fn22707(m, U, f, bb, bc, ba, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if W == 0 {
		goto g
	}
	A = *J(p.Add(a, v(u(l1))+1440))
	*J(p.Add(a, v(u(l1))+1440)) = A&-524545 | 524288
	X = Fn46324(m, l1, W)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto f
	}
	if X == 0 {
		goto s
	}
	bg = Fn22698(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto f
	}
	bi = *I(p.Add(a, u(f)))
	h = Fn9646(m, c+76, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto f
	}
	Fn22725(m, bg, h)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto C
	}
	goto r
f:
	bp = i(m.ExcTag)
	bB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1440, 8))) = A
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(bB)
		m.ExcPending = 1
	}
	goto a
C:
	bl = i(m.ExcTag)
	bA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bm {
		goto D
	}
	bn = *I(p.Add(a, u(h)))
	bo = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, bn, bo&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(bA)
		m.ExcPending = 1
	}
	goto f
}
func Fn25296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, aw, ax, g, ay, az, R, S, aA, T, aB, t, U, V, w i
	var aC, aD, W, X, aE, aF, Y, Z, aG, aH, aI, aJ, d, aK, aa, l i
	var aL, aM, x, aN, ab, ac, aO, aP, ad, aQ, n, aR, aS, aT, aU, aV i
	var ae, y, aW, aX, z, af, aY, aZ, A, a0, C, a1, a2, ag, a3, a4 i
	var a5, ah, a6, ai, a7, a8, a9, ba, aj, bb, bc, ak, bd, al, be, bf i
	var bg, bh, am, bi, D, an, k, E, bj, bk, bl, bm, ao, bn, bo, bp i
	var bq, e, o, br, bs, q, bt, bu, bv, F, bw, bx, by, bz, bA, bB i
	var bC, bD, G, bE, bF, bG, ap, bH, K, aq, bI, bJ, L, bK, ar, N i
	var r, as, bL, bM, O, P, bN, bO, at, au, bP, bQ, av, s i
	var bR, Q, bS j
	_, _ = bg, bp
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	aw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1695, 1))) = b(aw)
	ax = *I(p.Add(a, u(f)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1716, 4)))
	if ay < 6 {
		d = f
		goto e
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1024, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	switch R + -4 {
	case 0, 3:
		goto l
	case 1, 2:
		d = f
		goto e
	default:
	}
	if 2 <= u(R+-74) {
		d = f
		goto e
	}
l:
	S = *I(p.Add(a, v(u(c))+340))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	T = i(u(aA+31)>>3) & 536870908
	if T == 0 {
		goto m
	}
	aB = *I(p.Add(a, u(S)))
	base.MemoryFill(m, aB, i(255), T)
m:
	t = *I(p.Add(a, v(u(c))+176))
	if t == 0 {
		goto j
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if U == 0 {
		goto j
	}
	V = U
	w = t + 4
n:
	aC = *I(p.Add(a, v(u(c))+344))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(V)), 104, 2))))
	X = aD + i(u(W)>>3)
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	aF = i(j(aE) | j(i(1)<<(uint(W&7)%32)))
	*B(p.Add(a, u(X))) = b(aF)
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if Y != 0 {
		V = Y
		w = w + 4
		goto n
	}
j:
	Z = *I(p.Add(a, v(u(c))+4))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 152, 4)))
	m.T0[aH].(func(*base.Module, i))(m, Z)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *I(p.Add(a, u(l0)))
	d = aJ
e:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4)))
	if aK != 1 {
		goto o
	}
	aa = i(*B(p.Add(a, v(u(c))+1689)))
	if aa&1 == 0 {
		goto p
	}
	l = *I(p.Add(a, v(u(c))+4))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 476, 4)))
	x = m.T0[aM].(func(*base.Module, i, i) i)(m, l, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ab = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 260, 4))) = ab
	if x != 0 {
		goto q
	}
	ac = 2
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 288, 4))) = ac
	if x != 0 {
		n = x
		goto s
	}
t:
	aO = *I(p.Add(a, v(u(c))+4))
	aP = *I(p.Add(a, v(u(c))+56))
	ad = Fn14704(m, aO, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if ad == 134 {
		goto t
	}
	n = ad
s:
	if n == 0 {
		goto u
	}
	if n == 137 {
		goto v
	}
	aR = Fn25295(m, c, n)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	e = aR
c:
	if e == 0 {
		goto w
	}
	o = e
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = 1065353216
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8))) = Q
	*J(p.Add(a, v(u(l1))+24)) = Q
	*J(p.Add(a, u(l1))) = Q
	br = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8964, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 72, 4)))
	if bs == 3 {
		goto x
	}
	q = o
y:
	if 0 < q {
		s = q
		goto g
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(bt)), 472, 1))))
	if bu&1 == 0 {
		s = q
		goto g
	}
w:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4)))
	if F == 0 {
		goto k
	}
	bw = i(*B(p.Add(a, v(u(c))+1690)))
	if bw != 0 {
		goto k
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 132, 4)))
	bS = m.T0[by].(func(*base.Module, i) j)(m, F)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if bS != 0 {
		goto h
	}
	bA = 1
	*B(p.Add(a, v(u(c))+1690)) = b(bA)
	bB = i(*B(p.Add(a, v(u(c))+1689)))
	bC = bB | 32
	*B(p.Add(a, v(u(c))+1689)) = b(bC)
	bD = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 356, 4)))
	if G == 0 {
		goto h
	}
	if G == 0 {
		goto h
	}
	bE = *I(p.Add(a, v(u(c))+236))
	base.MemoryFill(m, bE, i(255), G)
h:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8964, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 72, 4)))
	if bG == 3 {
		goto i
	}
k:
	ap = *I(p.Add(a, u(l0)))
	if ap != 0 {
		goto z
	}
	K = 0
A:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 532, 4)))
	if aq == 0 {
		goto B
	}
	bI = Fn25298(m, g, aq, l0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		goto i
	}
B:
	L = 0
	bK = *I(p.Add(a, u(K)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 344, 4)))
	if ar == L {
		s = L
		goto g
	}
	N = ar
C:
	r = N
D:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1060, 4)))
	if as == 0 {
		goto E
	}
	bL = Fn25298(m, g, as, l0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		goto i
	}
E:
	O = *I(p.Add(a, v(u(r))+524))
	if O == 0 {
		goto F
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 520, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 20, 4)))
	at = 2
	au = *I(p.Add(a, v(u(P))+4))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bN+bO<<(uint(at)%32)+i(u(au)>>6)&67108860)), 0, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP+au&255<<(uint(at)%32))), 0, 4)))
	if bQ == r {
		r = O
		goto D
	}
F:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 212, 4)))
	if av != 0 {
		N = av
		goto C
	}
	s = L
g:
	return s
a:
	return 0
i:
	return 1
o:
	ba = i(*B(p.Add(a, v(u(c))+1697)))
	if ba != 0 {
		k = d
		goto d
	}
	bR = *J(p.Add(a, v(u(c))+104))
	aj = *I(p.Add(a, v(u(d))+52))
	if j(v(bR)>>(uint(base.I64_extend_i32_u(aj))%64))&1 == 0 {
		k = d
		goto d
	}
	bb = i(*B(p.Add(a, v(u(c))+1698)))
	if bb != 0 {
		k = d
		goto d
	}
	bc = *I(p.Add(a, v(u(c))+1716))
	if 4 < bc {
		k = d
		goto d
	}
	ak = 1
	*B(p.Add(a, v(u(c))+1697)) = b(ak)
	bd = i(*B(p.Add(a, v(u(c))+1706)))
	if bd != ak {
		D = d
		an = aj
		goto G
	}
	al = *I(p.Add(a, v(u(c))+4))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 260, 4)))
	bg = m.T0[bf].(func(*base.Module, i, i) i)(m, al, 7)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	am = *I(p.Add(a, u(l0)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 52, 4)))
	D = am
	an = bi
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 112, 4))) = an
	k = D
d:
	E = Fn25297(m, c, k+40)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = i(*B(p.Add(a, v(u(c))+1697)))
	if bk != 1 {
		e = E
		goto c
	}
	bl = 0
	*B(p.Add(a, v(u(c))+1697)) = b(bl)
	bm = i(*B(p.Add(a, v(u(c))+1706)))
	if bm != 1 {
		e = E
		goto c
	}
	ao = *I(p.Add(a, v(u(c))+4))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 260, 4)))
	bp = m.T0[bo].(func(*base.Module, i, i) i)(m, ao, 8)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	e = E
	goto c
b:
	a9 = i(*B(p.Add(a, v(u(c))+1689)))
	e = base.I32_extend8_s(a9<<6) >> 7
	goto c
p:
	if aa&2 != 0 {
		goto b
	}
	a5 = i(*B(p.Add(a, v(u(c))+1688)))
	if a5 != 1 {
		goto b
	}
	ah = 0
	*H(p.Add(a, v(u(c))+1689)) = h(ah)
	a6 = *I(p.Add(a, u(c)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 304, 4)))
	if ai == ah {
		goto b
	}
	a7 = *I(p.Add(a, v(u(c))+56))
	a8 = *I(p.Add(a, v(u(c))+60))
	base.MemoryCopy(m, a7, a8, ai)
	goto b
q:
	ac = ab
	goto r
u:
	a2 = *I(p.Add(a, u(c)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 304, 4)))
	if ag == 0 {
		goto b
	}
	a3 = *I(p.Add(a, v(u(c))+60))
	a4 = *I(p.Add(a, v(u(c))+56))
	base.MemoryCopy(m, a3, a4, ag)
	goto b
v:
	aT = 1
	*B(p.Add(a, v(u(c))+1690)) = b(aT)
	aU = i(*B(p.Add(a, v(u(c))+1689)))
	aV = aU | 32
	*B(p.Add(a, v(u(c))+1689)) = b(aV)
	ae = *I(p.Add(a, u(c)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 356, 4)))
	if y == 0 {
		z = ae
		goto H
	}
	if y == 0 {
		goto I
	}
	aW = *I(p.Add(a, v(u(c))+236))
	base.MemoryFill(m, aW, i(255), y)
I:
	aX = *I(p.Add(a, u(c)))
	z = aX
H:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 304, 4)))
	if af == 0 {
		goto J
	}
	aY = *I(p.Add(a, v(u(c))+56))
	aZ = *I(p.Add(a, v(u(z))+128))
	base.MemoryCopy(m, aY, aZ, af)
J:
	A = -1
	a0 = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 356, 4)))
	if C == 0 {
		o = A
		goto f
	}
	if C == 0 {
		o = A
		goto f
	}
	a1 = *I(p.Add(a, v(u(c))+236))
	base.MemoryFill(m, a1, i(255), C)
	o = A
	goto f
x:
	q = 1
	goto y
z:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	K = bH
	goto A
}
func Fn25420(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, aj, c, q, F, G, K, r, ak, al, am, s, t, f, w, L i
	var N, g, an, ao, O, ap, P, aq, ar, as, at, au, av, aw, ax, Q i
	var ay, az, aA, aB, R, aC, aD, aE, aF, S, aG, aH, aI, aJ, T, aK i
	var aL, aM, aN, aO, U, aP, aQ, D, aR, aS, aT, aU, aV, aW, aX, aY i
	var V, aZ, a0, a1, l, a2, a3, a4, W, a5, a6, E, a7, X, a8, a9 i
	var ba, Y, bb, bc, Z, bd, aa, be, bf, x, bg, bh, bi, n, y, bj i
	var bk, ab, bl, bm, ac, bn, bo, bp, e, d, bq, br, bs, bt, z, bu i
	var bv, ad, ae, af, bw, bx, by, bz, bA, ag, ah, bB, bC, A, bD i
	var C, ai, bE, bF, bG j
	_, _, _ = au, aW, a8
	o = 0
	aj = m.G0
	c = aj - 80
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5884, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	if F == 3 {
		s = o
		t = o
		f = o
		w = o
		goto c
	}
	G = *I(p.Add(a, v(u(l1))+12))
	K = *I(p.Add(a, v(u(q))+8))
	if G != K {
		goto h
	}
	r = 0
	s = r
	t = r
	f = r
	w = r
c:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	N = *I(p.Add(a, v(u(l0))+32))
	if L == N {
		goto i
	}
	g = N
j:
	if g == L {
		goto d
	}
	an = *I(p.Add(a, v(u(l0))+28))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	O = 2
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(an+ao<<(uint(O)%32)+i(u(g)>>6)&67108860)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(ap+g&255<<(uint(O)%32))), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 280, 4)))
	as = m.T0[ar].(func(*base.Module, i) i)(m, P)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = as
	au = Fn12334(m, l0+176, c+12)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	g = g + 1
	goto j
h:
	*I(p.Add(a, v(u(l1))+12)) = K
	ak = *I(p.Add(a, v(u(l1))+8))
	al = *I(p.Add(a, v(u(q))+4))
	*I(p.Add(a, v(u(l1))+8)) = al
	am = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = F
	s = am
	t = G
	f = q
	w = ak
	goto c
b:
	if f == 0 {
		goto k
	}
	bG = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = bG
	bD = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = bD
	*I(p.Add(a, v(u(l1))+8)) = w
	*I(p.Add(a, v(u(l1))+20)) = s
	*I(p.Add(a, v(u(l1))+12)) = t
k:
	m.G0 = c + 80
	return A
e:
	A = 1
	goto b
a:
	bB = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if f == 0 {
		goto l
	}
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = bF
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = bC
	*I(p.Add(a, v(u(l1))+8)) = w
	*I(p.Add(a, v(u(l1))+20)) = s
	*I(p.Add(a, v(u(l1))+12)) = t
l:
	{
		m.ExcTag = u(bB)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
	return 0
d:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	if aZ != 0 {
		Y = V
		goto f
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	a1 = *I(p.Add(a, v(u(l0))+180))
	l = a1
m:
	if l == a0 {
		goto n
	}
	a2 = *I(p.Add(a, v(u(l0))+172))
	a3 = *I(p.Add(a, v(u(l0))+176))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	W = 2
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a3+a4<<(uint(W)%32)+i(u(l)>>6)&67108860)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5+l&255<<(uint(W)%32))), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 140, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = E
	if E != 0 {
		goto o
	}
	X = 0
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = X
	a8 = Fn24266(m, a2, c+12)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	l = l + 1
	goto m
i:
	aw = *I(p.Add(a, v(u(l0))+16))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 68, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 132, 4)))
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = C
	*I(p.Add(a, v(u(c))+52)) = 10830916
	*J(p.Add(a, v(u(c))+40)) = C
	*I(p.Add(a, v(u(c))+36)) = 10830796
	*I(p.Add(a, v(u(c))+32)) = 0
	*I(p.Add(a, v(u(c))+28)) = 10830876
	*I(p.Add(a, v(u(c))+12)) = 10830836
	Fn28153(m, c+12, Q)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn28153(m, c+12, Q)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
q:
	aA = *I(p.Add(a, v(u(c))+16))
	aB = *I(p.Add(a, v(u(c))+24))
	if aA != aB {
		goto r
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 16, 4)))
	aE = m.T0[aD].(func(*base.Module, i) i)(m, R)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto d
	}
r:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 28, 4)))
	aI = m.T0[aH].(func(*base.Module, i) i)(m, S)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto s
	}
	T = *I(p.Add(a, v(u(c))+76))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 28, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, T)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 8, 4)))
	if aO&-2 == 2 {
		goto t
	}
s:
	U = *I(p.Add(a, v(u(c))+76))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 24, 4)))
	D = m.T0[aQ].(func(*base.Module, i, i) i)(m, U, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if D == 0 {
		goto e
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 280, 4)))
	aU = m.T0[aT].(func(*base.Module, i) i)(m, D)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = aU
	aW = Fn12334(m, l0+176, c+8)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
t:
	Fn28154(m, c+12)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto q
f:
	bb = Fn27486(m, Y, l0+176, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Z = 1
	if bb != 0 {
		A = Z
		goto b
	}
	bd = *I(p.Add(a, v(u(l0))+168))
	aa = *I(p.Add(a, v(u(l0))+172))
	*I(p.Add(a, base.MemoryEA(m, v(u(bd)), 152, 4))) = aa
	be = *I(p.Add(a, v(u(l1))+v(k[7])))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	x = Fn13858(m, be, bf<<3)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if x == 0 {
		A = Z
		goto b
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	bi = *I(p.Add(a, v(u(l0))+180))
	n = bi
	y = 0
u:
	if n == bh {
		goto v
	}
	bj = *I(p.Add(a, v(u(l0))+176))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	ab = 2
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bj+bk<<(uint(ab)%32)+i(u(n)>>6)&67108860)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl+n&255<<(uint(ab)%32))), 0, 4)))
	ac = Fn9798(m, 224)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if ac == 0 {
		goto e
	}
	bo = *I(p.Add(a, v(u(l1))+1024))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 76, 4)))
	e = 0
	d = Fn13123(m, ac, bp+256, e, e, e)
	a = m.M
	ai = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 152, 8))) = ai
	*I(p.Add(a, u(d))) = 9921212
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 208, 2))) = h(e)
	*I(p.Add(a, v(u(d))+204)) = e
	*B(p.Add(a, v(u(d))+200)) = b(e)
	*I(p.Add(a, v(u(d))+196)) = e
	bq = 65535
	*H(p.Add(a, v(u(d))+192)) = h(bq)
	*I(p.Add(a, v(u(d))+188)) = e
	*B(p.Add(a, v(u(d))+184)) = b(e)
	*I(p.Add(a, v(u(d))+180)) = e
	*J(p.Add(a, v(u(d))+172)) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(d+160)), 0, 8))) = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(d+168)), 0, 4))) = e
	*I(p.Add(a, v(u(d))+48)) = 2
	br = m.G1
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br+384)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 1024, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 76, 4)))
	if z == 0 {
		goto g
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 384, 4)))
	if u(bu+-15) < 2 {
		goto g
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 400, 4)))
	*I(p.Add(a, v(u(z))+400)) = bv + 1
g:
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 220, 1))) = b(ad)
	*I(p.Add(a, v(u(d))+216)) = ad
	*I(p.Add(a, v(u(d))+212)) = bm
	*I(p.Add(a, u(d))) = 9932148
	ae = y << 3
	af = x + ae
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = d
	bw = *I(p.Add(a, v(u(l0))+16))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 68, 4)))
	*I(p.Add(a, v(u(d))+128)) = bx + 256
	by = *I(p.Add(a, v(u(l0))+172))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 4, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz+ae)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4))) = bA
	ag = 1
	n = n + ag
	y = y + ag
	goto u
n:
	ba = *I(p.Add(a, v(u(l0))+172))
	Y = ba
	goto f
o:
	a7 = Fn9478(m, E)
	a = m.M
	X = a7
	goto p
v:
	ah = *I(p.Add(a, v(u(l0))+168))
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 176, 4))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 180, 4))) = x + y<<3
	A = 0
	goto b
}
func Fn26995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, V, c, x, W, d, X, Y, Z, y, z, aa, e, ab, ac, h i
	var ad, ae, l, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar i
	var as, at, au, A, av, aw, C, ax, D, ay, az, aA, n, aB, aC, o i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, E, q, aQ i
	var aR, aS, aT, F, aU, aV, f, r, G, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, H, K, a8, L, s, N, a9, ba, bb, bc, bd i
	var be, bf, g, O, P, bg, Q, t, R i
	var T, bh, bi, bj, bk, bl, bm, bn, bo j
	_, _, _, _ = a5, a9, bb, bd
	w = 0
	V = m.G0
	c = V - 128
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c+116)), 0, 1))) = b(w)
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 8))) = T
	*J(p.Add(a, v(u(c))+100)) = 35184372097024
	x = 18399584
	*I(p.Add(a, v(u(c))+96)) = x
	*I(p.Add(a, v(u(c))+92)) = x
	*I(p.Add(a, v(u(c))+88)) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = 4192
	W = *I(p.Add(a, base.MemoryEA(m, 0, 17901712, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = W
	*J(p.Add(a, v(u(c))+80)) = T
	d = l1
m:
	if d == 0 {
		goto n
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 536, 4)))
	if X == 2 {
		goto b
	}
	Y = *I(p.Add(a, v(u(d))+172))
	if Y != 0 {
		goto b
	}
	Z = *I(p.Add(a, v(u(d))+156))
	if Z != 0 {
		goto b
	}
	y = *I(p.Add(a, v(u(d))+100))
	if y == 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if z == 0 {
		goto b
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 332, 4)))
	if aa != 0 {
		goto i
	}
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, v(u(c))+32)) = e
	base.MemoryFill(m, c+36, i(0), i(40))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 4)))
	*I(p.Add(a, v(u(c))+76)) = ab
	*I(p.Add(a, v(u(e))+184)) = c + 32
	*I(p.Add(a, v(u(c))+28)) = 0
	ac = *I(p.Add(a, v(u(d))+12))
	h = Fn11138(m, c+16, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(d))+16))
	l = Fn11138(m, c+4, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto j
	}
	ag = Fn46839(m, e, h, l, c+28)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto o
	}
	ar = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < ar {
		goto p
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, as)
	a = m.M
p:
	at = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < at {
		goto q
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9058(m, au)
	a = m.M
q:
	if ag != 0 {
		goto c
	}
	A = *I(p.Add(a, v(u(c))+28))
	if A != 0 {
		q = A
		goto r
	}
	av = *I(p.Add(a, v(u(d))+12))
	aw = *I(p.Add(a, k[8]))
	if aw == 2 {
		goto s
	}
	C = 16
t:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(d+C)), 0, 4)))
	D = Fn14757(m, l0, av, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if 0 < D {
		goto c
	}
	if D != 0 {
		goto u
	}
	az = *I(p.Add(a, v(u(l0))+1028))
	aA = *I(p.Add(a, v(u(d))+12))
	n = Fn11138(m, c+16, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, v(u(d))+16))
	o = Fn11138(m, c+4, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto k
	}
	aE = Fn46839(m, az, n, o, c+28)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto v
	}
	aM = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < aM {
		goto w
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9058(m, aN)
	a = m.M
w:
	aO = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < aO {
		goto x
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9058(m, aP)
	a = m.M
x:
	if aE != 0 {
		goto c
	}
u:
	E = *I(p.Add(a, v(u(c))+28))
	if E == 0 {
		goto d
	}
	q = E
r:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 92, 4)))
	aS = m.T0[aR].(func(*base.Module, i) i)(m, q)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 1 {
		goto d
	}
	F = *I(p.Add(a, v(u(c))+28))
	if F != 0 {
		goto y
	}
	f = 0
z:
	r = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = c + 88
	G = 0
	aW = Fn26996(m, l0, f, G, 10, c+80, G)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto e
	}
	if aW != 0 {
		goto l
	}
	aY = Fn26997(m, l0, f, 10, c+80)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto e
	}
	if aY != 0 {
		goto l
	}
	a0 = *I(p.Add(a, v(u(d))+12))
	a1 = Fn26998(m, l0, a0, f, c+80)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto e
	}
	if a1 == 0 {
		goto A
	}
l:
	*I(p.Add(a, v(u(l0))+12)) = r
	bb = Fn46843(m, c+32)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto f
	}
	g = 1
g:
	O = *I(p.Add(a, v(u(c))+88))
	if O == 0 {
		goto B
	}
	P = 0
	*I(p.Add(a, v(u(c))+88)) = P
	bg = *I(p.Add(a, v(u(c))+104))
	*I(p.Add(a, v(u(c))+100)) = bg
	*I(p.Add(a, v(u(c))+112)) = P
	Q = 18399584
	*I(p.Add(a, v(u(c))+96)) = Q
	*I(p.Add(a, v(u(c))+92)) = Q
	t = O
C:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn9058(m, t)
	a = m.M
	if R != 0 {
		t = R
		goto C
	}
B:
	m.G0 = c + 128
	return g
i:
	bf = *I(p.Add(a, u(d)))
	d = bf
	goto m
d:
	bd = Fn46843(m, c+32)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto f
	}
	goto i
A:
	*I(p.Add(a, v(u(l0))+12)) = r
	goto d
c:
	a9 = Fn46843(m, c+32)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto f
	}
	g = 1
	goto g
h:
	a7 = i(m.ExcTag)
	bo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	if H == 0 {
		goto D
	}
	K = 0
	*I(p.Add(a, v(u(c))+88)) = K
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	*I(p.Add(a, v(u(c))+100)) = a8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = K
	L = 18399584
	*I(p.Add(a, v(u(c))+96)) = L
	*I(p.Add(a, v(u(c))+92)) = L
	s = H
E:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9058(m, s)
	a = m.M
	if N != 0 {
		s = N
		goto E
	}
D:
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(bo)
		m.ExcPending = 1
	}
f:
	return 0
a:
	a4 = i(m.ExcTag)
	bn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a5 = Fn46843(m, c+32)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto h
	}
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bn)
		m.ExcPending = 1
	}
	goto h
n:
	ao = *I(p.Add(a, v(u(c))+84))
	if ao == 0 {
		goto F
	}
	bj = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4))))
	ap = Fn15020(m, l0+776, c+80, bj)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto h
	}
	if ap != 0 {
		g = 1
		goto g
	}
F:
	g = 0
	goto g
j:
	al = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < am {
		goto G
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9058(m, an)
	a = m.M
G:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto a
o:
	ai = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < aj {
		goto H
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, ak)
	a = m.M
H:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto j
s:
	C = 20
	goto t
k:
	aJ = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < aK {
		goto I
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9058(m, aL)
	a = m.M
I:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto a
v:
	aG = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < aH {
		goto J
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9058(m, aI)
	a = m.M
J:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
	goto k
y:
	aU = Fn8999(m, F, 10282704, 10282752, -1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	f = aU
	goto z
e:
	a3 = i(m.ExcTag)
	bm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = r
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(bm)
		m.ExcPending = 1
	}
	goto a
}
func Fn27116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var aX, aY, c, Z, aZ, a0, a1, a2, aa, a3, a4, a5, a6, t, ab, ac i
	var a7, a8, a9, ad, ba, bb, bc, bd, w, ae, af, be, bf, bg, ag, bh i
	var bi, bj, bk, ah, bl, bm, N, bn, ai, aj, s, g, O, D, ak, bo i
	var bp, al, bq, br, P, bs, bt, bu, am, x, an, ao, bv, ap, bw, bx i
	var by, bz, bA, d, bB, j, bC, l, aq, ar, bD, E, y, as, at, au i
	var bE, bF, bG, bH, av, Q, bI, bJ, bK, bL, bM, aw, bN, bO, R, bP i
	var bQ, bR, ax, ay, az, aA, aB, bS, T, aC, bT, z, F, U, aD, aE i
	var aF, aG, V, bU, bV, e, bW, n, aH, o, aI, aJ, bX, G, A, aK i
	var aL, aM, bY, bZ, b0, b1, aN, W, b2, b3, f, b4, q, b5, r, aO i
	var aP, b6, K, C, aQ, aR, aS, b7, b8, b9, ca, aT, X, cb, aU, L i
	var cc, aV, aW, Y i
	_, _, _, _ = bc, bj, by, cc
	aX = 0
	aY = m.G0
	c = aY - 848
	m.G0 = c
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 112, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 32, 4)))
	a1 = m.T0[a0].(func(*base.Module, i, i, i) i)(m, Z, l2, l6)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	aa = *I(p.Add(a, k[9]))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 112, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 32, 4)))
	a5 = m.T0[a4].(func(*base.Module, i, i, i) i)(m, aa, l1, l5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	t = aX
h:
	ab = c + 640 + t
	if t == 192 {
		goto i
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+t)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))) = b(ac)
	if ac != 0 {
		t = t + 1
		goto h
	}
j:
	a8 = 0
	a9 = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if a9 != 2 {
		goto k
	}
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 108, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 48, 4)))
	bc = m.T0[bb].(func(*base.Module, i, i) i)(m, ad, c+640)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
k:
	w = a8
l:
	ae = c + 432 + w
	if w == 192 {
		goto m
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6+w)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))) = b(af)
	if af != 0 {
		w = w + 1
		goto l
	}
n:
	bf = 0
	bg = *I(p.Add(a, k[8]))
	if bg == 1 {
		goto o
	}
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 108, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 48, 4)))
	bj = m.T0[bi].(func(*base.Module, i, i) i)(m, ag, c+432)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
o:
	ah = Fn9478(m, c+640)
	a = m.M
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 316, 4)))
	N = m.T0[bm].(func(*base.Module, i) i)(m, l3)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if ai == aj {
		Y = bf
		goto c
	}
	s = l7 + 4
	g = ai
p:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	D = O + 32
	if O != 0 {
		goto q
	}
	ak = 0
r:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 32, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo+-48)), 0, 4)))
	al = ak + bp
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 20, 4)))
	P = m.T0[br].(func(*base.Module, i) i)(m, al)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(P)), 11, 1))))
	if bu < 0 {
		goto s
	}
	am = P
t:
	x = 0
u:
	an = c + 224 + x
	if x == 192 {
		goto v
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(am+x)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))) = b(ao)
	if ao != 0 {
		x = x + 1
		goto u
	}
w:
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 108, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 48, 4)))
	by = m.T0[bx].(func(*base.Module, i, i) i)(m, ap, c+224)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = Fn16235(m, 424, bA, 9685386)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 416, 8))) = 0
	base.MemoryFill(m, d, i(0), i(413))
	j = d + 20
	bC = 16
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 6, 1))) = b(bC)
	l = 0
x:
	aq = j + l
	if l == 192 {
		goto y
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aq+7)), 0, 1))) = b(ar)
	if ar != 0 {
		l = l + 1
		goto x
	}
z:
	*H(p.Add(a, v(u(j))+2)) = h(l)
	E = 0
	y = l + 8
A:
	as = j + y
	if E == 192 {
		goto B
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+224+E)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))) = b(at)
	au = 1
	if at != 0 {
		E = E + au
		y = y + au
		goto A
	}
C:
	bF = y + -5
	*H(p.Add(a, u(j))) = h(bF)
	bG = i(*H(p.Add(a, v(u(j))+2)))
	bH = y - bG + -8
	*H(p.Add(a, v(u(j))+4)) = h(bH)
	*I(p.Add(a, v(u(d))+420)) = 13505
	*I(p.Add(a, v(u(d))+416)) = 515174
	av = 0
	*I(p.Add(a, v(u(d))+16)) = av
	*J(p.Add(a, u(d))) = 10
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, v(u(d))+8)) = Q
	if Q == av {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4))) = d + 8
D:
	*I(p.Add(a, v(u(d))+12)) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 4, 4))) = d
	bI = *I(p.Add(a, u(l7)))
	*I(p.Add(a, u(l7))) = bI + 1
	if a1 == 0 {
		goto d
	}
	bJ = Fn46362(m, c+640, ah, l4, D)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		goto d
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL+-48)), 0, 4)))
	aw = D + bM
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 20, 4)))
	R = m.T0[bO].(func(*base.Module, i) i)(m, aw)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bR = i(*S(p.Add(a, base.MemoryEA(m, v(u(R)), 11, 1))))
	ax = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = ax
	if bR < ax {
		goto E
	}
	ay = R
F:
	*I(p.Add(a, u(c))) = ay + ah
	az = 16
	aA = c + az
	aB = c + 432
	bS = m.G0
	T = bS - az
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4))) = c
	if aB == 0 {
		V = aA
		goto e
	}
	aC = c + 208
	bT = *I(p.Add(a, v(u(T))+12))
	z = aA
	F = aB
	U = bT
f:
	if z != aC {
		goto G
	}
	V = aC
e:
	bU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(bU)
	bV = *I(p.Add(a, v(u(l0))+12))
	e = Fn16235(m, 424, bV, 9685386)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 416, 8))) = 0
	base.MemoryFill(m, e, i(0), i(413))
	n = e + 20
	aH = 16
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 6, 1))) = b(aH)
	o = 0
H:
	aI = n + o
	if o == 192 {
		goto I
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5+o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aI+7)), 0, 1))) = b(aJ)
	if aJ != 0 {
		o = o + 1
		goto H
	}
J:
	*H(p.Add(a, v(u(n))+2)) = h(o)
	G = 0
	A = o + 8
K:
	aK = n + A
	if G == 192 {
		goto L
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+aH+G)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))) = b(aL)
	aM = 1
	if aL != 0 {
		G = G + aM
		A = A + aM
		goto K
	}
M:
	bZ = A + -5
	*H(p.Add(a, u(n))) = h(bZ)
	b0 = i(*H(p.Add(a, v(u(n))+2)))
	b1 = A - b0 + -8
	*H(p.Add(a, v(u(n))+4)) = h(b1)
	*I(p.Add(a, v(u(e))+420)) = 13526
	*I(p.Add(a, v(u(e))+416)) = 515174
	aN = 0
	*I(p.Add(a, v(u(e))+16)) = aN
	*J(p.Add(a, u(e))) = 10
	W = *I(p.Add(a, u(s)))
	*I(p.Add(a, v(u(e))+8)) = W
	if W == aN {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4))) = e + 8
N:
	*I(p.Add(a, v(u(e))+12)) = s
	*I(p.Add(a, v(u(l7))+4)) = e
	b2 = *I(p.Add(a, u(l7)))
	*I(p.Add(a, u(l7))) = b2 + 1
g:
	aU = g + 4
	L = *I(p.Add(a, v(u(N))+4))
	cc = base.B2i32(g == L)
	if g == L {
		goto O
	}
	aV = aU
P:
	if g == L {
		goto Q
	}
	aW = aU
R:
	if aW != aj {
		g = aV
		goto p
	}
	Y = 0
c:
	m.G0 = c + 848
	return Y
a:
	return 0
i:
	a7 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))) = b(a7)
	goto j
m:
	be = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))) = b(be)
	goto n
b:
	Y = 1
	goto c
q:
	ak = D
	goto r
s:
	am = bt
	goto t
v:
	bv = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))) = b(bv)
	goto w
y:
	bD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aq+7)), 0, 1))) = b(bD)
	goto z
B:
	bE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))) = b(bE)
	goto C
d:
	if a5 == 0 {
		goto g
	}
	b3 = *I(p.Add(a, v(u(l0))+12))
	f = Fn16235(m, 424, b3, 9685386)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 416, 8))) = 0
	base.MemoryFill(m, f, i(0), i(413))
	q = f + 20
	b5 = 16
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 6, 1))) = b(b5)
	r = 0
S:
	aO = q + r
	if r == 192 {
		goto T
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5+r)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aO+7)), 0, 1))) = b(aP)
	if aP != 0 {
		r = r + 1
		goto S
	}
U:
	*H(p.Add(a, v(u(q))+2)) = h(r)
	K = 0
	C = r + 8
V:
	aQ = q + C
	if K == 192 {
		goto W
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+224+K)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 1))) = b(aR)
	aS = 1
	if aR != 0 {
		K = K + aS
		C = C + aS
		goto V
	}
X:
	b8 = C + -5
	*H(p.Add(a, u(q))) = h(b8)
	b9 = i(*H(p.Add(a, v(u(q))+2)))
	ca = C - b9 + -8
	*H(p.Add(a, v(u(q))+4)) = h(ca)
	*I(p.Add(a, v(u(f))+420)) = 13534
	*I(p.Add(a, v(u(f))+416)) = 515174
	aT = 0
	*I(p.Add(a, v(u(f))+16)) = aT
	*J(p.Add(a, u(f))) = 10
	X = *I(p.Add(a, u(s)))
	*I(p.Add(a, v(u(f))+8)) = X
	if X == aT {
		goto Y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4))) = f + 8
Y:
	*I(p.Add(a, v(u(f))+12)) = s
	*I(p.Add(a, v(u(l7))+4)) = f
	cb = *I(p.Add(a, u(l7)))
	*I(p.Add(a, u(l7))) = cb + 1
	goto g
E:
	ay = bQ
	goto F
Z:
	V = z
	goto e
G:
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(aD)
	if aD != 0 {
		aE = 1
		z = z + aE
		F = F + aE
		goto f
	}
	aF = U + 4
	*I(p.Add(a, v(u(T))+12)) = aF
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if aG != 0 {
		F = aG
		U = aF
		goto f
	}
	goto Z
I:
	bX = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aI+7)), 0, 1))) = b(bX)
	goto J
L:
	bY = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))) = b(bY)
	goto M
T:
	b6 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aO+7)), 0, 1))) = b(b6)
	goto U
W:
	b7 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 1))) = b(b7)
	goto X
O:
	aV = g
	goto P
Q:
	aW = L
	goto R
}
func Fn27576(m *base.Module, l0 int32) int32 {
	a := m.M
	var at, b, f, au, c, av, aw, r, Z, ax, s, aa, ay, t, ab, g i
	var ac, w, ad, x, az, y, z, aA, A, C, aB, aC, aD, aE, aF, h i
	var aG, d, aH, aI, D, ae, aJ, E, af, aK, F, ag, l, ah, G, ai i
	var H, aL, K, L, aM, N, O, aN, aO, aP, aQ, aR, aj, aS, aT, P i
	var n, aU, aV, aW, aX, aY, aZ, ak, al, a0, a1, am, an, a2, a3, a4 i
	var a5, e, a6, a7, Q, ao, a8, R, ap, a9, S, aq, o, ar, T, as i
	var U, ba, V, W, bb, X, Y, bc, bd, be, bf, bg, bh, bi, bj, bk i
	var bl, bm, bn, bo, bp, bq, br, bs, bt, q i
	var bu, bv, bw j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = aB, aE, aN, aQ, aS, aV, aX, bc, bf, bh, bm, bo, bq, bs
	at = m.G0
	b = at - 32
	m.G0 = b
	f = Fn52189(m, l0, 67108864, 16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if f != 0 {
		goto g
	}
	c = Fn9626(m, b+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = 0
	Z = Fn64572(m, aw, 65536, r, r)
	a = m.M
	if Z == r {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = 1
h:
	ax = *I(p.Add(a, u(c)))
	s = 0
	aa = Fn64572(m, ax, 2, s, s)
	a = m.M
	if aa == s {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = 10180
i:
	ay = *I(p.Add(a, u(c)))
	t = 0
	ab = Fn64572(m, ay, 128, t, t)
	a = m.M
	if ab == t {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = 324
j:
	g = 37
k:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[10]))), 0, 1))))
	if ac == 47 {
		goto d
	}
	if ac == 92 {
		goto d
	}
	w = -1
	ad = g + w
	if ad != w {
		g = ad
		goto k
	}
	x = w
l:
	az = *I(p.Add(a, u(c)))
	y = 0
	z = Fn64572(m, az, 64, y, y)
	a = m.M
	if z == y {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 36 - x
	*I(p.Add(a, u(z))) = x + 512910
m:
	aA = *I(p.Add(a, u(c)))
	A = 0
	C = Fn64572(m, aA, 256, A, A)
	a = m.M
	if C == A {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 10
	*I(p.Add(a, u(C))) = 1466707
n:
	aB = Fn9627(m, c, 10180, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto o
	}
	bs = Fn9629(m, c)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	q = 1
b:
	m.G0 = b + 32
	return q
g:
	h = Fn1259(m, 9376888)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if h != 0 {
		goto p
	}
	d = Fn9626(m, b+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	D = 0
	ae = Fn64572(m, aI, 65536, D, D)
	a = m.M
	if ae == D {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = 1
q:
	aJ = *I(p.Add(a, u(d)))
	E = 0
	af = Fn64572(m, aJ, 2, E, E)
	a = m.M
	if af == E {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = 13182
r:
	aK = *I(p.Add(a, u(d)))
	F = 0
	ag = Fn64572(m, aK, 128, F, F)
	a = m.M
	if ag == F {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8))) = 330
s:
	l = 37
t:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[10]))), 0, 1))))
	if ah == 47 {
		goto e
	}
	if ah == 92 {
		goto e
	}
	G = -1
	ai = l + G
	if ai != G {
		l = ai
		goto t
	}
	H = G
u:
	aL = *I(p.Add(a, u(d)))
	K = 0
	L = Fn64572(m, aL, 64, K, K)
	a = m.M
	if L == K {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = 36 - H
	*I(p.Add(a, u(L))) = H + 512910
v:
	aM = *I(p.Add(a, u(d)))
	N = 0
	O = Fn64572(m, aM, 256, N, N)
	a = m.M
	if O == N {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = 10
	*I(p.Add(a, u(O))) = 1466707
w:
	aN = Fn9627(m, d, 13182, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto x
	}
	bo = Fn9629(m, d)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = Fn52191(m, f, 0)
	a = m.M
	br = m.ExcPending
	if br == 0 {
		q = 1
		goto b
	}
a:
	return 0
d:
	x = g
	goto l
o:
	aD = i(m.ExcTag)
	bu = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
	goto a
p:
	aj = 0
	aS = Fn1277(m, h, 106, aj, f)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	P = 0
	n = Fn4237(m, h, P, P, P)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn1260(m, h)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if n != 0 {
		goto y
	}
	aX = Fn52191(m, f, 16)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	q = aj
	goto b
e:
	H = l
	goto u
x:
	aP = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aQ = Fn9629(m, d)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	goto a
y:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4)))
	ak = 0
	al = Fn5412(m, aZ, ak, ak)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	am = 0
	an = Fn5412(m, a1, am, am)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn9471(m, al, an)
	a = m.M
	if a3 != 0 {
		goto c
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818900, 1))))
	if a4&1 != 0 {
		goto c
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, 0, 17903320, 1))))
	if a5&1 != 0 {
		goto c
	}
	e = Fn9626(m, b+16)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = 0
	ao = Fn64572(m, a7, 65536, Q, Q)
	a = m.M
	if ao == Q {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = 2
z:
	a8 = *I(p.Add(a, u(e)))
	R = 0
	ap = Fn64572(m, a8, 2, R, R)
	a = m.M
	if ap == R {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = 10068
A:
	a9 = *I(p.Add(a, u(e)))
	S = 0
	aq = Fn64572(m, a9, 128, S, S)
	a = m.M
	if aq == S {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = 350
B:
	o = 37
C:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[10]))), 0, 1))))
	if ar == 47 {
		goto f
	}
	if ar == 92 {
		goto f
	}
	T = -1
	as = o + T
	if as != T {
		o = as
		goto C
	}
	U = T
D:
	ba = *I(p.Add(a, u(e)))
	V = 0
	W = Fn64572(m, ba, 64, V, V)
	a = m.M
	if W == V {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = 36 - U
	*I(p.Add(a, u(W))) = U + 512910
E:
	bb = *I(p.Add(a, u(e)))
	X = 0
	Y = Fn64572(m, bb, 256, X, X)
	a = m.M
	if Y == X {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = 10
	*I(p.Add(a, u(Y))) = 1466707
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l0
	bc = Fn9627(m, e, 10068, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto G
	}
	bh = Fn9629(m, e)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
c:
	Fn3734(m, al, 512909, 353)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn3734(m, an, 512909, 354)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn5659(m, n)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn52191(m, f, 16)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	q = 0
	goto b
f:
	U = o
	goto D
G:
	be = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bf = Fn9629(m, e)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
	goto a
}
func Fn28696(m *base.Module, l0 int32) int32 {
	a := m.M
	var ay, c, S, az, o, T, U, aA, V, W, aB, aC, X, aD, aE, x i
	var Y, Z, aF, g, aa, ab, ac, aG, y, ad, q, aH, n, e, ae, aI i
	var aJ, aK, aL, aM, f, aN, af, ag, ah, aO, aP, ai, aj, ak, s, aQ i
	var aR, d, al, am, aS, an, t, b, ao, aT, aU, z, A, aV, aW, ap i
	var aX, aY, C, D, E, aZ, a0, w, a1, a2, a3, a4, a5, a6, a7, aq i
	var ar, a8, F, G, a9, ba, K, bb, bc, bd, be, bf, L, bg, bh, bi i
	var bj, bk, bl, bm, bn, bo, as, bp, at, bq, br, bs, N, bt, bu, bv i
	var bw, bx, l, au, av, aw, by, O, ax, r, P, Q i
	var R j
	_, _ = a3, a4
	ay = m.G0
	c = ay - 32
	m.G0 = c
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	if S != 0 {
		goto q
	}
	o = 0
r:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 896, 4)))
	if T != 0 {
		V = T
		goto s
	}
	U = Fn28607(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+896)) = U
	V = U
s:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 56, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	switch aB {
	case 0:
		goto t
	case 1:
		goto e
	case 2:
		goto u
	default:
	}
f:
	*I(p.Add(a, v(u(l0))+848)) = 1
	r = 0
c:
	*I(p.Add(a, v(u(o))+24)) = 0
	P = r
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 20, 4))) = 0
	*J(p.Add(a, v(u(W))+12)) = 0
	Q = P
h:
	m.G0 = c + 32
	return Q
q:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	o = az
	goto r
a:
	return 0
i:
	Q = 1
	goto h
v:
	*I(p.Add(a, v(u(l0))+648)) = 0
	goto f
w:
	*I(p.Add(a, v(u(l0))+648)) = 0
	r = 2
	goto c
j:
	aQ = *I(p.Add(a, v(u(l0))+696))
	Fn28629(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+652))
	al = *I(p.Add(a, v(u(l0))+896))
	if al != 0 {
		an = al
		goto x
	}
	am = Fn28607(m, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+896)) = am
	an = am
x:
	if aQ&512 != 0 {
		goto y
	}
	t = 5
z:
	*I(p.Add(a, v(u(l0))+648)) = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 56, 4)))
	ao = b + 24
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if aT != 0 {
		goto A
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	z = *I(p.Add(a, v(u(d))+4))
	A = (t<<2 + 7) & 56
	if u(aU-z) < u(A) {
		goto B
	}
	*I(p.Add(a, v(u(d))+4)) = z + A
	ap = z
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = ap
A:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if aX != 0 {
		goto k
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	C = *I(p.Add(a, v(u(d))+4))
	D = s * 84
	E = (D + 7) & -8
	if u(aY-C) < u(E) {
		goto D
	}
	*I(p.Add(a, v(u(d))+4)) = C + E
	w = C
E:
	*I(p.Add(a, v(u(b))+28)) = w
	if w == 0 {
		goto F
	}
	if D == 0 {
		goto G
	}
	base.MemoryFill(m, w, i(0), D)
G:
	a1 = *I(p.Add(a, v(u(b))+28))
	if a1 != 0 {
		goto k
	}
F:
	*I(p.Add(a, v(u(l0))+80)) = 2008
	a2 = *I(p.Add(a, base.MemoryEA(m, 0, 14841856, 4)))
	a3 = Fn9465(m, l0+85, a2)
	a = m.M
	a4 = 0
	a5 = i(*H(p.Add(a, k[11])))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+601)), 0, 2))) = h(a5)
	a6 = *I(p.Add(a, k[12]))
	*I(p.Add(a, v(u(l0))+597)) = a6
b:
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = R
	bx = *I(p.Add(a, v(u(l0))+648))
	if bx != 0 {
		goto f
	}
	l = *I(p.Add(a, v(u(l0))+652))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if au == 0 {
		goto H
	}
	av = 0
	*I(p.Add(a, u(l))) = av
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4))) = av
	aw = 18399584
	*I(p.Add(a, v(u(l))+8)) = aw
	*I(p.Add(a, v(u(l))+4)) = aw
	by = *I(p.Add(a, v(u(l))+16))
	*I(p.Add(a, v(u(l))+12)) = by
	O = au
I:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Fn9058(m, O)
	a = m.M
	if ax != 0 {
		O = ax
		goto I
	}
H:
	r = 2
	goto c
J:
	*I(p.Add(a, v(u(l0))+852)) = 1
	s = f
	goto j
l:
	switch aj {
	case 0:
		goto v
	case 1:
		s = ak
		goto j
	default:
		goto w
	}
K:
	aP = i(*B(p.Add(a, v(u(l0))+695)))
	if aP&2 == 0 {
		goto J
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	*I(p.Add(a, v(u(l0))+852)) = ai
	aj = ai
	ak = f
	goto l
m:
	aO = *I(p.Add(a, v(u(l0))+852))
	aj = aO
	ak = ah
	goto l
e:
	X = 0
	aD = Fn28608(m, l0, X, X, c+12)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 1 {
		Q = 1
		goto h
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if x != -1 {
		goto L
	}
	Y = *I(p.Add(a, v(u(l0))+604))
	if Y != 0 {
		goto M
	}
	P = 2
	goto g
t:
	*I(p.Add(a, v(u(o))+24)) = 1
	goto e
u:
	aC = *I(p.Add(a, v(u(l0))+704))
	ah = aC
	goto m
L:
	*I(p.Add(a, v(u(l0))+684)) = x
	g = *I(p.Add(a, v(u(l0))+652))
	if g == 0 {
		goto n
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if aa == 0 {
		goto n
	}
	ab = 0
	*I(p.Add(a, u(g))) = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4))) = ab
	ac = 18399584
	*I(p.Add(a, v(u(g))+8)) = ac
	*I(p.Add(a, v(u(g))+4)) = ac
	aG = *I(p.Add(a, v(u(g))+16))
	*I(p.Add(a, v(u(g))+12)) = aG
	y = aa
N:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn9058(m, y)
	a = m.M
	if ad != 0 {
		y = ad
		goto N
	}
n:
	q = 0
	*I(p.Add(a, v(u(l0))+716)) = q
	*I(p.Add(a, v(u(l0))+704)) = q
	*I(p.Add(a, v(u(l0))+648)) = q
	*I(p.Add(a, v(u(l0))+636)) = q
	aH = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = aH
	n = c + 16
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 250 < u(ae) {
		goto O
	}
	*I(p.Add(a, u(n))) = e + 1
	aI = i(*B(p.Add(a, u(e))))
	f = aI
d:
	if f != 0 {
		goto P
	}
	Fn28604(m, l0, x)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	r = q
	goto c
M:
	Z = 2
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if aF != 0 {
		r = Z
		goto c
	}
	P = Z
	goto g
P:
	af = *I(p.Add(a, v(u(l0))+708))
	if af&2 != 0 {
		goto Q
	}
	*I(p.Add(a, v(u(l0))+708)) = af | 1
Q:
	*I(p.Add(a, v(u(o))+24)) = 2
	*I(p.Add(a, v(u(l0))+704)) = f
	ag = *I(p.Add(a, v(u(c))+16))
	if ag != 0 {
		goto K
	}
	ah = f
	goto m
O:
	switch ae + -251 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	default:
	}
	*I(p.Add(a, u(n))) = e + 9
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 4)))
	f = aM
	goto d
T:
	*I(p.Add(a, u(n))) = e + 4
	aK = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	f = aK | aL<<16
	goto d
S:
	*I(p.Add(a, u(n))) = e + 3
	aJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))))
	f = aJ
	goto d
R:
	*I(p.Add(a, u(n))) = e + 1
	f = -1
	goto d
y:
	t = 7
	goto z
B:
	aV = Fn52150(m, d, A)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ap = aV
	goto C
k:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if a7 != 0 {
		goto o
	}
	aq = t << 2
	ar = aq + 4
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	F = *I(p.Add(a, v(u(d))+4))
	G = (aq + 11) & 56
	if u(a8-F) < u(G) {
		goto U
	}
	*I(p.Add(a, v(u(d))+4)) = F + G
	K = F
V:
	*I(p.Add(a, v(u(b))+36)) = K
	if ar == 0 {
		goto o
	}
	base.MemoryFill(m, K, i(0), ar)
o:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if u(s) <= u(bb) {
		goto W
	}
X:
	bc = *I(p.Add(a, v(u(b))+24))
	bd = *I(p.Add(a, v(u(b))+36))
	be = Fn28608(m, l0, 0, c+27, c+28)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 1 {
		goto i
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, v(u(l0))+684)) = L
	if L == -1 {
		goto b
	}
	bg = i(*B(p.Add(a, v(u(c))+27)))
	bh = Fn28628(m, l0, L, bg, t, bd, bc)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == -1 {
		goto b
	}
	bj = *I(p.Add(a, v(u(l0))+696))
	bk = *I(p.Add(a, v(u(b))+28))
	bl = *I(p.Add(a, v(u(b))+44))
	bm = Fn28626(m, l0, d, bj, b+32, bk+bl*84)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		goto b
	}
	bo = *I(p.Add(a, v(u(b))+44))
	as = bo + 1
	*I(p.Add(a, v(u(b))+44)) = as
	if u(as) < u(s) {
		goto X
	}
W:
	bp = i(*B(p.Add(a, v(u(l0))+699)))
	if bp&1 != 0 {
		goto p
	}
	at = 0
	bq = Fn28608(m, l0, at, at, c+20)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 1 {
		goto i
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if bs == -1 {
		goto b
	}
	N = *I(p.Add(a, v(u(l0))+16))
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if bt != 254 {
		goto p
	}
	bu = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 1, 2))))
	*I(p.Add(a, v(u(l0))+716)) = bu
	bv = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 3, 2))))
	*I(p.Add(a, v(u(l0))+708)) = bv
p:
	bw = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, v(u(l0))+648)) = bw
	goto b
D:
	aZ = Fn52150(m, d, E)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	w = aZ
	goto E
U:
	a9 = Fn52150(m, d, G)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	K = a9
	goto V
}
func Fn28851(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, c, Z, h, aa, ab, E, ac, n, ad, ae, af, H, q, ag, ah i
	var K, r, ai, aj, L, s, ak, al, t, am, an, N, w, ao, ap, aq i
	var z, ar, as, x, f, at, F, O, k, au, av, G, aw, o, ax, ay i
	var az, aA, aB, aC, aD, P, A, aE, aF, aG, aH, g, aI, aJ, l, aK i
	var aL, aM, aN, aO, aP, aQ, aR, Q, R, aS, S, C, aT, T, e i
	var U, aU, aV, y, V, aW, W, X, aX, aY, aZ, a0 j
	var a1 d
	_, _ = aB, aP
	Y = m.G0
	c = Y - 64
	m.G0 = c
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	switch Z {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	default:
	}
	G = 0
	Fn52178(m, 3142, G, G)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	e = G
b:
	m.G0 = c + 64
	return e
c:
	e = 0
	goto b
e:
	if x != 246 {
		goto p
	}
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = A
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(A)
	*J(p.Add(a, v(u(c))+8)) = 1
	*I(p.Add(a, v(u(c))+24)) = c + 28
	aE = *I(p.Add(a, u(l0)))
	aF = *I(p.Add(a, v(u(l0))+12))
	aG = Fn28853(m, aE, aF, c+8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		e = A
		goto b
	}
	g = Fn52206(m, 64, 16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto q
	}
	if g == 0 {
		e = A
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 10836984
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = 0
	aZ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aZ
	Q = 16
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(c+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+Q)), 0, 8))) = a0
	R = 24
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(c+R)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+R)), 0, 4))) = aS
	S = 28
	C = S
r:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(c+8+C+-8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+C)), 0, 4))) = aT
	T = C + 4
	if T != 64 {
		C = T
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4))) = g + S
	e = g
	goto b
s:
	if k == 0 {
		e = k
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 10838068
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = 0
	P = 8
	base.MemoryCopy(m, k+P, c+P, i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 4))) = x
	e = k
	goto b
h:
	o = Fn52206(m, 20, 16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto t
	}
	if o == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9823728
	az = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 0
	aA = *I(p.Add(a, v(u(l0))+12))
	aB = Fn9782(m, o+8, az, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto u
	}
	e = o
	goto b
o:
	x = *I(p.Add(a, v(u(l0))+16))
	if 12 < u(x) {
		goto e
	}
	if i(1)<<(uint(x)%32)&7296 == 0 {
		goto e
	}
	f = c + 8
	at = *I(p.Add(a, u(l0)))
	y = *J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8)))
	switch x + -7 {
	case 0, 5:
		goto v
	default:
	case 3:
		goto w
	case 4:
		goto x
	}
	base.MemoryFill(m, f, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4))) = -1
d:
	k = Fn52206(m, 52, 16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto y
	}
	goto s
l:
	z = Fn52206(m, 8, 16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto z
	}
	if z == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 9755556
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 0
	e = z
	goto b
m:
	w = Fn52206(m, 12, 16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto A
	}
	if w == 0 {
		goto c
	}
	aq = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 1))) = b(aq)
	*I(p.Add(a, u(w))) = 9755492
	*I(p.Add(a, v(u(w))+4)) = 0
	e = w
	goto b
n:
	t = Fn52206(m, 12, 16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto B
	}
	if t == 0 {
		goto c
	}
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 1))) = b(N)
	*I(p.Add(a, u(t))) = 9755492
	*I(p.Add(a, v(u(t))+4)) = N
	e = t
	goto b
j:
	L = 16
	s = Fn52206(m, L, L)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto C
	}
	if s == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 9823668
	aV = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = aV
	*I(p.Add(a, v(u(s))+4)) = 0
	e = s
	goto b
i:
	K = 16
	r = Fn52206(m, K, K)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto D
	}
	if r == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 9971128
	aU = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = aU
	*I(p.Add(a, v(u(r))+4)) = 0
	e = r
	goto b
k:
	H = 16
	q = Fn52206(m, H, H)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto E
	}
	if q == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 10035608
	a1 = *D(p.Add(a, u(l0)))
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = a1
	*I(p.Add(a, v(u(q))+4)) = 0
	e = q
	goto b
g:
	n = Fn52206(m, 24, 16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto F
	}
	if n == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 10836944
	U = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 8))) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 8))) = U
	af = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4))) = af
	e = n
	goto b
f:
	h = Fn52206(m, 24, 16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto G
	}
	if h == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 10836904
	E = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4))) = E
	*I(p.Add(a, v(u(h))+12)) = E
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(h))+16)) = ac
	*I(p.Add(a, v(u(h))+8)) = h + 12
	e = h
	goto b
G:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
F:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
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
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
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
A:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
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
v:
	Fn65700(m, f, y)
	a = m.M
	goto d
w:
	Fn65700(m, f, y)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4))) = 0
	goto d
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4))) = 2
	*I(p.Add(a, v(u(f))+8)) = 0
	*J(p.Add(a, u(f))) = 0
	V = 63
	aW = j(v(y) >> (uint(V) % 64))
	*B(p.Add(a, v(u(f))+28)) = b(aW)
	W = y >> (uint(V) % 64)
	X = y ^ W - W
	*I(p.Add(a, v(u(f))+24)) = base.I32_wrap_i64(X) & 16777215
	F = base.I32_wrap_i64(j(v(X) >> 24))
	O = 63
	*I(p.Add(a, v(u(f))+20)) = F & O
	*I(p.Add(a, v(u(f))+16)) = i(u(F)>>6) & O
	*I(p.Add(a, v(u(f))+12)) = i(u(F)>>12) & 1023
	goto d
y:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aD = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, o)
	a = m.M
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto a
p:
	l = Fn52206(m, 24, 16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto H
	}
	if l == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 10839004
	aM = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = 0
	aN = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = aN
	aO = *I(p.Add(a, v(u(l0))+12))
	aP = Fn9782(m, l+12, aM, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto I
	}
	e = l
	goto b
q:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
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
I:
	aR = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, l)
	a = m.M
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto a
}
func Fn28921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, aA, aB, aC, aD, aE, aF, aG, aH, O, aI, P, aJ, aK, aL, aM i
	var aN, Q, aO, aP, r, aQ, R, s, S, aR, T, aS, V, W, aT, X i
	var aU, aV, c, aW, aX, aY, aZ, a0, a1, a2, Y, Z, aa, e, f, g i
	var a3, t, ab, ac, ad, a4, a5, a6, a7, a8, ae, af, ag, h, k, l i
	var a9, w, ah, ai, aj, ba, bb, bc, bd, be, bf, bg, ak, al, am, an i
	var n, o, q, bh, x, ao, ap, aq, bi, bj, bk, bl, bm, bn, ar i
	var bo d
	var y, as, bp, at, z, A, bq, C, au, br, E, av, bs, aw, F, G j
	var bt, H, ax, bu, K, L, bv, N, ay, bw j
	_, _ = aC, bi
	if l3 == 0 {
		goto d
	}
	az = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(az)
d:
	aA = Fn28892(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	switch aA + -1 {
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
	case 7:
		goto j
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	m.T0[bk].(func(*base.Module, i, i, i))(m, l1, 882979, 3156)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if l3 == 0 {
		goto k
	}
	bm = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(bm)
k:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	ar = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4))) = ar
	*B(p.Add(a, v(u(l2))+12)) = b(ar)
	*J(p.Add(a, u(l2))) = 1
b:
	return l2
j:
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if bd != 1 {
		goto l
	}
	be = *I(p.Add(a, u(l0)))
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(be)), 8, 1))))
	ak = bf
m:
	al = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))) = b(al)
	K = base.I64_extend_i32_u(ak) & 1
	if base.B2i32(K == 0) == al {
		goto n
	}
	n = 1
o:
	*I(p.Add(a, v(u(l2))+4)) = 0
	o = *I(p.Add(a, v(u(l2))+8))
	if n < o {
		goto p
	}
	q = o
q:
	*I(p.Add(a, u(l2))) = q * 9
	if o == 0 {
		goto r
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	N = K
	x = q<<2 + bh + -4
	ao = q
s:
	ay = base.I64_div_u_s(N, j(1000000000))
	bw = ay*3294967296 + N
	*U(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = u(bw)
	ap = ao + -1
	if ap != 0 {
		N = ay
		x = x + -4
		ao = ap
		goto s
	}
r:
	if o < n {
		goto t
	}
	aq = 0
u:
	bi = Fn28811(m, l2, 30, aq)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	return l2
g:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if a8 != 0 {
		goto v
	}
	ae = l0
w:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	av = 63
	bs = j(v(E) >> (uint(av) % 64))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))) = b(bs)
	aw = E >> (uint(av) % 64)
	F = E ^ aw - aw
	if base.B2i32(F == 0) == 0 {
		goto x
	}
	h = 1
y:
	*I(p.Add(a, v(u(l2))+4)) = 0
	k = *I(p.Add(a, v(u(l2))+8))
	if h < k {
		goto z
	}
	l = k
A:
	*I(p.Add(a, u(l2))) = l * 9
	if k == 0 {
		goto B
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	H = F
	w = l<<2 + a9 + -4
	ah = l
C:
	ax = base.I64_div_u_s(H, j(1000000000))
	bu = ax*3294967296 + H
	*U(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = u(bu)
	ai = ah + -1
	if ai != 0 {
		H = ax
		w = w + -4
		ah = ai
		goto C
	}
B:
	if k < h {
		goto D
	}
	aj = 0
E:
	if aj == 0 {
		goto b
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	m.T0[ba].(func(*base.Module, i, i, i))(m, l1, 882979, 3155)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	bc = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(bc)
	return l2
f:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if a2 != 0 {
		goto F
	}
	Y = l0
G:
	y = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	as = 63
	bp = j(v(y) >> (uint(as) % 64))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))) = b(bp)
	at = y >> (uint(as) % 64)
	z = y ^ at - at
	if base.B2i32(z == 0) == 0 {
		goto H
	}
	e = 1
I:
	*I(p.Add(a, v(u(l2))+4)) = 0
	f = *I(p.Add(a, v(u(l2))+8))
	if e < f {
		goto J
	}
	g = f
K:
	*I(p.Add(a, u(l2))) = g * 9
	if f == 0 {
		goto L
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	C = z
	t = g<<2 + a3 + -4
	ab = g
M:
	au = base.I64_div_u_s(C, j(1000000000))
	br = au*3294967296 + C
	*U(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = u(br)
	ac = ab + -1
	if ac != 0 {
		C = au
		t = t + -4
		ab = ac
		goto M
	}
L:
	if f < e {
		goto N
	}
	ad = 0
O:
	if ad == 0 {
		goto b
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	m.T0[a4].(func(*base.Module, i, i, i))(m, l1, 882979, 3155)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	a6 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(a6)
	return l2
h:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if aN != 0 {
		goto P
	}
	Q = l0
Q:
	bo = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	aO = Fn52026(m, bo, l2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	r = Fn28811(m, l2, 30, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if r&2 == 0 {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 65
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = 99
	s = 4
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(R+s)), 0, 4))) = 999999999
	S = s + 4
	if S != 32 {
		s = S
		goto S
	}
	*I(p.Add(a, v(u(l2))+4)) = 0
R:
	if r == 4 {
		goto T
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	if aR != 1 {
		goto c
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	aS = *I(p.Add(a, u(l2)))
	V = 8
	W = 9
	aT = base.I32_div_s(aS+V, W)
	X = 2
	aU = *I(p.Add(a, v(u(l2))+4))
	aV = base.I32_div_s(aU+V, W)
	c = T
U:
	if u(T+aT<<(uint(X)%32)+aV<<(uint(X)%32)) <= u(c) {
		goto V
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if aW == 0 {
		c = c + 4
		goto U
	}
c:
	if r == 0 {
		goto b
	}
T:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	m.T0[aY].(func(*base.Module, i, i, i))(m, l1, 882979, 3155)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	a0 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(a0)
	return l2
i:
	aE = Fn28897(m, l0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn28898(m, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	O = Fn28815(m, 16, aE, aG, 16044356, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	if O == 2 {
		goto W
	}
	P = 3156
X:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	m.T0[aJ].(func(*base.Module, i, i, i))(m, l1, 882979, P)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	aL = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(aL)
	return l2
e:
	aC = Fn28900(m, l0, l2)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		return l2
	}
a:
	return 0
W:
	P = 3155
	goto X
P:
	Q = aM + 8
	goto Q
V:
	aX = 0
	*B(p.Add(a, v(u(l2))+12)) = b(aX)
	goto c
F:
	Y = a1 + 8
	goto G
H:
	Z = 0
	A = z
Y:
	aa = Z + 1
	bq = base.I64_div_u_s(A, j(1000000000))
	if 999999999 < v(A) {
		Z = aa
		A = bq
		goto Y
	}
	e = aa
	goto I
J:
	g = e
	goto K
N:
	ad = 2
	goto O
v:
	ae = a7 + 8
	goto w
x:
	af = 0
	G = F
Z:
	ag = af + 1
	bt = base.I64_div_u_s(G, j(1000000000))
	if 999999999 < v(G) {
		af = ag
		G = bt
		goto Z
	}
	h = ag
	goto y
z:
	l = h
	goto A
D:
	aj = 2
	goto E
l:
	bg = i(*B(p.Add(a, v(u(l0))+20)))
	ak = base.B2i32(bg == 7)
	goto m
n:
	am = 0
	L = K
aa:
	an = am + 1
	bv = base.I64_div_u_s(L, j(1000000000))
	if 999999999 < v(L) {
		am = an
		L = bv
		goto aa
	}
	n = an
	goto o
p:
	q = n
	goto q
t:
	aq = 2
	goto u
}
func Fn34373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var aq, c, ar, as, at, au, av, aw, ax, ay, E, F, n, o, az, aA i
	var G, q, r, K, L, aB, aC, s, N, d, t, O, P, Q, f, w i
	var aD, aE, aF, aG, x, R, S, aH, aI, aJ, T, y, aK, U, aL, V i
	var aM, W, X, z, aN, aO, aP, aQ, Y, l, aR, aS, aT, aU, aV, aW i
	var aX, Z, e, A, aa, ab, ac, aY, aZ, g, a0, a1, C, ad, ae, a2 i
	var a3, a4, af, D, a5, ag, a6, ah, a7, ai, a8, a9, ba, bb, bc, bd i
	var be, bf, aj, ak, bg, bh, k, bi, bj, bk, bl, bm, al, bn, bo, bp i
	var bq, br, am, bs, bt, an, bu, bv, ao, bw, bx, ap, by i
	var bz, bA, bB, bC, bD, bE j
	_, _ = bm, bp
	aq = m.G0
	c = aq - 384
	m.G0 = c
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if ar != 1 {
		goto f
	}
	as = *I(p.Add(a, v(u(l2))+64))
	at = *I(p.Add(a, v(u(l2))+68))
	if u(as+1) < u(at) {
		goto b
	}
f:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if au != 1 {
		goto g
	}
	av = *I(p.Add(a, v(u(l5))+64))
	aw = *I(p.Add(a, v(u(l5))+68))
	if u(av+1) < u(aw) {
		goto b
	}
g:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ay = *I(p.Add(a, v(u(l2))+12))
	E = 20
	F = ax + ay*E
	n = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = o
	*I(p.Add(a, v(u(c))+376)) = n
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aA = *I(p.Add(a, v(u(l5))+12))
	G = az + aA*E
	q = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	*I(p.Add(a, v(u(c))+372)) = r
	*I(p.Add(a, v(u(c))+368)) = q
	K = *I(p.Add(a, u(l5)))
	L = *I(p.Add(a, u(l2)))
	aB = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+364)) = aB
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+360)) = aC
	s = 0
	*I(p.Add(a, v(u(c))+356)) = s
	*I(p.Add(a, v(u(c))+352)) = s
	*I(p.Add(a, v(u(c))+348)) = s
	N = c + 376
	d = c + 356
	t = c + 352
	O = c + 348
	P = c + 364
	Q = c + 360
	f = 24
	w = l5 + f
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aE = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aD + aE*f
	aF = *I(p.Add(a, u(N)))
	aG = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = aF + aG*f + f
	x = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = x + f
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = x
	R = x
h:
	S = *I(p.Add(a, u(d)))
	aH = *I(p.Add(a, u(O)))
	if S == aH {
		T = R
		goto i
	}
	aI = Fn29994(m, L, S, l2+f, w, l9)
	a = m.M
	if aI != 0 {
		goto j
	}
	aJ = *I(p.Add(a, u(t)))
	T = aJ
i:
	*I(p.Add(a, u(d))) = T
	V = 1
	*B(p.Add(a, v(u(c))+344)) = b(V)
	*I(p.Add(a, v(u(c))+340)) = o
	*I(p.Add(a, v(u(c))+336)) = n
	aM = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+332)) = aM
	Fn30113(m, c+332, V)
	a = m.M
	W = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+356)) = W
	X = 24
	*I(p.Add(a, v(u(c))+352)) = W + X
	z = l2 + X
	Fn30113(m, c+332, 1)
	a = m.M
k:
	aN = *I(p.Add(a, v(u(c))+352))
	aO = *I(p.Add(a, v(u(c))+348))
	if aN == aO {
		goto b
	}
	aP = *I(p.Add(a, v(u(c))+356))
	aQ = Fn29994(m, 0-L, aP, z, w, l9)
	a = m.M
	if aQ != 0 {
		goto b
	}
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = bz
	Y = l8 + 8
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = bA
	l = 0
	*B(p.Add(a, v(u(c))+296)) = b(l)
	aR = 1
	*B(p.Add(a, v(u(c))+292)) = b(aR)
	*I(p.Add(a, v(u(c))+288)) = o
	*I(p.Add(a, v(u(c))+284)) = n
	aS = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+280)) = aS
	aT = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+276)) = aT
	aU = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+272)) = aU
	aV = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+268)) = aV
	*I(p.Add(a, v(u(c))+264)) = l2
	aW = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+260)) = aW
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = aX
	*I(p.Add(a, v(u(c))+252)) = l
	*I(p.Add(a, v(u(c))+248)) = l
	*I(p.Add(a, v(u(c))+244)) = l
	Z = c + 368
	e = c + 252
	A = c + 248
	aa = c + 244
	ab = c + 260
	ac = c + 256
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aZ = *I(p.Add(a, v(u(l5))+56))
	g = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aY + aZ*g
	a0 = *I(p.Add(a, u(Z)))
	a1 = *I(p.Add(a, v(u(l5))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = a0 + a1*g + g
	C = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = C + g
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = C
	ad = C
l:
	ae = *I(p.Add(a, u(e)))
	a2 = *I(p.Add(a, u(aa)))
	if ae == a2 {
		af = ad
		goto m
	}
	a3 = Fn29994(m, K, ae, l5+g, z, l9)
	a = m.M
	if a3 != 0 {
		goto n
	}
	a4 = *I(p.Add(a, u(A)))
	af = a4
m:
	*I(p.Add(a, u(e))) = af
	ah = 1
	*B(p.Add(a, v(u(c))+240)) = b(ah)
	*I(p.Add(a, v(u(c))+236)) = r
	*I(p.Add(a, v(u(c))+232)) = q
	a7 = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = a7
	Fn30113(m, c+228, ah)
	a = m.M
	ai = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = ai
	*I(p.Add(a, v(u(c))+248)) = ai + 24
	Fn30113(m, c+228, 1)
	a = m.M
o:
	a8 = *I(p.Add(a, v(u(c))+248))
	a9 = *I(p.Add(a, v(u(c))+244))
	if a8 == a9 {
		goto c
	}
	ba = *I(p.Add(a, v(u(c))+252))
	bb = Fn29994(m, 0-K, ba, w, z, l9)
	a = m.M
	if bb != 0 {
		goto c
	}
	if l0 != l3 {
		goto a
	}
	bc = *I(p.Add(a, v(u(l2))+12))
	bd = *I(p.Add(a, v(u(l5))+12))
	if bc != bd {
		goto a
	}
	be = *I(p.Add(a, v(u(l2))+16))
	bf = *I(p.Add(a, v(u(l5))+16))
	if be != bf {
		goto a
	}
	if l6 == 0 {
		goto p
	}
	aj = *I(p.Add(a, v(u(c))+260))
	ak = *I(p.Add(a, v(u(c))+364))
	if l7 == 0 {
		goto q
	}
	if ak < aj {
		goto d
	}
q:
	if ak < aj {
		goto a
	}
e:
	br = *I(p.Add(a, v(u(c))+252))
	am = 24
	*I(p.Add(a, v(u(c))+252)) = br + am
	bs = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bs + am
	bt = *I(p.Add(a, v(u(c))+260))
	an = 1
	*I(p.Add(a, v(u(c))+260)) = bt + an
	Fn30113(m, c+228, an)
	a = m.M
	bu = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bu + 1
	goto o
b:
	m.G0 = c + 384
	return 1
j:
	y = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = y + 24
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	U = 1
	*I(p.Add(a, u(P))) = aK + U
	*I(p.Add(a, u(t))) = y
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, u(Q))) = aL + U
	R = y
	goto h
n:
	D = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = D + 24
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ag = 1
	*I(p.Add(a, u(ab))) = a5 + ag
	*I(p.Add(a, u(A))) = D
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = a6 + ag
	ad = D
	goto l
c:
	bv = *I(p.Add(a, v(u(c))+356))
	ao = 24
	*I(p.Add(a, v(u(c))+356)) = bv + ao
	bw = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = bw + ao
	bx = *I(p.Add(a, v(u(c))+364))
	ap = 1
	*I(p.Add(a, v(u(c))+364)) = bx + ap
	Fn30113(m, c+332, ap)
	a = m.M
	by = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = by + 1
	goto k
a:
	bB = *J(p.Add(a, u(l8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = bB
	bC = *J(p.Add(a, u(Y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = bC
	k = 0
	*B(p.Add(a, v(u(c))+192)) = b(k)
	*B(p.Add(a, v(u(c))+188)) = b(k)
	*I(p.Add(a, v(u(c))+184)) = r
	*I(p.Add(a, v(u(c))+180)) = q
	bi = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+176)) = bi
	bj = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+172)) = bj
	bk = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+168)) = bk
	bl = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+164)) = bl
	*I(p.Add(a, v(u(c))+160)) = l5
	*H(p.Add(a, v(u(c))+28)) = h(k)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(k)
	*I(p.Add(a, v(u(c))+16)) = k
	bm = Fn29995(m, c+32)
	a = m.M
	al = -1
	*I(p.Add(a, v(u(c))+52)) = al
	*I(p.Add(a, v(u(c))+36)) = l0
	*I(p.Add(a, v(u(c))+116)) = al
	*I(p.Add(a, v(u(c))+100)) = l3
	bn = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+48)) = bn
	bD = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+40)) = bD
	bo = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+112)) = bo
	bE = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+104)) = bE
	bp = Fn34377(m, c+264, c+160, c, l8, l9, l10)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto r
	}
	goto e
d:
	bg = *I(p.Add(a, v(u(c))+256))
	bh = *I(p.Add(a, v(u(c))+360))
	if bg == bh+1 {
		goto e
	}
	goto a
p:
	if l7 == 0 {
		goto a
	}
	goto d
r:
	return 0
}
func Fn35497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var aB, c, L, aC, aD, aE, aF, N, aG, aH, s, t, aI, aJ, O, w i
	var x, P, Q, aK, aL, y, R, d, z, S, T, U, f, A, aM, aN i
	var aO, aP, C, V, W, aQ, aR, aS, X, D, aT, Y, aU, o, aV, Z i
	var aa, E, aW, aX, aY, aZ, q, a0, a1, a2, a3, a4, a5, a6, ab, e i
	var F, ac, ad, ae, a7, a8, g, a9, ba, G, af, ag, bb, bc, bd, ah i
	var K, be, ai, bf, aj, bg, ak, bh, bi, bj, bk, bl, bm, bn, bo, al i
	var am, bp, bq, k, br, bs, bt, bu, l, bv, an, bw, bx, by, bz, bA i
	var ao, ap, bB, aq, r, bC, ar, bD, bE, as, at, au, bF, bG, av, aw i
	var bH, bI, ax, bJ, bK, ay, bL, bM, az, bN, bO, aA, bP, n i
	var bQ, bR, bS, bT, bU j
	_, _, _ = bv, bz, bC
	aB = m.G0
	c = aB - 352
	m.G0 = c
	L = 1
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aC != L {
		goto f
	}
	aD = *I(p.Add(a, v(u(l2))+64))
	aE = *I(p.Add(a, v(u(l2))+68))
	if u(aD+1) < u(aE) {
		n = L
		goto b
	}
f:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if aF != 1 {
		goto g
	}
	N = 1
	aG = *I(p.Add(a, v(u(l5))+64))
	aH = *I(p.Add(a, v(u(l5))+68))
	if u(aG+N) < u(aH) {
		n = N
		goto b
	}
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 4))) = s
	t = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(c))+344)) = t
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aJ = *I(p.Add(a, v(u(l5))+12))
	O = aI + aJ*20
	w = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	*I(p.Add(a, v(u(c))+340)) = x
	*I(p.Add(a, v(u(c))+336)) = w
	P = *I(p.Add(a, u(l5)))
	Q = *I(p.Add(a, u(l2)))
	aK = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+332)) = aK
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+328)) = aL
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
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aN = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aM + aN*f
	aO = *I(p.Add(a, u(R)))
	aP = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = aO + aP*f + f
	C = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = C + f
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = C
	V = C
h:
	W = *I(p.Add(a, u(d)))
	aQ = *I(p.Add(a, u(S)))
	if W == aQ {
		X = V
		goto i
	}
	aR = Fn29510(m, Q, W, l2+f, A, l9)
	a = m.M
	if aR != 0 {
		goto j
	}
	aS = *I(p.Add(a, u(z)))
	X = aS
i:
	*I(p.Add(a, u(d))) = X
	o = 1
	*B(p.Add(a, v(u(c))+312)) = b(o)
	*I(p.Add(a, v(u(c))+308)) = s
	*I(p.Add(a, v(u(c))+304)) = t
	aV = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+300)) = aV
	Fn29670(m, c+300, o)
	a = m.M
	Z = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+324)) = Z
	aa = 24
	*I(p.Add(a, v(u(c))+320)) = Z + aa
	E = l2 + aa
	Fn29670(m, c+300, 1)
	a = m.M
k:
	aW = *I(p.Add(a, v(u(c))+320))
	aX = *I(p.Add(a, v(u(c))+316))
	if aW == aX {
		n = o
		goto b
	}
	aY = *I(p.Add(a, v(u(c))+324))
	aZ = Fn29510(m, 0-Q, aY, E, A, l9)
	a = m.M
	if aZ != 0 {
		n = o
		goto b
	}
	q = 0
	*B(p.Add(a, v(u(c))+296)) = b(q)
	a0 = 1
	*B(p.Add(a, v(u(c))+292)) = b(a0)
	*I(p.Add(a, v(u(c))+288)) = s
	*I(p.Add(a, v(u(c))+284)) = t
	a1 = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+280)) = a1
	a2 = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+276)) = a2
	a3 = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+272)) = a3
	a4 = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+268)) = a4
	*I(p.Add(a, v(u(c))+264)) = l2
	a5 = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+260)) = a5
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = a6
	*I(p.Add(a, v(u(c))+252)) = q
	*I(p.Add(a, v(u(c))+248)) = q
	*I(p.Add(a, v(u(c))+244)) = q
	ab = c + 336
	e = c + 252
	F = c + 248
	ac = c + 244
	ad = c + 260
	ae = c + 256
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	a8 = *I(p.Add(a, v(u(l5))+56))
	g = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = a7 + a8*g
	a9 = *I(p.Add(a, u(ab)))
	ba = *I(p.Add(a, v(u(l5))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = a9 + ba*g + g
	G = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = G + g
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = G
	af = G
l:
	ag = *I(p.Add(a, u(e)))
	bb = *I(p.Add(a, u(ac)))
	if ag == bb {
		ah = af
		goto m
	}
	bc = Fn29510(m, P, ag, l5+g, E, l9)
	a = m.M
	if bc != 0 {
		goto n
	}
	bd = *I(p.Add(a, u(F)))
	ah = bd
m:
	*I(p.Add(a, u(e))) = ah
	aj = 1
	*B(p.Add(a, v(u(c))+240)) = b(aj)
	*I(p.Add(a, v(u(c))+236)) = x
	*I(p.Add(a, v(u(c))+232)) = w
	bg = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bg
	Fn29670(m, c+228, aj)
	a = m.M
	ak = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = ak
	*I(p.Add(a, v(u(c))+248)) = ak + 24
	Fn29670(m, c+228, 1)
	a = m.M
o:
	bh = *I(p.Add(a, v(u(c))+248))
	bi = *I(p.Add(a, v(u(c))+244))
	if bh == bi {
		goto c
	}
	bj = *I(p.Add(a, v(u(c))+252))
	bk = Fn29510(m, 0-P, bj, A, E, l9)
	a = m.M
	if bk != 0 {
		goto c
	}
	if l0 != l3 {
		goto a
	}
	bl = *I(p.Add(a, v(u(l2))+12))
	bm = *I(p.Add(a, v(u(l5))+12))
	if bl != bm {
		goto a
	}
	bn = *I(p.Add(a, v(u(l2))+16))
	bo = *I(p.Add(a, v(u(l5))+16))
	if bn != bo {
		goto a
	}
	if l6 == 0 {
		goto p
	}
	al = *I(p.Add(a, v(u(c))+260))
	am = *I(p.Add(a, v(u(c))+332))
	if l7 == 0 {
		goto q
	}
	if am < al {
		goto d
	}
q:
	if am < al {
		goto a
	}
e:
	bI = *I(p.Add(a, v(u(c))+252))
	ax = 24
	*I(p.Add(a, v(u(c))+252)) = bI + ax
	bJ = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bJ + ax
	bK = *I(p.Add(a, v(u(c))+260))
	ay = 1
	*I(p.Add(a, v(u(c))+260)) = bK + ay
	Fn29670(m, c+228, ay)
	a = m.M
	bL = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bL + 1
	goto o
b:
	m.G0 = c + 352
	return n
j:
	D = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = D + 24
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Y = 1
	*I(p.Add(a, u(T))) = aT + Y
	*I(p.Add(a, u(z))) = D
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, u(U))) = aU + Y
	V = D
	goto h
r:
	n = 0
	goto b
n:
	K = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = K + 24
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	ai = 1
	*I(p.Add(a, u(ad))) = be + ai
	*I(p.Add(a, u(F))) = K
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	*I(p.Add(a, u(ae))) = bf + ai
	af = K
	goto l
c:
	bM = *I(p.Add(a, v(u(c))+324))
	az = 24
	*I(p.Add(a, v(u(c))+324)) = bM + az
	bN = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+320)) = bN + az
	bO = *I(p.Add(a, v(u(c))+332))
	aA = 1
	*I(p.Add(a, v(u(c))+332)) = bO + aA
	Fn29670(m, c+300, aA)
	a = m.M
	bP = *I(p.Add(a, v(u(c))+328))
	*I(p.Add(a, v(u(c))+328)) = bP + 1
	goto k
a:
	k = 0
	*B(p.Add(a, v(u(c))+224)) = b(k)
	*B(p.Add(a, v(u(c))+220)) = b(k)
	*I(p.Add(a, v(u(c))+216)) = x
	*I(p.Add(a, v(u(c))+212)) = w
	br = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+208)) = br
	bs = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+204)) = bs
	bt = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+200)) = bt
	bu = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+196)) = bu
	*I(p.Add(a, v(u(c))+192)) = l5
	l = c + 32
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 2))) = h(k)
	*I(p.Add(a, v(u(l))+24)) = -1
	*B(p.Add(a, v(u(l))+20)) = b(k)
	*I(p.Add(a, v(u(l))+16)) = k
	bv = Fn29511(m, c+64)
	a = m.M
	an = -1
	*I(p.Add(a, v(u(c))+84)) = an
	*I(p.Add(a, v(u(c))+68)) = l0
	*I(p.Add(a, v(u(c))+148)) = an
	*I(p.Add(a, v(u(c))+132)) = l3
	bw = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+80)) = bw
	bQ = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+72)) = bQ
	bx = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+144)) = bx
	bR = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+136)) = bR
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 20, 4)))
	bz = Fn35339(m, c+264, c+192, l, l8, l9, l10)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto s
	}
	ao = 8
	ap = c + ao
	bB = m.G0
	aq = 16
	r = bB - aq
	m.G0 = r
	Fn35353(m, r+ao, l10)
	a = m.M
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = bS
	bC = Fn35354(m, ap, by)
	a = m.M
	m.G0 = r + aq
	ar = *I(p.Add(a, v(u(l10))+4))
	bD = *I(p.Add(a, v(u(l10))+16))
	bE = *I(p.Add(a, v(u(l10))+20))
	as = bD + bE
	at = base.I32_div_u_s(as, i(25))
	au = ar + at<<2
	bF = *I(p.Add(a, v(u(l10))+8))
	if bF != ar {
		goto t
	}
	av = 0
u:
	*I(p.Add(a, v(u(c))+4)) = av
	*I(p.Add(a, u(c))) = au
	bT = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+16)) = bT
	bU = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = bU
	aw = Fn35352(m, c+16)
	a = m.M
	if aw == 0 {
		goto v
	}
	bH = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(bH)
v:
	if aw != 0 {
		goto r
	}
	goto e
d:
	bp = *I(p.Add(a, v(u(c))+256))
	bq = *I(p.Add(a, v(u(c))+328))
	if bp == bq+1 {
		goto e
	}
	goto a
p:
	if l7 == 0 {
		goto a
	}
	goto d
s:
	return 0
t:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	av = bG + (as-at*25)*160
	goto u
}
func Fn36775(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, ab, c, w, ac, ad, q, ae, af, ag, r, x, ah, y, ai, z i
	var aj, ak, al, A, am, an, ao, C, n, E, ap, F, G, aq, ar, s i
	var as, at, au, av, g, H, aw, ax, ay, f, K, az, aA, aB, aC, aD i
	var L, aE, N, aF, aG, aH, aI, aJ, aK, h, O, aL, aM, aN, aO, t i
	var aP, aQ, aR, aS, aT, P, aU, Q, R, aV, aW, aX, aY, aZ, S, a0 i
	var T, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf i
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, U i
	var bv, V, bw, bx, by, bz, bA, bB, bC, W, bD, X, bE, k, bF, Y i
	var bG, bH, e, l, bI, Z, bJ i
	var aa, bK j
	var bL, bM, bN, bO d
	o = 0
	ab = m.G0
	c = ab - 160
	m.G0 = c
	w = 15060140
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = w
	*I(p.Add(a, v(u(l1))+4)) = o
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 1))) = b(o)
	*I(p.Add(a, v(u(c))+152)) = o
	*I(p.Add(a, v(u(c))+148)) = w
	*J(p.Add(a, v(u(c))+140)) = 0
	ac = Fn28774(m, l1, 13, 512)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto b
	}
	q = 0
	ae = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae+af)), 0, 4))) = q
	ag = *I(p.Add(a, v(u(l1))+4))
	r = 4
	x = ag + r
	*I(p.Add(a, v(u(l1))+4)) = x
	ah = *I(p.Add(a, u(l1)))
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ah+x)), 0, 1))) = b(y)
	ai = *I(p.Add(a, v(u(l1))+4))
	z = ai + y
	*I(p.Add(a, v(u(l1))+4)) = z
	aj = *I(p.Add(a, u(l1)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aj+z)), 0, 4))) = ak
	al = *I(p.Add(a, v(u(l1))+4))
	A = al + r
	*I(p.Add(a, v(u(l1))+4)) = A
	am = *I(p.Add(a, u(l1)))
	an = *I(p.Add(a, v(u(l0))+128))
	*I(p.Add(a, base.MemoryEA(m, v(u(am+A)), 0, 4))) = an
	ao = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = ao + r
	C = *I(p.Add(a, v(u(l0))+128))
	if C == q {
		e = l1
		goto c
	}
	n = q
	E = C
f:
	if u(E) <= u(n) {
		goto g
	}
	ap = *I(p.Add(a, v(u(l0))+116))
	F = n << 2
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ap+F)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 144, 4)))
	s = m.T0[ar].(func(*base.Module, i, i) i)(m, G, c+140)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, v(u(l0))+116))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at+F)), 0, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 106, 1))))
	if av != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if u(g) < 5 {
		goto b
	}
	H = *I(p.Add(a, v(u(l0))+180))
	if H != 7 {
		goto h
	}
	aw = *I(p.Add(a, u(s)))
	ax = Fn10168(m, l1, aw+4, g+-4, 512)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto d
	}
b:
	bn = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(bn)
	e = 0
c:
	l = c + 140
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 1))))
	if bI != 1 {
		goto i
	}
	Z = 0
	*I(p.Add(a, v(u(l))+12)) = Z
	*B(p.Add(a, v(u(l))+16)) = b(Z)
	bJ = *I(p.Add(a, u(l)))
	Fn9058(m, bJ)
	a = m.M
	*J(p.Add(a, u(l))) = 0
i:
	m.G0 = c + 160
	return e
j:
	bH = 0
	*B(p.Add(a, v(u(l0))+106)) = b(bH)
	e = l1
	goto c
a:
	bE = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	k = c + 140
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 1))))
	if bF != 1 {
		goto k
	}
	Y = 0
	*I(p.Add(a, v(u(k))+12)) = Y
	*B(p.Add(a, v(u(k))+16)) = b(Y)
	bG = *I(p.Add(a, u(k)))
	Fn9058(m, bG)
	a = m.M
	*J(p.Add(a, u(k))) = 0
k:
	{
		m.ExcTag = u(bE)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	return 0
l:
	bo = *I(p.Add(a, v(u(l0))+180))
	if bo != 2 {
		goto e
	}
	bp = *I(p.Add(a, v(u(l0))+128))
	if 1 < u(bp) {
		goto e
	}
	bq = *I(p.Add(a, u(l0)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 664, 4)))
	bs = m.T0[br].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+80)) = bs
	Fn52178(m, 3037, 0, c+80)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	U = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(U)
	if U != 0 {
		V = 0
		goto m
	}
	bv = Fn9923(m, l0)
	a = m.M
	V = bv
m:
	e = V
	goto c
g:
	a4 = *I(p.Add(a, v(u(l1))+4))
	a5 = m.G1
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5+384)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 1504, 4)))
	if u(a4) <= u(a7) {
		goto l
	}
	a8 = m.G1
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8+384)), 0, 4)))
	ba = m.G1
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba+384)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 1756, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 52, 4)))
	be = Fn11504(m, bd, 1301)
	a = m.M
	bf = *I(p.Add(a, u(l0)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 664, 4)))
	bh = m.T0[bg].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = m.G1
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj+384)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 1504, 4)))
	*I(p.Add(a, v(u(c))+68)) = bl
	*I(p.Add(a, v(u(c))+64)) = bh
	Fn25222(m, a9, 1, 1301, be, c+64)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
d:
	a3 = *I(p.Add(a, v(u(l0))+128))
	n = n + 1
	E = a3
	goto f
h:
	if u(g) < 9 {
		goto b
	}
	f = *I(p.Add(a, u(s)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 5, 4)))
	if u(K+-1) < 7 {
		goto n
	}
	az = *I(p.Add(a, u(l0)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 664, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+48)) = aB
	Fn52178(m, 3037, 0, c+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	L = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(L)
	if L != 0 {
		N = 0
		goto o
	}
	aE = Fn9923(m, l0)
	a = m.M
	N = aE
o:
	e = N
	goto c
n:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	if K == aF {
		goto p
	}
	aG = *I(p.Add(a, u(l0)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 664, 4)))
	aI = m.T0[aH].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+32)) = aI
	Fn52178(m, 1210, 0, c+32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
p:
	h = g + -9
	O = f + 9
	switch H + -2 {
	case 0:
		goto q
	case 1:
	case 2, 3, 4:
		goto r
	default:
		goto b
	}
	if u(h) < 4 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 9, 4)))
	if u(t) < 4 {
		goto s
	}
	aa = 4
	if base.I64_extend_i32_u(t)<<(uint(aa)%64)|aa == base.I64_extend_i32_u(h) {
		goto t
	}
s:
	aP = *I(p.Add(a, u(l0)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 664, 4)))
	aR = m.T0[aQ].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = aR
	Fn52178(m, 3037, 0, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	P = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(P)
	if P != 0 {
		Q = 0
		goto u
	}
	aU = Fn9923(m, l0)
	a = m.M
	Q = aU
u:
	e = Q
	goto c
q:
	if u(h) < 16 {
		goto b
	}
	aN = Fn10168(m, l1, O, 16, 512)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto d
	}
	goto b
r:
	if u(h) < 5 {
		goto b
	}
	aL = Fn10168(m, l1, f+4, g+-4, 512)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto d
	}
	goto b
t:
	bL = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 13, 8)))
	R = f + t<<4
	bM = *D(p.Add(a, base.MemoryEA(m, v(u(R+-3)), 0, 8)))
	if base.F64_ne(bL, bM) != 0 {
		goto v
	}
	bN = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 21, 8)))
	bO = *D(p.Add(a, base.MemoryEA(m, v(u(R+5)), 0, 8)))
	if base.F64_eq(bN, bO) != 0 {
		goto w
	}
v:
	aV = *I(p.Add(a, u(l0)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 664, 4)))
	aX = m.T0[aW].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = aX
	Fn52178(m, 3037, 0, c+16)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	S = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(S)
	if S != 0 {
		T = 0
		goto x
	}
	a0 = Fn9923(m, l0)
	a = m.M
	T = a0
x:
	e = T
	goto c
w:
	a1 = Fn10168(m, l1, O, h, 512)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto b
	}
	goto d
e:
	bw = Fn36690(m, c+104, l1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != 0 {
		goto j
	}
	by = *I(p.Add(a, u(l0)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 664, 4)))
	bA = m.T0[bz].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+96)) = bA
	Fn52178(m, 3037, 0, c+96)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	W = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(W)
	if W != 0 {
		X = 0
		goto y
	}
	bD = Fn9923(m, l0)
	a = m.M
	X = bD
y:
	e = X
	goto c
}
func Fn38025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var ax, c, L, ay, az, aA, aB, N, aC, aD, aE, aF, O, P, s, t i
	var aG, aH, Q, w, x, R, S, aI, aJ, y, T, d, z, U, V, W i
	var g, A, aK, aL, aM, aN, C, X, Y, aO, aP, aQ, Z, D, aR, aa i
	var aS, q, aT, ab, ac, E, aU, aV, aW, aX, r, aY, aZ, a0, a1, a2 i
	var a3, a4, ad, e, F, ae, af, ag, a5, a6, k, a7, a8, G, ah, ai i
	var a9, ba, bb, aj, K, bc, ak, bd, al, be, am, bf, bg, bh, bi, bj i
	var bk, bl, bm, an, ao, bn, bo, l, bp, bq, br, bs, n, bt, ap, bu i
	var bv, bw, bx, by, bz, bA, bB, aq, bC, f, bD, ar, as, bE, bF, bG i
	var bH, bI, bJ, bK, at, bL, bM, au, bN, bO, av, bP, bQ, aw, bR, o i
	var bS, bT j
	_, _ = bt, by
	ax = m.G0
	c = ax - 336
	m.G0 = c
	L = 1
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if ay != L {
		goto g
	}
	az = *I(p.Add(a, v(u(l2))+64))
	aA = *I(p.Add(a, v(u(l2))+68))
	if u(az+1) < u(aA) {
		o = L
		goto b
	}
g:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if aB != 1 {
		goto h
	}
	N = 1
	aC = *I(p.Add(a, v(u(l5))+64))
	aD = *I(p.Add(a, v(u(l5))+68))
	if u(aC+N) < u(aD) {
		o = N
		goto b
	}
h:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aF = *I(p.Add(a, v(u(l2))+12))
	O = 20
	P = aE + aF*O
	s = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 4))) = t
	*I(p.Add(a, v(u(c))+328)) = s
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aH = *I(p.Add(a, v(u(l5))+12))
	Q = aG + aH*O
	w = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	*I(p.Add(a, v(u(c))+324)) = x
	*I(p.Add(a, v(u(c))+320)) = w
	R = *I(p.Add(a, u(l5)))
	S = *I(p.Add(a, u(l2)))
	aI = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+316)) = aI
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+312)) = aJ
	y = 0
	*I(p.Add(a, v(u(c))+308)) = y
	*I(p.Add(a, v(u(c))+304)) = y
	*I(p.Add(a, v(u(c))+300)) = y
	T = c + 328
	d = c + 308
	z = c + 304
	U = c + 300
	V = c + 316
	W = c + 312
	g = 24
	A = l5 + g
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aL = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aK + aL*g
	aM = *I(p.Add(a, u(T)))
	aN = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = aM + aN*g + g
	C = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = C + g
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = C
	X = C
i:
	Y = *I(p.Add(a, u(d)))
	aO = *I(p.Add(a, u(U)))
	if Y == aO {
		Z = X
		goto j
	}
	aP = Fn29510(m, S, Y, l2+g, A, l9)
	a = m.M
	if aP != 0 {
		goto k
	}
	aQ = *I(p.Add(a, u(z)))
	Z = aQ
j:
	*I(p.Add(a, u(d))) = Z
	q = 1
	*B(p.Add(a, v(u(c))+296)) = b(q)
	*I(p.Add(a, v(u(c))+292)) = t
	*I(p.Add(a, v(u(c))+288)) = s
	aT = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+284)) = aT
	Fn29670(m, c+284, q)
	a = m.M
	ab = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+308)) = ab
	ac = 24
	*I(p.Add(a, v(u(c))+304)) = ab + ac
	E = l2 + ac
	Fn29670(m, c+284, 1)
	a = m.M
l:
	aU = *I(p.Add(a, v(u(c))+304))
	aV = *I(p.Add(a, v(u(c))+300))
	if aU == aV {
		o = q
		goto b
	}
	aW = *I(p.Add(a, v(u(c))+308))
	aX = Fn29510(m, 0-S, aW, E, A, l9)
	a = m.M
	if aX != 0 {
		o = q
		goto b
	}
	r = 0
	*B(p.Add(a, v(u(c))+280)) = b(r)
	aY = 1
	*B(p.Add(a, v(u(c))+276)) = b(aY)
	*I(p.Add(a, v(u(c))+272)) = t
	*I(p.Add(a, v(u(c))+268)) = s
	aZ = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+264)) = aZ
	a0 = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+260)) = a0
	a1 = *I(p.Add(a, v(u(c))+308))
	*I(p.Add(a, v(u(c))+256)) = a1
	a2 = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+252)) = a2
	*I(p.Add(a, v(u(c))+248)) = l2
	a3 = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+244)) = a3
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+240)) = a4
	*I(p.Add(a, v(u(c))+236)) = r
	*I(p.Add(a, v(u(c))+232)) = r
	*I(p.Add(a, v(u(c))+228)) = r
	ad = c + 320
	e = c + 236
	F = c + 232
	ae = c + 228
	af = c + 244
	ag = c + 240
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a6 = *I(p.Add(a, v(u(l5))+56))
	k = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = a5 + a6*k
	a7 = *I(p.Add(a, u(ad)))
	a8 = *I(p.Add(a, v(u(l5))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = a7 + a8*k + k
	G = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = G + k
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = G
	ah = G
m:
	ai = *I(p.Add(a, u(e)))
	a9 = *I(p.Add(a, u(ae)))
	if ai == a9 {
		aj = ah
		goto n
	}
	ba = Fn29510(m, R, ai, l5+k, E, l9)
	a = m.M
	if ba != 0 {
		goto o
	}
	bb = *I(p.Add(a, u(F)))
	aj = bb
n:
	*I(p.Add(a, u(e))) = aj
	al = 1
	*B(p.Add(a, v(u(c))+224)) = b(al)
	*I(p.Add(a, v(u(c))+220)) = x
	*I(p.Add(a, v(u(c))+216)) = w
	be = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = be
	Fn29670(m, c+212, al)
	a = m.M
	am = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+236)) = am
	*I(p.Add(a, v(u(c))+232)) = am + 24
	Fn29670(m, c+212, 1)
	a = m.M
p:
	bf = *I(p.Add(a, v(u(c))+232))
	bg = *I(p.Add(a, v(u(c))+228))
	if bf == bg {
		goto d
	}
	bh = *I(p.Add(a, v(u(c))+236))
	bi = Fn29510(m, 0-R, bh, A, E, l9)
	a = m.M
	if bi != 0 {
		goto d
	}
	if l0 != l3 {
		goto a
	}
	bj = *I(p.Add(a, v(u(l2))+12))
	bk = *I(p.Add(a, v(u(l5))+12))
	if bj != bk {
		goto a
	}
	bl = *I(p.Add(a, v(u(l2))+16))
	bm = *I(p.Add(a, v(u(l5))+16))
	if bl != bm {
		goto a
	}
	if l6 == 0 {
		goto q
	}
	an = *I(p.Add(a, v(u(c))+244))
	ao = *I(p.Add(a, v(u(c))+316))
	if l7 == 0 {
		goto r
	}
	if ao < an {
		goto e
	}
r:
	if ao < an {
		goto a
	}
f:
	bK = *I(p.Add(a, v(u(c))+236))
	at = 24
	*I(p.Add(a, v(u(c))+236)) = bK + at
	bL = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = bL + at
	bM = *I(p.Add(a, v(u(c))+244))
	au = 1
	*I(p.Add(a, v(u(c))+244)) = bM + au
	Fn29670(m, c+212, au)
	a = m.M
	bN = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = bN + 1
	goto p
b:
	m.G0 = c + 336
	return o
k:
	D = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = D + 24
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aa = 1
	*I(p.Add(a, u(V))) = aR + aa
	*I(p.Add(a, u(z))) = D
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	*I(p.Add(a, u(W))) = aS + aa
	X = D
	goto i
s:
	o = 0
	goto b
o:
	K = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = K + 24
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ak = 1
	*I(p.Add(a, u(af))) = bc + ak
	*I(p.Add(a, u(F))) = K
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = bd + ak
	ah = K
	goto m
d:
	bO = *I(p.Add(a, v(u(c))+308))
	av = 24
	*I(p.Add(a, v(u(c))+308)) = bO + av
	bP = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+304)) = bP + av
	bQ = *I(p.Add(a, v(u(c))+316))
	aw = 1
	*I(p.Add(a, v(u(c))+316)) = bQ + aw
	Fn29670(m, c+284, aw)
	a = m.M
	bR = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+312)) = bR + 1
	goto l
a:
	l = 0
	*B(p.Add(a, v(u(c))+208)) = b(l)
	*B(p.Add(a, v(u(c))+204)) = b(l)
	*I(p.Add(a, v(u(c))+200)) = x
	*I(p.Add(a, v(u(c))+196)) = w
	bp = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+192)) = bp
	bq = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+188)) = bq
	br = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+184)) = br
	bs = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+180)) = bs
	*I(p.Add(a, v(u(c))+176)) = l5
	n = c + 16
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 2))) = h(l)
	*I(p.Add(a, v(u(n))+24)) = -1
	*B(p.Add(a, v(u(n))+20)) = b(l)
	*I(p.Add(a, v(u(n))+16)) = l
	bt = Fn29511(m, c+48)
	a = m.M
	ap = -1
	*I(p.Add(a, v(u(c))+68)) = ap
	*I(p.Add(a, v(u(c))+52)) = l0
	*I(p.Add(a, v(u(c))+132)) = ap
	*I(p.Add(a, v(u(c))+116)) = l3
	bu = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+64)) = bu
	bS = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+56)) = bS
	bv = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+128)) = bv
	bT = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+120)) = bT
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 4, 4)))
	bx = *I(p.Add(a, u(l10)))
	by = Fn29491(m, c+248, c+176, n, l8, l9, l10)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto t
	}
	bA = *I(p.Add(a, v(u(l10))+4))
	*I(p.Add(a, v(u(c))+12)) = bA
	bB = *I(p.Add(a, u(l10)))
	*I(p.Add(a, v(u(c))+8)) = bB + (bw - bx)
	aq = c + 8
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	f = bC
u:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	if f == bD {
		goto v
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(f+32)), 0, 4)))
	if ar == 2 {
		goto w
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(f+96)), 0, 4)))
	if as != 2 {
		goto x
	}
w:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	Fn37903(m, bE)
	a = m.M
c:
	f = f + 160
	goto u
e:
	bn = *I(p.Add(a, v(u(c))+240))
	bo = *I(p.Add(a, v(u(c))+312))
	if bn == bo+1 {
		goto f
	}
	goto a
q:
	if l7 == 0 {
		goto a
	}
	goto e
t:
	return 0
y:
	if bJ != 0 {
		goto s
	}
	goto f
v:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bI)), 9, 1))))
	goto y
x:
	switch ar + -1 {
	case 0, 2:
		goto z
	default:
	}
	switch as + -1 {
	case 0, 2:
	default:
		goto c
	}
z:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(f+88)), 0, 4)))
	if bF != 0 {
		goto c
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(f+152)), 0, 4)))
	if bG != 0 {
		goto c
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	Fn37978(m, bH)
	a = m.M
	goto c
}
func Fn38664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, Q, aG, aH, e, R, aI, f, t, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, g, w, aT, S, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, j, x, a7, a8, a9, ba, bb, bc, bd, be, bf, bg i
	var k, D, d, bh, bi, bj, bk, bl, l, y, bm, bn, bo, bp, bq, br i
	var bs, bt, bu, bv, n, bw, T, bx, by, bz, bA, bB, bC, bD, bE, bF i
	var bG, bH, o, z, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, q, bS i
	var U, bT, bU, bV, V, bW, bX, bY, bZ, b0, b1, W, b2, b3, b4, E i
	var b5, b6, b7, b8, b9, X, Y, ca, Z, aa, cb, cc, cd, ce, cf, ab i
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv i
	var cw, cx, cy, ac, ad, cz, F, cA, cB, G, ae, r, af, J, ag, A i
	var ah, K, cC, ai, cD, cE, cF, cG, cH, aj, ak, cI, al, cJ, cK, cL i
	var cM, cN, cO, cP, cQ, cR, cS, am, cT, cU, cV, cW, cX, cY, cZ, c0 i
	var c1, c2, an, c3, c4, c5, c6, c7, c8, c9, ao, ap, da, aq, db, dc i
	var dd, de, df, dg, dh, di, dj, ar, dk, dl, dm, dn, do, dp, dq, dr i
	var ds, dt, du, dv, as, dw, dx, dy, at, au, dz, L, dA, dB, N, av i
	var s, aw, O, ax, C, ay, P, dC, az, dD, dE, dF, dG, dH, aA, aB i
	var dI, aC, dJ, dK, dL, dM, dN, dO, aD, aE, dP, dQ, dR, dS, dT, dU i
	var dV, dW, dX, dY, dZ, d0, aF, d1, d2 i
	_ = d2
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	if u(c+-5) < 4294967292 {
		goto n
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if Q != 0 {
		goto z
	}
	e = 1
A:
	*I(p.Add(a, v(u(l0))+20)) = l2 + 36
	R = 0
	aI = *I(p.Add(a, u(l0)))
	switch aI + -1 {
	case 0:
		goto B
	default:
		d = R
	case 2:
		goto C
	}
c:
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if bh != 1 {
		goto e
	}
	bi = *I(p.Add(a, v(u(l0))+28))
	switch bi + -1 {
	case 0:
		goto D
	default:
	case 2:
		goto E
	}
e:
	bH = i(*B(p.Add(a, v(u(l0))+36)))
	if bH != 1 {
		goto d
	}
	o = *I(p.Add(a, v(u(l0))+24))
	z = 0
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if bI != bJ {
		q = z
		goto f
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if bK != bL {
		q = z
		goto f
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if bM == bN {
		goto F
	}
	bO = Fn29699(m, l2+56)
	a = m.M
	if bO == 0 {
		q = z
		goto f
	}
	bP = *I(p.Add(a, v(u(o))+48))
	bQ = *I(p.Add(a, v(u(l2))+48))
	if bP+1 != bQ {
		q = z
		goto f
	}
F:
	bR = Fn29651(m, o, l2)
	a = m.M
	q = bR
f:
	if q != 0 {
		goto G
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 1))))
	if U == 70 {
		goto H
	}
	if U != 48 {
		goto I
	}
H:
	bT = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bT)
J:
	V = 0
	*B(p.Add(a, v(u(l0))+36)) = b(V)
	if e == V {
		goto o
	}
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if bW != 1 {
		goto k
	}
	bX = *I(p.Add(a, v(u(l1))+12))
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(bX)), 3, 1))))
	if bY != 70 {
		goto K
	}
	bZ = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bZ)
k:
	E = 0
	*I(p.Add(a, u(l0))) = E
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 2))) = h(E)
	*I(p.Add(a, v(u(l0))+32)) = E
	b5 = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+12)) = b5
o:
	switch c + -1 {
	default:
	case 1, 3:
		goto L
	}
	c7 = *I(p.Add(a, v(u(l0))+8))
	c8 = *I(p.Add(a, v(u(l0))+12))
	c9 = *I(p.Add(a, u(l0)))
	ao = 0
	if c != 1 {
		aq = ao
		goto M
	}
	ap = *I(p.Add(a, v(u(l0))+32))
	if ap == 0 {
		goto p
	}
	da = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 1))))
	if da != 1 {
		goto p
	}
	aq = ap + -1
M:
	*I(p.Add(a, v(u(l0))+32)) = aq
p:
	if base.B2i32(c7 == c8)&base.B2i32(c9 == ao) != 0 {
		goto N
	}
	if c != 3 {
		goto a
	}
	db = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if db != 2 {
		goto a
	}
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if dc&1 == 0 {
		goto a
	}
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	de = i(*B(p.Add(a, base.MemoryEA(m, v(u(dd)), 4, 1))))
	if de != 70 {
		goto O
	}
	df = 1
	*B(p.Add(a, v(u(l1))+9)) = b(df)
a:
	dW = *I(p.Add(a, v(u(l0))+32))
	if dW == 0 {
		goto P
	}
	dX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 1))))
	if dX != 1 {
		goto l
	}
P:
	dY = *I(p.Add(a, v(u(l2))+32))
	dZ = *I(p.Add(a, v(u(l0))+8))
	d0 = *I(p.Add(a, v(u(l0))+12))
	aF = Fn29701(m, dZ, d0, l2+100)
	a = m.M
	d1 = *I(p.Add(a, v(u(l0))+12))
	if aF == d1 {
		goto l
	}
	d2 = Fn29702(m, l0+8, aF)
	a = m.M
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = dY
l:
	*I(p.Add(a, v(u(l0))+28)) = c
	*I(p.Add(a, v(u(l0))+24)) = l2
n:
	return
z:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	e = base.B2i32(aG != aH)
	goto A
C:
	switch c + -2 {
	case 0, 2:
		goto Q
	case 1:
		goto R
	default:
		D = 0
	}
q:
	*I(p.Add(a, u(l0))) = 0
	d = D
	goto c
B:
	f = *I(p.Add(a, v(u(l0))+4))
	t = 0
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if aJ != aK {
		g = t
		goto g
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if aL != aM {
		g = t
		goto g
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if aN == aO {
		goto S
	}
	aP = Fn29699(m, l2+56)
	a = m.M
	if aP == 0 {
		g = t
		goto g
	}
	aQ = *I(p.Add(a, v(u(f))+48))
	aR = *I(p.Add(a, v(u(l2))+48))
	if aQ+1 != aR {
		g = t
		goto g
	}
S:
	aS = Fn29651(m, f, l2)
	a = m.M
	g = aS
g:
	if g != 0 {
		goto T
	}
	w = 0
	*I(p.Add(a, u(l0))) = w
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 2, 1))))
	if S == 70 {
		goto U
	}
	if S != 48 {
		goto V
	}
U:
	aU = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aU)
W:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if e&base.B2i32(aX != 0) != 1 {
		d = w
		goto c
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if aY != 1 {
		d = w
		goto c
	}
	aZ = *I(p.Add(a, v(u(l1))+12))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 5, 1))))
	if a0 != 70 {
		goto X
	}
	a1 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(a1)
Y:
	d = w
	goto c
T:
	switch c + -2 {
	case 0, 2:
		goto Z
	default:
		d = R
		goto c
	}
V:
	aV = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((aV+-58)&255) {
		goto aa
	}
	aW = 49
	*B(p.Add(a, v(u(l1))+2)) = b(aW)
aa:
	goto W
X:
	a2 = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((a2+-58)&255) {
		goto ab
	}
	a3 = 48
	*B(p.Add(a, v(u(l1))+5)) = b(a3)
ab:
	goto Y
Z:
	*I(p.Add(a, u(l0))) = 0
	d = 1
	goto c
Q:
	j = *I(p.Add(a, v(u(l0))+4))
	x = 0
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 40, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if a7 != a8 {
		k = x
		goto h
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 44, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if a9 != ba {
		k = x
		goto h
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 48, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if bb == bc {
		goto ac
	}
	bd = Fn29699(m, l2+56)
	a = m.M
	if bd == 0 {
		k = x
		goto h
	}
	be = *I(p.Add(a, v(u(j))+48))
	bf = *I(p.Add(a, v(u(l2))+48))
	if be+1 != bf {
		k = x
		goto h
	}
ac:
	bg = Fn29651(m, j, l2)
	a = m.M
	k = bg
h:
	D = k
	goto q
R:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 40, 4)))
	if a4 != a6 {
		D = 0
		goto q
	}
	goto n
m:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(bw)), 2, 1))))
	if T == 70 {
		goto ad
	}
	if T != 48 {
		goto ae
	}
ad:
	bx = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bx)
af:
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 45, 1))))
	if bA != 1 {
		goto r
	}
	bB = *I(p.Add(a, v(u(l1))+12))
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 5, 1))))
	if bC != 70 {
		goto ag
	}
	bD = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bD)
r:
	bG = 0
	*H(p.Add(a, v(u(l0))+44)) = h(bG)
	goto e
D:
	l = *I(p.Add(a, v(u(l0))+24))
	y = 0
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if bm != bn {
		n = y
		goto i
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if bo != bp {
		n = y
		goto i
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if bq == br {
		goto ah
	}
	bs = Fn29699(m, l2+56)
	a = m.M
	if bs == 0 {
		n = y
		goto i
	}
	bt = *I(p.Add(a, v(u(l))+48))
	bu = *I(p.Add(a, v(u(l2))+48))
	if bt+1 != bu {
		n = y
		goto i
	}
ah:
	bv = Fn29651(m, l, l2)
	a = m.M
	n = bv
i:
	if n != 0 {
		goto e
	}
	goto m
E:
	if c != 3 {
		goto m
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	bk = *I(p.Add(a, v(u(l0))+24))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 40, 4)))
	if bj != bl {
		goto m
	}
	goto e
ae:
	by = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((by+-58)&255) {
		goto ai
	}
	bz = 49
	*B(p.Add(a, v(u(l1))+2)) = b(bz)
ai:
	goto af
ag:
	bE = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((bE+-58)&255) {
		goto aj
	}
	bF = 48
	*B(p.Add(a, v(u(l1))+5)) = b(bF)
aj:
	goto r
d:
	if e == 0 {
		goto o
	}
	goto k
G:
	switch c + -1 {
	case 0:
		goto ak
	default:
		goto d
	case 3:
		goto s
	}
I:
	bU = i(*B(p.Add(a, u(l1))))
	if 246 < u((bU+-58)&255) {
		goto al
	}
	bV = 49
	*B(p.Add(a, u(l1))) = b(bV)
al:
	goto J
K:
	b0 = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((b0+-58)&255) {
		goto am
	}
	b1 = 48
	*B(p.Add(a, v(u(l1))+3)) = b(b1)
am:
	goto k
s:
	b4 = 0
	*B(p.Add(a, v(u(l0))+36)) = b(b4)
	goto d
ak:
	W = *I(p.Add(a, v(u(l0))+40))
	if W == 0 {
		goto d
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if b2 != b3 {
		goto d
	}
	goto s
L:
	b6 = *I(p.Add(a, v(u(l0))+12))
	b7 = *I(p.Add(a, v(u(l0))+8))
	b8 = i(*B(p.Add(a, v(u(l0))+44)))
	Fn38758(m, l0, l2)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto t
	}
	X = e | b8
	if c != 2 {
		goto an
	}
	Y = *I(p.Add(a, v(u(l0))+32))
	if Y != 0 {
		goto ao
	}
	aa = 0
ap:
	if aa != 0 {
		goto j
	}
	cb = i(*B(p.Add(a, v(u(l0))+36)))
	if cb&1 != 0 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+40)) = l2 + 100
	cc = 1
	*B(p.Add(a, v(u(l0))+36)) = b(cc)
j:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if 1 < u(cj+-1) {
		goto u
	}
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if ck&1 == 0 {
		goto u
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(cl)), 4, 1))))
	if cm != 70 {
		goto aq
	}
	cn = 1
	*B(p.Add(a, v(u(l1))+9)) = b(cn)
b:
	c6 = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 2))) = h(c6)
	goto l
t:
	return
an:
	if X&1 != 0 {
		goto ar
	}
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 1))))
	if cd != 0 {
		goto as
	}
ar:
	ce = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, v(u(l0))+32)) = ce + 1
as:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(cf)), 1, 1))))
	if ab == 70 {
		goto at
	}
	if ab != 48 {
		goto au
	}
at:
	cg = 1
	*B(p.Add(a, v(u(l1))+9)) = b(cg)
av:
	goto j
ao:
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 1))))
	if ca != 1 {
		goto j
	}
	Z = Y + -1
	*I(p.Add(a, v(u(l0))+32)) = Z
	aa = base.B2i32(Z != 0)
	goto ap
au:
	ch = i(*B(p.Add(a, v(u(l1))+1)))
	if 246 < u((ch+-58)&255) {
		goto aw
	}
	ci = 49
	*B(p.Add(a, v(u(l1))+1)) = b(ci)
aw:
	goto av
u:
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(cq)), 1, 1))))
	if cr != 70 {
		goto ax
	}
	cs = 1
	*B(p.Add(a, v(u(l1))+9)) = b(cs)
ay:
	if d|base.B2i32(b7 != b6) != 0 {
		goto b
	}
	cv = *I(p.Add(a, v(u(l2))+88))
	if cv == 1 {
		goto b
	}
	if X&1 == 0 {
		goto az
	}
	cw = *I(p.Add(a, v(u(l2))+88))
	if cw == 1 {
		aj = 0
		goto v
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	ac = cx + cy*44
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if -1 < ad {
		goto aA
	}
	F = ac + 4
aB:
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	cB = *I(p.Add(a, v(u(l2))+48))
	G = 24
	ae = cA + cB*G
	r = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	af = 0
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	ag = -24
	A = r + (af-J)*G + ag
	ah = *I(p.Add(a, v(u(F))+4))
	K = r + (J^-1)*G + ag
	cC = Fn38170(m, l2, K)
	a = m.M
	if cC == af {
		goto aC
	}
	ai = -24
	cD = base.I32_div_s(ah-r, ai)
	cE = base.I32_rem_u_s(J+1, cD+-1)
	cF = Fn38171(m, r, r+(0-cE)*24, ah, l6)
	a = m.M
	cG = Fn38172(m, A, l2, ae, A, K, cF+ai, l6)
	a = m.M
	ak = cG
aD:
	if ak == 0 {
		goto aE
	}
	cI = *I(p.Add(a, v(u(l1))+12))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(cI)), 0, 1))))
	if al == 70 {
		goto aF
	}
	if al != 48 {
		goto aG
	}
aF:
	cJ = 1
	*B(p.Add(a, v(u(l1))+9)) = b(cJ)
aH:
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if cM == 0 {
		goto b
	}
	cN = *I(p.Add(a, v(u(l1))+12))
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(cN)), 3, 1))))
	if cO != 70 {
		goto aI
	}
	cP = 1
	*B(p.Add(a, v(u(l1))+9)) = b(cP)
aJ:
	goto b
aq:
	co = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((co+-58)&255) {
		goto aK
	}
	cp = 48
	*B(p.Add(a, v(u(l1))+4)) = b(cp)
aK:
	goto b
ax:
	ct = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((ct+-58)&255) {
		goto aL
	}
	cu = 48
	*B(p.Add(a, v(u(l1))+1)) = b(cu)
aL:
	goto ay
az:
	c2 = *I(p.Add(a, v(u(l1))+12))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(c2)), 2, 1))))
	if an == 70 {
		goto aM
	}
	if an != 48 {
		goto aN
	}
aM:
	c3 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(c3)
aO:
	goto b
aE:
	cS = *I(p.Add(a, v(u(l1))+12))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(cS)), 2, 1))))
	if am == 70 {
		goto aP
	}
	if am != 48 {
		goto aQ
	}
aP:
	cT = 1
	*B(p.Add(a, v(u(l1))+9)) = b(cT)
aR:
	cW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if cW == 0 {
		goto b
	}
	cX = *I(p.Add(a, v(u(l1))+12))
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(cX)), 5, 1))))
	if cY != 70 {
		goto aS
	}
	cZ = 1
	*B(p.Add(a, v(u(l1))+9)) = b(cZ)
aT:
	goto b
v:
	ak = aj
	goto aD
aA:
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 28, 4)))
	F = cz + ad*24
	goto aB
aC:
	cH = Fn38173(m, A, l2, ae, A, l2, K, l6)
	a = m.M
	aj = cH
	goto v
aG:
	cK = i(*B(p.Add(a, u(l1))))
	if 246 < u((cK+-58)&255) {
		goto aU
	}
	cL = 49
	*B(p.Add(a, u(l1))) = b(cL)
aU:
	goto aH
aI:
	cQ = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((cQ+-58)&255) {
		goto aV
	}
	cR = 48
	*B(p.Add(a, v(u(l1))+3)) = b(cR)
aV:
	goto aJ
aQ:
	cU = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((cU+-58)&255) {
		goto aW
	}
	cV = 49
	*B(p.Add(a, v(u(l1))+2)) = b(cV)
aW:
	goto aR
aS:
	c0 = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((c0+-58)&255) {
		goto aX
	}
	c1 = 48
	*B(p.Add(a, v(u(l1))+5)) = b(c1)
aX:
	goto aT
aN:
	c4 = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((c4+-58)&255) {
		goto aY
	}
	c5 = 49
	*B(p.Add(a, v(u(l1))+2)) = b(c5)
aY:
	goto aO
N:
	di = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	ar = base.B2i32(u(di+-1) < 2) & dj
	if ar != 1 {
		goto aZ
	}
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	dl = i(*B(p.Add(a, base.MemoryEA(m, v(u(dk)), 4, 1))))
	if dl != 70 {
		goto a0
	}
	dm = 1
	*B(p.Add(a, v(u(l1))+9)) = b(dm)
w:
	du = *I(p.Add(a, v(u(l2))+88))
	if du == 1 {
		goto a
	}
	dv = i(*B(p.Add(a, v(u(l0))+44)))
	as = e | dv
	if as&1 == 0 {
		goto x
	}
	dw = *I(p.Add(a, v(u(l2))+88))
	if dw == 1 {
		aA = 0
		goto y
	}
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	at = dx + dy*44
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if -1 < au {
		goto a1
	}
	L = at + 4
a2:
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	dB = *I(p.Add(a, v(u(l2))+48))
	N = 24
	av = dA + dB*N
	s = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aw = 0
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	ax = -24
	C = s + (aw-O)*N + ax
	ay = *I(p.Add(a, v(u(L))+4))
	P = s + (O^-1)*N + ax
	dC = Fn38170(m, l2, P)
	a = m.M
	if dC == aw {
		goto a3
	}
	az = -24
	dD = base.I32_div_s(ay-s, az)
	dE = base.I32_rem_u_s(O+1, dD+-1)
	dF = Fn38171(m, s, s+(0-dE)*24, ay, l6)
	a = m.M
	dG = Fn38172(m, C, l2, av, C, P, dF+az, l6)
	a = m.M
	aB = dG
a4:
	if aB == 0 {
		goto x
	}
	dI = *I(p.Add(a, v(u(l1))+12))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(dI)), 0, 1))))
	if aC == 70 {
		goto a5
	}
	if aC != 48 {
		goto a6
	}
a5:
	dJ = 1
	*B(p.Add(a, v(u(l1))+9)) = b(dJ)
a7:
	Fn38758(m, l0, l2)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto t
	}
	dN = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 2))) = h(dN)
	aD = 1
a8:
	aE = 1
	if (base.B2i32(c == 3)|(ar^aE))&as != aE {
		goto a
	}
	dP = i(*B(p.Add(a, u(l5))))
	if dP != 1 {
		goto a
	}
	if aD == 0 {
		goto a9
	}
	dQ = *I(p.Add(a, v(u(l1))+12))
	dR = i(*B(p.Add(a, base.MemoryEA(m, v(u(dQ)), 3, 1))))
	if dR != 70 {
		goto ba
	}
	dS = 1
	*B(p.Add(a, v(u(l1))+9)) = b(dS)
bb:
	goto a
O:
	dg = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((dg+-58)&255) {
		goto bc
	}
	dh = 48
	*B(p.Add(a, v(u(l1))+4)) = b(dh)
bc:
	goto a
aZ:
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	dq = i(*B(p.Add(a, base.MemoryEA(m, v(u(dp)), 1, 1))))
	if dq != 70 {
		goto bd
	}
	dr = 1
	*B(p.Add(a, v(u(l1))+9)) = b(dr)
be:
	goto w
a0:
	dn = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((dn+-58)&255) {
		goto bf
	}
	do = 48
	*B(p.Add(a, v(u(l1))+4)) = b(do)
bf:
	goto w
bd:
	ds = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((ds+-58)&255) {
		goto bg
	}
	dt = 48
	*B(p.Add(a, v(u(l1))+1)) = b(dt)
bg:
	goto be
x:
	dO = 1
	*B(p.Add(a, v(u(l0))+44)) = b(dO)
	aD = 0
	goto a8
y:
	aB = aA
	goto a4
a1:
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 28, 4)))
	L = dz + au*24
	goto a2
a3:
	dH = Fn38173(m, C, l2, av, C, l2, P, l6)
	a = m.M
	aA = dH
	goto y
a6:
	dK = i(*B(p.Add(a, u(l1))))
	if 246 < u((dK+-58)&255) {
		goto bh
	}
	dL = 49
	*B(p.Add(a, u(l1))) = b(dL)
bh:
	goto a7
a9:
	dV = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 45, 1))) = b(dV)
	goto a
ba:
	dT = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((dT+-58)&255) {
		goto bi
	}
	dU = 48
	*B(p.Add(a, v(u(l1))+3)) = b(dU)
bi:
	goto bb
}
func Fn38907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, Q, aG, aH, e, R, aI, f, t, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, g, w, aT, S, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, j, x, a7, a8, a9, ba, bb, bc, bd, be, bf, bg i
	var k, D, d, bh, bi, bj, bk, bl, l, y, bm, bn, bo, bp, bq, br i
	var bs, bt, bu, bv, n, bw, T, bx, by, bz, bA, bB, bC, bD, bE, bF i
	var bG, bH, o, z, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, q, bS i
	var U, bT, bU, bV, V, bW, bX, bY, bZ, b0, b1, W, b2, b3, b4, E i
	var b5, b6, b7, b8, b9, X, Y, ca, Z, aa, cb, cc, cd, ce, cf, ab i
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv i
	var cw, cx, cy, ac, ad, cz, F, cA, cB, G, ae, r, af, J, ag, A i
	var ah, K, cC, ai, cD, cE, cF, cG, cH, aj, ak, cI, al, cJ, cK, cL i
	var cM, cN, cO, cP, cQ, cR, cS, am, cT, cU, cV, cW, cX, cY, cZ, c0 i
	var c1, c2, an, c3, c4, c5, c6, c7, c8, c9, ao, ap, da, aq, db, dc i
	var dd, de, df, dg, dh, di, dj, ar, dk, dl, dm, dn, do, dp, dq, dr i
	var ds, dt, du, dv, as, dw, dx, dy, at, au, dz, L, dA, dB, N, av i
	var s, aw, O, ax, C, ay, P, dC, az, dD, dE, dF, dG, dH, aA, aB i
	var dI, aC, dJ, dK, dL, dM, dN, dO, aD, aE, dP, dQ, dR, dS, dT, dU i
	var dV, dW, dX, dY, dZ, d0, aF, d1, d2 i
	_ = d2
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	if u(c+-5) < 4294967292 {
		goto n
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if Q != 0 {
		goto z
	}
	e = 1
A:
	*I(p.Add(a, v(u(l0))+20)) = l2 + 36
	R = 0
	aI = *I(p.Add(a, u(l0)))
	switch aI + -1 {
	case 0:
		goto B
	default:
		d = R
	case 2:
		goto C
	}
c:
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if bh != 1 {
		goto e
	}
	bi = *I(p.Add(a, v(u(l0))+28))
	switch bi + -1 {
	case 0:
		goto D
	default:
	case 2:
		goto E
	}
e:
	bH = i(*B(p.Add(a, v(u(l0))+36)))
	if bH != 1 {
		goto d
	}
	o = *I(p.Add(a, v(u(l0))+24))
	z = 0
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if bI != bJ {
		q = z
		goto f
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if bK != bL {
		q = z
		goto f
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if bM == bN {
		goto F
	}
	bO = Fn29699(m, l2+56)
	a = m.M
	if bO == 0 {
		q = z
		goto f
	}
	bP = *I(p.Add(a, v(u(o))+48))
	bQ = *I(p.Add(a, v(u(l2))+48))
	if bP+1 != bQ {
		q = z
		goto f
	}
F:
	bR = Fn30112(m, o, l2)
	a = m.M
	q = bR
f:
	if q != 0 {
		goto G
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 1))))
	if U == 70 {
		goto H
	}
	if U != 48 {
		goto I
	}
H:
	bT = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bT)
J:
	V = 0
	*B(p.Add(a, v(u(l0))+36)) = b(V)
	if e == V {
		goto o
	}
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if bW != 1 {
		goto k
	}
	bX = *I(p.Add(a, v(u(l1))+12))
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(bX)), 3, 1))))
	if bY != 70 {
		goto K
	}
	bZ = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bZ)
k:
	E = 0
	*I(p.Add(a, u(l0))) = E
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 2))) = h(E)
	*I(p.Add(a, v(u(l0))+32)) = E
	b5 = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+12)) = b5
o:
	switch c + -1 {
	default:
	case 1, 3:
		goto L
	}
	c7 = *I(p.Add(a, v(u(l0))+8))
	c8 = *I(p.Add(a, v(u(l0))+12))
	c9 = *I(p.Add(a, u(l0)))
	ao = 0
	if c != 1 {
		aq = ao
		goto M
	}
	ap = *I(p.Add(a, v(u(l0))+32))
	if ap == 0 {
		goto p
	}
	da = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 1))))
	if da != 1 {
		goto p
	}
	aq = ap + -1
M:
	*I(p.Add(a, v(u(l0))+32)) = aq
p:
	if base.B2i32(c7 == c8)&base.B2i32(c9 == ao) != 0 {
		goto N
	}
	if c != 3 {
		goto a
	}
	db = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if db != 2 {
		goto a
	}
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if dc&1 == 0 {
		goto a
	}
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	de = i(*B(p.Add(a, base.MemoryEA(m, v(u(dd)), 4, 1))))
	if de != 70 {
		goto O
	}
	df = 1
	*B(p.Add(a, v(u(l1))+9)) = b(df)
a:
	dW = *I(p.Add(a, v(u(l0))+32))
	if dW == 0 {
		goto P
	}
	dX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 1))))
	if dX != 1 {
		goto l
	}
P:
	dY = *I(p.Add(a, v(u(l2))+32))
	dZ = *I(p.Add(a, v(u(l0))+8))
	d0 = *I(p.Add(a, v(u(l0))+12))
	aF = Fn30139(m, dZ, d0, l2+100)
	a = m.M
	d1 = *I(p.Add(a, v(u(l0))+12))
	if aF == d1 {
		goto l
	}
	d2 = Fn30140(m, l0+8, aF)
	a = m.M
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = dY
l:
	*I(p.Add(a, v(u(l0))+28)) = c
	*I(p.Add(a, v(u(l0))+24)) = l2
n:
	return
z:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	e = base.B2i32(aG != aH)
	goto A
C:
	switch c + -2 {
	case 0, 2:
		goto Q
	case 1:
		goto R
	default:
		D = 0
	}
q:
	*I(p.Add(a, u(l0))) = 0
	d = D
	goto c
B:
	f = *I(p.Add(a, v(u(l0))+4))
	t = 0
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if aJ != aK {
		g = t
		goto g
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if aL != aM {
		g = t
		goto g
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if aN == aO {
		goto S
	}
	aP = Fn29699(m, l2+56)
	a = m.M
	if aP == 0 {
		g = t
		goto g
	}
	aQ = *I(p.Add(a, v(u(f))+48))
	aR = *I(p.Add(a, v(u(l2))+48))
	if aQ+1 != aR {
		g = t
		goto g
	}
S:
	aS = Fn30112(m, f, l2)
	a = m.M
	g = aS
g:
	if g != 0 {
		goto T
	}
	w = 0
	*I(p.Add(a, u(l0))) = w
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 2, 1))))
	if S == 70 {
		goto U
	}
	if S != 48 {
		goto V
	}
U:
	aU = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aU)
W:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if e&base.B2i32(aX != 0) != 1 {
		d = w
		goto c
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if aY != 1 {
		d = w
		goto c
	}
	aZ = *I(p.Add(a, v(u(l1))+12))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 5, 1))))
	if a0 != 70 {
		goto X
	}
	a1 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(a1)
Y:
	d = w
	goto c
T:
	switch c + -2 {
	case 0, 2:
		goto Z
	default:
		d = R
		goto c
	}
V:
	aV = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((aV+-58)&255) {
		goto aa
	}
	aW = 49
	*B(p.Add(a, v(u(l1))+2)) = b(aW)
aa:
	goto W
X:
	a2 = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((a2+-58)&255) {
		goto ab
	}
	a3 = 48
	*B(p.Add(a, v(u(l1))+5)) = b(a3)
ab:
	goto Y
Z:
	*I(p.Add(a, u(l0))) = 0
	d = 1
	goto c
Q:
	j = *I(p.Add(a, v(u(l0))+4))
	x = 0
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 40, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if a7 != a8 {
		k = x
		goto h
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 44, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if a9 != ba {
		k = x
		goto h
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 48, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if bb == bc {
		goto ac
	}
	bd = Fn29699(m, l2+56)
	a = m.M
	if bd == 0 {
		k = x
		goto h
	}
	be = *I(p.Add(a, v(u(j))+48))
	bf = *I(p.Add(a, v(u(l2))+48))
	if be+1 != bf {
		k = x
		goto h
	}
ac:
	bg = Fn30112(m, j, l2)
	a = m.M
	k = bg
h:
	D = k
	goto q
R:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 40, 4)))
	if a4 != a6 {
		D = 0
		goto q
	}
	goto n
m:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(bw)), 2, 1))))
	if T == 70 {
		goto ad
	}
	if T != 48 {
		goto ae
	}
ad:
	bx = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bx)
af:
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 45, 1))))
	if bA != 1 {
		goto r
	}
	bB = *I(p.Add(a, v(u(l1))+12))
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 5, 1))))
	if bC != 70 {
		goto ag
	}
	bD = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bD)
r:
	bG = 0
	*H(p.Add(a, v(u(l0))+44)) = h(bG)
	goto e
D:
	l = *I(p.Add(a, v(u(l0))+24))
	y = 0
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if bm != bn {
		n = y
		goto i
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if bo != bp {
		n = y
		goto i
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if bq == br {
		goto ah
	}
	bs = Fn29699(m, l2+56)
	a = m.M
	if bs == 0 {
		n = y
		goto i
	}
	bt = *I(p.Add(a, v(u(l))+48))
	bu = *I(p.Add(a, v(u(l2))+48))
	if bt+1 != bu {
		n = y
		goto i
	}
ah:
	bv = Fn30112(m, l, l2)
	a = m.M
	n = bv
i:
	if n != 0 {
		goto e
	}
	goto m
E:
	if c != 3 {
		goto m
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	bk = *I(p.Add(a, v(u(l0))+24))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 40, 4)))
	if bj != bl {
		goto m
	}
	goto e
ae:
	by = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((by+-58)&255) {
		goto ai
	}
	bz = 49
	*B(p.Add(a, v(u(l1))+2)) = b(bz)
ai:
	goto af
ag:
	bE = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((bE+-58)&255) {
		goto aj
	}
	bF = 48
	*B(p.Add(a, v(u(l1))+5)) = b(bF)
aj:
	goto r
d:
	if e == 0 {
		goto o
	}
	goto k
G:
	switch c + -1 {
	case 0:
		goto ak
	default:
		goto d
	case 3:
		goto s
	}
I:
	bU = i(*B(p.Add(a, u(l1))))
	if 246 < u((bU+-58)&255) {
		goto al
	}
	bV = 49
	*B(p.Add(a, u(l1))) = b(bV)
al:
	goto J
K:
	b0 = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((b0+-58)&255) {
		goto am
	}
	b1 = 48
	*B(p.Add(a, v(u(l1))+3)) = b(b1)
am:
	goto k
s:
	b4 = 0
	*B(p.Add(a, v(u(l0))+36)) = b(b4)
	goto d
ak:
	W = *I(p.Add(a, v(u(l0))+40))
	if W == 0 {
		goto d
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if b2 != b3 {
		goto d
	}
	goto s
L:
	b6 = *I(p.Add(a, v(u(l0))+12))
	b7 = *I(p.Add(a, v(u(l0))+8))
	b8 = i(*B(p.Add(a, v(u(l0))+44)))
	Fn39001(m, l0, l2)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto t
	}
	X = e | b8
	if c != 2 {
		goto an
	}
	Y = *I(p.Add(a, v(u(l0))+32))
	if Y != 0 {
		goto ao
	}
	aa = 0
ap:
	if aa != 0 {
		goto j
	}
	cb = i(*B(p.Add(a, v(u(l0))+36)))
	if cb&1 != 0 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+40)) = l2 + 100
	cc = 1
	*B(p.Add(a, v(u(l0))+36)) = b(cc)
j:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if 1 < u(cj+-1) {
		goto u
	}
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if ck&1 == 0 {
		goto u
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(cl)), 4, 1))))
	if cm != 70 {
		goto aq
	}
	cn = 1
	*B(p.Add(a, v(u(l1))+9)) = b(cn)
b:
	c6 = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 2))) = h(c6)
	goto l
t:
	return
an:
	if X&1 != 0 {
		goto ar
	}
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 1))))
	if cd != 0 {
		goto as
	}
ar:
	ce = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, v(u(l0))+32)) = ce + 1
as:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(cf)), 1, 1))))
	if ab == 70 {
		goto at
	}
	if ab != 48 {
		goto au
	}
at:
	cg = 1
	*B(p.Add(a, v(u(l1))+9)) = b(cg)
av:
	goto j
ao:
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 1))))
	if ca != 1 {
		goto j
	}
	Z = Y + -1
	*I(p.Add(a, v(u(l0))+32)) = Z
	aa = base.B2i32(Z != 0)
	goto ap
au:
	ch = i(*B(p.Add(a, v(u(l1))+1)))
	if 246 < u((ch+-58)&255) {
		goto aw
	}
	ci = 49
	*B(p.Add(a, v(u(l1))+1)) = b(ci)
aw:
	goto av
u:
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(cq)), 1, 1))))
	if cr != 70 {
		goto ax
	}
	cs = 1
	*B(p.Add(a, v(u(l1))+9)) = b(cs)
ay:
	if d|base.B2i32(b7 != b6) != 0 {
		goto b
	}
	cv = *I(p.Add(a, v(u(l2))+88))
	if cv == 1 {
		goto b
	}
	if X&1 == 0 {
		goto az
	}
	cw = *I(p.Add(a, v(u(l2))+88))
	if cw == 1 {
		aj = 0
		goto v
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	ac = cx + cy*44
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if -1 < ad {
		goto aA
	}
	F = ac + 4
aB:
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	cB = *I(p.Add(a, v(u(l2))+48))
	G = 24
	ae = cA + cB*G
	r = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	af = 0
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	ag = -24
	A = r + (af-J)*G + ag
	ah = *I(p.Add(a, v(u(F))+4))
	K = r + (J^-1)*G + ag
	cC = Fn30294(m, l2, K)
	a = m.M
	if cC == af {
		goto aC
	}
	ai = -24
	cD = base.I32_div_s(ah-r, ai)
	cE = base.I32_rem_u_s(J+1, cD+-1)
	cF = Fn38477(m, r, r+(0-cE)*24, ah, l6)
	a = m.M
	cG = Fn38478(m, A, l2, ae, A, K, cF+ai, l6)
	a = m.M
	ak = cG
aD:
	if ak == 0 {
		goto aE
	}
	cI = *I(p.Add(a, v(u(l1))+12))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(cI)), 0, 1))))
	if al == 70 {
		goto aF
	}
	if al != 48 {
		goto aG
	}
aF:
	cJ = 1
	*B(p.Add(a, v(u(l1))+9)) = b(cJ)
aH:
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if cM == 0 {
		goto b
	}
	cN = *I(p.Add(a, v(u(l1))+12))
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(cN)), 3, 1))))
	if cO != 70 {
		goto aI
	}
	cP = 1
	*B(p.Add(a, v(u(l1))+9)) = b(cP)
aJ:
	goto b
aq:
	co = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((co+-58)&255) {
		goto aK
	}
	cp = 48
	*B(p.Add(a, v(u(l1))+4)) = b(cp)
aK:
	goto b
ax:
	ct = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((ct+-58)&255) {
		goto aL
	}
	cu = 48
	*B(p.Add(a, v(u(l1))+1)) = b(cu)
aL:
	goto ay
az:
	c2 = *I(p.Add(a, v(u(l1))+12))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(c2)), 2, 1))))
	if an == 70 {
		goto aM
	}
	if an != 48 {
		goto aN
	}
aM:
	c3 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(c3)
aO:
	goto b
aE:
	cS = *I(p.Add(a, v(u(l1))+12))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(cS)), 2, 1))))
	if am == 70 {
		goto aP
	}
	if am != 48 {
		goto aQ
	}
aP:
	cT = 1
	*B(p.Add(a, v(u(l1))+9)) = b(cT)
aR:
	cW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if cW == 0 {
		goto b
	}
	cX = *I(p.Add(a, v(u(l1))+12))
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(cX)), 5, 1))))
	if cY != 70 {
		goto aS
	}
	cZ = 1
	*B(p.Add(a, v(u(l1))+9)) = b(cZ)
aT:
	goto b
v:
	ak = aj
	goto aD
aA:
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 28, 4)))
	F = cz + ad*24
	goto aB
aC:
	cH = Fn38479(m, A, l2, ae, A, l2, K, l6)
	a = m.M
	aj = cH
	goto v
aG:
	cK = i(*B(p.Add(a, u(l1))))
	if 246 < u((cK+-58)&255) {
		goto aU
	}
	cL = 49
	*B(p.Add(a, u(l1))) = b(cL)
aU:
	goto aH
aI:
	cQ = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((cQ+-58)&255) {
		goto aV
	}
	cR = 48
	*B(p.Add(a, v(u(l1))+3)) = b(cR)
aV:
	goto aJ
aQ:
	cU = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((cU+-58)&255) {
		goto aW
	}
	cV = 49
	*B(p.Add(a, v(u(l1))+2)) = b(cV)
aW:
	goto aR
aS:
	c0 = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((c0+-58)&255) {
		goto aX
	}
	c1 = 48
	*B(p.Add(a, v(u(l1))+5)) = b(c1)
aX:
	goto aT
aN:
	c4 = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((c4+-58)&255) {
		goto aY
	}
	c5 = 49
	*B(p.Add(a, v(u(l1))+2)) = b(c5)
aY:
	goto aO
N:
	di = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	ar = base.B2i32(u(di+-1) < 2) & dj
	if ar != 1 {
		goto aZ
	}
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	dl = i(*B(p.Add(a, base.MemoryEA(m, v(u(dk)), 4, 1))))
	if dl != 70 {
		goto a0
	}
	dm = 1
	*B(p.Add(a, v(u(l1))+9)) = b(dm)
w:
	du = *I(p.Add(a, v(u(l2))+88))
	if du == 1 {
		goto a
	}
	dv = i(*B(p.Add(a, v(u(l0))+44)))
	as = e | dv
	if as&1 == 0 {
		goto x
	}
	dw = *I(p.Add(a, v(u(l2))+88))
	if dw == 1 {
		aA = 0
		goto y
	}
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	at = dx + dy*44
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if -1 < au {
		goto a1
	}
	L = at + 4
a2:
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	dB = *I(p.Add(a, v(u(l2))+48))
	N = 24
	av = dA + dB*N
	s = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	aw = 0
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	ax = -24
	C = s + (aw-O)*N + ax
	ay = *I(p.Add(a, v(u(L))+4))
	P = s + (O^-1)*N + ax
	dC = Fn30294(m, l2, P)
	a = m.M
	if dC == aw {
		goto a3
	}
	az = -24
	dD = base.I32_div_s(ay-s, az)
	dE = base.I32_rem_u_s(O+1, dD+-1)
	dF = Fn38477(m, s, s+(0-dE)*24, ay, l6)
	a = m.M
	dG = Fn38478(m, C, l2, av, C, P, dF+az, l6)
	a = m.M
	aB = dG
a4:
	if aB == 0 {
		goto x
	}
	dI = *I(p.Add(a, v(u(l1))+12))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(dI)), 0, 1))))
	if aC == 70 {
		goto a5
	}
	if aC != 48 {
		goto a6
	}
a5:
	dJ = 1
	*B(p.Add(a, v(u(l1))+9)) = b(dJ)
a7:
	Fn39001(m, l0, l2)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto t
	}
	dN = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 2))) = h(dN)
	aD = 1
a8:
	aE = 1
	if (base.B2i32(c == 3)|(ar^aE))&as != aE {
		goto a
	}
	dP = i(*B(p.Add(a, u(l5))))
	if dP != 1 {
		goto a
	}
	if aD == 0 {
		goto a9
	}
	dQ = *I(p.Add(a, v(u(l1))+12))
	dR = i(*B(p.Add(a, base.MemoryEA(m, v(u(dQ)), 3, 1))))
	if dR != 70 {
		goto ba
	}
	dS = 1
	*B(p.Add(a, v(u(l1))+9)) = b(dS)
bb:
	goto a
O:
	dg = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((dg+-58)&255) {
		goto bc
	}
	dh = 48
	*B(p.Add(a, v(u(l1))+4)) = b(dh)
bc:
	goto a
aZ:
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	dq = i(*B(p.Add(a, base.MemoryEA(m, v(u(dp)), 1, 1))))
	if dq != 70 {
		goto bd
	}
	dr = 1
	*B(p.Add(a, v(u(l1))+9)) = b(dr)
be:
	goto w
a0:
	dn = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((dn+-58)&255) {
		goto bf
	}
	do = 48
	*B(p.Add(a, v(u(l1))+4)) = b(do)
bf:
	goto w
bd:
	ds = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((ds+-58)&255) {
		goto bg
	}
	dt = 48
	*B(p.Add(a, v(u(l1))+1)) = b(dt)
bg:
	goto be
x:
	dO = 1
	*B(p.Add(a, v(u(l0))+44)) = b(dO)
	aD = 0
	goto a8
y:
	aB = aA
	goto a4
a1:
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 28, 4)))
	L = dz + au*24
	goto a2
a3:
	dH = Fn38479(m, C, l2, av, C, l2, P, l6)
	a = m.M
	aA = dH
	goto y
a6:
	dK = i(*B(p.Add(a, u(l1))))
	if 246 < u((dK+-58)&255) {
		goto bh
	}
	dL = 49
	*B(p.Add(a, u(l1))) = b(dL)
bh:
	goto a7
a9:
	dV = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 45, 1))) = b(dV)
	goto a
ba:
	dT = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((dT+-58)&255) {
		goto bi
	}
	dU = 48
	*B(p.Add(a, v(u(l1))+3)) = b(dU)
bi:
	goto bb
}
func Fn39257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aP, c, V, e, f, aQ, g, W, y, X, E, q, r, z, Y, aR i
	var Z, aS, aT, aU, aV, aW, aa, aX, aY, F, G, K, L, ab, ac, aZ i
	var a0, N, ad, k, O, ae, af, ag, a1, a2, s, a3, a4, P, ah, ai i
	var a5, a6, a7, aj, Q, a8, ak, a9, A, ba, al, bb, bc, bd, be, C i
	var bf, bg, bh, bi, bj, am, bk, bl, an, l, R, ao, ap, aq, bm, bn i
	var t, bo, bp, S, ar, as, bq, br, bs, at, T, bt, au, bu, av, bv i
	var aw, bw, bx, by, bz, w, bA, bB, bC, bD, x, bE, ax, bF, bG, bH i
	var bI, bJ, bK, bL, bM, ay, bN, n, bO, az, aA, aB, bP, bQ, bR, bS i
	var aC, bT, bU, bV, bW, bX, aD, bY, bZ, aE, b0, b1, aF, b2, b3, aG i
	var b4, o i
	var aH, aI, aJ, U, aK, b5, aL, aM, aN, aO, b6, b7, b8, b9 d
	var ca, cb, cc, cd, ce, cf j
	_, _ = bE, bJ
	aP = m.G0
	c = aP - 400
	m.G0 = c
	V = 24
	e = l1 + V
	f = l2 + V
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
	U = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aK = base.F64_sub(U, aJ)
	if base.F64_lt(aK, d(6.283185307179586)) == 0 {
		goto c
	}
	b5 = Fn29993(m, g+8, g)
	a = m.M
	aL = *D(p.Add(a, v(u(g))+8))
	aM = base.F64_add(b5, aL)
	if base.F64_gt(aM, aI) == 0 {
		goto c
	}
	aN = base.F64_add(aK, base.F64_add(aM, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aN, U)), d(3.141592653589793)) != 0 {
		goto f
	}
	aO = aN
g:
	if base.F64_lt(aO, aL) != 0 {
		y = 1
		goto d
	}
c:
	W = 1
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b7 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b6, b7) != 0 {
		y = W
		goto d
	}
	b8 = *D(p.Add(a, v(u(e))+8))
	b9 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b8, b9) != 0 {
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
	Y = *I(p.Add(a, v(u(l0))+12))
	aR = *I(p.Add(a, v(u(l0))+8))
	Z = *I(p.Add(a, v(u(l0))+4))
	aS = *I(p.Add(a, u(l0)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aT != X {
		goto h
	}
	aU = *I(p.Add(a, v(u(l1))+64))
	aV = *I(p.Add(a, v(u(l1))+68))
	if u(aU+1) < u(aV) {
		o = X
		goto a
	}
h:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aW != 1 {
		goto i
	}
	aa = 1
	aX = *I(p.Add(a, v(u(l2))+64))
	aY = *I(p.Add(a, v(u(l2))+68))
	if u(aX+aa) < u(aY) {
		o = aa
		goto a
	}
i:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = G
	*I(p.Add(a, v(u(c))+392)) = F
	K = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	*I(p.Add(a, v(u(c))+388)) = L
	*I(p.Add(a, v(u(c))+384)) = K
	ab = *I(p.Add(a, u(l2)))
	ac = *I(p.Add(a, u(l1)))
	aZ = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+380)) = aZ
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+376)) = a0
	N = 0
	*I(p.Add(a, v(u(c))+372)) = N
	*I(p.Add(a, v(u(c))+368)) = N
	*I(p.Add(a, v(u(c))+364)) = N
	ad = c + 392
	k = c + 372
	O = c + 368
	ae = c + 364
	af = c + 380
	ag = c + 376
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a2 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a1 + a2*s
	a3 = *I(p.Add(a, u(ad)))
	a4 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = a3 + a4*s + s
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + s
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = P
	ah = P
j:
	ai = *I(p.Add(a, u(k)))
	a5 = *I(p.Add(a, u(ae)))
	if ai == a5 {
		aj = ah
		goto k
	}
	a6 = Fn29994(m, ac, ai, l1+s, f, r)
	a = m.M
	if a6 != 0 {
		goto l
	}
	a7 = *I(p.Add(a, u(O)))
	aj = a7
k:
	*I(p.Add(a, u(k))) = aj
	A = 1
	*B(p.Add(a, v(u(c))+360)) = b(A)
	*I(p.Add(a, v(u(c))+356)) = G
	*I(p.Add(a, v(u(c))+352)) = F
	ba = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+348)) = ba
	Fn30113(m, c+348, A)
	a = m.M
	al = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+372)) = al
	*I(p.Add(a, v(u(c))+368)) = al + 24
	Fn30113(m, c+348, 1)
	a = m.M
m:
	bb = *I(p.Add(a, v(u(c))+368))
	bc = *I(p.Add(a, v(u(c))+364))
	if bb == bc {
		o = A
		goto a
	}
	bd = *I(p.Add(a, v(u(c))+372))
	be = Fn29994(m, 0-ac, bd, e, f, r)
	a = m.M
	if be != 0 {
		o = A
		goto a
	}
	C = 0
	*B(p.Add(a, v(u(c))+312)) = b(C)
	bf = 1
	*B(p.Add(a, v(u(c))+308)) = b(bf)
	*I(p.Add(a, v(u(c))+304)) = G
	*I(p.Add(a, v(u(c))+300)) = F
	bg = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+296)) = bg
	bh = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+292)) = bh
	bi = *I(p.Add(a, v(u(c))+372))
	*I(p.Add(a, v(u(c))+288)) = bi
	bj = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+284)) = bj
	*I(p.Add(a, v(u(c))+280)) = l1
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = ca
	am = z + 8
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = cb
	bk = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+276)) = bk
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+272)) = bl
	*I(p.Add(a, v(u(c))+268)) = C
	*I(p.Add(a, v(u(c))+264)) = C
	*I(p.Add(a, v(u(c))+260)) = C
	an = c + 384
	l = c + 268
	R = c + 264
	ao = c + 260
	ap = c + 276
	aq = c + 272
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bn = *I(p.Add(a, v(u(l2))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bm + bn*t
	bo = *I(p.Add(a, u(an)))
	bp = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = bo + bp*t + t
	S = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = S + t
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = S
	ar = S
n:
	as = *I(p.Add(a, u(l)))
	bq = *I(p.Add(a, u(ao)))
	if as == bq {
		at = ar
		goto o
	}
	br = Fn29994(m, ab, as, l2+t, e, r)
	a = m.M
	if br != 0 {
		goto p
	}
	bs = *I(p.Add(a, u(R)))
	at = bs
o:
	*I(p.Add(a, u(l))) = at
	av = 1
	*B(p.Add(a, v(u(c))+256)) = b(av)
	*I(p.Add(a, v(u(c))+252)) = L
	*I(p.Add(a, v(u(c))+248)) = K
	bv = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+244)) = bv
	Fn30113(m, c+244, av)
	a = m.M
	aw = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+268)) = aw
	*I(p.Add(a, v(u(c))+264)) = aw + 24
	Fn30113(m, c+244, 1)
	a = m.M
q:
	bw = *I(p.Add(a, v(u(c))+264))
	bx = *I(p.Add(a, v(u(c))+260))
	if bw == bx {
		goto e
	}
	by = *I(p.Add(a, v(u(c))+268))
	bz = Fn29994(m, 0-ab, by, f, e, r)
	a = m.M
	if bz != 0 {
		goto e
	}
	w = 0
	*B(p.Add(a, v(u(c))+208)) = b(w)
	*B(p.Add(a, v(u(c))+204)) = b(w)
	*I(p.Add(a, v(u(c))+200)) = L
	*I(p.Add(a, v(u(c))+196)) = K
	bA = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+192)) = bA
	bB = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+188)) = bB
	bC = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+184)) = bC
	bD = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+180)) = bD
	*I(p.Add(a, v(u(c))+176)) = l2
	cc = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = cc
	cd = *J(p.Add(a, u(am)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = cd
	x = c + 16
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 2))) = h(w)
	*I(p.Add(a, v(u(x))+24)) = -1
	*B(p.Add(a, v(u(x))+20)) = b(w)
	*I(p.Add(a, v(u(x))+16)) = w
	bE = Fn29995(m, c+48)
	a = m.M
	ax = -1
	*I(p.Add(a, v(u(c))+68)) = ax
	*I(p.Add(a, v(u(c))+52)) = aS
	*I(p.Add(a, v(u(c))+132)) = ax
	*I(p.Add(a, v(u(c))+116)) = aR
	bF = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+64)) = bF
	ce = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+56)) = ce
	bG = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+128)) = bG
	cf = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+120)) = cf
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bI = *I(p.Add(a, u(q)))
	bJ = Fn29978(m, c+280, c+176, x, z, r, q)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto r
	}
	bL = *I(p.Add(a, v(u(q))+4))
	*I(p.Add(a, v(u(c))+12)) = bL
	bM = *I(p.Add(a, u(q)))
	*I(p.Add(a, v(u(c))+8)) = bM + (bH - bI)
	ay = c + 8
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	n = bN
s:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	if n == bO {
		goto t
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4)))
	if az == 2 {
		goto u
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(n+96)), 0, 4)))
	if aA != 2 {
		goto v
	}
u:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if 246 < u((bP+-58)&255) {
		goto b
	}
	bQ = 49
	*B(p.Add(a, u(aB))) = b(bQ)
b:
	n = n + 160
	goto s
a:
	m.G0 = c + 400
	return o
f:
	aO = U
	goto g
l:
	Q = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = Q + 24
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ak = 1
	*I(p.Add(a, u(af))) = a8 + ak
	*I(p.Add(a, u(O))) = Q
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = a9 + ak
	ah = Q
	goto j
w:
	o = 0
	goto a
p:
	T = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = T + 24
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	au = 1
	*I(p.Add(a, u(ap))) = bt + au
	*I(p.Add(a, u(R))) = T
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	*I(p.Add(a, u(aq))) = bu + au
	ar = T
	goto n
e:
	b1 = *I(p.Add(a, v(u(c))+372))
	aF = 24
	*I(p.Add(a, v(u(c))+372)) = b1 + aF
	b2 = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+368)) = b2 + aF
	b3 = *I(p.Add(a, v(u(c))+380))
	aG = 1
	*I(p.Add(a, v(u(c))+380)) = b3 + aG
	Fn30113(m, c+348, aG)
	a = m.M
	b4 = *I(p.Add(a, v(u(c))+376))
	*I(p.Add(a, v(u(c))+376)) = b4 + 1
	goto m
r:
	return 0
x:
	if bW != 0 {
		goto w
	}
	bX = *I(p.Add(a, v(u(c))+268))
	aD = 24
	*I(p.Add(a, v(u(c))+268)) = bX + aD
	bY = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+264)) = bY + aD
	bZ = *I(p.Add(a, v(u(c))+276))
	aE = 1
	*I(p.Add(a, v(u(c))+276)) = bZ + aE
	Fn30113(m, c+244, aE)
	a = m.M
	b0 = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = b0 + 1
	goto q
t:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV)), 9, 1))))
	goto x
v:
	switch az + -1 {
	case 0, 2:
		goto y
	default:
	}
	switch aA + -1 {
	case 0, 2:
	default:
		goto b
	}
y:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(n+88)), 0, 4)))
	if bR != 0 {
		goto b
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(n+152)), 0, 4)))
	if bS != 0 {
		goto b
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	if 245 < u((bT+-58)&255) {
		goto b
	}
	bU = 48
	*B(p.Add(a, u(aC))) = b(bU)
	goto b
}
func Fn39356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aP, c, V, e, f, aQ, g, W, y, X, E, q, r, z, Y, aR i
	var Z, aS, aT, aU, aV, aW, aa, aX, aY, F, G, K, L, ab, ac, aZ i
	var a0, N, ad, k, O, ae, af, ag, a1, a2, s, a3, a4, P, ah, ai i
	var a5, a6, a7, aj, Q, a8, ak, a9, A, ba, al, bb, bc, bd, be, C i
	var bf, bg, bh, bi, bj, am, bk, bl, an, l, R, ao, ap, aq, bm, bn i
	var t, bo, bp, S, ar, as, bq, br, bs, at, T, bt, au, bu, av, bv i
	var aw, bw, bx, by, bz, w, bA, bB, bC, bD, x, bE, ax, bF, bG, bH i
	var bI, bJ, bK, bL, bM, ay, bN, n, bO, az, aA, aB, bP, bQ, bR, bS i
	var aC, bT, bU, bV, bW, bX, aD, bY, bZ, aE, b0, b1, aF, b2, b3, aG i
	var b4, o i
	var aH, aI, aJ, U, aK, b5, aL, aM, aN, aO, b6, b7, b8, b9 d
	var ca, cb, cc, cd, ce, cf j
	_, _ = bE, bJ
	aP = m.G0
	c = aP - 400
	m.G0 = c
	V = 24
	e = l1 + V
	f = l2 + V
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
	U = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aK = base.F64_sub(U, aJ)
	if base.F64_lt(aK, d(6.283185307179586)) == 0 {
		goto c
	}
	b5 = Fn29993(m, g+8, g)
	a = m.M
	aL = *D(p.Add(a, v(u(g))+8))
	aM = base.F64_add(b5, aL)
	if base.F64_gt(aM, aI) == 0 {
		goto c
	}
	aN = base.F64_add(aK, base.F64_add(aM, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aN, U)), d(3.141592653589793)) != 0 {
		goto f
	}
	aO = aN
g:
	if base.F64_lt(aO, aL) != 0 {
		y = 1
		goto d
	}
c:
	W = 1
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b7 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b6, b7) != 0 {
		y = W
		goto d
	}
	b8 = *D(p.Add(a, v(u(e))+8))
	b9 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b8, b9) != 0 {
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
	Y = *I(p.Add(a, v(u(l0))+12))
	aR = *I(p.Add(a, v(u(l0))+8))
	Z = *I(p.Add(a, v(u(l0))+4))
	aS = *I(p.Add(a, u(l0)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aT != X {
		goto h
	}
	aU = *I(p.Add(a, v(u(l1))+64))
	aV = *I(p.Add(a, v(u(l1))+68))
	if u(aU+1) < u(aV) {
		o = X
		goto a
	}
h:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aW != 1 {
		goto i
	}
	aa = 1
	aX = *I(p.Add(a, v(u(l2))+64))
	aY = *I(p.Add(a, v(u(l2))+68))
	if u(aX+aa) < u(aY) {
		o = aa
		goto a
	}
i:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = G
	*I(p.Add(a, v(u(c))+392)) = F
	K = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	*I(p.Add(a, v(u(c))+388)) = L
	*I(p.Add(a, v(u(c))+384)) = K
	ab = *I(p.Add(a, u(l2)))
	ac = *I(p.Add(a, u(l1)))
	aZ = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+380)) = aZ
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+376)) = a0
	N = 0
	*I(p.Add(a, v(u(c))+372)) = N
	*I(p.Add(a, v(u(c))+368)) = N
	*I(p.Add(a, v(u(c))+364)) = N
	ad = c + 392
	k = c + 372
	O = c + 368
	ae = c + 364
	af = c + 380
	ag = c + 376
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a2 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a1 + a2*s
	a3 = *I(p.Add(a, u(ad)))
	a4 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = a3 + a4*s + s
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + s
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = P
	ah = P
j:
	ai = *I(p.Add(a, u(k)))
	a5 = *I(p.Add(a, u(ae)))
	if ai == a5 {
		aj = ah
		goto k
	}
	a6 = Fn29994(m, ac, ai, l1+s, f, r)
	a = m.M
	if a6 != 0 {
		goto l
	}
	a7 = *I(p.Add(a, u(O)))
	aj = a7
k:
	*I(p.Add(a, u(k))) = aj
	A = 1
	*B(p.Add(a, v(u(c))+360)) = b(A)
	*I(p.Add(a, v(u(c))+356)) = G
	*I(p.Add(a, v(u(c))+352)) = F
	ba = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+348)) = ba
	Fn30113(m, c+348, A)
	a = m.M
	al = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+372)) = al
	*I(p.Add(a, v(u(c))+368)) = al + 24
	Fn30113(m, c+348, 1)
	a = m.M
m:
	bb = *I(p.Add(a, v(u(c))+368))
	bc = *I(p.Add(a, v(u(c))+364))
	if bb == bc {
		o = A
		goto a
	}
	bd = *I(p.Add(a, v(u(c))+372))
	be = Fn29994(m, 0-ac, bd, e, f, r)
	a = m.M
	if be != 0 {
		o = A
		goto a
	}
	C = 0
	*B(p.Add(a, v(u(c))+312)) = b(C)
	bf = 1
	*B(p.Add(a, v(u(c))+308)) = b(bf)
	*I(p.Add(a, v(u(c))+304)) = G
	*I(p.Add(a, v(u(c))+300)) = F
	bg = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+296)) = bg
	bh = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+292)) = bh
	bi = *I(p.Add(a, v(u(c))+372))
	*I(p.Add(a, v(u(c))+288)) = bi
	bj = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+284)) = bj
	*I(p.Add(a, v(u(c))+280)) = l1
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = ca
	am = z + 8
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = cb
	bk = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+276)) = bk
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+272)) = bl
	*I(p.Add(a, v(u(c))+268)) = C
	*I(p.Add(a, v(u(c))+264)) = C
	*I(p.Add(a, v(u(c))+260)) = C
	an = c + 384
	l = c + 268
	R = c + 264
	ao = c + 260
	ap = c + 276
	aq = c + 272
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bn = *I(p.Add(a, v(u(l2))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bm + bn*t
	bo = *I(p.Add(a, u(an)))
	bp = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = bo + bp*t + t
	S = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = S + t
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = S
	ar = S
n:
	as = *I(p.Add(a, u(l)))
	bq = *I(p.Add(a, u(ao)))
	if as == bq {
		at = ar
		goto o
	}
	br = Fn29994(m, ab, as, l2+t, e, r)
	a = m.M
	if br != 0 {
		goto p
	}
	bs = *I(p.Add(a, u(R)))
	at = bs
o:
	*I(p.Add(a, u(l))) = at
	av = 1
	*B(p.Add(a, v(u(c))+256)) = b(av)
	*I(p.Add(a, v(u(c))+252)) = L
	*I(p.Add(a, v(u(c))+248)) = K
	bv = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+244)) = bv
	Fn30113(m, c+244, av)
	a = m.M
	aw = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+268)) = aw
	*I(p.Add(a, v(u(c))+264)) = aw + 24
	Fn30113(m, c+244, 1)
	a = m.M
q:
	bw = *I(p.Add(a, v(u(c))+264))
	bx = *I(p.Add(a, v(u(c))+260))
	if bw == bx {
		goto e
	}
	by = *I(p.Add(a, v(u(c))+268))
	bz = Fn29994(m, 0-ab, by, f, e, r)
	a = m.M
	if bz != 0 {
		goto e
	}
	w = 0
	*B(p.Add(a, v(u(c))+208)) = b(w)
	*B(p.Add(a, v(u(c))+204)) = b(w)
	*I(p.Add(a, v(u(c))+200)) = L
	*I(p.Add(a, v(u(c))+196)) = K
	bA = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+192)) = bA
	bB = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+188)) = bB
	bC = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+184)) = bC
	bD = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+180)) = bD
	*I(p.Add(a, v(u(c))+176)) = l2
	cc = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = cc
	cd = *J(p.Add(a, u(am)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = cd
	x = c + 16
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 2))) = h(w)
	*I(p.Add(a, v(u(x))+24)) = -1
	*B(p.Add(a, v(u(x))+20)) = b(w)
	*I(p.Add(a, v(u(x))+16)) = w
	bE = Fn29995(m, c+48)
	a = m.M
	ax = -1
	*I(p.Add(a, v(u(c))+68)) = ax
	*I(p.Add(a, v(u(c))+52)) = aS
	*I(p.Add(a, v(u(c))+132)) = ax
	*I(p.Add(a, v(u(c))+116)) = aR
	bF = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+64)) = bF
	ce = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+56)) = ce
	bG = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+128)) = bG
	cf = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+120)) = cf
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bI = *I(p.Add(a, u(q)))
	bJ = Fn39649(m, c+280, c+176, x, z, r, q)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto r
	}
	bL = *I(p.Add(a, v(u(q))+4))
	*I(p.Add(a, v(u(c))+12)) = bL
	bM = *I(p.Add(a, u(q)))
	*I(p.Add(a, v(u(c))+8)) = bM + (bH - bI)
	ay = c + 8
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	n = bN
s:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	if n == bO {
		goto t
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4)))
	if az == 2 {
		goto u
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(n+96)), 0, 4)))
	if aA != 2 {
		goto v
	}
u:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if 246 < u((bP+-58)&255) {
		goto b
	}
	bQ = 49
	*B(p.Add(a, u(aB))) = b(bQ)
b:
	n = n + 160
	goto s
a:
	m.G0 = c + 400
	return o
f:
	aO = U
	goto g
l:
	Q = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = Q + 24
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ak = 1
	*I(p.Add(a, u(af))) = a8 + ak
	*I(p.Add(a, u(O))) = Q
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = a9 + ak
	ah = Q
	goto j
w:
	o = 0
	goto a
p:
	T = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = T + 24
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	au = 1
	*I(p.Add(a, u(ap))) = bt + au
	*I(p.Add(a, u(R))) = T
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	*I(p.Add(a, u(aq))) = bu + au
	ar = T
	goto n
e:
	b1 = *I(p.Add(a, v(u(c))+372))
	aF = 24
	*I(p.Add(a, v(u(c))+372)) = b1 + aF
	b2 = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+368)) = b2 + aF
	b3 = *I(p.Add(a, v(u(c))+380))
	aG = 1
	*I(p.Add(a, v(u(c))+380)) = b3 + aG
	Fn30113(m, c+348, aG)
	a = m.M
	b4 = *I(p.Add(a, v(u(c))+376))
	*I(p.Add(a, v(u(c))+376)) = b4 + 1
	goto m
r:
	return 0
x:
	if bW != 0 {
		goto w
	}
	bX = *I(p.Add(a, v(u(c))+268))
	aD = 24
	*I(p.Add(a, v(u(c))+268)) = bX + aD
	bY = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+264)) = bY + aD
	bZ = *I(p.Add(a, v(u(c))+276))
	aE = 1
	*I(p.Add(a, v(u(c))+276)) = bZ + aE
	Fn30113(m, c+244, aE)
	a = m.M
	b0 = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = b0 + 1
	goto q
t:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV)), 9, 1))))
	goto x
v:
	switch az + -1 {
	case 0, 2:
		goto y
	default:
	}
	switch aA + -1 {
	case 0, 2:
	default:
		goto b
	}
y:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(n+88)), 0, 4)))
	if bR != 0 {
		goto b
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(n+152)), 0, 4)))
	if bS != 0 {
		goto b
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	if 245 < u((bT+-58)&255) {
		goto b
	}
	bU = 48
	*B(p.Add(a, u(aC))) = b(bU)
	goto b
}
func Fn40153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bU, b, aE, bV, aF, bW, bX, ba, aG, bY, bZ, F, aH, b0, b1, G i
	var aI, b2, b3, H, aJ, b4, b5, I, aK, b6, b7, K, aL, b8, b9, L i
	var aM, ca, W, cb, N, aN, cc, aO, cd, aP, ce, cf, bb, aQ, cg, ch i
	var bc, aR, ci, cj, bd, aS, ck, cl, be, aT, cm, aU, bf, bg, X, O i
	var Y, cn, P, aV, co, cp, bh, aW, cq, aX, bi, bj, Z, Q, aa, cr i
	var R, aY, cs, bk, bl, bm i
	var ab, ac, bn, bo, aZ, bp, a0 j
	var bq, ct, ad, cu, cv, l, o, cw, ae, af, cx, cy, cz, cA, s, cB d
	var ag, ah, cC, cD, cE, cF, x, q, cG, ai, aj, cH, cI, cJ, cK, k d
	var cL, ak, al, cM, cN, cO, cP, y, cQ, am, an, cR, cS, cT, cU, w d
	var cV, ao, ap, cW, cX, cY, cZ, c, a1, e, br, t, bs, r, bt, bu d
	var bv, n, a2, aq, bw, bx, f, c0, ar, as, c1, c2, c3, c4, z, by d
	var bz, bA, bB, bC, c5, bD, c6, bE, c7, a3, a4, c8, c9, S, da, db d
	var dc, T, dd, a5, g, C, de, at, au, df, dg, dh, di, A, av, a6 d
	var bF, a7, a8, dj, U, dk, dl, dm, V, dn, a9, h, E, do, aw, ax d
	var dp, dq, dr, ds, B, ay, az, dt, bG, bH, aA, bI, du, bJ, bK, bL d
	var bM, aB, bN, bO, aC, bP, dv, bQ, bR, bS, bT, aD, dw d
	bU = m.G0
	b = bU - 96
	m.G0 = b
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = ab
	aE = 16
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+aE)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = ab
	bV = m.G0
	aF = bV - aE
	m.G0 = aF
	bW = Fn29441(m, l1, l3, aF+15)
	a = m.M
	m.G0 = aF + aE
	if bW == 0 {
		goto x
	}
	bX = m.G0
	ba = 16
	aG = bX - ba
	m.G0 = aG
	bY = Fn29441(m, l2, l4, aG+15)
	a = m.M
	m.G0 = aG + ba
	if bY != 0 {
		goto y
	}
x:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = 0
	*J(p.Add(a, v(u(b))+80)) = 4607182418800017408
	bq = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	ct = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
	ad = base.F64_div(base.F64_sub(bq, ct), bq)
	*D(p.Add(a, v(u(b))+72)) = ad
	cu = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	cv = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	l = base.F64_sub(cu, cv)
	*D(p.Add(a, v(u(b))+64)) = l
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	bZ = m.G0
	F = bZ - 16
	m.G0 = F
	aH = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if 1072243195 < u(aH) {
		goto z
	}
	if u(aH) < 1045430272 {
		s = o
		goto c
	}
	cw = Fn11985(m, o, d(0), 0)
	a = m.M
	s = cw
c:
	m.G0 = F + 16
	*D(p.Add(a, v(u(b))+56)) = s
	b1 = m.G0
	G = b1 - 16
	m.G0 = G
	aI = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if 1072243195 < u(aI) {
		goto A
	}
	if u(aI) < 1044816030 {
		x = d(1)
		goto d
	}
	cB = Fn11982(m, o, d(0))
	a = m.M
	x = cB
d:
	m.G0 = G + 16
	*D(p.Add(a, v(u(b))+48)) = x
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	b3 = m.G0
	H = b3 - 16
	m.G0 = H
	aJ = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(q))>>32)) & 2147483647
	if 1072243195 < u(aJ) {
		goto B
	}
	if u(aJ) < 1045430272 {
		k = q
		goto e
	}
	cG = Fn11985(m, q, d(0), 0)
	a = m.M
	k = cG
e:
	m.G0 = H + 16
	*D(p.Add(a, v(u(b))+40)) = k
	b5 = m.G0
	I = b5 - 16
	m.G0 = I
	aK = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(q))>>32)) & 2147483647
	if 1072243195 < u(aK) {
		goto C
	}
	if u(aK) < 1044816030 {
		y = d(1)
		goto f
	}
	cL = Fn11982(m, q, d(0))
	a = m.M
	y = cL
f:
	m.G0 = I + 16
	*D(p.Add(a, v(u(b))+32)) = y
	b7 = m.G0
	K = b7 - 16
	m.G0 = K
	aL = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if 1072243195 < u(aL) {
		goto D
	}
	if u(aL) < 1044816030 {
		w = d(1)
		goto g
	}
	cQ = Fn11982(m, l, d(0))
	a = m.M
	w = cQ
g:
	m.G0 = K + 16
	b9 = m.G0
	L = b9 - 16
	m.G0 = L
	aM = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if 1072243195 < u(aM) {
		goto E
	}
	if u(aM) < 1045430272 {
		c = l
		goto h
	}
	cV = Fn11985(m, l, d(0), 0)
	a = m.M
	c = cV
h:
	m.G0 = L + 16
	a1 = base.F64_add(base.F64_mul(s, k), base.F64_mul(w, base.F64_mul(x, y)))
	if base.F64_lt(a1, d(-1)) != 0 {
		e = d(-1)
		goto r
	}
	if base.F64_gt(a1, d(1)) == 0 {
		e = a1
		goto r
	}
	e = d(1)
r:
	ac = base.I64_reinterpret_f64(e)
	W = base.I32_wrap_i64(j(v(ac)>>32)) & 2147483647
	if u(W) < 1072693248 {
		goto F
	}
	if W+-1072693248|base.I32_wrap_i64(ac) != 0 {
		goto G
	}
	if -1 < ac {
		goto H
	}
	br = d(3.141592653589793)
I:
	f = br
l:
	cb = m.G0
	N = cb - 16
	m.G0 = N
	aN = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(aN) {
		goto J
	}
	if u(aN) < 1045430272 {
		z = f
		goto i
	}
	c0 = Fn11985(m, f, d(0), 0)
	a = m.M
	z = c0
i:
	m.G0 = N + 16
	*D(p.Add(a, v(u(b))+24)) = z
	by = d(1)
	*D(p.Add(a, v(u(b))+16)) = base.F64_sub(by, e)
	*D(p.Add(a, v(u(b))+8)) = base.F64_add(e, by)
	bz = base.F64_mul(z, d(3))
	bA = base.F64_add(s, k)
	bB = base.F64_sub(s, k)
	bC = d(0)
	aO = 16
	cd = m.G0
	aP = cd - aO
	m.G0 = aP
	ce = Fn29441(m, b+aO, b+88, aP+15)
	a = m.M
	m.G0 = aP + aO
	if ce != 0 {
		bD = bC
		goto K
	}
	c5 = *D(p.Add(a, v(u(b))+16))
	bD = base.F64_div(base.F64_add(f, bz), c5)
K:
	cf = m.G0
	bb = 16
	aQ = cf - bb
	m.G0 = aQ
	cg = Fn29441(m, b+8, b+88, aQ+15)
	a = m.M
	m.G0 = aQ + bb
	if cg != 0 {
		bE = bC
		goto L
	}
	c6 = *D(p.Add(a, v(u(b))+8))
	bE = base.F64_div(base.F64_sub(f, bz), c6)
L:
	c7 = *D(p.Add(a, u(l5)))
	*D(p.Add(a, u(l0))) = base.F64_mul(c7, base.F64_add(f, base.F64_mul(base.F64_mul(ad, d(-0.25)), base.F64_add(base.F64_mul(bD, base.F64_mul(bB, bB)), base.F64_mul(base.F64_mul(bA, bA), bE)))))
	ch = m.G0
	bc = 16
	aR = ch - bc
	m.G0 = aR
	ci = Fn29441(m, b+24, b+88, aR+15)
	a = m.M
	m.G0 = aR + bc
	if ci == 0 {
		goto M
	}
	if base.F64_ge(e, d(0)) == 0 {
		goto N
	}
	bn = 0
	*J(p.Add(a, v(u(l0))+8)) = bn
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = bn
q:
	dw = *D(p.Add(a, v(u(l5))+8))
	*D(p.Add(a, v(u(b))+16)) = dw
	bm = 16
	Fn40161(m, b+64, b+56, b+48, b+40, b+32, l0+8, l0+bm, b+bm, b+72, l0+24, l0+32)
	a = m.M
y:
	m.G0 = b + 96
	return
z:
	if !(u(aH) < 2146435072) {
		s = base.F64_sub(o, o)
		goto c
	}
	b0 = Fn11984(m, o, F)
	a = m.M
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	af = *D(p.Add(a, u(F)))
	switch b0 & 3 {
	default:
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	}
	cx = Fn11985(m, af, ae, 1)
	a = m.M
	s = cx
	goto c
Q:
	cA = Fn11982(m, af, ae)
	a = m.M
	s = base.F64_neg(cA)
	goto c
P:
	cz = Fn11985(m, af, ae, 1)
	a = m.M
	s = base.F64_neg(cz)
	goto c
O:
	cy = Fn11982(m, af, ae)
	a = m.M
	s = cy
	goto c
A:
	if !(u(aI) < 2146435072) {
		x = base.F64_sub(o, o)
		goto d
	}
	b2 = Fn11984(m, o, G)
	a = m.M
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	ah = *D(p.Add(a, u(G)))
	switch b2 & 3 {
	default:
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	}
	cC = Fn11982(m, ah, ag)
	a = m.M
	x = cC
	goto d
T:
	cF = Fn11985(m, ah, ag, 1)
	a = m.M
	x = cF
	goto d
S:
	cE = Fn11982(m, ah, ag)
	a = m.M
	x = base.F64_neg(cE)
	goto d
R:
	cD = Fn11985(m, ah, ag, 1)
	a = m.M
	x = base.F64_neg(cD)
	goto d
B:
	if !(u(aJ) < 2146435072) {
		k = base.F64_sub(q, q)
		goto e
	}
	b4 = Fn11984(m, q, H)
	a = m.M
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	aj = *D(p.Add(a, u(H)))
	switch b4 & 3 {
	default:
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	}
	cH = Fn11985(m, aj, ai, 1)
	a = m.M
	k = cH
	goto e
W:
	cK = Fn11982(m, aj, ai)
	a = m.M
	k = base.F64_neg(cK)
	goto e
V:
	cJ = Fn11985(m, aj, ai, 1)
	a = m.M
	k = base.F64_neg(cJ)
	goto e
U:
	cI = Fn11982(m, aj, ai)
	a = m.M
	k = cI
	goto e
C:
	if !(u(aK) < 2146435072) {
		y = base.F64_sub(q, q)
		goto f
	}
	b6 = Fn11984(m, q, I)
	a = m.M
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(I)), 8, 8)))
	al = *D(p.Add(a, u(I)))
	switch b6 & 3 {
	default:
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	}
	cM = Fn11982(m, al, ak)
	a = m.M
	y = cM
	goto f
Z:
	cP = Fn11985(m, al, ak, 1)
	a = m.M
	y = cP
	goto f
Y:
	cO = Fn11982(m, al, ak)
	a = m.M
	y = base.F64_neg(cO)
	goto f
X:
	cN = Fn11985(m, al, ak, 1)
	a = m.M
	y = base.F64_neg(cN)
	goto f
D:
	if !(u(aL) < 2146435072) {
		w = base.F64_sub(l, l)
		goto g
	}
	b8 = Fn11984(m, l, K)
	a = m.M
	am = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	an = *D(p.Add(a, u(K)))
	switch b8 & 3 {
	default:
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	}
	cR = Fn11982(m, an, am)
	a = m.M
	w = cR
	goto g
ac:
	cU = Fn11985(m, an, am, 1)
	a = m.M
	w = cU
	goto g
ab:
	cT = Fn11982(m, an, am)
	a = m.M
	w = base.F64_neg(cT)
	goto g
aa:
	cS = Fn11985(m, an, am, 1)
	a = m.M
	w = base.F64_neg(cS)
	goto g
E:
	if !(u(aM) < 2146435072) {
		c = base.F64_sub(l, l)
		goto h
	}
	ca = Fn11984(m, l, L)
	a = m.M
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	ap = *D(p.Add(a, u(L)))
	switch ca & 3 {
	default:
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	}
	cW = Fn11985(m, ap, ao, 1)
	a = m.M
	c = cW
	goto h
af:
	cZ = Fn11982(m, ap, ao)
	a = m.M
	c = base.F64_neg(cZ)
	goto h
ae:
	cY = Fn11985(m, ap, ao, 1)
	a = m.M
	c = base.F64_neg(cY)
	goto h
ad:
	cX = Fn11982(m, ap, ao)
	a = m.M
	c = cX
	goto h
F:
	if 1071644671 < u(W) {
		goto ag
	}
	if u(W) < 1012924417 {
		bx = d(1.5707963267948966)
		goto s
	}
	t = base.F64_mul(e, e)
	f = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(e, base.F64_div(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), e), d(1.5707963267948966))
	goto l
G:
	f = base.F64_div(d(0), base.F64_sub(e, e))
	goto l
H:
	br = d(0)
	goto I
s:
	f = bx
	goto l
ag:
	if !(-1 < ac) {
		bs = d(1)
		r = base.F64_mul(base.F64_add(e, bs), d(0.5))
		bt = base.F64_sqrt(r)
		bu = base.F64_sub(d(1.5707963267948966), base.F64_add(bt, base.F64_add(base.F64_mul(bt, base.F64_div(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bs))), d(-6.123233995736766e-17))))
		f = base.F64_add(bu, bu)
		goto l
	}
	bv = d(1)
	n = base.F64_mul(base.F64_sub(bv, e), d(0.5))
	a2 = base.F64_sqrt(n)
	aq = base.F64_reinterpret_i64(base.I64_reinterpret_f64(a2) & -4294967296)
	bw = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bv)), a2), base.F64_div(base.F64_sub(n, base.F64_mul(aq, aq)), base.F64_add(a2, aq))), aq)
	bx = base.F64_add(bw, bw)
	goto s
J:
	if !(u(aN) < 2146435072) {
		z = base.F64_sub(f, f)
		goto i
	}
	cc = Fn11984(m, f, N)
	a = m.M
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	as = *D(p.Add(a, u(N)))
	switch cc & 3 {
	default:
	case 1:
		goto ah
	case 2:
		goto ai
	case 3:
		goto aj
	}
	c1 = Fn11985(m, as, ar, 1)
	a = m.M
	z = c1
	goto i
aj:
	c4 = Fn11982(m, as, ar)
	a = m.M
	z = base.F64_neg(c4)
	goto i
ai:
	c3 = Fn11985(m, as, ar, 1)
	a = m.M
	z = base.F64_neg(c3)
	goto i
ah:
	c2 = Fn11982(m, as, ar)
	a = m.M
	z = c2
	goto i
M:
	*J(p.Add(a, v(u(b))+16)) = 0
	cl = m.G0
	be = 16
	aT = cl - be
	m.G0 = aT
	cm = Fn29441(m, b+32, b+88, aT+15)
	a = m.M
	m.G0 = aT + be
	if cm == 0 {
		goto ak
	}
	a3 = d(0)
	if base.F64_lt(k, a3) != 0 {
		goto al
	}
	av = a3
	a6 = d(0)
t:
	*J(p.Add(a, v(u(b))+8)) = 0
	cp = m.G0
	bh = 16
	aW = cp - bh
	m.G0 = aW
	cq = Fn29441(m, b+48, b+88, aW+15)
	a = m.M
	m.G0 = aW + bh
	bF = *D(p.Add(a, v(u(b))+56))
	if cq == 0 {
		goto am
	}
	a7 = d(0)
	if base.F64_lt(bF, a7) != 0 {
		goto an
	}
	ay = d(0)
	az = a7
u:
	dt = *D(p.Add(a, v(u(b))+24))
	bG = base.F64_div(f, dt)
	bH = base.F64_sub(base.F64_mul(az, bG), av)
	*D(p.Add(a, u(b))) = bH
	*D(p.Add(a, v(u(l0))+8)) = base.F64_sub(a6, bH)
	bk = l0 + 8
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 8)))
	bI = *D(p.Add(a, u(b)))
	du = *D(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	if base.F64_ge(du, d(0)) == 0 {
		goto ao
	}
	if base.F64_ge(bI, d(0)) == 0 {
		goto ap
	}
	bJ = d(0)
	if base.F64_lt(aA, bJ) != 0 {
		aB = bJ
		goto m
	}
n:
	bN = base.F64_sub(az, base.F64_mul(av, bG))
	*D(p.Add(a, u(b))) = bN
	if base.F64_ge(ay, d(0)) != 0 {
		goto aq
	}
	bO = d(-3.141592653589793)
ar:
	*D(p.Add(a, v(u(l0))+16)) = base.F64_sub(base.F64_sub(bO, ay), bN)
	bl = l0 + 16
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 8)))
	bP = *D(p.Add(a, u(b)))
	dv = *D(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	if base.F64_ge(dv, d(0)) == 0 {
		goto as
	}
	if base.F64_ge(bP, d(0)) == 0 {
		goto at
	}
	bQ = d(0)
	if base.F64_lt(aC, bQ) != 0 {
		aD = bQ
		goto o
	}
p:
	goto q
N:
	cj = m.G0
	bd = 16
	aS = cj - bd
	m.G0 = aS
	ck = Fn29441(m, b+56, b+80, aS+15)
	a = m.M
	m.G0 = aS + bd
	if ck == 0 {
		*J(p.Add(a, v(u(l0))+16)) = 4614256656552045848
		*J(p.Add(a, v(u(l0))+8)) = 0
		goto q
	}
	*J(p.Add(a, v(u(l0))+16)) = 0
	*J(p.Add(a, v(u(l0))+8)) = 4614256656552045848
	goto q
ak:
	a4 = *D(p.Add(a, v(u(b))+48))
	c8 = *D(p.Add(a, v(u(b))+32))
	c9 = *D(p.Add(a, v(u(b))+56))
	S = base.F64_sub(base.F64_mul(a4, base.F64_div(k, c8)), base.F64_mul(c9, w))
	if base.F64_eq(S, S)&base.F64_eq(c, c) != 0 {
		goto au
	}
	g = base.F64_add(c, S)
a:
	*D(p.Add(a, v(u(b))+16)) = g
	C = base.F64_add(g, g)
	cn = m.G0
	P = cn - 16
	m.G0 = P
	aV = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(C))>>32)) & 2147483647
	if 1072243195 < u(aV) {
		goto av
	}
	if u(aV) < 1045430272 {
		A = C
		goto j
	}
	de = Fn11985(m, C, d(0), 0)
	a = m.M
	A = de
j:
	m.G0 = P + 16
	av = base.F64_mul(base.F64_mul(base.F64_mul(ad, d(0.5)), base.F64_mul(a4, a4)), A)
	a6 = g
	goto t
al:
	*J(p.Add(a, v(u(b))+16)) = 4614256656552045848
	av = a3
	a6 = d(3.141592653589793)
	goto t
au:
	bo = base.I64_reinterpret_f64(S)
	aU = base.I32_wrap_i64(j(v(bo) >> 32))
	bf = base.I32_wrap_i64(bo)
	if aU+-1072693248|bf == 0 {
		da = Fn11980(m, c)
		a = m.M
		g = da
		goto a
	}
	bg = i(u(aU)>>30) & 2
	aZ = base.I64_reinterpret_f64(c)
	X = bg | base.I32_wrap_i64(j(v(aZ)>>63))
	O = base.I32_wrap_i64(j(v(aZ)>>32)) & 2147483647
	if O|base.I32_wrap_i64(aZ) != 0 {
		goto aw
	}
	switch X {
	default:
		a5 = c
	case 2:
		goto ax
	case 3:
		goto ay
	}
v:
	g = a5
	goto a
aw:
	Y = aU & 2147483647
	if Y|bf != 0 {
		goto az
	}
	g = base.F64_copysign(d(1.5707963267948966), c)
	goto a
ay:
	g = d(-3.141592653589793)
	goto a
ax:
	g = d(3.141592653589793)
	goto a
az:
	if Y != 2146435072 {
		goto aA
	}
	if O == 2146435072 {
		db = *D(p.Add(a, base.MemoryEA(m, v(u(X<<3)), 9826144, 8)))
		g = db
		goto a
	}
	dd = *D(p.Add(a, base.MemoryEA(m, v(u(X<<3)), 9826176, 8)))
	a5 = dd
	goto v
aA:
	if O == 2146435072 {
		goto aB
	}
	if u(O) <= u(Y+67108864) {
		goto aC
	}
aB:
	g = base.F64_copysign(d(1.5707963267948966), c)
	goto a
aC:
	if bg == 0 {
		goto aD
	}
	if u(O+67108864) < u(Y) {
		T = d(0)
		goto aE
	}
aD:
	dc = Fn11980(m, base.F64_abs(base.F64_div(c, S)))
	a = m.M
	T = dc
aE:
	switch X {
	default:
		a5 = T
		goto v
	case 1:
		goto aF
	case 2:
		goto aG
	case 3:
	}
	g = base.F64_add(base.F64_add(T, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
aG:
	g = base.F64_sub(d(3.141592653589793), base.F64_add(T, d(-1.2246467991473532e-16)))
	goto a
aF:
	g = base.F64_neg(T)
	goto a
av:
	if !(u(aV) < 2146435072) {
		A = base.F64_sub(C, C)
		goto j
	}
	co = Fn11984(m, C, P)
	a = m.M
	at = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	au = *D(p.Add(a, u(P)))
	switch co & 3 {
	default:
	case 1:
		goto aH
	case 2:
		goto aI
	case 3:
		goto aJ
	}
	df = Fn11985(m, au, at, 1)
	a = m.M
	A = df
	goto j
aJ:
	di = Fn11982(m, au, at)
	a = m.M
	A = base.F64_neg(di)
	goto j
aI:
	dh = Fn11985(m, au, at, 1)
	a = m.M
	A = base.F64_neg(dh)
	goto j
aH:
	dg = Fn11982(m, au, at)
	a = m.M
	A = dg
	goto j
am:
	a8 = *D(p.Add(a, v(u(b))+32))
	dj = *D(p.Add(a, v(u(b))+48))
	U = base.F64_sub(base.F64_mul(a8, base.F64_div(bF, dj)), base.F64_mul(k, w))
	if base.F64_eq(U, U)&base.F64_eq(c, c) != 0 {
		goto aK
	}
	h = base.F64_add(c, U)
b:
	*D(p.Add(a, v(u(b))+8)) = h
	E = base.F64_add(h, h)
	cr = m.G0
	R = cr - 16
	m.G0 = R
	aY = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(E))>>32)) & 2147483647
	if 1072243195 < u(aY) {
		goto aL
	}
	if u(aY) < 1045430272 {
		B = E
		goto k
	}
	do = Fn11985(m, E, d(0), 0)
	a = m.M
	B = do
k:
	m.G0 = R + 16
	ay = h
	az = base.F64_mul(base.F64_mul(base.F64_mul(ad, d(0.5)), base.F64_mul(a8, a8)), B)
	goto u
an:
	*J(p.Add(a, v(u(b))+8)) = 4614256656552045848
	ay = d(3.141592653589793)
	az = a7
	goto u
aK:
	bp = base.I64_reinterpret_f64(U)
	aX = base.I32_wrap_i64(j(v(bp) >> 32))
	bi = base.I32_wrap_i64(bp)
	if aX+-1072693248|bi == 0 {
		dk = Fn11980(m, c)
		a = m.M
		h = dk
		goto b
	}
	bj = i(u(aX)>>30) & 2
	a0 = base.I64_reinterpret_f64(c)
	Z = bj | base.I32_wrap_i64(j(v(a0)>>63))
	Q = base.I32_wrap_i64(j(v(a0)>>32)) & 2147483647
	if Q|base.I32_wrap_i64(a0) != 0 {
		goto aM
	}
	switch Z {
	default:
		a9 = c
	case 2:
		goto aN
	case 3:
		goto aO
	}
w:
	h = a9
	goto b
aM:
	aa = aX & 2147483647
	if aa|bi != 0 {
		goto aP
	}
	h = base.F64_copysign(d(1.5707963267948966), c)
	goto b
aO:
	h = d(-3.141592653589793)
	goto b
aN:
	h = d(3.141592653589793)
	goto b
aP:
	if aa != 2146435072 {
		goto aQ
	}
	if Q == 2146435072 {
		dl = *D(p.Add(a, base.MemoryEA(m, v(u(Z<<3)), 9826144, 8)))
		h = dl
		goto b
	}
	dn = *D(p.Add(a, base.MemoryEA(m, v(u(Z<<3)), 9826176, 8)))
	a9 = dn
	goto w
aQ:
	if Q == 2146435072 {
		goto aR
	}
	if u(Q) <= u(aa+67108864) {
		goto aS
	}
aR:
	h = base.F64_copysign(d(1.5707963267948966), c)
	goto b
aS:
	if bj == 0 {
		goto aT
	}
	if u(Q+67108864) < u(aa) {
		V = d(0)
		goto aU
	}
aT:
	dm = Fn11980(m, base.F64_abs(base.F64_div(c, U)))
	a = m.M
	V = dm
aU:
	switch Z {
	default:
		a9 = V
		goto w
	case 1:
		goto aV
	case 2:
		goto aW
	case 3:
	}
	h = base.F64_add(base.F64_add(V, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto b
aW:
	h = base.F64_sub(d(3.141592653589793), base.F64_add(V, d(-1.2246467991473532e-16)))
	goto b
aV:
	h = base.F64_neg(V)
	goto b
aL:
	if !(u(aY) < 2146435072) {
		B = base.F64_sub(E, E)
		goto k
	}
	cs = Fn11984(m, E, R)
	a = m.M
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	ax = *D(p.Add(a, u(R)))
	switch cs & 3 {
	default:
	case 1:
		goto aX
	case 2:
		goto aY
	case 3:
		goto aZ
	}
	dp = Fn11985(m, ax, aw, 1)
	a = m.M
	B = dp
	goto k
aZ:
	ds = Fn11982(m, ax, aw)
	a = m.M
	B = base.F64_neg(ds)
	goto k
aY:
	dr = Fn11985(m, ax, aw, 1)
	a = m.M
	B = base.F64_neg(dr)
	goto k
aX:
	dq = Fn11982(m, ax, aw)
	a = m.M
	B = dq
	goto k
m:
	*D(p.Add(a, u(bk))) = aB
	goto n
ao:
	if base.F64_le(bI, d(0)) == 0 {
		goto a0
	}
	bL = d(0)
	if base.F64_gt(aA, bL) != 0 {
		aB = bL
		goto m
	}
	goto n
ap:
	bK = d(3.141592653589793)
	if base.F64_gt(aA, bK) != 0 {
		aB = bK
		goto m
	}
	goto n
a0:
	bM = d(-3.141592653589793)
	if base.F64_lt(aA, bM) == 0 {
		goto n
	}
	aB = bM
	goto m
aq:
	bO = d(3.141592653589793)
	goto ar
o:
	*D(p.Add(a, u(bl))) = aD
	goto p
as:
	if base.F64_le(bP, d(0)) == 0 {
		goto a1
	}
	bS = d(0)
	if base.F64_gt(aC, bS) != 0 {
		aD = bS
		goto o
	}
	goto p
at:
	bR = d(3.141592653589793)
	if base.F64_gt(aC, bR) != 0 {
		aD = bR
		goto o
	}
	goto p
a1:
	bT = d(-3.141592653589793)
	if base.F64_lt(aC, bT) == 0 {
		goto p
	}
	aD = bT
	goto o
}
func Fn40582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aI, c, o, R, e, f, q, S, aJ, T, r, aK, U, aL, V, aM i
	var aN, aO, aP, aQ, W, aR, aS, A, C, X, aT, E, F, G, Y, Z i
	var aU, aV, K, aa, g, L, ab, ac, ad, aW, aX, s, aY, aZ, N, ae i
	var af, a0, a1, a2, ag, O, a3, ah, a4, y, a5, ai, a6, a7, a8, a9 i
	var l, ba, bb, bc, bd, be, bf, bg, aj, k, P, ak, al, am, bh, bi i
	var Q, bj, bk, an, ao, ap, bl, bm, aq, bn, ar, bo, bp, as, bq, at i
	var br, bs, bt, bu, t, bv, bw, bx, au, by, w, bz, av, bA, bB, bC i
	var aw, x, bD, bE, ax, z, bF, ay, bG, bH, az, aA, aB, bI, bJ, aC i
	var aD, bK, bL, aE, bM, bN, aF, bO, bP, aG, bQ, bR, aH, bS, n i
	var bT, bU, bV, bW, bX, bY, bZ, b0 d
	var b1, b2, b3, b4, b5 j
	_, _ = bz, bF
	aI = m.G0
	c = aI - 352
	m.G0 = c
	o = 1
	R = 24
	e = l1 + R
	f = l2 + R
	bT = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bU = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bT, bU) != 0 {
		q = o
		goto b
	}
	bV = *D(p.Add(a, u(e)))
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bV, bW) != 0 {
		q = o
		goto b
	}
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bY = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(bX, bY) != 0 {
		q = o
		goto b
	}
	bZ = *D(p.Add(a, v(u(e))+8))
	b0 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(bZ, b0) != 0 {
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
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	T = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	aK = *I(p.Add(a, v(u(l0))+16))
	U = *I(p.Add(a, v(u(l0))+12))
	aL = *I(p.Add(a, v(u(l0))+8))
	V = *I(p.Add(a, v(u(l0))+4))
	aM = *I(p.Add(a, u(l0)))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aN != S {
		goto e
	}
	aO = *I(p.Add(a, v(u(l1))+64))
	aP = *I(p.Add(a, v(u(l1))+68))
	if u(aO+1) < u(aP) {
		n = S
		goto a
	}
e:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aQ != 1 {
		goto f
	}
	W = 1
	aR = *I(p.Add(a, v(u(l2))+64))
	aS = *I(p.Add(a, v(u(l2))+68))
	if u(aR+W) < u(aS) {
		n = W
		goto a
	}
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 4))) = C
	*I(p.Add(a, v(u(c))+344)) = A
	X = *I(p.Add(a, v(u(l2))+16))
	if -1 < X {
		goto g
	}
	E = U + 4
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	*I(p.Add(a, v(u(c))+340)) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, v(u(c))+336)) = G
	Y = *I(p.Add(a, u(l2)))
	Z = *I(p.Add(a, u(l1)))
	aU = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+332)) = aU
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+328)) = aV
	K = 0
	*I(p.Add(a, v(u(c))+324)) = K
	*I(p.Add(a, v(u(c))+320)) = K
	*I(p.Add(a, v(u(c))+316)) = K
	aa = c + 344
	g = c + 324
	L = c + 320
	ab = c + 316
	ac = c + 332
	ad = c + 328
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aX = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aW + aX*s
	aY = *I(p.Add(a, u(aa)))
	aZ = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = aY + aZ*s + s
	N = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = N + s
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = N
	ae = N
i:
	af = *I(p.Add(a, u(g)))
	a0 = *I(p.Add(a, u(ab)))
	if af == a0 {
		ag = ae
		goto j
	}
	a1 = Fn29510(m, Z, af, l1+s, f, r)
	a = m.M
	if a1 != 0 {
		goto k
	}
	a2 = *I(p.Add(a, u(L)))
	ag = a2
j:
	*I(p.Add(a, u(g))) = ag
	y = 1
	*B(p.Add(a, v(u(c))+312)) = b(y)
	*I(p.Add(a, v(u(c))+308)) = C
	*I(p.Add(a, v(u(c))+304)) = A
	a5 = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+300)) = a5
	Fn29670(m, c+300, y)
	a = m.M
	ai = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+324)) = ai
	*I(p.Add(a, v(u(c))+320)) = ai + 24
	Fn29670(m, c+300, 1)
	a = m.M
l:
	a6 = *I(p.Add(a, v(u(c))+320))
	a7 = *I(p.Add(a, v(u(c))+316))
	if a6 == a7 {
		n = y
		goto a
	}
	a8 = *I(p.Add(a, v(u(c))+324))
	a9 = Fn29510(m, 0-Z, a8, e, f, r)
	a = m.M
	if a9 != 0 {
		n = y
		goto a
	}
	l = 0
	*B(p.Add(a, v(u(c))+296)) = b(l)
	ba = 1
	*B(p.Add(a, v(u(c))+292)) = b(ba)
	*I(p.Add(a, v(u(c))+288)) = C
	*I(p.Add(a, v(u(c))+284)) = A
	bb = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+280)) = bb
	bc = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+276)) = bc
	bd = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+272)) = bd
	be = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+268)) = be
	*I(p.Add(a, v(u(c))+264)) = l1
	bf = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+260)) = bf
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = bg
	*I(p.Add(a, v(u(c))+252)) = l
	*I(p.Add(a, v(u(c))+248)) = l
	*I(p.Add(a, v(u(c))+244)) = l
	aj = c + 336
	k = c + 252
	P = c + 248
	ak = c + 244
	al = c + 260
	am = c + 256
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bi = *I(p.Add(a, v(u(l2))+56))
	Q = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bh + (l-bi)*Q
	bj = *I(p.Add(a, u(aj)))
	bk = *I(p.Add(a, v(u(l2))+60))
	an = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = bj + (l-bk)*Q + an
	ao = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ao + an
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = ao
m:
	ap = *I(p.Add(a, u(k)))
	bl = *I(p.Add(a, u(ak)))
	if ap == bl {
		goto c
	}
	bm = Fn29510(m, Y, ap+-24, l2+Q, e, r)
	a = m.M
	if bm == 0 {
		goto c
	}
	aq = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = aq + -24
	*I(p.Add(a, u(P))) = aq
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	ar = 1
	*I(p.Add(a, u(al))) = bn + ar
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	*I(p.Add(a, u(am))) = bo + ar
	goto m
a:
	m.G0 = c + 352
	return n
g:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 28, 4)))
	E = aT + X*24
	goto h
k:
	O = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = O + 24
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ah = 1
	*I(p.Add(a, u(ac))) = a3 + ah
	*I(p.Add(a, u(L))) = O
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(ad))) = a4 + ah
	ae = O
	goto i
n:
	n = 0
	goto a
o:
	as = 1
	*B(p.Add(a, v(u(c))+240)) = b(as)
	*I(p.Add(a, v(u(c))+236)) = F
	*I(p.Add(a, v(u(c))+232)) = G
	bq = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bq
	Fn30981(m, c+228, as)
	a = m.M
	at = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = at
	*I(p.Add(a, v(u(c))+248)) = at + -24
	Fn30981(m, c+228, 1)
	a = m.M
p:
	br = *I(p.Add(a, v(u(c))+248))
	bs = *I(p.Add(a, v(u(c))+244))
	if br == bs {
		goto d
	}
	bt = *I(p.Add(a, v(u(c))+252))
	bu = Fn29510(m, 0-Y, bt+-24, f, e, r)
	a = m.M
	if bu != 0 {
		goto d
	}
	t = 0
	*B(p.Add(a, v(u(c))+224)) = b(t)
	*B(p.Add(a, v(u(c))+220)) = b(t)
	*I(p.Add(a, v(u(c))+216)) = F
	*I(p.Add(a, v(u(c))+212)) = G
	bv = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+208)) = bv
	bw = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+196)) = bw
	bx = *I(p.Add(a, v(u(c))+248))
	au = -24
	*I(p.Add(a, v(u(c))+204)) = bx + au
	by = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+200)) = by + au
	*I(p.Add(a, v(u(c))+192)) = l2
	w = c + 32
	*H(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 2))) = h(t)
	*I(p.Add(a, v(u(w))+24)) = -1
	*B(p.Add(a, v(u(w))+20)) = b(t)
	*I(p.Add(a, v(u(w))+16)) = t
	bz = Fn29511(m, c+64)
	a = m.M
	av = -1
	*I(p.Add(a, v(u(c))+84)) = av
	*I(p.Add(a, v(u(c))+68)) = aM
	*I(p.Add(a, v(u(c))+148)) = av
	*I(p.Add(a, v(u(c))+132)) = aL
	bA = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+80)) = bA
	b1 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+72)) = b1
	bB = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+144)) = bB
	b2 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+136)) = b2
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	aw = c + 8
	x = Fn40597(m, c+264, c+192, w, aK, r, T)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto q
	}
	bE = m.G0
	ax = 16
	z = bE - ax
	m.G0 = z
	Fn35353(m, z+8, x)
	a = m.M
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = b3
	bF = Fn35354(m, aw, bC)
	a = m.M
	m.G0 = z + ax
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	az = bG + bH
	aA = base.I32_div_u_s(az, i(25))
	aB = ay + aA<<2
	bI = *I(p.Add(a, v(u(x))+8))
	if bI != ay {
		goto r
	}
	aC = 0
s:
	*I(p.Add(a, v(u(c))+4)) = aC
	*I(p.Add(a, u(c))) = aB
	b4 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+16)) = b4
	b5 = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = b5
	aD = Fn35352(m, c+16)
	a = m.M
	if aD == 0 {
		goto t
	}
	bK = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))) = b(bK)
t:
	if aD != 0 {
		goto n
	}
	bL = *I(p.Add(a, v(u(c))+252))
	aE = -24
	*I(p.Add(a, v(u(c))+252)) = bL + aE
	bM = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bM + aE
	bN = *I(p.Add(a, v(u(c))+260))
	aF = 1
	*I(p.Add(a, v(u(c))+260)) = bN + aF
	Fn30981(m, c+228, aF)
	a = m.M
	bO = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bO + 1
	goto p
c:
	bp = *I(p.Add(a, u(P)))
	*I(p.Add(a, u(k))) = bp
	goto o
d:
	bP = *I(p.Add(a, v(u(c))+324))
	aG = 24
	*I(p.Add(a, v(u(c))+324)) = bP + aG
	bQ = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+320)) = bQ + aG
	bR = *I(p.Add(a, v(u(c))+332))
	aH = 1
	*I(p.Add(a, v(u(c))+332)) = bR + aH
	Fn29670(m, c+300, aH)
	a = m.M
	bS = *I(p.Add(a, v(u(c))+328))
	*I(p.Add(a, v(u(c))+328)) = bS + 1
	goto l
q:
	return 0
r:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	aC = bJ + (az-aA*25)*160
	goto s
}
func Fn40816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, bq, b, ad, ae, br, r, bs, af, ag, ah, bt, s, bu, ai, aj i
	var ak, bv, al, t, am, an, bw, ao, w, bx, by, ap, k, aq, ar, bz i
	var as, l, at, au, bA, av, n, aw, ax, bB, ay, o, az, aA, aB, bC i
	var aC, q, x, bD, e, aD, bE, bF, bG, aE, A, R, bH, f, aF, bI i
	var bJ, bK, aG, B, S, bL, g, aH, bM, bN, bO, aI, C, T, bP, h i
	var aJ, bQ, bR, bS, aK, y, aL, L, aM, aN, aO, aP, aQ, aR, aS, aT i
	var aU, U, aV, V, W, X, Y, bT, bU, bV, aW, c i
	var bW, bX, bY, bZ, b0, b1, b2, aX, b3, b4, b5, b6, b7, aY, b8, b9 d
	var ca, cb, cc, cd, ce, cf, cg, ch, E, F, G, H, aZ, a0, a1, N d
	var a2, a3, a4, Z, a5, aa, a6, a7, a8, a9, ba, O, bb, P, bc, bd d
	var be, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw d
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM d
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, ab, bf, cX, cY, bg, bh d
	var bi, cZ, bj, bk, c0, ac, c1, bl, z, bm, bn d
	var bo, bp, Q j
	K = 0
	bq = m.G0
	b = bq - 256
	m.G0 = b
	ad = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 216, 4))) = ad
	*I(p.Add(a, v(u(b))+192)) = ad
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 224, 8))) = bW
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 8))) = bX
	bY = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*D(p.Add(a, v(u(b))+200)) = bY
	bZ = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	*D(p.Add(a, v(u(b))+208)) = bZ
	ae = b + 216
	br = m.G0
	r = br - 32
	m.G0 = r
	b0 = *D(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8))) = b0
	b1 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, v(u(r))+16)) = b1
	b2 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(r))+8)) = b2
	bs = Fn32949(m, r+24, r+16, r+8)
	a = m.M
	if bs == K {
		af = K
		goto i
	}
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(ae)), 16, 8)))
	b3 = *D(p.Add(a, v(u(l1))+8))
	b4 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	af = base.F64_ge(aX, b3) & base.F64_le(aX, b4)
i:
	m.G0 = r + 32
	if af != 0 {
		c = K
		goto a
	}
	ag = b + 192
	ah = 0
	bt = m.G0
	s = bt - 32
	m.G0 = s
	b5 = *D(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8))) = b5
	b6 = *D(p.Add(a, u(l1)))
	*D(p.Add(a, v(u(s))+16)) = b6
	b7 = *D(p.Add(a, v(u(l1))+16))
	*D(p.Add(a, v(u(s))+8)) = b7
	bu = Fn32949(m, s+24, s+16, s+8)
	a = m.M
	if bu == ah {
		ai = ah
		goto j
	}
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(ag)), 16, 8)))
	b8 = *D(p.Add(a, v(u(l1))+8))
	b9 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	ai = base.F64_ge(aY, b8) & base.F64_le(aY, b9)
j:
	m.G0 = s + 32
	if ai != 0 {
		c = K
		goto a
	}
	bo = 9221120237041090560
	*J(p.Add(a, v(u(b))+184)) = bo
	*J(p.Add(a, v(u(b))+176)) = bo
	*I(p.Add(a, v(u(b))+168)) = 10841392
	aj = b + 216
	ak = b + 168
	bv = m.G0
	al = 16
	t = bv - al
	m.G0 = t
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = ca
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 8)))
	*D(p.Add(a, u(t))) = cb
	Fn29842(m, t+8, t)
	a = m.M
	cc = *D(p.Add(a, v(u(t))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 8))) = cc
	cd = *D(p.Add(a, u(t)))
	*D(p.Add(a, base.MemoryEA(m, v(u(ak)), 16, 8))) = cd
	m.G0 = t + al
	bp = 9221120237041090560
	*J(p.Add(a, v(u(b))+160)) = bp
	*J(p.Add(a, v(u(b))+152)) = bp
	*I(p.Add(a, v(u(b))+144)) = 10841392
	am = b + 192
	an = b + 144
	bw = m.G0
	ao = 16
	w = bw - ao
	m.G0 = w
	ce = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = ce
	cf = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 16, 8)))
	*D(p.Add(a, u(w))) = cf
	Fn29842(m, w+8, w)
	a = m.M
	cg = *D(p.Add(a, v(u(w))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 8))) = cg
	ch = *D(p.Add(a, u(w)))
	*D(p.Add(a, base.MemoryEA(m, v(u(an)), 16, 8))) = ch
	m.G0 = w + ao
	E = *D(p.Add(a, v(u(b))+176))
	*D(p.Add(a, v(u(b))+136)) = E
	F = *D(p.Add(a, v(u(b))+184))
	*D(p.Add(a, v(u(b))+128)) = F
	G = *D(p.Add(a, v(u(b))+152))
	*D(p.Add(a, v(u(b))+120)) = G
	H = *D(p.Add(a, v(u(b))+160))
	*D(p.Add(a, v(u(b))+112)) = H
	if base.F64_gt(E, G) != 0 {
		goto k
	}
	aZ = E
	a0 = H
	a1 = G
	N = F
l:
	Q = 9221120237041090560
	*J(p.Add(a, v(u(b))+104)) = Q
	*J(p.Add(a, v(u(b))+96)) = Q
	*J(p.Add(a, v(u(b))+80)) = Q
	*J(p.Add(a, v(u(b))+72)) = Q
	Fn40826(m, aZ, N, a1, a0, b+64, l3)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto m
	}
	a2 = *D(p.Add(a, u(l1)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 248, 8))) = a2
	a3 = *D(p.Add(a, v(u(l1))+16))
	a4 = *D(p.Add(a, v(u(b))+72))
	*D(p.Add(a, v(u(b))+240)) = a4
	if base.F64_lt(base.F64_sub(a3, a2), d(6.283185307179586)) == 0 {
		goto b
	}
	Z = *D(p.Add(a, v(u(b))+96))
	a5 = base.F64_sub(Z, a4)
	if base.F64_lt(a5, d(6.283185307179586)) == 0 {
		goto b
	}
	aa = Fn29860(m, b+248, b+240)
	a = m.M
	if base.F64_lt(aa, d(0)) != 0 {
		goto n
	}
	a6 = aa
o:
	a7 = *D(p.Add(a, v(u(b))+248))
	a8 = base.F64_add(a6, a7)
	if base.F64_gt(a8, a3) == 0 {
		goto b
	}
	a9 = base.F64_add(a5, base.F64_add(a8, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(a9, Z)), d(3.141592653589793)) != 0 {
		goto p
	}
	ba = a9
q:
	if base.F64_lt(ba, a7) != 0 {
		goto h
	}
b:
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	bb = *D(p.Add(a, v(u(b))+80))
	if base.F64_lt(O, bb) != 0 {
		goto h
	}
	P = *D(p.Add(a, v(u(l1))+8))
	bc = *D(p.Add(a, v(u(b))+104))
	if base.F64_gt(P, bc) == 0 {
		goto r
	}
h:
	c = 1
a:
	m.G0 = b + 256
	return c
k:
	*D(p.Add(a, v(u(b))+120)) = E
	*D(p.Add(a, v(u(b))+136)) = G
	*D(p.Add(a, v(u(b))+128)) = H
	*D(p.Add(a, v(u(b))+112)) = F
	aZ = G
	a0 = F
	a1 = E
	N = H
	goto l
m:
	return 0
r:
	bd = *D(p.Add(a, u(l1)))
	*D(p.Add(a, v(u(b))+32)) = bd
	*D(p.Add(a, v(u(b))+24)) = P
	be = *D(p.Add(a, v(u(l1))+16))
	*D(p.Add(a, v(u(b))+16)) = be
	*D(p.Add(a, v(u(b))+8)) = O
	by = m.G0
	ap = 80
	k = by - ap
	m.G0 = k
	ci = *D(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 8))) = ci
	cj = *D(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8)))
	*D(p.Add(a, v(u(k))+24)) = cj
	ck = *D(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8)))
	*D(p.Add(a, v(u(k))+16)) = ck
	cl = *D(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8)))
	*D(p.Add(a, v(u(k))+8)) = cl
	Fn30096(m, k+40, k+32, k+24, k+16, k+8, l3)
	a = m.M
	cm = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b+248)), 0, 8))) = cm
	m.G0 = k + ap
	aq = 32
	ar = 24
	bz = m.G0
	as = 80
	l = bz - as
	m.G0 = l
	cn = *D(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 8))) = cn
	co = *D(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8)))
	*D(p.Add(a, v(u(l))+24)) = co
	cp = *D(p.Add(a, base.MemoryEA(m, v(u(b+aq)), 0, 8)))
	*D(p.Add(a, v(u(l))+16)) = cp
	cq = *D(p.Add(a, base.MemoryEA(m, v(u(b+ar)), 0, 8)))
	*D(p.Add(a, v(u(l))+8)) = cq
	Fn30096(m, l+40, l+aq, l+ar, l+16, l+8, l3)
	a = m.M
	cr = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b+240)), 0, 8))) = cr
	m.G0 = l + as
	at = 16
	au = 24
	bA = m.G0
	av = 80
	n = bA - av
	m.G0 = n
	cs = *D(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 8))) = cs
	ct = *D(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8)))
	*D(p.Add(a, v(u(n))+24)) = ct
	cu = *D(p.Add(a, base.MemoryEA(m, v(u(b+at)), 0, 8)))
	*D(p.Add(a, v(u(n))+16)) = cu
	cv = *D(p.Add(a, base.MemoryEA(m, v(u(b+au)), 0, 8)))
	*D(p.Add(a, v(u(n))+8)) = cv
	Fn30096(m, n+40, n+32, n+au, n+at, n+8, l3)
	a = m.M
	cw = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = cw
	m.G0 = n + av
	aw = 32
	ax = 8
	bB = m.G0
	ay = 80
	o = bB - ay
	m.G0 = o
	cx = *D(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 8))) = cx
	cy = *D(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8)))
	*D(p.Add(a, v(u(o))+24)) = cy
	cz = *D(p.Add(a, base.MemoryEA(m, v(u(b+aw)), 0, 8)))
	*D(p.Add(a, v(u(o))+16)) = cz
	cA = *D(p.Add(a, base.MemoryEA(m, v(u(b+ax)), 0, 8)))
	*D(p.Add(a, v(u(o))+8)) = cA
	Fn30096(m, o+40, o+aw, o+24, o+16, o+ax, l3)
	a = m.M
	cB = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = cB
	m.G0 = o + ay
	az = 16
	aA = 8
	aB = 40
	bC = m.G0
	aC = 80
	q = bC - aC
	m.G0 = q
	cC = *D(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 8))) = cC
	cD = *D(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8)))
	*D(p.Add(a, v(u(q))+24)) = cD
	cE = *D(p.Add(a, base.MemoryEA(m, v(u(b+az)), 0, 8)))
	*D(p.Add(a, v(u(q))+16)) = cE
	cF = *D(p.Add(a, base.MemoryEA(m, v(u(b+aA)), 0, 8)))
	*D(p.Add(a, v(u(q))+8)) = cF
	Fn30096(m, q+aB, q+32, q+24, q+az, q+aA, l3)
	a = m.M
	cG = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b+aB)), 0, 8))) = cG
	m.G0 = q + aC
	x = 0
	bD = m.G0
	e = bD - 32
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = 0
	*J(p.Add(a, v(u(e))+16)) = 4614256656552045848
	cH = *D(p.Add(a, base.MemoryEA(m, v(u(b+248)), 0, 8)))
	cI = *D(p.Add(a, base.MemoryEA(m, v(u(b+240)), 0, 8)))
	*D(p.Add(a, v(u(e))+8)) = base.F64_sub(cH, cI)
	aD = e + 8
	Fn30061(m, aD)
	a = m.M
	bE = Fn29370(m, aD, e+24)
	a = m.M
	if bE != 0 {
		A = x
		goto c
	}
	bF = Fn29370(m, e+8, e+16)
	a = m.M
	if bF != 0 {
		A = x
		goto c
	}
	cJ = *D(p.Add(a, v(u(e))+16))
	*D(p.Add(a, u(e))) = base.F64_neg(cJ)
	bG = Fn29370(m, e+8, e)
	a = m.M
	if bG != 0 {
		A = x
		goto c
	}
	cK = *D(p.Add(a, v(u(e))+8))
	if base.F64_gt(cK, d(0)) != 0 {
		goto s
	}
	aE = 1
t:
	A = aE
c:
	m.G0 = e + 32
	R = 0
	bH = m.G0
	f = bH - 32
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = 0
	*J(p.Add(a, v(u(f))+16)) = 4614256656552045848
	cL = *D(p.Add(a, base.MemoryEA(m, v(u(b+248)), 0, 8)))
	cM = *D(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8)))
	*D(p.Add(a, v(u(f))+8)) = base.F64_sub(cL, cM)
	aF = f + 8
	Fn30061(m, aF)
	a = m.M
	bI = Fn29370(m, aF, f+24)
	a = m.M
	if bI != 0 {
		B = R
		goto d
	}
	bJ = Fn29370(m, f+8, f+16)
	a = m.M
	if bJ != 0 {
		B = R
		goto d
	}
	cN = *D(p.Add(a, v(u(f))+16))
	*D(p.Add(a, u(f))) = base.F64_neg(cN)
	bK = Fn29370(m, f+8, f)
	a = m.M
	if bK != 0 {
		B = R
		goto d
	}
	cO = *D(p.Add(a, v(u(f))+8))
	if base.F64_gt(cO, d(0)) != 0 {
		goto u
	}
	aG = 1
v:
	B = aG
d:
	m.G0 = f + 32
	S = 0
	bL = m.G0
	g = bL - 32
	m.G0 = g
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = 0
	*J(p.Add(a, v(u(g))+16)) = 4614256656552045848
	cP = *D(p.Add(a, base.MemoryEA(m, v(u(b+248)), 0, 8)))
	cQ = *D(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8)))
	*D(p.Add(a, v(u(g))+8)) = base.F64_sub(cP, cQ)
	aH = g + 8
	Fn30061(m, aH)
	a = m.M
	bM = Fn29370(m, aH, g+24)
	a = m.M
	if bM != 0 {
		C = S
		goto e
	}
	bN = Fn29370(m, g+8, g+16)
	a = m.M
	if bN != 0 {
		C = S
		goto e
	}
	cR = *D(p.Add(a, v(u(g))+16))
	*D(p.Add(a, u(g))) = base.F64_neg(cR)
	bO = Fn29370(m, g+8, g)
	a = m.M
	if bO != 0 {
		C = S
		goto e
	}
	cS = *D(p.Add(a, v(u(g))+8))
	if base.F64_gt(cS, d(0)) != 0 {
		goto w
	}
	aI = 1
x:
	C = aI
e:
	m.G0 = g + 32
	T = 0
	bP = m.G0
	h = bP - 32
	m.G0 = h
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = 0
	*J(p.Add(a, v(u(h))+16)) = 4614256656552045848
	cT = *D(p.Add(a, base.MemoryEA(m, v(u(b+248)), 0, 8)))
	cU = *D(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8)))
	*D(p.Add(a, v(u(h))+8)) = base.F64_sub(cT, cU)
	aJ = h + 8
	Fn30061(m, aJ)
	a = m.M
	bQ = Fn29370(m, aJ, h+24)
	a = m.M
	if bQ != 0 {
		y = T
		goto f
	}
	bR = Fn29370(m, h+8, h+16)
	a = m.M
	if bR != 0 {
		y = T
		goto f
	}
	cV = *D(p.Add(a, v(u(h))+16))
	*D(p.Add(a, u(h))) = base.F64_neg(cV)
	bS = Fn29370(m, h+8, h)
	a = m.M
	if bS != 0 {
		y = T
		goto f
	}
	cW = *D(p.Add(a, v(u(h))+8))
	if base.F64_gt(cW, d(0)) != 0 {
		goto y
	}
	aK = 1
z:
	y = aK
f:
	m.G0 = h + 32
	if A == 0 {
		c = x
		goto a
	}
	if B == 0 {
		c = x
		goto a
	}
	if C == 0 {
		c = x
		goto a
	}
	if y == 0 {
		c = x
		goto a
	}
	aL = 1
	L = 0
	aM = base.B2i32(L < A)
	aN = base.B2i32(L < B)
	aO = base.B2i32(L < C)
	aP = aM & aN & aO
	aQ = base.B2i32(L < y)
	ab = base.F64_add(H, F)
	aR = base.F64_gt(ab, d(0))
	if aP&aQ&aR != 0 {
		c = aL
		goto a
	}
	aS = aM | aN | aO
	if aS|aQ|aR == 0 {
		c = aL
		goto a
	}
	aT = 0
	if aT < y {
		goto A
	}
	aU = aS ^ 1
B:
	if aU != 1 {
		c = aT
		goto a
	}
	U = base.F64_gt(ab, d(0))
	if base.F64_lt(N, P)&U != 0 {
		goto C
	}
	aV = 1
	if base.F64_gt(N, O)^aV|U != 0 {
		c = aV
		goto a
	}
C:
	if U != 0 {
		goto D
	}
	bf = bb
E:
	*D(p.Add(a, u(b))) = bf
	V = b + 136
	W = b + 128
	X = b + 120
	Y = b + 112
	bT = Fn29370(m, b, W)
	a = m.M
	if bT == 0 {
		goto F
	}
	cX = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	z = cX
g:
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8))) = z
	bm = *D(p.Add(a, u(b)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = bm
	aW = 2
	if base.F64_ge(z, bd) == 0 {
		c = aW
		goto a
	}
	if base.F64_le(z, be) == 0 {
		c = aW
		goto a
	}
	if base.F64_gt(ab, d(0)) != 0 {
		goto G
	}
	bn = O
H:
	if base.F64_gt(base.F64_abs(bm), base.F64_abs(bn)) != 0 {
		c = 0
		goto a
	}
	c = 2
	goto a
n:
	a6 = base.F64_add(aa, d(6.283185307179586))
	goto o
p:
	ba = Z
	goto q
s:
	aE = -1
	goto t
u:
	aG = -1
	goto v
w:
	aI = -1
	goto x
y:
	aK = -1
	goto z
A:
	aU = aP
	goto B
D:
	bf = bc
	goto E
F:
	bU = Fn29370(m, b, Y)
	a = m.M
	if bU != 0 {
		cY = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
		z = cY
		goto g
	}
	bV = Fn29370(m, V, X)
	a = m.M
	if bV == 0 {
		goto I
	}
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	if base.F64_lt(bh, bg) != 0 {
		goto J
	}
	bi = bh
K:
	z = bi
	goto g
I:
	cZ = Fn34149(m, W, Y, b, b+248, l3)
	a = m.M
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	bk = Fn11973(m, base.F64_add(cZ, bj), d(6.283185307179586))
	a = m.M
	c0 = *D(p.Add(a, u(b)))
	if base.F64_lt(c0, d(0)) != 0 {
		goto L
	}
	ac = bk
M:
	c1 = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	if base.F64_gt(base.F64_abs(base.F64_sub(bj, c1)), d(3.141592653589793)) != 0 {
		goto N
	}
	bl = ac
O:
	z = bl
	goto g
J:
	bi = bg
	goto K
L:
	ac = base.F64_add(bk, d(-3.141592653589793))
	goto M
N:
	bl = base.F64_add(ac, d(-3.141592653589793))
	goto O
G:
	bn = P
	goto H
}
func Fn43321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aP, c, V, e, f, aQ, g, W, y, X, E, q, r, z, Y, aR i
	var Z, aS, aT, aU, aV, aW, aa, aX, aY, F, G, K, L, ab, ac, aZ i
	var a0, N, ad, k, O, ae, af, ag, a1, a2, s, a3, a4, P, ah, ai i
	var a5, a6, a7, aj, Q, a8, ak, a9, A, ba, al, bb, bc, bd, be, C i
	var bf, bg, bh, bi, bj, am, bk, bl, an, l, R, ao, ap, aq, bm, bn i
	var t, bo, bp, S, ar, as, bq, br, bs, at, T, bt, au, bu, av, bv i
	var aw, bw, bx, by, bz, w, bA, bB, bC, bD, x, bE, ax, bF, bG, bH i
	var bI, bJ, bK, bL, bM, ay, bN, n, bO, az, aA, aB, bP, bQ, bR, bS i
	var aC, bT, bU, bV, bW, bX, aD, bY, bZ, aE, b0, b1, aF, b2, b3, aG i
	var b4, o i
	var aH, aI, aJ, U, aK, b5, aL, aM, aN, aO, b6, b7, b8, b9 d
	var ca, cb, cc, cd, ce, cf j
	_, _ = bE, bJ
	aP = m.G0
	c = aP - 400
	m.G0 = c
	V = 24
	e = l1 + V
	f = l2 + V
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
	U = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aK = base.F64_sub(U, aJ)
	if base.F64_lt(aK, d(6.283185307179586)) == 0 {
		goto c
	}
	b5 = Fn29993(m, g+8, g)
	a = m.M
	aL = *D(p.Add(a, v(u(g))+8))
	aM = base.F64_add(b5, aL)
	if base.F64_gt(aM, aI) == 0 {
		goto c
	}
	aN = base.F64_add(aK, base.F64_add(aM, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aN, U)), d(3.141592653589793)) != 0 {
		goto f
	}
	aO = aN
g:
	if base.F64_lt(aO, aL) != 0 {
		y = 1
		goto d
	}
c:
	W = 1
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b7 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b6, b7) != 0 {
		y = W
		goto d
	}
	b8 = *D(p.Add(a, v(u(e))+8))
	b9 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b8, b9) != 0 {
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
	Y = *I(p.Add(a, v(u(l0))+12))
	aR = *I(p.Add(a, v(u(l0))+8))
	Z = *I(p.Add(a, v(u(l0))+4))
	aS = *I(p.Add(a, u(l0)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aT != X {
		goto h
	}
	aU = *I(p.Add(a, v(u(l1))+64))
	aV = *I(p.Add(a, v(u(l1))+68))
	if u(aU+1) < u(aV) {
		o = X
		goto a
	}
h:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aW != 1 {
		goto i
	}
	aa = 1
	aX = *I(p.Add(a, v(u(l2))+64))
	aY = *I(p.Add(a, v(u(l2))+68))
	if u(aX+aa) < u(aY) {
		o = aa
		goto a
	}
i:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = G
	*I(p.Add(a, v(u(c))+392)) = F
	K = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	*I(p.Add(a, v(u(c))+388)) = L
	*I(p.Add(a, v(u(c))+384)) = K
	ab = *I(p.Add(a, u(l2)))
	ac = *I(p.Add(a, u(l1)))
	aZ = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+380)) = aZ
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+376)) = a0
	N = 0
	*I(p.Add(a, v(u(c))+372)) = N
	*I(p.Add(a, v(u(c))+368)) = N
	*I(p.Add(a, v(u(c))+364)) = N
	ad = c + 392
	k = c + 372
	O = c + 368
	ae = c + 364
	af = c + 380
	ag = c + 376
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a2 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a1 + a2*s
	a3 = *I(p.Add(a, u(ad)))
	a4 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = a3 + a4*s + s
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + s
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = P
	ah = P
j:
	ai = *I(p.Add(a, u(k)))
	a5 = *I(p.Add(a, u(ae)))
	if ai == a5 {
		aj = ah
		goto k
	}
	a6 = Fn29994(m, ac, ai, l1+s, f, r)
	a = m.M
	if a6 != 0 {
		goto l
	}
	a7 = *I(p.Add(a, u(O)))
	aj = a7
k:
	*I(p.Add(a, u(k))) = aj
	A = 1
	*B(p.Add(a, v(u(c))+360)) = b(A)
	*I(p.Add(a, v(u(c))+356)) = G
	*I(p.Add(a, v(u(c))+352)) = F
	ba = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+348)) = ba
	Fn30113(m, c+348, A)
	a = m.M
	al = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+372)) = al
	*I(p.Add(a, v(u(c))+368)) = al + 24
	Fn30113(m, c+348, 1)
	a = m.M
m:
	bb = *I(p.Add(a, v(u(c))+368))
	bc = *I(p.Add(a, v(u(c))+364))
	if bb == bc {
		o = A
		goto a
	}
	bd = *I(p.Add(a, v(u(c))+372))
	be = Fn29994(m, 0-ac, bd, e, f, r)
	a = m.M
	if be != 0 {
		o = A
		goto a
	}
	C = 0
	*B(p.Add(a, v(u(c))+312)) = b(C)
	bf = 1
	*B(p.Add(a, v(u(c))+308)) = b(bf)
	*I(p.Add(a, v(u(c))+304)) = G
	*I(p.Add(a, v(u(c))+300)) = F
	bg = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+296)) = bg
	bh = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+292)) = bh
	bi = *I(p.Add(a, v(u(c))+372))
	*I(p.Add(a, v(u(c))+288)) = bi
	bj = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+284)) = bj
	*I(p.Add(a, v(u(c))+280)) = l1
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = ca
	am = z + 8
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = cb
	bk = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+276)) = bk
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+272)) = bl
	*I(p.Add(a, v(u(c))+268)) = C
	*I(p.Add(a, v(u(c))+264)) = C
	*I(p.Add(a, v(u(c))+260)) = C
	an = c + 384
	l = c + 268
	R = c + 264
	ao = c + 260
	ap = c + 276
	aq = c + 272
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bn = *I(p.Add(a, v(u(l2))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bm + bn*t
	bo = *I(p.Add(a, u(an)))
	bp = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = bo + bp*t + t
	S = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = S + t
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = S
	ar = S
n:
	as = *I(p.Add(a, u(l)))
	bq = *I(p.Add(a, u(ao)))
	if as == bq {
		at = ar
		goto o
	}
	br = Fn29994(m, ab, as, l2+t, e, r)
	a = m.M
	if br != 0 {
		goto p
	}
	bs = *I(p.Add(a, u(R)))
	at = bs
o:
	*I(p.Add(a, u(l))) = at
	av = 1
	*B(p.Add(a, v(u(c))+256)) = b(av)
	*I(p.Add(a, v(u(c))+252)) = L
	*I(p.Add(a, v(u(c))+248)) = K
	bv = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+244)) = bv
	Fn30113(m, c+244, av)
	a = m.M
	aw = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+268)) = aw
	*I(p.Add(a, v(u(c))+264)) = aw + 24
	Fn30113(m, c+244, 1)
	a = m.M
q:
	bw = *I(p.Add(a, v(u(c))+264))
	bx = *I(p.Add(a, v(u(c))+260))
	if bw == bx {
		goto e
	}
	by = *I(p.Add(a, v(u(c))+268))
	bz = Fn29994(m, 0-ab, by, f, e, r)
	a = m.M
	if bz != 0 {
		goto e
	}
	w = 0
	*B(p.Add(a, v(u(c))+208)) = b(w)
	*B(p.Add(a, v(u(c))+204)) = b(w)
	*I(p.Add(a, v(u(c))+200)) = L
	*I(p.Add(a, v(u(c))+196)) = K
	bA = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+192)) = bA
	bB = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+188)) = bB
	bC = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+184)) = bC
	bD = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+180)) = bD
	*I(p.Add(a, v(u(c))+176)) = l2
	cc = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = cc
	cd = *J(p.Add(a, u(am)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = cd
	x = c + 16
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 2))) = h(w)
	*I(p.Add(a, v(u(x))+24)) = -1
	*B(p.Add(a, v(u(x))+20)) = b(w)
	*I(p.Add(a, v(u(x))+16)) = w
	bE = Fn29995(m, c+48)
	a = m.M
	ax = -1
	*I(p.Add(a, v(u(c))+68)) = ax
	*I(p.Add(a, v(u(c))+52)) = aS
	*I(p.Add(a, v(u(c))+132)) = ax
	*I(p.Add(a, v(u(c))+116)) = aR
	bF = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+64)) = bF
	ce = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+56)) = ce
	bG = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+128)) = bG
	cf = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+120)) = cf
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bI = *I(p.Add(a, u(q)))
	bJ = Fn29978(m, c+280, c+176, x, z, r, q)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto r
	}
	bL = *I(p.Add(a, v(u(q))+4))
	*I(p.Add(a, v(u(c))+12)) = bL
	bM = *I(p.Add(a, u(q)))
	*I(p.Add(a, v(u(c))+8)) = bM + (bH - bI)
	ay = c + 8
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	n = bN
s:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	if n == bO {
		goto t
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4)))
	if az == 2 {
		goto u
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(n+96)), 0, 4)))
	if aA != 2 {
		goto v
	}
u:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if 246 < u((bP+-58)&255) {
		goto b
	}
	bQ = 49
	*B(p.Add(a, u(aB))) = b(bQ)
b:
	n = n + 160
	goto s
a:
	m.G0 = c + 400
	return o
f:
	aO = U
	goto g
l:
	Q = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = Q + 24
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ak = 1
	*I(p.Add(a, u(af))) = a8 + ak
	*I(p.Add(a, u(O))) = Q
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = a9 + ak
	ah = Q
	goto j
w:
	o = 0
	goto a
p:
	T = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = T + 24
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	au = 1
	*I(p.Add(a, u(ap))) = bt + au
	*I(p.Add(a, u(R))) = T
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	*I(p.Add(a, u(aq))) = bu + au
	ar = T
	goto n
e:
	b1 = *I(p.Add(a, v(u(c))+372))
	aF = 24
	*I(p.Add(a, v(u(c))+372)) = b1 + aF
	b2 = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+368)) = b2 + aF
	b3 = *I(p.Add(a, v(u(c))+380))
	aG = 1
	*I(p.Add(a, v(u(c))+380)) = b3 + aG
	Fn30113(m, c+348, aG)
	a = m.M
	b4 = *I(p.Add(a, v(u(c))+376))
	*I(p.Add(a, v(u(c))+376)) = b4 + 1
	goto m
r:
	return 0
x:
	if bW != 0 {
		goto w
	}
	bX = *I(p.Add(a, v(u(c))+268))
	aD = 24
	*I(p.Add(a, v(u(c))+268)) = bX + aD
	bY = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+264)) = bY + aD
	bZ = *I(p.Add(a, v(u(c))+276))
	aE = 1
	*I(p.Add(a, v(u(c))+276)) = bZ + aE
	Fn30113(m, c+244, aE)
	a = m.M
	b0 = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = b0 + 1
	goto q
t:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV)), 9, 1))))
	goto x
v:
	switch az + -1 {
	case 0, 2:
		goto y
	default:
	}
	switch aA + -1 {
	case 0, 2:
	default:
		goto b
	}
y:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(n+88)), 0, 4)))
	if bR != 0 {
		goto b
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(n+152)), 0, 4)))
	if bS != 0 {
		goto b
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	if 245 < u((bT+-58)&255) {
		goto b
	}
	bU = 48
	*B(p.Add(a, u(aC))) = b(bU)
	goto b
}
func Fn43477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aP, c, V, e, f, aQ, g, W, y, X, E, q, r, z, Y, aR i
	var Z, aS, aT, aU, aV, aW, aa, aX, aY, F, G, K, L, ab, ac, aZ i
	var a0, N, ad, k, O, ae, af, ag, a1, a2, s, a3, a4, P, ah, ai i
	var a5, a6, a7, aj, Q, a8, ak, a9, A, ba, al, bb, bc, bd, be, C i
	var bf, bg, bh, bi, bj, am, bk, bl, an, l, R, ao, ap, aq, bm, bn i
	var t, bo, bp, S, ar, as, bq, br, bs, at, T, bt, au, bu, av, bv i
	var aw, bw, bx, by, bz, w, bA, bB, bC, bD, x, bE, ax, bF, bG, bH i
	var bI, bJ, bK, bL, bM, ay, bN, n, bO, az, aA, aB, bP, bQ, bR, bS i
	var aC, bT, bU, bV, bW, bX, aD, bY, bZ, aE, b0, b1, aF, b2, b3, aG i
	var b4, o i
	var aH, aI, aJ, U, aK, b5, aL, aM, aN, aO, b6, b7, b8, b9 d
	var ca, cb, cc, cd, ce, cf j
	_, _ = bE, bJ
	aP = m.G0
	c = aP - 400
	m.G0 = c
	V = 24
	e = l1 + V
	f = l2 + V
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
	U = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aK = base.F64_sub(U, aJ)
	if base.F64_lt(aK, d(6.283185307179586)) == 0 {
		goto c
	}
	b5 = Fn29993(m, g+8, g)
	a = m.M
	aL = *D(p.Add(a, v(u(g))+8))
	aM = base.F64_add(b5, aL)
	if base.F64_gt(aM, aI) == 0 {
		goto c
	}
	aN = base.F64_add(aK, base.F64_add(aM, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aN, U)), d(3.141592653589793)) != 0 {
		goto f
	}
	aO = aN
g:
	if base.F64_lt(aO, aL) != 0 {
		y = 1
		goto d
	}
c:
	W = 1
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b7 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(b6, b7) != 0 {
		y = W
		goto d
	}
	b8 = *D(p.Add(a, v(u(e))+8))
	b9 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b8, b9) != 0 {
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
	Y = *I(p.Add(a, v(u(l0))+12))
	aR = *I(p.Add(a, v(u(l0))+8))
	Z = *I(p.Add(a, v(u(l0))+4))
	aS = *I(p.Add(a, u(l0)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aT != X {
		goto h
	}
	aU = *I(p.Add(a, v(u(l1))+64))
	aV = *I(p.Add(a, v(u(l1))+68))
	if u(aU+1) < u(aV) {
		o = X
		goto a
	}
h:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aW != 1 {
		goto i
	}
	aa = 1
	aX = *I(p.Add(a, v(u(l2))+64))
	aY = *I(p.Add(a, v(u(l2))+68))
	if u(aX+aa) < u(aY) {
		o = aa
		goto a
	}
i:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = G
	*I(p.Add(a, v(u(c))+392)) = F
	K = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	*I(p.Add(a, v(u(c))+388)) = L
	*I(p.Add(a, v(u(c))+384)) = K
	ab = *I(p.Add(a, u(l2)))
	ac = *I(p.Add(a, u(l1)))
	aZ = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+380)) = aZ
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+376)) = a0
	N = 0
	*I(p.Add(a, v(u(c))+372)) = N
	*I(p.Add(a, v(u(c))+368)) = N
	*I(p.Add(a, v(u(c))+364)) = N
	ad = c + 392
	k = c + 372
	O = c + 368
	ae = c + 364
	af = c + 380
	ag = c + 376
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a2 = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a1 + a2*s
	a3 = *I(p.Add(a, u(ad)))
	a4 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = a3 + a4*s + s
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + s
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = P
	ah = P
j:
	ai = *I(p.Add(a, u(k)))
	a5 = *I(p.Add(a, u(ae)))
	if ai == a5 {
		aj = ah
		goto k
	}
	a6 = Fn29994(m, ac, ai, l1+s, f, r)
	a = m.M
	if a6 != 0 {
		goto l
	}
	a7 = *I(p.Add(a, u(O)))
	aj = a7
k:
	*I(p.Add(a, u(k))) = aj
	A = 1
	*B(p.Add(a, v(u(c))+360)) = b(A)
	*I(p.Add(a, v(u(c))+356)) = G
	*I(p.Add(a, v(u(c))+352)) = F
	ba = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+348)) = ba
	Fn30113(m, c+348, A)
	a = m.M
	al = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+372)) = al
	*I(p.Add(a, v(u(c))+368)) = al + 24
	Fn30113(m, c+348, 1)
	a = m.M
m:
	bb = *I(p.Add(a, v(u(c))+368))
	bc = *I(p.Add(a, v(u(c))+364))
	if bb == bc {
		o = A
		goto a
	}
	bd = *I(p.Add(a, v(u(c))+372))
	be = Fn29994(m, 0-ac, bd, e, f, r)
	a = m.M
	if be != 0 {
		o = A
		goto a
	}
	C = 0
	*B(p.Add(a, v(u(c))+312)) = b(C)
	bf = 1
	*B(p.Add(a, v(u(c))+308)) = b(bf)
	*I(p.Add(a, v(u(c))+304)) = G
	*I(p.Add(a, v(u(c))+300)) = F
	bg = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+296)) = bg
	bh = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+292)) = bh
	bi = *I(p.Add(a, v(u(c))+372))
	*I(p.Add(a, v(u(c))+288)) = bi
	bj = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+284)) = bj
	*I(p.Add(a, v(u(c))+280)) = l1
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = ca
	am = z + 8
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = cb
	bk = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+276)) = bk
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+272)) = bl
	*I(p.Add(a, v(u(c))+268)) = C
	*I(p.Add(a, v(u(c))+264)) = C
	*I(p.Add(a, v(u(c))+260)) = C
	an = c + 384
	l = c + 268
	R = c + 264
	ao = c + 260
	ap = c + 276
	aq = c + 272
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bn = *I(p.Add(a, v(u(l2))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bm + bn*t
	bo = *I(p.Add(a, u(an)))
	bp = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = bo + bp*t + t
	S = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = S + t
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = S
	ar = S
n:
	as = *I(p.Add(a, u(l)))
	bq = *I(p.Add(a, u(ao)))
	if as == bq {
		at = ar
		goto o
	}
	br = Fn29994(m, ab, as, l2+t, e, r)
	a = m.M
	if br != 0 {
		goto p
	}
	bs = *I(p.Add(a, u(R)))
	at = bs
o:
	*I(p.Add(a, u(l))) = at
	av = 1
	*B(p.Add(a, v(u(c))+256)) = b(av)
	*I(p.Add(a, v(u(c))+252)) = L
	*I(p.Add(a, v(u(c))+248)) = K
	bv = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+244)) = bv
	Fn30113(m, c+244, av)
	a = m.M
	aw = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+268)) = aw
	*I(p.Add(a, v(u(c))+264)) = aw + 24
	Fn30113(m, c+244, 1)
	a = m.M
q:
	bw = *I(p.Add(a, v(u(c))+264))
	bx = *I(p.Add(a, v(u(c))+260))
	if bw == bx {
		goto e
	}
	by = *I(p.Add(a, v(u(c))+268))
	bz = Fn29994(m, 0-ab, by, f, e, r)
	a = m.M
	if bz != 0 {
		goto e
	}
	w = 0
	*B(p.Add(a, v(u(c))+208)) = b(w)
	*B(p.Add(a, v(u(c))+204)) = b(w)
	*I(p.Add(a, v(u(c))+200)) = L
	*I(p.Add(a, v(u(c))+196)) = K
	bA = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+192)) = bA
	bB = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+188)) = bB
	bC = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+184)) = bC
	bD = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+180)) = bD
	*I(p.Add(a, v(u(c))+176)) = l2
	cc = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = cc
	cd = *J(p.Add(a, u(am)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = cd
	x = c + 16
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 2))) = h(w)
	*I(p.Add(a, v(u(x))+24)) = -1
	*B(p.Add(a, v(u(x))+20)) = b(w)
	*I(p.Add(a, v(u(x))+16)) = w
	bE = Fn29995(m, c+48)
	a = m.M
	ax = -1
	*I(p.Add(a, v(u(c))+68)) = ax
	*I(p.Add(a, v(u(c))+52)) = aS
	*I(p.Add(a, v(u(c))+132)) = ax
	*I(p.Add(a, v(u(c))+116)) = aR
	bF = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+64)) = bF
	ce = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+56)) = ce
	bG = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+128)) = bG
	cf = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+120)) = cf
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bI = *I(p.Add(a, u(q)))
	bJ = Fn39649(m, c+280, c+176, x, z, r, q)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto r
	}
	bL = *I(p.Add(a, v(u(q))+4))
	*I(p.Add(a, v(u(c))+12)) = bL
	bM = *I(p.Add(a, u(q)))
	*I(p.Add(a, v(u(c))+8)) = bM + (bH - bI)
	ay = c + 8
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	n = bN
s:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	if n == bO {
		goto t
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4)))
	if az == 2 {
		goto u
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(n+96)), 0, 4)))
	if aA != 2 {
		goto v
	}
u:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if 246 < u((bP+-58)&255) {
		goto b
	}
	bQ = 49
	*B(p.Add(a, u(aB))) = b(bQ)
b:
	n = n + 160
	goto s
a:
	m.G0 = c + 400
	return o
f:
	aO = U
	goto g
l:
	Q = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = Q + 24
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ak = 1
	*I(p.Add(a, u(af))) = a8 + ak
	*I(p.Add(a, u(O))) = Q
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = a9 + ak
	ah = Q
	goto j
w:
	o = 0
	goto a
p:
	T = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = T + 24
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	au = 1
	*I(p.Add(a, u(ap))) = bt + au
	*I(p.Add(a, u(R))) = T
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	*I(p.Add(a, u(aq))) = bu + au
	ar = T
	goto n
e:
	b1 = *I(p.Add(a, v(u(c))+372))
	aF = 24
	*I(p.Add(a, v(u(c))+372)) = b1 + aF
	b2 = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+368)) = b2 + aF
	b3 = *I(p.Add(a, v(u(c))+380))
	aG = 1
	*I(p.Add(a, v(u(c))+380)) = b3 + aG
	Fn30113(m, c+348, aG)
	a = m.M
	b4 = *I(p.Add(a, v(u(c))+376))
	*I(p.Add(a, v(u(c))+376)) = b4 + 1
	goto m
r:
	return 0
x:
	if bW != 0 {
		goto w
	}
	bX = *I(p.Add(a, v(u(c))+268))
	aD = 24
	*I(p.Add(a, v(u(c))+268)) = bX + aD
	bY = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+264)) = bY + aD
	bZ = *I(p.Add(a, v(u(c))+276))
	aE = 1
	*I(p.Add(a, v(u(c))+276)) = bZ + aE
	Fn30113(m, c+244, aE)
	a = m.M
	b0 = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = b0 + 1
	goto q
t:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV)), 9, 1))))
	goto x
v:
	switch az + -1 {
	case 0, 2:
		goto y
	default:
	}
	switch aA + -1 {
	case 0, 2:
	default:
		goto b
	}
y:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(n+88)), 0, 4)))
	if bR != 0 {
		goto b
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(n+152)), 0, 4)))
	if bS != 0 {
		goto b
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	if 245 < u((bT+-58)&255) {
		goto b
	}
	bU = 48
	*B(p.Add(a, u(aC))) = b(bU)
	goto b
}
func Fn44130(m *base.Module, l0 int32, l1 int32) int32 {
	var ai u
	a := m.M
	var aj, c, ak, al, am, an, ao, ap, aq, ar, z, as, at, au, d, av i
	var A, aw, ax, e, C, D, ay, f, E, F, az, r, t, G, aA, aB i
	var aC, aD, aE, aF, H, aG, aH, aI, aJ, K, aK, g, L, N, aL, h i
	var O, P, aM, l, Q, R, aN, S, aO, aP, n, T, V, aQ, aR, aS i
	var aT, aU, aV, aW, aX, W, aY, aZ, o, X, Y, a0, Z, a1, a2, q i
	var aa, ab, a3, ac, a4, a5, a6, a7, ad, a8, a9, ba, bb, bc, ae, bd i
	var af, be, s, bf, bg, w, bh, bi, bj, x, y, bk, bl, bm i
	var bn, ag, bo, ah, bp, bq, br, bs, bt, bu j
	_, _, _, _, _, _, _, _, _, _ = al, aq, at, ax, aR, aZ, a8, bi, bl, bm
	aj = m.G0
	c = aj - 2096
	m.G0 = c
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	al = Fn25475(m, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(l0))+64))
	Fn26107(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, v(u(l0))+64))
	aq = Fn44832(m, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	z = 0
	as = *I(p.Add(a, v(u(l0))+64))
	at = Fn16042(m, 17823484, as, 3, 1089473, z)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = l1 + 1140
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if av&15 != 0 {
		goto d
	}
	A = 0
	aw = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(A), base.Ui32(i(10))))
	if aw == A {
		goto e
	}
d:
	ax = Fn9547(m, d, 0)
	a = m.M
e:
	e = z
f:
	C = c + 1584 + e
	if e == 511 {
		goto g
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+e+i(k[13]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(D)
	if D != 0 {
		e = e + 1
		goto f
	}
h:
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6880, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1064, 8))) = bn
	f = 0
i:
	E = c + 1072 + f
	if f == 511 {
		goto j
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+f+i(k[14]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(F)
	if F != 0 {
		f = f + 1
		goto i
	}
k:
	ag = *J(p.Add(a, v(u(l1))+v(k[15])))
	*J(p.Add(a, v(u(l1))+v(k[16]))) = ag
	bo = *J(p.Add(a, v(u(l1))+v(k[17])))
	*J(p.Add(a, v(u(l1))+v(k[17]))) = ag
	*J(p.Add(a, v(u(c))+1056)) = bo
	r = 0
l:
	t = l1 + r
	if r == 511 {
		goto m
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[18]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[14]))), 0, 1))) = b(G)
	if G != 0 {
		r = r + 1
		goto l
	}
n:
	aB = *I(p.Add(a, v(u(l0))+40))
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 32, 8)))
	if ah == 0 {
		goto o
	}
	aC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6936, 1))) = b(aC)
	*J(p.Add(a, v(u(l1))+v(k[19]))) = ah
o:
	aD = *I(p.Add(a, v(u(l0))+64))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 5844, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 204, 4)))
	if aF != 0 {
		goto c
	}
	H = *I(p.Add(a, v(u(l1))+1508))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 108, 4)))
	aI = m.T0[aH].(func(*base.Module, i) i)(m, H)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto c
	}
	K = Fn45643(m, l1, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if K != 0 {
		s = K
		goto b
	}
c:
	g = 0
p:
	L = c + 544 + g
	if g == 511 {
		goto q
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+g+i(k[13]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(N)
	if N != 0 {
		g = g + 1
		goto p
	}
r:
	bp = *J(p.Add(a, v(u(l1))+v(k[19])))
	*J(p.Add(a, v(u(c))+24)) = bp
	h = 0
s:
	O = c + 32 + h
	if h == 511 {
		goto t
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+h+i(k[14]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(P)
	if P != 0 {
		h = h + 1
		goto s
	}
u:
	bq = *J(p.Add(a, v(u(l1))+v(k[17])))
	*J(p.Add(a, v(u(c))+16)) = bq
	l = 0
v:
	Q = l1 + l
	if l == 511 {
		goto w
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+1584+l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Q+i(k[13]))), 0, 1))) = b(R)
	if R != 0 {
		l = l + 1
		goto v
	}
x:
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6936, 1))) = b(S)
	br = *J(p.Add(a, v(u(c))+1064))
	*J(p.Add(a, v(u(l1))+v(k[19]))) = br
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 7072, 4)))
	if aO != 1 {
		goto y
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 14228, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 4))) = -2
y:
	n = S
z:
	T = l1 + n
	if n == 511 {
		goto A
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+1072+n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(T+i(k[14]))), 0, 1))) = b(V)
	if V != 0 {
		n = n + 1
		goto z
	}
B:
	bs = *J(p.Add(a, v(u(c))+1056))
	*J(p.Add(a, v(u(l1))+v(k[17]))) = bs
	aR = Fn9550(m, d)
	a = m.M
	aS = *I(p.Add(a, v(u(l0))+64))
	aT = *I(p.Add(a, u(l0)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 84, 4)))
	aV = m.T0[aU].(func(*base.Module, i, i) i)(m, l0, aS)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = i(*B(p.Add(a, u(d))))
	if aX&15 != 0 {
		goto C
	}
	W = 0
	aY = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(W), base.Ui32(i(10))))
	if aY == W {
		goto D
	}
C:
	aZ = Fn9547(m, d, 0)
	a = m.M
D:
	if aV != 0 {
		goto E
	}
	o = 0
F:
	X = l1 + o
	if o == 511 {
		goto G
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+544+o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(X+i(k[13]))), 0, 1))) = b(Y)
	if Y != 0 {
		o = o + 1
		goto F
	}
H:
	Z = 0
	*B(p.Add(a, v(u(l1))+v(k[20]))) = b(Z)
	bt = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(l1))+v(k[19]))) = bt
	a1 = *I(p.Add(a, v(u(l1))+v(k[21])))
	if a1 != 1 {
		goto I
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 14228, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a2)), 8, 4))) = -2
I:
	q = Z
J:
	aa = l1 + q
	if q == 511 {
		goto K
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+32+q)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aa+i(k[14]))), 0, 1))) = b(ab)
	if ab != 0 {
		q = q + 1
		goto J
	}
L:
	bu = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(l1))+v(k[17]))) = bu
	ac = *I(p.Add(a, v(u(l1))+1508))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 108, 4)))
	a6 = m.T0[a5].(func(*base.Module, i) i)(m, ac)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		s = 0
		goto b
	}
	ad = 0
	a8 = Fn45643(m, l1, ad)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	s = ad
b:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6937, 1))))
	if bf != 1 {
		goto M
	}
	bg = 0
	*B(p.Add(a, v(u(l1))+v(k[22]))) = b(bg)
M:
	w = l1 + 1252
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if bh != 0 {
		goto N
	}
	bi = Fn9521(m, w, -1)
	a = m.M
O:
	bm = Fn9550(m, d)
	a = m.M
	m.G0 = c + 2096
	return s
a:
	return 0
g:
	ay = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(ay)
	goto h
j:
	az = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(az)
	goto k
m:
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[14]))), 0, 1))) = b(aA)
	goto n
q:
	aL = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(aL)
	goto r
t:
	aM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(aM)
	goto u
w:
	aN = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Q+i(k[13]))), 0, 1))) = b(aN)
	goto x
A:
	aQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(T+i(k[14]))), 0, 1))) = b(aQ)
	goto B
E:
	ba = *I(p.Add(a, u(l1)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	bc = *I(p.Add(a, v(u(l0))+64))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 8964, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 600, 4)))
	*I(p.Add(a, u(c))) = ae + 76
	af = 1
	m.T0[bb].(func(*base.Module, i, i, i, i, i))(m, l1, af, bd, 1491644, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	s = af
	goto b
G:
	a0 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(X+i(k[13]))), 0, 1))) = b(a0)
	goto H
K:
	a3 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aa+i(k[14]))), 0, 1))) = b(a3)
	goto L
N:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	if bj == 0 {
		goto P
	}
	x = l1 + 1260
Q:
	ai++
	if ai&16383 == 0 {
		base.SpinRelax()
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bk = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4))), base.Ui32(y), base.Ui32(y+1)))
	if y != bk {
		goto Q
	}
	bl = Fn9368(m, x, 2147483647)
	a = m.M
P:
	goto O
}
func Fn45637(m *base.Module, l0 int32) int32 {
	a := m.M
	var ao, b, o, ap, X, aq, ar, Y, as, at, au, av, c, aw, ax, q i
	var Z, ay, r, aa, e, ab, s, az, aA, aB, ac, g, aC, t, w, aD i
	var aE, x, ad, l, ae, y, af, z, aF, A, C, aG, D, E, aH, aI i
	var aJ, aK, aL, aM, aN, aO, aP, d, aQ, aR, F, ag, aS, G, ah, f i
	var ai, H, aT, aU, aV, aj, h, aW, K, L, aX, aY, N, ak, n, al i
	var O, am, P, aZ, Q, R, a0, S, T, a1, a2, a3, a4, a5, a6, a7 i
	var a8, a9, ba, W, an, bb i
	var bc, bd, be, bf, bg, bh j
	_, _, _, _, _, _, _, _, _, _ = ar, aH, aK, aO, a1, a4, a7, a9, bb, bf
	ao = m.G0
	b = ao - 736
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 572, 4))) = 0
	*J(p.Add(a, v(u(b))+564)) = 0
	base.MemoryFill(m, b+24, i(0), i(537))
	*I(p.Add(a, v(u(b))+20)) = 503
	*I(p.Add(a, v(u(b))+16)) = 513104
	o = l0 + 6992
	*I(p.Add(a, v(u(b))+12)) = o
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[23]))), 0, 1))))
	if ap&15 != 0 {
		goto l
	}
	X = 0
	aq = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(4), 4))), base.Ui32(X), base.Ui32(i(10))))
	if aq == X {
		goto m
	}
l:
	ar = Fn9547(m, o, 0)
	a = m.M
m:
	bc = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(6952), 8))), v(bc))
	Y = l0 + 1856
	as = Fn43631(m, Y, b+24, 0, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto n
	}
o:
	au = Fn52202(m, b+24, b+592, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto p
	}
	c = Fn9626(m, b+576)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = 0
	Z = Fn64572(m, ax, 65536, q, q)
	a = m.M
	if Z == q {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = 1
q:
	ay = *I(p.Add(a, u(c)))
	r = 0
	aa = Fn64572(m, ay, 2, r, r)
	a = m.M
	if aa == r {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = 10599
r:
	e = 31
s:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[24]))), 0, 1))))
	if ab == 47 {
		goto e
	}
	if ab == 92 {
		goto e
	}
	e = e + -1
	goto s
b:
	an = *I(p.Add(a, v(u(b))+12))
	if an == 0 {
		goto t
	}
	bb = Fn9550(m, an)
	a = m.M
t:
	m.G0 = b + 736
	return W
u:
	a9 = Fn9629(m, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto f
	}
	W = 1
	goto b
a:
	a6 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a7 = Fn12971(m, b+12)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto f
	}
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
f:
	return 0
n:
	d = Fn9626(m, b+592)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	F = 0
	ag = Fn64572(m, aR, 65536, F, F)
	a = m.M
	if ag == F {
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8))) = 1
v:
	aS = *I(p.Add(a, u(d)))
	G = 0
	ah = Fn64572(m, aS, 2, G, G)
	a = m.M
	if ah == G {
		goto w
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = 10600
w:
	f = 31
x:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[24]))), 0, 1))))
	if ai == 47 {
		goto g
	}
	if ai == 92 {
		goto g
	}
	f = f + -1
	goto x
y:
	aO = Fn9629(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	W = 1
	goto b
z:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2928, 8))) = 0
	W = 0
	goto b
p:
	be = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 640, 8)))
	bf = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, l0, i(6952), 8))), base.Ui64(be)))
	aM = Fn43632(m, Y, b+24, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto o
	}
	goto z
e:
	s = 0
	if (e+-3)&-5 != 17 {
		g = s
		goto c
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[25]))), 0, 1))))
	if az != 112 {
		g = s
		goto c
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[26]))), 0, 1))))
	if aA != 108 {
		g = s
		goto c
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[27]))), 0, 1))))
	if aB == 95 {
		goto A
	}
	ac = 0
B:
	g = ac
c:
	if g == 0 {
		goto h
	}
	aC = *I(p.Add(a, u(c)))
	t = 0
	w = Fn64572(m, aC, 512, t, t)
	a = m.M
	if w == t {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = g
	aD = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = aD
h:
	aE = *I(p.Add(a, u(c)))
	x = 0
	ad = Fn64572(m, aE, 128, x, x)
	a = m.M
	if ad == x {
		goto C
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = 489
C:
	l = 27
D:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[27]))), 0, 1))))
	if ae == 47 {
		goto i
	}
	if ae == 92 {
		goto i
	}
	y = -1
	af = l + y
	if af != y {
		l = af
		goto D
	}
	z = y
E:
	aF = *I(p.Add(a, u(c)))
	A = 0
	C = Fn64572(m, aF, 64, A, A)
	a = m.M
	if C == A {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 26 - z
	*I(p.Add(a, u(C))) = z + 513105
F:
	aG = *I(p.Add(a, u(c)))
	D = 0
	E = Fn64572(m, aG, 256, D, D)
	a = m.M
	if E == D {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = 13
	*I(p.Add(a, u(E))) = 342297
G:
	*I(p.Add(a, u(b))) = b + 24
	aH = Fn9627(m, c, 10599, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto H
	}
	goto y
A:
	ac = 305676
	goto B
H:
	aJ = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aK = Fn9629(m, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto a
i:
	z = l
	goto E
g:
	H = 0
	if (f+-3)&-5 != 17 {
		h = H
		goto d
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[25]))), 0, 1))))
	if aT != 112 {
		h = H
		goto d
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[26]))), 0, 1))))
	if aU != 108 {
		h = H
		goto d
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[27]))), 0, 1))))
	if aV == 95 {
		goto I
	}
	aj = 0
J:
	h = aj
d:
	if h == 0 {
		goto j
	}
	aW = *I(p.Add(a, u(d)))
	K = 0
	L = Fn64572(m, aW, 512, K, K)
	a = m.M
	if L == K {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = h
	aX = Fn9478(m, h)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = aX
j:
	aY = *I(p.Add(a, u(d)))
	N = 0
	ak = Fn64572(m, aY, 128, N, N)
	a = m.M
	if ak == N {
		goto K
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = 506
K:
	n = 27
L:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[27]))), 0, 1))))
	if al == 47 {
		goto k
	}
	if al == 92 {
		goto k
	}
	O = -1
	am = n + O
	if am != O {
		n = am
		goto L
	}
	P = O
M:
	aZ = *I(p.Add(a, u(d)))
	Q = 0
	R = Fn64572(m, aZ, 64, Q, Q)
	a = m.M
	if R == Q {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = 26 - P
	*I(p.Add(a, u(R))) = P + 513105
N:
	a0 = *I(p.Add(a, u(d)))
	S = 0
	T = Fn64572(m, a0, 256, S, S)
	a = m.M
	if T == S {
		goto O
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = 21
	*I(p.Add(a, u(T))) = 439837
O:
	a1 = Fn9627(m, d, 10600, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto P
	}
	goto u
I:
	aj = 305676
	goto J
P:
	a3 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a4 = Fn9629(m, d)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto a
k:
	P = n
	goto M
}
func Fn45934(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var c, aU, b, q, aV, aW, aX, aY, ah, aZ, a0, ai, aj, C, ak, al i
	var t, am, an, ao, r, D, ap, w, aq, a1, ar, as, at, au, E, l i
	var F, s, av, aw, ax, ay, x, y, az, aA, a2, aB, aC, a3, aD, aE i
	var aF, d, a4, a5, G, aG, a6, H, aH, g, aI, K, a7, a8, a9, aJ i
	var n, ba, L, N, bb, bc, O, aK, z, aL, P, aM, Q, bd, R, S i
	var be, T, U, bf, bg, bh, bi, bj, e, bk, bl, V, aN, bm, W, aO i
	var h, aP, X, bn, bo, bp, aQ, o, bq, Y, Z, br, bs, aa, aR, A i
	var aS, ab, aT, ac, bt, ad, ae, bu, af, ag, bv, bw, bx, by, bz, bA i
	var bB, bC, bD, f i
	var bE, bF, bG, bH, bI j
	_, _, _, _, _, _ = bf, bi, bv, by, bA, bC
	c = 0
	aU = m.G0
	b = aU - 48
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12912, 4)))
	if aV == c {
		goto f
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12960, 4)))
	if aW != 0 {
		goto f
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12972, 4)))
	if aX == 1 {
		f = c
		goto a
	}
f:
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 14200, 1))))
	if aY&1 != 0 {
		f = c
		goto a
	}
	ah = *I(p.Add(a, v(u(q))+1492))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 1442, 1))))
	if aZ&16 != 0 {
		f = c
		goto a
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 6544, 4)))
	if a0 != 0 {
		f = c
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if ai != -2 {
		aF = ai
		goto n
	}
	if l1 == 0 {
		f = c
		goto a
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if aj == 0 {
		f = c
		goto a
	}
	C = l1
	ak = aj
	al = 0
o:
	if ak&255 == 47 {
		goto p
	}
	t = al
q:
	am = C + 1
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	if an != 0 {
		C = am
		ak = an
		al = t
		goto o
	}
	if t != 0 {
		goto r
	}
	ao = 0
s:
	r = l1 + ao
	D = l0 + 12
	ap = Fn9486(m, r, 47)
	a = m.M
	if ap != 0 {
		goto t
	}
	w = r
u:
	aq = Fn9486(m, w, 46)
	a = m.M
	if aq != 0 {
		ar = aq
		goto v
	}
	a1 = Fn9478(m, w)
	a = m.M
	ar = w + a1
v:
	as = ar + 1
	at = as - r
	if at != 0 {
		goto w
	}
	aB = 0
x:
	if aB != 0 {
		goto y
	}
	aC = Fn9460(m, as, b+32, 10)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 4)))
	aE = base.B2i32(u(aD) < u(aC)) - base.B2i32(u(aC) < u(aD))
	*I(p.Add(a, v(u(l0))+8)) = aE
	aF = aE
n:
	switch aF + 1 {
	case 0:
		f = c
		goto a
	case 1:
		goto z
	default:
	}
A:
	e = Fn9626(m, b+32)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	V = 0
	aN = Fn64572(m, bl, 65536, V, V)
	a = m.M
	if aN == V {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8))) = 3
B:
	bm = *I(p.Add(a, u(e)))
	W = 0
	aO = Fn64572(m, bm, 2, W, W)
	a = m.M
	if aO == W {
		goto C
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8))) = 10376
C:
	h = 49
D:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[28]))), 0, 1))))
	if aP == 47 {
		goto g
	}
	if aP == 92 {
		goto g
	}
	h = h + -1
	goto D
a:
	m.G0 = b + 48
	return f
h:
	f = 1
	goto a
E:
	bC = Fn9629(m, d)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	goto h
z:
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 8)))
	if v(l2) < v(bG) {
		f = c
		goto a
	}
	goto A
y:
	d = Fn9626(m, b+32)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	G = 0
	aG = Fn64572(m, a5, 65536, G, G)
	a = m.M
	if aG == G {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = 1
F:
	a6 = *I(p.Add(a, u(d)))
	H = 0
	aH = Fn64572(m, a6, 2, H, H)
	a = m.M
	if aH == H {
		goto G
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8))) = 10375
G:
	g = 49
H:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[28]))), 0, 1))))
	if aI == 47 {
		goto i
	}
	if aI == 92 {
		goto i
	}
	g = g + -1
	goto H
p:
	t = C
	goto q
r:
	ao = t - l1 + 1
	goto s
t:
	w = ap
	goto u
w:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if au != 0 {
		goto I
	}
	az = D
	aA = 0
J:
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	aB = aA - a2
	goto x
I:
	E = r + 1
	l = D
	F = at + -1
	s = au
K:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if s&255 != av {
		x = l
		y = s
		goto c
	}
	if av == 0 {
		x = l
		y = s
		goto c
	}
	if F == 0 {
		x = l
		y = s
		goto c
	}
	aw = 1
	ax = l + aw
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if ay != 0 {
		E = E + aw
		l = ax
		F = F + -1
		s = ay
		goto K
	}
	x = ax
	y = 0
c:
	az = x
	aA = y & 255
	goto J
b:
	return 0
i:
	K = 0
	if (g+-3)&-5 != 17 {
		n = K
		goto d
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[29]))), 0, 1))))
	if a7 != 112 {
		n = K
		goto d
	}
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[30]))), 0, 1))))
	if a8 != 108 {
		n = K
		goto d
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[31]))), 0, 1))))
	if a9 == 95 {
		goto L
	}
	aJ = 0
M:
	n = aJ
d:
	if n == 0 {
		goto j
	}
	ba = *I(p.Add(a, u(d)))
	L = 0
	N = Fn64572(m, ba, 512, L, L)
	a = m.M
	if N == L {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = n
	bb = Fn9478(m, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = bb
j:
	bc = *I(p.Add(a, u(d)))
	O = 0
	aK = Fn64572(m, bc, 128, O, O)
	a = m.M
	if aK == O {
		goto N
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8))) = 100
N:
	z = 45
O:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(k[31]))), 0, 1))))
	if aL == 47 {
		goto k
	}
	if aL == 92 {
		goto k
	}
	P = -1
	aM = z + P
	if aM != P {
		z = aM
		goto O
	}
	Q = P
P:
	bd = *I(p.Add(a, u(d)))
	R = 0
	S = Fn64572(m, bd, 64, R, R)
	a = m.M
	if S == R {
		goto Q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4))) = 44 - Q
	*I(p.Add(a, u(S))) = Q + 506420
Q:
	be = *I(p.Add(a, u(d)))
	T = 0
	U = Fn64572(m, be, 256, T, T)
	a = m.M
	if U == T {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4))) = 14
	*I(p.Add(a, u(U))) = 265319
R:
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = bE
	*I(p.Add(a, v(u(b))+16)) = D
	bf = Fn9627(m, d, 10375, b+16)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto S
	}
	goto E
L:
	aJ = 305676
	goto M
S:
	bh = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bi = Fn9629(m, d)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bF)
		m.ExcPending = 1
	}
	goto b
k:
	Q = z
	goto P
g:
	X = 0
	if (h+-3)&-5 != 17 {
		o = X
		goto e
	}
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[29]))), 0, 1))))
	if bn != 112 {
		o = X
		goto e
	}
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[30]))), 0, 1))))
	if bo != 108 {
		o = X
		goto e
	}
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[31]))), 0, 1))))
	if bp == 95 {
		goto T
	}
	aQ = 0
U:
	o = aQ
e:
	if o == 0 {
		goto l
	}
	bq = *I(p.Add(a, u(e)))
	Y = 0
	Z = Fn64572(m, bq, 512, Y, Y)
	a = m.M
	if Z == Y {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = o
	br = Fn9478(m, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = br
l:
	bs = *I(p.Add(a, u(e)))
	aa = 0
	aR = Fn64572(m, bs, 128, aa, aa)
	a = m.M
	if aR == aa {
		goto V
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 8))) = 111
V:
	A = 45
W:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+i(k[31]))), 0, 1))))
	if aS == 47 {
		goto m
	}
	if aS == 92 {
		goto m
	}
	ab = -1
	aT = A + ab
	if aT != ab {
		A = aT
		goto W
	}
	ac = ab
X:
	bt = *I(p.Add(a, u(e)))
	ad = 0
	ae = Fn64572(m, bt, 64, ad, ad)
	a = m.M
	if ae == ad {
		goto Y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = 44 - ac
	*I(p.Add(a, u(ae))) = ac + 506420
Y:
	bu = *I(p.Add(a, u(e)))
	af = 0
	ag = Fn64572(m, bu, 256, af, af)
	a = m.M
	if ag == af {
		goto Z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4))) = 14
	*I(p.Add(a, u(ag))) = 265319
Z:
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = bH
	bv = Fn9627(m, e, 10376, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto aa
	}
	bA = Fn9629(m, e)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	goto h
T:
	aQ = 305676
	goto U
aa:
	bx = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	by = Fn9629(m, e)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto b
m:
	ac = A
	goto X
}
func Fn48176(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, b, x, c, A, B, C, e, D, f, E, y, F, G, H, K i
	var L, N, O, P, Q, R, T, g, U, h, V, W, X, Y, Z, aa i
	var ab, ac, ad, ae, af, ag, k, ah, l, ai, aj, ak, al, am, an, ao i
	var ap, aq, ar, as, at, n, au, o, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, q, aH, r, aI, aJ, aK, aL, aM, aN, aO, aP, aQ i
	var aR, aS, aT, s, aU, aV, aW, aX, aY, aZ, a0, t, a1, a2, a3, a4 i
	var a5, a6, a7, d, a8, a9, ba, bb, bc, bd, be, bf i
	var w, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs j
	_ = B
	z = m.G0
	b = z - 32
	m.G0 = b
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = w
	*I(p.Add(a, v(u(l0))+4)) = 11028624
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	*I(p.Add(a, v(u(l0))+20)) = l0 + 24
	*I(p.Add(a, v(u(l0))+32)) = l0 + 36
	x = l0 + 44
	base.MemoryFill(m, x, i(0), i(38))
	*I(p.Add(a, u(l0))) = 11037852
	c = l0 + 4
	Fn48177(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn12400(m, l0+8, 18388980)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = Fn11138(m, b+20, 928973)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = Fn11138(m, b+8, 403823)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	y = 0
	Fn48023(m, c, y, e, f, y)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < P {
		goto h
	}
	Q = *I(p.Add(a, u(f)))
	Fn9058(m, Q)
	a = m.M
h:
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < R {
		goto i
	}
	T = *I(p.Add(a, u(e)))
	Fn9058(m, T)
	a = m.M
i:
	g = Fn11138(m, b+20, 923346)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = Fn11138(m, b+8, 389309)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	Fn48023(m, c, 1, g, h, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto j
	}
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ad {
		goto k
	}
	ae = *I(p.Add(a, u(h)))
	Fn9058(m, ae)
	a = m.M
k:
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < af {
		goto l
	}
	ag = *I(p.Add(a, u(g)))
	Fn9058(m, ag)
	a = m.M
l:
	k = Fn11138(m, b+20, 996659)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	l = Fn11138(m, b+8, 481214)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	Fn48023(m, c, 2, k, l, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto m
	}
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aq {
		goto n
	}
	ar = *I(p.Add(a, u(l)))
	Fn9058(m, ar)
	a = m.M
n:
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < as {
		goto o
	}
	at = *I(p.Add(a, u(k)))
	Fn9058(m, at)
	a = m.M
o:
	n = Fn11138(m, b+20, 807820)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	o = Fn11138(m, b+8, 1450904)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto e
	}
	Fn48023(m, c, 3, n, o, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto p
	}
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aD {
		goto q
	}
	aE = *I(p.Add(a, u(o)))
	Fn9058(m, aE)
	a = m.M
q:
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aF {
		goto r
	}
	aG = *I(p.Add(a, u(n)))
	Fn9058(m, aG)
	a = m.M
r:
	q = Fn11138(m, b+20, 749268)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	r = Fn11138(m, b+8, 749264)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto f
	}
	Fn48023(m, c, 4, q, r, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto s
	}
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aQ {
		goto t
	}
	aR = *I(p.Add(a, u(r)))
	Fn9058(m, aR)
	a = m.M
t:
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aS {
		goto u
	}
	aT = *I(p.Add(a, u(q)))
	Fn9058(m, aT)
	a = m.M
u:
	s = Fn11138(m, b+20, 147807)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn25388(m, x, s)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto v
	}
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < aZ {
		goto w
	}
	a0 = *I(p.Add(a, u(s)))
	Fn9058(m, a0)
	a = m.M
w:
	t = Fn11138(m, b+20, 1431863)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn25388(m, l0+56, t)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto x
	}
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < be {
		goto y
	}
	bf = *I(p.Add(a, u(t)))
	Fn9058(m, bf)
	a = m.M
y:
	m.G0 = b + 32
	return l0
a:
	a6 = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11037900
	a7 = m.G0
	d = a7 - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11028624
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < a8 {
		goto z
	}
	a9 = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, a9)
	a = m.M
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l0 + 56
	Fn23093(m, d+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + 44
	Fn23093(m, d+12)
	a = m.M
	ba = *I(p.Add(a, v(u(c))+32))
	Fn46651(m, l0+32, ba)
	a = m.M
	bb = *I(p.Add(a, v(u(c))+20))
	Fn46652(m, l0+20, bb)
	a = m.M
	*I(p.Add(a, u(c))) = 11028864
	bc = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < bc {
		goto A
	}
	bd = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, bd)
	a = m.M
A:
	m.G0 = d + 16
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bs)
		m.ExcPending = 1
	}
	return 0
b:
	L = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < N {
		goto B
	}
	O = *I(p.Add(a, u(e)))
	Fn9058(m, O)
	a = m.M
B:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto a
g:
	G = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < H {
		goto C
	}
	K = *I(p.Add(a, u(f)))
	Fn9058(m, K)
	a = m.M
C:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto b
c:
	aa = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ab {
		goto D
	}
	ac = *I(p.Add(a, u(g)))
	Fn9058(m, ac)
	a = m.M
D:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	goto a
j:
	X = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < Y {
		goto E
	}
	Z = *I(p.Add(a, u(h)))
	Fn9058(m, Z)
	a = m.M
E:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto c
d:
	an = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ao {
		goto F
	}
	ap = *I(p.Add(a, u(k)))
	Fn9058(m, ap)
	a = m.M
F:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto a
m:
	ak = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < al {
		goto G
	}
	am = *I(p.Add(a, u(l)))
	Fn9058(m, am)
	a = m.M
G:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
	goto d
e:
	aA = i(m.ExcTag)
	bn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aB {
		goto H
	}
	aC = *I(p.Add(a, u(n)))
	Fn9058(m, aC)
	a = m.M
H:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(bn)
		m.ExcPending = 1
	}
	goto a
p:
	ax = i(m.ExcTag)
	bm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < ay {
		goto I
	}
	az = *I(p.Add(a, u(o)))
	Fn9058(m, az)
	a = m.M
I:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(bm)
		m.ExcPending = 1
	}
	goto e
f:
	aN = i(m.ExcTag)
	bp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aO {
		goto J
	}
	aP = *I(p.Add(a, u(q)))
	Fn9058(m, aP)
	a = m.M
J:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(bp)
		m.ExcPending = 1
	}
	goto a
s:
	aK = i(m.ExcTag)
	bo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aL {
		goto K
	}
	aM = *I(p.Add(a, u(r)))
	Fn9058(m, aM)
	a = m.M
K:
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(bo)
		m.ExcPending = 1
	}
	goto f
v:
	aW = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < aX {
		goto L
	}
	aY = *I(p.Add(a, u(s)))
	Fn9058(m, aY)
	a = m.M
L:
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
	goto a
x:
	a3 = i(m.ExcTag)
	br = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < a4 {
		goto M
	}
	a5 = *I(p.Add(a, u(t)))
	Fn9058(m, a5)
	a = m.M
M:
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(br)
		m.ExcPending = 1
	}
	goto a
}
func Fn51635(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, c, d, W, X, q, Y, D, Z, E, aa, ab, ac, ad, ae, af i
	var r, ag, F, ah, G, ai, aj, ak, al, am, an, H, ao, ap, aq, ar i
	var K, as, at, au, av, aw, g, y, ax, ay, az, aA, aB, aC, aD, aE i
	var s, L, aF, aG, aH, aI, aJ, aK, aL, aM, aN, h, z, aO, aP, aQ i
	var aR, aS, aT, aU, aV, t, N, aW, aX, aY, aZ, a0, a1, k, A, a2 i
	var a3, a4, a5, a6, a7, a8, a9, w, O, ba, bb, bc, bd, be, bf, l i
	var C, bg, bh, bi, bj, bk, bl, bm, bn, x, n, bo, bp, bq, br, bs i
	var bt, bu, bv, bw, bx, P, by, Q, bz, bA, o, bB, bC, bD, bE, bF i
	var bG, bH, bI, bJ, bK, R, bL, bM, bN, bO, bP, T, bQ, bR, bS, bT i
	var bU, bV, bW, bX, bY, f, bZ, b0, e, b1, b2, b3, b4, b5, b6 i
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci j
	_, _, _, _, _, _ = Y, ag, ai, bX, b3, b5
	V = m.G0
	c = V - 176
	m.G0 = c
	d = Fn23158(m, c+24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 1))))
	Y = base.B2i32(q < 0)
	if q < 0 {
		goto j
	}
	D = l0 + 88
k:
	Z = *I(p.Add(a, v(u(l0))+92))
	if q < 0 {
		goto l
	}
	E = q
m:
	aa = Fn9639(m, d+8, D, E)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 64
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(ac)
	ad = Fn9639(m, aa, c+12, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 111, 1))))
	ag = base.B2i32(r < 0)
	if r < 0 {
		goto n
	}
	F = l0 + 100
o:
	ah = *I(p.Add(a, v(u(l0))+104))
	if r < 0 {
		goto p
	}
	G = r
q:
	ai = Fn9639(m, ad, F, G)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+-160)), 0, 4)))
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(l0+al)), 8, 8)))
	am = Fn47984(m, l1, 0, b7)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	H = 1
	if am != 0 {
		e = H
		goto b
	}
	ao = *I(p.Add(a, u(l0)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+-160)), 0, 4)))
	aq = Fn47988(m, l1, 2, l0+ap+16, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		e = H
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 60, 4)))
	b8 = m.T0[at].(func(*base.Module, i) j)(m, K)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 48, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 16, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if y == 0 {
		goto r
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 106, 1))))
	az = ax & (ay ^ -1)
	*B(p.Add(a, u(y))) = b(az)
	aA = *I(p.Add(a, u(l1)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 48, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 16, 4)))
	s = aC
f:
	L = 1
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 32, 4)))
	aH = m.T0[aG].(func(*base.Module, i, j, i) i)(m, s, b8, L)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		e = L
		goto b
	}
	aJ = *I(p.Add(a, u(l0)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 36, 4)))
	b9 = m.T0[aK].(func(*base.Module, i) j)(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, u(l1)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 48, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if z == 0 {
		goto s
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 106, 1))))
	aQ = aO & (aP ^ -1)
	*B(p.Add(a, u(z))) = b(aQ)
	aR = *I(p.Add(a, u(l1)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 48, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	t = aT
g:
	N = 1
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 32, 4)))
	aY = m.T0[aX].(func(*base.Module, i, j, i) i)(m, t, b9, N)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		e = N
		goto b
	}
	ca = j(*U(p.Add(a, v(u(l0))+4)))
	a0 = *I(p.Add(a, u(l1)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 48, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 12, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if A == 0 {
		goto t
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 106, 1))))
	a4 = a2 & (a3 ^ -1)
	*B(p.Add(a, u(A))) = b(a4)
	a5 = *I(p.Add(a, u(l1)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 48, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 12, 4)))
	w = a7
h:
	O = 1
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 32, 4)))
	bc = m.T0[bb].(func(*base.Module, i, j, i) i)(m, w, ca, O)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		e = O
		goto b
	}
	cb = j(*U(p.Add(a, v(u(l0))+8)))
	be = *I(p.Add(a, u(l1)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 48, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 20, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if C == 0 {
		goto u
	}
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 106, 1))))
	bi = bg & (bh ^ -1)
	*B(p.Add(a, u(C))) = b(bi)
	bj = *I(p.Add(a, u(l1)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 48, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 20, 4)))
	x = bl
i:
	n = 1
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 32, 4)))
	bq = m.T0[bp].(func(*base.Module, i, j, i) i)(m, x, cb, n)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		e = n
		goto b
	}
	cc = j(*U(p.Add(a, v(u(l0))+16)))
	bs = Fn47985(m, l1, 6, cc, 0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		e = n
		goto b
	}
	bu = Fn47988(m, l1, 7, l0+76, 0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		e = n
		goto b
	}
	bw = Fn47988(m, l1, 8, l0+64, 0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != 0 {
		e = n
		goto b
	}
	P = 12
	Fn23159(m, c+P, d+P, c+175)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Q = 12
	bz = Fn47988(m, l1, Q, c+Q, 0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto c
	}
	o = 1
	if bz != 0 {
		f = o
		goto d
	}
	cd = *J(p.Add(a, v(u(l0))+24))
	bB = Fn47985(m, l1, 11, cd, 0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto c
	}
	if bB != 0 {
		f = o
		goto d
	}
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	bD = Fn47985(m, l1, 13, ce, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto c
	}
	if bD != 0 {
		f = o
		goto d
	}
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	bF = Fn47985(m, l1, 14, cf, 0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
	if bF != 0 {
		f = o
		goto d
	}
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	bH = Fn47985(m, l1, 15, cg, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto c
	}
	if bH != 0 {
		f = o
		goto d
	}
	bJ = *I(p.Add(a, u(l1)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 48, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 36, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 144, 4)))
	m.T0[bM].(func(*base.Module, i, i))(m, R, l0+32)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto c
	}
	bO = *I(p.Add(a, u(l1)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 48, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 40, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 144, 4)))
	m.T0[bR].(func(*base.Module, i, i))(m, T, l0+48)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto c
	}
	f = 0
d:
	bZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < bZ {
		e = f
		goto b
	}
	b0 = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, b0)
	a = m.M
	e = f
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4))) = 10274716
	*I(p.Add(a, u(d))) = 10274676
	*I(p.Add(a, v(u(d))+12)) = 10275044
	*I(p.Add(a, v(u(d))+8)) = 10274696
	b1 = i(*S(p.Add(a, v(u(d))+55)))
	if -1 < b1 {
		goto v
	}
	b2 = *I(p.Add(a, v(u(d))+44))
	Fn9058(m, b2)
	a = m.M
v:
	*I(p.Add(a, v(u(d))+12)) = 9686480
	b3 = Fn8423(m, d+16)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto e
	}
	b5 = Fn8075(m, d+64)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto e
	}
	m.G0 = c + 176
	return e
a:
	bW = i(m.ExcTag)
	ci = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bX = Fn23160(m, d)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto e
	}
	{
		m.ExcTag = u(bW)
		m.ExcVals[0] = v(ci)
		m.ExcPending = 1
	}
e:
	return 0
j:
	D = X
	goto k
l:
	E = Z
	goto m
n:
	F = af
	goto o
p:
	G = ah
	goto q
r:
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if aD != 1 {
		s = g
		goto f
	}
	aE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 17, 1))) = b(aE)
	s = g
	goto f
s:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if aU != 1 {
		t = h
		goto g
	}
	aV = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 17, 1))) = b(aV)
	t = h
	goto g
t:
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 1))))
	if a8 != 1 {
		w = k
		goto h
	}
	a9 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 17, 1))) = b(a9)
	w = k
	goto h
u:
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 1))))
	if bm != 1 {
		x = l
		goto i
	}
	bn = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 17, 1))) = b(bn)
	x = l
	goto i
c:
	bT = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bU = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < bU {
		goto w
	}
	bV = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, bV)
	a = m.M
w:
	{
		m.ExcTag = u(bT)
		m.ExcVals[0] = v(ch)
		m.ExcPending = 1
	}
	goto a
}
func Fn52476(m *base.Module, l0 int32) int32 {
	a := m.M
	var bH, n, bI, bJ, aT, bK, bL, bM, G, bN, bO, aU, V, aV, bP, aW i
	var H, aX, bQ, c, bR, bS, bT, aY, bU, aZ, a0, am, a1, a2, bV, an i
	var a3, J, W, ao, bW, a4, bX, a5, bY, ap, a6, s, bZ, d, z, b0 i
	var X, b1, aq, a7, a8, K, o, L, b2, ar, b3, a9, Y, b4, A, ba i
	var b5, C, bb, Z, b6, as, N, b7, at, b8, aa, b9, O, bc, ca, ab i
	var cb, au, cc, cd, ce, cf, bd, cg, ch, ci, cj, ck, cl, cm, cn, co i
	var cp, cq, cr, cs, ct, be, av, aw, cu, ax, bf, bg, cv, cw, cx, ay i
	var bh, bi, az, bj, P, bk, cy, aA, aB, bl, g, Q, R, bm, bn, cz i
	var T, aC, cA, ac, cB, bo, aD, cC, bp, aE, x, l, bq, e, y, cD i
	var br, D, aF, ad, cE, bs, bt, cF, aG, f, q, cG, aH, cH, cI, ae i
	var cJ, cK, aI, cL, bu, cM, bv, aJ, af, cN, bw, aK, t, cO, bx, E i
	var aL, ag, cP, cQ, by, aM, ah, cR, bz, bA, cS, aN, h, U, cT, r i
	var cU, cV, ai, cW, cX, cY, cZ, bB, aO, aj, c0, bC, aP, bD, c1, bE i
	var c2, c3, bF, aQ, w, c4, bG, F, aR, ak, c5, c6, c7, c8, al, c9 i
	var da, db, dc, dd, aS i
	var de, df j
	_, _, _ = cm, cq, db
	bH = m.G0
	n = bH - 16
	m.G0 = n
	bI = *I(p.Add(a, base.MemoryEA(m, 0, 18402744, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 28, 4)))
	aT = m.T0[bJ].(func(*base.Module, i, i, i) i)(m, 18402808, 514941, 209)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto c
	}
	bL = 0
	bM = *I(p.Add(a, base.MemoryEA(m, 0, 18402852, 4)))
	if bM == bL {
		al = 0
		goto f
	}
	G = Fn9646(m, n, l0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto g
	}
	bO = 0
	aU = *I(p.Add(a, k[32]))
	if aU == bO {
		goto h
	}
	V = aU
	aV = 18402848
D:
	bP = Fn15126(m, V+16, G)
	a = m.M
	aW = base.I32_extend8_s(bP)
	if aW < 0 {
		goto E
	}
	H = V
F:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(V+i(u(aW)>>29)&4)), 0, 4)))
	if aX != 0 {
		V = aX
		aV = H
		goto D
	}
	if H == 18402848 {
		goto h
	}
	bQ = Fn15126(m, G, H+16)
	a = m.M
	if -1 < base.I32_extend8_s(bQ) {
		c = H
		goto G
	}
h:
	c = 18402848
G:
	bR = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 11, 1))))
	if -1 < bR {
		goto H
	}
	bS = *I(p.Add(a, u(G)))
	bT = *I(p.Add(a, v(u(G))+8))
	Fn9018(m, bS, bT&2147483647)
	a = m.M
H:
	if c != 18402848 {
		goto I
	}
	al = 1
f:
	if aT != 0 {
		aS = al
		goto i
	}
	c9 = *I(p.Add(a, k[33]))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 44, 4)))
	db = m.T0[da].(func(*base.Module, i, i, i) i)(m, 18402808, 512737, 71)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto J
	}
	aS = al
i:
	m.G0 = n + 16
	return aS
K:
	*I(p.Add(a, u(aZ))) = 1
	*I(p.Add(a, u(aY))) = 52
	be = *I(p.Add(a, v(u(c))+4))
	if be != 0 {
		goto L
	}
	av = c
M:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	if av != cu {
		av = aw
		goto M
	}
	bg = aw
N:
	cv = *I(p.Add(a, k[34]))
	if cv != c {
		goto O
	}
	*I(p.Add(a, k[34])) = bg
O:
	cw = 0
	cx = *I(p.Add(a, k[35]))
	*I(p.Add(a, k[35])) = cx + -1
	ay = *I(p.Add(a, k[32]))
	bh = *I(p.Add(a, u(c)))
	if bh == cw {
		P = c
		goto P
	}
	bi = *I(p.Add(a, v(u(c))+4))
	if bi == 0 {
		aA = c
		aB = bh
		goto j
	}
	az = bi
Q:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	if bj != 0 {
		az = bj
		goto Q
	}
	P = az
P:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if bk != 0 {
		aA = P
		aB = bk
		goto j
	}
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	g = P
	Q = 0
	R = cy
	bm = 1
R:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if g != bn {
		goto S
	}
	*I(p.Add(a, u(R))) = Q
	if g != ay {
		goto T
	}
	T = Q
	aC = 0
k:
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	if g == c {
		aE = T
		goto U
	}
	ac = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(g))+8)) = ac
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if c != cB {
		goto V
	}
	*I(p.Add(a, u(ac))) = g
W:
	bo = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bo)), 8, 4))) = g
	*I(p.Add(a, u(g))) = bo
	aD = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(g))+4)) = aD
	if aD == 0 {
		goto X
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 8, 4))) = g
X:
	cC = i(*B(p.Add(a, v(u(c))+12)))
	*B(p.Add(a, v(u(g))+12)) = b(cC)
	if T == c {
		goto Y
	}
	bp = T
Z:
	aE = bp
U:
	if aE == 0 {
		goto d
	}
	if cA&1 == 0 {
		goto d
	}
	if bm == 0 {
		goto aa
	}
	x = aE
	l = aC
ab:
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	e = *I(p.Add(a, v(u(l))+8))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if l == y {
		goto ac
	}
	if bq&1 != 0 {
		aG = x
		f = l
		goto ad
	}
	cD = 1
	*B(p.Add(a, v(u(l))+12)) = b(cD)
	br = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(br)
	D = *I(p.Add(a, v(u(e))+4))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, v(u(e))+4)) = aF
	if aF == br {
		goto ae
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 8, 4))) = e
ae:
	ad = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4))) = ad
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if e != cE {
		goto af
	}
	*I(p.Add(a, u(ad))) = D
ag:
	*I(p.Add(a, u(D))) = e
	*I(p.Add(a, v(u(e))+8)) = D
	bs = *I(p.Add(a, u(l)))
	if x == bs {
		goto ah
	}
	bt = x
ai:
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 4, 4)))
	aG = bt
	f = cF
ad:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if q == 0 {
		goto aj
	}
	cG = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 1))))
	if cG != 1 {
		goto ak
	}
aj:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if aH == 0 {
		goto al
	}
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 12, 1))))
	if cH != 1 {
		bu = aH
		goto l
	}
al:
	cI = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(cI)
	ae = *I(p.Add(a, v(u(f))+8))
	if ae == aG {
		goto am
	}
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 1))))
	if cJ != 0 {
		bC = aG
		aP = ae
		goto m
	}
am:
	cK = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 1))) = b(cK)
b:
	c6 = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < c6 {
		goto an
	}
	c7 = *I(p.Add(a, v(u(c))+16))
	c8 = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, c7, c8&2147483647)
	a = m.M
an:
	Fn9018(m, c, 32)
	a = m.M
	al = 0
	goto f
e:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cp = i(m.ExcTag)
	df = j(m.ExcVals[0])
	m.ExcPending = 0
	if cp == 0 {
		goto ao
	}
	m.ExcPending = 1
	goto e
g:
	cj = i(m.ExcTag)
	de = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = n
	if aT != 0 {
		goto ap
	}
	ck = *I(p.Add(a, base.MemoryEA(m, 0, 18402744, 4)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 44, 4)))
	cm = m.T0[cl].(func(*base.Module, i, i, i) i)(m, 18402808, 512737, 71)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto aq
	}
ap:
	{
		m.ExcTag = u(cj)
		m.ExcVals[0] = v(de)
		m.ExcPending = 1
	}
	goto c
E:
	H = aV
	goto F
I:
	aY = m.G4
	*I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4))) = 52
	bU = m.G1
	aZ = bU + 500
	*I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
	a0 = 4
	am = n
	a1 = a0
	a2 = a0
ar:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	an = 1540483477
	a3 = bV * an
	J = (i(u(a3)>>24)^a3)*an ^ a2*an
	W = am + 4
	ao = a1 + -4
	if 3 < u(ao) {
		am = W
		a1 = ao
		a2 = J
		goto ar
	}
	switch ao {
	default:
		ap = J
	case 1:
		a5 = J
		goto o
	case 2:
		a4 = J
		goto p
	case 3:
		goto as
	}
at:
	a6 = (i(u(ap)>>13) ^ ap) * 1540483477
	s = i(u(a6)>>15) ^ a6
	bZ = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18402860, 4)))
	if d == bZ {
		goto a
	}
	z = base.I32_popcnt(d)
	if 1 < u(z) {
		goto au
	}
	X = (d + -1) & s
q:
	b1 = 0
	aq = *I(p.Add(a, k[36]))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(aq+X<<2)), 0, 4)))
	if a7 == b1 {
		goto a
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	if a8 == 0 {
		goto a
	}
	K = d + -1
	o = a8
av:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if L == s {
		goto aw
	}
	if 1 < u(z) {
		goto ax
	}
	ar = L & K
r:
	if ar == X {
		goto s
	}
a:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	cf = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if cf < 0 {
		goto ay
	}
	bd = c + 16
az:
	cg = *I(p.Add(a, k[37]))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 0, 4)))
	m.T0[ch].(func(*base.Module, i))(m, bd)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto g
	}
	goto K
o:
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	ap = (a5 ^ bY) * 1540483477
	goto at
p:
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 1, 1))))
	a5 = bX<<8 ^ a4
	goto o
as:
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 2, 1))))
	a4 = bW<<16 ^ J
	goto p
au:
	if u(s) < u(d) {
		X = s
		goto q
	}
	b0 = base.I32_rem_u_s(s, d)
	X = b0
	goto q
aA:
	Y = *I(p.Add(a, u(o)))
	if 1 < u(z) {
		goto aB
	}
	A = K & s
t:
	ba = aq + A<<2
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	C = b5
aC:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if bb != o {
		C = bb
		goto aC
	}
	if C == 18402864 {
		goto aD
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if 1 < u(z) {
		goto aE
	}
	as = Z & K
u:
	if as == A {
		aa = Y
		goto aF
	}
aD:
	if Y == 0 {
		goto aG
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	if 1 < u(z) {
		goto aH
	}
	at = N & K
v:
	if at == A {
		O = N
		bc = Y
		goto w
	}
aG:
	*I(p.Add(a, u(ba))) = 0
	b8 = *I(p.Add(a, u(o)))
	aa = b8
aF:
	if aa != 0 {
		goto aI
	}
	au = 0
x:
	*I(p.Add(a, u(C))) = au
	cc = 0
	*I(p.Add(a, u(o))) = cc
	cd = *I(p.Add(a, base.MemoryEA(m, 0, 18402868, 4)))
	*I(p.Add(a, k[38])) = cd + -1
	Fn9018(m, o, 12)
	a = m.M
	goto a
s:
	a9 = *I(p.Add(a, u(o)))
	if a9 != 0 {
		o = a9
		goto av
	}
	goto a
aw:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if b3 == 0 {
		goto aA
	}
	goto s
ax:
	if u(L) < u(d) {
		ar = L
		goto r
	}
	b2 = base.I32_rem_u_s(L, d)
	ar = b2
	goto r
aB:
	if u(s) < u(d) {
		A = s
		goto t
	}
	b4 = base.I32_rem_u_s(s, d)
	A = b4
	goto t
w:
	if 1 < u(z) {
		goto aJ
	}
	ab = O & K
y:
	if ab == A {
		au = bc
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aq+ab<<2)), 0, 4))) = C
	cb = *I(p.Add(a, u(o)))
	au = cb
	goto x
aE:
	if u(Z) < u(d) {
		as = Z
		goto u
	}
	b6 = base.I32_rem_u_s(Z, d)
	as = b6
	goto u
aH:
	if u(N) < u(d) {
		at = N
		goto v
	}
	b7 = base.I32_rem_u_s(N, d)
	at = b7
	goto v
aI:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	O = b9
	bc = aa
	goto w
aJ:
	if u(O) < u(d) {
		ab = O
		goto y
	}
	ca = base.I32_rem_u_s(O, d)
	ab = ca
	goto y
ay:
	bd = ce
	goto az
aq:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.G0 = n
	cq = Fn9042(m, i(df))
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto e
	}
	Fn9043(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto e
	}
	aS = 1
	goto i
n:
	return 0
L:
	ax = be
aK:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	if bf != 0 {
		ax = bf
		goto aK
	}
	bg = ax
	goto N
j:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 8, 4))) = bl
	g = aA
	Q = aB
	R = bl
	bm = 0
	goto R
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = Q
	T = ay
	aC = bn
	goto k
T:
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	T = ay
	aC = cz
	goto k
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = g
	goto W
Y:
	bp = g
	goto Z
z:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 8, 4)))
	c4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 12, 1))) = b(c4)
	bG = 1
	*B(p.Add(a, v(u(w))+12)) = b(bG)
	F = *I(p.Add(a, u(w)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	*I(p.Add(a, u(w))) = aR
	*B(p.Add(a, base.MemoryEA(m, v(u(bF)), 12, 1))) = b(bG)
	if aR == 0 {
		goto aL
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 4))) = w
aL:
	ak = *I(p.Add(a, v(u(w))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4))) = ak
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if w != c5 {
		goto aM
	}
	*I(p.Add(a, u(ak))) = F
aN:
	*I(p.Add(a, v(u(w))+8)) = F
	*I(p.Add(a, v(u(F))+4)) = w
	goto b
A:
	bF = U
	aQ = h
	goto z
d:
	goto b
aa:
	c3 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 1))) = b(c3)
	goto d
m:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 4)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 4)))
	if aP == c1 {
		goto aO
	}
	bE = 0
aP:
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(bD+bE)), 0, 4)))
	x = bC
	l = c2
	goto ab
ac:
	if bq&1 != 0 {
		aN = x
		h = l
		goto aQ
	}
	cQ = 1
	*B(p.Add(a, v(u(l))+12)) = b(cQ)
	by = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(by)
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	*I(p.Add(a, u(e))) = aM
	if aM == by {
		goto aR
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aM)), 8, 4))) = e
aR:
	ah = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4))) = ah
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if e != cR {
		goto aS
	}
	*I(p.Add(a, u(ah))) = y
aT:
	*I(p.Add(a, v(u(y))+4)) = e
	*I(p.Add(a, v(u(e))+8)) = y
	bz = *I(p.Add(a, v(u(l))+4))
	if x == bz {
		goto aU
	}
	bA = x
aV:
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	aN = bA
	h = cS
aQ:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if U == 0 {
		goto aW
	}
	cT = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 1))))
	if cT != 1 {
		goto A
	}
aW:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if r == 0 {
		goto aX
	}
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 1))))
	if cU != 1 {
		goto aY
	}
aX:
	cV = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))) = b(cV)
	ai = *I(p.Add(a, v(u(h))+8))
	cW = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))))
	if cW != 1 {
		goto aZ
	}
	if ai != aN {
		bC = aN
		aP = ai
		goto m
	}
aZ:
	cX = 1
	*B(p.Add(a, v(u(ai))+12)) = b(cX)
	goto b
af:
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4))) = D
	goto ag
ah:
	bt = l
	goto ai
B:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 4)))
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 1))) = b(cO)
	bx = 1
	*B(p.Add(a, v(u(t))+12)) = b(bx)
	E = *I(p.Add(a, v(u(t))+4))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, v(u(t))+4)) = aL
	*B(p.Add(a, base.MemoryEA(m, v(u(bw)), 12, 1))) = b(bx)
	if aL == 0 {
		goto a0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 4))) = t
a0:
	ag = *I(p.Add(a, v(u(t))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4))) = ag
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if t != cP {
		goto a1
	}
	*I(p.Add(a, u(ag))) = E
a2:
	*I(p.Add(a, v(u(t))+8)) = E
	*I(p.Add(a, u(E))) = t
	goto b
C:
	cM = 1
	*B(p.Add(a, v(u(q))+12)) = b(cM)
	bv = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(bv)
	aJ = *I(p.Add(a, v(u(q))+4))
	*I(p.Add(a, u(f))) = aJ
	if aJ == bv {
		goto a3
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 8, 4))) = f
a3:
	af = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(q))+8)) = af
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if f != cN {
		goto a4
	}
	*I(p.Add(a, u(af))) = q
a5:
	*I(p.Add(a, v(u(f))+8)) = q
	*I(p.Add(a, v(u(q))+4)) = f
	bw = f
	aK = q
	goto B
l:
	bw = bu
	aK = f
	goto B
ak:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if aI == 0 {
		goto C
	}
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 1))))
	if cL == 1 {
		goto C
	}
	bu = aI
	goto l
a4:
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4))) = q
	goto a5
a1:
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4))) = E
	goto a2
aS:
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4))) = y
	goto aT
aU:
	bA = l
	goto aV
aY:
	if U == 0 {
		goto a6
	}
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 1))))
	if cY != 1 {
		goto A
	}
a6:
	cZ = 1
	*B(p.Add(a, v(u(r))+12)) = b(cZ)
	bB = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))) = b(bB)
	aO = *I(p.Add(a, u(r)))
	*I(p.Add(a, v(u(h))+4)) = aO
	if aO == bB {
		goto a7
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aO)), 8, 4))) = h
a7:
	aj = *I(p.Add(a, v(u(h))+8))
	*I(p.Add(a, v(u(r))+8)) = aj
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	if h != c0 {
		goto a8
	}
	*I(p.Add(a, u(aj))) = r
a9:
	*I(p.Add(a, v(u(h))+8)) = r
	*I(p.Add(a, u(r))) = h
	bF = h
	aQ = r
	goto z
a8:
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4))) = r
	goto a9
aO:
	bE = 4
	goto aP
aM:
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4))) = F
	goto aN
J:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var as, b, c, at, D, E, n, F, au, G, K, av, aw, L, N, O i
	var ax, P, Q, ay, az, aA, aB, g, d, aC, aD, R, aE, T, o, U i
	var V, W, q, aF, r, aG, aH, aI, aJ, aK, aL, aM, s, aN, aO, aP i
	var X, aQ, Y, aR, Z, t, aa, ab, ac, aS, aT, aU, aV, aW, aX, aY i
	var aZ, a0, a1, a2, A, w, ad, ae, a3, af, h, ag, ah, ai, aj, x i
	var a4, e, C, ak, a5, a6, a7, a8, a9, f, ba, l, bb, bc, bd, be i
	var bf, bg, al, bh, bi, bj, bk, bl, bm, bn, y, am, an, ao, z, ap i
	var aq, ar, bo, bp, bq, br, bs, bt i
	var bu, bv, bw, bx j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aG, aJ, aL, aO, aS, aU, aW, aZ, a1, bb, bd, bf, bi, bk, bm, bp
	_ = bs
	as = m.G0
	b = as - 240
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 236, 4))) = l1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	n = *I(p.Add(a, v(u(l2))+8))
	F = (E + -1) & n
	switch F + -99 {
	case 0, 2:
		goto d
	case 1:
		goto f
	default:
	}
	switch F + -112 {
	case 0, 4:
		goto d
	default:
	}
f:
	G = 0
	K = (G - E) & n
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 64, 1))))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 65, 1))))
	L = av<<8 | aw
	N = L + 1
	O = Fn53958(m, c, n, G, l1, L)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	Q = *I(p.Add(a, u(l4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 49, 1))))
	if az&128 == 0 {
		goto g
	}
	Fn54359(m, c, N, O, 4, l2, Q, P, l5, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
h:
	*I(p.Add(a, v(u(b))+232)) = 708
	*I(p.Add(a, v(u(b))+228)) = 507366
	g = *I(p.Add(a, v(u(l2))+8))
	bu = *J(p.Add(a, v(u(b))+228))
	*J(p.Add(a, v(u(b))+40)) = bu
	d = Fn59087(m, g, c, l0, -1, b+40, b+236)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	R = aD + -1
	if R != 0 {
		goto i
	}
	T = 0
j:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g+T)), 0, 4)))
	U = 24
	V = 65280
	W = 8
	if o<<(uint(U)%32)|o&V<<(uint(W)%32)|(i(u(o)>>(uint(W)%32))&V|i(u(o)>>(uint(U)%32))) == D {
		goto k
	}
	q = Fn52838(m, b+52, 1, 11853)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 11150416
	r = q + 4
	aG = Fn9639(m, r, 1525055, 35)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	aI = *I(p.Add(a, v(u(c))+20))
	aJ = Fn54262(m, r, aI+20)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	aL = Fn9639(m, r, 1511074, 7)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	s = Fn54261(m, r, c+12)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	aO = Fn9639(m, s, 1516178, 21)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	X = 0
	aQ = *I(p.Add(a, v(u(d))+4))
	Y = aQ + -1
	if Y == X {
		Z = X
		goto l
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(d+Y<<2)), 8, 4)))
	Z = aR & 268435455
l:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g+Z)), 0, 4)))
	aa = 24
	ab = 65280
	ac = 8
	aS = Fn8119(m, s, t<<(uint(aa)%32)|t&ab<<(uint(ac)%32)|(i(u(t)>>(uint(ac)%32))&ab|i(u(t)>>(uint(aa)%32))))
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	aU = Fn9639(m, s, 1516200, 16)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	aW = Fn8119(m, s, D)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	a1 = Fn59015(m, q)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	A = 0
	w = *I(p.Add(a, k[39]))
	ad = A - w
	ae = ad & n
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(ae)), 42, 1))))
	if a3 < A {
		goto m
	}
	af = 101
n:
	h = ae + af
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+-2)), 0, 2))))
	ah = 8
	ai = ag<<(uint(ah)%32) | i(u(ag)>>(uint(ah)%32))
	aj = ai & 65535
	x = h & ad
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 42, 1))))
	if a4 <= -1 {
		goto o
	}
	e = aj
e:
	if u(w) <= u(e) {
		goto p
	}
	*I(p.Add(a, v(u(b))+224)) = 721
	*I(p.Add(a, v(u(b))+220)) = 507366
	bw = *J(p.Add(a, v(u(b))+220))
	*J(p.Add(a, v(u(b))+8)) = bw
	if e != 0 {
		goto q
	}
	C = 0
r:
	ak = Fn59087(m, C, c, d, -1, b+8, b+236)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn57739(m, C, ak)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+216)) = 724
	*I(p.Add(a, v(u(b))+212)) = 507366
	bx = *J(p.Add(a, v(u(b))+212))
	*J(p.Add(a, u(b))) = bx
	a7 = Fn59087(m, g, c, ak, -1, b, b+236)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn57739(m, g, a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	f = Fn52838(m, b+52, 1, 11854)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 156, 4))) = 727
	*I(p.Add(a, v(u(f))+152)) = 507366
	*I(p.Add(a, u(f))) = 11200404
	l = f + 4
	bb = Fn9639(m, l, 253403, 46)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
	bd = Fn9639(m, l, 100400, 44)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto c
	}
	bf = Fn9639(m, l, 1551695, 19)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto c
	}
	al = *I(p.Add(a, k[40]))
	bh = Fn9478(m, al)
	a = m.M
	bi = Fn9639(m, l, al, bh)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto c
	}
	bk = Fn9639(m, l, 1118856, 29)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto c
	}
	bs = Fn59017(m, f)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1444288, 507366, 691)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	Fn54348(m, c, N, O, 4, l3, l2, 0, Q, P, l5)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto h
i:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(d+R<<2)), 8, 4)))
	T = aE & 268435455
	goto j
k:
	m.G0 = b + 240
	return d
b:
	aY = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aZ = Fn59015(m, q)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	goto a
m:
	af = 99
	goto n
o:
	if ai&65535 == 0 {
		e = A
		goto e
	}
	e = (w + -1) & (h + aj)
	goto e
p:
	y = *I(p.Add(a, v(u(x))+34))
	am = 24
	an = 65280
	ao = 8
	z = *I(p.Add(a, v(u(x))+4))
	ap = 24
	aq = 65280
	ar = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = z<<(uint(ap)%32) | z&aq<<(uint(ar)%32) | (i(u(z)>>(uint(ar)%32))&aq | i(u(z)>>(uint(ap)%32)))
	*I(p.Add(a, v(u(b))+28)) = y<<(uint(am)%32) | y&an<<(uint(ao)%32) | (i(u(y)>>(uint(ao)%32))&an | i(u(y)>>(uint(am)%32)))
	*I(p.Add(a, v(u(b))+16)) = e
	*I(p.Add(a, v(u(b))+24)) = h
	*I(p.Add(a, v(u(b))+20)) = (w + -1) & h
	bo = *I(p.Add(a, k[41]))
	bp = Fn9386(m, bo, 1557723, b+16)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	C = x + e
	goto r
c:
	m.ExcPending = 0
	m.G0 = b
	bm = Fn59017(m, f)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55932(m *base.Module, l0 int32) int32 {
	a := m.M
	var ax, c, F, R, ay, G, az, S, T, q, aA, aB, g, V, aC, aD i
	var W, aE, X, aF, aG, aH, aI, aJ, l, K, n, Y, aK, aL, aM, Z i
	var aN, aO, aP, aQ, aR, aa, ab, L, aS, aT, aU, aV, N, ac, y, aW i
	var ad, aX, aY, ae, r, aZ, s, a0, af, ag, a1, ah, a2, a3, O, ai i
	var a4, aj, a5, a6, ak, al, a7, z, a8, a9, t, ba, bb, bc, am, w i
	var bd, e, be, bf, A, bg, bh, bi, bj, bk, bl, bm, P, bn, an, bo i
	var bp, Q, C, bq, br, ao, ap, aq, ar, bs, bt, bu, bv, bw, bx, by i
	var bz, bA, D, bB, bC, x, bD, bE, as, bF, bG, E, at, au, d, av i
	var aw i
	var o, f, bH, bI, bJ j
	_, _, _, _, _, _, _, _ = aC, aF, aK, aN, ba, bz, bB, bD
	ax = m.G0
	c = ax - 67120
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 20, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 100, 4)))
	if G != R {
		goto f
	}
	S = 72
g:
	T = 1500
	q = *I(p.Add(a, base.MemoryEA(m, v(u(F+S)), 0, 4)))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 92, 1))))
	if aA != 1 {
		x = T
		goto e
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 128, 4)))
	if aB&-3 != 1 {
		x = T
		goto e
	}
	at = c + i(k[42])
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = o
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[43]))), 0, 4))) = g
	V = c + 66004
	*I(p.Add(a, u(at))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 65984, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 66524, 4))) = g
	*J(p.Add(a, v(u(c))+v(k[44]))) = o
	*I(p.Add(a, v(u(c))+v(k[45]))) = V
	aC = 65996
	aD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(65996), 4)))))
	W = 1
	aE = aD + W
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(65996), 4))), u(aE))
	au = c + i(k[46])
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[47]))), 0, 4))) = g
	X = c + 66548
	*I(p.Add(a, u(au))) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 66528, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 67068, 4))) = g
	*J(p.Add(a, v(u(c))+v(k[48]))) = o
	*I(p.Add(a, v(u(c))+v(k[49]))) = X
	aF = 66540
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(66540), 4)))))
	aH = aG + W
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(66540), 4))), u(aH))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 67076, 4))) = g
	*B(p.Add(a, v(u(c))+v(k[50]))) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 67088, 4))) = g
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 48, 4)))
	d = c + i(k[51])
	l = c + 65984
	K = 1
	n = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = f
	av = c + i(k[46])
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(K)
	*I(p.Add(a, v(u(d))+1084)) = n
	*J(p.Add(a, v(u(d))+1076)) = f
	Y = c + 66548
	*I(p.Add(a, v(u(d))+548)) = Y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[47]))), 0, 4))) = n
	*I(p.Add(a, u(av))) = Y
	aK = 556
	aL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(556), 4)))))
	aM = aL + K
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(556), 4))), u(aM))
	*J(p.Add(a, u(d))) = f
	aw = c + i(k[42])
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = f
	*I(p.Add(a, v(u(d))+540)) = n
	*J(p.Add(a, v(u(d))+532)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[43]))), 0, 4))) = n
	Z = c + 66004
	*I(p.Add(a, v(u(d))+4)) = Z
	*I(p.Add(a, u(aw))) = Z
	aN = 12
	aO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(12), 4)))))
	aP = aO + K
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(12), 4))), u(aP))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = f
	*H(p.Add(a, v(u(d))+1088)) = h(n)
	*B(p.Add(a, v(u(d))+1090)) = b(n)
	*I(p.Add(a, v(u(d))+1112)) = l
	Fn57559(m, l)
	a = m.M
	*I(p.Add(a, v(u(c))+444)) = 1563
	*I(p.Add(a, v(u(c))+440)) = 512983
	bH = *J(p.Add(a, v(u(c))+440))
	*J(p.Add(a, v(u(c))+16)) = bH
	aQ = Fn54335(m, q, 1, c+65984, c+16)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aa = 0
	if aQ == aa {
		y = aa
		goto h
	}
	*I(p.Add(a, v(u(c))+436)) = 0
	*I(p.Add(a, v(u(c))+28)) = 1576
	*I(p.Add(a, v(u(c))+24)) = 512983
	*I(p.Add(a, v(u(c))+32)) = 100
	ab = *I(p.Add(a, v(u(q))+8))
	bI = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = bI
	L = Fn59087(m, ab, G, c+32, -1, c+8, c+436)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(L+8+aT<<2)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	N = aV & 1073741823
	ac = aU&268435455 + N
	if ac == 0 {
		goto i
	}
	base.MemoryCopy(m, c+448, ab-N, ac)
i:
	y = c + 448 + N
h:
	Fn57561(m, c+65984)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ad = 1500
	if y == 0 {
		D = ad
		goto b
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+aJ&1+-6)), 0, 1))))
	if aX&32 != 0 {
		D = ad
		goto b
	}
	aY = *I(p.Add(a, v(u(l0))+40))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 100, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 4)))
	s = Fn55933(m, r, aZ&1023)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if s != 0 {
		goto j
	}
	D = 13
b:
	bB = Fn53157(m, c+65984)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto c
	}
	x = D
e:
	bD = 0
	bE = *I(p.Add(a, base.MemoryEA(m, 0, 18409980, 4)))
	as = bE + 1
	*I(p.Add(a, k[52])) = as
	if as&31 != 0 {
		E = x
		goto d
	}
	bF = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if bF&1 != 0 {
		E = x
		goto d
	}
	Fn58504(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
	E = x
d:
	m.G0 = c + 67120
	return E
f:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 19, 1))))
	if az&8 == 0 {
		E = 11
		goto d
	}
	S = 76
	goto g
a:
	by = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bz = Fn53157(m, c+65984)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto c
	}
	{
		m.ExcTag = u(by)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
c:
	return 0
j:
	af = *I(p.Add(a, v(u(l0))+4))
	ag = *I(p.Add(a, v(u(l0))+40))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	a2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ah, i(64), 4)))))
	if 1 < u(a2) {
		goto k
	}
	Fn58989(m, 1411545, 512983, 1211)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	O = *I(p.Add(a, v(u(l0))+12))
	if O != 0 {
		goto l
	}
	ai = Fn58097(m, a1, af)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = ai
	aj = ai
m:
	a5 = Fn57815(m, aj, ah, af, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 4, 4)))
	*I(p.Add(a, v(u(l0))+24)) = ak
	al = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 52, 4))) = al
	a7 = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 64, 4)))
	a8 = *I(p.Add(a, v(u(r))+20))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 48, 4)))
	t = 0
	ba = Fn55934(m, y, a9&al, s, t, t, t, t, t)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(bc)), 2, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4))) = am
	if am == 0 {
		goto n
	}
	w = 0
o:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 28, 4)))
	e = bd + w*96
	be = *I(p.Add(a, v(u(s))+12))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 8, 4)))
	A = bf + w*20
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = bg
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4))) = bh
	bi = i(*B(p.Add(a, v(u(A))+4)))
	*B(p.Add(a, v(u(e))+32)) = b(bi)
	bj = i(*B(p.Add(a, v(u(A))+5)))
	bk = i(*H(p.Add(a, u(e))))
	*I(p.Add(a, u(e))) = bk
	bl = i(*B(p.Add(a, v(u(e))+33)))
	bm = bl&252 | bj&3
	*B(p.Add(a, v(u(e))+33)) = b(bm)
	P = 0
	*I(p.Add(a, v(u(e))+4)) = P
	*I(p.Add(a, v(u(z))+8)) = P
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	an = bn & 1023
	if an == P {
		aq = 65535
		goto p
	}
	bo = *I(p.Add(a, v(u(ae))+64))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 60, 4)))
	Q = 0
	C = bp
q:
	bq = i(*H(p.Add(a, base.MemoryEA(m, v(u(C+8)), 0, 2))))
	if bq&4095 != 0 {
		goto r
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if br == bo+w*24 {
		ap = Q
		goto s
	}
r:
	ao = Q + 1
	if an != ao {
		Q = ao
		C = C + 12
		goto q
	}
	ap = -1
s:
	aq = ap & 65535
p:
	*H(p.Add(a, u(e))) = h(aq)
	ar = w + 1
	bs = *I(p.Add(a, v(u(z))+24))
	if u(ar) < u(bs) {
		w = ar
		goto o
	}
n:
	bt = *I(p.Add(a, v(u(l0))+12))
	bu = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bt)), 36, 1))) = b(bu)
	bv = Fn55931(m, l0, q)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn55935(m, s)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	D = bv
	goto b
l:
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 128, 8))) = 0
	aj = O
	goto m
}
func Fn56454(m *base.Module) {
	a := m.M
	var K, c, L, e, N, O, P, Q, R, T, V, o, f, q, r, s i
	var t, W, x, X, Y, Z, aa, ab, ac, ad, y, d, ae, af, g, ag i
	var ah, ai, aj, ak, al, w, am, z, an, ao, ap, aq, A, ar, as, at i
	var h, au, av, aw, ax, ay, az, C, aA, l, aB, aC, aD, aE, aF, aG i
	var D, aH, aI, aJ, E, aK, aL, F, aM, aN, G, n, aO, aP, aQ, aR i
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 i
	var a8, a9, ba, bb, bc, bd, be i
	var bf, bg, bh, H, bi, bj, bk, bl, bm j
	_, _, _, _, _, _, _, _, _ = Q, Z, ak, ap, ay, aF, aS, aV, bm
	K = m.G0
	c = K - 80
	m.G0 = c
	L = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if L == 1 {
		goto g
	}
	e = Fn27255(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if 1 < O {
		goto d
	}
h:
	P = *I(p.Add(a, k[53]))
	Q = Fn57683(m, P, 10000000, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if 1 < T {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 151
	*I(p.Add(a, v(u(c))+56)) = 513693
	bf = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+24)) = bf
	Fn52839(m, 18410472, c+24)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = *I(p.Add(a, k[54]))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if f == q {
		goto i
	}
	r = f + 8
	s = q - r
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if q == r {
		goto e
	}
	if s == 0 {
		goto e
	}
	base.MemoryCopy(m, f, r, s)
e:
	*I(p.Add(a, v(u(o))+4)) = f + s
	t = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(18410472), 4))), u(t))
	W = base.AtomicLoad32_8u(m, t, i(18410500))
	if W != 1 {
		goto j
	}
	x = 0
	base.AtomicStore32_8(m, x, i(18410500), x)
	X = *I(p.Add(a, k[55]))
	Fn57688(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[56])) = aa + 1
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = 282
	*I(p.Add(a, v(u(c))+68)) = 513693
	bh = *J(p.Add(a, v(u(c))+68))
	*J(p.Add(a, v(u(c))+16)) = bh
	ab = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = ab
	ac = *I(p.Add(a, k[57]))
	Fn52839(m, ac, c+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	y = 1
	d = Fn54112(m, bg, e, c+76, y, y)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if d != 0 {
		goto k
	}
	af = 0
	g = *I(p.Add(a, k[57]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(af))
	ag = base.AtomicLoad32_8u(m, g, i(28))
	if ag != 1 {
		goto c
	}
	ah = 0
	base.AtomicStore32_8(m, g, i(28), ah)
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn57688(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 0
	al = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[56])) = al + 1
c:
	ba = *I(p.Add(a, k[53]))
	bm = Fn57690(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if bc < 2 {
		goto h
	}
d:
	Fn27256(m, e)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	m.G0 = c + 80
	return
g:
	Fn58989(m, 427958, 513693, 383)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	if A == 0 {
		goto f
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 33, 1))))
	if ar&4 == 0 {
		goto f
	}
	Fn54131(m, d, e, c+76, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = 0
	h = *I(p.Add(a, k[57]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), u(at))
	au = base.AtomicLoad32_8u(m, h, i(28))
	if au != 1 {
		goto c
	}
	av = 0
	base.AtomicStore32_8(m, h, i(28), av)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn57688(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 0
	az = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[56])) = az + 1
	goto c
i:
	w = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(18410472), 4))), u(w))
	am = base.AtomicLoad32_8u(m, w, i(18410500))
	if am != 1 {
		goto c
	}
	z = 0
	base.AtomicStore32_8(m, z, i(18410500), z)
	an = *I(p.Add(a, k[55]))
	Fn57688(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 0
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[56])) = aq + 1
	goto c
f:
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 272, 1))) = b(C)
	aA = 0
	l = *I(p.Add(a, k[57]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), u(aA))
	aB = base.AtomicLoad32_8u(m, l, i(28))
	if aB != C {
		goto l
	}
	aC = 0
	base.AtomicStore32_8(m, l, i(28), aC)
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn57688(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = 0
	aG = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[56])) = aG + 1
l:
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = D
	H = 0
	*J(p.Add(a, v(u(c))+56)) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = D
	*J(p.Add(a, v(u(c))+40)) = H
	Fn54231(m, d, c+56, c+40)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	bi = Fn7923(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	bj = *J(p.Add(a, v(u(d))+216))
	if 9999999999 < bi-bj {
		goto m
	}
	Fn56448(m, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	F = 0
n:
	*I(p.Add(a, v(u(c))+36)) = 327
	*I(p.Add(a, v(u(c))+32)) = 513693
	aM = *I(p.Add(a, k[57]))
	bk = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+8)) = bk
	Fn52839(m, aM, c+8)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	G = 0
	*B(p.Add(a, v(u(d))+272)) = b(G)
	n = *I(p.Add(a, k[57]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), u(G))
	aO = base.AtomicLoad32_8u(m, n, i(28))
	if aO != 1 {
		goto o
	}
	aP = 0
	base.AtomicStore32_8(m, n, i(28), aP)
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Fn57688(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	aS = 0
	aT = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[56])) = aT + 1
o:
	Fn54131(m, d, e, c+76, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if F == 0 {
		goto p
	}
	aV = Fn18744(m, e, c+56, c+40)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
p:
	a4 = i(*S(p.Add(a, v(u(c))+51)))
	if -1 < a4 {
		goto q
	}
	a5 = *I(p.Add(a, v(u(c))+40))
	a6 = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, a5, a6&2147483647)
	a = m.M
q:
	a7 = i(*S(p.Add(a, v(u(c))+67)))
	if -1 < a7 {
		goto c
	}
	a8 = *I(p.Add(a, v(u(c))+56))
	a9 = *I(p.Add(a, v(u(c))+64))
	Fn9018(m, a8, a9&2147483647)
	a = m.M
	goto c
b:
	aX = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if -1 < aY {
		goto r
	}
	aZ = *I(p.Add(a, v(u(c))+40))
	a0 = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, aZ, a0&2147483647)
	a = m.M
r:
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 67, 1))))
	if -1 < a1 {
		goto s
	}
	a2 = *I(p.Add(a, v(u(c))+56))
	a3 = *I(p.Add(a, v(u(c))+64))
	Fn9018(m, a2, a3&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto a
m:
	E = 0
	aK = Fn55778(m, d, E, E)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	F = base.B2i32(aK == 10)
	goto n
}
func Fn56588(m *base.Module) {
	a := m.M
	var f, af, c, F, G, ag, ah, s, ai, K, L, aj, ak, al, N, am i
	var O, an, ao, ap, aq, ar, P, as, Q, at, d, t, g, R, S, au i
	var av, aw, T, V, ax, ay, az, aA, aB, W, aC, X, aD, aE, w, aF i
	var aG, aH, aI, aJ, x, aK, aL, aM, aN, aO, o, q, r, Y, Z, y i
	var aa, aP, aQ, aR, z, aS, ab, aT, aU, aV, aW, aX, aY, aZ, a0, ac i
	var a1, l, a2, a3, a4, ad, A, a5, a6, a7, a8, a9, ba, bb, bc, bd i
	var be, bf, bg, ae, bh, bi i
	var n, C, D, E, e, bj, bk, bl, bm, bn, bo j
	_, _, _, _, _, _, _, _ = ag, aj, au, ax, aI, aV, be, bh
	f = 0
	af = m.G0
	c = af - 1216
	m.G0 = c
	F = c + 72
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = f
	G = c + 84
	*I(p.Add(a, u(F))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 604, 4))) = f
	*J(p.Add(a, v(u(c))+596)) = n
	*I(p.Add(a, v(u(c))+68)) = G
	ag = 76
	ah = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(76), 4)))))
	s = 1
	ai = ah + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(76), 4))), u(ai))
	K = c + 616
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 4))) = f
	L = c + 628
	*I(p.Add(a, u(K))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1148, 4))) = f
	*J(p.Add(a, v(u(c))+1140)) = n
	*I(p.Add(a, v(u(c))+612)) = L
	aj = 620
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(620), 4)))))
	al = ak + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(620), 4))), u(al))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1156, 4))) = f
	*B(p.Add(a, v(u(c))+1154)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1168, 4))) = f
	N = Fn9060(m, s, 56)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18410876, 4))) = N
	O = 0
	C = 0
	*J(p.Add(a, k[58])) = C
	*J(p.Add(a, k[59])) = C
	*J(p.Add(a, k[60])) = C
	an = *I(p.Add(a, base.MemoryEA(m, 0, 18514184, 4)))
	ao = *I(p.Add(a, k[39]))
	ap = base.I32_div_u_s(an, ao)
	aq = base.I32_div_u_s(ap*25, i(100))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = aq
	*B(p.Add(a, k[61])) = b(O)
	*I(p.Add(a, k[62])) = O
	Fn53123(m, 18410812, 28, 513745, 476)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	P = 0
	D = 0
	*J(p.Add(a, k[63])) = D
	*J(p.Add(a, k[64])) = D
	*J(p.Add(a, k[65])) = D
	*B(p.Add(a, k[66])) = b(P)
	*I(p.Add(a, k[67])) = P
	Fn53123(m, 18410844, 27, 513745, 478)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Q = 0
	E = 0
	*J(p.Add(a, k[68])) = E
	*J(p.Add(a, k[69])) = E
	*J(p.Add(a, k[70])) = E
	*B(p.Add(a, k[71])) = b(Q)
	*I(p.Add(a, k[72])) = Q
	Fn53123(m, 18410780, 29, 513745, 481)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = c + 64
	t = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	R = c + 616
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(t)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	S = c + 628
	*I(p.Add(a, v(u(d))+548)) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 4))) = g
	*I(p.Add(a, u(R))) = S
	au = 556
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aw = av + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aw))
	*J(p.Add(a, u(d))) = e
	T = c + 72
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 4))) = g
	V = c + 84
	*I(p.Add(a, v(u(d))+4)) = V
	*I(p.Add(a, u(T))) = V
	ax = 12
	ay = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	az = ay + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(az))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	aA = 0
	aB = *I(p.Add(a, k[73]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1212, 4))) = 485
	*I(p.Add(a, v(u(c))+1208)) = 513745
	bj = *J(p.Add(a, v(u(c))+1208))
	*J(p.Add(a, v(u(c))+32)) = bj
	W = aB + 128
	Fn58611(m, W, aA, c+32)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	X = Fn53755(m, c+64, 8)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4))) = 128
	*I(p.Add(a, v(u(c))+56)) = 487
	*I(p.Add(a, v(u(c))+52)) = 513745
	bk = *J(p.Add(a, v(u(c))+52))
	*J(p.Add(a, v(u(c))+24)) = bk
	Fn52839(m, 18410812, c+24)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+1200)) = 12884901888
	*I(p.Add(a, v(u(c))+1212)) = 363
	*I(p.Add(a, v(u(c))+1208)) = 513745
	bl = *J(p.Add(a, v(u(c))+1208))
	*J(p.Add(a, v(u(c))+16)) = bl
	w = 0
	aF = Fn53750(m, c+1200, 18514668, 2, w, w, c+16, c+64, w)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 184, 4)))
	aI = Fn53308(m, aH+94, c+60, c+64)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	x = 0
	aK = *I(p.Add(a, k[74]))
	aL = *I(p.Add(a, v(u(c))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 4))) = aL
	aM = 1
	*B(p.Add(a, v(u(c))+1152)) = b(aM)
	*J(p.Add(a, v(u(c))+1200)) = 17179869184
	*I(p.Add(a, v(u(c))+1212)) = 503
	*I(p.Add(a, v(u(c))+1208)) = 513745
	bm = *J(p.Add(a, v(u(c))+1208))
	*J(p.Add(a, v(u(c))+8)) = bm
	aN = Fn53750(m, c+1200, 18514668, 2, x, x, c+8, c+64, x)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 184, 4)))
	q = *I(p.Add(a, k[74]))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 74, 4)))
	Y = 24
	Z = 65280
	y = 8
	aa = r<<(uint(Y)%32) | r&Z<<(uint(y)%32) | (i(u(r)>>(uint(y)%32))&Z | i(u(r)>>(uint(Y)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4))) = aa
	aP = i(*B(p.Add(a, v(u(o))+65)))
	aQ = i(*B(p.Add(a, v(u(o))+64)))
	aR = *I(p.Add(a, v(u(q))+8))
	*I(p.Add(a, u(q))) = aR + (aa ^ -1)
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4))) = aP | aQ<<(uint(y)%32) + 1
	z = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, z, i(18410812), 4))), u(z))
	aS = base.AtomicLoad32_8u(m, z, i(18410840))
	if aS != 1 {
		goto c
	}
	ab = 0
	base.AtomicStore32_8(m, ab, i(18410840), ab)
	aT = *I(p.Add(a, k[75]))
	Fn57688(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = 0
	aW = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[56])) = aW + 1
c:
	aX = 0
	aY = *I(p.Add(a, k[74]))
	aZ = i(*H(p.Add(a, v(u(o))+54)))
	*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 12, 1))) = b(base.B2i32(aZ == aX))
	Fn57561(m, c+64)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ac = Fn59045(m, 234212, 957071, 0, 9, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = -4294967296
	l = 0
	a2 = *I(p.Add(a, k[74]))
	*I(p.Add(a, base.MemoryEA(m, v(u(a2)), 24, 4))) = ac
	a3 = Fn59044(m, 234212, l, 1, l, l, l, l, l)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ad = *I(p.Add(a, k[74]))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 24, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 36, 4)))
	*I(p.Add(a, v(u(A))+36)) = a5 | 8380416
	*I(p.Add(a, v(u(A))+20)) = a3
	*I(p.Add(a, v(u(c))+48)) = 524
	*I(p.Add(a, v(u(c))+44)) = 513745
	a6 = *I(p.Add(a, v(u(ad))+24))
	bn = *J(p.Add(a, v(u(c))+44))
	*J(p.Add(a, u(c))) = bn
	Fn58606(m, a6+472, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *I(p.Add(a, k[74]))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 24, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 8, 4)))
	bb = Fn53821(m, ba)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bg = *I(p.Add(a, k[74]))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 352, 4))) = bb
	*I(p.Add(a, v(u(ae))+28)) = 4
	bh = Fn53157(m, c+64)
	a = m.M
	bi = m.ExcPending
	if bi == 0 {
		m.G0 = c + 1216
		return
	}
b:
	return
a:
	bd = i(m.ExcTag)
	bo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	be = Fn53157(m, c+64)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	{
		m.ExcTag = u(bd)
		m.ExcVals[0] = v(bo)
		m.ExcPending = 1
	}
	goto b
}
func Fn57079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var an, q, r, o, ao, s, b, t, w, c, x, ap, aq, y, z, A i
	var B, C, D, E, F, G, H, d, K, L, e, ar, as, N, O, at i
	var au, P, f, Q, R, g, S, av, aw, T, U, ax, ay, V, W, X i
	var Y, Z, aa, az, aA, ab, h, ac, ad, k, ae, aB, aC, af, ag, aD i
	var aE, ah, l, ai, aj, n, ak, aF, aG, al, am i
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW j
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc j
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs j
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI j
	var bJ, bK, bL, bM, bN, bO, bP, bQ j
	an = m.G0
	q = an - 288
	m.G0 = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(o) < u(ao) {
		if u(o) <= u(r) {
			aZ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
			a0 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			*J(p.Add(a, u(l0))) = a0
			G = 16
			H = l0 + G
			a1 = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
			d = l1 + G
			a2 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
			*J(p.Add(a, u(H))) = a2
			K = 8
			L = l0 + K
			a3 = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
			e = l1 + K
			a4 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
			*J(p.Add(a, u(L))) = a4
			*J(p.Add(a, u(l1))) = aZ
			*J(p.Add(a, u(d))) = a1
			*J(p.Add(a, u(e))) = a3
			ar = *I(p.Add(a, u(l2)))
			as = *I(p.Add(a, u(l1)))
			if u(as) <= u(ar) {
			} else {
				a5 = *J(p.Add(a, u(l1)))
				a6 = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
				*J(p.Add(a, u(l1))) = a6
				a7 = *J(p.Add(a, u(d)))
				N = l2 + 16
				a8 = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
				*J(p.Add(a, u(d))) = a8
				a9 = *J(p.Add(a, u(e)))
				O = l2 + 8
				ba = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
				*J(p.Add(a, u(e))) = ba
				*J(p.Add(a, u(l2))) = a5
				*J(p.Add(a, u(N))) = a7
				*J(p.Add(a, u(O))) = a9
			}
		} else {
			aT = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
			aU = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			*J(p.Add(a, u(l0))) = aU
			A = 16
			B = l0 + A
			aV = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
			C = l2 + A
			aW = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
			*J(p.Add(a, u(B))) = aW
			D = 8
			E = l0 + D
			aX = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
			F = l2 + D
			aY = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
			*J(p.Add(a, u(E))) = aY
			*J(p.Add(a, u(l2))) = aT
			*J(p.Add(a, u(C))) = aV
			*J(p.Add(a, u(F))) = aX
		}
	} else {
		if u(o) <= u(r) {
		} else {
			aH = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			aI = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			*J(p.Add(a, u(l1))) = aI
			s = 16
			b = l1 + s
			aJ = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
			t = l2 + s
			aK = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
			*J(p.Add(a, u(b))) = aK
			w = 8
			c = l1 + w
			aL = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
			x = l2 + w
			aM = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
			*J(p.Add(a, u(c))) = aM
			*J(p.Add(a, u(l2))) = aH
			*J(p.Add(a, u(t))) = aJ
			*J(p.Add(a, u(x))) = aL
			ap = *I(p.Add(a, u(l1)))
			aq = *I(p.Add(a, u(l0)))
			if u(aq) <= u(ap) {
			} else {
				aN = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				aO = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = aO
				y = l0 + 16
				aP = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
				aQ = *J(p.Add(a, u(b)))
				*J(p.Add(a, u(y))) = aQ
				z = l0 + 8
				aR = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
				aS = *J(p.Add(a, u(c)))
				*J(p.Add(a, u(z))) = aS
				*J(p.Add(a, u(l1))) = aN
				*J(p.Add(a, u(b))) = aP
				*J(p.Add(a, u(c))) = aR
			}
		}
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	au = *I(p.Add(a, u(l2)))
	if u(au) <= u(at) {
	} else {
		bb = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		bc = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		*J(p.Add(a, u(l2))) = bc
		P = 16
		f = l2 + P
		bd = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
		Q = l3 + P
		be = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
		*J(p.Add(a, u(f))) = be
		R = 8
		g = l2 + R
		bf = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
		S = l3 + R
		bg = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
		*J(p.Add(a, u(g))) = bg
		*J(p.Add(a, u(l3))) = bb
		*J(p.Add(a, u(Q))) = bd
		*J(p.Add(a, u(S))) = bf
		av = *I(p.Add(a, u(l2)))
		aw = *I(p.Add(a, u(l1)))
		if u(aw) <= u(av) {
		} else {
			bh = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			bi = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = bi
			T = l1 + 16
			bj = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
			bk = *J(p.Add(a, u(f)))
			*J(p.Add(a, u(T))) = bk
			U = l1 + 8
			bl = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
			bm = *J(p.Add(a, u(g)))
			*J(p.Add(a, u(U))) = bm
			*J(p.Add(a, u(l2))) = bh
			*J(p.Add(a, u(f))) = bj
			*J(p.Add(a, u(g))) = bl
			ax = *I(p.Add(a, u(l1)))
			ay = *I(p.Add(a, u(l0)))
			if u(ay) <= u(ax) {
			} else {
				bn = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				bo = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = bo
				V = 16
				W = l0 + V
				bp = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
				X = l1 + V
				bq = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
				*J(p.Add(a, u(W))) = bq
				Y = 8
				Z = l0 + Y
				br = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
				aa = l1 + Y
				bs = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
				*J(p.Add(a, u(Z))) = bs
				*J(p.Add(a, u(l1))) = bn
				*J(p.Add(a, u(X))) = bp
				*J(p.Add(a, u(aa))) = br
			}
		}
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aA = *I(p.Add(a, u(l3)))
	if u(aA) <= u(az) {
	} else {
		bt = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		bu = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
		*J(p.Add(a, u(l3))) = bu
		ab = 16
		h = l3 + ab
		bv = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		ac = l4 + ab
		bw = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
		*J(p.Add(a, u(h))) = bw
		ad = 8
		k = l3 + ad
		bx = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
		ae = l4 + ad
		by = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
		*J(p.Add(a, u(k))) = by
		*J(p.Add(a, u(l4))) = bt
		*J(p.Add(a, u(ac))) = bv
		*J(p.Add(a, u(ae))) = bx
		aB = *I(p.Add(a, u(l3)))
		aC = *I(p.Add(a, u(l2)))
		if u(aC) <= u(aB) {
		} else {
			bz = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			bA = *J(p.Add(a, u(l3)))
			*J(p.Add(a, u(l2))) = bA
			af = l2 + 16
			bB = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
			bC = *J(p.Add(a, u(h)))
			*J(p.Add(a, u(af))) = bC
			ag = l2 + 8
			bD = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
			bE = *J(p.Add(a, u(k)))
			*J(p.Add(a, u(ag))) = bE
			*J(p.Add(a, u(l3))) = bz
			*J(p.Add(a, u(h))) = bB
			*J(p.Add(a, u(k))) = bD
			aD = *I(p.Add(a, u(l2)))
			aE = *I(p.Add(a, u(l1)))
			if u(aE) <= u(aD) {
			} else {
				bF = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
				bG = *J(p.Add(a, u(l2)))
				*J(p.Add(a, u(l1))) = bG
				ah = 16
				l = l1 + ah
				bH = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
				ai = l2 + ah
				bI = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
				*J(p.Add(a, u(l))) = bI
				aj = 8
				n = l1 + aj
				bJ = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
				ak = l2 + aj
				bK = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
				*J(p.Add(a, u(n))) = bK
				*J(p.Add(a, u(l2))) = bF
				*J(p.Add(a, u(ai))) = bH
				*J(p.Add(a, u(ak))) = bJ
				aF = *I(p.Add(a, u(l1)))
				aG = *I(p.Add(a, u(l0)))
				if u(aG) <= u(aF) {
				} else {
					bL = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
					bM = *J(p.Add(a, u(l1)))
					*J(p.Add(a, u(l0))) = bM
					al = l0 + 16
					bN = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
					bO = *J(p.Add(a, u(l)))
					*J(p.Add(a, u(al))) = bO
					am = l0 + 8
					bP = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
					bQ = *J(p.Add(a, u(n)))
					*J(p.Add(a, u(am))) = bQ
					*J(p.Add(a, u(l1))) = bL
					*J(p.Add(a, u(l))) = bN
					*J(p.Add(a, u(n))) = bP
				}
			}
		}
	}
	m.G0 = q + 288
	return
}
func Fn58666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aH, c, aI, g, P, aJ, aK, Q, aL, R, aM, aN, aO, o, C, q i
	var T, aP, aQ, aR, V, aS, aT, aU, aV, aW, W, aX, aY, l, aZ, X i
	var Y, Z, aa, a0, D, ab, ac, ad, ae, af, E, ag, ah, ai, aj, ak i
	var al, am, F, an, a1, G, a2, K, ao, ap, t, w, a3, a4, a5, e i
	var a6, a7, a8, a9, aq, ar, as, ba, bb, L, bc, at, n, r, au, x i
	var av, aw, bd, be, bf, ax, ay, az, bg, bh, aA, bi, aB, bj, aC, y i
	var bk, N, z, A, bl, bm, bn, O, bo, bp, bq, br, bs, bt, bu, bv i
	var bw, bx, by, bz, bA, bB, bC, aD, aE, d, aF, aG i
	var s, f, bD, bE, bF, bG j
	_, _, _, _, _, _, _, _, _ = aJ, aM, aP, aS, bd, bu, bw, bz, bB
	aH = m.G0
	c = aH - 9776
	m.G0 = c
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if aI&240 != 32 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	aD = c + i(k[76])
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8))) = s
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[77]))), 0, 4))) = g
	P = c + 8652
	*I(p.Add(a, u(aD))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8632, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 9172, 4))) = g
	*J(p.Add(a, v(u(c))+v(k[78]))) = s
	*I(p.Add(a, v(u(c))+v(k[79]))) = P
	aJ = 8644
	aK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(8644), 4)))))
	Q = 1
	aL = aK + Q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(8644), 4))), u(aL))
	aE = c + i(k[80])
	*J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[81]))), 0, 4))) = g
	R = c + 9196
	*I(p.Add(a, u(aE))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 9176, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 9716, 4))) = g
	*J(p.Add(a, v(u(c))+v(k[82]))) = s
	*I(p.Add(a, v(u(c))+v(k[83]))) = R
	aM = 9188
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(9188), 4)))))
	aO = aN + Q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(9188), 4))), u(aO))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 9724, 4))) = g
	*B(p.Add(a, v(u(c))+v(k[84]))) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 9736, 4))) = g
	*I(p.Add(a, v(u(c))+428)) = c + 28
	*J(p.Add(a, v(u(c))+24)) = 429496729600
	d = c + i(k[85])
	o = c + 8632
	C = 1
	q = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = f
	aF = c + i(k[80])
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(C)
	*I(p.Add(a, v(u(d))+1084)) = q
	*J(p.Add(a, v(u(d))+1076)) = f
	T = c + 9196
	*I(p.Add(a, v(u(d))+548)) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[81]))), 0, 4))) = q
	*I(p.Add(a, u(aF))) = T
	aP = 556
	aQ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(556), 4)))))
	aR = aQ + C
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(556), 4))), u(aR))
	*J(p.Add(a, u(d))) = f
	aG = c + i(k[76])
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = f
	*I(p.Add(a, v(u(d))+540)) = q
	*J(p.Add(a, v(u(d))+532)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[77]))), 0, 4))) = q
	V = c + 8652
	*I(p.Add(a, v(u(d))+4)) = V
	*I(p.Add(a, u(aG))) = V
	aS = 12
	aT = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(12), 4)))))
	aU = aT + C
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(12), 4))), u(aU))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = f
	*H(p.Add(a, v(u(d))+1088)) = h(q)
	*B(p.Add(a, v(u(d))+1090)) = b(q)
	*I(p.Add(a, v(u(d))+1112)) = o
	Fn57559(m, o)
	a = m.M
	aV = *I(p.Add(a, v(u(l1))+48))
	if aV&240 == 32 {
		goto m
	}
	Fn58989(m, 1004186, 512797, 5827)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 9776
	return
g:
	bz = Fn53826(m, c+24)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	bB = Fn53157(m, c+8632)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	goto d
j:
	Fn58989(m, 1004222, 507017, 590)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 442513
	goto d
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 442491
	goto d
a:
	bt = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bu = Fn53826(m, c+24)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	bw = Fn53157(m, c+8632)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(bG)
		m.ExcPending = 1
	}
b:
	return
m:
	*I(p.Add(a, v(u(c))+20)) = 615
	*I(p.Add(a, v(u(c))+16)) = 507017
	bD = *J(p.Add(a, v(u(l1))+20))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 9768, 8))) = bD
	bE = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+8)) = bE
	W = Fn53758(m, c+9768, c+8, c+8632)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if W != 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	Fn57561(m, c+8632)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto g
n:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 184, 4)))
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 42, 1))))
	if -1 < aZ {
		goto o
	}
	X = l + 99
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 95, 2))))
	Z = 8
	aa = i(u((Y<<(uint(Z)%32)|i(u(Y)>>(uint(Z)%32)))&65528) >> 3)
	if l2 == aa {
		t = X
		goto e
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	D = X
	ab = aa
p:
	if ab&65535 == 1 {
		goto h
	}
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(D+-2)), 0, 2))))
	ad = 8
	ae = (ac<<(uint(ad)%32) | i(u(ac)>>(uint(ad)%32))) & 65535
	if ae != 0 {
		goto q
	}
	af = 0
r:
	E = l + af
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(E+-4)), 0, 2))))
	ah = 8
	ai = i(u((ag<<(uint(ah)%32)|i(u(ag)>>(uint(ah)%32)))&65528) >> 3)
	if l2 != ai {
		D = E
		ab = ai
		goto p
	}
	t = E
e:
	w = t
s:
	if w != 0 {
		goto t
	}
	Fn58989(m, 207134, 507017, 628)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto c
t:
	a4 = *I(p.Add(a, v(u(l1))+48))
	if a4&240 == 32 {
		goto u
	}
	Fn58989(m, 1004186, 512797, 5809)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto c
h:
	w = 0
	goto s
o:
	aj = l + 101
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 2))))
	al = 8
	am = i(u((ak<<(uint(al)%32)|i(u(ak)>>(uint(al)%32)))&65528) >> 3)
	if l2 == am {
		t = aj
		goto e
	}
	F = aj
	an = am
v:
	if an&65535 == 1 {
		goto h
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+-2)), 0, 1))))
	G = 8
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+-1)), 0, 1))))
	K = l + a1<<(uint(G)%32) + a2
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(K+-5)), 0, 2))))
	ap = i(u((ao<<(uint(G)%32)|i(u(ao)>>(uint(G)%32)))&65528) >> 3)
	if l2 != ap {
		F = K
		an = ap
		goto v
	}
	t = K
	goto e
q:
	af = (a0 + -1) & (D + ae)
	goto r
u:
	e = *I(p.Add(a, v(u(l1))+12))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 1))))
	if a6&64 == 0 {
		goto w
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	ar = i(u(a7) >> 13)
x:
	as = ar & 1023
	if as != 0 {
		goto y
	}
	Fn58989(m, 1083114, 507017, 634)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto c
w:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 47, 1))))
	if a9&4 != 0 {
		goto z
	}
	aq = 10
A:
	ar = i(u(a8) >> (uint(aq) % 32))
	goto x
z:
	aq = 20
	goto A
y:
	*I(p.Add(a, v(u(c))+v(k[86]))) = 321
	*I(p.Add(a, v(u(c))+v(k[87]))) = 340902
	bb = *I(p.Add(a, v(u(c))+428))
	bF = *J(p.Add(a, v(u(c))+v(k[87])))
	*J(p.Add(a, u(c))) = bF
	L = Fn59087(m, w, e, bb, -1, c, c+24)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+428)) = L
	at = 0
	n = at
	r = at
B:
	if u(as) <= u(n) {
		goto C
	}
	if r == 8192 {
		O = -1
		goto i
	}
	au = 8192 - r
	x = c + 432 + r
	if n != 0 {
		goto D
	}
	ax = x
	ay = au
	az = -1
E:
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 47, 1))))
	if bg&4 == 0 {
		y = n
		goto F
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	aA = bh + n*12
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 16, 4)))
	bj = i(*H(p.Add(a, base.MemoryEA(m, v(u(aA)), 8, 2))))
	if bj&4095 != 0 {
		goto G
	}
	aC = aB & 32767
H:
	y = aC
F:
	if y != 0 {
		goto I
	}
	N = 0
J:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(L+12+y<<2)), 0, 4)))
	if 0 <= z {
		goto K
	}
	A = -1
f:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	bm = Fn58306(m, w+N, A, bl+n*12, ax, ay)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	O = bm + az
i:
	n = n + 1
	r = O + r
	goto B
C:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 8, 4)))
	bq = m.T0[bp].(func(*base.Module, i, i) i)(m, l3, c+432)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = bq
	Fn57561(m, c+8632)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto g
D:
	if !(2 < u(au)) {
		av = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(av)
		O = av
		goto i
	}
	aw = x + 2
	bd = 0
	be = i(*B(p.Add(a, base.MemoryEA(m, 0, 1553882, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))) = b(be)
	bf = i(*H(p.Add(a, k[88])))
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 2))) = h(bf)
	ax = aw
	ay = 8190 - r
	az = 1
	goto E
G:
	aC = i(u(aB) >> 16)
	goto H
I:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(L+8+y<<2)), 0, 4)))
	N = bk & 268435455
	goto J
K:
	if z&536870912 != 0 {
		A = -2
		goto f
	}
	if z&268435456 != 0 {
		A = -5
		goto f
	}
	A = z&268435455 - N
	goto f
}
func Fn59243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, as, d, P, at, C, au, av, aw, D, s, ax, Q, b, l, ay i
	var h, n, az, aA, t, w, aB, R, S, T, V, c, k, x, E, aC i
	var W, aD, X, Y, aE, aF, F, aG, Z, aH, G, aa, aI, aJ, y, ab i
	var H, ac, aK, aL, z, ad, ae, af, aM, aN, o, ag, ah, aO, aP, aQ i
	var A, K, L, aR, ai, aS, aj, f, e, ak, q, r, aT, aU, aV, g i
	var aW, aX, al i
	var am, an, aY, B, ao, ap, N, aq, ar, aZ j
	_, _, _ = az, aU, aW
	O = 0
	as = m.G0
	d = as - 32
	m.G0 = d
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if O < at {
		al = O
		goto p
	}
	am = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = am
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = am
	*I(p.Add(a, v(u(d))+12)) = 11535592
	C = l2 + 1
	Fn60644(m, d+12, C, P)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	Fn60649(m, d+12, C)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto e
	}
	if l2 < l1 {
		goto q
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	D = aw + l1<<2
	s = l1
r:
	if s < 0 {
		goto h
	}
	ax = *I(p.Add(a, v(u(d))+16))
	if ax <= s {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = 0
h:
	Q = s + 1
	if l2+1 != Q {
		D = D + 4
		s = Q
		goto r
	}
q:
	b = l1
	l = 0
s:
	if b <= l2 {
		goto t
	}
	g = l
b:
	aW = Fn60645(m, d+12)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto d
	}
	al = g
p:
	m.G0 = d + 32
	return al
d:
	return 0
e:
	aT = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aU = Fn60645(m, d+12)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto d
	}
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto d
t:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	an = 0
	az = base.B2i32(b < 0)
	if b < 0 {
		B = an
		goto i
	}
	if n <= b {
		B = an
		goto i
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(aA+b<<3)), 0, 8)))
	B = aY
i:
	t = base.I32_wrap_i64(B)
	w = *I(p.Add(a, v(u(d))+16))
	if b < 0 {
		goto j
	}
	if w <= b {
		goto j
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aB+b<<2)), 0, 4)))
	if l < R {
		goto u
	}
	S = l
v:
	c = S
w:
	k = 2147483647
	switch i(u(t) >> 24) {
	case 0, 2, 5, 7, 8, 9, 16, 17, 20, 23, 24, 30, 31, 32, 33, 35, 37, 38, 42, 43, 45, 46, 47, 48, 53, 54, 55:
		f = b
		e = c
		goto a
	case 1:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 6:
		goto A
	case 10, 11, 12, 21, 22, 27, 39, 49, 56, 57, 58:
		goto B
	case 13, 15, 18, 36:
		goto C
	default:
	case 19, 34, 41, 50, 51, 52:
		g = k
		goto b
	case 25, 26:
		goto D
	case 40:
		goto E
	case 44:
		goto F
	}
	Fn9185(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	T = 0
	if T < l {
		goto G
	}
	V = T
H:
	c = V
	goto w
u:
	S = R
	goto v
G:
	V = l
	goto H
c:
	b = q + 1
	l = r
	goto s
f:
	q = b
	r = 0
	goto c
a:
	ak = 2147483647
	if e == ak {
		g = ak
		goto b
	}
	q = f
	r = e
	goto c
k:
	f = o
	e = aj
	goto a
I:
	if 0 < c {
		f = b
		e = c
		goto a
	}
	q = b
	r = c
	goto c
J:
	f = A + 1
	e = c
	goto a
K:
	A = b
	K = b<<3 + 8
L:
	L = A + 1
	if A < -1 {
		goto g
	}
	if n <= L {
		goto g
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(aR+K)), 0, 8)))
	ai = i(u(base.I32_wrap_i64(ar)) >> 24)
	if ai == 48 {
		goto M
	}
	if ai != 38 {
		goto g
	}
M:
	if (ar^B)&16777215 == 0 {
		goto J
	}
g:
	if l2 != L {
		A = L
		K = K + 8
		goto L
	}
	f = C
	e = c
	goto a
D:
	ae = 0
	if b < -1 {
		o = ae
		goto l
	}
	af = b + 1
	if n <= af {
		o = ae
		goto l
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+af<<3)), 0, 4)))
	o = aN & 16777215
l:
	ag = b + 4
	if o == ag {
		aj = c
		goto k
	}
	ao = 0
	if b < -3 {
		N = ao
		goto m
	}
	ah = b + 3
	if n <= ah {
		N = ao
		goto m
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	ap = j(*U(p.Add(a, base.MemoryEA(m, v(u(aO+ah<<3)), 0, 4))))
	if ap == 4294967295 {
		g = k
		goto b
	}
	N = ap
m:
	aP = Fn59243(m, l0, ag, o+-1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto e
	}
	aq = base.I64_extend32_s(N)*base.I64_extend_i32_s(aP) + base.I64_extend_i32_s(c)
	if 2147483646 < aq {
		g = k
		goto b
	}
	aj = base.I32_wrap_i64(aq)
	goto k
E:
	H = b + 1
	ac = 0
	if b < -1 {
		z = ac
		goto n
	}
	if n <= H {
		z = ac
		goto n
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+H<<3)), 0, 4)))
	z = aL & 16777215
n:
	ad = 2147483647
	if u(c^ad) <= u(z) {
		g = ad
		goto b
	}
	f = H
	e = z + c
	goto a
z:
	G = b + 1
	aa = 0
	if b < -1 {
		y = aa
		goto o
	}
	if n <= G {
		y = aa
		goto o
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+G<<3)), 0, 4)))
	y = aJ & 16777215
o:
	ab = 2147483647
	if u(c^ab) <= u(y) {
		g = ab
		goto b
	}
	f = G
	e = y + c
	goto a
A:
	F = t & 16777215
	if F <= b {
		g = k
		goto b
	}
	if w <= F {
		goto I
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	Z = aG + F<<2
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if c <= aH {
		f = b
		e = c
		goto a
	}
	*I(p.Add(a, u(Z))) = c
	f = b
	e = c
	goto a
x:
	X = 0
	if b < -1 {
		q = b
		r = X
		goto c
	}
	Y = b + 1
	if w <= Y {
		q = b
		r = X
		goto c
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE+Y<<2)), 0, 4)))
	f = b
	e = aF
	goto a
C:
	E = t & 16777215
	if E < b {
		g = k
		goto b
	}
	if w <= E {
		goto f
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	W = aC + E<<2
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if c <= aD {
		goto f
	}
	*I(p.Add(a, u(W))) = c
	goto f
y:
	if c&-2 == 2147483646 {
		goto N
	}
	x = c + 1
O:
	if u(t&16777215) < 65537 {
		f = b
		e = x
		goto a
	}
	if x&-2 == 2147483646 {
		g = k
		goto b
	}
	f = b
	e = x + 1
	goto a
B:
	if 4294967293 <= u(c|-2147483648) {
		g = k
		goto b
	}
	f = b
	e = c + 2
	goto a
F:
	if b < l2 {
		goto K
	}
	f = b + 1
	e = c
	goto a
N:
	x = 2147483647
	goto O
}
func Fn60974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cF, c, Q, cG, cH, aZ, cI, cJ, cK, a0, e, cL, R, cM, cN, cO i
	var cP, cQ, S, cR, cS, a1, cT, T, cU, z, a2, V, a3, cV, W, a4 i
	var X, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, a5, c6, Y, c7, A i
	var a6, Z, a7, c8, aa, a8, ab, c9, da, db, dc, dd, de, a9, df, ac i
	var dg, C, ba, ad, bb, dh, ae, bc, af, di, dj, dk, bd, dl, dm, dn i
	var be, do, ag, dp, D, bf, ah, bg, dq, ai, bh, aj, dr, ds, dt, du i
	var dv, dw, bi, ak, dx, dy, dz, bj, dA, al, dB, E, bk, am, bl, dC i
	var an, bm, ao, dD, dE, dF, bn, dG, ap, dH, F, bo, aq, bp, dI, ar i
	var bq, as, dJ, dK, dL, dM, br, dN, at, dO, G, bs, au, bt, dP, av i
	var bu, aw, dQ, dR, dS, dT, bv, dU, ax, dV, K, bw, ay, bx, dW, az i
	var by, aA, dX, dY, dZ, bz, d0, aB, d1, L, bA, aC, bB, d2, aD, bC i
	var aE, d3, d4, d5, d6, d7, d8, d9, k i
	var bD, aF, ea, N, bE, bF, aG, d, aH, aI, n, bG, bH, bI, aJ, bJ j
	var bK, eb, o, bL, bM, bN, aK, bO, bP, q, bQ, bR, bS, aL, bT, bU j
	var f, bV, bW, bX, bY, bZ, b0, b1, r, b2, b3, b4, aM, b5, b6, ec j
	var ed, g, b7, b8, b9, ca, cb, cc, aN, ee, ef, eg, cd, O, ce, cf j
	var aO, aP, l, P, eh, s, cg, ch, ci, aQ, cj, ck, aR, t, cl, cm j
	var cn, aS, co, cp, aT, w, cq, cr, cs, aU, ct, cu, ei, aV, x, cv j
	var cw, cx, aW, cy, cz, aX, y, cA, cB, cC, aY, cD, cE j
	_, _, _, _, _, _, _, _, _ = cI, cM, cO, cY, c4, dd, dm, dx, d7
	cF = m.G0
	c = cF - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = 0
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	cG = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 528, 1))))
	if cG&1 != 0 {
		aZ = 20
		goto h
	}
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 544, 4)))
	aZ = cH + 1
h:
	if l2&4194304 != 0 {
		a0 = Q
		goto i
	}
	cI = Fn9419(m, 290686)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *I(p.Add(a, u(l1)))
	a0 = cK
i:
	e = l2 & 268435456
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(cL)), 8, 8)))
	if bD != 0 {
		goto j
	}
	R = 0
	if e == R {
		k = R
		goto b
	}
	cM = Fn9419(m, 136565)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	k = R
b:
	m.G0 = c + 176
	return k
a:
	return 0
j:
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(a0)), 88, 8)))
	if e == 0 {
		N = bD
		goto k
	}
	cO = Fn9414(m, 1555515, 0)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *I(p.Add(a, v(u(l1))+4))
	ea = *J(p.Add(a, base.MemoryEA(m, v(u(cQ)), 8, 8)))
	N = ea
k:
	bE = 0
	if N == bE {
		goto e
	}
	if aF == -1 {
		goto e
	}
	S = 1
	bF = 0
	aG = N
	d = aF
	aH = bF
	aI = bF
l:
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 18508, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 6288, 4)))
	if cS != 0 {
		k = S
		goto b
	}
	if e == 0 {
		goto m
	}
	a1 = c + 144
	cT = m.G0
	T = cT - 16
	m.G0 = T
	if -1 < d {
		n = d
		z = a1
		goto n
	}
	cU = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 1))) = b(cU)
	n = 0 - d
	z = c + 145
n:
	a2 = Fn65655(m, T+15, n)
	a = m.M
	V = z + a2
	if a2&1 != 0 {
		goto o
	}
	W = V
	bI = n
p:
	if u(W) <= u(z) {
		goto q
	}
	a4 = W
	aJ = bI
r:
	X = a4 + -2
	bJ = 100
	bK = base.I64_div_u_s(aJ, bJ)
	cW = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aJ-bK*bJ)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 2))) = h(cW)
	if u(z) < u(X) {
		a4 = X
		aJ = bK
		goto r
	}
q:
	cX = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(cX)
	m.G0 = T + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = c + 144
	cY = Fn9414(m, 169103, c+96)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
m:
	c0 = *I(p.Add(a, v(u(l1))+4))
	eb = *J(p.Add(a, base.MemoryEA(m, v(u(c0)), 40, 8)))
	if v(eb) <= v(d) {
		goto c
	}
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 292, 4)))
	c2 = Fn52216(m, c1, c+144, aZ, d, 4)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 == 0 {
		goto s
	}
	if e == 0 {
		goto t
	}
	c4 = Fn9417(m, 10)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
t:
	a5 = c + 144
	c6 = m.G0
	Y = c6 - 16
	m.G0 = Y
	if -1 < d {
		o = d
		A = a5
		goto u
	}
	c7 = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))) = b(c7)
	o = 0 - d
	A = c + 145
u:
	a6 = Fn65655(m, Y+15, o)
	a = m.M
	Z = A + a6
	if a6&1 != 0 {
		goto v
	}
	aa = Z
	bN = o
w:
	if u(aa) <= u(A) {
		goto x
	}
	a8 = aa
	aK = bN
y:
	ab = a8 + -2
	bO = 100
	bP = base.I64_div_u_s(aK, bO)
	c9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aK-bP*bO)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 2))) = h(c9)
	if u(A) < u(ab) {
		a8 = ab
		aK = bP
		goto y
	}
x:
	da = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(da)
	m.G0 = Y + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = c + 144
	Fn60820(m, l0, 187510, c+80)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	k = S
	goto b
c:
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	*I(p.Add(a, v(u(l0))+168)) = d6 | 1048576
	if e == 0 {
		goto z
	}
	d7 = Fn9417(m, 10)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
z:
	Fn60820(m, l0, 466670, 0)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	k = 1
	goto b
d:
	if e == 0 {
		goto A
	}
	dx = Fn9419(m, 9359890)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
A:
	dz = *I(p.Add(a, v(u(l1))+4))
	eh = *J(p.Add(a, base.MemoryEA(m, v(u(dz)), 16, 8)))
	if l == eh {
		goto B
	}
	bj = c + 112
	dA = m.G0
	al = dA - 16
	m.G0 = al
	if -1 < l {
		s = l
		E = bj
		goto C
	}
	dB = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 1))) = b(dB)
	s = 0 - l
	E = c + 113
C:
	bk = Fn65655(m, al+15, s)
	a = m.M
	am = E + bk
	if bk&1 != 0 {
		goto D
	}
	an = am
	ci = s
E:
	if u(an) <= u(E) {
		goto F
	}
	bm = an
	aQ = ci
G:
	ao = bm + -2
	cj = 100
	ck = base.I64_div_u_s(aQ, cj)
	dD = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aQ-ck*cj)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 2))) = h(dD)
	if u(E) < u(ao) {
		bm = ao
		aQ = ck
		goto G
	}
F:
	dE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))) = b(dE)
	m.G0 = al + 16
	dF = *I(p.Add(a, v(u(l1))+4))
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(dF)), 16, 8)))
	bn = c + 144
	dG = m.G0
	ap = dG - 16
	m.G0 = ap
	if -1 < aR {
		t = aR
		F = bn
		goto H
	}
	dH = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 1))) = b(dH)
	t = 0 - aR
	F = c + 145
H:
	bo = Fn65655(m, ap+15, t)
	a = m.M
	aq = F + bo
	if bo&1 != 0 {
		goto I
	}
	ar = aq
	cn = t
J:
	if u(ar) <= u(F) {
		goto K
	}
	bq = ar
	aS = cn
L:
	as = bq + -2
	co = 100
	cp = base.I64_div_u_s(aS, co)
	dJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aS-cp*co)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 2))) = h(dJ)
	if u(F) < u(as) {
		bq = as
		aS = cp
		goto L
	}
K:
	dK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))) = b(dK)
	m.G0 = ap + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = c + 144
	*I(p.Add(a, v(u(c))+32)) = c + 112
	Fn60823(m, l0, 184076, c+32)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
B:
	if ak == 0 {
		goto M
	}
	dM = *I(p.Add(a, v(u(l1))+4))
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(dM)), 8, 8)))
	br = c + 144
	dN = m.G0
	at = dN - 16
	m.G0 = at
	if -1 < aT {
		w = aT
		G = br
		goto N
	}
	dO = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 1))) = b(dO)
	w = 0 - aT
	G = c + 145
N:
	bs = Fn65655(m, at+15, w)
	a = m.M
	au = G + bs
	if bs&1 != 0 {
		goto O
	}
	av = au
	cs = w
P:
	if u(av) <= u(G) {
		goto Q
	}
	bu = av
	aU = cs
R:
	aw = bu + -2
	ct = 100
	cu = base.I64_div_u_s(aU, ct)
	dQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aU-cu*ct)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 2))) = h(dQ)
	if u(G) < u(aw) {
		bu = aw
		aU = cu
		goto R
	}
Q:
	dR = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))) = b(dR)
	m.G0 = at + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = c + 144
	Fn60820(m, l0, 290806, c)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto c
e:
	ak = base.B2i32(aF != -1)
	l = bE
	P = N
	goto d
o:
	a3 = V + -1
	bG = 10
	bH = base.I64_div_u_s(n, bG)
	cV = base.I32_wrap_i64(n-bH*bG) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 1))) = b(cV)
	W = a3
	bI = bH
	goto p
s:
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 1))))
	if dc == 0 {
		goto S
	}
	if e == 0 {
		goto T
	}
	dd = Fn9417(m, 10)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
T:
	a9 = c + 144
	df = m.G0
	ac = df - 16
	m.G0 = ac
	if -1 < d {
		q = d
		C = a9
		goto U
	}
	dg = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 1))) = b(dg)
	q = 0 - d
	C = c + 145
U:
	ba = Fn65655(m, ac+15, q)
	a = m.M
	ad = C + ba
	if ba&1 != 0 {
		goto V
	}
	ae = ad
	bS = q
W:
	if u(ae) <= u(C) {
		goto X
	}
	bc = ae
	aL = bS
Y:
	af = bc + -2
	bT = 100
	bU = base.I64_div_u_s(aL, bT)
	di = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aL-bU*bT)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 2))) = h(di)
	if u(C) < u(af) {
		bc = af
		aL = bU
		goto Y
	}
X:
	dj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))) = b(dj)
	m.G0 = ac + 16
	*I(p.Add(a, v(u(c))+64)) = c + 144
	Fn60820(m, l0, 481716, c+64)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto c
v:
	a7 = Z + -1
	bL = 10
	bM = base.I64_div_u_s(o, bL)
	c8 = base.I32_wrap_i64(o-bM*bL) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 1))) = b(c8)
	aa = a7
	bN = bM
	goto w
S:
	bd = *I(p.Add(a, u(l1)))
	dl = i(*B(p.Add(a, base.MemoryEA(m, v(u(bd)), 528, 1))))
	if dl&1 == 0 {
		goto Z
	}
	if aH == 0 {
		goto f
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 8)))
	bV = 56
	bW = 65280
	bX = 40
	bY = 16711680
	bZ = 24
	b0 = 4278190080
	b1 = 8
	if f<<(uint(bV)%64)|f&bW<<(uint(bX)%64)|(f&bY<<(uint(bZ)%64)|f&b0<<(uint(b1)%64))|(j(v(f)>>(uint(b1)%64))&b0|j(v(f)>>(uint(bZ)%64))&bY|(j(v(f)>>(uint(bX)%64))&bW|j(v(f)>>(uint(bV)%64)))) == aI {
		goto f
	}
	if e == 0 {
		goto aa
	}
	dm = Fn9417(m, 10)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
aa:
	be = c + 112
	do = m.G0
	ag = do - 16
	m.G0 = ag
	if -1 < d {
		r = d
		D = be
		goto ab
	}
	dp = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 1))) = b(dp)
	r = 0 - d
	D = c + 113
ab:
	bf = Fn65655(m, ag+15, r)
	a = m.M
	ah = D + bf
	if bf&1 != 0 {
		goto ac
	}
	ai = ah
	b4 = r
ad:
	if u(ai) <= u(D) {
		goto ae
	}
	bh = ai
	aM = b4
af:
	aj = bh + -2
	b5 = 100
	b6 = base.I64_div_u_s(aM, b5)
	dr = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aM-b6*b5)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 2))) = h(dr)
	if u(D) < u(aj) {
		bh = aj
		aM = b6
		goto af
	}
ae:
	ds = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))) = b(ds)
	m.G0 = ag + 16
	*I(p.Add(a, v(u(c))+48)) = c + 112
	Fn60820(m, l0, 316601, c+48)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto c
V:
	bb = ad + -1
	bQ = 10
	bR = base.I64_div_u_s(q, bQ)
	dh = base.I32_wrap_i64(q-bR*bQ) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 1))) = b(dh)
	ae = bb
	bS = bR
	goto W
g:
	cf = -1
	bi = base.B2i32(O != cf)
	aO = aG + cf
	aP = ce + aH
	if aG == 1 {
		ak = bi
		l = aP
		P = aO
		goto d
	}
	if O != -1 {
		aG = aO
		d = O
		aH = aP
		aI = cd
		goto l
	}
	ak = bi
	l = aP
	P = aO
	goto d
f:
	g = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 8)))
	b7 = 56
	b8 = 65280
	b9 = 40
	ca = 16711680
	cb = 24
	cc = 4278190080
	aN = 8
	ee = j(*B(p.Add(a, v(u(c))+146)))
	ef = j(*B(p.Add(a, v(u(c))+147)))
	eg = j(*B(p.Add(a, v(u(c))+145)))
	cd = d
	O = g<<(uint(b7)%64) | g&b8<<(uint(b9)%64) | (g&ca<<(uint(cb)%64) | g&cc<<(uint(aN)%64)) | (j(v(g)>>(uint(aN)%64))&cc | j(v(g)>>(uint(cb)%64))&ca | (j(v(g)>>(uint(b9)%64))&b8 | j(v(g)>>(uint(b7)%64))))
	ce = ee<<(uint(aN)%64) | ef | eg<<16
	goto g
Z:
	du = *I(p.Add(a, v(u(l0))+112))
	*I(p.Add(a, v(u(l0))+112)) = du + base.I32_wrap_i64(d)
	ec = Fn61158(m, bd, c+144|S)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = *I(p.Add(a, u(l1)))
	ed = j(*U(p.Add(a, base.MemoryEA(m, v(u(dw)), 272, 4))))
	cd = aI
	O = ec
	ce = ed
	goto g
ac:
	bg = ah + -1
	b2 = 10
	b3 = base.I64_div_u_s(r, b2)
	dq = base.I32_wrap_i64(r-b3*b2) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 1))) = b(dq)
	ai = bg
	b4 = b3
	goto ad
D:
	bl = am + -1
	cg = 10
	ch = base.I64_div_u_s(s, cg)
	dC = base.I32_wrap_i64(s-ch*cg) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 1))) = b(dC)
	an = bl
	ci = ch
	goto E
I:
	bp = aq + -1
	cl = 10
	cm = base.I64_div_u_s(t, cl)
	dI = base.I32_wrap_i64(t-cm*cl) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 1))) = b(dI)
	ar = bp
	cn = cm
	goto J
M:
	if base.B2i32(P == 0) == 0 {
		goto ag
	}
	k = 0
	goto b
O:
	bt = au + -1
	cq = 10
	cr = base.I64_div_u_s(w, cq)
	dP = base.I32_wrap_i64(w-cr*cq) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 1))) = b(dP)
	av = bt
	cs = cr
	goto P
ag:
	dT = *I(p.Add(a, v(u(l1))+4))
	ei = *J(p.Add(a, base.MemoryEA(m, v(u(dT)), 8, 8)))
	aV = ei - P
	bv = c + 112
	dU = m.G0
	ax = dU - 16
	m.G0 = ax
	if -1 < aV {
		x = aV
		K = bv
		goto ah
	}
	dV = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 1))) = b(dV)
	x = 0 - aV
	K = c + 113
ah:
	bw = Fn65655(m, ax+15, x)
	a = m.M
	ay = K + bw
	if bw&1 != 0 {
		goto ai
	}
	az = ay
	cx = x
aj:
	if u(az) <= u(K) {
		goto ak
	}
	by = az
	aW = cx
al:
	aA = by + -2
	cy = 100
	cz = base.I64_div_u_s(aW, cy)
	dX = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aW-cz*cy)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 2))) = h(dX)
	if u(K) < u(aA) {
		by = aA
		aW = cz
		goto al
	}
ak:
	dY = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))) = b(dY)
	m.G0 = ax + 16
	dZ = *I(p.Add(a, v(u(l1))+4))
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(dZ)), 8, 8)))
	bz = c + 144
	d0 = m.G0
	aB = d0 - 16
	m.G0 = aB
	if -1 < aX {
		y = aX
		L = bz
		goto am
	}
	d1 = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 1))) = b(d1)
	y = 0 - aX
	L = c + 145
am:
	bA = Fn65655(m, aB+15, y)
	a = m.M
	aC = L + bA
	if bA&1 != 0 {
		goto an
	}
	aD = aC
	cC = y
ao:
	if u(aD) <= u(L) {
		goto ap
	}
	bC = aD
	aY = cC
aq:
	aE = bC + -2
	cD = 100
	cE = base.I64_div_u_s(aY, cD)
	d3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aY-cE*cD)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 2))) = h(d3)
	if u(L) < u(aE) {
		bC = aE
		aY = cE
		goto aq
	}
ap:
	d4 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))) = b(d4)
	m.G0 = aB + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c + 144
	*I(p.Add(a, v(u(c))+16)) = c + 112
	Fn60820(m, l0, 184019, c+16)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto c
ai:
	bx = ay + -1
	cv = 10
	cw = base.I64_div_u_s(x, cv)
	dW = base.I32_wrap_i64(x-cw*cv) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 1))) = b(dW)
	az = bx
	cx = cw
	goto aj
an:
	bB = aC + -1
	cA = 10
	cB = base.I64_div_u_s(y, cA)
	d2 = base.I32_wrap_i64(y-cB*cA) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 1))) = b(d2)
	aD = bB
	cC = cB
	goto ao
}
func Fn63252(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, ac, A, B, ad, ae, af, ag, ah, C, d, ai, aj, ak, e, D i
	var al, am, an, ao, ap, aq, ar, as, f, E, g, at, au, av, h, F i
	var aw, ax, ay, az, aA, aB, aC, aD, j, G, k, aE, aF, aG, l, H i
	var aH, aI, aJ, aK, aL, aM, aN, aO, n, J, o, aP, aQ, aR, q, K i
	var aS, aT, aU, aV, aW, aX, aY, aZ, r, L, N, s, b, O, a0, a1 i
	var a2, a3, a4, P, Q, a5, a6, R, S, T, t, V, w, a7, a8, a9 i
	var x, W, ba, bb, bc, bd, be, bf, bg, bh, y, bi, X, bj, bk, bl i
	var bm, bn, bo, bp, Y, bq, Z, br, bs, bt, bu, bv, bw, bx, aa, ab i
	var by, z i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	*I(p.Add(a, v(u(l0))+72)) = c
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	*I(p.Add(a, v(u(l0))+76)) = ac
	if 8 < u(c) {
		goto c
	}
	A = c
d:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 4)))
	af = m.T0[ae].(func(*base.Module, i, i) i)(m, B, A)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af == 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(l0))+72))
	switch ah + -1 {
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
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	default:
	}
a:
	ab = 1
	*I(p.Add(a, v(u(l0))+76)) = ab
	by = *I(p.Add(a, v(u(l0))+72))
	z = by + ab
	*I(p.Add(a, v(u(l0))+72)) = z
	if u(z) < 9 {
		A = z
		goto d
	}
c:
	return 137
b:
	return 0
l:
	bq = *I(p.Add(a, v(u(l0))+76))
	if bq != 1 {
		goto a
	}
m:
	Z = *I(p.Add(a, v(u(l0))+88))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 16, 4)))
	bt = m.T0[bs].(func(*base.Module, i, i) i)(m, Z, 18700608)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	if bt == 0 {
		goto n
	}
	bv = *I(p.Add(a, v(u(l0))+72))
	*I(p.Add(a, v(u(l0))+80)) = bv
	bw = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, v(u(l0))+84)) = bw + 1
	Fn63249(m, l0, 18700608)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	return 0
k:
	bi = *I(p.Add(a, v(u(l0))+76))
	if bi != 1 {
		goto a
	}
o:
	X = *I(p.Add(a, v(u(l0))+88))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 16, 4)))
	bl = m.T0[bk].(func(*base.Module, i, i) i)(m, X, 18700416)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if bl == 0 {
		goto p
	}
	bn = *I(p.Add(a, v(u(l0))+72))
	*I(p.Add(a, v(u(l0))+80)) = bn
	bo = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, v(u(l0))+84)) = bo + 1
	Fn63248(m, l0, 18700416)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	return 0
j:
	V = *I(p.Add(a, v(u(l0))+76))
	if V == 0 {
		goto a
	}
	w = V
q:
	a7 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701420), 4)))))
	if u(a7) < u(w) {
		goto a
	}
	a8 = 0
	a9 = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	x = a9 + w*320 + -320
	if x == a8 {
		goto a
	}
	W = *I(p.Add(a, v(u(l0))+88))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 16, 4)))
	bc = m.T0[bb].(func(*base.Module, i, i) i)(m, W, x)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	if bc == 0 {
		goto r
	}
	be = *I(p.Add(a, v(u(l0))+72))
	*I(p.Add(a, v(u(l0))+80)) = be
	bf = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, v(u(l0))+84)) = bf + 1
	Fn63247(m, l0, x)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	return 0
i:
	L = *I(p.Add(a, v(u(l0))+76))
	if L == 2 {
		goto s
	}
	N = 0
t:
	if L == 1 {
		goto u
	}
	s = N
v:
	if s == 0 {
		goto a
	}
	b = s
w:
	O = *I(p.Add(a, v(u(l0))+88))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 16, 4)))
	a2 = m.T0[a1].(func(*base.Module, i, i) i)(m, O, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if a2 == 0 {
		goto x
	}
	a4 = *I(p.Add(a, v(u(l0))+72))
	*I(p.Add(a, v(u(l0))+80)) = a4
	P = *I(p.Add(a, v(u(l0))+76))
	Q = 1
	*I(p.Add(a, v(u(l0))+84)) = P + Q
	if P != Q {
		goto y
	}
	Fn63245(m, l0, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	return 0
h:
	J = *I(p.Add(a, v(u(l0))+76))
	if J == 0 {
		goto a
	}
	o = J
z:
	aP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701396), 4)))))
	if u(aP) < u(o) {
		goto a
	}
	aQ = 0
	aR = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	q = aR + o*320 + -320
	if q == aQ {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+88))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 16, 4)))
	aU = m.T0[aT].(func(*base.Module, i, i) i)(m, K, q)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if aU == 0 {
		goto A
	}
	aW = *I(p.Add(a, v(u(l0))+72))
	*I(p.Add(a, v(u(l0))+80)) = aW
	aX = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, v(u(l0))+84)) = aX + 1
	Fn63244(m, l0, q)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	return 0
g:
	G = *I(p.Add(a, v(u(l0))+76))
	if G == 0 {
		goto a
	}
	k = G
B:
	aE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701368), 4)))))
	if u(aE) < u(k) {
		goto a
	}
	aF = 0
	aG = *I(p.Add(a, base.MemoryEA(m, 0, 18699172, 4)))
	l = aG + k<<8 + -256
	if l == aF {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+88))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 16, 4)))
	aJ = m.T0[aI].(func(*base.Module, i, i) i)(m, H, l)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if aJ == 0 {
		goto C
	}
	aL = *I(p.Add(a, v(u(l0))+72))
	*I(p.Add(a, v(u(l0))+80)) = aL
	aM = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, v(u(l0))+84)) = aM + 1
	Fn63243(m, l0, l)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	return 0
f:
	E = *I(p.Add(a, v(u(l0))+76))
	if E == 0 {
		goto a
	}
	g = E
D:
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701360), 4)))))
	if u(at) < u(g) {
		goto a
	}
	au = 0
	av = *I(p.Add(a, base.MemoryEA(m, 0, 18699168, 4)))
	h = av + g<<8 + -256
	if h == au {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+88))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 16, 4)))
	ay = m.T0[ax].(func(*base.Module, i, i) i)(m, F, h)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay == 0 {
		goto E
	}
	aA = *I(p.Add(a, v(u(l0))+72))
	*I(p.Add(a, v(u(l0))+80)) = aA
	aB = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, v(u(l0))+84)) = aB + 1
	Fn63242(m, l0, h)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	return 0
e:
	C = *I(p.Add(a, v(u(l0))+76))
	if C == 0 {
		goto a
	}
	d = C
F:
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701352), 4)))))
	if u(ai) < u(d) {
		goto a
	}
	aj = 0
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 18699164, 4)))
	e = ak + d<<8 + -256
	if e == aj {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+88))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 16, 4)))
	an = m.T0[am].(func(*base.Module, i, i) i)(m, D, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an == 0 {
		goto G
	}
	ap = *I(p.Add(a, v(u(l0))+72))
	*I(p.Add(a, v(u(l0))+80)) = ap
	aq = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, v(u(l0))+84)) = aq + 1
	Fn63241(m, l0, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	return 0
G:
	as = *I(p.Add(a, v(u(l0))+76))
	f = as + 1
	*I(p.Add(a, v(u(l0))+76)) = f
	if f != 0 {
		d = f
		goto F
	}
	goto a
E:
	aD = *I(p.Add(a, v(u(l0))+76))
	j = aD + 1
	*I(p.Add(a, v(u(l0))+76)) = j
	if j != 0 {
		g = j
		goto D
	}
	goto a
C:
	aO = *I(p.Add(a, v(u(l0))+76))
	n = aO + 1
	*I(p.Add(a, v(u(l0))+76)) = n
	if n != 0 {
		k = n
		goto B
	}
	goto a
A:
	aZ = *I(p.Add(a, v(u(l0))+76))
	r = aZ + 1
	*I(p.Add(a, v(u(l0))+76)) = r
	if r != 0 {
		o = r
		goto z
	}
	goto a
s:
	N = 18700224
	goto t
u:
	s = 18700032
	goto v
x:
	R = *I(p.Add(a, v(u(l0))+76))
	S = R + 1
	*I(p.Add(a, v(u(l0))+76)) = S
	if S == 2 {
		goto H
	}
	T = 0
I:
	if R != 0 {
		goto J
	}
	t = 18700032
K:
	if t != 0 {
		b = t
		goto w
	}
	goto a
y:
	Fn63246(m, l0, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	return 0
H:
	T = 18700224
	goto I
J:
	t = T
	goto K
r:
	bh = *I(p.Add(a, v(u(l0))+76))
	y = bh + 1
	*I(p.Add(a, v(u(l0))+76)) = y
	if y != 0 {
		w = y
		goto q
	}
	goto a
p:
	Y = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, v(u(l0))+76)) = Y + 1
	if Y == 0 {
		goto o
	}
	goto a
n:
	aa = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, v(u(l0))+76)) = aa + 1
	if aa == 0 {
		goto m
	}
	goto a
	goto a
}
func Fn64384(m *base.Module, l0 int32) {
	a := m.M
	var an, b, ao, C, n, o, ap, D, E, e, aq, ar, as, F, G, H i
	var K, L, at, au, av, N, aw, ax, O, ay, az, aA, aB, c, aC, aD i
	var q, aE, aF, aG, aH, f, aI, P, aJ, Q, aK, aL, aM, aN, aO, d i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, R, T, W, X, Y, aY, Z i
	var aa, ab, ac, ad, aZ, a0, r, ae, a1, s, af, a2, t, ag, a3, w i
	var x, a4, a5, a6, y, z, A, B, a7, a8, a9, ba, bb, bc, bd, be i
	var bf, bg, bh, bi, bj, bk, ah, g, h, ai, aj, bl, bm, ak, bn, l i
	var al, bo, bp, bq, br, am i
	var bs, bt, bu, bv, bw, bx j
	_, _, _, _, _, _, _, _ = aI, aM, aV, a8, bh, bj, bm, bp
	an = m.G0
	b = an - 192
	m.G0 = b
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9264, 4)))
	if ao == 0 {
		goto d
	}
	C = *I(p.Add(a, v(u(l0))+v(k[89])))
	n = C & 16383 * 192
	o = n + 18744852
	Fn8046(m, o)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = D
	*J(p.Add(a, v(u(b))+160)) = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 18744840, 4)))
	if E == D {
		goto g
	}
	e = E
h:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 172, 4)))
	if aq != C {
		goto i
	}
	Fn15182(m, b+160, e+8)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto j
	}
i:
	N = *I(p.Add(a, u(e)))
	if N != 0 {
		e = N
		goto h
	}
g:
	Fn8047(m, o)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto k
	}
	O = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	aA = *I(p.Add(a, v(u(b))+164))
	aB = *I(p.Add(a, v(u(b))+160))
	c = aB
l:
	if c == aA {
		goto m
	}
	Fn64385(m, n+18744832, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	aD = *I(p.Add(a, v(u(l0))+v(k[90])))
	*I(p.Add(a, v(u(l0))+v(k[90]))) = aD + -1
	q = Fn15194(m, b+12)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	aF = Fn9639(m, b+20, 1540529, 63)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	aI = base.B2i32(f < 0)
	if f < 0 {
		goto n
	}
	P = c
o:
	aJ = *I(p.Add(a, v(u(c))+4))
	if f < 0 {
		goto p
	}
	Q = f
q:
	aK = Fn9639(m, aF, P, Q)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	aM = Fn9639(m, aK, 1242832, 105)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	Fn15195(m, b, b+24, b+172)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	d = Fn9626(m, b+172)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto r
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = 0
	ae = Fn64572(m, a0, 1, r, r)
	a = m.M
	if ae == r {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = 1
s:
	a1 = *I(p.Add(a, u(d)))
	s = 0
	af = Fn64572(m, a1, 65536, s, s)
	a = m.M
	if af == s {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = 1
t:
	a2 = *I(p.Add(a, u(d)))
	t = 0
	ag = Fn64572(m, a2, 2, t, t)
	a = m.M
	if ag == t {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8))) = 15147
u:
	a3 = *I(p.Add(a, u(d)))
	w = 0
	x = Fn64572(m, a3, 512, w, w)
	a = m.M
	if x == w {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = 9
	*I(p.Add(a, u(x))) = 413300
v:
	a4 = *I(p.Add(a, u(b)))
	a5 = i(*S(p.Add(a, v(u(b))+11)))
	a6 = *I(p.Add(a, u(d)))
	y = 0
	z = Fn64572(m, a6, 524288, y, y)
	a = m.M
	if z == y {
		goto w
	}
	if a5 < 0 {
		goto x
	}
	A = b
y:
	if A != 0 {
		goto z
	}
	B = 9359917
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = B
	a7 = Fn9478(m, B)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = a7
w:
	a8 = Fn9629(m, d)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < ba {
		goto B
	}
	bb = *I(p.Add(a, u(b)))
	bc = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, bb, bc&2147483647)
	a = m.M
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = O
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(O+-12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+bd)), 0, 4))) = az
	*I(p.Add(a, v(u(b))+24)) = 9686584
	*I(p.Add(a, v(u(b))+20)) = ay
	be = i(*S(p.Add(a, v(u(b))+67)))
	if -1 < be {
		goto C
	}
	bf = *I(p.Add(a, v(u(b))+56))
	bg = *I(p.Add(a, v(u(b))+64))
	Fn9018(m, bf, bg&2147483647)
	a = m.M
C:
	*I(p.Add(a, v(u(b))+24)) = 9686480
	bh = Fn8423(m, b+28)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = Fn8075(m, b+76)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	c = c + 12
	goto l
d:
	ah = *I(p.Add(a, v(u(l0))+v(k[89])))
	g = ah & 16383 << 6
	bw = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, g, i(22939136), 8)))))
	if bw != base.I64_extend_i32_u(ah) {
		goto D
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 21890560, 4)))
	if h == 0 {
		goto E
	}
	am = g + i(k[91])
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	switch ai {
	case 0:
		goto F
	case 1:
		aj = 23987712
		goto e
	default:
		l = h
		al = ai
	}
G:
	switch al {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = 0
E:
	bx = -1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, g+22939136, i(0), 8))), v(bx))
D:
	m.G0 = b + 192
	return
a:
	return
j:
	as = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 160
	F = b + 12
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if H == 0 {
		goto J
	}
	Fn14958(m, G, H)
	a = m.M
	K = *I(p.Add(a, u(F)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	Fn9018(m, L, at-L)
	a = m.M
J:
	Fn8047(m, o)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		{
			m.ExcTag = u(as)
			m.ExcVals[0] = v(bs)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*I(p.Add(a, v(u(b))+12)) = b + 160
	Z = b + 12
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if ab == 0 {
		goto K
	}
	Fn14958(m, aa, ab)
	a = m.M
	ac = *I(p.Add(a, u(Z)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	Fn9018(m, ad, aZ-ad)
	a = m.M
K:
	goto d
c:
	aX = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 188, 4))) = b + 160
	R = b + 188
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if W == 0 {
		goto L
	}
	Fn14958(m, T, W)
	a = m.M
	X = *I(p.Add(a, u(R)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	Fn9018(m, Y, aY-Y)
	a = m.M
L:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	goto a
b:
	aU = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aV = Fn15197(m, q)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
	goto c
n:
	P = aH
	goto o
p:
	Q = aJ
	goto q
r:
	aQ = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < aR {
		goto M
	}
	aS = *I(p.Add(a, u(b)))
	aT = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, aS, aT&2147483647)
	a = m.M
M:
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(bt)
		m.ExcPending = 1
	}
	goto b
x:
	A = a4
	goto y
z:
	B = A
	goto A
e:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	bm = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, aj, i(0), 4))), base.Ui32(bl)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	l = ak
	al = bn
	goto G
F:
	aj = 23987716
	goto e
I:
	Fn9058(m, l)
	a = m.M
	goto f
H:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	bp = Fn7885(m, l, bo)
	a = m.M
	bq = m.ExcPending
	if bq == 0 {
		goto f
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
