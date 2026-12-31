package p172

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p171"
	"sync/atomic"
	p "unsafe"
)

func Fn185(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, O, l, f, P, Q, R, S, T, n, V, W, o, e, g, X i
	var Y, d, Z, c, q, aa, ab, r, s, ac, ad, t, w, ae, af, ag i
	var x, ah, y, z, ai, A, aj, ak, al, am, h, an, B, C, ao, ap i
	var aq, k, ar, D, E, as, F, at, G, au, av, aw, H, ax, ay, K i
	var az, aA, aB, L, aC, aD, N, aE i
	var aF, aG, aH j
	b = Fn3731(m, 92, 522226, 97)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if b == 0 {
		N = 0
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l
	f = Fn3731(m, l*20, 522226, 107)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+20)) = f
	if f != 0 {
		goto e
	}
	Fn3734(m, b, 522226, 109)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return 0
b:
	Fn186(m, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	return 0
c:
	return N
a:
	return 0
e:
	R = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, u(b))) = f + (R - S)
	T = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(88), 4))), u(T))
	n = *I(p.Add(a, v(u(l0))+4))
	if n == 0 {
		goto f
	}
	V = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, n, i(28), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < V) == 0 {
		goto b
	}
	W = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(b))+4)) = W
f:
	aF = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(b))+8)) = aF
	o = 0
	e = o
	g = o
g:
	X = *I(p.Add(a, v(u(b))+24))
	if u(X) <= u(g) {
		goto h
	}
	Y = *I(p.Add(a, v(u(b))+20))
	d = Y + e
	Z = *I(p.Add(a, v(u(l0))+20))
	c = Z + e
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if q == 0 {
		goto i
	}
	aa = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, q, i(112), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < aa) == 0 {
		goto b
	}
	ab = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ab
i:
	r = c + 4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		goto j
	}
	ac = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, s, i(28), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < ac) == 0 {
		goto b
	}
	ad = *I(p.Add(a, u(r)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4))) = ad
j:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	if t == 0 {
		goto d
	}
	w = Fn5355(m, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4))) = w
	if w != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn2573(m, 522226, 148, 240953)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 20, 524299, x, x)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
h:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if al == 0 {
		goto k
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	h = Fn3730(m, am<<1, 522226, 173)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = h
	if h == 0 {
		goto b
	}
	B = *I(p.Add(a, v(u(l0))+40))
	C = B << 1
	if C == 0 {
		goto l
	}
	ao = *I(p.Add(a, v(u(l0))+36))
	base.MemoryCopy(m, h, ao, C)
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = B
m:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if ap == 0 {
		goto n
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	k = Fn3730(m, aq<<1, 522226, 184)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = k
	if k == 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(l0))+48))
	E = D << 1
	if E == 0 {
		goto o
	}
	as = *I(p.Add(a, v(u(l0))+44))
	base.MemoryCopy(m, k, as, E)
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = D
p:
	F = *I(p.Add(a, v(u(l0))+28))
	if F == 0 {
		goto q
	}
	at = *I(p.Add(a, v(u(l0))+32))
	G = Fn3750(m, F, at, 522226, 194)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = G
	if G == 0 {
		goto b
	}
	av = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, v(u(b))+32)) = av
q:
	aw = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(b))+16)) = aw
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = aG
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if H == 0 {
		goto r
	}
	ax = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, H, i(72), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < ax) == 0 {
		goto b
	}
	ay = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = ay
r:
	K = *I(p.Add(a, v(u(l0))+60))
	if K == 0 {
		goto s
	}
	az = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, K, i(72), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < az) == 0 {
		goto b
	}
	aA = *I(p.Add(a, v(u(l0))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = aA
s:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = aB
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = aH
	L = 68
	aC = Fn798(m, b+L, l0+L)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	N = b
	goto c
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	if y == 0 {
		goto t
	}
	z = c + 16
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = Fn3750(m, y, ai, 522226, 154)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = A
	if A == 0 {
		goto b
	}
	ak = *I(p.Add(a, u(z)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = ak
t:
	e = e + 20
	g = g + 1
	goto g
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 0
	goto m
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 0
	goto p
}
func Fn2088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var av, aw, T, ax, o, ay, az, U, aA, g, q, V, aB, aC, W, aD i
	var aE, aF, X, aG, aH, aI, w, aJ, k, x, Y, aK, aL, Z, aM, f i
	var y, aN, aa, b, aO, d, aP, e, aQ, r, aR, ab, aS, aT, z, l i
	var aU, ac, ad, ae, s, h, A, C, af, aV, D, aW, aX, aY, ag, ah i
	var aZ, a0, a1, E, a2, a3, F, a4, a5, a6, a7, a8, G, n, a9, ai i
	var aj, ak, t, j, H, J, al, ba, K, bb, bc, bd, am, an, be, bf i
	var bg, L, bh, bi, N, bj, bk, bl, bm, O, bn, bo, bp, bq, br, bs i
	var bt, bu, ao, bv, bw, P, bx, by, bz, c, ap, bA, aq, bB, Q, ar i
	var as, at, R, S, bC, bD, au, bE i
	_, _ = aV, ba
	if l3 != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn2573(m, 523109, 268, 76533)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	T = 0
	Fn2574(m, 16, 100, T, T)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	return 0
l:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if u(o) < 4 {
		goto f
	}
	if o&252 == 4 {
		goto f
	}
	Fn2571(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn2573(m, 523109, 289, 76533)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	U = 0
	Fn2574(m, 16, 102, U, U)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		return 0
	}
a:
	return 0
f:
	g = o & 254
	q = o & 1
	if q == 0 {
		goto g
	}
	V = 0
	if base.B2i32(g == V)|base.B2i32(g == 4) == V {
		goto g
	}
	Fn2571(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn2573(m, 523109, 293, 76533)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	W = 0
	Fn2574(m, 16, 102, W, W)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	return 0
g:
	if g != 0 {
		goto m
	}
	if l3 == 1 {
		goto n
	}
	Fn2571(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn2573(m, 523109, 300, 76533)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	X = 0
	Fn2574(m, 16, 102, X, X)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	return 0
m:
	w = Fn2058(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	k = base.I32_div_s(w+7, i(8))
	x = 1
	if g == 2 {
		goto o
	}
	Y = k<<(uint(x)%32) | x
p:
	if l3 == Y {
		goto q
	}
	Fn2571(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn2573(m, 523109, 312, 76533)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Z = 0
	Fn2574(m, 16, 102, Z, Z)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	return 0
n:
	aH = Fn2064(m, l0, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	return aH
q:
	f = 0
	if l4 != 0 {
		aa = f
		b = l4
		goto h
	}
	y = Fn1417(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if y != 0 {
		aa = y
		b = y
		goto h
	}
	return 0
o:
	Y = k + x
	goto p
h:
	Fn1421(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	d = Fn1423(m, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	e = Fn1423(m, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	r = Fn1423(m, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if r == 0 {
		c = f
		goto b
	}
	ab = l2 + 1
	aS = Fn1374(m, ab, k, d)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		c = f
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	l = z + -1
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if aU&4 == 0 {
		goto r
	}
	ac = *I(p.Add(a, v(u(d))+8))
	ad = 0
	if ad < ac {
		goto s
	}
	ae = ad
t:
	s = 0
	h = s
	A = s
	C = s
	af = s
u:
	if ae == h {
		goto v
	}
	aV = base.B2i32(l == h)
	if l == h {
		goto w
	}
	D = af
x:
	aW = *I(p.Add(a, u(d)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW+A)), 0, 4)))
	aY = Fn1357(m, aX)
	a = m.M
	if l == h {
		goto y
	}
	ag = 0
z:
	h = h + 1
	A = A + 4
	C = (D^-1)&32 + C + ag
	af = D
	goto u
b:
	if b == 0 {
		goto i
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if ap == 0 {
		goto A
	}
	*I(p.Add(a, v(u(b))+36)) = ap + -1
B:
	Fn1420(m, aa)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	return c
C:
	if g != 2 {
		goto D
	}
	a5 = Fn2089(m, l0, l1, d, q, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto j
	}
	c = f
	goto b
c:
	if E <= w {
		goto C
	}
	Fn2571(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn2573(m, 523109, 334, 76533)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	F = 0
	Fn2574(m, 16, 102, F, F)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	c = F
	goto b
r:
	if z != 0 {
		goto E
	}
	E = 0
	goto c
s:
	ae = ac
	goto t
v:
	if z != 0 {
		goto F
	}
	ah = 0
G:
	E = ah
	goto c
w:
	D = -1
	goto x
y:
	ag = aY
	goto z
F:
	ah = C
	goto G
E:
	aZ = *I(p.Add(a, u(d)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+l<<2)), 0, 4)))
	a1 = Fn1357(m, a0)
	a = m.M
	E = a1 + l<<5
	goto c
j:
	c = 1
	goto b
D:
	a7 = Fn1374(m, ab+k, k, e)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		c = f
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	n = G + -1
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if a9&4 == 0 {
		goto H
	}
	ai = *I(p.Add(a, v(u(e))+8))
	aj = 0
	if aj < ai {
		goto I
	}
	ak = aj
J:
	t = 0
	j = t
	H = t
	J = t
	al = t
K:
	if ak == j {
		goto L
	}
	ba = base.B2i32(n == j)
	if n == j {
		goto M
	}
	K = al
N:
	bb = *I(p.Add(a, u(e)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb+H)), 0, 4)))
	bd = Fn1357(m, bc)
	a = m.M
	if n == j {
		goto O
	}
	am = 0
P:
	j = j + 1
	H = H + 4
	J = (K^-1)&32 + J + am
	al = K
	goto K
Q:
	if g != 6 {
		goto d
	}
	bk = *I(p.Add(a, v(u(d))+4))
	if base.B2i32(bk == 0) == 0 {
		goto R
	}
	if q == 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn2573(m, 523109, 356, 76533)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	O = 0
	Fn2574(m, 16, 102, O, O)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	c = O
	goto b
e:
	if L <= w {
		goto Q
	}
	Fn2571(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn2573(m, 523109, 345, 76533)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	N = 0
	Fn2574(m, 16, 102, N, N)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c = N
	goto b
H:
	if G != 0 {
		goto S
	}
	L = 0
	goto e
I:
	ak = ai
	goto J
L:
	if G != 0 {
		goto T
	}
	an = 0
U:
	L = an
	goto e
M:
	K = -1
	goto N
O:
	am = bd
	goto P
T:
	an = J
	goto U
S:
	be = *I(p.Add(a, u(e)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be+n<<2)), 0, 4)))
	bg = Fn1357(m, bf)
	a = m.M
	L = bg + n<<5
	goto e
d:
	by = Fn2066(m, l0, l1, d, e, b)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		c = f
		goto b
	}
	goto j
R:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 136, 4)))
	bq = m.T0[bp].(func(*base.Module, i, i, i, i, i) i)(m, l0, r, e, d, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		c = f
		goto b
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if 1 <= bs {
		goto V
	}
	ao = 0
W:
	if q == ao {
		goto d
	}
	Fn2571(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn2573(m, 523109, 363, 76533)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	P = 0
	Fn2574(m, 16, 102, P, P)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	c = P
	goto b
V:
	bt = *I(p.Add(a, u(r)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	ao = bu & 1
	goto W
i:
	goto B
A:
	bA = *I(p.Add(a, v(u(b))+24))
	aq = bA + -1
	*I(p.Add(a, v(u(b))+24)) = aq
	bB = *I(p.Add(a, v(u(b))+20))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(bB+aq<<2)), 0, 4)))
	ar = *I(p.Add(a, v(u(b))+32))
	if u(ar) <= u(Q) {
		goto k
	}
	as = *I(p.Add(a, v(u(b))+12))
	at = Q - ar
	*I(p.Add(a, v(u(b))+12)) = as + at
	R = at
	S = (as + -1) & 15
X:
	if R == 0 {
		goto k
	}
	if S != 0 {
		goto Y
	}
	bC = *I(p.Add(a, v(u(b))+4))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = bD
	au = 15
Z:
	R = R + 1
	S = au
	goto X
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = Q
	goto i
Y:
	au = S + -1
	goto Z
}
func Fn2095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, c, al, am, b, an, ao, ap, w, aq, x, ar, as, y, at, k i
	var au, P, av, aw, ax, ay, Q, az, aA, aB, aC, aD, z, aE, R, d i
	var aF, aG, aH, A, aI, S, aJ, aK, aL, aM, T, aN, aO, aP, aQ, aR i
	var C, aS, aT, aU, l, D, n, aV, U, V, W, s, j, E, F, X i
	var aW, G, aX, aY, aZ, Y, Z, a0, a1, a2, H, t, a3, a4, J, a5 i
	var o, a6, aa, ab, a7, a8, a9, K, ba, ac, q, r, ad, e, f, g i
	var h, bb, bc, ae, bd, af, be, L, ag, ah, ai, N, O, bf, bg, aj i
	var bh, bi i
	_ = aW
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 48, 4)))
	c = Fn1416(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
	ac = 0
i:
	q = ac
	r = 0
c:
	ad = 0
	e = ad
	f = ad
	g = q
	h = r
b:
	Fn1371(m, h)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn2034(m, f)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if ae == 0 {
		goto j
	}
	*I(p.Add(a, v(u(c))+36)) = ae + -1
k:
	Fn1420(m, c)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn3734(m, e, 526073, 145)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	return g
h:
	Fn1421(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	b = Fn1423(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if b != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn2573(m, 526073, 66, 27590)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 16, 524291, w, w)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		ac = w
		goto i
	}
a:
	return 0
l:
	x = *I(p.Add(a, v(u(l3))+20))
	if x != 0 {
		goto m
	}
	Fn2571(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn2573(m, 526073, 72, 27590)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 16, 125, y, y)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	q = y
	r = b
	goto c
m:
	k = *I(p.Add(a, v(u(l3))+12))
	au = *I(p.Add(a, v(u(l3))+36))
	if au&4096 == 0 {
		R = x
		goto f
	}
	P = 0
	av = Fn2044(m, k, b, P)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto n
	}
	Fn2571(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn2573(m, 526073, 84, 27590)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Q = 0
	Fn2574(m, 16, 524304, Q, Q)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	q = P
	r = b
	goto c
f:
	d = Fn2036(m, k)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if d != 0 {
		goto o
	}
	Fn2571(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn2573(m, 526073, 95, 27590)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	A = 0
	Fn2574(m, 16, 524304, A, A)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	q = A
	r = b
	goto c
n:
	aA = Fn1471(m, b, b, x, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		R = b
		goto f
	}
	Fn2571(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn2573(m, 526073, 88, 27590)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 16, 524291, z, z)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	q = z
	r = b
	goto c
o:
	S = 0
	aJ = Fn2073(m, k, d, S, l2, R, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto p
	}
	Fn2571(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn2573(m, 526073, 100, 27590)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	T = 0
	Fn2574(m, 16, 155, T, T)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	e = 0
	f = d
	g = S
	h = b
	goto b
p:
	aO = Fn2068(m, k, d, b, 0, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto q
	}
	Fn2571(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn2573(m, 526073, 110, 27590)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	C = 0
	Fn2574(m, 16, 155, C, C)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	e = 0
	f = d
	g = C
	h = b
	goto b
q:
	aT = Fn2058(m, k)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	l = base.I32_div_s(aT+7, i(8))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	n = D + -1
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 1))))
	if aV&4 == 0 {
		goto r
	}
	U = *I(p.Add(a, v(u(b))+8))
	V = 0
	if V < U {
		goto s
	}
	W = V
t:
	s = 0
	j = s
	E = s
	F = s
	X = s
u:
	if W == j {
		goto v
	}
	aW = base.B2i32(n == j)
	if n == j {
		goto w
	}
	G = X
x:
	aX = *I(p.Add(a, u(b)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX+E)), 0, 4)))
	aZ = Fn1357(m, aY)
	a = m.M
	if n == j {
		goto y
	}
	Y = 0
z:
	j = j + 1
	E = E + 4
	F = (G^-1)&32 + F + Y
	X = G
	goto u
A:
	o = Fn3730(m, l, 526073, 124)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if o != 0 {
		goto B
	}
	aa = 0
	e = aa
	f = d
	g = aa
	h = b
	goto b
d:
	t = base.I32_div_s(H+7, i(8))
	if u(t) <= u(l) {
		goto A
	}
	Fn2571(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn2573(m, 526073, 121, 27590)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	J = 0
	Fn2574(m, 16, 786691, J, J)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	e = 0
	f = d
	g = J
	h = b
	goto b
r:
	if D != 0 {
		goto C
	}
	H = 0
	goto d
s:
	W = U
	goto t
v:
	if D != 0 {
		goto D
	}
	Z = 0
E:
	H = Z
	goto d
w:
	G = -1
	goto x
y:
	Y = aZ
	goto z
D:
	Z = F
	goto E
C:
	a0 = *I(p.Add(a, u(b)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0+n<<2)), 0, 4)))
	a2 = Fn1357(m, a1)
	a = m.M
	H = a2 + n<<5
	goto d
B:
	ab = l - t
	if ab == 0 {
		goto F
	}
	base.MemoryFill(m, o, i(0), ab)
F:
	a7 = Fn1378(m, b, o+l-t, -1, 0, 1)
	a = m.M
	if t == a7 {
		goto G
	}
	Fn2571(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn2573(m, 526073, 129, 27590)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	K = 0
	Fn2574(m, 16, 524291, K, K)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	e = o
	f = d
	g = K
	h = b
	goto b
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = o
	e = 0
	f = d
	g = 1
	h = b
	goto b
e:
	goto k
j:
	bd = *I(p.Add(a, v(u(c))+24))
	af = bd + -1
	*I(p.Add(a, v(u(c))+24)) = af
	be = *I(p.Add(a, v(u(c))+20))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(be+af<<2)), 0, 4)))
	ag = *I(p.Add(a, v(u(c))+32))
	if u(ag) <= u(L) {
		goto g
	}
	ah = *I(p.Add(a, v(u(c))+12))
	ai = L - ag
	*I(p.Add(a, v(u(c))+12)) = ah + ai
	N = ai
	O = (ah + -1) & 15
H:
	if N == 0 {
		goto g
	}
	if O != 0 {
		goto I
	}
	bf = *I(p.Add(a, v(u(c))+4))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 320, 4)))
	*I(p.Add(a, v(u(c))+4)) = bg
	aj = 15
J:
	N = N + 1
	O = aj
	goto H
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 0
	*I(p.Add(a, v(u(c))+32)) = L
	goto e
I:
	aj = O + -1
	goto J
}
func Fn4113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var T, c, t, U, V, W, w, k, h, d, e, l, x, n, X, Y i
	var Z, y, f, aa, z, ab, ac, ad, ae, A, o, C, af, ag, ah, ai i
	var g, D, aj, E, ak, al, am, an, q, F, G i
	var ao, ap, aq, ar, as, at, au, r, H, av, s, K, L, N, aw, ax j
	var ay, az, aA, aB, aC, aD, aE, aF, O, P, Q, aG, R, S, aH, aI j
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS j
	T = m.G0
	c = T - 32
	m.G0 = c
	if 16 <= u(l4) {
		goto d
	}
	G = -1
e:
	m.G0 = c + 32
	return G
d:
	t = c + 16
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = ap
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	m.T0[V].(func(*base.Module, i, i, i))(m, t, t, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if l4&15 != 0 {
		goto f
	}
	w = l4
g:
	if l5 != 0 {
		goto h
	}
	k = w
i:
	h = k
	d = 0
j:
	e = l2 + d
	l = l3 + d
	if u(h) < 16 {
		goto k
	}
	x = 8
	n = c + x
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(e+x)), 0, 8)))
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = aq ^ ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	at = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(c))) = as ^ at
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, v(u(l0))+8))
	m.T0[Y].(func(*base.Module, i, i, i))(m, c, c, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	au = *J(p.Add(a, u(n)))
	r = *J(p.Add(a, v(u(c))+24))
	H = au ^ r
	*J(p.Add(a, u(n))) = H
	av = *J(p.Add(a, u(c)))
	s = *J(p.Add(a, v(u(c))+16))
	K = av ^ s
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 8))) = H
	*J(p.Add(a, u(c))) = K
	if k+-16 == d {
		goto b
	}
	L = 1
	N = 63
	*J(p.Add(a, v(u(c))+24)) = r<<(uint(L)%64) | j(v(s)>>(uint(N)%64))
	*J(p.Add(a, v(u(c))+16)) = r>>(uint(N)%64)&135 ^ s<<(uint(L)%64)
	h = h + -16
	d = d + 16
	goto j
a:
	return 0
f:
	w = l4 + -16
	goto g
h:
	k = l4
	goto i
b:
	G = 0
	goto e
k:
	if l5 == 0 {
		goto l
	}
	y = l3 + d
	f = 0
m:
	if h == f {
		goto n
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+f)), 0, 1))))
	z = c + f
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y+f)), 0, 1))) = b(ab)
	*B(p.Add(a, u(z))) = b(aa)
	f = f + 1
	goto m
c:
	aR = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = aR
	F = 8
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(c+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+F)), 0, 8))) = aS
	goto b
l:
	A = 8
	o = c + A
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(e+A)), 0, 8)))
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	O = 1
	P = *J(p.Add(a, v(u(c))+16))
	Q = aF<<(uint(O)%64) | j(v(P)>>63)
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = aE ^ Q
	C = 0
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	af = *I(p.Add(a, v(u(c))+28))
	if af < C {
		goto o
	}
	R = 0
p:
	S = P<<(uint(O)%64) ^ R
	*J(p.Add(a, u(c))) = aG ^ S
	ag = *I(p.Add(a, u(l0)))
	ah = *I(p.Add(a, v(u(l0))+8))
	m.T0[ah].(func(*base.Module, i, i, i))(m, c, c, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aH = *J(p.Add(a, u(o)))
	*J(p.Add(a, u(o))) = aH ^ Q
	aI = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(c))) = aI ^ S
	g = C
q:
	if h == g {
		goto r
	}
	D = 16
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+g+D)), 0, 1))))
	E = c + g
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l3+d+g+D)), 0, 1))) = b(ak)
	*B(p.Add(a, u(E))) = b(aj)
	g = g + 1
	goto q
n:
	aw = *J(p.Add(a, u(c)))
	ax = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(c))) = aw ^ ax
	ay = *J(p.Add(a, v(u(c))+8))
	az = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	*J(p.Add(a, v(u(c))+8)) = ay ^ az
	ac = *I(p.Add(a, u(l0)))
	ad = *I(p.Add(a, v(u(l0))+8))
	m.T0[ad].(func(*base.Module, i, i, i))(m, c, c, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	aA = *J(p.Add(a, u(c)))
	aB = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(c))) = aA ^ aB
	aC = *J(p.Add(a, v(u(c))+8))
	aD = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = aC ^ aD
	q = y + -16
	goto c
o:
	R = 135
	goto p
r:
	aJ = *J(p.Add(a, u(c)))
	aK = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(c))) = aJ ^ aK
	aL = *J(p.Add(a, v(u(c))+8))
	aM = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = aL ^ aM
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, v(u(l0))+8))
	m.T0[am].(func(*base.Module, i, i, i))(m, c, c, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	aN = *J(p.Add(a, u(c)))
	aO = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(c))) = aN ^ aO
	aP = *J(p.Add(a, v(u(c))+8))
	aQ = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = aP ^ aQ
	q = l
	goto c
}
func Fn4526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, ad, c, d, f, q, k, ae, F, G, H, l, g, r, s, J i
	var af, t, ag, ah, ai, K, L, aj, ak, al, w, x, N, am, y, an i
	var ao, ap, aq, O, ar, as, at, z, P, au, av, aw, ax, Q, R, S i
	var ay, az, aA, T, aB, aC, aD, U, aE, aF, aG, V, aH, aI, aJ, W i
	var aK, aL, aM, X, aN, aO, aP, Y, aQ, aR, aS, Z, aT, aU, aV, e i
	var aa, aW, ab, A, C, D, aX, aY, aZ, h, n, o, a0, a1, a2, a3 i
	var a4, a5, a6, a7, E, ac, a8, a9, ba, bb, bc, bd, be, bf, b i
	_ = af
	j = 0
	ad = m.G0
	c = ad - 96
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if f == j {
		x = j
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	k = q + -1
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if ae&4 == 0 {
		goto i
	}
	F = *I(p.Add(a, v(u(f))+8))
	G = 0
	if G < F {
		goto j
	}
	H = G
k:
	l = 0
	g = l
	r = l
	s = l
	J = l
l:
	if H == g {
		goto m
	}
	af = base.B2i32(k == g)
	if k == g {
		goto n
	}
	t = J
o:
	ag = *I(p.Add(a, u(f)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+r)), 0, 4)))
	ai = Fn1357(m, ah)
	a = m.M
	if k == g {
		goto p
	}
	K = 0
q:
	g = g + 1
	r = r + 4
	s = (t^-1)&32 + s + K
	J = t
	goto l
f:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	if N != 0 {
		goto r
	}
	y = -1
s:
	an = Fn1280(m, l0, l2, 128)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		b = j
		goto b
	}
	ap = *I(p.Add(a, v(u(l1))+8))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	if aq == 912 {
		goto t
	}
	O = 1010958
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = O
	ar = Fn1302(m, l0, 1514087, c+80)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar < 1 {
		b = j
		goto b
	}
	if l3 == 0 {
		goto g
	}
	at = *I(p.Add(a, v(u(d))+28))
	if at == 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+64)) = x
	z = 0
	if z < y {
		goto v
	}
	P = z
w:
	*I(p.Add(a, v(u(c))+68)) = P + 2
	au = Fn1302(m, l0, 9330901, c+64)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au < 1 {
		b = z
		goto b
	}
	Q = 1027052
	R = 1026961
x:
	S = 0
	ay = *I(p.Add(a, v(u(d))+20))
	az = Fn1601(m, l0, Q, ay, S, l2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		b = S
		goto b
	}
	T = 0
	aB = *I(p.Add(a, v(u(d))+24))
	aC = Fn1601(m, l0, R, aB, T, l2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		b = T
		goto b
	}
	if l3 == 0 {
		goto h
	}
	U = 0
	aE = *I(p.Add(a, v(u(d))+28))
	aF = Fn1601(m, l0, 1026944, aE, U, l2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		b = U
		goto b
	}
	V = 0
	aH = *I(p.Add(a, v(u(d))+32))
	aI = Fn1601(m, l0, 1028578, aH, V, l2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		b = V
		goto b
	}
	W = 0
	aK = *I(p.Add(a, v(u(d))+36))
	aL = Fn1601(m, l0, 1028559, aK, W, l2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		b = W
		goto b
	}
	X = 0
	aN = *I(p.Add(a, v(u(d))+40))
	aO = Fn1601(m, l0, 1028567, aN, X, l2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		b = X
		goto b
	}
	Y = 0
	aQ = *I(p.Add(a, v(u(d))+44))
	aR = Fn1601(m, l0, 1028548, aQ, Y, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		b = Y
		goto b
	}
	Z = 0
	aT = *I(p.Add(a, v(u(d))+48))
	aU = Fn1601(m, l0, 1026977, aT, Z, l2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		b = Z
		goto b
	}
	e = 0
y:
	aa = *I(p.Add(a, v(u(d))+76))
	if aa != 0 {
		goto z
	}
	ab = -1
A:
	if ab <= e {
		goto h
	}
	A = e + 3
	C = *I(p.Add(a, v(u(d))+76))
	D = 0
	if C == D {
		h = D
		goto c
	}
	if e < 0 {
		h = D
		goto c
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if aX <= e {
		h = 0
		goto c
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY+e<<2)), 0, 4)))
	h = aZ
c:
	n = 0
B:
	if n == 3 {
		goto C
	}
	o = 0
	a0 = Fn1280(m, l0, l2, 128)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		b = o
		goto b
	}
	switch n {
	default:
	case 1:
		goto D
	case 2:
		goto E
	}
	*I(p.Add(a, u(c))) = A
	a2 = Fn1302(m, l0, 1028241, c)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if 1 <= a2 {
		E = h
		goto d
	}
	b = o
b:
	m.G0 = c + 96
	return b
e:
	x = w
	goto f
i:
	if q != 0 {
		goto F
	}
	w = 0
	goto e
j:
	H = F
	goto k
m:
	if q != 0 {
		goto G
	}
	L = 0
H:
	w = L
	goto e
n:
	t = -1
	goto o
p:
	K = ai
	goto q
G:
	L = s
	goto H
F:
	aj = *I(p.Add(a, u(f)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj+k<<2)), 0, 4)))
	al = Fn1357(m, ak)
	a = m.M
	w = al + k<<5
	goto e
r:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	y = am
	goto s
a:
	return 0
t:
	O = 794504
	goto u
g:
	*I(p.Add(a, v(u(c))+48)) = x
	aw = Fn1302(m, l0, 9330814, c+48)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw < 1 {
		b = j
		goto b
	}
	Q = 1027061
	R = 1026967
	goto x
v:
	P = y
	goto w
h:
	bb = *I(p.Add(a, v(u(l1))+8))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	if bc != 912 {
		goto I
	}
	bd = *I(p.Add(a, v(u(d))+72))
	be = Fn4534(m, l0, 1, bd, l2)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		b = 0
		goto b
	}
I:
	b = 1
	goto b
z:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ab = aW
	goto A
C:
	e = e + 1
	goto y
d:
	ac = 0
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	a9 = Fn1601(m, l0, 9359917, a8, ac, l2)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		n = n + 1
		goto B
	}
	b = ac
	goto b
E:
	*I(p.Add(a, v(u(c))+32)) = A
	a6 = Fn1302(m, l0, 1028226, c+32)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 < 1 {
		b = o
		goto b
	}
	E = h + 8
	goto d
D:
	*I(p.Add(a, v(u(c))+16)) = A
	a4 = Fn1302(m, l0, 1028214, c+16)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if 1 <= a4 {
		E = h + 4
		goto d
	}
	b = o
	goto b
}
func Fn6082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, f, z, A, C, o, c, q, D, X, Y, E, F, G, Z, aa i
	var ab, r, ac, ad, ae, af, K, ag, L, ah, s, N, ai, t, O, P i
	var aj, l, ak, Q, k, R, al, w, am, S, T, an, ao, ap, aq, x i
	var ar, n, U, as, at, au, av, V, aw, d, e, ax, ay, y, az, g i
	var aA, aB j
	W = m.G0
	f = W - 16
	m.G0 = f
	z = 1
	if l1 == 0 {
		g = z
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if A == 0 {
		g = z
		goto d
	}
	C = l0 + 181
	o = l0 + 53
	c = l1
	q = A
g:
	if q != 0 {
		goto h
	}
	g = 1
d:
	m.G0 = f + 16
	return g
a:
	Fn2571(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	Fn2573(m, 525803, e, 132457)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	y = 0
	Fn2574(m, 57, d, y, y)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	g = y
	goto d
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = 0
	d = 108
	e = 317
	goto a
h:
	D = Fn6078(m, q)
	a = m.M
	switch D + -37 {
	case 0:
		goto j
	case 1, 3, 4:
		goto b
	case 2:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	default:
	}
	if D != 53 {
		goto b
	}
	aa = Fn3847(m, c, f+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	if aa != 0 {
		goto n
	}
	d = 103
	e = 295
	goto a
e:
	goto i
b:
	V = c + 20
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	c = V
	q = aw
	goto g
m:
	n = 0
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	if U == n {
		g = n
		goto d
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	if as != 5 {
		g = n
		goto d
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	au = Fn6086(m, l0, U, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	if au == 0 {
		g = n
		goto d
	}
	goto b
l:
	l = 103
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	if ak == 5 {
		goto o
	}
	d = l
	e = 325
	goto a
k:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	if ae == 5 {
		goto p
	}
	d = 103
	e = 312
	goto a
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = C
	X = Fn3858(m, c, f+8, 16, f+12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	if X == 0 {
		d = 103
		e = 283
		goto a
	}
	E = 110
	F = 287
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if G == 0 {
		d = E
		e = F
		goto a
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))))
	if Z&1 != 0 {
		d = E
		e = F
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = G
	goto b
c:
	return 0
n:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if !(4294967168 <= u(r+-129)) {
		d = 109
		e = 299
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if ac == r {
		goto b
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if ad == 0 {
		goto q
	}
	*I(p.Add(a, v(u(l0))+48)) = 3
q:
	*I(p.Add(a, v(u(l0))+8)) = r
	goto b
p:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	if af != 13 {
		goto e
	}
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(K+5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+186)), 0, 8))) = aA
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = aB
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 13
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 1))))
	L = 8
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 193, 1))))
	s = ag<<(uint(L)%32) | ah
	if u(s) < u(L) {
		goto e
	}
	N = s + -8
	ai = i(*B(p.Add(a, v(u(l0))+52)))
	if ai&1 != 0 {
		t = N
		goto r
	}
	if u(N) < 16 {
		goto e
	}
	t = s + -24
r:
	O = 16
	*I(p.Add(a, v(u(l0))+16)) = O
	P = 8
	aj = t<<(uint(P)%32) | i(u(t&65280)>>(uint(P)%32))
	*H(p.Add(a, v(u(l0))+192)) = h(aj)
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = O
	goto b
o:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	if k != -1 {
		goto s
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if R == 0 {
		goto t
	}
	base.MemoryCopy(m, o, Q, R)
t:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))))
	x = al & -25
f:
	*I(p.Add(a, v(u(l0))+48)) = 1
	ar = x | 16
	*B(p.Add(a, v(u(l0))+52)) = b(ar)
	goto b
s:
	w = 329
	if u(k) < 4 {
		d = l
		e = w
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	S = am - k
	if u(S) < 8 {
		d = l
		e = w
		goto a
	}
	if k == 0 {
		goto u
	}
	base.MemoryCopy(m, o, Q, k)
u:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))))
	if T&1 == 0 {
		x = T
		goto f
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	ao = Fn4483(m, an, o+k, S, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	if ao < 1 {
		d = l
		e = w
		goto a
	}
	aq = i(*B(p.Add(a, v(u(l0))+52)))
	x = aq | 8
	goto f
}
func Fn6932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, d, X, Y, Z, aa, ab, q, ac, ad, ae, af, r, ag, E, ah i
	var F, ai, aj, ak, G, h, al, am, an, s, ao, H, t, ap, aq, w i
	var ar, k, as, K, at, au, c, av, L, n, l, g, N, O, P, aw i
	var ax, ay, az, aA, aB, aC, aD, f, Q, R, aE, aF, aG, aH, aI, aJ i
	var o, x, y, aK, aL, aM, S, T, z, A, aN, aO, e i
	var C, U, V, D j
	W = m.G0
	d = W - 80
	m.G0 = d
	X = Fn6933(m, l0, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		e = 0
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if Z != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn2573(m, 532211, 238, 368905)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 57, 130, q, q)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = q
b:
	m.G0 = d + 80
	return e
a:
	return 0
h:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if ad != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn2573(m, 532211, 243, 368905)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 57, 131, r, r)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = r
	goto b
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	C = *J(p.Add(a, v(u(l0))+24))
	F = *I(p.Add(a, v(u(l0))+16))
	ai = *I(p.Add(a, v(u(l0))+12))
	aj = *I(p.Add(a, v(u(l0))+8))
	ak = *I(p.Add(a, v(u(l0))+4))
	G = 0
	h = Fn2821(m, E)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if h < 1 {
		e = G
		goto b
	}
	if l2 != -1 {
		goto d
	}
	if h != 1 {
		goto d
	}
	Fn2571(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn2573(m, 532211, 398, 368909)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 57, 105, s, s)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = s
	goto b
d:
	if ah == 0 {
		goto e
	}
	H = 112
	if u(H) <= u(l2<<3) {
		goto j
	}
	t = 171
f:
	Fn2571(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn2573(m, 532211, 412, 368909)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 57, t, w, w)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = w
	goto b
e:
	k = Fn3447(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if k == 0 {
		e = G
		goto b
	}
	K = 0
	at = Fn3440(m, k, ak, aj, E, K)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		T = K
		goto k
	}
	c = Fn3447(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if c != 0 {
		goto l
	}
	T = 0
k:
	z = T
	A = 0
g:
	Fn3448(m, A)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn3448(m, k)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	e = z
	goto b
j:
	if F < 16 {
		t = H
		goto f
	}
	if 999 < v(C) {
		goto e
	}
	t = 123
	goto f
l:
	U = 1
	if v(U) < v(C) {
		goto m
	}
	V = U
n:
	L = 1
	n = l1
	l = l2
	g = L
o:
	if l == 0 {
		z = L
		A = c
		goto g
	}
	N = 24
	O = 65280
	P = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = g<<(uint(N)%32) | g&O<<(uint(P)%32) | (i(u(g)>>(uint(P)%32))&O | i(u(g)>>(uint(N)%32)))
	aw = Fn3449(m, c, k)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto c
	}
	ay = Fn3444(m, c, ai, F)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto c
	}
	aA = Fn3444(m, c, d+12, 4)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto c
	}
	aC = Fn3445(m, c, d+16, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto c
	}
	if l < h {
		goto p
	}
	f = h
q:
	if f == 0 {
		goto r
	}
	base.MemoryCopy(m, n, d+16, f)
r:
	Q = 0
	if Q < f {
		goto s
	}
	R = Q
t:
	D = 1
u:
	if D == V {
		goto v
	}
	aE = Fn3449(m, c, k)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto c
	}
	aG = Fn3444(m, c, d+16, h)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto c
	}
	aI = Fn3445(m, c, d+16, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto c
	}
	o = n
	x = R
	y = d + 16
w:
	if x == 0 {
		goto x
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	aM = aK ^ aL
	*B(p.Add(a, u(o))) = b(aM)
	S = 1
	o = o + S
	x = x + -1
	y = y + S
	goto w
m:
	V = C
	goto n
y:
	z = 0
	A = c
	goto g
c:
	goto y
p:
	f = l
	goto q
s:
	R = f
	goto t
v:
	n = n + f
	l = l - f
	g = g + 1
	goto o
x:
	D = D + 1
	goto u
}
func Fn6953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, c, K, L, k, N, O, n, P, Q, R, S, T, z, U, o i
	var V, W, q, X, r, Y, Z, s, aa, A, ab, ac, t, ad, C, ae i
	var af, w, ag, ah, D, E, F, d, ai, g, aj, ak, al, am, an, ao i
	var ap, aq, ar, as, at, au, l, h, j, av, aw, ax, ay, az, aA, aB i
	var aC, aD, aE, G, x, y, H, e, aF, aG, f i
	J = m.G0
	c = J - 96
	m.G0 = c
	K = Fn6954(m, l0, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		f = 0
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 0, 4)))
	if k != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 528833, 183, 368705)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 57, 129, n, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = n
c:
	m.G0 = c + 96
	return f
a:
	return 0
f:
	Q = Fn2821(m, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if 0 < Q {
		goto g
	}
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 528833, 188, 368705)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 57, 218, z, z)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	f = 0
	goto c
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if o != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn2573(m, 528833, 192, 368705)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 57, 128, q, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = q
	goto c
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if r != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn2573(m, 528833, 196, 368705)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 57, 135, s, s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = s
	goto c
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if A != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn2573(m, 528833, 200, 368705)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 57, 133, t, t)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = t
	goto c
j:
	C = i(*B(p.Add(a, v(u(l0))+32)))
	if C != 0 {
		goto k
	}
	Fn2571(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn2573(m, 528833, 204, 368705)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 57, 134, w, w)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = w
	goto c
k:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	D = *I(p.Add(a, v(u(l0))+28))
	E = *I(p.Add(a, v(u(l0))+20))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 95, 1))) = b(C)
	F = 0
	*I(p.Add(a, v(u(c))+12)) = F
	d = Fn2607(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if d == 0 {
		f = F
		goto c
	}
	g = 0
	aj = Fn2614(m, d, k, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		e = g
		goto b
	}
	al = Fn2615(m, d, o, E)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		e = g
		goto b
	}
	an = Fn2615(m, d, r, D)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		e = g
		goto b
	}
	ap = Fn2615(m, d, c+95, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		e = g
		goto b
	}
	ar = Fn2615(m, d, A, ah)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		e = g
		goto b
	}
	at = Fn2617(m, d, c+16, c+12)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		e = g
		goto b
	}
	l = *I(p.Add(a, v(u(c))+12))
	if u(l) <= u(l2) {
		goto l
	}
	if l2 == 0 {
		goto d
	}
	base.MemoryCopy(m, l1, c+16, l2)
d:
	e = 1
b:
	Fn2608(m, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn3737(m, c+16, 64)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	f = e
	goto c
l:
	if l == 0 {
		goto m
	}
	base.MemoryCopy(m, l1, c+16, l)
m:
	h = l
e:
	if u(l2) <= u(h) {
		e = 1
		goto b
	}
	j = 0
	av = Fn2614(m, d, k, j)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		e = j
		goto b
	}
	ax = Fn2615(m, d, o, E)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		e = j
		goto b
	}
	az = Fn2615(m, d, r, D)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		e = j
		goto b
	}
	aB = Fn2615(m, d, l1, h)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		e = j
		goto b
	}
	aD = Fn2617(m, d, c+16, c+12)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		e = j
		goto b
	}
	G = l1 + h
	x = *I(p.Add(a, v(u(c))+12))
	y = x + h
	if u(y) <= u(l2) {
		goto n
	}
	H = l2 - h
	if H == 0 {
		goto d
	}
	base.MemoryCopy(m, G, c+16, H)
	goto d
n:
	if x == 0 {
		h = y
		goto e
	}
	base.MemoryCopy(m, G, c+16, x)
	h = y
	goto e
}
func Fn8361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var C, c, D, n, E, F, G, o, H, q, d, J, K, L, N, O i
	var P, Q, r, s, R, T, V, W, X, Y, Z, aa, ab, ac, h, t i
	var k, g, ad, w, l, ae, af, f, ag, ah, ai, aj, ak, al, am, e i
	var an, ao, ap, aq, ar, as, at, au, av, x, aw, y, ax, ay, az, aA i
	var aB, aC, aD, z, A, aE, aF, aG i
	var aH, aI j
	_, _, _, _ = D, ae, au, aC
	C = m.G0
	c = C - 144
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = l1
	*I(p.Add(a, v(u(c))+12)) = 3643
	*I(p.Add(a, v(u(c))+8)) = c + 16
	D = Fn8422(m, c, l4+28)
	a = m.M
	n = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4))) = 17640416
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640416), 4)))))
	if E == -1 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = c + 132
	*I(p.Add(a, v(u(c))+136)) = c + 140
	Fn7918(m, 17640416, c+136, 3642)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
g:
	G = *I(p.Add(a, base.MemoryEA(m, 4, 17640416, 4)))
	o = G + -1
	H = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = *I(p.Add(a, v(u(n))+8))
	if u((H-q)>>2) <= u(o) {
		goto h
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q+o<<2)), 0, 4)))
	if d != 0 {
		goto i
	}
h:
	Fn8163(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aB = *I(p.Add(a, v(u(c))+128))
	aC = Fn8423(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	z = *I(p.Add(a, v(u(c))+8))
	A = 0
	*I(p.Add(a, v(u(c))+8)) = A
	if z == A {
		goto j
	}
	aE = *I(p.Add(a, v(u(c))+12))
	m.T0[aE].(func(*base.Module, i))(m, z)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto k
	}
j:
	m.G0 = c + 144
	return aB
d:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, u(l5))) = aA | 2
	goto b
l:
	if e^base.B2i32(ar == -1) != 0 {
		goto b
	}
	goto d
m:
	aw = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = y
	if x == y {
		goto n
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	m.T0[ax].(func(*base.Module, i))(m, x)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto o
	}
n:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
c:
	return 0
a:
	at = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = Fn8423(m, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto m
i:
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 1))) = b(K)
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	N = Fn8358(m, c+128, l2, l3, c, L, l5, c+140, d, c+8, c+4, c+116)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto p
	}
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(l6)), 11, 1))))
	if -1 < P {
		goto q
	}
	Q = *I(p.Add(a, u(l6)))
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(r)
	*I(p.Add(a, v(u(l6))+4)) = r
r:
	R = i(*B(p.Add(a, v(u(c))+140)))
	if R != 1 {
		goto s
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	W = m.T0[V].(func(*base.Module, i, i) i)(m, d, 45)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn7959(m, l6, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
s:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 28, 4)))
	ab = m.T0[aa].(func(*base.Module, i, i) i)(m, d, 48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(c))+8))
	t = *I(p.Add(a, v(u(c))+4))
	k = t + -1
	if u(k) <= u(h) {
		l = h
		goto f
	}
	g = h
t:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if ad != ab&255 {
		l = g
		goto f
	}
	w = g + 1
	if w != k {
		g = w
		goto t
	}
	l = k
f:
	ae = Fn8362(m, l6, l, t)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
p:
	f = *I(p.Add(a, v(u(c))+128))
	if f == 0 {
		e = 1
		goto e
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if ag != ah {
		e = 0
		goto e
	}
	ai = *I(p.Add(a, u(f)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 36, 4)))
	ak = m.T0[aj].(func(*base.Module, i) i)(m, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == -1 {
		goto u
	}
	am = *I(p.Add(a, v(u(c))+128))
	e = base.B2i32(am == 0)
e:
	if l2 != 0 {
		goto v
	}
	if e != 0 {
		goto d
	}
	goto b
q:
	s = 0
	*B(p.Add(a, v(u(l6))+11)) = b(s)
	*B(p.Add(a, u(l6))) = b(s)
	goto r
u:
	*I(p.Add(a, v(u(c))+128)) = 0
	e = 1
	goto e
v:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if an == ao {
		goto w
	}
	if e == 0 {
		goto d
	}
	goto b
w:
	ap = *I(p.Add(a, u(l2)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 36, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto l
o:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9707(m *base.Module, l0 int32) int32 {
	a := m.M
	var S, ar, c, as, T, U, at, f, au, V, W, q, X, l, r, Y i
	var av, Z, s, aa, g, t, ab, w, h, x, ac, aw, ad, ax, ay, ae i
	var af, ag, y, az, z, ah, e, aA, n, A, ai, C, aB, aj, D, aC i
	var aD, aE, d, aF, aG, E, ak, aH, F, al, aI, G, H, aJ, K, am i
	var o, an, L, ao, N, aK, O, P, aL, Q, R, aM, aN, aO, aP, aQ i
	var aR, aS, ap, aq i
	var aT j
	_, _, _, _ = as, aM, aP, aR
	S = 0
	ar = m.G0
	c = ar - 176
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(S)
	if l0 == S {
		goto a
	}
	as = Fn9466(m, c+32, l0, 128)
	a = m.M
	T = 61
	U = Fn9470(m, l0, T)
	a = m.M
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if at == T {
		goto g
	}
	f = 0
h:
	if f == 0 {
		goto a
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	if au == 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if W != 0 {
		goto i
	}
	g = l0
	t = 0
c:
	ab = 1
	w = f + ab
	h = f
j:
	if u(h) <= u(g) {
		ad = h
		goto k
	}
	x = h + -1
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(V+ab+ac)), 0, 1))))
	if aw&8 != 0 {
		h = x
		goto j
	}
	aq = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h+aq)), 0, 1))) = b(aq)
	if ac != 47 {
		goto l
	}
	ad = x
k:
	ax = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))) = b(ax)
l:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if ay == 0 {
		goto a
	}
	ae = *I(p.Add(a, k[0]))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if af == 0 {
		e = w
		goto d
	}
	ag = af
	y = w
m:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae+1+ag&255)), 0, 1))))
	if az&8 == 0 {
		e = y
		goto d
	}
	z = y + 1
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if ah != 0 {
		ag = ah
		y = z
		goto m
	}
	e = z
d:
	aA = Fn9478(m, e)
	a = m.M
	n = e + aA
	A = t
n:
	if u(n) <= u(e) {
		goto e
	}
	ai = n + -1
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	if C == 39 {
		goto o
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae+1+C)), 0, 1))))
	if aB&8 == 0 {
		goto e
	}
o:
	aj = base.B2i32(C != 39)
	if (aj|A)&1 != 0 {
		n = ai
		A = aj & A
		goto n
	}
a:
	d = Fn9626(m, c+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	E = 0
	ak = Fn64572(m, aG, 65536, E, E)
	a = m.M
	if ak == E {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = 2
p:
	aH = *I(p.Add(a, u(d)))
	F = 0
	al = Fn64572(m, aH, 2, F, F)
	a = m.M
	if al == F {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = 10079
q:
	aI = *I(p.Add(a, u(d)))
	G = 0
	H = Fn64572(m, aI, 512, G, G)
	a = m.M
	if H == G {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 6
	*I(p.Add(a, u(H))) = 224781
r:
	aJ = *I(p.Add(a, u(d)))
	K = 0
	am = Fn64572(m, aJ, 128, K, K)
	a = m.M
	if am == K {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = 12241
s:
	o = 26
t:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[1]))), 0, 1))))
	if an == 47 {
		goto f
	}
	if an == 92 {
		goto f
	}
	L = -1
	ao = o + L
	if ao != L {
		o = ao
		goto t
	}
	N = L
u:
	aK = *I(p.Add(a, u(d)))
	O = 0
	P = Fn64572(m, aK, 64, O, O)
	a = m.M
	if P == O {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = 25 - N
	*I(p.Add(a, u(P))) = N + 517038
v:
	aL = *I(p.Add(a, u(d)))
	Q = 0
	R = Fn64572(m, aL, 256, Q, Q)
	a = m.M
	if R == Q {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = 26
	*I(p.Add(a, u(R))) = 80608
w:
	*I(p.Add(a, u(c))) = c + 32
	aM = Fn9627(m, d, 10079, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto x
	}
	aR = Fn9629(m, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	ap = 1
y:
	m.G0 = c + 176
	return ap
g:
	f = U
	goto h
i:
	q = l0
	X = W
	l = 0
z:
	r = X & 255
	Y = base.B2i32(r == 39)
	if r == 39 {
		goto A
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(V+1+r)), 0, 1))))
	if av&8 == 0 {
		g = q
		t = l
		goto c
	}
A:
	if Y&l != 0 {
		goto a
	}
	Z = Y | l
	s = q + 1
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if aa != 0 {
		q = s
		X = aa
		l = Z
		goto z
	}
	g = s
	t = Z
	goto c
e:
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(D)
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if aC == D {
		goto a
	}
	aD = Fn62086(m, g, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if aD == 0 {
		ap = D
		goto y
	}
	goto a
b:
	return 0
f:
	N = o
	goto u
x:
	aO = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aP = Fn9629(m, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto b
}
func Fn10572(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, r, s, d, S, T, U, V, e, t, w, W, X, Y, Z, aa j
	var ab, ac, ad, f, ae, af, ag, ah, g, x, y, ai, aj, ak, al j
	var c, z, h, A, C, o, k, D, E, F, G, H, I, K, l, L i
	var q, N, n, O, P, Q, R i
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if c == z {
		goto n
	}
	if c == 0 {
		goto o
	}
	if b < 0 {
		goto b
	}
o:
	r = *J(p.Add(a, u(l0)))
	if z == 0 {
		goto i
	}
	if -1 < r {
		goto i
	}
	if c != 0 {
		goto b
	}
h:
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	if h == c {
		goto p
	}
	if h == 0 {
		goto q
	}
	if d < 0 {
		goto d
	}
q:
	if c == 0 {
		goto j
	}
	if -1 < b {
		goto j
	}
	if h == 0 {
		goto e
	}
d:
	S = *J(p.Add(a, u(l0)))
	T = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = T
	A = 8
	C = l0 + A
	U = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	o = l1 + A
	V = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, u(C))) = V
	*J(p.Add(a, u(l1))) = S
	*J(p.Add(a, u(o))) = U
	e = *J(p.Add(a, u(l2)))
	k = i(*B(p.Add(a, v(u(l2))+8)))
	D = i(*B(p.Add(a, u(o))))
	if k == D {
		goto r
	}
	if k == 0 {
		goto s
	}
	if e < 0 {
		goto a
	}
s:
	t = *J(p.Add(a, u(l1)))
	if D == 0 {
		goto k
	}
	if -1 < t {
		goto k
	}
	if k == 0 {
		goto f
	}
a:
	return
b:
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	if l == c {
		goto t
	}
	if l == 0 {
		goto u
	}
	if f < 0 {
		goto a
	}
u:
	if c == 0 {
		goto l
	}
	if -1 < b {
		goto l
	}
	if l == 0 {
		goto g
	}
	goto a
i:
	if r <= b {
		goto b
	}
	goto h
n:
	s = *J(p.Add(a, u(l0)))
	if c == 0 {
		goto v
	}
	if v(s) <= v(b) {
		goto b
	}
	goto h
v:
	if b < s {
		goto h
	}
	goto b
e:
	aa = *J(p.Add(a, u(l0)))
	ab = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l0))) = ab
	H = 8
	I = l0 + H
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(I)), 0, 8)))
	K = l2 + H
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	*J(p.Add(a, u(I))) = ad
	*J(p.Add(a, u(l2))) = aa
	*J(p.Add(a, u(K))) = ac
	return
j:
	if d < b {
		goto e
	}
	goto d
p:
	if h == 0 {
		goto w
	}
	if v(d) < v(b) {
		goto e
	}
	goto d
w:
	if b <= d {
		goto d
	}
	goto e
f:
	W = *J(p.Add(a, u(l1)))
	X = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l1))) = X
	E = 8
	F = l1 + E
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	G = l2 + E
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(a, u(F))) = Z
	*J(p.Add(a, u(l2))) = W
	*J(p.Add(a, u(G))) = Y
	goto a
r:
	w = *J(p.Add(a, u(l1)))
	if k == 0 {
		goto x
	}
	if v(e) < v(w) {
		goto f
	}
	goto a
k:
	if e < t {
		goto f
	}
	goto a
x:
	if w <= e {
		goto a
	}
	goto f
g:
	ae = *J(p.Add(a, u(l1)))
	af = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l1))) = af
	L = 8
	q = l1 + L
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	N = l2 + L
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	*J(p.Add(a, u(q))) = ah
	*J(p.Add(a, u(l2))) = ae
	*J(p.Add(a, u(N))) = ag
	g = *J(p.Add(a, u(l1)))
	n = i(*B(p.Add(a, u(q))))
	O = i(*B(p.Add(a, v(u(l0))+8)))
	if n == O {
		goto y
	}
	if n == 0 {
		goto z
	}
	if g < 0 {
		goto a
	}
z:
	x = *J(p.Add(a, u(l0)))
	if O == 0 {
		goto m
	}
	if -1 < x {
		goto m
	}
	if n == 0 {
		goto c
	}
	goto a
t:
	if l == 0 {
		goto A
	}
	if v(f) < v(b) {
		goto g
	}
	goto a
l:
	if f < b {
		goto g
	}
	goto a
A:
	if b <= f {
		goto a
	}
	goto g
c:
	ai = *J(p.Add(a, u(l0)))
	aj = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = aj
	P = 8
	Q = l0 + P
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	R = l1 + P
	al = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	*J(p.Add(a, u(Q))) = al
	*J(p.Add(a, u(l1))) = ai
	*J(p.Add(a, u(R))) = ak
	return
y:
	y = *J(p.Add(a, u(l0)))
	if n == 0 {
		goto B
	}
	if v(g) < v(y) {
		goto c
	}
	goto a
m:
	if g < x {
		goto c
	}
	goto a
B:
	if y <= g {
		goto a
	}
	goto c
	goto c
}
func Fn12145(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, ab, c, ac, z, ad, ae, k, af, A, ag, ah, C, ai, aj, D i
	var ak, l, E, F, al, am, n, an, ao, ap, aq, G, ar, as, H, at i
	var o, d, au, av, aw, ax, ay, K, az, L, aA, aB, N, aC, q, O i
	var aD, aE, aF, P, aG, aH, Q, aI, r, aJ, aK, R, aL, aM, aN, S i
	var aO, T, U, V, f, W, g, s, t, X, w, aP, aQ, aR, x, Y i
	var aS, e, aT, Z, aU, h, aV, aa, aW i
	var aX, aY, aZ, a0 j
	y = 0
	ab = m.G0
	c = ab - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(y)
	*I(p.Add(a, v(u(c))+40)) = y
	*I(p.Add(a, v(u(c))+36)) = 15060140
	*J(p.Add(a, v(u(c))+28)) = 0
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 144, 4)))
	k = m.T0[ae].(func(*base.Module, i, i) i)(m, z, c+28)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	if k == 0 {
		goto g
	}
	A = *I(p.Add(a, v(u(l0))+116))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 106, 1))))
	if ah&1 == 0 {
		goto h
	}
g:
	C = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(C)
	if C != 0 {
		h = 0
		goto c
	}
	ai = *I(p.Add(a, v(u(l0))+44))
	aj = i(*B(p.Add(a, v(u(l0))+40)))
	if aj != 1 {
		goto i
	}
	D = 0
	*I(p.Add(a, v(u(l0))+36)) = D
	*B(p.Add(a, v(u(l0))+40)) = b(D)
	ak = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, ak)
	a = m.M
i:
	l = 0
	*B(p.Add(a, v(u(l0))+40)) = b(l)
	*I(p.Add(a, v(u(l0))+36)) = l
	*I(p.Add(a, v(u(l0))+28)) = l
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = ai
	h = l0 + 24
c:
	aV = i(*B(p.Add(a, v(u(c))+44)))
	if aV != 1 {
		goto j
	}
	aa = 0
	*I(p.Add(a, v(u(c))+40)) = aa
	*B(p.Add(a, v(u(c))+44)) = b(aa)
	aW = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, aW)
	a = m.M
j:
	m.G0 = c + 48
	return h
a:
	aT = i(*B(p.Add(a, v(u(c))+24)))
	if aT != 1 {
		h = e
		goto c
	}
	Z = 0
	*I(p.Add(a, v(u(c))+20)) = Z
	*B(p.Add(a, v(u(c))+24)) = b(Z)
	aU = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, aU)
	a = m.M
	h = e
	goto c
e:
	e = 0
	goto a
f:
	*I(p.Add(a, v(u(l0))+172)) = 15060140
	*I(p.Add(a, v(u(l0))+168)) = d
	T = *I(p.Add(a, v(u(l0))+164))
	U = *I(p.Add(a, u(n)))
	V = *I(p.Add(a, u(k)))
	if u(d) < 8 {
		g = 0
		goto k
	}
	f = 0
l:
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(U+f)), 0, 8)))
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(V+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(T+f)), 0, 8))) = aZ | a0
	W = f + 8
	if u(f+16) <= u(d) {
		f = W
		goto l
	}
	g = W
k:
	if u(d) <= u(g) {
		goto m
	}
	s = V + g
	t = U + g
	X = d - g
	w = T + g
n:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	aR = aP | aQ
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(aR)
	x = 1
	Y = X + -1
	if Y != 0 {
		s = s + x
		t = t + x
		X = Y
		w = w + x
		goto n
	}
m:
	aS = 0
	*B(p.Add(a, v(u(l0))+106)) = b(aS)
	e = O
	goto a
d:
	aM = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if aN != 1 {
		goto o
	}
	S = 0
	*I(p.Add(a, v(u(c))+40)) = S
	*B(p.Add(a, v(u(c))+44)) = b(S)
	aO = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, aO)
	a = m.M
o:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	return 0
h:
	E = 0
	*B(p.Add(a, v(u(c))+24)) = b(E)
	*I(p.Add(a, v(u(c))+20)) = E
	*I(p.Add(a, v(u(c))+16)) = 15060140
	*J(p.Add(a, v(u(c))+8)) = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 144, 4)))
	n = m.T0[am].(func(*base.Module, i, i) i)(m, F, c+8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if n == 0 {
		goto p
	}
	ao = *I(p.Add(a, v(u(l0))+116))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 106, 1))))
	if aq&1 == 0 {
		goto q
	}
p:
	G = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(G)
	if G != 0 {
		goto e
	}
	ar = *I(p.Add(a, v(u(l0))+44))
	as = i(*B(p.Add(a, v(u(l0))+40)))
	if as != 1 {
		goto r
	}
	H = 0
	*I(p.Add(a, v(u(l0))+36)) = H
	*B(p.Add(a, v(u(l0))+40)) = b(H)
	at = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, at)
	a = m.M
r:
	o = 0
	*B(p.Add(a, v(u(l0))+40)) = b(o)
	*I(p.Add(a, v(u(l0))+36)) = o
	*I(p.Add(a, v(u(l0))+28)) = o
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = ar
	e = l0 + 24
	goto a
b:
	aJ = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if aK != 1 {
		goto s
	}
	R = 0
	*I(p.Add(a, v(u(c))+20)) = R
	*B(p.Add(a, v(u(c))+24)) = b(R)
	aL = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, aL)
	a = m.M
	*J(p.Add(a, v(u(c))+8)) = 0
s:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto d
q:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if d == au {
		goto t
	}
	av = *I(p.Add(a, u(l0)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 664, 4)))
	ax = m.T0[aw].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	*I(p.Add(a, u(c))) = ax
	K = 0
	Fn52178(m, 3513, K, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	L = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(L)
	if L != 0 {
		e = K
		goto a
	}
	aA = *I(p.Add(a, v(u(l0))+44))
	aB = i(*B(p.Add(a, v(u(l0))+40)))
	if aB != 1 {
		goto u
	}
	N = 0
	*I(p.Add(a, v(u(l0))+36)) = N
	*B(p.Add(a, v(u(l0))+40)) = b(N)
	aC = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, aC)
	a = m.M
u:
	q = 0
	*B(p.Add(a, v(u(l0))+40)) = b(q)
	*I(p.Add(a, v(u(l0))+36)) = q
	*I(p.Add(a, v(u(l0))+28)) = q
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = aA
	e = l0 + 24
	goto a
t:
	O = l0 + 164
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	if u(d) < u(aD) {
		goto f
	}
	aE = Fn28750(m, O, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE == 0 {
		goto f
	}
	P = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(P)
	if P != 0 {
		goto e
	}
	aG = *I(p.Add(a, v(u(l0))+44))
	aH = i(*B(p.Add(a, v(u(l0))+40)))
	if aH != 1 {
		goto v
	}
	Q = 0
	*I(p.Add(a, v(u(l0))+36)) = Q
	*B(p.Add(a, v(u(l0))+40)) = b(Q)
	aI = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, aI)
	a = m.M
v:
	r = 0
	*B(p.Add(a, v(u(l0))+40)) = b(r)
	*I(p.Add(a, v(u(l0))+36)) = r
	*I(p.Add(a, v(u(l0))+28)) = r
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = aG
	e = l0 + 24
	goto a
}
func Fn12146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, ab, c, ac, z, ad, ae, k, af, A, ag, ah, C, ai, aj, D i
	var ak, l, E, F, al, am, n, an, ao, ap, aq, G, ar, as, H, at i
	var o, d, au, av, aw, ax, ay, K, az, L, aA, aB, N, aC, q, O i
	var aD, aE, aF, P, aG, aH, Q, aI, r, aJ, aK, R, aL, aM, aN, S i
	var aO, T, U, V, f, W, g, s, t, X, w, aP, aQ, aR, x, Y i
	var aS, e, aT, Z, aU, h, aV, aa, aW i
	var aX, aY, aZ, a0 j
	y = 0
	ab = m.G0
	c = ab - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(y)
	*I(p.Add(a, v(u(c))+40)) = y
	*I(p.Add(a, v(u(c))+36)) = 15060140
	*J(p.Add(a, v(u(c))+28)) = 0
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 144, 4)))
	k = m.T0[ae].(func(*base.Module, i, i) i)(m, z, c+28)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	if k == 0 {
		goto g
	}
	A = *I(p.Add(a, v(u(l0))+116))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 106, 1))))
	if ah&1 == 0 {
		goto h
	}
g:
	C = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(C)
	if C != 0 {
		h = 0
		goto c
	}
	ai = *I(p.Add(a, v(u(l0))+44))
	aj = i(*B(p.Add(a, v(u(l0))+40)))
	if aj != 1 {
		goto i
	}
	D = 0
	*I(p.Add(a, v(u(l0))+36)) = D
	*B(p.Add(a, v(u(l0))+40)) = b(D)
	ak = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, ak)
	a = m.M
i:
	l = 0
	*B(p.Add(a, v(u(l0))+40)) = b(l)
	*I(p.Add(a, v(u(l0))+36)) = l
	*I(p.Add(a, v(u(l0))+28)) = l
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = ai
	h = l0 + 24
c:
	aV = i(*B(p.Add(a, v(u(c))+44)))
	if aV != 1 {
		goto j
	}
	aa = 0
	*I(p.Add(a, v(u(c))+40)) = aa
	*B(p.Add(a, v(u(c))+44)) = b(aa)
	aW = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, aW)
	a = m.M
j:
	m.G0 = c + 48
	return h
a:
	aT = i(*B(p.Add(a, v(u(c))+24)))
	if aT != 1 {
		h = e
		goto c
	}
	Z = 0
	*I(p.Add(a, v(u(c))+20)) = Z
	*B(p.Add(a, v(u(c))+24)) = b(Z)
	aU = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, aU)
	a = m.M
	h = e
	goto c
e:
	e = 0
	goto a
f:
	*I(p.Add(a, v(u(l0))+172)) = 15060140
	*I(p.Add(a, v(u(l0))+168)) = d
	T = *I(p.Add(a, v(u(l0))+164))
	U = *I(p.Add(a, u(n)))
	V = *I(p.Add(a, u(k)))
	if u(d) < 8 {
		g = 0
		goto k
	}
	f = 0
l:
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(U+f)), 0, 8)))
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(V+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(T+f)), 0, 8))) = aZ & a0
	W = f + 8
	if u(f+16) <= u(d) {
		f = W
		goto l
	}
	g = W
k:
	if u(d) <= u(g) {
		goto m
	}
	s = V + g
	t = U + g
	X = d - g
	w = T + g
n:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	aR = aP & aQ
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(aR)
	x = 1
	Y = X + -1
	if Y != 0 {
		s = s + x
		t = t + x
		X = Y
		w = w + x
		goto n
	}
m:
	aS = 0
	*B(p.Add(a, v(u(l0))+106)) = b(aS)
	e = O
	goto a
d:
	aM = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if aN != 1 {
		goto o
	}
	S = 0
	*I(p.Add(a, v(u(c))+40)) = S
	*B(p.Add(a, v(u(c))+44)) = b(S)
	aO = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, aO)
	a = m.M
o:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	return 0
h:
	E = 0
	*B(p.Add(a, v(u(c))+24)) = b(E)
	*I(p.Add(a, v(u(c))+20)) = E
	*I(p.Add(a, v(u(c))+16)) = 15060140
	*J(p.Add(a, v(u(c))+8)) = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 144, 4)))
	n = m.T0[am].(func(*base.Module, i, i) i)(m, F, c+8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if n == 0 {
		goto p
	}
	ao = *I(p.Add(a, v(u(l0))+116))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 106, 1))))
	if aq&1 == 0 {
		goto q
	}
p:
	G = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(G)
	if G != 0 {
		goto e
	}
	ar = *I(p.Add(a, v(u(l0))+44))
	as = i(*B(p.Add(a, v(u(l0))+40)))
	if as != 1 {
		goto r
	}
	H = 0
	*I(p.Add(a, v(u(l0))+36)) = H
	*B(p.Add(a, v(u(l0))+40)) = b(H)
	at = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, at)
	a = m.M
r:
	o = 0
	*B(p.Add(a, v(u(l0))+40)) = b(o)
	*I(p.Add(a, v(u(l0))+36)) = o
	*I(p.Add(a, v(u(l0))+28)) = o
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = ar
	e = l0 + 24
	goto a
b:
	aJ = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if aK != 1 {
		goto s
	}
	R = 0
	*I(p.Add(a, v(u(c))+20)) = R
	*B(p.Add(a, v(u(c))+24)) = b(R)
	aL = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, aL)
	a = m.M
	*J(p.Add(a, v(u(c))+8)) = 0
s:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto d
q:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if d == au {
		goto t
	}
	av = *I(p.Add(a, u(l0)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 664, 4)))
	ax = m.T0[aw].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	*I(p.Add(a, u(c))) = ax
	K = 0
	Fn52178(m, 3513, K, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	L = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(L)
	if L != 0 {
		e = K
		goto a
	}
	aA = *I(p.Add(a, v(u(l0))+44))
	aB = i(*B(p.Add(a, v(u(l0))+40)))
	if aB != 1 {
		goto u
	}
	N = 0
	*I(p.Add(a, v(u(l0))+36)) = N
	*B(p.Add(a, v(u(l0))+40)) = b(N)
	aC = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, aC)
	a = m.M
u:
	q = 0
	*B(p.Add(a, v(u(l0))+40)) = b(q)
	*I(p.Add(a, v(u(l0))+36)) = q
	*I(p.Add(a, v(u(l0))+28)) = q
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = aA
	e = l0 + 24
	goto a
t:
	O = l0 + 164
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	if u(d) < u(aD) {
		goto f
	}
	aE = Fn28750(m, O, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE == 0 {
		goto f
	}
	P = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(P)
	if P != 0 {
		goto e
	}
	aG = *I(p.Add(a, v(u(l0))+44))
	aH = i(*B(p.Add(a, v(u(l0))+40)))
	if aH != 1 {
		goto v
	}
	Q = 0
	*I(p.Add(a, v(u(l0))+36)) = Q
	*B(p.Add(a, v(u(l0))+40)) = b(Q)
	aI = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, aI)
	a = m.M
v:
	r = 0
	*B(p.Add(a, v(u(l0))+40)) = b(r)
	*I(p.Add(a, v(u(l0))+36)) = r
	*I(p.Add(a, v(u(l0))+28)) = r
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = aG
	e = l0 + 24
	goto a
}
func Fn12147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, ab, c, ac, z, ad, ae, k, af, A, ag, ah, C, ai, aj, D i
	var ak, l, E, F, al, am, n, an, ao, ap, aq, G, ar, as, H, at i
	var o, d, au, av, aw, ax, ay, K, az, L, aA, aB, N, aC, q, O i
	var aD, aE, aF, P, aG, aH, Q, aI, r, aJ, aK, R, aL, aM, aN, S i
	var aO, T, U, V, f, W, g, s, t, X, w, aP, aQ, aR, x, Y i
	var aS, e, aT, Z, aU, h, aV, aa, aW i
	var aX, aY, aZ, a0 j
	y = 0
	ab = m.G0
	c = ab - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(y)
	*I(p.Add(a, v(u(c))+40)) = y
	*I(p.Add(a, v(u(c))+36)) = 15060140
	*J(p.Add(a, v(u(c))+28)) = 0
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 144, 4)))
	k = m.T0[ae].(func(*base.Module, i, i) i)(m, z, c+28)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	if k == 0 {
		goto g
	}
	A = *I(p.Add(a, v(u(l0))+116))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 106, 1))))
	if ah&1 == 0 {
		goto h
	}
g:
	C = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(C)
	if C != 0 {
		h = 0
		goto c
	}
	ai = *I(p.Add(a, v(u(l0))+44))
	aj = i(*B(p.Add(a, v(u(l0))+40)))
	if aj != 1 {
		goto i
	}
	D = 0
	*I(p.Add(a, v(u(l0))+36)) = D
	*B(p.Add(a, v(u(l0))+40)) = b(D)
	ak = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, ak)
	a = m.M
i:
	l = 0
	*B(p.Add(a, v(u(l0))+40)) = b(l)
	*I(p.Add(a, v(u(l0))+36)) = l
	*I(p.Add(a, v(u(l0))+28)) = l
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = ai
	h = l0 + 24
c:
	aV = i(*B(p.Add(a, v(u(c))+44)))
	if aV != 1 {
		goto j
	}
	aa = 0
	*I(p.Add(a, v(u(c))+40)) = aa
	*B(p.Add(a, v(u(c))+44)) = b(aa)
	aW = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, aW)
	a = m.M
j:
	m.G0 = c + 48
	return h
a:
	aT = i(*B(p.Add(a, v(u(c))+24)))
	if aT != 1 {
		h = e
		goto c
	}
	Z = 0
	*I(p.Add(a, v(u(c))+20)) = Z
	*B(p.Add(a, v(u(c))+24)) = b(Z)
	aU = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, aU)
	a = m.M
	h = e
	goto c
e:
	e = 0
	goto a
f:
	*I(p.Add(a, v(u(l0))+172)) = 15060140
	*I(p.Add(a, v(u(l0))+168)) = d
	T = *I(p.Add(a, v(u(l0))+164))
	U = *I(p.Add(a, u(n)))
	V = *I(p.Add(a, u(k)))
	if u(d) < 8 {
		g = 0
		goto k
	}
	f = 0
l:
	aZ = *J(p.Add(a, base.MemoryEA(m, v(u(U+f)), 0, 8)))
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(V+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(T+f)), 0, 8))) = aZ ^ a0
	W = f + 8
	if u(f+16) <= u(d) {
		f = W
		goto l
	}
	g = W
k:
	if u(d) <= u(g) {
		goto m
	}
	s = V + g
	t = U + g
	X = d - g
	w = T + g
n:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	aR = aP ^ aQ
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(aR)
	x = 1
	Y = X + -1
	if Y != 0 {
		s = s + x
		t = t + x
		X = Y
		w = w + x
		goto n
	}
m:
	aS = 0
	*B(p.Add(a, v(u(l0))+106)) = b(aS)
	e = O
	goto a
d:
	aM = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if aN != 1 {
		goto o
	}
	S = 0
	*I(p.Add(a, v(u(c))+40)) = S
	*B(p.Add(a, v(u(c))+44)) = b(S)
	aO = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, aO)
	a = m.M
o:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	return 0
h:
	E = 0
	*B(p.Add(a, v(u(c))+24)) = b(E)
	*I(p.Add(a, v(u(c))+20)) = E
	*I(p.Add(a, v(u(c))+16)) = 15060140
	*J(p.Add(a, v(u(c))+8)) = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 144, 4)))
	n = m.T0[am].(func(*base.Module, i, i) i)(m, F, c+8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if n == 0 {
		goto p
	}
	ao = *I(p.Add(a, v(u(l0))+116))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 106, 1))))
	if aq&1 == 0 {
		goto q
	}
p:
	G = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(G)
	if G != 0 {
		goto e
	}
	ar = *I(p.Add(a, v(u(l0))+44))
	as = i(*B(p.Add(a, v(u(l0))+40)))
	if as != 1 {
		goto r
	}
	H = 0
	*I(p.Add(a, v(u(l0))+36)) = H
	*B(p.Add(a, v(u(l0))+40)) = b(H)
	at = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, at)
	a = m.M
r:
	o = 0
	*B(p.Add(a, v(u(l0))+40)) = b(o)
	*I(p.Add(a, v(u(l0))+36)) = o
	*I(p.Add(a, v(u(l0))+28)) = o
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = ar
	e = l0 + 24
	goto a
b:
	aJ = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if aK != 1 {
		goto s
	}
	R = 0
	*I(p.Add(a, v(u(c))+20)) = R
	*B(p.Add(a, v(u(c))+24)) = b(R)
	aL = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, aL)
	a = m.M
	*J(p.Add(a, v(u(c))+8)) = 0
s:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto d
q:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if d == au {
		goto t
	}
	av = *I(p.Add(a, u(l0)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 664, 4)))
	ax = m.T0[aw].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	*I(p.Add(a, u(c))) = ax
	K = 0
	Fn52178(m, 3513, K, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	L = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(L)
	if L != 0 {
		e = K
		goto a
	}
	aA = *I(p.Add(a, v(u(l0))+44))
	aB = i(*B(p.Add(a, v(u(l0))+40)))
	if aB != 1 {
		goto u
	}
	N = 0
	*I(p.Add(a, v(u(l0))+36)) = N
	*B(p.Add(a, v(u(l0))+40)) = b(N)
	aC = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, aC)
	a = m.M
u:
	q = 0
	*B(p.Add(a, v(u(l0))+40)) = b(q)
	*I(p.Add(a, v(u(l0))+36)) = q
	*I(p.Add(a, v(u(l0))+28)) = q
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = aA
	e = l0 + 24
	goto a
t:
	O = l0 + 164
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	if u(d) < u(aD) {
		goto f
	}
	aE = Fn28750(m, O, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE == 0 {
		goto f
	}
	P = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(P)
	if P != 0 {
		goto e
	}
	aG = *I(p.Add(a, v(u(l0))+44))
	aH = i(*B(p.Add(a, v(u(l0))+40)))
	if aH != 1 {
		goto v
	}
	Q = 0
	*I(p.Add(a, v(u(l0))+36)) = Q
	*B(p.Add(a, v(u(l0))+40)) = b(Q)
	aI = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, aI)
	a = m.M
v:
	r = 0
	*B(p.Add(a, v(u(l0))+40)) = b(r)
	*I(p.Add(a, v(u(l0))+36)) = r
	*I(p.Add(a, v(u(l0))+28)) = r
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = aG
	e = l0 + 24
	goto a
}
func Fn13873(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, k, H, K, L, N, w, n, O, x, P, Q, R, g, S, o i
	var T, y, U, V, W, h, X, q, Y, z, Z, aa, ab, j, ac, r i
	var ad, A, ae, af, ag, d, ah, F, s, ai, C, aj, ak, al, D, am i
	var an, t, ao, E, ap, aq, ar, c, as, l, G, e i
	f = 0
	k = m.G0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 84, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	switch L {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
		e = f
	case 4:
		goto g
	}
b:
	return e
c:
	if w != 245 {
		goto h
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	C = *I(p.Add(a, v(u(s))+4))
	if u(ai-C) < 16 {
		goto i
	}
	*I(p.Add(a, v(u(s))+4)) = C + 16
	D = C
j:
	if D == 0 {
		e = f
		goto b
	}
	am = Fn13874(m, D, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	return am
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	A = *I(p.Add(a, v(u(r))+4))
	if u(ad-A) < 72 {
		goto k
	}
	*I(p.Add(a, v(u(r))+4)) = A + 72
	d = A
l:
	if d == 0 {
		e = f
		goto b
	}
	ah = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))) = b(ah)
	*I(p.Add(a, v(u(d))+4)) = l1
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = F
	*I(p.Add(a, v(u(d))+20)) = 9
	*I(p.Add(a, u(d))) = 9951120
	*B(p.Add(a, v(u(d))+24)) = b(F)
	*J(p.Add(a, v(u(d))+12)) = 1
	*I(p.Add(a, v(u(d))+28)) = d + 32
	e = d
	goto b
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	z = *I(p.Add(a, v(u(q))+4))
	if u(Y-z) < 24 {
		goto m
	}
	*I(p.Add(a, v(u(q))+4)) = z + 24
	j = z
n:
	if j == 0 {
		e = f
		goto b
	}
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 1))) = b(ac)
	*I(p.Add(a, v(u(j))+4)) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8))) = 0
	*I(p.Add(a, u(j))) = 9950960
	return j
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	y = *I(p.Add(a, v(u(o))+4))
	if u(T-y) < 24 {
		goto o
	}
	*I(p.Add(a, v(u(o))+4)) = y + 24
	h = y
p:
	if h == 0 {
		e = f
		goto b
	}
	X = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 1))) = b(X)
	*I(p.Add(a, v(u(h))+4)) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8))) = 0
	*I(p.Add(a, u(h))) = 9951012
	return h
d:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 98, 1))))
	if 19 < u(w) {
		goto c
	}
	if i(1)<<(uint(w)%32)&949376 == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	x = *I(p.Add(a, v(u(n))+4))
	if u(O-x) < 24 {
		goto q
	}
	*I(p.Add(a, v(u(n))+4)) = x + 24
	g = x
r:
	if g == 0 {
		e = f
		goto b
	}
	S = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 1))) = b(S)
	*I(p.Add(a, v(u(g))+4)) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = 0
	*I(p.Add(a, u(g))) = 9951064
	return g
a:
	return 0
q:
	P = Fn52150(m, n, 24)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		g = P
		goto r
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	U = Fn52150(m, o, 24)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		h = U
		goto p
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Z = Fn52150(m, q, 24)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		j = Z
		goto n
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ae = Fn52150(m, r, 72)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		d = ae
		goto l
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	E = *I(p.Add(a, v(u(t))+4))
	if u(ao-E) < 56 {
		goto s
	}
	*I(p.Add(a, v(u(t))+4)) = E + 56
	c = E
t:
	if c == 0 {
		e = f
		goto b
	}
	as = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(as)
	*I(p.Add(a, v(u(c))+4)) = l1
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 1))) = b(l)
	*I(p.Add(a, v(u(c))+44)) = l
	G = 15060140
	*I(p.Add(a, v(u(c))+40)) = G
	*J(p.Add(a, v(u(c))+32)) = 0
	*B(p.Add(a, v(u(c))+28)) = b(l)
	*I(p.Add(a, v(u(c))+24)) = l
	*I(p.Add(a, v(u(c))+20)) = G
	*I(p.Add(a, v(u(c))+16)) = l
	*I(p.Add(a, v(u(c))+12)) = 9359917
	*I(p.Add(a, u(c))) = 9950884
	return c
i:
	aj = Fn52150(m, s, 16)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		D = aj
		goto j
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ap = Fn52150(m, t, 56)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		c = ap
		goto t
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15631(m *base.Module, l0 int32) {
	a := m.M
	var H, K, n, L, N, O, o, P, f, Q, d, R, q, S, r, T i
	var V, e, W, s, t, X, Y, Z, w, aa, x, ab, ac, ad, y, ae i
	var g, af, ag, ah, z, ai, h, aj, ak, al, A, am, k, an, ao, ap i
	var C, aq, l, c, D, E, ar, as i
	var F, G j
	_ = P
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 855, 1))))
	if H != 1 {
		goto a
	}
	K = i(*B(p.Add(a, v(u(l0))+854)))
	if K != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 856, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	m.T0[L].(func(*base.Module, i, i))(m, n, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	O = 1
	*B(p.Add(a, v(u(l0))+854)) = b(O)
a:
	o = *I(p.Add(a, v(u(l0))+848))
	if o == 0 {
		goto b
	}
	P = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), base.Ui32(i(1))))
	f = *I(p.Add(a, v(u(l0))+836))
	Q = *I(p.Add(a, v(u(l0))+840))
	if f == Q {
		e = f
		goto d
	}
	d = f
e:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9058(m, R)
	a = m.M
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = F
	q = d + 8
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9058(m, S)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = F
	r = d + 16
	T = *I(p.Add(a, v(u(l0))+840))
	if r != T {
		d = r
		goto e
	}
	V = *I(p.Add(a, v(u(l0))+836))
	e = V
d:
	*J(p.Add(a, v(u(l0))+836)) = 0
	W = *I(p.Add(a, v(u(l0))+844))
	s = 0
	*I(p.Add(a, v(u(l0))+844)) = s
	if e == s {
		goto b
	}
	Fn9018(m, e, W-e)
	a = m.M
b:
	t = 0
	*I(p.Add(a, v(u(l0))+848)) = t
	X = *I(p.Add(a, v(u(l0))+4))
	if X == t {
		goto f
	}
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	Z = i(*B(p.Add(a, v(u(l0))+16)))
	if Z != 1 {
		goto g
	}
	w = 0
	*I(p.Add(a, v(u(l0))+12)) = w
	*B(p.Add(a, v(u(l0))+16)) = b(w)
	aa = *I(p.Add(a, u(l0)))
	Fn9058(m, aa)
	a = m.M
g:
	x = 0
	*B(p.Add(a, v(u(l0))+16)) = b(x)
	*I(p.Add(a, v(u(l0))+12)) = x
	*J(p.Add(a, u(l0))) = 0
	*I(p.Add(a, v(u(l0))+8)) = Y
f:
	ab = *I(p.Add(a, v(u(l0))+24))
	if ab == 0 {
		goto h
	}
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ad = i(*B(p.Add(a, v(u(l0))+36)))
	if ad != 1 {
		goto i
	}
	y = 0
	*I(p.Add(a, v(u(l0))+32)) = y
	*B(p.Add(a, v(u(l0))+36)) = b(y)
	ae = *I(p.Add(a, v(u(l0))+20))
	Fn9058(m, ae)
	a = m.M
i:
	g = 0
	*B(p.Add(a, v(u(l0))+36)) = b(g)
	*I(p.Add(a, v(u(l0))+32)) = g
	*I(p.Add(a, v(u(l0))+24)) = g
	*I(p.Add(a, v(u(l0))+20)) = 9359917
	*I(p.Add(a, v(u(l0))+28)) = ac
h:
	af = *I(p.Add(a, v(u(l0))+44))
	if af == 0 {
		goto j
	}
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ah = i(*B(p.Add(a, v(u(l0))+56)))
	if ah != 1 {
		goto k
	}
	z = 0
	*I(p.Add(a, v(u(l0))+52)) = z
	*B(p.Add(a, v(u(l0))+56)) = b(z)
	ai = *I(p.Add(a, v(u(l0))+40))
	Fn9058(m, ai)
	a = m.M
k:
	h = 0
	*B(p.Add(a, v(u(l0))+56)) = b(h)
	*I(p.Add(a, v(u(l0))+52)) = h
	*I(p.Add(a, v(u(l0))+44)) = h
	*I(p.Add(a, v(u(l0))+40)) = 9359917
	*I(p.Add(a, v(u(l0))+48)) = ag
j:
	aj = *I(p.Add(a, v(u(l0))+64))
	if aj == 0 {
		goto l
	}
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	al = i(*B(p.Add(a, v(u(l0))+76)))
	if al != 1 {
		goto m
	}
	A = 0
	*I(p.Add(a, v(u(l0))+72)) = A
	*B(p.Add(a, v(u(l0))+76)) = b(A)
	am = *I(p.Add(a, v(u(l0))+60))
	Fn9058(m, am)
	a = m.M
m:
	k = 0
	*B(p.Add(a, v(u(l0))+76)) = b(k)
	*I(p.Add(a, v(u(l0))+72)) = k
	*I(p.Add(a, v(u(l0))+64)) = k
	*I(p.Add(a, v(u(l0))+60)) = 9359917
	*I(p.Add(a, v(u(l0))+68)) = ak
l:
	an = *I(p.Add(a, v(u(l0))+84))
	if an == 0 {
		goto n
	}
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ap = i(*B(p.Add(a, v(u(l0))+96)))
	if ap != 1 {
		goto o
	}
	C = 0
	*I(p.Add(a, v(u(l0))+92)) = C
	*B(p.Add(a, v(u(l0))+96)) = b(C)
	aq = *I(p.Add(a, v(u(l0))+80))
	Fn9058(m, aq)
	a = m.M
o:
	l = 0
	*B(p.Add(a, v(u(l0))+96)) = b(l)
	*I(p.Add(a, v(u(l0))+92)) = l
	*I(p.Add(a, v(u(l0))+84)) = l
	*I(p.Add(a, v(u(l0))+80)) = 9359917
	*I(p.Add(a, v(u(l0))+88)) = ao
n:
	c = 0
	*B(p.Add(a, v(u(l0))+564)) = b(c)
	*B(p.Add(a, v(u(l0))+200)) = b(c)
	*I(p.Add(a, v(u(l0))+560)) = c
	*B(p.Add(a, v(u(l0))+100)) = b(c)
	*B(p.Add(a, v(u(l0))+853)) = b(c)
	*I(p.Add(a, v(u(l0))+196)) = c
	G = 0
	*J(p.Add(a, v(u(l0))+820)) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+825)), 0, 8))) = G
	D = l0 + 860
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if E == c {
		goto p
	}
	ar = Fn15674(m, E)
	a = m.M
	Fn9018(m, ar, 20)
	a = m.M
p:
	*I(p.Add(a, v(u(D))+4)) = 0
	as = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 868, 1))) = b(as)
	return
c:
	return
}
func Fn15860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, e, ag, d, E, ah, g, ai, G, H, l, n, aj, x, s, K i
	var ak, y, z, al, A, L, am, N, an, O, ao, P, Q, o, c, ap i
	var q, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var R, aF, aG, aH, aI, T, U, V, aJ, aK, W, aL, aM, aN, h, aO i
	var k, t, X, Y, C, aP, Z, w, aa, aQ, D, aR, ab, aS, ac, ad i
	var aT, aU, aV, aW, aX j
	var ae, af f
	_, _ = av, aC
	r = m.G0
	e = Fn12247(m, l1, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if d != 0 {
		goto k
	}
	o = 0
b:
	c = Fn52206(m, 28, 1040)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto l
	}
	if c == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = e
	*I(p.Add(a, u(c))) = 0
	q = c + 8
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if aq < 0 {
		goto n
	}
	aT = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = aT
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = ar
o:
	av = Fn15670(m, c+20, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto p
	}
q:
	ae = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	aI = *I(p.Add(a, v(u(l1))+20))
	af = base.F32_convert_i32_u(aI + 1)
	if d == 0 {
		goto r
	}
	if base.F32_lt(base.F32_mul(ae, base.F32_convert_i32_u(d)), af) == 0 {
		k = d
		t = o
		goto c
	}
r:
	T = d<<1 | (base.B2i32(u(d) < 3) | base.B2i32(d&(d+-1) != 0))
	U = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(af, ae)))
	if u(U) < u(T) {
		goto s
	}
	V = U
t:
	Fn15822(m, l1, V)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto u
	}
	h = *I(p.Add(a, v(u(l1))+4))
	if h&(h+-1) != 0 {
		goto v
	}
	k = h
	t = (h + -1) & e
c:
	X = *I(p.Add(a, u(l1)))
	Y = X + t<<2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if C != 0 {
		goto w
	}
	aP = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aP
	*I(p.Add(a, v(u(l1))+12)) = c
	*I(p.Add(a, u(Y))) = l1 + 12
	Z = *I(p.Add(a, u(c)))
	if Z == 0 {
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	aa = k + -1
	if k&aa != 0 {
		goto x
	}
	D = w & aa
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(X+D<<2)), 0, 4))) = c
e:
	ab = 1
	aS = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = aS + ab
	ac = ab
	ad = c
y:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(ac)
	*I(p.Add(a, u(l0))) = ad
	return
a:
	return
k:
	E = base.I32_popcnt(d)
	if 1 < u(E) {
		goto z
	}
	g = (d + -1) & e
g:
	ai = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ai+g<<2)), 0, 4)))
	if G == 0 {
		o = g
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if H == 0 {
		o = g
		goto b
	}
	l = H
A:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if n == e {
		goto B
	}
	if 1 < u(E) {
		goto C
	}
	x = n & (d + -1)
h:
	if x != g {
		o = g
		goto b
	}
D:
	Q = *I(p.Add(a, u(l)))
	if Q != 0 {
		l = Q
		goto A
	}
	o = g
	goto b
z:
	if u(e) < u(d) {
		g = e
		goto g
	}
	ah = base.I32_rem_u_s(e, d)
	g = ah
	goto g
B:
	s = l + 8
	K = 0
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if y < K {
		goto E
	}
	z = y
F:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if A < 0 {
		goto G
	}
	L = A
H:
	if z != L {
		P = K
		goto I
	}
	am = *I(p.Add(a, u(s)))
	if y < 0 {
		goto J
	}
	N = s
K:
	an = *I(p.Add(a, u(l2)))
	if A < 0 {
		goto L
	}
	O = l2
M:
	ao = Fn9463(m, N, O, z)
	a = m.M
	P = base.B2i32(ao == 0)
I:
	if P == 0 {
		goto D
	}
	ac = 0
	ad = l
	goto y
C:
	if u(n) < u(d) {
		x = n
		goto h
	}
	aj = base.I32_rem_u_s(n, d)
	x = aj
	goto h
E:
	z = ak
	goto F
G:
	L = al
	goto H
J:
	N = am
	goto K
L:
	O = an
	goto M
d:
	aH = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = r
	Fn9058(m, c)
	a = m.M
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto a
m:
	R = Fn9036(m, 4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = 9706628
	Fn9040(m, R, 9706744, 3542)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto a
j:
	aB = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	if aB == 0 {
		goto N
	}
	m.ExcPending = 1
	goto d
n:
	as = *I(p.Add(a, u(l3)))
	at = *I(p.Add(a, v(u(l3))+4))
	Fn7948(m, q, as, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto j
	}
	goto o
p:
	ax = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = r
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < ay {
		goto O
	}
	az = *I(p.Add(a, v(u(c))+8))
	aA = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, az, aA&2147483647)
	a = m.M
O:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto j
N:
	m.G0 = r
	aC = Fn9042(m, i(aV))
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto d
	}
	Fn9043(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto d
	}
	goto q
i:
	goto a
u:
	aK = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = r
	W = c + 20
	Fn15673(m, W)
	a = m.M
	Fn15673(m, W)
	a = m.M
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aL {
		goto P
	}
	aM = *I(p.Add(a, u(q)))
	aN = *I(p.Add(a, v(u(q))+8))
	Fn9018(m, aM, aN&2147483647)
	a = m.M
P:
	Fn9058(m, c)
	a = m.M
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto a
s:
	V = T
	goto t
v:
	if !(u(h) <= u(e)) {
		k = h
		t = e
		goto c
	}
	aO = base.I32_rem_u_s(e, h)
	k = h
	t = aO
	goto c
w:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aR
	*I(p.Add(a, u(C))) = c
	goto e
x:
	if u(w) < u(k) {
		D = w
		goto f
	}
	aQ = base.I32_rem_u_s(w, k)
	D = aQ
	goto f
}
func Fn16034(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var F, c, G, h, r, g, H, s, J, K, d, e, L, t, N, O i
	var w, P, Q, R, S, j, T, V, W, X, Y, Z, f, aa, x, ab i
	var ac, y, ad, ae, af, ag, l, ah, ai, z, aj, ak, al, am, n, an i
	var ao, ap, A, aq, ar, as, at, o, au, av, C, aw, ax, ay, az, q i
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, D, aJ, aK, aL, E i
	_, _ = K, aJ
	F = m.G0
	c = F - 608
	m.G0 = c
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 1))))
	if G != 1 {
		E = 0
		goto d
	}
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(h)
	*I(p.Add(a, v(u(c))+8)) = 9970296
	*I(p.Add(a, v(u(c))+12)) = h
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6944, 4)))
	if r == h {
		goto e
	}
	*I(p.Add(a, v(u(c))+12)) = r
e:
	*I(p.Add(a, v(u(l1))+v(k[2]))) = c + 8
	g = l0 + 12
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if H&15 != 0 {
		goto f
	}
	s = 0
	J = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(s), base.Ui32(i(10))))
	if J == s {
		goto g
	}
f:
	K = Fn9547(m, g, 0)
	a = m.M
g:
	d = l0 + 752
	e = Fn64576(m, c+528, l2, -1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+792))
	N = *I(p.Add(a, v(u(l0))+796))
	if u(N) < u(e+t) {
		goto h
	}
	if e == 0 {
		goto i
	}
	base.MemoryCopy(m, t, c+528, e)
i:
	O = *I(p.Add(a, v(u(l0))+792))
	w = O + e
	*I(p.Add(a, v(u(l0))+792)) = w
	j = w
j:
	T = *I(p.Add(a, v(u(l0))+796))
	if u(T) < u(j+1) {
		goto k
	}
	V = 9
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(V)
	W = *I(p.Add(a, v(u(l0))+792))
	*I(p.Add(a, v(u(l0))+792)) = W + 1
l:
	*I(p.Add(a, u(c))) = l5
	f = Fn9423(m, c+576, 32, 1511243, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+792))
	ab = *I(p.Add(a, v(u(l0))+796))
	if u(ab) < u(f+x) {
		goto m
	}
	if f == 0 {
		goto n
	}
	base.MemoryCopy(m, x, c+576, f)
n:
	ac = *I(p.Add(a, v(u(l0))+792))
	y = ac + f
	*I(p.Add(a, v(u(l0))+792)) = y
	l = y
o:
	ah = *I(p.Add(a, v(u(l0))+796))
	if u(ah) < u(l+l7) {
		goto p
	}
	if l7 == 0 {
		goto q
	}
	base.MemoryCopy(m, l, l6, l7)
q:
	ai = *I(p.Add(a, v(u(l0))+792))
	z = ai + l7
	*I(p.Add(a, v(u(l0))+792)) = z
	n = z
r:
	an = *I(p.Add(a, v(u(l0))+796))
	if u(an) < u(n+1) {
		goto s
	}
	ao = 9
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(ao)
	ap = *I(p.Add(a, v(u(l0))+792))
	A = ap + 1
	*I(p.Add(a, v(u(l0))+792)) = A
	o = A
t:
	au = *I(p.Add(a, v(u(l0))+796))
	if u(au) < u(o+l9) {
		goto u
	}
	if l9 == 0 {
		goto v
	}
	base.MemoryCopy(m, o, l8, l9)
v:
	av = *I(p.Add(a, v(u(l0))+792))
	C = av + l9
	*I(p.Add(a, v(u(l0))+792)) = C
	q = C
w:
	aA = *I(p.Add(a, v(u(l0))+796))
	if u(aA) < u(q+1) {
		goto x
	}
	aB = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(aB)
	aC = *I(p.Add(a, v(u(l0))+792))
	*I(p.Add(a, v(u(l0))+792)) = aC + 1
c:
	aG = Fn52085(m, d, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto b
	}
	D = 0
y:
	aJ = Fn9550(m, g)
	a = m.M
	aK = *I(p.Add(a, v(u(l1))+v(k[2])))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 4, 4)))
	*I(p.Add(a, v(u(l1))+v(k[2]))) = aL
	E = D
d:
	m.G0 = c + 608
	return E
b:
	Fn16029(m, l0+8)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	D = 1
	goto y
h:
	P = *I(p.Add(a, v(u(l0))+844))
	Q = m.T0[P].(func(*base.Module, i, i, i) i)(m, d, c+528, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
	S = *I(p.Add(a, v(u(l0))+792))
	j = S
	goto j
a:
	return 0
k:
	X = *I(p.Add(a, v(u(l0))+844))
	Y = m.T0[X].(func(*base.Module, i, i, i) i)(m, d, 9359898, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto b
	}
	goto l
m:
	ad = *I(p.Add(a, v(u(l0))+844))
	ae = m.T0[ad].(func(*base.Module, i, i, i) i)(m, d, c+576, f)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto b
	}
	ag = *I(p.Add(a, v(u(l0))+792))
	l = ag
	goto o
p:
	aj = *I(p.Add(a, v(u(l0))+844))
	ak = m.T0[aj].(func(*base.Module, i, i, i) i)(m, d, l6, l7)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto b
	}
	am = *I(p.Add(a, v(u(l0))+792))
	n = am
	goto r
s:
	aq = *I(p.Add(a, v(u(l0))+844))
	ar = m.T0[aq].(func(*base.Module, i, i, i) i)(m, d, 9359898, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto b
	}
	at = *I(p.Add(a, v(u(l0))+792))
	o = at
	goto t
u:
	aw = *I(p.Add(a, v(u(l0))+844))
	ax = m.T0[aw].(func(*base.Module, i, i, i) i)(m, d, l8, l9)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto b
	}
	az = *I(p.Add(a, v(u(l0))+792))
	q = az
	goto w
x:
	aD = *I(p.Add(a, v(u(l0))+844))
	aE = m.T0[aD].(func(*base.Module, i, i, i) i)(m, d, 9359890, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn16345(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, V, c, W, X, Y, Z, f, aa, ab, ac, A, C, r, ad, D i
	var E, ae, af, F, k, s, G, e, H, l, ag, ah, ai, aj, ak, al i
	var am, an, K, L, n, ao, ap, N, aq, ar, as, at, au, d, t, av i
	var g, aw, O, ax, P, ay, az, o, aA, Q, w, R, x, aB, S, aC i
	var h, y, aD, aE, q, aF, aG, aH, aI, aJ, aK, z, aL, aM, aN, aO i
	var aP, aQ, aR, aS, aT, aU, T, aV, aW j
	U = 0
	V = m.G0
	c = V - 96
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))) = b(U)
	*I(p.Add(a, v(u(c))+88)) = 1
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(c))+84)) = W
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	Y = Fn15792(m, c+84, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if Y != 0 {
		goto h
	}
	z = 1
d:
	aL = i(*B(p.Add(a, v(u(c))+92)))
	if aL != 1 {
		goto i
	}
	*I(p.Add(a, v(u(c))+72)) = 9969724
	aM = *I(p.Add(a, v(u(c))+84))
	Fn15035(m, aM+776, c+72)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto j
	}
i:
	m.G0 = c + 96
	return z & 1
c:
	aG = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))))
	if aH != 1 {
		goto k
	}
	*I(p.Add(a, v(u(c))+72)) = 9969724
	aI = *I(p.Add(a, v(u(c))+84))
	Fn15035(m, aI+776, c+72)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto l
	}
k:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
e:
	return 0
h:
	f = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(c))+80)) = 0
	*J(p.Add(a, v(u(c))+72)) = 0
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 840, 4)))
	ab = *I(p.Add(a, v(u(f))+836))
	Fn16347(m, c+72, (aa-ab)>>4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(f))+836))
	C = *I(p.Add(a, v(u(f))+840))
	if A == C {
		goto m
	}
	r = A
n:
	Fn15101(m, c+72, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	D = r + 16
	if D != C {
		r = D
		goto n
	}
m:
	E = *I(p.Add(a, v(u(l0))+4))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 836, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 840, 4))) = ae
	af = *I(p.Add(a, v(u(l0))+12))
	F = 0
	k = F
	s = F
	G = af
o:
	e = *I(p.Add(a, v(u(l0))+4))
	if s&1 != 0 {
		goto p
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if l == 0 {
		goto q
	}
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, v(u(c))+64)) = aP
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, v(u(c))+56)) = aQ
	aR = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+40)) = aR
	aS = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+32)) = aS
	ag = Fn15646(m, e, c+40, c+32, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	k = l
	s = base.B2i32(ag != 0)
	G = H
	goto o
r:
	z = y
	goto d
a:
	aE = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if q == 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = q
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	Fn9018(m, q, aF-q)
	a = m.M
s:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto c
f:
	if h == 0 {
		z = y
		goto d
	}
	*I(p.Add(a, v(u(c))+76)) = h
	aD = *I(p.Add(a, v(u(c))+80))
	Fn9018(m, h, aD-h)
	a = m.M
	goto r
b:
	aC = *I(p.Add(a, v(u(c))+72))
	h = aC
	y = s
	goto f
p:
	if k == 0 {
		d = e
		goto g
	}
	aq = i(*B(p.Add(a, v(u(l0))+16)))
	if aq&1 == 0 {
		d = e
		goto g
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	*I(p.Add(a, v(u(c))+12)) = e + 564
	*I(p.Add(a, v(u(c))+8)) = e + 100
	*I(p.Add(a, v(u(c))+4)) = as
	*I(p.Add(a, u(c))) = ar
	Fn52178(m, 3530, 0, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, v(u(l0))+4))
	d = au
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 836, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 840, 4)))
	if t == av {
		o = t
		goto t
	}
	g = t
u:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, aw)
	a = m.M
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = T
	O = g + 8
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Fn9058(m, ax)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = T
	P = g + 16
	ay = *I(p.Add(a, v(u(d))+840))
	if P != ay {
		g = P
		goto u
	}
	az = *I(p.Add(a, v(u(d))+836))
	o = az
t:
	*J(p.Add(a, v(u(d))+836)) = 0
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 844, 4)))
	Q = 0
	*I(p.Add(a, v(u(d))+844)) = Q
	if o == Q {
		goto v
	}
	Fn9018(m, o, aA-o)
	a = m.M
v:
	w = *I(p.Add(a, v(u(c))+72))
	R = *I(p.Add(a, v(u(c))+76))
	if w != R {
		goto w
	}
	h = w
	y = 1
	goto f
q:
	Fn15648(m, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, u(l0)))
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 1072, 8)))
	*J(p.Add(a, v(u(c))+48)) = aT
	ak = *I(p.Add(a, v(u(l0))+4))
	aU = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(c))+24)) = aU
	al = Fn15650(m, ak, c+24, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 828, 4))) = al
	K = *I(p.Add(a, v(u(c))+72))
	L = *I(p.Add(a, v(u(c))+76))
	if K == L {
		goto b
	}
	n = K
x:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9058(m, ao)
	a = m.M
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4)))
	Fn9058(m, ap)
	a = m.M
	N = n + 16
	if N != L {
		n = N
		goto x
	}
	goto b
w:
	x = w
y:
	Fn15101(m, f+836, x)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	S = x + 16
	if S != R {
		x = S
		goto y
	}
	goto b
l:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn20140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, Q, an, o, ao, R, T, j, k, ap, G, q, U, aq, H, J i
	var ar, K, V, as, W, at, X, au, Y, Z, av, aa, ab, ac, h, aw i
	var ax, e, l, ad, ay, r, ae, az, aA, L, s, c, N, af, aB, ag i
	var aC, aD, t, w, x, y, ah, aE, z, ai, g, A, B, C, aF, n i
	var D, aG, aH, aI, aJ, aK, E, O, aj, ak, P, aL, d, aM i
	var al, am, aN f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto b
	}
	Q = base.I32_popcnt(b)
	if 1 < u(Q) {
		goto l
	}
	o = (b + -1) & l1
d:
	ao = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(ao+o<<2)), 0, 4)))
	if R == 0 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if T == 0 {
		goto b
	}
	j = T
m:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if k == l1 {
		goto n
	}
	if 1 < u(Q) {
		goto o
	}
	G = k & (b + -1)
e:
	if G == o {
		goto f
	}
b:
	al = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	av = *I(p.Add(a, v(u(l0))+12))
	am = base.F32_convert_i32_u(av + 1)
	if b == 0 {
		goto p
	}
	aa = 0
	if base.F32_lt(base.F32_mul(al, base.F32_convert_i32_u(b)), am) == aa {
		d = aa
		goto a
	}
p:
	ab = b<<1 | (base.B2i32(u(b) < 3) | base.B2i32(b&(b+-1) != 0))
	ac = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(am, al)))
	if u(ac) < u(ab) {
		goto q
	}
	h = ac
r:
	if h == 1 {
		e = 2
		goto g
	}
	if h&(h+-1) != 0 {
		goto s
	}
	e = h
g:
	l = *I(p.Add(a, v(u(l0))+4))
	if u(l) < u(e) {
		c = e
		goto t
	}
	ad = 0
	if u(l) <= u(e) {
		d = ad
		goto a
	}
	ay = *I(p.Add(a, v(u(l0))+12))
	aN = *F(p.Add(a, v(u(l0))+16))
	r = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(ay), aN)))
	if u(l) < 3 {
		goto h
	}
	if 1 < u(base.I32_popcnt(l)) {
		goto h
	}
	if u(r) < 2 {
		goto u
	}
	ae = i(1) << (uint(32-base.I32_clz(r+-1)) % 32)
v:
	L = ae
w:
	if u(L) < u(e) {
		goto x
	}
	s = L
y:
	if u(l) <= u(s) {
		d = ad
		goto a
	}
	if s == 0 {
		goto z
	}
	c = s
t:
	if 1073741824 <= u(c) {
		goto A
	}
	N = c << 2
	af = Fn9012(m, N)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	ag = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = af
	if ag == 0 {
		t = af
		goto B
	}
	aC = *I(p.Add(a, v(u(l0))+4))
	Fn9018(m, ag, aC<<2)
	a = m.M
	aD = *I(p.Add(a, u(l0)))
	t = aD
B:
	*I(p.Add(a, v(u(l0))+4)) = c
	w = 0
	if N == w {
		goto C
	}
	base.MemoryFill(m, t, i(0), N)
C:
	x = *I(p.Add(a, v(u(l0))+8))
	if x == 0 {
		d = w
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	ah = base.I32_popcnt(c)
	if 1 < u(ah) {
		goto D
	}
	z = y & (c + -1)
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(t+z<<2)), 0, 4))) = l0 + 8
	ai = *I(p.Add(a, u(x)))
	if ai == 0 {
		d = w
		goto a
	}
	g = ai
	A = x
	B = z
E:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if 1 < u(ah) {
		goto F
	}
	n = C & (c + -1)
j:
	if n != B {
		goto G
	}
	E = g
	O = B
k:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if aj != 0 {
		g = aj
		A = E
		B = O
		goto E
	}
	d = w
a:
	return d
A:
	Fn9770(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if u(l1) < u(b) {
		o = l1
		goto d
	}
	an = base.I32_rem_u_s(l1, b)
	o = an
	goto d
f:
	Z = *I(p.Add(a, u(j)))
	if Z != 0 {
		j = Z
		goto m
	}
	goto b
n:
	q = j + 8
	U = 0
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if H < U {
		goto H
	}
	J = H
I:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if K < 0 {
		goto J
	}
	V = K
K:
	if J != V {
		Y = U
		goto L
	}
	as = *I(p.Add(a, u(q)))
	if H < 0 {
		goto M
	}
	W = q
N:
	at = *I(p.Add(a, u(l2)))
	if K < 0 {
		goto O
	}
	X = l2
P:
	au = Fn9463(m, W, X, J)
	a = m.M
	Y = base.B2i32(au == 0)
L:
	if Y != 0 {
		d = j
		goto a
	}
	goto f
o:
	if u(k) < u(b) {
		G = k
		goto e
	}
	ap = base.I32_rem_u_s(k, b)
	G = ap
	goto e
H:
	J = aq
	goto I
J:
	V = ar
	goto K
M:
	W = as
	goto N
O:
	X = at
	goto P
q:
	h = ab
	goto r
s:
	aw = Fn7927(m, h)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		e = aw
		goto g
	}
c:
	return 0
z:
	ak = *I(p.Add(a, u(l0)))
	P = 0
	*I(p.Add(a, u(l0))) = P
	if ak == P {
		goto Q
	}
	aL = *I(p.Add(a, v(u(l0))+4))
	Fn9018(m, ak, aL<<2)
	a = m.M
Q:
	*I(p.Add(a, v(u(l0))+4)) = 0
	d = P
	goto a
h:
	az = Fn7927(m, r)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	L = az
	goto w
u:
	ae = r
	goto v
x:
	s = e
	goto y
D:
	if u(y) < u(c) {
		z = y
		goto i
	}
	aE = base.I32_rem_u_s(y, c)
	z = aE
	goto i
F:
	if u(C) < u(c) {
		n = C
		goto j
	}
	aF = base.I32_rem_u_s(C, c)
	n = aF
	goto j
G:
	D = t + n<<2
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if aG == 0 {
		*I(p.Add(a, u(D))) = A
		E = g
		O = n
		goto k
	}
	aH = *I(p.Add(a, u(g)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = aH
	aI = *I(p.Add(a, u(D)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	*I(p.Add(a, u(g))) = aJ
	aK = *I(p.Add(a, u(D)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4))) = g
	E = A
	O = B
	goto k
}
func Fn20677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64) int32 {
	a := m.M
	var ak, al, am, h, F, G, n, t, an, d, ao, ap, w, e, H, K i
	var x, y, aq, L, o, c, ar, as, k, at, au, av, aw, N, ax, ay i
	var az, aA, O, aB, P, f, aC, z, q, Q, aD, R, A, S, T, U i
	var aE, aF, V, W, C, aG, D, r, aH, X, E, Y, Z, aa, aI, aJ i
	var ab, ac, ad, ae, af, aK, aL, ag, ah, aM, ai, aN, aO, aj, aP, aQ i
	var aR, s i
	var g, l j
	ak = l3
	al = l4
	am = m.G0
	h = am - 32
	m.G0 = h
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	G = l1 & base.B2i32(F == 0)
	n = *I(p.Add(a, u(l0)))
	if l2 != 0 {
		goto f
	}
	if G != 0 {
		goto f
	}
	t = 0
	if n == t {
		s = t
		goto b
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if an != 0 {
		e = n
		goto c
	}
	s = t
b:
	m.G0 = h + 32
	return s
d:
	s = 1
	goto b
c:
	H = 0
	if F != 0 {
		o = H
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 236, 4))) = l7
	*I(p.Add(a, v(u(e))+232)) = l6
	*I(p.Add(a, v(u(e))+228)) = l5
	*B(p.Add(a, v(u(e))+221)) = b(al)
	*B(p.Add(a, v(u(e))+220)) = b(ak)
	*I(p.Add(a, v(u(e))+224)) = base.I32_wrap_i64(l8) | 128
	if G == 0 {
		o = H
		goto e
	}
	K = 0
	x = *I(p.Add(a, v(u(e))+228))
	if K <= x {
		goto h
	}
	o = 1
e:
	c = Fn9013(m, 176, 9685386)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = 176
	Fn52178(m, 1037, 1024, h+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
f:
	if n != 0 {
		e = n
		goto c
	}
	d = Fn9013(m, 248, 9685386)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if d != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 248
	Fn52178(m, 1037, 1024, h)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 0
	goto d
j:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 240, 8))) = g
	w = 0
	*I(p.Add(a, v(u(d))+232)) = w
	*J(p.Add(a, v(u(d))+224)) = g
	*J(p.Add(a, u(d))) = g
	*J(p.Add(a, v(u(d))+76)) = g
	*J(p.Add(a, v(u(d))+148)) = g
	*I(p.Add(a, u(l0))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d+84)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(d+92)), 0, 4))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(d+156)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(d+164)), 0, 4))) = w
	e = d
	goto c
a:
	return 0
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 240, 4)))
	if y < x {
		L = K
		goto k
	}
	aq = *I(p.Add(a, v(u(e))+232))
	L = base.B2i32(y < aq+x)
k:
	*I(p.Add(a, v(u(e))+240)) = y + 1
	o = L
	goto e
i:
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 8))) = l
	*I(p.Add(a, v(u(c))+12)) = l0
	k = 0
	*B(p.Add(a, v(u(c))+8)) = b(k)
	*I(p.Add(a, v(u(c))+4)) = k
	*B(p.Add(a, u(c))) = b(k)
	*J(p.Add(a, v(u(c))+16)) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = l
	*B(p.Add(a, v(u(c))+116)) = b(k)
	*I(p.Add(a, v(u(c))+112)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = k
	*B(p.Add(a, v(u(c))+144)) = b(k)
	*I(p.Add(a, v(u(c))+140)) = k
	*I(p.Add(a, v(u(c))+136)) = 15060140
	*J(p.Add(a, base.MemoryEA(m, v(u(c+100)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = l
	at = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+108)) = at
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4))) = c
	au = Fn20675(m, e+4, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto g
	}
	if o != 0 {
		N = 76
		goto l
	}
	aw = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = aw + 1
	N = 148
l:
	ax = *I(p.Add(a, u(l0)))
	ay = Fn20675(m, ax+N, h+28)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto g
	}
	aA = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4))) = c
	O = 0
	Fn20674(m, l0, O)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	P = 0
	f = *I(p.Add(a, u(l0)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 4)))
	z = *I(p.Add(a, v(u(f))+80))
	if z < P {
		goto m
	}
	q = z
n:
	if q+-1 < 0 {
		C = P
		goto o
	}
	Q = 0
	aD = *I(p.Add(a, v(u(f))+84))
	if z < Q {
		goto p
	}
	R = f + 84
q:
	A = q<<2 + R + -4
	S = Q
	T = q
r:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 112, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 140, 4)))
	V = aE + S + aF
	W = T + -1
	if W != 0 {
		A = A + -4
		S = V
		T = W
		goto r
	}
	C = V
o:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 4)))
	D = *I(p.Add(a, v(u(f))+152))
	if D < 0 {
		goto s
	}
	r = D
t:
	if r+-1 < 0 {
		ad = C
		goto u
	}
	aH = *I(p.Add(a, v(u(f))+156))
	if D < 0 {
		goto v
	}
	X = f + 156
w:
	E = r<<2 + X + -4
	Y = C
	Z = r
x:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 112, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 140, 4)))
	ab = aI + Y + aJ
	ac = Z + -1
	if ac != 0 {
		E = E + -4
		Y = ab
		Z = ac
		goto x
	}
	ad = ab
u:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 236, 4)))
	af = *I(p.Add(a, u(f)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 112, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 140, 4)))
	ag = ae + (aK + aL - ad)
	if u(ae) < u(ag) {
		goto y
	}
	ah = ag
z:
	*I(p.Add(a, v(u(c))+92)) = ah
	s = O
	goto b
g:
	aM = i(*B(p.Add(a, v(u(c))+144)))
	if aM != 1 {
		goto A
	}
	ai = 0
	*I(p.Add(a, v(u(c))+140)) = ai
	*B(p.Add(a, v(u(c))+144)) = b(ai)
	aN = *I(p.Add(a, v(u(c))+128))
	Fn9058(m, aN)
	a = m.M
	*J(p.Add(a, v(u(c))+128)) = 0
A:
	aO = i(*B(p.Add(a, v(u(c))+116)))
	if aO != 1 {
		goto B
	}
	aj = 0
	*I(p.Add(a, v(u(c))+112)) = aj
	*B(p.Add(a, v(u(c))+116)) = b(aj)
	aP = *I(p.Add(a, v(u(c))+100))
	Fn9058(m, aP)
	a = m.M
	*J(p.Add(a, v(u(c))+100)) = 0
B:
	aQ = *I(p.Add(a, v(u(c))+24))
	if -1 < aQ {
		goto C
	}
	aR = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, aR)
	a = m.M
C:
	Fn9018(m, c, 176)
	a = m.M
	goto d
m:
	q = aC
	goto n
p:
	R = aD
	goto q
s:
	r = aG
	goto t
v:
	X = aH
	goto w
y:
	ah = 0
	goto z
}
func Fn20918(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, d, af, ag, ah, o, A, e, ai, aj, ak, al, g, am, an, C i
	var c, ao, D, ap, aq, ar, as, at, E, au, av, aw, ax, q, F, ay i
	var az, aA, aB, G, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, r, aM i
	var aN, K, L, N, aO, s, aP, O, P, aQ, aR, Q, f, aS, aT, aU i
	var aV, R, S, n, aW, T, aX, U, V, k, t, W, aY, aZ, w, x i
	var X, a0, y, a1, Y, Z, aa, ab, ac, a2, ad, a3, l i
	var z, a4, a5 j
	_, _ = aq, aJ
	ae = m.G0
	d = ae - 96
	m.G0 = d
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ag = Fn16390(m, af, 20000, d+48)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		l = 1
		goto c
	}
	o = 1
	A = *I(p.Add(a, v(u(l1))+4))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 1024, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 936, 1))))
	if ai != o {
		goto g
	}
	aj = *I(p.Add(a, v(u(e))+4))
	if aj != 66 {
		goto h
	}
g:
	Fn24163(m, A, l0+4, 1149, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	l = o
c:
	m.G0 = d + 96
	return l
a:
	return 0
h:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = Fn25476(m, e, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if g == 0 {
		l = o
		goto c
	}
	an = *I(p.Add(a, v(u(l1))+4))
	C = *I(p.Add(a, u(l1)))
	c = Fn20689(m, d+48, an, g, base.B2i32(C != 0), C)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+20)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 8))) = z
	D = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d+36)), 0, 2))) = h(D)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 8))) = z
	*I(p.Add(a, v(u(d))+8)) = 4
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 1))) = b(D)
	ap = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(d))+40)) = ap
	aq = Fn20690(m, c+16, d+8)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto i
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if au != 1 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 484, 4))) = 2
j:
	av = *I(p.Add(a, v(u(l0))+20))
	aw = Fn10178(m, av, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	q = 1
	if aw != 0 {
		k = q
		goto d
	}
	F = *I(p.Add(a, v(u(l0))+20))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 32, 4)))
	aA = m.T0[az].(func(*base.Module, i) i)(m, F)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA == 0 {
		goto k
	}
	G = 0
	Fn52178(m, 3954, G, G)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	k = q
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if t == W {
		goto l
	}
	aY = *I(p.Add(a, v(u(c))+16))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	w = t * 40
	x = t
m:
	X = base.I32_div_u_s(x, i(25))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aY+aZ<<2+X<<2)), 0, 4)))
	y = a0 + (w - X*1000)
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(y+16)), 0, 4)))
	Y = 1
	Z = i(u(a1) >> (uint(Y) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+12)), 0, 4))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 4))) = Z
	aa = x + Y
	if W != aa {
		w = w + 40
		x = aa
		goto m
	}
l:
	ab = *I(p.Add(a, u(c)))
	ac = 0
	*I(p.Add(a, u(c))) = ac
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	ad = i(u(a2) >> 1)
	*I(p.Add(a, v(u(c))+24)) = ad
	*I(p.Add(a, v(u(c))+20)) = ad
	if ab == ac {
		l = k
		goto c
	}
	Fn20692(m, c, ab)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	l = k
	goto c
e:
	if aG != 0 {
		k = q
		goto d
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	r = aL + -1
	*I(p.Add(a, v(u(c))+24)) = r
	aM = *I(p.Add(a, v(u(c))+16))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	K = 2
	L = 25
	N = base.I32_div_u_s(r, L)
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aM+aN<<(uint(K)%32)+N<<(uint(K)%32))), 0, 4)))
	s = aO + (r-N*L)*40
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	O = i(u(aP) >> 1)
	*I(p.Add(a, v(u(s))+12)) = O
	*I(p.Add(a, v(u(s))+8)) = O
	P = *I(p.Add(a, v(u(e))+448))
	if P == 14814388 {
		goto f
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, v(u(e))+448)) = aQ
	aR = *I(p.Add(a, v(u(e))+456))
	Q = aR + -1
	*I(p.Add(a, v(u(e))+456)) = Q
	if Q != 0 {
		goto f
	}
	*I(p.Add(a, v(u(e))+452)) = e + 448
f:
	f = *I(p.Add(a, v(u(l1))+12))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 428, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 424, 4)))
	*I(p.Add(a, v(u(f))+428)) = aS + aT
	aU = *I(p.Add(a, v(u(f))+404))
	aV = *I(p.Add(a, v(u(f))+400))
	R = aU
	S = aV
	n = g
n:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 400, 4)))
	T = aW + S
	*I(p.Add(a, v(u(f))+400)) = T
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 404, 4)))
	U = aX + R
	*I(p.Add(a, v(u(f))+404)) = U
	V = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 520, 4)))
	if V != 0 {
		R = U
		S = T
		n = V
		goto n
	}
	k = 0
	goto d
b:
	aI = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aJ = Fn20728(m, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto a
i:
	as = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	at = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	E = i(u(at) >> 1)
	*I(p.Add(a, v(u(d))+20)) = E
	*I(p.Add(a, v(u(d))+16)) = E
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto b
k:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 524, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 12, 4)))
	*I(p.Add(a, v(u(l0))+24)) = aF
	aG = Fn20694(m, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn21917(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, c, aa, t, ab, w, b, ac, e, ad, x, ae, af, y, ag, ah i
	var z, h, A, ai, C, k, aj, D, ak, al, am, an, ao, E, l, ap i
	var F, aq, ar, as, G, n, at, H, au, av, K, o, aw, L, ax, ay i
	var N, q, az, O, aA, f, d, aB, aC, P, aD, aE, aF i
	var Q, r, aG, aH, aI, R, S, s, aJ, T, aK, V, W, X, g, aL j
	var aM, Y j
	Z = m.G0
	c = Z - 16
	m.G0 = c
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = Fn16390(m, aa, 20000, c+7)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	if t != 0 {
		goto d
	}
	w = l0 + 28
	b = Fn21918(m, l1, w, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if b == 0 {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	switch e + -7 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		d = e
	case 3, 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	}
b:
	V = j(1) << (uint(base.I64_extend_i32_u(d)) % 64)
	W = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	if base.B2i32(V&W == 0) == 0 {
		goto a
	}
	X = W
	g = V
j:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if aB != 1 {
		goto k
	}
	aL = *J(p.Add(a, v(u(b))+16))
	Y = aL | g
l:
	*J(p.Add(a, v(u(b))+16)) = Y
	*J(p.Add(a, v(u(b))+24)) = X | g
d:
	m.G0 = c + 16
	return t
c:
	return 0
a:
	aC = *I(p.Add(a, v(u(l1))+4))
	P = 0
	aD = *I(p.Add(a, u(l0)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 20, 4)))
	m.T0[aE].(func(*base.Module, i, i, i, i, i, i, i))(m, l0, aC, 3126, w, P, P, l0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	goto d
i:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	if s&1024 != 0 {
		H = b
		goto m
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, 0, 14776004, 1))))
	if as != 1 {
		goto n
	}
	G = b
o:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 25, 1))))
	if at&4 == 0 {
		G = n
		goto o
	}
	H = n
m:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 17, 1))))
	if au&4 != 0 {
		goto a
	}
n:
	if s&2048 != 0 {
		L = b
		goto p
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, 0, 14776012, 1))))
	if av != 1 {
		goto q
	}
	K = b
r:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 25, 1))))
	if aw&8 == 0 {
		K = o
		goto r
	}
	L = o
p:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 17, 1))))
	if ax&8 != 0 {
		goto a
	}
q:
	if s&4096 != 0 {
		O = b
		goto s
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, 0, 14776020, 1))))
	if ay != 1 {
		goto t
	}
	N = b
u:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 25, 1))))
	if az&16 == 0 {
		N = q
		goto u
	}
	O = q
s:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 17, 1))))
	if aA&16 != 0 {
		goto a
	}
t:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 544, 8)))
	T = 2
	*J(p.Add(a, v(u(f))+544)) = aJ | T
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 552, 8)))
	*J(p.Add(a, v(u(f))+552)) = aK | T
	d = 13
	goto b
h:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 25, 1))))
	if an&32 != 0 {
		F = b
		goto v
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, 0, 14776028, 1))))
	if ao != 1 {
		goto w
	}
	E = b
x:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 25, 1))))
	if ap&32 == 0 {
		E = l
		goto x
	}
	F = l
v:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 17, 1))))
	if aq&32 != 0 {
		goto a
	}
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	Fn21919(m, b+108, c+12)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	aI = j(*U(p.Add(a, v(u(l0))+20)))
	R = j(1) << (uint(aI) % 64)
	S = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	if R&S == 0 {
		X = S
		g = R
		goto j
	}
	goto d
g:
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	r = j(1) << (uint(base.I64_extend_i32_u(e)) % 64)
	if Q&r != 0 {
		A = b
		goto y
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(e<<3)), 14775924, 1))))
	if ah != 1 {
		goto z
	}
	z = b
A:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	if aG&r == 0 {
		z = h
		goto A
	}
	A = h
y:
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 8)))
	if aH&r != 0 {
		goto a
	}
z:
	if Q&8192 != 0 {
		D = b
		goto B
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, 0, 14776028, 1))))
	if ai != 1 {
		goto C
	}
	C = b
D:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 25, 1))))
	if aj&32 == 0 {
		C = k
		goto D
	}
	D = k
B:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 17, 1))))
	if ak&32 != 0 {
		goto a
	}
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l0
	Fn21919(m, b+108, c+8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	am = *I(p.Add(a, v(u(l0))+20))
	d = am
	goto b
f:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	if af != 0 {
		goto a
	}
	y = 8
	ag = *I(p.Add(a, v(u(b))+100))
	if ag != 0 {
		d = y
		goto b
	}
	*I(p.Add(a, v(u(b))+100)) = l0
	d = y
	goto b
e:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	if ad != 0 {
		goto a
	}
	x = 7
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	if ae != 0 {
		d = x
		goto b
	}
	*I(p.Add(a, v(u(b))+104)) = l0
	d = x
	goto b
k:
	aM = *J(p.Add(a, v(u(b))+16))
	Y = aM & (g ^ -1)
	goto l
}
func Fn22134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, aC, f, F, G, H, K, l, L, n, o, N, O, aD, P, aE i
	var Q, R, S, aF, T, U, q, V, aG, r, W, X, Y, aH, c, s i
	var aI, aJ, aK, aL, t, Z, aa, ab, aM, aN, w, g, x, aO, aP, aQ i
	var aR, ac, aS, aT, aU, aV, aW, ad, y, ae, aX, af, aY, aZ, ag, a0 i
	var ah, a1, ai, aj, ak, a2, al, am, h, z, an, a3, ao, ap, aq, k i
	var ar, as, a4, a5, at, au, av, aw, ax, A, ay, C, D, az, aA, d i
	var aB, a6, e i
	var a7, a8, a9, ba j
	E = 0
	aC = m.G0
	f = aC - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4))) = E
	F = *I(p.Add(a, v(u(l0))+260))
	G = 1
	if u(G) < u(F) {
		goto f
	}
	H = G
g:
	K = 0
	l = E
	L = l0
	n = K
	o = K
h:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 78, 1))))
	if aD != 1 {
		R = n
		goto d
	}
	if n&1 == 0 {
		goto i
	}
	P = 0
	Fn52178(m, 1495, P, P)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
c:
	e = 1
b:
	m.G0 = f + 16
	return e
f:
	H = F
	goto g
e:
	e = 0
	goto b
j:
	X = *I(p.Add(a, v(u(l0))+32))
	Y = X * 20
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 1))))
	if aH != 0 {
		goto k
	}
	c = 16
l:
	s = Fn28304(m, c*(r+1))
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if s != 0 {
		goto m
	}
	aJ = *I(p.Add(a, v(u(l0))+268))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = aJ * c
	Fn52178(m, 1037, 1024, f)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	e = 1
	goto b
d:
	S = *I(p.Add(a, v(u(O))+12))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	if aF == 0 {
		r = l
		goto n
	}
	T = l
	U = S
o:
	q = T + 1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	if aG != 0 {
		T = q
		U = V
		goto o
	}
	*I(p.Add(a, v(u(l0))+268)) = q
	r = q
n:
	W = o + 1
	if W != H {
		l = r
		L = N
		n = R
		o = W
		goto h
	}
	goto j
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4))) = o
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 307, 1))) = b(Q)
	R = Q
	goto d
a:
	return 0
m:
	*I(p.Add(a, v(u(l0))+168)) = s
	aL = i(*B(p.Add(a, v(u(l0))+308)))
	if aL != 1 {
		goto p
	}
	t = 0
	Z = s
	aa = l0
q:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 12, 4)))
	w = aN
	g = Z
r:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if x == 0 {
		goto s
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	aP = Fn22132(m, l0, l1, x, t)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto c
	}
	if c == 0 {
		goto t
	}
	base.MemoryCopy(m, g, aO, c)
t:
	aR = *I(p.Add(a, u(w)))
	w = aR
	g = g + Y
	goto r
k:
	c = Y
	goto l
p:
	ai = *I(p.Add(a, v(u(l0))+260))
	aj = 1
	if u(aj) < u(ai) {
		goto u
	}
	ak = aj
v:
	a2 = *I(p.Add(a, v(u(l0))+120))
	a7 = j(*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 107, 1))))
	al = 0
	am = l0
	h = al
	z = al
w:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 12, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	if ap == 0 {
		aw = h
		goto x
	}
	aq = ao
	k = h << 4
	ar = h
	as = ap
y:
	a4 = *I(p.Add(a, v(u(l0))+168))
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a4+k)), 0, 8))) = a8 | a7<<63
	a5 = *I(p.Add(a, v(u(l0))+168))
	*I(p.Add(a, base.MemoryEA(m, v(u(a5+k+8)), 0, 4))) = z
	at = ar + 1
	au = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	if av != 0 {
		aq = au
		k = k + 16
		ar = at
		as = av
		goto y
	}
	aw = at
x:
	ax = z + 1
	if ax != ak {
		am = an
		h = aw
		z = ax
		goto w
	}
	A = 0
	ay = *I(p.Add(a, v(u(l0))+168))
	C = *I(p.Add(a, v(u(l0))+268))
	D = ay + C<<4
	if C != 0 {
		goto z
	}
	az = A
A:
	Fn22136(m, ay, D, az, 1)
	a = m.M
	aA = *I(p.Add(a, v(u(l0))+168))
	if aA == D {
		e = A
		goto b
	}
	d = aA + 16
B:
	if d == D {
		e = A
		goto b
	}
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(d+-16)), 0, 8)))
	if a9 != ba {
		d = d + 16
		goto B
	}
	aB = 0
	Fn52178(m, 1495, aB, aB)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto c
C:
	aT = *I(p.Add(a, v(u(l0))+168))
	aU = *I(p.Add(a, v(u(l0))+268))
	Fn9451(m, aT, aU, c, 13254)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *I(p.Add(a, v(u(l0))+268))
	if u(aW) < 2 {
		goto e
	}
	ad = X * 20
	y = 0
	ae = 1
D:
	aX = *I(p.Add(a, v(u(l0))+168))
	af = aX + y
	aY = Fn22133(m, af, af+ad)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if 0 <= aY {
		goto E
	}
	ag = ae + 1
	a0 = *I(p.Add(a, v(u(l0))+268))
	if u(a0) <= u(ag) {
		goto e
	}
	y = y + ad
	ae = ag
	goto D
s:
	ac = t + 1
	aS = *I(p.Add(a, v(u(l0))+260))
	if u(ac) < u(aS) {
		t = ac
		Z = g
		aa = ab
		goto q
	}
	goto C
E:
	ah = 0
	Fn52178(m, 1495, ah, ah)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto c
u:
	ak = ai
	goto v
z:
	az = 62 - base.I32_clz(C)<<1
	goto A
}
func Fn22278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, g, am, e, O, an, h, ao, P, Q, q, r, ap, E, x, R i
	var aq, G, H, ar, K, T, as, U, at, V, au, W, X, s, c, av i
	var d, t, aw, ax, ay, az, aA, y, aB, w, aC, z, aD, aE, aF, aG i
	var aH, aI, aJ, Y, aK, aL, aM, aN, Z, aa, ab, aO, aP, aQ, aR, aS i
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, l, a5, n, A i
	var ac, ad, L, a6, ae, C, af, a7, N, a8, ag, a9, ah, ai i
	var ba, o, bb, bc, bd, be, aj, bf, bg, bh j
	var ak, al f
	_ = aH
	D = m.G0
	g = Fn12247(m, l1, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e != 0 {
		goto j
	}
	s = 0
b:
	c = Fn52206(m, 88, 1040)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto k
	}
	if c == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = g
	*I(p.Add(a, u(c))) = 0
	d = c + 8
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if aw < 0 {
		goto m
	}
	ba = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = ba
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(t+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = ax
n:
	y = c + 24
	o = 0
	aB = m.G0
	w = aB - 16
	m.G0 = w
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = o
	aC = m.G1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aC+384)), 0, 4)))
	if z != 0 {
		goto o
	}
p:
	aE = Fn9091(m, w, 0)
	a = m.M
	if aE != 0 {
		goto p
	}
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	be = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	aj = bd*1000000 + be
q:
	aF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 56, 1))) = b(aF)
	*J(p.Add(a, v(u(y))+24)) = aj
	m.G0 = w + 16
r:
	ak = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	aN = *I(p.Add(a, v(u(l1))+20))
	al = base.F32_convert_i32_u(aN + 1)
	if e == 0 {
		goto s
	}
	if base.F32_lt(base.F32_mul(ak, base.F32_convert_i32_u(e)), al) == 0 {
		n = e
		A = s
		goto c
	}
s:
	Z = e<<1 | (base.B2i32(u(e) < 3) | base.B2i32(e&(e+-1) != 0))
	aa = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(al, ak)))
	if u(aa) < u(Z) {
		goto t
	}
	ab = aa
u:
	Fn22319(m, l1, ab)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto v
	}
	l = *I(p.Add(a, v(u(l1))+4))
	if l&(l+-1) != 0 {
		goto w
	}
	n = l
	A = (l + -1) & g
c:
	ac = *I(p.Add(a, u(l1)))
	ad = ac + A<<2
	L = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if L != 0 {
		goto x
	}
	a6 = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = a6
	*I(p.Add(a, v(u(l1))+12)) = c
	*I(p.Add(a, u(ad))) = l1 + 12
	ae = *I(p.Add(a, u(c)))
	if ae == 0 {
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	af = n + -1
	if n&af != 0 {
		goto y
	}
	N = C & af
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(ac+N<<2)), 0, 4))) = c
e:
	ag = 1
	a9 = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = a9 + ag
	ah = ag
	ai = c
z:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(ah)
	*I(p.Add(a, u(l0))) = ai
	return
a:
	return
j:
	O = base.I32_popcnt(e)
	if 1 < u(O) {
		goto A
	}
	h = (e + -1) & g
g:
	ao = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(ao+h<<2)), 0, 4)))
	if P == 0 {
		s = h
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if Q == 0 {
		s = h
		goto b
	}
	q = Q
B:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if r == g {
		goto C
	}
	if 1 < u(O) {
		goto D
	}
	E = r & (e + -1)
h:
	if E != h {
		s = h
		goto b
	}
E:
	X = *I(p.Add(a, u(q)))
	if X != 0 {
		q = X
		goto B
	}
	s = h
	goto b
A:
	if u(g) < u(e) {
		h = g
		goto g
	}
	an = base.I32_rem_u_s(g, e)
	h = an
	goto g
C:
	x = q + 8
	R = 0
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if G < R {
		goto F
	}
	H = G
G:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if K < 0 {
		goto H
	}
	T = K
I:
	if H != T {
		W = R
		goto J
	}
	as = *I(p.Add(a, u(x)))
	if G < 0 {
		goto K
	}
	U = x
L:
	at = *I(p.Add(a, u(l2)))
	if K < 0 {
		goto M
	}
	V = l2
N:
	au = Fn9463(m, U, V, H)
	a = m.M
	W = base.B2i32(au == 0)
J:
	if W == 0 {
		goto E
	}
	ah = 0
	ai = q
	goto z
D:
	if u(r) < u(e) {
		E = r
		goto h
	}
	ap = base.I32_rem_u_s(r, e)
	E = ap
	goto h
F:
	H = aq
	goto G
H:
	T = ar
	goto I
K:
	U = as
	goto L
M:
	V = at
	goto N
d:
	aM = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = D
	Fn9058(m, c)
	a = m.M
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto a
l:
	Y = Fn9036(m, 4)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = 9706628
	Fn9040(m, Y, 9706744, 3542)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto a
O:
	aG = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	if aG == 0 {
		goto P
	}
	m.ExcPending = 1
	goto d
m:
	ay = *I(p.Add(a, u(t)))
	az = *I(p.Add(a, v(u(t))+4))
	Fn7948(m, d, ay, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto O
	}
	goto n
o:
	aD = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 6326, 1))) = b(aD)
	bb = *J(p.Add(a, v(u(z))+v(k[3])))
	bc = *J(p.Add(a, v(u(z))+v(k[4])))
	aj = bb*1000000 + bc
	goto q
P:
	m.G0 = D
	aH = Fn9042(m, i(bf))
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto d
	}
	Fn9043(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto d
	}
	goto r
i:
	goto a
v:
	aP = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = D
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 71, 1))))
	if -1 < aQ {
		goto Q
	}
	aR = *I(p.Add(a, v(u(d))+60))
	aS = *I(p.Add(a, v(u(d))+68))
	Fn9018(m, aR, aS&2147483647)
	a = m.M
Q:
	aT = i(*S(p.Add(a, v(u(d))+59)))
	if -1 < aT {
		goto R
	}
	aU = *I(p.Add(a, v(u(d))+48))
	aV = *I(p.Add(a, v(u(d))+56))
	Fn9018(m, aU, aV&2147483647)
	a = m.M
R:
	aW = i(*S(p.Add(a, v(u(d))+39)))
	if -1 < aW {
		goto S
	}
	aX = *I(p.Add(a, v(u(d))+28))
	aY = *I(p.Add(a, v(u(d))+36))
	Fn9018(m, aX, aY&2147483647)
	a = m.M
S:
	aZ = i(*S(p.Add(a, v(u(d))+27)))
	if -1 < aZ {
		goto T
	}
	a0 = *I(p.Add(a, v(u(d))+16))
	a1 = *I(p.Add(a, v(u(d))+24))
	Fn9018(m, a0, a1&2147483647)
	a = m.M
T:
	a2 = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < a2 {
		goto U
	}
	a3 = *I(p.Add(a, u(d)))
	a4 = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, a3, a4&2147483647)
	a = m.M
U:
	Fn9058(m, c)
	a = m.M
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto a
t:
	ab = Z
	goto u
w:
	if !(u(l) <= u(g)) {
		n = l
		A = g
		goto c
	}
	a5 = base.I32_rem_u_s(g, l)
	n = l
	A = a5
	goto c
x:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = a8
	*I(p.Add(a, u(L))) = c
	goto e
y:
	if u(C) < u(n) {
		N = C
		goto f
	}
	a7 = base.I32_rem_u_s(C, n)
	N = a7
	goto f
}
func Fn22560(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, c, e, C, D, E, F, G, J, d, K, L, N, O, P, Q i
	var R, T, U, V, W, X, Y, l, Z, aa, ab, ac, g, h, ad, ae i
	var af, ag, ah, ai, aj, ak, al, am, f, n, an, ao, ap, aq, ar, as i
	var at, au, o, q, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG i
	var aH, aI, aJ, r, aK, aL, aM, aN, aO, aP, aQ, s, t, aR, aS, aT i
	var w, aU, aV, aW, aX, x, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 i
	var a8, a9, ba, y, bb, bc, z, bd i
	var be j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = O, V, X, ab, al, ap, at, aI, aM, aO, a0, a2, a7
	A = m.G0
	c = A - 160
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 376, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		d = e
		goto h
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 224, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 156, 4)))
	d = J
h:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 1))))
	if K&16 == 0 {
		goto i
	}
	L = *I(p.Add(a, v(u(d))+12))
	if L == 0 {
		goto e
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if N == 0 {
		goto e
	}
	O = Fn28764(m, l0, 878768, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	m.G0 = c + 160
	return
a:
	return
i:
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 14, 2))))
	Z = *I(p.Add(a, v(u(d))+12))
	if Z == 0 {
		g = l2
		h = l
		goto f
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if aa == 0 {
		goto j
	}
	ab = Fn28764(m, l0, 878768, 4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
e:
	Q = *I(p.Add(a, u(d)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 168, 4)))
	T = m.T0[R].(func(*base.Module, i) i)(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 255 {
		goto k
	}
	V = Fn28764(m, l0, 369565, 26)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
k:
	X = Fn28764(m, l0, 369960, 22)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
f:
	ad = *I(p.Add(a, u(d)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 84, 4)))
	af = m.T0[ae].(func(*base.Module, i) i)(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto g
	}
	ah = *I(p.Add(a, u(d)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 308, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 15060140 {
		goto g
	}
	al = Fn28764(m, l0, 40081, 2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	f = g
	n = h
l:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(i(u(an)>>4))), 10270600, 1))))
	ap = Fn9813(m, l0, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = i(*B(p.Add(a, u(f))))
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(ar&15+i(k[5]))), 0, 1))))
	at = Fn9813(m, l0, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	o = n + -1
	if o != 0 {
		f = f + 1
		n = o
		goto l
	}
	goto c
j:
	g = l2 + 1
	h = l + -1
	goto f
g:
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(q)
	*I(p.Add(a, v(u(c))+24)) = 128
	*I(p.Add(a, v(u(c))+16)) = q
	av = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = av
	*I(p.Add(a, v(u(c))+12)) = c + 29
	aw = *I(p.Add(a, u(d)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 84, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aA = i(*H(p.Add(a, v(u(l1))+12)))
	aB = *I(p.Add(a, u(d)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 272, 4)))
	m.T0[aC].(func(*base.Module, i, i, i))(m, d, g, aA)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aE = *I(p.Add(a, u(d)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 168, 4)))
	aG = m.T0[aF].(func(*base.Module, i) i)(m, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG != 16 {
		goto m
	}
	aI = Fn10631(m, d, c+12, 1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
n:
	a4 = *I(p.Add(a, v(u(c))+12))
	a5 = *I(p.Add(a, v(u(c))+16))
	a6 = *I(p.Add(a, v(u(c))+20))
	a7 = Fn28767(m, l0, a4, a5, a6)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
d:
	bc = i(*B(p.Add(a, v(u(c))+28)))
	if bc != 1 {
		goto c
	}
	z = 0
	*I(p.Add(a, v(u(c))+24)) = z
	*B(p.Add(a, v(u(c))+28)) = b(z)
	bd = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, bd)
	a = m.M
	goto c
b:
	a9 = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if ba != 1 {
		goto o
	}
	y = 0
	*I(p.Add(a, v(u(c))+24)) = y
	*B(p.Add(a, v(u(c))+28)) = b(y)
	bb = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, bb)
	a = m.M
o:
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto a
m:
	r = c + 12
	aK = *I(p.Add(a, u(d)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 76, 4)))
	aM = m.T0[aL].(func(*base.Module, i, i, i) i)(m, d, r, r)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if ay != 0 {
		goto n
	}
	aO = Fn9813(m, l0, 39)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	aQ = *I(p.Add(a, v(u(c))+16))
	s = 1
	t = aQ<<(uint(s)%32) | s
	aR = m.G1
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR+384)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 12, 4)))
	w = Fn19311(m, aT, t)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	aV = *I(p.Add(a, v(u(c))+20))
	aW = *I(p.Add(a, v(u(c))+12))
	aX = *I(p.Add(a, v(u(c))+16))
	x = Fn52010(m, aV, w, t, aW, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if x == -1 {
		goto d
	}
	aZ = *I(p.Add(a, v(u(c))+20))
	a0 = Fn28767(m, l0, w, x, aZ)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	a2 = Fn9813(m, l0, 39)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn22876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, c, q, ac, w, ad, ae, g, af, ag, x, d, y, h, f, H i
	var e, k, l, K, ah, r, ai, aj, L, z, ak, al, N, O, s, am i
	var an, P, Q, ao, R, ap, n, aq, A, ar, as, at, au, S, av, aw i
	var ax, ay, T, az, aA, aB, U, C, D, V, E, aC, F, W, X, o i
	var aD, aE, aF, aG, t, Y, G, Z, aa i
	var aH, aI, aJ, aK j
	_ = ar
	ab = m.G0
	c = ab - 448
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	w = *I(p.Add(a, v(u(q))+4))
	if u(ac-w) < 16 {
		goto g
	}
	*I(p.Add(a, v(u(q))+4)) = w + 16
	g = w
h:
	if g == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = 17
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	x = 0
	d = x
	y = ag + 12
	h = x
	f = x
d:
	H = y
	e = 0
i:
	k = h + e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if l != 0 {
		goto j
	}
	if k == d {
		goto k
	}
	K = 62 - base.I32_clz((h-d+e)>>2)<<1
l:
	Fn22877(m, d, k, K, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	r = d
m:
	if k != r {
		goto n
	}
	ai = *I(p.Add(a, v(u(l0))+8))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	if L == 0 {
		goto o
	}
	z = L
p:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	al = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 1))) = b(al)
	N = *I(p.Add(a, u(z)))
	if N != 0 {
		z = N
		goto p
	}
o:
	O = 0
	*B(p.Add(a, v(u(l0))+5)) = b(O)
	if d == O {
		goto c
	}
	Fn9018(m, d, f-d)
	a = m.M
c:
	m.G0 = c + 448
	return base.B2i32(g == 0)
g:
	ad = Fn52150(m, q, 16)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		g = ad
		goto h
	}
q:
	return 0
r:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto r
f:
	Y = t + C + e
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = U
	G = t - V<<2 + C + e
	if D == 0 {
		goto s
	}
	base.MemoryCopy(m, G, d, D)
s:
	Z = t + o<<2
	aa = Y + 4
	if d == 0 {
		d = G
		y = l
		h = aa
		f = Z
		goto d
	}
	Fn9018(m, d, F)
	a = m.M
	d = G
	y = l
	h = aa
	f = Z
	goto d
a:
	aG = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if d == 0 {
		goto t
	}
	Fn9018(m, d, f-d)
	a = m.M
t:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto q
u:
	C = h - d
	D = C + e
	V = D >> 2
	E = V + 1
	if u(E) < 1073741824 {
		goto v
	}
	Fn22879(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto e
j:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	if u(f) <= u(k) {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = U
	H = l
	e = e + 4
	goto i
k:
	K = 0
	goto l
n:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 1))))
	if am != 1 {
		goto b
	}
	an = *I(p.Add(a, u(s)))
	P = 46
	Q = Fn9470(m, an, P)
	a = m.M
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if ao == P {
		goto x
	}
	R = 0
y:
	if R != 0 {
		goto b
	}
	aH = *J(p.Add(a, u(s)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = aH
	aI = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+8)) = aI
	Fn22977(m, c+40, c+8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+28)) = 10272632
	*I(p.Add(a, v(u(c))+24)) = 13497
	n = Fn9012(m, 16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = s
	*I(p.Add(a, v(u(n))+8)) = g
	*I(p.Add(a, v(u(n))+4)) = l2
	*I(p.Add(a, u(n))) = l1
	*I(p.Add(a, v(u(c))+16)) = n
	A = 0
	ar = Fn22968(m, c+40, l1, c+16, 1, A, A, A)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto z
	}
	ay = *I(p.Add(a, v(u(c))+28))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	if T == 0 {
		goto b
	}
	az = *I(p.Add(a, v(u(c))+16))
	m.T0[T].(func(*base.Module, i))(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto A
	}
b:
	r = r + 4
	goto m
x:
	R = Q
	goto y
z:
	at = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	if S == 0 {
		goto B
	}
	av = *I(p.Add(a, v(u(c))+16))
	m.T0[S].(func(*base.Module, i))(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto C
	}
B:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto a
C:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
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
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	goto u
v:
	F = f - d
	W = F >> 1
	if u(E) < u(W) {
		goto D
	}
	X = E
E:
	if u(F) < 2147483644 {
		goto F
	}
	o = 1073741823
G:
	if o == 0 {
		t = 0
		goto f
	}
	if u(o) < 1073741824 {
		goto H
	}
	Fn9770(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto e
D:
	X = W
	goto E
F:
	o = X
	goto G
H:
	aE = Fn9012(m, o<<2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	t = aE
	goto f
}
func Fn23749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ab, c, s, ac, ad, ae, t, af, ag, ah, ai, aj, ak, al, am, an i
	var w, x, y, z, A, ao, ap, C, aq, ar, as, at, d, au, av, aw i
	var ax, ay, e, az, f, aA, aB, aC, D, aD, aE, E, g, F, G, aF i
	var q, n, K, L, N, aG, aH, aI, aJ, O, aK, aL, aM, aN, aO, aP i
	var aQ, k, aR, aS, aT, P, aU, aV, Q, l, R, T, aW, r, o, V i
	var W, X, aX, aY, aZ, a0, a1, a2, Y, a3, a4, Z, a5, a6, a7, a8 i
	var a9, aa, ba, bb, bc, bd, be, bf, bg i
	var bh, bi, bj, bk j
	ab = m.G0
	c = ab - 448
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 0
	ac = Fn46957(m, s, l2, l3, c+20)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = -2
	ae = 1
	*B(p.Add(a, u(l0))) = b(ae)
b:
	m.G0 = c + 448
	return
c:
	t = *I(p.Add(a, v(u(c))+20))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 184, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, t)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 80413 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 1
	aj = 0
	*B(p.Add(a, u(l0))) = b(aj)
	goto b
a:
	return
d:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 100, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	y = 1
	z = an + x>>(uint(y)%32)
	A = *I(p.Add(a, u(w)))
	if x&y == 0 {
		C = A
		goto e
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+A)), 0, 4)))
	C = ap
e:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	d = m.T0[C].(func(*base.Module, i, i, i) i)(m, z, ar, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if !(u(d) < 2) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
		av = 0
		*B(p.Add(a, u(l0))) = b(av)
		goto b
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1500, 4)))
	ax = Fn23148(m, l1, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = base.I64_extend_i32_u(d)<<32 | 1
		goto b
	}
	e = Fn11138(m, c+8, 9359917)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 440, 8))) = 0
	base.MemoryFill(m, c+24, i(0), i(413))
	f = c + 44
	aA = 3
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if aC < 0 {
		goto f
	}
	D = l2
g:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if aE < 0 {
		goto h
	}
	E = e
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6, 1))) = b(aA)
	g = 0
j:
	F = f + g
	if g == 192 {
		goto k
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(F+7)), 0, 1))) = b(G)
	if G != 0 {
		g = g + 1
		goto j
	}
l:
	*H(p.Add(a, v(u(f))+2)) = h(g)
	q = 0
	n = g + 8
m:
	K = f + n
	if q == 192 {
		goto n
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+q)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(L)
	N = 1
	if L != 0 {
		q = q + N
		n = n + N
		goto m
	}
o:
	aH = n + -5
	*H(p.Add(a, u(f))) = h(aH)
	aI = i(*H(p.Add(a, v(u(f))+2)))
	aJ = n - aI + -8
	*H(p.Add(a, v(u(f))+4)) = h(aJ)
	*I(p.Add(a, v(u(c))+444)) = 86
	*I(p.Add(a, v(u(c))+440)) = 338345
	*I(p.Add(a, v(u(c))+40)) = 0
	*J(p.Add(a, v(u(c))+24)) = 4294967296
	O = l1 + 776
	bh = j(*U(p.Add(a, v(u(l1))+1500)))
	aK = Fn15017(m, O, c+24, bh)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto p
	}
	aP = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < aP {
		goto q
	}
	aQ = *I(p.Add(a, u(e)))
	Fn9058(m, aQ)
	a = m.M
q:
	if aK == 0 {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = base.I64_extend_i32_u(d)<<32 | 1
	goto b
p:
	aM = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aN {
		goto s
	}
	aO = *I(p.Add(a, u(e)))
	Fn9058(m, aO)
	a = m.M
s:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto a
f:
	D = aB
	goto g
h:
	E = aD
	goto i
k:
	aF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F+7)), 0, 1))) = b(aF)
	goto l
n:
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(aG)
	goto o
r:
	*J(p.Add(a, v(u(c))+440)) = 0
	base.MemoryFill(m, c+24, i(0), i(413))
	k = c + 44
	aR = 4
	aS = *I(p.Add(a, u(l2)))
	aT = i(*S(p.Add(a, v(u(l2))+11)))
	if aT < 0 {
		goto t
	}
	P = l2
u:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if aV < 0 {
		goto v
	}
	Q = l3
w:
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 6, 1))) = b(aR)
	l = 0
x:
	R = k + l
	if l == 192 {
		goto y
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(P+l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(R+7)), 0, 1))) = b(T)
	if T != 0 {
		l = l + 1
		goto x
	}
z:
	*H(p.Add(a, v(u(k))+2)) = h(l)
	r = 0
	o = l + 8
A:
	V = k + o
	if r == 192 {
		goto B
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+r)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(W)
	X = 1
	if W != 0 {
		r = r + X
		o = o + X
		goto A
	}
C:
	aY = o + -5
	*H(p.Add(a, u(k))) = h(aY)
	aZ = i(*H(p.Add(a, v(u(k))+2)))
	a0 = o - aZ + -8
	*H(p.Add(a, v(u(k))+4)) = h(a0)
	*I(p.Add(a, v(u(c))+444)) = 86
	*I(p.Add(a, v(u(c))+440)) = 338345
	*I(p.Add(a, v(u(c))+40)) = 0
	*J(p.Add(a, v(u(c))+24)) = 4294967306
	bj = j(*U(p.Add(a, v(u(l1))+1500)))
	a1 = Fn15017(m, O, c+24, bj)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		goto D
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = base.I64_extend_i32_u(d)<<32 | 1
	goto b
t:
	P = aS
	goto u
v:
	Q = aU
	goto w
y:
	aW = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(R+7)), 0, 1))) = b(aW)
	goto z
B:
	aX = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(aX)
	goto C
D:
	*I(p.Add(a, v(u(c))+24)) = 0
	Y = *I(p.Add(a, v(u(c))+20))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3+-48)), 0, 4)))
	Z = Y + a4
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 12, 4)))
	bk = m.T0[a6].(func(*base.Module, i) j)(m, Z)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn46956(m, s, bk, c+24)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = base.I64_extend_i32_u(d)<<32 | 1
		goto b
	}
	aa = *I(p.Add(a, v(u(c))+24))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 188, 4)))
	m.T0[bb].(func(*base.Module, i))(m, aa)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *I(p.Add(a, v(u(c))+24))
	be = Fn46964(m, s, bd)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = base.I64_extend_i32_u(d)<<32 | 1
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
	bg = 0
	*B(p.Add(a, u(l0))) = b(bg)
	goto b
}
func Fn25250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64) {
	a := m.M
	var o, b, q, r, s, t, w, k, l, h, d, x, y, z, A, B i
	var C, D, E, F, G, H, K, L, c, N, O, P, Q, R, S, T i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, g, ag, ah, ai i
	var aj, ak, e, al, am, an, ao, ap, aq, ar, as, f, at, au, av, aw i
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM i
	var aN, n i
	var aO, aP j
	_, _, _ = t, H, ai
	o = m.G0
	b = o - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	*J(p.Add(a, v(u(b))+20)) = 0
	q = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+380)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(b))+16)) = s
	t = Fn25243(m, l0, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(b))+24))
	if k == 0 {
		goto g
	}
	l = *I(p.Add(a, v(u(b))+20))
	h = l
h:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, v(u(b))+12)) = d
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 116, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 2 {
		goto e
	}
	B = *I(p.Add(a, u(d)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 672, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 43 {
		goto e
	}
	F = *I(p.Add(a, u(d)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 668, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = c
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 4)))
	switch N {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	Fn25253(m, l2, b+12)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
b:
	n = h + 4
	if n != l+k<<2 {
		h = n
		goto h
	}
g:
	m.G0 = b + 32
	return
a:
	return
e:
	if l4 == 0 {
		goto c
	}
	aF = *I(p.Add(a, u(d)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 188, 4)))
	aO = m.T0[aG].(func(*base.Module, i) j)(m, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if l5 == -2 {
		goto c
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(aI)), 48, 8)))
	if aO&(aP^-1) == 0 {
		goto c
	}
	aJ = *I(p.Add(a, u(l1)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 4)))
	if aK != l5 {
		goto k
	}
	*I(p.Add(a, v(u(b))+4)) = l5
	*I(p.Add(a, u(b))) = d
	Fn25251(m, l4, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
i:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 116, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 2 {
		goto f
	}
	U = *I(p.Add(a, u(c)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 672, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 43 {
		goto f
	}
	Y = *I(p.Add(a, u(c)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 116, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 2 {
		f = c
		goto d
	}
	ac = *I(p.Add(a, u(c)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 672, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 43 {
		f = c
		goto d
	}
	g = c
l:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 668, 4)))
	ai = m.T0[ah].(func(*base.Module, i) i)(m, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 116, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 116, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 2 {
		f = e
		goto d
	}
	ap = *I(p.Add(a, u(e)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 672, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 43 {
		g = e
		goto l
	}
	f = e
d:
	if l4 == 0 {
		goto m
	}
	*I(p.Add(a, u(b))) = f
	at = *I(p.Add(a, v(u(d))+172))
	*I(p.Add(a, v(u(b))+4)) = at
	Fn25251(m, l4, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
j:
	*I(p.Add(a, u(b))) = c
	O = *I(p.Add(a, v(u(d))+172))
	*I(p.Add(a, v(u(b))+4)) = O
	Fn25251(m, l3, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
f:
	if l4 == 0 {
		goto n
	}
	if l5 != -2 {
		goto o
	}
	*I(p.Add(a, u(b))) = c
	ax = *I(p.Add(a, v(u(d))+172))
	*I(p.Add(a, v(u(b))+4)) = ax
	Fn25251(m, l4, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
m:
	*I(p.Add(a, u(b))) = f
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4)))
	*I(p.Add(a, v(u(b))+4)) = av
	Fn25251(m, l3, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
n:
	Fn25253(m, l2, b+8)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
o:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	if aA != l5 {
		goto p
	}
	*I(p.Add(a, v(u(b))+4)) = l5
	*I(p.Add(a, u(b))) = c
	Fn25251(m, l4, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
p:
	Fn25252(m, c, l4, l1, l6, l5)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
c:
	Fn25253(m, l2, b+12)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
k:
	Fn25252(m, d, l4, l1, l6, l5)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25574(m *base.Module) {
	a := m.M
	var r, b, G, ai, H, s, c, J, aj, K, t, d, L, ak, N, w i
	var e, O, al, P, x, f, Q, am, R, y, g, S, an, T, z, h i
	var U, ao, V, A, j, W, ap, X, B, k, Y, aq, Z, C, l, aa i
	var ar, ab, D, n, ac, as, ad, E, o, ae, at, af, F, q, ag, au i
	var ah i
	base.MemoryFill(m, i(17903616), i(0), i(1024))
	r = 0
	b = 17903616
	for {
		G = 48
		if r&G != G {
		} else {
			ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			*I(p.Add(a, u(b))) = ai | 255
		}
		H = r + 1
		if H != 256 {
			r = H
			b = b + 4
			continue
		}
		break
		break
	}
	s = 0
	c = 17903616
	for {
		J = 18
		if s&J != J {
		} else {
			aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			*I(p.Add(a, u(c))) = aj | 255
		}
		K = s + 1
		if K != 256 {
			s = K
			c = c + 4
			continue
		}
		break
		break
	}
	t = 0
	d = 17903616
	for {
		L = 96
		if t&L != L {
		} else {
			ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			*I(p.Add(a, u(d))) = ak | 255
		}
		N = t + 1
		if N != 256 {
			t = N
			d = d + 4
			continue
		}
		break
		break
	}
	w = 0
	e = 17903616
	for {
		O = 66
		if w&O != O {
		} else {
			al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			*I(p.Add(a, u(e))) = al | 255
		}
		P = w + 1
		if P != 256 {
			w = P
			e = e + 4
			continue
		}
		break
		break
	}
	x = 0
	f = 17903616
	for {
		Q = 144
		if x&Q != Q {
		} else {
			am = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			*I(p.Add(a, u(f))) = am | 240
		}
		R = x + 1
		if R != 256 {
			x = R
			f = f + 4
			continue
		}
		break
		break
	}
	y = 0
	g = 17903616
	for {
		S = 24
		if y&S != S {
		} else {
			an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
			*I(p.Add(a, u(g))) = an | 240
		}
		T = y + 1
		if T != 256 {
			y = T
			g = g + 4
			continue
		}
		break
		break
	}
	z = 0
	h = 17903616
	for {
		U = 192
		if z&U != U {
		} else {
			ao = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			*I(p.Add(a, u(h))) = ao | 240
		}
		V = z + 1
		if V != 256 {
			z = V
			h = h + 4
			continue
		}
		break
		break
	}
	A = 0
	j = 17903616
	for {
		W = 72
		if A&W != W {
		} else {
			ap = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
			*I(p.Add(a, u(j))) = ap | 240
		}
		X = A + 1
		if X != 256 {
			A = X
			j = j + 4
			continue
		}
		break
		break
	}
	B = 0
	k = 17903616
	for {
		Y = 33
		if B&Y != Y {
		} else {
			aq = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			*I(p.Add(a, u(k))) = aq | 204
		}
		Z = B + 1
		if Z != 256 {
			B = Z
			k = k + 4
			continue
		}
		break
		break
	}
	C = 0
	l = 17903616
	for {
		aa = 36
		if C&aa != aa {
		} else {
			ar = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
			*I(p.Add(a, u(l))) = ar | 204
		}
		ab = C + 1
		if ab != 256 {
			C = ab
			l = l + 4
			continue
		}
		break
		break
	}
	D = 0
	n = 17903616
	for {
		ac = 129
		if D&ac != ac {
		} else {
			as = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
			*I(p.Add(a, u(n))) = as | 192
		}
		ad = D + 1
		if ad != 256 {
			D = ad
			n = n + 4
			continue
		}
		break
		break
	}
	E = 0
	o = 17903616
	for {
		ae = 132
		if E&ae != ae {
		} else {
			at = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
			*I(p.Add(a, u(o))) = at | 192
		}
		af = E + 1
		if af != 256 {
			E = af
			o = o + 4
			continue
		}
		break
		break
	}
	F = 0
	q = 17903616
	for {
		ag = 130
		if F&ag != ag {
		} else {
			au = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
			*I(p.Add(a, u(q))) = au | 12
		}
		ah = F + 1
		if ah != 256 {
			F = ah
			q = q + 4
			continue
		}
		break
		break
	}
	return
}
func Fn26458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, ay, c, E, F, az, G, H, K, aA, aB, aC, L, N, aD, O i
	var aE, aF, aG, P, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, Q i
	var aS, s, R, S, aT, aU, T, t, aV, aW, aX, U, W, X, Y, aY i
	var w, Z, aa, aZ, a0, ab, x, a1, a2, a3, ac, ad, ae, af, a4, ag i
	var ah, a5, y, z, d, e, a6, q, a7, a8, ai, aj, ak, al, a9, ba i
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq i
	var br, bs, bt, bu, g, am, bv, an, A, l, bw, bx, by, bz, bA, bB i
	var bC, ao, h, ap, bD, aq, C, n, bE, bF, bG, bH, bI, bJ, bK, ar i
	var as, at, f, bL, bM, au, bN, bO, D, bP, bQ, bR, bS, bT, av, bU i
	var bV i
	var o, bW, aw, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 j
	var ca, ax, cb j
	_, _, _, _, _, _, _, _, _, _, _, _ = aP, a9, ba, bz, bA, bB, bH, bI, bJ, bR, bU, bX
	r = 0
	ay = m.G0
	c = ay - 880
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 668, 4))) = 193
	*I(p.Add(a, v(u(c))+664)) = c + 672
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c+580)), 0, 8))) = o
	*B(p.Add(a, base.MemoryEA(m, v(u(c+588)), 0, 1))) = b(r)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+599)), 0, 8))) = o
	E = c + 616
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = o
	F = 1
	*B(p.Add(a, v(u(c))+607)) = b(F)
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6192, 4)))
	G = az + F
	*I(p.Add(a, v(u(l1))+v(k[6]))) = G
	*J(p.Add(a, v(u(c))+32)) = o
	*B(p.Add(a, v(u(c))+28)) = b(r)
	*I(p.Add(a, v(u(c))+24)) = c + 624
	*I(p.Add(a, v(u(c))+20)) = r
	*I(p.Add(a, v(u(c))+16)) = 9761244
	*I(p.Add(a, v(u(c))+12)) = 10809764
	*J(p.Add(a, v(u(c))+572)) = o
	*J(p.Add(a, v(u(c))+592)) = o
	*J(p.Add(a, v(u(c))+608)) = o
	*I(p.Add(a, v(u(c))+568)) = G
	*B(p.Add(a, base.MemoryEA(m, v(u(c+652)), 0, 1))) = b(r)
	*I(p.Add(a, v(u(c))+624)) = r
	H = 18399584
	*I(p.Add(a, v(u(c))+628)) = H
	*I(p.Add(a, v(u(c))+632)) = H
	*J(p.Add(a, v(u(c))+644)) = o
	*I(p.Add(a, v(u(c))+656)) = 4192
	*B(p.Add(a, v(u(c))+56)) = b(r)
	K = *I(p.Add(a, v(u(l1))+1620))
	*I(p.Add(a, v(u(c))+636)) = K
	*I(p.Add(a, v(u(c))+640)) = K
	aA = *I(p.Add(a, base.MemoryEA(m, 0, 17901704, 4)))
	*I(p.Add(a, v(u(c))+660)) = aA
	Fn26469(m, l0, c+12)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bW = *J(p.Add(a, v(u(l1))+2312))
	aw = 1
	*J(p.Add(a, v(u(l1))+2312)) = bW + aw
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6208, 4)))
	bX = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, aC&63*1680, i(17711264), 8))), base.Ui64(aw)))
	L = *I(p.Add(a, v(u(c))+608))
	if L == 0 {
		goto e
	}
	N = *I(p.Add(a, v(u(c))+612))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 600, 4))) = N
	aD = *I(p.Add(a, v(u(l0))+12))
	O = Fn52157(m, aD, L, N)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+596)) = O
	if O == 0 {
		goto c
	}
e:
	aF = Fn25121(m, l1, E, c+664, 1, c+11)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if aF != 0 {
		goto c
	}
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))) = b(P)
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 592, 1))))
	*B(p.Add(a, v(u(l0))+592)) = b(P)
	aI = *I(p.Add(a, v(u(c))+576))
	aJ = *I(p.Add(a, v(u(c))+580))
	aK = *I(p.Add(a, v(u(c))+36))
	aL = Fn26443(m, l0, l1, aI, aJ, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	aN = 0
	*B(p.Add(a, v(u(l0))+16)) = b(aN)
	*B(p.Add(a, v(u(l0))+592)) = b(aH)
	aO = i(*B(p.Add(a, v(u(c))+11)))
	if aO != 1 {
		goto f
	}
	bY = *J(p.Add(a, v(u(c))+664))
	*J(p.Add(a, u(c))) = bY
	aP = Fn25120(m, l1, c, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
f:
	if aL != 0 {
		goto c
	}
	aR = i(*B(p.Add(a, v(u(l0))+592)))
	if aR != 0 {
		goto d
	}
	Q = *I(p.Add(a, v(u(l0))+560))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 1168, 4)))
	if aS != 0 {
		goto d
	}
	s = *I(p.Add(a, v(u(Q))+68))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	if R == S {
		Y = 0
		goto g
	}
	aT = *I(p.Add(a, v(u(s))+32))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 52, 4)))
	T = 0
	t = R
h:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aT+aU<<2+i(u(t)>>6)&67108860)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV+t&255<<2)), 0, 4)))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 109, 1))))
	U = 1
	W = T + (aX ^ U)
	X = t + U
	if S != X {
		T = W
		t = X
		goto h
	}
	Y = W
g:
	aY = *I(p.Add(a, v(u(c))+572))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 68, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 36, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	if Z == aa {
		af = 0
		goto i
	}
	aZ = *I(p.Add(a, v(u(w))+32))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 52, 4)))
	ab = 0
	x = Z
j:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+a0<<2+i(u(x)>>6)&67108860)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1+x&255<<2)), 0, 4)))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 109, 1))))
	ac = 1
	ad = ab + (a3 ^ ac)
	ae = x + ac
	if aa != ae {
		ab = ad
		x = ae
		goto j
	}
	af = ad
i:
	if Y == af {
		goto d
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6216, 4)))
	*I(p.Add(a, v(u(l1))+v(k[7]))) = a4 | 1024
d:
	ag = *I(p.Add(a, v(u(l0))+36))
	if ag == 0 {
		goto k
	}
	ah = *I(p.Add(a, v(u(l0))+24))
	a5 = *I(p.Add(a, v(u(c))+36))
	y = a5
	z = ah
l:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	a6 = m.G0
	q = a6 - 64
	m.G0 = q
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 236, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 236, 8))) = bZ
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 244, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 244, 1))) = b(a7)
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 248, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 248, 8))) = b0
	a8 = i(*B(p.Add(a, v(u(e))+106)))
	*B(p.Add(a, v(u(d))+106)) = b(a8)
	ai = 192
	base.MemoryCopy(m, d+ai, e+ai, i(40))
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(d+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+16)), 0, 8))) = b1
	b2 = *J(p.Add(a, v(u(d))+136))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = b2
	aj = q + 28
	base.MemoryCopy(m, aj, d+156, i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 4))) = aj
	ak = 136
	al = e + ak
	a9 = Fn9901(m, d+ak, al)
	a = m.M
	ba = Fn9901(m, al, q+8)
	a = m.M
	bb = *I(p.Add(a, v(u(d))+24))
	bc = *I(p.Add(a, v(u(e))+24))
	*I(p.Add(a, v(u(d))+24)) = bc
	bd = *I(p.Add(a, v(u(d))+28))
	be = *I(p.Add(a, v(u(e))+28))
	*I(p.Add(a, v(u(d))+28)) = be
	bf = *I(p.Add(a, v(u(d))+36))
	bg = *I(p.Add(a, v(u(e))+36))
	*I(p.Add(a, v(u(d))+36)) = bg
	bh = i(*B(p.Add(a, v(u(d))+40)))
	bi = i(*B(p.Add(a, v(u(e))+40)))
	*B(p.Add(a, v(u(d))+40)) = b(bi)
	*I(p.Add(a, v(u(e))+24)) = bb
	*I(p.Add(a, v(u(e))+28)) = bd
	*I(p.Add(a, v(u(e))+36)) = bf
	*B(p.Add(a, v(u(e))+40)) = b(bh)
	bj = *I(p.Add(a, v(u(d))+32))
	bk = *I(p.Add(a, v(u(e))+32))
	*I(p.Add(a, v(u(d))+32)) = bk
	*I(p.Add(a, v(u(e))+32)) = bj
	bl = *I(p.Add(a, v(u(d))+116))
	bm = *I(p.Add(a, v(u(e))+116))
	*I(p.Add(a, v(u(d))+116)) = bm
	*I(p.Add(a, v(u(e))+116)) = bl
	bn = *I(p.Add(a, v(u(d))+120))
	bo = *I(p.Add(a, v(u(e))+120))
	*I(p.Add(a, v(u(d))+120)) = bo
	*I(p.Add(a, v(u(e))+120)) = bn
	bp = *I(p.Add(a, v(u(d))+128))
	bq = *I(p.Add(a, v(u(e))+128))
	*I(p.Add(a, v(u(d))+128)) = bq
	*I(p.Add(a, v(u(e))+128)) = bp
	br = i(*B(p.Add(a, v(u(d))+132)))
	bs = i(*B(p.Add(a, v(u(e))+132)))
	*B(p.Add(a, v(u(d))+132)) = b(bs)
	*B(p.Add(a, v(u(e))+132)) = b(br)
	bt = *I(p.Add(a, v(u(d))+124))
	bu = *I(p.Add(a, v(u(e))+124))
	*I(p.Add(a, v(u(d))+124)) = bu
	*I(p.Add(a, v(u(e))+124)) = bt
	m.G0 = q + 64
	g = *I(p.Add(a, u(z)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 284, 4)))
	if am == 0 {
		goto m
	}
	bv = *I(p.Add(a, v(u(g))+280))
	an = am << 2
	A = bv
n:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bw = *I(p.Add(a, v(u(g))+80))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 80, 4))) = bw
	bx = *I(p.Add(a, v(u(g))+104))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4))) = bx
	b3 = *J(p.Add(a, v(u(g))+256))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 256, 8))) = b3
	base.MemoryCopy(m, l+192, g+192, i(40))
	b4 = *J(p.Add(a, v(u(g))+236))
	*J(p.Add(a, v(u(l))+236)) = b4
	by = i(*B(p.Add(a, v(u(g))+244)))
	*B(p.Add(a, v(u(l))+244)) = b(by)
	b5 = *J(p.Add(a, v(u(g))+248))
	*J(p.Add(a, v(u(l))+248)) = b5
	bz = Fn9901(m, l+136, g+136)
	a = m.M
	bA = Fn9992(m, l+24, g+24)
	a = m.M
	bB = Fn9992(m, l+116, g+116)
	a = m.M
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(g+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+52)), 0, 4))) = bC
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(g+44)), 0, 8)))
	*J(p.Add(a, v(u(l))+44)) = b6
	ao = an + -4
	if ao != 0 {
		an = ao
		A = A + 4
		goto n
	}
m:
	h = *I(p.Add(a, u(y)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 284, 4)))
	if ap == 0 {
		goto o
	}
	bD = *I(p.Add(a, v(u(h))+280))
	aq = ap << 2
	C = bD
p:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bE = *I(p.Add(a, v(u(h))+80))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 80, 4))) = bE
	bF = *I(p.Add(a, v(u(h))+104))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 104, 4))) = bF
	b7 = *J(p.Add(a, v(u(h))+256))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 256, 8))) = b7
	base.MemoryCopy(m, n+192, h+192, i(40))
	b8 = *J(p.Add(a, v(u(h))+236))
	*J(p.Add(a, v(u(n))+236)) = b8
	bG = i(*B(p.Add(a, v(u(h))+244)))
	*B(p.Add(a, v(u(n))+244)) = b(bG)
	b9 = *J(p.Add(a, v(u(h))+248))
	*J(p.Add(a, v(u(n))+248)) = b9
	bH = Fn9901(m, n+136, h+136)
	a = m.M
	bI = Fn9992(m, n+24, h+24)
	a = m.M
	bJ = Fn9992(m, n+116, h+116)
	a = m.M
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(h+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+52)), 0, 4))) = bK
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(h+44)), 0, 8)))
	*J(p.Add(a, v(u(n))+44)) = ca
	ar = aq + -4
	if ar != 0 {
		aq = ar
		C = C + 4
		goto p
	}
o:
	as = 4
	at = z + as
	if u(at) < u(ah+ag<<2) {
		y = y + as
		z = at
		goto l
	}
k:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	bL = *I(p.Add(a, v(u(l1))+1024))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 1096, 4)))
	if bM != 2 {
		goto q
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 648, 4))) = au
	bN = *I(p.Add(a, v(u(f))+632))
	bO = *I(p.Add(a, v(u(f))+636))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 652, 4))) = au + bN + bO
q:
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 4))) = D
	*I(p.Add(a, v(u(f))+44)) = D
	*I(p.Add(a, v(u(f))+52)) = D
	*I(p.Add(a, v(u(f))+56)) = 14814388
	*I(p.Add(a, v(u(f))+48)) = f + 52
	*I(p.Add(a, v(u(f))+60)) = f + 56
	Fn52153(m, f+4)
	a = m.M
	ax = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+636)), 0, 8))) = ax
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 628, 8))) = ax
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 644, 4))) = 1
	av = 0
r:
	bU = Fn26453(m, c+12)
	a = m.M
	bV = m.ExcPending
	if bV == 0 {
		m.G0 = c + 880
		return av
	}
a:
	return 0
c:
	Fn26469(m, l0, c+12)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	av = 1
	goto r
b:
	bP = i(m.ExcTag)
	cb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn26469(m, l0, c+12)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = Fn26453(m, c+12)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(cb)
		m.ExcPending = 1
	}
	goto a
}
func Fn26868(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, c, L, q, x, N, O, P, d, e, Q, R, T, f, y, z i
	var V, r, k, A, C, D, W, X, Y, Z, E, F, G, aa, ab, ac i
	var ad, ae, af, s, ag, ah, ai, aj, t, ak, al, l, am, an, ao, ap i
	var aq, ar, as, at, au, av, aw, ax, ay, n, az, aA, o, aB, aC, aD i
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT i
	var aU, g, aV, aW, aX, aY, w i
	var aZ, a0, a1, a2, a3, a4, a5 j
	_, _, _, _ = aR, aT, aV, aX
	K = m.G0
	c = K - 128
	m.G0 = c
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if L == 0 {
		goto h
	}
	w = 0
d:
	m.G0 = c + 128
	return w
h:
	q = 860
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 4)))
	if x != 0 {
		goto j
	}
	if q != 876 {
		q = q + 8
		goto i
	}
j:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 160, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 132, 4)))
	e = d + 648
	Q = 4
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))) = b(Q)
	f = 0
k:
	y = e + f
	if f == 192 {
		goto l
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(R+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y+7)), 0, 1))) = b(z)
	if z != 0 {
		f = f + 1
		goto k
	}
m:
	*H(p.Add(a, v(u(e))+2)) = h(f)
	r = 0
	k = f + 8
n:
	A = e + k
	if r == 192 {
		goto o
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+r)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(C)
	D = 1
	if C != 0 {
		r = r + D
		k = k + D
		goto n
	}
p:
	X = k + -5
	*H(p.Add(a, u(e))) = h(X)
	Y = i(*H(p.Add(a, v(u(e))+2)))
	Z = k - Y + -8
	*H(p.Add(a, v(u(e))+4)) = h(Z)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1048, 4))) = 689
	*I(p.Add(a, v(u(d))+1044)) = 503812
	E = 0
	*I(p.Add(a, v(u(d))+644)) = E
	*J(p.Add(a, v(u(d))+628)) = 4294967298
	F = l1 + 776
	G = d + 628
	if x == E {
		goto q
	}
	aa = Fn15008(m, F, G)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto e
	}
f:
	w = 1
	goto d
l:
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y+7)), 0, 1))) = b(V)
	goto m
o:
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(W)
	goto p
e:
	ae = *I(p.Add(a, v(u(d))+644))
	if ae != 0 {
		goto r
	}
	a0 = *J(p.Add(a, v(u(d))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = a0
	Fn52178(m, 1684, 0, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto f
q:
	aZ = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 1500, 4))))
	ac = Fn15017(m, F, G, aZ)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto f
	}
	goto e
a:
	return 0
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = 0
	*I(p.Add(a, v(u(c))+120)) = l1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1028, 4)))
	*I(p.Add(a, v(u(c))+72)) = s
	base.MemoryFill(m, c+76, i(0), i(40))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 184, 4)))
	*I(p.Add(a, v(u(c))+116)) = ag
	*I(p.Add(a, v(u(s))+184)) = c + 72
	*I(p.Add(a, v(u(c))+68)) = 0
	ah = *I(p.Add(a, v(u(d))+12))
	ai = Fn46334(m, l1, ah, 2, c+124)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	t = 1
	if ai != 0 {
		g = t
		goto c
	}
	ak = *I(p.Add(a, v(u(l1))+1028))
	al = *I(p.Add(a, v(u(d))+12))
	l = Fn11138(m, c+56, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = Fn46840(m, ak, l, c+68)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto s
	}
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < as {
		goto t
	}
	at = *I(p.Add(a, u(l)))
	Fn9058(m, at)
	a = m.M
t:
	if an != 0 {
		g = t
		goto c
	}
	au = *I(p.Add(a, v(u(c))+68))
	if au != 0 {
		goto u
	}
	av = *I(p.Add(a, v(u(d))+12))
	*I(p.Add(a, v(u(c))+16)) = av
	Fn52178(m, 1049, 0, c+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	g = t
c:
	aV = Fn46843(m, c+72)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn46335(m, c+120)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	w = g
	goto d
b:
	aQ = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aR = Fn46843(m, c+72)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn46335(m, c+120)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto a
s:
	ap = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aq {
		goto v
	}
	ar = *I(p.Add(a, u(l)))
	Fn9058(m, ar)
	a = m.M
v:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto b
u:
	*I(p.Add(a, v(u(c))+52)) = 0
	ax = *I(p.Add(a, v(u(l1))+1028))
	ay = *I(p.Add(a, v(u(d))+12))
	n = Fn11138(m, c+56, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aA = *I(p.Add(a, v(u(d))+16))
	o = Fn11138(m, c+40, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto g
	}
	aC = Fn46839(m, ax, n, o, c+52)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto w
	}
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aK {
		goto x
	}
	aL = *I(p.Add(a, u(o)))
	Fn9058(m, aL)
	a = m.M
x:
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aM {
		goto y
	}
	aN = *I(p.Add(a, u(n)))
	Fn9058(m, aN)
	a = m.M
y:
	if aC != 0 {
		g = 1
		goto c
	}
	aO = *I(p.Add(a, v(u(c))+52))
	if aO != 0 {
		g = 0
		goto c
	}
	a4 = *J(p.Add(a, v(u(d))+12))
	*J(p.Add(a, v(u(c))+32)) = a4
	Fn52178(m, 1146, 0, c+32)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	g = 1
	goto c
g:
	aH = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aI {
		goto z
	}
	aJ = *I(p.Add(a, u(n)))
	Fn9058(m, aJ)
	a = m.M
z:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto b
w:
	aE = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aF {
		goto A
	}
	aG = *I(p.Add(a, u(o)))
	Fn9058(m, aG)
	a = m.M
A:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto g
}
func Fn28997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var W, c, X, z, Y, g, A, Z, aa, l, C, ab, D, E, ac, ad i
	var n, o, h, ae, F, q, G, e, H, af, ag, ah, ai, aj, r, s i
	var f, ak, K, k, d, al, am, L, t, w, x, an, ao, ap, aq, ar i
	var as, at, au, av, aw, ax, N, ay, O, az, P, aA, aB, aC, aD, aE i
	var aF, Q, aG, R, aH, T, aI, aJ, aK i
	var y, aL, V, aM, aN j
	_ = ar
	W = m.G0
	c = W - 96
	m.G0 = c
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	z = *I(p.Add(a, u(l4)))
	Y = *I(p.Add(a, v(u(l4))+4))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if A == 0 {
		l = z
		goto h
	}
	Z = m.T0[A].(func(*base.Module, i) i)(m, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	l = Z
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = X
	*I(p.Add(a, v(u(c))+84)) = Y
	*I(p.Add(a, v(u(c))+80)) = l
	C = 0
	*B(p.Add(a, v(u(c))+76)) = b(C)
	*I(p.Add(a, v(u(c))+72)) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = g
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if ab != 0 {
		goto i
	}
	D = g
j:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if E == 0 {
		goto k
	}
	m.T0[E].(func(*base.Module, i))(m, l)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto l
	}
k:
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = 1099511627776
	*J(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+64)) = 2
	*J(p.Add(a, v(u(c))+56)) = y
	*I(p.Add(a, v(u(c))+28)) = l1
	n = l0 + l1
	*I(p.Add(a, v(u(c))+24)) = n
	*I(p.Add(a, v(u(c))+20)) = l0
	*I(p.Add(a, v(u(c))+16)) = l0
	if l1 == 0 {
		e = l0
		goto b
	}
	o = 0
m:
	h = l0 + o
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	F = ae + -9
	if 23 < u(F) {
		e = h
		goto b
	}
	if i(1)<<(uint(F)%32)&8388627 == 0 {
		e = h
		goto b
	}
	q = 1
	*I(p.Add(a, v(u(c))+16)) = h + q
	G = o + q
	if l1 != G {
		o = G
		goto m
	}
	L = q
n:
	t = l0
	w = n
	x = L
g:
	*I(p.Add(a, v(u(c))+56)) = x
	*I(p.Add(a, v(u(c))+60)) = w - t
c:
	an = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, v(u(c))+44)) = an
	V = j(*U(p.Add(a, v(u(c))+56)))
	ao = base.B2i32(V == 0)
	if V == 0 {
		goto d
	}
	if l2|l3 == 0 {
		goto d
	}
	Fn28999(m, c, c+32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto e
	}
	if l2 == 0 {
		goto o
	}
	aq = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = aq
o:
	if l3 == 0 {
		goto p
	}
	ar = Fn9696(m, l3, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto q
	}
p:
	aD = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aD {
		goto d
	}
	aE = *I(p.Add(a, u(c)))
	aF = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
d:
	Q = c + 32
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	Fn9058(m, aG)
	a = m.M
	R = *I(p.Add(a, v(u(Q))+4))
	if R == 0 {
		goto r
	}
	Fn9018(m, R, 1)
	a = m.M
r:
	aH = *I(p.Add(a, v(u(c))+92))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	if T == 0 {
		goto s
	}
	aI = *I(p.Add(a, v(u(c))+80))
	m.T0[T].(func(*base.Module, i))(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto t
	}
s:
	m.G0 = c + 96
	return ao
a:
	return 0
i:
	D = 9916788
	goto j
l:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ax = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = c + 32
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	Fn9058(m, ay)
	a = m.M
	O = *I(p.Add(a, v(u(N))+4))
	if O == 0 {
		goto u
	}
	Fn9018(m, O, 1)
	a = m.M
u:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	if P == 0 {
		goto v
	}
	aA = *I(p.Add(a, v(u(c))+80))
	m.T0[P].(func(*base.Module, i))(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto w
	}
v:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto a
b:
	H = 1
	if e == n {
		L = H
		goto n
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if af == 0 {
		t = l0
		w = e
		x = H
		goto g
	}
	Fn28998(m, c+32, c+16, c+72)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto x
	}
	aj = *I(p.Add(a, v(u(c))+56))
	if aj != 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(c))+16))
	s = *I(p.Add(a, v(u(c))+24))
	if r == s {
		d = r
		goto f
	}
	f = r
y:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	K = ak + -9
	if 23 < u(K) {
		d = f
		goto f
	}
	if i(1)<<(uint(K)%32)&8388627 == 0 {
		d = f
		goto f
	}
	k = f + 1
	*I(p.Add(a, v(u(c))+16)) = k
	if k != s {
		f = k
		goto y
	}
	d = k
f:
	if d == s {
		goto c
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if al == 0 {
		goto c
	}
	am = *I(p.Add(a, v(u(c))+20))
	t = am
	w = d
	x = 2
	goto g
x:
	ah = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = ai
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto e
q:
	at = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < au {
		goto z
	}
	av = *I(p.Add(a, u(c)))
	aw = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, av, aw&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto e
w:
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
t:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn29069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var O, c, z, A, C, P, Q, g, R, o, h, T, U, V, W, X i
	var Y, Z, aa, ab, ac, ad, ae, af, D, q, ag, ah, ai, aj, r, ak i
	var al, am, E, e, an, F, ao, ap, s, aq, ar, as, G, f, at, d i
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, t, w, l, H, x i
	var aF, J, aG, K, L, aH, aI, aJ, aK, aL, aM, aN, aO, y, aP, aQ i
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 i
	var N, a7, a8, a9, ba, bb, bc, bd, be, bf, n i
	var bg, bh, bi, bj, bk, bl j
	O = m.G0
	c = O - 96
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4)))
	A = 1
	*I(p.Add(a, v(u(l0))+v(k[8]))) = A
	C = *I(p.Add(a, v(u(l0))+1640))
	*I(p.Add(a, v(u(l0))+1640)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = 0
	P = *I(p.Add(a, v(u(l0))+1028))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Fn11138(m, c+44, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	h = Fn11138(m, c+80, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	U = Fn47012(m, P, g, h, c+92)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto h
	}
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ac {
		goto i
	}
	ad = *I(p.Add(a, u(h)))
	Fn9058(m, ad)
	a = m.M
i:
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ae {
		goto j
	}
	af = *I(p.Add(a, u(g)))
	Fn9058(m, af)
	a = m.M
j:
	D = 1
	if U != 0 {
		n = D
		goto b
	}
	q = *I(p.Add(a, v(u(c))+92))
	if q != 0 {
		goto k
	}
	ag = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(ag)
	if l3 != 0 {
		goto l
	}
	*I(p.Add(a, v(u(c))+16)) = o
	Fn52178(m, 1539, 0, c+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	n = D
b:
	*I(p.Add(a, v(u(l0))+1640)) = C
	if z != 2 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+v(k[8]))) = 2
m:
	m.G0 = c + 96
	return n
e:
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < a7 {
		goto n
	}
	a8 = *I(p.Add(a, v(u(d))+24))
	a9 = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, a8, a9&2147483647)
	a = m.M
n:
	ba = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < ba {
		goto o
	}
	bb = *I(p.Add(a, v(u(d))+12))
	bc = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, bb, bc&2147483647)
	a = m.M
o:
	bd = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bd {
		goto p
	}
	be = *I(p.Add(a, u(d)))
	bf = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, be, bf&2147483647)
	a = m.M
p:
	n = N
	goto b
a:
	a6 = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1640, 4))) = C
	if z != 2 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4))) = 2
q:
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	return 0
d:
	Z = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aa {
		goto r
	}
	ab = *I(p.Add(a, u(g)))
	Fn9058(m, ab)
	a = m.M
r:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto a
h:
	W = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < X {
		goto s
	}
	Y = *I(p.Add(a, u(h)))
	Fn9058(m, Y)
	a = m.M
s:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto d
t:
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aI {
		goto u
	}
	aJ = *I(p.Add(a, u(f)))
	aK = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
u:
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aL {
		goto v
	}
	aM = *I(p.Add(a, u(e)))
	aN = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aM, aN&2147483647)
	a = m.M
v:
	aO = *I(p.Add(a, v(u(l0))+v(k[9])))
	y = 1
	aP = Fn15662(m, aO, d, 17821784, y, y, y)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto f
	}
	if aP != 0 {
		N = 1
		goto e
	}
	aR = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(aR)
	aS = *I(p.Add(a, v(u(l0))+1028))
	aT = *I(p.Add(a, v(u(c))+92))
	aU = Fn47016(m, aS, aT)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto f
	}
	N = aU
	goto e
l:
	aD = *I(p.Add(a, v(u(l0))+1756))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 52, 4)))
	t = 1305
	w = 0
	l = -40
w:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[10]))), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[11]))), 0, 4)))
	if t < x {
		goto g
	}
	if H+x <= t {
		goto g
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	J = 2
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF+(t-x)<<(uint(J)%32)+w<<(uint(J)%32))), 0, 4)))
	L = aG
x:
	*I(p.Add(a, v(u(c))+4)) = o
	*I(p.Add(a, u(c))) = 79223
	Fn25222(m, l0, 0, 1305, L, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	n = 0
	goto b
k:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 56, 4)))
	r = m.T0[aj].(func(*base.Module, i) i)(m, q)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if am < 0 {
		goto y
	}
	E = r
z:
	e = Fn9646(m, c+80, E)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(c))+92))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 60, 4)))
	s = m.T0[ap].(func(*base.Module, i) i)(m, F)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if as < 0 {
		goto A
	}
	G = s
B:
	f = Fn9646(m, c+32, G)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	d = Fn15510(m, c+44, e, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto C
	}
	goto t
y:
	E = al
	goto z
c:
	az = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aA {
		goto D
	}
	aB = *I(p.Add(a, u(e)))
	aC = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	goto a
A:
	G = ar
	goto B
C:
	av = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aw {
		goto E
	}
	ax = *I(p.Add(a, u(f)))
	ay = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto c
F:
	L = 433701
	goto x
g:
	K = l + 4
	if K != 0 {
		w = H + w
		l = K
		goto w
	}
	goto F
f:
	aW = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < aX {
		goto G
	}
	aY = *I(p.Add(a, v(u(d))+24))
	aZ = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, aY, aZ&2147483647)
	a = m.M
G:
	a0 = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < a0 {
		goto H
	}
	a1 = *I(p.Add(a, v(u(d))+12))
	a2 = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, a1, a2&2147483647)
	a = m.M
H:
	a3 = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < a3 {
		goto I
	}
	a4 = *I(p.Add(a, u(d)))
	a5 = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, a4, a5&2147483647)
	a = m.M
I:
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
	goto a
}
func Fn35155(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, e, q, k, f, R, S, A, T, U, r, s, g, l, h i
	var V, W, B, t, X, Y, c, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax i
	var ay, az, C, n, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, E i
	var w, aL, aM, x, aN, y, aO, aP, aQ, aR, aS, aT, aU, aV, aW, F i
	var G, H, K, aX, z, aY, L, aZ, a0, a1, a2, a3, a4, a5, a6, N i
	var o i
	var a7, a8, a9, ba, bb, bc, bd, be, O, bf, bg, bh, bi, bj, bk d
	var P, bl j
	_, _, _ = aZ, a1, a3
	Q = m.G0
	b = Q - 64
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e != q {
		goto e
	}
	r = e
	s = q
	g = e
f:
	if g == s {
		t = g
		goto d
	}
	l = g
	h = g + 56
g:
	if h == s {
		t = l
		goto d
	}
	V = Fn35196(m, b, l, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if V != 0 {
		goto h
	}
	B = l
i:
	l = B
	h = h + 56
	goto g
e:
	k = e
	f = e + 56
j:
	if f == q {
		goto k
	}
	R = Fn35195(m, b, f, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	if R != 0 {
		goto l
	}
	A = k
m:
	k = A
	f = f + 56
	goto j
k:
	T = *I(p.Add(a, v(u(l0))+4))
	U = *I(p.Add(a, u(l0)))
	r = k
	s = T
	g = U
	goto f
c:
	return
l:
	A = f
	goto m
d:
	a7 = Fn29895(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = 4614256656552045848
	*I(p.Add(a, v(u(b))+52)) = 0
	*J(p.Add(a, v(u(b))+44)) = 0
	Y = *I(p.Add(a, u(l0)))
	c = Y
n:
	Z = *I(p.Add(a, v(u(l0))+4))
	if c != Z {
		goto o
	}
	P = 0
	*J(p.Add(a, u(b))) = P
	*J(p.Add(a, v(u(b))+32)) = P
	Fn29896(m, b+44, b, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 4)))
	ad = m.T0[ac].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	a8 = *D(p.Add(a, u(b)))
	*D(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 8))) = a8
	af = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, r)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 8)))
	aj = *I(p.Add(a, u(l1)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 16, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(al)), 16, 8))) = a9
	an = *I(p.Add(a, u(l1)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 24, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ba = *D(p.Add(a, v(u(b))+32))
	*D(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 8))) = ba
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 20, 4)))
	at = m.T0[as].(func(*base.Module, i) i)(m, t)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(at)), 16, 8)))
	av = *I(p.Add(a, u(l1)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 24, 4)))
	ax = m.T0[aw].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(ax)), 16, 8))) = bb
	az = m.G0
	C = 16
	n = az - C
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 44
	Fn29909(m, n+12)
	a = m.M
	m.G0 = n + C
	m.G0 = b + 64
	return
h:
	B = h
	goto i
b:
	c = c + 56
	goto n
a:
	a5 = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a6 = m.G0
	N = 16
	o = a6 - N
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = b + 44
	Fn29909(m, o+12)
	a = m.M
	m.G0 = o + N
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto c
o:
	aA = Fn35185(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto b
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 12, 4)))
	aE = m.T0[aD].(func(*base.Module, i) i)(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(aE)), 16, 8)))
	*D(p.Add(a, v(u(b))+32)) = bc
	aG = *I(p.Add(a, u(c)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 20, 4)))
	aI = m.T0[aH].(func(*base.Module, i) i)(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bd = *D(p.Add(a, base.MemoryEA(m, v(u(aI)), 16, 8)))
	*D(p.Add(a, v(u(b))+24)) = bd
	*J(p.Add(a, u(b))) = 4609753056924675352
	aK = m.G0
	E = 16
	w = aK - E
	m.G0 = w
	aL = Fn29441(m, b+32, b, w+15)
	a = m.M
	m.G0 = w + E
	if aL != 0 {
		goto b
	}
	be = Fn29898(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*D(p.Add(a, v(u(b))+16)) = be
	x = 16
	aN = m.G0
	y = aN - x
	m.G0 = y
	aO = Fn29441(m, b+24, b+x, y+15)
	a = m.M
	m.G0 = y + x
	if aO != 0 {
		goto b
	}
	aP = *I(p.Add(a, u(c)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 12, 4)))
	aR = m.T0[aQ].(func(*base.Module, i) i)(m, c)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	O = *D(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 8)))
	aT = *I(p.Add(a, u(c)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 20, 4)))
	aV = m.T0[aU].(func(*base.Module, i) i)(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bf = *D(p.Add(a, base.MemoryEA(m, v(u(aV)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = bf
	F = b + 56
	G = 16
	H = b + G
	K = 0
	aX = m.G0
	z = aX - G
	m.G0 = z
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	if base.F64_lt(bg, bh) == K {
		L = K
		goto p
	}
	aY = Fn29441(m, H, F, z+15)
	a = m.M
	L = aY ^ 1
p:
	m.G0 = z + 16
	if L == 0 {
		goto q
	}
	*D(p.Add(a, u(b))) = O
	bi = *D(p.Add(a, v(u(b))+56))
	*D(p.Add(a, v(u(b))+8)) = bi
	aZ = Fn29899(m, b+44, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	bj = *D(p.Add(a, v(u(b))+16))
	*D(p.Add(a, v(u(b))+8)) = base.F64_add(bj, d(-6.283185307179586))
	*D(p.Add(a, u(b))) = a7
	a1 = Fn29899(m, b+44, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
q:
	*D(p.Add(a, u(b))) = O
	bk = *D(p.Add(a, v(u(b))+16))
	*D(p.Add(a, v(u(b))+8)) = bk
	a3 = Fn29899(m, b+44, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn36086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ai, c, K, L, f, aj, ak, y, e, o, q, r, al, am, an, N i
	var g, ao, z, ap, aq, ar, O, P, as, at, au, Q, R, av, aw, ax i
	var l, ay, S, az, T, k, U, V, W, aA, A, C, aB, X, Y, Z i
	var aC, aa, aD, aE, aF, aG, n, E, aH, ab, aI, aJ, aK, aL, aM, aN i
	var aO, aP, aQ, ac, s, aR, ad, t, aS, ae, w, aT, h, aU, aV, aW i
	var aX, aY, af, aZ, F, G, a0, ag i
	var H, ah, a1 d
	var a2, x, a3, a4, a5 j
	_, _, _ = aK, aN, aX
	ai = m.G0
	c = ai - 48
	m.G0 = c
	K = l3 + 4
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	f = Fn33125(m, c+36, L)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	ak = *I(p.Add(a, u(l3)))
	y = 0
	e = ak
	o = y
	q = y
	r = y
f:
	if e == K {
		goto g
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4)))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 1))))
	H = *D(p.Add(a, v(u(e))+64))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	N = r * 80
	g = an + N
	a2 = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = a2
	x = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 8))) = x
	*J(p.Add(a, v(u(g))+64)) = x
	*J(p.Add(a, v(u(g))+48)) = x
	*J(p.Add(a, v(u(g))+40)) = x
	*D(p.Add(a, v(u(g))+24)) = base.F64_abs(H)
	*I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4))) = al
	if am != 0 {
		goto h
	}
	ah = H
i:
	*D(p.Add(a, v(u(g))+16)) = ah
	ao = *I(p.Add(a, u(f)))
	z = ao + N
	ap = *I(p.Add(a, v(u(e))+16))
	switch ap {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
m:
	S = z + 32
	az = m.G0
	T = 16
	k = az - T
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = S
	Fn33815(m, k+12)
	a = m.M
	*I(p.Add(a, v(u(k))+8)) = S
	Fn33816(m, k+8)
	a = m.M
	m.G0 = k + T
	a1 = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 8)))
	U = base.F64_gt(a1, d(0))
	if U != 0 {
		goto n
	}
	V = o
o:
	W = *I(p.Add(a, v(u(e))+4))
	if W == 0 {
		goto p
	}
	aA = Fn31424(m, W)
	a = m.M
	X = aA
q:
	e = X
	o = V
	q = q + U
	r = r + 1
	goto f
c:
	return
d:
	m.G0 = c + 48
	return
r:
	aS = m.G0
	ae = 16
	w = aS - ae
	m.G0 = w
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4))) = f
	Fn33790(m, w+12)
	a = m.M
	m.G0 = w + ae
	aT = *I(p.Add(a, u(l3)))
	h = aT
s:
	if h == K {
		goto d
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 76, 4)))
	if aU < 0 {
		goto t
	}
	aV = Fn30573(m, l3, h+76)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	aX = Fn31097(m, aV+64, h+16)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
t:
	af = *I(p.Add(a, v(u(h))+4))
	if af == 0 {
		goto u
	}
	aZ = Fn31424(m, af)
	a = m.M
	ag = aZ
v:
	h = ag
	goto s
e:
	aR = m.G0
	ad = 16
	t = aR - ad
	m.G0 = t
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4))) = f
	Fn33790(m, t+12)
	a = m.M
	m.G0 = t + ad
	goto d
a:
	aP = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aQ = m.G0
	ac = 16
	s = aQ - ac
	m.G0 = s
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = f
	Fn33790(m, s+12)
	a = m.M
	m.G0 = s + ac
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto c
g:
	if q == L {
		goto e
	}
	if q != 1 {
		goto w
	}
	Y = 8
	Z = c + 16
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aa = aC + o*80
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aa+Y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = aD
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = a3
	aE = Fn30573(m, l3, c+Y)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, u(f)))
	n = aG
	E = 0
x:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if n == aH {
		goto e
	}
	if E == o {
		goto y
	}
	ab = Fn30573(m, l3, n)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	a4 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 44, 8))) = a4
	aJ = *I(p.Add(a, u(Z)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab+52)), 0, 4))) = aJ
	aK = Fn31097(m, aE+64, n)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
y:
	n = n + 80
	E = E + 1
	goto x
h:
	ah = base.F64_neg(H)
	goto i
b:
	Fn33795(m, l, z+32, l4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto m
l:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 4, 4)))
	ax = Fn33797(m, l2, aw)
	a = m.M
	l = ax
	goto b
k:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	au = *I(p.Add(a, v(u(e))+20))
	Q = at + au*44
	R = *I(p.Add(a, v(u(e))+24))
	if -1 < R {
		goto z
	}
	l = Q + 4
	goto b
j:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ar = *I(p.Add(a, v(u(e))+20))
	O = aq + ar*44
	P = *I(p.Add(a, v(u(e))+24))
	if !(-1 < P) {
		l = O + 4
		goto b
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 28, 4)))
	l = as + P*24
	goto b
z:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 28, 4)))
	l = av + R*24
	goto b
n:
	V = r
	goto o
p:
	A = e
A:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if A != aB {
		A = C
		goto A
	}
	X = C
	goto q
w:
	aM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(aM)
	*I(p.Add(a, v(u(c))+24)) = l4
	*I(p.Add(a, v(u(c))+20)) = l3
	*I(p.Add(a, v(u(c))+16)) = l2
	*I(p.Add(a, v(u(c))+12)) = l1
	*I(p.Add(a, v(u(c))+8)) = l0
	*I(p.Add(a, v(u(c))+4)) = l4
	*I(p.Add(a, u(c))) = l4
	aN = Fn34588(m, f, c+8, c+4, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto r
u:
	F = h
B:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if F != a0 {
		F = G
		goto B
	}
	ag = G
	goto v
}
func Fn36133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aq, c, O, P, f, ar, as, C, e, q, r, s, at, au, av, Q i
	var h, aw, E, ax, ay, az, R, S, aA, aB, aC, T, U, aD, aE, aF i
	var l, g, t, V, w, W, aG, X, n, Y, Z, aa, aH, F, G, aI i
	var ab, ac, ad, aJ, ae, aK, aL, aM, aN, o, H, aO, af, aP, aQ, aR i
	var aS, aT, aU, aV, aW, aX, ag, x, aY, ah, y, aZ, ai, z, a0, k i
	var a1, a2, a3, a4, a5, aj, a6, K, L, a7, ak i
	var N, al, am, an, a8 d
	var a9, A, ao, ap, ba, bb, bc j
	_, _, _ = aR, aU, a4
	aq = m.G0
	c = aq - 48
	m.G0 = c
	O = l3 + 4
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	f = Fn31093(m, c+36, P)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = *I(p.Add(a, u(l3)))
	C = 0
	e = as
	q = C
	r = C
	s = C
f:
	if e == O {
		goto g
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4)))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 1))))
	N = *D(p.Add(a, v(u(e))+64))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Q = s * 80
	h = av + Q
	a9 = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = a9
	A = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 72, 8))) = A
	*J(p.Add(a, v(u(h))+64)) = A
	*J(p.Add(a, v(u(h))+48)) = A
	*J(p.Add(a, v(u(h))+40)) = A
	*D(p.Add(a, v(u(h))+24)) = base.F64_abs(N)
	*I(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 4))) = at
	if au != 0 {
		goto h
	}
	al = N
i:
	*D(p.Add(a, v(u(h))+16)) = al
	aw = *I(p.Add(a, u(f)))
	E = aw + Q
	ax = *I(p.Add(a, v(u(e))+16))
	switch ax {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
m:
	W = E + 32
	aG = m.G0
	X = 16
	n = aG - X
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = W
	Fn31844(m, n+12)
	a = m.M
	*I(p.Add(a, v(u(n))+8)) = W
	Fn31845(m, n+8)
	a = m.M
	m.G0 = n + X
	a8 = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 8)))
	Y = base.F64_gt(a8, d(0))
	if Y != 0 {
		goto n
	}
	Z = q
o:
	aa = *I(p.Add(a, v(u(e))+4))
	if aa == 0 {
		goto p
	}
	aH = Fn31424(m, aa)
	a = m.M
	ab = aH
q:
	e = ab
	q = Z
	r = r + Y
	s = s + 1
	goto f
b:
	return
d:
	m.G0 = c + 48
	return
r:
	aZ = m.G0
	ai = 16
	z = aZ - ai
	m.G0 = z
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4))) = f
	Fn31833(m, z+12)
	a = m.M
	m.G0 = z + ai
	a0 = *I(p.Add(a, u(l3)))
	k = a0
s:
	if k == O {
		goto d
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 76, 4)))
	if a1 < 0 {
		goto t
	}
	a2 = Fn30633(m, l3, k+76)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = Fn31097(m, a2+64, k+16)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
t:
	aj = *I(p.Add(a, v(u(k))+4))
	if aj == 0 {
		goto u
	}
	a6 = Fn31424(m, aj)
	a = m.M
	ak = a6
v:
	k = ak
	goto s
e:
	aY = m.G0
	ah = 16
	y = aY - ah
	m.G0 = y
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4))) = f
	Fn31833(m, y+12)
	a = m.M
	m.G0 = y + ah
	goto d
c:
	aW = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aX = m.G0
	ag = 16
	x = aX - ag
	m.G0 = x
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = f
	Fn31833(m, x+12)
	a = m.M
	m.G0 = x + ag
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto b
g:
	if r == P {
		goto e
	}
	if r != 1 {
		goto w
	}
	ac = 8
	ad = c + 16
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ae = aJ + q*80
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(ae+ac)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = aK
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ba
	aL = Fn30633(m, l3, c+ac)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	aN = *I(p.Add(a, u(f)))
	o = aN
	H = 0
x:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if o == aO {
		goto e
	}
	if H == q {
		goto y
	}
	af = Fn30633(m, l3, o)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	bb = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 44, 8))) = bb
	aQ = *I(p.Add(a, u(ad)))
	*I(p.Add(a, base.MemoryEA(m, v(u(af+52)), 0, 4))) = aQ
	aR = Fn31097(m, aL+64, o)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
y:
	o = o + 80
	H = H + 1
	goto x
h:
	al = base.F64_neg(N)
	goto i
a:
	g = E + 32
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if t != V {
		goto z
	}
	ao = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8))) = ao
	ap = 9218868437227405311
	*J(p.Add(a, v(u(g))+8)) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8))) = ao
	*J(p.Add(a, v(u(g))+16)) = ap
A:
	goto m
l:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 4, 4)))
	aF = Fn31840(m, l2, aE)
	a = m.M
	l = aF
	goto a
k:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aC = *I(p.Add(a, v(u(e))+20))
	T = aB + aC*44
	U = *I(p.Add(a, v(u(e))+24))
	if -1 < U {
		goto B
	}
	l = T + 4
	goto a
j:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	az = *I(p.Add(a, v(u(e))+20))
	R = ay + az*44
	S = *I(p.Add(a, v(u(e))+24))
	if !(-1 < S) {
		l = R + 4
		goto a
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 28, 4)))
	l = aA + S*24
	goto a
B:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	l = aD + U*24
	goto a
z:
	am = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = am
	an = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = an
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8))) = an
	*D(p.Add(a, v(u(g))+32)) = am
	w = t + 24
C:
	if w == V {
		goto A
	}
	Fn30812(m, g, w)
	a = m.M
	w = w + 24
	goto C
n:
	Z = s
	goto o
p:
	F = e
D:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if F != aI {
		F = G
		goto D
	}
	ab = G
	goto q
w:
	aT = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(aT)
	*I(p.Add(a, v(u(c))+24)) = l4
	*I(p.Add(a, v(u(c))+20)) = l3
	*I(p.Add(a, v(u(c))+16)) = l2
	*I(p.Add(a, v(u(c))+12)) = l1
	*I(p.Add(a, v(u(c))+8)) = l0
	*I(p.Add(a, v(u(c))+4)) = l4
	*I(p.Add(a, u(c))) = l4
	aU = Fn32604(m, f, c+8, c+4, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	goto r
u:
	K = k
E:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if K != a7 {
		K = L
		goto E
	}
	ak = L
	goto v
}
func Fn40409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	c := m.M
	var V, a, W, X, x, y, Y, Z, aa, o, z, q, ab, g, r, ac i
	var s, A, ad, C, ae, af, E, F, G, e, H, ag, ah, ai, aj, K i
	var ak, al, h, t, am, k, L, an, N, O, P, ao, ap, aq, Q, w i
	var ar, as, at, l, R, n, S i
	var au, T, av, aw, U d
	var f, ax, ay, az, aA, aB, aC, aD j
	_, _ = ac, am
	V = m.G0
	a = V - 336
	m.G0 = a
	base.MemoryCopy(m, a+160, l0, i(56))
	base.MemoryCopy(m, a+232, l1, i(56))
	W = Fn40749(m, a+160, a+232)
	c = m.M
	if W^1 == 0 {
		goto c
	}
	Fn40747(m, a+160)
	c = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = a + 160
	y = *I(p.Add(c, base.MemoryEA(m, v(u(x)), 0, 4)))
	Y = *I(p.Add(c, base.MemoryEA(m, v(u(a+232)), 0, 4)))
	if y == Y {
		goto f
	}
	o = 0
d:
	if o == 0 {
		goto c
	}
	z = a + 232
	q = l0 + 8
	ab = *I(p.Add(c, base.MemoryEA(m, v(u(q)), 40, 4)))
	g = *I(p.Add(c, u(q)))
	r = *I(p.Add(c, v(u(q))+8))
	ac = base.B2i32(g == r)
	if g == r {
		goto g
	}
	s = g
h:
	*I(p.Add(c, base.MemoryEA(m, v(u(z)), 0, 4))) = s
	if g == r {
		goto i
	}
	A = l0 + 12
j:
	ad = i(*B(p.Add(c, base.MemoryEA(m, v(u(A)), 0, 1))))
	if ad&1 != 0 {
		goto k
	}
	C = 24
l:
	*I(p.Add(c, base.MemoryEA(m, v(u(z)), 4, 4))) = s + C
	au = Fn40933(m, a+232, l2, l3)
	c = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	U = au
m:
	m.G0 = a + 336
	return U
c:
	Fn40408(m, a+232, l2)
	c = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	E = a + 152
	f = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(E)), 0, 8))) = f
	F = a + 136
	*J(p.Add(c, base.MemoryEA(m, v(u(F)), 0, 8))) = f
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 147, 8))) = f
	*J(p.Add(c, v(u(a))+131)) = f
	G = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 8, 4)))
	ax = *J(p.Add(c, u(E)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a+189)), 0, 8))) = ax
	ay = *J(p.Add(c, u(F)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a+205)), 0, 8))) = ay
	e = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 180, 1))) = b(e)
	*I(p.Add(c, v(u(a))+176)) = e
	*B(p.Add(c, v(u(a))+172)) = b(e)
	*I(p.Add(c, v(u(a))+168)) = e
	*I(p.Add(c, v(u(a))+164)) = G
	*I(p.Add(c, v(u(a))+160)) = G
	az = *J(p.Add(c, v(u(a))+144))
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 181, 8))) = az
	aA = *J(p.Add(c, v(u(a))+128))
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 197, 8))) = aA
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 328, 8))) = f
	*J(p.Add(c, v(u(a))+120)) = f
	aB = *J(p.Add(c, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a+304)), 0, 8))) = aB
	*I(p.Add(c, v(u(a))+320)) = e
	*J(p.Add(c, v(u(a))+312)) = f
	aC = *J(p.Add(c, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(c, v(u(a))+296)) = aC
	*I(p.Add(c, v(u(a))+220)) = e
	*I(p.Add(c, v(u(a))+288)) = e
	base.MemoryCopy(m, a+64, l0, i(56))
	base.MemoryCopy(m, a+8, l1, i(56))
	H = a + 296
	ag = Fn40932(m, a+64, a+8, a+220, a+288, H, H)
	c = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(c, v(u(a))+320)) = ag
	ai = *I(p.Add(c, v(u(a))+220))
	*I(p.Add(c, v(u(a))+312)) = ai
	aj = *I(p.Add(c, v(u(a))+288))
	*I(p.Add(c, v(u(a))+316)) = aj
	*J(p.Add(c, v(u(a))+288)) = 0
	K = 1
n:
	ak = Fn40749(m, a+232, a+160)
	c = m.M
	if ak^1 == 0 {
		goto e
	}
	al = *I(p.Add(c, v(u(a))+280))
	h = *I(p.Add(c, v(u(a))+240))
	t = *I(p.Add(c, v(u(a))+248))
	am = base.B2i32(h == t)
	if h == t {
		goto o
	}
	k = h
p:
	*I(p.Add(c, v(u(a))+220)) = k
	if h == t {
		goto q
	}
	L = a + 244
r:
	an = i(*B(p.Add(c, base.MemoryEA(m, v(u(L)), 0, 1))))
	N = 1
	*I(p.Add(c, v(u(a))+228)) = N
	if an&N != 0 {
		goto s
	}
	O = 24
t:
	P = k + O
	*I(p.Add(c, v(u(a))+224)) = P
	Fn40758(m, a+296, a+220, a+288)
	c = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	*I(p.Add(c, v(u(a))+224)) = P
	*I(p.Add(c, v(u(a))+220)) = k
	T = Fn40759(m, a+288, a+220, l3)
	c = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	av = *D(p.Add(c, v(u(a))+120))
	if (K|base.F64_lt(T, av))&1 == 0 {
		goto u
	}
	*D(p.Add(c, v(u(a))+120)) = T
	aq = m.G0
	Q = 16
	w = aq - Q
	m.G0 = w
	ar = Fn29441(m, a+120, a+328, w+15)
	c = m.M
	m.G0 = w + Q
	if ar != 0 {
		goto e
	}
u:
	Fn40747(m, a+232)
	c = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	K = 0
	goto n
a:
	return d(0)
f:
	Z = *I(p.Add(c, base.MemoryEA(m, v(u(x)), 4, 4)))
	if y == Z {
		o = 1
		goto d
	}
	aa = Fn40752(m, a+168, a+240)
	c = m.M
	o = aa
	goto d
g:
	s = ab
	goto h
i:
	A = l0 + 52
	goto j
k:
	C = 0
	goto l
e:
	n = a + 296
	S = *I(p.Add(c, base.MemoryEA(m, v(u(n)), 24, 4)))
	if S == 0 {
		goto v
	}
	Fn40786(m, S, n)
	c = m.M
	*I(p.Add(c, v(u(n))+24)) = 0
v:
	*J(p.Add(c, v(u(n))+16)) = 0
	aw = *D(p.Add(c, v(u(a))+120))
	U = aw
	goto m
b:
	at = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	l = a + 296
	R = *I(p.Add(c, base.MemoryEA(m, v(u(l)), 24, 4)))
	if R == 0 {
		goto w
	}
	Fn40786(m, R, l)
	c = m.M
	*I(p.Add(c, v(u(l))+24)) = 0
w:
	*J(p.Add(c, v(u(l))+16)) = 0
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
o:
	k = al
	goto p
q:
	L = a + 284
	goto r
s:
	O = 0
	goto t
}
func Fn43021(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, W, c, X, t, Y, Z, aa, ab, ac, ad, w, ae, af, x, f i
	var ag, q, r, g, l, y, z, A, C, ah, ai, aj, ak, al, E, am i
	var F, an, G, ao, ap, aq, ar, as, H, at, au, av, aw, ax, K, ay i
	var L, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, N, aK, O, aL i
	var aM, aN, aO, aP, P, aQ, Q, aR, aS, aT, aU, aV, R, aW, T, aX i
	var h, aY, U, aZ, e, k, a0, V, a1 i
	var n, s d
	var a2 j
	o = 0
	W = m.G0
	c = W - 96
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))) = b(o)
	*I(p.Add(a, v(u(c))+88)) = o
	*I(p.Add(a, v(u(c))+84)) = 15060140
	*J(p.Add(a, v(u(c))+76)) = 0
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 148, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i) i)(m, t, c+76)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(l0))+116))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(w)
	if w != 0 {
		e = o
		goto b
	}
	ae = Fn11009(m, aa)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4))) = 15060140
	x = *I(p.Add(a, v(u(l0))+160))
	f = 0
e:
	if f == 7 {
		goto f
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 10982384, 4)))
	q = ag
	r = ae
g:
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if l == 0 {
		goto h
	}
	if g == 0 {
		goto c
	}
	if u(l+-65) < 26 {
		goto i
	}
	y = l
j:
	if u(g+-65) < 26 {
		goto k
	}
	z = g
l:
	if y != z {
		goto c
	}
	A = 1
	q = q + A
	r = r + A
	goto g
b:
	k = c + 76
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 1))))
	if a0 != 1 {
		goto m
	}
	V = 0
	*I(p.Add(a, v(u(k))+12)) = V
	*B(p.Add(a, v(u(k))+16)) = b(V)
	a1 = *I(p.Add(a, u(k)))
	Fn9058(m, a1)
	a = m.M
	*J(p.Add(a, u(k))) = 0
m:
	m.G0 = c + 96
	return e
d:
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 8))) = s
	*I(p.Add(a, v(u(l0))+164)) = 12
	e = l0 + 160
	goto b
a:
	aX = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	h = c + 76
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if aY != 1 {
		goto n
	}
	U = 0
	*I(p.Add(a, v(u(h))+12)) = U
	*B(p.Add(a, v(u(h))+16)) = b(U)
	aZ = *I(p.Add(a, u(h)))
	Fn9058(m, aZ)
	a = m.M
	*J(p.Add(a, u(h))) = 0
n:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	return 0
f:
	aR = *I(p.Add(a, u(l0)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 664, 4)))
	aT = m.T0[aS].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = aT
	Fn52178(m, 1210, 0, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	R = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(R)
	if R != 0 {
		T = 0
		goto o
	}
	aW = Fn9923(m, l0)
	a = m.M
	T = aW
o:
	e = T
	goto b
c:
	f = f + 1
	goto e
h:
	if g != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = f
	C = *I(p.Add(a, v(u(l0))+128))
	if f&3 == 2 {
		goto p
	}
	if C == 2 {
		goto q
	}
	ah = *I(p.Add(a, u(l0)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 664, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+64)) = aj
	Fn52178(m, 1210, 0, c+64)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	E = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(E)
	if E != 0 {
		F = 0
		goto r
	}
	am = Fn9923(m, l0)
	a = m.M
	F = am
r:
	e = F
	goto b
i:
	y = l | 32
	goto j
k:
	z = g | 32
	goto l
p:
	if C == 1 {
		s = d(0)
		goto d
	}
	aL = *I(p.Add(a, u(l0)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 664, 4)))
	aN = m.T0[aM].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = aN
	Fn52178(m, 1210, 0, c+16)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	P = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(P)
	if P != 0 {
		Q = 0
		goto s
	}
	aQ = Fn9923(m, l0)
	a = m.M
	Q = aQ
s:
	e = Q
	goto b
q:
	an = *I(p.Add(a, v(u(l0))+116))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 128, 4)))
	n = m.T0[ap].(func(*base.Module, i) d)(m, G)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(l0))+116))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(H)
	if H != 0 {
		e = 0
		goto b
	}
	if base.F64_le(n, d(0)) == 0 {
		goto t
	}
	at = *I(p.Add(a, u(l0)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 664, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+48)) = av
	Fn52178(m, 1210, 0, c+48)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	K = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(K)
	if K != 0 {
		L = 0
		goto u
	}
	ay = Fn9923(m, l0)
	a = m.M
	L = ay
u:
	e = L
	goto b
t:
	if f == 4 {
		s = n
		goto d
	}
	az = m.G1
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az+384)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 1516, 4)))
	if base.F64_gt(n, base.F64_convert_i32_u(aB)) == 0 {
		s = n
		goto d
	}
	aC = m.G1
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC+384)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 1516, 4)))
	aF = *I(p.Add(a, u(l0)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 664, 4)))
	aH = m.T0[aG].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+40)) = aH
	*I(p.Add(a, v(u(c))+36)) = aE
	*I(p.Add(a, v(u(c))+32)) = 412619
	Fn52178(m, 3134, 0, c+32)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	N = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(N)
	if N != 0 {
		O = 0
		goto v
	}
	aK = Fn9923(m, l0)
	a = m.M
	O = aK
v:
	e = O
	goto b
}
func Fn45333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var s, c, d, t, e, g, w, x, h, y, z, A, C, D, E, F i
	var k, l, G, H, K, L, N, O, P, n, o, Q, R, T, U, V i
	var q, W, X, Y, Z, aa, ab, ac, ad, ae, af, f, ag, ah, ai, aj i
	var r, ak, al, am, an, ao, ap, aq, ar, as i
	var at, au j
	_, _, _ = ae, ap, ar
	s = m.G0
	c = s - 224
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = 0
	d = Fn15420(m, c+28)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	e = 0
	*B(p.Add(a, v(u(c))+27)) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = e
	*J(p.Add(a, v(u(c))+8)) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	if g == e {
		h = e
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g+w*1200)), 100, 4)))
	h = x
e:
	*I(p.Add(a, v(u(c))+4)) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = l2
	*I(p.Add(a, v(u(c))+184)) = l1
	*I(p.Add(a, v(u(c))+176)) = l5
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = c + 27
	*I(p.Add(a, v(u(c))+188)) = c + 8
	*I(p.Add(a, v(u(c))+180)) = c + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4))) = 0
	Fn45335(m, c+176, c+220, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+216)) = 1
	Fn45335(m, c+176, c+216, l3+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+212)) = 2
	Fn45336(m, c+176, c+212, l3+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+208)) = 3
	Fn45335(m, c+176, c+208, l3+28)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+204)) = 4
	Fn45336(m, c+176, c+204, l3+40)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+200)) = 5
	Fn45335(m, c+176, c+200, l3+44)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = i(*B(p.Add(a, v(u(c))+27)))
	if F != 1 {
		goto f
	}
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(k)
	*B(p.Add(a, v(u(l5))+8)) = b(k)
	l = l0 + 4
	G = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < G {
		f = l
		goto d
	}
	H = *I(p.Add(a, v(u(c))+8))
	K = *I(p.Add(a, v(u(c))+12))
	Fn7948(m, l, H, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	ah = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < ah {
		goto g
	}
	ai = *I(p.Add(a, v(u(c))+8))
	aj = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
g:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = r
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(r+-12)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+ak)), 0, 4))) = al
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 9686584
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	if -1 < am {
		goto h
	}
	an = *I(p.Add(a, v(u(d))+36))
	ao = *I(p.Add(a, v(u(d))+44))
	Fn9018(m, an, ao&2147483647)
	a = m.M
h:
	*I(p.Add(a, v(u(d))+4)) = 9686480
	ap = Fn8423(m, d+8)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = Fn8075(m, d+56)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		m.G0 = c + 224
		return
	}
b:
	return
d:
	au = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = au
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4))) = ag
	goto c
a:
	aa = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < ab {
		goto i
	}
	ac = *I(p.Add(a, v(u(c))+8))
	ad = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
i:
	ae = Fn15421(m, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto b
f:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	m.T0[N].(func(*base.Module, i, i, i, i, i, i))(m, l4, l5, c+27, c+8, c+172, c+168)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = i(*B(p.Add(a, v(u(c))+27)))
	if P != 1 {
		goto j
	}
	n = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(n)
	*B(p.Add(a, v(u(l5))+8)) = b(n)
	o = l0 + 4
	Q = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < Q {
		f = o
		goto d
	}
	R = *I(p.Add(a, v(u(c))+8))
	T = *I(p.Add(a, v(u(c))+12))
	Fn7948(m, o, R, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
j:
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(V)
	q = l0 + 4
	W = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < W {
		f = q
		goto d
	}
	X = *I(p.Add(a, v(u(c))+8))
	Y = *I(p.Add(a, v(u(c))+12))
	Fn7948(m, q, X, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn45462(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, U, b, V, f, W, X, Y, C, Z, c, aa, ab, l, D, ac i
	var n, E, d, F, o, ad, ae, af, G, e, ag, q, r, ah, ai, s i
	var H, g, K, t, L, w, aj, x, y, ak, z, A, al, am, an, ao i
	var ap, aq, ar, as, at, N, au, av, O, P, aw, ax, ay, Q, R, S i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI i
	var T, aJ, aK, aL, aM, aN, aO, aP j
	_, _, _, _ = an, aq, aw, aA
	h = 0
	T = 0
	U = m.G0
	b = U - 128
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 4))) = h
	*J(p.Add(a, v(u(b))+64)) = T
	*I(p.Add(a, v(u(b))+108)) = h
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	f = Fn45500(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	aJ = *J(p.Add(a, v(u(l0))+48))
	*J(p.Add(a, v(u(b))+56)) = aJ
	aK = *J(p.Add(a, v(u(l0))+56))
	*J(p.Add(a, v(u(b))+48)) = aK
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 1432, 8)))
	X = *I(p.Add(a, v(u(l0))+76))
	Y = *I(p.Add(a, v(u(l0))+8))
	aM = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, v(u(b))+24)) = aM
	aN = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+16)) = aN
	C = Fn45044(m, X, f, b+24, b+16, Y, 2, b+124, b+64)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if C == 0 {
		goto g
	}
	c = Fn9626(m, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = 0
	D = Fn64572(m, ab, 65536, l, l)
	a = m.M
	if D == l {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 2
h:
	ac = *I(p.Add(a, u(c)))
	n = 0
	E = Fn64572(m, ac, 2, n, n)
	a = m.M
	if E == n {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 10405
i:
	d = 0
j:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[12]))), 0, 1))))
	if F == 47 {
		goto c
	}
	if F == 92 {
		goto c
	}
	d = d + -1
	goto j
k:
	aH = *I(p.Add(a, v(u(b))+68))
	if -1 < aH {
		goto l
	}
	aI = *I(p.Add(a, v(u(b))+72))
	Fn9058(m, aI)
	a = m.M
l:
	m.G0 = b + 128
	return R
a:
	aE = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	if -1 < aF {
		goto m
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	Fn9058(m, aG)
	a = m.M
m:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	return 0
d:
	S = *I(p.Add(a, v(u(l0))+76))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 1))))
	aA = Fn45046(m, S, f, Q, b+64, C, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*J(p.Add(a, v(u(f))+1432)) = aL
	aC = *I(p.Add(a, v(u(l0))+76))
	Fn45501(m, aC, f)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto k
n:
	aw = Fn9629(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, v(u(b))+124))
	Q = ay
	R = 4
	goto d
g:
	as = *I(p.Add(a, v(u(l0))+76))
	at = *I(p.Add(a, v(u(l0))+4))
	N = *I(p.Add(a, v(u(b))+124))
	au = Fn45495(m, as, at, N)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	O = 1
	if au == O {
		goto o
	}
	P = O
p:
	Q = N
	R = P
	goto d
c:
	o = 0
	if d != -18 {
		e = o
		goto b
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[13]))), 0, 1))))
	if ad != 112 {
		e = o
		goto b
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[14]))), 0, 1))))
	if ae != 108 {
		e = o
		goto b
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[15]))), 0, 1))))
	if af == 95 {
		goto q
	}
	G = 0
r:
	e = G
b:
	if e == 0 {
		goto e
	}
	ag = *I(p.Add(a, u(c)))
	q = 0
	r = Fn64572(m, ag, 512, q, q)
	a = m.M
	if r == q {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = e
	ah = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = ah
e:
	ai = *I(p.Add(a, u(c)))
	s = 0
	H = Fn64572(m, ai, 128, s, s)
	a = m.M
	if H == s {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = 445
s:
	g = 34
t:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[16]))), 0, 1))))
	if K == 47 {
		goto f
	}
	if K == 92 {
		goto f
	}
	t = -1
	L = g + t
	if L != t {
		g = L
		goto t
	}
	w = t
u:
	aj = *I(p.Add(a, u(c)))
	x = 0
	y = Fn64572(m, aj, 64, x, x)
	a = m.M
	if y == x {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 33 - w
	*I(p.Add(a, u(y))) = w + 515140
v:
	ak = *I(p.Add(a, u(c)))
	z = 0
	A = Fn64572(m, ak, 256, z, z)
	a = m.M
	if A == z {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 13
	*I(p.Add(a, u(A))) = 255860
w:
	al = *I(p.Add(a, v(u(l0))+48))
	am = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(b))+4)) = am
	*I(p.Add(a, u(b))) = al
	an = Fn9627(m, c, 10405, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto x
	}
	goto n
q:
	G = 305676
	goto r
x:
	ap = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = Fn9629(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto a
f:
	w = g
	goto u
o:
	P = 2
	goto p
}
func Fn46363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var U, c, f, w, x, V, W, y, X, Y, Z, aa, z, ab, ac, q i
	var ad, A, C, r, e, ae, g, af, ag, ah, ai, D, aj, ak, s, al i
	var am, an, E, ao, ap, aq, F, ar, as, at, au, d, av, aw, ax, G i
	var ay, az, aA, aB, l, aC, aD, n, aE, H, aF, J, aG, aH, aI, aJ i
	var aK, aL, aM, K, aN, aO, h, aP, t, L, aQ, aR, aS, aT, aU, N i
	var aV, aW, O, aX, aY, aZ, P, a0, a1, a2, a3, a4, a5, a6, a7, o i
	var Q, a8, R, T i
	var a9, ba j
	_, _, _, _, _, _ = Z, ao, at, aE, aG, a8
	U = m.G0
	c = U - 464
	m.G0 = c
	f = 0
d:
	w = c + 256 + f
	if f == 192 {
		goto e
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(x)
	if x != 0 {
		f = f + 1
		goto d
	}
f:
	W = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if W != 2 {
		goto g
	}
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 108, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 48, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i) i)(m, y, c+256)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
g:
	z = Fn9478(m, c+256)
	a = m.M
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 320, 4)))
	q = m.T0[ac].(func(*base.Module, i) i)(m, l5)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	C = *I(p.Add(a, u(q)))
	r = C
	e = C
h:
	if r == A {
		goto c
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = ae + 32
	af = Fn46362(m, c+256, z, l3, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto i
	}
	ah = *I(p.Add(a, u(l5)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+-48)), 0, 4)))
	D = l5 + ai
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 20, 4)))
	s = m.T0[ak].(func(*base.Module, i) i)(m, D)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if an < 0 {
		goto j
	}
	E = s
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = E
	ao = Fn9423(m, c+48, 193, 202486, c+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, k[17]))
	if aq != 2 {
		goto l
	}
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 108, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 48, 4)))
	at = m.T0[as].(func(*base.Module, i, i) i)(m, F, c+48)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
l:
	d = Fn11138(m, c+36, c+48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw+-48)), 0, 4)))
	G = g + ax
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 20, 4)))
	aA = m.T0[az].(func(*base.Module, i) i)(m, G)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	l = Fn16361(m, c+24, aA, z, -1, c+463)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	aE = base.B2i32(n < 0)
	if n < 0 {
		goto m
	}
	H = l
n:
	aF = *I(p.Add(a, v(u(c))+28))
	if n < 0 {
		goto o
	}
	J = n
p:
	aG = Fn12956(m, d, H, J)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto q
	}
	aL = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < aL {
		goto r
	}
	aM = *I(p.Add(a, u(l)))
	Fn9058(m, aM)
	a = m.M
r:
	K = 0
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if aO < K {
		goto s
	}
	h = d
t:
	if h == 0 {
		t = K
		goto u
	}
	aP = Fn9478(m, h)
	a = m.M
	t = aP
u:
	L = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 108, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 20, 4)))
	aS = m.T0[aR].(func(*base.Module, i, i, i, i, i) i)(m, L, h, h+t, 64, c+24)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	aU = *I(p.Add(a, v(u(c))+24))
	N = base.B2i32(t != aS) | base.B2i32(aU != 0)
	if N != 1 {
		goto v
	}
	aV = *I(p.Add(a, u(d)))
	aW = i(*S(p.Add(a, v(u(c))+47)))
	if aW < 0 {
		goto w
	}
	O = d
x:
	*I(p.Add(a, u(c))) = O
	Fn52178(m, 1059, 0, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
y:
	a6 = i(*S(p.Add(a, v(u(c))+47)))
	if -1 < a6 {
		goto z
	}
	a7 = *I(p.Add(a, u(d)))
	Fn9058(m, a7)
	a = m.M
z:
	if N != 0 {
		goto c
	}
i:
	o = *I(p.Add(a, v(u(q))+4))
	Q = e + 4
	a8 = base.B2i32(e == o)
	if e == o {
		goto A
	}
	R = Q
B:
	if e == o {
		goto C
	}
	T = Q
D:
	r = R
	e = T
	goto h
e:
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(V)
	goto f
a:
	return 0
c:
	m.G0 = c + 464
	return base.B2i32(r != A)
j:
	E = am
	goto k
b:
	a3 = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if -1 < a4 {
		goto E
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9058(m, a5)
	a = m.M
E:
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto a
q:
	aI = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < aJ {
		goto F
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, aK)
	a = m.M
F:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto b
m:
	H = aD
	goto n
o:
	J = aF
	goto p
s:
	h = aN
	goto t
v:
	aY = *I(p.Add(a, u(g)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY+-48)), 0, 4)))
	P = g + aZ
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 24, 4)))
	m.T0[a1].(func(*base.Module, i, i))(m, P, d)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	goto y
w:
	O = aV
	goto x
A:
	R = o
	goto B
C:
	T = e
	goto D
}
func Fn47867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, ae, b, af, ag, D, ah, E, ai, aj, ak, al, s, F, G, H i
	var h, am, e, K, L, N, O, an, ao, ap, aq, ar, as, at, au, P i
	var av, aw, c, ax, Q, ay, az, aA, aB, aC, aD, aE, aF, R, aG, t i
	var aH, aI, T, aJ, aK, V, aL, w, W, l, X, aM, Y, f, Z, aN i
	var aa, aO, aP, aQ, n, g, aR, aS, aT, aU, o, ab, aV, aW, aX, x i
	var aY, aZ, a0, ac, a1, a2, ad, a3, a4, a5, y, a6, a7, a8, d, z i
	var a9, ba, q i
	var r, A, bb, bc, bd, be j
	_, _, _, _, _, _, _ = af, aj, am, as, au, a4, a9
	C = 0
	ae = m.G0
	b = ae - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = C
	if l3 != 0 {
		goto j
	}
	af = Fn47844(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, u(l4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 120
	*I(p.Add(a, v(u(b))+20)) = 507941
	*I(p.Add(a, v(u(b))+16)) = 18388452
	D = 18388452
	ah = i(*B(p.Add(a, base.MemoryEA(m, 18388452, 0, 1))))
	if ah&15 != 0 {
		goto k
	}
	E = 0
	ai = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, D, i(4), 4))), base.Ui32(E), base.Ui32(i(10))))
	if ai == E {
		goto l
	}
k:
	aj = Fn9547(m, D, 0)
	a = m.M
l:
	al = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18388416, 4)))
	if s == al {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	if F == 0 {
		goto c
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	G = s + 36
	H = G
	h = F
m:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	am = base.B2i32(v(A) < v(r))
	if v(A) < v(r) {
		goto n
	}
	e = h
o:
	if v(A) < v(r) {
		goto p
	}
	K = 0
q:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h+K)), 0, 4)))
	if L != 0 {
		H = e
		h = L
		goto m
	}
	if e == G {
		goto c
	}
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(r) < v(bb) {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if N == 0 {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 64, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, O)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto r
	}
	*I(p.Add(a, u(l4))) = ap
c:
	au = Fn9550(m, 18388452)
	a = m.M
	P = 0
	av = *I(p.Add(a, u(l4)))
	if av != 0 {
		q = P
		goto f
	}
	aw = *I(p.Add(a, k[18]))
	if aw < 4 {
		q = P
		goto f
	}
s:
	c = Fn46828(m, b+16, l0, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Q = Fn48325(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, Q)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	Fn47144(m, c, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aE = Fn47146(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE != 0 {
		z = 1
		goto g
	}
	R = Fn48325(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	t = R + 312
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 312, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+-60)), 0, 4)))
	T = t + aI
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	V = m.T0[aK].(func(*base.Module, i) i)(m, T)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	w = c + 16
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 4, 4)))
	if W == 0 {
		goto h
	}
	l = W
	X = w
t:
	aM = Fn25398(m, l+16, V)
	a = m.M
	Y = base.I32_extend8_s(aM)
	if Y < 0 {
		goto u
	}
	f = l
v:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(Y)>>29)&4)), 0, 4)))
	if Z != 0 {
		l = Z
		X = f
		goto t
	}
	if f == w {
		goto h
	}
	aN = Fn25398(m, V, f+16)
	a = m.M
	if -1 < base.I32_extend8_s(aN) {
		aa = f
		goto w
	}
h:
	aa = w
w:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	aP = Fn47999(m, aO, l1, b+12)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto d
	}
	n = *I(p.Add(a, v(u(b))+12))
	if aP != 0 {
		d = 1
		goto e
	}
	g = 0
	*I(p.Add(a, v(u(b))+8)) = g
	if n == g {
		d = g
		goto e
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 56, 4)))
	aT = m.T0[aS].(func(*base.Module, i, i, i, i) i)(m, t, c, n, b+8)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto d
	}
	if aT != 0 {
		goto i
	}
	o = *I(p.Add(a, v(u(b))+8))
	if o == 0 {
		d = g
		goto e
	}
	ab = Fn8999(m, o, 10282852, 11026596, -1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto d
	}
	*I(p.Add(a, u(l4))) = ab
	if ab != 0 {
		d = g
		goto e
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 20, 4)))
	x = m.T0[aX].(func(*base.Module, i) i)(m, o)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto d
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if a0 < 0 {
		goto x
	}
	ac = x
y:
	*I(p.Add(a, u(b))) = ac
	Fn52178(m, 3506, 0, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto d
	}
	y = *I(p.Add(a, v(u(b))+8))
	if y == 0 {
		goto i
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 8, 4)))
	m.T0[a7].(func(*base.Module, i))(m, y)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
i:
	d = 1
e:
	if n == 0 {
		z = d
		goto g
	}
	Fn9018(m, n, 4)
	a = m.M
	z = d
g:
	a9 = Fn46829(m, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	q = z
f:
	m.G0 = b + 64
	return q
j:
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if ak < 4 {
		q = C
		goto f
	}
	goto s
a:
	return 0
n:
	e = H
	goto o
p:
	K = 4
	goto q
r:
	ar = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	as = Fn12971(m, b+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
b:
	a3 = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a4 = Fn46829(m, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto a
u:
	f = X
	goto v
d:
	a2 = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if ad == 0 {
		goto z
	}
	Fn9018(m, ad, 4)
	a = m.M
z:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto b
x:
	ac = aZ
	goto y
}
func Fn47872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, ae, b, af, ag, D, ah, E, ai, aj, ak, al, s, F, G, H i
	var h, am, e, K, L, N, O, an, ao, ap, aq, ar, as, at, au, P i
	var av, aw, c, ax, Q, ay, az, aA, aB, aC, aD, aE, aF, R, aG, t i
	var aH, aI, T, aJ, aK, V, aL, w, W, l, X, aM, Y, f, Z, aN i
	var aa, aO, aP, aQ, n, g, aR, aS, aT, aU, o, ab, aV, aW, aX, x i
	var aY, aZ, a0, ac, a1, a2, ad, a3, a4, a5, y, a6, a7, a8, d, z i
	var a9, ba, q i
	var r, A, bb, bc, bd, be j
	_, _, _, _, _, _, _ = af, aj, am, as, au, a4, a9
	C = 0
	ae = m.G0
	b = ae - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = C
	if l3 != 0 {
		goto j
	}
	af = Fn47844(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, u(l4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 120
	*I(p.Add(a, v(u(b))+20)) = 507941
	*I(p.Add(a, v(u(b))+16)) = 18388452
	D = 18388452
	ah = i(*B(p.Add(a, base.MemoryEA(m, 18388452, 0, 1))))
	if ah&15 != 0 {
		goto k
	}
	E = 0
	ai = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, D, i(4), 4))), base.Ui32(E), base.Ui32(i(10))))
	if ai == E {
		goto l
	}
k:
	aj = Fn9547(m, D, 0)
	a = m.M
l:
	al = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18388420, 4)))
	if s == al {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	if F == 0 {
		goto c
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	G = s + 36
	H = G
	h = F
m:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	am = base.B2i32(v(A) < v(r))
	if v(A) < v(r) {
		goto n
	}
	e = h
o:
	if v(A) < v(r) {
		goto p
	}
	K = 0
q:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h+K)), 0, 4)))
	if L != 0 {
		H = e
		h = L
		goto m
	}
	if e == G {
		goto c
	}
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(r) < v(bb) {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if N == 0 {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 64, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, O)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto r
	}
	*I(p.Add(a, u(l4))) = ap
c:
	au = Fn9550(m, 18388452)
	a = m.M
	P = 0
	av = *I(p.Add(a, u(l4)))
	if av != 0 {
		q = P
		goto f
	}
	aw = *I(p.Add(a, k[18]))
	if aw < 4 {
		q = P
		goto f
	}
s:
	c = Fn46828(m, b+16, l0, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Q = Fn48375(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, Q)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	Fn47144(m, c, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aE = Fn47146(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE != 0 {
		z = 1
		goto g
	}
	R = Fn48375(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	t = R + 312
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 312, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+-60)), 0, 4)))
	T = t + aI
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	V = m.T0[aK].(func(*base.Module, i) i)(m, T)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	w = c + 16
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 4, 4)))
	if W == 0 {
		goto h
	}
	l = W
	X = w
t:
	aM = Fn25398(m, l+16, V)
	a = m.M
	Y = base.I32_extend8_s(aM)
	if Y < 0 {
		goto u
	}
	f = l
v:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(Y)>>29)&4)), 0, 4)))
	if Z != 0 {
		l = Z
		X = f
		goto t
	}
	if f == w {
		goto h
	}
	aN = Fn25398(m, V, f+16)
	a = m.M
	if -1 < base.I32_extend8_s(aN) {
		aa = f
		goto w
	}
h:
	aa = w
w:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	aP = Fn47999(m, aO, l1, b+12)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto d
	}
	n = *I(p.Add(a, v(u(b))+12))
	if aP != 0 {
		d = 1
		goto e
	}
	g = 0
	*I(p.Add(a, v(u(b))+8)) = g
	if n == g {
		d = g
		goto e
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 56, 4)))
	aT = m.T0[aS].(func(*base.Module, i, i, i, i) i)(m, t, c, n, b+8)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto d
	}
	if aT != 0 {
		goto i
	}
	o = *I(p.Add(a, v(u(b))+8))
	if o == 0 {
		d = g
		goto e
	}
	ab = Fn8999(m, o, 10282852, 11026636, -1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto d
	}
	*I(p.Add(a, u(l4))) = ab
	if ab != 0 {
		d = g
		goto e
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 20, 4)))
	x = m.T0[aX].(func(*base.Module, i) i)(m, o)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto d
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if a0 < 0 {
		goto x
	}
	ac = x
y:
	*I(p.Add(a, u(b))) = ac
	Fn52178(m, 3506, 0, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto d
	}
	y = *I(p.Add(a, v(u(b))+8))
	if y == 0 {
		goto i
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 8, 4)))
	m.T0[a7].(func(*base.Module, i))(m, y)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
i:
	d = 1
e:
	if n == 0 {
		z = d
		goto g
	}
	Fn9018(m, n, 4)
	a = m.M
	z = d
g:
	a9 = Fn46829(m, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	q = z
f:
	m.G0 = b + 64
	return q
j:
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if ak < 4 {
		q = C
		goto f
	}
	goto s
a:
	return 0
n:
	e = H
	goto o
p:
	K = 4
	goto q
r:
	ar = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	as = Fn12971(m, b+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
b:
	a3 = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a4 = Fn46829(m, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto a
u:
	f = X
	goto v
d:
	a2 = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if ad == 0 {
		goto z
	}
	Fn9018(m, ad, 4)
	a = m.M
z:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto b
x:
	ac = aZ
	goto y
}
func Fn47883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, ae, b, af, ag, D, ah, E, ai, aj, ak, al, s, F, G, H i
	var h, am, e, K, L, N, O, an, ao, ap, aq, ar, as, at, au, P i
	var av, aw, c, ax, Q, ay, az, aA, aB, aC, aD, aE, aF, R, aG, t i
	var aH, aI, T, aJ, aK, V, aL, w, W, l, X, aM, Y, f, Z, aN i
	var aa, aO, aP, aQ, n, g, aR, aS, aT, aU, o, ab, aV, aW, aX, x i
	var aY, aZ, a0, ac, a1, a2, ad, a3, a4, a5, y, a6, a7, a8, d, z i
	var a9, ba, q i
	var r, A, bb, bc, bd, be j
	_, _, _, _, _, _, _ = af, aj, am, as, au, a4, a9
	C = 0
	ae = m.G0
	b = ae - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = C
	if l3 != 0 {
		goto j
	}
	af = Fn47844(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, u(l4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 120
	*I(p.Add(a, v(u(b))+20)) = 507941
	*I(p.Add(a, v(u(b))+16)) = 18388452
	D = 18388452
	ah = i(*B(p.Add(a, base.MemoryEA(m, 18388452, 0, 1))))
	if ah&15 != 0 {
		goto k
	}
	E = 0
	ai = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, D, i(4), 4))), base.Ui32(E), base.Ui32(i(10))))
	if ai == E {
		goto l
	}
k:
	aj = Fn9547(m, D, 0)
	a = m.M
l:
	al = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18388428, 4)))
	if s == al {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	if F == 0 {
		goto c
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	G = s + 36
	H = G
	h = F
m:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	am = base.B2i32(v(A) < v(r))
	if v(A) < v(r) {
		goto n
	}
	e = h
o:
	if v(A) < v(r) {
		goto p
	}
	K = 0
q:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h+K)), 0, 4)))
	if L != 0 {
		H = e
		h = L
		goto m
	}
	if e == G {
		goto c
	}
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(r) < v(bb) {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if N == 0 {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 276, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, O)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto r
	}
	*I(p.Add(a, u(l4))) = ap
c:
	au = Fn9550(m, 18388452)
	a = m.M
	P = 0
	av = *I(p.Add(a, u(l4)))
	if av != 0 {
		q = P
		goto f
	}
	aw = *I(p.Add(a, k[18]))
	if aw < 4 {
		q = P
		goto f
	}
s:
	c = Fn46828(m, b+16, l0, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Q = Fn48421(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, Q)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	Fn47144(m, c, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aE = Fn47146(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE != 0 {
		z = 1
		goto g
	}
	R = Fn48421(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	t = R + 312
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 312, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+-60)), 0, 4)))
	T = t + aI
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	V = m.T0[aK].(func(*base.Module, i) i)(m, T)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	w = c + 16
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 4, 4)))
	if W == 0 {
		goto h
	}
	l = W
	X = w
t:
	aM = Fn25398(m, l+16, V)
	a = m.M
	Y = base.I32_extend8_s(aM)
	if Y < 0 {
		goto u
	}
	f = l
v:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(Y)>>29)&4)), 0, 4)))
	if Z != 0 {
		l = Z
		X = f
		goto t
	}
	if f == w {
		goto h
	}
	aN = Fn25398(m, V, f+16)
	a = m.M
	if -1 < base.I32_extend8_s(aN) {
		aa = f
		goto w
	}
h:
	aa = w
w:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	aP = Fn47999(m, aO, l1, b+12)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto d
	}
	n = *I(p.Add(a, v(u(b))+12))
	if aP != 0 {
		d = 1
		goto e
	}
	g = 0
	*I(p.Add(a, v(u(b))+8)) = g
	if n == g {
		d = g
		goto e
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 56, 4)))
	aT = m.T0[aS].(func(*base.Module, i, i, i, i) i)(m, t, c, n, b+8)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto d
	}
	if aT != 0 {
		goto i
	}
	o = *I(p.Add(a, v(u(b))+8))
	if o == 0 {
		d = g
		goto e
	}
	ab = Fn8999(m, o, 10282852, 11026676, -1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto d
	}
	*I(p.Add(a, u(l4))) = ab
	if ab != 0 {
		d = g
		goto e
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 20, 4)))
	x = m.T0[aX].(func(*base.Module, i) i)(m, o)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto d
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if a0 < 0 {
		goto x
	}
	ac = x
y:
	*I(p.Add(a, u(b))) = ac
	Fn52178(m, 3506, 0, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto d
	}
	y = *I(p.Add(a, v(u(b))+8))
	if y == 0 {
		goto i
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 8, 4)))
	m.T0[a7].(func(*base.Module, i))(m, y)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
i:
	d = 1
e:
	if n == 0 {
		z = d
		goto g
	}
	Fn9018(m, n, 4)
	a = m.M
	z = d
g:
	a9 = Fn46829(m, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	q = z
f:
	m.G0 = b + 64
	return q
j:
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if ak < 4 {
		q = C
		goto f
	}
	goto s
a:
	return 0
n:
	e = H
	goto o
p:
	K = 4
	goto q
r:
	ar = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	as = Fn12971(m, b+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
b:
	a3 = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a4 = Fn46829(m, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto a
u:
	f = X
	goto v
d:
	a2 = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if ad == 0 {
		goto z
	}
	Fn9018(m, ad, 4)
	a = m.M
z:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto b
x:
	ac = aZ
	goto y
}
func Fn47889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, ae, b, af, ag, D, ah, E, ai, aj, ak, al, s, F, G, H i
	var h, am, e, K, L, N, O, an, ao, ap, aq, ar, as, at, au, P i
	var av, aw, c, ax, Q, ay, az, aA, aB, aC, aD, aE, aF, R, aG, t i
	var aH, aI, T, aJ, aK, V, aL, w, W, l, X, aM, Y, f, Z, aN i
	var aa, aO, aP, aQ, n, g, aR, aS, aT, aU, o, ab, aV, aW, aX, x i
	var aY, aZ, a0, ac, a1, a2, ad, a3, a4, a5, y, a6, a7, a8, d, z i
	var a9, ba, q i
	var r, A, bb, bc, bd, be j
	_, _, _, _, _, _, _ = af, aj, am, as, au, a4, a9
	C = 0
	ae = m.G0
	b = ae - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = C
	if l3 != 0 {
		goto j
	}
	af = Fn47844(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, u(l4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 120
	*I(p.Add(a, v(u(b))+20)) = 507941
	*I(p.Add(a, v(u(b))+16)) = 18388452
	D = 18388452
	ah = i(*B(p.Add(a, base.MemoryEA(m, 18388452, 0, 1))))
	if ah&15 != 0 {
		goto k
	}
	E = 0
	ai = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, D, i(4), 4))), base.Ui32(E), base.Ui32(i(10))))
	if ai == E {
		goto l
	}
k:
	aj = Fn9547(m, D, 0)
	a = m.M
l:
	al = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18388432, 4)))
	if s == al {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	if F == 0 {
		goto c
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	G = s + 36
	H = G
	h = F
m:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	am = base.B2i32(v(A) < v(r))
	if v(A) < v(r) {
		goto n
	}
	e = h
o:
	if v(A) < v(r) {
		goto p
	}
	K = 0
q:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h+K)), 0, 4)))
	if L != 0 {
		H = e
		h = L
		goto m
	}
	if e == G {
		goto c
	}
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(r) < v(bb) {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if N == 0 {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 80, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, O)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto r
	}
	*I(p.Add(a, u(l4))) = ap
c:
	au = Fn9550(m, 18388452)
	a = m.M
	P = 0
	av = *I(p.Add(a, u(l4)))
	if av != 0 {
		q = P
		goto f
	}
	aw = *I(p.Add(a, k[18]))
	if aw < 4 {
		q = P
		goto f
	}
s:
	c = Fn46828(m, b+16, l0, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Q = Fn48490(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, Q)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	Fn47144(m, c, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aE = Fn47146(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE != 0 {
		z = 1
		goto g
	}
	R = Fn48490(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	t = R + 312
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 312, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+-60)), 0, 4)))
	T = t + aI
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	V = m.T0[aK].(func(*base.Module, i) i)(m, T)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	w = c + 16
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 4, 4)))
	if W == 0 {
		goto h
	}
	l = W
	X = w
t:
	aM = Fn25398(m, l+16, V)
	a = m.M
	Y = base.I32_extend8_s(aM)
	if Y < 0 {
		goto u
	}
	f = l
v:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(Y)>>29)&4)), 0, 4)))
	if Z != 0 {
		l = Z
		X = f
		goto t
	}
	if f == w {
		goto h
	}
	aN = Fn25398(m, V, f+16)
	a = m.M
	if -1 < base.I32_extend8_s(aN) {
		aa = f
		goto w
	}
h:
	aa = w
w:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	aP = Fn47999(m, aO, l1, b+12)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto d
	}
	n = *I(p.Add(a, v(u(b))+12))
	if aP != 0 {
		d = 1
		goto e
	}
	g = 0
	*I(p.Add(a, v(u(b))+8)) = g
	if n == g {
		d = g
		goto e
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 56, 4)))
	aT = m.T0[aS].(func(*base.Module, i, i, i, i) i)(m, t, c, n, b+8)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto d
	}
	if aT != 0 {
		goto i
	}
	o = *I(p.Add(a, v(u(b))+8))
	if o == 0 {
		d = g
		goto e
	}
	ab = Fn8999(m, o, 10282852, 11026712, -1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto d
	}
	*I(p.Add(a, u(l4))) = ab
	if ab != 0 {
		d = g
		goto e
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 20, 4)))
	x = m.T0[aX].(func(*base.Module, i) i)(m, o)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto d
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if a0 < 0 {
		goto x
	}
	ac = x
y:
	*I(p.Add(a, u(b))) = ac
	Fn52178(m, 3506, 0, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto d
	}
	y = *I(p.Add(a, v(u(b))+8))
	if y == 0 {
		goto i
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 8, 4)))
	m.T0[a7].(func(*base.Module, i))(m, y)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
i:
	d = 1
e:
	if n == 0 {
		z = d
		goto g
	}
	Fn9018(m, n, 4)
	a = m.M
	z = d
g:
	a9 = Fn46829(m, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	q = z
f:
	m.G0 = b + 64
	return q
j:
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if ak < 4 {
		q = C
		goto f
	}
	goto s
a:
	return 0
n:
	e = H
	goto o
p:
	K = 4
	goto q
r:
	ar = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	as = Fn12971(m, b+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
b:
	a3 = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a4 = Fn46829(m, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto a
u:
	f = X
	goto v
d:
	a2 = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if ad == 0 {
		goto z
	}
	Fn9018(m, ad, 4)
	a = m.M
z:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto b
x:
	ac = aZ
	goto y
}
func Fn47905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, ae, b, af, ag, D, ah, E, ai, aj, ak, al, s, F, G, H i
	var h, am, e, K, L, N, O, an, ao, ap, aq, ar, as, at, au, P i
	var av, aw, c, ax, Q, ay, az, aA, aB, aC, aD, aE, aF, R, aG, t i
	var aH, aI, T, aJ, aK, V, aL, w, W, l, X, aM, Y, f, Z, aN i
	var aa, aO, aP, aQ, n, g, aR, aS, aT, aU, o, ab, aV, aW, aX, x i
	var aY, aZ, a0, ac, a1, a2, ad, a3, a4, a5, y, a6, a7, a8, d, z i
	var a9, ba, q i
	var r, A, bb, bc, bd, be j
	_, _, _, _, _, _, _ = af, aj, am, as, au, a4, a9
	C = 0
	ae = m.G0
	b = ae - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = C
	if l3 != 0 {
		goto j
	}
	af = Fn47844(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, u(l4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 120
	*I(p.Add(a, v(u(b))+20)) = 507941
	*I(p.Add(a, v(u(b))+16)) = 18388452
	D = 18388452
	ah = i(*B(p.Add(a, base.MemoryEA(m, 18388452, 0, 1))))
	if ah&15 != 0 {
		goto k
	}
	E = 0
	ai = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, D, i(4), 4))), base.Ui32(E), base.Ui32(i(10))))
	if ai == E {
		goto l
	}
k:
	aj = Fn9547(m, D, 0)
	a = m.M
l:
	al = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18388440, 4)))
	if s == al {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	if F == 0 {
		goto c
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	G = s + 36
	H = G
	h = F
m:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	am = base.B2i32(v(A) < v(r))
	if v(A) < v(r) {
		goto n
	}
	e = h
o:
	if v(A) < v(r) {
		goto p
	}
	K = 0
q:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h+K)), 0, 4)))
	if L != 0 {
		H = e
		h = L
		goto m
	}
	if e == G {
		goto c
	}
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(r) < v(bb) {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if N == 0 {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 144, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, O)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto r
	}
	*I(p.Add(a, u(l4))) = ap
c:
	au = Fn9550(m, 18388452)
	a = m.M
	P = 0
	av = *I(p.Add(a, u(l4)))
	if av != 0 {
		q = P
		goto f
	}
	aw = *I(p.Add(a, k[18]))
	if aw < 4 {
		q = P
		goto f
	}
s:
	c = Fn46828(m, b+16, l0, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Q = Fn48507(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, Q)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	Fn47144(m, c, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aE = Fn47146(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE != 0 {
		z = 1
		goto g
	}
	R = Fn48507(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	t = R + 312
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 312, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+-60)), 0, 4)))
	T = t + aI
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	V = m.T0[aK].(func(*base.Module, i) i)(m, T)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	w = c + 16
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 4, 4)))
	if W == 0 {
		goto h
	}
	l = W
	X = w
t:
	aM = Fn25398(m, l+16, V)
	a = m.M
	Y = base.I32_extend8_s(aM)
	if Y < 0 {
		goto u
	}
	f = l
v:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(Y)>>29)&4)), 0, 4)))
	if Z != 0 {
		l = Z
		X = f
		goto t
	}
	if f == w {
		goto h
	}
	aN = Fn25398(m, V, f+16)
	a = m.M
	if -1 < base.I32_extend8_s(aN) {
		aa = f
		goto w
	}
h:
	aa = w
w:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	aP = Fn47999(m, aO, l1, b+12)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto d
	}
	n = *I(p.Add(a, v(u(b))+12))
	if aP != 0 {
		d = 1
		goto e
	}
	g = 0
	*I(p.Add(a, v(u(b))+8)) = g
	if n == g {
		d = g
		goto e
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 56, 4)))
	aT = m.T0[aS].(func(*base.Module, i, i, i, i) i)(m, t, c, n, b+8)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto d
	}
	if aT != 0 {
		goto i
	}
	o = *I(p.Add(a, v(u(b))+8))
	if o == 0 {
		d = g
		goto e
	}
	ab = Fn8999(m, o, 10282852, 11023136, -1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto d
	}
	*I(p.Add(a, u(l4))) = ab
	if ab != 0 {
		d = g
		goto e
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 20, 4)))
	x = m.T0[aX].(func(*base.Module, i) i)(m, o)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto d
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if a0 < 0 {
		goto x
	}
	ac = x
y:
	*I(p.Add(a, u(b))) = ac
	Fn52178(m, 3506, 0, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto d
	}
	y = *I(p.Add(a, v(u(b))+8))
	if y == 0 {
		goto i
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 8, 4)))
	m.T0[a7].(func(*base.Module, i))(m, y)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
i:
	d = 1
e:
	if n == 0 {
		z = d
		goto g
	}
	Fn9018(m, n, 4)
	a = m.M
	z = d
g:
	a9 = Fn46829(m, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	q = z
f:
	m.G0 = b + 64
	return q
j:
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if ak < 4 {
		q = C
		goto f
	}
	goto s
a:
	return 0
n:
	e = H
	goto o
p:
	K = 4
	goto q
r:
	ar = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	as = Fn12971(m, b+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
b:
	a3 = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a4 = Fn46829(m, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto a
u:
	f = X
	goto v
d:
	a2 = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if ad == 0 {
		goto z
	}
	Fn9018(m, ad, 4)
	a = m.M
z:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto b
x:
	ac = aZ
	goto y
}
func Fn47909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, ae, b, af, ag, D, ah, E, ai, aj, ak, al, s, F, G, H i
	var h, am, e, K, L, N, O, an, ao, ap, aq, ar, as, at, au, P i
	var av, aw, c, ax, Q, ay, az, aA, aB, aC, aD, aE, aF, R, aG, t i
	var aH, aI, T, aJ, aK, V, aL, w, W, l, X, aM, Y, f, Z, aN i
	var aa, aO, aP, aQ, n, g, aR, aS, aT, aU, o, ab, aV, aW, aX, x i
	var aY, aZ, a0, ac, a1, a2, ad, a3, a4, a5, y, a6, a7, a8, d, z i
	var a9, ba, q i
	var r, A, bb, bc, bd, be j
	_, _, _, _, _, _, _ = af, aj, am, as, au, a4, a9
	C = 0
	ae = m.G0
	b = ae - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = C
	if l3 != 0 {
		goto j
	}
	af = Fn47844(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, u(l4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 120
	*I(p.Add(a, v(u(b))+20)) = 507941
	*I(p.Add(a, v(u(b))+16)) = 18388452
	D = 18388452
	ah = i(*B(p.Add(a, base.MemoryEA(m, 18388452, 0, 1))))
	if ah&15 != 0 {
		goto k
	}
	E = 0
	ai = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, D, i(4), 4))), base.Ui32(E), base.Ui32(i(10))))
	if ai == E {
		goto l
	}
k:
	aj = Fn9547(m, D, 0)
	a = m.M
l:
	al = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18388444, 4)))
	if s == al {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	if F == 0 {
		goto c
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	G = s + 36
	H = G
	h = F
m:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	am = base.B2i32(v(A) < v(r))
	if v(A) < v(r) {
		goto n
	}
	e = h
o:
	if v(A) < v(r) {
		goto p
	}
	K = 0
q:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h+K)), 0, 4)))
	if L != 0 {
		H = e
		h = L
		goto m
	}
	if e == G {
		goto c
	}
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	if v(r) < v(bb) {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if N == 0 {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 192, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, O)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto r
	}
	*I(p.Add(a, u(l4))) = ap
c:
	au = Fn9550(m, 18388452)
	a = m.M
	P = 0
	av = *I(p.Add(a, u(l4)))
	if av != 0 {
		q = P
		goto f
	}
	aw = *I(p.Add(a, k[18]))
	if aw < 4 {
		q = P
		goto f
	}
s:
	c = Fn46828(m, b+16, l0, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Q = Fn48515(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, Q)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	Fn47144(m, c, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aE = Fn47146(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE != 0 {
		z = 1
		goto g
	}
	R = Fn48515(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	t = R + 312
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 312, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+-60)), 0, 4)))
	T = t + aI
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	V = m.T0[aK].(func(*base.Module, i) i)(m, T)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	w = c + 16
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 4, 4)))
	if W == 0 {
		goto h
	}
	l = W
	X = w
t:
	aM = Fn25398(m, l+16, V)
	a = m.M
	Y = base.I32_extend8_s(aM)
	if Y < 0 {
		goto u
	}
	f = l
v:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(Y)>>29)&4)), 0, 4)))
	if Z != 0 {
		l = Z
		X = f
		goto t
	}
	if f == w {
		goto h
	}
	aN = Fn25398(m, V, f+16)
	a = m.M
	if -1 < base.I32_extend8_s(aN) {
		aa = f
		goto w
	}
h:
	aa = w
w:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	aP = Fn47999(m, aO, l1, b+12)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto d
	}
	n = *I(p.Add(a, v(u(b))+12))
	if aP != 0 {
		d = 1
		goto e
	}
	g = 0
	*I(p.Add(a, v(u(b))+8)) = g
	if n == g {
		d = g
		goto e
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 56, 4)))
	aT = m.T0[aS].(func(*base.Module, i, i, i, i) i)(m, t, c, n, b+8)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto d
	}
	if aT != 0 {
		goto i
	}
	o = *I(p.Add(a, v(u(b))+8))
	if o == 0 {
		d = g
		goto e
	}
	ab = Fn8999(m, o, 10282852, 11027184, -1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto d
	}
	*I(p.Add(a, u(l4))) = ab
	if ab != 0 {
		d = g
		goto e
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 20, 4)))
	x = m.T0[aX].(func(*base.Module, i) i)(m, o)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto d
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if a0 < 0 {
		goto x
	}
	ac = x
y:
	*I(p.Add(a, u(b))) = ac
	Fn52178(m, 3506, 0, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto d
	}
	y = *I(p.Add(a, v(u(b))+8))
	if y == 0 {
		goto i
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 8, 4)))
	m.T0[a7].(func(*base.Module, i))(m, y)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
i:
	d = 1
e:
	if n == 0 {
		z = d
		goto g
	}
	Fn9018(m, n, 4)
	a = m.M
	z = d
g:
	a9 = Fn46829(m, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	q = z
f:
	m.G0 = b + 64
	return q
j:
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if ak < 4 {
		q = C
		goto f
	}
	goto s
a:
	return 0
n:
	e = H
	goto o
p:
	K = 4
	goto q
r:
	ar = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	as = Fn12971(m, b+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
b:
	a3 = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a4 = Fn46829(m, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto a
u:
	f = X
	goto v
d:
	a2 = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if ad == 0 {
		goto z
	}
	Fn9018(m, ad, 4)
	a = m.M
z:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto b
x:
	ac = aZ
	goto y
}
func Fn50241(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, c, s, f, t, w, x, y, g, z, A, B, C, D, E i
	var F, G, H, h, K, L, k, N, O, P, Q, R, T, U, V, W i
	var X, Y, d, Z, l, aa, n, ab, ac, ad, ae, af, ag, ah, ai, e i
	var aj, o, ak, q, al, am, an, ao, ap, aq, ar, as, at, au, av, aw i
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM i
	var aN, aO, aP, aQ, aR, aS, aT i
	var aU, aV, aW, aX, aY, aZ, a0 j
	_, _, _, _, _, _, _ = Z, aj, at, aF, aJ, aQ, aS
	r = m.G0
	b = r - 176
	m.G0 = b
	c = Fn23158(m, b+28)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	f = c + 8
	t = Fn9639(m, f, 1509371, 26)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn9639(m, t, 1547737, 19)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 60, 4)))
	aU = m.T0[A].(func(*base.Module, i) j)(m, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn8127(m, x, aU)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn9639(m, C, 1536637, 3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9639(m, E, 1547706, 15)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+-48)), 0, 4)))
	k = h + L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	aV = m.T0[O].(func(*base.Module, i) j)(m, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn8127(m, G, aV)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = Fn9639(m, Q, 1536637, 3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn9639(m, T, 1512649, 10)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn46547(m, b+16, l0+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	Z = base.B2i32(d < 0)
	if d < 0 {
		goto e
	}
	l = b + 16
f:
	aa = *I(p.Add(a, v(u(b))+20))
	if d < 0 {
		goto g
	}
	n = d
h:
	ab = Fn9639(m, V, l, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = Fn9639(m, ab, 1536772, 2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = Fn9639(m, ad, 1528814, 18)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	Fn46547(m, b+4, l0+40)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = *I(p.Add(a, v(u(b))+4))
	e = i(*S(p.Add(a, v(u(b))+15)))
	aj = base.B2i32(e < 0)
	if e < 0 {
		goto i
	}
	o = b + 4
j:
	ak = *I(p.Add(a, v(u(b))+8))
	if e < 0 {
		goto k
	}
	q = e
l:
	al = Fn9639(m, af, o, q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	an = Fn9639(m, al, 1536772, 2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	ap = Fn9639(m, an, 1547664, 19)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	ar = Fn8127(m, ap, aW)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	at = Fn9639(m, ar, 10485, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	aB = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < aB {
		goto m
	}
	aC = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, aC)
	a = m.M
m:
	aD = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < aD {
		goto n
	}
	aE = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, aE)
	a = m.M
n:
	aF = Fn9639(m, f, 10484, 2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn23159(m, b+16, c+12, b+4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < aL {
		goto o
	}
	aM = *I(p.Add(a, u(l1)))
	Fn9058(m, aM)
	a = m.M
o:
	a0 = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(l1))) = a0
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4))) = aN
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 10274716
	*I(p.Add(a, u(c))) = 10274676
	*I(p.Add(a, v(u(c))+12)) = 10275044
	*I(p.Add(a, v(u(c))+8)) = 10274696
	aO = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < aO {
		goto p
	}
	aP = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, aP)
	a = m.M
p:
	*I(p.Add(a, v(u(c))+12)) = 9686480
	aQ = Fn8423(m, c+16)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto d
	}
	aS = Fn8075(m, c+64)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto d
	}
	m.G0 = b + 176
	return
a:
	aI = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aJ = Fn23160(m, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
d:
	return
b:
	ay = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < az {
		goto q
	}
	aA = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, aA)
	a = m.M
q:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto a
e:
	l = Y
	goto f
g:
	n = aa
	goto h
c:
	av = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < aw {
		goto r
	}
	ax = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, ax)
	a = m.M
r:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto b
i:
	o = ai
	goto j
k:
	q = ak
	goto l
}
func Fn51310(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, g, c, K, an, L, N, ao, n, o, ap, O, P, Q, aq, q i
	var r, R, S, T, U, b, ar, f, as, e, h, s, V, at, W, X i
	var au, Y, Z, t, av, d, aw, ax, aa, w, x, ay, az, y, z, k i
	var ab, A, B, ac, aA, ad, ae, af, aB, aC, aD, ag, C, D, aE, aF i
	var l, ah, aG, aH, ai, aI, aJ, aK, aj, E, ak, F, aL, al, G, H i
	var aM i
	var aN, aO, aP j
	am = m.G0
	g = am - 48
	m.G0 = g
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(K) <= u(c) {
		goto d
	}
	if l1 != c {
		goto e
	}
	*I(p.Add(a, v(u(l0))+4)) = c + 4
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = an
b:
	m.G0 = g + 48
	return
d:
	q = *I(p.Add(a, u(l0)))
	r = (c-q)>>2 + 1
	if 1073741824 <= u(r) {
		goto f
	}
	R = K - q
	S = R >> 1
	if u(r) < u(S) {
		goto g
	}
	T = r
h:
	if u(R) < 2147483644 {
		goto i
	}
	U = 1073741823
j:
	b = Fn46128(m, g+8, U, (l1-q)>>2, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if f != as {
		l = f
		goto c
	}
	e = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, u(b)))
	if u(e) <= u(h) {
		goto k
	}
	s = f - e
	V = 2
	at = base.I32_div_s((e-h)>>(uint(V)%32)+1, i(-2))
	W = at << (uint(V) % 32)
	X = e + W
	if f == e {
		Y = e
		goto l
	}
	if s == 0 {
		goto m
	}
	base.MemoryCopy(m, X, e, s)
m:
	au = *I(p.Add(a, v(u(b))+4))
	Y = au
l:
	*I(p.Add(a, v(u(b))+4)) = Y + W
	l = X + s
c:
	ah = l + 4
	*I(p.Add(a, v(u(b))+8)) = ah
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = aG
	aH = *I(p.Add(a, v(u(l0))+4))
	ai = aH - l1
	if ai == 0 {
		goto n
	}
	base.MemoryCopy(m, ah, l1, ai)
n:
	aI = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = l1
	aJ = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = aJ + (aI - l1)
	aK = *I(p.Add(a, v(u(b))+4))
	aj = *I(p.Add(a, u(l0)))
	E = l1 - aj
	ak = aK - E
	if E == 0 {
		goto o
	}
	base.MemoryCopy(m, ak, aj, E)
o:
	F = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = F
	*I(p.Add(a, u(l0))) = ak
	aP = *J(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = F
	aL = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = aP
	*I(p.Add(a, v(u(b))+12)) = aL
	*I(p.Add(a, u(b))) = F
	al = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(b))+8))
	if al == G {
		goto p
	}
	*I(p.Add(a, v(u(b))+8)) = G + (al-G+3)&-4
p:
	H = *I(p.Add(a, u(b)))
	if H == 0 {
		goto q
	}
	aM = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, H, aM-H)
	a = m.M
q:
	goto b
e:
	L = l1 + 4
	N = c + -4
	if u(c) <= u(N) {
		n = c
		goto r
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = ao
	n = c + 4
r:
	*I(p.Add(a, v(u(l0))+4)) = n
	if c == L {
		O = n
		goto s
	}
	o = c - L
	if o == 0 {
		goto t
	}
	base.MemoryCopy(m, c-o, l1, o)
t:
	ap = *I(p.Add(a, v(u(l0))+4))
	O = ap
s:
	if u(l2) < u(O) {
		goto u
	}
	P = 0
v:
	if u(l1) <= u(l2) {
		goto w
	}
	Q = 0
x:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2+Q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = aq
	goto b
u:
	P = 4
	goto v
w:
	Q = P
	goto x
y:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	z = *I(p.Add(a, v(u(b))+8))
	k = *I(p.Add(a, v(u(b))+4))
	if z == k {
		af = y
		goto z
	}
	ab = z - k
	A = y
	B = k
	ac = ab
A:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = aA
	ad = 4
	ae = ac + -4
	if ae != 0 {
		A = A + ad
		B = B + ad
		ac = ae
		goto A
	}
	af = y + ab
z:
	*I(p.Add(a, v(u(b))+8)) = af
	*I(p.Add(a, v(u(d))+8)) = z
	aO = *J(p.Add(a, u(d)))
	aB = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(d))) = aB
	*I(p.Add(a, v(u(d))+4)) = k
	*J(p.Add(a, u(b))) = aO
	aC = *I(p.Add(a, v(u(b))+12))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*I(p.Add(a, v(u(b))+12)) = aD
	*I(p.Add(a, v(u(d))+12)) = aC
	ag = *I(p.Add(a, v(u(d))+4))
	C = *I(p.Add(a, v(u(d))+8))
	if ag == C {
		goto B
	}
	*I(p.Add(a, v(u(d))+8)) = C + (ag-C+3)&-4
B:
	D = *I(p.Add(a, u(d)))
	if D == 0 {
		goto C
	}
	aE = *I(p.Add(a, v(u(d))+12))
	Fn9018(m, D, aE-D)
	a = m.M
C:
	aF = *I(p.Add(a, v(u(b))+8))
	l = aF
	goto c
f:
	Fn46130(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	T = S
	goto h
i:
	U = T
	goto j
a:
	return
k:
	Z = 1
	if f == h {
		goto D
	}
	t = (f - h) >> (uint(Z) % 32)
E:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	d = Fn46128(m, g+28, t, i(u(t)>>2), av)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		goto y
	}
	ax = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if aa == w {
		goto F
	}
	*I(p.Add(a, v(u(b))+8)) = w + (aa-w+3)&-4
F:
	x = *I(p.Add(a, u(b)))
	if x == 0 {
		goto G
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9018(m, x, ay-x)
	a = m.M
G:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	goto a
D:
	t = Z
	goto E
}
func Fn52893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var r, al, b, am, an, s, ao, K, ap, aq, t, ar, d, e, as, at i
	var L, au, av, aw, ax, N, ay, O, az, P, aA, f, w, aB, aC, Q i
	var R, aD, aE, S, T, aF, g, x, aG, aH, U, h, y, aI, aJ, V i
	var aK, aL, aM, W, aN, X, aO, Y, aP, j, z, aQ, aR, Z, aa, aS i
	var aT, ab, ac, aU, k, A, aV, aW, ad, l, C, n, c, o, ae, aX i
	var aY, aZ, af, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc i
	var bd, be, D, E, bf, bg, bh, ag, bi, bj, bk, bl, bm, ah, bn, bo i
	var ai, aj, bp, bq, br, bs, F, bt, bu, bv, G, bw, bx, by, bz, ak i
	var q, bA, bB, J, bC i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = (r+128)&130944 | r&-130945
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	b = al + i(u(r)>>7)&1023*72
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 132, 4)))
	if am == 0 {
		goto l
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 136, 1))))
	if an != 1 {
		goto m
	}
l:
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = s
	*I(p.Add(a, u(b))) = l5
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	K = ao & 1023
	if K == s {
		goto n
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 64, 4)))
	t = aq + l5*24
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	d = s
	e = ar
o:
	as = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 2))))
	if as&4095 != 0 {
		goto p
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if at == t {
		goto q
	}
p:
	L = d + 1
	if K != L {
		d = L
		e = e + 12
		goto o
	}
n:
	*I(p.Add(a, v(u(b))+8)) = -1
	Fn58989(m, 983107, 518332, 8514)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*I(p.Add(a, v(u(b))+12)) = -1
	*I(p.Add(a, v(u(b))+4)) = n
	o = 0
	ae = *I(p.Add(a, v(u(l4))+12))
	if ae == o {
		af = o
		goto r
	}
	aX = *I(p.Add(a, v(u(l4))+24))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 56, 4)))
	*I(p.Add(a, v(u(b))+28)) = ae - aY
	aZ = i(*B(p.Add(a, v(u(l4))+106)))
	af = aZ
r:
	*I(p.Add(a, v(u(b))+32)) = af
	a0 = *I(p.Add(a, v(u(l4))+4))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4)))
	*I(p.Add(a, v(u(b))+16)) = a0 - a1
	a2 = *I(p.Add(a, u(l4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 108, 4)))
	a4 = m.T0[a3].(func(*base.Module, i) i)(m, l4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+20)) = a4
	a6 = *I(p.Add(a, v(u(b))+64))
	if a6 != 0 {
		goto s
	}
	D = o
	E = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = E
	*I(p.Add(a, v(u(b))+24)) = D
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	*I(p.Add(a, v(u(b))+36)) = bf
	bg = *I(p.Add(a, u(l4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 168, 4)))
	ag = m.T0[bh].(func(*base.Module, i) i)(m, l4)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+40)) = ag
	if ag != 15 {
		ah = 0
		goto t
	}
	bj = *I(p.Add(a, u(l4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 380, 4)))
	bl = m.T0[bk].(func(*base.Module, i) i)(m, l4)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ah = bl
t:
	*I(p.Add(a, v(u(b))+44)) = ah
	bn = i(*H(p.Add(a, v(u(c))+6)))
	*I(p.Add(a, v(u(b))+48)) = bn & 32767
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	ai = 31
	aj = 5
	bp = base.I32_rem_u_s(bo&ai, aj)
	*I(p.Add(a, v(u(b))+52)) = bp
	bq = i(*B(p.Add(a, v(u(c))+11)))
	br = base.I32_div_u_s(bq&ai, aj)
	*I(p.Add(a, v(u(b))+56)) = br
	bs = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(b))+60)) = bs & 512
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	if F&64 != 0 {
		G = F
		goto f
	}
	bt = *I(p.Add(a, v(u(b))+4))
	if bt != -1 {
		G = F
		goto f
	}
	bu = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = bu | 134217728
	bv = *I(p.Add(a, v(u(l2))+32))
	G = bv
f:
	if G&4096 == 0 {
		goto u
	}
	bw = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = bw | 134217728
u:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	by = *I(p.Add(a, v(u(b))+20))
	bz = *I(p.Add(a, v(u(b))+16))
	ak = by + bz
	if u(ak) <= u(bx) {
		goto v
	}
	*I(p.Add(a, v(u(l0))+128)) = ak
v:
	q = *I(p.Add(a, v(u(b))+36))
	switch q + -14 {
	case 0, 2:
		goto w
	case 1:
		J = q
		goto g
	default:
	}
	if q != 5 {
		J = q
		goto g
	}
w:
	bA = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = bA | 268435456
	bB = *I(p.Add(a, v(u(b))+36))
	J = bB
g:
	if J != 15 {
		goto x
	}
	bC = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = bC | 536870912
x:
	return b
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 1
	*I(p.Add(a, v(u(b))+8)) = l6
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 68, 4)))
	V = aJ + l6*40
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))))
	if aK&64 != 0 {
		n = l6
		c = V
		goto b
	}
	aL = *I(p.Add(a, v(u(l2))+20))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 68, 4)))
	W = aM + l6*40
	aN = i(*B(p.Add(a, v(u(l2))+32)))
	if aN&64 == 0 {
		goto y
	}
	X = -1
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	Y = aO & 1023
	if Y == 0 {
		l = X
		goto c
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	j = aP
	z = 0
z:
	aQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(j+8)), 0, 2))))
	if aQ&4095 != 0 {
		goto h
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if aR != W {
		goto h
	}
	C = z
i:
	n = C
	c = V
	goto b
q:
	*I(p.Add(a, v(u(b))+8)) = d
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))))
	if av&64 != 0 {
		n = d
		c = t
		goto b
	}
	aw = *I(p.Add(a, v(u(l2))+20))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 64, 4)))
	N = ax + l5*24
	ay = i(*B(p.Add(a, v(u(l2))+32)))
	if ay&64 == 0 {
		goto A
	}
	O = -1
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	P = az & 1023
	if P == 0 {
		h = O
		goto d
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	f = aA
	w = 0
B:
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 2))))
	if aB&4095 != 0 {
		goto j
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if aC != N {
		goto j
	}
	y = w
k:
	n = y
	c = t
	goto b
a:
	return 0
C:
	y = x
	goto k
d:
	y = h
	goto k
A:
	R = -1
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 47, 1))))
	if aE&4 != 0 {
		goto D
	}
	S = 10
E:
	T = i(u(aD)>>(uint(S)%32)) & 1023
	if T == 0 {
		h = R
		goto d
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	g = aF
	x = 0
F:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if N != aG {
		goto G
	}
	aH = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 2))))
	if aH&4095 == 0 {
		goto C
	}
G:
	U = x + 1
	if T != U {
		g = g + 12
		x = U
		goto F
	}
	h = R
	goto d
j:
	Q = w + 1
	if P != Q {
		f = f + 12
		w = Q
		goto B
	}
	h = O
	goto d
D:
	S = 20
	goto E
H:
	C = A
	goto i
c:
	C = l
	goto i
y:
	aa = -1
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 47, 1))))
	if aT&4 != 0 {
		goto I
	}
	ab = 10
J:
	ac = i(u(aS)>>(uint(ab)%32)) & 1023
	if ac == 0 {
		l = aa
		goto c
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	k = aU
	A = 0
K:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if W != aV {
		goto L
	}
	aW = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 2))))
	if aW&4095 == 0 {
		goto H
	}
L:
	ad = A + 1
	if ac != ad {
		k = k + 12
		A = ad
		goto K
	}
	l = aa
	goto c
h:
	Z = z + 1
	if Y != Z {
		j = j + 12
		z = Z
		goto z
	}
	l = X
	goto c
I:
	ab = 20
	goto J
s:
	a7 = *I(p.Add(a, u(l4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 376, 4)))
	a9 = m.T0[a8].(func(*base.Module, i) i)(m, l4)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		D = o
		E = 0
		goto e
	}
	bb = *I(p.Add(a, u(l4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 164, 4)))
	bd = m.T0[bc].(func(*base.Module, i) i)(m, l4)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	D = bd
	E = 1
	goto e
}
func Fn53326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var au, b, c, av, g, P, Q, R, S, d, T, h, l, aw, n, o i
	var U, s, ax, ay, az, e, V, W, t, X, w, x, f, Y, y, z i
	var A, C, D, Z, aa, aA, ab, ac, ad, E, F, G, ae, af, aB, ag i
	var ah, ai, aj, aC, aD, q, ak, al, am, an, aE, r, ao, H, aF, K i
	var L, N, ap, aq, aG, ar, O, as, at, aH, aI, aJ, aK, aL, aM i
	var aN, aO j
	au = m.G0
	b = au - 16
	m.G0 = b
	c = Fn53310(m, l1, l3, l2, l5)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	P = 24
	Q = 65280
	R = 8
	S = g<<(uint(P)%32) | g&Q<<(uint(R)%32) | (i(u(g)>>(uint(R)%32))&Q | i(u(g)>>(uint(P)%32)))
	if S&-2 != 4 {
		goto e
	}
	aN = *J(p.Add(a, u(c)))
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if aN != aO {
		goto f
	}
	d = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(d) < 32769 {
		goto g
	}
	T = 4194304
h:
	if u(d) < 16385 {
		goto i
	}
	h = T
j:
	l = base.I32_div_u_s(h, d)
	aw = base.I32_rem_u_s(l3, l)
	if l4 == 0 {
		w = d
		x = h
		f = l
		goto b
	}
	if S == 4 {
		goto k
	}
	n = 2
l:
	if u(l) <= u(n) {
		w = d
		x = h
		f = l
		goto b
	}
	o = n
	U = d
	s = n << 1
m:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+24+i(u(o)>>2))), 0, 1))))
	if i(u(ax)>>(uint(s&6)%32))&1 != 0 {
		e = U
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3 - aw + o
	Fn53841(m, b+8, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, k[19]))
	e = az
n:
	V = o + 1
	if u(e) < 32769 {
		goto o
	}
	W = 4194304
p:
	if u(e) < 16385 {
		goto q
	}
	t = W
r:
	X = base.I32_div_u_s(t, e)
	if u(V) < u(X) {
		o = V
		U = e
		s = s + 2
		goto m
	}
	w = e
	x = t
	f = X
b:
	if u(x) < u(w) {
		goto c
	}
	Y = 1
	if u(Y) < u(f) {
		goto s
	}
	y = Y
t:
	z = c + 24
	A = 0
	C = A
	D = A
	Z = A
u:
	aa = 2
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(u(C)>>(uint(aa)%32)))), 0, 1))))
	ab = 1
	ac = i(u(aA^-1)>>(uint(D&6)%32))&ab + Z
	ad = C + ab
	if y != ad {
		C = ad
		D = D + aa
		Z = ac
		goto u
	}
	if f == ac {
		goto c
	}
	E = 0
	F = E
	G = E
	ae = E
v:
	af = 2
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(u(F)>>(uint(af)%32)))), 0, 1))))
	ag = 1
	ah = i(u(aB^-1)>>(uint(G&6)%32))&ag + ae
	ai = F + ag
	if y != ai {
		F = ai
		G = G + af
		ae = ah
		goto v
	}
	aj = c + 8
	if ah != 0 {
		goto w
	}
	Fn54504(m, l0+12, aj, l5)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	*I(p.Add(a, v(u(b))+8)) = l1
	Fn53322(m, b+8, l2, l5)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	m.G0 = b + 16
	return
x:
	Fn58989(m, 469998, 509650, 3641)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn54504(m, l0+44, c+8, l5)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto d
f:
	Fn58989(m, 1453103, 509650, 3611)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 903184, 509650, 3609)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	T = 2097152
	goto h
i:
	h = 1048576
	goto j
k:
	n = 0
	goto l
o:
	W = 2097152
	goto p
q:
	t = 1048576
	goto r
s:
	y = f
	goto t
w:
	Fn54504(m, l0+28, aj, l5)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ak = 24
	al = 65280
	am = 8
	an = q<<(uint(ak)%32) | q&al<<(uint(am)%32) | (i(u(q)>>(uint(am)%32))&al | i(u(q)>>(uint(ak)%32)))
	aE = 0
	r = *I(p.Add(a, k[19]))
	if u(r) < 32769 {
		goto y
	}
	ao = 4194304
z:
	if u(r) < 16385 {
		goto A
	}
	H = ao
B:
	aF = base.I32_div_u_s(H, r)
	if u(H) < u(r) {
		at = aE
		goto C
	}
	K = 0
	L = K
	N = K
	ap = K
D:
	aq = 2
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+i(u(L)>>(uint(aq)%32)))), 0, 1))))
	ar = 1
	O = i(u(aG^-1)>>(uint(N&6)%32))&ar + ap
	as = L + ar
	if u(as) < u(aF) {
		L = as
		N = N + aq
		ap = O
		goto D
	}
	if u(an) < u(O) {
		goto x
	}
	at = O
C:
	Fn57541(m, l0+8, an-at, 4, l5)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto d
y:
	ao = 2097152
	goto z
A:
	H = 1048576
	goto B
}
func Fn53460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, d, T, U, V, W, X, x, Y, Z, aa, ab, ac, g, ad, y i
	var ae, z, h, r, A, af, ag, ah, k, ai, C, aj, D, l, s, E i
	var ak, al, am, F, e, G, f, c, an, ao, ap, t, aq, ar, H, K i
	var as, at, n, au, L, av, N, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, aH, aI, aJ, aK, aL, o, aM, w, aN, O, q, P, aO, aP i
	var Q i
	var aQ, aR, aS j
	_, _, _, _, _ = ad, ai, au, aw, aM
	R = m.G0
	d = R - 16
	m.G0 = d
	T = Fn53182(m, l3, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto e
	}
	V = Fn53182(m, l3, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto f
	}
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if X < 0 {
		goto g
	}
	aQ = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = aQ
	x = 8
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1+x)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 4))) = Y
h:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	ad = base.B2i32(g < 0)
	if g < 0 {
		goto i
	}
	y = g
j:
	ae = *I(p.Add(a, u(l0)))
	if g < 0 {
		goto k
	}
	z = l0
l:
	h = y
m:
	if h == 0 {
		goto n
	}
	r = h + -1
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(z+-1+h)), 0, 1))))
	if A == 92 {
		goto o
	}
	if A != 47 {
		h = r
		goto m
	}
o:
	if r != -1 {
		goto p
	}
n:
	Fn58989(m, 124189, 512239, 5033)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aI = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aI {
		goto s
	}
	aJ = *I(p.Add(a, u(c)))
	aK = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
s:
	aL = *I(p.Add(a, v(u(l0))+4))
	o = i(*S(p.Add(a, v(u(l0))+11)))
	aM = base.B2i32(o < 0)
	if o < 0 {
		goto t
	}
	w = o
u:
	if w == 0 {
		goto v
	}
	aN = *I(p.Add(a, u(l0)))
	if o < 0 {
		goto w
	}
	O = l0
x:
	q = O
	P = w
y:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if aO != 92 {
		goto z
	}
	aP = 47
	*B(p.Add(a, u(q))) = b(aP)
z:
	Q = P + -1
	if Q != 0 {
		q = q + 1
		P = Q
		goto y
	}
v:
	m.G0 = d + 16
	return
f:
	Fn58989(m, 1427846, 512239, 5027)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1427810, 512239, 5026)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	Z = *I(p.Add(a, u(l1)))
	aa = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, l0, Z, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto h
i:
	y = ac
	goto j
k:
	z = ae
	goto l
b:
	aC = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < aD {
		goto A
	}
	aE = *I(p.Add(a, u(l0)))
	aF = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto a
p:
	Fn7968(m, l0, r, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = *I(p.Add(a, u(l0)))
	k = i(*S(p.Add(a, v(u(l0))+11)))
	ai = base.B2i32(k < 0)
	if k < 0 {
		goto B
	}
	C = l0
C:
	aj = *I(p.Add(a, v(u(l0))+4))
	if k < 0 {
		goto D
	}
	D = k
E:
	l = D + 1
F:
	if l == 1 {
		goto G
	}
	s = l + -1
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+l+-2)), 0, 1))))
	if E == 92 {
		goto H
	}
	if E != 47 {
		l = s
		goto F
	}
H:
	if s != 0 {
		goto I
	}
G:
	Fn58989(m, 124189, 512239, 5039)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto q
B:
	C = ah
	goto C
D:
	D = aj
	goto E
I:
	Fn7968(m, l0, s, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if F < 0 {
		goto J
	}
	e = F
K:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3<<2)), 14853712, 4)))
	f = Fn9478(m, G)
	a = m.M
	c = Fn14961(m, d, e+f, d+15)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if ap < 0 {
		goto L
	}
	t = c
M:
	if e == 0 {
		goto c
	}
	if e == 0 {
		goto c
	}
	aq = *I(p.Add(a, u(l2)))
	ar = i(*S(p.Add(a, v(u(l2))+11)))
	if ar < 0 {
		goto N
	}
	H = l2
O:
	base.MemoryCopy(m, t, H, e)
c:
	K = t + e
	if f == 0 {
		goto d
	}
	if f == 0 {
		goto d
	}
	base.MemoryCopy(m, K, G, f)
d:
	as = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(K+f)), 0, 1))) = b(as)
	at = *I(p.Add(a, u(c)))
	n = i(*S(p.Add(a, v(u(c))+11)))
	au = base.B2i32(n < 0)
	if n < 0 {
		goto P
	}
	L = c
Q:
	av = *I(p.Add(a, v(u(c))+4))
	if n < 0 {
		goto R
	}
	N = n
S:
	aw = Fn7953(m, l0, L, N)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto T
	}
	goto r
J:
	e = am
	goto K
L:
	t = ao
	goto M
N:
	H = aq
	goto O
T:
	ay = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < az {
		goto U
	}
	aA = *I(p.Add(a, u(c)))
	aB = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
U:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto b
P:
	L = at
	goto Q
R:
	N = av
	goto S
t:
	w = aL
	goto u
w:
	O = aN
	goto x
}
func Fn53577(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aO, c, aP, aQ, aR, aS, aT, aU, F, aV, T, aW, ag, G, ah, aX i
	var aY, ai, aZ, l, a0, n, a1, U, a2, a3, aj, a4, ak, a5, al, V i
	var W, X, H, d, o, g, am, K, an, k, ao, a6, w, ap, aq, x i
	var a7, y, ar, as, z, a8, A, at, au, av, C, a9, aw, h, e, f i
	var ba, L, Y, bb, ax, ay, az, Z, aa, N, q, r, O, aA, bc, aB i
	var aC, aD, aE, D, aF, ab, P, bd, ac, aG, be, aH, aI, ad, aJ, E i
	var ae, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, s, bp, aK, bq, aL i
	var br, t, bs, aM, bt, af, Q, R, bu, bv, bw, aN, bx, by, bz, bA i
	var bB, bC, bD, bE, bF i
	var bG, bH, bI j
	_, _, _, _, _ = aV, a1, a3, bp, bs
	aO = m.G0
	c = aO - 48
	m.G0 = c
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if aP < 0 {
		goto j
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = aQ
	bG = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = bG
k:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	aV = base.B2i32(F < 0)
	if F < 0 {
		goto l
	}
	T = F
m:
	if T == 0 {
		goto n
	}
	aW = *I(p.Add(a, v(u(c))+16))
	if F < 0 {
		goto o
	}
	ag = c + 16
p:
	G = ag
	ah = T
q:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if aX != 92 {
		goto r
	}
	aY = 47
	*B(p.Add(a, u(G))) = b(aY)
r:
	ai = ah + -1
	if ai != 0 {
		G = G + 1
		ah = ai
		goto q
	}
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = 0
	*J(p.Add(a, u(c))) = 0
	Fn7959(m, c, 59)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	l = i(*S(p.Add(a, v(u(c))+11)))
	a0 = *I(p.Add(a, v(u(c))+20))
	n = i(*S(p.Add(a, v(u(c))+27)))
	a1 = base.B2i32(n < 0)
	if n < 0 {
		goto s
	}
	U = n
t:
	if U == 0 {
		Q = l
		R = n
		goto d
	}
	a2 = *I(p.Add(a, v(u(c))+4))
	a3 = base.B2i32(l < 0)
	if l < 0 {
		goto u
	}
	aj = l
v:
	a4 = *I(p.Add(a, v(u(c))+16))
	if n < 0 {
		goto w
	}
	ak = c + 16
x:
	a5 = *I(p.Add(a, u(c)))
	if l < 0 {
		goto y
	}
	al = c
z:
	V = 0
	W = l
	X = n
	H = U
	d = aj
	o = ak
	g = al
A:
	am = o + V
	if d == 0 {
		aE = am
		goto f
	}
	K = am
	an = H - V
B:
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	ao = 0
	if g&3 == ao {
		goto g
	}
	if d == 0 {
		goto g
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if a6 != k&255 {
		goto C
	}
	q = g
	r = d
b:
	O = q
	aA = r
D:
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if bc != k&255 {
		goto E
	}
	aC = O
F:
	if aC == 0 {
		aE = K
		goto f
	}
	aD = an + -1
	if aD != 0 {
		K = K + 1
		an = aD
		goto B
	}
	Q = W
	R = X
d:
	if -1 < base.I32_extend8_s(Q) {
		aN = R
		goto G
	}
	bu = *I(p.Add(a, u(c)))
	bv = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bu, bv&2147483647)
	a = m.M
	bw = i(*B(p.Add(a, v(u(c))+27)))
	aN = bw
G:
	if -1 < base.I32_extend8_s(aN) {
		goto H
	}
	bx = *I(p.Add(a, v(u(c))+16))
	by = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, bx, by&2147483647)
	a = m.M
H:
	m.G0 = c + 48
	return
j:
	aR = *I(p.Add(a, u(l1)))
	aS = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, c+16, aR, aS)
	a = m.M
	aT = m.ExcPending
	if aT == 0 {
		goto k
	}
I:
	return
l:
	T = aU
	goto m
o:
	ag = aW
	goto p
c:
	bz = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < bA {
		goto J
	}
	bB = *I(p.Add(a, u(c)))
	bC = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bB, bC&2147483647)
	a = m.M
J:
	bD = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < bD {
		goto K
	}
	bE = *I(p.Add(a, v(u(c))+16))
	bF = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, bE, bF&2147483647)
	a = m.M
K:
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto I
s:
	U = a0
	goto t
u:
	aj = a2
	goto v
w:
	ak = a4
	goto x
y:
	al = a5
	goto z
L:
	Q = s
	R = t
	goto d
f:
	D = aE - o
	if D == -1 {
		Q = W
		R = X
		goto d
	}
	aF = -1
	if d == 0 {
		E = aF
		goto h
	}
	if u(H) <= u(D) {
		E = aF
		goto h
	}
	ab = o + H
	P = o + D
M:
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	ac = g
	aG = d
N:
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	if bd&255 == be {
		ad = P
		goto O
	}
	aH = aG + -1
	if aH != 0 {
		ac = ac + 1
		aG = aH
		goto N
	}
	aI = P + 1
	if aI != ab {
		P = aI
		goto M
	}
	ad = ab
O:
	if ad == ab {
		goto P
	}
	aJ = ad - o
Q:
	E = aJ
h:
	ae = Fn7955(m, c+32, c+16, D, E-D, c+47)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto c
	}
	Fn53561(m, l0, ae, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto R
	}
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < bl {
		goto S
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bn = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, bm, bn&2147483647)
	a = m.M
S:
	bo = *I(p.Add(a, v(u(c))+4))
	s = i(*S(p.Add(a, v(u(c))+11)))
	bp = base.B2i32(s < 0)
	if s < 0 {
		goto T
	}
	aK = s
U:
	bq = *I(p.Add(a, u(c)))
	if s < 0 {
		goto V
	}
	aL = c
W:
	br = *I(p.Add(a, v(u(c))+16))
	t = i(*S(p.Add(a, v(u(c))+27)))
	bs = base.B2i32(t < 0)
	if t < 0 {
		goto X
	}
	aM = c + 16
Y:
	bt = *I(p.Add(a, v(u(c))+20))
	if t < 0 {
		goto Z
	}
	af = t
aa:
	if u(E) < u(af) {
		V = E
		W = s
		X = t
		H = af
		d = aK
		o = aM
		g = aL
		goto A
	}
	goto L
e:
	aC = 0
	goto F
a:
	if h == 0 {
		goto e
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if ba == k&255 {
		aa = e
		N = f
		goto i
	}
	if u(f) < 4 {
		aa = e
		N = f
		goto i
	}
	L = e
	Y = f
ab:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	ax = bb ^ k&255*16843009
	ay = -2139062144
	if (16843008-ax|ax)&ay != ay {
		q = L
		r = Y
		goto b
	}
	az = L + 4
	Z = Y + -4
	if 3 < u(Z) {
		L = az
		Y = Z
		goto ab
	}
	aa = az
	N = Z
i:
	if N == 0 {
		goto e
	}
	q = aa
	r = N
	goto b
g:
	h = base.B2i32(d != ao)
	e = g
	f = d
	goto a
C:
	w = d + -1
	ap = 0
	aq = base.B2i32(w != ap)
	x = g + 1
	if x&3 == ap {
		h = aq
		e = x
		f = w
		goto a
	}
	if w == 0 {
		h = aq
		e = x
		f = w
		goto a
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if a7 == k&255 {
		q = x
		r = w
		goto b
	}
	y = d + -2
	ar = 0
	as = base.B2i32(y != ar)
	z = g + 2
	if z&3 == ar {
		h = as
		e = z
		f = y
		goto a
	}
	if y == 0 {
		h = as
		e = z
		f = y
		goto a
	}
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if a8 == k&255 {
		q = z
		r = y
		goto b
	}
	A = d + -3
	at = 0
	au = base.B2i32(A != at)
	av = 3
	C = g + av
	if C&av == at {
		h = au
		e = C
		f = A
		goto a
	}
	if A == 0 {
		h = au
		e = C
		f = A
		goto a
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if a9 == k&255 {
		q = C
		r = A
		goto b
	}
	aw = d + -4
	h = base.B2i32(aw != 0)
	e = g + 4
	f = aw
	goto a
E:
	aB = aA + -1
	if aB != 0 {
		O = O + 1
		aA = aB
		goto D
	}
	goto e
P:
	aJ = -1
	goto Q
R:
	bh = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < bi {
		goto ac
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bk = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, bj, bk&2147483647)
	a = m.M
ac:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto c
T:
	aK = bo
	goto U
V:
	aL = bq
	goto W
X:
	aM = br
	goto Y
Z:
	af = bt
	goto aa
}
func Fn53741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var V u
	a := m.M
	var W, c, r, s, X, z, Y, Z, d, aa, A, n, t, ab, ac, ad i
	var ae, af, ag, ah, ai, aj, ak, al, am, b, l, an, ao, B, ap, C i
	var D, w, e, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var E, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, f, aP i
	var aQ, aR, x, F, o, g, G, K, q, L, N, O, P, Q, y, aS j
	var R, S, T, aT, aU, aV, aW, aX j
	_, _, _, _, _, _, _, _ = aa, aj, as, aw, aG, aJ, aN, aO
	W = m.G0
	c = W - 64
	m.G0 = c
	if l2 != 0 {
		goto d
	}
	r = 1
e:
	aQ = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))))
	aR = j(*U(p.Add(a, u(l1))))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	Fn52871(m, c+40, s+16, c+63)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	z = c + 16
	x = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	F = 0
	o = aQ + aR*1048577 ^ 1653893711
	g = 32
	G = j(v(o) >> (uint(g) % 64))
	K = j(v(x) >> (uint(g) % 64))
	q = 4294967295
	L = o & q
	N = x & q
	O = L * N
	P = j(v(O)>>(uint(g)%64)) + L*K
	Q = P&q + G*N
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8))) = F*x + F*o + G*K + j(v(P)>>(uint(g)%64)) + j(v(Q)>>(uint(g)%64))
	*J(p.Add(a, u(z))) = Q<<(uint(g)%64) | O&q
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 48, 4)))
	Z = *I(p.Add(a, v(u(s))+44))
	y = *J(p.Add(a, v(u(c))+40))
	aS = *J(p.Add(a, v(u(c))+24))
	R = o - y*aS
	if v(R) < v(y) {
		goto f
	}
	S = y
g:
	d = Y + (Z+-1)&base.I32_wrap_i64(R-S)*72
	if r == 0 {
		goto h
	}
	aa = base.AtomicFence(m)
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if A < 1 {
		goto i
	}
	n = A
j:
	V++
	if V&16383 == 0 {
		base.SpinRelax()
	}
	t = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(n), base.Ui32(n+-1)))
	if t == n {
		goto k
	}
	if 0 < t {
		n = t
		goto j
	}
i:
	T = base.I64_extend_i32_u(i(501420)) | 3921305141248
	*J(p.Add(a, u(c))) = T
	*J(p.Add(a, v(u(c))+40)) = T
	Fn58609(m, d, 0, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
l:
	ak = *I(p.Add(a, v(u(l0))+252))
	aW = j(*U(p.Add(a, u(l1))))
	aX = j(*U(p.Add(a, v(u(l1))+4)))
	al = Fn53737(m, d, ak, aW*1048577+aX^1653893711)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	b = al
m:
	l = Fn53734(m, l0, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if l != 0 {
		goto n
	}
	e = 0
c:
	if r == 0 {
		goto o
	}
	aq = m.G1
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+376)), 0, 4)))
	as = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, b, i(20), 4))), base.Ui32(ar)))
	at = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(1))))
	if at|268435456 != -1 {
		f = e
		goto b
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	Fn57688(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = 0
	ax = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[20])) = ax + 1
	f = e
b:
	m.G0 = c + 64
	return f
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	r = base.B2i32(l3 == 4)
	goto e
a:
	return 0
f:
	S = 0
	goto g
k:
	ag = 913
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 50, 2))) = h(ag)
	*I(p.Add(a, v(u(d))+40)) = 501420
	ah = m.G1
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+376)), 0, 4)))
	aj = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, d, i(20), 4))), base.Ui32(ai)))
	goto l
h:
	*I(p.Add(a, v(u(c))+44)) = 919
	*I(p.Add(a, v(u(c))+40)) = 501420
	aT = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+8)) = aT
	Fn58611(m, d, 0, c+8)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(l0))+252))
	aU = j(*U(p.Add(a, u(l1))))
	aV = j(*U(p.Add(a, v(u(l1))+4)))
	ae = Fn53733(m, d, ad, aU*1048577+aV^1653893711)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	b = ae
	goto m
p:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ao = 0
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9112, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 14870628, 4)))
	C = 112
	D = base.B2i32(u(B) <= u(l)) & base.B2i32(u(l) < u(B+ap*C+C))
	if D != 0 {
		goto q
	}
	w = l
r:
	if l2 == 0 {
		e = w
		goto c
	}
	if D != 0 {
		e = w
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = b
	f = l
	goto b
q:
	w = ao
	goto r
o:
	ay = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if ay != 0 {
		goto s
	}
	az = 0
	base.AtomicStore32_8(m, b, i(5), az)
s:
	aA = 0
	aB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if aB == aA {
		goto t
	}
	aC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if aC != -268435456 {
		goto u
	}
t:
	E = 536870912
	aD = 0
	aE = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(E)))
	if aE+E <= aD {
		goto p
	}
	aF = base.AtomicLoad32_8u(m, b, i(4))
	if aF != 1 {
		f = e
		goto b
	}
	aG = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, b, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	Fn57688(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = 0
	aK = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[20])) = aK + 1
	f = e
	goto b
u:
	aL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if aL == -536870912 {
		goto v
	}
	aM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if aM != -805306368 {
		goto w
	}
v:
	aN = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(536870912))))
	f = e
	goto b
w:
	aO = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(1))))
	f = e
	goto b
}
func Fn54347(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var P u
	a := m.M
	var Q, c, f, R, S, T, V, t, W, w, g, o, X, Y, Z, aa i
	var ab, ac, ad, ae, af, ag, ah, l, ai, aj, ak, x, y, z, q, al i
	var am, an, ao, ap, d, A, aq, ar, as, C, at, au, av, D, r, aw i
	var E, ax, F, ay, az, aA, aB, aC, aD, n, G, K, L, aE, s, N i
	var aF, aG, aH, aI, aJ, e i
	var O, aK, aL, aM j
	_, _, _, _, _, _ = W, ac, af, ak, ao, at
	Q = m.G0
	c = Q - 48
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(f+-35) < 2 {
		goto e
	}
	if 1 < u(f+-1) {
		goto f
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 84, 4)))
	S = Fn53756(m, f, l0, l1, R, l4, l5, l6)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = S
b:
	m.G0 = c + 48
	return e
d:
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 8)))
	if aK == l1 {
		goto g
	}
	ad = m.G1
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+376)), 0, 4)))
	af = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4))), base.Ui32(ae)))
	ag = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(112), 4))), base.Ui32(i(1))))
	if ag|268435456 == -1 {
		goto h
	}
	e = 0
	goto b
i:
	Z = 360
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 162, 2))) = h(Z)
	*I(p.Add(a, v(u(l0))+152)) = 507200
	aa = m.G1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+376)), 0, 4)))
	ac = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4))), base.Ui32(ab)))
	goto d
f:
	Fn58989(m, 0, 507200, 405)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = 112
	t = l0 + V
	W = base.AtomicFence(m)
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(112), 4)))))
	if w < 1 {
		goto j
	}
	g = w
k:
	P++
	if P&16383 == 0 {
		base.SpinRelax()
	}
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(0), 4))), base.Ui32(g), base.Ui32(g+-1)))
	if o == g {
		goto i
	}
	if 0 < o {
		g = o
		goto k
	}
j:
	O = base.I64_extend_i32_u(i(507200)) | 1546188226560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = O
	Fn58609(m, t, 0, c+16)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto d
	}
a:
	return 0
h:
	aG = *I(p.Add(a, v(u(l0))+140))
	Fn57688(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = 0
	aJ = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[20])) = aJ + 1
	e = aI
	goto b
g:
	ah = *I(p.Add(a, v(u(l0))+184))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	ai = m.G1
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+376)), 0, 4)))
	ak = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4))), base.Ui32(aj)))
	x = 24
	y = 65280
	z = 8
	q = l<<(uint(x)%32) | l&y<<(uint(z)%32) | (i(u(l)>>(uint(z)%32))&y | i(u(l)>>(uint(x)%32)))
	al = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(112), 4))), base.Ui32(i(1))))
	if al|268435456 != -1 {
		goto l
	}
	am = *I(p.Add(a, v(u(l0))+140))
	Fn57688(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 0
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[20])) = ap + 1
l:
	if f == 35 {
		goto m
	}
	d = 2
n:
	if q == -1 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = q
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	*I(p.Add(a, v(u(c))+40)) = aq
	ar = *I(p.Add(a, v(u(A))+20))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 48, 4)))
	C = i(u(as)>>1) & 15
	if C != 0 {
		goto p
	}
	aL = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, v(u(c))+32)) = aL
q:
	*I(p.Add(a, v(u(c))+28)) = 374
	*I(p.Add(a, v(u(c))+24)) = 507200
	aM = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = aM
	F = 0
	ay = Fn53750(m, c+40, c+32, d, F, 6, c+8, l6, F)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4))) = ay
r:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 84, 4)))
	aB = Fn53756(m, d, l0, l1, aA, l4, l5, l6)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto c
	}
	aD = *I(p.Add(a, v(u(l0))+184))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 8, 4)))
	G = 24
	K = 65280
	L = 8
	if n<<(uint(G)%32)|n&K<<(uint(L)%32)|(i(u(n)>>(uint(L)%32))&K|i(u(n)>>(uint(G)%32))) != q {
		goto s
	}
	*I(p.Add(a, u(l2))) = d
	e = 1
	goto b
m:
	d = 1
	goto n
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4))) = 0
	goto r
p:
	*I(p.Add(a, v(u(c))+32)) = i(512) << (uint(C) % 32) & 130048
	at = 0
	au = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	av = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	D = (au | av<<16) & 131071
	if D != 0 {
		goto t
	}
	r = 147456
u:
	*H(p.Add(a, v(u(c))+36)) = h(r)
	aw = i(*B(p.Add(a, v(u(c))+38)))
	E = 16
	ax = i(u(aw<<(uint(E)%32)&16515072|r) >> (uint(E) % 32))
	*B(p.Add(a, v(u(c))+38)) = b(ax)
	goto q
t:
	r = D | 131072
	goto u
c:
	s = 0
	N = *I(p.Add(a, v(u(l3))+24))
	if N == s {
		e = s
		goto b
	}
	Fn57566(m, l6, N, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	e = s
	goto b
s:
	Fn57566(m, l6, l0, d)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn54375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int32) int32 {
	a := m.M
	var ag, d, h, G, c, s, ah, ai, aj, ak, al, am, o, f, an, ao i
	var ap, aq, ar, K, as, at, au, t, av, aw, ax, ay, az, L, w, aA i
	var x, aB, N, aC, O, aD, P, aE, y, aF, q, z, aG, aH, Q, R i
	var aI, A, C, aJ, aK, T, aL, V, aM, W, D, aN, E, e, X, aO i
	var aP, Y, aQ, aR, aS, r, aT, aU, aV, aW, aX, F, aY, aZ, Z, a0 i
	var aa, a1, g, a2, a3, a4, a5, l i
	var k, n, ab, a6, ac, a7, ad, a8, ae, a9, af, ba, bb, bc, bd, be j
	var bf, bg, bh j
	ag = m.G0
	d = ag - 48
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	G = h + 64
	c = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 64, 4)))
	if s == 0 {
		o = c
		goto i
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	ai = *I(p.Add(a, v(u(l2))+4))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8+ai<<2)), 0, 4)))
	ak = Fn54374(m, G, l1+4, c, ah&1073741823+aj&268435455, 0, l7)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		l = 1004
		goto b
	}
	am = *I(p.Add(a, u(l1)))
	o = am
i:
	f = *I(p.Add(a, v(u(l1))+8))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 1))))
	if an&64 != 0 {
		goto j
	}
	ao = *I(p.Add(a, v(u(l1))+16))
	ap = Fn57010(m, l0, ao, f, o, l5, l7)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	t = ap
k:
	if t != 10 {
		g = t
		goto c
	}
	if l0&4 != 0 {
		goto e
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 49, 1))))
	if aw&128 != 0 {
		goto e
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 44, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 48, 4)))
	k = *J(p.Add(a, v(u(d))+40))
	az = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 34, 2))))
	L = az & 4095
	if L != 0 {
		E = L
		goto f
	}
	w = *I(p.Add(a, v(u(c))+20))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 49, 1))))
	if aA&128 != 0 {
		goto l
	}
	x = -3
m:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 52, 4)))
	N = i(u(aB)>>10) & 1023
	aC = i(*B(p.Add(a, v(u(c))+32)))
	if aC&64 == 0 {
		goto n
	}
	O = -1
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	P = aD & 1023
	if P == 0 {
		A = O
		goto d
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 64, 4)))
	y = 24
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	q = aF
	z = 0
o:
	aG = i(*H(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 2))))
	if aG&4095 != 0 {
		goto g
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if aH != aE+x*y+N*y+y {
		goto g
	}
	C = z
p:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if aJ&4 == 0 {
		D = C
		goto q
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	T = aK + C*12
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 16, 4)))
	aM = i(*H(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 2))))
	if aM&4095 != 0 {
		goto r
	}
	W = V & 32767
s:
	D = W
q:
	if D != 0 {
		goto t
	}
	E = 0
f:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 48, 8)))
	e = f + E
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(k)
	ab = 8
	a6 = j(v(k) >> (uint(ab) % 64))
	*B(p.Add(a, v(u(e))+11)) = b(a6)
	ac = 16
	a7 = j(v(k) >> (uint(ac) % 64))
	*B(p.Add(a, v(u(e))+10)) = b(a7)
	ad = 24
	a8 = j(v(k) >> (uint(ad) % 64))
	*B(p.Add(a, v(u(e))+9)) = b(a8)
	ae = 32
	a9 = j(v(k) >> (uint(ae) % 64))
	*B(p.Add(a, v(u(e))+8)) = b(a9)
	af = 40
	ba = j(v(k) >> (uint(af) % 64))
	*B(p.Add(a, v(u(e))+7)) = b(ba)
	bb = j(v(k) >> 48)
	*B(p.Add(a, v(u(e))+6)) = b(bb)
	*B(p.Add(a, v(u(e))+5)) = b(n)
	bc = j(v(n) >> (uint(ab) % 64))
	*B(p.Add(a, v(u(e))+4)) = b(bc)
	bd = j(v(n) >> (uint(ac) % 64))
	*B(p.Add(a, v(u(e))+3)) = b(bd)
	be = j(v(n) >> (uint(ad) % 64))
	*B(p.Add(a, v(u(e))+2)) = b(be)
	bf = j(v(n) >> (uint(ae) % 64))
	*B(p.Add(a, v(u(e))+1)) = b(bf)
	bg = j(v(n) >> (uint(af) % 64))
	*B(p.Add(a, u(e))) = b(bg)
e:
	if s != 0 {
		goto u
	}
	X = 0
v:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 184, 4)))
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(aO)), 42, 1))))
	if aP < 0 {
		goto w
	}
	Y = -6
x:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+Y)), 0, 1))))
	aR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(216), 4)))))
	if aR == 0 {
		goto h
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if aS&64 == 0 {
		goto y
	}
	r = 0
	aT = Fn58440(m, c, l3, r, r, r, r)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto h
	}
y:
	Fn53848(m, l1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
h:
	Fn58426(m, f, c, l2, l3, X)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bh = *J(p.Add(a, v(u(d))+40))
	Fn54372(m, l0, f, c, l3, l6, bh, l7)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	F = 10
	if aQ&32 == 0 {
		g = F
		goto c
	}
	aY = *I(p.Add(a, v(u(h))+184))
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(aY)), 42, 1))))
	if aZ < 0 {
		goto z
	}
	Z = -6
A:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+Z)), 0, 1))))
	if a0&32 != 0 {
		g = F
		goto c
	}
	*I(p.Add(a, v(u(d))+36)) = -1
	aa = 4
	*I(p.Add(a, v(u(d))+28)) = aa
	*I(p.Add(a, v(u(d))+24)) = h
	*I(p.Add(a, v(u(d))+20)) = l2
	*I(p.Add(a, v(u(d))+16)) = f
	*I(p.Add(a, v(u(d))+12)) = c
	*I(p.Add(a, v(u(d))+8)) = 0
	*I(p.Add(a, v(u(d))+4)) = l7
	Fn54376(m, d+aa)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	g = F
c:
	if l0&32 != 0 {
		l = g
		goto b
	}
	if s == 0 {
		l = g
		goto b
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if a2&64 != 0 {
		l = g
		goto b
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 184, 4)))
	a4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(a3)), 64, 2))))
	if a4 != 0 {
		l = g
		goto b
	}
	Fn56597(m, h, l7)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	l = g
b:
	m.G0 = d + 48
	return l
a:
	return 0
j:
	if l0&2 != 0 {
		goto B
	}
	ar = *I(p.Add(a, v(u(l1))+16))
	K = Fn57008(m, l0, ar, f, o, l2, l5)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if K != 10 {
		g = K
		goto c
	}
B:
	at = Fn58753(m, l0, 2, l5, o, 0, l3, l4, f, l2, d+40)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	t = at
	goto k
l:
	x = -2
	goto m
d:
	C = A
	goto p
n:
	R = 0
	aI = Fn54283(m, c, N+1+x, R, R)
	a = m.M
	A = aI
	goto d
g:
	Q = z + 1
	if P != Q {
		q = q + 12
		z = Q
		goto o
	}
	A = O
	goto d
r:
	W = i(u(V) >> 16)
	goto s
t:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l2+D<<2)), 8, 4)))
	E = aN & 268435455
	goto f
u:
	X = G
	goto v
w:
	Y = -5
	goto x
z:
	Z = -5
	goto A
}
func Fn54556(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, o, C, g, D, E, h, q, F, j, G, J, K, L, l i
	var N, c, O, P, r, s, t, Q, R, T, U, V, W, X, Y, Z i
	var aa, d, ab, k, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an i
	var ao, ap, aq, e, w, x, n, ar, as, at, au, av, aw, ax, ay, f i
	var az, y, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, z i
	var aN, aO i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = O, Q, T, V, X, ac, ae, ag, aj, am, ao, aA, aE, aN
	A = m.G0
	b = A - 160
	m.G0 = b
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	if o != 5 {
		goto i
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if C != 0 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18514668, 4)))
	h = g + E&131071
	q = h + -4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if D == F {
		e = g
		goto j
	}
	j = *I(p.Add(a, v(u(g))+20))
	G = i(*B(p.Add(a, u(q))))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+-3)), 0, 1))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+-2)), 0, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+-1)), 0, 1))))
	l = Fn52838(m, b, 1, 11936)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 11150416
	c = l + 4
	O = Fn9639(m, c, 1476552, 82)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	r = 24
	s = 65280
	t = 8
	Q = Fn8119(m, c, j<<(uint(r)%32)|j&s<<(uint(t)%32)|(i(u(j)>>(uint(t)%32))&s|i(u(j)>>(uint(r)%32))))
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	T = Fn9639(m, c, 1535978, 4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = Fn8119(m, c, J<<16|G<<24|K<<8|L)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = Fn9639(m, c, 1233519, 30)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	ao = Fn59015(m, l)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, v(u(l0))+184))
	e = aq
j:
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 2))))
	x = 8
	n = (w<<(uint(x)%32) | i(u(w)>>(uint(x)%32))) & 65535
	if 29 < u(n) {
		goto k
	}
	if i(1)<<(uint(n)%32)&1073496060 != 0 {
		goto e
	}
k:
	if 3 <= u(n+-17853) {
		goto f
	}
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 42, 1))))
	if -1 < ar {
		goto l
	}
	as = Fn57742(m, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto g
	}
	if as == 0 {
		goto f
	}
e:
	aH = i(*B(p.Add(a, v(u(l0))+14)))
	if aH&2 != 0 {
		goto h
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = aI
	aJ = i(*H(p.Add(a, v(u(l0))+12)))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+14)), 0, 1))))
	z = (aJ | aK<<16) & 131071
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = z
	m.G0 = b + 160
	return
n:
	aN = Fn59017(m, f)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = aL
	aM = *I(p.Add(a, v(u(l0))+8))
	z = aM & 131071
	goto m
i:
	aa = i(*B(p.Add(a, v(u(l0))+14)))
	if aa&2 != 0 {
		goto h
	}
	d = Fn52838(m, b, 1, 13542)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4))) = 1325
	*I(p.Add(a, v(u(d))+152)) = 507107
	*I(p.Add(a, u(d))) = 11200404
	k = d + 4
	ac = Fn9639(m, k, 1543626, 27)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	ae = Fn8119(m, k, o)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	ag = Fn9639(m, k, 1543572, 14)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	ai = i(*B(p.Add(a, v(u(l0))+21)))
	aj = Fn8119(m, k, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	am = Fn59017(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = *I(p.Add(a, v(u(l0))+184))
	Fn53702(m, ax, 18514668, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto d
	}
	f = Fn52838(m, b, 1, 11937)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 156, 4))) = 1536
	*I(p.Add(a, v(u(f))+152)) = 507107
	*I(p.Add(a, u(f))) = 11200404
	y = f + 4
	aA = Fn9639(m, y, 1525265, 37)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto d
	}
	aC = Fn59032(m, y, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto d
	}
	aE = Fn9639(m, aC, 1161417, 116)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto d
	}
	goto n
o:
	if au != 0 {
		goto e
	}
	goto f
g:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	au = Fn57741(m, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto g
	}
	goto o
d:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, b, R, h, r, n, j, T, o, y, q, U, V, W, d, X i
	var z, Y, A, Z, aa, e, C, ab, D, ac, ad, ae, af, ag, E, f i
	var c, F, s, ah, t, G, ai, H, aj, J, k, ak, w, K, al, L i
	var am, l, an, ao, N, ap, O, x, P, aq, ar, as, at, g i
	Q = m.G0
	b = Q - 16
	m.G0 = b
	if l1 == l2 {
		g = l1
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	n = base.I32_extend8_s(r)
	j = l1 + 1
	if j != l2 {
		goto n
	}
	if n == 36 {
		goto d
	}
n:
	if u(r+-91) < 2 {
		goto i
	}
	if r == 46 {
		goto i
	}
	Fn17829(m, l0, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = j
h:
	if c == l2 {
		goto e
	}
	F = 1
	s = R + F
	ah = *I(p.Add(a, v(u(l0))+16))
	t = ah + F
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if G != 42 {
		goto o
	}
	Fn17777(m, l0, 0, -1, h, s, t, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = c + 1
c:
	m.G0 = b + 16
	return g
e:
	g = c
	goto c
b:
	Fn17778(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn17779(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn17769(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = Fn54641(m, l0, l1, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if l1 != d {
		f = d
		goto g
	}
	z = d + 1
	if z == l2 {
		f = d
		goto g
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if Y != 92 {
		f = d
		goto g
	}
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if A != 40 {
		goto p
	}
	Fn17773(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(l0))+16))
	e = d + 2
q:
	C = Fn54638(m, l0, e, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if e != C {
		e = C
		goto q
	}
	if e == l2 {
		goto f
	}
	D = e + 1
	if D == l2 {
		goto f
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if ac != 92 {
		goto f
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	if ad != 41 {
		goto f
	}
	Fn17774(m, l0, aa)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = e + 2
g:
	if f == l1 {
		g = l1
		goto c
	}
	c = f
	goto h
i:
	if j == l2 {
		goto k
	}
	if n != 92 {
		goto k
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	y = o + -91
	if 3 < u(y) {
		goto l
	}
	if y == 2 {
		goto l
	}
m:
	Fn17829(m, l0, base.I32_extend8_s(o))
	a = m.M
	W = m.ExcPending
	if W == 0 {
		c = l1 + 2
		goto h
	}
a:
	return 0
l:
	switch o + -42 {
	case 0, 4:
		goto m
	case 1, 2, 3:
		goto d
	default:
	}
	if o != 36 {
		goto d
	}
	goto m
k:
	if n != 46 {
		goto d
	}
	q = Fn9012(m, 8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = V
	*I(p.Add(a, u(q))) = 10039448
	*I(p.Add(a, v(u(l0))+36)) = q
	*I(p.Add(a, v(u(h))+4)) = q
	c = j
	goto h
p:
	af = Fn17902(m, l0, A)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto r
	}
	E = 0
s:
	f = d + E
	goto g
r:
	E = 2
	goto s
o:
	H = c + 1
	if H == l2 {
		goto e
	}
	if G != 92 {
		goto e
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if aj != 123 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	J = c + 2
	k = Fn54643(m, J, l2, b+12)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if k == J {
		goto j
	}
	if k == l2 {
		goto b
	}
	w = k + 1
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if K == 44 {
		goto t
	}
	if w == l2 {
		goto b
	}
	if K != 92 {
		goto b
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if al != 125 {
		goto b
	}
	L = *I(p.Add(a, v(u(b))+12))
	Fn17777(m, l0, L, L, h, s, t, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	g = k + 2
	goto c
t:
	*I(p.Add(a, v(u(b))+8)) = -1
	l = Fn54643(m, w, l2, b+8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if l == l2 {
		goto b
	}
	if l+1 == l2 {
		goto b
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if ao != 92 {
		goto b
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	ap = base.B2i32(N == 125)
	if ap == 0 {
		goto b
	}
	O = *I(p.Add(a, v(u(b))+12))
	x = *I(p.Add(a, v(u(b))+8))
	if x == -1 {
		goto u
	}
	if x < O {
		goto j
	}
u:
	if N == 125 {
		goto v
	}
	P = 0
w:
	Fn17777(m, l0, O, x, h, s, t, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	g = l + P
	goto c
v:
	P = 2
	goto w
}
func Fn55627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, C, b, D, E, F, e, G, H, K, L, N, O, f, P, Q i
	var R, S, T, U, g, V, W, X, Y, Z, aa, h, ab, ac, ad, ae i
	var af, ag, r, ah, ai, aj, n, ak, d, al, o, k, s, am, an, ao i
	var ap, aq, ar, as, at, au, av, t, w, aw, ax, x, ay, az, aA, y i
	var aB, aC, aD, aE, z, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP i
	var c i
	var aQ, aR, aS, aT, aU, A, aV, aW, l, aX, B, aY j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = H, N, Q, T, W, Z, ac, af, ai, ao, ar, at, aI, aM
	q = 0
	C = m.G0
	b = C - 176
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = q
	D = *I(p.Add(a, u(l0)))
	if D == 1 {
		goto d
	}
	E = Fn55670(m, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = E
b:
	m.G0 = b + 176
	return c
d:
	switch l2 {
	case 0, 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	default:
		c = q
		goto b
	}
a:
	return 0
j:
	aM = Fn59015(m, e)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn55687(m, l0, 2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	c = aO
	goto b
k:
	aI = Fn59015(m, f)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn55690(m, l0, 3, l3, l4)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	c = aK
	goto b
l:
	at = Fn59015(m, g)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = B
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = av
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == 0 {
		goto m
	}
	aw = m.T0[w].(func(*base.Module, i) i)(m, base.I32_wrap_i64(B))
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = aw
m:
	x = Fn55699(m, l0, 4, b+8)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto n
	}
	aE = *I(p.Add(a, v(u(b))+20))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	if z == 0 {
		c = x
		goto b
	}
	aF = *I(p.Add(a, v(u(b))+8))
	m.T0[z].(func(*base.Module, i))(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto o
	}
	c = x
	goto b
p:
	ai = Fn59015(m, h)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	n = Fn55616(m, b+24, l0, 5)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = l0 + 376
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	switch al + -1 {
	case 0:
		k = 2
		goto c
	case 1:
		goto q
	default:
	}
r:
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+392)), 0, 4))) = s
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+384)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+408)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+416)), 0, 4))) = s
	Fn55122(m, l0+288)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto s
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	ar = Fn55619(m, n)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = aq
	goto b
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 374940
	r = 1815
	Fn52178(m, r, 0, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	c = r
	goto b
i:
	h = Fn52838(m, b+24, 3, 13458)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150376
	ac = Fn9639(m, h+4, 1534432, 17)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto t
	}
	goto p
h:
	g = Fn52838(m, b+24, 3, 13458)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150376
	W = Fn9639(m, g+4, 752453, 27)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto u
	}
	goto l
g:
	f = Fn52838(m, b+24, 3, 13458)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150376
	Q = Fn9639(m, f+4, 752657, 27)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto v
	}
	goto k
f:
	e = Fn52838(m, b+24, 3, 13458)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150376
	H = Fn9639(m, e+4, 752555, 27)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		goto j
	}
	L = i(m.ExcTag)
	aQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = Fn59015(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(aQ)
		m.ExcPending = 1
	}
	goto a
v:
	S = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = Fn59015(m, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	goto a
u:
	Y = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = Fn59015(m, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	goto a
t:
	ae = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = Fn59015(m, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
c:
	*I(p.Add(a, v(u(d))+40)) = k
	goto r
q:
	o = 0
	aU = *J(p.Add(a, v(u(d))+32))
	if aU == 0 {
		k = o
		goto c
	}
	A = *J(p.Add(a, v(u(d))+8))
	aV = *J(p.Add(a, u(d)))
	aW = *J(p.Add(a, v(u(d))+24))
	if v(aV+base.I64_extend_i32_u(base.B2i32(aW != 0))) <= v(A) {
		k = o
		goto c
	}
	*J(p.Add(a, v(u(d))+8)) = A + 1
	k = o
	goto c
s:
	an = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ao = Fn55619(m, n)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto a
n:
	az = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	if y == 0 {
		goto w
	}
	aB = *I(p.Add(a, v(u(b))+8))
	m.T0[y].(func(*base.Module, i))(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto x
	}
w:
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto a
x:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, aP, ab, aQ, ac, ad, aR, y, aS, aT, aU, w, aV, aW, z, A i
	var aX, ae, C, aY, af, D, ag, ah, aZ, a0, E, F, c, g, ai, aj i
	var a1, a2, ak, a3, al, am, a4, a5, a6, an, G, ao, ap, a7, a8, K i
	var L, d, l, aq, ar, a9, ba, as, bb, at, au, bc, bd, be, bf, bg i
	var N, bh, bi, O, av, bj, bk, bl, x, bm, aw, ax, P, ay, az, bn i
	var bo, Q, R, e, n, aA, aB, bp, bq, aC, br, aD, aE, bs, bt, bu i
	var aF, S, aG, aH, bv, bw, T, W, f, o, aI, aJ, bx, by, aK, bz i
	var aL, aM, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, X i
	var aN, bN, Y, bO, bP, bQ, q, bR, r, aO, bS, Z, bT, bU, bV, s j
	var bW, t j
	_, _, _, _, _, _, _, _ = a1, a4, a9, bc, bp, bs, bx, bA
	aa = *I(p.Add(a, base.MemoryEA32(m, u(l0), 20, 24)))
	aP = *I(p.Add(a, base.MemoryEA32(m, u(aa), 184, 188)))
	if aP == 0 {
		goto g
	}
	ab = Fn58053(m, aa, l0, l1, l2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if ab != 10 {
		X = ab
		goto c
	}
g:
	ac = 0
	ad = *I(p.Add(a, base.MemoryEA32(m, u(l0), 32, 36)))
	if ad&128 == ac {
		y = ac
		goto h
	}
	aR = *I(p.Add(a, base.MemoryEA32(m, u(l0), 36, 40)))
	y = i(u(aR)>>13) & 1023
h:
	aS = *I(p.Add(a, v(u(l0))+20))
	aT = i(*B(p.Add(a, base.MemoryEA32(m, u(aS), 49, 50))))
	if aT&128 != 0 {
		ae = ad
		C = 3
		goto i
	}
	aU = i(*B(p.Add(a, base.MemoryEA32(m, 0, 18514676, 18514677))))
	if aU != 0 {
		goto d
	}
	w = *I(p.Add(a, k[21]))
	aN = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, w, i(64), 8)))))
	if -1 < aN {
		Y = aN
		goto j
	}
	bN = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, w, i(72), 8)))))
	Y = bN
j:
	bO = base.I64_div_u_s(Y, j(496))
	bP = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, w, i(2752), 8)))))
	if v(Y+bO<<4+12) <= v(bP) {
		goto d
	}
	Fn57126(m, w)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
d:
	aW = *I(p.Add(a, v(u(l0))+20))
	z = *I(p.Add(a, base.MemoryEA32(m, u(aW), 48, 52)))
	if z&524288 != 0 {
		goto k
	}
	A = i(u(z)>>7) & 2
l:
	if z&32768 == 0 {
		N = A
		goto e
	}
	aX = *I(p.Add(a, v(u(l0))+32))
	ae = aX
	C = A
i:
	if ae&65472 != 64 {
		N = C
		goto e
	}
	aY = *I(p.Add(a, base.MemoryEA32(m, u(l0), 380, 384)))
	if aY != 0 {
		goto m
	}
	af = *I(p.Add(a, v(u(l0))+8))
	D = *I(p.Add(a, base.MemoryEA32(m, u(af), 20, 24)))
	ag = *I(p.Add(a, base.MemoryEA32(m, u(D), 40, 44)))
	bQ = j(*U(p.Add(a, v(u(D))+28)))
	if v(base.I64_extend_i32_u(ag)+1152) <= v(bQ) {
		E = D
		F = ag
		goto n
	}
	ah = Fn59052(m, af, 1152)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, base.MemoryEA32(m, u(ah), 40, 44)))
	E = ah
	F = a0
n:
	c = E + F
	*I(p.Add(a, v(u(l0))+380)) = c
	*I(p.Add(a, base.MemoryEA32(m, u(E), 40, 44))) = F + 1152
	g = 0
	ai = c + 16
	q = 0
	*J(p.Add(a, base.MemoryEA32(m, u(ai), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA32(m, u(c+8), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA32(m, u(c), 548, 552))) = g
	*J(p.Add(a, v(u(c))+540)) = q
	*J(p.Add(a, u(c))) = q
	*I(p.Add(a, base.MemoryEA32(m, u(c+24), 0, 4))) = g
	aj = c + 28
	*I(p.Add(a, u(ai))) = aj
	*I(p.Add(a, v(u(c))+12)) = aj
	a1 = 20
	a2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4)))))
	ak = 1
	a3 = a2 + ak
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), u(a3))
	*J(p.Add(a, base.MemoryEA32(m, u(c), 552, 560))) = q
	al = c + 560
	*J(p.Add(a, base.MemoryEA32(m, u(al), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA32(m, u(c), 1092, 1096))) = g
	*J(p.Add(a, v(u(c))+1084)) = q
	*I(p.Add(a, base.MemoryEA32(m, u(c+568), 0, 4))) = g
	am = c + 572
	*I(p.Add(a, v(u(c))+556)) = am
	*I(p.Add(a, u(al))) = am
	a4 = 564
	a5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4)))))
	a6 = a5 + ak
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4))), u(a6))
	*H(p.Add(a, base.MemoryEA32(m, u(c), 1144, 1146))) = h(g)
	*I(p.Add(a, v(u(c))+1100)) = g
	*B(p.Add(a, v(u(c))+1098)) = b(g)
	*I(p.Add(a, v(u(c))+1112)) = g
	an = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, base.MemoryEA32(m, u(an), 20, 24)))
	ao = *I(p.Add(a, base.MemoryEA32(m, u(G), 40, 44)))
	bR = j(*U(p.Add(a, v(u(G))+28)))
	if v(base.I64_extend_i32_u(ao)+1152) <= v(bR) {
		K = G
		L = ao
		goto o
	}
	ap = Fn59052(m, an, 1152)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *I(p.Add(a, base.MemoryEA32(m, u(ap), 40, 44)))
	K = ap
	L = a8
o:
	d = K + L
	*I(p.Add(a, base.MemoryEA32(m, u(l0), 384, 388))) = d
	*I(p.Add(a, base.MemoryEA32(m, u(K), 40, 44))) = L + 1152
	l = 0
	aq = d + 16
	r = 0
	*J(p.Add(a, base.MemoryEA32(m, u(aq), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA32(m, u(d+8), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA32(m, u(d), 548, 552))) = l
	*J(p.Add(a, v(u(d))+540)) = r
	*J(p.Add(a, u(d))) = r
	*I(p.Add(a, base.MemoryEA32(m, u(d+24), 0, 4))) = l
	ar = d + 28
	*I(p.Add(a, u(aq))) = ar
	*I(p.Add(a, v(u(d))+12)) = ar
	a9 = 20
	ba = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(20), 4)))))
	as = 1
	bb = ba + as
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(20), 4))), u(bb))
	*J(p.Add(a, base.MemoryEA32(m, u(d), 552, 560))) = r
	at = d + 560
	*J(p.Add(a, base.MemoryEA32(m, u(at), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA32(m, u(d), 1092, 1096))) = l
	*J(p.Add(a, v(u(d))+1084)) = r
	*I(p.Add(a, base.MemoryEA32(m, u(d+568), 0, 4))) = l
	au = d + 572
	*I(p.Add(a, v(u(d))+556)) = au
	*I(p.Add(a, u(at))) = au
	bc = 564
	bd = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(564), 4)))))
	be = bd + as
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(564), 4))), u(be))
	*H(p.Add(a, base.MemoryEA32(m, u(d), 1144, 1146))) = h(l)
	*I(p.Add(a, v(u(d))+1100)) = l
	*B(p.Add(a, v(u(d))+1098)) = b(l)
	*I(p.Add(a, v(u(d))+1112)) = l
m:
	bf = Fn58055(m, 2, l0, l1, l2)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	O = bf
	av = C
p:
	if O != 1000 {
		X = O
		goto c
	}
	bj = *I(p.Add(a, v(u(l0))+20))
	bk = i(*B(p.Add(a, base.MemoryEA32(m, u(bj), 49, 50))))
	if bk&128 != 0 {
		goto q
	}
	bl = i(*B(p.Add(a, base.MemoryEA32(m, 0, 18514676, 18514677))))
	if bl != 0 {
		goto b
	}
	x = *I(p.Add(a, k[21]))
	aO = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, x, i(64), 8)))))
	if -1 < aO {
		Z = aO
		goto r
	}
	bS = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, x, i(72), 8)))))
	Z = bS
r:
	bT = base.I64_div_u_s(Z, j(496))
	bU = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, x, i(2752), 8)))))
	if v(Z+bT<<4+12) <= v(bU) {
		goto b
	}
	Fn57126(m, x)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
b:
	bG = *I(p.Add(a, v(u(l0))+20))
	bH = i(*B(p.Add(a, base.MemoryEA32(m, u(bG), 49, 50))))
	if bH&128 == 0 {
		goto f
	}
	bI = *I(p.Add(a, v(u(l0))+32))
	if bI&65472 != 64 {
		goto f
	}
	bJ = Fn58055(m, 33, l0, l1, l2)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	return bJ
c:
	return X
a:
	return 0
e:
	bh = Fn58047(m, N, 2, l0, y, l1, l2, l3)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	O = bh
	av = N
	goto p
k:
	A = 3
	goto l
q:
	aw = *I(p.Add(a, base.MemoryEA32(m, u(l0), 384, 388)))
	if aw != 0 {
		goto s
	}
	ax = *I(p.Add(a, v(u(l0))+8))
	P = *I(p.Add(a, base.MemoryEA32(m, u(ax), 20, 24)))
	ay = *I(p.Add(a, base.MemoryEA32(m, u(P), 40, 44)))
	bV = j(*U(p.Add(a, v(u(P))+28)))
	if v(base.I64_extend_i32_u(ay)+1152) <= v(bV) {
		Q = P
		R = ay
		goto t
	}
	az = Fn59052(m, ax, 1152)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *I(p.Add(a, base.MemoryEA32(m, u(az), 40, 44)))
	Q = az
	R = bo
t:
	e = Q + R
	*I(p.Add(a, v(u(l0))+380)) = e
	*I(p.Add(a, base.MemoryEA32(m, u(Q), 40, 44))) = R + 1152
	n = 0
	aA = e + 16
	s = 0
	*J(p.Add(a, base.MemoryEA32(m, u(aA), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA32(m, u(e+8), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA32(m, u(e), 548, 552))) = n
	*J(p.Add(a, v(u(e))+540)) = s
	*J(p.Add(a, u(e))) = s
	*I(p.Add(a, base.MemoryEA32(m, u(e+24), 0, 4))) = n
	aB = e + 28
	*I(p.Add(a, u(aA))) = aB
	*I(p.Add(a, v(u(e))+12)) = aB
	bp = 20
	bq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(20), 4)))))
	aC = 1
	br = bq + aC
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(20), 4))), u(br))
	*J(p.Add(a, base.MemoryEA32(m, u(e), 552, 560))) = s
	aD = e + 560
	*J(p.Add(a, base.MemoryEA32(m, u(aD), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA32(m, u(e), 1092, 1096))) = n
	*J(p.Add(a, v(u(e))+1084)) = s
	*I(p.Add(a, base.MemoryEA32(m, u(e+568), 0, 4))) = n
	aE = e + 572
	*I(p.Add(a, v(u(e))+556)) = aE
	*I(p.Add(a, u(aD))) = aE
	bs = 564
	bt = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(564), 4)))))
	bu = bt + aC
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(564), 4))), u(bu))
	*H(p.Add(a, base.MemoryEA32(m, u(e), 1144, 1146))) = h(n)
	*I(p.Add(a, v(u(e))+1100)) = n
	*B(p.Add(a, v(u(e))+1098)) = b(n)
	*I(p.Add(a, v(u(e))+1112)) = n
	aF = *I(p.Add(a, v(u(l0))+8))
	S = *I(p.Add(a, base.MemoryEA32(m, u(aF), 20, 24)))
	aG = *I(p.Add(a, base.MemoryEA32(m, u(S), 40, 44)))
	bW = j(*U(p.Add(a, v(u(S))+28)))
	if v(base.I64_extend_i32_u(aG)+1152) <= v(bW) {
		T = S
		W = aG
		goto u
	}
	aH = Fn59052(m, aF, 1152)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *I(p.Add(a, base.MemoryEA32(m, u(aH), 40, 44)))
	T = aH
	W = bw
u:
	f = T + W
	*I(p.Add(a, v(u(l0))+384)) = f
	*I(p.Add(a, base.MemoryEA32(m, u(T), 40, 44))) = W + 1152
	o = 0
	aI = f + 16
	t = 0
	*J(p.Add(a, base.MemoryEA32(m, u(aI), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA32(m, u(f+8), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA32(m, u(f), 548, 552))) = o
	*J(p.Add(a, v(u(f))+540)) = t
	*J(p.Add(a, u(f))) = t
	*I(p.Add(a, base.MemoryEA32(m, u(f+24), 0, 4))) = o
	aJ = f + 28
	*I(p.Add(a, u(aI))) = aJ
	*I(p.Add(a, v(u(f))+12)) = aJ
	bx = 20
	by = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(20), 4)))))
	aK = 1
	bz = by + aK
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(20), 4))), u(bz))
	*J(p.Add(a, base.MemoryEA32(m, u(f), 552, 560))) = t
	aL = f + 560
	*J(p.Add(a, base.MemoryEA32(m, u(aL), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA32(m, u(f), 1092, 1096))) = o
	*J(p.Add(a, v(u(f))+1084)) = t
	*I(p.Add(a, base.MemoryEA32(m, u(f+568), 0, 4))) = o
	aM = f + 572
	*I(p.Add(a, v(u(f))+556)) = aM
	*I(p.Add(a, u(aL))) = aM
	bA = 564
	bB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(564), 4)))))
	bC = bB + aK
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(564), 4))), u(bC))
	*H(p.Add(a, base.MemoryEA32(m, u(f), 1144, 1146))) = h(o)
	*I(p.Add(a, v(u(f))+1100)) = o
	*B(p.Add(a, v(u(f))+1098)) = b(o)
	*I(p.Add(a, v(u(f))+1112)) = o
	bD = *I(p.Add(a, v(u(l0))+384))
	bE = 1
	*B(p.Add(a, base.MemoryEA32(m, u(bD), 1145, 1146))) = b(bE)
	goto b
s:
	bF = 1
	*B(p.Add(a, base.MemoryEA32(m, u(aw), 1145, 1146))) = b(bF)
	goto b
f:
	bL = Fn58047(m, av, 33, l0, y, l1, l2, l3)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	X = bL
	goto c
}
func Fn58145(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var e, K, L, N, O, P, Q, R, r, S, s, T j
	var V, d, W, X, Y, t, Z, aa, c, h, ab, w, ac, ad, ae, x i
	var y, l, af, z, g, ag, f, n, A, ah, C, D, E, ai, aj, F i
	var ak, al, o, am, an, ao, ap, G, aq, ar, as, at, au, av, q, aw i
	var ax, ay, az, aA, aB, aC, aD, aE, aF i
	_, _ = ak, aD
	e = l2
	V = m.G0
	d = V - 64
	m.G0 = d
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 33, 1))))
	if W&4 != 0 {
		goto d
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	Y = i(*H(p.Add(a, v(u(l1))+2)))
	t = 0
	Z = Fn57934(m, l0, X, Y, t, d+60, t, 1, 64)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4))) = 322
	*I(p.Add(a, v(u(d))+52)) = 513281
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 356, 4)))
	K = *J(p.Add(a, v(u(d))+52))
	*J(p.Add(a, u(d))) = K
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	Fn52839(m, c+4, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	L = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
	if v(e) <= v(L) {
		goto g
	}
	*J(p.Add(a, v(u(c))+64)) = e
g:
	w = c + 72
	ac = Fn58146(m, w)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto h
	}
	*I(p.Add(a, v(u(c))+60)) = 13
b:
	ay = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), u(ay))
	az = base.AtomicLoad32_8u(m, c, i(32))
	if az != 1 {
		goto d
	}
	aA = 0
	base.AtomicStore32_8(m, c, i(32), aA)
	aB = *I(p.Add(a, v(u(c))+8))
	Fn57688(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = 0
	aE = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[20])) = aE + 1
d:
	m.G0 = d + 64
	return
i:
	Fn58989(m, 1467718, 339645, 176)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	ae = base.B2i32(e == 0)
	if e == 0 {
		goto j
	}
	x = 6
k:
	if 127 < u(h) {
		goto l
	}
	y = 2
m:
	l = Z + x + y
	af = *I(p.Add(a, base.MemoryEA(m, 0, 14870568, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 65616, 4)))
	g = af - z
	if u(l) <= u(g) {
		goto n
	}
	f = c + 76
o:
	if ae == 0 {
		goto p
	}
	n = f + 1
	A = 98
q:
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(A)
	if 127 < u(h) {
		goto r
	}
	C = 1
	D = h
	E = h
s:
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(E)
	ai = *I(p.Add(a, v(u(l1))+8))
	aj = i(*H(p.Add(a, v(u(l1))+2)))
	F = 0
	ak = Fn57937(m, n+C+D, l0, ai, aj, F, F, 1, 64)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if u(l) < u(g) {
		goto t
	}
	o = 0
	*I(p.Add(a, v(u(d))+48)) = o
	*J(p.Add(a, v(u(d))+40)) = 0
	*I(p.Add(a, v(u(d))+24)) = o
	*B(p.Add(a, v(u(d))+20)) = b(o)
	*J(p.Add(a, v(u(d))+12)) = 6605659701760
	r = j(*U(p.Add(a, k[22])))
	S = j(*U(p.Add(a, v(u(c))+v(k[23]))))
	s = r * S
	T = *J(p.Add(a, base.MemoryEA(m, 0, 18459624, 8)))
	if v(T) <= v(s+r) {
		goto c
	}
	if l == g {
		goto e
	}
	if g == 0 {
		goto e
	}
	am = *I(p.Add(a, v(u(c))+72))
	an = *I(p.Add(a, v(u(c))+v(k[24])))
	base.MemoryCopy(m, am+an, c+76, g)
e:
	ao = Fn58147(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto u
	}
	*I(p.Add(a, v(u(c))+60)) = 13
	goto b
n:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	f = ag + z
	goto o
j:
	x = 0
	goto k
l:
	y = 3
	goto m
p:
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6, 1))) = b(e)
	N = j(v(e) >> 8)
	*B(p.Add(a, v(u(f))+5)) = b(N)
	O = j(v(e) >> 16)
	*B(p.Add(a, v(u(f))+4)) = b(O)
	P = j(v(e) >> 24)
	*B(p.Add(a, v(u(f))+3)) = b(P)
	Q = j(v(e) >> 32)
	*B(p.Add(a, v(u(f))+2)) = b(Q)
	R = j(v(e) >> 40)
	*B(p.Add(a, v(u(f))+1)) = b(R)
	n = f + 7
	A = 97
	goto q
r:
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))) = b(h)
	ah = *I(p.Add(a, v(u(d))+60))
	C = 2
	D = ah
	E = i(u(h)>>8) | -128
	goto s
t:
	ax = *I(p.Add(a, v(u(c))+v(k[24])))
	*I(p.Add(a, v(u(c))+v(k[24]))) = ax + l
	goto b
f:
	q = l - g
	if q == 0 {
		goto v
	}
	aw = *I(p.Add(a, v(u(c))+72))
	base.MemoryCopy(m, aw, c+g+76, q)
v:
	*I(p.Add(a, v(u(c))+v(k[24]))) = q
	goto b
c:
	av = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, v(u(l0))+32)) = av | 1024
	goto f
u:
	G = *I(p.Add(a, u(c)))
	if G == -1 {
		goto i
	}
	aq = *I(p.Add(a, v(u(c))+72))
	ar = *I(p.Add(a, k[22]))
	as = Fn57613(m, d+12, 1429907, G, aq, s, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, v(u(c))+v(k[23])))
	*I(p.Add(a, v(u(c))+v(k[23]))) = au + 1
	if as == 10 {
		goto f
	}
	goto c
	goto c
}
func Fn58257(m *base.Module, l0 int32) {
	a := m.M
	var f, ad, c, E, F, ae, af, G, ag, K, L, ah, ai, aj, N, ak i
	var s, t, g, O, q, al, l, am, an, P, ao, ap, Q, aq, ar, as i
	var R, w, at, S, au, av, T, aw, d, x, n, V, W, ax, ay, az i
	var X, Y, aA, aB, aC, y, aD, aE, aF, aG, aH, aI, aJ, aK, aL, Z i
	var z, aa, A, C, aM, D, ab, r, aN, aO, aP, aQ i
	var o, aR, ac, aS, aT, aU, e, aV, aW j
	_, _, _, _, _, _, _ = ae, ah, aq, ax, aA, aK, aP
	f = 0
	o = 0
	ad = m.G0
	c = ad - 1168
	m.G0 = c
	E = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = f
	F = c + 44
	*I(p.Add(a, u(E))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 564, 4))) = f
	*J(p.Add(a, v(u(c))+556)) = o
	*I(p.Add(a, v(u(c))+28)) = F
	ae = 36
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(36), 4)))))
	G = 1
	ag = af + G
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(36), 4))), u(ag))
	K = c + 576
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 4))) = f
	L = c + 588
	*I(p.Add(a, u(K))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 568, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1108, 4))) = f
	*J(p.Add(a, v(u(c))+1100)) = o
	*I(p.Add(a, v(u(c))+572)) = L
	ah = 580
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(580), 4)))))
	aj = ai + G
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(580), 4))), u(aj))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1116, 4))) = f
	*B(p.Add(a, v(u(c))+1114)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 4))) = f
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 4)))
	ak = m.G1
	s = l0 + 308
	if N == s {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ak+384)), 0, 4)))
	g = N
f:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	aR = *J(p.Add(a, v(u(g))+24))
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8)))
	*I(p.Add(a, v(u(c))+20)) = 0
	q = Fn54112(m, ac, t, c+20, 0, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 100, 4)))
	if l == 0 {
		goto b
	}
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	if aS != aR {
		goto b
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	if am != O {
		goto b
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	if an == -1 {
		goto b
	}
	P = *I(p.Add(a, v(u(l))+20))
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	if aT == ac {
		goto g
	}
b:
	Fn54131(m, q, t, c+20, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
c:
	Z = *I(p.Add(a, v(u(g))+4))
	if Z == 0 {
		goto h
	}
	z = Z
i:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if aa != 0 {
		z = aa
		goto i
	}
	D = z
j:
	if D != s {
		g = D
		goto f
	}
e:
	ab = l0 + 304
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 4)))
	if r == 0 {
		goto k
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn57886(m, ab, aN)
	a = m.M
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	Fn57886(m, ab, aO)
	a = m.M
	Fn9058(m, r)
	a = m.M
k:
	*I(p.Add(a, v(u(l0))+304)) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 8))) = 0
	aP = Fn53157(m, c+24)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto d
	}
	m.G0 = c + 1168
	return
a:
	aJ = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = Fn53157(m, c+24)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto d
	}
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
d:
	return
g:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 48, 4)))
	Q = i(u(ap)>>1) & 15
	if Q != 0 {
		goto l
	}
	aU = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, v(u(c))+8)) = aU
m:
	av = *I(p.Add(a, k[25]))
	T = Fn53429(m, av, O, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if T == 0 {
		goto n
	}
	d = c + 24
	x = 1
	n = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	V = c + 576
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(x)
	*I(p.Add(a, v(u(d))+1084)) = n
	*J(p.Add(a, v(u(d))+1076)) = e
	W = c + 588
	*I(p.Add(a, v(u(d))+548)) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 4))) = n
	*I(p.Add(a, u(V))) = W
	ax = 556
	ay = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	az = ay + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(az))
	*J(p.Add(a, u(d))) = e
	X = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = n
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = n
	Y = c + 44
	*I(p.Add(a, v(u(d))+4)) = Y
	*I(p.Add(a, u(X))) = Y
	aA = 12
	aB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aC = aB + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aC))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(n)
	*B(p.Add(a, v(u(d))+1090)) = b(n)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = 1392
	*I(p.Add(a, v(u(c))+1160)) = 515677
	aV = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, u(c))) = aV
	y = 0
	aD = Fn53750(m, g+32, c+8, 2, y, y, c, c+24, y)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn54452(m, l, aD, -1, c+24)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn57561(m, c+24)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn53430(m, T)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
n:
	Fn54131(m, q, t, c+20, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto c
l:
	*I(p.Add(a, v(u(c))+8)) = i(512) << (uint(Q) % 32) & 130048
	aq = 0
	ar = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	as = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	R = (ar | as<<16) & 131071
	if R != 0 {
		goto o
	}
	w = 147456
p:
	*H(p.Add(a, v(u(c))+12)) = h(w)
	at = i(*B(p.Add(a, v(u(c))+14)))
	S = 16
	au = i(u(at<<(uint(S)%32)&16515072|w) >> (uint(S) % 32))
	*B(p.Add(a, v(u(c))+14)) = b(au)
	goto m
o:
	w = R | 131072
	goto p
h:
	A = g
q:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if A != aM {
		A = C
		goto q
	}
	D = C
	goto j
}
func Fn58330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ap, c, E, aq, d, g, ar, as, F, at, G, au, K, t, av, aw i
	var L, e, ax, N, w, ay, az, aA, n, aB, aC, O, aD, aE, aF, aG i
	var P, x, Q, aH, R, aI, S, T, aJ, aK, aL, V, aM, W, aN, X i
	var aO, Y, k, aP, y, o, Z, z, A, aQ, aR, aa, aS, aT, C, ab i
	var aU, aV, ac, D, ad, ae, q, r, af, aW, ag, f, s, aX, ah, ai i
	var aY, aZ, a0, aj, ak, al, am, a1, l, a2, an i
	var a3, ao, a4 j
	_ = aE
	ap = m.G0
	c = ap - 32
	m.G0 = c
	if l4 == 0 {
		goto h
	}
	E = l3 + 12
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	d = l4
i:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(u(aq^-1)>>6)&1<<2)), 56, 4)))
	if g == -1 {
		goto d
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 47, 1))))
	if ar&4 == 0 {
		t = g
		goto j
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	F = as + g*12
	at = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 16, 4)))
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 2))))
	if au&4095 != 0 {
		goto k
	}
	K = G & 32767
l:
	t = K
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 156
	*I(p.Add(a, v(u(c))+24)) = 340804
	a3 = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = a3
	Fn57954(m, l1, l3, t, c+8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(E+t<<2)), 0, 4)))
	if aw&1073741824 == 0 {
		goto m
	}
	L = 0
	e = Fn59055(m, L, 1, L)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if e == 0 {
		goto n
	}
	N = e + 16
	ao = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = ao
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ao
	w = e + 24
	ay = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = ay
	*I(p.Add(a, u(N))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = e
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4)))))
	aA = az + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4))), u(aA))
n:
	n = c + 24
	aB = *I(p.Add(a, v(u(l1))+20))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 48, 4)))
	O = i(u(aC)>>1) & 15
	if O != 0 {
		goto o
	}
	a4 = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = a4
p:
	S = 0
	T = Fn56658(m, l0, l1, l2, l3, c+24, g, c+20, S, e, S)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if T == 0 {
		goto q
	}
	aK = *I(p.Add(a, v(u(c))+20))
	ag = T
	f = aK
	s = e
r:
	if f != -1 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = -1
	aX = 0
	*B(p.Add(a, v(u(d))+16)) = b(aX)
	l = s
b:
	if l == 0 {
		goto d
	}
	Fn58326(m, l)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
d:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	if an != 0 {
		d = an
		goto i
	}
h:
	m.G0 = c + 32
	return
k:
	K = i(u(G) >> 16)
	goto l
a:
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = al
	a1 = 0
	*B(p.Add(a, v(u(d))+16)) = b(a1)
	*I(p.Add(a, v(u(d))+12)) = ak
	l = am
	goto b
c:
	af = 0
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 1))))
	if aW != 1 {
		ak = q
		al = r
		am = af
		goto e
	}
	ag = q
	f = r
	s = af
	goto r
f:
	q = l2 + y
	r = ae
	goto c
q:
	ad = -1
	*I(p.Add(a, v(u(c))+20)) = ad
	ak = 0
	al = ad
	am = e
	goto e
m:
	aL = *I(p.Add(a, v(u(l1))+44))
	V = aL & 67108864
	if V == 0 {
		k = g
		goto t
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	W = aM + g*12
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 16, 4)))
	aO = i(*H(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 2))))
	if aO&4095 != 0 {
		goto u
	}
	Y = X & 32767
v:
	k = Y
t:
	if k != 0 {
		goto w
	}
	y = 0
x:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(E+k<<2)), 0, 4)))
	if -1 < o {
		goto y
	}
	Z = -1
	*I(p.Add(a, v(u(c))+20)) = Z
	ae = Z
	goto f
o:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(n))) = aD&-131072 | i(512)<<(uint(O)%32)&130048
	aE = 0
	aF = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	aG = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	P = (aF | aG<<16) & 131071
	if P != 0 {
		goto z
	}
	x = 147456
A:
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 2))) = h(x)
	Q = c + 30
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	R = 16
	aI = i(u(aH<<(uint(R)%32)&16515072|x) >> (uint(R) % 32))
	*B(p.Add(a, u(Q))) = b(aI)
	goto p
z:
	x = P | 131072
	goto A
u:
	Y = i(u(X) >> 16)
	goto v
w:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8+k<<2)), 0, 4)))
	y = aP & 268435455
	goto x
y:
	if o&536870912 != 0 {
		goto B
	}
	if o&268435456 != 0 {
		goto g
	}
	z = o&268435455 - y
	*I(p.Add(a, v(u(c))+20)) = z
	switch z + 5 {
	case 0:
		goto g
	default:
		ae = z
		goto f
	case 3:
	}
B:
	if V == 0 {
		aa = k
		goto C
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	aR = i(*H(p.Add(a, base.MemoryEA(m, v(u(aQ+k<<1)), 0, 2))))
	aa = aR
C:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS+aa*12)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	if C != 0 {
		goto D
	}
	ab = 0
	ac = ab
	D = ab
E:
	*I(p.Add(a, v(u(c))+20)) = D
	q = ac
	r = D
	goto c
g:
	A = 0
	*I(p.Add(a, v(u(c))+20)) = A
	q = A
	r = A
	goto c
D:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	ac = aU
	D = aV
	goto E
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = f
	ah = 0
	*B(p.Add(a, v(u(d))+16)) = b(ah)
	ai = *I(p.Add(a, v(u(d))+12))
	if ai == ah {
		goto F
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if u(f) <= u(aY) {
		aj = ai
		goto G
	}
F:
	aZ = Fn57873(m, d, f)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aj = aZ
G:
	if f == 0 {
		l = s
		goto b
	}
	base.MemoryCopy(m, aj, ag, f)
	l = s
	goto b
}
func Fn58510(m *base.Module) int32 {
	a := m.M
	var S, c, T, W, x, y, z, A, X, l, g, C, r, Y, Z, aa i
	var s, ab, ac, ad, ae, af, o, ag, d, q, D, f, ah, ai, n, aj i
	var E, t, ak, al, am, F, an, ao, ap, G, aq, ar, as, K, at, L i
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var N, aK, O, aL, P, Q, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV i
	var aW, aX, aY i
	var R, aZ, w, a0, a1, e, a2, a3, a4 j
	_, _, _, _, _, _, _, _, _, _, _ = ah, ak, an, aq, aB, aD, aO, aR, aT, aV, aX
	S = m.G0
	c = S - 1328
	m.G0 = c
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18516456, 4)))
	Fn52827(m, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	x = c + 724
	y = c + 180
	z = *I(p.Add(a, k[26]))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	X = *I(p.Add(a, u(z)))
	l = X
f:
	if l == A {
		goto g
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if C == 0 {
		goto d
	}
	r = Fn53374(m, C)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 113, 1))))
	if Z&32 != 0 {
		goto d
	}
	aa = *I(p.Add(a, v(u(r))+20))
	s = Fn55504(m, c+1300, 4, aa, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1316, 4)))
	if ac != 0 {
		goto h
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	Fn52830(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	af = i(*B(p.Add(a, k[27])))
	if af != 0 {
		goto e
	}
	o = *I(p.Add(a, k[21]))
	R = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, o, i(64), 8)))))
	if -1 < R {
		w = R
		goto i
	}
	aZ = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, o, i(72), 8)))))
	w = aZ
i:
	a0 = base.I64_div_u_s(w, j(496))
	a1 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, o, i(2752), 8)))))
	if v(w+a0<<4+12) <= v(a1) {
		goto e
	}
	Fn57126(m, o)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
e:
	d = c + 160
	q = c + 168
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = e
	D = c + 176
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = f
	*I(p.Add(a, u(q))) = y
	*J(p.Add(a, v(u(c))+160)) = e
	*I(p.Add(a, v(u(c))+700)) = f
	*J(p.Add(a, v(u(c))+692)) = e
	*I(p.Add(a, v(u(c))+164)) = y
	ah = 172
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(172), 4)))))
	n = 1
	aj = ai + n
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(172), 4))), u(aj))
	E = c + 720
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = f
	t = c + 712
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+704)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+1244)) = f
	*J(p.Add(a, v(u(c))+1236)) = e
	*I(p.Add(a, v(u(c))+712)) = x
	*I(p.Add(a, v(u(c))+708)) = x
	ak = 716
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(716), 4)))))
	am = al + n
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(716), 4))), u(am))
	*I(p.Add(a, v(u(c))+1252)) = f
	*B(p.Add(a, v(u(c))+1250)) = b(f)
	*I(p.Add(a, v(u(c))+1264)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	*J(p.Add(a, u(t))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(n)
	*I(p.Add(a, v(u(d))+1084)) = f
	*J(p.Add(a, v(u(d))+1076)) = e
	F = c + 724
	*I(p.Add(a, v(u(d))+548)) = F
	*I(p.Add(a, u(E))) = f
	*I(p.Add(a, u(t))) = F
	an = 556
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	ap = ao + n
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(ap))
	*J(p.Add(a, u(d))) = e
	*J(p.Add(a, u(q))) = e
	*I(p.Add(a, v(u(d))+540)) = f
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, u(D))) = f
	G = c + 180
	*I(p.Add(a, v(u(d))+4)) = G
	*I(p.Add(a, u(q))) = G
	aq = 12
	ar = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	as = ar + n
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(as))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(f)
	*B(p.Add(a, v(u(d))+1090)) = b(f)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1324, 4))) = 2629
	*I(p.Add(a, v(u(c))+1320)) = 503904
	a2 = *J(p.Add(a, v(u(c))+1320))
	*J(p.Add(a, u(c))) = a2
	K = r + 128
	Fn58611(m, K, 0, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	L = Fn53755(m, c+160, 8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = 128
	av = *I(p.Add(a, u(g)))
	aw = Fn58508(m, av, c+160)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto j
	}
	Fn57561(m, c+160)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(g))+28))
	Fn52831(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn53157(m, c+160)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
h:
	aD = Fn55506(m, s)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
g:
	aF = *I(p.Add(a, k[26]))
	Fn52836(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG == 0 {
		m.G0 = c + 1328
		return base.B2i32(l != A)
	}
b:
	return 0
d:
	l = l + 4
	goto f
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = 11150376
	aT = Fn59015(m, Q)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	aV = Fn53157(m, c+160)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	aX = Fn55506(m, s)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	goto d
c:
	aQ = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aR = Fn55506(m, s)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto b
a:
	aN = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aO = Fn53157(m, c+160)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto c
j:
	Fn57561(m, c+160)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, v(u(g))+28))
	Fn52831(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(g))+12))
	if N != 0 {
		P = N
		goto l
	}
	aK = *I(p.Add(a, u(g)))
	O = Fn58696(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*I(p.Add(a, v(u(g))+12)) = O
	P = O
l:
	*I(p.Add(a, v(u(c))+1320)) = P
	Q = Fn57682(m, c+8, 3, 12880, c+1320)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto k
	goto b
}
func Fn58576(m *base.Module, l0 int32) int32 {
	a := m.M
	var ab, ac, c, ad, ae, t, w, x, n, y, z, o, af, ag, q, A i
	var C, D, E, ah, ai, aj, ak, al, F, am, an, G, K, ao, ap, aq i
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, r, L, e, N i
	var aD, aE, aF, O, P, aG, aH, aI, s, f, Q, R, aJ, aK, aL, T i
	var W, aM, aN, aO, X, aP, aQ, aR, l, aS, Y, aT, aU, aV, aW, aX i
	var aY, aZ, Z, a0, a1, aa i
	var a2, a3, g, d, a4, a5, a6, a7, a8, a9 j
	_, _, _, _, _, _, _, _, _, _, _ = aD, aG, aJ, aM, aY, a0, a4, a5, a6, a7, a8
	ab = 0
	ac = m.G0
	c = ac - 1152
	m.G0 = c
	ad = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	ae = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	t = ad | ae<<16
	w = t & 131071
	if w == 16384 {
		o = ab
		goto e
	}
	x = 0
	n = 10
f:
	y = x + 64
	z = 1
	if u(z<<(uint(n)%32)) < u(w) {
		x = y
		n = n + z
		goto f
	}
	o = y
e:
	if t&131072 == 0 {
		E = o
		goto g
	}
	af = 0
	ag = *I(p.Add(a, k[28]))
	q = 10
	A = af
h:
	C = A + 2
	D = 1
	if u(D<<(uint(q)%32)) < u(ag&131071) {
		q = q + D
		A = C
		goto h
	}
	E = C | o
g:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn58575(m, c, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	Fn58574(m, c+1140, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	if ak < 0 {
		goto i
	}
	F = c
j:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1140, 4)))
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1151, 1))))
	if an < 0 {
		goto k
	}
	G = c + 1140
l:
	K = Fn53470(m, ah, F, G, E|6144, 5, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto m
	}
	ax = i(*S(p.Add(a, v(u(c))+1151)))
	if -1 < ax {
		goto n
	}
	ay = *I(p.Add(a, v(u(c))+1140))
	az = *I(p.Add(a, v(u(c))+1148))
	Fn9018(m, ay, az&2147483647)
	a = m.M
n:
	aA = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aA {
		goto o
	}
	aB = *I(p.Add(a, u(c)))
	aC = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
o:
	if K != 10 {
		aa = K
		goto p
	}
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(r)
	L = c + 8
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = g
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = e
	N = c + 20
	*I(p.Add(a, u(L))) = N
	*J(p.Add(a, u(c))) = g
	*I(p.Add(a, v(u(c))+540)) = e
	*J(p.Add(a, v(u(c))+532)) = g
	*I(p.Add(a, v(u(c))+4)) = N
	aD = 12
	aE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	aF = aE + r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(aF))
	O = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = e
	P = c + 564
	*I(p.Add(a, u(O))) = P
	*J(p.Add(a, v(u(c))+544)) = g
	*I(p.Add(a, v(u(c))+1084)) = e
	*J(p.Add(a, v(u(c))+1076)) = g
	*I(p.Add(a, v(u(c))+548)) = P
	aG = 556
	aH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	aI = aH + r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(aI))
	*I(p.Add(a, v(u(c))+1092)) = e
	*B(p.Add(a, v(u(c))+1090)) = b(e)
	*I(p.Add(a, v(u(c))+1104)) = e
	s = 1
	f = 0
	d = 0
	*J(p.Add(a, v(u(c))+544)) = d
	Q = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = d
	*J(p.Add(a, v(u(c))+1120)) = d
	*B(p.Add(a, v(u(c))+1128)) = b(s)
	*I(p.Add(a, v(u(c))+1084)) = f
	*J(p.Add(a, v(u(c))+1076)) = d
	R = c + 564
	*I(p.Add(a, v(u(c))+548)) = R
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = f
	*I(p.Add(a, u(Q))) = R
	aJ = 556
	aK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	aL = aK + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(aL))
	*J(p.Add(a, u(c))) = d
	T = c + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = d
	*I(p.Add(a, v(u(c))+540)) = f
	*J(p.Add(a, v(u(c))+532)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = f
	W = c + 20
	*I(p.Add(a, v(u(c))+4)) = W
	*I(p.Add(a, u(T))) = W
	aM = 12
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	aO = aN + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(aO))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = d
	*H(p.Add(a, v(u(c))+1088)) = h(f)
	*B(p.Add(a, v(u(c))+1090)) = b(f)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	X = *I(p.Add(a, v(u(c))+1100))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(X<<2)), 14862258, 1))))
	if aP != 1 {
		goto q
	}
	*I(p.Add(a, v(u(c))+1100)) = 2
q:
	if X != 2 {
		goto r
	}
	aQ = i(*B(p.Add(a, v(u(c))+1090)))
	if aQ != 1 {
		goto s
	}
	aR = *I(p.Add(a, v(u(c))+1092))
	l = aR<<6&8128 + 18416584
	aS = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch aS + -1 {
	case 0, 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	default:
	}
	a4 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
b:
	Y = 0
	*I(p.Add(a, v(u(c))+1092)) = Y
	*B(p.Add(a, v(u(c))+1090)) = b(Y)
s:
	*I(p.Add(a, v(u(c))+1100)) = 2
r:
	aT = *I(p.Add(a, u(l0)))
	aU = Fn53285(m, aT, 5, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto d
	}
	Fn57561(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto d
	}
	if aU != 0 {
		goto x
	}
	Z = 11
y:
	a0 = Fn53157(m, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	aa = Z
p:
	m.G0 = c + 1152
	return aa
a:
	return 0
c:
	at = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < au {
		goto z
	}
	av = *I(p.Add(a, u(c)))
	aw = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, av, aw&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto a
m:
	ap = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1151, 1))))
	if -1 < aq {
		goto A
	}
	ar = *I(p.Add(a, v(u(c))+1140))
	as = *I(p.Add(a, v(u(c))+1148))
	Fn9018(m, ar, as&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(a2)
		m.ExcPending = 1
	}
	goto c
i:
	F = aj
	goto j
k:
	G = am
	goto l
d:
	aX = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aY = Fn53157(m, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto a
w:
	a8 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
v:
	a7 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
u:
	a6 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
t:
	a5 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(j(1))))
	goto b
x:
	Z = 10
	goto y
}
func Fn58800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, H, b, r, K, d, f, L, N, c, s, O, P, Q, t, R i
	var w, S, T, x, U, y, V, W, z, g, A, X, B, C, Y, D i
	var E, Z, h, aa, ab, ac, F, ad, ae, l, af, ag, ah, G, ai, e i
	var aj, ak, al, am i
	var an, n, o, ao, ap j
	q = 0
	H = m.G0
	b = H - 48
	m.G0 = b
	r = Fn53298(m, l0, q, 62, q, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	e = -1
b:
	m.G0 = b + 48
	return e
d:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1009710, 500625, 63)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 1009710, 500625, 63)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = *I(p.Add(a, base.MemoryEA32(m, u(r), 4, 8)))
	*I(p.Add(a, base.MemoryEA32(m, u(b), 36, 40))) = d
	*I(p.Add(a, v(u(b))+32)) = l0
	*I(p.Add(a, base.MemoryEA32(m, u(b), 44, 48))) = 75
	*I(p.Add(a, v(u(b))+40)) = 501370
	an = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+24)) = an
	f = 0
	L = Fn53750(m, b+32, l1, 2, f, f, b+24, l4, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA32(m, u(L), 184, 188)))
	s = c + 38
	Fn57541(m, s, l2, 4, l4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn57541(m, c+42, 0, 4, l4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn57541(m, c+46, 0, 4, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = *J(p.Add(a, base.MemoryEA32(m, 0, 18405928, 18405936)))
	t = base.I32_wrap_i64(n)
	if 163208757247 < v(n) {
		goto h
	}
	if t != -1 {
		goto g
	}
h:
	R = *I(p.Add(a, k[19]))
	w = c + 50
	if u((R+-1)&w) <= 37 {
		goto f
	}
	Fn57541(m, w, t, 4, l4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn57541(m, c+54, base.I32_wrap_i64(j(v(n)>>32)), 2, l4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = *J(p.Add(a, k[29]))
	x = base.I32_wrap_i64(o)
	if 163208757247 < v(o) {
		goto i
	}
	if x != -1 {
		goto e
	}
i:
	U = *I(p.Add(a, k[19]))
	y = c + 56
	if u((U+-1)&y) <= 37 {
		goto d
	}
	Fn57541(m, y, x, 4, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn57541(m, c+60, base.I32_wrap_i64(j(v(o)>>32)), 2, l4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	z = *I(p.Add(a, k[19]))
	if 16 <= u(z) {
		goto j
	}
	E = i(u(z) >> 4)
k:
	Fn57542(m, s+E<<2+34, 0, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if l0 != 0 {
		goto l
	}
	*J(p.Add(a, v(u(b))+32)) = 21474836480
	*I(p.Add(a, v(u(b))+44)) = 78
	*I(p.Add(a, v(u(b))+40)) = 500776
	ao = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+8)) = ao
	h = 0
	aa = Fn53750(m, b+32, 18514668, 2, h, h, b+8, l4, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA32(m, u(aa), 184, 188)))
	F = ac + l3<<3
	Fn57541(m, F+56, 0, 4, l4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	G = F + 60
m:
	Fn57541(m, G, d, 4, l4)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		e = d
		goto b
	}
a:
	return 0
j:
	g = c + 72
	A = 0
n:
	Fn57541(m, g, -1, 4, l4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	B = 4
	C = A + 1
	Y = *I(p.Add(a, k[19]))
	D = i(u(Y) >> (uint(B) % 32))
	if u(C) < u(D) {
		g = g + B
		A = C
		goto n
	}
	E = D
	goto k
l:
	if u(l0+51200015) < 399999 {
		e = d
		goto b
	}
	ae = *I(p.Add(a, base.MemoryEA32(m, 0, 18408332, 18408336)))
	if l0 == ae {
		e = d
		goto b
	}
	*I(p.Add(a, v(u(b))+36)) = 3
	*I(p.Add(a, v(u(b))+32)) = l0
	*I(p.Add(a, v(u(b))+44)) = 195
	*I(p.Add(a, v(u(b))+40)) = 501370
	ap = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+16)) = ap
	l = 0
	af = Fn53750(m, b+32, 18514668, 2, l, l, b+16, l4, l)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA32(m, u(af), 184, 188)))
	G = ah + l3<<2 + 56
	goto m
}
func Fn59317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, a0, w, V, a1, a2, W, a3, a4, a5, a6, X, x, a7, a8, k i
	var l, f, Y, Z, g, aa, n, ab, ac, y, z, A, j, ad, ae, C i
	var af, D, E, F, e, a9, ba, ag, ah, ai, c, bb, aj, ak, al, G i
	var am, bc, an, o, ao, ap, bd, be, aq, ar, bf, as, bg, at, bh, au i
	var av, q, aw, ax, bi, bj, ay, az, bk, aA, bl, aB, bm, aC, K, bn i
	var bo, bp, aD, L, N, bq, aE, aF, O, aG, P, d, aH, br, aI, r i
	var aJ, aK, bs, bt, aL, aM, bu, aN, bv, aO, bw, aP, aQ, bx, s, aR i
	var aS, by, bz, aT, aU, bA, aV, bB, aW, bC, aX, aY, bD, bE, bF, bG i
	var Q, R, T, aZ, t i
	U = 0
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if U < a0 {
		t = U
		goto a
	}
	w = l0 + 18
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 18, 1))))
	if V < 1 {
		goto k
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	a2 = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+28)) = a1 + a2
	W = *I(p.Add(a, v(u(l0))+24))
	a3 = i(*B(p.Add(a, v(u(l0))+19)))
	if a3 == 0 {
		goto l
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	*I(p.Add(a, v(u(l0))+32)) = a4 + W
l:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(l0))+36)) = a5 + W
	a6 = *I(p.Add(a, v(u(l0))+12))
	k = a6
m:
	if k < 1 {
		goto c
	}
	if k == 1 {
		goto n
	}
	*I(p.Add(a, v(u(l0))+12)) = k + -1
b:
	return 1
a:
	return t
k:
	X = *I(p.Add(a, v(u(l0))+12))
	if V == 0 {
		goto o
	}
	if !(X < 1) {
		x = 1
		*B(p.Add(a, v(u(l0))+18)) = b(x)
		a7 = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, v(u(l0))+4)) = a7 + x
		return x
	}
o:
	a8 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(a8)
	k = X
	goto m
c:
	l = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, v(u(l0))+8))
	if l < f {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 0
	Y = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+26)), 0, 2))) = h(Y)
	return Y
n:
	*I(p.Add(a, v(u(l0))+12)) = 0
	goto c
p:
	Z = 1
	g = l + Z
	*I(p.Add(a, v(u(l0))+4)) = g
	aa = *I(p.Add(a, u(l0)))
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(aa+l<<(uint(Z)%32))), 0, 2))))
	if 4095 < u(n) {
		ai = g
		c = n
		goto d
	}
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))) = b(ab)
	ac = n + 1
	if f <= g {
		D = g
		E = n
		F = ab
		e = ac
		goto e
	}
	y = g
	z = l<<1 + aa + 2
	A = ac
q:
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 2))))
	ad = base.B2i32(4095 < u(j))
	if 4095 < u(j) {
		D = y
		E = j
		F = ad
		e = A
		goto e
	}
	ae = 1
	C = y + ae
	*I(p.Add(a, v(u(l0))+4)) = C
	af = A + j + ae
	if f != C {
		y = C
		z = z + 2
		A = af
		goto q
	}
	D = f
	E = j
	F = ad
	e = af
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = e
	*I(p.Add(a, v(u(l0))+20)) = e
	if l1 == 0 {
		goto b
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(l0))+28)) = a9 + e
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(l0))+36)) = ba + e
	if F != 0 {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 0
	ag = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+26)), 0, 2))) = h(ag)
	return ag
d:
	bb = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))) = b(bb)
	if 28671 < u(c) {
		goto s
	}
	aj = i(u(c) >> 12)
	ak = 1
	al = c & 511
	G = al + ak
	am = i(u(c)>>9) & 7
	bc = i(*B(p.Add(a, v(u(l0))+17)))
	if bc != 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = am
	*I(p.Add(a, v(u(l0))+20)) = aj
	if al == 0 {
		t = ak
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = G
	return 1
r:
	ah = D + 1
	*I(p.Add(a, v(u(l0))+4)) = ah
	ai = ah
	c = E
	goto d
f:
	if N <= L {
		goto b
	}
	bq = *I(p.Add(a, u(l0)))
	aE = 1
	aF = aD
	O = L
	aG = N
	P = bq
u:
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(P+O<<1)), 0, 2))))
	if u(d) < 4096 {
		t = aE
		goto a
	}
	aH = O + 1
	*I(p.Add(a, v(u(l0))+4)) = aH
	if 28671 < u(d) {
		goto v
	}
	br = *I(p.Add(a, v(u(l0))+20))
	aI = d&511 + 1
	*I(p.Add(a, v(u(l0))+20)) = br + aI*i(u(d)>>12)
	Q = i(u(d)>>9)&7*aI + aF
	R = aH
	T = aG
	aZ = P
w:
	*I(p.Add(a, v(u(l0))+24)) = Q
	if R < T {
		aF = Q
		O = R
		aG = T
		P = aZ
		goto u
	}
	t = aE
	goto a
s:
	o = i(u(c)>>6) & 63
	if u(o) < 61 {
		au = o
		goto g
	}
	if o != 61 {
		goto x
	}
	ao = *I(p.Add(a, v(u(l0))+4))
	ap = 1
	*I(p.Add(a, v(u(l0))+4)) = ao + ap
	bd = *I(p.Add(a, u(l0)))
	be = i(*H(p.Add(a, base.MemoryEA(m, v(u(bd+ao<<(uint(ap)%32))), 0, 2))))
	av = be & 32767
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = av
	q = c & 63
	if u(q) < 61 {
		aC = q
		goto h
	}
	if q != 61 {
		goto z
	}
	aw = *I(p.Add(a, v(u(l0))+4))
	ax = 1
	*I(p.Add(a, v(u(l0))+4)) = aw + ax
	bi = *I(p.Add(a, u(l0)))
	bj = i(*H(p.Add(a, base.MemoryEA(m, v(u(bi+aw<<(uint(ax)%32))), 0, 2))))
	K = bj & 32767
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = K
	bn = i(*B(p.Add(a, v(u(l0))+17)))
	if bn == 0 {
		goto b
	}
	bo = *I(p.Add(a, v(u(l0))+8))
	bp = *I(p.Add(a, v(u(l0))+4))
	aD = K
	L = bp
	N = bo
	goto f
t:
	an = G * am
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = an
	*I(p.Add(a, v(u(l0))+20)) = G * aj
	aD = an
	L = ai
	N = f
	goto f
g:
	av = au
	goto y
x:
	aq = *I(p.Add(a, v(u(l0))+4))
	ar = 2
	*I(p.Add(a, v(u(l0))+4)) = aq + ar
	bf = *I(p.Add(a, u(l0)))
	as = bf + aq<<1
	bg = i(*H(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 2))))
	at = 32767
	bh = i(*H(p.Add(a, base.MemoryEA(m, v(u(as+ar)), 0, 2))))
	au = bg&at<<15 | o<<30&1073741824 | bh&at
	goto g
h:
	K = aC
	goto A
z:
	ay = *I(p.Add(a, v(u(l0))+4))
	az = 2
	*I(p.Add(a, v(u(l0))+4)) = ay + az
	bk = *I(p.Add(a, u(l0)))
	aA = bk + ay<<1
	bl = i(*H(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 2))))
	aB = 32767
	bm = i(*H(p.Add(a, base.MemoryEA(m, v(u(aA+az)), 0, 2))))
	aC = bl&aB<<15 | q<<30&1073741824 | bm&aB
	goto h
v:
	r = i(u(d)>>6) & 63
	if u(r) < 61 {
		aP = r
		goto i
	}
	if r != 61 {
		goto B
	}
	aJ = *I(p.Add(a, v(u(l0))+4))
	aK = 1
	*I(p.Add(a, v(u(l0))+4)) = aJ + aK
	bs = *I(p.Add(a, u(l0)))
	bt = i(*H(p.Add(a, base.MemoryEA(m, v(u(bs+aJ<<(uint(aK)%32))), 0, 2))))
	aQ = bt & 32767
C:
	bx = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = aQ + bx
	s = d & 63
	if u(s) < 61 {
		aX = s
		goto j
	}
	if s != 61 {
		goto D
	}
	aR = *I(p.Add(a, v(u(l0))+4))
	aS = 1
	*I(p.Add(a, v(u(l0))+4)) = aR + aS
	by = *I(p.Add(a, u(l0)))
	bz = i(*H(p.Add(a, base.MemoryEA(m, v(u(by+aR<<(uint(aS)%32))), 0, 2))))
	aY = bz & 32767
E:
	bD = *I(p.Add(a, v(u(l0))+24))
	bE = *I(p.Add(a, u(l0)))
	bF = *I(p.Add(a, v(u(l0))+8))
	bG = *I(p.Add(a, v(u(l0))+4))
	Q = aY + bD
	R = bG
	T = bF
	aZ = bE
	goto w
i:
	aQ = aP
	goto C
B:
	aL = *I(p.Add(a, v(u(l0))+4))
	aM = 2
	*I(p.Add(a, v(u(l0))+4)) = aL + aM
	bu = *I(p.Add(a, u(l0)))
	aN = bu + aL<<1
	bv = i(*H(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 2))))
	aO = 32767
	bw = i(*H(p.Add(a, base.MemoryEA(m, v(u(aN+aM)), 0, 2))))
	aP = bv&aO<<15 | r<<30&1073741824 | bw&aO
	goto i
j:
	aY = aX
	goto E
D:
	aT = *I(p.Add(a, v(u(l0))+4))
	aU = 2
	*I(p.Add(a, v(u(l0))+4)) = aT + aU
	bA = *I(p.Add(a, u(l0)))
	aV = bA + aT<<1
	bB = i(*H(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 2))))
	aW = 32767
	bC = i(*H(p.Add(a, base.MemoryEA(m, v(u(aV+aU)), 0, 2))))
	aX = bB&aW<<15 | s<<30&1073741824 | bC&aW
	goto j
}
func Fn60232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, j, b, k, B, C, x, X, d, l, Y, Z, aa, ab, D, ac i
	var E, ad, F, ae, y, e, n, af, ag, ah, ai, G, aj, J, ak, o i
	var al, am, an, z, A, K, c, L, N, q, ao, ap, aq, r, s, ar i
	var as, f, t, at, au, av, aw, O, ax, P, ay, Q, az, g, w, aA i
	var aB, aC, aD, R, aE, S, aF, U, aG, aH, V i
	_ = aG
	W = m.G0
	j = W - 16
	m.G0 = j
	if u(l2) < 6 {
		c = l1
		L = l2
		goto e
	}
	b = l1
	k = l2
f:
	B = b + 4
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 2))))
	if u(C) < 64512 {
		x = B
		goto b
	}
	if C != 65535 {
		goto g
	}
	x = b + 8
b:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if l < -1 {
		goto h
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if l < Y {
		D = l
		goto i
	}
h:
	Z = Fn60648(m, d, l+1, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto j
	}
	ab = *I(p.Add(a, v(u(d))+4))
	D = ab
i:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	E = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(ac+D<<2)), 0, 4))) = (x - X) >> (uint(E) % 32)
	ad = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, v(u(d))+4)) = ad + E
j:
	F = i(*T(p.Add(a, v(u(l0))+28)))
	ae = *I(p.Add(a, v(u(l0))+32))
	y = i(u(k) >> 1)
	e = *I(p.Add(a, v(u(l0))+96))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if n < -1 {
		goto k
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if n < af {
		G = n
		goto l
	}
k:
	ag = Fn60648(m, e, n+1, l3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto m
	}
	ai = *I(p.Add(a, v(u(e))+4))
	G = ai
l:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if F < 0 {
		goto n
	}
	J = F >> 5
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(aj+G<<2)), 0, 4))) = J | (k-y)<<16
	ak = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, v(u(e))+4)) = ak + 1
m:
	o = i(*H(p.Add(a, v(u(b))+2)))
	if u(o) < 64512 {
		z = B
		A = o
		goto c
	}
	if o != 65535 {
		goto p
	}
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 2))))
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 6, 2))))
	z = b + 8
	A = al<<16 | am
c:
	K = z + A<<1
	if 11 < u(k) {
		b = K
		k = y
		goto f
	}
	c = K
	L = y
e:
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))))
	q = N & 32767
	if 16384 <= u(q) {
		goto q
	}
	r = q
	s = c + 4
d:
	ar = i(*H(p.Add(a, u(c))))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if t < -1 {
		goto r
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if t < at {
		O = t
		goto s
	}
r:
	au = Fn60648(m, f, t+1, l3)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto t
	}
	aw = *I(p.Add(a, v(u(f))+4))
	O = aw
s:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	P = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(ax+O<<2)), 0, 4))) = (s - as) >> (uint(P) % 32)
	ay = *I(p.Add(a, v(u(f))+4))
	*I(p.Add(a, v(u(f))+4)) = ay + P
t:
	Q = i(*T(p.Add(a, v(u(l0))+28)))
	az = *I(p.Add(a, v(u(l0))+32))
	g = *I(p.Add(a, v(u(l0))+96))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if w < -1 {
		goto u
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if w < aA {
		R = w
		goto v
	}
u:
	aB = Fn60648(m, g, w+1, l3)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto w
	}
	aD = *I(p.Add(a, v(u(g))+4))
	R = aD
v:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if Q < 0 {
		goto x
	}
	S = Q >> 5
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(aE+R<<2)), 0, 4))) = S | (L<<16 + -65536)
	aF = *I(p.Add(a, v(u(g))+4))
	*I(p.Add(a, v(u(g))+4)) = aF + 1
w:
	*H(p.Add(a, base.MemoryEA(m, v(u(j)), 14, 2))) = h(ar)
	U = 0
	aG = Fn60342(m, l0+24, j+14, U, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if -1 < base.I32_extend16_s(N) {
		goto z
	}
	*I(p.Add(a, v(u(l0))+92)) = r
	*I(p.Add(a, v(u(l0))+4)) = 0
	V = U
A:
	m.G0 = j + 16
	return V
g:
	x = b + 6
	goto b
a:
	return 0
n:
	J = ae
	goto o
p:
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 2))))
	z = b + 6
	A = o<<16 | an + 67108864
	goto c
q:
	if q != 32767 {
		ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))))
		r = q<<16 | ao + -1073741824
		s = c + 6
		goto d
	}
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))))
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 2))))
	r = ap<<16 | aq
	s = c + 8
	goto d
x:
	S = az
	goto y
z:
	V = s + r<<1
	goto A
}
func Fn60936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var V, C, g, c, W, D, E, F, d, e, X, Y, Z, aa, G, ab i
	var ac, ad, f, ae, af, ag, ah, ai, aj, k, ak, l, al, n, am, an i
	var o, h, ao, ap, aq, H, q, ar, K, as, r, at, L, s, au, av i
	var aw, t, w, ax, N, x, O, ay, az, aA, aB, P, Q, R, aC, y i
	var S, T i
	var z, U, A j
	_ = ap
	V = m.G0
	C = 16
	g = V - C
	m.G0 = g
	c = Fn52206(m, 472, C)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 464, 4))) = D
	*I(p.Add(a, u(c))) = 11537916
	*I(p.Add(a, v(u(c))+456)) = l1
	*I(p.Add(a, v(u(c))+4)) = l0
	*B(p.Add(a, v(u(c))+460)) = b(D)
	*I(p.Add(a, v(u(c))+8)) = l4
	*J(p.Add(a, v(u(c))+448)) = -1
	base.MemoryFill(m, c+96, i(0), i(352))
	*J(p.Add(a, v(u(c))+36)) = 4398046512128
	E = 18399584
	*I(p.Add(a, v(u(c))+32)) = E
	*I(p.Add(a, v(u(c))+28)) = E
	z = 0
	*J(p.Add(a, v(u(c))+20)) = z
	*J(p.Add(a, v(u(c))+44)) = z
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 1))) = b(F)
	*I(p.Add(a, v(u(c))+76)) = F
	*J(p.Add(a, v(u(c))+56)) = z
	d = c + 24
	e = Fn52150(m, d, 64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	U = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4))) = 1
	*I(p.Add(a, v(u(e))+32)) = 1065353216
	*J(p.Add(a, u(e))) = 8589934592
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8))) = A
	*J(p.Add(a, v(u(e))+24)) = A
	*J(p.Add(a, v(u(e))+40)) = A
	*I(p.Add(a, v(u(c))+12)) = e
	if l1 != -1 {
		goto d
	}
	G = 14890192
e:
	ab = *I(p.Add(a, v(u(c))+464))
	if ab != 0 {
		goto f
	}
	ac = *I(p.Add(a, v(u(c))+4))
	ad = *I(p.Add(a, v(u(c))+456))
	f = Fn60914(m, ac, ad, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = 25236
	*I(p.Add(a, u(f))) = 25237
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 8))) = 8589934592
	*I(p.Add(a, v(u(f))+24)) = l3
	*I(p.Add(a, v(u(f))+20)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = c
	af = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(f))+16)) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = 0
	*I(p.Add(a, v(u(f))+12)) = g
	ag = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(g))+4)) = ag
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	ai = m.T0[ah].(func(*base.Module, i) i)(m, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto b
	}
f:
	k = c + 64
	ak = *I(p.Add(a, v(u(c))+32))
	l = *I(p.Add(a, v(u(c))+28))
	al = *I(p.Add(a, v(u(c))+76))
	n = (al<<2 + 11) & -8
	if u(ak-l) < u(n) {
		goto g
	}
	*I(p.Add(a, v(u(c))+28)) = l + n
	o = l
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = o
	if o == 0 {
		goto b
	}
	h = 0
	ao = *I(p.Add(a, v(u(c))+76))
	ap = Fn60933(m, k, h, ao, h, h, 25238, h)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(c))+20))
	if H == 0 {
		goto i
	}
	q = H
j:
	Fn60934(m, k, q)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	if K != 0 {
		q = K
		goto j
	}
i:
	as = *I(p.Add(a, v(u(c))+32))
	r = *I(p.Add(a, v(u(c))+28))
	at = *I(p.Add(a, v(u(c))+72))
	L = at << 2
	s = (L + 7) & -8
	if u(as-r) < u(s) {
		goto k
	}
	*I(p.Add(a, v(u(c))+28)) = r + s
	t = L
	w = r
l:
	*I(p.Add(a, v(u(c))+16)) = w
	if t == 0 {
		goto m
	}
	ax = *I(p.Add(a, v(u(c))+64))
	base.MemoryCopy(m, w, ax+4, t)
m:
	N = *I(p.Add(a, v(u(c))+16))
	x = *I(p.Add(a, v(u(c))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = c
	if x != 0 {
		goto n
	}
	O = 0
o:
	Fn60940(m, N, N+x<<2, g, O, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(c))+72))
	if 1 < u(az) {
		goto p
	}
	aA = i(*B(p.Add(a, v(u(c))+460)))
	aB = aA & 254
	*B(p.Add(a, v(u(c))+460)) = b(aB)
p:
	*I(p.Add(a, v(u(c))+464)) = 1
	T = c
q:
	m.G0 = g + 16
	return T
c:
	T = 0
	goto q
a:
	return 0
b:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if P == 0 {
		goto r
	}
	Q = 0
	*I(p.Add(a, u(d))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = Q
	R = 18399584
	*I(p.Add(a, v(u(d))+8)) = R
	*I(p.Add(a, v(u(d))+4)) = R
	aC = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(d))+12)) = aC
	y = P
s:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn9058(m, y)
	a = m.M
	if S != 0 {
		y = S
		goto s
	}
r:
	Fn9058(m, c)
	a = m.M
	goto c
d:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 412, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+l1*68)), 40, 4)))
	G = aa
	goto e
g:
	am = Fn52150(m, d, n)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	o = am
	goto h
k:
	au = Fn52150(m, d, s)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, v(u(c))+72))
	t = aw << 2
	w = au
	goto l
n:
	O = 62 - base.I32_clz(x)<<1
	goto o
}
func Fn61023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32, l7 int64, l8 int32) int32 {
	a := m.M
	var T, d, f, U, V, y, z, W, X, Y, n, c, Z, l, aa, ab i
	var o, ac, ad, ae, q, A, af, ag, ah, ai, aj, ak, al, am, r, an i
	var ao, g, ap, aq, C, D, ar, as, at, au, av, E, F, aw, ax, ay i
	var s, G, t, J, w, az, k, aA, K, L, aB, aC, aD, aE, aF, aG i
	var aH, aI, aJ, aK, N, O, P, aL, aM, aN, aO, aP, Q, x i
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 j
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, R, e j
	T = m.G0
	d = T - 1168
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1164, 4))) = l6
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 1, 1))))
	y = l5 + U<<8&32512 + V
	z = Fn61164(m, l0, l1, l5, d+48, y, d+1160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	X = i(*S(p.Add(a, u(l5))))
	if -1 < X {
		goto f
	}
	Y = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 300, 4)))
	if n == 0 {
		goto f
	}
	c = y - n
	switch n + -1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
		R = -1
	}
o:
	e = R
c:
	Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 10, 2))))
	l = d - (Z+2239)&131056
	m.G0 = l
	aa = Fn61133(m, l0, l1, e, 3, l, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto b
	}
	o = Fn61023(m, l0, l1, l2, l3, e, l, l6, l7, l8)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if o < 1 {
		g = o
		goto d
	}
	ad = i(*B(p.Add(a, u(l5))))
	ae = i(*B(p.Add(a, v(u(l5))+1)))
	q = l5 + ad<<8&32512 + ae
	if o != 1 {
		goto p
	}
	A = Fn61024(m, l0, l1, l5, e, l, q)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if A != 0 {
		g = A
		goto d
	}
	ag = i(*B(p.Add(a, u(l5))))
	ah = i(*B(p.Add(a, v(u(l5))+1)))
	ai = i(*H(p.Add(a, v(u(l1))+10)))
	if u(ag<<8&32512|ah) <= u(ai) {
		g = 0
		goto d
	}
	aj = Fn61196(m, l0, l1, l2, l5, l8, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	g = aj | 2
d:
	ap = Fn61134(m, l0, l1, l4, 3, l5)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		x = g
		goto g
	}
b:
	x = -1
g:
	m.G0 = d + 1168
	return x
a:
	return 0
f:
	C = z - l5
	D = 8
	ar = C<<(uint(D)%32) | i(u(C&65280)>>(uint(D)%32))
	*H(p.Add(a, u(l5))) = h(ar)
	as = Fn61134(m, l0, l1, l4, 3, l5)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto b
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 1, 1))))
	E = l3 + 2
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 300, 4)))
	if l6 == E+F {
		s = F
		goto q
	}
	aw = Fn61164(m, l0, l1, l3, l8, l6, d+1160)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	ay = *I(p.Add(a, v(u(f))+300))
	s = ay
q:
	G = au<<8&32512 | av
	t = l3 + G
	if l6 == t {
		goto r
	}
	J = l6
s:
	if l6 == E+s {
		goto t
	}
	w = l8
u:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	k = m.T0[az].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l1, s, J, w, w, d+48, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if k < 1 {
		goto v
	}
	K = t - l6
	if K == 0 {
		goto e
	}
	base.MemoryCopy(m, l6+k, l6, K)
e:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	m.T0[aB].(func(*base.Module, i, i, i))(m, l1, l6, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, v(u(f))+300))
	aE = *I(p.Add(a, v(u(l1))+48))
	aF = m.T0[aE].(func(*base.Module, i, i, i, i) i)(m, l1, aD, d+1164, l8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto b
	}
	aH = *I(p.Add(a, v(u(d))+1164))
	aI = *I(p.Add(a, v(u(f))+300))
	Fn61157(m, l0, aH-aI, l7)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *I(p.Add(a, v(u(f))+300))
	N = G + k
	*B(p.Add(a, v(u(l3))+1)) = b(N)
	if aK != 0 {
		goto w
	}
	O = 0
x:
	P = 8
	aL = i(u(O+N) >> (uint(P) % 32))
	*B(p.Add(a, u(l3))) = b(aL)
	aM = i(*B(p.Add(a, u(l5))))
	aN = i(*B(p.Add(a, v(u(l5))+1)))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 562, 1))))
	if aO != 0 {
		Q = 50
		goto y
	}
	aP = i(*H(p.Add(a, v(u(l1))+12)))
	Q = aP
y:
	x = base.B2i32(u(aM<<(uint(P)%32)&32512|aN) <= u(Q))
	goto g
h:
	bh = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	R = bh << 10
	goto o
i:
	bf = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	bg = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	e = bf<<18 | bg<<10
	goto c
j:
	bc = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	bd = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	be = j(*B(p.Add(a, u(c))))
	e = bc<<18 | bd<<10 | be<<26
	goto c
k:
	a8 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	a9 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	ba = j(*B(p.Add(a, v(u(c))+1)))
	bb = j(*B(p.Add(a, u(c))))
	e = a8<<18 | a9<<10 | ba<<26 | bb<<34
	goto c
l:
	a3 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	a4 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	a5 = j(*B(p.Add(a, v(u(c))+2)))
	a6 = j(*B(p.Add(a, v(u(c))+1)))
	a7 = j(*B(p.Add(a, u(c))))
	e = a3<<18 | a4<<10 | a5<<26 | a6<<34 | a7<<42
	goto c
m:
	aX = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	aY = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	aZ = j(*B(p.Add(a, v(u(c))+3)))
	a0 = j(*B(p.Add(a, v(u(c))+2)))
	a1 = j(*B(p.Add(a, v(u(c))+1)))
	a2 = j(*B(p.Add(a, u(c))))
	e = aX<<18 | aY<<10 | aZ<<26 | a0<<34 | a1<<42 | a2<<50
	goto c
n:
	aQ = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	aR = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	aS = j(*B(p.Add(a, v(u(c))+4)))
	aT = j(*B(p.Add(a, v(u(c))+3)))
	aU = j(*B(p.Add(a, v(u(c))+2)))
	aV = j(*B(p.Add(a, v(u(c))+1)))
	aW = j(*B(p.Add(a, u(c))))
	e = aQ<<18 | aR<<10 | aS<<26 | aT<<34 | aU<<42 | aV<<50 | aW<<58
	goto c
p:
	al = Fn61164(m, l0, l1, l5, d+48, q, d+1160)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	r = 0
	an = Fn61195(m, l0, l1, l2, l5, q, d+48, r, r, 0, r)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	g = an
	goto d
v:
	L = t - l6 + k
	if L == 0 {
		goto e
	}
	base.MemoryCopy(m, l6, l6-k, L)
	goto e
r:
	J = 0
	goto s
t:
	w = 0
	goto u
w:
	O = -32768
	goto x
}
func Fn61147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var n u
	a := m.M
	var b, c, S, T, V, W, z, A, C, o, X, Y, Z, aa, ab, ac i
	var ad, ae, af, ag, ah, ai, aj, ak, al, D, E, am, an, ao, ap, aq i
	var ar, as, g, at, au, q, av, F, aw, ax, ay, h, e, az, G, r i
	var H, s, aA, aB, aC, K, aD, aE, aF, aG, L, aH, d, aI, aJ, aK i
	var aL, aM, aN, N, aO, t, aP, k, f, aQ, O, w, P, x, aR, aS i
	var Q, aT, aU, l, aV, aW, aX, aY, aZ, a0, a1, y, a2, R, a3 i
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf j
	_, _, _ = ag, aB, aS
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn61150(m, l0, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if !(-1 < c) {
		T = m.G1
		V = *I(p.Add(a, base.MemoryEA(m, v(u(T+496)), 0, 4)))
		return V
	}
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8)))
	if a4 == -1 {
		goto j
	}
	C = 0
	o = 16
k:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	if X != 2 {
		goto d
	}
	Y = Fn61077(m, l0, 0, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto d
	}
	aa = m.G1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+496)), 0, 4)))
	return ab
a:
	return 0
j:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4)))
	z = 16
	A = W & z
	C = i(u(A) >> 4)
	o = A ^ z
	goto k
d:
	ac = Fn61071(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 602, 1))))
	if ae == 1 {
		af = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 732, 4)))
		ag = Fn9559(m, af+c*36, 0)
		a = m.M
	}
	if C == 0 {
		goto l
	}
	ah = *I(p.Add(a, v(u(b))+412))
	ai = *I(p.Add(a, v(u(b))+124))
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(ai+c<<3)), 0, 8)))
	aj = Fn61169(m, l0, ah+c*68, a5)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	g = aj
e:
	if g != 0 {
		d = g
		goto b
	}
m:
	at = i(*B(p.Add(a, v(u(b))+602)))
	if at != 1 {
		goto n
	}
	a8 = *J(p.Add(a, v(u(l0))+224))
	au = *I(p.Add(a, v(u(l0))+4))
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 40, 8)))
	if v(a9) <= v(a8) {
		goto f
	}
n:
	q = 0
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 568, 4)))
	if av == q {
		d = q
		goto b
	}
	F = Fn61066(m, l0, c, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if F == 0 {
		goto f
	}
	if F != 2 {
		d = q
		goto b
	}
	ax = i(*B(p.Add(a, v(u(b))+602)))
	if ax != 1 {
		goto c
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 732, 4)))
	h = ay + c*36
o:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	G = 0
	r = e & 2147483647
	if r == 1 {
		goto p
	}
	H = e + -1
q:
	if r == 2147483647 {
		goto r
	}
	s = H
s:
	aA = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(e), base.Ui32(s)))
	if e != aA {
		goto o
	}
	if s != 0 {
		goto c
	}
	if az != 0 {
		goto t
	}
	if -1 < e {
		goto c
	}
t:
	aB = Fn9368(m, h, r)
	a = m.M
c:
	*J(p.Add(a, v(u(l0))+224)) = -1
	aC = m.G1
	K = 137
	*I(p.Add(a, base.MemoryEA(m, v(u(aC+496)), 0, 4))) = K
	return K
l:
	al = *I(p.Add(a, v(u(b))+412))
	D = al + c*68
	E = *I(p.Add(a, v(u(l0))+168))
	if ac != 0 {
		goto u
	}
	am = *I(p.Add(a, v(u(l0))+308))
	an = *I(p.Add(a, v(u(b))+124))
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(an+c<<3)), 0, 8)))
	ao = Fn61167(m, l0, D, E, am, o, a6)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	g = ao
	goto e
u:
	aq = *I(p.Add(a, v(u(b))+124))
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(aq+c<<3)), 0, 8)))
	ar = Fn61151(m, l0, D, E, 2224, o, a7)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	g = ar
	goto e
b:
	aI = i(*B(p.Add(a, v(u(b))+602)))
	if aI != 1 {
		Q = d
		goto v
	}
	if d != 0 {
		t = d
		goto g
	}
w:
	bb = *J(p.Add(a, v(u(l0))+224))
	aJ = *I(p.Add(a, v(u(l0))+4))
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 40, 8)))
	if v(bc) <= v(bb) {
		goto x
	}
	t = 0
g:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 732, 4)))
	k = aP + c*36
y:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	O = 0
	w = f & 2147483647
	if w == 1 {
		goto z
	}
	P = f + -1
A:
	if w == 2147483647 {
		goto B
	}
	x = P
C:
	aR = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4))), base.Ui32(f), base.Ui32(x)))
	if f != aR {
		goto y
	}
	if x != 0 {
		goto h
	}
	if aQ != 0 {
		goto D
	}
	if -1 < f {
		goto h
	}
D:
	aS = Fn9368(m, k, w)
	a = m.M
h:
	Q = t
v:
	aT = *I(p.Add(a, v(u(l0))+300))
	*I(p.Add(a, v(u(l0))+300)) = aT&1025 | 32
	if Q == 0 {
		goto E
	}
	aU = m.G1
	l = aU + 496
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if aV != 120 {
		y = l
		goto i
	}
	*I(p.Add(a, u(l))) = 137
	y = l
i:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	R = a2
F:
	return R
G:
	d = L
	goto b
f:
	aD = *I(p.Add(a, v(u(b))+412))
	aE = *I(p.Add(a, v(u(l0))+168))
	aF = *I(p.Add(a, v(u(l0))+308))
	aG = *I(p.Add(a, v(u(b))+124))
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(aG+c<<3)), 0, 8)))
	L = Fn61167(m, l0, aD+c*68, aE, aF, 16, ba)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if L == 0 {
		goto m
	}
	goto G
p:
	H = G
	goto q
r:
	s = G
	goto s
H:
	t = N
	goto g
x:
	aK = *I(p.Add(a, v(u(b))+412))
	aL = *I(p.Add(a, v(u(l0))+168))
	aM = *I(p.Add(a, v(u(l0))+308))
	aN = *I(p.Add(a, v(u(b))+124))
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(aN+c<<3)), 0, 8)))
	N = Fn61167(m, l0, aK+c*68, aL, aM, 16, bd)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if N == 0 {
		goto w
	}
	goto H
z:
	P = O
	goto A
B:
	x = O
	goto C
I:
	a3 = *I(p.Add(a, v(u(l0))+300))
	*I(p.Add(a, v(u(l0))+300)) = a3 | 2
	return 0
E:
	if l1 != 0 {
		goto J
	}
	be = *J(p.Add(a, v(u(l0))+224))
	if be != -1 {
		R = 0
		goto F
	}
	aW = m.G1
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW+496)), 0, 4)))
	return aX
J:
	bf = *J(p.Add(a, v(u(l0))+224))
	aY = *I(p.Add(a, v(u(l0))+204))
	aZ = m.T0[aY].(func(*base.Module, i, j, i) i)(m, l0, bf, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto I
	}
	a1 = m.G1
	y = a1 + 496
	goto i
}
func Fn62572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var L, d, k, c, e, N, O, P, f, Q, l, R, n, S, T, U i
	var V, W, o, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, q, r, av, aw, ax i
	var ay, az, s, t, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL i
	var aM, w, aN, aO, aP, aQ, aR, aS, x, aT, aU, aV, aW, aX, aY, y i
	var aZ, a0, a1, a2, a3, a4, g, a5, a6, a7, a8, a9, z, A, C, ba i
	var bb, bc, bd, be, bf, bg, bh, D, E i
	var F, G, K, bi j
	_, _, _, _, _, _, _, _, _, _, _, _ = V, aa, af, ak, ap, ay, aD, aK, aQ, aW, a2, a8
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if L == 0 {
		return 134
	}
	d = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(d)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if k == d {
		E = d
		goto d
	}
	c = k
	e = l3 + 4
e:
	if l4 == 0 {
		goto f
	}
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	l = N
g:
	switch l & 65535 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	case 8:
		goto p
	case 9:
		goto q
	case 10:
		goto r
	case 11:
		goto s
	case 12:
		goto t
	case 13:
		goto u
	case 14:
		goto v
	default:
	}
a:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if D != 0 {
		c = D
		e = e + 4
		goto e
	}
	E = 0
d:
	return E
f:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P+i(u(f)>>3))), 0, 1))))
	if i(u(Q)>>(uint(f&7)%32))&1 == 0 {
		goto a
	}
	l = f
	goto g
c:
	z = 0
	A = *I(p.Add(a, v(u(c))+12))
	if A == z {
		goto w
	}
	C = A + z
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	bc = ba | bb
	*B(p.Add(a, u(C))) = b(bc)
x:
	goto a
v:
	a4 = *I(p.Add(a, v(u(l0))+20))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 228, 4)))
	if g == 0 {
		goto c
	}
	a5 = Fn9478(m, g)
	a = m.M
	a6 = *I(p.Add(a, u(c)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 24, 4)))
	a8 = m.T0[a7].(func(*base.Module, i, i, i, i) i)(m, c, g, a5, 16044356)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	goto a
u:
	aY = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 224, 4)))
	aZ = Fn9478(m, y)
	a = m.M
	a0 = *I(p.Add(a, u(c)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 24, 4)))
	a2 = m.T0[a1].(func(*base.Module, i, i, i, i) i)(m, c, y, aZ, 16044356)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	goto a
t:
	aS = *I(p.Add(a, v(u(l0))+20))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 216, 4)))
	aT = Fn9478(m, x)
	a = m.M
	aU = *I(p.Add(a, u(c)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 24, 4)))
	aW = m.T0[aV].(func(*base.Module, i, i, i, i) i)(m, c, x, aT, 16044356)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	goto a
s:
	aM = *I(p.Add(a, v(u(l0))+20))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 220, 4)))
	aN = Fn9478(m, w)
	a = m.M
	aO = *I(p.Add(a, u(c)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 24, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, i, i, i) i)(m, c, w, aN, 16044356)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	goto a
r:
	aH = *I(p.Add(a, v(u(l0))+20))
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(aH)), 208, 8)))
	aI = *I(p.Add(a, u(c)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 32, 4)))
	aK = m.T0[aJ].(func(*base.Module, i, j, i) i)(m, c, bi, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	goto a
q:
	aF = *I(p.Add(a, v(u(l0))+20))
	Fn63369(m, aF+160, 3, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	goto a
p:
	s = *I(p.Add(a, v(u(l0))+20))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 200, 4)))
	if t == 0 {
		goto c
	}
	aA = *I(p.Add(a, v(u(s))+196))
	aB = *I(p.Add(a, u(c)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 24, 4)))
	aD = m.T0[aC].(func(*base.Module, i, i, i, i) i)(m, c, aA, t, 16044356)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto a
o:
	q = *I(p.Add(a, v(u(l0))+20))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 192, 4)))
	if r == 0 {
		goto c
	}
	av = *I(p.Add(a, v(u(q))+188))
	aw = *I(p.Add(a, u(c)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 24, 4)))
	ay = m.T0[ax].(func(*base.Module, i, i, i, i) i)(m, c, av, r, 16044356)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	goto a
n:
	at = *I(p.Add(a, v(u(l0))+20))
	Fn63351(m, c, at+172)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto a
m:
	ar = *I(p.Add(a, v(u(l0))+20))
	Fn63349(m, c, ar+164)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto a
l:
	am = *I(p.Add(a, v(u(l0))+20))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 152, 8)))
	if K == 0 {
		goto c
	}
	an = *I(p.Add(a, u(c)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 32, 4)))
	ap = m.T0[ao].(func(*base.Module, i, j, i) i)(m, c, K, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
k:
	ah = *I(p.Add(a, v(u(l0))+20))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 144, 8)))
	if G == 0 {
		goto c
	}
	ai = *I(p.Add(a, u(c)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 32, 4)))
	ak = m.T0[aj].(func(*base.Module, i, j, i) i)(m, c, G, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto a
j:
	ac = *I(p.Add(a, v(u(l0))+20))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 136, 8)))
	if F == 0 {
		goto c
	}
	ad = *I(p.Add(a, u(c)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 32, 4)))
	af = m.T0[ae].(func(*base.Module, i, j, i) i)(m, c, F, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto a
i:
	o = *I(p.Add(a, v(u(l0))+20))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 132, 4)))
	Y = *I(p.Add(a, u(c)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 24, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i, i, i) i)(m, c, o+4, X, 16044356)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto a
h:
	R = *I(p.Add(a, v(u(l0))+20))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	S = Fn9478(m, n)
	a = m.M
	T = *I(p.Add(a, u(c)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	V = m.T0[U].(func(*base.Module, i, i, i, i) i)(m, c, n, S, 16044356)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		goto a
	}
b:
	return 0
w:
	bd = i(*B(p.Add(a, v(u(c))+16)))
	if bd != 1 {
		goto y
	}
	be = 1
	*B(p.Add(a, v(u(c))+17)) = b(be)
	bf = m.G1
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf+384)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = bh
y:
	goto x
}
func Fn64773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var y, c, z, A, s, C, D, E, F, G, K, L, n, N, O, P i
	var e, Q, R, T, V, W, X, Y, Z, aa, o, ab, ac, ad, f, ae i
	var af, ag, ah, ai, aj, ak, al, am, q, an, ao, ap, g, aq, ar, as i
	var at, au, av, r, aw, ax, ay, az, aA, t, aB, aC, aD, w, aE, aF i
	var aG, x, aH, aI, aJ, d i
	var l, aK, aL, aM j
	y = m.G0
	c = y - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 144, 1))))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 100, 4)))
	l = m.T0[D].(func(*base.Module, i, i, i, i, i, i) j)(m, l1, z, A, s, c+40, c+44)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(c))+44))
	if F == 0 {
		goto d
	}
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(l5)), 39, 1))))
	if -1 < G {
		goto e
	}
	*I(p.Add(a, v(u(l5))+32)) = 7
	K = *I(p.Add(a, v(u(l5))+28))
	n = K
f:
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 7, 1))) = b(N)
	O = *I(p.Add(a, base.MemoryEA(m, 0, 233792, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+3)), 0, 4))) = O
	P = *I(p.Add(a, k[30]))
	*I(p.Add(a, u(n))) = P
	e = Fn9646(m, c+28, 1539294)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	Fn64772(m, l0, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto g
	}
	x = 4153
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aH {
		d = x
		goto a
	}
	aI = *I(p.Add(a, u(e)))
	aJ = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
	d = x
a:
	m.G0 = c + 48
	return d
b:
	return 0
d:
	if s == 0 {
		goto h
	}
	if v(l) < 4294967296 {
		goto c
	}
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l5)), 39, 1))))
	if -1 < Y {
		goto i
	}
	*I(p.Add(a, v(u(l5))+32)) = 7
	Z = *I(p.Add(a, v(u(l5))+28))
	o = Z
j:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 7, 1))) = b(ab)
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 233792, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+3)), 0, 4))) = ac
	ad = *I(p.Add(a, k[30]))
	*I(p.Add(a, u(o))) = ad
	f = Fn9646(m, c+16, 1545503)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	Fn64772(m, l0, f)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto k
	}
	w = 4153
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aE {
		d = w
		goto a
	}
	aF = *I(p.Add(a, u(f)))
	aG = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
	d = w
	goto a
e:
	L = 7
	*B(p.Add(a, v(u(l5))+39)) = b(L)
	n = l5 + 28
	goto f
g:
	T = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < V {
		goto l
	}
	W = *I(p.Add(a, u(e)))
	X = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, W, X&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto b
m:
	t = 4153
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aB {
		d = t
		goto a
	}
	aC = *I(p.Add(a, u(g)))
	aD = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
	d = t
	goto a
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 8))) = l
	r = 0
	if l3 == r {
		d = r
		goto a
	}
	aw = i(*H(p.Add(a, u(l4))))
	if aw != 8 {
		goto n
	}
	ax = *I(p.Add(a, v(u(l4))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = l
	ay = 8
	*H(p.Add(a, v(u(l4))+2)) = h(ay)
	d = r
	goto a
h:
	if 18446744069414584319 < v(l+-2147483648) {
		goto c
	}
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(l5)), 39, 1))))
	if -1 < ak {
		goto o
	}
	*I(p.Add(a, v(u(l5))+32)) = 7
	al = *I(p.Add(a, v(u(l5))+28))
	q = al
p:
	an = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 7, 1))) = b(an)
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 233792, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+3)), 0, 4))) = ao
	ap = *I(p.Add(a, k[30]))
	*I(p.Add(a, u(q))) = ap
	g = Fn9646(m, c+4, 1545512)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	Fn64772(m, l0, g)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto q
	}
	goto m
i:
	aa = 7
	*B(p.Add(a, v(u(l5))+39)) = b(aa)
	o = l5 + 28
	goto j
k:
	ag = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ah {
		goto r
	}
	ai = *I(p.Add(a, u(f)))
	aj = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto b
o:
	am = 7
	*B(p.Add(a, v(u(l5))+39)) = b(am)
	q = l5 + 28
	goto p
q:
	as = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < at {
		goto s
	}
	au = *I(p.Add(a, u(g)))
	av = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, au, av&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto b
n:
	az = *I(p.Add(a, v(u(l4))+8))
	*U(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4))) = u(l)
	aA = 4
	*H(p.Add(a, v(u(l4))+2)) = h(aA)
	d = r
	goto a
}
func Fn65810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var an, f, J, y, g, h, j, ao, d, z, k, K, l, n, o, L i
	var ap, b, q, c, N, aq, r, O, ar, s, P, as, t, Q, at, R i
	var au, S, av, T, aw, w, U, ax, V, ay, W, az, X, aA, Y, aB i
	var Z, aC, aa, aD, ab, aE, ac, aF, ad, ae, x, af, A, aG, ag, aH i
	var ah, ai, aj, C, D, e, aI, aJ, aK, aL, E, F, ak, G, al, H i
	var aM, aN, am i
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = an<<2 + 4
	if l3 != 0 {
		goto a
	}
	J = 0
	if f == J {
		goto b
	}
	base.MemoryFill(m, l0, i(0), f)
b:
	*I(p.Add(a, u(l1))) = 0
	am = J
c:
	return am
a:
	base.MemoryFill(m, l5, i(0), i(4096))
	y = l2 + l3
	if 20 <= l3 {
		goto d
	}
	x = l2
e:
	if u(y) <= u(x) {
		goto f
	}
	af = y - x
	A = x
g:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	ag = l5 + aG<<2
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	ah = 1
	*I(p.Add(a, u(ag))) = aH + ah
	ai = af + -1
	if ai != 0 {
		af = ai
		A = A + ah
		goto g
	}
f:
	aj = 0
	C = aj
	D = aj
h:
	e = l5 + D
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(e+2048)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(e+1024)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(e+3072)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	E = aI + aJ + aK + aL
	*I(p.Add(a, u(e))) = E
	if u(C) < u(E) {
		goto i
	}
	F = C
j:
	ak = D + 4
	if ak != 1024 {
		C = F
		D = ak
		goto h
	}
	G = l5 + 1020
	al = 256
k:
	H = al + -1
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if aM == 0 {
		G = G + -4
		al = H
		goto k
	}
	if l4 == 0 {
		goto l
	}
	aN = *I(p.Add(a, u(l1)))
	if u(aN) < u(H) {
		am = -48
		goto c
	}
l:
	*I(p.Add(a, u(l1))) = H
	if f == 0 {
		goto m
	}
	base.MemoryCopy(m, l0, l5, f)
m:
	return F
d:
	g = l5 + 3072
	h = l5 + 2048
	j = l5 + 1024
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = ao
	z = 0
n:
	k = l2 + z
	K = 4
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+K)), 0, 4)))
	n = 255
	o = 2
	L = l5 + d&n<<(uint(o)%32)
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	b = 1
	*I(p.Add(a, u(L))) = ap + b
	q = 6
	c = 1020
	N = j + i(u(d)>>(uint(q)%32))&c
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, u(N))) = aq + b
	r = 14
	O = h + i(u(d)>>(uint(r)%32))&c
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, u(O))) = ar + b
	s = 22
	P = g + i(u(d)>>(uint(s)%32))&c
	as = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, u(P))) = as + b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4)))
	Q = l5 + l&n<<(uint(o)%32)
	at = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, u(Q))) = at + b
	R = j + i(u(l)>>(uint(q)%32))&c
	au = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, u(R))) = au + b
	S = h + i(u(l)>>(uint(r)%32))&c
	av = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, u(S))) = av + b
	T = g + i(u(l)>>(uint(s)%32))&c
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, u(T))) = aw + b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k+12)), 0, 4)))
	U = l5 + t&n<<(uint(o)%32)
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, u(U))) = ax + b
	V = j + i(u(t)>>(uint(q)%32))&c
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	*I(p.Add(a, u(V))) = ay + b
	W = h + i(u(t)>>(uint(r)%32))&c
	az = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	*I(p.Add(a, u(W))) = az + b
	X = g + i(u(t)>>(uint(s)%32))&c
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, u(X))) = aA + b
	Y = 16
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(k+Y)), 0, 4)))
	Z = l5 + w&n<<(uint(o)%32)
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	*I(p.Add(a, u(Z))) = aC + b
	aa = j + i(u(w)>>(uint(q)%32))&c
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	*I(p.Add(a, u(aa))) = aD + b
	ab = h + i(u(w)>>(uint(r)%32))&c
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	*I(p.Add(a, u(ab))) = aE + b
	ac = g + i(u(w)>>(uint(s)%32))&c
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = aF + b
	ad = z + Y
	ae = l2 + ad
	if u(ae+K) < u(y+-15) {
		d = aB
		z = ad
		goto n
	}
	x = ae
	goto e
i:
	F = E
	goto j
}
func Fn66173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, C, c, D, e, E, F, G, d, n, K, o, q, r, s, f i
	var L, N, t, O, P, Q, R, T, U, V, W, X, w, Y, Z, aa i
	var ab, ac, ad, ae, af, ag, ah, k, ai, aj, ak, al, l, am, x, an i
	var y, ao, ap, aq, ar, as, at, au, av, aw i
	var ax, ay, z, az, aA, A, aB, aC j
	_, _, _, _ = K, ae, ag, am
	g = 0
	C = m.G0
	c = C - 112
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = 0
	*I(p.Add(a, v(u(c))+80)) = 14734776
	*I(p.Add(a, v(u(c))+84)) = c + 88
	D = base.AtomicLoad32_8u(m, g, i(23988332))
	e = c + 24
	*I(p.Add(a, v(u(c))+64)) = e
	*B(p.Add(a, v(u(c))+63)) = b(g)
	*B(p.Add(a, v(u(c))+62)) = b(D)
	*H(p.Add(a, v(u(c))+60)) = h(g)
	*I(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, v(u(c))+16)) = e
	*I(p.Add(a, v(u(c))+56)) = c + 80
	ax = Fn66240(m, c+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	*J(p.Add(a, v(u(c))+72)) = ax
	F = Fn66238(m, c+80, c+108, c+104)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	if F&base.B2i32(0 < d) != 1 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	K = base.B2i32(16 < u(d))
	if 16 < u(d) {
		goto e
	}
	o = e
f:
	*I(p.Add(a, v(u(c))+64)) = o
	if 16 < u(d) {
		goto g
	}
	q = n
h:
	*I(p.Add(a, v(u(c))+20)) = q
	if 16 < u(d) {
		goto i
	}
	r = e + d
j:
	*I(p.Add(a, v(u(c))+16)) = r
d:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	switch s & 7 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	case 3, 4:
		goto m
	case 5:
		goto n
	}
	f = base.I32_extend8_s(s)
	switch i(u(f)>>3) & 7 {
	default:
	case 1:
		goto o
	case 2:
		goto p
	}
	w = 1
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 1))))
	Fn66319(m, w, Y&w, c+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 2))))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l3+aa)), 0, 4)))
	Fn66311(m, 2, ab, c+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ag = Fn66236(m, c+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	k = 0
	A = 0
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i, i, j, i, j) i)(m, k, k, k, A, k, A)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	al = *I(p.Add(a, v(u(c))+92))
	l = i(*S(p.Add(a, v(u(c))+99)))
	am = base.B2i32(l < 0)
	if l < 0 {
		goto q
	}
	x = l
r:
	*I(p.Add(a, v(u(c))+12)) = x
	an = *I(p.Add(a, v(u(c))+88))
	if l < 0 {
		goto s
	}
	y = c + 88
t:
	*I(p.Add(a, v(u(c))+8)) = y
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	aB = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = aB
	m.T0[ao].(func(*base.Module, i, i, i))(m, l0, i(u(l2)>>3), c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	au = i(*S(p.Add(a, v(u(c))+99)))
	if -1 < au {
		goto u
	}
	av = *I(p.Add(a, v(u(c))+88))
	aw = *I(p.Add(a, v(u(c))+96))
	Fn9018(m, av, aw&2147483647)
	a = m.M
u:
	m.G0 = c + 112
	return
c:
	aq = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 1))))
	if -1 < ar {
		goto v
	}
	as = *I(p.Add(a, v(u(c))+88))
	at = *I(p.Add(a, v(u(c))+96))
	Fn9018(m, as, at&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	return
e:
	o = n
	goto f
g:
	q = 0
	goto h
i:
	r = n + d + -16
	goto j
a:
	ad = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = Fn66236(m, c+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto c
m:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn66320(m, 1, l3+8, c+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
k:
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	Fn66318(m, 1, az, c+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
n:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	Fn66317(m, 1, U, c+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
p:
	if f&64 == 0 {
		goto w
	}
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	Fn66316(m, 1, ay, c+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
o:
	if f&64 == 0 {
		goto x
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	Fn66315(m, 1, L, c+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
x:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	if -1 < f {
		goto y
	}
	Fn66311(m, 1, t, c+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
y:
	Fn66313(m, 1, t, c+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
w:
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	if -1 < f {
		goto z
	}
	Fn66312(m, 1, z, c+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
z:
	Fn66314(m, 1, z, c+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
q:
	x = al
	goto r
s:
	y = an
	goto t
}
func Fn66441(m *base.Module, l0 int32) {
	a := m.M
	var A, O, b, P, Q, R, S, T, V, W, X, Y, B, Z, aa, C i
	var c, f, ab, D, E, g, F, ac, ad, G, q, r, ae, s, t, w i
	var af, ag i
	var d, h, H, e, K, x, y, l, n, ah, z, L, o, N, ai j
	_ = W
	A = 0
	O = m.G0
	b = O - 64
	m.G0 = b
	P = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(A), base.Ui32(i(1707250555))))
	if P == A {
		goto f
	}
	Q = Fn66507(m, l0, 3, 14735744, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto g
	}
f:
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(23992968), 4)))))
	if S == 221 {
		goto h
	}
	Fn66498(m, 23992968)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
h:
	V = *I(p.Add(a, base.MemoryEA(m, 0, 23992964, 4)))
	if V < 2 {
		goto i
	}
	W = 0
	*J(p.Add(a, k[33])) = 171798691840000
	*J(p.Add(a, k[32])) = 250
	*J(p.Add(a, k[31])) = 21474836481500
j:
	ag = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(i(221))))
	if ag == 94570706 {
	}
g:
	m.G0 = b + 64
	return
a:
	return
i:
	X = 0
	*J(p.Add(a, k[31])) = 0
	*I(p.Add(a, k[32])) = X
	Fn66485(m, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	B = Fn9143(m)
	a = m.M
	if B != 0 {
		goto k
	}
l:
	Fn66485(m, b+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	C = -1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if c != C {
		goto m
	}
	g = C
	l = j(v(d) >> 32)
	n = d
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = g
	*J(p.Add(a, v(u(b))+48)) = n&4294967295 | l<<32
	F = Fn66489(m, b+48, 5)
	a = m.M
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	ac = 0
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(F+8)), 0, 4)))
	*I(p.Add(a, k[34])) = ad
	*J(p.Add(a, k[35])) = ah
	*I(p.Add(a, v(u(b))+48)) = ac
	*J(p.Add(a, v(u(b))+52)) = 17179869184000000
	z = *J(p.Add(a, v(u(b))+48))
	L = *J(p.Add(a, k[35]))
	if z == L {
		goto n
	}
	q = base.B2i32(z < L)
c:
	if q != 0 {
		goto o
	}
	r = 23988432
p:
	o = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, k[35])) = o
	ae = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 4)))
	*I(p.Add(a, k[34])) = s
	*I(p.Add(a, v(u(b))+48)) = ae
	*J(p.Add(a, v(u(b))+52)) = 171798691840000
	N = *J(p.Add(a, v(u(b))+48))
	if o == N {
		goto q
	}
	t = base.B2i32(o < N)
d:
	if t != 0 {
		goto r
	}
	w = 23988432
s:
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, k[35])) = ai
	af = *I(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 4)))
	*I(p.Add(a, k[34])) = af
	goto j
k:
	Z = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(Z+28)), 0, 4))) = B
	goto l
m:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if f != -1 {
		goto t
	}
	if h < 0 {
		goto u
	}
	H = 2147483648
v:
	x = H
	y = h >> 63
e:
	g = -1
	l = x
	n = y
	goto b
t:
	ab = base.B2i32(u(c) < u(f))
	if u(c) < u(f) {
		goto w
	}
	D = c
x:
	E = D - f
	e = d - h - base.I64_extend_i32_u(ab)
	K = j(v(e) >> 32)
	if -1 < h {
		goto y
	}
	if d <= e {
		g = E
		l = K
		n = e
		goto b
	}
	x = 2147483647
	y = 4294967295
	goto e
u:
	H = 2147483647
	goto v
w:
	D = c + -294967296
	goto x
y:
	if e <= d {
		g = E
		l = K
		n = e
		goto b
	}
	x = 2147483648
	y = 0
	goto e
n:
	G = *I(p.Add(a, k[34]))
	if z == j(-9223372036854775807-1) {
		q = base.B2i32(u(G+-4000001) < 4290967294)
		goto c
	}
	q = base.B2i32(4000000 < u(G))
	goto c
o:
	r = b + 48
	goto p
q:
	if o == j(-9223372036854775807-1) {
		t = base.B2i32(u(s+1) < 40001)
		goto d
	}
	t = base.B2i32(u(s) < 40000)
	goto d
r:
	w = b + 48
	goto s
}
