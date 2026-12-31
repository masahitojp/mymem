package p156

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p155"
	"sync/atomic"
	p "unsafe"
)

func Fn890(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, b, af, ag, ah, r, s, ai, aj, ak, al, t, am, w, an, ao i
	var x, y, z, ap, h, aq, c, ar, A, as, C, at, au, D, j, av i
	var E, d, k, aw, e, ax, F, ay, G, az, aA, H, J, f, aB, aC i
	var K, aD, L, N, aE, aF, O, aG, aH, aI, P, aJ, aK, aL, aM, aN i
	var Q, aO, aP, aQ, aR, R, aS, S, aT, aU, T, l, U, V, W, n i
	var aV, aW, g, X, o, aX, aY, Y, aZ, Z, a0, a1, a2, a3, a4, a5 i
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, aa, bi, bj, bk i
	var bl, ab, bm, bn, bo, ac, bp, bq, br, bs, bt, bu, ad, bv, q i
	ae = m.G0
	b = ae - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 0
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2254, 1))))
	switch af {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	Fn2571(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn2573(m, 522379, 2008, 378548)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ab = 0
	Fn863(m, l0, 43, 247, ab, ab)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
b:
	bq = *I(p.Add(a, v(u(b))+20))
	Fn5659(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *I(p.Add(a, v(u(l0))+1880))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 668, 4)))
	Fn4942(m, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ad = 0
	bv = *I(p.Add(a, v(u(l0))+1880))
	*I(p.Add(a, base.MemoryEA(m, v(u(bv)), 668, 4))) = ad
	q = ad
f:
	m.G0 = b + 32
	return q
c:
	Fn2571(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn2573(m, 522379, 2022, 378548)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ac = 0
	Fn863(m, l0, 50, 159, ac, ac)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
h:
	r = *I(p.Add(a, v(u(l0))+4))
	s = Fn4780(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, v(u(l0))+1880))
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 668, 4))) = s
	if s != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn2573(m, 522379, 2013, 378548)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	t = 0
	Fn863(m, l0, 80, 524303, t, t)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
i:
	ag = Fn902(m, l0, l1)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		q = ag
		goto f
	}
a:
	return 0
j:
	w = *I(p.Add(a, v(u(l0))+12))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 116, 4)))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 40, 1))))
	if ao&8 != 0 {
		goto e
	}
	x = *I(p.Add(a, u(w)))
	if x < 772 {
		goto e
	}
	if x == 65536 {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if y == 0 {
		goto c
	}
	z = *I(p.Add(a, u(l1)))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	*I(p.Add(a, v(u(l1))+4)) = y + -1
	*I(p.Add(a, u(l1))) = z + 1
	if ap != 0 {
		goto c
	}
e:
	h = b + 28
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(aq) < 3 {
		D = 0
		goto k
	}
	c = *I(p.Add(a, u(l1)))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	A = ar << 16
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = A
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	C = as<<8 | A
	*I(p.Add(a, u(h))) = C
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	*I(p.Add(a, u(h))) = C | at
	*I(p.Add(a, u(l1))) = c + 3
	au = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = au + -3
	D = 1
k:
	if D == 0 {
		goto c
	}
	j = *I(p.Add(a, v(u(l1))+4))
	if j == 0 {
		goto c
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if j != av {
		goto c
	}
	E = j
	d = 0
l:
	if E == 0 {
		q = 2
		goto f
	}
	k = b + 24
	aw = *I(p.Add(a, v(u(l1))+4))
	if u(aw) < 3 {
		H = 0
		goto m
	}
	e = *I(p.Add(a, u(l1)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	F = ax << 16
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = F
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	G = ay<<8 | F
	*I(p.Add(a, u(k))) = G
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	*I(p.Add(a, u(k))) = G | az
	*I(p.Add(a, u(l1))) = e + 3
	aA = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = aA + -3
	H = 1
m:
	if H == 0 {
		goto n
	}
	J = *I(p.Add(a, v(u(l1))+4))
	f = *I(p.Add(a, v(u(b))+24))
	if u(f) <= u(J) {
		goto o
	}
n:
	Fn2571(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn2573(m, 522379, 2028, 378548)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	K = 0
	Fn863(m, l0, 50, 135, K, K)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
o:
	*I(p.Add(a, v(u(l1))+4)) = J - f
	L = *I(p.Add(a, u(l1)))
	N = L + f
	*I(p.Add(a, u(l1))) = N
	*I(p.Add(a, v(u(b))+16)) = L
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 560, 4)))
	O = Fn5661(m, aE, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+20)) = O
	if O != 0 {
		goto p
	}
	Fn2571(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn2573(m, 522379, 2035, 378548)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	P = 0
	Fn863(m, l0, 50, 524301, P, P)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
p:
	aK = Fn5656(m, b+20, b+16, f)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto q
	}
	Fn2571(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn2573(m, 522379, 2041, 378548)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Q = 0
	Fn863(m, l0, 42, 524301, Q, Q)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
q:
	aP = *I(p.Add(a, v(u(b))+16))
	if aP == N {
		goto r
	}
	Fn2571(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn2573(m, 522379, 2046, 378548)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	R = 0
	Fn863(m, l0, 50, 135, R, R)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
r:
	S = *I(p.Add(a, v(u(l0))+12))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 116, 4)))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 40, 1))))
	if aU&8 != 0 {
		goto d
	}
	T = *I(p.Add(a, u(S)))
	if T < 772 {
		goto d
	}
	if T == 65536 {
		goto d
	}
	l = 0
	*I(p.Add(a, v(u(b))+12)) = l
	U = b + 4
	V = *I(p.Add(a, v(u(l1))+4))
	if u(V) < 2 {
		o = l
		goto g
	}
	W = V + -2
	n = *I(p.Add(a, u(l1)))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))))
	g = aV<<8 | aW
	if u(W) < u(g) {
		o = l
		goto g
	}
	*I(p.Add(a, v(u(l1))+4)) = W - g
	X = n + 2
	*I(p.Add(a, u(l1))) = X + g
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4))) = g
	*I(p.Add(a, u(U))) = X
	o = 1
g:
	if o != 0 {
		goto s
	}
	Fn2571(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn2573(m, 522379, 2055, 378548)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Y = 0
	Fn863(m, l0, 50, 271, Y, Y)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
d:
	bb = *I(p.Add(a, v(u(l0))+1880))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 668, 4)))
	bd = *I(p.Add(a, v(u(b))+20))
	be = Fn4792(m, bc, bd)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto t
	}
	Fn2571(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn2573(m, 522379, 2072, 378548)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aa = 0
	Fn863(m, l0, 80, 524303, aa, aa)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
s:
	Z = 0
	a0 = Fn715(m, l0, b+4, 4096, b+12, Z, base.B2i32(d == Z))
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto u
	}
	a2 = *I(p.Add(a, v(u(b))+12))
	a3 = *I(p.Add(a, v(u(b))+20))
	a4 = *I(p.Add(a, v(u(l1))+4))
	a5 = Fn717(m, l0, 4096, a2, a3, d, base.B2i32(a4 == 0))
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto v
	}
u:
	a7 = *I(p.Add(a, v(u(b))+12))
	Fn3734(m, a7, 522379, 2064)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
v:
	a9 = *I(p.Add(a, v(u(b))+12))
	Fn3734(m, a9, 522379, 2068)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto d
t:
	*I(p.Add(a, v(u(b))+20)) = 0
	bj = *I(p.Add(a, v(u(l1))+4))
	E = bj
	d = d + 1
	goto l
}
func Fn4699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aw, g, A, h, ax, f, ay, az, aA, C, aB, s, l, D, n, aC i
	var W, X, Y, t, k, E, F, Z, aD, G, aE, aF, aG, aa, ab, aH i
	var aI, aJ, w, aK, aL, ac, aM, ad, aN, aO, H, aP, J, ae, x, aQ i
	var aR, af, aS, ag, aT, aU, K, aV, y, L, aW, aX, aY, N, aZ, j i
	var c, a0, ah, ai, a1, a2, aj, O, ak, o, al, a3, a4, a5, a6, a7 i
	var z, q, am, a8, a9, P, ba, an, Q, bb, bc, bd, r, be, bf, bg i
	var bh, bi, bj, bk, bl, ao, bm, bn, R, S, T, ap, aq, ar, as, at i
	var U, bo, bp, V, bq, au, av, d, e, br, bs i
	_ = aD
	aw = m.G0
	g = aw - 80
	m.G0 = g
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	h = Fn2607(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	f = Fn2821(m, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if f < 1 {
		goto c
	}
	if A == -1 {
		s = f
		goto e
	}
	if -5 < A {
		s = A
		goto e
	}
	Fn2571(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn2573(m, 523252, 78, 1070740)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	C = 0
	Fn2574(m, 4, 136, C, C)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = C
	e = 0
b:
	Fn3734(m, e, 523252, 152)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn2608(m, h)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.G0 = g + 80
	return d
c:
	av = 0
	d = av
	e = av
	goto b
a:
	return 0
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	n = D + -1
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 1))))
	if aC&4 == 0 {
		goto i
	}
	W = *I(p.Add(a, v(u(l))+8))
	X = 0
	if X < W {
		goto j
	}
	Y = X
k:
	t = 0
	k = t
	E = t
	F = t
	Z = t
l:
	if Y == k {
		goto m
	}
	aD = base.B2i32(n == k)
	if n == k {
		goto n
	}
	G = Z
o:
	aE = *I(p.Add(a, u(l)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE+E)), 0, 4)))
	aG = Fn1357(m, aF)
	a = m.M
	if n == k {
		goto p
	}
	aa = 0
q:
	k = k + 1
	E = E + 4
	F = (G^-1)&32 + F + aa
	Z = G
	goto l
d:
	aK = *I(p.Add(a, v(u(l0))+20))
	aL = Fn1358(m, aK)
	a = m.M
	ac = base.I32_div_s(aL+7, i(8))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	ad = (w + -1) & 7
	if i(u(aM)>>(uint(ad)%32)) == 0 {
		goto r
	}
	Fn2571(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn2573(m, 523252, 85, 1070740)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	H = 0
	Fn2574(m, 4, 133, H, H)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	d = H
	e = 0
	goto b
i:
	if D != 0 {
		goto s
	}
	w = 0
	goto d
j:
	Y = W
	goto k
m:
	if D != 0 {
		goto t
	}
	ab = 0
u:
	w = ab
	goto d
n:
	G = -1
	goto o
p:
	aa = aG
	goto q
t:
	ab = F
	goto u
s:
	aH = *I(p.Add(a, u(l)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+n<<2)), 0, 4)))
	aJ = Fn1357(m, aI)
	a = m.M
	w = aJ + n<<5
	goto d
r:
	J = w & 7
	ae = base.B2i32(J == 1)
	x = ac - ae
	if f+2 <= x {
		goto v
	}
	Fn2571(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn2573(m, 523252, 93, 1070740)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	af = 0
	Fn2574(m, 4, 109, af, af)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	d = 0
	e = 0
	goto b
v:
	ag = x - f + -2
	if s != -3 {
		goto w
	}
	y = ag
x:
	L = l4 + ae
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+x+-1)), 0, 1))))
	if aW == 188 {
		goto y
	}
	Fn2571(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn2573(m, 523252, 103, 1070740)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	N = 0
	Fn2574(m, 4, 134, N, N)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	d = N
	e = 0
	goto b
w:
	if s <= ag {
		y = s
		goto x
	}
	Fn2571(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn2573(m, 523252, 99, 1070740)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	K = 0
	Fn2574(m, 4, 109, K, K)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	d = K
	e = 0
	goto b
y:
	j = x + (f ^ -1)
	c = Fn3730(m, j, 523252, 108)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	ah = L + j
	if l3 != 0 {
		goto z
	}
	ai = l2
A:
	a1 = Fn4654(m, c, j, ah, f, ai)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 < 0 {
		goto f
	}
	if J == 1 {
		goto B
	}
	aj = 0
C:
	O = 0
	if O < j {
		goto D
	}
	ak = O
E:
	o = O
F:
	if ak == o {
		goto G
	}
	al = c + o
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+o)), 0, 1))))
	a5 = a3 ^ a4
	*B(p.Add(a, u(al))) = b(a5)
	o = o + 1
	goto F
f:
	d = 0
	e = c
	goto b
z:
	ai = l3
	goto A
B:
	aj = -1
	goto C
D:
	ak = j
	goto E
G:
	if J == 1 {
		goto H
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	a7 = a6 & i(base.Ui32(i(255))>>(uint(8-ad)%32))
	*B(p.Add(a, u(c))) = b(a7)
H:
	z = 0
I:
	q = z + 1
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 1))))
	if am != 0 {
		goto J
	}
	if z < j+-1 {
		z = q
		goto I
	}
J:
	if am == 1 {
		goto K
	}
	Fn2571(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn2573(m, 523252, 120, 1070740)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	P = 0
	Fn2574(m, 4, 135, P, P)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	d = P
	e = c
	goto b
K:
	an = f - ac - aj
	Q = j - q
	if y&-3 == -4 {
		goto g
	}
	if an+y+q+1 == 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn2573(m, 523252, 126, 1070740)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = Q
	*I(p.Add(a, u(g))) = y
	Fn2574(m, 4, 136, 497272, g)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto f
g:
	r = 0
	be = Fn2614(m, h, l2, r)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		d = r
		e = c
		goto b
	}
	bg = Fn2615(m, h, 9588240, 8)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		d = r
		e = c
		goto b
	}
	bi = Fn2615(m, h, l1, f)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		d = r
		e = c
		goto b
	}
	if an+q+1 == 0 {
		goto L
	}
	bk = Fn2615(m, h, c+q, Q)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		d = r
		e = c
		goto b
	}
L:
	ao = 0
	bm = Fn2617(m, h, g+16, ao)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		d = ao
		e = c
		goto b
	}
	R = 0
	if f == R {
		U = R
		goto h
	}
	S = g + 16
	T = ah
	ap = f
M:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if aq != ar {
		goto N
	}
	as = 1
	at = ap + -1
	if at != 0 {
		S = S + as
		T = T + as
		ap = at
		goto M
	}
	U = R
h:
	if U != 0 {
		goto O
	}
	au = 1
P:
	*I(p.Add(a, u(l5))) = Q
	d = au
	e = c
	goto b
O:
	Fn2571(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn2573(m, 523252, 144, 1070740)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	V = 0
	Fn2574(m, 4, 104, V, V)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	au = V
	goto P
N:
	U = aq - ar
	goto h
}
func Fn5071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, ab, ax, D, ay, az, aA, E, ac, o, L, N, aB, ad, aC, aD i
	var aE, ae, aF, b, aG, aH, aI, O, aJ, aK, x, j, d, aL, af, P i
	var aM, aN, aO, c, aP, aQ, ag, aR, aS, aT, F, q, aU, ah, y, aV i
	var aW, aX, z, aY, aZ, a0, a1, ai, a2, a3, a4, aj, a5, a6, a7, l i
	var a8, ak, Q, a9, ba, bb, h, bc, R, bd, S, T, be, bf, bg, n i
	var bh, bi, al, bj, bk, bl, U, bm, bn, bo, bp, am, bq, an, br, G i
	var H, r, V, W, bs, bt, bu, s, ao, A, bv, g, ap, aq, ar, J i
	var bw, K, bx, by, C, bz, bA, bB, bC, as, bD, k, bE, bF, at, bG i
	var bH, bI, au, t, X, bJ, av, Y, Z, bK, bL, bM, w, bN, bO, bP i
	var bQ, bR, bS, bT, bU, bV, bW, aa, e, f, bX i
	_ = bE
	if l1 == 0 {
		goto n
	}
	if l1 != 0 {
		goto s
	}
	ab = -1
t:
	if ab < 1 {
		goto n
	}
	if l0|l2 == 0 {
		goto h
	}
	if l0 == 0 {
		goto u
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if ax == 0 {
		goto o
	}
u:
	if l2 == 0 {
		goto v
	}
	o = l2
	L = -1
	N = 0
w:
	aB = Fn5062(m, o)
	a = m.M
	if aB != 0 {
		goto x
	}
	if l0 == 0 {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = N
	*I(p.Add(a, v(u(l0))+92)) = L
	*I(p.Add(a, v(u(l0))+96)) = 41
	ad = 0
	aC = *I(p.Add(a, v(u(l0))+28))
	aD = m.T0[aC].(func(*base.Module, i, i) i)(m, ad, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		aa = ad
		goto p
	}
x:
	ae = 1483
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if aF == ae {
		goto z
	}
	*I(p.Add(a, v(u(o))+8)) = 0
z:
	*I(p.Add(a, v(u(o))+16)) = ae
	b = Fn4777(m, o)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if b != 0 {
		goto A
	}
	Fn2571(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn2573(m, 524384, 1246, 313296)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	O = 0
	Fn2574(m, 34, 524303, O, O)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if l0 == 0 {
		aa = O
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = 17
y:
	aa = 0
p:
	e = aa
	f = 0
b:
	Fn4778(m, f)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	return e
h:
	return 0
v:
	D = 0
	if l1 == D {
		E = D
		goto q
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if ay <= D {
		E = 0
		goto q
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az+0)), 0, 4)))
	E = aA
q:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 172, 4)))
	if ac != 0 {
		o = ac
		L = D
		N = E
		goto w
	}
	return 1
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = 1
	goto h
n:
	if l0 == 0 {
		goto h
	}
	goto o
s:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ab = aw
	goto t
a:
	return 0
A:
	Fn4800(m, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	x = L
	j = N
e:
	d = x + 1
	if l1 != 0 {
		goto B
	}
	af = -1
C:
	if af <= d {
		goto D
	}
	P = 0
	if l1 == P {
		c = P
		goto i
	}
	if d < 0 {
		c = P
		goto i
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if aM <= d {
		c = 0
		goto i
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN+d<<2)), 0, 4)))
	c = aO
i:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4)))
	aQ = Fn5062(m, aP)
	a = m.M
	if aQ != 0 {
		goto E
	}
	if l0 == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = c
	*I(p.Add(a, v(u(l0))+92)) = d
	*I(p.Add(a, v(u(l0))+96)) = 41
	ag = 0
	aR = *I(p.Add(a, v(u(l0))+28))
	aS = m.T0[aR].(func(*base.Module, i, i) i)(m, ag, l0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		e = ag
		f = b
		goto b
	}
E:
	F = *I(p.Add(a, v(u(c))+172))
	if F != 0 {
		goto F
	}
	q = 0
G:
	if b != 0 {
		goto H
	}
	ah = -1
I:
	if ah <= q {
		x = d
		j = c
		goto e
	}
	y = 0
	if b == y {
		z = y
		goto j
	}
	if q < 0 {
		z = y
		goto j
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if aV <= q {
		z = 0
		goto j
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW+q<<2)), 0, 4)))
	z = aX
j:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	if aZ&-2 != 2 {
		e = y
		f = b
		goto b
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	if a1 == 0 {
		q = q + 1
		goto G
	}
	if l0 == 0 {
		e = y
		f = b
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = c
	*I(p.Add(a, v(u(l0))+92)) = d
	*I(p.Add(a, v(u(l0))+96)) = 46
	ai = 0
	a2 = *I(p.Add(a, v(u(l0))+28))
	a3 = m.T0[a2].(func(*base.Module, i, i) i)(m, ai, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		e = ai
		f = b
		goto b
	}
	x = d
	j = c
	goto e
d:
	e = 0
	f = b
	goto b
D:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 172, 4)))
	if au != 0 {
		goto J
	}
	e = 1
	f = b
	goto b
B:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	af = aL
	goto C
F:
	aj = 1483
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	if a5 == aj {
		goto K
	}
	*I(p.Add(a, v(u(F))+8)) = 0
K:
	*I(p.Add(a, v(u(F))+16)) = aj
	a6 = *I(p.Add(a, v(u(c))+172))
	Fn4800(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	l = 0
L:
	if b != 0 {
		goto M
	}
	ak = -1
N:
	if ak <= l {
		x = d
		j = c
		goto e
	}
	Q = 0
	if b == Q {
		h = Q
		goto k
	}
	if l < 0 {
		h = Q
		goto k
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if a9 <= l {
		h = 0
		goto k
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba+l<<2)), 0, 4)))
	h = bb
k:
	bc = *I(p.Add(a, v(u(c))+172))
	R = Fn4789(m, bc, h)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(c))+172))
	T = 0
	if S == T {
		n = T
		goto l
	}
	if R < 0 {
		n = T
		goto l
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if be <= R {
		n = 0
		goto l
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf+R<<2)), 0, 4)))
	n = bg
l:
	if n != 0 {
		goto O
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	if bi != 1 {
		goto f
	}
	if l0 == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = c
	*I(p.Add(a, v(u(l0))+92)) = d
	*I(p.Add(a, v(u(l0))+96)) = 46
	al = 0
	bj = *I(p.Add(a, v(u(l0))+28))
	bk = m.T0[bj].(func(*base.Module, i, i) i)(m, al, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		e = al
		f = b
		goto b
	}
	x = d
	j = c
	goto e
H:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ah = aU
	goto I
M:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ak = a8
	goto N
f:
	l = l + 1
	goto L
O:
	U = 0
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	if bn&-2 != 2 {
		e = U
		f = b
		goto b
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	if bp&-2 != 2 {
		e = U
		f = b
		goto b
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if bq != 1 {
		goto f
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if br == 0 {
		goto P
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	r = 0
	if h == r {
		s = r
		goto g
	}
	V = *I(p.Add(a, u(h)))
	if V == 0 {
		s = r
		goto g
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	if W == 0 {
		s = r
		goto g
	}
	bs = *I(p.Add(a, u(V)))
	if bs < 2 {
		s = r
		goto g
	}
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 1, 1))))
	s = bt<<8 | bu
g:
	if s == 2 {
		goto Q
	}
	ao = r
R:
	if s == 1 {
		goto S
	}
	A = ao
T:
	bv = m.G0
	g = bv - 64
	m.G0 = g
	ap = 1
	if H == 0 {
		k = ap
		goto c
	}
	if G == H {
		k = ap
		goto c
	}
	if G != 0 {
		goto U
	}
	k = 0
c:
	m.G0 = g + 64
	if k == 0 {
		goto V
	}
P:
	bE = Fn4799(m, b, l, n)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto f
V:
	if l0 == 0 {
		e = U
		f = b
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = c
	*I(p.Add(a, v(u(l0))+92)) = d
	*I(p.Add(a, v(u(l0))+96)) = 46
	at = 0
	bG = *I(p.Add(a, v(u(l0))+28))
	bH = m.T0[bG].(func(*base.Module, i, i) i)(m, at, l0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		e = at
		f = b
		goto b
	}
	goto f
Q:
	ao = 16
	goto R
S:
	A = 4
	goto T
U:
	aq = 0
	ar = aq
	J = aq
W:
	bw = Fn4797(m, H)
	a = m.M
	if !(J < bw) {
		k = 1
		goto c
	}
	K = 0
	bx = Fn4798(m, H, J)
	a = m.M
	by = Fn5060(m, bx, g+16, g, A)
	a = m.M
	if by == K {
		k = K
		goto c
	}
	C = ar
X:
	bz = Fn4797(m, G)
	a = m.M
	if bz <= C {
		k = K
		goto c
	}
	bA = Fn4798(m, G, C)
	a = m.M
	bB = Fn5060(m, bA, g+48, g+32, A)
	a = m.M
	if bB == 0 {
		k = K
		goto c
	}
	bC = Fn9463(m, g+32, g, A)
	a = m.M
	if bC < 0 {
		goto Y
	}
	as = 0
	bD = Fn9463(m, g+48, g+16, A)
	a = m.M
	if bD <= as {
		ar = C
		J = J + 1
		goto W
	}
	k = as
	goto c
Y:
	C = C + 1
	goto X
J:
	t = 0
	X = au
Z:
	if X != 0 {
		goto aa
	}
	av = -1
ab:
	if av <= t {
		e = 1
		f = b
		goto b
	}
	Y = *I(p.Add(a, v(u(j))+172))
	Z = 0
	if Y == Z {
		w = Z
		goto m
	}
	if t < 0 {
		w = Z
		goto m
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if bK <= t {
		w = 0
		goto m
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL+t<<2)), 0, 4)))
	w = bM
m:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 4)))
	if bO&-2 != 2 {
		goto d
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 4)))
	if bQ != 0 {
		goto r
	}
	bR = Fn4789(m, b, w)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR < 0 {
		goto r
	}
	if l0 == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = j
	*I(p.Add(a, v(u(l0))+92)) = d
	*I(p.Add(a, v(u(l0))+96)) = 46
	bT = *I(p.Add(a, v(u(l0))+28))
	bU = m.T0[bT].(func(*base.Module, i, i) i)(m, 0, l0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		goto d
	}
r:
	bW = *I(p.Add(a, v(u(j))+172))
	t = t + 1
	X = bW
	goto Z
aa:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	av = bJ
	goto ab
}
func Fn8819(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, e, O, P, Q, f, g, a9, ba, R, S, h, j, bb, T, U i
	var V, W, X, k, l, bc, Y, Z, aa, ab, bd, be, ac, ad, n, ae i
	var af, ag, ah, o, q, bf, ai, aj, ak, al, bg, bh, bi, am, r, an i
	var ao, ap, aq, s, t, bj, ar, as, at, au, bk, bl, d, av, aw, ax i
	var ay, az, w, x, bm, aA, aB, aC, aD, bn, bo, aE, aF, y, aG, aH i
	var aI, aJ, z, A, bp, aK, aL, aM, aN, bq, aO, br, C, aP, c, bs i
	var bt, bu, bv, bw, bx, by, aQ, aR, D, aS, aT, aU, aV, E, F, bz i
	var aW, aX, aY, aZ, bA, bB, a0, G, a1, a2, a3, a4, K, L, bC, a5 i
	var a6, a7, a8, bD, bE i
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(e+8) <= u(O) {
		R = N
		S = e
		goto c
	}
	P = O << 1
	Q = e + 1000
	if u(Q) < u(P) {
		goto d
	}
	f = Q
e:
	*I(p.Add(a, v(u(l1))+8)) = f
	g = Fn9061(m, N, f)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = g
	if g == 0 {
		goto b
	}
	ba = *I(p.Add(a, v(u(l1))+4))
	R = g
	S = ba
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(R+S)), 0, 8))) = 8315178084276987250
	h = *I(p.Add(a, v(u(l1))+4))
	j = h + 8
	*I(p.Add(a, v(u(l1))+4)) = j
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if bb == 0 {
		d = j
		goto f
	}
	T = *I(p.Add(a, u(l1)))
	U = h + 9
	V = *I(p.Add(a, v(u(l1))+8))
	if u(U) <= u(V) {
		Z = j
		aa = T
		ab = U
		goto g
	}
	W = V << 1
	X = h + 1001
	if u(X) < u(W) {
		goto h
	}
	k = X
i:
	*I(p.Add(a, v(u(l1))+8)) = k
	l = Fn9061(m, T, k)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = l
	if l == 0 {
		goto b
	}
	Y = *I(p.Add(a, v(u(l1))+4))
	Z = Y
	aa = l
	ab = Y + 1
g:
	*I(p.Add(a, v(u(l1))+4)) = ab
	bd = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(aa+Z)), 0, 1))) = b(bd)
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	ac = 1
	*I(p.Add(a, v(u(l1))+20)) = be + ac
	ad = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, v(u(l1))+4))
	ae = n + ac
	af = *I(p.Add(a, v(u(l1))+8))
	if u(ae) <= u(af) {
		aj = ad
		ak = n
		al = ae
		goto j
	}
	ag = af << 1
	ah = n + 993
	if u(ah) < u(ag) {
		goto k
	}
	o = ah
l:
	*I(p.Add(a, v(u(l1))+8)) = o
	q = Fn9061(m, ad, o)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = q
	if q == 0 {
		goto b
	}
	ai = *I(p.Add(a, v(u(l1))+4))
	aj = q
	ak = ai
	al = ai + 1
j:
	*I(p.Add(a, v(u(l1))+4)) = al
	bg = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(aj+ak)), 0, 1))) = b(bg)
	Fn8741(m, l0+8, l1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = bi + -1
	am = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, v(u(l1))+4))
	an = r + 1
	ao = *I(p.Add(a, v(u(l1))+8))
	if u(an) <= u(ao) {
		as = am
		at = r
		au = an
		goto m
	}
	ap = ao << 1
	aq = r + 993
	if u(aq) < u(ap) {
		goto n
	}
	s = aq
o:
	*I(p.Add(a, v(u(l1))+8)) = s
	t = Fn9061(m, am, s)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = t
	if t == 0 {
		goto b
	}
	ar = *I(p.Add(a, v(u(l1))+4))
	as = t
	at = ar
	au = ar + 1
m:
	*I(p.Add(a, v(u(l1))+4)) = au
	bk = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(as+at)), 0, 1))) = b(bk)
	bl = *I(p.Add(a, v(u(l1))+4))
	d = bl
f:
	av = *I(p.Add(a, u(l1)))
	aw = d + 1
	ax = *I(p.Add(a, v(u(l1))+8))
	if u(aw) <= u(ax) {
		aB = d
		aC = av
		aD = aw
		goto p
	}
	ay = ax << 1
	az = d + 993
	if u(az) < u(ay) {
		goto q
	}
	w = az
r:
	*I(p.Add(a, v(u(l1))+8)) = w
	x = Fn9061(m, av, w)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = x
	if x == 0 {
		goto b
	}
	aA = *I(p.Add(a, v(u(l1))+4))
	aB = aA
	aC = x
	aD = aA + 1
p:
	*I(p.Add(a, v(u(l1))+4)) = aD
	bn = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(aC+aB)), 0, 1))) = b(bn)
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	aE = 1
	*I(p.Add(a, v(u(l1))+20)) = bo + aE
	aF = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, v(u(l1))+4))
	aG = y + aE
	aH = *I(p.Add(a, v(u(l1))+8))
	if u(aG) <= u(aH) {
		aL = aF
		aM = y
		aN = aG
		goto s
	}
	aI = aH << 1
	aJ = y + 993
	if u(aJ) < u(aI) {
		goto t
	}
	z = aJ
u:
	*I(p.Add(a, v(u(l1))+8)) = z
	A = Fn9061(m, aF, z)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = A
	if A == 0 {
		goto b
	}
	aK = *I(p.Add(a, v(u(l1))+4))
	aL = A
	aM = aK
	aN = aK + 1
s:
	*I(p.Add(a, v(u(l1))+4)) = aN
	bq = 123
	*B(p.Add(a, base.MemoryEA(m, v(u(aL+aM)), 0, 1))) = b(bq)
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if aO == 0 {
		goto v
	}
	br = *I(p.Add(a, v(u(l0))+16))
	C = br
	aP = aO << 2
w:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 16, 4)))
	m.T0[bt].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if bv&192 == 64 {
		goto x
	}
	bw = *I(p.Add(a, u(c)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 20, 4)))
	m.T0[bx].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
x:
	aQ = aP + -4
	if aQ != 0 {
		C = C + 4
		aP = aQ
		goto w
	}
v:
	aR = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, v(u(l1))+4))
	aS = D + 1
	aT = *I(p.Add(a, v(u(l1))+8))
	if u(aS) <= u(aT) {
		aX = D
		aY = aR
		aZ = aS
		goto y
	}
	aU = aT << 1
	aV = D + 993
	if u(aV) < u(aU) {
		goto z
	}
	E = aV
A:
	*I(p.Add(a, v(u(l1))+8)) = E
	F = Fn9061(m, aR, E)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = F
	if F == 0 {
		goto b
	}
	aW = *I(p.Add(a, v(u(l1))+4))
	aX = aW
	aY = F
	aZ = aW + 1
y:
	*I(p.Add(a, v(u(l1))+4)) = aZ
	bA = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(aY+aX)), 0, 1))) = b(bA)
	bB = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = bB + -1
	a0 = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, v(u(l1))+4))
	a1 = G + 1
	a2 = *I(p.Add(a, v(u(l1))+8))
	if u(a1) <= u(a2) {
		a6 = G
		a7 = a0
		a8 = a1
		goto B
	}
	a3 = a2 << 1
	a4 = G + 993
	if u(a4) < u(a3) {
		goto C
	}
	K = a4
D:
	*I(p.Add(a, v(u(l1))+8)) = K
	L = Fn9061(m, a0, K)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = L
	if L == 0 {
		goto b
	}
	a5 = *I(p.Add(a, v(u(l1))+4))
	a6 = a5
	a7 = L
	a8 = a5 + 1
B:
	*I(p.Add(a, v(u(l1))+4)) = a8
	bD = 125
	*B(p.Add(a, base.MemoryEA(m, v(u(a7+a6)), 0, 1))) = b(bD)
	return
b:
	Fn9185(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = P
	goto e
a:
	return
h:
	k = W
	goto i
k:
	o = ag
	goto l
n:
	s = ap
	goto o
q:
	w = ay
	goto r
t:
	z = aI
	goto u
z:
	E = aU
	goto A
C:
	K = a3
	goto D
}
func Fn9670(m *base.Module) int32 {
	a := m.M
	var ar, c, d, as, at, au, F, G, H, r, s, n, K, L, av, o i
	var N, t, O, aw, ax, ay, P, w, e, Q, R, az, S, T, aA, aB i
	var U, aC, V, aD, W, aE, aF, X, aG, aH, Y, g, Z, x, aa, h i
	var aI, aJ, aK, ab, y, aL, l, q, z, f, ac, ad, aM, ae, af, aN i
	var aO, ag, aP, aQ, ah, A, aR, aS, ai, C, aj, aT, aU, ak, al, aV i
	var aW, aX, aY, am, an, D, aZ, a0, a1, ao, E, ap i
	var aq, a2 j
	_, _, _, _ = at, aE, aV, aZ
	ar = m.G0
	c = ar - 1824
	m.G0 = c
	d = Fn9012(m, 1036)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	at = 0
	au = *I(p.Add(a, base.MemoryEA(m, 0, 17697768, 4)))
	F = *I(p.Add(a, k[0]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1820, 4))) = F
	base.MemoryFill(m, d, i(0), i(1035))
	G = 0
	*I(p.Add(a, v(u(c))+1812)) = G
	*I(p.Add(a, v(u(c))+1808)) = G
	base.MemoryFill(m, c+1296, i(0), i(512))
	base.MemoryFill(m, c+784, i(0), i(512))
	base.MemoryFill(m, c+272, i(0), i(512))
	base.MemoryFill(m, c+48, i(0), i(216))
	*I(p.Add(a, v(u(c))+216)) = 1
	aq = 4294967305
	*J(p.Add(a, v(u(c))+144)) = aq
	H = 9359917
	*I(p.Add(a, v(u(c))+128)) = H
	*I(p.Add(a, v(u(c))+120)) = 215067
	*J(p.Add(a, v(u(c))+72)) = aq
	*I(p.Add(a, v(u(c))+56)) = H
	*I(p.Add(a, v(u(c))+48)) = 214899
	*I(p.Add(a, v(u(c))+132)) = c + 1808
	*I(p.Add(a, v(u(c))+60)) = c + 1812
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 1))) = b(r)
	*J(p.Add(a, v(u(c))+28)) = 0
	*J(p.Add(a, v(u(c))+20)) = 2199023256064
	s = 18399584
	*I(p.Add(a, v(u(c))+16)) = s
	*I(p.Add(a, v(u(c))+12)) = s
	*I(p.Add(a, v(u(c))+8)) = r
	*I(p.Add(a, v(u(c))+44)) = r
	*I(p.Add(a, v(u(c))+40)) = 4192
	n = F << 2
	K = (n + 51) & -8
	if K == 0 {
		o = s
		goto k
	}
	L = Fn52150(m, c+8, K)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if L == 0 {
		goto d
	}
	o = L
k:
	N = n + 4
	if N == 0 {
		goto l
	}
	base.MemoryFill(m, o, i(0), N)
l:
	*I(p.Add(a, v(u(c))+1816)) = o
	if n == 0 {
		goto m
	}
	base.MemoryCopy(m, o, au, n)
m:
	t = 0
	O = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 18402628, 1))) = b(O)
	aw = Fn52367(m, c+1820, c+1816, c+48, t, t, O, t)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 0
	*B(p.Add(a, k[1])) = b(ay)
	if aw != 0 {
		goto d
	}
	P = *I(p.Add(a, v(u(c))+1812))
	if P != 0 {
		W = P
		goto n
	}
	w = c + 784
	e = 0
o:
	Q = w + e
	if 510 == e {
		goto p
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[2]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(R)
	if R != 0 {
		e = e + 1
		goto o
	}
q:
	if e == 0 {
		goto e
	}
	S = w + e
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S+-1)), 0, 1))))
	if T == 0 {
		goto f
	}
	if T == 47 {
		goto f
	}
	aA = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(aA)
	aB = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(S+1)), 0, 1))) = b(aB)
e:
	U = c + 784
	aC = *I(p.Add(a, k[3]))
	V = Fn52134(m, U, U, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+1812)) = V
	W = V
n:
	aE = Fn52138(m, c+1296, W)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	X = 0
	aG = Fn52209(m, X, c+1296, X)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aG
	base.MemoryFill(m, c+1296, i(0), i(512))
	Y = *I(p.Add(a, v(u(c))+1808))
	if Y != 0 {
		q = Y
		goto r
	}
	g = 288020
	Z = *I(p.Add(a, k[4]))
	x = g
s:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if aa == 126 {
		goto t
	}
	if aa != 47 {
		l = g
		goto b
	}
	h = 0
u:
	if h == 10 {
		goto v
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[5]))), 0, 1))))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[6]))), 0, 1))))
	if aI == aJ {
		h = h + 1
		goto u
	}
	l = g
b:
	q = l
r:
	z = c + 272
	f = 0
w:
	ac = z + f
	if q+510-q == f {
		goto x
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))) = b(ad)
	if ad != 0 {
		f = f + 1
		goto w
	}
y:
	if f == 0 {
		goto g
	}
	ae = z + f
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae+-1)), 0, 1))))
	if af == 0 {
		goto h
	}
	if af == 47 {
		goto h
	}
	aN = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))) = b(aN)
	aO = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ae+1)), 0, 1))) = b(aO)
g:
	ag = c + 272
	aP = Fn52134(m, ag, ag, 17692656)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	ah = 0
	A = Fn52209(m, ah, aP, ah)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = A
	aT = 0
	aU = i(*B(p.Add(a, k[2])))
	if aU == aT {
		goto i
	}
	ak = Fn9478(m, 17820240)
	a = m.M
	if ak == 0 {
		goto i
	}
	base.MemoryCopy(m, d+8, i(17820240), ak)
i:
	al = *I(p.Add(a, u(d)))
	if al == 0 {
		goto z
	}
	base.MemoryFill(m, i(17820240), i(0), i(512))
	aV = Fn9466(m, 17820240, al, 511)
	a = m.M
	aW = 0
	*B(p.Add(a, k[7])) = b(aW)
z:
	aX = 0
	aY = i(*B(p.Add(a, k[8])))
	if aY == aX {
		goto j
	}
	am = Fn9478(m, 17906176)
	a = m.M
	an = 512
	if u(am) < u(an) {
		goto A
	}
	D = an
B:
	if D == 0 {
		goto j
	}
	base.MemoryCopy(m, d+521, i(17906176), D)
j:
	if A == 0 {
		goto C
	}
	base.MemoryFill(m, i(17906176), i(0), i(512))
	aZ = Fn9466(m, 17906176, A, 511)
	a = m.M
	a0 = 0
	*B(p.Add(a, k[9])) = b(a0)
C:
	a1 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1034, 1))) = b(a1)
d:
	ao = *I(p.Add(a, v(u(c))+8))
	if ao == 0 {
		goto D
	}
	E = ao
E:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn9058(m, E)
	a = m.M
	if ap != 0 {
		E = ap
		goto E
	}
D:
	m.G0 = c + 1824
	return d
c:
	return 0
a:
	aS = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if ai == 0 {
		goto F
	}
	C = ai
G:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	Fn9058(m, C)
	a = m.M
	if aj != 0 {
		C = aj
		goto G
	}
F:
	Fn9018(m, d, 1036)
	a = m.M
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto c
p:
	az = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w+e)), 0, 1))) = b(az)
	goto q
f:
	goto e
v:
	ab = 288029
H:
	y = ab + 1
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if aL == 47 {
		ab = y
		goto H
	}
	l = y
	goto b
t:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 1, 1))))
	if aK != 47 {
		l = g
		goto b
	}
	if Z != 0 {
		x = Z
		goto s
	}
	l = g
	goto b
x:
	aM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z+f)), 0, 1))) = b(aM)
	goto y
h:
	goto g
A:
	D = am
	goto B
}
func Fn15191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, c, d, aa, ab, A, ac, ad, ae, af, ag, ah, ai, aj, ak, al i
	var am, e, an, ao, ap, aq, ar, as, at, au, av, H, aw, o, g, ax i
	var s, ay, q, az, f, aA, t, aB, K, aC, L, aD, w, C, D, E i
	var F, N, O, P, Q, R, G, x, T, h, aE, y, aF, U, aG, aH i
	var aI, aJ, z, V, aK, W, X, aL, aM, Y, aN, l, aO, aP, aQ, aR i
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, r, a6 i
	var a7, a8, a9, ba, bb, bc, n i
	var bd, be, bf j
	_, _, _ = aq, ay, aB
	Z = m.G0
	c = Z - 48
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 840, 4)))
	ab = *I(p.Add(a, v(u(d))+836))
	if aa == ab {
		goto k
	}
	A = Fn9478(m, l1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = A
	*I(p.Add(a, v(u(c))+36)) = l1
	bd = *J(p.Add(a, v(u(c))+36))
	*J(p.Add(a, u(c))) = bd
	ac = Fn15650(m, d, c, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac&233257023 != 0 {
		n = 0
		goto b
	}
	*I(p.Add(a, v(u(c))+28)) = A
	*I(p.Add(a, v(u(c))+24)) = l1
	ae = *I(p.Add(a, v(u(d))+840))
	af = *I(p.Add(a, v(u(d))+836))
	if ae == af {
		goto i
	}
	ag = Fn15658(m, d, c+24)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto l
	}
	n = 0
b:
	m.G0 = c + 48
	return n
i:
	n = 1
	goto b
k:
	am = *I(p.Add(a, v(u(d))+196))
	e = Fn9782(m, c+24, d+100, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn7959(m, e, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	ap = Fn9478(m, l1)
	a = m.M
	aq = Fn7953(m, e, l1, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	Fn7959(m, e, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	at = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))) = b(at)
	*I(p.Add(a, v(u(c))+16)) = 1
	*I(p.Add(a, v(u(c))+12)) = l0
	au = Fn15792(m, c+12, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto e
	}
	if au != 0 {
		goto m
	}
	r = 1
h:
	a6 = i(*B(p.Add(a, v(u(c))+20)))
	if a6 != 1 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 9969724
	a7 = *I(p.Add(a, v(u(c))+12))
	Fn15035(m, a7+776, c+44)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto o
	}
n:
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ba {
		n = r
		goto b
	}
	bb = *I(p.Add(a, u(e)))
	bc = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, bb, bc&2147483647)
	a = m.M
	n = r
	goto b
a:
	return 0
l:
	*I(p.Add(a, v(u(c))+16)) = A
	*I(p.Add(a, v(u(c))+12)) = l1
	ai = *I(p.Add(a, v(u(d))+840))
	aj = *I(p.Add(a, v(u(d))+836))
	if ai == aj {
		goto i
	}
	ak = Fn15657(m, d, c+12)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	n = ak ^ 1
	goto b
c:
	a2 = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < a3 {
		goto p
	}
	a4 = *I(p.Add(a, u(e)))
	a5 = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, a4, a5&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto a
q:
	r = aV
	goto h
e:
	aX = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))))
	if aY != 1 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 9969724
	aZ = *I(p.Add(a, v(u(c))+12))
	Fn15035(m, aZ+776, c+44)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto s
	}
r:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto c
m:
	if l2 != 0 {
		goto t
	}
	H = 140524607
u:
	aw = *I(p.Add(a, base.MemoryEA(m, 0, 17822424, 4)))
	o = aw + 12
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if g == 0 {
		goto v
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	ay = base.B2i32(s < 0)
	if s < 0 {
		goto w
	}
	q = s
x:
	if q != -1 {
		goto y
	}
	Fn15192(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	H = 140523583
	goto u
v:
	aQ = 0
	aR = *I(p.Add(a, base.MemoryEA(m, 0, 17822432, 4)))
	aS = Fn15193(m, l0, l1, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto e
	}
	if aS == 0 {
		r = aQ
		goto h
	}
	aU = *I(p.Add(a, base.MemoryEA(m, 0, 17822436, 4)))
	aV = Fn15193(m, l0, l1, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto e
	}
	goto q
z:
	r = 0
	goto h
y:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 55, 1))))
	aB = base.B2i32(t < 0)
	if t < 0 {
		goto A
	}
	K = f + 44
B:
	aC = *I(p.Add(a, u(e)))
	if s < 0 {
		goto C
	}
	L = e
D:
	aD = *I(p.Add(a, v(u(f))+48))
	if t < 0 {
		goto E
	}
	w = t
F:
	if u(w) < u(q) {
		goto G
	}
	C = q
H:
	D = 0
	if C == D {
		G = D
		goto j
	}
	E = K
	F = L
	N = C
I:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if O != P {
		goto J
	}
	Q = 1
	R = N + -1
	if R != 0 {
		E = E + Q
		F = F + Q
		N = R
		goto I
	}
	G = D
j:
	if u(w) < u(q) {
		o = g
		goto f
	}
	if G != 0 {
		o = g
		goto f
	}
	x = f + 4
	T = *I(p.Add(a, v(u(d))+20))
	h = *I(p.Add(a, v(u(d))+40))
	aE = m.G0
	y = aE - 16
	m.G0 = y
	if h == 0 {
		goto g
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	if aF == 0 {
		goto g
	}
	U = Fn15750(m, h, y+12)
	a = m.M
	if U == 0 {
		goto g
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if aG != 0 {
		goto g
	}
	aH = *I(p.Add(a, v(u(x))+12))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	aJ = *I(p.Add(a, v(u(x))+8))
	l = base.B2i32(aH&aI == aJ)
d:
	m.G0 = y + 16
	if l == 0 {
		o = g
		goto f
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 4)))
	aP = *I(p.Add(a, v(u(f))+36))
	if (aO|aP)&H == 0 {
		o = g
		goto f
	}
	goto z
w:
	q = ax
	goto x
A:
	K = aA
	goto B
C:
	L = aC
	goto D
E:
	w = aD
	goto F
G:
	C = w
	goto H
J:
	G = O - P
	goto j
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if z == 0 {
		l = 1
		goto d
	}
	if T == 0 {
		goto K
	}
	V = 0
	aK = *I(p.Add(a, k[10]))
	W = Fn15753(m, aK, T, z)
	a = m.M
	X = base.B2i32(W == V)
	if W == V {
		l = X
		goto d
	}
	if h == 0 {
		l = X
		goto d
	}
L:
	aL = Fn9478(m, h)
	a = m.M
	aM = Fn9478(m, z)
	a = m.M
	Y = 0
	aN = Fn52146(m, h, aL, z, aM, Y, 92, 95, 37)
	a = m.M
	l = base.B2i32(aN == Y)
	goto d
K:
	if h != 0 {
		goto L
	}
	l = 0
	goto d
s:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16717(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ao, c, ap, aq, s, ar, as, at, au, av, aw, ax, A, ay, az, e i
	var aA, aB, aC, aD, C, t, d, aE, aF, aG, aH, aI, aJ, D, aK, aL i
	var aM, E, w, F, G, aN, H, K, aO, L, aP, aQ, k, aR, N, aS i
	var O, aT, P, aU, aV, Q, l, aW, R, f, aX, aY, n, aZ, S, a0 i
	var a1, a2, a3, T, a4, a5, a6, U, x, V, W, a7, X, Y, a8, Z i
	var a9, ba, o, bb, bc, aa, bd, be, ab, q, bf, ac, g, bg, bh, r i
	var bi, ad, bj, bk, y, bl, bm, bn, bo, bp, bq, br, h i
	var bs, bt, bu, bv, bw, bx, by, bz, ae, bA, af, bB, ag, ah, ai, bC j
	var aj, ak, bD, z, al, am, an j
	ao = m.G0
	c = ao - 112
	m.G0 = c
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if ap != 1 {
		goto g
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if aq != 4 {
		goto c
	}
	s = *I(p.Add(a, v(u(l0))+164))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 369, 1))))
	if ar != 0 {
		goto h
	}
	as = i(*B(p.Add(a, v(u(s))+272)))
	if as != 1 {
		goto d
	}
	at = i(*B(p.Add(a, v(u(s))+57)))
	if at != 0 {
		goto d
	}
	au = *I(p.Add(a, u(l0)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 776, 4)))
	m.T0[av].(func(*base.Module, i))(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
d:
	ax = *I(p.Add(a, v(u(l0))+116))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 152, 4)))
	e = m.T0[az].(func(*base.Module, i, i) i)(m, A, l0+224)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, v(u(l0))+116))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 106, 1))))
	if aD != 0 {
		goto i
	}
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = C
	*I(p.Add(a, v(u(c))+8)) = 9
	*B(p.Add(a, v(u(c))+12)) = b(C)
	*J(p.Add(a, u(c))) = 1
	t = c + 20
	*I(p.Add(a, v(u(c))+16)) = t
	d = l0 + 280
	aE = *I(p.Add(a, v(u(l0))+164))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 370, 1))))
	if aF != 1 {
		goto j
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if aG != aH {
		goto k
	}
	aI = Fn52037(m, d, e, c)
	a = m.M
	D = aI
l:
	aK = Fn28811(m, c, 30, D)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = i(*B(p.Add(a, v(u(c))+12)))
	if aK&2 == 0 {
		goto m
	}
	*I(p.Add(a, u(c))) = 65
	E = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = 99
	w = 4
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(E+w)), 0, 4))) = 999999999
	F = w + 4
	if F != 32 {
		w = F
		goto n
	}
	*I(p.Add(a, v(u(c))+4)) = 0
m:
	if aM&1 == 0 {
		goto e
	}
	G = *I(p.Add(a, v(u(c))+16))
	aN = *I(p.Add(a, u(c)))
	H = 8
	K = 9
	aO = base.I32_div_s(aN+H, K)
	L = 2
	aP = *I(p.Add(a, v(u(c))+4))
	aQ = base.I32_div_s(aP+H, K)
	k = G
o:
	if u(G+aO<<(uint(L)%32)+aQ<<(uint(L)%32)) <= u(k) {
		goto p
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if aR == 0 {
		k = k + 4
		goto o
	}
e:
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = bs
	bt = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = bt
	P = c + 76
	base.MemoryCopy(m, P, t, i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = P
	if c == d {
		goto q
	}
	bu = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(c))) = bu
	aU = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(c))+8)) = aU
	aV = i(*B(p.Add(a, v(u(d))+12)))
	*B(p.Add(a, v(u(c))+12)) = b(aV)
	Q = 20
	l = Q
r:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 4))) = aW
	R = l + 4
	if R != 56 {
		l = R
		goto r
	}
	*I(p.Add(a, v(u(c))+16)) = c + Q
q:
	f = c + 56
	if d == f {
		goto s
	}
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(d))) = bv
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, v(u(d))+8)) = aX
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	*B(p.Add(a, v(u(d))+12)) = b(aY)
	n = 20
t:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(f+n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 4))) = aZ
	S = n + 4
	if S != 56 {
		n = S
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = l0 + 300
s:
	ae = -1
u:
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8)))
	af = bA + ae
	*J(p.Add(a, v(u(l0))+344)) = af
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 8)))
	am = bB
	an = af
v:
	*B(p.Add(a, v(u(l0))+106)) = b(base.B2i32(an == am))
	h = l0 + 280
b:
	m.G0 = c + 112
	return h
c:
	bq = Fn13000(m, l0, l1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	h = bq
	goto b
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if y == 0 {
		goto w
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 24, 4)))
	m.T0[bm].(func(*base.Module, i))(m, y)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
w:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if bo != 4 {
		goto c
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	h = l0 + bp*56 + 224
	goto b
i:
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8)))
	bj = *I(p.Add(a, v(u(l0))+164))
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(bj)), 370, 1))))
	if bk != 1 {
		goto x
	}
	ah = -1
	ai = ag + ah
	*J(p.Add(a, v(u(l0))+344)) = ai
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 8)))
	z = bC + ah
	al = ai
y:
	*J(p.Add(a, v(u(l0))+352)) = z
	am = z
	an = al
	goto v
j:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if a0 != a1 {
		goto z
	}
	a2 = Fn52036(m, d, e, c)
	a = m.M
	T = a2
A:
	a4 = Fn28811(m, c, 30, T)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = i(*B(p.Add(a, v(u(c))+12)))
	if a4&2 == 0 {
		goto B
	}
	*I(p.Add(a, u(c))) = 65
	U = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = 99
	x = 4
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(U+x)), 0, 4))) = 999999999
	V = x + 4
	if V != 32 {
		x = V
		goto C
	}
	*I(p.Add(a, v(u(c))+4)) = 0
B:
	if a6&1 == 0 {
		goto f
	}
	W = *I(p.Add(a, v(u(c))+16))
	a7 = *I(p.Add(a, u(c)))
	X = 8
	Y = 9
	a8 = base.I32_div_s(a7+X, Y)
	Z = 2
	a9 = *I(p.Add(a, v(u(c))+4))
	ba = base.I32_div_s(a9+X, Y)
	o = W
D:
	if u(W+a8<<(uint(Z)%32)+ba<<(uint(Z)%32)) <= u(o) {
		goto E
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if bb == 0 {
		o = o + 4
		goto D
	}
f:
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = bw
	bx = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = bx
	aa = c + 76
	base.MemoryCopy(m, aa, t, i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = aa
	if c == d {
		goto F
	}
	by = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(c))) = by
	bd = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(c))+8)) = bd
	be = i(*B(p.Add(a, v(u(d))+12)))
	*B(p.Add(a, v(u(c))+12)) = b(be)
	ab = 20
	q = ab
G:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(d+q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 4))) = bf
	ac = q + 4
	if ac != 56 {
		q = ac
		goto G
	}
	*I(p.Add(a, v(u(c))+16)) = c + ab
F:
	g = c + 56
	if d == g {
		goto H
	}
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(d))) = bz
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	*I(p.Add(a, v(u(d))+8)) = bg
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	*B(p.Add(a, v(u(d))+12)) = b(bh)
	r = 20
I:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(g+r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+r)), 0, 4))) = bi
	ad = r + 4
	if ad != 56 {
		r = ad
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = l0 + 300
H:
	ae = 1
	goto u
p:
	aT = 0
	*B(p.Add(a, v(u(c))+12)) = b(aT)
	goto e
h:
	N = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(N)
	if N != 0 {
		h = 0
		goto b
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	O = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4))) = O
	*B(p.Add(a, v(u(l1))+12)) = b(O)
	*J(p.Add(a, u(l1))) = 1
	h = l1
	goto b
a:
	return 0
k:
	aJ = Fn52036(m, d, e, c)
	a = m.M
	D = aJ
	goto l
z:
	a3 = Fn52037(m, d, e, c)
	a = m.M
	T = a3
	goto A
E:
	bc = 0
	*B(p.Add(a, v(u(c))+12)) = b(bc)
	goto f
x:
	aj = 1
	ak = ag + aj
	*J(p.Add(a, v(u(l0))+344)) = ak
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 8)))
	z = bD + aj
	al = ak
	goto y
}
func Fn17367(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, d, D, E, f, F, G, H, J, e, K, L, N, O, r i
	var P, Q, R, T, U, h, V, s, W, X, Y, Z, aa, ab, t, ac i
	var ad, w, ae, x, af, ag, ah, ai, k, aj, ak, al, am, an, ao, ap i
	var aq, y, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, aH, l, aI, aJ, aK, z, aL, n, aM, aN, o, aO, aP, aQ i
	var aR, aS, aT, q, aU, A, aV, aW, aX, aY, aZ, g i
	var a0, a1, a2, a3 j
	_, _ = aw, aE
	C = m.G0
	c = C - 880
	m.G0 = c
	d = Fn52206(m, 24, 16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto j
	}
	if d == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10836904
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = f
	*I(p.Add(a, v(u(d))+12)) = f
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(d))+16)) = F
	*I(p.Add(a, v(u(d))+8)) = d + 12
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 872, 1))) = b(G)
	*B(p.Add(a, v(u(c))+852)) = b(f)
	*I(p.Add(a, v(u(c))+848)) = d
	H = m.G1
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H+384)), 0, 4)))
	e = 0
l:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if u(K) <= u(e) {
		goto m
	}
	L = *I(p.Add(a, v(u(l0))+116))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+e<<2)), 0, 4)))
	O = 0
	*B(p.Add(a, v(u(c))+76)) = b(O)
	r = 766
	*I(p.Add(a, v(u(c))+72)) = r
	*I(p.Add(a, v(u(c))+68)) = 16044356
	*I(p.Add(a, v(u(c))+64)) = r
	*I(p.Add(a, v(u(c))+60)) = c + 80
	P = Fn17272(m, J, N, l0+940, c+60, c+56, c+52)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		goto n
	}
	R = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(R)
	q = 0
h:
	aU = i(*B(p.Add(a, v(u(c))+76)))
	if aU != 1 {
		goto o
	}
	A = 0
	*I(p.Add(a, v(u(c))+72)) = A
	*B(p.Add(a, v(u(c))+76)) = b(A)
	aV = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, aV)
	a = m.M
o:
	if q != 0 {
		e = e + 2
		goto l
	}
	aW = *I(p.Add(a, u(d)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4)))
	m.T0[aX].(func(*base.Module, i))(m, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	g = 1
c:
	m.G0 = c + 880
	return g
j:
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
a:
	return 0
k:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(aZ)
	g = 1
	goto c
i:
	aM = i(*B(p.Add(a, v(u(c))+32)))
	if aM != 1 {
		goto d
	}
	aN = i(*B(p.Add(a, v(u(c))+12)))
	if aN&1 != 0 {
		goto d
	}
	o = *I(p.Add(a, v(u(c))+8))
	if o == 0 {
		goto d
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	m.T0[aP].(func(*base.Module, i))(m, o)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
d:
	aR = i(*S(p.Add(a, v(u(c))+51)))
	if -1 < aR {
		q = n
		goto h
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aT = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, aS, aT&2147483647)
	a = m.M
	q = n
	goto h
p:
	if x == 0 {
		goto q
	}
	aL = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aL)
q:
	n = x ^ 1
	goto i
m:
	aE = Fn28887(m, l1, c+848)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = i(*B(p.Add(a, v(u(c))+872)))
	if aG != 1 {
		goto e
	}
	aH = i(*B(p.Add(a, v(u(c))+852)))
	if aH&1 != 0 {
		goto e
	}
	l = *I(p.Add(a, v(u(c))+848))
	if l == 0 {
		goto e
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	m.T0[aJ].(func(*base.Module, i))(m, l)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
e:
	z = 0
	*B(p.Add(a, v(u(l0))+106)) = b(z)
	g = z
	goto c
b:
	ap = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))))
	if aq != 1 {
		goto r
	}
	y = 0
	*I(p.Add(a, v(u(c))+72)) = y
	*B(p.Add(a, v(u(c))+76)) = b(y)
	ar = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, ar)
	a = m.M
r:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	m.T0[at].(func(*base.Module, i))(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	av = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	if av == 0 {
		goto s
	}
	m.ExcPending = 1
	goto a
n:
	T = *I(p.Add(a, v(u(c))+56))
	U = *I(p.Add(a, v(u(c))+52))
	h = Fn9782(m, c+40, T, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	s = 1
	*B(p.Add(a, v(u(c))+32)) = b(s)
	*B(p.Add(a, v(u(c))+12)) = b(s)
	*I(p.Add(a, v(u(c))+8)) = 0
	W = *I(p.Add(a, v(u(l0))+116))
	X = Fn17339(m, W, e|1, 97857, l0+160, l0+180, c+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto f
	}
	if X == 0 {
		goto t
	}
	Z = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Z)
	n = 0
	goto i
f:
	ag = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if ah != 1 {
		goto g
	}
	ai = i(*B(p.Add(a, v(u(c))+12)))
	if ai&1 != 0 {
		goto g
	}
	k = *I(p.Add(a, v(u(c))+8))
	if k == 0 {
		goto g
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	m.T0[ak].(func(*base.Module, i))(m, k)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
g:
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if -1 < am {
		goto u
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ao = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, an, ao&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto b
t:
	aa = i(*B(p.Add(a, v(u(c))+32)))
	if aa != 1 {
		goto v
	}
	ab = *I(p.Add(a, v(u(c))+8))
	w = ab
w:
	ae = 1
	*B(p.Add(a, v(u(c))+12)) = b(ae)
	x = Fn28845(m, d, h, w)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto f
	}
	goto p
v:
	t = Fn28850(m, c+8)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto f
	}
	ad = 1
	*B(p.Add(a, v(u(c))+32)) = b(ad)
	*I(p.Add(a, v(u(c))+8)) = t
	w = t
	goto w
s:
	m.G0 = c
	aw = Fn9042(m, i(a2))
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn25232(m, 97857)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto x
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(aC)
	Fn9043(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	g = 1
	goto c
x:
	az = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		{
			m.ExcTag = u(az)
			m.ExcVals[0] = v(a3)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17430(m *base.Module, l0 int32) float64 {
	a := m.M
	var g, w, x, y, z, l, A, f, e d
	var C, c, E, F, G, J, K, L, N, O, n, o, P, Q, R, S i
	var q, T, U, V, W, r, X, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var ah, s, ai, aj, ak, al, am, an, ao, t, ap, aq, ar, as, at, h i
	var au, av, aw, ax, ay, az, aA, aB, k, aC, aD, aE i
	var aF, aG, aH, aI j
	g = d(0)
	C = m.G0
	c = C - 160
	m.G0 = c
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 1))))
	switch E {
	case 0, 2, 3, 4, 5:
		goto f
	case 1:
		goto g
	case 6:
		goto h
	case 7:
		goto i
	case 8:
		goto j
	case 9, 10:
		goto k
	case 11:
		goto l
	case 12:
		goto m
	case 13:
		goto n
	case 14:
		goto o
	case 15:
		goto p
	case 16:
		goto q
	case 17:
		goto r
	default:
		e = g
	}
a:
	m.G0 = c + 160
	return e
c:
	aA = i(*B(p.Add(a, v(u(c))+152)))
	if aA != 1 {
		e = f
		goto a
	}
	aB = i(*B(p.Add(a, v(u(c))+132)))
	if aB&1 != 0 {
		e = f
		goto a
	}
	k = *I(p.Add(a, v(u(c))+128))
	if k == 0 {
		e = f
		goto a
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	m.T0[aD].(func(*base.Module, i))(m, k)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	e = f
	goto a
s:
	if ap == 0 {
		goto t
	}
	ax = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ax)
	f = d(0)
	goto c
d:
	ar = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 1))))
	if as != 1 {
		goto e
	}
	at = i(*B(p.Add(a, v(u(c))+132)))
	if at&1 != 0 {
		goto e
	}
	h = *I(p.Add(a, v(u(c))+128))
	if h == 0 {
		goto e
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	m.T0[av].(func(*base.Module, i))(m, h)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
e:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
b:
	return d(0)
u:
	ah = *I(p.Add(a, v(u(c))+116))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	if s == 0 {
		goto v
	}
	ai = *I(p.Add(a, v(u(c))+104))
	m.T0[s].(func(*base.Module, i))(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto w
	}
v:
	al = i(*B(p.Add(a, v(u(c))+123)))
	if al != 0 {
		goto x
	}
	am = i(*B(p.Add(a, v(u(l0))+98)))
	if am != 4 {
		f = l
		goto c
	}
	f = base.F64_promote_f32(base.F32_demote_f64(l))
	goto c
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 774641
	*I(p.Add(a, u(c))) = 845431
	Fn52178(m, 4032, 0, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	e = g
	goto a
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 899342
	*I(p.Add(a, v(u(c))+16)) = 845431
	Fn52178(m, 4032, 0, c+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	e = g
	goto a
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 856374
	*I(p.Add(a, v(u(c))+32)) = 845431
	Fn52178(m, 4032, 0, c+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	e = g
	goto a
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = 774496
	*I(p.Add(a, v(u(c))+48)) = 845431
	Fn52178(m, 4032, 0, c+48)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	e = g
	goto a
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = 899271
	*I(p.Add(a, v(u(c))+64)) = 845431
	Fn52178(m, 4032, 0, c+64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	e = g
	goto a
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 856335
	*I(p.Add(a, v(u(c))+80)) = 845431
	Fn52178(m, 4032, 0, c+80)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	e = g
	goto a
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = 850271
	*I(p.Add(a, v(u(c))+96)) = 845431
	Fn52178(m, 4032, 0, c+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto y
	}
	e = g
	goto a
k:
	n = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 1))) = b(n)
	*B(p.Add(a, v(u(c))+132)) = b(n)
	o = 0
	*I(p.Add(a, v(u(c))+128)) = o
	*I(p.Add(a, v(u(c))+124)) = o
	P = Fn17425(m, l0, c+128, c+124)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	if P == 0 {
		goto z
	}
	R = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(R)
	f = d(0)
	goto c
j:
	y = Fn17329(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	e = y
	goto a
i:
	x = Fn13007(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	e = x
	goto a
h:
	w = Fn13008(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	e = w
	goto a
g:
	G = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 132, 4)))
	aG = m.T0[J].(func(*base.Module, i) j)(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	e = base.F64_convert_i64_u(aG)
	goto a
f:
	aF = Fn17431(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	e = base.F64_convert_i64_s(aF)
	goto a
z:
	S = i(*B(p.Add(a, v(u(l0))+106)))
	if S != 0 {
		f = d(0)
		goto c
	}
	q = *I(p.Add(a, v(u(c))+124))
	if q != 0 {
		z = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 8)))
		f = z
		goto c
	}
	T = 0
	*B(p.Add(a, v(u(c))+123)) = b(T)
	*I(p.Add(a, v(u(c))+116)) = 10035456
	*I(p.Add(a, v(u(c))+112)) = 9774
	l = Fn28920(m, c+128, c+104, c+123)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		goto u
	}
	V = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if r == 0 {
		goto A
	}
	X = *I(p.Add(a, v(u(c))+104))
	m.T0[r].(func(*base.Module, i))(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto B
	}
A:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto d
B:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	goto b
w:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	an = i(*H(p.Add(a, v(u(l0))+246)))
	ao = i(*B(p.Add(a, v(u(l0))+98)))
	if ao == 5 {
		goto C
	}
	t = 788572
D:
	ap = Fn17429(m, an, t, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto d
	}
	goto s
C:
	t = 936065
	goto D
t:
	ay = i(*B(p.Add(a, v(u(l0))+106)))
	if ay != 0 {
		f = d(0)
		goto c
	}
	az = *I(p.Add(a, v(u(l0))+252))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(az)), 32, 8)))
	f = A
	goto c
}
func Fn18186(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, au, c, av, O, aw, ax, g, ay, P, az, aA, Q, aB, x, f i
	var k, aC, l, R, aD, aE, aF, aG, aH, aI, aJ, aK, aL, n, T, aM i
	var aN, U, aO, y, z, aP, o, V, aQ, aR, aS, aT, aU, aV, aW, aX i
	var aY, q, W, aZ, a0, X, a1, A, Y, h, r, Z, aa, s, a2, ab i
	var a3, a4, d, ac, C, D, E, ad, ae, af, ag, ah, F, a5, a6, a7 i
	var a8, a9, ba, bb, bc, bd, ai, be, bf, aj, bg, G, ak, bh, al, am i
	var bi, t, H, K, bj, bk, bl, bm, bn, bo, an, bp, bq, ao, br, L i
	var bs, bt, ap, bu, bv, aq, bw, e, bx, ar, by, bz, as, bA, w i
	var at, bB j
	N = 0
	au = m.G0
	c = au - 208
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(N)
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 144, 4)))
	g = m.T0[ax].(func(*base.Module, i, i) i)(m, O, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto g
	}
	if g != 0 {
		goto m
	}
	P = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(P)
	if P != 0 {
		w = N
		goto d
	}
	az = *I(p.Add(a, v(u(l0))+44))
	aA = i(*B(p.Add(a, v(u(l0))+40)))
	if aA != 1 {
		goto n
	}
	Q = 0
	*I(p.Add(a, v(u(l0))+36)) = Q
	*B(p.Add(a, v(u(l0))+40)) = b(Q)
	aB = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, aB)
	a = m.M
n:
	x = 0
	*B(p.Add(a, v(u(l0))+40)) = b(x)
	*I(p.Add(a, v(u(l0))+36)) = x
	*I(p.Add(a, v(u(l0))+28)) = x
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = az
	w = l0 + 24
d:
	m.G0 = c + 208
	return w
m:
	f = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = f
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 1))) = b(k)
	*I(p.Add(a, v(u(c))+120)) = k
	at = 0
	*J(p.Add(a, v(u(c))+108)) = at
	*I(p.Add(a, v(u(c))+116)) = f
	*B(p.Add(a, v(u(c))+24)) = b(k)
	*I(p.Add(a, v(u(c))+20)) = k
	*J(p.Add(a, v(u(c))+8)) = at
	*I(p.Add(a, v(u(c))+16)) = f
	aC = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	if f == R {
		goto o
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	aF = Fn9471(m, aD, aE)
	a = m.M
	if aF != 0 {
		goto p
	}
o:
	aG = *I(p.Add(a, u(l)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 144, 4)))
	aI = m.T0[aH].(func(*base.Module, i, i) i)(m, l, c+108)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	n = aI
q:
	if n != 0 {
		goto r
	}
	T = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(T)
	if T != 0 {
		goto c
	}
	aM = *I(p.Add(a, v(u(l0))+44))
	aN = i(*B(p.Add(a, v(u(l0))+40)))
	if aN != 1 {
		goto s
	}
	U = 0
	*I(p.Add(a, v(u(l0))+36)) = U
	*B(p.Add(a, v(u(l0))+40)) = b(U)
	aO = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, aO)
	a = m.M
s:
	y = 0
	*B(p.Add(a, v(u(l0))+40)) = b(y)
	*I(p.Add(a, v(u(l0))+36)) = y
	*I(p.Add(a, v(u(l0))+28)) = y
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = aM
	e = l0 + 24
b:
	bx = i(*B(p.Add(a, v(u(c))+24)))
	if bx != 1 {
		goto t
	}
	ar = 0
	*I(p.Add(a, v(u(c))+20)) = ar
	*B(p.Add(a, v(u(c))+24)) = b(ar)
	by = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, by)
	a = m.M
t:
	bz = i(*B(p.Add(a, v(u(c))+124)))
	if bz != 1 {
		w = e
		goto d
	}
	as = 0
	*I(p.Add(a, v(u(c))+120)) = as
	*B(p.Add(a, v(u(c))+124)) = b(as)
	bA = *I(p.Add(a, v(u(c))+108))
	Fn9058(m, bA)
	a = m.M
	w = e
	goto d
g:
	return 0
c:
	e = 0
	goto b
h:
	e = g
	goto b
a:
	bs = i(m.ExcTag)
	bB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if bt != 1 {
		goto u
	}
	ap = 0
	*I(p.Add(a, v(u(c))+20)) = ap
	*B(p.Add(a, v(u(c))+24)) = b(ap)
	bu = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, bu)
	a = m.M
u:
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 1))))
	if bv != 1 {
		goto v
	}
	aq = 0
	*I(p.Add(a, v(u(c))+120)) = aq
	*B(p.Add(a, v(u(c))+124)) = b(aq)
	bw = *I(p.Add(a, v(u(c))+108))
	Fn9058(m, bw)
	a = m.M
v:
	{
		m.ExcTag = u(bs)
		m.ExcVals[0] = v(bB)
		m.ExcPending = 1
	}
	goto g
p:
	aK = Fn11996(m, f, l, c+108)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	n = aK
	goto q
r:
	z = *I(p.Add(a, v(u(l0))+44))
	aP = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	if z == V {
		goto w
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	aS = Fn9471(m, aQ, aR)
	a = m.M
	if aS != 0 {
		goto x
	}
w:
	aT = *I(p.Add(a, u(o)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 144, 4)))
	aV = m.T0[aU].(func(*base.Module, i, i) i)(m, o, c+8)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	q = aV
y:
	if q != 0 {
		goto z
	}
	W = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(W)
	if W != 0 {
		goto c
	}
	aZ = *I(p.Add(a, v(u(l0))+44))
	a0 = i(*B(p.Add(a, v(u(l0))+40)))
	if a0 != 1 {
		goto A
	}
	X = 0
	*I(p.Add(a, v(u(l0))+36)) = X
	*B(p.Add(a, v(u(l0))+40)) = b(X)
	a1 = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, a1)
	a = m.M
A:
	A = 0
	*B(p.Add(a, v(u(l0))+40)) = b(A)
	*I(p.Add(a, v(u(l0))+36)) = A
	*I(p.Add(a, v(u(l0))+28)) = A
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = aZ
	e = l0 + 24
	goto b
x:
	aX = Fn11996(m, z, o, c+8)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	q = aX
	goto y
z:
	Y = *I(p.Add(a, v(u(g))+4))
	if Y == 0 {
		goto h
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if h == 0 {
		goto h
	}
	r = l0 + 200
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	aa = *I(p.Add(a, u(g)))
	s = aa + Y
	a2 = m.G1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(a2+384)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 1504, 4)))
	a4 = *I(p.Add(a, u(n)))
	d = aa
e:
	if u(s) <= u(d) {
		e = r
		goto b
	}
	ac = d + h
	if u(s) < u(ac) {
		goto i
	}
	C = 0
	if h == C {
		F = C
		goto j
	}
	D = a4
	E = d
	ad = h
B:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if ae != af {
		goto C
	}
	ag = 1
	ah = ad + -1
	if ah != 0 {
		D = D + ag
		E = E + ag
		ad = ah
		goto B
	}
	F = C
j:
	if F != 0 {
		goto i
	}
	if u(Z) <= u(h) {
		goto k
	}
	a5 = *I(p.Add(a, v(u(l0))+204))
	if u(Z+s-(d+h)+a5) <= u(a3) {
		goto k
	}
	a6 = *I(p.Add(a, u(l0)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 664, 4)))
	a8 = m.T0[a7].(func(*base.Module, i) i)(m, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = Fn18164(m, l0, ab, a8)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	e = ba
	goto b
D:
	an = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(an)
	if an != 0 {
		goto c
	}
	bp = *I(p.Add(a, v(u(l0))+44))
	bq = i(*B(p.Add(a, v(u(l0))+40)))
	if bq != 1 {
		goto E
	}
	ao = 0
	*I(p.Add(a, v(u(l0))+36)) = ao
	*B(p.Add(a, v(u(l0))+40)) = b(ao)
	br = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, br)
	a = m.M
E:
	L = 0
	*B(p.Add(a, v(u(l0))+40)) = b(L)
	*I(p.Add(a, v(u(l0))+36)) = L
	*I(p.Add(a, v(u(l0))+28)) = L
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = bp
	e = l0 + 24
	goto b
i:
	ak = *I(p.Add(a, v(u(g))+8))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 108, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 4, 4)))
	if al == 0 {
		goto l
	}
	am = m.T0[al].(func(*base.Module, i, i, i) i)(m, ak, d, s)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if am == 0 {
		goto l
	}
	t = d
	H = am
	K = 0
F:
	if H == 0 {
		goto G
	}
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	bk = Fn9813(m, r, bj)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	t = t + 1
	H = H + -1
	K = K | bk
	goto F
C:
	F = ae - af
	goto j
k:
	bc = Fn28763(m, r, q)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		d = ac
		goto e
	}
	ai = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ai)
	if ai != 0 {
		goto c
	}
	be = *I(p.Add(a, v(u(l0))+44))
	bf = i(*B(p.Add(a, v(u(l0))+40)))
	if bf != 1 {
		goto H
	}
	aj = 0
	*I(p.Add(a, v(u(l0))+36)) = aj
	*B(p.Add(a, v(u(l0))+40)) = b(aj)
	bg = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, bg)
	a = m.M
H:
	G = 0
	*B(p.Add(a, v(u(l0))+40)) = b(G)
	*I(p.Add(a, v(u(l0))+36)) = G
	*I(p.Add(a, v(u(l0))+28)) = G
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = be
	e = l0 + 24
	goto b
f:
	goto D
G:
	if K&1 == 0 {
		d = t
		goto e
	}
	goto f
l:
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	bn = Fn9813(m, r, bm)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		d = d + 1
		goto e
	}
	goto f
	goto f
}
func Fn18204(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ba, d, K, bb, A, ag, bc, bd, be, bf, bg, bh, bi, bj, bk, e i
	var ah, bl, ai, aj, ak, bm, bn, al, bo, L, am, C, bp, D, an, bq i
	var br, bs, bt, bu, bv, bw, bx, by, N, ao, bz, bA, ap, bB, O, E i
	var c, aq, r, h, ar, F, bC, bD, bE, l, as, s, at, bF, bG, au i
	var bH, av, aw, P, Q, R, ax, ay, az, aA, aB, S, g, bI, n, t i
	var aC, aD, bJ, bK, aE, bL, aF, aG, T, U, V, aH, aI, aJ, aK, aL i
	var W, w, aM, X, Y, Z, aN, aO, aP, aQ, aR, aa, x, bM, G, aS i
	var ab, ac, ad, aT, aU, aV, aW, aX, ae, bN, bO, o, H, aY, bP, bQ i
	var aZ, bR, a0, a1, bS, a2, q, k, a3, bT, f, a4, bU, af, bV, a5 i
	var bW, bX, a6, a7, bY, bZ, a8, b0, y, b1, a9, b2, z i
	var b3 j
	ba = m.G0
	d = ba - 112
	m.G0 = d
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	if K == ag {
		goto n
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 16, 4)))
	be = Fn9471(m, bc, bd)
	a = m.M
	if be != 0 {
		goto o
	}
n:
	bf = *I(p.Add(a, u(A)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 144, 4)))
	bh = m.T0[bg].(func(*base.Module, i, i) i)(m, A, l1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto g
	}
	e = bh
p:
	ah = *I(p.Add(a, v(u(l0))+116))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(ai)
	aj = 0
	if ai != 0 {
		z = aj
		goto c
	}
	if e != 0 {
		goto q
	}
	ak = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ak)
	if ak != 0 {
		z = aj
		goto c
	}
	bm = *I(p.Add(a, v(u(l0))+44))
	bn = i(*B(p.Add(a, v(u(l0))+40)))
	if bn != 1 {
		goto r
	}
	al = 0
	*I(p.Add(a, v(u(l0))+36)) = al
	*B(p.Add(a, v(u(l0))+40)) = b(al)
	bo = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, bo)
	a = m.M
r:
	L = 0
	*B(p.Add(a, v(u(l0))+40)) = b(L)
	*I(p.Add(a, v(u(l0))+36)) = L
	*I(p.Add(a, v(u(l0))+28)) = L
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = bm
	z = l0 + 24
c:
	m.G0 = d + 112
	return z
o:
	bj = Fn11996(m, K, A, l1)
	a = m.M
	bk = m.ExcPending
	if bk == 0 {
		e = bj
		goto p
	}
g:
	return 0
q:
	am = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 1))) = b(am)
	*I(p.Add(a, v(u(d))+24)) = am
	*J(p.Add(a, v(u(d))+12)) = 0
	C = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, v(u(d))+20)) = C
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if bp == 2 {
		goto s
	}
	E = l0 + 180
t:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if c == 0 {
		goto e
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(aq) < u(c) {
		goto e
	}
	r = *I(p.Add(a, u(e)))
	h = r + aq
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 1))))
	F = *I(p.Add(a, u(E)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 108, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 4, 4)))
	if bE == 0 {
		goto u
	}
	if ar&1 != 0 {
		goto v
	}
	g = r
f:
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 205, 1))))
	if bI != 1 {
		q = h
		k = g
		goto a
	}
	if c == 1 {
		goto w
	}
	n = h
x:
	t = g
y:
	aC = t + c
	if u(n) <= u(aC) {
		goto z
	}
	aD = *I(p.Add(a, v(u(e))+8))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 108, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 4, 4)))
	aE = m.T0[bK].(func(*base.Module, i, i, i) i)(m, aD, t, n)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	aF = 1
	if u(aF) < u(aE) {
		goto A
	}
	aG = aF
B:
	t = t + aG
	goto y
d:
	b1 = i(*B(p.Add(a, v(u(d))+28)))
	if b1 != 1 {
		z = y
		goto c
	}
	a9 = 0
	*I(p.Add(a, v(u(d))+24)) = a9
	*B(p.Add(a, v(u(d))+28)) = b(a9)
	b2 = *I(p.Add(a, v(u(d))+12))
	Fn9058(m, b2)
	a = m.M
	z = y
	goto c
e:
	y = e
	goto d
b:
	bY = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 1))))
	if bZ != 1 {
		goto C
	}
	a8 = 0
	*I(p.Add(a, v(u(d))+24)) = a8
	*B(p.Add(a, v(u(d))+28)) = b(a8)
	b0 = *I(p.Add(a, v(u(d))+12))
	Fn9058(m, b0)
	a = m.M
C:
	{
		m.ExcTag = u(bY)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto g
s:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 44, 4)))
	if C == an {
		goto D
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 16, 4)))
	bs = Fn9471(m, bq, br)
	a = m.M
	if bs != 0 {
		goto E
	}
D:
	bt = *I(p.Add(a, u(D)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 144, 4)))
	bv = m.T0[bu].(func(*base.Module, i, i) i)(m, D, d+12)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	N = bv
F:
	if N != 0 {
		E = N
		goto t
	}
	ao = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ao)
	if ao != 0 {
		y = 0
		goto d
	}
	bz = *I(p.Add(a, v(u(l0))+44))
	bA = i(*B(p.Add(a, v(u(l0))+40)))
	if bA != 1 {
		goto G
	}
	ap = 0
	*I(p.Add(a, v(u(l0))+36)) = ap
	*B(p.Add(a, v(u(l0))+40)) = b(ap)
	bB = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, bB)
	a = m.M
G:
	O = 0
	*B(p.Add(a, v(u(l0))+40)) = b(O)
	*I(p.Add(a, v(u(l0))+36)) = O
	*I(p.Add(a, v(u(l0))+28)) = O
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = bz
	y = l0 + 24
	goto d
E:
	bx = Fn11996(m, C, D, d+12)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	N = bx
	goto F
a:
	a3 = *I(p.Add(a, u(e)))
	if k != a3 {
		goto H
	}
	bT = *I(p.Add(a, v(u(e))+4))
	if q == k+bT {
		goto e
	}
H:
	f = l0 + 160
	a4 = k - a3
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if bU != 1 {
		goto I
	}
	af = 0
	*I(p.Add(a, v(u(f))+12)) = af
	*B(p.Add(a, v(u(f))+16)) = b(af)
	bV = *I(p.Add(a, u(f)))
	Fn9058(m, bV)
	a = m.M
	*I(p.Add(a, u(f))) = af
I:
	a5 = 0
	*B(p.Add(a, v(u(f))+16)) = b(a5)
	*I(p.Add(a, v(u(f))+4)) = q - k
	bW = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(f))+8)) = bW
	bX = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(f))) = bX + a4
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if a6 != 0 {
		goto J
	}
	a7 = a5
K:
	*I(p.Add(a, v(u(f))+12)) = a7
	y = f
	goto d
w:
	bN = *I(p.Add(a, u(E)))
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 1))))
	o = g
	H = g
h:
	if u(o) < u(h) {
		goto L
	}
	q = H
	k = g
	goto a
u:
	if ar&1 != 0 {
		goto M
	}
	x = r
i:
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 205, 1))))
	if bM != 1 {
		q = h
		k = x
		goto a
	}
	G = h
N:
	if u(G) < u(x+c) {
		goto O
	}
	aS = G + (0 - c)
	ab = 0
	if c == ab {
		ae = ab
		goto j
	}
	ac = aS
	ad = F
	aT = c
P:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if aU != aV {
		goto Q
	}
	aW = 1
	aX = aT + -1
	if aX != 0 {
		ac = ac + aW
		ad = ad + aW
		aT = aX
		goto P
	}
	ae = ab
j:
	if ae == 0 {
		G = aS
		goto N
	}
O:
	q = G
	k = x
	goto a
v:
	l = r
R:
	as = l + c
	if u(h) < u(as) {
		g = l
		goto f
	}
	s = 0
S:
	if u(c) <= u(s) {
		goto T
	}
	at = *I(p.Add(a, v(u(e))+8))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 108, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 4, 4)))
	au = m.T0[bG].(func(*base.Module, i, i, i) i)(m, at, l+s, h)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	av = 1
	if u(av) < u(au) {
		goto U
	}
	aw = av
V:
	s = aw + s
	goto S
W:
	g = l
	goto f
T:
	if s != c {
		g = l
		goto f
	}
	P = 0
	if c == P {
		S = P
		goto k
	}
	Q = l
	R = F
	ax = c
X:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if ay != az {
		goto Y
	}
	aA = 1
	aB = ax + -1
	if aB != 0 {
		Q = Q + aA
		R = R + aA
		ax = aB
		goto X
	}
	S = P
k:
	if S == 0 {
		l = as
		goto R
	}
	goto W
U:
	aw = au
	goto V
Y:
	S = ay - az
	goto k
z:
	if aC != n {
		q = n
		k = g
		goto a
	}
	T = 0
	if c == T {
		W = T
		goto l
	}
	U = t
	V = F
	aH = c
Z:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if aI != aJ {
		goto aa
	}
	aK = 1
	aL = aH + -1
	if aL != 0 {
		U = U + aK
		V = V + aK
		aH = aL
		goto Z
	}
	W = T
l:
	if W != 0 {
		q = n
		k = g
		goto a
	}
	n = n + (0 - c)
	goto x
A:
	aG = aE
	goto B
aa:
	W = aI - aJ
	goto l
M:
	w = r
ab:
	aM = w + c
	if u(h) < u(aM) {
		x = w
		goto i
	}
	X = 0
	if c == X {
		aa = X
		goto m
	}
	Y = w
	Z = F
	aN = c
ac:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if aO != aP {
		goto ad
	}
	aQ = 1
	aR = aN + -1
	if aR != 0 {
		Y = Y + aQ
		Z = Z + aQ
		aN = aR
		goto ac
	}
	aa = X
m:
	if aa == 0 {
		w = aM
		goto ab
	}
	x = w
	goto i
ad:
	aa = aO - aP
	goto m
Q:
	ae = aU - aV
	goto j
L:
	aY = *I(p.Add(a, v(u(e))+8))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 108, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 4, 4)))
	aZ = m.T0[bQ].(func(*base.Module, i, i, i) i)(m, aY, o, h)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	if aZ != 0 {
		a0 = o + aZ
		o = a0
		H = a0
		goto h
	}
	a1 = o + 1
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if bS == bO&255 {
		goto ae
	}
	a2 = a1
af:
	o = a1
	H = a2
	goto h
ae:
	a2 = H
	goto af
J:
	a7 = a6 - a4
	goto K
}
func Fn18271(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, am j
	var an, c, ao, D, d, ap, E, aq, ar, as, at, au, n, av, F, aw i
	var G, ax, ay, az, aA, o, aB, aC, H, q, r, aD, aE, aF, K, aG i
	var aH, aI, L, h, aJ, s, N, O, t, w, aK, P, aL, aM, aN, aO i
	var aP, Q, aQ, aR, f, aS, R, S, T, aT, aU, aV, aW, U, V, W i
	var X, aX, aY, aZ, a0, a1, k, Y, e, Z, a2, a3, a4, aa, a5, a6 i
	var a7, ab, ac, ad, a8, a9, ba, bb, bc, ae, bd, be, bf, bg, bh, x i
	var l, af, ag, y, bi, ah, bj, ai, bk, bl, bm, aj, ak, bn, bo, bp i
	var bq, br, bs, bt, z, bu, bv, bw, al, bx, A, g i
	_, _ = ar, bg
	C = 0
	an = m.G0
	c = an - 32
	m.G0 = c
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 44, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = C
	*I(p.Add(a, v(u(c))+4)) = D
	ap = m.G1
	E = ap + 384
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ar = Fn14573(m, aq, c+4, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, v(u(c))+12))
	switch at {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
l:
	R = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(R)
	if R != 0 {
		goto b
	}
d:
	bv = *I(p.Add(a, v(u(l0))+44))
	bw = i(*B(p.Add(a, v(u(l0))+40)))
	if bw != 1 {
		goto m
	}
	al = 0
	*I(p.Add(a, v(u(l0))+36)) = al
	*B(p.Add(a, v(u(l0))+40)) = b(al)
	bx = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, bx)
	a = m.M
m:
	A = 0
	*B(p.Add(a, v(u(l0))+40)) = b(A)
	*I(p.Add(a, v(u(l0))+36)) = A
	*I(p.Add(a, v(u(l0))+28)) = A
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = bv
	g = l0 + 24
c:
	m.G0 = c + 32
	return g
a:
	return 0
b:
	g = 0
	goto c
n:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	if S == 0 {
		goto o
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 156, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 108, 4)))
	aV = m.T0[aU].(func(*base.Module, i) i)(m, T)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	k = aV
e:
	Y = k & 1
	e = Y + k
	Z = *I(p.Add(a, u(E)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 1504, 4)))
	if u(a2) < u(e) {
		goto p
	}
	aa = l0 + 160
	a5 = *I(p.Add(a, v(u(l0))+172))
	if u(e) < u(a5) {
		goto f
	}
	a6 = Fn28750(m, aa, e)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto f
	}
	ab = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ab)
	if ab != 0 {
		goto b
	}
	goto d
j:
	aP = *I(p.Add(a, v(u(l0))+116))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 144, 4)))
	f = m.T0[aR].(func(*base.Module, i, i) i)(m, Q, l1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if f != 0 {
		goto n
	}
	goto l
k:
	au = *I(p.Add(a, v(u(l0))+116))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 98, 1))))
	F = (av + -7) & 255
	if 11 < u(F) {
		G = 132
		goto q
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(F<<2)), 10108192, 4)))
	G = aw
q:
	ax = *I(p.Add(a, u(n)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+G)), 0, 4)))
	am = m.T0[ay].(func(*base.Module, i) j)(m, n)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 105, 1))))
	if aB != 1 {
		goto g
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 106, 1))))
	if aC != 1 {
		goto g
	}
	H = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(H)
	if H == 0 {
		goto d
	}
	goto b
g:
	q = l0 + 160
	r = *I(p.Add(a, v(u(c))+8))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if u(r) < u(aD) {
		L = o
		h = r
		goto h
	}
	aE = Fn28750(m, q, r)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto r
	}
	K = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(K)
	if K != 0 {
		goto b
	}
	goto d
h:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 107, 1))))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = am
	if h == 0 {
		goto i
	}
	N = 8
	if u(h) < u(N) {
		goto s
	}
	O = N
t:
	t = 0
	w = c + 24 | 7
u:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s+t)), 0, 1))) = b(aK)
	P = t + 1
	if O != P {
		t = P
		w = w + -1
		goto u
	}
	if aJ&1 != 0 {
		goto i
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	aM = aL ^ 128
	*B(p.Add(a, u(s))) = b(aM)
i:
	aN = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(l0))+164)) = aN
	aO = 0
	*B(p.Add(a, v(u(l0))+106)) = b(aO)
	g = q
	goto c
r:
	aG = *I(p.Add(a, v(u(l0))+116))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	aI = *I(p.Add(a, v(u(c))+8))
	L = aH
	h = aI
	goto h
s:
	O = h
	goto t
o:
	U = *I(p.Add(a, v(u(l0))+184))
	if U != 0 {
		k = U
		goto e
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	if u(W) < u(V) {
		goto v
	}
	X = W
w:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 20, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i, i) i)(m, d, X*aX)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	k = a0
	goto e
v:
	X = V
	goto w
p:
	a3 = Fn18164(m, l0, Z, 348596)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	g = a3
	goto c
f:
	ac = *I(p.Add(a, v(u(l0))+188))
	if ac == 0 {
		goto x
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 156, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 108, 4)))
	ba = m.T0[a9].(func(*base.Module, i) i)(m, ad)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *I(p.Add(a, v(u(l0))+188))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 156, 4)))
	bd = *I(p.Add(a, v(u(l0))+160))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 224, 4)))
	bg = m.T0[bf].(func(*base.Module, i, i, i) i)(m, ae, bd, e)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	z = ba
y:
	bu = 0
	*B(p.Add(a, v(u(l0))+106)) = b(bu)
	*I(p.Add(a, v(u(l0))+164)) = z - Y&base.B2i32(z == e)
	g = aa
	goto c
x:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	af = x + l
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	if y == 0 {
		goto z
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 16, 4)))
	ah = m.T0[bi].(func(*base.Module, i, i, i, i) i)(m, d, x, af, y)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if u(ah) < u(l) {
		goto A
	}
	ai = l
B:
	aj = ai
	ak = y
C:
	bn = *I(p.Add(a, v(u(l0))+160))
	bo = *I(p.Add(a, u(f)))
	bp = *I(p.Add(a, v(u(l0))+180))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 16, 4)))
	bs = m.T0[br].(func(*base.Module, i, i, i, i, i, i, i) i)(m, d, bn, e, ak, bo, aj, bp)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	z = bs
	goto y
z:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	bl = m.T0[bk].(func(*base.Module, i, i, i) i)(m, d, x, af)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aj = l
	ak = bl
	goto C
A:
	ai = ah
	goto B
}
func Fn18936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a7, e, an, a8, a9, ao, b, ap, n, aq, B, ar, C, E, ba, F i
	var bb, bc, c, bd, o, as, G, at, H, K, be, L, N, q, O, bf i
	var P, au, Q, av, R, S, bg, T, aw, bh, f, r, ax, U, V, ay i
	var W, X, bi, g, az, bj, bk, aA, bl, bm, aB, bn, Y, aC, Z, aD i
	var aa, ab, bo, ac, h i
	var bp, aE, aF, bq, s, t, w, aG, x, aH, aI, aJ, br, bs d
	var aK, bt, ad, bu, aL, aM, aN, bv, aO, ae, aP, aQ, aR, bw, aS, af j
	var ag, y, k, ah, aT, aU, l, ai, z, A, aV, aW, aj, aX, aY, aZ j
	var ak, a0, al, bx, a1, a2, a3, am, a4, a5, a6 j
	_, _ = bd, bj
	a7 = m.G0
	e = a7 - 32
	m.G0 = e
	an = 1
	if l2 == 0 {
		h = an
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l2
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if a8 == 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+80)) = 0
h:
	bp = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(l0))+8)) = bp
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l0))+24)) = a9
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	b = l1 + 80
	if ao == b {
		goto i
	}
	ap = l0 + 72
	n = ao
	aK = 0
j:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if aq == 0 {
		goto k
	}
	B = aq
l:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if ar != 0 {
		B = ar
		goto l
	}
	F = B
m:
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8)))
	ad = bt + aK
	if F != b {
		n = F
		aK = ad
		goto j
	}
	if base.B2i32(ad == 0) == 0 {
		goto n
	}
i:
	bu = *J(p.Add(a, v(u(l1))+24))
	if bu == 0 {
		goto o
	}
	aE = d(1)
p:
	*D(p.Add(a, v(u(l0))+16)) = aE
	h = 0
a:
	m.G0 = e + 32
	return h
n:
	aL = *J(p.Add(a, v(u(l1))+24))
	aF = base.F64_convert_i64_u(aL + ad)
	*D(p.Add(a, v(u(l0))+16)) = base.F64_div(base.F64_convert_i64_u(aL), aF)
	bb = Fn18934(m, ap, l2)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto d
	}
	if bb != 0 {
		h = an
		goto a
	}
	aM = 0
	c = *I(p.Add(a, v(u(l1))+76))
	bd = base.B2i32(c == b)
	if c == b {
		ae = aM
		goto q
	}
	aN = aM
	o = c
r:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if as == 0 {
		goto s
	}
	G = as
t:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if at != 0 {
		G = at
		goto t
	}
	L = G
u:
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8)))
	aO = bv + aN
	if L != b {
		aN = aO
		o = L
		goto r
	}
	ae = aO
q:
	if l2 == 1 {
		z = ae
		goto b
	}
	aP = 1
	aQ = ae << (uint(aP) % 64)
	aR = base.I64_extend_i32_u(l2 + -1)
	bw = base.I64_div_u_s(aQ, aR)
	aS = bw + aP
	if v(aQ) < v(aR) {
		z = aS
		goto b
	}
	af = aS
	N = 0
	ag = 0
v:
	y = j(v(af+ag) >> 1)
	if c == b {
		goto e
	}
	k = 0
	q = c
	O = 1
w:
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8)))
	if base.B2i32(k == 0) == 0 {
		goto x
	}
	aU = 0
	P = O
y:
	if u(P) <= u(l2) {
		goto z
	}
	l = af
	ai = y
A:
	if v(l) <= v(ai+1) {
		z = l
		goto b
	}
	if u(N) < 9 {
		af = l
		N = N + 1
		ag = ai
		goto v
	}
	z = l
b:
	aw = 0
	if c == b {
		h = aw
		goto a
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	A = 0
	f = c
	aV = A
	aW = A
	r = c + 16
	ax = bh
	aj = A
	aX = A
B:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if U == 0 {
		goto C
	}
	V = U
D:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if ay != 0 {
		V = ay
		goto D
	}
	g = V
E:
	az = ax + -1
	aY = 1
	aZ = aj + aY
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	a0 = ak + aW
	al = aV + base.I64_extend_i32_u(base.B2i32(ak == aY))
	bj = base.B2i32(g == b)
	if g == b {
		goto c
	}
	bk = *I(p.Add(a, v(u(l0))+80))
	if u(az) <= u(l2+(bk^-1)) {
		goto c
	}
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	a1 = ak + aX
	if v(z) < v(bx+a1) {
		goto c
	}
	a4 = al
	Y = U
	aC = r
	a5 = aZ
	a6 = a1
F:
	if Y == 0 {
		goto G
	}
	Z = Y
H:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if aD != 0 {
		Z = aD
		goto H
	}
	ac = Z
I:
	if ac != b {
		f = ac
		aV = a4
		aW = a0
		r = aC
		ax = az
		aj = a5
		aX = a6
		goto B
	}
	h = aw
	goto a
k:
	C = n
J:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if C != ba {
		C = E
		goto J
	}
	F = E
	goto m
o:
	aE = d(0)
	goto p
d:
	return 0
s:
	H = o
K:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if H != be {
		H = K
		goto K
	}
	L = K
	goto u
e:
	l = y
	ai = ag
	goto A
x:
	bf = base.B2i32(v(y) < v(ah+k))
	if v(y) < v(ah+k) {
		goto L
	}
	aT = k
M:
	aU = aT
	P = O + bf
	goto y
L:
	aT = 0
	goto M
z:
	au = *I(p.Add(a, v(u(q))+4))
	if au == 0 {
		goto N
	}
	Q = au
O:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if av != 0 {
		Q = av
		goto O
	}
	T = Q
P:
	if T != b {
		k = aU + ah
		q = T
		O = P
		goto w
	}
	goto e
N:
	R = q
Q:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if R != bg {
		R = S
		goto Q
	}
	T = S
	goto P
R:
	h = 1
	goto a
C:
	W = f
S:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if W != bi {
		W = X
		goto S
	}
	g = X
	goto E
c:
	if base.B2i32(aj == 0) == 0 {
		goto T
	}
	a3 = 1
U:
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = a3
	br = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	bs = *D(p.Add(a, v(u(f))+16))
	*D(p.Add(a, v(u(e))+16)) = base.F64_div(base.F64_convert_i64_u(a0), aF)
	*D(p.Add(a, v(u(e))+8)) = bs
	*D(p.Add(a, u(e))) = br
	bl = Fn18935(m, ap, e)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto d
	}
	if bl != 0 {
		goto R
	}
	if g == b {
		goto V
	}
	aB = g + 16
W:
	bn = *I(p.Add(a, v(u(f))+4))
	am = 0
	a4 = am
	Y = bn
	aC = aB
	a5 = am
	a6 = am
	goto F
T:
	bq = *D(p.Add(a, v(u(l1))+8))
	s = base.F64_mul(base.F64_sqrt(base.F64_div(d(1), bq)), base.F64_convert_i64_u(al))
	a2 = base.I64_reinterpret_f64(s)
	aA = base.I32_wrap_i64(j(v(a2)>>52)) & 2047
	if 1074 < u(aA) {
		aI = s
		goto f
	}
	if 1021 < u(aA) {
		goto X
	}
	aJ = base.F64_mul(s, d(0))
Y:
	a3 = aZ - al + base.I64_trunc_sat_f64_u(aJ)
	goto U
f:
	aJ = aI
	goto Y
X:
	t = base.F64_abs(s)
	w = base.F64_sub(base.F64_add(base.F64_add(t, d(4.503599627370496e+15)), d(-4.503599627370496e+15)), t)
	if base.F64_gt(w, d(0.5)) == 0 {
		goto Z
	}
	x = base.F64_add(base.F64_add(t, w), d(-1))
g:
	if a2 < 0 {
		goto aa
	}
	aH = x
ab:
	aI = aH
	goto f
Z:
	aG = base.F64_add(t, w)
	if base.F64_le(w, d(-0.5)) == 0 {
		x = aG
		goto g
	}
	x = base.F64_add(aG, d(1))
	goto g
aa:
	aH = base.F64_neg(x)
	goto ab
V:
	aB = r
	goto W
G:
	aa = f
ac:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if aa != bo {
		aa = ab
		goto ac
	}
	ac = ab
	goto I
}
func Fn18966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a7, e, an, a8, a9, ao, b, ap, n, aq, B, ar, C, E, ba, F i
	var bb, bc, c, bd, o, as, G, at, H, K, be, L, N, q, O, bf i
	var P, au, Q, av, R, S, bg, T, aw, bh, f, r, ax, U, V, ay i
	var W, X, bi, g, az, bj, bk, aA, bl, bm, aB, bn, Y, aC, Z, aD i
	var aa, ab, bo, ac, h i
	var bp, aE, aF, bq, s, t, w, aG, x, aH, aI, aJ d
	var aK, br, ad, bs, aL, aM, aN, bt, aO, ae, aP, aQ, aR, bu, aS, af j
	var ag, y, k, ah, aT, aU, l, ai, z, A, aV, aW, aj, aX, aY, aZ j
	var ak, a0, al, bv, a1, a2, a3, bw, bx, am, a4, a5, a6 j
	_, _ = bd, bj
	a7 = m.G0
	e = a7 - 32
	m.G0 = e
	an = 1
	if l2 == 0 {
		h = an
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l2
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if a8 == 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+80)) = 0
h:
	bp = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(l0))+8)) = bp
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l0))+24)) = a9
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	b = l1 + 80
	if ao == b {
		goto i
	}
	ap = l0 + 72
	n = ao
	aK = 0
j:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if aq == 0 {
		goto k
	}
	B = aq
l:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if ar != 0 {
		B = ar
		goto l
	}
	F = B
m:
	br = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8)))
	ad = br + aK
	if F != b {
		n = F
		aK = ad
		goto j
	}
	if base.B2i32(ad == 0) == 0 {
		goto n
	}
i:
	bs = *J(p.Add(a, v(u(l1))+24))
	if bs == 0 {
		goto o
	}
	aE = d(1)
p:
	*D(p.Add(a, v(u(l0))+16)) = aE
	h = 0
a:
	m.G0 = e + 32
	return h
n:
	aL = *J(p.Add(a, v(u(l1))+24))
	aF = base.F64_convert_i64_u(aL + ad)
	*D(p.Add(a, v(u(l0))+16)) = base.F64_div(base.F64_convert_i64_u(aL), aF)
	bb = Fn18964(m, ap, l2)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto d
	}
	if bb != 0 {
		h = an
		goto a
	}
	aM = 0
	c = *I(p.Add(a, v(u(l1))+76))
	bd = base.B2i32(c == b)
	if c == b {
		ae = aM
		goto q
	}
	aN = aM
	o = c
r:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if as == 0 {
		goto s
	}
	G = as
t:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if at != 0 {
		G = at
		goto t
	}
	L = G
u:
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8)))
	aO = bt + aN
	if L != b {
		aN = aO
		o = L
		goto r
	}
	ae = aO
q:
	if l2 == 1 {
		z = ae
		goto b
	}
	aP = 1
	aQ = ae << (uint(aP) % 64)
	aR = base.I64_extend_i32_u(l2 + -1)
	bu = base.I64_div_u_s(aQ, aR)
	aS = bu + aP
	if v(aQ) < v(aR) {
		z = aS
		goto b
	}
	af = aS
	N = 0
	ag = 0
v:
	y = j(v(af+ag) >> 1)
	if c == b {
		goto e
	}
	k = 0
	q = c
	O = 1
w:
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8)))
	if base.B2i32(k == 0) == 0 {
		goto x
	}
	aU = 0
	P = O
y:
	if u(P) <= u(l2) {
		goto z
	}
	l = af
	ai = y
A:
	if v(l) <= v(ai+1) {
		z = l
		goto b
	}
	if u(N) < 9 {
		af = l
		N = N + 1
		ag = ai
		goto v
	}
	z = l
b:
	aw = 0
	if c == b {
		h = aw
		goto a
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	A = 0
	f = c
	aV = A
	aW = A
	r = c + 16
	ax = bh
	aj = A
	aX = A
B:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if U == 0 {
		goto C
	}
	V = U
D:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if ay != 0 {
		V = ay
		goto D
	}
	g = V
E:
	az = ax + -1
	aY = 1
	aZ = aj + aY
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	a0 = ak + aW
	al = aV + base.I64_extend_i32_u(base.B2i32(ak == aY))
	bj = base.B2i32(g == b)
	if g == b {
		goto c
	}
	bk = *I(p.Add(a, v(u(l0))+80))
	if u(az) <= u(l2+(bk^-1)) {
		goto c
	}
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	a1 = ak + aX
	if v(z) < v(bv+a1) {
		goto c
	}
	a4 = al
	Y = U
	aC = r
	a5 = aZ
	a6 = a1
F:
	if Y == 0 {
		goto G
	}
	Z = Y
H:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if aD != 0 {
		Z = aD
		goto H
	}
	ac = Z
I:
	if ac != b {
		f = ac
		aV = a4
		aW = a0
		r = aC
		ax = az
		aj = a5
		aX = a6
		goto B
	}
	h = aw
	goto a
k:
	C = n
J:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if C != ba {
		C = E
		goto J
	}
	F = E
	goto m
o:
	aE = d(0)
	goto p
d:
	return 0
s:
	H = o
K:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if H != be {
		H = K
		goto K
	}
	L = K
	goto u
e:
	l = y
	ai = ag
	goto A
x:
	bf = base.B2i32(v(y) < v(ah+k))
	if v(y) < v(ah+k) {
		goto L
	}
	aT = k
M:
	aU = aT
	P = O + bf
	goto y
L:
	aT = 0
	goto M
z:
	au = *I(p.Add(a, v(u(q))+4))
	if au == 0 {
		goto N
	}
	Q = au
O:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if av != 0 {
		Q = av
		goto O
	}
	T = Q
P:
	if T != b {
		k = aU + ah
		q = T
		O = P
		goto w
	}
	goto e
N:
	R = q
Q:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if R != bg {
		R = S
		goto Q
	}
	T = S
	goto P
R:
	h = 1
	goto a
C:
	W = f
S:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if W != bi {
		W = X
		goto S
	}
	g = X
	goto E
c:
	if base.B2i32(aj == 0) == 0 {
		goto T
	}
	a3 = 1
U:
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = base.F64_div(base.F64_convert_i64_u(a0), aF)
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	bx = *J(p.Add(a, v(u(f))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = a3
	*J(p.Add(a, v(u(e))+8)) = bx
	*J(p.Add(a, u(e))) = bw
	bl = Fn18965(m, ap, e)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto d
	}
	if bl != 0 {
		goto R
	}
	if g == b {
		goto V
	}
	aB = g + 16
W:
	bn = *I(p.Add(a, v(u(f))+4))
	am = 0
	a4 = am
	Y = bn
	aC = aB
	a5 = am
	a6 = am
	goto F
T:
	bq = *D(p.Add(a, v(u(l1))+8))
	s = base.F64_mul(base.F64_sqrt(base.F64_div(d(1), bq)), base.F64_convert_i64_u(al))
	a2 = base.I64_reinterpret_f64(s)
	aA = base.I32_wrap_i64(j(v(a2)>>52)) & 2047
	if 1074 < u(aA) {
		aI = s
		goto f
	}
	if 1021 < u(aA) {
		goto X
	}
	aJ = base.F64_mul(s, d(0))
Y:
	a3 = aZ - al + base.I64_trunc_sat_f64_u(aJ)
	goto U
f:
	aJ = aI
	goto Y
X:
	t = base.F64_abs(s)
	w = base.F64_sub(base.F64_add(base.F64_add(t, d(4.503599627370496e+15)), d(-4.503599627370496e+15)), t)
	if base.F64_gt(w, d(0.5)) == 0 {
		goto Z
	}
	x = base.F64_add(base.F64_add(t, w), d(-1))
g:
	if a2 < 0 {
		goto aa
	}
	aH = x
ab:
	aI = aH
	goto f
Z:
	aG = base.F64_add(t, w)
	if base.F64_le(w, d(-0.5)) == 0 {
		x = aG
		goto g
	}
	x = base.F64_add(aG, d(1))
	goto g
aa:
	aH = base.F64_neg(x)
	goto ab
V:
	aB = r
	goto W
G:
	aa = f
ac:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if aa != bo {
		aa = ab
		goto ac
	}
	ac = ab
	goto I
}
func Fn18980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a7, e, an, a8, a9, ao, b, ap, n, aq, B, ar, C, E, ba, F i
	var bb, bc, c, bd, o, as, G, at, H, K, be, L, N, q, O, bf i
	var P, au, Q, av, R, S, bg, T, aw, bh, f, r, ax, U, V, ay i
	var W, X, bi, g, az, bj, bk, aA, bl, bm, aB, bn, Y, aC, Z, aD i
	var aa, ab, bo, ac, h i
	var bp, aE, aF, bq, s, t, w, aG, x, aH, aI, aJ d
	var aK, br, ad, bs, aL, aM, aN, bt, aO, ae, aP, aQ, aR, bu, aS, af j
	var ag, y, k, ah, aT, aU, l, ai, z, A, aV, aW, aj, aX, aY, aZ j
	var ak, a0, al, bv, a1, a2, a3, bw, bx, am, a4, a5, a6 j
	_, _ = bd, bj
	a7 = m.G0
	e = a7 - 32
	m.G0 = e
	an = 1
	if l2 == 0 {
		h = an
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l2
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if a8 == 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+80)) = 0
h:
	bp = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(l0))+8)) = bp
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l0))+24)) = a9
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	b = l1 + 80
	if ao == b {
		goto i
	}
	ap = l0 + 72
	n = ao
	aK = 0
j:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if aq == 0 {
		goto k
	}
	B = aq
l:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if ar != 0 {
		B = ar
		goto l
	}
	F = B
m:
	br = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8)))
	ad = br + aK
	if F != b {
		n = F
		aK = ad
		goto j
	}
	if base.B2i32(ad == 0) == 0 {
		goto n
	}
i:
	bs = *J(p.Add(a, v(u(l1))+24))
	if bs == 0 {
		goto o
	}
	aE = d(1)
p:
	*D(p.Add(a, v(u(l0))+16)) = aE
	h = 0
a:
	m.G0 = e + 32
	return h
n:
	aL = *J(p.Add(a, v(u(l1))+24))
	aF = base.F64_convert_i64_u(aL + ad)
	*D(p.Add(a, v(u(l0))+16)) = base.F64_div(base.F64_convert_i64_u(aL), aF)
	bb = Fn18978(m, ap, l2)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto d
	}
	if bb != 0 {
		h = an
		goto a
	}
	aM = 0
	c = *I(p.Add(a, v(u(l1))+76))
	bd = base.B2i32(c == b)
	if c == b {
		ae = aM
		goto q
	}
	aN = aM
	o = c
r:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if as == 0 {
		goto s
	}
	G = as
t:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if at != 0 {
		G = at
		goto t
	}
	L = G
u:
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8)))
	aO = bt + aN
	if L != b {
		aN = aO
		o = L
		goto r
	}
	ae = aO
q:
	if l2 == 1 {
		z = ae
		goto b
	}
	aP = 1
	aQ = ae << (uint(aP) % 64)
	aR = base.I64_extend_i32_u(l2 + -1)
	bu = base.I64_div_u_s(aQ, aR)
	aS = bu + aP
	if v(aQ) < v(aR) {
		z = aS
		goto b
	}
	af = aS
	N = 0
	ag = 0
v:
	y = j(v(af+ag) >> 1)
	if c == b {
		goto e
	}
	k = 0
	q = c
	O = 1
w:
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8)))
	if base.B2i32(k == 0) == 0 {
		goto x
	}
	aU = 0
	P = O
y:
	if u(P) <= u(l2) {
		goto z
	}
	l = af
	ai = y
A:
	if v(l) <= v(ai+1) {
		z = l
		goto b
	}
	if u(N) < 9 {
		af = l
		N = N + 1
		ag = ai
		goto v
	}
	z = l
b:
	aw = 0
	if c == b {
		h = aw
		goto a
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	A = 0
	f = c
	aV = A
	aW = A
	r = c + 16
	ax = bh
	aj = A
	aX = A
B:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if U == 0 {
		goto C
	}
	V = U
D:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if ay != 0 {
		V = ay
		goto D
	}
	g = V
E:
	az = ax + -1
	aY = 1
	aZ = aj + aY
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	a0 = ak + aW
	al = aV + base.I64_extend_i32_u(base.B2i32(ak == aY))
	bj = base.B2i32(g == b)
	if g == b {
		goto c
	}
	bk = *I(p.Add(a, v(u(l0))+80))
	if u(az) <= u(l2+(bk^-1)) {
		goto c
	}
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	a1 = ak + aX
	if v(z) < v(bv+a1) {
		goto c
	}
	a4 = al
	Y = U
	aC = r
	a5 = aZ
	a6 = a1
F:
	if Y == 0 {
		goto G
	}
	Z = Y
H:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if aD != 0 {
		Z = aD
		goto H
	}
	ac = Z
I:
	if ac != b {
		f = ac
		aV = a4
		aW = a0
		r = aC
		ax = az
		aj = a5
		aX = a6
		goto B
	}
	h = aw
	goto a
k:
	C = n
J:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if C != ba {
		C = E
		goto J
	}
	F = E
	goto m
o:
	aE = d(0)
	goto p
d:
	return 0
s:
	H = o
K:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if H != be {
		H = K
		goto K
	}
	L = K
	goto u
e:
	l = y
	ai = ag
	goto A
x:
	bf = base.B2i32(v(y) < v(ah+k))
	if v(y) < v(ah+k) {
		goto L
	}
	aT = k
M:
	aU = aT
	P = O + bf
	goto y
L:
	aT = 0
	goto M
z:
	au = *I(p.Add(a, v(u(q))+4))
	if au == 0 {
		goto N
	}
	Q = au
O:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if av != 0 {
		Q = av
		goto O
	}
	T = Q
P:
	if T != b {
		k = aU + ah
		q = T
		O = P
		goto w
	}
	goto e
N:
	R = q
Q:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if R != bg {
		R = S
		goto Q
	}
	T = S
	goto P
R:
	h = 1
	goto a
C:
	W = f
S:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if W != bi {
		W = X
		goto S
	}
	g = X
	goto E
c:
	if base.B2i32(aj == 0) == 0 {
		goto T
	}
	a3 = 1
U:
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = base.F64_div(base.F64_convert_i64_u(a0), aF)
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	bx = *J(p.Add(a, v(u(f))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = a3
	*J(p.Add(a, v(u(e))+8)) = bx
	*J(p.Add(a, u(e))) = bw
	bl = Fn18979(m, ap, e)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto d
	}
	if bl != 0 {
		goto R
	}
	if g == b {
		goto V
	}
	aB = g + 16
W:
	bn = *I(p.Add(a, v(u(f))+4))
	am = 0
	a4 = am
	Y = bn
	aC = aB
	a5 = am
	a6 = am
	goto F
T:
	bq = *D(p.Add(a, v(u(l1))+8))
	s = base.F64_mul(base.F64_sqrt(base.F64_div(d(1), bq)), base.F64_convert_i64_u(al))
	a2 = base.I64_reinterpret_f64(s)
	aA = base.I32_wrap_i64(j(v(a2)>>52)) & 2047
	if 1074 < u(aA) {
		aI = s
		goto f
	}
	if 1021 < u(aA) {
		goto X
	}
	aJ = base.F64_mul(s, d(0))
Y:
	a3 = aZ - al + base.I64_trunc_sat_f64_u(aJ)
	goto U
f:
	aJ = aI
	goto Y
X:
	t = base.F64_abs(s)
	w = base.F64_sub(base.F64_add(base.F64_add(t, d(4.503599627370496e+15)), d(-4.503599627370496e+15)), t)
	if base.F64_gt(w, d(0.5)) == 0 {
		goto Z
	}
	x = base.F64_add(base.F64_add(t, w), d(-1))
g:
	if a2 < 0 {
		goto aa
	}
	aH = x
ab:
	aI = aH
	goto f
Z:
	aG = base.F64_add(t, w)
	if base.F64_le(w, d(-0.5)) == 0 {
		x = aG
		goto g
	}
	x = base.F64_add(aG, d(1))
	goto g
aa:
	aH = base.F64_neg(x)
	goto ab
V:
	aB = r
	goto W
G:
	aa = f
ac:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if aa != bo {
		aa = ab
		goto ac
	}
	ac = ab
	goto I
}
func Fn20751(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, l, n, al, am, an, ao, ap, aq, ar, T, as, at, y, au, F i
	var av, aw, ax, h, U, V, W, ay, az, G, X, H, aA, aB, aC, aD i
	var aE, aF, aG, z, aH, K, aI, aJ, aK, r, aL, aM, aN, Y, A, aO i
	var L, aP, aQ, aR, c, aS, d, C, Z, N, D, aT, O, aU, aV, aW i
	var f, aa, aX, aY, E, aZ, P, a0, a1, a2, s, a3, a4, w, a5, a6 i
	var e, a7, a8, a9, Q, ba, R, o, ab, ac, ad, ae, af, bb, bc, bd i
	var ag, be, bf, t, bg, x, bh, bi, bj, S, bk, ah, bl, bm, bn, bo i
	var g i
	var q, ai, aj, bp, bq j
	_ = bm
	ak = m.G0
	l = ak - 16
	m.G0 = l
	n = 1
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	am = Fn16390(m, al, 20000, l+11)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		g = n
		goto b
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	ap = Fn10068(m, ao, l1, l0+24)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		g = n
		goto b
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	T = l0 + 28
	as = Fn10068(m, ar, l1, T)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		g = n
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	F = *I(p.Add(a, v(u(y))+4))
	if u(au-F) < 16 {
		goto d
	}
	*I(p.Add(a, v(u(y))+4)) = F + 16
	h = F
e:
	if h == 0 {
		g = n
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 14814388
	U = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = U
	*I(p.Add(a, v(u(h))+4)) = h
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	if W == U {
		goto c
	}
	ay = *I(p.Add(a, v(u(V))+4))
	az = m.G1
	G = ay
	X = W << 2
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aA = Fn10178(m, H, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto g
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 20, 4)))
	aE = m.T0[aD].(func(*base.Module, i) i)(m, H)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(az+380)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	K = *I(p.Add(a, v(u(z))+4))
	if u(aH-K) < 8 {
		goto h
	}
	*I(p.Add(a, v(u(z))+4)) = K + 8
	r = K
i:
	if r != 0 {
		goto j
	}
	aL = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4))) = 0
g:
	g = 1
b:
	m.G0 = l + 16
	return g
a:
	return 0
d:
	av = Fn52150(m, y, 16)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		h = av
		goto e
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = *I(p.Add(a, v(u(l1))+8))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	L = *I(p.Add(a, v(u(A))+4))
	if u(aO-L) < 336 {
		goto k
	}
	*I(p.Add(a, v(u(A))+4)) = L + 336
	c = L
l:
	if c != 0 {
		aS = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
		q = 0
		d = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = d
		*B(p.Add(a, v(u(c))+40)) = b(d)
		*I(p.Add(a, v(u(c))+36)) = d
		*I(p.Add(a, v(u(c))+12)) = d
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(d)
		*B(p.Add(a, v(u(c))+104)) = b(d)
		*B(p.Add(a, v(u(c))+100)) = b(d)
		*I(p.Add(a, v(u(c))+96)) = d
		*I(p.Add(a, v(u(c))+68)) = d
		*B(p.Add(a, v(u(c))+64)) = b(d)
		*I(p.Add(a, v(u(c))+48)) = 14814388
		*J(p.Add(a, v(u(c))+80)) = q
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 228, 4))) = aS
		*I(p.Add(a, v(u(c))+224)) = h
		C = 1
		*B(p.Add(a, v(u(c))+216)) = b(C)
		*B(p.Add(a, v(u(c))+196)) = b(C)
		*I(p.Add(a, v(u(c))+192)) = d
		*I(p.Add(a, v(u(c))+184)) = d
		*B(p.Add(a, v(u(c))+176)) = b(C)
		*B(p.Add(a, v(u(c))+156)) = b(C)
		*I(p.Add(a, v(u(c))+152)) = d
		*I(p.Add(a, v(u(c))+144)) = d
		*J(p.Add(a, v(u(c))+136)) = 844437815033859
		*B(p.Add(a, v(u(c))+132)) = b(d)
		*I(p.Add(a, v(u(c))+128)) = d
		*I(p.Add(a, v(u(c))+52)) = c + 48
		*J(p.Add(a, base.MemoryEA(m, v(u(c+85)), 0, 8))) = q
		ai = *J(p.Add(a, base.MemoryEA(m, 0, 10214672, 8)))
		*J(p.Add(a, v(u(c))+120)) = ai
		*J(p.Add(a, v(u(c))+112)) = ai
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 8))) = q
		*J(p.Add(a, base.MemoryEA(m, v(u(c+244)), 0, 8))) = q
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 272, 4))) = d
		Z = 18399584
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 276, 4))) = Z
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 4))) = Z
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 284, 8))) = 1099511628032
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 8))) = q
		*B(p.Add(a, base.MemoryEA(m, v(u(c+300)), 0, 1))) = b(d)
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 4))) = 4192
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 8))) = q
		*J(p.Add(a, base.MemoryEA(m, v(u(c+324)), 0, 8))) = q
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 4))) = -1
		N = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
		*I(p.Add(a, v(u(c))+232)) = N
		*I(p.Add(a, v(u(c))+308)) = N
		*I(p.Add(a, v(u(c))+312)) = N
	}
	D = *I(p.Add(a, v(u(l1))+8))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	O = *I(p.Add(a, v(u(D))+4))
	if u(aT-O) < 16 {
		goto m
	}
	*I(p.Add(a, v(u(D))+4)) = O + 16
	f = O
n:
	if f == 0 {
		g = n
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 14814388
	aa = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = aa
	*I(p.Add(a, v(u(f))+4)) = f
	if c == aa {
		g = n
		goto b
	}
	aX = m.G1
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX+380)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	P = *I(p.Add(a, v(u(E))+4))
	if u(aZ-P) < 8 {
		goto o
	}
	*I(p.Add(a, v(u(E))+4)) = P + 8
	s = P
p:
	if s == 0 {
		g = n
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = c
	a3 = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(s))) = a3
	a4 = *I(p.Add(a, v(u(f))+4))
	if a4 != f {
		goto q
	}
	*I(p.Add(a, v(u(f))+4)) = s
q:
	*I(p.Add(a, u(f))) = s
	w = 1
	a5 = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(f))+8)) = a5 + w
	a6 = *I(p.Add(a, v(u(l1))+8))
	e = Fn9898(m, 9152, a6, 9685386)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if e == 0 {
		g = w
		goto b
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	a9 = *I(p.Add(a, v(u(l0))+24))
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))) = b(Q)
	*I(p.Add(a, v(u(e))+4)) = Q
	*I(p.Add(a, u(e))) = 10830956
	ba = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	R = Q
r:
	o = e + R
	aj = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o+20)), 0, 8))) = aj
	*I(p.Add(a, base.MemoryEA(m, v(u(o+16)), 0, 4))) = ba
	*J(p.Add(a, base.MemoryEA(m, v(u(o+28)), 0, 8))) = aj
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o+580)), 0, 1))) = b(ab)
	ac = 568
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o+ac)), 0, 1))) = b(ad)
	*B(p.Add(a, base.MemoryEA(m, v(u(o+548)), 0, 1))) = b(ad)
	*I(p.Add(a, base.MemoryEA(m, v(u(o+544)), 0, 4))) = ab
	ae = R + ac
	if ae != 9088 {
		R = ae
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 9116, 4))) = f
	*I(p.Add(a, v(u(e))+v(k[11]))) = 14814388
	*I(p.Add(a, v(u(e))+v(k[12]))) = 0
	*I(p.Add(a, v(u(e))+v(k[13]))) = e + 9104
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 9144, 4))) = a9
	af = 0
	*B(p.Add(a, v(u(e))+v(k[14]))) = b(af)
	*I(p.Add(a, v(u(e))+v(k[15]))) = a8
	*I(p.Add(a, v(u(e))+v(k[16]))) = af
	*J(p.Add(a, v(u(e))+v(k[17]))) = 0
	bb = m.G1
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb+384)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 12, 4)))
	*I(p.Add(a, v(u(e))+v(k[18]))) = bd
	ag = Fn28306(m, 414312, 10)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if ag == 0 {
		g = w
		goto b
	}
	bf = *I(p.Add(a, v(u(l1))+8))
	t = Fn9898(m, 24, bf, 9685386)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if t == 0 {
		g = w
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 8))) = 10
	*I(p.Add(a, v(u(t))+8)) = ag
	x = 0
	bp = *J(p.Add(a, k[19]))
	*J(p.Add(a, u(t))) = bp
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4))) = e
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bi = *I(p.Add(a, v(u(l1))+4))
	bj = *I(p.Add(a, v(u(l0))+36))
	S = Fn26118(m, bh, bi, t, bj, x, 2, 3, x, x, x, x)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = S
	if S == 0 {
		g = w
		goto b
	}
	ah = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = S
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 336, 4)))
	bm = Fn26137(m, bl, l+12)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *I(p.Add(a, v(u(l))+12))
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 336, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(bo)), 524, 8))) = base.I64_rotl(bq, j(32))
	g = 0
	goto b
h:
	aI = Fn52150(m, z, 8)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		r = aI
		goto i
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = aE
	aM = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, v(u(h))+4)) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4))) = r
	aN = *I(p.Add(a, v(u(h))+8))
	*I(p.Add(a, v(u(h))+8)) = aN + 1
	Y = X + -4
	if Y != 0 {
		G = G + 4
		X = Y
		goto f
	}
	goto c
k:
	aP = Fn52150(m, A, 336)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		c = aP
		goto l
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aU = Fn52150(m, D, 16)
	a = m.M
	aV = m.ExcPending
	if aV == 0 {
		f = aU
		goto n
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a0 = Fn52150(m, E, 8)
	a = m.M
	a1 = m.ExcPending
	if a1 == 0 {
		s = a0
		goto p
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn20881(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, g, L, V, ag, ah, D, ai, N, aj, ak, al, y, O, E, am i
	var P, an, ao, ap, e, k, c, r, s, aq, F, ar, Q, as, at, au i
	var q, W, av, aw, X, ax, Y, G, ay, R, az, aA, aB, z, S, K i
	var aC, T, aD, aE, aF, f, l, d, t, w, aG, A, aH, aI, Z, aJ i
	var aK, aL, aa, ab, aM, aN, C, aO, aP, aQ, U, ac, aR, aS, ad, aT i
	var aU, ae, aV, x i
	var aW, n, aX, o, aY, aZ j
	af = m.G0
	g = af - 256
	m.G0 = g
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	switch V {
	case 0, 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
	}
	K = *I(p.Add(a, v(u(l1))+12))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	T = *I(p.Add(a, v(u(K))+4))
	if u(aC-T) < 352 {
		goto i
	}
	*I(p.Add(a, v(u(K))+4)) = T + 352
	f = T
j:
	if f == 0 {
		goto c
	}
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))) = b(l)
	*B(p.Add(a, v(u(f))+8)) = b(l)
	*I(p.Add(a, v(u(f))+4)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4))) = l
	*I(p.Add(a, u(f))) = 10231140
	d = f + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = l
	*I(p.Add(a, v(u(d))+28)) = l
	o = 0
	*J(p.Add(a, v(u(d))+20)) = o
	t = 1
	*B(p.Add(a, v(u(d))+12)) = b(t)
	*B(p.Add(a, v(u(d))+4)) = b(t)
	*I(p.Add(a, u(d))) = 10222776
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4))) = l
	*I(p.Add(a, v(u(d))+52)) = l
	*J(p.Add(a, v(u(d))+44)) = o
	w = 14814388
	*I(p.Add(a, v(u(d))+32)) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4))) = l
	*I(p.Add(a, v(u(d))+56)) = w
	*J(p.Add(a, v(u(d))+68)) = o
	*I(p.Add(a, v(u(d))+36)) = f + 64
	*I(p.Add(a, v(u(d))+60)) = f + 88
	*J(p.Add(a, base.MemoryEA(m, v(u(f+108)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(f+116)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 4))) = l
	*B(p.Add(a, v(u(d))+104)) = b(t)
	*I(p.Add(a, v(u(d))+96)) = f + 124
	*I(p.Add(a, v(u(d))+92)) = w
	*I(p.Add(a, v(u(d))+112)) = w
	*I(p.Add(a, v(u(d))+116)) = f + 144
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 124, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(f+164)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(f+172)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 240, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 252, 4))) = l
	*J(p.Add(a, v(u(d))+232)) = o
	*B(p.Add(a, v(u(d))+216)) = b(t)
	*B(p.Add(a, v(u(d))+200)) = b(t)
	*B(p.Add(a, v(u(d))+184)) = b(t)
	*B(p.Add(a, v(u(d))+168)) = b(t)
	*B(p.Add(a, v(u(d))+152)) = b(t)
	*I(p.Add(a, v(u(d))+244)) = w
	*I(p.Add(a, v(u(d))+248)) = f + 276
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 264, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 280, 4))) = l
	*I(p.Add(a, v(u(d))+268)) = l
	aG = 256
	*I(p.Add(a, v(u(d))+260)) = f + 288
	*I(p.Add(a, v(u(d))+256)) = w
	*I(p.Add(a, v(u(d))+272)) = w
	*I(p.Add(a, v(u(d))+276)) = f + 304
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 292, 4))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 298, 1))) = b(l)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 304, 1))) = b(l)
	*I(p.Add(a, v(u(d))+284)) = w
	*I(p.Add(a, v(u(d))+288)) = f + 316
	*I(p.Add(a, v(u(d))+300)) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 308, 8))) = o
	*H(p.Add(a, v(u(d))+296)) = h(aG)
	A = f
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 1168, 4))) = A
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	*B(p.Add(a, v(u(L))+96)) = b(aH)
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 8))) = aY
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4))) = 193
	*I(p.Add(a, v(u(g))+24)) = g + 32
	aI = *I(p.Add(a, v(u(l0))+48))
	if aI != 0 {
		goto k
	}
	aa = 0
l:
	ab = *I(p.Add(a, v(u(l0))+28))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 8, 4)))
	C = m.T0[aN].(func(*base.Module, i, i) i)(m, ab, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aa&1 == 0 {
		goto m
	}
	aZ = *J(p.Add(a, v(u(g))+24))
	*J(p.Add(a, v(u(g))+12)) = aZ
	aP = Fn25120(m, l1, g+12, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	U = 0
	if C == U {
		x = U
		goto b
	}
	if aP != 0 {
		x = U
		goto b
	}
n:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	ad = m.T0[aS].(func(*base.Module, i) i)(m, C)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if ad != 135 {
		goto o
	}
	x = C
b:
	m.G0 = g + 256
	return x
c:
	ac = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 1168, 4))) = ac
	x = ac
	goto b
g:
	G = *I(p.Add(a, v(u(l1))+12))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	R = *I(p.Add(a, v(u(G))+4))
	if u(ay-R) < 32 {
		goto p
	}
	*I(p.Add(a, v(u(G))+4)) = R + 32
	z = R
q:
	if z == 0 {
		goto c
	}
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 1))) = b(S)
	*B(p.Add(a, v(u(z))+8)) = b(S)
	*I(p.Add(a, v(u(z))+4)) = S
	*I(p.Add(a, u(z))) = 10229304
	A = z
	goto d
h:
	F = *I(p.Add(a, v(u(l1))+12))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	Q = *I(p.Add(a, v(u(F))+4))
	if u(ar-Q) < 40 {
		goto r
	}
	*I(p.Add(a, v(u(F))+4)) = Q + 40
	q = Q
s:
	if q == 0 {
		goto c
	}
	W = 1
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1395, 1))))
	if av&W != 0 {
		X = W
		goto t
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 2000, 4)))
	X = base.B2i32(aw == 2)
t:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 4)))
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	Y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = aX
	*I(p.Add(a, base.MemoryEA(m, v(u(q+16)), 0, 4))) = ax
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4))) = X
	*I(p.Add(a, v(u(q))+28)) = Y
	*I(p.Add(a, u(q))) = 10242952
	A = q
	goto d
f:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 25, 1))))
	if ag != 0 {
		goto e
	}
	ah = i(*B(p.Add(a, v(u(l0))+24)))
	if ah != 0 {
		goto u
	}
	if V != 0 {
		goto e
	}
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1392, 8)))
	if aW&16777216 == 0 {
		goto e
	}
u:
	D = *I(p.Add(a, v(u(l1))+12))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	N = *I(p.Add(a, v(u(D))+4))
	if u(ai-N) < 32 {
		goto v
	}
	*I(p.Add(a, v(u(D))+4)) = N + 32
	y = N
w:
	if y == 0 {
		goto c
	}
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 1))) = b(O)
	*B(p.Add(a, v(u(y))+8)) = b(O)
	*I(p.Add(a, v(u(y))+4)) = O
	*I(p.Add(a, u(y))) = 10229304
	A = y
	goto d
e:
	E = *I(p.Add(a, v(u(l1))+12))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	P = *I(p.Add(a, v(u(E))+4))
	if u(am-P) < 352 {
		goto x
	}
	*I(p.Add(a, v(u(E))+4)) = P + 352
	e = P
y:
	if e == 0 {
		goto c
	}
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))) = b(k)
	*B(p.Add(a, v(u(e))+8)) = b(k)
	*I(p.Add(a, v(u(e))+4)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = k
	*I(p.Add(a, u(e))) = 10231140
	c = e + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = k
	*I(p.Add(a, v(u(c))+28)) = k
	n = 0
	*J(p.Add(a, v(u(c))+20)) = n
	r = 1
	*B(p.Add(a, v(u(c))+12)) = b(r)
	*B(p.Add(a, v(u(c))+4)) = b(r)
	*I(p.Add(a, u(c))) = 10222776
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = k
	*I(p.Add(a, v(u(c))+52)) = k
	*J(p.Add(a, v(u(c))+44)) = n
	s = 14814388
	*I(p.Add(a, v(u(c))+32)) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = k
	*I(p.Add(a, v(u(c))+56)) = s
	*J(p.Add(a, v(u(c))+68)) = n
	*I(p.Add(a, v(u(c))+36)) = e + 64
	*I(p.Add(a, v(u(c))+60)) = e + 88
	*J(p.Add(a, base.MemoryEA(m, v(u(e+108)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(e+116)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = k
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*I(p.Add(a, v(u(c))+96)) = e + 124
	*I(p.Add(a, v(u(c))+92)) = s
	*I(p.Add(a, v(u(c))+112)) = s
	*I(p.Add(a, v(u(c))+116)) = e + 144
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(e+164)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(e+172)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4))) = k
	*J(p.Add(a, v(u(c))+232)) = n
	*B(p.Add(a, v(u(c))+216)) = b(r)
	*B(p.Add(a, v(u(c))+200)) = b(r)
	*B(p.Add(a, v(u(c))+184)) = b(r)
	*B(p.Add(a, v(u(c))+168)) = b(r)
	*B(p.Add(a, v(u(c))+152)) = b(r)
	*I(p.Add(a, v(u(c))+244)) = s
	*I(p.Add(a, v(u(c))+248)) = e + 276
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 4))) = k
	*I(p.Add(a, v(u(c))+268)) = k
	aq = 256
	*I(p.Add(a, v(u(c))+260)) = e + 288
	*I(p.Add(a, v(u(c))+256)) = s
	*I(p.Add(a, v(u(c))+272)) = s
	*I(p.Add(a, v(u(c))+276)) = e + 304
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = k
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 298, 1))) = b(k)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 1))) = b(k)
	*I(p.Add(a, v(u(c))+284)) = s
	*I(p.Add(a, v(u(c))+288)) = e + 316
	*I(p.Add(a, v(u(c))+300)) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 308, 8))) = n
	*H(p.Add(a, v(u(c))+296)) = h(aq)
	A = e
	goto d
v:
	aj = Fn52150(m, D, 32)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		y = aj
		goto w
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
x:
	an = Fn52150(m, E, 352)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		e = an
		goto y
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	as = Fn52150(m, F, 40)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		q = as
		goto s
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	az = Fn52150(m, G, 32)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		z = az
		goto q
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aD = Fn52150(m, K, 352)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		f = aD
		goto j
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Z = 0
	aJ = Fn25121(m, l1, l0+44, g+24, Z, g+23)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		x = Z
		goto b
	}
	aL = i(*B(p.Add(a, v(u(g))+23)))
	aa = aL
	goto l
m:
	if C != 0 {
		goto n
	}
	x = 0
	goto b
o:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(ad<<2)), 17905328, 4)))
	if aU&4096 != 0 {
		x = C
		goto b
	}
	*I(p.Add(a, v(u(g))+4)) = 22073
	*I(p.Add(a, u(g))) = 860631
	ae = 0
	Fn52178(m, 1221, ae, g)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	x = ae
	goto b
}
func Fn21358(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, N, c, h, O, P, Q, R, k, T, U, V, W, f, x, y i
	var X, Y, Z, aa, l, z, A, C, n, ab, D, E, ac, ad, ae, af i
	var F, G, ag, ah, ai, aj, d, ak, al, H, o, am, an, ao, ap, aq i
	var e, ar, g, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, J, K, aH, aI, aJ, aK, L, q, aL, aM, aN, r, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, s, a3, t i
	var a4, a5, a6, a7 j
	_, _, _, _, _, _ = V, ae, ag, ai, av, aV
	w = 0
	N = m.G0
	c = N - 336
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 116, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 15 {
		t = w
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	T = m.G1
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+384)), 0, 4)))
	V = Fn27403(m, k, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 4)))
	if x != 0 {
		l = x
		goto g
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 112, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 668, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	l = Z
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if A == C {
		goto h
	}
	n = A
i:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if ab == l {
		t = w
		goto c
	}
	D = n + 24
	if D != C {
		n = D
		goto i
	}
h:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 488, 1))))
	if E&1 == 0 {
		goto j
	}
	ac = *I(p.Add(a, v(u(f))+372))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = ad
	*I(p.Add(a, v(u(c))+32)) = ac
	ae = Fn9423(m, c+80, 256, 1415587, c+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	d = Fn52206(m, 24, 16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto k
	}
	if d != 0 {
		goto l
	}
	H = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = H
	s = H
e:
	Fn16182(m, c+76, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	t = base.B2i32(d == 0) | s
c:
	m.G0 = c + 336
	return t
a:
	return 0
j:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	G = *I(p.Add(a, v(u(f))+372))
	if E == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = F
	*I(p.Add(a, v(u(c))+16)) = G
	ag = Fn9423(m, c+80, 256, 1434617, c+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto d
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = F
	*I(p.Add(a, u(c))) = G
	ai = Fn9423(m, c+80, 256, 1436296, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto d
k:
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
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10836904
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = o
	*I(p.Add(a, v(u(d))+12)) = o
	am = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(d))+16)) = am
	*I(p.Add(a, v(u(d))+8)) = d + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = d
	an = 1
	*B(p.Add(a, v(u(c))+52)) = b(an)
	ao = Fn21405(m, c+76, 21466, c+52)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *I(p.Add(a, v(u(c))+76))
	e = Fn9646(m, c+52, 278775)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	g = Fn52206(m, 20, 16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto n
	}
	if g == 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = 0
	au = *I(p.Add(a, v(u(h))+4))
	av = Fn9646(m, g+8, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto p
	}
o:
	ay = Fn28845(m, aq, e, g)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto f
	}
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aE {
		goto q
	}
	aF = *I(p.Add(a, u(e)))
	aG = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
q:
	J = ao | ay
	K = i(*B(p.Add(a, v(u(f))+488)))
	if K&1 == 0 {
		L = K
		q = J
		goto r
	}
	aH = 1
	*B(p.Add(a, v(u(c))+52)) = b(aH)
	aI = Fn21405(m, c+76, 83422, c+52)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	aK = i(*B(p.Add(a, v(u(f))+488)))
	L = aK
	q = J | aI
r:
	if L&255 != 0 {
		r = q
		goto s
	}
	aL = 1
	*B(p.Add(a, v(u(c))+52)) = b(aL)
	aM = Fn21405(m, c+76, 420186, c+52)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	r = q | aM
s:
	aO = *I(p.Add(a, u(h)))
	*I(p.Add(a, v(u(c))+52)) = l
	aP = Fn9646(m, c+56, c+80)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	aR = *I(p.Add(a, v(u(c))+76))
	*I(p.Add(a, v(u(c))+76)) = 0
	*I(p.Add(a, v(u(c))+72)) = aR
	aS = *I(p.Add(a, v(u(f))+300))
	*I(p.Add(a, v(u(c))+68)) = aS
	Fn21380(m, aO, c+52)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto t
	}
	Fn16182(m, c+72, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = i(*S(p.Add(a, v(u(c))+67)))
	if -1 < a0 {
		s = r
		goto e
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	a2 = *I(p.Add(a, v(u(c))+64))
	Fn9018(m, a1, a2&2147483647)
	a = m.M
	s = r
	goto e
b:
	aX = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn16182(m, c+76, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto a
n:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aA = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aB {
		goto u
	}
	aC = *I(p.Add(a, u(e)))
	aD = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto b
p:
	ax = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, g)
	a = m.M
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto f
t:
	aU = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aV = Fn21381(m, c+52)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto b
}
func Fn22642(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, f, r, ak, y, al, z, am, N, e, an, ao, ap, aq, ar, O i
	var as, P, Q, R, A, C, D, s, at, j, d, au, c, t, S, av i
	var T, U, g, E, w, aw, V, W, X, Y, ax, Z, l, F, n, ay i
	var aa, ab, az, ac, ad, h, G, H, x, aA, ae, af, ag, o, K, q i
	var aB, ah, ai, L, aC i
	aj = m.G0
	f = aj - 16
	m.G0 = f
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ak = *I(p.Add(a, u(l0)))
	if ak != 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	if y == 0 {
		goto c
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	*I(p.Add(a, v(u(y))+8)) = al + -1
c:
	z = 0
	*I(p.Add(a, v(u(r))+40)) = z
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4))) = z
	*I(p.Add(a, v(u(l1))+36)) = z
	*J(p.Add(a, v(u(l1))+28)) = 0
	*I(p.Add(a, u(l0))) = 2
	am = i(*B(p.Add(a, v(u(r))+2)))
	*B(p.Add(a, v(u(l1))+2)) = b(am)
	N = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	*I(p.Add(a, v(u(l1))+24)) = N
	*I(p.Add(a, v(u(l1))+20)) = N
d:
	m.G0 = f + 16
	return
b:
	e = r
e:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	aq = i(*B(p.Add(a, u(l1))))
	ar = i(*B(p.Add(a, u(e))))
	O = Fn22637(m, an, ao, ap, aq, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto f
	}
	if O < 1 {
		goto g
	}
	P = 24
h:
	Q = e + P
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	if R != A {
		e = R
		goto e
	}
	*I(p.Add(a, u(Q))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = e
	if 0 < O {
		goto i
	}
	*I(p.Add(a, v(u(l1))+28)) = e
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	*I(p.Add(a, v(u(l1))+32)) = C
	if C == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 28, 4))) = l1
j:
	*I(p.Add(a, v(u(e))+32)) = l1
k:
	*I(p.Add(a, v(u(l1))+20)) = A
	*I(p.Add(a, v(u(l1))+24)) = A
	s = *I(p.Add(a, v(u(l0))+4))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 2, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = s
	if l1 == s {
		goto a
	}
	j = l1
l:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 36, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if au != 1 {
		goto a
	}
	c = *I(p.Add(a, v(u(d))+36))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if d != t {
		goto m
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 44, 4)))
	if av != 1 {
		goto n
	}
	T = 0
	*I(p.Add(a, v(u(d))+44)) = T
	*I(p.Add(a, v(u(S))+44)) = T
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 1
	if c != s {
		j = c
		goto l
	}
a:
	L = *I(p.Add(a, v(u(f))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 44, 4))) = 0
	*B(p.Add(a, v(u(L))+2)) = b(at)
	*I(p.Add(a, v(u(l0))+4)) = L
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aC + 1
	goto d
f:
	return
g:
	P = 20
	goto h
i:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	*I(p.Add(a, v(u(l1))+28)) = D
	if D == 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 32, 4))) = l1
p:
	*I(p.Add(a, v(u(e))+28)) = l1
	*I(p.Add(a, v(u(l1))+32)) = e
	goto k
q:
	ad = *I(p.Add(a, k[20]))
	h = *I(p.Add(a, v(u(d))+20))
	if j == h {
		goto r
	}
	ag = d
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 44, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 1
	o = *I(p.Add(a, v(u(c))+24))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	*I(p.Add(a, v(u(c))+24)) = K
	if K == ad {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 36, 4))) = c
t:
	q = *I(p.Add(a, v(u(c))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4))) = q
	if q != 0 {
		goto u
	}
	ai = f + 12
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = o
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(o))+20)) = c
	goto a
m:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	if az != 1 {
		goto q
	}
	ac = 0
	*I(p.Add(a, v(u(d))+44)) = ac
	*I(p.Add(a, v(u(t))+44)) = ac
	goto o
n:
	U = *I(p.Add(a, k[20]))
	g = *I(p.Add(a, v(u(d))+24))
	if j == g {
		goto w
	}
	Z = d
	l = t
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 44, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	*I(p.Add(a, v(u(c))+20)) = F
	if F == U {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 36, 4))) = c
y:
	n = *I(p.Add(a, v(u(c))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 4))) = n
	if n != 0 {
		goto z
	}
	ab = f + 12
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = l
	*I(p.Add(a, v(u(c))+36)) = l
	*I(p.Add(a, v(u(l))+24)) = c
	goto a
w:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	*I(p.Add(a, v(u(d))+24)) = E
	if E != U {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4))) = c
	V = c
	W = d
C:
	if W == d {
		goto D
	}
	X = 24
E:
	Y = V + X
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = g
	*I(p.Add(a, v(u(g))+20)) = d
	*I(p.Add(a, v(u(d))+36)) = g
	ax = *I(p.Add(a, v(u(c))+20))
	Z = j
	l = ax
	goto x
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 36, 4))) = d
	w = *I(p.Add(a, v(u(d))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4))) = w
	if w == 0 {
		Y = f + 12
		goto F
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	V = w
	W = aw
	goto C
D:
	X = 20
	goto E
z:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	if ay == c {
		goto G
	}
	aa = n + 24
H:
	ab = aa
	goto A
G:
	aa = n + 20
	goto H
r:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	*I(p.Add(a, v(u(d))+20)) = G
	if G != ad {
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 36, 4))) = c
	x = c
J:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	if aA == d {
		goto K
	}
	ae = x + 24
L:
	af = ae
M:
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = h
	*I(p.Add(a, v(u(d))+36)) = h
	*I(p.Add(a, v(u(h))+24)) = d
	ag = j
	goto s
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 36, 4))) = d
	H = *I(p.Add(a, v(u(d))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 36, 4))) = H
	if H != 0 {
		x = H
		goto J
	}
	af = f + 12
	goto M
K:
	ae = x + 20
	goto L
u:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	if aB == c {
		goto N
	}
	ah = q + 24
O:
	ai = ah
	goto v
N:
	ah = q + 20
	goto O
}
func Fn22859(m *base.Module) {
	a := m.M
	var aA, c, e, aB, x, f, aC, aD, y, ab, aE, z, ac, A, ad, aF i
	var C, ae, r, af, D, ag, E, aG, F, G, aH, K, L, aI, aJ, aK i
	var aL, aM, aN, s, ah, aO, aP, ai, aQ, aR, aS, aT, aU, aj, o, ak i
	var aV, l, aW, d, N, aX, aY, aZ, a0, a1, a2, al, a3, a4, a5, a6 i
	var O, a7, am, a8, a9, an, ba, g, bb, bc, P, ao, bd, Q, ap, R i
	var aq, be, S, ar, t, as, T, at, U, bf, V, W, bg, X, Y, n i
	var au, bh, av, bi, w, Z, aa, aw, ax, bj, bk, bl, bm, q, ay, bn i
	var az, bo, bp, bq, br, bs, bt, bu, bv, bw, bx i
	var by, bz, bA, bB j
	_, _, _, _, _, _, _, _, _ = aI, aL, aS, aU, bk, bp, bs, bu, bw
	aA = m.G0
	c = aA - 672
	m.G0 = c
	e = Fn9252(m, 785594)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	x = Fn9478(m, e)
	a = m.M
	if u(x) < 108 {
		goto m
	}
	f = Fn9626(m, c+48)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	y = 0
	ab = Fn64572(m, aD, 65536, y, y)
	a = m.M
	if ab == y {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = 0
n:
	aE = *I(p.Add(a, u(f)))
	z = 0
	ac = Fn64572(m, aE, 2, z, z)
	a = m.M
	if ac == z {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = 11806
o:
	A = 503252
p:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if ad == 47 {
		goto d
	}
	if ad == 92 {
		goto d
	}
	A = A + -1
	goto p
b:
	m.G0 = c + 672
	return
a:
	return
q:
	bw = Fn9629(m, f)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
m:
	aN = m.G0
	s = aN - 32
	m.G0 = s
	ah = Fn9172(m, 3, 2, 17, s+28)
	a = m.M
	if ah == 0 {
		goto r
	}
	aO = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aO+28)), 0, 4))) = ah
	ai = -1
s:
	m.G0 = s + 32
	*I(p.Add(a, base.MemoryEA(m, 0, 14776256, 4))) = ai
	base.MemoryFill(m, c+560, i(0), i(112))
	aQ = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 560, 2))) = h(aQ)
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if aR == 64 {
		goto t
	}
	aS = Fn9465(m, c+560|2, e)
	a = m.M
	aj = 3
u:
	o = aj + x
	ak = m.G4
v:
	aV = *I(p.Add(a, k[21]))
	l = c + 560
	aW = m.G0
	d = aW - 112
	m.G0 = d
	base.MemoryFill(m, d+2, i(0), i(110))
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	if u(o) < 16 {
		goto e
	}
	if N&65535 != 1 {
		goto e
	}
	aX = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(aX)
	aY = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 2))))
	aZ = Fn9318(m, aY)
	a = m.M
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))) = h(aZ)
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 4))) = a0
f:
	am = Fn9182(m, aV, d+2)
	a = m.M
	if am != 0 {
		goto w
	}
	an = 0
x:
	m.G0 = d + 112
	if an != -1 {
		goto b
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if ba == 27 {
		goto v
	}
	g = Fn9626(m, c+32)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	P = 0
	ao = Fn64572(m, bc, 65536, P, P)
	a = m.M
	if ao == P {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = 2
y:
	bd = *I(p.Add(a, u(g)))
	Q = 0
	ap = Fn64572(m, bd, 2, Q, Q)
	a = m.M
	if ap == Q {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = 11807
z:
	R = 503252
A:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if aq == 47 {
		goto g
	}
	if aq == 92 {
		goto g
	}
	R = R + -1
	goto A
d:
	aF = *I(p.Add(a, u(f)))
	C = 0
	ae = Fn64572(m, aF, 128, C, C)
	a = m.M
	if ae == C {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = 79
B:
	r = 29
C:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[22]))), 0, 1))))
	if af == 47 {
		goto h
	}
	if af == 92 {
		goto h
	}
	D = -1
	ag = r + D
	if ag != D {
		r = ag
		goto C
	}
	E = D
D:
	aG = *I(p.Add(a, u(f)))
	F = 0
	G = Fn64572(m, aG, 64, F, F)
	a = m.M
	if G == F {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = 28 - E
	*I(p.Add(a, u(G))) = E + 503224
E:
	aH = *I(p.Add(a, u(f)))
	K = 0
	L = Fn64572(m, aH, 256, K, K)
	a = m.M
	if L == K {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = 14
	*I(p.Add(a, u(L))) = 97288
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 107
	*I(p.Add(a, v(u(c))+4)) = x
	*I(p.Add(a, u(c))) = e
	aI = Fn9627(m, f, 11806, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto G
	}
	goto q
h:
	E = r
	goto D
G:
	aK = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aL = Fn9629(m, f)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto a
r:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	ai = aP
	goto s
t:
	aT = Fn9478(m, e)
	a = m.M
	aU = Fn9466(m, c+560|3, e+1, aT+-1)
	a = m.M
	aj = 2
	goto u
i:
	an = -1
	goto x
c:
	a9 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(a9+28)), 0, 4))) = 65535
	goto i
e:
	if u(o) < 32 {
		goto H
	}
	if N&65535 == 2 {
		a1 = 2
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(a1)
		a2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 2))))
		al = 16
		bz = *J(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d+14)), 0, 8))) = bz
		a3 = Fn9318(m, a2)
		a = m.M
		*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))) = h(a3)
		bA = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 8))) = bA
		a4 = *I(p.Add(a, v(u(l))+4))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 22, 4))) = base.I32_rotr(a4, al)
		a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 26, 4))) = base.I32_rotr(a5, al)
		goto f
	}
H:
	if u(o) < 3 {
		goto c
	}
	if N&65535 != 3 {
		goto c
	}
	a6 = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(a6)
	O = o + -2
	if 107 < u(O) {
		goto c
	}
	if O == 0 {
		goto I
	}
	base.MemoryCopy(m, d+4, c+562, O)
I:
	a7 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+2+o)), 0, 1))) = b(a7)
	goto f
w:
	a8 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(a8+28)), 0, 4))) = am
	goto i
g:
	be = *I(p.Add(a, u(g)))
	S = 0
	ar = Fn64572(m, be, 128, S, S)
	a = m.M
	if ar == S {
		goto J
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = 104
J:
	t = 29
K:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[22]))), 0, 1))))
	if as == 47 {
		goto j
	}
	if as == 92 {
		goto j
	}
	T = -1
	at = t + T
	if at != T {
		t = at
		goto K
	}
	U = T
L:
	bf = *I(p.Add(a, u(g)))
	V = 0
	W = Fn64572(m, bf, 64, V, V)
	a = m.M
	if W == V {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = 28 - U
	*I(p.Add(a, u(W))) = U + 503224
M:
	bg = *I(p.Add(a, u(g)))
	X = 0
	Y = Fn64572(m, bg, 256, X, X)
	a = m.M
	if Y == X {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = 14
	*I(p.Add(a, u(Y))) = 97288
N:
	n = c + 48
	au = *I(p.Add(a, u(ak)))
	bh = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(bh)
	av = au + -120
	if 89 < u(av) {
		goto O
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(av<<2)), 11141184, 4)))
	w = n
	Z = bi
	aa = 510
P:
	if aa == 0 {
		goto Q
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(aw)
	ax = 1
	if aw != 0 {
		w = w + ax
		Z = Z + ax
		aa = aa + -1
		goto P
	}
k:
	bl = i(*B(p.Add(a, u(n))))
	if bl == 0 {
		goto R
	}
	bm = Fn9471(m, n, 276951)
	a = m.M
	if bm != 0 {
		goto l
	}
R:
	q = 0
S:
	ay = n + q
	if 510 == q {
		goto T
	}
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[23]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))) = b(bn)
	az = q + 1
	if az != 14 {
		q = az
		goto S
	}
l:
	*I(p.Add(a, v(u(c))+20)) = n
	*I(p.Add(a, v(u(c))+16)) = e
	bp = Fn9627(m, g, 11807, c+16)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto U
	}
	bu = Fn9629(m, g)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*I(p.Add(a, k[21])) = -1
	goto b
j:
	U = t
	goto L
U:
	br = i(m.ExcTag)
	bB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bs = Fn9629(m, g)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(bB)
		m.ExcPending = 1
	}
	goto a
O:
	bk = Fn9475(m, au, n, 511)
	a = m.M
	goto k
Q:
	bj = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(bj)
	goto k
T:
	bo = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))) = b(bo)
	goto l
}
func Fn23095(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, c, w, af, ag, d, x, ah, h, ai, aj, y, z, ak, al, A i
	var am, an, k, ao, ap, aq, C, l, ar, as, at, D, n, au, av, aw i
	var ax, ay, az, aA, aB, aC, E, aD, aE, F, aF, aG, o, aH, aI, aJ i
	var G, q, aK, aL, aM, H, r, aN, aO, aP, aQ, aR, aS, aT, aU, aV i
	var aW, aX, aY, aZ, a0, a1, a2, a3, K, a4, a5, a6, a7, a8, a9, ba i
	var L, N, bb, O, bc, bd, P, be, bf, s, bg, bh, bi, Q, bj, bk i
	var R, bl, bm, T, bn, U, V, bo, e, bp, W, bq, X, br, Y, Z i
	var bs, bt, bu, bv, bw, f, g, aa, ab, ac, bx, t, ad, by, bz, bA i
	var bB, bC, bD, bE, bF, bG i
	var bH, bI, bJ, bK, bL j
	_, _, _, _, _ = ag, bp, bz, bD, bF
	ae = m.G0
	c = ae - 112
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	af = *I(p.Add(a, u(l2)))
	ag = base.B2i32(l1 != 1)
	d = af
h:
	if d == w {
		goto i
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = h
	base.MemoryFill(m, c+68, i(0), i(40))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = ai
	*I(p.Add(a, v(u(h))+184)) = c + 64
	*I(p.Add(a, v(u(c))+60)) = 0
	aj = *I(p.Add(a, u(x)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 1028, 4)))
	if l1 != 1 {
		goto j
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+-48)), 0, 4)))
	A = z + al
	am = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 20, 4)))
	k = m.T0[an].(func(*base.Module, i) i)(m, A)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if aq < 0 {
		goto k
	}
	C = k
l:
	l = Fn11138(m, c+20, C)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if at < 0 {
		goto m
	}
	D = d
n:
	n = Fn11138(m, c+48, D)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	av = Fn47050(m, y, l, n, c+60)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto o
	}
	a0 = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < a0 {
		goto p
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9058(m, a1)
	a = m.M
p:
	a2 = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < a2 {
		goto q
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, a3)
	a = m.M
q:
	if av != 0 {
		goto b
	}
r:
	K = *I(p.Add(a, v(u(c))+60))
	if K == 0 {
		goto s
	}
	a4 = *I(p.Add(a, u(l0)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 1028, 4)))
	a7 = Fn47041(m, a6, K)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto t
	}
s:
	a9 = *I(p.Add(a, u(d)))
	ba = i(*S(p.Add(a, v(u(d))+11)))
	if l1 == 1 {
		goto u
	}
	L = 921903
v:
	*I(p.Add(a, u(c))) = L
	if ba < 0 {
		goto w
	}
	N = d
x:
	*I(p.Add(a, v(u(c))+4)) = N
	Fn52178(m, 1306, 0, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
b:
	bF = Fn46843(m, c+64)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
i:
	m.G0 = c + 112
	return base.B2i32(d != w)
e:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bC = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 1))) = b(bC)
	bD = Fn46843(m, c+64)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto c
	}
	d = d + 12
	goto h
a:
	by = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bz = Fn46843(m, c+64)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto c
	}
	{
		m.ExcTag = u(by)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
c:
	return 0
j:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD+-48)), 0, 4)))
	F = E + aE
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 20, 4)))
	o = m.T0[aG].(func(*base.Module, i) i)(m, F)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if aJ < 0 {
		goto y
	}
	G = o
z:
	q = Fn11138(m, c+20, G)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if aM < 0 {
		goto A
	}
	H = d
B:
	r = Fn11138(m, c+48, H)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto f
	}
	aO = Fn47051(m, y, q, r, c+60)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto C
	}
	aW = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < aW {
		goto D
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9058(m, aX)
	a = m.M
D:
	aY = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < aY {
		goto E
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9058(m, aZ)
	a = m.M
E:
	if aO != 0 {
		goto b
	}
	goto r
k:
	C = ap
	goto l
d:
	aA = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < aB {
		goto F
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, aC)
	a = m.M
F:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto a
m:
	D = as
	goto n
o:
	ax = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < ay {
		goto G
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9058(m, az)
	a = m.M
G:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto d
y:
	G = aI
	goto z
f:
	aT = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < aU {
		goto H
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9058(m, aV)
	a = m.M
H:
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto a
A:
	H = aL
	goto B
C:
	aQ = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aR = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < aR {
		goto I
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9058(m, aS)
	a = m.M
I:
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto f
t:
	if l1 != 1 {
		goto e
	}
	O = *I(p.Add(a, v(u(l0))+4))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc+-48)), 0, 4)))
	P = O + bd
	be = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 20, 4)))
	s = m.T0[bf].(func(*base.Module, i) i)(m, P)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	Q = *I(p.Add(a, v(u(l0))+4))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj+-48)), 0, 4)))
	R = Q + bk
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 20, 4)))
	T = m.T0[bm].(func(*base.Module, i) i)(m, R)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 8))) = 0
	U = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 1))) = b(U)
	if bi < U {
		goto J
	}
	V = s
K:
	*I(p.Add(a, v(u(c))+20)) = V
	bo = *I(p.Add(a, v(u(d))+4))
	e = i(*S(p.Add(a, v(u(d))+11)))
	bp = base.B2i32(e < 0)
	if e < 0 {
		goto L
	}
	W = e
M:
	*I(p.Add(a, v(u(c))+32)) = W
	bq = *I(p.Add(a, u(d)))
	if e < 0 {
		goto N
	}
	X = d
O:
	*I(p.Add(a, v(u(c))+28)) = X
	br = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(T)), 11, 1))))
	if Y < 0 {
		goto P
	}
	Z = Y
Q:
	*I(p.Add(a, v(u(c))+24)) = Z
	bs = *I(p.Add(a, u(l0)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	bv = Fn18591(m, bt, c+20, bu)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+8))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		goto g
	}
	aa = g + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = aa
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ac = 0
	*I(p.Add(a, u(g))) = ac
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = bx - aa
	if ab == ac {
		goto g
	}
	t = ab
R:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn9058(m, t)
	a = m.M
	if ad != 0 {
		t = ad
		goto R
	}
g:
	goto e
u:
	L = 849189
	goto v
w:
	N = a9
	goto x
J:
	V = bh
	goto K
L:
	W = bo
	goto M
N:
	X = bq
	goto O
P:
	Z = br
	goto Q
}
func Fn23978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, c, ak, al, am, an, ao, w, d, ap, F, G, H, aq, g, ar i
	var as, at, o, au, x, K, L, N, y, av, O, aw, h, ax, ay, az i
	var z, aA, P, aB, aC, aD, aE, aF, Q, aG, R, l, aH, aI, aJ, aK i
	var aL, aM, f, S, aN, aO, aP, T, q, U, V, n, W, aQ, r, e i
	var aR, aS, aT, aU, X, aV, aW, aX, aY, aZ, a0, a1, a2, Y, Z, a3 i
	var a4, A, a5, aa, C, a6, ab, D, E, ac, s, ad, ae, af, ag, a7 i
	var a8, ah, a9, ai, ba, t i
	var bb j
	aj = m.G0
	c = aj - 80
	m.G0 = c
	*I(p.Add(a, base.MemoryEA32(m, u(c), 44, 48))) = l1
	*I(p.Add(a, v(u(c))+40)) = 10282684
	ak = *I(p.Add(a, base.MemoryEA32(m, u(l0), 868, 872)))
	al = *I(p.Add(a, v(u(l0))+860))
	am = *I(p.Add(a, base.MemoryEA32(m, u(l0), 1024, 1028)))
	an = Fn23960(m, l0, c+44, am+48, l2, c+40)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA32(m, u(l0), 1912, 1916)))
	*B(p.Add(a, base.MemoryEA32(m, u(l0), 9080, 9081))) = b(base.B2i32(w == 2))
	d = *I(p.Add(a, v(u(l0))+1024))
	if w != 0 {
		goto o
	}
	ap = i(*B(p.Add(a, base.MemoryEA32(m, u(d), 80, 81))))
	if ap != 1 {
		goto p
	}
	F = *I(p.Add(a, base.MemoryEA32(m, u(d), 84, 88)))
	if F == 2 {
		goto q
	}
	G = 983370
r:
	if F == 1 {
		goto s
	}
	H = G
t:
	*I(p.Add(a, u(c))) = H
	Fn52178(m, 6033, 0, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
d:
	Fn23920(m, l0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ah = l0 + 776
	Fn15023(m, ah, 0, al)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ai = 1
	Fn15023(m, ah, ai, ak)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	t = ai
g:
	m.G0 = c + 80
	return t
a:
	return 0
u:
	ae = *I(p.Add(a, v(u(d))+84))
	if ae == 2 {
		goto v
	}
	af = 983370
w:
	if ae == 1 {
		goto x
	}
	ag = af
y:
	*I(p.Add(a, v(u(c))+32)) = ag
	Fn52178(m, 6033, 0, c+32)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto d
b:
	A = 0
	a5 = *I(p.Add(a, v(u(l0))+v(k[24])))
	if a5 != 1 {
		t = A
		goto g
	}
	aa = *I(p.Add(a, v(u(l0))+1024))
	C = 0
	a6 = *I(p.Add(a, base.MemoryEA32(m, u(aa), 932, 936)))
	if a6 == C {
		s = C
		goto h
	}
	ab = *I(p.Add(a, v(u(aa))+8))
	if ab == 0 {
		s = C
		goto h
	}
	D = ab
z:
	E = Fn28183(m, D)
	a = m.M
	if E != 0 {
		s = E
		goto h
	}
	ac = *I(p.Add(a, base.MemoryEA32(m, u(D), 4, 8)))
	if ac != 0 {
		D = ac
		goto z
	}
	s = E
h:
	if s == 0 {
		t = A
		goto g
	}
	ad = *I(p.Add(a, v(u(l0))+1024))
	bb = *J(p.Add(a, base.MemoryEA32(m, u(ad), 1112, 1120)))
	*J(p.Add(a, v(u(ad))+1112)) = bb | 549764202496
	t = A
	goto g
o:
	g = *I(p.Add(a, base.MemoryEA32(m, u(d), 932, 936)))
	if g != 0 {
		goto A
	}
	*I(p.Add(a, v(u(l0))+v(k[24]))) = 0
	goto b
p:
	*I(p.Add(a, v(u(l0))+v(k[24]))) = 0
	goto b
q:
	G = 931774
	goto r
s:
	H = 953393
	goto t
A:
	ar = *I(p.Add(a, v(u(d))+4))
	switch ar {
	case 0:
		goto B
	case 1, 6:
		goto C
	default:
		o = 0
	}
j:
	au = i(*B(p.Add(a, v(u(d))+80)))
	if au != 0 {
		goto D
	}
	x = *I(p.Add(a, v(u(l0))+v(k[24])))
	if w != 2 {
		h = x
		goto e
	}
	if x != 1 {
		h = x
		goto e
	}
	if o != 0 {
		N = l0 + 9076
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[24]))), 0, 4))) = 0
	goto b
C:
	at = *I(p.Add(a, v(u(d))+48))
	o = base.B2i32(1 < u(at))
	goto j
B:
	as = *I(p.Add(a, v(u(d))+48))
	o = base.B2i32(as != 0)
	goto j
e:
	if h != 2 {
		goto b
	}
	ax = i(*B(p.Add(a, base.MemoryEA32(m, u(g), 10, 11))))
	if ax&1 == 0 {
		goto b
	}
	ay = *I(p.Add(a, u(g)))
	az = *I(p.Add(a, base.MemoryEA32(m, u(ay), 32, 36)))
	z = m.T0[az].(func(*base.Module, i, i) i)(m, g, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if z == 0 {
		goto l
	}
	P = Fn14657(m, l0, z, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if P == 0 {
		goto l
	}
	aC = Fn26316(m, z, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto E
	}
l:
	aE = 0
	*B(p.Add(a, v(u(g))+10)) = b(aE)
	goto b
k:
	y = 2
	*I(p.Add(a, base.MemoryEA32(m, u(N), 0, 4))) = y
	av = m.G1
	O = *I(p.Add(a, base.MemoryEA32(m, u(av+544), 0, 4)))
	if O == 0 {
		h = y
		goto e
	}
	aw = 1
	*B(p.Add(a, base.MemoryEA32(m, u(O), 3240, 3241))) = b(aw)
	h = y
	goto e
D:
	K = 1
	*B(p.Add(a, v(u(l0))+v(k[25]))) = b(K)
	L = *I(p.Add(a, v(u(l0))+v(k[24])))
	if L != K {
		h = L
		goto e
	}
	if o == 0 {
		goto u
	}
	N = l0 + 9076
	goto k
E:
	aF = *I(p.Add(a, v(u(l0))+1640))
	if aF != 1 {
		goto F
	}
	Q = 0
	aG = *I(p.Add(a, v(u(l0))+1024))
	R = *I(p.Add(a, base.MemoryEA32(m, u(aG), 4, 8)))
	if R == 1 {
		f = Q
		goto c
	}
	if R == 6 {
		f = Q
		goto c
	}
F:
	l = 0
	aH = *I(p.Add(a, v(u(l0))+v(k[24])))
	if aH == l {
		f = l
		goto c
	}
	aI = *I(p.Add(a, v(u(l0))+1912))
	if aI == 0 {
		f = l
		goto c
	}
	aJ = *I(p.Add(a, v(u(l0))+64))
	if aJ != 0 {
		f = l
		goto c
	}
	aK = i(*B(p.Add(a, v(u(l0))+1442)))
	if aK&24 == 0 {
		goto G
	}
	aL = *I(p.Add(a, v(u(l0))+1024))
	aM = *I(p.Add(a, base.MemoryEA32(m, u(aL), 4, 8)))
	if aM != 1 {
		f = l
		goto c
	}
G:
	f = 1
c:
	if f == 0 {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA32(m, u(P), 24, 28)))
	*I(p.Add(a, base.MemoryEA32(m, u(g), 12, 16))) = S
	*I(p.Add(a, base.MemoryEA32(m, u(c), 52, 56))) = 0
	*I(p.Add(a, v(u(c))+48)) = l0
	aN = *I(p.Add(a, v(u(l0))+868))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 60, 64))) = aN
	aO = *I(p.Add(a, v(u(l0))+860))
	*I(p.Add(a, v(u(c))+56)) = aO
	if l2&2048 != 0 {
		T = 31536000
		goto H
	}
	aP = *I(p.Add(a, v(u(l0))+1500))
	T = aP
H:
	*I(p.Add(a, base.MemoryEA32(m, u(c), 72, 76))) = 0
	*I(p.Add(a, v(u(c))+68)) = l2 | 65536
	*I(p.Add(a, v(u(c))+64)) = T
	q = 860
I:
	U = *I(p.Add(a, base.MemoryEA32(m, u(l0+q), 0, 4)))
	if U != 0 {
		goto J
	}
	if q != 876 {
		q = q + 8
		goto I
	}
J:
	V = 0
	*B(p.Add(a, base.MemoryEA32(m, u(c), 77, 78))) = b(V)
	*B(p.Add(a, v(u(c))+76)) = b(base.B2i32(U != V))
	n = *I(p.Add(a, v(u(d))+8))
	W = *I(p.Add(a, v(u(d))+4))
	if W == 6 {
		goto K
	}
	if W != 1 {
		r = n
		goto m
	}
	if n != 0 {
		goto n
	}
	r = n
m:
	if r == 0 {
		goto i
	}
	e = r
L:
	aR = *I(p.Add(a, base.MemoryEA32(m, u(e), 144, 148)))
	if aR != 0 {
		goto f
	}
	aS = i(*B(p.Add(a, base.MemoryEA32(m, u(e), 1070, 1071))))
	if aS&1 != 0 {
		goto f
	}
	aT = *I(p.Add(a, v(u(e))+120))
	aU = *I(p.Add(a, v(u(e))+156))
	if aT|aU != 0 {
		goto f
	}
	X = *I(p.Add(a, v(u(e))+100))
	if X == 0 {
		goto f
	}
	*I(p.Add(a, v(u(e))+100)) = 0
	aV = Fn23938(m, l0, e, c+48)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto M
	}
	aX = *I(p.Add(a, v(u(l0))+v(k[26])))
	aY = *I(p.Add(a, base.MemoryEA32(m, u(aX), 72, 76)))
	if aY == 3 {
		goto d
	}
	*I(p.Add(a, v(u(c))+16)) = 969266
	Fn52178(m, 3877, 0, c+16)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto d
i:
	Z = *I(p.Add(a, base.MemoryEA32(m, u(S), 384, 388)))
	if Z == 0 {
		goto b
	}
	a3 = m.T0[Z].(func(*base.Module, i, i) i)(m, l0, d)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		goto d
	}
	goto b
n:
	aQ = *I(p.Add(a, base.MemoryEA32(m, u(n), 4, 8)))
	r = aQ
	goto m
K:
	if n == 0 {
		goto i
	}
	goto n
f:
	Y = *I(p.Add(a, v(u(e))+4))
	if Y != 0 {
		e = Y
		goto L
	}
	goto i
M:
	a0 = *I(p.Add(a, v(u(e))+100))
	a1 = *I(p.Add(a, base.MemoryEA32(m, u(a0), 4, 8)))
	a2 = *I(p.Add(a, base.MemoryEA32(m, u(X), 4, 8)))
	*I(p.Add(a, base.MemoryEA32(m, u(a1), 248, 252))) = a2
	goto f
v:
	af = 931774
	goto w
x:
	ag = 953393
	goto y
}
func Fn25431(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aK, d, aL, aM, aN, r, s, aO, aP, aQ, aR, R, aS, S, t, w i
	var T, aT, V, aU, W, X, aV, x, y, aW, aX, aY, aZ, a0, Y, Z i
	var a1, a2, l, aa, ab, ac, a3, ad, ae, af, a4, ag, ah, ai, a5, a6 i
	var a7, z, A, c, a8, f, aj, C, D, E, F, a9, ba, bb, bc, bd i
	var be, ak, bf, bg, bh, bi, bj, al, am, an, bk, bl, bm, G, bn, bo i
	var ao, ap, bp, bq, br, bs, bt, bu, aq, bv, ar, bw, bx, by, as, K i
	var at, bz, bA, bB, L, N, n, au, O, bC, av, bD, aw, ax, bE, bF i
	var bG, bH, bI, ay, bJ, bK, bL, bM, bN, az, bO, e, aA, bP, bQ, P i
	var g, aB, aC, bR, bS, aD, aE, Q, bT, bU, o i
	var aF, aG, bV, bW, bX, aH, bY, bZ, b0, aI, aJ, b1, b2, b3, q, b4 j
	_ = bH
	aK = m.G0
	d = aK - 176
	m.G0 = d
	aL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if aM != 1 {
		goto l
	}
	aN = *I(p.Add(a, v(u(l0))+28))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 8))) = 0
	s = l0 + 28
	aO = *I(p.Add(a, u(r)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 528, 4)))
	aQ = m.T0[aP].(func(*base.Module, i) i)(m, r)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		goto m
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 72, 4)))
	if aS != 3 {
		goto n
	}
	S = 0
	*B(p.Add(a, v(u(l0))+36)) = b(S)
	t = l0 + 104
	w = l0 + 80
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 600, 4)))
	aT = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, S, i(18379848), 4)))))
	if aT != 1 {
		goto o
	}
	al = base.B2i32(T == 0)
	am = w
	an = t
p:
	bk = *I(p.Add(a, v(u(l0))+28))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 4, 4)))
	Fn14731(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if al != 0 {
		as = am
		K = an
		goto g
	}
	G = l0 + 28
q:
	bn = m.G1
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 4, 4)))
	ap = bn + 496
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 120, 4)))
	bs = m.T0[br].(func(*base.Module, i, i) i)(m, ao, bp)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *I(p.Add(a, u(G)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 4, 4)))
	bv = *I(p.Add(a, u(ap)))
	if bs != 0 {
		goto r
	}
	ar = 0
s:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 48, 4)))
	m.T0[bx].(func(*base.Module, i, i, i))(m, aq, bv, ar)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	o = 1
b:
	m.G0 = d + 176
	return o
g:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 72, 4)))
	if bz == 3 {
		o = 1
		goto b
	}
	bA = *I(p.Add(a, v(u(l1))+1756))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 52, 4)))
	L = 1092
	N = 0
	n = -40
t:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[27]))), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[28]))), 0, 4)))
	if L < O {
		goto h
	}
	if au+O <= L {
		goto h
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 4, 4)))
	av = 2
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC+(L-O)<<(uint(av)%32)+N<<(uint(av)%32))), 0, 4)))
	ax = bD
u:
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	bE = *I(p.Add(a, v(u(l1))+1024))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(bE)), 1042, 1))))
	if bF != 1 {
		goto v
	}
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	aH = aG - bV
w:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 628, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = bG
	*U(p.Add(a, v(u(d))+4)) = u(aH)
	*I(p.Add(a, u(d))) = base.I32_wrap_i64(aG)
	bH = Fn9423(m, d+16, 160, ax, d)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	ay = Fn24176(m, l1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 80, 4)))
	bM = m.T0[bL].(func(*base.Module, i, i) i)(m, ay, 2)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 0 {
		goto x
	}
	az = 96
y:
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(l0+az)), 0, 8)))
	aI = bY + bZ + b0
	aJ = *J(p.Add(a, v(u(l1))+v(k[29])))
	if aJ != 0 {
		q = aJ
		goto c
	}
	bO = i(*B(p.Add(a, v(u(l1))+v(k[30]))))
	if bO != 1 {
		goto z
	}
	b1 = *J(p.Add(a, v(u(l1))+v(k[31])))
	q = b1
c:
	*J(p.Add(a, v(u(l1))+v(k[32]))) = aI
	e = *I(p.Add(a, v(u(l1))+v(k[26])))
	aA = d + 16
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if u(bP+-3) < 2 {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 616, 8))) = q
	*J(p.Add(a, v(u(e))+608)) = aI
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 628, 4)))
	*I(p.Add(a, v(u(e))+624)) = bQ
	P = e + 76
	if aA == 0 {
		goto B
	}
	g = 0
C:
	aB = P + g
	if g == 511 {
		goto D
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))) = b(aC)
	if aC != 0 {
		g = g + 1
		goto C
	}
E:
	bS = Fn9478(m, P)
	a = m.M
	aE = bS
F:
	*I(p.Add(a, v(u(e))+72)) = 1
	*I(p.Add(a, v(u(e))+588)) = aE
A:
	Q = *I(p.Add(a, v(u(l0))+24))
	if Q == 0 {
		goto d
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 172, 4)))
	if bT == 0 {
		goto d
	}
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 540, 1))))
	if bU != 0 {
		goto d
	}
	b4 = *J(p.Add(a, v(u(l1))+v(k[31])))
	*J(p.Add(a, v(u(l1))+v(k[29]))) = b4
d:
	o = 0
	goto b
e:
	a9 = *I(p.Add(a, v(u(l1))+1032))
	ba = *I(p.Add(a, v(u(l1))+1036))
	bb = *I(p.Add(a, u(l0)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 84, 4)))
	bd = m.T0[bc].(func(*base.Module, i) i)(m, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ak = 0
	bf = Fn43746(m, l1, 0, a9, ba, bd, ak, ak, E)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		al = C
		am = D
		an = F
		goto p
	}
	bh = *I(p.Add(a, v(u(l0))+28))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 4, 4)))
	Fn14731(m, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	o = 1
	goto b
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if a8 != 3 {
		goto G
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 600, 4))) = f
	*I(p.Add(a, v(u(c))+588)) = f
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*H(p.Add(a, v(u(c))+68)) = h(f)
	aF = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = aF
	*I(p.Add(a, v(u(c))+72)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = aF
	*I(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 4))) = f
G:
	aj = 0
	*B(p.Add(a, v(u(l1))+v(k[33]))) = b(aj)
	C = 1
	D = z
	E = aj
	F = A
	goto e
i:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 4, 4)))
	Fn14731(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	as = ag
	K = ai
	goto g
n:
	ad = 0
	*B(p.Add(a, v(u(l0))+36)) = b(ad)
	ae = l0 + 104
	af = l0 + 80
	a4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ad, i(18379848), 4)))))
	if a4 != 1 {
		z = af
		A = ae
		goto f
	}
	ag = af
	ah = s
	ai = ae
	goto i
H:
	if aL != 0 {
		goto I
	}
	Y = 0
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 72, 4)))
	if a1 != 3 {
		l = Y
		goto J
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 600, 4)))
	l = a2
J:
	aa = 0
	if l == 1317 {
		goto K
	}
	ab = l
L:
	if l == 1053 {
		goto M
	}
	ac = ab
N:
	C = Y
	D = x
	E = ac
	F = y
	goto e
j:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4)))
	Fn14731(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	G = s
	goto q
k:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 20, 4)))
	if aX != 0 {
		goto H
	}
	goto j
o:
	if T == 0 {
		z = w
		A = t
		goto f
	}
	x = w
	y = t
	goto k
l:
	W = l0 + 104
	X = l0 + 80
	aV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if aV != 1 {
		z = X
		A = W
		goto f
	}
	ag = X
	ah = l0 + 28
	ai = W
	goto i
m:
	V = 0
	*B(p.Add(a, v(u(l0))+36)) = b(V)
	aU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, V, i(18379848), 4)))))
	if aU == 1 {
		goto j
	}
	x = l0 + 80
	y = l0 + 104
	goto k
a:
	return 0
I:
	a3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	C = 0
	D = x
	E = a3
	F = y
	goto e
K:
	ab = aa
	goto L
M:
	ac = aa
	goto N
r:
	ar = 1024
	goto s
O:
	ax = 433701
	goto u
h:
	aw = n + 4
	if aw != 0 {
		N = au + N
		n = aw
		goto t
	}
	goto O
v:
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	bX = *J(p.Add(a, v(u(l0))+88))
	aH = bW + bX
	goto w
x:
	az = 120
	goto y
z:
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	if base.B2i32(b2 == 0) != 0 {
		q = 0
		goto c
	}
	b3 = *J(p.Add(a, v(u(l0))+40))
	q = b3
	goto c
B:
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(aD)
	aE = aD
	goto F
D:
	bR = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))) = b(bR)
	goto E
}
func Fn25863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64) {
	a := m.M
	var Y, b, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, z, A, B, aj i
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az i
	var aA, aB, aC, aD, aE, f, n, o, g, C, q, c, D, E, r, s i
	var F, G, H, K, h, k, aF, aG, L, aH, aI, aJ, aK, N, aL, aM i
	var l, aN, O, aO, P, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ i
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, t, d, Q, R i
	var a9, ba, bb, w, T, U, x, V, y, e, bc, bd, be, W, X j
	_, _ = aN, aP
	Y = m.G0
	b = Y - 64
	m.G0 = b
	Fn25830(m, b+52, l1, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 63, 1))))
	ab = *I(p.Add(a, v(u(b))+52))
	Fn25830(m, b+40, l1, l5)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *I(p.Add(a, v(u(b))+40))
	ae = i(*S(p.Add(a, v(u(b))+51)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Fn18677(m, b+28, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	ah = *I(p.Add(a, v(u(b))+28))
	ai = i(*S(p.Add(a, v(u(b))+39)))
	if aa < 0 {
		goto i
	}
	z = b + 52
j:
	*I(p.Add(a, v(u(b))+16)) = z
	if ai < 0 {
		goto k
	}
	A = b + 28
l:
	*I(p.Add(a, v(u(b))+24)) = A
	if ae < 0 {
		goto m
	}
	B = b + 40
n:
	*I(p.Add(a, v(u(b))+20)) = B
	Fn18676(m, l0, 1561728, b+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto o
	}
	aw = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < aw {
		goto p
	}
	ax = *I(p.Add(a, v(u(b))+28))
	ay = *I(p.Add(a, v(u(b))+36))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
p:
	az = i(*S(p.Add(a, v(u(b))+51)))
	if -1 < az {
		goto q
	}
	aA = *I(p.Add(a, v(u(b))+40))
	aB = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
q:
	aC = i(*S(p.Add(a, v(u(b))+63)))
	if -1 < aC {
		goto r
	}
	aD = *I(p.Add(a, v(u(b))+52))
	aE = *I(p.Add(a, v(u(b))+60))
	Fn9018(m, aD, aE&2147483647)
	a = m.M
r:
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 8)))
	if w&1 == 0 {
		goto s
	}
	f = 0
	F = f
	G = f
	V = j(v(w) >> 1)
	H = f
	K = f
t:
	h = F
	k = G
	y = V
d:
	e = y
u:
	if e != 0 {
		goto e
	}
	if k != K {
		goto e
	}
	m.G0 = b + 64
	return
a:
	return
b:
	as = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 63, 1))))
	if -1 < at {
		goto v
	}
	au = *I(p.Add(a, v(u(b))+52))
	av = *I(p.Add(a, v(u(b))+60))
	Fn9018(m, au, av&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto a
c:
	ao = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < ap {
		goto w
	}
	aq = *I(p.Add(a, v(u(b))+40))
	ar = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto b
i:
	z = ab
	goto j
k:
	A = ah
	goto l
m:
	B = ad
	goto n
o:
	ak = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
	if -1 < al {
		goto x
	}
	am = *I(p.Add(a, v(u(b))+28))
	an = *I(p.Add(a, v(u(b))+36))
	Fn9018(m, am, an&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto c
s:
	n = base.I32_wrap_i64(w)
	o = n + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	C = g << 3
	T = 0
	if g != 0 {
		goto y
	}
	r = -64
	s = o
	x = T
f:
	F = r
	G = s
	V = x
	H = o + C
	K = o + g<<3
	goto t
y:
	q = 0
	c = n + 16
	D = C
z:
	U = *J(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 8)))
	if base.B2i32(U == 0) == 0 {
		goto A
	}
	E = D + -8
	if E != 0 {
		q = q + 64
		c = c + 8
		D = E
		goto z
	}
	r = g<<6 + -64
	s = c
	x = T
	goto f
A:
	r = q
	s = c
	x = U
	goto f
B:
	t = h
	d = k
C:
	if d != H {
		goto D
	}
	h = t
	k = d
	y = 0
	goto d
e:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 320, 4)))
	L = 80
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG+h*L+base.I32_wrap_i64(base.I64_ctz(e))*L)), 0, 4)))
	Fn13480(m, b+40, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto g
	}
	aJ = *I(p.Add(a, v(u(b))+40))
	aK = i(*S(p.Add(a, v(u(b))+51)))
	if aK < 0 {
		goto E
	}
	N = b + 40
F:
	*I(p.Add(a, u(b))) = N
	Fn18676(m, b+52, 1561833, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto h
	}
	aM = *I(p.Add(a, v(u(b))+52))
	l = i(*S(p.Add(a, v(u(b))+63)))
	aN = base.B2i32(l < 0)
	if l < 0 {
		goto G
	}
	O = b + 52
H:
	aO = *I(p.Add(a, v(u(b))+56))
	if l < 0 {
		goto I
	}
	P = l
J:
	aP = Fn7953(m, l0, O, P)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto K
	}
	a3 = i(*S(p.Add(a, v(u(b))+63)))
	if -1 < a3 {
		goto L
	}
	a4 = *I(p.Add(a, v(u(b))+52))
	a5 = *I(p.Add(a, v(u(b))+60))
	Fn9018(m, a4, a5&2147483647)
	a = m.M
L:
	a6 = i(*S(p.Add(a, v(u(b))+51)))
	if -1 < a6 {
		goto M
	}
	a7 = *I(p.Add(a, v(u(b))+40))
	a8 = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, a7, a8&2147483647)
	a = m.M
M:
	W = (e + -1) & e
	if W != 0 {
		e = W
		goto u
	}
	goto B
g:
	aZ = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < a0 {
		goto N
	}
	a1 = *I(p.Add(a, u(l0)))
	a2 = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, a1, a2&2147483647)
	a = m.M
N:
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto a
E:
	N = aJ
	goto F
h:
	aV = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < aW {
		goto O
	}
	aX = *I(p.Add(a, v(u(b))+40))
	aY = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, aX, aY&2147483647)
	a = m.M
O:
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto g
K:
	aR = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 63, 1))))
	if -1 < aS {
		goto P
	}
	aT = *I(p.Add(a, v(u(b))+52))
	aU = *I(p.Add(a, v(u(b))+60))
	Fn9018(m, aT, aU&2147483647)
	a = m.M
P:
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto h
G:
	O = aM
	goto H
I:
	P = aO
	goto J
D:
	Q = t + 64
	X = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	R = d + 8
	if base.B2i32(X == 0) == 0 {
		h = Q
		k = R
		y = X
		goto d
	}
	t = Q
	d = R
	goto C
}
func Fn25882(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, R, b, n, o, q, T, r, U, V, W, s, f, X, Y, y i
	var z, t, A, c, C, g, d, w, D, Z, aa, ab, ac, ad, E, F i
	var ae, af, h, ag, G, ah, H, ai, aj, ak, al, am, an, ao, ap, aq i
	var ar, as, at, K, au, av, k, aw, L, ax, N, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, O, aO, aP, l, aQ i
	var P, aR, Q, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, x, a3 i
	var a4, a5 i
	var a6, a7, a8, a9, ba, bb j
	_, _, _, _, _, _ = ag, ai, aw, ay, aQ, aS
	e = 0
	R = m.G0
	b = R - 64
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = *I(p.Add(a, v(u(l1))+4))
	if n == o {
		t = e
		A = e
		c = e
		goto d
	}
	q = n - o
	if u(q) < 1073741824 {
		goto g
	}
	Fn15185(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		x = 0
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a3 = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if -1 < base.I32_extend8_s(x) {
		goto h
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, a4, a5&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	return
d:
	C = 1
	g = c
i:
	if g != A {
		goto j
	}
	if c == 0 {
		goto k
	}
	Fn9018(m, c, t-c)
	a = m.M
k:
	m.G0 = b + 64
	return
g:
	r = Fn9012(m, q<<2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		x = 0
		goto b
	}
	V = *I(p.Add(a, u(l1)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	s = r
	f = o
l:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(V+W<<2+i(u(f)>>6)&67108860)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+f&255<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = Y
	y = s + 4
	z = f + 1
	if n != z {
		s = y
		f = z
		goto l
	}
	t = r + q<<2
	A = y
	c = r
	goto d
j:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	w = 0
m:
	if w < l2<<(uint(C)%32) {
		goto n
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1060, 4)))
	if D == 0 {
		goto o
	}
	Z = *I(p.Add(a, v(u(d))+20))
	Fn13480(m, b+40, D)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	ad = i(*B(p.Add(a, v(u(d))+472)))
	if ad != 0 {
		goto p
	}
	E = 229026
q:
	*I(p.Add(a, v(u(b))+24)) = E
	if ac < 0 {
		goto r
	}
	F = b + 40
s:
	*I(p.Add(a, v(u(b))+20)) = F
	*I(p.Add(a, v(u(b))+16)) = Z
	Fn18676(m, b+52, 1561335, b+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto e
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 63, 1))))
	ag = base.B2i32(h < 0)
	if h < 0 {
		goto t
	}
	G = b + 52
u:
	ah = *I(p.Add(a, v(u(b))+56))
	if h < 0 {
		goto v
	}
	H = h
w:
	ai = Fn7953(m, l0, G, H)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto x
	}
	aI = i(*S(p.Add(a, v(u(b))+63)))
	if -1 < aI {
		goto y
	}
	aJ = *I(p.Add(a, v(u(b))+52))
	aK = *I(p.Add(a, v(u(b))+60))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
y:
	aL = i(*S(p.Add(a, v(u(b))+51)))
	if -1 < aL {
		goto c
	}
	aM = *I(p.Add(a, v(u(b))+40))
	aN = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, aM, aN&2147483647)
	a = m.M
c:
	O = *I(p.Add(a, v(u(d))+520))
	if O == 0 {
		goto f
	}
	Fn25882(m, b+52, O, l2+C)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *I(p.Add(a, v(u(b))+52))
	l = i(*S(p.Add(a, v(u(b))+63)))
	aQ = base.B2i32(l < 0)
	if l < 0 {
		goto z
	}
	P = b + 52
A:
	aR = *I(p.Add(a, v(u(b))+56))
	if l < 0 {
		goto B
	}
	Q = l
C:
	aS = Fn7953(m, l0, P, Q)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto D
	}
	a0 = i(*S(p.Add(a, v(u(b))+63)))
	if -1 < a0 {
		goto f
	}
	a1 = *I(p.Add(a, v(u(b))+52))
	a2 = *I(p.Add(a, v(u(b))+60))
	Fn9018(m, a1, a2&2147483647)
	a = m.M
f:
	g = g + 4
	goto i
a:
	aY = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if c == 0 {
		goto E
	}
	Fn9018(m, c, t-c)
	a = m.M
E:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	x = aZ
	goto b
n:
	Fn7959(m, l0, 32)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	w = w + 1
	goto m
o:
	as = *I(p.Add(a, v(u(d))+20))
	at = i(*B(p.Add(a, v(u(d))+472)))
	if at != 0 {
		goto F
	}
	K = 229026
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = K
	*I(p.Add(a, u(b))) = as
	Fn18676(m, b+52, 1561358, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 63, 1))))
	aw = base.B2i32(k < 0)
	if k < 0 {
		goto H
	}
	L = b + 52
I:
	ax = *I(p.Add(a, v(u(b))+56))
	if k < 0 {
		goto J
	}
	N = k
K:
	ay = Fn7953(m, l0, L, N)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto L
	}
	aE = i(*S(p.Add(a, v(u(b))+63)))
	if -1 < aE {
		goto c
	}
	aF = *I(p.Add(a, v(u(b))+52))
	aG = *I(p.Add(a, v(u(b))+60))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
	goto c
p:
	E = 89960
	goto q
r:
	F = ab
	goto s
e:
	ao = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < ap {
		goto M
	}
	aq = *I(p.Add(a, v(u(b))+40))
	ar = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
M:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto a
x:
	ak = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 63, 1))))
	if -1 < al {
		goto N
	}
	am = *I(p.Add(a, v(u(b))+52))
	an = *I(p.Add(a, v(u(b))+60))
	Fn9018(m, am, an&2147483647)
	a = m.M
N:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto e
t:
	G = af
	goto u
v:
	H = ah
	goto w
F:
	K = 89960
	goto G
L:
	aA = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 63, 1))))
	if -1 < aB {
		goto O
	}
	aC = *I(p.Add(a, v(u(b))+52))
	aD = *I(p.Add(a, v(u(b))+60))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
O:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto a
H:
	L = av
	goto I
J:
	N = ax
	goto K
D:
	aU = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 63, 1))))
	if -1 < aV {
		goto P
	}
	aW = *I(p.Add(a, v(u(b))+52))
	aX = *I(p.Add(a, v(u(b))+60))
	Fn9018(m, aW, aX&2147483647)
	a = m.M
P:
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto a
z:
	P = aP
	goto A
B:
	Q = aR
	goto C
}
func Fn25887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var A, af, c, C, ag, ah, ai, aj, ak, g, r, s, al, am, t, E i
	var an, ao, ap, aq, ar, as, at, w, au, F, av, aw, ax, G, ay, az i
	var h, aA, H, aB, K, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM i
	var aN, aO, aP, aQ, aR, aS, L, l, x, aT, aU, aV, aW, aX, N, aY i
	var aZ, a0, a1, a2, O, P, a3, a4, a5, a6 i
	var y, Q, z, e, n, R, a7, T, V, a8, f, W, X, o, Y, a9 j
	var Z, aa, ab, q, ac, ad, ae, ba, bb, bc, bd j
	var be, bf d
	_, _, _, _, _, _, _, _ = aj, aq, as, aA, aC, aW, a1, a5
	A = l2
	af = m.G0
	c = af - 128
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = 0
	C = l6 + 40
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 188, 4)))
	y = m.T0[ah].(func(*base.Module, i) j)(m, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Q = y & j(-9223372036854775807-1)
	z = y & -6917529027641081857
	e = y & 2305843009213693951
	aj = base.B2i32(e == 0)
	if e == 0 {
		goto f
	}
	n = e
	R = Q
g:
	a7 = j(*U(p.Add(a, base.MemoryEA(m, v(u(C+base.I32_wrap_i64(base.I64_ctz(n))<<2)), 0, 4))))
	T = j(1)<<(uint(a7)%64) | R
	V = (n + -1) & n
	if V != 0 {
		n = V
		R = T
		goto g
	}
	*J(p.Add(a, v(u(c))+56)) = T
	if A != 0 {
		f = z
		goto d
	}
	a8 = Fn25938(m, z, l4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = a8 & -6917529027641081857
d:
	W = f & j(-9223372036854775807-1)
	X = f & 2305843009213693951
	if X == 0 {
		ab = W
		goto h
	}
	o = X
	Y = W
i:
	a9 = j(*U(p.Add(a, base.MemoryEA(m, v(u(C+base.I32_wrap_i64(base.I64_ctz(o))<<2)), 0, 4))))
	Z = j(1)<<(uint(a9)%64) | Y
	aa = (o + -1) & o
	if aa != 0 {
		o = aa
		Y = Z
		goto i
	}
	ab = Z
h:
	*J(p.Add(a, v(u(c))+64)) = ab
	if l5 == 0 {
		goto b
	}
	if e == 0 {
		goto b
	}
	g = 0
	q = e
j:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l5+base.I32_wrap_i64(base.I64_ctz(q))<<2)), 0, 4)))
	if r == 0 {
		goto b
	}
	if g != 0 {
		goto k
	}
	s = r
l:
	ac = (q + -1) & q
	if ac != 0 {
		g = s
		q = ac
		goto j
	}
	be = Fn19052(m, l0, l1, s)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*D(p.Add(a, v(u(c))+72)) = be
m:
	*I(p.Add(a, v(u(c))+84)) = l3
	*B(p.Add(a, v(u(c))+80)) = b(A)
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = t
	ae = 0
	*J(p.Add(a, v(u(c))+116)) = ae
	*I(p.Add(a, v(u(c))+108)) = t
	*J(p.Add(a, v(u(c))+100)) = ae
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(c))+112)) = E
	*I(p.Add(a, v(u(c))+96)) = E
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 388, 4)))
	*I(p.Add(a, v(u(c))+28)) = c + 48
	*I(p.Add(a, v(u(c))+16)) = an
	*I(p.Add(a, v(u(c))+20)) = c + 28
	*I(p.Add(a, v(u(c))+36)) = t
	*I(p.Add(a, v(u(c))+32)) = 14894
	ao = *I(p.Add(a, u(l1)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 300, 4)))
	ba = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+8)) = ba
	aq = m.T0[ap].(func(*base.Module, i, i, i, i) i)(m, l1, c+8, 2, c+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn25763(m, l6+316, c+48)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	if w == 0 {
		goto c
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if au == 0 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 244, 4)))
	if F == 0 {
		goto c
	}
	Fn13480(m, c+16, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, v(u(c))+16))
	ax = i(*S(p.Add(a, v(u(c))+27)))
	if ax < 0 {
		goto n
	}
	G = c + 16
o:
	*I(p.Add(a, u(c))) = G
	Fn18676(m, c+32, 10608, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto e
	}
	az = *I(p.Add(a, v(u(c))+32))
	h = i(*S(p.Add(a, v(u(c))+43)))
	aA = base.B2i32(h < 0)
	if h < 0 {
		goto p
	}
	H = c + 32
q:
	aB = *I(p.Add(a, v(u(c))+36))
	if h < 0 {
		goto r
	}
	K = h
s:
	aC = Fn9639(m, F+56, H, K)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto t
	}
	aM = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < aM {
		goto u
	}
	aN = *I(p.Add(a, v(u(c))+32))
	aO = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
u:
	aP = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < aP {
		goto v
	}
	aQ = *I(p.Add(a, v(u(c))+16))
	aR = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
v:
	aS = *I(p.Add(a, v(u(l6))+388))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 344, 4)))
	if L == 0 {
		goto w
	}
	l = L
	x = 1
x:
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 8)))
	if bd&f == 0 {
		O = x
		goto y
	}
	if x&1 != 0 {
		goto z
	}
	aT = *I(p.Add(a, v(u(l0))+v(k[34])))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 244, 4)))
	aV = 44
	*B(p.Add(a, v(u(c))+32)) = b(aV)
	aW = Fn9639(m, aU+56, c+32, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
z:
	N = *I(p.Add(a, v(u(l))+20))
	aY = *I(p.Add(a, v(u(l0))+v(k[34])))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 244, 4)))
	a0 = Fn9478(m, N)
	a = m.M
	a1 = Fn9639(m, aZ+56, N, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	O = 0
y:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 212, 4)))
	if P != 0 {
		l = P
		x = O
		goto x
	}
w:
	a3 = *I(p.Add(a, v(u(l0))+v(k[34])))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 244, 4)))
	a5 = Fn9639(m, a4+56, 1555689, 2)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
c:
	m.G0 = c + 128
	return
a:
	return
f:
	*J(p.Add(a, v(u(c))+56)) = Q
	f = z
	goto d
b:
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = ad
	*J(p.Add(a, v(u(c))+32)) = ad
	bf = Fn19052(m, l0, l1, c+32)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*D(p.Add(a, v(u(c))+72)) = bf
	goto m
k:
	if g != r {
		goto b
	}
	s = g
	goto l
n:
	G = aw
	goto o
e:
	aI = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < aJ {
		goto A
	}
	aK = *I(p.Add(a, v(u(c))+16))
	aL = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
t:
	aE = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < aF {
		goto B
	}
	aG = *I(p.Add(a, v(u(c))+32))
	aH = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
B:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto e
p:
	H = az
	goto q
r:
	K = aB
	goto s
}
func Fn26451(m *base.Module, l0 int32) {
	a := m.M
	var at, d, z, f, H, au, av, T, aw, ax, ay, az, A, W, n, x i
	var aA, X, aB, aC, aD, aE, o, aF, Y, aG, aH, aI, aJ, aK, aL, aM i
	var aN, aO, aP, Z, aQ, C, aR, aS, aT, aU, aV, aa, ab, ac, D, h i
	var q, r, aW, aX, aY, aZ, a0, a1, g, s, E, a2, K, L, a3, a4 i
	var t, a5, a6, a7, a8, a9, ba, bb, ad, bc, ae, bd, F, be, af, N i
	var O, bf, ag, bg, G, P, c, bh, w, bi, ah, ai, bj, aj, ak, bk i
	var al, bl, bm, am, bn, bo, bp, bq, br, an, bs, bt, bu, Q, bv, bw i
	var bx, by, l, bz, bA, ao, y, ap, aq, bB, bC i
	var bD, ar, bE, bF, bG, e, as, R j
	_, _, _, _ = aC, aS, aV, bE
	at = m.G0
	d = at - 48
	m.G0 = d
	z = l0 + 3304
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	H = Fn24145(m, z, f+1052)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if H == 0 {
		goto e
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 593, 1))))
	if av != 1 {
		goto j
	}
	T = 0
	Fn52178(m, 1444, T, T)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	m.G0 = d + 48
	return
e:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1068, 1))))
	if az != 1 {
		goto k
	}
	A = *I(p.Add(a, v(u(f))+228))
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 1))) = b(W)
	*I(p.Add(a, v(u(d))+40)) = W
	*I(p.Add(a, v(u(d))+36)) = 15060140
	*J(p.Add(a, v(u(d))+28)) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 1752, 4)))
	x = A + 3128
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if aA&15 != 0 {
		goto l
	}
	X = 0
	aB = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, x, i(4), 4))), base.Ui32(X), base.Ui32(i(10))))
	if aB == X {
		goto m
	}
l:
	aC = Fn9547(m, x, 0)
	a = m.M
m:
	aD = *I(p.Add(a, v(u(f))+1060))
	aE = *I(p.Add(a, v(u(f))+1064))
	o = Fn9782(m, d+16, aD, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	Y = Fn26452(m, A+1264, o)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto n
	}
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aN {
		goto o
	}
	aO = *I(p.Add(a, u(o)))
	aP = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, aO, aP&2147483647)
	a = m.M
o:
	if Y == 0 {
		goto f
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 20, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if aQ == 0 {
		goto f
	}
	C = Fn12281(m, Z, d+16, d+28, 31)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	aS = Fn9550(m, x)
	a = m.M
	if C == 0 {
		goto g
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	aU = *I(p.Add(a, v(u(C))+4))
	D = aT
	h = aU
	q = C
p:
	r = 0
	if n == r {
		g = h
		s = r
		goto d
	}
	if n == 15060140 {
		g = h
		s = r
		goto d
	}
	if D == n {
		g = h
		s = r
		goto d
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	aY = Fn9471(m, aW, aX)
	a = m.M
	if aY == 0 {
		g = h
		s = r
		goto d
	}
	if D != 15060140 {
		goto q
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 84, 4)))
	a0 = base.I32_rem_u_s(h, aZ)
	if a0 == 0 {
		g = h
		s = r
		goto d
	}
q:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 88, 4)))
	g = a1 * h
	s = 1
d:
	E = *I(p.Add(a, v(u(A))+12))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	K = *I(p.Add(a, v(u(E))+4))
	L = g&-8 + 8
	if u(a2-K) < u(L) {
		goto r
	}
	*I(p.Add(a, v(u(E))+4)) = K + L
	t = K
s:
	if t == 0 {
		goto g
	}
	if s == 0 {
		goto t
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	a8 = Fn65624(m, t, g, n, a5, a6, a7, d+16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	F = a8
h:
	be = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t+F)), 0, 1))) = b(be)
	N = t
	O = F
u:
	bf = i(*B(p.Add(a, v(u(d))+44)))
	if bf != 1 {
		G = N
		P = O
		goto i
	}
	ag = 0
	*I(p.Add(a, v(u(d))+40)) = ag
	*B(p.Add(a, v(u(d))+44)) = b(ag)
	bg = *I(p.Add(a, v(u(d))+28))
	Fn9058(m, bg)
	a = m.M
	G = N
	P = O
i:
	if G == 0 {
		goto b
	}
	c = Fn9012(m, 652)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	w = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 8))) = e
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6192, 4)))
	ah = 1
	ai = bi + ah
	*I(p.Add(a, v(u(l0))+v(k[35]))) = ai
	*B(p.Add(a, v(u(c))+16)) = b(w)
	*I(p.Add(a, v(u(c))+8)) = w
	*I(p.Add(a, v(u(c))+4)) = 9761244
	*I(p.Add(a, u(c))) = 10809764
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 595, 1))) = b(ah)
	*I(p.Add(a, v(u(c))+12)) = c + 612
	*I(p.Add(a, v(u(c))+556)) = ai
	*J(p.Add(a, v(u(c))+560)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 1))) = b(w)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+587)), 0, 8))) = e
	*J(p.Add(a, v(u(c))+580)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 596, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+604)), 0, 8))) = e
	bj = *I(p.Add(a, base.MemoryEA(m, 0, 17901704, 4)))
	aj = *I(p.Add(a, v(u(l0))+1620))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4))) = aj
	*I(p.Add(a, v(u(c))+624)) = aj
	ak = 18399584
	*I(p.Add(a, v(u(c))+620)) = ak
	*I(p.Add(a, v(u(c))+616)) = ak
	*I(p.Add(a, v(u(c))+612)) = w
	*B(p.Add(a, base.MemoryEA(m, v(u(c+640)), 0, 1))) = b(w)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 632, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 648, 4))) = bj
	*I(p.Add(a, v(u(c))+644)) = 4192
	*B(p.Add(a, v(u(c))+44)) = b(w)
	bk = 1
	*B(p.Add(a, v(u(c))+592)) = b(bk)
	al = *I(p.Add(a, v(u(f))+1056))
	*I(p.Add(a, v(u(c))+600)) = al
	bl = *I(p.Add(a, v(u(c))+12))
	bm = *I(p.Add(a, v(u(f))+1052))
	am = Fn52157(m, bl, bm, al)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+596)) = am
	if am != 0 {
		goto v
	}
	bo = Fn26453(m, c)
	a = m.M
	bp = m.ExcPending
	if bp == 0 {
		Fn9018(m, bo, 652)
		a = m.M
		goto b
	}
a:
	return
j:
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2352, 8)))
	ar = 1
	*J(p.Add(a, v(u(l0))+2352)) = bD + ar
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6208, 4)))
	bE = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, ax&63*1680, i(17711232), 8))), base.Ui64(ar)))
	Fn24149(m, z, H)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto e
g:
	af = 0
	N = af
	O = af
	goto u
t:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if ae == 0 {
		F = g
		goto h
	}
	bd = *I(p.Add(a, u(q)))
	base.MemoryCopy(m, t, bd, ae)
	F = g
	goto h
c:
	ba = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 1))))
	if bb != 1 {
		goto w
	}
	ad = 0
	*I(p.Add(a, v(u(d))+40)) = ad
	*B(p.Add(a, v(u(d))+44)) = b(ad)
	bc = *I(p.Add(a, v(u(d))+28))
	Fn9058(m, bc)
	a = m.M
w:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bG)
		m.ExcPending = 1
	}
	goto a
k:
	aL = *I(p.Add(a, v(u(f))+1064))
	aM = *I(p.Add(a, v(u(f))+1060))
	G = aM
	P = aL
	goto i
n:
	aH = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aI {
		goto x
	}
	aJ = *I(p.Add(a, u(o)))
	aK = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(bF)
		m.ExcPending = 1
	}
	goto c
f:
	aV = Fn9550(m, x)
	a = m.M
	aa = 0
	*B(p.Add(a, v(u(d))+44)) = b(aa)
	*I(p.Add(a, v(u(d))+40)) = aa
	ab = 4
	*I(p.Add(a, v(u(d))+32)) = ab
	*I(p.Add(a, v(u(d))+28)) = 878768
	ac = 15078284
	*I(p.Add(a, v(u(d))+36)) = ac
	D = ac
	h = ab
	q = d + 28
	goto p
r:
	a3 = Fn52150(m, E, L)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto c
	}
	t = a3
	goto s
v:
	bq = Fn24140(m, z, c)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		goto b
	}
	an = 0
	*I(p.Add(a, v(u(c))+572)) = an
	bs = Fn26443(m, c, l0, G, P, an)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		goto y
	}
	Fn24149(m, z, c)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
y:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9020, 4)))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 1))))
	if bv != 1 {
		goto z
	}
	as = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = as
	bw = *I(p.Add(a, u(Q)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 24, 4)))
	*J(p.Add(a, u(d))) = as
	m.T0[bx].(func(*base.Module, i, i, i))(m, Q, l0, d)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
z:
	R = 0
	*J(p.Add(a, v(u(l0))+v(k[32]))) = R
	l = *I(p.Add(a, v(u(l0))+v(k[26])))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 72, 4)))
	if u(bz+-3) < 2 {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 616, 8))) = R
	*J(p.Add(a, v(u(l))+608)) = R
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 628, 4)))
	*I(p.Add(a, v(u(l))+624)) = bA
	ao = l + 76
	y = 0
B:
	ap = ao + y
	if y == 511 {
		goto C
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+i(k[36]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))) = b(aq)
	if aq != 0 {
		y = y + 1
		goto B
	}
D:
	bC = Fn9478(m, ao)
	a = m.M
	*I(p.Add(a, v(u(l))+72)) = 1
	*I(p.Add(a, v(u(l))+588)) = bC
A:
	goto b
C:
	bB = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))) = b(bB)
	goto D
}
func Fn26622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, W, X, e, h, Y, n, B, Z, aa, C, D, k, ab, E, F i
	var G, ac, ad, o, ae, H, q, af, J, r, ag, K, L, l, ah, N i
	var ai, aj, O, s, ak, P, t, al, Q, w, am, R, x, an, S, y i
	var ao, T, z, ap, U, A, aq, V, d, c, ar, as, at, b, au, av i
	var aw, ax, ay, az, aA, g i
	var aB j
	f = 0
	W = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = f
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if 98 < e {
		goto f
	}
	switch e + -57 {
	case 0:
		goto g
	case 1, 3, 4:
		g = f
		goto c
	case 2:
		goto h
	case 5:
		goto i
	default:
	}
	switch e + -31 {
	case 0:
		goto j
	case 1, 2:
		g = f
		goto c
	case 3:
		goto k
	default:
	}
	if e != 84 {
		g = f
		goto c
	}
	q = Fn9012(m, 12)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		b = 0
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = l1
	*I(p.Add(a, v(u(q))+4)) = l0
	J = 10810916
	*I(p.Add(a, u(q))) = J
	d = J
	c = q
b:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	as = m.T0[ar].(func(*base.Module, i, i) i)(m, c, l3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		b = c
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	m.T0[az].(func(*base.Module, i))(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto e
	}
	g = as
c:
	return g
a:
	au = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = W
	if b == 0 {
		goto l
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	m.T0[aw].(func(*base.Module, i))(m, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto e
	}
l:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
e:
	return 0
d:
	d = F
	c = k
	goto b
m:
	if e != 153 {
		g = f
		goto c
	}
	A = Fn9012(m, 12)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		b = 0
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4))) = l1
	*I(p.Add(a, v(u(A))+4)) = l0
	V = 10811196
	*I(p.Add(a, u(A))) = V
	d = V
	c = A
	goto b
h:
	z = Fn9012(m, 12)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		b = 0
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4))) = l1
	*I(p.Add(a, v(u(z))+4)) = l0
	U = 10811216
	*I(p.Add(a, u(z))) = U
	d = U
	c = z
	goto b
n:
	if e != 99 {
		g = f
		goto c
	}
	y = Fn9012(m, 12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		b = 0
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4))) = l1
	*I(p.Add(a, v(u(y))+4)) = l0
	T = 10811176
	*I(p.Add(a, u(y))) = T
	d = T
	c = y
	goto b
o:
	x = Fn9012(m, 12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		b = 0
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4))) = l1
	*I(p.Add(a, v(u(x))+4)) = l0
	S = 10811156
	*I(p.Add(a, u(x))) = S
	d = S
	c = x
	goto b
p:
	w = Fn9012(m, 12)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		b = 0
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4))) = l1
	*I(p.Add(a, v(u(w))+4)) = l0
	R = 10811136
	*I(p.Add(a, u(w))) = R
	d = R
	c = w
	goto b
g:
	t = Fn9012(m, 12)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		b = 0
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4))) = l1
	*I(p.Add(a, v(u(t))+4)) = l0
	Q = 10811116
	*I(p.Add(a, u(t))) = Q
	d = Q
	c = t
	goto b
i:
	s = Fn9012(m, 12)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		b = 0
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = l1
	*I(p.Add(a, v(u(s))+4)) = l0
	P = 10811096
	*I(p.Add(a, u(s))) = P
	d = P
	c = s
	goto b
q:
	L = 0
	l = Fn9012(m, 16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		b = L
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = l1
	*I(p.Add(a, v(u(l))+4)) = l0
	N = 10810996
	*I(p.Add(a, u(l))) = N
	if l2 != 0 {
		goto r
	}
	O = 0
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = O
	d = N
	c = l
	goto b
t:
	r = Fn9012(m, 12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		b = 0
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = l1
	*I(p.Add(a, v(u(r))+4)) = l0
	K = 10810956
	*I(p.Add(a, u(r))) = K
	d = K
	c = r
	goto b
j:
	o = Fn9012(m, 12)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		b = 0
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = l1
	*I(p.Add(a, v(u(o))+4)) = l0
	H = 10811036
	*I(p.Add(a, u(o))) = H
	d = H
	c = o
	goto b
u:
	D = 0
	k = Fn9012(m, 16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		b = D
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4))) = l1
	*I(p.Add(a, v(u(k))+4)) = l0
	E = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = E
	F = 10811056
	*I(p.Add(a, u(k))) = F
	if l2 == E {
		goto d
	}
	G = Fn8999(m, l2, 9968128, 9971256, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		b = D
		goto a
	}
	if G == 0 {
		goto d
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	*I(p.Add(a, v(u(k))+12)) = ad
	goto d
k:
	h = Fn9012(m, 16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		b = 0
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = l1
	*I(p.Add(a, v(u(h))+4)) = l0
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = n
	B = 10811076
	*I(p.Add(a, u(h))) = B
	if l2 == n {
		C = n
		goto v
	}
	Z = Fn8999(m, l2, 9968128, 9960452, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		b = n
		goto a
	}
	C = Z
v:
	*I(p.Add(a, v(u(h))+12)) = C
	d = B
	c = h
	goto b
f:
	if 133 < e {
		goto w
	}
	switch e + -119 {
	case 0:
		goto p
	case 1:
		g = f
		goto c
	case 2:
		goto o
	default:
		goto n
	}
w:
	switch e + -134 {
	case 0:
		goto t
	case 1, 3:
		g = f
		goto c
	case 2:
		goto q
	case 4:
		goto u
	default:
		goto m
	}
r:
	ai = Fn8999(m, l2, 9968128, 9971208, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		b = L
		goto a
	}
	O = ai
	goto s
}
func Fn26756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, c, l, d, ak, al, g, z, r, f, A, s, n, am, C, D i
	var t, an, E, ao, ap, F, G, aq, ar, H, as, at, o, e, K, w i
	var L, au, N, O, av, aw, q, ax, x, ay, az, aA, h, aB, aC, aD i
	var k, aE, aF, aG, aH, aI, aJ, aK, aL, P, Q, R, aM, T, aN, y i
	var aO, aP, U, V, W, aQ, aR, X, Y, Z, aa, ab, aS, aT, aU, ac i
	var aV, ad, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, ae, a6, a7, a8 i
	var af i
	var ag, a9, ba, bb, ah, ai, bc j
	_, _ = aW, aZ
	aj = m.G0
	c = aj - 48
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = l + l1*88
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 116, 4)))
	if al&-2 == 2 {
		goto c
	}
	g = 0
	if l1 < g {
		t = g
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	r = l + 12
	f = 0
l:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l+f*88)), 8, 4)))
	if A == 0 {
		goto b
	}
	if u(z) <= u(f) {
		goto b
	}
	s = r
	n = f
m:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if am == A {
		goto n
	}
	C = n + 1
	if z != C {
		s = s + 88
		n = C
		goto m
	}
b:
	if f != l1 {
		r = r + 88
		f = f + 1
		goto l
	}
	t = 0
e:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	E = l0 + an
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 526, 1))))
	ap = ao | 5
	*B(p.Add(a, v(u(E))+526)) = b(ap)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if F == 0 {
		o = g
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if G == 0 {
		o = g
		goto d
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 524, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 112, 4)))
	if H == 0 {
		o = g
		goto d
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 120, 4)))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 56, 1))))
	o = base.B2i32(at != 0)
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 560, 4)))
	K = *I(p.Add(a, v(u(l0))+556))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	L = K + w<<3
	au = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if au == 0 {
		goto f
	}
	if e == w {
		goto f
	}
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	N = base.I32_wrap_i64(ag)
	if N == 0 {
		goto g
	}
	O = base.I32_wrap_i64(j(v(ag)>>30)) & -4
	if O == 0 {
		goto g
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	base.MemoryCopy(m, av, N, O)
g:
	*I(p.Add(a, v(u(l0))+560)) = w
f:
	aw = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 12, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	x = *I(p.Add(a, v(u(q))+4))
	if u(ax-x) < 232 {
		goto o
	}
	*I(p.Add(a, v(u(q))+4)) = x + 232
	h = x
p:
	if h != 0 {
		goto q
	}
	*I(p.Add(a, v(u(d))+52)) = 0
	y = d + 52
h:
	aO = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(d))+56)) = aO
	aP = *I(p.Add(a, v(u(l0))+560))
	if aP == e {
		Y = h
		goto r
	}
	U = *I(p.Add(a, v(u(l0))+556))
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(U+e<<3)), 0, 8)))
	V = base.I32_wrap_i64(ai)
	if V == 0 {
		X = h
		goto s
	}
	W = base.I32_wrap_i64(j(v(ai)>>30)) & -4
	if W == 0 {
		goto t
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	base.MemoryCopy(m, aQ, V, W)
t:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	X = aR
s:
	*I(p.Add(a, v(u(l0))+560)) = e
	Y = X
r:
	if Y != 0 {
		goto u
	}
	af = 1
v:
	m.G0 = c + 48
	return af
c:
	af = 0
	goto v
n:
	if n == -3 {
		goto b
	}
	D = 1
	if l1 < n+D {
		t = D
		goto e
	}
	goto b
o:
	ay = Fn52150(m, q, 232)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		h = ay
		goto p
	}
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
a:
	return 0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 1
	aB = *I(p.Add(a, u(d)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = aC
	*I(p.Add(a, v(u(c))+24)) = c + 8
	aD = *I(p.Add(a, v(u(l0))+4))
	a9 = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = a9
	k = Fn25129(m, c+32, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto i
	}
	aF = *I(p.Add(a, u(l2)))
	aG = Fn14583(m, h, aD, k, o, aF, -1, 0, t, l3)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto w
	}
	*I(p.Add(a, v(u(d))+52)) = aG
	T = d + 52
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if aN == 0 {
		y = T
		goto h
	}
	*I(p.Add(a, v(u(k))+8)) = 0
	y = T
	goto h
i:
	aK = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 560, 4)))
	if aL == e {
		goto x
	}
	P = *I(p.Add(a, v(u(l0))+556))
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(P+e<<3)), 0, 8)))
	Q = base.I32_wrap_i64(ah)
	if Q == 0 {
		goto j
	}
	R = base.I32_wrap_i64(j(v(ah)>>30)) & -4
	if R == 0 {
		goto j
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	base.MemoryCopy(m, aM, Q, R)
j:
	*I(p.Add(a, v(u(l0))+560)) = e
x:
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto a
w:
	aI = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if aJ == 0 {
		goto y
	}
	*I(p.Add(a, v(u(k))+8)) = 0
y:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto i
u:
	Z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	aa = *I(p.Add(a, v(u(l0))+4))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 6936, 4)))
	if ab == Z {
		goto k
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if aS == 0 {
		goto k
	}
	Fn20658(m, c+8, aa+6936, 1, 66781, 128)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
k:
	aU = *I(p.Add(a, u(d)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 8, 4)))
	if ac != 0 {
		goto z
	}
	ad = 9359917
A:
	aW = Fn14572(m, c+8, 414268, ad)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto B
	}
	a1 = i(*B(p.Add(a, v(u(c))+8)))
	if a1&1 == 0 {
		goto c
	}
	a2 = *I(p.Add(a, v(u(c))+12))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	a4 = i(*B(p.Add(a, v(u(c))+10)))
	a5 = i(*B(p.Add(a, v(u(c))+9)))
	if a5 != 0 {
		goto C
	}
	ae = 2
D:
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(ae)), 10214465, 1))))
	Fn20663(m, a2, a3, a4, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto E
	}
	goto c
z:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 232, 4)))
	ad = aV
	goto A
B:
	aY = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aZ = Fn10058(m, c+8)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
E:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ae = 3
	goto D
}
func Fn27010(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, ad, c, C, ae, d, h, af, ag, ah, D, E, ai, k, aj, ak i
	var q, al, am, r, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var az, aA, aB, aC, aD, aE, s, aF, aG, aH, aI, aJ, F, aK, e, aL i
	var aM, t, aN, aO, G, f, H, aP, w, K, aQ, aR, L, aS, aT, x i
	var aU, aV, aW, N, aX, aY, aZ, a0, l, O, a1, P, Q, n, a2, a3 i
	var R, a4, y, T, V, a5, W, z, X, g, a6, a7, a8, a9, ba, Y i
	var Z, bb, aa, A, ab i
	var ac, bc, bd, be, bf, bg, bh j
	_, _, _, _, _ = aD, aZ, a1, a2, a8
	o = 0
	ad = m.G0
	c = ad - 128
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c+116)), 0, 1))) = b(o)
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 8))) = ac
	*J(p.Add(a, v(u(c))+100)) = 35184372097024
	C = 18399584
	*I(p.Add(a, v(u(c))+96)) = C
	*I(p.Add(a, v(u(c))+92)) = C
	*I(p.Add(a, v(u(c))+88)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = 4192
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 17901712, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = ae
	*J(p.Add(a, v(u(c))+80)) = ac
	d = l1
	h = o
j:
	if d == 0 {
		goto k
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 536, 4)))
	if af == 2 {
		goto b
	}
	ag = *I(p.Add(a, v(u(d))+172))
	if ag != 0 {
		goto b
	}
	ah = *I(p.Add(a, v(u(d))+156))
	if ah != 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(d))+100))
	if D == 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if E == 0 {
		goto b
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 332, 4)))
	if ai != 0 {
		R = h
		goto g
	}
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, v(u(c))+32)) = k
	base.MemoryFill(m, c+36, i(0), i(40))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 184, 4)))
	*I(p.Add(a, v(u(c))+76)) = aj
	*I(p.Add(a, v(u(k))+184)) = c + 32
	*I(p.Add(a, v(u(c))+28)) = 0
	ak = *I(p.Add(a, v(u(d))+12))
	q = Fn11138(m, c+16, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	am = *I(p.Add(a, v(u(d))+16))
	r = Fn11138(m, c+4, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto h
	}
	ao = Fn46839(m, k, q, r, c+28)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto l
	}
	az = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < az {
		goto m
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9058(m, aA)
	a = m.M
m:
	aB = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < aB {
		goto n
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9058(m, aC)
	a = m.M
n:
	if ao == 0 {
		goto o
	}
	aD = Fn46843(m, c+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		g = h
		goto a
	}
	y = 1
i:
	T = *I(p.Add(a, v(u(c))+88))
	if T == 0 {
		goto p
	}
	V = 0
	*I(p.Add(a, v(u(c))+88)) = V
	a5 = *I(p.Add(a, v(u(c))+104))
	*I(p.Add(a, v(u(c))+100)) = a5
	*I(p.Add(a, v(u(c))+112)) = V
	W = 18399584
	*I(p.Add(a, v(u(c))+96)) = W
	*I(p.Add(a, v(u(c))+92)) = W
	z = T
q:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Fn9058(m, z)
	a = m.M
	if X != 0 {
		z = X
		goto q
	}
p:
	m.G0 = c + 128
	return y
d:
	ba = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	if Y == 0 {
		goto r
	}
	Z = 0
	*I(p.Add(a, v(u(c))+88)) = Z
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	*I(p.Add(a, v(u(c))+100)) = bb
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = Z
	aa = 18399584
	*I(p.Add(a, v(u(c))+96)) = aa
	*I(p.Add(a, v(u(c))+92)) = aa
	A = Y
s:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn9058(m, A)
	a = m.M
	if ab != 0 {
		A = ab
		goto s
	}
r:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
c:
	a7 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a8 = Fn46843(m, c+32)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto d
	}
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto d
a:
	a6 = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = g
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto c
e:
	y = 0
	goto i
g:
	a4 = *I(p.Add(a, u(d)))
	d = a4
	h = R
	goto j
k:
	aw = *I(p.Add(a, v(u(c))+84))
	if aw == 0 {
		goto e
	}
	be = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4))))
	ax = Fn15020(m, l0+776, c+80, be)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto d
	}
	if ax != 0 {
		y = 1
		goto i
	}
	goto e
h:
	at = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < au {
		goto t
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9058(m, av)
	a = m.M
t:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto c
l:
	aq = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < ar {
		goto u
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9058(m, as)
	a = m.M
u:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto h
o:
	s = *I(p.Add(a, v(u(c))+28))
	if s == 0 {
		n = h
		goto f
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 92, 4)))
	aH = m.T0[aG].(func(*base.Module, i) i)(m, s)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	if aH != 1 {
		n = h
		goto f
	}
	aJ = *I(p.Add(a, v(u(c))+28))
	F = Fn8999(m, aJ, 10282704, 10282752, -1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		g = h
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = c + 88
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 404, 4)))
	t = m.T0[aM].(func(*base.Module, i) i)(m, F)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		g = e
		goto a
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	G = *I(p.Add(a, u(t)))
	f = G
	H = G
v:
	if H == aO {
		goto w
	}
	aP = *I(p.Add(a, v(u(d))+12))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if w != 0 {
		goto x
	}
	K = 0
y:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+-48)), 0, 4)))
	L = K + aR
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 20, 4)))
	x = m.T0[aT].(func(*base.Module, i) i)(m, L)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		g = e
		goto a
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if aW < 0 {
		goto z
	}
	N = x
A:
	aX = Fn27012(m, l0, aP, N, c+80)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		g = e
		goto a
	}
	if aX == 0 {
		goto B
	}
	*I(p.Add(a, v(u(l0))+12)) = e
	aZ = Fn46843(m, c+32)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		g = e
		goto a
	}
	goto e
f:
	a2 = Fn46843(m, c+32)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		g = n
		goto a
	}
	R = n
	goto g
w:
	*I(p.Add(a, v(u(l0))+12)) = e
	n = e
	goto f
x:
	K = w + 32
	goto y
z:
	N = aV
	goto A
B:
	l = *I(p.Add(a, v(u(t))+4))
	O = f + 4
	a1 = base.B2i32(f == l)
	if f == l {
		goto C
	}
	P = O
D:
	if f == l {
		goto E
	}
	Q = O
F:
	f = Q
	H = P
	goto v
C:
	P = l
	goto D
E:
	Q = f
	goto F
}
func Fn28953(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, c, o, X, Y, Z, aa, ab, ac, ad, ae, af, ag, d, ah, ai i
	var E, aj, ak, al, am, an, ao, ap, q, aq, ar, as, at, au, av, aw i
	var ax, F, h, f, ay, r, az, aA, aB, aC, aD, aE, aF, aG, aH, aI i
	var aJ, G, aK, aL, aM, H, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW i
	var K, aX, L, aY, aZ, a0, a1, s, a2, a3, a4, a5, a6, N, O, P i
	var t, e, w, x, y, z, A, a7, a8, a9, ba, g, Q, k, l, n i
	var B, bb, R, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, C, D i
	var bn, bo, bp, S, T, U, V, b i
	var bq, br, bs, bt, bu j
	W = m.G0
	c = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		b = c
		goto b
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	default:
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aS = *I(p.Add(a, u(l0)))
	aT = Fn28878(m, l2, aR, aS)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aW = *I(p.Add(a, v(u(l0))+4))
	K = Fn28878(m, l2, aV, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aT != 0 {
		goto i
	}
	if K == 0 {
		goto c
	}
	L = *I(p.Add(a, v(u(l0))+8))
	aY = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = aY
	*I(p.Add(a, v(u(l0))+4)) = L
	aZ = *I(p.Add(a, u(l0)))
	a0 = Fn28878(m, l2, L, aZ)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto c
	}
	bs = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bs, j(32))
c:
	N = l0 + 12
	if N == l1 {
		b = c
		goto b
	}
	O = 0
	t = l0 + 8
	w = N
	y = O
	A = O
	P = t
	e = w
	x = y
	z = A
j:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	a9 = Fn28878(m, l2, a7, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		T = z
		goto d
	}
	g = *I(p.Add(a, u(e)))
	Q = 0
	*I(p.Add(a, u(e))) = Q
	k = x
	l = Q
k:
	n = l0 + k
	B = n + 8
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+12)), 0, 4))) = bb
	R = 0
	*I(p.Add(a, u(B))) = R
	if l == R {
		goto l
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 4, 4)))
	m.T0[bd].(func(*base.Module, i))(m, l)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
l:
	if k != -8 {
		goto m
	}
	C = l0
n:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, u(C))) = g
	if D == 0 {
		goto o
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 4, 4)))
	m.T0[bo].(func(*base.Module, i))(m, D)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
o:
	S = z + 1
	if S != 8 {
		T = S
		goto d
	}
	return base.B2i32(e+4 == l1)
b:
	return b
h:
	F = l0 + 4
	h = l0 + 8
	f = l0 + 12
	Fn28952(m, l0, F, h, f, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	r = l1 + -4
	az = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aB = Fn28878(m, l2, az, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		b = c
		goto b
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aE = *I(p.Add(a, u(r)))
	*I(p.Add(a, u(f))) = aE
	*I(p.Add(a, u(r))) = aD
	aF = *I(p.Add(a, u(f)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aH = Fn28878(m, l2, aF, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		b = c
		goto b
	}
	aJ = *I(p.Add(a, u(h)))
	G = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(h))) = G
	*I(p.Add(a, u(f))) = aJ
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aL = Fn28878(m, l2, G, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		b = c
		goto b
	}
	H = *I(p.Add(a, v(u(l0))+8))
	aN = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = aN
	*I(p.Add(a, v(u(l0))+4)) = H
	aO = *I(p.Add(a, u(l0)))
	aP = Fn28878(m, l2, H, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		b = c
		goto b
	}
	br = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(br, j(32))
	return 1
g:
	Fn28952(m, l0, l0+4, l0+8, l1+-4, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	return 1
f:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ae = *I(p.Add(a, u(l0)))
	af = Fn28878(m, l2, ad, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = l1 + -4
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ai = *I(p.Add(a, v(u(l0))+4))
	E = Fn28878(m, l2, ah, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if af != 0 {
		goto p
	}
	if E == 0 {
		b = c
		goto b
	}
	ak = *I(p.Add(a, v(u(l0))+4))
	al = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = al
	*I(p.Add(a, u(d))) = ak
	am = *I(p.Add(a, v(u(l0))+4))
	an = *I(p.Add(a, u(l0)))
	ao = Fn28878(m, l2, am, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		b = c
		goto b
	}
	bq = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bq, j(32))
	return 1
e:
	o = l1 + -4
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Z = Fn28878(m, l2, X, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		b = c
		goto b
	}
	ab = *I(p.Add(a, u(l0)))
	ac = *I(p.Add(a, u(o)))
	*I(p.Add(a, u(l0))) = ac
	*I(p.Add(a, u(o))) = ab
	return 1
a:
	return 0
p:
	q = *I(p.Add(a, u(l0)))
	if E != 0 {
		aq = *I(p.Add(a, u(d)))
		*I(p.Add(a, u(l0))) = aq
		*I(p.Add(a, u(d))) = q
		return 1
	}
	ar = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = q
	*I(p.Add(a, u(l0))) = ar
	as = *I(p.Add(a, u(d)))
	at = Fn28878(m, l2, as, q)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		b = c
		goto b
	}
	av = *I(p.Add(a, v(u(l0))+4))
	aw = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = aw
	*I(p.Add(a, u(d))) = av
	return 1
i:
	s = *I(p.Add(a, u(l0)))
	if K != 0 {
		a2 = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = s
		*I(p.Add(a, u(l0))) = a2
		goto c
	}
	a3 = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = s
	*I(p.Add(a, u(l0))) = a3
	a4 = *I(p.Add(a, v(u(l0))+8))
	a5 = Fn28878(m, l2, a4, s)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		goto c
	}
	bt = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, v(u(l0))+4)) = base.I64_rotl(bt, j(32))
	goto c
q:
	b = 1
	goto b
d:
	U = 4
	V = e + U
	if V != l1 {
		t = e
		w = V
		y = x + U
		A = T
		P = t
		e = w
		x = y
		z = A
		goto j
	}
	goto q
m:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 4)))
	bg = Fn28878(m, l2, g, bf)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto r
	}
	if bg == 0 {
		C = B
		goto n
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4)))
	k = k + -4
	l = bm
	goto k
r:
	bi = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = W
	if g == 0 {
		goto s
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 4, 4)))
	m.T0[bk].(func(*base.Module, i))(m, g)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
s:
	{
		m.ExcTag = u(bi)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
	goto a
}
func Fn41633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var al, c, D, am, r, an, ao, ap, aq, ar, E, as, at, F, au, s i
	var av, aw, ax, ay, az, G, H, t, K, aA, aB, L, aC, N, aD, aE i
	var w, aF, O, P, aG, k, aH, aI, Q, aJ, aK, x, aL, aM, aN, aO i
	var aP, aQ, aR, aS, R, S, e, T, U, V, aT, aU, W, X, Y, aV i
	var aW, Z, aa, aX, aY, ab, aZ, l, a0, ac, g, a1, y, z, a2, ad i
	var f, a3, a4, a5, a6, a7, a8, ae, a9, ba, bb, bc, bd, be, bf, bg i
	var n, bh, bi, af, bj, bk, bl, ag, ah, bm, bn, bo, bp, bq, br, bs i
	var bt, bu, ai, bv, bw, d, bx, by, bz, o, h, q, A, bA, aj, ak i
	var C, bB, bC, bD, bE, bF, bG, bH i
	var bI, bJ, bK j
	_, _ = bE, bG
	al = m.G0
	c = al - 64
	m.G0 = c
	D = l1 + l3*104
	am = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 136, 4)))
	if am != 0 {
		goto b
	}
	r = D + 40
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 68, 1))))
	if an != 1 {
		goto b
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 100, 1))))
	if ao != 0 {
		goto b
	}
	ap = *I(p.Add(a, u(r)))
	switch ap + -1 {
	case 0, 3:
		goto m
	default:
	}
b:
	m.G0 = c + 64
	return
m:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 10843264
	*I(p.Add(a, u(c))) = 10843180
	aq = 0
	*I(p.Add(a, v(u(c))+12)) = aq
	ar = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(c))+16)) = ar
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	F = at + l2
	au = *I(p.Add(a, base.MemoryEA(m, v(u(as+i(u(F)>>2)&1073741820)), 0, 4)))
	s = au + F&15*248
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	Fn31618(m, c, s, av, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = l2
	*I(p.Add(a, v(u(c))+24)) = l3
	ay = Fn41675(m, l0, l2, l3, c+36, c+24, c, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto c
	}
	G = s + l3*104 + 40
	H = *I(p.Add(a, v(u(c))+36))
	if H == l2 {
		x = G
		goto g
	}
	t = *I(p.Add(a, v(u(l0))+36))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4)))
	if K < 1 {
		goto d
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	L = aB + H
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aA+i(u(L)>>2)&1073741820)), 0, 4)))
	N = aC + L&15*248
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 32, 4)))
	if aD != K {
		goto d
	}
	aE = *I(p.Add(a, v(u(c))+24))
	w = N + aE*104
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 100, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 104, 4)))
	if O == -1 {
		goto n
	}
	P = O
o:
	if P != l2 {
		goto d
	}
	x = w + 40
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 96, 4))) = 3
	aL = *I(p.Add(a, v(u(l0))+48))
	aM = *I(p.Add(a, v(u(l0))+52))
	Fn31614(m, c, aL, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, u(c)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 44, 4)))
	aQ = m.T0[aP].(func(*base.Module, i) i)(m, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if u(aQ) < 4 {
		goto e
	}
	Fn31615(m, l4, c)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+40))
	S = c + 56
	e = *I(p.Add(a, v(u(l0))+8))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	V = T + i(u(U)>>2)&1073741820
	aT = *I(p.Add(a, v(u(e))+8))
	if aT != T {
		goto p
	}
	W = 0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4))) = W
	*I(p.Add(a, u(S))) = V
	X = c + 48
	Y = *I(p.Add(a, v(u(e))+4))
	aV = *I(p.Add(a, v(u(e))+16))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	Z = aV + aW
	aa = Y + i(u(Z)>>2)&1073741820
	aX = *I(p.Add(a, v(u(e))+8))
	if aX != Y {
		goto r
	}
	ab = 0
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4))) = ab
	*I(p.Add(a, u(X))) = aa
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	l = aZ
h:
	a0 = *I(p.Add(a, v(u(c))+52))
	if l == a0 {
		goto t
	}
	ac = l + 40
	g = 0
u:
	if g != 2 {
		goto v
	}
	a1 = *I(p.Add(a, v(u(c))+60))
	y = a1 + 248
	*I(p.Add(a, v(u(c))+60)) = y
	z = *I(p.Add(a, v(u(c))+56))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if y-a2 != 3968 {
		l = y
		goto h
	}
	*I(p.Add(a, v(u(c))+56)) = z + 4
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	*I(p.Add(a, v(u(c))+60)) = ad
	l = ad
	goto h
e:
	bG = Fn30458(m, c)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto f
	}
	goto b
a:
	bD = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bE = Fn30458(m, c)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto f
	}
	{
		m.ExcTag = u(bD)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
f:
	return
c:
	bg = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))) = b(bg)
	n = *I(p.Add(a, v(u(l0))+36))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	af = bi + l2
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(af)>>2)&1073741820)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 1, 1))))
	if bl != 0 {
		goto w
	}
	ag = *I(p.Add(a, v(u(l0))+52))
	ah = *I(p.Add(a, v(u(l0))+48))
	bm = *I(p.Add(a, v(u(l0))+32))
	bn = *I(p.Add(a, v(u(l0))+28))
	bo = 1
	*B(p.Add(a, v(u(l6))+1)) = b(bo)
	Fn41676(m, bn, ah, ag)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn41676(m, bm, ah, ag)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
w:
	Fn31625(m, l4, bk)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *I(p.Add(a, u(c)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 48, 4)))
	m.T0[bt].(func(*base.Module, i))(m, c)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto f
	}
	ai = bj + af&15*248 + l3*104 + 40
	bv = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 100, 1))) = b(bv)
	*I(p.Add(a, v(u(ai))+96)) = 4
	bw = m.G0
	d = bw - 16
	m.G0 = d
	Fn31068(m, d+8, n)
	a = m.M
	Fn31069(m, d, n)
	a = m.M
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bz = *I(p.Add(a, v(u(d))+4))
	o = bx
	h = by
i:
	if h == bz {
		goto x
	}
	q = 0
y:
	if q != 208 {
		goto z
	}
	A = h + 248
	*I(p.Add(a, v(u(d))+12)) = A
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if A-bA != 3968 {
		h = A
		goto i
	}
	aj = o + 4
	*I(p.Add(a, v(u(d))+8)) = aj
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, v(u(d))+12)) = ak
	o = aj
	h = ak
	goto i
d:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	k = 0
j:
	if k == aG<<1+3 {
		goto c
	}
	aH = Fn41675(m, l0, l2, l3, c+36, c+24, c, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto c
	}
	Q = k + 1
	aJ = *I(p.Add(a, v(u(c))+36))
	if aJ != l2 {
		k = Q
		goto j
	}
	aK = *I(p.Add(a, v(u(c))+24))
	if aK != l3 {
		k = Q
		goto j
	}
	x = G
	goto g
n:
	P = aF
	goto o
p:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	W = aU + U&15*248
	goto q
r:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ab = aY + Z&15*248
	goto s
t:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, u(l5))) = bf + 1
	goto e
v:
	f = ac + g*104
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	if 2 < u(a3+-1) {
		goto k
	}
	a4 = *I(p.Add(a, v(u(f))+12))
	*I(p.Add(a, v(u(c))+44)) = a4
	bI = *J(p.Add(a, v(u(f))+4))
	*J(p.Add(a, v(u(c))+36)) = bI
	a5 = Fn31085(m, R, c+36)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))) = b(a7)
	a8 = *I(p.Add(a, u(f)))
	if a8 != 4 {
		goto A
	}
	ae = ac + (1-g)*104
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	*I(p.Add(a, v(u(c))+32)) = a9
	bJ = *J(p.Add(a, v(u(ae))+4))
	*J(p.Add(a, v(u(c))+24)) = bJ
	ba = Fn31085(m, R, c+24)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 1))) = b(bc)
A:
	bd = *I(p.Add(a, v(u(f))+96))
	if 2 < u(bd+-1) {
		goto k
	}
	be = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 101, 1))) = b(be)
k:
	g = g + 1
	goto u
x:
	m.G0 = d + 16
	goto e
z:
	C = h + q
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+140)), 0, 1))))
	if bB != 0 {
		goto l
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+141)), 0, 1))))
	if bC&1 != 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C+136)), 0, 4))) = 0
l:
	q = q + 104
	goto y
}
func Fn41722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var al, c, D, am, r, an, ao, ap, aq, ar, E, as, at, F, au, s i
	var av, aw, ax, ay, az, G, H, t, K, aA, aB, L, aC, N, aD, aE i
	var w, aF, O, P, aG, k, aH, aI, Q, aJ, aK, x, aL, aM, aN, aO i
	var aP, aQ, aR, aS, R, S, e, T, U, V, aT, aU, W, X, Y, aV i
	var aW, Z, aa, aX, aY, ab, aZ, l, a0, ac, g, a1, y, z, a2, ad i
	var f, a3, a4, a5, a6, a7, a8, ae, a9, ba, bb, bc, bd, be, bf, bg i
	var n, bh, bi, af, bj, bk, bl, ag, ah, bm, bn, bo, bp, bq, br, bs i
	var bt, bu, bv, bw, bx, ai, by, bz, d, bA, bB, bC, o, h, q, A i
	var bD, aj, ak, C, bE, bF, bG, bH i
	var bI, bJ, bK j
	_, _ = bt, bG
	al = m.G0
	c = al - 64
	m.G0 = c
	D = l1 + l3*104
	am = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 136, 4)))
	if am != 0 {
		goto b
	}
	r = D + 40
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 68, 1))))
	if an != 1 {
		goto b
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 100, 1))))
	if ao != 0 {
		goto b
	}
	ap = *I(p.Add(a, u(r)))
	switch ap + -1 {
	case 0, 3:
		goto m
	default:
	}
b:
	m.G0 = c + 64
	return
m:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 10843528
	*I(p.Add(a, u(c))) = 10843444
	aq = 0
	*I(p.Add(a, v(u(c))+12)) = aq
	ar = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(c))+16)) = ar
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	F = at + l2
	au = *I(p.Add(a, base.MemoryEA(m, v(u(as+i(u(F)>>2)&1073741820)), 0, 4)))
	s = au + F&15*248
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn33553(m, c, s, av, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = l2
	*I(p.Add(a, v(u(c))+24)) = l3
	ay = Fn41764(m, l0, l2, l3, c+36, c+24, c, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto c
	}
	G = s + l3*104 + 40
	H = *I(p.Add(a, v(u(c))+36))
	if H == l2 {
		x = G
		goto g
	}
	t = *I(p.Add(a, v(u(l0))+56))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 4)))
	if K < 1 {
		goto d
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	L = aB + H
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aA+i(u(L)>>2)&1073741820)), 0, 4)))
	N = aC + L&15*248
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 32, 4)))
	if aD != K {
		goto d
	}
	aE = *I(p.Add(a, v(u(c))+24))
	w = N + aE*104
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 100, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 104, 4)))
	if O == -1 {
		goto n
	}
	P = O
o:
	if P != l2 {
		goto d
	}
	x = w + 40
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 96, 4))) = 3
	aL = *I(p.Add(a, v(u(l0))+68))
	aM = *I(p.Add(a, v(u(l0))+72))
	Fn33549(m, c, aL, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, u(c)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 44, 4)))
	aQ = m.T0[aP].(func(*base.Module, i) i)(m, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if u(aQ) < 4 {
		goto e
	}
	Fn33550(m, l4, c)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+60))
	S = c + 56
	e = *I(p.Add(a, v(u(l0))+8))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	V = T + i(u(U)>>2)&1073741820
	aT = *I(p.Add(a, v(u(e))+8))
	if aT != T {
		goto p
	}
	W = 0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4))) = W
	*I(p.Add(a, u(S))) = V
	X = c + 48
	Y = *I(p.Add(a, v(u(e))+4))
	aV = *I(p.Add(a, v(u(e))+16))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	Z = aV + aW
	aa = Y + i(u(Z)>>2)&1073741820
	aX = *I(p.Add(a, v(u(e))+8))
	if aX != Y {
		goto r
	}
	ab = 0
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4))) = ab
	*I(p.Add(a, u(X))) = aa
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	l = aZ
h:
	a0 = *I(p.Add(a, v(u(c))+52))
	if l == a0 {
		goto t
	}
	ac = l + 40
	g = 0
u:
	if g != 2 {
		goto v
	}
	a1 = *I(p.Add(a, v(u(c))+60))
	y = a1 + 248
	*I(p.Add(a, v(u(c))+60)) = y
	z = *I(p.Add(a, v(u(c))+56))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if y-a2 != 3968 {
		l = y
		goto h
	}
	*I(p.Add(a, v(u(c))+56)) = z + 4
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	*I(p.Add(a, v(u(c))+60)) = ad
	l = ad
	goto h
e:
	bG = Fn30511(m, c)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto f
	}
	goto b
w:
	bv = *I(p.Add(a, u(c)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 48, 4)))
	m.T0[bw].(func(*base.Module, i))(m, c)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto f
	}
	ai = bj + af&15*248 + l3*104 + 40
	by = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 100, 1))) = b(by)
	*I(p.Add(a, v(u(ai))+96)) = 4
	bz = m.G0
	d = bz - 16
	m.G0 = d
	Fn33102(m, d+8, n)
	a = m.M
	Fn33103(m, d, n)
	a = m.M
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bC = *I(p.Add(a, v(u(d))+4))
	o = bA
	h = bB
i:
	if h == bC {
		goto x
	}
	q = 0
y:
	if q != 208 {
		goto z
	}
	A = h + 248
	*I(p.Add(a, v(u(d))+12)) = A
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if A-bD != 3968 {
		h = A
		goto i
	}
	aj = o + 4
	*I(p.Add(a, v(u(d))+8)) = aj
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, v(u(d))+12)) = ak
	o = aj
	h = ak
	goto i
a:
	bs = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bt = Fn30511(m, c)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto f
	}
	{
		m.ExcTag = u(bs)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
f:
	return
c:
	bg = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))) = b(bg)
	n = *I(p.Add(a, v(u(l0))+56))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	af = bi + l2
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bh+i(u(af)>>2)&1073741820)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 1, 1))))
	if bl != 0 {
		goto A
	}
	ag = *I(p.Add(a, v(u(l0))+72))
	ah = *I(p.Add(a, v(u(l0))+68))
	bm = *I(p.Add(a, v(u(l0))+52))
	bn = *I(p.Add(a, v(u(l0))+48))
	bo = 1
	*B(p.Add(a, v(u(l6))+1)) = b(bo)
	Fn41765(m, bn, ah, ag)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn41765(m, bm, ah, ag)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
A:
	Fn33560(m, l4, bk)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto w
d:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	k = 0
j:
	if k == aG<<1+3 {
		goto c
	}
	aH = Fn41764(m, l0, l2, l3, c+36, c+24, c, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto c
	}
	Q = k + 1
	aJ = *I(p.Add(a, v(u(c))+36))
	if aJ != l2 {
		k = Q
		goto j
	}
	aK = *I(p.Add(a, v(u(c))+24))
	if aK != l3 {
		k = Q
		goto j
	}
	x = G
	goto g
n:
	P = aF
	goto o
p:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	W = aU + U&15*248
	goto q
r:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ab = aY + Z&15*248
	goto s
t:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, u(l5))) = bf + 1
	goto e
v:
	f = ac + g*104
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	if 2 < u(a3+-1) {
		goto k
	}
	a4 = *I(p.Add(a, v(u(f))+12))
	*I(p.Add(a, v(u(c))+44)) = a4
	bI = *J(p.Add(a, v(u(f))+4))
	*J(p.Add(a, v(u(c))+36)) = bI
	a5 = Fn31085(m, R, c+36)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 1))) = b(a7)
	a8 = *I(p.Add(a, u(f)))
	if a8 != 4 {
		goto B
	}
	ae = ac + (1-g)*104
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	*I(p.Add(a, v(u(c))+32)) = a9
	bJ = *J(p.Add(a, v(u(ae))+4))
	*J(p.Add(a, v(u(c))+24)) = bJ
	ba = Fn31085(m, R, c+24)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 1))) = b(bc)
B:
	bd = *I(p.Add(a, v(u(f))+96))
	if 2 < u(bd+-1) {
		goto k
	}
	be = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 101, 1))) = b(be)
k:
	g = g + 1
	goto u
x:
	m.G0 = d + 16
	goto e
z:
	C = h + q
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+140)), 0, 1))))
	if bE != 0 {
		goto l
	}
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+141)), 0, 1))))
	if bF&1 != 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C+136)), 0, 4))) = 0
l:
	q = q + 104
	goto y
}
func Fn42378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, c, o, L, b, N, q, r, s, O, t, f, g, P, Q, R i
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var ay, az, aA, aB, aC, aD, aE i
	var aF, aG, aH, aI, aJ, aK, aL, w, aM, h, x, aN, y, z, aO, A d
	var B, aP, aQ, l, C, E, aR, F, n, aS, G, H d
	var e, aT, aU j
	_, _, _ = ay, aC, aE
	K = m.G0
	c = K - 48
	m.G0 = c
	o = Fn9012(m, 648)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto i
	}
	b = Fn41958(m, o, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10928268
	q = 8
	r = b + q
	s = b + 296
	O = m.G0
	t = 16
	f = O - t
	m.G0 = f
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = 4609753056924675352
	Fn42315(m, r, s, f+q)
	a = m.M
	m.G0 = f + t
	g = b + 320
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = 4607182418800017408
	Fn42263(m, r, g)
	a = m.M
	P = base.AtomicLoad32_8u(m, i(0), i(18373408))
	if P&1 != 0 {
		goto b
	}
	Q = Fn8947(m, 18373408)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	aF = Fn42379(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18373400, 8))) = aF
	Fn8949(m, 18373408)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	U = base.AtomicLoad32_8u(m, i(0), i(18373424))
	if U&1 != 0 {
		goto c
	}
	V = Fn8947(m, 18373424)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto c
	}
	aG = Fn42380(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18373416, 8))) = aG
	Fn8949(m, 18373424)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
c:
	Z = base.AtomicLoad32_8u(m, i(0), i(18373440))
	if Z&1 != 0 {
		goto d
	}
	aa = Fn8947(m, 18373440)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto d
	}
	aH = Fn41901(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18373432, 8))) = base.F64_mul(aH, d(30))
	Fn8949(m, 18373440)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	ae = base.AtomicLoad32_8u(m, i(0), i(18373456))
	if ae&1 != 0 {
		goto e
	}
	af = Fn8947(m, 18373456)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto e
	}
	aI = Fn42381(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18373448, 8))) = aI
	Fn8949(m, 18373456)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
e:
	aj = base.AtomicLoad32_8u(m, i(0), i(18373472))
	if aj&1 != 0 {
		goto f
	}
	ak = Fn8947(m, 18373472)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto f
	}
	aJ = Fn42382(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18373464, 8))) = aJ
	Fn8949(m, 18373472)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	ao = base.AtomicLoad32_8u(m, i(0), i(18373488))
	if ao&1 != 0 {
		goto g
	}
	ap = Fn8947(m, 18373488)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto g
	}
	aK = Fn41901(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18373480, 8))) = base.F64_mul(aK, d(140))
	Fn8949(m, 18373488)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
g:
	at = base.AtomicLoad32_8u(m, i(0), i(18373504))
	if at&1 != 0 {
		goto h
	}
	au = Fn8947(m, 18373504)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto h
	}
	aL = Fn42383(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18373496, 8))) = aL
	Fn8949(m, 18373504)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
h:
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = e
	ay = 0
	w = *D(p.Add(a, base.MemoryEA(m, 0, 18373400, 8)))
	aM = *D(p.Add(a, base.MemoryEA(m, 0, 18373464, 8)))
	h = base.F64_neg(aM)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 416, 8))) = h
	*J(p.Add(a, v(u(b))+408)) = e
	*D(p.Add(a, v(u(b))+400)) = h
	x = *D(p.Add(a, k[37]))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 440, 8))) = x
	*J(p.Add(a, v(u(b))+432)) = e
	*D(p.Add(a, v(u(b))+424)) = x
	aN = *D(p.Add(a, base.MemoryEA(m, 0, 18373496, 8)))
	y = base.F64_neg(aN)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 464, 8))) = y
	*J(p.Add(a, v(u(b))+456)) = e
	*D(p.Add(a, v(u(b))+448)) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 480, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 504, 8))) = e
	z = *D(p.Add(a, k[38]))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 512, 8))) = z
	*D(p.Add(a, v(u(b))+496)) = z
	aO = *D(p.Add(a, k[39]))
	A = base.F64_neg(aO)
	*D(p.Add(a, v(u(b))+488)) = A
	*D(p.Add(a, v(u(b))+472)) = A
	B = *D(p.Add(a, k[40]))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 536, 8))) = B
	*J(p.Add(a, v(u(b))+528)) = e
	*D(p.Add(a, v(u(b))+520)) = B
	*D(p.Add(a, v(u(b))+368)) = h
	*J(p.Add(a, v(u(b))+360)) = e
	*D(p.Add(a, v(u(b))+352)) = h
	Fn42310(m, s, c+40, w, c+32, c+24)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn42266(m, g, c+40, w, c+16, c+8)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto j
	}
	aP = *D(p.Add(a, v(u(c))+8))
	aQ = *D(p.Add(a, v(u(c))+24))
	l = base.F64_sub(aP, aQ)
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 640, 8))) = l
	*D(p.Add(a, v(u(b))+360)) = l
	aE = 0
	C = *D(p.Add(a, k[37]))
	*D(p.Add(a, v(u(b))+392)) = C
	*D(p.Add(a, v(u(b))+384)) = l
	*D(p.Add(a, v(u(b))+376)) = C
	E = *D(p.Add(a, k[38]))
	*D(p.Add(a, v(u(b))+608)) = E
	*D(p.Add(a, v(u(b))+592)) = E
	aR = *D(p.Add(a, k[41]))
	F = base.F64_neg(aR)
	*D(p.Add(a, v(u(b))+560)) = F
	n = base.F64_neg(l)
	*D(p.Add(a, v(u(b))+552)) = n
	*D(p.Add(a, v(u(b))+544)) = F
	aS = *D(p.Add(a, k[39]))
	G = base.F64_neg(aS)
	*D(p.Add(a, v(u(b))+584)) = G
	*D(p.Add(a, v(u(b))+576)) = n
	*D(p.Add(a, v(u(b))+568)) = G
	*D(p.Add(a, v(u(b))+600)) = n
	*D(p.Add(a, v(u(b))+624)) = n
	H = *D(p.Add(a, k[40]))
	*D(p.Add(a, v(u(b))+632)) = H
	*D(p.Add(a, v(u(b))+616)) = H
	*I(p.Add(a, u(b))) = 10927812
	m.G0 = c + 48
	return b
a:
	aD = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, o, 648)
	a = m.M
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
i:
	return 0
j:
	aB = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10893948
	aC = Fn41872(m, b+8)
	a = m.M
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
}
func Fn42392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aC, c, ad, aD, b, aE, s, f, g, aF, q, aG, aH, h, aI, k i
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY i
	var aZ, a0, a1, ae, l, a2, H, a3, a4, a5, a6, a7, a8, K, y, a9 i
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, af, ag, ah, ai i
	var aj, ak, al, bm, t, L, bn, bo, w, N, bp i
	var e, am, an, ao, z, A, ap, bq, br, aq, ar, as, bs, bt, O, bu d
	var P, bv, bw, at, bx, by, au, bz, bA, bB, bC, av, aw, bD, Q, bE d
	var R, bF, bG, ax, bH, bI, ay, bJ, bK, bL, bM, bN, r, az, aA, T d
	var x, bO, B, C, bP, bQ, bR, bS, n, bT, bU, U, bV, bW, bX, bY d
	var V, W, bZ, E, F, b0, b1, b2, b3, o, b4, b5, X, b6, b7, b8 d
	var b9, Y, Z, G, aB, aa, ab, ac d
	var ca, cb, cc, cd, ce, cf j
	_, _, _ = bc, bd, bf
	aC = m.G0
	c = aC - 80
	m.G0 = c
	ad = Fn9012(m, 440)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto d
	}
	b = Fn41958(m, ad, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10928904
	s = c + 24
	e = *D(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8)))
	am = base.F64_mul(e, e)
	an = base.F64_mul(e, am)
	*D(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 8))) = base.F64_mul(base.F64_add(base.F64_mul(e, d(-0.005696614583333333)), d(0.3645833333333333)), an)
	*D(p.Add(a, base.MemoryEA(m, v(u(s)), 32, 8))) = base.F64_mul(base.F64_mul(e, an), d(0.3076171875))
	*D(p.Add(a, v(u(s))+16)) = base.F64_mul(am, base.F64_sub(d(0.46875), base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.007120768229166667)), d(0.013020833333333334)))))
	ao = base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.01068115234375)), d(0.01953125))), d(0.046875)))
	*D(p.Add(a, v(u(s))+8)) = base.F64_mul(e, base.F64_sub(d(0.75), ao))
	*D(p.Add(a, u(s))) = base.F64_sub(d(1), base.F64_mul(e, base.F64_add(ao, d(0.25))))
	f = b + 392
	base.MemoryCopy(m, f, c+24, i(40))
	g = Fn9646(m, c+24, 1071258)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	q = b + 368
	aG = Fn41899(m, l1, g, q)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto e
	}
	if aG == 0 {
		goto i
	}
	h = Fn9646(m, c+8, 1062904)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto e
	}
	k = b + 376
	aJ = Fn41899(m, l1, h, k)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto j
	}
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aW {
		goto k
	}
	aX = *I(p.Add(a, u(h)))
	aY = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, aX, aY&2147483647)
	a = m.M
k:
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aZ {
		goto l
	}
	a0 = *I(p.Add(a, u(g)))
	a1 = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, a0, a1&2147483647)
	a = m.M
l:
	if aJ == 0 {
		goto h
	}
	ae = -42
	z = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	if base.F64_lt(base.F64_abs(base.F64_mul(base.F64_sub(z, A), d(0.5))), d(1e-10)) != 0 {
		K = ae
		goto f
	}
	ap = base.F64_mul(base.F64_add(z, A), d(0.5))
	if base.F64_lt(base.F64_abs(ap), d(1e-10)) != 0 {
		K = ae
		goto f
	}
	if base.F64_lt(z, A) == 0 {
		goto m
	}
	*D(p.Add(a, u(k))) = A
	*D(p.Add(a, u(q))) = z
m:
	l = Fn9646(m, c+24, 1071266)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	H = b + 384
	a3 = Fn41899(m, l1, l, H)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto n
	}
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bh {
		goto o
	}
	bi = *I(p.Add(a, u(l)))
	bj = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, bi, bj&2147483647)
	a = m.M
o:
	if a3 != 0 {
		goto p
	}
	bq = Fn41949(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto d
	}
	br = Fn41901(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto d
	}
	aq = base.F64_abs(base.F64_mul(ap, bq))
	if base.F64_le(aq, d(76)) != 0 {
		goto q
	}
	ar = d(8)
r:
	if base.F64_le(aq, d(60)) != 0 {
		goto s
	}
	as = ar
t:
	*D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = base.F64_mul(br, as)
p:
	af = b + 8
	ag = b + 296
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 432, 4))) = 0
	bs = *D(p.Add(a, v(u(b))+368))
	if base.F64_eq(bs, d(0)) != 0 {
		goto u
	}
	ah = b + 344
	ai = b + 328
	bt = *D(p.Add(a, u(q)))
	O = Fn11987(m, bt)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = O
	bu = *D(p.Add(a, base.MemoryEA(m, v(u(af)), 24, 8)))
	P = d(1)
	bv = *D(p.Add(a, u(q)))
	bw = Fn11989(m, bv)
	a = m.M
	at = base.F64_div(P, base.F64_mul(bw, base.F64_sqrt(base.F64_sub(P, base.F64_mul(O, base.F64_mul(bu, O))))))
	*D(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = at
	bx = *D(p.Add(a, base.MemoryEA(m, v(u(ag)), 88, 8)))
	by = *D(p.Add(a, u(ah)))
	au = base.F64_mul(bx, by)
	bz = Fn11986(m, au)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = base.F64_mul(at, base.F64_sub(P, bz))
	bA = *D(p.Add(a, u(ai)))
	bB = Fn11987(m, au)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = base.F64_mul(bA, bB)
v:
	av = d(0)
	aw = *D(p.Add(a, u(k)))
	if base.F64_eq(aw, av) != 0 {
		goto w
	}
	aj = b + 352
	ak = b + 336
	bD = *D(p.Add(a, u(k)))
	Q = Fn11987(m, bD)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = Q
	bE = *D(p.Add(a, base.MemoryEA(m, v(u(af)), 24, 8)))
	R = d(1)
	bF = *D(p.Add(a, u(k)))
	bG = Fn11989(m, bF)
	a = m.M
	ax = base.F64_div(R, base.F64_mul(bG, base.F64_sqrt(base.F64_sub(R, base.F64_mul(Q, base.F64_mul(bE, Q))))))
	*D(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = ax
	bH = *D(p.Add(a, base.MemoryEA(m, v(u(ag)), 88, 8)))
	bI = *D(p.Add(a, u(aj)))
	ay = base.F64_mul(bH, bI)
	bJ = Fn11986(m, ay)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = base.F64_mul(ax, base.F64_sub(R, bJ))
	bK = *D(p.Add(a, u(ak)))
	bL = Fn11987(m, ay)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = base.F64_mul(bK, bL)
	bM = *D(p.Add(a, v(u(b))+376))
	bN = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8)))
	al = c + 8
	r = bM
	az = bN
x:
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	T = *D(p.Add(a, v(u(b))+344))
	x = *D(p.Add(a, v(u(b))+368))
	bm = m.G0
	t = bm - 16
	m.G0 = t
	L = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(x))>>32)) & 2147483647
	if 1072243195 < u(L) {
		goto y
	}
	if u(L) < 1044816030 {
		n = d(1)
		goto b
	}
	bO = Fn11982(m, x, d(0))
	a = m.M
	n = bO
b:
	m.G0 = t + 16
	bT = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	bU = *D(p.Add(a, u(q)))
	U = base.F64_mul(T, T)
	bV = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	bW = *D(p.Add(a, v(u(f))+24))
	bX = *D(p.Add(a, v(u(f))+16))
	bY = *D(p.Add(a, v(u(f))+8))
	V = base.F64_sub(base.F64_mul(bT, bU), base.F64_mul(base.F64_mul(T, n), base.F64_add(base.F64_mul(U, base.F64_add(base.F64_mul(U, base.F64_add(base.F64_mul(U, bV), bW)), bX)), bY)))
	W = *D(p.Add(a, v(u(b))+352))
	bo = m.G0
	w = bo - 16
	m.G0 = w
	N = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(N) {
		goto z
	}
	if u(N) < 1044816030 {
		o = d(1)
		goto c
	}
	bZ = Fn11982(m, r, d(0))
	a = m.M
	o = bZ
c:
	m.G0 = w + 16
	b4 = *D(p.Add(a, u(f)))
	b5 = *D(p.Add(a, u(k)))
	X = base.F64_mul(W, W)
	b6 = *D(p.Add(a, v(u(f))+32))
	b7 = *D(p.Add(a, v(u(f))+24))
	b8 = *D(p.Add(a, v(u(f))+16))
	b9 = *D(p.Add(a, v(u(f))+8))
	Y = base.F64_sub(base.F64_mul(b4, b5), base.F64_mul(base.F64_mul(W, o), base.F64_add(base.F64_mul(X, base.F64_add(base.F64_mul(X, base.F64_add(base.F64_mul(X, b6), b7)), b8)), b9)))
	Z = base.F64_sub(Y, V)
	G = base.F64_div(d(1), Z)
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	aa = base.F64_sub(aA, aB)
	*D(p.Add(a, v(u(b))+320)) = base.F64_mul(G, aa)
	*D(p.Add(a, v(u(b))+304)) = base.F64_mul(G, base.F64_sub(base.F64_mul(Y, aB), base.F64_mul(V, aA)))
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	ac = base.F64_add(ab, base.F64_sqrt(base.F64_sub(base.F64_mul(Z, Z), base.F64_mul(aa, aa))))
	*D(p.Add(a, v(u(b))+360)) = base.F64_sub(ac, az)
	*D(p.Add(a, v(u(b))+312)) = base.F64_mul(G, base.F64_sub(ac, ab))
	*D(p.Add(a, v(u(b))+296)) = base.F64_mul(G, base.F64_sub(base.F64_mul(Y, ab), base.F64_mul(V, ac)))
	*I(p.Add(a, u(b))) = 10928432
	m.G0 = c + 80
	return b
A:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bg = i(m.ExcTag)
	cf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, ad, 440)
	a = m.M
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(cf)
		m.ExcPending = 1
	}
d:
	return 0
a:
	be = i(m.ExcTag)
	ce = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10893948
	bf = Fn41872(m, b+8)
	a = m.M
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(ce)
		m.ExcPending = 1
	}
	goto g
f:
	y = Fn41819(m, c+24, K)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = 300647710940
	*I(p.Add(a, v(u(c))+12)) = 565021
	*I(p.Add(a, v(u(c))+8)) = 243897
	Fn41820(m, y, c+8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto B
	}
	goto A
h:
	K = -41
	goto f
i:
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aT {
		goto C
	}
	aU = *I(p.Add(a, u(g)))
	aV = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aU, aV&2147483647)
	a = m.M
C:
	goto h
e:
	aP = i(m.ExcTag)
	cb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aQ {
		goto D
	}
	aR = *I(p.Add(a, u(g)))
	aS = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aR, aS&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(cb)
		m.ExcPending = 1
	}
	goto a
j:
	aL = i(m.ExcTag)
	ca = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aM {
		goto E
	}
	aN = *I(p.Add(a, u(h)))
	aO = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(ca)
		m.ExcPending = 1
	}
	goto e
n:
	a5 = i(m.ExcTag)
	cc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < a6 {
		goto F
	}
	a7 = *I(p.Add(a, u(l)))
	a8 = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, a7, a8&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(cc)
		m.ExcPending = 1
	}
	goto a
B:
	bb = i(m.ExcTag)
	cd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 10891920
	bc = Fn8971(m, y+8)
	a = m.M
	bd = Fn8959(m, y)
	a = m.M
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(cd)
		m.ExcPending = 1
	}
	goto a
q:
	ar = d(4)
	goto r
s:
	as = d(2)
	goto t
u:
	*I(p.Add(a, v(u(b))+432)) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	bC = *D(p.Add(a, v(u(b))+384))
	*D(p.Add(a, v(u(c))+24)) = bC
	goto v
w:
	*I(p.Add(a, v(u(b))+432)) = -1
	al = H
	r = aw
	az = av
	goto x
y:
	if !(u(L) < 2146435072) {
		n = base.F64_sub(x, x)
		goto b
	}
	bn = Fn11984(m, x, t)
	a = m.M
	B = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	C = *D(p.Add(a, u(t)))
	switch bn & 3 {
	default:
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	}
	bP = Fn11982(m, C, B)
	a = m.M
	n = bP
	goto b
I:
	bS = Fn11985(m, C, B, 1)
	a = m.M
	n = bS
	goto b
H:
	bR = Fn11982(m, C, B)
	a = m.M
	n = base.F64_neg(bR)
	goto b
G:
	bQ = Fn11985(m, C, B, 1)
	a = m.M
	n = base.F64_neg(bQ)
	goto b
z:
	if !(u(N) < 2146435072) {
		o = base.F64_sub(r, r)
		goto c
	}
	bp = Fn11984(m, r, w)
	a = m.M
	E = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	F = *D(p.Add(a, u(w)))
	switch bp & 3 {
	default:
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	}
	b0 = Fn11982(m, F, E)
	a = m.M
	o = b0
	goto c
L:
	b3 = Fn11985(m, F, E, 1)
	a = m.M
	o = b3
	goto c
K:
	b2 = Fn11982(m, F, E)
	a = m.M
	o = base.F64_neg(b2)
	goto c
J:
	b1 = Fn11985(m, F, E, 1)
	a = m.M
	o = base.F64_neg(b1)
	goto c
}
func Fn44794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, ap, g, O, P, Q, aq, D, e, ar, w, b, as, at, au, x i
	var av, R, aw, T, ax, ay, h, c, U, az, k, aA, V, W, n, r i
	var aB, E, aC, aD, y, aE, X, aF, Y, aG, z, aH, Z, aI, aa, aJ i
	var aK, aL, ab, s, d, aM, ac, aN, aO, G, ad, aP, aQ, t, ae, af i
	var ag, aR, aS, ah, ai, aT, aU, aV, q, aW, aX, aY, aZ, l, a0, o i
	var A, aj, ak, H, a1, al, C, am, a2, K, a3, a4, a5, a6, a7, L i
	var a8, a9, ba j
	var an, ao f
	_, _, _ = av, aE, aH
	N = 0
	ap = m.G0
	g = ap - 32
	m.G0 = g
	O = 1
	P = 46
	Q = Fn9470(m, l2, P)
	a = m.M
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if aq == P {
		goto l
	}
	D = N
m:
	if D == 0 {
		L = O
		goto e
	}
	e = Fn52206(m, l3+12, 16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if e == 0 {
		L = O
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = l3
	w = e + 12
	*I(p.Add(a, u(e))) = w
	*I(p.Add(a, v(u(e))+4)) = w + (D - l2) + 1
	if l3 == 0 {
		goto n
	}
	base.MemoryCopy(m, w, l2, l3)
n:
	b = Fn9782(m, g+4, w, l3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = 1
	*J(p.Add(a, v(u(g))+16)) = 4
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	av = base.B2i32(x < 0)
	if x < 0 {
		goto o
	}
	R = b
p:
	aw = *I(p.Add(a, v(u(b))+4))
	if x < 0 {
		goto q
	}
	T = x
r:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	m.T0[ax].(func(*base.Module, i, i, i, i, i))(m, at, R, T, g+24, g+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		q = e
		goto a
	}
	h = *I(p.Add(a, v(u(g))+24))
	c = *I(p.Add(a, v(u(l1))+4))
	if c != 0 {
		goto s
	}
	s = N
c:
	d = Fn52206(m, 24, 1040)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		q = e
		goto a
	}
	if d != 0 {
		goto t
	}
	ac = Fn9036(m, 4)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = 9706628
	Fn9040(m, ac, 9706744, 3542)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		q = e
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = g + 32
	return L
l:
	D = Q
	goto m
b:
	return 0
f:
	a5 = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < a5 {
		goto u
	}
	a6 = *I(p.Add(a, u(b)))
	a7 = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, a6, a7&2147483647)
	a = m.M
u:
	L = 0
	goto e
d:
	aj = *I(p.Add(a, u(l1)))
	ak = aj + A<<2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if H != 0 {
		goto v
	}
	a1 = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, u(d))) = a1
	*I(p.Add(a, v(u(l1))+12)) = d
	*I(p.Add(a, u(ak))) = l1 + 12
	al = *I(p.Add(a, u(d)))
	if al == 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	am = o + -1
	if o&am != 0 {
		goto w
	}
	K = C & am
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(aj+K<<2)), 0, 4))) = d
g:
	a4 = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = a4 + 1
	goto f
x:
	l = *I(p.Add(a, v(u(l1))+4))
	if l&(l+-1) != 0 {
		goto y
	}
	o = l
	A = (l + -1) & h
	goto d
z:
	Fn9058(m, e)
	a = m.M
	goto f
a:
	aW = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	if q == 0 {
		goto A
	}
	Fn9058(m, q)
	a = m.M
A:
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < aX {
		goto B
	}
	aY = *I(p.Add(a, u(b)))
	aZ = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, aY, aZ&2147483647)
	a = m.M
B:
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto b
o:
	R = au
	goto p
q:
	T = aw
	goto r
s:
	U = base.I32_popcnt(c)
	if 1 < u(U) {
		goto C
	}
	k = (c + -1) & h
i:
	aA = *I(p.Add(a, u(l1)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(aA+k<<2)), 0, 4)))
	if V == 0 {
		s = k
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if W == 0 {
		s = k
		goto c
	}
	n = W
D:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if r == h {
		goto E
	}
	if 1 < u(U) {
		goto F
	}
	E = r & (c + -1)
j:
	if E == k {
		goto k
	}
	s = k
	goto c
C:
	if u(h) < u(c) {
		k = h
		goto i
	}
	az = base.I32_rem_u_s(h, c)
	k = az
	goto i
G:
	s = k
	goto c
k:
	ab = *I(p.Add(a, u(n)))
	if ab != 0 {
		n = ab
		goto D
	}
	goto G
E:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 19, 1))))
	aE = base.B2i32(y < 0)
	if y < 0 {
		goto H
	}
	X = n + 8
I:
	aF = *I(p.Add(a, v(u(n))+12))
	if y < 0 {
		goto J
	}
	Y = y
K:
	aG = *I(p.Add(a, u(b)))
	z = i(*S(p.Add(a, v(u(b))+11)))
	aH = base.B2i32(z < 0)
	if z < 0 {
		goto L
	}
	Z = b
M:
	aI = *I(p.Add(a, v(u(b))+4))
	if z < 0 {
		goto N
	}
	aa = z
O:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	aK = m.T0[aJ].(func(*base.Module, i, i, i, i, i) i)(m, aC, X, Y, Z, aa)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		q = e
		goto a
	}
	if aK == 0 {
		goto z
	}
	goto k
F:
	if u(r) < u(c) {
		E = r
		goto j
	}
	aB = base.I32_rem_u_s(r, c)
	E = aB
	goto j
H:
	X = aD
	goto I
J:
	Y = aF
	goto K
L:
	Z = aG
	goto M
N:
	aa = aI
	goto O
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = h
	G = 0
	*I(p.Add(a, u(d))) = G
	a8 = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = a8
	ad = b + 8
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = aP
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = e
	*J(p.Add(a, u(b))) = 0
	*I(p.Add(a, u(ad))) = G
	an = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	aQ = *I(p.Add(a, v(u(l1))+20))
	ao = base.F32_convert_i32_u(aQ + 1)
	if c == G {
		goto P
	}
	if base.F32_lt(base.F32_mul(an, base.F32_convert_i32_u(c)), ao) == 0 {
		o = c
		A = s
		goto d
	}
P:
	t = d + 8
	ae = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	af = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(ao, an)))
	if u(af) < u(ae) {
		goto Q
	}
	ag = af
R:
	Fn44796(m, l1, ag)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		goto x
	}
	aS = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	ah = 0
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	*I(p.Add(a, v(u(t))+12)) = ah
	if ai == ah {
		goto S
	}
	Fn9058(m, ai)
	a = m.M
S:
	aT = i(*S(p.Add(a, v(u(t))+11)))
	if -1 < aT {
		goto T
	}
	aU = *I(p.Add(a, u(t)))
	aV = *I(p.Add(a, v(u(t))+8))
	Fn9018(m, aU, aV&2147483647)
	a = m.M
T:
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	q = 0
	goto a
Q:
	ag = ae
	goto R
y:
	if !(u(l) <= u(h)) {
		o = l
		A = h
		goto d
	}
	a0 = base.I32_rem_u_s(h, l)
	o = l
	A = a0
	goto d
v:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, u(d))) = a3
	*I(p.Add(a, u(H))) = d
	goto g
w:
	if u(C) < u(o) {
		K = C
		goto h
	}
	a2 = base.I32_rem_u_s(C, o)
	K = a2
	goto h
}
func Fn45340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var w, c, d, x, f, h, y, z, k, A, C, D, E, F, G, H i
	var K, L, N, e, O, P, Q, R, T, U, V, W, X, Y, Z, aa i
	var ab, ac, l, n, ad, ae, af, ag, ah, o, ai, aj, ak, al, am, an i
	var ao, ap, q, aq, ar, as, at, r, s, au, av, aw, ax, ay, az, aA i
	var aB, aC, aD, g, aE, aF, aG, aH, t, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ i
	var aR, aS, aT, aU, aV j
	_, _, _ = aC, aN, aP
	w = m.G0
	c = w - 240
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = 0
	d = Fn15420(m, c+28)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	f = 0
	*B(p.Add(a, v(u(c))+27)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = f
	*J(p.Add(a, v(u(c))+8)) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	if h == f {
		k = f
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h+y*1200)), 100, 4)))
	k = z
e:
	*I(p.Add(a, v(u(c))+4)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = l2
	*I(p.Add(a, v(u(c))+184)) = l1
	*I(p.Add(a, v(u(c))+176)) = l5
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = c + 27
	*I(p.Add(a, v(u(c))+188)) = c + 8
	*I(p.Add(a, v(u(c))+180)) = c + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4))) = 0
	Fn45342(m, c+176, c+212, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+208)) = 1
	Fn45342(m, c+176, c+208, l3+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+204)) = 2
	Fn45342(m, c+176, c+204, l3+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(c))+4))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 48, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F+H<<2)), 0, 4)))
	L = Fn45982(m, l5, K, l3+40)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto f
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 47, 1))))
	if O < 0 {
		goto g
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e+44)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 4))) = P
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(e+36)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 8))) = aR
h:
	Fn45987(m, c+228, l5, c+216)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto i
	}
	am = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < am {
		goto j
	}
	an = *I(p.Add(a, v(u(c))+8))
	ao = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, an, ao&2147483647)
	a = m.M
j:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c+236)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = ap
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 228, 8)))
	*J(p.Add(a, v(u(c))+8)) = aT
	q = 0
	*B(p.Add(a, v(u(c))+228)) = b(q)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 239, 1))) = b(q)
	aq = i(*S(p.Add(a, v(u(c))+227)))
	if -1 < aq {
		goto k
	}
	ar = *I(p.Add(a, v(u(c))+216))
	as = *I(p.Add(a, v(u(c))+224))
	Fn9018(m, ar, as&2147483647)
	a = m.M
k:
	at = 1
	*B(p.Add(a, v(u(c))+27)) = b(at)
l:
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(r)
	*B(p.Add(a, v(u(l5))+8)) = b(r)
	s = l0 + 4
	au = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < au {
		g = s
		goto d
	}
	av = *I(p.Add(a, v(u(c))+8))
	aw = *I(p.Add(a, v(u(c))+12))
	Fn7948(m, s, av, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
c:
	aF = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < aF {
		goto m
	}
	aG = *I(p.Add(a, v(u(c))+8))
	aH = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
m:
	t = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(t+-12)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aI)), 0, 4))) = aJ
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 9686584
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < aK {
		goto n
	}
	aL = *I(p.Add(a, v(u(d))+36))
	aM = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, aL, aM&2147483647)
	a = m.M
n:
	*I(p.Add(a, v(u(d))+4)) = 9686480
	aN = Fn8423(m, d+8)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	aP = Fn8075(m, d+56)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		m.G0 = c + 240
		return
	}
b:
	return
d:
	aV = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = aV
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4))) = aE
	goto c
a:
	ay = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < az {
		goto o
	}
	aA = *I(p.Add(a, v(u(c))+8))
	aB = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
o:
	aC = Fn15421(m, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto b
f:
	Z = i(*B(p.Add(a, v(u(c))+27)))
	if Z == 1 {
		goto l
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	m.T0[aa].(func(*base.Module, i, i, i, i, i, i))(m, l4, l5, c+27, c+8, c+172, c+168)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = i(*B(p.Add(a, v(u(c))+27)))
	if ac != 1 {
		goto p
	}
	l = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(l)
	*B(p.Add(a, v(u(l5))+8)) = b(l)
	n = l0 + 4
	ad = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < ad {
		g = n
		goto d
	}
	ae = *I(p.Add(a, v(u(c))+8))
	af = *I(p.Add(a, v(u(c))+12))
	Fn7948(m, n, ae, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
g:
	Q = *I(p.Add(a, v(u(e))+36))
	R = *I(p.Add(a, v(u(e))+40))
	Fn7948(m, c+216, Q, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto h
i:
	V = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 227, 1))))
	if -1 < W {
		goto q
	}
	X = *I(p.Add(a, v(u(c))+216))
	Y = *I(p.Add(a, v(u(c))+224))
	Fn9018(m, X, Y&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto a
p:
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(ah)
	o = l0 + 4
	ai = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < ai {
		g = o
		goto d
	}
	aj = *I(p.Add(a, v(u(c))+8))
	ak = *I(p.Add(a, v(u(c))+12))
	Fn7948(m, o, aj, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn45385(m *base.Module, l0 int32, l1 int32) int32 {
	var r u
	a := m.M
	var a5, e, a6, x, d, a7, a8, f, a9, ba, L, aq, bb, N, ar, g i
	var as, O, bc, bd, be, at, l, bf, P, Q, bg, bh, R, au, y, av i
	var S, aw, T, bi, V, W, bj, X, Y, bk, bl, bm, bn, bo, ax, bp i
	var n, bq, br, bs, bt, bu, bv, bw, c, ay, az, bx, by, aA, bz, z i
	var Z, aB, aa, ab, ac, A, aC, aD, bA, aE, ad, aF, ae, af, ag, C i
	var aG, aH, bB, aI, bC, ah, bD, aJ, bE, aK, bF, o, aL, bG, bH, q i
	var bI, aM, bJ, bK, bL, ai, bM, aN, bN, bO, bP, bQ, bR, bS, bT, bU i
	var aO, bV, D, s, bW, aP, aj, aQ, ak, bX, bY, aR, aS, aT, al, aU i
	var aV, aW, bZ, b0, E, b1, b2, b3, b4, b5, b6, aX, b7, F, t, b8 i
	var aY, am, aZ, an, b9, ca, cb, cc, cd, a0, ce, G, w, cf, a1, ao i
	var a2, ap, cg, ch, a3, a4, ci, cj, ck, K i
	var cl, cm j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bk, bn, bG, bK, bO, bT, bU, bY, b5, b6, ca, cc, cd, ch, cj
	a5 = m.G0
	e = a5 - 32
	m.G0 = e
	a6 = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(a6+384)), 0, 4)))
	d = Fn45594(m, 18381844, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if d == 0 {
		goto q
	}
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1710, 1))))
	if a8 != 0 {
		goto r
	}
q:
	f = Fn9626(m, e+16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	L = 0
	aq = Fn64572(m, ba, 65536, L, L)
	a = m.M
	if aq == L {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = 1
s:
	bb = *I(p.Add(a, u(f)))
	N = 0
	ar = Fn64572(m, bb, 2, N, N)
	a = m.M
	if ar == N {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = 13786
t:
	g = 53
u:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[42]))), 0, 1))))
	if as == 47 {
		goto e
	}
	if as == 92 {
		goto e
	}
	g = g + -1
	goto u
b:
	m.G0 = e + 32
	return K
v:
	cj = Fn9629(m, f)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	K = 1
	goto b
r:
	if x != 0 {
		o = x
		goto w
	}
	ax = Fn9012(m, 9272)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	n = Fn24075(m, ax, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 3380, 4))) = e + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = n
	bs = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bs+384)), 0, 4))) = n
	bt = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 4404, 1))) = b(bt)
	bu = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bu+380)), 0, 4))) = n + 12
	bv = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 6204, 4))) = bv
	bw = *I(p.Add(a, v(u(e))+16))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 4260, 4)))
	ay = 228328
	az = 61366
	bx = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))))
	if by != 1 {
		goto y
	}
	aA = 0
	*I(p.Add(a, v(u(c))+72)) = aA
	*B(p.Add(a, v(u(c))+76)) = b(aA)
	bz = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, bz)
	a = m.M
y:
	z = 0
	*B(p.Add(a, v(u(c))+76)) = b(z)
	*I(p.Add(a, v(u(c))+72)) = z
	*I(p.Add(a, v(u(c))+64)) = z
	*I(p.Add(a, v(u(c))+60)) = 9359917
	*I(p.Add(a, v(u(c))+68)) = bx
	Z = Fn9478(m, ay)
	a = m.M
	if Z == z {
		goto z
	}
	aB = 95
	if u(Z) < u(aB) {
		goto A
	}
	aa = aB
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = aa
	ab = ay
	ac = aa
	A = c + 100
C:
	if ac == 0 {
		goto D
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(aC)
	aD = 1
	if aC != 0 {
		ab = ab + aD
		ac = ac + -1
		A = A + aD
		goto C
	}
f:
	ad = Fn9478(m, az)
	a = m.M
	if ad == 0 {
		goto E
	}
	aF = 255
	if u(ad) < u(aF) {
		goto F
	}
	ae = aF
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 820, 4))) = ae
	af = ae
	ag = az
	C = c + 564
H:
	if af == 0 {
		goto I
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(aG)
	aH = 1
	if aG != 0 {
		af = af + -1
		ag = ag + aH
		C = C + aH
		goto H
	}
g:
	bC = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 853, 1))) = b(bC)
	*I(p.Add(a, v(u(c))+824)) = 2147483647
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 872, 4)))
	if ah == 0 {
		goto h
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4260, 4)))
	if bD != c {
		goto h
	}
	aJ = 1
	base.AtomicStore32_8(m, ah, i(9081), aJ)
	bE = *I(p.Add(a, v(u(c))+872))
	base.AtomicStore32_8(m, bE, i(9082), aJ)
h:
	aK = *I(p.Add(a, v(u(e))+16))
	bF = 257
	*H(p.Add(a, base.MemoryEA(m, v(u(aK)), 5172, 2))) = h(bF)
	o = aK
w:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 9708, 4)))
	bG = Fn9563(m, aL+4, 0)
	a = m.M
	bH = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))) = b(bH)
	q = d + 1168
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if bI&15 != 0 {
		goto J
	}
	aM = 0
	bJ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, q, i(4), 4))), base.Ui32(aM), base.Ui32(i(10))))
	if bJ == aM {
		goto K
	}
J:
	bK = Fn9547(m, q, 0)
	a = m.M
K:
	bL = *I(p.Add(a, v(u(d))+v(k[43])))
	ai = bL + 1168
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	if bM&15 != 0 {
		goto L
	}
	aN = 0
	bN = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ai, i(4), 4))), base.Ui32(aN), base.Ui32(i(10))))
	if bN == aN {
		goto M
	}
L:
	bO = Fn9547(m, ai, 0)
	a = m.M
M:
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1442, 1))))
	if bP&8 == 0 {
		goto i
	}
	bQ = Fn28311(m, o, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		goto i
	}
	bS = *I(p.Add(a, v(u(d))+v(k[43])))
	bT = Fn9550(m, bS+1168)
	a = m.M
	bU = Fn9550(m, q)
	a = m.M
	aO = *I(p.Add(a, v(u(d))+v(k[44])))
	bV = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 1))) = b(bV)
	D = aO + 4
N:
	r++
	if r&16383 == 0 {
		base.SpinRelax()
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	aP = 0
	aj = s & 2147483647
	if aj == 1 {
		goto O
	}
	aQ = s + -1
P:
	if aj == 2147483647 {
		goto Q
	}
	ak = aQ
R:
	bX = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, D, i(0), 4))), base.Ui32(s), base.Ui32(ak)))
	if s != bX {
		goto N
	}
	if ak != 0 {
		goto c
	}
	if bW != 0 {
		goto S
	}
	if -1 < s {
		goto c
	}
S:
	bY = Fn9368(m, D, aj)
	a = m.M
c:
	a3 = 1
	if x != 0 {
		K = a3
		goto b
	}
	a4 = a3
T:
	Fn45382(m, o)
	a = m.M
	ci = m.ExcPending
	if ci == 0 {
		K = a4
		goto b
	}
a:
	return 0
e:
	O = 0
	if j(1)<<(uint(base.I64_extend_i32_u(g+-3))%64)&2201170870272 == 0 {
		l = O
		goto d
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[45]))), 0, 1))))
	if bc != 112 {
		l = O
		goto d
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[46]))), 0, 1))))
	if bd != 108 {
		l = O
		goto d
	}
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[47]))), 0, 1))))
	if be == 95 {
		goto U
	}
	at = 0
V:
	l = at
d:
	if l == 0 {
		goto j
	}
	bf = *I(p.Add(a, u(f)))
	P = 0
	Q = Fn64572(m, bf, 512, P, P)
	a = m.M
	if Q == P {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = l
	bg = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = bg
j:
	bh = *I(p.Add(a, u(f)))
	R = 0
	au = Fn64572(m, bh, 128, R, R)
	a = m.M
	if au == R {
		goto W
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = 1423
W:
	y = 49
X:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+i(k[47]))), 0, 1))))
	if av == 47 {
		goto k
	}
	if av == 92 {
		goto k
	}
	S = -1
	aw = y + S
	if aw != S {
		y = aw
		goto X
	}
	T = S
Y:
	bi = *I(p.Add(a, u(f)))
	V = 0
	W = Fn64572(m, bi, 64, V, V)
	a = m.M
	if W == V {
		goto Z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = 48 - T
	*I(p.Add(a, u(W))) = T + 516753
Z:
	bj = *I(p.Add(a, u(f)))
	X = 0
	Y = Fn64572(m, bj, 256, X, X)
	a = m.M
	if Y == X {
		goto aa
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = 46
	*I(p.Add(a, u(Y))) = 224788
aa:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l0
	bk = Fn9627(m, f, 13786, e)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto ab
	}
	goto v
U:
	at = 305676
	goto V
ab:
	bm = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	bn = Fn9629(m, f)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	goto a
k:
	T = y
	goto Y
x:
	br = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9018(m, ax, 9272)
	a = m.M
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto a
z:
	aE = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = aE
	*B(p.Add(a, v(u(c))+100)) = b(aE)
	goto f
A:
	aa = Z
	goto B
D:
	bA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(bA)
	goto f
E:
	aI = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 820, 4))) = aI
	*B(p.Add(a, v(u(c))+564)) = b(aI)
	goto g
F:
	ae = ad
	goto G
I:
	bB = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(bB)
	goto g
i:
	aR = i(*B(p.Add(a, v(u(d))+v(k[48]))))
	if l1 == 0 {
		goto ac
	}
	aS = 1
	aT = 0
	if aR&aS == aT {
		aU = aS
		goto l
	}
	E = aT
m:
	b1 = i(*B(p.Add(a, v(u(o))+1442)))
	if b1&8 == 0 {
		goto n
	}
	b2 = Fn28312(m, o, 0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		goto n
	}
	b4 = *I(p.Add(a, v(u(d))+v(k[43])))
	b5 = Fn9550(m, b4+1168)
	a = m.M
	b6 = Fn9550(m, q)
	a = m.M
	aX = *I(p.Add(a, v(u(d))+v(k[44])))
	b7 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 1))) = b(b7)
	F = aX + 4
ad:
	r++
	if r&16383 == 0 {
		base.SpinRelax()
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	aY = 0
	am = t & 2147483647
	if am == 1 {
		goto ae
	}
	aZ = t + -1
af:
	if am == 2147483647 {
		goto ag
	}
	an = aZ
ah:
	b9 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, F, i(0), 4))), base.Ui32(t), base.Ui32(an)))
	if t != b9 {
		goto ad
	}
	if an != 0 {
		goto o
	}
	if b8 != 0 {
		goto ai
	}
	if -1 < t {
		goto o
	}
ai:
	ca = Fn9368(m, F, am)
	a = m.M
o:
	goto c
O:
	aQ = aP
	goto P
Q:
	ak = aP
	goto R
l:
	*B(p.Add(a, v(u(d))+v(k[48]))) = b(aU)
	aV = 1
	aW = 0
	bZ = Fn45810(m, d, aV, aV, aW, aW)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	E = base.B2i32(bZ != 0)
	goto m
ac:
	al = 0
	if aR&1 == al {
		E = al
		goto m
	}
	aU = al
	goto l
n:
	cb = *I(p.Add(a, v(u(d))+v(k[43])))
	cc = Fn9550(m, cb+1168)
	a = m.M
	cd = Fn9550(m, q)
	a = m.M
	a0 = *I(p.Add(a, v(u(d))+v(k[44])))
	ce = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 1))) = b(ce)
	G = a0 + 4
aj:
	r++
	if r&16383 == 0 {
		base.SpinRelax()
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	a1 = 0
	ao = w & 2147483647
	if ao == 1 {
		goto ak
	}
	a2 = w + -1
al:
	if ao == 2147483647 {
		goto am
	}
	ap = a2
an:
	cg = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, G, i(0), 4))), base.Ui32(w), base.Ui32(ap)))
	if w != cg {
		goto aj
	}
	if ap != 0 {
		goto p
	}
	if cf != 0 {
		goto ao
	}
	if -1 < w {
		goto p
	}
ao:
	ch = Fn9368(m, G, ao)
	a = m.M
p:
	if x != 0 {
		K = E
		goto b
	}
	a4 = E
	goto T
ae:
	aZ = aY
	goto af
ag:
	an = aY
	goto ah
ak:
	a2 = a1
	goto al
am:
	ap = a1
	goto an
}
func Fn45632(m *base.Module, l0 int32) int32 {
	var d u
	a := m.M
	var aV, W, aW, aX, X, x, aY, aZ, a0, Y, a1, Z, y, aa, ab, z i
	var ac, a2, A, a3, a4, a5, ad, a6, ae, a7, a8, a9, af, C, ba, ag i
	var D, bb, ah, bc, ai, aj, ak, al, bd, be, bf, am, E, bg, an, F i
	var bh, ao, bi, ap, aq, ar, as, bj, bk, bl, at, bm, bn, h, G, bo i
	var H, J, bp, au, bq, av, aw, ax, ay, br, bs, c, o, j, bt, bu i
	var g, l, bv, q, bw, K, az, L, r, bx, aA, aB, aC, s, aD, aE i
	var e, by, bz, aF, aG, aH, bA, bB, aI, f, bC, bD, bE, bF, bG, N i
	var aJ, bH, bI, aK, bJ, bK, aL, O, bL, n, bM, aM, P, aN, Q, bN i
	var bO, bP, aO, bQ, bR, bS, bT, R, bU, bV, bW, t, aP, aQ, bX, bY i
	var bZ, b0, w, b1, b2, b3, aR, aS, b4, b5, b6, b7, b8, b9, ca, cb i
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, aT, T, aU, V i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = a7, bc, bd, bi, bj, bk, bl, bq, bt, bw, bO, bR, b6, ch
	aV = m.G0
	W = 11017424
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = W
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6892, 1))))
	if aW != 0 {
		aO = W
		goto i
	}
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12956, 1))))
	if aX != 1 {
		goto f
	}
	X = *I(p.Add(a, v(u(l0))+v(k[49])))
	if X == 0 {
		goto f
	}
	Fn9058(m, X)
	a = m.M
	*I(p.Add(a, v(u(l0))+v(k[49]))) = 0
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14164, 4)))
	if x == 0 {
		goto j
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 32, 4)))
	m.T0[aZ].(func(*base.Module, i))(m, x)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
j:
	Y = *I(p.Add(a, v(u(l0))+1712))
	if Y == 0 {
		goto k
	}
	Fn45600(m, 18381816, Y)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+1712)) = 0
k:
	Z = *I(p.Add(a, v(u(l0))+v(k[50])))
	y = *I(p.Add(a, v(u(l0))+v(k[51])))
	if Z == y {
		goto l
	}
	aa = Z - y
	ab = aa >> 2
	if ab < 1 {
		ae = y
		goto m
	}
	z = aa + -4
	ac = ab + 1
n:
	a2 = *I(p.Add(a, v(u(l0))+v(k[51])))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(a2+z)), 0, 4)))
	if A == 0 {
		goto o
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 16, 4)))
	m.T0[a4].(func(*base.Module, i))(m, A)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
o:
	ad = ac + -1
	if 1 < u(ad) {
		z = z + -4
		ac = ad
		goto n
	}
	a6 = *I(p.Add(a, v(u(l0))+v(k[51])))
	ae = a6
m:
	*I(p.Add(a, v(u(l0))+v(k[50]))) = ae
l:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[52]))), 0, 4)))
	aT = l0 + i(k[53])
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	if a8 == 0 {
		goto c
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 12, 4)))
	if a9 == 0 {
		goto c
	}
	T = l0 + i(k[54])
	af = l0 + 7032
p:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	ba = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, af, i(0), 4))), base.Ui32(C), base.Ui32(C|-2147483648)))
	if C != ba {
		goto p
	}
	ag = l0 + 7028
q:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[55]))), 0, 4)))
	bb = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ag, i(0), 4))), base.Ui32(D), base.Ui32(D+1)))
	if D != bb {
		goto q
	}
	ah = 2147483647
	bc = Fn9368(m, ag, ah)
	a = m.M
	ai = *I(p.Add(a, u(T)))
	if ai&ah == 0 {
		goto c
	}
	aj = ai
r:
	ak = 0
	Fn9503(m, af, ak, aj, ak)
	a = m.M
	al = *I(p.Add(a, u(T)))
	if al&2147483647 != 0 {
		aj = al
		goto r
	}
c:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[56]))), 0, 4)))
	aU = l0 + i(k[57])
	be = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	if be == 0 {
		goto d
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 12, 4)))
	if bf == 0 {
		goto d
	}
	V = l0 + i(k[58])
	am = l0 + 8460
s:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	bg = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, am, i(0), 4))), base.Ui32(E), base.Ui32(E|-2147483648)))
	if E != bg {
		goto s
	}
	an = l0 + 8456
t:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[59]))), 0, 4)))
	bh = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, an, i(0), 4))), base.Ui32(F), base.Ui32(F+1)))
	if F != bh {
		goto t
	}
	ao = 2147483647
	bi = Fn9368(m, an, ao)
	a = m.M
	ap = *I(p.Add(a, u(V)))
	if ap&ao == 0 {
		goto d
	}
	aq = ap
u:
	ar = 0
	Fn9503(m, am, ar, aq, ar)
	a = m.M
	as = *I(p.Add(a, u(V)))
	if as&2147483647 != 0 {
		aq = as
		goto u
	}
d:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[60]))), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l0+1740)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l0+1768)), 0, 4)))
	at = l0 + 1796
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	if bm == 0 {
		goto e
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 12, 4)))
	if bn == 0 {
		goto e
	}
	h = l0 + 1808
v:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	bo = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(G), base.Ui32(G|-2147483648)))
	if G != bo {
		goto v
	}
	H = l0 + 1804
w:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bp = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, H, i(0), 4))), base.Ui32(J), base.Ui32(J+1)))
	if J != bp {
		goto w
	}
	au = 2147483647
	bq = Fn9368(m, H, au)
	a = m.M
	av = *I(p.Add(a, u(h)))
	if av&au == 0 {
		goto e
	}
	aw = av
x:
	ax = 0
	Fn9503(m, h, ax, aw, ax)
	a = m.M
	ay = *I(p.Add(a, u(h)))
	if ay&2147483647 != 0 {
		aw = ay
		goto x
	}
e:
	Fn43703(m, l0+1856)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	bs = *I(p.Add(a, v(u(l0))+v(k[61])))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 32, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = o + 4
	bt = Fn9563(m, j, 0)
	a = m.M
	bu = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(bu)
	g = *I(p.Add(a, v(u(l0))+v(k[61])))
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 88, 4))) = l
	*B(p.Add(a, v(u(g))+84)) = b(l)
	bv = *I(p.Add(a, v(u(g))+48))
	q = *I(p.Add(a, v(u(g))+40))
	bw = base.B2i32(q < l)
	if q < l {
		goto y
	}
	K = q
z:
	if K < 1 {
		goto A
	}
	az = g + 44
	L = g + 76
	r = 1
B:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	if q < l {
		goto C
	}
	aA = az
D:
	aB = aA + r<<2 + -4
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	if aC == 0 {
		aE = L
		goto E
	}
	s = L
F:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if aD != 0 {
		s = aD + 16
		goto F
	}
	*I(p.Add(a, u(s))) = aC
	*I(p.Add(a, u(aB))) = 0
	aE = s
E:
	if r != K {
		L = aE
		r = r + 1
		goto B
	}
A:
	e = c + 20
	by = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if by == 0 {
		goto G
	}
	bz = *I(p.Add(a, v(u(e))+12))
	Fn44947(m, e, bz)
	a = m.M
	aF = 0
	*I(p.Add(a, v(u(e))+12)) = aF
	aG = *I(p.Add(a, v(u(e))+4))
	if aG == aF {
		goto g
	}
	aH = aG << 2
	if aH == 0 {
		goto g
	}
	bA = *I(p.Add(a, u(e)))
	base.MemoryFill(m, bA, i(0), aH)
g:
	*I(p.Add(a, v(u(e))+20)) = 0
G:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = bB
	aI = c + 48
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if f == 0 {
		goto H
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn44942(m, aI, bC)
	a = m.M
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn44942(m, aI, bD)
	a = m.M
	bE = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 43, 1))))
	if -1 < bE {
		goto I
	}
	bF = *I(p.Add(a, v(u(f))+32))
	bG = *I(p.Add(a, v(u(f))+40))
	Fn9018(m, bF, bG&2147483647)
	a = m.M
I:
	Fn9058(m, f)
	a = m.M
H:
	N = 0
	*I(p.Add(a, v(u(c))+52)) = N
	*I(p.Add(a, v(u(c))+48)) = c + 52
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = N
	aJ = *I(p.Add(a, v(u(l0))+v(k[61])))
	if aJ == N {
		goto J
	}
	bH = Fn44910(m, aJ)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	Fn9018(m, bH, 96)
	a = m.M
J:
	aK = 0
	bJ = *I(p.Add(a, v(u(c))+52))
	Fn44942(m, c+48, bJ)
	a = m.M
	bK = *I(p.Add(a, v(u(c))+32))
	Fn44947(m, c+20, bK)
	a = m.M
	aL = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = aK
	if aL == aK {
		goto K
	}
	Fn9058(m, aL)
	a = m.M
K:
	O = *I(p.Add(a, v(u(c))+4))
	if O == 0 {
		goto L
	}
	*I(p.Add(a, v(u(c))+8)) = O
	Fn9058(m, O)
	a = m.M
L:
	Fn9018(m, c, 64)
	a = m.M
	bL = 0
	*B(p.Add(a, u(o))) = b(bL)
M:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	aM = 0
	P = n & 2147483647
	if P == 1 {
		goto N
	}
	aN = n + -1
O:
	if P == 2147483647 {
		goto P
	}
	Q = aN
Q:
	bN = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), base.Ui32(n), base.Ui32(Q)))
	if n != bN {
		goto M
	}
	if Q != 0 {
		goto h
	}
	if bM != 0 {
		goto R
	}
	if -1 < n {
		goto h
	}
R:
	bO = Fn9368(m, j, P)
	a = m.M
h:
	Fn9018(m, o, 40)
	a = m.M
	bP = *I(p.Add(a, u(l0)))
	aO = bP
i:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 44, 4)))
	bR = m.T0[bQ].(func(*base.Module, i, i) i)(m, l0, 0)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14228, 4)))
	if R == 0 {
		goto S
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 4, 4)))
	m.T0[bV].(func(*base.Module, i))(m, R)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
S:
	t = *I(p.Add(a, v(u(l0))+v(k[62])))
	if t == 0 {
		goto T
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if aP == 0 {
		goto U
	}
	Fn9018(m, aP, 1120)
	a = m.M
U:
	aQ = *I(p.Add(a, u(t)))
	if aQ == 0 {
		goto V
	}
	Fn9018(m, aQ, 1120)
	a = m.M
V:
	Fn9018(m, t, 16)
	a = m.M
T:
	bX = *I(p.Add(a, v(u(l0))+v(k[63])))
	if -1 < bX {
		goto W
	}
	bY = *I(p.Add(a, v(u(l0))+v(k[64])))
	Fn9058(m, bY)
	a = m.M
W:
	bZ = *I(p.Add(a, v(u(l0))+v(k[65])))
	if -1 < bZ {
		goto X
	}
	b0 = *I(p.Add(a, v(u(l0))+v(k[66])))
	Fn9058(m, b0)
	a = m.M
X:
	w = *I(p.Add(a, v(u(l0))+v(k[51])))
	if w == 0 {
		goto Y
	}
	*I(p.Add(a, v(u(l0))+v(k[50]))) = w
	b1 = *I(p.Add(a, v(u(l0))+v(k[67])))
	Fn9018(m, w, b1-w)
	a = m.M
Y:
	b2 = *I(p.Add(a, v(u(l0))+v(k[68])))
	Fn45630(m, l0+8288, b2)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aR = *I(p.Add(a, v(u(l0))+v(k[69])))
	aS = 0
	*I(p.Add(a, v(u(l0))+v(k[69]))) = aS
	if aR == aS {
		goto Z
	}
	Fn9058(m, aR)
	a = m.M
Z:
	b4 = *I(p.Add(a, v(u(l0))+v(k[70])))
	if -1 < b4 {
		goto aa
	}
	b5 = *I(p.Add(a, v(u(l0))+v(k[71])))
	Fn9058(m, b5)
	a = m.M
aa:
	b6 = Fn45189(m, l0+8160)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = i(*S(p.Add(a, v(u(l0))+v(k[72]))))
	if -1 < b8 {
		goto ab
	}
	b9 = *I(p.Add(a, v(u(l0))+v(k[73])))
	ca = *I(p.Add(a, v(u(l0))+v(k[74])))
	Fn9018(m, b9, ca&2147483647)
	a = m.M
ab:
	cb = i(*S(p.Add(a, v(u(l0))+v(k[75]))))
	if -1 < cb {
		goto ac
	}
	cc = *I(p.Add(a, v(u(l0))+v(k[76])))
	cd = *I(p.Add(a, v(u(l0))+v(k[77])))
	Fn9018(m, cc, cd&2147483647)
	a = m.M
ac:
	ce = i(*S(p.Add(a, v(u(l0))+v(k[78]))))
	if -1 < ce {
		goto ad
	}
	cf = *I(p.Add(a, v(u(l0))+v(k[79])))
	cg = *I(p.Add(a, v(u(l0))+v(k[80])))
	Fn9018(m, cf, cg&2147483647)
	a = m.M
ad:
	ch = Fn43603(m, l0+1856)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = i(*S(p.Add(a, v(u(l0))+1731)))
	if -1 < cj {
		goto ae
	}
	ck = *I(p.Add(a, v(u(l0))+1720))
	cl = *I(p.Add(a, v(u(l0))+1728))
	Fn9018(m, ck, cl&2147483647)
	a = m.M
ae:
	cm = Fn45586(m, l0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	return cm
b:
	m.ExcPending = 0
	m.G0 = aV
	Fn8954(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
y:
	K = bv
	goto z
C:
	aA = bx
	goto D
N:
	aN = aM
	goto O
P:
	Q = aM
	goto Q
}
func Fn46376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, b, L, N, t, O, P, w, Q, c, R, T, U, V, W, x i
	var X, Y, y, Z, aa, z, ab, d, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, al, am, an, ao, k, ap, aq, l, ar, as, at, au, av, aw, A i
	var ax, ay, az, aA, B, aB, aC, aD, aE, n, aF, aG, aH, aI, aJ, aK i
	var aL, C, aM, aN, aO, aP, o, D, aQ, aR, aS, aT, aU, aV, aW, E i
	var aX, aY, aZ, a0, F, a1, G, a2, a3, a4, a5, a6, a7, q, a8, a9 i
	var r, ba, e, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, h, f, bl i
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, g, bw, bx i
	var by, bz, bA, bB, s, H, bC, bD, bE j
	_ = bm
	K = m.G0
	b = K - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+-148)), 0, 4)))
	t = l1 + N
	O = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 60, 4)))
	w = m.T0[P].(func(*base.Module, i) i)(m, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = Fn11138(m, b+20, 439765)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, w, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	x = 0
	if V == x {
		l = x
		goto d
	}
	X = *I(p.Add(a, u(l1)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+-148)), 0, 4)))
	y = l1 + Y
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 60, 4)))
	z = m.T0[aa].(func(*base.Module, i) i)(m, y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	d = Fn11138(m, b+8, 439765)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 52, 4)))
	af = m.T0[ae].(func(*base.Module, i, i, i) i)(m, z, d, b+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto g
	}
	if af != 0 {
		k = 0
		goto h
	}
	an = Fn46377(m, b+32, 414075)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	k = base.B2i32(an == 0)
h:
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ap {
		l = k
		goto d
	}
	aq = *I(p.Add(a, u(d)))
	Fn9058(m, aq)
	a = m.M
	l = k
d:
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ar {
		goto i
	}
	as = *I(p.Add(a, u(c)))
	Fn9058(m, as)
	a = m.M
i:
	at = *I(p.Add(a, u(l1)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 156, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	A = 0
	if l|(av^1) == A {
		g = A
		goto c
	}
	*I(p.Add(a, v(u(b))+8)) = 0
	ax = *I(p.Add(a, u(l1)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 232, 4)))
	az = m.T0[ay].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	B = *I(p.Add(a, u(l1)))
	if az != 0 {
		goto j
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 304, 4)))
	aC = m.T0[aB].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	if n == 0 {
		goto e
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 100, 4)))
	bA = m.T0[aG].(func(*base.Module, i) j)(m, n+32)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	s = bA
k:
	if s != -1 {
		H = s
		goto f
	}
l:
	g = 1
c:
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < bw {
		goto m
	}
	bx = *I(p.Add(a, v(u(b))+32))
	Fn9058(m, bx)
	a = m.M
m:
	m.G0 = b + 48
	return g
n:
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bu {
		g = h
		goto c
	}
	bv = *I(p.Add(a, u(f)))
	Fn9058(m, bv)
	a = m.M
	g = h
	goto c
a:
	br = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bs = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < bs {
		goto o
	}
	bt = *I(p.Add(a, v(u(b))+32))
	Fn9058(m, bt)
	a = m.M
o:
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
	return 0
b:
	ak = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < al {
		goto p
	}
	am = *I(p.Add(a, u(c)))
	Fn9058(m, am)
	a = m.M
p:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
	goto a
g:
	ah = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ai {
		goto q
	}
	aj = *I(p.Add(a, u(d)))
	Fn9058(m, aj)
	a = m.M
q:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto b
r:
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < bj {
		goto s
	}
	bk = *I(p.Add(a, u(e)))
	Fn9058(m, bk)
	a = m.M
s:
	h = 0
	if be == h {
		g = h
		goto c
	}
	f = Fn11138(m, b+20, 362799)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn46407(m, r, f, l2)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto t
	}
	goto n
f:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	a6 = Fn46965(m, a5, H, b+8)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(b))+8))
	if a6|base.B2i32(q == 0) != 0 {
		goto l
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 64, 4)))
	r = m.T0[a9].(func(*base.Module, i) i)(m, q)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	e = Fn11138(m, b+20, 362799)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 40, 4)))
	be = m.T0[bd].(func(*base.Module, i, i) i)(m, r, e)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto u
	}
	goto r
e:
	H = 0
	goto f
j:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 336, 4)))
	aJ = m.T0[aI].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	if C == 0 {
		goto e
	}
	aM = *I(p.Add(a, u(l1)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 264, 4)))
	aO = m.T0[aN].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	o = C + 32
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if aO != 0 {
		goto v
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 4)))
	aR = m.T0[aQ].(func(*base.Module, i) i)(m, o)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	F = aR
w:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 60, 4)))
	bB = m.T0[a3].(func(*base.Module, i) j)(m, G+4)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	s = bB
	goto k
v:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 156, 4)))
	aU = m.T0[aT].(func(*base.Module, i) i)(m, o)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 144, 4)))
	aZ = m.T0[aY].(func(*base.Module, i) i)(m, E+32)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	F = aZ
	goto w
u:
	bg = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < bh {
		goto x
	}
	bi = *I(p.Add(a, u(e)))
	Fn9058(m, bi)
	a = m.M
x:
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	goto a
t:
	bo = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bp {
		goto y
	}
	bq = *I(p.Add(a, u(f)))
	Fn9058(m, bq)
	a = m.M
y:
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto a
}
func Fn48038(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, s, c, y, z, A, e, B, f, C, w, D, E, F, G i
	var H, K, L, N, O, P, Q, g, R, h, T, U, V, W, X, Y i
	var Z, aa, ab, ac, ad, ae, k, af, l, ag, ah, ai, aj, ak, al, am i
	var an, ao, ap, aq, ar, n, as, o, at, au, av, aw, ax, ay, az, aA i
	var aB, aC, aD, aE, q, aF, aG, aH, aI, aJ, aK, aL, r, aM, aN, aO i
	var aP, aQ, aR, aS, d, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var t, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb j
	_ = z
	x = m.G0
	b = x - 32
	m.G0 = b
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = t
	*I(p.Add(a, v(u(l0))+4)) = 11028624
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	*I(p.Add(a, v(u(l0))+20)) = l0 + 24
	*I(p.Add(a, v(u(l0))+32)) = l0 + 36
	s = l0 + 44
	base.MemoryFill(m, s, i(0), i(38))
	*I(p.Add(a, u(l0))) = 11029060
	c = l0 + 4
	Fn48039(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn12400(m, l0+8, 18388524)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = Fn11138(m, b+20, 928405)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = Fn11138(m, b+8, 405079)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	w = 0
	Fn48023(m, c, w, e, f, w)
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
	g = Fn11138(m, b+20, 929896)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = Fn11138(m, b+8, 405223)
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
	k = Fn11138(m, b+20, 846995)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	l = Fn11138(m, b+8, 81131)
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
	n = Fn11138(m, b+20, 861871)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	o = Fn11138(m, b+8, 329692)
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
	q = Fn11138(m, b+20, 167731)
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
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aK {
		goto s
	}
	aL = *I(p.Add(a, u(q)))
	Fn9058(m, aL)
	a = m.M
s:
	r = Fn11138(m, b+20, 1527618)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn25388(m, s, r)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto t
	}
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aZ {
		goto u
	}
	a0 = *I(p.Add(a, u(r)))
	Fn9058(m, a0)
	a = m.M
u:
	m.G0 = b + 32
	return l0
a:
	aR = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11029108
	aS = m.G0
	d = aS - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11028624
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < aT {
		goto v
	}
	aU = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, aU)
	a = m.M
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l0 + 56
	Fn23093(m, d+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + 44
	Fn23093(m, d+12)
	a = m.M
	aV = *I(p.Add(a, v(u(c))+32))
	Fn46651(m, l0+32, aV)
	a = m.M
	aW = *I(p.Add(a, v(u(c))+20))
	Fn46652(m, l0+20, aW)
	a = m.M
	*I(p.Add(a, u(c))) = 11028864
	aX = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < aX {
		goto w
	}
	aY = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, aY)
	a = m.M
w:
	m.G0 = d + 16
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	return 0
b:
	H = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < K {
		goto x
	}
	L = *I(p.Add(a, u(e)))
	Fn9058(m, L)
	a = m.M
x:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
f:
	E = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < F {
		goto y
	}
	G = *I(p.Add(a, u(f)))
	Fn9058(m, G)
	a = m.M
y:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto b
c:
	Y = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < Z {
		goto z
	}
	aa = *I(p.Add(a, u(g)))
	Fn9058(m, aa)
	a = m.M
z:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
i:
	V = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < W {
		goto A
	}
	X = *I(p.Add(a, u(h)))
	Fn9058(m, X)
	a = m.M
A:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto c
d:
	al = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < am {
		goto B
	}
	an = *I(p.Add(a, u(k)))
	Fn9058(m, an)
	a = m.M
B:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto a
l:
	ai = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aj {
		goto C
	}
	ak = *I(p.Add(a, u(l)))
	Fn9058(m, ak)
	a = m.M
C:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto d
e:
	ay = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < az {
		goto D
	}
	aA = *I(p.Add(a, u(n)))
	Fn9058(m, aA)
	a = m.M
D:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto a
o:
	av = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aw {
		goto E
	}
	ax = *I(p.Add(a, u(o)))
	Fn9058(m, ax)
	a = m.M
E:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto e
r:
	aH = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aI {
		goto F
	}
	aJ = *I(p.Add(a, u(q)))
	Fn9058(m, aJ)
	a = m.M
F:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto a
t:
	aO = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aP {
		goto G
	}
	aQ = *I(p.Add(a, u(r)))
	Fn9058(m, aQ)
	a = m.M
G:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto a
}
func Fn48080(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, t, c, y, z, A, e, B, f, C, w, D, E, F, G i
	var H, K, L, N, O, P, Q, g, R, h, T, U, V, W, X, Y i
	var Z, aa, ab, ac, ad, ae, k, af, l, ag, ah, ai, aj, ak, al, am i
	var an, ao, ap, aq, ar, n, as, o, at, au, av, aw, ax, ay, az, aA i
	var aB, aC, aD, aE, q, aF, aG, aH, aI, aJ, aK, aL, r, aM, aN, aO i
	var aP, aQ, aR, aS, d, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var s, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb j
	_ = z
	x = m.G0
	b = x - 32
	m.G0 = b
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = s
	*I(p.Add(a, v(u(l0))+4)) = 11028624
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	*I(p.Add(a, v(u(l0))+20)) = l0 + 24
	*I(p.Add(a, v(u(l0))+32)) = l0 + 36
	t = l0 + 44
	base.MemoryFill(m, t, i(0), i(38))
	*I(p.Add(a, u(l0))) = 11029940
	c = l0 + 4
	Fn48081(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn12400(m, l0+8, 18388660)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = Fn11138(m, b+20, 930948)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = Fn11138(m, b+8, 930948)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	w = 0
	Fn48023(m, c, w, e, f, w)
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
	g = Fn11138(m, b+20, 930565)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = Fn11138(m, b+8, 930565)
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
	k = Fn11138(m, b+20, 929411)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	l = Fn11138(m, b+8, 929411)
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
	n = Fn11138(m, b+20, 866841)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	o = Fn11138(m, b+8, 866841)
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
	q = Fn11138(m, b+20, 166472)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn25388(m, t, q)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto r
	}
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aK {
		goto s
	}
	aL = *I(p.Add(a, u(q)))
	Fn9058(m, aL)
	a = m.M
s:
	r = Fn11138(m, b+20, 1451724)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn25388(m, l0+56, r)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto t
	}
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aZ {
		goto u
	}
	a0 = *I(p.Add(a, u(r)))
	Fn9058(m, a0)
	a = m.M
u:
	m.G0 = b + 32
	return l0
a:
	aR = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11029988
	aS = m.G0
	d = aS - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11028624
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < aT {
		goto v
	}
	aU = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, aU)
	a = m.M
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l0 + 56
	Fn23093(m, d+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + 44
	Fn23093(m, d+12)
	a = m.M
	aV = *I(p.Add(a, v(u(c))+32))
	Fn46651(m, l0+32, aV)
	a = m.M
	aW = *I(p.Add(a, v(u(c))+20))
	Fn46652(m, l0+20, aW)
	a = m.M
	*I(p.Add(a, u(c))) = 11028864
	aX = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < aX {
		goto w
	}
	aY = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, aY)
	a = m.M
w:
	m.G0 = d + 16
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	return 0
b:
	H = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < K {
		goto x
	}
	L = *I(p.Add(a, u(e)))
	Fn9058(m, L)
	a = m.M
x:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto a
f:
	E = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < F {
		goto y
	}
	G = *I(p.Add(a, u(f)))
	Fn9058(m, G)
	a = m.M
y:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto b
c:
	Y = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < Z {
		goto z
	}
	aa = *I(p.Add(a, u(g)))
	Fn9058(m, aa)
	a = m.M
z:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
i:
	V = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < W {
		goto A
	}
	X = *I(p.Add(a, u(h)))
	Fn9058(m, X)
	a = m.M
A:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto c
d:
	al = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < am {
		goto B
	}
	an = *I(p.Add(a, u(k)))
	Fn9058(m, an)
	a = m.M
B:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto a
l:
	ai = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aj {
		goto C
	}
	ak = *I(p.Add(a, u(l)))
	Fn9058(m, ak)
	a = m.M
C:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto d
e:
	ay = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < az {
		goto D
	}
	aA = *I(p.Add(a, u(n)))
	Fn9058(m, aA)
	a = m.M
D:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto a
o:
	av = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aw {
		goto E
	}
	ax = *I(p.Add(a, u(o)))
	Fn9058(m, ax)
	a = m.M
E:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto e
r:
	aH = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aI {
		goto F
	}
	aJ = *I(p.Add(a, u(q)))
	Fn9058(m, aJ)
	a = m.M
F:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto a
t:
	aO = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aP {
		goto G
	}
	aQ = *I(p.Add(a, u(r)))
	Fn9058(m, aQ)
	a = m.M
G:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto a
}
func Fn48106(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, t, c, z, A, B, e, C, f, D, x, E, F, G, H i
	var K, L, N, O, P, Q, R, g, T, h, U, V, W, X, Y, Z i
	var aa, ab, ac, ad, ae, af, k, ag, ah, ai, aj, ak, al, am, l, an i
	var ao, ap, aq, ar, as, at, n, au, s, av, aw, ax, ay, az, aA, o i
	var aB, aC, aD, aE, aF, aG, aH, q, aI, aJ, aK, aL, aM, aN, aO, r i
	var aP, aQ, aR, aS, aT, aU, aV, d, aW, aX, aY, aZ, a0, a1, a2, a3 i
	var w, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be j
	_ = A
	y = m.G0
	b = y - 32
	m.G0 = b
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = w
	*I(p.Add(a, v(u(l0))+4)) = 11028624
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	*I(p.Add(a, v(u(l0))+20)) = l0 + 24
	*I(p.Add(a, v(u(l0))+32)) = l0 + 36
	t = l0 + 44
	base.MemoryFill(m, t, i(0), i(38))
	*I(p.Add(a, u(l0))) = 11030504
	c = l0 + 4
	Fn48107(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn12400(m, l0+8, 18388740)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = Fn11138(m, b+20, 953040)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = Fn11138(m, b+8, 1472925)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	x = 0
	Fn48023(m, c, x, e, f, x)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < O {
		goto e
	}
	P = *I(p.Add(a, u(f)))
	Fn9058(m, P)
	a = m.M
e:
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < Q {
		goto f
	}
	R = *I(p.Add(a, u(e)))
	Fn9058(m, R)
	a = m.M
f:
	g = Fn11138(m, b+20, 889057)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = Fn11138(m, b+8, 404465)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	Fn48023(m, c, 1, g, h, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto g
	}
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ac {
		goto h
	}
	ad = *I(p.Add(a, u(h)))
	Fn9058(m, ad)
	a = m.M
h:
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ae {
		goto i
	}
	af = *I(p.Add(a, u(g)))
	Fn9058(m, af)
	a = m.M
i:
	k = Fn11138(m, b+20, 150949)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn25388(m, t, k)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto j
	}
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < al {
		goto k
	}
	am = *I(p.Add(a, u(k)))
	Fn9058(m, am)
	a = m.M
k:
	l = Fn11138(m, b+20, 456649)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn25388(m, t, l)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto l
	}
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < as {
		goto m
	}
	at = *I(p.Add(a, u(l)))
	Fn9058(m, at)
	a = m.M
m:
	n = Fn11138(m, b+20, 870865)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	s = l0 + 56
	Fn25388(m, s, n)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto n
	}
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < az {
		goto o
	}
	aA = *I(p.Add(a, u(n)))
	Fn9058(m, aA)
	a = m.M
o:
	o = Fn11138(m, b+20, 1493744)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn25388(m, s, o)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto p
	}
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aG {
		goto q
	}
	aH = *I(p.Add(a, u(o)))
	Fn9058(m, aH)
	a = m.M
q:
	q = Fn11138(m, b+20, 1492322)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn25388(m, s, q)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto r
	}
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aN {
		goto s
	}
	aO = *I(p.Add(a, u(q)))
	Fn9058(m, aO)
	a = m.M
s:
	r = Fn11138(m, b+20, 1477001)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn25388(m, s, r)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto t
	}
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a2 {
		goto u
	}
	a3 = *I(p.Add(a, u(r)))
	Fn9058(m, a3)
	a = m.M
u:
	m.G0 = b + 32
	return l0
a:
	aU = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11030552
	aV = m.G0
	d = aV - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11028624
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < aW {
		goto v
	}
	aX = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, aX)
	a = m.M
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l0 + 56
	Fn23093(m, d+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + 44
	Fn23093(m, d+12)
	a = m.M
	aY = *I(p.Add(a, v(u(c))+32))
	Fn46651(m, l0+32, aY)
	a = m.M
	aZ = *I(p.Add(a, v(u(c))+20))
	Fn46652(m, l0+20, aZ)
	a = m.M
	*I(p.Add(a, u(c))) = 11028864
	a0 = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < a0 {
		goto w
	}
	a1 = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, a1)
	a = m.M
w:
	m.G0 = d + 16
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	return 0
b:
	K = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < L {
		goto x
	}
	N = *I(p.Add(a, u(e)))
	Fn9058(m, N)
	a = m.M
x:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto a
d:
	F = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < G {
		goto y
	}
	H = *I(p.Add(a, u(f)))
	Fn9058(m, H)
	a = m.M
y:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto b
c:
	Z = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aa {
		goto z
	}
	ab = *I(p.Add(a, u(g)))
	Fn9058(m, ab)
	a = m.M
z:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto a
g:
	W = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < X {
		goto A
	}
	Y = *I(p.Add(a, u(h)))
	Fn9058(m, Y)
	a = m.M
A:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto c
j:
	ai = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aj {
		goto B
	}
	ak = *I(p.Add(a, u(k)))
	Fn9058(m, ak)
	a = m.M
B:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto a
l:
	ap = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aq {
		goto C
	}
	ar = *I(p.Add(a, u(l)))
	Fn9058(m, ar)
	a = m.M
C:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto a
n:
	aw = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < ax {
		goto D
	}
	ay = *I(p.Add(a, u(n)))
	Fn9058(m, ay)
	a = m.M
D:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto a
p:
	aD = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aE {
		goto E
	}
	aF = *I(p.Add(a, u(o)))
	Fn9058(m, aF)
	a = m.M
E:
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto a
r:
	aK = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aL {
		goto F
	}
	aM = *I(p.Add(a, u(q)))
	Fn9058(m, aM)
	a = m.M
F:
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
t:
	aR = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aS {
		goto G
	}
	aT = *I(p.Add(a, u(r)))
	Fn9058(m, aT)
	a = m.M
G:
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto a
}
func Fn50484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, c, e, G, H, n, K, w, L, x, N, O, P, Q, R, T i
	var o, U, y, V, z, W, X, Y, Z, A, aa, ab, ac, ad, k, s i
	var ae, af, ag, ah, ai, aj, ak, al, q, f, am, an, ao, ap, aq, ar i
	var as, at, au, av, aw, ax, l, t, ay, az, aA, aB, aC, aD, aE, aF i
	var r, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU i
	var aV, aW, aX, C, aY, aZ, a0, h, a1, a2, a3, a4, a5, a6, a7, a8 i
	var a9, ba, bb, bc, bd, D, E, be, bf, bg, bh, bi, bj, bk, bl, g i
	var bm, bn, d, bo, bp, bq, br, bs, bt i
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH j
	_, _, _, _, _, _ = K, U, W, bk, bq, bs
	F = m.G0
	c = F - 176
	m.G0 = c
	e = Fn23158(m, c+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 119, 1))))
	K = base.B2i32(n < 0)
	if n < 0 {
		goto h
	}
	w = l0 + 108
i:
	L = *I(p.Add(a, v(u(l0))+112))
	if n < 0 {
		goto j
	}
	x = n
k:
	N = Fn9639(m, e+8, w, x)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 64
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(P)
	Q = Fn9639(m, N, c+12, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 131, 1))))
	U = base.B2i32(o < 0)
	if o < 0 {
		goto l
	}
	y = l0 + 120
m:
	V = *I(p.Add(a, v(u(l0))+124))
	if o < 0 {
		goto n
	}
	z = o
o:
	W = Fn9639(m, Q, y, z)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	bu = *J(p.Add(a, v(u(l0))+8))
	Y = Fn47984(m, l1, 0, bu)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = 1
	if Y != 0 {
		d = A
		goto b
	}
	aa = Fn47988(m, l1, 2, l0+16, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		d = A
		goto b
	}
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 8)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 48, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if s == 0 {
		goto p
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 106, 1))))
	ag = ae & (af ^ -1)
	*B(p.Add(a, u(s))) = b(ag)
	ah = *I(p.Add(a, u(l1)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 48, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	q = aj
f:
	f = 1
	am = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 32, 4)))
	ao = m.T0[an].(func(*base.Module, i, j, i) i)(m, q, bv, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		d = f
		goto b
	}
	aq = *I(p.Add(a, u(l0)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 68, 4)))
	as = m.T0[ar].(func(*base.Module, i) i)(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn47988(m, l1, 2, as, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		d = f
		goto b
	}
	bw = j(*I(p.Add(a, v(u(l0))+32)))
	aw = *I(p.Add(a, u(l1)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 48, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if t == 0 {
		goto q
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 106, 1))))
	aA = ay & (az ^ -1)
	*B(p.Add(a, u(t))) = b(aA)
	aB = *I(p.Add(a, u(l1)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 48, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 12, 4)))
	r = aD
g:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 32, 4)))
	aI = m.T0[aH].(func(*base.Module, i, j, i) i)(m, r, bw, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		d = f
		goto b
	}
	aK = Fn47988(m, l1, 13, l0+72, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		d = f
		goto b
	}
	aM = Fn47988(m, l1, 14, l0+84, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		d = f
		goto b
	}
	aO = Fn47988(m, l1, 15, l0+96, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		d = f
		goto b
	}
	bx = j(*B(p.Add(a, v(u(l0))+44)))
	aQ = Fn47989(m, l1, 16, bx, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		d = f
		goto b
	}
	by = j(*I(p.Add(a, v(u(l0))+36)))
	aS = Fn47989(m, l1, 17, by, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		d = f
		goto b
	}
	aU = Fn47988(m, l1, 28, l0+144, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		d = f
		goto b
	}
	bz = j(*I(p.Add(a, v(u(l0))+40)))
	aW = Fn47989(m, l1, 18, bz, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		d = f
		goto b
	}
	C = 12
	Fn23159(m, c+C, e+C, c+175)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn47988(m, l1, 19, c+12, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	h = 1
	if aZ != 0 {
		g = h
		goto d
	}
	bA = *J(p.Add(a, v(u(l0))+48))
	a1 = Fn47985(m, l1, 20, bA, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto c
	}
	if a1 != 0 {
		g = h
		goto d
	}
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 8)))
	a3 = Fn47985(m, l1, 21, bB, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto c
	}
	if a3 != 0 {
		g = h
		goto d
	}
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8)))
	a5 = Fn47985(m, l1, 22, bC, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	if a5 != 0 {
		g = h
		goto d
	}
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 8)))
	a7 = Fn47985(m, l1, 23, bD, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	if a7 != 0 {
		g = h
		goto d
	}
	bE = *J(p.Add(a, v(u(l0))+56))
	a9 = Fn47985(m, l1, 24, bE, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	if a9 != 0 {
		g = h
		goto d
	}
	bF = *J(p.Add(a, v(u(l0))+64))
	bb = Fn47985(m, l1, 25, bF, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
	if bb != 0 {
		g = h
		goto d
	}
	bd = *I(p.Add(a, v(u(l0))+136))
	D = i(*S(p.Add(a, v(u(l0))+143)))
	if D < 0 {
		goto r
	}
	E = D
s:
	be = Fn47988(m, l1, 26, l0+132, base.B2i32(E == 0))
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto c
	}
	g = be
d:
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < bm {
		d = g
		goto b
	}
	bn = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, bn)
	a = m.M
	d = g
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4))) = 10274716
	*I(p.Add(a, u(e))) = 10274676
	*I(p.Add(a, v(u(e))+12)) = 10275044
	*I(p.Add(a, v(u(e))+8)) = 10274696
	bo = i(*S(p.Add(a, v(u(e))+55)))
	if -1 < bo {
		goto t
	}
	bp = *I(p.Add(a, v(u(e))+44))
	Fn9058(m, bp)
	a = m.M
t:
	*I(p.Add(a, v(u(e))+12)) = 9686480
	bq = Fn8423(m, e+16)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto e
	}
	bs = Fn8075(m, e+64)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto e
	}
	m.G0 = c + 176
	return d
a:
	bj = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bk = Fn23160(m, e)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto e
	}
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
e:
	return 0
h:
	w = H
	goto i
j:
	x = L
	goto k
l:
	y = T
	goto m
n:
	z = V
	goto o
p:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 1))))
	if ak != 1 {
		q = k
		goto f
	}
	al = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 17, 1))) = b(al)
	q = k
	goto f
q:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 1))))
	if aE != 1 {
		r = l
		goto g
	}
	aF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 17, 1))) = b(aF)
	r = l
	goto g
c:
	bg = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < bh {
		goto u
	}
	bi = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, bi)
	a = m.M
u:
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(bG)
		m.ExcPending = 1
	}
	goto a
r:
	E = bd
	goto s
}
func Fn51876(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, ae, af, g, ag, ah, ai, L, aj, q, N, n, O, ak, P i
	var h, Q, al, r, am, s, an, ao, ap, aq, ar, as, d, at, f, au i
	var av, t, R, aw, w, T, ax, x, U, o, V, y, W, z, ay, A i
	var C, az, D, E, aA, aB, aC, aD, aE, aF, aG, l, aH, aI, aJ, aK i
	var aL, aM, F, aN, aO, aP, X, aQ, aR, aS, aT, aU, aV, aW, aX, Y i
	var aY, aZ, a0, a1, a2, a3, a4, c, a5, a6, a7, a8, a9, ba, bb, G i
	var bc, bd, be, Z, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, aa i
	var bq, br, bs, e, bt, bu, bv, ab, H, ac, bw, bx, by, bz, bA, K i
	var bB, bC, bD, bE j
	_, _, _ = aA, aD, bz
	ad = m.G0
	b = ad - 48
	m.G0 = b
	ae = *I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA32(m, u(ae), 12, 16)))
	g = m.T0[af].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA32(m, u(g), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA32(m, u(ah), 0, 4)))
	L = m.T0[ai].(func(*base.Module, i) i)(m, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	q = l1 + 16
	N = *I(p.Add(a, base.MemoryEA32(m, u(l1+12), 4, 8)))
	if N == 0 {
		goto g
	}
	n = N
	O = q
m:
	ak = Fn25398(m, n+16, L)
	a = m.M
	P = base.I32_extend8_s(ak)
	if P < 0 {
		goto n
	}
	h = n
o:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(u(P)>>29)&4)), 0, 4)))
	if Q != 0 {
		n = Q
		O = h
		goto m
	}
	if h == q {
		goto g
	}
	al = Fn25398(m, L, h+16)
	a = m.M
	if -1 < base.I32_extend8_s(al) {
		r = h
		goto p
	}
g:
	r = q
p:
	if r != l1+16 {
		goto q
	}
	s = 0
r:
	an = *I(p.Add(a, u(l0)))
	ao = *I(p.Add(a, base.MemoryEA32(m, u(an), 44, 48)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto h
	}
	ar = *I(p.Add(a, u(l0)))
	as = *I(p.Add(a, base.MemoryEA32(m, u(ar), 48, 52)))
	d = m.T0[as].(func(*base.Module, i) i)(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if d != 0 {
		goto s
	}
	f = Fn9626(m, b+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	av = *I(p.Add(a, base.MemoryEA32(m, u(f), 0, 4)))
	t = 0
	R = Fn64572(m, av, 65536, t, t)
	a = m.M
	if R == t {
		goto t
	}
	*J(p.Add(a, base.MemoryEA32(m, u(R), 0, 8))) = 1
t:
	aw = *I(p.Add(a, u(f)))
	w = 0
	T = Fn64572(m, aw, 2, w, w)
	a = m.M
	if T == w {
		goto u
	}
	*J(p.Add(a, base.MemoryEA32(m, u(T), 0, 8))) = 10029
u:
	ax = *I(p.Add(a, u(f)))
	x = 0
	U = Fn64572(m, ax, 128, x, x)
	a = m.M
	if U == x {
		goto v
	}
	*J(p.Add(a, base.MemoryEA32(m, u(U), 0, 8))) = 94
v:
	o = 50
w:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[81]))), 0, 1))))
	if V == 47 {
		goto i
	}
	if V == 92 {
		goto i
	}
	y = -1
	W = o + y
	if W != y {
		o = W
		goto w
	}
	z = y
x:
	ay = *I(p.Add(a, u(f)))
	A = 0
	C = Fn64572(m, ay, 64, A, A)
	a = m.M
	if C == A {
		goto y
	}
	*I(p.Add(a, base.MemoryEA32(m, u(C), 4, 8))) = 49 - z
	*I(p.Add(a, u(C))) = z + 511820
y:
	az = *I(p.Add(a, u(f)))
	D = 0
	E = Fn64572(m, az, 256, D, D)
	a = m.M
	if E == D {
		goto z
	}
	*I(p.Add(a, base.MemoryEA32(m, u(E), 4, 8))) = 5
	*I(p.Add(a, u(E))) = 387184
z:
	aA = Fn9627(m, f, 10029, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto A
	}
	bz = Fn9629(m, f)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
e:
	K = 1
j:
	m.G0 = b + 48
	return K
q:
	am = *I(p.Add(a, base.MemoryEA32(m, u(r), 28, 32)))
	s = am
	goto r
a:
	return 0
n:
	h = O
	goto o
k:
	bw = *I(p.Add(a, base.MemoryEA32(m, u(d), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA32(m, u(bw), 12, 16)))
	m.T0[bx].(func(*base.Module, i))(m, d)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	K = ac
	goto j
f:
	Fn9018(m, l, 4)
	a = m.M
	ac = H
	goto k
l:
	H = 1
	goto f
B:
	ab = 1
	if l == 0 {
		ac = ab
		goto k
	}
	H = ab
	goto f
h:
	c = Fn48001(m, s)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *I(p.Add(a, u(l0)))
	a7 = *I(p.Add(a, base.MemoryEA32(m, u(a6), 28, 32)))
	a8 = m.T0[a7].(func(*base.Module, i, i) i)(m, l0, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		e = c
		goto b
	}
	if a8 == 0 {
		goto C
	}
	ba = *I(p.Add(a, u(g)))
	bb = *I(p.Add(a, base.MemoryEA32(m, u(ba), 0, 4)))
	G = m.T0[bb].(func(*base.Module, i) i)(m, g)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		e = c
		goto b
	}
	bd = *I(p.Add(a, base.MemoryEA32(m, u(G), 0, 4)))
	be = i(*S(p.Add(a, base.MemoryEA32(m, u(G), 11, 12))))
	if be < 0 {
		goto D
	}
	Z = G
E:
	*I(p.Add(a, base.MemoryEA32(m, u(b), 0, 4))) = Z
	Fn52178(m, 3507, 0, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		e = c
		goto b
	}
	if c == 0 {
		goto e
	}
F:
	Fn51877(m, c)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto e
G:
	a2 = *I(p.Add(a, base.MemoryEA32(m, u(d), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA32(m, u(a2), 12, 16)))
	m.T0[a3].(func(*base.Module, i))(m, d)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto h
d:
	aY = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if d == 0 {
		goto H
	}
	aZ = *I(p.Add(a, base.MemoryEA32(m, u(d), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA32(m, u(aZ), 12, 16)))
	m.T0[a0].(func(*base.Module, i))(m, d)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
H:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto a
s:
	*I(p.Add(a, base.MemoryEA32(m, u(b), 32, 36))) = 0
	aF = Fn48000(m, s, d, b+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(b))+32))
	if aF != 0 {
		goto B
	}
	if l == 0 {
		goto G
	}
	aH = *I(p.Add(a, u(l0)))
	aI = *I(p.Add(a, base.MemoryEA32(m, u(aH), 28, 32)))
	aJ = m.T0[aI].(func(*base.Module, i, i) i)(m, l0, l)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	if aJ == 0 {
		goto I
	}
	aL = *I(p.Add(a, u(g)))
	aM = *I(p.Add(a, base.MemoryEA32(m, u(aL), 0, 4)))
	F = m.T0[aM].(func(*base.Module, i) i)(m, g)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	aO = *I(p.Add(a, base.MemoryEA32(m, u(F), 0, 4)))
	aP = i(*S(p.Add(a, base.MemoryEA32(m, u(F), 11, 12))))
	if aP < 0 {
		goto J
	}
	X = F
K:
	*I(p.Add(a, v(u(b))+16)) = X
	Fn52178(m, 3507, 0, b+16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	goto l
i:
	z = o
	goto x
A:
	aC = i(m.ExcTag)
	bB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aD = Fn9629(m, f)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto d
	}
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(bB)
		m.ExcPending = 1
	}
	goto d
c:
	aX = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = *I(p.Add(a, base.MemoryEA32(m, u(b), 32, 36)))
	if Y == 0 {
		goto L
	}
	Fn9018(m, Y, 4)
	a = m.M
L:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	goto d
I:
	aR = Fn47982(m, l)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	if aR != 0 {
		goto l
	}
	aT = *I(p.Add(a, u(l0)))
	aU = *I(p.Add(a, base.MemoryEA32(m, u(aT), 36, 40)))
	aV = m.T0[aU].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	H = aV
	goto f
J:
	X = aO
	goto K
b:
	bt = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if e == 0 {
		goto M
	}
	Fn51877(m, e)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
M:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
	goto a
C:
	bg = Fn47995(m, c)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		e = c
		goto b
	}
	if bg != 0 {
		goto F
	}
	bi = *I(p.Add(a, u(l0)))
	bj = *I(p.Add(a, base.MemoryEA32(m, u(bi), 52, 56)))
	m.T0[bj].(func(*base.Module, i, i))(m, l0, c)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		e = c
		goto b
	}
	Fn51877(m, c)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		e = c
		goto b
	}
	bm = *I(p.Add(a, u(l0)))
	bn = *I(p.Add(a, base.MemoryEA32(m, u(bm), 36, 40)))
	bo = m.T0[bn].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		e = 0
		goto b
	}
	if bo != 0 {
		goto e
	}
	aa = 0
	bq = *I(p.Add(a, u(l0)))
	br = *I(p.Add(a, base.MemoryEA32(m, u(bq), 56, 60)))
	m.T0[br].(func(*base.Module, i))(m, l0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		e = aa
		goto b
	}
	K = aa
	goto j
D:
	Z = bd
	goto E
}
func Fn52033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aU, n, ac, ad, ae, e, af, t, K, ag, w, L, aV, N, f, aW i
	var aX, O, P, o, ah, Q, g, c, x, y, h, q, ai, j, aj, aY i
	var ak, al, aZ, am, an, ao, a0, a1, ap, aq, z, ar, as, at, l, au i
	var a2, av, a3, aw, R, A, ax, r, T, U, C, ay, az, aA, aB, a4 i
	var V, W, X, D, aC, Y, Z, aa, E, aD, aE, aF, aG, aH, ab, aI i
	var d, a5, a6, aJ, aK, aL, a7, a8, aM, aN, F, aO, aP, aQ, s, a9 i
	var aR, ba, bb, G, aS, aT i
	aU = m.G0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	ad = l2 - l3
	ae = 9
	e = base.I32_div_s(ad, ae)
	af = -9
	t = e*af + ad
	K = 2
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(t<<(uint(K)%32)+i(k[82]))), 0, 4)))
	w = base.I32_div_s(l3, ae)
	L = w*af + l3
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(L<<(uint(K)%32)+i(k[82]))), 0, 4)))
	N = ag + (e+w)<<(uint(K)%32) + aV
	f = aU - (N+15)&-16
	if N == 0 {
		goto i
	}
	base.MemoryCopy(m, f, l0, N)
i:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	aX = aW ^ 128
	*B(p.Add(a, u(f))) = b(aX)
	O = 0
	P = e + base.B2i32(O < t)
	o = *I(p.Add(a, v(u(l1))+8))
	if w+base.B2i32(O < L)+P <= o {
		g = t
		c = f
		x = e
		y = w
		h = L
		q = O
		goto d
	}
	if o < P {
		goto j
	}
	g = t
	c = f
	x = e
	y = o - P
	h = 0
	q = 1
d:
	ai = -1
	j = ac>>7 ^ ai
	aj = 9
	*I(p.Add(a, v(u(l1))+4)) = y*aj + h
	*I(p.Add(a, u(l1))) = x*aj + g
	aY = i(u((ac^ai)&128) >> 7)
	*B(p.Add(a, v(u(l1))+12)) = b(aY)
	if g == 0 {
		aw = c
		goto e
	}
	ak = g << 2
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(k[82]))), 0, 4)))
	switch al + -1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	default:
		l = 0
	}
a:
	au = l ^ j
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = au
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ak+i(k[83]))), 0, 4)))
	if u(a2) <= u(au) {
		goto f
	}
	av = c + al
	if l4 != 0 {
		goto o
	}
	if l == j {
		goto p
	}
o:
	R = n + 4
	A = av
q:
	ax = x << 2
	if ax == 0 {
		X = R
		D = A
		goto r
	}
	r = R
	T = A
s:
	U = 8
	C = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	ay = 24
	az = 65280
	aA = C<<(uint(ay)%32) | C&az<<(uint(U)%32) | (i(u(C)>>(uint(U)%32))&az | i(u(C)>>(uint(ay)%32)))
	aB = aA ^ j
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = aB
	if 999999999 < u(aB) {
		G = U
		goto b
	}
	if u(n) < u(r) {
		goto g
	}
	if l4 != 0 {
		goto g
	}
	if aA == j {
		goto t
	}
g:
	V = r + 4
u:
	W = T + 4
	if u(W) < u(A+ax) {
		r = V
		T = W
		goto s
	}
	X = V
	D = W
r:
	aC = y << 2
	if aC == 0 {
		aI = X
		d = D
		goto v
	}
	Y = X
	Z = D
w:
	aa = 8
	E = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aD = 24
	aE = 65280
	aF = E<<(uint(aD)%32) | E&aE<<(uint(aa)%32) | (i(u(E)>>(uint(aa)%32))&aE | i(u(E)>>(uint(aD)%32))) ^ j
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = aF
	if 999999999 < u(aF) {
		G = aa
		goto b
	}
	aG = 4
	aH = Y + aG
	ab = Z + aG
	if u(ab) < u(D+aC) {
		Y = aH
		Z = ab
		goto w
	}
	aI = aH
	d = ab
v:
	if h == 0 {
		goto x
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2+i(k[82]))), 0, 4)))
	switch a5 + -1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	default:
		s = 0
	}
c:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u((9-h)<<2+i(k[84]))), 0, 4)))
	aR = (s ^ j) * a9
	*I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4))) = aR
	if 999999999 < u(aR) {
		goto f
	}
x:
	ba = *I(p.Add(a, u(l1)))
	if ba == 0 {
		goto C
	}
	return q
j:
	ah = 2
	Q = 0
	g = Q
	c = f + ag + (e-o)<<(uint(ah)%32)
	x = o
	y = Q
	h = Q
	q = ah
	goto d
h:
	return aT
b:
	aS = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = aS
	*B(p.Add(a, v(u(l1))+12)) = b(aS)
	*J(p.Add(a, u(l1))) = 1
	aT = G
	goto h
f:
	G = 8
	goto b
e:
	R = n
	A = aw
	goto q
n:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ar = 24
	as = 65280
	at = 8
	l = z<<(uint(ar)%32) | z&as<<(uint(at)%32) | (i(u(z)>>(uint(at)%32))&as | i(u(z)>>(uint(ar)%32)))
	goto a
m:
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	a1 = i(*B(p.Add(a, v(u(c))+1)))
	ap = ao&255<<16 | a0 | a1<<8
	if ao < 0 {
		goto D
	}
	aq = ap
E:
	l = aq
	goto a
l:
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	an = 8
	l = base.I32_extend16_s(am<<(uint(an)%32) | i(u(am)>>(uint(an)%32)))
	goto a
k:
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	l = aZ
	goto a
D:
	aq = ap | -16777216
	goto E
p:
	a3 = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = a3 - g
	aw = av
	goto e
t:
	a4 = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = a4 + -9
	V = r
	goto u
B:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aO = 24
	aP = 65280
	aQ = 8
	s = F<<(uint(aO)%32) | F&aP<<(uint(aQ)%32) | (i(u(F)>>(uint(aQ)%32))&aP | i(u(F)>>(uint(aO)%32)))
	goto c
A:
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	a8 = i(*B(p.Add(a, v(u(d))+1)))
	aM = aL&255<<16 | a7 | a8<<8
	if aL < 0 {
		goto F
	}
	aN = aM
G:
	s = aN
	goto c
z:
	aJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	aK = 8
	s = base.I32_extend16_s(aJ<<(uint(aK)%32) | i(u(aJ)>>(uint(aK)%32)))
	goto c
y:
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	s = a6
	goto c
F:
	aN = aM | -16777216
	goto G
C:
	bb = *I(p.Add(a, v(u(l1))+4))
	if bb != 0 {
		aT = q
		goto h
	}
	G = q
	goto b
}
func Fn52070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var at, bA, c, au, av, aw, ax, G, H, ay, az, J, r, bB, K, e i
	var aA, aB, bC, aC, aD, bD, bE, aE, L, aF, bF, n, aG, aH, bG, s i
	var f, N, aI, bH, aJ, aK, bI, aL, bJ, aM, O, t, P, Q, aN, R i
	var bK, aO, bL, bM, d, aP, aQ, bN, S, bO, aR, T, aS, aT, aU, w i
	var aV, U, aW, V, aX, bP, aY, W, aZ, a0, a1, x, a2, X, a3, Y i
	var a4, h, j, bQ, bR, y, bS, a5, Z, a6, a7, a8, z, a9, aa, ba i
	var ab, bb, bc, k, bT, bd, ac, ad, be, ae, af, bf, bg, ag, ah, bh i
	var l, g, A, bi, ai, bj, bk, bl, bm, aj, C, bn, o, ak, D, al i
	var bo, bp, am, bq, E, an, q, ao, ap, br, aq, bU, bV, bs, bt, bu i
	var bv, ar, as, F, bw, bx, bW, bX, bY, by, bZ, b0, b1, bz i
	_, _, _, _, _ = bL, bV, bX, bZ, b0
	at = 0
	bA = m.G0
	c = bA - 1040
	m.G0 = c
	au = c + 528
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if av == at {
		J = at
		goto p
	}
	aw = 0
	ax = av
	G = l1
q:
	if ax&255 == 47 {
		goto r
	}
	H = aw
s:
	ay = G + 1
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	if az != 0 {
		aw = H
		ax = az
		G = ay
		goto q
	}
	J = H
p:
	if J != 0 {
		goto t
	}
	r = 0
u:
	bB = Fn52068(m, au, l1, l1+r)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = bB - au
	if l4&1 != 0 {
		goto v
	}
	if r != 0 {
		goto w
	}
v:
	K = c + 528
	e = 0
x:
	aA = K + e
	if l2+510-l2 == e {
		goto y
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))) = b(aB)
	if aB != 0 {
		e = e + 1
		goto x
	}
z:
	if e == 0 {
		goto a
	}
	aC = K + e
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC+-1)), 0, 1))))
	if aD == 0 {
		goto h
	}
	if aD == 47 {
		goto h
	}
	bD = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))) = b(bD)
	bE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aC+1)), 0, 1))) = b(bE)
a:
	if l4&4 == 0 {
		goto A
	}
	aO = c + 528
	bL = Fn52138(m, aO, aO)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto e
	}
A:
	d = l1 + r
	if l4&256 != 0 {
		goto i
	}
	aP = 46
	aQ = Fn9470(m, d, aP)
	a = m.M
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 1))))
	if bN == aP {
		goto B
	}
	S = 0
C:
	if S == 0 {
		goto i
	}
	if l4&2 != 0 {
		h = l3
		j = S
		goto b
	}
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	aR = bO
	T = d
	aS = d
D:
	aT = aR & 255
	if aT == 32 {
		U = T
		goto E
	}
	if aT == 0 {
		goto F
	}
	aU = T
G:
	w = aU + 1
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if aV == 0 {
		goto H
	}
	if aV != 32 {
		aU = w
		goto G
	}
	U = w
E:
	aW = U
I:
	V = aW + 1
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if aX == 32 {
		aW = V
		goto I
	}
	aR = aX
	T = V
	aS = U
	goto D
r:
	H = G
	goto s
t:
	r = J - l1 + 1
	goto u
w:
	if l4&128 == 0 {
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, 0, 18399632, 4)))
	L = c + 528
J:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	if aF == 126 {
		goto K
	}
	if aF != 47 {
		goto f
	}
	goto a
y:
	bC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(K+e)), 0, 1))) = b(bC)
	goto z
h:
	goto a
f:
	n = 0
L:
	aG = c + 16 + n
	if n == 511 {
		goto M
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+528+n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))) = b(aH)
	if aH != 0 {
		n = n + 1
		goto L
	}
N:
	s = c + 528
	f = 0
O:
	N = s + f
	if l2+510-l2 == f {
		goto P
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(aI)
	if aI != 0 {
		f = f + 1
		goto O
	}
Q:
	if f == 0 {
		aM = s
		goto R
	}
	aJ = s + f
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ+-1)), 0, 1))))
	if aK == 0 {
		goto j
	}
	if aK == 47 {
		goto j
	}
	bI = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(bI)
	aL = aJ + 1
	bJ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))) = b(bJ)
	aM = aL
R:
	O = aM
S:
	t = O
	P = O - (c + 528) + -511
	Q = c + 16
T:
	if P == 0 {
		goto U
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(aN)
	R = 1
	if aN != 0 {
		t = t + R
		P = P + R
		Q = Q + R
		goto T
	}
	goto a
K:
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 1, 1))))
	if bF != 47 {
		goto f
	}
	if aE != 0 {
		L = aE
		goto J
	}
	goto f
M:
	bG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))) = b(bG)
	goto N
P:
	bH = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s+f)), 0, 1))) = b(bH)
	goto Q
j:
	O = N
	goto S
U:
	bK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(bK)
	goto a
e:
	return 0
b:
	bQ = Fn9478(m, c+528)
	a = m.M
	bR = Fn9478(m, h)
	a = m.M
	y = j - d
	if 255 < u(y) {
		goto V
	}
	if u(bQ+y+bR) < 512 {
		goto W
	}
V:
	if l4&64 != 0 {
		bz = 0
		goto X
	}
	bS = i(*B(p.Add(a, u(l1))))
	a5 = bS
	Z = l1
	a6 = l1
Y:
	a7 = a5 & 255
	if a7 == 32 {
		aa = Z
		goto k
	}
	if a7 == 0 {
		bs = a6
		goto Z
	}
	a8 = Z
aa:
	z = a8 + 1
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if a9 != 0 {
		goto ab
	}
	bs = z
Z:
	bt = bs - l1
	bu = 511
	if u(bt) < u(bu) {
		goto ac
	}
	bv = bu
ad:
	ar = l1
	as = bv
	F = l0
ae:
	if as == 0 {
		goto af
	}
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(bw)
	bx = 1
	if bw != 0 {
		ar = ar + bx
		as = as + -1
		F = F + bx
		goto ae
	}
l:
	if l4&32 == 0 {
		goto ag
	}
	bX = Fn52236(m, l0, l0, l4<<3&128)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto e
	}
g:
	bz = l0
X:
	m.G0 = c + 1040
	return bz
F:
	h = 9359917
	j = aS
	goto b
H:
	h = 9359917
	j = w
	goto b
i:
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	aY = bP
	W = d
	aZ = d
ah:
	a0 = aY & 255
	if a0 == 32 {
		X = W
		goto m
	}
	if a0 != 0 {
		goto ai
	}
	h = l3
	j = aZ
	goto b
B:
	S = aQ
	goto C
m:
	a3 = X
aj:
	Y = a3 + 1
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if a4 == 32 {
		a3 = Y
		goto aj
	}
	aY = a4
	W = Y
	aZ = X
	goto ah
ai:
	a1 = W
ak:
	x = a1 + 1
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if a2 == 0 {
		h = l3
		j = x
		goto b
	}
	if a2 != 32 {
		a1 = x
		goto ak
	}
	X = x
	goto m
W:
	if l0 != l1 {
		bc = d
		goto al
	}
	if y == 0 {
		goto am
	}
	base.MemoryCopy(m, c+16, d, y)
am:
	bc = c + 16
al:
	k = c + 528
	if (k^l0)&3 == 0 {
		goto an
	}
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	o = l0
	ak = k
	D = bT
n:
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(D)
	if D&255 != 0 {
		goto ao
	}
	an = o
o:
	q = an
	ao = d - j
	ap = bc
ap:
	if ao == 0 {
		goto aq
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(br)
	aq = 1
	if br != 0 {
		q = q + aq
		ao = ao + aq
		ap = ap + aq
		goto ap
	}
ar:
	bV = Fn9465(m, q, h)
	a = m.M
	goto l
k:
	ba = aa
as:
	ab = ba + 1
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	if bb == 32 {
		ba = ab
		goto as
	}
	a5 = bb
	Z = ab
	a6 = aa
	goto Y
at:
	aa = z
	goto k
ab:
	if a9 != 32 {
		a8 = z
		goto aa
	}
	goto at
d:
	an = E
	goto o
an:
	if k&3 == 0 {
		l = l0
		g = k
		goto c
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(bd)
	if bd != 0 {
		goto au
	}
	an = l0
	goto o
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bi = -2139062144
	if (16843008-A|A)&bi != bi {
		o = l
		ak = g
		D = A
		goto n
	}
	ai = l
	bj = g
	bk = A
av:
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = bk
	bl = 4
	bm = ai + bl
	aj = bj + bl
	C = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bn = -2139062144
	if (16843008-C|C)&bn == bn {
		ai = bm
		bj = aj
		bk = C
		goto av
	}
	o = bm
	ak = aj
	D = C
	goto n
au:
	ac = l0 + 1
	ad = c + 529
	if ad&3 == 0 {
		l = ac
		g = ad
		goto c
	}
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))) = b(be)
	if be == 0 {
		E = ac
		goto d
	}
	ae = l0 + 2
	af = c + 530
	if af&3 == 0 {
		l = ae
		g = af
		goto c
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))) = b(bf)
	if bf == 0 {
		E = ae
		goto d
	}
	bg = 3
	ag = l0 + bg
	ah = c + 531
	if ah&bg == 0 {
		l = ag
		g = ah
		goto c
	}
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))) = b(bh)
	if bh == 0 {
		E = ag
		goto d
	}
	l = l0 + 4
	g = c + 532
	goto c
ao:
	al = ak + 1
	bo = o
aw:
	bp = 1
	am = bo + bp
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))) = b(bq)
	if bq != 0 {
		al = al + bp
		bo = am
		goto aw
	}
	E = am
	goto d
aq:
	bU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(bU)
	goto ar
ac:
	bv = bt
	goto ad
af:
	bW = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(bW)
	goto l
ag:
	if l4&16 == 0 {
		goto g
	}
	by = c + 16
	bZ = Fn9465(m, by, l0)
	a = m.M
	b0 = Fn52233(m, l0, by, 0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto e
	}
	goto g
	goto g
}
func Fn53911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, c, ac, ad, e, ae, g, af, ag, ah, ai, aj, ak, al, am, an i
	var ao, ap, aq, ar, x, as, at, C, au, av, D, n, aw, ax, E, F i
	var G, ay, f, H, az, aA, aB, aC, aD, o, aE, aF, aG, aH, aI, aJ i
	var q, aK, y, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX i
	var K, aY, d, aZ, a0, a1, r, a2, a3, a4, a5, a6, a7, a8, a9, s i
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, l, bm, bn, bo i
	var bp, bq, t, z, L, h, N, O, w, P, Q, R, T, W, A, br j
	var X, Y, bs, Z, aa, bt, bu, bv, bw, bx j
	_, _, _, _, _, _, _, _, _, _ = aI, aL, aN, aP, aS, aY, a6, bi, bk, bu
	ab = m.G0
	c = ab - 208
	m.G0 = c
	if l1 != 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = 1076
	*I(p.Add(a, v(u(c))+196)) = 505635
	bp = *J(p.Add(a, v(u(c))+196))
	*J(p.Add(a, v(u(c))+24)) = bp
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, ac, c+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
k:
	e = Fn9646(m, c+184, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	g = Fn9646(m, c+32, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn54129(m, g, 0, c+204)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto l
	}
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < am {
		goto m
	}
	an = *I(p.Add(a, u(g)))
	ao = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, an, ao&2147483647)
	a = m.M
m:
	if ag == 0 {
		goto n
	}
	Fn54239(m, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
n:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if ar < 0 {
		goto o
	}
	x = e
p:
	t = Fn53912(m, x)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 40, 4)))
	Fn52871(m, c+32, C+16, c+204)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	L = 0
	h = 32
	N = j(v(t) >> (uint(h) % 64))
	O = j(v(z) >> (uint(h) % 64))
	w = 4294967295
	P = t & w
	Q = z & w
	R = P * Q
	T = j(v(R)>>(uint(h)%64)) + P*O
	W = T&w + N*Q
	*J(p.Add(a, v(u(c))+8)) = L*z + L*t + N*O + j(v(T)>>(uint(h)%64)) + j(v(W)>>(uint(h)%64))
	*J(p.Add(a, u(c))) = W<<(uint(h)%64) | R&w
	av = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	A = *J(p.Add(a, v(u(c))+32))
	br = *J(p.Add(a, v(u(c))+8))
	X = t - A*br
	if v(X) < v(A) {
		goto q
	}
	Y = A
r:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(av+base.I32_wrap_i64(X-Y)<<2)), 0, 4)))
	if D == 0 {
		goto s
	}
	n = D
t:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	ax = Fn9471(m, aw, x)
	a = m.M
	if ax == 0 {
		f = n
		goto u
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 88, 4)))
	if E != 0 {
		n = E
		goto t
	}
s:
	F = 0
	G = Fn54320(m, l0, 1, l3, F)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if G == 0 {
		d = F
		goto g
	}
	f = G
u:
	if l3 != 0 {
		goto e
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	if H == 0 {
		goto e
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 33, 1))))
	if az&4 == 0 {
		goto e
	}
	aA = i(*B(p.Add(a, v(u(f))+62)))
	if aA&16 == 0 {
		goto v
	}
	Fn53913(m, f)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
v:
	aC = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 413, 1))) = b(aC)
	if l1 != 0 {
		goto h
	}
	aD = 0
	o = *I(p.Add(a, k[85]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), u(aD))
	aE = base.AtomicLoad32_8u(m, o, i(28))
	if aE != 1 {
		goto h
	}
	aF = 0
	base.AtomicStore32_8(m, o, i(28), aF)
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	Fn57688(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = 0
	aJ = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[86])) = aJ + 1
h:
	q = Fn52838(m, c+32, 3, 12000)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 11150376
	y = q + 4
	aL = Fn9639(m, y, 1525203, 6)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto f
	}
	aN = Fn54262(m, y, f+20)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto f
	}
	aP = Fn9639(m, y, 89375, 52)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto f
	}
	bk = Fn59015(m, q)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto c
	}
	l = 0
d:
	bm = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < bm {
		goto w
	}
	bn = *I(p.Add(a, u(e)))
	bo = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, bn, bo&2147483647)
	a = m.M
w:
	m.G0 = c + 208
	return l
c:
	return 0
i:
	bi = 0
	bj = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[86])) = bj + 1
	l = d
	goto d
a:
	be = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < bf {
		goto x
	}
	bg = *I(p.Add(a, u(e)))
	bh = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, bg, bh&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	goto c
l:
	ai = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aj {
		goto y
	}
	ak = *I(p.Add(a, u(g)))
	al = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, ak, al&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
	goto a
o:
	x = aq
	goto p
g:
	if l1 != 0 {
		l = d
		goto d
	}
	if l2 == 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 62, 1))))
	if aZ&64 == 0 {
		goto b
	}
	bv = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(336), 8)))))
	if bv != 1 {
		goto b
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	if a0 == 0 {
		goto b
	}
	bw = *J(p.Add(a, v(u(d))+8))
	a1 = 0
	r = *I(p.Add(a, k[85]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), u(a1))
	a2 = base.AtomicLoad32_8u(m, r, i(28))
	if a2 != 1 {
		goto z
	}
	a3 = 0
	base.AtomicStore32_8(m, r, i(28), a3)
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	Fn57688(m, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = 0
	a7 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[86])) = a7 + 1
z:
	Fn53891(m, d, bw, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	l = d
	goto d
q:
	Y = 0
	goto r
e:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 62, 1))))
	if aU&16 == 0 {
		goto A
	}
	Fn53909(m, f)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
A:
	aW = 0
	aX = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if aX&16 == aW {
		goto j
	}
	K = 0
	aY = 18427480
	Z = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, K, i(18427480), 8)))))
	aa = Z + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, K, i(18427480), 8))), v(aa))
	bt = *J(p.Add(a, base.MemoryEA(m, 0, 18427488, 8)))
	if Z < bt {
		goto j
	}
	*J(p.Add(a, k[87])) = aa
j:
	bu = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, f, i(336), 8))), base.Ui64(j(1))))
	d = f
	goto g
f:
	aR = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aS = Fn59015(m, q)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(bs)
		m.ExcPending = 1
	}
	goto a
b:
	a9 = 0
	s = *I(p.Add(a, k[85]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4))), u(a9))
	ba = base.AtomicLoad32_8u(m, s, i(28))
	if ba != 1 {
		l = d
		goto d
	}
	bb = 0
	base.AtomicStore32_8(m, s, i(28), bb)
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	Fn57688(m, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn54812(m *base.Module, l0 int32) int32 {
	a := m.M
	var S, c, T, r, f, V, W, X, Y, d, Z, aa, ab, ac, ad, x i
	var ae, g, af, ag, ah, ai, aj, ak, al, am, y, an, z, ao, A, C i
	var D, E, h, l, ap, F, aq, ar, s, t, as, n, at, au, av, aw i
	var e, ax, ay, az, aA, aB, G, aC, o, aD, aE, aF, aG, aH, aI, aJ i
	var aK, aL, K, L, aM, aN, aO, N, aP, O, w, aQ, aR, aS, aT, aU i
	var aV, aW, P, aX, aY, q i
	var Q, aZ, a0, R, a1 j
	_, _, _, _, _, _ = aj, aH, aR, aT, aV, aX
	S = m.G0
	c = S - 1584
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1388, 4))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1408, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1412, 4))) = l0
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(c))+1392)) = Q
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(c))+1384)) = T
	base.MemoryCopy(m, c+1344, c+1384, i(40))
	*J(p.Add(a, v(u(c))+1392)) = Q + -1024
	r = 976769
	f = -20
e:
	*I(p.Add(a, v(u(c))+1408)) = r
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18408144, 4)))
	Fn54699(m, c+1384, c+688, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[88]))), 0, 4)))
	*I(p.Add(a, v(u(c))+1368)) = X
	Fn54699(m, c+1344, c+32, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = Fn54813(m, c+688, c+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+28)) = 6472
	*I(p.Add(a, v(u(c))+24)) = 505868
	aZ = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = aZ
	aa = *I(p.Add(a, k[85]))
	Fn52839(m, aa, c+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 62, 1))))
	if ac&16 == 0 {
		goto f
	}
	Fn53913(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
f:
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 413, 1))) = b(x)
	ae = 0
	g = *I(p.Add(a, k[85]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(ae))
	af = base.AtomicLoad32_8u(m, g, i(28))
	if af != x {
		goto g
	}
	ag = 0
	base.AtomicStore32_8(m, g, i(28), ag)
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn57688(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = 0
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[86])) = ak + 1
g:
	al = Fn54220(m, l0, d, base.B2i32(r == V))
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	y = 0
	Fn53890(m, d, y, y)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	z = 1000
	if al == 0 {
		q = z
		goto b
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[89]))), 0, 4)))
	A = f + 4
	if A != 0 {
		r = ao
		f = A
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 52, 4)))
	if D == 0 {
		goto c
	}
	E = c + 1428
	h = D
	l = 0
h:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if u(ap) <= u(l) {
		goto c
	}
	F = 0
	*I(p.Add(a, v(u(c))+1408)) = F
	*I(p.Add(a, v(u(c))+1388)) = F
	aq = *I(p.Add(a, v(u(h))+4))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(aq+ar*l)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	*I(p.Add(a, v(u(c))+1412)) = t
	a0 = *J(p.Add(a, u(s)))
	*J(p.Add(a, v(u(c))+1400)) = a0
	R = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*J(p.Add(a, v(u(c))+1392)) = R
	as = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	*I(p.Add(a, v(u(c))+1384)) = as
	base.MemoryCopy(m, c+1344, c+1384, i(40))
	*J(p.Add(a, v(u(c))+1392)) = R + -1024
	n = 4
i:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[90]))), 0, 4)))
	*I(p.Add(a, v(u(c))+1408)) = at
	Fn54699(m, c+1384, c+688, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[91]))), 0, 4)))
	*I(p.Add(a, v(u(c))+1368)) = av
	Fn54699(m, c+1344, c+32, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	e = Fn54813(m, c+688, c+32)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+20)) = 6516
	*I(p.Add(a, v(u(c))+16)) = 505868
	a1 = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(c))) = a1
	ay = *I(p.Add(a, k[85]))
	Fn52839(m, ay, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 62, 1))))
	if aA&16 == 0 {
		goto j
	}
	Fn53913(m, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
j:
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 413, 1))) = b(G)
	aC = 0
	o = *I(p.Add(a, k[85]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), u(aC))
	aD = base.AtomicLoad32_8u(m, o, i(28))
	if aD != G {
		goto k
	}
	aE = 0
	base.AtomicStore32_8(m, o, i(28), aE)
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	Fn57688(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 0
	aI = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[86])) = aI + 1
k:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 60, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	aL = i(*H(p.Add(a, base.MemoryEA(m, v(u(aK)), 6, 2))))
	K = aL & 32767
	L = Fn52007(m, K, 16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if L == 0 {
		goto l
	}
	aN = Fn54217(m, l0, e, L)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	N = 0
	Fn53890(m, e, N, N)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aN == 0 {
		q = z
		goto b
	}
	O = n + 8
	if O == 52 {
		goto m
	}
	n = O
	goto i
b:
	m.G0 = c + 1584
	return q
d:
	q = 11
	goto b
a:
	return 0
n:
	aX = Fn59017(m, w)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = 10
	goto b
m:
	P = *I(p.Add(a, v(u(C))+52))
	if P != 0 {
		h = P
		l = l + 1
		goto h
	}
	goto c
l:
	w = Fn52838(m, c+1424, 1, 12286)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 11200404
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1580, 4))) = 295
	*I(p.Add(a, v(u(c))+1576)) = 505868
	aR = Fn9639(m, E, 1516771, 33)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto o
	}
	aT = Fn8119(m, E, K)
	a = m.M
	aU = m.ExcPending
	if aU == 0 {
		goto n
	}
o:
	m.ExcPending = 0
	m.G0 = c
	aV = Fn59017(m, w)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) {
	a := m.M
	var b7, A, at, C, au, av, O, aw, ax, b8, b9, ca, cb, cc, D, ay i
	var az, E, K, cd, aA, ce, cf, F, cg, ch, ci, cj, ck, cl, cm, cn i
	var co, cp, cq, cr, cs, ct, cu, cv, cw, aB, aC, aD, c, P, aE, h i
	var q, r, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS i
	var d, l, aT, Q, R, aU, S, T, aV, U, V, aW, W, X, aX, Y i
	var Z, aY, aZ, aa, a0, a1, ab, cx, a2, a3, e, ac, a4, n, s, t i
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, ad i
	var o, f, bk, ae, af, bl, ag, ah, bm, ai, aj, bn, ak, al, bo, am i
	var an, bp, bq, ao, br, bs, L, bt, bu, bv, ap, aq, w, g, bw, x i
	var y, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, ar i
	var bL, bM, bN, bO, bP, bQ, bR, bS, cy, cz, cA, cB, cC, G, bT, bU i
	var bV, z, cD, bW, bX, bY, as, cE, cF, cG, cH, cI, cJ, cK, cL, cM i
	var cN, N, cO, cP, cQ, cR, cS, cT, cU, cV i
	var bZ, b0, b1, b2, b3, b4, b5, b6, cW, cX j
	_, _, _, _, _, _, _, _, _, _, _, _ = ce, ch, cj, cl, cn, cp, cs, cu, cI, cM, cP, cT
	b7 = m.G0
	A = b7 - 160
	m.G0 = A
	if l2 == 0 {
		goto t
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 9, 1))))
	if at != 0 {
		goto u
	}
	C = 0
v:
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 2))))
	av = 8
	O = (au<<(uint(av)%32) | i(u(au)>>(uint(av)%32))) & 65535
	if 29 < u(O) {
		goto f
	}
	aw = i(1) << (uint(O) % 32)
	if aw&1040188201 != 0 {
		goto w
	}
	if aw&530432 == 0 {
		goto f
	}
d:
	cK = *I(p.Add(a, u(l2)))
	Fn54930(m, cK, C, l3, l1)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
x:
	m.G0 = A + 160
	return
y:
	cM = Fn59015(m, cF)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	Fn59095(m, N, l1, C)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = Fn9391(m, 1027937, N)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *I(p.Add(a, u(l2)))
	Fn59095(m, N, cR, C)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = Fn9415(m, 10, N)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	Fn58989(m, 0, 504076, 1043)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if u(O+-17853) < 3 {
		goto d
	}
	as = Fn52838(m, A+8, 1, 11949)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4))) = 11150416
	cF = Fn54932(m, as)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto z
	}
	goto y
t:
	bZ = 56
	b0 = 65280
	b1 = 40
	b2 = 16711680
	b3 = 24
	b4 = 4278190080
	b5 = 8
	b6 = l3<<(uint(bZ)%64) | l3&b0<<(uint(b1)%64) | (l3&b2<<(uint(b3)%64) | l3&b4<<(uint(b5)%64)) | (j(v(l3)>>(uint(b5)%64))&b4 | j(v(l3)>>(uint(b3)%64))&b2 | (j(v(l3)>>(uint(b1)%64))&b0 | j(v(l3)>>(uint(bZ)%64))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = b6
	b8 = 0
	b9 = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+b9+-8)), 0, 8))) = b6
	if l4 == b8 {
		goto A
	}
	*I(p.Add(a, u(l1))) = -272716322
	z = -559038737
e:
	cD = *I(p.Add(a, k[92]))
	bW = 24
	bX = 65280
	bY = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+cD+-8)), 0, 4))) = z<<(uint(bW)%32) | z&bX<<(uint(bY)%32) | (i(u(z)>>(uint(bY)%32))&bX | i(u(z)>>(uint(bW)%32)))
	goto x
u:
	C = i(512) << (uint(at) % 32)
	goto v
w:
	ax = *I(p.Add(a, u(l2)))
	if ax == l1 {
		goto d
	}
	if C == 0 {
		goto d
	}
	base.MemoryCopy(m, ax, l1, C)
	goto d
A:
	if l0 == 0 {
		goto c
	}
	ca = *I(p.Add(a, k[92]))
	if ca != 16384 {
		goto c
	}
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 25, 1))))
	D = cb<<8 | cc
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	switch ay & 16383 {
	case 0:
		goto B
	case 1:
		E = 5
		goto g
	default:
	}
	if u(D) <= 29 {
		goto C
	}
D:
	if u(D+-17853) < 3 {
		goto c
	}
	E = 13
g:
	if D == E {
		goto c
	}
	K = Fn52838(m, A+8, 3, 11950)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 11150376
	aA = K + 4
	ce = Fn9639(m, aA, 1525873, 23)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	F = Fn59032(m, aA, l0)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	ch = Fn9639(m, F, 1522062, 6)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	cj = Fn8123(m, F, D)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	cl = Fn9639(m, F, 1516141, 4)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	cn = Fn8123(m, F, E)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	cp = Fn9639(m, F, 1255617, 15)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	cu = Fn59015(m, K)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l1))+25)) = b(E)
	cw = 0
	*B(p.Add(a, v(u(l1))+24)) = b(cw)
c:
	aB = -559038737
	aC = *I(p.Add(a, base.MemoryEA(m, 0, 14887108, 4)))
	if 5 < u(aC) {
		z = aB
		goto e
	}
	aD = i(1) << (uint(aC) % 32)
	if aD&3 != 0 {
		goto E
	}
	if aD&12 == 0 {
		goto F
	}
	c = l1 + 4
	P = 0
G:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	h = 8
	q = -1804972288
	r = 1463735687
	aF = (P^aE)<<(uint(h)%32) ^ q + P ^ r + aE
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+1)), 0, 1))))
	aH = (aF^aG)<<(uint(h)%32) ^ q + aF ^ r + aG
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+2)), 0, 1))))
	aJ = (aH^aI)<<(uint(h)%32) ^ q + aH ^ r + aI
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+3)), 0, 1))))
	aL = (aJ^aK)<<(uint(h)%32) ^ q + aJ ^ r + aK
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))))
	aN = (aL^aM)<<(uint(h)%32) ^ q + aL ^ r + aM
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+5)), 0, 1))))
	aP = (aN^aO)<<(uint(h)%32) ^ q + aN ^ r + aO
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+6)), 0, 1))))
	aR = (aP^aQ)<<(uint(h)%32) ^ q + aP ^ r + aQ
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+7)), 0, 1))))
	d = (aR^aS)<<(uint(h)%32) ^ q + aR ^ r + aS
	l = c + h
	if u(l) < u(l1+20) {
		c = l
		P = d
		goto G
	}
	switch i(6) {
	default:
		a1 = d
	case 1:
		aZ = l
		aa = d
		goto h
	case 2:
		Y = l
		Z = d
		goto i
	case 3:
		W = l
		X = d
		goto j
	case 4:
		U = l
		V = d
		goto k
	case 5:
		S = l
		T = d
		goto l
	case 6:
		Q = l
		R = d
		goto m
	case 7:
		goto H
	}
I:
	ab = l1 + 38
	cx = *I(p.Add(a, k[92]))
	a2 = cx + -46
	a3 = a2 & -8
	if a3 != 0 {
		goto J
	}
	o = ab
	f = 0
K:
	switch a2 & 7 {
	default:
		bs = f
	case 1:
		bq = o
		ao = f
		goto n
	case 2:
		am = o
		an = f
		goto o
	case 3:
		ak = o
		al = f
		goto p
	case 4:
		ai = o
		aj = f
		goto q
	case 5:
		ag = o
		ah = f
		goto r
	case 6:
		ae = o
		af = f
		goto s
	case 7:
		goto L
	}
M:
	L = a1 + bs
	bt = 24
	bu = 65280
	bv = 8
	*I(p.Add(a, u(l1))) = L<<(uint(bt)%32) | L&bu<<(uint(bv)%32) | (i(u(L)>>(uint(bv)%32))&bu | i(u(L)>>(uint(bt)%32)))
	ap = 0
	aq = -8
N:
	w = l1 + aq
	g = 8
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+g)), 0, 1))))
	x = -1804972288
	y = 1463735687
	bx = (ap^bw)<<(uint(g)%32) ^ x + ap ^ y + bw
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+9)), 0, 1))))
	bz = (bx^by)<<(uint(g)%32) ^ x + bx ^ y + by
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+10)), 0, 1))))
	bB = (bz^bA)<<(uint(g)%32) ^ x + bz ^ y + bA
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+11)), 0, 1))))
	bD = (bB^bC)<<(uint(g)%32) ^ x + bB ^ y + bC
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+12)), 0, 1))))
	bF = (bD^bE)<<(uint(g)%32) ^ x + bD ^ y + bE
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+13)), 0, 1))))
	bH = (bF^bG)<<(uint(g)%32) ^ x + bF ^ y + bG
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+14)), 0, 1))))
	bJ = (bH^bI)<<(uint(g)%32) ^ x + bH ^ y + bI
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+15)), 0, 1))))
	ar = (bJ^bK)<<(uint(g)%32) ^ x + bJ ^ y + bK
	bL = aq + g
	if u(bL) < 16 {
		ap = ar
		aq = bL
		goto N
	}
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	bN = 8
	bO = -1804972288
	bP = 1463735687
	bQ = (ar^bM)<<(uint(bN)%32) ^ bO + ar ^ bP + bM
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 25, 1))))
	z = (bQ^bR)<<(uint(bN)%32) ^ bO + bQ ^ bP + bR
	goto e
C:
	if i(1)<<(uint(D)%32)&1072438493 != 0 {
		goto c
	}
	goto D
B:
	if ay != 0 {
		goto O
	}
	az = 8
P:
	E = az
	goto g
O:
	az = 9
	goto P
a:
	return
b:
	cr = i(m.ExcTag)
	cW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = A
	cs = Fn59015(m, K)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	{
		m.ExcTag = u(cr)
		m.ExcVals[0] = v(cW)
		m.ExcPending = 1
	}
	goto a
E:
	bS = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	cy = m.T0[bS].(func(*base.Module, i, i) i)(m, l1+4, 22)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *I(p.Add(a, k[92]))
	cB = m.T0[bS].(func(*base.Module, i, i) i)(m, l1+38, cA+-46)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	G = cy ^ cB
	bT = 24
	bU = 65280
	bV = 8
	*I(p.Add(a, u(l1))) = G<<(uint(bT)%32) | G&bU<<(uint(bV)%32) | (i(u(G)>>(uint(bV)%32))&bU | i(u(G)>>(uint(bT)%32)))
	z = G
	goto e
F:
	*I(p.Add(a, u(l1))) = -272716322
	z = aB
	goto e
h:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 1))))
	a1 = (aa^a0)<<8 ^ -1804972288 + aa ^ 1463735687 + a0
	goto I
i:
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	aZ = Y + 1
	aa = (Z^aY)<<8 ^ -1804972288 + Z ^ 1463735687 + aY
	goto h
j:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	Y = W + 1
	Z = (X^aX)<<8 ^ -1804972288 + X ^ 1463735687 + aX
	goto i
k:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	W = U + 1
	X = (V^aW)<<8 ^ -1804972288 + V ^ 1463735687 + aW
	goto j
l:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	U = S + 1
	V = (T^aV)<<8 ^ -1804972288 + T ^ 1463735687 + aV
	goto k
m:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	S = Q + 1
	T = (R^aU)<<8 ^ -1804972288 + R ^ 1463735687 + aU
	goto l
H:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	Q = c + 9
	R = (d^aT)<<8 ^ -1804972288 + d ^ 1463735687 + aT
	goto m
J:
	e = ab
	ac = 0
Q:
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	n = 8
	s = -1804972288
	t = 1463735687
	a5 = (ac^a4)<<(uint(n)%32) ^ s + ac ^ t + a4
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+1)), 0, 1))))
	a7 = (a5^a6)<<(uint(n)%32) ^ s + a5 ^ t + a6
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+2)), 0, 1))))
	a9 = (a7^a8)<<(uint(n)%32) ^ s + a7 ^ t + a8
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+3)), 0, 1))))
	bb = (a9^ba)<<(uint(n)%32) ^ s + a9 ^ t + ba
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 1))))
	bd = (bb^bc)<<(uint(n)%32) ^ s + bb ^ t + bc
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+5)), 0, 1))))
	bf = (bd^be)<<(uint(n)%32) ^ s + bd ^ t + be
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+6)), 0, 1))))
	bh = (bf^bg)<<(uint(n)%32) ^ s + bf ^ t + bg
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+7)), 0, 1))))
	bj = (bh^bi)<<(uint(n)%32) ^ s + bh ^ t + bi
	ad = e + n
	if u(ad) < u(ab+a3) {
		e = ad
		ac = bj
		goto Q
	}
	o = ad
	f = bj
	goto K
n:
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 1))))
	bs = (ao^br)<<8 ^ -1804972288 + ao ^ 1463735687 + br
	goto M
o:
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	bq = am + 1
	ao = (an^bp)<<8 ^ -1804972288 + an ^ 1463735687 + bp
	goto n
p:
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	am = ak + 1
	an = (al^bo)<<8 ^ -1804972288 + al ^ 1463735687 + bo
	goto o
q:
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	ak = ai + 1
	al = (aj^bn)<<8 ^ -1804972288 + aj ^ 1463735687 + bn
	goto p
r:
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	ai = ag + 1
	aj = (ah^bm)<<8 ^ -1804972288 + ah ^ 1463735687 + bm
	goto q
s:
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	ag = ae + 1
	ah = (af^bl)<<8 ^ -1804972288 + af ^ 1463735687 + bl
	goto r
L:
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	ae = o + 1
	af = (f^bk)<<8 ^ -1804972288 + f ^ 1463735687 + bk
	goto s
z:
	cH = i(m.ExcTag)
	cX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = A
	cI = Fn59015(m, as)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	{
		m.ExcTag = u(cH)
		m.ExcVals[0] = v(cX)
		m.ExcPending = 1
	}
	goto a
}
func Fn55496(m *base.Module, l0 int32) int32 {
	a := m.M
	var al, c, e, am, an, ao, Q, f, R, ap, aq, ar, g, as, at, au i
	var av, aw, ax, ay, az, aA, aB, T, aC, aD, l, aE, aF, aG, aH, aI i
	var aJ, aK, aL, aM, aN, V, aO, aP, n, aQ, aR, aS, aT, aU, aV, aW i
	var aX, C, d, aY, aZ, W, X, a0, a1, Y, a2, o, D, Z, E, F i
	var G, q, aa, ab, a3, ac, K, ad, L, N, O, r, ae, af, a4, ag i
	var a5, P, a6, ah, a7, a8, ai, a9, ba, bb, bc, bd, be, aj, bf, bg i
	var bh, bi, bj, bk, bl, s, bm, bn, bo, bp, bq, br, bs, bt, bu, bv i
	var t, bw, bx, w, by, bz, bA, bB, bC, bD, bE, bF, x, y, bG, z i
	var A, bH, bI, bJ, ak, bK, bL, bM i
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = at, aw, ay, aF, aI, aK, aR, aU, aW, a9, ba, bc, bf, bg, bi, bk
	_, _, _, _, _ = bn, bq, bs, bA, bI
	al = m.G0
	c = al - 1552
	m.G0 = c
	e = Fn9646(m, c+84, 11162544)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto f
	}
	an = Fn55447(m, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
	Q = 0
	if an == Q {
		ak = Q
		goto k
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = f
	R = 40
	base.MemoryFill(m, c+R, i(0), R)
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = ap
	*I(p.Add(a, v(u(f))+184)) = c + 36
	aq = 1
	*H(p.Add(a, v(u(c))+32)) = h(aq)
	*J(p.Add(a, v(u(c))+24)) = 0
	ar = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(24), 4))), u(ar))
	g = Fn52838(m, c+676, 3, 11977)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150376
	at = Fn9639(m, g+4, 15836, 46)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto l
	}
	ay = Fn59015(m, g)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+20)) = 0
	*J(p.Add(a, v(u(c))+12)) = 0
	aA = Fn46817(m, f, c+12, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	T = 1
	if aA != 0 {
		z = T
		goto e
	}
	aC = Fn55474(m, c+24, l0, c+12)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if aC != 0 {
		z = T
		goto e
	}
	l = Fn52838(m, c+676, 3, 11977)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 11150376
	aF = Fn9639(m, l+4, 154336, 47)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto m
	}
	aK = Fn59015(m, l)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+8)) = 0
	*J(p.Add(a, u(c))) = 0
	aM = Fn46800(m, f, c, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	V = 1
	if aM != 0 {
		x = V
		goto g
	}
	aO = Fn55473(m, c+24, l0, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		x = V
		goto g
	}
	n = Fn52838(m, c+676, 3, 11977)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 11150376
	aR = Fn9639(m, n+4, 153587, 45)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto n
	}
	aW = Fn59015(m, n)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	d = Fn15634(m, c+676, C)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = base.AtomicLoad32_8u(m, l0, i(9081))
	W = 228328
	X = 61366
	a0 = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 1))))
	if a1 != 1 {
		goto o
	}
	Y = 0
	*I(p.Add(a, v(u(d))+72)) = Y
	*B(p.Add(a, v(u(d))+76)) = b(Y)
	a2 = *I(p.Add(a, v(u(d))+60))
	Fn9058(m, a2)
	a = m.M
o:
	o = 0
	*B(p.Add(a, v(u(d))+76)) = b(o)
	*I(p.Add(a, v(u(d))+72)) = o
	*I(p.Add(a, v(u(d))+64)) = o
	*I(p.Add(a, v(u(d))+60)) = 9359917
	*I(p.Add(a, v(u(d))+68)) = a0
	D = Fn9478(m, W)
	a = m.M
	if D == o {
		goto p
	}
	Z = 95
	if u(D) < u(Z) {
		goto q
	}
	E = Z
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4))) = E
	F = W
	G = E
	q = d + 100
s:
	if G == 0 {
		goto t
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(aa)
	ab = 1
	if aa != 0 {
		F = F + ab
		G = G + -1
		q = q + ab
		goto s
	}
h:
	K = Fn9478(m, X)
	a = m.M
	if K == 0 {
		goto u
	}
	ad = 255
	if u(K) < u(ad) {
		goto v
	}
	L = ad
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 820, 4))) = L
	N = L
	O = X
	r = d + 564
x:
	if N == 0 {
		goto y
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(ae)
	af = 1
	if ae != 0 {
		N = N + -1
		O = O + af
		r = r + af
		goto x
	}
i:
	a5 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 853, 1))) = b(a5)
	*I(p.Add(a, v(u(d))+824)) = 2147483647
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 872, 4)))
	if P == 0 {
		goto j
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4260, 4)))
	if a6 != d {
		goto j
	}
	ah = 1
	base.AtomicStore32_8(m, P, i(9081), ah)
	a7 = *I(p.Add(a, v(u(d))+872))
	base.AtomicStore32_8(m, a7, i(9082), ah)
j:
	base.AtomicStore32_8(m, l0, i(9081), aZ)
	a8 = *I(p.Add(a, v(u(l0))+v(k[93])))
	if d == a8 {
		goto z
	}
	ai = l0 + 3240
	a9 = Fn9546(m, ai)
	a = m.M
	*I(p.Add(a, v(u(l0))+v(k[93]))) = d
	ba = Fn9550(m, ai)
	a = m.M
z:
	bb = 0
	bQ = *J(p.Add(a, k[94]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 110, 8))) = bQ
	bR = *J(p.Add(a, k[95]))
	*J(p.Add(a, v(u(c))+104)) = bR
	bS = *J(p.Add(a, k[96]))
	*J(p.Add(a, v(u(c))+96)) = bS
	bc = Fn55497(m, l0, c+96, 1, bb)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto A
	}
	be = *I(p.Add(a, v(u(l0))+v(k[93])))
	if C == be {
		goto B
	}
	aj = l0 + 3240
	bf = Fn9546(m, aj)
	a = m.M
	*I(p.Add(a, v(u(l0))+v(k[93]))) = C
	bg = Fn9550(m, aj)
	a = m.M
B:
	bk = Fn15630(m, d)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	s = Fn52838(m, c+676, 3, 11977)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 11150376
	bn = Fn9639(m, s+4, 25054, 34)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto C
	}
	bs = Fn59015(m, s)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn55445(m, e)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	x = 0
g:
	y = *I(p.Add(a, u(c)))
	if y == 0 {
		z = x
		goto e
	}
	*I(p.Add(a, v(u(c))+4)) = y
	bG = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, y, bG-y)
	a = m.M
	z = x
e:
	A = *I(p.Add(a, v(u(c))+12))
	if A == 0 {
		goto D
	}
	*I(p.Add(a, v(u(c))+16)) = A
	bH = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, A, bH-A)
	a = m.M
D:
	bI = Fn46843(m, c+36)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto f
	}
	ak = z
k:
	bK = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < bK {
		goto E
	}
	bL = *I(p.Add(a, u(e)))
	bM = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, bL, bM&2147483647)
	a = m.M
E:
	m.G0 = c + 1552
	return ak
d:
	bC = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bD = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < bD {
		goto F
	}
	bE = *I(p.Add(a, u(e)))
	bF = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, bE, bF&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
f:
	return 0
c:
	bz = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bA = Fn46843(m, c+36)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto d
	}
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto d
l:
	av = i(m.ExcTag)
	bN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aw = Fn59015(m, g)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(bN)
		m.ExcPending = 1
	}
	goto c
b:
	bx = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if w == 0 {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = w
	by = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	Fn9018(m, w, by-w)
	a = m.M
G:
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
	goto c
m:
	aH = i(m.ExcTag)
	bO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aI = Fn59015(m, l)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(bO)
		m.ExcPending = 1
	}
	goto b
a:
	bv = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if t == 0 {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = t
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn9018(m, t, bw-t)
	a = m.M
H:
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto b
n:
	aT = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aU = Fn59015(m, n)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	{
		m.ExcTag = u(aT)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
	goto a
A:
	bh = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bi = Fn15630(m, d)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
	goto a
p:
	ac = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4))) = ac
	*B(p.Add(a, v(u(d))+100)) = b(ac)
	goto h
q:
	E = D
	goto r
t:
	a3 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(a3)
	goto h
u:
	ag = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 820, 4))) = ag
	*B(p.Add(a, v(u(d))+564)) = b(ag)
	goto i
v:
	L = K
	goto w
y:
	a4 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(a4)
	goto i
C:
	bp = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bq = Fn59015(m, s)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	goto a
}
func Fn55557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var F, c, G, n, g, H, K, L, N, O, P, Q, R, S, T, q i
	var d, V, r, W, X, Y, s, Z, aa, ab, ac, t, ad, ae, af, ag i
	var w, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av i
	var h, aw, ax, ay, az, aA, aB, aC, x, aD, aE, aF, aG, aH, aI, aJ i
	var aK, y, o, l, e, aL, aM, aN, z, aO, A, C, aP, D, aQ, aR i
	var aS, aT, aU, aV, E, aW, aX, f i
	var aY, aZ, a0 j
	_, _, _, _, _, _, _, _ = Q, am, au, ax, aA, aJ, aS, aU
	F = m.G0
	c = F - 224
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4))) = 1034
	*I(p.Add(a, v(u(c))+208)) = 514833
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4))) = l2
	aY = *J(p.Add(a, v(u(c))+208))
	*J(p.Add(a, v(u(c))+32)) = aY
	Fn52839(m, l0, c+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = base.B2i32(l1 != 0)
	*B(p.Add(a, v(u(c))+207)) = b(n)
	g = Fn55555(m, l0, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+200)) = g
	if g == 0 {
		goto f
	}
	K = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(K))
	L = base.AtomicLoad32_8u(m, l0, i(28))
	if L != 1 {
		f = g
		goto b
	}
	N = 0
	base.AtomicStore32_8(m, l0, i(28), N)
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57688(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 0
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[86])) = R + 1
	f = g
b:
	m.G0 = c + 224
	return f
a:
	return 0
f:
	S = Fn55556(m, l0, l2, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto d
	}
	q = 0
	*B(p.Add(a, v(u(c))+199)) = b(q)
	*I(p.Add(a, v(u(c))+192)) = q
	*I(p.Add(a, v(u(c))+52)) = 11163412
	*I(p.Add(a, v(u(c))+48)) = 23452
	d = Fn9012(m, 24)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = c + 192
	*I(p.Add(a, v(u(d))+16)) = c + 207
	*I(p.Add(a, v(u(d))+12)) = c + 200
	*I(p.Add(a, v(u(d))+8)) = c + 216
	*I(p.Add(a, v(u(d))+4)) = c + 220
	*I(p.Add(a, v(u(c))+40)) = d
	r = Fn55003(m, 100, 1800, 5, c+40, l0, c+199)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+200)) = r
	ac = *I(p.Add(a, v(u(c))+52))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	if t == 0 {
		w = r
		goto h
	}
	ad = *I(p.Add(a, v(u(c))+40))
	m.T0[t].(func(*base.Module, i))(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto i
	}
	ag = *I(p.Add(a, v(u(c))+200))
	w = ag
h:
	if w == 0 {
		goto j
	}
	ah = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(ah))
	ai = base.AtomicLoad32_8u(m, l0, i(28))
	if ai != 1 {
		goto c
	}
	aj = 0
	base.AtomicStore32_8(m, l0, i(28), aj)
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57688(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 0
	an = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[86])) = an + 1
c:
	aX = *I(p.Add(a, v(u(c))+200))
	f = aX
	goto b
k:
	aU = Fn59015(m, h)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = 266024
	E = 1815
	Fn52178(m, E, 0, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	f = E
	goto b
d:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6724, 4)))
	if aC != 128 {
		goto l
	}
	*I(p.Add(a, v(u(c))+16)) = 128
	x = 3634
	*I(p.Add(a, v(u(c))+200)) = x
	Fn52178(m, x, 0, c+16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(aE))
	aF = base.AtomicLoad32_8u(m, l0, i(28))
	if aF != 1 {
		goto c
	}
	aG = 0
	base.AtomicStore32_8(m, l0, i(28), aG)
	aH = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = 0
	aK = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[86])) = aK + 1
	goto c
g:
	X = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	if s == 0 {
		goto m
	}
	Z = *I(p.Add(a, v(u(c))+40))
	m.T0[s].(func(*base.Module, i))(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto n
	}
m:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto a
n:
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
i:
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
	ao = i(*B(p.Add(a, v(u(c))+199)))
	if ao != 1 {
		goto d
	}
	ap = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(ap))
	aq = base.AtomicLoad32_8u(m, l0, i(28))
	if aq != 1 {
		goto o
	}
	ar = 0
	base.AtomicStore32_8(m, l0, i(28), ar)
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57688(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = 0
	av = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[86])) = av + 1
o:
	h = Fn52838(m, c+40, 3, 11975)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150376
	ax = Fn9639(m, h+4, 58160, 24)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		goto k
	}
	az = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aA = Fn59015(m, h)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto a
l:
	y = 0
	o = y
	l = y
p:
	e = l0 + o
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 4)))
	if aL != 1 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e+68)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 4))) = 2
	aM = *I(p.Add(a, u(l4)))
	if aM != 0 {
		goto r
	}
	aN = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e+105)), 0, 1))) = b(aN)
r:
	*B(p.Add(a, base.MemoryEA(m, v(u(e+106)), 0, 1))) = b(n)
s:
	aO = *I(p.Add(a, v(u(l0))+v(k[97])))
	A = 1
	*I(p.Add(a, v(u(l0))+v(k[97]))) = aO + A
	C = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(C))
	aP = base.AtomicLoad32_8u(m, l0, i(28))
	if aP != A {
		f = C
		goto b
	}
	D = 0
	base.AtomicStore32_8(m, l0, i(28), D)
	aQ = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = 0
	aT = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[86])) = aT + 1
	f = D
	goto b
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 128
	goto s
q:
	z = l + 1
	if z != 128 {
		o = o + 52
		l = z
		goto p
	}
	goto e
	goto e
}
func Fn56848(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, ak, c, C, D, al, am, E, an, F, G, ao, ap, aq, d, w i
	var k, K, L, ar, as, at, N, O, au, av, aw, P, ax, x, ay, az i
	var aA, n, aB, Q, aC, aD, R, o, aE, S, T, W, q, y, aF, aG i
	var aH, aI, aJ, e, z, aK, aL, aM, aN, aO, A, aP, X, r, Y, Z i
	var aa, aQ, aR, aS, ab, aT, s, aU, aV, aW, aX, ac, ad, ae, af, aY i
	var aZ, a0, a1, ag, t, ah, ai, aj, a2, a3, a4, a5, a6, a7, a8, a9 i
	var ba, bb, bc, bd i
	var l, f, be, bf, bg, bh, bi, bj, bk, bl, bm j
	_, _, _, _, _, _, _, _, _, _, _ = al, ao, ar, au, aI, bc, be, bf, bg, bh, bi
	g = 0
	ak = m.G0
	c = ak - 1168
	m.G0 = c
	C = c + 40
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = g
	D = c + 52
	*I(p.Add(a, u(C))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 572, 4))) = g
	*J(p.Add(a, v(u(c))+564)) = l
	*I(p.Add(a, v(u(c))+36)) = D
	al = 44
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(44), 4)))))
	E = 1
	an = am + E
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(44), 4))), u(an))
	F = c + 584
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+592)), 0, 4))) = g
	G = c + 596
	*I(p.Add(a, u(F))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 576, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1116, 4))) = g
	*J(p.Add(a, v(u(c))+1108)) = l
	*I(p.Add(a, v(u(c))+580)) = G
	ao = 588
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(588), 4)))))
	aq = ap + E
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(588), 4))), u(aq))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1124, 4))) = g
	*B(p.Add(a, v(u(c))+1122)) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1136, 4))) = g
	d = c + 32
	w = 1
	k = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = f
	K = c + 584
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(w)
	*I(p.Add(a, v(u(d))+1084)) = k
	*J(p.Add(a, v(u(d))+1076)) = f
	L = c + 596
	*I(p.Add(a, v(u(d))+548)) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(c+592)), 0, 4))) = k
	*I(p.Add(a, u(K))) = L
	ar = 556
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	at = as + w
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(at))
	*J(p.Add(a, u(d))) = f
	N = c + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = f
	*I(p.Add(a, v(u(d))+540)) = k
	*J(p.Add(a, v(u(d))+532)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = k
	O = c + 52
	*I(p.Add(a, v(u(d))+4)) = O
	*I(p.Add(a, u(N))) = O
	au = 12
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aw = av + w
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aw))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = f
	*H(p.Add(a, v(u(d))+1088)) = h(k)
	*B(p.Add(a, v(u(d))+1090)) = b(k)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	P = *I(p.Add(a, v(u(c))+1132))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 1100, 4)))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(P<<2+x)), 14862256, 1))))
	if ay != 1 {
		goto i
	}
	*I(p.Add(a, v(u(c))+1132)) = x
i:
	if x != 2 {
		goto d
	}
	if P != 2 {
		goto d
	}
	az = i(*B(p.Add(a, v(u(c))+1122)))
	if az != 1 {
		goto j
	}
	aA = *I(p.Add(a, v(u(c))+1124))
	n = aA<<6&8128 + 18416584
	aB = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch aB + -1 {
	case 0, 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	default:
	}
	be = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
b:
	Q = 0
	*I(p.Add(a, v(u(c))+1124)) = Q
	*B(p.Add(a, v(u(c))+1122)) = b(Q)
j:
	*I(p.Add(a, v(u(c))+1132)) = 2
d:
	Fn56841(m, l0, c+32)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	aD = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 184, 4)))
	o = Fn9012(m, 8)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	S = R + 104
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = S
	T = R + 120
	*I(p.Add(a, u(o))) = T
	W = 0
	q = W
	y = W
o:
	if q != 8 {
		goto p
	}
	Fn56837(m, T, c+32)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn56837(m, S, c+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn57561(m, c+32)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn9018(m, o, 8)
	a = m.M
	aI = Fn53157(m, c+32)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	m.G0 = c + 1168
	return y
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bb = i(m.ExcTag)
	bm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bc = Fn53157(m, c+32)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto q
	}
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(bm)
		m.ExcPending = 1
	}
q:
	return 0
n:
	bi = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
m:
	bh = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
l:
	bg = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
k:
	bf = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, n, i(0), 8))), base.Ui64(j(1))))
	goto b
a:
	ba = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, o, 8)
	a = m.M
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto c
p:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o+q)), 0, 4)))
	z = y
f:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	aL = i(*B(p.Add(a, u(e))))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	if aK|aL|aM|aN == 0 {
		goto r
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))))
	A = 8
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 9, 1))))
	X = aO<<(uint(A)%32) | aP
	*I(p.Add(a, v(u(c))+28)) = X
	r = *I(p.Add(a, v(u(e))+4))
	Y = 24
	Z = 65280
	aa = r<<(uint(Y)%32) | r&Z<<(uint(A)%32) | (i(u(r)>>(uint(A)%32))&Z | i(u(r)>>(uint(Y)%32)))
	*I(p.Add(a, v(u(c))+24)) = aa
	if aa == -1 {
		goto g
	}
	if 37 < u(X) {
		goto g
	}
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto e
r:
	q = q + 4
	y = z
	goto o
g:
	aR = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if 37 < u((aR+-1)&(e+4)) {
		goto s
	}
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto e
s:
	ab = Fn56794(m, l0, c+24, c+32)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = ab
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 4)))
	*I(p.Add(a, v(u(c))+20)) = c + 32
	Fn56674(m, c+8, c+16)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	bj = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+24)) = bj
	aV = *I(p.Add(a, v(u(c))+16))
	aW = *I(p.Add(a, v(u(c))+20))
	Fn54504(m, e, aV, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ac = 24
	ad = 65280
	ae = 8
	af = s<<(uint(ac)%32) | s&ad<<(uint(ae)%32) | (i(u(s)>>(uint(ae)%32))&ad | i(u(s)>>(uint(ac)%32)))
	if af == -1 {
		goto f
	}
h:
	aY = *I(p.Add(a, v(u(c))+24))
	if aY == -1 {
		goto t
	}
	aZ = Fn56794(m, l0, c+24, c+32)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = aZ
	*I(p.Add(a, v(u(c))+12)) = c + 32
	Fn56674(m, c, c+8)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	bk = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = bk
	ag = *I(p.Add(a, v(u(c))+8))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	ah = 24
	ai = 65280
	aj = 8
	if af != t<<(uint(ah)%32)|t&ai<<(uint(aj)%32)|(i(u(t)>>(uint(aj)%32))&ai|i(u(t)>>(uint(ah)%32))) {
		goto h
	}
	a2 = *I(p.Add(a, v(u(c))+12))
	Fn57541(m, ag+12, -1, 4, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *I(p.Add(a, v(u(c))+8))
	a5 = *I(p.Add(a, v(u(c))+12))
	Fn54504(m, e, a4, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto h
t:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn56682(m, c+16, c+32, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn56842(m, l0, c+32)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	z = z + 1
	goto f
}
func Fn59893(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, ak, H, al, I, d, e, J, am, K, L, f, g, an, N, ao i
	var O, h, j, P, ap, Q, R, k, l, aq, S, ar, T, n, o, as i
	var U, at, V, q, r, W, au, X, Y, s, t, av, Z, aw, aa, w i
	var x, ab, ax, ac, ad, y, z, ay, ae, az, af, A, C, aA, ag, aB i
	var ah, D, E, aC, ai, aD, aj, F, G, a i
	c = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if c == 122 {
		a = 1
		goto a
	}
	if c != 101 {
		goto c
	}
	ak = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if ak&223 != 76 {
		goto b
	}
	H = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if H&223 != 76 {
		I = H
		goto d
	}
	al = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 3, 1))))
	I = al
d:
	d = 4
	e = I & 255
	if e == 0 {
		a = d
		goto a
	}
	if e == 45 {
		a = d
		goto a
	}
	if e != 95 {
		goto b
	}
	a = d
a:
	return a
b:
	a = 1
	goto a
c:
	if base.I32_extend8_s(c) < 97 {
		goto e
	}
	switch c + -104 {
	case 0:
		goto f
	case 1, 2, 3, 5:
		goto b
	case 4:
		goto g
	case 6:
		goto h
	default:
	}
	if c == 97 {
		goto i
	}
	if c != 116 {
		goto b
	}
	J = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if J&223 == 85 {
		goto j
	}
	K = J
	L = l0 + 2
k:
	if K&223 != 82 {
		goto b
	}
	f = 2
	g = i(*B(p.Add(b, base.MemoryEA(m, v(u(L)), 0, 1))))
	if g == 0 {
		a = f
		goto a
	}
	if g == 45 {
		a = f
		goto a
	}
	if g != 95 {
		goto b
	}
	a = f
	goto a
e:
	switch c + -69 {
	case 0:
		goto l
	case 1, 2, 4, 5, 6, 8:
		goto b
	case 3:
		goto m
	case 7:
		goto n
	case 9:
		goto o
	default:
	}
	if c == 65 {
		goto p
	}
	if c != 84 {
		goto b
	}
	W = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if W&223 == 85 {
		goto q
	}
	X = W
	Y = l0 + 2
r:
	if X&223 != 82 {
		goto b
	}
	s = 2
	t = i(*B(p.Add(b, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if t == 0 {
		a = s
		goto a
	}
	if t == 45 {
		a = s
		goto a
	}
	if t != 95 {
		goto b
	}
	a = s
	goto a
f:
	as = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if as&223 != 89 {
		goto b
	}
	U = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if U&223 != 69 {
		V = U
		goto s
	}
	at = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 3, 1))))
	V = at
s:
	q = 6
	r = V & 255
	if r == 0 {
		a = q
		goto a
	}
	if r == 45 {
		a = q
		goto a
	}
	if r != 95 {
		goto b
	}
	a = q
	goto a
h:
	aq = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if aq&223 != 76 {
		goto b
	}
	S = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if S&223 != 68 {
		T = S
		goto t
	}
	ar = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 3, 1))))
	T = ar
t:
	n = 5
	o = T & 255
	if o == 0 {
		a = n
		goto a
	}
	if o == 45 {
		a = n
		goto a
	}
	if o != 95 {
		goto b
	}
	a = n
	goto a
g:
	P = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if P&223 == 73 {
		goto u
	}
	Q = P
	R = l0 + 2
v:
	if Q&223 != 84 {
		goto b
	}
	k = 3
	l = i(*B(p.Add(b, base.MemoryEA(m, v(u(R)), 0, 1))))
	if l == 0 {
		a = k
		goto a
	}
	if l == 45 {
		a = k
		goto a
	}
	if l != 95 {
		goto b
	}
	a = k
	goto a
i:
	an = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if an&223 != 90 {
		goto b
	}
	N = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if N&223 != 69 {
		O = N
		goto w
	}
	ao = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 3, 1))))
	O = ao
w:
	h = 2
	j = O & 255
	if j == 0 {
		a = h
		goto a
	}
	if j == 45 {
		a = h
		goto a
	}
	if j != 95 {
		goto b
	}
	a = h
	goto a
j:
	am = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 2, 1))))
	K = am
	L = l0 + 3
	goto k
u:
	ap = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 2, 1))))
	Q = ap
	R = l0 + 3
	goto v
m:
	aC = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if aC&223 != 89 {
		goto b
	}
	ai = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if ai&223 != 69 {
		aj = ai
		goto x
	}
	aD = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 3, 1))))
	aj = aD
x:
	F = 6
	G = aj & 255
	if G == 0 {
		a = F
		goto a
	}
	if G == 45 {
		a = F
		goto a
	}
	if G == 95 {
		a = F
		goto a
	}
	goto b
o:
	aA = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if aA&223 != 76 {
		goto b
	}
	ag = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if ag&223 != 68 {
		ah = ag
		goto y
	}
	aB = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 3, 1))))
	ah = aB
y:
	D = 5
	E = ah & 255
	if E == 0 {
		a = D
		goto a
	}
	if E == 45 {
		a = D
		goto a
	}
	if E != 95 {
		goto b
	}
	a = D
	goto a
l:
	ay = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if ay&223 != 76 {
		goto b
	}
	ae = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if ae&223 != 76 {
		af = ae
		goto z
	}
	az = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 3, 1))))
	af = az
z:
	A = 4
	C = af & 255
	if C == 0 {
		a = A
		goto a
	}
	if C == 45 {
		a = A
		goto a
	}
	if C != 95 {
		goto b
	}
	a = A
	goto a
n:
	ab = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if ab&223 == 73 {
		goto A
	}
	ac = ab
	ad = l0 + 2
B:
	if ac&223 != 84 {
		goto b
	}
	y = 3
	z = i(*B(p.Add(b, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if z == 0 {
		a = y
		goto a
	}
	if z == 45 {
		a = y
		goto a
	}
	if z != 95 {
		goto b
	}
	a = y
	goto a
p:
	av = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if av&223 != 90 {
		goto b
	}
	Z = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if Z&223 != 69 {
		aa = Z
		goto C
	}
	aw = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 3, 1))))
	aa = aw
C:
	w = 2
	x = aa & 255
	if x == 0 {
		a = w
		goto a
	}
	if x == 45 {
		a = w
		goto a
	}
	if x != 95 {
		goto b
	}
	a = w
	goto a
q:
	au = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 2, 1))))
	X = au
	Y = l0 + 3
	goto r
A:
	ax = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 2, 1))))
	ac = ax
	ad = l0 + 3
	goto B
}
func Fn60381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var as, c, F, at, f, b, G, au, J, w, av, y, aw, ax, z, l i
	var ay, A, az, K, n, aA, aB, L, C, x, aC, o, d, N, O, g i
	var P, Q, q, R, aD, S, T, V, s, aE, W, aF, X, k, aG, aH i
	var Y, aI, aJ, Z, aK, aL, aM, aN, aO, D, aa, ab, aP, aQ, r, ac i
	var ad, ae, af, aR, aS, aT, aU, t, ag, ah, ai, aj, ak, al, am, an i
	var E, ao, ap, aq, ar, aV, e i
	var aW j
	_, _, _ = aG, aN, aP
	as = m.G0
	c = as - 80
	m.G0 = c
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))))
	if F&17 != 0 {
		e = l0
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = base.I32_extend16_s(F)
	if f < 0 {
		goto n
	}
	b = f >> 5
o:
	G = f & 8
	if l5 != 0 {
		goto f
	}
	if G == 0 {
		goto f
	}
	if l1 != 0 {
		goto p
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l2 < b {
		goto q
	}
	J = b
r:
	if l2 < 0 {
		goto s
	}
	w = J
t:
	*I(p.Add(a, v(u(l0))+12)) = au - w
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = av + w<<1
	y = b - w
	if 1023 < y {
		goto u
	}
	aw = y<<5 | f&14
	*H(p.Add(a, v(u(l0))+4)) = h(aw)
	e = l0
a:
	m.G0 = c + 80
	return e
n:
	b = at
	goto o
d:
	if n != b {
		goto v
	}
	aA = Fn60342(m, l0, l3, l4, l5)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	e = aA
	goto a
f:
	n = l1
	goto d
p:
	z = 0
	if l1 < z {
		goto w
	}
	if l1 < b {
		goto x
	}
	l = b
y:
	if l2 < b-l {
		n = l
		goto d
	}
	if l <= 1023 {
		A = l
		goto g
	}
	*I(p.Add(a, v(u(l0))+8)) = l
	ay = f | 65504
	*H(p.Add(a, v(u(l0))+4)) = h(ay)
	K = l
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = K
	e = l0
	goto a
q:
	J = l2
	goto r
s:
	w = 0
	goto t
u:
	*I(p.Add(a, v(u(l0))+8)) = y
	ax = f | 65504
	*H(p.Add(a, v(u(l0))+4)) = h(ax)
	e = l0
	goto a
g:
	az = A<<5 | f&14
	*H(p.Add(a, v(u(l0))+4)) = h(az)
	K = A
	goto z
w:
	if l2 < b {
		n = z
		goto d
	}
	A = z
	goto g
x:
	l = l1
	goto y
v:
	if l3 != 0 {
		goto A
	}
	L = 0
	o = L
	d = L
h:
	N = 0
	if n < b {
		goto B
	}
	O = b
C:
	if n < 0 {
		goto D
	}
	g = O
E:
	P = b - g
	if l2 < P {
		goto F
	}
	Q = P
G:
	if l2 < 0 {
		goto H
	}
	q = Q
I:
	R = b - q
	if d <= R^2147483647 {
		goto J
	}
	Fn60339(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		e = l0
		goto a
	}
b:
	return 0
A:
	C = l3 + l4<<1
	if -1 < l5 {
		o = C
		d = l5
		goto h
	}
	x = 0
K:
	aC = i(*H(p.Add(a, base.MemoryEA(m, v(u(C+x)), 0, 2))))
	if aC != 0 {
		x = x + 2
		goto K
	}
	o = C
	d = x >> 1
	goto h
J:
	S = l0 + 6
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	V = f & 2
	if V != 0 {
		goto L
	}
	s = T
M:
	if G != 0 {
		X = V
		goto N
	}
	if f&4 == 0 {
		W = 1
		goto O
	}
	aE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, T+-4, i(0), 4)))))
	W = base.B2i32(aE == 1)
O:
	if W == 0 {
		goto i
	}
	if u(o+d<<1) <= u(s) {
		goto i
	}
	if u(o) < u(s+b<<1) {
		goto P
	}
i:
	aF = i(*H(p.Add(a, v(u(l0))+4)))
	X = aF & 2
N:
	k = d + R
	if X != 0 {
		goto Q
	}
R:
	r = s
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	ac = 2147483637
	ad = k>>2 + 128
	if ac-k < ad {
		goto S
	}
	ae = ad + k
T:
	af = 0
	aR = Fn60343(m, l0, k, ae, af, c+12, af)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if aR == 0 {
		e = l0
		goto a
	}
	aT = *I(p.Add(a, v(u(l0))+16))
	aU = i(*B(p.Add(a, v(u(l0))+4)))
	if aU&2 != 0 {
		goto U
	}
	t = aT
V:
	if t == r {
		goto W
	}
	if g < 1 {
		goto j
	}
	ag = g << 1
	if ag == 0 {
		goto j
	}
	base.MemoryCopy(m, t, r, ag)
j:
	ah = q + g
	ai = b - ah
	if 0 < ai {
		al = ai
		am = ah
		goto k
	}
c:
	if d < 1 {
		goto l
	}
	ao = d << 1
	if ao == 0 {
		goto l
	}
	base.MemoryCopy(m, t+g<<1, o, ao)
l:
	ap = i(*H(p.Add(a, v(u(l0))+4)))
	if 1023 < k {
		goto X
	}
	aq = ap&31 | k<<5
Y:
	*H(p.Add(a, v(u(l0))+4)) = h(aq)
	ar = *I(p.Add(a, v(u(c))+12))
	if ar == 0 {
		e = l0
		goto a
	}
	Fn59310(m, ar)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	e = l0
	goto a
B:
	O = n
	goto C
D:
	g = N
	goto E
F:
	Q = l2
	goto G
H:
	q = N
	goto I
L:
	s = S
	goto M
m:
	aP = Fn60353(m, c+16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	e = ab
	goto a
Q:
	if k < 30 {
		goto R
	}
	D = c + 16
	if b < 1 {
		r = D
		goto e
	}
	aa = b << 1
	if aa == 0 {
		r = D
		goto e
	}
	base.MemoryCopy(m, c+16, s, aa)
	r = D
	goto e
P:
	aG = Fn60341(m, c+16, o, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 2))))
	if Y&1 == 0 {
		goto Z
	}
	Fn60339(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		ab = l0
		goto m
	}
aa:
	aM = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aN = Fn60353(m, c+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto b
Z:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if Y&2 != 0 {
		goto ab
	}
	Z = aJ
ac:
	aK = Fn60381(m, l0, g, q, Z, 0, d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto aa
	}
	ab = aK
	goto m
ab:
	Z = c + 22
	goto ac
S:
	ae = ac
	goto T
k:
	an = al << 1
	if an == 0 {
		goto c
	}
	E = 1
	base.MemoryCopy(m, t+g<<(uint(E)%32)+d<<(uint(E)%32), r+am<<(uint(E)%32), an)
	goto c
W:
	if q == d {
		goto c
	}
	aj = q + g
	ak = b - aj
	if ak < 1 {
		goto c
	}
	al = ak
	am = aj
	goto k
U:
	t = S
	goto V
X:
	*I(p.Add(a, v(u(l0))+8)) = k
	aq = ap | -32
	goto Y
}
func Fn61552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var aE u
	a := m.M
	var aF, z, A, aG, aH, V, s, W, aI, g, aJ, C, P, aK, D, aL i
	var X, aM, aN, aO, Y, f, aP, aQ, Z, aa, n, aR, ab, aS, aT, d i
	var t, E, aU, aV, aW, aX, w, ac, ad, o, aY, F, ae, af, aZ, a0 i
	var ag, a1, a2, Q, ah, ai, aj, ak, al, am, an, ao, h, G, a3, a4 i
	var a5, a6, a7, a8, a9, ba, bb, c, bc, bd, be, ap, aq, k, H, bf i
	var bg, bh, bi, bj, bk, bl, bm, bn, ar, as, bo, bp, R, bq, br, S i
	var bs, bt, T, bu, bv, bw, at, au, q, bx, av, by, bz, e, x, K i
	var bA, bB, bC, bD, y, aw, ax, r, bE, L, ay, az, bF, bG, aA, bH i
	var bI, l i
	var N, aB, aC, aD, O j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aL, a0, a2, a3, a4, a5, a6, a8, bf, bg, bh, bi, bk, bG, bI
	aF = m.G0
	z = aF - 16
	m.G0 = z
	A = l0 & 2147483647
	if A == 0 {
		goto e
	}
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701428), 4)))))
	if u(aG) < u(A) {
		goto e
	}
	aH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701436), 4)))))
	V = 192
	s = aH + A*V
	if s != V {
		goto m
	}
e:
	W = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = W
	l = W
a:
	m.G0 = z + 16
	return l
m:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+-184)), 0, 1))))
	if aI&128 != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
		l = l0
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(s+-172)), 0, 4)))
	aJ = m.G1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = 0
n:
	aE++
	if aE&8191 == 0 {
		base.SpinRelax()
	}
	aK = 0
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18574988+P, i(0), 4)))))
	if D == aK {
		goto b
	}
	aL = 68
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(68), 4)))))
	aM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(68), 4)))))
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(72), 4)))))
	if u(C) < u(X) {
		goto b
	}
	if u(aM+aN*3904) <= u(C) {
		goto b
	}
	aO = base.I32_rem_u_s(C-X, i(3904))
	if aO == 0 {
		f = C
		goto o
	}
b:
	Y = P + 4
	if Y != 1024 {
		P = Y
		goto n
	}
	f = 0
o:
	if l3 != 0 {
		goto p
	}
	if f == 0 {
		goto c
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if aP != 0 {
		goto q
	}
	aQ = 0
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if Z == aQ {
		goto r
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 3840, 4)))
	n = aa
s:
	aR = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(aR)
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(n+12)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(n+20)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(n+28)), 0, 8))) = N
	ab = n + 36
	if u(ab) < u(aa+Z*36) {
		n = ab
		goto s
	}
r:
	aS = 1
	*B(p.Add(a, u(f))) = b(aS)
q:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 3840, 4)))
	d = aT + g*36
	t = z + 8
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(E)
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, v(u(d))+8)) = aU + E
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	*I(p.Add(a, v(u(d))+20)) = aV + E
	aW = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(d))+16)) = aW + l1
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	*I(p.Add(a, v(u(d))+28)) = aX + l1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	ac = *I(p.Add(a, v(u(d))+24))
	if ac == 0 {
		ad = E
		goto f
	}
	*I(p.Add(a, v(u(d))+24)) = ac + -1
	if u(w) < u(l1) {
		ad = 0
		goto f
	}
	*I(p.Add(a, v(u(d))+32)) = w - l1
	o = 0
g:
	if o == 0 {
		goto t
	}
	aY = m.G0
	F = aY - 16
	m.G0 = F
	ae = *I(p.Add(a, v(u(f))+3768))
	if ae == 0 {
		goto u
	}
	Fn61625(m, ae, o, g)
	a = m.M
h:
	m.G0 = F + 16
t:
	if -1 < l0 {
		goto v
	}
	Q = *I(p.Add(a, v(u(f))+3756))
	if Q == 0 {
		goto w
	}
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 736, 8)))
	aC = aB - base.I64_extend_i32_u(l1)
	if v(aB) < v(aC) {
		goto x
	}
	aD = aC
y:
	*J(p.Add(a, v(u(Q))+736)) = aD
w:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 3844, 4)))
	ai = ah - l1
	if u(ah) < u(ai) {
		goto z
	}
	aj = ai
A:
	*I(p.Add(a, v(u(f))+3844)) = aj
v:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 3860, 4)))
	al = ak - l1
	if u(ak) < u(al) {
		goto B
	}
	am = al
C:
	*I(p.Add(a, v(u(f))+3860)) = am
	an = 0
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, an, i(18695460), 4)))))
	if ao == an {
		goto c
	}
	h = ao + g*36
	G = 1
	base.AtomicStore32_8(m, h, i(0), G)
	a3 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(G)))
	a4 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(24), 4))), base.Ui32(G)))
	a5 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(12), 4))), base.Ui32(l1)))
	a6 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(32), 4))), base.Ui32(l1)))
	a7 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(20), 4))), base.Ui32(G)))
	if a7 != 0 {
		goto D
	}
	a8 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(20), 4))), base.Ui32(i(1))))
D:
	a9 = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, h, i(28), 4))), base.Ui32(l1)))
	if u(l1) <= u(a9) {
		goto c
	}
	ba = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(28), 4))), u(ba))
c:
	*I(p.Add(a, u(l2))) = 0
	l = l0
	goto a
p:
	bb = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691392, 1))))
	if bb != 1 {
		l = l0
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+544)), 0, 4)))
	if c == 0 {
		l = l0
		goto a
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+-188)), 0, 1))))
	if bc&1 == 0 {
		l = l0
		goto a
	}
	bd = 0
	be = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691456, 1))))
	if be&1 == bd {
		l = l0
		goto a
	}
	ap = 0
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ap, i(18695460), 4)))))
	if aq == ap {
		goto i
	}
	k = aq + g*36
	H = 1
	base.AtomicStore32_8(m, k, i(0), H)
	bf = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, k, i(8), 4))), base.Ui32(H)))
	bg = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, k, i(20), 4))), base.Ui32(H)))
	bh = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, k, i(16), 4))), base.Ui32(l1)))
	bi = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, k, i(28), 4))), base.Ui32(l1)))
	bj = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, k, i(24), 4))), base.Ui32(H)))
	if bj != 0 {
		goto E
	}
	bk = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, k, i(24), 4))), base.Ui32(i(1))))
E:
	bl = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, k, i(32), 4))), base.Ui32(l1)))
	if u(l1) <= u(bl) {
		goto i
	}
	bm = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, k, i(32), 4))), u(bm))
i:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(s+-180)), 0, 4)))
	ar = bn << 19
	if -1 < ar {
		goto F
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3756, 4)))
	if as == 0 {
		goto G
	}
	Fn24061(m, as+72, l1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto H
	}
G:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3844, 4)))
	R = bp + l1
	*I(p.Add(a, v(u(c))+3844)) = R
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3848, 4)))
	if u(R) <= u(bq) {
		goto I
	}
	*I(p.Add(a, v(u(c))+3848)) = R
I:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3860, 4)))
	S = br + l1
	*I(p.Add(a, v(u(c))+3860)) = S
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3864, 4)))
	if u(S) <= u(bs) {
		goto d
	}
	*I(p.Add(a, v(u(c))+3864)) = S
d:
	bv = i(*B(p.Add(a, u(c))))
	if bv != 0 {
		goto J
	}
	bw = 0
	at = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if at == bw {
		goto K
	}
	au = *I(p.Add(a, v(u(c))+3840))
	q = au
L:
	bx = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(bx)
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q+4)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(q+12)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(q+20)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(q+28)), 0, 8))) = O
	av = q + 36
	if u(av) < u(au+at*36) {
		q = av
		goto L
	}
K:
	by = 1
	*B(p.Add(a, u(c))) = b(by)
J:
	bz = *I(p.Add(a, v(u(c))+3840))
	e = bz + g*36
	x = z + 8
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(K)
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(e))+4)) = bA + K
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	*I(p.Add(a, v(u(e))+24)) = bB + K
	bC = *I(p.Add(a, v(u(e))+12))
	*I(p.Add(a, v(u(e))+12)) = bC + l1
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	*I(p.Add(a, v(u(e))+32)) = bD + l1
	y = *I(p.Add(a, v(u(e))+28))
	aw = *I(p.Add(a, v(u(e))+20))
	if aw == 0 {
		ax = K
		goto j
	}
	*I(p.Add(a, v(u(e))+20)) = aw + -1
	if u(y) < u(l1) {
		ax = 0
		goto j
	}
	*I(p.Add(a, v(u(e))+28)) = y - l1
	r = 0
k:
	if r == 0 {
		goto M
	}
	bE = m.G0
	L = bE - 16
	m.G0 = L
	ay = *I(p.Add(a, v(u(c))+3768))
	if ay == 0 {
		goto N
	}
	Fn61624(m, ay, r, g)
	a = m.M
l:
	m.G0 = L + 16
M:
	*I(p.Add(a, u(l2))) = c
	l = ar&-2147483648 | A
	goto a
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = ad
	if !(u(w) < u(l1)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 0
		*I(p.Add(a, v(u(d))+32)) = w - l1
		o = t
		goto g
	}
	*I(p.Add(a, v(u(d))+32)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = l1 - w
	o = t
	goto g
u:
	af = *I(p.Add(a, v(u(f))+3764))
	if af == 0 {
		goto O
	}
	aZ = Fn62156(m, af)
	a = m.M
	a0 = Fn61594(m, aZ+g*36, o, F+8)
	a = m.M
O:
	ag = *I(p.Add(a, v(u(f))+3760))
	if ag != 0 {
		Fn61786(m, ag, o, g)
		a = m.M
		goto h
	}
	a1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18695460), 4)))))
	a2 = Fn61594(m, a1+g*36, o, F+8)
	a = m.M
	goto h
x:
	aD = 0
	goto y
z:
	aj = 0
	goto A
B:
	am = 0
	goto C
F:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3860, 4)))
	T = bt + l1
	*I(p.Add(a, v(u(c))+3860)) = T
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3864, 4)))
	if u(T) <= u(bu) {
		goto d
	}
	*I(p.Add(a, v(u(c))+3864)) = T
	goto d
H:
	return 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = ax
	if !(u(y) < u(l1)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = 0
		*I(p.Add(a, v(u(e))+28)) = y - l1
		r = x
		goto k
	}
	*I(p.Add(a, v(u(e))+28)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = l1 - y
	r = x
	goto k
N:
	az = *I(p.Add(a, v(u(c))+3764))
	if az == 0 {
		goto P
	}
	bF = Fn62156(m, az)
	a = m.M
	bG = Fn61593(m, bF+g*36, r, L+8)
	a = m.M
P:
	aA = *I(p.Add(a, v(u(c))+3760))
	if aA != 0 {
		Fn61785(m, aA, r, g)
		a = m.M
		goto l
	}
	bH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18695460), 4)))))
	bI = Fn61593(m, bH+g*36, r, L+8)
	a = m.M
	goto l
}
func Fn65836(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, c, o, C, V, g, e, D, aA, W, aB, E, q, X, d, aC i
	var Y, r, F, s, aD, aE, h, aF, Z, G, aa, ab, H, ac, K, ad i
	var L, b, ae, af, ag, N, O, ah, ai, aj, P, ak, k, al, Q, f i
	var R, am, an, ao, ap, aG, aq, ar, l, n, as, at, x, S, au, T i
	var aH, av, aw, ax, y, t, aI, aJ, w, ay, U, az i
	var z, aK, aL, aM, aN, A, aO, aP, aQ, aR, aS j
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = l1 - B
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	C = o + -2
	V = i(3) << (uint(C) % 32)
	g = *I(p.Add(a, v(u(l0))+28))
	if u(V) < u(c) {
		goto e
	}
	e = g
f:
	D = 1
	aA = *I(p.Add(a, v(u(l0))+188))
	W = D << (uint(aA) % 32)
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	E = i(j(D<<(uint(aB)%32)) + j(i(-3)))
	q = D << (uint(C) % 32)
	X = q << 2
	d = *I(p.Add(a, v(u(l0))+92))
	aC = *I(p.Add(a, v(u(l0))+100))
	if u(c) <= u(g) {
		goto g
	}
	Y = 2
	z = base.I64_extend_i32_u(66 - o)
	r = g
	F = d + (g<<(uint(Y)%32) + X - e<<(uint(Y)%32))
h:
	s = B + r
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	switch aD + -5 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	h = i(u(aE*-1640531535) >> (uint(34-o) % 32))
b:
	if u(r) < u(e) {
		goto m
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(d+h<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = aF
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+h<<2)), 0, 4))) = r
	Z = r + 1
	if u(Z) < u(c) {
		r = Z
		F = F + 4
		goto h
	}
g:
	if u(W) < u(c-g) {
		goto n
	}
	G = g
o:
	aa = d + X
	ab = 1
	if u(ab) < u(E) {
		goto p
	}
	H = ab
q:
	ac = 255
	if u(H) < u(ac) {
		goto r
	}
	K = ac
s:
	ad = 0
	L = ad
	b = ad
t:
	ae = d + L<<2
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if u(e) <= u(af) {
		goto u
	}
	l = 0
	n = b
a:
	*I(p.Add(a, u(ae))) = l
	as = L + 1
	if as != q {
		L = as
		b = n
		goto t
	}
	at = -4
	x = i(j(i(16)<<(uint(C)%32))+j(d)) + -16
	S = q<<4 + d + at
	au = q
	T = q<<2 + d + at
v:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = aH
	av = -16
	aw = au + -1
	if aw != 0 {
		x = x + av
		S = S + av
		au = aw
		T = T + -4
		goto v
	}
	ax = *I(p.Add(a, v(u(l0))+28))
	if u(c) <= u(ax) {
		goto w
	}
	A = base.I64_extend_i32_u(66 - o)
	y = ax
x:
	t = B + y
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	switch aI + -5 {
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
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = i(u(aJ*-1640531535) >> (uint(34-o) % 32))
c:
	ay = 4
	U = d + w<<(uint(ay)%32)
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	*I(p.Add(a, u(U))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(U+ay)), 0, 8))) = aS
	az = y + 1
	if u(az) < u(c) {
		y = az
		goto x
	}
w:
	*I(p.Add(a, v(u(l0))+28)) = c
	return
e:
	e = c - V
	goto f
l:
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	h = base.I32_wrap_i64(j(v(aN*-3523014627327384477) >> (uint(z) % 64)))
	goto b
k:
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	h = base.I32_wrap_i64(j(v(aM*-3523014627193167104) >> (uint(z) % 64)))
	goto b
j:
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	h = base.I32_wrap_i64(j(v(aL*-3523014627193847808) >> (uint(z) % 64)))
	goto b
i:
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	h = base.I32_wrap_i64(j(v(aK*-3523014627271114752) >> (uint(z) % 64)))
	goto b
n:
	G = c - W
	goto o
p:
	H = E
	goto q
r:
	K = H
	goto s
u:
	ag = 0
	N = af
	O = ag
	ah = ag
C:
	ai = O + 1
	aj = ah + base.B2i32(u(N) < u(G))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aa+(N-e)<<2)), 0, 4)))
	if u(P) < u(e) {
		goto D
	}
	if u(O) < 2 {
		N = P
		O = ai
		ah = aj
		goto C
	}
D:
	ak = 0
	if ai != 3 {
		l = ak
		n = b
		goto a
	}
	if E == 0 {
		l = ak
		n = b
		goto a
	}
	k = P
	al = K * 255
	Q = aC + b<<2
	f = 0
	R = aj
E:
	if u(G) <= u(k) {
		an = R
		goto F
	}
	if k == 0 {
		goto d
	}
	am = R + 1
	if 3 < u(am) {
		goto d
	}
	an = am
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = k
	if u(e) <= u(k) {
		goto G
	}
	ao = 1
	l = b<<8 + f + ao
	n = b + f + ao
	goto a
d:
	if f != 0 {
		goto H
	}
	ar = 0
I:
	l = ar
	n = b + f
	goto a
J:
	l = b<<8 - ap
	n = b + f + 1
	goto a
G:
	ap = al + -256
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aa+(k-e)<<2)), 0, 4)))
	aq = f + 1
	if K != aq {
		k = aG
		al = ap
		Q = Q + 4
		f = aq
		R = an
		goto E
	}
	goto J
H:
	ar = b<<8 + f
	goto I
B:
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	w = base.I32_wrap_i64(j(v(aR*-3523014627327384477) >> (uint(A) % 64)))
	goto c
A:
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	w = base.I32_wrap_i64(j(v(aQ*-3523014627193167104) >> (uint(A) % 64)))
	goto c
z:
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	w = base.I32_wrap_i64(j(v(aP*-3523014627193847808) >> (uint(A) % 64)))
	goto c
y:
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	w = base.I32_wrap_i64(j(v(aO*-3523014627271114752) >> (uint(A) % 64)))
	goto c
}
func Fn65849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, b, aI, aJ, aK, aL, ak, ce, aM, aN, cf, al, am, aO, N, cg i
	var ch, ci, aP, cj, aQ, ck, aR, aS, c, an, aT, cl, aU, k, aV, cm i
	var aW, cn, ao, aX, aY, aZ, a0, a1, l, n, X, ap, co, cp, a2, a3 i
	var Y, a4, aq, a5, a6, a7, o, O, cq, cr, a8, q, ar, cs, ct, a9 i
	var r, s, Z, ba, t, d, P, as, bb, bc, bd, be, cu, e, at, au i
	var bf, Q, av, aw, ax, cv, R, bg, aa, bh, bi, bj, w, bk, bl, bm i
	var bn, bo, S, x, cw, cx, bp, ay, y, cy, cz, bq, g, ab, br, bs i
	var bt, bu, bv, z, bw, bx, by, bz, bA, T, A, cA, cB, bB, az, C i
	var cC, cD, bC, aA, bD, ac, ad, bE, aB, bF, bG, bH, ae, bI, bJ, f i
	var af, aC, bK, bL, aD, cE, U, bM, ag, bN, bO, bP, D, bQ, bR, bS i
	var bT, bU, V, E, cF, cG, bV, aE, F, cH, cI, bW, h, ah, bX, bY i
	var bZ, b0, b1, G, b2, b3, b4, b5, b6, W, J, cJ, cK, b7, aF, K i
	var cL, cM, b8, aG, b9, ai, aj, ca, aH, cb, cc, cd i
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = l1 - L
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	aJ = i(1) << (uint(aI) % 32)
	aK = b - aJ
	if u(b) < u(aK) {
		goto s
	}
	aL = aK
t:
	ak = *I(p.Add(a, v(u(l0))+16))
	ce = *I(p.Add(a, v(u(l0))+184))
	aM = i(1) << (uint(ce) % 32)
	if u(aM) < u(b-ak) {
		goto u
	}
	aN = ak
v:
	cf = *I(p.Add(a, v(u(l0))+24))
	if cf != 0 {
		goto w
	}
	al = aN
x:
	am = *I(p.Add(a, v(u(l0))+28))
	if u(b) < u(am) {
		goto y
	}
	aO = b
z:
	N = *I(p.Add(a, v(u(l0))+180))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 92, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 192, 4)))
	aP = cg + i(u(ch*-1640531535)>>(uint(34-ci)%32))<<4
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	aQ = 32 - cj
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	aR = i(1) << (uint(ck) % 32)
	aS = *I(p.Add(a, v(u(l0))+12))
	c = L + aS
	an = -1
	aT = *I(p.Add(a, v(u(l0))+92))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	aU = *I(p.Add(a, v(u(l0))+100))
	k = am
A:
	if aO == k {
		goto B
	}
	aV = 2
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(L+k)), 0, 4)))
	aW = aT + i(u(cm*-1640531535)>>(uint(aQ)%32))<<(uint(aV)%32)
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aU+k&i(j(an<<(uint(aI)%32))^j(an))<<(uint(aV)%32))), 0, 4))) = cn
	*I(p.Add(a, u(aW))) = k
	if cl == 0 {
		k = k + 1
		goto A
	}
B:
	*I(p.Add(a, v(u(l0))+28)) = b
	ao = *I(p.Add(a, u(l1)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aT+i(u(ao*-1640531535)>>(uint(aQ)%32))<<2)), 0, 4)))
	if u(aX) < u(al) {
		t = 3
		d = aR
		goto a
	}
	aY = -3
	aZ = 4
	a0 = 3
	a1 = l2 + aY
	l = aX
	n = a0
	X = aR
C:
	ap = L + l
	co = *I(p.Add(a, base.MemoryEA(m, v(u(ap+n+-3)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(l1+aY+n)), 0, 4)))
	if co != cp {
		s = n
		goto b
	}
	if u(l1) < u(a1) {
		goto D
	}
	o = l1
	O = ap
E:
	if u(l2+-1) <= u(o) {
		q = o
		ar = O
		goto c
	}
	cq = i(*H(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 2))))
	cr = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	if cq != cr {
		q = o
		ar = O
		goto c
	}
	a8 = 2
	q = o + a8
	ar = O + a8
c:
	if u(l2) <= u(q) {
		a9 = q
		goto F
	}
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	a9 = q + base.B2i32(cs == ct)
F:
	r = a9 - l1
d:
	if u(r) <= u(n) {
		s = n
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = b + a0 - l
	if l1+r != l2 {
		s = r
		goto b
	}
	t = r
	d = X
a:
	P = *I(p.Add(a, u(N)))
	as = *I(p.Add(a, v(u(N))+4))
	bb = 0
G:
	bc = bb + 4
	if bc != 12 {
		bb = bc
		goto G
	}
	bd = P - (aS + as)
	be = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 12, 4)))
	cu = *I(p.Add(a, v(u(N))+100))
	if d != 0 {
		goto H
	}
	aB = t
	bF = 0
I:
	bG = d - bF
	bH = be & 255
	if u(bG) < u(bH) {
		goto J
	}
	ae = bH
K:
	if ae == 0 {
		cb = aB
		goto e
	}
	bI = ae
L:
	bJ = bI + -1
	if bJ != 0 {
		bI = bJ
		goto L
	}
	f = l1 + 4
	af = aB
	aC = cu + i(u(be)>>8)<<2
	bK = ae
M:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	aD = as + bL
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	if cE != ao {
		aj = af
		goto f
	}
	U = aD + 4
	bM = f + (P - U)
	if u(bM) < u(l2) {
		goto N
	}
	ag = l2
O:
	bN = ag + -3
	if u(bN) <= u(f) {
		V = U
		E = f
		goto g
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if bO != bP {
		goto P
	}
	cd = 8
	D = 0
Q:
	bQ = l1 + cd + D
	if u(bN) <= u(bQ) {
		goto R
	}
	bR = D + 4
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(aD+cd+D)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 4)))
	if bS == bT {
		D = bR
		goto Q
	}
	h = i(u(base.I32_ctz(bT^bS))>>3) + bR
h:
	if U+h != P {
		b9 = h
		goto S
	}
	ah = f + h
	bX = l2 + -3
	if u(ah) < u(bX) {
		goto T
	}
	W = c
	J = ah
U:
	if u(l2+-1) <= u(J) {
		aF = W
		K = J
		goto i
	}
	cJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 2))))
	cK = i(*H(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 2))))
	if cJ != cK {
		aF = W
		K = J
		goto i
	}
	b7 = 2
	aF = W + b7
	K = J + b7
i:
	if u(l2) <= u(K) {
		b8 = K
		goto V
	}
	cL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	cM = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	b8 = K + base.B2i32(cL == cM)
V:
	aG = b8 - ah
j:
	b9 = aG + h
S:
	ai = b9 + 4
	if u(ai) <= u(af) {
		aj = af
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = b + bd + 3 - bL
	if l1+ai == l2 {
		aH = ai
		goto k
	}
	aj = ai
f:
	ca = bK + -1
	if ca != 0 {
		af = aj
		aC = aC + 4
		bK = ca
		goto M
	}
	aH = aj
k:
	return aH
s:
	aL = 0
	goto t
u:
	aN = b - aM
	goto v
w:
	al = ak
	goto x
y:
	aO = am
	goto z
W:
	t = s
	d = Z
	goto a
b:
	if u(l) <= u(aL) {
		t = s
		d = X
		goto a
	}
	Z = X + -1
	if Z == 0 {
		t = s
		d = Z
		goto a
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(aU+l&i(j(aJ)+j(an))<<2)), 0, 4)))
	if u(al) <= u(ba) {
		l = ba
		n = s
		X = Z
		goto C
	}
	goto W
D:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	a3 = *I(p.Add(a, u(l1)))
	if a2 != a3 {
		goto X
	}
	Y = 0
Y:
	a4 = L + aZ + l + Y
	aq = l1 + aZ + Y
	if u(a1) <= u(aq) {
		o = aq
		O = a4
		goto E
	}
	a5 = Y + 4
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if a6 == a7 {
		Y = a5
		goto Y
	}
	r = i(u(base.I32_ctz(a7^a6))>>3) + a5
	goto d
X:
	r = i(u(base.I32_ctz(a3^a2)) >> 3)
	goto d
e:
	return cb
H:
	e = l1 + 4
	at = 3
	if u(d) < u(at) {
		goto Z
	}
	au = at
aa:
	bf = au
	Q = t
	av = aP
ab:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if aw == 0 {
		cb = Q
		goto e
	}
	ax = as + aw
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	if cv != ao {
		ad = Q
		goto l
	}
	R = ax + 4
	bg = e + (P - R)
	if u(bg) < u(l2) {
		goto ac
	}
	aa = l2
ad:
	bh = aa + -3
	if u(bh) <= u(e) {
		S = R
		x = e
		goto m
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if bi != bj {
		goto ae
	}
	cc = 8
	w = 0
af:
	bk = l1 + cc + w
	if u(bh) <= u(bk) {
		goto ag
	}
	bl = w + 4
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ax+cc+w)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	if bm == bn {
		w = bl
		goto af
	}
	g = i(u(base.I32_ctz(bn^bm))>>3) + bl
n:
	if R+g != P {
		bD = g
		goto ah
	}
	ab = e + g
	br = l2 + -3
	if u(ab) < u(br) {
		goto ai
	}
	T = c
	A = ab
aj:
	if u(l2+-1) <= u(A) {
		az = T
		C = A
		goto o
	}
	cA = i(*H(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 2))))
	cB = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 2))))
	if cA != cB {
		az = T
		C = A
		goto o
	}
	bB = 2
	az = T + bB
	C = A + bB
o:
	if u(l2) <= u(C) {
		bC = C
		goto ak
	}
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	bC = C + base.B2i32(cC == cD)
ak:
	aA = bC - ab
p:
	bD = aA + g
ah:
	ac = bD + 4
	if u(ac) <= u(Q) {
		ad = Q
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = b + bd + at - aw
	if l1+ac == l2 {
		aH = ac
		goto k
	}
	ad = ac
l:
	bE = bf + -1
	if bE != 0 {
		bf = bE
		Q = ad
		av = av + 4
		goto ab
	}
	aB = ad
	bF = au
	goto I
Z:
	au = d
	goto aa
ae:
	g = i(u(base.I32_ctz(bj^bi)) >> 3)
	goto n
m:
	if u(aa+-1) <= u(x) {
		ay = S
		y = x
		goto q
	}
	cw = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 2))))
	cx = i(*H(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 2))))
	if cw != cx {
		ay = S
		y = x
		goto q
	}
	bp = 2
	ay = S + bp
	y = x + bp
q:
	if u(aa) <= u(y) {
		bq = y
		goto al
	}
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	bq = y + base.B2i32(cy == cz)
al:
	g = bq - e
	goto n
ac:
	aa = bg
	goto ad
ag:
	bo = 4
	S = R + w + bo
	x = e + w + bo
	goto m
am:
	aA = i(u(base.I32_ctz(bt^bs)) >> 3)
	goto p
ai:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if bs != bt {
		goto am
	}
	bu = 4
	bv = e + g
	z = 0
an:
	bw = bv + bu + z
	if u(br) <= u(bw) {
		goto ao
	}
	bx = z + 4
	by = *I(p.Add(a, base.MemoryEA(m, v(u(c+bu+z)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4)))
	if by == bz {
		z = bx
		goto an
	}
	aA = i(u(base.I32_ctz(bz^by))>>3) + bx
	goto p
ao:
	bA = 4
	T = c + z + bA
	A = bv + z + bA
	goto aj
J:
	ae = bG
	goto K
P:
	h = i(u(base.I32_ctz(bP^bO)) >> 3)
	goto h
g:
	if u(ag+-1) <= u(E) {
		aE = V
		F = E
		goto r
	}
	cF = i(*H(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 2))))
	cG = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 2))))
	if cF != cG {
		aE = V
		F = E
		goto r
	}
	bV = 2
	aE = V + bV
	F = E + bV
r:
	if u(ag) <= u(F) {
		bW = F
		goto ap
	}
	cH = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))))
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	bW = F + base.B2i32(cH == cI)
ap:
	h = bW - f
	goto h
N:
	ag = bM
	goto O
R:
	bU = 4
	V = U + D + bU
	E = f + D + bU
	goto g
aq:
	aG = i(u(base.I32_ctz(bZ^bY)) >> 3)
	goto j
T:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if bY != bZ {
		goto aq
	}
	b0 = 4
	b1 = f + h
	G = 0
ar:
	b2 = b1 + b0 + G
	if u(bX) <= u(b2) {
		goto as
	}
	b3 = G + 4
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(c+b0+G)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 4)))
	if b4 == b5 {
		G = b3
		goto ar
	}
	aG = i(u(base.I32_ctz(b5^b4))>>3) + b3
	goto j
as:
	b6 = 4
	W = c + G + b6
	J = b1 + G + b6
	goto U
}
func Fn66201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64) int32 {
	a := m.M
	var ax, d, c, e, s, G, ay, az, aA, aB, aC, aD, aE, f, J, g i
	var aF, aG, aH, K, L, N, aI, aJ, aK, h, O, P, aL, aM, k, Q i
	var aN, aO, t, R, T, w, aP, U, aQ, aR, V, aS, x, W, aT, aU i
	var aV, aW, X, aX, aY, Y, Z, aa, l, ab, ac, n, y, ad, ae, z i
	var af, ag, ah, o, aZ, ai, aj, A, C, ak, a0, al, D, am, a1, an i
	var q, a2, a3, a4, a5, E, a6, a7, ao, a8, a9, ap, ba, aq, ar, F i
	var bb, as, bc, bd, at, be, r, au, bf, bg, bh, bi, bj, bk, av, bl i
	var bm, aw, bn, bo, b i
	_ = aZ
	ax = m.G0
	d = ax - 16
	m.G0 = d
	c = l4 + base.I32_wrap_i64(j(v(l3)>>32))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 2))))
	s = e & 48
	if s != 32 {
		goto g
	}
	G = e & 448
	if G == 64 {
		goto h
	}
	if G != 0 {
		goto i
	}
	ay = Fn66202(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	b = ay
a:
	m.G0 = d + 16
	return b
g:
	f = base.I32_wrap_i64(l3)
	J = f & 7
	g = e & 448
	if g == 64 {
		goto j
	}
	if g != 0 {
		goto c
	}
	if J != 2 {
		goto c
	}
k:
	if s == 48 {
		goto l
	}
	K = 0
	if s != 16 {
		h = K
		goto d
	}
	L = *I(p.Add(a, v(u(c))+4))
	N = l0 + i(u(L)>>3)&536870908
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, u(N))) = i(j(i(1)<<(uint(L)%32)) | j(aI))
	h = K
d:
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	if O == 0 {
		goto m
	}
	P = l0 + O
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, u(P))) = aL | base.I32_wrap_i64(l5)
m:
	aM = *I(p.Add(a, u(c)))
	k = l0 + aM
	Q = e & 1536
	if Q != 1024 {
		goto n
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 4)))
	aO = i(*H(p.Add(a, v(u(c))+8)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aN+l4+aO<<3)), 0, 4)))
	if h != 0 {
		goto o
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if R != 0 {
		x = R
		goto p
	}
o:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if w&1 == 0 {
		U = w
		goto q
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(w&-2)), 0, 4)))
	U = aP
q:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 12, 4)))
	V = m.T0[aR].(func(*base.Module, i, i) i)(m, T, U)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = V
	x = V
p:
	if g != 64 {
		goto r
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 68, 4)))
	*I(p.Add(a, v(u(l2))+68)) = W + -1
	if W < 1 {
		goto e
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 4)))
	*I(p.Add(a, v(u(l2))+72)) = aT + 1
	aU = Fn66136(m, x, l1, l2, t)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	aW = *I(p.Add(a, v(u(l2))+60))
	X = 0
	*I(p.Add(a, v(u(l2))+60)) = X
	aX = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(l2))+72)) = aX + -1
	aY = *I(p.Add(a, v(u(l2))+68))
	*I(p.Add(a, v(u(l2))+68)) = aY + 1
	if aW == f {
		goto s
	}
	Y = X
t:
	b = Y
	goto a
i:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	aD = m.T0[aC].(func(*base.Module, i, i, i, j, i, j) i)(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	b = aD
	goto a
h:
	aA = Fn66203(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		b = aA
		goto a
	}
b:
	return 0
c:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	aG = m.T0[aF].(func(*base.Module, i, i, i, j, i, j) i)(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	b = aG
	goto a
j:
	if J == 3 {
		goto k
	}
	goto c
l:
	aJ = Fn66152(m, l4, c, i(u(f)>>3), l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	h = aJ
	goto d
e:
	b = 0
	goto a
n:
	if h != 0 {
		goto u
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if ao != 0 {
		r = ao
		goto v
	}
u:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 4)))
	a9 = i(*H(p.Add(a, v(u(c))+8)))
	ap = a8 + l4 + a9<<3
	if Q == 512 {
		aq = ap
		goto w
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	aq = ba
w:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if F&1 == 0 {
		as = F
		goto x
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(F&-2)), 0, 4)))
	as = bb
x:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 12, 4)))
	at = m.T0[bd].(func(*base.Module, i, i) i)(m, ar, as)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = at
	r = at
v:
	if g != 64 {
		goto y
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 68, 4)))
	*I(p.Add(a, v(u(l2))+68)) = au + -1
	if au < 1 {
		goto e
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 4)))
	*I(p.Add(a, v(u(l2))+72)) = bf + 1
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 40, 4)))
	bi = m.T0[bh].(func(*base.Module, i, i, i) i)(m, r, l1, l2)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	bk = *I(p.Add(a, v(u(l2))+60))
	av = 0
	*I(p.Add(a, v(u(l2))+60)) = av
	bl = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(l2))+72)) = bl + -1
	bm = *I(p.Add(a, v(u(l2))+68))
	*I(p.Add(a, v(u(l2))+68)) = bm + 1
	if bk == f {
		goto z
	}
	aw = av
A:
	b = aw
	goto a
r:
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	aa = Z & 255
	l = 0
	if Z < l {
		goto B
	}
	al = aa
	D = l1 + 1
C:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 68, 4)))
	if am < 1 {
		b = l
		goto a
	}
	*I(p.Add(a, v(u(l2))+68)) = am + -1
	a1 = *I(p.Add(a, v(u(l2))+16))
	an = *I(p.Add(a, v(u(l2))+4))
	q = D - an + al
	*I(p.Add(a, v(u(l2))+16)) = q
	*I(p.Add(a, u(l2))) = an + q>>31&q
	a2 = Fn66136(m, x, D, l2, t)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = *I(p.Add(a, v(u(l2))+68))
	*I(p.Add(a, v(u(l2))+68)) = a4 + 1
	a5 = *I(p.Add(a, v(u(l2))+16))
	E = a5 + (a1 - q)
	*I(p.Add(a, v(u(l2))+16)) = E
	a6 = *I(p.Add(a, v(u(l2))+60))
	if a6 != 0 {
		b = l
		goto a
	}
	a7 = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, u(l2))) = a7 + E>>31&E
	b = a2
	goto a
s:
	Y = aU
	goto t
B:
	ab = d + 8
	ac = aa
	n = l1 + 2
	y = 7
D:
	ad = -1
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(n+ad)), 0, 1))))
	z = i(j((ae&255+ad)<<(uint(y)%32)) + j(ac))
	if 0 <= ae {
		A = z
		C = n
		goto f
	}
	af = y + 7
	if af != 28 {
		ac = z
		n = n + 1
		y = af
		goto D
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if u(ag) <= 7 {
		goto E
	}
	ah = 0
	A = ah
	C = ah
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = A
	*I(p.Add(a, u(ab))) = C
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if ak == 0 {
		b = l
		goto a
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	al = a0
	D = ak
	goto C
E:
	o = z + ag<<28 + -268435456
	aZ = base.B2i32(2147483631 < u(o))
	if 2147483631 < u(o) {
		goto F
	}
	ai = o
G:
	if 2147483631 < u(o) {
		goto H
	}
	aj = l1 + 5
I:
	A = ai
	C = aj
	goto f
F:
	ai = 0
	goto G
H:
	aj = 0
	goto I
y:
	bn = Fn66296(m, l2, r, l1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	b = bn
	goto a
z:
	aw = bi
	goto A
}
func Fn66207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64) int32 {
	a := m.M
	var ax, d, c, e, s, G, ay, az, aA, aB, aC, aD, aE, f, J, g i
	var aF, aG, aH, K, L, N, aI, aJ, aK, h, aL, aM, O, P, aN, aO i
	var k, Q, aP, aQ, t, R, T, w, aR, U, aS, aT, V, aU, x, W i
	var aV, aW, aX, aY, X, aZ, a0, Y, Z, aa, l, ab, ac, n, y, ad i
	var ae, z, af, ag, ah, o, a1, ai, aj, A, C, ak, a2, al, D, am i
	var a3, an, q, a4, a5, a6, a7, E, a8, a9, ao, ba, bb, ap, bc, aq i
	var ar, F, bd, as, be, bf, at, bg, r, au, bh, bi, bj, bk, bl, bm i
	var av, bn, bo, aw, bp, bq, b i
	_ = a1
	ax = m.G0
	d = ax - 16
	m.G0 = d
	c = l4 + base.I32_wrap_i64(j(v(l3)>>32))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 2))))
	s = e & 48
	if s != 32 {
		goto g
	}
	G = e & 448
	if G == 64 {
		goto h
	}
	if G != 0 {
		goto i
	}
	ay = Fn66202(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	b = ay
b:
	m.G0 = d + 16
	return b
g:
	f = base.I32_wrap_i64(l3)
	J = f & 7
	g = e & 448
	if g == 64 {
		goto j
	}
	if g != 0 {
		goto c
	}
	if J != 2 {
		goto c
	}
k:
	if s == 48 {
		goto l
	}
	K = 0
	if s != 16 {
		h = K
		goto d
	}
	L = *I(p.Add(a, v(u(c))+4))
	N = l0 + i(u(L)>>3)&536870908
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, u(N))) = i(j(i(1)<<(uint(L)%32)) | j(aI))
	h = K
d:
	aL = Fn66153(m, l0, l4)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	if O == 0 {
		goto m
	}
	P = l0 + O
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, u(P))) = aN | base.I32_wrap_i64(l5)
m:
	aO = *I(p.Add(a, u(c)))
	k = aL + aO
	Q = e & 1536
	if Q != 1024 {
		goto n
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 4)))
	aQ = i(*H(p.Add(a, v(u(c))+8)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aP+l4+aQ<<3)), 0, 4)))
	if h != 0 {
		goto o
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if R != 0 {
		x = R
		goto p
	}
o:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if w&1 == 0 {
		U = w
		goto q
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(w&-2)), 0, 4)))
	U = aR
q:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 12, 4)))
	V = m.T0[aT].(func(*base.Module, i, i) i)(m, T, U)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = V
	x = V
p:
	if g != 64 {
		goto r
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 68, 4)))
	*I(p.Add(a, v(u(l2))+68)) = W + -1
	if W < 1 {
		goto e
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 4)))
	*I(p.Add(a, v(u(l2))+72)) = aV + 1
	aW = Fn66136(m, x, l1, l2, t)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, v(u(l2))+60))
	X = 0
	*I(p.Add(a, v(u(l2))+60)) = X
	aZ = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(l2))+72)) = aZ + -1
	a0 = *I(p.Add(a, v(u(l2))+68))
	*I(p.Add(a, v(u(l2))+68)) = a0 + 1
	if aY == f {
		goto s
	}
	Y = X
t:
	b = Y
	goto b
i:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	aD = m.T0[aC].(func(*base.Module, i, i, i, j, i, j) i)(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	b = aD
	goto b
h:
	aA = Fn66203(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		b = aA
		goto b
	}
a:
	return 0
c:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	aG = m.T0[aF].(func(*base.Module, i, i, i, j, i, j) i)(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	b = aG
	goto b
j:
	if J == 3 {
		goto k
	}
	goto c
l:
	aJ = Fn66152(m, l4, c, i(u(f)>>3), l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	h = aJ
	goto d
e:
	b = 0
	goto b
n:
	if h != 0 {
		goto u
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if ao != 0 {
		r = ao
		goto v
	}
u:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 4)))
	bb = i(*H(p.Add(a, v(u(c))+8)))
	ap = ba + l4 + bb<<3
	if Q == 512 {
		aq = ap
		goto w
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	aq = bc
w:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if F&1 == 0 {
		as = F
		goto x
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(F&-2)), 0, 4)))
	as = bd
x:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 12, 4)))
	at = m.T0[bf].(func(*base.Module, i, i) i)(m, ar, as)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = at
	r = at
v:
	if g != 64 {
		goto y
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 68, 4)))
	*I(p.Add(a, v(u(l2))+68)) = au + -1
	if au < 1 {
		goto e
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 4)))
	*I(p.Add(a, v(u(l2))+72)) = bh + 1
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 40, 4)))
	bk = m.T0[bj].(func(*base.Module, i, i, i) i)(m, r, l1, l2)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, v(u(l2))+60))
	av = 0
	*I(p.Add(a, v(u(l2))+60)) = av
	bn = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(l2))+72)) = bn + -1
	bo = *I(p.Add(a, v(u(l2))+68))
	*I(p.Add(a, v(u(l2))+68)) = bo + 1
	if bm == f {
		goto z
	}
	aw = av
A:
	b = aw
	goto b
r:
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	aa = Z & 255
	l = 0
	if Z < l {
		goto B
	}
	al = aa
	D = l1 + 1
C:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 68, 4)))
	if am < 1 {
		b = l
		goto b
	}
	*I(p.Add(a, v(u(l2))+68)) = am + -1
	a3 = *I(p.Add(a, v(u(l2))+16))
	an = *I(p.Add(a, v(u(l2))+4))
	q = D - an + al
	*I(p.Add(a, v(u(l2))+16)) = q
	*I(p.Add(a, u(l2))) = an + q>>31&q
	a4 = Fn66136(m, x, D, l2, t)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *I(p.Add(a, v(u(l2))+68))
	*I(p.Add(a, v(u(l2))+68)) = a6 + 1
	a7 = *I(p.Add(a, v(u(l2))+16))
	E = a7 + (a3 - q)
	*I(p.Add(a, v(u(l2))+16)) = E
	a8 = *I(p.Add(a, v(u(l2))+60))
	if a8 != 0 {
		b = l
		goto b
	}
	a9 = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, u(l2))) = a9 + E>>31&E
	b = a4
	goto b
s:
	Y = aW
	goto t
B:
	ab = d + 8
	ac = aa
	n = l1 + 2
	y = 7
D:
	ad = -1
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(n+ad)), 0, 1))))
	z = i(j((ae&255+ad)<<(uint(y)%32)) + j(ac))
	if 0 <= ae {
		A = z
		C = n
		goto f
	}
	af = y + 7
	if af != 28 {
		ac = z
		n = n + 1
		y = af
		goto D
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if u(ag) <= 7 {
		goto E
	}
	ah = 0
	A = ah
	C = ah
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = A
	*I(p.Add(a, u(ab))) = C
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if ak == 0 {
		b = l
		goto b
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	al = a2
	D = ak
	goto C
E:
	o = z + ag<<28 + -268435456
	a1 = base.B2i32(2147483631 < u(o))
	if 2147483631 < u(o) {
		goto F
	}
	ai = o
G:
	if 2147483631 < u(o) {
		goto H
	}
	aj = l1 + 5
I:
	A = ai
	C = aj
	goto f
F:
	ai = 0
	goto G
H:
	aj = 0
	goto I
y:
	bp = Fn66296(m, l2, r, l1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	b = bp
	goto b
z:
	aw = bk
	goto A
}
