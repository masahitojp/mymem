package p169

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p168"
	"sync/atomic"
	p "unsafe"
)

func Fn1666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aH, aI, aJ, aK, V, aL, aM, aN, aO, W, aP, aQ, X, aR, aS, aT i
	var aU, aV, l, A, r, aW, Y, Z, aa, x, n, C, D, ab, aX, E i
	var aY, aZ, a0, ac, ad, a1, a2, a3, y, F, a4, a5, a6, ae, af, a7 i
	var a8, ag, a9, ba, bb, ah, bc, z, bd, ai, be, bf, b, g, c, h i
	var o, q, aj, bg, bh, bi, bj, bk, bl, ak, bm, bn, al, am, an, s i
	var ao, ap, bo, bp, aq, bq, br, bs, bt, bu, bv, ar, bw, bx, by, bz i
	var G, bA, bB, t, f, w, as, at, H, bC, au, bD, bE, J, bF, bG i
	var av, bH, bI, bJ, bK, K, bL, bM, aw, L, N, O, P, k, e, d i
	var Q, R, bN, ax, ay, bO, az, bP, S, aA, aB, aC, T, U, bQ, bR i
	var aD i
	var aE, aF, aG j
	_ = aX
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if aH&4 != 0 {
		goto m
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	if aI&4 == 0 {
		goto n
	}
m:
	Fn2571(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn2573(m, 524431, 1187, 442038)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	V = 0
	Fn2574(m, 3, 786689, V, V)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	return 0
n:
	aM = *I(p.Add(a, v(u(l3))+4))
	if 1 <= aM {
		goto o
	}
	W = 0
p:
	if W != 0 {
		goto q
	}
	Fn2571(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn2573(m, 524431, 1195, 442038)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	X = 0
	Fn2574(m, 3, 102, X, X)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		return 0
	}
a:
	return 0
q:
	aS = *I(p.Add(a, v(u(l3))+4))
	if aS != 1 {
		l = l1
		goto r
	}
	aT = *I(p.Add(a, u(l3)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	aV = base.I32_rem_u_s(l1, aU)
	l = aV
r:
	A = *I(p.Add(a, v(u(l2))+4))
	r = A + -1
	aW = i(*B(p.Add(a, v(u(l2))+16)))
	if aW&4 == 0 {
		goto s
	}
	Y = *I(p.Add(a, v(u(l2))+8))
	Z = 0
	if Z < Y {
		goto t
	}
	aa = Z
u:
	x = 0
	n = x
	C = x
	D = x
	ab = x
v:
	if aa == n {
		goto w
	}
	aX = base.B2i32(r == n)
	if r == n {
		goto x
	}
	E = ab
y:
	aY = *I(p.Add(a, u(l2)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY+C)), 0, 4)))
	a0 = Fn1357(m, aZ)
	a = m.M
	if r == n {
		goto z
	}
	ac = 0
A:
	n = n + 1
	C = C + 4
	D = (E^-1)&32 + D + ac
	ab = E
	goto v
o:
	aN = *I(p.Add(a, u(l3)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	W = aO & 1
	goto p
B:
	if l != 0 {
		goto C
	}
	ag = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = ag
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = ag
	return 1
d:
	if y != 0 {
		goto B
	}
	F = 1
	a4 = *I(p.Add(a, v(u(l3))+4))
	if a4 != F {
		goto D
	}
	a5 = *I(p.Add(a, u(l3)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	if a6 == F {
		ae = F
		goto E
	}
D:
	ae = 0
E:
	if ae == 0 {
		goto F
	}
	af = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = af
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = af
	return 1
s:
	if A != 0 {
		goto G
	}
	y = 0
	goto d
t:
	aa = Y
	goto u
w:
	if A != 0 {
		goto H
	}
	ad = 0
I:
	y = ad
	goto d
x:
	E = -1
	goto y
z:
	ac = a0
	goto A
H:
	ad = D
	goto I
G:
	a1 = *I(p.Add(a, u(l2)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1+r<<2)), 0, 4)))
	a3 = Fn1357(m, a2)
	a = m.M
	y = a3 + r<<5
	goto d
F:
	a7 = Fn1373(m, l0, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	return a7
C:
	Fn1421(m, l4)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = Fn1423(m, l4)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ah = Fn1423(m, l4)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if ah != 0 {
		goto J
	}
	k = 0
c:
	e = k
	d = 0
b:
	if l5 != 0 {
		ax = d
		goto K
	}
	Q = e
	R = d
f:
	Fn1463(m, Q)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ax = R
K:
	if l4 == 0 {
		goto g
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	if ay == 0 {
		goto L
	}
	*I(p.Add(a, v(u(l4))+36)) = ay + -1
M:
	return ax
J:
	if l5 != 0 {
		b = l5
		goto h
	}
	z = Fn1461(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if z != 0 {
		goto N
	}
	ai = 0
	Q = ai
	R = ai
	goto f
h:
	g = l
	c = ba
	h = ah
	o = 1
	q = y + -2
O:
	if q < 0 {
		goto P
	}
	aE = base.I64_extend_i32_u(g)
	aF = aE * aE
	if base.I32_wrap_i64(j(v(aF)>>32)) == 0 {
		goto Q
	}
	if o == 0 {
		goto R
	}
	aj = 0
	bg = Fn1373(m, c, g)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		e = b
		d = aj
		goto b
	}
	bi = Fn1408(m, c, c, b, l4)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		e = b
		d = aj
		goto b
	}
	am = 1
S:
	an = am
	s = c
	ao = h
T:
	ap = 0
	bo = Fn1455(m, s, s, s, b, l4)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		e = b
		d = ap
		goto b
	}
	t = an
	f = s
	w = ao
	as = ap
	at = 1
U:
	H = 0
	if q < H {
		J = H
		goto i
	}
	bC = *I(p.Add(a, v(u(l2))+4))
	au = i(u(q) >> 5)
	if bC <= au {
		J = H
		goto i
	}
	bD = *I(p.Add(a, u(l2)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD+au<<2)), 0, 4)))
	J = i(u(bE)>>(uint(q)%32)) & 1
i:
	if J == 0 {
		aw = t
		goto V
	}
	aG = base.I64_extend_i32_u(l) * base.I64_extend_i32_u(t)
	if base.I32_wrap_i64(j(v(aG)>>32)) != 0 {
		goto W
	}
	aw = base.I32_wrap_i64(aG)
V:
	L = aw
	N = f
	O = w
	P = as
j:
	g = L
	c = N
	h = O
	o = P
	q = q + -1
	goto O
N:
	be = Fn1464(m, z, l3, l4)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		b = z
		goto h
	}
	Q = z
	R = 0
	goto f
k:
	e = b
	d = 1
	goto b
e:
	bA = Fn1458(m, l0, G, b, l4)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		k = b
		goto c
	}
	goto k
X:
	t = al
	f = c
	w = h
	as = o
	at = 0
	goto U
P:
	if g == 1 {
		goto Y
	}
	if o == 0 {
		goto Z
	}
	aq = 0
	bq = Fn1373(m, c, g)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		e = b
		d = aq
		goto b
	}
	bs = Fn1408(m, c, c, b, l4)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		e = b
		d = aq
		goto b
	}
	G = c
	goto e
Q:
	al = base.I32_wrap_i64(aF)
	if o != 0 {
		goto X
	}
	am = al
	goto S
R:
	bk = Fn1487(m, c, g)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		k = b
		goto c
	}
	ak = 0
	bm = Fn1434(m, ak, h, c, l3, l4)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		e = b
		d = ak
		goto b
	}
	an = 1
	s = h
	ao = c
	goto T
Y:
	if o == 0 {
		G = c
		goto e
	}
	by = Fn1373(m, l0, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		k = b
		goto c
	}
	goto k
Z:
	bu = Fn1487(m, c, g)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		k = b
		goto c
	}
	ar = 0
	bw = Fn1434(m, ar, h, c, l3, l4)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != 0 {
		G = h
		goto e
	}
	e = b
	d = ar
	goto b
W:
	if at != 0 {
		goto aa
	}
	bF = Fn1373(m, f, t)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		k = b
		goto c
	}
	av = 0
	bH = Fn1408(m, f, f, b, l4)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		L = l
		N = f
		O = w
		P = av
		goto j
	}
	e = b
	d = av
	goto b
aa:
	bJ = Fn1487(m, f, t)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		k = b
		goto c
	}
	K = 0
	bL = Fn1434(m, K, w, f, l3, l4)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		e = b
		d = K
		goto b
	}
	L = l
	N = w
	O = f
	P = K
	goto j
g:
	goto M
L:
	bO = *I(p.Add(a, v(u(l4))+24))
	az = bO + -1
	*I(p.Add(a, v(u(l4))+24)) = az
	bP = *I(p.Add(a, v(u(l4))+20))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(bP+az<<2)), 0, 4)))
	aA = *I(p.Add(a, v(u(l4))+32))
	if u(aA) <= u(S) {
		goto l
	}
	aB = *I(p.Add(a, v(u(l4))+12))
	aC = S - aA
	*I(p.Add(a, v(u(l4))+12)) = aB + aC
	T = aC
	U = (aB + -1) & 15
ab:
	if T == 0 {
		goto l
	}
	if U != 0 {
		goto ac
	}
	bQ = *I(p.Add(a, v(u(l4))+4))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 320, 4)))
	*I(p.Add(a, v(u(l4))+4)) = bR
	aD = 15
ad:
	T = T + 1
	U = aD
	goto ab
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 40, 4))) = 0
	*I(p.Add(a, v(u(l4))+32)) = S
	goto g
ac:
	aD = U + -1
	goto ad
}
func Fn1934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, c, F, aq, bh, bi, bj, bk, ar, as, at, bl, bm, bn, bo, au i
	var G, H, J, bp, av, b, aw, w, K, ax, x, y, ay, az, L, N i
	var aA, O, e, f, g, z, P, aB, A, o, aC, aD, aE, aF, aG, aH i
	var aI, aJ, aK, Q, aL, R, aM, S, aN, T, aO, V, aP, W, h, k i
	var l, X, aQ, q, aR, Y, Z, aa, ab, aS, ac, ad, aT, bq, br, aU i
	var ae, af, ag, bs, aV, B, bt, C, ah, bu, ai, aW, bv, r i
	var aX, aY, aj, bw, aZ, a0, a1, D, s, a2, a3, a4, ak, bx, d, n j
	var a5, al, am, by, a6, t, bz, a7, bA, a8, bB, a9, bC, ba, bD, an j
	var ao, ap, bE, bF, bb, bG, bH, bc, bI, bJ, E, bd, bK, bL, be, bM j
	var bN, bf j
	bg = m.G0
	c = bg - 64
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if bh != 0 {
		goto e
	}
	bi = Fn1388(m, l1, 9417896)
	a = m.M
	if bi < 0 {
		goto f
	}
e:
	bj = Fn1440(m, l0, l1, 9417544, l3)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	r = bj
b:
	m.G0 = c + 64
	return r
f:
	ar = Fn1388(m, 9417544, l1)
	a = m.M
	if ar != 0 {
		goto g
	}
	as = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = as
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = as
h:
	r = 1
	goto b
a:
	return 0
g:
	at = 1
	if ar < at {
		goto i
	}
	if l0 == l1 {
		r = at
		goto b
	}
	bl = Fn1369(m, l0, l1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	r = base.B2i32(bl != 0)
	goto b
i:
	if l0 == l1 {
		b = F
		goto d
	}
	bn = Fn1370(m, l0, 8)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		goto j
	}
	r = 0
	goto b
d:
	aw = 8
	if aw < aq {
		goto k
	}
	w = aw
l:
	K = w + -8
	ax = 0
	x = ax
	y = ax
m:
	if K != x {
		goto n
	}
	ay = 8
	if u(K) < u(ay) {
		goto o
	}
	az = ay
p:
	L = az + w + -16
	N = w<<2 + (c + 32) + -32
q:
	if x == L {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 0
	L = L + 1
	N = N + 4
	goto q
j:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	G = au
	H = F
	J = 8
s:
	if J != 0 {
		bp = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = bp
		av = 4
		G = G + av
		H = H + av
		J = J + -1
		goto s
	}
	b = au
	goto d
k:
	w = aq
	goto l
n:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(F+32+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32+y)), 0, 4))) = bv
	x = x + 1
	y = y + 4
	goto m
o:
	az = K
	goto p
r:
	aX = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))))
	aY = j(*U(p.Add(a, v(u(c))+32)))
	aj = aX + aY
	bw = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))))
	aZ = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))))
	a0 = j(*U(p.Add(a, v(u(c))+44)))
	a1 = aZ + a0
	D = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))))
	s = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))))
	a2 = aj + bw - (a1 + D + s)
	*U(p.Add(a, u(b))) = u(a2)
	a3 = j(*U(p.Add(a, v(u(c))+40)))
	a4 = aX + a3
	ak = D + aZ
	bx = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))))
	d = 32
	n = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))))
	a5 = a4 - (s + ak) + bx + a2>>(uint(d)%64) - n
	*U(p.Add(a, v(u(b))+4)) = u(a5)
	al = a3 + a0
	am = s + D
	by = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))))
	a6 = al - (n + am) + by + a5>>(uint(d)%64)
	*U(p.Add(a, v(u(b))+8)) = u(a6)
	t = 1
	bz = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))))
	a7 = D + a1<<(uint(t)%64) - (aj + n) + bz + a6>>(uint(d)%64)
	*U(p.Add(a, v(u(b))+12)) = u(a7)
	bA = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))))
	a8 = s + ak<<(uint(t)%64) - a4 + bA + a7>>(uint(d)%64)
	*U(p.Add(a, v(u(b))+16)) = u(a8)
	bB = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))))
	a9 = n + am<<(uint(t)%64) - al + bB + a8>>(uint(d)%64)
	*U(p.Add(a, v(u(b))+20)) = u(a9)
	bC = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))))
	ba = am - aj + (n+s)<<(uint(t)%64) + bC + a9>>(uint(d)%64)
	*U(p.Add(a, v(u(b))+24)) = u(ba)
	bD = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))))
	an = n + aY - (ak + al) + n<<(uint(t)%64) + bD + ba>>(uint(d)%64)
	*U(p.Add(a, v(u(b))+28)) = u(an)
	aA = 1
	O = base.I32_wrap_i64(j(v(an) >> (uint(d) % 64)))
	if O < aA {
		goto t
	}
	e = b
	f = b
	g = O<<5 + 9417952
	z = 0
	P = 8
u:
	if 3 < u(P) {
		goto v
	}
	aB = 0
	A = z
	o = aB
w:
	if aB == o {
		goto x
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(f+o)), 0, 4)))
	aD = aC - A
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(g+o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+o)), 0, 4))) = aD - aE
	A = base.B2i32(u(aD) < u(aE)) + base.B2i32(u(aC) < u(A))
	o = o + 4
	goto w
c:
	if ac != 0 {
		goto y
	}
	aT = c
z:
	bq = m.T0[ad].(func(*base.Module, i, i, i, i) i)(m, c, b, 9417984, 8)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		goto A
	}
	aU = c
B:
	ae = b
	af = aU
	ag = 8
C:
	if ag == 0 {
		goto D
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = bs
	aV = 4
	ae = ae + aV
	af = af + aV
	ag = ag + -1
	goto C
t:
	if -1 < an {
		ac = aA
		ad = 574
		goto c
	}
	h = b
	k = b
	l = (O^-1)<<5 + 9417984
	ao = 0
	X = 8
E:
	if 3 < u(X) {
		goto F
	}
	aQ = 0
	ap = ao
	q = aQ
G:
	if aQ == q {
		goto H
	}
	bE = j(*U(p.Add(a, base.MemoryEA(m, v(u(k+q)), 0, 4))))
	bF = j(*U(p.Add(a, base.MemoryEA(m, v(u(l+q)), 0, 4))))
	bb = ap + bE + bF
	*U(p.Add(a, base.MemoryEA(m, v(u(h+q)), 0, 4))) = u(bb)
	ap = j(v(bb) >> 32)
	q = q + 4
	goto G
x:
	ac = A
	ad = 574
	goto c
v:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aG = aF - z
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aG - aH
	if u(aF) < u(z) {
		goto I
	}
	aI = 0
J:
	aJ = 4
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f+aJ)), 0, 4)))
	Q = aI - base.B2i32(u(aG) < u(aH)) + aK
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(g+aJ)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4))) = Q - aL
	R = 8
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(f+R)), 0, 4)))
	S = aM - base.B2i32(u(Q) < u(aL)) - base.B2i32(u(aK) < u(Q))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(g+R)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+R)), 0, 4))) = S - aN
	T = 12
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(f+T)), 0, 4)))
	V = aO - base.B2i32(u(S) < u(aN)) - base.B2i32(u(aM) < u(S))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(g+T)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+T)), 0, 4))) = V - aP
	W = 16
	e = e + W
	f = f + W
	g = g + W
	z = base.B2i32(u(aO) < u(V)) + base.B2i32(u(V) < u(aP))
	P = P + -4
	goto u
I:
	aI = -1
	goto J
K:
	if aR != 0 {
		goto L
	}
	aS = 575
M:
	ac = aR
	ad = aS
	goto c
F:
	bG = j(*U(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))))
	bH = j(*U(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))))
	bc = ao + bG + bH
	*U(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = u(bc)
	Y = 4
	bI = j(*U(p.Add(a, base.MemoryEA(m, v(u(l+Y)), 0, 4))))
	bJ = j(*U(p.Add(a, base.MemoryEA(m, v(u(k+Y)), 0, 4))))
	E = 32
	bd = bI + bJ + j(v(bc)>>(uint(E)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(h+Y)), 0, 4))) = u(bd)
	Z = 8
	bK = j(*U(p.Add(a, base.MemoryEA(m, v(u(l+Z)), 0, 4))))
	bL = j(*U(p.Add(a, base.MemoryEA(m, v(u(k+Z)), 0, 4))))
	be = bK + bL + j(v(bd)>>(uint(E)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(h+Z)), 0, 4))) = u(be)
	aa = 12
	bM = j(*U(p.Add(a, base.MemoryEA(m, v(u(l+aa)), 0, 4))))
	bN = j(*U(p.Add(a, base.MemoryEA(m, v(u(k+aa)), 0, 4))))
	bf = bM + bN + j(v(be)>>(uint(E)%64))
	*U(p.Add(a, base.MemoryEA(m, v(u(h+aa)), 0, 4))) = u(bf)
	ab = 16
	h = h + ab
	k = k + ab
	l = l + ab
	ao = j(v(bf) >> (uint(E) % 64))
	X = X + -4
	goto E
H:
	aR = base.I32_wrap_i64(ap)
	goto K
L:
	aS = 574
	goto M
y:
	aT = b
	goto z
A:
	aU = aT
	goto B
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 8
	B = *I(p.Add(a, v(u(l0))+4))
	if B < 1 {
		aW = B
		goto N
	}
	bt = *I(p.Add(a, u(l0)))
	C = B
	ah = B<<2 + bt + -4
O:
	if 1 <= C {
		goto P
	}
	ai = 0
Q:
	*I(p.Add(a, v(u(l0))+4)) = ai
	aW = ai
N:
	if aW != 0 {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
R:
	goto h
P:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if bu != 0 {
		ai = C
		goto Q
	}
	C = C + -1
	ah = ah + -4
	goto O
}
func Fn2415(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, c, X, r, Y, s, Z, H, A, aa, ab, ac, x, K, L, N i
	var O, t, ad, B, w, f, d, g, ae, P, C, af, ag, ah, k, y i
	var Q, R, l, ai, aj, ak, h, al, am, an, ao, ap, S, aq, ar, D i
	var as, at, b, au, av, aw, ax, ay, az, aA, T, aB, E, aC, aD, aE i
	var aF, aG, aH, aI, aJ, aK, aL, U, aM, aN, aO, aP, aQ, n, o, q i
	var aR, aS, F, aT, aU, aV, G, aW, e, aX, aY, aZ, a0, V, a1, a2 i
	var z i
	var a3 j
	_, _ = aP, a1
	W = m.G0
	c = W - 16
	m.G0 = c
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = Fn1530(m, l1, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if r == 0 {
		goto m
	}
	s = 0
n:
	if r != 0 {
		goto o
	}
	H = -1
p:
	if H <= s {
		z = 1
		goto d
	}
	A = 0
	if r == A {
		x = A
		goto e
	}
	if s < 0 {
		x = A
		goto e
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if aa <= s {
		x = 0
		goto e
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+s<<2)), 0, 4)))
	x = ac
e:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	L = *I(p.Add(a, v(u(x))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = -1
	N = Fn9469(m, L, 46)
	a = m.M
	if N != 0 {
		goto q
	}
	O = L
r:
	t = Fn1530(m, l1, K)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if t == 0 {
		goto s
	}
	B = 0
	w = B
	f = O
	d = B
	g = B
t:
	if t != 0 {
		goto u
	}
	P = -1
v:
	if P <= w {
		goto w
	}
	C = 0
	if t == C {
		k = C
		goto f
	}
	if w < 0 {
		k = C
		goto f
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if af <= w {
		k = 0
		goto f
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+w<<2)), 0, 4)))
	k = ah
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	Q = *I(p.Add(a, v(u(k))+4))
	R = Fn9469(m, Q, 46)
	a = m.M
	if R != 0 {
		goto x
	}
	l = Q
y:
	ai = Fn9471(m, l, 456098)
	a = m.M
	if ai != 0 {
		goto z
	}
	n = y
	o = d
	q = g
c:
	w = w + 1
	f = n
	d = o
	g = q
	goto t
d:
	m.G0 = c + 16
	return z
h:
	a1 = Fn2435(m, V)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	z = 0
	goto d
b:
	Fn2571(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn2573(m, 528635, 138, 386569)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	a3 = *J(p.Add(a, u(k)))
	aZ = *I(p.Add(a, v(u(k))+8))
	*I(p.Add(a, v(u(c))+8)) = aZ
	*J(p.Add(a, u(c))) = a3
	Fn2574(m, 38, 102, 173440, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	V = e
	goto h
i:
	e = 0
	goto b
m:
	Fn2571(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn2573(m, 528635, 157, 85986)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	G = 0
	Fn2574(m, 38, 148, G, G)
	a = m.M
	aW = m.ExcPending
	if aW == 0 {
		z = G
		goto d
	}
a:
	return 0
s:
	Fn2571(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn2573(m, 528635, 60, 386569)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	F = 0
	Fn2574(m, 38, 149, F, F)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	z = F
	goto d
o:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	H = Z
	goto p
q:
	O = N + 1
	goto r
j:
	s = s + 1
	goto n
g:
	aP = Fn2435(m, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto j
A:
	aN = Fn2418(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		n = f
		o = b
		q = g
		goto c
	}
	e = b
	goto b
w:
	if d == 0 {
		goto g
	}
	aH = *I(p.Add(a, v(u(c))+12))
	if aH != -1 {
		goto g
	}
	aI = Fn2418(m, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn2573(m, 528635, 136, 386569)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	U = 0
	Fn2574(m, 38, 102, U, U)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	V = d
	goto h
u:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	P = ae
	goto v
z:
	aj = Fn9471(m, l, 488200)
	a = m.M
	if aj != 0 {
		goto B
	}
	n = f
	o = d
	q = 1
	goto c
x:
	l = R + 1
	goto y
B:
	ak = Fn9471(m, l, 332099)
	a = m.M
	if ak != 0 {
		goto C
	}
	h = Fn2461(m, 499710)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	am = Fn2421(m, h, 888604, y, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		e = h
		goto b
	}
	ao = Fn2421(m, h, 1000120, 1068984, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		e = h
		goto b
	}
	S = 0
	aq = Fn2421(m, h, 1000457, S, S)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		n = f
		o = h
		q = g
		goto c
	}
	e = h
	goto b
C:
	if d != 0 {
		b = d
		goto k
	}
	D = Fn2461(m, f)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if D != 0 {
		goto l
	}
	if g == 0 {
		goto l
	}
	Fn2549(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto j
k:
	au = Fn9471(m, y, 748977)
	a = m.M
	av = Fn9471(m, l, 86181)
	a = m.M
	if av != 0 {
		goto D
	}
	aw = Fn1532(m, l1, K, 86181, c+12)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		e = b
		goto b
	}
	ay = *I(p.Add(a, v(u(c))+12))
	switch ay {
	case 0:
		n = f
		o = b
		q = g
		goto c
	case 1:
		goto A
	default:
	}
	Fn2571(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn2573(m, 528635, 118, 386569)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	T = 0
	Fn2574(m, 38, 151, T, T)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	e = b
	goto b
l:
	if D == 0 {
		goto i
	}
	b = D
	goto k
D:
	if au != 0 {
		goto E
	}
	E = 0
F:
	aC = Fn9471(m, l, 131649)
	a = m.M
	if aC != 0 {
		goto G
	}
	aD = Fn2423(m, b, E)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		n = f
		o = b
		q = g
		goto c
	}
	e = b
	goto b
E:
	E = y
	goto F
G:
	aF = Fn2421(m, b, l, E, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		e = b
		goto b
	}
	n = f
	o = b
	q = g
	goto c
}
func Fn2696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, ae, l, d, af, L, ag, g, ah, f, ai, aj, ak, h, N, x i
	var al, am, an, ao, O, ap, aq, P, n, o, ar, q, as, at, au, av i
	var r, aw, Q, R, ax, ay, az, aA, aB, s, aC, S, T, aD, y, z i
	var A, C, aE, aF, U, aG, e, V, aH, W, D, aI, aJ, aK, aL, X i
	var aM, aN, aO, aP, aQ, aR, Y, E, aS, aT, aU, aV, Z, aW, t, aX i
	var aY, aZ, a0, a1, a2, a3, a4, w, a5, aa, ab, a6, F, G, H, K i
	var a7, a8, ac, a9, ad, ba, k i
	var bb, bc j
	c = l3
	ae = m.G0
	l = ae - 16
	m.G0 = l
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 248, 4)))
	if af == 0 {
		goto c
	}
	L = 0
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 272, 4)))
	if ag < L {
		goto j
	}
	g = *I(p.Add(a, v(u(l0))+100))
	if l1 != l2 {
		goto c
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 268, 4)))
	if u(c) < u(ah+8) {
		goto c
	}
	f = g + 280
	ai = *I(p.Add(a, v(u(l0))+8))
	if ai == 0 {
		goto k
	}
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = bb
k:
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(l0))+36)) = bc
	aj = *I(p.Add(a, v(u(g))+264))
	ak = *I(p.Add(a, v(u(g))+268))
	h = c - ak + -8
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	x = 14 - N&7
	if u(15-aj) < u(x) {
		O = -1
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = 0
	*B(p.Add(a, v(u(f))+15)) = b(h)
	al = i(u(h) >> 8)
	*B(p.Add(a, v(u(f))+14)) = b(al)
	am = i(u(h) >> 16)
	*B(p.Add(a, v(u(f))+13)) = b(am)
	an = i(u(h) >> 24)
	*B(p.Add(a, v(u(f))+12)) = b(an)
	ao = N & 191
	*B(p.Add(a, u(f))) = b(ao)
	if x == 0 {
		goto m
	}
	base.MemoryCopy(m, g+281, l0+32, x)
m:
	O = 0
l:
	if O != 0 {
		goto c
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 272, 4)))
	Fn4062(m, f, l0+48, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	P = 8
	n = l1 + P
	o = l2 + P
	ar = *I(p.Add(a, v(u(l0))+8))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 328, 4)))
	if ar == 0 {
		goto n
	}
	if q == 0 {
		goto o
	}
	as = Fn4066(m, f, o, n, h, q)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto c
	}
p:
	r = *I(p.Add(a, v(u(g))+268))
	aw = i(*B(p.Add(a, u(f))))
	Q = 2
	if r != i(u(aw)>>(uint(Q)%32))&14+Q {
		R = 0
		goto q
	}
	if r == 0 {
		goto r
	}
	base.MemoryCopy(m, n+h, g+296, r)
r:
	R = r
q:
	if R == 0 {
		k = -1
		goto b
	}
	ax = *I(p.Add(a, v(u(g))+268))
	k = h + ax + 8
b:
	m.G0 = l + 16
	return k
c:
	k = -1
	goto b
d:
	Fn3737(m, n, h)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto c
j:
	if l1 == 0 {
		goto s
	}
	if l2 == 0 {
		k = L
		goto b
	}
s:
	aG = *I(p.Add(a, v(u(d))+252))
	if aG == 0 {
		goto c
	}
	e = d + 280
	if l1 != 0 {
		goto t
	}
	if l2 != 0 {
		goto u
	}
	V = -1
	aH = *I(p.Add(a, v(u(d))+264))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	D = 14 - W&7
	if u(15-aH) < u(D) {
		X = V
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	*B(p.Add(a, v(u(e))+15)) = b(c)
	aI = i(u(c) >> 8)
	*B(p.Add(a, v(u(e))+14)) = b(aI)
	aJ = i(u(c) >> 16)
	*B(p.Add(a, v(u(e))+13)) = b(aJ)
	aK = i(u(c) >> 24)
	*B(p.Add(a, v(u(e))+12)) = b(aK)
	aL = W & 191
	*B(p.Add(a, u(e))) = b(aL)
	if D == 0 {
		goto w
	}
	base.MemoryCopy(m, d+281, l0+32, D)
w:
	X = 0
v:
	if X != 0 {
		k = V
		goto b
	}
	*I(p.Add(a, v(u(d))+260)) = 1
	k = c
	goto b
a:
	return 0
n:
	if q == 0 {
		goto x
	}
	ay = Fn4068(m, f, o, n, h, q)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto f
	}
	goto d
o:
	au = Fn4063(m, f, o, n, h)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto c
	}
	goto p
f:
	s = *I(p.Add(a, v(u(g))+268))
	aC = i(*B(p.Add(a, u(f))))
	S = 2
	if s != i(u(aC)>>(uint(S)%32))&14+S {
		T = 0
		goto y
	}
	if s == 0 {
		goto z
	}
	base.MemoryCopy(m, l, g+296, s)
z:
	T = s
y:
	if T == 0 {
		goto d
	}
	aD = *I(p.Add(a, v(u(g))+268))
	y = l
	z = o + h
	A = aD
	C = 0
A:
	if A == 0 {
		goto B
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	U = 1
	y = y + U
	z = z + U
	A = A + -1
	C = aE ^ aF | C
	goto A
x:
	aA = Fn4065(m, f, o, n, h)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto d
	}
	goto f
B:
	if C&255 != 0 {
		goto d
	}
	k = h
	goto b
t:
	aO = *I(p.Add(a, v(u(l0))+8))
	if aO != 0 {
		goto C
	}
	aP = *I(p.Add(a, v(u(d))+256))
	if aP == 0 {
		goto c
	}
C:
	aQ = *I(p.Add(a, v(u(d))+260))
	if aQ != 0 {
		goto D
	}
	aR = *I(p.Add(a, v(u(d))+264))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	E = 14 - Y&7
	if u(15-aR) < u(E) {
		Z = -1
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	*B(p.Add(a, v(u(e))+15)) = b(c)
	aS = i(u(c) >> 8)
	*B(p.Add(a, v(u(e))+14)) = b(aS)
	aT = i(u(c) >> 16)
	*B(p.Add(a, v(u(e))+13)) = b(aT)
	aU = i(u(c) >> 24)
	*B(p.Add(a, v(u(e))+12)) = b(aU)
	aV = Y & 191
	*B(p.Add(a, u(e))) = b(aV)
	if E == 0 {
		goto F
	}
	base.MemoryCopy(m, d+281, l0+32, E)
F:
	Z = 0
E:
	if Z != 0 {
		goto c
	}
	*I(p.Add(a, v(u(d))+260)) = 1
D:
	aW = *I(p.Add(a, v(u(l0))+8))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 328, 4)))
	if aW == 0 {
		goto G
	}
	if t == 0 {
		goto H
	}
	aX = Fn4066(m, e, l2, l1, c, t)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto g
	}
	k = -1
	goto b
u:
	if c == 0 {
		goto I
	}
	aM = *I(p.Add(a, v(u(d))+260))
	if aM == 0 {
		k = -1
		goto b
	}
I:
	Fn4062(m, e, l2, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	k = c
	goto b
G:
	if t == 0 {
		goto J
	}
	a1 = Fn4068(m, e, l2, l1, c, t)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		goto h
	}
e:
	Fn3737(m, l1, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ad = -1
K:
	*I(p.Add(a, v(u(d))+260)) = 0
	*J(p.Add(a, v(u(d))+252)) = 0
	k = ad
	goto b
g:
	*I(p.Add(a, v(u(d))+256)) = 1
	k = c
	goto b
H:
	aZ = Fn4063(m, e, l2, l1, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		k = -1
		goto b
	}
	goto g
h:
	w = *I(p.Add(a, v(u(d))+268))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	aa = 2
	if w != i(u(a5)>>(uint(aa)%32))&14+aa {
		ab = 0
		goto L
	}
	if w == 0 {
		goto M
	}
	base.MemoryCopy(m, l, d+296, w)
M:
	ab = w
L:
	if ab == 0 {
		goto e
	}
	a6 = *I(p.Add(a, v(u(d))+268))
	F = l
	G = l0 + 48
	H = a6
	K = 0
N:
	if H == 0 {
		goto i
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	ac = 1
	F = F + ac
	G = G + ac
	H = H + -1
	K = a7 ^ a8 | K
	goto N
J:
	a3 = Fn4065(m, e, l2, l1, c)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		goto e
	}
	goto h
i:
	if K&255 != 0 {
		goto e
	}
	if c == -1 {
		goto e
	}
	ad = c
	goto K
	goto i
}
func Fn4202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bp, ah, bq, br, bs, ai, l, aj, D, bt, bu, bv, bw, K, L, bx i
	var by, cC, n, bz, cD, cE, o, ak, cF, al, am, bA, cG, bB, bC, bD i
	var an, ao, cH, ap, bE, aq, N, cI, ar, as, cJ, cK, q, cL, cM, r i
	var at, cN, au, av, bF, cO, bG, bH, bI, aw, ax, cP, ay, bJ, az, O i
	var cQ, aA, aB, bK, bL, aC, s, aD, E, bM, bN, bO, bP, P, Q, bQ i
	var bR, cR, c, cS, cT, t, aE, cU, aF, aG, bS, cV, bT, bU, bV, aH i
	var aI, cW, aJ, bW, aK, R, cX, aL, cY, cZ, c0, c1, w, aM, c2, aN i
	var aO, bX, c3, bY, bZ, b0, aP, aQ, c4, aR, b1, aS, S, c5, aT, T i
	var c6, c7, c8, b2, b3, aU, x, aV, F, b4, b5, b6, b7, U, V, b8 i
	var b9, c9, y, da, db, z, aW, dc, aX, aY, ca, dd, cb, cc, cd, aZ i
	var a0, de, a1, ce, a2, W, df, a3, g, dg, dh, e, a4, di, dj, a5 i
	var a6, cf, dk, cg, ch, ci, a7, a8, dl, a9, cj, X, d, dm, dn, A i
	var do, dp, dq, C, ba, dr, bb, bc, ck, ds, cl, cm, cn, bd, be, dt i
	var bf, co, bg, Y, du, bh, dv, dw, G, dx, bi, dy, dz, dA, dB, dC i
	var dD, dE, dF, dG, dH, bj, dI, Z, cp, cq, cr, bk, bl, dJ, cs, ct i
	var cu, cv, cw, bm, H, dK, cx, dL, bn, cy, cz, dM, cA, dN, dO, dP i
	var f, bo, dQ, h i
	var cB, aa, ab, ac, ad, ae, af, ag j
	_, _, _, _, _, _, _ = cD, cL, cS, c0, da, dg, dp
	bp = 0
	cB = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = cB
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 4))) = bp
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = cB
	ah = 1
	if l0 == bp {
		h = ah
		goto c
	}
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if bq == 0 {
		h = ah
		goto c
	}
	if bq == 10 {
		h = ah
		goto c
	}
	br = 1027760
	bs = i(*B(p.Add(a, u(l0))))
	if bs != 0 {
		goto v
	}
	bx = br
	by = 0
w:
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 1))))
	if by-cC != 0 {
		goto x
	}
	n = l0 + 10
	bz = 0
	cD = 9359892
	cE = m.G0
	o = cE - 32
	aa = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o+24)), 0, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(o+16)), 0, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = aa
	*J(p.Add(a, u(o))) = aa
	ak = i(*B(p.Add(a, base.MemoryEA(m, 9359892, 0, 1))))
	if ak != 0 {
		goto y
	}
	ar = 0
i:
	as = n + ar
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	if cJ != 52 {
		h = bz
		goto c
	}
	cK = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 1, 1))))
	if cK != 44 {
		h = bz
		goto c
	}
	q = as + 2
	cL = 9359892
	cM = m.G0
	r = cM - 32
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r+24)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(r+16)), 0, 8))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = ab
	*J(p.Add(a, u(r))) = ab
	at = i(*B(p.Add(a, k[0])))
	if at != 0 {
		goto z
	}
	aA = 0
j:
	aB = q + aA
	bK = 975898
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if bL != 0 {
		goto A
	}
	bQ = bK
	bR = 0
B:
	cR = i(*B(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 1))))
	if bR-cR != 0 {
		goto C
	}
	c = aB + 9
	cS = 9359652
	cT = m.G0
	t = cT - 32
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t+24)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(t+16)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = ac
	*J(p.Add(a, u(t))) = ac
	aE = i(*B(p.Add(a, base.MemoryEA(m, 9359652, 0, 1))))
	if aE != 0 {
		goto D
	}
	aL = 0
k:
	if aL != 0 {
		goto E
	}
C:
	Fn2571(m)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	Fn2573(m, 531341, 542, 839788)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	f = 106
b:
	bo = 0
	Fn2574(m, 9, f, bo, bo)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	h = bo
c:
	return h
d:
	if A != 0 {
		goto F
	}
	Z = 0
G:
	cp = 0
	if cp < Z {
		goto H
	}
	cq = cp
I:
	cr = l1 + 4
	bk = cq
	bl = cr
J:
	if bk == 0 {
		goto K
	}
	dJ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 1))) = b(dJ)
	bk = bk + -1
	bl = bl + 1
	goto J
L:
	Fn2571(m)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	Fn2573(m, 531341, 556, 839788)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	f = 105
	goto b
x:
	Fn2571(m)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	Fn2573(m, 531341, 531, 839788)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	f = 107
	goto b
v:
	ai = l0 + 1
	l = br
	aj = 9
	D = bs
M:
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if D&255 != bt {
		K = l
		L = D
		goto e
	}
	if bt == 0 {
		K = l
		L = D
		goto e
	}
	if aj == 0 {
		K = l
		L = D
		goto e
	}
	bu = 1
	bv = l + bu
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	if bw != 0 {
		ai = ai + bu
		l = bv
		aj = aj + -1
		D = bw
		goto M
	}
	K = bv
	L = 0
e:
	bx = K
	by = L & 255
	goto w
y:
	cF = i(*B(p.Add(a, base.MemoryEA(m, 9359892, 1, 1))))
	if cF == 0 {
		goto N
	}
	al = 9359893
	am = ak
O:
	bA = o + i(u(am)>>3)&28
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4)))
	bB = 1
	*I(p.Add(a, u(bA))) = i(j(cG) | j(bB<<(uint(am)%32)))
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if bC != 0 {
		al = al + bB
		am = bC
		goto O
	}
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if bD == 0 {
		aq = n
		goto l
	}
	an = n
	ao = bD
P:
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(ao)>>3)&28)), 0, 4)))
	if i(u(cH)>>(uint(ao)%32))&1 == 0 {
		aq = an
		goto l
	}
	ap = an + 1
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	if bE != 0 {
		an = ap
		ao = bE
		goto P
	}
	aq = ap
l:
	ar = aq - n
	goto i
N:
	N = 0
Q:
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+N)), 0, 1))))
	if cI == ak {
		N = N + 1
		goto Q
	}
	ar = N + 0
	goto i
E:
	c0 = 1555678
	c1 = m.G0
	w = c1 - 32
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w+24)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(w+16)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = ad
	*J(p.Add(a, u(w))) = ad
	aM = i(*B(p.Add(a, base.MemoryEA(m, 1555678, 0, 1))))
	if aM != 0 {
		goto R
	}
	aT = 0
m:
	T = c + aT
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if c6 == 10 {
		goto S
	}
	Fn2571(m)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	Fn2573(m, 531341, 547, 839788)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	f = 112
	goto b
z:
	cN = i(*B(p.Add(a, base.MemoryEA(m, 9359892, 1, 1))))
	if cN == 0 {
		goto T
	}
	au = 9359893
	av = at
U:
	bF = r + i(u(av)>>3)&28
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 4)))
	bG = 1
	*I(p.Add(a, u(bF))) = i(j(cO) | j(bG<<(uint(av)%32)))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	if bH != 0 {
		au = au + bG
		av = bH
		goto U
	}
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if bI == 0 {
		az = q
		goto n
	}
	aw = q
	ax = bI
V:
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(ax)>>3)&28)), 0, 4)))
	if i(u(cP)>>(uint(ax)%32))&1 == 0 {
		az = aw
		goto n
	}
	ay = aw + 1
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	if bJ != 0 {
		aw = ay
		ax = bJ
		goto V
	}
	az = ay
n:
	aA = az - q
	goto j
T:
	O = 0
W:
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+O)), 0, 1))))
	if cQ == at {
		O = O + 1
		goto W
	}
	aA = O + 0
	goto j
A:
	aC = aB + 1
	s = bK
	aD = 8
	E = bL
X:
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if E&255 != bM {
		P = s
		Q = E
		goto f
	}
	if bM == 0 {
		P = s
		Q = E
		goto f
	}
	if aD == 0 {
		P = s
		Q = E
		goto f
	}
	bN = 1
	bO = s + bN
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	if bP != 0 {
		aC = aC + bN
		s = bO
		aD = aD + -1
		E = bP
		goto X
	}
	P = bO
	Q = 0
f:
	bQ = P
	bR = Q & 255
	goto B
D:
	cU = i(*B(p.Add(a, base.MemoryEA(m, 9359652, 1, 1))))
	if cU == 0 {
		goto Y
	}
	aF = 9359653
	aG = aE
Z:
	bS = t + i(u(aG)>>3)&28
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 4)))
	bT = 1
	*I(p.Add(a, u(bS))) = i(j(cV) | j(bT<<(uint(aG)%32)))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	if bU != 0 {
		aF = aF + bT
		aG = bU
		goto Z
	}
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if bV == 0 {
		aK = c
		goto o
	}
	aH = c
	aI = bV
aa:
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(aI)>>3)&28)), 0, 4)))
	if i(u(cW)>>(uint(aI)%32))&1 == 0 {
		aK = aH
		goto o
	}
	aJ = aH + 1
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))))
	if bW != 0 {
		aH = aJ
		aI = bW
		goto aa
	}
	aK = aJ
o:
	aL = aK - c
	goto k
Y:
	R = 0
ab:
	cX = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+R)), 0, 1))))
	if cX == aE {
		R = R + 1
		goto ab
	}
	aL = R + 0
	goto k
a:
	return 0
S:
	b2 = 1027539
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+1)), 0, 1))))
	if b3 != 0 {
		goto ac
	}
	b8 = b2
	b9 = 0
ad:
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 1))))
	if b9-c9 != 0 {
		goto L
	}
	y = T + 10
	da = 9359892
	db = m.G0
	z = db - 32
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(z+24)), 0, 8))) = ae
	*J(p.Add(a, base.MemoryEA(m, v(u(z+16)), 0, 8))) = ae
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8))) = ae
	*J(p.Add(a, u(z))) = ae
	aW = i(*B(p.Add(a, k[0])))
	if aW != 0 {
		goto ae
	}
	a3 = 0
p:
	g = y + a3
	dg = 1409932
	dh = m.G0
	e = dh - 32
	m.G0 = e
	a4 = i(*B(p.Add(a, base.MemoryEA(m, 1409932, 0, 1))))
	if a4 == 0 {
		goto af
	}
	di = i(*B(p.Add(a, base.MemoryEA(m, 1409932, 1, 1))))
	if di != 0 {
		goto ag
	}
af:
	dj = Fn9470(m, g, base.I32_extend8_s(a4))
	a = m.M
	X = dj
g:
	m.G0 = e + 32
	d = g + (X - g)
	dm = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	dn = 0
	*B(p.Add(a, u(d))) = b(dn)
	A = Fn3095(m, g)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = A
	*B(p.Add(a, u(d))) = b(dm)
	dp = 9359892
	dq = m.G0
	C = dq - 32
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(C+24)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(C+16)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8))) = ag
	*J(p.Add(a, u(C))) = ag
	ba = i(*B(p.Add(a, k[0])))
	if ba != 0 {
		goto ah
	}
	bh = 0
q:
	if A != 0 {
		goto ai
	}
	Fn2571(m)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	Fn2573(m, 531341, 574, 839788)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	f = 114
	goto b
R:
	c2 = i(*B(p.Add(a, base.MemoryEA(m, 1555678, 1, 1))))
	if c2 == 0 {
		goto aj
	}
	aN = 1555679
	aO = aM
ak:
	bX = w + i(u(aO)>>3)&28
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 4)))
	bY = 1
	*I(p.Add(a, u(bX))) = i(j(c3) | j(bY<<(uint(aO)%32)))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 1))))
	if bZ != 0 {
		aN = aN + bY
		aO = bZ
		goto ak
	}
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if b0 == 0 {
		aS = c
		goto r
	}
	aP = c
	aQ = b0
al:
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(aQ)>>3)&28)), 0, 4)))
	if i(u(c4)>>(uint(aQ)%32))&1 == 0 {
		aS = aP
		goto r
	}
	aR = aP + 1
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 1))))
	if b1 != 0 {
		aP = aR
		aQ = b1
		goto al
	}
	aS = aR
r:
	aT = aS - c
	goto m
aj:
	S = 0
am:
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+S)), 0, 1))))
	if c5 == aM {
		S = S + 1
		goto am
	}
	aT = S + 0
	goto m
ac:
	aU = T + 2
	x = b2
	aV = 8
	F = b3
an:
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if F&255 != b4 {
		U = x
		V = F
		goto h
	}
	if b4 == 0 {
		U = x
		V = F
		goto h
	}
	if aV == 0 {
		U = x
		V = F
		goto h
	}
	b5 = 1
	b6 = x + b5
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 1))))
	if b7 != 0 {
		aU = aU + b5
		x = b6
		aV = aV + -1
		F = b7
		goto an
	}
	U = b6
	V = 0
h:
	b8 = U
	b9 = V & 255
	goto ad
ae:
	dc = i(*B(p.Add(a, base.MemoryEA(m, 9359892, 1, 1))))
	if dc == 0 {
		goto ao
	}
	aX = 9359893
	aY = aW
ap:
	ca = z + i(u(aY)>>3)&28
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 4)))
	cb = 1
	*I(p.Add(a, u(ca))) = i(j(dd) | j(cb<<(uint(aY)%32)))
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 1))))
	if cc != 0 {
		aX = aX + cb
		aY = cc
		goto ap
	}
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if cd == 0 {
		a2 = y
		goto s
	}
	aZ = y
	a0 = cd
aq:
	de = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(a0)>>3)&28)), 0, 4)))
	if i(u(de)>>(uint(a0)%32))&1 == 0 {
		a2 = aZ
		goto s
	}
	a1 = aZ + 1
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 1))))
	if ce != 0 {
		aZ = a1
		a0 = ce
		goto aq
	}
	a2 = a1
s:
	a3 = a2 - y
	goto p
ao:
	W = 0
ar:
	df = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+W)), 0, 1))))
	if df == aW {
		W = W + 1
		goto ar
	}
	a3 = W + 0
	goto p
ag:
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = af
	*J(p.Add(a, u(e))) = af
	a5 = 1409933
	a6 = a4
as:
	cf = e + i(u(a6)>>3)&28
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 4)))
	cg = 1
	*I(p.Add(a, u(cf))) = i(j(dk) | j(cg<<(uint(a6)%32)))
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))))
	if ch != 0 {
		a5 = a5 + cg
		a6 = ch
		goto as
	}
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if ci == 0 {
		X = g
		goto g
	}
	a7 = g
	a8 = ci
at:
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(u(a8)>>3)&28)), 0, 4)))
	if i(u(dl)>>(uint(a8)%32))&1 != 0 {
		X = a7
		goto g
	}
	a9 = a7 + 1
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 1))))
	if cj != 0 {
		a7 = a9
		a8 = cj
		goto at
	}
	X = a9
	goto g
ah:
	dr = i(*B(p.Add(a, base.MemoryEA(m, 9359892, 1, 1))))
	if dr == 0 {
		goto au
	}
	bb = 9359893
	bc = ba
av:
	ck = C + i(u(bc)>>3)&28
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 4)))
	cl = 1
	*I(p.Add(a, u(ck))) = i(j(ds) | j(cl<<(uint(bc)%32)))
	cm = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 1))))
	if cm != 0 {
		bb = bb + cl
		bc = cm
		goto av
	}
	cn = i(*B(p.Add(a, u(d))))
	if cn == 0 {
		bg = d
		goto t
	}
	bd = d
	be = cn
aw:
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(be)>>3)&28)), 0, 4)))
	if i(u(dt)>>(uint(be)%32))&1 == 0 {
		bg = bd
		goto t
	}
	bf = bd + 1
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 1))))
	if co != 0 {
		bd = bf
		be = co
		goto aw
	}
	bg = bf
t:
	bh = bg - d
	goto q
au:
	Y = 0
ax:
	du = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+Y)), 0, 1))))
	if du == ba {
		Y = Y + 1
		goto ax
	}
	bh = Y + 0
	goto q
ai:
	G = d + bh
	if A != 0 {
		goto ay
	}
	bi = 0
az:
	if bi < 1 {
		goto aA
	}
	dy = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if dy != 44 {
		goto aB
	}
	bj = G + 1
	goto d
aA:
	if bi != 0 {
		bj = G
		goto d
	}
	dB = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if dB != 44 {
		bj = G
		goto d
	}
	Fn2571(m)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	Fn2573(m, 531341, 582, 839788)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	f = 130
	goto b
ay:
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	bi = dx
	goto az
aB:
	Fn2571(m)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	Fn2573(m, 531341, 579, 839788)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	f = 129
	goto b
F:
	dI = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	Z = dI
	goto G
H:
	cq = Z
	goto I
K:
	cs = 1
	ct = Z << (uint(cs) % 32)
	cu = 0
	if cu < ct {
		goto aC
	}
	cv = cu
aD:
	cw = 0
	bm = cw
	H = cw
aE:
	if cv == H {
		h = cs
		goto c
	}
	dK = i(*B(p.Add(a, base.MemoryEA(m, v(u(bj+H)), 0, 1))))
	cx = (dK + -48) & 255
	if 54 < u(cx) {
		bn = -1
		goto aF
	}
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(cx<<2)), 9514244, 4)))
	bn = dL
aF:
	if bn < 0 {
		goto u
	}
	cy = 1
	cz = cr + i(u(H)>>(uint(cy)%32))
	dM = i(*B(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 1))))
	cA = 4
	dN = i(j(dM) | j(bn<<(uint((bm^-1)&cA)%32)))
	*B(p.Add(a, u(cz))) = b(dN)
	bm = bm + cA
	H = H + cy
	goto aE
aC:
	cv = ct
	goto aD
u:
	Fn2571(m)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	Fn2573(m, 531341, 604, 43469)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	f = 103
	goto b
	goto u
}
func Fn4244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var J, c, b, K, j, L, N, k, O, P, Q, R, S, l, z, T i
	var f, U, V, n, W, o, X, q, Y, A, Z, aa, ab, ac, B, ad i
	var ae, g, af, ag, r, ah, C, ai, aj, ak, al, D, am, s, t, e i
	var an, ao, ap, aq, ar, as, w, at, E, au, av, aw, ax, ay, F, az i
	var aA, h, aB, x, aC, G, aD, aE, aF, aG, aH, aI, aJ, H, aK, aL i
	var y, d, aM i
	J = m.G0
	c = J - 16
	m.G0 = c
	b = Fn2713(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = j
	if b != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 524406, 32, 37637)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 35, 524294, k, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = k
b:
	Fn2714(m, b)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		m.G0 = c + 16
		return d
	}
a:
	return 0
f:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	R = Fn3087(m, P, l1, l2, Q, b, l7, l8, l9)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		d = j
		goto b
	}
	l = 0
	if b == l {
		f = l
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if z == 0 {
		f = l
		goto e
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	f = T
e:
	if f != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 524406, 50, 37637)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 35, 786690, n, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = n
	goto b
g:
	o = f + l4
	if b != 0 {
		goto h
	}
	q = 0
i:
	if q != 0 {
		goto j
	}
	A = 0
k:
	if A&33554432 == 0 {
		s = o
		t = l4
		goto c
	}
	Z = Fn2721(m, b, 22, 0, c+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if 0 < Z {
		goto l
	}
	Fn2571(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn2573(m, 524406, 60, 37637)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	B = 0
	Fn2574(m, 35, 786691, B, B)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = 0
	goto b
c:
	e = Fn3731(m, s, 524406, 81)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if e == 0 {
		d = j
		goto b
	}
	ao = Fn2724(m, b, e, c+12, l3, t)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto m
	}
	Fn3734(m, e, 524406, 85)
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
	Fn2573(m, 524406, 87, 37637)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 35, 524294, w, w)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = w
	goto b
h:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = X
	goto i
j:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	A = Y
	goto k
l:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	g = *I(p.Add(a, v(u(c))+8))
	if ae != 0 {
		s = g + o
		t = l4
		goto c
	}
	if g <= l4 {
		goto n
	}
	Fn2571(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn2573(m, 524406, 68, 37637)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 35, 119, r, r)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = r
	goto b
n:
	C = l4 - g
	ai = Fn2721(m, b, 17, g, l3+C)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if 0 < ai {
		s = o
		t = C
		goto c
	}
	Fn2571(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn2573(m, 524406, 75, 37637)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	D = 0
	Fn2574(m, 35, 786691, D, D)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = 0
	goto b
m:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	au = Fn2729(m, b, e+E, c+12)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto o
	}
	Fn3734(m, e, 524406, 93)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn2573(m, 524406, 95, 37637)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if l2 != 0 {
		goto p
	}
	F = 441782
q:
	Fn2574(m, 35, 116, F, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = 0
	goto b
o:
	aA = *I(p.Add(a, v(u(c))+12))
	h = aA + E
	if b != 0 {
		goto r
	}
	x = 0
s:
	if x != 0 {
		goto t
	}
	G = 0
u:
	if G&33554432 == 0 {
		y = h
		goto d
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if aD == 0 {
		y = h
		goto d
	}
	aE = *I(p.Add(a, v(u(c))+8))
	aF = Fn2721(m, b, 16, aE, e+h)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if 0 < aF {
		goto v
	}
	Fn3734(m, e, 524406, 108)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn2573(m, 524406, 110, 37637)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	H = 0
	Fn2574(m, 35, 786691, H, H)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	d = 0
	goto b
p:
	F = 441797
	goto q
d:
	if l6 == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = y
w:
	if l5 == 0 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = e
x:
	d = e
	goto b
r:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	x = aB
	goto s
t:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	G = aC
	goto u
v:
	aL = *I(p.Add(a, v(u(c))+8))
	y = aL + h
	goto d
}
func Fn5736(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, l, F, n, G, H, o, J, K, L, N, O, q, P, e i
	var d, Q, R, S, T, r, f, s, U, V, t, h, W, X, w, Y i
	var Z, g, x, aa, ab, y, ac, ad, ae, af, ag, ah, z, ai, A, j i
	var aj, ak, al, am, an, ao, B, ap, aq, ar, C, as, at, au, D, av i
	var aw, ax, c i
	E = m.G0
	b = E - 336
	m.G0 = b
	base.MemoryFill(m, b+16, i(0), i(256))
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l
	if l0 == l {
		goto b
	}
	if l1 == 0 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if F == 0 {
		goto d
	}
	n = Fn3819(m, l1, 66308)
	a = m.M
	if n == 0 {
		goto j
	}
	*I(p.Add(a, v(u(b))+12)) = b + 272
	G = Fn3856(m, n, b+12, 50)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	o = Fn3819(m, l1, 123183)
	a = m.M
	if o == 0 {
		goto k
	}
	*I(p.Add(a, v(u(b))+12)) = b + 16
	J = Fn3856(m, o, b+12, 256)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
k:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Fn2603(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, u(l0)))
	q = Fn2612(m, O, b+272, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+16)) = q
	if q == 0 {
		goto b
	}
j:
	e = Fn3819(m, l1, 428643)
	a = m.M
	if e == 0 {
		goto f
	}
	d = 0
	*I(p.Add(a, v(u(b))+8)) = d
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	switch Q + -1 {
	case 0:
		goto l
	default:
		c = d
	case 3:
		goto m
	}
c:
	m.G0 = b + 336
	return c
d:
	c = 1
	goto c
b:
	c = 0
	goto c
a:
	return 0
f:
	x = Fn3819(m, l1, 66041)
	a = m.M
	if x == 0 {
		goto g
	}
	*I(p.Add(a, v(u(b))+12)) = b + 272
	aa = Fn3856(m, x, b+12, 50)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto b
	}
	y = Fn3819(m, l1, 155429)
	a = m.M
	if y == 0 {
		goto n
	}
	*I(p.Add(a, v(u(b))+12)) = b + 16
	ac = Fn3856(m, y, b+12, 256)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto h
	}
	goto b
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = g
	goto f
i:
	switch h + -4 {
	case 0:
		goto o
	default:
		g = h
		goto e
	case 2:
		c = d
		goto c
	}
m:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if r == 0 {
		c = d
		goto c
	}
	f = -40
p:
	s = f + 8
	if s != 0 {
		goto q
	}
	g = 0
	goto e
l:
	R = Fn3822(m, e, b+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		c = d
		goto c
	}
	T = *I(p.Add(a, v(u(b))+8))
	h = T
	goto i
r:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[1]))), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = t
	h = t
	goto i
q:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[2]))), 0, 4)))
	V = Fn9471(m, r, U)
	a = m.M
	if V != 0 {
		f = s
		goto p
	}
	goto r
o:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if W != 0 {
		g = 4
		goto e
	}
	X = *I(p.Add(a, u(l0)))
	w = Fn2612(m, X, 1072115, b+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+16)) = w
	if w == 0 {
		c = d
		goto c
	}
	Z = *I(p.Add(a, v(u(b))+8))
	g = Z
	goto e
g:
	A = Fn3819(m, l1, 311656)
	a = m.M
	if A == 0 {
		goto s
	}
	j = 0
	*I(p.Add(a, v(u(b))+8)) = j
	aj = Fn3858(m, A, b+8, j, b+4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		c = j
		goto c
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn3734(m, al, 530774, 571)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+24)) = an
	ao = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = ao
s:
	B = Fn3819(m, l1, 283486)
	a = m.M
	if B == 0 {
		goto t
	}
	ap = Fn3829(m, B, b+8)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	ar = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = ar
t:
	C = Fn3819(m, l1, 283533)
	a = m.M
	if C == 0 {
		goto u
	}
	as = Fn3829(m, C, b+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	au = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = au
u:
	D = Fn3819(m, l1, 270574)
	a = m.M
	if D == 0 {
		goto d
	}
	av = Fn3829(m, D, b+8)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	ax = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = ax
	goto d
h:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn2603(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, u(l0)))
	ah = *I(p.Add(a, v(u(b))+12))
	z = Fn2612(m, ag, b+272, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = z
	if z == 0 {
		goto b
	}
	goto g
n:
	*I(p.Add(a, v(u(b))+12)) = 0
	goto h
}
func Fn7133(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, F, ah, e, ai, aj, c, ak, G, H, al, am, J, K, an, ao i
	var L, N, ap, aq, O, d, ar, as, P, at, au, av, aw, ax, ay, az i
	var aA, aB, aC, aD, aE, aF, aG, Q, aH, aI, R, aJ, aK, aL, S, aM i
	var aN, aO, g, aP, aQ, T, aR, aS, aT, aU, aV, s, h, U, aW, aX i
	var aY, j, aZ, t, l, V, a0, a1, a2, n, a3, W, a4, a5, w, a6 i
	var a7, a8, o, a9, X, Y, ba, bb, bc, bd, f, x, Z, be, aa, bf i
	var ab, q, ac, y, z, r, A, ad, bg, bh, ae, af, C, ag, D, b i
	var bi, bj, bk i
	E = 0
	if l0 == E {
		D = E
		goto e
	}
	F = 0
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = Fn1986(m, ah, F)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if e == 0 {
		D = F
		goto e
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if aj != 0 {
		goto o
	}
	c = Fn3798(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(l0))+8))
	if G == 0 {
		goto p
	}
	H = 0
	al = Fn3809(m, c, 353921, G, H)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		b = H
		goto b
	}
p:
	J = *I(p.Add(a, v(u(l0))+12))
	if J == 0 {
		goto q
	}
	K = 0
	an = Fn3809(m, c, 99345, J, K)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		b = K
		goto b
	}
q:
	L = *I(p.Add(a, v(u(l0))+4))
	if L == 0 {
		goto r
	}
	N = 0
	ap = Fn3809(m, c, 240467, L, N)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto h
	}
	b = N
b:
	Fn3882(m, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn3799(m, c)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
c:
	Fn1987(m, e)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	return 0
i:
	b = 0
	goto b
e:
	return D
a:
	return 0
f:
	W = *I(p.Add(a, v(u(l0))+68))
	if W != 0 {
		goto s
	}
	Fn2571(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn2573(m, 522644, 1237, 239672)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 57, 177, w, w)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	o = w
t:
	a9 = i(*B(p.Add(a, v(u(l0))+60)))
	if a9&3 == 0 {
		f = o
		goto g
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if X == 0 {
		goto j
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if Y == 0 {
		goto j
	}
	if o == 0 {
		goto k
	}
	ba = Fn1992(m, e, X, Y)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	f = base.B2i32(ba != 0)
g:
	x = *I(p.Add(a, v(u(l0))+64))
	if x == -1 {
		y = f
		goto u
	}
	if f == 0 {
		goto c
	}
	Z = 0
	be = Fn2005(m, e)
	a = m.M
	if 1 < u(x) {
		q = Z
		goto d
	}
	aa = Fn2045(m, be)
	a = m.M
	if aa == 0 {
		q = Z
		goto d
	}
	bf = Fn1403(m, aa)
	a = m.M
	if bf != 0 {
		q = 1
		goto d
	}
	ab = 1
	if x != ab {
		goto v
	}
	Fn2007(m, e, 4096)
	a = m.M
	ac = 1
w:
	y = base.B2i32(ac != 0)
u:
	z = *I(p.Add(a, v(u(l0))+16))
	if z == 0 {
		ag = y
		goto x
	}
	if y == 0 {
		goto c
	}
	if z != 0 {
		goto y
	}
	af = 0
z:
	Fn2016(m, e, 24576)
	a = m.M
	Fn2007(m, e, af)
	a = m.M
	C = 1
l:
	ag = base.B2i32(C != 0)
x:
	if ag == 0 {
		goto c
	}
	D = e
	goto e
o:
	s = *I(p.Add(a, v(u(l0))+8))
	if s == 0 {
		goto A
	}
	if s != 0 {
		goto B
	}
	j = 1
m:
	if j < 0 {
		goto c
	}
	aZ = *I(p.Add(a, v(u(l0))+68))
	*I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 20, 4))) = j
A:
	t = *I(p.Add(a, v(u(l0))+12))
	if t == 0 {
		goto f
	}
	if t != 0 {
		goto C
	}
	n = 4
n:
	if n < 0 {
		goto c
	}
	a3 = *I(p.Add(a, v(u(l0))+68))
	*I(p.Add(a, base.MemoryEA(m, v(u(a3)), 28, 4))) = n
	goto f
h:
	g = Fn3811(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if g == 0 {
		goto i
	}
	aQ = *I(p.Add(a, u(l0)))
	T = Fn2081(m, g, aQ, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if T == 0 {
		b = g
		goto b
	}
	aS = *I(p.Add(a, v(u(l0))+68))
	Fn2032(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+68)) = T
	Fn3882(m, g)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn3799(m, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto f
r:
	O = *I(p.Add(a, v(u(l0))+20))
	if O == 0 {
		goto i
	}
	d = 0
	ar = Fn3809(m, c, 390052, O, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		b = d
		goto b
	}
	P = *I(p.Add(a, v(u(l0))+24))
	if P == 0 {
		b = d
		goto b
	}
	at = *I(p.Add(a, v(u(l0))+28))
	if at == 0 {
		b = d
		goto b
	}
	au = *I(p.Add(a, v(u(l0))+32))
	if au == 0 {
		b = d
		goto b
	}
	av = *I(p.Add(a, v(u(l0))+36))
	if av == 0 {
		b = d
		goto b
	}
	aw = Fn3806(m, c, 253066, P)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		b = d
		goto b
	}
	ay = *I(p.Add(a, v(u(l0))+28))
	az = Fn3806(m, c, 544487, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		b = d
		goto b
	}
	aB = *I(p.Add(a, v(u(l0))+32))
	aC = Fn3806(m, c, 535591, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		b = d
		goto b
	}
	aE = *I(p.Add(a, v(u(l0))+36))
	aF = Fn3806(m, c, 235213, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		b = d
		goto b
	}
	Q = *I(p.Add(a, v(u(l0))+40))
	if Q == 0 {
		goto D
	}
	aH = Fn3806(m, c, 208482, Q)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		b = d
		goto b
	}
D:
	R = *I(p.Add(a, v(u(l0))+48))
	if R == 0 {
		goto E
	}
	aJ = *I(p.Add(a, v(u(l0))+56))
	aK = Fn3810(m, c, 484675, R, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		b = d
		goto b
	}
E:
	S = *I(p.Add(a, v(u(l0))+44))
	if S == 0 {
		b = d
		goto b
	}
	aM = *I(p.Add(a, v(u(l0))+52))
	aN = Fn3810(m, c, 209019, S, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		b = d
		goto b
	}
	goto h
B:
	h = -24
F:
	U = h + 8
	if U != 0 {
		goto G
	}
	j = -1
	goto m
H:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[3]))), 0, 4)))
	j = aY
	goto m
G:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(k[4]))), 0, 4)))
	aX = Fn3764(m, s, aW)
	a = m.M
	if aX != 0 {
		h = U
		goto F
	}
	goto H
C:
	l = -32
I:
	V = l + 8
	if V != 0 {
		goto J
	}
	n = -1
	goto n
K:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[5]))), 0, 4)))
	n = a2
	goto n
J:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[6]))), 0, 4)))
	a1 = Fn3764(m, t, a0)
	a = m.M
	if a1 != 0 {
		l = V
		goto I
	}
	goto K
s:
	a7 = Fn2006(m, e, W)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	o = base.B2i32(0 < a7)
	goto t
k:
	f = 0
	goto g
j:
	if o == 0 {
		goto k
	}
	bc = Fn1990(m, e)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	f = base.B2i32(bc != 0)
	goto g
d:
	ac = q
	goto w
v:
	Fn2016(m, e, 4096)
	a = m.M
	q = ab
	goto d
y:
	r = -32
L:
	A = 0
	ad = r + 8
	if ad == A {
		C = A
		goto l
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[7]))), 0, 4)))
	bh = Fn3764(m, z, bg)
	a = m.M
	if bh != 0 {
		r = ad
		goto L
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[8]))), 0, 4)))
	if ae == -1 {
		C = A
		goto l
	}
	af = ae
	goto z
}
func Fn9273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ay u
	a := m.M
	var az, c, D, aA, E, aB, aC, h, e, F, G, aD, aE, aF, l, H i
	var K, aG, aH, aI, n, L, N, aJ, aK, aL, o, O, P, aM, aN, aO i
	var q, Q, R, aP, aQ, aR, r, S, s, t, T, V, W, X, Y, Z i
	var aa, w, x, ab, ac, ad, ae, af, ag, aS, aT, aU, aV, aW, aX, aY i
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, ah, y, z, ai, aj, ak i
	var al, am, an, ao, A, C, ap, aq, ar, as, at, au, av, a9, f, aw i
	var d, ax, ba, g, bb, bc i
	var bd, be, bf j
	_, _ = a6, bc
	az = m.G0
	c = az - 32
	m.G0 = c
	Fn9501(m, 17643632)
	a = m.M
	D = l0 & 1
	if D != 0 {
		goto d
	}
	if l2 == 0 {
		goto d
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	h = aA
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = h
	e = 0
	if h == -1 {
		d = e
		goto b
	}
	F = l0 & 2
	if F != 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
h:
	if F != 0 {
		goto j
	}
	G = 9359917
k:
	aD = Fn9271(m, 1, G)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	l = aD
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l
	if l == -1 {
		d = e
		goto b
	}
	H = l0 & 4
	if H != 0 {
		goto m
	}
	if l2 != 0 {
		goto n
	}
m:
	if H != 0 {
		goto o
	}
	K = 9359917
p:
	aG = Fn9271(m, 2, K)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	n = aG
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = n
	if n == -1 {
		d = e
		goto b
	}
	L = l0 & 8
	if L != 0 {
		goto r
	}
	if l2 != 0 {
		goto s
	}
r:
	if L != 0 {
		goto t
	}
	N = 9359917
u:
	aJ = Fn9271(m, 3, N)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	o = aJ
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = o
	if o == -1 {
		d = e
		goto b
	}
	O = l0 & 16
	if O != 0 {
		goto w
	}
	if l2 != 0 {
		goto x
	}
w:
	if O != 0 {
		goto y
	}
	P = 9359917
z:
	aM = Fn9271(m, 4, P)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	q = aM
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = q
	if q == -1 {
		d = e
		goto b
	}
	Q = l0 & 32
	if Q != 0 {
		goto B
	}
	if l2 != 0 {
		goto C
	}
B:
	if Q != 0 {
		goto D
	}
	R = 9359917
E:
	aP = Fn9271(m, 5, R)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	r = aP
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = r
	if r == -1 {
		d = e
		goto b
	}
	if l2 == 17643664 {
		goto c
	}
	if l2 == 17643640 {
		goto c
	}
	if l2 == 9715584 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	if l2 != 9715560 {
		f = l2
		goto e
	}
c:
	S = 9715560
	s = c + 8
	t = S
	T = 24
G:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if V != W {
		goto H
	}
	X = 1
	Y = T + -1
	if Y != 0 {
		s = s + X
		t = t + X
		T = Y
		goto G
	}
	Z = 0
I:
	if Z == 0 {
		d = S
		goto b
	}
	aa = 9715584
	w = c + 8
	x = aa
	ab = 24
J:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if ac != ad {
		goto K
	}
	ae = 1
	af = ab + -1
	if af != 0 {
		w = w + ae
		x = x + ae
		ab = af
		goto J
	}
	ag = 0
L:
	if ag == 0 {
		d = aa
		goto b
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, 0, 17643688, 1))))
	if aS != 0 {
		goto M
	}
	aT = 0
	aU = Fn9271(m, aT, 9359917)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*I(p.Add(a, k[9])) = aU
	aW = Fn9271(m, 1, 9359917)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*I(p.Add(a, k[10])) = aW
	aY = Fn9271(m, 2, 9359917)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*I(p.Add(a, k[11])) = aY
	a0 = Fn9271(m, 3, 9359917)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*I(p.Add(a, k[12])) = a0
	a2 = Fn9271(m, 4, 9359917)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*I(p.Add(a, k[13])) = a2
	a4 = Fn9271(m, 5, 9359917)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*I(p.Add(a, k[14])) = a4
	a6 = 0
	a7 = 1
	*B(p.Add(a, k[15])) = b(a7)
	a8 = *I(p.Add(a, k[9]))
	*I(p.Add(a, k[16])) = a8
M:
	ah = 17643640
	y = c + 8
	z = ah
	ai = 24
N:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if aj != ak {
		goto O
	}
	al = 1
	am = ai + -1
	if am != 0 {
		y = y + al
		z = z + al
		ai = am
		goto N
	}
	an = 0
P:
	if an == 0 {
		d = ah
		goto b
	}
	ao = 17643664
	A = c + 8
	C = ao
	ap = 24
Q:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if aq != ar {
		goto R
	}
	as = 1
	at = ap + -1
	if at != 0 {
		A = A + as
		C = C + as
		ap = at
		goto Q
	}
	au = 0
S:
	if au == 0 {
		d = ao
		goto b
	}
	av = Fn9055(m, 24)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if av != 0 {
		f = av
		goto e
	}
	d = 0
b:
	ax = 17643632
	ba = *I(p.Add(a, base.MemoryEA(m, 17643632, 0, 4)))
	if -1 < ba {
		goto f
	}
T:
	ay++
	if ay&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, k[17]))
	bb = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ax, i(0), 4))), base.Ui32(g), base.Ui32(g+2147483647)))
	if g != bb {
		goto T
	}
	if g == -2147483647 {
		goto f
	}
	bc = Fn9368(m, ax, 1)
	a = m.M
f:
	m.G0 = c + 32
	return d
d:
	if D != 0 {
		goto U
	}
	E = 9359917
V:
	aB = Fn9271(m, 0, E)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	h = aB
	goto g
U:
	E = l1
	goto V
a:
	return 0
i:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = aF
	goto l
j:
	G = l1
	goto k
n:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	n = aI
	goto q
o:
	K = l1
	goto p
s:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	o = aL
	goto v
t:
	N = l1
	goto u
x:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	q = aO
	goto A
y:
	P = l1
	goto z
C:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	r = aR
	goto F
D:
	R = l1
	goto E
e:
	bd = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = bd
	aw = 16
	be = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+aw)), 0, 8))) = be
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(c+aw)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = bf
	d = f
	goto b
H:
	Z = V - W
	goto I
K:
	ag = ac - ad
	goto L
O:
	an = aj - ak
	goto P
R:
	au = aq - ar
	goto S
}
func Fn11992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, R, c, S, T, f, x, y, U, V, W, q, r, k, X, Y i
	var Z, aa, l, z, A, ab, ac, d, ad, ae, af, ag, s, ah, e, C i
	var ai, t, aj, D, E, ak, al, am, an, ao, ap, w, aq, ar, as, at i
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, F, aI i
	var G, aJ, K, aK, aL, aM, aN, aO, aP, aQ, aR, L, aS, aT, N, aU i
	var g, aV, O, aW, aX, P, aY, Q, n i
	var aZ, a0 j
	_ = ao
	o = 0
	R = m.G0
	c = R - 224
	m.G0 = c
	if l3 == o {
		n = o
		goto d
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 1022, 1))))
	if T&2 != 0 {
		n = o
		goto d
	}
	f = l2
	x = l3
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 188, 4)))
	aZ = m.T0[V].(func(*base.Module, i) j)(m, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto f
	}
	if aZ != 0 {
		goto b
	}
	q = *I(p.Add(a, u(f)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if r == k {
		goto b
	}
	if k == 0 {
		goto b
	}
	if k == 15060140 {
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	Z = Fn9471(m, X, Y)
	a = m.M
	if Z == 0 {
		goto b
	}
	if r != 15060140 {
		goto j
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 84, 4)))
	if aa == 1 {
		goto b
	}
j:
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 1))) = b(l)
	z = 80
	*I(p.Add(a, v(u(c))+128)) = z
	A = 15060140
	*I(p.Add(a, v(u(c))+124)) = A
	*I(p.Add(a, v(u(c))+116)) = c + 133
	*I(p.Add(a, v(u(c))+120)) = l
	*B(p.Add(a, v(u(c))+32)) = b(l)
	*I(p.Add(a, v(u(c))+28)) = z
	*I(p.Add(a, v(u(c))+24)) = A
	*I(p.Add(a, v(u(c))+16)) = c + 33
	*I(p.Add(a, v(u(c))+20)) = l
	ab = *I(p.Add(a, u(q)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 144, 4)))
	d = m.T0[ac].(func(*base.Module, i, i) i)(m, q, c+116)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if d != 0 {
		goto k
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 72, 4)))
	if af == 3 {
		g = 1
		goto c
	}
	ag = *I(p.Add(a, v(u(l0))+12))
	s = Fn9693(m, 120, ag, 9685386)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if s != 0 {
		goto l
	}
	E = 1
m:
	*I(p.Add(a, u(f))) = s
	g = E
c:
	aV = i(*B(p.Add(a, v(u(c))+32)))
	if aV != 1 {
		goto n
	}
	O = 0
	*I(p.Add(a, v(u(c))+28)) = O
	*B(p.Add(a, v(u(c))+32)) = b(O)
	aW = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, aW)
	a = m.M
n:
	aX = i(*B(p.Add(a, v(u(c))+132)))
	if aX != 1 {
		goto o
	}
	P = 0
	*I(p.Add(a, v(u(c))+128)) = P
	*B(p.Add(a, v(u(c))+132)) = b(P)
	aY = *I(p.Add(a, v(u(c))+116))
	Fn9058(m, aY)
	a = m.M
o:
	switch g {
	case 0, 4:
		goto b
	default:
		n = 1
	}
d:
	m.G0 = c + 224
	return n
p:
	n = 0
	goto d
b:
	Q = x + -1
	if Q != 0 {
		f = f + 4
		x = Q
		goto i
	}
	goto p
f:
	return 0
g:
	g = 1
	goto c
h:
	*I(p.Add(a, u(f))) = aO
	g = 0
	goto c
a:
	aQ = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if aR != 1 {
		goto q
	}
	L = 0
	*I(p.Add(a, v(u(c))+28)) = L
	*B(p.Add(a, v(u(c))+32)) = b(L)
	aS = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, aS)
	a = m.M
q:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 1))))
	if aT != 1 {
		goto r
	}
	N = 0
	*I(p.Add(a, v(u(c))+128)) = N
	*B(p.Add(a, v(u(c))+132)) = b(N)
	aU = *I(p.Add(a, v(u(c))+116))
	Fn9058(m, aU)
	a = m.M
r:
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto f
k:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	an = *I(p.Add(a, u(l1)))
	ao = Fn28755(m, c+16, ak, al, am, an, c+12)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	w = *I(p.Add(a, u(l1)))
	aq = *I(p.Add(a, v(u(c))+12))
	if aq == 0 {
		goto s
	}
	ar = *I(p.Add(a, u(d)))
	as = *I(p.Add(a, v(u(d))+4))
	at = *I(p.Add(a, v(u(d))+8))
	Fn11991(m, w, ar, as, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto g
l:
	e = Fn12990(m, s)
	a = m.M
	C = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 98, 1))) = b(C)
	*I(p.Add(a, u(e))) = 9949400
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8))) = 0
	*I(p.Add(a, v(u(e))+48)) = C
	*I(p.Add(a, v(u(e))+44)) = 15060140
	ai = 257
	*H(p.Add(a, v(u(e))+105)) = h(ai)
	*I(p.Add(a, v(u(e))+80)) = 0
	t = 1
	*B(p.Add(a, v(u(e))+103)) = b(t)
	*B(p.Add(a, v(u(e))+64)) = b(t)
	*J(p.Add(a, v(u(e))+56)) = base.I64_extend_i32_u(i(878768)) | 17179869184
	aj = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aj&4096 != 0 {
		goto t
	}
	D = 3
u:
	*I(p.Add(a, v(u(e))+52)) = D
	E = 4
	goto m
t:
	D = t
	goto u
s:
	if w == 15060140 {
		goto e
	}
	av = *I(p.Add(a, v(u(d))+8))
	if av != 15060140 {
		goto e
	}
	aw = *I(p.Add(a, v(u(c))+16))
	ax = *I(p.Add(a, v(u(c))+20))
	ay = Fn28781(m, w, aw, ax, c+220, c+219)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto e
	}
	aA = *I(p.Add(a, u(l1)))
	aB = *I(p.Add(a, u(d)))
	aC = *I(p.Add(a, v(u(d))+4))
	aD = *I(p.Add(a, v(u(d))+8))
	Fn11991(m, aA, aB, aC, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto g
e:
	aF = *I(p.Add(a, v(u(l0))+12))
	aG = *I(p.Add(a, v(u(c))+16))
	aH = *I(p.Add(a, v(u(c))+20))
	F = Fn52155(m, aF, aG, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	G = 1
	if F == 0 {
		g = G
		goto c
	}
	aJ = *I(p.Add(a, v(u(l0))+12))
	K = Fn9693(m, 128, aJ, 9685386)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if K == 0 {
		g = G
		goto c
	}
	aL = *I(p.Add(a, v(u(c))+20))
	aM = *I(p.Add(a, v(u(c))+24))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aO = Fn11994(m, K, F, aL, aM, aN, 3)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn12294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, c, o, q, x, y, z, A, C, D, E, F, G, H, K i
	var L, N, O, P, Q, f, R, r, S, T, s, U, V, W, g, X i
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an i
	var ao, ap, h, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var t, aD, aE, aF, aG, k, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ i
	var aR, aS, aT, aU, l, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 i
	var a6, e i
	var a7 d
	var a8 j
	_, _ = x, z
	n = 0
	w = m.G0
	c = w - 768
	m.G0 = c
	if l3 == n {
		q = n
		goto i
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	q = base.B2i32(o != 0) & base.B2i32(o != l1)
i:
	x = Fn12283(m, l0, q)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn12285(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 84, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto j
	}
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 84, 4)))
	K = m.T0[H].(func(*base.Module, i) i)(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 1 {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 84, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto c
	}
j:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	R = i(*B(p.Add(a, v(u(l0))+40)))
	if R != 0 {
		goto k
	}
	r = 766
	*I(p.Add(a, v(u(l0))+36)) = r
	*I(p.Add(a, v(u(l0))+28)) = r
	*I(p.Add(a, v(u(l0))+24)) = c
k:
	*I(p.Add(a, v(u(l0))+32)) = f
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	T = i(*B(p.Add(a, v(u(l0))+104)))
	s = Fn12281(m, S, l0+106, l0+24, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = i(*B(p.Add(a, v(u(l0))+106)))
	if V != 1 {
		goto l
	}
	W = i(*B(p.Add(a, v(u(l0))+40)))
	if W != 0 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+36)) = 0
	*J(p.Add(a, v(u(l0))+24)) = 0
m:
	*I(p.Add(a, v(u(l0))+32)) = f
n:
	aT = Fn13798(m, l1, l2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	e = aT
b:
	m.G0 = c + 768
	return e
a:
	return 0
d:
	a5 = Fn13797(m, l1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	e = a5
	goto b
o:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if l == 0 {
		goto p
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	aX = aV & (aW ^ -1)
	*B(p.Add(a, u(l))) = b(aX)
e:
	a0 = i(*B(p.Add(a, v(u(l0))+107)))
	a1 = *I(p.Add(a, u(l1)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 32, 4)))
	a3 = m.T0[a2].(func(*base.Module, i, j, i) i)(m, l1, a8, a0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	e = a3
	goto b
c:
	aj = *I(p.Add(a, u(l0)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 84, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 1 {
		goto q
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	a7 = Fn12279(m, an, l0+106)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = i(*B(p.Add(a, v(u(l0))+106)))
	if ap == 1 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if h == 0 {
		goto r
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	as = aq & (ar ^ -1)
	*B(p.Add(a, u(h))) = b(as)
f:
	av = *I(p.Add(a, u(l1)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 28, 4)))
	ax = m.T0[aw].(func(*base.Module, i, d) i)(m, l1, a7)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	e = ax
	goto b
l:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if g == 0 {
		goto s
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	Z = X & (Y ^ -1)
	*B(p.Add(a, u(g))) = b(Z)
g:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	ae = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 24, 4)))
	ag = m.T0[af].(func(*base.Module, i, i, i, i) i)(m, l1, ac, ad, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = i(*B(p.Add(a, v(u(l0))+40)))
	if ai != 0 {
		goto t
	}
	*I(p.Add(a, v(u(l0))+36)) = 0
	*J(p.Add(a, v(u(l0))+24)) = 0
t:
	*I(p.Add(a, v(u(l0))+32)) = f
	e = ag
	goto b
s:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if aa != 1 {
		goto g
	}
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(ab)
	goto g
q:
	az = *I(p.Add(a, u(l0)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 84, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 4 {
		goto u
	}
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = t
	*I(p.Add(a, v(u(c))+8)) = 9
	*B(p.Add(a, v(u(c))+12)) = b(t)
	*J(p.Add(a, u(c))) = 1
	*I(p.Add(a, v(u(c))+16)) = c + 20
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	aE = Fn12282(m, aD, l0+106, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = i(*B(p.Add(a, v(u(l0))+106)))
	if aG == 1 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if k == 0 {
		goto v
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	aJ = aH & (aI ^ -1)
	*B(p.Add(a, u(k))) = b(aJ)
h:
	aM = *I(p.Add(a, u(l1)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 40, 4)))
	aO = m.T0[aN].(func(*base.Module, i, i) i)(m, l1, aE)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	e = aO
	goto b
r:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if at != 1 {
		goto f
	}
	au = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(au)
	goto f
u:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	a8 = Fn12280(m, aQ, l0+106)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = i(*B(p.Add(a, v(u(l0))+106)))
	if aS != 1 {
		goto o
	}
	goto n
v:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if aK != 1 {
		goto h
	}
	aL = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(aL)
	goto h
p:
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if aY != 1 {
		goto e
	}
	aZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(aZ)
	goto e
}
func Fn13917(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, e, t, ar, D, as, at, au, c, l, av, aw, W, ax, ay, az i
	var X, aA, aB, n, aC, E, aD, aE, aF, d, aG, F, o, w, g, aH i
	var aI, Y, Z, aJ, aK, aL, h, aa, aM, aN, aO, G, ab, aP, ac, aQ i
	var aR, aS, H, q, f, K, aT, aU, ad, aV, aW, ae, af, r, x, aX i
	var L, N, aY, aZ, y, O, a0, P, ag, Q, a1, ah, ai, a2, R, S i
	var z, a3, aj, ak, al, T, k, a4, a5, am, a6, a7, a8, A, C i
	var U, s, an, V, ao, ap j
	aq = m.G0
	e = aq - 32
	m.G0 = e
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	D = *I(p.Add(a, v(u(t))+4))
	if u(ar-D) < 136 {
		goto h
	}
	*I(p.Add(a, v(u(t))+4)) = D + 136
	c = D
i:
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(l)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = l
	U = -4436860832214679552
	*J(p.Add(a, v(u(c))+88)) = U
	s = 0
	*J(p.Add(a, v(u(c))+80)) = s
	*J(p.Add(a, v(u(c))+72)) = U
	*J(p.Add(a, v(u(c))+64)) = U
	an = -4616189618054758400
	*J(p.Add(a, v(u(c))+56)) = an
	*I(p.Add(a, v(u(c))+48)) = l
	*J(p.Add(a, v(u(c))+40)) = s
	V = 1
	*J(p.Add(a, v(u(c))+32)) = V
	*J(p.Add(a, v(u(c))+24)) = V
	*J(p.Add(a, v(u(c))+16)) = an
	*J(p.Add(a, v(u(c))+4)) = s
	av = 255
	*B(p.Add(a, v(u(c))+3)) = b(av)
	*J(p.Add(a, v(u(c))+96)) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(c+102)), 0, 8))) = s
	aw = i(*B(p.Add(a, v(u(c))+2)))
	W = 1
	ax = aw&252 | W
	*B(p.Add(a, v(u(c))+2)) = b(ax)
	ay = 19
	*B(p.Add(a, u(c))) = b(ay)
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 92, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	aB = *I(p.Add(a, v(u(X))+4))
	if aA-aB == W {
		C = l
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+12))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	E = *I(p.Add(a, v(u(n))+4))
	if u(aC-E) < 16 {
		goto j
	}
	*I(p.Add(a, v(u(n))+4)) = E + 16
	d = E
k:
	if d == 0 {
		C = l
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 0
	*J(p.Add(a, v(u(d))+4)) = 0
	*I(p.Add(a, u(d))) = n
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 224, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = aG
	F = e + 12
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e+28)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	ao = 32
	ap = base.I64_extend_i32_u(o)
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8))) = base.I64_extend_i32_u(w)<<(uint(ao)%64) | ap
	g = *I(p.Add(a, v(u(o))+4))
	*J(p.Add(a, u(F))) = base.I64_extend_i32_u(g)<<(uint(ao)%64) | ap
	if g == w {
		goto e
	}
	aH = *I(p.Add(a, u(o)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	Y = 2
	Z = aH + aI<<(uint(Y)%32)
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(Z+i(u(g)>>6)&67108860)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+g&255<<(uint(Y)%32))), 0, 4)))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 109, 1))))
	if aL != 1 {
		G = g
		goto b
	}
	h = g + 1
l:
	if w == h {
		goto m
	}
	aa = 1
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(Z+i(u(h)>>6)&67108860)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+h&255<<2)), 0, 4)))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 109, 1))))
	if aO != aa {
		goto n
	}
	h = h + aa
	goto l
h:
	as = Fn52150(m, t, 136)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		c = as
		goto i
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
a:
	*I(p.Add(a, v(u(c))+96)) = C
	m.G0 = e + 32
	return c
j:
	aD = Fn52150(m, n, 16)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		d = aD
		goto k
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ab = *I(p.Add(a, v(u(e))+16))
	aP = *I(p.Add(a, v(u(e))+28))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 4)))
	if ab == ac {
		goto f
	}
	aQ = *I(p.Add(a, v(u(d))+12))
	aR = *I(p.Add(a, v(u(d))+8))
	aS = *I(p.Add(a, v(u(e))+12))
	H = aS
	q = ab
	f = aQ
	K = aR
p:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 20, 4)))
	ad = 2
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aT+aU<<(uint(ad)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV+q&255<<(uint(ad)%32))), 0, 4)))
	if K != f {
		R = q
		S = f
		z = K
		goto d
	}
	ae = f << 1
	af = 20
	if u(af) < u(ae) {
		goto q
	}
	r = af
r:
	if u(r) <= u(f) {
		R = q
		S = f
		z = f
		goto d
	}
	x = *I(p.Add(a, u(d)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	L = *I(p.Add(a, v(u(x))+4))
	N = r << 2
	if u(aX-L) < u(N) {
		goto s
	}
	*I(p.Add(a, v(u(x))+4)) = L + N
	y = L
t:
	if y != 0 {
		goto u
	}
	C = 0
	goto a
e:
	goto o
b:
	*I(p.Add(a, v(u(F))+4)) = G
	goto e
n:
	G = h + 0
	goto b
m:
	G = w
	goto b
f:
	C = d
	goto a
d:
	a3 = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(a3+z<<2)), 0, 4))) = aW
	aj = 1
	ak = z + aj
	*I(p.Add(a, v(u(d))+8)) = ak
	al = *I(p.Add(a, v(u(e))+24))
	T = *I(p.Add(a, v(u(e))+12))
	k = R + aj
v:
	if al != k {
		goto w
	}
	A = al
x:
	*I(p.Add(a, v(u(e))+16)) = A
	if A != ac {
		H = T
		q = A
		f = S
		K = ak
		goto p
	}
	goto f
q:
	r = ae
	goto r
s:
	aY = Fn52150(m, x, N)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	y = aY
	goto t
u:
	O = *I(p.Add(a, v(u(d))+8))
	if O == 0 {
		goto y
	}
	a0 = *I(p.Add(a, v(u(d))+4))
	P = y
	ag = O
	Q = a0
z:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = a1
	ah = 4
	ai = ag + -1
	if ai != 0 {
		P = P + ah
		ag = ai
		Q = Q + ah
		goto z
	}
y:
	*I(p.Add(a, v(u(d))+12)) = r
	*I(p.Add(a, v(u(d))+4)) = y
	a2 = *I(p.Add(a, v(u(e))+16))
	R = a2
	S = r
	z = O
	goto d
g:
	A = k
	goto x
w:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	am = 2
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a4+a5<<(uint(am)%32)+i(u(k)>>6)&67108860)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6+k&255<<(uint(am)%32))), 0, 4)))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7)), 109, 1))))
	if a8 != 0 {
		k = k + 1
		goto v
	}
	goto g
	goto g
}
func Fn16367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, d, E, F, G, K, o, c, L, N, O, P, Q, q, r, s i
	var R, T, U, V, W, X, Y, Z, t, w, aa, e, ab, f, ac, ad i
	var ae, af, ag, ah, ai, aj, ak, g, al, am, an, ao, ap, aq, ar, as i
	var at, au, av, aw, ax, ay, az, aA, aB, x, aC, aD, aE, aF, aG, aH i
	var l, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW i
	var n, aX, aY, aZ, a0, y, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba i
	var bb, bc, z, bd, be, bf, bg, A i
	var C, bh j
	_, _, _, _, _ = as, aw, aR, a3, bf
	D = m.G0
	d = D - 32
	m.G0 = d
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	G = Fn16374(m, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = l1 + 1
	c = Fn11099(m, l3, E, F, G, o, l1, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c == 0 {
		A = 1
		goto j
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 336, 4)))
	m.T0[O].(func(*base.Module, i, i))(m, c, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 36, 1))))
	if Q&1 != 0 {
		goto e
	}
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if r == q {
		goto k
	}
	s = r + q
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	U = R | T
	*B(p.Add(a, u(s))) = b(U)
e:
	t = *I(p.Add(a, v(u(l3))+24))
	if t == 0 {
		goto l
	}
	w = Fn13080(m, t, c, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if u(w) < 3 {
		goto m
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if ab != 3 {
		goto n
	}
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 76, 1))) = b(f)
	*H(p.Add(a, v(u(e))+68)) = h(f)
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 608, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(e+616)), 0, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(e+624)), 0, 4))) = f
	*I(p.Add(a, v(u(e))+600)) = f
	*I(p.Add(a, v(u(e))+588)) = f
	*I(p.Add(a, v(u(e))+72)) = f
	*B(p.Add(a, v(u(l0))+v(k[18]))) = b(f)
n:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ac
	Fn52178(m, 1067, 0, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
o:
	z = 1
p:
	bd = *I(p.Add(a, u(c)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 16, 4)))
	bf = m.T0[be].(func(*base.Module, i) i)(m, c)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	A = z
j:
	m.G0 = d + 32
	return A
a:
	return 0
k:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if V != 1 {
		goto q
	}
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(W)
	X = m.G1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+384)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = Z
q:
	goto e
c:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 36, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 164, 4)))
	m.T0[aA].(func(*base.Module, i, i))(m, l4, i(u(ay&4096)>>12))
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if x == 0 {
		goto r
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	l = base.B2i32(aC&aD != 0)
f:
	aI = *I(p.Add(a, u(l4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 176, 4)))
	m.T0[aJ].(func(*base.Module, i, i))(m, l4, l&1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, u(l4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 180, 4)))
	aN = m.T0[aM].(func(*base.Module, i) i)(m, l4)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = 0
	aP = Fn16375(m, l3, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	aR = Fn16368(m, d+16, o, aP)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	aT = *I(p.Add(a, v(u(l3))+28))
	if aT != 16 {
		goto d
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 83, 1))))
	if aU&1 != 0 {
		goto d
	}
	aV = Fn16373(m, l3)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if aV&7 == 0 {
		goto d
	}
	n = Fn8999(m, c, 9774000, 9774008, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 4)))
	aZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 2))))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 148, 1))))
	y = -1
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 152, 4)))
	a2 = i(u(aZ)>>(uint(a0)%32)) & i(j(y<<(uint(a1)%32))^j(y))
	*B(p.Add(a, v(u(d))+15)) = b(a2)
	a3 = Fn12956(m, d+16, d+15, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
d:
	a5 = *I(p.Add(a, u(l4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 172, 4)))
	m.T0[a6].(func(*base.Module, i, i))(m, l4, d+16)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
	if -1 < bb {
		goto g
	}
	bc = *I(p.Add(a, v(u(d))+16))
	Fn9058(m, bc)
	a = m.M
g:
	z = 0
	goto p
l:
	ag = *I(p.Add(a, u(c)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 172, 4)))
	ai = m.T0[ah].(func(*base.Module, i) i)(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 247 {
		goto h
	}
	ak = i(*B(p.Add(a, v(u(l3))+36)))
	if ak&1 == 0 {
		goto h
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if g == 0 {
		goto s
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	an = al & (am ^ -1)
	*B(p.Add(a, u(g))) = b(an)
i:
	aq = *I(p.Add(a, u(c)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 32, 4)))
	as = m.T0[ar].(func(*base.Module, i, j, i) i)(m, c, 1, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
m:
	if w == 0 {
		goto c
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 72, 4)))
	if af != 3 {
		goto c
	}
	goto o
h:
	au = *I(p.Add(a, u(c)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 136, 4)))
	aw = m.T0[av].(func(*base.Module, i) i)(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
s:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if ao != 1 {
		goto i
	}
	ap = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(ap)
	goto i
r:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if aE == 1 {
		aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))))
		l = aF
		goto f
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 1690, 1))))
	l = aH
	goto f
b:
	a8 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
	if -1 < a9 {
		goto t
	}
	ba = *I(p.Add(a, v(u(d))+16))
	Fn9058(m, ba)
	a = m.M
t:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto a
}
func Fn16998(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, c, L, N, O, P, Q, R, S, T, U, V, t, W, h, k i
	var l, X, Y, w, Z, aa, ab, e, d, ac, ad, ae, af, ag, ah, ai i
	var f, aj, x, ak, al, n, am, an, ao, y, z, A, C, D, ap, aq i
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG i
	var aH, aI, aJ, aK, aL, aM, o, aN, aO, aP, q, E, aQ, aR, aS, F i
	var G, r, aT, aU, aV, g, s, H, aW, aX, aY i
	var aZ, a0, a1, a2 j
	_ = at
	K = m.G0
	c = K - 32
	m.G0 = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 236, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 228, 4)))
	R = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 664, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	Fn16999(m, c+16, N, Q, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	t = 0
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	switch W {
	case 0:
		g = 1
		goto c
	case 1:
		goto h
	case 2:
		goto i
	default:
		e = t
		d = t
	}
d:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if ac == 0 {
		goto j
	}
	ad = i(*B(p.Add(a, v(u(l0))+216)))
	ae = *I(p.Add(a, v(u(l0))+212))
	z = ad
	A = ae
k:
	C = z ^ 1
	if base.B2i32(e == 0)&C != 0 {
		goto l
	}
	if (C|base.B2i32(A != e))&1 != 0 {
		goto m
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = d
	D = *I(p.Add(a, v(u(l0))+220))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 28, 4)))
	m.T0[aq].(func(*base.Module, i, i))(m, D, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto n
	}
	G = 0
	*B(p.Add(a, v(u(l0))+106)) = b(G)
	r = G
e:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 4)))
	m.T0[aU].(func(*base.Module, i))(m, d)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	g = r
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	H = 0
	*I(p.Add(a, v(u(c))+20)) = H
	if s == H {
		goto o
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4)))
	m.T0[aX].(func(*base.Module, i))(m, s)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
o:
	m.G0 = c + 32
	return g
b:
	return 0
f:
	F = 1
	if d == 0 {
		g = F
		goto c
	}
	r = F
	goto e
a:
	aM = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if o == 0 {
		goto p
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	m.T0[aO].(func(*base.Module, i))(m, o)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
p:
	q = *I(p.Add(a, v(u(c))+20))
	E = 0
	*I(p.Add(a, v(u(c))+20)) = E
	if q == E {
		goto q
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	m.T0[aR].(func(*base.Module, i))(m, q)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
q:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto b
i:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	k = 0
	*I(p.Add(a, v(u(c))+20)) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if l == k {
		e = k
		d = h
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = h
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+-48)), 0, 4)))
	w = l + Y
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 4)))
	aZ = m.T0[aa].(func(*base.Module, i) j)(m, w)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = base.I32_wrap_i64(aZ)
	d = h
	goto d
h:
	g = 0
	goto c
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = d
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+28)) = d
	f = Fn9012(m, 20)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = 0
	*J(p.Add(a, v(u(f))+4)) = 0
	if ah != 0 {
		goto r
	}
	x = 10842616
s:
	*I(p.Add(a, u(f))) = x
	ak = 0
	al = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = al
	n = *I(p.Add(a, v(u(l0))+220))
	*I(p.Add(a, v(u(l0))+220)) = f
	if n == ak {
		goto t
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	m.T0[an].(func(*base.Module, i))(m, n)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
t:
	y = 1
	*B(p.Add(a, v(u(l0))+216)) = b(y)
	*I(p.Add(a, v(u(l0))+212)) = e
	z = y
	A = e
	goto k
r:
	x = 10842696
	goto s
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = d
	aE = *I(p.Add(a, u(l0)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 664, 4)))
	aG = m.T0[aF].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = i(*B(p.Add(a, v(u(l0))+216)))
	if aI != 0 {
		goto u
	}
	*I(p.Add(a, v(u(c))+28)) = d
	Fn10997(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	as = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	if as != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	at = Fn9042(m, i(a0))
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 664, 4)))
	ax = m.T0[aw].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto g
	}
	Fn25232(m, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = d
	Fn9043(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	r = 1
	goto e
g:
	aA = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = d
		{
			m.ExcTag = u(aA)
			m.ExcVals[0] = v(a1)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*I(p.Add(a, v(u(c))+28)) = d
	aK = *I(p.Add(a, v(u(l0))+212))
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, v(u(c))+4)) = aK
	*I(p.Add(a, u(c))) = aG
	Fn52178(m, 4034, 0, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn18067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var at, c, t, n, Q, w, d, R, o, g, au, T, av, aw, x, ax i
	var ay, U, az, y, aA, aB, z, aC, e, V, W, h, aD, X, aE, aF i
	var A, Y, aG, aH, C, Z, D, aa, q, E, ab, ac, ad, ae, k, aI i
	var r, af, aJ, F, aK, ag, aL, aM, G, ah, H, ai, s, K, aj, ak i
	var al, am, L, aN, an, aO, aP, aQ, l, aR, ao, aS, aT, N, O, ap i
	var aU, aV, aW, aX, P, aY, f i
	var aq, ar, as, aZ, a0 j
	at = m.G0
	c = at - 16
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if t == n {
		w = t
		goto m
	}
	Q = t + 1
	*I(p.Add(a, u(l1))) = Q
	w = Q
m:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	*I(p.Add(a, u(c))) = l0
	if w != n {
		goto n
	}
	P = n
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 11
	aY = *I(p.Add(a, v(u(l1))+4))
	f = P - aY
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = f
a:
	m.G0 = c + 16
	return
n:
	d = w
	R = n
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
	au = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	T = *I(p.Add(a, v(u(g))+12))
	if 0 < au-T {
		x = T
		goto r
	}
	Fn17613(m, g, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	aw = *I(p.Add(a, v(u(g))+12))
	x = aw
r:
	*I(p.Add(a, v(u(g))+12)) = x + 1
	ax = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(ax)
	aq = *J(p.Add(a, v(u(c))+8))
	ar = aq + 1
	*J(p.Add(a, v(u(c))+8)) = ar
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if ay != 0 {
		goto a
	}
	U = *I(p.Add(a, u(c)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	y = az + (base.I32_wrap_i64(aq) ^ -1)
	*I(p.Add(a, v(u(U))+12)) = y
	as = ar&4294967295 + -1
	if l3 == 0 {
		goto s
	}
	aA = Fn18077(m, l2, y, as)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA != 0 {
		goto a
	}
t:
	*I(p.Add(a, v(u(l0))+24)) = 16
	aW = *I(p.Add(a, u(l1)))
	aX = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = aW - aX
	goto a
s:
	aU = Fn18079(m, l2, y, as)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if aU != 0 {
		goto a
	}
	goto t
u:
	*I(p.Add(a, v(u(l0))+24)) = 9
	f = e
	goto c
d:
	O = *I(p.Add(a, u(l1)))
	ap = *I(p.Add(a, v(u(l1))+8))
	if O != ap {
		d = O
		R = ap
		goto o
	}
	P = O
	goto f
q:
	if 31 < u(o) {
		goto v
	}
	if o == 0 {
		P = d
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 12
	aP = *I(p.Add(a, v(u(l1))+4))
	f = d - aP
	goto c
p:
	z = d + 1
	*I(p.Add(a, u(l1))) = z
	aC = *I(p.Add(a, v(u(l1))+4))
	e = d - aC
	if z == R {
		goto g
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 10041792, 1))))
	if W == 0 {
		goto w
	}
	*I(p.Add(a, u(l1))) = d + 2
	h = *I(p.Add(a, u(c)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	X = *I(p.Add(a, v(u(h))+12))
	if 0 < aD-X {
		A = X
		goto x
	}
	Fn17613(m, h, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	aF = *I(p.Add(a, v(u(h))+12))
	A = aF
x:
	*I(p.Add(a, v(u(h))+12)) = A + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(W)
	aZ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+8)) = aZ + 1
	goto d
b:
	return
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 10
	f = e
	goto c
w:
	if V != 117 {
		goto g
	}
	*I(p.Add(a, u(l1))) = d + 2
	Y = 0
	aG = *I(p.Add(a, u(l1)))
	aH = *I(p.Add(a, v(u(l1))+8))
	C = Y
	Z = Y
y:
	D = aG + C
	if D == aH {
		goto h
	}
	aa = -48
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if u((q+aa)&255) < 10 {
		E = aa
		goto i
	}
	if 6 <= u((q+-65)&255) {
		goto z
	}
	E = -55
i:
	ab = 1
	*I(p.Add(a, u(l1))) = D + ab
	ac = 4
	ad = Z<<(uint(ac)%32) + q + E
	ae = C + ab
	if ae != ac {
		C = ae
		Z = ad
		goto y
	}
	k = ad
A:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if aI != 0 {
		goto a
	}
	if k&-2048 != 55296 {
		an = k
		goto j
	}
	if 56319 < u(k) {
		goto u
	}
	r = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, v(u(l1))+8))
	if r == af {
		goto e
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if aJ != 92 {
		goto e
	}
	F = r + 1
	*I(p.Add(a, u(l1))) = F
	if F == af {
		goto e
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if aK == 117 {
		goto B
	}
e:
	*I(p.Add(a, v(u(l0))+24)) = 9
	f = e
	goto c
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = e
	*I(p.Add(a, v(u(l0))+24)) = 8
	k = 0
	goto A
z:
	if 6 <= u((q+-97)&255) {
		goto h
	}
	E = -87
	goto i
j:
	Fn17629(m, c, an)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto d
B:
	*I(p.Add(a, u(l1))) = r + 2
	ag = 0
	aL = *I(p.Add(a, u(l1)))
	aM = *I(p.Add(a, v(u(l1))+8))
	G = ag
	ah = ag
C:
	H = aL + G
	if H == aM {
		goto k
	}
	ai = -48
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if u((s+ai)&255) < 10 {
		K = ai
		goto l
	}
	if 6 <= u((s+-65)&255) {
		goto D
	}
	K = -55
l:
	aj = 1
	*I(p.Add(a, u(l1))) = H + aj
	ak = 4
	al = ah<<(uint(ak)%32) + s + K
	am = G + aj
	if am != ak {
		G = am
		ah = al
		goto C
	}
	L = al
E:
	aN = *I(p.Add(a, v(u(l0))+24))
	if aN != 0 {
		goto a
	}
	if 4294966271 < u(L+-57344) {
		goto F
	}
	*I(p.Add(a, v(u(l0))+24)) = 9
	f = e
	goto c
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = e
	*I(p.Add(a, v(u(l0))+24)) = 8
	L = 0
	goto E
D:
	if 6 <= u((s+-97)&255) {
		goto k
	}
	K = -87
	goto l
F:
	an = k<<10 + L + -56613888
	goto j
v:
	*I(p.Add(a, u(l1))) = d + 1
	aQ = i(*B(p.Add(a, u(d))))
	l = *I(p.Add(a, u(c)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	ao = *I(p.Add(a, v(u(l))+12))
	if 0 < aR-ao {
		N = ao
		goto G
	}
	Fn17613(m, l, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	aT = *I(p.Add(a, v(u(l))+12))
	N = aT
G:
	*I(p.Add(a, v(u(l))+12)) = N + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(aQ)
	a0 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+8)) = a0 + 1
	goto d
}
func Fn18167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ap, G, aq, ar, n, as, H, at, J, au, av, w, aw, K, ax, ay i
	var L, az, aA, N, aB, x, y, O, d, z, h, c, aC, A, P, k i
	var Q, o, aD, C, R, T, V, q, W, r, X, Y, s, Z, aa, l i
	var ab, D, ac, t, ad, E, aE, aF, ae, af, ag, aG, aH, ah, ai, aj i
	var ak, e, f, g, F, aI, aJ, al, am, an, aK, aL, aM, aN i
	var aO, ao, aP j
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 148, 4)))
	n = m.T0[ar].(func(*base.Module, i, i) i)(m, G, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if n != 0 {
		goto l
	}
	H = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(H)
	if H == 0 {
		goto d
	}
e:
	return 0
f:
	y = *I(p.Add(a, u(n)))
	O = *I(p.Add(a, v(u(n))+4))
	d = y + O
	z = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if O != 0 {
		goto m
	}
	e = y
	f = 0
	g = z
a:
	if u(d) <= u(e) {
		am = e
		goto n
	}
	F = e
o:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 10104864, 1))))
	if aJ != 254 {
		goto g
	}
	al = F + 1
	if al != d {
		F = al
		goto o
	}
	am = d
n:
	an = g - z
	if f|base.B2i32(an < 0) != 0 {
		goto g
	}
	aK = *I(p.Add(a, u(n)))
	aL = *I(p.Add(a, v(u(n))+4))
	if u(aK+aL) <= u(am) {
		goto p
	}
g:
	aM = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aM)
	goto e
d:
	az = *I(p.Add(a, v(u(l0))+44))
	aA = i(*B(p.Add(a, v(u(l0))+40)))
	if aA != 1 {
		goto q
	}
	N = 0
	*I(p.Add(a, v(u(l0))+36)) = N
	*B(p.Add(a, v(u(l0))+40)) = b(N)
	aB = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, aB)
	a = m.M
q:
	x = 0
	*B(p.Add(a, v(u(l0))+40)) = b(x)
	*I(p.Add(a, v(u(l0))+36)) = x
	*I(p.Add(a, v(u(l0))+28)) = x
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = az
	return l0 + 24
l:
	aO = j(*U(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))))
	ao = j(v(aO*3) >> 2)
	at = m.G1
	J = *I(p.Add(a, base.MemoryEA(m, v(u(at+384)), 0, 4)))
	aP = j(*U(p.Add(a, base.MemoryEA(m, v(u(J)), 1504, 4))))
	if v(aP) < v(ao) {
		goto r
	}
	w = l0 + 160
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	K = base.I32_wrap_i64(ao)
	if u(K) < u(aw) {
		goto f
	}
	ax = Fn28750(m, w, K)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax == 0 {
		goto f
	}
	L = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(L)
	if L != 0 {
		goto e
	}
	goto d
b:
	return 0
r:
	au = Fn18164(m, l0, J, 1054362)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	return au
m:
	h = y
	c = z
h:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(aC)), 10104864, 1))))
	if A != -2 {
		goto s
	}
	P = h + 1
	if P != d {
		h = P
		goto h
	}
	t = 0
c:
	e = d
	f = t
	g = c
	goto a
i:
	ak = 1
	e = aj + ak
	f = ak
	g = c
	goto a
j:
	e = ah
	f = 0
	g = ai
	goto a
t:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(ad)
	aG = i(u(s) >> 2)
	*B(p.Add(a, v(u(c))+1)) = b(aG)
	aH = i(u(s) >> 10)
	*B(p.Add(a, u(c))) = b(aH)
	ah = l + 1
	ai = c + Z + 3
	goto j
k:
	e = l
	f = ag
	g = c
	goto a
u:
	if ab == 61 {
		goto t
	}
	ag = 1
	goto k
v:
	ah = l + 1
	ai = ae
	goto j
w:
	ad = s << 6
	if D < 0 {
		goto u
	}
	if r <= -1 {
		ag = k
		goto k
	}
	E = ad + D
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(E)
	aE = i(u(E) >> 8)
	*B(p.Add(a, v(u(c))+1)) = b(aE)
	aF = i(u(E) >> 16)
	*B(p.Add(a, u(c))) = b(aF)
	ae = c + 3
	af = l + 1
	if u(af) < u(d) {
		h = af
		c = ae
		goto h
	}
	goto v
s:
	k = 1
	if A < 0 {
		e = h
		f = k
		g = c
		goto a
	}
	Q = h + 1
	if u(d) <= u(Q) {
		aj = h
		goto i
	}
	o = Q
x:
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(aD)), 10104864, 1))))
	if C != -2 {
		goto y
	}
	R = o + 1
	if R != d {
		o = R
		goto x
	}
	t = k
	goto c
y:
	if !(0 <= C) {
		e = o
		f = k
		g = c
		goto a
	}
	T = o + 1
	if !(u(T) < u(d)) {
		V = 1
		e = o + V
		f = V
		g = c
		goto a
	}
	q = T
z:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(W)), 10104864, 1))))
	if r != -2 {
		goto A
	}
	X = q + 1
	if X != d {
		q = X
		goto z
	}
	t = k
	goto c
A:
	Y = C<<6 + A<<12
	if r < 0 {
		goto B
	}
	s = Y + r
	Z = -1
C:
	aa = q + 1
	if u(d) <= u(aa) {
		aj = q
		goto i
	}
	l = aa
D:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(ab)), 10104864, 1))))
	if D != -2 {
		goto w
	}
	ac = l + 1
	if ac != d {
		l = ac
		goto D
	}
	t = k
	goto c
B:
	if W != 61 {
		e = q
		f = k
		g = c
		goto a
	}
	s = Y
	Z = -2
	goto C
p:
	aN = 0
	*B(p.Add(a, v(u(l0))+106)) = b(aN)
	*I(p.Add(a, v(u(l0))+164)) = an
	return w
}
func Fn18822(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, x, y, z, h, A, g, l, e, B, C, E, n, F, G i
	var H, K, L, N, O, P, Q, R, T, U, V, c, W, X, Y, Z i
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap i
	var aq, o, f, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD i
	var aE, aF, aG, aH, aI, q, aJ, r i
	var s, t, aK, aL, aM, aN j
	var aO d
	w = m.G0
	b = w - 80
	m.G0 = b
	x = Fn18717(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		r = 1
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 10836944
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = s
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = z
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	g = b + 12
	l = b + 36
	e = h
i:
	if e == h+A<<5 {
		goto j
	}
	*I(p.Add(a, v(u(b))+4)) = 10836944
	t = 0
	*J(p.Add(a, v(u(b))+8)) = t
	*J(p.Add(a, v(u(b))+16)) = t
	B = *I(p.Add(a, k[19]))
	*I(p.Add(a, v(u(b))+24)) = B
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 8))) = 1090921693184
	*I(p.Add(a, v(u(b))+56)) = 10839004
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	n = Fn9782(m, b+68, C, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *I(p.Add(a, v(u(b))+12))
	H = *I(p.Add(a, v(u(b))+16))
	K = *I(p.Add(a, v(u(b))+56))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, b+56)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	P = Fn28843(m, b+4, (H-G)>>2, N)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 79, 1))))
	if -1 < am {
		goto k
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ao = *I(p.Add(a, v(u(b))+76))
	Fn9018(m, an, ao&2147483647)
	a = m.M
k:
	if P != 0 {
		goto e
	}
	ap = *I(p.Add(a, v(u(b))+12))
	aq = *I(p.Add(a, v(u(b))+16))
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	o = 16
	f = Fn52206(m, o, o)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto l
	}
	if f == 0 {
		goto m
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = aO
	*I(p.Add(a, u(f))) = 10035608
	*I(p.Add(a, v(u(f))+4)) = 0
m:
	at = Fn28843(m, b+4, (aq-ap)>>2, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at != 0 {
		goto e
	}
	av = *I(p.Add(a, v(u(b))+36))
	aw = *I(p.Add(a, v(u(b))+40))
	ax = *I(p.Add(a, v(u(b))+4))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 24, 4)))
	az = m.T0[ay].(func(*base.Module, i) i)(m, b+4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	aB = Fn28843(m, b+28, (aw-av)>>2, az)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+56)) = g
	Fn12948(m, b+56)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aB == 0 {
		e = e + 32
		goto i
	}
f:
	q = 1
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = l
	Fn12948(m, b+56)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	r = q
h:
	m.G0 = b + 80
	return r
a:
	return 0
e:
	*I(p.Add(a, v(u(b))+56)) = g
	Fn12948(m, b+56)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto f
c:
	aF = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = l
	Fn12948(m, b+52)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto a
b:
	aD = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = g
	Fn12948(m, b+52)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto c
j:
	c = Fn9646(m, b+56, 113420)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	X = *I(p.Add(a, v(u(b))+28))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 24, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, b+28)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto g
	}
	ab = Fn28845(m, l1, c, Z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto g
	}
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ah {
		goto o
	}
	ai = *I(p.Add(a, u(c)))
	aj = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
o:
	if ab != 0 {
		goto f
	}
	ak = Fn18722(m, l0, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	q = ak
	goto n
d:
	R = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 79, 1))))
	if -1 < T {
		goto p
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	V = *I(p.Add(a, v(u(b))+76))
	Fn9018(m, U, V&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto b
g:
	ad = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ae {
		goto q
	}
	af = *I(p.Add(a, u(c)))
	ag = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, af, ag&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto c
l:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn19109(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, d, ah, l, ai, q, r, aj, A, C, ak, al, n, am, N, an i
	var O, e, ao, ap, aq, ar, P, f, as, at, au, av, aw, ax, ay, az i
	var Q, s, aA, R, aB, aC, aD, aE, aF, D, o, t, g, aG, aH, S i
	var T, aI, aJ, aK, h, U, aL, aM, aN, E, V, aO, W, aP, F, G i
	var w, aQ, aR, X, aS, c, aT, aU, H, aV, aW, aX, aY, x, aZ, a0 i
	var a1, a2, a3, Y, a4, a5, a6, a7, a8, Z, K, a9, ba, L, aa, k i
	var bb, bc, ab, bd, be, bf, y, ac, bg, ad, bh, bi, bj, bk, z i
	var ae, af, bl j
	_ = a2
	ag = m.G0
	d = ag - 32
	m.G0 = d
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	l = Fn27419(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4))) = l
	if l != 1 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4))) = l0 + 164
k:
	N = 1
	an = *I(p.Add(a, v(u(l0))+120))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 12, 4)))
	if O == 0 {
		s = N
		goto e
	}
	e = O
l:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 4)))
	if ao != 0 {
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 568, 4)))
	if ap != 0 {
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 572, 4)))
	if aq != 0 {
		goto b
	}
	ar = *I(p.Add(a, v(u(e))+352))
	if ar != 0 {
		goto b
	}
	P = e
m:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if f != 0 {
		goto n
	}
	s = 0
e:
	aA = *I(p.Add(a, v(u(l0))+120))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 16, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 40, 4)))
	aD = m.T0[aC].(func(*base.Module, i) i)(m, R)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+105)) = b(s)
	aF = *I(p.Add(a, v(u(l0))+168))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = aD + 32
	D = d + 12
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	ae = 32
	af = base.I64_extend_i32_u(o)
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 8))) = base.I64_extend_i32_u(t)<<(uint(ae)%64) | af
	g = *I(p.Add(a, v(u(o))+4))
	*J(p.Add(a, u(D))) = base.I64_extend_i32_u(g)<<(uint(ae)%64) | af
	if g == t {
		goto f
	}
	aG = *I(p.Add(a, u(o)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	S = 2
	T = aG + aH<<(uint(S)%32)
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(T+i(u(g)>>6)&67108860)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+g&255<<(uint(S)%32))), 0, 4)))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 109, 1))))
	if aK != 1 {
		E = g
		goto d
	}
	h = g + 1
o:
	if t == h {
		goto p
	}
	U = 1
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(T+i(u(h)>>6)&67108860)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL+h&255<<2)), 0, 4)))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 109, 1))))
	if aN != U {
		goto q
	}
	h = h + U
	goto o
a:
	return 0
c:
	m.G0 = d + 32
	return z
g:
	z = 1
	goto c
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4))) = 0
	goto g
j:
	q = l << 2
	if u(q) < u(l) {
		goto h
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	A = *I(p.Add(a, v(u(r))+4))
	C = (q + 7) & -8
	if u(aj-A) < u(C) {
		goto r
	}
	*I(p.Add(a, v(u(r))+4)) = A + C
	n = A
s:
	if n == 0 {
		goto h
	}
	if l == 0 {
		goto i
	}
	if q == 0 {
		goto i
	}
	base.MemoryFill(m, n, i(0), q)
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4))) = n
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, v(u(l0))+164)) = am
	goto k
r:
	ak = Fn52150(m, r, C)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	n = ak
	goto s
t:
	s = N
	goto e
b:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 520, 4)))
	if Q != 0 {
		e = Q
		goto l
	}
	goto t
n:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	au = m.T0[at].(func(*base.Module, i) i)(m, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 3 {
		goto b
	}
	aw = *I(p.Add(a, u(f)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, f)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 2 {
		P = f
		goto m
	}
	goto b
u:
	V = *I(p.Add(a, v(u(d))+16))
	aO = *I(p.Add(a, v(u(d))+28))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 8, 4)))
	if V != W {
		goto v
	}
	z = 0
	goto c
f:
	goto u
d:
	*I(p.Add(a, v(u(D))+4)) = E
	goto f
q:
	E = h + 0
	goto d
p:
	E = t
	goto d
v:
	aP = *I(p.Add(a, v(u(d))+12))
	F = aP
	G = V
	w = 0
w:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	X = 2
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+aR<<(uint(X)%32)+i(u(G)>>6)&67108860)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(aS+G&255<<(uint(X)%32))), 0, 4)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 105, 1))))
	if aT != 1 {
		goto x
	}
	aU = 1
	*B(p.Add(a, v(u(l0))+105)) = b(aU)
x:
	H = aF + w<<2
	aV = *I(p.Add(a, u(c)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 84, 4)))
	aX = m.T0[aW].(func(*base.Module, i) i)(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	x = Fn13322(m, c, aX)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = x
	if x == 0 {
		goto g
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 664, 4)))
	a2 = m.T0[a1].(func(*base.Module, i, i) i)(m, x, c)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Y = *I(p.Add(a, u(H)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 668, 4)))
	m.T0[a5].(func(*base.Module, i, i))(m, Y, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, u(H)))
	if s != 0 {
		Z = 1
		goto y
	}
	a8 = i(*B(p.Add(a, v(u(c))+105)))
	Z = a8
y:
	K = 1
	a9 = Z & K
	*B(p.Add(a, base.MemoryEA(m, v(u(a7)), 105, 1))) = b(a9)
	ba = *I(p.Add(a, v(u(d))+16))
	L = *I(p.Add(a, v(u(d))+12))
	aa = *I(p.Add(a, v(u(d))+24))
	k = ba + K
z:
	if aa == k {
		y = aa
		goto A
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 4)))
	ab = 2
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bb+bc<<(uint(ab)%32)+i(u(k)>>6)&67108860)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd+k&255<<(uint(ab)%32))), 0, 4)))
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(be)), 109, 1))))
	if bf != 0 {
		k = k + 1
		goto z
	}
	y = k + 0
A:
	*I(p.Add(a, v(u(d))+16)) = y
	if y != W {
		F = L
		G = y
		w = w + K
		goto w
	}
	ac = 0
	if w != 0 {
		z = ac
		goto c
	}
	bg = i(*B(p.Add(a, v(u(c))+98)))
	*B(p.Add(a, v(u(l0))+98)) = b(bg)
	bl = *J(p.Add(a, v(u(c))+44))
	*J(p.Add(a, v(u(l0))+44)) = bl
	ad = 52
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(c+ad)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+ad)), 0, 4))) = bh
	bi = i(*B(p.Add(a, v(u(c))+104)))
	*B(p.Add(a, v(u(l0))+104)) = b(bi)
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	*B(p.Add(a, v(u(l0))+107)) = b(bj)
	bk = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, v(u(l0))+80)) = bk
	z = ac
	goto c
}
func Fn20480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, c, ae, f, af, D, ag, ah, t, E, q, F, ai, G, k i
	var H, aj, w, ak, K, L, d, al, am, an, ao, ap, N, aq, ar, O i
	var as, at, x, P, y, l, e, n, Q, au, R, av, T, V, r, o i
	var aw, g, ax, W, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var aK, h, aL, aM, aN, aO, aP, aQ, aR, aS, X, Y, z, aT, aU, aV i
	var aW, aX, aY, Z, aZ, a0, aa, a1, a2, A, a3, C, a4, a5, a6, s i
	var a7, a8, a9, ab i
	var ba, bb, bc, bd, be, bf, bg, ac j
	_, _, _, _, _, _, _, _ = ah, ak, at, aE, aJ, aT, aW, a3
	ad = m.G0
	b = ad - 32
	m.G0 = b
	c = Fn20475(m, b+4, l2, l3)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 153
	*I(p.Add(a, v(u(b))+20)) = 509611
	f = l0 + 16
	*I(p.Add(a, v(u(b))+16)) = f
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if af&15 != 0 {
		goto l
	}
	D = 0
	ag = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(D), base.Ui32(i(10))))
	if ag == D {
		goto m
	}
l:
	ah = Fn9547(m, f, 0)
	a = m.M
m:
	t = l0 + 4
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if E == 0 {
		goto g
	}
	q = E
	F = t
n:
	ai = Fn20499(m, q+16, c)
	a = m.M
	G = base.I32_extend8_s(ai)
	if G < 0 {
		goto o
	}
	k = q
p:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(u(G)>>29)&4)), 0, 4)))
	if H != 0 {
		q = H
		F = k
		goto n
	}
	if k == t {
		goto g
	}
	aj = Fn20499(m, c, k+16)
	a = m.M
	if -1 < base.I32_extend8_s(aj) {
		w = k
		goto q
	}
g:
	w = t
q:
	ak = Fn9550(m, f)
	a = m.M
	K = 1
	L = l0 + 4
	if w != L {
		s = K
		goto c
	}
	d = Fn9013(m, 240, 9685386)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		h = 0
		goto b
	}
	if d == 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10212420
	am = Fn14984(m, d+4)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 4))) = d
	N = Fn15020(m, am, l1, 31536000)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		h = d
		goto b
	}
	if N != 0 {
		C = d
		goto h
	}
	*I(p.Add(a, v(u(b))+24)) = 223
	*I(p.Add(a, v(u(b))+20)) = 509611
	*I(p.Add(a, v(u(b))+16)) = f
	ar = i(*B(p.Add(a, u(f))))
	if ar&15 != 0 {
		goto t
	}
	O = 0
	as = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(O), base.Ui32(i(10))))
	if as == O {
		goto u
	}
t:
	at = Fn9547(m, f, 0)
	a = m.M
u:
	x = l0 + 4
	P = *I(p.Add(a, v(u(l0))+4))
	if P != 0 {
		goto v
	}
	r = x
	o = x
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = r
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if aw != 0 {
		A = d
		goto w
	}
	g = Fn20477(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto i
	}
	W = g + 16
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if ay < 0 {
		goto x
	}
	bb = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = bb
	az = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 4))) = az
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4))) = d
	Z = 0
z:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = aZ
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = g
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	if aa == 0 {
		goto A
	}
	*I(p.Add(a, u(l0))) = aa
A:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn13373(m, a1, g)
	a = m.M
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = a2 + 1
	A = Z
w:
	a3 = Fn9550(m, f)
	a = m.M
	if A != 0 {
		C = A
		goto h
	}
	s = 0
c:
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < a7 {
		goto B
	}
	a8 = *I(p.Add(a, u(c)))
	a9 = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, a8, a9&2147483647)
	a = m.M
B:
	ab = base.B2i32(w == L) & s
C:
	m.G0 = b + 32
	return ab
h:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 4, 4)))
	m.T0[a5].(func(*base.Module, i))(m, C)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	s = N
	goto c
f:
	X = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	if X == 0 {
		goto D
	}
	m.ExcPending = 1
a:
	return 0
j:
	aP = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aQ {
		goto E
	}
	aR = *I(p.Add(a, u(c)))
	aS = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aR, aS&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto f
o:
	k = F
	goto p
b:
	aL = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if h == 0 {
		goto F
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	m.T0[aN].(func(*base.Module, i))(m, h)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
F:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto j
r:
	*I(p.Add(a, u(b))) = 4
	Fn52178(m, 1037, 1024, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		h = d
		goto b
	}
	s = K
	goto c
s:
	ao = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9016(m, d)
	a = m.M
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto j
v:
	l = x
	n = P
	y = l
	e = n
k:
	Q = e + 16
	au = Fn20499(m, c, Q)
	a = m.M
	if -1 < base.I32_extend8_s(au) {
		goto G
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if R != 0 {
		l = e
		n = R
		y = l
		e = n
		goto k
	}
	r = e
	o = e
	goto d
H:
	r = e
	o = T
	goto d
G:
	av = Fn20499(m, Q, c)
	a = m.M
	if -1 < base.I32_extend8_s(av) {
		r = e
		o = y
		goto d
	}
	T = e + 4
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if V != 0 {
		l = T
		n = V
		y = l
		e = n
		goto k
	}
	goto H
i:
	aI = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aJ = Fn12971(m, b+16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		h = d
		goto b
	}
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	h = d
	goto b
x:
	aA = *I(p.Add(a, u(c)))
	aB = *I(p.Add(a, v(u(c))+4))
	Fn20482(m, W, aA, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto I
	}
	goto y
e:
	aH = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, g)
	a = m.M
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto i
I:
	aD = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	if aD != 0 {
		m.ExcPending = 1
		goto e
	}
	m.G0 = b
	aE = Fn9042(m, i(bc))
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto e
	}
	Fn9043(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto e
	}
	Z = d
	goto z
D:
	Y = i(ac)
	m.G0 = b
	z = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 10212392
	*I(p.Add(a, u(z))) = 0
	aT = Fn9026(m, Y)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	if aV != 2 {
		goto J
	}
	aW = Fn9042(m, Y)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ab = 1
	goto C
J:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
}
func Fn20754(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, c, x, d, y, g, z, A, C, D, E, F, G, H, K, h i
	var o, L, N, O, P, Q, R, T, k, q, U, V, W, X, Y, Z i
	var aa, r, ab, e, ac, ad, ae, l, af, ag, ah, ai, aj, ak, al, am i
	var an, ao, ap, aq, ar, s, as, at, au, av, aw, t, ax, f, ay, n i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR j
	_, _, _, _, _ = D, G, ah, ak, aC
	w = m.G0
	c = w - 32
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if x == 0 {
		goto c
	}
	d = Fn9646(m, c+12, 168059)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = Fn52206(m, 20, 16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto i
	}
	if g == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = 0
	C = *I(p.Add(a, v(u(l0))+32))
	D = Fn9646(m, g+8, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto k
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 0
	G = Fn28845(m, l1, d, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto l
	}
	k = *I(p.Add(a, u(c)))
	q = 0
	*I(p.Add(a, u(c))) = q
	if k == q {
		goto d
	}
	if k == 0 {
		goto d
	}
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 19, 1))))
	if -1 < U {
		goto m
	}
	V = *I(p.Add(a, v(u(k))+8))
	W = *I(p.Add(a, v(u(k))+16))
	Fn9018(m, V, W&2147483647)
	a = m.M
m:
	Fn9058(m, k)
	a = m.M
d:
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < X {
		goto c
	}
	Y = *I(p.Add(a, u(d)))
	Z = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
c:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if aa == 0 {
		goto e
	}
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(r)
	*I(p.Add(a, v(u(c))+24)) = r
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	Fn25498(m, 0, c+12, l0+36)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	e = Fn9646(m, c, 130289)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *I(p.Add(a, v(u(c))+16))
	ae = *I(p.Add(a, v(u(c))+12))
	l = Fn52206(m, 20, 16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto n
	}
	if l == 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = 0
	ah = Fn9782(m, l+8, ae, ad)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto p
	}
o:
	ak = Fn28845(m, l1, e, l)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto f
	}
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < at {
		goto q
	}
	au = *I(p.Add(a, u(e)))
	av = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, au, av&2147483647)
	a = m.M
q:
	aw = i(*B(p.Add(a, v(u(c))+28)))
	if aw != 1 {
		goto e
	}
	t = 0
	*I(p.Add(a, v(u(c))+24)) = t
	*B(p.Add(a, v(u(c))+28)) = b(t)
	ax = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, ax)
	a = m.M
e:
	f = Fn9646(m, c+12, 312867)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = Fn52206(m, 12, 16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto r
	}
	if n == 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = 0
	*I(p.Add(a, u(n))) = 9755492
	aB = i(*B(p.Add(a, v(u(l0))+24)))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 1))) = b(aB)
s:
	aC = Fn28845(m, l1, f, n)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto t
	}
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aI {
		goto u
	}
	aJ = *I(p.Add(a, u(f)))
	aK = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
u:
	m.G0 = c + 32
	return
a:
	return
i:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	P = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < Q {
		goto v
	}
	R = *I(p.Add(a, u(d)))
	T = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, R, T&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto a
k:
	F = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, g)
	a = m.M
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto g
l:
	K = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = 0
	*I(p.Add(a, u(c))) = o
	if h == o {
		goto h
	}
	if h == 0 {
		goto h
	}
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 19, 1))))
	if -1 < L {
		goto w
	}
	N = *I(p.Add(a, v(u(h))+8))
	O = *I(p.Add(a, v(u(h))+16))
	Fn9018(m, N, O&2147483647)
	a = m.M
w:
	Fn9058(m, h)
	a = m.M
h:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto g
b:
	aq = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if ar != 1 {
		goto x
	}
	s = 0
	*I(p.Add(a, v(u(c))+24)) = s
	*B(p.Add(a, v(u(c))+28)) = b(s)
	as = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, as)
	a = m.M
x:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
n:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	am = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < an {
		goto y
	}
	ao = *I(p.Add(a, u(e)))
	ap = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto b
p:
	aj = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, l)
	a = m.M
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto f
r:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aE = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aF {
		goto z
	}
	aG = *I(p.Add(a, u(f)))
	aH = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto a
}
func Fn23064(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, b, o, ab, D, E, ac, ad, ae, af, ag, ah, ai, aj, F, ak i
	var c, d, e, al, t, am, an, ao, ap, n, aq, ar, as, at, au, G i
	var av, H, q, K, L, N, O, w, f, x, y, z, A, B, P, aw i
	var ax, ay, az, aA, aB, aC, aD, aE, Q, aF, r, g, C, s, aG, aH i
	var aI, aJ, R, S, aK, aL, T, U, aM, aN, aO, aP, aQ, aR, h, V i
	var aS, aT, W, X, Y, Z, l, aU i
	var aV, aW, aX, aY, aZ j
	_ = aq
	aa = m.G0
	b = aa - 416
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 408, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 412, 4))) = l0
	o = 1
	ab = base.I32_div_s(l1-l0, i(408))
	switch ab {
	case 0, 1:
		l = o
		goto b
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
	G = l0 + 816
	Fn23063(m, l0, l0+408, G)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	H = l0 + 1224
	if H == l1 {
		l = o
		goto b
	}
	q = b + 16
	K = b + 4
	L = b + 12
	N = 0
	w = G
	x = H
	z = N
	B = N
	O = w
	f = x
	y = z
	A = B
m:
	P = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aw = Fn22967(m, f)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn22967(m, O)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 112, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 32, 4)))
	aC = m.T0[aB].(func(*base.Module, i, i, i) i)(m, P, aw, ay)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if -1 < aC {
		X = A
		goto h
	}
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = aX
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = aE
	Q = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(b))) = Q
	switch Q {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
	}
d:
	r = y
r:
	g = l0 + r
	C = g + 1224
	s = g + 816
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = aG
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(g+828)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+1236)), 0, 4))) = aH
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 8))) = aY
	aI = *I(p.Add(a, u(s)))
	switch aI {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	default:
	}
e:
	if r != -816 {
		goto w
	}
	h = l0
x:
	if b == h {
		goto c
	}
	V = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = V
	aZ = *J(p.Add(a, u(K)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 8))) = aZ
	aS = *I(p.Add(a, u(L)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 4))) = aS
	switch V {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	default:
	}
c:
	W = A + 1
	if W != 8 {
		X = W
		goto h
	}
	l = base.B2i32(f+408 == l1)
b:
	m.G0 = b + 416
	return l
C:
	Fn52199(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn23062(m, l0, l0+408, l0+816, l0+1224, l1+-408)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	l = o
	goto b
k:
	Fn23061(m, l0, l0+408, l0+816, l1+-408)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	l = o
	goto b
j:
	Fn23063(m, l0, l0+408, l1+-408)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	l = o
	goto b
i:
	D = l1 + -408
	*I(p.Add(a, v(u(b))+408)) = D
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ac = Fn22967(m, D)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn22967(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 112, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 32, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i, i) i)(m, E, ac, ae)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if -1 < ai {
		l = o
		goto b
	}
	F = 408
	ak = m.G0
	c = ak - 416
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b+F)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b+412)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+F)), 0, 4))) = al
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 400, 8))) = aV
	t = *I(p.Add(a, u(e)))
	switch t {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	default:
		n = 0
	}
f:
	if d == e {
		goto H
	}
	aq = Fn22966(m, e, d)
	a = m.M
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	aW = *J(p.Add(a, v(u(c))+400))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = aW
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c+408)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = ar
	switch t {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	default:
	}
g:
	m.G0 = c + 416
	l = o
	goto b
a:
	return 0
G:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	base.MemoryCopy(m, c+12, e+20, i(388))
	n = ap
	goto f
F:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	base.MemoryCopy(m, c+12, e+20, i(196))
	n = ao
	goto f
E:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	base.MemoryCopy(m, c+12, e+20, i(224))
	n = an
	goto f
D:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	n = am
	goto f
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = n
	base.MemoryCopy(m, d+20, c+12, i(388))
	goto g
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = n
	base.MemoryCopy(m, d+20, c+12, i(196))
	goto g
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = n
	base.MemoryCopy(m, d+20, c+12, i(224))
	goto g
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = n
	goto g
M:
	l = 1
	goto b
h:
	Y = 408
	Z = f + Y
	if Z != l1 {
		w = f
		x = Z
		z = y + Y
		B = X
		O = w
		f = x
		y = z
		A = B
		goto m
	}
	goto M
q:
	base.MemoryCopy(m, q, f+16, i(392))
	goto d
p:
	base.MemoryCopy(m, q, f+16, i(200))
	goto d
o:
	base.MemoryCopy(m, q, f+16, i(228))
	goto d
n:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	*I(p.Add(a, v(u(b))+16)) = aF
	goto d
N:
	h = l0 + U + 1224
	goto x
v:
	base.MemoryCopy(m, g+1240, g+832, i(392))
	goto e
u:
	base.MemoryCopy(m, g+1240, g+832, i(200))
	goto e
t:
	base.MemoryCopy(m, g+1240, g+832, i(228))
	goto e
s:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4))) = aJ
	goto e
w:
	R = *I(p.Add(a, k[20]))
	S = *I(p.Add(a, u(b)))
	if u(S+-1) < 3 {
		T = q
		goto O
	}
	if S != 0 {
		goto C
	}
	aK = *I(p.Add(a, v(u(b))+16))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 4)))
	T = aL
O:
	U = r + -408
	aM = Fn22967(m, g+408)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 112, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 32, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, i, i) i)(m, R, T, aM)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ < 0 {
		r = U
		goto r
	}
	goto N
B:
	base.MemoryCopy(m, h+16, q, i(392))
	goto c
A:
	base.MemoryCopy(m, h+16, q, i(200))
	goto c
z:
	base.MemoryCopy(m, h+16, q, i(228))
	goto c
y:
	aT = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = aT
	goto c
}
func Fn24870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, c, D, d, l, f, ao, E, ap, aq, r, ar, as, F, at, s i
	var au, av, G, H, g, aw, K, ax, ay, t, az, e, L, N, aA, w i
	var O, P, Q, n, x, R, T, U, V, h, aB, o, aC, aD, W, X i
	var aE, y, Y, Z, aa, q, z, ab, ac, ad, ae, A, aF, af, aG, aH i
	var ag, aI, k, aJ, ah, aK, aL, C, aM, aN, aO, aP, aQ, ai, aR, aS i
	var aT i
	var aj, ak, al, am, aU, aV, aW, aX j
	an = m.G0
	c = an - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = l1
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(c))+16)) = aj
	D = base.I32_wrap_i64(aj) + 1
	*I(p.Add(a, v(u(c))+16)) = D
	*J(p.Add(a, v(u(c))+8)) = 0
	*I(p.Add(a, u(c))) = l0
	d = D
h:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if l == 92 {
		goto i
	}
	if l != 34 {
		goto j
	}
	*I(p.Add(a, v(u(c))+16)) = d + 1
	f = *I(p.Add(a, u(c)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	E = *I(p.Add(a, v(u(f))+12))
	if 0 < ao-E {
		r = E
		goto k
	}
	Fn17613(m, f, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *I(p.Add(a, v(u(f))+12))
	r = aq
k:
	*I(p.Add(a, v(u(f))+12)) = r + 1
	ar = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(ar)
	ak = *J(p.Add(a, v(u(c))+8))
	al = ak + 1
	*J(p.Add(a, v(u(c))+8)) = al
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if as != 0 {
		goto a
	}
	F = *I(p.Add(a, u(c)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	s = at + (base.I32_wrap_i64(ak) ^ -1)
	*I(p.Add(a, v(u(F))+12)) = s
	am = al&4294967295 + -1
	if l3 == 0 {
		goto l
	}
	au = Fn17627(m, l2, s, am, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	ai = au
m:
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = 16
	aR = *I(p.Add(a, v(u(c))+16))
	aS = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = aR - aS
a:
	aT = *I(p.Add(a, v(u(c))+24))
	aX = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8))) = aX
	m.G0 = c + 32
	return
b:
	aP = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	aW = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8))) = aW
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return
l:
	aN = Fn17627(m, l2, s, am, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	ai = aN
	goto m
c:
	aM = *I(p.Add(a, v(u(c))+16))
	d = aM
	goto h
d:
	aU = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+8)) = aU + 1
	goto c
j:
	if 31 < u(l) {
		goto n
	}
	aH = *I(p.Add(a, v(u(c))+20))
	ag = d - aH
	if l != 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = ag
	*I(p.Add(a, v(u(l0))+24)) = 11
	goto a
i:
	*I(p.Add(a, v(u(c))+16)) = d + 1
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 10737744, 1))))
	if H == 0 {
		goto p
	}
	*I(p.Add(a, v(u(c))+16)) = d + 2
	g = *I(p.Add(a, u(c)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	K = *I(p.Add(a, v(u(g))+12))
	if 0 < aw-K {
		t = K
		goto q
	}
	Fn17613(m, g, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	ay = *I(p.Add(a, v(u(g))+12))
	t = ay
q:
	*I(p.Add(a, v(u(g))+12)) = t + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(H)
	goto d
p:
	az = *I(p.Add(a, v(u(c))+20))
	e = d - az
	if G != 117 {
		goto r
	}
	*I(p.Add(a, v(u(c))+16)) = d + 2
	L = c + 16
	N = 0
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	w = N
	O = N
s:
	P = -48
	Q = aA + w
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if u((n+P)&255) < 10 {
		x = P
		goto e
	}
	if 6 <= u((n+-65)&255) {
		goto t
	}
	x = -55
e:
	R = 1
	*I(p.Add(a, u(L))) = Q + R
	T = 4
	U = O<<(uint(T)%32) + n + x
	V = w + R
	if V != T {
		w = V
		O = U
		goto s
	}
	h = U
u:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if aB != 0 {
		goto a
	}
	if h&-2048 != 55296 {
		af = h
		goto f
	}
	if 56319 < u(h) {
		goto v
	}
	o = *I(p.Add(a, v(u(c))+16))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if aC != 92 {
		goto w
	}
	*I(p.Add(a, v(u(c))+16)) = o + 1
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))))
	if aD == 117 {
		goto x
	}
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = e
	*I(p.Add(a, v(u(l0))+24)) = 9
	goto a
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = e
	*I(p.Add(a, v(u(l0))+24)) = 10
	goto a
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = e
	*I(p.Add(a, v(u(l0))+24)) = 8
	h = 0
	goto u
t:
	if 6 <= u((n+-97)&255) {
		goto y
	}
	x = -87
	goto e
f:
	Fn17629(m, c, af)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	goto c
z:
	af = h<<10 + A + -56613888
	goto f
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = e
	*I(p.Add(a, v(u(l0))+24)) = 9
	goto a
x:
	*I(p.Add(a, v(u(c))+16)) = o + 2
	W = c + 16
	X = 0
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	y = X
	Y = X
A:
	Z = -48
	aa = aE + y
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if u((q+Z)&255) < 10 {
		z = Z
		goto g
	}
	if 6 <= u((q+-65)&255) {
		goto B
	}
	z = -55
g:
	ab = 1
	*I(p.Add(a, u(W))) = aa + ab
	ac = 4
	ad = Y<<(uint(ac)%32) + q + z
	ae = y + ab
	if ae != ac {
		y = ae
		Y = ad
		goto A
	}
	A = ad
C:
	aF = *I(p.Add(a, v(u(l0))+24))
	if aF != 0 {
		goto a
	}
	if 4294966271 < u(A+-57344) {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = e
	*I(p.Add(a, v(u(l0))+24)) = 9
	goto a
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = e
	*I(p.Add(a, v(u(l0))+24)) = 8
	A = 0
	goto C
B:
	if 6 <= u((q+-97)&255) {
		goto D
	}
	z = -87
	goto g
n:
	*I(p.Add(a, v(u(c))+16)) = d + 1
	aI = i(*B(p.Add(a, u(d))))
	k = *I(p.Add(a, u(c)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	ah = *I(p.Add(a, v(u(k))+12))
	if 0 < aJ-ah {
		C = ah
		goto E
	}
	Fn17613(m, k, 1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	aL = *I(p.Add(a, v(u(k))+12))
	C = aL
E:
	*I(p.Add(a, v(u(k))+12)) = C + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(aI)
	goto d
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = ag
	*I(p.Add(a, v(u(l0))+24)) = 12
	goto a
}
func Fn25675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, h, O, o, k, P, Q, R, d, f, z, l, S, q, n, T i
	var U, V, g, r, c, W, X, A, C, D, s, t, E, w i
	var F, G, H, K, L, x, N, e j
	y = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	o = *I(p.Add(a, v(u(h))+4))
	F = base.I64_extend_i32_u(l1)
	G = F * 136
	if base.I32_wrap_i64(j(v(G)>>32)) != 0 {
		goto c
	}
	k = base.I32_wrap_i64(G)
d:
	if u(O-o) < u(k) {
		goto e
	}
	*I(p.Add(a, v(u(h))+4)) = o + k
	d = o
f:
	if d != 0 {
		goto g
	}
	return 0
e:
	P = Fn52150(m, h, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto h
	}
	d = P
	goto f
c:
	k = 0
	goto d
h:
	m.ExcPending = 0
	m.G0 = y
	Fn8954(m)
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
g:
	if l1 == 0 {
		goto i
	}
	f = d
j:
	H = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = H
	base.MemoryFill(m, f+24, i(0), i(109))
	z = f + 136
	if z != d+l1*136 {
		f = z
		goto j
	}
i:
	l = *I(p.Add(a, v(u(l0))+12))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	q = *I(p.Add(a, v(u(l))+4))
	K = F * 176
	if base.I32_wrap_i64(j(v(K)>>32)) != 0 {
		goto k
	}
	n = base.I32_wrap_i64(K)
l:
	if u(S-q) < u(n) {
		goto m
	}
	*I(p.Add(a, v(u(l))+4)) = q + n
	g = q
n:
	if g != 0 {
		goto o
	}
	r = 0
p:
	if l1 == 0 {
		w = r
		goto b
	}
	if g == 0 {
		w = r
		goto b
	}
	c = g
q:
	L = -8589934592
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = L
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 1))) = b(W)
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 8))) = x
	X = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 1))) = b(X)
	N = -4294967298
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = x
	base.MemoryFill(m, c+56, i(0), i(36))
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+124)), 0, 1))) = b(A)
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+116)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 4))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+165)), 0, 8))) = e
	C = c + 176
	if C != g+l1*176 {
		c = C
		goto q
	}
	D = l1
	s = d
	t = g
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = t
	E = D + -1
	if E != 0 {
		D = E
		s = s + 136
		t = t + 176
		goto r
	}
	w = d
b:
	return w
m:
	T = Fn52150(m, l, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto s
	}
	g = T
	goto n
k:
	n = 0
	goto l
s:
	m.ExcPending = 0
	m.G0 = y
	Fn8954(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	r = d
	goto p
}
func Fn25925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, e, aG, aH, q, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, ad, aR i
	var aS, aT, aU, n, aV, ae, af, F, r, o, s, t, aW, aX, aY, aZ i
	var a0, a1, a2, a3, a4, a5, w, x, G, a6, ag, ah, y, ai, c, z i
	var H, aj, A, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, b, ak, K i
	var bh, bi, bj, bk, al, f, L, N, bl, bm, bn, bo, am, O, bp, bq i
	var br, bs, P, Q, bt, bu, d, an, ao, bv, R, ap, S, T, aq, bw i
	var U, ar, B, as, at, au, V, C, W, av, aw, g, bx, h, X, ax i
	var Y, by, ay, az, Z, D, aa, bz, ab, bA, aA, k, bB, bC, ac, aB i
	var E, bD, aC, l i
	var bE, aD, aE j
	aF = m.G0
	e = aF - 48
	m.G0 = e
	switch l2 + -2 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if aU < l2 {
		goto j
	}
	n = *I(p.Add(a, u(l3)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = aV
	ae = 4
	af = n + ae
	F = l0 + ae
	if F == l1 {
		goto k
	}
	r = l0
	o = F
	s = af
l:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 116, 4)))
	aY = m.T0[aX].(func(*base.Module, i) i)(m, t)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 2 {
		goto d
	}
	a0 = *I(p.Add(a, u(t)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 724, 4)))
	a2 = m.T0[a1].(func(*base.Module, i) i)(m, t)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto d
	}
	a4 = *I(p.Add(a, u(o)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = a4
	w = r + 4
	x = s
m:
	G = o + 4
	if G != l1 {
		r = w
		o = G
		s = x
		goto l
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = a6
	ag = w + 4
	if u(x) <= u(n) {
		l = ag
		goto b
	}
	ac = ag
	aB = x
n:
	E = 0
o:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(n+E)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ac+E)), 0, 4))) = bD
	aC = E + 4
	if u(n+aC) < u(aB) {
		E = aC
		goto o
	}
	l = ac
b:
	m.G0 = e + 48
	return l
i:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 116, 4)))
	aK = m.T0[aJ].(func(*base.Module, i) i)(m, q)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 2 {
		goto e
	}
	aM = *I(p.Add(a, u(q)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 724, 4)))
	aO = m.T0[aN].(func(*base.Module, i) i)(m, q)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto e
	}
	aQ = *I(p.Add(a, v(u(l0))+4))
	ad = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = ad
	*I(p.Add(a, u(l0))) = aQ
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(l0))+4)) = aR
	*I(p.Add(a, u(l1))) = ad
	l = l1
	goto b
h:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l0))) = aH
	*I(p.Add(a, u(l1))) = aG
	l = l1
	goto b
e:
	aS = *I(p.Add(a, v(u(l0))+4))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(l0))+4)) = aT
	*I(p.Add(a, u(l1))) = aS
	bE = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bE, j(32))
	l = l0 + 4
	goto b
a:
	return 0
k:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, u(l0))) = bC
	ac = F
	aB = af
	goto n
j:
	ah = 2
	y = base.I32_div_s(l2, ah)
	ai = y << (uint(ah) % 32)
	c = l0 + ai
	z = ai + -4
	H = y
p:
	aj = l0 + z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 116, 4)))
	a9 = m.T0[a8].(func(*base.Module, i) i)(m, A)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 2 {
		goto q
	}
	bb = *I(p.Add(a, u(A)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 724, 4)))
	bd = m.T0[bc].(func(*base.Module, i) i)(m, A)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		goto r
	}
q:
	if z != 0 {
		goto s
	}
	b = l0
t:
	ak = l2 - y
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 116, 4)))
	bj = m.T0[bi].(func(*base.Module, i) i)(m, K)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 2 {
		goto u
	}
	P = c
	Q = ak
f:
	aE = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = aE
	*J(p.Add(a, v(u(e))+8)) = aE
	bt = Fn25925(m, P, l1, Q, e+8)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	d = bt
v:
	an = e + 24
	if b == c {
		k = d
		goto c
	}
	if c != d {
		goto w
	}
	k = b
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4))) = d
	*I(p.Add(a, u(an))) = k
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	l = bB
	goto b
d:
	a5 = *I(p.Add(a, u(o)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = a5
	w = r
	x = s + 4
	goto m
r:
	aD = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = aD
	*J(p.Add(a, v(u(e))+16)) = aD
	bf = Fn25925(m, l0, aj, H, e+16)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	b = bf
	goto t
s:
	z = z + -4
	H = H + -1
	goto p
u:
	al = 4
	f = y<<2 + l0 + al
	L = K
	N = ak
x:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 724, 4)))
	bn = m.T0[bm].(func(*base.Module, i) i)(m, L)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto y
	}
	if f == l1 {
		d = l1 + al
		goto v
	}
	am = N + -1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 116, 4)))
	br = m.T0[bq].(func(*base.Module, i) i)(m, O)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 2 {
		f = f + 4
		L = O
		N = am
		goto x
	}
	P = f + 0
	Q = am
	goto f
y:
	P = f + -4
	Q = N
	goto f
w:
	ao = b + 4
	if ao != c {
		goto z
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	R = d - c
	if R == 0 {
		goto A
	}
	base.MemoryCopy(m, b, ao, R)
A:
	ap = b + R
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = bv
	k = ap
	goto c
z:
	if c+4 != d {
		goto B
	}
	S = d + -4
	T = S - b
	aq = d - T
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if S == b {
		goto g
	}
	if T == 0 {
		goto g
	}
	base.MemoryCopy(m, aq, b, T)
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = bw
	k = aq
	goto c
B:
	U = c - b
	ar = 2
	B = U >> (uint(ar) % 32)
	as = d - c
	at = as >> (uint(ar) % 32)
	if B == at {
		goto C
	}
	V = B
	W = at
	au = V
	C = W
D:
	av = base.I32_rem_s(au, C)
	if av != 0 {
		V = C
		W = av
		au = V
		C = W
		goto D
	}
	aw = b + C<<2
E:
	g = aw + -4
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	X = g + U
	Y = g
	h = X
	ax = Y
F:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4))) = by
	ay = 2
	az = (d - h) >> (uint(ay) % 32)
	if B < az {
		goto G
	}
	Z = b + (B-az)<<(uint(ay)%32)
H:
	if Z != g {
		X = Z
		Y = h
		h = X
		ax = Y
		goto F
	}
	*I(p.Add(a, u(h))) = bx
	if g != b {
		aw = g
		goto E
	}
	k = b + as
	goto c
C:
	D = 0
I:
	aa = b + D
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ab = c + D
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	*I(p.Add(a, u(aa))) = bA
	*I(p.Add(a, u(ab))) = bz
	if aa+4 == c {
		goto J
	}
	aA = 4
	if ab+aA != d {
		D = D + aA
		goto I
	}
J:
	k = c
	goto c
G:
	Z = h + U
	goto H
}
func Fn26344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, ak, e, al, am, s, an, G, ao, H, ap, aq, g, d, K, ar i
	var h, as, L, N, k, o, at, A, t, au, av, w, aw, O, ax, P i
	var ay, x, az, Q, aA, R, aB, aC, aD, T, q, c, aE, C, U, V i
	var aF, aG, W, aH, X, Y, Z, aI, aJ, aK, aL, aM, aN, aa, aO, aP i
	var l, aQ, n, y, ab, ac, D, aR, ad, z, ae, aS, E, aT, af, aU i
	var ag, ah i
	var aV, aW j
	var ai, aj f
	_, _, _ = an, aw, az
	r = 0
	ak = m.G0
	e = ak - 32
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = 4
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	an = base.B2i32(s < r)
	if s < r {
		goto j
	}
	G = l2
k:
	ao = *I(p.Add(a, v(u(l2))+4))
	if s < r {
		goto l
	}
	H = s
m:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	m.T0[ap].(func(*base.Module, i, i, i, i, i))(m, al, G, H, e+8, e+24)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(e))+8))
	d = *I(p.Add(a, v(u(l1))+4))
	if d != 0 {
		goto n
	}
	q = r
b:
	c = Fn52206(m, 24, 1040)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if c == 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = g
	C = 0
	*I(p.Add(a, u(c))) = C
	U = 16
	V = l3 + 8
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+U)), 0, 4))) = aF
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aV
	*J(p.Add(a, u(l3))) = 0
	*I(p.Add(a, u(V))) = C
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = aG
	*I(p.Add(a, v(u(e))+12)) = l1 + U
	ai = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	W = 1
	*B(p.Add(a, v(u(e))+16)) = b(W)
	aH = *I(p.Add(a, v(u(l1))+20))
	aj = base.F32_convert_i32_u(aH + W)
	if d == C {
		goto p
	}
	if base.F32_lt(base.F32_mul(ai, base.F32_convert_i32_u(d)), aj) == 0 {
		n = d
		y = q
		goto c
	}
p:
	X = d<<1 | (base.B2i32(u(d) < 3) | base.B2i32(d&(d+-1) != 0))
	Y = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(aj, ai)))
	if u(Y) < u(X) {
		goto q
	}
	Z = Y
r:
	Fn26335(m, l1, Z)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto s
	}
	l = *I(p.Add(a, v(u(l1))+4))
	if l&(l+-1) != 0 {
		goto t
	}
	n = l
	y = (l + -1) & g
c:
	ab = *I(p.Add(a, u(l1)))
	ac = ab + y<<2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if D != 0 {
		goto u
	}
	aR = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, u(c))) = aR
	*I(p.Add(a, v(u(l1))+12)) = c
	*I(p.Add(a, u(ac))) = l1 + 12
	ad = *I(p.Add(a, u(c)))
	if ad == 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	ae = n + -1
	if n&ae != 0 {
		goto v
	}
	E = z & ae
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(ab+E<<2)), 0, 4))) = c
d:
	af = 1
	aU = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = aU + af
	ag = c
	ah = af
w:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(ah)
	*I(p.Add(a, u(l0))) = ag
	m.G0 = e + 32
	return
j:
	G = am
	goto k
l:
	H = ao
	goto m
a:
	return
n:
	K = base.I32_popcnt(d)
	if 1 < u(K) {
		goto x
	}
	h = (d + -1) & g
f:
	as = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(as+h<<2)), 0, 4)))
	if L == 0 {
		q = h
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if N == 0 {
		q = h
		goto b
	}
	k = N
y:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if o == g {
		goto z
	}
	if 1 < u(K) {
		goto A
	}
	A = o & (d + -1)
g:
	if A == h {
		goto h
	}
	q = h
	goto b
x:
	if u(g) < u(d) {
		h = g
		goto f
	}
	ar = base.I32_rem_u_s(g, d)
	h = ar
	goto f
B:
	q = h
	goto b
h:
	T = *I(p.Add(a, u(k)))
	if T != 0 {
		k = T
		goto y
	}
	goto B
z:
	t = 0
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 19, 1))))
	aw = base.B2i32(w < t)
	if w < t {
		goto C
	}
	O = k + 8
D:
	ax = *I(p.Add(a, v(u(k))+12))
	if w < t {
		goto E
	}
	P = w
F:
	ay = *I(p.Add(a, u(l2)))
	x = i(*S(p.Add(a, v(u(l2))+11)))
	az = base.B2i32(x < 0)
	if x < 0 {
		goto G
	}
	Q = l2
H:
	aA = *I(p.Add(a, v(u(l2))+4))
	if x < 0 {
		goto I
	}
	R = x
J:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	aC = m.T0[aB].(func(*base.Module, i, i, i, i, i) i)(m, au, O, P, Q, R)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		ag = k
		ah = t
		goto w
	}
	goto h
A:
	if u(o) < u(d) {
		A = o
		goto g
	}
	at = base.I32_rem_u_s(o, d)
	A = at
	goto g
C:
	O = av
	goto D
E:
	P = ax
	goto F
G:
	Q = ay
	goto H
I:
	R = aA
	goto J
o:
	aa = Fn9036(m, 4)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = 9706628
	Fn9040(m, aa, 9706744, 3542)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aJ = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = 0
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+12)), 4, 1))))
	if aK != 1 {
		goto i
	}
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < aL {
		goto i
	}
	aM = *I(p.Add(a, v(u(c))+8))
	aN = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aM, aN&2147483647)
	a = m.M
i:
	Fn9058(m, c)
	a = m.M
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto a
q:
	Z = X
	goto r
t:
	if !(u(l) <= u(g)) {
		n = l
		y = g
		goto c
	}
	aQ = base.I32_rem_u_s(g, l)
	n = l
	y = aQ
	goto c
u:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, u(c))) = aT
	*I(p.Add(a, u(D))) = c
	goto d
v:
	if u(z) < u(n) {
		E = z
		goto e
	}
	aS = base.I32_rem_u_s(z, n)
	E = aS
	goto e
}
func Fn26734(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, ag, ah, ai, aj, ak, al, am, an, ao, z, A, ap, d, aq, g i
	var C, D, E, F, ar, G, H, h, as, at, k, au, q, av, aw, ax i
	var e, ay, az, aA, aB, aC, aD, K, L, aE, aF, aG, aH, N, aI, c i
	var O, r, aJ, P, aK, s, Q, R, S, aL, T, V, W, l, aM, aN i
	var n, aO, t, aP, aQ, aR, f, aS, aT, aU, aV, aW, aX, X, Y, Z i
	var o i
	var w, aY, x, aa, ab, aZ, ac, ad, a0, ae, af j
	y = m.G0
	if l1 == 0 {
		goto d
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if ag == 10 {
		goto c
	}
d:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 116, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 12 {
		goto e
	}
	return l0
c:
	return 0
e:
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 672, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 14 {
		goto f
	}
	z = 0
	A = Fn9798(m, 200)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if A == 0 {
		o = z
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
		goto g
	}
	aa = 0
h:
	aE = *I(p.Add(a, v(u(d))+172))
	switch aE {
	case 0:
		o = z
		goto b
	case 1:
		goto i
	default:
	}
	*J(p.Add(a, v(u(d))+144)) = aa
	aH = 1
	*B(p.Add(a, v(u(d))+103)) = b(aH)
	return d
a:
	return 0
b:
	return o
f:
	N = Fn9798(m, 184)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if N == 0 {
		goto c
	}
	ab = 0
	c = Fn12990(m, N)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = ab
	O = 1
	*I(p.Add(a, v(u(c))+136)) = O
	*B(p.Add(a, v(u(c))+132)) = b(O)
	r = 0
	*I(p.Add(a, v(u(c))+128)) = r
	*I(p.Add(a, v(u(c))+112)) = r
	aJ = 8
	*B(p.Add(a, v(u(c))+98)) = b(aJ)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = ab
	aZ = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	ac = aZ * 21
	if base.I32_wrap_i64(j(v(ac)>>32)) != 0 {
		goto j
	}
	P = base.I32_wrap_i64(ac)
k:
	*I(p.Add(a, v(u(c))+80)) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = 14814388
	aK = 8
	*B(p.Add(a, v(u(c))+98)) = b(aK)
	s = 0
	*B(p.Add(a, v(u(c))+160)) = b(s)
	*B(p.Add(a, v(u(c))+104)) = b(s)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = s
	Q = 1
	*I(p.Add(a, v(u(c))+80)) = Q
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(Q)
	*I(p.Add(a, u(c))) = 9760504
	*I(p.Add(a, v(u(c))+168)) = c + 164
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if S != 0 {
		goto l
	}
	af = 0
m:
	Z = 1
	*B(p.Add(a, v(u(c))+176)) = b(Z)
	*J(p.Add(a, v(u(c))+144)) = af
	*B(p.Add(a, v(u(c))+103)) = b(Z)
	o = c
	goto b
g:
	ar = m.G1
	G = F
	H = E
	w = 0
n:
	h = Fn26734(m, G, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if h == 0 {
		x = w
		goto o
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(ar+380)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	q = *I(p.Add(a, v(u(k))+4))
	if u(au-q) < 8 {
		goto p
	}
	*I(p.Add(a, v(u(k))+4)) = q + 8
	e = q
q:
	if e != 0 {
		goto r
	}
	ay = *I(p.Add(a, v(u(d))+168))
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4))) = 0
s:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 188, 4)))
	aY = m.T0[aC].(func(*base.Module, i) j)(m, h)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	x = aY | w
o:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if L != 0 {
		G = L
		H = K
		w = x
		goto n
	}
	aa = x
	goto h
p:
	av = Fn52150(m, k, 8)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		e = av
		goto q
	}
	m.ExcPending = 0
	m.G0 = y
	Fn8954(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = h
	az = *I(p.Add(a, v(u(d))+168))
	*I(p.Add(a, v(u(d))+168)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4))) = e
	aA = *I(p.Add(a, v(u(d))+172))
	*I(p.Add(a, v(u(d))+172)) = aA + 1
	goto s
i:
	aF = *I(p.Add(a, v(u(d))+164))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	return aG
j:
	P = -1
	goto k
l:
	aL = m.G1
	T = S
	ad = 0
	V = R
t:
	W = 0
	l = Fn26734(m, T, W)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if l == 0 {
		o = W
		goto b
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aL+380)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	t = *I(p.Add(a, v(u(n))+4))
	if u(aO-t) < 8 {
		goto u
	}
	*I(p.Add(a, v(u(n))+4)) = t + 8
	f = t
v:
	if f != 0 {
		goto w
	}
	aS = *I(p.Add(a, v(u(c))+168))
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4))) = 0
x:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 188, 4)))
	a0 = m.T0[aW].(func(*base.Module, i) j)(m, l)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ae = a0 | ad
	X = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if Y != 0 {
		T = Y
		ad = ae
		V = X
		goto t
	}
	af = ae
	goto m
u:
	aP = Fn52150(m, n, 8)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		f = aP
		goto v
	}
	m.ExcPending = 0
	m.G0 = y
	Fn8954(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = l
	aT = *I(p.Add(a, v(u(c))+168))
	*I(p.Add(a, v(u(c))+168)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4))) = f
	aU = *I(p.Add(a, v(u(c))+172))
	*I(p.Add(a, v(u(c))+172)) = aU + 1
	goto x
}
func Fn28168(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aJ, k, l, n, P, Q, aK, aL, R, aM, aN, s, aO, aP, t, aQ i
	var e, aR, w, S, T, aS, U, V, o, W, X, x, Y, Z, aT, aa i
	var aU, ab, y, aV, aW, ac, aX, h, z, ad, aY, A, ae, af, ag, ah i
	var ai, aZ, aj, a0, b, B, a1, ak, al, a2, a3, am, an, ao, ap, C i
	var D, aq, E, G, a4, q, ar, as, at, c, H, au i
	var a5, a6, a7, av, r, aw, d, g, K, L, ax, N, ay, O, az, aA j
	var aB, aC, aD, aE, aF, aG, aH, aI j
	var a8 f
	_ = aM
	aJ = m.G0
	k = aJ - 16
	m.G0 = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l2 == 0 {
		t = l
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 408, 4)))
	*I(p.Add(a, v(u(l))+408)) = n + 1
	P = n * 112
	Q = *I(p.Add(a, v(u(l))+120))
	base.MemoryCopy(m, Q+P, Q+l1*112, i(108))
	aK = *I(p.Add(a, u(l0)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 420, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = n
	R = n << 6
	aM = Fn9424(m, aL+R, 1017770, k)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	s = *I(p.Add(a, u(l0)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 120, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 420, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aO+P)), 56, 4))) = aP + R
	t = s
b:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 408, 4)))
	e = aQ + -1
	if 1 <= e {
		goto d
	}
	o = 0
e:
	W = 112
	X = l1 * W
	x = e * W
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	base.MemoryCopy(m, Y+x, Y+X, i(108))
	Z = *I(p.Add(a, v(u(l0))+160))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(Z+X)), 52, 4)))
	aa = Z + x
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	ab = o * 24
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 52, 4))) = aU + ab
	y = *I(p.Add(a, u(l0)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 420, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 56, 4))) = aV + e<<6
	aW = *I(p.Add(a, v(u(y))+120))
	ac = aW + x
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 4)))
	if aX == 0 {
		b = ac
		B = y
		goto f
	}
	h = aT
	z = ab
	ad = 0
g:
	aY = *I(p.Add(a, v(u(l0))+164))
	A = aY + z
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = a5
	ae = 15
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(h+ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+ae)), 0, 8))) = a6
	af = 8
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(h+af)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+af)), 0, 8))) = a7
	ag = 24
	ah = ad + 1
	ai = *I(p.Add(a, u(l0)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 120, 4)))
	aj = aZ + e*112
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	if u(ah) < u(a0) {
		h = h + ag
		z = z + ag
		ad = ah
		goto g
	}
	b = aj
	B = ai
f:
	if l2 == 0 {
		goto a
	}
	a1 = *I(p.Add(a, v(u(l0))+164))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = a1 + o*24
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	if ak == 0 {
		goto a
	}
	al = *I(p.Add(a, v(u(b))+60))
	if al == 0 {
		goto a
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 424, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 428, 4)))
	am = o << 2
	an = a3 + am
	*I(p.Add(a, v(u(b))+88)) = an
	ao = a2 + am
	*I(p.Add(a, v(u(b))+60)) = ao
	ap = *I(p.Add(a, v(u(b))+16))
	if ap == 0 {
		goto a
	}
	C = ak
	D = al
	aq = ap
	E = an
	G = ao
h:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = a4
	a8 = *F(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*F(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = a8
	q = 4
	ar = aq + -1
	if ar != 0 {
		C = C + q
		D = D + q
		aq = ar
		E = E + q
		G = G + q
		goto h
	}
a:
	av = 1
	r = av << (uint(base.I64_extend_i32_u(l1)) % 64)
	aw = base.I64_extend_i32_u(e)
	d = base.I64_rotl(j(-2), aw)
	g = av << (uint(aw) % 64)
	as = *I(p.Add(a, v(u(l0))+48))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if at == 0 {
		goto i
	}
	K = r & d
	c = at
	H = as + 4
j:
	L = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if L&K == 0 {
		goto k
	}
	ax = L | g
l:
	*J(p.Add(a, v(u(c))+56)) = ax
	N = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	if N&K == 0 {
		goto m
	}
	ay = N | g
n:
	*J(p.Add(a, v(u(c))+64)) = ay
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
	if O&K == 0 {
		goto o
	}
	az = O | g
p:
	*J(p.Add(a, v(u(c))+80)) = az
	au = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if au != 0 {
		c = au
		H = H + 4
		goto j
	}
i:
	aA = *J(p.Add(a, v(u(l0))+104))
	aB = aA & d
	if aB&r == 0 {
		goto q
	}
	aC = aA | g
r:
	*J(p.Add(a, v(u(l0))+104)) = aC
	aD = *J(p.Add(a, v(u(l0))+144))
	aE = aD & d
	if aE&r == 0 {
		goto s
	}
	aF = aD | g
t:
	*J(p.Add(a, v(u(l0))+144)) = aF
	aG = *J(p.Add(a, v(u(l0))+152))
	aH = aG & d
	if aH&r == 0 {
		goto u
	}
	aI = aG | g
v:
	*J(p.Add(a, v(u(l0))+152)) = aI
	m.G0 = k + 16
	return
c:
	return
d:
	aR = *I(p.Add(a, v(u(t))+120))
	w = aR + 12
	S = e
	T = 0
w:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	U = aS + T
	V = S + -1
	if V != 0 {
		w = w + 112
		S = V
		T = U
		goto w
	}
	o = U
	goto e
k:
	ax = L & d
	goto l
m:
	ay = N & d
	goto n
o:
	az = O & d
	goto p
q:
	aC = aB
	goto r
s:
	aF = aE
	goto t
u:
	aI = aH
	goto v
}
func Fn28380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, aj, e, ak, al, t, am, H, an, K, ao, ap, g, d, L, aq i
	var h, ar, as, N, O, l, q, at, C, w, au, av, x, aw, P, ax i
	var Q, ay, y, az, R, aA, T, aB, aC, aD, U, r, c, aE, D, V i
	var aF, aG, W, aH, X, Y, Z, aI, aJ, aK, aL, aM, aN, n, aO, o i
	var z, aa, ab, E, aP, aQ, ac, A, ad, aR, G, aS, ae, aT, aU, af i
	var ag i
	var aV, aW j
	var ah, ai f
	_, _, _, _ = am, aw, az, aT
	s = 0
	aj = m.G0
	e = aj - 32
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = 4
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 18365756, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	am = base.B2i32(t < s)
	if t < s {
		goto j
	}
	H = l1
k:
	an = *I(p.Add(a, v(u(l1))+4))
	if t < s {
		goto l
	}
	K = t
m:
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 18365760, 4)))
	m.T0[ao].(func(*base.Module, i, i, i, i, i))(m, ak, H, K, e+8, e+24)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(e))+8))
	d = *I(p.Add(a, k[21]))
	if d != 0 {
		goto n
	}
	r = s
b:
	c = Fn28372(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = g
	D = 0
	*I(p.Add(a, u(c))) = D
	V = l2 + 8
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = aF
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aV
	*J(p.Add(a, u(l2))) = 0
	*I(p.Add(a, u(V))) = D
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = aG
	*I(p.Add(a, v(u(e))+12)) = 18365748
	ah = *F(p.Add(a, base.MemoryEA(m, 0, 18365764, 4)))
	W = 1
	*B(p.Add(a, v(u(e))+16)) = b(W)
	aH = *I(p.Add(a, k[22]))
	ai = base.F32_convert_i32_u(aH + W)
	if d == D {
		goto o
	}
	if base.F32_lt(base.F32_mul(ah, base.F32_convert_i32_u(d)), ai) == 0 {
		o = d
		z = r
		goto c
	}
o:
	X = d<<1 | (base.B2i32(u(d) < 3) | base.B2i32(d&(d+-1) != 0))
	Y = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(ai, ah)))
	if u(Y) < u(X) {
		goto p
	}
	Z = Y
q:
	Fn28374(m, Z)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto r
	}
	n = *I(p.Add(a, k[21]))
	if n&(n+-1) != 0 {
		goto s
	}
	o = n
	z = (n + -1) & g
c:
	aa = *I(p.Add(a, k[23]))
	ab = aa + z<<2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if E != 0 {
		goto t
	}
	aP = 0
	aQ = *I(p.Add(a, k[24]))
	*I(p.Add(a, u(c))) = aQ
	*I(p.Add(a, k[24])) = c
	*I(p.Add(a, u(ab))) = 18365744
	ac = *I(p.Add(a, u(c)))
	if ac == aP {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	ad = o + -1
	if o&ad != 0 {
		goto u
	}
	G = A & ad
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(aa+G<<2)), 0, 4))) = c
d:
	ae = 1
	aT = 0
	aU = *I(p.Add(a, k[22]))
	*I(p.Add(a, k[22])) = aU + ae
	af = c
	ag = ae
v:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(ag)
	*I(p.Add(a, u(l0))) = af
	m.G0 = e + 32
	return
j:
	H = al
	goto k
l:
	K = an
	goto m
a:
	return
n:
	L = base.I32_popcnt(d)
	if 1 < u(L) {
		goto w
	}
	h = (d + -1) & g
f:
	ar = 0
	as = *I(p.Add(a, k[23]))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(as+h<<2)), 0, 4)))
	if N == ar {
		r = h
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if O == 0 {
		r = h
		goto b
	}
	l = O
x:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if q == g {
		goto y
	}
	if 1 < u(L) {
		goto z
	}
	C = q & (d + -1)
g:
	if C == h {
		goto h
	}
	r = h
	goto b
w:
	if u(g) < u(d) {
		h = g
		goto f
	}
	aq = base.I32_rem_u_s(g, d)
	h = aq
	goto f
A:
	r = h
	goto b
h:
	U = *I(p.Add(a, u(l)))
	if U != 0 {
		l = U
		goto x
	}
	goto A
y:
	w = 0
	au = *I(p.Add(a, base.MemoryEA(m, 0, 18365768, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 19, 1))))
	aw = base.B2i32(x < w)
	if x < w {
		goto B
	}
	P = l + 8
C:
	ax = *I(p.Add(a, v(u(l))+12))
	if x < w {
		goto D
	}
	Q = x
E:
	ay = *I(p.Add(a, u(l1)))
	y = i(*S(p.Add(a, v(u(l1))+11)))
	az = base.B2i32(y < 0)
	if y < 0 {
		goto F
	}
	R = l1
G:
	aA = *I(p.Add(a, v(u(l1))+4))
	if y < 0 {
		goto H
	}
	T = y
I:
	aB = *I(p.Add(a, base.MemoryEA(m, 0, 18365772, 4)))
	aC = m.T0[aB].(func(*base.Module, i, i, i, i, i) i)(m, au, P, Q, R, T)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		af = l
		ag = w
		goto v
	}
	goto h
z:
	if u(q) < u(d) {
		C = q
		goto g
	}
	at = base.I32_rem_u_s(q, d)
	C = at
	goto g
B:
	P = av
	goto C
D:
	Q = ax
	goto E
F:
	R = ay
	goto G
H:
	T = aA
	goto I
r:
	aJ = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = 0
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+12)), 4, 1))))
	if aK != 1 {
		goto i
	}
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < aL {
		goto i
	}
	aM = *I(p.Add(a, v(u(c))+8))
	aN = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aM, aN&2147483647)
	a = m.M
i:
	Fn9058(m, c)
	a = m.M
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto a
p:
	Z = X
	goto q
s:
	if !(u(n) <= u(g)) {
		o = n
		z = g
		goto c
	}
	aO = base.I32_rem_u_s(g, n)
	o = n
	z = aO
	goto c
t:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, u(c))) = aS
	*I(p.Add(a, u(E))) = c
	goto d
u:
	if u(A) < u(o) {
		G = A
		goto e
	}
	aR = base.I32_rem_u_s(A, o)
	G = aR
	goto e
}
func Fn29017(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, aj, b, F, G, n, g, K, L, ak, c, al, am, o, N, h i
	var an, O, d, P, q, ao, ap, aq, Q, e, ar, r, s, as, at, t i
	var R, l, S, w, T, x, au, y, z, av, A, C, V, W, X, Y i
	var Z, aa, ab, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, ac, D, aG i
	var ad, f, aH i
	var aI, ae, af, aJ, ag, ah, ai, aK j
	_, _, _, _ = az, aC, aE, aH
	E = 0
	aj = m.G0
	b = aj - 80
	m.G0 = b
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 48
	aI = j(*U(p.Add(a, base.MemoryEA(m, 0, 10839532, 4))))
	ae = aI << 32
	G = Fn9077(m, F, b+32, b+16, E)
	a = m.M
	af = ae | base.I64_extend_i32_u(G)
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = af
	n = m.G4
	if G != -1 {
		ag = af
		goto j
	}
	g = E
k:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if K != 27 {
		goto l
	}
	if 8 < u(g) {
		goto b
	}
m:
	*I(p.Add(a, v(u(b))+16)) = 48
	L = Fn9077(m, F, b+32, b+16, 0)
	a = m.M
	*J(p.Add(a, u(l1))) = ae | base.I64_extend_i32_u(L)
	if L == -1 {
		g = g + 1
		goto k
	}
b:
	aJ = j(*U(p.Add(a, u(l1))))
	ag = aJ
j:
	ah = 4294967295
	ai = ag & ah
	if ai != ah {
		goto c
	}
	ak = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18367144), 4))), base.Ui32(i(1))))
	if ak&255 != 0 {
		goto e
	}
	c = Fn9626(m, b+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = 0
	N = Fn64572(m, am, 65536, o, o)
	a = m.M
	if N == o {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 1
n:
	h = 0
	an = *I(p.Add(a, u(c)))
	O = Fn64572(m, an, 2, h, h)
	a = m.M
	if O == h {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = 10283
o:
	d = h
p:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[25]))), 0, 1))))
	if P == 47 {
		goto f
	}
	if P == 92 {
		goto f
	}
	d = d + -1
	goto p
l:
	if K != 6 {
		goto b
	}
	if 9 <= u(g) {
		goto b
	}
	goto m
c:
	m.G0 = b + 80
	return base.B2i32(ai == 4294967295)
e:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if ac != 41 {
		goto q
	}
g:
	D = 0
	aG = m.G0
	ad = 16
	f = aG - ad
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = 0
	*J(p.Add(a, u(f))) = base.I64_extend_i32_u(i(1))
	aH = Fn9093(m, D, D, f, D)
	a = m.M
	m.G0 = f + ad
	goto c
a:
	return 0
f:
	q = 0
	if d != -23 {
		e = q
		goto d
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[26]))), 0, 1))))
	if ao != 112 {
		e = q
		goto d
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[27]))), 0, 1))))
	if ap != 108 {
		e = q
		goto d
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[28]))), 0, 1))))
	if aq == 95 {
		goto r
	}
	Q = 0
s:
	e = Q
d:
	if e == 0 {
		goto h
	}
	ar = *I(p.Add(a, u(c)))
	r = 0
	s = Fn64572(m, ar, 512, r, r)
	a = m.M
	if s == r {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = e
	as = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = as
h:
	at = *I(p.Add(a, u(c)))
	t = 0
	R = Fn64572(m, at, 128, t, t)
	a = m.M
	if R == t {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = 938
t:
	l = 50
u:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[29]))), 0, 1))))
	if S == 47 {
		goto i
	}
	if S == 92 {
		goto i
	}
	w = -1
	T = l + w
	if T != w {
		l = T
		goto u
	}
	x = w
v:
	au = *I(p.Add(a, u(c)))
	y = 0
	z = Fn64572(m, au, 64, y, y)
	a = m.M
	if z == y {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 49 - x
	*I(p.Add(a, u(z))) = x + 510710
w:
	av = *I(p.Add(a, u(c)))
	A = 0
	C = Fn64572(m, av, 256, A, A)
	a = m.M
	if C == A {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 17
	*I(p.Add(a, u(C))) = 269598
x:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
	if W != 0 {
		Y = W
		goto y
	}
	X = 17643464
	*I(p.Add(a, k[30])) = X
	Y = X
y:
	Z = V >> 31
	aa = V ^ Z - Z
	if 79 < u(aa) {
		goto z
	}
	ab = aa
A:
	aw = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab<<1)), 9714976, 2))))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 20, 4)))
	ay = Fn9264(m, aw+9713392, ax)
	a = m.M
	*I(p.Add(a, u(b))) = ay
	az = Fn9627(m, c, 10283, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto B
	}
	aE = Fn9629(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto e
r:
	Q = 305676
	goto s
B:
	aB = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aC = Fn9629(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto a
i:
	x = l
	goto v
z:
	ab = 0
	goto A
q:
	if ac != 33 {
		goto c
	}
	goto g
	goto g
}
func Fn29569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aB, bt, c, f, k, e, g, bu, x, bv, bw, L, aC, bx, y, by i
	var bz, N, aD, bA, z, bB, bC, aE, bD, O, bE, bF, l, bG, bH, aF i
	var bI, n, bJ, bK, aG, bL, aH, q, aI, bM, aJ, P, bN, aK, r, aL i
	var bO, aM, Q, bP, aN, s, aO, bQ, aP, R, bR, aQ, t, aR, bS, aS i
	var S, aT, ae, af, bT, o, bU, aU, T, aV, U, w, aW, aX, aY, aZ i
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, A, C, a0, b7 i
	var E, b8, b9, a1, a2, ca, F, cb, cc, a3, a4, cd, V, a5, ce, G i
	var cf, cg, a6, a7, ch, K, ci, cj, a8, a9, ck, W, ba, cl, X, cm i
	var Y, bb, cn i
	var co, cp, cq, cr, cs, ct, ag, ah, ai, aj, ak, al, am, an, cu, cv d
	var cw, cx, cy, cz, cA, cB, cC, ao, Z, cD, ap, aa, cE, aq, ab, cF d
	var ar, ac, bc, bd, cG, cH, cI, cJ, cK, as, at, cL, au, av, cM, cN d
	var cO, cP, cQ, be, bf, bg, bh, cR, cS, cT, cU, bi, bj, ad, bk, bl d
	var aw, cV, bm, ax, bn, cW, ay, cX, bo, cY, bp, az, bq, cZ, aA, c0 d
	var br, c1, c2, c3, c4, c5, c6, c7, c8 d
	var bs j
	aB = 0
	bt = m.G0
	c = bt - 96
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 12, 4)))
	k = *I(p.Add(a, v(u(l6))+8))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	bu = m.G0
	x = bu - 16
	m.G0 = x
	co = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = co
	cp = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, u(x))) = cp
	bv = Fn29370(m, x+8, x)
	a = m.M
	if bv == aB {
		L = aB
		goto h
	}
	bw = Fn29440(m, e, g)
	a = m.M
	L = bw
h:
	m.G0 = x + 16
	aC = 0
	bx = m.G0
	y = bx - 16
	m.G0 = y
	cq = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = cq
	cr = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, u(y))) = cr
	by = Fn29370(m, y+8, y)
	a = m.M
	if by == aC {
		N = aC
		goto i
	}
	bz = Fn29440(m, k, f)
	a = m.M
	N = bz
i:
	m.G0 = y + 16
	if L == 0 {
		goto f
	}
	if N == 0 {
		goto f
	}
	aD = 0
	bA = m.G0
	z = bA - 16
	m.G0 = z
	cs = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8))) = cs
	ct = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(z))) = ct
	bB = Fn29370(m, z+8, z)
	a = m.M
	if bB == aD {
		aE = aD
		goto j
	}
	bC = Fn29440(m, e, f)
	a = m.M
	aE = bC
j:
	m.G0 = z + 16
	if aE == 0 {
		goto b
	}
	bD = m.G0
	O = bD - 48
	m.G0 = O
	Fn29582(m, l0, l2, 1)
	a = m.M
	base.MemoryFill(m, O+8, i(0), i(40))
	bE = 48
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 2))) = h(bE)
	base.MemoryCopy(m, l0+154, O+6, i(42))
	m.G0 = O + 48
a:
	m.G0 = c + 96
	return
b:
	cm = m.G0
	Y = cm - 48
	m.G0 = Y
	bb = Fn29583(m, l0)
	a = m.M
	base.MemoryFill(m, Y+8, i(0), i(40))
	cn = 100
	*H(p.Add(a, base.MemoryEA(m, v(u(bb)), 152, 2))) = h(cn)
	base.MemoryCopy(m, bb+154, Y+6, i(42))
	m.G0 = Y + 48
	goto a
f:
	bF = m.G0
	l = bF - 32
	m.G0 = l
	ag = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = ag
	ah = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, v(u(l))+16)) = ah
	ai = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, v(u(l))+8)) = ai
	aj = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(l))) = aj
	if base.F64_gt(ag, ah) == 0 {
		goto k
	}
	*D(p.Add(a, v(u(l))+16)) = ag
	*D(p.Add(a, v(u(l))+24)) = ah
k:
	if base.F64_gt(ai, aj) == 0 {
		goto l
	}
	*D(p.Add(a, u(l))) = ai
	*D(p.Add(a, v(u(l))+8)) = aj
l:
	bG = Fn29584(m, l+16, l+8)
	a = m.M
	if bG != 0 {
		aF = 1
		goto m
	}
	bH = Fn29584(m, l, l+24)
	a = m.M
	aF = bH
m:
	m.G0 = l + 32
	if aF != 0 {
		goto b
	}
	bI = m.G0
	n = bI - 32
	m.G0 = n
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = ak
	al = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, v(u(n))+16)) = al
	am = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	*D(p.Add(a, v(u(n))+8)) = am
	an = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, u(n))) = an
	if base.F64_gt(ak, al) == 0 {
		goto n
	}
	*D(p.Add(a, v(u(n))+16)) = ak
	*D(p.Add(a, v(u(n))+24)) = al
n:
	if base.F64_gt(am, an) == 0 {
		goto o
	}
	*D(p.Add(a, u(n))) = am
	*D(p.Add(a, v(u(n))+8)) = an
o:
	bJ = Fn29584(m, n+16, n+8)
	a = m.M
	if bJ != 0 {
		aG = 1
		goto p
	}
	bK = Fn29584(m, n, n+24)
	a = m.M
	aG = bK
p:
	m.G0 = n + 32
	if aG != 0 {
		goto b
	}
	bL = m.G0
	aH = 32
	q = bL - aH
	m.G0 = q
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8))) = 4607182418800017408
	aI = q + 24
	cu = Fn29585(m, k, f, e, aI)
	a = m.M
	*D(p.Add(a, v(u(q))+16)) = cu
	*J(p.Add(a, v(u(q))+8)) = 0
	bM = Fn29574(m, q+16, q+8, aI)
	a = m.M
	cv = *D(p.Add(a, v(u(q))+16))
	m.G0 = q + aH
	if base.F64_gt(cv, d(0)) != 0 {
		goto q
	}
	aJ = -1
r:
	if bM != 0 {
		goto s
	}
	P = aJ
t:
	bN = m.G0
	aK = 32
	r = bN - aK
	m.G0 = r
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8))) = 4607182418800017408
	aL = r + 24
	cw = Fn29585(m, k, f, g, aL)
	a = m.M
	*D(p.Add(a, v(u(r))+16)) = cw
	*J(p.Add(a, v(u(r))+8)) = 0
	bO = Fn29574(m, r+16, r+8, aL)
	a = m.M
	cx = *D(p.Add(a, v(u(r))+16))
	m.G0 = r + aK
	if base.F64_gt(cx, d(0)) != 0 {
		goto u
	}
	aM = -1
v:
	if bO != 0 {
		goto w
	}
	Q = aM
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = Q
	*I(p.Add(a, v(u(c))+80)) = P
	if Q*P == 1 {
		goto b
	}
	bP = m.G0
	aN = 32
	s = bP - aN
	m.G0 = s
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8))) = 4607182418800017408
	aO = s + 24
	cy = Fn29585(m, e, g, k, aO)
	a = m.M
	*D(p.Add(a, v(u(s))+16)) = cy
	*J(p.Add(a, v(u(s))+8)) = 0
	bQ = Fn29574(m, s+16, s+8, aO)
	a = m.M
	cz = *D(p.Add(a, v(u(s))+16))
	m.G0 = s + aN
	if base.F64_gt(cz, d(0)) != 0 {
		goto y
	}
	aP = -1
z:
	if bQ != 0 {
		goto A
	}
	R = aP
B:
	bR = m.G0
	aQ = 32
	t = bR - aQ
	m.G0 = t
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8))) = 4607182418800017408
	aR = t + 24
	cA = Fn29585(m, e, g, f, aR)
	a = m.M
	*D(p.Add(a, v(u(t))+16)) = cA
	*J(p.Add(a, v(u(t))+8)) = 0
	bS = Fn29574(m, t+16, t+8, aR)
	a = m.M
	cB = *D(p.Add(a, v(u(t))+16))
	m.G0 = t + aQ
	if base.F64_gt(cB, d(0)) != 0 {
		goto C
	}
	aS = -1
D:
	if bS != 0 {
		goto E
	}
	S = aS
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = S
	*I(p.Add(a, v(u(c))+88)) = R
	if S*R == 1 {
		goto b
	}
	cC = *D(p.Add(a, v(u(g))+8))
	ao = *D(p.Add(a, v(u(e))+8))
	Z = base.F64_sub(cC, ao)
	*D(p.Add(a, v(u(c))+72)) = Z
	cD = *D(p.Add(a, v(u(f))+8))
	ap = *D(p.Add(a, v(u(k))+8))
	aa = base.F64_sub(cD, ap)
	*D(p.Add(a, v(u(c))+64)) = aa
	cE = *D(p.Add(a, v(u(g))+16))
	aq = *D(p.Add(a, v(u(e))+16))
	ab = base.F64_sub(cE, aq)
	*D(p.Add(a, v(u(c))+56)) = ab
	cF = *D(p.Add(a, v(u(f))+16))
	ar = *D(p.Add(a, v(u(k))+16))
	ac = base.F64_sub(cF, ar)
	*D(p.Add(a, v(u(c))+48)) = ac
	if Q|P|R|S == 0 {
		be = Z
		bf = aa
		bg = ab
		bh = ac
		goto G
	}
	bc = base.F64_mul(Z, ac)
	bd = base.F64_mul(aa, ab)
	*D(p.Add(a, v(u(c))+40)) = base.F64_sub(bc, bd)
	*D(p.Add(a, v(u(c))+32)) = base.F64_sub(bd, bc)
	aT = 24
	ae = c + aT
	af = 48
	bT = m.G0
	o = bT - af
	m.G0 = o
	cG = *D(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 8))) = base.F64_abs(cG)
	cH = *D(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*D(p.Add(a, v(u(o))+32)) = base.F64_abs(cH)
	cI = *D(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*D(p.Add(a, v(u(o))+24)) = base.F64_abs(cI)
	cJ = *D(p.Add(a, base.MemoryEA(m, v(u(c+af)), 0, 8)))
	*D(p.Add(a, v(u(o))+16)) = base.F64_abs(cJ)
	*J(p.Add(a, v(u(o))+8)) = 4607182418800017408
	bU = Fn29586(m, o+40, o+32, o+aT, o+16, o+8)
	a = m.M
	cK = *D(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = cK
	m.G0 = o + af
	*J(p.Add(a, v(u(c))+16)) = 0
	as = *D(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	at = *D(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	if base.F64_eq(as, at) != 0 {
		T = 1
		goto c
	}
	aU = 0
	if 9218868437227405311 < base.I64_reinterpret_f64(as)&9223372036854775807 {
		T = aU
		goto c
	}
	if 9218868437227405312 <= base.I64_reinterpret_f64(at)&9223372036854775807 {
		T = aU
		goto c
	}
	cL = *D(p.Add(a, u(ae)))
	T = base.F64_le(base.F64_abs(base.F64_sub(as, at)), base.F64_mul(cL, d(2.220446049250313e-16)))
c:
	if T != 0 {
		goto H
	}
	au = *D(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	if base.F64_eq(au, av) != 0 {
		U = 1
		goto d
	}
	aV = 0
	if 9218868437227405311 < base.I64_reinterpret_f64(au)&9223372036854775807 {
		U = aV
		goto d
	}
	if 9218868437227405312 <= base.I64_reinterpret_f64(av)&9223372036854775807 {
		U = aV
		goto d
	}
	cM = *D(p.Add(a, u(ae)))
	U = base.F64_le(base.F64_abs(base.F64_sub(au, av)), base.F64_mul(cM, d(2.220446049250313e-16)))
d:
	if U == 0 {
		goto I
	}
H:
	bs = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = bs
	*J(p.Add(a, v(u(c))+80)) = bs
	cN = *D(p.Add(a, v(u(c))+48))
	cO = *D(p.Add(a, v(u(c))+64))
	cP = *D(p.Add(a, v(u(c))+56))
	cQ = *D(p.Add(a, v(u(c))+72))
	be = cQ
	bf = cO
	bg = cP
	bh = cN
G:
	*D(p.Add(a, v(u(c))+40)) = base.F64_abs(be)
	*D(p.Add(a, v(u(c))+32)) = base.F64_abs(bg)
	*D(p.Add(a, v(u(c))+24)) = base.F64_abs(bf)
	*D(p.Add(a, v(u(c))+16)) = base.F64_abs(bh)
	w = c + 14
	aW = c + 40
	aX = c + 32
	aY = c + 24
	aZ = c + 16
	if L == 0 {
		goto J
	}
	bV = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(bV)
	cR = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8)))
	cS = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	bW = base.F64_ge(cR, cS)
	*B(p.Add(a, u(w))) = b(bW)
e:
	b3 = i(*B(p.Add(a, v(u(c))+15)))
	if b3 != 1 {
		goto g
	}
	b4 = i(*B(p.Add(a, v(u(c))+14)))
	if b4 != 1 {
		goto K
	}
	Fn29576(m, l0, l2, l3, e, g, k, f, L, N)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto L
	}
	goto a
q:
	aJ = 1
	goto r
s:
	P = 0
	goto t
u:
	aM = 1
	goto v
w:
	Q = 0
	goto x
y:
	aP = 1
	goto z
A:
	R = 0
	goto B
C:
	aS = 1
	goto D
E:
	S = 0
	goto F
g:
	a0 = 0
	b7 = m.G0
	E = b7 - 16
	m.G0 = E
	c1 = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8))) = c1
	c2 = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, u(E))) = c2
	b8 = Fn29370(m, E+8, E)
	a = m.M
	if b8 == a0 {
		a1 = a0
		goto M
	}
	b9 = Fn29440(m, e, k)
	a = m.M
	a1 = b9
M:
	m.G0 = E + 16
	if a1 != 0 {
		goto N
	}
	a2 = 0
	ca = m.G0
	F = ca - 16
	m.G0 = F
	c3 = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8))) = c3
	c4 = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(F))) = c4
	cb = Fn29370(m, F+8, F)
	a = m.M
	if cb == a2 {
		a3 = a2
		goto O
	}
	cc = Fn29440(m, e, f)
	a = m.M
	a3 = cc
O:
	m.G0 = F + 16
	if a3 == 0 {
		goto P
	}
N:
	a4 = c + 80
	cd = m.G0
	V = cd - 160
	m.G0 = V
	Fn29589(m, V+8, a4, l1, e)
	a = m.M
	Fn29590(m, l0+152, a4, l1, e)
	a = m.M
	base.MemoryCopy(m, l0, V+8, i(152))
	m.G0 = V + 160
	goto a
I:
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = base.F64_sub(base.F64_mul(aa, base.F64_sub(aq, ar)), base.F64_mul(ac, base.F64_sub(ao, ap)))
	cV = *D(p.Add(a, v(u(c))+40))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = cV
	A = l1 + 32
	bm = d(0)
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	if base.F64_lt(ax, bm) == 0 {
		ay = ax
		goto Q
	}
	bn = base.F64_neg(ax)
	*D(p.Add(a, v(u(A))+8)) = bn
	cW = *D(p.Add(a, u(A)))
	*D(p.Add(a, u(A))) = base.F64_neg(cW)
	ay = bn
Q:
	if base.F64_eq(ay, d(0)) != 0 {
		bo = bm
		goto R
	}
	cX = *D(p.Add(a, u(A)))
	bo = base.F64_div(base.F64_mul(cX, d(1e+06)), ay)
R:
	*D(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 8))) = bo
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = base.F64_sub(base.F64_mul(Z, base.F64_sub(ar, aq)), base.F64_mul(ab, base.F64_sub(ap, ao)))
	cY = *D(p.Add(a, v(u(c))+32))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8))) = cY
	C = l1 + 56
	bp = d(0)
	az = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	if base.F64_lt(az, bp) == 0 {
		aA = az
		goto S
	}
	bq = base.F64_neg(az)
	*D(p.Add(a, v(u(C))+8)) = bq
	cZ = *D(p.Add(a, u(C)))
	*D(p.Add(a, u(C))) = base.F64_neg(cZ)
	aA = bq
S:
	if base.F64_eq(aA, d(0)) != 0 {
		br = bp
		goto T
	}
	c0 = *D(p.Add(a, u(C)))
	br = base.F64_div(base.F64_mul(c0, d(1e+06)), aA)
T:
	*D(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 8))) = br
	goto g
J:
	if N != 0 {
		bX = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(bX)
		cT = *D(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8)))
		cU = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
		bY = base.F64_ge(cT, cU)
		*B(p.Add(a, u(w))) = b(bY)
		goto e
	}
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8)))
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8)))
	if base.F64_lt(bi, bj) != 0 {
		goto U
	}
	ad = bj
V:
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	bl = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
	if base.F64_lt(bk, bl) != 0 {
		goto W
	}
	aw = bl
X:
	if base.F64_ne(ad, aw) == 0 {
		bZ = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(bZ)
		b0 = base.F64_gt(ad, d(0))
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(b0)
		goto e
	}
	b1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(b1)
	b2 = base.F64_gt(ad, aw)
	*B(p.Add(a, u(w))) = b(b2)
	goto e
U:
	ad = bi
	goto V
W:
	aw = bk
	goto X
K:
	Fn29577(m, l0, l2, l3, e, g, k, f, L, N)
	a = m.M
	b6 = m.ExcPending
	if b6 == 0 {
		goto a
	}
L:
	return
P:
	a5 = 0
	ce = m.G0
	G = ce - 16
	m.G0 = G
	c5 = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8))) = c5
	c6 = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, u(G))) = c6
	cf = Fn29370(m, G+8, G)
	a = m.M
	if cf == a5 {
		a6 = a5
		goto Y
	}
	cg = Fn29440(m, g, k)
	a = m.M
	a6 = cg
Y:
	m.G0 = G + 16
	if a6 != 0 {
		goto Z
	}
	a7 = 0
	ch = m.G0
	K = ch - 16
	m.G0 = K
	c7 = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8))) = c7
	c8 = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(K))) = c8
	ci = Fn29370(m, K+8, K)
	a = m.M
	if ci == a7 {
		a8 = a7
		goto aa
	}
	cj = Fn29440(m, g, f)
	a = m.M
	a8 = cj
aa:
	m.G0 = K + 16
	if a8 == 0 {
		goto ab
	}
Z:
	a9 = c + 80
	ck = m.G0
	W = ck - 160
	m.G0 = W
	Fn29589(m, W+8, a9, l1, g)
	a = m.M
	Fn29590(m, l0+152, a9, l1, g)
	a = m.M
	base.MemoryCopy(m, l0, W+8, i(152))
	m.G0 = W + 160
	goto a
ab:
	ba = c + 80
	cl = m.G0
	X = cl - 160
	m.G0 = X
	Fn29591(m, X+8, ba, l1, l2, l3)
	a = m.M
	Fn29592(m, l0+152, ba, l1, l2, l3)
	a = m.M
	base.MemoryCopy(m, l0, X+8, i(152))
	m.G0 = X + 160
	goto a
	goto a
}
func Fn30928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aB, bx, c, f, k, e, g, by, x, bz, bA, N, aC, bB, y, bC i
	var bD, O, aD, bE, z, bF, bG, aE, bH, A, aF, bI, bJ, l, bK, bL i
	var aG, bM, n, bN, bO, aH, bP, aI, q, aJ, bQ, aK, T, bR, aL, r i
	var aM, bS, aN, U, bT, aO, s, aP, bU, aQ, V, bV, aR, t, aS, bW i
	var aT, W, aU, ae, af, bX, o, bY, aV, X, aW, Y, w, aX, aY, aZ i
	var a0, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, C, E, a1 i
	var cb, F, cc, cd, a2, a3, ce, G, cf, cg, a4, a5, ch, P, a6, ci i
	var a7, cj, K, ck, cl, a8, a9, cm, L, cn, co, ba, bb, cp, Q, bc i
	var cq, bd, cr, R, be, cs, ct, S, cu, bf, cv i
	var cw, cx, cy, cz, cA, cB, ag, ah, ai, aj, ak, al, am, an, cC, cD d
	var cE, cF, cG, cH, cI, cJ, cK, ao, Z, cL, ap, aa, cM, aq, ab, cN d
	var ar, ac, bg, bh, cO, cP, cQ, cR, cS, as, at, cT, au, av, cU, cV d
	var cW, cX, cY, bi, bj, bk, bl, cZ, c0, c1, c2, bm, bn, ad, bo, bp d
	var aw, c3, bq, ax, br, c4, ay, c5, bs, c6, bt, az, bu, c7, aA, c8 d
	var bv, c9, da, db, dc, dd, de, df, dg d
	var bw j
	aB = 0
	bx = m.G0
	c = bx - 96
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 12, 4)))
	k = *I(p.Add(a, v(u(l6))+8))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	by = m.G0
	x = by - 16
	m.G0 = x
	cw = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = cw
	cx = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, u(x))) = cx
	bz = Fn29370(m, x+8, x)
	a = m.M
	if bz == aB {
		N = aB
		goto h
	}
	bA = Fn29440(m, e, g)
	a = m.M
	N = bA
h:
	m.G0 = x + 16
	aC = 0
	bB = m.G0
	y = bB - 16
	m.G0 = y
	cy = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = cy
	cz = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, u(y))) = cz
	bC = Fn29370(m, y+8, y)
	a = m.M
	if bC == aC {
		O = aC
		goto i
	}
	bD = Fn29440(m, k, f)
	a = m.M
	O = bD
i:
	m.G0 = y + 16
	if N == 0 {
		goto f
	}
	if O == 0 {
		goto f
	}
	aD = 0
	bE = m.G0
	z = bE - 16
	m.G0 = z
	cA = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8))) = cA
	cB = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(z))) = cB
	bF = Fn29370(m, z+8, z)
	a = m.M
	if bF == aD {
		aE = aD
		goto j
	}
	bG = Fn29440(m, e, f)
	a = m.M
	aE = bG
j:
	m.G0 = z + 16
	if aE == 0 {
		goto b
	}
	bH = m.G0
	A = bH - 224
	m.G0 = A
	Fn30938(m, A+56, l2, 1)
	a = m.M
	base.MemoryFill(m, A+16, i(0), i(40))
	aF = Fn30939(m, l0, A+56)
	a = m.M
	bI = 48
	*H(p.Add(a, base.MemoryEA(m, v(u(aF)), 168, 2))) = h(bI)
	base.MemoryCopy(m, aF+170, A+14, i(42))
	m.G0 = A + 224
a:
	m.G0 = c + 96
	return
b:
	ct = m.G0
	S = ct - 224
	m.G0 = S
	cu = Fn30940(m, S+56)
	a = m.M
	base.MemoryFill(m, S+16, i(0), i(40))
	bf = Fn30939(m, l0, cu)
	a = m.M
	cv = 100
	*H(p.Add(a, base.MemoryEA(m, v(u(bf)), 168, 2))) = h(cv)
	base.MemoryCopy(m, bf+170, S+14, i(42))
	m.G0 = S + 224
	goto a
f:
	bJ = m.G0
	l = bJ - 32
	m.G0 = l
	ag = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = ag
	ah = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, v(u(l))+16)) = ah
	ai = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, v(u(l))+8)) = ai
	aj = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(l))) = aj
	if base.F64_gt(ag, ah) == 0 {
		goto k
	}
	*D(p.Add(a, v(u(l))+16)) = ag
	*D(p.Add(a, v(u(l))+24)) = ah
k:
	if base.F64_gt(ai, aj) == 0 {
		goto l
	}
	*D(p.Add(a, u(l))) = ai
	*D(p.Add(a, v(u(l))+8)) = aj
l:
	bK = Fn29584(m, l+16, l+8)
	a = m.M
	if bK != 0 {
		aG = 1
		goto m
	}
	bL = Fn29584(m, l, l+24)
	a = m.M
	aG = bL
m:
	m.G0 = l + 32
	if aG != 0 {
		goto b
	}
	bM = m.G0
	n = bM - 32
	m.G0 = n
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = ak
	al = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, v(u(n))+16)) = al
	am = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	*D(p.Add(a, v(u(n))+8)) = am
	an = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, u(n))) = an
	if base.F64_gt(ak, al) == 0 {
		goto n
	}
	*D(p.Add(a, v(u(n))+16)) = ak
	*D(p.Add(a, v(u(n))+24)) = al
n:
	if base.F64_gt(am, an) == 0 {
		goto o
	}
	*D(p.Add(a, u(n))) = am
	*D(p.Add(a, v(u(n))+8)) = an
o:
	bN = Fn29584(m, n+16, n+8)
	a = m.M
	if bN != 0 {
		aH = 1
		goto p
	}
	bO = Fn29584(m, n, n+24)
	a = m.M
	aH = bO
p:
	m.G0 = n + 32
	if aH != 0 {
		goto b
	}
	bP = m.G0
	aI = 32
	q = bP - aI
	m.G0 = q
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8))) = 4607182418800017408
	aJ = q + 24
	cC = Fn29585(m, k, f, e, aJ)
	a = m.M
	*D(p.Add(a, v(u(q))+16)) = cC
	*J(p.Add(a, v(u(q))+8)) = 0
	bQ = Fn29574(m, q+16, q+8, aJ)
	a = m.M
	cD = *D(p.Add(a, v(u(q))+16))
	m.G0 = q + aI
	if base.F64_gt(cD, d(0)) != 0 {
		goto q
	}
	aK = -1
r:
	if bQ != 0 {
		goto s
	}
	T = aK
t:
	bR = m.G0
	aL = 32
	r = bR - aL
	m.G0 = r
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8))) = 4607182418800017408
	aM = r + 24
	cE = Fn29585(m, k, f, g, aM)
	a = m.M
	*D(p.Add(a, v(u(r))+16)) = cE
	*J(p.Add(a, v(u(r))+8)) = 0
	bS = Fn29574(m, r+16, r+8, aM)
	a = m.M
	cF = *D(p.Add(a, v(u(r))+16))
	m.G0 = r + aL
	if base.F64_gt(cF, d(0)) != 0 {
		goto u
	}
	aN = -1
v:
	if bS != 0 {
		goto w
	}
	U = aN
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = U
	*I(p.Add(a, v(u(c))+80)) = T
	if U*T == 1 {
		goto b
	}
	bT = m.G0
	aO = 32
	s = bT - aO
	m.G0 = s
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8))) = 4607182418800017408
	aP = s + 24
	cG = Fn29585(m, e, g, k, aP)
	a = m.M
	*D(p.Add(a, v(u(s))+16)) = cG
	*J(p.Add(a, v(u(s))+8)) = 0
	bU = Fn29574(m, s+16, s+8, aP)
	a = m.M
	cH = *D(p.Add(a, v(u(s))+16))
	m.G0 = s + aO
	if base.F64_gt(cH, d(0)) != 0 {
		goto y
	}
	aQ = -1
z:
	if bU != 0 {
		goto A
	}
	V = aQ
B:
	bV = m.G0
	aR = 32
	t = bV - aR
	m.G0 = t
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8))) = 4607182418800017408
	aS = t + 24
	cI = Fn29585(m, e, g, f, aS)
	a = m.M
	*D(p.Add(a, v(u(t))+16)) = cI
	*J(p.Add(a, v(u(t))+8)) = 0
	bW = Fn29574(m, t+16, t+8, aS)
	a = m.M
	cJ = *D(p.Add(a, v(u(t))+16))
	m.G0 = t + aR
	if base.F64_gt(cJ, d(0)) != 0 {
		goto C
	}
	aT = -1
D:
	if bW != 0 {
		goto E
	}
	W = aT
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = W
	*I(p.Add(a, v(u(c))+88)) = V
	if W*V == 1 {
		goto b
	}
	cK = *D(p.Add(a, v(u(g))+8))
	ao = *D(p.Add(a, v(u(e))+8))
	Z = base.F64_sub(cK, ao)
	*D(p.Add(a, v(u(c))+72)) = Z
	cL = *D(p.Add(a, v(u(f))+8))
	ap = *D(p.Add(a, v(u(k))+8))
	aa = base.F64_sub(cL, ap)
	*D(p.Add(a, v(u(c))+64)) = aa
	cM = *D(p.Add(a, v(u(g))+16))
	aq = *D(p.Add(a, v(u(e))+16))
	ab = base.F64_sub(cM, aq)
	*D(p.Add(a, v(u(c))+56)) = ab
	cN = *D(p.Add(a, v(u(f))+16))
	ar = *D(p.Add(a, v(u(k))+16))
	ac = base.F64_sub(cN, ar)
	*D(p.Add(a, v(u(c))+48)) = ac
	if U|T|V|W == 0 {
		bi = Z
		bj = aa
		bk = ab
		bl = ac
		goto G
	}
	bg = base.F64_mul(Z, ac)
	bh = base.F64_mul(aa, ab)
	*D(p.Add(a, v(u(c))+40)) = base.F64_sub(bg, bh)
	*D(p.Add(a, v(u(c))+32)) = base.F64_sub(bh, bg)
	aU = 24
	ae = c + aU
	af = 48
	bX = m.G0
	o = bX - af
	m.G0 = o
	cO = *D(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 8))) = base.F64_abs(cO)
	cP = *D(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*D(p.Add(a, v(u(o))+32)) = base.F64_abs(cP)
	cQ = *D(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*D(p.Add(a, v(u(o))+24)) = base.F64_abs(cQ)
	cR = *D(p.Add(a, base.MemoryEA(m, v(u(c+af)), 0, 8)))
	*D(p.Add(a, v(u(o))+16)) = base.F64_abs(cR)
	*J(p.Add(a, v(u(o))+8)) = 4607182418800017408
	bY = Fn29586(m, o+40, o+32, o+aU, o+16, o+8)
	a = m.M
	cS = *D(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = cS
	m.G0 = o + af
	*J(p.Add(a, v(u(c))+16)) = 0
	as = *D(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	at = *D(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	if base.F64_eq(as, at) != 0 {
		X = 1
		goto c
	}
	aV = 0
	if 9218868437227405311 < base.I64_reinterpret_f64(as)&9223372036854775807 {
		X = aV
		goto c
	}
	if 9218868437227405312 <= base.I64_reinterpret_f64(at)&9223372036854775807 {
		X = aV
		goto c
	}
	cT = *D(p.Add(a, u(ae)))
	X = base.F64_le(base.F64_abs(base.F64_sub(as, at)), base.F64_mul(cT, d(2.220446049250313e-16)))
c:
	if X != 0 {
		goto H
	}
	au = *D(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	if base.F64_eq(au, av) != 0 {
		Y = 1
		goto d
	}
	aW = 0
	if 9218868437227405311 < base.I64_reinterpret_f64(au)&9223372036854775807 {
		Y = aW
		goto d
	}
	if 9218868437227405312 <= base.I64_reinterpret_f64(av)&9223372036854775807 {
		Y = aW
		goto d
	}
	cU = *D(p.Add(a, u(ae)))
	Y = base.F64_le(base.F64_abs(base.F64_sub(au, av)), base.F64_mul(cU, d(2.220446049250313e-16)))
d:
	if Y == 0 {
		goto I
	}
H:
	bw = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = bw
	*J(p.Add(a, v(u(c))+80)) = bw
	cV = *D(p.Add(a, v(u(c))+48))
	cW = *D(p.Add(a, v(u(c))+64))
	cX = *D(p.Add(a, v(u(c))+56))
	cY = *D(p.Add(a, v(u(c))+72))
	bi = cY
	bj = cW
	bk = cX
	bl = cV
G:
	*D(p.Add(a, v(u(c))+40)) = base.F64_abs(bi)
	*D(p.Add(a, v(u(c))+32)) = base.F64_abs(bk)
	*D(p.Add(a, v(u(c))+24)) = base.F64_abs(bj)
	*D(p.Add(a, v(u(c))+16)) = base.F64_abs(bl)
	w = c + 14
	aX = c + 40
	aY = c + 32
	aZ = c + 24
	a0 = c + 16
	if N == 0 {
		goto J
	}
	bZ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(bZ)
	cZ = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	c0 = *D(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 8)))
	b0 = base.F64_ge(cZ, c0)
	*B(p.Add(a, u(w))) = b(b0)
e:
	b7 = i(*B(p.Add(a, v(u(c))+15)))
	if b7 != 1 {
		goto g
	}
	b8 = i(*B(p.Add(a, v(u(c))+14)))
	if b8 != 1 {
		goto K
	}
	Fn30931(m, l0, l2, l3, e, g, k, f, N, O)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto L
	}
	goto a
q:
	aK = 1
	goto r
s:
	T = 0
	goto t
u:
	aN = 1
	goto v
w:
	U = 0
	goto x
y:
	aQ = 1
	goto z
A:
	V = 0
	goto B
C:
	aT = 1
	goto D
E:
	W = 0
	goto F
g:
	a1 = 0
	cb = m.G0
	F = cb - 16
	m.G0 = F
	c9 = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8))) = c9
	da = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, u(F))) = da
	cc = Fn29370(m, F+8, F)
	a = m.M
	if cc == a1 {
		a2 = a1
		goto M
	}
	cd = Fn29440(m, e, k)
	a = m.M
	a2 = cd
M:
	m.G0 = F + 16
	if a2 != 0 {
		goto N
	}
	a3 = 0
	ce = m.G0
	G = ce - 16
	m.G0 = G
	db = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8))) = db
	dc = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(G))) = dc
	cf = Fn29370(m, G+8, G)
	a = m.M
	if cf == a3 {
		a4 = a3
		goto O
	}
	cg = Fn29440(m, e, f)
	a = m.M
	a4 = cg
O:
	m.G0 = G + 16
	if a4 == 0 {
		goto P
	}
N:
	a5 = c + 80
	ch = m.G0
	P = ch - 224
	m.G0 = P
	a6 = P + 56
	Fn30943(m, a6, a5, l1, e)
	a = m.M
	Fn29590(m, P+12, a5, l1, e)
	a = m.M
	ci = Fn30939(m, l0, a6)
	a = m.M
	base.MemoryCopy(m, ci+168, P+12, i(44))
	m.G0 = P + 224
	goto a
I:
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = base.F64_sub(base.F64_mul(aa, base.F64_sub(aq, ar)), base.F64_mul(ac, base.F64_sub(ao, ap)))
	c3 = *D(p.Add(a, v(u(c))+40))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = c3
	C = l1 + 32
	bq = d(0)
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	if base.F64_lt(ax, bq) == 0 {
		ay = ax
		goto Q
	}
	br = base.F64_neg(ax)
	*D(p.Add(a, v(u(C))+8)) = br
	c4 = *D(p.Add(a, u(C)))
	*D(p.Add(a, u(C))) = base.F64_neg(c4)
	ay = br
Q:
	if base.F64_eq(ay, d(0)) != 0 {
		bs = bq
		goto R
	}
	c5 = *D(p.Add(a, u(C)))
	bs = base.F64_div(base.F64_mul(c5, d(1e+06)), ay)
R:
	*D(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 8))) = bs
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = base.F64_sub(base.F64_mul(Z, base.F64_sub(ar, aq)), base.F64_mul(ab, base.F64_sub(ap, ao)))
	c6 = *D(p.Add(a, v(u(c))+32))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8))) = c6
	E = l1 + 56
	bt = d(0)
	az = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	if base.F64_lt(az, bt) == 0 {
		aA = az
		goto S
	}
	bu = base.F64_neg(az)
	*D(p.Add(a, v(u(E))+8)) = bu
	c7 = *D(p.Add(a, u(E)))
	*D(p.Add(a, u(E))) = base.F64_neg(c7)
	aA = bu
S:
	if base.F64_eq(aA, d(0)) != 0 {
		bv = bt
		goto T
	}
	c8 = *D(p.Add(a, u(E)))
	bv = base.F64_div(base.F64_mul(c8, d(1e+06)), aA)
T:
	*D(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 8))) = bv
	goto g
J:
	if O != 0 {
		b1 = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(b1)
		c1 = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
		c2 = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8)))
		b2 = base.F64_ge(c1, c2)
		*B(p.Add(a, u(w))) = b(b2)
		goto e
	}
	bm = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	bn = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
	if base.F64_lt(bm, bn) != 0 {
		goto U
	}
	ad = bn
V:
	bo = *D(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 8)))
	bp = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8)))
	if base.F64_lt(bo, bp) != 0 {
		goto W
	}
	aw = bp
X:
	if base.F64_ne(ad, aw) == 0 {
		b3 = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(b3)
		b4 = base.F64_gt(ad, d(0))
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(b4)
		goto e
	}
	b5 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(b5)
	b6 = base.F64_gt(ad, aw)
	*B(p.Add(a, u(w))) = b(b6)
	goto e
U:
	ad = bm
	goto V
W:
	aw = bo
	goto X
K:
	Fn30932(m, l0, l2, l3, e, g, k, f, N, O)
	a = m.M
	ca = m.ExcPending
	if ca == 0 {
		goto a
	}
L:
	return
P:
	a7 = 0
	cj = m.G0
	K = cj - 16
	m.G0 = K
	dd = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8))) = dd
	de = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, u(K))) = de
	ck = Fn29370(m, K+8, K)
	a = m.M
	if ck == a7 {
		a8 = a7
		goto Y
	}
	cl = Fn29440(m, g, k)
	a = m.M
	a8 = cl
Y:
	m.G0 = K + 16
	if a8 != 0 {
		goto Z
	}
	a9 = 0
	cm = m.G0
	L = cm - 16
	m.G0 = L
	df = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8))) = df
	dg = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(L))) = dg
	cn = Fn29370(m, L+8, L)
	a = m.M
	if cn == a9 {
		ba = a9
		goto aa
	}
	co = Fn29440(m, g, f)
	a = m.M
	ba = co
aa:
	m.G0 = L + 16
	if ba == 0 {
		goto ab
	}
Z:
	bb = c + 80
	cp = m.G0
	Q = cp - 224
	m.G0 = Q
	bc = Q + 56
	Fn30943(m, bc, bb, l1, g)
	a = m.M
	Fn29590(m, Q+12, bb, l1, g)
	a = m.M
	cq = Fn30939(m, l0, bc)
	a = m.M
	base.MemoryCopy(m, cq+168, Q+12, i(44))
	m.G0 = Q + 224
	goto a
ab:
	bd = c + 80
	cr = m.G0
	R = cr - 224
	m.G0 = R
	be = R + 56
	Fn30944(m, be, bd, l1, l2, l3)
	a = m.M
	Fn29592(m, R+12, bd, l1, l2, l3)
	a = m.M
	cs = Fn30939(m, l0, be)
	a = m.M
	base.MemoryCopy(m, cs+168, R+12, i(44))
	m.G0 = R + 224
	goto a
	goto a
}
func Fn31169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aB, bx, c, f, k, e, g, by, x, bz, bA, N, aC, bB, y, bC i
	var bD, O, aD, bE, z, bF, bG, aE, bH, A, aF, bI, bJ, l, bK, bL i
	var aG, bM, n, bN, bO, aH, bP, aI, q, aJ, bQ, aK, T, bR, aL, r i
	var aM, bS, aN, U, bT, aO, s, aP, bU, aQ, V, bV, aR, t, aS, bW i
	var aT, W, aU, ae, af, bX, o, bY, aV, X, aW, Y, w, aX, aY, aZ i
	var a0, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, C, E, a1 i
	var cb, F, cc, cd, a2, a3, ce, G, cf, cg, a4, a5, ch, P, a6, ci i
	var a7, cj, K, ck, cl, a8, a9, cm, L, cn, co, ba, bb, cp, Q, bc i
	var cq, bd, cr, R, be, cs, ct, S, cu, bf, cv i
	var cw, cx, cy, cz, cA, cB, ag, ah, ai, aj, ak, al, am, an, cC, cD d
	var cE, cF, cG, cH, cI, cJ, cK, ao, Z, cL, ap, aa, cM, aq, ab, cN d
	var ar, ac, bg, bh, cO, cP, cQ, cR, cS, as, at, cT, au, av, cU, cV d
	var cW, cX, cY, bi, bj, bk, bl, cZ, c0, c1, c2, bm, bn, ad, bo, bp d
	var aw, c3, bq, ax, br, c4, ay, c5, bs, c6, bt, az, bu, c7, aA, c8 d
	var bv, c9, da, db, dc, dd, de, df, dg d
	var bw j
	aB = 0
	bx = m.G0
	c = bx - 96
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 12, 4)))
	k = *I(p.Add(a, v(u(l6))+8))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	by = m.G0
	x = by - 16
	m.G0 = x
	cw = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = cw
	cx = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, u(x))) = cx
	bz = Fn29370(m, x+8, x)
	a = m.M
	if bz == aB {
		N = aB
		goto h
	}
	bA = Fn29440(m, e, g)
	a = m.M
	N = bA
h:
	m.G0 = x + 16
	aC = 0
	bB = m.G0
	y = bB - 16
	m.G0 = y
	cy = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = cy
	cz = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, u(y))) = cz
	bC = Fn29370(m, y+8, y)
	a = m.M
	if bC == aC {
		O = aC
		goto i
	}
	bD = Fn29440(m, k, f)
	a = m.M
	O = bD
i:
	m.G0 = y + 16
	if N == 0 {
		goto f
	}
	if O == 0 {
		goto f
	}
	aD = 0
	bE = m.G0
	z = bE - 16
	m.G0 = z
	cA = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8))) = cA
	cB = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(z))) = cB
	bF = Fn29370(m, z+8, z)
	a = m.M
	if bF == aD {
		aE = aD
		goto j
	}
	bG = Fn29440(m, e, f)
	a = m.M
	aE = bG
j:
	m.G0 = z + 16
	if aE == 0 {
		goto b
	}
	bH = m.G0
	A = bH - 224
	m.G0 = A
	Fn30938(m, A+56, l2, 1)
	a = m.M
	base.MemoryFill(m, A+16, i(0), i(40))
	aF = Fn30939(m, l0, A+56)
	a = m.M
	bI = 48
	*H(p.Add(a, base.MemoryEA(m, v(u(aF)), 168, 2))) = h(bI)
	base.MemoryCopy(m, aF+170, A+14, i(42))
	m.G0 = A + 224
a:
	m.G0 = c + 96
	return
b:
	ct = m.G0
	S = ct - 224
	m.G0 = S
	cu = Fn30940(m, S+56)
	a = m.M
	base.MemoryFill(m, S+16, i(0), i(40))
	bf = Fn30939(m, l0, cu)
	a = m.M
	cv = 100
	*H(p.Add(a, base.MemoryEA(m, v(u(bf)), 168, 2))) = h(cv)
	base.MemoryCopy(m, bf+170, S+14, i(42))
	m.G0 = S + 224
	goto a
f:
	bJ = m.G0
	l = bJ - 32
	m.G0 = l
	ag = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = ag
	ah = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, v(u(l))+16)) = ah
	ai = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, v(u(l))+8)) = ai
	aj = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(l))) = aj
	if base.F64_gt(ag, ah) == 0 {
		goto k
	}
	*D(p.Add(a, v(u(l))+16)) = ag
	*D(p.Add(a, v(u(l))+24)) = ah
k:
	if base.F64_gt(ai, aj) == 0 {
		goto l
	}
	*D(p.Add(a, u(l))) = ai
	*D(p.Add(a, v(u(l))+8)) = aj
l:
	bK = Fn29584(m, l+16, l+8)
	a = m.M
	if bK != 0 {
		aG = 1
		goto m
	}
	bL = Fn29584(m, l, l+24)
	a = m.M
	aG = bL
m:
	m.G0 = l + 32
	if aG != 0 {
		goto b
	}
	bM = m.G0
	n = bM - 32
	m.G0 = n
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = ak
	al = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, v(u(n))+16)) = al
	am = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	*D(p.Add(a, v(u(n))+8)) = am
	an = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, u(n))) = an
	if base.F64_gt(ak, al) == 0 {
		goto n
	}
	*D(p.Add(a, v(u(n))+16)) = ak
	*D(p.Add(a, v(u(n))+24)) = al
n:
	if base.F64_gt(am, an) == 0 {
		goto o
	}
	*D(p.Add(a, u(n))) = am
	*D(p.Add(a, v(u(n))+8)) = an
o:
	bN = Fn29584(m, n+16, n+8)
	a = m.M
	if bN != 0 {
		aH = 1
		goto p
	}
	bO = Fn29584(m, n, n+24)
	a = m.M
	aH = bO
p:
	m.G0 = n + 32
	if aH != 0 {
		goto b
	}
	bP = m.G0
	aI = 32
	q = bP - aI
	m.G0 = q
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8))) = 4607182418800017408
	aJ = q + 24
	cC = Fn29585(m, k, f, e, aJ)
	a = m.M
	*D(p.Add(a, v(u(q))+16)) = cC
	*J(p.Add(a, v(u(q))+8)) = 0
	bQ = Fn29574(m, q+16, q+8, aJ)
	a = m.M
	cD = *D(p.Add(a, v(u(q))+16))
	m.G0 = q + aI
	if base.F64_gt(cD, d(0)) != 0 {
		goto q
	}
	aK = -1
r:
	if bQ != 0 {
		goto s
	}
	T = aK
t:
	bR = m.G0
	aL = 32
	r = bR - aL
	m.G0 = r
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8))) = 4607182418800017408
	aM = r + 24
	cE = Fn29585(m, k, f, g, aM)
	a = m.M
	*D(p.Add(a, v(u(r))+16)) = cE
	*J(p.Add(a, v(u(r))+8)) = 0
	bS = Fn29574(m, r+16, r+8, aM)
	a = m.M
	cF = *D(p.Add(a, v(u(r))+16))
	m.G0 = r + aL
	if base.F64_gt(cF, d(0)) != 0 {
		goto u
	}
	aN = -1
v:
	if bS != 0 {
		goto w
	}
	U = aN
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = U
	*I(p.Add(a, v(u(c))+80)) = T
	if U*T == 1 {
		goto b
	}
	bT = m.G0
	aO = 32
	s = bT - aO
	m.G0 = s
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8))) = 4607182418800017408
	aP = s + 24
	cG = Fn29585(m, e, g, k, aP)
	a = m.M
	*D(p.Add(a, v(u(s))+16)) = cG
	*J(p.Add(a, v(u(s))+8)) = 0
	bU = Fn29574(m, s+16, s+8, aP)
	a = m.M
	cH = *D(p.Add(a, v(u(s))+16))
	m.G0 = s + aO
	if base.F64_gt(cH, d(0)) != 0 {
		goto y
	}
	aQ = -1
z:
	if bU != 0 {
		goto A
	}
	V = aQ
B:
	bV = m.G0
	aR = 32
	t = bV - aR
	m.G0 = t
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8))) = 4607182418800017408
	aS = t + 24
	cI = Fn29585(m, e, g, f, aS)
	a = m.M
	*D(p.Add(a, v(u(t))+16)) = cI
	*J(p.Add(a, v(u(t))+8)) = 0
	bW = Fn29574(m, t+16, t+8, aS)
	a = m.M
	cJ = *D(p.Add(a, v(u(t))+16))
	m.G0 = t + aR
	if base.F64_gt(cJ, d(0)) != 0 {
		goto C
	}
	aT = -1
D:
	if bW != 0 {
		goto E
	}
	W = aT
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = W
	*I(p.Add(a, v(u(c))+88)) = V
	if W*V == 1 {
		goto b
	}
	cK = *D(p.Add(a, v(u(g))+8))
	ao = *D(p.Add(a, v(u(e))+8))
	Z = base.F64_sub(cK, ao)
	*D(p.Add(a, v(u(c))+72)) = Z
	cL = *D(p.Add(a, v(u(f))+8))
	ap = *D(p.Add(a, v(u(k))+8))
	aa = base.F64_sub(cL, ap)
	*D(p.Add(a, v(u(c))+64)) = aa
	cM = *D(p.Add(a, v(u(g))+16))
	aq = *D(p.Add(a, v(u(e))+16))
	ab = base.F64_sub(cM, aq)
	*D(p.Add(a, v(u(c))+56)) = ab
	cN = *D(p.Add(a, v(u(f))+16))
	ar = *D(p.Add(a, v(u(k))+16))
	ac = base.F64_sub(cN, ar)
	*D(p.Add(a, v(u(c))+48)) = ac
	if U|T|V|W == 0 {
		bi = Z
		bj = aa
		bk = ab
		bl = ac
		goto G
	}
	bg = base.F64_mul(Z, ac)
	bh = base.F64_mul(aa, ab)
	*D(p.Add(a, v(u(c))+40)) = base.F64_sub(bg, bh)
	*D(p.Add(a, v(u(c))+32)) = base.F64_sub(bh, bg)
	aU = 24
	ae = c + aU
	af = 48
	bX = m.G0
	o = bX - af
	m.G0 = o
	cO = *D(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 8))) = base.F64_abs(cO)
	cP = *D(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*D(p.Add(a, v(u(o))+32)) = base.F64_abs(cP)
	cQ = *D(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*D(p.Add(a, v(u(o))+24)) = base.F64_abs(cQ)
	cR = *D(p.Add(a, base.MemoryEA(m, v(u(c+af)), 0, 8)))
	*D(p.Add(a, v(u(o))+16)) = base.F64_abs(cR)
	*J(p.Add(a, v(u(o))+8)) = 4607182418800017408
	bY = Fn29586(m, o+40, o+32, o+aU, o+16, o+8)
	a = m.M
	cS = *D(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = cS
	m.G0 = o + af
	*J(p.Add(a, v(u(c))+16)) = 0
	as = *D(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	at = *D(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	if base.F64_eq(as, at) != 0 {
		X = 1
		goto c
	}
	aV = 0
	if 9218868437227405311 < base.I64_reinterpret_f64(as)&9223372036854775807 {
		X = aV
		goto c
	}
	if 9218868437227405312 <= base.I64_reinterpret_f64(at)&9223372036854775807 {
		X = aV
		goto c
	}
	cT = *D(p.Add(a, u(ae)))
	X = base.F64_le(base.F64_abs(base.F64_sub(as, at)), base.F64_mul(cT, d(2.220446049250313e-16)))
c:
	if X != 0 {
		goto H
	}
	au = *D(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	if base.F64_eq(au, av) != 0 {
		Y = 1
		goto d
	}
	aW = 0
	if 9218868437227405311 < base.I64_reinterpret_f64(au)&9223372036854775807 {
		Y = aW
		goto d
	}
	if 9218868437227405312 <= base.I64_reinterpret_f64(av)&9223372036854775807 {
		Y = aW
		goto d
	}
	cU = *D(p.Add(a, u(ae)))
	Y = base.F64_le(base.F64_abs(base.F64_sub(au, av)), base.F64_mul(cU, d(2.220446049250313e-16)))
d:
	if Y == 0 {
		goto I
	}
H:
	bw = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = bw
	*J(p.Add(a, v(u(c))+80)) = bw
	cV = *D(p.Add(a, v(u(c))+48))
	cW = *D(p.Add(a, v(u(c))+64))
	cX = *D(p.Add(a, v(u(c))+56))
	cY = *D(p.Add(a, v(u(c))+72))
	bi = cY
	bj = cW
	bk = cX
	bl = cV
G:
	*D(p.Add(a, v(u(c))+40)) = base.F64_abs(bi)
	*D(p.Add(a, v(u(c))+32)) = base.F64_abs(bk)
	*D(p.Add(a, v(u(c))+24)) = base.F64_abs(bj)
	*D(p.Add(a, v(u(c))+16)) = base.F64_abs(bl)
	w = c + 14
	aX = c + 40
	aY = c + 32
	aZ = c + 24
	a0 = c + 16
	if N == 0 {
		goto J
	}
	bZ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(bZ)
	cZ = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	c0 = *D(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 8)))
	b0 = base.F64_ge(cZ, c0)
	*B(p.Add(a, u(w))) = b(b0)
e:
	b7 = i(*B(p.Add(a, v(u(c))+15)))
	if b7 != 1 {
		goto g
	}
	b8 = i(*B(p.Add(a, v(u(c))+14)))
	if b8 != 1 {
		goto K
	}
	Fn30931(m, l0, l2, l3, e, g, k, f, N, O)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto L
	}
	goto a
q:
	aK = 1
	goto r
s:
	T = 0
	goto t
u:
	aN = 1
	goto v
w:
	U = 0
	goto x
y:
	aQ = 1
	goto z
A:
	V = 0
	goto B
C:
	aT = 1
	goto D
E:
	W = 0
	goto F
g:
	a1 = 0
	cb = m.G0
	F = cb - 16
	m.G0 = F
	c9 = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8))) = c9
	da = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, u(F))) = da
	cc = Fn29370(m, F+8, F)
	a = m.M
	if cc == a1 {
		a2 = a1
		goto M
	}
	cd = Fn29440(m, e, k)
	a = m.M
	a2 = cd
M:
	m.G0 = F + 16
	if a2 != 0 {
		goto N
	}
	a3 = 0
	ce = m.G0
	G = ce - 16
	m.G0 = G
	db = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8))) = db
	dc = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(G))) = dc
	cf = Fn29370(m, G+8, G)
	a = m.M
	if cf == a3 {
		a4 = a3
		goto O
	}
	cg = Fn29440(m, e, f)
	a = m.M
	a4 = cg
O:
	m.G0 = G + 16
	if a4 == 0 {
		goto P
	}
N:
	a5 = c + 80
	ch = m.G0
	P = ch - 224
	m.G0 = P
	a6 = P + 56
	Fn30943(m, a6, a5, l1, e)
	a = m.M
	Fn29590(m, P+12, a5, l1, e)
	a = m.M
	ci = Fn30939(m, l0, a6)
	a = m.M
	base.MemoryCopy(m, ci+168, P+12, i(44))
	m.G0 = P + 224
	goto a
I:
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = base.F64_sub(base.F64_mul(aa, base.F64_sub(aq, ar)), base.F64_mul(ac, base.F64_sub(ao, ap)))
	c3 = *D(p.Add(a, v(u(c))+40))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = c3
	C = l1 + 32
	bq = d(0)
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	if base.F64_lt(ax, bq) == 0 {
		ay = ax
		goto Q
	}
	br = base.F64_neg(ax)
	*D(p.Add(a, v(u(C))+8)) = br
	c4 = *D(p.Add(a, u(C)))
	*D(p.Add(a, u(C))) = base.F64_neg(c4)
	ay = br
Q:
	if base.F64_eq(ay, d(0)) != 0 {
		bs = bq
		goto R
	}
	c5 = *D(p.Add(a, u(C)))
	bs = base.F64_div(base.F64_mul(c5, d(1e+06)), ay)
R:
	*D(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 8))) = bs
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = base.F64_sub(base.F64_mul(Z, base.F64_sub(ar, aq)), base.F64_mul(ab, base.F64_sub(ap, ao)))
	c6 = *D(p.Add(a, v(u(c))+32))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8))) = c6
	E = l1 + 56
	bt = d(0)
	az = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	if base.F64_lt(az, bt) == 0 {
		aA = az
		goto S
	}
	bu = base.F64_neg(az)
	*D(p.Add(a, v(u(E))+8)) = bu
	c7 = *D(p.Add(a, u(E)))
	*D(p.Add(a, u(E))) = base.F64_neg(c7)
	aA = bu
S:
	if base.F64_eq(aA, d(0)) != 0 {
		bv = bt
		goto T
	}
	c8 = *D(p.Add(a, u(E)))
	bv = base.F64_div(base.F64_mul(c8, d(1e+06)), aA)
T:
	*D(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 8))) = bv
	goto g
J:
	if O != 0 {
		b1 = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(b1)
		c1 = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
		c2 = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8)))
		b2 = base.F64_ge(c1, c2)
		*B(p.Add(a, u(w))) = b(b2)
		goto e
	}
	bm = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	bn = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
	if base.F64_lt(bm, bn) != 0 {
		goto U
	}
	ad = bn
V:
	bo = *D(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 8)))
	bp = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8)))
	if base.F64_lt(bo, bp) != 0 {
		goto W
	}
	aw = bp
X:
	if base.F64_ne(ad, aw) == 0 {
		b3 = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(b3)
		b4 = base.F64_gt(ad, d(0))
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(b4)
		goto e
	}
	b5 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(b5)
	b6 = base.F64_gt(ad, aw)
	*B(p.Add(a, u(w))) = b(b6)
	goto e
U:
	ad = bm
	goto V
W:
	aw = bo
	goto X
K:
	Fn30932(m, l0, l2, l3, e, g, k, f, N, O)
	a = m.M
	ca = m.ExcPending
	if ca == 0 {
		goto a
	}
L:
	return
P:
	a7 = 0
	cj = m.G0
	K = cj - 16
	m.G0 = K
	dd = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8))) = dd
	de = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, u(K))) = de
	ck = Fn29370(m, K+8, K)
	a = m.M
	if ck == a7 {
		a8 = a7
		goto Y
	}
	cl = Fn29440(m, g, k)
	a = m.M
	a8 = cl
Y:
	m.G0 = K + 16
	if a8 != 0 {
		goto Z
	}
	a9 = 0
	cm = m.G0
	L = cm - 16
	m.G0 = L
	df = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8))) = df
	dg = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(L))) = dg
	cn = Fn29370(m, L+8, L)
	a = m.M
	if cn == a9 {
		ba = a9
		goto aa
	}
	co = Fn29440(m, g, f)
	a = m.M
	ba = co
aa:
	m.G0 = L + 16
	if ba == 0 {
		goto ab
	}
Z:
	bb = c + 80
	cp = m.G0
	Q = cp - 224
	m.G0 = Q
	bc = Q + 56
	Fn30943(m, bc, bb, l1, g)
	a = m.M
	Fn29590(m, Q+12, bb, l1, g)
	a = m.M
	cq = Fn30939(m, l0, bc)
	a = m.M
	base.MemoryCopy(m, cq+168, Q+12, i(44))
	m.G0 = Q + 224
	goto a
ab:
	bd = c + 80
	cr = m.G0
	R = cr - 224
	m.G0 = R
	be = R + 56
	Fn30944(m, be, bd, l1, l2, l3)
	a = m.M
	Fn29592(m, R+12, bd, l1, l2, l3)
	a = m.M
	cs = Fn30939(m, l0, be)
	a = m.M
	base.MemoryCopy(m, cs+168, R+12, i(44))
	m.G0 = R + 224
	goto a
	goto a
}
func Fn31243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aB, bx, c, f, k, e, g, by, x, bz, bA, N, aC, bB, y, bC i
	var bD, O, aD, bE, z, bF, bG, aE, bH, A, aF, bI, bJ, l, bK, bL i
	var aG, bM, n, bN, bO, aH, bP, aI, q, aJ, bQ, aK, T, bR, aL, r i
	var aM, bS, aN, U, bT, aO, s, aP, bU, aQ, V, bV, aR, t, aS, bW i
	var aT, W, aU, ae, af, bX, o, bY, aV, X, aW, Y, w, aX, aY, aZ i
	var a0, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, C, E, a1 i
	var cb, F, cc, cd, a2, a3, ce, G, cf, cg, a4, a5, ch, P, a6, ci i
	var a7, cj, K, ck, cl, a8, a9, cm, L, cn, co, ba, bb, cp, Q, bc i
	var cq, bd, cr, R, be, cs, ct, S, cu, bf, cv i
	var cw, cx, cy, cz, cA, cB, ag, ah, ai, aj, ak, al, am, an, cC, cD d
	var cE, cF, cG, cH, cI, cJ, cK, ao, Z, cL, ap, aa, cM, aq, ab, cN d
	var ar, ac, bg, bh, cO, cP, cQ, cR, cS, as, at, cT, au, av, cU, cV d
	var cW, cX, cY, bi, bj, bk, bl, cZ, c0, c1, c2, bm, bn, ad, bo, bp d
	var aw, c3, bq, ax, br, c4, ay, c5, bs, c6, bt, az, bu, c7, aA, c8 d
	var bv, c9, da, db, dc, dd, de, df, dg d
	var bw j
	aB = 0
	bx = m.G0
	c = bx - 96
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 12, 4)))
	k = *I(p.Add(a, v(u(l6))+8))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	by = m.G0
	x = by - 16
	m.G0 = x
	cw = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = cw
	cx = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, u(x))) = cx
	bz = Fn29370(m, x+8, x)
	a = m.M
	if bz == aB {
		N = aB
		goto h
	}
	bA = Fn29440(m, e, g)
	a = m.M
	N = bA
h:
	m.G0 = x + 16
	aC = 0
	bB = m.G0
	y = bB - 16
	m.G0 = y
	cy = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = cy
	cz = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, u(y))) = cz
	bC = Fn29370(m, y+8, y)
	a = m.M
	if bC == aC {
		O = aC
		goto i
	}
	bD = Fn29440(m, k, f)
	a = m.M
	O = bD
i:
	m.G0 = y + 16
	if N == 0 {
		goto f
	}
	if O == 0 {
		goto f
	}
	aD = 0
	bE = m.G0
	z = bE - 16
	m.G0 = z
	cA = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8))) = cA
	cB = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(z))) = cB
	bF = Fn29370(m, z+8, z)
	a = m.M
	if bF == aD {
		aE = aD
		goto j
	}
	bG = Fn29440(m, e, f)
	a = m.M
	aE = bG
j:
	m.G0 = z + 16
	if aE == 0 {
		goto b
	}
	bH = m.G0
	A = bH - 224
	m.G0 = A
	Fn30938(m, A+56, l2, 1)
	a = m.M
	base.MemoryFill(m, A+16, i(0), i(40))
	aF = Fn30939(m, l0, A+56)
	a = m.M
	bI = 48
	*H(p.Add(a, base.MemoryEA(m, v(u(aF)), 168, 2))) = h(bI)
	base.MemoryCopy(m, aF+170, A+14, i(42))
	m.G0 = A + 224
a:
	m.G0 = c + 96
	return
b:
	ct = m.G0
	S = ct - 224
	m.G0 = S
	cu = Fn30940(m, S+56)
	a = m.M
	base.MemoryFill(m, S+16, i(0), i(40))
	bf = Fn30939(m, l0, cu)
	a = m.M
	cv = 100
	*H(p.Add(a, base.MemoryEA(m, v(u(bf)), 168, 2))) = h(cv)
	base.MemoryCopy(m, bf+170, S+14, i(42))
	m.G0 = S + 224
	goto a
f:
	bJ = m.G0
	l = bJ - 32
	m.G0 = l
	ag = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = ag
	ah = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, v(u(l))+16)) = ah
	ai = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, v(u(l))+8)) = ai
	aj = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(l))) = aj
	if base.F64_gt(ag, ah) == 0 {
		goto k
	}
	*D(p.Add(a, v(u(l))+16)) = ag
	*D(p.Add(a, v(u(l))+24)) = ah
k:
	if base.F64_gt(ai, aj) == 0 {
		goto l
	}
	*D(p.Add(a, u(l))) = ai
	*D(p.Add(a, v(u(l))+8)) = aj
l:
	bK = Fn29584(m, l+16, l+8)
	a = m.M
	if bK != 0 {
		aG = 1
		goto m
	}
	bL = Fn29584(m, l, l+24)
	a = m.M
	aG = bL
m:
	m.G0 = l + 32
	if aG != 0 {
		goto b
	}
	bM = m.G0
	n = bM - 32
	m.G0 = n
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = ak
	al = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, v(u(n))+16)) = al
	am = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	*D(p.Add(a, v(u(n))+8)) = am
	an = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, u(n))) = an
	if base.F64_gt(ak, al) == 0 {
		goto n
	}
	*D(p.Add(a, v(u(n))+16)) = ak
	*D(p.Add(a, v(u(n))+24)) = al
n:
	if base.F64_gt(am, an) == 0 {
		goto o
	}
	*D(p.Add(a, u(n))) = am
	*D(p.Add(a, v(u(n))+8)) = an
o:
	bN = Fn29584(m, n+16, n+8)
	a = m.M
	if bN != 0 {
		aH = 1
		goto p
	}
	bO = Fn29584(m, n, n+24)
	a = m.M
	aH = bO
p:
	m.G0 = n + 32
	if aH != 0 {
		goto b
	}
	bP = m.G0
	aI = 32
	q = bP - aI
	m.G0 = q
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8))) = 4607182418800017408
	aJ = q + 24
	cC = Fn29585(m, k, f, e, aJ)
	a = m.M
	*D(p.Add(a, v(u(q))+16)) = cC
	*J(p.Add(a, v(u(q))+8)) = 0
	bQ = Fn29574(m, q+16, q+8, aJ)
	a = m.M
	cD = *D(p.Add(a, v(u(q))+16))
	m.G0 = q + aI
	if base.F64_gt(cD, d(0)) != 0 {
		goto q
	}
	aK = -1
r:
	if bQ != 0 {
		goto s
	}
	T = aK
t:
	bR = m.G0
	aL = 32
	r = bR - aL
	m.G0 = r
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8))) = 4607182418800017408
	aM = r + 24
	cE = Fn29585(m, k, f, g, aM)
	a = m.M
	*D(p.Add(a, v(u(r))+16)) = cE
	*J(p.Add(a, v(u(r))+8)) = 0
	bS = Fn29574(m, r+16, r+8, aM)
	a = m.M
	cF = *D(p.Add(a, v(u(r))+16))
	m.G0 = r + aL
	if base.F64_gt(cF, d(0)) != 0 {
		goto u
	}
	aN = -1
v:
	if bS != 0 {
		goto w
	}
	U = aN
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = U
	*I(p.Add(a, v(u(c))+80)) = T
	if U*T == 1 {
		goto b
	}
	bT = m.G0
	aO = 32
	s = bT - aO
	m.G0 = s
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8))) = 4607182418800017408
	aP = s + 24
	cG = Fn29585(m, e, g, k, aP)
	a = m.M
	*D(p.Add(a, v(u(s))+16)) = cG
	*J(p.Add(a, v(u(s))+8)) = 0
	bU = Fn29574(m, s+16, s+8, aP)
	a = m.M
	cH = *D(p.Add(a, v(u(s))+16))
	m.G0 = s + aO
	if base.F64_gt(cH, d(0)) != 0 {
		goto y
	}
	aQ = -1
z:
	if bU != 0 {
		goto A
	}
	V = aQ
B:
	bV = m.G0
	aR = 32
	t = bV - aR
	m.G0 = t
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8))) = 4607182418800017408
	aS = t + 24
	cI = Fn29585(m, e, g, f, aS)
	a = m.M
	*D(p.Add(a, v(u(t))+16)) = cI
	*J(p.Add(a, v(u(t))+8)) = 0
	bW = Fn29574(m, t+16, t+8, aS)
	a = m.M
	cJ = *D(p.Add(a, v(u(t))+16))
	m.G0 = t + aR
	if base.F64_gt(cJ, d(0)) != 0 {
		goto C
	}
	aT = -1
D:
	if bW != 0 {
		goto E
	}
	W = aT
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = W
	*I(p.Add(a, v(u(c))+88)) = V
	if W*V == 1 {
		goto b
	}
	cK = *D(p.Add(a, v(u(g))+8))
	ao = *D(p.Add(a, v(u(e))+8))
	Z = base.F64_sub(cK, ao)
	*D(p.Add(a, v(u(c))+72)) = Z
	cL = *D(p.Add(a, v(u(f))+8))
	ap = *D(p.Add(a, v(u(k))+8))
	aa = base.F64_sub(cL, ap)
	*D(p.Add(a, v(u(c))+64)) = aa
	cM = *D(p.Add(a, v(u(g))+16))
	aq = *D(p.Add(a, v(u(e))+16))
	ab = base.F64_sub(cM, aq)
	*D(p.Add(a, v(u(c))+56)) = ab
	cN = *D(p.Add(a, v(u(f))+16))
	ar = *D(p.Add(a, v(u(k))+16))
	ac = base.F64_sub(cN, ar)
	*D(p.Add(a, v(u(c))+48)) = ac
	if U|T|V|W == 0 {
		bi = Z
		bj = aa
		bk = ab
		bl = ac
		goto G
	}
	bg = base.F64_mul(Z, ac)
	bh = base.F64_mul(aa, ab)
	*D(p.Add(a, v(u(c))+40)) = base.F64_sub(bg, bh)
	*D(p.Add(a, v(u(c))+32)) = base.F64_sub(bh, bg)
	aU = 24
	ae = c + aU
	af = 48
	bX = m.G0
	o = bX - af
	m.G0 = o
	cO = *D(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 8))) = base.F64_abs(cO)
	cP = *D(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*D(p.Add(a, v(u(o))+32)) = base.F64_abs(cP)
	cQ = *D(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*D(p.Add(a, v(u(o))+24)) = base.F64_abs(cQ)
	cR = *D(p.Add(a, base.MemoryEA(m, v(u(c+af)), 0, 8)))
	*D(p.Add(a, v(u(o))+16)) = base.F64_abs(cR)
	*J(p.Add(a, v(u(o))+8)) = 4607182418800017408
	bY = Fn29586(m, o+40, o+32, o+aU, o+16, o+8)
	a = m.M
	cS = *D(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = cS
	m.G0 = o + af
	*J(p.Add(a, v(u(c))+16)) = 0
	as = *D(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	at = *D(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	if base.F64_eq(as, at) != 0 {
		X = 1
		goto c
	}
	aV = 0
	if 9218868437227405311 < base.I64_reinterpret_f64(as)&9223372036854775807 {
		X = aV
		goto c
	}
	if 9218868437227405312 <= base.I64_reinterpret_f64(at)&9223372036854775807 {
		X = aV
		goto c
	}
	cT = *D(p.Add(a, u(ae)))
	X = base.F64_le(base.F64_abs(base.F64_sub(as, at)), base.F64_mul(cT, d(2.220446049250313e-16)))
c:
	if X != 0 {
		goto H
	}
	au = *D(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	if base.F64_eq(au, av) != 0 {
		Y = 1
		goto d
	}
	aW = 0
	if 9218868437227405311 < base.I64_reinterpret_f64(au)&9223372036854775807 {
		Y = aW
		goto d
	}
	if 9218868437227405312 <= base.I64_reinterpret_f64(av)&9223372036854775807 {
		Y = aW
		goto d
	}
	cU = *D(p.Add(a, u(ae)))
	Y = base.F64_le(base.F64_abs(base.F64_sub(au, av)), base.F64_mul(cU, d(2.220446049250313e-16)))
d:
	if Y == 0 {
		goto I
	}
H:
	bw = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = bw
	*J(p.Add(a, v(u(c))+80)) = bw
	cV = *D(p.Add(a, v(u(c))+48))
	cW = *D(p.Add(a, v(u(c))+64))
	cX = *D(p.Add(a, v(u(c))+56))
	cY = *D(p.Add(a, v(u(c))+72))
	bi = cY
	bj = cW
	bk = cX
	bl = cV
G:
	*D(p.Add(a, v(u(c))+40)) = base.F64_abs(bi)
	*D(p.Add(a, v(u(c))+32)) = base.F64_abs(bk)
	*D(p.Add(a, v(u(c))+24)) = base.F64_abs(bj)
	*D(p.Add(a, v(u(c))+16)) = base.F64_abs(bl)
	w = c + 14
	aX = c + 40
	aY = c + 32
	aZ = c + 24
	a0 = c + 16
	if N == 0 {
		goto J
	}
	bZ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(bZ)
	cZ = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	c0 = *D(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 8)))
	b0 = base.F64_ge(cZ, c0)
	*B(p.Add(a, u(w))) = b(b0)
e:
	b7 = i(*B(p.Add(a, v(u(c))+15)))
	if b7 != 1 {
		goto g
	}
	b8 = i(*B(p.Add(a, v(u(c))+14)))
	if b8 != 1 {
		goto K
	}
	Fn30931(m, l0, l2, l3, e, g, k, f, N, O)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto L
	}
	goto a
q:
	aK = 1
	goto r
s:
	T = 0
	goto t
u:
	aN = 1
	goto v
w:
	U = 0
	goto x
y:
	aQ = 1
	goto z
A:
	V = 0
	goto B
C:
	aT = 1
	goto D
E:
	W = 0
	goto F
g:
	a1 = 0
	cb = m.G0
	F = cb - 16
	m.G0 = F
	c9 = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8))) = c9
	da = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, u(F))) = da
	cc = Fn29370(m, F+8, F)
	a = m.M
	if cc == a1 {
		a2 = a1
		goto M
	}
	cd = Fn29440(m, e, k)
	a = m.M
	a2 = cd
M:
	m.G0 = F + 16
	if a2 != 0 {
		goto N
	}
	a3 = 0
	ce = m.G0
	G = ce - 16
	m.G0 = G
	db = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8))) = db
	dc = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(G))) = dc
	cf = Fn29370(m, G+8, G)
	a = m.M
	if cf == a3 {
		a4 = a3
		goto O
	}
	cg = Fn29440(m, e, f)
	a = m.M
	a4 = cg
O:
	m.G0 = G + 16
	if a4 == 0 {
		goto P
	}
N:
	a5 = c + 80
	ch = m.G0
	P = ch - 224
	m.G0 = P
	a6 = P + 56
	Fn30943(m, a6, a5, l1, e)
	a = m.M
	Fn29590(m, P+12, a5, l1, e)
	a = m.M
	ci = Fn30939(m, l0, a6)
	a = m.M
	base.MemoryCopy(m, ci+168, P+12, i(44))
	m.G0 = P + 224
	goto a
I:
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = base.F64_sub(base.F64_mul(aa, base.F64_sub(aq, ar)), base.F64_mul(ac, base.F64_sub(ao, ap)))
	c3 = *D(p.Add(a, v(u(c))+40))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = c3
	C = l1 + 32
	bq = d(0)
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	if base.F64_lt(ax, bq) == 0 {
		ay = ax
		goto Q
	}
	br = base.F64_neg(ax)
	*D(p.Add(a, v(u(C))+8)) = br
	c4 = *D(p.Add(a, u(C)))
	*D(p.Add(a, u(C))) = base.F64_neg(c4)
	ay = br
Q:
	if base.F64_eq(ay, d(0)) != 0 {
		bs = bq
		goto R
	}
	c5 = *D(p.Add(a, u(C)))
	bs = base.F64_div(base.F64_mul(c5, d(1e+06)), ay)
R:
	*D(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 8))) = bs
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = base.F64_sub(base.F64_mul(Z, base.F64_sub(ar, aq)), base.F64_mul(ab, base.F64_sub(ap, ao)))
	c6 = *D(p.Add(a, v(u(c))+32))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8))) = c6
	E = l1 + 56
	bt = d(0)
	az = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	if base.F64_lt(az, bt) == 0 {
		aA = az
		goto S
	}
	bu = base.F64_neg(az)
	*D(p.Add(a, v(u(E))+8)) = bu
	c7 = *D(p.Add(a, u(E)))
	*D(p.Add(a, u(E))) = base.F64_neg(c7)
	aA = bu
S:
	if base.F64_eq(aA, d(0)) != 0 {
		bv = bt
		goto T
	}
	c8 = *D(p.Add(a, u(E)))
	bv = base.F64_div(base.F64_mul(c8, d(1e+06)), aA)
T:
	*D(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 8))) = bv
	goto g
J:
	if O != 0 {
		b1 = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(b1)
		c1 = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
		c2 = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8)))
		b2 = base.F64_ge(c1, c2)
		*B(p.Add(a, u(w))) = b(b2)
		goto e
	}
	bm = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	bn = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
	if base.F64_lt(bm, bn) != 0 {
		goto U
	}
	ad = bn
V:
	bo = *D(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 8)))
	bp = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8)))
	if base.F64_lt(bo, bp) != 0 {
		goto W
	}
	aw = bp
X:
	if base.F64_ne(ad, aw) == 0 {
		b3 = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(b3)
		b4 = base.F64_gt(ad, d(0))
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(b4)
		goto e
	}
	b5 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(b5)
	b6 = base.F64_gt(ad, aw)
	*B(p.Add(a, u(w))) = b(b6)
	goto e
U:
	ad = bm
	goto V
W:
	aw = bo
	goto X
K:
	Fn30932(m, l0, l2, l3, e, g, k, f, N, O)
	a = m.M
	ca = m.ExcPending
	if ca == 0 {
		goto a
	}
L:
	return
P:
	a7 = 0
	cj = m.G0
	K = cj - 16
	m.G0 = K
	dd = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8))) = dd
	de = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, u(K))) = de
	ck = Fn29370(m, K+8, K)
	a = m.M
	if ck == a7 {
		a8 = a7
		goto Y
	}
	cl = Fn29440(m, g, k)
	a = m.M
	a8 = cl
Y:
	m.G0 = K + 16
	if a8 != 0 {
		goto Z
	}
	a9 = 0
	cm = m.G0
	L = cm - 16
	m.G0 = L
	df = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8))) = df
	dg = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(L))) = dg
	cn = Fn29370(m, L+8, L)
	a = m.M
	if cn == a9 {
		ba = a9
		goto aa
	}
	co = Fn29440(m, g, f)
	a = m.M
	ba = co
aa:
	m.G0 = L + 16
	if ba == 0 {
		goto ab
	}
Z:
	bb = c + 80
	cp = m.G0
	Q = cp - 224
	m.G0 = Q
	bc = Q + 56
	Fn30943(m, bc, bb, l1, g)
	a = m.M
	Fn29590(m, Q+12, bb, l1, g)
	a = m.M
	cq = Fn30939(m, l0, bc)
	a = m.M
	base.MemoryCopy(m, cq+168, Q+12, i(44))
	m.G0 = Q + 224
	goto a
ab:
	bd = c + 80
	cr = m.G0
	R = cr - 224
	m.G0 = R
	be = R + 56
	Fn30944(m, be, bd, l1, l2, l3)
	a = m.M
	Fn29592(m, R+12, bd, l1, l2, l3)
	a = m.M
	cs = Fn30939(m, l0, be)
	a = m.M
	base.MemoryCopy(m, cs+168, R+12, i(44))
	m.G0 = R + 224
	goto a
	goto a
}
func Fn31292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aB, bx, c, f, k, e, g, by, x, bz, bA, N, aC, bB, y, bC i
	var bD, O, aD, bE, z, bF, bG, aE, bH, A, aF, bI, bJ, l, bK, bL i
	var aG, bM, n, bN, bO, aH, bP, aI, q, aJ, bQ, aK, T, bR, aL, r i
	var aM, bS, aN, U, bT, aO, s, aP, bU, aQ, V, bV, aR, t, aS, bW i
	var aT, W, aU, ae, af, bX, o, bY, aV, X, aW, Y, w, aX, aY, aZ i
	var a0, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, C, E, a1 i
	var cb, F, cc, cd, a2, a3, ce, G, cf, cg, a4, a5, ch, P, a6, ci i
	var a7, cj, K, ck, cl, a8, a9, cm, L, cn, co, ba, bb, cp, Q, bc i
	var cq, bd, cr, R, be, cs, ct, S, cu, bf, cv i
	var cw, cx, cy, cz, cA, cB, ag, ah, ai, aj, ak, al, am, an, cC, cD d
	var cE, cF, cG, cH, cI, cJ, cK, ao, Z, cL, ap, aa, cM, aq, ab, cN d
	var ar, ac, bg, bh, cO, cP, cQ, cR, cS, as, at, cT, au, av, cU, cV d
	var cW, cX, cY, bi, bj, bk, bl, cZ, c0, c1, c2, bm, bn, ad, bo, bp d
	var aw, c3, bq, ax, br, c4, ay, c5, bs, c6, bt, az, bu, c7, aA, c8 d
	var bv, c9, da, db, dc, dd, de, df, dg d
	var bw j
	aB = 0
	bx = m.G0
	c = bx - 96
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 12, 4)))
	k = *I(p.Add(a, v(u(l6))+8))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	by = m.G0
	x = by - 16
	m.G0 = x
	cw = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = cw
	cx = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, u(x))) = cx
	bz = Fn29370(m, x+8, x)
	a = m.M
	if bz == aB {
		N = aB
		goto h
	}
	bA = Fn29440(m, e, g)
	a = m.M
	N = bA
h:
	m.G0 = x + 16
	aC = 0
	bB = m.G0
	y = bB - 16
	m.G0 = y
	cy = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = cy
	cz = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, u(y))) = cz
	bC = Fn29370(m, y+8, y)
	a = m.M
	if bC == aC {
		O = aC
		goto i
	}
	bD = Fn29440(m, k, f)
	a = m.M
	O = bD
i:
	m.G0 = y + 16
	if N == 0 {
		goto f
	}
	if O == 0 {
		goto f
	}
	aD = 0
	bE = m.G0
	z = bE - 16
	m.G0 = z
	cA = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8))) = cA
	cB = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(z))) = cB
	bF = Fn29370(m, z+8, z)
	a = m.M
	if bF == aD {
		aE = aD
		goto j
	}
	bG = Fn29440(m, e, f)
	a = m.M
	aE = bG
j:
	m.G0 = z + 16
	if aE == 0 {
		goto b
	}
	bH = m.G0
	A = bH - 224
	m.G0 = A
	Fn30938(m, A+56, l2, 1)
	a = m.M
	base.MemoryFill(m, A+16, i(0), i(40))
	aF = Fn30939(m, l0, A+56)
	a = m.M
	bI = 48
	*H(p.Add(a, base.MemoryEA(m, v(u(aF)), 168, 2))) = h(bI)
	base.MemoryCopy(m, aF+170, A+14, i(42))
	m.G0 = A + 224
a:
	m.G0 = c + 96
	return
b:
	ct = m.G0
	S = ct - 224
	m.G0 = S
	cu = Fn30940(m, S+56)
	a = m.M
	base.MemoryFill(m, S+16, i(0), i(40))
	bf = Fn30939(m, l0, cu)
	a = m.M
	cv = 100
	*H(p.Add(a, base.MemoryEA(m, v(u(bf)), 168, 2))) = h(cv)
	base.MemoryCopy(m, bf+170, S+14, i(42))
	m.G0 = S + 224
	goto a
f:
	bJ = m.G0
	l = bJ - 32
	m.G0 = l
	ag = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = ag
	ah = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, v(u(l))+16)) = ah
	ai = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, v(u(l))+8)) = ai
	aj = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(l))) = aj
	if base.F64_gt(ag, ah) == 0 {
		goto k
	}
	*D(p.Add(a, v(u(l))+16)) = ag
	*D(p.Add(a, v(u(l))+24)) = ah
k:
	if base.F64_gt(ai, aj) == 0 {
		goto l
	}
	*D(p.Add(a, u(l))) = ai
	*D(p.Add(a, v(u(l))+8)) = aj
l:
	bK = Fn29584(m, l+16, l+8)
	a = m.M
	if bK != 0 {
		aG = 1
		goto m
	}
	bL = Fn29584(m, l, l+24)
	a = m.M
	aG = bL
m:
	m.G0 = l + 32
	if aG != 0 {
		goto b
	}
	bM = m.G0
	n = bM - 32
	m.G0 = n
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = ak
	al = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, v(u(n))+16)) = al
	am = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	*D(p.Add(a, v(u(n))+8)) = am
	an = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, u(n))) = an
	if base.F64_gt(ak, al) == 0 {
		goto n
	}
	*D(p.Add(a, v(u(n))+16)) = ak
	*D(p.Add(a, v(u(n))+24)) = al
n:
	if base.F64_gt(am, an) == 0 {
		goto o
	}
	*D(p.Add(a, u(n))) = am
	*D(p.Add(a, v(u(n))+8)) = an
o:
	bN = Fn29584(m, n+16, n+8)
	a = m.M
	if bN != 0 {
		aH = 1
		goto p
	}
	bO = Fn29584(m, n, n+24)
	a = m.M
	aH = bO
p:
	m.G0 = n + 32
	if aH != 0 {
		goto b
	}
	bP = m.G0
	aI = 32
	q = bP - aI
	m.G0 = q
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8))) = 4607182418800017408
	aJ = q + 24
	cC = Fn29585(m, k, f, e, aJ)
	a = m.M
	*D(p.Add(a, v(u(q))+16)) = cC
	*J(p.Add(a, v(u(q))+8)) = 0
	bQ = Fn29574(m, q+16, q+8, aJ)
	a = m.M
	cD = *D(p.Add(a, v(u(q))+16))
	m.G0 = q + aI
	if base.F64_gt(cD, d(0)) != 0 {
		goto q
	}
	aK = -1
r:
	if bQ != 0 {
		goto s
	}
	T = aK
t:
	bR = m.G0
	aL = 32
	r = bR - aL
	m.G0 = r
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8))) = 4607182418800017408
	aM = r + 24
	cE = Fn29585(m, k, f, g, aM)
	a = m.M
	*D(p.Add(a, v(u(r))+16)) = cE
	*J(p.Add(a, v(u(r))+8)) = 0
	bS = Fn29574(m, r+16, r+8, aM)
	a = m.M
	cF = *D(p.Add(a, v(u(r))+16))
	m.G0 = r + aL
	if base.F64_gt(cF, d(0)) != 0 {
		goto u
	}
	aN = -1
v:
	if bS != 0 {
		goto w
	}
	U = aN
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = U
	*I(p.Add(a, v(u(c))+80)) = T
	if U*T == 1 {
		goto b
	}
	bT = m.G0
	aO = 32
	s = bT - aO
	m.G0 = s
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8))) = 4607182418800017408
	aP = s + 24
	cG = Fn29585(m, e, g, k, aP)
	a = m.M
	*D(p.Add(a, v(u(s))+16)) = cG
	*J(p.Add(a, v(u(s))+8)) = 0
	bU = Fn29574(m, s+16, s+8, aP)
	a = m.M
	cH = *D(p.Add(a, v(u(s))+16))
	m.G0 = s + aO
	if base.F64_gt(cH, d(0)) != 0 {
		goto y
	}
	aQ = -1
z:
	if bU != 0 {
		goto A
	}
	V = aQ
B:
	bV = m.G0
	aR = 32
	t = bV - aR
	m.G0 = t
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8))) = 4607182418800017408
	aS = t + 24
	cI = Fn29585(m, e, g, f, aS)
	a = m.M
	*D(p.Add(a, v(u(t))+16)) = cI
	*J(p.Add(a, v(u(t))+8)) = 0
	bW = Fn29574(m, t+16, t+8, aS)
	a = m.M
	cJ = *D(p.Add(a, v(u(t))+16))
	m.G0 = t + aR
	if base.F64_gt(cJ, d(0)) != 0 {
		goto C
	}
	aT = -1
D:
	if bW != 0 {
		goto E
	}
	W = aT
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = W
	*I(p.Add(a, v(u(c))+88)) = V
	if W*V == 1 {
		goto b
	}
	cK = *D(p.Add(a, v(u(g))+8))
	ao = *D(p.Add(a, v(u(e))+8))
	Z = base.F64_sub(cK, ao)
	*D(p.Add(a, v(u(c))+72)) = Z
	cL = *D(p.Add(a, v(u(f))+8))
	ap = *D(p.Add(a, v(u(k))+8))
	aa = base.F64_sub(cL, ap)
	*D(p.Add(a, v(u(c))+64)) = aa
	cM = *D(p.Add(a, v(u(g))+16))
	aq = *D(p.Add(a, v(u(e))+16))
	ab = base.F64_sub(cM, aq)
	*D(p.Add(a, v(u(c))+56)) = ab
	cN = *D(p.Add(a, v(u(f))+16))
	ar = *D(p.Add(a, v(u(k))+16))
	ac = base.F64_sub(cN, ar)
	*D(p.Add(a, v(u(c))+48)) = ac
	if U|T|V|W == 0 {
		bi = Z
		bj = aa
		bk = ab
		bl = ac
		goto G
	}
	bg = base.F64_mul(Z, ac)
	bh = base.F64_mul(aa, ab)
	*D(p.Add(a, v(u(c))+40)) = base.F64_sub(bg, bh)
	*D(p.Add(a, v(u(c))+32)) = base.F64_sub(bh, bg)
	aU = 24
	ae = c + aU
	af = 48
	bX = m.G0
	o = bX - af
	m.G0 = o
	cO = *D(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 8))) = base.F64_abs(cO)
	cP = *D(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*D(p.Add(a, v(u(o))+32)) = base.F64_abs(cP)
	cQ = *D(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*D(p.Add(a, v(u(o))+24)) = base.F64_abs(cQ)
	cR = *D(p.Add(a, base.MemoryEA(m, v(u(c+af)), 0, 8)))
	*D(p.Add(a, v(u(o))+16)) = base.F64_abs(cR)
	*J(p.Add(a, v(u(o))+8)) = 4607182418800017408
	bY = Fn29586(m, o+40, o+32, o+aU, o+16, o+8)
	a = m.M
	cS = *D(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = cS
	m.G0 = o + af
	*J(p.Add(a, v(u(c))+16)) = 0
	as = *D(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	at = *D(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	if base.F64_eq(as, at) != 0 {
		X = 1
		goto c
	}
	aV = 0
	if 9218868437227405311 < base.I64_reinterpret_f64(as)&9223372036854775807 {
		X = aV
		goto c
	}
	if 9218868437227405312 <= base.I64_reinterpret_f64(at)&9223372036854775807 {
		X = aV
		goto c
	}
	cT = *D(p.Add(a, u(ae)))
	X = base.F64_le(base.F64_abs(base.F64_sub(as, at)), base.F64_mul(cT, d(2.220446049250313e-16)))
c:
	if X != 0 {
		goto H
	}
	au = *D(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	if base.F64_eq(au, av) != 0 {
		Y = 1
		goto d
	}
	aW = 0
	if 9218868437227405311 < base.I64_reinterpret_f64(au)&9223372036854775807 {
		Y = aW
		goto d
	}
	if 9218868437227405312 <= base.I64_reinterpret_f64(av)&9223372036854775807 {
		Y = aW
		goto d
	}
	cU = *D(p.Add(a, u(ae)))
	Y = base.F64_le(base.F64_abs(base.F64_sub(au, av)), base.F64_mul(cU, d(2.220446049250313e-16)))
d:
	if Y == 0 {
		goto I
	}
H:
	bw = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = bw
	*J(p.Add(a, v(u(c))+80)) = bw
	cV = *D(p.Add(a, v(u(c))+48))
	cW = *D(p.Add(a, v(u(c))+64))
	cX = *D(p.Add(a, v(u(c))+56))
	cY = *D(p.Add(a, v(u(c))+72))
	bi = cY
	bj = cW
	bk = cX
	bl = cV
G:
	*D(p.Add(a, v(u(c))+40)) = base.F64_abs(bi)
	*D(p.Add(a, v(u(c))+32)) = base.F64_abs(bk)
	*D(p.Add(a, v(u(c))+24)) = base.F64_abs(bj)
	*D(p.Add(a, v(u(c))+16)) = base.F64_abs(bl)
	w = c + 14
	aX = c + 40
	aY = c + 32
	aZ = c + 24
	a0 = c + 16
	if N == 0 {
		goto J
	}
	bZ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(bZ)
	cZ = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	c0 = *D(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 8)))
	b0 = base.F64_ge(cZ, c0)
	*B(p.Add(a, u(w))) = b(b0)
e:
	b7 = i(*B(p.Add(a, v(u(c))+15)))
	if b7 != 1 {
		goto g
	}
	b8 = i(*B(p.Add(a, v(u(c))+14)))
	if b8 != 1 {
		goto K
	}
	Fn30931(m, l0, l2, l3, e, g, k, f, N, O)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto L
	}
	goto a
q:
	aK = 1
	goto r
s:
	T = 0
	goto t
u:
	aN = 1
	goto v
w:
	U = 0
	goto x
y:
	aQ = 1
	goto z
A:
	V = 0
	goto B
C:
	aT = 1
	goto D
E:
	W = 0
	goto F
g:
	a1 = 0
	cb = m.G0
	F = cb - 16
	m.G0 = F
	c9 = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8))) = c9
	da = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, u(F))) = da
	cc = Fn29370(m, F+8, F)
	a = m.M
	if cc == a1 {
		a2 = a1
		goto M
	}
	cd = Fn29440(m, e, k)
	a = m.M
	a2 = cd
M:
	m.G0 = F + 16
	if a2 != 0 {
		goto N
	}
	a3 = 0
	ce = m.G0
	G = ce - 16
	m.G0 = G
	db = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8))) = db
	dc = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(G))) = dc
	cf = Fn29370(m, G+8, G)
	a = m.M
	if cf == a3 {
		a4 = a3
		goto O
	}
	cg = Fn29440(m, e, f)
	a = m.M
	a4 = cg
O:
	m.G0 = G + 16
	if a4 == 0 {
		goto P
	}
N:
	a5 = c + 80
	ch = m.G0
	P = ch - 224
	m.G0 = P
	a6 = P + 56
	Fn30943(m, a6, a5, l1, e)
	a = m.M
	Fn29590(m, P+12, a5, l1, e)
	a = m.M
	ci = Fn30939(m, l0, a6)
	a = m.M
	base.MemoryCopy(m, ci+168, P+12, i(44))
	m.G0 = P + 224
	goto a
I:
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = base.F64_sub(base.F64_mul(aa, base.F64_sub(aq, ar)), base.F64_mul(ac, base.F64_sub(ao, ap)))
	c3 = *D(p.Add(a, v(u(c))+40))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = c3
	C = l1 + 32
	bq = d(0)
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	if base.F64_lt(ax, bq) == 0 {
		ay = ax
		goto Q
	}
	br = base.F64_neg(ax)
	*D(p.Add(a, v(u(C))+8)) = br
	c4 = *D(p.Add(a, u(C)))
	*D(p.Add(a, u(C))) = base.F64_neg(c4)
	ay = br
Q:
	if base.F64_eq(ay, d(0)) != 0 {
		bs = bq
		goto R
	}
	c5 = *D(p.Add(a, u(C)))
	bs = base.F64_div(base.F64_mul(c5, d(1e+06)), ay)
R:
	*D(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 8))) = bs
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = base.F64_sub(base.F64_mul(Z, base.F64_sub(ar, aq)), base.F64_mul(ab, base.F64_sub(ap, ao)))
	c6 = *D(p.Add(a, v(u(c))+32))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8))) = c6
	E = l1 + 56
	bt = d(0)
	az = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	if base.F64_lt(az, bt) == 0 {
		aA = az
		goto S
	}
	bu = base.F64_neg(az)
	*D(p.Add(a, v(u(E))+8)) = bu
	c7 = *D(p.Add(a, u(E)))
	*D(p.Add(a, u(E))) = base.F64_neg(c7)
	aA = bu
S:
	if base.F64_eq(aA, d(0)) != 0 {
		bv = bt
		goto T
	}
	c8 = *D(p.Add(a, u(E)))
	bv = base.F64_div(base.F64_mul(c8, d(1e+06)), aA)
T:
	*D(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 8))) = bv
	goto g
J:
	if O != 0 {
		b1 = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(b1)
		c1 = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
		c2 = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8)))
		b2 = base.F64_ge(c1, c2)
		*B(p.Add(a, u(w))) = b(b2)
		goto e
	}
	bm = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	bn = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
	if base.F64_lt(bm, bn) != 0 {
		goto U
	}
	ad = bn
V:
	bo = *D(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 8)))
	bp = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8)))
	if base.F64_lt(bo, bp) != 0 {
		goto W
	}
	aw = bp
X:
	if base.F64_ne(ad, aw) == 0 {
		b3 = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(b3)
		b4 = base.F64_gt(ad, d(0))
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(b4)
		goto e
	}
	b5 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(b5)
	b6 = base.F64_gt(ad, aw)
	*B(p.Add(a, u(w))) = b(b6)
	goto e
U:
	ad = bm
	goto V
W:
	aw = bo
	goto X
K:
	Fn30932(m, l0, l2, l3, e, g, k, f, N, O)
	a = m.M
	ca = m.ExcPending
	if ca == 0 {
		goto a
	}
L:
	return
P:
	a7 = 0
	cj = m.G0
	K = cj - 16
	m.G0 = K
	dd = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8))) = dd
	de = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, u(K))) = de
	ck = Fn29370(m, K+8, K)
	a = m.M
	if ck == a7 {
		a8 = a7
		goto Y
	}
	cl = Fn29440(m, g, k)
	a = m.M
	a8 = cl
Y:
	m.G0 = K + 16
	if a8 != 0 {
		goto Z
	}
	a9 = 0
	cm = m.G0
	L = cm - 16
	m.G0 = L
	df = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8))) = df
	dg = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(L))) = dg
	cn = Fn29370(m, L+8, L)
	a = m.M
	if cn == a9 {
		ba = a9
		goto aa
	}
	co = Fn29440(m, g, f)
	a = m.M
	ba = co
aa:
	m.G0 = L + 16
	if ba == 0 {
		goto ab
	}
Z:
	bb = c + 80
	cp = m.G0
	Q = cp - 224
	m.G0 = Q
	bc = Q + 56
	Fn30943(m, bc, bb, l1, g)
	a = m.M
	Fn29590(m, Q+12, bb, l1, g)
	a = m.M
	cq = Fn30939(m, l0, bc)
	a = m.M
	base.MemoryCopy(m, cq+168, Q+12, i(44))
	m.G0 = Q + 224
	goto a
ab:
	bd = c + 80
	cr = m.G0
	R = cr - 224
	m.G0 = R
	be = R + 56
	Fn30944(m, be, bd, l1, l2, l3)
	a = m.M
	Fn29592(m, R+12, bd, l1, l2, l3)
	a = m.M
	cs = Fn30939(m, l0, be)
	a = m.M
	base.MemoryCopy(m, cs+168, R+12, i(44))
	m.G0 = R + 224
	goto a
	goto a
}
func Fn31301(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, ag, b, A, C, E, F, ah, ai, G, H, K, aj, ak, L, N i
	var al, am, O, an, e, k, ao, ap, aq, ar, P, s, as, c, Q, at i
	var au, l, t, av, aw, ax, ay, R, S, T, f, az, aA, aB, aC, aD i
	var g, w, aE, aF, aG, aH, aI, h, aJ, aK, aL, aM, aN, aO, U, aP i
	var aQ, V, aR, W, aS, aT, X, Y, aU, aV, aW, aX, aY, aZ, a0, Z i
	var n, a1, aa, o, a2, ab, q, a3, a4, a5, a6, a7, ac, r, a8, ad i
	var x, ae, y, a9, af i
	var ba, bb, bc, bd d
	var be, bf, bg, bh, bi, bj j
	_, _, _ = ax, aK, a4
	z = 0
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = z
	*J(p.Add(a, v(u(b))+68)) = 0
	A = b + 40
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = C + i(u(E)>>2)&1073741820
	ah = *I(p.Add(a, v(u(l0))+8))
	if ah != C {
		goto i
	}
	G = 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = G
	*I(p.Add(a, u(A))) = F
	H = b + 56
	K = *I(p.Add(a, v(u(l0))+4))
	aj = *I(p.Add(a, v(u(l0))+16))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	L = aj + ak
	N = K + i(u(L)>>2)&1073741820
	al = *I(p.Add(a, v(u(l0))+8))
	if al != K {
		goto k
	}
	O = 0
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = O
	*I(p.Add(a, u(H))) = N
	an = *I(p.Add(a, v(u(b))+44))
	e = an
	k = z
b:
	ao = *I(p.Add(a, v(u(b))+60))
	if e != ao {
		goto m
	}
	ap = *I(p.Add(a, v(u(b))+68))
	aq = *I(p.Add(a, v(u(b))+72))
	ar = m.G0
	P = 16
	s = ar - P
	m.G0 = s
	Fn31356(m, ap, aq, s+15)
	a = m.M
	m.G0 = s + P
	*I(p.Add(a, v(u(b))+64)) = 0
	*J(p.Add(a, v(u(b))+56)) = 0
	as = *I(p.Add(a, v(u(b))+68))
	c = as
n:
	Q = *I(p.Add(a, v(u(b))+72))
	if c != Q {
		goto o
	}
	at = *I(p.Add(a, v(u(b))+60))
	au = *I(p.Add(a, v(u(b))+56))
	l = au
	t = 1
p:
	if l == at {
		goto q
	}
	*I(p.Add(a, u(b))) = t
	av = Fn31343(m, l1, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn31344(m, av, l)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	l = l + 40
	t = t + 1
	goto p
i:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = ai + E&15*248
	goto j
k:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = am + L&15*248
	goto l
c:
	x = ad + 248
	*I(p.Add(a, v(u(b))+44)) = x
	ae = k + 1
	y = *I(p.Add(a, v(u(b))+40))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if x-a9 != 3968 {
		e = x
		k = ae
		goto b
	}
	*I(p.Add(a, v(u(b))+40)) = y + 4
	af = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	*I(p.Add(a, v(u(b))+44)) = af
	e = af
	k = ae
	goto b
r:
	a8 = *I(p.Add(a, v(u(b))+44))
	ad = a8
	goto c
d:
	a6 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a7 = m.G0
	ac = 16
	r = a7 - ac
	m.G0 = r
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = b + 68
	Fn31363(m, r+12)
	a = m.M
	m.G0 = r + ac
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return
m:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 1))))
	if a3 != 0 {
		ad = e
		goto c
	}
	bc = *D(p.Add(a, v(u(e))+8))
	bd = *D(p.Add(a, v(u(e))+16))
	*D(p.Add(a, v(u(b))+24)) = bd
	*D(p.Add(a, v(u(b))+16)) = bc
	*I(p.Add(a, u(b))) = k
	*I(p.Add(a, v(u(b))+8)) = 10841320
	a4 = Fn31353(m, b+68, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto d
	}
	goto r
e:
	c = S
	goto n
q:
	a1 = m.G0
	aa = 16
	o = a1 - aa
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = b + 56
	Fn31362(m, o+12)
	a = m.M
	m.G0 = o + aa
	a2 = m.G0
	ab = 16
	q = a2 - ab
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = b + 68
	Fn31363(m, q+12)
	a = m.M
	m.G0 = q + ab
	m.G0 = b + 80
	return
a:
	aZ = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a0 = m.G0
	Z = 16
	n = a0 - Z
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 56
	Fn31362(m, n+12)
	a = m.M
	m.G0 = n + Z
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto d
o:
	R = c + 8
	S = c + 32
	T = Q
	f = S
s:
	if f == T {
		goto e
	}
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	az = Fn31345(m, base.F64_sub(ba, bb))
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto e
	}
	aB = Fn31346(m, R, f+8)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto f
	}
	aD = *I(p.Add(a, v(u(b))+56))
	g = aD
	w = 0
t:
	aE = *I(p.Add(a, v(u(b))+60))
	if g == aE {
		goto u
	}
	aF = Fn31346(m, g+16, R)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		W = w
		goto g
	}
	g = g + 40
	w = w + 1
	goto t
f:
	aY = *I(p.Add(a, v(u(b))+72))
	T = aY
	f = f + 32
	goto s
g:
	aS = *I(p.Add(a, v(u(b))+56))
	aT = *I(p.Add(a, u(c)))
	*I(p.Add(a, v(u(b))+40)) = aT
	X = 40
	Y = W * X
	Fn31350(m, b, aS+Y, b+X)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, v(u(b))+56))
	aW = *I(p.Add(a, u(f)))
	*I(p.Add(a, v(u(b))+40)) = aW
	Fn31350(m, b, aV+Y, b+40)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto f
u:
	aH = *I(p.Add(a, v(u(b))+56))
	*I(p.Add(a, v(u(b))+52)) = 0
	*I(p.Add(a, v(u(b))+40)) = b + 44
	*J(p.Add(a, v(u(b))+44)) = 0
	aI = base.I32_div_s(g-aH, i(40))
	h = Fn31347(m, b, b+40)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto h
	}
	be = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = be
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = bf
	*I(p.Add(a, v(u(b))+16)) = 10841320
	aK = Fn31348(m, b+56, h)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto v
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn31411(m, h, aQ)
	a = m.M
	V = b + 40
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	Fn31411(m, V, aR)
	a = m.M
	W = aI
	goto g
h:
	aO = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	U = b + 40
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	Fn31411(m, U, aP)
	a = m.M
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto a
v:
	aM = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn31411(m, h, aN)
	a = m.M
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto h
}
func Fn32449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aB, bx, c, f, k, e, g, by, x, bz, bA, N, aC, bB, y, bC i
	var bD, O, aD, bE, z, bF, bG, aE, bH, A, aF, bI, bJ, l, bK, bL i
	var aG, bM, n, bN, bO, aH, bP, aI, q, aJ, bQ, aK, T, bR, aL, r i
	var aM, bS, aN, U, bT, aO, s, aP, bU, aQ, V, bV, aR, t, aS, bW i
	var aT, W, aU, ae, af, bX, o, bY, aV, X, aW, Y, w, aX, aY, aZ i
	var a0, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, C, E, a1 i
	var cb, F, cc, cd, a2, a3, ce, G, cf, cg, a4, a5, ch, P, a6, ci i
	var a7, cj, K, ck, cl, a8, a9, cm, L, cn, co, ba, bb, cp, Q, bc i
	var cq, bd, cr, R, be, cs, ct, S, cu, bf, cv i
	var cw, cx, cy, cz, cA, cB, ag, ah, ai, aj, ak, al, am, an, cC, cD d
	var cE, cF, cG, cH, cI, cJ, cK, ao, Z, cL, ap, aa, cM, aq, ab, cN d
	var ar, ac, bg, bh, cO, cP, cQ, cR, cS, as, at, cT, au, av, cU, cV d
	var cW, cX, cY, bi, bj, bk, bl, cZ, c0, c1, c2, bm, bn, ad, bo, bp d
	var aw, c3, bq, ax, br, c4, ay, c5, bs, c6, bt, az, bu, c7, aA, c8 d
	var bv, c9, da, db, dc, dd, de, df, dg d
	var bw j
	aB = 0
	bx = m.G0
	c = bx - 96
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 12, 4)))
	k = *I(p.Add(a, v(u(l6))+8))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	by = m.G0
	x = by - 16
	m.G0 = x
	cw = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = cw
	cx = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, u(x))) = cx
	bz = Fn29370(m, x+8, x)
	a = m.M
	if bz == aB {
		N = aB
		goto h
	}
	bA = Fn29440(m, e, g)
	a = m.M
	N = bA
h:
	m.G0 = x + 16
	aC = 0
	bB = m.G0
	y = bB - 16
	m.G0 = y
	cy = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = cy
	cz = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, u(y))) = cz
	bC = Fn29370(m, y+8, y)
	a = m.M
	if bC == aC {
		O = aC
		goto i
	}
	bD = Fn29440(m, k, f)
	a = m.M
	O = bD
i:
	m.G0 = y + 16
	if N == 0 {
		goto f
	}
	if O == 0 {
		goto f
	}
	aD = 0
	bE = m.G0
	z = bE - 16
	m.G0 = z
	cA = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8))) = cA
	cB = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(z))) = cB
	bF = Fn29370(m, z+8, z)
	a = m.M
	if bF == aD {
		aE = aD
		goto j
	}
	bG = Fn29440(m, e, f)
	a = m.M
	aE = bG
j:
	m.G0 = z + 16
	if aE == 0 {
		goto b
	}
	bH = m.G0
	A = bH - 224
	m.G0 = A
	Fn30938(m, A+56, l2, 1)
	a = m.M
	base.MemoryFill(m, A+16, i(0), i(40))
	aF = Fn30939(m, l0, A+56)
	a = m.M
	bI = 48
	*H(p.Add(a, base.MemoryEA(m, v(u(aF)), 168, 2))) = h(bI)
	base.MemoryCopy(m, aF+170, A+14, i(42))
	m.G0 = A + 224
a:
	m.G0 = c + 96
	return
b:
	ct = m.G0
	S = ct - 224
	m.G0 = S
	cu = Fn30940(m, S+56)
	a = m.M
	base.MemoryFill(m, S+16, i(0), i(40))
	bf = Fn30939(m, l0, cu)
	a = m.M
	cv = 100
	*H(p.Add(a, base.MemoryEA(m, v(u(bf)), 168, 2))) = h(cv)
	base.MemoryCopy(m, bf+170, S+14, i(42))
	m.G0 = S + 224
	goto a
f:
	bJ = m.G0
	l = bJ - 32
	m.G0 = l
	ag = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = ag
	ah = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, v(u(l))+16)) = ah
	ai = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, v(u(l))+8)) = ai
	aj = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(l))) = aj
	if base.F64_gt(ag, ah) == 0 {
		goto k
	}
	*D(p.Add(a, v(u(l))+16)) = ag
	*D(p.Add(a, v(u(l))+24)) = ah
k:
	if base.F64_gt(ai, aj) == 0 {
		goto l
	}
	*D(p.Add(a, u(l))) = ai
	*D(p.Add(a, v(u(l))+8)) = aj
l:
	bK = Fn29584(m, l+16, l+8)
	a = m.M
	if bK != 0 {
		aG = 1
		goto m
	}
	bL = Fn29584(m, l, l+24)
	a = m.M
	aG = bL
m:
	m.G0 = l + 32
	if aG != 0 {
		goto b
	}
	bM = m.G0
	n = bM - 32
	m.G0 = n
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = ak
	al = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, v(u(n))+16)) = al
	am = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	*D(p.Add(a, v(u(n))+8)) = am
	an = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, u(n))) = an
	if base.F64_gt(ak, al) == 0 {
		goto n
	}
	*D(p.Add(a, v(u(n))+16)) = ak
	*D(p.Add(a, v(u(n))+24)) = al
n:
	if base.F64_gt(am, an) == 0 {
		goto o
	}
	*D(p.Add(a, u(n))) = am
	*D(p.Add(a, v(u(n))+8)) = an
o:
	bN = Fn29584(m, n+16, n+8)
	a = m.M
	if bN != 0 {
		aH = 1
		goto p
	}
	bO = Fn29584(m, n, n+24)
	a = m.M
	aH = bO
p:
	m.G0 = n + 32
	if aH != 0 {
		goto b
	}
	bP = m.G0
	aI = 32
	q = bP - aI
	m.G0 = q
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8))) = 4607182418800017408
	aJ = q + 24
	cC = Fn29585(m, k, f, e, aJ)
	a = m.M
	*D(p.Add(a, v(u(q))+16)) = cC
	*J(p.Add(a, v(u(q))+8)) = 0
	bQ = Fn29574(m, q+16, q+8, aJ)
	a = m.M
	cD = *D(p.Add(a, v(u(q))+16))
	m.G0 = q + aI
	if base.F64_gt(cD, d(0)) != 0 {
		goto q
	}
	aK = -1
r:
	if bQ != 0 {
		goto s
	}
	T = aK
t:
	bR = m.G0
	aL = 32
	r = bR - aL
	m.G0 = r
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8))) = 4607182418800017408
	aM = r + 24
	cE = Fn29585(m, k, f, g, aM)
	a = m.M
	*D(p.Add(a, v(u(r))+16)) = cE
	*J(p.Add(a, v(u(r))+8)) = 0
	bS = Fn29574(m, r+16, r+8, aM)
	a = m.M
	cF = *D(p.Add(a, v(u(r))+16))
	m.G0 = r + aL
	if base.F64_gt(cF, d(0)) != 0 {
		goto u
	}
	aN = -1
v:
	if bS != 0 {
		goto w
	}
	U = aN
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = U
	*I(p.Add(a, v(u(c))+80)) = T
	if U*T == 1 {
		goto b
	}
	bT = m.G0
	aO = 32
	s = bT - aO
	m.G0 = s
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8))) = 4607182418800017408
	aP = s + 24
	cG = Fn29585(m, e, g, k, aP)
	a = m.M
	*D(p.Add(a, v(u(s))+16)) = cG
	*J(p.Add(a, v(u(s))+8)) = 0
	bU = Fn29574(m, s+16, s+8, aP)
	a = m.M
	cH = *D(p.Add(a, v(u(s))+16))
	m.G0 = s + aO
	if base.F64_gt(cH, d(0)) != 0 {
		goto y
	}
	aQ = -1
z:
	if bU != 0 {
		goto A
	}
	V = aQ
B:
	bV = m.G0
	aR = 32
	t = bV - aR
	m.G0 = t
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8))) = 4607182418800017408
	aS = t + 24
	cI = Fn29585(m, e, g, f, aS)
	a = m.M
	*D(p.Add(a, v(u(t))+16)) = cI
	*J(p.Add(a, v(u(t))+8)) = 0
	bW = Fn29574(m, t+16, t+8, aS)
	a = m.M
	cJ = *D(p.Add(a, v(u(t))+16))
	m.G0 = t + aR
	if base.F64_gt(cJ, d(0)) != 0 {
		goto C
	}
	aT = -1
D:
	if bW != 0 {
		goto E
	}
	W = aT
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = W
	*I(p.Add(a, v(u(c))+88)) = V
	if W*V == 1 {
		goto b
	}
	cK = *D(p.Add(a, v(u(g))+8))
	ao = *D(p.Add(a, v(u(e))+8))
	Z = base.F64_sub(cK, ao)
	*D(p.Add(a, v(u(c))+72)) = Z
	cL = *D(p.Add(a, v(u(f))+8))
	ap = *D(p.Add(a, v(u(k))+8))
	aa = base.F64_sub(cL, ap)
	*D(p.Add(a, v(u(c))+64)) = aa
	cM = *D(p.Add(a, v(u(g))+16))
	aq = *D(p.Add(a, v(u(e))+16))
	ab = base.F64_sub(cM, aq)
	*D(p.Add(a, v(u(c))+56)) = ab
	cN = *D(p.Add(a, v(u(f))+16))
	ar = *D(p.Add(a, v(u(k))+16))
	ac = base.F64_sub(cN, ar)
	*D(p.Add(a, v(u(c))+48)) = ac
	if U|T|V|W == 0 {
		bi = Z
		bj = aa
		bk = ab
		bl = ac
		goto G
	}
	bg = base.F64_mul(Z, ac)
	bh = base.F64_mul(aa, ab)
	*D(p.Add(a, v(u(c))+40)) = base.F64_sub(bg, bh)
	*D(p.Add(a, v(u(c))+32)) = base.F64_sub(bh, bg)
	aU = 24
	ae = c + aU
	af = 48
	bX = m.G0
	o = bX - af
	m.G0 = o
	cO = *D(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 8))) = base.F64_abs(cO)
	cP = *D(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*D(p.Add(a, v(u(o))+32)) = base.F64_abs(cP)
	cQ = *D(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*D(p.Add(a, v(u(o))+24)) = base.F64_abs(cQ)
	cR = *D(p.Add(a, base.MemoryEA(m, v(u(c+af)), 0, 8)))
	*D(p.Add(a, v(u(o))+16)) = base.F64_abs(cR)
	*J(p.Add(a, v(u(o))+8)) = 4607182418800017408
	bY = Fn29586(m, o+40, o+32, o+aU, o+16, o+8)
	a = m.M
	cS = *D(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = cS
	m.G0 = o + af
	*J(p.Add(a, v(u(c))+16)) = 0
	as = *D(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	at = *D(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	if base.F64_eq(as, at) != 0 {
		X = 1
		goto c
	}
	aV = 0
	if 9218868437227405311 < base.I64_reinterpret_f64(as)&9223372036854775807 {
		X = aV
		goto c
	}
	if 9218868437227405312 <= base.I64_reinterpret_f64(at)&9223372036854775807 {
		X = aV
		goto c
	}
	cT = *D(p.Add(a, u(ae)))
	X = base.F64_le(base.F64_abs(base.F64_sub(as, at)), base.F64_mul(cT, d(2.220446049250313e-16)))
c:
	if X != 0 {
		goto H
	}
	au = *D(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	if base.F64_eq(au, av) != 0 {
		Y = 1
		goto d
	}
	aW = 0
	if 9218868437227405311 < base.I64_reinterpret_f64(au)&9223372036854775807 {
		Y = aW
		goto d
	}
	if 9218868437227405312 <= base.I64_reinterpret_f64(av)&9223372036854775807 {
		Y = aW
		goto d
	}
	cU = *D(p.Add(a, u(ae)))
	Y = base.F64_le(base.F64_abs(base.F64_sub(au, av)), base.F64_mul(cU, d(2.220446049250313e-16)))
d:
	if Y == 0 {
		goto I
	}
H:
	bw = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = bw
	*J(p.Add(a, v(u(c))+80)) = bw
	cV = *D(p.Add(a, v(u(c))+48))
	cW = *D(p.Add(a, v(u(c))+64))
	cX = *D(p.Add(a, v(u(c))+56))
	cY = *D(p.Add(a, v(u(c))+72))
	bi = cY
	bj = cW
	bk = cX
	bl = cV
G:
	*D(p.Add(a, v(u(c))+40)) = base.F64_abs(bi)
	*D(p.Add(a, v(u(c))+32)) = base.F64_abs(bk)
	*D(p.Add(a, v(u(c))+24)) = base.F64_abs(bj)
	*D(p.Add(a, v(u(c))+16)) = base.F64_abs(bl)
	w = c + 14
	aX = c + 40
	aY = c + 32
	aZ = c + 24
	a0 = c + 16
	if N == 0 {
		goto J
	}
	bZ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(bZ)
	cZ = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	c0 = *D(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 8)))
	b0 = base.F64_ge(cZ, c0)
	*B(p.Add(a, u(w))) = b(b0)
e:
	b7 = i(*B(p.Add(a, v(u(c))+15)))
	if b7 != 1 {
		goto g
	}
	b8 = i(*B(p.Add(a, v(u(c))+14)))
	if b8 != 1 {
		goto K
	}
	Fn30931(m, l0, l2, l3, e, g, k, f, N, O)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto L
	}
	goto a
q:
	aK = 1
	goto r
s:
	T = 0
	goto t
u:
	aN = 1
	goto v
w:
	U = 0
	goto x
y:
	aQ = 1
	goto z
A:
	V = 0
	goto B
C:
	aT = 1
	goto D
E:
	W = 0
	goto F
g:
	a1 = 0
	cb = m.G0
	F = cb - 16
	m.G0 = F
	c9 = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8))) = c9
	da = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, u(F))) = da
	cc = Fn29370(m, F+8, F)
	a = m.M
	if cc == a1 {
		a2 = a1
		goto M
	}
	cd = Fn29440(m, e, k)
	a = m.M
	a2 = cd
M:
	m.G0 = F + 16
	if a2 != 0 {
		goto N
	}
	a3 = 0
	ce = m.G0
	G = ce - 16
	m.G0 = G
	db = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8))) = db
	dc = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(G))) = dc
	cf = Fn29370(m, G+8, G)
	a = m.M
	if cf == a3 {
		a4 = a3
		goto O
	}
	cg = Fn29440(m, e, f)
	a = m.M
	a4 = cg
O:
	m.G0 = G + 16
	if a4 == 0 {
		goto P
	}
N:
	a5 = c + 80
	ch = m.G0
	P = ch - 224
	m.G0 = P
	a6 = P + 56
	Fn30943(m, a6, a5, l1, e)
	a = m.M
	Fn29590(m, P+12, a5, l1, e)
	a = m.M
	ci = Fn30939(m, l0, a6)
	a = m.M
	base.MemoryCopy(m, ci+168, P+12, i(44))
	m.G0 = P + 224
	goto a
I:
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = base.F64_sub(base.F64_mul(aa, base.F64_sub(aq, ar)), base.F64_mul(ac, base.F64_sub(ao, ap)))
	c3 = *D(p.Add(a, v(u(c))+40))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = c3
	C = l1 + 32
	bq = d(0)
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	if base.F64_lt(ax, bq) == 0 {
		ay = ax
		goto Q
	}
	br = base.F64_neg(ax)
	*D(p.Add(a, v(u(C))+8)) = br
	c4 = *D(p.Add(a, u(C)))
	*D(p.Add(a, u(C))) = base.F64_neg(c4)
	ay = br
Q:
	if base.F64_eq(ay, d(0)) != 0 {
		bs = bq
		goto R
	}
	c5 = *D(p.Add(a, u(C)))
	bs = base.F64_div(base.F64_mul(c5, d(1e+06)), ay)
R:
	*D(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 8))) = bs
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = base.F64_sub(base.F64_mul(Z, base.F64_sub(ar, aq)), base.F64_mul(ab, base.F64_sub(ap, ao)))
	c6 = *D(p.Add(a, v(u(c))+32))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8))) = c6
	E = l1 + 56
	bt = d(0)
	az = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	if base.F64_lt(az, bt) == 0 {
		aA = az
		goto S
	}
	bu = base.F64_neg(az)
	*D(p.Add(a, v(u(E))+8)) = bu
	c7 = *D(p.Add(a, u(E)))
	*D(p.Add(a, u(E))) = base.F64_neg(c7)
	aA = bu
S:
	if base.F64_eq(aA, d(0)) != 0 {
		bv = bt
		goto T
	}
	c8 = *D(p.Add(a, u(E)))
	bv = base.F64_div(base.F64_mul(c8, d(1e+06)), aA)
T:
	*D(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 8))) = bv
	goto g
J:
	if O != 0 {
		b1 = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(b1)
		c1 = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
		c2 = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8)))
		b2 = base.F64_ge(c1, c2)
		*B(p.Add(a, u(w))) = b(b2)
		goto e
	}
	bm = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	bn = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
	if base.F64_lt(bm, bn) != 0 {
		goto U
	}
	ad = bn
V:
	bo = *D(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 8)))
	bp = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8)))
	if base.F64_lt(bo, bp) != 0 {
		goto W
	}
	aw = bp
X:
	if base.F64_ne(ad, aw) == 0 {
		b3 = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(b3)
		b4 = base.F64_gt(ad, d(0))
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(b4)
		goto e
	}
	b5 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(b5)
	b6 = base.F64_gt(ad, aw)
	*B(p.Add(a, u(w))) = b(b6)
	goto e
U:
	ad = bm
	goto V
W:
	aw = bo
	goto X
K:
	Fn30932(m, l0, l2, l3, e, g, k, f, N, O)
	a = m.M
	ca = m.ExcPending
	if ca == 0 {
		goto a
	}
L:
	return
P:
	a7 = 0
	cj = m.G0
	K = cj - 16
	m.G0 = K
	dd = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8))) = dd
	de = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, u(K))) = de
	ck = Fn29370(m, K+8, K)
	a = m.M
	if ck == a7 {
		a8 = a7
		goto Y
	}
	cl = Fn29440(m, g, k)
	a = m.M
	a8 = cl
Y:
	m.G0 = K + 16
	if a8 != 0 {
		goto Z
	}
	a9 = 0
	cm = m.G0
	L = cm - 16
	m.G0 = L
	df = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8))) = df
	dg = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(L))) = dg
	cn = Fn29370(m, L+8, L)
	a = m.M
	if cn == a9 {
		ba = a9
		goto aa
	}
	co = Fn29440(m, g, f)
	a = m.M
	ba = co
aa:
	m.G0 = L + 16
	if ba == 0 {
		goto ab
	}
Z:
	bb = c + 80
	cp = m.G0
	Q = cp - 224
	m.G0 = Q
	bc = Q + 56
	Fn30943(m, bc, bb, l1, g)
	a = m.M
	Fn29590(m, Q+12, bb, l1, g)
	a = m.M
	cq = Fn30939(m, l0, bc)
	a = m.M
	base.MemoryCopy(m, cq+168, Q+12, i(44))
	m.G0 = Q + 224
	goto a
ab:
	bd = c + 80
	cr = m.G0
	R = cr - 224
	m.G0 = R
	be = R + 56
	Fn30944(m, be, bd, l1, l2, l3)
	a = m.M
	Fn29592(m, R+12, bd, l1, l2, l3)
	a = m.M
	cs = Fn30939(m, l0, be)
	a = m.M
	base.MemoryCopy(m, cs+168, R+12, i(44))
	m.G0 = R + 224
	goto a
	goto a
}
func Fn33318(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, ag, b, A, C, E, F, ah, ai, G, H, K, aj, ak, L, N i
	var al, am, O, an, e, k, ao, ap, aq, ar, P, s, as, c, Q, at i
	var au, l, t, av, aw, ax, ay, R, S, T, f, az, aA, aB, aC, aD i
	var g, w, aE, aF, aG, aH, aI, h, aJ, aK, aL, aM, aN, aO, U, aP i
	var aQ, V, aR, W, aS, aT, X, Y, aU, aV, aW, aX, aY, aZ, a0, Z i
	var n, a1, aa, o, a2, ab, q, a3, a4, a5, a6, a7, ac, r, a8, ad i
	var x, ae, y, a9, af i
	var ba, bb, bc, bd d
	var be, bf, bg, bh, bi, bj j
	_, _, _ = ax, aK, a4
	z = 0
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = z
	*J(p.Add(a, v(u(b))+68)) = 0
	A = b + 40
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = C + i(u(E)>>2)&1073741820
	ah = *I(p.Add(a, v(u(l0))+8))
	if ah != C {
		goto i
	}
	G = 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = G
	*I(p.Add(a, u(A))) = F
	H = b + 56
	K = *I(p.Add(a, v(u(l0))+4))
	aj = *I(p.Add(a, v(u(l0))+16))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	L = aj + ak
	N = K + i(u(L)>>2)&1073741820
	al = *I(p.Add(a, v(u(l0))+8))
	if al != K {
		goto k
	}
	O = 0
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = O
	*I(p.Add(a, u(H))) = N
	an = *I(p.Add(a, v(u(b))+44))
	e = an
	k = z
b:
	ao = *I(p.Add(a, v(u(b))+60))
	if e != ao {
		goto m
	}
	ap = *I(p.Add(a, v(u(b))+68))
	aq = *I(p.Add(a, v(u(b))+72))
	ar = m.G0
	P = 16
	s = ar - P
	m.G0 = s
	Fn33345(m, ap, aq, s+15)
	a = m.M
	m.G0 = s + P
	*I(p.Add(a, v(u(b))+64)) = 0
	*J(p.Add(a, v(u(b))+56)) = 0
	as = *I(p.Add(a, v(u(b))+68))
	c = as
n:
	Q = *I(p.Add(a, v(u(b))+72))
	if c != Q {
		goto o
	}
	at = *I(p.Add(a, v(u(b))+60))
	au = *I(p.Add(a, v(u(b))+56))
	l = au
	t = 1
p:
	if l == at {
		goto q
	}
	*I(p.Add(a, u(b))) = t
	av = Fn31343(m, l1, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn31344(m, av, l)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	l = l + 40
	t = t + 1
	goto p
i:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = ai + E&15*248
	goto j
k:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = am + L&15*248
	goto l
c:
	x = ad + 248
	*I(p.Add(a, v(u(b))+44)) = x
	ae = k + 1
	y = *I(p.Add(a, v(u(b))+40))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if x-a9 != 3968 {
		e = x
		k = ae
		goto b
	}
	*I(p.Add(a, v(u(b))+40)) = y + 4
	af = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	*I(p.Add(a, v(u(b))+44)) = af
	e = af
	k = ae
	goto b
r:
	a8 = *I(p.Add(a, v(u(b))+44))
	ad = a8
	goto c
d:
	a6 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a7 = m.G0
	ac = 16
	r = a7 - ac
	m.G0 = r
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = b + 68
	Fn33348(m, r+12)
	a = m.M
	m.G0 = r + ac
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return
m:
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 1))))
	if a3 != 0 {
		ad = e
		goto c
	}
	bc = *D(p.Add(a, v(u(e))+8))
	bd = *D(p.Add(a, v(u(e))+16))
	*D(p.Add(a, v(u(b))+24)) = bd
	*D(p.Add(a, v(u(b))+16)) = bc
	*I(p.Add(a, u(b))) = k
	*I(p.Add(a, v(u(b))+8)) = 10841392
	a4 = Fn33344(m, b+68, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto d
	}
	goto r
e:
	c = S
	goto n
q:
	a1 = m.G0
	aa = 16
	o = a1 - aa
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = b + 56
	Fn33347(m, o+12)
	a = m.M
	m.G0 = o + aa
	a2 = m.G0
	ab = 16
	q = a2 - ab
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = b + 68
	Fn33348(m, q+12)
	a = m.M
	m.G0 = q + ab
	m.G0 = b + 80
	return
a:
	aZ = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a0 = m.G0
	Z = 16
	n = a0 - Z
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 56
	Fn33347(m, n+12)
	a = m.M
	m.G0 = n + Z
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto d
o:
	R = c + 8
	S = c + 32
	T = Q
	f = S
s:
	if f == T {
		goto e
	}
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	az = Fn31345(m, base.F64_sub(ba, bb))
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto e
	}
	aB = Fn33340(m, R, f+8)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto f
	}
	aD = *I(p.Add(a, v(u(b))+56))
	g = aD
	w = 0
t:
	aE = *I(p.Add(a, v(u(b))+60))
	if g == aE {
		goto u
	}
	aF = Fn33340(m, g+16, R)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		W = w
		goto g
	}
	g = g + 40
	w = w + 1
	goto t
f:
	aY = *I(p.Add(a, v(u(b))+72))
	T = aY
	f = f + 32
	goto s
g:
	aS = *I(p.Add(a, v(u(b))+56))
	aT = *I(p.Add(a, u(c)))
	*I(p.Add(a, v(u(b))+40)) = aT
	X = 40
	Y = W * X
	Fn31350(m, b, aS+Y, b+X)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, v(u(b))+56))
	aW = *I(p.Add(a, u(f)))
	*I(p.Add(a, v(u(b))+40)) = aW
	Fn31350(m, b, aV+Y, b+40)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto f
u:
	aH = *I(p.Add(a, v(u(b))+56))
	*I(p.Add(a, v(u(b))+52)) = 0
	*I(p.Add(a, v(u(b))+40)) = b + 44
	*J(p.Add(a, v(u(b))+44)) = 0
	aI = base.I32_div_s(g-aH, i(40))
	h = Fn31347(m, b, b+40)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto h
	}
	be = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = be
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = bf
	*I(p.Add(a, v(u(b))+16)) = 10841392
	aK = Fn33341(m, b+56, h)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto v
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn31411(m, h, aQ)
	a = m.M
	V = b + 40
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	Fn31411(m, V, aR)
	a = m.M
	W = aI
	goto g
h:
	aO = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	U = b + 40
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	Fn31411(m, U, aP)
	a = m.M
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto a
v:
	aM = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn31411(m, h, aN)
	a = m.M
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto h
}
func Fn35444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aB, bt, c, f, k, e, g, bu, x, bv, bw, L, aC, bx, y, by i
	var bz, N, aD, bA, z, bB, bC, aE, bD, O, bE, bF, l, bG, bH, aF i
	var bI, n, bJ, bK, aG, bL, aH, q, aI, bM, aJ, P, bN, aK, r, aL i
	var bO, aM, Q, bP, aN, s, aO, bQ, aP, R, bR, aQ, t, aR, bS, aS i
	var S, aT, ae, af, bT, o, bU, aU, T, aV, U, w, aW, aX, aY, aZ i
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, A, C, a0, b7 i
	var E, b8, b9, a1, a2, ca, F, cb, cc, a3, a4, cd, V, a5, ce, G i
	var cf, cg, a6, a7, ch, K, ci, cj, a8, a9, ck, W, ba, cl, X, cm i
	var Y, bb, cn i
	var co, cp, cq, cr, cs, ct, ag, ah, ai, aj, ak, al, am, an, cu, cv d
	var cw, cx, cy, cz, cA, cB, cC, ao, Z, cD, ap, aa, cE, aq, ab, cF d
	var ar, ac, bc, bd, cG, cH, cI, cJ, cK, as, at, cL, au, av, cM, cN d
	var cO, cP, cQ, be, bf, bg, bh, cR, cS, cT, cU, bi, bj, ad, bk, bl d
	var aw, cV, bm, ax, bn, cW, ay, cX, bo, cY, bp, az, bq, cZ, aA, c0 d
	var br, c1, c2, c3, c4, c5, c6, c7, c8 d
	var bs j
	aB = 0
	bt = m.G0
	c = bt - 96
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 12, 4)))
	k = *I(p.Add(a, v(u(l6))+8))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	bu = m.G0
	x = bu - 16
	m.G0 = x
	co = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = co
	cp = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, u(x))) = cp
	bv = Fn29370(m, x+8, x)
	a = m.M
	if bv == aB {
		L = aB
		goto h
	}
	bw = Fn29440(m, e, g)
	a = m.M
	L = bw
h:
	m.G0 = x + 16
	aC = 0
	bx = m.G0
	y = bx - 16
	m.G0 = y
	cq = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = cq
	cr = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, u(y))) = cr
	by = Fn29370(m, y+8, y)
	a = m.M
	if by == aC {
		N = aC
		goto i
	}
	bz = Fn29440(m, k, f)
	a = m.M
	N = bz
i:
	m.G0 = y + 16
	if L == 0 {
		goto f
	}
	if N == 0 {
		goto f
	}
	aD = 0
	bA = m.G0
	z = bA - 16
	m.G0 = z
	cs = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8))) = cs
	ct = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(z))) = ct
	bB = Fn29370(m, z+8, z)
	a = m.M
	if bB == aD {
		aE = aD
		goto j
	}
	bC = Fn29440(m, e, f)
	a = m.M
	aE = bC
j:
	m.G0 = z + 16
	if aE == 0 {
		goto b
	}
	bD = m.G0
	O = bD - 48
	m.G0 = O
	Fn29582(m, l0, l2, 1)
	a = m.M
	base.MemoryFill(m, O+8, i(0), i(40))
	bE = 48
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 2))) = h(bE)
	base.MemoryCopy(m, l0+154, O+6, i(42))
	m.G0 = O + 48
a:
	m.G0 = c + 96
	return
b:
	cm = m.G0
	Y = cm - 48
	m.G0 = Y
	bb = Fn29583(m, l0)
	a = m.M
	base.MemoryFill(m, Y+8, i(0), i(40))
	cn = 100
	*H(p.Add(a, base.MemoryEA(m, v(u(bb)), 152, 2))) = h(cn)
	base.MemoryCopy(m, bb+154, Y+6, i(42))
	m.G0 = Y + 48
	goto a
f:
	bF = m.G0
	l = bF - 32
	m.G0 = l
	ag = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = ag
	ah = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, v(u(l))+16)) = ah
	ai = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, v(u(l))+8)) = ai
	aj = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(l))) = aj
	if base.F64_gt(ag, ah) == 0 {
		goto k
	}
	*D(p.Add(a, v(u(l))+16)) = ag
	*D(p.Add(a, v(u(l))+24)) = ah
k:
	if base.F64_gt(ai, aj) == 0 {
		goto l
	}
	*D(p.Add(a, u(l))) = ai
	*D(p.Add(a, v(u(l))+8)) = aj
l:
	bG = Fn29584(m, l+16, l+8)
	a = m.M
	if bG != 0 {
		aF = 1
		goto m
	}
	bH = Fn29584(m, l, l+24)
	a = m.M
	aF = bH
m:
	m.G0 = l + 32
	if aF != 0 {
		goto b
	}
	bI = m.G0
	n = bI - 32
	m.G0 = n
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = ak
	al = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, v(u(n))+16)) = al
	am = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	*D(p.Add(a, v(u(n))+8)) = am
	an = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, u(n))) = an
	if base.F64_gt(ak, al) == 0 {
		goto n
	}
	*D(p.Add(a, v(u(n))+16)) = ak
	*D(p.Add(a, v(u(n))+24)) = al
n:
	if base.F64_gt(am, an) == 0 {
		goto o
	}
	*D(p.Add(a, u(n))) = am
	*D(p.Add(a, v(u(n))+8)) = an
o:
	bJ = Fn29584(m, n+16, n+8)
	a = m.M
	if bJ != 0 {
		aG = 1
		goto p
	}
	bK = Fn29584(m, n, n+24)
	a = m.M
	aG = bK
p:
	m.G0 = n + 32
	if aG != 0 {
		goto b
	}
	bL = m.G0
	aH = 32
	q = bL - aH
	m.G0 = q
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8))) = 4607182418800017408
	aI = q + 24
	cu = Fn29585(m, k, f, e, aI)
	a = m.M
	*D(p.Add(a, v(u(q))+16)) = cu
	*J(p.Add(a, v(u(q))+8)) = 0
	bM = Fn29574(m, q+16, q+8, aI)
	a = m.M
	cv = *D(p.Add(a, v(u(q))+16))
	m.G0 = q + aH
	if base.F64_gt(cv, d(0)) != 0 {
		goto q
	}
	aJ = -1
r:
	if bM != 0 {
		goto s
	}
	P = aJ
t:
	bN = m.G0
	aK = 32
	r = bN - aK
	m.G0 = r
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8))) = 4607182418800017408
	aL = r + 24
	cw = Fn29585(m, k, f, g, aL)
	a = m.M
	*D(p.Add(a, v(u(r))+16)) = cw
	*J(p.Add(a, v(u(r))+8)) = 0
	bO = Fn29574(m, r+16, r+8, aL)
	a = m.M
	cx = *D(p.Add(a, v(u(r))+16))
	m.G0 = r + aK
	if base.F64_gt(cx, d(0)) != 0 {
		goto u
	}
	aM = -1
v:
	if bO != 0 {
		goto w
	}
	Q = aM
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = Q
	*I(p.Add(a, v(u(c))+80)) = P
	if Q*P == 1 {
		goto b
	}
	bP = m.G0
	aN = 32
	s = bP - aN
	m.G0 = s
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8))) = 4607182418800017408
	aO = s + 24
	cy = Fn29585(m, e, g, k, aO)
	a = m.M
	*D(p.Add(a, v(u(s))+16)) = cy
	*J(p.Add(a, v(u(s))+8)) = 0
	bQ = Fn29574(m, s+16, s+8, aO)
	a = m.M
	cz = *D(p.Add(a, v(u(s))+16))
	m.G0 = s + aN
	if base.F64_gt(cz, d(0)) != 0 {
		goto y
	}
	aP = -1
z:
	if bQ != 0 {
		goto A
	}
	R = aP
B:
	bR = m.G0
	aQ = 32
	t = bR - aQ
	m.G0 = t
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8))) = 4607182418800017408
	aR = t + 24
	cA = Fn29585(m, e, g, f, aR)
	a = m.M
	*D(p.Add(a, v(u(t))+16)) = cA
	*J(p.Add(a, v(u(t))+8)) = 0
	bS = Fn29574(m, t+16, t+8, aR)
	a = m.M
	cB = *D(p.Add(a, v(u(t))+16))
	m.G0 = t + aQ
	if base.F64_gt(cB, d(0)) != 0 {
		goto C
	}
	aS = -1
D:
	if bS != 0 {
		goto E
	}
	S = aS
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = S
	*I(p.Add(a, v(u(c))+88)) = R
	if S*R == 1 {
		goto b
	}
	cC = *D(p.Add(a, v(u(g))+8))
	ao = *D(p.Add(a, v(u(e))+8))
	Z = base.F64_sub(cC, ao)
	*D(p.Add(a, v(u(c))+72)) = Z
	cD = *D(p.Add(a, v(u(f))+8))
	ap = *D(p.Add(a, v(u(k))+8))
	aa = base.F64_sub(cD, ap)
	*D(p.Add(a, v(u(c))+64)) = aa
	cE = *D(p.Add(a, v(u(g))+16))
	aq = *D(p.Add(a, v(u(e))+16))
	ab = base.F64_sub(cE, aq)
	*D(p.Add(a, v(u(c))+56)) = ab
	cF = *D(p.Add(a, v(u(f))+16))
	ar = *D(p.Add(a, v(u(k))+16))
	ac = base.F64_sub(cF, ar)
	*D(p.Add(a, v(u(c))+48)) = ac
	if Q|P|R|S == 0 {
		be = Z
		bf = aa
		bg = ab
		bh = ac
		goto G
	}
	bc = base.F64_mul(Z, ac)
	bd = base.F64_mul(aa, ab)
	*D(p.Add(a, v(u(c))+40)) = base.F64_sub(bc, bd)
	*D(p.Add(a, v(u(c))+32)) = base.F64_sub(bd, bc)
	aT = 24
	ae = c + aT
	af = 48
	bT = m.G0
	o = bT - af
	m.G0 = o
	cG = *D(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 8))) = base.F64_abs(cG)
	cH = *D(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*D(p.Add(a, v(u(o))+32)) = base.F64_abs(cH)
	cI = *D(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*D(p.Add(a, v(u(o))+24)) = base.F64_abs(cI)
	cJ = *D(p.Add(a, base.MemoryEA(m, v(u(c+af)), 0, 8)))
	*D(p.Add(a, v(u(o))+16)) = base.F64_abs(cJ)
	*J(p.Add(a, v(u(o))+8)) = 4607182418800017408
	bU = Fn29586(m, o+40, o+32, o+aT, o+16, o+8)
	a = m.M
	cK = *D(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = cK
	m.G0 = o + af
	*J(p.Add(a, v(u(c))+16)) = 0
	as = *D(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	at = *D(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	if base.F64_eq(as, at) != 0 {
		T = 1
		goto c
	}
	aU = 0
	if 9218868437227405311 < base.I64_reinterpret_f64(as)&9223372036854775807 {
		T = aU
		goto c
	}
	if 9218868437227405312 <= base.I64_reinterpret_f64(at)&9223372036854775807 {
		T = aU
		goto c
	}
	cL = *D(p.Add(a, u(ae)))
	T = base.F64_le(base.F64_abs(base.F64_sub(as, at)), base.F64_mul(cL, d(2.220446049250313e-16)))
c:
	if T != 0 {
		goto H
	}
	au = *D(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	if base.F64_eq(au, av) != 0 {
		U = 1
		goto d
	}
	aV = 0
	if 9218868437227405311 < base.I64_reinterpret_f64(au)&9223372036854775807 {
		U = aV
		goto d
	}
	if 9218868437227405312 <= base.I64_reinterpret_f64(av)&9223372036854775807 {
		U = aV
		goto d
	}
	cM = *D(p.Add(a, u(ae)))
	U = base.F64_le(base.F64_abs(base.F64_sub(au, av)), base.F64_mul(cM, d(2.220446049250313e-16)))
d:
	if U == 0 {
		goto I
	}
H:
	bs = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = bs
	*J(p.Add(a, v(u(c))+80)) = bs
	cN = *D(p.Add(a, v(u(c))+48))
	cO = *D(p.Add(a, v(u(c))+64))
	cP = *D(p.Add(a, v(u(c))+56))
	cQ = *D(p.Add(a, v(u(c))+72))
	be = cQ
	bf = cO
	bg = cP
	bh = cN
G:
	*D(p.Add(a, v(u(c))+40)) = base.F64_abs(be)
	*D(p.Add(a, v(u(c))+32)) = base.F64_abs(bg)
	*D(p.Add(a, v(u(c))+24)) = base.F64_abs(bf)
	*D(p.Add(a, v(u(c))+16)) = base.F64_abs(bh)
	w = c + 14
	aW = c + 40
	aX = c + 32
	aY = c + 24
	aZ = c + 16
	if L == 0 {
		goto J
	}
	bV = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(bV)
	cR = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8)))
	cS = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	bW = base.F64_ge(cR, cS)
	*B(p.Add(a, u(w))) = b(bW)
e:
	b3 = i(*B(p.Add(a, v(u(c))+15)))
	if b3 != 1 {
		goto g
	}
	b4 = i(*B(p.Add(a, v(u(c))+14)))
	if b4 != 1 {
		goto K
	}
	Fn29576(m, l0, l2, l3, e, g, k, f, L, N)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto L
	}
	goto a
q:
	aJ = 1
	goto r
s:
	P = 0
	goto t
u:
	aM = 1
	goto v
w:
	Q = 0
	goto x
y:
	aP = 1
	goto z
A:
	R = 0
	goto B
C:
	aS = 1
	goto D
E:
	S = 0
	goto F
g:
	a0 = 0
	b7 = m.G0
	E = b7 - 16
	m.G0 = E
	c1 = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8))) = c1
	c2 = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, u(E))) = c2
	b8 = Fn29370(m, E+8, E)
	a = m.M
	if b8 == a0 {
		a1 = a0
		goto M
	}
	b9 = Fn29440(m, e, k)
	a = m.M
	a1 = b9
M:
	m.G0 = E + 16
	if a1 != 0 {
		goto N
	}
	a2 = 0
	ca = m.G0
	F = ca - 16
	m.G0 = F
	c3 = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8))) = c3
	c4 = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(F))) = c4
	cb = Fn29370(m, F+8, F)
	a = m.M
	if cb == a2 {
		a3 = a2
		goto O
	}
	cc = Fn29440(m, e, f)
	a = m.M
	a3 = cc
O:
	m.G0 = F + 16
	if a3 == 0 {
		goto P
	}
N:
	a4 = c + 80
	cd = m.G0
	V = cd - 160
	m.G0 = V
	Fn29589(m, V+8, a4, l1, e)
	a = m.M
	Fn29590(m, l0+152, a4, l1, e)
	a = m.M
	base.MemoryCopy(m, l0, V+8, i(152))
	m.G0 = V + 160
	goto a
I:
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = base.F64_sub(base.F64_mul(aa, base.F64_sub(aq, ar)), base.F64_mul(ac, base.F64_sub(ao, ap)))
	cV = *D(p.Add(a, v(u(c))+40))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = cV
	A = l1 + 32
	bm = d(0)
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	if base.F64_lt(ax, bm) == 0 {
		ay = ax
		goto Q
	}
	bn = base.F64_neg(ax)
	*D(p.Add(a, v(u(A))+8)) = bn
	cW = *D(p.Add(a, u(A)))
	*D(p.Add(a, u(A))) = base.F64_neg(cW)
	ay = bn
Q:
	if base.F64_eq(ay, d(0)) != 0 {
		bo = bm
		goto R
	}
	cX = *D(p.Add(a, u(A)))
	bo = base.F64_div(base.F64_mul(cX, d(1e+06)), ay)
R:
	*D(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 8))) = bo
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = base.F64_sub(base.F64_mul(Z, base.F64_sub(ar, aq)), base.F64_mul(ab, base.F64_sub(ap, ao)))
	cY = *D(p.Add(a, v(u(c))+32))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8))) = cY
	C = l1 + 56
	bp = d(0)
	az = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	if base.F64_lt(az, bp) == 0 {
		aA = az
		goto S
	}
	bq = base.F64_neg(az)
	*D(p.Add(a, v(u(C))+8)) = bq
	cZ = *D(p.Add(a, u(C)))
	*D(p.Add(a, u(C))) = base.F64_neg(cZ)
	aA = bq
S:
	if base.F64_eq(aA, d(0)) != 0 {
		br = bp
		goto T
	}
	c0 = *D(p.Add(a, u(C)))
	br = base.F64_div(base.F64_mul(c0, d(1e+06)), aA)
T:
	*D(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 8))) = br
	goto g
J:
	if N != 0 {
		bX = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(bX)
		cT = *D(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8)))
		cU = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
		bY = base.F64_ge(cT, cU)
		*B(p.Add(a, u(w))) = b(bY)
		goto e
	}
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8)))
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8)))
	if base.F64_lt(bi, bj) != 0 {
		goto U
	}
	ad = bj
V:
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	bl = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
	if base.F64_lt(bk, bl) != 0 {
		goto W
	}
	aw = bl
X:
	if base.F64_ne(ad, aw) == 0 {
		bZ = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(bZ)
		b0 = base.F64_gt(ad, d(0))
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(b0)
		goto e
	}
	b1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(b1)
	b2 = base.F64_gt(ad, aw)
	*B(p.Add(a, u(w))) = b(b2)
	goto e
U:
	ad = bi
	goto V
W:
	aw = bk
	goto X
K:
	Fn29577(m, l0, l2, l3, e, g, k, f, L, N)
	a = m.M
	b6 = m.ExcPending
	if b6 == 0 {
		goto a
	}
L:
	return
P:
	a5 = 0
	ce = m.G0
	G = ce - 16
	m.G0 = G
	c5 = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8))) = c5
	c6 = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, u(G))) = c6
	cf = Fn29370(m, G+8, G)
	a = m.M
	if cf == a5 {
		a6 = a5
		goto Y
	}
	cg = Fn29440(m, g, k)
	a = m.M
	a6 = cg
Y:
	m.G0 = G + 16
	if a6 != 0 {
		goto Z
	}
	a7 = 0
	ch = m.G0
	K = ch - 16
	m.G0 = K
	c7 = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8))) = c7
	c8 = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(K))) = c8
	ci = Fn29370(m, K+8, K)
	a = m.M
	if ci == a7 {
		a8 = a7
		goto aa
	}
	cj = Fn29440(m, g, f)
	a = m.M
	a8 = cj
aa:
	m.G0 = K + 16
	if a8 == 0 {
		goto ab
	}
Z:
	a9 = c + 80
	ck = m.G0
	W = ck - 160
	m.G0 = W
	Fn29589(m, W+8, a9, l1, g)
	a = m.M
	Fn29590(m, l0+152, a9, l1, g)
	a = m.M
	base.MemoryCopy(m, l0, W+8, i(152))
	m.G0 = W + 160
	goto a
ab:
	ba = c + 80
	cl = m.G0
	X = cl - 160
	m.G0 = X
	Fn29591(m, X+8, ba, l1, l2, l3)
	a = m.M
	Fn29592(m, l0+152, ba, l1, l2, l3)
	a = m.M
	base.MemoryCopy(m, l0, X+8, i(152))
	m.G0 = X + 160
	goto a
	goto a
}
func Fn35578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aB, bt, c, f, k, e, g, bu, x, bv, bw, L, aC, bx, y, by i
	var bz, N, aD, bA, z, bB, bC, aE, bD, O, bE, bF, l, bG, bH, aF i
	var bI, n, bJ, bK, aG, bL, aH, q, aI, bM, aJ, P, bN, aK, r, aL i
	var bO, aM, Q, bP, aN, s, aO, bQ, aP, R, bR, aQ, t, aR, bS, aS i
	var S, aT, ae, af, bT, o, bU, aU, T, aV, U, w, aW, aX, aY, aZ i
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, A, C, a0, b7 i
	var E, b8, b9, a1, a2, ca, F, cb, cc, a3, a4, cd, V, a5, ce, G i
	var cf, cg, a6, a7, ch, K, ci, cj, a8, a9, ck, W, ba, cl, X, cm i
	var Y, bb, cn i
	var co, cp, cq, cr, cs, ct, ag, ah, ai, aj, ak, al, am, an, cu, cv d
	var cw, cx, cy, cz, cA, cB, cC, ao, Z, cD, ap, aa, cE, aq, ab, cF d
	var ar, ac, bc, bd, cG, cH, cI, cJ, cK, as, at, cL, au, av, cM, cN d
	var cO, cP, cQ, be, bf, bg, bh, cR, cS, cT, cU, bi, bj, ad, bk, bl d
	var aw, cV, bm, ax, bn, cW, ay, cX, bo, cY, bp, az, bq, cZ, aA, c0 d
	var br, c1, c2, c3, c4, c5, c6, c7, c8 d
	var bs j
	aB = 0
	bt = m.G0
	c = bt - 96
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 12, 4)))
	k = *I(p.Add(a, v(u(l6))+8))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	bu = m.G0
	x = bu - 16
	m.G0 = x
	co = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = co
	cp = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, u(x))) = cp
	bv = Fn29370(m, x+8, x)
	a = m.M
	if bv == aB {
		L = aB
		goto h
	}
	bw = Fn29440(m, e, g)
	a = m.M
	L = bw
h:
	m.G0 = x + 16
	aC = 0
	bx = m.G0
	y = bx - 16
	m.G0 = y
	cq = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8))) = cq
	cr = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, u(y))) = cr
	by = Fn29370(m, y+8, y)
	a = m.M
	if by == aC {
		N = aC
		goto i
	}
	bz = Fn29440(m, k, f)
	a = m.M
	N = bz
i:
	m.G0 = y + 16
	if L == 0 {
		goto f
	}
	if N == 0 {
		goto f
	}
	aD = 0
	bA = m.G0
	z = bA - 16
	m.G0 = z
	cs = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8))) = cs
	ct = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(z))) = ct
	bB = Fn29370(m, z+8, z)
	a = m.M
	if bB == aD {
		aE = aD
		goto j
	}
	bC = Fn29440(m, e, f)
	a = m.M
	aE = bC
j:
	m.G0 = z + 16
	if aE == 0 {
		goto b
	}
	bD = m.G0
	O = bD - 48
	m.G0 = O
	Fn29582(m, l0, l2, 1)
	a = m.M
	base.MemoryFill(m, O+8, i(0), i(40))
	bE = 48
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 2))) = h(bE)
	base.MemoryCopy(m, l0+154, O+6, i(42))
	m.G0 = O + 48
a:
	m.G0 = c + 96
	return
b:
	cm = m.G0
	Y = cm - 48
	m.G0 = Y
	bb = Fn29583(m, l0)
	a = m.M
	base.MemoryFill(m, Y+8, i(0), i(40))
	cn = 100
	*H(p.Add(a, base.MemoryEA(m, v(u(bb)), 152, 2))) = h(cn)
	base.MemoryCopy(m, bb+154, Y+6, i(42))
	m.G0 = Y + 48
	goto a
f:
	bF = m.G0
	l = bF - 32
	m.G0 = l
	ag = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = ag
	ah = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, v(u(l))+16)) = ah
	ai = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, v(u(l))+8)) = ai
	aj = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(l))) = aj
	if base.F64_gt(ag, ah) == 0 {
		goto k
	}
	*D(p.Add(a, v(u(l))+16)) = ag
	*D(p.Add(a, v(u(l))+24)) = ah
k:
	if base.F64_gt(ai, aj) == 0 {
		goto l
	}
	*D(p.Add(a, u(l))) = ai
	*D(p.Add(a, v(u(l))+8)) = aj
l:
	bG = Fn29584(m, l+16, l+8)
	a = m.M
	if bG != 0 {
		aF = 1
		goto m
	}
	bH = Fn29584(m, l, l+24)
	a = m.M
	aF = bH
m:
	m.G0 = l + 32
	if aF != 0 {
		goto b
	}
	bI = m.G0
	n = bI - 32
	m.G0 = n
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = ak
	al = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, v(u(n))+16)) = al
	am = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	*D(p.Add(a, v(u(n))+8)) = am
	an = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, u(n))) = an
	if base.F64_gt(ak, al) == 0 {
		goto n
	}
	*D(p.Add(a, v(u(n))+16)) = ak
	*D(p.Add(a, v(u(n))+24)) = al
n:
	if base.F64_gt(am, an) == 0 {
		goto o
	}
	*D(p.Add(a, u(n))) = am
	*D(p.Add(a, v(u(n))+8)) = an
o:
	bJ = Fn29584(m, n+16, n+8)
	a = m.M
	if bJ != 0 {
		aG = 1
		goto p
	}
	bK = Fn29584(m, n, n+24)
	a = m.M
	aG = bK
p:
	m.G0 = n + 32
	if aG != 0 {
		goto b
	}
	bL = m.G0
	aH = 32
	q = bL - aH
	m.G0 = q
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8))) = 4607182418800017408
	aI = q + 24
	cu = Fn29585(m, k, f, e, aI)
	a = m.M
	*D(p.Add(a, v(u(q))+16)) = cu
	*J(p.Add(a, v(u(q))+8)) = 0
	bM = Fn29574(m, q+16, q+8, aI)
	a = m.M
	cv = *D(p.Add(a, v(u(q))+16))
	m.G0 = q + aH
	if base.F64_gt(cv, d(0)) != 0 {
		goto q
	}
	aJ = -1
r:
	if bM != 0 {
		goto s
	}
	P = aJ
t:
	bN = m.G0
	aK = 32
	r = bN - aK
	m.G0 = r
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8))) = 4607182418800017408
	aL = r + 24
	cw = Fn29585(m, k, f, g, aL)
	a = m.M
	*D(p.Add(a, v(u(r))+16)) = cw
	*J(p.Add(a, v(u(r))+8)) = 0
	bO = Fn29574(m, r+16, r+8, aL)
	a = m.M
	cx = *D(p.Add(a, v(u(r))+16))
	m.G0 = r + aK
	if base.F64_gt(cx, d(0)) != 0 {
		goto u
	}
	aM = -1
v:
	if bO != 0 {
		goto w
	}
	Q = aM
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = Q
	*I(p.Add(a, v(u(c))+80)) = P
	if Q*P == 1 {
		goto b
	}
	bP = m.G0
	aN = 32
	s = bP - aN
	m.G0 = s
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8))) = 4607182418800017408
	aO = s + 24
	cy = Fn29585(m, e, g, k, aO)
	a = m.M
	*D(p.Add(a, v(u(s))+16)) = cy
	*J(p.Add(a, v(u(s))+8)) = 0
	bQ = Fn29574(m, s+16, s+8, aO)
	a = m.M
	cz = *D(p.Add(a, v(u(s))+16))
	m.G0 = s + aN
	if base.F64_gt(cz, d(0)) != 0 {
		goto y
	}
	aP = -1
z:
	if bQ != 0 {
		goto A
	}
	R = aP
B:
	bR = m.G0
	aQ = 32
	t = bR - aQ
	m.G0 = t
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8))) = 4607182418800017408
	aR = t + 24
	cA = Fn29585(m, e, g, f, aR)
	a = m.M
	*D(p.Add(a, v(u(t))+16)) = cA
	*J(p.Add(a, v(u(t))+8)) = 0
	bS = Fn29574(m, t+16, t+8, aR)
	a = m.M
	cB = *D(p.Add(a, v(u(t))+16))
	m.G0 = t + aQ
	if base.F64_gt(cB, d(0)) != 0 {
		goto C
	}
	aS = -1
D:
	if bS != 0 {
		goto E
	}
	S = aS
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = S
	*I(p.Add(a, v(u(c))+88)) = R
	if S*R == 1 {
		goto b
	}
	cC = *D(p.Add(a, v(u(g))+8))
	ao = *D(p.Add(a, v(u(e))+8))
	Z = base.F64_sub(cC, ao)
	*D(p.Add(a, v(u(c))+72)) = Z
	cD = *D(p.Add(a, v(u(f))+8))
	ap = *D(p.Add(a, v(u(k))+8))
	aa = base.F64_sub(cD, ap)
	*D(p.Add(a, v(u(c))+64)) = aa
	cE = *D(p.Add(a, v(u(g))+16))
	aq = *D(p.Add(a, v(u(e))+16))
	ab = base.F64_sub(cE, aq)
	*D(p.Add(a, v(u(c))+56)) = ab
	cF = *D(p.Add(a, v(u(f))+16))
	ar = *D(p.Add(a, v(u(k))+16))
	ac = base.F64_sub(cF, ar)
	*D(p.Add(a, v(u(c))+48)) = ac
	if Q|P|R|S == 0 {
		be = Z
		bf = aa
		bg = ab
		bh = ac
		goto G
	}
	bc = base.F64_mul(Z, ac)
	bd = base.F64_mul(aa, ab)
	*D(p.Add(a, v(u(c))+40)) = base.F64_sub(bc, bd)
	*D(p.Add(a, v(u(c))+32)) = base.F64_sub(bd, bc)
	aT = 24
	ae = c + aT
	af = 48
	bT = m.G0
	o = bT - af
	m.G0 = o
	cG = *D(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 8))) = base.F64_abs(cG)
	cH = *D(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*D(p.Add(a, v(u(o))+32)) = base.F64_abs(cH)
	cI = *D(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*D(p.Add(a, v(u(o))+24)) = base.F64_abs(cI)
	cJ = *D(p.Add(a, base.MemoryEA(m, v(u(c+af)), 0, 8)))
	*D(p.Add(a, v(u(o))+16)) = base.F64_abs(cJ)
	*J(p.Add(a, v(u(o))+8)) = 4607182418800017408
	bU = Fn29586(m, o+40, o+32, o+aT, o+16, o+8)
	a = m.M
	cK = *D(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = cK
	m.G0 = o + af
	*J(p.Add(a, v(u(c))+16)) = 0
	as = *D(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	at = *D(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	if base.F64_eq(as, at) != 0 {
		T = 1
		goto c
	}
	aU = 0
	if 9218868437227405311 < base.I64_reinterpret_f64(as)&9223372036854775807 {
		T = aU
		goto c
	}
	if 9218868437227405312 <= base.I64_reinterpret_f64(at)&9223372036854775807 {
		T = aU
		goto c
	}
	cL = *D(p.Add(a, u(ae)))
	T = base.F64_le(base.F64_abs(base.F64_sub(as, at)), base.F64_mul(cL, d(2.220446049250313e-16)))
c:
	if T != 0 {
		goto H
	}
	au = *D(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	if base.F64_eq(au, av) != 0 {
		U = 1
		goto d
	}
	aV = 0
	if 9218868437227405311 < base.I64_reinterpret_f64(au)&9223372036854775807 {
		U = aV
		goto d
	}
	if 9218868437227405312 <= base.I64_reinterpret_f64(av)&9223372036854775807 {
		U = aV
		goto d
	}
	cM = *D(p.Add(a, u(ae)))
	U = base.F64_le(base.F64_abs(base.F64_sub(au, av)), base.F64_mul(cM, d(2.220446049250313e-16)))
d:
	if U == 0 {
		goto I
	}
H:
	bs = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = bs
	*J(p.Add(a, v(u(c))+80)) = bs
	cN = *D(p.Add(a, v(u(c))+48))
	cO = *D(p.Add(a, v(u(c))+64))
	cP = *D(p.Add(a, v(u(c))+56))
	cQ = *D(p.Add(a, v(u(c))+72))
	be = cQ
	bf = cO
	bg = cP
	bh = cN
G:
	*D(p.Add(a, v(u(c))+40)) = base.F64_abs(be)
	*D(p.Add(a, v(u(c))+32)) = base.F64_abs(bg)
	*D(p.Add(a, v(u(c))+24)) = base.F64_abs(bf)
	*D(p.Add(a, v(u(c))+16)) = base.F64_abs(bh)
	w = c + 14
	aW = c + 40
	aX = c + 32
	aY = c + 24
	aZ = c + 16
	if L == 0 {
		goto J
	}
	bV = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(bV)
	cR = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8)))
	cS = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	bW = base.F64_ge(cR, cS)
	*B(p.Add(a, u(w))) = b(bW)
e:
	b3 = i(*B(p.Add(a, v(u(c))+15)))
	if b3 != 1 {
		goto g
	}
	b4 = i(*B(p.Add(a, v(u(c))+14)))
	if b4 != 1 {
		goto K
	}
	Fn29576(m, l0, l2, l3, e, g, k, f, L, N)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto L
	}
	goto a
q:
	aJ = 1
	goto r
s:
	P = 0
	goto t
u:
	aM = 1
	goto v
w:
	Q = 0
	goto x
y:
	aP = 1
	goto z
A:
	R = 0
	goto B
C:
	aS = 1
	goto D
E:
	S = 0
	goto F
g:
	a0 = 0
	b7 = m.G0
	E = b7 - 16
	m.G0 = E
	c1 = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8))) = c1
	c2 = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, u(E))) = c2
	b8 = Fn29370(m, E+8, E)
	a = m.M
	if b8 == a0 {
		a1 = a0
		goto M
	}
	b9 = Fn29440(m, e, k)
	a = m.M
	a1 = b9
M:
	m.G0 = E + 16
	if a1 != 0 {
		goto N
	}
	a2 = 0
	ca = m.G0
	F = ca - 16
	m.G0 = F
	c3 = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8))) = c3
	c4 = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(F))) = c4
	cb = Fn29370(m, F+8, F)
	a = m.M
	if cb == a2 {
		a3 = a2
		goto O
	}
	cc = Fn29440(m, e, f)
	a = m.M
	a3 = cc
O:
	m.G0 = F + 16
	if a3 == 0 {
		goto P
	}
N:
	a4 = c + 80
	cd = m.G0
	V = cd - 160
	m.G0 = V
	Fn29589(m, V+8, a4, l1, e)
	a = m.M
	Fn29590(m, l0+152, a4, l1, e)
	a = m.M
	base.MemoryCopy(m, l0, V+8, i(152))
	m.G0 = V + 160
	goto a
I:
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = base.F64_sub(base.F64_mul(aa, base.F64_sub(aq, ar)), base.F64_mul(ac, base.F64_sub(ao, ap)))
	cV = *D(p.Add(a, v(u(c))+40))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = cV
	A = l1 + 32
	bm = d(0)
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	if base.F64_lt(ax, bm) == 0 {
		ay = ax
		goto Q
	}
	bn = base.F64_neg(ax)
	*D(p.Add(a, v(u(A))+8)) = bn
	cW = *D(p.Add(a, u(A)))
	*D(p.Add(a, u(A))) = base.F64_neg(cW)
	ay = bn
Q:
	if base.F64_eq(ay, d(0)) != 0 {
		bo = bm
		goto R
	}
	cX = *D(p.Add(a, u(A)))
	bo = base.F64_div(base.F64_mul(cX, d(1e+06)), ay)
R:
	*D(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 8))) = bo
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = base.F64_sub(base.F64_mul(Z, base.F64_sub(ar, aq)), base.F64_mul(ab, base.F64_sub(ap, ao)))
	cY = *D(p.Add(a, v(u(c))+32))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8))) = cY
	C = l1 + 56
	bp = d(0)
	az = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	if base.F64_lt(az, bp) == 0 {
		aA = az
		goto S
	}
	bq = base.F64_neg(az)
	*D(p.Add(a, v(u(C))+8)) = bq
	cZ = *D(p.Add(a, u(C)))
	*D(p.Add(a, u(C))) = base.F64_neg(cZ)
	aA = bq
S:
	if base.F64_eq(aA, d(0)) != 0 {
		br = bp
		goto T
	}
	c0 = *D(p.Add(a, u(C)))
	br = base.F64_div(base.F64_mul(c0, d(1e+06)), aA)
T:
	*D(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 8))) = br
	goto g
J:
	if N != 0 {
		bX = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(bX)
		cT = *D(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8)))
		cU = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
		bY = base.F64_ge(cT, cU)
		*B(p.Add(a, u(w))) = b(bY)
		goto e
	}
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8)))
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8)))
	if base.F64_lt(bi, bj) != 0 {
		goto U
	}
	ad = bj
V:
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	bl = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
	if base.F64_lt(bk, bl) != 0 {
		goto W
	}
	aw = bl
X:
	if base.F64_ne(ad, aw) == 0 {
		bZ = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(bZ)
		b0 = base.F64_gt(ad, d(0))
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(b0)
		goto e
	}
	b1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 1, 1))) = b(b1)
	b2 = base.F64_gt(ad, aw)
	*B(p.Add(a, u(w))) = b(b2)
	goto e
U:
	ad = bi
	goto V
W:
	aw = bk
	goto X
K:
	Fn29577(m, l0, l2, l3, e, g, k, f, L, N)
	a = m.M
	b6 = m.ExcPending
	if b6 == 0 {
		goto a
	}
L:
	return
P:
	a5 = 0
	ce = m.G0
	G = ce - 16
	m.G0 = G
	c5 = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8))) = c5
	c6 = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, u(G))) = c6
	cf = Fn29370(m, G+8, G)
	a = m.M
	if cf == a5 {
		a6 = a5
		goto Y
	}
	cg = Fn29440(m, g, k)
	a = m.M
	a6 = cg
Y:
	m.G0 = G + 16
	if a6 != 0 {
		goto Z
	}
	a7 = 0
	ch = m.G0
	K = ch - 16
	m.G0 = K
	c7 = *D(p.Add(a, v(u(g))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8))) = c7
	c8 = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, u(K))) = c8
	ci = Fn29370(m, K+8, K)
	a = m.M
	if ci == a7 {
		a8 = a7
		goto aa
	}
	cj = Fn29440(m, g, f)
	a = m.M
	a8 = cj
aa:
	m.G0 = K + 16
	if a8 == 0 {
		goto ab
	}
Z:
	a9 = c + 80
	ck = m.G0
	W = ck - 160
	m.G0 = W
	Fn29589(m, W+8, a9, l1, g)
	a = m.M
	Fn29590(m, l0+152, a9, l1, g)
	a = m.M
	base.MemoryCopy(m, l0, W+8, i(152))
	m.G0 = W + 160
	goto a
ab:
	ba = c + 80
	cl = m.G0
	X = cl - 160
	m.G0 = X
	Fn29591(m, X+8, ba, l1, l2, l3)
	a = m.M
	Fn29592(m, l0+152, ba, l1, l2, l3)
	a = m.M
	base.MemoryCopy(m, l0, X+8, i(152))
	m.G0 = X + 160
	goto a
	goto a
}
func Fn36818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, b, l, G, H, J, K, n, L, N, O, P, o, Q, R, S i
	var T, q, U, V, W, X, r, Y, s, Z, t, aa, ab, ac, ad, d i
	var ae, af, w, ag, x, ah, ai, aj, y, ak, z, al, am, A, an, ao i
	var ap, aq, ar, as, at, au, av, c, aw, ax, ay, az, aA, aB, B, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, C, aL, D, aM, aN, aO, E, aP i
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, f, g, a0, a1, a2, h i
	var a3, a4, a5, k, a6, a7, a8, a9, ba, bb, e i
	var bc, bd j
	F = m.G0
	b = F - 48
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 1 {
		goto e
	}
	n = *I(p.Add(a, u(l2)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 4 {
		goto e
	}
	o = *I(p.Add(a, u(l2)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 7 {
		goto e
	}
	q = *I(p.Add(a, u(l2)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 774641
	r = W + -1
	if 6 < u(r) {
		s = 842672
		goto i
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(r<<2)), 10844992, 4)))
	s = Y
i:
	*I(p.Add(a, v(u(b))+32)) = s
	Fn52178(m, 4032, 0, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = 1
c:
	m.G0 = b + 48
	return e
e:
	t = *I(p.Add(a, u(l2)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, t)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	switch ac + -1 {
	case 0:
		goto j
	default:
		e = 1
		goto c
	case 3:
		goto k
	case 6:
		goto l
	}
a:
	return 0
f:
	a9 = *I(p.Add(a, u(d)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 4, 4)))
	m.T0[ba].(func(*base.Module, i))(m, d)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	e = base.B2i32(w != 1)
	goto c
m:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = aq
	if k == 0 {
		goto f
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 4, 4)))
	m.T0[a7].(func(*base.Module, i))(m, k)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto f
g:
	a3 = *I(p.Add(a, u(c)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 4, 4)))
	m.T0[a4].(func(*base.Module, i))(m, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	e = h
	goto c
h:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = aS
	g = 0
	if f == g {
		h = g
		goto g
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4)))
	m.T0[a1].(func(*base.Module, i))(m, f)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	h = g
	goto g
j:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aZ = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l3))) = aZ
	*I(p.Add(a, u(l2))) = aY
	e = 0
	goto c
l:
	c = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = 0
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 44, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay != 1 {
		goto n
	}
	aA = *I(p.Add(a, u(c)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 56, 4)))
	B = m.T0[aB].(func(*base.Module, i) i)(m, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 12, 4)))
	aF = m.T0[aE].(func(*base.Module, i) i)(m, B)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if aF == 1 {
		goto o
	}
n:
	aH = *I(p.Add(a, u(c)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 12, 4)))
	aJ = m.T0[aI].(func(*base.Module, i) i)(m, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 774641
	C = aJ + -1
	if 6 < u(C) {
		D = 842672
		goto p
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(C<<2)), 10844992, 4)))
	D = aL
p:
	*I(p.Add(a, v(u(b))+16)) = D
	Fn52178(m, 4032, 0, b+16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	h = 1
	goto g
k:
	d = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = 0
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 44, 4)))
	w = m.T0[af].(func(*base.Module, i) i)(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	x = *I(p.Add(a, u(d)))
	if w == 1 {
		goto q
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	ai = m.T0[ah].(func(*base.Module, i) i)(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 774641
	y = ai + -1
	if 6 < u(y) {
		z = 842672
		goto r
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(y<<2)), 10844992, 4)))
	z = ak
r:
	*I(p.Add(a, u(b))) = z
	Fn52178(m, 4032, 0, b)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		goto f
	}
d:
	as = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	at = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	m.T0[au].(func(*base.Module, i))(m, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
q:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 56, 4)))
	A = m.T0[am].(func(*base.Module, i) i)(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, A)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	goto m
b:
	aU = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 4, 4)))
	m.T0[aW].(func(*base.Module, i))(m, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto a
o:
	aN = *I(p.Add(a, u(c)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 56, 4)))
	E = m.T0[aO].(func(*base.Module, i) i)(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 8, 4)))
	aS = m.T0[aR].(func(*base.Module, i) i)(m, E)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	goto h
	goto h
}
func Fn40234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, aZ, b, a0, Z, n, a1, o, a2, a3, a4, a5, a6, a7, a8, a9 i
	var ba, bb, q, aa, ab, ac, r, s, ad, ae, af, ag, ah, ai, aj, ak i
	var bc, bd, t, al, am, an, ao, be, ap, bf, aq, ar, bg, as, bh, at i
	var bi, au, av, aw, K, ax, L, bj, bk, f, ay, az, bl, aA, aB, bm i
	var bn, aC, aD, aE, aF, bo, bp, aG, aH, aI, aJ, bq, br, aK, aL, C i
	var N, O, P, bs, g, bt, bu, bv, bw, w, E, Q, aM, R, S, bx i
	var h, by, bz, bA, bB, x, F, T, aN, U, V, bC, k, bD, bE, bF i
	var bG, y, G, aO, W, X, Y, bH, l, bI, bJ, bK, bL, z, bM, bN i
	var aP, H, aQ, aR, aS, aT, aU, A, aV, aW, e i
	var bO, bP, aX, aY, bQ, bR, bS, bT, bU, bV, bW, bX d
	var c, bY, bZ j
	_, _, _ = bn, bp, br
	B = 0
	aZ = m.G0
	b = aZ - 160
	m.G0 = b
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	Z = 4
	n = a0 + Z
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	o = a1 + Z
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if a2 != a3 {
		q = B
		goto b
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if a4 != a5 {
		q = B
		goto b
	}
	a6 = *I(p.Add(a, v(u(n))+8))
	a7 = *I(p.Add(a, v(u(o))+8))
	if a6 != a7 {
		q = B
		goto b
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if a8 != a9 {
		q = B
		goto b
	}
	ba = *I(p.Add(a, v(u(n))+4))
	bb = *I(p.Add(a, v(u(o))+4))
	q = base.B2i32(ba == bb)
b:
	aa = *I(p.Add(a, v(u(l2))+16))
	ab = *I(p.Add(a, v(u(l1))+16))
	if q != 0 {
		goto j
	}
	ac = 4
	r = ab + ac
	s = aa + ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if ad == ae {
		goto k
	}
	t = base.B2i32(ad < ae)
c:
	e = t
a:
	m.G0 = b + 160
	return e
j:
	al = 24
	am = ab + al
	an = aa + al
	ao = 0
	bO = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 16, 8)))
	bP = *D(p.Add(a, base.MemoryEA(m, v(u(an)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(bO, bP)), d(50)) == ao {
		ap = ao
		goto l
	}
	be = Fn29690(m, am, an)
	a = m.M
	ap = be
l:
	if ap != 0 {
		goto m
	}
	bf = *I(p.Add(a, v(u(l1))+16))
	aq = 24
	ar = bf + aq
	bg = *I(p.Add(a, v(u(l2))+16))
	as = bg + aq
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(ar)), 16, 8)))
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(as)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aX, aY)), d(50)) == 0 {
		goto n
	}
	bh = Fn29607(m, ar, as)
	a = m.M
	at = bh
o:
	e = at
	goto a
k:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if af != ag {
		t = base.B2i32(af < ag)
		goto c
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if ah != ai {
		t = base.B2i32(ah < ai)
		goto c
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	if aj != ak {
		t = base.B2i32(aj < ak)
		goto c
	}
	bc = *I(p.Add(a, v(u(r))+12))
	bd = *I(p.Add(a, v(u(s))+12))
	t = base.B2i32(bc < bd)
	goto c
m:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	av = *I(p.Add(a, u(l2)))
	aw = 280
	K = au + av*aw
	ax = *I(p.Add(a, u(l1)))
	L = au + ax*aw
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	if bj != 2 {
		goto h
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	if bk != 2 {
		goto h
	}
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 8))) = c
	*J(p.Add(a, v(u(b))+144)) = c
	f = 10841392
	*I(p.Add(a, v(u(b))+136)) = f
	*J(p.Add(a, v(u(b))+128)) = c
	*J(p.Add(a, v(u(b))+120)) = c
	*I(p.Add(a, v(u(b))+112)) = f
	*J(p.Add(a, v(u(b))+104)) = c
	*J(p.Add(a, v(u(b))+96)) = c
	*I(p.Add(a, v(u(b))+88)) = f
	*J(p.Add(a, v(u(b))+80)) = c
	*J(p.Add(a, v(u(b))+72)) = c
	*I(p.Add(a, v(u(b))+64)) = f
	*J(p.Add(a, v(u(b))+56)) = c
	*J(p.Add(a, v(u(b))+48)) = c
	*I(p.Add(a, v(u(b))+40)) = f
	*J(p.Add(a, v(u(b))+32)) = c
	*J(p.Add(a, v(u(b))+24)) = c
	*I(p.Add(a, v(u(b))+16)) = f
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bl = *I(p.Add(a, v(u(l1))+16))
	aA = bl + 4
	aB = 0
	bm = Fn40241(m, ay, az, aA, aB, b+136)
	a = m.M
	if bm == aB {
		goto p
	}
	bn = Fn40241(m, ay, az, aA, 1, b+112)
	a = m.M
p:
	aC = *I(p.Add(a, v(u(l0))+4))
	aD = *I(p.Add(a, v(u(l0))+8))
	aE = *I(p.Add(a, v(u(l1))+12))
	aF = 0
	bo = Fn40241(m, aC, aD, aE, aF, b+88)
	a = m.M
	if bo == aF {
		goto q
	}
	bp = Fn40241(m, aC, aD, aE, 1, b+64)
	a = m.M
q:
	aG = *I(p.Add(a, v(u(l0))+4))
	aH = *I(p.Add(a, v(u(l0))+8))
	aI = *I(p.Add(a, v(u(l2))+12))
	aJ = 0
	bq = Fn40241(m, aG, aH, aI, aJ, b+40)
	a = m.M
	if bq == aJ {
		goto r
	}
	br = Fn40241(m, aG, aH, aI, 1, b+16)
	a = m.M
r:
	aK = 8
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(aL+aK)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+aK)), 0, 8))) = bY
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8)))
	*J(p.Add(a, u(b))) = bZ
	C = b + 136
	N = b + 112
	O = b + 64
	P = 0
	bs = m.G0
	g = bs - 16
	m.G0 = g
	bt = Fn29296(m, O, C)
	a = m.M
	if bt != 0 {
		w = P
		goto d
	}
	bu = Fn29296(m, O, N)
	a = m.M
	if bu != 0 {
		w = P
		goto d
	}
	bv = Fn29296(m, C, N)
	a = m.M
	if bv != 0 {
		w = P
		goto d
	}
	bQ = Fn30095(m, C, O, b)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = bQ
	bR = Fn30095(m, C, N, b)
	a = m.M
	*D(p.Add(a, u(g))) = bR
	bw = Fn30049(m, g+8, g)
	a = m.M
	w = bw
d:
	m.G0 = g + 16
	E = b + 136
	Q = b + 112
	aM = 16
	R = b + aM
	S = 0
	bx = m.G0
	h = bx - aM
	m.G0 = h
	by = Fn29296(m, R, E)
	a = m.M
	if by != 0 {
		x = S
		goto e
	}
	bz = Fn29296(m, R, Q)
	a = m.M
	if bz != 0 {
		x = S
		goto e
	}
	bA = Fn29296(m, E, Q)
	a = m.M
	if bA != 0 {
		x = S
		goto e
	}
	bS = Fn30095(m, E, R, b)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = bS
	bT = Fn30095(m, E, Q, b)
	a = m.M
	*D(p.Add(a, u(h))) = bT
	bB = Fn30049(m, h+8, h)
	a = m.M
	x = bB
e:
	m.G0 = h + 16
	if w == x {
		goto s
	}
	e = base.B2i32(w < x)
	goto a
n:
	at = base.F64_lt(aX, aY)
	goto o
h:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	H = 3
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 152, 4)))
	aR = base.B2i32(aP == H) & base.B2i32(aQ == H)
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 152, 4)))
	aU = base.B2i32(aS != H) | base.B2i32(aT != H)
	if aU != 0 {
		goto i
	}
	if aR != 0 {
		goto i
	}
	e = 1
	goto a
s:
	F = b + 88
	T = b + 64
	aN = 16
	U = b + aN
	V = 0
	bC = m.G0
	k = bC - aN
	m.G0 = k
	bD = Fn29296(m, U, F)
	a = m.M
	if bD != 0 {
		y = V
		goto f
	}
	bE = Fn29296(m, U, T)
	a = m.M
	if bE != 0 {
		y = V
		goto f
	}
	bF = Fn29296(m, F, T)
	a = m.M
	if bF != 0 {
		y = V
		goto f
	}
	bU = Fn30095(m, F, U, b)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = bU
	bV = Fn30095(m, F, T, b)
	a = m.M
	*D(p.Add(a, u(k))) = bV
	bG = Fn30049(m, k+8, k)
	a = m.M
	y = bG
f:
	m.G0 = k + 16
	G = b + 40
	aO = 16
	W = b + aO
	X = b + 64
	Y = 0
	bH = m.G0
	l = bH - aO
	m.G0 = l
	bI = Fn29296(m, X, G)
	a = m.M
	if bI != 0 {
		z = Y
		goto g
	}
	bJ = Fn29296(m, X, W)
	a = m.M
	if bJ != 0 {
		z = Y
		goto g
	}
	bK = Fn29296(m, G, W)
	a = m.M
	if bK != 0 {
		z = Y
		goto g
	}
	bW = Fn30095(m, G, X, b)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = bW
	bX = Fn30095(m, G, W, b)
	a = m.M
	*D(p.Add(a, u(l))) = bX
	bL = Fn30049(m, l+8, l)
	a = m.M
	z = bL
g:
	m.G0 = l + 16
	if y != z {
		e = base.B2i32(z < y)
		goto a
	}
	bM = *I(p.Add(a, u(l1)))
	bN = *I(p.Add(a, u(l2)))
	e = base.B2i32(u(bM) < u(bN))
	goto a
i:
	if aU&aR != 0 {
		e = 0
		goto a
	}
	A = 1
	aV = base.B2i32(aP == A) & base.B2i32(aQ == A)
	aW = base.B2i32(aS != A) | base.B2i32(aT != A)
	if aW != 0 {
		goto t
	}
	if aV == 0 {
		e = A
		goto a
	}
t:
	e = (aW&aV ^ -1) & base.B2i32(u(ax) < u(av))
	goto a
}
func Fn40459(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var ag, c, x, y, z, ah, ai, A, aj, C, ak, al, E, F, e, G i
	var am, an, ao, ap, f, H, k, l, n, o, aq, K, ar, L, as, N i
	var at, O, au, q, r, av, aw, P, Q, ax, R, s, ay, S, T, U i
	var V, az, aA, g, W, X, Y, Z, aa, h, ab, ac, t, ad, aB i
	var aC, aD, aE, aF, aG, aH, w, aI, aJ, aK, aL, aM j
	var aN, ae, aO, aP, af d
	ag = m.G0
	c = ag - 176
	m.G0 = c
	x = 8
	y = l0 + x
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = aD
	z = l1 + x
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = aE
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(c))+32)) = aF
	ah = Fn40662(m, c+48, c+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = A
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if aj != 0 {
		goto e
	}
	C = 24
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = A + C
	aN = Fn40664(m, c+80, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	af = aN
g:
	m.G0 = c + 176
	return af
d:
	Fn32263(m, c+64, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	F = c + 116
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 1))) = b(e)
	*I(p.Add(a, v(u(c))+128)) = e
	*I(p.Add(a, v(u(c))+124)) = E
	*I(p.Add(a, v(u(c))+120)) = E
	G = c + 88
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = aG
	aH = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+80)) = aH
	w = 0
	*J(p.Add(a, v(u(c))+104)) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = w
	*I(p.Add(a, v(u(c))+164)) = e
	*J(p.Add(a, v(u(c))+156)) = w
	*I(p.Add(a, v(u(c))+136)) = e
	*I(p.Add(a, v(u(c))+148)) = e
	aI = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = aI
	aJ = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(c))+16)) = aJ
	aK = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = aK
	aL = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(c))) = aL
	am = Fn40663(m, c+16, c, c+136, c+148, c+156)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+164)) = am
	ao = *I(p.Add(a, v(u(c))+136))
	*I(p.Add(a, v(u(c))+156)) = ao
	ap = *I(p.Add(a, v(u(c))+148))
	*I(p.Add(a, v(u(c))+160)) = ap
	*J(p.Add(a, v(u(c))+148)) = 0
	f = 0
	H = 1
	k = f
	l = f
	n = f
	o = f
h:
	aq = Fn32243(m, c+80, c+120)
	a = m.M
	if aq^1 == 0 {
		X = k
		Y = l
		Z = n
		aa = o
		goto c
	}
	*I(p.Add(a, v(u(c))+144)) = 1
	K = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, v(u(c))+136)) = K
	ar = i(*B(p.Add(a, v(u(c))+92)))
	if ar != 0 {
		goto i
	}
	L = 24
j:
	*I(p.Add(a, v(u(c))+140)) = K + L
	Fn40505(m, c+156, c+136, c+148)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	N = *I(p.Add(a, v(u(c))+88))
	*I(p.Add(a, v(u(c))+136)) = N
	at = i(*B(p.Add(a, v(u(c))+92)))
	if at != 0 {
		goto k
	}
	O = 24
l:
	*I(p.Add(a, v(u(c))+140)) = N + O
	ae = Fn40506(m, c+148, c+136)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	aO = *D(p.Add(a, v(u(c))+104))
	if (H|base.F64_lt(ae, aO))&1 == 0 {
		S = k
		T = l
		U = n
		V = o
		goto m
	}
	*D(p.Add(a, v(u(c))+104)) = ae
	q = *I(p.Add(a, v(u(c))+80))
	r = *I(p.Add(a, v(u(c))+84))
	if q == r {
		goto n
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+92)), 0, 1))))
	*B(p.Add(a, u(F))) = b(av)
	aw = *I(p.Add(a, u(G)))
	*I(p.Add(a, v(u(c))+112)) = aw
n:
	P = *I(p.Add(a, v(u(c))+152))
	Q = *I(p.Add(a, v(u(c))+148))
	ax = m.G0
	R = 16
	s = ax - R
	m.G0 = s
	ay = Fn29441(m, c+104, c+168, s+15)
	a = m.M
	m.G0 = s + R
	if ay != 0 {
		X = r
		Y = q
		Z = Q
		aa = P
		goto c
	}
	S = r
	T = q
	U = Q
	V = P
m:
	Fn32230(m, c+80)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	H = 0
	k = S
	l = T
	n = U
	o = V
	goto h
a:
	return d(0)
e:
	C = 0
	goto f
c:
	h = c + 156
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if ab == 0 {
		goto o
	}
	Fn40531(m, ab, h)
	a = m.M
	*I(p.Add(a, v(u(h))+8)) = 0
o:
	*J(p.Add(a, u(h))) = 0
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+116)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+100)), 0, 1))) = b(ac)
	*I(p.Add(a, v(u(c))+92)) = X
	*I(p.Add(a, v(u(c))+88)) = Y
	*I(p.Add(a, v(u(c))+84)) = aa
	*I(p.Add(a, v(u(c))+80)) = Z
	t = *I(p.Add(a, v(u(c))+112))
	*I(p.Add(a, v(u(c))+96)) = t
	if ac&1 != 0 {
		goto p
	}
	ad = 24
q:
	*I(p.Add(a, v(u(c))+124)) = t + ad
	*I(p.Add(a, v(u(c))+120)) = t
	aP = Fn40506(m, c+80, c+120)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	af = aP
	goto g
b:
	aA = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	g = c + 156
	W = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if W == 0 {
		goto r
	}
	Fn40531(m, W, g)
	a = m.M
	*I(p.Add(a, v(u(g))+8)) = 0
r:
	*J(p.Add(a, u(g))) = 0
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto a
i:
	L = 0
	goto j
k:
	O = 0
	goto l
p:
	ad = 0
	goto q
}
func Fn41123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var av, c, aw, ax, ay, az, f, P, Q, R, aA, aB, aC, S, C, aD i
	var aE, aF, g, aG, T, U, E, V, aH, aI, W, X, Y, F, aJ, e i
	var aK, h, aL, k, aM, aN, aO, l, Z, aa, ab, aP, G, aQ, aR, aS i
	var ac, aT, aU, ad, aV, ae, r, aW, aX, n, aY, af, ag, H, ah, aZ i
	var a0, ai, a1, a2, K, s, a3, a4, aj, t, a5, w, a6, o, ak, al i
	var am, a7, L, a8, a9, ba, an, bb, bc, ao, bd, q, be, ap, aq, N i
	var ar, bf, bg, as, O, x, bh, bi, at, y, bj, bk, bl, bm, bn, bo i
	var bp i
	var au, z, bq, br j
	var A, bs, bt d
	_, _, _, _ = aM, bj, bm, bo
	av = m.G0
	c = av - 128
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 0
	*J(p.Add(a, u(c))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = c
	*I(p.Add(a, v(u(c))+24)) = l4
	*I(p.Add(a, v(u(c))+20)) = c + 28
	*I(p.Add(a, v(u(c))+16)) = l1
	*I(p.Add(a, v(u(c))+12)) = l4
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 44, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if u(ay) < 17 {
		goto c
	}
	f = c + 32
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))) = b(P)
	*I(p.Add(a, v(u(f))+8)) = P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, u(f))) = R
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	*I(p.Add(a, v(u(f))+4)) = R + aA<<3
	Fn41288(m, f)
	a = m.M
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	S = aB + aC<<3
	C = 0
i:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if aD != S {
		goto j
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if S == aE {
		goto d
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if aF == 0 {
		goto d
	}
j:
	g = c + 32
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	T = 24
	U = aG + T
	*I(p.Add(a, v(u(g))+8)) = U
	E = *I(p.Add(a, u(g)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	aH = *I(p.Add(a, u(E)))
	aI = base.I32_div_s(V-aH, T)
	if u(aI) < 2 {
		goto k
	}
	W = -24
l:
	if U != V+W {
		goto m
	}
	*I(p.Add(a, u(g))) = E + 8
	Fn41288(m, g)
	a = m.M
m:
	C = C + 1
	goto i
n:
	bo = Fn29799(m, c)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto e
	}
	m.G0 = c + 128
	return
a:
	bl = i(m.ExcTag)
	br = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bm = Fn29799(m, c)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto e
	}
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(br)
		m.ExcPending = 1
	}
e:
	return
f:
	bj = Fn32134(m, l0, c, l2, l3, l4)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto n
o:
	O = c + 80
	x = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if x == 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = x
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	Fn9018(m, x, bh-x)
	a = m.M
p:
	bi = m.G0
	at = 16
	y = bi - at
	m.G0 = y
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4))) = c + 92
	Fn32159(m, y+12)
	a = m.M
	m.G0 = y + at
	goto f
c:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = a5
q:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if w == a6 {
		goto f
	}
	o = c + 32
	ak = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 1))) = b(ak)
	*I(p.Add(a, v(u(o))+8)) = ak
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(o))) = am
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	*I(p.Add(a, v(u(o))+4)) = am + a7<<3
	Fn41288(m, o)
	a = m.M
r:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	a8 = *I(p.Add(a, v(u(c))+32))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	an = a9 + ba<<3
	if a8 != an {
		goto s
	}
	bb = *I(p.Add(a, v(u(c))+36))
	if an == bb {
		goto g
	}
	if L == 0 {
		goto g
	}
s:
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = L
	if bc != 0 {
		goto t
	}
	ao = 24
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = L + ao
	Fn41277(m, c+20, w, c+112)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	q = c + 32
	be = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	ap = 24
	aq = be + ap
	*I(p.Add(a, v(u(q))+8)) = aq
	N = *I(p.Add(a, u(q)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	bf = *I(p.Add(a, u(N)))
	bg = base.I32_div_s(ar-bf, ap)
	if u(bg) < 2 {
		goto v
	}
	as = -24
w:
	if aq != ar+as {
		goto x
	}
	*I(p.Add(a, u(q))) = N + 8
	Fn41288(m, q)
	a = m.M
x:
	goto r
d:
	if u(C) < 17 {
		goto c
	}
	X = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = X
	au = 0
	*J(p.Add(a, v(u(c))+92)) = au
	*I(p.Add(a, v(u(c))+88)) = X
	*J(p.Add(a, v(u(c))+80)) = au
	z = 9221120237041090560
	*J(p.Add(a, v(u(c))+48)) = z
	*J(p.Add(a, v(u(c))+40)) = z
	*J(p.Add(a, v(u(c))+72)) = z
	*J(p.Add(a, v(u(c))+64)) = z
	Y = 10841320
	*I(p.Add(a, v(u(c))+32)) = Y
	*I(p.Add(a, v(u(c))+56)) = Y
	F = 32
	aJ = m.G0
	e = aJ - F
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(e))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = c + F
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = e
	*I(p.Add(a, v(u(e))+20)) = e + 8
	Fn30816(m, e+16)
	a = m.M
	m.G0 = e + F
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = aK
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = h
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if h == aL {
		goto z
	}
	k = c + 32
	A = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	bs = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	if base.F64_lt(A, bs) == 0 {
		goto A
	}
	*D(p.Add(a, v(u(k))+8)) = A
A:
	bt = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 8)))
	if base.F64_gt(A, bt) == 0 {
		goto B
	}
	*D(p.Add(a, v(u(k))+32)) = A
B:
	Fn30828(m, k, h)
	a = m.M
	aM = Fn32146(m, c+92, c+112)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	aO = *I(p.Add(a, v(u(c))+112))
	h = aO + 24
	goto y
k:
	W = 0
	goto l
b:
	a2 = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	K = c + 80
	s = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if s == 0 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = s
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	Fn9018(m, s, a3-s)
	a = m.M
C:
	a4 = m.G0
	aj = 16
	t = a4 - aj
	m.G0 = t
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4))) = c + 92
	Fn32159(m, t+12)
	a = m.M
	m.G0 = t + aj
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
	goto a
z:
	l = c + 112
	Z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))) = b(Z)
	*I(p.Add(a, v(u(l))+8)) = Z
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	*I(p.Add(a, u(l))) = ab
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	*I(p.Add(a, v(u(l))+4)) = ab + aP<<3
	Fn41288(m, l)
	a = m.M
D:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4)))
	aQ = *I(p.Add(a, v(u(c))+112))
	aR = *I(p.Add(a, u(l1)))
	aS = *I(p.Add(a, v(u(l1))+4))
	ac = aR + aS<<3
	if aQ != ac {
		goto E
	}
	aT = *I(p.Add(a, v(u(c))+116))
	if ac == aT {
		goto h
	}
	if G == 0 {
		goto h
	}
E:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 1))))
	*I(p.Add(a, v(u(c))+104)) = G
	if aU != 0 {
		goto F
	}
	ad = 24
G:
	*I(p.Add(a, v(u(c))+108)) = G + ad
	aV = m.G0
	ae = 48
	r = aV - ae
	m.G0 = r
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	Fn32171(m, r, c+104, aW)
	a = m.M
	Fn30839(m, c+32, r)
	a = m.M
	m.G0 = r + ae
	Fn41274(m, c+80, c+112)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	n = c + 112
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	af = 24
	ag = aY + af
	*I(p.Add(a, v(u(n))+8)) = ag
	H = *I(p.Add(a, u(n)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	aZ = *I(p.Add(a, u(H)))
	a0 = base.I32_div_s(ah-aZ, af)
	if u(a0) < 2 {
		goto H
	}
	ai = -24
I:
	if ag != ah+ai {
		goto J
	}
	*I(p.Add(a, u(n))) = H + 8
	Fn41288(m, n)
	a = m.M
J:
	goto D
h:
	Fn41275(m, c+32, c+92, c+80, 0, c+20, c+12)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	goto o
F:
	ad = 0
	goto G
H:
	ai = 0
	goto I
g:
	w = w + 24
	goto q
t:
	ao = 0
	goto u
v:
	as = 0
	goto w
}
func Fn41663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, aY, b, aZ, H, n, a0, o, a1, a2, a3, a4, a5, a6, a7, a8 i
	var a9, ba, q, K, L, N, r, s, O, P, Q, R, S, T, U, V i
	var bb, bc, t, W, X, Y, Z, bd, aa, be, ab, ac, bf, ad, bg, ae i
	var af, ag, ah, ai, aj, z, ak, bh, al, am, A, an, ao, bi, B, bj i
	var bk, l, ap, aq, bl, ar, as, bm, bn, at, au, av, aw, bo, bp, ax i
	var ay, az, aA, bq, br, bs, aB, e, aC, bt, aD, C, bu, aE, f, aF i
	var bv, aG, E, bw, aH, g, aI, bx, aJ, F, aK, by, aL, h, aM, bz i
	var aN, G, bA, bB, aO, y, aP, aQ, aR, aS, aT, w, aU, aV, k i
	var bC, bD, aW, aX, bE, bF, bG, bH, bI, bJ, bK, bL d
	var c j
	_, _, _ = bn, bp, br
	x = 0
	aY = m.G0
	b = aY - 144
	m.G0 = b
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	H = 4
	n = aZ + H
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	o = a0 + H
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if a1 != a2 {
		q = x
		goto b
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if a3 != a4 {
		q = x
		goto b
	}
	a5 = *I(p.Add(a, v(u(n))+8))
	a6 = *I(p.Add(a, v(u(o))+8))
	if a5 != a6 {
		q = x
		goto b
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if a7 != a8 {
		q = x
		goto b
	}
	a9 = *I(p.Add(a, v(u(n))+4))
	ba = *I(p.Add(a, v(u(o))+4))
	q = base.B2i32(a9 == ba)
b:
	K = *I(p.Add(a, v(u(l2))+16))
	L = *I(p.Add(a, v(u(l1))+16))
	if q != 0 {
		goto f
	}
	N = 4
	r = L + N
	s = K + N
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if O == P {
		goto g
	}
	t = base.B2i32(O < P)
c:
	k = t
a:
	m.G0 = b + 144
	return k
f:
	W = 24
	X = L + W
	Y = K + W
	Z = 0
	bC = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 8)))
	bD = *D(p.Add(a, base.MemoryEA(m, v(u(Y)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(bC, bD)), d(50)) == Z {
		aa = Z
		goto h
	}
	bd = Fn29690(m, X, Y)
	a = m.M
	aa = bd
h:
	if aa != 0 {
		goto i
	}
	be = *I(p.Add(a, v(u(l1))+16))
	ab = 24
	ac = be + ab
	bf = *I(p.Add(a, v(u(l2))+16))
	ad = bf + ab
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 8)))
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aW, aX)), d(50)) == 0 {
		goto j
	}
	bg = Fn29607(m, ac, ad)
	a = m.M
	ae = bg
k:
	k = ae
	goto a
g:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if Q != R {
		t = base.B2i32(Q < R)
		goto c
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if S != T {
		t = base.B2i32(S < T)
		goto c
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	if U != V {
		t = base.B2i32(U < V)
		goto c
	}
	bb = *I(p.Add(a, v(u(r))+12))
	bc = *I(p.Add(a, v(u(s))+12))
	t = base.B2i32(bb < bc)
	goto c
i:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	ah = *I(p.Add(a, u(l2)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 4)))
	aj = ah + ai
	z = 2
	ak = 1073741820
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ag+i(u(aj)>>(uint(z)%32))&ak)), 0, 4)))
	al = 15
	am = 248
	A = bh + aj&al*am
	an = *I(p.Add(a, u(l1)))
	ao = ai + an
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ag+i(u(ao)>>(uint(z)%32))&ak)), 0, 4)))
	B = bi + ao&al*am
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 24, 4)))
	if bj != z {
		goto d
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	if bk != 2 {
		goto d
	}
	c = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8))) = c
	*J(p.Add(a, v(u(b))+128)) = c
	l = 10841320
	*I(p.Add(a, v(u(b))+120)) = l
	*J(p.Add(a, v(u(b))+112)) = c
	*J(p.Add(a, v(u(b))+104)) = c
	*I(p.Add(a, v(u(b))+96)) = l
	*J(p.Add(a, v(u(b))+88)) = c
	*J(p.Add(a, v(u(b))+80)) = c
	*I(p.Add(a, v(u(b))+72)) = l
	*J(p.Add(a, v(u(b))+64)) = c
	*J(p.Add(a, v(u(b))+56)) = c
	*I(p.Add(a, v(u(b))+48)) = l
	*J(p.Add(a, v(u(b))+40)) = c
	*J(p.Add(a, v(u(b))+32)) = c
	*I(p.Add(a, v(u(b))+24)) = l
	*J(p.Add(a, v(u(b))+16)) = c
	*J(p.Add(a, v(u(b))+8)) = c
	*I(p.Add(a, u(b))) = l
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bl = *I(p.Add(a, v(u(l1))+16))
	ar = bl + 4
	as = 0
	bm = Fn41670(m, ap, aq, ar, as, b+120)
	a = m.M
	if bm == as {
		goto l
	}
	bn = Fn41670(m, ap, aq, ar, 1, b+96)
	a = m.M
l:
	at = *I(p.Add(a, v(u(l0))+4))
	au = *I(p.Add(a, v(u(l0))+8))
	av = *I(p.Add(a, v(u(l1))+12))
	aw = 0
	bo = Fn41670(m, at, au, av, aw, b+72)
	a = m.M
	if bo == aw {
		goto m
	}
	bp = Fn41670(m, at, au, av, 1, b+48)
	a = m.M
m:
	ax = *I(p.Add(a, v(u(l0))+4))
	ay = *I(p.Add(a, v(u(l0))+8))
	az = *I(p.Add(a, v(u(l2))+12))
	aA = 0
	bq = Fn41670(m, ax, ay, az, aA, b+24)
	a = m.M
	if bq == aA {
		goto n
	}
	br = Fn41670(m, ax, ay, az, 1, b)
	a = m.M
n:
	bs = m.G0
	aB = 32
	e = bs - aB
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = 4607182418800017408
	aC = e + 24
	bE = Fn29585(m, b+120, b+96, b+48, aC)
	a = m.M
	*D(p.Add(a, v(u(e))+16)) = bE
	*J(p.Add(a, v(u(e))+8)) = 0
	bt = Fn29574(m, e+16, e+8, aC)
	a = m.M
	bF = *D(p.Add(a, v(u(e))+16))
	m.G0 = e + aB
	if base.F64_gt(bF, d(0)) != 0 {
		goto o
	}
	aD = -1
p:
	if bt != 0 {
		goto q
	}
	C = aD
r:
	bu = m.G0
	aE = 32
	f = bu - aE
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = 4607182418800017408
	aF = f + 24
	bG = Fn29585(m, b+120, b+96, b, aF)
	a = m.M
	*D(p.Add(a, v(u(f))+16)) = bG
	*J(p.Add(a, v(u(f))+8)) = 0
	bv = Fn29574(m, f+16, f+8, aF)
	a = m.M
	bH = *D(p.Add(a, v(u(f))+16))
	m.G0 = f + aE
	if base.F64_gt(bH, d(0)) != 0 {
		goto s
	}
	aG = -1
t:
	if bv != 0 {
		goto u
	}
	E = aG
v:
	if C == E {
		goto w
	}
	k = base.B2i32(C < E)
	goto a
j:
	ae = base.F64_lt(aW, aX)
	goto k
d:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 4)))
	y = 3
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 144, 4)))
	aQ = base.B2i32(aO == y) & base.B2i32(aP == y)
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 40, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 144, 4)))
	aT = base.B2i32(aR != y) | base.B2i32(aS != y)
	if aT != 0 {
		goto e
	}
	if aQ != 0 {
		goto e
	}
	k = 1
	goto a
w:
	bw = m.G0
	aH = 32
	g = bw - aH
	m.G0 = g
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = 4607182418800017408
	aI = g + 24
	bI = Fn29585(m, b+72, b+48, b, aI)
	a = m.M
	*D(p.Add(a, v(u(g))+16)) = bI
	*J(p.Add(a, v(u(g))+8)) = 0
	bx = Fn29574(m, g+16, g+8, aI)
	a = m.M
	bJ = *D(p.Add(a, v(u(g))+16))
	m.G0 = g + aH
	if base.F64_gt(bJ, d(0)) != 0 {
		goto x
	}
	aJ = -1
y:
	if bx != 0 {
		goto z
	}
	F = aJ
A:
	aK = 24
	by = m.G0
	aL = 32
	h = by - aL
	m.G0 = h
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8))) = 4607182418800017408
	aM = h + aK
	bK = Fn29585(m, b+aK, b, b+48, aM)
	a = m.M
	*D(p.Add(a, v(u(h))+16)) = bK
	*J(p.Add(a, v(u(h))+8)) = 0
	bz = Fn29574(m, h+16, h+8, aM)
	a = m.M
	bL = *D(p.Add(a, v(u(h))+16))
	m.G0 = h + aL
	if base.F64_gt(bL, d(0)) != 0 {
		goto B
	}
	aN = -1
C:
	if bz != 0 {
		goto D
	}
	G = aN
E:
	if F == G {
		goto F
	}
	k = base.B2i32(G < F)
	goto a
o:
	aD = 1
	goto p
q:
	C = 0
	goto r
s:
	aG = 1
	goto t
u:
	E = 0
	goto v
F:
	bA = *I(p.Add(a, u(l1)))
	bB = *I(p.Add(a, u(l2)))
	k = base.B2i32(u(bA) < u(bB))
	goto a
x:
	aJ = 1
	goto y
z:
	F = 0
	goto A
B:
	aN = 1
	goto C
D:
	G = 0
	goto E
e:
	if aT&aQ != 0 {
		k = 0
		goto a
	}
	w = 1
	aU = base.B2i32(aO == w) & base.B2i32(aP == w)
	aV = base.B2i32(aR != w) | base.B2i32(aS != w)
	if aV != 0 {
		goto G
	}
	if aU == 0 {
		k = w
		goto a
	}
G:
	k = base.B2i32(u(an) < u(ah)) & (aV&aU ^ 1)
	goto a
}
func Fn43685(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, c, P, d, Q, R, S, s, T, t, U, V, w, x, f, o i
	var g, W, X, e, l, Y, Z, y, z, A, aa, ab, ac, C, ad, D i
	var ae, af, q, ag, ah, ai, aj, E, ak, al, F, am, G, an, K, ao i
	var L, n i
	var N, ap, aq, r, ar, as, at, au j
	O = m.G0
	c = O - 256
	m.G0 = c
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 5180, 4)))
	S = m.G1
	s = 0
	if R == 2 {
		n = s
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+384)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 1504, 4)))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	if N == -1 {
		goto h
	}
	ap = *J(p.Add(a, u(l0)))
	if v(ap) <= v(N) {
		n = s
		goto a
	}
h:
	U = *I(p.Add(a, v(u(l0))+20))
	V = *I(p.Add(a, v(u(l0))+28))
	w = U - V
	if w == 0 {
		n = s
		goto a
	}
	x = c + 184
	f = P
	o = w
i:
	aq = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(d))+8)) = aq
	if u(t) < u(o) {
		goto j
	}
	g = o
k:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if W != 1 {
		goto l
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))))
	e = *I(p.Add(a, u(d)))
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = r
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = g
	*J(p.Add(a, v(u(c))+228)) = 1095216660480
	*H(p.Add(a, v(u(c))+224)) = h(l)
	*J(p.Add(a, v(u(c))+216)) = r
	*I(p.Add(a, v(u(c))+208)) = l
	*I(p.Add(a, v(u(c))+200)) = 9
	*I(p.Add(a, v(u(c))+12)) = l
	*I(p.Add(a, v(u(c))+20)) = l
	*I(p.Add(a, v(u(c))+48)) = x
	*I(p.Add(a, v(u(c))+52)) = c + 232
	*I(p.Add(a, v(u(c))+72)) = e
	*J(p.Add(a, v(u(c))+36)) = 1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1072, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 4))) = Y
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4516, 4)))
	*I(p.Add(a, v(u(c))+244)) = Z
	y = 1
	*B(p.Add(a, v(u(c))+16)) = b(y)
	if X != 0 {
		goto m
	}
	z = y
n:
	*I(p.Add(a, v(u(c))+32)) = z
	*I(p.Add(a, v(u(c))+236)) = f
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 4528, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(e+i(k[31]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = as
	*B(p.Add(a, v(u(c))+226)) = b(base.B2i32(f != 0))
	*I(p.Add(a, v(u(c))+144)) = 11001644
	*I(p.Add(a, v(u(c))+8)) = 11001544
	A = *I(p.Add(a, v(u(e))+v(k[32])))
	*I(p.Add(a, v(u(c))+204)) = A
	*I(p.Add(a, v(u(c))+24)) = A
	aa = Fn43648(m, 18376512, c+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto o
	}
	*I(p.Add(a, v(u(c))+8)) = 11011844
	K = *I(p.Add(a, v(u(c))+12))
	if K == 0 {
		goto d
	}
	ao = i(*B(p.Add(a, v(u(c))+16)))
	if ao&1 == 0 {
		goto d
	}
	Fn9058(m, K)
	a = m.M
d:
	if aa != 0 {
		goto b
	}
c:
	L = o - g
	if L != 0 {
		f = f + g
		o = L
		goto i
	}
	n = 0
a:
	m.G0 = c + 256
	return n
b:
	n = 1
	goto a
j:
	g = t
	goto k
l:
	D = *I(p.Add(a, u(d)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 1072, 4)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))))
	q = Fn44178(m, c+8, D, ae, f, g, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto e
	}
	ah = Fn43648(m, 18376512, q)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto p
	}
	if ah != 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 11011844
	al = 1
	*B(p.Add(a, v(u(d))+16)) = b(al)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if F == 0 {
		goto c
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if am&1 == 0 {
		goto c
	}
	Fn9058(m, F)
	a = m.M
	goto c
m:
	z = 2
	goto n
o:
	ac = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 11011844
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if C == 0 {
		goto f
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if ad&1 == 0 {
		goto f
	}
	Fn9058(m, C)
	a = m.M
f:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
e:
	return 0
p:
	aj = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 11011844
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if E == 0 {
		goto g
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if ak&1 == 0 {
		goto g
	}
	Fn9058(m, E)
	a = m.M
g:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto e
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 11011844
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if G == 0 {
		goto b
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if an&1 == 0 {
		goto b
	}
	Fn9058(m, G)
	a = m.M
	goto b
}
func Fn43900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, n, D, E, F, o, G, H, c, K, q, L, N, r, O i
	var s, t, P, w, Q, x, R, S, y, T, V, z, W, X, Y, Z i
	var aa, ab, ac, k, ad, ae, af, ag, ah, A, ai, e, aj, ak, al, am i
	var an, ao, ap, aq, ar, as, l, at, d, au, B, av, aw, ax, ay, az i
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, f, aL, aM, aN, aO i
	var aP, aQ, g, aR, aS, aT, aU, aV, h, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, a8, a9 j
	_, _, _, _, _, _, _, _, _, _ = R, Y, ab, au, aw, aA, aD, aH, aJ, a1
	C = m.G0
	b = C - 192
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	a3 = m.T0[E].(func(*base.Module, i) j)(m, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = a3
	o = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4)))
	c = m.T0[H].(func(*base.Module, i) i)(m, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if c != 0 {
		goto j
	}
	q = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	r = m.T0[N].(func(*base.Module, i) i)(m, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if r != 1 {
		goto k
	}
	*I(p.Add(a, v(u(l0))+24)) = 5
b:
	m.G0 = b + 192
	return base.B2i32(c == 0)
a:
	return 0
l:
	a1 = Fn43913(m, b+16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = c
	k = Fn9012(m, 16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = c
	*I(p.Add(a, u(k))) = 10998896
	*J(p.Add(a, v(u(k))+4)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = k
	A = Fn43897(m, l1, b+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(b))+20))
	if e == 0 {
		goto e
	}
	aj = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(-1))))
	if aj != 0 {
		goto e
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	m.T0[al].(func(*base.Module, i))(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn7929(m, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 20, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 40 {
		goto b
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	l = Fn8999(m, as, 11011604, 11011572, 128)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if d == 0 {
		goto n
	}
	au = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(1))))
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = 1
	*I(p.Add(a, v(u(b))+8)) = l
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 72, 8)))
	*J(p.Add(a, v(u(l0))+72)) = a6
	*I(p.Add(a, v(u(b))+12)) = d
	*J(p.Add(a, u(b))) = 0
	B = Fn9012(m, 112)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+20)) = d
	*I(p.Add(a, v(u(b))+16)) = l
	if d == 0 {
		goto o
	}
	aw = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(1))))
o:
	ax = Fn52736(m, B, b+16, 0, l0+84)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto p
	}
	f = *I(p.Add(a, v(u(b))+20))
	if f == 0 {
		goto f
	}
	aL = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(i(-1))))
	if aL != 0 {
		goto f
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 8, 4)))
	m.T0[aN].(func(*base.Module, i))(m, f)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn7929(m, f)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
f:
	Fn43830(m, l0+64, ax)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if g == 0 {
		goto h
	}
	aR = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if aR != 0 {
		goto h
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 8, 4)))
	m.T0[aT].(func(*base.Module, i))(m, g)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn7929(m, g)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
h:
	h = *I(p.Add(a, v(u(b))+4))
	if h == 0 {
		goto b
	}
	aW = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(i(-1))))
	if aW != 0 {
		goto b
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 8, 4)))
	m.T0[aY].(func(*base.Module, i))(m, h)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn7929(m, h)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
k:
	s = 16
	t = r + -1
	if u(s) < u(t) {
		w = 0
		goto q
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(t<<2)), 10999136, 4)))
	w = P
q:
	Fn43894(m, b+s, l0, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	x = b + 36
	R = Fn9639(m, x, 1537570, 23)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto i
	}
	y = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	z = m.T0[V].(func(*base.Module, i) i)(m, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto i
	}
	X = Fn9478(m, z)
	a = m.M
	Y = Fn9639(m, x, z, X)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		goto l
	}
i:
	aa = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = Fn43913(m, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
m:
	ae = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 40, 4)))
	m.T0[ag].(func(*base.Module, i))(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto a
d:
	aG = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aH = Fn43902(m, b+8)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn43903(m, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto a
c:
	aC = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	if aC == 0 {
		goto r
	}
	m.ExcPending = 1
	goto d
p:
	az = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aA = Fn43901(m, b+16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	Fn9018(m, B, 112)
	a = m.M
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto c
r:
	m.G0 = b
	aD = Fn9042(m, i(a8))
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto d
	}
	Fn9043(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto d
	}
	goto g
	goto g
}
func Fn44246(m *base.Module, l0 int32) int32 {
	a := m.M
	var ag, c, Q, ah, R, S, ai, s, aj, E, T, ak, U, V, al, am i
	var an, ao, W, ap, aq, ar, as, X, Y, F, w, at, au, Z, G, av i
	var aw, d, ax, ay, az, x, aA, aB, aC, aD, e, aE, t, aF, aG, aH i
	var y, aI, aJ, aK, aL, aM, aN, aa, aO, aP, aQ, aR, aS, ab, aT, aU i
	var aV, aW, aX, aY, f, aZ, a0, a1, z, a2, a3, ac, ad, A, ae, a4 i
	var af, K, a5, a6, g, a7, a8, a9, C, ba, bb, bc, bd, k, be, bf i
	var bg, bh, D, bi, bj, bk, bl, bm, L, bn, N, bo, O, bp, P i
	var n, bq, br, bs, o, bt, bu, l, bv, bw, q, bx, by, bz, r, bA j
	var bB, bC j
	_, _, _, _, _, _, _ = av, aA, aI, a2, a5, ba, bi
	ag = m.G0
	c = ag - 176
	m.G0 = c
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 324, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 444, 4)))
	if R == 64 {
		P = 0
		goto b
	}
	S = 0
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 160, 4)))
	s = ai + R*112
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	if aj == 0 {
		ac = S
		goto h
	}
	E = 16
	T = 0
j:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 52, 4)))
	U = ak + E
	V = -4
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(U+V)), 0, 2))))
	am = *I(p.Add(a, v(u(l0))+324))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 48, 4)))
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 2))))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(an+ao<<2+V)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 164, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, W)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto k
	}
	if al != ar {
		goto l
	}
	X = T + 1
	Y = *I(p.Add(a, v(u(s))+12))
	if u(Y) <= u(X) {
		ac = Y
		goto h
	}
	E = E + 24
	T = X
	goto j
b:
	m.G0 = c + 176
	return P
i:
	bo = i(*B(p.Add(a, v(u(c))+28)))
	if bo != 1 {
		P = N
		goto b
	}
	O = 0
	*I(p.Add(a, v(u(c))+24)) = O
	*B(p.Add(a, v(u(c))+28)) = b(O)
	bp = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, bp)
	a = m.M
	*I(p.Add(a, v(u(c))+16)) = O
	P = N
	goto b
a:
	bl = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if bm != 1 {
		goto m
	}
	L = 0
	*I(p.Add(a, v(u(c))+24)) = L
	*B(p.Add(a, v(u(c))+28)) = b(L)
	bn = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, bn)
	a = m.M
	*I(p.Add(a, v(u(c))+16)) = L
m:
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
k:
	return 0
h:
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(ad)
	*I(p.Add(a, v(u(c))+24)) = 128
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = ad
	*I(p.Add(a, v(u(c))+12)) = c + 29
	A = S
	ae = ac
n:
	if u(A) < u(ae) {
		goto o
	}
	a4 = *I(p.Add(a, v(u(c))+12))
	af = *I(p.Add(a, v(u(c))+16))
	K = l0 + 328
	a5 = Fn9813(m, K, 8)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	g = c + 160
	q = base.I64_extend_i32_u(af)
	if 250 < v(q) {
		goto p
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(q)
	C = 1
c:
	ba = Fn28764(m, K, g, g+C-(c+160))
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = Fn28764(m, K, a4, af)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	N = bc
	goto i
l:
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(F)
	*I(p.Add(a, v(u(c))+24)) = 128
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = F
	*I(p.Add(a, v(u(c))+12)) = c + 29
	w = F
q:
	at = *I(p.Add(a, v(u(s))+12))
	if u(w) < u(at) {
		goto r
	}
	au = *I(p.Add(a, v(u(c))+12))
	Z = *I(p.Add(a, v(u(c))+16))
	G = l0 + 328
	av = Fn9813(m, G, 9)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = c + 160
	n = base.I64_extend_i32_u(Z)
	if 250 < v(n) {
		goto s
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(n)
	x = 1
d:
	aA = Fn28764(m, G, d, d+x-(c+160))
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn28764(m, G, au, Z)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	N = aC
	goto i
r:
	e = c + 160
	aE = *I(p.Add(a, v(u(s))+52))
	t = aE + w*24
	bs = j(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 2))))
	o = bs + -1
	if 250 < v(o) {
		goto t
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(o)
	y = 1
e:
	aI = Fn28764(m, c+12, e, e+y-(c+160))
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = i(*H(p.Add(a, v(u(t))+12)))
	aL = *I(p.Add(a, v(u(l0))+324))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 48, 4)))
	aN = i(*H(p.Add(a, v(u(t))+16)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(aM+aN<<2+-4)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 164, 4)))
	aQ = m.T0[aP].(func(*base.Module, i) i)(m, aa)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == aK {
		l = 0
		goto u
	}
	aS = i(*H(p.Add(a, v(u(t))+12)))
	ab = *I(p.Add(a, u(t)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 308, 4)))
	aV = m.T0[aU].(func(*base.Module, i) i)(m, ab)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 88, 4)))
	aY = base.I32_div_u_s(aS, aX)
	l = base.I64_extend_i32_u(aY)
u:
	f = c + 160
	if 250 < v(l) {
		goto v
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(l)
	z = 1
f:
	a2 = Fn28764(m, c+12, f, f+z-(c+160))
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	w = w + 1
	goto q
s:
	if !(65535 < v(n)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 2))) = h(n)
		ax = 252
		*B(p.Add(a, u(d))) = b(ax)
		x = 3
		goto d
	}
	if !(16777215 < v(n)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(n)
		ay = 253
		*B(p.Add(a, u(d))) = b(ay)
		bq = j(v(n) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(bq)
		br = j(v(n) >> 8)
		*B(p.Add(a, v(u(d))+2)) = b(br)
		x = 4
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 8))) = n
	az = 254
	*B(p.Add(a, u(d))) = b(az)
	x = 9
	goto d
t:
	if !(65535 < v(o)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))) = h(o)
		aF = 252
		*B(p.Add(a, u(e))) = b(aF)
		y = 3
		goto e
	}
	if !(16777215 < v(o)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(o)
		aG = 253
		*B(p.Add(a, u(e))) = b(aG)
		bt = j(v(o) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))) = b(bt)
		bu = j(v(o) >> 8)
		*B(p.Add(a, v(u(e))+2)) = b(bu)
		y = 4
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 8))) = o
	aH = 254
	*B(p.Add(a, u(e))) = b(aH)
	y = 9
	goto e
v:
	if !(65535 < v(l)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 2))) = h(l)
		aZ = 252
		*B(p.Add(a, u(f))) = b(aZ)
		z = 3
		goto f
	}
	if !(16777215 < v(l)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))) = b(l)
		a0 = 253
		*B(p.Add(a, u(f))) = b(a0)
		bv = j(v(l) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))) = b(bv)
		bw = j(v(l) >> 8)
		*B(p.Add(a, v(u(f))+2)) = b(bw)
		z = 4
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 8))) = l
	a1 = 254
	*B(p.Add(a, u(f))) = b(a1)
	z = 9
	goto f
o:
	k = c + 160
	be = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 52, 4)))
	bz = j(*H(p.Add(a, base.MemoryEA(m, v(u(be+A*24)), 16, 2))))
	r = bz + -1
	if 250 < v(r) {
		goto w
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(r)
	D = 1
g:
	bi = Fn28764(m, c+12, k, k+D-(c+160))
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *I(p.Add(a, v(u(s))+12))
	A = A + 1
	ae = bk
	goto n
p:
	if !(65535 < v(q)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 2))) = h(q)
		a7 = 252
		*B(p.Add(a, u(g))) = b(a7)
		C = 3
		goto c
	}
	if !(16777215 < v(q)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))) = b(q)
		a8 = 253
		*B(p.Add(a, u(g))) = b(a8)
		bx = j(v(q) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))) = b(bx)
		by = j(v(q) >> 8)
		*B(p.Add(a, v(u(g))+2)) = b(by)
		C = 4
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 8))) = q
	a9 = 254
	*B(p.Add(a, u(g))) = b(a9)
	C = 9
	goto c
w:
	if !(65535 < v(r)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 2))) = h(r)
		bf = 252
		*B(p.Add(a, u(k))) = b(bf)
		D = 3
		goto g
	}
	if !(16777215 < v(r)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))) = b(r)
		bg = 253
		*B(p.Add(a, u(k))) = b(bg)
		bA = j(v(r) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(k)), 3, 1))) = b(bA)
		bB = j(v(r) >> 8)
		*B(p.Add(a, v(u(k))+2)) = b(bB)
		D = 4
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 8))) = r
	bh = 254
	*B(p.Add(a, u(k))) = b(bh)
	D = 9
	goto g
}
func Fn45127(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, b, P, Q, R, S, T, V, W, x, X, Y, Z, aa, h, f i
	var y, z, A, ab, ac, ad, ae, C, af, ag, d, ah, ai, l, D, aj i
	var n, E, c, F, o, ak, al, am, G, e, an, q, r, ao, ap, s i
	var t, aq, ar, as, at, au, av, aw, H, ax, ay, az, K, aA, aB, aC i
	var g, aD, w, aE, L, aF, aG, aH, aI, aJ, aK, aL i
	var N, aM, aN j
	_, _, _, _, _, _ = as, av, ay, aA, aD, aG
	O = m.G0
	b = O - 320
	m.G0 = b
	base.MemoryFill(m, b+80, i(0), i(240))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = 17711136
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4512, 4)))
	*I(p.Add(a, v(u(b))+72)) = P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6208, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6884, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 292, 4))) = R
	if l2 != 0 {
		goto h
	}
	S = *I(p.Add(a, v(u(l1))+v(k[33])))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+32)), 0, 4)))
	if T != 0 {
		goto i
	}
h:
	*I(p.Add(a, v(u(b))+84)) = 1
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6888, 4))) = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = 0
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = N
	*J(p.Add(a, v(u(b))+32)) = N
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 1))))
	if V != 1 {
		goto j
	}
	Fn45112(m, l0, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
j:
	x = *I(p.Add(a, v(u(l0))+4))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	if 0 < Y {
		h = 1
		goto d
	}
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if Z != 1 {
		h = 0
		goto d
	}
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	h = base.B2i32(aa == 0)
d:
	f = X
	y = x
k:
	if f == 0 {
		K = 0
		goto e
	}
	z = f + 8
	if h != 0 {
		goto l
	}
	A = Fn26320(m, 0, z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = A
	if A == 0 {
		goto b
	}
	Fn45121(m, b+32, b+28)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
m:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	if C == 0 {
		goto b
	}
	af = m.T0[C].(func(*base.Module, i) i)(m, b+72)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	d = Fn9626(m, b+12)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = 0
	D = Fn64572(m, ai, 65536, l, l)
	a = m.M
	if D == l {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 1
n:
	aj = *I(p.Add(a, u(d)))
	n = 0
	E = Fn64572(m, aj, 2, n, n)
	a = m.M
	if E == n {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 10207
o:
	c = 31
p:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[34]))), 0, 1))))
	if F == 47 {
		goto f
	}
	if F == 92 {
		goto f
	}
	c = c + -1
	goto p
q:
	if -1 < g {
		goto r
	}
	aL = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, aL)
	a = m.M
r:
	m.G0 = b + 320
	return K
a:
	aI = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if -1 < aJ {
		goto s
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	Fn9058(m, aK)
	a = m.M
s:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	return 0
e:
	aA = Fn45111(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, v(u(b))+44))
	g = *I(p.Add(a, v(u(b))+36))
	aD = base.B2i32(g < 0)
	if g < 0 {
		goto t
	}
	w = g
u:
	if w == 0 {
		goto v
	}
	aE = *I(p.Add(a, v(u(b))+40))
	if g < 0 {
		goto w
	}
	L = b + 40
x:
	Fn26329(m, 0, L, w)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
v:
	*I(p.Add(a, v(u(b))+16)) = 0
	*I(p.Add(a, v(u(b))+12)) = 18824
	aG = Fn26360(m, l1, b+12, 1, 8, b+72)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto q
y:
	ay = Fn9629(m, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	K = 1
	goto e
b:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	f = ax
	y = H
	goto k
l:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if ad == 0 {
		goto b
	}
	goto m
f:
	o = 0
	if c == 26 {
		goto z
	}
	if c != 16 {
		e = o
		goto c
	}
z:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[35]))), 0, 1))))
	if ak != 112 {
		e = o
		goto c
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[36]))), 0, 1))))
	if al != 108 {
		e = o
		goto c
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[37]))), 0, 1))))
	if am == 95 {
		goto A
	}
	G = 0
B:
	e = G
c:
	if e == 0 {
		goto g
	}
	an = *I(p.Add(a, u(d)))
	q = 0
	r = Fn64572(m, an, 512, q, q)
	a = m.M
	if r == q {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = e
	ao = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = ao
g:
	ap = *I(p.Add(a, u(d)))
	s = 0
	t = Fn64572(m, ap, 256, s, s)
	a = m.M
	if t == s {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 15
	*I(p.Add(a, u(t))) = 321850
C:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	*I(p.Add(a, u(b))) = ar
	as = Fn45122(m, d, 480270, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto D
	}
	goto y
A:
	G = 305676
	goto B
D:
	au = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	av = Fn9629(m, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto a
t:
	w = aC
	goto u
w:
	L = aE
	goto x
}
func Fn45463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, U, b, V, f, W, X, Y, Z, aa, c, ab, ac, n, G, ad i
	var o, H, d, K, q, ae, af, ag, L, e, ah, r, s, ai, aj, t i
	var N, g, O, w, P, x, ak, y, z, al, A, C, am, an, ao, ap i
	var aq, ar, as, h, at, au, av, aw, ax, Q, R, ay, az, aA, D, E i
	var F, S, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK i
	var T, aL, aM, aN, aO, aP, aQ, aR j
	_, _, _, _ = ao, ar, ay, aC
	l = 0
	T = 0
	U = m.G0
	b = U - 128
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4))) = l
	*J(p.Add(a, v(u(b))+64)) = T
	*I(p.Add(a, v(u(b))+108)) = l
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	f = Fn45500(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aL = *J(p.Add(a, v(u(l0))+48))
	*J(p.Add(a, v(u(b))+56)) = aL
	aM = *J(p.Add(a, v(u(l0))+56))
	*J(p.Add(a, v(u(b))+48)) = aM
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 1432, 8)))
	X = *I(p.Add(a, v(u(l0))+76))
	Y = *I(p.Add(a, v(u(l0))+8))
	aO = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, v(u(b))+24)) = aO
	aP = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+16)) = aP
	Z = Fn45044(m, X, f, b+24, b+16, Y, 2, b+124, b+64)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto g
	}
	c = Fn9626(m, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = 0
	G = Fn64572(m, ac, 65536, n, n)
	a = m.M
	if G == n {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 2
h:
	ad = *I(p.Add(a, u(c)))
	o = 0
	H = Fn64572(m, ad, 2, o, o)
	a = m.M
	if H == o {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 10405
i:
	d = 0
j:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[38]))), 0, 1))))
	if K == 47 {
		goto d
	}
	if K == 92 {
		goto d
	}
	d = d + -1
	goto j
k:
	aJ = *I(p.Add(a, v(u(b))+68))
	if -1 < aJ {
		goto l
	}
	aK = *I(p.Add(a, v(u(b))+72))
	Fn9058(m, aK)
	a = m.M
l:
	m.G0 = b + 128
	return F
a:
	aG = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	if -1 < aH {
		goto m
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	Fn9058(m, aI)
	a = m.M
m:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	return 0
b:
	S = *I(p.Add(a, v(u(l0))+76))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 1))))
	aC = Fn45046(m, S, f, D, b+64, E, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*J(p.Add(a, v(u(f))+1432)) = aN
	aE = *I(p.Add(a, v(u(l0))+76))
	Fn45501(m, aE, f)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto k
n:
	ay = Fn9629(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, v(u(b))+124))
	D = aA
	E = 1
	F = 4
	goto b
g:
	h = *I(p.Add(a, v(u(b))+124))
	at = Fn45456(m, l0, h)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto o
	}
	D = h
	E = 1
	F = 4
	goto b
d:
	q = 0
	if d != -18 {
		e = q
		goto c
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[39]))), 0, 1))))
	if ae != 112 {
		e = q
		goto c
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[40]))), 0, 1))))
	if af != 108 {
		e = q
		goto c
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[41]))), 0, 1))))
	if ag == 95 {
		goto p
	}
	L = 0
q:
	e = L
c:
	if e == 0 {
		goto e
	}
	ah = *I(p.Add(a, u(c)))
	r = 0
	s = Fn64572(m, ah, 512, r, r)
	a = m.M
	if s == r {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = e
	ai = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = ai
e:
	aj = *I(p.Add(a, u(c)))
	t = 0
	N = Fn64572(m, aj, 128, t, t)
	a = m.M
	if N == t {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 495
r:
	g = 34
s:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[42]))), 0, 1))))
	if O == 47 {
		goto f
	}
	if O == 92 {
		goto f
	}
	w = -1
	P = g + w
	if P != w {
		g = P
		goto s
	}
	x = w
t:
	ak = *I(p.Add(a, u(c)))
	y = 0
	z = Fn64572(m, ak, 64, y, y)
	a = m.M
	if z == y {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = 33 - x
	*I(p.Add(a, u(z))) = x + 515140
u:
	al = *I(p.Add(a, u(c)))
	A = 0
	C = Fn64572(m, al, 256, A, A)
	a = m.M
	if C == A {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = 13
	*I(p.Add(a, u(C))) = 255860
v:
	am = *I(p.Add(a, v(u(l0))+48))
	an = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(b))+4)) = an
	*I(p.Add(a, u(b))) = am
	ao = Fn9627(m, c, 10405, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto w
	}
	goto n
p:
	L = 305676
	goto q
w:
	aq = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = Fn9629(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
f:
	x = g
	goto t
o:
	av = *I(p.Add(a, v(u(l0))+76))
	aw = Fn45496(m, av, h, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Q = 1
	if aw == Q {
		goto x
	}
	R = Q
y:
	D = h
	E = 0
	F = R
	goto b
x:
	R = 2
	goto y
}
func Fn51966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, B, b, C, D, E, F, G, H, K, L, N, O, P, Q, R i
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var e, ai, aj, ak, al, am, an, ao, ap, h, aq, o, q, k, ar, r i
	var as, at, au, l, av, s, t, f, aw, w, ax, ay, az, n, aA, g i
	var aB, aC, aD, x, aE, y, aF, aG, aH, aI, aJ, aK, aL, c i
	var z, A j
	_ = aq
	d = 0
	B = m.G0
	b = B - 80
	m.G0 = b
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = d
	*I(p.Add(a, v(u(b))+52)) = d
	*I(p.Add(a, v(u(b))+48)) = l1
	*I(p.Add(a, v(u(b))+44)) = l0
	z = 0
	*J(p.Add(a, v(u(b))+68)) = z
	*J(p.Add(a, v(u(b))+60)) = z
	E = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(b))+56)) = E
	F = Fn51970(m, b+44, 11139360, 11139368)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		c = d
		goto b
	}
	H = Fn51970(m, b+44, 11139376, 11139384)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		c = d
		goto b
	}
	L = Fn51970(m, b+44, 11139392, 11139400)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		c = d
		goto b
	}
	O = Fn51970(m, b+44, 11139408, 11139416)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		c = d
		goto b
	}
	Q = Fn51970(m, b+44, 11139424, 11139432)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		c = d
		goto b
	}
	S = Fn51970(m, b+44, 11139440, 11139448)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		c = d
		goto b
	}
	U = Fn51970(m, b+44, 11139456, 11139464)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		c = d
		goto b
	}
	W = Fn51970(m, b+44, 11139472, 11139480)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		c = d
		goto b
	}
	Y = Fn51970(m, b+44, 11139488, 11139496)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		c = d
		goto b
	}
	aa = Fn51970(m, b+44, 11139504, 11139512)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		c = d
		goto b
	}
	ac = Fn51970(m, b+44, 11139520, 11139528)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		c = d
		goto b
	}
	ae = Fn51970(m, b+44, 11139536, 11139544)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		c = d
		goto b
	}
	ag = Fn51972(m, b+44, 14840796, 11139352)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		c = d
		goto b
	}
	e = 0
	*I(p.Add(a, v(u(b))+40)) = e
	*I(p.Add(a, v(u(b))+16)) = e
	*I(p.Add(a, v(u(b))+8)) = l0
	A = 0
	*J(p.Add(a, v(u(b))+32)) = A
	*J(p.Add(a, v(u(b))+24)) = A
	*I(p.Add(a, v(u(b))+12)) = l1
	ai = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(b))+20)) = ai
	aj = Fn51969(m, b+8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		c = e
		goto b
	}
	al = Fn51976(m, b+44, 11139352)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = al
	an = Fn24365(m, b+20, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		c = e
		goto b
	}
	ap = *I(p.Add(a, v(u(l1))+1024))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	aq = base.B2i32(h == 97)
	if h == 97 {
		goto f
	}
	o = 8
g:
	*I(p.Add(a, v(u(b))+4)) = o
	if h == 97 {
		goto h
	}
	q = 849189
i:
	*I(p.Add(a, u(b))) = q
	k = Fn51974(m, b+8, 11139400, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(b))+36))
	if r != 0 {
		goto j
	}
	*I(p.Add(a, v(u(b))+36)) = k
	s = k
k:
	if l2 == 0 {
		g = s
		goto d
	}
	t = 0
	f = Fn51973(m, b+8, 11139384, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if f == 0 {
		c = t
		goto b
	}
	w = *I(p.Add(a, v(u(b))+36))
	if w != 0 {
		goto l
	}
	*I(p.Add(a, v(u(b))+36)) = f
	g = f
d:
	if l3 == 0 {
		goto c
	}
	if g != 0 {
		goto m
	}
	*I(p.Add(a, v(u(b))+36)) = l3
c:
	y = 0
	aF = Fn51975(m, b+8, 11139368)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		c = y
		goto b
	}
	aH = Fn51975(m, b+8, 11139384)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		c = y
		goto b
	}
	aJ = Fn51977(m, b+8)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4))) = D
	c = aJ
b:
	m.G0 = b + 80
	return c
a:
	return 0
f:
	o = 9
	goto g
h:
	q = 921903
	goto i
e:
	c = 0
	goto b
j:
	as = *I(p.Add(a, v(u(b))+12))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 12, 4)))
	au = *I(p.Add(a, v(u(b))+8))
	l = Fn24362(m, at, au, r, k)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+36)) = l
	if l == 0 {
		goto e
	}
	s = l
	goto k
l:
	ax = *I(p.Add(a, v(u(b))+12))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 12, 4)))
	az = *I(p.Add(a, v(u(b))+8))
	n = Fn24362(m, ay, az, w, f)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+36)) = n
	if n == 0 {
		c = t
		goto b
	}
	g = n
	goto d
m:
	aB = *I(p.Add(a, v(u(b))+12))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 4)))
	aD = *I(p.Add(a, v(u(b))+8))
	x = Fn24362(m, aC, aD, g, l3)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+36)) = x
	if x == 0 {
		goto e
	}
	goto c
	goto c
}
func Fn52558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aB, c, aC, k, l, C, e, aD, s, n, W, D, X, Y, E, aE i
	var aF, aG, Z, aa, ab, ac, ad, F, G, H, aH, ae, f, aI, t, o i
	var af, K, ag, ah, L, aJ, aK, aL, ai, aj, ak, g, al, q, aM, w i
	var am, aN, aO, an, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, h, a4, x, r, ao, N, ap, aq, O, a5, a6, a7, ar i
	var as, at, a8, a9, ba, bb, bc, bd, be, bf, bg, bh i
	var P, y, au, av, bi, z, bj, Q, aw, ax, bk, d, ay, R, T, bl j
	var bm, bn, az, aA, bo, U, bp, V, A j
	_, _ = aN, aU
	aB = m.G0
	c = aB - 64
	m.G0 = c
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = 0
	P = base.I64_extend_i32_u(l3)
	*J(p.Add(a, v(u(c))+48)) = P
	*J(p.Add(a, v(u(c))+40)) = P
	*I(p.Add(a, v(u(c))+36)) = l2
	*I(p.Add(a, v(u(c))+32)) = l2
	if aC != 41 {
		goto j
	}
	k = l2
	l = l2
	y = P
k:
	C = l - k
	if u(l) < u(k) {
		F = k
		G = l
		H = C
		Q = y
		goto b
	}
	if y == base.I64_extend_i32_s(C) {
		F = k
		G = l
		H = C
		Q = y
		goto b
	}
	e = c + 32
	aD = m.G0
	s = aD - 16
	m.G0 = s
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	W = *I(p.Add(a, u(e)))
	if u(n) < u(W) {
		goto l
	}
	au = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	av = base.I64_extend_i32_s(n - W)
	if au != av {
		goto m
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = 163899
	z = 0
d:
	m.G0 = s + 16
	aE = *I(p.Add(a, v(u(c))+56))
	if aE == 0 {
		goto n
	}
	aF = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(aF)
	aG = *I(p.Add(a, v(u(c))+48))
	Z = *I(p.Add(a, v(u(c))+36))
	aa = *I(p.Add(a, v(u(c))+32))
	if u(Z) < u(aa) {
		goto o
	}
	ab = Z - aa
p:
	*I(p.Add(a, u(l0))) = ab
a:
	m.G0 = c + 64
	return
j:
	bh = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(bh)
	*I(p.Add(a, u(l0))) = 0
	goto a
q:
	f = c + 32
	aI = m.G0
	t = aI - 16
	m.G0 = t
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	af = *I(p.Add(a, u(f)))
	if u(o) < u(af) {
		goto r
	}
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	ax = base.I64_extend_i32_s(o - af)
	if aw != ax {
		goto s
	}
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = 163899
	d = 0
e:
	m.G0 = t + 16
	aJ = *I(p.Add(a, v(u(c))+56))
	if aJ == 0 {
		goto t
	}
	aK = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(aK)
	aL = *I(p.Add(a, v(u(c))+48))
	ai = *I(p.Add(a, v(u(c))+36))
	aj = *I(p.Add(a, v(u(c))+32))
	if u(ai) < u(aj) {
		goto u
	}
	ak = ai - aj
v:
	*I(p.Add(a, u(l0))) = ak
	goto a
b:
	aH = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(aH)
	if u(G) < u(F) {
		goto w
	}
	ae = H
x:
	*I(p.Add(a, u(l0))) = ae
	goto a
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = n
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if D == 253 {
		goto y
	}
	X = 9
z:
	if D == 252 {
		goto A
	}
	Y = X
B:
	if u(D) < 252 {
		goto C
	}
	E = Y
D:
	if !(v(base.I64_extend_i32_u(E)) <= v(au-av)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = 163899
		z = 0
		goto d
	}
	bi = Fn52249(m, s+12)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = n + E
	z = bi
	goto d
y:
	X = 4
	goto z
A:
	Y = 3
	goto B
C:
	E = 1
	goto D
n:
	if z != 0 {
		goto q
	}
	ac = *I(p.Add(a, v(u(c))+36))
	ad = *I(p.Add(a, v(u(c))+32))
	bj = *J(p.Add(a, v(u(c))+48))
	F = ad
	G = ac
	H = ac - ad
	Q = bj
	goto b
o:
	ab = aG
	goto p
w:
	ae = base.I32_wrap_i64(Q)
	goto x
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4))) = o
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if K == 253 {
		goto E
	}
	ag = 9
F:
	if K == 252 {
		goto G
	}
	ah = ag
H:
	if u(K) < 252 {
		goto I
	}
	L = ah
J:
	if !(v(base.I64_extend_i32_u(L)) <= v(aw-ax)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = 163899
		d = 0
		goto e
	}
	bk = Fn52249(m, t+12)
	a = m.M
	*I(p.Add(a, v(u(f))+4)) = o + L
	d = bk
	goto e
E:
	ag = 4
	goto F
G:
	ah = 3
	goto H
I:
	L = 1
	goto J
t:
	ay = z + -1
	if 1 < v(ay) {
		goto K
	}
	switch base.I32_wrap_i64(ay) {
	default:
	case 1:
		goto L
	}
	g = *I(p.Add(a, v(u(c))+36))
	al = base.I32_wrap_i64(d)
	q = Fn9782(m, c+20, g, al)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto f
	}
	R = *J(p.Add(a, v(u(c))+48))
	w = *I(p.Add(a, v(u(c))+32))
	am = g - w
	aN = base.B2i32(u(g) < u(w))
	if u(g) < u(w) {
		goto M
	}
	T = R - base.I64_extend_i32_s(am)
N:
	if v(d) <= v(T) {
		goto O
	}
	aO = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(aO)
	if u(g) < u(w) {
		goto P
	}
	an = am
Q:
	*I(p.Add(a, u(l0))) = an
	*I(p.Add(a, v(u(c))+56)) = 163862
g:
	bc = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < bc {
		goto R
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	be = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, bd, be&2147483647)
	a = m.M
R:
	if v(T) < v(d) {
		goto a
	}
	A = R
c:
	bf = *I(p.Add(a, v(u(c))+32))
	bg = *I(p.Add(a, v(u(c))+36))
	k = bf
	l = bg
	y = A
	goto k
u:
	ak = aL
	goto v
S:
	a9 = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < a9 {
		goto g
	}
	ba = *I(p.Add(a, v(u(c))+8))
	bb = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, ba, bb&2147483647)
	a = m.M
	goto g
K:
	V = *J(p.Add(a, v(u(c))+48))
	if v(d) < v(V) {
		goto T
	}
	*I(p.Add(a, v(u(c))+56)) = 163862
	A = V
	goto c
L:
	h = c + 32
	a4 = m.G0
	x = a4 - 16
	m.G0 = x
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	ao = *I(p.Add(a, u(h)))
	if u(r) < u(ao) {
		goto U
	}
	az = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	aA = base.I64_extend_i32_s(r - ao)
	if az != aA {
		goto V
	}
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4))) = 163899
	U = 0
h:
	m.G0 = x + 16
	a5 = *I(p.Add(a, v(u(c))+56))
	if a5 == 0 {
		goto W
	}
	a6 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(a6)
	a7 = *I(p.Add(a, v(u(c))+48))
	ar = *I(p.Add(a, v(u(c))+36))
	as = *I(p.Add(a, v(u(c))+32))
	if u(ar) < u(as) {
		goto X
	}
	at = ar - as
Y:
	*I(p.Add(a, u(l0))) = at
	goto a
f:
	return
O:
	*I(p.Add(a, v(u(c))+36)) = g + al
	aP = i(*S(p.Add(a, v(u(c))+31)))
	if aP < 0 {
		goto Z
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = aQ
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = bl
aa:
	aU = Fn9696(m, l4+92, c+8)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto ab
	}
	goto S
M:
	T = 0
	goto N
P:
	an = base.I32_wrap_i64(R)
	goto Q
i:
	a0 = i(m.ExcTag)
	bn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < a1 {
		goto ac
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	a3 = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, a2, a3&2147483647)
	a = m.M
ac:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bn)
		m.ExcPending = 1
	}
	goto f
Z:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aS = *I(p.Add(a, v(u(c))+24))
	Fn7948(m, c+8, aR, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto i
	}
	goto aa
ab:
	aW = i(m.ExcTag)
	bm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < aX {
		goto ad
	}
	aY = *I(p.Add(a, v(u(c))+8))
	aZ = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aY, aZ&2147483647)
	a = m.M
ad:
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(bm)
		m.ExcPending = 1
	}
	goto i
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = r
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if N == 253 {
		goto ae
	}
	ap = 9
af:
	if N == 252 {
		goto ag
	}
	aq = ap
ah:
	if u(N) < 252 {
		goto ai
	}
	O = aq
aj:
	if !(v(base.I64_extend_i32_u(O)) <= v(az-aA)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4))) = 163899
		U = 0
		goto h
	}
	bo = Fn52249(m, x+12)
	a = m.M
	*I(p.Add(a, v(u(h))+4)) = r + O
	U = bo
	goto h
ae:
	ap = 4
	goto af
ag:
	aq = 3
	goto ah
ai:
	O = 1
	goto aj
W:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 104, 8))) = U
	bp = *J(p.Add(a, v(u(c))+48))
	A = bp
	goto c
X:
	at = a7
	goto Y
T:
	a8 = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(c))+36)) = a8 + base.I32_wrap_i64(d)
	A = V
	goto c
}
func Fn52867(m *base.Module, l0 int32) {
	a := m.M
	var A, b, B, c, g, C, D, E, F, G, H, K, L, N, O, q i
	var r, P, Q, s, R, S, T, n, U, V, W, X, Y, o, Z, t i
	var aa, h, ab, d, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, k, ay, e, az, aA, aB i
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, l i
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, w, a2, a3, a4 i
	var a5, a6, x, a7, a8, a9, ba, bb, y, bc, bd, be, z, f j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = D, G, ac, ae, ag, aj, al, an, aq, as, az, aC, aE, aH, aJ, aM
	_, _, _, _, _, _ = aP, aS, aV, aX, aZ, a6
	A = m.G0
	b = A - 160
	m.G0 = b
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 172, 4)))
	if c != 0 {
		goto e
	}
	g = Fn52838(m, b+8, 3, 12377)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150376
	D = Fn9639(m, g+4, 405829, 43)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto f
	}
	aZ = Fn59015(m, g)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	z = 0
	a1 = *I(p.Add(a, base.MemoryEA(m, 0, 18514680, 4)))
	if 3 < u(a1) {
		f = z
		goto d
	}
	w = 0
	Fn52178(m, 1467, w, w)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	f = z
d:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 4, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a4)), 288, 8))) = f
	m.G0 = b + 160
	return
e:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 364, 4)))
	a6 = m.T0[L].(func(*base.Module, i) j)(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18514680, 4)))
	if 3 < u(O) {
		f = 0
		goto d
	}
	q = *I(p.Add(a, v(u(l0))+8))
	if q == 0 {
		goto g
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	if r != 0 {
		s = r
		goto h
	}
g:
	P = m.G1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+384)), 0, 4)))
	s = Q
h:
	Fn52817(m, l0, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	x = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 288, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = x
	if x != 0 {
		goto i
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	U = *I(p.Add(a, v(u(l0))+8))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 448, 4)))
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 640, 4)))
	o = m.T0[Y].(func(*base.Module, i, i) i)(m, l0, W)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	t = Fn58374(m, o, n, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	a7 = *J(p.Add(a, u(b)))
	if a7 == 0 {
		goto j
	}
	h = Fn52838(m, b+8, 2, 12378)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150336
	d = h + 4
	ac = Fn9639(m, d, 1536587, 28)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	a8 = *J(p.Add(a, u(b)))
	ae = Fn8127(m, d, a8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = Fn9639(m, d, 1523956, 11)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	aj = Fn54262(m, d, ai+20)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	al = Fn9639(m, d, 770729, 29)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = Fn9639(m, d, 1283086, 18)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	as = Fn59015(m, h)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
j:
	if t == 1500 {
		goto k
	}
	if t != 10 {
		goto l
	}
i:
	au = *I(p.Add(a, u(c)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 364, 4)))
	ba = m.T0[av].(func(*base.Module, i) j)(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bb = *J(p.Add(a, u(b)))
	y = 1
	bc = Fn52810(m, bb, y, y, 0, ba)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		f = bc
		goto d
	}
a:
	return
f:
	F = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	G = Fn59015(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto a
m:
	aP = Fn59015(m, k)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	l = Fn52838(m, b+8, 3, 12380)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 11150376
	aS = Fn9639(m, l+4, 1288052, 122)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto n
	}
	aX = Fn59015(m, l)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	f = 0
	goto d
l:
	Fn58989(m, 0, 518332, 7411)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	k = Fn52838(m, b+8, 1, 12379)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 11150416
	e = k + 4
	az = Fn9639(m, e, 1517325, 86)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	aB = Fn9478(m, n)
	a = m.M
	aC = Fn9639(m, e, n, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	aE = Fn9639(m, e, 1525033, 21)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	aH = Fn54262(m, e, aG+20)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	aJ = Fn9639(m, e, 1215088, 99)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	goto m
b:
	ap = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = Fn59015(m, h)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto a
c:
	aL = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aM = Fn59015(m, k)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto a
n:
	aU = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aV = Fn59015(m, l)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto a
}
func Fn53195(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, l, f, n, b, o, L, q, N, O, P, Q, R, S, r, s i
	var g, t, T, w, U, x, y, W, X, Y, Z, aa, z, A, h, C i
	var ab, D, ac, ad, ae, af, ag, ah, c, ai, aj, ak, al, am, an, d i
	var ao, ap, E, F, aq, ar, e, G, H j
	_, _, _ = S, aa, ag
	K = m.G0
	l = 16
	f = K - l
	m.G0 = f
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if n&l != 0 {
		goto e
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	switch l1 + -1 {
	default:
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	}
	if 337 <= u(b) {
		goto i
	}
	o = i(u(b)>>3) & 536870908
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 18427020, 4)))
	*I(p.Add(a, v(u(o))+v(k[43]))) = i(j(L) | j(i(1)<<(uint(b)%32)))
	q = b * 96
	d = q + i(k[44])
	N = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 18427160, 4)))
	if N != 0 {
		goto c
	}
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
	if ao != 0 {
		goto c
	}
	ap = *J(p.Add(a, v(u(d))+32))
	if ap != 0 {
		goto c
	}
	E = 9223372036854775807
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8))) = E
	*J(p.Add(a, v(u(d))+40)) = E
	F = j(-9223372036854775807 - 1)
	*J(p.Add(a, v(u(d))+56)) = F
	*J(p.Add(a, v(u(d))+32)) = F
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4))) = 1
	aq = Fn7920(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*J(p.Add(a, u(d))) = aq
	P = i(*B(p.Add(a, v(u(l0))+12)))
	if P&2 == 0 {
		goto j
	}
	Fn58485(m, b, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
j:
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18427056, 4)))
	if -1 < R {
		goto b
	}
	S = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18515232, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18515236, 4)))
	if r == s {
		goto b
	}
	g = r
k:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if t == 0 {
		goto l
	}
	Fn58661(m, t+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
l:
	w = g + 4
	if w != s {
		g = w
		goto k
	}
b:
	m.G0 = f + 16
	return
m:
	Fn12960(m, 424110)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn12960(m, 424144)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn12960(m, 424179)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1451766, 518332, 21080)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 18515248, 4)))
	Fn58663(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
h:
	if 337 <= u(b) {
		goto m
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(b)>>3)&536870908)), 18427020, 4)))
	if i(u(ad)>>(uint(b)%32))&1 == 0 {
		goto o
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b*24)), 14862384, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = ae
	af = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	ag = Fn9386(m, af, 9326981, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto d
g:
	Fn58486(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if b == 319 {
		goto d
	}
	goto b
f:
	if n&2 == 0 {
		goto p
	}
	Fn58485(m, b, 2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
p:
	if 337 <= u(b) {
		goto n
	}
	x = b * 96
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 18427160, 4))) = 2
	y = i(u(b)>>3) & 536870908
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 18427020, 4)))
	*I(p.Add(a, v(u(y))+v(k[43]))) = W & base.I32_rotl(i(-2), b)
	ar = Fn7920(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*J(p.Add(a, v(u(x))+v(k[45]))) = ar
	Y = 0
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 18427056, 4)))
	if Z < Y {
		goto b
	}
	aa = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18515232, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18515236, 4)))
	if z == A {
		goto b
	}
	h = z
q:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if C == 0 {
		goto r
	}
	Fn58662(m, C+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
r:
	D = h + 4
	if D != A {
		h = D
		goto q
	}
	goto b
a:
	return
o:
	c = b * 96
	e = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, c, i(18427096), 8))), v(e))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 18427152, 8))) = e
	G = 9223372036854775807
	*J(p.Add(a, v(u(c))+v(k[46]))) = G
	H = j(-9223372036854775807 - 1)
	*J(p.Add(a, v(u(c))+v(k[47]))) = H
	*J(p.Add(a, v(u(c))+v(k[48]))) = e
	*J(p.Add(a, v(u(c))+v(k[49]))) = G
	*J(p.Add(a, v(u(c))+v(k[50]))) = H
	*J(p.Add(a, v(u(c))+v(k[44]))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[45]))), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[51]))), 0, 8))) = e
	goto d
}
func Fn54487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, c, A, aB, aC, aD, l, aE, e, aF, aG, C, aH, aI, aJ, D i
	var t, aK, w, n, aL, aM, E, aN, F, aO, aP, aQ, o, q, G, d i
	var K, f, aR, L, N, O, aS, r, aT, x, P, aU, aV, Q, aW, aX i
	var aY, aZ, g, R, T, a0, a1, a2, a3, s, a4, a5, a6, V, W, X i
	var a7, Y, Z, aa, a8, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, a9 i
	var al, ba, bb, am, an, ao, bc, bd, ap, aq, ar, as, at, au, be, bf i
	var av, aw, ax, ay, y, z, az i
	var bg, bh j
	_, _, _ = aH, aR, a6
	aA = m.G0
	c = aA - 48
	m.G0 = c
	if l1 != -1 {
		goto e
	}
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = A
	az = A
f:
	m.G0 = c + 48
	return az
e:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aC = 0
	aD = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l1
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	*I(p.Add(a, v(u(c))+24)) = aE
	e = aB & (aC - aD)
	aF = *I(p.Add(a, v(u(l))+20))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 48, 4)))
	C = i(u(aG)>>1) & 15
	if C != 0 {
		goto g
	}
	bg = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, v(u(c))+16)) = bg
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 4695
	*I(p.Add(a, v(u(c))+32)) = 507366
	bh = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+8)) = bh
	w = 0
	n = Fn53750(m, c+24, c+16, 2, w, w, c+8, l3, w)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 42, 1))))
	if aM < 0 {
		goto i
	}
	E = -125
j:
	aN = i(*B(p.Add(a, v(u(e))+40)))
	F = 8
	aO = i(*B(p.Add(a, v(u(e))+41)))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 46, 1))))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 47, 1))))
	o = E + (aN<<(uint(F)%32) | aO) - (aP<<(uint(F)%32) | aQ)
	q = 0
	G = *I(p.Add(a, k[52]))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 184, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 42, 1))))
	f = base.I32_extend8_s(K)
	aR = base.B2i32(f < q)
	if f < q {
		goto k
	}
	L = -137
l:
	N = G + L
	if f < q {
		goto m
	}
	O = -125
n:
	aS = i(*B(p.Add(a, v(u(d))+40)))
	r = 8
	aT = i(*B(p.Add(a, v(u(d))+41)))
	x = aS<<(uint(r)%32) | aT
	P = O + x
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 46, 1))))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	Q = aU<<(uint(r)%32) | aV
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 54, 1))))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 55, 1))))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 54, 1))))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 55, 1))))
	g = aY<<(uint(r)%32) | aZ
	R = N - (P - Q + i(u((aW<<(uint(r)%32)|aX+g)<<1+3)>>2))
	if u(N) < u(R) {
		goto o
	}
	T = R
p:
	if u(T) < u(o) {
		goto a
	}
	a0 = i(*B(p.Add(a, v(u(c))+22)))
	if a0&2 == 0 {
		goto c
	}
	a1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 2))))
	if a1 != 0 {
		goto c
	}
	a2 = 0
	a3 = m.G0
	s = a3 - 16
	a4 = *I(p.Add(a, k[53]))
	if a4 != 0 {
		goto q
	}
	aa = 14870640
r:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if u(a8) <= u(P+o+(a2-Q)) {
		goto a
	}
c:
	ab = K << 8
	ac = i(*B(p.Add(a, v(u(d))+43)))
	if -1 < f {
		goto s
	}
	ad = x + -120
	ae = ab&32512 + g + ac
	af = -132
t:
	ag = 1
	ah = af + G
	ai = ah - (i(u(ae<<(uint(ag)%32)+-1)>>2) + ad)
	if u(ah) < u(ai) {
		goto u
	}
	aj = ai
v:
	if u(o) <= u(aj) {
		y = ag
		z = n
		goto d
	}
	ak = 0
	a9 = *I(p.Add(a, k[54]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = ak
	*J(p.Add(a, v(u(c))+32)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = n
	if f < ak {
		goto w
	}
	al = 101
x:
	*I(p.Add(a, v(u(c))+36)) = d + al
	ba = Fn54463(m, 0, a9, c+32, l, l3)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if ba == 0 {
		goto a
	}
	am = i(*S(p.Add(a, v(u(d))+42)))
	an = 8
	ao = am & 255 << (uint(an) % 32)
	bc = i(*B(p.Add(a, v(u(d))+40)))
	bd = i(*B(p.Add(a, v(u(d))+41)))
	ap = bc<<(uint(an)%32) | bd
	aq = i(*B(p.Add(a, v(u(d))+43)))
	if -1 < am {
		goto y
	}
	ar = ao&32512 + g + aq
	as = ap + -120
	at = -132
z:
	au = 1
	be = 0
	bf = *I(p.Add(a, k[52]))
	av = bf + at
	aw = av - (i(u(ar<<(uint(au)%32)+-1)>>2) + as)
	if u(av) < u(aw) {
		goto A
	}
	ax = aw
B:
	if u(o) <= u(ax) {
		y = au
		z = n
		goto d
	}
a:
	ay = 0
	y = ay
	z = ay
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = z
	az = y
	goto f
g:
	*I(p.Add(a, v(u(c))+16)) = i(512) << (uint(C) % 32) & 130048
	aH = 0
	aI = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	D = (aI | aJ<<16) & 131071
	if D != 0 {
		goto C
	}
	t = 147456
D:
	*H(p.Add(a, v(u(c))+20)) = h(t)
	aK = i(u(t) >> 16)
	*B(p.Add(a, v(u(c))+22)) = b(aK)
	goto h
C:
	t = D | 131072
	goto D
b:
	return 0
i:
	E = -120
	goto j
k:
	L = -132
	goto l
m:
	O = -120
	goto n
o:
	T = q
	goto p
q:
	a5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(452), 4)))))
	a6 = 0
	V = *I(p.Add(a, k[52]))
	W = V - a5
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = W
	X = 100
	a7 = *I(p.Add(a, k[55]))
	Y = base.I32_div_u_s(V*(X-a7), X)
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = Y
	if u(W) < u(Y) {
		goto E
	}
	Z = s + 8
F:
	aa = Z
	goto r
E:
	Z = s + 12
	goto F
s:
	ad = x + -125
	ae = ab | ac + g
	af = -137
	goto t
u:
	aj = 0
	goto v
w:
	al = 99
	goto x
y:
	ar = ao | aq + g
	as = ap + -125
	at = -137
	goto z
A:
	ax = be
	goto B
}
func Fn54786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ab, c, f, z, ac, ad, A, ae, af, ag, C, D, d, g, k, ah i
	var ai, aj, l, ak, E, F, al, G, r, am, s, an, ao, ap, aq, ar i
	var as, at, K, L, N, O, au, av, aw, ax, ay, P, az, aA, aB, Q i
	var t, aC, R, aD, S, aE, aF, aG, aH, aI, aJ, aK, aL, T, n, w i
	var x, aM, aN, aO, aP, aQ, aR, aS, aT i
	var y, e, U, V, W, X, Y, Z, aa, aU, o, q, aV j
	_, _, _, _, _ = ao, aq, as, az, aS
	ab = m.G0
	c = ab - 208
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	ac = *I(p.Add(a, u(l1)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 336, 4)))
	Fn54773(m, c+8)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))) = b(af)
	if f == 0 {
		goto f
	}
	if z != 0 {
		goto g
	}
	q = 0
h:
	aM = *I(p.Add(a, u(l1)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	Fn54782(m, f, aM, q, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn54774(m, c+8)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 308, 4)))
	*I(p.Add(a, v(u(f))+308)) = aQ + 1
	aV = *J(p.Add(a, v(u(f))+280))
	if v(q) < v(aV) {
		goto i
	}
	*J(p.Add(a, v(u(f))+280)) = q + 1
i:
	m.G0 = c + 208
	return 1
a:
	return 0
j:
	aS = Fn59017(m, s)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn58989(m, 774251, 505868, 6215)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	C = c + 52
	D = 0
	d = z
	y = 0
	g = D
	k = D
l:
	if k != 0 {
		goto m
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 1))))
	if ah != 6 {
		goto k
	}
	ai = *I(p.Add(a, v(u(d))+12))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	U = 56
	V = 65280
	W = 40
	X = 16711680
	Y = 24
	Z = 4278190080
	aa = 8
	aj = *I(p.Add(a, v(u(d))+8))
	n = aj
	o = e<<(uint(U)%64) | e&V<<(uint(W)%64) | (e&X<<(uint(Y)%64) | e&Z<<(uint(aa)%64)) | (j(v(e)>>(uint(aa)%64))&Z | j(v(e)>>(uint(Y)%64))&X | (j(v(e)>>(uint(W)%64))&V | j(v(e)>>(uint(U)%64))))
	w = g
	x = 1
b:
	if n != 0 {
		d = n
		y = o
		g = w
		k = x
		goto l
	}
	q = o
	goto h
f:
	Fn58989(m, 422805, 505868, 6204)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if l == -1 {
		ak = *I(p.Add(a, v(u(d))+8))
		n = ak
		o = y
		w = g
		x = k
		goto b
	}
	E = *I(p.Add(a, u(l1)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	if F != 0 {
		L = E
		N = F
		goto c
	}
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 26, 2))))
	G = al & 32767
	r = Fn52007(m, G, 16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if r != 0 {
		goto n
	}
	s = Fn52838(m, c+48, 1, 12286)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 11200404
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4))) = 295
	*I(p.Add(a, v(u(c))+200)) = 505868
	ao = Fn9639(m, C, 1516771, 33)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto d
	}
	aq = Fn8119(m, C, G)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	goto j
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = N
	O = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 340, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(au)
	av = i(*B(p.Add(a, v(u(d))+16)))
	if av != 1 {
		goto o
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 264, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 48, 4)))
	P = i(u(ay)>>1) & 15
	if P != 0 {
		goto p
	}
	aU = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = aU
q:
	S = 0
	aE = *I(p.Add(a, v(u(d))+12))
	aF = *I(p.Add(a, v(u(c))+28))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 12, 4)))
	aH = Fn56659(m, S, O, c+12, S, aE, c+48, l, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = aH
r:
	if k != 1 {
		goto s
	}
	Fn54776(m, c+8, 0, A)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
e:
	T = *I(p.Add(a, v(u(d))+8))
	n = T
	o = y
	w = l + g + base.B2i32(T != 0)
	x = k + 1
	goto b
n:
	K = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 20, 4))) = r
	L = K
	N = r
	goto c
d:
	m.ExcPending = 0
	m.G0 = c
	as = Fn59017(m, s)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*I(p.Add(a, v(u(c))+12)) = l
	aJ = *I(p.Add(a, v(u(d))+12))
	*I(p.Add(a, v(u(c))+8)) = aJ
	goto r
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = i(512) << (uint(P) % 32) & 130048
	az = 0
	aA = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	aB = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	Q = (aA | aB<<16) & 131071
	if Q != 0 {
		goto t
	}
	t = 147456
u:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 2))) = h(t)
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 54, 1))))
	R = 16
	aD = i(u(aC<<(uint(R)%32)&16515072|t) >> (uint(R) % 32))
	*B(p.Add(a, v(u(c))+54)) = b(aD)
	goto q
t:
	t = Q | 131072
	goto u
s:
	Fn54777(m, c+8, g, 0, A)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn56171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var an, b, D, E, ao, j, e, ap, F, G, l, aq, J, K, ar, as i
	var at, au, av, aw, L, ax, N, n, ay, O, P, az, Q, aA, f, aB i
	var o, g, R, S, aC, aD, aE, q, T, U, aF, d, V, W, aG, aH i
	var aI, aJ, X, aK, aL, Y, Z, aM, aa, r, aN, ab, ac, ad, s, t i
	var aO, ae, aP, h, w, aQ, af, x, ag, ah, aR, aS, aT, aU, aV, aW i
	var ai, aX, aY, aZ, aj, a0, ak, y, al, z, A, a1, C, am, a2, c i
	an = m.G0
	b = an - 48
	m.G0 = b
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if E == 0 {
		goto g
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = D
	e = E
i:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 102, 1))))
	if ap&32 == 0 {
		goto c
	}
	F = ao + 112
j:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if l == 0 {
		goto k
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 72, 4)))
	if aq != e {
		F = G
		goto j
	}
	J = *I(p.Add(a, v(u(l))+4))
	K = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ar = *I(p.Add(a, v(u(e))+40))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 112, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 32, 4)))
	au = m.T0[at].(func(*base.Module, i, i, i) i)(m, K, ar, 967292)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au != 0 {
		goto d
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 372, 4)))
	if L == 0 {
		goto d
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
	N = L
	n = ax + 4
l:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if ay&128 != 0 {
		goto m
	}
	O = N + -1
	if O == 0 {
		goto d
	}
	N = O
	n = n + 112
	goto l
a:
	m.G0 = b + 48
	return c
e:
	c = 0
	goto a
k:
	Fn58989(m, 0, 508076, 751)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	r = 1
	if l4 == 0 {
		c = r
		goto a
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 196, 4)))
	if aN == 0 {
		c = r
		goto a
	}
	ab = *I(p.Add(a, v(u(l1))+48))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if ac == 0 {
		c = r
		goto a
	}
	ad = l3 + 192
	s = ac
	t = ab
n:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 102, 1))))
	if aO&32 == 0 {
		goto f
	}
	ae = *I(p.Add(a, v(u(l3))+188))
	if ae == ad {
		goto f
	}
	aP = *I(p.Add(a, v(u(s))+40))
	h = ae
o:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	aQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 2))))
	if aQ&1023 == 0 {
		goto h
	}
	af = 0
	x = af
	ag = af
p:
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR+x)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 112, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 32, 4)))
	aV = m.T0[aU].(func(*base.Module, i, i, i) i)(m, ah, aS, aP)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if aV == 0 {
		goto q
	}
	ai = ag + 1
	aX = i(*H(p.Add(a, v(u(w))+8)))
	if u(aX&1023) <= u(ai) {
		goto h
	}
	x = x + 4
	ag = ai
	goto p
c:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if aa != 0 {
		j = j + 4
		e = aa
		goto i
	}
	goto g
d:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 76, 4)))
	aA = *I(p.Add(a, u(l1)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 364, 4)))
	if f == 0 {
		U = Q
		goto r
	}
	aB = *I(p.Add(a, v(u(l1))+48))
	o = aB
	g = Q
	R = f
s:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 132, 4)))
	if aC == 0 {
		goto t
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 136, 1))))
	if aD != 1 {
		q = g
		goto u
	}
t:
	aE = Fn9478(m, g)
	a = m.M
	q = g + aE + 1
u:
	T = R + -1
	if T != 0 {
		o = o + 4
		g = q
		R = T
		goto s
	}
	U = q
r:
	aF = *I(p.Add(a, v(u(l3))+52))
	if u(aF&1023) <= u(f) {
		goto c
	}
	d = U
	V = f
v:
	W = *I(p.Add(a, k[20]))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 112, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 32, 4)))
	aI = m.T0[aH].(func(*base.Module, i, i, i) i)(m, W, J, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI != 0 {
		goto w
	}
	if l5 == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = d
	X = 0
	Fn52178(m, 1166, X, b+16)
	a = m.M
	aK = m.ExcPending
	if aK == 0 {
		c = X
		goto a
	}
b:
	return 0
m:
	if l5 == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = J
	P = 0
	Fn52178(m, 1797, P, b+32)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	c = P
	goto a
w:
	aL = Fn9478(m, d)
	a = m.M
	Y = 1
	Z = V + Y
	aM = *I(p.Add(a, v(u(l3))+52))
	if u(Z) < u(aM&1023) {
		d = d + aL + Y
		V = Z
		goto v
	}
	goto c
x:
	c = 1
	goto a
f:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if am != 0 {
		s = am
		t = t + 4
		goto n
	}
	goto x
h:
	ak = *I(p.Add(a, v(u(h))+4))
	if ak == 0 {
		goto y
	}
	y = ak
z:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if al != 0 {
		y = al
		goto z
	}
	C = y
A:
	if C != ad {
		h = C
		goto o
	}
	goto f
q:
	if l5 == 0 {
		goto e
	}
	aY = Fn52177(m, 1849)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 953086
	*I(p.Add(a, v(u(b))+4)) = aY
	*I(p.Add(a, u(b))) = 779338
	aj = 0
	Fn52178(m, 1846, aj, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	c = aj
	goto a
y:
	z = h
B:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if z != a1 {
		z = A
		goto B
	}
	C = A
	goto A
}
func Fn56529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var S u
	a := m.M
	var y, T, b, z, V, W, A, X, C, Y, Z, aa, D, ab, E, ac i
	var ad, ae, e, af, F, f, o, ag, ah, ai, aj, ak, g, d, al, q i
	var am, an, ao, ap, aq, ar, as, at, au, G, av, r, aw, ax, ay, az i
	var aA, aB, aC, aD, l, aE, n, aF, K, aG, aH, aI, aJ, L, aK, aL i
	var s, t, w, N, aM, aN, aO, aP, aQ, aR, aS, aT, O, P, aU, aV i
	var aW, aX, Q, aY, x, aZ, a0, a1, a2, a3, a4, a5, a6, c i
	var R, a7, a8 j
	_, _, _, _, _, _, _, _, _, _, _ = Z, ab, ac, ad, ae, af, ak, ao, ay, aI, a1
	y = 0
	T = m.G0
	b = T - 736
	m.G0 = b
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 684, 4))) = y
	V = Fn15245(m, l0, 256)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		c = y
		goto b
	}
	A = 17820852
	X = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if X&15 != 0 {
		goto c
	}
	C = 0
	Y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, A, i(4), 4))), base.Ui32(C), base.Ui32(i(10))))
	if Y == C {
		goto d
	}
c:
	Z = Fn9547(m, A, 0)
	a = m.M
d:
	aa = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18408208, 4)))
	if D != 0 {
		goto e
	}
	ab = Fn9550(m, 17820852)
	a = m.M
	c = aa
b:
	m.G0 = b + 736
	return c
a:
	return 0
e:
	E = b + 16
	ac = Fn9465(m, E, D)
	a = m.M
	ad = Fn9550(m, 17820852)
	a = m.M
	ae = 0
	e = *I(p.Add(a, k[56]))
	af = base.AtomicFence(m)
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if F < 1 {
		goto f
	}
	f = F
g:
	S++
	if S&16383 == 0 {
		base.SpinRelax()
	}
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(f), base.Ui32(f+-1)))
	if o == f {
		goto h
	}
	if 0 < o {
		f = o
		goto g
	}
f:
	R = base.I64_extend_i32_u(i(507062)) | 10166187589632
	*J(p.Add(a, v(u(b))+8)) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 688, 8))) = R
	Fn58609(m, e, 0, b+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
i:
	g = 0
	d = Fn54127(m, l0, b+684, E, g, g, g)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if d != 0 {
		goto j
	}
	q = *I(p.Add(a, k[56]))
	am = m.G1
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+376)), 0, 4)))
	ao = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, q, i(20), 4))), base.Ui32(an)))
	ap = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4))), base.Ui32(i(1))))
	if ap|268435456 != -1 {
		c = g
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	Fn57688(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 0
	at = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = at + 1
	c = as
	goto b
h:
	ah = 2367
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 50, 2))) = h(ah)
	*I(p.Add(a, v(u(e))+40)) = 507062
	ai = m.G1
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+376)), 0, 4)))
	ak = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, e, i(20), 4))), base.Ui32(aj)))
	goto i
j:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 49, 1))))
	if au&4 != 0 {
		goto k
	}
	G = 0
	Fn54131(m, d, l0, b+684, G)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	r = *I(p.Add(a, k[56]))
	aw = m.G1
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw+376)), 0, 4)))
	ay = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, r, i(20), 4))), base.Ui32(ax)))
	az = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), base.Ui32(i(1))))
	if az|268435456 != -1 {
		c = G
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 28, 4)))
	Fn57688(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = 0
	aD = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = aD + 1
	c = aC
	goto b
k:
	l = Fn54766(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	n = Fn58867(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 216, 4))) = 941385
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 692, 4))) = 1
	if l2 != 0 {
		goto l
	}
	K = 18408172
m:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 712, 4))) = aG
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 716, 4))) = d
	a7 = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, v(u(b))+696)) = a7
	aH = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(b))+688)) = aH
	aI = Fn54665(m, n, b+688, l)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	if aK == 0 {
		goto n
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 48, 4)))
	s = L
	t = 0
o:
	w = 1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(aM+aN*t)), 0, 8)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 32, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, j, i) i)(m, N, a8, w)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		c = w
		goto b
	}
	aS = Fn26892(m, l0, z)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		c = w
		goto b
	}
	O = t + 1
	P = *I(p.Add(a, u(l)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	if u(O) < u(aU) {
		s = P
		t = O
		goto o
	}
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 732, 4))) = n
	Fn58874(m, n)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn58876(m, b+732)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn54767(m, l)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Q = 0
	Fn54131(m, d, l0, b+684, Q)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	x = *I(p.Add(a, k[56]))
	aZ = m.G1
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+376)), 0, 4)))
	a1 = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, x, i(20), 4))), base.Ui32(a0)))
	a2 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4))), base.Ui32(i(1))))
	if a2|268435456 != -1 {
		c = Q
		goto b
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 4)))
	Fn57688(m, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = 0
	a6 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[57])) = a6 + 1
	c = a5
	goto b
l:
	K = 18408168
	goto m
}
func Fn57024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, c, N, O, as, r, P, Q, at, au, R, o, av, aw, ax, ay i
	var S, T, b, U, az, aA, aB, aC, aD, aE, aF, V, s, W, t, X i
	var Y, g, Z, aG, w, aa, aH, ab, x, ac, aI, ad, ae, y, z, aJ i
	var aK, d, af, A, aL, aM, C, D, l, aN, aO, aP, aQ, E, F, e i
	var G, K, ag, n, f, ah, q, ai, aj, ak, al, am, an, ao, L, aR j
	var ap, aq j
	ar = m.G0
	c = ar - 48
	m.G0 = c
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if N&240 != 32 {
		goto j
	}
	G = *J(p.Add(a, v(u(l0))+20))
	O = l0 + 56
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = O
	as = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = i(u(as) >> 3)
	r = 0
	P = Fn56943(m, c+24, r)
	a = m.M
	*H(p.Add(a, v(u(c))+22)) = h(r)
	Q = *I(p.Add(a, v(u(l0))+48))
	if Q&8192 == r {
		goto k
	}
	at = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	o = at + 98392
g:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn52871(m, c+24, av+16, c+47)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto d
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	ag = 0
	n = 4294967295
	f = 32
	ah = j(v(G) >> (uint(f) % 64))
	q = G&n*1048577 + ah ^ 1653893711
	ai = j(v(q) >> (uint(f) % 64))
	aj = j(v(K) >> (uint(f) % 64))
	ak = q & n
	al = K & n
	am = ak * al
	an = j(v(am)>>(uint(f)%64)) + ak*aj
	ao = an&n + ai*al
	*J(p.Add(a, v(u(c))+8)) = ag*K + ag*q + ai*aj + j(v(an)>>(uint(f)%64)) + j(v(ao)>>(uint(f)%64))
	*J(p.Add(a, u(c))) = ao<<(uint(f)%64) | am&n
	ax = *I(p.Add(a, u(o)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 40, 4)))
	L = *J(p.Add(a, v(u(c))+24))
	aR = *J(p.Add(a, v(u(c))+8))
	ap = q - L*aR
	if v(ap) < v(L) {
		goto l
	}
	aq = L
m:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(ay+base.I32_wrap_i64(ap-aq)<<2)), 0, 4)))
	if S == 0 {
		d = 0
		goto b
	}
	T = P & 65535
	b = S
n:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if az != base.I32_wrap_i64(G) {
		goto a
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if aA != base.I32_wrap_i64(ah) {
		goto a
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if u(aB) <= u(T) {
		goto a
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+i(u(T)>>3))), 56, 1))))
	if i(1)<<(uint(P&7)%32)&aC == 0 {
		goto a
	}
	if b == l0 {
		d = b
		goto b
	}
	if l1 == 0 {
		goto o
	}
	aD = *I(p.Add(a, u(b)))
	if l1 != aD {
		goto a
	}
o:
	aE = *I(p.Add(a, v(u(l0))+28))
	if u(aE) < 2 {
		V = 0
		goto p
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	V = i(u(aF&2) >> 1)
p:
	s = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, u(b)))
	if s == W {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+48))
	X = 15
	Y = t & X
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	Z = g & X
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y*5+Z)), 11176384, 1))))
	if aG != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 264, 4)))
	if w == 0 {
		goto e
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 6240, 4)))
	if aa != 0 {
		ab = aa
		goto q
	}
	aH = *I(p.Add(a, v(u(w))+v(k[58])))
	ab = aH
q:
	if g&256 == 0 {
		goto e
	}
	if ab < 1 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 264, 4)))
	if x == 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 6240, 4)))
	if ac != 0 {
		ad = ac
		goto r
	}
	aI = *I(p.Add(a, v(u(x))+v(k[58])))
	ad = aI
r:
	if ad < 1 {
		goto a
	}
e:
	ae = t & 512
	y = t & 2048
	if y != 0 {
		goto s
	}
	if i(u(ae)>>9)|V != 0 {
		goto a
	}
s:
	if y != 0 {
		goto t
	}
	if g&512 != 0 {
		goto a
	}
t:
	if g&2048 != 0 {
		goto a
	}
	z = 0
	if base.B2i32(g&1024 == z)|base.B2i32(ae == z) == z {
		goto a
	}
	if y != 0 {
		d = b
		goto b
	}
	if g&256 == 0 {
		d = b
		goto b
	}
	if Y != 3 {
		d = b
		goto b
	}
	if Z != 3 {
		d = b
		goto b
	}
	aJ = Fn56942(m, c+22, s, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
	if aJ == 0 {
		d = b
		goto b
	}
a:
	if U != 0 {
		b = U
		goto n
	}
	d = 0
b:
	if d == l0 {
		goto u
	}
	af = d
v:
	e = af
c:
	m.G0 = c + 48
	return e
j:
	A = *I(p.Add(a, v(u(l0))+20))
	if N&14 != 0 {
		goto f
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 364, 4)))
	if aL != 0 {
		goto f
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 368, 4)))
	if aM != 0 {
		goto f
	}
	e = 0
	goto c
k:
	au = 0
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	if Q&16384 != au {
		o = R + 98408
		goto g
	}
	o = R + 98376
	goto g
d:
	return 0
l:
	aq = 0
	goto m
u:
	af = 0
	goto v
f:
	C = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 344, 4)))
	if D == C {
		e = C
		goto c
	}
	if D == l0 {
		e = C
		goto c
	}
	l = D
w:
	if l1 == 0 {
		goto x
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if l1 != aN {
		goto h
	}
x:
	aO = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 2))) = h(aO)
	aP = Fn56941(m, l0, l, c+24)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto d
	}
	if aP == 0 {
		goto h
	}
	e = l
	goto c
i:
	e = E
	goto c
h:
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	if F == E {
		e = E
		goto c
	}
	if F != l0 {
		l = F
		goto w
	}
	goto i
	goto i
}
func Fn57537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, Q, t, f, o, E, r, F, w, g, G, x, d, y, q, s i
	var z, h, A, e, H, J, K, L, j, C, R, S, T, U, V, N i
	var W, X, k, l, c, Y, Z, aa, ab, ac, O, ad, ae, n, af, P i
	D = l1
	Q = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	f = (Q - t) & l0
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 5, 1))))
	E = 16
	r = i(*B(p.Add(a, v(u(f))+4)))
	F = 24
	w = o<<(uint(E)%32) | r<<(uint(F)%32)
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6, 1))))
	G = 8
	x = w | g<<(uint(G)%32)
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 7, 1))))
	y = x | d
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 35, 1))))
	s = i(*B(p.Add(a, v(u(f))+34)))
	z = q<<(uint(E)%32) | s<<(uint(F)%32)
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 1))))
	A = z | h<<(uint(G)%32)
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 37, 1))))
	H = A | e
	if H != 0 {
		goto c
	}
	if u(t) < 32769 {
		goto d
	}
	J = 4194304
e:
	if u(t) < 16385 {
		goto f
	}
	K = J
g:
	L = base.I32_div_u_s(K, t)
	if u(y) < u(L) {
		goto h
	}
	if u(y) < u(L*3) {
		P = l2
		goto i
	}
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(D)
	C = l2 + 1
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(e)
	k = C
	l = 1
a:
	c = k + l
	if 127 < u(y) {
		goto k
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(d)
	n = 1
b:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 1096, 4)))
	*I(p.Add(a, v(u(l3))+1096)) = af + 1
	P = c + n
i:
	return P
l:
	if 16383 < u(A) {
		goto m
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))) = b(e)
	R = h | 128
	*B(p.Add(a, v(u(l2))+1)) = b(R)
	k = j
	l = 2
	goto a
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(D)
	j = l2 + 1
	if 127 < u(H) {
		goto l
	}
	C = j
	goto j
d:
	J = 2097152
	goto e
f:
	K = 1048576
	goto g
m:
	if !(2097151 < u(z)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 3, 1))) = b(e)
		*B(p.Add(a, v(u(l2))+2)) = b(h)
		S = q | 192
		*B(p.Add(a, v(u(l2))+1)) = b(S)
		k = j
		l = 3
		goto a
	}
	if !(15 < u(s&255)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))) = b(e)
		*B(p.Add(a, v(u(l2))+3)) = b(h)
		*B(p.Add(a, v(u(l2))+2)) = b(q)
		T = s | 224
		*B(p.Add(a, v(u(l2))+1)) = b(T)
		k = j
		l = 4
		goto a
	}
	if !(u(A) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))) = b(e)
		U = h & 251
		*B(p.Add(a, v(u(l2))+1)) = b(U)
		k = j
		l = 2
		goto a
	}
	if !(u(z) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 3, 1))) = b(e)
		*B(p.Add(a, v(u(l2))+2)) = b(h)
		V = q & 253
		*B(p.Add(a, v(u(l2))+1)) = b(V)
		k = j
		l = 3
		goto a
	}
	N = 255
	if s&N == N {
		*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))) = b(e)
		*B(p.Add(a, v(u(l2))+3)) = b(h)
		*B(p.Add(a, v(u(l2))+2)) = b(q)
		W = 254
		*B(p.Add(a, v(u(l2))+1)) = b(W)
		k = j
		l = 4
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 5, 1))) = b(e)
	*B(p.Add(a, v(u(l2))+4)) = b(h)
	*B(p.Add(a, v(u(l2))+3)) = b(q)
	*B(p.Add(a, v(u(l2))+2)) = b(s)
	X = 240
	*B(p.Add(a, v(u(l2))+1)) = b(X)
	k = j
	l = 5
	goto a
k:
	if !(16383 < u(x)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(d)
		Y = g | 128
		*B(p.Add(a, u(c))) = b(Y)
		n = 2
		goto b
	}
	if !(2097151 < u(w)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(d)
		*B(p.Add(a, v(u(c))+1)) = b(g)
		Z = o | 192
		*B(p.Add(a, u(c))) = b(Z)
		n = 3
		goto b
	}
	if !(15 < u(r&255)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(d)
		*B(p.Add(a, v(u(c))+2)) = b(g)
		*B(p.Add(a, v(u(c))+1)) = b(o)
		aa = r | 224
		*B(p.Add(a, u(c))) = b(aa)
		n = 4
		goto b
	}
	if !(u(x) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(d)
		ab = g & 251
		*B(p.Add(a, u(c))) = b(ab)
		n = 2
		goto b
	}
	if !(u(w) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(d)
		*B(p.Add(a, v(u(c))+1)) = b(g)
		ac = o & 253
		*B(p.Add(a, u(c))) = b(ac)
		n = 3
		goto b
	}
	O = 255
	if r&O == O {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(d)
		*B(p.Add(a, v(u(c))+2)) = b(g)
		*B(p.Add(a, v(u(c))+1)) = b(o)
		ad = 254
		*B(p.Add(a, u(c))) = b(ad)
		n = 4
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(d)
	*B(p.Add(a, v(u(c))+3)) = b(g)
	*B(p.Add(a, v(u(c))+2)) = b(o)
	*B(p.Add(a, v(u(c))+1)) = b(r)
	ae = 240
	*B(p.Add(a, u(c))) = b(ae)
	n = 5
	goto b
}
func Fn57757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, Q, t, f, o, E, r, F, w, g, G, x, d, y, q, s i
	var z, h, A, e, H, J, K, L, j, C, R, S, T, U, V, N i
	var W, X, k, l, c, Y, Z, aa, ab, ac, O, ad, ae, n, af, P i
	D = l1
	Q = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	f = (Q - t) & l0
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 5, 1))))
	E = 16
	r = i(*B(p.Add(a, v(u(f))+4)))
	F = 24
	w = o<<(uint(E)%32) | r<<(uint(F)%32)
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6, 1))))
	G = 8
	x = w | g<<(uint(G)%32)
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 7, 1))))
	y = x | d
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 35, 1))))
	s = i(*B(p.Add(a, v(u(f))+34)))
	z = q<<(uint(E)%32) | s<<(uint(F)%32)
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 1))))
	A = z | h<<(uint(G)%32)
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 37, 1))))
	H = A | e
	if H != 0 {
		goto c
	}
	if u(t) < 32769 {
		goto d
	}
	J = 4194304
e:
	if u(t) < 16385 {
		goto f
	}
	K = J
g:
	L = base.I32_div_u_s(K, t)
	if u(y) < u(L) {
		goto h
	}
	if u(y) < u(L*3) {
		P = l2
		goto i
	}
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(D)
	C = l2 + 1
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(e)
	k = C
	l = 1
a:
	c = k + l
	if 127 < u(y) {
		goto k
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(d)
	n = 1
b:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 1096, 4)))
	*I(p.Add(a, v(u(l3))+1096)) = af + 1
	P = c + n
i:
	return P
l:
	if 16383 < u(A) {
		goto m
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))) = b(e)
	R = h | 128
	*B(p.Add(a, v(u(l2))+1)) = b(R)
	k = j
	l = 2
	goto a
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(D)
	j = l2 + 1
	if 127 < u(H) {
		goto l
	}
	C = j
	goto j
d:
	J = 2097152
	goto e
f:
	K = 1048576
	goto g
m:
	if !(2097151 < u(z)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 3, 1))) = b(e)
		*B(p.Add(a, v(u(l2))+2)) = b(h)
		S = q | 192
		*B(p.Add(a, v(u(l2))+1)) = b(S)
		k = j
		l = 3
		goto a
	}
	if !(15 < u(s&255)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))) = b(e)
		*B(p.Add(a, v(u(l2))+3)) = b(h)
		*B(p.Add(a, v(u(l2))+2)) = b(q)
		T = s | 224
		*B(p.Add(a, v(u(l2))+1)) = b(T)
		k = j
		l = 4
		goto a
	}
	if !(u(A) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))) = b(e)
		U = h & 251
		*B(p.Add(a, v(u(l2))+1)) = b(U)
		k = j
		l = 2
		goto a
	}
	if !(u(z) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 3, 1))) = b(e)
		*B(p.Add(a, v(u(l2))+2)) = b(h)
		V = q & 253
		*B(p.Add(a, v(u(l2))+1)) = b(V)
		k = j
		l = 3
		goto a
	}
	N = 255
	if s&N == N {
		*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))) = b(e)
		*B(p.Add(a, v(u(l2))+3)) = b(h)
		*B(p.Add(a, v(u(l2))+2)) = b(q)
		W = 254
		*B(p.Add(a, v(u(l2))+1)) = b(W)
		k = j
		l = 4
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 5, 1))) = b(e)
	*B(p.Add(a, v(u(l2))+4)) = b(h)
	*B(p.Add(a, v(u(l2))+3)) = b(q)
	*B(p.Add(a, v(u(l2))+2)) = b(s)
	X = 240
	*B(p.Add(a, v(u(l2))+1)) = b(X)
	k = j
	l = 5
	goto a
k:
	if !(16383 < u(x)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(d)
		Y = g | 128
		*B(p.Add(a, u(c))) = b(Y)
		n = 2
		goto b
	}
	if !(2097151 < u(w)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(d)
		*B(p.Add(a, v(u(c))+1)) = b(g)
		Z = o | 192
		*B(p.Add(a, u(c))) = b(Z)
		n = 3
		goto b
	}
	if !(15 < u(r&255)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(d)
		*B(p.Add(a, v(u(c))+2)) = b(g)
		*B(p.Add(a, v(u(c))+1)) = b(o)
		aa = r | 224
		*B(p.Add(a, u(c))) = b(aa)
		n = 4
		goto b
	}
	if !(u(x) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(d)
		ab = g & 251
		*B(p.Add(a, u(c))) = b(ab)
		n = 2
		goto b
	}
	if !(u(w) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(d)
		*B(p.Add(a, v(u(c))+1)) = b(g)
		ac = o & 253
		*B(p.Add(a, u(c))) = b(ac)
		n = 3
		goto b
	}
	O = 255
	if r&O == O {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(d)
		*B(p.Add(a, v(u(c))+2)) = b(g)
		*B(p.Add(a, v(u(c))+1)) = b(o)
		ad = 254
		*B(p.Add(a, u(c))) = b(ad)
		n = 4
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(d)
	*B(p.Add(a, v(u(c))+3)) = b(g)
	*B(p.Add(a, v(u(c))+2)) = b(o)
	*B(p.Add(a, v(u(c))+1)) = b(r)
	ae = 240
	*B(p.Add(a, u(c))) = b(ae)
	n = 5
	goto b
}
func Fn60279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, P, Q, R, S, T, j, U, h, V, y, b, g, f, e, c i
	var d, z, W, A, X, n, o, Y, Z, q, C, aa, D, r, ab, s i
	var t, ac, ad, ae, E, F, af, w, ag, ah, G, ai, H, K, aj, x i
	var L, ak, al, am, an, l, ao, N, ap, aq i
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if O|P != 0 {
		goto b
	}
	Q = i(*B(p.Add(a, v(u(l0))+20)))
	if Q&1 != 0 {
		goto b
	}
	R = *I(p.Add(a, v(u(l0))+16))
	S = Fn60274(m, l0, R+l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	if S == 0 {
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+28))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, v(u(l0))+8))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	y = 1
	b = V
	g = l3
	f = U
	e = 0
	c = y
	d = y
a:
	switch g & 255 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
		goto a
	}
b:
	return
d:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(j+e<<2)), 0, 4))) = 1114112
	*I(p.Add(a, v(u(l0))+28)) = h
	*I(p.Add(a, v(u(l0))+8)) = j
	*I(p.Add(a, v(u(l0))+16)) = e + 1
	am = *I(p.Add(a, v(u(l0))+12))
	an = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, v(u(l0))+12)) = an
	*I(p.Add(a, v(u(l0))+32)) = am
	l = *I(p.Add(a, v(u(l0))+36))
	if l == 0 {
		goto b
	}
	if l == 11206224 {
		goto e
	}
	ao = 0
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if N == ao {
		goto j
	}
	ap = *I(p.Add(a, k[59]))
	m.T0[N].(func(*base.Module, i, i))(m, ap, l)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
e:
	*J(p.Add(a, v(u(l0))+36)) = 0
	goto b
h:
	if b <= f {
		goto k
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d<<2)), 0, 4)))
	g = 0
	f = ai
	d = d + 1
	goto a
g:
	if f <= b {
		goto l
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h+c<<2)), 0, 4)))
	b = ae
	g = 0
	c = c + 1
	goto a
i:
	if f <= b {
		goto m
	}
	q = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(j+e<<(uint(q)%32))), 0, 4))) = b
	C = 1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(h+c<<(uint(q)%32))), 0, 4)))
	b = aa
	g = q
	e = e + C
	c = c + C
	goto a
f:
	if !(f <= b) {
		z = 1
		W = *I(p.Add(a, base.MemoryEA(m, v(u(h+c<<2)), 0, 4)))
		b = W
		g = z
		c = c + z
		goto a
	}
	if !(b <= f) {
		A = 2
		X = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d<<(uint(A)%32))), 0, 4)))
		g = A
		f = X
		d = d + 1
		goto a
	}
	if b == 1114112 {
		goto c
	}
	n = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(j+e<<(uint(n)%32))), 0, 4))) = b
	o = 1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d<<(uint(n)%32))), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(h+c<<(uint(n)%32))), 0, 4)))
	b = Z
	g = 3
	f = Y
	e = e + o
	c = c + o
	d = d + o
	goto a
m:
	if !(b <= f) {
		D = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(j+e<<(uint(D)%32))), 0, 4))) = f
		r = 1
		ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d<<(uint(D)%32))), 0, 4)))
		g = r
		f = ab
		e = e + r
		d = d + r
		goto a
	}
	if b == 1114112 {
		goto c
	}
	s = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(j+e<<(uint(s)%32))), 0, 4))) = b
	t = 1
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d<<(uint(s)%32))), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h+c<<(uint(s)%32))), 0, 4)))
	b = ad
	g = 0
	f = ac
	e = e + t
	c = c + t
	d = d + t
	goto a
l:
	if !(b <= f) {
		E = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(j+e<<(uint(E)%32))), 0, 4))) = f
		F = 1
		af = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d<<(uint(E)%32))), 0, 4)))
		g = 3
		f = af
		e = e + F
		d = d + F
		goto a
	}
	if b == 1114112 {
		goto c
	}
	w = 2
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d<<(uint(w)%32))), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(h+c<<(uint(w)%32))), 0, 4)))
	G = 1
	b = ah
	g = w
	f = ag
	c = c + G
	d = d + G
	goto a
k:
	if !(f <= b) {
		H = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(j+e<<(uint(H)%32))), 0, 4))) = b
		K = 1
		aj = *I(p.Add(a, base.MemoryEA(m, v(u(h+c<<(uint(H)%32))), 0, 4)))
		b = aj
		g = 3
		e = e + K
		c = c + K
		goto a
	}
	if b == 1114112 {
		goto c
	}
	x = 1
	L = 2
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d<<(uint(L)%32))), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(h+c<<(uint(L)%32))), 0, 4)))
	b = al
	g = x
	f = ak
	c = c + x
	d = d + x
	goto a
j:
	Fn9058(m, l)
	a = m.M
	goto e
}
func Fn61184(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var T, w, l, d, n, V, W, X, o, x, q, y, Y, Z, aa, ab i
	var ac, ad, ae, g, r, af, ag, s, ah, ai, aj, ak, al, am, z, an i
	var ao, ap, aq, ar, as, e, at, au, av, aw, ax, A, ay, C, az, aA i
	var D, E, aB, F, G, f, aC, aD, aE, aF, aG, h, H, K, L, aH i
	var N, O, aI, aJ, aK, aL, k, aM, aN, aO, P, aP, aQ, Q, aR, R i
	var S, t, aS, aT, c i
	var aU, aV, aW, aX j
	_, _ = aw, aM
	T = m.G0
	w = 16
	l = T - w
	m.G0 = l
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	if n&w == 0 {
		o = n
		goto e
	}
	if l3 != 0 {
		goto h
	}
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 8)))
	if v(l2) < v(aU) {
		o = n
		goto e
	}
h:
	V = Fn52085(m, l0+368, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V != 0 {
		goto i
	}
	X = *I(p.Add(a, v(u(l0))+296))
	o = X
e:
	x = 0
	q = 1
	if o&2 != 0 {
		goto j
	}
	g = 1
	r = x
f:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	if af != 2 {
		e = q
		goto c
	}
	ag = *I(p.Add(a, v(u(l0))+4))
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 40, 8)))
	if v(l2) < v(aV) {
		goto k
	}
	s = 0
	ah = Fn61077(m, l0, s, s)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == 0 {
		e = s
		goto c
	}
	aj = m.G1
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj+496)), 0, 4)))
	c = ak
a:
	m.G0 = l + 16
	return c
g:
	c = 0
	goto a
i:
	aS = m.G1
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS+496)), 0, 4)))
	c = aT
	goto a
b:
	return 0
j:
	y = 1
	if base.B2i32(l2 != 0)&(l3^y) != 0 {
		goto l
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 416, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aa = *I(p.Add(a, v(u(l0))+368))
	ab = *I(p.Add(a, v(u(l0))+396))
	if l2 == base.I64_extend_i32_s(Z+aa-ab) {
		ac = *I(p.Add(a, v(u(l0))+388))
		ad = *I(p.Add(a, v(u(l0))+384))
		g = 0
		r = ac - ad
		goto f
	}
l:
	ae = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 1))) = b(ae)
	g = y
	r = x
	goto f
c:
	at = *I(p.Add(a, v(u(l0))+4))
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(at)), 40, 8)))
	if v(l2) < v(aW) {
		goto m
	}
	au = *I(p.Add(a, u(l0)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 580, 4)))
	if av != 0 {
		goto n
	}
	aw = Fn61078(m, l0, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
n:
	A = 137
	ay = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ay+496)), 0, 4))) = A
	c = A
	goto a
k:
	if g != 0 {
		goto o
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 268, 4)))
	if u(al) <= u(r) {
		e = q
		goto c
	}
o:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 580, 4)))
	if am != 0 {
		e = q
		goto c
	}
	z = 0
	an = *I(p.Add(a, v(u(d))+556))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 556, 4)))
	ap = Fn61012(m, an, z, ao|32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap == 0 {
		e = z
		goto c
	}
	ar = m.G1
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar+496)), 0, 4)))
	c = as
	goto a
m:
	*J(p.Add(a, v(u(l0))+224)) = l2
	aX = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 272, 4))))
	*J(p.Add(a, v(u(l0))+232)) = l2 + aX
	if g == 0 {
		goto p
	}
	C = Fn61183(m, l0, l2, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if C == 0 {
		goto g
	}
	aA = m.G1
	D = aA + 496
	if C < 1 {
		goto q
	}
	E = 134
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = E
	c = E
	goto a
p:
	F = l0 + 368
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 4)))
	f = *I(p.Add(a, v(u(d))+268))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4)))
	if u(aC) < u(G+f) {
		goto r
	}
	if f == 0 {
		goto s
	}
	base.MemoryCopy(m, l1, G, f)
s:
	aD = *I(p.Add(a, v(u(l0))+384))
	*I(p.Add(a, v(u(l0))+384)) = aD + f
	h = 0
t:
	if h != 0 {
		k = h
		goto d
	}
	H = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 272, 4)))
	L = *I(p.Add(a, v(u(H))+268))
	if K == L {
		k = h
		goto d
	}
	aH = *I(p.Add(a, v(u(l0))+384))
	N = K - L
	O = aH + N
	aI = *I(p.Add(a, v(u(l0))+388))
	if u(aI) < u(O) {
		goto u
	}
	*I(p.Add(a, v(u(l0))+384)) = O
	k = 0
d:
	if e != 0 {
		goto v
	}
	aM = Fn61078(m, l0, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
v:
	if k != 0 {
		goto w
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if aO != 0 {
		goto x
	}
	P = 134
	aP = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aP+496)), 0, 4))) = P
	c = P
	goto a
q:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	c = aB
	goto a
r:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4)))
	aF = m.T0[aE].(func(*base.Module, i, i, i) i)(m, F, l1, f)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	h = aF
	goto t
u:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4)))
	aK = m.T0[aJ].(func(*base.Module, i, i, i) i)(m, F, l+8, N)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	k = aK
	goto d
w:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 512, 4)))
	aR = m.G1
	R = aR + 496
	if Q != -1 {
		goto y
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if S != 0 {
		c = S
		goto a
	}
y:
	if Q != 0 {
		goto z
	}
	t = 137
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = t
	c = t
	goto a
x:
	aQ = *I(p.Add(a, v(u(l0))+300))
	*I(p.Add(a, v(u(l0))+300)) = aQ | 130
	goto g
z:
	t = 127
	goto A
}
func Fn61809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var D u
	a := m.M
	var b, aF, aG, g, E, X, Y, F, G, Z, aa, aH, d, aI, aJ, K i
	var aK, L, ab, ac, N, O, ad, ae, P, n, af, aL, ag, ah, aM, r i
	var ai, aN, s, t, o, aj, aO, ak, aP, aQ, al, c, aR, l, w, aS i
	var aT, am, aU, aV, aW, aX, aY, an, aZ, a0, ao, a1, ap, x, a2, a3 i
	var a4, a5, a6, a7, a8, a9, ba, aq, bb, bc, ar, bd, e, be, bf, Q i
	var bg, R, as, at, S, T, au, av, V, q, aw, bh, ax, ay, bi, y i
	var az, bj, f, bk, bl, aA, z, bm, bn, A, bo, bp, bq, br, bs, bt i
	var h, W, C, bu, bv, bw, bx, by, bz, bA, aB, bB, bC, bD, aC i
	var aD, aE j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aQ, aS, aT, aU, aV, aX, a1, a9, bb, bc, bd, bm, bn, bo, bp, br
	_, _, _, _, _, _ = bu, bv, bw, bx, bz, bC
	b = l0
	aF = base.AtomicLoad32_8u(m, b, i(5))
	if aF != 1 {
		goto m
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = aG + 1
c:
	return 0
m:
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(76), 4)))))
	if g == 0 {
		goto a
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4)))))
	X = E + g
	if u(E) < u(X) {
		F = E
		G = X
		goto n
	}
	Y = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), u(Y))
	F = Y
	G = g
n:
	if u(G) <= u(F) {
		goto a
	}
	Z = F
o:
	aa = base.I32_rem_u_s(Z, g)
	aH = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b+148+aa<<2, i(0), 4)))))
	if d == aH {
		goto d
	}
	aI = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4272, 2))))
	aJ = base.AtomicLoad32_8u(m, d, i(0))
	if aJ != 0 {
		goto e
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	aK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	L = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(1))))
	ab = L + K
	if u(L) < u(ab) {
		N = L
		O = ab
		goto p
	}
	ac = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), u(ac))
	N = ac
	O = K
p:
	if u(O) <= u(N) {
		goto f
	}
	ad = N
q:
	D++
	if D&8191 == 0 {
		base.SpinRelax()
	}
	ae = base.I32_rem_u_s(ad, K)
	P = aK + ae*72
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, P, i(4), 4)))))
	if n&3 != 0 {
		goto g
	}
	af = n | 1
	aL = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, P, i(4), 4))), base.Ui32(n), base.Ui32(af)))
	if aL != n {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = af
	if l2 == 0 {
		goto r
	}
	aD = 16
	ag = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = (base.I64_extend_i32_u(aa&65535)<<(uint(aD)%64)|base.I64_extend_i32_u(aI)<<32|base.I64_extend_i32_u(ae&ag))<<(uint(aD)%64) | base.I64_extend_i32_u(i(u(n)>>2)&ag)
r:
	r = P
s:
	if r == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = d
	return r
a:
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(aN) <= u(g) {
		goto h
	}
	s = b + 4248
	t = g
	o = g<<2 + b + 148
t:
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if aj != 0 {
		e = aj
		goto u
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+i(k[60]))), 0, 1))))
	if aO&15 != 0 {
		goto v
	}
	ak = 0
	aP = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(ak), base.Ui32(i(10))))
	if aP == ak {
		goto w
	}
v:
	aQ = Fn9547(m, s, 0)
	a = m.M
w:
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if al != 0 {
		ar = al
		goto x
	}
	c = Fn9012(m, 80)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto i
	}
	base.MemoryFill(m, c, i(0), i(80))
	l = 0
	w = 1
	base.AtomicStore32_8(m, l, i(18666816), w)
	aS = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666820), 4))), base.Ui32(w)))
	aT = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666840), 4))), base.Ui32(w)))
	am = 80
	aU = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666828), 4))), base.Ui32(am)))
	aV = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666848), 4))), base.Ui32(am)))
	aW = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l, i(18666836), 4))), base.Ui32(w)))
	if aW != 0 {
		goto y
	}
	aX = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666836), 4))), base.Ui32(i(1))))
y:
	aY = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666844), 4))), base.Ui32(i(80))))
	if 79 < u(aY) {
		goto z
	}
	an = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, an, i(18666844), 4))), u(an))
z:
	aZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(t+1) < u(aZ) {
		ao = 1024
		goto A
	}
	a0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(144), 4)))))
	ao = a0
A:
	a1 = 72
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4))), u(ao))
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(4244), 4)))))
	x = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(x))
	a2 = 1
	base.AtomicStore32_8(m, c, x, a2)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), u(x))
	a3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	if a3 == x {
		goto B
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	a5 = 72
	a6 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	a7 = Fn61769(m, a4, a6, a5, 32)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto i
	}
	a9 = 68
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(a7))
	ba = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	if ba == 0 {
		goto C
	}
	aq = 0
	base.AtomicStore32_8(m, c, aq, aq)
B:
	bb = 76
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(76), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), u(c))
	bc = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(76), 4))), base.Ui32(i(1))))
	ar = c
x:
	bd = Fn9550(m, s)
	a = m.M
	e = ar
u:
	be = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4272, 2))))
	bf = base.AtomicLoad32_8u(m, e, i(0))
	if bf != 0 {
		goto j
	}
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	bg = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	R = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(1))))
	as = R + Q
	if u(R) < u(as) {
		S = R
		T = as
		goto D
	}
	at = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), u(at))
	S = at
	T = Q
D:
	if u(T) <= u(S) {
		goto b
	}
	au = S
E:
	D++
	if D&8191 == 0 {
		base.SpinRelax()
	}
	av = base.I32_rem_u_s(au, Q)
	V = bg + av*72
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, V, i(4), 4)))))
	if q&3 != 0 {
		goto k
	}
	aw = q | 1
	bh = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, V, i(4), 4))), base.Ui32(q), base.Ui32(aw)))
	if bh != q {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = aw
	if l2 == 0 {
		goto F
	}
	aE = 16
	ax = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = (base.I64_extend_i32_u(t&65535)<<(uint(aE)%64)|base.I64_extend_i32_u(be)<<32|base.I64_extend_i32_u(av&ax))<<(uint(aE)%64) | base.I64_extend_i32_u(i(u(q)>>2)&ax)
F:
	y = V
G:
	if y != 0 {
		goto H
	}
	az = t + 1
	bj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(bj) <= u(az) {
		goto h
	}
	t = az
	o = o + 4
	goto t
d:
	ai = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), base.Ui32(i(1))))
	if u(ai) < u(G) {
		Z = ai
		goto o
	}
	goto a
e:
	r = 0
	goto s
f:
	aM = 1
	base.AtomicStore32_8(m, d, i(0), aM)
	goto e
g:
	ah = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(1))))
	if u(ah) < u(O) {
		ad = ah
		goto q
	}
	goto f
h:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aC = 1
	*I(p.Add(a, u(b))) = bD + aC
	base.AtomicStore32_8(m, b, i(5), aC)
	goto c
C:
	f = *I(p.Add(a, u(ap)))
	bk = 72
	bl = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	if aA == 0 {
		goto l
	}
	Fn9058(m, aA)
	a = m.M
	z = 1
	base.AtomicStore32_8(m, f, i(192), z)
	bm = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(200), 4))), base.Ui32(z)))
	bn = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(212), 4))), base.Ui32(z)))
	A = bk * bl
	bo = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(208), 4))), base.Ui32(A)))
	bp = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(220), 4))), base.Ui32(A)))
	bq = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(z)))
	if bq != 0 {
		goto I
	}
	br = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(i(1))))
I:
	bs = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), base.Ui32(A)))
	if u(A) <= u(bs) {
		goto l
	}
	bt = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), u(bt))
l:
	h = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(h))
	W = 80
	Fn9018(m, c, W)
	a = m.M
	C = 1
	base.AtomicStore32_8(m, h, i(18666816), C)
	bu = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666824), 4))), base.Ui32(C)))
	bv = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666836), 4))), base.Ui32(C)))
	bw = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666832), 4))), base.Ui32(W)))
	bx = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666844), 4))), base.Ui32(W)))
	by = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(18666840), 4))), base.Ui32(C)))
	if by != 0 {
		goto J
	}
	bz = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666840), 4))), base.Ui32(i(1))))
J:
	bA = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666848), 4))), base.Ui32(i(80))))
	if 79 < u(bA) {
		goto K
	}
	aB = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aB, i(18666848), 4))), u(aB))
K:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = bB + 1
	bC = Fn9550(m, s)
	a = m.M
	goto c
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4))) = e
	return y
i:
	return 0
j:
	y = 0
	goto G
b:
	bi = 1
	base.AtomicStore32_8(m, e, i(0), bi)
	goto j
k:
	ay = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(1))))
	if u(ay) < u(T) {
		au = ay
		goto E
	}
	goto b
	goto b
}
func Fn61812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var D u
	a := m.M
	var b, aF, aG, g, E, X, Y, F, G, Z, aa, aH, d, aI, aJ, K i
	var aK, L, ab, ac, N, O, ad, ae, P, n, af, aL, ag, ah, aM, r i
	var ai, aN, s, t, o, aj, aO, ak, aP, aQ, al, c, aR, l, w, aS i
	var aT, am, aU, aV, aW, aX, aY, an, aZ, a0, ao, a1, ap, x, a2, a3 i
	var a4, a5, a6, a7, a8, a9, ba, aq, bb, bc, ar, bd, e, be, bf, Q i
	var bg, R, as, at, S, T, au, av, V, q, aw, bh, ax, ay, bi, y i
	var az, bj, f, bk, bl, aA, z, bm, bn, A, bo, bp, bq, br, bs, bt i
	var h, W, C, bu, bv, bw, bx, by, bz, bA, aB, bB, bC, bD, aC i
	var aD, aE j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aQ, aS, aT, aU, aV, aX, a1, a9, bb, bc, bd, bm, bn, bo, bp, br
	_, _, _, _, _, _ = bu, bv, bw, bx, bz, bC
	b = l0
	aF = base.AtomicLoad32_8u(m, b, i(5))
	if aF != 1 {
		goto m
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = aG + 1
c:
	return 0
m:
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(76), 4)))))
	if g == 0 {
		goto a
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4)))))
	X = E + g
	if u(E) < u(X) {
		F = E
		G = X
		goto n
	}
	Y = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), u(Y))
	F = Y
	G = g
n:
	if u(G) <= u(F) {
		goto a
	}
	Z = F
o:
	aa = base.I32_rem_u_s(Z, g)
	aH = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b+148+aa<<2, i(0), 4)))))
	if d == aH {
		goto d
	}
	aI = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4272, 2))))
	aJ = base.AtomicLoad32_8u(m, d, i(0))
	if aJ != 0 {
		goto e
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	aK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	L = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(1))))
	ab = L + K
	if u(L) < u(ab) {
		N = L
		O = ab
		goto p
	}
	ac = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), u(ac))
	N = ac
	O = K
p:
	if u(O) <= u(N) {
		goto f
	}
	ad = N
q:
	D++
	if D&8191 == 0 {
		base.SpinRelax()
	}
	ae = base.I32_rem_u_s(ad, K)
	P = aK + ae*72
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, P, i(4), 4)))))
	if n&3 != 0 {
		goto g
	}
	af = n | 1
	aL = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, P, i(4), 4))), base.Ui32(n), base.Ui32(af)))
	if aL != n {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = af
	if l2 == 0 {
		goto r
	}
	aD = 16
	ag = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = (base.I64_extend_i32_u(aa&65535)<<(uint(aD)%64)|base.I64_extend_i32_u(aI)<<32|base.I64_extend_i32_u(ae&ag))<<(uint(aD)%64) | base.I64_extend_i32_u(i(u(n)>>2)&ag)
r:
	r = P
s:
	if r == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = d
	return r
a:
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(aN) <= u(g) {
		goto h
	}
	s = b + 4248
	t = g
	o = g<<2 + b + 148
t:
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if aj != 0 {
		e = aj
		goto u
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+i(k[60]))), 0, 1))))
	if aO&15 != 0 {
		goto v
	}
	ak = 0
	aP = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(ak), base.Ui32(i(10))))
	if aP == ak {
		goto w
	}
v:
	aQ = Fn9547(m, s, 0)
	a = m.M
w:
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if al != 0 {
		ar = al
		goto x
	}
	c = Fn9012(m, 80)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto i
	}
	base.MemoryFill(m, c, i(0), i(80))
	l = 0
	w = 1
	base.AtomicStore32_8(m, l, i(18666816), w)
	aS = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666820), 4))), base.Ui32(w)))
	aT = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666840), 4))), base.Ui32(w)))
	am = 80
	aU = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666828), 4))), base.Ui32(am)))
	aV = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666848), 4))), base.Ui32(am)))
	aW = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l, i(18666836), 4))), base.Ui32(w)))
	if aW != 0 {
		goto y
	}
	aX = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666836), 4))), base.Ui32(i(1))))
y:
	aY = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666844), 4))), base.Ui32(i(80))))
	if 79 < u(aY) {
		goto z
	}
	an = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, an, i(18666844), 4))), u(an))
z:
	aZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(t+1) < u(aZ) {
		ao = 1024
		goto A
	}
	a0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(144), 4)))))
	ao = a0
A:
	a1 = 72
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4))), u(ao))
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(4244), 4)))))
	x = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(x))
	a2 = 1
	base.AtomicStore32_8(m, c, x, a2)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), u(x))
	a3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	if a3 == x {
		goto B
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	a5 = 72
	a6 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	a7 = Fn61769(m, a4, a6, a5, 32)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto i
	}
	a9 = 68
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(a7))
	ba = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	if ba == 0 {
		goto C
	}
	aq = 0
	base.AtomicStore32_8(m, c, aq, aq)
B:
	bb = 76
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(76), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), u(c))
	bc = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(76), 4))), base.Ui32(i(1))))
	ar = c
x:
	bd = Fn9550(m, s)
	a = m.M
	e = ar
u:
	be = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4272, 2))))
	bf = base.AtomicLoad32_8u(m, e, i(0))
	if bf != 0 {
		goto j
	}
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	bg = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	R = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(1))))
	as = R + Q
	if u(R) < u(as) {
		S = R
		T = as
		goto D
	}
	at = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), u(at))
	S = at
	T = Q
D:
	if u(T) <= u(S) {
		goto b
	}
	au = S
E:
	D++
	if D&8191 == 0 {
		base.SpinRelax()
	}
	av = base.I32_rem_u_s(au, Q)
	V = bg + av*72
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, V, i(4), 4)))))
	if q&3 != 0 {
		goto k
	}
	aw = q | 1
	bh = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, V, i(4), 4))), base.Ui32(q), base.Ui32(aw)))
	if bh != q {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = aw
	if l2 == 0 {
		goto F
	}
	aE = 16
	ax = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = (base.I64_extend_i32_u(t&65535)<<(uint(aE)%64)|base.I64_extend_i32_u(be)<<32|base.I64_extend_i32_u(av&ax))<<(uint(aE)%64) | base.I64_extend_i32_u(i(u(q)>>2)&ax)
F:
	y = V
G:
	if y != 0 {
		goto H
	}
	az = t + 1
	bj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(bj) <= u(az) {
		goto h
	}
	t = az
	o = o + 4
	goto t
d:
	ai = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), base.Ui32(i(1))))
	if u(ai) < u(G) {
		Z = ai
		goto o
	}
	goto a
e:
	r = 0
	goto s
f:
	aM = 1
	base.AtomicStore32_8(m, d, i(0), aM)
	goto e
g:
	ah = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(1))))
	if u(ah) < u(O) {
		ad = ah
		goto q
	}
	goto f
h:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aC = 1
	*I(p.Add(a, u(b))) = bD + aC
	base.AtomicStore32_8(m, b, i(5), aC)
	goto c
C:
	f = *I(p.Add(a, u(ap)))
	bk = 72
	bl = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	if aA == 0 {
		goto l
	}
	Fn9058(m, aA)
	a = m.M
	z = 1
	base.AtomicStore32_8(m, f, i(192), z)
	bm = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(200), 4))), base.Ui32(z)))
	bn = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(212), 4))), base.Ui32(z)))
	A = bk * bl
	bo = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(208), 4))), base.Ui32(A)))
	bp = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(220), 4))), base.Ui32(A)))
	bq = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(z)))
	if bq != 0 {
		goto I
	}
	br = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(i(1))))
I:
	bs = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), base.Ui32(A)))
	if u(A) <= u(bs) {
		goto l
	}
	bt = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), u(bt))
l:
	h = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(h))
	W = 80
	Fn9018(m, c, W)
	a = m.M
	C = 1
	base.AtomicStore32_8(m, h, i(18666816), C)
	bu = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666824), 4))), base.Ui32(C)))
	bv = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666836), 4))), base.Ui32(C)))
	bw = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666832), 4))), base.Ui32(W)))
	bx = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666844), 4))), base.Ui32(W)))
	by = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(18666840), 4))), base.Ui32(C)))
	if by != 0 {
		goto J
	}
	bz = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666840), 4))), base.Ui32(i(1))))
J:
	bA = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666848), 4))), base.Ui32(i(80))))
	if 79 < u(bA) {
		goto K
	}
	aB = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aB, i(18666848), 4))), u(aB))
K:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = bB + 1
	bC = Fn9550(m, s)
	a = m.M
	goto c
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4))) = e
	return y
i:
	return 0
j:
	y = 0
	goto G
b:
	bi = 1
	base.AtomicStore32_8(m, e, i(0), bi)
	goto j
k:
	ay = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(1))))
	if u(ay) < u(T) {
		au = ay
		goto E
	}
	goto b
	goto b
}
func Fn61816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var C u
	a := m.M
	var b, aE, aF, g, D, W, X, E, F, Y, Z, aG, d, aH, aI, G i
	var aJ, K, aa, ab, L, N, ac, ad, O, l, ae, aK, af, ag, aL, r i
	var ah, aM, n, s, o, ai, aN, aj, aO, aP, ak, c, aQ, k, t, aR i
	var aS, al, aT, aU, aV, aW, aX, am, aY, aZ, an, a0, ao, w, a1, a2 i
	var a3, a4, a5, a6, a7, a8, ap, a9, ba, aq, bb, e, bc, bd, P, be i
	var Q, ar, as, R, S, at, au, T, q, av, bf, aw, ax, bg, x, ay i
	var bh, f, bi, az, y, bj, bk, z, bl, bm, bn, bo, bp, bq, h, V i
	var A, br, bs, bt, bu, bv, bw, bx, aA, by, bz, bA, aB i
	var aC, aD j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aP, aR, aS, aT, aU, aW, a0, a7, a9, ba, bb, bj, bk, bl, bm, bo
	_, _, _, _, _, _ = br, bs, bt, bu, bw, bz
	b = l0
	aE = base.AtomicLoad32_8u(m, b, i(5))
	if aE != 1 {
		goto m
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = aF + 1
c:
	return 0
m:
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(76), 4)))))
	if g == 0 {
		goto a
	}
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4)))))
	W = D + g
	if u(D) < u(W) {
		E = D
		F = W
		goto n
	}
	X = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), u(X))
	E = X
	F = g
n:
	if u(F) <= u(E) {
		goto a
	}
	Y = E
o:
	Z = base.I32_rem_u_s(Y, g)
	aG = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b+148+Z<<2, i(0), 4)))))
	if d == aG {
		goto d
	}
	aH = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1200, 2))))
	aI = base.AtomicLoad32_8u(m, d, i(0))
	if aI != 0 {
		goto e
	}
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	aJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	K = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(1))))
	aa = K + G
	if u(K) < u(aa) {
		L = K
		N = aa
		goto p
	}
	ab = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), u(ab))
	L = ab
	N = G
p:
	if u(N) <= u(L) {
		goto f
	}
	ac = L
q:
	C++
	if C&8191 == 0 {
		base.SpinRelax()
	}
	ad = base.I32_rem_u_s(ac, G)
	O = aJ + ad<<6
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O, i(4), 4)))))
	if l&3 != 0 {
		goto g
	}
	ae = l | 1
	aK = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, O, i(4), 4))), base.Ui32(l), base.Ui32(ae)))
	if aK != l {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = ae
	if l2 == 0 {
		goto r
	}
	aC = 16
	af = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = (base.I64_extend_i32_u(Z&65535)<<(uint(aC)%64)|base.I64_extend_i32_u(aH)<<32|base.I64_extend_i32_u(ad&af))<<(uint(aC)%64) | base.I64_extend_i32_u(i(u(l)>>2)&af)
r:
	r = O
s:
	if r == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = d
	return r
a:
	aM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(aM) <= u(g) {
		goto h
	}
	n = b + 1176
	s = g
	o = g<<2 + b + 148
t:
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if ai != 0 {
		e = ai
		goto u
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if aN&15 != 0 {
		goto v
	}
	aj = 0
	aO = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), base.Ui32(aj), base.Ui32(i(10))))
	if aO == aj {
		goto w
	}
v:
	aP = Fn9547(m, n, 0)
	a = m.M
w:
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if ak != 0 {
		aq = ak
		goto x
	}
	c = Fn9012(m, 80)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto i
	}
	base.MemoryFill(m, c, i(0), i(80))
	k = 0
	t = 1
	base.AtomicStore32_8(m, k, i(18666816), t)
	aR = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, k, i(18666820), 4))), base.Ui32(t)))
	aS = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, k, i(18666840), 4))), base.Ui32(t)))
	al = 80
	aT = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, k, i(18666828), 4))), base.Ui32(al)))
	aU = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, k, i(18666848), 4))), base.Ui32(al)))
	aV = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, k, i(18666836), 4))), base.Ui32(t)))
	if aV != 0 {
		goto y
	}
	aW = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666836), 4))), base.Ui32(i(1))))
y:
	aX = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666844), 4))), base.Ui32(i(80))))
	if 79 < u(aX) {
		goto z
	}
	am = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, am, i(18666844), 4))), u(am))
z:
	aY = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(s+1) < u(aY) {
		an = 256
		goto A
	}
	aZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(144), 4)))))
	an = aZ
A:
	a0 = 72
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4))), u(an))
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(1172), 4)))))
	w = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(w))
	a1 = 1
	base.AtomicStore32_8(m, c, w, a1)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), u(w))
	a2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	if a2 == w {
		goto B
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	a4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	a5 = Fn61769(m, a3, a4, 64, 32)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto i
	}
	a7 = 68
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(a5))
	a8 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	if a8 == 0 {
		goto C
	}
	ap = 0
	base.AtomicStore32_8(m, c, ap, ap)
B:
	a9 = 76
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(76), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), u(c))
	ba = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(76), 4))), base.Ui32(i(1))))
	aq = c
x:
	bb = Fn9550(m, n)
	a = m.M
	e = aq
u:
	bc = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1200, 2))))
	bd = base.AtomicLoad32_8u(m, e, i(0))
	if bd != 0 {
		goto j
	}
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	be = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	Q = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(1))))
	ar = Q + P
	if u(Q) < u(ar) {
		R = Q
		S = ar
		goto D
	}
	as = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), u(as))
	R = as
	S = P
D:
	if u(S) <= u(R) {
		goto b
	}
	at = R
E:
	C++
	if C&8191 == 0 {
		base.SpinRelax()
	}
	au = base.I32_rem_u_s(at, P)
	T = be + au<<6
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, T, i(4), 4)))))
	if q&3 != 0 {
		goto k
	}
	av = q | 1
	bf = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, T, i(4), 4))), base.Ui32(q), base.Ui32(av)))
	if bf != q {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = av
	if l2 == 0 {
		goto F
	}
	aD = 16
	aw = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = (base.I64_extend_i32_u(s&65535)<<(uint(aD)%64)|base.I64_extend_i32_u(bc)<<32|base.I64_extend_i32_u(au&aw))<<(uint(aD)%64) | base.I64_extend_i32_u(i(u(q)>>2)&aw)
F:
	x = T
G:
	if x != 0 {
		goto H
	}
	ay = s + 1
	bh = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(bh) <= u(ay) {
		goto h
	}
	s = ay
	o = o + 4
	goto t
d:
	ah = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), base.Ui32(i(1))))
	if u(ah) < u(F) {
		Y = ah
		goto o
	}
	goto a
e:
	r = 0
	goto s
f:
	aL = 1
	base.AtomicStore32_8(m, d, i(0), aL)
	goto e
g:
	ag = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(1))))
	if u(ag) < u(N) {
		ac = ag
		goto q
	}
	goto f
h:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aB = 1
	*I(p.Add(a, u(b))) = bA + aB
	base.AtomicStore32_8(m, b, i(5), aB)
	goto c
C:
	f = *I(p.Add(a, u(ao)))
	bi = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	if az == 0 {
		goto l
	}
	Fn9058(m, az)
	a = m.M
	y = 1
	base.AtomicStore32_8(m, f, i(192), y)
	bj = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(200), 4))), base.Ui32(y)))
	bk = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(212), 4))), base.Ui32(y)))
	z = 64 * bi
	bl = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(208), 4))), base.Ui32(z)))
	bm = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(220), 4))), base.Ui32(z)))
	bn = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(y)))
	if bn != 0 {
		goto I
	}
	bo = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(i(1))))
I:
	bp = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), base.Ui32(z)))
	if u(z) <= u(bp) {
		goto l
	}
	bq = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), u(bq))
l:
	h = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(h))
	V = 80
	Fn9018(m, c, V)
	a = m.M
	A = 1
	base.AtomicStore32_8(m, h, i(18666816), A)
	br = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666824), 4))), base.Ui32(A)))
	bs = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666836), 4))), base.Ui32(A)))
	bt = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666832), 4))), base.Ui32(V)))
	bu = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666844), 4))), base.Ui32(V)))
	bv = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(18666840), 4))), base.Ui32(A)))
	if bv != 0 {
		goto J
	}
	bw = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666840), 4))), base.Ui32(i(1))))
J:
	bx = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666848), 4))), base.Ui32(i(80))))
	if 79 < u(bx) {
		goto K
	}
	aA = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aA, i(18666848), 4))), u(aA))
K:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = by + 1
	bz = Fn9550(m, n)
	a = m.M
	goto c
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = e
	return x
i:
	return 0
j:
	x = 0
	goto G
b:
	bg = 1
	base.AtomicStore32_8(m, e, i(0), bg)
	goto j
k:
	ax = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(1))))
	if u(ax) < u(S) {
		at = ax
		goto E
	}
	goto b
	goto b
}
func Fn61844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var D u
	a := m.M
	var b, aF, aG, g, E, X, Y, F, G, Z, aa, aH, d, aI, aJ, K i
	var aK, L, ab, ac, N, O, ad, ae, P, n, af, aL, ag, ah, aM, r i
	var ai, aN, s, t, o, aj, aO, ak, aP, aQ, al, c, aR, l, w, aS i
	var aT, am, aU, aV, aW, aX, aY, an, aZ, a0, ao, a1, ap, x, a2, a3 i
	var a4, a5, a6, a7, a8, a9, aq, ba, bb, ar, bc, e, bd, be, Q, bf i
	var R, as, at, S, T, au, av, V, q, aw, bg, ax, ay, bh, y, az i
	var bi, f, bj, aA, z, bk, bl, A, bm, bn, bo, bp, bq, br, h, W i
	var C, bs, bt, bu, bv, bw, bx, by, aB, bz, bA, bB, aC i
	var aD, aE j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aQ, aS, aT, aU, aV, aX, a1, a8, ba, bb, bc, bk, bl, bm, bn, bp
	_, _, _, _, _, _ = bs, bt, bu, bv, bx, bA
	b = l0
	aF = base.AtomicLoad32_8u(m, b, i(5))
	if aF != 1 {
		goto m
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = aG + 1
c:
	return 0
m:
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(76), 4)))))
	if g == 0 {
		goto a
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4)))))
	X = E + g
	if u(E) < u(X) {
		F = E
		G = X
		goto n
	}
	Y = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), u(Y))
	F = Y
	G = g
n:
	if u(G) <= u(F) {
		goto a
	}
	Z = F
o:
	aa = base.I32_rem_u_s(Z, g)
	aH = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b+148+aa<<2, i(0), 4)))))
	if d == aH {
		goto d
	}
	aI = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4272, 2))))
	aJ = base.AtomicLoad32_8u(m, d, i(0))
	if aJ != 0 {
		goto e
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	aK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	L = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(1))))
	ab = L + K
	if u(L) < u(ab) {
		N = L
		O = ab
		goto p
	}
	ac = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), u(ac))
	N = ac
	O = K
p:
	if u(O) <= u(N) {
		goto f
	}
	ad = N
q:
	D++
	if D&8191 == 0 {
		base.SpinRelax()
	}
	ae = base.I32_rem_u_s(ad, K)
	P = aK + ae*9216
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, P, i(8), 4)))))
	if n&3 != 0 {
		goto g
	}
	af = n | 1
	aL = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, P, i(8), 4))), base.Ui32(n), base.Ui32(af)))
	if aL != n {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = af
	if l2 == 0 {
		goto r
	}
	aD = 16
	ag = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = (base.I64_extend_i32_u(aa&65535)<<(uint(aD)%64)|base.I64_extend_i32_u(aI)<<32|base.I64_extend_i32_u(ae&ag))<<(uint(aD)%64) | base.I64_extend_i32_u(i(u(n)>>2)&ag)
r:
	r = P
s:
	if r == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 9208, 4))) = d
	return r
a:
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(aN) <= u(g) {
		goto h
	}
	s = b + 4248
	t = g
	o = g<<2 + b + 148
t:
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if aj != 0 {
		e = aj
		goto u
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+i(k[60]))), 0, 1))))
	if aO&15 != 0 {
		goto v
	}
	ak = 0
	aP = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(ak), base.Ui32(i(10))))
	if aP == ak {
		goto w
	}
v:
	aQ = Fn9547(m, s, 0)
	a = m.M
w:
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if al != 0 {
		ar = al
		goto x
	}
	c = Fn9012(m, 80)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto i
	}
	base.MemoryFill(m, c, i(0), i(80))
	l = 0
	w = 1
	base.AtomicStore32_8(m, l, i(18666816), w)
	aS = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666820), 4))), base.Ui32(w)))
	aT = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666840), 4))), base.Ui32(w)))
	am = 80
	aU = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666828), 4))), base.Ui32(am)))
	aV = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666848), 4))), base.Ui32(am)))
	aW = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l, i(18666836), 4))), base.Ui32(w)))
	if aW != 0 {
		goto y
	}
	aX = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666836), 4))), base.Ui32(i(1))))
y:
	aY = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666844), 4))), base.Ui32(i(80))))
	if 79 < u(aY) {
		goto z
	}
	an = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, an, i(18666844), 4))), u(an))
z:
	aZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(t+1) < u(aZ) {
		ao = 1024
		goto A
	}
	a0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(144), 4)))))
	ao = a0
A:
	a1 = 72
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4))), u(ao))
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(4244), 4)))))
	x = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(x))
	a2 = 1
	base.AtomicStore32_8(m, c, x, a2)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), u(x))
	a3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	if a3 == x {
		goto B
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	a5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	a6 = Fn61769(m, a4, a5, 9216, 32)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto i
	}
	a8 = 68
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(a6))
	a9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	if a9 == 0 {
		goto C
	}
	aq = 0
	base.AtomicStore32_8(m, c, aq, aq)
B:
	ba = 76
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(76), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), u(c))
	bb = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(76), 4))), base.Ui32(i(1))))
	ar = c
x:
	bc = Fn9550(m, s)
	a = m.M
	e = ar
u:
	bd = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4272, 2))))
	be = base.AtomicLoad32_8u(m, e, i(0))
	if be != 0 {
		goto j
	}
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	bf = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	R = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(1))))
	as = R + Q
	if u(R) < u(as) {
		S = R
		T = as
		goto D
	}
	at = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), u(at))
	S = at
	T = Q
D:
	if u(T) <= u(S) {
		goto b
	}
	au = S
E:
	D++
	if D&8191 == 0 {
		base.SpinRelax()
	}
	av = base.I32_rem_u_s(au, Q)
	V = bf + av*9216
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, V, i(8), 4)))))
	if q&3 != 0 {
		goto k
	}
	aw = q | 1
	bg = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, V, i(8), 4))), base.Ui32(q), base.Ui32(aw)))
	if bg != q {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = aw
	if l2 == 0 {
		goto F
	}
	aE = 16
	ax = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = (base.I64_extend_i32_u(t&65535)<<(uint(aE)%64)|base.I64_extend_i32_u(bd)<<32|base.I64_extend_i32_u(av&ax))<<(uint(aE)%64) | base.I64_extend_i32_u(i(u(q)>>2)&ax)
F:
	y = V
G:
	if y != 0 {
		goto H
	}
	az = t + 1
	bi = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(bi) <= u(az) {
		goto h
	}
	t = az
	o = o + 4
	goto t
d:
	ai = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), base.Ui32(i(1))))
	if u(ai) < u(G) {
		Z = ai
		goto o
	}
	goto a
e:
	r = 0
	goto s
f:
	aM = 1
	base.AtomicStore32_8(m, d, i(0), aM)
	goto e
g:
	ah = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(1))))
	if u(ah) < u(O) {
		ad = ah
		goto q
	}
	goto f
h:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aC = 1
	*I(p.Add(a, u(b))) = bB + aC
	base.AtomicStore32_8(m, b, i(5), aC)
	goto c
C:
	f = *I(p.Add(a, u(ap)))
	bj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	if aA == 0 {
		goto l
	}
	Fn9058(m, aA)
	a = m.M
	z = 1
	base.AtomicStore32_8(m, f, i(192), z)
	bk = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(200), 4))), base.Ui32(z)))
	bl = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(212), 4))), base.Ui32(z)))
	A = 9216 * bj
	bm = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(208), 4))), base.Ui32(A)))
	bn = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(220), 4))), base.Ui32(A)))
	bo = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(z)))
	if bo != 0 {
		goto I
	}
	bp = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(i(1))))
I:
	bq = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), base.Ui32(A)))
	if u(A) <= u(bq) {
		goto l
	}
	br = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), u(br))
l:
	h = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(h))
	W = 80
	Fn9018(m, c, W)
	a = m.M
	C = 1
	base.AtomicStore32_8(m, h, i(18666816), C)
	bs = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666824), 4))), base.Ui32(C)))
	bt = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666836), 4))), base.Ui32(C)))
	bu = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666832), 4))), base.Ui32(W)))
	bv = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666844), 4))), base.Ui32(W)))
	bw = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(18666840), 4))), base.Ui32(C)))
	if bw != 0 {
		goto J
	}
	bx = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666840), 4))), base.Ui32(i(1))))
J:
	by = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666848), 4))), base.Ui32(i(80))))
	if 79 < u(by) {
		goto K
	}
	aB = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aB, i(18666848), 4))), u(aB))
K:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = bz + 1
	bA = Fn9550(m, s)
	a = m.M
	goto c
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 9208, 4))) = e
	return y
i:
	return 0
j:
	y = 0
	goto G
b:
	bh = 1
	base.AtomicStore32_8(m, e, i(0), bh)
	goto j
k:
	ay = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(1))))
	if u(ay) < u(T) {
		au = ay
		goto E
	}
	goto b
	goto b
}
func Fn61853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var C u
	a := m.M
	var b, aE, aF, g, D, W, X, E, F, Y, Z, aG, d, aH, aI, G i
	var aJ, K, aa, ab, L, N, ac, ad, O, l, ae, aK, af, ag, aL, r i
	var ah, aM, n, s, o, ai, aN, aj, aO, aP, ak, c, aQ, k, t, aR i
	var aS, al, aT, aU, aV, aW, aX, am, aY, aZ, an, a0, ao, w, a1, a2 i
	var a3, a4, a5, a6, a7, a8, ap, a9, ba, aq, bb, e, bc, bd, P, be i
	var Q, ar, as, R, S, at, au, T, q, av, bf, aw, ax, bg, x, ay i
	var bh, f, bi, az, y, bj, bk, z, bl, bm, bn, bo, bp, bq, h, V i
	var A, br, bs, bt, bu, bv, bw, bx, aA, by, bz, bA, aB i
	var aC, aD j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aP, aR, aS, aT, aU, aW, a0, a7, a9, ba, bb, bj, bk, bl, bm, bo
	_, _, _, _, _, _ = br, bs, bt, bu, bw, bz
	b = l0
	aE = base.AtomicLoad32_8u(m, b, i(5))
	if aE != 1 {
		goto m
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = aF + 1
c:
	return 0
m:
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(76), 4)))))
	if g == 0 {
		goto a
	}
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4)))))
	W = D + g
	if u(D) < u(W) {
		E = D
		F = W
		goto n
	}
	X = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), u(X))
	E = X
	F = g
n:
	if u(F) <= u(E) {
		goto a
	}
	Y = E
o:
	Z = base.I32_rem_u_s(Y, g)
	aG = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b+148+Z<<2, i(0), 4)))))
	if d == aG {
		goto d
	}
	aH = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1200, 2))))
	aI = base.AtomicLoad32_8u(m, d, i(0))
	if aI != 0 {
		goto e
	}
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	aJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	K = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(1))))
	aa = K + G
	if u(K) < u(aa) {
		L = K
		N = aa
		goto p
	}
	ab = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), u(ab))
	L = ab
	N = G
p:
	if u(N) <= u(L) {
		goto f
	}
	ac = L
q:
	C++
	if C&8191 == 0 {
		base.SpinRelax()
	}
	ad = base.I32_rem_u_s(ac, G)
	O = aJ + ad*224
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O, i(4), 4)))))
	if l&3 != 0 {
		goto g
	}
	ae = l | 1
	aK = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, O, i(4), 4))), base.Ui32(l), base.Ui32(ae)))
	if aK != l {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = ae
	if l2 == 0 {
		goto r
	}
	aC = 16
	af = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = (base.I64_extend_i32_u(Z&65535)<<(uint(aC)%64)|base.I64_extend_i32_u(aH)<<32|base.I64_extend_i32_u(ad&af))<<(uint(aC)%64) | base.I64_extend_i32_u(i(u(l)>>2)&af)
r:
	r = O
s:
	if r == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = d
	return r
a:
	aM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(aM) <= u(g) {
		goto h
	}
	n = b + 1176
	s = g
	o = g<<2 + b + 148
t:
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if ai != 0 {
		e = ai
		goto u
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if aN&15 != 0 {
		goto v
	}
	aj = 0
	aO = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), base.Ui32(aj), base.Ui32(i(10))))
	if aO == aj {
		goto w
	}
v:
	aP = Fn9547(m, n, 0)
	a = m.M
w:
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if ak != 0 {
		aq = ak
		goto x
	}
	c = Fn9012(m, 80)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto i
	}
	base.MemoryFill(m, c, i(0), i(80))
	k = 0
	t = 1
	base.AtomicStore32_8(m, k, i(18666816), t)
	aR = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, k, i(18666820), 4))), base.Ui32(t)))
	aS = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, k, i(18666840), 4))), base.Ui32(t)))
	al = 80
	aT = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, k, i(18666828), 4))), base.Ui32(al)))
	aU = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, k, i(18666848), 4))), base.Ui32(al)))
	aV = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, k, i(18666836), 4))), base.Ui32(t)))
	if aV != 0 {
		goto y
	}
	aW = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666836), 4))), base.Ui32(i(1))))
y:
	aX = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666844), 4))), base.Ui32(i(80))))
	if 79 < u(aX) {
		goto z
	}
	am = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, am, i(18666844), 4))), u(am))
z:
	aY = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(s+1) < u(aY) {
		an = 256
		goto A
	}
	aZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(144), 4)))))
	an = aZ
A:
	a0 = 72
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4))), u(an))
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(1172), 4)))))
	w = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(w))
	a1 = 1
	base.AtomicStore32_8(m, c, w, a1)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), u(w))
	a2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	if a2 == w {
		goto B
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	a4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	a5 = Fn61769(m, a3, a4, 224, 32)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto i
	}
	a7 = 68
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(a5))
	a8 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	if a8 == 0 {
		goto C
	}
	ap = 0
	base.AtomicStore32_8(m, c, ap, ap)
B:
	a9 = 76
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(76), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), u(c))
	ba = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(76), 4))), base.Ui32(i(1))))
	aq = c
x:
	bb = Fn9550(m, n)
	a = m.M
	e = aq
u:
	bc = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1200, 2))))
	bd = base.AtomicLoad32_8u(m, e, i(0))
	if bd != 0 {
		goto j
	}
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	be = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	Q = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(1))))
	ar = Q + P
	if u(Q) < u(ar) {
		R = Q
		S = ar
		goto D
	}
	as = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), u(as))
	R = as
	S = P
D:
	if u(S) <= u(R) {
		goto b
	}
	at = R
E:
	C++
	if C&8191 == 0 {
		base.SpinRelax()
	}
	au = base.I32_rem_u_s(at, P)
	T = be + au*224
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, T, i(4), 4)))))
	if q&3 != 0 {
		goto k
	}
	av = q | 1
	bf = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, T, i(4), 4))), base.Ui32(q), base.Ui32(av)))
	if bf != q {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = av
	if l2 == 0 {
		goto F
	}
	aD = 16
	aw = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = (base.I64_extend_i32_u(s&65535)<<(uint(aD)%64)|base.I64_extend_i32_u(bc)<<32|base.I64_extend_i32_u(au&aw))<<(uint(aD)%64) | base.I64_extend_i32_u(i(u(q)>>2)&aw)
F:
	x = T
G:
	if x != 0 {
		goto H
	}
	ay = s + 1
	bh = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(bh) <= u(ay) {
		goto h
	}
	s = ay
	o = o + 4
	goto t
d:
	ah = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), base.Ui32(i(1))))
	if u(ah) < u(F) {
		Y = ah
		goto o
	}
	goto a
e:
	r = 0
	goto s
f:
	aL = 1
	base.AtomicStore32_8(m, d, i(0), aL)
	goto e
g:
	ag = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(1))))
	if u(ag) < u(N) {
		ac = ag
		goto q
	}
	goto f
h:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aB = 1
	*I(p.Add(a, u(b))) = bA + aB
	base.AtomicStore32_8(m, b, i(5), aB)
	goto c
C:
	f = *I(p.Add(a, u(ao)))
	bi = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	if az == 0 {
		goto l
	}
	Fn9058(m, az)
	a = m.M
	y = 1
	base.AtomicStore32_8(m, f, i(192), y)
	bj = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(200), 4))), base.Ui32(y)))
	bk = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(212), 4))), base.Ui32(y)))
	z = 224 * bi
	bl = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(208), 4))), base.Ui32(z)))
	bm = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(220), 4))), base.Ui32(z)))
	bn = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(y)))
	if bn != 0 {
		goto I
	}
	bo = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(i(1))))
I:
	bp = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), base.Ui32(z)))
	if u(z) <= u(bp) {
		goto l
	}
	bq = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), u(bq))
l:
	h = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(h))
	V = 80
	Fn9018(m, c, V)
	a = m.M
	A = 1
	base.AtomicStore32_8(m, h, i(18666816), A)
	br = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666824), 4))), base.Ui32(A)))
	bs = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666836), 4))), base.Ui32(A)))
	bt = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666832), 4))), base.Ui32(V)))
	bu = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666844), 4))), base.Ui32(V)))
	bv = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(18666840), 4))), base.Ui32(A)))
	if bv != 0 {
		goto J
	}
	bw = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666840), 4))), base.Ui32(i(1))))
J:
	bx = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666848), 4))), base.Ui32(i(80))))
	if 79 < u(bx) {
		goto K
	}
	aA = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aA, i(18666848), 4))), u(aA))
K:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = by + 1
	bz = Fn9550(m, n)
	a = m.M
	goto c
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = e
	return x
i:
	return 0
j:
	x = 0
	goto G
b:
	bg = 1
	base.AtomicStore32_8(m, e, i(0), bg)
	goto j
k:
	ax = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(1))))
	if u(ax) < u(S) {
		at = ax
		goto E
	}
	goto b
	goto b
}
func Fn61857(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var D u
	a := m.M
	var b, aF, aG, g, E, X, Y, F, G, Z, aa, aH, d, aI, aJ, K i
	var aK, L, ab, ac, N, O, ad, ae, P, n, af, aL, ag, ah, aM, r i
	var ai, aN, s, t, o, aj, aO, ak, aP, aQ, al, c, aR, l, w, aS i
	var aT, am, aU, aV, aW, aX, aY, an, aZ, a0, ao, a1, ap, x, a2, a3 i
	var a4, a5, a6, a7, a8, a9, aq, ba, bb, ar, bc, e, bd, be, Q, bf i
	var R, as, at, S, T, au, av, V, q, aw, bg, ax, ay, bh, y, az i
	var bi, f, bj, aA, z, bk, bl, A, bm, bn, bo, bp, bq, br, h, W i
	var C, bs, bt, bu, bv, bw, bx, by, aB, bz, bA, bB, aC i
	var aD, aE j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aQ, aS, aT, aU, aV, aX, a1, a8, ba, bb, bc, bk, bl, bm, bn, bp
	_, _, _, _, _, _ = bs, bt, bu, bv, bx, bA
	b = l0
	aF = base.AtomicLoad32_8u(m, b, i(5))
	if aF != 1 {
		goto m
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = aG + 1
c:
	return 0
m:
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(76), 4)))))
	if g == 0 {
		goto a
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4)))))
	X = E + g
	if u(E) < u(X) {
		F = E
		G = X
		goto n
	}
	Y = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), u(Y))
	F = Y
	G = g
n:
	if u(G) <= u(F) {
		goto a
	}
	Z = F
o:
	aa = base.I32_rem_u_s(Z, g)
	aH = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b+148+aa<<2, i(0), 4)))))
	if d == aH {
		goto d
	}
	aI = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4272, 2))))
	aJ = base.AtomicLoad32_8u(m, d, i(0))
	if aJ != 0 {
		goto e
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	aK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	L = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(1))))
	ab = L + K
	if u(L) < u(ab) {
		N = L
		O = ab
		goto p
	}
	ac = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), u(ac))
	N = ac
	O = K
p:
	if u(O) <= u(N) {
		goto f
	}
	ad = N
q:
	D++
	if D&8191 == 0 {
		base.SpinRelax()
	}
	ae = base.I32_rem_u_s(ad, K)
	P = aK + ae<<9
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, P, i(0), 4)))))
	if n&3 != 0 {
		goto g
	}
	af = n | 1
	aL = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, P, i(0), 4))), base.Ui32(n), base.Ui32(af)))
	if aL != n {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = af
	if l2 == 0 {
		goto r
	}
	aD = 16
	ag = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = (base.I64_extend_i32_u(aa&65535)<<(uint(aD)%64)|base.I64_extend_i32_u(aI)<<32|base.I64_extend_i32_u(ae&ag))<<(uint(aD)%64) | base.I64_extend_i32_u(i(u(n)>>2)&ag)
r:
	r = P
s:
	if r == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = d
	return r
a:
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(aN) <= u(g) {
		goto h
	}
	s = b + 4248
	t = g
	o = g<<2 + b + 148
t:
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if aj != 0 {
		e = aj
		goto u
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+i(k[60]))), 0, 1))))
	if aO&15 != 0 {
		goto v
	}
	ak = 0
	aP = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(ak), base.Ui32(i(10))))
	if aP == ak {
		goto w
	}
v:
	aQ = Fn9547(m, s, 0)
	a = m.M
w:
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if al != 0 {
		ar = al
		goto x
	}
	c = Fn9012(m, 80)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto i
	}
	base.MemoryFill(m, c, i(0), i(80))
	l = 0
	w = 1
	base.AtomicStore32_8(m, l, i(18666816), w)
	aS = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666820), 4))), base.Ui32(w)))
	aT = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666840), 4))), base.Ui32(w)))
	am = 80
	aU = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666828), 4))), base.Ui32(am)))
	aV = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666848), 4))), base.Ui32(am)))
	aW = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l, i(18666836), 4))), base.Ui32(w)))
	if aW != 0 {
		goto y
	}
	aX = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666836), 4))), base.Ui32(i(1))))
y:
	aY = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666844), 4))), base.Ui32(i(80))))
	if 79 < u(aY) {
		goto z
	}
	an = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, an, i(18666844), 4))), u(an))
z:
	aZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(t+1) < u(aZ) {
		ao = 1024
		goto A
	}
	a0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(144), 4)))))
	ao = a0
A:
	a1 = 72
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4))), u(ao))
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(4244), 4)))))
	x = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(x))
	a2 = 1
	base.AtomicStore32_8(m, c, x, a2)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), u(x))
	a3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	if a3 == x {
		goto B
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	a5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	a6 = Fn61769(m, a4, a5, 512, 32)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto i
	}
	a8 = 68
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(a6))
	a9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	if a9 == 0 {
		goto C
	}
	aq = 0
	base.AtomicStore32_8(m, c, aq, aq)
B:
	ba = 76
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(76), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), u(c))
	bb = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(76), 4))), base.Ui32(i(1))))
	ar = c
x:
	bc = Fn9550(m, s)
	a = m.M
	e = ar
u:
	bd = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4272, 2))))
	be = base.AtomicLoad32_8u(m, e, i(0))
	if be != 0 {
		goto j
	}
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	bf = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	R = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(1))))
	as = R + Q
	if u(R) < u(as) {
		S = R
		T = as
		goto D
	}
	at = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), u(at))
	S = at
	T = Q
D:
	if u(T) <= u(S) {
		goto b
	}
	au = S
E:
	D++
	if D&8191 == 0 {
		base.SpinRelax()
	}
	av = base.I32_rem_u_s(au, Q)
	V = bf + av<<9
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4)))))
	if q&3 != 0 {
		goto k
	}
	aw = q | 1
	bg = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4))), base.Ui32(q), base.Ui32(aw)))
	if bg != q {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = aw
	if l2 == 0 {
		goto F
	}
	aE = 16
	ax = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = (base.I64_extend_i32_u(t&65535)<<(uint(aE)%64)|base.I64_extend_i32_u(bd)<<32|base.I64_extend_i32_u(av&ax))<<(uint(aE)%64) | base.I64_extend_i32_u(i(u(q)>>2)&ax)
F:
	y = V
G:
	if y != 0 {
		goto H
	}
	az = t + 1
	bi = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(bi) <= u(az) {
		goto h
	}
	t = az
	o = o + 4
	goto t
d:
	ai = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), base.Ui32(i(1))))
	if u(ai) < u(G) {
		Z = ai
		goto o
	}
	goto a
e:
	r = 0
	goto s
f:
	aM = 1
	base.AtomicStore32_8(m, d, i(0), aM)
	goto e
g:
	ah = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(1))))
	if u(ah) < u(O) {
		ad = ah
		goto q
	}
	goto f
h:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aC = 1
	*I(p.Add(a, u(b))) = bB + aC
	base.AtomicStore32_8(m, b, i(5), aC)
	goto c
C:
	f = *I(p.Add(a, u(ap)))
	bj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	if aA == 0 {
		goto l
	}
	Fn9058(m, aA)
	a = m.M
	z = 1
	base.AtomicStore32_8(m, f, i(192), z)
	bk = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(200), 4))), base.Ui32(z)))
	bl = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(212), 4))), base.Ui32(z)))
	A = 512 * bj
	bm = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(208), 4))), base.Ui32(A)))
	bn = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(220), 4))), base.Ui32(A)))
	bo = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(z)))
	if bo != 0 {
		goto I
	}
	bp = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(i(1))))
I:
	bq = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), base.Ui32(A)))
	if u(A) <= u(bq) {
		goto l
	}
	br = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), u(br))
l:
	h = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(h))
	W = 80
	Fn9018(m, c, W)
	a = m.M
	C = 1
	base.AtomicStore32_8(m, h, i(18666816), C)
	bs = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666824), 4))), base.Ui32(C)))
	bt = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666836), 4))), base.Ui32(C)))
	bu = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666832), 4))), base.Ui32(W)))
	bv = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666844), 4))), base.Ui32(W)))
	bw = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(18666840), 4))), base.Ui32(C)))
	if bw != 0 {
		goto J
	}
	bx = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666840), 4))), base.Ui32(i(1))))
J:
	by = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666848), 4))), base.Ui32(i(80))))
	if 79 < u(by) {
		goto K
	}
	aB = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aB, i(18666848), 4))), u(aB))
K:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = bz + 1
	bA = Fn9550(m, s)
	a = m.M
	goto c
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4))) = e
	return y
i:
	return 0
j:
	y = 0
	goto G
b:
	bh = 1
	base.AtomicStore32_8(m, e, i(0), bh)
	goto j
k:
	ay = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(1))))
	if u(ay) < u(T) {
		au = ay
		goto E
	}
	goto b
	goto b
}
func Fn61921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var D u
	a := m.M
	var b, aF, aG, g, E, X, Y, F, G, Z, aa, aH, d, aI, aJ, K i
	var aK, L, ab, ac, N, O, ad, ae, P, n, af, aL, ag, ah, aM, r i
	var ai, aN, s, t, o, aj, aO, ak, aP, aQ, al, c, aR, l, w, aS i
	var aT, am, aU, aV, aW, aX, aY, an, aZ, a0, ao, a1, ap, x, a2, a3 i
	var a4, a5, a6, a7, a8, a9, aq, ba, bb, ar, bc, e, bd, be, Q, bf i
	var R, as, at, S, T, au, av, V, q, aw, bg, ax, ay, bh, y, az i
	var bi, f, bj, aA, z, bk, bl, A, bm, bn, bo, bp, bq, br, h, W i
	var C, bs, bt, bu, bv, bw, bx, by, aB, bz, bA, bB, aC i
	var aD, aE j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aQ, aS, aT, aU, aV, aX, a1, a8, ba, bb, bc, bk, bl, bm, bn, bp
	_, _, _, _, _, _ = bs, bt, bu, bv, bx, bA
	b = l0
	aF = base.AtomicLoad32_8u(m, b, i(5))
	if aF != 1 {
		goto m
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = aG + 1
c:
	return 0
m:
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(76), 4)))))
	if g == 0 {
		goto a
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4)))))
	X = E + g
	if u(E) < u(X) {
		F = E
		G = X
		goto n
	}
	Y = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), u(Y))
	F = Y
	G = g
n:
	if u(G) <= u(F) {
		goto a
	}
	Z = F
o:
	aa = base.I32_rem_u_s(Z, g)
	aH = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b+148+aa<<2, i(0), 4)))))
	if d == aH {
		goto d
	}
	aI = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 16560, 2))))
	aJ = base.AtomicLoad32_8u(m, d, i(0))
	if aJ != 0 {
		goto e
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	aK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	L = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(1))))
	ab = L + K
	if u(L) < u(ab) {
		N = L
		O = ab
		goto p
	}
	ac = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), u(ac))
	N = ac
	O = K
p:
	if u(O) <= u(N) {
		goto f
	}
	ad = N
q:
	D++
	if D&8191 == 0 {
		base.SpinRelax()
	}
	ae = base.I32_rem_u_s(ad, K)
	P = aK + ae*336
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, P, i(0), 4)))))
	if n&3 != 0 {
		goto g
	}
	af = n | 1
	aL = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, P, i(0), 4))), base.Ui32(n), base.Ui32(af)))
	if aL != n {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = af
	if l2 == 0 {
		goto r
	}
	aD = 16
	ag = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = (base.I64_extend_i32_u(aa&65535)<<(uint(aD)%64)|base.I64_extend_i32_u(aI)<<32|base.I64_extend_i32_u(ae&ag))<<(uint(aD)%64) | base.I64_extend_i32_u(i(u(n)>>2)&ag)
r:
	r = P
s:
	if r == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 332, 4))) = d
	return r
a:
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(aN) <= u(g) {
		goto h
	}
	s = b + 16536
	t = g
	o = g<<2 + b + 148
t:
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if aj != 0 {
		e = aj
		goto u
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+i(k[61]))), 0, 1))))
	if aO&15 != 0 {
		goto v
	}
	ak = 0
	aP = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(ak), base.Ui32(i(10))))
	if aP == ak {
		goto w
	}
v:
	aQ = Fn9547(m, s, 0)
	a = m.M
w:
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if al != 0 {
		ar = al
		goto x
	}
	c = Fn9012(m, 80)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto i
	}
	base.MemoryFill(m, c, i(0), i(80))
	l = 0
	w = 1
	base.AtomicStore32_8(m, l, i(18666816), w)
	aS = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666820), 4))), base.Ui32(w)))
	aT = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666840), 4))), base.Ui32(w)))
	am = 80
	aU = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666828), 4))), base.Ui32(am)))
	aV = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666848), 4))), base.Ui32(am)))
	aW = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l, i(18666836), 4))), base.Ui32(w)))
	if aW != 0 {
		goto y
	}
	aX = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666836), 4))), base.Ui32(i(1))))
y:
	aY = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666844), 4))), base.Ui32(i(80))))
	if 79 < u(aY) {
		goto z
	}
	an = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, an, i(18666844), 4))), u(an))
z:
	aZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(t+1) < u(aZ) {
		ao = 4096
		goto A
	}
	a0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(144), 4)))))
	ao = a0
A:
	a1 = 72
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4))), u(ao))
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(16532), 4)))))
	x = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(x))
	a2 = 1
	base.AtomicStore32_8(m, c, x, a2)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), u(x))
	a3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	if a3 == x {
		goto B
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	a5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	a6 = Fn61769(m, a4, a5, 336, 32)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto i
	}
	a8 = 68
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(a6))
	a9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	if a9 == 0 {
		goto C
	}
	aq = 0
	base.AtomicStore32_8(m, c, aq, aq)
B:
	ba = 76
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(76), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), u(c))
	bb = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(76), 4))), base.Ui32(i(1))))
	ar = c
x:
	bc = Fn9550(m, s)
	a = m.M
	e = ar
u:
	bd = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 16560, 2))))
	be = base.AtomicLoad32_8u(m, e, i(0))
	if be != 0 {
		goto j
	}
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	bf = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	R = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(1))))
	as = R + Q
	if u(R) < u(as) {
		S = R
		T = as
		goto D
	}
	at = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), u(at))
	S = at
	T = Q
D:
	if u(T) <= u(S) {
		goto b
	}
	au = S
E:
	D++
	if D&8191 == 0 {
		base.SpinRelax()
	}
	av = base.I32_rem_u_s(au, Q)
	V = bf + av*336
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4)))))
	if q&3 != 0 {
		goto k
	}
	aw = q | 1
	bg = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4))), base.Ui32(q), base.Ui32(aw)))
	if bg != q {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = aw
	if l2 == 0 {
		goto F
	}
	aE = 16
	ax = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = (base.I64_extend_i32_u(t&65535)<<(uint(aE)%64)|base.I64_extend_i32_u(bd)<<32|base.I64_extend_i32_u(av&ax))<<(uint(aE)%64) | base.I64_extend_i32_u(i(u(q)>>2)&ax)
F:
	y = V
G:
	if y != 0 {
		goto H
	}
	az = t + 1
	bi = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(bi) <= u(az) {
		goto h
	}
	t = az
	o = o + 4
	goto t
d:
	ai = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), base.Ui32(i(1))))
	if u(ai) < u(G) {
		Z = ai
		goto o
	}
	goto a
e:
	r = 0
	goto s
f:
	aM = 1
	base.AtomicStore32_8(m, d, i(0), aM)
	goto e
g:
	ah = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(1))))
	if u(ah) < u(O) {
		ad = ah
		goto q
	}
	goto f
h:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aC = 1
	*I(p.Add(a, u(b))) = bB + aC
	base.AtomicStore32_8(m, b, i(5), aC)
	goto c
C:
	f = *I(p.Add(a, u(ap)))
	bj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	if aA == 0 {
		goto l
	}
	Fn9058(m, aA)
	a = m.M
	z = 1
	base.AtomicStore32_8(m, f, i(192), z)
	bk = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(200), 4))), base.Ui32(z)))
	bl = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(212), 4))), base.Ui32(z)))
	A = 336 * bj
	bm = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(208), 4))), base.Ui32(A)))
	bn = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(220), 4))), base.Ui32(A)))
	bo = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(z)))
	if bo != 0 {
		goto I
	}
	bp = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(i(1))))
I:
	bq = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), base.Ui32(A)))
	if u(A) <= u(bq) {
		goto l
	}
	br = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), u(br))
l:
	h = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(h))
	W = 80
	Fn9018(m, c, W)
	a = m.M
	C = 1
	base.AtomicStore32_8(m, h, i(18666816), C)
	bs = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666824), 4))), base.Ui32(C)))
	bt = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666836), 4))), base.Ui32(C)))
	bu = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666832), 4))), base.Ui32(W)))
	bv = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666844), 4))), base.Ui32(W)))
	bw = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(18666840), 4))), base.Ui32(C)))
	if bw != 0 {
		goto J
	}
	bx = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666840), 4))), base.Ui32(i(1))))
J:
	by = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666848), 4))), base.Ui32(i(80))))
	if 79 < u(by) {
		goto K
	}
	aB = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aB, i(18666848), 4))), u(aB))
K:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = bz + 1
	bA = Fn9550(m, s)
	a = m.M
	goto c
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 332, 4))) = e
	return y
i:
	return 0
j:
	y = 0
	goto G
b:
	bh = 1
	base.AtomicStore32_8(m, e, i(0), bh)
	goto j
k:
	ay = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(1))))
	if u(ay) < u(T) {
		au = ay
		goto E
	}
	goto b
	goto b
}
func Fn61924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var D u
	a := m.M
	var b, aF, aG, g, E, X, Y, F, G, Z, aa, aH, d, aI, aJ, K i
	var aK, L, ab, ac, N, O, ad, ae, P, n, af, aL, ag, ah, aM, r i
	var ai, aN, s, t, o, aj, aO, ak, aP, aQ, al, c, aR, l, w, aS i
	var aT, am, aU, aV, aW, aX, aY, an, aZ, a0, ao, a1, ap, x, a2, a3 i
	var a4, a5, a6, a7, a8, a9, aq, ba, bb, ar, bc, e, bd, be, Q, bf i
	var R, as, at, S, T, au, av, V, q, aw, bg, ax, ay, bh, y, az i
	var bi, f, bj, aA, z, bk, bl, A, bm, bn, bo, bp, bq, br, h, W i
	var C, bs, bt, bu, bv, bw, bx, by, aB, bz, bA, bB, aC i
	var aD, aE j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aQ, aS, aT, aU, aV, aX, a1, a8, ba, bb, bc, bk, bl, bm, bn, bp
	_, _, _, _, _, _ = bs, bt, bu, bv, bx, bA
	b = l0
	aF = base.AtomicLoad32_8u(m, b, i(5))
	if aF != 1 {
		goto m
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = aG + 1
c:
	return 0
m:
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(76), 4)))))
	if g == 0 {
		goto a
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4)))))
	X = E + g
	if u(E) < u(X) {
		F = E
		G = X
		goto n
	}
	Y = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), u(Y))
	F = Y
	G = g
n:
	if u(G) <= u(F) {
		goto a
	}
	Z = F
o:
	aa = base.I32_rem_u_s(Z, g)
	aH = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b+148+aa<<2, i(0), 4)))))
	if d == aH {
		goto d
	}
	aI = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 32944, 2))))
	aJ = base.AtomicLoad32_8u(m, d, i(0))
	if aJ != 0 {
		goto e
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	aK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	L = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(1))))
	ab = L + K
	if u(L) < u(ab) {
		N = L
		O = ab
		goto p
	}
	ac = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), u(ac))
	N = ac
	O = K
p:
	if u(O) <= u(N) {
		goto f
	}
	ad = N
q:
	D++
	if D&8191 == 0 {
		base.SpinRelax()
	}
	ae = base.I32_rem_u_s(ad, K)
	P = aK + ae*344
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, P, i(0), 4)))))
	if n&3 != 0 {
		goto g
	}
	af = n | 1
	aL = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, P, i(0), 4))), base.Ui32(n), base.Ui32(af)))
	if aL != n {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = af
	if l2 == 0 {
		goto r
	}
	aD = 16
	ag = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = (base.I64_extend_i32_u(aa&65535)<<(uint(aD)%64)|base.I64_extend_i32_u(aI)<<32|base.I64_extend_i32_u(ae&ag))<<(uint(aD)%64) | base.I64_extend_i32_u(i(u(n)>>2)&ag)
r:
	r = P
s:
	if r == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 340, 4))) = d
	return r
a:
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(aN) <= u(g) {
		goto h
	}
	s = b + 32920
	t = g
	o = g<<2 + b + 148
t:
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if aj != 0 {
		e = aj
		goto u
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+i(k[62]))), 0, 1))))
	if aO&15 != 0 {
		goto v
	}
	ak = 0
	aP = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(ak), base.Ui32(i(10))))
	if aP == ak {
		goto w
	}
v:
	aQ = Fn9547(m, s, 0)
	a = m.M
w:
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if al != 0 {
		ar = al
		goto x
	}
	c = Fn9012(m, 80)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto i
	}
	base.MemoryFill(m, c, i(0), i(80))
	l = 0
	w = 1
	base.AtomicStore32_8(m, l, i(18666816), w)
	aS = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666820), 4))), base.Ui32(w)))
	aT = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666840), 4))), base.Ui32(w)))
	am = 80
	aU = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666828), 4))), base.Ui32(am)))
	aV = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666848), 4))), base.Ui32(am)))
	aW = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l, i(18666836), 4))), base.Ui32(w)))
	if aW != 0 {
		goto y
	}
	aX = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666836), 4))), base.Ui32(i(1))))
y:
	aY = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666844), 4))), base.Ui32(i(80))))
	if 79 < u(aY) {
		goto z
	}
	an = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, an, i(18666844), 4))), u(an))
z:
	aZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(t+1) < u(aZ) {
		ao = 8192
		goto A
	}
	a0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(144), 4)))))
	ao = a0
A:
	a1 = 72
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4))), u(ao))
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(32916), 4)))))
	x = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(x))
	a2 = 1
	base.AtomicStore32_8(m, c, x, a2)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), u(x))
	a3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	if a3 == x {
		goto B
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	a5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	a6 = Fn61769(m, a4, a5, 344, 32)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto i
	}
	a8 = 68
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(a6))
	a9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	if a9 == 0 {
		goto C
	}
	aq = 0
	base.AtomicStore32_8(m, c, aq, aq)
B:
	ba = 76
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(76), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), u(c))
	bb = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(76), 4))), base.Ui32(i(1))))
	ar = c
x:
	bc = Fn9550(m, s)
	a = m.M
	e = ar
u:
	bd = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 32944, 2))))
	be = base.AtomicLoad32_8u(m, e, i(0))
	if be != 0 {
		goto j
	}
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	bf = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	R = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(1))))
	as = R + Q
	if u(R) < u(as) {
		S = R
		T = as
		goto D
	}
	at = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), u(at))
	S = at
	T = Q
D:
	if u(T) <= u(S) {
		goto b
	}
	au = S
E:
	D++
	if D&8191 == 0 {
		base.SpinRelax()
	}
	av = base.I32_rem_u_s(au, Q)
	V = bf + av*344
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4)))))
	if q&3 != 0 {
		goto k
	}
	aw = q | 1
	bg = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4))), base.Ui32(q), base.Ui32(aw)))
	if bg != q {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = aw
	if l2 == 0 {
		goto F
	}
	aE = 16
	ax = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = (base.I64_extend_i32_u(t&65535)<<(uint(aE)%64)|base.I64_extend_i32_u(bd)<<32|base.I64_extend_i32_u(av&ax))<<(uint(aE)%64) | base.I64_extend_i32_u(i(u(q)>>2)&ax)
F:
	y = V
G:
	if y != 0 {
		goto H
	}
	az = t + 1
	bi = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(bi) <= u(az) {
		goto h
	}
	t = az
	o = o + 4
	goto t
d:
	ai = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), base.Ui32(i(1))))
	if u(ai) < u(G) {
		Z = ai
		goto o
	}
	goto a
e:
	r = 0
	goto s
f:
	aM = 1
	base.AtomicStore32_8(m, d, i(0), aM)
	goto e
g:
	ah = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(1))))
	if u(ah) < u(O) {
		ad = ah
		goto q
	}
	goto f
h:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aC = 1
	*I(p.Add(a, u(b))) = bB + aC
	base.AtomicStore32_8(m, b, i(5), aC)
	goto c
C:
	f = *I(p.Add(a, u(ap)))
	bj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	if aA == 0 {
		goto l
	}
	Fn9058(m, aA)
	a = m.M
	z = 1
	base.AtomicStore32_8(m, f, i(192), z)
	bk = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(200), 4))), base.Ui32(z)))
	bl = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(212), 4))), base.Ui32(z)))
	A = 344 * bj
	bm = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(208), 4))), base.Ui32(A)))
	bn = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(220), 4))), base.Ui32(A)))
	bo = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(z)))
	if bo != 0 {
		goto I
	}
	bp = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(i(1))))
I:
	bq = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), base.Ui32(A)))
	if u(A) <= u(bq) {
		goto l
	}
	br = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), u(br))
l:
	h = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(h))
	W = 80
	Fn9018(m, c, W)
	a = m.M
	C = 1
	base.AtomicStore32_8(m, h, i(18666816), C)
	bs = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666824), 4))), base.Ui32(C)))
	bt = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666836), 4))), base.Ui32(C)))
	bu = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666832), 4))), base.Ui32(W)))
	bv = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666844), 4))), base.Ui32(W)))
	bw = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(18666840), 4))), base.Ui32(C)))
	if bw != 0 {
		goto J
	}
	bx = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666840), 4))), base.Ui32(i(1))))
J:
	by = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666848), 4))), base.Ui32(i(80))))
	if 79 < u(by) {
		goto K
	}
	aB = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aB, i(18666848), 4))), u(aB))
K:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = bz + 1
	bA = Fn9550(m, s)
	a = m.M
	goto c
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 340, 4))) = e
	return y
i:
	return 0
j:
	y = 0
	goto G
b:
	bh = 1
	base.AtomicStore32_8(m, e, i(0), bh)
	goto j
k:
	ay = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(1))))
	if u(ay) < u(T) {
		au = ay
		goto E
	}
	goto b
	goto b
}
func Fn62105(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var D u
	a := m.M
	var b, aF, aG, g, E, X, Y, F, G, Z, aa, aH, d, aI, aJ, K i
	var aK, L, ab, ac, N, O, ad, ae, P, n, af, aL, ag, ah, aM, r i
	var ai, aN, s, t, o, aj, aO, ak, aP, aQ, al, c, aR, l, w, aS i
	var aT, am, aU, aV, aW, aX, aY, an, aZ, a0, ao, a1, ap, x, a2, a3 i
	var a4, a5, a6, a7, a8, a9, aq, ba, bb, ar, bc, e, bd, be, Q, bf i
	var R, as, at, S, T, au, av, V, q, aw, bg, ax, ay, bh, y, az i
	var bi, f, bj, aA, z, bk, bl, A, bm, bn, bo, bp, bq, br, h, W i
	var C, bs, bt, bu, bv, bw, bx, by, aB, bz, bA, bB, aC i
	var aD, aE j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aQ, aS, aT, aU, aV, aX, a1, a8, ba, bb, bc, bk, bl, bm, bn, bp
	_, _, _, _, _, _ = bs, bt, bu, bv, bx, bA
	b = l0
	aF = base.AtomicLoad32_8u(m, b, i(5))
	if aF != 1 {
		goto m
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = aG + 1
c:
	return 0
m:
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(76), 4)))))
	if g == 0 {
		goto a
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4)))))
	X = E + g
	if u(E) < u(X) {
		F = E
		G = X
		goto n
	}
	Y = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), u(Y))
	F = Y
	G = g
n:
	if u(G) <= u(F) {
		goto a
	}
	Z = F
o:
	aa = base.I32_rem_u_s(Z, g)
	aH = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b+148+aa<<2, i(0), 4)))))
	if d == aH {
		goto d
	}
	aI = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4272, 2))))
	aJ = base.AtomicLoad32_8u(m, d, i(0))
	if aJ != 0 {
		goto e
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	aK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	L = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(1))))
	ab = L + K
	if u(L) < u(ab) {
		N = L
		O = ab
		goto p
	}
	ac = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), u(ac))
	N = ac
	O = K
p:
	if u(O) <= u(N) {
		goto f
	}
	ad = N
q:
	D++
	if D&8191 == 0 {
		base.SpinRelax()
	}
	ae = base.I32_rem_u_s(ad, K)
	P = aK + ae<<9
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, P, i(0), 4)))))
	if n&3 != 0 {
		goto g
	}
	af = n | 1
	aL = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, P, i(0), 4))), base.Ui32(n), base.Ui32(af)))
	if aL != n {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = af
	if l2 == 0 {
		goto r
	}
	aD = 16
	ag = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = (base.I64_extend_i32_u(aa&65535)<<(uint(aD)%64)|base.I64_extend_i32_u(aI)<<32|base.I64_extend_i32_u(ae&ag))<<(uint(aD)%64) | base.I64_extend_i32_u(i(u(n)>>2)&ag)
r:
	r = P
s:
	if r == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 468, 4))) = d
	return r
a:
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(aN) <= u(g) {
		goto h
	}
	s = b + 4248
	t = g
	o = g<<2 + b + 148
t:
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if aj != 0 {
		e = aj
		goto u
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+i(k[60]))), 0, 1))))
	if aO&15 != 0 {
		goto v
	}
	ak = 0
	aP = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(ak), base.Ui32(i(10))))
	if aP == ak {
		goto w
	}
v:
	aQ = Fn9547(m, s, 0)
	a = m.M
w:
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if al != 0 {
		ar = al
		goto x
	}
	c = Fn9012(m, 80)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto i
	}
	base.MemoryFill(m, c, i(0), i(80))
	l = 0
	w = 1
	base.AtomicStore32_8(m, l, i(18666816), w)
	aS = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666820), 4))), base.Ui32(w)))
	aT = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666840), 4))), base.Ui32(w)))
	am = 80
	aU = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666828), 4))), base.Ui32(am)))
	aV = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666848), 4))), base.Ui32(am)))
	aW = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l, i(18666836), 4))), base.Ui32(w)))
	if aW != 0 {
		goto y
	}
	aX = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666836), 4))), base.Ui32(i(1))))
y:
	aY = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666844), 4))), base.Ui32(i(80))))
	if 79 < u(aY) {
		goto z
	}
	an = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, an, i(18666844), 4))), u(an))
z:
	aZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(t+1) < u(aZ) {
		ao = 128
		goto A
	}
	a0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(144), 4)))))
	ao = a0
A:
	a1 = 72
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4))), u(ao))
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(4244), 4)))))
	x = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(x))
	a2 = 1
	base.AtomicStore32_8(m, c, x, a2)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), u(x))
	a3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	if a3 == x {
		goto B
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	a5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	a6 = Fn61769(m, a4, a5, 512, 32)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto i
	}
	a8 = 68
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(a6))
	a9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	if a9 == 0 {
		goto C
	}
	aq = 0
	base.AtomicStore32_8(m, c, aq, aq)
B:
	ba = 76
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(76), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), u(c))
	bb = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(76), 4))), base.Ui32(i(1))))
	ar = c
x:
	bc = Fn9550(m, s)
	a = m.M
	e = ar
u:
	bd = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4272, 2))))
	be = base.AtomicLoad32_8u(m, e, i(0))
	if be != 0 {
		goto j
	}
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	bf = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	R = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(1))))
	as = R + Q
	if u(R) < u(as) {
		S = R
		T = as
		goto D
	}
	at = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), u(at))
	S = at
	T = Q
D:
	if u(T) <= u(S) {
		goto b
	}
	au = S
E:
	D++
	if D&8191 == 0 {
		base.SpinRelax()
	}
	av = base.I32_rem_u_s(au, Q)
	V = bf + av<<9
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4)))))
	if q&3 != 0 {
		goto k
	}
	aw = q | 1
	bg = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4))), base.Ui32(q), base.Ui32(aw)))
	if bg != q {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = aw
	if l2 == 0 {
		goto F
	}
	aE = 16
	ax = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = (base.I64_extend_i32_u(t&65535)<<(uint(aE)%64)|base.I64_extend_i32_u(bd)<<32|base.I64_extend_i32_u(av&ax))<<(uint(aE)%64) | base.I64_extend_i32_u(i(u(q)>>2)&ax)
F:
	y = V
G:
	if y != 0 {
		goto H
	}
	az = t + 1
	bi = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(bi) <= u(az) {
		goto h
	}
	t = az
	o = o + 4
	goto t
d:
	ai = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), base.Ui32(i(1))))
	if u(ai) < u(G) {
		Z = ai
		goto o
	}
	goto a
e:
	r = 0
	goto s
f:
	aM = 1
	base.AtomicStore32_8(m, d, i(0), aM)
	goto e
g:
	ah = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(1))))
	if u(ah) < u(O) {
		ad = ah
		goto q
	}
	goto f
h:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aC = 1
	*I(p.Add(a, u(b))) = bB + aC
	base.AtomicStore32_8(m, b, i(5), aC)
	goto c
C:
	f = *I(p.Add(a, u(ap)))
	bj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	if aA == 0 {
		goto l
	}
	Fn9058(m, aA)
	a = m.M
	z = 1
	base.AtomicStore32_8(m, f, i(192), z)
	bk = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(200), 4))), base.Ui32(z)))
	bl = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(212), 4))), base.Ui32(z)))
	A = 512 * bj
	bm = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(208), 4))), base.Ui32(A)))
	bn = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(220), 4))), base.Ui32(A)))
	bo = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(z)))
	if bo != 0 {
		goto I
	}
	bp = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(i(1))))
I:
	bq = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), base.Ui32(A)))
	if u(A) <= u(bq) {
		goto l
	}
	br = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), u(br))
l:
	h = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(h))
	W = 80
	Fn9018(m, c, W)
	a = m.M
	C = 1
	base.AtomicStore32_8(m, h, i(18666816), C)
	bs = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666824), 4))), base.Ui32(C)))
	bt = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666836), 4))), base.Ui32(C)))
	bu = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666832), 4))), base.Ui32(W)))
	bv = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666844), 4))), base.Ui32(W)))
	bw = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(18666840), 4))), base.Ui32(C)))
	if bw != 0 {
		goto J
	}
	bx = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666840), 4))), base.Ui32(i(1))))
J:
	by = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666848), 4))), base.Ui32(i(80))))
	if 79 < u(by) {
		goto K
	}
	aB = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aB, i(18666848), 4))), u(aB))
K:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = bz + 1
	bA = Fn9550(m, s)
	a = m.M
	goto c
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 468, 4))) = e
	return y
i:
	return 0
j:
	y = 0
	goto G
b:
	bh = 1
	base.AtomicStore32_8(m, e, i(0), bh)
	goto j
k:
	ay = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(1))))
	if u(ay) < u(T) {
		au = ay
		goto E
	}
	goto b
	goto b
}
func Fn62123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var D u
	a := m.M
	var b, aF, aG, g, E, X, Y, F, G, Z, aa, aH, d, aI, aJ, K i
	var aK, L, ab, ac, N, O, ad, ae, P, n, af, aL, ag, ah, aM, r i
	var ai, aN, s, t, o, aj, aO, ak, aP, aQ, al, c, aR, l, w, aS i
	var aT, am, aU, aV, aW, aX, aY, an, aZ, a0, ao, a1, ap, x, a2, a3 i
	var a4, a5, a6, a7, a8, a9, aq, ba, bb, ar, bc, e, bd, be, Q, bf i
	var R, as, at, S, T, au, av, V, q, aw, bg, ax, ay, bh, y, az i
	var bi, f, bj, aA, z, bk, bl, A, bm, bn, bo, bp, bq, br, h, W i
	var C, bs, bt, bu, bv, bw, bx, by, aB, bz, bA, bB, aC i
	var aD, aE j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aQ, aS, aT, aU, aV, aX, a1, a8, ba, bb, bc, bk, bl, bm, bn, bp
	_, _, _, _, _, _ = bs, bt, bu, bv, bx, bA
	b = l0
	aF = base.AtomicLoad32_8u(m, b, i(5))
	if aF != 1 {
		goto m
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = aG + 1
c:
	return 0
m:
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(76), 4)))))
	if g == 0 {
		goto a
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4)))))
	X = E + g
	if u(E) < u(X) {
		F = E
		G = X
		goto n
	}
	Y = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), u(Y))
	F = Y
	G = g
n:
	if u(G) <= u(F) {
		goto a
	}
	Z = F
o:
	aa = base.I32_rem_u_s(Z, g)
	aH = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b+148+aa<<2, i(0), 4)))))
	if d == aH {
		goto d
	}
	aI = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4272, 2))))
	aJ = base.AtomicLoad32_8u(m, d, i(0))
	if aJ != 0 {
		goto e
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	aK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	L = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(1))))
	ab = L + K
	if u(L) < u(ab) {
		N = L
		O = ab
		goto p
	}
	ac = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), u(ac))
	N = ac
	O = K
p:
	if u(O) <= u(N) {
		goto f
	}
	ad = N
q:
	D++
	if D&8191 == 0 {
		base.SpinRelax()
	}
	ae = base.I32_rem_u_s(ad, K)
	P = aK + ae*448
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, P, i(0), 4)))))
	if n&3 != 0 {
		goto g
	}
	af = n | 1
	aL = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, P, i(0), 4))), base.Ui32(n), base.Ui32(af)))
	if aL != n {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = af
	if l2 == 0 {
		goto r
	}
	aD = 16
	ag = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = (base.I64_extend_i32_u(aa&65535)<<(uint(aD)%64)|base.I64_extend_i32_u(aI)<<32|base.I64_extend_i32_u(ae&ag))<<(uint(aD)%64) | base.I64_extend_i32_u(i(u(n)>>2)&ag)
r:
	r = P
s:
	if r == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 404, 4))) = d
	return r
a:
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(aN) <= u(g) {
		goto h
	}
	s = b + 4248
	t = g
	o = g<<2 + b + 148
t:
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if aj != 0 {
		e = aj
		goto u
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+i(k[60]))), 0, 1))))
	if aO&15 != 0 {
		goto v
	}
	ak = 0
	aP = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(ak), base.Ui32(i(10))))
	if aP == ak {
		goto w
	}
v:
	aQ = Fn9547(m, s, 0)
	a = m.M
w:
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if al != 0 {
		ar = al
		goto x
	}
	c = Fn9012(m, 80)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto i
	}
	base.MemoryFill(m, c, i(0), i(80))
	l = 0
	w = 1
	base.AtomicStore32_8(m, l, i(18666816), w)
	aS = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666820), 4))), base.Ui32(w)))
	aT = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666840), 4))), base.Ui32(w)))
	am = 80
	aU = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666828), 4))), base.Ui32(am)))
	aV = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(18666848), 4))), base.Ui32(am)))
	aW = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l, i(18666836), 4))), base.Ui32(w)))
	if aW != 0 {
		goto y
	}
	aX = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666836), 4))), base.Ui32(i(1))))
y:
	aY = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666844), 4))), base.Ui32(i(80))))
	if 79 < u(aY) {
		goto z
	}
	an = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, an, i(18666844), 4))), u(an))
z:
	aZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(t+1) < u(aZ) {
		ao = 128
		goto A
	}
	a0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(144), 4)))))
	ao = a0
A:
	a1 = 72
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4))), u(ao))
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(4244), 4)))))
	x = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(x))
	a2 = 1
	base.AtomicStore32_8(m, c, x, a2)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), u(x))
	a3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	if a3 == x {
		goto B
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	a5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	a6 = Fn61769(m, a4, a5, 448, 32)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto i
	}
	a8 = 68
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(a6))
	a9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	if a9 == 0 {
		goto C
	}
	aq = 0
	base.AtomicStore32_8(m, c, aq, aq)
B:
	ba = 76
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(76), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), u(c))
	bb = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(76), 4))), base.Ui32(i(1))))
	ar = c
x:
	bc = Fn9550(m, s)
	a = m.M
	e = ar
u:
	bd = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4272, 2))))
	be = base.AtomicLoad32_8u(m, e, i(0))
	if be != 0 {
		goto j
	}
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	bf = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	R = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(1))))
	as = R + Q
	if u(R) < u(as) {
		S = R
		T = as
		goto D
	}
	at = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), u(at))
	S = at
	T = Q
D:
	if u(T) <= u(S) {
		goto b
	}
	au = S
E:
	D++
	if D&8191 == 0 {
		base.SpinRelax()
	}
	av = base.I32_rem_u_s(au, Q)
	V = bf + av*448
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4)))))
	if q&3 != 0 {
		goto k
	}
	aw = q | 1
	bg = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4))), base.Ui32(q), base.Ui32(aw)))
	if bg != q {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = aw
	if l2 == 0 {
		goto F
	}
	aE = 16
	ax = 65535
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = (base.I64_extend_i32_u(t&65535)<<(uint(aE)%64)|base.I64_extend_i32_u(bd)<<32|base.I64_extend_i32_u(av&ax))<<(uint(aE)%64) | base.I64_extend_i32_u(i(u(q)>>2)&ax)
F:
	y = V
G:
	if y != 0 {
		goto H
	}
	az = t + 1
	bi = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(140), 4)))))
	if u(bi) <= u(az) {
		goto h
	}
	t = az
	o = o + 4
	goto t
d:
	ai = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(12), 4))), base.Ui32(i(1))))
	if u(ai) < u(G) {
		Z = ai
		goto o
	}
	goto a
e:
	r = 0
	goto s
f:
	aM = 1
	base.AtomicStore32_8(m, d, i(0), aM)
	goto e
g:
	ah = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(1))))
	if u(ah) < u(O) {
		ad = ah
		goto q
	}
	goto f
h:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aC = 1
	*I(p.Add(a, u(b))) = bB + aC
	base.AtomicStore32_8(m, b, i(5), aC)
	goto c
C:
	f = *I(p.Add(a, u(ap)))
	bj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	if aA == 0 {
		goto l
	}
	Fn9058(m, aA)
	a = m.M
	z = 1
	base.AtomicStore32_8(m, f, i(192), z)
	bk = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(200), 4))), base.Ui32(z)))
	bl = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(212), 4))), base.Ui32(z)))
	A = 448 * bj
	bm = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(208), 4))), base.Ui32(A)))
	bn = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(220), 4))), base.Ui32(A)))
	bo = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(z)))
	if bo != 0 {
		goto I
	}
	bp = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(216), 4))), base.Ui32(i(1))))
I:
	bq = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), base.Ui32(A)))
	if u(A) <= u(bq) {
		goto l
	}
	br = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(224), 4))), u(br))
l:
	h = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), u(h))
	W = 80
	Fn9018(m, c, W)
	a = m.M
	C = 1
	base.AtomicStore32_8(m, h, i(18666816), C)
	bs = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666824), 4))), base.Ui32(C)))
	bt = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666836), 4))), base.Ui32(C)))
	bu = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666832), 4))), base.Ui32(W)))
	bv = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(18666844), 4))), base.Ui32(W)))
	bw = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(18666840), 4))), base.Ui32(C)))
	if bw != 0 {
		goto J
	}
	bx = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666840), 4))), base.Ui32(i(1))))
J:
	by = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18666848), 4))), base.Ui32(i(80))))
	if 79 < u(by) {
		goto K
	}
	aB = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aB, i(18666848), 4))), u(aB))
K:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = bz + 1
	bA = Fn9550(m, s)
	a = m.M
	goto c
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 404, 4))) = e
	return y
i:
	return 0
j:
	y = 0
	goto G
b:
	bh = 1
	base.AtomicStore32_8(m, e, i(0), bh)
	goto j
k:
	ay = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(1))))
	if u(ay) < u(T) {
		au = ay
		goto E
	}
	goto b
	goto b
}
func Fn64400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var V, aP, c, s, t, aQ, aR, w, k, x, W, X, aS, y, Y, Z i
	var aa, aT, ab, ac, ad, ae, r, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, a8, af, a9, ba, bb, bc, bd, be, ag, ah, z i
	var ai, A, C, bf, aj, bg, e, bh, bi, ak, bj, D, bk, bl, bm, bn i
	var al, am, an, E, F, ao, bo, G, ap, f, bp, bq, K, aq, br, bs i
	var bt, ar, bu, l, as, n, bv, bw, bx, at, au, by, bz, av, bA, L i
	var bB, aw, bC, ax, bD, N, bE, bF, bG, bH, ay, az, aA, O, P, aB i
	var bI, Q, aC, g, bJ, bK, R, aD, bL, bM, bN, aE, bO, o, aF, q i
	var bP, bQ, bR, aG, aH, bS, bT, aI, bU, S, bV, aJ, bW, aK, bX, aL i
	var T, U, bY, bZ, aM, b0, b1, b2, b3, b4, b5, b6, aN, b7, b8, d i
	var b9, aO j
	_, _ = bY, b4
	V = l3
	aP = m.G0
	c = aP - 32
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if s == 0 {
		goto l
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	if t == 0 {
		goto l
	}
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 2072, 8)))
	*J(p.Add(a, v(u(t))+2072)) = b9 + 1
l:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 64, 4)))
	w = *I(p.Add(a, v(u(l0))+276))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(aR+w<<3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l2
	*H(p.Add(a, v(u(c))+26)) = h(V)
	x = 0
	*H(p.Add(a, v(u(c))+24)) = h(x)
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 396, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	if X == x {
		goto m
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 52, 4)))
	y = aS + 14
	Y = x
	Z = X
	aa = 0
o:
	aT = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	ab = aT + Y
	ac = 65535
	if u(V&ac) < u(ab&ac) {
		goto m
	}
	ad = aa + 1
	*B(p.Add(a, v(u(c))+25)) = b(ad)
	ae = Z + -1
	if ae != 0 {
		y = y + 24
		Y = ab
		Z = ae
		aa = ad
		goto o
	}
m:
	r = 138
	switch l4 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		d = r
	case 6:
		goto r
	}
a:
	m.G0 = c + 32
	return d
j:
	d = 120
	goto a
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b8 = i(*B(p.Add(a, v(u(c))+25)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4))) = b8
	d = 0
	goto a
n:
	if ak == 0 {
		goto e
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	base.MemoryCopy(m, l1, b7, ak)
	goto e
s:
	aN = D + 12
	goto n
b:
	aL = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	if aL == 0 {
		goto t
	}
	m.ExcPending = 1
c:
	return 0
k:
	bg = *I(p.Add(a, v(u(l0))+472))
	e = bg + 120
	bh = *I(p.Add(a, v(u(l0))+8))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 368, 4)))
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 492, 1))))
	if bj != 0 {
		goto u
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 496, 4)))
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 1))))
	switch bk {
	case 0:
		goto v
	case 1:
		goto s
	case 2:
		goto w
	default:
	}
	Fn52199(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	goto d
r:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 120, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6+w*112)), 32, 4)))
	if a7 != 1 {
		d = r
		goto a
	}
	*J(p.Add(a, v(u(c))+16)) = 0
	a8 = 0
	*B(p.Add(a, v(u(c))+13)) = b(a8)
	af = l0 + 492
	a9 = *I(p.Add(a, u(k)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 16, 4)))
	bb = m.T0[ba].(func(*base.Module, i, i, i, i) i)(m, k, c+24, c+12, af)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	switch bb {
	case 0:
		goto x
	case 1, 2:
		goto j
	default:
		d = 138
		goto a
	}
q:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 120, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+w*112)), 32, 4)))
	if a0 != 1 {
		d = r
		goto a
	}
	a1 = *I(p.Add(a, u(k)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 12, 4)))
	a3 = m.T0[a2].(func(*base.Module, i, i, i) i)(m, k, c+24, l0+492)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	switch a3 {
	case 0, 1:
		goto k
	case 2:
		goto j
	default:
		d = r
		goto a
	}
p:
	aU = *I(p.Add(a, u(k)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 12, 4)))
	aW = m.T0[aV].(func(*base.Module, i, i, i) i)(m, k, c+24, l0+492)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	switch aW {
	case 0:
		goto k
	case 1, 2:
		goto j
	default:
		d = r
		goto a
	}
x:
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if bd != 0 {
		goto y
	}
	Fn52199(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	goto d
y:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 500, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if ah == 0 {
		goto z
	}
	z = ah
A:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if ai != 0 {
		z = ai
		goto A
	}
	aj = z
B:
	*I(p.Add(a, v(u(l0))+500)) = aj
	goto k
z:
	A = ag
C:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if A == bf {
		A = C
		goto C
	}
	aj = C
	goto B
u:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 500, 4)))
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 1))))
	switch bE {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
	Fn52199(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	goto d
w:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	al = *I(p.Add(a, u(e)))
	if bn == al {
		goto G
	}
	am = 0
	an = al
	E = am
	F = 12
	ao = am
H:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 8, 4)))
	G = bo + F
	ap = G + -8
	f = an + E
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if bp != 1 {
		goto I
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
	K = l1 + bq
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+2)), 0, 1))))
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	if br != 1 {
		goto J
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	ar = bs | aq
K:
	*B(p.Add(a, u(K))) = b(ar)
I:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	l = l1 + bu
	as = G + -4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+3)), 0, 1))))
	switch bv + -1 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	default:
	}
f:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	au = 1
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+au)), 0, 1))))
	if by != au {
		goto P
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4)))
	av = l1 + bz
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	if bA != 1 {
		goto Q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4))) = 0
g:
	aw = ao + 1
	bC = *I(p.Add(a, v(u(e))+4))
	ax = *I(p.Add(a, u(e)))
	if u(aw) < u((bC-ax)>>4) {
		an = ax
		E = E + 16
		F = F + 12
		ao = aw
		goto H
	}
G:
	goto e
v:
	Fn52199(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	goto d
J:
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	ar = bt & (aq ^ -1)
	goto K
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = n
	goto f
N:
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(n)
	bw = i(u(n) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))) = b(bw)
	bx = i(u(n) >> 8)
	*B(p.Add(a, v(u(l))+1)) = b(bx)
	goto f
M:
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))) = h(n)
	goto f
L:
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(n)
	goto f
P:
	L = *I(p.Add(a, u(as)))
	if L == 0 {
		goto g
	}
	if L == 0 {
		goto g
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4)))
	base.MemoryCopy(m, l1+bB, at, L)
	goto g
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4))) = at
	goto g
F:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	ay = *I(p.Add(a, u(e)))
	if bH == ay {
		goto R
	}
	az = 0
	aA = ay
	O = az
	P = 12
	aB = az
S:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 8, 4)))
	Q = bI + P
	aC = Q + -8
	g = aA + O
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if bJ != 1 {
		goto T
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	R = l1 + bK
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+2)), 0, 1))))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	if bL != 1 {
		goto U
	}
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	aE = bM | aD
V:
	*B(p.Add(a, u(R))) = b(aE)
T:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	o = l1 + bO
	aF = Q + -4
	q = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+3)), 0, 1))))
	switch bP + -1 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	default:
	}
h:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aH = 1
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+aH)), 0, 1))))
	if bS != aH {
		goto aa
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4)))
	aI = l1 + bT
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	if bU != 1 {
		goto ab
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4))) = 0
i:
	aJ = aB + 1
	bW = *I(p.Add(a, v(u(e))+4))
	aK = *I(p.Add(a, u(e)))
	if u(aJ) < u((bW-aK)>>4) {
		aA = aK
		O = O + 16
		P = P + 12
		aB = aJ
		goto S
	}
R:
	goto e
E:
	aN = N + 20
	goto n
D:
	Fn52199(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	goto d
U:
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	aE = bN & (aD ^ -1)
	goto V
Z:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = q
	goto h
Y:
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(q)
	bQ = i(u(q) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 1))) = b(bQ)
	bR = i(u(q) >> 8)
	*B(p.Add(a, v(u(o))+1)) = b(bR)
	goto h
X:
	*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))) = h(q)
	goto h
W:
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(q)
	goto h
aa:
	S = *I(p.Add(a, u(aF)))
	if S == 0 {
		goto i
	}
	if S == 0 {
		goto i
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4)))
	base.MemoryCopy(m, l1+bV, aG, S)
	goto i
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4))) = aG
	goto i
t:
	T = i(aO)
	m.G0 = c
	U = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4))) = 11577256
	*I(p.Add(a, u(U))) = 0
	bY = Fn9026(m, T)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto c
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	if aM != 2 {
		goto ac
	}
	b0 = Fn9042(m, T)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto c
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 4)))
	Fn9043(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto c
	}
	d = b2
	goto a
ac:
	if aM != 1 {
		goto ad
	}
	b4 = Fn9042(m, T)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto c
	}
	Fn9043(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto c
	}
	d = 128
	goto a
ad:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto c
}
func Fn65054(m *base.Module, l0 int32, l1 int32) int32 {
	var ap u
	a := m.M
	var aq, ar, b, o, P, Q, as, R, T, q, g, d, V, at, au, W i
	var r, av, X, Y, Z, aw, ax, c, ay, az, s, aa, aA, t, ab, e i
	var ac, w, aB, aC, aD, ad, f, aE, x, y, aF, aG, z, ae, n, af i
	var A, ag, C, aH, D, E, aI, F, G, aJ, H, aK, aL, aM, ah, aN i
	var aO, aP, aQ, aR, aS, aT, aU, aV, ai, K, aj, ak, al, am, aW, h i
	var l, aX, an, L, ao, N, aY, aZ, a0, a1, O i
	var a2, a3 j
	_, _, _, _, _ = aN, aQ, aT, aZ, a0
	aq = 0
	ar = m.G0
	b = ar - 32
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, 0, 23988224, 4)))
	if o == aq {
		O = 1
		goto c
	}
	P = 0
	Q = 23988188
	as = Fn9559(m, Q, P)
	a = m.M
	if as != 0 {
		goto l
	}
	R = Q
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = R
	T = l1 + 8
	q = 0
	g = T
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if d == 0 {
		goto n
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if V == 0 {
		g = d
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	au = *I(p.Add(a, v(u(d))+8))
	W = au << 4
	r = at + W
	av = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if X < 0 {
		goto o
	}
	Y = X
p:
	if Y == 0 {
		goto e
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	if Z == 0 {
		g = d
		goto a
	}
	aw = m.T0[Z].(func(*base.Module, i) i)(m, V)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw == 0 {
		g = d
		goto a
	}
	c = Fn9626(m, b+12)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = 0
	aa = Fn64572(m, az, 65536, s, s)
	a = m.M
	if aa == s {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = 2
q:
	aA = *I(p.Add(a, u(c)))
	t = 0
	ab = Fn64572(m, aA, 2, t, t)
	a = m.M
	if ab == t {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = 14015
r:
	e = 60
s:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[63]))), 0, 1))))
	if ac == 47 {
		goto f
	}
	if ac == 92 {
		goto f
	}
	e = e + -1
	goto s
c:
	m.G0 = b + 32
	return O & 1
l:
	R = P
	goto m
e:
	q = 1
	g = d
	goto a
t:
	a0 = Fn9629(m, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto g
	}
	goto e
n:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if aV == 0 {
		goto u
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if ai == 0 {
		goto v
	}
	K = ai
w:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	Fn9018(m, K, 16)
	a = m.M
	if aj != 0 {
		K = aj
		goto w
	}
v:
	ak = 0
	*I(p.Add(a, v(u(l1))+8)) = ak
	al = *I(p.Add(a, v(u(l1))+4))
	if al == ak {
		goto h
	}
	am = al << 2
	if am == 0 {
		goto h
	}
	aW = *I(p.Add(a, u(l1)))
	base.MemoryFill(m, aW, i(0), am)
h:
	*I(p.Add(a, v(u(l1))+12)) = 0
u:
	h = *I(p.Add(a, v(u(b))+28))
	if h == 0 {
		O = q
		goto c
	}
x:
	ap++
	if ap&16383 == 0 {
		base.SpinRelax()
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	an = 0
	L = l & 2147483647
	if L == 1 {
		goto y
	}
	ao = l + -1
z:
	if L == 2147483647 {
		goto A
	}
	N = ao
B:
	aY = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(l), base.Ui32(N)))
	if l != aY {
		goto x
	}
	if N != 0 {
		goto i
	}
	if aX != 0 {
		goto C
	}
	if -1 < l {
		goto i
	}
C:
	aZ = Fn9368(m, h, L)
	a = m.M
i:
	O = q
	goto c
o:
	Y = av
	goto p
b:
	aS = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aT = Fn22857(m, b+28)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto g
	}
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
g:
	return 0
f:
	w = 0
	if j(1)<<(uint(base.I64_extend_i32_u(e+-3))%64)&140737493073920 == 0 {
		f = w
		goto d
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[64]))), 0, 1))))
	if aB != 112 {
		f = w
		goto d
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[65]))), 0, 1))))
	if aC != 108 {
		f = w
		goto d
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[66]))), 0, 1))))
	if aD == 95 {
		goto D
	}
	ad = 0
E:
	f = ad
d:
	if f == 0 {
		goto j
	}
	aE = *I(p.Add(a, u(c)))
	x = 0
	y = Fn64572(m, aE, 512, x, x)
	a = m.M
	if y == x {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = f
	aF = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = aF
j:
	aG = *I(p.Add(a, u(c)))
	z = 0
	ae = Fn64572(m, aG, 128, z, z)
	a = m.M
	if ae == z {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = 90
F:
	n = 56
G:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[66]))), 0, 1))))
	if af == 47 {
		goto k
	}
	if af == 92 {
		goto k
	}
	A = -1
	ag = n + A
	if ag != A {
		n = ag
		goto G
	}
	C = A
H:
	aH = *I(p.Add(a, u(c)))
	D = 0
	E = Fn64572(m, aH, 64, D, D)
	a = m.M
	if E == D {
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = 55 - C
	*I(p.Add(a, u(E))) = C + 510085
I:
	aI = *I(p.Add(a, u(c)))
	F = 0
	G = Fn64572(m, aI, 256, F, F)
	a = m.M
	if G == F {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = 13
	*I(p.Add(a, u(G))) = 434371
J:
	aJ = *I(p.Add(a, u(o)))
	H = aJ + W
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(H)), 11, 1))))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6208, 4)))
	*I(p.Add(a, v(u(b))+4)) = aM
	if aL < 0 {
		goto K
	}
	ah = H
L:
	*I(p.Add(a, u(b))) = ah
	aN = Fn9627(m, c, 14015, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto M
	}
	goto t
D:
	ad = 305676
	goto E
M:
	aP = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aQ = Fn9629(m, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto b
k:
	C = n
	goto H
K:
	ah = aK
	goto L
y:
	ao = an
	goto z
A:
	N = an
	goto B
}
