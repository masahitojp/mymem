package p236

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p235"
	"sync/atomic"
	p "unsafe"
)

func Fn1588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, d, y, j, b, k, z, c, A, l, C, D, E, n, o, e i
	var F, q, g, G, H, h, r, s, t, w, I, J, x, K i
	if l0 != 0 {
		goto d
	}
	t = 115
	w = 731
e:
	Fn2571(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn2573(m, 530052, w, 63102)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 14, t, x, x)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
d:
	if l1&255 == 0 {
		t = 524550
		w = 736
		goto e
	}
	f = l0
f:
	if l2 == 0 {
		b = f
		goto b
	}
	d = f
g:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	j = y + -9
	if 23 < u(j) {
		b = d
		goto b
	}
	if i(1)<<(uint(j)%32)&8388639 == 0 {
		b = d
		goto b
	}
	d = d + 1
	goto g
h:
	return s
b:
	k = Fn9470(m, b, l1)
	a = m.M
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if z == l1&255 {
		goto i
	}
	c = 0
j:
	if c == b {
		goto k
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if A != 0 {
		goto l
	}
k:
	l = 0
	C = m.T0[l3].(func(*base.Module, i, i, i) i)(m, l, l, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = C
m:
	if h < 1 {
		s = h
		goto n
	}
	r = 1
	if c != 0 {
		f = c + r
		goto f
	}
	s = r
n:
	goto h
l:
	if c != 0 {
		n = c
		goto o
	}
	E = Fn9478(m, b)
	a = m.M
	n = b + E
o:
	o = n + -1
	if l2 == 0 {
		g = o
		goto c
	}
	e = o
p:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	q = F + -9
	if 23 < u(q) {
		g = e
		goto c
	}
	if i(1)<<(uint(q)%32)&8388639 == 0 {
		g = e
		goto c
	}
	e = e + -1
	goto p
i:
	c = k
	goto j
a:
	return 0
c:
	G = m.T0[l3].(func(*base.Module, i, i, i) i)(m, b, g-b+1, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = G
	goto m
}
func Fn2030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, c, k, l, n, o, d, q, b, r, e, s, t, f, w i
	var g, x, y, z, A, C, D, E, F, G, H, J i
	if l2 != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 531602, 36, 37467)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 108, c, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if l != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 531602, 40, 37467)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 16, 786689, d, d)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return 0
	}
a:
	return 0
e:
	b = Fn3731(m, 112, 531602, 44)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = l0
	if l1 == 0 {
		goto f
	}
	e = Fn3747(m, l1, 531602, 50)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = e
	if e == 0 {
		goto b
	}
f:
	*I(p.Add(a, u(b))) = l2
	t = i(*B(p.Add(a, u(l2))))
	if t&2 != 0 {
		goto g
	}
	f = Fn1365(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = f
	if f == 0 {
		goto b
	}
	g = Fn1365(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = g
	if g == 0 {
		goto b
	}
g:
	*I(p.Add(a, v(u(b))+28)) = 4
	*I(p.Add(a, v(u(b))+20)) = 0
	y = *I(p.Add(a, v(u(l2))+8))
	z = m.T0[y].(func(*base.Module, i) i)(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	return b
c:
	return 0
b:
	C = *I(p.Add(a, v(u(b))+8))
	Fn1363(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn1363(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	Fn3734(m, G, 531602, 72)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn3734(m, b, 531602, 73)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, ag, ah, aL, aM, aN, ai, aO, d, q, e, f, g, r, s, N i
	var t, O, w, P, aj, Q, R, h, o, S, aP, aQ, ak, aR, aS, aT i
	var T, aU, al, aV, am, an, x, y, z, A, C, ao, D, ap, aq, ar i
	var as, k, U, j, V, aW, aX, aY, aZ, a0, W, X, Y, Z, a1, at i
	var au, E, F, G, H, J, av, K, aw, ax, ay, az, l, aa, c, ab i
	var a2, a3, a4, a5, a6, ac, ad, ae, n, af, a7, a8, a9, ba, bb, aA i
	var bc, aB, bd, aC, aD, aE, be, aF, bf, bg, bh, aG, aH, bi, bj, bk i
	var bl, aI, bm, bn, bo, bp, bq, aJ, br, aK, L i
	_, _ = be, bp
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if l1|l2 == 0 {
		L = 1
		goto c
	}
	if l1 == 0 {
		goto h
	}
	ag = 0
	ah = Fn2814(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if 0 < ah {
		goto i
	}
	Fn2571(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn2573(m, 523884, 3924, 27305)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ai = 0
	Fn2574(m, 6, 130, ai, ai)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	return 0
c:
	return L
h:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 496, 4)))
	if bm == 0 {
		goto j
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 716, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 720, 4)))
	bp = Fn4096(m, b+504, l2, bn, bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
e:
	aK = 1
	*I(p.Add(a, v(u(b))+500)) = aK
	L = aK
	goto c
i:
	d = ah << 3
	if l1 == 0 {
		goto b
	}
	if b == 0 {
		goto b
	}
	if d == 128 {
		goto d
	}
	if d == 256 {
		goto d
	}
	if d == 192 {
		goto d
	}
k:
	aE = b + 248
	be = Fn2638(m, l1, d, aE)
	a = m.M
	aF = b + 504
	bf = Fn4092(m, aF, b, aE, 793, 794, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		L = ag
		goto c
	}
	if l2 != 0 {
		aH = l2
		goto l
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 500, 4)))
	if bh == 0 {
		goto f
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 656, 4)))
	if aG == 0 {
		goto f
	}
	aH = aG
l:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 716, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 720, 4)))
	bk = Fn4096(m, aF, aH, bi, bj)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 1 {
		L = ag
		goto c
	}
	*I(p.Add(a, v(u(b))+500)) = 1
f:
	aI = 1
	*I(p.Add(a, v(u(b))+496)) = aI
	return aI
a:
	return 0
b:
	goto k
d:
	if d != 128 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4))) = 10
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = 24
	f = 65280
	g = 8
	r = q<<(uint(e)%32) | q&f<<(uint(g)%32) | (i(u(q)>>(uint(g)%32))&f | i(u(q)>>(uint(e)%32)))
	*I(p.Add(a, u(b))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	N = s<<(uint(e)%32) | s&f<<(uint(g)%32) | (i(u(s)>>(uint(g)%32))&f | i(u(s)>>(uint(e)%32)))
	*I(p.Add(a, v(u(b))+4)) = N
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	O = t<<(uint(e)%32) | t&f<<(uint(g)%32) | (i(u(t)>>(uint(g)%32))&f | i(u(t)>>(uint(e)%32)))
	*I(p.Add(a, v(u(b))+8)) = O
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	P = w<<(uint(e)%32) | w&f<<(uint(g)%32) | (i(u(w)>>(uint(g)%32))&f | i(u(w)>>(uint(e)%32)))
	*I(p.Add(a, v(u(b))+12)) = P
	if d != 128 {
		goto n
	}
	aj = r
	Q = 9479440
	R = -160
o:
	h = b + R
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h+172)), 0, 4)))
	S = 1020
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>14)&S)), 9475347, 1))))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>6)&S)), 9476370, 1))))
	ak = 16
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(o&255<<2)), 9477393, 1))))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>22)&S)), 9478416, 1))))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	T = aP<<24 ^ aj ^ aQ<<(uint(ak)%32) ^ aR<<8 ^ aS ^ aT
	*I(p.Add(a, base.MemoryEA(m, v(u(h+176)), 0, 4))) = T
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(h+164)), 0, 4)))
	al = aU ^ T
	*I(p.Add(a, base.MemoryEA(m, v(u(h+180)), 0, 4))) = al
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(h+168)), 0, 4)))
	am = aV ^ al
	*I(p.Add(a, base.MemoryEA(m, v(u(h+184)), 0, 4))) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(h+188)), 0, 4))) = am ^ o
	an = R + ak
	if an != 0 {
		aj = T
		Q = Q + 4
		R = an
		goto o
	}
p:
	goto b
m:
	if d == 192 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4))) = 12
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4))) = 14
	goto g
n:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	y = 24
	z = 65280
	A = 8
	*I(p.Add(a, v(u(b))+16)) = x<<(uint(y)%32) | x&z<<(uint(A)%32) | (i(u(x)>>(uint(A)%32))&z | i(u(x)>>(uint(y)%32)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	ao = C<<(uint(y)%32) | C&z<<(uint(A)%32) | (i(u(C)>>(uint(A)%32))&z | i(u(C)>>(uint(y)%32)))
	*I(p.Add(a, v(u(b))+20)) = ao
	if d != 192 {
		goto q
	}
	D = -168
	ap = r
	aq = P
	ar = N
	as = O
	k = ao
	U = 9479440
r:
	j = b + D
	V = 1020
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(k)>>14)&V)), 9475347, 1))))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(k)>>6)&V)), 9476370, 1))))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(k&255<<2)), 9477393, 1))))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(k)>>22)&V)), 9478416, 1))))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	W = aW<<24 ^ ap ^ aX<<16 ^ aY<<8 ^ aZ ^ a0
	*I(p.Add(a, base.MemoryEA(m, v(u(j+192)), 0, 4))) = W
	X = ar ^ W
	*I(p.Add(a, base.MemoryEA(m, v(u(j+196)), 0, 4))) = X
	Y = as ^ X
	*I(p.Add(a, base.MemoryEA(m, v(u(j+200)), 0, 4))) = Y
	Z = aq ^ Y
	*I(p.Add(a, base.MemoryEA(m, v(u(j+204)), 0, 4))) = Z
	if D == 0 {
		goto p
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(j+184)), 0, 4)))
	at = a1 ^ Z
	*I(p.Add(a, base.MemoryEA(m, v(u(j+208)), 0, 4))) = at
	au = at ^ k
	*I(p.Add(a, base.MemoryEA(m, v(u(j+212)), 0, 4))) = au
	D = D + 24
	ap = W
	aq = Z
	ar = X
	as = Y
	k = au
	U = U + 4
	goto r
q:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	F = 24
	G = 65280
	H = 8
	*I(p.Add(a, v(u(b))+24)) = E<<(uint(F)%32) | E&G<<(uint(H)%32) | (i(u(E)>>(uint(H)%32))&G | i(u(E)>>(uint(F)%32)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	av = J<<(uint(F)%32) | J&G<<(uint(H)%32) | (i(u(J)>>(uint(H)%32))&G | i(u(J)>>(uint(F)%32)))
	*I(p.Add(a, v(u(b))+28)) = av
	if d != 256 {
		goto b
	}
	K = -192
	aw = r
	ax = P
	ay = N
	az = O
	l = av
	aa = 9479440
s:
	c = b + K
	ab = 1020
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>14)&ab)), 9475347, 1))))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>6)&ab)), 9476370, 1))))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l&255<<2)), 9477393, 1))))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>22)&ab)), 9478416, 1))))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ac = a2<<24 ^ aw ^ a3<<16 ^ a4<<8 ^ a5 ^ a6
	*I(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 4))) = ac
	ad = ay ^ ac
	*I(p.Add(a, base.MemoryEA(m, v(u(c+228)), 0, 4))) = ad
	ae = az ^ ad
	*I(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 4))) = ae
	n = ax ^ ae
	*I(p.Add(a, base.MemoryEA(m, v(u(c+236)), 0, 4))) = n
	if K == 0 {
		goto b
	}
	af = 1020
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>22)&af)), 9475347, 1))))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 4)))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>14)&af)), 9476370, 1))))
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>6)&af)), 9477393, 1))))
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(n&255<<2)), 9478416, 1))))
	aA = a7<<24 ^ a8 ^ a9<<16 ^ ba<<8 ^ bb
	*I(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 4))) = aA
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(c+212)), 0, 4)))
	aB = bc ^ aA
	*I(p.Add(a, base.MemoryEA(m, v(u(c+244)), 0, 4))) = aB
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 4)))
	aC = bd ^ aB
	*I(p.Add(a, base.MemoryEA(m, v(u(c+248)), 0, 4))) = aC
	aD = aC ^ l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+252)), 0, 4))) = aD
	K = K + 32
	aw = ac
	ax = n
	ay = ad
	az = ae
	l = aD
	aa = aa + 4
	goto s
j:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 716, 4)))
	if aJ == 0 {
		goto e
	}
	br = *I(p.Add(a, v(u(b))+656))
	base.MemoryCopy(m, br, l2, aJ)
	goto e
}
func Fn4363(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var b, c, y, d, f, z, A, B, o, C, g, h, q, r, k, D i
	var s, t, w, x, E, e i
	var l, F, n j
	b = 0
	if l0 == b {
		e = b
		goto a
	}
	c = 1
	l = l1
d:
	if 15 < u(c) {
		goto e
	}
	if 15 < v(l) {
		goto f
	}
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = y
g:
	if c <= d {
		goto h
	}
	f = Fn4364(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if f == 0 {
		e = b
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = A
	*I(p.Add(a, v(u(l0))+20)) = f
	B = *I(p.Add(a, u(l0)))
	o = B + 1
	*I(p.Add(a, u(l0))) = o
	d = o
	goto g
a:
	return e
f:
	c = c + 1
	l = j(v(l) >> 4)
	goto d
h:
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if v(l1) <= v(F) {
		goto i
	}
	*J(p.Add(a, v(u(l0))+8)) = l1
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = C
	n = base.I64_extend_i32_u(d)<<2 + 4294967292
	h = d
j:
	if h < 2 {
		goto k
	}
	q = g + base.I32_wrap_i64(j(v(l1)>>(uint(n&4294967292)%64)))&15<<2
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if r != 0 {
		s = r
		goto l
	}
	k = Fn4364(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*I(p.Add(a, u(q))) = k
	if k == 0 {
		e = b
		goto a
	}
	s = k
l:
	g = s
	n = n + -4
	h = h + -1
	goto j
b:
	return 0
k:
	t = g + base.I32_wrap_i64(l1)&15<<2
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if l2 != 0 {
		goto m
	}
	if w == 0 {
		goto c
	}
	x = -1
n:
	E = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = E + x
c:
	*I(p.Add(a, u(t))) = l2
	e = 1
	goto a
m:
	if w != 0 {
		goto c
	}
	x = 1
	goto n
}
func Fn4518(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, j, r, s, t, c, w, x, y, z, A, k, f, d, B i
	var C, D, E, l, n, e, g, F, G, h, H, J, K, L, o i
	q = m.G0
	b = q - 16
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	r = Fn3367(m, l0, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r < 1 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	c = Fn2821(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c < 1 {
		goto b
	}
	x = Fn4640(m, l0, b+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x < 1 {
		goto b
	}
	z = Fn4643(m, l0, b+4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 1 {
		goto b
	}
	k = *I(p.Add(a, v(u(b))+4))
	switch k + 4 {
	case 0:
		goto d
	default:
		f = k
	case 3:
		goto e
	}
f:
	if 1 < u(f+3) {
		g = f
		goto c
	}
	d = -1
g:
	B = Fn3275(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = B - c + -2
	D = Fn3220(m, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(b))+4))
	if D&7 != 1 {
		e = l
		goto h
	}
	n = l + -1
	*I(p.Add(a, v(u(b))+4)) = n
	e = n
h:
	if e < 0 {
		goto b
	}
	if u(e) <= u(d) {
		g = e
		goto c
	}
	*I(p.Add(a, v(u(b))+4)) = d
	g = d
c:
	F = *I(p.Add(a, v(u(b))+12))
	G = *I(p.Add(a, v(u(b))+8))
	h = Fn4517(m, F, G, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h != 0 {
		goto i
	}
b:
	o = 0
j:
	m.G0 = b + 16
	return o
i:
	J = Fn1092(m, h, 9587172, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn4554(m, h)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		o = J
		goto j
	}
a:
	return 0
e:
	*I(p.Add(a, v(u(b))+4)) = c
	f = c
	goto f
d:
	*I(p.Add(a, v(u(b))+4)) = -3
	d = c
	goto g
}
func Fn4853(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, o, b, q, r, s, t, w, g, x, h, y, z, A, B, C i
	var D, c, E, F, l, G, H, K, L, d, N, O, e i
	var n j
	_ = O
	f = 0
	o = m.G0
	b = o - 112
	m.G0 = b
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 8))) = n
	*J(p.Add(a, v(u(b))+32)) = n
	*I(p.Add(a, v(u(b))+4)) = l0
	*I(p.Add(a, v(u(b))+12)) = f
	q = Fn4030(m, 17638532, 1385)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17638536, 4)))
	if s != 0 {
		goto e
	}
d:
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 524224, 226, 77352)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 44, 524303, g, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = f
b:
	m.G0 = b + 112
	return e
e:
	h = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17638540, 4)))
	z = Fn9564(m, y)
	a = m.M
	if base.B2i32(z == h) == 0 {
		e = h
		goto b
	}
	A = Fn4846(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 524224, 233, 77352)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 44, 786691, c, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = c
c:
	N = *I(p.Add(a, k[0]))
	O = Fn9562(m, N)
	a = m.M
	e = d
	goto b
a:
	return 0
f:
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17638544, 4)))
	l = Fn3458(m, F, b+4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l != 0 {
		d = l
		goto c
	}
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 524224, 237, 77352)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = l0
	Fn2574(m, 44, 105, 173514, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = 0
	goto c
}
func Fn5842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, q, c, w, x, y, r, d, z, A, g, h, j, k, C, D i
	var s, E, l, F, G, n, o, H, J, K, e, t, L, N, O, P i
	var Q, R, b i
	if l2 != 0 {
		goto c
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 408, 1))))
	q = f & 4
	if f&1 == 0 {
		goto d
	}
	if q != 0 {
		r = f
		goto e
	}
	c = 0
	w = Fn5843(m, l0, c, c, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		b = c
		goto a
	}
	y = i(*B(p.Add(a, v(u(l0))+408)))
	r = y
e:
	return i(u(r)>>2) & 1
a:
	return b
c:
	if l1 != 0 {
		goto f
	}
	l = 1
	if l3 == 0 {
		b = l
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = (l3 + G + 15) & -16
	o = Fn3733(m, F, n, 521123, 124)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if o != 0 {
		goto g
	}
	return 0
d:
	if q != 0 {
		goto h
	}
	d = 0
	z = Fn5844(m, l0, d, d, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		b = d
		goto a
	}
h:
	g = l0 + 108
	h = l0 + 124
	j = 16
	k = 0
i:
	if j == 0 {
		goto j
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	s = 1
	g = g + s
	h = h + s
	j = j + -1
	k = C ^ D | k
	goto i
b:
	return 0
j:
	E = i(*B(p.Add(a, v(u(l0))+408)))
	return base.B2i32(k&255 == 0) & i(u(E)>>1)
f:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 408, 1))))
	if N&1 == 0 {
		goto k
	}
	O = Fn5843(m, l0, l2, l1, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	return O
g:
	*I(p.Add(a, v(u(l0))+8)) = o
	if l3 == 0 {
		goto l
	}
	J = *I(p.Add(a, v(u(l0))+20))
	base.MemoryCopy(m, o+J, l2, l3)
l:
	K = *I(p.Add(a, v(u(l0))+20))
	e = K + l3
	*I(p.Add(a, v(u(l0))+20)) = e
	if u(n) <= u(e) {
		b = l
		goto a
	}
	t = n - e
	if t == 0 {
		b = l
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+8))
	base.MemoryFill(m, L+e, i(0), t)
	return 1
k:
	Q = Fn5844(m, l0, l2, l1, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	b = Q
	goto a
}
func Fn6891(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, n, o, q, r, s, f, t, g, w, x, c, y, z, h i
	var A, B, d, C, D, E, F, G, j, k, H, J, b i
	e = 1
	if l1 == 0 {
		b = e
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l == 0 {
		b = e
		goto b
	}
	n = Fn6886(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	return 0
b:
	return b
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if q != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 528873, 854, 132871)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 125, f, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return 0
	}
a:
	return 0
d:
	g = Fn3819(m, l1, 34574)
	a = m.M
	if g == 0 {
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn3734(m, w, 528873, 859)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	*I(p.Add(a, v(u(l0))+36)) = c
	y = Fn3858(m, g, l0+36, c, l0+40)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		b = c
		goto b
	}
e:
	h = Fn3819(m, l1, 311702)
	a = m.M
	if h == 0 {
		goto f
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	Fn3734(m, A, 528873, 867)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = 0
	*I(p.Add(a, v(u(l0))+44)) = d
	C = Fn3858(m, h, l0+44, d, l0+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		b = d
		goto b
	}
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	Fn3736(m, E, F, 528873, 874)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = 0
	*I(p.Add(a, v(u(l0))+52)) = j
	k = Fn3819(m, l1, 538467)
	a = m.M
	if k == 0 {
		goto g
	}
	H = Fn3858(m, k, l0+52, 0, l0+56)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		b = j
		goto b
	}
g:
	b = 1
	goto b
}
func Fn7950(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, d, s, c, t, e, w, l, x, n, f, o, g, y, h, z i
	var q, r, j, A, C i
	_ = s
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = i(*S(p.Add(a, v(u(l0))+11)))
	s = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	c = 10
d:
	if u(c) < u(l2) {
		goto e
	}
	t = *I(p.Add(a, u(l0)))
	if d < 0 {
		goto f
	}
	e = l0
g:
	if l2 != 0 {
		goto h
	}
	l = i(u(k) >> 24)
i:
	if -1 < base.I32_extend8_s(l) {
		goto j
	}
	*I(p.Add(a, v(u(l0))+4)) = l2
	j = e
a:
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j+l2)), 0, 1))) = b(A)
	return l0
k:
	Fn9654(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if u(2147483638-c) < u(l2-c) {
		goto k
	}
	if 1073741810 < u(c) {
		g = 2147483639
		goto l
	}
	n = c << 1
	if u(n) < u(l2) {
		goto m
	}
	f = n
n:
	if u(f) < 11 {
		goto o
	}
	o = f | 7 + 1
p:
	g = o
l:
	y = *I(p.Add(a, u(l0)))
	h = Fn9012(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if l2 == 0 {
		goto q
	}
	base.MemoryCopy(m, h, l1, l2)
q:
	q = c + 1
	if q == 11 {
		goto r
	}
	if d < 0 {
		goto s
	}
	r = l0
t:
	Fn9018(m, r, q)
	a = m.M
r:
	*I(p.Add(a, u(l0))) = h
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, v(u(l0))+8)) = g | -2147483648
	j = h
	goto a
c:
	c = k&2147483647 + -1
	goto d
f:
	e = t
	goto g
h:
	if l2 == 0 {
		goto u
	}
	base.MemoryCopy(m, e, l1, l2)
u:
	w = i(*B(p.Add(a, v(u(l0))+11)))
	l = w
	goto i
j:
	x = l2 & 127
	*B(p.Add(a, v(u(l0))+11)) = b(x)
	j = e
	goto a
m:
	f = l2
	goto n
o:
	o = 11
	goto p
b:
	return 0
s:
	r = y
	goto t
}
func Fn7959(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, e, o, q, F, f, c, G, r, s, t, w, g, x, y, d i
	var h, j, k, l, H, z, n, J, K, A, C, D, L i
	E = l1
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if e < 0 {
		goto c
	}
	o = 10
	if e != o {
		goto d
	}
	g = o
	x = 24
	y = l0
e:
	d = g
	h = x
	j = y
	k = g + 1
f:
	l = Fn9012(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, l, j, d)
b:
	if k == 11 {
		goto g
	}
	Fn9018(m, j, k)
	a = m.M
g:
	*I(p.Add(a, u(l0))) = l
	*I(p.Add(a, v(u(l0))+8)) = h | -2147483648
	z = l
	n = d
h:
	*I(p.Add(a, v(u(l0))+4)) = n + 1
	A = z
	C = n
i:
	D = A + C
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 1, 1))) = b(L)
	*B(p.Add(a, u(D))) = b(E)
	return
d:
	K = (e + 1) & 127
	*B(p.Add(a, v(u(l0))+11)) = b(K)
	A = l0
	C = e
	goto i
j:
	Fn9654(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = *I(p.Add(a, v(u(l0))+4))
	F = *I(p.Add(a, v(u(l0))+8))
	f = F & 2147483647
	c = f + -1
	if q != c {
		G = *I(p.Add(a, u(l0)))
		z = G
		n = q
		goto h
	}
	if f == 2147483640 {
		goto j
	}
	r = *I(p.Add(a, u(l0)))
	if !(u(c) <= 1073741810) {
		d = c
		h = 2147483639
		j = r
		k = f
		goto f
	}
	if c != 0 {
		goto k
	}
	w = 11
l:
	g = c
	x = w
	y = r
	goto e
k:
	s = 1
	if u(c) < 6 {
		goto m
	}
	t = c<<(uint(s)%32) | 7 + s
n:
	w = t
	goto l
m:
	t = 11
	goto n
a:
	return
}
func Fn10798(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, l, n, b, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E i
	var F j
	_, _ = e, D
	if l1 < 0 {
		goto c
	}
	if -1 < l3 {
		goto d
	}
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, u(l5))) = g | 2
e:
	return 3
d:
	F = Fn10792(m, l0, l1, l4, l5)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if F != -1 {
		goto f
	}
	return 7
a:
	return 0
f:
	if l3 == 0 {
		goto g
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	if k == 0 {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
		*I(p.Add(a, u(l5))) = l | 1
		return 2
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 4))) = 0
	n = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(n+384)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 408, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, l0, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r&4 == 0 {
		goto h
	}
	t = *I(p.Add(a, v(u(l4))+24))
	if t != 0 {
		goto i
	}
	w = base.I32_div_u_s(l3, i(1000))
	*I(p.Add(a, v(u(l4))+24)) = w
i:
	Fn27277(m, b, l5)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	return 0
j:
	B = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 136, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
h:
	y = Fn65690(m, l4, l3, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn27277(m, b, l5)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if y != 0 {
		goto j
	}
	goto b
	goto b
}
func Fn11605(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, c, l, f, n, o, q, r, g, s, t, w, x, d, y i
	var z, A, C, D, E, F, G, H, K, L, N, h i
	var O j
	e = 0
	k = m.G0
	c = k - 96
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 1))) = b(e)
	*I(p.Add(a, v(u(c))+84)) = e
	*J(p.Add(a, v(u(c))+40)) = 0
	*B(p.Add(a, v(u(c))+48)) = b(e)
	*I(p.Add(a, v(u(c))+32)) = -2
	l = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l+384)), 0, 4)))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 4528, 8)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if n == 0 {
		goto b
	}
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6326, 1))) = b(o)
b:
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 732, 4)))
	g = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	m.T0[w].(func(*base.Module, i, i, j))(m, g, c, O)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
	*I(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, v(u(c))+32)) = d
	*J(p.Add(a, v(u(c))+12)) = 0
	*B(p.Add(a, v(u(c))+88)) = b(d)
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, v(u(c))+4))
	A = *I(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+40)) = base.I64_extend_i32_u((y*13+z)<<5|A) << 41
	C = Fn65686(m, c, c+48, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+84)) = C
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if 10 < u(E) {
		goto c
	}
	F = Fn28750(m, l1, 10)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		h = d
		goto d
	}
c:
	*I(p.Add(a, v(u(l1))+8)) = 15078284
	H = *I(p.Add(a, u(l1)))
	K = i(*B(p.Add(a, v(u(l0))+104)))
	L = Fn65686(m, c, H, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = L
	h = l1
d:
	m.G0 = c + 96
	return h
a:
	return 0
}
func Fn13061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, c, h, s, t, d, w, x, y, z, k, A, f, l, C i
	var D, E, e, F, G, H, n, K, g, L, o, N i
	var O, P, Q, R j
	q = 0
	r = m.G0
	c = r - 112
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(q)
	h = 64
	*I(p.Add(a, v(u(c))+24)) = h
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = h
	*I(p.Add(a, v(u(c))+12)) = c + 32
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 144, 4)))
	d = m.T0[t].(func(*base.Module, i, i) i)(m, l0, c+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	k = Fn52155(m, x, y, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	if k == f {
		g = f
		goto b
	}
	l = Fn9798(m, 136)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l == 0 {
		g = f
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	E = *I(p.Add(a, v(u(d))+4))
	O = *J(p.Add(a, base.MemoryEA(m, 0, 17820984, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = O
	P = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, u(c))) = P
	e = Fn12941(m, l, c, k, E, D, 4, 3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9940452
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 8))) = R
	*I(p.Add(a, v(u(e))+36)) = 0
	g = e
b:
	L = i(*B(p.Add(a, v(u(c))+28)))
	if L != 1 {
		goto c
	}
	o = 0
	*I(p.Add(a, v(u(c))+24)) = o
	*B(p.Add(a, v(u(c))+28)) = b(o)
	N = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, N)
	a = m.M
c:
	m.G0 = c + 112
	return g
a:
	G = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if H != 1 {
		goto d
	}
	n = 0
	*I(p.Add(a, v(u(c))+24)) = n
	*B(p.Add(a, v(u(c))+28)) = b(n)
	K = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, K)
	a = m.M
d:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	return 0
}
func Fn13080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, n, d, o, b, q, r, s, e, t, w, x, f, y, z i
	var A, C, D, E, F, G, g, H, h, J, K, L, N, O i
	var P j
	l = m.G0
	c = l - 32
	m.G0 = c
	n = m.G1
	d = n + 384
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	b = Fn16395(m, c, l1, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 68, 4)))
	e = m.T0[s].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if e != 0 {
		goto c
	}
	E = *I(p.Add(a, u(d)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8964, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 72, 4)))
	if G == 3 {
		g = 7
		goto d
	}
c:
	g = e
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9975824
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 1))))
	if H != 1 {
		goto e
	}
	h = *I(p.Add(a, v(u(b))+20))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 6944, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	*I(p.Add(a, v(u(h))+v(k[1]))) = K
e:
	L = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < L {
		goto f
	}
	N = *I(p.Add(a, v(u(b))+8))
	O = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, N, O&2147483647)
	a = m.M
f:
	m.G0 = c + 32
	return g
a:
	return 0
b:
	w = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9975824
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 1))))
	if x != 1 {
		goto g
	}
	f = *I(p.Add(a, v(u(b))+20))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 6944, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	*I(p.Add(a, v(u(f))+v(k[1]))) = z
g:
	A = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < A {
		goto h
	}
	C = *I(p.Add(a, v(u(b))+8))
	D = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
}
func Fn13408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, k, l, n, K, L, o, N, O, P, q, Q, r, e, s, t i
	var w, x, y, z, A, C, c i
	var f, D, R, E, F, g, G, S, H, d j
	h = 1
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if (l|n)&h == 0 {
		goto d
	}
	if k&1 != 0 {
		c = h
		goto a
	}
d:
	if n&1 == 0 {
		goto e
	}
	K = Fn13073(m, l0, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	return K
a:
	return c
e:
	if l&1 != 0 {
		goto f
	}
	o = 1
	N = Fn13402(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		c = o
		goto a
	}
	P = i(*B(p.Add(a, v(u(l0))+106)))
	if P&1 == 0 {
		goto c
	}
	c = o
	goto a
b:
	return 0
c:
	Q = i(*B(p.Add(a, v(u(l0))+98)))
	switch Q + -7 {
	case 0, 5:
		goto g
	default:
		c = 1
		goto a
	case 3:
		goto h
	case 4:
		goto i
	}
f:
	q = 1
	if k&q != 0 {
		c = q
		goto a
	}
	goto c
g:
	g = *J(p.Add(a, v(u(l0))+168))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = 1
	G = 63
	S = j(v(g) >> (uint(G) % 64))
	*B(p.Add(a, v(u(l1))+28)) = b(S)
	H = g >> (uint(G) % 64)
	d = g ^ H - H
	*I(p.Add(a, v(u(l1))+24)) = base.I32_wrap_i64(d) & 16777215
	t = 31
	*I(p.Add(a, v(u(l1))+8)) = base.I32_wrap_i64(j(v(d)>>41)) & t
	w = base.I32_wrap_i64(j(v(d) >> 24))
	x = 63
	*I(p.Add(a, v(u(l1))+20)) = w & x
	y = base.I32_wrap_i64(j(v(d) >> 46))
	z = 13
	A = base.I32_div_u_s(y, z)
	*I(p.Add(a, u(l1))) = A
	*I(p.Add(a, v(u(l1))+12)) = base.I32_wrap_i64(j(v(d)>>36)) & t
	*I(p.Add(a, v(u(l1))+16)) = i(u(w)>>6) & x
	*I(p.Add(a, v(u(l1))+4)) = y - A*z
	*I(p.Add(a, v(u(l1))+32)) = 2
	C = 0
	*I(p.Add(a, v(u(l1))+8)) = C
	*J(p.Add(a, u(l1))) = 0
	c = C
	goto a
h:
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	return 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	r = 0
	*I(p.Add(a, v(u(l1))+8)) = r
	*J(p.Add(a, u(l1))) = 0
	f = *J(p.Add(a, v(u(l0))+168))
	D = 63
	R = j(v(f) >> (uint(D) % 64))
	*B(p.Add(a, v(u(l1))+28)) = b(R)
	E = f >> (uint(D) % 64)
	F = f ^ E - E
	*I(p.Add(a, v(u(l1))+24)) = base.I32_wrap_i64(F) & 16777215
	e = base.I32_wrap_i64(j(v(F) >> 24))
	s = 63
	*I(p.Add(a, v(u(l1))+20)) = e & s
	*I(p.Add(a, v(u(l1))+16)) = i(u(e)>>6) & s
	*I(p.Add(a, v(u(l1))+12)) = i(u(e)>>12) & 1023
	return r
}
func Fn16267(m *base.Module) int32 {
	a := m.M
	var z, A, n, B, o, C, c, h, e, D, E, F, G, H, l, K i
	var L, N, O, P, Q, g, q, r, R, S, b, s, t, w, x, y i
	var T, U, V, W, X i
	var f, Y, Z, aa, d, ab, ac, ad, ae, af, ag j
	_, _, _, _ = L, N, O, V
	Fn29001(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17823748, 4)))
	switch A {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
b:
	H = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18366904, 4)))
	if l == H {
		goto f
	}
	Fn29003(m, l)
	a = m.M
	Fn9018(m, l, 12)
	a = m.M
	K = 0
	*I(p.Add(a, k[2])) = K
	L = Fn9544(m, 18366908)
	a = m.M
	N = Fn9515(m, 18366936)
	a = m.M
	O = Fn9515(m, 18366988)
	a = m.M
f:
	return 1
a:
	return 0
g:
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8))) = f
	*I(p.Add(a, u(e))) = c
	P = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 17823752, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 8))) = f
	*I(p.Add(a, k[3])) = P
	Q = m.G0
	g = Q - 32
	q = g + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = f
	r = g + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = f
	Y = *J(p.Add(a, v(u(g))+8))
	*J(p.Add(a, base.MemoryEA(m, 17823660, 0, 8))) = Y
	Z = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, 17823668, 0, 8))) = Z
	aa = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, 17823676, 0, 8))) = aa
	R = 0
	*I(p.Add(a, k[4])) = R
	S = m.G0
	b = S - 48
	s = b + 8
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = d
	t = b + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = d
	w = b + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = d
	x = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = d
	y = b + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = d
	ab = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, 17823688, 0, 8))) = ab
	ac = *J(p.Add(a, u(s)))
	*J(p.Add(a, base.MemoryEA(m, 17823696, 0, 8))) = ac
	ad = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, 17823704, 0, 8))) = ad
	ae = *J(p.Add(a, u(w)))
	*J(p.Add(a, base.MemoryEA(m, 17823712, 0, 8))) = ae
	af = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, 17823720, 0, 8))) = af
	ag = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, 17823728, 0, 8))) = ag
	T = *I(p.Add(a, u(c)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18400996, 4))) = 9034
	*I(p.Add(a, k[5])) = 9035
	*I(p.Add(a, k[6])) = 9036
	*I(p.Add(a, k[7])) = 9037
	return X
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = h
	e = Fn9013(m, 20, 9685386)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e != 0 {
		goto g
	}
	E = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 17823752, 4))) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	m.T0[F].(func(*base.Module, i))(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
e:
	o = Fn9013(m, 4, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	c = o
	h = 10839508
	goto c
d:
	n = Fn9013(m, 4, 9685386)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	c = n
	h = 10839440
	goto c
}
func Fn16438(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, G, q, d, e, H, c, K, r, f, L, s, g, t, h, N i
	var w, x, O, y, j, z, A, B, P, C, D, k, E, Q, R, S i
	var l, n, F, T, U, o i
d:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	G = *I(p.Add(a, v(u(l0))+8))
	q = *I(p.Add(a, v(u(l0))+12))
	if G == q {
		f = b
		goto a
	}
	d = q + -4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	H = *I(p.Add(a, u(l0)))
	if e != H {
		f = b
		goto a
	}
	*J(p.Add(a, u(l0))) = 0
	c = 0
	*I(p.Add(a, v(u(l0))+40)) = c
	*I(p.Add(a, u(d))) = c
	if e == c {
		r = c
		goto e
	}
	Fn9058(m, e)
	a = m.M
	K = *I(p.Add(a, v(u(l0))+40))
	r = K
e:
	*I(p.Add(a, v(u(l0))+12)) = d
	f = r
a:
	L = *I(p.Add(a, v(u(l0))+28))
	s = *I(p.Add(a, v(u(l0))+20))
	g = L - s
	t = 2
	h = g >> (uint(t) % 32)
	N = *I(p.Add(a, v(u(l0))+24))
	w = (N - s) >> (uint(t) % 32)
	x = *I(p.Add(a, v(u(l0))+36))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	y = x - (O + f + g)
	if u(x) < u(y) {
		goto f
	}
	j = y
g:
	z = *I(p.Add(a, v(u(l0))+32))
	A = z + 4
	if u(A) < u(z) {
		goto h
	}
	B = A
i:
	P = base.I32_div_u_s(j, B)
	C = w + P
	if u(h) < u(C) {
		goto j
	}
	D = 0
k:
	k = D + j
	if u(l1) <= u(k) {
		goto l
	}
	E = 1
	if (h-w)&1073733632 == 0 {
		o = E
		goto b
	}
	Fn16439(m, l0+20)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	R = *I(p.Add(a, v(u(l0))+28))
	S = *I(p.Add(a, v(u(l0))+20))
	if u(R-S) < u(g) {
		goto d
	}
	o = E
b:
	return o
l:
	if b != 0 {
		goto m
	}
	l = 32768
n:
	if u(l1) < u(l) {
		goto o
	}
	n = l1
p:
	if u(k) < u(n) {
		goto q
	}
	F = n
r:
	T = Fn16435(m, l0, F)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	o = T
	goto b
f:
	j = 0
	goto g
h:
	B = -1
	goto i
j:
	D = (h - C) << 2
	goto k
c:
	return 0
m:
	l = i(u(b)>>1) + b
	goto n
o:
	n = l
	goto p
q:
	F = k
	goto r
}
func Fn17711(m *base.Module, l0 int32) {
	a := m.M
	var q, c, G, d, e, r, H, s, f, J, g, t, h, w, K, x i
	var j, L, k, y, l, z, N, A, n, O, o, C, D, E, P, F i
	var Q i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c != 0 {
		G = Fn9478(m, c)
		a = m.M
		d = G
	} else {
		d = 0
	}
	if d == 0 {
	} else {
		base.MemoryCopy(m, q, c, d)
	}
	e = 0
	r = *I(p.Add(a, v(u(l0))+8))
	if r == e {
		s = e
	} else {
		H = Fn9478(m, r)
		a = m.M
		s = H
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if f == 0 {
		g = e
	} else {
		J = Fn9478(m, f)
		a = m.M
		g = J
	}
	t = q + s
	if g == 0 {
	} else {
		base.MemoryCopy(m, t, f, g)
	}
	h = 0
	w = *I(p.Add(a, v(u(l0))+12))
	if w == h {
		x = h
	} else {
		K = Fn9478(m, w)
		a = m.M
		x = K
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if j == 0 {
		k = h
	} else {
		L = Fn9478(m, j)
		a = m.M
		k = L
	}
	y = t + x
	if k == 0 {
	} else {
		base.MemoryCopy(m, y, j, k)
	}
	l = 0
	z = *I(p.Add(a, v(u(l0))+16))
	if z == l {
		A = l
	} else {
		N = Fn9478(m, z)
		a = m.M
		A = N
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if n == 0 {
		o = l
	} else {
		O = Fn9478(m, n)
		a = m.M
		o = O
	}
	C = y + A
	if o == 0 {
	} else {
		base.MemoryCopy(m, C, n, o)
	}
	D = 0
	E = *I(p.Add(a, v(u(l0))+20))
	if E == D {
		F = D
	} else {
		P = Fn9478(m, E)
		a = m.M
		F = P
	}
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C+F)), 0, 1))) = b(Q)
	return
}
func Fn17974(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var r, b, c, s, t, w, x, y, k, d, z, l, n, A, o, e i
	var B, q, C, D, E, F, G, K, L, N i
	var f, O, g, P j
	_, _, _, _ = x, C, F, K
	r = m.G0
	b = r - 64
	m.G0 = b
	c = Fn17561(m, l0+104)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = f
	t = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 126, 2))) = h(t)
	Fn17975(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17825816, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = y
	O = *J(p.Add(a, base.MemoryEA(m, 0, 17825824, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = O
	k = *I(p.Add(a, v(u(l0))+20))
	if k != 0 {
		l = k
		goto c
	}
	d = Fn9012(m, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	l = d
c:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = g
	*J(p.Add(a, v(u(b))+8)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = l2 & 4294967295
	if l1 != 0 {
		goto d
	}
	n = 10036784
e:
	*I(p.Add(a, v(u(b))+48)) = n
	Fn17600(m, b+8, b+48, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+20))
	if o != 0 {
		q = o
		goto f
	}
	e = Fn9012(m, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	q = e
f:
	C = Fn17708(m, c, b+32, b+8, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	K = Fn17561(m, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn17976(m, l0, 8, 0)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		m.G0 = b + 64
		return
	}
a:
	return
d:
	n = l1
	goto e
b:
	E = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = Fn17561(m, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
}
func Fn17991(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var r, b, c, s, t, w, x, y, k, d, z, l, n, A, o, e i
	var B, q, C, D, E, F, G, K, L, N i
	var f, O, g, P j
	_, _, _, _ = x, C, F, K
	r = m.G0
	b = r - 64
	m.G0 = b
	c = Fn17561(m, l0+104)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = f
	t = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 126, 2))) = h(t)
	Fn17978(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17825936, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = y
	O = *J(p.Add(a, base.MemoryEA(m, 0, 17825944, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = O
	k = *I(p.Add(a, v(u(l0))+20))
	if k != 0 {
		l = k
		goto c
	}
	d = Fn9012(m, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	l = d
c:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = g
	*J(p.Add(a, v(u(b))+8)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = l2 & 4294967295
	if l1 != 0 {
		goto d
	}
	n = 10036784
e:
	*I(p.Add(a, v(u(b))+48)) = n
	Fn17600(m, b+8, b+48, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+20))
	if o != 0 {
		q = o
		goto f
	}
	e = Fn9012(m, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	q = e
f:
	C = Fn17708(m, c, b+32, b+8, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	K = Fn17561(m, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn17976(m, l0, 16, 1)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		m.G0 = b + 64
		return
	}
a:
	return
d:
	n = l1
	goto e
b:
	E = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = Fn17561(m, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
}
func Fn18228(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, h, w, x, y, z, A, C, D, k, E, F, l, n, e i
	var c, o, G, H, J, K, L, N, O, P, Q, d, q, R, S, r i
	var T, f, V, W i
	var g, X j
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(s)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 132, 4)))
	g = m.T0[x].(func(*base.Module, i) j)(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = m.G1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+384)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8964, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 72, 4)))
	if D == 3 {
		goto d
	}
	k = *I(p.Add(a, v(u(l0))+116))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 106, 1))))
	if F != 1 {
		goto e
	}
d:
	l = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	if l == 0 {
		goto b
	}
c:
	return 0
a:
	return 0
f:
	V = 0
	*B(p.Add(a, v(u(l0))+106)) = b(V)
	W = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = W
	return d
b:
	R = *I(p.Add(a, v(u(l0))+44))
	S = i(*B(p.Add(a, v(u(l0))+40)))
	if S != 1 {
		goto g
	}
	r = 0
	*I(p.Add(a, v(u(l0))+36)) = r
	*B(p.Add(a, v(u(l0))+40)) = b(r)
	T = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, T)
	a = m.M
g:
	f = 0
	*B(p.Add(a, v(u(l0))+40)) = b(f)
	*I(p.Add(a, v(u(l0))+36)) = f
	*I(p.Add(a, v(u(l0))+28)) = f
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = R
	return l0 + 24
e:
	if g < 1 {
		goto h
	}
	X = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))))
	if v(g) < v(X) {
		goto i
	}
h:
	n = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(n)
	if n != 0 {
		goto c
	}
	goto b
i:
	e = *I(p.Add(a, v(u(l0))+44))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k+base.I32_wrap_i64(g)<<2)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if e == o {
		goto j
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	J = Fn9471(m, G, H)
	a = m.M
	if J != 0 {
		goto k
	}
j:
	K = *I(p.Add(a, u(c)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 144, 4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = N
l:
	if d != 0 {
		goto f
	}
	q = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(q)
	if q != 0 {
		goto c
	}
	goto b
k:
	P = Fn11996(m, e, c, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = P
	goto l
}
func Fn19276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, y, k, b, l, n, o, q, e, z, r, A, B, f, s, C i
	var D, E, F, g, t, G, H, K, L, c, N, O, h, w i
	var x, P j
	_, _ = E, K
	d = 0
	y = m.G0
	k = 16
	b = y - k
	m.G0 = b
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 8))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = d
	*I(p.Add(a, u(l0))) = 10116644
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = l2
	*I(p.Add(a, v(u(l0))+32)) = l4
	*I(p.Add(a, v(u(l0))+28)) = l3
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	if l == d {
		goto b
	}
	n = l0 + 8
	o = 0
	q = l
	e = d
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 32, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(z+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = r
	if r == 0 {
		h = q
		goto d
	}
	Fn19277(m, n, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	O = *I(p.Add(a, v(u(l5))+4))
	h = O
d:
	w = o + 1
	if u(w) < u(h) {
		o = w
		q = h
		e = e + 4
		goto c
	}
b:
	m.G0 = b + 16
	return l0
e:
	B = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	s = 0
	*I(p.Add(a, v(u(l0))+32)) = s
	if f == s {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	g = *I(p.Add(a, v(u(l0))+28))
	t = 0
	*I(p.Add(a, v(u(l0))+28)) = t
	if g == t {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	K = m.T0[H].(func(*base.Module, i) i)(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if c == 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+12)) = c
	N = *I(p.Add(a, v(u(l0))+16))
	Fn9018(m, c, N-c)
	a = m.M
h:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
a:
	return 0
}
func Fn19401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, n, o, q, D, E, c, F, r, G, K, s, t, L i
	var N, O, w, f, P, Q, g, R, x, k, S, T, l i
	var e, U, V, y, z j
	A = m.G0
	d = A - 32
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	o = *I(p.Add(a, v(u(l3))+24))
	if n == o {
		goto a
	}
	if u(n-o) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = C
	q = 0
	Fn52178(m, 1582, q, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	l = q
c:
	m.G0 = d + 32
	return l
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, E, 9685386)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if c == 0 {
		l = c
		goto c
	}
	r = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	G = *I(p.Add(a, v(u(l3))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	t = *I(p.Add(a, v(u(l3))+24))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G+K<<(uint(s)%32)+i(u(t)>>6)&67108860)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+t&255<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = U
	O = 12
	V = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	w = 15060140
	*I(p.Add(a, v(u(c))+44)) = w
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = w
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	P = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(P)
	Q = 256
	*H(p.Add(a, v(u(c))+96)) = h(Q)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
	*J(p.Add(a, v(u(c))+56)) = e
	R = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if R&4096 != 0 {
		goto e
	}
	x = 3
f:
	*I(p.Add(a, v(u(c))+52)) = x
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = y
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = z
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = N
	S = 31
	*B(p.Add(a, v(u(c))+104)) = b(S)
	T = 5
	*B(p.Add(a, v(u(c))+98)) = b(T)
	*I(p.Add(a, v(u(c))+80)) = 23
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 9847832
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = z
	l = c
	goto c
b:
	return 0
e:
	x = g
	goto f
}
func Fn19414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, n, o, q, D, E, c, F, r, G, K, s, t, L i
	var N, O, w, f, P, Q, g, R, x, k, S, T, l i
	var e, U, V, y, z j
	A = m.G0
	d = A - 32
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	o = *I(p.Add(a, v(u(l3))+24))
	if n == o {
		goto a
	}
	if u(n-o) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = C
	q = 0
	Fn52178(m, 1582, q, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	l = q
c:
	m.G0 = d + 32
	return l
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, E, 9685386)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if c == 0 {
		l = c
		goto c
	}
	r = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	G = *I(p.Add(a, v(u(l3))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	t = *I(p.Add(a, v(u(l3))+24))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G+K<<(uint(s)%32)+i(u(t)>>6)&67108860)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+t&255<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = U
	O = 12
	V = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	w = 15060140
	*I(p.Add(a, v(u(c))+44)) = w
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = w
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	P = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(P)
	Q = 256
	*H(p.Add(a, v(u(c))+96)) = h(Q)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
	*J(p.Add(a, v(u(c))+56)) = e
	R = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if R&4096 != 0 {
		goto e
	}
	x = 3
f:
	*I(p.Add(a, v(u(c))+52)) = x
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = y
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = z
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = N
	S = 31
	*B(p.Add(a, v(u(c))+104)) = b(S)
	T = 5
	*B(p.Add(a, v(u(c))+98)) = b(T)
	*I(p.Add(a, v(u(c))+80)) = 23
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 9848604
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = z
	l = c
	goto c
b:
	return 0
e:
	x = g
	goto f
}
func Fn19451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, n, o, q, D, E, c, F, r, G, K, s, t, L i
	var N, O, w, f, P, Q, g, R, x, k, S, T, l i
	var e, U, V, y, z j
	A = m.G0
	d = A - 32
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	o = *I(p.Add(a, v(u(l3))+24))
	if n == o {
		goto a
	}
	if u(n-o) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = C
	q = 0
	Fn52178(m, 1582, q, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	l = q
c:
	m.G0 = d + 32
	return l
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, E, 9685386)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if c == 0 {
		l = c
		goto c
	}
	r = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	G = *I(p.Add(a, v(u(l3))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	t = *I(p.Add(a, v(u(l3))+24))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G+K<<(uint(s)%32)+i(u(t)>>6)&67108860)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+t&255<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = U
	O = 12
	V = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	w = 15060140
	*I(p.Add(a, v(u(c))+44)) = w
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = w
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	P = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(P)
	Q = 256
	*H(p.Add(a, v(u(c))+96)) = h(Q)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
	*J(p.Add(a, v(u(c))+56)) = e
	R = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if R&4096 != 0 {
		goto e
	}
	x = 3
f:
	*I(p.Add(a, v(u(c))+52)) = x
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = y
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = z
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = N
	S = 31
	*B(p.Add(a, v(u(c))+104)) = b(S)
	T = 5
	*B(p.Add(a, v(u(c))+98)) = b(T)
	*I(p.Add(a, v(u(c))+80)) = 23
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 9850148
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = z
	l = c
	goto c
b:
	return 0
e:
	x = g
	goto f
}
func Fn19453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, n, o, q, D, E, c, F, r, G, K, s, t, L i
	var N, O, w, f, P, Q, g, R, x, k, S, T, l i
	var e, U, V, y, z j
	A = m.G0
	d = A - 32
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	o = *I(p.Add(a, v(u(l3))+24))
	if n == o {
		goto a
	}
	if u(n-o) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = C
	q = 0
	Fn52178(m, 1582, q, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	l = q
c:
	m.G0 = d + 32
	return l
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, E, 9685386)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if c == 0 {
		l = c
		goto c
	}
	r = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	G = *I(p.Add(a, v(u(l3))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	t = *I(p.Add(a, v(u(l3))+24))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G+K<<(uint(s)%32)+i(u(t)>>6)&67108860)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+t&255<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = U
	O = 12
	V = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	w = 15060140
	*I(p.Add(a, v(u(c))+44)) = w
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = w
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	P = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(P)
	Q = 256
	*H(p.Add(a, v(u(c))+96)) = h(Q)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
	*J(p.Add(a, v(u(c))+56)) = e
	R = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if R&4096 != 0 {
		goto e
	}
	x = 3
f:
	*I(p.Add(a, v(u(c))+52)) = x
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = y
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = z
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = N
	S = 31
	*B(p.Add(a, v(u(c))+104)) = b(S)
	T = 5
	*B(p.Add(a, v(u(c))+98)) = b(T)
	*I(p.Add(a, v(u(c))+80)) = 23
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 9852452
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = z
	l = c
	goto c
b:
	return 0
e:
	x = g
	goto f
}
func Fn19479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, n, o, q, D, E, c, F, r, G, K, s, t, L i
	var N, O, w, f, P, Q, g, R, x, k, S, T, l i
	var e, U, V, y, z j
	A = m.G0
	d = A - 32
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	o = *I(p.Add(a, v(u(l3))+24))
	if n == o {
		goto a
	}
	if u(n-o) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = C
	q = 0
	Fn52178(m, 1582, q, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	l = q
c:
	m.G0 = d + 32
	return l
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, E, 9685386)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if c == 0 {
		l = c
		goto c
	}
	r = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	G = *I(p.Add(a, v(u(l3))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	t = *I(p.Add(a, v(u(l3))+24))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G+K<<(uint(s)%32)+i(u(t)>>6)&67108860)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+t&255<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = U
	O = 12
	V = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	w = 15060140
	*I(p.Add(a, v(u(c))+44)) = w
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = w
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	P = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(P)
	Q = 256
	*H(p.Add(a, v(u(c))+96)) = h(Q)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
	*J(p.Add(a, v(u(c))+56)) = e
	R = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if R&4096 != 0 {
		goto e
	}
	x = 3
f:
	*I(p.Add(a, v(u(c))+52)) = x
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = y
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = z
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = N
	S = 31
	*B(p.Add(a, v(u(c))+104)) = b(S)
	T = 5
	*B(p.Add(a, v(u(c))+98)) = b(T)
	*I(p.Add(a, v(u(c))+80)) = 23
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 9842444
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = z
	l = c
	goto c
b:
	return 0
e:
	x = g
	goto f
}
func Fn19499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, d, E, n, o, q, F, G, c, K, r, L, N, s, t, O i
	var P, Q, w, f, R, S, g, T, x, k, y, z, l i
	var e, U, V, A, C j
	D = m.G0
	d = D - 32
	m.G0 = d
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	o = *I(p.Add(a, v(u(l3))+24))
	if n == o {
		goto a
	}
	if u(n-o) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = E
	q = 0
	Fn52178(m, 1582, q, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	l = q
c:
	m.G0 = d + 32
	return l
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, G, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if c == 0 {
		l = c
		goto c
	}
	r = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	L = *I(p.Add(a, v(u(l3))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	t = *I(p.Add(a, v(u(l3))+24))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(L+N<<(uint(s)%32)+i(u(t)>>6)&67108860)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+t&255<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = U
	Q = 12
	V = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+Q)), 0, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	w = 15060140
	*I(p.Add(a, v(u(c))+44)) = w
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = w
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	R = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(R)
	S = 256
	*H(p.Add(a, v(u(c))+96)) = h(S)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
	*J(p.Add(a, v(u(c))+56)) = e
	T = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if T&4096 != 0 {
		goto e
	}
	x = 3
f:
	*I(p.Add(a, v(u(c))+52)) = x
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = A
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = C
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	y = 0
	*I(p.Add(a, v(u(c))+112)) = y
	*I(p.Add(a, v(u(c))+120)) = P
	z = 10
	*B(p.Add(a, v(u(c))+98)) = b(z)
	*B(p.Add(a, v(u(c))+104)) = b(y)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = z
	*I(p.Add(a, u(c))) = 9806496
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = C
	l = c
	goto c
b:
	return 0
e:
	x = g
	goto f
}
func Fn19522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d, D, q, r, s, E, F, c, G, t, K, L, w, x, N i
	var O, P, y, g, Q, R, k, S, z, f, l, n i
	var e, T, U, A, o j
	C = m.G0
	d = C - 32
	m.G0 = d
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	r = *I(p.Add(a, v(u(l3))+24))
	if q == r {
		goto a
	}
	if u(q-r) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = D
	s = 0
	Fn52178(m, 1582, s, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	n = s
c:
	m.G0 = d + 32
	return n
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 184, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if c == 0 {
		n = c
		goto c
	}
	t = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	K = *I(p.Add(a, v(u(l3))+20))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	w = 2
	x = *I(p.Add(a, v(u(l3))+24))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+L<<(uint(w)%32)+i(u(x)>>6)&67108860)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+x&255<<(uint(w)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	T = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = T
	P = 12
	U = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	y = 15060140
	*I(p.Add(a, v(u(c))+44)) = y
	g = 0
	*B(p.Add(a, v(u(c))+40)) = b(g)
	*I(p.Add(a, v(u(c))+36)) = g
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = g
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	Q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Q)
	R = 256
	*H(p.Add(a, v(u(c))+96)) = h(R)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	k = 1
	*B(p.Add(a, v(u(c))+76)) = b(k)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(k)
	*J(p.Add(a, v(u(c))+56)) = e
	S = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if S&4096 != 0 {
		goto e
	}
	z = 3
f:
	*I(p.Add(a, v(u(c))+52)) = z
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = A
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = o
	f = 1
	*I(p.Add(a, v(u(c))+136)) = f
	*B(p.Add(a, v(u(c))+132)) = b(f)
	*I(p.Add(a, v(u(c))+128)) = f
	l = 0
	*I(p.Add(a, v(u(c))+112)) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(l)
	*I(p.Add(a, v(u(c))+172)) = l
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = o
	*I(p.Add(a, v(u(c))+120)) = O
	*I(p.Add(a, v(u(c))+52)) = f
	*I(p.Add(a, u(c))) = 10206900
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = o
	n = c
	goto c
b:
	return 0
e:
	z = k
	goto f
}
func Fn19524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d, D, q, r, s, E, F, c, G, t, K, L, w, x, N i
	var O, P, y, g, Q, R, k, S, z, f, l, n i
	var e, T, U, A, o j
	C = m.G0
	d = C - 32
	m.G0 = d
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	r = *I(p.Add(a, v(u(l3))+24))
	if q == r {
		goto a
	}
	if u(q-r) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = D
	s = 0
	Fn52178(m, 1582, s, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	n = s
c:
	m.G0 = d + 32
	return n
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 184, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if c == 0 {
		n = c
		goto c
	}
	t = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	K = *I(p.Add(a, v(u(l3))+20))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	w = 2
	x = *I(p.Add(a, v(u(l3))+24))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+L<<(uint(w)%32)+i(u(x)>>6)&67108860)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+x&255<<(uint(w)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	T = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = T
	P = 12
	U = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	y = 15060140
	*I(p.Add(a, v(u(c))+44)) = y
	g = 0
	*B(p.Add(a, v(u(c))+40)) = b(g)
	*I(p.Add(a, v(u(c))+36)) = g
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = g
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	Q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Q)
	R = 256
	*H(p.Add(a, v(u(c))+96)) = h(R)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	k = 1
	*B(p.Add(a, v(u(c))+76)) = b(k)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(k)
	*J(p.Add(a, v(u(c))+56)) = e
	S = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if S&4096 != 0 {
		goto e
	}
	z = 3
f:
	*I(p.Add(a, v(u(c))+52)) = z
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = A
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = o
	f = 1
	*I(p.Add(a, v(u(c))+136)) = f
	*B(p.Add(a, v(u(c))+132)) = b(f)
	*I(p.Add(a, v(u(c))+128)) = f
	l = 0
	*I(p.Add(a, v(u(c))+112)) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(l)
	*I(p.Add(a, v(u(c))+172)) = l
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = o
	*I(p.Add(a, v(u(c))+120)) = O
	*I(p.Add(a, v(u(c))+52)) = f
	*I(p.Add(a, u(c))) = 10207680
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = o
	n = c
	goto c
b:
	return 0
e:
	z = k
	goto f
}
func Fn19576(m *base.Module, l0 int32) {
	a := m.M
	var h, j, k, c, l, n, o, q, d, r, s, e, t, w, f, x i
	var y, g, z i
	_ = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10031420
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 972, 4)))
		Fn9058(m, j)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 10020360
	k = i(*B(p.Add(a, v(u(l0))+956)))
	if k != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+952)) = c
		*B(p.Add(a, v(u(l0))+956)) = b(c)
		l = *I(p.Add(a, v(u(l0))+940))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+940)) = 0
	}
	*I(p.Add(a, u(l0))) = 10035672
	n = Fn17278(m, l0+220)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return
	}
	q = i(*B(p.Add(a, v(u(l0))+216)))
	if q != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+212)) = d
		*B(p.Add(a, v(u(l0))+216)) = b(d)
		r = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, r)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	s = i(*B(p.Add(a, v(u(l0))+196)))
	if s != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+192)) = e
		*B(p.Add(a, v(u(l0))+196)) = b(e)
		t = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, t)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	w = i(*B(p.Add(a, v(u(l0))+176)))
	if w != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+172)) = f
		*B(p.Add(a, v(u(l0))+176)) = b(f)
		x = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, x)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	y = i(*B(p.Add(a, v(u(l0))+40)))
	if y != 1 {
	} else {
		g = 0
		*I(p.Add(a, v(u(l0))+36)) = g
		*B(p.Add(a, v(u(l0))+40)) = b(g)
		z = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, z)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn19580(m *base.Module, l0 int32) {
	a := m.M
	var h, j, k, c, l, n, o, q, d, r, s, e, t, w, f, x i
	var y, g, z i
	_ = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10031420
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 972, 4)))
		Fn9058(m, j)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 10020360
	k = i(*B(p.Add(a, v(u(l0))+956)))
	if k != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+952)) = c
		*B(p.Add(a, v(u(l0))+956)) = b(c)
		l = *I(p.Add(a, v(u(l0))+940))
		Fn9058(m, l)
		a = m.M
		*J(p.Add(a, v(u(l0))+940)) = 0
	}
	*I(p.Add(a, u(l0))) = 10035672
	n = Fn17278(m, l0+220)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return
	}
	q = i(*B(p.Add(a, v(u(l0))+216)))
	if q != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+212)) = d
		*B(p.Add(a, v(u(l0))+216)) = b(d)
		r = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, r)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	s = i(*B(p.Add(a, v(u(l0))+196)))
	if s != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+192)) = e
		*B(p.Add(a, v(u(l0))+196)) = b(e)
		t = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, t)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	w = i(*B(p.Add(a, v(u(l0))+176)))
	if w != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+172)) = f
		*B(p.Add(a, v(u(l0))+176)) = b(f)
		x = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, x)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	y = i(*B(p.Add(a, v(u(l0))+40)))
	if y != 1 {
	} else {
		g = 0
		*I(p.Add(a, v(u(l0))+36)) = g
		*B(p.Add(a, v(u(l0))+40)) = b(g)
		z = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, z)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn19608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d, D, n, o, q, E, F, c, G, r, K, L, s, t, N i
	var O, P, w, f, Q, R, g, S, x, k, y, T, l i
	var e, U, V, z, A j
	C = m.G0
	d = C - 32
	m.G0 = d
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	o = *I(p.Add(a, v(u(l3))+24))
	if n == o {
		goto a
	}
	if u(n-o) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = D
	q = 0
	Fn52178(m, 1582, q, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	l = q
c:
	m.G0 = d + 32
	return l
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if c == 0 {
		l = c
		goto c
	}
	r = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	K = *I(p.Add(a, v(u(l3))+20))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	t = *I(p.Add(a, v(u(l3))+24))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+L<<(uint(s)%32)+i(u(t)>>6)&67108860)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+t&255<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = U
	P = 12
	V = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	w = 15060140
	*I(p.Add(a, v(u(c))+44)) = w
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = w
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	Q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Q)
	R = 256
	*H(p.Add(a, v(u(c))+96)) = h(R)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
	*J(p.Add(a, v(u(c))+56)) = e
	S = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if S&4096 != 0 {
		goto e
	}
	x = 3
f:
	*I(p.Add(a, v(u(c))+52)) = x
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = z
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = A
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = O
	y = 10
	*B(p.Add(a, v(u(c))+98)) = b(y)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = y
	T = 256
	*H(p.Add(a, v(u(c))+104)) = h(T)
	*I(p.Add(a, u(c))) = 9818264
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = A
	l = c
	goto c
b:
	return 0
e:
	x = g
	goto f
}
func Fn19621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, n, o, q, D, E, c, F, r, G, K, s, t, L i
	var N, O, w, f, P, Q, g, R, x, k, S, T, l i
	var e, U, V, y, z j
	A = m.G0
	d = A - 32
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	o = *I(p.Add(a, v(u(l3))+24))
	if n == o {
		goto a
	}
	if u(n-o) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = C
	q = 0
	Fn52178(m, 1582, q, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	l = q
c:
	m.G0 = d + 32
	return l
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, E, 9685386)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if c == 0 {
		l = c
		goto c
	}
	r = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	G = *I(p.Add(a, v(u(l3))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	t = *I(p.Add(a, v(u(l3))+24))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G+K<<(uint(s)%32)+i(u(t)>>6)&67108860)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+t&255<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = U
	O = 12
	V = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	w = 15060140
	*I(p.Add(a, v(u(c))+44)) = w
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = w
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	P = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(P)
	Q = 256
	*H(p.Add(a, v(u(c))+96)) = h(Q)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
	*J(p.Add(a, v(u(c))+56)) = e
	R = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if R&4096 != 0 {
		goto e
	}
	x = 3
f:
	*I(p.Add(a, v(u(c))+52)) = x
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = y
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = z
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = N
	S = 31
	*B(p.Add(a, v(u(c))+104)) = b(S)
	T = 5
	*B(p.Add(a, v(u(c))+98)) = b(T)
	*I(p.Add(a, v(u(c))+80)) = 23
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 9843212
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = z
	l = c
	goto c
b:
	return 0
e:
	x = g
	goto f
}
func Fn19629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, n, o, q, D, E, c, F, r, G, K, s, t, L i
	var N, O, w, f, P, Q, g, R, x, k, S, T, l i
	var e, U, V, y, z j
	A = m.G0
	d = A - 32
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	o = *I(p.Add(a, v(u(l3))+24))
	if n == o {
		goto a
	}
	if u(n-o) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = C
	q = 0
	Fn52178(m, 1582, q, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	l = q
c:
	m.G0 = d + 32
	return l
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, E, 9685386)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if c == 0 {
		l = c
		goto c
	}
	r = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	G = *I(p.Add(a, v(u(l3))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	t = *I(p.Add(a, v(u(l3))+24))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G+K<<(uint(s)%32)+i(u(t)>>6)&67108860)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+t&255<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = U
	O = 12
	V = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	w = 15060140
	*I(p.Add(a, v(u(c))+44)) = w
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = w
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	P = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(P)
	Q = 256
	*H(p.Add(a, v(u(c))+96)) = h(Q)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
	*J(p.Add(a, v(u(c))+56)) = e
	R = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if R&4096 != 0 {
		goto e
	}
	x = 3
f:
	*I(p.Add(a, v(u(c))+52)) = x
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = y
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = z
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = N
	S = 31
	*B(p.Add(a, v(u(c))+104)) = b(S)
	T = 5
	*B(p.Add(a, v(u(c))+98)) = b(T)
	*I(p.Add(a, v(u(c))+80)) = 23
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 9845520
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = z
	l = c
	goto c
b:
	return 0
e:
	x = g
	goto f
}
func Fn19631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, n, o, q, D, E, c, F, r, G, K, s, t, L i
	var N, O, w, f, P, Q, g, R, x, k, S, T, l i
	var e, U, V, y, z j
	A = m.G0
	d = A - 32
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	o = *I(p.Add(a, v(u(l3))+24))
	if n == o {
		goto a
	}
	if u(n-o) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = C
	q = 0
	Fn52178(m, 1582, q, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	l = q
c:
	m.G0 = d + 32
	return l
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, E, 9685386)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if c == 0 {
		l = c
		goto c
	}
	r = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	G = *I(p.Add(a, v(u(l3))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	t = *I(p.Add(a, v(u(l3))+24))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G+K<<(uint(s)%32)+i(u(t)>>6)&67108860)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+t&255<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = U
	O = 12
	V = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	w = 15060140
	*I(p.Add(a, v(u(c))+44)) = w
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = w
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	P = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(P)
	Q = 256
	*H(p.Add(a, v(u(c))+96)) = h(Q)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
	*J(p.Add(a, v(u(c))+56)) = e
	R = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if R&4096 != 0 {
		goto e
	}
	x = 3
f:
	*I(p.Add(a, v(u(c))+52)) = x
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = y
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = z
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = N
	S = 31
	*B(p.Add(a, v(u(c))+104)) = b(S)
	T = 5
	*B(p.Add(a, v(u(c))+98)) = b(T)
	*I(p.Add(a, v(u(c))+80)) = 23
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 9844748
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = z
	l = c
	goto c
b:
	return 0
e:
	x = g
	goto f
}
func Fn19729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d, D, q, r, s, E, F, c, G, t, K, L, w, x, N i
	var O, P, y, g, Q, R, k, S, z, f, l, n i
	var e, T, U, A, o j
	C = m.G0
	d = C - 32
	m.G0 = d
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	r = *I(p.Add(a, v(u(l3))+24))
	if q == r {
		goto a
	}
	if u(q-r) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = D
	s = 0
	Fn52178(m, 1582, s, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	n = s
c:
	m.G0 = d + 32
	return n
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 184, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if c == 0 {
		n = c
		goto c
	}
	t = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	K = *I(p.Add(a, v(u(l3))+20))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	w = 2
	x = *I(p.Add(a, v(u(l3))+24))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+L<<(uint(w)%32)+i(u(x)>>6)&67108860)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+x&255<<(uint(w)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	T = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = T
	P = 12
	U = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	y = 15060140
	*I(p.Add(a, v(u(c))+44)) = y
	g = 0
	*B(p.Add(a, v(u(c))+40)) = b(g)
	*I(p.Add(a, v(u(c))+36)) = g
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = g
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	Q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Q)
	R = 256
	*H(p.Add(a, v(u(c))+96)) = h(R)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	k = 1
	*B(p.Add(a, v(u(c))+76)) = b(k)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(k)
	*J(p.Add(a, v(u(c))+56)) = e
	S = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if S&4096 != 0 {
		goto e
	}
	z = 3
f:
	*I(p.Add(a, v(u(c))+52)) = z
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = A
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = o
	f = 1
	*I(p.Add(a, v(u(c))+136)) = f
	*B(p.Add(a, v(u(c))+132)) = b(f)
	*I(p.Add(a, v(u(c))+128)) = f
	l = 0
	*I(p.Add(a, v(u(c))+112)) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(l)
	*I(p.Add(a, v(u(c))+172)) = l
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = o
	*I(p.Add(a, v(u(c))+120)) = O
	*I(p.Add(a, v(u(c))+52)) = f
	*I(p.Add(a, u(c))) = 10046144
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = o
	n = c
	goto c
b:
	return 0
e:
	z = k
	goto f
}
func Fn19735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, n, o, q, D, E, c, F, r, G, K, s, t, L i
	var N, O, w, f, P, Q, g, R, x, k, S, T, l i
	var e, U, V, y, z j
	A = m.G0
	d = A - 32
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	o = *I(p.Add(a, v(u(l3))+24))
	if n == o {
		goto a
	}
	if u(n-o) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = C
	q = 0
	Fn52178(m, 1582, q, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	l = q
c:
	m.G0 = d + 32
	return l
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, E, 9685386)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if c == 0 {
		l = c
		goto c
	}
	r = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	G = *I(p.Add(a, v(u(l3))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	t = *I(p.Add(a, v(u(l3))+24))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G+K<<(uint(s)%32)+i(u(t)>>6)&67108860)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+t&255<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = U
	O = 12
	V = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	w = 15060140
	*I(p.Add(a, v(u(c))+44)) = w
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = w
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	P = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(P)
	Q = 256
	*H(p.Add(a, v(u(c))+96)) = h(Q)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
	*J(p.Add(a, v(u(c))+56)) = e
	R = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if R&4096 != 0 {
		goto e
	}
	x = 3
f:
	*I(p.Add(a, v(u(c))+52)) = x
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = y
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = z
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = N
	S = 31
	*B(p.Add(a, v(u(c))+104)) = b(S)
	T = 5
	*B(p.Add(a, v(u(c))+98)) = b(T)
	*I(p.Add(a, v(u(c))+80)) = 23
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 9850916
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = z
	l = c
	goto c
b:
	return 0
e:
	x = g
	goto f
}
func Fn19751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, n, o, q, D, E, c, F, r, G, K, s, t, L i
	var N, O, w, f, P, Q, g, R, x, k, S, T, l i
	var e, U, V, y, z j
	A = m.G0
	d = A - 32
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	o = *I(p.Add(a, v(u(l3))+24))
	if n == o {
		goto a
	}
	if u(n-o) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = C
	q = 0
	Fn52178(m, 1582, q, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	l = q
c:
	m.G0 = d + 32
	return l
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, E, 9685386)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if c == 0 {
		l = c
		goto c
	}
	r = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	G = *I(p.Add(a, v(u(l3))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	t = *I(p.Add(a, v(u(l3))+24))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G+K<<(uint(s)%32)+i(u(t)>>6)&67108860)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+t&255<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = U
	O = 12
	V = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	w = 15060140
	*I(p.Add(a, v(u(c))+44)) = w
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = w
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	P = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(P)
	Q = 256
	*H(p.Add(a, v(u(c))+96)) = h(Q)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
	*J(p.Add(a, v(u(c))+56)) = e
	R = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if R&4096 != 0 {
		goto e
	}
	x = 3
f:
	*I(p.Add(a, v(u(c))+52)) = x
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = y
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = z
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = N
	S = 31
	*B(p.Add(a, v(u(c))+104)) = b(S)
	T = 5
	*B(p.Add(a, v(u(c))+98)) = b(T)
	*I(p.Add(a, v(u(c))+80)) = 23
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 9846292
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = z
	l = c
	goto c
b:
	return 0
e:
	x = g
	goto f
}
func Fn19757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, n, o, q, D, E, c, F, r, G, K, s, t, L i
	var N, O, w, f, P, Q, g, R, x, k, S, T, l i
	var e, U, V, y, z j
	A = m.G0
	d = A - 32
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	o = *I(p.Add(a, v(u(l3))+24))
	if n == o {
		goto a
	}
	if u(n-o) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = C
	q = 0
	Fn52178(m, 1582, q, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	l = q
c:
	m.G0 = d + 32
	return l
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, E, 9685386)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if c == 0 {
		l = c
		goto c
	}
	r = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	G = *I(p.Add(a, v(u(l3))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	t = *I(p.Add(a, v(u(l3))+24))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G+K<<(uint(s)%32)+i(u(t)>>6)&67108860)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+t&255<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = U
	O = 12
	V = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	w = 15060140
	*I(p.Add(a, v(u(c))+44)) = w
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = w
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	P = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(P)
	Q = 256
	*H(p.Add(a, v(u(c))+96)) = h(Q)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
	*J(p.Add(a, v(u(c))+56)) = e
	R = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if R&4096 != 0 {
		goto e
	}
	x = 3
f:
	*I(p.Add(a, v(u(c))+52)) = x
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = y
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = z
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = N
	S = 31
	*B(p.Add(a, v(u(c))+104)) = b(S)
	T = 5
	*B(p.Add(a, v(u(c))+98)) = b(T)
	*I(p.Add(a, v(u(c))+80)) = 23
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 10874420
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = z
	l = c
	goto c
b:
	return 0
e:
	x = g
	goto f
}
func Fn19813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, d, F, G, K, o, L, N, c, O, q, P, Q, g, r, k i
	var s, t, R, w, S, f, x, T, U, V, y, l, W, X, Y, z i
	var A, n i
	var e, Z, aa, C, D j
	E = m.G0
	d = E - 32
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	K = *I(p.Add(a, v(u(l3))+24))
	if G-K == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = F
	o = 0
	Fn52178(m, 1582, o, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = o
b:
	m.G0 = d + 32
	return n
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, N, 9685386)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c == 0 {
		n = c
		goto b
	}
	q = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	P = *I(p.Add(a, v(u(l3))+20))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = 2
	r = P + Q<<(uint(g)%32)
	k = *I(p.Add(a, v(u(l3))+24))
	s = 6
	t = 67108860
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(k)>>(uint(s)%32))&t)), 0, 4)))
	w = 255
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+k&w<<(uint(g)%32))), 0, 4)))
	f = 1
	x = k + f
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(x)>>(uint(s)%32))&t)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+x&w<<(uint(g)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = Z
	V = 12
	aa = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+V)), 0, 8))) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	y = 15060140
	*I(p.Add(a, v(u(c))+44)) = y
	l = 0
	*B(p.Add(a, v(u(c))+40)) = b(l)
	*I(p.Add(a, v(u(c))+36)) = l
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = l
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	W = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(W)
	X = 256
	*H(p.Add(a, v(u(c))+96)) = h(X)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = e
	Y = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if Y&4096 != 0 {
		goto e
	}
	z = 3
f:
	*I(p.Add(a, v(u(c))+52)) = z
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = C
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = D
	A = 1
	*I(p.Add(a, v(u(c))+136)) = A
	*B(p.Add(a, v(u(c))+132)) = b(A)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = U
	*I(p.Add(a, v(u(c))+120)) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 37
	*I(p.Add(a, u(c))) = 10859484
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = D
	n = c
	goto b
a:
	return 0
e:
	z = f
	goto f
}
func Fn19815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d, D, q, r, s, E, F, c, G, t, K, L, w, x, N i
	var O, P, y, g, Q, R, k, S, z, f, l, n i
	var e, T, U, A, o j
	C = m.G0
	d = C - 32
	m.G0 = d
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	r = *I(p.Add(a, v(u(l3))+24))
	if q == r {
		goto a
	}
	if u(q-r) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = D
	s = 0
	Fn52178(m, 1582, s, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	n = s
c:
	m.G0 = d + 32
	return n
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 184, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if c == 0 {
		n = c
		goto c
	}
	t = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	K = *I(p.Add(a, v(u(l3))+20))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	w = 2
	x = *I(p.Add(a, v(u(l3))+24))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+L<<(uint(w)%32)+i(u(x)>>6)&67108860)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+x&255<<(uint(w)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	T = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = T
	P = 12
	U = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	y = 15060140
	*I(p.Add(a, v(u(c))+44)) = y
	g = 0
	*B(p.Add(a, v(u(c))+40)) = b(g)
	*I(p.Add(a, v(u(c))+36)) = g
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = g
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	Q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Q)
	R = 256
	*H(p.Add(a, v(u(c))+96)) = h(R)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	k = 1
	*B(p.Add(a, v(u(c))+76)) = b(k)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(k)
	*J(p.Add(a, v(u(c))+56)) = e
	S = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if S&4096 != 0 {
		goto e
	}
	z = 3
f:
	*I(p.Add(a, v(u(c))+52)) = z
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = A
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = o
	f = 1
	*I(p.Add(a, v(u(c))+136)) = f
	*B(p.Add(a, v(u(c))+132)) = b(f)
	*I(p.Add(a, v(u(c))+128)) = f
	l = 0
	*I(p.Add(a, v(u(c))+112)) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(l)
	*I(p.Add(a, v(u(c))+172)) = l
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = o
	*I(p.Add(a, v(u(c))+120)) = O
	*I(p.Add(a, v(u(c))+52)) = f
	*I(p.Add(a, u(c))) = 10849332
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = o
	n = c
	goto c
b:
	return 0
e:
	z = k
	goto f
}
func Fn19825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, d, F, G, K, o, L, N, c, O, q, P, Q, g, r, k i
	var s, t, R, w, S, f, x, T, U, V, y, l, W, X, Y, z i
	var A, n i
	var e, Z, aa, C, D j
	E = m.G0
	d = E - 32
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	K = *I(p.Add(a, v(u(l3))+24))
	if G-K == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = F
	o = 0
	Fn52178(m, 1582, o, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = o
b:
	m.G0 = d + 32
	return n
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, N, 9685386)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c == 0 {
		n = c
		goto b
	}
	q = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	P = *I(p.Add(a, v(u(l3))+20))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = 2
	r = P + Q<<(uint(g)%32)
	k = *I(p.Add(a, v(u(l3))+24))
	s = 6
	t = 67108860
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(k)>>(uint(s)%32))&t)), 0, 4)))
	w = 255
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+k&w<<(uint(g)%32))), 0, 4)))
	f = 1
	x = k + f
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(x)>>(uint(s)%32))&t)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+x&w<<(uint(g)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = Z
	V = 12
	aa = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+V)), 0, 8))) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	y = 15060140
	*I(p.Add(a, v(u(c))+44)) = y
	l = 0
	*B(p.Add(a, v(u(c))+40)) = b(l)
	*I(p.Add(a, v(u(c))+36)) = l
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = l
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	W = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(W)
	X = 256
	*H(p.Add(a, v(u(c))+96)) = h(X)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = e
	Y = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if Y&4096 != 0 {
		goto e
	}
	z = 3
f:
	*I(p.Add(a, v(u(c))+52)) = z
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = C
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = D
	A = 1
	*I(p.Add(a, v(u(c))+136)) = A
	*B(p.Add(a, v(u(c))+132)) = b(A)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = U
	*I(p.Add(a, v(u(c))+120)) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 38
	*I(p.Add(a, u(c))) = 10859484
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = D
	n = c
	goto b
a:
	return 0
e:
	z = f
	goto f
}
func Fn19934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, d, F, G, K, o, L, N, c, O, q, P, Q, g, r, k i
	var s, t, R, w, S, f, x, T, U, V, y, l, W, X, Y, z i
	var A, n i
	var e, Z, aa, C, D j
	E = m.G0
	d = E - 32
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	K = *I(p.Add(a, v(u(l3))+24))
	if G-K == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = F
	o = 0
	Fn52178(m, 1582, o, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = o
b:
	m.G0 = d + 32
	return n
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, N, 9685386)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c == 0 {
		n = c
		goto b
	}
	q = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	P = *I(p.Add(a, v(u(l3))+20))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = 2
	r = P + Q<<(uint(g)%32)
	k = *I(p.Add(a, v(u(l3))+24))
	s = 6
	t = 67108860
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(k)>>(uint(s)%32))&t)), 0, 4)))
	w = 255
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+k&w<<(uint(g)%32))), 0, 4)))
	f = 1
	x = k + f
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(x)>>(uint(s)%32))&t)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+x&w<<(uint(g)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = Z
	V = 12
	aa = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+V)), 0, 8))) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	y = 15060140
	*I(p.Add(a, v(u(c))+44)) = y
	l = 0
	*B(p.Add(a, v(u(c))+40)) = b(l)
	*I(p.Add(a, v(u(c))+36)) = l
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = l
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	W = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(W)
	X = 256
	*H(p.Add(a, v(u(c))+96)) = h(X)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = e
	Y = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if Y&4096 != 0 {
		goto e
	}
	z = 3
f:
	*I(p.Add(a, v(u(c))+52)) = z
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = C
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = D
	A = 1
	*I(p.Add(a, v(u(c))+136)) = A
	*B(p.Add(a, v(u(c))+132)) = b(A)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = U
	*I(p.Add(a, v(u(c))+120)) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = 36
	*I(p.Add(a, u(c))) = 10859484
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = D
	n = c
	goto b
a:
	return 0
e:
	z = f
	goto f
}
func Fn19972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, n, o, q, D, E, c, F, r, G, K, s, t, L i
	var N, O, w, f, P, Q, g, R, x, k, S, T, l i
	var e, U, V, y, z j
	A = m.G0
	d = A - 32
	m.G0 = d
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	o = *I(p.Add(a, v(u(l3))+24))
	if n == o {
		goto a
	}
	if u(n-o) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = C
	q = 0
	Fn52178(m, 1582, q, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	l = q
c:
	m.G0 = d + 32
	return l
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, E, 9685386)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if c == 0 {
		l = c
		goto c
	}
	r = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	G = *I(p.Add(a, v(u(l3))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	t = *I(p.Add(a, v(u(l3))+24))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G+K<<(uint(s)%32)+i(u(t)>>6)&67108860)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+t&255<<(uint(s)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	U = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = U
	O = 12
	V = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	w = 15060140
	*I(p.Add(a, v(u(c))+44)) = w
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = w
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	P = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(P)
	Q = 256
	*H(p.Add(a, v(u(c))+96)) = h(Q)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
	*J(p.Add(a, v(u(c))+56)) = e
	R = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if R&4096 != 0 {
		goto e
	}
	x = 3
f:
	*I(p.Add(a, v(u(c))+52)) = x
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = y
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = z
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = N
	S = 31
	*B(p.Add(a, v(u(c))+104)) = b(S)
	T = 5
	*B(p.Add(a, v(u(c))+98)) = b(T)
	*I(p.Add(a, v(u(c))+80)) = 23
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 9851684
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = z
	l = c
	goto c
b:
	return 0
e:
	x = g
	goto f
}
func Fn19992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d, D, q, r, s, E, F, c, G, t, K, L, w, x, N i
	var O, P, y, g, Q, R, k, S, z, f, l, n i
	var e, T, U, A, o j
	C = m.G0
	d = C - 32
	m.G0 = d
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	r = *I(p.Add(a, v(u(l3))+24))
	if q == r {
		goto a
	}
	if u(q-r) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = D
	s = 0
	Fn52178(m, 1582, s, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	n = s
c:
	m.G0 = d + 32
	return n
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 184, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if c == 0 {
		n = c
		goto c
	}
	t = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	K = *I(p.Add(a, v(u(l3))+20))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	w = 2
	x = *I(p.Add(a, v(u(l3))+24))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+L<<(uint(w)%32)+i(u(x)>>6)&67108860)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+x&255<<(uint(w)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	T = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = T
	P = 12
	U = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	y = 15060140
	*I(p.Add(a, v(u(c))+44)) = y
	g = 0
	*B(p.Add(a, v(u(c))+40)) = b(g)
	*I(p.Add(a, v(u(c))+36)) = g
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = g
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	Q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Q)
	R = 256
	*H(p.Add(a, v(u(c))+96)) = h(R)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	k = 1
	*B(p.Add(a, v(u(c))+76)) = b(k)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(k)
	*J(p.Add(a, v(u(c))+56)) = e
	S = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if S&4096 != 0 {
		goto e
	}
	z = 3
f:
	*I(p.Add(a, v(u(c))+52)) = z
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = A
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = o
	f = 1
	*I(p.Add(a, v(u(c))+136)) = f
	*B(p.Add(a, v(u(c))+132)) = b(f)
	*I(p.Add(a, v(u(c))+128)) = f
	l = 0
	*I(p.Add(a, v(u(c))+112)) = l
	*I(p.Add(a, v(u(c))+120)) = O
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(l)
	*I(p.Add(a, v(u(c))+172)) = l
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = o
	*I(p.Add(a, u(c))) = 10076376
	*B(p.Add(a, v(u(c))+105)) = b(f)
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = o
	n = c
	goto c
b:
	return 0
e:
	z = k
	goto f
}
func Fn20151(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, c, h, k, l, d, e, n, o, q, r, s, t, w, x, y i
	var z, A, C, D, E, F, G, H, J, K, L, N i
	var O, f j
	g = m.G0
	c = g - 48
	m.G0 = c
	Fn20152(m, c+40, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn20153(m, c+32, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn20149(m, c+24, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if e != 1 {
		goto c
	}
	if u(d) < 2 {
		goto c
	}
	*I(p.Add(a, u(c))) = 1374645
	Fn52178(m, 1210, 0, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(o)
b:
	f = 0
e:
	m.G0 = c + 48
	return f
a:
	return 0
c:
	q = Fn20147(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto d
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if s&1 == 0 {
		goto d
	}
	t = i(*B(p.Add(a, v(u(c))+36)))
	if t&e != 0 {
		goto f
	}
d:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(w)
	goto b
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	y = *I(p.Add(a, v(u(l0))+116))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	A = *I(p.Add(a, v(u(c))+40))
	C = *I(p.Add(a, v(u(c))+32))
	Fn22691(m, c+16, x, z, A, C, base.B2i32(d != 0))
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = m.G1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8964, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 72, 4)))
	if H == 3 {
		J = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(J)
		goto b
	}
	K = i(*B(p.Add(a, v(u(c))+20)))
	if K == 1 {
		L = 0
		*B(p.Add(a, v(u(l0))+106)) = b(L)
		O = j(*I(p.Add(a, v(u(c))+16)))
		f = O
		goto e
	}
	N = 1
	*B(p.Add(a, v(u(l0))+106)) = b(N)
	goto b
}
func Fn22490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, c, o, q, r, s, b, t, w, K, L, N, O, x, y, P i
	var e, f, g, z, A, C, D, E, h, F, d, Q, k, R, S, T i
	var l, U, V, G, H, W, X, Y, Z, aa, n i
	J = m.G0
	c = J - 16
	m.G0 = c
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	q = i(*B(p.Add(a, u(l1))))
	r = o | q
	s = 3
	if r&s == s {
		n = 0
		goto c
	}
	b = r & 255
	if o&2|q&1 != 0 {
		d = b
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	K = *I(p.Add(a, v(u(l1))+8))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	if L == 0 {
		goto f
	}
	if w&255 == 0 {
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if O != 0 {
		goto g
	}
	x = b
h:
	d = x
a:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	if u(Q-k) < 32 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+4)) = k + 32
	l = k
j:
	if l != 0 {
		goto k
	}
	n = 1
c:
	m.G0 = c + 16
	return n
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if P != 0 {
		d = b
		goto a
	}
	e = 0
	if l2 == e {
		h = e
		goto e
	}
	f = t
	g = y
	z = l2
l:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if A != C {
		goto m
	}
	D = 1
	E = z + -1
	if E != 0 {
		f = f + D
		g = g + D
		z = E
		goto l
	}
	h = e
e:
	if h != 0 {
		goto n
	}
	F = b | 32
o:
	d = F
	goto a
f:
	if w&255 != 0 {
		d = b
		goto a
	}
	goto d
g:
	x = b | 64
	goto h
m:
	h = A - C
	goto e
n:
	F = b
	goto o
i:
	R = Fn52150(m, l0, 32)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		l = R
		goto j
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
k:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	V = i(*B(p.Add(a, v(u(l1))+3)))
	G = -1
	H = i(j(i(2)<<(uint(V)%32)) + j(G))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	X = Fn22550(m, l, l0, U, l2, H, W, l2, H, d, G)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = X
	Z = Fn22494(m, l3, c+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	n = Z
	goto c
}
func Fn22601(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, q, r, c, s, t, h, w, x, y, z, A, j, C, D i
	var k, E, F, G, H, J, K, L, N, l, O, P, Q, R, S, T i
	var U, n, o, V, W, d, X, Y, Z, e i
	f = l0 + 28
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if g != q {
		goto f
	}
	return -1
b:
	return e
g:
	if d == 0 {
		e = d
		goto b
	}
	Y = Fn18612(m, l0, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = Y
	goto b
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	h = m.T0[t].(func(*base.Module, i) i)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if j == 0 {
		goto h
	}
	base.MemoryCopy(m, r, z, j)
h:
	C = *I(p.Add(a, u(c)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	k = m.T0[D].(func(*base.Module, i) i)(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	switch k + 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		e = k
		goto b
	}
a:
	return 0
d:
	K = i(*B(p.Add(a, v(u(l0))+64)))
	if K != 0 {
		goto k
	}
	L = 1
	*B(p.Add(a, v(u(l0))+64)) = b(L)
e:
	U = *I(p.Add(a, v(u(l0))+60))
	n = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(l0))+60)) = n
	*I(p.Add(a, v(u(l0))+56)) = U
	o = *I(p.Add(a, v(u(l0))+8))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 4)))
	d = Fn14705(m, V, W, n)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if d == 134 {
		goto c
	}
	goto g
j:
	G = *I(p.Add(a, v(u(l0))+36))
	H = *I(p.Add(a, v(u(l0))+32))
	Fn22603(m, f, 0, (G-H)>>2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
i:
	Fn22602(m, f, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
k:
	N = *I(p.Add(a, v(u(l0))+8))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	O = *I(p.Add(a, v(u(l0))+56))
	P = *I(p.Add(a, v(u(l0))+60))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 384, 4)))
	S = m.T0[R].(func(*base.Module, i, i, i) i)(m, l, O, P)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto c
	}
	goto e
	goto e
}
func Fn22666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, C, b, n, D, o, f, c, q, E, r, F, G, H, g, J i
	var K, s, L, d, e, N, O, t, h, k, P, Q, R, w, x, T i
	var y, U, V, W, X, Y, Z, aa, ab, ac, ad, ae i
	var af, z, A j
	_ = ab
	l = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = l0 + 8
	n = Fn59105(m, C, base.I64_extend_i32_s(l2), b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = base.B2i32(n != 0)
	if l3 < 2 {
		d = l
		e = o
		goto b
	}
	if n == 0 {
		d = l
		e = o
		goto b
	}
	f = 2
h:
	c = *I(p.Add(a, v(u(l0))+4))
	q = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if q < E {
		z = 0
		goto c
	}
	r = 1
	if c == 0 {
		g = r
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if F != 1919252592 {
		g = r
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if G != 0 {
		goto e
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if H != 0 {
		goto e
	}
	g = 66306
d:
	*I(p.Add(a, u(b))) = g
	A = 0
i:
	K = *I(p.Add(a, v(u(l0))+4))
	s = Fn59106(m, K, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if l3 <= f {
		goto j
	}
	if s != 0 {
		f = f + 1
		goto h
	}
j:
	d = base.I32_wrap_i64(A)
	e = base.B2i32(s != 0)
b:
	if e != 0 {
		goto f
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if 0 < N {
		goto f
	}
	return l0 + 12
a:
	return 0
c:
	A = z
	goto i
e:
	J = *I(p.Add(a, v(u(c))+20))
	af = Fn59129(m, J, q, b)
	a = m.M
	z = af
	goto c
f:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if t < 0 {
		goto k
	}
	h = t
l:
	k = l0 + 24
	P = m.G1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+384)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 1504, 4)))
	w = i(u(R) >> 1)
	if u(w) < u(h) {
		goto m
	}
	x = h
n:
	Fn22667(m, k, x, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if l2 < d {
		goto o
	}
	y = l2
p:
	Fn22668(m, l0, y)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
q:
	Fn22669(m, l0, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if l3 != 0 {
		goto g
	}
	W = *I(p.Add(a, v(u(l0))+4))
	X = Fn59106(m, W, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto q
	}
g:
	Fn22670(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(l0))+8))
	ab = Fn22681(m, aa, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn22667(m, k, ad, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	return k
k:
	h = O
	goto l
m:
	x = w
	goto n
o:
	y = d
	goto p
}
func Fn23586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, b, h, s, k, t, l, w, x, c, y, z, A, e, n, f i
	var B, C, E, V, W, X, Y, Z, aa, ab, ac, ad, F, g i
	var ae, G, af, H, ag, ah j
	var ai, aj, K, L, N, O, P, Q, o, R, q, S, T, r, ak, al d
	_, _, _ = Y, aa, ac
	U = m.G0
	b = U - 48
	m.G0 = b
	h = 1
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	s = base.I32_wrap_i64(j(v(ae)>>9)) & 1073741823
	if u(s) < 4 {
		g = h
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+8))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if t == 0 {
		g = h
		goto b
	}
	l = k + s
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = 0
	w = k + 4
	x = t
e:
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = G
	*J(p.Add(a, v(u(b))+12)) = G
	*I(p.Add(a, v(u(b))+8)) = 10278476
	af = *J(p.Add(a, v(u(b))+24))
	H = af&-9007199254740992 | 43
	*J(p.Add(a, v(u(b))+24)) = H
	c = w + 5
	if u(l) < u(c) {
		goto d
	}
	*I(p.Add(a, v(u(b))+16)) = c
	if l == c {
		goto f
	}
	*J(p.Add(a, v(u(b))+24)) = base.I64_extend_i32_u((l-c)&1073741823)<<9 | H
f:
	y = b + 8
	z = b + 40
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = 0
	A = base.I32_wrap_i64(j(v(ag)>>9)) & 1073741823
	if u(A) < 4 {
		goto a
	}
	e = *I(p.Add(a, v(u(y))+8))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if n == 0 {
		goto a
	}
	if u(i(u(A+-4)>>4)) < u(n) {
		goto a
	}
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 8)))
	aj = *D(p.Add(a, v(u(e))+4))
	f = e + 20
	B = n
	K = ai
	L = aj
	N = d(0)
g:
	C = B + -1
	if C != 0 {
		goto h
	}
	E = 0
i:
	if E != 0 {
		goto d
	}
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	al = *D(p.Add(a, u(l1)))
	*D(p.Add(a, u(l1))) = base.F64_add(ak, al)
	V = Fn23520(m, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto j
	}
	ac = Fn23553(m, b+8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	F = x + -1
	if F != 0 {
		w = c + V
		x = F
		goto e
	}
	g = 0
b:
	m.G0 = b + 48
	return g
d:
	aa = Fn23553(m, b+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	g = h
	goto b
a:
	E = 1
	goto i
h:
	O = *D(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8)))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	Q = base.F64_sub(L, P)
	o = base.F64_mul(Q, Q)
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		T = o
		goto k
	}
	R = base.F64_sub(K, O)
	q = base.F64_add(o, base.F64_mul(R, R))
	if base.I64_reinterpret_f64(q)&9223372036854775807 < 9218868437227405312 {
		goto l
	}
	S = q
m:
	T = S
k:
	r = base.F64_add(N, T)
	*D(p.Add(a, u(z))) = r
	if base.I64_reinterpret_f64(r)&9223372036854775807 < 9218868437227405312 {
		f = f + 16
		B = C
		K = O
		L = P
		N = r
		goto g
	}
	goto a
l:
	S = base.F64_sqrt(q)
	goto m
j:
	X = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = Fn23553(m, b+8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
c:
	return 0
}
func Fn23823(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, c, s, t, w, x, f, g, h, y, z, A, C, D, l i
	var E, F, G, H, K, L, d, n, N, e, O, P, Q, R, T, o i
	var U j
	_, _, _ = w, F, R
	q = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = q
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, 226004, c+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	*I(p.Add(a, v(u(c))+8)) = f
	*I(p.Add(a, v(u(c))+4)) = 37
	g = 1
	h = *I(p.Add(a, v(u(c))+12))
	if h == f {
		e = g
		goto b
	}
	y = Fn9014(m, 37)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = y
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	C = m.T0[A].(func(*base.Module, i, i, i, i) i)(m, 223539, 452656, c+8, c+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(c))+4))
	if C != 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(c))+8))
	F = Fn7950(m, l0, E, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = 0
b:
	O = *I(p.Add(a, v(u(c))+12))
	P = *I(p.Add(a, k[8]))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, O)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		o = *I(p.Add(a, v(u(c))+8))
		if o != 0 {
			Fn9016(m, o)
			a = m.M
		}
		m.G0 = c + 16
		return e
	}
a:
	return 0
c:
	if l != 37 {
		e = g
		goto b
	}
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < H {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = 9
	K = *I(p.Add(a, u(l0)))
	d = K
e:
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 9, 1))) = b(n)
	N = i(*B(p.Add(a, k[9])))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 1))) = b(N)
	U = *J(p.Add(a, k[10]))
	*J(p.Add(a, u(d))) = U
	e = n
	goto b
d:
	L = 9
	*B(p.Add(a, v(u(l0))+11)) = b(L)
	d = l0
	goto e
}
func Fn24898(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var r, b, c, s, t, w, x, y, k, d, z, l, n, A, o, e i
	var B, q, C, D, E, F, G, K, L, N i
	var f, O, g, P j
	_, _, _, _ = x, C, F, K
	r = m.G0
	b = r - 64
	m.G0 = b
	c = Fn17561(m, l0+104)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = f
	t = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 126, 2))) = h(t)
	Fn24899(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17903336, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = y
	O = *J(p.Add(a, base.MemoryEA(m, 0, 17903344, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = O
	k = *I(p.Add(a, v(u(l0))+20))
	if k != 0 {
		l = k
		goto c
	}
	d = Fn9012(m, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	l = d
c:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = g
	*J(p.Add(a, v(u(b))+8)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = l2 & 4294967295
	if l1 != 0 {
		goto d
	}
	n = 10036784
e:
	*I(p.Add(a, v(u(b))+48)) = n
	Fn17600(m, b+8, b+48, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+20))
	if o != 0 {
		q = o
		goto f
	}
	e = Fn9012(m, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	q = e
f:
	C = Fn17708(m, c, b+32, b+8, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	K = Fn17561(m, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn24900(m, l0, 8, 0)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		m.G0 = b + 64
		return
	}
a:
	return
d:
	n = l1
	goto e
b:
	E = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = Fn17561(m, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
}
func Fn24914(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var r, b, c, s, t, w, x, y, k, d, z, l, n, A, o, e i
	var B, q, C, D, E, F, G, K, L, N i
	var f, O, g, P j
	_, _, _, _ = x, C, F, K
	r = m.G0
	b = r - 64
	m.G0 = b
	c = Fn17561(m, l0+104)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = f
	t = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 126, 2))) = h(t)
	Fn24902(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17903456, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = y
	O = *J(p.Add(a, base.MemoryEA(m, 0, 17903464, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = O
	k = *I(p.Add(a, v(u(l0))+20))
	if k != 0 {
		l = k
		goto c
	}
	d = Fn9012(m, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	l = d
c:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = g
	*J(p.Add(a, v(u(b))+8)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = l2 & 4294967295
	if l1 != 0 {
		goto d
	}
	n = 10036784
e:
	*I(p.Add(a, v(u(b))+48)) = n
	Fn17600(m, b+8, b+48, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+20))
	if o != 0 {
		q = o
		goto f
	}
	e = Fn9012(m, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	q = e
f:
	C = Fn17708(m, c, b+32, b+8, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	K = Fn17561(m, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn24900(m, l0, 16, 1)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		m.G0 = b + 64
		return
	}
a:
	return
d:
	n = l1
	goto e
b:
	E = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = Fn17561(m, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
}
func Fn25069(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, d, l, s, n, t, w, c, g, o, x, y, z, A, f i
	var h, C, D, E, F, G, e, H i
	var q, K j
	_, _ = w, H
	r = m.G0
	b = r - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6088, 4)))
	l = 17704344
	s = i(*B(p.Add(a, base.MemoryEA(m, 17704344, 0, 1))))
	if s&15 != 0 {
		goto c
	}
	n = 0
	t = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if t == n {
		goto d
	}
c:
	w = Fn9547(m, l, 0)
	a = m.M
d:
	q = *J(p.Add(a, v(u(l0))+v(k[11])))
	c = *I(p.Add(a, v(u(l0))+v(k[12])))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	if v(q-K) < 3600000000 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 1
	*J(p.Add(a, v(u(c))+24)) = 0
	*J(p.Add(a, v(u(c))+8)) = q
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	if g == 0 {
		goto b
	}
	o = 1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	*I(p.Add(a, v(u(c))+32)) = x + o
	y = *I(p.Add(a, v(u(d))+32))
	if u(y+-1) < u(g) {
		goto b
	}
	z = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = g
	*I(p.Add(a, v(u(b))+20)) = 124621
	*I(p.Add(a, v(u(b))+16)) = z
	Fn52178(m, 1226, 0, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	e = o
a:
	H = Fn9550(m, 17704344)
	a = m.M
	m.G0 = b + 32
	return e
b:
	f = 0
	if 159 < u(l1) {
		e = f
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if h == 0 {
		e = f
		goto a
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1<<2)), 17905328, 1))))
	if C&1 == 0 {
		e = f
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, v(u(c))+28)) = D + 1
	E = *I(p.Add(a, v(u(d))+28))
	if u(E+-1) < u(h) {
		e = f
		goto a
	}
	F = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = h
	*I(p.Add(a, v(u(b))+4)) = 145053
	*I(p.Add(a, u(b))) = F
	Fn52178(m, 1226, 0, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		e = 1
		goto a
	}
f:
	return 0
}
func Fn25128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, e, s, f, t, w, x, c, y, d, z, A, n, o, C, D i
	var E, F i
	var g, k, q, l j
	r = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = *I(p.Add(a, v(u(e))+4))
	if u(s-f) < 136 {
		goto a
	}
	*I(p.Add(a, v(u(e))+4)) = f + 136
	c = f
b:
	if c != 0 {
		goto c
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, 0, 2, 1))))
	o = y & -3
d:
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))) = b(C)
	*I(p.Add(a, v(u(c))+100)) = l2
	*I(p.Add(a, v(u(c))+96)) = l1
	D = 29
	*B(p.Add(a, u(c))) = b(D)
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	F = E&2 | o
	*B(p.Add(a, v(u(c))+2)) = b(F)
	return c
a:
	t = Fn52150(m, e, 136)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		c = t
		goto b
	}
	m.ExcPending = 0
	m.G0 = r
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
c:
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(d)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = d
	g = -4436860832214679552
	*J(p.Add(a, v(u(c))+88)) = g
	k = 0
	*J(p.Add(a, v(u(c))+80)) = k
	*J(p.Add(a, v(u(c))+72)) = g
	*J(p.Add(a, v(u(c))+64)) = g
	q = -4616189618054758400
	*J(p.Add(a, v(u(c))+56)) = q
	*I(p.Add(a, v(u(c))+48)) = d
	*J(p.Add(a, v(u(c))+40)) = k
	l = 1
	*J(p.Add(a, v(u(c))+32)) = l
	*J(p.Add(a, v(u(c))+24)) = l
	*J(p.Add(a, v(u(c))+16)) = q
	*J(p.Add(a, v(u(c))+4)) = k
	z = 255
	*B(p.Add(a, v(u(c))+3)) = b(z)
	*I(p.Add(a, v(u(c))+104)) = d
	*H(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 2))) = h(d)
	A = i(*B(p.Add(a, v(u(c))+2)))
	n = A & -4
	*B(p.Add(a, v(u(c))+2)) = b(n)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = l
	o = n
	goto d
}
func Fn26466(m *base.Module, l0 int32) {
	a := m.M
	var s, c, g, h, e, t, w, x, l, y, z, A, f, C, D, E i
	var F, d, G, n, H i
	var K, L, o, N, q, r j
	_ = N
	s = m.G0
	c = s - 32
	m.G0 = c
	g = l0 + 3304
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	e = Fn24145(m, g, h+1052)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 1052, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 922521
	*J(p.Add(a, u(c))) = base.I64_rotl(K, j(32))
	Fn52178(m, 1243, 0, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
c:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 593, 1))))
	if x != 1 {
		goto d
	}
	l = 0
	Fn52178(m, 1444, l, l)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto b
	}
a:
	return
d:
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2352, 8)))
	o = 1
	*J(p.Add(a, v(u(l0))+2352)) = L + o
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6208, 4)))
	N = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, z&63*1680, i(17711232), 8))), base.Ui64(o)))
	Fn24149(m, g, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9020, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
	if C != 1 {
		goto e
	}
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = q
	D = *I(p.Add(a, u(f)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	*J(p.Add(a, v(u(c))+16)) = q
	m.T0[E].(func(*base.Module, i, i, i))(m, f, l0, c+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	*J(p.Add(a, v(u(l0))+v(k[13]))) = 0
	d = *I(p.Add(a, v(u(l0))+v(k[14])))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if u(G+-3) < 2 {
		goto b
	}
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = r
	n = 0
	*I(p.Add(a, v(u(d))+588)) = n
	*B(p.Add(a, v(u(d))+76)) = b(n)
	*I(p.Add(a, v(u(d))+72)) = 1
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 628, 4)))
	*I(p.Add(a, v(u(d))+624)) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = r
	goto b
}
func Fn27192(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, w, x, y, g, z, A, B, C, D, k, l, c, E, F i
	var n, G, d, K, L, N, O, P, o, Q, R, S, T, U, q, r i
	var e i
	var f, s j
	_ = C
	t = m.G0
	b = t - 48
	m.G0 = b
	w = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+384)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	g = b + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = f
	z = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 2))) = h(z)
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = y
	s = 4294967616
	*J(p.Add(a, v(u(b))+8)) = s
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 300, 4)))
	*J(p.Add(a, u(b))) = s
	C = m.T0[B].(func(*base.Module, i, i, i, i) i)(m, l0, b, 2, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = *I(p.Add(a, u(g)))
	l = *I(p.Add(a, v(u(b))+20))
	if k == l {
		e = 1
		goto b
	}
	c = l
c:
	E = *I(p.Add(a, v(u(b))+16))
	F = *I(p.Add(a, v(u(b))+36))
	n = 2
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E+F<<(uint(n)%32)+i(u(c)>>6)&67108860)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(G+c&255<<(uint(n)%32))), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 116, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 1 {
		goto d
	}
	P = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 140, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 112, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 32, 4)))
	T = m.T0[S].(func(*base.Module, i, i, i) i)(m, o, Q, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		e = P
		goto b
	}
d:
	q = 1
	r = c + q
	if k != r {
		c = r
		goto c
	}
	e = q
b:
	m.G0 = b + 48
	return e
a:
	return 0
}
func Fn27409(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, c, k, A, C, D, l, n, E, o, d, F, G, H, K, L i
	var N, O, P, Q, q, R, S, T, U, r, f, s, g, e, V, W i
	var X, t, Y, w, h, Z, aa, x, y, j i
	_ = T
	z = m.G0
	c = z - 16
	m.G0 = c
	k = 1
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 26, 1))))
	if A != k {
		goto b
	}
	C = Fn27408(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		j = k
		goto d
	}
	l = *I(p.Add(a, v(u(l0))+16))
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = n
	*I(p.Add(a, v(u(c))+8)) = l
	if l == n {
		goto b
	}
	Fn13779(m, c+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(c))+8))
	if o == 0 {
		goto b
	}
	d = o
f:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto g
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 1))))
	if L != 1 {
		goto e
	}
g:
	N = *I(p.Add(a, u(d)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 40, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 300, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 605, 1))))
	if R != 1 {
		goto e
	}
	Fn26707(m, q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	T = Fn13780(m, c+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(c))+8))
	if r != 0 {
		d = r
		goto f
	}
b:
	f = 0
	s = *I(p.Add(a, v(u(l0))+12))
	if s == f {
		j = f
		goto d
	}
	g = s
h:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 300, 4)))
	V = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 605, 1))) = b(V)
	*J(p.Add(a, v(u(e))+144)) = 0
	W = *I(p.Add(a, v(u(e))+520))
	if W == 0 {
		goto c
	}
	X = i(*B(p.Add(a, v(u(e))+525)))
	if X != 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(e))+512))
	Y = *I(p.Add(a, v(u(e))+516))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if t == w {
		goto c
	}
	h = t
i:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn13864(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = *I(p.Add(a, u(h)))
	if x != w {
		h = x
		goto i
	}
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 520, 4)))
	if y != 0 {
		g = y
		goto h
	}
	j = f
d:
	m.G0 = c + 16
	return j
a:
	return 0
}
func Fn28664(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, b, f, j, l, n, o, q, r, s, e, t, w, x, y i
	var z, A, C, D, c i
	_, _ = z, A
	g = m.G0
	d = g - 16
	m.G0 = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if f != -1 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4)))
	if j != 2013 {
		c = 0
		goto a
	}
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 14842044, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 94832
	o = m.G4
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = q
	Fn28603(m, b, 2013, 1081172, n, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = l
a:
	m.G0 = d + 16
	return c
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if e != 254 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = 16013
	c = 1
	goto a
b:
	return 0
d:
	if e != 2 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 696, 4)))
	if t&268435456 != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = 16014
		c = 1
		goto a
	}
e:
	if e != 0 {
		goto f
	}
	Fn28604(m, b, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = 16015
	c = 1
	goto a
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = 2027
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 14841932, 4)))
	z = Fn9465(m, b+85, y)
	a = m.M
	A = 0
	C = i(*H(p.Add(a, k[15])))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+601)), 0, 2))) = h(C)
	D = *I(p.Add(a, k[16]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 597, 4))) = D
	c = x
	goto a
}
func Fn28806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, q, r, g, s, h, t, w, d, x, y, z, k, A, l i
	var C, D, E, e, F, n, G, f i
	var H j
	o = m.G0
	c = o - 112
	m.G0 = c
	q = Fn28892(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 14 {
		goto e
	}
	g = 0
	Fn52178(m, 3142, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 1
b:
	m.G0 = c + 112
	return f
e:
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(h)
	*I(p.Add(a, v(u(c))+24)) = 80
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = h
	*I(p.Add(a, v(u(c))+12)) = c + 29
	*I(p.Add(a, v(u(c))+4)) = 10839184
	t = m.G1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+384)), 0, 4)))
	*I(p.Add(a, v(u(c))+8)) = w
	d = Fn28890(m, l0, c+4, c+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	if d != 0 {
		goto g
	}
	l = 0
	C = *I(p.Add(a, v(u(c))+12))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	switch D + -4 {
	case 0, 1, 2:
		e = l
		goto c
	case 3, 4:
		goto h
	default:
	}
d:
	E = *I(p.Add(a, v(u(c))+16))
	e = E + -1
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
g:
	F = i(*B(p.Add(a, v(u(c))+28)))
	if F != 1 {
		f = d
		goto b
	}
	n = 0
	*I(p.Add(a, v(u(c))+24)) = n
	*B(p.Add(a, v(u(c))+28)) = b(n)
	G = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, G)
	a = m.M
	f = d
	goto b
a:
	return 0
f:
	y = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if z != 1 {
		goto i
	}
	k = 0
	*I(p.Add(a, v(u(c))+24)) = k
	*B(p.Add(a, v(u(c))+28)) = b(k)
	A = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, A)
	a = m.M
i:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto a
h:
	if l1 != 0 {
		e = l
		goto c
	}
	goto d
	goto d
}
func Fn28842(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, k, y, l, z, n, c, d, o, e, h, A, q, r i
	var f, j, s, B, C, D, t, E, g, F, G, H, J i
	_ = G
	w = m.G0
	b = w - 32
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, u(l0)))
	if u(l1) <= u((x-k)>>2) {
		goto b
	}
	if 1073741824 <= u(l1) {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l0 + 12
	y = *I(p.Add(a, v(u(l0))+4))
	l = Fn28866(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = l + (y - k)
	c = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, v(u(l0))+4))
	o = n + (c - d)
	if c == d {
		g = c
		goto d
	}
	e = c
	h = o
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(e))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = A
	q = 4
	r = e + q
	if r != d {
		e = r
		h = h + q
		goto e
	}
	f = c
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = 0
	*I(p.Add(a, u(f))) = s
	if j == s {
		goto g
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	m.T0[C].(func(*base.Module, i))(m, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
g:
	t = f + 4
	if t != d {
		f = t
		goto f
	}
	E = *I(p.Add(a, u(l0)))
	g = E
d:
	*I(p.Add(a, u(l0))) = o
	*I(p.Add(a, v(u(l0))+4)) = n
	F = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = l + l1<<2
	*I(p.Add(a, v(u(b))+16)) = g
	*I(p.Add(a, v(u(b))+20)) = g
	*I(p.Add(a, v(u(b))+12)) = g
	*I(p.Add(a, v(u(b))+24)) = F
	G = Fn28867(m, b+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	Fn28868(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn28860(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, c, l, r, s, n, t, o, d, q, e, f, w, g i
	var h i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = l0 + 12
	if j == k {
		return 1
	}
	b = j
	c = 0
a:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	n = m.T0[s].(func(*base.Module, i) i)(m, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	o = *I(p.Add(a, v(u(b))+4))
	if o == 0 {
		goto c
	}
	d = o
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if q != 0 {
		d = q
		goto d
	}
	g = d
e:
	if u(n) < u(c) {
		goto f
	}
	h = n
g:
	if g != k {
		b = g
		c = h
		goto a
	}
	return h + 1
b:
	return 0
c:
	e = b
h:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e != w {
		e = f
		goto h
	}
	g = f
	goto e
f:
	h = c
	goto g
}
func Fn28936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, k, l, n, o, q, r, s, t, c, w, x, y, z i
	var A, C, d, D, E, F, G, H, e, J, K, L, N, O, f, P i
	var Q, R i
	var S, T j
	g = m.G0
	b = g - 64
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn28896(m, b+32, h, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, u(l0)))
	Fn28896(m, b, l, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	o = Fn28912(m, b+32, b, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 1))))
	if G != 1 {
		goto b
	}
	H = i(*B(p.Add(a, v(u(b))+4)))
	if H&1 != 0 {
		goto b
	}
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	m.T0[K].(func(*base.Module, i))(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 1))))
	if N != 1 {
		goto c
	}
	O = i(*B(p.Add(a, v(u(b))+36)))
	if O&1 != 0 {
		goto c
	}
	f = *I(p.Add(a, v(u(b))+32))
	if f == 0 {
		goto c
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	m.T0[Q].(func(*base.Module, i))(m, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	m.G0 = b + 64
	return base.B2i32(o == 0)
a:
	return 0
f:
	z = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 1))))
	if A != 1 {
		goto d
	}
	C = i(*B(p.Add(a, v(u(b))+36)))
	if C&1 != 0 {
		goto d
	}
	d = *I(p.Add(a, v(u(b))+32))
	if d == 0 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	m.T0[E].(func(*base.Module, i))(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
g:
	r = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 1))))
	if s != 1 {
		goto e
	}
	t = i(*B(p.Add(a, v(u(b))+4)))
	if t&1 != 0 {
		goto e
	}
	c = *I(p.Add(a, u(b)))
	if c == 0 {
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	m.T0[x].(func(*base.Module, i))(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
	goto f
	goto a
}
func Fn28961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, k, l, n, o, q, r, s, t, c, w, x, y, z i
	var A, C, d, D, E, F, G, H, e, J, K, L, N, O, f, P i
	var Q, R i
	var S, T j
	g = m.G0
	b = g - 64
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn28896(m, b+32, h, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, u(l0)))
	Fn28896(m, b, l, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	o = Fn28912(m, b+32, b, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 1))))
	if G != 1 {
		goto b
	}
	H = i(*B(p.Add(a, v(u(b))+4)))
	if H&1 != 0 {
		goto b
	}
	e = *I(p.Add(a, u(b)))
	if e == 0 {
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	m.T0[K].(func(*base.Module, i))(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 1))))
	if N != 1 {
		goto c
	}
	O = i(*B(p.Add(a, v(u(b))+36)))
	if O&1 != 0 {
		goto c
	}
	f = *I(p.Add(a, v(u(b))+32))
	if f == 0 {
		goto c
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	m.T0[Q].(func(*base.Module, i))(m, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	m.G0 = b + 64
	return i(u(o) >> 31)
a:
	return 0
f:
	z = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 1))))
	if A != 1 {
		goto d
	}
	C = i(*B(p.Add(a, v(u(b))+36)))
	if C&1 != 0 {
		goto d
	}
	d = *I(p.Add(a, v(u(b))+32))
	if d == 0 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	m.T0[E].(func(*base.Module, i))(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
g:
	r = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 1))))
	if s != 1 {
		goto e
	}
	t = i(*B(p.Add(a, v(u(b))+4)))
	if t&1 != 0 {
		goto e
	}
	c = *I(p.Add(a, u(b)))
	if c == 0 {
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	m.T0[x].(func(*base.Module, i))(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
	goto f
	goto a
}
func Fn29333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, c, w, f, x, y, z, A, C, D, E, F, d, G, H, g i
	var n, e, l, J, K, L, N, O, P, Q, R, o, h, S, q, k i
	var r, s, T i
	var U j
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = w
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if f == x {
		goto b
	}
	y = Fn30172(m, l3, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = f + 20
		goto e
	}
b:
	m.G0 = c + 16
	return
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(F)
	d = Fn13838(m, c+4, D, c+3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = l0
f:
	if g != l1 {
		goto g
	}
	n = 0
	e = n
	l = n
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(J) <= u(e) {
		goto c
	}
	K = *I(p.Add(a, u(d)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(L)>>(uint(e)%32))&1 != 0 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	O = Fn30172(m, l3, N+l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto j
	}
	if O == 0 {
		goto c
	}
i:
	e = e + 1
	l = l + 20
	goto h
a:
	return
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+104)), 0, 4)))
	s = H + i(u(r)>>3)&536870908
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, u(s))) = i(j(i(1)<<(uint(r)%32)) | j(T))
	g = g + 160
	goto f
c:
	S = m.G0
	q = 16
	k = S - q
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = d
	Fn29780(m, k+12)
	a = m.M
	m.G0 = k + q
	goto b
j:
	Q = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = m.G0
	o = 16
	h = R - o
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	Fn29780(m, h+12)
	a = m.M
	m.G0 = h + o
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn29380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, c, w, f, x, y, z, A, C, D, E, F, d, G, H, g i
	var n, e, l, J, K, L, N, O, P, Q, R, o, h, S, q, k i
	var r, s, T i
	var U j
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = w
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if f == x {
		goto b
	}
	y = Fn29734(m, l3, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = f + 20
		goto e
	}
b:
	m.G0 = c + 16
	return
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(F)
	d = Fn13838(m, c+4, D, c+3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = l0
f:
	if g != l1 {
		goto g
	}
	n = 0
	e = n
	l = n
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(J) <= u(e) {
		goto c
	}
	K = *I(p.Add(a, u(d)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(L)>>(uint(e)%32))&1 != 0 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	O = Fn29734(m, l3, N+l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto j
	}
	if O == 0 {
		goto c
	}
i:
	e = e + 1
	l = l + 20
	goto h
a:
	return
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+104)), 0, 4)))
	s = H + i(u(r)>>3)&536870908
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, u(s))) = i(j(i(1)<<(uint(r)%32)) | j(T))
	g = g + 160
	goto f
c:
	S = m.G0
	q = 16
	k = S - q
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = d
	Fn29780(m, k+12)
	a = m.M
	m.G0 = k + q
	goto b
j:
	Q = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = m.G0
	o = 16
	h = R - o
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	Fn29780(m, h+12)
	a = m.M
	m.G0 = h + o
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn29631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var h, c, e, f, d, g, k, l, n, o, q, r, s i
	var t, w, x, y, z, A, C, D j
	_ = r
	h = m.G0
	c = h - 160
	m.G0 = c
	base.MemoryCopy(m, c, l11, i(160))
	e = l0 + l1<<4
	t = *J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = t
	f = 56
	d = l0 + l1*f
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = w
	g = 72
	x = *J(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8))) = x
	y = *J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = y
	z = *J(p.Add(a, base.MemoryEA(m, v(u(d+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = l4
	*I(p.Add(a, v(u(c))+32)) = l3
	A = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, u(c))) = A
	C = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
	*J(p.Add(a, v(u(c))+56)) = C
	D = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = l6
	*I(p.Add(a, v(u(c))+88)) = l5
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(k) < 2 {
		goto b
	}
	if l7 != 0 {
		goto c
	}
	l = base.B2i32(l3 != 2) | l9
	*B(p.Add(a, v(u(c))+92)) = b(l)
c:
	if l8 != 0 {
		goto a
	}
	n = base.B2i32(l4 != 2) | l10
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 1))) = b(n)
a:
	r = Fn29517(m, l12, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	m.G0 = c + 160
	return
b:
	if l3 != 3 {
		goto e
	}
	if l4 == 2 {
		o = 1
		*B(p.Add(a, v(u(c))+92)) = b(o)
		goto a
	}
e:
	if l3 != 2 {
		goto a
	}
	if l4 != 3 {
		goto a
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 1))) = b(q)
	goto a
d:
	return
}
func Fn29635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var h, c, e, f, d, g, k, l, n, o, q, r, s i
	var t, w, x, y, z, A, C, D j
	_ = r
	h = m.G0
	c = h - 160
	m.G0 = c
	base.MemoryCopy(m, c, l11, i(160))
	e = l0 + l1<<4
	t = *J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = t
	f = 56
	d = l0 + l1*f
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = w
	g = 72
	x = *J(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8))) = x
	y = *J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = y
	z = *J(p.Add(a, base.MemoryEA(m, v(u(d+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = l4
	*I(p.Add(a, v(u(c))+32)) = l3
	A = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, u(c))) = A
	C = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
	*J(p.Add(a, v(u(c))+56)) = C
	D = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = l6
	*I(p.Add(a, v(u(c))+88)) = l5
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(k) < 2 {
		goto b
	}
	if l7 != 0 {
		goto c
	}
	l = base.B2i32(l3 != 2) | l9
	*B(p.Add(a, v(u(c))+92)) = b(l)
c:
	if l8 != 0 {
		goto a
	}
	n = base.B2i32(l4 != 2) | l10
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 1))) = b(n)
a:
	r = Fn29517(m, l12, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	m.G0 = c + 160
	return
b:
	if l3 != 3 {
		goto e
	}
	if l4 == 2 {
		o = 1
		*B(p.Add(a, v(u(c))+92)) = b(o)
		goto a
	}
e:
	if l3 != 2 {
		goto a
	}
	if l4 != 3 {
		goto a
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 1))) = b(q)
	goto a
d:
	return
}
func Fn30094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var h, c, e, f, d, g, k, l, n, o, q, r, s i
	var t, w, x, y, z, A, C, D j
	_ = r
	h = m.G0
	c = h - 160
	m.G0 = c
	base.MemoryCopy(m, c, l11, i(160))
	e = l0 + l1<<4
	t = *J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = t
	f = 56
	d = l0 + l1*f
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = w
	g = 72
	x = *J(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8))) = x
	y = *J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = y
	z = *J(p.Add(a, base.MemoryEA(m, v(u(d+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = l4
	*I(p.Add(a, v(u(c))+32)) = l3
	A = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, u(c))) = A
	C = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
	*J(p.Add(a, v(u(c))+56)) = C
	D = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = l6
	*I(p.Add(a, v(u(c))+88)) = l5
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(k) < 2 {
		goto b
	}
	if l7 != 0 {
		goto c
	}
	l = base.B2i32(l3 != 2) | l9
	*B(p.Add(a, v(u(c))+92)) = b(l)
c:
	if l8 != 0 {
		goto a
	}
	n = base.B2i32(l4 != 2) | l10
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 1))) = b(n)
a:
	r = Fn30000(m, l12, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	m.G0 = c + 160
	return
b:
	if l3 != 3 {
		goto e
	}
	if l4 == 2 {
		o = 1
		*B(p.Add(a, v(u(c))+92)) = b(o)
		goto a
	}
e:
	if l3 != 2 {
		goto a
	}
	if l4 != 3 {
		goto a
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 1))) = b(q)
	goto a
d:
	return
}
func Fn30100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var h, c, e, f, d, g, k, l, n, o, q, r, s i
	var t, w, x, y, z, A, C, D j
	_ = r
	h = m.G0
	c = h - 160
	m.G0 = c
	base.MemoryCopy(m, c, l11, i(160))
	e = l0 + l1<<4
	t = *J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = t
	f = 56
	d = l0 + l1*f
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = w
	g = 72
	x = *J(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8))) = x
	y = *J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = y
	z = *J(p.Add(a, base.MemoryEA(m, v(u(d+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = l4
	*I(p.Add(a, v(u(c))+32)) = l3
	A = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, u(c))) = A
	C = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
	*J(p.Add(a, v(u(c))+56)) = C
	D = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = l6
	*I(p.Add(a, v(u(c))+88)) = l5
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(k) < 2 {
		goto b
	}
	if l7 != 0 {
		goto c
	}
	l = base.B2i32(l3 != 2) | l9
	*B(p.Add(a, v(u(c))+92)) = b(l)
c:
	if l8 != 0 {
		goto a
	}
	n = base.B2i32(l4 != 2) | l10
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 1))) = b(n)
a:
	r = Fn30000(m, l12, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	m.G0 = c + 160
	return
b:
	if l3 != 3 {
		goto e
	}
	if l4 == 2 {
		o = 1
		*B(p.Add(a, v(u(c))+92)) = b(o)
		goto a
	}
e:
	if l3 != 2 {
		goto a
	}
	if l4 != 3 {
		goto a
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 1))) = b(q)
	goto a
d:
	return
}
func Fn30969(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var B, b, C, w, D, l, E, F, f, G i
	var H, K, L, N j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = G
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn30968(m, g+12, k, i(u(k)>>2), B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	Fn30978(m, b, w, (D-w)>>2)
	a = m.M
	H = *J(p.Add(a, u(l0)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = K
	*J(p.Add(a, u(b))) = H
	L = *J(p.Add(a, v(u(l0))+8))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = N
	*J(p.Add(a, v(u(b))+8)) = L
	Fn30977(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, E-l)
	a = m.M
h:
	F = *I(p.Add(a, v(u(l0))+8))
	f = F
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn31177(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var B, b, C, w, D, l, E, F, f, G i
	var H, K, L, N j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = G
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn31176(m, g+12, k, i(u(k)>>2), B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	Fn31186(m, b, w, (D-w)>>2)
	a = m.M
	H = *J(p.Add(a, u(l0)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = K
	*J(p.Add(a, u(b))) = H
	L = *J(p.Add(a, v(u(l0))+8))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = N
	*J(p.Add(a, v(u(b))+8)) = L
	Fn31185(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, E-l)
	a = m.M
h:
	F = *I(p.Add(a, v(u(l0))+8))
	f = F
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn31507(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, P, h, d, b, j, k, e, A, B, t, w, l, x, f i
	var C, g, c, Q, n, R, S, T, D, o, y, E, F, G, q, U i
	var H, V, J, W, K, z, L, N, O i
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_div_s(P-s, i(80))
	d = r
	b = s + 48
	j = h + 1
	k = r
	e = r
	for {
		if h != k {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
			U = *I(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 4)))
			if U != 1 {
				z = j
			} else {
				H = 1
				V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				if u(H) < u(V) {
					J = q + H
				} else {
					J = j
				}
				W = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
				if u(W) < 2 {
					K = J
				} else {
					K = j
				}
				z = K
			}
			if e < q {
				L = q
			} else {
				L = e
			}
			if d != 0 {
				N = d
			} else {
				N = k
			}
			if q == z {
				O = N
			} else {
				O = d
			}
			d = O
			b = b + 80
			j = z
			k = k + 1
			e = L
			continue
		}
		break
		break
	}
	A = 0
	B = e + 1
	t = d
	w = h
	l = A
	x = A
	f = B
	for {
		if w == 0 {
			break
		}
		C = t + 1
		g = s + t*80
		c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
		if c == x {
			y = l
			E = x
			F = f
		} else {
			Q = base.B2i32(c == f)
			if c == f {
				n = B
			} else {
				n = f
			}
			R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
			if R != 1 {
				o = n
			} else {
				S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
				if 1 < u(S) {
					o = n
				} else {
					T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
					if u(T) < 2 {
						o = n
					} else {
						if c < e {
							D = c + 1
						} else {
							D = 0
						}
						o = D
					}
				}
			}
			y = l + Q
			E = c
			F = o
		}
		if C == h {
			G = 0
		} else {
			G = C
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4))) = y
		t = G
		w = w + -1
		l = y
		x = E
		f = F
		continue
		break
	}
	return l
}
func Fn31681(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var B, b, C, w, D, l, E, F, f, G i
	var H, K, L, N j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = G
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn31680(m, g+12, k, i(u(k)>>2), B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	Fn31690(m, b, w, (D-w)>>2)
	a = m.M
	H = *J(p.Add(a, u(l0)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = K
	*J(p.Add(a, u(b))) = H
	L = *J(p.Add(a, v(u(l0))+8))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = N
	*J(p.Add(a, v(u(b))+8)) = L
	Fn31689(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, E-l)
	a = m.M
h:
	F = *I(p.Add(a, v(u(l0))+8))
	f = F
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn31757(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var B, b, C, w, D, l, E, F, f, G i
	var H, K, L, N j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = G
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn31756(m, g+12, k, i(u(k)>>2), B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	Fn31766(m, b, w, (D-w)>>2)
	a = m.M
	H = *J(p.Add(a, u(l0)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = K
	*J(p.Add(a, u(b))) = H
	L = *J(p.Add(a, v(u(l0))+8))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = N
	*J(p.Add(a, v(u(b))+8)) = L
	Fn31765(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, E-l)
	a = m.M
h:
	F = *I(p.Add(a, v(u(l0))+8))
	f = F
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn31788(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var B, b, C, w, D, l, E, F, f, G i
	var H, K, L, N j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = G
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn31680(m, g+12, k, i(u(k)>>2), B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	Fn31690(m, b, w, (D-w)>>2)
	a = m.M
	H = *J(p.Add(a, u(l0)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = K
	*J(p.Add(a, u(b))) = H
	L = *J(p.Add(a, v(u(l0))+8))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = N
	*J(p.Add(a, v(u(b))+8)) = L
	Fn31689(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, E-l)
	a = m.M
h:
	F = *I(p.Add(a, v(u(l0))+8))
	f = F
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn33003(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var B, b, C, w, D, l, E, F, f, G i
	var H, K, L, N j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = G
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn33002(m, g+12, k, i(u(k)>>2), B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	Fn33012(m, b, w, (D-w)>>2)
	a = m.M
	H = *J(p.Add(a, u(l0)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = K
	*J(p.Add(a, u(b))) = H
	L = *J(p.Add(a, v(u(l0))+8))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = N
	*J(p.Add(a, v(u(b))+8)) = L
	Fn33011(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, E-l)
	a = m.M
h:
	F = *I(p.Add(a, v(u(l0))+8))
	f = F
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn33206(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var B, b, C, w, D, l, E, F, f, G i
	var H, K, L, N j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = G
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn33205(m, g+12, k, i(u(k)>>2), B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	Fn33215(m, b, w, (D-w)>>2)
	a = m.M
	H = *J(p.Add(a, u(l0)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = K
	*J(p.Add(a, u(b))) = H
	L = *J(p.Add(a, v(u(l0))+8))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = N
	*J(p.Add(a, v(u(b))+8)) = L
	Fn33214(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, E-l)
	a = m.M
h:
	F = *I(p.Add(a, v(u(l0))+8))
	f = F
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn33448(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, P, h, d, b, j, k, e, A, B, t, w, l, x, f i
	var C, g, c, Q, n, R, S, T, D, o, y, E, F, G, q, U i
	var H, V, J, W, K, z, L, N, O i
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_div_s(P-s, i(80))
	d = r
	b = s + 48
	j = h + 1
	k = r
	e = r
	for {
		if h != k {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
			U = *I(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 4)))
			if U != 1 {
				z = j
			} else {
				H = 1
				V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				if u(H) < u(V) {
					J = q + H
				} else {
					J = j
				}
				W = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
				if u(W) < 2 {
					K = J
				} else {
					K = j
				}
				z = K
			}
			if e < q {
				L = q
			} else {
				L = e
			}
			if d != 0 {
				N = d
			} else {
				N = k
			}
			if q == z {
				O = N
			} else {
				O = d
			}
			d = O
			b = b + 80
			j = z
			k = k + 1
			e = L
			continue
		}
		break
		break
	}
	A = 0
	B = e + 1
	t = d
	w = h
	l = A
	x = A
	f = B
	for {
		if w == 0 {
			break
		}
		C = t + 1
		g = s + t*80
		c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
		if c == x {
			y = l
			E = x
			F = f
		} else {
			Q = base.B2i32(c == f)
			if c == f {
				n = B
			} else {
				n = f
			}
			R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
			if R != 1 {
				o = n
			} else {
				S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
				if 1 < u(S) {
					o = n
				} else {
					T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
					if u(T) < 2 {
						o = n
					} else {
						if c < e {
							D = c + 1
						} else {
							D = 0
						}
						o = D
					}
				}
			}
			y = l + Q
			E = c
			F = o
		}
		if C == h {
			G = 0
		} else {
			G = C
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4))) = y
		t = G
		w = w + -1
		l = y
		x = E
		f = F
		continue
		break
	}
	return l
}
func Fn33616(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var B, b, C, w, D, l, E, F, f, G i
	var H, K, L, N j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = G
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn33615(m, g+12, k, i(u(k)>>2), B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	Fn33625(m, b, w, (D-w)>>2)
	a = m.M
	H = *J(p.Add(a, u(l0)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = K
	*J(p.Add(a, u(b))) = H
	L = *J(p.Add(a, v(u(l0))+8))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = N
	*J(p.Add(a, v(u(b))+8)) = L
	Fn33624(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, E-l)
	a = m.M
h:
	F = *I(p.Add(a, v(u(l0))+8))
	f = F
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn33683(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var B, b, C, w, D, l, E, F, f, G i
	var H, K, L, N j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = G
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn33682(m, g+12, k, i(u(k)>>2), B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	Fn33692(m, b, w, (D-w)>>2)
	a = m.M
	H = *J(p.Add(a, u(l0)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = K
	*J(p.Add(a, u(b))) = H
	L = *J(p.Add(a, v(u(l0))+8))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = N
	*J(p.Add(a, v(u(b))+8)) = L
	Fn33691(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, E-l)
	a = m.M
h:
	F = *I(p.Add(a, v(u(l0))+8))
	f = F
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn33703(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var B, b, C, w, D, l, E, F, f, G i
	var H, K, L, N j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = G
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn33615(m, g+12, k, i(u(k)>>2), B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	Fn33625(m, b, w, (D-w)>>2)
	a = m.M
	H = *J(p.Add(a, u(l0)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = K
	*J(p.Add(a, u(b))) = H
	L = *J(p.Add(a, v(u(l0))+8))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = N
	*J(p.Add(a, v(u(b))+8)) = L
	Fn33624(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, E-l)
	a = m.M
h:
	F = *I(p.Add(a, v(u(l0))+8))
	f = F
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn33732(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, k, d, r, l, e, s, c, t, w, x, y, z, A, B i
	var C, D, n, E, F, G, f, H, J, K, o, g, L, N, O, h i
	var P, Q, R, T, V, W, X, Y, Z, aa, ab, ac, ad, ae, af i
	var ag, ah, ai, aj, ak j
	_, _, _, _ = x, z, F, N
	q = m.G0
	b = q - 64
	m.G0 = b
	if l0 != 0 {
		goto f
	}
	k = 1498951
g:
	d = Fn9646(m, b+52, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if l1 != 0 {
		goto h
	}
	l = 1498892
i:
	e = Fn9646(m, b+40, l)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	c = Fn9646(m, b+28, 1516507)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	Fn33735(m, d, 1498986, 412654)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn33736(m, c, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn7966(m, c, 1550077)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn33755(m, b+16, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if D < 0 {
		goto j
	}
	n = b + 16
k:
	Fn33735(m, e, 1498986, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = Fn33736(m, c, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	f = Fn33756(m, b+8, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	Fn33757(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = l0
	goto g
c:
	return
d:
	ac = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ad {
		goto m
	}
	ae = *I(p.Add(a, u(d)))
	af = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ae, af&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto c
h:
	l = l1
	goto i
e:
	Y = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < Z {
		goto n
	}
	aa = *I(p.Add(a, u(e)))
	ab = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto d
a:
	T = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < V {
		goto o
	}
	W = *I(p.Add(a, u(c)))
	X = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, W, X&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto e
b:
	O = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	h = b + 16
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < P {
		goto p
	}
	Q = *I(p.Add(a, u(h)))
	R = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, Q, R&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto a
j:
	n = C
	goto k
l:
	K = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9706780
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	g = -1
	L = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, o+-4, i(0), 4))), base.Ui32(g)))
	if g < L+g {
		goto q
	}
	Fn9016(m, o+-12)
	a = m.M
q:
	N = Fn8959(m, f)
	a = m.M
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto b
}
func Fn35359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var h, c, e, f, d, g, k, l, n, o, q, r i
	var s, t, w, x, y, z, A, C j
	h = m.G0
	c = h - 160
	m.G0 = c
	base.MemoryCopy(m, c, l11, i(160))
	e = l0 + l1<<4
	s = *J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = s
	f = 56
	d = l0 + l1*f
	t = *J(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = t
	g = 72
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = x
	y = *J(p.Add(a, base.MemoryEA(m, v(u(d+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = l4
	*I(p.Add(a, v(u(c))+32)) = l3
	z = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, u(c))) = z
	A = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
	*J(p.Add(a, v(u(c))+56)) = A
	C = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = l6
	*I(p.Add(a, v(u(c))+88)) = l5
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(k) < 2 {
		goto b
	}
	if l7 != 0 {
		goto c
	}
	l = base.B2i32(l3 != 2) | l9
	*B(p.Add(a, v(u(c))+92)) = b(l)
c:
	if l8 != 0 {
		goto a
	}
	n = base.B2i32(l4 != 2) | l10
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 1))) = b(n)
a:
	Fn35345(m, l12, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	m.G0 = c + 160
	return
b:
	if l3 != 3 {
		goto e
	}
	if l4 == 2 {
		o = 1
		*B(p.Add(a, v(u(c))+92)) = b(o)
		goto a
	}
e:
	if l3 != 2 {
		goto a
	}
	if l4 != 3 {
		goto a
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 1))) = b(q)
	goto a
d:
	return
}
func Fn35360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var h, c, e, f, d, g, k, l, n, o, q, r i
	var s, t, w, x, y, z, A, C j
	h = m.G0
	c = h - 160
	m.G0 = c
	base.MemoryCopy(m, c, l11, i(160))
	e = l0 + l1<<4
	s = *J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = s
	f = 56
	d = l0 + l1*f
	t = *J(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = t
	g = 72
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = x
	y = *J(p.Add(a, base.MemoryEA(m, v(u(d+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = l4
	*I(p.Add(a, v(u(c))+32)) = l3
	z = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, u(c))) = z
	A = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
	*J(p.Add(a, v(u(c))+56)) = A
	C = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = l6
	*I(p.Add(a, v(u(c))+88)) = l5
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(k) < 2 {
		goto b
	}
	if l7 != 0 {
		goto c
	}
	l = base.B2i32(l3 != 2) | l9
	*B(p.Add(a, v(u(c))+92)) = b(l)
c:
	if l8 != 0 {
		goto a
	}
	n = base.B2i32(l4 != 2) | l10
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 1))) = b(n)
a:
	Fn35345(m, l12, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	m.G0 = c + 160
	return
b:
	if l3 != 3 {
		goto e
	}
	if l4 == 2 {
		o = 1
		*B(p.Add(a, v(u(c))+92)) = b(o)
		goto a
	}
e:
	if l3 != 2 {
		goto a
	}
	if l4 != 3 {
		goto a
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 1))) = b(q)
	goto a
d:
	return
}
func Fn35367(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var B, b, C, w, D, l, E, F, f, G i
	var H, K, L, N j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = G
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn35366(m, g+12, k, i(u(k)>>2), B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	Fn35376(m, b, w, (D-w)>>2)
	a = m.M
	H = *J(p.Add(a, u(l0)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = K
	*J(p.Add(a, u(b))) = H
	L = *J(p.Add(a, v(u(l0))+8))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = N
	*J(p.Add(a, v(u(b))+8)) = L
	Fn35375(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, E-l)
	a = m.M
h:
	F = *I(p.Add(a, v(u(l0))+8))
	f = F
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn35587(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var B, b, C, w, D, l, E, F, f, G i
	var H, K, L, N j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = G
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn35586(m, g+12, k, i(u(k)>>2), B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	Fn35596(m, b, w, (D-w)>>2)
	a = m.M
	H = *J(p.Add(a, u(l0)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = K
	*J(p.Add(a, u(b))) = H
	L = *J(p.Add(a, v(u(l0))+8))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = N
	*J(p.Add(a, v(u(b))+8)) = L
	Fn35595(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, E-l)
	a = m.M
h:
	F = *I(p.Add(a, v(u(l0))+8))
	f = F
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn35758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var h, c, e, f, d, g, k, l, n, o, q, r i
	var s, t, w, x, y, z, A, C j
	h = m.G0
	c = h - 160
	m.G0 = c
	base.MemoryCopy(m, c, l11, i(160))
	e = l0 + l1<<4
	s = *J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = s
	f = 56
	d = l0 + l1*f
	t = *J(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = t
	g = 72
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = x
	y = *J(p.Add(a, base.MemoryEA(m, v(u(d+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = l4
	*I(p.Add(a, v(u(c))+32)) = l3
	z = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, u(c))) = z
	A = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
	*J(p.Add(a, v(u(c))+56)) = A
	C = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = l6
	*I(p.Add(a, v(u(c))+88)) = l5
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(k) < 2 {
		goto b
	}
	if l7 != 0 {
		goto c
	}
	l = base.B2i32(l3 != 2) | l9
	*B(p.Add(a, v(u(c))+92)) = b(l)
c:
	if l8 != 0 {
		goto a
	}
	n = base.B2i32(l4 != 2) | l10
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 1))) = b(n)
a:
	Fn35744(m, l12, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	m.G0 = c + 160
	return
b:
	if l3 != 3 {
		goto e
	}
	if l4 == 2 {
		o = 1
		*B(p.Add(a, v(u(c))+92)) = b(o)
		goto a
	}
e:
	if l3 != 2 {
		goto a
	}
	if l4 != 3 {
		goto a
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 1))) = b(q)
	goto a
d:
	return
}
func Fn35759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) {
	a := m.M
	var h, c, e, f, d, g, k, l, n, o, q, r i
	var s, t, w, x, y, z, A, C j
	h = m.G0
	c = h - 160
	m.G0 = c
	base.MemoryCopy(m, c, l11, i(160))
	e = l0 + l1<<4
	s = *J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = s
	f = 56
	d = l0 + l1*f
	t = *J(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = t
	g = 72
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = x
	y = *J(p.Add(a, base.MemoryEA(m, v(u(d+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = l4
	*I(p.Add(a, v(u(c))+32)) = l3
	z = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, u(c))) = z
	A = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
	*J(p.Add(a, v(u(c))+56)) = A
	C = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = l6
	*I(p.Add(a, v(u(c))+88)) = l5
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(k) < 2 {
		goto b
	}
	if l7 != 0 {
		goto c
	}
	l = base.B2i32(l3 != 2) | l9
	*B(p.Add(a, v(u(c))+92)) = b(l)
c:
	if l8 != 0 {
		goto a
	}
	n = base.B2i32(l4 != 2) | l10
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 1))) = b(n)
a:
	Fn35744(m, l12, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	m.G0 = c + 160
	return
b:
	if l3 != 3 {
		goto e
	}
	if l4 == 2 {
		o = 1
		*B(p.Add(a, v(u(c))+92)) = b(o)
		goto a
	}
e:
	if l3 != 2 {
		goto a
	}
	if l4 != 3 {
		goto a
	}
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 1))) = b(q)
	goto a
d:
	return
}
func Fn35766(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var B, b, C, w, D, l, E, F, f, G i
	var H, K, L, N j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = G
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn35765(m, g+12, k, i(u(k)>>2), B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	Fn35775(m, b, w, (D-w)>>2)
	a = m.M
	H = *J(p.Add(a, u(l0)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = K
	*J(p.Add(a, u(b))) = H
	L = *J(p.Add(a, v(u(l0))+8))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = N
	*J(p.Add(a, v(u(b))+8)) = L
	Fn35774(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, E-l)
	a = m.M
h:
	F = *I(p.Add(a, v(u(l0))+8))
	f = F
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn35927(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, d, y, c, e, h, n, z, o, q, A, r, s, t, k i
	var B, b, C, w, D, l, E, F, f, G i
	var H, K, L, N j
	x = m.G0
	g = x - 32
	m.G0 = g
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != y {
		f = d
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(c) <= u(e) {
		goto b
	}
	h = d - c
	n = 2
	z = base.I32_div_s((c-e)>>(uint(n)%32)+1, i(-2))
	o = z << (uint(n) % 32)
	q = c + o
	if d == c {
		r = c
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, q, c, h)
d:
	A = *I(p.Add(a, v(u(l0))+4))
	r = A
c:
	s = q + h
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+4)) = r + o
	f = s
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 4
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = G
	m.G0 = g + 32
	return
b:
	t = 1
	if d == e {
		goto e
	}
	k = (d - e) >> (uint(t) % 32)
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = Fn35926(m, g+12, k, i(u(k)>>2), B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	w = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+8))
	Fn35936(m, b, w, (D-w)>>2)
	a = m.M
	H = *J(p.Add(a, u(l0)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = K
	*J(p.Add(a, u(b))) = H
	L = *J(p.Add(a, v(u(l0))+8))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = N
	*J(p.Add(a, v(u(b))+8)) = L
	Fn35935(m, b)
	a = m.M
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto h
	}
	E = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, E-l)
	a = m.M
h:
	F = *I(p.Add(a, v(u(l0))+8))
	f = F
	goto a
g:
	return
e:
	k = t
	goto f
}
func Fn36218(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, P, h, d, b, j, k, e, A, B, t, w, l, x, f i
	var C, g, c, Q, n, R, S, T, D, o, y, E, F, G, q, U i
	var H, V, J, W, K, z, L, N, O i
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_div_s(P-s, i(80))
	d = r
	b = s + 48
	j = h + 1
	k = r
	e = r
	for {
		if h != k {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
			U = *I(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 4)))
			if U != 1 {
				z = j
			} else {
				H = 1
				V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				if u(H) < u(V) {
					J = q + H
				} else {
					J = j
				}
				W = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
				if u(W) < 2 {
					K = J
				} else {
					K = j
				}
				z = K
			}
			if e < q {
				L = q
			} else {
				L = e
			}
			if d != 0 {
				N = d
			} else {
				N = k
			}
			if q == z {
				O = N
			} else {
				O = d
			}
			d = O
			b = b + 80
			j = z
			k = k + 1
			e = L
			continue
		}
		break
		break
	}
	A = 0
	B = e + 1
	t = d
	w = h
	l = A
	x = A
	f = B
	for {
		if w == 0 {
			break
		}
		C = t + 1
		g = s + t*80
		c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
		if c == x {
			y = l
			E = x
			F = f
		} else {
			Q = base.B2i32(c == f)
			if c == f {
				n = B
			} else {
				n = f
			}
			R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
			if R != 1 {
				o = n
			} else {
				S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
				if 1 < u(S) {
					o = n
				} else {
					T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
					if u(T) < 2 {
						o = n
					} else {
						if c < e {
							D = c + 1
						} else {
							D = 0
						}
						o = D
					}
				}
			}
			y = l + Q
			E = c
			F = o
		}
		if C == h {
			G = 0
		} else {
			G = C
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4))) = y
		t = G
		w = w + -1
		l = y
		x = E
		f = F
		continue
		break
	}
	return l
}
func Fn36392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, P, h, d, b, j, k, e, A, B, t, w, l, x, f i
	var C, g, c, Q, n, R, S, T, D, o, y, E, F, G, q, U i
	var H, V, J, W, K, z, L, N, O i
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = base.I32_div_s(P-s, i(80))
	d = r
	b = s + 48
	j = h + 1
	k = r
	e = r
	for {
		if h != k {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
			U = *I(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 4)))
			if U != 1 {
				z = j
			} else {
				H = 1
				V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				if u(H) < u(V) {
					J = q + H
				} else {
					J = j
				}
				W = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
				if u(W) < 2 {
					K = J
				} else {
					K = j
				}
				z = K
			}
			if e < q {
				L = q
			} else {
				L = e
			}
			if d != 0 {
				N = d
			} else {
				N = k
			}
			if q == z {
				O = N
			} else {
				O = d
			}
			d = O
			b = b + 80
			j = z
			k = k + 1
			e = L
			continue
		}
		break
		break
	}
	A = 0
	B = e + 1
	t = d
	w = h
	l = A
	x = A
	f = B
	for {
		if w == 0 {
			break
		}
		C = t + 1
		g = s + t*80
		c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
		if c == x {
			y = l
			E = x
			F = f
		} else {
			Q = base.B2i32(c == f)
			if c == f {
				n = B
			} else {
				n = f
			}
			R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
			if R != 1 {
				o = n
			} else {
				S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
				if 1 < u(S) {
					o = n
				} else {
					T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
					if u(T) < 2 {
						o = n
					} else {
						if c < e {
							D = c + 1
						} else {
							D = 0
						}
						o = D
					}
				}
			}
			y = l + Q
			E = c
			F = o
		}
		if C == h {
			G = 0
		} else {
			G = C
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4))) = y
		t = G
		w = w + -1
		l = y
		x = E
		f = F
		continue
		break
	}
	return l
}
func Fn36778(m *base.Module, l0 int32) int64 {
	a := m.M
	var k, t, c, w, l, x, y, n, z, A, C, o, g, D, E, F i
	var G, H, K, L, N, O, P, Q, R, S, T, U, d, V, q, W i
	var X, r, e, Y, s, Z i
	var h, aa, f j
	k = 0
	t = m.G0
	c = t - 64
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(k)
	*I(p.Add(a, v(u(c))+56)) = k
	*I(p.Add(a, v(u(c))+52)) = 15060140
	*J(p.Add(a, v(u(c))+44)) = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 144, 4)))
	n = m.T0[y].(func(*base.Module, i, i) i)(m, l, c+44)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	A = *I(p.Add(a, v(u(l0))+116))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	h = 0
	if o != 0 {
		f = h
		goto b
	}
	g = Fn36690(m, c+8, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if g != 0 {
		goto e
	}
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 664, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = G
	Fn52178(m, 3037, 0, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(L)
	f = h
b:
	e = c + 44
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if Y != 1 {
		goto f
	}
	s = 0
	*I(p.Add(a, v(u(e))+12)) = s
	*B(p.Add(a, v(u(e))+16)) = b(s)
	Z = *I(p.Add(a, u(e)))
	Fn9058(m, Z)
	a = m.M
	*J(p.Add(a, u(e))) = 0
f:
	m.G0 = c + 64
	return f
c:
	f = base.I64_extend_i32_u(r)
	goto b
d:
	X = 1
	*B(p.Add(a, v(u(l0))+106)) = b(X)
	f = 0
	goto b
a:
	U = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d = c + 44
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if V != 1 {
		goto g
	}
	q = 0
	*I(p.Add(a, v(u(d))+12)) = q
	*B(p.Add(a, v(u(d))+16)) = b(q)
	W = *I(p.Add(a, u(d)))
	Fn9058(m, W)
	a = m.M
	*J(p.Add(a, u(d))) = 0
g:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	return 0
e:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	O = Fn36655(m, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		Q = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(Q)
		f = h
		goto b
	}
	R = i(*B(p.Add(a, v(u(l0))+106)))
	if R != 0 {
		r = 1
		goto c
	}
	S = Fn43035(m, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = S
	goto c
}
func Fn37793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, c, w, f, x, y, z, A, C, D, E, F, d, G, H, g i
	var n, e, l, J, K, L, N, O, P, Q, R, o, h, S, q, k i
	var r, s, T i
	var U j
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = w
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if f == x {
		goto b
	}
	y = Fn39194(m, l3, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = f + 20
		goto e
	}
b:
	m.G0 = c + 16
	return
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(F)
	d = Fn13838(m, c+4, D, c+3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = l0
f:
	if g != l1 {
		goto g
	}
	n = 0
	e = n
	l = n
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(J) <= u(e) {
		goto c
	}
	K = *I(p.Add(a, u(d)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(L)>>(uint(e)%32))&1 != 0 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	O = Fn39194(m, l3, N+l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto j
	}
	if O == 0 {
		goto c
	}
i:
	e = e + 1
	l = l + 20
	goto h
a:
	return
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+104)), 0, 4)))
	s = H + i(u(r)>>3)&536870908
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, u(s))) = i(j(i(1)<<(uint(r)%32)) | j(T))
	g = g + 160
	goto f
c:
	S = m.G0
	q = 16
	k = S - q
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = d
	Fn29780(m, k+12)
	a = m.M
	m.G0 = k + q
	goto b
j:
	Q = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = m.G0
	o = 16
	h = R - o
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	Fn29780(m, h+12)
	a = m.M
	m.G0 = h + o
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn37830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, c, w, f, x, y, z, A, C, D, E, F, d, G, H, g i
	var n, e, l, J, K, L, N, O, P, Q, R, o, h, S, q, k i
	var r, s, T i
	var U j
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = w
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if f == x {
		goto b
	}
	y = Fn39135(m, l3, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = f + 20
		goto e
	}
b:
	m.G0 = c + 16
	return
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(F)
	d = Fn13838(m, c+4, D, c+3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = l0
f:
	if g != l1 {
		goto g
	}
	n = 0
	e = n
	l = n
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(J) <= u(e) {
		goto c
	}
	K = *I(p.Add(a, u(d)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(L)>>(uint(e)%32))&1 != 0 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	O = Fn39135(m, l3, N+l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto j
	}
	if O == 0 {
		goto c
	}
i:
	e = e + 1
	l = l + 20
	goto h
a:
	return
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+104)), 0, 4)))
	s = H + i(u(r)>>3)&536870908
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, u(s))) = i(j(i(1)<<(uint(r)%32)) | j(T))
	g = g + 160
	goto f
c:
	S = m.G0
	q = 16
	k = S - q
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = d
	Fn29780(m, k+12)
	a = m.M
	m.G0 = k + q
	goto b
j:
	Q = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = m.G0
	o = 16
	h = R - o
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	Fn29780(m, h+12)
	a = m.M
	m.G0 = h + o
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn38138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var U, a, t, v, w, x, j, b, y, z, A, B, V, W, X, d i
	var C, D, e, E, F, G, H, Y, Z, aa, k, I, l, f, n, o i
	var q, J, K, r, c, L, M, N, O, ab, ac, ad, g, P, Q, h i
	var R, S, T, ae, af, ag, s i
	U = m.G0
	a = U - 176
	m.G0 = a
	t = base.I32_div_s(l3-l0, i(168))
	if l2 < 2 {
		goto a
	}
	v = i(u(l2+-2) >> 1)
	if v < t {
		goto a
	}
	w = 1
	x = t << (uint(w) % 32)
	j = x | w
	b = l0 + j*168
	y = x + 2
	if l2 <= y {
		e = b
		E = j
		goto f
	}
	z = b + 168
	A = b + 36
	B = b + 204
	V = Fn29683(m, A, B)
	if V == 0 {
		goto g
	}
	d = 1
b:
	if d != 0 {
		goto h
	}
	C = b
i:
	if d != 0 {
		goto j
	}
	D = j
k:
	e = C
	E = D
f:
	F = 36
	G = e + F
	H = l3 + F
	Y = Fn29683(m, G, H)
	if Y == 0 {
		goto l
	}
	k = 1
c:
	if k != 0 {
		goto a
	}
	base.MemoryCopy(m, a+8, l3, i(168))
	l = l3
	n = e
	q = E
	I = l
	f = n
	o = q
m:
	base.MemoryCopy(m, I, f, i(164))
	if v < o {
		goto n
	}
	J = 1
	K = o << (uint(J) % 32)
	r = K | J
	c = l0 + r*168
	L = K + 2
	if l2 <= L {
		h = c
		R = r
		goto o
	}
	M = c + 168
	N = c + 36
	O = c + 204
	ab = Fn29683(m, N, O)
	if ab == 0 {
		goto p
	}
	g = 1
d:
	if g != 0 {
		goto q
	}
	P = c
r:
	if g != 0 {
		goto s
	}
	Q = r
t:
	h = P
	R = Q
o:
	S = h + 36
	T = a + 44
	ae = Fn29683(m, S, T)
	if ae == 0 {
		goto u
	}
	s = 1
e:
	if s == 0 {
		l = f
		n = h
		q = R
		I = l
		f = n
		o = q
		goto m
	}
n:
	base.MemoryCopy(m, f, a+8, i(164))
a:
	m.G0 = a + 176
	return
g:
	W = Fn29684(m, A, B)
	if W == 0 {
		d = 0
		goto b
	}
	X = Fn38135(m, b, z)
	d = X
	goto b
h:
	C = z
	goto i
j:
	D = y
	goto k
l:
	Z = Fn29684(m, G, H)
	if Z == 0 {
		k = 0
		goto c
	}
	aa = Fn38135(m, e, l3)
	k = aa
	goto c
p:
	ac = Fn29684(m, N, O)
	if ac == 0 {
		g = 0
		goto d
	}
	ad = Fn38135(m, c, M)
	g = ad
	goto d
q:
	P = M
	goto r
s:
	Q = L
	goto t
u:
	af = Fn29684(m, S, T)
	if af == 0 {
		s = 0
		goto e
	}
	ag = Fn38135(m, h, a+8)
	s = ag
	goto e
}
func Fn38161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, d, B, C, D, E, k, b, F, g, V, l, W, X, Y, Z i
	var aa, n, G, H, e, J, ab, o, ac, ad, ae, af, ag, K, L, q i
	var h, r, s, t, N, O, w, c, P, j, ah, x, ai, aj, ak, al i
	var am, y, Q, R, f, S, z, an, A, ao, ap, aq, ar, as, T i
	U = m.G0
	d = U - 176
	m.G0 = d
	B = base.I32_div_s(l3-l0, i(168))
	if l2 < 2 {
		goto a
	}
	C = i(u(l2+-2) >> 1)
	if C < B {
		goto a
	}
	D = 1
	E = B << (uint(D) % 32)
	k = E | D
	b = l0 + k*168
	F = E + 2
	if l2 <= F {
		e = b
		J = k
		goto b
	}
	g = b + 168
	V = m.G0
	l = V - 16
	m.G0 = l
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 4)))
	if W != X {
		goto c
	}
	Y = Fn38155(m, l+15, b, g)
	a = m.M
	n = Y
d:
	m.G0 = l + 16
	if n != 0 {
		goto e
	}
	G = b
f:
	if n != 0 {
		goto g
	}
	H = k
h:
	e = G
	J = H
b:
	ab = m.G0
	o = ab - 16
	m.G0 = o
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	if ac != ad {
		goto i
	}
	ae = Fn38155(m, o+15, e, l3)
	a = m.M
	K = ae
j:
	m.G0 = o + 16
	if K != 0 {
		goto a
	}
	base.MemoryCopy(m, d+8, l3, i(168))
	q = l3
	r = e
	t = J
	L = q
	h = r
	s = t
k:
	base.MemoryCopy(m, L, h, i(164))
	if C < s {
		goto l
	}
	N = 1
	O = s << (uint(N) % 32)
	w = O | N
	c = l0 + w*168
	P = O + 2
	if l2 <= P {
		f = c
		S = w
		goto m
	}
	j = c + 168
	ah = m.G0
	x = ah - 16
	m.G0 = x
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 104, 4)))
	if ai != aj {
		goto n
	}
	ak = Fn38155(m, x+15, c, j)
	a = m.M
	y = ak
o:
	m.G0 = x + 16
	if y != 0 {
		goto p
	}
	Q = c
q:
	if y != 0 {
		goto r
	}
	R = w
s:
	f = Q
	S = R
m:
	z = d + 8
	an = m.G0
	A = an - 16
	m.G0 = A
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 104, 4)))
	if ao != ap {
		goto t
	}
	aq = Fn38155(m, A+15, f, z)
	a = m.M
	T = aq
u:
	m.G0 = A + 16
	if T == 0 {
		q = h
		r = f
		t = S
		L = q
		h = r
		s = t
		goto k
	}
l:
	base.MemoryCopy(m, h, d+8, i(164))
a:
	m.G0 = d + 176
	return
c:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 160, 4)))
	n = base.B2i32(Z < aa)
	goto d
e:
	G = g
	goto f
g:
	H = F
	goto h
i:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 160, 4)))
	K = base.B2i32(af < ag)
	goto j
n:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 160, 4)))
	y = base.B2i32(al < am)
	goto o
p:
	Q = j
	goto q
r:
	R = P
	goto s
t:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 160, 4)))
	T = base.B2i32(ar < as)
	goto u
}
func Fn38186(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var o, d, c, f, g, e, j, q, k, r, h, a, l, n, s i
	o = m.G0
	d = o - 160
	m.G0 = d
	if l0 == l1 {
		goto b
	}
	c = l0
	f = l0 + -64
d:
	g = c + 168
	if g == l1 {
		goto b
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 272, 4)))
	j = *I(p.Add(b, v(u(c))+104))
	if j <= e {
		goto e
	}
	q = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 276, 4)))
	h = q
f:
	base.MemoryCopy(m, d+56, g, i(104))
	base.MemoryCopy(m, d, c+280, i(56))
	a = f
g:
	l = a + 64
	base.MemoryCopy(m, a+232, l, i(164))
	n = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	if e < n {
		goto h
	}
	if e != n {
		goto c
	}
	s = *I(p.Add(b, base.MemoryEA(m, v(u(a+4)), 0, 4)))
	if s <= h {
		goto c
	}
h:
	a = a + -168
	goto g
b:
	m.G0 = d + 160
	return
a:
	c = g
	f = f + 168
	goto d
e:
	if e != j {
		goto a
	}
	k = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 276, 4)))
	r = *I(p.Add(b, v(u(c))+108))
	if r <= k {
		goto a
	}
	h = k
	goto f
i:
	base.MemoryCopy(m, l, d+56, i(104))
	*I(p.Add(b, base.MemoryEA(m, v(u(a+172)), 0, 4))) = h
	*I(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 4))) = e
	base.MemoryCopy(m, a+176, d, i(52))
	goto a
c:
	goto i
}
func Fn38212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var U, a, t, v, w, x, j, b, y, z, A, B, V, W, X, d i
	var C, D, e, E, F, G, H, Y, Z, aa, k, I, l, f, n, o i
	var q, J, K, r, c, L, M, N, O, ab, ac, ad, g, P, Q, h i
	var R, S, T, ae, af, ag, s i
	U = m.G0
	a = U - 176
	m.G0 = a
	t = base.I32_div_s(l3-l0, i(168))
	if l2 < 2 {
		goto a
	}
	v = i(u(l2+-2) >> 1)
	if v < t {
		goto a
	}
	w = 1
	x = t << (uint(w) % 32)
	j = x | w
	b = l0 + j*168
	y = x + 2
	if l2 <= y {
		e = b
		E = j
		goto f
	}
	z = b + 168
	A = b + 100
	B = b + 268
	V = Fn29683(m, A, B)
	if V == 0 {
		goto g
	}
	d = 1
b:
	if d != 0 {
		goto h
	}
	C = b
i:
	if d != 0 {
		goto j
	}
	D = j
k:
	e = C
	E = D
f:
	F = 100
	G = e + F
	H = l3 + F
	Y = Fn29683(m, G, H)
	if Y == 0 {
		goto l
	}
	k = 1
c:
	if k != 0 {
		goto a
	}
	base.MemoryCopy(m, a+8, l3, i(168))
	l = l3
	n = e
	q = E
	I = l
	f = n
	o = q
m:
	base.MemoryCopy(m, I, f, i(164))
	if v < o {
		goto n
	}
	J = 1
	K = o << (uint(J) % 32)
	r = K | J
	c = l0 + r*168
	L = K + 2
	if l2 <= L {
		h = c
		R = r
		goto o
	}
	M = c + 168
	N = c + 100
	O = c + 268
	ab = Fn29683(m, N, O)
	if ab == 0 {
		goto p
	}
	g = 1
d:
	if g != 0 {
		goto q
	}
	P = c
r:
	if g != 0 {
		goto s
	}
	Q = r
t:
	h = P
	R = Q
o:
	S = h + 100
	T = a + 108
	ae = Fn29683(m, S, T)
	if ae == 0 {
		goto u
	}
	s = 1
e:
	if s == 0 {
		l = f
		n = h
		q = R
		I = l
		f = n
		o = q
		goto m
	}
n:
	base.MemoryCopy(m, f, a+8, i(164))
a:
	m.G0 = a + 176
	return
g:
	W = Fn29684(m, A, B)
	if W == 0 {
		d = 0
		goto b
	}
	X = Fn38209(m, b, z)
	d = X
	goto b
h:
	C = z
	goto i
j:
	D = y
	goto k
l:
	Z = Fn29684(m, G, H)
	if Z == 0 {
		k = 0
		goto c
	}
	aa = Fn38209(m, e, l3)
	k = aa
	goto c
p:
	ac = Fn29684(m, N, O)
	if ac == 0 {
		g = 0
		goto d
	}
	ad = Fn38209(m, c, M)
	g = ad
	goto d
q:
	P = M
	goto r
s:
	Q = L
	goto t
u:
	af = Fn29684(m, S, T)
	if af == 0 {
		s = 0
		goto e
	}
	ag = Fn38209(m, h, a+8)
	s = ag
	goto e
}
func Fn38445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var U, a, t, v, w, x, j, b, y, z, A, B, V, W, X, d i
	var C, D, e, E, F, G, H, Y, Z, aa, k, I, l, f, n, o i
	var q, J, K, r, c, L, M, N, O, ab, ac, ad, g, P, Q, h i
	var R, S, T, ae, af, ag, s i
	U = m.G0
	a = U - 176
	m.G0 = a
	t = base.I32_div_s(l3-l0, i(168))
	if l2 < 2 {
		goto a
	}
	v = i(u(l2+-2) >> 1)
	if v < t {
		goto a
	}
	w = 1
	x = t << (uint(w) % 32)
	j = x | w
	b = l0 + j*168
	y = x + 2
	if l2 <= y {
		e = b
		E = j
		goto f
	}
	z = b + 168
	A = b + 36
	B = b + 204
	V = Fn29683(m, A, B)
	if V == 0 {
		goto g
	}
	d = 1
b:
	if d != 0 {
		goto h
	}
	C = b
i:
	if d != 0 {
		goto j
	}
	D = j
k:
	e = C
	E = D
f:
	F = 36
	G = e + F
	H = l3 + F
	Y = Fn29683(m, G, H)
	if Y == 0 {
		goto l
	}
	k = 1
c:
	if k != 0 {
		goto a
	}
	base.MemoryCopy(m, a+8, l3, i(168))
	l = l3
	n = e
	q = E
	I = l
	f = n
	o = q
m:
	base.MemoryCopy(m, I, f, i(164))
	if v < o {
		goto n
	}
	J = 1
	K = o << (uint(J) % 32)
	r = K | J
	c = l0 + r*168
	L = K + 2
	if l2 <= L {
		h = c
		R = r
		goto o
	}
	M = c + 168
	N = c + 36
	O = c + 204
	ab = Fn29683(m, N, O)
	if ab == 0 {
		goto p
	}
	g = 1
d:
	if g != 0 {
		goto q
	}
	P = c
r:
	if g != 0 {
		goto s
	}
	Q = r
t:
	h = P
	R = Q
o:
	S = h + 36
	T = a + 44
	ae = Fn29683(m, S, T)
	if ae == 0 {
		goto u
	}
	s = 1
e:
	if s == 0 {
		l = f
		n = h
		q = R
		I = l
		f = n
		o = q
		goto m
	}
n:
	base.MemoryCopy(m, f, a+8, i(164))
a:
	m.G0 = a + 176
	return
g:
	W = Fn29684(m, A, B)
	if W == 0 {
		d = 0
		goto b
	}
	X = Fn38442(m, b, z)
	d = X
	goto b
h:
	C = z
	goto i
j:
	D = y
	goto k
l:
	Z = Fn29684(m, G, H)
	if Z == 0 {
		k = 0
		goto c
	}
	aa = Fn38442(m, e, l3)
	k = aa
	goto c
p:
	ac = Fn29684(m, N, O)
	if ac == 0 {
		g = 0
		goto d
	}
	ad = Fn38442(m, c, M)
	g = ad
	goto d
q:
	P = M
	goto r
s:
	Q = L
	goto t
u:
	af = Fn29684(m, S, T)
	if af == 0 {
		s = 0
		goto e
	}
	ag = Fn38442(m, h, a+8)
	s = ag
	goto e
}
func Fn38468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, d, B, C, D, E, k, b, F, g, V, l, W, X, Y, Z i
	var aa, n, G, H, e, J, ab, o, ac, ad, ae, af, ag, K, L, q i
	var h, r, s, t, N, O, w, c, P, j, ah, x, ai, aj, ak, al i
	var am, y, Q, R, f, S, z, an, A, ao, ap, aq, ar, as, T i
	U = m.G0
	d = U - 176
	m.G0 = d
	B = base.I32_div_s(l3-l0, i(168))
	if l2 < 2 {
		goto a
	}
	C = i(u(l2+-2) >> 1)
	if C < B {
		goto a
	}
	D = 1
	E = B << (uint(D) % 32)
	k = E | D
	b = l0 + k*168
	F = E + 2
	if l2 <= F {
		e = b
		J = k
		goto b
	}
	g = b + 168
	V = m.G0
	l = V - 16
	m.G0 = l
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 4)))
	if W != X {
		goto c
	}
	Y = Fn38462(m, l+15, b, g)
	a = m.M
	n = Y
d:
	m.G0 = l + 16
	if n != 0 {
		goto e
	}
	G = b
f:
	if n != 0 {
		goto g
	}
	H = k
h:
	e = G
	J = H
b:
	ab = m.G0
	o = ab - 16
	m.G0 = o
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	if ac != ad {
		goto i
	}
	ae = Fn38462(m, o+15, e, l3)
	a = m.M
	K = ae
j:
	m.G0 = o + 16
	if K != 0 {
		goto a
	}
	base.MemoryCopy(m, d+8, l3, i(168))
	q = l3
	r = e
	t = J
	L = q
	h = r
	s = t
k:
	base.MemoryCopy(m, L, h, i(164))
	if C < s {
		goto l
	}
	N = 1
	O = s << (uint(N) % 32)
	w = O | N
	c = l0 + w*168
	P = O + 2
	if l2 <= P {
		f = c
		S = w
		goto m
	}
	j = c + 168
	ah = m.G0
	x = ah - 16
	m.G0 = x
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 104, 4)))
	if ai != aj {
		goto n
	}
	ak = Fn38462(m, x+15, c, j)
	a = m.M
	y = ak
o:
	m.G0 = x + 16
	if y != 0 {
		goto p
	}
	Q = c
q:
	if y != 0 {
		goto r
	}
	R = w
s:
	f = Q
	S = R
m:
	z = d + 8
	an = m.G0
	A = an - 16
	m.G0 = A
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 104, 4)))
	if ao != ap {
		goto t
	}
	aq = Fn38462(m, A+15, f, z)
	a = m.M
	T = aq
u:
	m.G0 = A + 16
	if T == 0 {
		q = h
		r = f
		t = S
		L = q
		h = r
		s = t
		goto k
	}
l:
	base.MemoryCopy(m, h, d+8, i(164))
a:
	m.G0 = d + 176
	return
c:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 160, 4)))
	n = base.B2i32(Z < aa)
	goto d
e:
	G = g
	goto f
g:
	H = F
	goto h
i:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 160, 4)))
	K = base.B2i32(af < ag)
	goto j
n:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 160, 4)))
	y = base.B2i32(al < am)
	goto o
p:
	Q = j
	goto q
r:
	R = P
	goto s
t:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 160, 4)))
	T = base.B2i32(ar < as)
	goto u
}
func Fn38488(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var o, d, c, f, g, e, j, q, k, r, h, a, l, n, s i
	o = m.G0
	d = o - 160
	m.G0 = d
	if l0 == l1 {
		goto b
	}
	c = l0
	f = l0 + -64
d:
	g = c + 168
	if g == l1 {
		goto b
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 272, 4)))
	j = *I(p.Add(b, v(u(c))+104))
	if j <= e {
		goto e
	}
	q = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 276, 4)))
	h = q
f:
	base.MemoryCopy(m, d+56, g, i(104))
	base.MemoryCopy(m, d, c+280, i(56))
	a = f
g:
	l = a + 64
	base.MemoryCopy(m, a+232, l, i(164))
	n = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	if e < n {
		goto h
	}
	if e != n {
		goto c
	}
	s = *I(p.Add(b, base.MemoryEA(m, v(u(a+4)), 0, 4)))
	if s <= h {
		goto c
	}
h:
	a = a + -168
	goto g
b:
	m.G0 = d + 160
	return
a:
	c = g
	f = f + 168
	goto d
e:
	if e != j {
		goto a
	}
	k = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 276, 4)))
	r = *I(p.Add(b, v(u(c))+108))
	if r <= k {
		goto a
	}
	h = k
	goto f
i:
	base.MemoryCopy(m, l, d+56, i(104))
	*I(p.Add(b, base.MemoryEA(m, v(u(a+172)), 0, 4))) = h
	*I(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 4))) = e
	base.MemoryCopy(m, a+176, d, i(52))
	goto a
c:
	goto i
}
func Fn38514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var U, a, t, v, w, x, j, b, y, z, A, B, V, W, X, d i
	var C, D, e, E, F, G, H, Y, Z, aa, k, I, l, f, n, o i
	var q, J, K, r, c, L, M, N, O, ab, ac, ad, g, P, Q, h i
	var R, S, T, ae, af, ag, s i
	U = m.G0
	a = U - 176
	m.G0 = a
	t = base.I32_div_s(l3-l0, i(168))
	if l2 < 2 {
		goto a
	}
	v = i(u(l2+-2) >> 1)
	if v < t {
		goto a
	}
	w = 1
	x = t << (uint(w) % 32)
	j = x | w
	b = l0 + j*168
	y = x + 2
	if l2 <= y {
		e = b
		E = j
		goto f
	}
	z = b + 168
	A = b + 100
	B = b + 268
	V = Fn29683(m, A, B)
	if V == 0 {
		goto g
	}
	d = 1
b:
	if d != 0 {
		goto h
	}
	C = b
i:
	if d != 0 {
		goto j
	}
	D = j
k:
	e = C
	E = D
f:
	F = 100
	G = e + F
	H = l3 + F
	Y = Fn29683(m, G, H)
	if Y == 0 {
		goto l
	}
	k = 1
c:
	if k != 0 {
		goto a
	}
	base.MemoryCopy(m, a+8, l3, i(168))
	l = l3
	n = e
	q = E
	I = l
	f = n
	o = q
m:
	base.MemoryCopy(m, I, f, i(164))
	if v < o {
		goto n
	}
	J = 1
	K = o << (uint(J) % 32)
	r = K | J
	c = l0 + r*168
	L = K + 2
	if l2 <= L {
		h = c
		R = r
		goto o
	}
	M = c + 168
	N = c + 100
	O = c + 268
	ab = Fn29683(m, N, O)
	if ab == 0 {
		goto p
	}
	g = 1
d:
	if g != 0 {
		goto q
	}
	P = c
r:
	if g != 0 {
		goto s
	}
	Q = r
t:
	h = P
	R = Q
o:
	S = h + 100
	T = a + 108
	ae = Fn29683(m, S, T)
	if ae == 0 {
		goto u
	}
	s = 1
e:
	if s == 0 {
		l = f
		n = h
		q = R
		I = l
		f = n
		o = q
		goto m
	}
n:
	base.MemoryCopy(m, f, a+8, i(164))
a:
	m.G0 = a + 176
	return
g:
	W = Fn29684(m, A, B)
	if W == 0 {
		d = 0
		goto b
	}
	X = Fn38511(m, b, z)
	d = X
	goto b
h:
	C = z
	goto i
j:
	D = y
	goto k
l:
	Z = Fn29684(m, G, H)
	if Z == 0 {
		k = 0
		goto c
	}
	aa = Fn38511(m, e, l3)
	k = aa
	goto c
p:
	ac = Fn29684(m, N, O)
	if ac == 0 {
		g = 0
		goto d
	}
	ad = Fn38511(m, c, M)
	g = ad
	goto d
q:
	P = M
	goto r
s:
	Q = L
	goto t
u:
	af = Fn29684(m, S, T)
	if af == 0 {
		s = 0
		goto e
	}
	ag = Fn38511(m, h, a+8)
	s = ag
	goto e
}
func Fn38730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var U, a, t, v, w, x, j, b, y, z, A, B, V, W, X, d i
	var C, D, e, E, F, G, H, Y, Z, aa, k, I, l, f, n, o i
	var q, J, K, r, c, L, M, N, O, ab, ac, ad, g, P, Q, h i
	var R, S, T, ae, af, ag, s i
	U = m.G0
	a = U - 176
	m.G0 = a
	t = base.I32_div_s(l3-l0, i(168))
	if l2 < 2 {
		goto a
	}
	v = i(u(l2+-2) >> 1)
	if v < t {
		goto a
	}
	w = 1
	x = t << (uint(w) % 32)
	j = x | w
	b = l0 + j*168
	y = x + 2
	if l2 <= y {
		e = b
		E = j
		goto f
	}
	z = b + 168
	A = b + 36
	B = b + 204
	V = Fn29683(m, A, B)
	if V == 0 {
		goto g
	}
	d = 1
b:
	if d != 0 {
		goto h
	}
	C = b
i:
	if d != 0 {
		goto j
	}
	D = j
k:
	e = C
	E = D
f:
	F = 36
	G = e + F
	H = l3 + F
	Y = Fn29683(m, G, H)
	if Y == 0 {
		goto l
	}
	k = 1
c:
	if k != 0 {
		goto a
	}
	base.MemoryCopy(m, a+8, l3, i(168))
	l = l3
	n = e
	q = E
	I = l
	f = n
	o = q
m:
	base.MemoryCopy(m, I, f, i(164))
	if v < o {
		goto n
	}
	J = 1
	K = o << (uint(J) % 32)
	r = K | J
	c = l0 + r*168
	L = K + 2
	if l2 <= L {
		h = c
		R = r
		goto o
	}
	M = c + 168
	N = c + 36
	O = c + 204
	ab = Fn29683(m, N, O)
	if ab == 0 {
		goto p
	}
	g = 1
d:
	if g != 0 {
		goto q
	}
	P = c
r:
	if g != 0 {
		goto s
	}
	Q = r
t:
	h = P
	R = Q
o:
	S = h + 36
	T = a + 44
	ae = Fn29683(m, S, T)
	if ae == 0 {
		goto u
	}
	s = 1
e:
	if s == 0 {
		l = f
		n = h
		q = R
		I = l
		f = n
		o = q
		goto m
	}
n:
	base.MemoryCopy(m, f, a+8, i(164))
a:
	m.G0 = a + 176
	return
g:
	W = Fn29684(m, A, B)
	if W == 0 {
		d = 0
		goto b
	}
	X = Fn38727(m, b, z)
	d = X
	goto b
h:
	C = z
	goto i
j:
	D = y
	goto k
l:
	Z = Fn29684(m, G, H)
	if Z == 0 {
		k = 0
		goto c
	}
	aa = Fn38727(m, e, l3)
	k = aa
	goto c
p:
	ac = Fn29684(m, N, O)
	if ac == 0 {
		g = 0
		goto d
	}
	ad = Fn38727(m, c, M)
	g = ad
	goto d
q:
	P = M
	goto r
s:
	Q = L
	goto t
u:
	af = Fn29684(m, S, T)
	if af == 0 {
		s = 0
		goto e
	}
	ag = Fn38727(m, h, a+8)
	s = ag
	goto e
}
func Fn38752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, d, B, C, D, E, k, b, F, g, V, l, W, X, Y, Z i
	var aa, n, G, H, e, J, ab, o, ac, ad, ae, af, ag, K, L, q i
	var h, r, s, t, N, O, w, c, P, j, ah, x, ai, aj, ak, al i
	var am, y, Q, R, f, S, z, an, A, ao, ap, aq, ar, as, T i
	U = m.G0
	d = U - 176
	m.G0 = d
	B = base.I32_div_s(l3-l0, i(168))
	if l2 < 2 {
		goto a
	}
	C = i(u(l2+-2) >> 1)
	if C < B {
		goto a
	}
	D = 1
	E = B << (uint(D) % 32)
	k = E | D
	b = l0 + k*168
	F = E + 2
	if l2 <= F {
		e = b
		J = k
		goto b
	}
	g = b + 168
	V = m.G0
	l = V - 16
	m.G0 = l
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 4)))
	if W != X {
		goto c
	}
	Y = Fn38747(m, l+15, b, g)
	a = m.M
	n = Y
d:
	m.G0 = l + 16
	if n != 0 {
		goto e
	}
	G = b
f:
	if n != 0 {
		goto g
	}
	H = k
h:
	e = G
	J = H
b:
	ab = m.G0
	o = ab - 16
	m.G0 = o
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	if ac != ad {
		goto i
	}
	ae = Fn38747(m, o+15, e, l3)
	a = m.M
	K = ae
j:
	m.G0 = o + 16
	if K != 0 {
		goto a
	}
	base.MemoryCopy(m, d+8, l3, i(168))
	q = l3
	r = e
	t = J
	L = q
	h = r
	s = t
k:
	base.MemoryCopy(m, L, h, i(164))
	if C < s {
		goto l
	}
	N = 1
	O = s << (uint(N) % 32)
	w = O | N
	c = l0 + w*168
	P = O + 2
	if l2 <= P {
		f = c
		S = w
		goto m
	}
	j = c + 168
	ah = m.G0
	x = ah - 16
	m.G0 = x
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 104, 4)))
	if ai != aj {
		goto n
	}
	ak = Fn38747(m, x+15, c, j)
	a = m.M
	y = ak
o:
	m.G0 = x + 16
	if y != 0 {
		goto p
	}
	Q = c
q:
	if y != 0 {
		goto r
	}
	R = w
s:
	f = Q
	S = R
m:
	z = d + 8
	an = m.G0
	A = an - 16
	m.G0 = A
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 104, 4)))
	if ao != ap {
		goto t
	}
	aq = Fn38747(m, A+15, f, z)
	a = m.M
	T = aq
u:
	m.G0 = A + 16
	if T == 0 {
		q = h
		r = f
		t = S
		L = q
		h = r
		s = t
		goto k
	}
l:
	base.MemoryCopy(m, h, d+8, i(164))
a:
	m.G0 = d + 176
	return
c:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 160, 4)))
	n = base.B2i32(Z < aa)
	goto d
e:
	G = g
	goto f
g:
	H = F
	goto h
i:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 160, 4)))
	K = base.B2i32(af < ag)
	goto j
n:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 160, 4)))
	y = base.B2i32(al < am)
	goto o
p:
	Q = j
	goto q
r:
	R = P
	goto s
t:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 160, 4)))
	T = base.B2i32(ar < as)
	goto u
}
func Fn38766(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var o, d, c, f, g, e, j, q, k, r, h, a, l, n, s i
	o = m.G0
	d = o - 160
	m.G0 = d
	if l0 == l1 {
		goto b
	}
	c = l0
	f = l0 + -64
d:
	g = c + 168
	if g == l1 {
		goto b
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 272, 4)))
	j = *I(p.Add(b, v(u(c))+104))
	if j <= e {
		goto e
	}
	q = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 276, 4)))
	h = q
f:
	base.MemoryCopy(m, d+56, g, i(104))
	base.MemoryCopy(m, d, c+280, i(56))
	a = f
g:
	l = a + 64
	base.MemoryCopy(m, a+232, l, i(164))
	n = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	if e < n {
		goto h
	}
	if e != n {
		goto c
	}
	s = *I(p.Add(b, base.MemoryEA(m, v(u(a+4)), 0, 4)))
	if s <= h {
		goto c
	}
h:
	a = a + -168
	goto g
b:
	m.G0 = d + 160
	return
a:
	c = g
	f = f + 168
	goto d
e:
	if e != j {
		goto a
	}
	k = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 276, 4)))
	r = *I(p.Add(b, v(u(c))+108))
	if r <= k {
		goto a
	}
	h = k
	goto f
i:
	base.MemoryCopy(m, l, d+56, i(104))
	*I(p.Add(b, base.MemoryEA(m, v(u(a+172)), 0, 4))) = h
	*I(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 4))) = e
	base.MemoryCopy(m, a+176, d, i(52))
	goto a
c:
	goto i
}
func Fn38792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var U, a, t, v, w, x, j, b, y, z, A, B, V, W, X, d i
	var C, D, e, E, F, G, H, Y, Z, aa, k, I, l, f, n, o i
	var q, J, K, r, c, L, M, N, O, ab, ac, ad, g, P, Q, h i
	var R, S, T, ae, af, ag, s i
	U = m.G0
	a = U - 176
	m.G0 = a
	t = base.I32_div_s(l3-l0, i(168))
	if l2 < 2 {
		goto a
	}
	v = i(u(l2+-2) >> 1)
	if v < t {
		goto a
	}
	w = 1
	x = t << (uint(w) % 32)
	j = x | w
	b = l0 + j*168
	y = x + 2
	if l2 <= y {
		e = b
		E = j
		goto f
	}
	z = b + 168
	A = b + 100
	B = b + 268
	V = Fn29683(m, A, B)
	if V == 0 {
		goto g
	}
	d = 1
b:
	if d != 0 {
		goto h
	}
	C = b
i:
	if d != 0 {
		goto j
	}
	D = j
k:
	e = C
	E = D
f:
	F = 100
	G = e + F
	H = l3 + F
	Y = Fn29683(m, G, H)
	if Y == 0 {
		goto l
	}
	k = 1
c:
	if k != 0 {
		goto a
	}
	base.MemoryCopy(m, a+8, l3, i(168))
	l = l3
	n = e
	q = E
	I = l
	f = n
	o = q
m:
	base.MemoryCopy(m, I, f, i(164))
	if v < o {
		goto n
	}
	J = 1
	K = o << (uint(J) % 32)
	r = K | J
	c = l0 + r*168
	L = K + 2
	if l2 <= L {
		h = c
		R = r
		goto o
	}
	M = c + 168
	N = c + 100
	O = c + 268
	ab = Fn29683(m, N, O)
	if ab == 0 {
		goto p
	}
	g = 1
d:
	if g != 0 {
		goto q
	}
	P = c
r:
	if g != 0 {
		goto s
	}
	Q = r
t:
	h = P
	R = Q
o:
	S = h + 100
	T = a + 108
	ae = Fn29683(m, S, T)
	if ae == 0 {
		goto u
	}
	s = 1
e:
	if s == 0 {
		l = f
		n = h
		q = R
		I = l
		f = n
		o = q
		goto m
	}
n:
	base.MemoryCopy(m, f, a+8, i(164))
a:
	m.G0 = a + 176
	return
g:
	W = Fn29684(m, A, B)
	if W == 0 {
		d = 0
		goto b
	}
	X = Fn38789(m, b, z)
	d = X
	goto b
h:
	C = z
	goto i
j:
	D = y
	goto k
l:
	Z = Fn29684(m, G, H)
	if Z == 0 {
		k = 0
		goto c
	}
	aa = Fn38789(m, e, l3)
	k = aa
	goto c
p:
	ac = Fn29684(m, N, O)
	if ac == 0 {
		g = 0
		goto d
	}
	ad = Fn38789(m, c, M)
	g = ad
	goto d
q:
	P = M
	goto r
s:
	Q = L
	goto t
u:
	af = Fn29684(m, S, T)
	if af == 0 {
		s = 0
		goto e
	}
	ag = Fn38789(m, h, a+8)
	s = ag
	goto e
}
func Fn38973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var U, a, t, v, w, x, j, b, y, z, A, B, V, W, X, d i
	var C, D, e, E, F, G, H, Y, Z, aa, k, I, l, f, n, o i
	var q, J, K, r, c, L, M, N, O, ab, ac, ad, g, P, Q, h i
	var R, S, T, ae, af, ag, s i
	U = m.G0
	a = U - 176
	m.G0 = a
	t = base.I32_div_s(l3-l0, i(168))
	if l2 < 2 {
		goto a
	}
	v = i(u(l2+-2) >> 1)
	if v < t {
		goto a
	}
	w = 1
	x = t << (uint(w) % 32)
	j = x | w
	b = l0 + j*168
	y = x + 2
	if l2 <= y {
		e = b
		E = j
		goto f
	}
	z = b + 168
	A = b + 36
	B = b + 204
	V = Fn29683(m, A, B)
	if V == 0 {
		goto g
	}
	d = 1
b:
	if d != 0 {
		goto h
	}
	C = b
i:
	if d != 0 {
		goto j
	}
	D = j
k:
	e = C
	E = D
f:
	F = 36
	G = e + F
	H = l3 + F
	Y = Fn29683(m, G, H)
	if Y == 0 {
		goto l
	}
	k = 1
c:
	if k != 0 {
		goto a
	}
	base.MemoryCopy(m, a+8, l3, i(168))
	l = l3
	n = e
	q = E
	I = l
	f = n
	o = q
m:
	base.MemoryCopy(m, I, f, i(164))
	if v < o {
		goto n
	}
	J = 1
	K = o << (uint(J) % 32)
	r = K | J
	c = l0 + r*168
	L = K + 2
	if l2 <= L {
		h = c
		R = r
		goto o
	}
	M = c + 168
	N = c + 36
	O = c + 204
	ab = Fn29683(m, N, O)
	if ab == 0 {
		goto p
	}
	g = 1
d:
	if g != 0 {
		goto q
	}
	P = c
r:
	if g != 0 {
		goto s
	}
	Q = r
t:
	h = P
	R = Q
o:
	S = h + 36
	T = a + 44
	ae = Fn29683(m, S, T)
	if ae == 0 {
		goto u
	}
	s = 1
e:
	if s == 0 {
		l = f
		n = h
		q = R
		I = l
		f = n
		o = q
		goto m
	}
n:
	base.MemoryCopy(m, f, a+8, i(164))
a:
	m.G0 = a + 176
	return
g:
	W = Fn29684(m, A, B)
	if W == 0 {
		d = 0
		goto b
	}
	X = Fn38970(m, b, z)
	d = X
	goto b
h:
	C = z
	goto i
j:
	D = y
	goto k
l:
	Z = Fn29684(m, G, H)
	if Z == 0 {
		k = 0
		goto c
	}
	aa = Fn38970(m, e, l3)
	k = aa
	goto c
p:
	ac = Fn29684(m, N, O)
	if ac == 0 {
		g = 0
		goto d
	}
	ad = Fn38970(m, c, M)
	g = ad
	goto d
q:
	P = M
	goto r
s:
	Q = L
	goto t
u:
	af = Fn29684(m, S, T)
	if af == 0 {
		s = 0
		goto e
	}
	ag = Fn38970(m, h, a+8)
	s = ag
	goto e
}
func Fn38995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, d, B, C, D, E, k, b, F, g, V, l, W, X, Y, Z i
	var aa, n, G, H, e, J, ab, o, ac, ad, ae, af, ag, K, L, q i
	var h, r, s, t, N, O, w, c, P, j, ah, x, ai, aj, ak, al i
	var am, y, Q, R, f, S, z, an, A, ao, ap, aq, ar, as, T i
	U = m.G0
	d = U - 176
	m.G0 = d
	B = base.I32_div_s(l3-l0, i(168))
	if l2 < 2 {
		goto a
	}
	C = i(u(l2+-2) >> 1)
	if C < B {
		goto a
	}
	D = 1
	E = B << (uint(D) % 32)
	k = E | D
	b = l0 + k*168
	F = E + 2
	if l2 <= F {
		e = b
		J = k
		goto b
	}
	g = b + 168
	V = m.G0
	l = V - 16
	m.G0 = l
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 4)))
	if W != X {
		goto c
	}
	Y = Fn38990(m, l+15, b, g)
	a = m.M
	n = Y
d:
	m.G0 = l + 16
	if n != 0 {
		goto e
	}
	G = b
f:
	if n != 0 {
		goto g
	}
	H = k
h:
	e = G
	J = H
b:
	ab = m.G0
	o = ab - 16
	m.G0 = o
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	if ac != ad {
		goto i
	}
	ae = Fn38990(m, o+15, e, l3)
	a = m.M
	K = ae
j:
	m.G0 = o + 16
	if K != 0 {
		goto a
	}
	base.MemoryCopy(m, d+8, l3, i(168))
	q = l3
	r = e
	t = J
	L = q
	h = r
	s = t
k:
	base.MemoryCopy(m, L, h, i(164))
	if C < s {
		goto l
	}
	N = 1
	O = s << (uint(N) % 32)
	w = O | N
	c = l0 + w*168
	P = O + 2
	if l2 <= P {
		f = c
		S = w
		goto m
	}
	j = c + 168
	ah = m.G0
	x = ah - 16
	m.G0 = x
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 104, 4)))
	if ai != aj {
		goto n
	}
	ak = Fn38990(m, x+15, c, j)
	a = m.M
	y = ak
o:
	m.G0 = x + 16
	if y != 0 {
		goto p
	}
	Q = c
q:
	if y != 0 {
		goto r
	}
	R = w
s:
	f = Q
	S = R
m:
	z = d + 8
	an = m.G0
	A = an - 16
	m.G0 = A
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 104, 4)))
	if ao != ap {
		goto t
	}
	aq = Fn38990(m, A+15, f, z)
	a = m.M
	T = aq
u:
	m.G0 = A + 16
	if T == 0 {
		q = h
		r = f
		t = S
		L = q
		h = r
		s = t
		goto k
	}
l:
	base.MemoryCopy(m, h, d+8, i(164))
a:
	m.G0 = d + 176
	return
c:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 160, 4)))
	n = base.B2i32(Z < aa)
	goto d
e:
	G = g
	goto f
g:
	H = F
	goto h
i:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 160, 4)))
	K = base.B2i32(af < ag)
	goto j
n:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 160, 4)))
	y = base.B2i32(al < am)
	goto o
p:
	Q = j
	goto q
r:
	R = P
	goto s
t:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 160, 4)))
	T = base.B2i32(ar < as)
	goto u
}
func Fn39009(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var o, d, c, f, g, e, j, q, k, r, h, a, l, n, s i
	o = m.G0
	d = o - 160
	m.G0 = d
	if l0 == l1 {
		goto b
	}
	c = l0
	f = l0 + -64
d:
	g = c + 168
	if g == l1 {
		goto b
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 272, 4)))
	j = *I(p.Add(b, v(u(c))+104))
	if j <= e {
		goto e
	}
	q = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 276, 4)))
	h = q
f:
	base.MemoryCopy(m, d+56, g, i(104))
	base.MemoryCopy(m, d, c+280, i(56))
	a = f
g:
	l = a + 64
	base.MemoryCopy(m, a+232, l, i(164))
	n = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	if e < n {
		goto h
	}
	if e != n {
		goto c
	}
	s = *I(p.Add(b, base.MemoryEA(m, v(u(a+4)), 0, 4)))
	if s <= h {
		goto c
	}
h:
	a = a + -168
	goto g
b:
	m.G0 = d + 160
	return
a:
	c = g
	f = f + 168
	goto d
e:
	if e != j {
		goto a
	}
	k = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 276, 4)))
	r = *I(p.Add(b, v(u(c))+108))
	if r <= k {
		goto a
	}
	h = k
	goto f
i:
	base.MemoryCopy(m, l, d+56, i(104))
	*I(p.Add(b, base.MemoryEA(m, v(u(a+172)), 0, 4))) = h
	*I(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 4))) = e
	base.MemoryCopy(m, a+176, d, i(52))
	goto a
c:
	goto i
}
func Fn39035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var U, a, t, v, w, x, j, b, y, z, A, B, V, W, X, d i
	var C, D, e, E, F, G, H, Y, Z, aa, k, I, l, f, n, o i
	var q, J, K, r, c, L, M, N, O, ab, ac, ad, g, P, Q, h i
	var R, S, T, ae, af, ag, s i
	U = m.G0
	a = U - 176
	m.G0 = a
	t = base.I32_div_s(l3-l0, i(168))
	if l2 < 2 {
		goto a
	}
	v = i(u(l2+-2) >> 1)
	if v < t {
		goto a
	}
	w = 1
	x = t << (uint(w) % 32)
	j = x | w
	b = l0 + j*168
	y = x + 2
	if l2 <= y {
		e = b
		E = j
		goto f
	}
	z = b + 168
	A = b + 100
	B = b + 268
	V = Fn29683(m, A, B)
	if V == 0 {
		goto g
	}
	d = 1
b:
	if d != 0 {
		goto h
	}
	C = b
i:
	if d != 0 {
		goto j
	}
	D = j
k:
	e = C
	E = D
f:
	F = 100
	G = e + F
	H = l3 + F
	Y = Fn29683(m, G, H)
	if Y == 0 {
		goto l
	}
	k = 1
c:
	if k != 0 {
		goto a
	}
	base.MemoryCopy(m, a+8, l3, i(168))
	l = l3
	n = e
	q = E
	I = l
	f = n
	o = q
m:
	base.MemoryCopy(m, I, f, i(164))
	if v < o {
		goto n
	}
	J = 1
	K = o << (uint(J) % 32)
	r = K | J
	c = l0 + r*168
	L = K + 2
	if l2 <= L {
		h = c
		R = r
		goto o
	}
	M = c + 168
	N = c + 100
	O = c + 268
	ab = Fn29683(m, N, O)
	if ab == 0 {
		goto p
	}
	g = 1
d:
	if g != 0 {
		goto q
	}
	P = c
r:
	if g != 0 {
		goto s
	}
	Q = r
t:
	h = P
	R = Q
o:
	S = h + 100
	T = a + 108
	ae = Fn29683(m, S, T)
	if ae == 0 {
		goto u
	}
	s = 1
e:
	if s == 0 {
		l = f
		n = h
		q = R
		I = l
		f = n
		o = q
		goto m
	}
n:
	base.MemoryCopy(m, f, a+8, i(164))
a:
	m.G0 = a + 176
	return
g:
	W = Fn29684(m, A, B)
	if W == 0 {
		d = 0
		goto b
	}
	X = Fn39032(m, b, z)
	d = X
	goto b
h:
	C = z
	goto i
j:
	D = y
	goto k
l:
	Z = Fn29684(m, G, H)
	if Z == 0 {
		k = 0
		goto c
	}
	aa = Fn39032(m, e, l3)
	k = aa
	goto c
p:
	ac = Fn29684(m, N, O)
	if ac == 0 {
		g = 0
		goto d
	}
	ad = Fn39032(m, c, M)
	g = ad
	goto d
q:
	P = M
	goto r
s:
	Q = L
	goto t
u:
	af = Fn29684(m, S, T)
	if af == 0 {
		s = 0
		goto e
	}
	ag = Fn39032(m, h, a+8)
	s = ag
	goto e
}
func Fn39278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, c, w, f, x, y, z, A, C, D, E, F, d, G, H, g i
	var n, e, l, J, K, L, N, O, P, Q, R, o, h, S, q, k i
	var r, s, T i
	var U j
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = w
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if f == x {
		goto b
	}
	y = Fn39533(m, l3, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = f + 20
		goto e
	}
b:
	m.G0 = c + 16
	return
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(F)
	d = Fn13838(m, c+4, D, c+3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = l0
f:
	if g != l1 {
		goto g
	}
	n = 0
	e = n
	l = n
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(J) <= u(e) {
		goto c
	}
	K = *I(p.Add(a, u(d)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(L)>>(uint(e)%32))&1 != 0 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	O = Fn39533(m, l3, N+l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto j
	}
	if O == 0 {
		goto c
	}
i:
	e = e + 1
	l = l + 20
	goto h
a:
	return
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+40)), 0, 4)))
	s = H + i(u(r)>>3)&536870908
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, u(s))) = i(j(i(1)<<(uint(r)%32)) | j(T))
	g = g + 160
	goto f
c:
	S = m.G0
	q = 16
	k = S - q
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = d
	Fn29780(m, k+12)
	a = m.M
	m.G0 = k + q
	goto b
j:
	Q = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = m.G0
	o = 16
	h = R - o
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	Fn29780(m, h+12)
	a = m.M
	m.G0 = h + o
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn39304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, c, w, f, x, y, z, A, C, D, E, F, d, G, H, g i
	var n, e, l, J, K, L, N, O, P, Q, R, o, h, S, q, k i
	var r, s, T i
	var U j
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = w
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if f == x {
		goto b
	}
	y = Fn39509(m, l3, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = f + 20
		goto e
	}
b:
	m.G0 = c + 16
	return
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(F)
	d = Fn13838(m, c+4, D, c+3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = l0
f:
	if g != l1 {
		goto g
	}
	n = 0
	e = n
	l = n
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(J) <= u(e) {
		goto c
	}
	K = *I(p.Add(a, u(d)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(L)>>(uint(e)%32))&1 != 0 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	O = Fn39509(m, l3, N+l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto j
	}
	if O == 0 {
		goto c
	}
i:
	e = e + 1
	l = l + 20
	goto h
a:
	return
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+104)), 0, 4)))
	s = H + i(u(r)>>3)&536870908
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, u(s))) = i(j(i(1)<<(uint(r)%32)) | j(T))
	g = g + 160
	goto f
c:
	S = m.G0
	q = 16
	k = S - q
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = d
	Fn29780(m, k+12)
	a = m.M
	m.G0 = k + q
	goto b
j:
	Q = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = m.G0
	o = 16
	h = R - o
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	Fn29780(m, h+12)
	a = m.M
	m.G0 = h + o
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn39327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, c, w, f, x, y, z, A, C, D, E, F, d, G, H, g i
	var n, e, l, J, K, L, N, O, P, Q, R, o, h, S, q, k i
	var r, s, T i
	var U j
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = w
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if f == x {
		goto b
	}
	y = Fn39401(m, l3, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = f + 20
		goto e
	}
b:
	m.G0 = c + 16
	return
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(F)
	d = Fn13838(m, c+4, D, c+3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = l0
f:
	if g != l1 {
		goto g
	}
	n = 0
	e = n
	l = n
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(J) <= u(e) {
		goto c
	}
	K = *I(p.Add(a, u(d)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(L)>>(uint(e)%32))&1 != 0 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	O = Fn39401(m, l3, N+l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto j
	}
	if O == 0 {
		goto c
	}
i:
	e = e + 1
	l = l + 20
	goto h
a:
	return
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+40)), 0, 4)))
	s = H + i(u(r)>>3)&536870908
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, u(s))) = i(j(i(1)<<(uint(r)%32)) | j(T))
	g = g + 160
	goto f
c:
	S = m.G0
	q = 16
	k = S - q
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = d
	Fn29780(m, k+12)
	a = m.M
	m.G0 = k + q
	goto b
j:
	Q = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = m.G0
	o = 16
	h = R - o
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	Fn29780(m, h+12)
	a = m.M
	m.G0 = h + o
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn39349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, c, w, f, x, y, z, A, C, D, E, F, d, G, H, g i
	var n, e, l, J, K, L, N, O, P, Q, R, o, h, S, q, k i
	var r, s, T i
	var U j
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = w
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if f == x {
		goto b
	}
	y = Fn39377(m, l3, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = f + 20
		goto e
	}
b:
	m.G0 = c + 16
	return
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(F)
	d = Fn13838(m, c+4, D, c+3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = l0
f:
	if g != l1 {
		goto g
	}
	n = 0
	e = n
	l = n
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(J) <= u(e) {
		goto c
	}
	K = *I(p.Add(a, u(d)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(L)>>(uint(e)%32))&1 != 0 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	O = Fn39377(m, l3, N+l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto j
	}
	if O == 0 {
		goto c
	}
i:
	e = e + 1
	l = l + 20
	goto h
a:
	return
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+104)), 0, 4)))
	s = H + i(u(r)>>3)&536870908
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, u(s))) = i(j(i(1)<<(uint(r)%32)) | j(T))
	g = g + 160
	goto f
c:
	S = m.G0
	q = 16
	k = S - q
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = d
	Fn29780(m, k+12)
	a = m.M
	m.G0 = k + q
	goto b
j:
	Q = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = m.G0
	o = 16
	h = R - o
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	Fn29780(m, h+12)
	a = m.M
	m.G0 = h + o
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn39453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, c, w, f, x, y, z, A, C, D, E, F, d, G, H, g i
	var n, e, l, J, K, L, N, O, P, Q, R, o, h, S, q, k i
	var r, s, T i
	var U j
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = w
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if f == x {
		goto b
	}
	y = Fn39454(m, l3, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = f + 20
		goto e
	}
b:
	m.G0 = c + 16
	return
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(F)
	d = Fn13838(m, c+4, D, c+3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = l0
f:
	if g != l1 {
		goto g
	}
	n = 0
	e = n
	l = n
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(J) <= u(e) {
		goto c
	}
	K = *I(p.Add(a, u(d)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(L)>>(uint(e)%32))&1 != 0 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	O = Fn39454(m, l3, N+l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto j
	}
	if O == 0 {
		goto c
	}
i:
	e = e + 1
	l = l + 20
	goto h
a:
	return
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+40)), 0, 4)))
	s = H + i(u(r)>>3)&536870908
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, u(s))) = i(j(i(1)<<(uint(r)%32)) | j(T))
	g = g + 160
	goto f
c:
	S = m.G0
	q = 16
	k = S - q
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = d
	Fn29780(m, k+12)
	a = m.M
	m.G0 = k + q
	goto b
j:
	Q = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = m.G0
	o = 16
	h = R - o
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	Fn29780(m, h+12)
	a = m.M
	m.G0 = h + o
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn39585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, c, w, f, x, y, z, A, C, D, E, F, d, G, H, g i
	var n, e, l, J, K, L, N, O, P, Q, R, o, h, S, q, k i
	var r, s, T i
	var U j
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = w
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if f == x {
		goto b
	}
	y = Fn39586(m, l3, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = f + 20
		goto e
	}
b:
	m.G0 = c + 16
	return
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(F)
	d = Fn13838(m, c+4, D, c+3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = l0
f:
	if g != l1 {
		goto g
	}
	n = 0
	e = n
	l = n
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(J) <= u(e) {
		goto c
	}
	K = *I(p.Add(a, u(d)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(L)>>(uint(e)%32))&1 != 0 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	O = Fn39586(m, l3, N+l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto j
	}
	if O == 0 {
		goto c
	}
i:
	e = e + 1
	l = l + 20
	goto h
a:
	return
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+40)), 0, 4)))
	s = H + i(u(r)>>3)&536870908
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, u(s))) = i(j(i(1)<<(uint(r)%32)) | j(T))
	g = g + 160
	goto f
c:
	S = m.G0
	q = 16
	k = S - q
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = d
	Fn29780(m, k+12)
	a = m.M
	m.G0 = k + q
	goto b
j:
	Q = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = m.G0
	o = 16
	h = R - o
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	Fn29780(m, h+12)
	a = m.M
	m.G0 = h + o
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn40490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var T, b, t, U, w, V, x, W, h, X, f, j, Y, k, y, Z i
	var z, A, aa, C, c, E, F, G, ab, ac, g, l, ad, H, ae, af i
	var n, K, ag, L, e, N, O, P, ah, Q, o, ai, q, aj, R, ak i
	var al, am, r, an, S, ao, ap i
	var aq, ar, as, at, au, av, aw, ax, ay, az, s, aA d
	_, _, _, _, _ = W, Y, ad, al, ap
	T = m.G0
	b = T - 80
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = 0
	t = b + 16
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = U
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = w
	V = *I(p.Add(a, u(l1)))
	if w == V {
		goto e
	}
	x = 8
	W = Fn40497(m, l4+x, l1+x)
	a = m.M
e:
	h = l4 + 8
	X = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	f = *I(p.Add(a, u(h)))
	j = *I(p.Add(a, v(u(h))+8))
	Y = base.B2i32(f == j)
	if f == j {
		goto f
	}
	k = f
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = k
	if f == j {
		goto h
	}
	y = l4 + 12
i:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if Z&1 != 0 {
		goto j
	}
	z = 24
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = k + z
	A = b + 16
	aa = m.G0
	C = 48
	c = aa - C
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aq
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = ar
	F = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = F
	*I(p.Add(a, u(c))) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	as = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = as
	at = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = at
	au = Fn37541(m, l3, l0, c, c+24)
	a = m.M
	m.G0 = c + C
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = au
	Fn40494(m, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.MemoryCopy(m, b+16, l1, i(56))
l:
	ac = Fn40496(m, b+16, l2)
	a = m.M
	if ac^1 == 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(b))+24))
	l = *I(p.Add(a, v(u(b))+32))
	ad = base.B2i32(g == l)
	if g == l {
		goto m
	}
	H = b + 28
n:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	af = *I(p.Add(a, v(u(b))+64))
	if g == l {
		goto o
	}
	n = g
p:
	*I(p.Add(a, u(b))) = n
	if ae&1 != 0 {
		goto q
	}
	K = 24
r:
	*I(p.Add(a, v(u(b))+4)) = n + K
	ag = m.G0
	L = 48
	e = ag - L
	m.G0 = e
	N = *I(p.Add(a, u(b)))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = av
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = aw
	O = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = O
	*I(p.Add(a, u(e))) = O
	P = *I(p.Add(a, v(u(b))+4))
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = ax
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = ay
	az = Fn37541(m, l3, l0, e, e+24)
	a = m.M
	m.G0 = e + L
	*D(p.Add(a, v(u(b))+8)) = az
	ah = m.G0
	Q = 16
	o = ah - Q
	m.G0 = o
	ai = Fn29441(m, b+8, b+72, o+15)
	a = m.M
	m.G0 = o + Q
	s = *D(p.Add(a, v(u(b))+8))
	if ai != 0 {
		goto c
	}
	aA = *D(p.Add(a, u(l5)))
	if base.F64_lt(s, aA) == 0 {
		goto d
	}
	*D(p.Add(a, u(l5))) = s
	q = b + 16
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, u(l4))) = aj
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	*I(p.Add(a, v(u(l4))+4)) = R
	ak = *I(p.Add(a, u(q)))
	if R == ak {
		goto d
	}
	al = Fn40497(m, l4+8, b+24)
	a = m.M
d:
	Fn40494(m, b+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto l
f:
	k = X
	goto g
h:
	y = l4 + 52
	goto i
j:
	z = 0
	goto k
a:
	return
b:
	m.G0 = b + 80
	return
c:
	*D(p.Add(a, u(l5))) = s
	r = b + 16
	an = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(l4))) = an
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	*I(p.Add(a, v(u(l4))+4)) = S
	ao = *I(p.Add(a, u(r)))
	if S == ao {
		goto s
	}
	ap = Fn40497(m, l4+8, b+24)
	a = m.M
s:
	goto b
m:
	H = b + 68
	goto n
o:
	n = af
	goto p
q:
	K = 0
	goto r
	goto c
}
func Fn40743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var T, b, t, U, w, V, x, W, h, X, f, j, Y, k, y, Z i
	var z, A, aa, C, c, E, F, G, ab, ac, g, l, ad, H, ae, af i
	var n, K, ag, L, e, N, O, P, ah, Q, o, ai, q, aj, R, ak i
	var al, am, r, an, S, ao, ap i
	var aq, ar, as, at, au, av, aw, ax, ay, az, s, aA d
	_, _, _, _, _ = W, Y, ad, al, ap
	T = m.G0
	b = T - 80
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = 0
	t = b + 16
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = U
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = w
	V = *I(p.Add(a, u(l1)))
	if w == V {
		goto e
	}
	x = 8
	W = Fn40750(m, l4+x, l1+x)
	a = m.M
e:
	h = l4 + 8
	X = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	f = *I(p.Add(a, u(h)))
	j = *I(p.Add(a, v(u(h))+8))
	Y = base.B2i32(f == j)
	if f == j {
		goto f
	}
	k = f
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = k
	if f == j {
		goto h
	}
	y = l4 + 12
i:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if Z&1 != 0 {
		goto j
	}
	z = 24
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = k + z
	A = b + 16
	aa = m.G0
	C = 48
	c = aa - C
	m.G0 = c
	E = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = E
	*I(p.Add(a, u(c))) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	*D(p.Add(a, v(u(c))+8)) = aq
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = ar
	G = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	as = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = as
	at = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = at
	au = Fn40730(m, l3, l0, c, c+24)
	a = m.M
	m.G0 = c + C
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = au
	Fn40747(m, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.MemoryCopy(m, b+16, l1, i(56))
l:
	ac = Fn40749(m, b+16, l2)
	a = m.M
	if ac^1 == 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(b))+24))
	l = *I(p.Add(a, v(u(b))+32))
	ad = base.B2i32(g == l)
	if g == l {
		goto m
	}
	H = b + 28
n:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	af = *I(p.Add(a, v(u(b))+64))
	if g == l {
		goto o
	}
	n = g
p:
	*I(p.Add(a, u(b))) = n
	if ae&1 != 0 {
		goto q
	}
	K = 24
r:
	*I(p.Add(a, v(u(b))+4)) = n + K
	ag = m.G0
	L = 48
	e = ag - L
	m.G0 = e
	N = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = N
	*I(p.Add(a, u(e))) = N
	O = *I(p.Add(a, u(b)))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
	*D(p.Add(a, v(u(e))+8)) = av
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 16, 8)))
	*D(p.Add(a, v(u(e))+16)) = aw
	P = *I(p.Add(a, v(u(b))+4))
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = ax
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = ay
	az = Fn40730(m, l3, l0, e, e+24)
	a = m.M
	m.G0 = e + L
	*D(p.Add(a, v(u(b))+8)) = az
	ah = m.G0
	Q = 16
	o = ah - Q
	m.G0 = o
	ai = Fn29441(m, b+8, b+72, o+15)
	a = m.M
	m.G0 = o + Q
	s = *D(p.Add(a, v(u(b))+8))
	if ai != 0 {
		goto c
	}
	aA = *D(p.Add(a, u(l5)))
	if base.F64_lt(s, aA) == 0 {
		goto d
	}
	*D(p.Add(a, u(l5))) = s
	q = b + 16
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, u(l4))) = aj
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	*I(p.Add(a, v(u(l4))+4)) = R
	ak = *I(p.Add(a, u(q)))
	if R == ak {
		goto d
	}
	al = Fn40750(m, l4+8, b+24)
	a = m.M
d:
	Fn40747(m, b+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto l
f:
	k = X
	goto g
h:
	y = l4 + 52
	goto i
j:
	z = 0
	goto k
a:
	return
b:
	m.G0 = b + 80
	return
c:
	*D(p.Add(a, u(l5))) = s
	r = b + 16
	an = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(l4))) = an
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	*I(p.Add(a, v(u(l4))+4)) = S
	ao = *I(p.Add(a, u(r)))
	if S == ao {
		goto s
	}
	ap = Fn40750(m, l4+8, b+24)
	a = m.M
s:
	goto b
m:
	H = b + 68
	goto n
o:
	n = af
	goto p
q:
	K = 0
	goto r
	goto c
}
func Fn40802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var O, b, P, c, q, r, h, s, Q, R i
	var S, T, U, k, g, V, f, e, t, w, W, X, Y, x, y, z d
	var Z, aa, ab, A, B, ac, ad, ae, af, C, E, l, n, ag, F, ah d
	var ai, aj, G, ak, al, am, an, ao, o, H, I, K d
	var L, N j
	O = m.G0
	b = O - 80
	m.G0 = b
	P = m.G0
	c = P - 16
	m.G0 = c
	S = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_abs(S)
	L = 4609753056924675352
	*J(p.Add(a, u(c))) = L
	q = c + 8
	r = Fn29370(m, q, c)
	a = m.M
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, v(u(c))+8)) = base.F64_abs(T)
	*J(p.Add(a, u(c))) = L
	h = Fn29370(m, q, c)
	a = m.M
	if r == 0 {
		goto c
	}
	if h == 0 {
		goto c
	}
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = N
	U = *D(p.Add(a, u(l0)))
	f = U
	e = d(0)
b:
	if base.F64_ne(f, e) != 0 {
		goto f
	}
	t = *D(p.Add(a, u(l1)))
	w = *D(p.Add(a, u(l3)))
	if base.F64_gt(t, w) != 0 {
		A = w
		B = t
		goto d
	}
e:
	m.G0 = c + 16
	ac = *D(p.Add(a, u(l3)))
	ad = *D(p.Add(a, u(l2)))
	ae = *D(p.Add(a, u(l1)))
	af = *D(p.Add(a, u(l0)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = af
	*D(p.Add(a, v(u(b))+64)) = ae
	*D(p.Add(a, v(u(b))+16)) = ad
	*D(p.Add(a, v(u(b))+8)) = ac
	Fn29885(m, b+24, b+72, b+64, b+16, b+8, l4)
	a = m.M
	C = *D(p.Add(a, v(u(b))+40))
	E = *D(p.Add(a, v(u(b))+32))
	*D(p.Add(a, v(u(b))+24)) = E
	*D(p.Add(a, v(u(b))+72)) = C
	l = *D(p.Add(a, u(l1)))
	*D(p.Add(a, v(u(b))+64)) = l
	n = *D(p.Add(a, u(l3)))
	if base.F64_gt(l, n) == 0 {
		goto g
	}
	*D(p.Add(a, u(l1))) = n
	*D(p.Add(a, u(l3))) = l
	*D(p.Add(a, v(u(b))+64)) = n
	*D(p.Add(a, v(u(b))+24)) = C
	*D(p.Add(a, v(u(b))+72)) = E
g:
	Q = Fn29883(m, b+24, b+72)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto h
	}
	if Q == 0 {
		goto a
	}
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	F = *D(p.Add(a, u(l4)))
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8)))
	ai = Fn11989(m, ah)
	a = m.M
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	G = base.F64_sub(d(1), base.F64_div(base.F64_sub(F, ag), F))
	ak = Fn11980(m, base.F64_mul(ai, G))
	a = m.M
	al = Fn11986(m, ak)
	a = m.M
	am = Fn11987(m, aj)
	a = m.M
	an = Fn11978(m, base.F64_abs(base.F64_mul(al, am)))
	a = m.M
	ao = Fn11989(m, an)
	a = m.M
	o = Fn11980(m, base.F64_div(ao, G))
	a = m.M
	H = *D(p.Add(a, u(l1)))
	I = *D(p.Add(a, u(l3)))
	if base.F64_lt(base.F64_add(H, I), d(0)) == 0 {
		goto i
	}
	K = base.F64_neg(o)
	if base.F64_gt(H, K) == 0 {
		goto a
	}
	*D(p.Add(a, u(l1))) = K
a:
	m.G0 = b + 80
	return
c:
	s = r ^ 1
	if h|s == 0 {
		k = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = k
		f = k
		e = k
		goto b
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if h&s == 0 {
		V = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		f = g
		e = V
		goto b
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = g
	f = g
	e = g
	goto b
d:
	*D(p.Add(a, u(l1))) = A
	*D(p.Add(a, u(l3))) = B
	goto e
f:
	if base.F64_gt(f, e) == 0 {
		x = e
		goto j
	}
	*D(p.Add(a, u(l0))) = e
	*D(p.Add(a, u(l2))) = f
	W = *D(p.Add(a, u(l1)))
	X = *D(p.Add(a, u(l3)))
	*D(p.Add(a, u(l1))) = X
	*D(p.Add(a, u(l3))) = W
	Y = *D(p.Add(a, u(l2)))
	x = Y
j:
	y = *D(p.Add(a, u(l0)))
	if base.F64_gt(base.F64_abs(base.F64_sub(y, x)), d(3.141592653589793)) == 0 {
		goto e
	}
	z = base.F64_add(y, d(6.283185307179586))
	*D(p.Add(a, u(l0))) = z
	Z = *D(p.Add(a, u(l2)))
	*D(p.Add(a, u(l0))) = Z
	*D(p.Add(a, u(l2))) = z
	aa = *D(p.Add(a, u(l3)))
	ab = *D(p.Add(a, u(l1)))
	A = aa
	B = ab
	goto d
h:
	return
i:
	if base.F64_lt(I, o) == 0 {
		goto a
	}
	*D(p.Add(a, u(l3))) = o
	goto a
}
func Fn41243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, t, H, J, K, w, L, N, O, P, f, e, q, r, j, Q i
	var x, R, S, T, y, U, V, s, W, X, Y, g, k, b, z, A i
	var Z, aa, ab, C, ac, ad, E, ae, l, F, af, ag, n i
	var h, G, o d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	w = J + K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(u(w)>>2)&1073741820)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(L+w&15*248+N*104+40)), 88, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	f = base.I32_div_s(P-c, i(80))
	e = c
	q = f
f:
	r = 0
	if q == r {
		n = r
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4)))
	if j == 0 {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 4)))
	if Q == 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+8))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	y = S + T
	U = *I(p.Add(a, base.MemoryEA(m, v(u(R+i(u(y)>>2)&1073741820)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	s = U + y&15*248 + V*104 + 40
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	switch W + -2 {
	case 0, 2:
		goto g
	default:
	}
b:
	e = e + 80
	q = q + -1
	goto f
a:
	return n
h:
	if j < 1 {
		n = r
		goto a
	}
	g = c
	k = 0
	b = f
	h = d(0)
i:
	if f == k {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 4)))
	if j < z {
		goto d
	}
	if z != j {
		l = b
		o = h
		goto c
	}
	A = *I(p.Add(a, v(u(l0))+8))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	C = aa + ab
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(Z+i(u(C)>>2)&1073741820)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	E = ac + C&15*248 + ad*104 + 40
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 101, 1))))
	if ae != 0 {
		l = b
		o = h
		goto c
	}
	G = *D(p.Add(a, v(u(E))+48))
	if b == f {
		goto j
	}
	if base.F64_lt(G, h) == 0 {
		l = b
		o = h
		goto c
	}
j:
	l = k
	o = G
c:
	g = g + 80
	k = k + 1
	b = l
	h = o
	goto i
e:
	goto h
g:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 88, 4)))
	if O == X {
		goto e
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 92, 1))))
	if Y != 1 {
		goto e
	}
	goto b
d:
	if b == f {
		n = 0
		goto a
	}
	F = c + b*80
	af = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = af
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = ag
	n = 1
	goto a
}
func Fn41274(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, o, q, c, r, s, g, h, t, w, d, x, C, e, y, z i
	var f, k, A, B, l, n, D, E i
	var F, G, H, K, L, N j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(o) <= u(b) {
		goto c
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = F
	q = 8
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8))) = G
	n = b + 16
b:
	*I(p.Add(a, v(u(l0))+4)) = n
	return
d:
	Fn9770(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn41284(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = *I(p.Add(a, u(l0)))
	r = b - c
	s = r >> 4
	g = s + 1
	if 268435456 <= u(g) {
		goto e
	}
	h = o - c
	t = h >> 3
	if u(g) < u(t) {
		goto f
	}
	w = g
g:
	if u(h) < 2147483632 {
		goto h
	}
	d = 268435455
i:
	if 268435456 <= u(d) {
		goto d
	}
	x = Fn9012(m, d<<4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = x + r
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = H
	y = 8
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1+y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+y)), 0, 8))) = K
	z = e - s<<4
	f = 0
j:
	k = c + f
	if k == b {
		goto k
	}
	A = z + f
	L = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = L
	B = 8
	N = *J(p.Add(a, base.MemoryEA(m, v(u(k+B)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+B)), 0, 8))) = N
	f = f + 16
	goto j
f:
	w = t
	goto g
h:
	d = w
	goto i
a:
	return
k:
	*I(p.Add(a, u(l0))) = z
	l = e + 16
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l0))+8)) = x + d<<4
	if c == 0 {
		n = l
		goto b
	}
	Fn9018(m, c, h)
	a = m.M
	n = l
	goto b
}
func Fn41298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, t, H, J, K, w, L, N, O, P, f, e, q, r, j, Q i
	var x, R, S, T, y, U, V, s, W, X, Y, g, k, b, z, A i
	var Z, aa, ab, C, ac, ad, E, ae, l, F, af, ag, n i
	var h, G, o d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	w = J + K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(u(w)>>2)&1073741820)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(L+w&15*248+N*104+40)), 88, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	f = base.I32_div_s(P-c, i(80))
	e = c
	q = f
f:
	r = 0
	if q == r {
		n = r
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4)))
	if j == 0 {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 4)))
	if Q == 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+8))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	y = S + T
	U = *I(p.Add(a, base.MemoryEA(m, v(u(R+i(u(y)>>2)&1073741820)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	s = U + y&15*248 + V*104 + 40
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	switch W + -2 {
	case 0, 2:
		goto g
	default:
	}
b:
	e = e + 80
	q = q + -1
	goto f
a:
	return n
h:
	if j < 1 {
		n = r
		goto a
	}
	g = c
	k = 0
	b = f
	h = d(0)
i:
	if f == k {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 4)))
	if j < z {
		goto d
	}
	if z != j {
		l = b
		o = h
		goto c
	}
	A = *I(p.Add(a, v(u(l0))+8))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	C = aa + ab
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(Z+i(u(C)>>2)&1073741820)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	E = ac + C&15*248 + ad*104 + 40
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 101, 1))))
	if ae != 0 {
		l = b
		o = h
		goto c
	}
	G = *D(p.Add(a, v(u(E))+48))
	if b == f {
		goto j
	}
	if base.F64_lt(G, h) == 0 {
		l = b
		o = h
		goto c
	}
j:
	l = k
	o = G
c:
	g = g + 80
	k = k + 1
	b = l
	h = o
	goto i
e:
	goto h
g:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 88, 4)))
	if O == X {
		goto e
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 92, 1))))
	if Y != 1 {
		goto e
	}
	goto b
d:
	if b == f {
		n = 0
		goto a
	}
	F = c + b*80
	af = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = af
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = ag
	n = 1
	goto a
}
func Fn41342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, t, H, J, K, w, L, N, O, P, f, e, q, r, j, Q i
	var x, R, S, T, y, U, V, s, W, X, Y, g, k, b, z, A i
	var Z, aa, ab, C, ac, ad, E, ae, l, F, af, ag, n i
	var h, G, o d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	w = J + K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(u(w)>>2)&1073741820)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(L+w&15*248+N*104+40)), 88, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	f = base.I32_div_s(P-c, i(80))
	e = c
	q = f
f:
	r = 0
	if q == r {
		n = r
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4)))
	if j == 0 {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 4)))
	if Q == 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+8))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	y = S + T
	U = *I(p.Add(a, base.MemoryEA(m, v(u(R+i(u(y)>>2)&1073741820)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	s = U + y&15*248 + V*104 + 40
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	switch W + -2 {
	case 0, 2:
		goto g
	default:
	}
b:
	e = e + 80
	q = q + -1
	goto f
a:
	return n
h:
	if j < 1 {
		n = r
		goto a
	}
	g = c
	k = 0
	b = f
	h = d(0)
i:
	if f == k {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 4)))
	if j < z {
		goto d
	}
	if z != j {
		l = b
		o = h
		goto c
	}
	A = *I(p.Add(a, v(u(l0))+8))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	C = aa + ab
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(Z+i(u(C)>>2)&1073741820)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	E = ac + C&15*248 + ad*104 + 40
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 101, 1))))
	if ae != 0 {
		l = b
		o = h
		goto c
	}
	G = *D(p.Add(a, v(u(E))+48))
	if b == f {
		goto j
	}
	if base.F64_lt(G, h) == 0 {
		l = b
		o = h
		goto c
	}
j:
	l = k
	o = G
c:
	g = g + 80
	k = k + 1
	b = l
	h = o
	goto i
e:
	goto h
g:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 88, 4)))
	if O == X {
		goto e
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 92, 1))))
	if Y != 1 {
		goto e
	}
	goto b
d:
	if b == f {
		n = 0
		goto a
	}
	F = c + b*80
	af = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = af
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = ag
	n = 1
	goto a
}
func Fn41450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, t, H, J, K, w, L, N, O, P, f, e, q, r, j, Q i
	var x, R, S, T, y, U, V, s, W, X, Y, g, k, b, z, A i
	var Z, aa, ab, C, ac, ad, E, ae, l, F, af, ag, n i
	var h, G, o d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	w = J + K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(u(w)>>2)&1073741820)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(L+w&15*248+N*104+40)), 88, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	f = base.I32_div_s(P-c, i(80))
	e = c
	q = f
f:
	r = 0
	if q == r {
		n = r
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4)))
	if j == 0 {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 4)))
	if Q == 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+8))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	y = S + T
	U = *I(p.Add(a, base.MemoryEA(m, v(u(R+i(u(y)>>2)&1073741820)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	s = U + y&15*248 + V*104 + 40
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	switch W + -2 {
	case 0, 2:
		goto g
	default:
	}
b:
	e = e + 80
	q = q + -1
	goto f
a:
	return n
h:
	if j < 1 {
		n = r
		goto a
	}
	g = c
	k = 0
	b = f
	h = d(0)
i:
	if f == k {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 4)))
	if j < z {
		goto d
	}
	if z != j {
		l = b
		o = h
		goto c
	}
	A = *I(p.Add(a, v(u(l0))+8))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	C = aa + ab
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(Z+i(u(C)>>2)&1073741820)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	E = ac + C&15*248 + ad*104 + 40
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 101, 1))))
	if ae != 0 {
		l = b
		o = h
		goto c
	}
	G = *D(p.Add(a, v(u(E))+48))
	if b == f {
		goto j
	}
	if base.F64_lt(G, h) == 0 {
		l = b
		o = h
		goto c
	}
j:
	l = k
	o = G
c:
	g = g + 80
	k = k + 1
	b = l
	h = o
	goto i
e:
	goto h
g:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 88, 4)))
	if O == X {
		goto e
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 92, 1))))
	if Y != 1 {
		goto e
	}
	goto b
d:
	if b == f {
		n = 0
		goto a
	}
	F = c + b*80
	af = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = af
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = ag
	n = 1
	goto a
}
func Fn41481(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, o, q, c, r, s, g, h, t, w, d, x, C, e, y, z i
	var f, k, A, B, l, n, D, E i
	var F, G, H, K, L, N j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(o) <= u(b) {
		goto c
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = F
	q = 8
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8))) = G
	n = b + 16
b:
	*I(p.Add(a, v(u(l0))+4)) = n
	return
d:
	Fn9770(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn41492(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = *I(p.Add(a, u(l0)))
	r = b - c
	s = r >> 4
	g = s + 1
	if 268435456 <= u(g) {
		goto e
	}
	h = o - c
	t = h >> 3
	if u(g) < u(t) {
		goto f
	}
	w = g
g:
	if u(h) < 2147483632 {
		goto h
	}
	d = 268435455
i:
	if 268435456 <= u(d) {
		goto d
	}
	x = Fn9012(m, d<<4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = x + r
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = H
	y = 8
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1+y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+y)), 0, 8))) = K
	z = e - s<<4
	f = 0
j:
	k = c + f
	if k == b {
		goto k
	}
	A = z + f
	L = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = L
	B = 8
	N = *J(p.Add(a, base.MemoryEA(m, v(u(k+B)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+B)), 0, 8))) = N
	f = f + 16
	goto j
f:
	w = t
	goto g
h:
	d = w
	goto i
a:
	return
k:
	*I(p.Add(a, u(l0))) = z
	l = e + 16
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l0))+8)) = x + d<<4
	if c == 0 {
		n = l
		goto b
	}
	Fn9018(m, c, h)
	a = m.M
	n = l
	goto b
}
func Fn41512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, t, H, J, K, w, L, N, O, P, f, e, q, r, j, Q i
	var x, R, S, T, y, U, V, s, W, X, Y, g, k, b, z, A i
	var Z, aa, ab, C, ac, ad, E, ae, l, F, af, ag, n i
	var h, G, o d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	w = J + K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(u(w)>>2)&1073741820)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(L+w&15*248+N*104+40)), 88, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	f = base.I32_div_s(P-c, i(80))
	e = c
	q = f
f:
	r = 0
	if q == r {
		n = r
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4)))
	if j == 0 {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 4)))
	if Q == 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+8))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	y = S + T
	U = *I(p.Add(a, base.MemoryEA(m, v(u(R+i(u(y)>>2)&1073741820)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	s = U + y&15*248 + V*104 + 40
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	switch W + -2 {
	case 0, 2:
		goto g
	default:
	}
b:
	e = e + 80
	q = q + -1
	goto f
a:
	return n
h:
	if j < 1 {
		n = r
		goto a
	}
	g = c
	k = 0
	b = f
	h = d(0)
i:
	if f == k {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 4)))
	if j < z {
		goto d
	}
	if z != j {
		l = b
		o = h
		goto c
	}
	A = *I(p.Add(a, v(u(l0))+8))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	C = aa + ab
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(Z+i(u(C)>>2)&1073741820)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	E = ac + C&15*248 + ad*104 + 40
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 101, 1))))
	if ae != 0 {
		l = b
		o = h
		goto c
	}
	G = *D(p.Add(a, v(u(E))+48))
	if b == f {
		goto j
	}
	if base.F64_lt(G, h) == 0 {
		l = b
		o = h
		goto c
	}
j:
	l = k
	o = G
c:
	g = g + 80
	k = k + 1
	b = l
	h = o
	goto i
e:
	goto h
g:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 88, 4)))
	if O == X {
		goto e
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 92, 1))))
	if Y != 1 {
		goto e
	}
	goto b
d:
	if b == f {
		n = 0
		goto a
	}
	F = c + b*80
	af = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = af
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = ag
	n = 1
	goto a
}
func Fn41557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, t, H, J, K, w, L, N, O, P, f, e, q, r, j, Q i
	var x, R, S, T, y, U, V, s, W, X, Y, g, k, b, z, A i
	var Z, aa, ab, C, ac, ad, E, ae, l, F, af, ag, n i
	var h, G, o d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	w = J + K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(H+i(u(w)>>2)&1073741820)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(L+w&15*248+N*104+40)), 88, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	f = base.I32_div_s(P-c, i(80))
	e = c
	q = f
f:
	r = 0
	if q == r {
		n = r
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4)))
	if j == 0 {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 4)))
	if Q == 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+8))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	y = S + T
	U = *I(p.Add(a, base.MemoryEA(m, v(u(R+i(u(y)>>2)&1073741820)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	s = U + y&15*248 + V*104 + 40
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	switch W + -2 {
	case 0, 2:
		goto g
	default:
	}
b:
	e = e + 80
	q = q + -1
	goto f
a:
	return n
h:
	if j < 1 {
		n = r
		goto a
	}
	g = c
	k = 0
	b = f
	h = d(0)
i:
	if f == k {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 4)))
	if j < z {
		goto d
	}
	if z != j {
		l = b
		o = h
		goto c
	}
	A = *I(p.Add(a, v(u(l0))+8))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	C = aa + ab
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(Z+i(u(C)>>2)&1073741820)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	E = ac + C&15*248 + ad*104 + 40
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 101, 1))))
	if ae != 0 {
		l = b
		o = h
		goto c
	}
	G = *D(p.Add(a, v(u(E))+48))
	if b == f {
		goto j
	}
	if base.F64_lt(G, h) == 0 {
		l = b
		o = h
		goto c
	}
j:
	l = k
	o = G
c:
	g = g + 80
	k = k + 1
	b = l
	h = o
	goto i
e:
	goto h
g:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 88, 4)))
	if O == X {
		goto e
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 92, 1))))
	if Y != 1 {
		goto e
	}
	goto b
d:
	if b == f {
		n = 0
		goto a
	}
	F = c + b*80
	af = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = af
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = ag
	n = 1
	goto a
}
func Fn41831(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, d, f, g, h, k, l, n, b, o, q, r, s, t, w, x i
	var y, z, c, A, B, C, D, E, F, G, H, J, K, L, N, O i
	var P i
	var Q, R j
	_, _, _, _, _ = f, h, l, y, G
	e = m.G0
	d = e - 16
	m.G0 = d
	if l1 != 0 {
		goto c
	}
	f = Fn9646(m, l0, 9359917)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
c:
	if l1 < 1 {
		goto d
	}
	if l1 == 18 {
		goto e
	}
	if l1 == 68 {
		goto f
	}
	if l1 != 28 {
		goto g
	}
	h = Fn9646(m, l0, 80836)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	return
h:
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < N {
		goto i
	}
	O = *I(p.Add(a, u(b)))
	P = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, O, P&2147483647)
	a = m.M
i:
	goto b
j:
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < J {
		goto k
	}
	K = *I(p.Add(a, u(c)))
	L = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
k:
	goto b
e:
	G = Fn9646(m, l0, 499069)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
d:
	if u(l1) < 4294967238 {
		goto l
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u((l1^-1)<<2)), 10891936, 4)))
	y = Fn9646(m, l0, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	b = Fn9646(m, d+4, 212520)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn41844(m, l0, b, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto m
	}
	goto h
f:
	l = Fn9646(m, l0, 413310)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
m:
	r = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < s {
		goto n
	}
	t = *I(p.Add(a, u(b)))
	w = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, t, w&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto a
l:
	c = Fn9646(m, d+4, 212501)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn41844(m, l0, c, l1)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto j
	}
	C = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < D {
		goto o
	}
	E = *I(p.Add(a, u(c)))
	F = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn42188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, q, s, c, t, e, w, x, y, z, A, B, C, g, o i
	var E, F, G, H, k, K, L, N, O, P, Q, R, T i
	var h, U, l, n, V, W, X, Y, f, Z d
	var aa, ab, ac, ad j
	_, _, _ = O, P, R
	r = m.G0
	b = r - 32
	m.G0 = b
	q = Fn9012(m, 304)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	c = Fn41958(m, q, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10912792
	e = Fn9646(m, b+16, 114676)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	h = Fn41900(m, l1, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	C = m.G0
	g = C - 16
	m.G0 = g
	o = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(o) {
		goto f
	}
	if u(o) < 1044816030 {
		f = d(1)
		goto a
	}
	U = Fn11982(m, h, d(0))
	a = m.M
	f = U
a:
	m.G0 = g + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 8))) = f
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < F {
		goto g
	}
	G = *I(p.Add(a, u(e)))
	H = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
g:
	Z = *D(p.Add(a, v(u(c))+296))
	if base.F64_le(Z, d(0)) == 0 {
		goto h
	}
	k = Fn41819(m, b+16, -24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 403726925921
	*I(p.Add(a, v(u(b))+4)) = 566962
	*I(p.Add(a, u(b))) = 246684
	Fn41820(m, k, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*I(p.Add(a, u(c))) = 10912336
	*J(p.Add(a, v(u(c))+32)) = 0
	m.G0 = b + 32
	return c
c:
	T = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, q, 304)
	a = m.M
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
d:
	return 0
b:
	Q = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10893948
	R = Fn41872(m, c+8)
	a = m.M
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto c
e:
	y = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < z {
		goto j
	}
	A = *I(p.Add(a, u(e)))
	B = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, A, B&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto b
f:
	if !(u(o) < 2146435072) {
		f = base.F64_sub(h, h)
		goto a
	}
	E = Fn11984(m, h, g)
	a = m.M
	l = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	n = *D(p.Add(a, u(g)))
	switch E & 3 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	}
	V = Fn11982(m, n, l)
	a = m.M
	f = V
	goto a
m:
	Y = Fn11985(m, n, l, 1)
	a = m.M
	f = Y
	goto a
l:
	X = Fn11982(m, n, l)
	a = m.M
	f = base.F64_neg(X)
	goto a
k:
	W = Fn11985(m, n, l, 1)
	a = m.M
	f = base.F64_neg(W)
	goto a
i:
	N = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 10891920
	O = Fn8971(m, k+8)
	a = m.M
	P = Fn8959(m, k)
	a = m.M
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto b
}
func Fn43160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, c, w, f, x, y, z, A, C, D, E, F, d, G, H, g i
	var n, e, l, J, K, L, N, O, P, Q, R, o, h, S, q, k i
	var r, s, T i
	var U j
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = w
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if f == x {
		goto b
	}
	y = Fn43289(m, l3, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = f + 20
		goto e
	}
b:
	m.G0 = c + 16
	return
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(F)
	d = Fn13838(m, c+4, D, c+3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = l0
f:
	if g != l1 {
		goto g
	}
	n = 0
	e = n
	l = n
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(J) <= u(e) {
		goto c
	}
	K = *I(p.Add(a, u(d)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(L)>>(uint(e)%32))&1 != 0 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	O = Fn43289(m, l3, N+l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto j
	}
	if O == 0 {
		goto c
	}
i:
	e = e + 1
	l = l + 20
	goto h
a:
	return
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+40)), 0, 4)))
	s = H + i(u(r)>>3)&536870908
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, u(s))) = i(j(i(1)<<(uint(r)%32)) | j(T))
	g = g + 160
	goto f
c:
	S = m.G0
	q = 16
	k = S - q
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = d
	Fn29780(m, k+12)
	a = m.M
	m.G0 = k + q
	goto b
j:
	Q = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = m.G0
	o = 16
	h = R - o
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	Fn29780(m, h+12)
	a = m.M
	m.G0 = h + o
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn43161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, c, w, f, x, y, z, A, C, D, E, F, d, G, H, g i
	var n, e, l, J, K, L, N, O, P, Q, R, o, h, S, q, k i
	var r, s, T i
	var U j
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = w
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if f == x {
		goto b
	}
	y = Fn43282(m, l3, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = f + 20
		goto e
	}
b:
	m.G0 = c + 16
	return
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(F)
	d = Fn13838(m, c+4, D, c+3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = l0
f:
	if g != l1 {
		goto g
	}
	n = 0
	e = n
	l = n
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(J) <= u(e) {
		goto c
	}
	K = *I(p.Add(a, u(d)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(L)>>(uint(e)%32))&1 != 0 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	O = Fn43282(m, l3, N+l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto j
	}
	if O == 0 {
		goto c
	}
i:
	e = e + 1
	l = l + 20
	goto h
a:
	return
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+104)), 0, 4)))
	s = H + i(u(r)>>3)&536870908
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, u(s))) = i(j(i(1)<<(uint(r)%32)) | j(T))
	g = g + 160
	goto f
c:
	S = m.G0
	q = 16
	k = S - q
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = d
	Fn29780(m, k+12)
	a = m.M
	m.G0 = k + q
	goto b
j:
	Q = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = m.G0
	o = 16
	h = R - o
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	Fn29780(m, h+12)
	a = m.M
	m.G0 = h + o
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn43189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, c, w, f, x, y, z, A, C, D, E, F, d, G, H, g i
	var n, e, l, J, K, L, N, O, P, Q, R, o, h, S, q, k i
	var r, s, T i
	var U j
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = w
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if f == x {
		goto b
	}
	y = Fn43262(m, l3, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = f + 20
		goto e
	}
b:
	m.G0 = c + 16
	return
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(F)
	d = Fn13838(m, c+4, D, c+3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = l0
f:
	if g != l1 {
		goto g
	}
	n = 0
	e = n
	l = n
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(J) <= u(e) {
		goto c
	}
	K = *I(p.Add(a, u(d)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(L)>>(uint(e)%32))&1 != 0 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	O = Fn43262(m, l3, N+l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto j
	}
	if O == 0 {
		goto c
	}
i:
	e = e + 1
	l = l + 20
	goto h
a:
	return
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+40)), 0, 4)))
	s = H + i(u(r)>>3)&536870908
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, u(s))) = i(j(i(1)<<(uint(r)%32)) | j(T))
	g = g + 160
	goto f
c:
	S = m.G0
	q = 16
	k = S - q
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = d
	Fn29780(m, k+12)
	a = m.M
	m.G0 = k + q
	goto b
j:
	Q = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = m.G0
	o = 16
	h = R - o
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	Fn29780(m, h+12)
	a = m.M
	m.G0 = h + o
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn43190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, c, w, f, x, y, z, A, C, D, E, F, d, G, H, g i
	var n, e, l, J, K, L, N, O, P, Q, R, o, h, S, q, k i
	var r, s, T i
	var U j
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = w
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if f == x {
		goto b
	}
	y = Fn43255(m, l3, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = f + 20
		goto e
	}
b:
	m.G0 = c + 16
	return
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(F)
	d = Fn13838(m, c+4, D, c+3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = l0
f:
	if g != l1 {
		goto g
	}
	n = 0
	e = n
	l = n
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(J) <= u(e) {
		goto c
	}
	K = *I(p.Add(a, u(d)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(L)>>(uint(e)%32))&1 != 0 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	O = Fn43255(m, l3, N+l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto j
	}
	if O == 0 {
		goto c
	}
i:
	e = e + 1
	l = l + 20
	goto h
a:
	return
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+104)), 0, 4)))
	s = H + i(u(r)>>3)&536870908
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, u(s))) = i(j(i(1)<<(uint(r)%32)) | j(T))
	g = g + 160
	goto f
c:
	S = m.G0
	q = 16
	k = S - q
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = d
	Fn29780(m, k+12)
	a = m.M
	m.G0 = k + q
	goto b
j:
	Q = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = m.G0
	o = 16
	h = R - o
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	Fn29780(m, h+12)
	a = m.M
	m.G0 = h + o
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn43357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, c, w, f, x, y, z, A, C, D, E, F, d, G, H, g i
	var n, e, l, J, K, L, N, O, P, Q, R, o, h, S, q, k i
	var r, s, T i
	var U j
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = w
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if f == x {
		goto b
	}
	y = Fn43525(m, l3, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = f + 20
		goto e
	}
b:
	m.G0 = c + 16
	return
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(F)
	d = Fn13838(m, c+4, D, c+3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = l0
f:
	if g != l1 {
		goto g
	}
	n = 0
	e = n
	l = n
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(J) <= u(e) {
		goto c
	}
	K = *I(p.Add(a, u(d)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(L)>>(uint(e)%32))&1 != 0 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	O = Fn43525(m, l3, N+l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto j
	}
	if O == 0 {
		goto c
	}
i:
	e = e + 1
	l = l + 20
	goto h
a:
	return
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+40)), 0, 4)))
	s = H + i(u(r)>>3)&536870908
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, u(s))) = i(j(i(1)<<(uint(r)%32)) | j(T))
	g = g + 160
	goto f
c:
	S = m.G0
	q = 16
	k = S - q
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = d
	Fn29780(m, k+12)
	a = m.M
	m.G0 = k + q
	goto b
j:
	Q = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = m.G0
	o = 16
	h = R - o
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	Fn29780(m, h+12)
	a = m.M
	m.G0 = h + o
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn43358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, c, w, f, x, y, z, A, C, D, E, F, d, G, H, g i
	var n, e, l, J, K, L, N, O, P, Q, R, o, h, S, q, k i
	var r, s, T i
	var U j
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = w
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if f == x {
		goto b
	}
	y = Fn43515(m, l3, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = f + 20
		goto e
	}
b:
	m.G0 = c + 16
	return
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(F)
	d = Fn13838(m, c+4, D, c+3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = l0
f:
	if g != l1 {
		goto g
	}
	n = 0
	e = n
	l = n
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(J) <= u(e) {
		goto c
	}
	K = *I(p.Add(a, u(d)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(L)>>(uint(e)%32))&1 != 0 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	O = Fn43515(m, l3, N+l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto j
	}
	if O == 0 {
		goto c
	}
i:
	e = e + 1
	l = l + 20
	goto h
a:
	return
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+104)), 0, 4)))
	s = H + i(u(r)>>3)&536870908
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, u(s))) = i(j(i(1)<<(uint(r)%32)) | j(T))
	g = g + 160
	goto f
c:
	S = m.G0
	q = 16
	k = S - q
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = d
	Fn29780(m, k+12)
	a = m.M
	m.G0 = k + q
	goto b
j:
	Q = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = m.G0
	o = 16
	h = R - o
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	Fn29780(m, h+12)
	a = m.M
	m.G0 = h + o
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn43435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, c, w, f, x, y, z, A, C, D, E, F, d, G, H, g i
	var n, e, l, J, K, L, N, O, P, Q, R, o, h, S, q, k i
	var r, s, T i
	var U j
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = w
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if f == x {
		goto b
	}
	y = Fn43498(m, l3, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = f + 20
		goto e
	}
b:
	m.G0 = c + 16
	return
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(F)
	d = Fn13838(m, c+4, D, c+3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = l0
f:
	if g != l1 {
		goto g
	}
	n = 0
	e = n
	l = n
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(J) <= u(e) {
		goto c
	}
	K = *I(p.Add(a, u(d)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(L)>>(uint(e)%32))&1 != 0 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	O = Fn43498(m, l3, N+l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto j
	}
	if O == 0 {
		goto c
	}
i:
	e = e + 1
	l = l + 20
	goto h
a:
	return
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+40)), 0, 4)))
	s = H + i(u(r)>>3)&536870908
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, u(s))) = i(j(i(1)<<(uint(r)%32)) | j(T))
	g = g + 160
	goto f
c:
	S = m.G0
	q = 16
	k = S - q
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = d
	Fn29780(m, k+12)
	a = m.M
	m.G0 = k + q
	goto b
j:
	Q = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = m.G0
	o = 16
	h = R - o
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	Fn29780(m, h+12)
	a = m.M
	m.G0 = h + o
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn43436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, c, w, f, x, y, z, A, C, D, E, F, d, G, H, g i
	var n, e, l, J, K, L, N, O, P, Q, R, o, h, S, q, k i
	var r, s, T i
	var U j
	t = m.G0
	c = t - 16
	m.G0 = c
	if l0 != l1 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = w
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if f == x {
		goto b
	}
	y = Fn43488(m, l3, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		f = f + 20
		goto e
	}
b:
	m.G0 = c + 16
	return
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(F)
	d = Fn13838(m, c+4, D, c+3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = l0
f:
	if g != l1 {
		goto g
	}
	n = 0
	e = n
	l = n
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(J) <= u(e) {
		goto c
	}
	K = *I(p.Add(a, u(d)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(L)>>(uint(e)%32))&1 != 0 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	O = Fn43488(m, l3, N+l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto j
	}
	if O == 0 {
		goto c
	}
i:
	e = e + 1
	l = l + 20
	goto h
a:
	return
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+104)), 0, 4)))
	s = H + i(u(r)>>3)&536870908
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, u(s))) = i(j(i(1)<<(uint(r)%32)) | j(T))
	g = g + 160
	goto f
c:
	S = m.G0
	q = 16
	k = S - q
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = d
	Fn29780(m, k+12)
	a = m.M
	m.G0 = k + q
	goto b
j:
	Q = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = m.G0
	o = 16
	h = R - o
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	Fn29780(m, h+12)
	a = m.M
	m.G0 = h + o
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
}
func Fn43886(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, k, l, n, c, o, q, r, s, d, t, w, x, y i
	var e, z, A, B, C, f, D, E, F i
	var G j
	_ = h
	g = m.G0
	b = g - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 10998336
	*I(p.Add(a, v(u(b))+24)) = 18151
	*I(p.Add(a, v(u(b))+16)) = l1
	*I(p.Add(a, v(u(b))+12)) = 10998280
	*I(p.Add(a, v(u(b))+8)) = 18152
	*I(p.Add(a, u(b))) = 18153
	h = Fn43889(m, l0, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	y = *I(p.Add(a, v(u(b))+12))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if e == 0 {
		goto c
	}
	z = *I(p.Add(a, u(b)))
	m.T0[e].(func(*base.Module, i))(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
c:
	C = *I(p.Add(a, v(u(b))+28))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if f == 0 {
		goto e
	}
	D = *I(p.Add(a, v(u(b))+16))
	m.T0[f].(func(*base.Module, i))(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto f
	}
e:
	m.G0 = b + 32
	return
b:
	l = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if c == 0 {
		goto g
	}
	o = *I(p.Add(a, u(b)))
	m.T0[c].(func(*base.Module, i))(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if d == 0 {
		goto i
	}
	t = *I(p.Add(a, v(u(b))+16))
	m.T0[d].(func(*base.Module, i))(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto j
	}
i:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
a:
	return
h:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn44206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, J, n, K, o, q, L, N, O, r, P, Q, R, b, s, e i
	var t, w, f, g, S, x, y, z, T, c, h, U, V, A, B, W i
	var C, X, Y, D, E, F, Z, j, k, aa, G, H, l i
	d = l0 + 328
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 4)))
	n = *I(p.Add(a, v(u(l0))+136))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 364, 4)))
	if J == o {
		b = n
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if q == 0 {
		r = o
		goto d
	}
	Fn9058(m, q)
	a = m.M
	*I(p.Add(a, v(u(l0))+328)) = 0
	L = *I(p.Add(a, v(u(l0))+136))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 364, 4)))
	r = O
d:
	P = Fn52159(m, d, 0, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		l = 128
		goto b
	}
	R = *I(p.Add(a, v(u(l0))+136))
	b = R
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = *I(p.Add(a, v(u(l0))+328))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	if u(w) < u(t) {
		goto e
	}
	f = t
	g = e
f:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = S
	x = 4
	y = f + x
	if u(y) <= u(w) {
		f = y
		g = g + x
		goto f
	}
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	if u(z) < u(e) {
		goto g
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = e
	h = T
h:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(c))) = U | V
	A = 4
	B = c + A
	if u(B) <= u(z) {
		c = B
		h = h + A
		goto h
	}
g:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 364, 4)))
	C = Fn28182(m, b, l1, 0, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(l0))+136))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 344, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	if u(F) < u(E) {
		l = C
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	j = E
	k = Z
i:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = aa
	G = 4
	H = j + G
	if u(H) <= u(F) {
		j = H
		k = k + G
		goto i
	}
	l = C
b:
	return l
a:
	return 0
}
func Fn44934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, o, q, r, s, d, t, B, C, D, c, E, F, G, H i
	var K, L, f, g, N, O, w, x, h, y, k, l, P, n, e, z i
	var Q, R, T j
	A = m.G0
	b = A - 32
	m.G0 = b
	if l1 != 0 {
		e = 0
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
	r = o + 52
	if q != r {
		goto b
	}
	e = 0
a:
	m.G0 = b + 32
	return e
b:
	s = b + 16
	d = q
c:
	t = 8
	B = *I(p.Add(a, v(u(l0))+32))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(C+D<<2+-4)), 0, 4)))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = R
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if E < 0 {
		goto d
	}
	T = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = T
	z = 24
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 4))) = F
e:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if f < 0 {
		goto f
	}
	g = f
g:
	if -1 < f {
		goto h
	}
	N = *I(p.Add(a, v(u(b))+16))
	O = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, N, O&2147483647)
	a = m.M
h:
	w = base.B2i32(g != 0)
	if g != 0 {
		e = w
		goto a
	}
	x = *I(p.Add(a, v(u(d))+4))
	if x == 0 {
		goto i
	}
	h = x
j:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if y != 0 {
		h = y
		goto j
	}
	n = h
k:
	if n != r {
		d = n
		goto c
	}
	e = w
	goto a
d:
	G = *I(p.Add(a, v(u(c))+16))
	H = *I(p.Add(a, v(u(c))+20))
	Fn7948(m, s, G, H)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		goto e
	}
	return 0
f:
	g = L
	goto g
i:
	k = d
l:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k != P {
		k = l
		goto l
	}
	n = l
	goto k
}
func Fn45661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, c, h, A, C, D, l, n, E, F, o, q, G, H, r, K i
	var L, N, O, P, s, Q, R, T, U, V, W, d, X, f, Y, t i
	var e, w, g, x, y i
	var Z, aa j
	_ = X
	z = m.G0
	c = z - 16
	m.G0 = c
	h = Fn45663(m, l0, l1, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if h != 0 {
		goto a
	}
	if l1 != 0 {
		goto c
	}
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 6915, 1))))
	if -1 < C {
		goto d
	}
	D = *I(p.Add(a, v(u(l0))+v(k[17])))
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(l)
	*I(p.Add(a, v(u(l0))+v(k[18]))) = l
e:
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 6927, 1))))
	if -1 < E {
		goto f
	}
	F = *I(p.Add(a, v(u(l0))+v(k[19])))
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(o)
	*I(p.Add(a, v(u(l0))+v(k[20]))) = o
g:
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6928, 1))) = b(G)
a:
	m.G0 = c + 16
	return h
b:
	return 0
c:
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6928, 1))) = b(H)
	r = Fn9646(m, c+4, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = i(*S(p.Add(a, v(u(l0))+v(k[21]))))
	if -1 < L {
		goto h
	}
	N = *I(p.Add(a, v(u(l0))+v(k[17])))
	O = *I(p.Add(a, v(u(l0))+v(k[22])))
	Fn9018(m, N, O&2147483647)
	a = m.M
h:
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[17]))), 0, 8))) = Z
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[22]))), 0, 4))) = P
	if l2 == 0 {
		goto a
	}
	s = Fn9646(m, c+4, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = i(*S(p.Add(a, v(u(l0))+v(k[23]))))
	if -1 < R {
		goto i
	}
	T = *I(p.Add(a, v(u(l0))+v(k[19])))
	U = *I(p.Add(a, v(u(l0))+v(k[24])))
	Fn9018(m, T, U&2147483647)
	a = m.M
i:
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[19]))), 0, 8))) = aa
	V = *I(p.Add(a, base.MemoryEA(m, v(u(s+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[24]))), 0, 4))) = V
	W = *I(p.Add(a, v(u(l0))+v(k[20])))
	d = i(*S(p.Add(a, v(u(l0))+v(k[23]))))
	X = base.B2i32(d < 0)
	if d < 0 {
		goto j
	}
	f = d
k:
	if f == 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(l0))+v(k[19])))
	if d < 0 {
		goto l
	}
	t = l0 + 6916
m:
	e = t
	w = f
n:
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if u(g+-65) < 26 {
		goto o
	}
	x = g
p:
	*B(p.Add(a, u(e))) = b(x)
	y = w + -1
	if y != 0 {
		e = e + 1
		w = y
		goto n
	}
	goto a
d:
	n = 0
	*B(p.Add(a, v(u(l0))+v(k[21]))) = b(n)
	*B(p.Add(a, v(u(l0))+v(k[17]))) = b(n)
	goto e
f:
	q = 0
	*B(p.Add(a, v(u(l0))+v(k[23]))) = b(q)
	*B(p.Add(a, v(u(l0))+v(k[19]))) = b(q)
	goto g
j:
	f = W
	goto k
l:
	t = Y
	goto m
o:
	x = g | 32
	goto p
}
func Fn45879(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, n, z, o, g, A, C, D, h, E, f, q, k, F i
	var G, H, r, s, c, K, L, N, O, P, Q, R, d, t, e, S i
	var w, T, W, X, Y, Z, aa, ab i
	var l, ac, ad j
	_, _, _, _, _, _ = K, N, O, W, Y, ad
	x = m.G0
	b = x - 16
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 14932, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+n*56)), 20, 4)))
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4)))))
	if 1 < u(o+-3) {
		goto c
	}
	g = l0 + 16
	if o != 3 {
		goto d
	}
	Fn45912(m, b, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
e:
	l = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	D = *I(p.Add(a, u(b)))
	h = Fn45917(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+36))
	if h == -1 {
		d = f
		goto a
	}
	q = f + h*56
	k = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	if k == 0 {
		d = f
		goto a
	}
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4)))))
	if F == 1 {
		goto f
	}
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4)))))
	if G != 2 {
		d = f
		goto a
	}
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 36, 4)))
	ac = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, H, i(0), 8))), base.Ui64(l), base.Ui64(j(1))))
	r = *I(p.Add(a, v(u(l0))+36))
	if ac != l {
		d = r
		goto a
	}
	s = h * 56
	c = *I(p.Add(a, base.MemoryEA(m, v(u(r+s)), 4, 4)))
	K = Fn9546(m, c)
	a = m.M
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	if L != 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+80)) = 1
	N = Fn9517(m, c+28)
	a = m.M
g:
	O = Fn9550(m, c)
	a = m.M
	P = *I(p.Add(a, v(u(l0))+36))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+s)), 36, 4)))
	ad = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, Q, i(0), 8))), base.Ui64(j(1)), base.Ui64(l)))
	R = *I(p.Add(a, v(u(l0))+36))
	d = R
a:
	t = D * 56
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+t)), 4, 4)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if S&15 != 0 {
		goto h
	}
	w = 0
	T = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(w), base.Ui32(i(10))))
	if T == w {
		goto i
	}
h:
	W = Fn9547(m, e, 0)
	a = m.M
i:
	X = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 4))) = X
	Y = Fn9550(m, e)
	a = m.M
	Z = *I(p.Add(a, v(u(l0))+36))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+t)), 20, 4)))
	ab = 5
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aa, i(0), 4))), u(ab))
c:
	m.G0 = b + 16
	return
d:
	Fn45918(m, b, g, n)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto e
	}
b:
	return
}
func Fn46152(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, A, B, h, o, d, C, D, E, F, G, H, J, K, q i
	var L, N, j, e, k, l, O, P, Q, r, R, s, t, w, n, x i
	var f, S, T, U, V, W, X, y, Y, Z, aa, ab, z, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, v(u(l0))+12))
	A = *I(p.Add(a, u(l0)))
	B = *I(p.Add(a, v(u(l0))+4))
	if A != B {
		goto d
	}
	if c == b {
		goto c
	}
d:
	if c == b {
		j = b
		e = c
		goto e
	}
	h = c
f:
	o = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 148, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		g = o
		goto b
	}
	G = *I(p.Add(a, u(d)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+-160)), 0, 4)))
	J = Fn51878(m, d+H, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		g = o
		goto b
	}
	q = h + 4
	if q != b {
		h = q
		goto f
	}
	L = *I(p.Add(a, v(u(l0))+16))
	N = *I(p.Add(a, v(u(l0))+12))
	j = L
	e = N
e:
	if e == j {
		s = e
		goto g
	}
	k = e
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l == 0 {
		goto i
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	m.T0[P].(func(*base.Module, i))(m, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
i:
	r = k + 4
	if r != j {
		k = r
		goto h
	}
	R = *I(p.Add(a, v(u(l0))+12))
	s = R
g:
	*I(p.Add(a, v(u(l0))+16)) = s
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+4))
	if t == w {
		goto c
	}
	n = t
j:
	x = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 148, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		g = x
		goto b
	}
	W = *I(p.Add(a, u(f)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+-160)), 0, 4)))
	y = f + X
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 20, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i) i)(m, y, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		g = x
		goto b
	}
	z = n + 4
	if z != w {
		n = z
		goto j
	}
c:
	return 0
b:
	return g
a:
	return 0
}
func Fn46287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, c, w, x, l, d, y, z, n, A, B, C, D, e, f i
	var E, F, o, g, G, H, q, J, K, L, N, h, j, O, P, r i
	var k, Q, R, s, S, T, U, V i
	Fn46289(m, l0, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if c == b {
		l = b
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+-164)), 0, 4)))
	l = c + x
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if d == 0 {
		n = b
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+-164)), 0, 4)))
	n = d + z
d:
	A = Fn46286(m, l, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	C = *I(p.Add(a, u(l2)))
	D = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = D
	*I(p.Add(a, u(l3))) = C
	e = 0
	f = *I(p.Add(a, u(l2)))
	if f == e {
		o = e
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+-164)), 0, 4)))
	o = f + F
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if g == 0 {
		q = e
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+-164)), 0, 4)))
	q = g + H
f:
	J = Fn46286(m, o, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	L = *I(p.Add(a, u(l1)))
	N = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = N
	*I(p.Add(a, u(l2))) = L
	h = 0
	j = *I(p.Add(a, u(l1)))
	if j == h {
		r = h
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+-164)), 0, 4)))
	r = j + P
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k == 0 {
		s = h
		goto h
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+-164)), 0, 4)))
	s = k + R
h:
	S = Fn46286(m, r, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = V
	*I(p.Add(a, u(l1))) = U
b:
	return
a:
	return
}
func Fn47519(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aD, q, aE, r, ae, L, br, N, bs, aF, bt, O, bu, aG, bv, z i
	var bw, A, aH, aI, aJ, P, aK, aL, aM, af, c, aN, Q, bx, R, by i
	var aO, bz, T, bA, aP, bB, C, bC, D, aQ, aR, aS, U, aT, aU, ag i
	var ah, bD, ai, aV, aW, bE, bF, aj, aX, aY, ak, aZ, E, a0, bG, al i
	var am, a1, f, F, G, a2, a3, bH, H, an, bI, V, bJ, a4, ao, bK i
	var a5, ap, s, h, a6, d, t, bL, a7, w, aq, W, bM, a8, a9, bN i
	var ar, e, k, bO, as, bP, bQ, X, bR, bS, at, bT, ba, bU, bb, au i
	var Y, bV, bc, av, n, bW, bd, x, aw, Z, bX, bY, be, ax, aa, bZ i
	var bf, bg, b0, ay, g, K, b1, l, b2, b3, ab, b4, b5, b6, b7, bh i
	var az, ac, b8, bi, aA, bj, b9, bk, ca, cb, bl, aB, o, cc, bm, y i
	var aC, ad, cd, ce, cf, cg, ch i
	var bn, bo, bp, bq j
	_, _, _, _, _ = bs, bu, by, bA, cg
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if aD == 0 {
		goto a
	}
	q = l1 + 12
	aE = l0 + 4
	r = aD
	ae = aE
o:
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 8)))
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	if v(bo) <= v(bn) {
		goto p
	}
	af = r + 4
	c = ae
d:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if aN != 0 {
		r = aN
		ae = c
		goto o
	}
	if c == aE {
		goto a
	}
	bp = *J(p.Add(a, v(u(l1))+32))
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	if v(bp) < v(bq) {
		goto a
	}
	if v(bq) < v(bp) {
		goto q
	}
	Q = c + 28
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	by = base.B2i32(R < 0)
	if R < 0 {
		goto r
	}
	aO = q
s:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q)), 11, 1))))
	bA = base.B2i32(T < 0)
	if T < 0 {
		goto t
	}
	aP = Q
u:
	bB = *I(p.Add(a, v(u(Q))+4))
	if T < 0 {
		goto v
	}
	C = T
w:
	bC = *I(p.Add(a, v(u(q))+4))
	if R < 0 {
		goto x
	}
	D = R
y:
	if u(C) < u(D) {
		goto z
	}
	aQ = D
A:
	aR = Fn9463(m, aO, aP, aQ)
	a = m.M
	if aR != 0 {
		U = aR
		goto e
	}
	if D == C {
		U = 0
		goto e
	}
	if u(D) < u(C) {
		goto B
	}
	aS = 1
C:
	U = aS
e:
	aT = 0
	if base.I32_extend8_s(base.B2i32(aT < U)-base.B2i32(U < aT)) < 0 {
		goto a
	}
q:
	aU = *I(p.Add(a, v(u(c))+4))
	if aU != 0 {
		goto D
	}
	ag = c
E:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if ag != bD {
		ag = ah
		goto E
	}
	aW = ah
F:
	bE = *I(p.Add(a, u(l0)))
	if bE != c {
		goto G
	}
	*I(p.Add(a, u(l0))) = aW
G:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = bF + -1
	aj = *I(p.Add(a, v(u(l0))+4))
	aX = *I(p.Add(a, u(c)))
	if aX == 0 {
		E = c
		goto H
	}
	aY = *I(p.Add(a, v(u(c))+4))
	if aY == 0 {
		al = c
		am = aX
		goto f
	}
	ak = aY
I:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if aZ != 0 {
		ak = aZ
		goto I
	}
	E = ak
H:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if a0 != 0 {
		al = E
		am = a0
		goto f
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	f = E
	F = 0
	G = bG
	a2 = 1
J:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if f != a3 {
		goto K
	}
	*I(p.Add(a, u(G))) = F
	if f != aj {
		goto L
	}
	H = F
	an = 0
g:
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	if f == c {
		ap = H
		goto M
	}
	V = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(f))+8)) = V
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if c != bJ {
		goto N
	}
	*I(p.Add(a, u(V))) = f
O:
	a4 = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a4)), 8, 4))) = f
	*I(p.Add(a, u(f))) = a4
	ao = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(f))+4)) = ao
	if ao == 0 {
		goto P
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4))) = f
P:
	bK = i(*B(p.Add(a, v(u(c))+12)))
	*B(p.Add(a, v(u(f))+12)) = b(bK)
	if H == c {
		goto Q
	}
	a5 = H
R:
	ap = a5
M:
	if ap == 0 {
		goto c
	}
	if bI&1 == 0 {
		goto c
	}
	if a2 == 0 {
		goto S
	}
	s = ap
	h = an
T:
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	d = *I(p.Add(a, v(u(h))+8))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == t {
		goto U
	}
	if a6&1 != 0 {
		ar = s
		e = h
		goto V
	}
	bL = 1
	*B(p.Add(a, v(u(h))+12)) = b(bL)
	a7 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(a7)
	w = *I(p.Add(a, v(u(d))+4))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, v(u(d))+4)) = aq
	if aq == a7 {
		goto W
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4))) = d
W:
	W = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4))) = W
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if d != bM {
		goto X
	}
	*I(p.Add(a, u(W))) = w
Y:
	*I(p.Add(a, u(w))) = d
	*I(p.Add(a, v(u(d))+8)) = w
	a8 = *I(p.Add(a, u(h)))
	if s == a8 {
		goto Z
	}
	a9 = s
aa:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4)))
	ar = a9
	e = bN
V:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if k == 0 {
		goto ab
	}
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	if bO != 1 {
		goto ac
	}
ab:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if as == 0 {
		goto ad
	}
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 12, 1))))
	if bP != 1 {
		ba = as
		goto h
	}
ad:
	bQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(bQ)
	X = *I(p.Add(a, v(u(e))+8))
	if X == ar {
		goto ae
	}
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 1))))
	if bR != 0 {
		bi = ar
		aA = X
		goto i
	}
ae:
	bS = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 1))) = b(bS)
b:
	ce = *I(p.Add(a, v(u(c))+16))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 8, 4)))
	cg = m.T0[cf].(func(*base.Module, i) i)(m, c+16)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto af
	}
	Fn9058(m, c)
	a = m.M
a:
	return
p:
	if !(v(bn) <= v(bo)) {
		af = r
		c = r
		goto d
	}
	L = r + 28
	br = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(L)), 11, 1))))
	bs = base.B2i32(N < 0)
	if N < 0 {
		goto ag
	}
	aF = L
ah:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	bu = base.B2i32(O < 0)
	if O < 0 {
		goto ai
	}
	aG = q
aj:
	bv = *I(p.Add(a, v(u(q))+4))
	if O < 0 {
		goto ak
	}
	z = O
al:
	bw = *I(p.Add(a, v(u(L))+4))
	if N < 0 {
		goto am
	}
	A = N
an:
	if u(z) < u(A) {
		goto ao
	}
	aH = A
ap:
	aI = Fn9463(m, aF, aG, aH)
	a = m.M
	if aI != 0 {
		P = aI
		goto j
	}
	if A == z {
		P = 0
		goto j
	}
	if u(A) < u(z) {
		goto aq
	}
	aJ = 1
ar:
	P = aJ
j:
	aK = 0
	aL = base.I32_extend8_s(base.B2i32(aK < P) - base.B2i32(P < aK))
	if aL < 0 {
		goto as
	}
	aM = r
at:
	af = r + i(u(aL)>>29)&4
	c = aM
	goto d
ag:
	aF = br
	goto ah
ai:
	aG = bt
	goto aj
ak:
	z = bv
	goto al
am:
	A = bw
	goto an
ao:
	aH = z
	goto ap
aq:
	aJ = -1
	goto ar
as:
	aM = ae
	goto at
r:
	aO = bx
	goto s
t:
	aP = bz
	goto u
v:
	C = bB
	goto w
x:
	D = bC
	goto y
z:
	aQ = C
	goto A
B:
	aS = -1
	goto C
D:
	ai = aU
au:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if aV != 0 {
		ai = aV
		goto au
	}
	aW = ai
	goto F
f:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4))) = a1
	f = al
	F = am
	G = a1
	a2 = 0
	goto J
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = F
	H = aj
	an = a3
	goto g
L:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	H = aj
	an = bH
	goto g
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = f
	goto O
Q:
	a5 = f
	goto R
k:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 8, 4)))
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 1))) = b(cc)
	bm = 1
	*B(p.Add(a, v(u(o))+12)) = b(bm)
	y = *I(p.Add(a, u(o)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	*I(p.Add(a, u(o))) = aC
	*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 12, 1))) = b(bm)
	if aC == 0 {
		goto av
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 8, 4))) = o
av:
	ad = *I(p.Add(a, v(u(o))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4))) = ad
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if o != cd {
		goto aw
	}
	*I(p.Add(a, u(ad))) = y
ax:
	*I(p.Add(a, v(u(o))+8)) = y
	*I(p.Add(a, v(u(y))+4)) = o
	goto b
l:
	bl = K
	aB = g
	goto k
c:
	goto b
S:
	cb = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 1))) = b(cb)
	goto c
i:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 8, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	if aA == b9 {
		goto ay
	}
	bk = 0
az:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(bj+bk)), 0, 4)))
	s = bi
	h = ca
	goto T
U:
	if a6&1 != 0 {
		ay = s
		g = h
		goto aA
	}
	bY = 1
	*B(p.Add(a, v(u(h))+12)) = b(bY)
	be = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(be)
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, u(d))) = ax
	if ax == be {
		goto aB
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 4))) = d
aB:
	aa = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4))) = aa
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if d != bZ {
		goto aC
	}
	*I(p.Add(a, u(aa))) = t
aD:
	*I(p.Add(a, v(u(t))+4)) = d
	*I(p.Add(a, v(u(d))+8)) = t
	bf = *I(p.Add(a, v(u(h))+4))
	if s == bf {
		goto aE
	}
	bg = s
aF:
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	ay = bg
	g = b0
aA:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if K == 0 {
		goto aG
	}
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 1))))
	if b1 != 1 {
		goto l
	}
aG:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if l == 0 {
		goto aH
	}
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	if b2 != 1 {
		goto aI
	}
aH:
	b3 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(b3)
	ab = *I(p.Add(a, v(u(g))+8))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 1))))
	if b4 != 1 {
		goto aJ
	}
	if ab != ay {
		bi = ay
		aA = ab
		goto i
	}
aJ:
	b5 = 1
	*B(p.Add(a, v(u(ab))+12)) = b(b5)
	goto b
X:
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = w
	goto Y
Z:
	a9 = h
	goto aa
m:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 4)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(av)), 12, 1))) = b(bW)
	bd = 1
	*B(p.Add(a, v(u(n))+12)) = b(bd)
	x = *I(p.Add(a, v(u(n))+4))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, v(u(n))+4)) = aw
	*B(p.Add(a, base.MemoryEA(m, v(u(bc)), 12, 1))) = b(bd)
	if aw == 0 {
		goto aK
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 8, 4))) = n
aK:
	Z = *I(p.Add(a, v(u(n))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4))) = Z
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if n != bX {
		goto aL
	}
	*I(p.Add(a, u(Z))) = x
aM:
	*I(p.Add(a, v(u(n))+8)) = x
	*I(p.Add(a, u(x))) = n
	goto b
n:
	bU = 1
	*B(p.Add(a, v(u(k))+12)) = b(bU)
	bb = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(bb)
	au = *I(p.Add(a, v(u(k))+4))
	*I(p.Add(a, u(e))) = au
	if au == bb {
		goto aN
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4))) = e
aN:
	Y = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(k))+8)) = Y
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if e != bV {
		goto aO
	}
	*I(p.Add(a, u(Y))) = k
aP:
	*I(p.Add(a, v(u(e))+8)) = k
	*I(p.Add(a, v(u(k))+4)) = e
	bc = e
	av = k
	goto m
h:
	bc = ba
	av = e
	goto m
ac:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if at == 0 {
		goto n
	}
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 12, 1))))
	if bT == 1 {
		goto n
	}
	ba = at
	goto h
aO:
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = k
	goto aP
aL:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = x
	goto aM
aC:
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = t
	goto aD
aE:
	bg = h
	goto aF
aI:
	if K == 0 {
		goto aQ
	}
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 1))))
	if b6 != 1 {
		goto l
	}
aQ:
	b7 = 1
	*B(p.Add(a, v(u(l))+12)) = b(b7)
	bh = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(bh)
	az = *I(p.Add(a, u(l)))
	*I(p.Add(a, v(u(g))+4)) = az
	if az == bh {
		goto aR
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 8, 4))) = g
aR:
	ac = *I(p.Add(a, v(u(g))+8))
	*I(p.Add(a, v(u(l))+8)) = ac
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if g != b8 {
		goto aS
	}
	*I(p.Add(a, u(ac))) = l
aT:
	*I(p.Add(a, v(u(g))+8)) = l
	*I(p.Add(a, u(l))) = g
	bl = g
	aB = l
	goto k
aS:
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = l
	goto aT
ay:
	bk = 4
	goto az
aw:
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4))) = y
	goto ax
af:
	return
}
func Fn47919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, t, w, x, y, e, z, A, f, B, C, D, E i
	var F, c, G, H, g, h, J, K, L, N, l, O, P, n, Q, R i
	var S, T, U, V, W, X, o, Y, Z, aa, ab, d i
	var ac j
	_, _, _ = t, W, aa
	q = 0
	r = m.G0
	b = r - 256
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if 3 < s {
		goto d
	}
	t = Fn47844(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = q
c:
	m.G0 = b + 256
	return d
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+-48)), 0, 4)))
	e = l1 + y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 28, 4)))
	f = m.T0[A].(func(*base.Module, i) i)(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		d = 1
		goto c
	}
	c = Fn47148(m, b+8, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn48681(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027012
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6944, 4)))
	if h == g {
		goto e
	}
	*I(p.Add(a, v(u(b))+4)) = h
e:
	*I(p.Add(a, v(u(l0))+v(k[1]))) = b
	J = Fn47146(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 0 {
		o = 1
		goto f
	}
	L = *I(p.Add(a, u(l1)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+-48)), 0, 4)))
	l = l1 + N
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 28, 4)))
	n = m.T0[P].(func(*base.Module, i) i)(m, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 20, 4)))
	T = m.T0[S].(func(*base.Module, i, i) i)(m, n, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	o = T
f:
	Y = *I(p.Add(a, v(u(l0))+v(k[1])))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	*I(p.Add(a, v(u(l0))+v(k[1]))) = Z
	aa = Fn47150(m, c)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		d = o
		goto c
	}
a:
	return 0
b:
	V = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = Fn47150(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn47922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, t, w, x, y, e, z, A, f, B, C, D, E i
	var F, c, G, H, g, h, J, K, L, N, l, O, P, n, Q, R i
	var S, T, U, V, W, X, o, Y, Z, aa, ab, d i
	var ac j
	_, _, _ = t, W, aa
	q = 0
	r = m.G0
	b = r - 256
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if 3 < s {
		goto d
	}
	t = Fn47844(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = q
c:
	m.G0 = b + 256
	return d
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+-48)), 0, 4)))
	e = l1 + y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 28, 4)))
	f = m.T0[A].(func(*base.Module, i) i)(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		d = 1
		goto c
	}
	c = Fn47148(m, b+8, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn48603(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027012
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6944, 4)))
	if h == g {
		goto e
	}
	*I(p.Add(a, v(u(b))+4)) = h
e:
	*I(p.Add(a, v(u(l0))+v(k[1]))) = b
	J = Fn47146(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 0 {
		o = 1
		goto f
	}
	L = *I(p.Add(a, u(l1)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+-48)), 0, 4)))
	l = l1 + N
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 28, 4)))
	n = m.T0[P].(func(*base.Module, i) i)(m, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 20, 4)))
	T = m.T0[S].(func(*base.Module, i, i) i)(m, n, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	o = T
f:
	Y = *I(p.Add(a, v(u(l0))+v(k[1])))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	*I(p.Add(a, v(u(l0))+v(k[1]))) = Z
	aa = Fn47150(m, c)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		d = o
		goto c
	}
a:
	return 0
b:
	V = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = Fn47150(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn47954(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N i
	var O, P, Q j
	_, _, _, _ = z, D, H, L
	d = m.G0
	c = d - 160
	m.G0 = c
	b = Fn23158(m, c+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	g = Fn8117(m, b+8, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn9639(m, g, 1028868, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	n = Fn8127(m, k, O)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn9639(m, n, 1028868, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l1))+8))
	t = Fn8117(m, q, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn9639(m, t, 1028868, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	P = *J(p.Add(a, v(u(l1))+16))
	z = Fn8127(m, x, P)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn23159(m, l0, b+12, c+159)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	F = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < F {
		goto c
	}
	G = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, G)
	a = m.M
c:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	H = Fn8423(m, b+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = Fn8075(m, b+64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	m.G0 = c + 160
	return
a:
	C = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = Fn23160(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
b:
	return
	goto b
}
func Fn48438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var d, b, f, g, h, k, l, c, n, o, q, r, s, e, t, w i
	var x, y, z, A, B, C, D, E, F i
	var G, H, K, L, N j
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l2
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = 11027980
	b = l0 + 12
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if f < 0 {
		goto b
	}
	G = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = G
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = g
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l4
	c = l0 + 28
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l5)), 11, 1))))
	if n < 0 {
		goto d
	}
	H = *J(p.Add(a, u(l5)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = H
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 4))) = o
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l6
	e = l0 + 44
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l7)), 11, 1))))
	if t < 0 {
		goto f
	}
	K = *J(p.Add(a, u(l7)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = K
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l7+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 4))) = w
	return l0
b:
	h = *I(p.Add(a, u(l3)))
	k = *I(p.Add(a, v(u(l3))+4))
	Fn16351(m, b, h, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
g:
	return 0
h:
	return l0
a:
	D = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < E {
		goto i
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn9058(m, F)
	a = m.M
i:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto g
d:
	q = *I(p.Add(a, u(l5)))
	r = *I(p.Add(a, v(u(l5))+4))
	Fn16351(m, c, q, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
f:
	x = *I(p.Add(a, u(l7)))
	y = *I(p.Add(a, v(u(l7))+4))
	Fn16351(m, e, x, y)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto h
	}
	A = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 39, 1))))
	if -1 < B {
		goto j
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn9058(m, C)
	a = m.M
j:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto a
}
func Fn49123(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, k, e, l, c, n, o, q, r, s, t, w, x, y i
	var z, A, C, D, E, d, F, G, H, J, K, L, N, O, P, f i
	var Q, R j
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 312, 4)))
	e = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = Fn11138(m, b+4, 32827)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, e, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < y {
		goto f
	}
	z = *I(p.Add(a, u(c)))
	Fn9058(m, z)
	a = m.M
f:
	if r == 0 {
		goto c
	}
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 312, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	d = Fn11138(m, b+4, 32827)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	G = Fn46402(m, D, d, b+3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < N {
		goto h
	}
	O = *I(p.Add(a, u(d)))
	Fn9058(m, O)
	a = m.M
h:
	if G != 0 {
		goto c
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	f = P
i:
	m.G0 = b + 16
	return f & 1
e:
	t = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < w {
		goto j
	}
	x = *I(p.Add(a, u(c)))
	Fn9058(m, x)
	a = m.M
j:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
a:
	return 0
b:
	goto a
c:
	f = 0
	goto i
g:
	J = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < K {
		goto k
	}
	L = *I(p.Add(a, u(d)))
	Fn9058(m, L)
	a = m.M
k:
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
d:
	goto a
}
func Fn50498(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, k, c, l, n, f, o, d, q, r, s, t, w, x, y, z i
	var A, e, C, D, E, F, G, H, J, K, L, N, O, g, P, Q i
	var R i
	var T, U j
	h = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))) = b(h)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 140, 4)))
	f = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = Fn11138(m, c+16, 24521)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	t = m.T0[s].(func(*base.Module, i, i) i)(m, f, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		g = 1
		goto c
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 140, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = Fn11138(m, c+4, 24521)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn46402(m, z, e, c+31)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < N {
		goto e
	}
	O = *I(p.Add(a, u(e)))
	Fn9058(m, O)
	a = m.M
e:
	g = D ^ 1
c:
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < P {
		goto f
	}
	Q = *I(p.Add(a, u(d)))
	Fn9058(m, Q)
	a = m.M
f:
	R = i(*B(p.Add(a, v(u(c))+31)))
	m.G0 = c + 32
	return g & R
a:
	J = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < K {
		goto g
	}
	L = *I(p.Add(a, u(d)))
	Fn9058(m, L)
	a = m.M
g:
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
h:
	return 0
b:
	goto h
d:
	F = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < G {
		goto i
	}
	H = *I(p.Add(a, u(e)))
	Fn9058(m, H)
	a = m.M
i:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
}
func Fn50728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, w, x, e, c, y i
	var f, d, z i
	var A j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8821
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8822
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8823
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8824
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 160
	*I(p.Add(b, v(u(a))+12)) = 8826
	Fn50693(m, a+20, a+12)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 168
	*I(p.Add(b, v(u(a))+12)) = 8827
	Fn50693(m, a+20, a+12)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn50690(m, l0, l1, l2)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn50694(m, l1, l2, a+20)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	z = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, z-d)
	b = m.M
b:
	m.G0 = a + 32
	return r | t
a:
	x = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	y = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, y-c)
	b = m.M
c:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	return 0
}
func Fn50731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, w, x, e, c, y i
	var f, d, z i
	var A j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8821
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8822
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8823
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8824
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 160
	*I(p.Add(b, v(u(a))+12)) = 8826
	Fn50693(m, a+20, a+12)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 168
	*I(p.Add(b, v(u(a))+12)) = 8827
	Fn50693(m, a+20, a+12)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn50690(m, l0, l1, l2)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn50694(m, l1, l2, a+20)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	z = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, z-d)
	b = m.M
b:
	m.G0 = a + 32
	return r | t
a:
	x = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	y = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, y-c)
	b = m.M
c:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	return 0
}
func Fn50761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, w, x, e, c, y i
	var f, d, z i
	var A j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8811
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8812
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8813
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8815
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 160
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 168
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn50690(m, l0, l1, l2)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn50694(m, l1, l2, a+20)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	z = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, z-d)
	b = m.M
b:
	m.G0 = a + 32
	return r | t
a:
	x = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	y = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, y-c)
	b = m.M
c:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	return 0
}
func Fn50781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, w, x, e, c, y i
	var f, d, z i
	var A j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8821
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8822
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8823
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8824
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 160
	*I(p.Add(b, v(u(a))+12)) = 8826
	Fn50693(m, a+20, a+12)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 168
	*I(p.Add(b, v(u(a))+12)) = 8827
	Fn50693(m, a+20, a+12)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn50690(m, l0, l1, l2)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn50694(m, l1, l2, a+20)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	z = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, z-d)
	b = m.M
b:
	m.G0 = a + 32
	return r | t
a:
	x = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	y = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, y-c)
	b = m.M
c:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	return 0
}
func Fn50784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, w, x, e, c, y i
	var f, d, z i
	var A j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8801
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8830
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8831
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8805
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 160
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 168
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn50690(m, l0, l1, l2)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn50694(m, l1, l2, a+20)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	z = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, z-d)
	b = m.M
b:
	m.G0 = a + 32
	return r | t
a:
	x = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	y = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, y-c)
	b = m.M
c:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	return 0
}
func Fn52003(m *base.Module) {
	a := m.M
	var C, c, e, D, n, o, g, E, d, q, f, r, s, F, G, H i
	var K, L, N, O, t, w, h, P, Q, R, S, T, x, U, V, W i
	var y, X, z, A, Y, Z, aa i
	var l, ab j
	_, _ = G, H
	C = m.G0
	c = C - 528
	m.G0 = c
	e = Fn9012(m, 28)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = 0
	*J(p.Add(a, base.MemoryEA32(m, u(e), 4, 12))) = l
	*I(p.Add(a, u(e))) = 11140080
	n = 0
	*I(p.Add(a, base.MemoryEA32(m, 0, 18398244, 18398248))) = e
	*J(p.Add(a, base.MemoryEA32(m, u(e+20), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA32(m, u(e+12), 0, 8))) = l
	o = 16
	g = c + o
	E = m.G0
	d = E - o
	m.G0 = d
	q = *I(p.Add(a, k[25]))
	if q == n {
		goto c
	}
	f = n
d:
	r = g + f
	if f == 511 {
		goto e
	}
	s = i(*B(p.Add(a, base.MemoryEA32(m, u(q+f), 0, 1))))
	*B(p.Add(a, base.MemoryEA32(m, u(r), 0, 1))) = b(s)
	if s != 0 {
		f = f + 1
		goto d
	}
b:
	H = Fn52068(m, g, g, 0)
	a = m.M
	m.G0 = d + 16
	K = *I(p.Add(a, k[26]))
	Fn65213(m, c+16, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	O = *I(p.Add(a, base.MemoryEA32(m, 0, 23988284, 23988288)))
	t = 11140160
	*I(p.Add(a, base.MemoryEA32(m, u(c), 12, 16))) = t
	*I(p.Add(a, v(u(c))+8)) = 22514
	w = *I(p.Add(a, base.MemoryEA32(m, u(O), 40, 44)))
	if w == N {
		z = t
		goto f
	}
	h = w
g:
	P = *I(p.Add(a, base.MemoryEA32(m, u(h), 20, 24)))
	Q = *I(p.Add(a, v(u(c))+8))
	m.T0[Q].(func(*base.Module, i, i))(m, c, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto h
	}
	y = *I(p.Add(a, u(h)))
	if y != 0 {
		h = y
		goto g
	}
	X = *I(p.Add(a, v(u(c))+12))
	z = X
f:
	A = *I(p.Add(a, base.MemoryEA32(m, u(z), 4, 8)))
	if A == 0 {
		goto i
	}
	Y = *I(p.Add(a, u(c)))
	m.T0[A].(func(*base.Module, i))(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto j
	}
i:
	m.G0 = c + 528
	return
a:
	return
c:
	*I(p.Add(a, base.MemoryEA32(m, u(d), 8, 12))) = 0
	*I(p.Add(a, v(u(d))+4)) = 1089362
	*I(p.Add(a, u(d))) = 1089853
	G = Fn52296(m, g, 388203, d)
	a = m.M
	goto b
e:
	F = 0
	*B(p.Add(a, base.MemoryEA32(m, u(r), 0, 1))) = b(F)
	goto b
h:
	S = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = *I(p.Add(a, base.MemoryEA32(m, u(c), 12, 16)))
	x = *I(p.Add(a, base.MemoryEA32(m, u(T), 4, 8)))
	if x == 0 {
		goto k
	}
	U = *I(p.Add(a, u(c)))
	m.T0[x].(func(*base.Module, i))(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto l
	}
k:
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto a
l:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn52304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, d, e, f, g, h, j, k, J, K, s, t, L, N, b i
	var w, O, x, y, z, P, Q, A, B, C, c, D, E, R, l, S i
	var n, F, T, U, G, H, V, o i
	q = 2
	r = l1 << (uint(q) % 32)
	if u(l1) < u(q) {
		goto d
	}
	e = l0 + 4
	g = 0
	j = l0
	d = e
	f = g
	h = j
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	s = J - K
	t = *I(p.Add(a, u(h)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	if u(L-N) <= u(s) {
		goto f
	}
	b = f
g:
	w = l0 + b
	O = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 4))) = O
	if b != 0 {
		goto h
	}
	A = l0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = k
f:
	B = 4
	C = d + B
	if u(C) < u(l0+r) {
		e = C
		g = f + B
		j = d
		d = e
		f = g
		h = j
		goto e
	}
d:
	if l1 == 0 {
		goto b
	}
	c = 0
j:
	D = l0 + c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	l = Fn52300(m, E, l2, R, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if l == 0 {
		goto k
	}
	if c == 0 {
		o = l
		goto c
	}
	n = l0
l:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	if T == 0 {
		goto m
	}
	Fn52302(m, F)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
m:
	G = n + 4
	if u(G) < u(D) {
		n = G
		goto l
	}
	o = l
c:
	return o
n:
	A = y + 4
	goto i
h:
	x = b + -4
	y = x + l0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	if u(s) < u(P-Q) {
		b = x
		goto g
	}
	goto n
b:
	Fn52305(m, l0, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = 0
	goto c
k:
	H = c + 4
	if u(l0+H) < u(l0+r) {
		c = H
		goto j
	}
	goto b
a:
	return 0
}
func Fn52496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, b, h, d, k, e, l, n, o, q, r, s, t, w, x i
	var y, z, A, B, C, D, E, F, G, H, J, K, L, f i
	var N, O, P j
	_, _ = n, C
	g = m.G0
	c = g - 32
	m.G0 = c
	b = Fn9646(m, c+12, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = Fn9646(m, c, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	e = Fn52497(m, l0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	n = Fn9696(m, e+20, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
f:
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < F {
		goto g
	}
	G = *I(p.Add(a, u(d)))
	H = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
g:
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < J {
		goto h
	}
	K = *I(p.Add(a, u(b)))
	L = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
h:
	f = 0
i:
	m.G0 = c + 32
	return f
b:
	B = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	if B == 0 {
		goto j
	}
	m.ExcPending = 1
d:
	return 0
c:
	x = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < y {
		goto k
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto b
a:
	r = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < s {
		goto l
	}
	t = *I(p.Add(a, u(d)))
	w = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, t, w&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto c
e:
	Fn52498(m, c+24, l0, b, b, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto f
j:
	m.G0 = c
	C = Fn9042(m, i(P))
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	Fn9043(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	f = 1
	goto i
}
func Fn52560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, Q, t, R, k, S, T, U, w, l, V, W, X, x, D, Y i
	var Z, n, aa, ab, ac, y, o, ad, ae, af, z, E, G, q, ag, ah i
	var ai, A, r, aj, ak, al, C, K, am, L i
	var s, N, e, an, ao, ap, aq, c, O, f, ar, as, at, au, d, P j
	var g, av, aw, ax, ay j
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 4)))
	Q = base.B2i32(F != 40)
	if F != 40 {
		L = l3
	} else {
		t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
		s = base.I64_extend_i32_u(t)
		if 251 <= u(t) {
			if 65536 <= u(t) {
				if u(t) < 16777216 {
					N = 4
				} else {
					N = 9
				}
				e = N
			} else {
				e = 3
			}
		} else {
			e = 1
		}
		R = 2
		*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(R)
		k = l3 + 1
		if 250 < v(e) {
			if 65535 < v(e) {
				if 16777215 < v(e) {
					*J(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 8))) = e
					U = 254
					*B(p.Add(a, u(k))) = b(U)
					w = 9
				} else {
					*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))) = b(e)
					T = 253
					*B(p.Add(a, u(k))) = b(T)
					an = j(v(e) >> 16)
					*B(p.Add(a, base.MemoryEA(m, v(u(k)), 3, 1))) = b(an)
					ao = j(v(e) >> 8)
					*B(p.Add(a, v(u(k))+2)) = b(ao)
					w = 4
				}
			} else {
				*H(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 2))) = h(e)
				S = 252
				*B(p.Add(a, u(k))) = b(S)
				w = 3
			}
		} else {
			*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(e)
			w = 1
		}
		l = k + w
		if 250 < v(s) {
			if 65535 < v(s) {
				if 16777215 < v(s) {
					*J(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 8))) = s
					X = 254
					*B(p.Add(a, u(l))) = b(X)
					x = 9
				} else {
					*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))) = b(s)
					W = 253
					*B(p.Add(a, u(l))) = b(W)
					ap = j(v(s) >> 16)
					*B(p.Add(a, base.MemoryEA(m, v(u(l)), 3, 1))) = b(ap)
					aq = j(v(s) >> 8)
					*B(p.Add(a, v(u(l))+2)) = b(aq)
					x = 4
				}
			} else {
				*H(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 2))) = h(s)
				V = 252
				*B(p.Add(a, u(l))) = b(V)
				x = 3
			}
		} else {
			*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(s)
			x = 1
		}
		D = l + x
		Y = *I(p.Add(a, v(u(l2))+112))
		if Y == 255 {
			E = D
		} else {
			c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8)))
			if 251 <= v(c) {
				if 65536 <= v(c) {
					if v(c) < 16777216 {
						O = 4
					} else {
						O = 9
					}
					f = O
				} else {
					f = 3
				}
			} else {
				f = 1
			}
			Z = 3
			*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(Z)
			n = D + 1
			if 250 < v(f) {
				if 65535 < v(f) {
					if 16777215 < v(f) {
						*J(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 8))) = f
						ac = 254
						*B(p.Add(a, u(n))) = b(ac)
						y = 9
					} else {
						*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))) = b(f)
						ab = 253
						*B(p.Add(a, u(n))) = b(ab)
						ar = j(v(f) >> 16)
						*B(p.Add(a, base.MemoryEA(m, v(u(n)), 3, 1))) = b(ar)
						as = j(v(f) >> 8)
						*B(p.Add(a, v(u(n))+2)) = b(as)
						y = 4
					}
				} else {
					*H(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 2))) = h(f)
					aa = 252
					*B(p.Add(a, u(n))) = b(aa)
					y = 3
				}
			} else {
				*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(f)
				y = 1
			}
			o = n + y
			if 250 < v(c) {
				if 65535 < v(c) {
					if 16777215 < v(c) {
						*J(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 8))) = c
						af = 254
						*B(p.Add(a, u(o))) = b(af)
						z = 9
					} else {
						*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))) = b(c)
						ae = 253
						*B(p.Add(a, u(o))) = b(ae)
						at = j(v(c) >> 16)
						*B(p.Add(a, base.MemoryEA(m, v(u(o)), 3, 1))) = b(at)
						au = j(v(c) >> 8)
						*B(p.Add(a, v(u(o))+2)) = b(au)
						z = 4
					}
				} else {
					*H(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 2))) = h(c)
					ad = 252
					*B(p.Add(a, u(o))) = b(ad)
					z = 3
				}
			} else {
				*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(c)
				z = 1
			}
			E = o + z
		}
		d = *J(p.Add(a, v(u(l2))+104))
		if 251 <= v(d) {
			if 65536 <= v(d) {
				if v(d) < 16777216 {
					P = 4
				} else {
					P = 9
				}
				g = P
			} else {
				g = 3
			}
		} else {
			g = 1
		}
		G = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(G)
		q = E + G
		if 250 < v(g) {
			if 65535 < v(g) {
				if 16777215 < v(g) {
					*J(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 8))) = g
					ai = 254
					*B(p.Add(a, u(q))) = b(ai)
					A = 9
				} else {
					*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))) = b(g)
					ah = 253
					*B(p.Add(a, u(q))) = b(ah)
					av = j(v(g) >> 16)
					*B(p.Add(a, base.MemoryEA(m, v(u(q)), 3, 1))) = b(av)
					aw = j(v(g) >> 8)
					*B(p.Add(a, v(u(q))+2)) = b(aw)
					A = 4
				}
			} else {
				*H(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 2))) = h(g)
				ag = 252
				*B(p.Add(a, u(q))) = b(ag)
				A = 3
			}
		} else {
			*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(g)
			A = 1
		}
		r = q + A
		if 250 < v(d) {
			if 65535 < v(d) {
				if 16777215 < v(d) {
					*J(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 8))) = d
					al = 254
					*B(p.Add(a, u(r))) = b(al)
					C = 9
				} else {
					*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 1))) = b(d)
					ak = 253
					*B(p.Add(a, u(r))) = b(ak)
					ax = j(v(d) >> 16)
					*B(p.Add(a, base.MemoryEA(m, v(u(r)), 3, 1))) = b(ax)
					ay = j(v(d) >> 8)
					*B(p.Add(a, v(u(r))+2)) = b(ay)
					C = 4
				}
			} else {
				*H(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 2))) = h(d)
				aj = 252
				*B(p.Add(a, u(r))) = b(aj)
				C = 3
			}
		} else {
			*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(d)
			C = 1
		}
		K = r + C
		am = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(am)
		L = K + 1
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(Q)
	*I(p.Add(a, u(l0))) = L - l3
	return
}
func Fn52861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, l, f, q, G, r, s, t, w, g, x, n, d, h, e, j i
	var y, z, o, k, c, A, C, H, D, J, E, K, L, N, O i
	_ = N
	F = Fn9478(m, l1)
	a = m.M
	l = F
d:
	f = l1 + l
	q = f + -1
	if u(l1) <= u(q) {
		goto e
	}
	G = Fn9478(m, f)
	a = m.M
	d = f + -1
	h = G
b:
	if u(d) < u(l1) {
		k = d
		c = 0
		goto a
	}
	e = d
	j = 0
f:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if y == 47 {
		k = e
		c = j
		goto a
	}
	if y == 92 {
		k = e
		c = j
		goto a
	}
	z = j + 1
	o = e + -1
	if u(l1) <= u(o) {
		e = o
		j = z
		goto f
	}
	k = o
	c = z
a:
	A = h + c + 2
	if 510 < u(A) {
		goto c
	}
	if c == 0 {
		goto g
	}
	base.MemoryCopy(m, l0, k+1, c)
g:
	C = l0 + c
	H = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(H)
	D = h + 1
	if D == 0 {
		goto h
	}
	base.MemoryCopy(m, C+1, f, D)
h:
	J = i(*B(p.Add(a, base.MemoryEA(m, 0, 17706336, 1))))
	if J != 1 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 108, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 48, 4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, E, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto i
	}
c:
	return base.B2i32(u(A) < 511)
j:
	t = l1 + r
	w = Fn9478(m, t+1)
	a = m.M
	g = t
k:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if x == 92 {
		goto l
	}
	if x != 47 {
		d = g
		h = w
		goto b
	}
l:
	n = g + -1
	if u(l1) <= u(n) {
		g = n
		goto k
	}
	d = n
	h = w
	goto b
e:
	r = l + -1
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if s == 92 {
		goto m
	}
	if s != 47 {
		l = r
		goto d
	}
m:
	goto j
i:
	return 0
}
func Fn52889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, c, b, y, z, e, A, C, D, o, q, h, d, j, E, F i
	var f, G, H, K, r, s, t, w, k, g, l, L, n, N i
	x = m.G0
	c = x - 16
	m.G0 = c
	if l0 == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4))) = 0
	*J(p.Add(a, u(l3))) = 0
	if u(l2) <= u(l1) {
		n = l1
		goto b
	}
	b = l1
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4)))
	e = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, l0, c+12, b, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	if C&7 != 0 {
		goto c
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if D&255 == 95 {
		goto c
	}
	if e != 0 {
		goto g
	}
	o = 1
h:
	if 0 < e {
		goto i
	}
	q = o
j:
	h = b + q
	if u(h) < u(l2) {
		b = h
		goto f
	}
	n = h
b:
	m.G0 = c + 16
	return n - l1
e:
	Fn58989(m, 167752, 518332, 8094)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*I(p.Add(a, u(l3))) = b
	if u(l2) <= u(b) {
		g = b
		l = 0
		goto d
	}
	d = b
	j = 0
k:
	E = *I(p.Add(a, v(u(l0))+108))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 4)))
	f = m.T0[F].(func(*base.Module, i, i, i, i) i)(m, l0, c+8, d, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = i(*B(p.Add(a, v(u(c))+8)))
	if H&7 != 0 {
		goto l
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if K&255 != 95 {
		g = d
		l = j
		goto d
	}
l:
	r = 1
	s = j + r
	if f != 0 {
		goto m
	}
	t = r
n:
	if 0 < f {
		goto o
	}
	w = t
p:
	k = d + w
	if u(k) < u(l2) {
		d = k
		j = s
		goto k
	}
	g = k
	l = s
d:
	*I(p.Add(a, v(u(l3))+8)) = l
	L = *I(p.Add(a, u(l3)))
	*I(p.Add(a, v(u(l3))+4)) = g - L
	n = g
	goto b
a:
	return 0
g:
	o = 0 - e
	goto h
i:
	q = e
	goto j
m:
	t = 0 - f
	goto n
o:
	w = f
	goto p
}
func Fn53017(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, t, w, x, e, l, n, y, z, d, A, k, c, C, o, D i
	var E, f, F, g, G, K, q, r, L, N, s, O, P, Q, R, S i
	var T, U i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 184, 4)))
	if t == 0 {
		e = j
		goto d
	}
	Fn58078(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+504))
	e = x
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	if l == 0 {
		d = e
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 4)))
	if n == 0 {
		d = e
		goto b
	}
	Fn58134(m, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+504))
	d = z
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, v(u(d))+16)) = A & -9
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 1))) = b(k)
	c = *I(p.Add(a, v(u(l0))+504))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 1))) = b(k)
	*B(p.Add(a, v(u(c))+197)) = b(k)
	C = i(*B(p.Add(a, v(u(c))+228)))
	if C != 1 {
		goto e
	}
	o = 0
	*I(p.Add(a, v(u(c))+232)) = o
	*B(p.Add(a, v(u(c))+228)) = b(o)
	D = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+16)) = D&-97 | 64
e:
	Fn14794(m, l0+472)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+504))
	F = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 281, 2))) = h(F)
	*J(p.Add(a, v(u(f))+200)) = 0
	g = *I(p.Add(a, v(u(f))+12))
	G = *I(p.Add(a, v(u(f))+4))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 49, 1))))
	if K&1 != 0 {
		goto f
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
	L = m.G1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+384)), 0, 4)))
	s = N
h:
	O = Fn52798(m, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if g != R {
		goto c
	}
f:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 204, 1))))
	if S != 1 {
		goto c
	}
	T = 0
	*B(p.Add(a, v(u(g))+204)) = b(T)
	Fn52819(m, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	return 0
a:
	return 0
}
func Fn53282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var K, c, q, d, L, r, s, t, w, N, x, g, y, O, e, l i
	var P, n, z, A, C, Q, R, o, S, D, T, U, f, E, F, G i
	var V, W i
	var X j
	K = m.G0
	c = K - 32
	m.G0 = c
	q = 16
	d = c + q
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+22)), 0, 1))))
	r = i(u(l1)>>6) & 15
	if r != 0 {
		goto d
	}
	s = 16384
e:
	t = s & 130560
	w = L<<(uint(q)%32)&-131072 | t
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = i(u(l1)>>1) & 15
	if x != 0 {
		goto f
	}
	g = w & 16645632
	y = t
g:
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))) = h(g)
	O = i(u(g) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+22)), 0, 1))) = b(O)
	*I(p.Add(a, u(d))) = y | N&-131072
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = e
	*I(p.Add(a, v(u(c))+8)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 924
	*I(p.Add(a, v(u(c))+24)) = 509650
	X = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = X
	l = Fn53750(m, c+8, d, 4, e, e, c, l5, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(n) < 32769 {
		goto h
	}
	z = 4194304
i:
	if u(n) < 16385 {
		goto j
	}
	A = z
k:
	C = base.I32_div_u_s(A, n)
	Q = *I(p.Add(a, u(d)))
	R = base.I32_div_u_s(Q&131071, C)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 184, 4)))
	if l3 == 0 {
		goto l
	}
	Fn57541(m, o+54, l1, 4, l5)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
l:
	D = (i(u(C<<1+7)>>3)+24)*R + 150
	if l4 == 0 {
		goto c
	}
	T = 0
	U = i(*B(p.Add(a, base.MemoryEA(m, 0, 18515084, 1))))
	if U&1 == T {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o+D)), 3, 4)))
	E = 24
	F = 65280
	G = 8
	V = *I(p.Add(a, k[27]))
	if f<<(uint(E)%32)|f&F<<(uint(G)%32)|(i(u(f)>>(uint(G)%32))&F|i(u(f)>>(uint(E)%32))) == V {
		goto b
	}
c:
	Fn57543(m, o+D, l2, 111, l5)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return base.B2i32(l != 0)
d:
	s = i(512) << (uint(r) % 32)
	goto e
f:
	g = w | 131072
	y = i(512) << (uint(x) % 32) & 130048
	goto g
a:
	return 0
h:
	z = 2097152
	goto i
j:
	A = 1048576
	goto k
}
func Fn53442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, h, d, k, e, l, n, o, q, r, s, t, w, x, f i
	var y, z, A, C, D, E, F, G i
	var H, K j
	g = m.G0
	c = g - 32
	m.G0 = c
	Fn53443(m, c+16, l0+72, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if d == 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	e = *I(p.Add(a, u(d)))
	if k-e == 12 {
		goto e
	}
	Fn58989(m, 1076670, 512239, 1323)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	E = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < E {
		goto f
	}
	F = *I(p.Add(a, v(u(c))+16))
	G = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, F, G&2147483647)
	a = m.M
f:
	m.G0 = c + 32
	return base.B2i32(d != 0)
g:
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if -1 < z {
		goto h
	}
	A = *I(p.Add(a, u(l2)))
	C = *I(p.Add(a, v(u(l2))+8))
	Fn9018(m, A, C&2147483647)
	a = m.M
h:
	K = *J(p.Add(a, v(u(c))+4))
	*J(p.Add(a, u(l2))) = K
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4))) = D
	goto c
d:
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if -1 < t {
		goto i
	}
	*I(p.Add(a, v(u(l2))+4)) = 0
	w = *I(p.Add(a, u(l2)))
	f = w
j:
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(y)
	goto c
b:
	o = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < q {
		goto k
	}
	r = *I(p.Add(a, v(u(c))+16))
	s = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, r, s&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto a
e:
	Fn21406(m, c+4, c+16, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto g
i:
	x = 0
	*B(p.Add(a, v(u(l2))+11)) = b(x)
	f = l2
	goto j
}
func Fn53454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, d, l, n, o, q, e, r, s, c, t, w, x, y, z i
	var A, C, D, E, F, G, H, J, K, L, f, N, O, P, Q, R i
	var S, T, g i
	_ = S
	h = 0
	j = m.G0
	d = j - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = h
	l = Fn53431(m, l0, l1, d+8, d+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(d))+12))
	Fn9058(m, o)
	a = m.M
	if l != 10 {
		g = h
		goto b
	}
	Fn53366(m, l0, 4676)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(d))+8))
	Fn53451(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 4)))
	c = *I(p.Add(a, v(u(e))+76))
	if s-c != 96 {
		goto e
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if t != 0 {
		goto f
	}
	w = Fn53386(m, l0, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = l2
	y = *I(p.Add(a, v(u(c))+4))
	z = *I(p.Add(a, v(u(c))+12))
	A = Fn57615(m, y, z, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A == 0 {
		goto c
	}
	D = 0
	E = *I(p.Add(a, v(u(c))+4))
	F = *I(p.Add(a, v(u(c))+12))
	G = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	H = Fn57612(m, E, F, 0, base.I64_extend_i32_u(G*l2), 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		f = D
		goto d
	}
	K = 0
	*B(p.Add(a, v(u(e))+72)) = b(K)
	f = 1
d:
	N = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(N))
	O = base.AtomicLoad32_8u(m, l0, i(116))
	if O != 1 {
		g = f
		goto b
	}
	P = 0
	base.AtomicStore32_8(m, l0, i(116), P)
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[28])) = T + 1
	g = f
b:
	m.G0 = d + 16
	return g
a:
	return 0
c:
	f = 0
	goto d
e:
	Fn58989(m, 1076812, 512239, 4687)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53889(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, h, j, l, n, o, q, r, s, t, c, w i
	var x, y, z, A, B, C, D, E, F, G, H, J, K i
	_, _, _, _, _, _ = f, l, z, C, G, J
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	if b == 0 {
		goto a
	}
	switch l1 + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	Fn58989(m, 0, 505635, 422)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	J = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(1))))
	goto a
d:
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if o != 0 {
		goto g
	}
	q = 0
	base.AtomicStore32_8(m, b, i(5), q)
g:
	r = 0
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if s == r {
		goto h
	}
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if t != -268435456 {
		goto i
	}
h:
	c = 536870912
	w = 0
	x = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(c)))
	if x+c <= w {
		goto e
	}
	y = base.AtomicLoad32_8u(m, b, i(4))
	if y != 1 {
		goto a
	}
	z = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, b, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	Fn57688(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[28])) = D + 1
	return
c:
	d = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+376)), 0, 4)))
	f = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, b, i(20), 4))), base.Ui32(e)))
	g = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(1))))
	if g|268435456 != -1 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	Fn57688(m, h)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		l = 0
		n = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
		*I(p.Add(a, k[28])) = n + 1
		return
	}
b:
	return
i:
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if E == -536870912 {
		goto j
	}
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if F != -805306368 {
		goto f
	}
j:
	G = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(536870912))))
	return
}
func Fn54280(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, k, l, z, f, n, b, A, C, D, g, E, h, j, c, o i
	var F, q, r, d, e, s, G, t, w, x i
	base.MemoryFill(m, l0+76, i(0), i(260))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	k = y & 1023
	if k == 0 {
		goto b
	}
	l = l0 + 76
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	f = 0
c:
	n = z + f*12
	b = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if b == 0 {
		goto d
	}
	A = Fn9471(m, b, 964703)
	a = m.M
	if A == 0 {
		goto a
	}
	C = Fn9471(m, b, 964560)
	a = m.M
	if C == 0 {
		goto a
	}
	D = Fn9471(m, b, 810724)
	a = m.M
	if D == 0 {
		goto a
	}
d:
	g = *I(p.Add(a, u(n)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 5, 1))))
	if E&1 != 0 {
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 1))))
	if 253 < u((h+-1)&255) {
		j = 0
		goto e
	}
	if u(l1) < u(h) {
		goto f
	}
	j = h
e:
	c = l + j<<2
	o = j
g:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = 1
	*I(p.Add(a, u(c))) = F + q
	r = o + q
	if u(r) <= u(l1) {
		c = c + 4
		o = r
		goto g
	}
f:
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 21, 1))))
	if u((d+1)&255) < 2 {
		goto a
	}
	if u(l1) < u(d) {
		goto a
	}
	e = l + d<<2
	s = l1 + 1 - d
h:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = -1
	*I(p.Add(a, u(e))) = G + t
	w = s + t
	if w != 0 {
		e = e + 4
		s = w
		goto h
	}
a:
	x = f + 1
	if x != k {
		f = x
		goto c
	}
b:
	return
}
func Fn56066(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, q, ag, r, s, ah, aX, ai, aj, ak, aY, aZ, a0, a1, a2, a3 i
	var a4, t, al, a5, h, am, w, an, x, y, ao, z, A, ap, C, aq i
	var D, ar, as, at, au, av, a6, a7, aw, E, F, ax, G, ay, H, az i
	var aA, j, a8, aB, J, a9, ba, k, bb, bc, bd, be, bf, e, bg, c i
	var f, bh, K, bi, L, N, bj, aC, l, aD, bk, bl, O, bm, aE, P i
	var Q, aF, R, aG, S, aH, aI, aJ, n, T, aK, U, V, aL, W, aM i
	var X, aN, aO, bn, bo, Y, Z, aP, aa, aQ, ab, aR, aS, ac, ad, aT i
	var ae, aU, af, aV, aW, d, bp, bq, br, o i
	if l1 != 47 {
		goto j
	}
	g = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 132, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 144, 4)))
	if u(r) <= u(ag) {
		ak = g
		goto k
	}
	s = ag
	ah = 0
l:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ai = base.I32_popcnt(aX) + ah
	aj = s + 4
	if u(aj) < u(r) {
		s = aj
		ah = ai
		goto l
	}
	ak = ai
k:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aZ = *I(p.Add(a, v(u(q))+140))
	if base.I32_popcnt(aY&(aZ^-1)) == 0-ak {
		o = g
		goto c
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 648, 4)))
	if a0 != 0 {
		o = g
		goto c
	}
	a1 = *I(p.Add(a, v(u(l0))+504))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 16, 1))))
	if a2&2 == 0 {
		o = g
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 656, 4))) = 2
	a3 = *I(p.Add(a, v(u(l0))+632))
	*I(p.Add(a, base.MemoryEA(m, v(u(a3)), 4, 4))) = 23541
	return 0
d:
	return 0
c:
	return o
j:
	if 1 < u(l1+-49) {
		goto m
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 4)))
	t = a4 + 132
	al = 0
	a5 = m.G0
	h = a5 - 16
	am = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	if u(w) <= u(am) {
		av = al
		goto e
	}
	an = 0
	x = am
	y = -1
n:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if ao == 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = ao
	z = 0
	A = h + 8
p:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if ap == 0 {
		goto q
	}
	C = 0
	aq = y - z
r:
	D = 1
	ar = aq + D
	if i(u(ap)>>(uint(C)%32))&D == 0 {
		C = C + D
		aq = ar
		goto r
	}
	j = ar
f:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if u(a8) <= u(j) {
		goto d
	}
	if l1 == 49 {
		goto s
	}
	aB = 0
t:
	J = j
u:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 32, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ba+J<<2)), 0, 4)))
	if l1 != 50 {
		goto v
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	bc = *I(p.Add(a, v(u(l0))+508))
	Fn56212(m, k, bb, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto g
	}
v:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 4)))
	*I(p.Add(a, v(u(k))+48)) = be&-524289 | aB
	bf = *I(p.Add(a, v(u(l0))+564))
	e = bf + 132
	bg = m.G0
	c = bg - 16
	f = J + 1
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(bh) <= u(f) {
		d = -1
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	bi = *I(p.Add(a, u(e)))
	L = i(u(f) >> 5)
	N = bi + L<<2
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = bj
	aC = 3
	l = i(u(f)>>(uint(aC)%32)) & aC
	if l == 0 {
		goto h
	}
	if l == 0 {
		goto h
	}
	base.MemoryFill(m, c+8, i(0), l)
h:
	aD = c + 8 | l
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))))
	bl = bk & (i(255) << (uint(f&7) % 32))
	*B(p.Add(a, u(aD))) = b(bl)
	O = *I(p.Add(a, v(u(c))+8))
	if N != K {
		goto w
	}
	bm = *I(p.Add(a, v(u(e))+8))
	aE = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = O & (bm ^ aE)
	P = 0
	Q = f&-32 + aE
x:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+P)), 0, 1))))
	if aF == 0 {
		goto y
	}
	R = 0
	aG = Q
z:
	S = 1
	aH = aG + S
	if i(u(aF)>>(uint(R)%32))&S == 0 {
		R = R + S
		aG = aH
		goto z
	}
	d = aH
a:
	bp = *I(p.Add(a, v(u(l0))+572))
	if u(bp) <= u(d) {
		goto d
	}
	J = d
	goto u
m:
	bq = Fn53016(m, l0, l1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto g
	}
	o = bq
	goto c
i:
	j = -1
	goto f
e:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	a7 = *I(p.Add(a, v(u(t))+8))
	aw = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = a6 & (a7 ^ aw)
	E = al
	F = av + aw
A:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+12+E)), 0, 1))))
	if ax == 0 {
		goto B
	}
	G = 0
	ay = F
C:
	H = 1
	az = ay + H
	if i(u(ax)>>(uint(G)%32))&H == 0 {
		G = G + H
		ay = az
		goto C
	}
	j = az
	goto f
D:
	av = at << 5
	goto e
o:
	at = an + 1
	au = x + 4
	if u(au) < u(w) {
		an = at
		x = au
		y = y + 32
		goto n
	}
	goto D
q:
	as = z + -8
	if as != -32 {
		z = as
		A = A + 1
		goto p
	}
	goto i
B:
	aA = E + 1
	if aA != 4 {
		E = aA
		F = F + 8
		goto A
	}
	goto i
s:
	aB = 524288
	goto t
g:
	return 0
b:
	d = -1
	goto a
w:
	if O != 0 {
		goto E
	}
	aJ = N
	n = L<<5 | 31
F:
	T = aJ + 4
	if u(K) <= u(T) {
		goto G
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if aK == 0 {
		aJ = T
		n = n + 32
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aK
	U = 0
	V = n
H:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+U)), 0, 1))))
	if aL == 0 {
		goto I
	}
	W = 0
	aM = V
J:
	X = 1
	aN = aM + X
	if i(u(aL)>>(uint(W)%32))&X == 0 {
		W = W + X
		aM = aN
		goto J
	}
	d = aN
	goto a
y:
	aI = P + 1
	if aI != 4 {
		P = aI
		Q = Q + 8
		goto x
	}
	goto b
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = O
	ac = 0
	ad = L<<5 + -1
K:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+ac)), 0, 1))))
	if aT == 0 {
		goto L
	}
	ae = 0
	aU = ad
M:
	af = 1
	aV = aU + af
	if i(u(aT)>>(uint(ae)%32))&af == 0 {
		ae = ae + af
		aU = aV
		goto M
	}
	d = aV
	goto a
G:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bo = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = bn & (bo ^ -1)
	Y = 0
	Z = c + 12
N:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if aP == 0 {
		goto O
	}
	aa = 0
	aQ = n - Y
P:
	ab = 1
	aR = aQ + ab
	if i(u(aP)>>(uint(aa)%32))&ab == 0 {
		aa = aa + ab
		aQ = aR
		goto P
	}
	d = aR
	goto a
I:
	aO = U + 1
	if aO != 4 {
		U = aO
		V = V + 8
		goto H
	}
	goto b
O:
	aS = Y + -8
	if aS != -32 {
		Y = aS
		Z = Z + 1
		goto N
	}
	goto b
L:
	aW = ac + 1
	if aW != 4 {
		ac = aW
		ad = ad + 8
		goto K
	}
	goto b
	goto b
}
func Fn56224(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, j, k, l, d, n, o, B, e, C, D, f, q, E, r, s i
	var F, g, G, b, H, J, t, c, w, K, h, x, L, y, N, O i
	var z, P, Q, R i
	A = m.G0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if j == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if k == 0 {
		r = j
		goto d
	}
	l = 0
	d = l
	n = k
	o = l
e:
	B = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(B+d)), 0, 4)))
	if e == 0 {
		f = n
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	*I(p.Add(a, v(u(e))+48)) = C & -524289
	D = *I(p.Add(a, v(u(l0))+24))
	f = D
f:
	q = o + 1
	if u(q) < u(f) {
		d = d + 4
		n = f
		o = q
		goto e
	}
	E = *I(p.Add(a, u(l0)))
	r = E
d:
	Fn9058(m, r)
	a = m.M
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s == 0 {
		goto g
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if F == 0 {
		z = s
		goto h
	}
	g = 0
i:
	G = *I(p.Add(a, v(u(l0))+4))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(G+g<<2)), 0, 4)))
	if b == 0 {
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	Fn57884(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = 0
	*I(p.Add(a, v(u(b))+48)) = t
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	if c == t {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	Fn59059(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if w == 0 {
		goto j
	}
	h = w
k:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	Fn59057(m, c, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if x != 0 {
		h = x
		goto k
	}
j:
	*I(p.Add(a, v(u(b))+100)) = 0
b:
	y = g + 1
	N = *I(p.Add(a, v(u(l0))+24))
	if u(y) < u(N) {
		g = y
		goto i
	}
	O = *I(p.Add(a, v(u(l0))+4))
	z = O
h:
	Fn9058(m, z)
	a = m.M
g:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9058(m, P)
	a = m.M
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn9058(m, Q)
	a = m.M
	return l0
a:
	m.ExcPending = 0
	m.G0 = A
	Fn8954(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	return 0
}
func Fn56926(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, t, w, l, x, y, z, A, C, D, E, F, G, H, K, d i
	var L, e, N, O, P, Q, f, n, o, R, g, q, r, S, T, U i
	var s i
	var V, W, X, Y, Z, h j
	_, _, _, _ = A, E, O, T
	c = m.G0
	base.MemoryFill(m, l0, i(0), i(64))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = 64
	t = Fn9060(m, 1, 8704)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+64)) = t
	l = l0 + 64
	Fn56910(m, l, 31)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn56912(m, l0+72)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = Fn56914(m, l0+49224)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	d = Fn56927(m, l0+98376, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	e = Fn56927(m, l0+98392, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	O = Fn56927(m, l0+98408, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98520, 1))) = b(s)
	*I(p.Add(a, v(u(l0))+v(k[29]))) = s
	h = 0
	*J(p.Add(a, v(u(l0))+v(k[30]))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[31]))), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[32]))), 0, 8))) = h
	return l0
a:
	return 0
b:
	G = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn56911(m, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
e:
	D = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = Fn56913(m, y)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto b
g:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = Fn56929(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
d:
	R = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if g == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = g
	Fn9058(m, g)
	a = m.M
h:
	q = *I(p.Add(a, u(d)))
	r = 0
	*I(p.Add(a, u(d))) = r
	if q == r {
		goto i
	}
	Fn56932(m, d, q)
	a = m.M
i:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto c
f:
	Q = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if f == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = f
	Fn9058(m, f)
	a = m.M
j:
	n = *I(p.Add(a, u(e)))
	o = 0
	*I(p.Add(a, u(e))) = o
	if n == o {
		goto k
	}
	Fn56932(m, e, n)
	a = m.M
k:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto d
}
func Fn57175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var q, r, s, e, t, w, h, l, x, y, z, A, g, f, C, D i
	var E, F, G, H, K, L, N, n, O, P, o, Q, R, S, c i
	var T, d j
	_ = H
	q = m.G1
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+520)), 0, 1))))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 4)))
	e = 10
	t = i(*B(p.Add(a, base.MemoryEA(m, 0, 18416393, 1))))
	if t != 0 {
		c = e
		goto a
	}
	if r&1 != 0 {
		c = e
		goto a
	}
	if l2 == 0 {
		goto d
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 49, 1))))
	if w&1 != 0 {
		c = e
		goto a
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 6224, 4)))
	l = base.I32_rotl(h+-512, i(23))
	if 7 < u(l) {
		goto c
	}
	if i(1)<<(uint(l)%32)&139 == 0 {
		goto c
	}
	if h != 4096 {
		c = e
		goto a
	}
c:
	x = *I(p.Add(a, k[33]))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 80, 4)))
	Fn53896(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *I(p.Add(a, k[33]))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 80, 4)))
	T = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 288, 8)))
	d = T + 1
	if d == 0 {
		goto e
	}
	*J(p.Add(a, v(u(g))+288)) = d
e:
	f = *I(p.Add(a, v(u(g))+284))
	C = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), u(C))
	D = base.AtomicLoad32_8u(m, f, i(28))
	if D != 1 {
		goto f
	}
	E = 0
	base.AtomicStore32_8(m, f, i(28), E)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn57688(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = 0
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[28])) = K + 1
f:
	L = 1
	*B(p.Add(a, v(u(l1))+236)) = b(L)
	N = *I(p.Add(a, v(u(l1))+264))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 6208, 4)))
	if l5 == 0 {
		goto g
	}
	O = Fn57176(m, l1, l1, d, n, l3, l4, l6)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	return O
a:
	return c
b:
	return 0
g:
	o = Fn57176(m, l1, 0, d, n, l3, l4, l6)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if o != 10 {
		c = o
		goto a
	}
	R = Fn57174(m, l1, l1, d, l6)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	c = R
	goto a
}
func Fn57281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32) {
	a := m.M
	var e, c, d, f, h, k, l, n, o, q, r i
	var g j
	if l4 == 0 {
		goto c
	}
	if base.B2i32(l4&511 == 0) == 0 {
		goto d
	}
	if base.B2i32(l3&511 == 0) == 0 {
		goto e
	}
	e = -3
	if u(l2+e) <= u(e) {
		goto f
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	if g == 0 {
		goto g
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = c
	*J(p.Add(a, v(u(l0))+28)) = 0
	*I(p.Add(a, v(u(l0))+12)) = c
	*B(p.Add(a, v(u(l0))+8)) = b(c)
	*U(p.Add(a, u(l0))) = u(g)
	*I(p.Add(a, v(u(l0))+4)) = l2 | 528
	if l5 == c {
		goto b
	}
	if v(l4+l3) < 2049 {
		goto b
	}
	d = *I(p.Add(a, v(u(l1))+8))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if f == 0 {
		goto b
	}
	if v(l3) <= 2047 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+12)) = f
	*I(p.Add(a, v(u(l0))+16)) = d + 4
	*I(p.Add(a, v(u(l0))+24)) = d + 40
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	*I(p.Add(a, v(u(l0))+20)) = h
b:
	return
h:
	Fn58989(m, 907400, 510431, 340)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 1083828, 510431, 324)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 914833, 510431, 323)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1086279, 510431, 322)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1086875, 510431, 321)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1083916, 510431, 320)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn58325(m *base.Module, l0 int32) {
	a := m.M
	var r, s, g, t, c, w, j, k, x, d, y, l, z, e, f, n i
	var A, h, o, C, q, D i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if r == 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+60))
	if s == 0 {
		goto b
	}
	g = 0
d:
	t = *I(p.Add(a, v(u(l0))+68))
	c = t + g*424
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4)))
	Fn9058(m, w)
	a = m.M
	j = 0
	*I(p.Add(a, v(u(c))+148)) = j
	k = *I(p.Add(a, v(u(c))+84))
	if k == j {
		goto e
	}
	Fn54401(m, k, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+84)) = 0
e:
	d = 0
	*I(p.Add(a, v(u(c))+104)) = d
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, v(u(c))+16)) = d
	*B(p.Add(a, v(u(c))+100)) = b(d)
	*I(p.Add(a, v(u(c))+144)) = d
	*I(p.Add(a, v(u(c))+136)) = d
	*I(p.Add(a, v(u(c))+96)) = 8
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4)))
	Fn9058(m, y)
	a = m.M
	*I(p.Add(a, v(u(c))+396)) = d
	l = *I(p.Add(a, v(u(c))+332))
	if l == d {
		goto f
	}
	Fn54401(m, l, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+332)) = 0
f:
	e = 0
	*I(p.Add(a, v(u(c))+352)) = e
	*I(p.Add(a, v(u(c))+272)) = e
	*I(p.Add(a, v(u(c))+264)) = e
	*B(p.Add(a, v(u(c))+348)) = b(e)
	*I(p.Add(a, v(u(c))+392)) = e
	*I(p.Add(a, v(u(c))+384)) = e
	*I(p.Add(a, v(u(c))+344)) = 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 416, 4)))
	if f == e {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	Fn59059(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	h = n
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	Fn59057(m, f, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o != 0 {
		h = o
		goto g
	}
c:
	q = g + 1
	D = *I(p.Add(a, v(u(l0))+60))
	if u(q) < u(D) {
		g = q
		goto d
	}
b:
	return
a:
	return
}
func Fn58367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var d, x, f, g, l, e, y, n, z, b, A, o, B, C, D, E i
	var h, F, G, H, q, r, c, K, s, k, L, N, O, t, P i
	var w j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 188, 4)))
	if d == 0 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	f = d + x
	g = 0
	l = *I(p.Add(a, v(u(d))+20))
	if l == g {
		b = g
		goto c
	}
	e = l
f:
	if u(f) < u(e) {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	if u(e+y) < u(f) {
		goto d
	}
	b = e
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if f == b+A {
		goto b
	}
	o = f - b
	*I(p.Add(a, v(u(b))+40)) = o
	if d == b {
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if o != B {
		goto b
	}
	Fn59057(m, d, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	Fn59059(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l1))+188))
	t = E
g:
	Fn58478(m, l2, l7, l0, l3, l4, t, l5, l6)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	G = *I(p.Add(a, v(u(h))+4))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h+8+G<<2)), 0, 4)))
	q = F&1073741823 + H&268435455
	if q != 0 {
		goto h
	}
	r = 64
i:
	c = Fn59055(m, 0, r, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	s = c + 16
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = w
	k = c + 24
	L = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = L
	*I(p.Add(a, u(s))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4)))))
	O = N + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4))), u(O))
j:
	*I(p.Add(a, v(u(l1))+188)) = c
	t = c
	goto g
k:
	b = g
	goto c
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn59057(m, d, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n != 0 {
		e = n
		goto f
	}
	goto k
a:
	return
h:
	r = q
	goto i
}
func Fn58880(m *base.Module, l0 int32) {
	a := m.M
	var g, c, h, j, d, e, k, l, n, b, o, q, r, f, s, t i
	var w, x, y, z, A i
	_ = j
	g = m.G0
	c = g - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 500, 4)))
	if h != 91118598 {
		goto c
	}
	j = 64
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4)))))
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4)))))
	if d != 2 {
		goto d
	}
	if e != 2 {
		goto e
	}
	k = i(*B(p.Add(a, v(u(l0))+208)))
	if k != 0 {
		goto b
	}
	Fn58989(m, 472411, 503479, 607)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 24515, 503479, 626)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 0, 337518, 1168)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 1452352, 503479, 609)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1451458, 503479, 606)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 842074, 503479, 602)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4)))))
	if 3 <= u(n+-2) {
		goto g
	}
	b = *I(p.Add(a, v(u(c))+12))
	Fn58881(m, b, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn58982(m, b, base.B2i32(d != 2))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 424, 1))))
	if r == 1 {
		goto f
	}
	f = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(64), 4))), u(f))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 428, 4))) = f
	Fn58874(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn58876(m, c+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.G0 = c + 16
	return
d:
	if e != 3 {
		goto h
	}
	goto b
a:
	return
}
func Fn58960(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var d, w, x, y, z, A, C, D j
	var g, k, e, E, F, f, n, l, o, q, r, s, c, t, G, J i
	var K, L i
	d = l1
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 42, 1))))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	e = g<<8 | k
	E = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(E+-100) <= u(e+315) {
		goto b
	}
	F = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 2))) = h(F)
	f = e + 46
	*B(p.Add(a, v(u(l0))+43)) = b(f)
	*B(p.Add(a, v(u(l0))+41)) = b(f)
	n = 8
	l = i(u(f) >> (uint(n) % 32))
	*B(p.Add(a, v(u(l0))+42)) = b(l)
	*B(p.Add(a, v(u(l0))+40)) = b(l)
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 58, 1))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 59, 1))))
	r = (o<<(uint(n)%32) | q) & 65535
	if r == 0 {
		goto c
	}
	s = l0 + r
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 31, 1))) = b(k)
	*B(p.Add(a, v(u(s))+30)) = b(g)
c:
	*B(p.Add(a, v(u(l0))+59)) = b(k)
	*B(p.Add(a, v(u(l0))+58)) = b(g)
	c = l0 + e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 33, 1))) = b(q)
	*B(p.Add(a, v(u(c))+32)) = b(o)
	t = 0
	*H(p.Add(a, v(u(c))+30)) = h(t)
	*H(p.Add(a, v(u(c))+20)) = h(t)
	*B(p.Add(a, v(u(c))+19)) = b(f)
	*B(p.Add(a, v(u(c))+18)) = b(l)
	*B(p.Add(a, v(u(c))+7)) = b(d)
	w = j(v(d) >> 8)
	*B(p.Add(a, v(u(c))+6)) = b(w)
	x = j(v(d) >> 16)
	*B(p.Add(a, v(u(c))+5)) = b(x)
	y = j(v(d) >> 24)
	*B(p.Add(a, v(u(c))+4)) = b(y)
	z = j(v(d) >> 32)
	*B(p.Add(a, v(u(c))+3)) = b(z)
	A = j(v(d) >> 40)
	*B(p.Add(a, v(u(c))+2)) = b(A)
	C = j(v(d) >> 48)
	*B(p.Add(a, v(u(c))+1)) = b(C)
	D = j(v(d) >> 56)
	*B(p.Add(a, u(c))) = b(D)
	G = 256
	*H(p.Add(a, v(u(c))+16)) = h(G)
	Fn57536(m, l0, 25, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn58967(m, l2, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return e
b:
	Fn58989(m, 1081107, 510481, 523)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn59118(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, e, r, f, c, s, g, t, w, x, y, z, d, h, b, A i
	var B, C, D, k, l, E, F, n i
	var o, G j
	q = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if e < 1 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = e
d:
	return
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 104, 4)))
	if f < 9 {
		goto b
	}
	c = f << 3
	if c != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4))) = 11206224
b:
	b = Fn60392(m, 20)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = o
	*I(p.Add(a, u(b))) = 11535644
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = o
	Fn60652(m, b, 8, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = b
	l = Fn59119(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn59120(m, l, 8000000, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = *I(p.Add(a, u(l2)))
	if n < 1 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 260, 4))) = n
	return
e:
	s = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if g == s {
		goto h
	}
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	w = m.T0[g].(func(*base.Module, i, i) i)(m, t, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4))) = d
	if d != 0 {
		goto b
	}
	h = 7
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = h
	*I(p.Add(a, u(l2))) = h
	return
h:
	y = Fn9055(m, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		d = y
		goto i
	}
a:
	return
f:
	k = 7
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = k
	*I(p.Add(a, v(u(l0))+148)) = 0
	*I(p.Add(a, u(l2))) = k
	return
g:
	C = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = q
	Fn60393(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn59509(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, f, W, X, Y, Z, q, aa, A, ab, ac, ad, ae, r, d, c i
	var g, e, C, D, h, E, F, k, l, G, K, L, N, O, s, af i
	var n, t, P, Q, w, ag, x, ah, ai, aj, o, y, z, ak, R, al i
	var am, an, ao, ap, aq, ar, as, S i
	var T, at, au, U j
	_, _, _ = Y, af, ar
	V = m.G0
	f = V - 16
	m.G0 = f
	if -1 < l1 {
		goto f
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	S = 0
g:
	m.G0 = f + 16
	return S
f:
	q = l0 + 16
	T = base.I64_extend_i32_u(l1)
	Fn60583(m, q, T)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	ab = *I(p.Add(a, v(u(l0))+44))
	if ab < A {
		goto h
	}
	at = *J(p.Add(a, v(u(l0))+48))
	U = at + base.I64_extend_i32_u(A)
i:
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = r
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	c = base.I32_wrap_i64(U)
	g = d + 24
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	C = g + e<<2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if c < D {
		x = r
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	E = g + h<<2
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if F < c {
		x = r
		goto c
	}
	if c != D {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = e
	w = C
d:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, v(u(d))+16)) = ag
	x = 1
c:
	if x != 0 {
		goto k
	}
	ah = *I(p.Add(a, v(u(l0))+144))
	ai = Fn59527(m, ah, c, f+12)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto l
	}
k:
	o = *I(p.Add(a, v(u(l0))+144))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 136, 4))) = z
	ak = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 192, 1))) = b(ak)
	R = 1
	al = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(o+al<<(uint(R)%32)+536)), 0, 2))))
	*I(p.Add(a, v(u(y))+140)) = am
	if l1 <= c {
		goto e
	}
	if z != l1 {
		goto e
	}
	an = Fn60586(m, q, T)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == -1 {
		goto b
	}
e:
	if z == l1 {
		S = R
		goto g
	}
l:
	ap = *I(p.Add(a, u(l0)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 52, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, l0)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		goto b
	}
a:
	return 0
h:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 40, 4)))
	au = m.T0[ad].(func(*base.Module, i) j)(m, q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	U = au
	goto i
j:
	if c == F {
		goto m
	}
	if e == h {
		P = e
		goto n
	}
	k = e
	l = h
o:
	if l < k {
		goto p
	}
	G = 0
q:
	K = 2
	L = base.I32_div_s(k+l+G, K)
	N = 127
	O = L & N
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g+O<<(uint(K)%32))), 0, 4)))
	af = base.B2i32(c < s)
	if c < s {
		goto r
	}
	n = (L + 1) & N
s:
	if c < s {
		goto t
	}
	t = l
u:
	if n != t {
		k = n
		l = t
		goto o
	}
	P = n
n:
	Q = (P + -1) & 127
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = Q
	w = g + Q<<2
	goto d
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = h
	w = E
	goto d
p:
	G = 128
	goto q
r:
	n = k
	goto s
t:
	t = O
	goto u
}
func Fn60087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	c := m.M
	var f, o, a, q, d, r, g, e, s, h, t, k, w, l, x i
	var n j
	f = 0
	o = m.G0
	a = o - 64
	m.G0 = a
	q = *I(p.Add(c, base.MemoryEA(m, v(u(l6)), 0, 4)))
	if f < q {
		goto a
	}
	d = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 60, 1))) = b(d)
	*B(p.Add(c, v(u(a))+52)) = b(d)
	*B(p.Add(c, v(u(a))+48)) = b(d)
	*B(p.Add(c, v(u(a))+40)) = b(d)
	*B(p.Add(c, v(u(a))+36)) = b(d)
	*B(p.Add(c, v(u(a))+28)) = b(d)
	*B(p.Add(c, v(u(a))+24)) = b(d)
	*B(p.Add(c, v(u(a))+16)) = b(d)
	if l1 == d {
		g = f
		goto b
	}
	r = 1
	*B(p.Add(c, v(u(a))+60)) = b(r)
	*I(p.Add(c, v(u(a))+56)) = l1
	*I(p.Add(c, v(u(a))+52)) = 11206052
	g = a + 52
b:
	e = 0
	if l2 == e {
		h = e
		goto c
	}
	s = 1
	*B(p.Add(c, v(u(a))+48)) = b(s)
	*I(p.Add(c, v(u(a))+44)) = l2
	*I(p.Add(c, v(u(a))+40)) = 11206052
	h = a + 40
c:
	if l3 == 0 {
		k = e
		goto d
	}
	t = 1
	*B(p.Add(c, v(u(a))+36)) = b(t)
	*I(p.Add(c, v(u(a))+32)) = l3
	*I(p.Add(c, v(u(a))+28)) = 11206052
	k = a + 28
d:
	if l4 != 0 {
		goto e
	}
	l = 0
f:
	n = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(c, v(u(a))+8)) = n
	*J(p.Add(c, u(a))) = n
	Fn60083(m, a, g, h, k, l, l5, l6)
	c = m.M
	x = m.ExcPending
	if x != 0 {
		goto g
	}
a:
	m.G0 = a + 64
	return
e:
	w = 1
	*B(p.Add(c, v(u(a))+24)) = b(w)
	*I(p.Add(c, v(u(a))+20)) = l4
	*I(p.Add(c, v(u(a))+16)) = 11206052
	l = a + 16
	goto f
g:
	return
}
func Fn60334(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var e, f, D, E, l, g, c, n, o, F, q, r, s, G, t, j i
	var H, w, x, y, k, z, h, I, A, a, b, J, K, C i
	e = i(*S(p.Add(d, base.MemoryEA(m, v(u(l1)), 0, 1))))
	f = e & 255
	if e < 0 {
		goto d
	}
	D = Fn60258(m, l0, f)
	d = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		goto e
	}
	l = -1
f:
	return l
d:
	g = 1
	c = 65533
	if l2 == g {
		a = g
		b = c
		goto a
	}
	if u(e) < 4294967264 {
		goto g
	}
	if 4294967279 < u(e) {
		goto h
	}
	n = 1
	o = f & 15
	F = i(*B(p.Add(d, base.MemoryEA(m, v(u(o)), 1081431, 1))))
	q = i(*B(p.Add(d, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if i(u(F)>>(uint(i(u(q)>>5))%32))&n == 0 {
		a = n
		b = c
		goto a
	}
	x = q & 63
	y = o
	k = 2
i:
	if k != l2 {
		goto j
	}
	a = l2
	b = c
a:
	J = Fn60258(m, l0, b)
	d = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 0 {
		goto k
	}
	C = 0 - a
l:
	return C
b:
	return 0
e:
	l = 1
	goto f
c:
	I = i(*B(p.Add(d, base.MemoryEA(m, v(u(l1+h)), 0, 1))))
	A = (I ^ -128) & 255
	if 63 < u(A) {
		a = h
		b = c
		goto a
	}
	a = h + 1
	b = z<<6 | A
	goto a
g:
	if u(e) < 4294967234 {
		a = g
		b = c
		goto a
	}
	z = f & 31
	h = 1
	goto c
h:
	if 4294967284 < u(e) {
		a = g
		b = c
		goto a
	}
	r = 1
	s = i(*B(p.Add(d, base.MemoryEA(m, v(u(l1)), 1, 1))))
	G = i(*S(p.Add(d, base.MemoryEA(m, v(u(i(u(s)>>4))), 11515016, 1))))
	t = f + -240
	if i(u(G)>>(uint(t)%32))&r == 0 {
		a = r
		b = c
		goto a
	}
	j = 2
	if l2 == j {
		a = j
		b = c
		goto a
	}
	H = i(*B(p.Add(d, base.MemoryEA(m, v(u(l1)), 2, 1))))
	w = H ^ -128
	if 63 < u(w&255) {
		a = j
		b = c
		goto a
	}
	x = w
	y = s&63 | t<<6
	k = 3
	goto i
j:
	z = y<<6 | x&255
	h = k
	goto c
k:
	C = a
	goto l
}
func Fn61885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a6, c, a7, a8, aq, ar, d, k, as, a9, at, ba, bb, G, au, r i
	var H, K, bc, L, av, N, O, aw, ax, bd, be, ay, az, e, l, aA i
	var bf, aB, bg, bh, aC, aD, f, n, aE, bi, aF, bj, bk, P, aG, s i
	var Q, R, S, bl, y, aH, T, V, W, X, aI, bm, bn, aJ, aK, g i
	var o, aL, bo, aM, aN, bp, aO, bq, Y, aP, t, Z, aa, ab, br, z i
	var aQ, ac, ad, ae, af, aR, bs, bt, aS, aT, h, q, aU, bu, aV, bv i
	var bw, ag, aW, w, ah, ai, bx, aj, aX, ak, al, aY, aZ, by, a0, am i
	var a1, x, an, bz, a2, a3, ao, ap, a4, a5 i
	var A, C, D, E, F j
	_ = bp
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if a6 != 1 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 3840, 4)))
	if c == 0 {
		goto b
	}
	if l2 == 0 {
		goto h
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if a7 != 0 {
		goto i
	}
	a8 = 0
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if aq == a8 {
		goto j
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 844, 4)))
	d = ar
k:
	k = 0
	base.AtomicStore32_8(m, d, k, k)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+4, i(0), 4))), u(k))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+8, i(0), 4))), u(k))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+12, i(0), 4))), u(k))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+16, i(0), 4))), u(k))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+20, i(0), 4))), u(k))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+24, i(0), 4))), u(k))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+28, i(0), 4))), u(k))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d+32, i(0), 4))), u(k))
	as = d + 36
	if u(as) < u(ar+aq*36) {
		d = as
		goto k
	}
j:
	a9 = 1
	*B(p.Add(a, u(l2))) = b(a9)
i:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 844, 4)))
	ba = 0
	bb = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ba, i(18695460), 4)))))
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	au = c + G*36
	if l0 != 0 {
		goto l
	}
	if G == 0 {
		goto c
	}
	r = c
	H = at
	K = bb
m:
	Fn61599(m, r, H, K)
	a = m.M
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r+4)), 0, 8))) = A
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(bc)
	*J(p.Add(a, base.MemoryEA(m, v(u(r+12)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(r+20)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(r+28)), 0, 8))) = A
	L = 36
	av = r + L
	if u(av) < u(au) {
		r = av
		H = H + L
		K = K + L
		goto m
	}
c:
	return
b:
	return
h:
	if l3 == 0 {
		goto g
	}
	if l4 == 0 {
		goto g
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if bd != 0 {
		goto n
	}
	be = 0
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if ay == be {
		goto o
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 572, 4)))
	e = az
p:
	l = 0
	base.AtomicStore32_8(m, e, l, l)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+4, i(0), 4))), u(l))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+8, i(0), 4))), u(l))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+12, i(0), 4))), u(l))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+16, i(0), 4))), u(l))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+20, i(0), 4))), u(l))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+24, i(0), 4))), u(l))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+28, i(0), 4))), u(l))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+32, i(0), 4))), u(l))
	aA = e + 36
	if u(aA) < u(az+ay*36) {
		e = aA
		goto p
	}
o:
	bf = 1
	*B(p.Add(a, u(l3))) = b(bf)
n:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 572, 4)))
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	if bg != 0 {
		goto q
	}
	bh = 0
	aC = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if aC == bh {
		goto r
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 732, 4)))
	f = aD
s:
	n = 0
	base.AtomicStore32_8(m, f, n, n)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+4, i(0), 4))), u(n))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+8, i(0), 4))), u(n))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+12, i(0), 4))), u(n))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+16, i(0), 4))), u(n))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+20, i(0), 4))), u(n))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+24, i(0), 4))), u(n))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+28, i(0), 4))), u(n))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+32, i(0), 4))), u(n))
	aE = f + 36
	if u(aE) < u(aD+aC*36) {
		f = aE
		goto s
	}
r:
	bi = 1
	*B(p.Add(a, u(l4))) = b(bi)
q:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 732, 4)))
	bj = 0
	bk = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bj, i(18695460), 4)))))
	P = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	aG = c + P*36
	if l0 != 0 {
		goto t
	}
	if P == 0 {
		goto d
	}
	s = c
	Q = aB
	R = aF
	S = bk
u:
	Fn61600(m, s, Q, R, S)
	a = m.M
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s+4)), 0, 8))) = C
	bl = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(bl)
	*J(p.Add(a, base.MemoryEA(m, v(u(s+12)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(s+20)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(s+28)), 0, 8))) = C
	y = 36
	aH = s + y
	if u(aH) < u(aG) {
		s = aH
		Q = Q + y
		R = R + y
		S = S + y
		goto u
	}
d:
	return
l:
	if G == 0 {
		goto c
	}
	N = c
	O = at
v:
	Fn61595(m, N, O)
	a = m.M
	aw = 36
	ax = N + aw
	if u(ax) < u(au) {
		N = ax
		O = O + aw
		goto v
	}
	goto c
g:
	if l3 == 0 {
		goto w
	}
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if bm != 0 {
		goto x
	}
	bn = 0
	aJ = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if aJ == bn {
		goto y
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 572, 4)))
	g = aK
z:
	o = 0
	base.AtomicStore32_8(m, g, o, o)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g+4, i(0), 4))), u(o))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g+8, i(0), 4))), u(o))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g+12, i(0), 4))), u(o))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g+16, i(0), 4))), u(o))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g+20, i(0), 4))), u(o))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g+24, i(0), 4))), u(o))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g+28, i(0), 4))), u(o))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g+32, i(0), 4))), u(o))
	aL = g + 36
	if u(aL) < u(aK+aJ*36) {
		g = aL
		goto z
	}
y:
	bo = 1
	*B(p.Add(a, u(l3))) = b(bo)
x:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 572, 4)))
	aN = 0
	bp = 18695460
	aO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aN, i(18695460), 4)))))
	bq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aN, i(18695460), 4)))))
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	aP = c + Y*36
	if l0 != 0 {
		goto A
	}
	if Y == 0 {
		goto e
	}
	t = c
	Z = aM
	aa = aO
	ab = bq
B:
	Fn61600(m, t, Z, aa, ab)
	a = m.M
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t+4)), 0, 8))) = D
	br = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(br)
	*J(p.Add(a, base.MemoryEA(m, v(u(t+12)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(t+20)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(t+28)), 0, 8))) = D
	z = 36
	aQ = t + z
	if u(aQ) < u(aP) {
		t = aQ
		Z = Z + z
		aa = aa + z
		ab = ab + z
		goto B
	}
e:
	return
t:
	if P == 0 {
		goto d
	}
	T = c
	V = aB
	W = aF
C:
	Fn61597(m, T, V, W)
	a = m.M
	X = 36
	aI = T + X
	if u(aI) < u(aG) {
		T = aI
		V = V + X
		W = W + X
		goto C
	}
	goto d
w:
	if l4 == 0 {
		goto D
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	if bs != 0 {
		goto E
	}
	bt = 0
	aS = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if aS == bt {
		goto F
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 732, 4)))
	h = aT
G:
	q = 0
	base.AtomicStore32_8(m, h, q, q)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h+4, i(0), 4))), u(q))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h+8, i(0), 4))), u(q))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h+12, i(0), 4))), u(q))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h+16, i(0), 4))), u(q))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h+20, i(0), 4))), u(q))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h+24, i(0), 4))), u(q))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h+28, i(0), 4))), u(q))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h+32, i(0), 4))), u(q))
	aU = h + 36
	if u(aU) < u(aT+aS*36) {
		h = aU
		goto G
	}
F:
	bu = 1
	*B(p.Add(a, u(l4))) = b(bu)
E:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 732, 4)))
	bv = 0
	bw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bv, i(18695460), 4)))))
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	aW = c + ag*36
	if l0 != 0 {
		goto H
	}
	if ag == 0 {
		goto f
	}
	w = c
	ah = aV
	ai = bw
I:
	Fn61599(m, w, ah, ai)
	a = m.M
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 8))) = E
	bx = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(bx)
	*J(p.Add(a, base.MemoryEA(m, v(u(w+12)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(w+20)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(w+28)), 0, 8))) = E
	aj = 36
	aX = w + aj
	if u(aX) < u(aW) {
		w = aX
		ah = ah + aj
		ai = ai + aj
		goto I
	}
f:
	return
A:
	if Y == 0 {
		goto e
	}
	ac = c
	ad = aM
	ae = aO
J:
	Fn61597(m, ac, ad, ae)
	a = m.M
	af = 36
	aR = ac + af
	if u(aR) < u(aP) {
		ac = aR
		ad = ad + af
		ae = ae + af
		goto J
	}
	goto e
D:
	by = 0
	a0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, by, i(18695460), 4)))))
	am = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	a1 = c + am*36
	if l0 != 0 {
		goto K
	}
	if am == 0 {
		goto a
	}
	x = c
	an = a0
L:
	Fn61601(m, x, an)
	a = m.M
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(x+4)), 0, 8))) = F
	bz = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(bz)
	*J(p.Add(a, base.MemoryEA(m, v(u(x+12)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(x+20)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(x+28)), 0, 8))) = F
	a2 = 36
	a3 = x + a2
	if u(a3) < u(a1) {
		x = a3
		an = an + a2
		goto L
	}
a:
	goto b
H:
	if ag == 0 {
		goto f
	}
	ak = c
	al = aV
M:
	Fn61595(m, ak, al)
	a = m.M
	aY = 36
	aZ = ak + aY
	if u(aZ) < u(aW) {
		ak = aZ
		al = al + aY
		goto M
	}
	goto f
K:
	if am == 0 {
		goto a
	}
	ao = c
	ap = a0
N:
	Fn61595(m, ao, ap)
	a = m.M
	a4 = 36
	a5 = ao + a4
	if u(a5) < u(a1) {
		ao = a5
		ap = ap + a4
		goto N
	}
	goto a
	goto a
}
func Fn62077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, q, c, h, r, s, f, t, d, e, w, j, x, g, y, z i
	var k, A, C, D, E, l, F, n, G i
	_ = y
	o = l1
	q = m.G0
	c = q - 400
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 500, 4)))
	if h != 0 {
		d = h
		goto e
	}
	r = 0
	s = i(*B(p.Add(a, base.MemoryEA(m, 0, 18701592, 1))))
	if s == r {
		goto b
	}
	f = Fn52043(m, 18701488)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+500)) = f
	if f == 0 {
		goto b
	}
	d = f
e:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = e
	*B(p.Add(a, v(u(c))+8)) = b(e)
	*I(p.Add(a, v(u(c))+200)) = e
	*B(p.Add(a, v(u(c))+204)) = b(e)
	*B(p.Add(a, v(u(c))+4)) = b(o)
	Fn61976(m, c+8, l4, l5)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 191 < u(l3+-1) {
		goto f
	}
	*I(p.Add(a, v(u(c))+396)) = l3
	if l3 == 0 {
		goto c
	}
	base.MemoryCopy(m, c+204, l2, l3)
c:
	j = Fn52062(m, 18701468, d, c+4, 396)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if u(j) < 2 {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	y = Fn52061(m, 18701468, d, c+4, 396)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	A = 0
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	D = C & -4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(D))
	E = base.AtomicLoad32_8u(m, k, A)
	if E != 1 {
		goto g
	}
	l = 0
	base.AtomicStore32_8(m, k, l, l)
g:
	F = base.AtomicLoad32_8u(m, i(0), i(18642125))
	if F != 1 {
		goto d
	}
	n = 0
	base.AtomicStore32_8(m, n, i(18642125), n)
d:
	G = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4))), u(G))
b:
	m.G0 = c + 400
	return
a:
	return
f:
	*I(p.Add(a, v(u(c))+396)) = 0
	goto c
}
func Fn63118(m *base.Module, l0 int32) int32 {
	var t u
	a := m.M
	var c, w, x, d, e, k, y, z, b, A, l, f, g, n, B, C i
	var o, q, D, E, F, r, h, s, G, j, H, J i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 992, 4)))
	*I(p.Add(a, v(u(l0))+984)) = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 996, 4)))
	*I(p.Add(a, v(u(l0))+988)) = w
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(x) <= u(c) {
		goto a
	}
	d = c
e:
	t++
	if t&4095 == 0 {
		base.SpinRelax()
	}
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(d)>>6)&67108860, i(18574988), 4)))))
	if e == 0 {
		goto a
	}
	k = d & 255
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	if u(y) <= u(k) {
		goto a
	}
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	b = z + k*3904
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(464), 4)))))
	if A&3 != 2 {
		goto b
	}
	l = b + 680
	f = *I(p.Add(a, v(u(l0))+988))
	g = l + f*136
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 448, 4)))
	if n != l {
		goto f
	}
	if f == 0 {
		goto c
	}
b:
	s = 0
	*I(p.Add(a, v(u(l0))+988)) = s
	G = *I(p.Add(a, v(u(l0))+984))
	j = G + 1
	*I(p.Add(a, v(u(l0))+984)) = j
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(18574848), 4)))))
	if u(j) < u(H) {
		d = j
		goto e
	}
a:
	*I(p.Add(a, v(u(l0))+988)) = 0
	J = *I(p.Add(a, v(u(l0))+984))
	*I(p.Add(a, v(u(l0))+984)) = J + 1
	return 137
c:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 4)))
	if B == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+996)) = f + 1
	C = *I(p.Add(a, v(u(l0))+984))
	*I(p.Add(a, v(u(l0))+992)) = C
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(464), 4)))))
	q = 134
	D = Fn63115(m, l0, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto g
	}
	if D != 0 {
		h = q
		goto d
	}
	if o&3 != 2 {
		h = q
		goto d
	}
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(464), 4)))))
	if o == F {
		goto h
	}
	r = 134
i:
	h = r
d:
	return h
f:
	if u(n) <= u(g) {
		goto b
	}
	goto c
g:
	return 0
h:
	r = 0
	goto i
}
func Fn63467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, o, c, k, A, C, D, l, E, q, d, F, e, G, r, J i
	var s, K, L, N, O, f, P, g, Q, t, R, w, T, U, V, W i
	var h, X, j, Y, x, Z, y, aa, ab, ac, ad, z i
	_, _, _, _, _, _ = G, N, Q, V, Y, ac
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(n)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if o == n {
		goto c
	}
	c = o
	k = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	q = A
f:
	switch q & 65535 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
a:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if z != 0 {
		c = z
		k = k + 4
		goto d
	}
c:
	return 0
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+i(u(l)>>3))), 0, 1))))
	if i(u(E)>>(uint(l&7)%32))&1 == 0 {
		goto a
	}
	q = l
	goto f
i:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 35, 1))))
	Y = base.B2i32(j < 0)
	if j < 0 {
		goto j
	}
	x = h + 24
k:
	Z = *I(p.Add(a, v(u(h))+28))
	if j < 0 {
		goto l
	}
	y = j
m:
	aa = *I(p.Add(a, u(c)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 24, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i, i, i) i)(m, c, x, y, 16044356)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
h:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 23, 1))))
	Q = base.B2i32(g < 0)
	if g < 0 {
		goto n
	}
	t = f + 12
o:
	R = *I(p.Add(a, v(u(f))+16))
	if g < 0 {
		goto p
	}
	w = g
q:
	T = *I(p.Add(a, u(c)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	V = m.T0[U].(func(*base.Module, i, i, i, i) i)(m, c, t, w, 16044356)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
g:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	G = base.B2i32(e < 0)
	if e < 0 {
		goto r
	}
	r = d
s:
	J = *I(p.Add(a, v(u(d))+4))
	if e < 0 {
		goto t
	}
	s = e
u:
	K = *I(p.Add(a, u(c)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i, i) i)(m, c, r, s, 16044356)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto a
r:
	r = F
	goto s
t:
	s = J
	goto u
b:
	return 0
n:
	t = P
	goto o
p:
	w = R
	goto q
j:
	x = X
	goto k
l:
	y = Z
	goto m
}
func Fn64267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, o, c, k, A, C, D, l, E, q, d, F, e, G, r, J i
	var s, K, L, N, O, f, P, g, Q, t, R, w, T, U, V, W i
	var h, X, j, Y, x, Z, y, aa, ab, ac, ad, z i
	_, _, _, _, _, _ = G, N, Q, V, Y, ac
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(n)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if o == n {
		goto c
	}
	c = o
	k = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	q = A
f:
	switch q & 65535 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
a:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if z != 0 {
		c = z
		k = k + 4
		goto d
	}
c:
	return 0
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+i(u(l)>>3))), 0, 1))))
	if i(u(E)>>(uint(l&7)%32))&1 == 0 {
		goto a
	}
	q = l
	goto f
i:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 35, 1))))
	Y = base.B2i32(j < 0)
	if j < 0 {
		goto j
	}
	x = h + 24
k:
	Z = *I(p.Add(a, v(u(h))+28))
	if j < 0 {
		goto l
	}
	y = j
m:
	aa = *I(p.Add(a, u(c)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 24, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i, i, i) i)(m, c, x, y, 16044356)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
h:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 23, 1))))
	Q = base.B2i32(g < 0)
	if g < 0 {
		goto n
	}
	t = f + 12
o:
	R = *I(p.Add(a, v(u(f))+16))
	if g < 0 {
		goto p
	}
	w = g
q:
	T = *I(p.Add(a, u(c)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	V = m.T0[U].(func(*base.Module, i, i, i, i) i)(m, c, t, w, 16044356)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
g:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	G = base.B2i32(e < 0)
	if e < 0 {
		goto r
	}
	r = d
s:
	J = *I(p.Add(a, v(u(d))+4))
	if e < 0 {
		goto t
	}
	s = e
u:
	K = *I(p.Add(a, u(c)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i, i) i)(m, c, r, s, 16044356)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto a
r:
	r = F
	goto s
t:
	s = J
	goto u
b:
	return 0
n:
	t = P
	goto o
p:
	w = R
	goto q
j:
	x = X
	goto k
l:
	y = Z
	goto m
}
func Fn64576(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.M
	var x, y, a, z, f, c, A, B, g, h, C, D, d, k, l, n i
	var E, F, o, G, H, K, L, N, O, q, P, r, s i
	var t, Q, e, R, S, w, T, V j
	_ = K
	x = 0
	y = m.G0
	a = y - 112
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 56, 8))) = 90
	t = base.I64_div_u_s(l1, j(1000000))
	*J(p.Add(b, v(u(a))+48)) = t
	z = *I(p.Add(b, base.MemoryEA(m, 0, 17818932, 4)))
	if l2 == -1 {
		goto c
	}
	f = l2
d:
	switch f {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	S = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 64, 8)))
	w = 32
	*J(p.Add(b, base.MemoryEA(m, v(u(a+16)), 0, 8))) = base.I64_rotl(S, w)
	T = l1 - t*1000000
	*U(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 4))) = u(T)
	N = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 84, 4)))
	*I(p.Add(b, u(a))) = N + 1900
	O = *I(p.Add(b, v(u(a))+80))
	*I(p.Add(b, v(u(a))+4)) = O + 1
	V = *J(p.Add(b, v(u(a))+72))
	*J(p.Add(b, v(u(a))+8)) = base.I64_rotl(V, w)
	*I(p.Add(b, base.MemoryEA(m, v(u(a+28)), 0, 4))) = a + 56
	q = Fn9423(m, l0, 33, 172562, a)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	m.G0 = a + 112
	r = 32
	if q < r {
		goto g
	}
	s = r
h:
	return s
f:
	g = a + 64
	e = *J(p.Add(b, base.MemoryEA(m, v(u(a+48)), 0, 8)))
	if v(e+-67908586878892801) < 18310926899920143615 {
		goto i
	}
	h = 0
	Fn9574(m, e, h, a+96, a+100, h, a+104)
	b = m.M
	R = j(*I(p.Add(b, base.MemoryEA(m, v(u(g)), 36, 4))))
	C = Fn9578(m, e+R, g)
	b = m.M
	if -1 < C {
		goto j
	}
i:
	D = m.G1
	*I(p.Add(b, base.MemoryEA(m, v(u(D+28)), 0, 4))) = 61
j:
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 100, 4)))
	if 0 < d {
		goto k
	}
	k = 45
l:
	*I(p.Add(b, v(u(a))+32)) = k
	l = d >> 31
	n = d ^ l - l
	E = base.I32_div_u_s(n, i(3600))
	F = base.I32_rem_u_s(E, i(100))
	*I(p.Add(b, v(u(a))+36)) = F
	o = 60
	G = base.I32_div_u_s(n, o)
	H = base.I32_rem_u_s(G, o)
	*I(p.Add(b, v(u(a))+40)) = H
	K = Fn9423(m, a+56, 8, 50625, a+32)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto a
e:
	c = a + 64
	Q = *J(p.Add(b, base.MemoryEA(m, v(u(a+48)), 0, 8)))
	A = Fn9578(m, Q, c)
	b = m.M
	if -1 < A {
		goto m
	}
	B = m.G1
	*I(p.Add(b, base.MemoryEA(m, v(u(B+28)), 0, 4))) = 61
n:
	goto a
c:
	f = base.B2i32(z != x)
	goto d
m:
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 4))) = 9722255
	*J(p.Add(b, v(u(c))+32)) = 0
	goto n
k:
	k = 43
	goto l
b:
	return 0
g:
	s = q
	goto h
}
func Fn65990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32 {
	a := m.M
	var aB, c, A, aC, V, aD, C, W, D, X, Y, g, n, o, e, Z i
	var k, aa, E, F, q, G, K, L, ab, r, N, ac, ad, ae, af, s i
	var t, O, w, ag, ah, ai, aj, x, P, ak, al, aE, aF, am, an, ao i
	var Q, l, ap, aq, R, ar, as, y, at, au, av, f, S, aw, ax, U i
	var aG, ay, az, aH, aI, aJ, aA, d i
	var z j
	aB = m.G0
	c = aB - 128
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = l3
	switch l2 {
	default:
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l9
	d = 0
a:
	m.G0 = c + 128
	return d
b:
	d = -20
	goto a
d:
	X = -20
	Y = Fn65798(m, c, c+124, c+120, l5, l6, l3)
	a = m.M
	if 4294967176 < u(Y) {
		d = X
		goto a
	}
	g = *I(p.Add(a, v(u(c))+120))
	if u(l4) < u(g) {
		d = X
		goto a
	}
	n = *I(p.Add(a, v(u(c))+124))
	o = l0 + 12
	e = i(1) << (uint(g) % 32)
	Z = -1
	k = i(j(e) + j(Z))
	if n != Z {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = g
	*I(p.Add(a, u(l0))) = 1
g:
	ag = 3
	ah = 1
	ai = i(u(e)>>(uint(ag)%32)) + i(u(e)>>(uint(ah)%32)) + ag
	aj = 0
	x = aj
	P = aj
h:
	ak = 3
	al = l13 + P
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(al+106)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+x&k<<(uint(ak)%32))), 0, 4))) = aE
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(al+107)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+(x+ai)&k<<(uint(ak)%32))), 0, 4))) = aF
	am = P + 2
	if u(am) < u(e) {
		x = (x + ai<<(uint(ah)%32)) & k
		P = am
		goto h
	}
i:
	av = e
	f = l0 + 12
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aw = 1
	ax = l13 + S<<(uint(aw)%32)
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 2))))
	aG = U + aw
	*H(p.Add(a, u(ax))) = h(aG)
	ay = -1
	az = g + -31 + base.I32_clz(U)
	*B(p.Add(a, base.MemoryEA(m, v(u(f+ay)), 0, 1))) = b(az)
	aH = U<<(uint(az&255)%32) - e
	*H(p.Add(a, base.MemoryEA(m, v(u(f+-4)), 0, 2))) = h(aH)
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l8+S)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+-2)), 0, 1))) = b(aI)
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l7+S<<2)), 0, 4)))
	*I(p.Add(a, u(f))) = aJ
	aA = av + ay
	if aA != 0 {
		av = aA
		f = f + 8
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l0
	d = Y
	goto a
e:
	if l10 == 0 {
		goto b
	}
	C = 0
	if l11 == C {
		d = C
		goto a
	}
	if u(l12) < 25 {
		d = C
		goto a
	}
	W = 0
	D = W
k:
	if u(D) < u(i(8)<<(uint(l4)%32)) {
		D = D + 64
		goto k
	}
	d = W
	goto a
c:
	if l6 == 0 {
		d = -72
		goto a
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if u(l3) < u(A) {
		goto b
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l8+A)), 0, 1))))
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(V)
	*B(p.Add(a, v(u(l0))+10)) = b(aC)
	*H(p.Add(a, v(u(l0))+8)) = h(V)
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l0
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l7+A<<2)), 0, 4)))
	*J(p.Add(a, u(l0))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = aD
	d = 1
	goto a
l:
	an = 3
	ao = 0
	Q = ao
	l = ao
m:
	ap = 1
	aq = i(*T(p.Add(a, base.MemoryEA(m, v(u(c+l<<(uint(ap)%32))), 0, 2))))
	if aq < ap {
		au = Q
		goto n
	}
	R = Q
	ar = 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(o+R<<3)), 0, 4))) = l
	as = R
p:
	y = (i(u(e)>>(uint(an)%32)) + i(u(e)>>1) + an + as) & k
	if u(r) < u(y) {
		as = y
		goto p
	}
	at = ar + 1
	if at != aq {
		R = y
		ar = at
		goto o
	}
	au = y
n:
	if l != n {
		Q = au
		l = l + 1
		goto m
	}
	goto i
f:
	aa = 1
	E = c
	F = l13
	q = k
	G = aa
	K = 0
q:
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 2))))
	if L != 65535 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o+q<<3)), 0, 4))) = K
	r = q + -1
	N = G
	ac = 1
s:
	*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))) = h(ac)
	ad = 2
	ae = K + 1
	if n+aa != ae {
		E = E + ad
		F = F + ad
		q = r
		G = N
		K = ae
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = g
	*I(p.Add(a, u(l0))) = N
	if r != k {
		goto l
	}
	af = 0
	s = af
	t = af
	z = 0
t:
	*J(p.Add(a, base.MemoryEA(m, v(u(l13+106+s)), 0, 8))) = z
	O = i(*T(p.Add(a, base.MemoryEA(m, v(u(c+t<<1)), 0, 2))))
	if O < 9 {
		goto u
	}
	w = 114
v:
	*J(p.Add(a, base.MemoryEA(m, v(u(l13+s+w)), 0, 8))) = z
	if w+-98 < O {
		w = w + 8
		goto v
	}
u:
	if base.B2i32(t == n) == 0 {
		s = s + O
		t = t + 1
		z = z + 72340172838076673
		goto t
	}
	goto g
r:
	if base.I32_extend16_s(L) < i(65536)<<(uint(g+-1)%32)>>16 {
		goto w
	}
	ab = 0
x:
	r = q
	N = ab
	ac = L
	goto s
w:
	ab = G
	goto x
}
func Fn66021(m *base.Module, l0 int32) {
	a := m.M
	var c, x, d, y, z, h, k, A, e, C, D, l, n, E, f, F i
	var G, o, q, H, g, K, L, r, s, t, N, O i
	var w j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c&15 == 0 {
		goto a
	}
	if c&1 == 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = x & -4
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < y {
		goto e
	}
	z = *I(p.Add(a, u(d)))
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(h)
	*I(p.Add(a, v(u(d))+4)) = h
b:
	if c&2 == 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	e = A & -4
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < C {
		goto f
	}
	D = *I(p.Add(a, u(e)))
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(l)
	*I(p.Add(a, v(u(e))+4)) = l
c:
	if c&4 == 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	f = E & -4
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < F {
		goto g
	}
	G = *I(p.Add(a, u(f)))
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(o)
	*I(p.Add(a, v(u(f))+4)) = o
d:
	if c&8 == 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	g = H & -4
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < K {
		goto h
	}
	L = *I(p.Add(a, u(g)))
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(r)
	*I(p.Add(a, v(u(g))+4)) = r
a:
	if c&48 == 0 {
		goto i
	}
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = w
i:
	t = 0
	*I(p.Add(a, v(u(l0))+8)) = t
	N = i(*B(p.Add(a, v(u(l0))+4)))
	if N&1 == t {
		goto j
	}
	Fn66280(m, l0+4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto k
	}
j:
	return
e:
	k = 0
	*B(p.Add(a, v(u(d))+11)) = b(k)
	*B(p.Add(a, u(d))) = b(k)
	goto b
f:
	n = 0
	*B(p.Add(a, v(u(e))+11)) = b(n)
	*B(p.Add(a, u(e))) = b(n)
	goto c
g:
	q = 0
	*B(p.Add(a, v(u(f))+11)) = b(q)
	*B(p.Add(a, u(f))) = b(q)
	goto d
h:
	s = 0
	*B(p.Add(a, v(u(g))+11)) = b(s)
	*B(p.Add(a, u(g))) = b(s)
	goto a
k:
	return
}
func Fn66119(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, C, D, E, F, G, H, g, J, K, d, L, b, N, O i
	var P, Q, R, k, l, n, o, q, S, r, s, t, w, h, T, j i
	var e, V, x, y, W, X, Y, z, A, B, Z i
	_, _, _, _ = F, L, O, W
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c != 0 {
		goto b
	}
	f = 256
	C = *I(p.Add(a, v(u(l0))+4))
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if u(f) <= u(C-D) {
		d = f
		goto a
	}
	w = f
	h = f
c:
	T = base.I32_rem_u_s(h+-12, i(12))
	j = h - T
	e = Fn9012(m, j)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = w
	*I(p.Add(a, u(e))) = c
	*I(p.Add(a, v(u(l0))+8)) = e
	x = 1
	y = j<<(uint(x)%32) | x
	*I(p.Add(a, v(u(e))+4)) = y
	W = 24
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(24), 4)))))
	Y = X + j&2147483647
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(24), 4))), u(Y))
	z = y
	A = e
e:
	B = i(u(z)>>1) + -24
	Z = 12
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4))), u(B))
	return A + B + Z
f:
	r = g << 1
	s = 8192
	if u(r) < u(s) {
		goto g
	}
	t = s
h:
	w = t
	h = g
	goto c
a:
	L = 0
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	N = b + d
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(N))
	O = 20
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4)))))
	Q = P - d
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(Q))
	R = base.I32_rem_u_s(d+-12, i(12))
	k = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = (d - R) << (uint(k) % 32)
	*I(p.Add(a, v(u(l0))+8)) = b
	*I(p.Add(a, u(b))) = c
	l = d << (uint(k) % 32)
	n = 8192
	if u(l) < u(n) {
		goto i
	}
	o = n
j:
	if c != 0 {
		goto k
	}
	q = 256
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = q
	S = *I(p.Add(a, v(u(b))+4))
	z = S
	A = b
	goto e
b:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	F = 20
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4)))))
	H = i(u(E)>>1) + G + -12
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(H))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	J = *I(p.Add(a, v(u(l0))+4))
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if u(J-K) < u(g) {
		goto f
	}
	d = g
	goto a
i:
	o = l
	goto j
k:
	q = o
	goto l
g:
	t = r
	goto h
d:
	return 0
}
func Fn66391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, y, n, z, A, C, D, E, f, o, F, q, G, K, g, k i
	var d, L, r, N, c, s, t, e, O, P, Q, w, R, S, T, V i
	var W, X i
	var x j
	_ = F
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l3 != y {
		goto d
	}
	c = l1
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t != 0 {
		goto e
	}
	e = Fn9012(m, 36)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 4
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if P != 3 {
		w = 0
		goto f
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 9, 1))))
	w = Q + 1
f:
	R = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 2))) = h(R)
	*B(p.Add(a, v(u(e))+9)) = b(w)
	S = 3
	*B(p.Add(a, v(u(e))+8)) = b(S)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = c
	T = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(e))) = T
	*I(p.Add(a, u(s))) = e
	return
d:
	if l3 != 0 {
		goto g
	}
	n = 0
	z = 4
	A = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(z)))
	if A&-7 != 0 {
		c = n
		goto b
	}
	Fn66381(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = n
	goto b
g:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if D == 1 {
		goto h
	}
	g = l2
	k = l1
c:
	d = Fn9012(m, 20)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		x = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = x
		r = d + 8
		*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = x
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = k
		*I(p.Add(a, v(u(d))+4)) = 4
		*I(p.Add(a, u(d))) = l3
		*I(p.Add(a, v(u(d))+12)) = g
		N = 1
		*B(p.Add(a, u(r))) = b(N)
		c = d
		goto b
	}
a:
	return
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	o = 4
	F = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(o)))
	q = E + l2
	G = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(o)))
	if G&-7 != 0 {
		g = q
		k = f
		goto c
	}
	Fn66381(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = q
	k = f
	goto c
e:
	V = Fn66382(m, t, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = V
	return
}
func Fn66543(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, e, G, o, q, r, f, b, g, j, k, s, l, c, d, t i
	var I, J, w, K, L, N, O, P, Q, R, S, T, x, y, z, A i
	var B, C, D, E, F i
	_ = T
	n = 0
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
	G = 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(l1+l2<<2+6)), 0, 2))) = h(G)
	if l2 < n {
		goto c
	}
	if e != 0 {
		goto d
	}
	o = 138
e:
	if e != 0 {
		goto f
	}
	q = 3
g:
	r = l0 + 2684
	f = l1 + 6
	b = e
	g = n
	j = o
	k = q
	s = l2 + 1
	l = -1
h:
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	d = g + 1
	if j <= d {
		goto b
	}
	if b != c {
		goto b
	}
	B = d
	C = j
	D = k
	E = l
i:
	F = s + -1
	if F != 0 {
		f = f + 4
		b = c
		g = B
		j = C
		k = D
		s = F
		l = E
		goto h
	}
c:
	return
d:
	o = 7
	goto e
f:
	q = 4
	goto g
b:
	if k <= d {
		goto j
	}
	t = r + b<<2
	I = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	J = I + d
	*H(p.Add(a, u(t))) = h(J)
a:
	if c != 0 {
		goto k
	}
	z = 138
	A = 3
l:
	B = 0
	C = z
	D = A
	E = b
	goto i
j:
	if b == 0 {
		goto m
	}
	if b == l {
		goto n
	}
	w = r + b<<2
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	L = K + 1
	*H(p.Add(a, u(w))) = h(L)
n:
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 2748, 2))))
	O = N + 1
	*H(p.Add(a, v(u(l0))+2748)) = h(O)
	goto a
m:
	if !(9 < g) {
		P = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 2752, 2))))
		Q = P + 1
		*H(p.Add(a, v(u(l0))+2752)) = h(Q)
		goto a
	}
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 2756, 2))))
	S = R + 1
	*H(p.Add(a, v(u(l0))+2756)) = h(S)
	goto a
k:
	T = base.B2i32(b == c)
	if b == c {
		goto o
	}
	x = 4
p:
	if b == c {
		goto q
	}
	y = 7
r:
	z = y
	A = x
	goto l
o:
	x = 3
	goto p
q:
	y = 6
	goto r
}
func Fn66547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, b, e, l, n, f, o, q, z, r, s, g, h, j, A, k i
	var d, B, C, D, E, t, F, G, H, K, w, x, c i
	_ = H
	y = m.G0
	b = y - 64
	m.G0 = b
	e = -2
	if l3 == 0 {
		c = e
		goto a
	}
	if l1 == 0 {
		c = e
		goto a
	}
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if base.B2i32(l2 == l)&base.B2i32(n != l) != 0 {
		c = e
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l0 != 0 {
		goto c
	}
	if f != 0 {
		c = e
		goto a
	}
c:
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = o
	*J(p.Add(a, v(u(b))+40)) = 0
	*I(p.Add(a, v(u(b))+12)) = o
	*I(p.Add(a, v(u(b))+8)) = l2
	q = Fn66531(m, b+8, 15, 1068516, 56)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if q != 0 {
		c = q
		goto a
	}
	*I(p.Add(a, v(u(b))+24)) = 0
	if l0|f != 0 {
		goto d
	}
	r = b + 60
e:
	*I(p.Add(a, v(u(b))+20)) = r
	s = 0
	g = n
	h = f
f:
	if s != 0 {
		j = h
		goto g
	}
	*I(p.Add(a, v(u(b))+24)) = h
	j = 0
g:
	A = *I(p.Add(a, v(u(b))+12))
	if A != 0 {
		k = g
		goto h
	}
	*I(p.Add(a, v(u(b))+12)) = g
	k = 0
h:
	d = Fn66532(m, b+8, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if d != 0 {
		goto i
	}
	C = *I(p.Add(a, v(u(b))+24))
	s = C
	g = k
	h = j
	goto f
a:
	m.G0 = b + 64
	return c
b:
	return 0
d:
	r = l0
	goto e
i:
	D = *I(p.Add(a, u(l3)))
	E = *I(p.Add(a, v(u(b))+12))
	t = E + k
	*I(p.Add(a, u(l3))) = D - t
	F = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, v(u(b))+24))
	*I(p.Add(a, u(l1))) = F - (G + j)
	H = Fn66533(m, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	switch d + -1 {
	case 0:
		c = 0
		goto a
	case 1:
		goto j
	default:
	}
	if t != 0 {
		goto k
	}
	w = -3
l:
	if d == -5 {
		goto m
	}
	x = d
n:
	c = x
	goto a
j:
	c = -3
	goto a
k:
	w = d
	goto l
m:
	x = w
	goto n
}
