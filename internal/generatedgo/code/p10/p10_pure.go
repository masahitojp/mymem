package p10

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p9"
	"sync/atomic"
	p "unsafe"
)

func Fn9370(m *base.Module, l0 int32) {
	var h u
	c := m.M
	var d, e, j, k, l, n, a, f, o, g i
	d = l0 + 72
c:
	h++
	if h&16383 == 0 {
		base.SpinRelax()
	}
	e = *I(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 4)))
	j = 0
	k = i(base.AtomicRmwCmpxchgU32(U(p.Add(c, base.AtomicEA(m, d, i(0), 4))), base.Ui32(e), base.Ui32(j)))
	if e != k {
		goto c
	}
	if e&1073741824 == 0 {
		goto b
	}
	l = 0
	n = m.G0
	a = n - 16
	m.G0 = a
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 15, 1))) = b(l)
	f = 1
d:
	o = Fn9158(m, d, a+15)
	c = m.M
	if o != 0 {
		goto a
	}
	g = f + -1
	if g == 0 {
		goto a
	}
	f = g
	goto d
b:
	return
a:
	m.G0 = a + 16
	goto b
	goto a
}
func Fn54009(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, K, o, L, q, N, O, r, c, P, Q, s, R, S, t i
	var T, e, U, g, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var ah, ai, aj, ak, f i
	var h, l, w, d, x, y, k, z, A, C, D, E, n, al, F, G j
	var am j
	_, _, _, _, _, _, _ = V, X, Z, ac, af, ah, aj
	H = m.G0
	b = H - 176
	m.G0 = b
	h = Fn53912(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = 16
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	Fn52871(m, b+o, q+o, b+175)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	w = 0
	d = 32
	x = j(v(h) >> (uint(d) % 64))
	y = j(v(l) >> (uint(d) % 64))
	k = 4294967295
	z = h & k
	A = l & k
	C = z * A
	D = j(v(C)>>(uint(d)%64)) + z*y
	E = D&k + x*A
	*J(p.Add(a, v(u(b))+8)) = w*l + w*h + x*y + j(v(D)>>(uint(d)%64)) + j(v(E)>>(uint(d)%64))
	*J(p.Add(a, u(b))) = E<<(uint(d)%64) | C&k
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	n = *J(p.Add(a, v(u(b))+16))
	al = *J(p.Add(a, v(u(b))+8))
	F = h - n*al
	if v(F) < v(n) {
		goto d
	}
	G = n
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(O+base.I32_wrap_i64(F-G)<<2)), 0, 4)))
	if r == 0 {
		goto f
	}
	c = r
g:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	Q = Fn9471(m, P, l0)
	a = m.M
	if Q == 0 {
		goto h
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	if s != 0 {
		c = s
		goto g
	}
f:
	R = Fn54320(m, l0, 1, 0, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = R
b:
	m.G0 = b + 176
	return f
a:
	return 0
h:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	if t == 0 {
		f = c
		goto b
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 33, 1))))
	if T&4 == 0 {
		f = c
		goto b
	}
	e = Fn52838(m, b+16, 1, 13054)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150416
	g = e + 4
	V = Fn9639(m, g, 1525203, 6)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	X = Fn54262(m, g, c+20)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	Z = Fn9639(m, g, 466532, 12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, 0, 18407468, 1))))
	if ab != 1 {
		goto i
	}
	ac = Fn9639(m, g, 91864, 40)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	aj = Fn59015(m, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = c
	goto b
d:
	G = 0
	goto e
i:
	ah = Fn59015(m, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = 0
	goto b
c:
	ae = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = Fn59015(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
}
func Fn54316(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, ax, c, Q, R, ay, az, S, aA, T, V, aB, aC, aD, aE, aF i
	var W, e, aG, X, z, aH, aI, aJ, d, A, l, Y, Z, aK, aL, aM i
	var aa, ab, aN, aO, aP, aQ, aR, ac, C, ad, ae, aS, aT, D, E, f i
	var F, af, G, aU, aV, K, L, N, ag, ah, ai, aW, aX, aY, aZ, a0 i
	var r, aj, ak, a1, a2, a3, a4, t, al, am, an, ao, a5, a6, n, ap i
	var w, a7, aq, x, y, ar, a8, s, a9, as, at, ba, o, bb, au, bc i
	var O, av, bd, be, bf, bg, bh, bi i
	var q, P, aw, g, bj, bk, bl, bm j
	_, _, _, _, _, _ = ay, aB, aK, aN, be, bh
	k = 0
	ax = m.G0
	c = ax - 1328
	m.G0 = c
	Q = c + 200
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 4))) = k
	R = c + 212
	*I(p.Add(a, u(Q))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 732, 4))) = k
	*J(p.Add(a, v(u(c))+724)) = q
	*I(p.Add(a, v(u(c))+196)) = R
	ay = 204
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(204), 4)))))
	S = 1
	aA = az + S
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(204), 4))), u(aA))
	T = c + 744
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+752)), 0, 4))) = k
	V = c + 756
	*I(p.Add(a, u(T))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 736, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1276, 4))) = k
	*J(p.Add(a, v(u(c))+1268)) = q
	*I(p.Add(a, v(u(c))+740)) = V
	aB = 748
	aC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(748), 4)))))
	aD = aC + S
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(748), 4))), u(aD))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1284, 4))) = k
	*B(p.Add(a, v(u(c))+1282)) = b(k)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1296, 4))) = k
	base.MemoryFill(m, c+32, i(0), i(63))
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = P
	aE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+124)), 0, 1))) = b(aE)
	*J(p.Add(a, v(u(c))+96)) = P
	*J(p.Add(a, v(u(c))+116)) = P
	aF = 1
	*B(p.Add(a, v(u(c))+112)) = b(aF)
	base.MemoryFill(m, c+128, i(0), i(60))
	W = 0
	e = Fn59055(m, W, 1024, W)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	X = e + 16
	aw = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = aw
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aw
	z = e + 24
	aH = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = aH
	*I(p.Add(a, u(X))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = e
	aI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4)))))
	aJ = aI + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4))), u(aJ))
e:
	d = c + 192
	A = 1
	l = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = g
	Y = c + 744
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(A)
	*I(p.Add(a, v(u(d))+1084)) = l
	*J(p.Add(a, v(u(d))+1076)) = g
	Z = c + 756
	*I(p.Add(a, v(u(d))+548)) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(c+752)), 0, 4))) = l
	*I(p.Add(a, u(Y))) = Z
	aK = 556
	aL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aM = aL + A
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aM))
	*J(p.Add(a, u(d))) = g
	aa = c + 200
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = g
	*I(p.Add(a, v(u(d))+540)) = l
	*J(p.Add(a, v(u(d))+532)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 4))) = l
	ab = c + 212
	*I(p.Add(a, v(u(d))+4)) = ab
	*I(p.Add(a, u(aa))) = ab
	aN = 12
	aO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aP = aO + A
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aP))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = g
	*H(p.Add(a, v(u(d))+1088)) = h(l)
	*B(p.Add(a, v(u(d))+1090)) = b(l)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	aQ = Fn54009(m, 803655, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 100, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	bj = j(*U(p.Add(a, v(u(C))+28)))
	if v(base.I64_extend_i32_u(ad)+48) <= v(bj) {
		D = C
		E = ad
		goto f
	}
	ae = Fn59052(m, e, 48)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 40, 4)))
	D = ae
	E = aT
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4))) = E + 48
	f = D + E
	base.MemoryFill(m, f, i(0), i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = f + 28
	*I(p.Add(a, v(u(f))+2)) = 65537
	F = *I(p.Add(a, v(u(e))+20))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	bk = j(*U(p.Add(a, v(u(F))+28)))
	if v(base.I64_extend_i32_u(af)+8) <= v(bk) {
		K = F
		L = af
		goto c
	}
	G = Fn59052(m, e, 4)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if G != 0 {
		goto g
	}
	N = 0
h:
	ag = 24
	ah = 65280
	ai = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = l0<<(uint(ag)%32) | l0&ah<<(uint(ai)%32) | (i(u(l0)>>(uint(ai)%32))&ah | i(u(l0)>>(uint(ag)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4))) = 4
	aW = 0
	*B(p.Add(a, v(u(f))+32)) = b(aW)
	*I(p.Add(a, v(u(f))+28)) = N
	Fn53946(m, f, ac, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+24)) = 1029
	*I(p.Add(a, v(u(c))+20)) = 517262
	bl = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, v(u(c))+8)) = bl
	Fn54339(m, c+32, ac, f, 2, 1, c+192, c+8)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = 0
	a0 = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	r = *I(p.Add(a, v(u(c))+40))
	aj = (a0 + -1) & r
	switch aj + -99 {
	case 0, 2:
		s = aZ
		goto b
	default:
	}
	if aj&-5 == 112 {
		s = 0
		goto b
	}
	ak = 0
	a1 = Fn57956(m, ak, r, ak, c+28)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *I(p.Add(a, v(u(c))+28))
	if a3 == 4 {
		goto i
	}
	Fn58989(m, 1056917, 517262, 1037)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bg = i(m.ExcTag)
	bm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bh = Fn53157(m, c+192)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto j
	}
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(bm)
		m.ExcPending = 1
	}
j:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4))) = L + 8
	N = K + L
	goto h
g:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	K = G
	L = aV
	goto c
b:
	a9 = *I(p.Add(a, v(u(c))+172))
	Fn9058(m, a9)
	a = m.M
	as = 0
	*I(p.Add(a, v(u(c))+172)) = as
	at = *I(p.Add(a, v(u(c))+108))
	if at == as {
		goto k
	}
	Fn54401(m, at, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+108)) = 0
k:
	o = 0
	*I(p.Add(a, v(u(c))+128)) = o
	*I(p.Add(a, v(u(c))+48)) = o
	*I(p.Add(a, v(u(c))+40)) = o
	*B(p.Add(a, v(u(c))+124)) = b(o)
	*I(p.Add(a, v(u(c))+168)) = o
	*I(p.Add(a, v(u(c))+160)) = o
	*I(p.Add(a, v(u(c))+120)) = 8
	Fn57561(m, c+192)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	au = *I(p.Add(a, v(u(e))+20))
	Fn59059(m, e)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if au == 0 {
		goto l
	}
	O = au
m:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	Fn59057(m, e, O)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if av != 0 {
		O = av
		goto m
	}
l:
	be = Fn53157(m, c+192)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.G0 = c + 1328
	return s
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r+a1)), 0, 4)))
	al = 24
	am = 65280
	an = 8
	if l0 != t<<(uint(al)%32)|t&am<<(uint(an)%32)|(i(u(t)>>(uint(an)%32))&am|i(u(t)>>(uint(al)%32))) {
		s = 0
		goto b
	}
	ao = 0
	a5 = Fn57956(m, ao, r, 3, c+28)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(c))+28))
	if 4294967293 < u(n+-1) {
		s = ao
		goto b
	}
	ap = 0
	if n < ap {
		x = ap
		goto d
	}
	w = Fn9055(m, n+1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	aq = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w+n)), 0, 1))) = b(aq)
	if n == aq {
		x = w
		goto d
	}
	base.MemoryCopy(m, w, r+a5, n)
	x = w
d:
	y = x
n:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if ar == 92 {
		goto o
	}
	if ar == 0 {
		s = x
		goto b
	}
p:
	y = y + 1
	goto n
o:
	a8 = 47
	*B(p.Add(a, u(y))) = b(a8)
	goto p
}
func Fn54320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, Z, aa, c, ab, w, ac, ad, ae, af, ag, x, ah, y, ai i
	var aj, ak, al, am, an, z, ao, ap, aq, ar, A, as, at, au, av, aw i
	var ax, ay, az, d, B, h, C, D, aA, aB, f, E, F, G, k, l i
	var H, K, n, aC, L, aD, N, e, O, o, P, Q, aE, aF, g, R i
	var T, U, q, r, V, W, s, aG, X, aH i
	var t, aI, aJ j
	_, _, _ = ak, aD, aH
	Y = m.G0
	b = Y - 64
	m.G0 = b
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = t
	if l3 == 0 {
		goto b
	}
	Z = Fn7962(m, l3, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	if Z != 0 {
		goto b
	}
	N = 0
j:
	e = b + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = 0
	O = *I(p.Add(a, v(u(e))+8))
	o = *I(p.Add(a, v(u(e))+4))
	P = (O - o) >> 2
	if u(P) < 3 {
		q = O
		r = o
		V = P
		goto k
	}
	Q = o
l:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	Fn9058(m, aE)
	a = m.M
	aF = *I(p.Add(a, v(u(e))+4))
	g = aF + 4
	*I(p.Add(a, v(u(e))+4)) = g
	R = *I(p.Add(a, v(u(e))+8))
	T = 2
	U = (R - g) >> (uint(T) % 32)
	if u(T) < u(U) {
		Q = g
		goto l
	}
	q = R
	r = g
	V = U
k:
	switch V + -1 {
	case 0:
		W = 512
		goto d
	case 1:
		goto m
	default:
	}
n:
	if r == q {
		goto o
	}
	s = r
p:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9058(m, aG)
	a = m.M
	X = s + 4
	if X != q {
		s = X
		goto p
	}
o:
	aH = Fn52881(m, e)
	a = m.M
	m.G0 = b + 64
	return N
b:
	c = Fn9646(m, b+16, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto e
	}
	w = Fn54321(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = l0
	if w != 0 {
		A = w
		goto f
	}
	ad = Fn54322(m, b+28, l1, l2, b+32, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
g:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	if af == 0 {
		A = ad
		goto f
	}
	ag = *I(p.Add(a, v(u(b))+36))
	x = *I(p.Add(a, v(u(b))+48))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+i(u(x)>>8)&16777212)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ah+x&1023<<2)), 0, 4)))
	*I(p.Add(a, v(u(b))+12)) = y
	ai = Fn54321(m, y)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto q
	}
	ak = Fn54322(m, b+12, l1, l2, b+32, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
q:
	am = *I(p.Add(a, v(u(b))+52))
	*I(p.Add(a, v(u(b))+52)) = am + -1
	an = *I(p.Add(a, v(u(b))+48))
	z = an + 1
	*I(p.Add(a, v(u(b))+48)) = z
	if u(z) < 2048 {
		goto g
	}
	ao = *I(p.Add(a, v(u(b))+36))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	Fn9058(m, ap)
	a = m.M
	aq = *I(p.Add(a, v(u(b))+36))
	*I(p.Add(a, v(u(b))+36)) = aq + 4
	ar = *I(p.Add(a, v(u(b))+48))
	*I(p.Add(a, v(u(b))+48)) = ar + -1024
	goto g
c:
	return 0
h:
	N = A
	goto j
e:
	az = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d = b + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = 0
	B = *I(p.Add(a, v(u(d))+8))
	h = *I(p.Add(a, v(u(d))+4))
	C = (B - h) >> 2
	if u(C) < 3 {
		k = B
		l = h
		H = C
		goto r
	}
	D = h
s:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	Fn9058(m, aA)
	a = m.M
	aB = *I(p.Add(a, v(u(d))+4))
	f = aB + 4
	*I(p.Add(a, v(u(d))+4)) = f
	E = *I(p.Add(a, v(u(d))+8))
	F = 2
	G = (E - f) >> (uint(F) % 32)
	if u(F) < u(G) {
		D = f
		goto s
	}
	k = E
	l = f
	H = G
r:
	switch H + -1 {
	case 0:
		K = 512
		goto i
	case 1:
		goto t
	default:
	}
u:
	if l == k {
		goto v
	}
	n = l
w:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9058(m, aC)
	a = m.M
	L = n + 4
	if L != k {
		n = L
		goto w
	}
v:
	aD = Fn52881(m, d)
	a = m.M
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto c
a:
	av = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aw {
		goto x
	}
	ax = *I(p.Add(a, u(c)))
	ay = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto e
f:
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < as {
		goto h
	}
	at = *I(p.Add(a, u(c)))
	au = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, at, au&2147483647)
	a = m.M
	goto h
i:
	*I(p.Add(a, v(u(d))+16)) = K
	goto u
t:
	K = 1024
	goto i
d:
	*I(p.Add(a, v(u(e))+16)) = W
	goto n
m:
	W = 1024
	goto d
}
func Fn54322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var fH, c, fI, fJ, cB, ac, cC, fK, fL, cD, fM, cE, cF, fN, fO, fP i
	var cG, fQ, cH, e, fR, cI, br, fS, fT, fU, g, bs, ai, cJ, cK, fV i
	var fW, fX, cL, cM, fY, fZ, f0, cN, bt, cO, cP, f1, f2, bu, bv, w i
	var bw, f3, f4, bx, q, f5, A, f6, aO, f7, aP, f8, O, f9, aQ, ga i
	var aR, gb, aS, by, gc, bz, ad, cQ, F, aA, aT, cR, gd, aB, cS, aC i
	var ge, aD, cT, cU, aE, gf, aF, cV, cW, cX, aG, gg, cY, P, x, y i
	var gh, aU, bA, gi, cZ, c0, c1, bB, bC, aV, aj, ak, aW, c2, gj, c3 i
	var aH, bD, bE, bF, c4, c5, c6, c7, c8, bG, c9, da, bH, db, dc, gk i
	var gl, gm, gn, gp, gq, dd, gr, gs, gt, gu, aX, aY, gv, de, df, gw i
	var gx, gy, gz, gA, gB, f, dg, dh, gC, di, gD, gE, bI, dj, gF, bJ i
	var bK, bL, dk, dl, dm, dn, do, bM, gG, dp, dq, dr, gH, gI, C, gJ i
	var gK, gL, ds, gM, gN, dt, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX i
	var gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, aZ i
	var hd, he, hf, hg, a0, hh, hi, hj, aI, hk, hl, hm, hn, du, dv, dw i
	var dx, a1, ho, hp, hq, dy, dz, dA, dB, dC, a2, bN, bO, dD, a3, hr i
	var al, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG i
	var hH, hI, a4, hJ, hK, hL, hM, hN, z, hO, hP, hQ, hR, hS, hT, dE i
	var bP, dF, bQ, dG, dH, dI, d, hU, hV, hW, hX, hY, hZ, h0, h1, h2 i
	var h3, dJ, dK, h4, am, h5, h6, dL, ae, dM, h7, h8, dN, h9, dO, dP i
	var ia, ib, ic, l, bR, an, dQ, dR, id, ie, ig, dS, dT, ih, ii, ij i
	var ik, il, dU, bS, dV, dW, im, in, bT, bU, G, bV, dX, bW, io, ip i
	var bX, bY, bZ, iq, ir, is, it, iu, b0, a5, af, ao, iv, iw, dY, dZ i
	var ix, ap, iy, iz, iA, d0, d1, aJ, iB, iC, iD, iE, d2, Q, iF, iG i
	var d3, iH, iI, iJ, iK, a6, iL, n, b1, aq, d4, d5, iM, iN, iO, d6 i
	var d7, iP, iQ, iR, iS, iT, d8, b2, d9, ea, iU, iV, b3, b4, D, b5 i
	var eb, b6, iW, iX, b7, b8, b9, iY, ca, cb, ec, cc, iZ, i0, cd, ce i
	var ar, ed, i1, ee, ef, i2, i3, i4, i5, i6, eg, a7, as, i7, i8, E i
	var eh, i9, ja, ei, ej, ek, el, jb, jc, aK, jd, je, jf, jg, jh, ji i
	var jj, a8, jk, jl, jm, jn, jo, jp, em, jq, jr, en, js, jt, eo, ep i
	var ju, at, jv, K, cf, jw, jx, jy, jz, jA, jB, cg, jC, jD, jE, jF i
	var jG, jH, jI, a9, ch, eq, ag, jJ, er, jK, L, jL, es, jM, jN, jO i
	var jP, ci, ba, jQ, jR, jS, jT, bb, jU, et, jV, jW, jX, jY, jZ, j0 i
	var eu, j1, bc, j2, cj, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd i
	var ke, aL, kf, ev, aM, ah, ew, ex, bd, ey, ez, au, be, kg, bf, kh i
	var ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, eA, kt, ku, kv, bg i
	var kw, ck, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, eB, eC i
	var kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, r, eD, kU, cl, eE i
	var kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, o, eF, k7, k8 i
	var eG, eH, eI, k9, la, N, lb, lc, ld, le, bh, lf, lg, lh, li, lj i
	var lk, eJ, ll, lm, eK, ln, lo, eL, bi, lp, lq, lr, ls, bj, lt, lu i
	var lv, cm, eM, cn, av, bk, eN, lw, lx, ly, eO, co, lz, eP, lA, lB i
	var aN, eQ, eR, eS, lC, lD, lE, lF, bl, lG, lH, lI, eT, eU, eV, eW i
	var eX, eY, lJ, bm, eZ, e0, e1, lK, lL, cp, cq, e2, lM, lN, lO, lP i
	var cr, lQ, lR, lS, lT, lU, bn, lV, lW, lX, e3, lY, lZ, s, cs, l5 i
	var l6, l7, l8, l9, ma, bo, bp, mb, mc, md, me, mf, mg, mh, mi, mj i
	var t, bq, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, e4, e5, mu, aw i
	var mv, e6, mw, ct, cu, e7, mx, R, my, mz, mA, mB, mC, mD, mE, mF i
	var mG, mH, cv, mI, mJ, cw i
	var cx, ax, e8, T, mK, mL, mM, V, mN, mO, e9, fa, fb, fc, fd, fe j
	var ff, ay, W, mP, mQ, X, fg, fh, fi, fj, fk, fl, fm, cy, mR, cz j
	var az, Y, mS, mT, Z, fn, fo, fp, fq, fr, fs, cA, mU, mV, mW, aa j
	var ft, fu, fv, fw, fx, fy, fz, mX, mY, mZ, m0, m1, m2, ab, fA, fB j
	var fC, fD, fE, fF, fG, m3, m4, m5, m6 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fK, fN, fV, fY, f8, ga, gk, gv, gH, gK, gM, gO, gR, gU, gX, g0
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = g3, g6, hs, hu, hw, hy, hA, hC, hF, h7, ia, id, ih, iz, iF, iI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iM, iP, je, jo, jq, jy, jA, jC, jF, j3, j5, j7, ka, kc, kh, kj
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kl, ko, kr, kx, kz, kB, kE, kN, kQ, k2, k4, lj, ll, lK, l7, l9
	_, _, _, _, _, _, _, _, _ = mb, me, mg, mi, mm, mp, mr, mG, mI
	fH = m.G0
	c = fH - 2816
	m.G0 = c
	base.MemoryFill(m, c+1192, i(0), i(63))
	cx = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1264)), 0, 8))) = cx
	fI = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1284)), 0, 1))) = b(fI)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1256, 8))) = cx
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1276, 8))) = cx
	fJ = 1
	*B(p.Add(a, v(u(c))+1272)) = b(fJ)
	base.MemoryFill(m, c+1288, i(0), i(60))
	cB = c + 56
	ax = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(cB)), 0, 8))) = ax
	ac = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = ac
	cC = c + 68
	*I(p.Add(a, u(cB))) = cC
	*J(p.Add(a, v(u(c))+48)) = ax
	*I(p.Add(a, v(u(c))+588)) = ac
	*J(p.Add(a, v(u(c))+580)) = ax
	*I(p.Add(a, v(u(c))+52)) = cC
	fK = 60
	fL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(60), 4)))))
	cD = 1
	fM = fL + cD
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(60), 4))), u(fM))
	cE = c + 600
	*J(p.Add(a, base.MemoryEA(m, v(u(cE)), 0, 8))) = ax
	*I(p.Add(a, base.MemoryEA(m, v(u(c+608)), 0, 4))) = ac
	cF = c + 612
	*I(p.Add(a, u(cE))) = cF
	*J(p.Add(a, v(u(c))+592)) = ax
	*I(p.Add(a, v(u(c))+1132)) = ac
	*J(p.Add(a, v(u(c))+1124)) = ax
	*I(p.Add(a, v(u(c))+596)) = cF
	fN = 604
	fO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(604), 4)))))
	fP = fO + cD
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(604), 4))), u(fP))
	*I(p.Add(a, v(u(c))+1140)) = ac
	*B(p.Add(a, v(u(c))+1138)) = b(ac)
	*I(p.Add(a, v(u(c))+1152)) = ac
	cG = Fn54009(m, 803926, l4)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto j
	}
	if cG != 0 {
		goto aa
	}
	cv = 0
C:
	mI = Fn53157(m, c+48)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto D
	}
	m.G0 = c + 2816
	return cv
j:
	mF = i(m.ExcTag)
	m6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	mG = Fn53157(m, c+48)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto D
	}
	{
		m.ExcTag = u(mF)
		m.ExcVals[0] = v(m6)
		m.ExcPending = 1
	}
D:
	return 0
aa:
	cH = 0
	e = Fn59055(m, cH, 32000, cH)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto j
	}
	if e == 0 {
		goto ab
	}
	cI = e + 16
	e8 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(cI)), 0, 8))) = e8
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = e8
	br = e + 24
	fS = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4))) = fS
	*I(p.Add(a, u(cI))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = e
	fT = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, br, i(0), 4)))))
	fU = fT + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, br, i(0), 4))), u(fU))
ab:
	g = c + 48
	bs = 1
	ai = 0
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 544, 8))) = T
	cJ = c + 600
	*J(p.Add(a, base.MemoryEA(m, v(u(cJ)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 1120, 8))) = T
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1128, 1))) = b(bs)
	*I(p.Add(a, v(u(g))+1084)) = ai
	*J(p.Add(a, v(u(g))+1076)) = T
	cK = c + 612
	*I(p.Add(a, v(u(g))+548)) = cK
	*I(p.Add(a, base.MemoryEA(m, v(u(c+608)), 0, 4))) = ai
	*I(p.Add(a, u(cJ))) = cK
	fV = 556
	fW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(556), 4)))))
	fX = fW + bs
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(556), 4))), u(fX))
	*J(p.Add(a, u(g))) = T
	cL = c + 56
	*J(p.Add(a, base.MemoryEA(m, v(u(cL)), 0, 8))) = T
	*I(p.Add(a, v(u(g))+540)) = ai
	*J(p.Add(a, v(u(g))+532)) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = ai
	cM = c + 68
	*I(p.Add(a, v(u(g))+4)) = cM
	*I(p.Add(a, u(cL))) = cM
	fY = 12
	fZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(12), 4)))))
	f0 = fZ + bs
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(12), 4))), u(f0))
	*J(p.Add(a, v(u(g))+1104)) = 12231
	*J(p.Add(a, v(u(g))+1096)) = T
	*H(p.Add(a, v(u(g))+1088)) = h(ai)
	*B(p.Add(a, v(u(g))+1090)) = b(ai)
	*I(p.Add(a, v(u(g))+1112)) = g
	Fn57559(m, g)
	a = m.M
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 100, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 40, 4)))
	mK = j(*U(p.Add(a, v(u(bt))+28)))
	if v(base.I64_extend_i32_u(cO)+48) <= v(mK) {
		bu = bt
		bv = cO
		goto ac
	}
	cP = Fn59052(m, e, 48)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto j
	}
	f2 = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 40, 4)))
	bu = cP
	bv = f2
ac:
	*I(p.Add(a, base.MemoryEA(m, v(u(bu)), 40, 4))) = bv + 48
	w = bu + bv
	base.MemoryFill(m, w, i(0), i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4))) = w + 28
	*I(p.Add(a, v(u(w))+2)) = 65537
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f3 = Fn9471(m, bw, 1037578)
	a = m.M
	if f3 == 0 {
		goto ad
	}
	f4 = Fn9471(m, bw, 1037612)
	a = m.M
	if f4 != 0 {
		bx = 0
		goto ae
	}
ad:
	bx = 1
ae:
	q = Fn9646(m, c+36, bw)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto j
	}
	if bx == 0 {
		goto af
	}
	A = Fn9646(m, c+1520, 1037636)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	aO = 0
	f7 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	f8 = base.B2i32(aP < aO)
	if aP < aO {
		goto ag
	}
	O = aP
ah:
	if O == 0 {
		dc = aO
		goto ai
	}
	f9 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	ga = base.B2i32(aQ < 0)
	if aQ < 0 {
		goto aj
	}
	aR = q
ak:
	gb = *I(p.Add(a, v(u(q))+4))
	if aQ < 0 {
		goto al
	}
	aS = aQ
am:
	by = aR + aS
	if aS < O {
		goto E
	}
	gc = *I(p.Add(a, u(A)))
	if aP < aO {
		goto an
	}
	bz = A
ao:
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 1))))
	cQ = aS
	F = aR
ap:
	aA = cQ - O
	aT = aA + 1
	cR = 0
	if F&3 == cR {
		goto F
	}
	if aT == 0 {
		goto F
	}
	gd = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if gd != ad&255 {
		goto aq
	}
	aj = F
	ak = aT
k:
	aW = aj
	c2 = ak
ar:
	gj = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))))
	if gj != ad&255 {
		goto as
	}
	aH = aW
at:
	if aH == 0 {
		goto E
	}
	bD = 0
	if O == bD {
		bG = bD
		goto G
	}
	bE = aH
	bF = bz
	c4 = O
au:
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 1))))
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 1))))
	if c5 != c6 {
		goto av
	}
	c7 = 1
	c8 = c4 + -1
	if c8 != 0 {
		bE = bE + c7
		bF = bF + c7
		c4 = c8
		goto au
	}
	bG = bD
G:
	if bG == 0 {
		bH = aH
		goto aw
	}
	c9 = aH + 1
	da = by - c9
	if O <= da {
		cQ = da
		F = c9
		goto ap
	}
E:
	bH = by
aw:
	if bH == by {
		goto ax
	}
	db = bH - aR
ay:
	dc = db
ai:
	gk = Fn16251(m, q, dc, O)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto az
	}
	gt = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	gu = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	aY = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 1))) = b(aY)
	gv = base.B2i32(aX < aY)
	if aX < aY {
		goto aA
	}
	de = aX
aB:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 36, 4))) = de
	if aX < aY {
		goto aC
	}
	df = q
aD:
	*I(p.Add(a, v(u(w))+28)) = df
	gw = i(*S(p.Add(a, v(u(A))+11)))
	if -1 < gw {
		goto H
	}
	gx = *I(p.Add(a, u(A)))
	gy = *I(p.Add(a, v(u(A))+8))
	Fn9018(m, gx, gy&2147483647)
	a = m.M
H:
	Fn53946(m, w, cN, 1)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+32)) = 2414
	*I(p.Add(a, v(u(c))+28)) = 517262
	mM = *J(p.Add(a, v(u(c))+28))
	*J(p.Add(a, v(u(c))+16)) = mM
	Fn54339(m, c+1192, cN, w, 2, 1, c+48, c+16)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	gB = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	f = *I(p.Add(a, v(u(c))+1200))
	dg = (gB + -1) & f
	switch dg + -99 {
	case 0, 2:
		goto l
	default:
	}
	if dg&-5 == 112 {
		goto l
	}
	dh = f + -6
	gC = i(*B(p.Add(a, base.MemoryEA(m, v(u(dh)), 0, 1))))
	if gC&32 != 0 {
		goto l
	}
	di = 0
	gD = Fn57956(m, di, f, di, c+1188)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	if bx != 0 {
		goto aE
	}
	bI = *I(p.Add(a, v(u(c))+1188))
	dj = *I(p.Add(a, u(l0)))
	gF = Fn9478(m, dj)
	a = m.M
	if bI != gF {
		goto l
	}
	bJ = 0
	if bI == bJ {
		bM = bJ
		goto I
	}
	bK = dj
	bL = f + gD
	dk = bI
aF:
	dl = i(*B(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 1))))
	dm = i(*B(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 1))))
	if dl != dm {
		goto aG
	}
	dn = 1
	do = dk + -1
	if do != 0 {
		bK = bK + dn
		bL = bL + dn
		dk = do
		goto aF
	}
	bM = bJ
I:
	if bM != 0 {
		goto l
	}
aE:
	gG = i(*B(p.Add(a, u(dh))))
	if gG&32 == 0 {
		goto aH
	}
	t = 803902
d:
	bq = Fn52838(m, c+1520, 1, 12032)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4))) = 11150416
	ml = Fn9478(m, t)
	a = m.M
	mm = Fn9639(m, bq+4, t, ml)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto aI
	}
	mr = Fn59015(m, bq)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
l:
	mt = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1332, 4)))
	Fn9058(m, mt)
	a = m.M
	e4 = 0
	*I(p.Add(a, v(u(c))+1332)) = e4
	e5 = *I(p.Add(a, v(u(c))+1268))
	if e5 == e4 {
		goto aJ
	}
	Fn54401(m, e5, 1)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+1268)) = 0
aJ:
	aw = 0
	*I(p.Add(a, v(u(c))+1288)) = aw
	*I(p.Add(a, v(u(c))+1208)) = aw
	*I(p.Add(a, v(u(c))+1200)) = aw
	*B(p.Add(a, v(u(c))+1284)) = b(aw)
	*I(p.Add(a, v(u(c))+1328)) = aw
	*I(p.Add(a, v(u(c))+1320)) = aw
	*I(p.Add(a, v(u(c))+1280)) = 8
	Fn57561(m, c+48)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	e6 = *I(p.Add(a, v(u(e))+20))
	Fn59059(m, e)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	ct = 0
	if e6 == ct {
		R = ct
		goto h
	}
	cu = e6
aK:
	e7 = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 8, 4)))
	Fn59057(m, e, cu)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	if e7 != 0 {
		cu = e7
		goto aK
	}
	R = ct
h:
	my = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < my {
		cv = R
		goto C
	}
	mz = *I(p.Add(a, u(q)))
	mA = *I(p.Add(a, v(u(q))+8))
	Fn9018(m, mz, mA&2147483647)
	a = m.M
	cv = R
	goto C
a:
	mB = i(m.ExcTag)
	m5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	mC = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < mC {
		goto aL
	}
	mD = *I(p.Add(a, u(q)))
	mE = *I(p.Add(a, v(u(q))+8))
	Fn9018(m, mD, mE&2147483647)
	a = m.M
aL:
	{
		m.ExcTag = u(mB)
		m.ExcVals[0] = v(m5)
		m.ExcPending = 1
	}
	goto j
af:
	dd = *I(p.Add(a, u(l0)))
	gr = Fn9478(m, dd)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 36, 4))) = gr
	gs = 0
	*B(p.Add(a, v(u(w))+32)) = b(gs)
	*I(p.Add(a, v(u(w))+28)) = dd
	goto H
ag:
	O = f7
	goto ah
aj:
	aR = f9
	goto ak
al:
	aS = gb
	goto am
an:
	bz = gc
	goto ao
s:
	aH = 0
	goto at
f:
	if P == 0 {
		goto s
	}
	gh = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if gh == ad&255 {
		bC = x
		aV = y
		goto J
	}
	if u(y) < 4 {
		bC = x
		aV = y
		goto J
	}
	aU = x
	bA = y
aM:
	gi = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	cZ = gi ^ ad&255*16843009
	c0 = -2139062144
	if (16843008-cZ|cZ)&c0 != c0 {
		aj = aU
		ak = bA
		goto k
	}
	c1 = aU + 4
	bB = bA + -4
	if 3 < u(bB) {
		aU = c1
		bA = bB
		goto aM
	}
	bC = c1
	aV = bB
J:
	if aV == 0 {
		goto s
	}
	aj = bC
	ak = aV
	goto k
F:
	P = base.B2i32(aT != cR)
	x = F
	y = aT
	goto f
aq:
	cw = 0
	aB = aA + cw
	cS = base.B2i32(aB != cw)
	aC = F + 1
	if aC&3 == cw {
		P = cS
		x = aC
		y = aB
		goto f
	}
	if aB == 0 {
		P = cS
		x = aC
		y = aB
		goto f
	}
	ge = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	if ge == ad&255 {
		aj = aC
		ak = aB
		goto k
	}
	aD = aA + -1
	cT = 0
	cU = base.B2i32(aD != cT)
	aE = F + 2
	if aE&3 == cT {
		P = cU
		x = aE
		y = aD
		goto f
	}
	if aD == 0 {
		P = cU
		x = aE
		y = aD
		goto f
	}
	gf = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))))
	if gf == ad&255 {
		aj = aE
		ak = aD
		goto k
	}
	aF = aA + -2
	cV = 0
	cW = base.B2i32(aF != cV)
	cX = 3
	aG = F + cX
	if aG&cX == cV {
		P = cW
		x = aG
		y = aF
		goto f
	}
	if aF == 0 {
		P = cW
		x = aG
		y = aF
		goto f
	}
	gg = i(*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))))
	if gg == ad&255 {
		aj = aG
		ak = aF
		goto k
	}
	cY = aA + -3
	P = base.B2i32(cY != 0)
	x = F + 4
	y = cY
	goto f
as:
	c3 = c2 + -1
	if c3 != 0 {
		aW = aW + 1
		c2 = c3
		goto ar
	}
	goto s
av:
	bG = c5 - c6
	goto G
ax:
	db = -1
	goto ay
az:
	gm = i(m.ExcTag)
	mL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gn = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 11, 1))))
	if -1 < gn {
		goto aN
	}
	gp = *I(p.Add(a, u(A)))
	gq = *I(p.Add(a, v(u(A))+8))
	Fn9018(m, gp, gq&2147483647)
	a = m.M
aN:
	{
		m.ExcTag = u(gm)
		m.ExcVals[0] = v(mL)
		m.ExcPending = 1
	}
	goto a
aA:
	de = gu
	goto aB
aC:
	df = gt
	goto aD
aG:
	bM = dl - dm
	goto I
m:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	dp = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+-4)), 0, 2))))
	dq = 8
	if (dp<<(uint(dq)%32)|i(u(dp)>>(uint(dq)%32)))&2046 != 20 {
		t = 442889
		goto d
	}
	dr = 0
	gH = Fn57956(m, dr, f, dr, c+1520)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	C = 803864
	gJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1520, 4)))
	if u(gJ+1) < 2 {
		t = C
		goto d
	}
	gK = Fn57956(m, 0, f, 1, c+1520)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	ds = *I(p.Add(a, v(u(c))+1520))
	if ds == 6 {
		goto aO
	}
	if ds != -1 {
		t = C
		goto d
	}
aO:
	gM = Fn57956(m, 0, f, 2, c+1520)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	dt = *I(p.Add(a, v(u(c))+1520))
	if dt == 7 {
		goto aP
	}
	if dt != -1 {
		t = C
		goto d
	}
aP:
	gO = Fn57956(m, 0, f, 3, c+1520)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	gQ = *I(p.Add(a, v(u(c))+1520))
	if gQ != 8 {
		t = C
		goto d
	}
	gR = Fn57956(m, 0, f, 4, c+1520)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	gT = *I(p.Add(a, v(u(c))+1520))
	if gT != 4 {
		t = C
		goto d
	}
	gU = Fn57956(m, 0, f, 5, c+1520)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	gW = *I(p.Add(a, v(u(c))+1520))
	if gW != 4 {
		t = C
		goto d
	}
	gX = Fn57956(m, 0, f, 6, c+1520)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	gZ = *I(p.Add(a, v(u(c))+1520))
	if gZ != 8 {
		t = C
		goto d
	}
	g0 = Fn57956(m, 0, f, 7, c+1520)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	g2 = *I(p.Add(a, v(u(c))+1520))
	if g2 != 4 {
		t = C
		goto d
	}
	g3 = Fn57956(m, 0, f, 8, c+1520)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	g5 = *I(p.Add(a, v(u(c))+1520))
	if g5 != -1 {
		t = C
		goto d
	}
	g6 = Fn57956(m, 0, f, 9, c+1520)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	g8 = *I(p.Add(a, v(u(c))+1520))
	if g8 != 4 {
		t = C
		goto d
	}
	g9 = Fn57956(m, 0, f, 3, c+2656)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	V = *J(p.Add(a, base.MemoryEA(m, v(u(f+g9)), 0, 8)))
	hb = Fn57956(m, 0, f, 9, c+2656)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(f+hb)), 0, 4)))
	hd = Fn57956(m, 0, f, 5, c+2656)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	hf = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 2656, 4)))
	if hf == 4 {
		goto aQ
	}
	Fn58989(m, 1056917, 517262, 1380)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	goto m
aQ:
	a0 = f + hd
	hh = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 1))))
	hi = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 1, 1))))
	hj = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 2, 1))))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 3, 1))))
	hk = Fn57956(m, 0, f, 4, c+2656)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	hm = *I(p.Add(a, v(u(c))+2656))
	if hm == 4 {
		goto aR
	}
	Fn58989(m, 1056917, 517262, 1391)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	goto m
aR:
	du = 16
	dv = 24
	dw = 8
	dx = hi<<(uint(du)%32) | hh<<(uint(dv)%32) | hj<<(uint(dw)%32)
	a1 = f + hk
	ho = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 1, 1))))
	hp = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 3, 1))))
	hq = i(*B(p.Add(a, v(u(a1))+2)))
	dy = ho<<(uint(du)%32) | hp | hq<<(uint(dw)%32)
	dz = i(*B(p.Add(a, u(a1))))
	dA = dz << (uint(dv) % 32)
	dB = dy | dA
	if aI&1 == 0 {
		goto o
	}
	if dx != 0 {
		goto o
	}
	dC = 1
	a2 = i(u(aI)>>(uint(dC)%32)) & 15
	bN = i(u(aI)>>5) & dC
	bO = 0
	if base.B2i32(a2|bN == bO)|base.B2i32(dA < bO) == bO {
		goto o
	}
	if bN != 0 {
		goto aS
	}
	if a2 != 0 {
		goto o
	}
aS:
	if a2 == 0 {
		goto K
	}
	dD = 0
	if base.B2i32(bN == dD)|base.B2i32(5 < u(a2)) == dD {
		goto K
	}
o:
	a3 = Fn52838(m, c+1520, 1, 12017)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4))) = 11150416
	al = a3 + 4
	hs = Fn9639(m, al, 1525203, 6)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto i
	}
	hu = Fn54262(m, al, l0)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto i
	}
	hw = Fn9639(m, al, 1020024, 67)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto i
	}
	hy = Fn8119(m, al, dx|aI)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto i
	}
	hA = Fn9639(m, al, 1019675, 19)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto i
	}
	hC = Fn8119(m, al, dB)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto i
	}
	mi = Fn59015(m, a3)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	t = 803834
	goto d
K:
	hH = Fn57956(m, 0, f, 7, c+2656)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	a4 = f + hH
	hJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 1))))
	hK = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 1, 1))))
	hL = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 2, 1))))
	hM = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 3, 1))))
	hN = *I(p.Add(a, u(l0)))
	z = Fn9646(m, c+1520, hN)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	hP = Fn54129(m, z, 0, c+2656)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto t
	}
	if hP == 0 {
		goto aT
	}
	Fn54239(m, z)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto t
	}
aT:
	hS = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	hT = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if hT < 0 {
		goto aU
	}
	dE = z
aV:
	bP = 24
	dF = 65280
	bQ = 8
	dG = 16
	dH = i(u(dB)>>(uint(dG)%32)) & 32767
	dI = 0
	d = Fn59044(m, dE, aZ<<(uint(bP)%32)|aZ&dF<<(uint(bQ)%32)|(i(u(aZ)>>(uint(bQ)%32))&dF|i(u(aZ)>>(uint(bP)%32))), dH+dy&65535, dH, dI, i(u(dz)>>7)|aI&254, hK<<(uint(dG)%32)|hJ<<(uint(bP)%32)|hL<<(uint(bQ)%32)|hM&251, dI)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto t
	}
	e9 = 56
	fa = 65280
	fb = 40
	fc = 16711680
	fd = 24
	fe = 4278190080
	ff = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = V<<(uint(e9)%64) | V&fa<<(uint(fb)%64) | (V&fc<<(uint(fd)%64) | V&fe<<(uint(ff)%64)) | (j(v(V)>>(uint(ff)%64))&fe | j(v(V)>>(uint(fd)%64))&fc | (j(v(V)>>(uint(fb)%64))&fa | j(v(V)>>(uint(e9)%64))))
	hZ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	*I(p.Add(a, v(u(d))+48)) = hZ & -1048577
	h0 = i(*S(p.Add(a, v(u(z))+11)))
	if -1 < h0 {
		goto aW
	}
	h1 = *I(p.Add(a, u(z)))
	h2 = *I(p.Add(a, v(u(z))+8))
	Fn9018(m, h1, h2&2147483647)
	a = m.M
aW:
	h3 = *I(p.Add(a, v(u(c))+1332))
	Fn9058(m, h3)
	a = m.M
	dJ = 0
	*I(p.Add(a, v(u(c))+1332)) = dJ
	dK = *I(p.Add(a, v(u(c))+1268))
	if dK == dJ {
		goto aX
	}
	Fn54401(m, dK, 1)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+1268)) = 0
aX:
	am = 0
	*I(p.Add(a, v(u(c))+1288)) = am
	*I(p.Add(a, v(u(c))+1208)) = am
	*I(p.Add(a, v(u(c))+1200)) = am
	*B(p.Add(a, v(u(c))+1284)) = b(am)
	*I(p.Add(a, v(u(c))+1328)) = am
	*I(p.Add(a, v(u(c))+1320)) = am
	*I(p.Add(a, v(u(c))+1280)) = 8
	Fn57561(m, c+48)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	Fn54323(m, d, l2)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	dL = c + 1528
	ay = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(dL)), 0, 8))) = ay
	ae = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1536)), 0, 4))) = ae
	dM = c + 1540
	*I(p.Add(a, u(dL))) = dM
	*J(p.Add(a, v(u(c))+1520)) = ay
	*I(p.Add(a, v(u(c))+2060)) = ae
	*J(p.Add(a, v(u(c))+2052)) = ay
	*I(p.Add(a, v(u(c))+1524)) = dM
	h7 = 1532
	h8 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1532), 4)))))
	dN = 1
	h9 = h8 + dN
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1532), 4))), u(h9))
	dO = c + 2072
	*J(p.Add(a, base.MemoryEA(m, v(u(dO)), 0, 8))) = ay
	*I(p.Add(a, base.MemoryEA(m, v(u(c+2080)), 0, 4))) = ae
	dP = c + 2084
	*I(p.Add(a, u(dO))) = dP
	*J(p.Add(a, v(u(c))+2064)) = ay
	*I(p.Add(a, v(u(c))+2604)) = ae
	*J(p.Add(a, v(u(c))+2596)) = ay
	*I(p.Add(a, v(u(c))+2068)) = dP
	ia = 2076
	ib = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(2076), 4)))))
	ic = ib + dN
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(2076), 4))), u(ic))
	*I(p.Add(a, v(u(c))+2612)) = ae
	*B(p.Add(a, v(u(c))+2610)) = b(ae)
	*I(p.Add(a, v(u(c))+2624)) = ae
	l = c + 1520
	bR = 1
	an = 0
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 544, 8))) = W
	dQ = c + 2072
	*J(p.Add(a, base.MemoryEA(m, v(u(dQ)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 1120, 8))) = W
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1128, 1))) = b(bR)
	*I(p.Add(a, v(u(l))+1084)) = an
	*J(p.Add(a, v(u(l))+1076)) = W
	dR = c + 2084
	*I(p.Add(a, v(u(l))+548)) = dR
	*I(p.Add(a, base.MemoryEA(m, v(u(c+2080)), 0, 4))) = an
	*I(p.Add(a, u(dQ))) = dR
	id = 556
	ie = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(556), 4)))))
	ig = ie + bR
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(556), 4))), u(ig))
	*J(p.Add(a, u(l))) = W
	dS = c + 1528
	*J(p.Add(a, base.MemoryEA(m, v(u(dS)), 0, 8))) = W
	*I(p.Add(a, v(u(l))+540)) = an
	*J(p.Add(a, v(u(l))+532)) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1536)), 0, 4))) = an
	dT = c + 1540
	*I(p.Add(a, v(u(l))+4)) = dT
	*I(p.Add(a, u(dS))) = dT
	ih = 12
	ii = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(12), 4)))))
	ij = ii + bR
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(12), 4))), u(ij))
	*J(p.Add(a, v(u(l))+1104)) = 12231
	*J(p.Add(a, v(u(l))+1096)) = W
	*H(p.Add(a, v(u(l))+1088)) = h(an)
	*B(p.Add(a, v(u(l))+1090)) = b(an)
	*I(p.Add(a, v(u(l))+1112)) = l
	Fn57559(m, l)
	a = m.M
	ik = Fn54009(m, 799463, 0)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto b
	}
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(ik)), 100, 4)))
	bS = *I(p.Add(a, v(u(e))+20))
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 40, 4)))
	mP = j(*U(p.Add(a, v(u(bS))+28)))
	if v(base.I64_extend_i32_u(dV)+48) <= v(mP) {
		bT = bS
		bU = dV
		goto aY
	}
	dW = Fn59052(m, e, 48)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto b
	}
	in = *I(p.Add(a, base.MemoryEA(m, v(u(dW)), 40, 4)))
	bT = dW
	bU = in
aY:
	*I(p.Add(a, base.MemoryEA(m, v(u(bT)), 40, 4))) = bU + 48
	G = bT + bU
	base.MemoryFill(m, G, i(0), i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4))) = G + 28
	*I(p.Add(a, v(u(G))+2)) = 65537
	bV = *I(p.Add(a, v(u(e))+20))
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 40, 4)))
	mQ = j(*U(p.Add(a, v(u(bV))+28)))
	if v(base.I64_extend_i32_u(dX)+8) <= v(mQ) {
		bX = bV
		bY = dX
		goto L
	}
	bW = Fn59052(m, e, 8)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto b
	}
	if bW != 0 {
		goto aZ
	}
	bZ = 0
a0:
	X = *J(p.Add(a, v(u(d))+8))
	fg = 56
	fh = 65280
	fi = 40
	fj = 16711680
	fk = 24
	fl = 4278190080
	fm = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 8))) = X<<(uint(fg)%64) | X&fh<<(uint(fi)%64) | (X&fj<<(uint(fk)%64) | X&fl<<(uint(fm)%64)) | (j(v(X)>>(uint(fm)%64))&fl | j(v(X)>>(uint(fk)%64))&fj | (j(v(X)>>(uint(fi)%64))&fh | j(v(X)>>(uint(fg)%64))))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 36, 4))) = 8
	iq = 0
	*B(p.Add(a, v(u(G))+32)) = b(iq)
	*I(p.Add(a, v(u(G))+28)) = bZ
	Fn53946(m, G, dU, 1)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto b
	}
	base.MemoryFill(m, c+2656, i(0), i(63))
	cy = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2728)), 0, 8))) = cy
	is = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2748)), 0, 1))) = b(is)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2720, 8))) = cy
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2740, 8))) = cy
	it = 1
	*B(p.Add(a, v(u(c))+2736)) = b(it)
	base.MemoryFill(m, c+2752, i(0), i(60))
	*I(p.Add(a, v(u(c))+1516)) = 1659
	*I(p.Add(a, v(u(c))+1512)) = 517262
	mR = *J(p.Add(a, v(u(c))+1512))
	*J(p.Add(a, v(u(c))+8)) = mR
	Fn54339(m, c+2656, dU, G, 2, 1, c+1520, c+8)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto b
	}
	b0 = 0
	a5 = b0
	af = b0
	ao = b0
a1:
	iv = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	if u(a5+3) < u(iv&1023+af) {
		goto a2
	}
	iw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 2796, 4)))
	Fn9058(m, iw)
	a = m.M
	dY = 0
	*I(p.Add(a, v(u(c))+2796)) = dY
	dZ = *I(p.Add(a, v(u(c))+2732))
	if dZ == dY {
		goto a3
	}
	Fn54401(m, dZ, 1)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+2732)) = 0
a3:
	ap = 0
	*I(p.Add(a, v(u(c))+2752)) = ap
	*I(p.Add(a, v(u(c))+2672)) = ap
	*I(p.Add(a, v(u(c))+2664)) = ap
	*B(p.Add(a, v(u(c))+2748)) = b(ap)
	*I(p.Add(a, v(u(c))+2792)) = ap
	*I(p.Add(a, v(u(c))+2784)) = ap
	*I(p.Add(a, v(u(c))+2744)) = 8
	Fn57561(m, c+1520)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 4))) = ao
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 140, 4))) = ao
	*I(p.Add(a, v(u(d))+132)) = ao
	*I(p.Add(a, v(u(d))+128)) = 0
	iz = Fn53157(m, c+1520)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto b
	}
	d0 = c + 2084
	d1 = c + 1540
	aJ = 0
a4:
	iB = *I(p.Add(a, v(u(d))+60))
	if u(iB&1023) <= u(aJ) {
		goto a5
	}
	iC = *I(p.Add(a, v(u(d))+68))
	base.MemoryFill(m, c+2656, i(0), i(63))
	cz = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2728)), 0, 8))) = cz
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2720)), 0, 8))) = cz
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2740)), 0, 8))) = cz
	iD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2748)), 0, 1))) = b(iD)
	iE = 1
	*B(p.Add(a, v(u(c))+2736)) = b(iE)
	base.MemoryFill(m, c+2752, i(0), i(60))
	d2 = c + 1528
	az = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d2)), 0, 8))) = az
	Q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1536)), 0, 4))) = Q
	*I(p.Add(a, u(d2))) = d1
	*J(p.Add(a, v(u(c))+1520)) = az
	*I(p.Add(a, v(u(c))+2060)) = Q
	*J(p.Add(a, v(u(c))+2052)) = az
	*I(p.Add(a, v(u(c))+1524)) = d1
	iF = 1532
	iG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1532), 4)))))
	d3 = 1
	iH = iG + d3
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1532), 4))), u(iH))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+2080)), 0, 4))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2072)), 0, 8))) = az
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2064)), 0, 8))) = az
	*I(p.Add(a, v(u(c))+2604)) = Q
	*J(p.Add(a, v(u(c))+2596)) = az
	*I(p.Add(a, v(u(c))+2072)) = d0
	*I(p.Add(a, v(u(c))+2068)) = d0
	iI = 2076
	iJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(2076), 4)))))
	iK = iJ + d3
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(2076), 4))), u(iK))
	*I(p.Add(a, v(u(c))+2612)) = Q
	*B(p.Add(a, v(u(c))+2610)) = b(Q)
	*I(p.Add(a, v(u(c))+2624)) = Q
	a6 = iC + aJ*40
	iL = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 28, 4)))
	if iL == Q {
		goto M
	}
	n = c + 1520
	b1 = 1
	aq = 0
	Y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 544, 8))) = Y
	d4 = c + 2072
	*J(p.Add(a, base.MemoryEA(m, v(u(d4)), 0, 8))) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 1120, 8))) = Y
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1128, 1))) = b(b1)
	*I(p.Add(a, v(u(n))+1084)) = aq
	*J(p.Add(a, v(u(n))+1076)) = Y
	d5 = c + 2084
	*I(p.Add(a, v(u(n))+548)) = d5
	*I(p.Add(a, base.MemoryEA(m, v(u(c+2080)), 0, 4))) = aq
	*I(p.Add(a, u(d4))) = d5
	iM = 556
	iN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(556), 4)))))
	iO = iN + b1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(556), 4))), u(iO))
	*J(p.Add(a, u(n))) = Y
	d6 = c + 1528
	*J(p.Add(a, base.MemoryEA(m, v(u(d6)), 0, 8))) = Y
	*I(p.Add(a, v(u(n))+540)) = aq
	*J(p.Add(a, v(u(n))+532)) = Y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1536)), 0, 4))) = aq
	d7 = c + 1540
	*I(p.Add(a, v(u(n))+4)) = d7
	*I(p.Add(a, u(d6))) = d7
	iP = 12
	iQ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(12), 4)))))
	iR = iQ + b1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(12), 4))), u(iR))
	*J(p.Add(a, v(u(n))+1104)) = 12231
	*J(p.Add(a, v(u(n))+1096)) = Y
	*H(p.Add(a, v(u(n))+1088)) = h(aq)
	*B(p.Add(a, v(u(n))+1090)) = b(aq)
	*I(p.Add(a, v(u(n))+1112)) = n
	Fn57559(m, n)
	a = m.M
	iS = Fn54009(m, 882327, 0)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto c
	}
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(iS)), 100, 4)))
	b2 = *I(p.Add(a, v(u(e))+20))
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 40, 4)))
	mS = j(*U(p.Add(a, v(u(b2))+28)))
	if v(base.I64_extend_i32_u(d9)+72) <= v(mS) {
		b3 = b2
		b4 = d9
		goto a6
	}
	ea = Fn59052(m, e, 68)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto c
	}
	iV = *I(p.Add(a, base.MemoryEA(m, v(u(ea)), 40, 4)))
	b3 = ea
	b4 = iV
a6:
	*I(p.Add(a, base.MemoryEA(m, v(u(b3)), 40, 4))) = b4 + 72
	D = b3 + b4
	base.MemoryFill(m, D, i(0), i(68))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4))) = D + 28
	*I(p.Add(a, v(u(D))+2)) = 131074
	b5 = *I(p.Add(a, v(u(e))+20))
	eb = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 40, 4)))
	mT = j(*U(p.Add(a, v(u(b5))+28)))
	if v(base.I64_extend_i32_u(eb)+8) <= v(mT) {
		b7 = b5
		b8 = eb
		goto N
	}
	b6 = Fn59052(m, e, 8)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto c
	}
	if b6 != 0 {
		goto a7
	}
	b9 = 0
a8:
	Z = *J(p.Add(a, v(u(d))+8))
	fn = 56
	fo = 65280
	fp = 40
	fq = 16711680
	fr = 24
	fs = 4278190080
	cA = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(b9)), 0, 8))) = Z<<(uint(fn)%64) | Z&fo<<(uint(fp)%64) | (Z&fq<<(uint(fr)%64) | Z&fs<<(uint(cA)%64)) | (j(v(Z)>>(uint(cA)%64))&fs | j(v(Z)>>(uint(fr)%64))&fq | (j(v(Z)>>(uint(fp)%64))&fo | j(v(Z)>>(uint(fn)%64))))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 36, 4))) = 8
	iY = 0
	*B(p.Add(a, v(u(D))+32)) = b(iY)
	*I(p.Add(a, v(u(D))+28)) = b9
	ca = *I(p.Add(a, v(u(D))+8))
	cb = *I(p.Add(a, v(u(e))+20))
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 40, 4)))
	mU = j(*U(p.Add(a, v(u(cb))+28)))
	if v(base.I64_extend_i32_u(ec)+cA) <= v(mU) {
		cd = cb
		ce = ec
		goto O
	}
	cc = Fn59052(m, e, 4)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto c
	}
	if cc != 0 {
		goto a9
	}
	ar = 0
ba:
	ed = i(*H(p.Add(a, v(u(a6))+12)))
	*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 3, 1))) = b(ed)
	i1 = i(u(ed)>>8) & 3
	*B(p.Add(a, v(u(ar))+2)) = b(i1)
	ee = 16
	ef = aJ<<(uint(ee)%32) + 65536
	i2 = i(u(ef) >> (uint(ee) % 32))
	*B(p.Add(a, v(u(ar))+1)) = b(i2)
	i3 = i(u(ef) >> 24)
	*B(p.Add(a, u(ar))) = b(i3)
	*I(p.Add(a, base.MemoryEA(m, v(u(ca)), 28, 4))) = 4
	i4 = 0
	*B(p.Add(a, v(u(ca))+24)) = b(i4)
	*I(p.Add(a, v(u(ca))+20)) = ar
	Fn53946(m, D, d8, 2)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+1516)) = 781
	*I(p.Add(a, v(u(c))+1512)) = 517262
	mV = *J(p.Add(a, v(u(c))+1512))
	*J(p.Add(a, u(c))) = mV
	Fn54339(m, c+2656, d8, D, 2, 1, c+1520, c)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto c
	}
	eg = 0
	a7 = eg
	as = eg
bb:
	i7 = *I(p.Add(a, v(u(a6))+28))
	if u(i7+as) <= u(a7) {
		goto bc
	}
	i8 = *I(p.Add(a, k[0]))
	E = *I(p.Add(a, v(u(c))+2664))
	eh = (i8 + -1) & E
	switch eh + -99 {
	case 0, 2:
		goto bd
	default:
	}
	if eh&-5 != 112 {
		goto be
	}
bd:
	Fn58989(m, 1471928, 517262, 791)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto c
	}
	goto m
i:
	hE = i(m.ExcTag)
	mN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	hF = Fn59015(m, a3)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	{
		m.ExcTag = u(hE)
		m.ExcVals[0] = v(mN)
		m.ExcPending = 1
	}
	goto a
t:
	hV = i(m.ExcTag)
	mO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	hW = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < hW {
		goto bf
	}
	hX = *I(p.Add(a, u(z)))
	hY = *I(p.Add(a, v(u(z))+8))
	Fn9018(m, hX, hY&2147483647)
	a = m.M
bf:
	{
		m.ExcTag = u(hV)
		m.ExcVals[0] = v(mO)
		m.ExcPending = 1
	}
	goto a
aU:
	dE = hS
	goto aV
bg:
	mg = Fn59017(m, cs)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	md = i(m.ExcTag)
	m3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	me = Fn53157(m, c+1520)
	a = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	{
		m.ExcTag = u(md)
		m.ExcVals[0] = v(m3)
		m.ExcPending = 1
	}
	goto a
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(bX)), 40, 4))) = bY + 8
	bZ = bX + bY
	goto a0
aZ:
	ip = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 40, 4)))
	bX = bW
	bY = ip
	goto L
a2:
	k6 = *I(p.Add(a, k[0]))
	o = *I(p.Add(a, v(u(c))+2664))
	eF = (k6 + -1) & o
	switch eF + -99 {
	case 0, 2:
		goto bh
	default:
	}
	if eF&-5 != 112 {
		goto bi
	}
bh:
	Fn58989(m, 1471928, 517262, 1673)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto b
	}
	goto m
bj:
	k4 = Fn59017(m, cf)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	k2 = Fn53157(m, c+1520)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto b
	}
	aJ = aJ + 1
	goto a4
a5:
	Fn53914(m, d, e)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto bk
	}
	jI = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	a9 = e + jI
	ch = 0
	eq = *I(p.Add(a, v(u(e))+20))
	if eq == ch {
		L = ch
		goto P
	}
	ag = eq
bl:
	if u(a9) < u(ag) {
		goto Q
	}
	jJ = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 40, 4)))
	if u(ag+jJ) < u(a9) {
		goto Q
	}
	L = ag
P:
	jL = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	if a9 == L+jL {
		goto u
	}
	es = a9 - L
	*I(p.Add(a, v(u(L))+40)) = es
	if e == L {
		goto u
	}
	jM = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 44, 4)))
	if es != jM {
		goto u
	}
	Fn59057(m, e, L)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
u:
	Fn59059(m, e)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	if l2&8 != 0 {
		goto bm
	}
	jP = i(*B(p.Add(a, v(u(d))+50)))
	if jP&16 != 0 {
		ci = 65535
		goto bn
	}
bm:
	ci = l2
bn:
	ba = Fn54324(m, d, e, ci)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	if ba != 10 {
		goto R
	}
	jR = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514360, 1))))
	if jR != 1 {
		goto v
	}
	jS = i(*B(p.Add(a, k[1])))
	if jS&1 != 0 {
		goto v
	}
	jT = *I(p.Add(a, v(u(d))+20))
	bb = -32
bo:
	jU = *I(p.Add(a, base.MemoryEA(m, v(u(bb+i(k[2]))), 0, 4)))
	et = Fn9471(m, jT, jU)
	a = m.M
	if et == 0 {
		goto bp
	}
	if bb != 0 {
		bb = bb + 4
		goto bo
	}
bp:
	if et == 0 {
		goto v
	}
	mY = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, v(u(d))+8)) = mY + 1024
v:
	if l1 == 0 {
		goto R
	}
	Fn53916(m, d, 1)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
R:
	jW = 0
	jX = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	jY = *I(p.Add(a, base.MemoryEA(m, v(u(jX)), 84, 4)))
	if jY == jW {
		goto bq
	}
	Fn53969(m, d)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
bq:
	if ci&2 != 0 {
		goto w
	}
	j0 = i(*B(p.Add(a, base.MemoryEA(m, 0, 18407468, 1))))
	if j0&1 != 0 {
		goto w
	}
	eu = *I(p.Add(a, v(u(d))+100))
	if eu == 0 {
		goto w
	}
	if ba == 55 {
		goto x
	}
	j1 = *I(p.Add(a, base.MemoryEA(m, v(u(eu)), 32, 4)))
	if j1&1024 != 0 {
		goto x
	}
br:
	aL = *I(p.Add(a, v(u(d))+48))
	if aL&512 != 0 {
		aM = aL
		goto S
	}
	kf = *I(p.Add(a, v(u(d))+36))
	if kf|aL&255 != 0 {
		aM = aL
		goto S
	}
	ev = aL & -524288
	*I(p.Add(a, v(u(d))+48)) = ev
	aM = ev
S:
	ah = aM & 255
	ew = ah & 64
	ex = i(u(ah)>>1) & 15
	if ah&32 == 0 {
		goto bs
	}
	bd = 0
	if ah&1 == bd {
		au = bd
		goto n
	}
	if 5 < u(ex) {
		au = bd
		goto n
	}
	if base.B2i32(u(ah) < 128)|base.B2i32(ew == 0) != 0 {
		goto T
	}
	au = bd
n:
	if au != 0 {
		goto bt
	}
	be = Fn52838(m, c+1520, 1, 12034)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4))) = 11150416
	bf = be + 4
	kh = Fn9639(m, bf, 1525203, 6)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto p
	}
	kj = Fn54262(m, bf, d+20)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto p
	}
	kl = Fn9639(m, bf, 1019780, 70)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto p
	}
	kn = *I(p.Add(a, v(u(d))+48))
	ko = Fn8119(m, bf, i(u(kn)>>8)&2047)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto p
	}
	kQ = Fn59015(m, be)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto b
	}
	kS = *I(p.Add(a, v(u(d))+48))
	*I(p.Add(a, v(u(d))+48)) = kS & -33025
	Fn53918(m, d, 0)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	r = 0
q:
	eD = *I(p.Add(a, v(u(e))+20))
	Fn59059(m, e)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	if eD == 0 {
		goto bu
	}
	cl = eD
bv:
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 8, 4)))
	Fn59057(m, e, cl)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	if eE != 0 {
		cl = eE
		goto bv
	}
bu:
	if r != 0 {
		goto bw
	}
	R = 0
	goto h
c:
	jE = i(m.ExcTag)
	mX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	jF = Fn53157(m, c+1520)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto b
	}
	{
		m.ExcTag = u(jE)
		m.ExcVals[0] = v(mX)
		m.ExcPending = 1
	}
	goto a
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(b7)), 40, 4))) = b8 + 8
	b9 = b7 + b8
	goto a8
a7:
	iX = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 40, 4)))
	b7 = b6
	b8 = iX
	goto N
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(cd)), 40, 4))) = ce + 8
	ar = cd + ce
	goto ba
a9:
	i0 = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 40, 4)))
	cd = cc
	ce = i0
	goto O
y:
	jC = Fn54206(m, c+2656, c+1520)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto c
	}
	a7 = a7 + 1
	as = cg
	goto bb
U:
	cg = as + 1
	goto y
g:
	if K == 882303 {
		goto U
	}
	cf = Fn52838(m, c+1352, 1, 12012)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cf)), 0, 4))) = 11200404
	*I(p.Add(a, v(u(c))+1508)) = 798
	*I(p.Add(a, v(u(c))+1504)) = 517262
	jx = Fn9478(m, K)
	a = m.M
	jy = Fn9639(m, c+1356, K, jx)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto bx
	}
	goto bj
bc:
	jt = *I(p.Add(a, v(u(c))+2796))
	Fn9058(m, jt)
	a = m.M
	eo = 0
	*I(p.Add(a, v(u(c))+2796)) = eo
	ep = *I(p.Add(a, v(u(c))+2732))
	if ep == eo {
		goto by
	}
	Fn54401(m, ep, 1)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+2732)) = 0
by:
	at = 0
	*I(p.Add(a, v(u(c))+2752)) = at
	*I(p.Add(a, v(u(c))+2672)) = at
	*I(p.Add(a, v(u(c))+2664)) = at
	*B(p.Add(a, v(u(c))+2748)) = b(at)
	*I(p.Add(a, v(u(c))+2792)) = at
	*I(p.Add(a, v(u(c))+2784)) = at
	*I(p.Add(a, v(u(c))+2744)) = 8
	Fn57561(m, c+1520)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto c
	}
	goto M
be:
	ja = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+-6)), 0, 1))))
	if ja&32 != 0 {
		goto U
	}
	ei = i(*H(p.Add(a, base.MemoryEA(m, v(u(E+-4)), 0, 2))))
	ej = 8
	if (ei<<(uint(ej)%32)|i(u(ei)>>(uint(ej)%32)))&2046 != 10 {
		K = 443029
		goto g
	}
	ek = *I(p.Add(a, v(u(a6))+24))
	el = 0
	jb = Fn57956(m, el, E, el, c+1352)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto c
	}
	aK = 882264
	jd = *I(p.Add(a, v(u(c))+1352))
	if jd != 8 {
		K = aK
		goto g
	}
	mW = *J(p.Add(a, v(u(d))+8))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(E+jb)), 0, 8)))
	ft = 56
	fu = 65280
	fv = 40
	fw = 16711680
	fx = 24
	fy = 4278190080
	fz = 8
	if mW != aa<<(uint(ft)%64)|aa&fu<<(uint(fv)%64)|(aa&fw<<(uint(fx)%64)|aa&fy<<(uint(fz)%64))|(j(v(aa)>>(uint(fz)%64))&fy|j(v(aa)>>(uint(fx)%64))&fw|(j(v(aa)>>(uint(fv)%64))&fu|j(v(aa)>>(uint(ft)%64)))) {
		K = 335605
		goto g
	}
	je = Fn57956(m, 0, E, 1, c+1352)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto c
	}
	jg = *I(p.Add(a, v(u(c))+1352))
	if jg != 4 {
		K = aK
		goto g
	}
	jh = Fn57956(m, 0, E, 2, c+1352)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto c
	}
	jj = *I(p.Add(a, v(u(c))+1352))
	if jj != 4 {
		K = aK
		goto g
	}
	a8 = E + jh
	jk = i(*B(p.Add(a, base.MemoryEA(m, v(u(a8)), 3, 1))))
	jl = i(*B(p.Add(a, v(u(a8))+2)))
	jm = i(*B(p.Add(a, v(u(a8))+1)))
	jn = i(*B(p.Add(a, u(a8))))
	jo = Fn57956(m, 0, E, 3, c+1352)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto c
	}
	em = *I(p.Add(a, v(u(c))+1352))
	if em == 6 {
		goto bz
	}
	if em != -1 {
		K = aK
		goto g
	}
bz:
	jq = Fn57956(m, 0, E, 4, c+1352)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto c
	}
	en = *I(p.Add(a, v(u(c))+1352))
	if en == 7 {
		goto bA
	}
	if en != -1 {
		K = aK
		goto g
	}
bA:
	if ek == 0 {
		cg = as
		goto y
	}
	js = *I(p.Add(a, v(u(d))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(ek+(a7-as)<<2)), 0, 4))) = js + jm*1572864 + jn*402653184 + jl*6144 + jk*24
	cg = as
	goto y
bx:
	m.ExcPending = 0
	m.G0 = c
	jA = Fn59017(m, cf)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	goto a
bB:
	L = ch
	goto P
Q:
	er = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	Fn59057(m, e, ag)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	if er != 0 {
		ag = er
		goto bl
	}
	goto bB
x:
	bc = Fn52838(m, c+1520, 1, 12033)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4))) = 11150416
	cj = bc + 4
	j3 = Fn9639(m, cj, 1524858, 11)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto z
	}
	j5 = Fn54262(m, cj, d+20)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto z
	}
	j7 = Fn9639(m, cj, 88822, 105)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto z
	}
	kc = Fn59015(m, bc)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto b
	}
	Fn53918(m, d, 0)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	r = 0
	goto q
w:
	if ba != 55 {
		goto br
	}
	goto x
z:
	j9 = i(m.ExcTag)
	mZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ka = Fn59015(m, bc)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto b
	}
	{
		m.ExcTag = u(j9)
		m.ExcVals[0] = v(mZ)
		m.ExcPending = 1
	}
	goto a
bt:
	eA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 1))) = b(eA)
	if l1 == eA {
		goto r
	}
	if aM&1048576 != 0 {
		goto r
	}
	if ba != 10 {
		goto bC
	}
	kt = *I(p.Add(a, v(u(d))+20))
	ku = Fn54326(m, kt, l2, l3)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	if ku == 10 {
		goto bD
	}
	bg = Fn52838(m, c+1520, 2, 12035)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4))) = 11150336
	ck = bg + 4
	kx = Fn9639(m, ck, 1524858, 11)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto A
	}
	kz = Fn54262(m, ck, d+20)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto A
	}
	kB = Fn9639(m, ck, 1228030, 96)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto A
	}
	kN = Fn59015(m, bg)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto b
	}
	Fn53918(m, d, 0)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	r = 0
	goto q
T:
	au = base.B2i32(u(ah) < 128) | base.B2i32(i(u(aM)>>8)&2047&16 == 0)
	goto n
bs:
	ey = 0
	if ex != 0 {
		au = ey
		goto n
	}
	ez = 0
	if base.B2i32(u(ah) < 128)|base.B2i32(ew == ez) == ez {
		au = ey
		goto n
	}
	goto T
p:
	kq = i(m.ExcTag)
	m0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	kr = Fn59015(m, be)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto b
	}
	{
		m.ExcTag = u(kq)
		m.ExcVals[0] = v(m0)
		m.ExcPending = 1
	}
	goto a
r:
	r = d
	goto q
bC:
	eB = 0
	eC = *I(p.Add(a, v(u(d))+100))
	if eC == eB {
		goto V
	}
	kJ = 0
	kK = *I(p.Add(a, base.MemoryEA(m, 0, 18514680, 4)))
	if kK == kJ {
		goto V
	}
	kL = i(*B(p.Add(a, base.MemoryEA(m, v(u(eC)), 32, 1))))
	if kL&64 != 0 {
		goto r
	}
V:
	Fn53918(m, d, 0)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	r = eB
	goto q
bD:
	Fn54275(m, d)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	Fn54272(m, d)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	kI = 0
	*B(p.Add(a, v(u(d))+160)) = b(kI)
	goto r
A:
	kD = i(m.ExcTag)
	m1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	kE = Fn59015(m, bg)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto b
	}
	{
		m.ExcTag = u(kD)
		m.ExcVals[0] = v(m1)
		m.ExcPending = 1
	}
	goto a
bw:
	kW = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 320, 4)))
	if kW == 0 {
		R = r
		goto h
	}
	kX = i(*B(p.Add(a, v(u(r))+49)))
	if kX&14 != 0 {
		goto bE
	}
	Fn54675(m, r)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	Fn54730(m, r)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	R = r
	goto h
bE:
	k0 = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514360, 1))))
	if k0 != 0 {
		R = r
		goto h
	}
	Fn54673(m, r)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	R = r
	goto h
bi:
	k8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+-6)), 0, 1))))
	if k8&32 != 0 {
		goto bF
	}
	eG = i(*H(p.Add(a, base.MemoryEA(m, v(u(o+-4)), 0, 2))))
	eH = 8
	if (eG<<(uint(eH)%32)|i(u(eG)>>(uint(eH)%32)))&2046 == 18 {
		goto bG
	}
	s = 442797
e:
	if s != 857234 {
		goto bH
	}
bF:
	bo = af + 1
	bp = ao
B:
	mb = Fn54206(m, c+2656, c+1520)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto b
	}
	a5 = a5 + 1
	af = bo
	ao = bp
	goto a1
bH:
	cs = Fn52838(m, c+1352, 1, 12020)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cs)), 0, 4))) = 11200404
	*I(p.Add(a, v(u(c))+1508)) = 1682
	*I(p.Add(a, v(u(c))+1504)) = 517262
	l6 = Fn9478(m, s)
	a = m.M
	l7 = Fn9639(m, c+1356, s, l6)
	a = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto bI
	}
	goto bg
bG:
	eI = 0
	k9 = Fn57956(m, eI, o, eI, c+1352)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto b
	}
	N = 799436
	lb = *I(p.Add(a, v(u(c))+1352))
	if lb != 8 {
		s = N
		goto e
	}
	m2 = *J(p.Add(a, v(u(d))+8))
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(o+k9)), 0, 8)))
	fA = 56
	fB = 65280
	fC = 40
	fD = 16711680
	fE = 24
	fF = 4278190080
	fG = 8
	if m2 != ab<<(uint(fA)%64)|ab&fB<<(uint(fC)%64)|(ab&fD<<(uint(fE)%64)|ab&fF<<(uint(fG)%64))|(j(v(ab)>>(uint(fG)%64))&fF|j(v(ab)>>(uint(fE)%64))&fD|(j(v(ab)>>(uint(fC)%64))&fB|j(v(ab)>>(uint(fA)%64)))) {
		s = 335545
		goto e
	}
	lc = Fn57956(m, 0, o, 1, c+1352)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto b
	}
	le = *I(p.Add(a, v(u(c))+1352))
	if le != 4 {
		s = N
		goto e
	}
	bh = o + lc
	lf = i(*B(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 1))))
	lg = i(*B(p.Add(a, base.MemoryEA(m, v(u(bh)), 1, 1))))
	lh = i(*B(p.Add(a, base.MemoryEA(m, v(u(bh)), 2, 1))))
	li = i(*B(p.Add(a, base.MemoryEA(m, v(u(bh)), 3, 1))))
	lj = Fn57956(m, 0, o, 2, c+1352)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto b
	}
	eJ = *I(p.Add(a, v(u(c))+1352))
	if eJ == 6 {
		goto bJ
	}
	if eJ != -1 {
		s = N
		goto e
	}
bJ:
	ll = Fn57956(m, 0, o, 3, c+1352)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto b
	}
	eK = *I(p.Add(a, v(u(c))+1352))
	if eK == 7 {
		goto bK
	}
	if eK != -1 {
		s = N
		goto e
	}
bK:
	ln = Fn57956(m, 0, o, 4, c+1352)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto b
	}
	eL = *I(p.Add(a, v(u(c))+1352))
	if u(eL+1) < 2 {
		s = N
		goto e
	}
	bi = Fn54315(m, e, o+ln, eL)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto b
	}
	lq = Fn57956(m, 0, o, 5, c+1352)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto b
	}
	ls = *I(p.Add(a, v(u(c))+1352))
	if ls != 4 {
		s = N
		goto e
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(o+lq)), 0, 4)))
	lt = Fn57956(m, 0, o, 6, c+1352)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto b
	}
	lv = *I(p.Add(a, v(u(c))+1352))
	if lv != 4 {
		s = N
		goto e
	}
	cm = 24
	eM = 65280
	cn = 8
	av = bj<<(uint(cm)%32) | bj&eM<<(uint(cn)%32) | (i(u(bj)>>(uint(cn)%32))&eM | i(u(bj)>>(uint(cm)%32)))
	bk = o + lt
	eN = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk)), 2, 1))))
	lw = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk)), 3, 1))))
	lx = i(*B(p.Add(a, v(u(bk))+1)))
	ly = i(*B(p.Add(a, u(bk))))
	eO = lx<<16 | ly<<(uint(cm)%32)
	co = eN<<(uint(cn)%32) | lw | eO
	if eO&2147418112 != 0 {
		aN = co
		goto W
	}
	if u(av) < 6 {
		goto bL
	}
	if 1 < u(av+-12) {
		aN = co
		goto W
	}
bL:
	if u(av+-3) < 2 {
		goto X
	}
	if base.B2i32(av == 5)&i(u(eN&4)>>2) == 1 {
		goto X
	}
	lz = *I(p.Add(a, base.MemoryEA(m, 0, 18407348, 4)))
	eP = lz
bM:
	lA = Fn54297(m, co, eP)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto b
	}
	aN = lA
W:
	eQ = lg<<16 | lf<<24
	eR = lh<<8 | li
	eS = aN & 8192
	if eS != 0 {
		goto Y
	}
	lC = *I(p.Add(a, v(u(d))+52))
	if lC&1023 == eR|eQ {
		goto Y
	}
	s = 335467
	goto e
X:
	eP = 63
	goto bM
Y:
	lD = Fn57956(m, 0, o, 7, c+1352)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto b
	}
	lF = *I(p.Add(a, v(u(c))+1352))
	if lF != 4 {
		s = N
		goto e
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(o+lD)), 0, 4)))
	lG = Fn57956(m, 0, o, 8, c+1352)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto b
	}
	lI = *I(p.Add(a, v(u(c))+1352))
	if lI != 4 {
		s = N
		goto e
	}
	eT = 24
	eU = 65280
	eV = 8
	eW = bl<<(uint(eT)%32) | bl&eU<<(uint(eV)%32) | (i(u(bl)>>(uint(eV)%32))&eU | i(u(bl)>>(uint(eT)%32)))
	if eS != 0 {
		goto bN
	}
	eX = 1
	eY = 255
	Fn59046(m, d, e, bi, av, aN, eW, eX, -1, eY, eY)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto b
	}
	cp = eX
bO:
	cq = ao + cp
	if bi == 0 {
		bo = af
		bp = cq
		goto B
	}
	e2 = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	lM = *I(p.Add(a, base.MemoryEA(m, v(u(e2)), 112, 4)))
	lN = *I(p.Add(a, base.MemoryEA(m, v(u(lM)), 32, 4)))
	lO = m.T0[lN].(func(*base.Module, i, i, i) i)(m, e2, bi, 967292)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto b
	}
	if base.B2i32(lO == 0)&cp != 1 {
		bo = af
		bp = cq
		goto B
	}
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 320, 4)))
	if cr != 0 {
		bn = cr
		goto Z
	}
	lQ = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514360, 1))))
	if lQ&1 != 0 {
		bn = cr
		goto Z
	}
	lR = Fn54806(m, d)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto b
	}
	*I(p.Add(a, v(u(d))+320)) = lR
	Fn54673(m, d)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto b
	}
	lU = *I(p.Add(a, v(u(d))+320))
	bn = lU
Z:
	lV = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 48, 4)))
	if lV == -1 {
		goto bP
	}
	Fn58989(m, 982951, 517262, 1714)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto b
	}
	goto m
bN:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(o+lG)), 0, 4)))
	eZ = 24
	e0 = 65280
	e1 = 8
	lK = Fn54263(m, d, e, bi, av, aN, eW, eR, bm<<(uint(eZ)%32)|bm&e0<<(uint(e1)%32)|(i(u(bm)>>(uint(e1)%32))&e0|i(u(bm)>>(uint(eZ)%32))), 1)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto b
	}
	cp = base.B2i32(eQ == 0)
	goto bO
bP:
	lX = *I(p.Add(a, v(u(d))+64))
	e3 = a5 - af
	lY = i(*B(p.Add(a, base.MemoryEA(m, v(u(lX+e3*24)), 4, 1))))
	if lY&3 == 0 {
		goto bQ
	}
	lZ = *I(p.Add(a, v(u(d))+48))
	*I(p.Add(a, v(u(d))+48)) = lZ&-2561 | 512
bQ:
	*I(p.Add(a, v(u(bn))+48)) = e3
	bo = af
	bp = cq
	goto B
bI:
	m.ExcPending = 0
	m.G0 = c
	l9 = Fn59017(m, cs)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	mo = i(m.ExcTag)
	m4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	mp = Fn59015(m, bq)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	{
		m.ExcTag = u(mo)
		m.ExcVals[0] = v(m4)
		m.ExcPending = 1
	}
	goto a
}
func Fn54323(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bc, c, e, bd, af, A, be, Q, bf, bg, bh, bi, bj, bk, bl, bm i
	var bn, ag, bo, R, T, bp, bq, br, ah, l, ai, bs, bt, aj, bu, ak i
	var al, bv, bw, bx, by, bz, am, f, bA, an, V, bB, bC, bD, ao, bE i
	var bF, bG, bH, ap, W, bI, X, aq, bJ, ar, as, at, bK, bL, d, Y i
	var q, au, av, bM, bN, bO, aw, ax, bP, bQ, bR, bS, ay, bT, w, az i
	var aA, bU, bV, bW, bX, C, aB, aC, aD, aE, bY, bZ, x, D, b0, aF i
	var r, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, aG, cb, cc, aH, E i
	var cd, ce, cf, aI, cg, ch, F, y, z, ci, cj, ck, cl, G, cm, K i
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, aJ, aK i
	var cB, aL, cC, cD, aM, cE, Z, cF, aN, aO, n, cG, cH, o, cI, aP i
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, aQ, cS, cT, aR, cU, L, cV i
	var N, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da i
	var db, dc, dd, de, df, s, aS, dg, aT, O, aU, dh, di, dj, aV, aW i
	var aX, P, aY, aZ, a0, aa, a1, a2, a3, ab, ac, ad, a4, a5, a6, a7 i
	var a8, dk, dl, dm, dn, do, dp, dq, a9, dr, ds, dt, du, dv, dw i
	var dx, t, ae, ba, g, dy, dz, dA, dB, dC, dD, bb, dE j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bf, bh, bj, bm, bs, bv, bM, bP, b5, b8, ce, cg, cn, cp, cr, cu
	_, _, _, _, _, _, _, _, _, _ = cx, cz, cW, cY, c0, c3, c6, c8, dh, du
	bc = m.G0
	c = bc - 1344
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if e == 0 {
		goto d
	}
	if u(e+51200015) < 399999 {
		goto d
	}
	bd = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if e == bd {
		goto d
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if af&8192 == 0 {
		goto q
	}
	A = Fn52838(m, c+208, 2, 12029)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 11150336
	Q = A + 4
	bf = Fn9639(m, Q, 1523878, 21)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto i
	}
	bh = Fn54262(m, Q, l0+20)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto i
	}
	bj = Fn9639(m, Q, 1335297, 21)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto i
	}
	du = Fn59015(m, A)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto e
	}
	dw = *I(p.Add(a, v(u(l0))+48))
	*I(p.Add(a, v(u(l0))+48)) = dw | 1048576
d:
	m.G0 = c + 1344
	return
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 0
	if af&128 == 0 {
		goto r
	}
	if e != -2 {
		goto s
	}
	ag = *I(p.Add(a, k[3]))
	bo = Fn9478(m, ag)
	a = m.M
	R = bo + 1
	T = Fn9055(m, R)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if R == 0 {
		F = T
		goto k
	}
	base.MemoryCopy(m, T, ag, R)
	F = T
k:
	y = F
	z = F
j:
	ci = *I(p.Add(a, v(u(l0))+36))
	cj = Fn53477(m, ci, y, 0, 1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		goto t
	}
	a9 = z
u:
	Fn9058(m, a9)
	a = m.M
	dr = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < dr {
		goto d
	}
	ds = *I(p.Add(a, v(u(c))+24))
	dt = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, ds, dt&2147483647)
	a = m.M
	goto d
e:
	return
i:
	bl = i(m.ExcTag)
	dx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bm = Fn59015(m, A)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto e
	}
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(dx)
		m.ExcPending = 1
	}
	goto e
v:
	if dk == 10 {
		goto w
	}
	dq = *I(p.Add(a, v(u(l0))+48))
	*I(p.Add(a, v(u(l0))+48)) = dq | 1048576
w:
	Fn9058(m, z)
	a = m.M
	a9 = s
	goto u
a:
	dm = i(m.ExcTag)
	dE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dn = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < dn {
		goto x
	}
	do = *I(p.Add(a, v(u(c))+24))
	dp = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, do, dp&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(dm)
		m.ExcVals[0] = v(dE)
		m.ExcPending = 1
	}
	goto e
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cg = Fn53157(m, c+208)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	F = aI
	goto k
y:
	E = Fn9055(m, 34)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if E == 0 {
		y = bq
		z = 0
		goto j
	}
	*I(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, v(u(c))+16)) = 11154512
	ce = Fn9424(m, E, 47702, c+16)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	y = E
	z = E
	goto j
r:
	b7 = *I(p.Add(a, v(u(l0))+20))
	b8 = Fn7951(m, c+24, b7)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn54122(m, c+24)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aG = 0
	cb = *I(p.Add(a, v(u(c))+24))
	cc = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if cc < aG {
		goto z
	}
	aH = c + 24
A:
	y = aH
	z = aG
	goto j
s:
	bq = 0
	br = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514985, 1))))
	if br != 1 {
		goto y
	}
	ah = c + 216
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8))) = t
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 4))) = l
	ai = c + 228
	*I(p.Add(a, u(ah))) = ai
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 748, 4))) = l
	*J(p.Add(a, v(u(c))+740)) = t
	*I(p.Add(a, v(u(c))+212)) = ai
	bs = 220
	bt = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(220), 4)))))
	aj = 1
	bu = bt + aj
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(220), 4))), u(bu))
	ak = c + 760
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c+768)), 0, 4))) = l
	al = c + 772
	*I(p.Add(a, u(ak))) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 752, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1292, 4))) = l
	*J(p.Add(a, v(u(c))+1284)) = t
	*I(p.Add(a, v(u(c))+756)) = al
	bv = 764
	bw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(764), 4)))))
	bx = bw + aj
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(764), 4))), u(bx))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1300, 4))) = l
	*B(p.Add(a, v(u(c))+1298)) = b(l)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1312, 4))) = l
	base.MemoryFill(m, c+48, i(0), i(63))
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = ae
	by = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+140)), 0, 1))) = b(by)
	*J(p.Add(a, v(u(c))+112)) = ae
	*J(p.Add(a, v(u(c))+132)) = ae
	bz = 1
	*B(p.Add(a, v(u(c))+128)) = b(bz)
	base.MemoryFill(m, c+144, i(0), i(60))
	am = 0
	f = Fn59055(m, am, 1024, am)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	if f == 0 {
		goto B
	}
	an = f + 16
	ba = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = ba
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = ba
	V = f + 24
	bB = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = bB
	*I(p.Add(a, u(an))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = f
	bC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4)))))
	bD = bC + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4))), u(bD))
B:
	ao = Fn54009(m, 807019, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	if ao != 0 {
		goto C
	}
	bF = 0
	bG = i(*B(p.Add(a, k[4])))
	if bG != 1 {
		aI = bF
		goto m
	}
	Fn58989(m, 293631, 517262, 1089)
	a = m.M
	bH = m.ExcPending
	if bH == 0 {
		goto l
	}
b:
	b4 = i(m.ExcTag)
	dz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b5 = Fn53157(m, c+208)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	{
		m.ExcTag = u(b4)
		m.ExcVals[0] = v(dz)
		m.ExcPending = 1
	}
	goto a
C:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 100, 4)))
	W = Fn54309(m, f)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	aq = Fn54317(m, f)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	ar = 24
	as = 65280
	at = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4))) = e<<(uint(ar)%32) | e&as<<(uint(at)%32) | (i(u(e)>>(uint(at)%32))&as | i(u(e)>>(uint(ar)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = 4
	bK = 0
	*B(p.Add(a, v(u(X))+4)) = b(bK)
	*I(p.Add(a, u(X))) = aq
	Fn53946(m, W, ap, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	d = c + 208
	Y = 1
	q = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = g
	au = c + 760
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(Y)
	*I(p.Add(a, v(u(d))+1084)) = q
	*J(p.Add(a, v(u(d))+1076)) = g
	av = c + 772
	*I(p.Add(a, v(u(d))+548)) = av
	*I(p.Add(a, base.MemoryEA(m, v(u(c+768)), 0, 4))) = q
	*I(p.Add(a, u(au))) = av
	bM = 556
	bN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	bO = bN + Y
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(bO))
	*J(p.Add(a, u(d))) = g
	aw = c + 216
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = g
	*I(p.Add(a, v(u(d))+540)) = q
	*J(p.Add(a, v(u(d))+532)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 4))) = q
	ax = c + 228
	*I(p.Add(a, v(u(d))+4)) = ax
	*I(p.Add(a, u(aw))) = ax
	bP = 12
	bQ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	bR = bQ + Y
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(bR))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = g
	*H(p.Add(a, v(u(d))+1088)) = h(q)
	*B(p.Add(a, v(u(d))+1090)) = b(q)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*I(p.Add(a, v(u(c))+40)) = 1113
	*I(p.Add(a, v(u(c))+36)) = 517262
	dy = *J(p.Add(a, v(u(c))+36))
	*J(p.Add(a, v(u(c))+8)) = dy
	Fn54339(m, c+48, ap, W, 2, 1, c+208, c+8)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	ay = 0
	bT = *I(p.Add(a, k[0]))
	w = *I(p.Add(a, v(u(c))+56))
	az = (bT + -1) & w
	switch az + -99 {
	case 0, 2:
		r = ay
		goto c
	default:
	}
	if az&-5 == 112 {
		r = ay
		goto c
	}
	aA = 0
	bU = Fn57956(m, aA, w, aA, c+44)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	bW = *I(p.Add(a, v(u(c))+44))
	if bW == 4 {
		goto D
	}
	Fn58989(m, 1056917, 517262, 1121)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	goto l
c:
	Fn54310(m, c+48)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	Fn57561(m, c+208)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	Fn54311(m, f)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	aI = r
	goto m
D:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(w+bU)), 0, 4)))
	aB = 24
	aC = 65280
	aD = 8
	if e != C<<(uint(aB)%32)|C&aC<<(uint(aD)%32)|(i(u(C)>>(uint(aD)%32))&aC|i(u(C)>>(uint(aB)%32))) {
		r = 0
		goto c
	}
	aE = 0
	bY = Fn57956(m, aE, w, 3, c+44)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(c))+44))
	if x < 1 {
		r = aE
		goto c
	}
	D = Fn9055(m, x+1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	aF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(D+x)), 0, 1))) = b(aF)
	if x == aF {
		r = D
		goto c
	}
	base.MemoryCopy(m, D, w+bY, x)
	r = D
	goto c
z:
	aH = cb
	goto A
t:
	if l1&8 != 0 {
		goto n
	}
	cl = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514360, 1))))
	if cl&1 != 0 {
		goto n
	}
	G = Fn52838(m, c+208, 1, 12030)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 11150416
	K = G + 4
	cn = Fn9639(m, K, 1523841, 36)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto f
	}
	cp = Fn54262(m, K, l0+20)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto f
	}
	cr = Fn9639(m, K, 1527886, 63)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto f
	}
	ct = *I(p.Add(a, v(u(l0))+36))
	cu = Fn8119(m, K, ct)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto f
	}
	cz = Fn59015(m, G)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
n:
	aJ = *I(p.Add(a, v(u(l0))+48))
	if aJ&64 == 0 {
		goto E
	}
	aK = *I(p.Add(a, v(u(l0))+28))
	if aK != 0 {
		aO = aK
		goto F
	}
	cB = *I(p.Add(a, v(u(l0))+36))
	aL = Fn53405(m, cB)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if aL != 0 {
		Z = aL
		goto G
	}
	cD = *I(p.Add(a, v(u(l0))+36))
	aM = Fn54316(m, cD)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if aM == 0 {
		goto H
	}
	Z = aM
G:
	Fn54318(m, l0, Z)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	Fn9058(m, Z)
	a = m.M
H:
	aN = *I(p.Add(a, v(u(l0))+28))
	if aN == 0 {
		goto o
	}
	aO = aN
F:
	n = Fn9646(m, c+208, aO)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *I(p.Add(a, v(u(l0))+20))
	o = Fn9646(m, c+48, cH)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto p
	}
	aP = Fn53440(m, n, o, 1, 0)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto I
	}
	da = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < da {
		goto J
	}
	db = *I(p.Add(a, u(o)))
	dc = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, db, dc&2147483647)
	a = m.M
J:
	dd = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < dd {
		s = aP
		goto g
	}
	de = *I(p.Add(a, u(n)))
	df = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, de, df&2147483647)
	a = m.M
	s = aP
g:
	aS = 1
	dg = *I(p.Add(a, v(u(l0))+36))
	aT = *I(p.Add(a, v(u(l0))+48))
	O = aT & 255
	aU = i(u(O)>>(uint(aS)%32)) & 15
	if aU != 0 {
		goto K
	}
	bb = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	aX = base.I32_wrap_i64(bb) & 131071
	P = base.I32_wrap_i64(j(v(bb) >> 32))
L:
	aY = O & 32
	if O&128 != 0 {
		goto M
	}
	aZ = i(u(aY) >> 5)
N:
	a0 = P & 131071
	if a0 == 16384 {
		ab = 0
		goto O
	}
	aa = 10
	a1 = 0
P:
	a2 = a1 + 64
	a3 = 1
	if u(a3<<(uint(aa)%32)) < u(a0) {
		aa = aa + a3
		a1 = a2
		goto P
	}
	ab = a2
O:
	if aZ != 0 {
		goto Q
	}
	ac = ab
R:
	if P&131072 == 0 {
		a7 = ac
		goto S
	}
	ad = 10
	a4 = 0
T:
	a5 = a4 + 2
	a6 = 1
	if u(a6<<(uint(ad)%32)) < u(aX) {
		ad = ad + a6
		a4 = a5
		goto T
	}
	a7 = a5 | ac
S:
	a8 = 1
	dk = Fn53472(m, aS, 4, dg, i(u(aT)>>3)&8192|(a7|O<<4&3072), y, s, a8, a8)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto v
f:
	cw = i(m.ExcTag)
	dA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cx = Fn59015(m, G)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	{
		m.ExcTag = u(cw)
		m.ExcVals[0] = v(dA)
		m.ExcPending = 1
	}
	goto a
o:
	s = 0
	goto g
E:
	aQ = 0
	if aJ&128 == aQ {
		s = aQ
		goto g
	}
	Fn54319(m, l0)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *I(p.Add(a, v(u(l0))+36))
	aR = Fn54316(m, cT)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if aR != 0 {
		s = aR
		goto g
	}
	L = Fn52838(m, c+208, 2, 12031)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 11150336
	N = L + 4
	cW = Fn9639(m, N, 1523590, 38)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto h
	}
	cY = Fn54262(m, N, l0+20)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto h
	}
	c0 = Fn9639(m, N, 1535411, 11)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto h
	}
	c2 = *I(p.Add(a, v(u(l0))+36))
	c3 = Fn8119(m, N, c2)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto h
	}
	c8 = Fn59015(m, L)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto o
p:
	cO = i(m.ExcTag)
	dC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cP = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < cP {
		goto U
	}
	cQ = *I(p.Add(a, u(n)))
	cR = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, cQ, cR&2147483647)
	a = m.M
U:
	{
		m.ExcTag = u(cO)
		m.ExcVals[0] = v(dC)
		m.ExcPending = 1
	}
	goto a
I:
	cK = i(m.ExcTag)
	dB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cL = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < cL {
		goto V
	}
	cM = *I(p.Add(a, u(o)))
	cN = *I(p.Add(a, v(u(o))+8))
	Fn9018(m, cM, cN&2147483647)
	a = m.M
V:
	{
		m.ExcTag = u(cK)
		m.ExcVals[0] = v(dB)
		m.ExcPending = 1
	}
	goto p
h:
	c5 = i(m.ExcTag)
	dD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c6 = Fn59015(m, L)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	{
		m.ExcTag = u(c5)
		m.ExcVals[0] = v(dD)
		m.ExcPending = 1
	}
	goto a
K:
	dh = 0
	di = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	dj = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	aV = (di | dj<<16) & 131071
	if aV != 0 {
		goto W
	}
	aW = 147456
X:
	aX = i(512) << (uint(aU) % 32) & 130048
	P = aW
	goto L
W:
	aW = aV | 131072
	goto X
M:
	aZ = base.B2i32(aY != 0) & i(u(P&131072)>>17)
	goto N
Q:
	ac = ab | 33
	goto R
}
func Fn54324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cy, c, cz, cA, aY, A, aZ, cB, cC, a0, cD, a1, a2, cE, cF, cG i
	var f, ap, G, a3, a4, cH, cI, cJ, a5, a6, cK, cL, cM, cN, cO, a7 i
	var aq, a8, a9, cP, cQ, ar, as, q, at, ba, au, cR, cS, av, aw, W i
	var cT, cU, cV, X, C, R, bb, bc, cW, e, bd, cX, Y, cY, ax, cZ i
	var c0, c1, c2, c3, c4, c5, c6, c7, be, c8, c9, da, db, dc, ay, bf i
	var bg, dd, de, bh, df, az, bi, dg, dh, r, di, dj, dk, dl, dm, dn i
	var bj, do, dp, bk, dq, dr, D, aA, bl, bm, aB, ds, dt, aC, aD, K i
	var bn, du, dv, dw, Z, dx, dy, dz, aa, dA, dB, dC, bo, dD, dE, dF i
	var dG, ab, dH, dI, dJ, dK, dL, dM, dN, dO, aE, dP, S, ac, ad, ae i
	var d, dQ, af, bp, bq, br, bs, bt, aF, dR, dS, dT, bu, aG, dU, dV i
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, aH, d9, ea i
	var eb, bv, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, ag, bw, en i
	var eo, ep, ah, ai, eq, aj, er, es, et, eu, ev, ew, ex, bx, ey, ez i
	var eA, eB, eC, eD, eE, eF, eG, ak, eH, by, eI, eJ, aI, eK, eL, eM i
	var eN, eO, bz, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1 i
	var e2, e3, bA, E, e4, e5, bB, e6, e7, e8, e9, g, aJ, L, bC, bD i
	var fa, fb, fc, bE, bF, fd, fe, ff, fg, fh, bG, aK, bH, bI, fi, fj i
	var aL, aM, s, aN, bJ, aO, fk, fl, aP, aQ, al, fm, fn, fo, aR, fp i
	var fq, n, bK, fr, fs, bL, bM, bN, ft, fu, T, fv, fw, fx, fy, fz i
	var am, fA, fB, bO, bP, fC, bQ, fD, bR, fE, fF, bS, fG, fH, bT, fI i
	var fJ, bU, fK, fL, bV, bW, bX, fM, aS, bY, aT, bZ, b0, b1, fN, b2 i
	var fO, b3, b4, fP, o, aU, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ i
	var f0, f1, b5, b6, f2, N, f3, f4, f5, f6, f7, f8, f9, an, ga, gb i
	var gc, gd, ge, gf, b7, gg, b8, gh, gi, gj, gk, gl, gm, gn, gp, gq i
	var l, aV, gr, gs, gt, gu, gv, gw, gx, gy, ao, gz, V, gA, gB, gC i
	var gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, b9, gQ, gR i
	var ca, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, F, g3, cb, cc i
	var g4, O, g5, g6, g7, g8, g9, ha i
	var aW, P, t, hb, hc, w, cd, ce, cf, cg, ch, ci, cj, hd, he, hf j
	var hg, x, hh, ck, cl, cm, cn, co, cp, cq, hi, hj, hk, hl, hm, hn j
	var aX, Q, y, ho, hp, z, cr, cs, ct, cu, cv, cw, cx, hq, hr, hs j
	var ht, hu, hv, hw, hx, hy j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cB, cE, cH, cK, cZ, c1, c3, c6, dm, do, dS, dV, dX, dZ, d2, d4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ea, ed, ef, ei, ek, er, eu, ew, ez, eB, eE, eI, eL, eN, eP, eS
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e4, e7, fa, fd, fE, fG, fS, fV, fX, fZ, f5, f7, ge, gk, gn, gt
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = gw, gA, gC, gE, gG, gI, gL, gT, gV, gX, gZ, g1, g7, g9
	cy = m.G0
	c = cy - 2800
	m.G0 = c
	base.MemoryFill(m, c+1184, i(0), i(63))
	aW = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1256)), 0, 8))) = aW
	cz = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1276)), 0, 1))) = b(cz)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1248, 8))) = aW
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1268, 8))) = aW
	cA = 1
	*B(p.Add(a, v(u(c))+1264)) = b(cA)
	base.MemoryFill(m, c+1280, i(0), i(60))
	aY = c + 56
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8))) = P
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = A
	aZ = c + 68
	*I(p.Add(a, u(aY))) = aZ
	*J(p.Add(a, v(u(c))+48)) = P
	*I(p.Add(a, v(u(c))+588)) = A
	*J(p.Add(a, v(u(c))+580)) = P
	*I(p.Add(a, v(u(c))+52)) = aZ
	cB = 60
	cC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(60), 4)))))
	a0 = 1
	cD = cC + a0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(60), 4))), u(cD))
	a1 = c + 600
	*J(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(c+608)), 0, 4))) = A
	a2 = c + 612
	*I(p.Add(a, u(a1))) = a2
	*J(p.Add(a, v(u(c))+592)) = P
	*I(p.Add(a, v(u(c))+1132)) = A
	*J(p.Add(a, v(u(c))+1124)) = P
	*I(p.Add(a, v(u(c))+596)) = a2
	cE = 604
	cF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(604), 4)))))
	cG = cF + a0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(604), 4))), u(cG))
	*I(p.Add(a, v(u(c))+1140)) = A
	*B(p.Add(a, v(u(c))+1138)) = b(A)
	*I(p.Add(a, v(u(c))+1152)) = A
	f = c + 48
	ap = 1
	G = 0
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 544, 8))) = t
	a3 = c + 600
	*J(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 1120, 8))) = t
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1128, 1))) = b(ap)
	*I(p.Add(a, v(u(f))+1084)) = G
	*J(p.Add(a, v(u(f))+1076)) = t
	a4 = c + 612
	*I(p.Add(a, v(u(f))+548)) = a4
	*I(p.Add(a, base.MemoryEA(m, v(u(c+608)), 0, 4))) = G
	*I(p.Add(a, u(a3))) = a4
	cH = 556
	cI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(556), 4)))))
	cJ = cI + ap
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(556), 4))), u(cJ))
	*J(p.Add(a, u(f))) = t
	a5 = c + 56
	*J(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 8))) = t
	*I(p.Add(a, v(u(f))+540)) = G
	*J(p.Add(a, v(u(f))+532)) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = G
	a6 = c + 68
	*I(p.Add(a, v(u(f))+4)) = a6
	*I(p.Add(a, u(a5))) = a6
	cK = 12
	cL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4)))))
	cM = cL + ap
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4))), u(cM))
	*J(p.Add(a, v(u(f))+1104)) = 12231
	*J(p.Add(a, v(u(f))+1096)) = t
	*H(p.Add(a, v(u(f))+1088)) = h(G)
	*B(p.Add(a, v(u(f))+1090)) = b(G)
	*I(p.Add(a, v(u(f))+1112)) = f
	Fn57559(m, f)
	a = m.M
	cN = Fn54009(m, 802077, 0)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 100, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 40, 4)))
	hb = j(*U(p.Add(a, v(u(aq))+28)))
	if v(base.I64_extend_i32_u(a8)+48) <= v(hb) {
		ar = aq
		as = a8
		goto F
	}
	a9 = Fn59052(m, l1, 48)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 40, 4)))
	ar = a9
	as = cQ
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 40, 4))) = as + 48
	q = ar + as
	base.MemoryFill(m, q, i(0), i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = q + 28
	*I(p.Add(a, v(u(q))+2)) = 65537
	at = *I(p.Add(a, v(u(l1))+20))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 40, 4)))
	hc = j(*U(p.Add(a, v(u(at))+28)))
	if v(base.I64_extend_i32_u(ba)+8) <= v(hc) {
		av = at
		aw = ba
		goto v
	}
	au = Fn59052(m, l1, 8)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if au != 0 {
		goto G
	}
	W = 0
H:
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	cd = 56
	ce = 65280
	cf = 40
	cg = 16711680
	ch = 24
	ci = 4278190080
	cj = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = w<<(uint(cd)%64) | w&ce<<(uint(cf)%64) | (w&cg<<(uint(ch)%64) | w&ci<<(uint(cj)%64)) | (j(v(w)>>(uint(cj)%64))&ci | j(v(w)>>(uint(ch)%64))&cg | (j(v(w)>>(uint(cf)%64))&ce | j(v(w)>>(uint(cd)%64))))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 36, 4))) = 8
	cT = 0
	*B(p.Add(a, v(u(q))+32)) = b(cT)
	*I(p.Add(a, v(u(q))+28)) = W
	Fn53946(m, q, a7, 1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+44)) = 1852
	*I(p.Add(a, v(u(c))+40)) = 517262
	hd = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+24)) = hd
	Fn54339(m, c+1184, a7, q, 2, 1, c+48, c+24)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	X = l2 & 2
	C = l0 + 20
	R = c + 1508
	bb = c + 2068
	bc = c + 1524
I:
	cW = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	e = *I(p.Add(a, v(u(c))+1192))
	bd = (cW + -1) & e
	switch bd + -99 {
	case 0, 2:
		goto J
	default:
	}
	if bd&-5 != 112 {
		goto K
	}
J:
	if X != 0 {
		goto l
	}
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if cX != 0 {
		goto l
	}
	Y = Fn52838(m, c+1504, 2, 12022)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = 11150336
	ax = Y + 4
	cZ = Fn9639(m, ax, 1524839, 18)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto o
	}
	c1 = Fn54262(m, ax, C)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto o
	}
	c3 = Fn9639(m, ax, 1098729, 62)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto o
	}
	g1 = Fn59015(m, Y)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
w:
	F = 39
e:
	g3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1324, 4)))
	Fn9058(m, g3)
	a = m.M
	cb = 0
	*I(p.Add(a, v(u(c))+1324)) = cb
	cc = *I(p.Add(a, v(u(c))+1260))
	if cc == cb {
		goto L
	}
	Fn54401(m, cc, 1)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+1260)) = 0
L:
	O = 0
	*I(p.Add(a, v(u(c))+1280)) = O
	*I(p.Add(a, v(u(c))+1200)) = O
	*I(p.Add(a, v(u(c))+1192)) = O
	*B(p.Add(a, v(u(c))+1276)) = b(O)
	*I(p.Add(a, v(u(c))+1320)) = O
	*I(p.Add(a, v(u(c))+1312)) = O
	*I(p.Add(a, v(u(c))+1272)) = 8
	Fn57561(m, c+48)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	g9 = Fn53157(m, c+48)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto x
	}
	m.G0 = c + 2800
	return F
a:
	g6 = i(m.ExcTag)
	hy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	g7 = Fn53157(m, c+48)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto x
	}
	{
		m.ExcTag = u(g6)
		m.ExcVals[0] = v(hy)
		m.ExcPending = 1
	}
x:
	return 0
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 40, 4))) = aw + 8
	W = av + aw
	goto H
G:
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 40, 4)))
	av = au
	aw = cS
	goto v
f:
	gZ = Fn54206(m, c+1184, c+48)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	goto I
M:
	gX = Fn59015(m, aV)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	if X == 0 {
		goto w
	}
	goto f
N:
	gV = Fn59015(m, ao)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	goto w
p:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4)))
	if gN == 0 {
		goto O
	}
	gO = Fn53981(m, l0, 762230, 1)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+96)) = gO
O:
	b9 = 10
	gQ = i(*B(p.Add(a, v(u(l0))+49)))
	if gQ&4 == 0 {
		F = b9
		goto e
	}
	gR = *I(p.Add(a, v(u(l0))+320))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(gR)), 52, 4)))
	if ca != 0 {
		goto P
	}
	Fn58989(m, 205482, 517262, 2018)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	goto p
K:
	if l2&8 == 0 {
		goto q
	}
	be = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 2))))
	if 1 < u((i(u(be)>>9)|be<<7)&1023+-9) {
		goto q
	}
	c8 = Fn57956(m, 0, e, 4, c+1504)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1504, 4)))
	if da == -1 {
		goto q
	}
	db = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+c8)), 0, 1))))
	if db == 255 {
		goto f
	}
q:
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-6)), 0, 1))))
	if dc&32 != 0 {
		goto f
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bf = 50
	bg = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 2))))
	switch (i(u(bg)>>9)|bg<<7)&1023 + -9 {
	case 0:
		az = bf
		goto r
	case 1:
		goto Q
	default:
		l = 442843
	}
c:
	if l == 335575 {
		goto y
	}
	if l == 802053 {
		goto f
	}
	aV = Fn52838(m, c+1504, 1, 12024)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4))) = 11150416
	gs = Fn9478(m, l)
	a = m.M
	gt = Fn9639(m, R, l, gs)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto R
	}
	goto M
o:
	c5 = i(m.ExcTag)
	he = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	c6 = Fn59015(m, Y)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	{
		m.ExcTag = u(c5)
		m.ExcVals[0] = v(he)
		m.ExcPending = 1
	}
	goto a
y:
	if X != 0 {
		goto l
	}
	gy = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if gy != 0 {
		goto l
	}
	ao = Fn52838(m, c+1504, 2, 12023)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = 11150336
	V = ao + 4
	gA = Fn9639(m, V, 1523219, 45)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto i
	}
	gC = Fn54262(m, V, C)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto i
	}
	gE = Fn9639(m, V, 1539209, 33)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto i
	}
	gG = Fn9639(m, V, 335575, 29)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto i
	}
	gI = Fn9639(m, V, 1191296, 83)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto i
	}
	goto N
z:
	if ag&2048 == 0 {
		ah = ag
		goto s
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if bw&1024 != 0 {
		ah = ag
		goto s
	}
	en = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4)))
	if en != 0 {
		goto S
	}
	Fn58989(m, 205382, 517262, 1960)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto p
T:
	d4 = Fn59015(m, aF)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if X != 0 {
		goto t
	}
	d6 = i(*B(p.Add(a, k[5])))
	if d6&1 != 0 {
		goto t
	}
	d7 = i(*B(p.Add(a, v(u(d))+32)))
	if d7&64 == 0 {
		goto t
	}
	Fn54284(m, d)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	F = 55
	goto e
r:
	bi = 0
	dg = Fn57956(m, bi, e, bi, c+2640)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	r = 801966
	di = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 2640, 4)))
	if di != 8 {
		l = r
		goto c
	}
	hf = *J(p.Add(a, base.MemoryEA(m, v(u(e+dg)), 0, 8)))
	hg = *J(p.Add(a, u(W)))
	if hf != hg {
		goto y
	}
	dj = Fn57956(m, 0, e, 1, c+2640)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *I(p.Add(a, v(u(c))+2640))
	if dl != 8 {
		l = r
		goto c
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(e+dj)), 0, 8)))
	dm = Fn57956(m, 0, e, 2, c+2640)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bj = *I(p.Add(a, v(u(c))+2640))
	if bj == 6 {
		goto U
	}
	if bj != -1 {
		l = r
		goto c
	}
U:
	do = Fn57956(m, 0, e, 3, c+2640)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bk = *I(p.Add(a, v(u(c))+2640))
	if bk == 7 {
		goto V
	}
	if bk != -1 {
		l = r
		goto c
	}
V:
	dq = Fn57956(m, 0, e, 4, c+1344)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(c))+1344))
	if D == -1 {
		l = r
		goto c
	}
	aA = *I(p.Add(a, v(u(l1))+20))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 40, 4)))
	bm = D&-8 + 8
	hh = j(*U(p.Add(a, v(u(aA))+28)))
	if v(base.I64_extend_i32_u(bl)+base.I64_extend_i32_u(bm)) <= v(hh) {
		aC = aA
		aD = bl
		goto A
	}
	aB = Fn59052(m, l1, D+1)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if aB != 0 {
		goto W
	}
	K = 0
X:
	bn = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(K+D)), 0, 1))) = b(bn)
	if D == bn {
		goto B
	}
	if D == 0 {
		goto B
	}
	base.MemoryCopy(m, K, e+dq, D)
B:
	du = Fn57956(m, 0, e, 5, c+2640)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = *I(p.Add(a, v(u(c))+2640))
	if dw != 4 {
		l = r
		goto c
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e+du)), 0, 4)))
	dx = Fn57956(m, 0, e, 6, c+2640)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = *I(p.Add(a, v(u(c))+2640))
	if dz != 4 {
		l = r
		goto c
	}
	aa = e + dx
	dA = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 1, 1))))
	dB = i(*B(p.Add(a, u(aa))))
	dC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 2, 1))))
	bo = dA<<16 | dB<<24 | dC<<8
	if u(bo) <= 1023 {
		goto Y
	}
	l = 112240
	goto c
Q:
	dd = Fn57956(m, 0, e, 9, c+2640)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 2640, 4)))
	if bh == -1 {
		az = bf
		goto r
	}
	if bh != 4 {
		l = 802005
		goto c
	}
	df = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+dd)), 3, 1))))
	az = df & 63
	goto r
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 40, 4))) = aD + bm
	K = aC + aD
	goto X
W:
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 40, 4)))
	aC = aB
	aD = dt
	goto A
Y:
	dD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 3, 1))))
	dE = Fn57956(m, 0, e, 7, c+2640)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dG = *I(p.Add(a, v(u(c))+2640))
	if dG != 4 {
		l = r
		goto c
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e+dE)), 0, 4)))
	dH = Fn57956(m, 0, e, 8, c+2640)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *I(p.Add(a, v(u(c))+2640))
	if dJ != 4 {
		l = r
		goto c
	}
	dK = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514360, 1))))
	if dK != 1 {
		S = K
		goto m
	}
	dL = Fn9471(m, K, 11154528)
	a = m.M
	dM = Fn9478(m, ay)
	a = m.M
	dN = Fn54811(m, c+1504, ay, dM)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dL != 0 {
		goto Z
	}
	aE = 752205
aa:
	if dN == 0 {
		S = aE
		goto m
	}
	dP = *I(p.Add(a, v(u(c))+1532))
	switch dP {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
		S = aE
	}
m:
	ac = 24
	ad = 65280
	ae = 8
	d = Fn59045(m, ay, S, ab<<(uint(ac)%32)|ab&ad<<(uint(ae)%32)|(i(u(ab)>>(uint(ae)%32))&ad|i(u(ab)>>(uint(ac)%32))), bo|dD, Z<<(uint(ac)%32)|Z&ad<<(uint(ae)%32)|(i(u(Z)>>(uint(ae)%32))&ad|i(u(Z)>>(uint(ac)%32))))
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	ck = 56
	cl = 65280
	cm = 40
	cn = 16711680
	co = 24
	cp = 4278190080
	cq = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = x<<(uint(ck)%64) | x&cl<<(uint(cm)%64) | (x&cn<<(uint(co)%64) | x&cp<<(uint(cq)%64)) | (j(v(x)>>(uint(cq)%64))&cp | j(v(x)>>(uint(co)%64))&cn | (j(v(x)>>(uint(cm)%64))&cl | j(v(x)>>(uint(ck)%64))))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e+dH)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	bq = bp&-64 | az
	*I(p.Add(a, v(u(d))+32)) = bq
	br = 24
	bs = 65280
	bt = 8
	*I(p.Add(a, v(u(d))+28)) = af<<(uint(br)%32) | af&bs<<(uint(bt)%32) | (i(u(af)>>(uint(bt)%32))&bs | i(u(af)>>(uint(br)%32)))
	if bp&1024 == 0 {
		ag = bq
		goto z
	}
	aF = Fn52838(m, c+1504, 1, 12025)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4))) = 11150416
	dS = Fn9639(m, R, 1511082, 6)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto j
	}
	bu = d + 12
	aG = Fn54261(m, R, bu)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto j
	}
	dV = Fn9639(m, aG, 1524434, 10)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto j
	}
	dX = Fn54262(m, aG, C)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto j
	}
	dZ = Fn9639(m, aG, 466531, 13)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto j
	}
	goto T
Z:
	aE = K
	goto aa
ac:
	S = 957101
	goto m
ab:
	S = 957081
	goto m
j:
	d1 = i(m.ExcTag)
	hi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d2 = Fn59015(m, aF)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	{
		m.ExcTag = u(d1)
		m.ExcVals[0] = v(hi)
		m.ExcPending = 1
	}
	goto a
t:
	aH = Fn52838(m, c+1504, 3, 12026)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4))) = 11150376
	ea = Fn9639(m, R, 1510926, 21)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto n
	}
	bv = Fn54261(m, R, bu)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto n
	}
	ed = Fn9639(m, bv, 1524434, 10)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto n
	}
	ef = Fn54262(m, bv, C)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto n
	}
	ek = Fn59015(m, aH)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = *I(p.Add(a, v(u(d))+32))
	ag = em
	goto z
n:
	eh = i(m.ExcTag)
	hj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ei = Fn59015(m, aH)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	{
		m.ExcTag = u(eh)
		m.ExcVals[0] = v(hj)
		m.ExcPending = 1
	}
	goto a
s:
	if ah&49920 == 0 {
		goto ad
	}
	ai = Fn52838(m, c+1504, 1, 12027)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = 11150416
	aj = ai + 4
	er = Fn9639(m, aj, 1521952, 13)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto g
	}
	et = *I(p.Add(a, v(u(d))+32))
	eu = Fn8119(m, aj, i(u(et)>>6)&1023)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto g
	}
	ew = Fn9639(m, aj, 1510787, 10)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto g
	}
	bx = Fn54261(m, aj, d+12)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto g
	}
	ez = Fn9639(m, bx, 1524434, 10)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto g
	}
	eB = Fn54262(m, bx, C)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto g
	}
	gn = Fn59015(m, ai)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	Fn54284(m, d)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	F = 48
	goto e
S:
	*I(p.Add(a, v(u(l0))+48)) = bw | 1024
	ep = *I(p.Add(a, v(u(d))+32))
	ah = ep
	goto s
ad:
	if ah&64 != 0 {
		goto ae
	}
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if eG != 0 {
		goto af
	}
	ak = Fn52838(m, c+1504, 1, 12028)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = 11150416
	by = ak + 4
	eI = Fn9639(m, by, 1510948, 21)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto k
	}
	aI = Fn54261(m, by, d+12)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto k
	}
	eL = Fn9639(m, aI, 1523956, 11)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto k
	}
	eN = Fn54262(m, aI, C)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto k
	}
	bz = 39
	eP = Fn9639(m, aI, 1507489, bz)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto k
	}
	gk = Fn59015(m, ak)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	Fn54284(m, d)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	F = bz
	goto e
g:
	eD = i(m.ExcTag)
	hk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eE = Fn59015(m, ai)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	{
		m.ExcTag = u(eD)
		m.ExcVals[0] = v(hk)
		m.ExcPending = 1
	}
	goto a
h:
	base.MemoryFill(m, c+2640, i(0), i(63))
	aX = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2712)), 0, 8))) = aX
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2704)), 0, 8))) = aX
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2724)), 0, 8))) = aX
	e2 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2732)), 0, 1))) = b(e2)
	e3 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2720, 1))) = b(e3)
	base.MemoryFill(m, c+2736, i(0), i(60))
	bA = c + 1512
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 8))) = Q
	E = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1520)), 0, 4))) = E
	*I(p.Add(a, u(bA))) = bc
	*J(p.Add(a, v(u(c))+1504)) = Q
	*I(p.Add(a, v(u(c))+2044)) = E
	*J(p.Add(a, v(u(c))+2036)) = Q
	*I(p.Add(a, v(u(c))+1508)) = bc
	e4 = 1516
	e5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1516), 4)))))
	bB = 1
	e6 = e5 + bB
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1516), 4))), u(e6))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+2064)), 0, 4))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2056)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2048)), 0, 8))) = Q
	*I(p.Add(a, v(u(c))+2588)) = E
	*J(p.Add(a, v(u(c))+2580)) = Q
	*I(p.Add(a, v(u(c))+2056)) = bb
	*I(p.Add(a, v(u(c))+2052)) = bb
	e7 = 2060
	e8 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(2060), 4)))))
	e9 = e8 + bB
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(2060), 4))), u(e9))
	*I(p.Add(a, v(u(c))+2596)) = E
	*B(p.Add(a, v(u(c))+2594)) = b(E)
	*I(p.Add(a, v(u(c))+2608)) = E
	g = c + 1504
	aJ = 1
	L = 0
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 544, 8))) = y
	bC = c + 2056
	*J(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 1120, 8))) = y
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1128, 1))) = b(aJ)
	*I(p.Add(a, v(u(g))+1084)) = L
	*J(p.Add(a, v(u(g))+1076)) = y
	bD = c + 2068
	*I(p.Add(a, v(u(g))+548)) = bD
	*I(p.Add(a, base.MemoryEA(m, v(u(c+2064)), 0, 4))) = L
	*I(p.Add(a, u(bC))) = bD
	fa = 556
	fb = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(556), 4)))))
	fc = fb + aJ
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(556), 4))), u(fc))
	*J(p.Add(a, u(g))) = y
	bE = c + 1512
	*J(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 8))) = y
	*I(p.Add(a, v(u(g))+540)) = L
	*J(p.Add(a, v(u(g))+532)) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1520)), 0, 4))) = L
	bF = c + 1524
	*I(p.Add(a, v(u(g))+4)) = bF
	*I(p.Add(a, u(bE))) = bF
	fd = 12
	fe = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(12), 4)))))
	ff = fe + aJ
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(12), 4))), u(ff))
	*J(p.Add(a, v(u(g))+1104)) = 12231
	*J(p.Add(a, v(u(g))+1096)) = y
	*H(p.Add(a, v(u(g))+1088)) = h(L)
	*B(p.Add(a, v(u(g))+1090)) = b(L)
	*I(p.Add(a, v(u(g))+1112)) = g
	Fn57559(m, g)
	a = m.M
	fg = Fn54009(m, 807728, 0)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto b
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(fg)), 100, 4)))
	aK = *I(p.Add(a, v(u(l1))+20))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 40, 4)))
	ho = j(*U(p.Add(a, v(u(aK))+28)))
	if v(base.I64_extend_i32_u(bH)+48) <= v(ho) {
		aL = aK
		aM = bH
		goto ag
	}
	bI = Fn59052(m, l1, 48)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto b
	}
	fj = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 40, 4)))
	aL = bI
	aM = fj
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 40, 4))) = aM + 48
	s = aL + aM
	base.MemoryFill(m, s, i(0), i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = s + 28
	*I(p.Add(a, v(u(s))+2)) = 65537
	aN = *I(p.Add(a, v(u(l1))+20))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 40, 4)))
	hp = j(*U(p.Add(a, v(u(aN))+28)))
	if v(base.I64_extend_i32_u(bJ)+8) <= v(hp) {
		aP = aN
		aQ = bJ
		goto C
	}
	aO = Fn59052(m, l1, 8)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto b
	}
	if aO != 0 {
		goto ah
	}
	al = 0
ai:
	z = *J(p.Add(a, u(d)))
	cr = 56
	cs = 65280
	ct = 40
	cu = 16711680
	cv = 24
	cw = 4278190080
	cx = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = z<<(uint(cr)%64) | z&cs<<(uint(ct)%64) | (z&cu<<(uint(cv)%64) | z&cw<<(uint(cx)%64)) | (j(v(z)>>(uint(cx)%64))&cw | j(v(z)>>(uint(cv)%64))&cu | (j(v(z)>>(uint(ct)%64))&cs | j(v(z)>>(uint(cr)%64))))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4))) = 8
	fm = 0
	*B(p.Add(a, v(u(s))+32)) = b(fm)
	*I(p.Add(a, v(u(s))+28)) = al
	Fn53946(m, s, bG, 1)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+1500)) = 1777
	*I(p.Add(a, v(u(c))+1496)) = 517262
	hq = *J(p.Add(a, v(u(c))+1496))
	*J(p.Add(a, v(u(c))+16)) = hq
	Fn54339(m, c+2640, bG, s, 2, 1, c+1504, c+16)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto b
	}
	aR = 0
aj:
	fp = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if u(i(u(fp)>>10)&1023) <= u(aR) {
		goto D
	}
	fq = *I(p.Add(a, k[0]))
	n = *I(p.Add(a, v(u(c))+2648))
	bK = (fq + -1) & n
	switch bK + -99 {
	case 0, 2:
		goto ak
	default:
	}
	if bK&-5 != 112 {
		goto al
	}
ak:
	Fn58989(m, 1471928, 517262, 1783)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto b
	}
	goto p
E:
	Fn54284(m, d)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto f
af:
	hn = *J(p.Add(a, v(u(l0))+8))
	if 9 < v(hn) {
		goto h
	}
	eV = 0
	eW = i(*B(p.Add(a, k[6])))
	if eW&1 == eV {
		goto h
	}
	eX = *I(p.Add(a, k[7]))
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(eX)), 52, 4)))
	if l0 != eY {
		goto h
	}
	eZ = *I(p.Add(a, v(u(d))+12))
	e0 = Fn9471(m, 957122, eZ)
	a = m.M
	if e0 != 0 {
		goto h
	}
	goto E
ae:
	hm = *J(p.Add(a, v(u(l0))+8))
	if 9 < v(hm) {
		goto h
	}
	eU = i(*B(p.Add(a, k[6])))
	if eU&1 != 0 {
		goto E
	}
	goto h
k:
	eR = i(m.ExcTag)
	hl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eS = Fn59015(m, ak)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	{
		m.ExcTag = u(eR)
		m.ExcVals[0] = v(hl)
		m.ExcPending = 1
	}
	goto a
am:
	f7 = Fn53157(m, c+1504)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	f9 = 0
	an = *I(p.Add(a, k[7]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, an, i(0), 4))), u(f9))
	ga = base.AtomicLoad32_8u(m, an, i(28))
	if ga != 1 {
		goto an
	}
	gb = 0
	base.AtomicStore32_8(m, an, i(28), gb)
	gc = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	Fn57688(m, gc)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	ge = 0
	gf = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[8])) = gf + 1
an:
	b7 = 0
	gg = *I(p.Add(a, v(u(d))+28))
	b8 = Fn53937(m, l0, d, b7, gg, b7)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+36)) = 1995
	*I(p.Add(a, v(u(c))+32)) = 517262
	gi = *I(p.Add(a, k[7]))
	hv = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+8)) = hv
	Fn52839(m, gi, c+8)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if b8 != 10 {
		F = b8
		goto e
	}
	goto f
b:
	f4 = i(m.ExcTag)
	hu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	f5 = Fn53157(m, c+1504)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	{
		m.ExcTag = u(f4)
		m.ExcVals[0] = v(hu)
		m.ExcPending = 1
	}
	goto a
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 40, 4))) = aQ + 8
	al = aP + aQ
	goto ai
ah:
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 40, 4)))
	aP = aO
	aQ = fl
	goto C
D:
	f1 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 2780, 4)))
	Fn9058(m, f1)
	a = m.M
	b5 = 0
	*I(p.Add(a, v(u(c))+2780)) = b5
	b6 = *I(p.Add(a, v(u(c))+2716))
	if b6 == b5 {
		goto ao
	}
	Fn54401(m, b6, 1)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+2716)) = 0
ao:
	N = 0
	*I(p.Add(a, v(u(c))+2736)) = N
	*I(p.Add(a, v(u(c))+2656)) = N
	*I(p.Add(a, v(u(c))+2648)) = N
	*B(p.Add(a, v(u(c))+2732)) = b(N)
	*I(p.Add(a, v(u(c))+2776)) = N
	*I(p.Add(a, v(u(c))+2768)) = N
	*I(p.Add(a, v(u(c))+2728)) = 8
	Fn57561(m, c+1504)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto b
	}
	goto am
ap:
	fZ = Fn59015(m, aU)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto b
	}
	goto D
al:
	fs = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+-6)), 0, 1))))
	if fs&32 != 0 {
		goto u
	}
	bL = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+-4)), 0, 2))))
	bM = 8
	if (bL<<(uint(bM)%32)|i(u(bL)>>(uint(bM)%32)))&2046 == 10 {
		goto aq
	}
	o = 442984
d:
	if o == 807704 {
		goto u
	}
	aU = Fn52838(m, c+1344, 1, 12021)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4))) = 11150416
	fR = Fn9478(m, o)
	a = m.M
	fS = Fn9639(m, c+1348, o, fR)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto ar
	}
	goto ap
u:
	fX = Fn54206(m, c+2640, c+1504)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto b
	}
	aR = aR + 1
	goto aj
aq:
	bN = 0
	ft = Fn57956(m, bN, n, bN, c+1344)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto b
	}
	T = 807666
	fv = *I(p.Add(a, v(u(c))+1344))
	if fv != 8 {
		o = T
		goto d
	}
	hr = *J(p.Add(a, base.MemoryEA(m, v(u(n+ft)), 0, 8)))
	hs = *J(p.Add(a, u(al)))
	if hr != hs {
		o = 335516
		goto d
	}
	fw = *I(p.Add(a, v(u(d))+40))
	fx = Fn57956(m, 0, n, 1, c+1344)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto b
	}
	fz = *I(p.Add(a, v(u(c))+1344))
	if fz != 4 {
		o = T
		goto d
	}
	am = n + fx
	fA = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 1, 1))))
	fB = i(*B(p.Add(a, u(am))))
	bO = fA<<16 | fB<<24
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 2, 1))))
	fC = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 3, 1))))
	bQ = bP<<8 | fC
	fD = *I(p.Add(a, v(u(d))+40))
	bR = fD & 1023
	if bQ == bR {
		goto as
	}
	if i(u(bO)>>16) != bR {
		o = 335492
		goto d
	}
as:
	fE = Fn57956(m, 0, n, 2, c+1344)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto b
	}
	bS = *I(p.Add(a, v(u(c))+1344))
	if bS == 6 {
		goto at
	}
	if bS != -1 {
		o = T
		goto d
	}
at:
	fG = Fn57956(m, 0, n, 3, c+1344)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto b
	}
	bT = *I(p.Add(a, v(u(c))+1344))
	if bT == 7 {
		goto au
	}
	if bT != -1 {
		o = T
		goto d
	}
au:
	fI = Fn57956(m, 0, n, 4, c+1344)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto b
	}
	bU = *I(p.Add(a, v(u(c))+1344))
	if u(bU+1) < 2 {
		o = T
		goto d
	}
	fK = Fn54315(m, l1, n+fI, bU)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto b
	}
	bV = *I(p.Add(a, v(u(d))+40))
	bW = 1023
	bX = (bV + 1) & bW
	*I(p.Add(a, v(u(d))+40)) = bX | bV&-1024
	fM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	aS = fM + bX*12
	*I(p.Add(a, base.MemoryEA(m, v(u(aS+-8)), 0, 4))) = fK
	bY = aS + -4
	aT = 0
	bZ = base.B2i32(fw&bW != aT) & base.B2i32(bO == aT)
	if base.B2i32(-1 < base.I32_extend8_s(bP))|bZ != 0 {
		goto av
	}
	b0 = aT
aw:
	if bZ != 0 {
		goto ax
	}
	b1 = bQ & 4095
ay:
	fN = i(*H(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 2))))
	b2 = aS + -2
	fO = i(*B(p.Add(a, base.MemoryEA(m, v(u(b2)), 0, 1))))
	b3 = 16
	b4 = b0 | b1 | (fN|fO<<(uint(b3)%32))&12578816
	*H(p.Add(a, u(bY))) = h(b4)
	fP = i(u(b4) >> (uint(b3) % 32))
	*B(p.Add(a, u(b2))) = b(fP)
	goto u
av:
	b0 = 4194304
	goto aw
ax:
	b1 = 0
	goto ay
ar:
	fU = i(m.ExcTag)
	ht = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fV = Fn59015(m, aU)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto b
	}
	{
		m.ExcTag = u(fU)
		m.ExcVals[0] = v(ht)
		m.ExcPending = 1
	}
	goto b
R:
	gv = i(m.ExcTag)
	hw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gw = Fn59015(m, aV)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	{
		m.ExcTag = u(gv)
		m.ExcVals[0] = v(hw)
		m.ExcPending = 1
	}
	goto a
i:
	gK = i(m.ExcTag)
	hx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	gL = Fn59015(m, ao)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	{
		m.ExcTag = u(gK)
		m.ExcVals[0] = v(hx)
		m.ExcPending = 1
	}
	goto a
P:
	gT = Fn53903(m, l0, ca)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	F = b9
	goto e
}
func Fn54326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dX, c, dY, dZ, bG, F, bH, d0, d1, bI, d2, bJ, bK, d3, d4, d5 i
	var bL, d6, aj, d7, d8, d9, ea, eb, ec, e, ay, K, bM, bN, ed, ee i
	var ef, bO, bP, eg, eh, ei, bQ, bR, bS, bT, ej, ek, ak, az, el, em i
	var en, eo, ep, L, bU, bV, eq, er, es, et, eu, ev, bW, ew, ex, ey i
	var ez, eA, bX, aA, aB, aC, bY, bZ, b0, b1, b2, aD, eB, eC, al, eD i
	var eE, eF, eG, eH, eI, b3, w, eJ, eK, b4, eL, eM, eN, eO, s, n i
	var eP, b5, aE, eQ, eR, eS, f, aF, N, b6, b7, eT, eU, eV, b8, b9 i
	var eW, eX, eY, eZ, e0, ca, aG, cb, cc, e1, e2, aH, aI, x, e3, e4 i
	var e5, t, cd, e6, am, e7, an, e8, e9, ce, fa, fb, fc, fd, fe, ff i
	var fg, fh, fi, fj, cf, fk, fl, cg, fm, aJ, aK, aL, ch, ci, cj, ck i
	var cl, aM, ao, fn, ah, fo, fp, cm, fq, fr, fs, ft, fu, fv, fw, fx i
	var fy, fz, fA, fB, fC, cn, fD, aN, co, fE, d, fF, fG, fH, fI, fJ i
	var aO, fK, cp, fL, fM, fN, cq, aP, cr, cs, aQ, fO, fP, aR, aS, ap i
	var ct, fQ, fR, cu, aT, cv, O, cw, aU, fS, fT, aV, aW, aq, cx, fU i
	var P, fV, fW, cy, aX, cz, Q, cA, aY, fX, fY, aZ, a0, ar, cB, fZ i
	var f0, cC, cD, f1, R, f2, f3, f4, cE, G, f5, f6, cF, f7, f8, f9 i
	var ga, gb, as, gc, cG, cH, cI, a1, cJ, a2, gd, ge, a3, a4, cK, gf i
	var cL, cM, cN, a5, cO, a6, gg, gh, a7, a8, cP, S, a9, T, cQ, cR i
	var gi, gj, gk, cS, cT, gl, gm, gn, gp, gq, cU, cV, ba, cW, cX, gr i
	var gs, bb, bc, y, gt, gu, gv, ai, gw, gx, o, cY, gy, gz, gA, cZ i
	var gB, gC, c0, gD, gE, bd, be, bf, c1, c2, c3, c4, c5, bg, gF, gG i
	var gH, gI, gJ, gK, r, gL, gM, gN, c6, gO, gP, gQ, gR, gS, gT, gU i
	var gV, gW, gX, at, c7, c8, c9, gY, gZ, g0, g1, g2, g3, g4, g5, g6 i
	var g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, au, da, db, dc, hi i
	var hj, hk, dd, bh, de, V, df, bi, hl, hm, bj, bk, av, dg, hn, dh i
	var ho, hp, di, bl, dj, W, dk, bm, hq, hr, bn, bo, aw, dl, hs, ht i
	var hu, hv, dm, dn, hw, X, hx, hy, hz, hA, hB, do, dp, hC, Y, hD i
	var dq, g, bp, Z, dr, ds, hE, hF, hG, dt, du, hH, hI, hJ, hK, hL i
	var hM, bq, hN, hO, hP, hQ, dv, br, dw, hR, hS, hT, bs, hU, dx, bt i
	var dy, dz, bu, hV, hW, bv, bw, ax, dA, hX, dB, bx, dC, hY, hZ, h0 i
	var by, dD, h1, h2, h3, h4, dE, dF, dG, h5, h6, h7, l, bz, aa, dH i
	var dI, h8, h9, ia, dJ, dK, ib, ic, id, ie, ig, ih, ii, ij, ik, il i
	var im, in, dL, dM, io, ab, ip, dN, iq, bA, dO, ir, is, it, iu, dP i
	var dQ, iv, ac, iw, dR, ix, bB, dS, iy, iz, iA, dT, iB, dU, dV, iC i
	var ad, iD, iE, iF, iG, iH, iI, iJ, iK, bC, iL, iM, q i
	var bD, ae, iN, z, iO, bE, af, dW, A, iP, iQ, iR, iS, iT, iU, iV j
	var bF, ag, iW, iX, C, iY, iZ, i0, i1, i2, D, i3, E, i4, i5, i6 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d0, d3, d8, eb, ed, eg, eJ, eM, eT, eW, e8, fb, fd, ff, fi, fo
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fr, ft, fw, fy, fB, f5, f8, gi, gl, gM, gP, gR, gU, gW, gY, g0
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = g3, g5, g8, ha, hc, ht, hz, hE, hH, hK, h3, h6, h8, ib, ie, ih
	_, _, _, _, _, _, _, _ = ij, il, is, iz, iE, iH, iJ, iL
	dX = m.G0
	c = dX - 4544
	m.G0 = c
	base.MemoryFill(m, c+1536, i(0), i(63))
	bD = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1608)), 0, 8))) = bD
	dY = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1628)), 0, 1))) = b(dY)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1600, 8))) = bD
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1620, 8))) = bD
	dZ = 1
	*B(p.Add(a, v(u(c))+1616)) = b(dZ)
	base.MemoryFill(m, c+1632, i(0), i(60))
	bG = c + 400
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 8))) = ae
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+408)), 0, 4))) = F
	bH = c + 412
	*I(p.Add(a, u(bG))) = bH
	*J(p.Add(a, v(u(c))+392)) = ae
	*I(p.Add(a, v(u(c))+932)) = F
	*J(p.Add(a, v(u(c))+924)) = ae
	*I(p.Add(a, v(u(c))+396)) = bH
	d0 = 404
	d1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(404), 4)))))
	bI = 1
	d2 = d1 + bI
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(404), 4))), u(d2))
	bJ = c + 944
	*J(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 8))) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(c+952)), 0, 4))) = F
	bK = c + 956
	*I(p.Add(a, u(bJ))) = bK
	*J(p.Add(a, v(u(c))+936)) = ae
	*I(p.Add(a, v(u(c))+1476)) = F
	*J(p.Add(a, v(u(c))+1468)) = ae
	*I(p.Add(a, v(u(c))+940)) = bK
	d3 = 948
	d4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(948), 4)))))
	d5 = d4 + bI
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(948), 4))), u(d5))
	*I(p.Add(a, v(u(c))+1484)) = F
	*B(p.Add(a, v(u(c))+1482)) = b(F)
	*I(p.Add(a, v(u(c))+1496)) = F
	bL = Fn54009(m, 860749, 0)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto c
	}
	if bL != 0 {
		goto H
	}
	aj = Fn52838(m, c+3240, 3, 12037)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = 11150376
	d8 = Fn9639(m, aj+4, 384407, 44)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto I
	}
	iJ = Fn59015(m, aj)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto i
	}
	bC = 11
l:
	iL = Fn53157(m, c+392)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto i
	}
	m.G0 = c + 4544
	return bC
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	iG = i(m.ExcTag)
	i6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	iH = Fn53157(m, c+392)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto i
	}
	{
		m.ExcTag = u(iG)
		m.ExcVals[0] = v(i6)
		m.ExcPending = 1
	}
i:
	return 0
H:
	e = c + 392
	ay = 1
	K = 0
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 8))) = z
	bM = c + 944
	*J(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1120, 8))) = z
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1128, 1))) = b(ay)
	*I(p.Add(a, v(u(e))+1084)) = K
	*J(p.Add(a, v(u(e))+1076)) = z
	bN = c + 956
	*I(p.Add(a, v(u(e))+548)) = bN
	*I(p.Add(a, base.MemoryEA(m, v(u(c+952)), 0, 4))) = K
	*I(p.Add(a, u(bM))) = bN
	ed = 556
	ee = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	ef = ee + ay
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(ef))
	*J(p.Add(a, u(e))) = z
	bO = c + 400
	*J(p.Add(a, base.MemoryEA(m, v(u(bO)), 0, 8))) = z
	*I(p.Add(a, v(u(e))+540)) = K
	*J(p.Add(a, v(u(e))+532)) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c+408)), 0, 4))) = K
	bP = c + 412
	*I(p.Add(a, v(u(e))+4)) = bP
	*I(p.Add(a, u(bO))) = bP
	eg = 12
	eh = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	ei = eh + ay
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(ei))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = z
	*H(p.Add(a, v(u(e))+1088)) = h(K)
	*B(p.Add(a, v(u(e))+1090)) = b(K)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	bQ = c + 3804
	bR = c + 3260
	bS = c + 2316
	bT = c + 1772
	ej = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 100, 4)))
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(ej)), 348, 4)))
	ak = ek
J:
	az = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1708, 2))) = h(az)
	*I(p.Add(a, v(u(c))+1696)) = 65536
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1712, 4))) = az
	*I(p.Add(a, v(u(c))+1704)) = c + 1724
	el = 1
	*H(p.Add(a, v(u(c))+1700)) = h(el)
	em = Fn9478(m, l0)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1732, 4))) = em
	*B(p.Add(a, v(u(c))+1728)) = b(az)
	*I(p.Add(a, v(u(c))+1724)) = l0
	Fn53946(m, c+1696, ak, 1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto K
	}
	*I(p.Add(a, v(u(c))+388)) = 2977
	*I(p.Add(a, v(u(c))+384)) = 517262
	iO = *J(p.Add(a, v(u(c))+384))
	*J(p.Add(a, v(u(c))+32)) = iO
	Fn54339(m, c+1536, ak, c+1696, 2, 1, c+392, c+32)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto c
	}
L:
	ep = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	L = *I(p.Add(a, v(u(c))+1544))
	bU = (ep + -1) & L
	switch bU + -99 {
	case 0, 2:
		goto j
	default:
	}
	if bU&-5 == 112 {
		goto j
	}
	bV = 0
	eq = Fn57956(m, bV, L, bV, c+1532)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto c
	}
	es = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1740, 1))))
	et = *I(p.Add(a, v(u(c))+1736))
	eu = *I(p.Add(a, v(u(c))+1724))
	ev = *I(p.Add(a, v(u(c))+1732))
	bW = L + eq
	ew = *I(p.Add(a, v(u(c))+1532))
	ex = Fn57921(m, es, et, 1, eu, ev, bW, ew)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto c
	}
	if ex != 0 {
		goto j
	}
	ez = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+-6)), 0, 1))))
	if ez&32 != 0 {
		goto k
	}
	eA = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if eA == 2 {
		goto M
	}
	bX = *I(p.Add(a, v(u(c))+1532))
	aA = 0
	if bX == aA {
		aD = aA
		goto m
	}
	aB = bW
	aC = l0
	bY = bX
N:
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	if bZ != b0 {
		goto O
	}
	b1 = 1
	b2 = bY + -1
	if b2 != 0 {
		aB = aB + b1
		aC = aC + b1
		bY = b2
		goto N
	}
	aD = aA
m:
	if aD != 0 {
		goto k
	}
M:
	eB = Fn57956(m, 0, L, 1, c+1532)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto c
	}
	al = *I(p.Add(a, v(u(c))+1532))
	if u(al) < 321 {
		goto P
	}
	Fn58989(m, 861644, 517262, 3028)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto c
	}
	goto e
I:
	ea = i(m.ExcTag)
	iN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	eb = Fn59015(m, aj)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto c
	}
	{
		m.ExcTag = u(ea)
		m.ExcVals[0] = v(iN)
		m.ExcPending = 1
	}
	goto c
a:
	iD = i(m.ExcTag)
	i5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	iE = Fn53157(m, c+1752)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto c
	}
	{
		m.ExcTag = u(iD)
		m.ExcVals[0] = v(i5)
		m.ExcPending = 1
	}
	goto c
n:
	iB = *I(p.Add(a, v(u(c))+1676))
	Fn9058(m, iB)
	a = m.M
	dU = 0
	*I(p.Add(a, v(u(c))+1676)) = dU
	dV = *I(p.Add(a, v(u(c))+1612))
	if dV == dU {
		goto Q
	}
	Fn54401(m, dV, 1)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+1612)) = 0
Q:
	ad = 0
	*I(p.Add(a, v(u(c))+1632)) = ad
	*I(p.Add(a, v(u(c))+1552)) = ad
	*I(p.Add(a, v(u(c))+1544)) = ad
	*B(p.Add(a, v(u(c))+1628)) = b(ad)
	*I(p.Add(a, v(u(c))+1672)) = ad
	*I(p.Add(a, v(u(c))+1664)) = ad
	*I(p.Add(a, v(u(c))+1624)) = 8
	bC = dT
	goto l
g:
	iz = Fn53157(m, c+1752)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	dT = 11
	goto n
R:
	is = Fn59015(m, am)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	iu = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3036, 4)))
	Fn9058(m, iu)
	a = m.M
	dP = 0
	*I(p.Add(a, v(u(c))+3036)) = dP
	dQ = *I(p.Add(a, v(u(c))+2972))
	if dQ == dP {
		goto S
	}
	Fn54401(m, dQ, 1)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+2972)) = 0
S:
	ac = 0
	*I(p.Add(a, v(u(c))+2992)) = ac
	*I(p.Add(a, v(u(c))+2912)) = ac
	*I(p.Add(a, v(u(c))+2904)) = ac
	*B(p.Add(a, v(u(c))+2988)) = b(ac)
	*I(p.Add(a, v(u(c))+3032)) = ac
	*I(p.Add(a, v(u(c))+3024)) = ac
	*I(p.Add(a, v(u(c))+2984)) = 8
	Fn57561(m, c+1752)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	dR = *I(p.Add(a, v(u(n))+20))
	Fn59059(m, n)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	if dR == 0 {
		goto g
	}
	bB = dR
T:
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 8, 4)))
	Fn59057(m, n, bB)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	if dS != 0 {
		bB = dS
		goto T
	}
	goto g
U:
	il = Fn59015(m, ao)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	in = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3036, 4)))
	Fn9058(m, in)
	a = m.M
	dL = 0
	*I(p.Add(a, v(u(c))+3036)) = dL
	dM = *I(p.Add(a, v(u(c))+2972))
	if dM == dL {
		goto V
	}
	Fn54401(m, dM, 1)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+2972)) = 0
V:
	ab = 0
	*I(p.Add(a, v(u(c))+2992)) = ab
	*I(p.Add(a, v(u(c))+2912)) = ab
	*I(p.Add(a, v(u(c))+2904)) = ab
	*B(p.Add(a, v(u(c))+2988)) = b(ab)
	*I(p.Add(a, v(u(c))+3032)) = ab
	*I(p.Add(a, v(u(c))+3024)) = ab
	*I(p.Add(a, v(u(c))+2984)) = 8
	Fn57561(m, c+1752)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	dN = *I(p.Add(a, v(u(n))+20))
	Fn59059(m, n)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	if dN == 0 {
		goto g
	}
	bA = dN
W:
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 8, 4)))
	Fn59057(m, n, bA)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	if dO != 0 {
		bA = dO
		goto W
	}
	goto g
X:
	ij = Fn59017(m, c+3060)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	goto c
k:
	ih = Fn54206(m, c+1536, c+392)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto c
	}
	goto L
Y:
	hK = Fn53157(m, c+3240)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	hM = *I(p.Add(a, v(u(d))+32))
	bq = Fn54321(m, hM)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	hO = *I(p.Add(a, v(u(d))+16))
	hP = Fn54321(m, hO)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	if hP != 0 {
		goto Z
	}
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 16, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(dv)), 32, 4)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(dv)), 48, 4)))
	if dw == 0 {
		bs = br
		goto o
	}
	hR = 0
	hS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, dw, i(0), 4)))))
	if hS == hR {
		bs = br
		goto o
	}
	hT = *I(p.Add(a, k[0]))
	bs = hT + br
o:
	hU = *I(p.Add(a, v(u(d))+16))
	dx = *I(p.Add(a, v(u(bq))+16))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(dx)), 20, 4)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 40, 4)))
	dz = P&-8 + 8
	i3 = j(*U(p.Add(a, v(u(bt))+28)))
	if v(base.I64_extend_i32_u(dy)+base.I64_extend_i32_u(dz)) <= v(i3) {
		bv = bt
		bw = dy
		goto p
	}
	bu = Fn59052(m, dx, P+1)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	if bu != 0 {
		goto aa
	}
	ax = 0
ab:
	dA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ax+P)), 0, 1))) = b(dA)
	if P == dA {
		goto q
	}
	if P == 0 {
		goto q
	}
	base.MemoryCopy(m, ax, hU, P)
q:
	*I(p.Add(a, v(u(c))+3240)) = ax
	Fn54185(m, l2, c+3240)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	dB = *I(p.Add(a, v(u(bq))+16))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(dB)), 32, 4)))
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(dB)), 48, 4)))
	if dC == 0 {
		by = bx
		goto r
	}
	hY = 0
	hZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, dC, i(0), 4)))))
	if hZ == hY {
		by = bx
		goto r
	}
	h0 = *I(p.Add(a, k[0]))
	by = h0 + bx
r:
	dD = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	h1 = *I(p.Add(a, base.MemoryEA(m, v(u(dD)), 48, 4)))
	*I(p.Add(a, v(u(dD))+48)) = by - bs + h1
	Fn53949(m, d)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	h3 = Fn53157(m, c+1752)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
ac:
	l = c + 392
	bz = 1
	aa = 0
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 544, 8))) = E
	dH = c + 944
	*J(p.Add(a, base.MemoryEA(m, v(u(dH)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 1120, 8))) = E
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1128, 1))) = b(bz)
	*I(p.Add(a, v(u(l))+1084)) = aa
	*J(p.Add(a, v(u(l))+1076)) = E
	dI = c + 956
	*I(p.Add(a, v(u(l))+548)) = dI
	*I(p.Add(a, base.MemoryEA(m, v(u(c+952)), 0, 4))) = aa
	*I(p.Add(a, u(dH))) = dI
	h8 = 556
	h9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(556), 4)))))
	ia = h9 + bz
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(556), 4))), u(ia))
	*J(p.Add(a, u(l))) = E
	dJ = c + 400
	*J(p.Add(a, base.MemoryEA(m, v(u(dJ)), 0, 8))) = E
	*I(p.Add(a, v(u(l))+540)) = aa
	*J(p.Add(a, v(u(l))+532)) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c+408)), 0, 4))) = aa
	dK = c + 412
	*I(p.Add(a, v(u(l))+4)) = dK
	*I(p.Add(a, u(dJ))) = dK
	ib = 12
	ic = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(12), 4)))))
	id = ic + bz
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(12), 4))), u(id))
	*J(p.Add(a, v(u(l))+1104)) = 12231
	*J(p.Add(a, v(u(l))+1096)) = E
	*H(p.Add(a, v(u(l))+1088)) = h(aa)
	*B(p.Add(a, v(u(l))+1090)) = b(aa)
	*I(p.Add(a, v(u(l))+1112)) = l
	Fn57559(m, l)
	a = m.M
	*I(p.Add(a, v(u(c))+44)) = 3049
	*I(p.Add(a, v(u(c))+40)) = 517262
	i4 = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+8)) = i4
	ie = Fn54335(m, c+1536, 1, c+392, c+8)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto c
	}
	goto k
j:
	hB = *I(p.Add(a, v(u(c))+1676))
	Fn9058(m, hB)
	a = m.M
	do = 0
	*I(p.Add(a, v(u(c))+1676)) = do
	dp = *I(p.Add(a, v(u(c))+1612))
	if dp == do {
		goto ad
	}
	Fn54401(m, dp, 1)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+1612)) = 0
ad:
	Y = 0
	*I(p.Add(a, v(u(c))+1632)) = Y
	*I(p.Add(a, v(u(c))+1552)) = Y
	*I(p.Add(a, v(u(c))+1544)) = Y
	*B(p.Add(a, v(u(c))+1628)) = b(Y)
	*I(p.Add(a, v(u(c))+1672)) = Y
	*I(p.Add(a, v(u(c))+1664)) = Y
	*I(p.Add(a, v(u(c))+1624)) = 8
	Fn57561(m, c+392)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto c
	}
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 348, 4)))
	if dq != 0 {
		goto ae
	}
	bC = 10
	goto l
O:
	aD = bZ - b0
	goto m
P:
	if al == 0 {
		goto af
	}
	base.MemoryCopy(m, c+48, L+eB, al)
af:
	eE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+48+al)), 0, 1))) = b(eE)
	Fn54330(m, c+1536, c+392)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto c
	}
	Fn57561(m, c+392)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto c
	}
	base.MemoryFill(m, c+2896, i(0), i(63))
	bE = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2968)), 0, 8))) = bE
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2960)), 0, 8))) = bE
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2980)), 0, 8))) = bE
	eH = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2988)), 0, 1))) = b(eH)
	eI = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2976, 1))) = b(eI)
	base.MemoryFill(m, c+2992, i(0), i(60))
	b3 = c + 1760
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 8))) = af
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1768)), 0, 4))) = w
	*I(p.Add(a, u(b3))) = bT
	*J(p.Add(a, v(u(c))+1752)) = af
	*I(p.Add(a, v(u(c))+2292)) = w
	*J(p.Add(a, v(u(c))+2284)) = af
	*I(p.Add(a, v(u(c))+1756)) = bT
	eJ = 1764
	eK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1764), 4)))))
	b4 = 1
	eL = eK + b4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(1764), 4))), u(eL))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+2312)), 0, 4))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2304)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2296)), 0, 8))) = af
	*I(p.Add(a, v(u(c))+2836)) = w
	*J(p.Add(a, v(u(c))+2828)) = af
	*I(p.Add(a, v(u(c))+2304)) = bS
	*I(p.Add(a, v(u(c))+2300)) = bS
	eM = 2308
	eN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(2308), 4)))))
	eO = eN + b4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(2308), 4))), u(eO))
	*I(p.Add(a, v(u(c))+2844)) = w
	*B(p.Add(a, v(u(c))+2842)) = b(w)
	*I(p.Add(a, v(u(c))+2856)) = w
	s = Fn9478(m, c+48)
	a = m.M
	n = Fn59055(m, w, 100, w)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	if n == 0 {
		goto ag
	}
	b5 = n + 16
	dW = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 8))) = dW
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = dW
	aE = n + 24
	eQ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4))) = eQ
	*I(p.Add(a, u(b5))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4))) = n
	eR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aE, i(0), 4)))))
	eS = eR + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aE, i(0), 4))), u(eS))
ag:
	f = c + 1752
	aF = 1
	N = 0
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 544, 8))) = A
	b6 = c + 2304
	*J(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 1120, 8))) = A
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1128, 1))) = b(aF)
	*I(p.Add(a, v(u(f))+1084)) = N
	*J(p.Add(a, v(u(f))+1076)) = A
	b7 = c + 2316
	*I(p.Add(a, v(u(f))+548)) = b7
	*I(p.Add(a, base.MemoryEA(m, v(u(c+2312)), 0, 4))) = N
	*I(p.Add(a, u(b6))) = b7
	eT = 556
	eU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(556), 4)))))
	eV = eU + aF
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(556), 4))), u(eV))
	*J(p.Add(a, u(f))) = A
	b8 = c + 1760
	*J(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 8))) = A
	*I(p.Add(a, v(u(f))+540)) = N
	*J(p.Add(a, v(u(f))+532)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1768)), 0, 4))) = N
	b9 = c + 1772
	*I(p.Add(a, v(u(f))+4)) = b9
	*I(p.Add(a, u(b8))) = b9
	eW = 12
	eX = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4)))))
	eY = eX + aF
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(12), 4))), u(eY))
	*J(p.Add(a, v(u(f))+1104)) = 12231
	*J(p.Add(a, v(u(f))+1096)) = A
	*H(p.Add(a, v(u(f))+1088)) = h(N)
	*B(p.Add(a, v(u(f))+1090)) = b(N)
	*I(p.Add(a, v(u(f))+1112)) = f
	Fn57559(m, f)
	a = m.M
	eZ = Fn54009(m, 860749, 0)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(eZ)), 100, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 40, 4)))
	iP = j(*U(p.Add(a, v(u(aG))+28)))
	if v(base.I64_extend_i32_u(cb)+48) <= v(iP) {
		aH = aG
		aI = cb
		goto ah
	}
	cc = Fn59052(m, n, 48)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	e2 = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 40, 4)))
	aH = cc
	aI = e2
ah:
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 40, 4))) = aI + 48
	x = aH + aI
	base.MemoryFill(m, x, i(0), i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 36, 4))) = s
	*I(p.Add(a, v(u(x))+8)) = x + 28
	*I(p.Add(a, v(u(x))+2)) = 65537
	*I(p.Add(a, v(u(x))+28)) = c + 48
	Fn53946(m, x, ca, 1)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+1748)) = 2797
	*I(p.Add(a, v(u(c))+1744)) = 517262
	iQ = *J(p.Add(a, v(u(c))+1744))
	*J(p.Add(a, v(u(c))+24)) = iQ
	Fn54339(m, c+2896, ca, x, 2, 1, c+1752, c+24)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	e5 = *I(p.Add(a, k[0]))
	t = *I(p.Add(a, v(u(c))+2904))
	cd = (e5 + -1) & t
	switch cd + -99 {
	case 0, 2:
		goto s
	default:
	}
	if cd&-5 == 112 {
		goto s
	}
	e6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+-6)), 0, 1))))
	if e6&32 == 0 {
		goto ai
	}
s:
	am = Fn52838(m, c+3240, 1, 12036)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = 11150416
	an = am + 4
	e8 = Fn9639(m, an, 1511700, 31)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto h
	}
	ce = c + 48
	fa = Fn9478(m, ce)
	a = m.M
	fb = Fn9639(m, an, ce, fa)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto h
	}
	fd = Fn9639(m, an, 1517818, 40)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto h
	}
	ff = Fn9639(m, an, 860749, 11)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto h
	}
	goto R
ai:
	cf = 0
	fk = Fn57956(m, cf, t, cf, c+2892)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cg = t + fk
	fm = *I(p.Add(a, v(u(c))+2892))
	if fm != s {
		goto aj
	}
	aJ = 0
	if s == aJ {
		aM = aJ
		goto t
	}
	aK = c + 48
	aL = cg
	ch = s
ak:
	ci = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 1))))
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))))
	if ci != cj {
		goto al
	}
	ck = 1
	cl = ch + -1
	if cl != 0 {
		aK = aK + ck
		aL = aL + ck
		ch = cl
		goto ak
	}
	aM = aJ
t:
	if aM == 0 {
		goto am
	}
aj:
	ao = Fn52838(m, c+3240, 1, 13052)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = 11150416
	ah = ao + 4
	fo = Fn9639(m, ah, 1511700, 31)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto f
	}
	cm = c + 48
	fq = Fn9478(m, cm)
	a = m.M
	fr = Fn9639(m, ah, cm, fq)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto f
	}
	ft = Fn9639(m, ah, 1527249, 8)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto f
	}
	fv = *I(p.Add(a, v(u(c))+2892))
	fw = Fn8136(m, ah, cg, fv)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto f
	}
	fy = Fn9639(m, ah, 860737, 23)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto f
	}
	goto U
h:
	fh = i(m.ExcTag)
	iR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fi = Fn59015(m, am)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	{
		m.ExcTag = u(fh)
		m.ExcVals[0] = v(iR)
		m.ExcPending = 1
	}
	goto a
am:
	cn = *I(p.Add(a, v(u(n))+20))
	Fn59059(m, n)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	if cn == 0 {
		goto an
	}
	aN = cn
ao:
	co = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 8, 4)))
	Fn59057(m, n, aN)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if co != 0 {
		aN = co
		goto ao
	}
an:
	d = Fn54267(m)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	fG = Fn57956(m, 0, t, 5, c+2892)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	fI = *I(p.Add(a, v(u(c))+2892))
	if fI == 4 {
		goto ap
	}
	Fn58989(m, 1056917, 517262, 2842)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	goto e
al:
	aM = ci - cj
	goto t
f:
	fA = i(m.ExcTag)
	iS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fB = Fn59015(m, ao)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	{
		m.ExcTag = u(fA)
		m.ExcVals[0] = v(iS)
		m.ExcPending = 1
	}
	goto a
ap:
	aO = t + fG
	fK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 2, 1))))
	cp = 8
	fL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aO)), 3, 1))))
	fM = i(*B(p.Add(a, u(aO))))
	fN = fK<<(uint(cp)%32)&768 | fL | fM<<10
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 2))) = h(fN)
	cq = *I(p.Add(a, u(d)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 20, 4)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 40, 4)))
	cs = s&-8 + cp
	iT = j(*U(p.Add(a, v(u(aP))+28)))
	if v(base.I64_extend_i32_u(cr)+base.I64_extend_i32_u(cs)) <= v(iT) {
		aR = aP
		aS = cr
		goto u
	}
	aQ = Fn59052(m, cq, s+1)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	if aQ != 0 {
		goto aq
	}
	ap = 0
ar:
	ct = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ap+s)), 0, 1))) = b(ct)
	if s == ct {
		goto v
	}
	if s == 0 {
		goto v
	}
	base.MemoryCopy(m, ap, c+48, s)
v:
	*I(p.Add(a, v(u(d))+4)) = ap
	fQ = Fn57956(m, 0, t, 3, c+2892)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	cu = *I(p.Add(a, u(d)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 20, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 40, 4)))
	O = *I(p.Add(a, v(u(c))+2892))
	cw = O&-8 + 8
	iU = j(*U(p.Add(a, v(u(aT))+28)))
	if v(base.I64_extend_i32_u(cv)+base.I64_extend_i32_u(cw)) <= v(iU) {
		aV = aT
		aW = cv
		goto w
	}
	aU = Fn59052(m, cu, O+1)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	if aU != 0 {
		goto as
	}
	aq = 0
at:
	cx = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aq+O)), 0, 1))) = b(cx)
	if O == cx {
		goto x
	}
	if O == 0 {
		goto x
	}
	base.MemoryCopy(m, aq, t+fQ, O)
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = aq
	Fn54268(m, d, 1)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(c))+2892))
	fV = Fn57956(m, 0, t, 4, c+2892)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	cy = *I(p.Add(a, u(d)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 20, 4)))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 40, 4)))
	Q = *I(p.Add(a, v(u(c))+2892))
	cA = Q&-8 + 8
	iV = j(*U(p.Add(a, v(u(aX))+28)))
	if v(base.I64_extend_i32_u(cz)+base.I64_extend_i32_u(cA)) <= v(iV) {
		aZ = aX
		a0 = cz
		goto y
	}
	aY = Fn59052(m, cy, Q+1)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	if aY != 0 {
		goto au
	}
	ar = 0
av:
	cB = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ar+Q)), 0, 1))) = b(cB)
	if Q == cB {
		goto z
	}
	if Q == 0 {
		goto z
	}
	base.MemoryCopy(m, ar, t+fV, Q)
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = ar
	Fn54269(m, d, 1)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	f0 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3036, 4)))
	Fn9058(m, f0)
	a = m.M
	cC = 0
	*I(p.Add(a, v(u(c))+3036)) = cC
	cD = *I(p.Add(a, v(u(c))+2972))
	if cD == cC {
		goto aw
	}
	Fn54401(m, cD, 1)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+2972)) = 0
aw:
	R = 0
	*I(p.Add(a, v(u(c))+2992)) = R
	*I(p.Add(a, v(u(c))+2912)) = R
	*I(p.Add(a, v(u(c))+2904)) = R
	*B(p.Add(a, v(u(c))+2988)) = b(R)
	*I(p.Add(a, v(u(c))+3032)) = R
	*I(p.Add(a, v(u(c))+3024)) = R
	*I(p.Add(a, v(u(c))+2984)) = 8
	Fn57561(m, c+1752)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	base.MemoryFill(m, c+4384, i(0), i(63))
	bF = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[9]))), 0, 8))) = bF
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[10]))), 0, 8))) = bF
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[11]))), 0, 8))) = bF
	f3 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[12]))), 0, 1))) = b(f3)
	f4 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4464, 1))) = b(f4)
	base.MemoryFill(m, c+4480, i(0), i(60))
	cE = c + 3248
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(cE)), 0, 8))) = ag
	G = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+3256)), 0, 4))) = G
	*I(p.Add(a, u(cE))) = bR
	*J(p.Add(a, v(u(c))+3240)) = ag
	*I(p.Add(a, v(u(c))+3780)) = G
	*J(p.Add(a, v(u(c))+3772)) = ag
	*I(p.Add(a, v(u(c))+3244)) = bR
	f5 = 3252
	f6 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(3252), 4)))))
	cF = 1
	f7 = f6 + cF
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(3252), 4))), u(f7))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+3800)), 0, 4))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3792)), 0, 8))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(c+3784)), 0, 8))) = ag
	*I(p.Add(a, v(u(c))+v(k[13]))) = G
	*J(p.Add(a, v(u(c))+v(k[14]))) = ag
	*I(p.Add(a, v(u(c))+3792)) = bQ
	*I(p.Add(a, v(u(c))+3788)) = bQ
	f8 = 3796
	f9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(3796), 4)))))
	ga = f9 + cF
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(3796), 4))), u(ga))
	*I(p.Add(a, v(u(c))+v(k[15]))) = G
	*B(p.Add(a, v(u(c))+v(k[16]))) = b(G)
	*I(p.Add(a, v(u(c))+v(k[17]))) = G
	gb = *I(p.Add(a, v(u(d))+4))
	as = Fn9478(m, gb)
	a = m.M
	gc = i(*H(p.Add(a, v(u(d))+8)))
	cG = gc << 2 & 4092
	cH = (cG + 7) & 8184
	cI = *I(p.Add(a, u(d)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 20, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 40, 4)))
	iW = j(*U(p.Add(a, v(u(a1))+28)))
	if v(base.I64_extend_i32_u(cH)+base.I64_extend_i32_u(cJ)) <= v(iW) {
		a3 = a1
		a4 = cJ
		goto A
	}
	a2 = Fn59052(m, cI, cG)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto b
	}
	if a2 != 0 {
		goto ax
	}
	cK = 0
ay:
	*I(p.Add(a, v(u(d))+24)) = cK
	gf = i(*H(p.Add(a, v(u(d))+8)))
	cL = gf << 2 & 4092
	cM = (cL + 7) & 8184
	cN = *I(p.Add(a, u(d)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 20, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 40, 4)))
	iX = j(*U(p.Add(a, v(u(a5))+28)))
	if v(base.I64_extend_i32_u(cM)+base.I64_extend_i32_u(cO)) <= v(iX) {
		a7 = a5
		a8 = cO
		goto B
	}
	a6 = Fn59052(m, cN, cL)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto b
	}
	if a6 != 0 {
		goto az
	}
	cP = 0
aA:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = cP
	q = c + i(k[18])
	S = c + 3240
	a9 = 1
	T = 0
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 544, 8))) = C
	cQ = c + 3792
	*J(p.Add(a, base.MemoryEA(m, v(u(cQ)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 1120, 8))) = C
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1128, 1))) = b(a9)
	*I(p.Add(a, v(u(q))+1084)) = T
	*J(p.Add(a, v(u(q))+1076)) = C
	cR = c + 3804
	*I(p.Add(a, v(u(q))+548)) = cR
	*I(p.Add(a, base.MemoryEA(m, v(u(c+3800)), 0, 4))) = T
	*I(p.Add(a, u(cQ))) = cR
	gi = 556
	gj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, S, i(556), 4)))))
	gk = gj + a9
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, S, i(556), 4))), u(gk))
	*J(p.Add(a, u(q))) = C
	cS = c + 3248
	*J(p.Add(a, base.MemoryEA(m, v(u(cS)), 0, 8))) = C
	*I(p.Add(a, v(u(q))+540)) = T
	*J(p.Add(a, v(u(q))+532)) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(c+3256)), 0, 4))) = T
	cT = c + 3260
	*I(p.Add(a, v(u(q))+4)) = cT
	*I(p.Add(a, u(cS))) = cT
	gl = 12
	gm = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, S, i(12), 4)))))
	gn = gm + a9
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, S, i(12), 4))), u(gn))
	*J(p.Add(a, v(u(q))+1104)) = 12231
	*J(p.Add(a, v(u(q))+1096)) = C
	*H(p.Add(a, v(u(q))+1088)) = h(T)
	*B(p.Add(a, v(u(q))+1090)) = b(T)
	*I(p.Add(a, v(u(q))+1112)) = S
	Fn57559(m, S)
	a = m.M
	gp = Fn54009(m, 800448, 0)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto b
	}
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(gp)), 100, 4)))
	cV = *I(p.Add(a, u(d)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 20, 4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 40, 4)))
	iY = j(*U(p.Add(a, v(u(ba))+28)))
	if v(base.I64_extend_i32_u(cW)+48) <= v(iY) {
		bb = ba
		bc = cW
		goto aB
	}
	cX = Fn59052(m, cV, 48)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto b
	}
	gs = *I(p.Add(a, base.MemoryEA(m, v(u(cX)), 40, 4)))
	bb = cX
	bc = gs
aB:
	*I(p.Add(a, base.MemoryEA(m, v(u(bb)), 40, 4))) = bc + 48
	y = bb + bc
	base.MemoryFill(m, y, i(0), i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4))) = y + 28
	*I(p.Add(a, v(u(y))+2)) = 65537
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 36, 4))) = as
	gt = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, v(u(y))+28)) = gt
	Fn53946(m, y, cU, 1)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+3236)) = 2662
	*I(p.Add(a, v(u(c))+3232)) = 517262
	iZ = *J(p.Add(a, v(u(c))+3232))
	*J(p.Add(a, v(u(c))+16)) = iZ
	Fn54339(m, c+4384, cU, y, 2, 1, c+3240, c+16)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto b
	}
	ai = 0
aC:
	gw = i(*H(p.Add(a, v(u(d))+8)))
	if u(gw&1023) <= u(ai) {
		goto aD
	}
	gx = *I(p.Add(a, k[0]))
	o = *I(p.Add(a, v(u(c))+v(k[19])))
	cY = (gx + -1) & o
	switch cY + -99 {
	case 0, 2:
		goto aE
	default:
	}
	if cY&-5 != 112 {
		goto aF
	}
aE:
	Fn58989(m, 1471928, 517262, 2666)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto b
	}
	goto e
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(aR)), 40, 4))) = aS + cs
	ap = aR + aS
	goto ar
aq:
	fP = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 40, 4)))
	aR = aQ
	aS = fP
	goto u
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(aV)), 40, 4))) = aW + cw
	aq = aV + aW
	goto at
as:
	fT = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 40, 4)))
	aV = aU
	aW = fT
	goto w
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 40, 4))) = a0 + cA
	ar = aZ + a0
	goto av
au:
	fY = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 40, 4)))
	aZ = aY
	a0 = fY
	goto y
b:
	hy = i(m.ExcTag)
	i2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	hz = Fn53157(m, c+3240)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	{
		m.ExcTag = u(hy)
		m.ExcVals[0] = v(i2)
		m.ExcPending = 1
	}
	goto a
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(a3)), 40, 4))) = a4 + cH
	cK = a3 + a4
	goto ay
ax:
	ge = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 40, 4)))
	a3 = a2
	a4 = ge
	goto A
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(a7)), 40, 4))) = a8 + cM
	cP = a7 + a8
	goto aA
az:
	gh = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 40, 4)))
	a7 = a6
	a8 = gh
	goto B
aD:
	hv = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4524, 4)))
	Fn9058(m, hv)
	a = m.M
	dm = 0
	*I(p.Add(a, v(u(c))+v(k[20]))) = dm
	dn = *I(p.Add(a, v(u(c))+v(k[21])))
	if dn == dm {
		goto aG
	}
	Fn54401(m, dn, 1)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+v(k[21]))) = 0
aG:
	X = 0
	*I(p.Add(a, v(u(c))+v(k[22]))) = X
	*I(p.Add(a, v(u(c))+v(k[23]))) = X
	*I(p.Add(a, v(u(c))+v(k[19]))) = X
	*B(p.Add(a, v(u(c))+v(k[12]))) = b(X)
	*I(p.Add(a, v(u(c))+v(k[24]))) = X
	*I(p.Add(a, v(u(c))+v(k[25]))) = X
	*I(p.Add(a, v(u(c))+v(k[26]))) = 8
	Fn57561(m, c+3240)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto b
	}
	goto Y
aF:
	gz = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+-6)), 0, 1))))
	if gz&32 == 0 {
		goto aH
	}
	Fn58989(m, 1455320, 517262, 2667)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto b
	}
	goto e
aH:
	cZ = 0
	gB = Fn57956(m, cZ, o, cZ, c+4380)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto b
	}
	c0 = o + gB
	gD = *I(p.Add(a, v(u(c))+v(k[27])))
	if gD != as {
		goto aI
	}
	gE = *I(p.Add(a, v(u(d))+4))
	bd = 0
	if as == bd {
		bg = bd
		goto C
	}
	be = gE
	bf = c0
	c1 = as
aJ:
	c2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 1))))
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 1))))
	if c2 != c3 {
		goto aK
	}
	c4 = 1
	c5 = c1 + -1
	if c5 != 0 {
		be = be + c4
		bf = bf + c4
		c1 = c5
		goto aJ
	}
	bg = bd
C:
	if bg == 0 {
		goto aL
	}
aI:
	gF = Fn57956(m, 0, o, 1, c+3228)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto b
	}
	gH = Fn57956(m, 0, o, 4, c+3224)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto b
	}
	gJ = Fn57956(m, 0, o, 5, c+3220)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+3060)) = 11200428
	r = Fn15420(m, c+3064)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+3216)) = 2691
	*I(p.Add(a, v(u(c))+3212)) = 517262
	*I(p.Add(a, v(u(c))+3060)) = 11200404
	*J(p.Add(a, v(u(c))+3204)) = 4294979121
	gM = Fn9639(m, r, 1494764, 45)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto d
	}
	c6 = *I(p.Add(a, v(u(d))+4))
	gO = Fn9478(m, c6)
	a = m.M
	gP = Fn9639(m, r, c6, gO)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto d
	}
	gR = Fn9639(m, r, 1493988, 106)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto d
	}
	gT = *I(p.Add(a, v(u(c))+v(k[27])))
	gU = Fn8136(m, r, c0, gT)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto d
	}
	gW = Fn9639(m, r, 1019667, 7)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto d
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(o+gF)), 0, 4)))
	c7 = 24
	c8 = 65280
	c9 = 8
	gY = Fn8119(m, r, at<<(uint(c7)%32)|at&c8<<(uint(c9)%32)|(i(u(at)>>(uint(c9)%32))&c8|i(u(at)>>(uint(c7)%32))))
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto d
	}
	g0 = Fn9639(m, r, 1493953, 16)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto d
	}
	g2 = *I(p.Add(a, v(u(c))+3224))
	g3 = Fn8136(m, r, o+gH, g2)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto d
	}
	g5 = Fn9639(m, r, 1493970, 17)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto d
	}
	g7 = *I(p.Add(a, v(u(c))+3220))
	g8 = Fn8136(m, r, o+gJ, g7)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto d
	}
	ha = Fn9639(m, r, 1475210, 2)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto d
	}
	goto X
aL:
	he = Fn57956(m, 0, o, 1, c+4380)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto b
	}
	hg = *I(p.Add(a, v(u(c))+v(k[27])))
	if hg == 4 {
		goto aM
	}
	Fn58989(m, 1056917, 517262, 2710)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto b
	}
	goto e
aK:
	bg = c2 - c3
	goto C
d:
	m.ExcPending = 0
	m.G0 = c
	hc = Fn59017(m, c+3060)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(o+he)), 0, 4)))
	da = 24
	db = 65280
	dc = 8
	if ai == au<<(uint(da)%32)|au&db<<(uint(dc)%32)|(i(u(au)>>(uint(dc)%32))&db|i(u(au)>>(uint(da)%32))) {
		goto aN
	}
	Fn58989(m, 1436818, 517262, 2711)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto b
	}
	goto e
aN:
	hj = Fn57956(m, 0, o, 4, c+4380)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto b
	}
	dd = *I(p.Add(a, u(d)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(dd)), 20, 4)))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 40, 4)))
	V = *I(p.Add(a, v(u(c))+v(k[27])))
	df = V&-8 + 8
	i0 = j(*U(p.Add(a, v(u(bh))+28)))
	if v(base.I64_extend_i32_u(de)+base.I64_extend_i32_u(df)) <= v(i0) {
		bj = de
		bk = bh
		goto D
	}
	bi = Fn59052(m, dd, V+1)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto b
	}
	if bi != 0 {
		goto aO
	}
	av = 0
aP:
	dg = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(av+V)), 0, 1))) = b(dg)
	if V == dg {
		goto E
	}
	if V == 0 {
		goto E
	}
	base.MemoryCopy(m, av, o+hj, V)
E:
	hn = *I(p.Add(a, v(u(d))+24))
	dh = ai << 2
	*I(p.Add(a, base.MemoryEA(m, v(u(hn+dh)), 0, 4))) = av
	ho = Fn57956(m, 0, o, 5, c+4380)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto b
	}
	di = *I(p.Add(a, u(d)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(di)), 20, 4)))
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 40, 4)))
	W = *I(p.Add(a, v(u(c))+v(k[27])))
	dk = W&-8 + 8
	i1 = j(*U(p.Add(a, v(u(bl))+28)))
	if v(base.I64_extend_i32_u(dj)+base.I64_extend_i32_u(dk)) <= v(i1) {
		bn = dj
		bo = bl
		goto F
	}
	bm = Fn59052(m, di, W+1)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto b
	}
	if bm != 0 {
		goto aQ
	}
	aw = 0
aR:
	dl = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aw+W)), 0, 1))) = b(dl)
	if W == dl {
		goto G
	}
	if W == 0 {
		goto G
	}
	base.MemoryCopy(m, aw, o+ho, W)
G:
	hs = *I(p.Add(a, v(u(d))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(hs+dh)), 0, 4))) = aw
	ht = Fn54206(m, c+4384, c+3240)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto b
	}
	ai = ai + 1
	goto aC
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(bk)), 40, 4))) = bj + df
	av = bk + bj
	goto aP
aO:
	hm = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 40, 4)))
	bj = hm
	bk = bi
	goto D
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(bo)), 40, 4))) = bn + dk
	aw = bo + bn
	goto aR
aQ:
	hr = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 40, 4)))
	bn = hr
	bo = bm
	goto F
ae:
	g = c + 392
	bp = 1
	Z = 0
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 544, 8))) = D
	dr = c + 944
	*J(p.Add(a, base.MemoryEA(m, v(u(dr)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 1120, 8))) = D
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1128, 1))) = b(bp)
	*I(p.Add(a, v(u(g))+1084)) = Z
	*J(p.Add(a, v(u(g))+1076)) = D
	ds = c + 956
	*I(p.Add(a, v(u(g))+548)) = ds
	*I(p.Add(a, base.MemoryEA(m, v(u(c+952)), 0, 4))) = Z
	*I(p.Add(a, u(dr))) = ds
	hE = 556
	hF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(556), 4)))))
	hG = hF + bp
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(556), 4))), u(hG))
	*J(p.Add(a, u(g))) = D
	dt = c + 400
	*J(p.Add(a, base.MemoryEA(m, v(u(dt)), 0, 8))) = D
	*I(p.Add(a, v(u(g))+540)) = Z
	*J(p.Add(a, v(u(g))+532)) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(c+408)), 0, 4))) = Z
	du = c + 412
	*I(p.Add(a, v(u(g))+4)) = du
	*I(p.Add(a, u(dt))) = du
	hH = 12
	hI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(12), 4)))))
	hJ = hI + bp
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(12), 4))), u(hJ))
	*J(p.Add(a, v(u(g))+1104)) = 12231
	*J(p.Add(a, v(u(g))+1096)) = D
	*H(p.Add(a, v(u(g))+1088)) = h(Z)
	*B(p.Add(a, v(u(g))+1090)) = b(Z)
	*I(p.Add(a, v(u(g))+1112)) = g
	Fn57559(m, g)
	a = m.M
	ak = dq
	goto J
Z:
	dE = 0
	dF = 1
	dG = Fn53952(m, d, dE, dF, dF, l1, dE)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	h6 = Fn53157(m, c+1752)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	if dG != 10 {
		dT = dG
		goto n
	}
	goto ac
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(bv)), 40, 4))) = bw + dz
	ax = bv + bw
	goto ab
aa:
	hW = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 40, 4)))
	bv = bu
	bw = hW
	goto p
	goto c
}
func Fn65447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var Mw, c, tt, Mx, tu, gG, dA, tv, tw, tx, ty, tz, tA, My, tB, Mz i
	var gH, je, tC, tD, jf, gI, ba, gJ, eK, gK, tE, jg, tF, jh, tG, tH i
	var gL, tI, tJ, w, eL, dB, MA, tK, tL, eM, MB, tM, ji, jj, MC, jk i
	var jl, jm, tN, tO, jn, MD, dC, jo, ME, jp, jq, MF, jr, js, jt, tP i
	var tQ, ju, MG, cD, jv, MH, MI, tR, MJ, tS, MK, ML, tT, tU, MM, tV i
	var tW, tX, jw, tY, tZ, t0, MN, t1, gM, MO, MP, jx, eN, t2, t3, t4 i
	var MQ, jy, MR, MS, MT, t5, MU, MV, jz, bo, MW, MX, cE, t6, t7, MY i
	var t8, MZ, t9, ua, ub, jA, uc, M0, dD, eO, M1, jB, M2, M3, bp, ax i
	var M4, ud, gN, M5, ue, eP, uf, ug, M6, uh, M7, ui, M8, uj, M9, Na i
	var uk, bq, ay, Nb, Nc, Nd, Ne, Nf, ao, ul, Ng, um, Nh, gO, jC, un i
	var uo, jD, bb, gP, eQ, gQ, up, jE, uq, jF, ur, us, gR, ut, uu, x i
	var eR, dE, Ni, uv, uw, eS, Nj, ux, jG, jH, Nk, jI, jJ, jK, uy, uz i
	var jL, Nl, dF, jM, Nm, jN, jO, Nn, jP, jQ, jR, uA, uB, jS, No, cF i
	var jT, Np, uC, Nq, uD, Nr, uE, Ns, Nt, uF, uG, Nu, uH, uI, uJ, jU i
	var uK, uL, uM, Nv, gS, Nw, Nx, jV, eT, uN, uO, uP, Ny, jW, Nz, NA i
	var NB, uQ, NC, ND, jX, br, NE, NF, cG, uR, uS, NG, uT, NH, uU, uV i
	var NI, jY, uW, NJ, dG, eU, NK, jZ, NL, NM, az, NN, uX, gT, NO, uY i
	var eV, uZ, u0, NP, u1, NQ, u2, NR, u3, NS, NT, u4, bs, aA, NU, NV i
	var NW, NX, NY, NZ, aB, eW, j0, u5, aa, u6, j1, u7, N0, u8, N1, gU i
	var j2, u9, va, j3, gV, aC, bc, gW, eX, gX, vb, j4, vc, j5, vd, ve i
	var gY, vf, vg, y, eY, dH, N2, vh, vi, eZ, N3, vj, j6, j7, N4, j8 i
	var j9, ka, vk, vl, kb, N5, dI, kc, N6, kd, ke, N7, kf, kg, kh, vm i
	var vn, ki, N8, cH, kj, N9, Oa, vo, Ob, vp, Oc, Od, vq, vr, Oe, vs i
	var vt, vu, kk, vv, vw, vx, Of, vy, gZ, Og, Oh, kl, e0, vz, vA, vB i
	var Oi, km, Oj, Ok, Ol, vC, Om, On, kn, bt, Oo, Op, cI, vD, vE, vF i
	var vG, Oq, vH, vI, ko, kp, vJ, Or, Os, dJ, dK, g0, Ot, kq, Ou, bu i
	var aD, Ov, vK, g1, Ow, vL, e1, vM, vN, Ox, vO, Oy, vP, Oz, vQ, OA i
	var OB, vR, bv, aE, OC, OD, g2, OE, OF, OG, e2, e3, vS, ab, ac, g3 i
	var dL, vT, vU, vV, vW, vX, vY, OH, vZ, OI, g4, kr, v0, v1, ks, OJ i
	var OK, OL, OM, v2, ON, OO, OP, bw, dM, OQ, v3, v4, e4, OR, v5, kt i
	var ku, OS, kv, kw, kx, v6, v7, ky, OT, dN, kz, OU, kA, kB, OV, kC i
	var kD, kE, v8, v9, kF, OW, cJ, kG, OX, wa, OY, wb, OZ, wc, O0, O1 i
	var O2, kH, wd, ad, we, O3, wf, wg, wh, wi, kI, wj, O4, wk, g5, O5 i
	var O6, kJ, e5, wl, wm, wn, O7, kK, O8, O9, Pa, wo, Pb, Pc, kL, e6 i
	var Pd, Pe, g6, cK, wp, wq, Pf, wr, Pg, ws, wt, Ph, kM, wu, Pi, U i
	var Pj, kN, Pk, Pl, bx, Pm, wv, g7, Pn, ww, e7, wx, wy, Po, wz, Pp i
	var wA, Pq, wB, Pr, Ps, wC, by, aF, Pt, Pu, Pv, Pw, Px, ap, wD, Py i
	var wE, Pz, g8, kO, wF, wG, kP, PA, PB, PC, PD, wH, PE, PF, PG, bz i
	var dO, PH, wI, wJ, e8, PI, wK, kQ, kR, PJ, kS, kT, kU, wL, wM, kV i
	var PK, dP, kW, PL, kX, kY, PM, kZ, k0, k1, wN, wO, k2, PN, cL, k3 i
	var PO, wP, PP, wQ, PQ, wR, PR, PS, PT, k4, wS, ae, wT, PU, wU, wV i
	var wW, wX, k5, wY, PV, g9, PW, PX, k6, e9, wZ, w0, w1, PY, k7, PZ i
	var P0, P1, w2, P2, P3, k8, fa, P4, P5, ha, cM, w3, w4, P6, w5, P7 i
	var w6, w7, P8, k9, w8, P9, V, Qa, la, Qb, Qc, Qd, w9, hb, Qe, xa i
	var fb, xb, xc, Qf, xd, Qg, xe, Qh, xf, Qi, Qj, xg, bA, aG, Qk, Ql i
	var Qm, Qn, Qo, a6, hc, lb, xh, hd, xi, xj, Qp, xk, Qq, he, lc, xl i
	var xm, ld, Qr, Qs, Qt, Qu, xn, Qv, Qw, Qx, bB, dQ, Qy, xo, xp, fc i
	var Qz, xq, le, lf, QA, lg, lh, li, xr, xs, lj, QB, dR, lk, QC, ll i
	var lm, QD, ln, lo, lp, xt, xu, lq, QE, cN, lr, QF, xv, QG, xw, QH i
	var xx, QI, QJ, QK, ls, xy, af, xz, QL, xA, xB, xC, xD, lt, xE, QM i
	var xF, hf, QN, QO, lu, fd, xG, xH, xI, QP, lv, QQ, QR, QS, xJ, QT i
	var QU, lw, fe, QV, QW, hg, cO, xK, xL, QX, xM, QY, xN, xO, QZ, lx i
	var xP, Q0, W, Q1, ly, Q2, Q3, bC, Q4, xQ, hh, Q5, xR, ff, xS, xT i
	var Q6, xU, Q7, xV, Q8, xW, Q9, Ra, xX, bD, aH, Rb, Rc, Rd, Re, lz i
	var fg, Rf, lA, lB, hi, hj, cP, xY, xZ, x0, x1, x2, cQ, x3, Rg, x4 i
	var Rh, hk, lC, x5, x6, lD, Ri, Rj, Rk, Rl, x7, Rm, Rn, lE, x8, Ro i
	var Rp, Rq, Rr, Rs, bE, hl, Rt, x9, ya, bF, Ru, yb, lF, lG, Rv, lH i
	var lI, lJ, yc, yd, lK, Rw, dS, lL, Rx, lM, lN, Ry, lO, lP, lQ, ye i
	var yf, lR, Rz, cR, lS, RA, lT, RB, yg, RC, RD, yh, lU, yi, RE, RF i
	var lV, r, RG, yj, RH, RI, RJ, RK, RL, yk, yl, ym, yn, lW, yo, RM i
	var yp, hm, RN, RO, lX, fh, yq, yr, ys, RP, lY, RQ, RR, RS, yt, lZ i
	var yu, RT, RU, l6, fi, hn, cS, yv, yw, RV, yx, RW, yy, yz, RX, yA i
	var RY, RZ, l7, yB, yC, R0, n, R1, l8, R2, R3, bG, R4, yD, ho, R5 i
	var yE, fj, yF, yG, R6, yH, R7, yI, R8, yJ, R9, Sa, yK, bH, aI, Sb i
	var Sc, Sd, Se, Sf, aq, yL, Sg, yM, Sh, hp, l9, yN, yO, ma, Si, Sj i
	var Sk, Sl, yP, Sm, Sn, mb, yQ, So, Sp, Sq, Sr, Ss, bI, hq, St, yR i
	var yS, bJ, Su, yT, mc, md, Sv, me, mf, mg, yU, yV, mh, Sw, dT, mi i
	var Sx, mj, mk, Sy, ml, mm, mn, yW, yX, mo, Sz, cT, mp, SA, mq, SB i
	var yY, SC, SD, yZ, mr, y0, SE, SF, ms, s, SG, y1, SH, SI, SJ, SK i
	var SL, y2, y3, y4, y5, mt, y6, SM, hr, SN, SO, mu, fk, y7, y8, y9 i
	var SP, mv, SQ, SR, SS, za, mw, zb, ST, SU, mx, fl, hs, cU, zc, zd i
	var SV, ze, SW, zf, zg, SX, zh, SY, SZ, my, zi, zj, S0, o, S1, mz i
	var S2, S3, S4, zk, ht, S5, zl, fm, zm, zn, S6, zo, S7, zp, S8, zq i
	var S9, Ta, zr, bK, aJ, Tb, Tc, Td, Te, Tf, a7, hu, mA, zs, zt, hv i
	var zu, Tg, zv, Th, hw, mB, zw, zx, mC, Ti, Tj, Tk, Tl, zy, Tm, Tn i
	var mD, zz, To, Tp, Tq, Tr, Ts, bL, hx, Tt, zA, zB, bM, Tu, zC, mE i
	var mF, Tv, mG, mH, mI, zD, zE, mJ, Tw, dU, mK, Tx, mL, mM, Ty, mN i
	var mO, mP, zF, zG, mQ, Tz, cV, mR, TA, mS, TB, zH, TC, TD, zI, mT i
	var zJ, TE, TF, mU, t, TG, zK, TH, TI, TJ, TK, TL, zL, zM, zN, zO i
	var mV, zP, TM, zQ, hy, TN, TO, mW, fn, zR, zS, zT, TP, mX, TQ, TR i
	var TS, zU, mY, zV, TT, TU, mZ, fo, hz, cW, zW, zX, TV, zY, TW, zZ i
	var z0, TX, z1, TY, TZ, m0, z2, z3, T1, q, T2, m1, T3, T4, bN, T5 i
	var z4, hA, T6, z5, fp, z6, z7, T7, z8, T8, z9, T9, Aa, Ua, Ub, Ab i
	var bO, aK, Uc, Ud, Ue, Uf, Ug, cX, Uh, Ac, Ad, Ae, m2, m3, Af, cY i
	var Ag, Ah, Ai, Aj, Ak, cZ, Al, Ui, Am, Uj, hB, m4, An, Ao, m5, Uk i
	var Ul, Um, Un, Ap, Uo, Up, Aq, Uq, Ur, bP, dV, Us, Ar, As, fq, Ut i
	var At, m6, m7, Uu, m8, m9, na, Au, Av, nb, Uv, dW, nc, Uw, nd, ne i
	var Ux, nf, ng, nh, Aw, Ax, ni, Uy, c0, nj, Uz, Ay, UA, Az, UB, AA i
	var UC, UD, UE, nk, AB, ag, AC, UF, AD, AE, AF, AG, nl, AH, UG, AI i
	var hC, UH, UI, nm, fr, AJ, AK, AL, UJ, nn, UK, UL, UM, AM, UN, UO i
	var no, fs, UP, UQ, hD, c1, AN, AO, UR, AP, US, AQ, AR, UT, np, AS i
	var UU, N, UV, nq, UW, UX, bQ, UY, AT, hE, UZ, AU, ft, AV, AW, U0 i
	var AX, U1, AY, U2, AZ, U3, U4, A0, bR, aL, U5, U6, U7, U8, U9, ar i
	var A1, Va, A2, Vb, hF, nr, A3, A4, ns, Vc, Vd, Ve, Vf, A5, Vg, Vh i
	var A6, Vi, Vj, bS, dX, Vk, A7, A8, fu, Vl, A9, nt, nu, Vm, nv, nw i
	var nx, Ba, Bb, ny, Vn, dY, nz, Vo, nA, nB, Vp, nC, nD, nE, Bc, Bd i
	var nF, Vq, c2, nG, Vr, Be, Vs, Bf, Vt, Bg, Vu, Vv, Vw, nH, Bh, ah i
	var Bi, Vx, Bj, Bk, Bl, Bm, nI, Bn, Vy, hG, Vz, VA, nJ, fv, Bo, Bp i
	var Bq, VB, nK, VC, VD, VE, Br, VF, VG, nL, fw, VH, VI, hH, c3, Bs i
	var Bt, VJ, Bu, VK, Bv, Bw, VL, nM, Bx, VM, O, VN, nN, VO, VP, VQ i
	var By, hI, VR, Bz, fx, BA, BB, VS, BC, VT, BD, VU, BE, VV, VW, BF i
	var bT, aM, VX, VY, VZ, V0, V1, a8, hJ, nO, BG, BH, hK, BI, V2, BJ i
	var V3, hL, nP, BK, BL, nQ, V4, V5, V6, V7, BM, V8, V9, BN, Wa, Wb i
	var bU, dZ, Wc, BO, BP, fy, Wd, BQ, nR, nS, We, nT, nU, nV, BR, BS i
	var nW, Wf, d0, nX, Wg, nY, nZ, Wh, n0, n1, n2, BT, BU, n3, Wi, c4 i
	var n4, Wj, BV, Wk, BW, Wl, BX, Wm, Wn, Wo, n5, BY, ai, BZ, Wp, B0 i
	var B1, B2, B3, n6, B4, Wq, B5, hM, Wr, Ws, n7, fz, B6, B7, B8, Wt i
	var n8, Wu, Wv, Ww, B9, Wx, Wy, n9, fA, Wz, WA, hN, c5, Ca, Cb, WB i
	var Cc, WC, Cd, Ce, WD, oa, Cf, WE, P, WF, ob, WG, WH, bV, WI, Cg i
	var hO, WJ, Ch, fB, Ci, Cj, WK, Ck, WL, Cl, WM, Cm, WN, WO, Cn, bW i
	var aN, WP, WQ, WR, WS, WT, c6, WU, Co, Cp, Cq, oc, od, Cr, c7, Cs i
	var oe, Ct, Cu, Cv, d1, Cw, Cx, WV, Cy, WW, hP, of, Cz, CA, og, WX i
	var WY, WZ, W0, CB, W1, W2, CC, CD, W3, W4, bX, d2, W5, CE, CF, fC i
	var W6, CG, oh, oi, W7, oj, ok, ol, CH, CI, om, W8, d3, on, W9, oo i
	var op, Xa, oq, or, os, CJ, CK, ot, Xb, c8, ou, Xc, CL, Xd, CM, Xe i
	var CN, Xf, Xg, Xh, ov, CO, aj, CP, Xi, CQ, CR, CS, CT, ow, CU, Xj i
	var CV, hQ, Xk, Xl, ox, fD, CW, CX, CY, Xm, oy, Xn, Xo, Xp, CZ, Xq i
	var Xr, oz, fE, Xs, Xt, hR, c9, C0, C1, Xu, C2, Xv, C3, C4, Xw, oA i
	var C5, Xx, Q, Xy, oB, Xz, XA, bY, XB, C6, hS, XC, C7, fF, C8, C9 i
	var XD, Da, XE, Db, XF, Dc, XG, XH, Dd, bZ, aO, XI, XJ, XK, XL, XM i
	var as, De, XN, Df, XO, hT, oC, Dg, Dh, oD, XP, XQ, XR, XS, Di, XT i
	var XU, Dj, Dk, XV, XW, b0, d4, XX, Dl, Dm, fG, XY, Dn, oE, oF, XZ i
	var oG, oH, oI, Do, Dp, oJ, X0, d5, oK, X1, oL, oM, X2, oN, oO, oP i
	var Dq, Dr, oQ, X3, da, oR, X4, Ds, X5, Dt, X6, Du, X7, X8, X9, oS i
	var Dv, ak, Dw, Ya, Dx, Dy, Dz, DA, oT, DB, Yb, hU, Yc, Yd, oU, fH i
	var DC, DD, DE, Ye, oV, Yf, Yg, Yh, DF, Yi, Yj, oW, fI, Yk, Yl, hV i
	var db, DG, DH, Ym, DI, Yn, DJ, DK, Yo, oX, DL, Yp, R, Yq, oY, Yr i
	var Ys, Yt, DM, hW, Yu, DN, fJ, DO, DP, Yv, DQ, Yw, DR, Yx, DS, Yy i
	var Yz, DT, b1, aP, YA, YB, YC, YD, YE, a9, hX, oZ, DU, DV, hY, DW i
	var YF, DX, YG, hZ, o0, DY, DZ, o1, YH, YI, YJ, YK, D0, YL, YM, D1 i
	var D2, YN, YO, b2, d6, YP, D3, D4, fK, YQ, D5, o2, o3, YR, o4, o5 i
	var o6, D6, D7, o7, YS, d7, o8, YT, o9, pa, YU, pb, pc, pd, D8, D9 i
	var pe, YV, dc, pf, YW, Ea, YX, Eb, YY, Ec, YZ, Y0, Y1, pg, Ed, al i
	var Ee, Y2, Ef, Eg, Eh, Ei, ph, Ej, Y3, Ek, h0, Y4, Y5, pi, fL, El i
	var Em, En, Y6, pj, Y7, Y8, Y9, Eo, Za, Zb, pk, fM, Zc, Zd, h1, dd i
	var Ep, Eq, Ze, Er, Zf, Es, Et, Zg, pl, Eu, Zh, T, Zi, pm, Zj, Zk i
	var b3, Zl, Ev, h2, Zm, Ew, fN, Ex, Ey, Zn, Ez, Zo, EA, Zp, EB, Zq i
	var Zr, EC, b4, aQ, Zs, Zt, Zu, Zv, Zw, de, Zx, ED, EE, EF, pn, po i
	var EG, EH, b5, EI, EJ, EK, Zy, Zz, d, ZA, pp, fO, EL, ZB, EM, ZC i
	var bd, pq, ZD, ZE, ZF, ZG, EN, ZH, EO, ZI, h3, pr, EP, EQ, ps, fP i
	var be, h4, fQ, h5, ER, pt, ES, pu, ET, EU, h6, EV, EW, g, fR, h7 i
	var ZJ, EX, EY, b6, ZK, EZ, pv, pw, ZL, px, py, pz, E0, E1, pA, ZM i
	var d8, pB, ZN, pC, pD, ZO, pE, pF, pG, E2, E3, pH, ZP, df, pI, ZQ i
	var ZR, E4, ZS, ZT, E5, pJ, ZU, E6, ZV, ZW, ZX, E7, ZY, ZZ, Z0, Z1 i
	var Z2, E8, E9, Fa, pK, Fb, Fc, Fd, Z3, Fe, h8, Z4, Z5, pL, fS, Ff i
	var Fg, Fh, Z6, pM, Z7, Z8, Z9, Fi, pN, Fj, aaa, aab, pO, b7, dg, Fk i
	var Fl, aac, Fm, aad, Fn, Fo, Fp, Fq, pP, Fr, Fs, Ft, aae, z, aaf, pQ i
	var aag, aah, b8, aai, Fu, h9, aaj, Fv, fT, Fw, Fx, aak, Fy, aal, Fz, aam i
	var FA, aan, aao, FB, b9, aR, aap, aaq, aar, aas, aat, pR, FC, aau, aav, aaw i
	var aax, Z, FD, aay, FE, aaz, ia, pS, FF, FG, pT, bf, ib, fU, ic, FH i
	var pU, FI, pV, FJ, FK, id, FL, FM, k, fV, ie, aaA, FN, FO, ca, aaB i
	var FP, pW, pX, aaC, pY, pZ, p0, FQ, FR, p1, aaD, d9, p2, aaE, p3, p4 i
	var aaF, p5, p6, p7, FS, FT, p8, aaG, dh, p9, aaH, qa, aaI, FU, aaJ, aaK i
	var FV, qb, aaL, FW, aaM, aaN, aaO, FX, aaP, aaQ, aaR, aaS, aaT, FY, FZ, F0 i
	var qc, F1, F2, F3, aaU, ig, aaV, aaW, qd, fW, F4, F5, F6, aaX, qe, aaY i
	var aaZ, aa0, F7, qf, F8, aa1, aa2, qg, cb, di, F9, Ga, aa3, Gb, aa4, Gc i
	var Gd, aa5, Ge, qh, Gf, Gg, aa6, A, aa7, qi, aa8, aa9, aba, Gh, ih, abb i
	var Gi, fX, Gj, Gk, abc, Gl, abd, Gm, abe, Gn, abf, abg, Go, cc, aS, abh i
	var abi, abj, abk, abl, abm, qj, Gp, abn, abo, abp, abq, at, ea, qk, Gq, Gr i
	var fY, ql, Gs, abr, Gt, abs, ii, qm, Gu, Gv, qn, eb, bg, ij, fZ, ik i
	var Gw, qo, Gx, qp, Gy, Gz, il, GA, GB, l, f0, im, abt, GC, GD, cd i
	var abu, GE, qq, qr, abv, qs, qt, qu, GF, GG, qv, abw, ec, qw, abx, qx i
	var qy, aby, qz, qA, qB, GH, GI, qC, abz, dj, qD, abA, abB, GJ, abC, abD i
	var GK, qE, abE, GL, abF, abG, abH, abI, GM, abJ, abK, abL, abM, abN, GN, GO i
	var GP, qF, GQ, GR, GS, abO, GT, in, abP, abQ, qG, f1, GU, GV, GW, abR i
	var qH, abS, abT, abU, GX, qI, qJ, GY, qK, abV, abW, qL, ce, dk, GZ, G1 i
	var G2, G3, abX, G4, G5, G6, G7, qM, G8, qN, G9, abY, L, au, abZ, qO i
	var ab0, cf, ab1, Ha, io, ab2, Hb, f2, Hc, Hd, ab3, He, ab4, Hf, ab5, Hg i
	var ab6, ab7, Hh, cg, aT, ab8, ab9, ip, aca, acb, acc, Hi, iq, Hj, acd, ace i
	var acf, acg, dl, ch, Hk, Hl, Hm, Hn, ir, is, it, Ho, ci, Hp, Hq, Hr i
	var ach, aci, e, acj, Hs, ack, Ht, acl, qP, f3, bh, qQ, acm, acn, aco, acp i
	var Hu, acq, Hv, acr, iu, qR, Hw, Hx, qS, iv, bi, iw, f4, ix, Hy, qT i
	var Hz, qU, HA, HB, iy, HC, HD, C, f5, ed, acs, HE, HF, f6, act, HG i
	var qV, qW, acu, qX, qY, qZ, HH, HI, q0, acv, ee, q1, acw, q2, q3, acx i
	var q4, q5, q6, HJ, HK, q7, acy, dm, q8, acz, acA, HL, acB, HM, acC, acD i
	var HN, HO, acE, HP, HQ, HR, q9, HS, HT, HU, acF, HV, iz, acG, acH, ra i
	var f7, HW, HX, HY, acI, rb, acJ, acK, acL, HZ, acM, acN, rc, cj, acO, acP i
	var dn, H0, H1, acQ, H2, acR, H3, H4, H5, rd, H6, acS, ef, f8, acT, re i
	var acU, acV, ck, aU, acW, H7, iA, acX, H8, f9, H9, Ia, acY, Ib, acZ, Ic i
	var ac0, Id, ac1, ac2, Ie, cl, aV, ac3, ac4, ac5, ac6, ac7, If, ac8, am, Ig i
	var ac9, Ih, ada, iB, rf, Ii, Ij, rg, bj, iC, ga, iD, Ik, rh, Il, ri i
	var Im, In, iE, Io, Ip, D, gb, eg, adb, Iq, Ir, gc, adc, Is, rj, rk i
	var add, rl, rm, rn, It, Iu, ro, ade, eh, rp, adf, rq, rr, adg, rs, rt i
	var ru, Iv, Iw, rv, adh, do, rw, adi, Ix, adj, Iy, adk, Iz, adl, adm, IA i
	var IB, adn, IC, ID, IE, rx, IF, IG, IH, ado, iF, adp, adq, ry, gd, II i
	var IJ, IK, adr, rz, ads, adt, adu, IL, adv, adw, rA, cm, adx, ady, dp, IM i
	var IN, adz, IO, adA, IP, IQ, adB, rB, IR, adC, ei, ge, adD, rC, adE, adF i
	var aW, adG, IS, iG, adH, IT, gf, IU, IV, adI, IW, adJ, IX, adK, IY, adL i
	var adM, IZ, cn, aX, adN, adO, adP, adQ, adR, adS, I0, adT, av, ej, rD, I1 i
	var I2, iH, rE, I3, adU, I4, adV, iI, rF, I5, I6, rG, gg, bk, iJ, gh i
	var iK, I7, rH, I8, rI, I9, Ja, iL, Jb, Jc, E, gi, ek, adW, Jd, Je i
	var gj, adX, Jf, rJ, rK, adY, rL, rM, rN, Jg, Jh, rO, adZ, el, rP, ad0 i
	var rQ, rR, ad1, rS, rT, rU, Ji, Jj, rV, ad2, dq, rW, ad3, ad4, Jk, ad5 i
	var Jl, ad6, ad7, Jm, Jn, ad8, Jo, Jp, Jq, rX, Jr, Js, Jt, ad9, Ju, iM i
	var aea, aeb, rY, gk, Jv, Jw, Jx, aec, rZ, aed, aee, aef, Jy, aeg, aeh, r0 i
	var co, aei, aej, dr, Jz, JA, JB, JC, aek, JD, JE, r1, r2, JF, ael, aem i
	var em, en, iN, aen, r3, aeo, cp, aY, aep, JG, iO, aeq, JH, gl, JI, JJ i
	var aer, JK, aes, JL, aet, JM, aeu, aev, JN, cq, aZ, aew, aex, iP, aey, aez i
	var aeA, JO, r4, aeB, cr, ds, JP, JQ, JR, JS, r5, r6, r7, JT, cs, JU i
	var r8, JV, aeC, aeD, f, aeE, JW, aeF, JX, aeG, r9, gm, ct, sa, aeH, aeI i
	var aeJ, aeK, JY, sb, JZ, aeL, J0, aeM, iQ, sc, J1, J2, sd, iR, bl, iS i
	var gn, iT, J3, se, J4, sf, J5, J6, iU, J7, J8, F, gp, eo, aeN, J9 i
	var Ka, gq, aeO, Kb, sg, sh, aeP, si, sj, sk, Kc, Kd, sl, aeQ, ep, sm i
	var aeR, sn, so, aeS, sp, sq, sr, Ke, Kf, ss, aeT, dt, st, aeU, aeV, Kg i
	var aeW, Kh, aeX, aeY, Ki, Kj, aeZ, Kk, Kl, Km, su, Kn, Ko, Kp, ae0, Kq i
	var iV, ae1, ae2, sv, gr, Kr, Ks, Kt, ae3, sw, ae4, ae5, ae6, Ku, ae7, ae8 i
	var sx, cu, ae9, afa, du, Kv, Kw, afb, Kx, afc, Ky, Kz, KA, sy, KB, afd i
	var eq, gs, afe, sz, aff, afg, cv, a0, afh, KC, iW, afi, KD, gt, KE, KF i
	var afj, KG, afk, KH, afl, KI, afm, afn, KJ, cw, a1, afo, afp, afq, afr, afs i
	var KK, KL, aft, an, KM, afu, KN, afv, iX, sA, KO, KP, sB, bm, iY, gu i
	var iZ, KQ, sC, KR, sD, KS, KT, i0, KU, KV, G, gv, er, afw, KW, KX i
	var gw, afx, KY, sE, sF, afy, sG, sH, sI, KZ, K0, sJ, afz, es, sK, afA i
	var sL, sM, afB, sN, sO, sP, K1, K2, sQ, afC, dv, sR, afD, K3, afE, K4 i
	var afF, K5, afG, afH, K6, K7, afI, K8, K9, La, sS, Lb, Lc, Ld, afJ, i1 i
	var afK, afL, sT, gx, Le, Lf, Lg, afM, sU, afN, afO, afP, Lh, afQ, afR, sV i
	var cx, afS, afT, dw, Li, Lj, afU, Lk, afV, Ll, Lm, afW, sW, Ln, afX, et i
	var gy, afY, sX, afZ, af0, a2, af1, Lo, i2, af2, Lp, gz, Lq, Lr, af3, Ls i
	var af4, Lt, af5, Lu, af6, af7, Lv, cy, a3, af8, af9, aga, agb, agc, agd, Lw i
	var Lx, age, aw, eu, sY, Ly, Lz, ev, sZ, LA, agf, LB, agg, i3, s0, LC i
	var LD, s1, gA, bn, i4, gB, i5, LE, s2, LF, s3, LG, LH, i6, LI, LJ i
	var K, gC, ew, agh, LK, LL, gD, agi, LM, s4, s5, agj, s6, s7, s8, LN i
	var LO, s9, agk, ex, ta, agl, tb, tc, agm, td, te, tf, LP, LQ, tg, agn i
	var dx, th, ago, agp, LR, agq, LS, agr, ags, LT, LU, agt, LV, LW, LX, ti i
	var LY, LZ, L0, agu, L5, i7, agv, agw, tj, gE, L8, Ma, Mb, agx, tk, agy i
	var agz, agA, Mc, agB, agC, tl, cz, agD, agE, dy, Md, Me, Mf, Mg, agF, Mh i
	var Mi, tm, tn, Mj, agG, agH, ey, ez, i8, agI, to, agJ, cA, a4, agK, Mk i
	var i9, agL, Ml, gF, Mm, Mn, agM, Mo, agN, Mp, agO, Mq, agP, agQ, Mr, cB i
	var a5, agR, agS, ja, agT, agU, agV, Ms, tp, agW, dz, eA, jb, jc, jd, Mt i
	var tq, tr, ts, Mu, eB, Mv, X, Y i
	var eC, cC, eD, eE, eF, eG, eH, eI, eJ j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = MD, MG, Nl, No, N5, N8, OT, OW, PK, PN, QB, QE, Rw, Rz, Sw, Sz
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Tw, Tz, Uv, Uy, Vn, Vq, Wf, Wi, W8, Xb, X0, X3, YS, YV, ZM, ZP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aaD, aaG, abw, abz, acv, acy, ade, adh, adZ, ad2, aeQ, aeT, afz, afC, agk, agn
	Mw = m.G0
	c = Mw - 160
	m.G0 = c
	tt = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	Mx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	tu = *I(p.Add(a, base.MemoryEA(m, v(u(Mx)), 32, 4)))
	if tu != 28511 {
		goto fT
	}
	gG = l1 + l2
	switch tt + -1 {
	case 0:
		goto fU
	case 1:
		goto fV
	default:
	case 3:
		goto fW
	}
	eI = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = eI
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = eI
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = gG
	*I(p.Add(a, v(u(c))+84)) = l1
	ci = 0
	*I(p.Add(a, v(u(c))+80)) = ci
	Hp = 14050636
	*I(p.Add(a, v(u(c))+76)) = Hp
	*I(p.Add(a, v(u(c))+72)) = ci
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = eI
	Hq = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 133, 2))) = h(Hq)
	*I(p.Add(a, v(u(c))+128)) = l1
	*I(p.Add(a, v(u(c))+124)) = ci
	*I(p.Add(a, v(u(c))+120)) = l0
	Hr = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(c))+92)) = Hr
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = eI
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = eI
	*J(p.Add(a, v(u(c))+24)) = eI
	*I(p.Add(a, v(u(c))+20)) = Hr
	*I(p.Add(a, v(u(c))+16)) = l3 + l4
	*I(p.Add(a, v(u(c))+12)) = l3
	*I(p.Add(a, v(u(c))+8)) = ci
	*I(p.Add(a, v(u(c))+4)) = Hp
	*I(p.Add(a, u(c))) = ci
	*H(p.Add(a, v(u(c))+61)) = h(Hq)
	*I(p.Add(a, v(u(c))+56)) = l3
	*I(p.Add(a, v(u(c))+52)) = ci
	*I(p.Add(a, v(u(c))+48)) = l0
	aci = l5
	acj = c
	ack = c + 102
	acl = c + 96
	f3 = ci
	qQ = ci
	acn = c + 30
	acp = c + 24
	ach = aci
	e = acj
	Hs = ack
	Ht = acl
	qP = f3
	bh = qQ
	acm = acn
	aco = acp
cO:
	Hu = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 4)))
	if Hu == 0 {
		goto fX
	}
	acq = *I(p.Add(a, v(u(e))+80))
	Hv = acq << 1
	acr = *I(p.Add(a, v(u(e))+76))
	iu = acr
	qR = Hu
fY:
	Hw = i(*H(p.Add(a, base.MemoryEA(m, v(u(iu)), 0, 2))))
	if Hw != 0 {
		goto fZ
	}
	Hx = iu + Hv
	qS = qR + -1
	if qS != 0 {
		iu = Hx
		qR = qS
		goto fY
	}
	*I(p.Add(a, v(u(e))+124)) = qS
	*I(p.Add(a, v(u(e))+76)) = Hx
fX:
	iv = qP
f0:
	bi = *I(p.Add(a, v(u(e))+84))
	iw = *I(p.Add(a, v(u(e))+88))
	if u(iw) <= u(bi) {
		goto g
	}
	f4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 1))))
	ix = f4 & 255
	if -1 < f4 {
		C = ix
		f5 = 1
		goto bq
	}
	if 4294967263 < u(f4) {
		goto f1
	}
	if u(f4) < 4294967234 {
		goto g
	}
	if u(iw) < u(bi+2) {
		goto g
	}
	Hy = i(*B(p.Add(a, base.MemoryEA(m, v(u(bi)), 1, 1))))
	if Hy&192 != 128 {
		goto g
	}
	C = Hy&63 | ix<<6&1984
	f5 = 2
bq:
	*I(p.Add(a, v(u(e))+84)) = bi + f5
	ed = *I(p.Add(a, v(u(e))+92))
	acs = i(*B(p.Add(a, base.MemoryEA(m, v(u(ed)), 24, 1))))
	if acs != 1 {
		HO = ed
		goto cP
	}
	HE = *I(p.Add(a, base.MemoryEA(m, v(u(ed)), 32, 4)))
	HF = i(*S(p.Add(a, base.MemoryEA(m, v(u(HE+C&4095)), 0, 1))))
	if -1 < HF {
		goto A
	}
	f6 = *I(p.Add(a, v(u(e))+116))
	act = i(*B(p.Add(a, base.MemoryEA(m, v(u(HE+f6&4095)), 0, 1))))
	if act&64 == 0 {
		goto A
	}
	HG = *I(p.Add(a, v(u(ed))+28))
	qV = *I(p.Add(a, base.MemoryEA(m, v(u(HG)), 0, 4)))
	qW = *I(p.Add(a, base.MemoryEA(m, v(u(HG)), 4, 4)))
	if qV == qW {
		goto A
	}
	acu = base.I32_div_s(qW-qV, i(84))
	qX = acu
	qY = qV
f2:
	qZ = i(u(qX) >> 1)
	HH = 84
	HI = qY + qZ*HH
	q0 = *I(p.Add(a, base.MemoryEA(m, v(u(HI)), 0, 4)))
	acv = base.B2i32(u(q0) < u(C))
	if u(q0) < u(C) {
		goto f3
	}
	ee = qY
f4:
	if u(q0) < u(C) {
		goto f5
	}
	q1 = qZ
f6:
	if q1 != 0 {
		qX = q1
		qY = ee
		goto f2
	}
	if ee == qW {
		goto A
	}
	acw = *I(p.Add(a, base.MemoryEA(m, v(u(ee)), 0, 4)))
	if acw != C {
		goto A
	}
	q2 = *I(p.Add(a, base.MemoryEA(m, v(u(ee)), 16, 4)))
	q3 = *I(p.Add(a, base.MemoryEA(m, v(u(ee)), 20, 4)))
	if q2 == q3 {
		goto A
	}
	acx = base.I32_div_s(q3-q2, i(84))
	q4 = q2
	q5 = acx
f7:
	q6 = i(u(q5) >> 1)
	HJ = 84
	HK = q4 + q6*HJ
	q7 = *I(p.Add(a, base.MemoryEA(m, v(u(HK)), 0, 4)))
	acy = base.B2i32(u(q7) < u(f6))
	if u(q7) < u(f6) {
		goto f8
	}
	dm = q4
f9:
	if u(q7) < u(f6) {
		goto ga
	}
	q8 = q6
gb:
	if q8 != 0 {
		q4 = dm
		q5 = q8
		goto f7
	}
	if dm == q3 {
		goto A
	}
	acz = *I(p.Add(a, base.MemoryEA(m, v(u(dm)), 0, 4)))
	if acz != f6 {
		goto A
	}
	acA = *I(p.Add(a, u(ed)))
	if acA != 2 {
		goto gc
	}
	*I(p.Add(a, v(u(e))+124)) = 7
	HL = dm + iv<<1 + 34
gd:
	*I(p.Add(a, v(u(e))+116)) = 0
	*I(p.Add(a, v(u(e))+80)) = 3
	*I(p.Add(a, v(u(e))+76)) = HL
	acB = i(*H(p.Add(a, base.MemoryEA(m, v(u(dm+iv<<1)), 28, 2))))
	ef = acB
br:
	f8 = ef & 65535
	if f8 == 0 {
		am = f8
		goto w
	}
	acT = *I(p.Add(a, v(u(e))+120))
	re = *I(p.Add(a, base.MemoryEA(m, v(u(acT)), 32, 4)))
	if re == 0 {
		am = f8
		goto w
	}
	acU = *I(p.Add(a, base.MemoryEA(m, v(u(re)), 0, 4)))
	if acU == 0 {
		aV = f8
		goto cQ
	}
	acV = *I(p.Add(a, v(u(e))+72))
	if acV != 0 {
		aV = f8
		goto cQ
	}
	ck = e + 72
	aU = ef & 65535
	acW = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 48, 4)))
	H7 = *I(p.Add(a, base.MemoryEA(m, v(u(acW)), 32, 4)))
	if H7 == 15995908 {
		cl = aU
		goto aa
	}
	if u(aU) < 7239 {
		cl = aU
		goto aa
	}
	iA = *I(p.Add(a, base.MemoryEA(m, v(u(H7)), 0, 4)))
	acX = i(*H(p.Add(a, base.MemoryEA(m, v(u(iA)), 84, 2))))
	if u(acX) < u(aU) {
		cl = aU
		goto aa
	}
	H8 = *I(p.Add(a, v(u(iA))+80))
	if H8 < 1 {
		cl = aU
		goto aa
	}
	f9 = iA + 20
	H9 = H8
ge:
	Ia = i(*H(p.Add(a, base.MemoryEA(m, v(u(f9+-4)), 0, 2))))
	if u(aU) < u(Ia) {
		goto cR
	}
	acY = i(*H(p.Add(a, base.MemoryEA(m, v(u(f9+-2)), 0, 2))))
	if u(acY) < u(aU) {
		goto cR
	}
	Ib = i(*H(p.Add(a, base.MemoryEA(m, v(u(f9)), 0, 2))))
	if iA != 15995968 {
		goto cS
	}
	if Ib&65535 != 0 {
		goto cS
	}
	acZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ck)), 61, 1))))
	Ic = (acZ ^ -1) & 1
	*B(p.Add(a, v(u(ck))+61)) = b(Ic)
	if Ic != 0 {
		cl = aU
		goto aa
	}
	ac0 = *I(p.Add(a, v(u(ck))+52))
	Id = 1
	*I(p.Add(a, v(u(ck))+52)) = ac0 + Id
	ac1 = *I(p.Add(a, v(u(ck))+4))
	ac2 = *I(p.Add(a, v(u(ck))+8))
	*I(p.Add(a, v(u(ck))+4)) = ac1 - ac2<<(uint(Id)%32)
	cl = 64390
aa:
	aV = cl & 65535
cQ:
	ac3 = *I(p.Add(a, base.MemoryEA(m, v(u(re)), 8, 4)))
	if ac3 == 0 {
		am = aV
		goto w
	}
	ac4 = *I(p.Add(a, v(u(e))+120))
	ac5 = *I(p.Add(a, base.MemoryEA(m, v(u(ac4)), 32, 4)))
	ac6 = *I(p.Add(a, base.MemoryEA(m, v(u(ac5)), 8, 4)))
	if ac6 != 1 {
		am = aV
		goto w
	}
	if 31 < u(aV) {
		am = aV
		goto w
	}
	ac7 = *I(p.Add(a, v(u(e))+72))
	if ac7 != 2 {
		am = aV
		goto w
	}
	if 29 < u(aV) {
		goto cT
	}
	if i(1)<<(uint(aV)%32)&537288448 == 0 {
		goto cT
	}
	am = aV | 256
w:
	Ig = *I(p.Add(a, v(u(e))+52))
	if Ig == 0 {
		goto cU
	}
	ac9 = *I(p.Add(a, v(u(e))+8))
	Ih = ac9 << 1
	ada = *I(p.Add(a, v(u(e))+4))
	iB = ada
	rf = Ig
gf:
	Ii = i(*H(p.Add(a, base.MemoryEA(m, v(u(iB)), 0, 2))))
	if Ii != 0 {
		goto gg
	}
	Ij = iB + Ih
	rg = rf + -1
	if rg != 0 {
		iB = Ij
		rf = rg
		goto gf
	}
	*I(p.Add(a, v(u(e))+52)) = rg
	*I(p.Add(a, v(u(e))+4)) = Ij
cU:
	bj = *I(p.Add(a, v(u(e))+12))
	iC = *I(p.Add(a, v(u(e))+16))
	if u(iC) <= u(bj) {
		goto h
	}
	ga = i(*S(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 1))))
	iD = ga & 255
	if -1 < ga {
		D = iD
		gb = 1
		goto bs
	}
	if 4294967263 < u(ga) {
		goto gh
	}
	if u(ga) < 4294967234 {
		goto h
	}
	if u(iC) < u(bj+2) {
		goto h
	}
	Ik = i(*B(p.Add(a, base.MemoryEA(m, v(u(bj)), 1, 1))))
	if Ik&192 != 128 {
		goto h
	}
	D = Ik&63 | iD<<6&1984
	gb = 2
bs:
	*I(p.Add(a, v(u(e))+12)) = bj + gb
	eg = *I(p.Add(a, v(u(e))+20))
	adb = i(*B(p.Add(a, base.MemoryEA(m, v(u(eg)), 24, 1))))
	if adb != 1 {
		IB = eg
		goto cV
	}
	Iq = *I(p.Add(a, base.MemoryEA(m, v(u(eg)), 32, 4)))
	Ir = i(*S(p.Add(a, base.MemoryEA(m, v(u(Iq+D&4095)), 0, 1))))
	if -1 < Ir {
		goto B
	}
	gc = *I(p.Add(a, v(u(e))+44))
	adc = i(*B(p.Add(a, base.MemoryEA(m, v(u(Iq+gc&4095)), 0, 1))))
	if adc&64 == 0 {
		goto B
	}
	Is = *I(p.Add(a, v(u(eg))+28))
	rj = *I(p.Add(a, base.MemoryEA(m, v(u(Is)), 0, 4)))
	rk = *I(p.Add(a, base.MemoryEA(m, v(u(Is)), 4, 4)))
	if rj == rk {
		goto B
	}
	add = base.I32_div_s(rk-rj, i(84))
	rl = add
	rm = rj
gi:
	rn = i(u(rl) >> 1)
	It = 84
	Iu = rm + rn*It
	ro = *I(p.Add(a, base.MemoryEA(m, v(u(Iu)), 0, 4)))
	ade = base.B2i32(u(ro) < u(D))
	if u(ro) < u(D) {
		goto gj
	}
	eh = rm
gk:
	if u(ro) < u(D) {
		goto gl
	}
	rp = rn
gm:
	if rp != 0 {
		rl = rp
		rm = eh
		goto gi
	}
	if eh == rk {
		goto B
	}
	adf = *I(p.Add(a, base.MemoryEA(m, v(u(eh)), 0, 4)))
	if adf != D {
		goto B
	}
	rq = *I(p.Add(a, base.MemoryEA(m, v(u(eh)), 16, 4)))
	rr = *I(p.Add(a, base.MemoryEA(m, v(u(eh)), 20, 4)))
	if rq == rr {
		goto B
	}
	adg = base.I32_div_s(rr-rq, i(84))
	rs = rq
	rt = adg
gn:
	ru = i(u(rt) >> 1)
	Iv = 84
	Iw = rs + ru*Iv
	rv = *I(p.Add(a, base.MemoryEA(m, v(u(Iw)), 0, 4)))
	adh = base.B2i32(u(rv) < u(gc))
	if u(rv) < u(gc) {
		goto gp
	}
	do = rs
gq:
	if u(rv) < u(gc) {
		goto gr
	}
	rw = ru
gs:
	if rw != 0 {
		rs = do
		rt = rw
		goto gn
	}
	if do == rr {
		goto B
	}
	adi = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 0, 4)))
	if adi != gc {
		goto B
	}
	Ix = *I(p.Add(a, u(e)))
	adj = *I(p.Add(a, u(eg)))
	if adj != 2 {
		goto gt
	}
	*I(p.Add(a, v(u(e))+52)) = 7
	Iy = do + Ix<<1 + 34
gu:
	*I(p.Add(a, v(u(e))+44)) = 0
	*I(p.Add(a, v(u(e))+8)) = 3
	*I(p.Add(a, v(u(e))+4)) = Iy
	adk = i(*H(p.Add(a, base.MemoryEA(m, v(u(do+Ix<<1)), 28, 2))))
	ei = adk
bt:
	ge = ei & 65535
	if ge == 0 {
		av = ge
		goto x
	}
	adD = *I(p.Add(a, v(u(e))+48))
	rC = *I(p.Add(a, base.MemoryEA(m, v(u(adD)), 32, 4)))
	if rC == 0 {
		av = ge
		goto x
	}
	adE = *I(p.Add(a, base.MemoryEA(m, v(u(rC)), 0, 4)))
	if adE == 0 {
		aX = ge
		goto cW
	}
	adF = *I(p.Add(a, u(e)))
	if adF != 0 {
		aX = ge
		goto cW
	}
	aW = ei & 65535
	adG = *I(p.Add(a, v(u(e))+48))
	IS = *I(p.Add(a, base.MemoryEA(m, v(u(adG)), 32, 4)))
	if IS == 15995908 {
		cn = aW
		goto ab
	}
	if u(aW) < 7239 {
		cn = aW
		goto ab
	}
	iG = *I(p.Add(a, base.MemoryEA(m, v(u(IS)), 0, 4)))
	adH = i(*H(p.Add(a, base.MemoryEA(m, v(u(iG)), 84, 2))))
	if u(adH) < u(aW) {
		cn = aW
		goto ab
	}
	IT = *I(p.Add(a, v(u(iG))+80))
	if IT < 1 {
		cn = aW
		goto ab
	}
	gf = iG + 20
	IU = IT
gv:
	IV = i(*H(p.Add(a, base.MemoryEA(m, v(u(gf+-4)), 0, 2))))
	if u(aW) < u(IV) {
		goto cX
	}
	adI = i(*H(p.Add(a, base.MemoryEA(m, v(u(gf+-2)), 0, 2))))
	if u(adI) < u(aW) {
		goto cX
	}
	IW = i(*H(p.Add(a, base.MemoryEA(m, v(u(gf)), 0, 2))))
	if iG != 15995968 {
		goto cY
	}
	if IW&65535 != 0 {
		goto cY
	}
	adJ = i(*B(p.Add(a, v(u(e))+61)))
	IX = (adJ ^ -1) & 1
	*B(p.Add(a, v(u(e))+61)) = b(IX)
	if IX != 0 {
		cn = aW
		goto ab
	}
	adK = *I(p.Add(a, v(u(e))+52))
	IY = 1
	*I(p.Add(a, v(u(e))+52)) = adK + IY
	adL = *I(p.Add(a, v(u(e))+4))
	adM = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(e))+4)) = adL - adM<<(uint(IY)%32)
	cn = 64390
ab:
	aX = cn & 65535
cW:
	adN = *I(p.Add(a, base.MemoryEA(m, v(u(rC)), 8, 4)))
	if adN == 0 {
		av = aX
		goto x
	}
	adO = *I(p.Add(a, v(u(e))+48))
	adP = *I(p.Add(a, base.MemoryEA(m, v(u(adO)), 32, 4)))
	adQ = *I(p.Add(a, base.MemoryEA(m, v(u(adP)), 8, 4)))
	if adQ != 1 {
		av = aX
		goto x
	}
	if 31 < u(aX) {
		av = aX
		goto x
	}
	adR = *I(p.Add(a, u(e)))
	if adR != 2 {
		av = aX
		goto x
	}
	if 29 < u(aX) {
		goto cZ
	}
	if i(1)<<(uint(aX)%32)&537288448 == 0 {
		goto cZ
	}
	av = aX | 256
x:
	ej = *I(p.Add(a, v(u(e))+72))
	if am < 0 {
		goto c0
	}
	if am != av {
		goto c0
	}
	rD = *I(p.Add(a, u(e)))
	if ej != bh {
		goto gw
	}
	if rD == bh {
		f3 = bh
		qP = f3
		goto cO
	}
gw:
	if ej != rD {
		I2 = rD
		iH = am
		goto c1
	}
	JP = am
	JQ = ej
	JR = am
gx:
	JS = bh + 1
	if JS != 3 {
		f3 = JQ
		qQ = JS
		qP = f3
		bh = qQ
		goto cO
	}
	r5 = e
	r6 = JP
	r7 = JR
c2:
	X = r7 - r6
	Y = r5
b:
	m.G0 = Y + 160
	return X
gy:
	if eW != 0 {
		goto gz
	}
	Mv = ao - aa
gA:
	X = Mv
	Y = c
	goto b
aG:
	X = 1
	Y = eB
	goto b
fV:
	eJ = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = eJ
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = eJ
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = gG
	*I(p.Add(a, v(u(c))+84)) = l1
	cs = 0
	*I(p.Add(a, v(u(c))+80)) = cs
	JU = 14050636
	*I(p.Add(a, v(u(c))+76)) = JU
	*I(p.Add(a, v(u(c))+72)) = cs
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = eJ
	r8 = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 133, 2))) = h(r8)
	*I(p.Add(a, v(u(c))+128)) = l1
	*I(p.Add(a, v(u(c))+124)) = cs
	*I(p.Add(a, v(u(c))+120)) = l0
	JV = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(c))+92)) = JV
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = eJ
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = eJ
	*J(p.Add(a, v(u(c))+24)) = eJ
	*I(p.Add(a, v(u(c))+20)) = JV
	*I(p.Add(a, v(u(c))+16)) = l3 + l4
	*I(p.Add(a, v(u(c))+12)) = l3
	*I(p.Add(a, v(u(c))+8)) = cs
	*I(p.Add(a, v(u(c))+4)) = JU
	*I(p.Add(a, u(c))) = cs
	*H(p.Add(a, v(u(c))+61)) = h(r8)
	*I(p.Add(a, v(u(c))+56)) = l3
	*I(p.Add(a, v(u(c))+52)) = cs
	*I(p.Add(a, v(u(c))+48)) = l0
	aeD = l5
	aeE = c
	aeF = c + 102
	aeG = c + 96
	gm = cs
	sa = cs
	aeI = c + 30
	aeK = c + 24
	sb = r8
	aeC = aeD
	f = aeE
	JW = aeF
	JX = aeG
	r9 = gm
	ct = sa
	aeH = aeI
	aeJ = aeK
	JY = sb
c3:
	JZ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 124, 4)))
	if JZ == 0 {
		goto gB
	}
	aeL = *I(p.Add(a, v(u(f))+80))
	J0 = aeL << 1
	aeM = *I(p.Add(a, v(u(f))+76))
	iQ = aeM
	sc = JZ
gC:
	J1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(iQ)), 0, 2))))
	if J1 != 0 {
		goto gD
	}
	J2 = iQ + J0
	sd = sc + -1
	if sd != 0 {
		iQ = J2
		sc = sd
		goto gC
	}
	*I(p.Add(a, v(u(f))+124)) = sd
	*I(p.Add(a, v(u(f))+76)) = J2
gB:
	iR = r9
gE:
	bl = *I(p.Add(a, v(u(f))+84))
	iS = *I(p.Add(a, v(u(f))+88))
	if u(iS) <= u(bl) {
		goto i
	}
	gn = i(*S(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 1))))
	iT = gn & 255
	if -1 < gn {
		F = iT
		gp = 1
		goto bu
	}
	if 4294967263 < u(gn) {
		goto gF
	}
	if u(gn) < 4294967234 {
		goto i
	}
	if u(iS) < u(bl+2) {
		goto i
	}
	J3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 1, 1))))
	if J3&192 != 128 {
		goto i
	}
	F = J3&63 | iT<<6&1984
	gp = 2
bu:
	*I(p.Add(a, v(u(f))+84)) = bl + gp
	eo = *I(p.Add(a, v(u(f))+92))
	aeN = i(*B(p.Add(a, base.MemoryEA(m, v(u(eo)), 24, 1))))
	if aeN != 1 {
		Kj = eo
		goto c4
	}
	J9 = *I(p.Add(a, base.MemoryEA(m, v(u(eo)), 32, 4)))
	Ka = i(*S(p.Add(a, base.MemoryEA(m, v(u(J9+F&4095)), 0, 1))))
	if -1 < Ka {
		goto C
	}
	gq = *I(p.Add(a, v(u(f))+116))
	aeO = i(*B(p.Add(a, base.MemoryEA(m, v(u(J9+gq&4095)), 0, 1))))
	if aeO&64 == 0 {
		goto C
	}
	Kb = *I(p.Add(a, v(u(eo))+28))
	sg = *I(p.Add(a, base.MemoryEA(m, v(u(Kb)), 0, 4)))
	sh = *I(p.Add(a, base.MemoryEA(m, v(u(Kb)), 4, 4)))
	if sg == sh {
		goto C
	}
	aeP = base.I32_div_s(sh-sg, i(84))
	si = aeP
	sj = sg
gG:
	sk = i(u(si) >> 1)
	Kc = 84
	Kd = sj + sk*Kc
	sl = *I(p.Add(a, base.MemoryEA(m, v(u(Kd)), 0, 4)))
	aeQ = base.B2i32(u(sl) < u(F))
	if u(sl) < u(F) {
		goto gH
	}
	ep = sj
gI:
	if u(sl) < u(F) {
		goto gJ
	}
	sm = sk
gK:
	if sm != 0 {
		si = sm
		sj = ep
		goto gG
	}
	if ep == sh {
		goto C
	}
	aeR = *I(p.Add(a, base.MemoryEA(m, v(u(ep)), 0, 4)))
	if aeR != F {
		goto C
	}
	sn = *I(p.Add(a, base.MemoryEA(m, v(u(ep)), 16, 4)))
	so = *I(p.Add(a, base.MemoryEA(m, v(u(ep)), 20, 4)))
	if sn == so {
		goto C
	}
	aeS = base.I32_div_s(so-sn, i(84))
	sp = sn
	sq = aeS
gL:
	sr = i(u(sq) >> 1)
	Ke = 84
	Kf = sp + sr*Ke
	ss = *I(p.Add(a, base.MemoryEA(m, v(u(Kf)), 0, 4)))
	aeT = base.B2i32(u(ss) < u(gq))
	if u(ss) < u(gq) {
		goto gM
	}
	dt = sp
gN:
	if u(ss) < u(gq) {
		goto gO
	}
	st = sr
gP:
	if st != 0 {
		sp = dt
		sq = st
		goto gL
	}
	if dt == so {
		goto C
	}
	aeU = *I(p.Add(a, base.MemoryEA(m, v(u(dt)), 0, 4)))
	if aeU != gq {
		goto C
	}
	aeV = *I(p.Add(a, u(eo)))
	if aeV != 2 {
		goto gQ
	}
	*I(p.Add(a, v(u(f))+124)) = 7
	Kg = dt + iR<<1 + 34
gR:
	*I(p.Add(a, v(u(f))+116)) = 0
	*I(p.Add(a, v(u(f))+80)) = 3
	*I(p.Add(a, v(u(f))+76)) = Kg
	aeW = i(*H(p.Add(a, base.MemoryEA(m, v(u(dt+iR<<1)), 28, 2))))
	eq = aeW
bv:
	gs = eq & 65535
	if gs == 0 {
		an = gs
		goto y
	}
	afe = *I(p.Add(a, v(u(f))+120))
	sz = *I(p.Add(a, base.MemoryEA(m, v(u(afe)), 32, 4)))
	if sz == 0 {
		an = gs
		goto y
	}
	aff = *I(p.Add(a, base.MemoryEA(m, v(u(sz)), 0, 4)))
	if aff == 0 {
		a1 = gs
		goto c5
	}
	afg = *I(p.Add(a, v(u(f))+72))
	if afg != 0 {
		a1 = gs
		goto c5
	}
	cv = f + 72
	a0 = eq & 65535
	afh = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 48, 4)))
	KC = *I(p.Add(a, base.MemoryEA(m, v(u(afh)), 32, 4)))
	if KC == 15995908 {
		cw = a0
		goto ac
	}
	if u(a0) < 7239 {
		cw = a0
		goto ac
	}
	iW = *I(p.Add(a, base.MemoryEA(m, v(u(KC)), 0, 4)))
	afi = i(*H(p.Add(a, base.MemoryEA(m, v(u(iW)), 84, 2))))
	if u(afi) < u(a0) {
		cw = a0
		goto ac
	}
	KD = *I(p.Add(a, v(u(iW))+80))
	if KD < 1 {
		cw = a0
		goto ac
	}
	gt = iW + 20
	KE = KD
gS:
	KF = i(*H(p.Add(a, base.MemoryEA(m, v(u(gt+-4)), 0, 2))))
	if u(a0) < u(KF) {
		goto c6
	}
	afj = i(*H(p.Add(a, base.MemoryEA(m, v(u(gt+-2)), 0, 2))))
	if u(afj) < u(a0) {
		goto c6
	}
	KG = i(*H(p.Add(a, base.MemoryEA(m, v(u(gt)), 0, 2))))
	if iW != 15995968 {
		goto c7
	}
	if KG&65535 != 0 {
		goto c7
	}
	afk = i(*B(p.Add(a, base.MemoryEA(m, v(u(cv)), 61, 1))))
	KH = (afk ^ -1) & 1
	*B(p.Add(a, v(u(cv))+61)) = b(KH)
	if KH != 0 {
		cw = a0
		goto ac
	}
	afl = *I(p.Add(a, v(u(cv))+52))
	KI = 1
	*I(p.Add(a, v(u(cv))+52)) = afl + KI
	afm = *I(p.Add(a, v(u(cv))+4))
	afn = *I(p.Add(a, v(u(cv))+8))
	*I(p.Add(a, v(u(cv))+4)) = afm - afn<<(uint(KI)%32)
	cw = 64390
ac:
	a1 = cw & 65535
c5:
	afo = *I(p.Add(a, base.MemoryEA(m, v(u(sz)), 8, 4)))
	if afo == 0 {
		an = a1
		goto y
	}
	afp = *I(p.Add(a, v(u(f))+120))
	afq = *I(p.Add(a, base.MemoryEA(m, v(u(afp)), 32, 4)))
	afr = *I(p.Add(a, base.MemoryEA(m, v(u(afq)), 8, 4)))
	if afr != 1 {
		an = a1
		goto y
	}
	if 31 < u(a1) {
		an = a1
		goto y
	}
	afs = *I(p.Add(a, v(u(f))+72))
	if afs != 2 {
		an = a1
		goto y
	}
	if 29 < u(a1) {
		goto c8
	}
	if i(1)<<(uint(a1)%32)&537288448 == 0 {
		goto c8
	}
	an = a1 | 256
y:
	KM = *I(p.Add(a, v(u(f))+52))
	if KM == 0 {
		goto c9
	}
	afu = *I(p.Add(a, v(u(f))+8))
	KN = afu << 1
	afv = *I(p.Add(a, v(u(f))+4))
	iX = afv
	sA = KM
gT:
	KO = i(*H(p.Add(a, base.MemoryEA(m, v(u(iX)), 0, 2))))
	if KO != 0 {
		goto gU
	}
	KP = iX + KN
	sB = sA + -1
	if sB != 0 {
		iX = KP
		sA = sB
		goto gT
	}
	*I(p.Add(a, v(u(f))+52)) = sB
	*I(p.Add(a, v(u(f))+4)) = KP
c9:
	bm = *I(p.Add(a, v(u(f))+12))
	iY = *I(p.Add(a, v(u(f))+16))
	if u(iY) <= u(bm) {
		goto j
	}
	gu = i(*S(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 1))))
	iZ = gu & 255
	if -1 < gu {
		G = iZ
		gv = 1
		goto bw
	}
	if 4294967263 < u(gu) {
		goto gV
	}
	if u(gu) < 4294967234 {
		goto j
	}
	if u(iY) < u(bm+2) {
		goto j
	}
	KQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bm)), 1, 1))))
	if KQ&192 != 128 {
		goto j
	}
	G = KQ&63 | iZ<<6&1984
	gv = 2
bw:
	*I(p.Add(a, v(u(f))+12)) = bm + gv
	er = *I(p.Add(a, v(u(f))+20))
	afw = i(*B(p.Add(a, base.MemoryEA(m, v(u(er)), 24, 1))))
	if afw != 1 {
		K7 = er
		goto da
	}
	KW = *I(p.Add(a, base.MemoryEA(m, v(u(er)), 32, 4)))
	KX = i(*S(p.Add(a, base.MemoryEA(m, v(u(KW+G&4095)), 0, 1))))
	if -1 < KX {
		goto D
	}
	gw = *I(p.Add(a, v(u(f))+44))
	afx = i(*B(p.Add(a, base.MemoryEA(m, v(u(KW+gw&4095)), 0, 1))))
	if afx&64 == 0 {
		goto D
	}
	KY = *I(p.Add(a, v(u(er))+28))
	sE = *I(p.Add(a, base.MemoryEA(m, v(u(KY)), 0, 4)))
	sF = *I(p.Add(a, base.MemoryEA(m, v(u(KY)), 4, 4)))
	if sE == sF {
		goto D
	}
	afy = base.I32_div_s(sF-sE, i(84))
	sG = afy
	sH = sE
gW:
	sI = i(u(sG) >> 1)
	KZ = 84
	K0 = sH + sI*KZ
	sJ = *I(p.Add(a, base.MemoryEA(m, v(u(K0)), 0, 4)))
	afz = base.B2i32(u(sJ) < u(G))
	if u(sJ) < u(G) {
		goto gX
	}
	es = sH
gY:
	if u(sJ) < u(G) {
		goto gZ
	}
	sK = sI
g0:
	if sK != 0 {
		sG = sK
		sH = es
		goto gW
	}
	if es == sF {
		goto D
	}
	afA = *I(p.Add(a, base.MemoryEA(m, v(u(es)), 0, 4)))
	if afA != G {
		goto D
	}
	sL = *I(p.Add(a, base.MemoryEA(m, v(u(es)), 16, 4)))
	sM = *I(p.Add(a, base.MemoryEA(m, v(u(es)), 20, 4)))
	if sL == sM {
		goto D
	}
	afB = base.I32_div_s(sM-sL, i(84))
	sN = sL
	sO = afB
g1:
	sP = i(u(sO) >> 1)
	K1 = 84
	K2 = sN + sP*K1
	sQ = *I(p.Add(a, base.MemoryEA(m, v(u(K2)), 0, 4)))
	afC = base.B2i32(u(sQ) < u(gw))
	if u(sQ) < u(gw) {
		goto g2
	}
	dv = sN
g3:
	if u(sQ) < u(gw) {
		goto g4
	}
	sR = sP
g5:
	if sR != 0 {
		sN = dv
		sO = sR
		goto g1
	}
	if dv == sM {
		goto D
	}
	afD = *I(p.Add(a, base.MemoryEA(m, v(u(dv)), 0, 4)))
	if afD != gw {
		goto D
	}
	K3 = *I(p.Add(a, u(f)))
	afE = *I(p.Add(a, u(er)))
	if afE != 2 {
		goto g6
	}
	*I(p.Add(a, v(u(f))+52)) = 7
	K4 = dv + K3<<1 + 34
g7:
	*I(p.Add(a, v(u(f))+44)) = 0
	*I(p.Add(a, v(u(f))+8)) = 3
	*I(p.Add(a, v(u(f))+4)) = K4
	afF = i(*H(p.Add(a, base.MemoryEA(m, v(u(dv+K3<<1)), 28, 2))))
	et = afF
bx:
	gy = et & 65535
	if gy == 0 {
		aw = gy
		goto z
	}
	afY = *I(p.Add(a, v(u(f))+48))
	sX = *I(p.Add(a, base.MemoryEA(m, v(u(afY)), 32, 4)))
	if sX == 0 {
		aw = gy
		goto z
	}
	afZ = *I(p.Add(a, base.MemoryEA(m, v(u(sX)), 0, 4)))
	if afZ == 0 {
		a3 = gy
		goto db
	}
	af0 = *I(p.Add(a, u(f)))
	if af0 != 0 {
		a3 = gy
		goto db
	}
	a2 = et & 65535
	af1 = *I(p.Add(a, v(u(f))+48))
	Lo = *I(p.Add(a, base.MemoryEA(m, v(u(af1)), 32, 4)))
	if Lo == 15995908 {
		cy = a2
		goto ad
	}
	if u(a2) < 7239 {
		cy = a2
		goto ad
	}
	i2 = *I(p.Add(a, base.MemoryEA(m, v(u(Lo)), 0, 4)))
	af2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(i2)), 84, 2))))
	if u(af2) < u(a2) {
		cy = a2
		goto ad
	}
	Lp = *I(p.Add(a, v(u(i2))+80))
	if Lp < 1 {
		cy = a2
		goto ad
	}
	gz = i2 + 20
	Lq = Lp
g8:
	Lr = i(*H(p.Add(a, base.MemoryEA(m, v(u(gz+-4)), 0, 2))))
	if u(a2) < u(Lr) {
		goto dc
	}
	af3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(gz+-2)), 0, 2))))
	if u(af3) < u(a2) {
		goto dc
	}
	Ls = i(*H(p.Add(a, base.MemoryEA(m, v(u(gz)), 0, 2))))
	if i2 != 15995968 {
		goto dd
	}
	if Ls&65535 != 0 {
		goto dd
	}
	af4 = i(*B(p.Add(a, v(u(f))+61)))
	Lt = (af4 ^ -1) & 1
	*B(p.Add(a, v(u(f))+61)) = b(Lt)
	if Lt != 0 {
		cy = a2
		goto ad
	}
	af5 = *I(p.Add(a, v(u(f))+52))
	Lu = 1
	*I(p.Add(a, v(u(f))+52)) = af5 + Lu
	af6 = *I(p.Add(a, v(u(f))+4))
	af7 = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(f))+4)) = af6 - af7<<(uint(Lu)%32)
	cy = 64390
ad:
	a3 = cy & 65535
db:
	af8 = *I(p.Add(a, base.MemoryEA(m, v(u(sX)), 8, 4)))
	if af8 == 0 {
		aw = a3
		goto z
	}
	af9 = *I(p.Add(a, v(u(f))+48))
	aga = *I(p.Add(a, base.MemoryEA(m, v(u(af9)), 32, 4)))
	agb = *I(p.Add(a, base.MemoryEA(m, v(u(aga)), 8, 4)))
	if agb != 1 {
		aw = a3
		goto z
	}
	if 31 < u(a3) {
		aw = a3
		goto z
	}
	agc = *I(p.Add(a, u(f)))
	if agc != 2 {
		aw = a3
		goto z
	}
	if 29 < u(a3) {
		goto de
	}
	if i(1)<<(uint(a3)%32)&537288448 == 0 {
		goto de
	}
	aw = a3 | 256
z:
	eu = *I(p.Add(a, v(u(f))+72))
	if an < 0 {
		goto df
	}
	if an != aw {
		goto df
	}
	sY = *I(p.Add(a, u(f)))
	if eu != ct {
		goto g9
	}
	if sY == ct {
		gm = ct
		r9 = gm
		goto c3
	}
g9:
	if eu != sY {
		Lz = sY
		ev = an
		goto dg
	}
	jb = an
	jc = eu
	jd = an
ch:
	Mt = 1
	if JY&Mt != 0 {
		gm = jc
		sa = Mt
		sb = 0
		r9 = gm
		ct = sa
		JY = sb
		goto c3
	}
	tq = f
	tr = jb
	ts = jd
dh:
	X = ts - tr
	Y = tq
	goto b
fW:
	eH = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = eH
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = eH
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = gG
	*I(p.Add(a, v(u(c))+84)) = l1
	b5 = 0
	*I(p.Add(a, v(u(c))+80)) = b5
	EI = 14050636
	*I(p.Add(a, v(u(c))+76)) = EI
	*I(p.Add(a, v(u(c))+72)) = b5
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = eH
	EJ = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 133, 2))) = h(EJ)
	*I(p.Add(a, v(u(c))+128)) = l1
	*I(p.Add(a, v(u(c))+124)) = b5
	*I(p.Add(a, v(u(c))+120)) = l0
	EK = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(c))+92)) = EK
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = eH
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = eH
	*J(p.Add(a, v(u(c))+24)) = eH
	*I(p.Add(a, v(u(c))+20)) = EK
	*I(p.Add(a, v(u(c))+16)) = l3 + l4
	*I(p.Add(a, v(u(c))+12)) = l3
	*I(p.Add(a, v(u(c))+8)) = b5
	*I(p.Add(a, v(u(c))+4)) = EI
	*I(p.Add(a, u(c))) = b5
	*H(p.Add(a, v(u(c))+61)) = h(EJ)
	*I(p.Add(a, v(u(c))+56)) = l3
	*I(p.Add(a, v(u(c))+52)) = b5
	*I(p.Add(a, v(u(c))+48)) = l0
	Zz = l5
	ZA = c
	fO = b5
	ZB = c + 102
	ZC = c + 96
	pq = b5
	ZE = c + 30
	ZG = c + 24
	Zy = Zz
	d = ZA
	pp = fO
	EL = ZB
	EM = ZC
	bd = pq
	ZD = ZE
	ZF = ZG
di:
	EN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 124, 4)))
	if EN == 0 {
		goto ha
	}
	ZH = *I(p.Add(a, v(u(d))+80))
	EO = ZH << 1
	ZI = *I(p.Add(a, v(u(d))+76))
	h3 = ZI
	pr = EN
hb:
	EP = i(*H(p.Add(a, base.MemoryEA(m, v(u(h3)), 0, 2))))
	if EP != 0 {
		goto hc
	}
	EQ = h3 + EO
	ps = pr + -1
	if ps != 0 {
		h3 = EQ
		pr = ps
		goto hb
	}
	*I(p.Add(a, v(u(d))+124)) = ps
	*I(p.Add(a, v(u(d))+76)) = EQ
ha:
	fP = pp
hd:
	be = *I(p.Add(a, v(u(d))+84))
	h4 = *I(p.Add(a, v(u(d))+88))
	if u(h4) <= u(be) {
		goto k
	}
	fQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 1))))
	h5 = fQ & 255
	if -1 < fQ {
		g = h5
		fR = 1
		goto by
	}
	if 4294967263 < u(fQ) {
		goto he
	}
	if u(fQ) < 4294967234 {
		goto k
	}
	if u(h4) < u(be+2) {
		goto k
	}
	ER = i(*B(p.Add(a, base.MemoryEA(m, v(u(be)), 1, 1))))
	if ER&192 != 128 {
		goto k
	}
	g = ER&63 | h5<<6&1984
	fR = 2
by:
	*I(p.Add(a, v(u(d))+84)) = be + fR
	h7 = *I(p.Add(a, v(u(d))+92))
	ZJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(h7)), 24, 1))))
	if ZJ != 1 {
		goto dj
	}
	EX = *I(p.Add(a, base.MemoryEA(m, v(u(h7)), 32, 4)))
	EY = i(*S(p.Add(a, base.MemoryEA(m, v(u(EX+g&4095)), 0, 1))))
	if -1 < EY {
		goto E
	}
	b6 = *I(p.Add(a, v(u(d))+116))
	ZK = i(*B(p.Add(a, base.MemoryEA(m, v(u(EX+b6&4095)), 0, 1))))
	if ZK&64 == 0 {
		goto E
	}
	EZ = *I(p.Add(a, v(u(h7))+28))
	pv = *I(p.Add(a, base.MemoryEA(m, v(u(EZ)), 0, 4)))
	pw = *I(p.Add(a, base.MemoryEA(m, v(u(EZ)), 4, 4)))
	if pv == pw {
		goto E
	}
	ZL = base.I32_div_s(pw-pv, i(84))
	px = ZL
	py = pv
hf:
	pz = i(u(px) >> 1)
	E0 = 84
	E1 = py + pz*E0
	pA = *I(p.Add(a, base.MemoryEA(m, v(u(E1)), 0, 4)))
	ZM = base.B2i32(u(pA) < u(g))
	if u(pA) < u(g) {
		goto hg
	}
	d8 = py
hh:
	if u(pA) < u(g) {
		goto hi
	}
	pB = pz
hj:
	if pB != 0 {
		px = pB
		py = d8
		goto hf
	}
	if d8 == pw {
		goto E
	}
	ZN = *I(p.Add(a, base.MemoryEA(m, v(u(d8)), 0, 4)))
	if ZN != g {
		goto E
	}
	pC = *I(p.Add(a, base.MemoryEA(m, v(u(d8)), 16, 4)))
	pD = *I(p.Add(a, base.MemoryEA(m, v(u(d8)), 20, 4)))
	if pC == pD {
		goto E
	}
	ZO = base.I32_div_s(pD-pC, i(84))
	pE = pC
	pF = ZO
hk:
	pG = i(u(pF) >> 1)
	E2 = 84
	E3 = pE + pG*E2
	pH = *I(p.Add(a, base.MemoryEA(m, v(u(E3)), 0, 4)))
	ZP = base.B2i32(u(pH) < u(b6))
	if u(pH) < u(b6) {
		goto hl
	}
	df = pE
hm:
	if u(pH) < u(b6) {
		goto hn
	}
	pI = pG
ho:
	if pI != 0 {
		pE = df
		pF = pI
		goto hk
	}
	if df == pD {
		goto E
	}
	ZQ = *I(p.Add(a, base.MemoryEA(m, v(u(df)), 0, 4)))
	if ZQ != b6 {
		goto E
	}
	ZR = *I(p.Add(a, u(h7)))
	if ZR != 2 {
		goto hp
	}
	*I(p.Add(a, v(u(d))+124)) = 7
	E4 = df + fP<<1 + 34
hq:
	*I(p.Add(a, v(u(d))+80)) = 3
	*I(p.Add(a, v(u(d))+76)) = E4
	ZS = *I(p.Add(a, v(u(d))+120))
	ZT = *I(p.Add(a, base.MemoryEA(m, v(u(ZS)), 32, 4)))
	if ZT != 15995884 {
		goto ci
	}
	if fP != 3 {
		goto ci
	}
	*I(p.Add(a, v(u(d))+124)) = 0
	*I(p.Add(a, v(u(d))+76)) = 14050636
	E5 = 8
	if u(b6+-12449) < 90 {
		pJ = E5
		goto dk
	}
	if u(b6+-65382) < 56 {
		pJ = E5
		goto dk
	}
	if 85 < u(b6+-12353) {
		goto ci
	}
	pJ = 2
dk:
	*I(p.Add(a, v(u(d))+116)) = 0
	z = pJ
r:
	if z == 0 {
		Z = z
		goto s
	}
	aaf = *I(p.Add(a, v(u(d))+120))
	pQ = *I(p.Add(a, base.MemoryEA(m, v(u(aaf)), 32, 4)))
	if pQ == 0 {
		Z = z
		goto s
	}
	aag = *I(p.Add(a, base.MemoryEA(m, v(u(pQ)), 0, 4)))
	if aag == 0 {
		aR = z
		goto dl
	}
	aah = *I(p.Add(a, v(u(d))+72))
	if aah != 0 {
		aR = z
		goto dl
	}
	b8 = d + 72
	aai = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 48, 4)))
	Fu = *I(p.Add(a, base.MemoryEA(m, v(u(aai)), 32, 4)))
	if Fu == 15995908 {
		b9 = z
		goto ae
	}
	if u(z) < 7239 {
		b9 = z
		goto ae
	}
	h9 = *I(p.Add(a, base.MemoryEA(m, v(u(Fu)), 0, 4)))
	aaj = i(*H(p.Add(a, base.MemoryEA(m, v(u(h9)), 84, 2))))
	if u(aaj) < u(z) {
		b9 = z
		goto ae
	}
	Fv = *I(p.Add(a, v(u(h9))+80))
	if Fv < 1 {
		b9 = z
		goto ae
	}
	fT = h9 + 20
	Fw = Fv
hr:
	Fx = i(*H(p.Add(a, base.MemoryEA(m, v(u(fT+-4)), 0, 2))))
	if u(z) < u(Fx) {
		goto dm
	}
	aak = i(*H(p.Add(a, base.MemoryEA(m, v(u(fT+-2)), 0, 2))))
	if u(aak) < u(z) {
		goto dm
	}
	Fy = i(*H(p.Add(a, base.MemoryEA(m, v(u(fT)), 0, 2))))
	if h9 != 15995968 {
		goto dn
	}
	if Fy&65535 != 0 {
		goto dn
	}
	aal = i(*B(p.Add(a, base.MemoryEA(m, v(u(b8)), 61, 1))))
	Fz = (aal ^ -1) & 1
	*B(p.Add(a, v(u(b8))+61)) = b(Fz)
	if Fz != 0 {
		b9 = z
		goto ae
	}
	aam = *I(p.Add(a, v(u(b8))+52))
	FA = 1
	*I(p.Add(a, v(u(b8))+52)) = aam + FA
	aan = *I(p.Add(a, v(u(b8))+4))
	aao = *I(p.Add(a, v(u(b8))+8))
	*I(p.Add(a, v(u(b8))+4)) = aan - aao<<(uint(FA)%32)
	b9 = 64390
ae:
	aR = b9 & 65535
dl:
	aap = *I(p.Add(a, base.MemoryEA(m, v(u(pQ)), 8, 4)))
	if aap == 0 {
		Z = aR
		goto s
	}
	aaq = *I(p.Add(a, v(u(d))+120))
	aar = *I(p.Add(a, base.MemoryEA(m, v(u(aaq)), 32, 4)))
	aas = *I(p.Add(a, base.MemoryEA(m, v(u(aar)), 8, 4)))
	if aas != 1 {
		Z = aR
		goto s
	}
	if 31 < u(aR) {
		Z = aR
		goto s
	}
	aat = *I(p.Add(a, v(u(d))+72))
	if aat != 2 {
		Z = aR
		goto s
	}
	if 29 < u(aR) {
		goto do
	}
	if i(1)<<(uint(aR)%32)&537288448 == 0 {
		goto do
	}
	Z = aR | 256
s:
	FD = *I(p.Add(a, v(u(d))+52))
	if FD == 0 {
		goto dp
	}
	aay = *I(p.Add(a, v(u(d))+8))
	FE = aay << 1
	aaz = *I(p.Add(a, v(u(d))+4))
	ia = aaz
	pS = FD
hs:
	FF = i(*H(p.Add(a, base.MemoryEA(m, v(u(ia)), 0, 2))))
	if FF != 0 {
		goto ht
	}
	FG = ia + FE
	pT = pS + -1
	if pT != 0 {
		ia = FG
		pS = pT
		goto hs
	}
	*I(p.Add(a, v(u(d))+52)) = pT
	*I(p.Add(a, v(u(d))+4)) = FG
dp:
	bf = *I(p.Add(a, v(u(d))+12))
	ib = *I(p.Add(a, v(u(d))+16))
	if u(ib) <= u(bf) {
		goto l
	}
	fU = i(*S(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 1))))
	ic = fU & 255
	if -1 < fU {
		k = ic
		fV = 1
		goto bz
	}
	if 4294967263 < u(fU) {
		goto hu
	}
	if u(fU) < 4294967234 {
		goto l
	}
	if u(ib) < u(bf+2) {
		goto l
	}
	FH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bf)), 1, 1))))
	if FH&192 != 128 {
		goto l
	}
	k = FH&63 | ic<<6&1984
	fV = 2
bz:
	*I(p.Add(a, v(u(d))+12)) = bf + fV
	ie = *I(p.Add(a, v(u(d))+20))
	aaA = i(*B(p.Add(a, base.MemoryEA(m, v(u(ie)), 24, 1))))
	if aaA != 1 {
		goto dq
	}
	FN = *I(p.Add(a, base.MemoryEA(m, v(u(ie)), 32, 4)))
	FO = i(*S(p.Add(a, base.MemoryEA(m, v(u(FN+k&4095)), 0, 1))))
	if -1 < FO {
		goto F
	}
	ca = *I(p.Add(a, v(u(d))+44))
	aaB = i(*B(p.Add(a, base.MemoryEA(m, v(u(FN+ca&4095)), 0, 1))))
	if aaB&64 == 0 {
		goto F
	}
	FP = *I(p.Add(a, v(u(ie))+28))
	pW = *I(p.Add(a, base.MemoryEA(m, v(u(FP)), 0, 4)))
	pX = *I(p.Add(a, base.MemoryEA(m, v(u(FP)), 4, 4)))
	if pW == pX {
		goto F
	}
	aaC = base.I32_div_s(pX-pW, i(84))
	pY = pW
	pZ = aaC
hv:
	p0 = i(u(pZ) >> 1)
	FQ = 84
	FR = pY + p0*FQ
	p1 = *I(p.Add(a, base.MemoryEA(m, v(u(FR)), 0, 4)))
	aaD = base.B2i32(u(p1) < u(k))
	if u(p1) < u(k) {
		goto hw
	}
	d9 = pY
hx:
	if u(p1) < u(k) {
		goto hy
	}
	p2 = p0
hz:
	if p2 != 0 {
		pY = d9
		pZ = p2
		goto hv
	}
	if d9 == pX {
		goto F
	}
	aaE = *I(p.Add(a, base.MemoryEA(m, v(u(d9)), 0, 4)))
	if aaE != k {
		goto F
	}
	p3 = *I(p.Add(a, base.MemoryEA(m, v(u(d9)), 16, 4)))
	p4 = *I(p.Add(a, base.MemoryEA(m, v(u(d9)), 20, 4)))
	if p3 == p4 {
		goto F
	}
	aaF = base.I32_div_s(p4-p3, i(84))
	p5 = aaF
	p6 = p3
hA:
	p7 = i(u(p5) >> 1)
	FS = 84
	FT = p6 + p7*FS
	p8 = *I(p.Add(a, base.MemoryEA(m, v(u(FT)), 0, 4)))
	aaG = base.B2i32(u(p8) < u(ca))
	if u(p8) < u(ca) {
		goto hB
	}
	dh = p6
hC:
	if u(p8) < u(ca) {
		goto hD
	}
	p9 = p7
hE:
	if p9 != 0 {
		p5 = p9
		p6 = dh
		goto hA
	}
	if dh == p4 {
		goto F
	}
	aaH = *I(p.Add(a, base.MemoryEA(m, v(u(dh)), 0, 4)))
	if aaH != ca {
		goto F
	}
	qa = *I(p.Add(a, u(d)))
	aaI = *I(p.Add(a, u(ie)))
	if aaI != 2 {
		goto hF
	}
	*I(p.Add(a, v(u(d))+52)) = 7
	FU = dh + qa<<1 + 34
hG:
	*I(p.Add(a, v(u(d))+8)) = 3
	*I(p.Add(a, v(u(d))+4)) = FU
	aaJ = *I(p.Add(a, v(u(d))+48))
	aaK = *I(p.Add(a, base.MemoryEA(m, v(u(aaJ)), 32, 4)))
	if aaK != 15995884 {
		goto cj
	}
	if qa != 3 {
		goto cj
	}
	*I(p.Add(a, v(u(d))+52)) = 0
	*I(p.Add(a, v(u(d))+4)) = 14050636
	FV = 8
	if u(ca+-12449) < 90 {
		qb = FV
		goto dr
	}
	if u(ca+-65382) < 56 {
		qb = FV
		goto dr
	}
	if 85 < u(ca+-12353) {
		goto cj
	}
	qb = 2
dr:
	*I(p.Add(a, v(u(d))+44)) = 0
	A = qb
t:
	if A == 0 {
		at = A
		goto u
	}
	aa7 = *I(p.Add(a, v(u(d))+48))
	qi = *I(p.Add(a, base.MemoryEA(m, v(u(aa7)), 32, 4)))
	if qi == 0 {
		at = A
		goto u
	}
	aa8 = *I(p.Add(a, base.MemoryEA(m, v(u(qi)), 0, 4)))
	if aa8 == 0 {
		aS = A
		goto ds
	}
	aa9 = *I(p.Add(a, u(d)))
	if aa9 != 0 {
		aS = A
		goto ds
	}
	aba = *I(p.Add(a, v(u(d))+48))
	Gh = *I(p.Add(a, base.MemoryEA(m, v(u(aba)), 32, 4)))
	if Gh == 15995908 {
		cc = A
		goto af
	}
	if u(A) < 7239 {
		cc = A
		goto af
	}
	ih = *I(p.Add(a, base.MemoryEA(m, v(u(Gh)), 0, 4)))
	abb = i(*H(p.Add(a, base.MemoryEA(m, v(u(ih)), 84, 2))))
	if u(abb) < u(A) {
		cc = A
		goto af
	}
	Gi = *I(p.Add(a, v(u(ih))+80))
	if Gi < 1 {
		cc = A
		goto af
	}
	fX = ih + 20
	Gj = Gi
hH:
	Gk = i(*H(p.Add(a, base.MemoryEA(m, v(u(fX+-4)), 0, 2))))
	if u(A) < u(Gk) {
		goto dt
	}
	abc = i(*H(p.Add(a, base.MemoryEA(m, v(u(fX+-2)), 0, 2))))
	if u(abc) < u(A) {
		goto dt
	}
	Gl = i(*H(p.Add(a, base.MemoryEA(m, v(u(fX)), 0, 2))))
	if ih != 15995968 {
		goto du
	}
	if Gl&65535 != 0 {
		goto du
	}
	abd = i(*B(p.Add(a, v(u(d))+61)))
	Gm = (abd ^ -1) & 1
	*B(p.Add(a, v(u(d))+61)) = b(Gm)
	if Gm != 0 {
		cc = A
		goto af
	}
	abe = *I(p.Add(a, v(u(d))+52))
	Gn = 1
	*I(p.Add(a, v(u(d))+52)) = abe + Gn
	abf = *I(p.Add(a, v(u(d))+4))
	abg = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+4)) = abf - abg<<(uint(Gn)%32)
	cc = 64390
af:
	aS = cc & 65535
ds:
	abh = *I(p.Add(a, base.MemoryEA(m, v(u(qi)), 8, 4)))
	if abh == 0 {
		at = aS
		goto u
	}
	abi = *I(p.Add(a, v(u(d))+48))
	abj = *I(p.Add(a, base.MemoryEA(m, v(u(abi)), 32, 4)))
	abk = *I(p.Add(a, base.MemoryEA(m, v(u(abj)), 8, 4)))
	if abk != 1 {
		at = aS
		goto u
	}
	if 31 < u(aS) {
		at = aS
		goto u
	}
	abl = *I(p.Add(a, u(d)))
	if abl != 2 {
		at = aS
		goto u
	}
	if 29 < u(aS) {
		goto dv
	}
	if i(1)<<(uint(aS)%32)&537288448 == 0 {
		goto dv
	}
	at = aS | 256
u:
	ea = *I(p.Add(a, v(u(d))+72))
	if Z < 0 {
		goto dw
	}
	if Z != at {
		goto dw
	}
	qk = *I(p.Add(a, u(d)))
	if ea != bd {
		goto hI
	}
	if qk == bd {
		fO = bd
		pp = fO
		goto di
	}
hI:
	if ea != qk {
		Gr = qk
		fY = Z
		goto dx
	}
	Hk = Z
	Hl = Z
	Hm = ea
hJ:
	Hn = bd + 1
	if Hn != 4 {
		fO = Hm
		pq = Hn
		pp = fO
		bd = pq
		goto di
	}
	ir = Hk
	is = Hl
	it = d
ck:
	X = is - ir
	Y = it
	goto b
fT:
	g3 = l1 + l2
	cC = base.I64_extend_i32_u(l0)<<32 | base.I64_extend_i32_u(tu)
	switch tt + -1 {
	case 0:
		goto hK
	case 1:
		goto hL
	default:
	case 3:
		goto hM
	}
	eF = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = eF
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = eF
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = g3
	*I(p.Add(a, v(u(c))+84)) = l1
	cY = 0
	*I(p.Add(a, v(u(c))+80)) = cY
	Ag = 14050636
	*I(p.Add(a, v(u(c))+76)) = Ag
	*I(p.Add(a, v(u(c))+72)) = cY
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = eF
	Ah = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 2))) = h(Ah)
	*J(p.Add(a, v(u(c))+132)) = cC
	*I(p.Add(a, v(u(c))+128)) = l1
	*I(p.Add(a, v(u(c))+124)) = cY
	*I(p.Add(a, v(u(c))+120)) = l0
	Ai = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(c))+92)) = Ai
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = eF
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = eF
	*J(p.Add(a, v(u(c))+24)) = eF
	*I(p.Add(a, v(u(c))+20)) = Ai
	*I(p.Add(a, v(u(c))+16)) = l3 + l4
	*I(p.Add(a, v(u(c))+12)) = l3
	*I(p.Add(a, v(u(c))+8)) = cY
	*I(p.Add(a, v(u(c))+4)) = Ag
	*I(p.Add(a, u(c))) = cY
	*H(p.Add(a, v(u(c))+68)) = h(Ah)
	*J(p.Add(a, v(u(c))+60)) = cC
	*I(p.Add(a, v(u(c))+56)) = l3
	*I(p.Add(a, v(u(c))+52)) = cY
	*I(p.Add(a, v(u(c))+48)) = l0
	Aj = c + 102
	Ak = c + 96
	cZ = cY
dy:
	Al = *I(p.Add(a, v(u(c))+124))
	if Al == 0 {
		goto dz
	}
	Ui = *I(p.Add(a, v(u(c))+80))
	Am = Ui << 1
	Uj = *I(p.Add(a, v(u(c))+76))
	hB = Uj
	m4 = Al
hN:
	An = i(*H(p.Add(a, base.MemoryEA(m, v(u(hB)), 0, 2))))
	if An != 0 {
		goto hO
	}
	Ao = hB + Am
	m5 = m4 + -1
	if m5 != 0 {
		hB = Ao
		m4 = m5
		goto hN
	}
	*I(p.Add(a, v(u(c))+124)) = m5
	*I(p.Add(a, v(u(c))+76)) = Ao
dz:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 0
	Uk = *I(p.Add(a, v(u(c))+136))
	Ul = *I(p.Add(a, v(u(c))+84))
	Um = *I(p.Add(a, v(u(c))+88))
	Un = *I(p.Add(a, v(u(c))+132))
	Ap = m.T0[Un].(func(*base.Module, i, i, i, i) i)(m, Uk, c+144, Ul, Um)
	a = m.M
	Uo = m.ExcPending
	if Uo != 0 {
		goto a
	}
	if 0 < Ap {
		goto hP
	}
	Up = *I(p.Add(a, v(u(c))+72))
	Aq = Up + 1
	*I(p.Add(a, v(u(c))+72)) = Aq
	if 2 < u(Aq) {
		N = -1
		goto aH
	}
	Uq = *I(p.Add(a, v(u(c))+128))
	*I(p.Add(a, v(u(c))+84)) = Uq
	N = 0
aH:
	if N < 1 {
		ar = N
		goto ag
	}
	UV = *I(p.Add(a, v(u(c))+120))
	nq = *I(p.Add(a, base.MemoryEA(m, v(u(UV)), 32, 4)))
	if nq == 0 {
		ar = N
		goto ag
	}
	UW = *I(p.Add(a, base.MemoryEA(m, v(u(nq)), 0, 4)))
	if UW == 0 {
		aL = N
		goto dA
	}
	UX = *I(p.Add(a, v(u(c))+72))
	if UX != 0 {
		aL = N
		goto dA
	}
	bQ = c + 72
	UY = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 48, 4)))
	AT = *I(p.Add(a, base.MemoryEA(m, v(u(UY)), 32, 4)))
	if AT == 15995908 {
		bR = N
		goto ah
	}
	if u(N) < 7239 {
		bR = N
		goto ah
	}
	hE = *I(p.Add(a, base.MemoryEA(m, v(u(AT)), 0, 4)))
	UZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(hE)), 84, 2))))
	if u(UZ) < u(N) {
		bR = N
		goto ah
	}
	AU = *I(p.Add(a, v(u(hE))+80))
	if AU < 1 {
		bR = N
		goto ah
	}
	ft = hE + 20
	AV = AU
hQ:
	AW = i(*H(p.Add(a, base.MemoryEA(m, v(u(ft+-4)), 0, 2))))
	if u(N) < u(AW) {
		goto dB
	}
	U0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ft+-2)), 0, 2))))
	if u(U0) < u(N) {
		goto dB
	}
	AX = i(*H(p.Add(a, base.MemoryEA(m, v(u(ft)), 0, 2))))
	if hE != 15995968 {
		goto dC
	}
	if AX&65535 != 0 {
		goto dC
	}
	U1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bQ)), 68, 1))))
	AY = (U1 ^ -1) & 1
	*B(p.Add(a, v(u(bQ))+68)) = b(AY)
	if AY != 0 {
		bR = N
		goto ah
	}
	U2 = *I(p.Add(a, v(u(bQ))+52))
	AZ = 1
	*I(p.Add(a, v(u(bQ))+52)) = U2 + AZ
	U3 = *I(p.Add(a, v(u(bQ))+4))
	U4 = *I(p.Add(a, v(u(bQ))+8))
	*I(p.Add(a, v(u(bQ))+4)) = U3 - U4<<(uint(AZ)%32)
	bR = 64390
ah:
	aL = bR & 65535
dA:
	U5 = *I(p.Add(a, base.MemoryEA(m, v(u(nq)), 8, 4)))
	if U5 == 0 {
		ar = aL
		goto ag
	}
	U6 = *I(p.Add(a, v(u(c))+120))
	U7 = *I(p.Add(a, base.MemoryEA(m, v(u(U6)), 32, 4)))
	U8 = *I(p.Add(a, base.MemoryEA(m, v(u(U7)), 8, 4)))
	if U8 != 1 {
		ar = aL
		goto ag
	}
	if 31 < u(aL) {
		ar = aL
		goto ag
	}
	U9 = *I(p.Add(a, v(u(c))+72))
	if U9 != 2 {
		ar = aL
		goto ag
	}
	if 29 < u(aL&65535) {
		goto dD
	}
	if i(1)<<(uint(aL)%32)&537288448 == 0 {
		goto dD
	}
	ar = aL | 256
ag:
	A1 = *I(p.Add(a, v(u(c))+52))
	if A1 == 0 {
		goto dE
	}
	Va = *I(p.Add(a, v(u(c))+8))
	A2 = Va << 1
	Vb = *I(p.Add(a, v(u(c))+4))
	hF = Vb
	nr = A1
hR:
	A3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(hF)), 0, 2))))
	if A3 != 0 {
		goto hS
	}
	A4 = hF + A2
	ns = nr + -1
	if ns != 0 {
		hF = A4
		nr = ns
		goto hR
	}
	*I(p.Add(a, v(u(c))+52)) = ns
	*I(p.Add(a, v(u(c))+4)) = A4
dE:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 0
	Vc = *I(p.Add(a, v(u(c))+64))
	Vd = *I(p.Add(a, v(u(c))+12))
	Ve = *I(p.Add(a, v(u(c))+16))
	Vf = *I(p.Add(a, v(u(c))+60))
	A5 = m.T0[Vf].(func(*base.Module, i, i, i, i) i)(m, Vc, c+144, Vd, Ve)
	a = m.M
	Vg = m.ExcPending
	if Vg != 0 {
		goto a
	}
	if 0 < A5 {
		goto hT
	}
	Vh = *I(p.Add(a, u(c)))
	A6 = Vh + 1
	*I(p.Add(a, u(c))) = A6
	if 2 < u(A6) {
		O = -1
		goto aI
	}
	Vi = *I(p.Add(a, v(u(c))+56))
	*I(p.Add(a, v(u(c))+12)) = Vi
	O = 0
aI:
	if O < 1 {
		a8 = O
		goto ai
	}
	VN = *I(p.Add(a, v(u(c))+48))
	nN = *I(p.Add(a, base.MemoryEA(m, v(u(VN)), 32, 4)))
	if nN == 0 {
		a8 = O
		goto ai
	}
	VO = *I(p.Add(a, base.MemoryEA(m, v(u(nN)), 0, 4)))
	if VO == 0 {
		aM = O
		goto dF
	}
	VP = *I(p.Add(a, u(c)))
	if VP != 0 {
		aM = O
		goto dF
	}
	VQ = *I(p.Add(a, v(u(c))+48))
	By = *I(p.Add(a, base.MemoryEA(m, v(u(VQ)), 32, 4)))
	if By == 15995908 {
		bT = O
		goto aj
	}
	if u(O) < 7239 {
		bT = O
		goto aj
	}
	hI = *I(p.Add(a, base.MemoryEA(m, v(u(By)), 0, 4)))
	VR = i(*H(p.Add(a, base.MemoryEA(m, v(u(hI)), 84, 2))))
	if u(VR) < u(O) {
		bT = O
		goto aj
	}
	Bz = *I(p.Add(a, v(u(hI))+80))
	if Bz < 1 {
		bT = O
		goto aj
	}
	fx = hI + 20
	BA = Bz
hU:
	BB = i(*H(p.Add(a, base.MemoryEA(m, v(u(fx+-4)), 0, 2))))
	if u(O) < u(BB) {
		goto dG
	}
	VS = i(*H(p.Add(a, base.MemoryEA(m, v(u(fx+-2)), 0, 2))))
	if u(VS) < u(O) {
		goto dG
	}
	BC = i(*H(p.Add(a, base.MemoryEA(m, v(u(fx)), 0, 2))))
	if hI != 15995968 {
		goto dH
	}
	if BC&65535 != 0 {
		goto dH
	}
	VT = i(*B(p.Add(a, v(u(c))+68)))
	BD = (VT ^ -1) & 1
	*B(p.Add(a, v(u(c))+68)) = b(BD)
	if BD != 0 {
		bT = O
		goto aj
	}
	VU = *I(p.Add(a, v(u(c))+52))
	BE = 1
	*I(p.Add(a, v(u(c))+52)) = VU + BE
	VV = *I(p.Add(a, v(u(c))+4))
	VW = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+4)) = VV - VW<<(uint(BE)%32)
	bT = 64390
aj:
	aM = bT & 65535
dF:
	VX = *I(p.Add(a, base.MemoryEA(m, v(u(nN)), 8, 4)))
	if VX == 0 {
		a8 = aM
		goto ai
	}
	VY = *I(p.Add(a, v(u(c))+48))
	VZ = *I(p.Add(a, base.MemoryEA(m, v(u(VY)), 32, 4)))
	V0 = *I(p.Add(a, base.MemoryEA(m, v(u(VZ)), 8, 4)))
	if V0 != 1 {
		a8 = aM
		goto ai
	}
	if 31 < u(aM) {
		a8 = aM
		goto ai
	}
	V1 = *I(p.Add(a, u(c)))
	if V1 != 2 {
		a8 = aM
		goto ai
	}
	if 29 < u(aM&65535) {
		goto dI
	}
	if i(1)<<(uint(aM)%32)&537288448 == 0 {
		goto dI
	}
	a8 = aM | 256
ai:
	hJ = *I(p.Add(a, v(u(c))+72))
	if ar < 0 {
		goto dJ
	}
	if ar != a8 {
		goto dJ
	}
	nO = *I(p.Add(a, u(c)))
	if hJ != cZ {
		goto hV
	}
	if nO == cZ {
		goto dy
	}
hV:
	if hJ != nO {
		BH = nO
		hK = ar
		goto dK
	}
	Co = ar
	Cp = ar
hW:
	Cq = cZ + 1
	if Cq != 3 {
		cZ = Cq
		goto dy
	}
	oc = Co
	od = Cp
dL:
	X = oc - od
	Y = c
	goto b
fU:
	eC = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = eC
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = eC
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = gG
	*I(p.Add(a, v(u(c))+84)) = l1
	dA = 0
	*I(p.Add(a, v(u(c))+80)) = dA
	tv = 14050636
	*I(p.Add(a, v(u(c))+76)) = tv
	*I(p.Add(a, v(u(c))+72)) = dA
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = eC
	tw = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 133, 2))) = h(tw)
	*I(p.Add(a, v(u(c))+128)) = l1
	*I(p.Add(a, v(u(c))+124)) = dA
	*I(p.Add(a, v(u(c))+120)) = l0
	tx = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(c))+92)) = tx
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = eC
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = eC
	*J(p.Add(a, v(u(c))+24)) = eC
	*I(p.Add(a, v(u(c))+20)) = tx
	*I(p.Add(a, v(u(c))+16)) = l3 + l4
	*I(p.Add(a, v(u(c))+12)) = l3
	*I(p.Add(a, v(u(c))+8)) = dA
	*I(p.Add(a, v(u(c))+4)) = tv
	*I(p.Add(a, u(c))) = dA
	*H(p.Add(a, v(u(c))+61)) = h(tw)
	*I(p.Add(a, v(u(c))+56)) = l3
	*I(p.Add(a, v(u(c))+52)) = dA
	*I(p.Add(a, v(u(c))+48)) = l0
	ty = c + 102
	tz = c + 96
hX:
	tA = *I(p.Add(a, v(u(c))+124))
	if tA == 0 {
		goto hY
	}
	My = *I(p.Add(a, v(u(c))+80))
	tB = My << 1
	Mz = *I(p.Add(a, v(u(c))+76))
	gH = Mz
	je = tA
hZ:
	tC = i(*H(p.Add(a, base.MemoryEA(m, v(u(gH)), 0, 2))))
	if tC != 0 {
		goto h0
	}
	tD = gH + tB
	jf = je + -1
	if jf != 0 {
		gH = tD
		je = jf
		goto hZ
	}
	*I(p.Add(a, v(u(c))+124)) = jf
	*I(p.Add(a, v(u(c))+76)) = tD
hY:
	gI = 0
h1:
	ba = *I(p.Add(a, v(u(c))+84))
	gJ = *I(p.Add(a, v(u(c))+88))
	if u(gJ) <= u(ba) {
		goto m
	}
	eK = i(*S(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 1))))
	gK = eK & 255
	if -1 < eK {
		w = gK
		eL = 1
		goto bA
	}
	if 4294967263 < u(eK) {
		goto h2
	}
	if u(eK) < 4294967234 {
		goto m
	}
	if u(gJ) < u(ba+2) {
		goto m
	}
	tE = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 1, 1))))
	if tE&192 != 128 {
		goto m
	}
	w = tE&63 | gK<<6&1984
	eL = 2
bA:
	*I(p.Add(a, v(u(c))+84)) = ba + eL
	dB = *I(p.Add(a, v(u(c))+92))
	MA = i(*B(p.Add(a, base.MemoryEA(m, v(u(dB)), 24, 1))))
	if MA != 1 {
		tU = dB
		goto dM
	}
	tK = *I(p.Add(a, base.MemoryEA(m, v(u(dB)), 32, 4)))
	tL = i(*S(p.Add(a, base.MemoryEA(m, v(u(tK+w&4095)), 0, 1))))
	if -1 < tL {
		goto G
	}
	eM = *I(p.Add(a, v(u(c))+116))
	MB = i(*B(p.Add(a, base.MemoryEA(m, v(u(tK+eM&4095)), 0, 1))))
	if MB&64 == 0 {
		goto G
	}
	tM = *I(p.Add(a, v(u(dB))+28))
	ji = *I(p.Add(a, base.MemoryEA(m, v(u(tM)), 0, 4)))
	jj = *I(p.Add(a, base.MemoryEA(m, v(u(tM)), 4, 4)))
	if ji == jj {
		goto G
	}
	MC = base.I32_div_s(jj-ji, i(84))
	jk = MC
	jl = ji
h3:
	jm = i(u(jk) >> 1)
	tN = 84
	tO = jl + jm*tN
	jn = *I(p.Add(a, base.MemoryEA(m, v(u(tO)), 0, 4)))
	MD = base.B2i32(u(jn) < u(w))
	if u(jn) < u(w) {
		goto h4
	}
	dC = jl
h5:
	if u(jn) < u(w) {
		goto h6
	}
	jo = jm
h7:
	if jo != 0 {
		jk = jo
		jl = dC
		goto h3
	}
	if dC == jj {
		goto G
	}
	ME = *I(p.Add(a, base.MemoryEA(m, v(u(dC)), 0, 4)))
	if ME != w {
		goto G
	}
	jp = *I(p.Add(a, base.MemoryEA(m, v(u(dC)), 16, 4)))
	jq = *I(p.Add(a, base.MemoryEA(m, v(u(dC)), 20, 4)))
	if jp == jq {
		goto G
	}
	MF = base.I32_div_s(jq-jp, i(84))
	jr = jp
	js = MF
h8:
	jt = i(u(js) >> 1)
	tP = 84
	tQ = jr + jt*tP
	ju = *I(p.Add(a, base.MemoryEA(m, v(u(tQ)), 0, 4)))
	MG = base.B2i32(u(ju) < u(eM))
	if u(ju) < u(eM) {
		goto h9
	}
	cD = jr
ia:
	if u(ju) < u(eM) {
		goto ib
	}
	jv = jt
ic:
	if jv != 0 {
		jr = cD
		js = jv
		goto h8
	}
	if cD == jq {
		goto G
	}
	MH = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 0, 4)))
	if MH != eM {
		goto G
	}
	MI = *I(p.Add(a, u(dB)))
	if MI != 2 {
		goto id
	}
	*I(p.Add(a, v(u(c))+124)) = 7
	tR = cD + gI<<1 + 34
ie:
	*I(p.Add(a, v(u(c))+116)) = 0
	*I(p.Add(a, v(u(c))+80)) = 3
	*I(p.Add(a, v(u(c))+76)) = tR
	MJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(cD+gI<<1)), 28, 2))))
	dD = MJ
bB:
	eO = dD & 65535
	if eO == 0 {
		ao = eO
		goto H
	}
	M1 = *I(p.Add(a, v(u(c))+120))
	jB = *I(p.Add(a, base.MemoryEA(m, v(u(M1)), 32, 4)))
	if jB == 0 {
		ao = eO
		goto H
	}
	M2 = *I(p.Add(a, base.MemoryEA(m, v(u(jB)), 0, 4)))
	if M2 == 0 {
		ay = eO
		goto dN
	}
	M3 = *I(p.Add(a, v(u(c))+72))
	if M3 != 0 {
		ay = eO
		goto dN
	}
	bp = c + 72
	ax = dD & 65535
	M4 = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 48, 4)))
	ud = *I(p.Add(a, base.MemoryEA(m, v(u(M4)), 32, 4)))
	if ud == 15995908 {
		bq = ax
		goto ak
	}
	if u(ax) < 7239 {
		bq = ax
		goto ak
	}
	gN = *I(p.Add(a, base.MemoryEA(m, v(u(ud)), 0, 4)))
	M5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(gN)), 84, 2))))
	if u(M5) < u(ax) {
		bq = ax
		goto ak
	}
	ue = *I(p.Add(a, v(u(gN))+80))
	if ue < 1 {
		bq = ax
		goto ak
	}
	eP = gN + 20
	uf = ue
ig:
	ug = i(*H(p.Add(a, base.MemoryEA(m, v(u(eP+-4)), 0, 2))))
	if u(ax) < u(ug) {
		goto dO
	}
	M6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(eP+-2)), 0, 2))))
	if u(M6) < u(ax) {
		goto dO
	}
	uh = i(*H(p.Add(a, base.MemoryEA(m, v(u(eP)), 0, 2))))
	if gN != 15995968 {
		goto dP
	}
	if uh&65535 != 0 {
		goto dP
	}
	M7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 61, 1))))
	ui = (M7 ^ -1) & 1
	*B(p.Add(a, v(u(bp))+61)) = b(ui)
	if ui != 0 {
		bq = ax
		goto ak
	}
	M8 = *I(p.Add(a, v(u(bp))+52))
	uj = 1
	*I(p.Add(a, v(u(bp))+52)) = M8 + uj
	M9 = *I(p.Add(a, v(u(bp))+4))
	Na = *I(p.Add(a, v(u(bp))+8))
	*I(p.Add(a, v(u(bp))+4)) = M9 - Na<<(uint(uj)%32)
	bq = 64390
ak:
	ay = bq & 65535
dN:
	Nb = *I(p.Add(a, base.MemoryEA(m, v(u(jB)), 8, 4)))
	if Nb == 0 {
		ao = ay
		goto H
	}
	Nc = *I(p.Add(a, v(u(c))+120))
	Nd = *I(p.Add(a, base.MemoryEA(m, v(u(Nc)), 32, 4)))
	Ne = *I(p.Add(a, base.MemoryEA(m, v(u(Nd)), 8, 4)))
	if Ne != 1 {
		ao = ay
		goto H
	}
	if 31 < u(ay) {
		ao = ay
		goto H
	}
	Nf = *I(p.Add(a, v(u(c))+72))
	if Nf != 2 {
		ao = ay
		goto H
	}
	if 29 < u(ay) {
		goto dQ
	}
	if i(1)<<(uint(ay)%32)&537288448 == 0 {
		goto dQ
	}
	ao = ay | 256
H:
	ul = *I(p.Add(a, v(u(c))+52))
	if ul == 0 {
		goto dR
	}
	Ng = *I(p.Add(a, v(u(c))+8))
	um = Ng << 1
	Nh = *I(p.Add(a, v(u(c))+4))
	gO = Nh
	jC = ul
ih:
	un = i(*H(p.Add(a, base.MemoryEA(m, v(u(gO)), 0, 2))))
	if un != 0 {
		goto ii
	}
	uo = gO + um
	jD = jC + -1
	if jD != 0 {
		gO = uo
		jC = jD
		goto ih
	}
	*I(p.Add(a, v(u(c))+52)) = jD
	*I(p.Add(a, v(u(c))+4)) = uo
dR:
	bb = *I(p.Add(a, v(u(c))+12))
	gP = *I(p.Add(a, v(u(c))+16))
	if u(gP) <= u(bb) {
		goto n
	}
	eQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 1))))
	gQ = eQ & 255
	if -1 < eQ {
		x = gQ
		eR = 1
		goto bC
	}
	if 4294967263 < u(eQ) {
		goto ij
	}
	if u(eQ) < 4294967234 {
		goto n
	}
	if u(gP) < u(bb+2) {
		goto n
	}
	up = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 1, 1))))
	if up&192 != 128 {
		goto n
	}
	x = up&63 | gQ<<6&1984
	eR = 2
bC:
	*I(p.Add(a, v(u(c))+12)) = bb + eR
	dE = *I(p.Add(a, v(u(c))+20))
	Ni = i(*B(p.Add(a, base.MemoryEA(m, v(u(dE)), 24, 1))))
	if Ni != 1 {
		uG = dE
		goto dS
	}
	uv = *I(p.Add(a, base.MemoryEA(m, v(u(dE)), 32, 4)))
	uw = i(*S(p.Add(a, base.MemoryEA(m, v(u(uv+x&4095)), 0, 1))))
	if -1 < uw {
		goto I
	}
	eS = *I(p.Add(a, v(u(c))+44))
	Nj = i(*B(p.Add(a, base.MemoryEA(m, v(u(uv+eS&4095)), 0, 1))))
	if Nj&64 == 0 {
		goto I
	}
	ux = *I(p.Add(a, v(u(dE))+28))
	jG = *I(p.Add(a, base.MemoryEA(m, v(u(ux)), 0, 4)))
	jH = *I(p.Add(a, base.MemoryEA(m, v(u(ux)), 4, 4)))
	if jG == jH {
		goto I
	}
	Nk = base.I32_div_s(jH-jG, i(84))
	jI = Nk
	jJ = jG
ik:
	jK = i(u(jI) >> 1)
	uy = 84
	uz = jJ + jK*uy
	jL = *I(p.Add(a, base.MemoryEA(m, v(u(uz)), 0, 4)))
	Nl = base.B2i32(u(jL) < u(x))
	if u(jL) < u(x) {
		goto il
	}
	dF = jJ
im:
	if u(jL) < u(x) {
		goto in
	}
	jM = jK
io:
	if jM != 0 {
		jI = jM
		jJ = dF
		goto ik
	}
	if dF == jH {
		goto I
	}
	Nm = *I(p.Add(a, base.MemoryEA(m, v(u(dF)), 0, 4)))
	if Nm != x {
		goto I
	}
	jN = *I(p.Add(a, base.MemoryEA(m, v(u(dF)), 16, 4)))
	jO = *I(p.Add(a, base.MemoryEA(m, v(u(dF)), 20, 4)))
	if jN == jO {
		goto I
	}
	Nn = base.I32_div_s(jO-jN, i(84))
	jP = jN
	jQ = Nn
ip:
	jR = i(u(jQ) >> 1)
	uA = 84
	uB = jP + jR*uA
	jS = *I(p.Add(a, base.MemoryEA(m, v(u(uB)), 0, 4)))
	No = base.B2i32(u(jS) < u(eS))
	if u(jS) < u(eS) {
		goto iq
	}
	cF = jP
ir:
	if u(jS) < u(eS) {
		goto is
	}
	jT = jR
it:
	if jT != 0 {
		jP = cF
		jQ = jT
		goto ip
	}
	if cF == jO {
		goto I
	}
	Np = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 0, 4)))
	if Np != eS {
		goto I
	}
	uC = *I(p.Add(a, u(c)))
	Nq = *I(p.Add(a, u(dE)))
	if Nq != 2 {
		goto iu
	}
	*I(p.Add(a, v(u(c))+52)) = 7
	uD = cF + uC<<1 + 34
iv:
	*I(p.Add(a, v(u(c))+44)) = 0
	*I(p.Add(a, v(u(c))+8)) = 3
	*I(p.Add(a, v(u(c))+4)) = uD
	Nr = i(*H(p.Add(a, base.MemoryEA(m, v(u(cF+uC<<1)), 28, 2))))
	dG = Nr
bD:
	eU = dG & 65535
	if eU == 0 {
		aB = eU
		goto J
	}
	NK = *I(p.Add(a, v(u(c))+48))
	jZ = *I(p.Add(a, base.MemoryEA(m, v(u(NK)), 32, 4)))
	if jZ == 0 {
		aB = eU
		goto J
	}
	NL = *I(p.Add(a, base.MemoryEA(m, v(u(jZ)), 0, 4)))
	if NL == 0 {
		aA = eU
		goto dT
	}
	NM = *I(p.Add(a, u(c)))
	if NM != 0 {
		aA = eU
		goto dT
	}
	az = dG & 65535
	NN = *I(p.Add(a, v(u(c))+48))
	uX = *I(p.Add(a, base.MemoryEA(m, v(u(NN)), 32, 4)))
	if uX == 15995908 {
		bs = az
		goto al
	}
	if u(az) < 7239 {
		bs = az
		goto al
	}
	gT = *I(p.Add(a, base.MemoryEA(m, v(u(uX)), 0, 4)))
	NO = i(*H(p.Add(a, base.MemoryEA(m, v(u(gT)), 84, 2))))
	if u(NO) < u(az) {
		bs = az
		goto al
	}
	uY = *I(p.Add(a, v(u(gT))+80))
	if uY < 1 {
		bs = az
		goto al
	}
	eV = gT + 20
	uZ = uY
iw:
	u0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(eV+-4)), 0, 2))))
	if u(az) < u(u0) {
		goto dU
	}
	NP = i(*H(p.Add(a, base.MemoryEA(m, v(u(eV+-2)), 0, 2))))
	if u(NP) < u(az) {
		goto dU
	}
	u1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(eV)), 0, 2))))
	if gT != 15995968 {
		goto dV
	}
	if u1&65535 != 0 {
		goto dV
	}
	NQ = i(*B(p.Add(a, v(u(c))+61)))
	u2 = (NQ ^ -1) & 1
	*B(p.Add(a, v(u(c))+61)) = b(u2)
	if u2 != 0 {
		bs = az
		goto al
	}
	NR = *I(p.Add(a, v(u(c))+52))
	u3 = 1
	*I(p.Add(a, v(u(c))+52)) = NR + u3
	NS = *I(p.Add(a, v(u(c))+4))
	NT = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+4)) = NS - NT<<(uint(u3)%32)
	bs = 64390
al:
	aA = bs & 65535
dT:
	NU = *I(p.Add(a, base.MemoryEA(m, v(u(jZ)), 8, 4)))
	if NU == 0 {
		aB = aA
		goto J
	}
	NV = *I(p.Add(a, v(u(c))+48))
	NW = *I(p.Add(a, base.MemoryEA(m, v(u(NV)), 32, 4)))
	NX = *I(p.Add(a, base.MemoryEA(m, v(u(NW)), 8, 4)))
	if NX != 1 {
		aB = aA
		goto J
	}
	if 31 < u(aA) {
		aB = aA
		goto J
	}
	NY = *I(p.Add(a, u(c)))
	if NY != 2 {
		aB = aA
		goto J
	}
	if 29 < u(aA) {
		goto dW
	}
	if i(1)<<(uint(aA)%32)&537288448 == 0 {
		goto dW
	}
	aB = aA | 256
J:
	eW = *I(p.Add(a, v(u(c))+72))
	if ao < 0 {
		goto dX
	}
	if ao != aB {
		goto dX
	}
	j0 = *I(p.Add(a, u(c)))
	if eW|j0 == 0 {
		goto hX
	}
	if eW != j0 {
		aa = ao
		u6 = j0
		goto dY
	}
	ab = ao
	ac = ao
c:
	X = ac - ab
	Y = c
	goto b
dY:
	if u6 == 0 {
		goto gy
	}
	if l5 == 0 {
		X = 1
		Y = c
		goto b
	}
	j1 = eW
ix:
	u7 = *I(p.Add(a, v(u(c))+124))
	if u7 == 0 {
		goto iy
	}
	N0 = *I(p.Add(a, v(u(c))+80))
	u8 = N0 << 1
	N1 = *I(p.Add(a, v(u(c))+76))
	gU = N1
	j2 = u7
iz:
	u9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(gU)), 0, 2))))
	if u9 != 0 {
		goto iA
	}
	va = gU + u8
	j3 = j2 + -1
	if j3 != 0 {
		gU = va
		j2 = j3
		goto iz
	}
	*I(p.Add(a, v(u(c))+124)) = j3
	*I(p.Add(a, v(u(c))+76)) = va
iy:
	gV = j1
iB:
	aC = -1
	bc = *I(p.Add(a, v(u(c))+84))
	gW = *I(p.Add(a, v(u(c))+88))
	if u(gW) <= u(bc) {
		ab = aa
		ac = aC
		goto c
	}
	eX = i(*S(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 1))))
	gX = eX & 255
	if -1 < eX {
		y = gX
		eY = 1
		goto bE
	}
	if 4294967263 < u(eX) {
		goto iC
	}
	if u(eX) < 4294967234 {
		ab = aa
		ac = aC
		goto c
	}
	if u(gW) < u(bc+2) {
		ab = aa
		ac = aC
		goto c
	}
	vb = i(*B(p.Add(a, base.MemoryEA(m, v(u(bc)), 1, 1))))
	if vb&192 != 128 {
		ab = aa
		ac = aC
		goto c
	}
	y = vb&63 | gX<<6&1984
	eY = 2
bE:
	*I(p.Add(a, v(u(c))+84)) = bc + eY
	dH = *I(p.Add(a, v(u(c))+92))
	N2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(dH)), 24, 1))))
	if N2 != 1 {
		vr = dH
		goto dZ
	}
	vh = *I(p.Add(a, base.MemoryEA(m, v(u(dH)), 32, 4)))
	vi = i(*S(p.Add(a, base.MemoryEA(m, v(u(vh+y&4095)), 0, 1))))
	if -1 < vi {
		goto K
	}
	eZ = *I(p.Add(a, v(u(c))+116))
	N3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(vh+eZ&4095)), 0, 1))))
	if N3&64 == 0 {
		goto K
	}
	vj = *I(p.Add(a, v(u(dH))+28))
	j6 = *I(p.Add(a, base.MemoryEA(m, v(u(vj)), 0, 4)))
	j7 = *I(p.Add(a, base.MemoryEA(m, v(u(vj)), 4, 4)))
	if j6 == j7 {
		goto K
	}
	N4 = base.I32_div_s(j7-j6, i(84))
	j8 = N4
	j9 = j6
iD:
	ka = i(u(j8) >> 1)
	vk = 84
	vl = j9 + ka*vk
	kb = *I(p.Add(a, base.MemoryEA(m, v(u(vl)), 0, 4)))
	N5 = base.B2i32(u(kb) < u(y))
	if u(kb) < u(y) {
		goto iE
	}
	dI = j9
iF:
	if u(kb) < u(y) {
		goto iG
	}
	kc = ka
iH:
	if kc != 0 {
		j8 = kc
		j9 = dI
		goto iD
	}
	if dI == j7 {
		goto K
	}
	N6 = *I(p.Add(a, base.MemoryEA(m, v(u(dI)), 0, 4)))
	if N6 != y {
		goto K
	}
	kd = *I(p.Add(a, base.MemoryEA(m, v(u(dI)), 16, 4)))
	ke = *I(p.Add(a, base.MemoryEA(m, v(u(dI)), 20, 4)))
	if kd == ke {
		goto K
	}
	N7 = base.I32_div_s(ke-kd, i(84))
	kf = kd
	kg = N7
iI:
	kh = i(u(kg) >> 1)
	vm = 84
	vn = kf + kh*vm
	ki = *I(p.Add(a, base.MemoryEA(m, v(u(vn)), 0, 4)))
	N8 = base.B2i32(u(ki) < u(eZ))
	if u(ki) < u(eZ) {
		goto iJ
	}
	cH = kf
iK:
	if u(ki) < u(eZ) {
		goto iL
	}
	kj = kh
iM:
	if kj != 0 {
		kf = cH
		kg = kj
		goto iI
	}
	if cH == ke {
		goto K
	}
	N9 = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 4)))
	if N9 != eZ {
		goto K
	}
	Oa = *I(p.Add(a, u(dH)))
	if Oa != 2 {
		goto iN
	}
	*I(p.Add(a, v(u(c))+124)) = 7
	vo = cH + gV<<1 + 34
iO:
	*I(p.Add(a, v(u(c))+116)) = 0
	*I(p.Add(a, v(u(c))+80)) = 3
	*I(p.Add(a, v(u(c))+76)) = vo
	Ob = i(*H(p.Add(a, base.MemoryEA(m, v(u(cH+gV<<1)), 28, 2))))
	dJ = Ob
	dK = gV
bF:
	g0 = dJ & 65535
	if g0 == 0 {
		goto d0
	}
	Ot = *I(p.Add(a, v(u(c))+120))
	kq = *I(p.Add(a, base.MemoryEA(m, v(u(Ot)), 32, 4)))
	if kq == 0 {
		goto d0
	}
	Ou = *I(p.Add(a, base.MemoryEA(m, v(u(kq)), 0, 4)))
	if Ou == 0 {
		aE = g0
		goto d1
	}
	if dK != 0 {
		aE = g0
		goto d1
	}
	bu = c + 72
	aD = dJ & 65535
	Ov = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 48, 4)))
	vK = *I(p.Add(a, base.MemoryEA(m, v(u(Ov)), 32, 4)))
	if vK == 15995908 {
		bv = aD
		goto am
	}
	if u(aD) < 7239 {
		bv = aD
		goto am
	}
	g1 = *I(p.Add(a, base.MemoryEA(m, v(u(vK)), 0, 4)))
	Ow = i(*H(p.Add(a, base.MemoryEA(m, v(u(g1)), 84, 2))))
	if u(Ow) < u(aD) {
		bv = aD
		goto am
	}
	vL = *I(p.Add(a, v(u(g1))+80))
	if vL < 1 {
		bv = aD
		goto am
	}
	e1 = g1 + 20
	vM = vL
iP:
	vN = i(*H(p.Add(a, base.MemoryEA(m, v(u(e1+-4)), 0, 2))))
	if u(aD) < u(vN) {
		goto d2
	}
	Ox = i(*H(p.Add(a, base.MemoryEA(m, v(u(e1+-2)), 0, 2))))
	if u(Ox) < u(aD) {
		goto d2
	}
	vO = i(*H(p.Add(a, base.MemoryEA(m, v(u(e1)), 0, 2))))
	if g1 != 15995968 {
		goto d3
	}
	if vO&65535 != 0 {
		goto d3
	}
	Oy = i(*B(p.Add(a, base.MemoryEA(m, v(u(bu)), 61, 1))))
	vP = (Oy ^ -1) & 1
	*B(p.Add(a, v(u(bu))+61)) = b(vP)
	if vP != 0 {
		bv = aD
		goto am
	}
	Oz = *I(p.Add(a, v(u(bu))+52))
	vQ = 1
	*I(p.Add(a, v(u(bu))+52)) = Oz + vQ
	OA = *I(p.Add(a, v(u(bu))+4))
	OB = *I(p.Add(a, v(u(bu))+8))
	*I(p.Add(a, v(u(bu))+4)) = OA - OB<<(uint(vQ)%32)
	bv = 64390
am:
	aE = bv & 65535
d1:
	OC = *I(p.Add(a, base.MemoryEA(m, v(u(kq)), 8, 4)))
	if OC != 0 {
		goto iQ
	}
	OD = *I(p.Add(a, v(u(c))+72))
	e2 = OD
	e3 = aE
bG:
	vS = 0
	if e2 == vS {
		j1 = vS
		goto ix
	}
	ab = aa
	ac = e3
	goto c
dX:
	u5 = *I(p.Add(a, u(c)))
	if eW == u5 {
		ab = aB
		ac = ao
		goto c
	}
	aa = aB
	u6 = u5
	goto dY
m:
	*I(p.Add(a, v(u(c))+72)) = gI + 1
	ao = -1
	goto H
iR:
	M0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(tS)), 0, 2))))
	dD = M0
	goto bB
h0:
	*I(p.Add(a, v(u(c))+124)) = je + -1
	*I(p.Add(a, v(u(c))+76)) = gH + tB
	dD = tC
	goto bB
iS:
	*I(p.Add(a, v(u(c))+124)) = ua + -1
	*I(p.Add(a, v(u(c))+76)) = jA + 2048
	dD = uc
	goto bB
h2:
	if 4294967279 < u(eK) {
		goto iT
	}
	if u(gJ) < u(ba+3) {
		goto m
	}
	jg = i(*H(p.Add(a, base.MemoryEA(m, v(u(ba)), 1, 2))))
	if jg&49344 != 32896 {
		goto m
	}
	tF = gK << 12 & 61440
	jh = tF | jg<<6&4032
	if u(jh) < 2048 {
		goto m
	}
	tG = jh | i(u(jg)>>8)&63
	tH = 3
	if u(jh) < 55296 {
		w = tG
		eL = tH
		goto bA
	}
	if 57344 <= u(tF) {
		w = tG
		eL = tH
		goto bA
	}
	goto m
iT:
	if u(gJ) < u(ba+4) {
		goto m
	}
	gL = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	if gL&-1061109512 != -2139062032 {
		goto m
	}
	tI = 4
	tJ = gL<<(uint(tI)%32)&258048 | gK<<18&1835008
	if u(tJ+-1114112) <= 4293918719 {
		goto m
	}
	w = i(u(gL)>>10)&4032 | i(u(gL)>>24)&63 | tJ
	eL = tI
	goto bA
dM:
	MM = *I(p.Add(a, base.MemoryEA(m, v(u(tU)), 20, 4)))
	tV = *I(p.Add(a, base.MemoryEA(m, v(u(MM+i(u(w)>>6)&32764)), 0, 4)))
	if tV != 0 {
		goto iU
	}
	if u(w+-55216) < 4294956112 {
		goto iV
	}
	tW = w + 21504
	tX = tW & 65535
	jw = base.I32_rem_u_s(tX, i(28))
	if jw != 0 {
		goto iW
	}
	tY = 0
iX:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = tY
	tZ = 588
	t0 = base.I32_div_u_s(tX, tZ)
	*I(p.Add(a, v(u(c))+148)) = t0 | 4352
	MN = base.I32_div_u_s((tW-t0*tZ)&65535, i(28))
	*I(p.Add(a, v(u(c))+152)) = MN + 4449
	t1 = c + 72
	if jw != 0 {
		goto iY
	}
	gM = 2
iZ:
	MO = *I(p.Add(a, base.MemoryEA(m, v(u(t1)), 20, 4)))
	MP = *I(p.Add(a, base.MemoryEA(m, v(u(MO)), 20, 4)))
	jx = c + 148
	eN = c + 100
	t2 = gM
i0:
	t3 = *I(p.Add(a, base.MemoryEA(m, v(u(jx)), 0, 4)))
	t4 = 6
	MQ = *I(p.Add(a, base.MemoryEA(m, v(u(MP+i(u(t3)>>(uint(t4)%32))&67108860)), 0, 4)))
	jy = MQ + t3&255<<1
	MR = i(*H(p.Add(a, base.MemoryEA(m, v(u(jy)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(eN+-4)), 0, 2))) = h(MR)
	MS = i(*H(p.Add(a, base.MemoryEA(m, v(u(jy)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(eN+-2)), 0, 2))) = h(MS)
	MT = i(*H(p.Add(a, base.MemoryEA(m, v(u(jy)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(eN)), 0, 2))) = h(MT)
	t5 = t2 + -1
	if t5 != 0 {
		jx = jx + 4
		eN = eN + t4
		t2 = t5
		goto i0
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(t1)), 42, 2))) = h(gM)
	t7 = gM + -1
i1:
	*I(p.Add(a, v(u(c))+124)) = t7
	*I(p.Add(a, v(u(c))+80)) = 3
	MY = *I(p.Add(a, v(u(c))+72))
	t8 = MY << 1
	*I(p.Add(a, v(u(c))+76)) = ty + t8
	MZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(tz+t8)), 0, 2))))
	dD = MZ
	goto bB
G:
	if tL&1 == 0 {
		tT = dB
		goto i2
	}
	tS = Fn65415(m, c+72, w, c+148)
	a = m.M
	MK = m.ExcPending
	if MK != 0 {
		goto a
	}
	if tS != 0 {
		goto iR
	}
	ML = *I(p.Add(a, v(u(c))+92))
	tT = ML
i2:
	*I(p.Add(a, v(u(c))+116)) = w
	tU = tT
	goto dM
h4:
	dC = tO + tN
	goto h5
h6:
	jo = jk + (jm ^ -1)
	goto h7
h9:
	cD = tQ + tP
	goto ia
ib:
	jv = js + (jt ^ -1)
	goto ic
id:
	tR = cD + 30
	goto ie
a:
	return 0
iU:
	*I(p.Add(a, v(u(c))+80)) = 768
	t9 = tV + w&255<<1
	ua = i(*H(p.Add(a, base.MemoryEA(m, v(u(t9)), 0, 2))))
	*I(p.Add(a, v(u(c))+124)) = ua
	ub = *I(p.Add(a, v(u(c))+72))
	jA = t9 + ub<<9
	*I(p.Add(a, v(u(c))+76)) = jA + 512
	uc = i(*H(p.Add(a, base.MemoryEA(m, v(u(jA)), 512, 2))))
	if uc == 0 {
		gI = ub
		goto h1
	}
	goto iS
iV:
	if 6911 < u(w+-94208) {
		goto i3
	}
	MU = w + 4096 | 32768
	*H(p.Add(a, v(u(c))+102)) = h(MU)
	bo = 64256
cl:
	MW = *I(p.Add(a, v(u(c))+120))
	MX = *I(p.Add(a, base.MemoryEA(m, v(u(MW)), 32, 4)))
	if MX != 15995908 {
		t6 = bo
		goto i4
	}
	switch bo + -64384 {
	case 0:
		goto i5
	case 1, 2, 3:
		goto i6
	case 4:
		goto i7
	case 5:
		goto i8
	default:
	}
	switch bo + -64320 {
	case 0:
		goto i9
	case 1:
		goto ja
	default:
	}
	if bo == 64256 {
		cE = 63009
		goto aJ
	}
i6:
	cE = bo + -1438
aJ:
	t6 = cE & 65535
i4:
	*I(p.Add(a, v(u(c))+104)) = 0
	*I(p.Add(a, v(u(c))+98)) = 131104
	*H(p.Add(a, v(u(c))+96)) = h(t6)
	t7 = 1
	goto i1
iW:
	tY = jw + 4519
	goto iX
iY:
	gM = 3
	goto iZ
i3:
	MV = w | 32768
	*H(p.Add(a, v(u(c))+102)) = h(MV)
	jz = i(u(w) >> 15)
	if u(w+-178208) < 5762 {
		goto bH
	}
	if u(w+-177984) < 222 {
		goto bH
	}
	if u(w+-173824) < 4149 {
		goto bH
	}
	if u(w+-13312) < 6582 {
		goto bH
	}
	if 42710 < u(w+-131072) {
		goto jb
	}
bH:
	bo = jz | 64384
	goto cl
jb:
	if u(w+-19968) < 20950 {
		goto jc
	}
	if 27 < u(w+-64014) {
		goto jd
	}
jc:
	bo = jz | 64320
	goto cl
jd:
	bo = jz | 64448
	goto cl
i8:
	cE = 48579
	goto aJ
i7:
	cE = 48578
	goto aJ
i5:
	cE = 48577
	goto aJ
ja:
	cE = 48576
	goto aJ
i9:
	cE = 48575
	goto aJ
je:
	bq = ax
	goto ak
dO:
	uk = uf + -1
	if uk != 0 {
		eP = eP + 8
		uf = uk
		goto ig
	}
	goto je
dP:
	bq = ax - ug + uh
	goto ak
dQ:
	ao = ay | 768
	goto H
n:
	NZ = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = NZ + 1
	aB = -1
	goto J
jf:
	NJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(uE)), 0, 2))))
	dG = NJ
	goto bD
ii:
	*I(p.Add(a, v(u(c))+52)) = jC + -1
	*I(p.Add(a, v(u(c))+4)) = gO + um
	dG = un
	goto bD
jg:
	*I(p.Add(a, v(u(c))+52)) = uV + -1
	*I(p.Add(a, v(u(c))+4)) = jY + 2048
	dG = uW
	goto bD
ij:
	if 4294967279 < u(eQ) {
		goto jh
	}
	if u(gP) < u(bb+3) {
		goto n
	}
	jE = i(*H(p.Add(a, base.MemoryEA(m, v(u(bb)), 1, 2))))
	if jE&49344 != 32896 {
		goto n
	}
	uq = gQ << 12 & 61440
	jF = uq | jE<<6&4032
	if u(jF) < 2048 {
		goto n
	}
	ur = jF | i(u(jE)>>8)&63
	us = 3
	if u(jF) < 55296 {
		x = ur
		eR = us
		goto bC
	}
	if 57344 <= u(uq) {
		x = ur
		eR = us
		goto bC
	}
	goto n
jh:
	if u(gP) < u(bb+4) {
		goto n
	}
	gR = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	if gR&-1061109512 != -2139062032 {
		goto n
	}
	ut = 4
	uu = gR<<(uint(ut)%32)&258048 | gQ<<18&1835008
	if u(uu+-1114112) <= 4293918719 {
		goto n
	}
	x = i(u(gR)>>10)&4032 | i(u(gR)>>24)&63 | uu
	eR = ut
	goto bC
dS:
	Nu = *I(p.Add(a, base.MemoryEA(m, v(u(uG)), 20, 4)))
	uH = *I(p.Add(a, base.MemoryEA(m, v(u(Nu+i(u(x)>>6)&32764)), 0, 4)))
	if uH != 0 {
		goto ji
	}
	if u(x+-55216) < 4294956112 {
		goto jj
	}
	uI = x + 21504
	uJ = uI & 65535
	jU = base.I32_rem_u_s(uJ, i(28))
	if jU != 0 {
		goto jk
	}
	uK = 0
jl:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = uK
	uL = 588
	uM = base.I32_div_u_s(uJ, uL)
	*I(p.Add(a, v(u(c))+148)) = uM | 4352
	Nv = base.I32_div_u_s((uI-uM*uL)&65535, i(28))
	*I(p.Add(a, v(u(c))+152)) = Nv + 4449
	if jU != 0 {
		goto jm
	}
	gS = 2
jn:
	Nw = *I(p.Add(a, v(u(c))+20))
	Nx = *I(p.Add(a, base.MemoryEA(m, v(u(Nw)), 20, 4)))
	jV = c + 148
	eT = c + 28
	uN = gS
jo:
	uO = *I(p.Add(a, base.MemoryEA(m, v(u(jV)), 0, 4)))
	uP = 6
	Ny = *I(p.Add(a, base.MemoryEA(m, v(u(Nx+i(u(uO)>>(uint(uP)%32))&67108860)), 0, 4)))
	jW = Ny + uO&255<<1
	Nz = i(*H(p.Add(a, base.MemoryEA(m, v(u(jW)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(eT+-4)), 0, 2))) = h(Nz)
	NA = i(*H(p.Add(a, base.MemoryEA(m, v(u(jW)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(eT+-2)), 0, 2))) = h(NA)
	NB = i(*H(p.Add(a, base.MemoryEA(m, v(u(jW)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(eT)), 0, 2))) = h(NB)
	uQ = uN + -1
	if uQ != 0 {
		jV = jV + 4
		eT = eT + uP
		uN = uQ
		goto jo
	}
	*H(p.Add(a, v(u(c))+42)) = h(gS)
	uS = gS + -1
jp:
	*I(p.Add(a, v(u(c))+52)) = uS
	*I(p.Add(a, v(u(c))+8)) = 3
	NG = *I(p.Add(a, u(c)))
	uT = NG << 1
	*I(p.Add(a, v(u(c))+4)) = c + 30 + uT
	NH = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+24+uT)), 0, 2))))
	dG = NH
	goto bD
I:
	if uw&1 == 0 {
		uF = dE
		goto jq
	}
	uE = Fn65415(m, c, x, c+148)
	a = m.M
	Ns = m.ExcPending
	if Ns != 0 {
		goto a
	}
	if uE != 0 {
		goto jf
	}
	Nt = *I(p.Add(a, v(u(c))+20))
	uF = Nt
jq:
	*I(p.Add(a, v(u(c))+44)) = x
	uG = uF
	goto dS
il:
	dF = uz + uy
	goto im
in:
	jM = jI + (jK ^ -1)
	goto io
iq:
	cF = uB + uA
	goto ir
is:
	jT = jQ + (jR ^ -1)
	goto it
iu:
	uD = cF + 30
	goto iv
ji:
	*I(p.Add(a, v(u(c))+8)) = 768
	uU = uH + x&255<<1
	uV = i(*H(p.Add(a, base.MemoryEA(m, v(u(uU)), 0, 2))))
	*I(p.Add(a, v(u(c))+52)) = uV
	NI = *I(p.Add(a, u(c)))
	jY = uU + NI<<9
	*I(p.Add(a, v(u(c))+4)) = jY + 512
	uW = i(*H(p.Add(a, base.MemoryEA(m, v(u(jY)), 512, 2))))
	if uW == 0 {
		goto dR
	}
	goto jg
jj:
	if 6911 < u(x+-94208) {
		goto jr
	}
	NC = x + 4096 | 32768
	*H(p.Add(a, v(u(c))+30)) = h(NC)
	br = 64256
cm:
	NE = *I(p.Add(a, v(u(c))+48))
	NF = *I(p.Add(a, base.MemoryEA(m, v(u(NE)), 32, 4)))
	if NF != 15995908 {
		uR = br
		goto js
	}
	switch br + -64384 {
	case 0:
		goto jt
	case 1, 2, 3:
		goto ju
	case 4:
		goto jv
	case 5:
		goto jw
	default:
	}
	switch br + -64320 {
	case 0:
		goto jx
	case 1:
		goto jy
	default:
	}
	if br == 64256 {
		cG = 63009
		goto aK
	}
ju:
	cG = br + -1438
aK:
	uR = cG & 65535
js:
	*I(p.Add(a, v(u(c))+32)) = 0
	*I(p.Add(a, v(u(c))+26)) = 131104
	*H(p.Add(a, v(u(c))+24)) = h(uR)
	uS = 1
	goto jp
jk:
	uK = jU + 4519
	goto jl
jm:
	gS = 3
	goto jn
jr:
	ND = x | 32768
	*H(p.Add(a, v(u(c))+30)) = h(ND)
	jX = i(u(x) >> 15)
	if u(x+-178208) < 5762 {
		goto bI
	}
	if u(x+-177984) < 222 {
		goto bI
	}
	if u(x+-173824) < 4149 {
		goto bI
	}
	if u(x+-13312) < 6582 {
		goto bI
	}
	if 42710 < u(x+-131072) {
		goto jz
	}
bI:
	br = jX | 64384
	goto cm
jz:
	if u(x+-19968) < 20950 {
		goto jA
	}
	if 27 < u(x+-64014) {
		goto jB
	}
jA:
	br = jX | 64320
	goto cm
jB:
	br = jX | 64448
	goto cm
jw:
	cG = 48579
	goto aK
jv:
	cG = 48578
	goto aK
jt:
	cG = 48577
	goto aK
jy:
	cG = 48576
	goto aK
jx:
	cG = 48575
	goto aK
jC:
	bs = az
	goto al
dU:
	u4 = uZ + -1
	if u4 != 0 {
		eV = eV + 8
		uZ = u4
		goto iw
	}
	goto jC
dV:
	bs = az - u0 + u1
	goto al
dW:
	aB = aA | 768
	goto J
jD:
	Or = i(*H(p.Add(a, base.MemoryEA(m, v(u(vp)), 0, 2))))
	Os = *I(p.Add(a, v(u(c))+72))
	dJ = Or
	dK = Os
	goto bF
iA:
	*I(p.Add(a, v(u(c))+124)) = j2 + -1
	*I(p.Add(a, v(u(c))+76)) = gU + u8
	dJ = u9
	dK = j1
	goto bF
jE:
	*I(p.Add(a, v(u(c))+124)) = vI + -1
	*I(p.Add(a, v(u(c))+76)) = kp + 2048
	dJ = vJ
	dK = ko
	goto bF
iC:
	if 4294967279 < u(eX) {
		goto jF
	}
	if u(gW) < u(bc+3) {
		ab = aa
		ac = aC
		goto c
	}
	j4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(bc)), 1, 2))))
	if j4&49344 != 32896 {
		ab = aa
		ac = aC
		goto c
	}
	vc = gX << 12 & 61440
	j5 = vc | j4<<6&4032
	if u(j5) < 2048 {
		ab = aa
		ac = aC
		goto c
	}
	vd = j5 | i(u(j4)>>8)&63
	ve = 3
	if u(j5) < 55296 {
		y = vd
		eY = ve
		goto bE
	}
	if 57344 <= u(vc) {
		y = vd
		eY = ve
		goto bE
	}
	ab = aa
	ac = aC
	goto c
jF:
	if u(gW) < u(bc+4) {
		ab = aa
		ac = aC
		goto c
	}
	gY = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	if gY&-1061109512 != -2139062032 {
		ab = aa
		ac = aC
		goto c
	}
	vf = 4
	vg = gY<<(uint(vf)%32)&258048 | gX<<18&1835008
	if u(vg+-1114112) < 4293918720 {
		ab = aa
		ac = aC
		goto c
	}
	y = i(u(gY)>>10)&4032 | i(u(gY)>>24)&63 | vg
	eY = vf
	goto bE
dZ:
	Oe = *I(p.Add(a, base.MemoryEA(m, v(u(vr)), 20, 4)))
	vs = *I(p.Add(a, base.MemoryEA(m, v(u(Oe+i(u(y)>>6)&32764)), 0, 4)))
	if vs != 0 {
		goto jG
	}
	if u(y+-55216) < 4294956112 {
		goto jH
	}
	vt = y + 21504
	vu = vt & 65535
	kk = base.I32_rem_u_s(vu, i(28))
	if kk != 0 {
		goto jI
	}
	vv = 0
jJ:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = vv
	vw = 588
	vx = base.I32_div_u_s(vu, vw)
	*I(p.Add(a, v(u(c))+148)) = vx | 4352
	Of = base.I32_div_u_s((vt-vx*vw)&65535, i(28))
	*I(p.Add(a, v(u(c))+152)) = Of + 4449
	vy = c + 72
	if kk != 0 {
		goto jK
	}
	gZ = 2
jL:
	Og = *I(p.Add(a, base.MemoryEA(m, v(u(vy)), 20, 4)))
	Oh = *I(p.Add(a, base.MemoryEA(m, v(u(Og)), 20, 4)))
	kl = c + 148
	e0 = c + 100
	vz = gZ
jM:
	vA = *I(p.Add(a, base.MemoryEA(m, v(u(kl)), 0, 4)))
	vB = 6
	Oi = *I(p.Add(a, base.MemoryEA(m, v(u(Oh+i(u(vA)>>(uint(vB)%32))&67108860)), 0, 4)))
	km = Oi + vA&255<<1
	Oj = i(*H(p.Add(a, base.MemoryEA(m, v(u(km)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(e0+-4)), 0, 2))) = h(Oj)
	Ok = i(*H(p.Add(a, base.MemoryEA(m, v(u(km)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(e0+-2)), 0, 2))) = h(Ok)
	Ol = i(*H(p.Add(a, base.MemoryEA(m, v(u(km)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(e0)), 0, 2))) = h(Ol)
	vC = vz + -1
	if vC != 0 {
		kl = kl + 4
		e0 = e0 + vB
		vz = vC
		goto jM
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(vy)), 42, 2))) = h(gZ)
	vE = gZ + -1
jN:
	*I(p.Add(a, v(u(c))+124)) = vE
	*I(p.Add(a, v(u(c))+80)) = 3
	vF = *I(p.Add(a, v(u(c))+72))
	vG = vF << 1
	*I(p.Add(a, v(u(c))+76)) = ty + vG
	Oq = i(*H(p.Add(a, base.MemoryEA(m, v(u(tz+vG)), 0, 2))))
	dJ = Oq
	dK = vF
	goto bF
K:
	if vi&1 == 0 {
		vq = dH
		goto jO
	}
	vp = Fn65415(m, c+72, y, c+148)
	a = m.M
	Oc = m.ExcPending
	if Oc != 0 {
		goto a
	}
	if vp != 0 {
		goto jD
	}
	Od = *I(p.Add(a, v(u(c))+92))
	vq = Od
jO:
	*I(p.Add(a, v(u(c))+116)) = y
	vr = vq
	goto dZ
iE:
	dI = vl + vk
	goto iF
iG:
	kc = j8 + (ka ^ -1)
	goto iH
iJ:
	cH = vn + vm
	goto iK
iL:
	kj = kg + (kh ^ -1)
	goto iM
iN:
	vo = cH + 30
	goto iO
jG:
	*I(p.Add(a, v(u(c))+80)) = 768
	vH = vs + y&255<<1
	vI = i(*H(p.Add(a, base.MemoryEA(m, v(u(vH)), 0, 2))))
	*I(p.Add(a, v(u(c))+124)) = vI
	ko = *I(p.Add(a, v(u(c))+72))
	kp = vH + ko<<9
	*I(p.Add(a, v(u(c))+76)) = kp + 512
	vJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(kp)), 512, 2))))
	if vJ == 0 {
		gV = ko
		goto iB
	}
	goto jE
jH:
	if 6911 < u(y+-94208) {
		goto jP
	}
	Om = y + 4096 | 32768
	*H(p.Add(a, v(u(c))+102)) = h(Om)
	bt = 64256
cn:
	Oo = *I(p.Add(a, v(u(c))+120))
	Op = *I(p.Add(a, base.MemoryEA(m, v(u(Oo)), 32, 4)))
	if Op != 15995908 {
		vD = bt
		goto jQ
	}
	switch bt + -64384 {
	case 0:
		goto jR
	case 1, 2, 3:
		goto jS
	case 4:
		goto jT
	case 5:
		goto jU
	default:
	}
	switch bt + -64320 {
	case 0:
		goto jV
	case 1:
		goto jW
	default:
	}
	if bt == 64256 {
		cI = 63009
		goto aL
	}
jS:
	cI = bt + -1438
aL:
	vD = cI & 65535
jQ:
	*I(p.Add(a, v(u(c))+104)) = 0
	*I(p.Add(a, v(u(c))+98)) = 131104
	*H(p.Add(a, v(u(c))+96)) = h(vD)
	vE = 1
	goto jN
jI:
	vv = kk + 4519
	goto jJ
jK:
	gZ = 3
	goto jL
jP:
	On = y | 32768
	*H(p.Add(a, v(u(c))+102)) = h(On)
	kn = i(u(y) >> 15)
	if u(y+-178208) < 5762 {
		goto bJ
	}
	if u(y+-177984) < 222 {
		goto bJ
	}
	if u(y+-173824) < 4149 {
		goto bJ
	}
	if u(y+-13312) < 6582 {
		goto bJ
	}
	if 42710 < u(y+-131072) {
		goto jX
	}
bJ:
	bt = kn | 64384
	goto cn
jX:
	if u(y+-19968) < 20950 {
		goto jY
	}
	if 27 < u(y+-64014) {
		goto jZ
	}
jY:
	bt = kn | 64320
	goto cn
jZ:
	bt = kn | 64448
	goto cn
jU:
	cI = 48579
	goto aL
jT:
	cI = 48578
	goto aL
jR:
	cI = 48577
	goto aL
jW:
	cI = 48576
	goto aL
jV:
	cI = 48575
	goto aL
d0:
	e2 = dK
	e3 = g0
	goto bG
j0:
	bv = aD
	goto am
d2:
	vR = vM + -1
	if vR != 0 {
		e1 = e1 + 8
		vM = vR
		goto iP
	}
	goto j0
d3:
	bv = aD - vN + vO
	goto am
iQ:
	g2 = *I(p.Add(a, v(u(c))+72))
	OE = *I(p.Add(a, v(u(c))+120))
	OF = *I(p.Add(a, base.MemoryEA(m, v(u(OE)), 32, 4)))
	OG = *I(p.Add(a, base.MemoryEA(m, v(u(OF)), 8, 4)))
	if OG != 1 {
		e2 = g2
		e3 = aE
		goto bG
	}
	if 31 < u(aE) {
		e2 = g2
		e3 = aE
		goto bG
	}
	if g2 != 2 {
		e2 = g2
		e3 = aE
		goto bG
	}
	if 29 < u(aE) {
		goto j1
	}
	if i(1)<<(uint(aE)%32)&537288448 != 0 {
		ab = aa
		ac = aE | 256
		goto c
	}
j1:
	ab = aa
	ac = aE | 768
	goto c
j2:
	if hc != 0 {
		goto j3
	}
	EH = ap - hd
j4:
	X = EH
	Y = c
	goto b
hL:
	eG = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = eG
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = eG
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = g3
	*I(p.Add(a, v(u(c))+84)) = l1
	c7 = 0
	*I(p.Add(a, v(u(c))+80)) = c7
	Cs = 14050636
	*I(p.Add(a, v(u(c))+76)) = Cs
	*I(p.Add(a, v(u(c))+72)) = c7
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = eG
	oe = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 2))) = h(oe)
	*J(p.Add(a, v(u(c))+132)) = cC
	*I(p.Add(a, v(u(c))+128)) = l1
	*I(p.Add(a, v(u(c))+124)) = c7
	*I(p.Add(a, v(u(c))+120)) = l0
	Ct = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(c))+92)) = Ct
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = eG
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = eG
	*J(p.Add(a, v(u(c))+24)) = eG
	*I(p.Add(a, v(u(c))+20)) = Ct
	*I(p.Add(a, v(u(c))+16)) = l3 + l4
	*I(p.Add(a, v(u(c))+12)) = l3
	*I(p.Add(a, v(u(c))+8)) = c7
	*I(p.Add(a, v(u(c))+4)) = Cs
	*I(p.Add(a, u(c))) = c7
	*H(p.Add(a, v(u(c))+68)) = h(oe)
	*J(p.Add(a, v(u(c))+60)) = cC
	*I(p.Add(a, v(u(c))+56)) = l3
	*I(p.Add(a, v(u(c))+52)) = c7
	*I(p.Add(a, v(u(c))+48)) = l0
	Cu = c + 102
	Cv = c + 96
	d1 = c7
	Cw = oe
d4:
	Cx = *I(p.Add(a, v(u(c))+124))
	if Cx == 0 {
		goto d5
	}
	WV = *I(p.Add(a, v(u(c))+80))
	Cy = WV << 1
	WW = *I(p.Add(a, v(u(c))+76))
	hP = WW
	of = Cx
j5:
	Cz = i(*H(p.Add(a, base.MemoryEA(m, v(u(hP)), 0, 2))))
	if Cz != 0 {
		goto j6
	}
	CA = hP + Cy
	og = of + -1
	if og != 0 {
		hP = CA
		of = og
		goto j5
	}
	*I(p.Add(a, v(u(c))+124)) = og
	*I(p.Add(a, v(u(c))+76)) = CA
d5:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 0
	WX = *I(p.Add(a, v(u(c))+136))
	WY = *I(p.Add(a, v(u(c))+84))
	WZ = *I(p.Add(a, v(u(c))+88))
	W0 = *I(p.Add(a, v(u(c))+132))
	CB = m.T0[W0].(func(*base.Module, i, i, i, i) i)(m, WX, c+144, WY, WZ)
	a = m.M
	W1 = m.ExcPending
	if W1 != 0 {
		goto a
	}
	if 0 < CB {
		goto j7
	}
	W2 = *I(p.Add(a, v(u(c))+72))
	CC = 1
	CD = W2 + CC
	*I(p.Add(a, v(u(c))+72)) = CD
	if u(CC) < u(CD) {
		Q = -1
		goto aM
	}
	W3 = *I(p.Add(a, v(u(c))+128))
	*I(p.Add(a, v(u(c))+84)) = W3
	Q = 0
aM:
	if Q < 1 {
		as = Q
		goto an
	}
	Xy = *I(p.Add(a, v(u(c))+120))
	oB = *I(p.Add(a, base.MemoryEA(m, v(u(Xy)), 32, 4)))
	if oB == 0 {
		as = Q
		goto an
	}
	Xz = *I(p.Add(a, base.MemoryEA(m, v(u(oB)), 0, 4)))
	if Xz == 0 {
		aO = Q
		goto d6
	}
	XA = *I(p.Add(a, v(u(c))+72))
	if XA != 0 {
		aO = Q
		goto d6
	}
	bY = c + 72
	XB = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 48, 4)))
	C6 = *I(p.Add(a, base.MemoryEA(m, v(u(XB)), 32, 4)))
	if C6 == 15995908 {
		bZ = Q
		goto ao
	}
	if u(Q) < 7239 {
		bZ = Q
		goto ao
	}
	hS = *I(p.Add(a, base.MemoryEA(m, v(u(C6)), 0, 4)))
	XC = i(*H(p.Add(a, base.MemoryEA(m, v(u(hS)), 84, 2))))
	if u(XC) < u(Q) {
		bZ = Q
		goto ao
	}
	C7 = *I(p.Add(a, v(u(hS))+80))
	if C7 < 1 {
		bZ = Q
		goto ao
	}
	fF = hS + 20
	C8 = C7
j8:
	C9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(fF+-4)), 0, 2))))
	if u(Q) < u(C9) {
		goto d7
	}
	XD = i(*H(p.Add(a, base.MemoryEA(m, v(u(fF+-2)), 0, 2))))
	if u(XD) < u(Q) {
		goto d7
	}
	Da = i(*H(p.Add(a, base.MemoryEA(m, v(u(fF)), 0, 2))))
	if hS != 15995968 {
		goto d8
	}
	if Da&65535 != 0 {
		goto d8
	}
	XE = i(*B(p.Add(a, base.MemoryEA(m, v(u(bY)), 68, 1))))
	Db = (XE ^ -1) & 1
	*B(p.Add(a, v(u(bY))+68)) = b(Db)
	if Db != 0 {
		bZ = Q
		goto ao
	}
	XF = *I(p.Add(a, v(u(bY))+52))
	Dc = 1
	*I(p.Add(a, v(u(bY))+52)) = XF + Dc
	XG = *I(p.Add(a, v(u(bY))+4))
	XH = *I(p.Add(a, v(u(bY))+8))
	*I(p.Add(a, v(u(bY))+4)) = XG - XH<<(uint(Dc)%32)
	bZ = 64390
ao:
	aO = bZ & 65535
d6:
	XI = *I(p.Add(a, base.MemoryEA(m, v(u(oB)), 8, 4)))
	if XI == 0 {
		as = aO
		goto an
	}
	XJ = *I(p.Add(a, v(u(c))+120))
	XK = *I(p.Add(a, base.MemoryEA(m, v(u(XJ)), 32, 4)))
	XL = *I(p.Add(a, base.MemoryEA(m, v(u(XK)), 8, 4)))
	if XL != 1 {
		as = aO
		goto an
	}
	if 31 < u(aO) {
		as = aO
		goto an
	}
	XM = *I(p.Add(a, v(u(c))+72))
	if XM != 2 {
		as = aO
		goto an
	}
	if 29 < u(aO&65535) {
		goto d9
	}
	if i(1)<<(uint(aO)%32)&537288448 == 0 {
		goto d9
	}
	as = aO | 256
an:
	De = *I(p.Add(a, v(u(c))+52))
	if De == 0 {
		goto ea
	}
	XN = *I(p.Add(a, v(u(c))+8))
	Df = XN << 1
	XO = *I(p.Add(a, v(u(c))+4))
	hT = XO
	oC = De
j9:
	Dg = i(*H(p.Add(a, base.MemoryEA(m, v(u(hT)), 0, 2))))
	if Dg != 0 {
		goto ka
	}
	Dh = hT + Df
	oD = oC + -1
	if oD != 0 {
		hT = Dh
		oC = oD
		goto j9
	}
	*I(p.Add(a, v(u(c))+52)) = oD
	*I(p.Add(a, v(u(c))+4)) = Dh
ea:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 0
	XP = *I(p.Add(a, v(u(c))+64))
	XQ = *I(p.Add(a, v(u(c))+12))
	XR = *I(p.Add(a, v(u(c))+16))
	XS = *I(p.Add(a, v(u(c))+60))
	Di = m.T0[XS].(func(*base.Module, i, i, i, i) i)(m, XP, c+144, XQ, XR)
	a = m.M
	XT = m.ExcPending
	if XT != 0 {
		goto a
	}
	if 0 < Di {
		goto kb
	}
	XU = *I(p.Add(a, u(c)))
	Dj = 1
	Dk = XU + Dj
	*I(p.Add(a, u(c))) = Dk
	if u(Dj) < u(Dk) {
		R = -1
		goto aN
	}
	XV = *I(p.Add(a, v(u(c))+56))
	*I(p.Add(a, v(u(c))+12)) = XV
	R = 0
aN:
	if R < 1 {
		a9 = R
		goto ap
	}
	Yq = *I(p.Add(a, v(u(c))+48))
	oY = *I(p.Add(a, base.MemoryEA(m, v(u(Yq)), 32, 4)))
	if oY == 0 {
		a9 = R
		goto ap
	}
	Yr = *I(p.Add(a, base.MemoryEA(m, v(u(oY)), 0, 4)))
	if Yr == 0 {
		aP = R
		goto eb
	}
	Ys = *I(p.Add(a, u(c)))
	if Ys != 0 {
		aP = R
		goto eb
	}
	Yt = *I(p.Add(a, v(u(c))+48))
	DM = *I(p.Add(a, base.MemoryEA(m, v(u(Yt)), 32, 4)))
	if DM == 15995908 {
		b1 = R
		goto aq
	}
	if u(R) < 7239 {
		b1 = R
		goto aq
	}
	hW = *I(p.Add(a, base.MemoryEA(m, v(u(DM)), 0, 4)))
	Yu = i(*H(p.Add(a, base.MemoryEA(m, v(u(hW)), 84, 2))))
	if u(Yu) < u(R) {
		b1 = R
		goto aq
	}
	DN = *I(p.Add(a, v(u(hW))+80))
	if DN < 1 {
		b1 = R
		goto aq
	}
	fJ = hW + 20
	DO = DN
kc:
	DP = i(*H(p.Add(a, base.MemoryEA(m, v(u(fJ+-4)), 0, 2))))
	if u(R) < u(DP) {
		goto ec
	}
	Yv = i(*H(p.Add(a, base.MemoryEA(m, v(u(fJ+-2)), 0, 2))))
	if u(Yv) < u(R) {
		goto ec
	}
	DQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(fJ)), 0, 2))))
	if hW != 15995968 {
		goto ed
	}
	if DQ&65535 != 0 {
		goto ed
	}
	Yw = i(*B(p.Add(a, v(u(c))+68)))
	DR = (Yw ^ -1) & 1
	*B(p.Add(a, v(u(c))+68)) = b(DR)
	if DR != 0 {
		b1 = R
		goto aq
	}
	Yx = *I(p.Add(a, v(u(c))+52))
	DS = 1
	*I(p.Add(a, v(u(c))+52)) = Yx + DS
	Yy = *I(p.Add(a, v(u(c))+4))
	Yz = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+4)) = Yy - Yz<<(uint(DS)%32)
	b1 = 64390
aq:
	aP = b1 & 65535
eb:
	YA = *I(p.Add(a, base.MemoryEA(m, v(u(oY)), 8, 4)))
	if YA == 0 {
		a9 = aP
		goto ap
	}
	YB = *I(p.Add(a, v(u(c))+48))
	YC = *I(p.Add(a, base.MemoryEA(m, v(u(YB)), 32, 4)))
	YD = *I(p.Add(a, base.MemoryEA(m, v(u(YC)), 8, 4)))
	if YD != 1 {
		a9 = aP
		goto ap
	}
	if 31 < u(aP) {
		a9 = aP
		goto ap
	}
	YE = *I(p.Add(a, u(c)))
	if YE != 2 {
		a9 = aP
		goto ap
	}
	if 29 < u(aP&65535) {
		goto ee
	}
	if i(1)<<(uint(aP)%32)&537288448 == 0 {
		goto ee
	}
	a9 = aP | 256
ap:
	hX = *I(p.Add(a, v(u(c))+72))
	if as < 0 {
		goto ef
	}
	if as != a9 {
		goto ef
	}
	oZ = *I(p.Add(a, u(c)))
	if hX != d1 {
		goto kd
	}
	if oZ == d1 {
		goto d4
	}
kd:
	if hX != oZ {
		DV = oZ
		hY = as
		goto eg
	}
	ED = as
	EE = as
ke:
	EF = 1
	if Cw&EF != 0 {
		d1 = EF
		Cw = 0
		goto d4
	}
	pn = ED
	po = EE
eh:
	X = pn - po
	Y = c
	goto b
hM:
	eE = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = eE
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = eE
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = g3
	*I(p.Add(a, v(u(c))+84)) = l1
	cP = 0
	*I(p.Add(a, v(u(c))+80)) = cP
	xY = 14050636
	*I(p.Add(a, v(u(c))+76)) = xY
	*I(p.Add(a, v(u(c))+72)) = cP
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = eE
	xZ = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 2))) = h(xZ)
	*J(p.Add(a, v(u(c))+132)) = cC
	*I(p.Add(a, v(u(c))+128)) = l1
	*I(p.Add(a, v(u(c))+124)) = cP
	*I(p.Add(a, v(u(c))+120)) = l0
	x0 = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(c))+92)) = x0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = eE
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = eE
	*J(p.Add(a, v(u(c))+24)) = eE
	*I(p.Add(a, v(u(c))+20)) = x0
	*I(p.Add(a, v(u(c))+16)) = l3 + l4
	*I(p.Add(a, v(u(c))+12)) = l3
	*I(p.Add(a, v(u(c))+8)) = cP
	*I(p.Add(a, v(u(c))+4)) = xY
	*I(p.Add(a, u(c))) = cP
	*H(p.Add(a, v(u(c))+68)) = h(xZ)
	*J(p.Add(a, v(u(c))+60)) = cC
	*I(p.Add(a, v(u(c))+56)) = l3
	*I(p.Add(a, v(u(c))+52)) = cP
	*I(p.Add(a, v(u(c))+48)) = l0
	x1 = c + 102
	x2 = c + 96
	cQ = cP
ei:
	x3 = *I(p.Add(a, v(u(c))+124))
	if x3 == 0 {
		goto ej
	}
	Rg = *I(p.Add(a, v(u(c))+80))
	x4 = Rg << 1
	Rh = *I(p.Add(a, v(u(c))+76))
	hk = Rh
	lC = x3
kf:
	x5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(hk)), 0, 2))))
	if x5 != 0 {
		goto kg
	}
	x6 = hk + x4
	lD = lC + -1
	if lD != 0 {
		hk = x6
		lC = lD
		goto kf
	}
	*I(p.Add(a, v(u(c))+124)) = lD
	*I(p.Add(a, v(u(c))+76)) = x6
ej:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 0
	Ri = *I(p.Add(a, v(u(c))+136))
	Rj = *I(p.Add(a, v(u(c))+84))
	Rk = *I(p.Add(a, v(u(c))+88))
	Rl = *I(p.Add(a, v(u(c))+132))
	x7 = m.T0[Rl].(func(*base.Module, i, i, i, i) i)(m, Ri, c+144, Rj, Rk)
	a = m.M
	Rm = m.ExcPending
	if Rm != 0 {
		goto a
	}
	if 0 < x7 {
		goto kh
	}
	Rn = *I(p.Add(a, v(u(c))+72))
	lE = Rn + 1
	*I(p.Add(a, v(u(c))+72)) = lE
	x8 = -1
	if 3 < u(lE) {
		n = x8
		goto d
	}
	if lE != 3 {
		goto ek
	}
	Ro = *I(p.Add(a, v(u(c))+120))
	Rp = *I(p.Add(a, base.MemoryEA(m, v(u(Ro)), 32, 4)))
	if Rp != 15995884 {
		goto ek
	}
	Rq = i(*B(p.Add(a, v(u(c))+141)))
	if Rq&1 == 0 {
		n = x8
		goto d
	}
ek:
	Rr = *I(p.Add(a, v(u(c))+128))
	*I(p.Add(a, v(u(c))+84)) = Rr
	n = 0
d:
	if n < 1 {
		aq = n
		goto ar
	}
	R1 = *I(p.Add(a, v(u(c))+120))
	l8 = *I(p.Add(a, base.MemoryEA(m, v(u(R1)), 32, 4)))
	if l8 == 0 {
		aq = n
		goto ar
	}
	R2 = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 4)))
	if R2 == 0 {
		aI = n
		goto el
	}
	R3 = *I(p.Add(a, v(u(c))+72))
	if R3 != 0 {
		aI = n
		goto el
	}
	bG = c + 72
	R4 = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 48, 4)))
	yD = *I(p.Add(a, base.MemoryEA(m, v(u(R4)), 32, 4)))
	if yD == 15995908 {
		bH = n
		goto as
	}
	if u(n) < 7239 {
		bH = n
		goto as
	}
	ho = *I(p.Add(a, base.MemoryEA(m, v(u(yD)), 0, 4)))
	R5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ho)), 84, 2))))
	if u(R5) < u(n) {
		bH = n
		goto as
	}
	yE = *I(p.Add(a, v(u(ho))+80))
	if yE < 1 {
		bH = n
		goto as
	}
	fj = ho + 20
	yF = yE
ki:
	yG = i(*H(p.Add(a, base.MemoryEA(m, v(u(fj+-4)), 0, 2))))
	if u(n) < u(yG) {
		goto em
	}
	R6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(fj+-2)), 0, 2))))
	if u(R6) < u(n) {
		goto em
	}
	yH = i(*H(p.Add(a, base.MemoryEA(m, v(u(fj)), 0, 2))))
	if ho != 15995968 {
		goto en
	}
	if yH&65535 != 0 {
		goto en
	}
	R7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bG)), 68, 1))))
	yI = (R7 ^ -1) & 1
	*B(p.Add(a, v(u(bG))+68)) = b(yI)
	if yI != 0 {
		bH = n
		goto as
	}
	R8 = *I(p.Add(a, v(u(bG))+52))
	yJ = 1
	*I(p.Add(a, v(u(bG))+52)) = R8 + yJ
	R9 = *I(p.Add(a, v(u(bG))+4))
	Sa = *I(p.Add(a, v(u(bG))+8))
	*I(p.Add(a, v(u(bG))+4)) = R9 - Sa<<(uint(yJ)%32)
	bH = 64390
as:
	aI = bH & 65535
el:
	Sb = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 8, 4)))
	if Sb == 0 {
		aq = aI
		goto ar
	}
	Sc = *I(p.Add(a, v(u(c))+120))
	Sd = *I(p.Add(a, base.MemoryEA(m, v(u(Sc)), 32, 4)))
	Se = *I(p.Add(a, base.MemoryEA(m, v(u(Sd)), 8, 4)))
	if Se != 1 {
		aq = aI
		goto ar
	}
	if 31 < u(aI) {
		aq = aI
		goto ar
	}
	Sf = *I(p.Add(a, v(u(c))+72))
	if Sf != 2 {
		aq = aI
		goto ar
	}
	if 29 < u(aI&65535) {
		goto eo
	}
	if i(1)<<(uint(aI)%32)&537288448 == 0 {
		goto eo
	}
	aq = aI | 256
ar:
	yL = *I(p.Add(a, v(u(c))+52))
	if yL == 0 {
		goto ep
	}
	Sg = *I(p.Add(a, v(u(c))+8))
	yM = Sg << 1
	Sh = *I(p.Add(a, v(u(c))+4))
	hp = Sh
	l9 = yL
kj:
	yN = i(*H(p.Add(a, base.MemoryEA(m, v(u(hp)), 0, 2))))
	if yN != 0 {
		goto kk
	}
	yO = hp + yM
	ma = l9 + -1
	if ma != 0 {
		hp = yO
		l9 = ma
		goto kj
	}
	*I(p.Add(a, v(u(c))+52)) = ma
	*I(p.Add(a, v(u(c))+4)) = yO
ep:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 0
	Si = *I(p.Add(a, v(u(c))+64))
	Sj = *I(p.Add(a, v(u(c))+12))
	Sk = *I(p.Add(a, v(u(c))+16))
	Sl = *I(p.Add(a, v(u(c))+60))
	yP = m.T0[Sl].(func(*base.Module, i, i, i, i) i)(m, Si, c+144, Sj, Sk)
	a = m.M
	Sm = m.ExcPending
	if Sm != 0 {
		goto a
	}
	if 0 < yP {
		goto kl
	}
	Sn = *I(p.Add(a, u(c)))
	mb = Sn + 1
	*I(p.Add(a, u(c))) = mb
	yQ = -1
	if 3 < u(mb) {
		o = yQ
		goto e
	}
	if mb != 3 {
		goto eq
	}
	So = *I(p.Add(a, v(u(c))+48))
	Sp = *I(p.Add(a, base.MemoryEA(m, v(u(So)), 32, 4)))
	if Sp != 15995884 {
		goto eq
	}
	Sq = i(*B(p.Add(a, v(u(c))+69)))
	if Sq&1 == 0 {
		o = yQ
		goto e
	}
eq:
	Sr = *I(p.Add(a, v(u(c))+56))
	*I(p.Add(a, v(u(c))+12)) = Sr
	o = 0
e:
	if o < 1 {
		a7 = o
		goto at
	}
	S1 = *I(p.Add(a, v(u(c))+48))
	mz = *I(p.Add(a, base.MemoryEA(m, v(u(S1)), 32, 4)))
	if mz == 0 {
		a7 = o
		goto at
	}
	S2 = *I(p.Add(a, base.MemoryEA(m, v(u(mz)), 0, 4)))
	if S2 == 0 {
		aJ = o
		goto er
	}
	S3 = *I(p.Add(a, u(c)))
	if S3 != 0 {
		aJ = o
		goto er
	}
	S4 = *I(p.Add(a, v(u(c))+48))
	zk = *I(p.Add(a, base.MemoryEA(m, v(u(S4)), 32, 4)))
	if zk == 15995908 {
		bK = o
		goto au
	}
	if u(o) < 7239 {
		bK = o
		goto au
	}
	ht = *I(p.Add(a, base.MemoryEA(m, v(u(zk)), 0, 4)))
	S5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ht)), 84, 2))))
	if u(S5) < u(o) {
		bK = o
		goto au
	}
	zl = *I(p.Add(a, v(u(ht))+80))
	if zl < 1 {
		bK = o
		goto au
	}
	fm = ht + 20
	zm = zl
km:
	zn = i(*H(p.Add(a, base.MemoryEA(m, v(u(fm+-4)), 0, 2))))
	if u(o) < u(zn) {
		goto es
	}
	S6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(fm+-2)), 0, 2))))
	if u(S6) < u(o) {
		goto es
	}
	zo = i(*H(p.Add(a, base.MemoryEA(m, v(u(fm)), 0, 2))))
	if ht != 15995968 {
		goto et
	}
	if zo&65535 != 0 {
		goto et
	}
	S7 = i(*B(p.Add(a, v(u(c))+68)))
	zp = (S7 ^ -1) & 1
	*B(p.Add(a, v(u(c))+68)) = b(zp)
	if zp != 0 {
		bK = o
		goto au
	}
	S8 = *I(p.Add(a, v(u(c))+52))
	zq = 1
	*I(p.Add(a, v(u(c))+52)) = S8 + zq
	S9 = *I(p.Add(a, v(u(c))+4))
	Ta = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+4)) = S9 - Ta<<(uint(zq)%32)
	bK = 64390
au:
	aJ = bK & 65535
er:
	Tb = *I(p.Add(a, base.MemoryEA(m, v(u(mz)), 8, 4)))
	if Tb == 0 {
		a7 = aJ
		goto at
	}
	Tc = *I(p.Add(a, v(u(c))+48))
	Td = *I(p.Add(a, base.MemoryEA(m, v(u(Tc)), 32, 4)))
	Te = *I(p.Add(a, base.MemoryEA(m, v(u(Td)), 8, 4)))
	if Te != 1 {
		a7 = aJ
		goto at
	}
	if 31 < u(aJ) {
		a7 = aJ
		goto at
	}
	Tf = *I(p.Add(a, u(c)))
	if Tf != 2 {
		a7 = aJ
		goto at
	}
	if 29 < u(aJ&65535) {
		goto eu
	}
	if i(1)<<(uint(aJ)%32)&537288448 == 0 {
		goto eu
	}
	a7 = aJ | 256
at:
	hu = *I(p.Add(a, v(u(c))+72))
	if aq < 0 {
		goto ev
	}
	if aq != a7 {
		goto ev
	}
	mA = *I(p.Add(a, u(c)))
	if hu != cQ {
		goto kn
	}
	if mA == cQ {
		goto ei
	}
kn:
	if hu != mA {
		zt = mA
		hv = aq
		goto ew
	}
	Ac = aq
	Ad = aq
ko:
	Ae = cQ + 1
	if Ae != 4 {
		cQ = Ae
		goto ei
	}
	m2 = Ac
	m3 = Ad
ex:
	X = m2 - m3
	Y = c
	goto b
hK:
	eD = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = eD
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = eD
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = g3
	*I(p.Add(a, v(u(c))+84)) = l1
	dL = 0
	*I(p.Add(a, v(u(c))+80)) = dL
	vT = 14050636
	*I(p.Add(a, v(u(c))+76)) = vT
	*I(p.Add(a, v(u(c))+72)) = dL
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = eD
	vU = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 2))) = h(vU)
	*J(p.Add(a, v(u(c))+132)) = cC
	*I(p.Add(a, v(u(c))+128)) = l1
	*I(p.Add(a, v(u(c))+124)) = dL
	*I(p.Add(a, v(u(c))+120)) = l0
	vV = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(c))+92)) = vV
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = eD
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = eD
	*J(p.Add(a, v(u(c))+24)) = eD
	*I(p.Add(a, v(u(c))+20)) = vV
	*I(p.Add(a, v(u(c))+16)) = l3 + l4
	*I(p.Add(a, v(u(c))+12)) = l3
	*I(p.Add(a, v(u(c))+8)) = dL
	*I(p.Add(a, v(u(c))+4)) = vT
	*I(p.Add(a, u(c))) = dL
	*H(p.Add(a, v(u(c))+68)) = h(vU)
	*J(p.Add(a, v(u(c))+60)) = cC
	*I(p.Add(a, v(u(c))+56)) = l3
	*I(p.Add(a, v(u(c))+52)) = dL
	*I(p.Add(a, v(u(c))+48)) = l0
	vW = c + 102
	vX = c + 96
kp:
	vY = *I(p.Add(a, v(u(c))+124))
	if vY == 0 {
		goto ey
	}
	OH = *I(p.Add(a, v(u(c))+80))
	vZ = OH << 1
	OI = *I(p.Add(a, v(u(c))+76))
	g4 = OI
	kr = vY
kq:
	v0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(g4)), 0, 2))))
	if v0 != 0 {
		goto kr
	}
	v1 = g4 + vZ
	ks = kr + -1
	if ks != 0 {
		g4 = v1
		kr = ks
		goto kq
	}
	*I(p.Add(a, v(u(c))+124)) = ks
	*I(p.Add(a, v(u(c))+76)) = v1
ey:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 0
	OJ = *I(p.Add(a, v(u(c))+136))
	OK = *I(p.Add(a, v(u(c))+84))
	OL = *I(p.Add(a, v(u(c))+88))
	OM = *I(p.Add(a, v(u(c))+132))
	v2 = m.T0[OM].(func(*base.Module, i, i, i, i) i)(m, OJ, c+144, OK, OL)
	a = m.M
	ON = m.ExcPending
	if ON != 0 {
		goto a
	}
	if 0 < v2 {
		goto ks
	}
	OO = *I(p.Add(a, v(u(c))+72))
	*I(p.Add(a, v(u(c))+72)) = OO + 1
	U = -1
bg:
	if U < 1 {
		ap = U
		goto av
	}
	Pj = *I(p.Add(a, v(u(c))+120))
	kN = *I(p.Add(a, base.MemoryEA(m, v(u(Pj)), 32, 4)))
	if kN == 0 {
		ap = U
		goto av
	}
	Pk = *I(p.Add(a, base.MemoryEA(m, v(u(kN)), 0, 4)))
	if Pk == 0 {
		aF = U
		goto ez
	}
	Pl = *I(p.Add(a, v(u(c))+72))
	if Pl != 0 {
		aF = U
		goto ez
	}
	bx = c + 72
	Pm = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 48, 4)))
	wv = *I(p.Add(a, base.MemoryEA(m, v(u(Pm)), 32, 4)))
	if wv == 15995908 {
		by = U
		goto aw
	}
	if u(U) < 7239 {
		by = U
		goto aw
	}
	g7 = *I(p.Add(a, base.MemoryEA(m, v(u(wv)), 0, 4)))
	Pn = i(*H(p.Add(a, base.MemoryEA(m, v(u(g7)), 84, 2))))
	if u(Pn) < u(U) {
		by = U
		goto aw
	}
	ww = *I(p.Add(a, v(u(g7))+80))
	if ww < 1 {
		by = U
		goto aw
	}
	e7 = g7 + 20
	wx = ww
kt:
	wy = i(*H(p.Add(a, base.MemoryEA(m, v(u(e7+-4)), 0, 2))))
	if u(U) < u(wy) {
		goto eA
	}
	Po = i(*H(p.Add(a, base.MemoryEA(m, v(u(e7+-2)), 0, 2))))
	if u(Po) < u(U) {
		goto eA
	}
	wz = i(*H(p.Add(a, base.MemoryEA(m, v(u(e7)), 0, 2))))
	if g7 != 15995968 {
		goto eB
	}
	if wz&65535 != 0 {
		goto eB
	}
	Pp = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 68, 1))))
	wA = (Pp ^ -1) & 1
	*B(p.Add(a, v(u(bx))+68)) = b(wA)
	if wA != 0 {
		by = U
		goto aw
	}
	Pq = *I(p.Add(a, v(u(bx))+52))
	wB = 1
	*I(p.Add(a, v(u(bx))+52)) = Pq + wB
	Pr = *I(p.Add(a, v(u(bx))+4))
	Ps = *I(p.Add(a, v(u(bx))+8))
	*I(p.Add(a, v(u(bx))+4)) = Pr - Ps<<(uint(wB)%32)
	by = 64390
aw:
	aF = by & 65535
ez:
	Pt = *I(p.Add(a, base.MemoryEA(m, v(u(kN)), 8, 4)))
	if Pt == 0 {
		ap = aF
		goto av
	}
	Pu = *I(p.Add(a, v(u(c))+120))
	Pv = *I(p.Add(a, base.MemoryEA(m, v(u(Pu)), 32, 4)))
	Pw = *I(p.Add(a, base.MemoryEA(m, v(u(Pv)), 8, 4)))
	if Pw != 1 {
		ap = aF
		goto av
	}
	if 31 < u(aF) {
		ap = aF
		goto av
	}
	Px = *I(p.Add(a, v(u(c))+72))
	if Px != 2 {
		ap = aF
		goto av
	}
	if 29 < u(aF&65535) {
		goto eC
	}
	if i(1)<<(uint(aF)%32)&537288448 == 0 {
		goto eC
	}
	ap = aF | 256
av:
	wD = *I(p.Add(a, v(u(c))+52))
	if wD == 0 {
		goto eD
	}
	Py = *I(p.Add(a, v(u(c))+8))
	wE = Py << 1
	Pz = *I(p.Add(a, v(u(c))+4))
	g8 = Pz
	kO = wD
ku:
	wF = i(*H(p.Add(a, base.MemoryEA(m, v(u(g8)), 0, 2))))
	if wF != 0 {
		goto kv
	}
	wG = g8 + wE
	kP = kO + -1
	if kP != 0 {
		g8 = wG
		kO = kP
		goto ku
	}
	*I(p.Add(a, v(u(c))+52)) = kP
	*I(p.Add(a, v(u(c))+4)) = wG
eD:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 0
	PA = *I(p.Add(a, v(u(c))+64))
	PB = *I(p.Add(a, v(u(c))+12))
	PC = *I(p.Add(a, v(u(c))+16))
	PD = *I(p.Add(a, v(u(c))+60))
	wH = m.T0[PD].(func(*base.Module, i, i, i, i) i)(m, PA, c+144, PB, PC)
	a = m.M
	PE = m.ExcPending
	if PE != 0 {
		goto a
	}
	if 0 < wH {
		goto kw
	}
	PF = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = PF + 1
	V = -1
bh:
	if V < 1 {
		a6 = V
		goto ax
	}
	Qa = *I(p.Add(a, v(u(c))+48))
	la = *I(p.Add(a, base.MemoryEA(m, v(u(Qa)), 32, 4)))
	if la == 0 {
		a6 = V
		goto ax
	}
	Qb = *I(p.Add(a, base.MemoryEA(m, v(u(la)), 0, 4)))
	if Qb == 0 {
		aG = V
		goto eE
	}
	Qc = *I(p.Add(a, u(c)))
	if Qc != 0 {
		aG = V
		goto eE
	}
	Qd = *I(p.Add(a, v(u(c))+48))
	w9 = *I(p.Add(a, base.MemoryEA(m, v(u(Qd)), 32, 4)))
	if w9 == 15995908 {
		bA = V
		goto ay
	}
	if u(V) < 7239 {
		bA = V
		goto ay
	}
	hb = *I(p.Add(a, base.MemoryEA(m, v(u(w9)), 0, 4)))
	Qe = i(*H(p.Add(a, base.MemoryEA(m, v(u(hb)), 84, 2))))
	if u(Qe) < u(V) {
		bA = V
		goto ay
	}
	xa = *I(p.Add(a, v(u(hb))+80))
	if xa < 1 {
		bA = V
		goto ay
	}
	fb = hb + 20
	xb = xa
kx:
	xc = i(*H(p.Add(a, base.MemoryEA(m, v(u(fb+-4)), 0, 2))))
	if u(V) < u(xc) {
		goto eF
	}
	Qf = i(*H(p.Add(a, base.MemoryEA(m, v(u(fb+-2)), 0, 2))))
	if u(Qf) < u(V) {
		goto eF
	}
	xd = i(*H(p.Add(a, base.MemoryEA(m, v(u(fb)), 0, 2))))
	if hb != 15995968 {
		goto eG
	}
	if xd&65535 != 0 {
		goto eG
	}
	Qg = i(*B(p.Add(a, v(u(c))+68)))
	xe = (Qg ^ -1) & 1
	*B(p.Add(a, v(u(c))+68)) = b(xe)
	if xe != 0 {
		bA = V
		goto ay
	}
	Qh = *I(p.Add(a, v(u(c))+52))
	xf = 1
	*I(p.Add(a, v(u(c))+52)) = Qh + xf
	Qi = *I(p.Add(a, v(u(c))+4))
	Qj = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+4)) = Qi - Qj<<(uint(xf)%32)
	bA = 64390
ay:
	aG = bA & 65535
eE:
	Qk = *I(p.Add(a, base.MemoryEA(m, v(u(la)), 8, 4)))
	if Qk == 0 {
		a6 = aG
		goto ax
	}
	Ql = *I(p.Add(a, v(u(c))+48))
	Qm = *I(p.Add(a, base.MemoryEA(m, v(u(Ql)), 32, 4)))
	Qn = *I(p.Add(a, base.MemoryEA(m, v(u(Qm)), 8, 4)))
	if Qn != 1 {
		a6 = aG
		goto ax
	}
	if 31 < u(aG) {
		a6 = aG
		goto ax
	}
	Qo = *I(p.Add(a, u(c)))
	if Qo != 2 {
		a6 = aG
		goto ax
	}
	if 29 < u(aG&65535) {
		goto eH
	}
	if i(1)<<(uint(aG)%32)&537288448 == 0 {
		goto eH
	}
	a6 = aG | 256
ax:
	hc = *I(p.Add(a, v(u(c))+72))
	if ap < 0 {
		goto eI
	}
	if ap != a6 {
		goto eI
	}
	lb = *I(p.Add(a, u(c)))
	if hc|lb == 0 {
		goto kp
	}
	if hc != lb {
		hd = ap
		xi = lb
		goto eJ
	}
	hi = ap
	hj = ap
co:
	X = hj - hi
	Y = c
	goto b
eJ:
	if xi == 0 {
		goto j2
	}
	if l5 == 0 {
		X = 1
		Y = c
		goto b
	}
ky:
	xj = *I(p.Add(a, v(u(c))+124))
	if xj == 0 {
		goto eK
	}
	Qp = *I(p.Add(a, v(u(c))+80))
	xk = Qp << 1
	Qq = *I(p.Add(a, v(u(c))+76))
	he = Qq
	lc = xj
kz:
	xl = i(*H(p.Add(a, base.MemoryEA(m, v(u(he)), 0, 2))))
	if xl != 0 {
		goto kA
	}
	xm = he + xk
	ld = lc + -1
	if ld != 0 {
		he = xm
		lc = ld
		goto kz
	}
	*I(p.Add(a, v(u(c))+124)) = ld
	*I(p.Add(a, v(u(c))+76)) = xm
eK:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 0
	Qr = *I(p.Add(a, v(u(c))+136))
	Qs = *I(p.Add(a, v(u(c))+84))
	Qt = *I(p.Add(a, v(u(c))+88))
	Qu = *I(p.Add(a, v(u(c))+132))
	xn = m.T0[Qu].(func(*base.Module, i, i, i, i) i)(m, Qr, c+144, Qs, Qt)
	a = m.M
	Qv = m.ExcPending
	if Qv != 0 {
		goto a
	}
	if 0 < xn {
		goto kB
	}
	Qw = *I(p.Add(a, v(u(c))+72))
	*I(p.Add(a, v(u(c))+72)) = Qw + 1
	W = -1
bi:
	if W < 1 {
		goto eL
	}
	Q1 = *I(p.Add(a, v(u(c))+120))
	ly = *I(p.Add(a, base.MemoryEA(m, v(u(Q1)), 32, 4)))
	if ly == 0 {
		goto eL
	}
	Q2 = *I(p.Add(a, base.MemoryEA(m, v(u(ly)), 0, 4)))
	if Q2 == 0 {
		aH = W
		goto eM
	}
	Q3 = *I(p.Add(a, v(u(c))+72))
	if Q3 != 0 {
		aH = W
		goto eM
	}
	bC = c + 72
	Q4 = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 48, 4)))
	xQ = *I(p.Add(a, base.MemoryEA(m, v(u(Q4)), 32, 4)))
	if xQ == 15995908 {
		bD = W
		goto az
	}
	if u(W) < 7239 {
		bD = W
		goto az
	}
	hh = *I(p.Add(a, base.MemoryEA(m, v(u(xQ)), 0, 4)))
	Q5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(hh)), 84, 2))))
	if u(Q5) < u(W) {
		bD = W
		goto az
	}
	xR = *I(p.Add(a, v(u(hh))+80))
	if xR < 1 {
		bD = W
		goto az
	}
	ff = hh + 20
	xS = xR
kC:
	xT = i(*H(p.Add(a, base.MemoryEA(m, v(u(ff+-4)), 0, 2))))
	if u(W) < u(xT) {
		goto eN
	}
	Q6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ff+-2)), 0, 2))))
	if u(Q6) < u(W) {
		goto eN
	}
	xU = i(*H(p.Add(a, base.MemoryEA(m, v(u(ff)), 0, 2))))
	if hh != 15995968 {
		goto eO
	}
	if xU&65535 != 0 {
		goto eO
	}
	Q7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bC)), 68, 1))))
	xV = (Q7 ^ -1) & 1
	*B(p.Add(a, v(u(bC))+68)) = b(xV)
	if xV != 0 {
		bD = W
		goto az
	}
	Q8 = *I(p.Add(a, v(u(bC))+52))
	xW = 1
	*I(p.Add(a, v(u(bC))+52)) = Q8 + xW
	Q9 = *I(p.Add(a, v(u(bC))+4))
	Ra = *I(p.Add(a, v(u(bC))+8))
	*I(p.Add(a, v(u(bC))+4)) = Q9 - Ra<<(uint(xW)%32)
	bD = 64390
az:
	aH = bD & 65535
eM:
	Rb = *I(p.Add(a, base.MemoryEA(m, v(u(ly)), 8, 4)))
	if Rb == 0 {
		fg = aH
		goto bK
	}
	Rc = *I(p.Add(a, v(u(c))+120))
	Rd = *I(p.Add(a, base.MemoryEA(m, v(u(Rc)), 32, 4)))
	Re = *I(p.Add(a, base.MemoryEA(m, v(u(Rd)), 8, 4)))
	if Re != 1 {
		fg = aH
		goto bK
	}
	lz = *I(p.Add(a, v(u(c))+72))
	if 31 < u(aH) {
		lA = lz
		lB = aH
		goto eP
	}
	if lz != 2 {
		lA = lz
		lB = aH
		goto eP
	}
	if 29 < u(aH&65535) {
		goto eQ
	}
	if i(1)<<(uint(aH)%32)&537288448 == 0 {
		goto eQ
	}
	fg = aH | 256
bK:
	Rf = *I(p.Add(a, v(u(c))+72))
	lA = Rf
	lB = fg
eP:
	if lA == 0 {
		goto ky
	}
	hi = hd
	hj = lB
	goto co
eI:
	xh = *I(p.Add(a, u(c)))
	if hc == xh {
		hi = a6
		hj = ap
		goto co
	}
	hd = a6
	xi = xh
	goto eJ
kD:
	Pi = i(*H(p.Add(a, base.MemoryEA(m, v(u(wc)), 0, 2))))
	U = Pi
	goto bg
kr:
	*I(p.Add(a, v(u(c))+124)) = kr + -1
	*I(p.Add(a, v(u(c))+76)) = g4 + vZ
	U = v0
	goto bg
kE:
	*I(p.Add(a, v(u(c))+124)) = wt + -1
	*I(p.Add(a, v(u(c))+76)) = kM + 2048
	U = wu
	goto bg
ks:
	OP = *I(p.Add(a, v(u(c))+84))
	*I(p.Add(a, v(u(c))+84)) = OP + v2
	bw = *I(p.Add(a, v(u(c))+144))
	dM = *I(p.Add(a, v(u(c))+92))
	OQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(dM)), 24, 1))))
	if OQ != 1 {
		ad = bw
		we = dM
		goto eR
	}
	v3 = *I(p.Add(a, base.MemoryEA(m, v(u(dM)), 32, 4)))
	v4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(v3+bw&4095)), 0, 1))))
	if -1 < v4 {
		goto L
	}
	e4 = *I(p.Add(a, v(u(c))+116))
	OR = i(*B(p.Add(a, base.MemoryEA(m, v(u(v3+e4&4095)), 0, 1))))
	if OR&64 == 0 {
		goto L
	}
	v5 = *I(p.Add(a, v(u(dM))+28))
	kt = *I(p.Add(a, base.MemoryEA(m, v(u(v5)), 0, 4)))
	ku = *I(p.Add(a, base.MemoryEA(m, v(u(v5)), 4, 4)))
	if kt == ku {
		goto L
	}
	OS = base.I32_div_s(ku-kt, i(84))
	kv = OS
	kw = kt
kF:
	kx = i(u(kv) >> 1)
	v6 = 84
	v7 = kw + kx*v6
	ky = *I(p.Add(a, base.MemoryEA(m, v(u(v7)), 0, 4)))
	OT = base.B2i32(u(ky) < u(bw))
	if u(ky) < u(bw) {
		goto kG
	}
	dN = kw
kH:
	if u(ky) < u(bw) {
		goto kI
	}
	kz = kx
kJ:
	if kz != 0 {
		kv = kz
		kw = dN
		goto kF
	}
	if dN == ku {
		goto L
	}
	OU = *I(p.Add(a, base.MemoryEA(m, v(u(dN)), 0, 4)))
	if OU != bw {
		goto L
	}
	kA = *I(p.Add(a, base.MemoryEA(m, v(u(dN)), 16, 4)))
	kB = *I(p.Add(a, base.MemoryEA(m, v(u(dN)), 20, 4)))
	if kA == kB {
		goto L
	}
	OV = base.I32_div_s(kB-kA, i(84))
	kC = kA
	kD = OV
kK:
	kE = i(u(kD) >> 1)
	v8 = 84
	v9 = kC + kE*v8
	kF = *I(p.Add(a, base.MemoryEA(m, v(u(v9)), 0, 4)))
	OW = base.B2i32(u(kF) < u(e4))
	if u(kF) < u(e4) {
		goto kL
	}
	cJ = kC
kM:
	if u(kF) < u(e4) {
		goto kN
	}
	kG = kE
kO:
	if kG != 0 {
		kC = cJ
		kD = kG
		goto kK
	}
	if cJ == kB {
		goto L
	}
	OX = *I(p.Add(a, base.MemoryEA(m, v(u(cJ)), 0, 4)))
	if OX != e4 {
		goto L
	}
	wa = *I(p.Add(a, v(u(c))+72))
	OY = *I(p.Add(a, u(dM)))
	if OY != 2 {
		goto kP
	}
	*I(p.Add(a, v(u(c))+124)) = 7
	wb = cJ + wa<<1 + 34
kQ:
	*I(p.Add(a, v(u(c))+116)) = 0
	*I(p.Add(a, v(u(c))+80)) = 3
	*I(p.Add(a, v(u(c))+76)) = wb
	OZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(cJ+wa<<1)), 28, 2))))
	U = OZ
	goto bg
eR:
	O3 = *I(p.Add(a, base.MemoryEA(m, v(u(we)), 20, 4)))
	wf = *I(p.Add(a, base.MemoryEA(m, v(u(O3+i(u(ad)>>6)&67108860)), 0, 4)))
	if wf != 0 {
		goto kR
	}
	if u(ad+-55216) < 4294956112 {
		goto kS
	}
	wg = ad + 21504
	wh = wg & 65535
	wi = base.I32_div_u_s(wh, i(588))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = wi | 4352
	kI = base.I32_rem_u_s(wh, i(28))
	if kI != 0 {
		goto kT
	}
	wj = 0
kU:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = wj
	O4 = base.I32_div_u_s((wg-wi*588)&65535, i(28))
	*I(p.Add(a, v(u(c))+152)) = O4 + 4449
	wk = c + 72
	if kI != 0 {
		goto kV
	}
	g5 = 2
kW:
	O5 = *I(p.Add(a, base.MemoryEA(m, v(u(wk)), 20, 4)))
	O6 = *I(p.Add(a, base.MemoryEA(m, v(u(O5)), 20, 4)))
	kJ = c + 148
	e5 = c + 100
	wl = g5
kX:
	wm = *I(p.Add(a, base.MemoryEA(m, v(u(kJ)), 0, 4)))
	wn = 6
	O7 = *I(p.Add(a, base.MemoryEA(m, v(u(O6+i(u(wm)>>(uint(wn)%32))&67108860)), 0, 4)))
	kK = O7 + wm&255<<1
	O8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(kK)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(e5+-4)), 0, 2))) = h(O8)
	O9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(kK)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(e5+-2)), 0, 2))) = h(O9)
	Pa = i(*H(p.Add(a, base.MemoryEA(m, v(u(kK)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(e5)), 0, 2))) = h(Pa)
	wo = wl + -1
	if wo != 0 {
		kJ = kJ + 4
		e5 = e5 + wn
		wl = wo
		goto kX
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(wk)), 42, 2))) = h(g5)
	wq = g5 + -1
kY:
	*I(p.Add(a, v(u(c))+124)) = wq
	*I(p.Add(a, v(u(c))+80)) = 3
	Pf = *I(p.Add(a, v(u(c))+72))
	wr = Pf << 1
	*I(p.Add(a, v(u(c))+76)) = vW + wr
	Pg = i(*H(p.Add(a, base.MemoryEA(m, v(u(vX+wr)), 0, 2))))
	U = Pg
	goto bg
L:
	if v4&1 == 0 {
		kH = bw
		wd = dM
		goto kZ
	}
	wc = Fn65415(m, c+72, bw, c+148)
	a = m.M
	O0 = m.ExcPending
	if O0 != 0 {
		goto a
	}
	if wc != 0 {
		goto kD
	}
	O1 = *I(p.Add(a, v(u(c))+92))
	O2 = *I(p.Add(a, v(u(c))+144))
	kH = O2
	wd = O1
kZ:
	*I(p.Add(a, v(u(c))+116)) = kH
	ad = kH
	we = wd
	goto eR
kG:
	dN = v7 + v6
	goto kH
kI:
	kz = kv + (kx ^ -1)
	goto kJ
kL:
	cJ = v9 + v8
	goto kM
kN:
	kG = kD + (kE ^ -1)
	goto kO
kP:
	wb = cJ + 30
	goto kQ
kR:
	*I(p.Add(a, v(u(c))+80)) = 768
	ws = wf + ad<<1&510
	wt = i(*H(p.Add(a, base.MemoryEA(m, v(u(ws)), 0, 2))))
	*I(p.Add(a, v(u(c))+124)) = wt
	Ph = *I(p.Add(a, v(u(c))+72))
	kM = ws + Ph<<9
	*I(p.Add(a, v(u(c))+76)) = kM + 512
	wu = i(*H(p.Add(a, base.MemoryEA(m, v(u(kM)), 512, 2))))
	if wu == 0 {
		goto ey
	}
	goto kE
kS:
	if 6911 < u(ad+-94208) {
		goto k0
	}
	Pb = ad + 4096 | 32768
	*H(p.Add(a, v(u(c))+102)) = h(Pb)
	e6 = 64256
cp:
	Pd = *I(p.Add(a, v(u(c))+120))
	Pe = *I(p.Add(a, base.MemoryEA(m, v(u(Pd)), 32, 4)))
	if Pe != 15995908 {
		wp = e6
		goto k1
	}
	g6 = e6 & 65535
	switch g6 + -64384 {
	case 0:
		goto k2
	case 1, 2, 3:
		goto k3
	case 4:
		goto k4
	case 5:
		goto k5
	default:
	}
	switch g6 + -64320 {
	case 0:
		goto k6
	case 1:
		goto k7
	default:
	}
	if g6 == 64256 {
		cK = 63009
		goto aO
	}
k3:
	cK = g6 + -1438
aO:
	wp = cK & 65535
k1:
	*I(p.Add(a, v(u(c))+104)) = 0
	*I(p.Add(a, v(u(c))+98)) = 131104
	*H(p.Add(a, v(u(c))+96)) = h(wp)
	wq = 1
	goto kY
kT:
	wj = kI + 4519
	goto kU
kV:
	g5 = 3
	goto kW
k0:
	Pc = ad | 32768
	*H(p.Add(a, v(u(c))+102)) = h(Pc)
	kL = i(u(ad) >> 15)
	if u(ad+-178208) < 5762 {
		goto bL
	}
	if u(ad+-177984) < 222 {
		goto bL
	}
	if u(ad+-173824) < 4149 {
		goto bL
	}
	if u(ad+-13312) < 6582 {
		goto bL
	}
	if 42710 < u(ad+-131072) {
		goto k8
	}
bL:
	e6 = kL | 64384
	goto cp
k8:
	if u(ad+-19968) < 20950 {
		goto k9
	}
	if 27 < u(ad+-64014) {
		goto la
	}
k9:
	e6 = kL | 64320
	goto cp
la:
	e6 = kL + 64448
	goto cp
k5:
	cK = 48579
	goto aO
k4:
	cK = 48578
	goto aO
k2:
	cK = 48577
	goto aO
k7:
	cK = 48576
	goto aO
k6:
	cK = 48575
	goto aO
lb:
	by = U
	goto aw
eA:
	wC = wx + -1
	if wC != 0 {
		e7 = e7 + 8
		wx = wC
		goto kt
	}
	goto lb
eB:
	by = U - wy + wz
	goto aw
eC:
	ap = aF | 768
	goto av
lc:
	P9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(wR)), 0, 2))))
	V = P9
	goto bh
kv:
	*I(p.Add(a, v(u(c))+52)) = kO + -1
	*I(p.Add(a, v(u(c))+4)) = g8 + wE
	V = wF
	goto bh
ld:
	*I(p.Add(a, v(u(c))+52)) = w7 + -1
	*I(p.Add(a, v(u(c))+4)) = k9 + 2048
	V = w8
	goto bh
kw:
	PG = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = PG + wH
	bz = *I(p.Add(a, v(u(c))+144))
	dO = *I(p.Add(a, v(u(c))+20))
	PH = i(*B(p.Add(a, base.MemoryEA(m, v(u(dO)), 24, 1))))
	if PH != 1 {
		ae = bz
		wT = dO
		goto eS
	}
	wI = *I(p.Add(a, base.MemoryEA(m, v(u(dO)), 32, 4)))
	wJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(wI+bz&4095)), 0, 1))))
	if -1 < wJ {
		goto M
	}
	e8 = *I(p.Add(a, v(u(c))+44))
	PI = i(*B(p.Add(a, base.MemoryEA(m, v(u(wI+e8&4095)), 0, 1))))
	if PI&64 == 0 {
		goto M
	}
	wK = *I(p.Add(a, v(u(dO))+28))
	kQ = *I(p.Add(a, base.MemoryEA(m, v(u(wK)), 0, 4)))
	kR = *I(p.Add(a, base.MemoryEA(m, v(u(wK)), 4, 4)))
	if kQ == kR {
		goto M
	}
	PJ = base.I32_div_s(kR-kQ, i(84))
	kS = PJ
	kT = kQ
le:
	kU = i(u(kS) >> 1)
	wL = 84
	wM = kT + kU*wL
	kV = *I(p.Add(a, base.MemoryEA(m, v(u(wM)), 0, 4)))
	PK = base.B2i32(u(kV) < u(bz))
	if u(kV) < u(bz) {
		goto lf
	}
	dP = kT
lg:
	if u(kV) < u(bz) {
		goto lh
	}
	kW = kU
li:
	if kW != 0 {
		kS = kW
		kT = dP
		goto le
	}
	if dP == kR {
		goto M
	}
	PL = *I(p.Add(a, base.MemoryEA(m, v(u(dP)), 0, 4)))
	if PL != bz {
		goto M
	}
	kX = *I(p.Add(a, base.MemoryEA(m, v(u(dP)), 16, 4)))
	kY = *I(p.Add(a, base.MemoryEA(m, v(u(dP)), 20, 4)))
	if kX == kY {
		goto M
	}
	PM = base.I32_div_s(kY-kX, i(84))
	kZ = kX
	k0 = PM
lj:
	k1 = i(u(k0) >> 1)
	wN = 84
	wO = kZ + k1*wN
	k2 = *I(p.Add(a, base.MemoryEA(m, v(u(wO)), 0, 4)))
	PN = base.B2i32(u(k2) < u(e8))
	if u(k2) < u(e8) {
		goto lk
	}
	cL = kZ
ll:
	if u(k2) < u(e8) {
		goto lm
	}
	k3 = k1
ln:
	if k3 != 0 {
		kZ = cL
		k0 = k3
		goto lj
	}
	if cL == kY {
		goto M
	}
	PO = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 0, 4)))
	if PO != e8 {
		goto M
	}
	wP = *I(p.Add(a, u(c)))
	PP = *I(p.Add(a, u(dO)))
	if PP != 2 {
		goto lo
	}
	*I(p.Add(a, v(u(c))+52)) = 7
	wQ = cL + wP<<1 + 34
lp:
	*I(p.Add(a, v(u(c))+44)) = 0
	*I(p.Add(a, v(u(c))+8)) = 3
	*I(p.Add(a, v(u(c))+4)) = wQ
	PQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(cL+wP<<1)), 28, 2))))
	V = PQ
	goto bh
eS:
	PU = *I(p.Add(a, base.MemoryEA(m, v(u(wT)), 20, 4)))
	wU = *I(p.Add(a, base.MemoryEA(m, v(u(PU+i(u(ae)>>6)&67108860)), 0, 4)))
	if wU != 0 {
		goto lq
	}
	if u(ae+-55216) < 4294956112 {
		goto lr
	}
	wV = ae + 21504
	wW = wV & 65535
	wX = base.I32_div_u_s(wW, i(588))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = wX | 4352
	k5 = base.I32_rem_u_s(wW, i(28))
	if k5 != 0 {
		goto ls
	}
	wY = 0
lt:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = wY
	PV = base.I32_div_u_s((wV-wX*588)&65535, i(28))
	*I(p.Add(a, v(u(c))+152)) = PV + 4449
	if k5 != 0 {
		goto lu
	}
	g9 = 2
lv:
	PW = *I(p.Add(a, v(u(c))+20))
	PX = *I(p.Add(a, base.MemoryEA(m, v(u(PW)), 20, 4)))
	k6 = c + 148
	e9 = c + 28
	wZ = g9
lw:
	w0 = *I(p.Add(a, base.MemoryEA(m, v(u(k6)), 0, 4)))
	w1 = 6
	PY = *I(p.Add(a, base.MemoryEA(m, v(u(PX+i(u(w0)>>(uint(w1)%32))&67108860)), 0, 4)))
	k7 = PY + w0&255<<1
	PZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(k7)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(e9+-4)), 0, 2))) = h(PZ)
	P0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(k7)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(e9+-2)), 0, 2))) = h(P0)
	P1 = i(*H(p.Add(a, base.MemoryEA(m, v(u(k7)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(e9)), 0, 2))) = h(P1)
	w2 = wZ + -1
	if w2 != 0 {
		k6 = k6 + 4
		e9 = e9 + w1
		wZ = w2
		goto lw
	}
	*H(p.Add(a, v(u(c))+42)) = h(g9)
	w4 = g9 + -1
lx:
	*I(p.Add(a, v(u(c))+52)) = w4
	*I(p.Add(a, v(u(c))+8)) = 3
	P6 = *I(p.Add(a, u(c)))
	w5 = P6 << 1
	*I(p.Add(a, v(u(c))+4)) = c + 30 + w5
	P7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+24+w5)), 0, 2))))
	V = P7
	goto bh
M:
	if wJ&1 == 0 {
		k4 = bz
		wS = dO
		goto ly
	}
	wR = Fn65415(m, c, bz, c+148)
	a = m.M
	PR = m.ExcPending
	if PR != 0 {
		goto a
	}
	if wR != 0 {
		goto lc
	}
	PS = *I(p.Add(a, v(u(c))+20))
	PT = *I(p.Add(a, v(u(c))+144))
	k4 = PT
	wS = PS
ly:
	*I(p.Add(a, v(u(c))+44)) = k4
	ae = k4
	wT = wS
	goto eS
lf:
	dP = wM + wL
	goto lg
lh:
	kW = kS + (kU ^ -1)
	goto li
lk:
	cL = wO + wN
	goto ll
lm:
	k3 = k0 + (k1 ^ -1)
	goto ln
lo:
	wQ = cL + 30
	goto lp
lq:
	*I(p.Add(a, v(u(c))+8)) = 768
	w6 = wU + ae<<1&510
	w7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(w6)), 0, 2))))
	*I(p.Add(a, v(u(c))+52)) = w7
	P8 = *I(p.Add(a, u(c)))
	k9 = w6 + P8<<9
	*I(p.Add(a, v(u(c))+4)) = k9 + 512
	w8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(k9)), 512, 2))))
	if w8 == 0 {
		goto eD
	}
	goto ld
lr:
	if 6911 < u(ae+-94208) {
		goto lz
	}
	P2 = ae + 4096 | 32768
	*H(p.Add(a, v(u(c))+30)) = h(P2)
	fa = 64256
cq:
	P4 = *I(p.Add(a, v(u(c))+48))
	P5 = *I(p.Add(a, base.MemoryEA(m, v(u(P4)), 32, 4)))
	if P5 != 15995908 {
		w3 = fa
		goto lA
	}
	ha = fa & 65535
	switch ha + -64384 {
	case 0:
		goto lB
	case 1, 2, 3:
		goto lC
	case 4:
		goto lD
	case 5:
		goto lE
	default:
	}
	switch ha + -64320 {
	case 0:
		goto lF
	case 1:
		goto lG
	default:
	}
	if ha == 64256 {
		cM = 63009
		goto aP
	}
lC:
	cM = ha + -1438
aP:
	w3 = cM & 65535
lA:
	*I(p.Add(a, v(u(c))+32)) = 0
	*I(p.Add(a, v(u(c))+26)) = 131104
	*H(p.Add(a, v(u(c))+24)) = h(w3)
	w4 = 1
	goto lx
ls:
	wY = k5 + 4519
	goto lt
lu:
	g9 = 3
	goto lv
lz:
	P3 = ae | 32768
	*H(p.Add(a, v(u(c))+30)) = h(P3)
	k8 = i(u(ae) >> 15)
	if u(ae+-178208) < 5762 {
		goto bM
	}
	if u(ae+-177984) < 222 {
		goto bM
	}
	if u(ae+-173824) < 4149 {
		goto bM
	}
	if u(ae+-13312) < 6582 {
		goto bM
	}
	if 42710 < u(ae+-131072) {
		goto lH
	}
bM:
	fa = k8 | 64384
	goto cq
lH:
	if u(ae+-19968) < 20950 {
		goto lI
	}
	if 27 < u(ae+-64014) {
		goto lJ
	}
lI:
	fa = k8 | 64320
	goto cq
lJ:
	fa = k8 + 64448
	goto cq
lE:
	cM = 48579
	goto aP
lD:
	cM = 48578
	goto aP
lB:
	cM = 48577
	goto aP
lG:
	cM = 48576
	goto aP
lF:
	cM = 48575
	goto aP
lK:
	bA = V
	goto ay
eF:
	xg = xb + -1
	if xg != 0 {
		fb = fb + 8
		xb = xg
		goto kx
	}
	goto lK
eG:
	bA = V - xc + xd
	goto ay
eH:
	a6 = aG | 768
	goto ax
lL:
	Q0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(xx)), 0, 2))))
	W = Q0
	goto bi
kA:
	*I(p.Add(a, v(u(c))+124)) = lc + -1
	*I(p.Add(a, v(u(c))+76)) = he + xk
	W = xl
	goto bi
lM:
	*I(p.Add(a, v(u(c))+124)) = xO + -1
	*I(p.Add(a, v(u(c))+76)) = lx + 2048
	W = xP
	goto bi
kB:
	Qx = *I(p.Add(a, v(u(c))+84))
	*I(p.Add(a, v(u(c))+84)) = Qx + xn
	bB = *I(p.Add(a, v(u(c))+144))
	dQ = *I(p.Add(a, v(u(c))+92))
	Qy = i(*B(p.Add(a, base.MemoryEA(m, v(u(dQ)), 24, 1))))
	if Qy != 1 {
		af = bB
		xz = dQ
		goto eT
	}
	xo = *I(p.Add(a, base.MemoryEA(m, v(u(dQ)), 32, 4)))
	xp = i(*S(p.Add(a, base.MemoryEA(m, v(u(xo+bB&4095)), 0, 1))))
	if -1 < xp {
		goto N
	}
	fc = *I(p.Add(a, v(u(c))+116))
	Qz = i(*B(p.Add(a, base.MemoryEA(m, v(u(xo+fc&4095)), 0, 1))))
	if Qz&64 == 0 {
		goto N
	}
	xq = *I(p.Add(a, v(u(dQ))+28))
	le = *I(p.Add(a, base.MemoryEA(m, v(u(xq)), 0, 4)))
	lf = *I(p.Add(a, base.MemoryEA(m, v(u(xq)), 4, 4)))
	if le == lf {
		goto N
	}
	QA = base.I32_div_s(lf-le, i(84))
	lg = le
	lh = QA
lN:
	li = i(u(lh) >> 1)
	xr = 84
	xs = lg + li*xr
	lj = *I(p.Add(a, base.MemoryEA(m, v(u(xs)), 0, 4)))
	QB = base.B2i32(u(lj) < u(bB))
	if u(lj) < u(bB) {
		goto lO
	}
	dR = lg
lP:
	if u(lj) < u(bB) {
		goto lQ
	}
	lk = li
lR:
	if lk != 0 {
		lg = dR
		lh = lk
		goto lN
	}
	if dR == lf {
		goto N
	}
	QC = *I(p.Add(a, base.MemoryEA(m, v(u(dR)), 0, 4)))
	if QC != bB {
		goto N
	}
	ll = *I(p.Add(a, base.MemoryEA(m, v(u(dR)), 16, 4)))
	lm = *I(p.Add(a, base.MemoryEA(m, v(u(dR)), 20, 4)))
	if ll == lm {
		goto N
	}
	QD = base.I32_div_s(lm-ll, i(84))
	ln = QD
	lo = ll
lS:
	lp = i(u(ln) >> 1)
	xt = 84
	xu = lo + lp*xt
	lq = *I(p.Add(a, base.MemoryEA(m, v(u(xu)), 0, 4)))
	QE = base.B2i32(u(lq) < u(fc))
	if u(lq) < u(fc) {
		goto lT
	}
	cN = lo
lU:
	if u(lq) < u(fc) {
		goto lV
	}
	lr = lp
lW:
	if lr != 0 {
		ln = lr
		lo = cN
		goto lS
	}
	if cN == lm {
		goto N
	}
	QF = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 0, 4)))
	if QF != fc {
		goto N
	}
	xv = *I(p.Add(a, v(u(c))+72))
	QG = *I(p.Add(a, u(dQ)))
	if QG != 2 {
		goto lX
	}
	*I(p.Add(a, v(u(c))+124)) = 7
	xw = cN + xv<<1 + 34
lY:
	*I(p.Add(a, v(u(c))+116)) = 0
	*I(p.Add(a, v(u(c))+80)) = 3
	*I(p.Add(a, v(u(c))+76)) = xw
	QH = i(*H(p.Add(a, base.MemoryEA(m, v(u(cN+xv<<1)), 28, 2))))
	W = QH
	goto bi
eT:
	QL = *I(p.Add(a, base.MemoryEA(m, v(u(xz)), 20, 4)))
	xA = *I(p.Add(a, base.MemoryEA(m, v(u(QL+i(u(af)>>6)&67108860)), 0, 4)))
	if xA != 0 {
		goto lZ
	}
	if u(af+-55216) < 4294956112 {
		goto l0
	}
	xB = af + 21504
	xC = xB & 65535
	xD = base.I32_div_u_s(xC, i(588))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = xD | 4352
	lt = base.I32_rem_u_s(xC, i(28))
	if lt != 0 {
		goto l1
	}
	xE = 0
l2:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = xE
	QM = base.I32_div_u_s((xB-xD*588)&65535, i(28))
	*I(p.Add(a, v(u(c))+152)) = QM + 4449
	xF = c + 72
	if lt != 0 {
		goto l3
	}
	hf = 2
l4:
	QN = *I(p.Add(a, base.MemoryEA(m, v(u(xF)), 20, 4)))
	QO = *I(p.Add(a, base.MemoryEA(m, v(u(QN)), 20, 4)))
	lu = c + 148
	fd = c + 100
	xG = hf
l5:
	xH = *I(p.Add(a, base.MemoryEA(m, v(u(lu)), 0, 4)))
	xI = 6
	QP = *I(p.Add(a, base.MemoryEA(m, v(u(QO+i(u(xH)>>(uint(xI)%32))&67108860)), 0, 4)))
	lv = QP + xH&255<<1
	QQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(lv)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fd+-4)), 0, 2))) = h(QQ)
	QR = i(*H(p.Add(a, base.MemoryEA(m, v(u(lv)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fd+-2)), 0, 2))) = h(QR)
	QS = i(*H(p.Add(a, base.MemoryEA(m, v(u(lv)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fd)), 0, 2))) = h(QS)
	xJ = xG + -1
	if xJ != 0 {
		lu = lu + 4
		fd = fd + xI
		xG = xJ
		goto l5
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(xF)), 42, 2))) = h(hf)
	xL = hf + -1
l6:
	*I(p.Add(a, v(u(c))+124)) = xL
	*I(p.Add(a, v(u(c))+80)) = 3
	QX = *I(p.Add(a, v(u(c))+72))
	xM = QX << 1
	*I(p.Add(a, v(u(c))+76)) = vW + xM
	QY = i(*H(p.Add(a, base.MemoryEA(m, v(u(vX+xM)), 0, 2))))
	W = QY
	goto bi
N:
	if xp&1 == 0 {
		ls = bB
		xy = dQ
		goto l7
	}
	xx = Fn65415(m, c+72, bB, c+148)
	a = m.M
	QI = m.ExcPending
	if QI != 0 {
		goto a
	}
	if xx != 0 {
		goto lL
	}
	QJ = *I(p.Add(a, v(u(c))+92))
	QK = *I(p.Add(a, v(u(c))+144))
	ls = QK
	xy = QJ
l7:
	*I(p.Add(a, v(u(c))+116)) = ls
	af = ls
	xz = xy
	goto eT
lO:
	dR = xs + xr
	goto lP
lQ:
	lk = lh + (li ^ -1)
	goto lR
lT:
	cN = xu + xt
	goto lU
lV:
	lr = ln + (lp ^ -1)
	goto lW
lX:
	xw = cN + 30
	goto lY
lZ:
	*I(p.Add(a, v(u(c))+80)) = 768
	xN = xA + af<<1&510
	xO = i(*H(p.Add(a, base.MemoryEA(m, v(u(xN)), 0, 2))))
	*I(p.Add(a, v(u(c))+124)) = xO
	QZ = *I(p.Add(a, v(u(c))+72))
	lx = xN + QZ<<9
	*I(p.Add(a, v(u(c))+76)) = lx + 512
	xP = i(*H(p.Add(a, base.MemoryEA(m, v(u(lx)), 512, 2))))
	if xP == 0 {
		goto eK
	}
	goto lM
l0:
	if 6911 < u(af+-94208) {
		goto l8
	}
	QT = af + 4096 | 32768
	*H(p.Add(a, v(u(c))+102)) = h(QT)
	fe = 64256
cr:
	QV = *I(p.Add(a, v(u(c))+120))
	QW = *I(p.Add(a, base.MemoryEA(m, v(u(QV)), 32, 4)))
	if QW != 15995908 {
		xK = fe
		goto l9
	}
	hg = fe & 65535
	switch hg + -64384 {
	case 0:
		goto ma
	case 1, 2, 3:
		goto mb
	case 4:
		goto mc
	case 5:
		goto md
	default:
	}
	switch hg + -64320 {
	case 0:
		goto me
	case 1:
		goto mf
	default:
	}
	if hg == 64256 {
		cO = 63009
		goto aQ
	}
mb:
	cO = hg + -1438
aQ:
	xK = cO & 65535
l9:
	*I(p.Add(a, v(u(c))+104)) = 0
	*I(p.Add(a, v(u(c))+98)) = 131104
	*H(p.Add(a, v(u(c))+96)) = h(xK)
	xL = 1
	goto l6
l1:
	xE = lt + 4519
	goto l2
l3:
	hf = 3
	goto l4
l8:
	QU = af | 32768
	*H(p.Add(a, v(u(c))+102)) = h(QU)
	lw = i(u(af) >> 15)
	if u(af+-178208) < 5762 {
		goto bN
	}
	if u(af+-177984) < 222 {
		goto bN
	}
	if u(af+-173824) < 4149 {
		goto bN
	}
	if u(af+-13312) < 6582 {
		goto bN
	}
	if 42710 < u(af+-131072) {
		goto mg
	}
bN:
	fe = lw | 64384
	goto cr
mg:
	if u(af+-19968) < 20950 {
		goto mh
	}
	if 27 < u(af+-64014) {
		goto mi
	}
mh:
	fe = lw | 64320
	goto cr
mi:
	fe = lw + 64448
	goto cr
md:
	cO = 48579
	goto aQ
mc:
	cO = 48578
	goto aQ
ma:
	cO = 48577
	goto aQ
mf:
	cO = 48576
	goto aQ
me:
	cO = 48575
	goto aQ
eQ:
	fg = aH | 768
	goto bK
eL:
	if 0 <= W {
		fg = W
		goto bK
	}
	hi = hd
	hj = -1
	goto co
mj:
	bD = W
	goto az
eN:
	xX = xS + -1
	if xX != 0 {
		ff = ff + 8
		xS = xX
		goto kC
	}
	goto mj
eO:
	bD = W - xT + xU
	goto az
mk:
	if u(hu) <= u(cQ) {
		goto ml
	}
	Af = -1
mm:
	X = Af
	Y = c
	goto b
kg:
	*I(p.Add(a, v(u(c))+124)) = lC + -1
	*I(p.Add(a, v(u(c))+76)) = hk + x4
	n = x5
	goto d
mn:
	*I(p.Add(a, v(u(c))+124)) = yB
	R0 = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, v(u(c))+76)) = l7 + R0<<1
	n = yC
	goto d
kh:
	Rs = *I(p.Add(a, v(u(c))+84))
	*I(p.Add(a, v(u(c))+84)) = Rs + x7
	bE = *I(p.Add(a, v(u(c))+144))
	hl = *I(p.Add(a, v(u(c))+92))
	Rt = i(*B(p.Add(a, base.MemoryEA(m, v(u(hl)), 24, 1))))
	if Rt != 1 {
		r = bE
		goto eU
	}
	x9 = *I(p.Add(a, base.MemoryEA(m, v(u(hl)), 32, 4)))
	ya = i(*S(p.Add(a, base.MemoryEA(m, v(u(x9+bE&4095)), 0, 1))))
	if -1 < ya {
		goto O
	}
	bF = *I(p.Add(a, v(u(c))+116))
	Ru = i(*B(p.Add(a, base.MemoryEA(m, v(u(x9+bF&4095)), 0, 1))))
	if Ru&64 == 0 {
		goto O
	}
	yb = *I(p.Add(a, v(u(hl))+28))
	lF = *I(p.Add(a, base.MemoryEA(m, v(u(yb)), 0, 4)))
	lG = *I(p.Add(a, base.MemoryEA(m, v(u(yb)), 4, 4)))
	if lF == lG {
		goto O
	}
	Rv = base.I32_div_s(lG-lF, i(84))
	lH = Rv
	lI = lF
mo:
	lJ = i(u(lH) >> 1)
	yc = 84
	yd = lI + lJ*yc
	lK = *I(p.Add(a, base.MemoryEA(m, v(u(yd)), 0, 4)))
	Rw = base.B2i32(u(lK) < u(bE))
	if u(lK) < u(bE) {
		goto mp
	}
	dS = lI
mq:
	if u(lK) < u(bE) {
		goto mr
	}
	lL = lJ
ms:
	if lL != 0 {
		lH = lL
		lI = dS
		goto mo
	}
	if dS == lG {
		goto O
	}
	Rx = *I(p.Add(a, base.MemoryEA(m, v(u(dS)), 0, 4)))
	if Rx != bE {
		goto O
	}
	lM = *I(p.Add(a, base.MemoryEA(m, v(u(dS)), 16, 4)))
	lN = *I(p.Add(a, base.MemoryEA(m, v(u(dS)), 20, 4)))
	if lM == lN {
		goto O
	}
	Ry = base.I32_div_s(lN-lM, i(84))
	lO = lM
	lP = Ry
mt:
	lQ = i(u(lP) >> 1)
	ye = 84
	yf = lO + lQ*ye
	lR = *I(p.Add(a, base.MemoryEA(m, v(u(yf)), 0, 4)))
	Rz = base.B2i32(u(lR) < u(bF))
	if u(lR) < u(bF) {
		goto mu
	}
	cR = lO
mv:
	if u(lR) < u(bF) {
		goto mw
	}
	lS = lQ
mx:
	if lS != 0 {
		lO = cR
		lP = lS
		goto mt
	}
	if cR == lN {
		goto O
	}
	RA = *I(p.Add(a, base.MemoryEA(m, v(u(cR)), 0, 4)))
	if RA != bF {
		goto O
	}
	lT = *I(p.Add(a, v(u(c))+72))
	RB = *I(p.Add(a, u(hl)))
	if RB != 2 {
		goto my
	}
	*I(p.Add(a, v(u(c))+124)) = 7
	yg = cR + lT<<1 + 34
mz:
	*I(p.Add(a, v(u(c))+80)) = 3
	*I(p.Add(a, v(u(c))+76)) = yg
	RC = *I(p.Add(a, v(u(c))+120))
	RD = *I(p.Add(a, base.MemoryEA(m, v(u(RC)), 32, 4)))
	if RD != 15995884 {
		goto cs
	}
	if lT != 3 {
		goto cs
	}
	*I(p.Add(a, v(u(c))+124)) = 0
	*I(p.Add(a, v(u(c))+76)) = 14050636
	yh = 8
	if u(bF+-12449) < 90 {
		lU = yh
		goto eV
	}
	if u(bF+-65382) < 56 {
		lU = yh
		goto eV
	}
	if 85 < u(bF+-12353) {
		goto cs
	}
	lU = 2
eV:
	*I(p.Add(a, v(u(c))+116)) = 0
	n = lU
	goto d
eW:
	yC = i(*H(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 2))))
	if yC == 0 {
		goto ej
	}
	goto mn
mA:
	RZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(yi)), 0, 2))))
	n = RZ
	goto d
cs:
	*I(p.Add(a, v(u(c))+116)) = 0
	RY = i(*H(p.Add(a, base.MemoryEA(m, v(u(cR+lT<<1+28)), 0, 2))))
	n = RY
	goto d
eU:
	RG = *I(p.Add(a, v(u(c))+120))
	yj = *I(p.Add(a, base.MemoryEA(m, v(u(RG)), 32, 4)))
	if yj != 15995884 {
		goto bO
	}
	RH = *I(p.Add(a, v(u(c))+72))
	switch RH {
	case 0:
		goto mB
	default:
	case 3:
		goto mC
	}
bO:
	RK = *I(p.Add(a, v(u(c))+92))
	RL = *I(p.Add(a, base.MemoryEA(m, v(u(RK)), 20, 4)))
	yk = *I(p.Add(a, base.MemoryEA(m, v(u(RL+i(u(r)>>6)&67108860)), 0, 4)))
	if yk != 0 {
		goto mD
	}
	if u(r+-55216) < 4294956112 {
		goto mE
	}
	yl = r + 21504
	ym = yl & 65535
	yn = base.I32_div_u_s(ym, i(588))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = yn | 4352
	lW = base.I32_rem_u_s(ym, i(28))
	if lW != 0 {
		goto mF
	}
	yo = 0
mG:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = yo
	RM = base.I32_div_u_s((yl-yn*588)&65535, i(28))
	*I(p.Add(a, v(u(c))+152)) = RM + 4449
	yp = c + 72
	if lW != 0 {
		goto mH
	}
	hm = 2
mI:
	RN = *I(p.Add(a, base.MemoryEA(m, v(u(yp)), 20, 4)))
	RO = *I(p.Add(a, base.MemoryEA(m, v(u(RN)), 20, 4)))
	lX = c + 148
	fh = c + 100
	yq = hm
mJ:
	yr = *I(p.Add(a, base.MemoryEA(m, v(u(lX)), 0, 4)))
	ys = 6
	RP = *I(p.Add(a, base.MemoryEA(m, v(u(RO+i(u(yr)>>(uint(ys)%32))&67108860)), 0, 4)))
	lY = RP + yr&255<<1
	RQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(lY)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fh+-4)), 0, 2))) = h(RQ)
	RR = i(*H(p.Add(a, base.MemoryEA(m, v(u(lY)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fh+-2)), 0, 2))) = h(RR)
	RS = i(*H(p.Add(a, base.MemoryEA(m, v(u(lY)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fh)), 0, 2))) = h(RS)
	yt = yq + -1
	if yt != 0 {
		lX = lX + 4
		fh = fh + ys
		yq = yt
		goto mJ
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(yp)), 42, 2))) = h(hm)
	yw = hm + -1
mK:
	*I(p.Add(a, v(u(c))+124)) = yw
	*I(p.Add(a, v(u(c))+80)) = 3
	RV = *I(p.Add(a, v(u(c))+72))
	yx = RV << 1
	*I(p.Add(a, v(u(c))+76)) = x1 + yx
	RW = i(*H(p.Add(a, base.MemoryEA(m, v(u(x2+yx)), 0, 2))))
	n = RW
	goto d
O:
	if ya&1 == 0 {
		lV = bE
		goto mL
	}
	yi = Fn65415(m, c+72, bE, c+148)
	a = m.M
	RE = m.ExcPending
	if RE != 0 {
		goto a
	}
	if yi != 0 {
		goto mA
	}
	RF = *I(p.Add(a, v(u(c))+144))
	lV = RF
mL:
	*I(p.Add(a, v(u(c))+116)) = lV
	r = lV
	goto eU
mp:
	dS = yd + yc
	goto mq
mr:
	lL = lH + (lJ ^ -1)
	goto ms
mu:
	cR = yf + ye
	goto mv
mw:
	lS = lP + (lQ ^ -1)
	goto mx
my:
	yg = cR + 30
	goto mz
mD:
	*I(p.Add(a, v(u(c))+80)) = 768
	yy = yk + r<<1&510
	yz = i(*H(p.Add(a, base.MemoryEA(m, v(u(yy)), 0, 2))))
	*I(p.Add(a, v(u(c))+124)) = yz
	RX = *I(p.Add(a, v(u(c))+72))
	yA = yy + RX<<9 + 512
	*I(p.Add(a, v(u(c))+76)) = yA
	l7 = yA
	yB = yz + -1
	goto eW
mE:
	if 6911 < u(r+-94208) {
		goto mM
	}
	RT = r + 4096 | 32768
	*H(p.Add(a, v(u(c))+102)) = h(RT)
	fi = 64256
ct:
	if yj != 15995908 {
		yv = fi
		goto mN
	}
	hn = fi & 65535
	switch hn + -64384 {
	case 0:
		goto mO
	case 1, 2, 3:
		goto mP
	case 4:
		goto mQ
	case 5:
		goto mR
	default:
	}
	switch hn + -64320 {
	case 0:
		goto mS
	case 1:
		goto mT
	default:
	}
	if hn == 64256 {
		cS = 63009
		goto aR
	}
mP:
	cS = hn + -1438
aR:
	yv = cS & 65535
mN:
	*I(p.Add(a, v(u(c))+104)) = 0
	*I(p.Add(a, v(u(c))+98)) = 131104
	*H(p.Add(a, v(u(c))+96)) = h(yv)
	yw = 1
	goto mK
mC:
	*I(p.Add(a, v(u(c))+124)) = 0
	*I(p.Add(a, v(u(c))+76)) = 14050636
	lZ = 8
	if u(r+-12449) < 90 {
		n = lZ
		goto d
	}
	if u(r+-65382) < 56 {
		n = lZ
		goto d
	}
	if u(r+-12540) < 3 {
		n = lZ
		goto d
	}
	yu = 2
	if u(r+-12353) < 86 {
		n = yu
		goto d
	}
	if u(r+-12445) < 2 {
		n = yu
		goto d
	}
	l7 = 14050636
	yB = -1
	goto eW
mB:
	RI = i(*B(p.Add(a, v(u(c))+141)))
	if RI != 0 {
		goto bO
	}
	if u(r+-12449) < 90 {
		goto bj
	}
	if u(r+-65382) < 56 {
		goto bj
	}
	if u(r+-12541) < 2 {
		goto bj
	}
	if u(r+-12353) < 86 {
		goto bj
	}
	if r == 12540 {
		goto bj
	}
	if 1 < u(r+-12445) {
		goto bO
	}
bj:
	RJ = 1
	*B(p.Add(a, v(u(c))+141)) = b(RJ)
	goto bO
mF:
	yo = lW + 4519
	goto mG
mH:
	hm = 3
	goto mI
mM:
	RU = r | 32768
	*H(p.Add(a, v(u(c))+102)) = h(RU)
	l6 = i(u(r) >> 15)
	if u(r+-178208) < 5762 {
		goto bP
	}
	if u(r+-177984) < 222 {
		goto bP
	}
	if u(r+-173824) < 4149 {
		goto bP
	}
	if u(r+-13312) < 6582 {
		goto bP
	}
	if 42710 < u(r+-131072) {
		goto mU
	}
bP:
	fi = l6 | 64384
	goto ct
mU:
	if u(r+-19968) < 20950 {
		goto mV
	}
	if 27 < u(r+-64014) {
		goto mW
	}
mV:
	fi = l6 | 64320
	goto ct
mW:
	fi = l6 + 64448
	goto ct
mR:
	cS = 48579
	goto aR
mQ:
	cS = 48578
	goto aR
mO:
	cS = 48577
	goto aR
mT:
	cS = 48576
	goto aR
mS:
	cS = 48575
	goto aR
mX:
	bH = n
	goto as
em:
	yK = yF + -1
	if yK != 0 {
		fj = fj + 8
		yF = yK
		goto ki
	}
	goto mX
en:
	bH = n - yG + yH
	goto as
eo:
	aq = aI | 768
	goto ar
kk:
	*I(p.Add(a, v(u(c))+52)) = l9 + -1
	*I(p.Add(a, v(u(c))+4)) = hp + yM
	o = yN
	goto e
mY:
	*I(p.Add(a, v(u(c))+52)) = zi
	S0 = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+4)) = my + S0<<1
	o = zj
	goto e
kl:
	Ss = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = Ss + yP
	bI = *I(p.Add(a, v(u(c))+144))
	hq = *I(p.Add(a, v(u(c))+20))
	St = i(*B(p.Add(a, base.MemoryEA(m, v(u(hq)), 24, 1))))
	if St != 1 {
		s = bI
		goto eX
	}
	yR = *I(p.Add(a, base.MemoryEA(m, v(u(hq)), 32, 4)))
	yS = i(*S(p.Add(a, base.MemoryEA(m, v(u(yR+bI&4095)), 0, 1))))
	if -1 < yS {
		goto P
	}
	bJ = *I(p.Add(a, v(u(c))+44))
	Su = i(*B(p.Add(a, base.MemoryEA(m, v(u(yR+bJ&4095)), 0, 1))))
	if Su&64 == 0 {
		goto P
	}
	yT = *I(p.Add(a, v(u(hq))+28))
	mc = *I(p.Add(a, base.MemoryEA(m, v(u(yT)), 0, 4)))
	md = *I(p.Add(a, base.MemoryEA(m, v(u(yT)), 4, 4)))
	if mc == md {
		goto P
	}
	Sv = base.I32_div_s(md-mc, i(84))
	me = mc
	mf = Sv
mZ:
	mg = i(u(mf) >> 1)
	yU = 84
	yV = me + mg*yU
	mh = *I(p.Add(a, base.MemoryEA(m, v(u(yV)), 0, 4)))
	Sw = base.B2i32(u(mh) < u(bI))
	if u(mh) < u(bI) {
		goto m0
	}
	dT = me
m1:
	if u(mh) < u(bI) {
		goto m2
	}
	mi = mg
m3:
	if mi != 0 {
		me = dT
		mf = mi
		goto mZ
	}
	if dT == md {
		goto P
	}
	Sx = *I(p.Add(a, base.MemoryEA(m, v(u(dT)), 0, 4)))
	if Sx != bI {
		goto P
	}
	mj = *I(p.Add(a, base.MemoryEA(m, v(u(dT)), 16, 4)))
	mk = *I(p.Add(a, base.MemoryEA(m, v(u(dT)), 20, 4)))
	if mj == mk {
		goto P
	}
	Sy = base.I32_div_s(mk-mj, i(84))
	ml = Sy
	mm = mj
m4:
	mn = i(u(ml) >> 1)
	yW = 84
	yX = mm + mn*yW
	mo = *I(p.Add(a, base.MemoryEA(m, v(u(yX)), 0, 4)))
	Sz = base.B2i32(u(mo) < u(bJ))
	if u(mo) < u(bJ) {
		goto m5
	}
	cT = mm
m6:
	if u(mo) < u(bJ) {
		goto m7
	}
	mp = mn
m8:
	if mp != 0 {
		ml = mp
		mm = cT
		goto m4
	}
	if cT == mk {
		goto P
	}
	SA = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 0, 4)))
	if SA != bJ {
		goto P
	}
	mq = *I(p.Add(a, u(c)))
	SB = *I(p.Add(a, u(hq)))
	if SB != 2 {
		goto m9
	}
	*I(p.Add(a, v(u(c))+52)) = 7
	yY = cT + mq<<1 + 34
na:
	*I(p.Add(a, v(u(c))+8)) = 3
	*I(p.Add(a, v(u(c))+4)) = yY
	SC = *I(p.Add(a, v(u(c))+48))
	SD = *I(p.Add(a, base.MemoryEA(m, v(u(SC)), 32, 4)))
	if SD != 15995884 {
		goto cu
	}
	if mq != 3 {
		goto cu
	}
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+4)) = 14050636
	yZ = 8
	if u(bJ+-12449) < 90 {
		mr = yZ
		goto eY
	}
	if u(bJ+-65382) < 56 {
		mr = yZ
		goto eY
	}
	if 85 < u(bJ+-12353) {
		goto cu
	}
	mr = 2
eY:
	*I(p.Add(a, v(u(c))+44)) = 0
	o = mr
	goto e
eZ:
	zj = i(*H(p.Add(a, base.MemoryEA(m, v(u(my)), 0, 2))))
	if zj == 0 {
		goto ep
	}
	goto mY
nb:
	SZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(y0)), 0, 2))))
	o = SZ
	goto e
cu:
	*I(p.Add(a, v(u(c))+44)) = 0
	SY = i(*H(p.Add(a, base.MemoryEA(m, v(u(cT+mq<<1+28)), 0, 2))))
	o = SY
	goto e
eX:
	SG = *I(p.Add(a, v(u(c))+48))
	y1 = *I(p.Add(a, base.MemoryEA(m, v(u(SG)), 32, 4)))
	if y1 != 15995884 {
		goto bQ
	}
	SH = *I(p.Add(a, u(c)))
	switch SH {
	case 0:
		goto nc
	default:
	case 3:
		goto nd
	}
bQ:
	SK = *I(p.Add(a, v(u(c))+20))
	SL = *I(p.Add(a, base.MemoryEA(m, v(u(SK)), 20, 4)))
	y2 = *I(p.Add(a, base.MemoryEA(m, v(u(SL+i(u(s)>>6)&67108860)), 0, 4)))
	if y2 != 0 {
		goto ne
	}
	if u(s+-55216) < 4294956112 {
		goto nf
	}
	y3 = s + 21504
	y4 = y3 & 65535
	y5 = base.I32_div_u_s(y4, i(588))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = y5 | 4352
	mt = base.I32_rem_u_s(y4, i(28))
	if mt != 0 {
		goto ng
	}
	y6 = 0
nh:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = y6
	SM = base.I32_div_u_s((y3-y5*588)&65535, i(28))
	*I(p.Add(a, v(u(c))+152)) = SM + 4449
	if mt != 0 {
		goto ni
	}
	hr = 2
nj:
	SN = *I(p.Add(a, v(u(c))+20))
	SO = *I(p.Add(a, base.MemoryEA(m, v(u(SN)), 20, 4)))
	mu = c + 148
	fk = c + 28
	y7 = hr
nk:
	y8 = *I(p.Add(a, base.MemoryEA(m, v(u(mu)), 0, 4)))
	y9 = 6
	SP = *I(p.Add(a, base.MemoryEA(m, v(u(SO+i(u(y8)>>(uint(y9)%32))&67108860)), 0, 4)))
	mv = SP + y8&255<<1
	SQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(mv)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fk+-4)), 0, 2))) = h(SQ)
	SR = i(*H(p.Add(a, base.MemoryEA(m, v(u(mv)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fk+-2)), 0, 2))) = h(SR)
	SS = i(*H(p.Add(a, base.MemoryEA(m, v(u(mv)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fk)), 0, 2))) = h(SS)
	za = y7 + -1
	if za != 0 {
		mu = mu + 4
		fk = fk + y9
		y7 = za
		goto nk
	}
	*H(p.Add(a, v(u(c))+42)) = h(hr)
	zd = hr + -1
nl:
	*I(p.Add(a, v(u(c))+52)) = zd
	*I(p.Add(a, v(u(c))+8)) = 3
	SV = *I(p.Add(a, u(c)))
	ze = SV << 1
	*I(p.Add(a, v(u(c))+4)) = c + 30 + ze
	SW = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+24+ze)), 0, 2))))
	o = SW
	goto e
P:
	if yS&1 == 0 {
		ms = bI
		goto nm
	}
	y0 = Fn65415(m, c, bI, c+148)
	a = m.M
	SE = m.ExcPending
	if SE != 0 {
		goto a
	}
	if y0 != 0 {
		goto nb
	}
	SF = *I(p.Add(a, v(u(c))+144))
	ms = SF
nm:
	*I(p.Add(a, v(u(c))+44)) = ms
	s = ms
	goto eX
m0:
	dT = yV + yU
	goto m1
m2:
	mi = mf + (mg ^ -1)
	goto m3
m5:
	cT = yX + yW
	goto m6
m7:
	mp = ml + (mn ^ -1)
	goto m8
m9:
	yY = cT + 30
	goto na
ne:
	*I(p.Add(a, v(u(c))+8)) = 768
	zf = y2 + s<<1&510
	zg = i(*H(p.Add(a, base.MemoryEA(m, v(u(zf)), 0, 2))))
	*I(p.Add(a, v(u(c))+52)) = zg
	SX = *I(p.Add(a, u(c)))
	zh = zf + SX<<9 + 512
	*I(p.Add(a, v(u(c))+4)) = zh
	my = zh
	zi = zg + -1
	goto eZ
nf:
	if 6911 < u(s+-94208) {
		goto nn
	}
	ST = s + 4096 | 32768
	*H(p.Add(a, v(u(c))+30)) = h(ST)
	fl = 64256
cv:
	if y1 != 15995908 {
		zc = fl
		goto no
	}
	hs = fl & 65535
	switch hs + -64384 {
	case 0:
		goto np
	case 1, 2, 3:
		goto nq
	case 4:
		goto nr
	case 5:
		goto ns
	default:
	}
	switch hs + -64320 {
	case 0:
		goto nt
	case 1:
		goto nu
	default:
	}
	if hs == 64256 {
		cU = 63009
		goto aS
	}
nq:
	cU = hs + -1438
aS:
	zc = cU & 65535
no:
	*I(p.Add(a, v(u(c))+32)) = 0
	*I(p.Add(a, v(u(c))+26)) = 131104
	*H(p.Add(a, v(u(c))+24)) = h(zc)
	zd = 1
	goto nl
nd:
	*I(p.Add(a, v(u(c))+52)) = 0
	*I(p.Add(a, v(u(c))+4)) = 14050636
	mw = 8
	if u(s+-12449) < 90 {
		o = mw
		goto e
	}
	if u(s+-65382) < 56 {
		o = mw
		goto e
	}
	if u(s+-12540) < 3 {
		o = mw
		goto e
	}
	zb = 2
	if u(s+-12353) < 86 {
		o = zb
		goto e
	}
	if u(s+-12445) < 2 {
		o = zb
		goto e
	}
	my = 14050636
	zi = -1
	goto eZ
nc:
	SI = i(*B(p.Add(a, v(u(c))+69)))
	if SI != 0 {
		goto bQ
	}
	if u(s+-12449) < 90 {
		goto bk
	}
	if u(s+-65382) < 56 {
		goto bk
	}
	if u(s+-12541) < 2 {
		goto bk
	}
	if u(s+-12353) < 86 {
		goto bk
	}
	if s == 12540 {
		goto bk
	}
	if 1 < u(s+-12445) {
		goto bQ
	}
bk:
	SJ = 1
	*B(p.Add(a, v(u(c))+69)) = b(SJ)
	goto bQ
ng:
	y6 = mt + 4519
	goto nh
ni:
	hr = 3
	goto nj
nn:
	SU = s | 32768
	*H(p.Add(a, v(u(c))+30)) = h(SU)
	mx = i(u(s) >> 15)
	if u(s+-178208) < 5762 {
		goto bR
	}
	if u(s+-177984) < 222 {
		goto bR
	}
	if u(s+-173824) < 4149 {
		goto bR
	}
	if u(s+-13312) < 6582 {
		goto bR
	}
	if 42710 < u(s+-131072) {
		goto nv
	}
bR:
	fl = mx | 64384
	goto cv
nv:
	if u(s+-19968) < 20950 {
		goto nw
	}
	if 27 < u(s+-64014) {
		goto nx
	}
nw:
	fl = mx | 64320
	goto cv
nx:
	fl = mx + 64448
	goto cv
ns:
	cU = 48579
	goto aS
nr:
	cU = 48578
	goto aS
np:
	cU = 48577
	goto aS
nu:
	cU = 48576
	goto aS
nt:
	cU = 48575
	goto aS
ny:
	bK = o
	goto au
es:
	zr = zm + -1
	if zr != 0 {
		fm = fm + 8
		zm = zr
		goto km
	}
	goto ny
et:
	bK = o - zn + zo
	goto au
eu:
	a7 = aJ | 768
	goto at
ew:
	if u(zt) <= u(cQ) {
		goto mk
	}
	if l5 == 0 {
		eB = c
		goto aG
	}
nz:
	zu = *I(p.Add(a, v(u(c))+124))
	if zu == 0 {
		goto e0
	}
	Tg = *I(p.Add(a, v(u(c))+80))
	zv = Tg << 1
	Th = *I(p.Add(a, v(u(c))+76))
	hw = Th
	mB = zu
nA:
	zw = i(*H(p.Add(a, base.MemoryEA(m, v(u(hw)), 0, 2))))
	if zw != 0 {
		goto nB
	}
	zx = hw + zv
	mC = mB + -1
	if mC != 0 {
		hw = zx
		mB = mC
		goto nA
	}
	*I(p.Add(a, v(u(c))+124)) = mC
	*I(p.Add(a, v(u(c))+76)) = zx
e0:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 0
	Ti = *I(p.Add(a, v(u(c))+136))
	Tj = *I(p.Add(a, v(u(c))+84))
	Tk = *I(p.Add(a, v(u(c))+88))
	Tl = *I(p.Add(a, v(u(c))+132))
	zy = m.T0[Tl].(func(*base.Module, i, i, i, i) i)(m, Ti, c+144, Tj, Tk)
	a = m.M
	Tm = m.ExcPending
	if Tm != 0 {
		goto a
	}
	if 0 < zy {
		goto nC
	}
	Tn = *I(p.Add(a, v(u(c))+72))
	mD = Tn + 1
	*I(p.Add(a, v(u(c))+72)) = mD
	zz = -1
	if 3 < u(mD) {
		q = zz
		goto f
	}
	if mD != 3 {
		goto e1
	}
	To = *I(p.Add(a, v(u(c))+120))
	Tp = *I(p.Add(a, base.MemoryEA(m, v(u(To)), 32, 4)))
	if Tp != 15995884 {
		goto e1
	}
	Tq = i(*B(p.Add(a, v(u(c))+141)))
	if Tq&1 == 0 {
		q = zz
		goto f
	}
e1:
	Tr = *I(p.Add(a, v(u(c))+128))
	*I(p.Add(a, v(u(c))+84)) = Tr
	q = 0
f:
	if q < 1 {
		goto e2
	}
	T2 = *I(p.Add(a, v(u(c))+120))
	m1 = *I(p.Add(a, base.MemoryEA(m, v(u(T2)), 32, 4)))
	if m1 == 0 {
		goto e2
	}
	T3 = *I(p.Add(a, base.MemoryEA(m, v(u(m1)), 0, 4)))
	if T3 == 0 {
		aK = q
		goto e3
	}
	T4 = *I(p.Add(a, v(u(c))+72))
	if T4 != 0 {
		aK = q
		goto e3
	}
	bN = c + 72
	T5 = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 48, 4)))
	z4 = *I(p.Add(a, base.MemoryEA(m, v(u(T5)), 32, 4)))
	if z4 == 15995908 {
		bO = q
		goto aA
	}
	if u(q) < 7239 {
		bO = q
		goto aA
	}
	hA = *I(p.Add(a, base.MemoryEA(m, v(u(z4)), 0, 4)))
	T6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(hA)), 84, 2))))
	if u(T6) < u(q) {
		bO = q
		goto aA
	}
	z5 = *I(p.Add(a, v(u(hA))+80))
	if z5 < 1 {
		bO = q
		goto aA
	}
	fp = hA + 20
	z6 = z5
nD:
	z7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(fp+-4)), 0, 2))))
	if u(q) < u(z7) {
		goto e4
	}
	T7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(fp+-2)), 0, 2))))
	if u(T7) < u(q) {
		goto e4
	}
	z8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(fp)), 0, 2))))
	if hA != 15995968 {
		goto e5
	}
	if z8&65535 != 0 {
		goto e5
	}
	T8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bN)), 68, 1))))
	z9 = (T8 ^ -1) & 1
	*B(p.Add(a, v(u(bN))+68)) = b(z9)
	if z9 != 0 {
		bO = q
		goto aA
	}
	T9 = *I(p.Add(a, v(u(bN))+52))
	Aa = 1
	*I(p.Add(a, v(u(bN))+52)) = T9 + Aa
	Ua = *I(p.Add(a, v(u(bN))+4))
	Ub = *I(p.Add(a, v(u(bN))+8))
	*I(p.Add(a, v(u(bN))+4)) = Ua - Ub<<(uint(Aa)%32)
	bO = 64390
aA:
	aK = bO & 65535
e3:
	Uc = *I(p.Add(a, base.MemoryEA(m, v(u(m1)), 8, 4)))
	if Uc == 0 {
		cX = aK
		goto aT
	}
	Ud = *I(p.Add(a, v(u(c))+120))
	Ue = *I(p.Add(a, base.MemoryEA(m, v(u(Ud)), 32, 4)))
	Uf = *I(p.Add(a, base.MemoryEA(m, v(u(Ue)), 8, 4)))
	if Uf != 1 {
		cX = aK
		goto aT
	}
	if 31 < u(aK) {
		cX = aK
		goto aT
	}
	Ug = *I(p.Add(a, v(u(c))+72))
	if Ug != 2 {
		cX = aK
		goto aT
	}
	if 29 < u(aK&65535) {
		goto e6
	}
	if i(1)<<(uint(aK)%32)&537288448 == 0 {
		goto e6
	}
	cX = aK | 256
aT:
	Uh = *I(p.Add(a, v(u(c))+72))
	if Uh == cQ {
		goto nz
	}
	Ac = cX
	Ad = hv
	goto ko
ev:
	zs = *I(p.Add(a, u(c)))
	if hu == zs {
		m2 = aq
		m3 = a7
		goto ex
	}
	zt = zs
	hv = a7
	goto ew
nB:
	*I(p.Add(a, v(u(c))+124)) = mB + -1
	*I(p.Add(a, v(u(c))+76)) = hw + zv
	q = zw
	goto f
nE:
	*I(p.Add(a, v(u(c))+124)) = z2
	T1 = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, v(u(c))+76)) = m0 + T1<<1
	q = z3
	goto f
nC:
	Ts = *I(p.Add(a, v(u(c))+84))
	*I(p.Add(a, v(u(c))+84)) = Ts + zy
	bL = *I(p.Add(a, v(u(c))+144))
	hx = *I(p.Add(a, v(u(c))+92))
	Tt = i(*B(p.Add(a, base.MemoryEA(m, v(u(hx)), 24, 1))))
	if Tt != 1 {
		t = bL
		goto e7
	}
	zA = *I(p.Add(a, base.MemoryEA(m, v(u(hx)), 32, 4)))
	zB = i(*S(p.Add(a, base.MemoryEA(m, v(u(zA+bL&4095)), 0, 1))))
	if -1 < zB {
		goto Q
	}
	bM = *I(p.Add(a, v(u(c))+116))
	Tu = i(*B(p.Add(a, base.MemoryEA(m, v(u(zA+bM&4095)), 0, 1))))
	if Tu&64 == 0 {
		goto Q
	}
	zC = *I(p.Add(a, v(u(hx))+28))
	mE = *I(p.Add(a, base.MemoryEA(m, v(u(zC)), 0, 4)))
	mF = *I(p.Add(a, base.MemoryEA(m, v(u(zC)), 4, 4)))
	if mE == mF {
		goto Q
	}
	Tv = base.I32_div_s(mF-mE, i(84))
	mG = Tv
	mH = mE
nF:
	mI = i(u(mG) >> 1)
	zD = 84
	zE = mH + mI*zD
	mJ = *I(p.Add(a, base.MemoryEA(m, v(u(zE)), 0, 4)))
	Tw = base.B2i32(u(mJ) < u(bL))
	if u(mJ) < u(bL) {
		goto nG
	}
	dU = mH
nH:
	if u(mJ) < u(bL) {
		goto nI
	}
	mK = mI
nJ:
	if mK != 0 {
		mG = mK
		mH = dU
		goto nF
	}
	if dU == mF {
		goto Q
	}
	Tx = *I(p.Add(a, base.MemoryEA(m, v(u(dU)), 0, 4)))
	if Tx != bL {
		goto Q
	}
	mL = *I(p.Add(a, base.MemoryEA(m, v(u(dU)), 16, 4)))
	mM = *I(p.Add(a, base.MemoryEA(m, v(u(dU)), 20, 4)))
	if mL == mM {
		goto Q
	}
	Ty = base.I32_div_s(mM-mL, i(84))
	mN = mL
	mO = Ty
nK:
	mP = i(u(mO) >> 1)
	zF = 84
	zG = mN + mP*zF
	mQ = *I(p.Add(a, base.MemoryEA(m, v(u(zG)), 0, 4)))
	Tz = base.B2i32(u(mQ) < u(bM))
	if u(mQ) < u(bM) {
		goto nL
	}
	cV = mN
nM:
	if u(mQ) < u(bM) {
		goto nN
	}
	mR = mP
nO:
	if mR != 0 {
		mN = cV
		mO = mR
		goto nK
	}
	if cV == mM {
		goto Q
	}
	TA = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 0, 4)))
	if TA != bM {
		goto Q
	}
	mS = *I(p.Add(a, v(u(c))+72))
	TB = *I(p.Add(a, u(hx)))
	if TB != 2 {
		goto nP
	}
	*I(p.Add(a, v(u(c))+124)) = 7
	zH = cV + mS<<1 + 34
nQ:
	*I(p.Add(a, v(u(c))+80)) = 3
	*I(p.Add(a, v(u(c))+76)) = zH
	TC = *I(p.Add(a, v(u(c))+120))
	TD = *I(p.Add(a, base.MemoryEA(m, v(u(TC)), 32, 4)))
	if TD != 15995884 {
		goto cw
	}
	if mS != 3 {
		goto cw
	}
	*I(p.Add(a, v(u(c))+124)) = 0
	*I(p.Add(a, v(u(c))+76)) = 14050636
	zI = 8
	if u(bM+-12449) < 90 {
		mT = zI
		goto e8
	}
	if u(bM+-65382) < 56 {
		mT = zI
		goto e8
	}
	if 85 < u(bM+-12353) {
		goto cw
	}
	mT = 2
e8:
	*I(p.Add(a, v(u(c))+116)) = 0
	q = mT
	goto f
e9:
	z3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(m0)), 0, 2))))
	if z3 == 0 {
		goto e0
	}
	goto nE
nR:
	TZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(zJ)), 0, 2))))
	q = TZ
	goto f
cw:
	*I(p.Add(a, v(u(c))+116)) = 0
	TY = i(*H(p.Add(a, base.MemoryEA(m, v(u(cV+mS<<1+28)), 0, 2))))
	q = TY
	goto f
e7:
	TG = *I(p.Add(a, v(u(c))+120))
	zK = *I(p.Add(a, base.MemoryEA(m, v(u(TG)), 32, 4)))
	if zK != 15995884 {
		goto bS
	}
	TH = *I(p.Add(a, v(u(c))+72))
	switch TH {
	case 0:
		goto nS
	default:
	case 3:
		goto nT
	}
bS:
	TK = *I(p.Add(a, v(u(c))+92))
	TL = *I(p.Add(a, base.MemoryEA(m, v(u(TK)), 20, 4)))
	zL = *I(p.Add(a, base.MemoryEA(m, v(u(TL+i(u(t)>>6)&67108860)), 0, 4)))
	if zL != 0 {
		goto nU
	}
	if u(t+-55216) < 4294956112 {
		goto nV
	}
	zM = t + 21504
	zN = zM & 65535
	zO = base.I32_div_u_s(zN, i(588))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = zO | 4352
	mV = base.I32_rem_u_s(zN, i(28))
	if mV != 0 {
		goto nW
	}
	zP = 0
nX:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = zP
	TM = base.I32_div_u_s((zM-zO*588)&65535, i(28))
	*I(p.Add(a, v(u(c))+152)) = TM + 4449
	zQ = c + 72
	if mV != 0 {
		goto nY
	}
	hy = 2
nZ:
	TN = *I(p.Add(a, base.MemoryEA(m, v(u(zQ)), 20, 4)))
	TO = *I(p.Add(a, base.MemoryEA(m, v(u(TN)), 20, 4)))
	mW = c + 148
	fn = c + 100
	zR = hy
n0:
	zS = *I(p.Add(a, base.MemoryEA(m, v(u(mW)), 0, 4)))
	zT = 6
	TP = *I(p.Add(a, base.MemoryEA(m, v(u(TO+i(u(zS)>>(uint(zT)%32))&67108860)), 0, 4)))
	mX = TP + zS&255<<1
	TQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(mX)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fn+-4)), 0, 2))) = h(TQ)
	TR = i(*H(p.Add(a, base.MemoryEA(m, v(u(mX)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fn+-2)), 0, 2))) = h(TR)
	TS = i(*H(p.Add(a, base.MemoryEA(m, v(u(mX)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fn)), 0, 2))) = h(TS)
	zU = zR + -1
	if zU != 0 {
		mW = mW + 4
		fn = fn + zT
		zR = zU
		goto n0
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(zQ)), 42, 2))) = h(hy)
	zX = hy + -1
n1:
	*I(p.Add(a, v(u(c))+124)) = zX
	*I(p.Add(a, v(u(c))+80)) = 3
	TV = *I(p.Add(a, v(u(c))+72))
	zY = TV << 1
	*I(p.Add(a, v(u(c))+76)) = x1 + zY
	TW = i(*H(p.Add(a, base.MemoryEA(m, v(u(x2+zY)), 0, 2))))
	q = TW
	goto f
Q:
	if zB&1 == 0 {
		mU = bL
		goto n2
	}
	zJ = Fn65415(m, c+72, bL, c+148)
	a = m.M
	TE = m.ExcPending
	if TE != 0 {
		goto a
	}
	if zJ != 0 {
		goto nR
	}
	TF = *I(p.Add(a, v(u(c))+144))
	mU = TF
n2:
	*I(p.Add(a, v(u(c))+116)) = mU
	t = mU
	goto e7
nG:
	dU = zE + zD
	goto nH
nI:
	mK = mG + (mI ^ -1)
	goto nJ
nL:
	cV = zG + zF
	goto nM
nN:
	mR = mO + (mP ^ -1)
	goto nO
nP:
	zH = cV + 30
	goto nQ
nU:
	*I(p.Add(a, v(u(c))+80)) = 768
	zZ = zL + t<<1&510
	z0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(zZ)), 0, 2))))
	*I(p.Add(a, v(u(c))+124)) = z0
	TX = *I(p.Add(a, v(u(c))+72))
	z1 = zZ + TX<<9 + 512
	*I(p.Add(a, v(u(c))+76)) = z1
	m0 = z1
	z2 = z0 + -1
	goto e9
nV:
	if 6911 < u(t+-94208) {
		goto n3
	}
	TT = t + 4096 | 32768
	*H(p.Add(a, v(u(c))+102)) = h(TT)
	fo = 64256
cx:
	if zK != 15995908 {
		zW = fo
		goto n4
	}
	hz = fo & 65535
	switch hz + -64384 {
	case 0:
		goto n5
	case 1, 2, 3:
		goto n6
	case 4:
		goto n7
	case 5:
		goto n8
	default:
	}
	switch hz + -64320 {
	case 0:
		goto n9
	case 1:
		goto oa
	default:
	}
	if hz == 64256 {
		cW = 63009
		goto aU
	}
n6:
	cW = hz + -1438
aU:
	zW = cW & 65535
n4:
	*I(p.Add(a, v(u(c))+104)) = 0
	*I(p.Add(a, v(u(c))+98)) = 131104
	*H(p.Add(a, v(u(c))+96)) = h(zW)
	zX = 1
	goto n1
nT:
	*I(p.Add(a, v(u(c))+124)) = 0
	*I(p.Add(a, v(u(c))+76)) = 14050636
	mY = 8
	if u(t+-12449) < 90 {
		q = mY
		goto f
	}
	if u(t+-65382) < 56 {
		q = mY
		goto f
	}
	if u(t+-12540) < 3 {
		q = mY
		goto f
	}
	zV = 2
	if u(t+-12353) < 86 {
		q = zV
		goto f
	}
	if u(t+-12445) < 2 {
		q = zV
		goto f
	}
	m0 = 14050636
	z2 = -1
	goto e9
nS:
	TI = i(*B(p.Add(a, v(u(c))+141)))
	if TI != 0 {
		goto bS
	}
	if u(t+-12449) < 90 {
		goto bl
	}
	if u(t+-65382) < 56 {
		goto bl
	}
	if u(t+-12541) < 2 {
		goto bl
	}
	if u(t+-12353) < 86 {
		goto bl
	}
	if t == 12540 {
		goto bl
	}
	if 1 < u(t+-12445) {
		goto bS
	}
bl:
	TJ = 1
	*B(p.Add(a, v(u(c))+141)) = b(TJ)
	goto bS
nW:
	zP = mV + 4519
	goto nX
nY:
	hy = 3
	goto nZ
n3:
	TU = t | 32768
	*H(p.Add(a, v(u(c))+102)) = h(TU)
	mZ = i(u(t) >> 15)
	if u(t+-178208) < 5762 {
		goto bT
	}
	if u(t+-177984) < 222 {
		goto bT
	}
	if u(t+-173824) < 4149 {
		goto bT
	}
	if u(t+-13312) < 6582 {
		goto bT
	}
	if 42710 < u(t+-131072) {
		goto ob
	}
bT:
	fo = mZ | 64384
	goto cx
ob:
	if u(t+-19968) < 20950 {
		goto oc
	}
	if 27 < u(t+-64014) {
		goto od
	}
oc:
	fo = mZ | 64320
	goto cx
od:
	fo = mZ + 64448
	goto cx
n8:
	cW = 48579
	goto aU
n7:
	cW = 48578
	goto aU
n5:
	cW = 48577
	goto aU
oa:
	cW = 48576
	goto aU
n9:
	cW = 48575
	goto aU
e6:
	cX = aK | 768
	goto aT
e2:
	if 0 <= q {
		cX = q
		goto aT
	}
	m2 = -1
	m3 = hv
	goto ex
oe:
	bO = q
	goto aA
e4:
	Ab = z6 + -1
	if Ab != 0 {
		fp = fp + 8
		z6 = Ab
		goto nD
	}
	goto oe
e5:
	bO = q - z7 + z8
	goto aA
ml:
	Af = aq - hv
	goto mm
of:
	if u(hJ) <= u(cZ) {
		goto og
	}
	Cr = -1
oh:
	X = Cr
	Y = c
	goto b
oi:
	UU = i(*H(p.Add(a, base.MemoryEA(m, v(u(AA)), 0, 2))))
	N = UU
	goto aH
hO:
	*I(p.Add(a, v(u(c))+124)) = m4 + -1
	*I(p.Add(a, v(u(c))+76)) = hB + Am
	N = An
	goto aH
oj:
	*I(p.Add(a, v(u(c))+124)) = AR + -1
	*I(p.Add(a, v(u(c))+76)) = np + 2048
	N = AS
	goto aH
hP:
	Ur = *I(p.Add(a, v(u(c))+84))
	*I(p.Add(a, v(u(c))+84)) = Ur + Ap
	bP = *I(p.Add(a, v(u(c))+144))
	dV = *I(p.Add(a, v(u(c))+92))
	Us = i(*B(p.Add(a, base.MemoryEA(m, v(u(dV)), 24, 1))))
	if Us != 1 {
		ag = bP
		AC = dV
		goto fa
	}
	Ar = *I(p.Add(a, base.MemoryEA(m, v(u(dV)), 32, 4)))
	As = i(*S(p.Add(a, base.MemoryEA(m, v(u(Ar+bP&4095)), 0, 1))))
	if -1 < As {
		goto R
	}
	fq = *I(p.Add(a, v(u(c))+116))
	Ut = i(*B(p.Add(a, base.MemoryEA(m, v(u(Ar+fq&4095)), 0, 1))))
	if Ut&64 == 0 {
		goto R
	}
	At = *I(p.Add(a, v(u(dV))+28))
	m6 = *I(p.Add(a, base.MemoryEA(m, v(u(At)), 0, 4)))
	m7 = *I(p.Add(a, base.MemoryEA(m, v(u(At)), 4, 4)))
	if m6 == m7 {
		goto R
	}
	Uu = base.I32_div_s(m7-m6, i(84))
	m8 = Uu
	m9 = m6
ok:
	na = i(u(m8) >> 1)
	Au = 84
	Av = m9 + na*Au
	nb = *I(p.Add(a, base.MemoryEA(m, v(u(Av)), 0, 4)))
	Uv = base.B2i32(u(nb) < u(bP))
	if u(nb) < u(bP) {
		goto ol
	}
	dW = m9
om:
	if u(nb) < u(bP) {
		goto on
	}
	nc = na
oo:
	if nc != 0 {
		m8 = nc
		m9 = dW
		goto ok
	}
	if dW == m7 {
		goto R
	}
	Uw = *I(p.Add(a, base.MemoryEA(m, v(u(dW)), 0, 4)))
	if Uw != bP {
		goto R
	}
	nd = *I(p.Add(a, base.MemoryEA(m, v(u(dW)), 16, 4)))
	ne = *I(p.Add(a, base.MemoryEA(m, v(u(dW)), 20, 4)))
	if nd == ne {
		goto R
	}
	Ux = base.I32_div_s(ne-nd, i(84))
	nf = nd
	ng = Ux
op:
	nh = i(u(ng) >> 1)
	Aw = 84
	Ax = nf + nh*Aw
	ni = *I(p.Add(a, base.MemoryEA(m, v(u(Ax)), 0, 4)))
	Uy = base.B2i32(u(ni) < u(fq))
	if u(ni) < u(fq) {
		goto oq
	}
	c0 = nf
or:
	if u(ni) < u(fq) {
		goto os
	}
	nj = nh
ot:
	if nj != 0 {
		nf = c0
		ng = nj
		goto op
	}
	if c0 == ne {
		goto R
	}
	Uz = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 0, 4)))
	if Uz != fq {
		goto R
	}
	Ay = *I(p.Add(a, v(u(c))+72))
	UA = *I(p.Add(a, u(dV)))
	if UA != 2 {
		goto ou
	}
	*I(p.Add(a, v(u(c))+124)) = 7
	Az = c0 + Ay<<1 + 34
ov:
	*I(p.Add(a, v(u(c))+116)) = 0
	*I(p.Add(a, v(u(c))+80)) = 3
	*I(p.Add(a, v(u(c))+76)) = Az
	UB = i(*H(p.Add(a, base.MemoryEA(m, v(u(c0+Ay<<1)), 28, 2))))
	N = UB
	goto aH
fa:
	UF = *I(p.Add(a, base.MemoryEA(m, v(u(AC)), 20, 4)))
	AD = *I(p.Add(a, base.MemoryEA(m, v(u(UF+i(u(ag)>>6)&67108860)), 0, 4)))
	if AD != 0 {
		goto ow
	}
	if u(ag+-55216) < 4294956112 {
		goto ox
	}
	AE = ag + 21504
	AF = AE & 65535
	AG = base.I32_div_u_s(AF, i(588))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = AG | 4352
	nl = base.I32_rem_u_s(AF, i(28))
	if nl != 0 {
		goto oy
	}
	AH = 0
oz:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = AH
	UG = base.I32_div_u_s((AE-AG*588)&65535, i(28))
	*I(p.Add(a, v(u(c))+152)) = UG + 4449
	AI = c + 72
	if nl != 0 {
		goto oA
	}
	hC = 2
oB:
	UH = *I(p.Add(a, base.MemoryEA(m, v(u(AI)), 20, 4)))
	UI = *I(p.Add(a, base.MemoryEA(m, v(u(UH)), 20, 4)))
	nm = c + 148
	fr = c + 100
	AJ = hC
oC:
	AK = *I(p.Add(a, base.MemoryEA(m, v(u(nm)), 0, 4)))
	AL = 6
	UJ = *I(p.Add(a, base.MemoryEA(m, v(u(UI+i(u(AK)>>(uint(AL)%32))&67108860)), 0, 4)))
	nn = UJ + AK&255<<1
	UK = i(*H(p.Add(a, base.MemoryEA(m, v(u(nn)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fr+-4)), 0, 2))) = h(UK)
	UL = i(*H(p.Add(a, base.MemoryEA(m, v(u(nn)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fr+-2)), 0, 2))) = h(UL)
	UM = i(*H(p.Add(a, base.MemoryEA(m, v(u(nn)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fr)), 0, 2))) = h(UM)
	AM = AJ + -1
	if AM != 0 {
		nm = nm + 4
		fr = fr + AL
		AJ = AM
		goto oC
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(AI)), 42, 2))) = h(hC)
	AO = hC + -1
oD:
	*I(p.Add(a, v(u(c))+124)) = AO
	*I(p.Add(a, v(u(c))+80)) = 3
	UR = *I(p.Add(a, v(u(c))+72))
	AP = UR << 1
	*I(p.Add(a, v(u(c))+76)) = Aj + AP
	US = i(*H(p.Add(a, base.MemoryEA(m, v(u(Ak+AP)), 0, 2))))
	N = US
	goto aH
R:
	if As&1 == 0 {
		nk = bP
		AB = dV
		goto oE
	}
	AA = Fn65415(m, c+72, bP, c+148)
	a = m.M
	UC = m.ExcPending
	if UC != 0 {
		goto a
	}
	if AA != 0 {
		goto oi
	}
	UD = *I(p.Add(a, v(u(c))+92))
	UE = *I(p.Add(a, v(u(c))+144))
	nk = UE
	AB = UD
oE:
	*I(p.Add(a, v(u(c))+116)) = nk
	ag = nk
	AC = AB
	goto fa
ol:
	dW = Av + Au
	goto om
on:
	nc = m8 + (na ^ -1)
	goto oo
oq:
	c0 = Ax + Aw
	goto or
os:
	nj = ng + (nh ^ -1)
	goto ot
ou:
	Az = c0 + 30
	goto ov
ow:
	*I(p.Add(a, v(u(c))+80)) = 768
	AQ = AD + ag<<1&510
	AR = i(*H(p.Add(a, base.MemoryEA(m, v(u(AQ)), 0, 2))))
	*I(p.Add(a, v(u(c))+124)) = AR
	UT = *I(p.Add(a, v(u(c))+72))
	np = AQ + UT<<9
	*I(p.Add(a, v(u(c))+76)) = np + 512
	AS = i(*H(p.Add(a, base.MemoryEA(m, v(u(np)), 512, 2))))
	if AS == 0 {
		goto dz
	}
	goto oj
ox:
	if 6911 < u(ag+-94208) {
		goto oF
	}
	UN = ag + 4096 | 32768
	*H(p.Add(a, v(u(c))+102)) = h(UN)
	fs = 64256
cy:
	UP = *I(p.Add(a, v(u(c))+120))
	UQ = *I(p.Add(a, base.MemoryEA(m, v(u(UP)), 32, 4)))
	if UQ != 15995908 {
		AN = fs
		goto oG
	}
	hD = fs & 65535
	switch hD + -64384 {
	case 0:
		goto oH
	case 1, 2, 3:
		goto oI
	case 4:
		goto oJ
	case 5:
		goto oK
	default:
	}
	switch hD + -64320 {
	case 0:
		goto oL
	case 1:
		goto oM
	default:
	}
	if hD == 64256 {
		c1 = 63009
		goto aV
	}
oI:
	c1 = hD + -1438
aV:
	AN = c1 & 65535
oG:
	*I(p.Add(a, v(u(c))+104)) = 0
	*I(p.Add(a, v(u(c))+98)) = 131104
	*H(p.Add(a, v(u(c))+96)) = h(AN)
	AO = 1
	goto oD
oy:
	AH = nl + 4519
	goto oz
oA:
	hC = 3
	goto oB
oF:
	UO = ag | 32768
	*H(p.Add(a, v(u(c))+102)) = h(UO)
	no = i(u(ag) >> 15)
	if u(ag+-178208) < 5762 {
		goto bU
	}
	if u(ag+-177984) < 222 {
		goto bU
	}
	if u(ag+-173824) < 4149 {
		goto bU
	}
	if u(ag+-13312) < 6582 {
		goto bU
	}
	if 42710 < u(ag+-131072) {
		goto oN
	}
bU:
	fs = no | 64384
	goto cy
oN:
	if u(ag+-19968) < 20950 {
		goto oO
	}
	if 27 < u(ag+-64014) {
		goto oP
	}
oO:
	fs = no | 64320
	goto cy
oP:
	fs = no + 64448
	goto cy
oK:
	c1 = 48579
	goto aV
oJ:
	c1 = 48578
	goto aV
oH:
	c1 = 48577
	goto aV
oM:
	c1 = 48576
	goto aV
oL:
	c1 = 48575
	goto aV
oQ:
	bR = N
	goto ah
dB:
	A0 = AV + -1
	if A0 != 0 {
		ft = ft + 8
		AV = A0
		goto hQ
	}
	goto oQ
dC:
	bR = N - AW + AX
	goto ah
dD:
	ar = aL | 768
	goto ag
oR:
	VM = i(*H(p.Add(a, base.MemoryEA(m, v(u(Bg)), 0, 2))))
	O = VM
	goto aI
hS:
	*I(p.Add(a, v(u(c))+52)) = nr + -1
	*I(p.Add(a, v(u(c))+4)) = hF + A2
	O = A3
	goto aI
oS:
	*I(p.Add(a, v(u(c))+52)) = Bw + -1
	*I(p.Add(a, v(u(c))+4)) = nM + 2048
	O = Bx
	goto aI
hT:
	Vj = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = Vj + A5
	bS = *I(p.Add(a, v(u(c))+144))
	dX = *I(p.Add(a, v(u(c))+20))
	Vk = i(*B(p.Add(a, base.MemoryEA(m, v(u(dX)), 24, 1))))
	if Vk != 1 {
		ah = bS
		Bi = dX
		goto fb
	}
	A7 = *I(p.Add(a, base.MemoryEA(m, v(u(dX)), 32, 4)))
	A8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(A7+bS&4095)), 0, 1))))
	if -1 < A8 {
		goto S
	}
	fu = *I(p.Add(a, v(u(c))+44))
	Vl = i(*B(p.Add(a, base.MemoryEA(m, v(u(A7+fu&4095)), 0, 1))))
	if Vl&64 == 0 {
		goto S
	}
	A9 = *I(p.Add(a, v(u(dX))+28))
	nt = *I(p.Add(a, base.MemoryEA(m, v(u(A9)), 0, 4)))
	nu = *I(p.Add(a, base.MemoryEA(m, v(u(A9)), 4, 4)))
	if nt == nu {
		goto S
	}
	Vm = base.I32_div_s(nu-nt, i(84))
	nv = nt
	nw = Vm
oT:
	nx = i(u(nw) >> 1)
	Ba = 84
	Bb = nv + nx*Ba
	ny = *I(p.Add(a, base.MemoryEA(m, v(u(Bb)), 0, 4)))
	Vn = base.B2i32(u(ny) < u(bS))
	if u(ny) < u(bS) {
		goto oU
	}
	dY = nv
oV:
	if u(ny) < u(bS) {
		goto oW
	}
	nz = nx
oX:
	if nz != 0 {
		nv = dY
		nw = nz
		goto oT
	}
	if dY == nu {
		goto S
	}
	Vo = *I(p.Add(a, base.MemoryEA(m, v(u(dY)), 0, 4)))
	if Vo != bS {
		goto S
	}
	nA = *I(p.Add(a, base.MemoryEA(m, v(u(dY)), 16, 4)))
	nB = *I(p.Add(a, base.MemoryEA(m, v(u(dY)), 20, 4)))
	if nA == nB {
		goto S
	}
	Vp = base.I32_div_s(nB-nA, i(84))
	nC = Vp
	nD = nA
oY:
	nE = i(u(nC) >> 1)
	Bc = 84
	Bd = nD + nE*Bc
	nF = *I(p.Add(a, base.MemoryEA(m, v(u(Bd)), 0, 4)))
	Vq = base.B2i32(u(nF) < u(fu))
	if u(nF) < u(fu) {
		goto oZ
	}
	c2 = nD
o0:
	if u(nF) < u(fu) {
		goto o1
	}
	nG = nE
o2:
	if nG != 0 {
		nC = nG
		nD = c2
		goto oY
	}
	if c2 == nB {
		goto S
	}
	Vr = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 0, 4)))
	if Vr != fu {
		goto S
	}
	Be = *I(p.Add(a, u(c)))
	Vs = *I(p.Add(a, u(dX)))
	if Vs != 2 {
		goto o3
	}
	*I(p.Add(a, v(u(c))+52)) = 7
	Bf = c2 + Be<<1 + 34
o4:
	*I(p.Add(a, v(u(c))+44)) = 0
	*I(p.Add(a, v(u(c))+8)) = 3
	*I(p.Add(a, v(u(c))+4)) = Bf
	Vt = i(*H(p.Add(a, base.MemoryEA(m, v(u(c2+Be<<1)), 28, 2))))
	O = Vt
	goto aI
fb:
	Vx = *I(p.Add(a, base.MemoryEA(m, v(u(Bi)), 20, 4)))
	Bj = *I(p.Add(a, base.MemoryEA(m, v(u(Vx+i(u(ah)>>6)&67108860)), 0, 4)))
	if Bj != 0 {
		goto o5
	}
	if u(ah+-55216) < 4294956112 {
		goto o6
	}
	Bk = ah + 21504
	Bl = Bk & 65535
	Bm = base.I32_div_u_s(Bl, i(588))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = Bm | 4352
	nI = base.I32_rem_u_s(Bl, i(28))
	if nI != 0 {
		goto o7
	}
	Bn = 0
o8:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = Bn
	Vy = base.I32_div_u_s((Bk-Bm*588)&65535, i(28))
	*I(p.Add(a, v(u(c))+152)) = Vy + 4449
	if nI != 0 {
		goto o9
	}
	hG = 2
pa:
	Vz = *I(p.Add(a, v(u(c))+20))
	VA = *I(p.Add(a, base.MemoryEA(m, v(u(Vz)), 20, 4)))
	nJ = c + 148
	fv = c + 28
	Bo = hG
pb:
	Bp = *I(p.Add(a, base.MemoryEA(m, v(u(nJ)), 0, 4)))
	Bq = 6
	VB = *I(p.Add(a, base.MemoryEA(m, v(u(VA+i(u(Bp)>>(uint(Bq)%32))&67108860)), 0, 4)))
	nK = VB + Bp&255<<1
	VC = i(*H(p.Add(a, base.MemoryEA(m, v(u(nK)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fv+-4)), 0, 2))) = h(VC)
	VD = i(*H(p.Add(a, base.MemoryEA(m, v(u(nK)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fv+-2)), 0, 2))) = h(VD)
	VE = i(*H(p.Add(a, base.MemoryEA(m, v(u(nK)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fv)), 0, 2))) = h(VE)
	Br = Bo + -1
	if Br != 0 {
		nJ = nJ + 4
		fv = fv + Bq
		Bo = Br
		goto pb
	}
	*H(p.Add(a, v(u(c))+42)) = h(hG)
	Bt = hG + -1
pc:
	*I(p.Add(a, v(u(c))+52)) = Bt
	*I(p.Add(a, v(u(c))+8)) = 3
	VJ = *I(p.Add(a, u(c)))
	Bu = VJ << 1
	*I(p.Add(a, v(u(c))+4)) = c + 30 + Bu
	VK = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+24+Bu)), 0, 2))))
	O = VK
	goto aI
S:
	if A8&1 == 0 {
		nH = bS
		Bh = dX
		goto pd
	}
	Bg = Fn65415(m, c, bS, c+148)
	a = m.M
	Vu = m.ExcPending
	if Vu != 0 {
		goto a
	}
	if Bg != 0 {
		goto oR
	}
	Vv = *I(p.Add(a, v(u(c))+20))
	Vw = *I(p.Add(a, v(u(c))+144))
	nH = Vw
	Bh = Vv
pd:
	*I(p.Add(a, v(u(c))+44)) = nH
	ah = nH
	Bi = Bh
	goto fb
oU:
	dY = Bb + Ba
	goto oV
oW:
	nz = nw + (nx ^ -1)
	goto oX
oZ:
	c2 = Bd + Bc
	goto o0
o1:
	nG = nC + (nE ^ -1)
	goto o2
o3:
	Bf = c2 + 30
	goto o4
o5:
	*I(p.Add(a, v(u(c))+8)) = 768
	Bv = Bj + ah<<1&510
	Bw = i(*H(p.Add(a, base.MemoryEA(m, v(u(Bv)), 0, 2))))
	*I(p.Add(a, v(u(c))+52)) = Bw
	VL = *I(p.Add(a, u(c)))
	nM = Bv + VL<<9
	*I(p.Add(a, v(u(c))+4)) = nM + 512
	Bx = i(*H(p.Add(a, base.MemoryEA(m, v(u(nM)), 512, 2))))
	if Bx == 0 {
		goto dE
	}
	goto oS
o6:
	if 6911 < u(ah+-94208) {
		goto pe
	}
	VF = ah + 4096 | 32768
	*H(p.Add(a, v(u(c))+30)) = h(VF)
	fw = 64256
cz:
	VH = *I(p.Add(a, v(u(c))+48))
	VI = *I(p.Add(a, base.MemoryEA(m, v(u(VH)), 32, 4)))
	if VI != 15995908 {
		Bs = fw
		goto pf
	}
	hH = fw & 65535
	switch hH + -64384 {
	case 0:
		goto pg
	case 1, 2, 3:
		goto ph
	case 4:
		goto pi
	case 5:
		goto pj
	default:
	}
	switch hH + -64320 {
	case 0:
		goto pk
	case 1:
		goto pl
	default:
	}
	if hH == 64256 {
		c3 = 63009
		goto aW
	}
ph:
	c3 = hH + -1438
aW:
	Bs = c3 & 65535
pf:
	*I(p.Add(a, v(u(c))+32)) = 0
	*I(p.Add(a, v(u(c))+26)) = 131104
	*H(p.Add(a, v(u(c))+24)) = h(Bs)
	Bt = 1
	goto pc
o7:
	Bn = nI + 4519
	goto o8
o9:
	hG = 3
	goto pa
pe:
	VG = ah | 32768
	*H(p.Add(a, v(u(c))+30)) = h(VG)
	nL = i(u(ah) >> 15)
	if u(ah+-178208) < 5762 {
		goto bV
	}
	if u(ah+-177984) < 222 {
		goto bV
	}
	if u(ah+-173824) < 4149 {
		goto bV
	}
	if u(ah+-13312) < 6582 {
		goto bV
	}
	if 42710 < u(ah+-131072) {
		goto pm
	}
bV:
	fw = nL | 64384
	goto cz
pm:
	if u(ah+-19968) < 20950 {
		goto pn
	}
	if 27 < u(ah+-64014) {
		goto po
	}
pn:
	fw = nL | 64320
	goto cz
po:
	fw = nL + 64448
	goto cz
pj:
	c3 = 48579
	goto aW
pi:
	c3 = 48578
	goto aW
pg:
	c3 = 48577
	goto aW
pl:
	c3 = 48576
	goto aW
pk:
	c3 = 48575
	goto aW
pp:
	bT = O
	goto aj
dG:
	BF = BA + -1
	if BF != 0 {
		fx = fx + 8
		BA = BF
		goto hU
	}
	goto pp
dH:
	bT = O - BB + BC
	goto aj
dI:
	a8 = aM | 768
	goto ai
dK:
	if u(BH) <= u(cZ) {
		goto of
	}
	if l5 == 0 {
		eB = c
		goto aG
	}
pq:
	BI = *I(p.Add(a, v(u(c))+124))
	if BI == 0 {
		goto fc
	}
	V2 = *I(p.Add(a, v(u(c))+80))
	BJ = V2 << 1
	V3 = *I(p.Add(a, v(u(c))+76))
	hL = V3
	nP = BI
pr:
	BK = i(*H(p.Add(a, base.MemoryEA(m, v(u(hL)), 0, 2))))
	if BK != 0 {
		goto ps
	}
	BL = hL + BJ
	nQ = nP + -1
	if nQ != 0 {
		hL = BL
		nP = nQ
		goto pr
	}
	*I(p.Add(a, v(u(c))+124)) = nQ
	*I(p.Add(a, v(u(c))+76)) = BL
fc:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 0
	V4 = *I(p.Add(a, v(u(c))+136))
	V5 = *I(p.Add(a, v(u(c))+84))
	V6 = *I(p.Add(a, v(u(c))+88))
	V7 = *I(p.Add(a, v(u(c))+132))
	BM = m.T0[V7].(func(*base.Module, i, i, i, i) i)(m, V4, c+144, V5, V6)
	a = m.M
	V8 = m.ExcPending
	if V8 != 0 {
		goto a
	}
	if 0 < BM {
		goto pt
	}
	V9 = *I(p.Add(a, v(u(c))+72))
	BN = V9 + 1
	*I(p.Add(a, v(u(c))+72)) = BN
	if 2 < u(BN) {
		P = -1
		goto aX
	}
	Wa = *I(p.Add(a, v(u(c))+128))
	*I(p.Add(a, v(u(c))+84)) = Wa
	P = 0
aX:
	if P < 1 {
		goto fd
	}
	WF = *I(p.Add(a, v(u(c))+120))
	ob = *I(p.Add(a, base.MemoryEA(m, v(u(WF)), 32, 4)))
	if ob == 0 {
		goto fd
	}
	WG = *I(p.Add(a, base.MemoryEA(m, v(u(ob)), 0, 4)))
	if WG == 0 {
		aN = P
		goto fe
	}
	WH = *I(p.Add(a, v(u(c))+72))
	if WH != 0 {
		aN = P
		goto fe
	}
	bV = c + 72
	WI = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 48, 4)))
	Cg = *I(p.Add(a, base.MemoryEA(m, v(u(WI)), 32, 4)))
	if Cg == 15995908 {
		bW = P
		goto aB
	}
	if u(P) < 7239 {
		bW = P
		goto aB
	}
	hO = *I(p.Add(a, base.MemoryEA(m, v(u(Cg)), 0, 4)))
	WJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(hO)), 84, 2))))
	if u(WJ) < u(P) {
		bW = P
		goto aB
	}
	Ch = *I(p.Add(a, v(u(hO))+80))
	if Ch < 1 {
		bW = P
		goto aB
	}
	fB = hO + 20
	Ci = Ch
pu:
	Cj = i(*H(p.Add(a, base.MemoryEA(m, v(u(fB+-4)), 0, 2))))
	if u(P) < u(Cj) {
		goto ff
	}
	WK = i(*H(p.Add(a, base.MemoryEA(m, v(u(fB+-2)), 0, 2))))
	if u(WK) < u(P) {
		goto ff
	}
	Ck = i(*H(p.Add(a, base.MemoryEA(m, v(u(fB)), 0, 2))))
	if hO != 15995968 {
		goto fg
	}
	if Ck&65535 != 0 {
		goto fg
	}
	WL = i(*B(p.Add(a, base.MemoryEA(m, v(u(bV)), 68, 1))))
	Cl = (WL ^ -1) & 1
	*B(p.Add(a, v(u(bV))+68)) = b(Cl)
	if Cl != 0 {
		bW = P
		goto aB
	}
	WM = *I(p.Add(a, v(u(bV))+52))
	Cm = 1
	*I(p.Add(a, v(u(bV))+52)) = WM + Cm
	WN = *I(p.Add(a, v(u(bV))+4))
	WO = *I(p.Add(a, v(u(bV))+8))
	*I(p.Add(a, v(u(bV))+4)) = WN - WO<<(uint(Cm)%32)
	bW = 64390
aB:
	aN = bW & 65535
fe:
	WP = *I(p.Add(a, base.MemoryEA(m, v(u(ob)), 8, 4)))
	if WP == 0 {
		c6 = aN
		goto aY
	}
	WQ = *I(p.Add(a, v(u(c))+120))
	WR = *I(p.Add(a, base.MemoryEA(m, v(u(WQ)), 32, 4)))
	WS = *I(p.Add(a, base.MemoryEA(m, v(u(WR)), 8, 4)))
	if WS != 1 {
		c6 = aN
		goto aY
	}
	if 31 < u(aN) {
		c6 = aN
		goto aY
	}
	WT = *I(p.Add(a, v(u(c))+72))
	if WT != 2 {
		c6 = aN
		goto aY
	}
	if 29 < u(aN&65535) {
		goto fh
	}
	if i(1)<<(uint(aN)%32)&537288448 == 0 {
		goto fh
	}
	c6 = aN | 256
aY:
	WU = *I(p.Add(a, v(u(c))+72))
	if WU == cZ {
		goto pq
	}
	Co = c6
	Cp = hK
	goto hW
dJ:
	BG = *I(p.Add(a, u(c)))
	if hJ == BG {
		oc = ar
		od = a8
		goto dL
	}
	BH = BG
	hK = a8
	goto dK
ps:
	*I(p.Add(a, v(u(c))+124)) = nP + -1
	*I(p.Add(a, v(u(c))+76)) = hL + BJ
	P = BK
	goto aX
pv:
	WE = i(*H(p.Add(a, base.MemoryEA(m, v(u(BX)), 0, 2))))
	P = WE
	goto aX
pw:
	*I(p.Add(a, v(u(c))+124)) = Ce + -1
	*I(p.Add(a, v(u(c))+76)) = oa + 2048
	P = Cf
	goto aX
pt:
	Wb = *I(p.Add(a, v(u(c))+84))
	*I(p.Add(a, v(u(c))+84)) = Wb + BM
	bU = *I(p.Add(a, v(u(c))+144))
	dZ = *I(p.Add(a, v(u(c))+92))
	Wc = i(*B(p.Add(a, base.MemoryEA(m, v(u(dZ)), 24, 1))))
	if Wc != 1 {
		ai = bU
		BZ = dZ
		goto fi
	}
	BO = *I(p.Add(a, base.MemoryEA(m, v(u(dZ)), 32, 4)))
	BP = i(*S(p.Add(a, base.MemoryEA(m, v(u(BO+bU&4095)), 0, 1))))
	if -1 < BP {
		goto T
	}
	fy = *I(p.Add(a, v(u(c))+116))
	Wd = i(*B(p.Add(a, base.MemoryEA(m, v(u(BO+fy&4095)), 0, 1))))
	if Wd&64 == 0 {
		goto T
	}
	BQ = *I(p.Add(a, v(u(dZ))+28))
	nR = *I(p.Add(a, base.MemoryEA(m, v(u(BQ)), 0, 4)))
	nS = *I(p.Add(a, base.MemoryEA(m, v(u(BQ)), 4, 4)))
	if nR == nS {
		goto T
	}
	We = base.I32_div_s(nS-nR, i(84))
	nT = We
	nU = nR
px:
	nV = i(u(nT) >> 1)
	BR = 84
	BS = nU + nV*BR
	nW = *I(p.Add(a, base.MemoryEA(m, v(u(BS)), 0, 4)))
	Wf = base.B2i32(u(nW) < u(bU))
	if u(nW) < u(bU) {
		goto py
	}
	d0 = nU
pz:
	if u(nW) < u(bU) {
		goto pA
	}
	nX = nV
pB:
	if nX != 0 {
		nT = nX
		nU = d0
		goto px
	}
	if d0 == nS {
		goto T
	}
	Wg = *I(p.Add(a, base.MemoryEA(m, v(u(d0)), 0, 4)))
	if Wg != bU {
		goto T
	}
	nY = *I(p.Add(a, base.MemoryEA(m, v(u(d0)), 16, 4)))
	nZ = *I(p.Add(a, base.MemoryEA(m, v(u(d0)), 20, 4)))
	if nY == nZ {
		goto T
	}
	Wh = base.I32_div_s(nZ-nY, i(84))
	n0 = nY
	n1 = Wh
pC:
	n2 = i(u(n1) >> 1)
	BT = 84
	BU = n0 + n2*BT
	n3 = *I(p.Add(a, base.MemoryEA(m, v(u(BU)), 0, 4)))
	Wi = base.B2i32(u(n3) < u(fy))
	if u(n3) < u(fy) {
		goto pD
	}
	c4 = n0
pE:
	if u(n3) < u(fy) {
		goto pF
	}
	n4 = n2
pG:
	if n4 != 0 {
		n0 = c4
		n1 = n4
		goto pC
	}
	if c4 == nZ {
		goto T
	}
	Wj = *I(p.Add(a, base.MemoryEA(m, v(u(c4)), 0, 4)))
	if Wj != fy {
		goto T
	}
	BV = *I(p.Add(a, v(u(c))+72))
	Wk = *I(p.Add(a, u(dZ)))
	if Wk != 2 {
		goto pH
	}
	*I(p.Add(a, v(u(c))+124)) = 7
	BW = c4 + BV<<1 + 34
pI:
	*I(p.Add(a, v(u(c))+116)) = 0
	*I(p.Add(a, v(u(c))+80)) = 3
	*I(p.Add(a, v(u(c))+76)) = BW
	Wl = i(*H(p.Add(a, base.MemoryEA(m, v(u(c4+BV<<1)), 28, 2))))
	P = Wl
	goto aX
fi:
	Wp = *I(p.Add(a, base.MemoryEA(m, v(u(BZ)), 20, 4)))
	B0 = *I(p.Add(a, base.MemoryEA(m, v(u(Wp+i(u(ai)>>6)&67108860)), 0, 4)))
	if B0 != 0 {
		goto pJ
	}
	if u(ai+-55216) < 4294956112 {
		goto pK
	}
	B1 = ai + 21504
	B2 = B1 & 65535
	B3 = base.I32_div_u_s(B2, i(588))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = B3 | 4352
	n6 = base.I32_rem_u_s(B2, i(28))
	if n6 != 0 {
		goto pL
	}
	B4 = 0
pM:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = B4
	Wq = base.I32_div_u_s((B1-B3*588)&65535, i(28))
	*I(p.Add(a, v(u(c))+152)) = Wq + 4449
	B5 = c + 72
	if n6 != 0 {
		goto pN
	}
	hM = 2
pO:
	Wr = *I(p.Add(a, base.MemoryEA(m, v(u(B5)), 20, 4)))
	Ws = *I(p.Add(a, base.MemoryEA(m, v(u(Wr)), 20, 4)))
	n7 = c + 148
	fz = c + 100
	B6 = hM
pP:
	B7 = *I(p.Add(a, base.MemoryEA(m, v(u(n7)), 0, 4)))
	B8 = 6
	Wt = *I(p.Add(a, base.MemoryEA(m, v(u(Ws+i(u(B7)>>(uint(B8)%32))&67108860)), 0, 4)))
	n8 = Wt + B7&255<<1
	Wu = i(*H(p.Add(a, base.MemoryEA(m, v(u(n8)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fz+-4)), 0, 2))) = h(Wu)
	Wv = i(*H(p.Add(a, base.MemoryEA(m, v(u(n8)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fz+-2)), 0, 2))) = h(Wv)
	Ww = i(*H(p.Add(a, base.MemoryEA(m, v(u(n8)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fz)), 0, 2))) = h(Ww)
	B9 = B6 + -1
	if B9 != 0 {
		n7 = n7 + 4
		fz = fz + B8
		B6 = B9
		goto pP
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(B5)), 42, 2))) = h(hM)
	Cb = hM + -1
pQ:
	*I(p.Add(a, v(u(c))+124)) = Cb
	*I(p.Add(a, v(u(c))+80)) = 3
	WB = *I(p.Add(a, v(u(c))+72))
	Cc = WB << 1
	*I(p.Add(a, v(u(c))+76)) = Aj + Cc
	WC = i(*H(p.Add(a, base.MemoryEA(m, v(u(Ak+Cc)), 0, 2))))
	P = WC
	goto aX
T:
	if BP&1 == 0 {
		n5 = bU
		BY = dZ
		goto pR
	}
	BX = Fn65415(m, c+72, bU, c+148)
	a = m.M
	Wm = m.ExcPending
	if Wm != 0 {
		goto a
	}
	if BX != 0 {
		goto pv
	}
	Wn = *I(p.Add(a, v(u(c))+92))
	Wo = *I(p.Add(a, v(u(c))+144))
	n5 = Wo
	BY = Wn
pR:
	*I(p.Add(a, v(u(c))+116)) = n5
	ai = n5
	BZ = BY
	goto fi
py:
	d0 = BS + BR
	goto pz
pA:
	nX = nT + (nV ^ -1)
	goto pB
pD:
	c4 = BU + BT
	goto pE
pF:
	n4 = n1 + (n2 ^ -1)
	goto pG
pH:
	BW = c4 + 30
	goto pI
pJ:
	*I(p.Add(a, v(u(c))+80)) = 768
	Cd = B0 + ai<<1&510
	Ce = i(*H(p.Add(a, base.MemoryEA(m, v(u(Cd)), 0, 2))))
	*I(p.Add(a, v(u(c))+124)) = Ce
	WD = *I(p.Add(a, v(u(c))+72))
	oa = Cd + WD<<9
	*I(p.Add(a, v(u(c))+76)) = oa + 512
	Cf = i(*H(p.Add(a, base.MemoryEA(m, v(u(oa)), 512, 2))))
	if Cf == 0 {
		goto fc
	}
	goto pw
pK:
	if 6911 < u(ai+-94208) {
		goto pS
	}
	Wx = ai + 4096 | 32768
	*H(p.Add(a, v(u(c))+102)) = h(Wx)
	fA = 64256
cA:
	Wz = *I(p.Add(a, v(u(c))+120))
	WA = *I(p.Add(a, base.MemoryEA(m, v(u(Wz)), 32, 4)))
	if WA != 15995908 {
		Ca = fA
		goto pT
	}
	hN = fA & 65535
	switch hN + -64384 {
	case 0:
		goto pU
	case 1, 2, 3:
		goto pV
	case 4:
		goto pW
	case 5:
		goto pX
	default:
	}
	switch hN + -64320 {
	case 0:
		goto pY
	case 1:
		goto pZ
	default:
	}
	if hN == 64256 {
		c5 = 63009
		goto aZ
	}
pV:
	c5 = hN + -1438
aZ:
	Ca = c5 & 65535
pT:
	*I(p.Add(a, v(u(c))+104)) = 0
	*I(p.Add(a, v(u(c))+98)) = 131104
	*H(p.Add(a, v(u(c))+96)) = h(Ca)
	Cb = 1
	goto pQ
pL:
	B4 = n6 + 4519
	goto pM
pN:
	hM = 3
	goto pO
pS:
	Wy = ai | 32768
	*H(p.Add(a, v(u(c))+102)) = h(Wy)
	n9 = i(u(ai) >> 15)
	if u(ai+-178208) < 5762 {
		goto bW
	}
	if u(ai+-177984) < 222 {
		goto bW
	}
	if u(ai+-173824) < 4149 {
		goto bW
	}
	if u(ai+-13312) < 6582 {
		goto bW
	}
	if 42710 < u(ai+-131072) {
		goto p0
	}
bW:
	fA = n9 | 64384
	goto cA
p0:
	if u(ai+-19968) < 20950 {
		goto p1
	}
	if 27 < u(ai+-64014) {
		goto p2
	}
p1:
	fA = n9 | 64320
	goto cA
p2:
	fA = n9 + 64448
	goto cA
pX:
	c5 = 48579
	goto aZ
pW:
	c5 = 48578
	goto aZ
pU:
	c5 = 48577
	goto aZ
pZ:
	c5 = 48576
	goto aZ
pY:
	c5 = 48575
	goto aZ
fh:
	c6 = aN | 768
	goto aY
fd:
	if 0 <= P {
		c6 = P
		goto aY
	}
	oc = -1
	od = hK
	goto dL
p3:
	bW = P
	goto aB
ff:
	Cn = Ci + -1
	if Cn != 0 {
		fB = fB + 8
		Ci = Cn
		goto pu
	}
	goto p3
fg:
	bW = P - Cj + Ck
	goto aB
og:
	Cr = ar - hK
	goto oh
p4:
	if u(d1) < u(hX) {
		goto p5
	}
	EG = as - hY
p6:
	X = EG
	Y = c
	goto b
p7:
	Xx = i(*H(p.Add(a, base.MemoryEA(m, v(u(CN)), 0, 2))))
	Q = Xx
	goto aM
j6:
	*I(p.Add(a, v(u(c))+124)) = of + -1
	*I(p.Add(a, v(u(c))+76)) = hP + Cy
	Q = Cz
	goto aM
p8:
	*I(p.Add(a, v(u(c))+124)) = C4 + -1
	*I(p.Add(a, v(u(c))+76)) = oA + 2048
	Q = C5
	goto aM
j7:
	W4 = *I(p.Add(a, v(u(c))+84))
	*I(p.Add(a, v(u(c))+84)) = W4 + CB
	bX = *I(p.Add(a, v(u(c))+144))
	d2 = *I(p.Add(a, v(u(c))+92))
	W5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d2)), 24, 1))))
	if W5 != 1 {
		aj = bX
		CP = d2
		goto fj
	}
	CE = *I(p.Add(a, base.MemoryEA(m, v(u(d2)), 32, 4)))
	CF = i(*S(p.Add(a, base.MemoryEA(m, v(u(CE+bX&4095)), 0, 1))))
	if -1 < CF {
		goto U
	}
	fC = *I(p.Add(a, v(u(c))+116))
	W6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(CE+fC&4095)), 0, 1))))
	if W6&64 == 0 {
		goto U
	}
	CG = *I(p.Add(a, v(u(d2))+28))
	oh = *I(p.Add(a, base.MemoryEA(m, v(u(CG)), 0, 4)))
	oi = *I(p.Add(a, base.MemoryEA(m, v(u(CG)), 4, 4)))
	if oh == oi {
		goto U
	}
	W7 = base.I32_div_s(oi-oh, i(84))
	oj = W7
	ok = oh
p9:
	ol = i(u(oj) >> 1)
	CH = 84
	CI = ok + ol*CH
	om = *I(p.Add(a, base.MemoryEA(m, v(u(CI)), 0, 4)))
	W8 = base.B2i32(u(om) < u(bX))
	if u(om) < u(bX) {
		goto qa
	}
	d3 = ok
qb:
	if u(om) < u(bX) {
		goto qc
	}
	on = ol
qd:
	if on != 0 {
		oj = on
		ok = d3
		goto p9
	}
	if d3 == oi {
		goto U
	}
	W9 = *I(p.Add(a, base.MemoryEA(m, v(u(d3)), 0, 4)))
	if W9 != bX {
		goto U
	}
	oo = *I(p.Add(a, base.MemoryEA(m, v(u(d3)), 16, 4)))
	op = *I(p.Add(a, base.MemoryEA(m, v(u(d3)), 20, 4)))
	if oo == op {
		goto U
	}
	Xa = base.I32_div_s(op-oo, i(84))
	oq = oo
	or = Xa
qe:
	os = i(u(or) >> 1)
	CJ = 84
	CK = oq + os*CJ
	ot = *I(p.Add(a, base.MemoryEA(m, v(u(CK)), 0, 4)))
	Xb = base.B2i32(u(ot) < u(fC))
	if u(ot) < u(fC) {
		goto qf
	}
	c8 = oq
qg:
	if u(ot) < u(fC) {
		goto qh
	}
	ou = os
qi:
	if ou != 0 {
		oq = c8
		or = ou
		goto qe
	}
	if c8 == op {
		goto U
	}
	Xc = *I(p.Add(a, base.MemoryEA(m, v(u(c8)), 0, 4)))
	if Xc != fC {
		goto U
	}
	CL = *I(p.Add(a, v(u(c))+72))
	Xd = *I(p.Add(a, u(d2)))
	if Xd != 2 {
		goto qj
	}
	*I(p.Add(a, v(u(c))+124)) = 7
	CM = c8 + CL<<1 + 34
qk:
	*I(p.Add(a, v(u(c))+116)) = 0
	*I(p.Add(a, v(u(c))+80)) = 3
	*I(p.Add(a, v(u(c))+76)) = CM
	Xe = i(*H(p.Add(a, base.MemoryEA(m, v(u(c8+CL<<1)), 28, 2))))
	Q = Xe
	goto aM
fj:
	Xi = *I(p.Add(a, base.MemoryEA(m, v(u(CP)), 20, 4)))
	CQ = *I(p.Add(a, base.MemoryEA(m, v(u(Xi+i(u(aj)>>6)&67108860)), 0, 4)))
	if CQ != 0 {
		goto ql
	}
	if u(aj+-55216) < 4294956112 {
		goto qm
	}
	CR = aj + 21504
	CS = CR & 65535
	CT = base.I32_div_u_s(CS, i(588))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = CT | 4352
	ow = base.I32_rem_u_s(CS, i(28))
	if ow != 0 {
		goto qn
	}
	CU = 0
qo:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = CU
	Xj = base.I32_div_u_s((CR-CT*588)&65535, i(28))
	*I(p.Add(a, v(u(c))+152)) = Xj + 4449
	CV = c + 72
	if ow != 0 {
		goto qp
	}
	hQ = 2
qq:
	Xk = *I(p.Add(a, base.MemoryEA(m, v(u(CV)), 20, 4)))
	Xl = *I(p.Add(a, base.MemoryEA(m, v(u(Xk)), 20, 4)))
	ox = c + 148
	fD = c + 100
	CW = hQ
qr:
	CX = *I(p.Add(a, base.MemoryEA(m, v(u(ox)), 0, 4)))
	CY = 6
	Xm = *I(p.Add(a, base.MemoryEA(m, v(u(Xl+i(u(CX)>>(uint(CY)%32))&67108860)), 0, 4)))
	oy = Xm + CX&255<<1
	Xn = i(*H(p.Add(a, base.MemoryEA(m, v(u(oy)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fD+-4)), 0, 2))) = h(Xn)
	Xo = i(*H(p.Add(a, base.MemoryEA(m, v(u(oy)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fD+-2)), 0, 2))) = h(Xo)
	Xp = i(*H(p.Add(a, base.MemoryEA(m, v(u(oy)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fD)), 0, 2))) = h(Xp)
	CZ = CW + -1
	if CZ != 0 {
		ox = ox + 4
		fD = fD + CY
		CW = CZ
		goto qr
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(CV)), 42, 2))) = h(hQ)
	C1 = hQ + -1
qs:
	*I(p.Add(a, v(u(c))+124)) = C1
	*I(p.Add(a, v(u(c))+80)) = 3
	Xu = *I(p.Add(a, v(u(c))+72))
	C2 = Xu << 1
	*I(p.Add(a, v(u(c))+76)) = Cu + C2
	Xv = i(*H(p.Add(a, base.MemoryEA(m, v(u(Cv+C2)), 0, 2))))
	Q = Xv
	goto aM
U:
	if CF&1 == 0 {
		ov = bX
		CO = d2
		goto qt
	}
	CN = Fn65415(m, c+72, bX, c+148)
	a = m.M
	Xf = m.ExcPending
	if Xf != 0 {
		goto a
	}
	if CN != 0 {
		goto p7
	}
	Xg = *I(p.Add(a, v(u(c))+92))
	Xh = *I(p.Add(a, v(u(c))+144))
	ov = Xh
	CO = Xg
qt:
	*I(p.Add(a, v(u(c))+116)) = ov
	aj = ov
	CP = CO
	goto fj
qa:
	d3 = CI + CH
	goto qb
qc:
	on = oj + (ol ^ -1)
	goto qd
qf:
	c8 = CK + CJ
	goto qg
qh:
	ou = or + (os ^ -1)
	goto qi
qj:
	CM = c8 + 30
	goto qk
ql:
	*I(p.Add(a, v(u(c))+80)) = 768
	C3 = CQ + aj<<1&510
	C4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(C3)), 0, 2))))
	*I(p.Add(a, v(u(c))+124)) = C4
	Xw = *I(p.Add(a, v(u(c))+72))
	oA = C3 + Xw<<9
	*I(p.Add(a, v(u(c))+76)) = oA + 512
	C5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(oA)), 512, 2))))
	if C5 == 0 {
		goto d5
	}
	goto p8
qm:
	if 6911 < u(aj+-94208) {
		goto qu
	}
	Xq = aj + 4096 | 32768
	*H(p.Add(a, v(u(c))+102)) = h(Xq)
	fE = 64256
cB:
	Xs = *I(p.Add(a, v(u(c))+120))
	Xt = *I(p.Add(a, base.MemoryEA(m, v(u(Xs)), 32, 4)))
	if Xt != 15995908 {
		C0 = fE
		goto qv
	}
	hR = fE & 65535
	switch hR + -64384 {
	case 0:
		goto qw
	case 1, 2, 3:
		goto qx
	case 4:
		goto qy
	case 5:
		goto qz
	default:
	}
	switch hR + -64320 {
	case 0:
		goto qA
	case 1:
		goto qB
	default:
	}
	if hR == 64256 {
		c9 = 63009
		goto a0
	}
qx:
	c9 = hR + -1438
a0:
	C0 = c9 & 65535
qv:
	*I(p.Add(a, v(u(c))+104)) = 0
	*I(p.Add(a, v(u(c))+98)) = 131104
	*H(p.Add(a, v(u(c))+96)) = h(C0)
	C1 = 1
	goto qs
qn:
	CU = ow + 4519
	goto qo
qp:
	hQ = 3
	goto qq
qu:
	Xr = aj | 32768
	*H(p.Add(a, v(u(c))+102)) = h(Xr)
	oz = i(u(aj) >> 15)
	if u(aj+-178208) < 5762 {
		goto bX
	}
	if u(aj+-177984) < 222 {
		goto bX
	}
	if u(aj+-173824) < 4149 {
		goto bX
	}
	if u(aj+-13312) < 6582 {
		goto bX
	}
	if 42710 < u(aj+-131072) {
		goto qC
	}
bX:
	fE = oz | 64384
	goto cB
qC:
	if u(aj+-19968) < 20950 {
		goto qD
	}
	if 27 < u(aj+-64014) {
		goto qE
	}
qD:
	fE = oz | 64320
	goto cB
qE:
	fE = oz + 64448
	goto cB
qz:
	c9 = 48579
	goto a0
qy:
	c9 = 48578
	goto a0
qw:
	c9 = 48577
	goto a0
qB:
	c9 = 48576
	goto a0
qA:
	c9 = 48575
	goto a0
qF:
	bZ = Q
	goto ao
d7:
	Dd = C8 + -1
	if Dd != 0 {
		fF = fF + 8
		C8 = Dd
		goto j8
	}
	goto qF
d8:
	bZ = Q - C9 + Da
	goto ao
d9:
	as = aO | 768
	goto an
qG:
	Yp = i(*H(p.Add(a, base.MemoryEA(m, v(u(Du)), 0, 2))))
	R = Yp
	goto aN
ka:
	*I(p.Add(a, v(u(c))+52)) = oC + -1
	*I(p.Add(a, v(u(c))+4)) = hT + Df
	R = Dg
	goto aN
qH:
	*I(p.Add(a, v(u(c))+52)) = DK + -1
	*I(p.Add(a, v(u(c))+4)) = oX + 2048
	R = DL
	goto aN
kb:
	XW = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = XW + Di
	b0 = *I(p.Add(a, v(u(c))+144))
	d4 = *I(p.Add(a, v(u(c))+20))
	XX = i(*B(p.Add(a, base.MemoryEA(m, v(u(d4)), 24, 1))))
	if XX != 1 {
		ak = b0
		Dw = d4
		goto fk
	}
	Dl = *I(p.Add(a, base.MemoryEA(m, v(u(d4)), 32, 4)))
	Dm = i(*S(p.Add(a, base.MemoryEA(m, v(u(Dl+b0&4095)), 0, 1))))
	if -1 < Dm {
		goto V
	}
	fG = *I(p.Add(a, v(u(c))+44))
	XY = i(*B(p.Add(a, base.MemoryEA(m, v(u(Dl+fG&4095)), 0, 1))))
	if XY&64 == 0 {
		goto V
	}
	Dn = *I(p.Add(a, v(u(d4))+28))
	oE = *I(p.Add(a, base.MemoryEA(m, v(u(Dn)), 0, 4)))
	oF = *I(p.Add(a, base.MemoryEA(m, v(u(Dn)), 4, 4)))
	if oE == oF {
		goto V
	}
	XZ = base.I32_div_s(oF-oE, i(84))
	oG = oE
	oH = XZ
qI:
	oI = i(u(oH) >> 1)
	Do = 84
	Dp = oG + oI*Do
	oJ = *I(p.Add(a, base.MemoryEA(m, v(u(Dp)), 0, 4)))
	X0 = base.B2i32(u(oJ) < u(b0))
	if u(oJ) < u(b0) {
		goto qJ
	}
	d5 = oG
qK:
	if u(oJ) < u(b0) {
		goto qL
	}
	oK = oI
qM:
	if oK != 0 {
		oG = d5
		oH = oK
		goto qI
	}
	if d5 == oF {
		goto V
	}
	X1 = *I(p.Add(a, base.MemoryEA(m, v(u(d5)), 0, 4)))
	if X1 != b0 {
		goto V
	}
	oL = *I(p.Add(a, base.MemoryEA(m, v(u(d5)), 16, 4)))
	oM = *I(p.Add(a, base.MemoryEA(m, v(u(d5)), 20, 4)))
	if oL == oM {
		goto V
	}
	X2 = base.I32_div_s(oM-oL, i(84))
	oN = X2
	oO = oL
qN:
	oP = i(u(oN) >> 1)
	Dq = 84
	Dr = oO + oP*Dq
	oQ = *I(p.Add(a, base.MemoryEA(m, v(u(Dr)), 0, 4)))
	X3 = base.B2i32(u(oQ) < u(fG))
	if u(oQ) < u(fG) {
		goto qO
	}
	da = oO
qP:
	if u(oQ) < u(fG) {
		goto qQ
	}
	oR = oP
qR:
	if oR != 0 {
		oN = oR
		oO = da
		goto qN
	}
	if da == oM {
		goto V
	}
	X4 = *I(p.Add(a, base.MemoryEA(m, v(u(da)), 0, 4)))
	if X4 != fG {
		goto V
	}
	Ds = *I(p.Add(a, u(c)))
	X5 = *I(p.Add(a, u(d4)))
	if X5 != 2 {
		goto qS
	}
	*I(p.Add(a, v(u(c))+52)) = 7
	Dt = da + Ds<<1 + 34
qT:
	*I(p.Add(a, v(u(c))+44)) = 0
	*I(p.Add(a, v(u(c))+8)) = 3
	*I(p.Add(a, v(u(c))+4)) = Dt
	X6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(da+Ds<<1)), 28, 2))))
	R = X6
	goto aN
fk:
	Ya = *I(p.Add(a, base.MemoryEA(m, v(u(Dw)), 20, 4)))
	Dx = *I(p.Add(a, base.MemoryEA(m, v(u(Ya+i(u(ak)>>6)&67108860)), 0, 4)))
	if Dx != 0 {
		goto qU
	}
	if u(ak+-55216) < 4294956112 {
		goto qV
	}
	Dy = ak + 21504
	Dz = Dy & 65535
	DA = base.I32_div_u_s(Dz, i(588))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = DA | 4352
	oT = base.I32_rem_u_s(Dz, i(28))
	if oT != 0 {
		goto qW
	}
	DB = 0
qX:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = DB
	Yb = base.I32_div_u_s((Dy-DA*588)&65535, i(28))
	*I(p.Add(a, v(u(c))+152)) = Yb + 4449
	if oT != 0 {
		goto qY
	}
	hU = 2
qZ:
	Yc = *I(p.Add(a, v(u(c))+20))
	Yd = *I(p.Add(a, base.MemoryEA(m, v(u(Yc)), 20, 4)))
	oU = c + 148
	fH = c + 28
	DC = hU
q0:
	DD = *I(p.Add(a, base.MemoryEA(m, v(u(oU)), 0, 4)))
	DE = 6
	Ye = *I(p.Add(a, base.MemoryEA(m, v(u(Yd+i(u(DD)>>(uint(DE)%32))&67108860)), 0, 4)))
	oV = Ye + DD&255<<1
	Yf = i(*H(p.Add(a, base.MemoryEA(m, v(u(oV)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fH+-4)), 0, 2))) = h(Yf)
	Yg = i(*H(p.Add(a, base.MemoryEA(m, v(u(oV)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fH+-2)), 0, 2))) = h(Yg)
	Yh = i(*H(p.Add(a, base.MemoryEA(m, v(u(oV)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fH)), 0, 2))) = h(Yh)
	DF = DC + -1
	if DF != 0 {
		oU = oU + 4
		fH = fH + DE
		DC = DF
		goto q0
	}
	*H(p.Add(a, v(u(c))+42)) = h(hU)
	DH = hU + -1
q1:
	*I(p.Add(a, v(u(c))+52)) = DH
	*I(p.Add(a, v(u(c))+8)) = 3
	Ym = *I(p.Add(a, u(c)))
	DI = Ym << 1
	*I(p.Add(a, v(u(c))+4)) = c + 30 + DI
	Yn = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+24+DI)), 0, 2))))
	R = Yn
	goto aN
V:
	if Dm&1 == 0 {
		oS = b0
		Dv = d4
		goto q2
	}
	Du = Fn65415(m, c, b0, c+148)
	a = m.M
	X7 = m.ExcPending
	if X7 != 0 {
		goto a
	}
	if Du != 0 {
		goto qG
	}
	X8 = *I(p.Add(a, v(u(c))+20))
	X9 = *I(p.Add(a, v(u(c))+144))
	oS = X9
	Dv = X8
q2:
	*I(p.Add(a, v(u(c))+44)) = oS
	ak = oS
	Dw = Dv
	goto fk
qJ:
	d5 = Dp + Do
	goto qK
qL:
	oK = oH + (oI ^ -1)
	goto qM
qO:
	da = Dr + Dq
	goto qP
qQ:
	oR = oN + (oP ^ -1)
	goto qR
qS:
	Dt = da + 30
	goto qT
qU:
	*I(p.Add(a, v(u(c))+8)) = 768
	DJ = Dx + ak<<1&510
	DK = i(*H(p.Add(a, base.MemoryEA(m, v(u(DJ)), 0, 2))))
	*I(p.Add(a, v(u(c))+52)) = DK
	Yo = *I(p.Add(a, u(c)))
	oX = DJ + Yo<<9
	*I(p.Add(a, v(u(c))+4)) = oX + 512
	DL = i(*H(p.Add(a, base.MemoryEA(m, v(u(oX)), 512, 2))))
	if DL == 0 {
		goto ea
	}
	goto qH
qV:
	if 6911 < u(ak+-94208) {
		goto q3
	}
	Yi = ak + 4096 | 32768
	*H(p.Add(a, v(u(c))+30)) = h(Yi)
	fI = 64256
cC:
	Yk = *I(p.Add(a, v(u(c))+48))
	Yl = *I(p.Add(a, base.MemoryEA(m, v(u(Yk)), 32, 4)))
	if Yl != 15995908 {
		DG = fI
		goto q4
	}
	hV = fI & 65535
	switch hV + -64384 {
	case 0:
		goto q5
	case 1, 2, 3:
		goto q6
	case 4:
		goto q7
	case 5:
		goto q8
	default:
	}
	switch hV + -64320 {
	case 0:
		goto q9
	case 1:
		goto ra
	default:
	}
	if hV == 64256 {
		db = 63009
		goto a1
	}
q6:
	db = hV + -1438
a1:
	DG = db & 65535
q4:
	*I(p.Add(a, v(u(c))+32)) = 0
	*I(p.Add(a, v(u(c))+26)) = 131104
	*H(p.Add(a, v(u(c))+24)) = h(DG)
	DH = 1
	goto q1
qW:
	DB = oT + 4519
	goto qX
qY:
	hU = 3
	goto qZ
q3:
	Yj = ak | 32768
	*H(p.Add(a, v(u(c))+30)) = h(Yj)
	oW = i(u(ak) >> 15)
	if u(ak+-178208) < 5762 {
		goto bY
	}
	if u(ak+-177984) < 222 {
		goto bY
	}
	if u(ak+-173824) < 4149 {
		goto bY
	}
	if u(ak+-13312) < 6582 {
		goto bY
	}
	if 42710 < u(ak+-131072) {
		goto rb
	}
bY:
	fI = oW | 64384
	goto cC
rb:
	if u(ak+-19968) < 20950 {
		goto rc
	}
	if 27 < u(ak+-64014) {
		goto rd
	}
rc:
	fI = oW | 64320
	goto cC
rd:
	fI = oW + 64448
	goto cC
q8:
	db = 48579
	goto a1
q7:
	db = 48578
	goto a1
q5:
	db = 48577
	goto a1
ra:
	db = 48576
	goto a1
q9:
	db = 48575
	goto a1
re:
	b1 = R
	goto aq
ec:
	DT = DO + -1
	if DT != 0 {
		fJ = fJ + 8
		DO = DT
		goto kc
	}
	goto re
ed:
	b1 = R - DP + DQ
	goto aq
ee:
	a9 = aP | 768
	goto ap
eg:
	if u(DV) <= u(d1) {
		goto p4
	}
	if l5 == 0 {
		eB = c
		goto aG
	}
rf:
	DW = *I(p.Add(a, v(u(c))+124))
	if DW == 0 {
		goto fl
	}
	YF = *I(p.Add(a, v(u(c))+80))
	DX = YF << 1
	YG = *I(p.Add(a, v(u(c))+76))
	hZ = YG
	o0 = DW
rg:
	DY = i(*H(p.Add(a, base.MemoryEA(m, v(u(hZ)), 0, 2))))
	if DY != 0 {
		goto rh
	}
	DZ = hZ + DX
	o1 = o0 + -1
	if o1 != 0 {
		hZ = DZ
		o0 = o1
		goto rg
	}
	*I(p.Add(a, v(u(c))+124)) = o1
	*I(p.Add(a, v(u(c))+76)) = DZ
fl:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = 0
	YH = *I(p.Add(a, v(u(c))+136))
	YI = *I(p.Add(a, v(u(c))+84))
	YJ = *I(p.Add(a, v(u(c))+88))
	YK = *I(p.Add(a, v(u(c))+132))
	D0 = m.T0[YK].(func(*base.Module, i, i, i, i) i)(m, YH, c+144, YI, YJ)
	a = m.M
	YL = m.ExcPending
	if YL != 0 {
		goto a
	}
	if 0 < D0 {
		goto ri
	}
	YM = *I(p.Add(a, v(u(c))+72))
	D1 = 1
	D2 = YM + D1
	*I(p.Add(a, v(u(c))+72)) = D2
	if u(D1) < u(D2) {
		T = -1
		goto a2
	}
	YN = *I(p.Add(a, v(u(c))+128))
	*I(p.Add(a, v(u(c))+84)) = YN
	T = 0
a2:
	if T < 1 {
		goto fm
	}
	Zi = *I(p.Add(a, v(u(c))+120))
	pm = *I(p.Add(a, base.MemoryEA(m, v(u(Zi)), 32, 4)))
	if pm == 0 {
		goto fm
	}
	Zj = *I(p.Add(a, base.MemoryEA(m, v(u(pm)), 0, 4)))
	if Zj == 0 {
		aQ = T
		goto fn
	}
	Zk = *I(p.Add(a, v(u(c))+72))
	if Zk != 0 {
		aQ = T
		goto fn
	}
	b3 = c + 72
	Zl = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 48, 4)))
	Ev = *I(p.Add(a, base.MemoryEA(m, v(u(Zl)), 32, 4)))
	if Ev == 15995908 {
		b4 = T
		goto aC
	}
	if u(T) < 7239 {
		b4 = T
		goto aC
	}
	h2 = *I(p.Add(a, base.MemoryEA(m, v(u(Ev)), 0, 4)))
	Zm = i(*H(p.Add(a, base.MemoryEA(m, v(u(h2)), 84, 2))))
	if u(Zm) < u(T) {
		b4 = T
		goto aC
	}
	Ew = *I(p.Add(a, v(u(h2))+80))
	if Ew < 1 {
		b4 = T
		goto aC
	}
	fN = h2 + 20
	Ex = Ew
rj:
	Ey = i(*H(p.Add(a, base.MemoryEA(m, v(u(fN+-4)), 0, 2))))
	if u(T) < u(Ey) {
		goto fo
	}
	Zn = i(*H(p.Add(a, base.MemoryEA(m, v(u(fN+-2)), 0, 2))))
	if u(Zn) < u(T) {
		goto fo
	}
	Ez = i(*H(p.Add(a, base.MemoryEA(m, v(u(fN)), 0, 2))))
	if h2 != 15995968 {
		goto fp
	}
	if Ez&65535 != 0 {
		goto fp
	}
	Zo = i(*B(p.Add(a, base.MemoryEA(m, v(u(b3)), 68, 1))))
	EA = (Zo ^ -1) & 1
	*B(p.Add(a, v(u(b3))+68)) = b(EA)
	if EA != 0 {
		b4 = T
		goto aC
	}
	Zp = *I(p.Add(a, v(u(b3))+52))
	EB = 1
	*I(p.Add(a, v(u(b3))+52)) = Zp + EB
	Zq = *I(p.Add(a, v(u(b3))+4))
	Zr = *I(p.Add(a, v(u(b3))+8))
	*I(p.Add(a, v(u(b3))+4)) = Zq - Zr<<(uint(EB)%32)
	b4 = 64390
aC:
	aQ = b4 & 65535
fn:
	Zs = *I(p.Add(a, base.MemoryEA(m, v(u(pm)), 8, 4)))
	if Zs == 0 {
		de = aQ
		goto a3
	}
	Zt = *I(p.Add(a, v(u(c))+120))
	Zu = *I(p.Add(a, base.MemoryEA(m, v(u(Zt)), 32, 4)))
	Zv = *I(p.Add(a, base.MemoryEA(m, v(u(Zu)), 8, 4)))
	if Zv != 1 {
		de = aQ
		goto a3
	}
	if 31 < u(aQ) {
		de = aQ
		goto a3
	}
	Zw = *I(p.Add(a, v(u(c))+72))
	if Zw != 2 {
		de = aQ
		goto a3
	}
	if 29 < u(aQ&65535) {
		goto fq
	}
	if i(1)<<(uint(aQ)%32)&537288448 == 0 {
		goto fq
	}
	de = aQ | 256
a3:
	Zx = *I(p.Add(a, v(u(c))+72))
	if Zx == d1 {
		goto rf
	}
	ED = de
	EE = hY
	goto ke
ef:
	DU = *I(p.Add(a, u(c)))
	if hX == DU {
		pn = as
		po = a9
		goto eh
	}
	DV = DU
	hY = a9
	goto eg
rh:
	*I(p.Add(a, v(u(c))+124)) = o0 + -1
	*I(p.Add(a, v(u(c))+76)) = hZ + DX
	T = DY
	goto a2
rk:
	Zh = i(*H(p.Add(a, base.MemoryEA(m, v(u(Ec)), 0, 2))))
	T = Zh
	goto a2
rl:
	*I(p.Add(a, v(u(c))+124)) = Et + -1
	*I(p.Add(a, v(u(c))+76)) = pl + 2048
	T = Eu
	goto a2
ri:
	YO = *I(p.Add(a, v(u(c))+84))
	*I(p.Add(a, v(u(c))+84)) = YO + D0
	b2 = *I(p.Add(a, v(u(c))+144))
	d6 = *I(p.Add(a, v(u(c))+92))
	YP = i(*B(p.Add(a, base.MemoryEA(m, v(u(d6)), 24, 1))))
	if YP != 1 {
		al = b2
		Ee = d6
		goto fr
	}
	D3 = *I(p.Add(a, base.MemoryEA(m, v(u(d6)), 32, 4)))
	D4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(D3+b2&4095)), 0, 1))))
	if -1 < D4 {
		goto W
	}
	fK = *I(p.Add(a, v(u(c))+116))
	YQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(D3+fK&4095)), 0, 1))))
	if YQ&64 == 0 {
		goto W
	}
	D5 = *I(p.Add(a, v(u(d6))+28))
	o2 = *I(p.Add(a, base.MemoryEA(m, v(u(D5)), 0, 4)))
	o3 = *I(p.Add(a, base.MemoryEA(m, v(u(D5)), 4, 4)))
	if o2 == o3 {
		goto W
	}
	YR = base.I32_div_s(o3-o2, i(84))
	o4 = YR
	o5 = o2
rm:
	o6 = i(u(o4) >> 1)
	D6 = 84
	D7 = o5 + o6*D6
	o7 = *I(p.Add(a, base.MemoryEA(m, v(u(D7)), 0, 4)))
	YS = base.B2i32(u(o7) < u(b2))
	if u(o7) < u(b2) {
		goto rn
	}
	d7 = o5
ro:
	if u(o7) < u(b2) {
		goto rp
	}
	o8 = o6
rq:
	if o8 != 0 {
		o4 = o8
		o5 = d7
		goto rm
	}
	if d7 == o3 {
		goto W
	}
	YT = *I(p.Add(a, base.MemoryEA(m, v(u(d7)), 0, 4)))
	if YT != b2 {
		goto W
	}
	o9 = *I(p.Add(a, base.MemoryEA(m, v(u(d7)), 16, 4)))
	pa = *I(p.Add(a, base.MemoryEA(m, v(u(d7)), 20, 4)))
	if o9 == pa {
		goto W
	}
	YU = base.I32_div_s(pa-o9, i(84))
	pb = o9
	pc = YU
rr:
	pd = i(u(pc) >> 1)
	D8 = 84
	D9 = pb + pd*D8
	pe = *I(p.Add(a, base.MemoryEA(m, v(u(D9)), 0, 4)))
	YV = base.B2i32(u(pe) < u(fK))
	if u(pe) < u(fK) {
		goto rs
	}
	dc = pb
rt:
	if u(pe) < u(fK) {
		goto ru
	}
	pf = pd
rv:
	if pf != 0 {
		pb = dc
		pc = pf
		goto rr
	}
	if dc == pa {
		goto W
	}
	YW = *I(p.Add(a, base.MemoryEA(m, v(u(dc)), 0, 4)))
	if YW != fK {
		goto W
	}
	Ea = *I(p.Add(a, v(u(c))+72))
	YX = *I(p.Add(a, u(d6)))
	if YX != 2 {
		goto rw
	}
	*I(p.Add(a, v(u(c))+124)) = 7
	Eb = dc + Ea<<1 + 34
rx:
	*I(p.Add(a, v(u(c))+116)) = 0
	*I(p.Add(a, v(u(c))+80)) = 3
	*I(p.Add(a, v(u(c))+76)) = Eb
	YY = i(*H(p.Add(a, base.MemoryEA(m, v(u(dc+Ea<<1)), 28, 2))))
	T = YY
	goto a2
fr:
	Y2 = *I(p.Add(a, base.MemoryEA(m, v(u(Ee)), 20, 4)))
	Ef = *I(p.Add(a, base.MemoryEA(m, v(u(Y2+i(u(al)>>6)&67108860)), 0, 4)))
	if Ef != 0 {
		goto ry
	}
	if u(al+-55216) < 4294956112 {
		goto rz
	}
	Eg = al + 21504
	Eh = Eg & 65535
	Ei = base.I32_div_u_s(Eh, i(588))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = Ei | 4352
	ph = base.I32_rem_u_s(Eh, i(28))
	if ph != 0 {
		goto rA
	}
	Ej = 0
rB:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = Ej
	Y3 = base.I32_div_u_s((Eg-Ei*588)&65535, i(28))
	*I(p.Add(a, v(u(c))+152)) = Y3 + 4449
	Ek = c + 72
	if ph != 0 {
		goto rC
	}
	h0 = 2
rD:
	Y4 = *I(p.Add(a, base.MemoryEA(m, v(u(Ek)), 20, 4)))
	Y5 = *I(p.Add(a, base.MemoryEA(m, v(u(Y4)), 20, 4)))
	pi = c + 148
	fL = c + 100
	El = h0
rE:
	Em = *I(p.Add(a, base.MemoryEA(m, v(u(pi)), 0, 4)))
	En = 6
	Y6 = *I(p.Add(a, base.MemoryEA(m, v(u(Y5+i(u(Em)>>(uint(En)%32))&67108860)), 0, 4)))
	pj = Y6 + Em&255<<1
	Y7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(pj)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fL+-4)), 0, 2))) = h(Y7)
	Y8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(pj)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fL+-2)), 0, 2))) = h(Y8)
	Y9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(pj)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fL)), 0, 2))) = h(Y9)
	Eo = El + -1
	if Eo != 0 {
		pi = pi + 4
		fL = fL + En
		El = Eo
		goto rE
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(Ek)), 42, 2))) = h(h0)
	Eq = h0 + -1
rF:
	*I(p.Add(a, v(u(c))+124)) = Eq
	*I(p.Add(a, v(u(c))+80)) = 3
	Ze = *I(p.Add(a, v(u(c))+72))
	Er = Ze << 1
	*I(p.Add(a, v(u(c))+76)) = Cu + Er
	Zf = i(*H(p.Add(a, base.MemoryEA(m, v(u(Cv+Er)), 0, 2))))
	T = Zf
	goto a2
W:
	if D4&1 == 0 {
		pg = b2
		Ed = d6
		goto rG
	}
	Ec = Fn65415(m, c+72, b2, c+148)
	a = m.M
	YZ = m.ExcPending
	if YZ != 0 {
		goto a
	}
	if Ec != 0 {
		goto rk
	}
	Y0 = *I(p.Add(a, v(u(c))+92))
	Y1 = *I(p.Add(a, v(u(c))+144))
	pg = Y1
	Ed = Y0
rG:
	*I(p.Add(a, v(u(c))+116)) = pg
	al = pg
	Ee = Ed
	goto fr
rn:
	d7 = D7 + D6
	goto ro
rp:
	o8 = o4 + (o6 ^ -1)
	goto rq
rs:
	dc = D9 + D8
	goto rt
ru:
	pf = pc + (pd ^ -1)
	goto rv
rw:
	Eb = dc + 30
	goto rx
ry:
	*I(p.Add(a, v(u(c))+80)) = 768
	Es = Ef + al<<1&510
	Et = i(*H(p.Add(a, base.MemoryEA(m, v(u(Es)), 0, 2))))
	*I(p.Add(a, v(u(c))+124)) = Et
	Zg = *I(p.Add(a, v(u(c))+72))
	pl = Es + Zg<<9
	*I(p.Add(a, v(u(c))+76)) = pl + 512
	Eu = i(*H(p.Add(a, base.MemoryEA(m, v(u(pl)), 512, 2))))
	if Eu == 0 {
		goto fl
	}
	goto rl
rz:
	if 6911 < u(al+-94208) {
		goto rH
	}
	Za = al + 4096 | 32768
	*H(p.Add(a, v(u(c))+102)) = h(Za)
	fM = 64256
cD:
	Zc = *I(p.Add(a, v(u(c))+120))
	Zd = *I(p.Add(a, base.MemoryEA(m, v(u(Zc)), 32, 4)))
	if Zd != 15995908 {
		Ep = fM
		goto rI
	}
	h1 = fM & 65535
	switch h1 + -64384 {
	case 0:
		goto rJ
	case 1, 2, 3:
		goto rK
	case 4:
		goto rL
	case 5:
		goto rM
	default:
	}
	switch h1 + -64320 {
	case 0:
		goto rN
	case 1:
		goto rO
	default:
	}
	if h1 == 64256 {
		dd = 63009
		goto a4
	}
rK:
	dd = h1 + -1438
a4:
	Ep = dd & 65535
rI:
	*I(p.Add(a, v(u(c))+104)) = 0
	*I(p.Add(a, v(u(c))+98)) = 131104
	*H(p.Add(a, v(u(c))+96)) = h(Ep)
	Eq = 1
	goto rF
rA:
	Ej = ph + 4519
	goto rB
rC:
	h0 = 3
	goto rD
rH:
	Zb = al | 32768
	*H(p.Add(a, v(u(c))+102)) = h(Zb)
	pk = i(u(al) >> 15)
	if u(al+-178208) < 5762 {
		goto bZ
	}
	if u(al+-177984) < 222 {
		goto bZ
	}
	if u(al+-173824) < 4149 {
		goto bZ
	}
	if u(al+-13312) < 6582 {
		goto bZ
	}
	if 42710 < u(al+-131072) {
		goto rP
	}
bZ:
	fM = pk | 64384
	goto cD
rP:
	if u(al+-19968) < 20950 {
		goto rQ
	}
	if 27 < u(al+-64014) {
		goto rR
	}
rQ:
	fM = pk | 64320
	goto cD
rR:
	fM = pk + 64448
	goto cD
rM:
	dd = 48579
	goto a4
rL:
	dd = 48578
	goto a4
rJ:
	dd = 48577
	goto a4
rO:
	dd = 48576
	goto a4
rN:
	dd = 48575
	goto a4
fq:
	de = aQ | 768
	goto a3
fm:
	if 0 <= T {
		de = T
		goto a3
	}
	pn = -1
	po = hY
	goto eh
rS:
	b4 = T
	goto aC
fo:
	EC = Ex + -1
	if EC != 0 {
		fN = fN + 8
		Ex = EC
		goto rj
	}
	goto rS
fp:
	b4 = T - Ey + Ez
	goto aC
p5:
	EG = -1
	goto p6
j3:
	EH = -1
	goto j4
rT:
	if u(ea) <= u(bd) {
		goto rU
	}
	Ho = -1
rV:
	X = Ho
	Y = d
	goto b
k:
	pR = fP + 1
	*I(p.Add(a, v(u(d))+72)) = pR
	FC = -1
	if 3 < u(pR) {
		Z = FC
		goto s
	}
	if pR != 3 {
		goto fs
	}
	aau = *I(p.Add(a, v(u(d))+120))
	aav = *I(p.Add(a, base.MemoryEA(m, v(u(aau)), 32, 4)))
	if aav != 15995884 {
		goto fs
	}
	aaw = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 134, 1))))
	if aaw&1 == 0 {
		Z = FC
		goto s
	}
fs:
	aax = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 4)))
	*I(p.Add(a, v(u(d))+84)) = aax
	Z = 0
	goto s
hc:
	*I(p.Add(a, v(u(d))+124)) = pr + -1
	*I(p.Add(a, v(u(d))+76)) = h3 + EO
	z = EP
	goto r
rW:
	*I(p.Add(a, v(u(d))+124)) = Fr
	aae = *I(p.Add(a, v(u(d))+80))
	*I(p.Add(a, v(u(d))+76)) = pP + aae<<1
	z = Ft
	goto r
he:
	if 4294967279 < u(fQ) {
		goto rX
	}
	if u(h4) < u(be+3) {
		goto k
	}
	pt = i(*H(p.Add(a, base.MemoryEA(m, v(u(be)), 1, 2))))
	if pt&49344 != 32896 {
		goto k
	}
	ES = h5 << 12 & 61440
	pu = ES | pt<<6&4032
	if u(pu) < 2048 {
		goto k
	}
	ET = pu | i(u(pt)>>8)&63
	EU = 3
	if u(pu) < 55296 {
		g = ET
		fR = EU
		goto by
	}
	if 57344 <= u(ES) {
		g = ET
		fR = EU
		goto by
	}
	goto k
rX:
	if u(h4) < u(be+4) {
		goto k
	}
	h6 = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	if h6&-1061109512 != -2139062032 {
		goto k
	}
	EV = 4
	EW = h6<<(uint(EV)%32)&258048 | h5<<18&1835008
	if u(EW+-1114112) <= 4293918719 {
		goto k
	}
	g = i(u(h6)>>10)&4032 | i(u(h6)>>24)&63 | EW
	fR = EV
	goto by
dj:
	ZX = *I(p.Add(a, v(u(d))+120))
	E7 = *I(p.Add(a, base.MemoryEA(m, v(u(ZX)), 32, 4)))
	if E7 != 15995884 {
		goto b0
	}
	ZY = *I(p.Add(a, v(u(d))+72))
	switch ZY {
	case 0:
		goto rY
	default:
	case 3:
		goto rZ
	}
b0:
	Z1 = *I(p.Add(a, v(u(d))+92))
	Z2 = *I(p.Add(a, base.MemoryEA(m, v(u(Z1)), 20, 4)))
	E8 = *I(p.Add(a, base.MemoryEA(m, v(u(Z2+i(u(g)>>6)&32764)), 0, 4)))
	if E8 != 0 {
		goto r0
	}
	if u(g+-55216) < 4294956112 {
		goto r1
	}
	E9 = g + 21504
	Fa = E9 & 65535
	pK = base.I32_rem_u_s(Fa, i(28))
	if pK != 0 {
		goto r2
	}
	Fb = 0
r3:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4))) = Fb
	Fc = 588
	Fd = base.I32_div_u_s(Fa, Fc)
	*I(p.Add(a, v(u(d))+148)) = Fd | 4352
	Z3 = base.I32_div_u_s((E9-Fd*Fc)&65535, i(28))
	*I(p.Add(a, v(u(d))+152)) = Z3 + 4449
	Fe = d + 72
	if pK != 0 {
		goto r4
	}
	h8 = 2
r5:
	Z4 = *I(p.Add(a, base.MemoryEA(m, v(u(Fe)), 20, 4)))
	Z5 = *I(p.Add(a, base.MemoryEA(m, v(u(Z4)), 20, 4)))
	pL = d + 148
	fS = d + 100
	Ff = h8
r6:
	Fg = *I(p.Add(a, base.MemoryEA(m, v(u(pL)), 0, 4)))
	Fh = 6
	Z6 = *I(p.Add(a, base.MemoryEA(m, v(u(Z5+i(u(Fg)>>(uint(Fh)%32))&67108860)), 0, 4)))
	pM = Z6 + Fg&255<<1
	Z7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(pM)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fS+-4)), 0, 2))) = h(Z7)
	Z8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(pM)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fS+-2)), 0, 2))) = h(Z8)
	Z9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(pM)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fS)), 0, 2))) = h(Z9)
	Fi = Ff + -1
	if Fi != 0 {
		pL = pL + 4
		fS = fS + Fh
		Ff = Fi
		goto r6
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(Fe)), 42, 2))) = h(h8)
	Fl = h8 + -1
r7:
	*I(p.Add(a, v(u(d))+124)) = Fl
	*I(p.Add(a, v(u(d))+80)) = 3
	aac = *I(p.Add(a, v(u(d))+72))
	Fm = aac << 1
	*I(p.Add(a, v(u(d))+76)) = EL + Fm
	aad = i(*H(p.Add(a, base.MemoryEA(m, v(u(EM+Fm)), 0, 2))))
	z = aad
	goto r
E:
	if EY&1 == 0 {
		goto ft
	}
	E6 = Fn65415(m, d+72, g, d+148)
	a = m.M
	ZV = m.ExcPending
	if ZV != 0 {
		goto a
	}
	if E6 == 0 {
		goto ft
	}
	ZW = i(*H(p.Add(a, base.MemoryEA(m, v(u(E6)), 0, 2))))
	z = ZW
	goto r
hg:
	d8 = E1 + E0
	goto hh
hi:
	pB = px + (pz ^ -1)
	goto hj
hl:
	df = E3 + E2
	goto hm
hn:
	pI = pF + (pG ^ -1)
	goto ho
hp:
	E4 = df + 30
	goto hq
ci:
	*I(p.Add(a, v(u(d))+116)) = 0
	ZU = i(*H(p.Add(a, base.MemoryEA(m, v(u(df+fP<<1+28)), 0, 2))))
	z = ZU
	goto r
ft:
	*I(p.Add(a, v(u(d))+116)) = g
	goto dj
fu:
	Ft = i(*H(p.Add(a, base.MemoryEA(m, v(u(pP)), 0, 2))))
	if Ft == 0 {
		fP = Fs
		goto hd
	}
	goto rW
r0:
	*I(p.Add(a, v(u(d))+80)) = 768
	Fn = E8 + g&255<<1
	Fo = i(*H(p.Add(a, base.MemoryEA(m, v(u(Fn)), 0, 2))))
	*I(p.Add(a, v(u(d))+124)) = Fo
	Fp = *I(p.Add(a, v(u(d))+72))
	Fq = Fn + Fp<<9 + 512
	*I(p.Add(a, v(u(d))+76)) = Fq
	pP = Fq
	Fr = Fo + -1
	Fs = Fp
	goto fu
r1:
	if 6911 < u(g+-94208) {
		goto r8
	}
	aaa = g + 4096 | 32768
	*H(p.Add(a, v(u(d))+102)) = h(aaa)
	b7 = 64256
cE:
	if E7 != 15995908 {
		Fk = b7
		goto r9
	}
	switch b7 + -64384 {
	case 0:
		goto sa
	case 1, 2, 3:
		goto sb
	case 4:
		goto sc
	case 5:
		goto sd
	default:
	}
	switch b7 + -64320 {
	case 0:
		goto se
	case 1:
		goto sf
	default:
	}
	if b7 == 64256 {
		dg = 63009
		goto a5
	}
sb:
	dg = b7 + -1438
a5:
	Fk = dg & 65535
r9:
	*I(p.Add(a, v(u(d))+104)) = 0
	*I(p.Add(a, v(u(d))+98)) = 131104
	*H(p.Add(a, v(u(d))+96)) = h(Fk)
	Fl = 1
	goto r7
rZ:
	*I(p.Add(a, v(u(d))+124)) = 0
	*I(p.Add(a, v(u(d))+76)) = 14050636
	pN = 8
	if u(g+-12449) < 90 {
		z = pN
		goto r
	}
	if u(g+-65382) < 56 {
		z = pN
		goto r
	}
	if u(g+-12540) < 3 {
		z = pN
		goto r
	}
	Fj = 2
	if u(g+-12353) < 86 {
		z = Fj
		goto r
	}
	if u(g+-12445) < 2 {
		z = Fj
		goto r
	}
	pP = 14050636
	Fr = -1
	Fs = 3
	goto fu
rY:
	ZZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 134, 1))))
	if ZZ != 0 {
		goto b0
	}
	if u(g+-12449) < 90 {
		goto bm
	}
	if u(g+-65382) < 56 {
		goto bm
	}
	if u(g+-12541) < 2 {
		goto bm
	}
	if u(g+-12353) < 86 {
		goto bm
	}
	if g == 12540 {
		goto bm
	}
	if 1 < u(g+-12445) {
		goto b0
	}
bm:
	Z0 = 1
	*B(p.Add(a, v(u(d))+134)) = b(Z0)
	goto b0
r2:
	Fb = pK + 4519
	goto r3
r4:
	h8 = 3
	goto r5
r8:
	aab = g | 32768
	*H(p.Add(a, v(u(d))+102)) = h(aab)
	pO = i(u(g) >> 15)
	if u(g+-178208) < 5762 {
		goto b1
	}
	if u(g+-177984) < 222 {
		goto b1
	}
	if u(g+-173824) < 4149 {
		goto b1
	}
	if u(g+-13312) < 6582 {
		goto b1
	}
	if 42710 < u(g+-131072) {
		goto sg
	}
b1:
	b7 = pO | 64384
	goto cE
sg:
	if u(g+-19968) < 20950 {
		goto sh
	}
	if 27 < u(g+-64014) {
		goto si
	}
sh:
	b7 = pO | 64320
	goto cE
si:
	b7 = pO | 64448
	goto cE
sd:
	dg = 48579
	goto a5
sc:
	dg = 48578
	goto a5
sa:
	dg = 48577
	goto a5
sf:
	dg = 48576
	goto a5
se:
	dg = 48575
	goto a5
sj:
	b9 = z
	goto ae
dm:
	FB = Fw + -1
	if FB != 0 {
		fT = fT + 8
		Fw = FB
		goto hr
	}
	goto sj
dn:
	b9 = z - Fx + Fy
	goto ae
do:
	Z = aR | 768
	goto s
l:
	abm = *I(p.Add(a, u(d)))
	qj = abm + 1
	*I(p.Add(a, u(d))) = qj
	Gp = -1
	if 3 < u(qj) {
		at = Gp
		goto u
	}
	if qj != 3 {
		goto fv
	}
	abn = *I(p.Add(a, v(u(d))+48))
	abo = *I(p.Add(a, base.MemoryEA(m, v(u(abn)), 32, 4)))
	if abo != 15995884 {
		goto fv
	}
	abp = i(*B(p.Add(a, v(u(d))+62)))
	if abp&1 == 0 {
		at = Gp
		goto u
	}
fv:
	abq = *I(p.Add(a, v(u(d))+56))
	*I(p.Add(a, v(u(d))+12)) = abq
	at = 0
	goto u
ht:
	*I(p.Add(a, v(u(d))+52)) = pS + -1
	*I(p.Add(a, v(u(d))+4)) = ia + FE
	A = FF
	goto t
sk:
	*I(p.Add(a, v(u(d))+52)) = Gf
	aa6 = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+4)) = qh + aa6<<1
	A = Gg
	goto t
hu:
	if 4294967279 < u(fU) {
		goto sl
	}
	if u(ib) < u(bf+3) {
		goto l
	}
	pU = i(*H(p.Add(a, base.MemoryEA(m, v(u(bf)), 1, 2))))
	if pU&49344 != 32896 {
		goto l
	}
	FI = ic << 12 & 61440
	pV = FI | pU<<6&4032
	if u(pV) < 2048 {
		goto l
	}
	FJ = pV | i(u(pU)>>8)&63
	FK = 3
	if u(pV) < 55296 {
		k = FJ
		fV = FK
		goto bz
	}
	if 57344 <= u(FI) {
		k = FJ
		fV = FK
		goto bz
	}
	goto l
sl:
	if u(ib) < u(bf+4) {
		goto l
	}
	id = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	if id&-1061109512 != -2139062032 {
		goto l
	}
	FL = 4
	FM = id<<(uint(FL)%32)&258048 | ic<<18&1835008
	if u(FM+-1114112) <= 4293918719 {
		goto l
	}
	k = i(u(id)>>10)&4032 | i(u(id)>>24)&63 | FM
	fV = FL
	goto bz
dq:
	aaO = *I(p.Add(a, v(u(d))+48))
	FX = *I(p.Add(a, base.MemoryEA(m, v(u(aaO)), 32, 4)))
	if FX != 15995884 {
		goto b2
	}
	aaP = *I(p.Add(a, u(d)))
	switch aaP {
	case 0:
		goto sm
	default:
	case 3:
		goto sn
	}
b2:
	aaS = *I(p.Add(a, v(u(d))+20))
	aaT = *I(p.Add(a, base.MemoryEA(m, v(u(aaS)), 20, 4)))
	FY = *I(p.Add(a, base.MemoryEA(m, v(u(aaT+i(u(k)>>6)&32764)), 0, 4)))
	if FY != 0 {
		goto so
	}
	if u(k+-55216) < 4294956112 {
		goto sp
	}
	FZ = k + 21504
	F0 = FZ & 65535
	qc = base.I32_rem_u_s(F0, i(28))
	if qc != 0 {
		goto sq
	}
	F1 = 0
sr:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4))) = F1
	F2 = 588
	F3 = base.I32_div_u_s(F0, F2)
	*I(p.Add(a, v(u(d))+148)) = F3 | 4352
	aaU = base.I32_div_u_s((FZ-F3*F2)&65535, i(28))
	*I(p.Add(a, v(u(d))+152)) = aaU + 4449
	if qc != 0 {
		goto ss
	}
	ig = 2
st:
	aaV = *I(p.Add(a, v(u(d))+20))
	aaW = *I(p.Add(a, base.MemoryEA(m, v(u(aaV)), 20, 4)))
	qd = d + 148
	fW = d + 28
	F4 = ig
su:
	F5 = *I(p.Add(a, base.MemoryEA(m, v(u(qd)), 0, 4)))
	F6 = 6
	aaX = *I(p.Add(a, base.MemoryEA(m, v(u(aaW+i(u(F5)>>(uint(F6)%32))&67108860)), 0, 4)))
	qe = aaX + F5&255<<1
	aaY = i(*H(p.Add(a, base.MemoryEA(m, v(u(qe)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fW+-4)), 0, 2))) = h(aaY)
	aaZ = i(*H(p.Add(a, base.MemoryEA(m, v(u(qe)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fW+-2)), 0, 2))) = h(aaZ)
	aa0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(qe)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(fW)), 0, 2))) = h(aa0)
	F7 = F4 + -1
	if F7 != 0 {
		qd = qd + 4
		fW = fW + F6
		F4 = F7
		goto su
	}
	*H(p.Add(a, v(u(d))+42)) = h(ig)
	Ga = ig + -1
sv:
	*I(p.Add(a, v(u(d))+52)) = Ga
	*I(p.Add(a, v(u(d))+8)) = 3
	aa3 = *I(p.Add(a, u(d)))
	Gb = aa3 << 1
	*I(p.Add(a, v(u(d))+4)) = ZD + Gb
	aa4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(ZF+Gb)), 0, 2))))
	A = aa4
	goto t
F:
	if FO&1 == 0 {
		goto fw
	}
	FW = Fn65415(m, d, k, d+148)
	a = m.M
	aaM = m.ExcPending
	if aaM != 0 {
		goto a
	}
	if FW == 0 {
		goto fw
	}
	aaN = i(*H(p.Add(a, base.MemoryEA(m, v(u(FW)), 0, 2))))
	A = aaN
	goto t
hw:
	d9 = FR + FQ
	goto hx
hy:
	p2 = pZ + (p0 ^ -1)
	goto hz
hB:
	dh = FT + FS
	goto hC
hD:
	p9 = p5 + (p7 ^ -1)
	goto hE
hF:
	FU = dh + 30
	goto hG
cj:
	*I(p.Add(a, v(u(d))+44)) = 0
	aaL = i(*H(p.Add(a, base.MemoryEA(m, v(u(dh+qa<<1+28)), 0, 2))))
	A = aaL
	goto t
fw:
	*I(p.Add(a, v(u(d))+44)) = k
	goto dq
fx:
	Gg = i(*H(p.Add(a, base.MemoryEA(m, v(u(qh)), 0, 2))))
	if Gg == 0 {
		goto dp
	}
	goto sk
so:
	*I(p.Add(a, v(u(d))+8)) = 768
	Gc = FY + k&255<<1
	Gd = i(*H(p.Add(a, base.MemoryEA(m, v(u(Gc)), 0, 2))))
	*I(p.Add(a, v(u(d))+52)) = Gd
	aa5 = *I(p.Add(a, u(d)))
	Ge = Gc + aa5<<9 + 512
	*I(p.Add(a, v(u(d))+4)) = Ge
	qh = Ge
	Gf = Gd + -1
	goto fx
sp:
	if 6911 < u(k+-94208) {
		goto sw
	}
	aa1 = k + 4096 | 32768
	*H(p.Add(a, v(u(d))+30)) = h(aa1)
	cb = 64256
cF:
	if FX != 15995908 {
		F9 = cb
		goto sx
	}
	switch cb + -64384 {
	case 0:
		goto sy
	case 1, 2, 3:
		goto sz
	case 4:
		goto sA
	case 5:
		goto sB
	default:
	}
	switch cb + -64320 {
	case 0:
		goto sC
	case 1:
		goto sD
	default:
	}
	if cb == 64256 {
		di = 63009
		goto a6
	}
sz:
	di = cb + -1438
a6:
	F9 = di & 65535
sx:
	*I(p.Add(a, v(u(d))+32)) = 0
	*I(p.Add(a, v(u(d))+26)) = 131104
	*H(p.Add(a, v(u(d))+24)) = h(F9)
	Ga = 1
	goto sv
sn:
	*I(p.Add(a, v(u(d))+52)) = 0
	*I(p.Add(a, v(u(d))+4)) = 14050636
	qf = 8
	if u(k+-12449) < 90 {
		A = qf
		goto t
	}
	if u(k+-65382) < 56 {
		A = qf
		goto t
	}
	if u(k+-12540) < 3 {
		A = qf
		goto t
	}
	F8 = 2
	if u(k+-12353) < 86 {
		A = F8
		goto t
	}
	if u(k+-12445) < 2 {
		A = F8
		goto t
	}
	qh = 14050636
	Gf = -1
	goto fx
sm:
	aaQ = i(*B(p.Add(a, v(u(d))+62)))
	if aaQ != 0 {
		goto b2
	}
	if u(k+-12449) < 90 {
		goto bn
	}
	if u(k+-65382) < 56 {
		goto bn
	}
	if u(k+-12541) < 2 {
		goto bn
	}
	if u(k+-12353) < 86 {
		goto bn
	}
	if k == 12540 {
		goto bn
	}
	if 1 < u(k+-12445) {
		goto b2
	}
bn:
	aaR = 1
	*B(p.Add(a, v(u(d))+62)) = b(aaR)
	goto b2
sq:
	F1 = qc + 4519
	goto sr
ss:
	ig = 3
	goto st
sw:
	aa2 = k | 32768
	*H(p.Add(a, v(u(d))+30)) = h(aa2)
	qg = i(u(k) >> 15)
	if u(k+-178208) < 5762 {
		goto b3
	}
	if u(k+-177984) < 222 {
		goto b3
	}
	if u(k+-173824) < 4149 {
		goto b3
	}
	if u(k+-13312) < 6582 {
		goto b3
	}
	if 42710 < u(k+-131072) {
		goto sE
	}
b3:
	cb = qg | 64384
	goto cF
sE:
	if u(k+-19968) < 20950 {
		goto sF
	}
	if 27 < u(k+-64014) {
		goto sG
	}
sF:
	cb = qg | 64320
	goto cF
sG:
	cb = qg | 64448
	goto cF
sB:
	di = 48579
	goto a6
sA:
	di = 48578
	goto a6
sy:
	di = 48577
	goto a6
sD:
	di = 48576
	goto a6
sC:
	di = 48575
	goto a6
sH:
	cc = A
	goto af
dt:
	Go = Gj + -1
	if Go != 0 {
		fX = fX + 8
		Gj = Go
		goto hH
	}
	goto sH
du:
	cc = A - Gk + Gl
	goto af
dv:
	at = aS | 768
	goto u
dx:
	if u(Gr) <= u(bd) {
		goto rT
	}
	if Zy == 0 {
		eB = d
		goto aG
	}
	ql = ea
sI:
	Gs = *I(p.Add(a, v(u(d))+124))
	if Gs == 0 {
		goto sJ
	}
	abr = *I(p.Add(a, v(u(d))+80))
	Gt = abr << 1
	abs = *I(p.Add(a, v(u(d))+76))
	ii = abs
	qm = Gs
sK:
	Gu = i(*H(p.Add(a, base.MemoryEA(m, v(u(ii)), 0, 2))))
	if Gu != 0 {
		goto sL
	}
	Gv = ii + Gt
	qn = qm + -1
	if qn != 0 {
		ii = Gv
		qm = qn
		goto sK
	}
	*I(p.Add(a, v(u(d))+124)) = qn
	*I(p.Add(a, v(u(d))+76)) = Gv
sJ:
	eb = ql
sM:
	bg = *I(p.Add(a, v(u(d))+84))
	ij = *I(p.Add(a, v(u(d))+88))
	if u(ij) <= u(bg) {
		goto o
	}
	fZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 1))))
	ik = fZ & 255
	if -1 < fZ {
		l = ik
		f0 = 1
		goto b4
	}
	if 4294967263 < u(fZ) {
		goto sN
	}
	if u(fZ) < 4294967234 {
		goto o
	}
	if u(ij) < u(bg+2) {
		goto o
	}
	Gw = i(*B(p.Add(a, base.MemoryEA(m, v(u(bg)), 1, 1))))
	if Gw&192 != 128 {
		goto o
	}
	l = Gw&63 | ik<<6&1984
	f0 = 2
b4:
	*I(p.Add(a, v(u(d))+84)) = bg + f0
	im = *I(p.Add(a, v(u(d))+92))
	abt = i(*B(p.Add(a, base.MemoryEA(m, v(u(im)), 24, 1))))
	if abt != 1 {
		goto fy
	}
	GC = *I(p.Add(a, base.MemoryEA(m, v(u(im)), 32, 4)))
	GD = i(*S(p.Add(a, base.MemoryEA(m, v(u(GC+l&4095)), 0, 1))))
	if -1 < GD {
		goto X
	}
	cd = *I(p.Add(a, v(u(d))+116))
	abu = i(*B(p.Add(a, base.MemoryEA(m, v(u(GC+cd&4095)), 0, 1))))
	if abu&64 == 0 {
		goto X
	}
	GE = *I(p.Add(a, v(u(im))+28))
	qq = *I(p.Add(a, base.MemoryEA(m, v(u(GE)), 0, 4)))
	qr = *I(p.Add(a, base.MemoryEA(m, v(u(GE)), 4, 4)))
	if qq == qr {
		goto X
	}
	abv = base.I32_div_s(qr-qq, i(84))
	qs = abv
	qt = qq
sO:
	qu = i(u(qs) >> 1)
	GF = 84
	GG = qt + qu*GF
	qv = *I(p.Add(a, base.MemoryEA(m, v(u(GG)), 0, 4)))
	abw = base.B2i32(u(qv) < u(l))
	if u(qv) < u(l) {
		goto sP
	}
	ec = qt
sQ:
	if u(qv) < u(l) {
		goto sR
	}
	qw = qu
sS:
	if qw != 0 {
		qs = qw
		qt = ec
		goto sO
	}
	if ec == qr {
		goto X
	}
	abx = *I(p.Add(a, base.MemoryEA(m, v(u(ec)), 0, 4)))
	if abx != l {
		goto X
	}
	qx = *I(p.Add(a, base.MemoryEA(m, v(u(ec)), 16, 4)))
	qy = *I(p.Add(a, base.MemoryEA(m, v(u(ec)), 20, 4)))
	if qx == qy {
		goto X
	}
	aby = base.I32_div_s(qy-qx, i(84))
	qz = qx
	qA = aby
sT:
	qB = i(u(qA) >> 1)
	GH = 84
	GI = qz + qB*GH
	qC = *I(p.Add(a, base.MemoryEA(m, v(u(GI)), 0, 4)))
	abz = base.B2i32(u(qC) < u(cd))
	if u(qC) < u(cd) {
		goto sU
	}
	dj = qz
sV:
	if u(qC) < u(cd) {
		goto sW
	}
	qD = qB
sX:
	if qD != 0 {
		qz = dj
		qA = qD
		goto sT
	}
	if dj == qy {
		goto X
	}
	abA = *I(p.Add(a, base.MemoryEA(m, v(u(dj)), 0, 4)))
	if abA != cd {
		goto X
	}
	abB = *I(p.Add(a, u(im)))
	if abB != 2 {
		goto sY
	}
	*I(p.Add(a, v(u(d))+124)) = 7
	GJ = dj + eb<<1 + 34
sZ:
	*I(p.Add(a, v(u(d))+80)) = 3
	*I(p.Add(a, v(u(d))+76)) = GJ
	abC = *I(p.Add(a, v(u(d))+120))
	abD = *I(p.Add(a, base.MemoryEA(m, v(u(abC)), 32, 4)))
	if abD != 15995884 {
		goto cG
	}
	if eb != 3 {
		goto cG
	}
	*I(p.Add(a, v(u(d))+124)) = 0
	*I(p.Add(a, v(u(d))+76)) = 14050636
	GK = 8
	if u(cd+-12449) < 90 {
		qE = GK
		goto fz
	}
	if u(cd+-65382) < 56 {
		qE = GK
		goto fz
	}
	if 85 < u(cd+-12353) {
		goto cG
	}
	qE = 2
fz:
	*I(p.Add(a, v(u(d))+116)) = 0
	L = qE
	au = 3
v:
	if L == 0 {
		goto fA
	}
	abZ = *I(p.Add(a, v(u(d))+120))
	qO = *I(p.Add(a, base.MemoryEA(m, v(u(abZ)), 32, 4)))
	if qO == 0 {
		goto fA
	}
	ab0 = *I(p.Add(a, base.MemoryEA(m, v(u(qO)), 0, 4)))
	if ab0 == 0 {
		aT = L
		goto fB
	}
	if au != 0 {
		aT = L
		goto fB
	}
	cf = d + 72
	ab1 = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 48, 4)))
	Ha = *I(p.Add(a, base.MemoryEA(m, v(u(ab1)), 32, 4)))
	if Ha == 15995908 {
		cg = L
		goto aD
	}
	if u(L) < 7239 {
		cg = L
		goto aD
	}
	io = *I(p.Add(a, base.MemoryEA(m, v(u(Ha)), 0, 4)))
	ab2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(io)), 84, 2))))
	if u(ab2) < u(L) {
		cg = L
		goto aD
	}
	Hb = *I(p.Add(a, v(u(io))+80))
	if Hb < 1 {
		cg = L
		goto aD
	}
	f2 = io + 20
	Hc = Hb
s0:
	Hd = i(*H(p.Add(a, base.MemoryEA(m, v(u(f2+-4)), 0, 2))))
	if u(L) < u(Hd) {
		goto fC
	}
	ab3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(f2+-2)), 0, 2))))
	if u(ab3) < u(L) {
		goto fC
	}
	He = i(*H(p.Add(a, base.MemoryEA(m, v(u(f2)), 0, 2))))
	if io != 15995968 {
		goto fD
	}
	if He&65535 != 0 {
		goto fD
	}
	ab4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(cf)), 61, 1))))
	Hf = (ab4 ^ -1) & 1
	*B(p.Add(a, v(u(cf))+61)) = b(Hf)
	if Hf != 0 {
		cg = L
		goto aD
	}
	ab5 = *I(p.Add(a, v(u(cf))+52))
	Hg = 1
	*I(p.Add(a, v(u(cf))+52)) = ab5 + Hg
	ab6 = *I(p.Add(a, v(u(cf))+4))
	ab7 = *I(p.Add(a, v(u(cf))+8))
	*I(p.Add(a, v(u(cf))+4)) = ab6 - ab7<<(uint(Hg)%32)
	cg = 64390
aD:
	aT = cg & 65535
fB:
	ab8 = *I(p.Add(a, base.MemoryEA(m, v(u(qO)), 8, 4)))
	if ab8 != 0 {
		goto s1
	}
	ab9 = *I(p.Add(a, v(u(d))+72))
	dl = aT
	ch = ab9
a7:
	if ch == bd {
		ql = bd
		goto sI
	}
	Hk = fY
	Hl = dl
	Hm = ch
	goto hJ
dw:
	Gq = *I(p.Add(a, u(d)))
	if ea == Gq {
		ir = at
		is = Z
		it = d
		goto ck
	}
	Gr = Gq
	fY = at
	goto dx
o:
	iq = eb + 1
	*I(p.Add(a, v(u(d))+72)) = iq
	Hj = -1
	if 3 < u(iq) {
		ir = fY
		is = Hj
		it = d
		goto ck
	}
	if iq != 3 {
		goto fE
	}
	acd = *I(p.Add(a, v(u(d))+120))
	ace = *I(p.Add(a, base.MemoryEA(m, v(u(acd)), 32, 4)))
	if ace != 15995884 {
		goto fE
	}
	acf = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 134, 1))))
	if acf&1 == 0 {
		ir = fY
		is = Hj
		it = d
		goto ck
	}
fE:
	acg = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 4)))
	*I(p.Add(a, v(u(d))+84)) = acg
	dl = 0
	ch = iq
	goto a7
sL:
	*I(p.Add(a, v(u(d))+124)) = qm + -1
	*I(p.Add(a, v(u(d))+76)) = ii + Gt
	L = Gu
	au = ql
	goto v
s2:
	*I(p.Add(a, v(u(d))+124)) = G8
	abY = *I(p.Add(a, v(u(d))+80))
	*I(p.Add(a, v(u(d))+76)) = qM + abY<<1
	L = G9
	au = qN
	goto v
sN:
	if 4294967279 < u(fZ) {
		goto s3
	}
	if u(ij) < u(bg+3) {
		goto o
	}
	qo = i(*H(p.Add(a, base.MemoryEA(m, v(u(bg)), 1, 2))))
	if qo&49344 != 32896 {
		goto o
	}
	Gx = ik << 12 & 61440
	qp = Gx | qo<<6&4032
	if u(qp) < 2048 {
		goto o
	}
	Gy = qp | i(u(qo)>>8)&63
	Gz = 3
	if u(qp) < 55296 {
		l = Gy
		f0 = Gz
		goto b4
	}
	if 57344 <= u(Gx) {
		l = Gy
		f0 = Gz
		goto b4
	}
	goto o
s3:
	if u(ij) < u(bg+4) {
		goto o
	}
	il = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	if il&-1061109512 != -2139062032 {
		goto o
	}
	GA = 4
	GB = il<<(uint(GA)%32)&258048 | ik<<18&1835008
	if u(GB+-1114112) <= 4293918719 {
		goto o
	}
	l = i(u(il)>>10)&4032 | i(u(il)>>24)&63 | GB
	f0 = GA
	goto b4
fy:
	abI = *I(p.Add(a, v(u(d))+120))
	GM = *I(p.Add(a, base.MemoryEA(m, v(u(abI)), 32, 4)))
	if GM != 15995884 {
		goto b5
	}
	abJ = *I(p.Add(a, v(u(d))+72))
	switch abJ {
	case 0:
		goto s4
	default:
	case 3:
		goto s5
	}
b5:
	abM = *I(p.Add(a, v(u(d))+92))
	abN = *I(p.Add(a, base.MemoryEA(m, v(u(abM)), 20, 4)))
	GN = *I(p.Add(a, base.MemoryEA(m, v(u(abN+i(u(l)>>6)&32764)), 0, 4)))
	if GN != 0 {
		goto s6
	}
	if u(l+-55216) < 4294956112 {
		goto s7
	}
	GO = l + 21504
	GP = GO & 65535
	qF = base.I32_rem_u_s(GP, i(28))
	if qF != 0 {
		goto s8
	}
	GQ = 0
s9:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4))) = GQ
	GR = 588
	GS = base.I32_div_u_s(GP, GR)
	*I(p.Add(a, v(u(d))+148)) = GS | 4352
	abO = base.I32_div_u_s((GO-GS*GR)&65535, i(28))
	*I(p.Add(a, v(u(d))+152)) = abO + 4449
	GT = d + 72
	if qF != 0 {
		goto ta
	}
	in = 2
tb:
	abP = *I(p.Add(a, base.MemoryEA(m, v(u(GT)), 20, 4)))
	abQ = *I(p.Add(a, base.MemoryEA(m, v(u(abP)), 20, 4)))
	qG = d + 148
	f1 = d + 100
	GU = in
tc:
	GV = *I(p.Add(a, base.MemoryEA(m, v(u(qG)), 0, 4)))
	GW = 6
	abR = *I(p.Add(a, base.MemoryEA(m, v(u(abQ+i(u(GV)>>(uint(GW)%32))&67108860)), 0, 4)))
	qH = abR + GV&255<<1
	abS = i(*H(p.Add(a, base.MemoryEA(m, v(u(qH)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(f1+-4)), 0, 2))) = h(abS)
	abT = i(*H(p.Add(a, base.MemoryEA(m, v(u(qH)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(f1+-2)), 0, 2))) = h(abT)
	abU = i(*H(p.Add(a, base.MemoryEA(m, v(u(qH)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(f1)), 0, 2))) = h(abU)
	GX = GU + -1
	if GX != 0 {
		qG = qG + 4
		f1 = f1 + GW
		GU = GX
		goto tc
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(GT)), 42, 2))) = h(in)
	G1 = in + -1
td:
	*I(p.Add(a, v(u(d))+124)) = G1
	*I(p.Add(a, v(u(d))+80)) = 3
	G2 = *I(p.Add(a, v(u(d))+72))
	G3 = G2 << 1
	*I(p.Add(a, v(u(d))+76)) = EL + G3
	abX = i(*H(p.Add(a, base.MemoryEA(m, v(u(EM+G3)), 0, 2))))
	L = abX
	au = G2
	goto v
X:
	if GD&1 == 0 {
		goto fF
	}
	GL = Fn65415(m, d+72, l, d+148)
	a = m.M
	abF = m.ExcPending
	if abF != 0 {
		goto a
	}
	if GL == 0 {
		goto fF
	}
	abG = i(*H(p.Add(a, base.MemoryEA(m, v(u(GL)), 0, 2))))
	abH = *I(p.Add(a, v(u(d))+72))
	L = abG
	au = abH
	goto v
sP:
	ec = GG + GF
	goto sQ
sR:
	qw = qs + (qu ^ -1)
	goto sS
sU:
	dj = GI + GH
	goto sV
sW:
	qD = qA + (qB ^ -1)
	goto sX
sY:
	GJ = dj + 30
	goto sZ
cG:
	*I(p.Add(a, v(u(d))+116)) = 0
	abE = i(*H(p.Add(a, base.MemoryEA(m, v(u(dj+eb<<1+28)), 0, 2))))
	L = abE
	au = eb
	goto v
fF:
	*I(p.Add(a, v(u(d))+116)) = l
	goto fy
fG:
	G9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(qM)), 0, 2))))
	if G9 == 0 {
		eb = qN
		goto sM
	}
	goto s2
s6:
	*I(p.Add(a, v(u(d))+80)) = 768
	G4 = GN + l&255<<1
	G5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(G4)), 0, 2))))
	*I(p.Add(a, v(u(d))+124)) = G5
	G6 = *I(p.Add(a, v(u(d))+72))
	G7 = G4 + G6<<9 + 512
	*I(p.Add(a, v(u(d))+76)) = G7
	qM = G7
	G8 = G5 + -1
	qN = G6
	goto fG
s7:
	if 6911 < u(l+-94208) {
		goto te
	}
	abV = l + 4096 | 32768
	*H(p.Add(a, v(u(d))+102)) = h(abV)
	ce = 64256
cH:
	if GM != 15995908 {
		GZ = ce
		goto tf
	}
	switch ce + -64384 {
	case 0:
		goto tg
	case 1, 2, 3:
		goto th
	case 4:
		goto ti
	case 5:
		goto tj
	default:
	}
	switch ce + -64320 {
	case 0:
		goto tk
	case 1:
		goto tl
	default:
	}
	if ce == 64256 {
		dk = 63009
		goto a8
	}
th:
	dk = ce + -1438
a8:
	GZ = dk & 65535
tf:
	*I(p.Add(a, v(u(d))+104)) = 0
	*I(p.Add(a, v(u(d))+98)) = 131104
	*H(p.Add(a, v(u(d))+96)) = h(GZ)
	G1 = 1
	goto td
s5:
	*I(p.Add(a, v(u(d))+124)) = 0
	*I(p.Add(a, v(u(d))+76)) = 14050636
	qI = 8
	qJ = 3
	if u(l+-12449) < 90 {
		L = qI
		au = qJ
		goto v
	}
	if u(l+-65382) < 56 {
		L = qI
		au = qJ
		goto v
	}
	if u(l+-12540) < 3 {
		L = qI
		au = qJ
		goto v
	}
	GY = 2
	qK = 3
	if u(l+-12353) < 86 {
		L = GY
		au = qK
		goto v
	}
	if u(l+-12445) < 2 {
		L = GY
		au = qK
		goto v
	}
	qM = 14050636
	G8 = -1
	qN = qK
	goto fG
s4:
	abK = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 134, 1))))
	if abK != 0 {
		goto b5
	}
	if u(l+-12449) < 90 {
		goto bo
	}
	if u(l+-65382) < 56 {
		goto bo
	}
	if u(l+-12541) < 2 {
		goto bo
	}
	if u(l+-12353) < 86 {
		goto bo
	}
	if l == 12540 {
		goto bo
	}
	if 1 < u(l+-12445) {
		goto b5
	}
bo:
	abL = 1
	*B(p.Add(a, v(u(d))+134)) = b(abL)
	goto b5
s8:
	GQ = qF + 4519
	goto s9
ta:
	in = 3
	goto tb
te:
	abW = l | 32768
	*H(p.Add(a, v(u(d))+102)) = h(abW)
	qL = i(u(l) >> 15)
	if u(l+-178208) < 5762 {
		goto b6
	}
	if u(l+-177984) < 222 {
		goto b6
	}
	if u(l+-173824) < 4149 {
		goto b6
	}
	if u(l+-13312) < 6582 {
		goto b6
	}
	if 42710 < u(l+-131072) {
		goto tm
	}
b6:
	ce = qL | 64384
	goto cH
tm:
	if u(l+-19968) < 20950 {
		goto tn
	}
	if 27 < u(l+-64014) {
		goto to
	}
tn:
	ce = qL | 64320
	goto cH
to:
	ce = qL | 64448
	goto cH
tj:
	dk = 48579
	goto a8
ti:
	dk = 48578
	goto a8
tg:
	dk = 48577
	goto a8
tl:
	dk = 48576
	goto a8
tk:
	dk = 48575
	goto a8
fA:
	dl = L
	ch = au
	goto a7
tp:
	cg = L
	goto aD
fC:
	Hh = Hc + -1
	if Hh != 0 {
		f2 = f2 + 8
		Hc = Hh
		goto s0
	}
	goto tp
fD:
	cg = L - Hd + He
	goto aD
s1:
	ip = *I(p.Add(a, v(u(d))+72))
	aca = *I(p.Add(a, v(u(d))+120))
	acb = *I(p.Add(a, base.MemoryEA(m, v(u(aca)), 32, 4)))
	acc = *I(p.Add(a, base.MemoryEA(m, v(u(acb)), 8, 4)))
	if acc != 1 {
		dl = aT
		ch = ip
		goto a7
	}
	if 31 < u(aT) {
		dl = aT
		ch = ip
		goto a7
	}
	if ip != 2 {
		dl = aT
		ch = ip
		goto a7
	}
	if 29 < u(aT) {
		goto fH
	}
	if i(1)<<(uint(aT)%32)&537288448 == 0 {
		goto fH
	}
	Hi = aT | 256
tq:
	dl = Hi
	ch = 2
	goto a7
fH:
	Hi = aT | 768
	goto tq
rU:
	Ho = Z - fY
	goto rV
tr:
	if u(ej) <= u(bh) {
		goto ts
	}
	JT = -1
tt:
	X = JT
	Y = e
	goto b
g:
	If = iv + 1
	*I(p.Add(a, v(u(e))+72)) = If
	if 2 < u(If) {
		am = -1
		goto w
	}
	ac8 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 4)))
	*I(p.Add(a, v(u(e))+84)) = ac8
	am = 0
	goto w
tu:
	acS = i(*H(p.Add(a, base.MemoryEA(m, v(u(HM)), 0, 2))))
	ef = acS
	goto br
fZ:
	*I(p.Add(a, v(u(e))+124)) = qR + -1
	*I(p.Add(a, v(u(e))+76)) = iu + Hv
	ef = Hw
	goto br
tv:
	*I(p.Add(a, v(u(e))+124)) = H4 + -1
	*I(p.Add(a, v(u(e))+76)) = rd + 2048
	ef = H6
	goto br
f1:
	if 4294967279 < u(f4) {
		goto tw
	}
	if u(iw) < u(bi+3) {
		goto g
	}
	qT = i(*H(p.Add(a, base.MemoryEA(m, v(u(bi)), 1, 2))))
	if qT&49344 != 32896 {
		goto g
	}
	Hz = ix << 12 & 61440
	qU = Hz | qT<<6&4032
	if u(qU) < 2048 {
		goto g
	}
	HA = qU | i(u(qT)>>8)&63
	HB = 3
	if u(qU) < 55296 {
		C = HA
		f5 = HB
		goto bq
	}
	if 57344 <= u(Hz) {
		C = HA
		f5 = HB
		goto bq
	}
	goto g
tw:
	if u(iw) < u(bi+4) {
		goto g
	}
	iy = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	if iy&-1061109512 != -2139062032 {
		goto g
	}
	HC = 4
	HD = iy<<(uint(HC)%32)&258048 | ix<<18&1835008
	if u(HD+-1114112) <= 4293918719 {
		goto g
	}
	C = i(u(iy)>>10)&4032 | i(u(iy)>>24)&63 | HD
	f5 = HC
	goto bq
cP:
	acE = *I(p.Add(a, base.MemoryEA(m, v(u(HO)), 20, 4)))
	HP = *I(p.Add(a, base.MemoryEA(m, v(u(acE+i(u(C)>>6)&32764)), 0, 4)))
	if HP != 0 {
		goto tx
	}
	if u(C+-55216) < 4294956112 {
		goto ty
	}
	HQ = C + 21504
	HR = HQ & 65535
	q9 = base.I32_rem_u_s(HR, i(28))
	if q9 != 0 {
		goto tz
	}
	HS = 0
tA:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4))) = HS
	HT = 588
	HU = base.I32_div_u_s(HR, HT)
	*I(p.Add(a, v(u(e))+148)) = HU | 4352
	acF = base.I32_div_u_s((HQ-HU*HT)&65535, i(28))
	*I(p.Add(a, v(u(e))+152)) = acF + 4449
	HV = e + 72
	if q9 != 0 {
		goto tB
	}
	iz = 2
tC:
	acG = *I(p.Add(a, base.MemoryEA(m, v(u(HV)), 20, 4)))
	acH = *I(p.Add(a, base.MemoryEA(m, v(u(acG)), 20, 4)))
	ra = e + 148
	f7 = e + 100
	HW = iz
tD:
	HX = *I(p.Add(a, base.MemoryEA(m, v(u(ra)), 0, 4)))
	HY = 6
	acI = *I(p.Add(a, base.MemoryEA(m, v(u(acH+i(u(HX)>>(uint(HY)%32))&67108860)), 0, 4)))
	rb = acI + HX&255<<1
	acJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(rb)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(f7+-4)), 0, 2))) = h(acJ)
	acK = i(*H(p.Add(a, base.MemoryEA(m, v(u(rb)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(f7+-2)), 0, 2))) = h(acK)
	acL = i(*H(p.Add(a, base.MemoryEA(m, v(u(rb)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(f7)), 0, 2))) = h(acL)
	HZ = HW + -1
	if HZ != 0 {
		ra = ra + 4
		f7 = f7 + HY
		HW = HZ
		goto tD
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(HV)), 42, 2))) = h(iz)
	H1 = iz + -1
tE:
	*I(p.Add(a, v(u(e))+124)) = H1
	*I(p.Add(a, v(u(e))+80)) = 3
	acQ = *I(p.Add(a, v(u(e))+72))
	H2 = acQ << 1
	*I(p.Add(a, v(u(e))+76)) = Hs + H2
	acR = i(*H(p.Add(a, base.MemoryEA(m, v(u(Ht+H2)), 0, 2))))
	ef = acR
	goto br
A:
	if HF&1 == 0 {
		HN = ed
		goto tF
	}
	HM = Fn65415(m, e+72, C, e+148)
	a = m.M
	acC = m.ExcPending
	if acC != 0 {
		goto a
	}
	if HM != 0 {
		goto tu
	}
	acD = *I(p.Add(a, v(u(e))+92))
	HN = acD
tF:
	*I(p.Add(a, v(u(e))+116)) = C
	HO = HN
	goto cP
f3:
	ee = HI + HH
	goto f4
f5:
	q1 = qX + (qZ ^ -1)
	goto f6
f8:
	dm = HK + HJ
	goto f9
ga:
	q8 = q5 + (q6 ^ -1)
	goto gb
gc:
	HL = dm + 30
	goto gd
tx:
	*I(p.Add(a, v(u(e))+80)) = 768
	H3 = HP + C&255<<1
	H4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(H3)), 0, 2))))
	*I(p.Add(a, v(u(e))+124)) = H4
	H5 = *I(p.Add(a, v(u(e))+72))
	rd = H3 + H5<<9
	*I(p.Add(a, v(u(e))+76)) = rd + 512
	H6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(rd)), 512, 2))))
	if H6 == 0 {
		iv = H5
		goto f0
	}
	goto tv
ty:
	if 6911 < u(C+-94208) {
		goto tG
	}
	acM = C + 4096 | 32768
	*H(p.Add(a, v(u(e))+102)) = h(acM)
	cj = 64256
cI:
	acO = *I(p.Add(a, v(u(e))+120))
	acP = *I(p.Add(a, base.MemoryEA(m, v(u(acO)), 32, 4)))
	if acP != 15995908 {
		H0 = cj
		goto tH
	}
	switch cj + -64384 {
	case 0:
		goto tI
	case 1, 2, 3:
		goto tJ
	case 4:
		goto tK
	case 5:
		goto tL
	default:
	}
	switch cj + -64320 {
	case 0:
		goto tM
	case 1:
		goto tN
	default:
	}
	if cj == 64256 {
		dn = 63009
		goto a9
	}
tJ:
	dn = cj + -1438
a9:
	H0 = dn & 65535
tH:
	*I(p.Add(a, v(u(e))+104)) = 0
	*I(p.Add(a, v(u(e))+98)) = 131104
	*H(p.Add(a, v(u(e))+96)) = h(H0)
	H1 = 1
	goto tE
tz:
	HS = q9 + 4519
	goto tA
tB:
	iz = 3
	goto tC
tG:
	acN = C | 32768
	*H(p.Add(a, v(u(e))+102)) = h(acN)
	rc = i(u(C) >> 15)
	if u(C+-178208) < 5762 {
		goto b7
	}
	if u(C+-177984) < 222 {
		goto b7
	}
	if u(C+-173824) < 4149 {
		goto b7
	}
	if u(C+-13312) < 6582 {
		goto b7
	}
	if 42710 < u(C+-131072) {
		goto tO
	}
b7:
	cj = rc | 64384
	goto cI
tO:
	if u(C+-19968) < 20950 {
		goto tP
	}
	if 27 < u(C+-64014) {
		goto tQ
	}
tP:
	cj = rc | 64320
	goto cI
tQ:
	cj = rc | 64448
	goto cI
tL:
	dn = 48579
	goto a9
tK:
	dn = 48578
	goto a9
tI:
	dn = 48577
	goto a9
tN:
	dn = 48576
	goto a9
tM:
	dn = 48575
	goto a9
tR:
	cl = aU
	goto aa
cR:
	Ie = H9 + -1
	if Ie != 0 {
		f9 = f9 + 8
		H9 = Ie
		goto ge
	}
	goto tR
cS:
	cl = aU - Ia + Ib
	goto aa
cT:
	am = aV | 768
	goto w
h:
	adS = *I(p.Add(a, u(e)))
	I0 = adS + 1
	*I(p.Add(a, u(e))) = I0
	if 2 < u(I0) {
		av = -1
		goto x
	}
	adT = *I(p.Add(a, v(u(e))+56))
	*I(p.Add(a, v(u(e))+12)) = adT
	av = 0
	goto x
tS:
	adC = i(*H(p.Add(a, base.MemoryEA(m, v(u(Iz)), 0, 2))))
	ei = adC
	goto bt
gg:
	*I(p.Add(a, v(u(e))+52)) = rf + -1
	*I(p.Add(a, v(u(e))+4)) = iB + Ih
	ei = Ii
	goto bt
tT:
	*I(p.Add(a, v(u(e))+52)) = IQ + -1
	*I(p.Add(a, v(u(e))+4)) = rB + 2048
	ei = IR
	goto bt
gh:
	if 4294967279 < u(ga) {
		goto tU
	}
	if u(iC) < u(bj+3) {
		goto h
	}
	rh = i(*H(p.Add(a, base.MemoryEA(m, v(u(bj)), 1, 2))))
	if rh&49344 != 32896 {
		goto h
	}
	Il = iD << 12 & 61440
	ri = Il | rh<<6&4032
	if u(ri) < 2048 {
		goto h
	}
	Im = ri | i(u(rh)>>8)&63
	In = 3
	if u(ri) < 55296 {
		D = Im
		gb = In
		goto bs
	}
	if 57344 <= u(Il) {
		D = Im
		gb = In
		goto bs
	}
	goto h
tU:
	if u(iC) < u(bj+4) {
		goto h
	}
	iE = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	if iE&-1061109512 != -2139062032 {
		goto h
	}
	Io = 4
	Ip = iE<<(uint(Io)%32)&258048 | iD<<18&1835008
	if u(Ip+-1114112) <= 4293918719 {
		goto h
	}
	D = i(u(iE)>>10)&4032 | i(u(iE)>>24)&63 | Ip
	gb = Io
	goto bs
cV:
	adn = *I(p.Add(a, base.MemoryEA(m, v(u(IB)), 20, 4)))
	IC = *I(p.Add(a, base.MemoryEA(m, v(u(adn+i(u(D)>>6)&32764)), 0, 4)))
	if IC != 0 {
		goto tV
	}
	if u(D+-55216) < 4294956112 {
		goto tW
	}
	ID = D + 21504
	IE = ID & 65535
	rx = base.I32_rem_u_s(IE, i(28))
	if rx != 0 {
		goto tX
	}
	IF = 0
tY:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4))) = IF
	IG = 588
	IH = base.I32_div_u_s(IE, IG)
	*I(p.Add(a, v(u(e))+148)) = IH | 4352
	ado = base.I32_div_u_s((ID-IH*IG)&65535, i(28))
	*I(p.Add(a, v(u(e))+152)) = ado + 4449
	if rx != 0 {
		goto tZ
	}
	iF = 2
t0:
	adp = *I(p.Add(a, v(u(e))+20))
	adq = *I(p.Add(a, base.MemoryEA(m, v(u(adp)), 20, 4)))
	ry = e + 148
	gd = e + 28
	II = iF
t1:
	IJ = *I(p.Add(a, base.MemoryEA(m, v(u(ry)), 0, 4)))
	IK = 6
	adr = *I(p.Add(a, base.MemoryEA(m, v(u(adq+i(u(IJ)>>(uint(IK)%32))&67108860)), 0, 4)))
	rz = adr + IJ&255<<1
	ads = i(*H(p.Add(a, base.MemoryEA(m, v(u(rz)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(gd+-4)), 0, 2))) = h(ads)
	adt = i(*H(p.Add(a, base.MemoryEA(m, v(u(rz)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(gd+-2)), 0, 2))) = h(adt)
	adu = i(*H(p.Add(a, base.MemoryEA(m, v(u(rz)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(gd)), 0, 2))) = h(adu)
	IL = II + -1
	if IL != 0 {
		ry = ry + 4
		gd = gd + IK
		II = IL
		goto t1
	}
	*H(p.Add(a, v(u(e))+42)) = h(iF)
	IN = iF + -1
t2:
	*I(p.Add(a, v(u(e))+52)) = IN
	*I(p.Add(a, v(u(e))+8)) = 3
	adz = *I(p.Add(a, u(e)))
	IO = adz << 1
	*I(p.Add(a, v(u(e))+4)) = acm + IO
	adA = i(*H(p.Add(a, base.MemoryEA(m, v(u(aco+IO)), 0, 2))))
	ei = adA
	goto bt
B:
	if Ir&1 == 0 {
		IA = eg
		goto t3
	}
	Iz = Fn65415(m, e, D, e+148)
	a = m.M
	adl = m.ExcPending
	if adl != 0 {
		goto a
	}
	if Iz != 0 {
		goto tS
	}
	adm = *I(p.Add(a, v(u(e))+20))
	IA = adm
t3:
	*I(p.Add(a, v(u(e))+44)) = D
	IB = IA
	goto cV
gj:
	eh = Iu + It
	goto gk
gl:
	rp = rl + (rn ^ -1)
	goto gm
gp:
	do = Iw + Iv
	goto gq
gr:
	rw = rt + (ru ^ -1)
	goto gs
gt:
	Iy = do + 30
	goto gu
tV:
	*I(p.Add(a, v(u(e))+8)) = 768
	IP = IC + D&255<<1
	IQ = i(*H(p.Add(a, base.MemoryEA(m, v(u(IP)), 0, 2))))
	*I(p.Add(a, v(u(e))+52)) = IQ
	adB = *I(p.Add(a, u(e)))
	rB = IP + adB<<9
	*I(p.Add(a, v(u(e))+4)) = rB + 512
	IR = i(*H(p.Add(a, base.MemoryEA(m, v(u(rB)), 512, 2))))
	if IR == 0 {
		goto cU
	}
	goto tT
tW:
	if 6911 < u(D+-94208) {
		goto t4
	}
	adv = D + 4096 | 32768
	*H(p.Add(a, v(u(e))+30)) = h(adv)
	cm = 64256
cJ:
	adx = *I(p.Add(a, v(u(e))+48))
	ady = *I(p.Add(a, base.MemoryEA(m, v(u(adx)), 32, 4)))
	if ady != 15995908 {
		IM = cm
		goto t5
	}
	switch cm + -64384 {
	case 0:
		goto t6
	case 1, 2, 3:
		goto t7
	case 4:
		goto t8
	case 5:
		goto t9
	default:
	}
	switch cm + -64320 {
	case 0:
		goto ua
	case 1:
		goto ub
	default:
	}
	if cm == 64256 {
		dp = 63009
		goto ba
	}
t7:
	dp = cm + -1438
ba:
	IM = dp & 65535
t5:
	*I(p.Add(a, v(u(e))+32)) = 0
	*I(p.Add(a, v(u(e))+26)) = 131104
	*H(p.Add(a, v(u(e))+24)) = h(IM)
	IN = 1
	goto t2
tX:
	IF = rx + 4519
	goto tY
tZ:
	iF = 3
	goto t0
t4:
	adw = D | 32768
	*H(p.Add(a, v(u(e))+30)) = h(adw)
	rA = i(u(D) >> 15)
	if u(D+-178208) < 5762 {
		goto b8
	}
	if u(D+-177984) < 222 {
		goto b8
	}
	if u(D+-173824) < 4149 {
		goto b8
	}
	if u(D+-13312) < 6582 {
		goto b8
	}
	if 42710 < u(D+-131072) {
		goto uc
	}
b8:
	cm = rA | 64384
	goto cJ
uc:
	if u(D+-19968) < 20950 {
		goto ud
	}
	if 27 < u(D+-64014) {
		goto ue
	}
ud:
	cm = rA | 64320
	goto cJ
ue:
	cm = rA | 64448
	goto cJ
t9:
	dp = 48579
	goto ba
t8:
	dp = 48578
	goto ba
t6:
	dp = 48577
	goto ba
ub:
	dp = 48576
	goto ba
ua:
	dp = 48575
	goto ba
uf:
	cn = aW
	goto ab
cX:
	IZ = IU + -1
	if IZ != 0 {
		gf = gf + 8
		IU = IZ
		goto gv
	}
	goto uf
cY:
	cn = aW - IV + IW
	goto ab
cZ:
	av = aX | 768
	goto x
c1:
	if u(I2) <= u(bh) {
		goto tr
	}
	if ach == 0 {
		eB = e
		goto aG
	}
	rE = ej
ug:
	I3 = *I(p.Add(a, v(u(e))+124))
	if I3 == 0 {
		goto uh
	}
	adU = *I(p.Add(a, v(u(e))+80))
	I4 = adU << 1
	adV = *I(p.Add(a, v(u(e))+76))
	iI = adV
	rF = I3
ui:
	I5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(iI)), 0, 2))))
	if I5 != 0 {
		goto uj
	}
	I6 = iI + I4
	rG = rF + -1
	if rG != 0 {
		iI = I6
		rF = rG
		goto ui
	}
	*I(p.Add(a, v(u(e))+124)) = rG
	*I(p.Add(a, v(u(e))+76)) = I6
uh:
	gg = rE
uk:
	bk = *I(p.Add(a, v(u(e))+84))
	iJ = *I(p.Add(a, v(u(e))+88))
	if u(iJ) <= u(bk) {
		goto p
	}
	gh = i(*S(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 1))))
	iK = gh & 255
	if -1 < gh {
		E = iK
		gi = 1
		goto b9
	}
	if 4294967263 < u(gh) {
		goto ul
	}
	if u(gh) < 4294967234 {
		goto p
	}
	if u(iJ) < u(bk+2) {
		goto p
	}
	I7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk)), 1, 1))))
	if I7&192 != 128 {
		goto p
	}
	E = I7&63 | iK<<6&1984
	gi = 2
b9:
	*I(p.Add(a, v(u(e))+84)) = bk + gi
	ek = *I(p.Add(a, v(u(e))+92))
	adW = i(*B(p.Add(a, base.MemoryEA(m, v(u(ek)), 24, 1))))
	if adW != 1 {
		Jn = ek
		goto fI
	}
	Jd = *I(p.Add(a, base.MemoryEA(m, v(u(ek)), 32, 4)))
	Je = i(*S(p.Add(a, base.MemoryEA(m, v(u(Jd+E&4095)), 0, 1))))
	if -1 < Je {
		goto Y
	}
	gj = *I(p.Add(a, v(u(e))+116))
	adX = i(*B(p.Add(a, base.MemoryEA(m, v(u(Jd+gj&4095)), 0, 1))))
	if adX&64 == 0 {
		goto Y
	}
	Jf = *I(p.Add(a, v(u(ek))+28))
	rJ = *I(p.Add(a, base.MemoryEA(m, v(u(Jf)), 0, 4)))
	rK = *I(p.Add(a, base.MemoryEA(m, v(u(Jf)), 4, 4)))
	if rJ == rK {
		goto Y
	}
	adY = base.I32_div_s(rK-rJ, i(84))
	rL = adY
	rM = rJ
um:
	rN = i(u(rL) >> 1)
	Jg = 84
	Jh = rM + rN*Jg
	rO = *I(p.Add(a, base.MemoryEA(m, v(u(Jh)), 0, 4)))
	adZ = base.B2i32(u(rO) < u(E))
	if u(rO) < u(E) {
		goto un
	}
	el = rM
uo:
	if u(rO) < u(E) {
		goto up
	}
	rP = rN
uq:
	if rP != 0 {
		rL = rP
		rM = el
		goto um
	}
	if el == rK {
		goto Y
	}
	ad0 = *I(p.Add(a, base.MemoryEA(m, v(u(el)), 0, 4)))
	if ad0 != E {
		goto Y
	}
	rQ = *I(p.Add(a, base.MemoryEA(m, v(u(el)), 16, 4)))
	rR = *I(p.Add(a, base.MemoryEA(m, v(u(el)), 20, 4)))
	if rQ == rR {
		goto Y
	}
	ad1 = base.I32_div_s(rR-rQ, i(84))
	rS = rQ
	rT = ad1
ur:
	rU = i(u(rT) >> 1)
	Ji = 84
	Jj = rS + rU*Ji
	rV = *I(p.Add(a, base.MemoryEA(m, v(u(Jj)), 0, 4)))
	ad2 = base.B2i32(u(rV) < u(gj))
	if u(rV) < u(gj) {
		goto us
	}
	dq = rS
ut:
	if u(rV) < u(gj) {
		goto uu
	}
	rW = rU
uv:
	if rW != 0 {
		rS = dq
		rT = rW
		goto ur
	}
	if dq == rR {
		goto Y
	}
	ad3 = *I(p.Add(a, base.MemoryEA(m, v(u(dq)), 0, 4)))
	if ad3 != gj {
		goto Y
	}
	ad4 = *I(p.Add(a, u(ek)))
	if ad4 != 2 {
		goto uw
	}
	*I(p.Add(a, v(u(e))+124)) = 7
	Jk = dq + gg<<1 + 34
ux:
	*I(p.Add(a, v(u(e))+116)) = 0
	*I(p.Add(a, v(u(e))+80)) = 3
	*I(p.Add(a, v(u(e))+76)) = Jk
	ad5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(dq+gg<<1)), 28, 2))))
	em = ad5
	en = gg
ca:
	iN = em & 65535
	if iN == 0 {
		goto fJ
	}
	aen = *I(p.Add(a, v(u(e))+120))
	r3 = *I(p.Add(a, base.MemoryEA(m, v(u(aen)), 32, 4)))
	if r3 == 0 {
		goto fJ
	}
	aeo = *I(p.Add(a, base.MemoryEA(m, v(u(r3)), 0, 4)))
	if aeo == 0 {
		aZ = iN
		goto fK
	}
	if en != 0 {
		aZ = iN
		goto fK
	}
	cp = e + 72
	aY = em & 65535
	aep = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 48, 4)))
	JG = *I(p.Add(a, base.MemoryEA(m, v(u(aep)), 32, 4)))
	if JG == 15995908 {
		cq = aY
		goto aE
	}
	if u(aY) < 7239 {
		cq = aY
		goto aE
	}
	iO = *I(p.Add(a, base.MemoryEA(m, v(u(JG)), 0, 4)))
	aeq = i(*H(p.Add(a, base.MemoryEA(m, v(u(iO)), 84, 2))))
	if u(aeq) < u(aY) {
		cq = aY
		goto aE
	}
	JH = *I(p.Add(a, v(u(iO))+80))
	if JH < 1 {
		cq = aY
		goto aE
	}
	gl = iO + 20
	JI = JH
uy:
	JJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(gl+-4)), 0, 2))))
	if u(aY) < u(JJ) {
		goto fL
	}
	aer = i(*H(p.Add(a, base.MemoryEA(m, v(u(gl+-2)), 0, 2))))
	if u(aer) < u(aY) {
		goto fL
	}
	JK = i(*H(p.Add(a, base.MemoryEA(m, v(u(gl)), 0, 2))))
	if iO != 15995968 {
		goto fM
	}
	if JK&65535 != 0 {
		goto fM
	}
	aes = i(*B(p.Add(a, base.MemoryEA(m, v(u(cp)), 61, 1))))
	JL = (aes ^ -1) & 1
	*B(p.Add(a, v(u(cp))+61)) = b(JL)
	if JL != 0 {
		cq = aY
		goto aE
	}
	aet = *I(p.Add(a, v(u(cp))+52))
	JM = 1
	*I(p.Add(a, v(u(cp))+52)) = aet + JM
	aeu = *I(p.Add(a, v(u(cp))+4))
	aev = *I(p.Add(a, v(u(cp))+8))
	*I(p.Add(a, v(u(cp))+4)) = aeu - aev<<(uint(JM)%32)
	cq = 64390
aE:
	aZ = cq & 65535
fK:
	aew = *I(p.Add(a, base.MemoryEA(m, v(u(r3)), 8, 4)))
	if aew != 0 {
		goto uz
	}
	aex = *I(p.Add(a, v(u(e))+72))
	cr = aex
	ds = aZ
bb:
	if cr == bh {
		rE = bh
		goto ug
	}
	JP = iH
	JQ = cr
	JR = ds
	goto gx
c0:
	I1 = *I(p.Add(a, u(e)))
	if ej == I1 {
		r5 = e
		r6 = av
		r7 = am
		goto c2
	}
	I2 = I1
	iH = av
	goto c1
p:
	r4 = gg + 1
	*I(p.Add(a, v(u(e))+72)) = r4
	if u(r4) <= 2 {
		goto uA
	}
	r5 = e
	r6 = iH
	r7 = -1
	goto c2
uB:
	ael = i(*H(p.Add(a, base.MemoryEA(m, v(u(Jl)), 0, 2))))
	aem = *I(p.Add(a, v(u(e))+72))
	em = ael
	en = aem
	goto ca
uj:
	*I(p.Add(a, v(u(e))+124)) = rF + -1
	*I(p.Add(a, v(u(e))+76)) = iI + I4
	em = I5
	en = rE
	goto ca
uC:
	*I(p.Add(a, v(u(e))+124)) = JE + -1
	*I(p.Add(a, v(u(e))+76)) = r2 + 2048
	em = JF
	en = r1
	goto ca
ul:
	if 4294967279 < u(gh) {
		goto uD
	}
	if u(iJ) < u(bk+3) {
		goto p
	}
	rH = i(*H(p.Add(a, base.MemoryEA(m, v(u(bk)), 1, 2))))
	if rH&49344 != 32896 {
		goto p
	}
	I8 = iK << 12 & 61440
	rI = I8 | rH<<6&4032
	if u(rI) < 2048 {
		goto p
	}
	I9 = rI | i(u(rH)>>8)&63
	Ja = 3
	if u(rI) < 55296 {
		E = I9
		gi = Ja
		goto b9
	}
	if 57344 <= u(I8) {
		E = I9
		gi = Ja
		goto b9
	}
	goto p
uD:
	if u(iJ) < u(bk+4) {
		goto p
	}
	iL = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	if iL&-1061109512 != -2139062032 {
		goto p
	}
	Jb = 4
	Jc = iL<<(uint(Jb)%32)&258048 | iK<<18&1835008
	if u(Jc+-1114112) <= 4293918719 {
		goto p
	}
	E = i(u(iL)>>10)&4032 | i(u(iL)>>24)&63 | Jc
	gi = Jb
	goto b9
fI:
	ad8 = *I(p.Add(a, base.MemoryEA(m, v(u(Jn)), 20, 4)))
	Jo = *I(p.Add(a, base.MemoryEA(m, v(u(ad8+i(u(E)>>6)&32764)), 0, 4)))
	if Jo != 0 {
		goto uE
	}
	if u(E+-55216) < 4294956112 {
		goto uF
	}
	Jp = E + 21504
	Jq = Jp & 65535
	rX = base.I32_rem_u_s(Jq, i(28))
	if rX != 0 {
		goto uG
	}
	Jr = 0
uH:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4))) = Jr
	Js = 588
	Jt = base.I32_div_u_s(Jq, Js)
	*I(p.Add(a, v(u(e))+148)) = Jt | 4352
	ad9 = base.I32_div_u_s((Jp-Jt*Js)&65535, i(28))
	*I(p.Add(a, v(u(e))+152)) = ad9 + 4449
	Ju = e + 72
	if rX != 0 {
		goto uI
	}
	iM = 2
uJ:
	aea = *I(p.Add(a, base.MemoryEA(m, v(u(Ju)), 20, 4)))
	aeb = *I(p.Add(a, base.MemoryEA(m, v(u(aea)), 20, 4)))
	rY = e + 148
	gk = e + 100
	Jv = iM
uK:
	Jw = *I(p.Add(a, base.MemoryEA(m, v(u(rY)), 0, 4)))
	Jx = 6
	aec = *I(p.Add(a, base.MemoryEA(m, v(u(aeb+i(u(Jw)>>(uint(Jx)%32))&67108860)), 0, 4)))
	rZ = aec + Jw&255<<1
	aed = i(*H(p.Add(a, base.MemoryEA(m, v(u(rZ)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(gk+-4)), 0, 2))) = h(aed)
	aee = i(*H(p.Add(a, base.MemoryEA(m, v(u(rZ)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(gk+-2)), 0, 2))) = h(aee)
	aef = i(*H(p.Add(a, base.MemoryEA(m, v(u(rZ)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(gk)), 0, 2))) = h(aef)
	Jy = Jv + -1
	if Jy != 0 {
		rY = rY + 4
		gk = gk + Jx
		Jv = Jy
		goto uK
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(Ju)), 42, 2))) = h(iM)
	JA = iM + -1
uL:
	*I(p.Add(a, v(u(e))+124)) = JA
	*I(p.Add(a, v(u(e))+80)) = 3
	JB = *I(p.Add(a, v(u(e))+72))
	JC = JB << 1
	*I(p.Add(a, v(u(e))+76)) = Hs + JC
	aek = i(*H(p.Add(a, base.MemoryEA(m, v(u(Ht+JC)), 0, 2))))
	em = aek
	en = JB
	goto ca
Y:
	if Je&1 == 0 {
		Jm = ek
		goto uM
	}
	Jl = Fn65415(m, e+72, E, e+148)
	a = m.M
	ad6 = m.ExcPending
	if ad6 != 0 {
		goto a
	}
	if Jl != 0 {
		goto uB
	}
	ad7 = *I(p.Add(a, v(u(e))+92))
	Jm = ad7
uM:
	*I(p.Add(a, v(u(e))+116)) = E
	Jn = Jm
	goto fI
un:
	el = Jh + Jg
	goto uo
up:
	rP = rL + (rN ^ -1)
	goto uq
us:
	dq = Jj + Ji
	goto ut
uu:
	rW = rT + (rU ^ -1)
	goto uv
uw:
	Jk = dq + 30
	goto ux
uE:
	*I(p.Add(a, v(u(e))+80)) = 768
	JD = Jo + E&255<<1
	JE = i(*H(p.Add(a, base.MemoryEA(m, v(u(JD)), 0, 2))))
	*I(p.Add(a, v(u(e))+124)) = JE
	r1 = *I(p.Add(a, v(u(e))+72))
	r2 = JD + r1<<9
	*I(p.Add(a, v(u(e))+76)) = r2 + 512
	JF = i(*H(p.Add(a, base.MemoryEA(m, v(u(r2)), 512, 2))))
	if JF == 0 {
		gg = r1
		goto uk
	}
	goto uC
uF:
	if 6911 < u(E+-94208) {
		goto uN
	}
	aeg = E + 4096 | 32768
	*H(p.Add(a, v(u(e))+102)) = h(aeg)
	co = 64256
cK:
	aei = *I(p.Add(a, v(u(e))+120))
	aej = *I(p.Add(a, base.MemoryEA(m, v(u(aei)), 32, 4)))
	if aej != 15995908 {
		Jz = co
		goto uO
	}
	switch co + -64384 {
	case 0:
		goto uP
	case 1, 2, 3:
		goto uQ
	case 4:
		goto uR
	case 5:
		goto uS
	default:
	}
	switch co + -64320 {
	case 0:
		goto uT
	case 1:
		goto uU
	default:
	}
	if co == 64256 {
		dr = 63009
		goto bc
	}
uQ:
	dr = co + -1438
bc:
	Jz = dr & 65535
uO:
	*I(p.Add(a, v(u(e))+104)) = 0
	*I(p.Add(a, v(u(e))+98)) = 131104
	*H(p.Add(a, v(u(e))+96)) = h(Jz)
	JA = 1
	goto uL
uG:
	Jr = rX + 4519
	goto uH
uI:
	iM = 3
	goto uJ
uN:
	aeh = E | 32768
	*H(p.Add(a, v(u(e))+102)) = h(aeh)
	r0 = i(u(E) >> 15)
	if u(E+-178208) < 5762 {
		goto cb
	}
	if u(E+-177984) < 222 {
		goto cb
	}
	if u(E+-173824) < 4149 {
		goto cb
	}
	if u(E+-13312) < 6582 {
		goto cb
	}
	if 42710 < u(E+-131072) {
		goto uV
	}
cb:
	co = r0 | 64384
	goto cK
uV:
	if u(E+-19968) < 20950 {
		goto uW
	}
	if 27 < u(E+-64014) {
		goto uX
	}
uW:
	co = r0 | 64320
	goto cK
uX:
	co = r0 | 64448
	goto cK
uS:
	dr = 48579
	goto bc
uR:
	dr = 48578
	goto bc
uP:
	dr = 48577
	goto bc
uU:
	dr = 48576
	goto bc
uT:
	dr = 48575
	goto bc
fJ:
	cr = en
	ds = iN
	goto bb
uY:
	cq = aY
	goto aE
fL:
	JN = JI + -1
	if JN != 0 {
		gl = gl + 8
		JI = JN
		goto uy
	}
	goto uY
fM:
	cq = aY - JJ + JK
	goto aE
uz:
	iP = *I(p.Add(a, v(u(e))+72))
	aey = *I(p.Add(a, v(u(e))+120))
	aez = *I(p.Add(a, base.MemoryEA(m, v(u(aey)), 32, 4)))
	aeA = *I(p.Add(a, base.MemoryEA(m, v(u(aez)), 8, 4)))
	if aeA != 1 {
		cr = iP
		ds = aZ
		goto bb
	}
	if 31 < u(aZ) {
		cr = iP
		ds = aZ
		goto bb
	}
	if iP != 2 {
		cr = iP
		ds = aZ
		goto bb
	}
	if 29 < u(aZ) {
		goto fN
	}
	if i(1)<<(uint(aZ)%32)&537288448 == 0 {
		goto fN
	}
	JO = aZ | 256
uZ:
	cr = 2
	ds = JO
	goto bb
fN:
	JO = aZ | 768
	goto uZ
uA:
	aeB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 4)))
	*I(p.Add(a, v(u(e))+84)) = aeB
	cr = r4
	ds = 0
	goto bb
ts:
	JT = am - iH
	goto tt
u0:
	if u(ct) < u(eu) {
		goto u1
	}
	Mu = an - ev
u2:
	X = Mu
	Y = f
	goto b
i:
	KK = 1
	KL = iR + KK
	*I(p.Add(a, v(u(f))+72)) = KL
	if u(KK) < u(KL) {
		an = -1
		goto y
	}
	aft = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 4)))
	*I(p.Add(a, v(u(f))+84)) = aft
	an = 0
	goto y
u3:
	afd = i(*H(p.Add(a, base.MemoryEA(m, v(u(Kh)), 0, 2))))
	eq = afd
	goto bv
gD:
	*I(p.Add(a, v(u(f))+124)) = sc + -1
	*I(p.Add(a, v(u(f))+76)) = iQ + J0
	eq = J1
	goto bv
u4:
	*I(p.Add(a, v(u(f))+124)) = Kz + -1
	*I(p.Add(a, v(u(f))+76)) = sy + 2048
	eq = KB
	goto bv
gF:
	if 4294967279 < u(gn) {
		goto u5
	}
	if u(iS) < u(bl+3) {
		goto i
	}
	se = i(*H(p.Add(a, base.MemoryEA(m, v(u(bl)), 1, 2))))
	if se&49344 != 32896 {
		goto i
	}
	J4 = iT << 12 & 61440
	sf = J4 | se<<6&4032
	if u(sf) < 2048 {
		goto i
	}
	J5 = sf | i(u(se)>>8)&63
	J6 = 3
	if u(sf) < 55296 {
		F = J5
		gp = J6
		goto bu
	}
	if 57344 <= u(J4) {
		F = J5
		gp = J6
		goto bu
	}
	goto i
u5:
	if u(iS) < u(bl+4) {
		goto i
	}
	iU = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	if iU&-1061109512 != -2139062032 {
		goto i
	}
	J7 = 4
	J8 = iU<<(uint(J7)%32)&258048 | iT<<18&1835008
	if u(J8+-1114112) <= 4293918719 {
		goto i
	}
	F = i(u(iU)>>10)&4032 | i(u(iU)>>24)&63 | J8
	gp = J7
	goto bu
c4:
	aeZ = *I(p.Add(a, base.MemoryEA(m, v(u(Kj)), 20, 4)))
	Kk = *I(p.Add(a, base.MemoryEA(m, v(u(aeZ+i(u(F)>>6)&32764)), 0, 4)))
	if Kk != 0 {
		goto u6
	}
	if u(F+-55216) < 4294956112 {
		goto u7
	}
	Kl = F + 21504
	Km = Kl & 65535
	su = base.I32_rem_u_s(Km, i(28))
	if su != 0 {
		goto u8
	}
	Kn = 0
u9:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 156, 4))) = Kn
	Ko = 588
	Kp = base.I32_div_u_s(Km, Ko)
	*I(p.Add(a, v(u(f))+148)) = Kp | 4352
	ae0 = base.I32_div_u_s((Kl-Kp*Ko)&65535, i(28))
	*I(p.Add(a, v(u(f))+152)) = ae0 + 4449
	Kq = f + 72
	if su != 0 {
		goto va
	}
	iV = 2
vb:
	ae1 = *I(p.Add(a, base.MemoryEA(m, v(u(Kq)), 20, 4)))
	ae2 = *I(p.Add(a, base.MemoryEA(m, v(u(ae1)), 20, 4)))
	sv = f + 148
	gr = f + 100
	Kr = iV
vc:
	Ks = *I(p.Add(a, base.MemoryEA(m, v(u(sv)), 0, 4)))
	Kt = 6
	ae3 = *I(p.Add(a, base.MemoryEA(m, v(u(ae2+i(u(Ks)>>(uint(Kt)%32))&67108860)), 0, 4)))
	sw = ae3 + Ks&255<<1
	ae4 = i(*H(p.Add(a, base.MemoryEA(m, v(u(sw)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(gr+-4)), 0, 2))) = h(ae4)
	ae5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(sw)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(gr+-2)), 0, 2))) = h(ae5)
	ae6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(sw)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(gr)), 0, 2))) = h(ae6)
	Ku = Kr + -1
	if Ku != 0 {
		sv = sv + 4
		gr = gr + Kt
		Kr = Ku
		goto vc
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(Kq)), 42, 2))) = h(iV)
	Kw = iV + -1
vd:
	*I(p.Add(a, v(u(f))+124)) = Kw
	*I(p.Add(a, v(u(f))+80)) = 3
	afb = *I(p.Add(a, v(u(f))+72))
	Kx = afb << 1
	*I(p.Add(a, v(u(f))+76)) = JW + Kx
	afc = i(*H(p.Add(a, base.MemoryEA(m, v(u(JX+Kx)), 0, 2))))
	eq = afc
	goto bv
C:
	if Ka&1 == 0 {
		Ki = eo
		goto ve
	}
	Kh = Fn65415(m, f+72, F, f+148)
	a = m.M
	aeX = m.ExcPending
	if aeX != 0 {
		goto a
	}
	if Kh != 0 {
		goto u3
	}
	aeY = *I(p.Add(a, v(u(f))+92))
	Ki = aeY
ve:
	*I(p.Add(a, v(u(f))+116)) = F
	Kj = Ki
	goto c4
gH:
	ep = Kd + Kc
	goto gI
gJ:
	sm = si + (sk ^ -1)
	goto gK
gM:
	dt = Kf + Ke
	goto gN
gO:
	st = sq + (sr ^ -1)
	goto gP
gQ:
	Kg = dt + 30
	goto gR
u6:
	*I(p.Add(a, v(u(f))+80)) = 768
	Ky = Kk + F&255<<1
	Kz = i(*H(p.Add(a, base.MemoryEA(m, v(u(Ky)), 0, 2))))
	*I(p.Add(a, v(u(f))+124)) = Kz
	KA = *I(p.Add(a, v(u(f))+72))
	sy = Ky + KA<<9
	*I(p.Add(a, v(u(f))+76)) = sy + 512
	KB = i(*H(p.Add(a, base.MemoryEA(m, v(u(sy)), 512, 2))))
	if KB == 0 {
		iR = KA
		goto gE
	}
	goto u4
u7:
	if 6911 < u(F+-94208) {
		goto vf
	}
	ae7 = F + 4096 | 32768
	*H(p.Add(a, v(u(f))+102)) = h(ae7)
	cu = 64256
cL:
	ae9 = *I(p.Add(a, v(u(f))+120))
	afa = *I(p.Add(a, base.MemoryEA(m, v(u(ae9)), 32, 4)))
	if afa != 15995908 {
		Kv = cu
		goto vg
	}
	switch cu + -64384 {
	case 0:
		goto vh
	case 1, 2, 3:
		goto vi
	case 4:
		goto vj
	case 5:
		goto vk
	default:
	}
	switch cu + -64320 {
	case 0:
		goto vl
	case 1:
		goto vm
	default:
	}
	if cu == 64256 {
		du = 63009
		goto bd
	}
vi:
	du = cu + -1438
bd:
	Kv = du & 65535
vg:
	*I(p.Add(a, v(u(f))+104)) = 0
	*I(p.Add(a, v(u(f))+98)) = 131104
	*H(p.Add(a, v(u(f))+96)) = h(Kv)
	Kw = 1
	goto vd
u8:
	Kn = su + 4519
	goto u9
va:
	iV = 3
	goto vb
vf:
	ae8 = F | 32768
	*H(p.Add(a, v(u(f))+102)) = h(ae8)
	sx = i(u(F) >> 15)
	if u(F+-178208) < 5762 {
		goto cc
	}
	if u(F+-177984) < 222 {
		goto cc
	}
	if u(F+-173824) < 4149 {
		goto cc
	}
	if u(F+-13312) < 6582 {
		goto cc
	}
	if 42710 < u(F+-131072) {
		goto vn
	}
cc:
	cu = sx | 64384
	goto cL
vn:
	if u(F+-19968) < 20950 {
		goto vo
	}
	if 27 < u(F+-64014) {
		goto vp
	}
vo:
	cu = sx | 64320
	goto cL
vp:
	cu = sx | 64448
	goto cL
vk:
	du = 48579
	goto bd
vj:
	du = 48578
	goto bd
vh:
	du = 48577
	goto bd
vm:
	du = 48576
	goto bd
vl:
	du = 48575
	goto bd
vq:
	cw = a0
	goto ac
c6:
	KJ = KE + -1
	if KJ != 0 {
		gt = gt + 8
		KE = KJ
		goto gS
	}
	goto vq
c7:
	cw = a0 - KF + KG
	goto ac
c8:
	an = a1 | 768
	goto y
j:
	agd = *I(p.Add(a, u(f)))
	Lw = 1
	Lx = agd + Lw
	*I(p.Add(a, u(f))) = Lx
	if u(Lw) < u(Lx) {
		aw = -1
		goto z
	}
	age = *I(p.Add(a, v(u(f))+56))
	*I(p.Add(a, v(u(f))+12)) = age
	aw = 0
	goto z
vr:
	afX = i(*H(p.Add(a, base.MemoryEA(m, v(u(K5)), 0, 2))))
	et = afX
	goto bx
gU:
	*I(p.Add(a, v(u(f))+52)) = sA + -1
	*I(p.Add(a, v(u(f))+4)) = iX + KN
	et = KO
	goto bx
vs:
	*I(p.Add(a, v(u(f))+52)) = Lm + -1
	*I(p.Add(a, v(u(f))+4)) = sW + 2048
	et = Ln
	goto bx
gV:
	if 4294967279 < u(gu) {
		goto vt
	}
	if u(iY) < u(bm+3) {
		goto j
	}
	sC = i(*H(p.Add(a, base.MemoryEA(m, v(u(bm)), 1, 2))))
	if sC&49344 != 32896 {
		goto j
	}
	KR = iZ << 12 & 61440
	sD = KR | sC<<6&4032
	if u(sD) < 2048 {
		goto j
	}
	KS = sD | i(u(sC)>>8)&63
	KT = 3
	if u(sD) < 55296 {
		G = KS
		gv = KT
		goto bw
	}
	if 57344 <= u(KR) {
		G = KS
		gv = KT
		goto bw
	}
	goto j
vt:
	if u(iY) < u(bm+4) {
		goto j
	}
	i0 = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	if i0&-1061109512 != -2139062032 {
		goto j
	}
	KU = 4
	KV = i0<<(uint(KU)%32)&258048 | iZ<<18&1835008
	if u(KV+-1114112) <= 4293918719 {
		goto j
	}
	G = i(u(i0)>>10)&4032 | i(u(i0)>>24)&63 | KV
	gv = KU
	goto bw
da:
	afI = *I(p.Add(a, base.MemoryEA(m, v(u(K7)), 20, 4)))
	K8 = *I(p.Add(a, base.MemoryEA(m, v(u(afI+i(u(G)>>6)&32764)), 0, 4)))
	if K8 != 0 {
		goto vu
	}
	if u(G+-55216) < 4294956112 {
		goto vv
	}
	K9 = G + 21504
	La = K9 & 65535
	sS = base.I32_rem_u_s(La, i(28))
	if sS != 0 {
		goto vw
	}
	Lb = 0
vx:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 156, 4))) = Lb
	Lc = 588
	Ld = base.I32_div_u_s(La, Lc)
	*I(p.Add(a, v(u(f))+148)) = Ld | 4352
	afJ = base.I32_div_u_s((K9-Ld*Lc)&65535, i(28))
	*I(p.Add(a, v(u(f))+152)) = afJ + 4449
	if sS != 0 {
		goto vy
	}
	i1 = 2
vz:
	afK = *I(p.Add(a, v(u(f))+20))
	afL = *I(p.Add(a, base.MemoryEA(m, v(u(afK)), 20, 4)))
	sT = f + 148
	gx = f + 28
	Le = i1
vA:
	Lf = *I(p.Add(a, base.MemoryEA(m, v(u(sT)), 0, 4)))
	Lg = 6
	afM = *I(p.Add(a, base.MemoryEA(m, v(u(afL+i(u(Lf)>>(uint(Lg)%32))&67108860)), 0, 4)))
	sU = afM + Lf&255<<1
	afN = i(*H(p.Add(a, base.MemoryEA(m, v(u(sU)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(gx+-4)), 0, 2))) = h(afN)
	afO = i(*H(p.Add(a, base.MemoryEA(m, v(u(sU)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(gx+-2)), 0, 2))) = h(afO)
	afP = i(*H(p.Add(a, base.MemoryEA(m, v(u(sU)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(gx)), 0, 2))) = h(afP)
	Lh = Le + -1
	if Lh != 0 {
		sT = sT + 4
		gx = gx + Lg
		Le = Lh
		goto vA
	}
	*H(p.Add(a, v(u(f))+42)) = h(i1)
	Lj = i1 + -1
vB:
	*I(p.Add(a, v(u(f))+52)) = Lj
	*I(p.Add(a, v(u(f))+8)) = 3
	afU = *I(p.Add(a, u(f)))
	Lk = afU << 1
	*I(p.Add(a, v(u(f))+4)) = aeH + Lk
	afV = i(*H(p.Add(a, base.MemoryEA(m, v(u(aeJ+Lk)), 0, 2))))
	et = afV
	goto bx
D:
	if KX&1 == 0 {
		K6 = er
		goto vC
	}
	K5 = Fn65415(m, f, G, f+148)
	a = m.M
	afG = m.ExcPending
	if afG != 0 {
		goto a
	}
	if K5 != 0 {
		goto vr
	}
	afH = *I(p.Add(a, v(u(f))+20))
	K6 = afH
vC:
	*I(p.Add(a, v(u(f))+44)) = G
	K7 = K6
	goto da
gX:
	es = K0 + KZ
	goto gY
gZ:
	sK = sG + (sI ^ -1)
	goto g0
g2:
	dv = K2 + K1
	goto g3
g4:
	sR = sO + (sP ^ -1)
	goto g5
g6:
	K4 = dv + 30
	goto g7
vu:
	*I(p.Add(a, v(u(f))+8)) = 768
	Ll = K8 + G&255<<1
	Lm = i(*H(p.Add(a, base.MemoryEA(m, v(u(Ll)), 0, 2))))
	*I(p.Add(a, v(u(f))+52)) = Lm
	afW = *I(p.Add(a, u(f)))
	sW = Ll + afW<<9
	*I(p.Add(a, v(u(f))+4)) = sW + 512
	Ln = i(*H(p.Add(a, base.MemoryEA(m, v(u(sW)), 512, 2))))
	if Ln == 0 {
		goto c9
	}
	goto vs
vv:
	if 6911 < u(G+-94208) {
		goto vD
	}
	afQ = G + 4096 | 32768
	*H(p.Add(a, v(u(f))+30)) = h(afQ)
	cx = 64256
cM:
	afS = *I(p.Add(a, v(u(f))+48))
	afT = *I(p.Add(a, base.MemoryEA(m, v(u(afS)), 32, 4)))
	if afT != 15995908 {
		Li = cx
		goto vE
	}
	switch cx + -64384 {
	case 0:
		goto vF
	case 1, 2, 3:
		goto vG
	case 4:
		goto vH
	case 5:
		goto vI
	default:
	}
	switch cx + -64320 {
	case 0:
		goto vJ
	case 1:
		goto vK
	default:
	}
	if cx == 64256 {
		dw = 63009
		goto be
	}
vG:
	dw = cx + -1438
be:
	Li = dw & 65535
vE:
	*I(p.Add(a, v(u(f))+32)) = 0
	*I(p.Add(a, v(u(f))+26)) = 131104
	*H(p.Add(a, v(u(f))+24)) = h(Li)
	Lj = 1
	goto vB
vw:
	Lb = sS + 4519
	goto vx
vy:
	i1 = 3
	goto vz
vD:
	afR = G | 32768
	*H(p.Add(a, v(u(f))+30)) = h(afR)
	sV = i(u(G) >> 15)
	if u(G+-178208) < 5762 {
		goto cd
	}
	if u(G+-177984) < 222 {
		goto cd
	}
	if u(G+-173824) < 4149 {
		goto cd
	}
	if u(G+-13312) < 6582 {
		goto cd
	}
	if 42710 < u(G+-131072) {
		goto vL
	}
cd:
	cx = sV | 64384
	goto cM
vL:
	if u(G+-19968) < 20950 {
		goto vM
	}
	if 27 < u(G+-64014) {
		goto vN
	}
vM:
	cx = sV | 64320
	goto cM
vN:
	cx = sV | 64448
	goto cM
vI:
	dw = 48579
	goto be
vH:
	dw = 48578
	goto be
vF:
	dw = 48577
	goto be
vK:
	dw = 48576
	goto be
vJ:
	dw = 48575
	goto be
vO:
	cy = a2
	goto ad
dc:
	Lv = Lq + -1
	if Lv != 0 {
		gz = gz + 8
		Lq = Lv
		goto g8
	}
	goto vO
dd:
	cy = a2 - Lr + Ls
	goto ad
de:
	aw = a3 | 768
	goto z
dg:
	if u(Lz) <= u(ct) {
		goto u0
	}
	if aeC == 0 {
		eB = f
		goto aG
	}
	sZ = eu
vP:
	LA = *I(p.Add(a, v(u(f))+124))
	if LA == 0 {
		goto vQ
	}
	agf = *I(p.Add(a, v(u(f))+80))
	LB = agf << 1
	agg = *I(p.Add(a, v(u(f))+76))
	i3 = agg
	s0 = LA
vR:
	LC = i(*H(p.Add(a, base.MemoryEA(m, v(u(i3)), 0, 2))))
	if LC != 0 {
		goto vS
	}
	LD = i3 + LB
	s1 = s0 + -1
	if s1 != 0 {
		i3 = LD
		s0 = s1
		goto vR
	}
	*I(p.Add(a, v(u(f))+124)) = s1
	*I(p.Add(a, v(u(f))+76)) = LD
vQ:
	gA = sZ
vT:
	bn = *I(p.Add(a, v(u(f))+84))
	i4 = *I(p.Add(a, v(u(f))+88))
	if u(i4) <= u(bn) {
		goto q
	}
	gB = i(*S(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 1))))
	i5 = gB & 255
	if -1 < gB {
		K = i5
		gC = 1
		goto ce
	}
	if 4294967263 < u(gB) {
		goto vU
	}
	if u(gB) < 4294967234 {
		goto q
	}
	if u(i4) < u(bn+2) {
		goto q
	}
	LE = i(*B(p.Add(a, base.MemoryEA(m, v(u(bn)), 1, 1))))
	if LE&192 != 128 {
		goto q
	}
	K = LE&63 | i5<<6&1984
	gC = 2
ce:
	*I(p.Add(a, v(u(f))+84)) = bn + gC
	ew = *I(p.Add(a, v(u(f))+92))
	agh = i(*B(p.Add(a, base.MemoryEA(m, v(u(ew)), 24, 1))))
	if agh != 1 {
		LU = ew
		goto fO
	}
	LK = *I(p.Add(a, base.MemoryEA(m, v(u(ew)), 32, 4)))
	LL = i(*S(p.Add(a, base.MemoryEA(m, v(u(LK+K&4095)), 0, 1))))
	if -1 < LL {
		goto Z
	}
	gD = *I(p.Add(a, v(u(f))+116))
	agi = i(*B(p.Add(a, base.MemoryEA(m, v(u(LK+gD&4095)), 0, 1))))
	if agi&64 == 0 {
		goto Z
	}
	LM = *I(p.Add(a, v(u(ew))+28))
	s4 = *I(p.Add(a, base.MemoryEA(m, v(u(LM)), 0, 4)))
	s5 = *I(p.Add(a, base.MemoryEA(m, v(u(LM)), 4, 4)))
	if s4 == s5 {
		goto Z
	}
	agj = base.I32_div_s(s5-s4, i(84))
	s6 = agj
	s7 = s4
vV:
	s8 = i(u(s6) >> 1)
	LN = 84
	LO = s7 + s8*LN
	s9 = *I(p.Add(a, base.MemoryEA(m, v(u(LO)), 0, 4)))
	agk = base.B2i32(u(s9) < u(K))
	if u(s9) < u(K) {
		goto vW
	}
	ex = s7
vX:
	if u(s9) < u(K) {
		goto vY
	}
	ta = s8
vZ:
	if ta != 0 {
		s6 = ta
		s7 = ex
		goto vV
	}
	if ex == s5 {
		goto Z
	}
	agl = *I(p.Add(a, base.MemoryEA(m, v(u(ex)), 0, 4)))
	if agl != K {
		goto Z
	}
	tb = *I(p.Add(a, base.MemoryEA(m, v(u(ex)), 16, 4)))
	tc = *I(p.Add(a, base.MemoryEA(m, v(u(ex)), 20, 4)))
	if tb == tc {
		goto Z
	}
	agm = base.I32_div_s(tc-tb, i(84))
	td = tb
	te = agm
v0:
	tf = i(u(te) >> 1)
	LP = 84
	LQ = td + tf*LP
	tg = *I(p.Add(a, base.MemoryEA(m, v(u(LQ)), 0, 4)))
	agn = base.B2i32(u(tg) < u(gD))
	if u(tg) < u(gD) {
		goto v1
	}
	dx = td
v2:
	if u(tg) < u(gD) {
		goto v3
	}
	th = tf
v4:
	if th != 0 {
		td = dx
		te = th
		goto v0
	}
	if dx == tc {
		goto Z
	}
	ago = *I(p.Add(a, base.MemoryEA(m, v(u(dx)), 0, 4)))
	if ago != gD {
		goto Z
	}
	agp = *I(p.Add(a, u(ew)))
	if agp != 2 {
		goto v5
	}
	*I(p.Add(a, v(u(f))+124)) = 7
	LR = dx + gA<<1 + 34
v6:
	*I(p.Add(a, v(u(f))+116)) = 0
	*I(p.Add(a, v(u(f))+80)) = 3
	*I(p.Add(a, v(u(f))+76)) = LR
	agq = i(*H(p.Add(a, base.MemoryEA(m, v(u(dx+gA<<1)), 28, 2))))
	ey = agq
	ez = gA
cf:
	i8 = ey & 65535
	if i8 == 0 {
		goto fP
	}
	agI = *I(p.Add(a, v(u(f))+120))
	to = *I(p.Add(a, base.MemoryEA(m, v(u(agI)), 32, 4)))
	if to == 0 {
		goto fP
	}
	agJ = *I(p.Add(a, base.MemoryEA(m, v(u(to)), 0, 4)))
	if agJ == 0 {
		a5 = i8
		goto fQ
	}
	if ez != 0 {
		a5 = i8
		goto fQ
	}
	cA = f + 72
	a4 = ey & 65535
	agK = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 48, 4)))
	Mk = *I(p.Add(a, base.MemoryEA(m, v(u(agK)), 32, 4)))
	if Mk == 15995908 {
		cB = a4
		goto aF
	}
	if u(a4) < 7239 {
		cB = a4
		goto aF
	}
	i9 = *I(p.Add(a, base.MemoryEA(m, v(u(Mk)), 0, 4)))
	agL = i(*H(p.Add(a, base.MemoryEA(m, v(u(i9)), 84, 2))))
	if u(agL) < u(a4) {
		cB = a4
		goto aF
	}
	Ml = *I(p.Add(a, v(u(i9))+80))
	if Ml < 1 {
		cB = a4
		goto aF
	}
	gF = i9 + 20
	Mm = Ml
v7:
	Mn = i(*H(p.Add(a, base.MemoryEA(m, v(u(gF+-4)), 0, 2))))
	if u(a4) < u(Mn) {
		goto fR
	}
	agM = i(*H(p.Add(a, base.MemoryEA(m, v(u(gF+-2)), 0, 2))))
	if u(agM) < u(a4) {
		goto fR
	}
	Mo = i(*H(p.Add(a, base.MemoryEA(m, v(u(gF)), 0, 2))))
	if i9 != 15995968 {
		goto fS
	}
	if Mo&65535 != 0 {
		goto fS
	}
	agN = i(*B(p.Add(a, base.MemoryEA(m, v(u(cA)), 61, 1))))
	Mp = (agN ^ -1) & 1
	*B(p.Add(a, v(u(cA))+61)) = b(Mp)
	if Mp != 0 {
		cB = a4
		goto aF
	}
	agO = *I(p.Add(a, v(u(cA))+52))
	Mq = 1
	*I(p.Add(a, v(u(cA))+52)) = agO + Mq
	agP = *I(p.Add(a, v(u(cA))+4))
	agQ = *I(p.Add(a, v(u(cA))+8))
	*I(p.Add(a, v(u(cA))+4)) = agP - agQ<<(uint(Mq)%32)
	cB = 64390
aF:
	a5 = cB & 65535
fQ:
	agR = *I(p.Add(a, base.MemoryEA(m, v(u(to)), 8, 4)))
	if agR != 0 {
		goto v8
	}
	agS = *I(p.Add(a, v(u(f))+72))
	dz = agS
	eA = a5
bp:
	if dz == ct {
		sZ = ct
		goto vP
	}
	jb = ev
	jc = dz
	jd = eA
	goto ch
df:
	Ly = *I(p.Add(a, u(f)))
	if eu == Ly {
		tq = f
		tr = aw
		ts = an
		goto dh
	}
	Lz = Ly
	ev = aw
	goto dg
q:
	Ms = 1
	tp = gA + Ms
	*I(p.Add(a, v(u(f))+72)) = tp
	if u(tp) <= u(Ms) {
		goto v9
	}
	tq = f
	tr = ev
	ts = -1
	goto dh
wa:
	agG = i(*H(p.Add(a, base.MemoryEA(m, v(u(LS)), 0, 2))))
	agH = *I(p.Add(a, v(u(f))+72))
	ey = agG
	ez = agH
	goto cf
vS:
	*I(p.Add(a, v(u(f))+124)) = s0 + -1
	*I(p.Add(a, v(u(f))+76)) = i3 + LB
	ey = LC
	ez = sZ
	goto cf
wb:
	*I(p.Add(a, v(u(f))+124)) = Mi + -1
	*I(p.Add(a, v(u(f))+76)) = tn + 2048
	ey = Mj
	ez = tm
	goto cf
vU:
	if 4294967279 < u(gB) {
		goto wc
	}
	if u(i4) < u(bn+3) {
		goto q
	}
	s2 = i(*H(p.Add(a, base.MemoryEA(m, v(u(bn)), 1, 2))))
	if s2&49344 != 32896 {
		goto q
	}
	LF = i5 << 12 & 61440
	s3 = LF | s2<<6&4032
	if u(s3) < 2048 {
		goto q
	}
	LG = s3 | i(u(s2)>>8)&63
	LH = 3
	if u(s3) < 55296 {
		K = LG
		gC = LH
		goto ce
	}
	if 57344 <= u(LF) {
		K = LG
		gC = LH
		goto ce
	}
	goto q
wc:
	if u(i4) < u(bn+4) {
		goto q
	}
	i6 = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	if i6&-1061109512 != -2139062032 {
		goto q
	}
	LI = 4
	LJ = i6<<(uint(LI)%32)&258048 | i5<<18&1835008
	if u(LJ+-1114112) <= 4293918719 {
		goto q
	}
	K = i(u(i6)>>10)&4032 | i(u(i6)>>24)&63 | LJ
	gC = LI
	goto ce
fO:
	agt = *I(p.Add(a, base.MemoryEA(m, v(u(LU)), 20, 4)))
	LV = *I(p.Add(a, base.MemoryEA(m, v(u(agt+i(u(K)>>6)&32764)), 0, 4)))
	if LV != 0 {
		goto wd
	}
	if u(K+-55216) < 4294956112 {
		goto we
	}
	LW = K + 21504
	LX = LW & 65535
	ti = base.I32_rem_u_s(LX, i(28))
	if ti != 0 {
		goto wf
	}
	LY = 0
wg:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 156, 4))) = LY
	LZ = 588
	L0 = base.I32_div_u_s(LX, LZ)
	*I(p.Add(a, v(u(f))+148)) = L0 | 4352
	agu = base.I32_div_u_s((LW-L0*LZ)&65535, i(28))
	*I(p.Add(a, v(u(f))+152)) = agu + 4449
	L5 = f + 72
	if ti != 0 {
		goto wh
	}
	i7 = 2
wi:
	agv = *I(p.Add(a, base.MemoryEA(m, v(u(L5)), 20, 4)))
	agw = *I(p.Add(a, base.MemoryEA(m, v(u(agv)), 20, 4)))
	tj = f + 148
	gE = f + 100
	L8 = i7
wj:
	Ma = *I(p.Add(a, base.MemoryEA(m, v(u(tj)), 0, 4)))
	Mb = 6
	agx = *I(p.Add(a, base.MemoryEA(m, v(u(agw+i(u(Ma)>>(uint(Mb)%32))&67108860)), 0, 4)))
	tk = agx + Ma&255<<1
	agy = i(*H(p.Add(a, base.MemoryEA(m, v(u(tk)), 512, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(gE+-4)), 0, 2))) = h(agy)
	agz = i(*H(p.Add(a, base.MemoryEA(m, v(u(tk)), 1024, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(gE+-2)), 0, 2))) = h(agz)
	agA = i(*H(p.Add(a, base.MemoryEA(m, v(u(tk)), 1536, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(gE)), 0, 2))) = h(agA)
	Mc = L8 + -1
	if Mc != 0 {
		tj = tj + 4
		gE = gE + Mb
		L8 = Mc
		goto wj
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(L5)), 42, 2))) = h(i7)
	Me = i7 + -1
wk:
	*I(p.Add(a, v(u(f))+124)) = Me
	*I(p.Add(a, v(u(f))+80)) = 3
	Mf = *I(p.Add(a, v(u(f))+72))
	Mg = Mf << 1
	*I(p.Add(a, v(u(f))+76)) = JW + Mg
	agF = i(*H(p.Add(a, base.MemoryEA(m, v(u(JX+Mg)), 0, 2))))
	ey = agF
	ez = Mf
	goto cf
Z:
	if LL&1 == 0 {
		LT = ew
		goto wl
	}
	LS = Fn65415(m, f+72, K, f+148)
	a = m.M
	agr = m.ExcPending
	if agr != 0 {
		goto a
	}
	if LS != 0 {
		goto wa
	}
	ags = *I(p.Add(a, v(u(f))+92))
	LT = ags
wl:
	*I(p.Add(a, v(u(f))+116)) = K
	LU = LT
	goto fO
vW:
	ex = LO + LN
	goto vX
vY:
	ta = s6 + (s8 ^ -1)
	goto vZ
v1:
	dx = LQ + LP
	goto v2
v3:
	th = te + (tf ^ -1)
	goto v4
v5:
	LR = dx + 30
	goto v6
wd:
	*I(p.Add(a, v(u(f))+80)) = 768
	Mh = LV + K&255<<1
	Mi = i(*H(p.Add(a, base.MemoryEA(m, v(u(Mh)), 0, 2))))
	*I(p.Add(a, v(u(f))+124)) = Mi
	tm = *I(p.Add(a, v(u(f))+72))
	tn = Mh + tm<<9
	*I(p.Add(a, v(u(f))+76)) = tn + 512
	Mj = i(*H(p.Add(a, base.MemoryEA(m, v(u(tn)), 512, 2))))
	if Mj == 0 {
		gA = tm
		goto vT
	}
	goto wb
we:
	if 6911 < u(K+-94208) {
		goto wm
	}
	agB = K + 4096 | 32768
	*H(p.Add(a, v(u(f))+102)) = h(agB)
	cz = 64256
cN:
	agD = *I(p.Add(a, v(u(f))+120))
	agE = *I(p.Add(a, base.MemoryEA(m, v(u(agD)), 32, 4)))
	if agE != 15995908 {
		Md = cz
		goto wn
	}
	switch cz + -64384 {
	case 0:
		goto wo
	case 1, 2, 3:
		goto wp
	case 4:
		goto wq
	case 5:
		goto wr
	default:
	}
	switch cz + -64320 {
	case 0:
		goto ws
	case 1:
		goto wt
	default:
	}
	if cz == 64256 {
		dy = 63009
		goto bf
	}
wp:
	dy = cz + -1438
bf:
	Md = dy & 65535
wn:
	*I(p.Add(a, v(u(f))+104)) = 0
	*I(p.Add(a, v(u(f))+98)) = 131104
	*H(p.Add(a, v(u(f))+96)) = h(Md)
	Me = 1
	goto wk
wf:
	LY = ti + 4519
	goto wg
wh:
	i7 = 3
	goto wi
wm:
	agC = K | 32768
	*H(p.Add(a, v(u(f))+102)) = h(agC)
	tl = i(u(K) >> 15)
	if u(K+-178208) < 5762 {
		goto cg
	}
	if u(K+-177984) < 222 {
		goto cg
	}
	if u(K+-173824) < 4149 {
		goto cg
	}
	if u(K+-13312) < 6582 {
		goto cg
	}
	if 42710 < u(K+-131072) {
		goto wu
	}
cg:
	cz = tl | 64384
	goto cN
wu:
	if u(K+-19968) < 20950 {
		goto wv
	}
	if 27 < u(K+-64014) {
		goto ww
	}
wv:
	cz = tl | 64320
	goto cN
ww:
	cz = tl | 64448
	goto cN
wr:
	dy = 48579
	goto bf
wq:
	dy = 48578
	goto bf
wo:
	dy = 48577
	goto bf
wt:
	dy = 48576
	goto bf
ws:
	dy = 48575
	goto bf
fP:
	dz = ez
	eA = i8
	goto bp
wx:
	cB = a4
	goto aF
fR:
	Mr = Mm + -1
	if Mr != 0 {
		gF = gF + 8
		Mm = Mr
		goto v7
	}
	goto wx
fS:
	cB = a4 - Mn + Mo
	goto aF
v8:
	ja = *I(p.Add(a, v(u(f))+72))
	agT = *I(p.Add(a, v(u(f))+120))
	agU = *I(p.Add(a, base.MemoryEA(m, v(u(agT)), 32, 4)))
	agV = *I(p.Add(a, base.MemoryEA(m, v(u(agU)), 8, 4)))
	if agV != 1 {
		dz = ja
		eA = a5
		goto bp
	}
	if 31 < u(a5) {
		dz = ja
		eA = a5
		goto bp
	}
	if ja != 2 {
		dz = ja
		eA = a5
		goto bp
	}
	if 29 < u(a5) {
		goto wy
	}
	if i(1)<<(uint(a5)%32)&537288448 != 0 {
		jb = ev
		jc = 2
		jd = a5 | 256
		goto ch
	}
wy:
	jb = ev
	jc = 2
	jd = a5 | 768
	goto ch
v9:
	agW = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 4)))
	*I(p.Add(a, v(u(f))+84)) = agW
	dz = tp
	eA = 0
	goto bp
u1:
	Mu = -1
	goto u2
gz:
	Mv = -1
	goto gA
}
