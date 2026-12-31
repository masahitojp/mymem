package p221

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p220"
	"sync/atomic"
	p "unsafe"
)

func Fn1042(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, b, l, z, n, o, A, f, g, q, B, c, C, D, h, r i
	var k, E, F, G, H, K, s, d, t, L, e i
	var N, O, w, P, Q, x j
	y = m.G0
	b = y - 64
	m.G0 = b
	switch l2 + -23 {
	case 0:
		goto g
	case 1:
		f = l2
		g = 1
		goto e
	default:
	}
	if l2 != -1 {
		d = 0
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	z = base.B2i32(u(l+-150) < 4294967196)
	if u(l+-150) < 4294967196 {
		goto h
	}
	n = 23
i:
	f = n
	g = z
e:
	if l0 != 0 {
		c = l0
		goto f
	}
	q = Fn1070(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if q != 0 {
		c = q
		goto f
	}
	e = 0
c:
	m.G0 = b + 64
	return e
b:
	t = 0
	if d == l0 {
		e = t
		goto c
	}
	Fn1071(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = t
	goto c
g:
	o = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if u(A+-150) < 4294967196 {
		d = o
		goto b
	}
	f = 23
	g = o
	goto e
h:
	n = 24
	goto i
f:
	C = Fn1068(m, c, 0, 20)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if h == 2147483647 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if g == 0 {
		goto j
	}
	if 2147481747 < k {
		goto d
	}
	N = *J(p.Add(a, v(u(l1))+8))
	O = *J(p.Add(a, u(l1)))
	w = 32
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = base.I64_rotl(O, w)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = h + 1
	*I(p.Add(a, u(b))) = k + 1900
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.I64_rotl(N, w)
	E = Fn1308(m, r, 20, 747521, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	s = E
k:
	*I(p.Add(a, u(c))) = s
	e = c
	goto c
a:
	return 0
d:
	d = c
	goto b
j:
	P = *J(p.Add(a, v(u(l1))+8))
	Q = *J(p.Add(a, u(l1)))
	x = 32
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = base.I64_rotl(Q, x)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = h + 1
	G = base.I32_rem_s(k, i(100))
	*I(p.Add(a, v(u(b))+32)) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = base.I64_rotl(P, x)
	H = Fn1308(m, r, 20, 747547, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = H
	goto k
}
func Fn1457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, o, aH, aI, aJ, aK, Q, R, aL, S, T, z, A, q, aM, aN i
	var V, B, r, k, C, W, aO, c, d, D, E, l, F, X, Y, Z i
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aP, aQ, aR, aj, aS, ak, e i
	var f, g, s, G, t, h, al, am, an, ao, ap, aq, ar, as, at, H i
	var au, J, av, K, aw, L, ax, N, ay, O, az, aA, w, x, P, aT i
	var aU, aB i
	var n, aV, aW, aC, aX, aY, aD, aZ, a0, y, aE, a1, a2, aF, a3, a4 j
	var aG j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	if b != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
d:
	return 1
a:
	return 0
c:
	o = b << 1
	aH = Fn1370(m, l1, o)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if aH == 0 {
		goto a
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4)))
	*I(p.Add(a, v(u(l1))+12)) = aJ ^ aK
	Q = 0
	if Q < o {
		goto e
	}
	R = Q
f:
	aL = *I(p.Add(a, v(u(l1))+4))
	S = *I(p.Add(a, v(u(l2))+24))
	T = *I(p.Add(a, u(l1)))
	z = R
	A = 0 - aL
	q = T
g:
	if z == 0 {
		goto h
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, u(q))) = A >> 31 & aM
	z = z + -1
	A = A + 1
	q = q + 4
	goto g
b:
	return 0
e:
	R = o
	goto f
h:
	*I(p.Add(a, v(u(l1))+4)) = o
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 4)))
	V = 0
	if V < b {
		goto i
	}
	B = V
j:
	r = 0
	k = T
	C = B
k:
	if C == 0 {
		goto l
	}
	W = k + b<<2
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if 1 <= b {
		goto m
	}
	af = 0
n:
	ag = af + r
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	ai = ag + ah
	*I(p.Add(a, u(W))) = ai
	r = base.B2i32(u(ai) <= u(ah)) & (base.B2i32(ag != 0) | r)
	k = k + 4
	C = C + -1
	goto k
i:
	B = b
	goto j
l:
	aP = Fn1370(m, l0, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if aP == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	aR = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = aR
	aj = *I(p.Add(a, u(l0)))
	aS = *I(p.Add(a, u(l1)))
	ak = aS + b<<2
	if 1 <= b {
		goto o
	}
	az = 0
p:
	aA = r - az
	w = aj
	x = ak
	P = B
q:
	if P == 0 {
		goto d
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, u(w))) = aT&(aA^-1) | aU&aA
	*I(p.Add(a, u(x))) = 0
	aB = 4
	w = w + aB
	x = x + aB
	P = P + -1
	goto q
m:
	n = base.I64_extend_i32_u(aO * aN)
	c = k
	d = S
	D = b
	E = 0
r:
	if 3 < u(D) {
		goto s
	}
	l = 0
	F = E
t:
	if b&3<<2 == l {
		af = F
		goto n
	}
	X = c + l
	aV = j(*U(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))))
	aW = j(*U(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 4))))
	aC = aV + base.I64_extend_i32_u(F) + aW*n
	*U(p.Add(a, u(X))) = u(aC)
	l = l + 4
	F = base.I32_wrap_i64(j(v(aC) >> 32))
	goto t
s:
	aX = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))))
	aY = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))))
	aD = aX + base.I64_extend_i32_u(E) + aY*n
	*U(p.Add(a, u(c))) = u(aD)
	Y = 4
	Z = c + Y
	aZ = j(*U(p.Add(a, base.MemoryEA(m, v(u(d+Y)), 0, 4))))
	a0 = j(*U(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))))
	y = 32
	aE = aZ*n + a0 + j(v(aD)>>(uint(y)%64))
	*U(p.Add(a, u(Z))) = u(aE)
	aa = 8
	ab = c + aa
	a1 = j(*U(p.Add(a, base.MemoryEA(m, v(u(d+aa)), 0, 4))))
	a2 = j(*U(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))))
	aF = a1*n + a2 + j(v(aE)>>(uint(y)%64))
	*U(p.Add(a, u(ab))) = u(aF)
	ac = 12
	ad = c + ac
	a3 = j(*U(p.Add(a, base.MemoryEA(m, v(u(d+ac)), 0, 4))))
	a4 = j(*U(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))))
	aG = a3*n + a4 + j(v(aF)>>(uint(y)%64))
	*U(p.Add(a, u(ad))) = u(aG)
	ae = 16
	c = c + ae
	d = d + ae
	D = D + -4
	E = base.I32_wrap_i64(j(v(aG) >> (uint(y) % 64)))
	goto r
o:
	e = aj
	f = ak
	g = S
	s = 0
	G = b
u:
	if 3 < u(G) {
		goto v
	}
	t = s
	h = 0
w:
	if b&3<<2 == h {
		az = t
		goto p
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f+h)), 0, 4)))
	am = al - t
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+h)), 0, 4))) = am - an
	t = base.B2i32(u(am) < u(an)) + base.B2i32(u(al) < u(t))
	h = h + 4
	goto w
v:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ap = ao - s
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = ap - aq
	if u(ao) < u(s) {
		goto x
	}
	ar = 0
y:
	as = 4
	at = *I(p.Add(a, base.MemoryEA(m, v(u(f+as)), 0, 4)))
	H = ar - base.B2i32(u(ap) < u(aq)) + at
	au = *I(p.Add(a, base.MemoryEA(m, v(u(g+as)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4))) = H - au
	J = 8
	av = *I(p.Add(a, base.MemoryEA(m, v(u(f+J)), 0, 4)))
	K = av - base.B2i32(u(H) < u(au)) - base.B2i32(u(at) < u(H))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(g+J)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+J)), 0, 4))) = K - aw
	L = 12
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(f+L)), 0, 4)))
	N = ax - base.B2i32(u(K) < u(aw)) - base.B2i32(u(av) < u(K))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(g+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+L)), 0, 4))) = N - ay
	O = 16
	e = e + O
	f = f + O
	g = g + O
	s = base.B2i32(u(ax) < u(N)) + base.B2i32(u(N) < u(ay))
	G = G + -4
	goto u
x:
	ar = -1
	goto y
}
func Fn1612(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, c, o, q, r, f, s, t, g, w, x, y, h, z, A i
	var B, d, C, D, E, j, F, e, G, H, J, K, k, L, N, O i
	var P, Q, R, S, T, U, V, W, l i
	n = m.G0
	b = n - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	c = Fn1070(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 527284, 187, 429522)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 5, 524301, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	Fn1071(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = 0
d:
	m.G0 = b + 16
	return l
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	g = Fn1607(m, l1, t, c+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = g
	if 0 < g {
		goto e
	}
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 527284, 193, 429522)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 5, 524301, h, h)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto b
	}
a:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 16
	A = *I(p.Add(a, v(u(l1))+20))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 72, 4)))
	d = Fn1025(m, B, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 527284, 202, 429522)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 5, 106, j, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
f:
	e = Fn1149(m, d, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn1075(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if 0 < e {
		goto g
	}
	Fn2571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2573(m, 527284, 211, 429522)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 5, 106, k, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
g:
	N = *I(p.Add(a, v(u(l1))+8))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	P = Fn4136(m, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(b))+12))
	S = Fn1089(m, l0, P, 0, 16, c, R, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		l = 1
		goto d
	}
	U = *I(p.Add(a, v(u(b))+12))
	Fn3736(m, U, e, 527284, 217)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, o, q, r, F, G, H, s, j, t, J, k, K, L, l i
	var w, N, x, O, y, P, z, Q, c, A, R, h, S, B, T, d i
	var e, f, g, U, V, n, W, X, Y, C, Z, aa, ab, ac, D i
	_ = ab
	E = m.G0
	b = E - 32
	m.G0 = b
	o = b + 28
	q = b + 8
	if o == 0 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = F
	G = *I(p.Add(a, u(r)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = G
f:
	if q == 0 {
		goto g
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = H
g:
	s = 0
	j = b + 16
	t = b + 12
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if j == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	if k != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = -1
i:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if l == -1 {
		goto d
	}
	if l == 5 {
		goto d
	}
	if l == 16 {
		goto j
	}
	d = 105
	e = 0
	f = 61
	g = s
b:
	Fn2571(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn2573(m, 527349, f, 433429)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 10, d, n, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn1151(m, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn1783(m, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	D = n
k:
	m.G0 = b + 32
	return D
c:
	goto i
h:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = K
	if t == 0 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = L
	goto c
l:
	C = 1
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	*I(p.Add(a, v(u(c))+108)) = Z + C
	Fn1151(m, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn3238(m, l0, 116, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	D = C
	goto k
e:
	A = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	h = Fn1148(m, A, b+28, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if h != 0 {
		goto m
	}
	d = 104
	e = c
	f = 66
	g = A
	goto b
d:
	z = Fn1785(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if z != 0 {
		c = z
		goto e
	}
	d = 524298
	e = 0
	f = 57
	g = s
	goto b
j:
	w = *I(p.Add(a, v(u(b))+12))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = N
	x = 0
	O = *I(p.Add(a, u(w)))
	y = Fn1771(m, x, b+24, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if y != 0 {
		c = y
		goto e
	}
	d = 104
	e = 0
	f = 51
	g = x
	goto b
a:
	return 0
m:
	B = Fn1027(m, h, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = B
	if B != 0 {
		goto l
	}
	d = 108
	e = c
	f = 71
	g = h
	goto b
}
func Fn1920(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, C, D, w, E, F, l, o, G, x, n, b, H, J, y, K i
	var L, c, N, z, q, O, r, P, Q, R, S, d, e, f, g, T i
	var U, s, V, h, j, k, W, X, A i
	if l0 == 0 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if t != 0 {
		goto f
	}
e:
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 526736, 61, 321082)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 16, 786690, w, w)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 0
f:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if F&2 != 0 {
		A = 1
		goto g
	}
	l = 0
	if l1 != 0 {
		n = l1
		b = l
		goto d
	}
	o = Fn1417(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if o != 0 {
		n = o
		b = o
		goto d
	}
	x = 0
	d = 524291
	e = 72
	f = x
	g = x
b:
	Fn2571(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn2573(m, 526736, e, 321082)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 16, d, s, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	h = f
	j = s
	k = g
c:
	Fn1420(m, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2033(m, k)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = j
g:
	return A
a:
	return 0
d:
	H = Fn2059(m, l0, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		d = 118
		e = 79
		f = b
		g = l
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if y == 0 {
		d = 113
		e = 85
		f = b
		g = l
		goto b
	}
	K = Fn2067(m, l0, y, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if !(1 <= K) {
		d = 107
		e = 89
		f = b
		g = l
		goto b
	}
	c = Fn2036(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if c == 0 {
		z = 0
		h = b
		j = z
		k = z
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if q == 0 {
		h = b
		j = 0
		k = c
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if base.B2i32(O == 0) != 0 {
		d = 128
		e = 100
		f = b
		g = c
		goto b
	}
	r = 0
	P = Fn2073(m, l0, c, q, r, r, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		h = b
		j = r
		k = c
		goto c
	}
	R = Fn2069(m, l0, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		h = b
		j = 1
		k = c
		goto c
	}
	d = 122
	e = 107
	f = b
	g = c
	goto b
}
func Fn2409(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ao, h, ap, aq, O, P, ar, as, at, au, av, t, Q, R, f, w i
	var aw, ax, ay, l, az, aA, aB, x, aC, aD, e, aE, aF, aG, aH, aI i
	var T, U, n, y, aJ, z, aK, V, W, aL, X, aM, o, A, aN, C i
	var aO, Y, Z, aP, aa, aQ, aR, q, D, aS, E, aT, ab, ac, aU, ad i
	var F, aV, G, H, ae, r, af, ag, K, d, k, ah, g, c, s, aW i
	var ai, aj, aX, aY, ak, aZ, a0, a1, a2, a3, a4, L, N, al, am, an i
	var a5, a6, a7, a8, a9, ba, bb, bc i
	var bd, be j
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	if ao != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	ap = Fn2373(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	O = Fn3953(m, ap)
	a = m.M
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if P == 0 {
		goto p
	}
	ar = *I(p.Add(a, v(u(l1))+4))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 4)))
	at = m.T0[P].(func(*base.Module, i, i) i)(m, O, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
p:
	if h != 0 {
		goto q
	}
	t = -1
r:
	Q = 0
	if Q < t {
		goto s
	}
	R = Q
t:
	f = 0
u:
	if R == f {
		goto b
	}
	w = 0
	if h == w {
		l = w
		goto d
	}
	if f < 0 {
		l = w
		goto d
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if aw <= f {
		l = 0
		goto d
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+f<<2)), 0, 4)))
	l = ay
d:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	aA = *I(p.Add(a, v(u(l0))+4))
	if az != aA {
		goto i
	}
	aB = *I(p.Add(a, v(u(l0))+24))
	x = m.T0[aB].(func(*base.Module, i) i)(m, O)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if x != 0 {
		goto v
	}
	aD = 1
	*B(p.Add(a, v(u(l1))+24)) = b(aD)
	return
b:
	return
a:
	return
q:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	t = av
	goto r
s:
	R = t
	goto t
i:
	bc = i(*B(p.Add(a, v(u(l1))+24)))
	if bc == 0 {
		f = f + 1
		goto u
	}
	goto b
v:
	e = Fn2345(m, l0, x)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if e != 0 {
		goto w
	}
	aF = *I(p.Add(a, v(u(l0))+28))
	m.T0[aF].(func(*base.Module, i))(m, x)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 1
	*B(p.Add(a, v(u(l1))+24)) = b(aH)
	return
w:
	aI = *I(p.Add(a, v(u(l1))+4))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	if T == 0 {
		goto e
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if U == 0 {
		goto e
	}
	n = U
	y = T
x:
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	z = Fn3556(m, aJ)
	a = m.M
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	V = Fn3556(m, aK)
	a = m.M
	if z != V {
		X = V
		goto y
	}
	W = 1
	aL = i(*B(p.Add(a, u(n))))
	if aL != 0 {
		n = n + W
		y = y + W
		goto x
	}
	X = z
y:
	if z-X == 0 {
		goto e
	}
	aM = *I(p.Add(a, v(u(e))+8))
	o = aM
	A = 831768
z:
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	C = Fn3556(m, aN)
	a = m.M
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	Y = Fn3556(m, aO)
	a = m.M
	if C != Y {
		aa = Y
		goto A
	}
	Z = 1
	aP = i(*B(p.Add(a, u(o))))
	if aP != 0 {
		o = o + Z
		A = A + Z
		goto z
	}
	aa = C
A:
	if C-aa != 0 {
		goto f
	}
	aQ = *I(p.Add(a, v(u(l1))+4))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	q = aR
	D = 865851
B:
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	E = Fn3556(m, aS)
	a = m.M
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	ab = Fn3556(m, aT)
	a = m.M
	if E != ab {
		ad = ab
		goto C
	}
	ac = 1
	aU = i(*B(p.Add(a, u(q))))
	if aU != 0 {
		q = q + ac
		D = D + ac
		goto B
	}
	ad = E
C:
	if E-ad != 0 {
		goto f
	}
e:
	F = Fn2375(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l1))+28))
	if G == 0 {
		goto g
	}
	if F == 0 {
		goto g
	}
	H = 0
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	r = H
	af = H
	ag = H
D:
	K = F + 8 + r*24
	d = af
	k = ag
E:
	if ae < k {
		goto F
	}
	ah = ae
G:
	g = k
	c = G + k*24
H:
	if ah == g {
		N = d
		goto j
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	if s != 2 {
		goto I
	}
	g = g + 1
	c = c + 24
	goto H
f:
	Fn2346(m, e)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto i
g:
	a5 = *I(p.Add(a, v(u(l1))+4))
	a6 = Fn2350(m, a5, e)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto J
	}
	Fn2346(m, e)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = 1
	*B(p.Add(a, v(u(l1))+24)) = b(a9)
	return
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = N
	if N < 0 {
		goto f
	}
	goto g
k:
	r = r + 1
	af = am
	ag = an
	goto D
l:
	am = al
	an = g + 1
	goto k
j:
	goto K
L:
	N = -1
	goto j
F:
	ah = k
	goto G
I:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if aW <= r {
		goto m
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if aj < ai {
		am = d
		an = g
		goto k
	}
	if ai != aj {
		goto m
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if aX != aY {
		ak = 1
		goto M
	}
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	be = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 8)))
	ak = base.B2i32(bd != be)
M:
	if s != ak {
		goto N
	}
	al = d + 1
	goto l
h:
	goto L
m:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	switch a0 {
	case 0:
		goto O
	default:
	case 2:
		goto P
	}
n:
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 1))))
	if a4&1 == 0 {
		goto h
	}
	L = d
o:
	d = L
	k = g + 1
	goto E
N:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 1))))
	if aZ&1 != 0 {
		al = d
		goto l
	}
	goto h
c:
	L = d + 1
	goto o
O:
	switch s {
	case 0:
		goto Q
	case 1:
		goto R
	default:
		goto c
	}
P:
	if s == 1 {
		goto c
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 1))))
	if a1&1 == 0 {
		goto h
	}
	L = d
	goto o
Q:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	if a3 != 2 {
		goto n
	}
	goto c
R:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	if a2 != 2 {
		goto c
	}
	goto n
J:
	ba = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = ba + 1
	return
}
func Fn2617(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, q, c, r, d, s, f, t, j, w, x, g, y, z, A, C i
	var h, D, E, k, F, G, H, J, K, L, l, n, N, O, P, Q i
	var o, R, S, T, b, U i
	_ = N
	e = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = e
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r == e {
		b = e
		goto b
	}
	d = Fn2834(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d < 0 {
		b = 0
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 4)))
	if t == 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 84, 4)))
	if j != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 522186, 459, 38177)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 6, 188, g, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = g
b:
	m.G0 = c + 16
	return b
e:
	Fn3552(m, 910003, 522186, 485)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	if 65 <= u(d) {
		goto e
	}
	J = *I(p.Add(a, v(u(f))+28))
	K = m.T0[J].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if l2 == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
f:
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 4)))
	if n == 0 {
		o = l
		goto g
	}
	N = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = P | 2
	Q = *I(p.Add(a, v(u(l0))+4))
	o = Q
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	Fn3737(m, R, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	b = K
	goto b
d:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 13, 1))))
	if z&8 == 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 522186, 464, 38177)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 6, 188, h, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = h
	goto b
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	k = m.T0[j].(func(*base.Module, i, i, i, i) i)(m, E, l1, c+12, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = G | 2048
	if l2 == 0 {
		b = k
		goto b
	}
	H = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = H
	b = k
	goto b
}
func Fn2709(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, t, d, w, e, x, l, g, y, z, A, b, n, B, C i
	var D, E, F, o, G, H, K, L, q, N, O, P, Q, r, R, S i
	var T, U, h, V, W, X, Y, Z, aa, k, ab, f i
	var ac j
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = Fn1530(m, l1, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	e = 0
g:
	if d != 0 {
		goto h
	}
	l = -1
i:
	if l <= e {
		f = 1
		goto b
	}
	g = 0
	if d == g {
		b = g
		goto c
	}
	if e < 0 {
		b = g
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if y <= e {
		b = 0
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+e<<2)), 0, 4)))
	b = A
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	B = Fn9471(m, n, 428110)
	a = m.M
	if B != 0 {
		goto j
	}
	C = Fn5301(m, b, c+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	o = 0
	G = Fn2762(m, E, base.B2i32(o < F), o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn2573(m, 528614, 51, 85970)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 6, 209, q, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	f = 0
b:
	m.G0 = c + 16
	return f
f:
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 528614, 33, 85970)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 6, 165, k, k)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		f = k
		goto b
	}
a:
	return 0
k:
	Fn2571(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2573(m, 528614, 61, 85970)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ac
	Fn2574(m, 6, 169, 173452, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = x
	goto i
e:
	e = e + 1
	goto g
j:
	O = Fn9471(m, n, 155249)
	a = m.M
	if O != 0 {
		goto k
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	r = 0
	R = Fn2759(m, P, Q, r, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn2573(m, 528614, 57, 85970)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 6, 209, h, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = h
	goto b
}
func Fn3276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, D, b, d, E, F, G, k, q, H, r, e, f, K, L, N i
	var s, l, t, O, w, P, Q, g, x, n, o, y, R, z, S, T i
	var A, U, B, V, W, c i
	var C, X, Y j
	h = 0
	D = m.G0
	b = D - 2128
	m.G0 = b
	if l1 == h {
		c = h
		goto a
	}
	if l2 == 0 {
		c = h
		goto a
	}
	base.MemoryFill(m, b+32, i(0), i(2048))
	d = b + 2080
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = -1
	*I(p.Add(a, v(u(d))+12)) = 2048
	*I(p.Add(a, v(u(d))+8)) = b + 32
	*I(p.Add(a, v(u(d))+4)) = 2
	*I(p.Add(a, u(d))) = l1
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = C
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+2116)), 0, 4))) = E
	X = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+2108)), 0, 8))) = X
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 2100, 8))) = Y
	F = Fn3266(m, l0, b+2080)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		s = 0
		l = 0
		goto c
	}
	k = 0
	q = b + 2080
	if q != 0 {
		goto d
	}
	r = 0
e:
	if r == 0 {
		c = k
		goto a
	}
	e = *I(p.Add(a, v(u(b))+2096))
	if e == 0 {
		c = k
		goto a
	}
	f = Fn3731(m, e, 531237, 2243)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if f == 0 {
		c = k
		goto a
	}
	*I(p.Add(a, v(u(b))+2092)) = e
	*I(p.Add(a, v(u(b))+2088)) = f
	L = Fn3266(m, l0, b+2080)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		s = e
		l = f
		goto c
	}
	x = e
	n = 0
	o = f
f:
	y = b + 2080
	if y != 0 {
		goto g
	}
	z = 0
h:
	if z == 0 {
		goto i
	}
	Fn3736(m, o, x, 531237, 2259)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	c = n
a:
	m.G0 = b + 2128
	return c
j:
	A = b + 2080
	if A != 0 {
		goto k
	}
	B = 0
l:
	if B == 0 {
		c = g
		goto a
	}
	V = *I(p.Add(a, v(u(b))+2092))
	Fn3737(m, b+32, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	c = g
	goto a
c:
	t = b + 2080
	if t != 0 {
		goto m
	}
	w = 0
n:
	if w != 0 {
		goto o
	}
	g = 0
p:
	if l == 0 {
		goto j
	}
	x = s
	n = g
	o = l
	goto f
b:
	return 0
d:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	r = base.B2i32(H != -1)
	goto e
o:
	P = Fn3853(m, b+2080, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	g = P
	goto p
m:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	w = base.B2i32(O != -1)
	goto n
i:
	Fn3734(m, o, 531237, 2261)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	c = n
	goto a
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	z = base.B2i32(R != -1)
	goto h
k:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	B = base.B2i32(U != -1)
	goto l
}
func Fn4943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, r, s, t, h, w, x, y, z, A, C, c, D, e, E i
	var F, k, l, G, H, d, K, n, L, N, O, P, Q, f i
	var o, g j
	_, _, _ = w, A, D
	q = m.G0
	b = q - 96
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if r != 0 {
		goto e
	}
	s = Fn1278(m, l0, 1410969)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s < 1 {
		goto f
	}
	h = 0
g:
	f = h
d:
	m.G0 = b + 96
	return f
e:
	w = Fn2576(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn1017(m, b+88, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn2578(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if y == 0 {
		goto h
	}
	D = base.B2i32(c == 258)
	if c == 258 {
		goto i
	}
	e = 9359917
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 4))) = e
	o = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8)))
	if c == 258 {
		goto k
	}
	g = o
l:
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = g
	*I(p.Add(a, v(u(b))+48)) = e
	*J(p.Add(a, v(u(b))+56)) = g
	E = Fn1302(m, l0, 1411565, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if 1 <= E {
		goto b
	}
c:
	f = -1
	goto d
a:
	return 0
f:
	h = -1
	goto g
b:
	f = 0
	goto d
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = l2
	k = 9359917
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = k
	if c == 258 {
		goto m
	}
	l = k
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = l
	G = Fn1302(m, l0, 172616, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G < 1 {
		goto c
	}
	d = 0
o:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+d)), 0, 1))))
	L = *I(p.Add(a, u(l1)))
	if L+-1 <= d {
		goto p
	}
	*I(p.Add(a, v(u(b))+4)) = 58
	*I(p.Add(a, u(b))) = n
	N = Fn1302(m, l0, 532472, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N < 1 {
		goto c
	}
	d = d + 1
	goto o
i:
	e = 1409390
	goto j
k:
	g = 0 - o
	goto l
m:
	l = 1430383
	goto n
p:
	*I(p.Add(a, v(u(b))+16)) = n
	P = Fn1302(m, l0, 39984, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P < 1 {
		goto c
	}
	goto b
	goto b
}
func Fn5170(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, c, b, ab, D, E, F, h, G, H, ac, j, J, k, l, n i
	var o, K, ad, q, L, ae, r, N, s, t, w, O, P, af, ag, Q i
	var R, S, T, U, ah, V, f, ai, x, aj, ak, al, am, y, z, an i
	var A, ao, W, ap, e, X, aq, Y, B, C, ar, as, at, g, Z, au i
	var d i
	aa = m.G0
	c = aa - 16
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if b != 0 {
		goto f
	}
	h = 0
g:
	G = 1
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if H != 0 {
		goto h
	}
	j = -1
i:
	J = 0
	if J < j {
		goto j
	}
	k = J
k:
	l = 0
	if l < h {
		goto l
	}
	n = l
m:
	o = n + k
	if base.B2i32(k < l)^base.B2i32(o < n) != 0 {
		d = G
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if K != 0 {
		goto n
	}
	q = -1
o:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if L != 0 {
		goto p
	}
	r = -1
q:
	N = 0
	if N < r {
		goto r
	}
	s = N
s:
	t = 0
	if t < q {
		goto t
	}
	w = t
u:
	O = w + s
	if base.B2i32(s < t)^base.B2i32(O < w) != 0 {
		d = G
		goto a
	}
	P = 1
	if o < P {
		goto v
	}
	af = base.I32_div_u_s(i(1048576), o)
	if af < O {
		d = P
		goto a
	}
v:
	if b != 0 {
		goto w
	}
	T = 0
x:
	if T < 1 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b
	*I(p.Add(a, v(u(c))+8)) = 4
	U = Fn5171(m, c+8, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if U != 0 {
		d = U
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = 1
	V = -1
y:
	f = Fn5549(m, b, 48, V)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if f == -1 {
		goto d
	}
	if b != 0 {
		goto z
	}
	z = 0
A:
	if z != 0 {
		goto B
	}
	A = 0
C:
	*I(p.Add(a, v(u(c))+12)) = A
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if ao == 22 {
		goto D
	}
	d = 53
a:
	m.G0 = c + 16
	return d
f:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	D = Fn4797(m, ab)
	a = m.M
	E = 0
	if E < D {
		goto E
	}
	F = E
F:
	h = F
	goto g
E:
	F = D
	goto F
h:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	j = ac
	goto i
j:
	k = j
	goto k
l:
	n = h
	goto m
n:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	q = ad
	goto o
p:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	r = ae
	goto q
r:
	s = r
	goto s
t:
	w = q
	goto u
d:
	e = 0
G:
	X = *I(p.Add(a, v(u(l0))+164))
	if X != 0 {
		goto H
	}
	Y = -1
I:
	if e < Y {
		goto J
	}
	d = 0
	goto a
w:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Q = Fn4797(m, ag)
	a = m.M
	R = 0
	if R < Q {
		goto K
	}
	S = R
L:
	T = S
	goto x
K:
	S = Q
	goto L
b:
	return 0
z:
	x = 0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	ak = Fn4797(m, aj)
	a = m.M
	if f < x {
		y = x
		goto e
	}
	if ak <= f {
		y = x
		goto e
	}
	al = *I(p.Add(a, u(b)))
	am = Fn4798(m, al, f)
	a = m.M
	y = am
e:
	z = y
	goto A
B:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	A = an
	goto C
D:
	W = Fn5171(m, c+8, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if W == 0 {
		V = f
		goto y
	}
	d = W
	goto a
M:
	d = Z
	goto a
J:
	B = *I(p.Add(a, v(u(l0))+164))
	C = 0
	if B == C {
		g = C
		goto c
	}
	if e < 0 {
		g = C
		goto c
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if ar <= e {
		g = 0
		goto c
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as+e<<2)), 0, 4)))
	g = at
c:
	Z = Fn5171(m, g, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if Z == 0 {
		e = e + 1
		goto G
	}
	goto M
H:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Y = aq
	goto I
}
func Fn6065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, e, F, Q, f, R, S, T, w, g, G, U, h, V, W, X i
	var x, j, H, Y, c, Z, aa, ab, ac, ad, ae, y, k, J, af, d i
	var K, ag, ah, ai, aj, ak, al, z, l, L, am, n, an, ao, ap, A i
	var o, N, aq, q, ar, as, at, O, C, r, P, au, s, av, aw, ax i
	var ay, b, az, aA, D, aB, E i
	t = 0
	if l1 == t {
		f = t
		goto e
	}
	e = l1
q:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if F == 0 {
		f = t
		goto e
	}
	Q = Fn9471(m, 294005, F)
	a = m.M
	if Q != 0 {
		goto r
	}
	f = e
e:
	if f == 0 {
		goto f
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	S = Fn3848(m, f, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto f
	}
	b = 605
b:
	Fn2571(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn2573(m, 525066, b, 133119)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	D = 0
	Fn2574(m, 57, 104, D, D)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	E = D
g:
	return E
f:
	w = 0
	if l1 == w {
		h = w
		goto h
	}
	g = l1
s:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if G == 0 {
		h = w
		goto h
	}
	U = Fn9471(m, 354523, G)
	a = m.M
	if U != 0 {
		goto t
	}
	h = g
h:
	if h == 0 {
		goto i
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
	W = Fn3832(m, h, V&1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto i
	}
	b = 610
	goto b
r:
	e = e + 20
	goto q
a:
	return 0
i:
	x = 0
	if l1 == x {
		c = x
		goto j
	}
	j = l1
u:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if H == 0 {
		c = x
		goto j
	}
	Y = Fn9471(m, 43553, H)
	a = m.M
	if Y != 0 {
		goto v
	}
	c = j
j:
	if c == 0 {
		goto c
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	aa = Fn3869(m, c, l0, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto c
	}
	ac = *I(p.Add(a, v(u(l0))+64))
	ad = Fn3861(m, c, l0, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto c
	}
	b = 617
	goto b
t:
	g = g + 20
	goto s
c:
	y = 0
	if l1 == y {
		d = y
		goto k
	}
	k = l1
w:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if J == 0 {
		d = y
		goto k
	}
	af = Fn9471(m, 43499, J)
	a = m.M
	if af != 0 {
		goto x
	}
	d = k
k:
	if d == 0 {
		goto d
	}
	K = l0 + 32
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	ah = Fn3869(m, d, K, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto d
	}
	aj = *I(p.Add(a, v(u(l0))+64))
	ak = Fn3861(m, d, K, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto d
	}
	b = 624
	goto b
v:
	j = j + 20
	goto u
d:
	z = 0
	if l1 == z {
		n = z
		goto l
	}
	l = l1
y:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if L == 0 {
		n = z
		goto l
	}
	am = Fn9471(m, 298618, L)
	a = m.M
	if am != 0 {
		goto z
	}
	n = l
l:
	if n == 0 {
		goto m
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	ao = Fn3832(m, n, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto m
	}
	b = 629
	goto b
x:
	k = k + 20
	goto w
m:
	A = 0
	if l1 == A {
		q = A
		goto n
	}
	o = l1
A:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if N == 0 {
		q = A
		goto n
	}
	aq = Fn9471(m, 293991, N)
	a = m.M
	if aq != 0 {
		goto B
	}
	q = o
n:
	if q == 0 {
		goto o
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	as = Fn3848(m, q, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto o
	}
	b = 634
	goto b
z:
	l = l + 20
	goto y
o:
	O = 1
	C = 0
	if l1 == C {
		s = C
		goto p
	}
	r = l1
C:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if P == 0 {
		s = C
		goto p
	}
	au = Fn9471(m, 519982, P)
	a = m.M
	if au != 0 {
		goto D
	}
	s = r
p:
	if s == 0 {
		E = O
		goto g
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	ax = Fn3869(m, s, av, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		E = O
		goto g
	}
	b = 640
	goto b
B:
	o = o + 20
	goto A
D:
	r = r + 20
	goto C
}
func Fn8730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, j, L, k, l, c, n, o, q, r, d, e, N, s, t, w i
	var x, O, P, Q, R, S, T, U, V, W, y, f, z, A, C, D i
	var g, h, X, E, F, G, J, Y, Z, aa, ab, ac, ad, ae, af, ag i
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 2))))
	j = 26
	if u(K<<(uint(j)%32)>>(uint(j)%32)) < u(l2+l3) {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	k = 1
	*I(p.Add(a, v(u(l1))+20)) = L + k
	l = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, v(u(l1))+4))
	n = c + k
	o = *I(p.Add(a, v(u(l1))+8))
	if u(n) <= u(o) {
		t = c
		w = l
		x = n
		goto d
	}
	q = o << 1
	r = c + 993
	if u(r) < u(q) {
		goto e
	}
	d = r
f:
	*I(p.Add(a, v(u(l1))+8)) = d
	e = Fn9061(m, l, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = e
	if e == 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(l1))+4))
	t = s
	w = e
	x = s + 1
d:
	*I(p.Add(a, v(u(l1))+4)) = x
	O = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(w+t)), 0, 1))) = b(O)
	P = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	m.T0[Q].(func(*base.Module, i, i))(m, l0, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = i(*H(p.Add(a, v(u(l0))+5)))
	if S&192 == 64 {
		goto g
	}
	T = *I(p.Add(a, u(l0)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	m.T0[U].(func(*base.Module, i, i))(m, l0, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
g:
	W = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = W + -1
	y = *I(p.Add(a, u(l1)))
	f = *I(p.Add(a, v(u(l1))+4))
	z = f + 1
	A = *I(p.Add(a, v(u(l1))+8))
	if u(z) <= u(A) {
		F = y
		G = z
		J = f
		goto h
	}
	C = A << 1
	D = f + 993
	if u(D) < u(C) {
		goto i
	}
	g = D
j:
	*I(p.Add(a, v(u(l1))+8)) = g
	h = Fn9061(m, y, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = h
	if h == 0 {
		goto b
	}
	E = *I(p.Add(a, v(u(l1))+4))
	F = h
	G = E + 1
	J = E
h:
	*I(p.Add(a, v(u(l1))+4)) = G
	Y = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(F+J)), 0, 1))) = b(Y)
	return
b:
	Fn9185(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 4)))
	m.T0[aa].(func(*base.Module, i, i))(m, l0, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = i(*H(p.Add(a, v(u(l0))+5)))
	if ac&192 == 64 {
		goto k
	}
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 20, 4)))
	m.T0[ae].(func(*base.Module, i, i))(m, l0, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
k:
	return
e:
	d = q
	goto f
a:
	return
i:
	g = C
	goto j
}
func Fn8896(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, o, q, r, d, e, T, U, s, t, w, V, W, X, f i
	var x, Y, y, z, A, C, D, g, h, Z, E, F, G, H, aa, ab i
	var ac, J, j, K, L, N, O, k, l, ad, P, Q, R, S, ae, af i
	_ = V
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(c+5) <= u(o) {
		s = n
		t = c
		goto c
	}
	q = o << 1
	r = c + 997
	if u(r) < u(q) {
		goto d
	}
	d = r
e:
	*I(p.Add(a, v(u(l1))+8)) = d
	e = Fn9061(m, n, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = e
	if e == 0 {
		goto b
	}
	U = *I(p.Add(a, v(u(l1))+4))
	s = e
	t = U
c:
	w = s + t
	V = 0
	W = *I(p.Add(a, base.MemoryEA(m, 0, 40297, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = W
	X = i(*B(p.Add(a, base.MemoryEA(m, 0, 40301, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(w+4)), 0, 1))) = b(X)
	f = *I(p.Add(a, v(u(l1))+4))
	x = f + 5
	*I(p.Add(a, v(u(l1))+4)) = x
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l1))+20)) = Y + 1
	y = *I(p.Add(a, u(l1)))
	z = f + 6
	A = *I(p.Add(a, v(u(l1))+8))
	if u(z) <= u(A) {
		F = y
		G = x
		H = z
		goto f
	}
	C = A << 1
	D = f + 998
	if u(D) < u(C) {
		goto g
	}
	g = D
h:
	*I(p.Add(a, v(u(l1))+8)) = g
	h = Fn9061(m, y, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = h
	if h == 0 {
		goto b
	}
	E = *I(p.Add(a, v(u(l1))+4))
	F = h
	G = E
	H = E + 1
f:
	*I(p.Add(a, v(u(l1))+4)) = H
	aa = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(F+G)), 0, 1))) = b(aa)
	Fn8741(m, l0+8, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = ac + -1
	J = *I(p.Add(a, u(l1)))
	j = *I(p.Add(a, v(u(l1))+4))
	K = j + 1
	L = *I(p.Add(a, v(u(l1))+8))
	if u(K) <= u(L) {
		Q = J
		R = j
		S = K
		goto i
	}
	N = L << 1
	O = j + 993
	if u(O) < u(N) {
		goto j
	}
	k = O
k:
	*I(p.Add(a, v(u(l1))+8)) = k
	l = Fn9061(m, J, k)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = l
	if l == 0 {
		goto b
	}
	P = *I(p.Add(a, v(u(l1))+4))
	Q = l
	R = P
	S = P + 1
i:
	*I(p.Add(a, v(u(l1))+4)) = S
	ae = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(Q+R)), 0, 1))) = b(ae)
	return
b:
	Fn9185(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = q
	goto e
a:
	return
g:
	g = C
	goto h
j:
	k = N
	goto k
}
func Fn9750(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, aa, c, o, ab, q, ac, ad, y, ae, af, ag, ah, z, ai, aj i
	var A, r, C, D, j, E, F, G, f, s, H, ak, al, J, e, K i
	var L, am, N, O, an, ao, ap, P, Q, t, g, w, h, R, S, T i
	var U, l, n, V, W, aq, X, Y, Z, ar, as, at, au, av, d i
	x = 0
	aa = m.G0
	c = aa - 1024
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17707672, 4)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if ab == x {
		goto c
	}
	q = Fn9478(m, o)
	a = m.M
	ac = Fn9478(m, l0)
	a = m.M
	if 511 < u(ac) {
		d = x
		goto a
	}
	ad = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 112, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 32, 4)))
	ag = m.T0[af].(func(*base.Module, i, i, i) i)(m, y, o, 878768)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag == 0 {
		d = ad
		goto a
	}
	z = 0
	ai = Fn52236(m, c+512, l0, z)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai == 0 {
		goto g
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if A == 0 {
		d = z
		goto a
	}
	r = l0
	C = 0
	D = A
h:
	if D&255 == 47 {
		goto i
	}
	j = C
j:
	E = r + 1
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if F != 0 {
		r = E
		C = j
		D = F
		goto h
	}
	G = 0
	if j != 0 {
		goto k
	}
	f = G
l:
	if 511 < f {
		d = G
		goto a
	}
	if f == 0 {
		goto m
	}
	base.MemoryCopy(m, c, l0, f)
m:
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 1))) = b(s)
	if f == s {
		d = s
		goto a
	}
	H = 0
	ak = Fn52236(m, c+512, c, H)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak != 0 {
		d = H
		goto a
	}
g:
	J = c + 512
	e = 0
n:
	K = c + e
	if c+1022-J == e {
		goto o
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(J+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(L)
	if L != 0 {
		e = e + 1
		goto n
	}
p:
	if e == 0 {
		goto e
	}
	N = c + e
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N+-1)), 0, 1))))
	if O == 0 {
		goto f
	}
	if O == 47 {
		goto f
	}
	an = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(an)
	ao = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(N+1)), 0, 1))) = b(ao)
e:
	ap = i(*B(p.Add(a, k[0])))
	if ap != 0 {
		goto q
	}
	P = *I(p.Add(a, k[1]))
	if q != 0 {
		goto r
	}
	X = 0
s:
	if X == 0 {
		goto c
	}
	d = 0
a:
	m.G0 = c + 1024
	return d
c:
	d = 1
	goto a
b:
	return 0
i:
	j = r
	goto j
k:
	f = j - l0 + 1
	goto l
o:
	am = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 1))) = b(am)
	goto p
f:
	goto e
q:
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 1))) = b(Y)
	Z = *I(p.Add(a, k[2]))
	ar = *I(p.Add(a, k[1]))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 112, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 32, 4)))
	au = m.T0[at].(func(*base.Module, i, i, i) i)(m, Z, c, ar)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au != 0 {
		d = Y
		goto a
	}
	goto c
r:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if Q != 0 {
		goto t
	}
	V = c
	W = 0
u:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	X = W - aq
	goto s
t:
	t = P + 1
	g = c
	w = q + -1
	h = Q
v:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if h&255 != R {
		l = g
		n = h
		goto d
	}
	if R == 0 {
		l = g
		n = h
		goto d
	}
	if w == 0 {
		l = g
		n = h
		goto d
	}
	S = 1
	T = g + S
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if U != 0 {
		t = t + S
		g = T
		w = w + -1
		h = U
		goto v
	}
	l = T
	n = 0
d:
	V = l
	W = n & 255
	goto u
}
func Fn9980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, F, G, H, K, y, L, n, o, z, q, r, s, t, d i
	var w, x, c, e, A, f, g i
	var h, k, l, C, D j
	E = m.G0
	b = E - 16
	m.G0 = b
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if F != 0 {
		goto f
	}
	g = 0
b:
	m.G0 = b + 16
	return g
f:
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	m.T0[H].(func(*base.Module, i, i, i))(m, l0, l1, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	y = 0
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	if L != 0 {
		g = y
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	o = *I(p.Add(a, v(u(l0))+8))
	if o == 0 {
		c = n
		goto h
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 1))))
	h = *J(p.Add(a, u(b)))
	q = o
	r = n
i:
	s = i(u(q) >> 1)
	t = r + s<<4
	k = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 1))))
	if d == z {
		goto j
	}
	if d == 0 {
		goto k
	}
	if k < 0 {
		goto a
	}
k:
	if z&base.B2i32(h < 0) == 0 {
		goto l
	}
	if d != 0 {
		goto a
	}
c:
	w = q + (s ^ -1)
	x = t + 16
m:
	if w != 0 {
		q = w
		r = x
		goto i
	}
	c = x
h:
	if c == n+o<<4 {
		g = y
		goto b
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if e == A {
		goto n
	}
	if e == 0 {
		goto o
	}
	if l < 0 {
		goto p
	}
o:
	C = *J(p.Add(a, u(c)))
	if A == 0 {
		goto e
	}
	if -1 < C {
		goto e
	}
p:
	f = e ^ 1
d:
	g = f ^ 1
	goto b
g:
	return 0
a:
	w = s
	x = r
	goto m
j:
	if d == 0 {
		goto q
	}
	if v(h) <= v(k) {
		goto a
	}
	goto c
l:
	if h <= k {
		goto a
	}
	goto c
q:
	if h <= k {
		goto a
	}
	goto c
n:
	D = *J(p.Add(a, u(c)))
	if e == 0 {
		goto r
	}
	f = base.B2i32(v(l) < v(D))
	goto d
e:
	f = base.B2i32(l < C)
	goto d
r:
	f = base.B2i32(l < D)
	goto d
}
func Fn10078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var z, b, e, n, o, f, A, B, q, r, s, C, D, g, t, E i
	var c, w, h, F, G, H, d, K, x, L, N, O, k, y, P, Q i
	var l i
	var R, S, T j
	z = m.G0
	b = z - 48
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	n = 1
	o = l0 + e>>(uint(n)%32)
	f = *I(p.Add(a, u(l1)))
	if e&n == 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A+f)), 0, 4)))
	q = B
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	s = *I(p.Add(a, u(l3)))
	C = m.T0[q].(func(*base.Module, i, i) i)(m, o, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		l = l0
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if t == 0 {
		goto e
	}
	E = m.G1
	c = t
	w = g
	h = g + 4
f:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = F
	*I(p.Add(a, v(u(b))+40)) = e
	*I(p.Add(a, v(u(b))+36)) = f
	*I(p.Add(a, v(u(b))+32)) = r
	*I(p.Add(a, v(u(b))+28)) = s
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 308, 4)))
	R = *J(p.Add(a, v(u(b))+28))
	*J(p.Add(a, v(u(b))+8)) = R
	S = *J(p.Add(a, v(u(b))+36))
	*J(p.Add(a, v(u(b))+16)) = S
	d = m.T0[H].(func(*base.Module, i, i, i, i, i) i)(m, c, b+16, b+44, b+8, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	if d == c {
		goto h
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 5884, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 4)))
	if N == 3 {
		goto i
	}
	Fn24138(m, x, h, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = d
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if y != 0 {
		c = y
		w = k
		h = k + 4
		goto f
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = r
	*I(p.Add(a, v(u(b))+36)) = s
	T = *J(p.Add(a, v(u(b))+36))
	*J(p.Add(a, u(b))) = T
	P = Fn12012(m, l0, b, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = P
b:
	m.G0 = b + 48
	return l
c:
	q = f
	goto d
a:
	return 0
g:
	l = 0
	goto b
}
func Fn10430(m *base.Module, l0 int32) {
	a := m.M
	var l, c, n, o, d, q, r, e, s, t, f, w, x, g, y, z i
	var h, A, C, j, D, E, k, F i
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 1))))
	if l != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+468)) = c
		*B(p.Add(a, v(u(l0))+472)) = b(c)
		n = *I(p.Add(a, v(u(l0))+456))
		Fn9058(m, n)
		a = m.M
		*J(p.Add(a, v(u(l0))+456)) = 0
	}
	o = i(*B(p.Add(a, v(u(l0))+452)))
	if o != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+448)) = d
		*B(p.Add(a, v(u(l0))+452)) = b(d)
		q = *I(p.Add(a, v(u(l0))+436))
		Fn9058(m, q)
		a = m.M
		*J(p.Add(a, v(u(l0))+436)) = 0
	}
	r = i(*B(p.Add(a, v(u(l0))+352)))
	if r != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+348)) = e
		*B(p.Add(a, v(u(l0))+352)) = b(e)
		s = *I(p.Add(a, v(u(l0))+336))
		Fn9058(m, s)
		a = m.M
		*J(p.Add(a, v(u(l0))+336)) = 0
	}
	t = i(*B(p.Add(a, v(u(l0))+332)))
	if t != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+328)) = f
		*B(p.Add(a, v(u(l0))+332)) = b(f)
		w = *I(p.Add(a, v(u(l0))+316))
		Fn9058(m, w)
		a = m.M
		*J(p.Add(a, v(u(l0))+316)) = 0
	}
	x = i(*B(p.Add(a, v(u(l0))+236)))
	if x != 1 {
	} else {
		g = 0
		*I(p.Add(a, v(u(l0))+232)) = g
		*B(p.Add(a, v(u(l0))+236)) = b(g)
		y = *I(p.Add(a, v(u(l0))+220))
		Fn9058(m, y)
		a = m.M
		*J(p.Add(a, v(u(l0))+220)) = 0
	}
	z = i(*B(p.Add(a, v(u(l0))+216)))
	if z != 1 {
	} else {
		h = 0
		*I(p.Add(a, v(u(l0))+212)) = h
		*B(p.Add(a, v(u(l0))+216)) = b(h)
		A = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, A)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	C = i(*B(p.Add(a, v(u(l0))+196)))
	if C != 1 {
	} else {
		j = 0
		*I(p.Add(a, v(u(l0))+192)) = j
		*B(p.Add(a, v(u(l0))+196)) = b(j)
		D = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, D)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	E = i(*B(p.Add(a, v(u(l0))+40)))
	if E != 1 {
	} else {
		k = 0
		*I(p.Add(a, v(u(l0))+36)) = k
		*B(p.Add(a, v(u(l0))+40)) = b(k)
		F = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, F)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return
}
func Fn11020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, n, c, g, o, q, r, h, s, t, w, x, k, y, z, A i
	var C, D, E, d, F, G, H, J, l, K, L, N, O, P, e, Q i
	var R, S i
	var T, U j
	f = 0
	n = m.G0
	c = n - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = f
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(g)
	*B(p.Add(a, v(u(c))+20)) = b(g)
	*I(p.Add(a, v(u(c))+16)) = f
	o = Fn11016(m, l0, c+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 16044356
	*I(p.Add(a, v(u(c))+12)) = 9780912
	*I(p.Add(a, v(u(c))+8)) = 5069
	*I(p.Add(a, u(c))) = 5070
	h = 0
	s = Fn28891(m, c+16, l1, 1, h, r, h, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	J = *I(p.Add(a, v(u(c))+12))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	if l == 0 {
		goto g
	}
	K = *I(p.Add(a, u(c)))
	m.T0[l].(func(*base.Module, i))(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto h
	}
g:
	if s == 0 {
		goto i
	}
e:
	*I(p.Add(a, v(u(l1))+4)) = 0
i:
	O = i(*B(p.Add(a, v(u(c))+40)))
	if O != 1 {
		goto b
	}
	P = i(*B(p.Add(a, v(u(c))+20)))
	if P&1 != 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(c))+16))
	if e == 0 {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	m.T0[R].(func(*base.Module, i))(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
b:
	m.G0 = c + 48
	return l1
a:
	C = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if D != 1 {
		goto d
	}
	E = i(*B(p.Add(a, v(u(c))+20)))
	if E&1 != 0 {
		goto d
	}
	d = *I(p.Add(a, v(u(c))+16))
	if d == 0 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	m.T0[G].(func(*base.Module, i))(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
d:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
c:
	return 0
f:
	w = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if k == 0 {
		goto j
	}
	y = *I(p.Add(a, u(c)))
	m.T0[k].(func(*base.Module, i))(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto k
	}
j:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
k:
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
h:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12053(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bd, n, be, an, bf, bg, c, bh, G, bi, bj, Q, bk, ao, ap, w i
	var R, l, e, bl, aq, bm, ar, s, f, as, A, x, g, S, T, h i
	var at, au, U, av, V, aw, W, bn, bo, ax, ay, az, aA, aB, bp, o i
	var aC, q, aD, X, aE, Y, bq, aF, aG, Z, br, aH, C, aI, bs, aa i
	var ab, bt, t, aJ, ac, aK, aL, aM, aN, aO, aP, aQ, ad, y, H, bu i
	var aR, aS, aT, bv, ae, aU, aV, aW, aX, af, D, aY, bw, ag, ah, K i
	var aZ, ai, a0, aj, ak, bx, L, a1, al, a2, a3, a4, a5, a6, a7, am i
	var E, F, z, a8, a9, by, bz, ba, bb, N, O, P, bA, bB, bC, bc i
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS i
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, r i
	var b6 j
	var b7 d
	_, _, _, _, _, _ = bu, bv, bA, bD, bL, bT
	bd = m.G0
	n = bd - 64
	m.G0 = n
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	switch be {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
		r = l1
	case 4:
		goto r
	}
b:
	m.G0 = n + 64
	return r
g:
	r = 0
	goto b
o:
	bV = i(*B(p.Add(a, v(u(l0))+98)))
	switch bV + -7 {
	case 0, 5:
		goto s
	default:
	case 3:
		goto t
	case 4:
		goto u
	}
	b2 = *I(p.Add(a, u(l0)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 748, 4)))
	b4 = m.T0[b3].(func(*base.Module, i, i) i)(m, l0, l0+24)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	r = b4
	goto b
p:
	bN = *I(p.Add(a, u(l0)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 740, 4)))
	b7 = m.T0[bO].(func(*base.Module, i) d)(m, l0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = i(*B(p.Add(a, v(u(l0))+106)))
	if bQ != 0 {
		goto g
	}
	bR = i(*B(p.Add(a, v(u(l0))+104)))
	bS = *I(p.Add(a, v(u(l0))+44))
	bT = Fn28754(m, l1, b7, bR, bS)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	r = l1
	goto b
q:
	bF = *I(p.Add(a, u(l0)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 736, 4)))
	b6 = m.T0[bG].(func(*base.Module, i) j)(m, l0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = i(*B(p.Add(a, v(u(l0))+106)))
	if bI != 0 {
		goto g
	}
	bJ = i(*B(p.Add(a, v(u(l0))+107)))
	bK = *I(p.Add(a, v(u(l0))+44))
	bL = Fn28753(m, l1, b6, bJ, bK)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	r = l1
	goto b
r:
	an = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 4))) = an
	*I(p.Add(a, v(u(n))+16)) = 9
	*B(p.Add(a, v(u(n))+20)) = b(an)
	*J(p.Add(a, v(u(n))+8)) = 1
	*I(p.Add(a, v(u(n))+24)) = n + 28
	bf = *I(p.Add(a, u(l0)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 744, 4)))
	c = m.T0[bg].(func(*base.Module, i, i) i)(m, l0, n+8)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	G = i(*B(p.Add(a, v(u(l0))+104)))
	if G < 1 {
		goto v
	}
	bi = base.I32_div_u_s(G+8, i(9))
	Q = bi
w:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	ao = 8
	ap = 9
	w = base.I32_div_s(bk+ao, ap)
	R = *I(p.Add(a, u(c)))
	l = base.I32_div_s(R+ao, ap)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	switch i(2) {
	case 0:
		goto x
	case 1, 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	default:
		s = 0
	}
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	as = e - l
	A = l + Q
	x = base.B2i32(e < A)
	if e < A {
		goto B
	}
	g = G
C:
	if -1 < g+R {
		goto D
	}
	S = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = S
	*B(p.Add(a, v(u(c))+12)) = b(S)
	*J(p.Add(a, u(c))) = 1
	P = S
h:
	bA = Fn28811(m, c, 30, P)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = bC
	bc = 0
	bD = Fn28812(m, 30, c, bc, bc, l1)
	a = m.M
	bE = m.ExcPending
	if bE == 0 {
		r = l1
		goto b
	}
a:
	return 0
v:
	bj = base.I32_div_s(G+1, i(9))
	Q = bj
	goto w
x:
	s = 10
	goto d
A:
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	if bm != 0 {
		goto E
	}
	ar = 10
F:
	s = ar
	goto d
z:
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	if bl != 0 {
		goto G
	}
	aq = 0
H:
	s = aq
	goto d
y:
	s = 5
	goto d
G:
	aq = 10
	goto H
E:
	ar = 0
	goto F
D:
	T = *I(p.Add(a, v(u(c))+16))
	if e < A {
		goto I
	}
	h = Q
J:
	if c == c {
		ay = T
		goto K
	}
	if h < w {
		goto L
	}
	at = h
M:
	au = 2
	U = at<<(uint(au)%32) + l<<(uint(au)%32)
	if U < 1 {
		goto N
	}
	av = U + T
	V = U + f + -4
O:
	aw = -4
	W = av + aw
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = bn
	if u(T) < u(W) {
		av = W
		V = V + aw
		goto O
	}
N:
	bo = i(*B(p.Add(a, v(u(c))+12)))
	*B(p.Add(a, v(u(c))+12)) = b(bo)
	if e < l {
		goto P
	}
	ax = l
Q:
	*I(p.Add(a, u(c))) = ax * 9
	ay = f
K:
	if h <= w {
		goto R
	}
	if e < A {
		goto S
	}
	az = A
T:
	aA = (az - (l + w)) << 2
	if aA == 0 {
		N = x
		O = g
		goto i
	}
	aB = 2
	base.MemoryFill(m, f+l<<(uint(aB)%32)+w<<(uint(aB)%32), i(0), aA)
	N = x
	O = g
i:
	*I(p.Add(a, v(u(c))+4)) = O
	P = N
	goto h
B:
	g = as * 9
	goto C
I:
	h = as
	goto J
L:
	at = w
	goto M
P:
	ax = e
	goto Q
R:
	bp = *I(p.Add(a, v(u(c))+4))
	if bp <= g {
		N = x
		O = g
		goto i
	}
	o = h + l
	aC = o<<2 + -4
	q = f + aC
	aD = h * 9
	if g != aD {
		goto U
	}
	X = ay + aC
	if s == 5 {
		goto V
	}
	if s != 0 {
		goto e
	}
	aE = w - h
	if aE < 1 {
		goto e
	}
	Y = X + aE<<2
W:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if bq != 0 {
		goto j
	}
	aF = Y + -4
	if u(aF) <= u(X) {
		goto e
	}
	Y = aF
	goto W
S:
	az = e
	goto T
f:
	if w <= h {
		goto k
	}
	if u(R+16) < 17 {
		goto X
	}
	aJ = o
Y:
	if g != 0 {
		goto Z
	}
	ac = aJ
aa:
	if e <= ac {
		goto k
	}
	aK = 2
	aL = ac << (uint(aK) % 32)
	aM = f + aL
	aN = aM + 4
	aO = e<<(uint(aK)%32) + f
	if u(aO) < u(aN) {
		goto ab
	}
	aP = aO
ac:
	aQ = (f^-1-aL+aP)&-4 + 4
	if aQ == 0 {
		goto k
	}
	base.MemoryFill(m, aM, i(0), aQ)
k:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if 999999999 < ad {
		goto ad
	}
	if ad != 0 {
		E = t
		F = x
		z = g
		goto c
	}
	aj = t
ae:
	if aj == f {
		goto af
	}
	ak = aj + -4
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if bx != 0 {
		E = ak
		F = x
		z = g
		goto c
	}
	aj = ak
	goto ae
ag:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, u(q))) = bt + 1
	t = q
	goto f
j:
	if 1 <= o {
		goto ag
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = 1000000000
	t = q + 4
	goto f
U:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u((aD+(g^-1))<<2+i(k[3]))), 0, 4)))
	C = base.I32_div_s(br, aH)
	aI = 10
	bs = base.I32_div_s(C, aI)
	aa = C - bs*aI
	if s < aa {
		goto ah
	}
	if s != 5 {
		ab = C
		goto l
	}
	if aa != 5 {
		ab = C
		goto l
	}
ah:
	ab = C + 10
l:
	*I(p.Add(a, u(q))) = (ab - aa) * aH
	t = q
	goto f
e:
	if h != 0-l {
		t = q
		goto f
	}
	Z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = Z
	*B(p.Add(a, v(u(c))+12)) = b(Z)
	*J(p.Add(a, u(c))) = 1
	P = Z
	goto h
V:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if 599999999 < aG {
		goto j
	}
	if 99999999 < u(aG+-500000000) {
		goto e
	}
	goto j
X:
	aJ = 1
	goto Y
Z:
	ac = o
	goto aa
ab:
	aP = aN
	goto ac
c:
	a8 = *I(p.Add(a, u(c)))
	a9 = base.I32_rem_s(a8, i(9))
	if a9 == 0 {
		goto m
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(a9<<2+i(k[3]))), 0, 4)))
	if by < bz {
		goto m
	}
	*I(p.Add(a, u(c))) = a8 + 1
m:
	ba = 0
	if ba < z {
		goto ai
	}
	bb = ba
aj:
	N = F
	O = bb
	goto i
ad:
	*I(p.Add(a, u(t))) = ad + -1000000000
	y = t + -4
ak:
	if u(y) < u(f) {
		goto al
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bu = base.B2i32(999999998 < H)
	if 999999998 < H {
		goto am
	}
	aR = 1
an:
	*I(p.Add(a, u(y))) = aR + H
	if 999999998 < H {
		y = y + -4
		goto ak
	}
	E = y + 0
	F = x
	z = g
	goto c
al:
	aS = l << 2
	aT = h + -1
	bv = base.B2i32(o < e)
	if o < e {
		goto ao
	}
	ae = aT
ap:
	aU = 0
	if aU < ae {
		goto aq
	}
	aV = aU
ar:
	aW = aV << 2
	aX = f + aS + aW
	if o < e {
		goto as
	}
	af = 1
at:
	if 1 <= aW+aS {
		goto au
	}
	K = aX
	aZ = af
av:
	if o < e {
		goto aw
	}
	ai = aT * 9
ax:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 1
	a0 = *I(p.Add(a, u(c)))
	if a0 < e*9 {
		goto ay
	}
	E = K
	F = 2
	z = ai
	goto c
am:
	aR = -999999999
	goto an
ao:
	ae = h
	goto ap
aq:
	aV = ae
	goto ar
as:
	af = x
	goto at
au:
	D = aX
	aY = af
az:
	if u(f+e<<2) <= u(D) {
		ag = 2
		goto aA
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(D+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = bw
	ag = aY
aA:
	ah = D + -4
	if u(f) < u(ah) {
		D = ah
		aY = ag
		goto az
	}
	K = ah
	aZ = ag
	goto av
aw:
	ai = g
	goto ax
ay:
	*I(p.Add(a, u(c))) = a0 + 1
	E = K
	F = aZ
	z = ai
	goto c
af:
	L = 0
	*B(p.Add(a, v(u(c))+12)) = b(L)
	*I(p.Add(a, u(c))) = 1
	if L < g {
		goto aB
	}
	a1 = L
aC:
	*I(p.Add(a, v(u(c))+4)) = a1
	if h < 0 {
		am = L
		goto n
	}
	al = 0
	a2 = 2
	a3 = o << (uint(a2) % 32)
	a4 = l << (uint(a2) % 32)
	a5 = a3 - a4
	if u(f-a4+a3) < u(a5) {
		goto aD
	}
	a6 = a5
aE:
	a7 = a6 + 4
	if a7 == 0 {
		am = al
		goto n
	}
	base.MemoryFill(m, f, i(0), a7)
	am = al
n:
	P = am
	goto h
aB:
	a1 = g
	goto aC
aD:
	a6 = al
	goto aE
ai:
	bb = z
	goto aj
u:
	b0 = Fn12999(m, l0, l1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	r = b0
	goto b
t:
	bY = Fn12998(m, l0, l1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	r = bY
	goto b
s:
	bW = Fn12997(m, l0, l1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	r = bW
	goto b
}
func Fn12174(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, r, R, s, t, g, w, h, e, x, S, y, z j
	var T, d, A, C, D, U, V, W, k, E, X, Y, F, f, G, l i
	var H, Z, aa, ab, K, ac, L, ad, N, ae, n, O, P, Q, o i
	q = 0
	T = m.G0
	d = T - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = q
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	if A == 0 {
		goto a
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 98, 1))))
	if 12 < u(C) {
		goto a
	}
	D = 1
	if D<<(uint(C)%32)&5248 == 0 {
		goto a
	}
	U = Fn12171(m, l0, d+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if U != 0 {
		o = D
		goto d
	}
	W = i(*B(p.Add(a, v(u(l0))+98)))
	c = *J(p.Add(a, v(u(d))+8))
	switch W + -7 {
	case 0, 5:
		goto e
	default:
	case 3:
		goto f
	case 4:
		goto g
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = -1
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = 0
	P = 0
	Q = 8
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+Q)), 0, 4))) = P
	o = 0
d:
	m.G0 = d + 16
	return o
a:
	X = *I(p.Add(a, v(u(l0))+128))
	if X == 0 {
		e = q
		goto i
	}
	Y = *I(p.Add(a, v(u(l0))+116))
	F = 0
	g = 0
	f = F
	G = Y
	l = F
j:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+f)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 140, 4)))
	w = m.T0[aa].(func(*base.Module, i) j)(m, H)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	K = *I(p.Add(a, v(u(l0))+116))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(K+f)), 0, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(L)
	if L != 0 {
		o = 1
		goto d
	}
	if l == 0 {
		goto k
	}
	ad = i(*B(p.Add(a, v(u(l0))+164)))
	if ad != base.B2i32(w < g) {
		h = g
		goto l
	}
k:
	h = w
l:
	N = l + 1
	ae = *I(p.Add(a, v(u(l0))+128))
	if u(N) < u(ae) {
		g = h
		f = f + 4
		G = K
		l = N
		goto j
	}
	e = h
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 0
	*J(p.Add(a, u(l1))) = 0
	x = 63
	S = j(v(e) >> (uint(x) % 64))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 1))) = b(S)
	y = e >> (uint(x) % 64)
	z = e ^ y - y
	n = base.I32_wrap_i64(j(v(z) >> 24))
	O = 63
	*I(p.Add(a, v(u(l1))+20)) = n & O
	*I(p.Add(a, v(u(l1))+16)) = i(u(n)>>6) & O
	*I(p.Add(a, v(u(l1))+12)) = i(u(n)>>12) & 1023
	P = base.I32_wrap_i64(z) & 16777215
	Q = 24
	goto h
c:
	return 0
e:
	Fn65700(m, l1, c)
	a = m.M
	goto b
f:
	Fn65700(m, l1, c)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 0
	goto b
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	*I(p.Add(a, v(u(l1))+8)) = 0
	*J(p.Add(a, u(l1))) = 0
	r = 63
	R = j(v(c) >> (uint(r) % 64))
	*B(p.Add(a, v(u(l1))+28)) = b(R)
	s = c >> (uint(r) % 64)
	t = c ^ s - s
	*I(p.Add(a, v(u(l1))+24)) = base.I32_wrap_i64(t) & 16777215
	k = base.I32_wrap_i64(j(v(t) >> 24))
	E = 63
	*I(p.Add(a, v(u(l1))+20)) = k & E
	*I(p.Add(a, v(u(l1))+16)) = i(u(k)>>6) & E
	*I(p.Add(a, v(u(l1))+12)) = i(u(k)>>12) & 1023
	goto b
}
func Fn13819(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, d, k, l, c, n, o, q, r, s, t, w, x, y, e, z i
	var A, B, C, D, E, f, F, G, H, J, K, L, N, O, P, b i
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, g, h, ac, ad i
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap i
	_ = ac
	j = m.G0
	d = j - 16
	m.G0 = d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 308, 4)))
	c = m.T0[l].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = *I(p.Add(a, u(l1)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	y = *I(p.Add(a, v(u(l1))+4))
	e = o + s
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 108, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(c))+88))
	E = base.I32_div_u_s(B, D)
	f = m.T0[x].(func(*base.Module, i, i, i, i, i) i)(m, c, y, e, E, d+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, u(l2)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 108, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if u(f) <= u(J) {
		b = f
		goto b
	}
	L = *I(p.Add(a, u(l2)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 108, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	b = O
b:
	if b == 0 {
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	R = *I(p.Add(a, v(u(l1))+4))
	base.MemoryCopy(m, Q, R, b)
c:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if S != 0 {
		goto d
	}
	T = *I(p.Add(a, v(u(l1))+4))
	U = *I(p.Add(a, v(u(c))+108))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 104, 4)))
	W = m.T0[V].(func(*base.Module, i, i, i, i) i)(m, c, T+b, e, 2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, u(l1)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 108, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if u(aa-b) <= u(W) {
		goto e
	}
d:
	g = 1
	h = 0
	ac = Fn10626(m, l2, g, 1265, g, h, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	ae = *I(p.Add(a, u(l2)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 108, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if u(ag) <= u(b) {
		goto f
	}
	ai = *I(p.Add(a, v(u(c))+108))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 72, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	al = *I(p.Add(a, u(l2)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 108, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.T0[aj].(func(*base.Module, i, i, i, i))(m, c, ak+b, an-b, 32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
f:
	m.G0 = d + 16
	return
a:
	return
}
func Fn14577(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, Q, R, S, aw, d, e, b, T, ax, r, U, f, s, t, ay i
	var V, g, h, W, az, aA, X, w, aB, x, Y, Z, y, z, c, A i
	var k, C, D, E, F, aa, ab, ac, ad, ae, l, aC, n, o, af, ag i
	var ah, ai, G, H, aj, ak, al, am, an, ao, ap, K, L, N, aq, ar i
	var as, at, au, O, av i
	var P j
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if q == 0 {
		goto f
	}
	Q = 4
	R = l2 + Q
	S = l1 + Q
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 1))))
	P = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 8)))
	if v(P) < 4294967296 {
		ag = R
		ah = S
		goto g
	}
	d = R
	e = S
	b = base.I32_wrap_i64(P) + 16
	T = base.I32_wrap_i64(j(v(P)>>32)) * 20
h:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+2)), 0, 1))))
	if ax != 1 {
		g = d
		h = e
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if r != U {
		goto i
	}
	f = 1
	s = d + f
	t = e + f
	if u(f) < u((r+f)&255) {
		g = s
		h = t
		goto a
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+1)), 0, 1))))
	if ay != 0 {
		n = s
		o = t
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	n = s + V
	o = t + V
b:
	af = T + -20
	if af != 0 {
		d = n
		e = o
		b = b + 20
		T = af
		goto h
	}
	ag = n
	ah = o
g:
	ai = 0
	if aw&1 == ai {
		av = ai
		goto c
	}
	G = ah
	H = ag
	aj = 8
j:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if ak != al {
		goto k
	}
	am = 1
	an = aj + -1
	if an != 0 {
		G = G + am
		H = H + am
		aj = an
		goto j
	}
	ao = 0
l:
	return i(u(ao) >> 31)
c:
	return av
f:
	ap = *I(p.Add(a, u(l0)))
	K = 0
	if ap == K {
		O = K
		goto d
	}
	L = l1
	N = l2
	aq = ap
m:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if ar != as {
		goto n
	}
	at = 1
	au = aq + -1
	if au != 0 {
		L = L + at
		N = N + at
		aq = au
		goto m
	}
	O = K
d:
	av = i(u(O) >> 31)
	goto c
o:
	n = z + c
	o = A + c
	goto b
i:
	return base.B2i32(u(r) < u(U))
a:
	W = 1
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+W)), 0, 1))))
	if az != W {
		goto p
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	X = -4
	w = aA + X
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = aB + X
	if u(w) < u(x) {
		goto q
	}
	Y = x
r:
	Z = 4
	z = g + Z
	c = x
	A = h + Z
	k = w
	C = Y
s:
	D = 0
	if C == D {
		l = D
		goto e
	}
	E = A
	F = z
	aa = C
t:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if ab != ac {
		goto u
	}
	ad = 1
	ae = aa + -1
	if ae != 0 {
		E = E + ad
		F = F + ad
		aa = ae
		goto t
	}
	l = D
e:
	if l == 0 {
		goto v
	}
	return i(u(l) >> 31)
p:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	z = g
	c = y
	A = h
	k = y
	C = y
	goto s
q:
	Y = w
	goto r
v:
	if c == k {
		goto o
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if aC != 1 {
		goto w
	}
	return base.B2i32(u(k) < u(c))
u:
	l = ab - ac
	goto e
w:
	return base.B2i32(u(c) < u(k))
k:
	ao = ak - al
	goto l
n:
	O = ar - as
	goto d
}
func Fn14600(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, d, s, t, J, w, x, h, y, z, A, B, e, K, L i
	var f, j, N, c, O, g, k, l, n, o, P, C, D, Q, R, S i
	var T, U, V, W, E, q, F, G, r i
	H = m.G0
	b = H - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(s) <= u(d) {
		goto c
	}
	t = d + 4
	*I(p.Add(a, v(u(l0))+4)) = t
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = J
	r = t
a:
	*I(p.Add(a, v(u(l0))+4)) = r
	m.G0 = b + 32
	return
c:
	w = *I(p.Add(a, u(l0)))
	x = d - w
	h = x>>2 + 1
	if 1073741824 <= u(h) {
		goto d
	}
	y = l0 + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = y
	z = s - w
	A = z >> 1
	if u(h) < u(A) {
		goto e
	}
	B = h
f:
	if u(z) < 2147483644 {
		goto g
	}
	e = 1073741823
h:
	if e != 0 {
		goto i
	}
	f = 0
j:
	*I(p.Add(a, v(u(b))+12)) = f
	j = f + x
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = N
	*I(p.Add(a, v(u(b))+24)) = f + e<<2
	*I(p.Add(a, v(u(b))+16)) = j
	*I(p.Add(a, v(u(b))+20)) = j + 4
	c = b + 12
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	g = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = O + (g - k)
	if g == k {
		goto k
	}
	n = g
	o = l
l:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = P
	C = 4
	D = n + C
	if D != k {
		n = D
		o = o + C
		goto l
	}
k:
	*I(p.Add(a, v(u(c))+4)) = l
	*I(p.Add(a, v(u(l0))+4)) = g
	Q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = l
	*I(p.Add(a, v(u(c))+4)) = Q
	R = *I(p.Add(a, v(u(l0))+4))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = S
	*I(p.Add(a, v(u(c))+8)) = R
	T = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = U
	*I(p.Add(a, v(u(c))+12)) = T
	V = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(c))) = V
	E = *I(p.Add(a, v(u(b))+16))
	q = *I(p.Add(a, v(u(b))+20))
	if E == q {
		goto m
	}
	*I(p.Add(a, v(u(b))+20)) = q + (E-q+3)&-4
m:
	F = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, v(u(b))+12))
	if G == 0 {
		r = F
		goto a
	}
	Fn9058(m, G)
	a = m.M
	r = F
	goto a
d:
	Fn14603(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	K = Fn14601(m, y, e, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	f = K
	goto j
e:
	B = A
	goto f
g:
	e = B
	goto h
b:
	return
}
func Fn15240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var t, b, e, f, w, x, y, g, z, A, B, C, D, h, E, j i
	var F, G, H, J, K, k, L, N, O, P, Q, c, R, l, S, T i
	var U, V, W, d, X, n, Y, Z, aa, ab, o, ac, q, r, ad, ae i
	var af, ag, ah, s, ai, aj, ak, al, am, an, ao i
	_, _, _, _, _, _, _ = C, H, P, V, aa, af, al
	t = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 304, 4)))
	if f == t {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	x = *I(p.Add(a, v(u(e))+128))
	base.MemoryCopy(m, w, x, f)
b:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = Fn9478(m, l2)
	a = m.M
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	C = m.T0[B].(func(*base.Module, i, i, i, i) i)(m, g, l2, z, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = 3
	E = *I(p.Add(a, v(u(l1))+48))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	H = m.T0[G].(func(*base.Module, i, i, i, i) i)(m, j, 358470, h, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l3 != 0 {
		goto c
	}
	c = 2
d:
	if l4 == 0 {
		d = c
		goto e
	}
	R = *I(p.Add(a, v(u(l1))+48))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(R+c<<2)), 0, 4)))
	S = Fn9478(m, l4)
	a = m.M
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	V = m.T0[U].(func(*base.Module, i, i, i, i) i)(m, l, l4, S, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = c + 1
e:
	if l5 == 0 {
		o = d
		goto f
	}
	X = *I(p.Add(a, v(u(l1))+48))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(X+d<<2)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 24, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i, i, i) i)(m, n, l5, l6, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	o = d + 1
f:
	ac = *I(p.Add(a, v(u(l1))+48))
	q = o << 2
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ac+q)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 24, 4)))
	af = m.T0[ae].(func(*base.Module, i, i, i, i) i)(m, r, l7, l8, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(l1))+48))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ah+q)), 4, 4)))
	ai = Fn9478(m, l9)
	a = m.M
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 24, 4)))
	al = m.T0[ak].(func(*base.Module, i, i, i, i) i)(m, s, l9, ai, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn26892(m, l0, l1)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		return an
	}
a:
	return 0
c:
	K = *I(p.Add(a, v(u(l1))+48))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	L = Fn9478(m, l3)
	a = m.M
	N = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 24, 4)))
	P = m.T0[O].(func(*base.Module, i, i, i, i) i)(m, k, l3, L, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = h
	goto d
}
func Fn15270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, A, c, l, C, n, o, d, D, E, F, G, H, K, e, L i
	var q, N, r, O, f, P, s, Q, t, R, g, T, w, U, x, y i
	var V, W, X, Y, Z, aa, ab, ac, z, h i
	var ad, ae j
	_, _, _ = L, P, T
	k = 0
	A = m.G0
	c = A - 48
	m.G0 = c
	l = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(l)
	C = i(*B(p.Add(a, base.MemoryEA(m, 0, 17822428, 1))))
	if C != l {
		h = k
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n == o {
		h = k
		goto a
	}
	d = n
b:
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(d+11)), 0, 1))))
	if D < 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = E
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, v(u(c))+24)) = ad
d:
	K = *I(p.Add(a, v(u(c))+24))
	e = i(*S(p.Add(a, v(u(c))+35)))
	L = base.B2i32(e < 0)
	if e < 0 {
		goto e
	}
	q = c + 24
f:
	*I(p.Add(a, v(u(c))+16)) = q
	N = *I(p.Add(a, v(u(c))+28))
	if e < 0 {
		goto g
	}
	r = e
h:
	*I(p.Add(a, v(u(c))+20)) = r
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	P = base.B2i32(f < 0)
	if f < 0 {
		goto i
	}
	s = l0
j:
	*I(p.Add(a, v(u(c))+8)) = s
	Q = *I(p.Add(a, v(u(l0))+4))
	if f < 0 {
		goto k
	}
	t = f
l:
	*I(p.Add(a, v(u(c))+12)) = t
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	T = base.B2i32(g < 0)
	if g < 0 {
		goto m
	}
	w = l0 + 12
n:
	*I(p.Add(a, u(c))) = w
	U = *I(p.Add(a, v(u(l0))+16))
	if g < 0 {
		goto o
	}
	x = g
p:
	*I(p.Add(a, v(u(c))+4)) = x
	y = Fn15174(m, c+16, c+8, c, 0, c+36)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto q
	}
	aa = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < aa {
		goto r
	}
	ab = *I(p.Add(a, v(u(c))+24))
	ac = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
r:
	z = d + 12
	if y|base.B2i32(z == o) == 0 {
		d = z
		goto b
	}
	h = y
a:
	m.G0 = c + 48
	return h
c:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	Fn7948(m, c+24, F, G)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto d
	}
s:
	return 0
e:
	q = K
	goto f
g:
	r = N
	goto h
i:
	s = O
	goto j
k:
	t = Q
	goto l
m:
	w = R
	goto n
o:
	x = U
	goto p
q:
	W = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < X {
		goto t
	}
	Y = *I(p.Add(a, v(u(c))+24))
	Z = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto s
}
func Fn15843(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, D, h, j, E, F, b, r, s, t, e, g, w, k, l, x i
	var y, f, G, H, n, d, z, A, C, o, q, J, K i
	c = Fn15790(m, l0, l1, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 4)))
	j = *I(p.Add(a, v(u(c))+220))
	E = *I(p.Add(a, v(u(c))+216))
	if j != E {
		goto d
	}
	if h == 0 {
		goto b
	}
d:
	F = i(*B(p.Add(a, v(u(c))+125)))
	if F != 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if u(r) <= u(b) {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	*I(p.Add(a, v(u(b))+8)) = j
	if l1 != 0 {
		goto f
	}
	s = 9359917
g:
	*I(p.Add(a, v(u(b))+4)) = s
	if l0 != 0 {
		goto h
	}
	t = 9359917
i:
	*I(p.Add(a, u(b))) = t
	q = b + 16
c:
	*I(p.Add(a, v(u(l2))+4)) = q
b:
	return c
j:
	Fn9770(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn15844(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	e = *I(p.Add(a, u(l2)))
	g = b - e
	w = g >> 4
	k = w + 1
	if 268435456 <= u(k) {
		goto k
	}
	l = r - e
	x = l >> 3
	if u(k) < u(x) {
		goto l
	}
	y = k
m:
	if u(l) < 2147483632 {
		goto n
	}
	f = 268435455
o:
	if f != 0 {
		goto p
	}
	n = 0
q:
	d = n + g
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = h
	*I(p.Add(a, v(u(d))+8)) = j
	if l1 != 0 {
		goto r
	}
	z = 9359917
s:
	*I(p.Add(a, v(u(d))+4)) = z
	if l0 != 0 {
		goto t
	}
	A = 9359917
u:
	*I(p.Add(a, u(d))) = A
	C = d - w<<4
	if g == 0 {
		goto v
	}
	base.MemoryCopy(m, C, e, g)
v:
	*I(p.Add(a, v(u(l2))+8)) = n + f<<4
	o = d + 16
	*I(p.Add(a, v(u(l2))+4)) = o
	*I(p.Add(a, u(l2))) = C
	if e == 0 {
		q = o
		goto c
	}
	Fn9018(m, e, l)
	a = m.M
	q = o
	goto c
f:
	s = l1
	goto g
h:
	t = l0
	goto i
p:
	if 268435456 <= u(f) {
		goto j
	}
	G = Fn9012(m, f<<4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = G
	goto q
l:
	y = x
	goto m
n:
	f = y
	goto o
r:
	z = l1
	goto s
t:
	A = l0
	goto u
}
func Fn15984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, c, d, n, o, f, q, r, s, t, w, g, x, y, z i
	var A, C, D, E, h, k, F, G, H, K, L, N, O, P, Q, R i
	var T, U, V, W, X i
	var Y, Z, aa, ab, ac j
	e = l2
	l = m.G0
	c = l - 16
	m.G0 = c
	d = Fn9012(m, 20)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto d
	}
	f = 8
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 4))) = q
	Y = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = Y
e:
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if w < 0 {
		goto f
	}
	Z = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = Z
	g = 8
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 4))) = x
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = -1
	C = 0
	*B(p.Add(a, v(u(d))+13)) = b(C)
	*B(p.Add(a, v(u(d))+12)) = b(e)
	D = *I(p.Add(a, u(d)))
	E = i(*S(p.Add(a, v(u(d))+11)))
	if E < 0 {
		goto h
	}
	h = d
i:
	if e != 0 {
		goto j
	}
	k = 268472320
k:
	F = Fn52214(m, h, k, 16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto l
	}
	*I(p.Add(a, v(u(d))+16)) = F
	U = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < U {
		goto m
	}
	V = *I(p.Add(a, u(c)))
	W = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, V, W&2147483647)
	a = m.M
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = d
	Fn16003(m, l0, c+12)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		m.G0 = c + 16
		return d
	}
a:
	return 0
b:
	T = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, d, 20)
	a = m.M
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
d:
	r = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, c, r, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto e
c:
	O = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < P {
		goto n
	}
	Q = *I(p.Add(a, u(c)))
	R = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, Q, R&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto b
f:
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, v(u(c))+4))
	Fn7948(m, d, y, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	goto g
l:
	H = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < K {
		goto o
	}
	L = *I(p.Add(a, u(d)))
	N = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto c
h:
	h = D
	goto i
j:
	k = 67108864
	goto k
}
func Fn16029(m *base.Module, l0 int32) {
	a := m.M
	var K, c, L, d, h, x, N, y, O, g, l, n, z, A, P, Q i
	var R, S, f, C, T, D, U, V, e, W, X, o, E, Y, q, F i
	var Z, r, G, aa, s, H, ab, t, w, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al i
	var am, an j
	_, _, _, _ = Q, af, ai, ak
	K = m.G0
	c = K - 160
	m.G0 = c
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 741, 1))))
	if L != 0 {
		goto d
	}
	d = c + 32
	h = m.G4
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(N)
	y = x + -120
	if 89 < u(y) {
		goto e
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(y<<2)), 11141184, 4)))
	g = d
	l = O
	n = 127
f:
	if n == 0 {
		goto g
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(z)
	A = 1
	if z != 0 {
		g = g + A
		l = l + A
		n = n + -1
		goto f
	}
b:
	R = i(*B(p.Add(a, u(d))))
	if R == 0 {
		goto h
	}
	S = Fn9471(m, d, 276951)
	a = m.M
	if S != 0 {
		goto c
	}
h:
	f = 0
i:
	C = d + f
	if 127 == f {
		goto j
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[4]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(T)
	D = f + 1
	if D != 14 {
		f = D
		goto i
	}
c:
	V = 1
	*B(p.Add(a, v(u(l0))+741)) = b(V)
	e = Fn9626(m, c+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = 0
	E = Fn64572(m, X, 1, o, o)
	a = m.M
	if E == o {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 1
k:
	Y = *I(p.Add(a, u(e)))
	q = 0
	F = Fn64572(m, Y, 65536, q, q)
	a = m.M
	if F == q {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 1
l:
	Z = *I(p.Add(a, u(e)))
	r = 0
	G = Fn64572(m, Z, 2, r, r)
	a = m.M
	if G == r {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 10907
m:
	am = j(*I(p.Add(a, u(h))))
	aa = *I(p.Add(a, u(e)))
	s = 0
	H = Fn64572(m, aa, 16, s, s)
	a = m.M
	if H == s {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = am
n:
	ab = *I(p.Add(a, u(e)))
	t = 0
	w = Fn64572(m, ab, 32, t, t)
	a = m.M
	if w == t {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = d
	ac = Fn9478(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = ac
o:
	ad = *I(p.Add(a, v(u(l0))+32))
	ae = *I(p.Add(a, u(h)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	*I(p.Add(a, v(u(c))+4)) = ae
	*I(p.Add(a, u(c))) = ad
	af = Fn9627(m, e, 10907, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto p
	}
	ak = Fn9629(m, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	m.G0 = c + 160
	return
e:
	Q = Fn9475(m, x, d, 128)
	a = m.M
	goto b
g:
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(P)
	goto b
j:
	U = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(U)
	goto c
a:
	return
p:
	ah = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ai = Fn9629(m, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto a
}
func Fn16112(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, s, e, t, w, f, x, y, z, c, d, L, g, h, N, O i
	var j, A, B, k, l, C, n, o, D, E, q, r, P, F, G, H i
	var Q, J, R, S, K, T, U i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(s) <= u(b) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l1
	H = b
c:
	*I(p.Add(a, v(u(l0))+8)) = H + 4
	return
d:
	K = Fn9036(m, 4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 9706628
	Fn9040(m, K, 9706744, 3542)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	J = Fn9036(m, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4))) = 9706628
	Fn9040(m, J, 9706744, 3542)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn16113(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *I(p.Add(a, v(u(l0))+4))
	t = b - e
	w = t >> 2
	f = w + 1
	if 1073741824 <= u(f) {
		goto f
	}
	x = s - e
	y = x >> 1
	if u(f) < u(y) {
		goto g
	}
	z = f
h:
	if u(x) < 2147483644 {
		goto i
	}
	c = 1073741823
j:
	if c != 0 {
		goto k
	}
	k = 0
	l = e
	C = w
	n = b
l:
	o = k + t
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = l1
	D = 2
	E = o - C<<(uint(D)%32)
	if l == n {
		goto m
	}
	q = E
	r = l
n:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = P
	F = 4
	G = r + F
	if G != n {
		q = q + F
		r = G
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+12)) = k + c<<(uint(D)%32)
	*I(p.Add(a, v(u(l0))+4)) = E
	H = o
	goto c
k:
	if 1073741824 <= u(c) {
		goto e
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	g = *I(p.Add(a, v(u(d))+4))
	h = (c<<2 + 7) & -8
	if u(L-g) < u(h) {
		goto o
	}
	*I(p.Add(a, v(u(d))+4)) = g + h
	j = g
p:
	if j == 0 {
		goto d
	}
	A = *I(p.Add(a, v(u(l0))+8))
	B = *I(p.Add(a, v(u(l0))+4))
	k = j
	l = B
	C = (A - B) >> 2
	n = A
	goto l
g:
	z = y
	goto h
i:
	c = z
	goto j
o:
	N = Fn52150(m, d, h)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		j = N
		goto p
	}
a:
	return
}
func Fn16444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, d, c, e, k, l, n, o, f, q, r, s, t, w, g, x i
	var y, z, A, h, C, D, E, F, j, G, H, J i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = 0
e:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 1))))
	if k != l {
		goto f
	}
	n = e + 1
	if b == n {
		goto b
	}
	e = n
	goto e
a:
	return
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	h = 0
h:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+h)), 0, 1))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 1))))
	if C != D {
		goto i
	}
	E = h + 1
	if b == E {
		goto c
	}
	h = E
	goto h
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = 0
j:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+f)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 1))))
	if q != r {
		goto k
	}
	s = f + 1
	if b == s {
		goto a
	}
	f = s
	goto j
f:
	if u(k) < u(l) {
		goto g
	}
	goto b
k:
	if u(r) <= u(q) {
		goto a
	}
	*I(p.Add(a, u(l1))) = o
	*I(p.Add(a, u(l2))) = c
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, u(l1)))
	g = 0
l:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+g)), 0, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+g)), 0, 1))))
	if x != y {
		goto m
	}
	z = g + 1
	if b == z {
		goto a
	}
	g = z
	goto l
m:
	if u(y) <= u(x) {
		goto a
	}
	*I(p.Add(a, u(l0))) = w
	*I(p.Add(a, u(l1))) = t
	return
d:
	*I(p.Add(a, u(l2))) = d
	goto a
c:
	*I(p.Add(a, u(l0))) = c
	*I(p.Add(a, u(l1))) = d
	F = *I(p.Add(a, u(l2)))
	j = 0
n:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+j)), 0, 1))))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+j)), 0, 1))))
	if G != H {
		goto o
	}
	J = j + 1
	if b == J {
		goto a
	}
	j = J
	goto n
i:
	if u(D) <= u(C) {
		goto c
	}
	*I(p.Add(a, u(l0))) = A
	goto d
o:
	if u(H) <= u(G) {
		goto a
	}
	*I(p.Add(a, u(l1))) = F
	goto d
}
func Fn16456(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, d, G, n, H, o, q, K, e, r, s, t, L, N, f, O j
	var w j
	var P, x, Q, R, y, S, g, z, T, U, V, W, h, X, A, Y i
	var Z, aa, ab, C, D, ac, ad, ae, af, E, ag, ah, k, ai, aj, F i
	var ak, c i
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if v(l) < v(d) {
		goto c
	}
	P = i(*B(p.Add(a, v(u(l0))+24)))
	if P != 1 {
		s = l
		t = d
		goto e
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	if base.B2i32(G == 0) == 0 {
		goto f
	}
	e = 0
	r = d
g:
	W = 0
	*B(p.Add(a, v(u(l0))+24)) = b(W)
	*J(p.Add(a, v(u(l0))+16)) = e
	s = e
	t = r
e:
	if v(s) < v(t) {
		goto c
	}
	h = -1
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if X != 1 {
		c = h
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+8))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		c = h
		goto b
	}
h:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, u(C))) = L + 1
	D = *I(p.Add(a, v(u(l0))+8))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, D)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto h
	}
	c = h
b:
	return c
d:
	*J(p.Add(a, v(u(l0))+16)) = w + 1
	return k
c:
	E = *I(p.Add(a, v(u(l0))+8))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 4)))
	k = m.T0[ah].(func(*base.Module, i) i)(m, E)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))))
	if aj != 0 {
		goto i
	}
	N = *J(p.Add(a, v(u(l0))+16))
	w = N
	goto d
f:
	n = 0
j:
	x = *I(p.Add(a, v(u(l0))+8))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	y = m.T0[R].(func(*base.Module, i) i)(m, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if y != 0 {
		c = y
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if g == 0 {
		goto k
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(g))) = H + 1
k:
	z = *I(p.Add(a, v(u(l0))+8))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	m.T0[U].(func(*base.Module, i))(m, z)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = n + 1
	q = *J(p.Add(a, v(u(l0))+40))
	if v(o) < v(q) {
		n = o
		goto j
	}
	K = *J(p.Add(a, v(u(l0))+32))
	e = q
	r = K
	goto g
a:
	return 0
i:
	f = *J(p.Add(a, v(u(l0))+16))
	if k != 0 {
		*J(p.Add(a, v(u(l0))+16)) = f + 1
		return k
	}
	O = *J(p.Add(a, v(u(l0))+40))
	if f == O {
		w = f
		goto d
	}
	F = 0
	Fn52178(m, 1242, F, F)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = 1
	goto b
}
func Fn17326(m *base.Module, l0 int32) int64 {
	a := m.M
	var q, c, g, r, s, t, w, x, y, z, A, C, h, D, E, F i
	var k, G, H, J, K, L, N, e, O, P, Q, R, l, S, T, U i
	var V, W, f, X, Y, Z i
	var n, o, aa, ab, d j
	q = m.G0
	c = q - 48
	m.G0 = c
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(g)
	*B(p.Add(a, v(u(c))+20)) = b(g)
	*I(p.Add(a, v(u(c))+16)) = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 160, 4)))
	t = m.T0[s].(func(*base.Module, i, i) i)(m, l0, c+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = 0
	if t != 0 {
		d = n
		goto b
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if x != 0 {
		d = n
		goto b
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 664, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = 9780968
	*I(p.Add(a, v(u(c))+8)) = 5071
	*I(p.Add(a, u(c))) = A
	h = 0
	o = Fn28919(m, c+16, c, h, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto f
	}
	R = *I(p.Add(a, v(u(c))+12))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if l == 0 {
		d = o
		goto b
	}
	S = *I(p.Add(a, u(c)))
	m.T0[l].(func(*base.Module, i))(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto g
	}
	d = o
b:
	V = i(*B(p.Add(a, v(u(c))+40)))
	if V != 1 {
		goto c
	}
	W = i(*B(p.Add(a, v(u(c))+20)))
	if W&1 != 0 {
		goto c
	}
	f = *I(p.Add(a, v(u(c))+16))
	if f == 0 {
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	m.T0[Y].(func(*base.Module, i))(m, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
c:
	m.G0 = c + 48
	return d
a:
	K = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if L != 1 {
		goto e
	}
	N = i(*B(p.Add(a, v(u(c))+20)))
	if N&1 != 0 {
		goto e
	}
	e = *I(p.Add(a, v(u(c))+16))
	if e == 0 {
		goto e
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	m.T0[P].(func(*base.Module, i))(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
e:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
d:
	return 0
f:
	E = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if k == 0 {
		goto h
	}
	G = *I(p.Add(a, u(c)))
	m.T0[k].(func(*base.Module, i))(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto i
	}
h:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto a
i:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18688(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, N, s, t, O, P, w, x, Q, R, T, U, V, f, W i
	var X, Y, k, y, l, Z, c, aa, z, g, ab, A, d, ac, e, n i
	var o, q, r, C, D, E, F, G, h, ad, ae, H, af, ag, K i
	var ah j
	_, _ = aa, ab
	L = m.G0
	b = L - 32
	m.G0 = b
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if N != 1 {
		goto c
	}
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, v(u(l0))+4))
	Fn9662(m, b+16, s, t, t-s)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if P != 1 {
		goto e
	}
	w = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, v(u(l1))+4))
	Fn9662(m, b, w, x, x-w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto f
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	X = *I(p.Add(a, u(b)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	k = Y
	y = W
	l = X
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	aa = base.B2i32(c < 0)
	if c < 0 {
		goto h
	}
	z = b + 16
i:
	g = base.I32_extend8_s(k)
	ab = base.B2i32(g < 0)
	if g < 0 {
		goto j
	}
	A = b
k:
	if g < 0 {
		goto l
	}
	d = k & 255
m:
	ac = *I(p.Add(a, v(u(b))+20))
	if c < 0 {
		goto n
	}
	e = c
o:
	if u(d) < u(e) {
		goto p
	}
	n = e
q:
	o = 0
	if n == o {
		h = o
		goto b
	}
	q = z
	r = A
	C = n
r:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if D != E {
		goto s
	}
	F = 1
	G = C + -1
	if G != 0 {
		q = q + F
		r = r + F
		C = G
		goto r
	}
	h = o
b:
	if -1 < g {
		H = c
		goto t
	}
	ad = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, l, ad&2147483647)
	a = m.M
	ae = i(*B(p.Add(a, v(u(b))+27)))
	H = ae
t:
	if -1 < base.I32_extend8_s(H) {
		goto u
	}
	af = *I(p.Add(a, v(u(b))+16))
	ag = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, af, ag&2147483647)
	a = m.M
u:
	m.G0 = b + 32
	if h != 0 {
		goto v
	}
	K = base.B2i32(u(d) < u(e)) - base.B2i32(u(e) < u(d))
w:
	return K
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	goto d
a:
	return 0
e:
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	k = f
	y = f
	l = f
	goto g
f:
	R = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < T {
		goto x
	}
	U = *I(p.Add(a, v(u(b))+16))
	V = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, U, V&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto a
h:
	z = Z
	goto i
j:
	A = l
	goto k
l:
	d = y
	goto m
n:
	e = ac
	goto o
p:
	n = d
	goto q
s:
	h = D - E
	goto b
v:
	K = h
	goto w
}
func Fn18948(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, e, H, n, o, K, L, f, N, r, g, s, d, t, O, c i
	var h, P, w, x, y, k, Q, z, q, A, C, D, R, l, S, T i
	var E, U, F, V i
	var W, X, Y, Z, aa, ab j
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(G) {
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	n = *I(p.Add(a, v(u(e))+4))
	o = l1 * 56
	if u(H-n) < u(o) {
		goto b
	}
	*I(p.Add(a, v(u(e))+4)) = n + o
	f = n
c:
	if f != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	K = Fn52150(m, e, o)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		f = K
		goto c
	}
	return 0
d:
	N = *I(p.Add(a, v(u(l0))+8))
	if N == 0 {
		goto e
	}
	r = 0
	g = r
	s = r
f:
	d = f + g
	t = 16
	O = *I(p.Add(a, v(u(l0))+4))
	c = O + g
	h = c + t
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+t)), 0, 1))) = b(P)
	w = 0
	*B(p.Add(a, u(h))) = b(w)
	W = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = W
	x = 8
	X = *J(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+x)), 0, 8))) = X
	y = 36
	k = c + y
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 1))) = b(Q)
	z = 20
	q = c + z
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+z)), 0, 8))) = Y
	A = 28
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(c+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 8))) = Z
	*B(p.Add(a, u(k))) = b(w)
	C = 48
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c+C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+C)), 0, 8))) = aa
	D = 40
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(c+D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+D)), 0, 8))) = ab
	R = i(*B(p.Add(a, u(k))))
	if R != 1 {
		goto g
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = l
	*B(p.Add(a, u(k))) = b(l)
	S = *I(p.Add(a, u(q)))
	Fn9058(m, S)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = l
	*I(p.Add(a, u(q))) = l
g:
	T = i(*B(p.Add(a, u(h))))
	if T != 1 {
		goto h
	}
	E = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = E
	*B(p.Add(a, u(h))) = b(E)
	U = *I(p.Add(a, u(c)))
	Fn9058(m, U)
	a = m.M
	*J(p.Add(a, u(c))) = 0
h:
	F = s + 1
	V = *I(p.Add(a, v(u(l0))+8))
	if u(F) < u(V) {
		g = g + 56
		s = F
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = f
	goto a
}
func Fn19075(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, s, c, t, w, x, y, z, A, C, D, E, n, o, h, q i
	var F, G, H, K, L, N, O, P, Q, f, R, S, k, T, l, U i
	var V, W, d, X, Y, Z, e i
	var r j
	g = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	if l0 == g {
		e = g
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 116, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 12 {
		goto c
	}
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 672, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 14 {
		goto c
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	o = l0 + 164
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = base.B2i32(h != n)
	if h == n {
		e = q
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = r
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	*J(p.Add(a, u(c))) = r
	G = Fn19075(m, F, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == 0 {
		o = h
		goto d
	}
	e = q
a:
	m.G0 = c + 16
	return e
c:
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 616, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		goto e
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(Q)
	e = g
	goto a
b:
	return 0
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	R = m.G1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+380)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	l = *I(p.Add(a, v(u(k))+4))
	if u(T-l) < 8 {
		goto f
	}
	*I(p.Add(a, v(u(k))+4)) = l + 8
	d = l
g:
	if d != 0 {
		goto h
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = 0
	e = 1
	goto a
f:
	U = Fn52150(m, k, 8)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		d = U
		goto g
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l0
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(f))+4)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = d
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, v(u(f))+8)) = Z + 1
	e = g
	goto a
}
func Fn19544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, d, s, t, w, h, x, y, e, z, c, A, f, C, k, D i
	var E, F, G, H, l, K, L, n, N, g i
	var o, O, q, P j
	_ = E
	r = m.G0
	d = r - 32
	m.G0 = d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	w = *I(p.Add(a, v(u(l3))+24))
	if (t-w)&-2 == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = s
	h = 0
	Fn52178(m, 1582, h, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = h
b:
	m.G0 = d + 32
	return g
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 896, y, 9685386)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		g = e
		goto b
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = o
	c = Fn11999(m, e, d+16, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))) = b(f)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	C = 8
	*B(p.Add(a, v(u(c))+98)) = b(C)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(f)
	*I(p.Add(a, v(u(c))+172)) = f
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = 0
	*I(p.Add(a, u(c))) = 10014108
	O = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	q = O * 21
	if base.I32_wrap_i64(j(v(q)>>32)) != 0 {
		goto e
	}
	k = base.I32_wrap_i64(q)
f:
	*I(p.Add(a, v(u(c))+80)) = k
	D = *I(p.Add(a, v(u(c))+128))
	E = Fn17274(m, c+180, l1, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
	g = e
	goto b
a:
	return 0
e:
	k = -1
	goto f
g:
	G = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))))
	if H != 1 {
		goto h
	}
	l = 0
	*I(p.Add(a, v(u(c))+172)) = l
	*B(p.Add(a, v(u(c))+176)) = b(l)
	K = *I(p.Add(a, v(u(c))+160))
	Fn9058(m, K)
	a = m.M
	*J(p.Add(a, v(u(c))+160)) = 0
h:
	*I(p.Add(a, u(c))) = 9948048
	L = i(*B(p.Add(a, v(u(c))+40)))
	if L != 1 {
		goto i
	}
	n = 0
	*I(p.Add(a, v(u(c))+36)) = n
	*B(p.Add(a, v(u(c))+40)) = b(n)
	N = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, N)
	a = m.M
	*J(p.Add(a, v(u(c))+24)) = 0
i:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
}
func Fn19994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, e, Q, R, s, S, t, T, U, d, V, w, W, x, l, X i
	var Y, n, Z, y, z, A, aa, c, ab, C, ac, ad, D, E, ae, af i
	var ag, F, o, ah, ai, q, aj, G, r, k i
	var f, ak, al, K, L, g, am, an, N, O j
	P = m.G0
	e = P - 32
	m.G0 = e
	if l3 == 0 {
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	R = *I(p.Add(a, v(u(l3))+24))
	s = Q - R
	if u(s) < 2 {
		goto d
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = S
	t = 0
	Fn52178(m, 1582, t, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	k = t
a:
	m.G0 = e + 32
	return k
e:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, aa, 9685386)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if c == 0 {
		k = c
		goto a
	}
	C = e + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = g
	ac = *I(p.Add(a, v(u(l3))+20))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	D = 2
	E = *I(p.Add(a, v(u(l3))+24))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ac+ad<<(uint(D)%32)+i(u(E)>>6)&67108860)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+E&255<<(uint(D)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	am = *J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = am
	ag = 12
	an = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ag)), 0, 8))) = an
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	F = 15060140
	*I(p.Add(a, v(u(c))+44)) = F
	o = 0
	*B(p.Add(a, v(u(c))+40)) = b(o)
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(c))+32)) = F
	*I(p.Add(a, v(u(c))+28)) = o
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	ah = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(ah)
	ai = 256
	*H(p.Add(a, v(u(c))+96)) = h(ai)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	q = 1
	*B(p.Add(a, v(u(c))+76)) = b(q)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(q)
	*J(p.Add(a, v(u(c))+56)) = g
	aj = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if aj&4096 != 0 {
		goto f
	}
	G = 3
g:
	*I(p.Add(a, v(u(c))+52)) = G
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = N
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = O
	r = 1
	*I(p.Add(a, v(u(c))+136)) = r
	*B(p.Add(a, v(u(c))+132)) = b(r)
	*I(p.Add(a, v(u(c))+128)) = r
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = af
	*I(p.Add(a, u(c))) = 9795360
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = O
	k = c
	goto a
c:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = Fn9693(m, 160, U, 9685386)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if d == 0 {
		k = d
		goto a
	}
	w = e + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9941168
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = ak
	W = 12
	al = *J(p.Add(a, u(w)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+W)), 0, 8))) = al
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4))) = 4
	x = 15060140
	*I(p.Add(a, v(u(d))+44)) = x
	l = 0
	*B(p.Add(a, v(u(d))+40)) = b(l)
	*I(p.Add(a, v(u(d))+36)) = l
	*I(p.Add(a, v(u(d))+32)) = x
	*I(p.Add(a, v(u(d))+28)) = l
	*J(p.Add(a, v(u(d))+20)) = f
	*I(p.Add(a, u(d))) = 9948048
	X = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(X)
	Y = 256
	*H(p.Add(a, v(u(d))+96)) = h(Y)
	*J(p.Add(a, v(u(d))+88)) = 4294967295
	*J(p.Add(a, v(u(d))+80)) = f
	n = 1
	*B(p.Add(a, v(u(d))+76)) = b(n)
	*J(p.Add(a, v(u(d))+68)) = f
	*B(p.Add(a, v(u(d))+64)) = b(n)
	*J(p.Add(a, v(u(d))+56)) = f
	Z = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if Z&4096 != 0 {
		goto h
	}
	y = 3
i:
	*I(p.Add(a, v(u(d))+52)) = y
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+104)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 99, 8))) = K
	L = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = L
	z = 1
	*I(p.Add(a, v(u(d))+136)) = z
	*B(p.Add(a, v(u(d))+132)) = b(z)
	A = 0
	*I(p.Add(a, v(u(d))+128)) = A
	*I(p.Add(a, v(u(d))+112)) = A
	*I(p.Add(a, u(d))) = 9795360
	*I(p.Add(a, v(u(d))+116)) = d + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = L
	k = d
	goto a
d:
	if s&1 != 0 {
		goto e
	}
	goto c
b:
	return 0
h:
	y = n
	goto i
f:
	G = q
	goto g
}
func Fn20556(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, c, l, d, t, n, w, x, f, y, o, z, A, C, D i
	var E, F, e, G, g, H, h, k, J, K, L, N, q, O, r, P i
	var Q, R, S, T, V, W, X i
	var Y, Z j
	_, _, _, _, _, _, _ = x, A, C, E, G, Q, W
	s = m.G0
	b = s - 272
	m.G0 = b
	c = 0
b:
	if 8 <= u(c) {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 268, 4))) = 294
	*I(p.Add(a, v(u(b))+264)) = 509096
	l = c * 28
	d = l0 + 6632 + l
	*I(p.Add(a, v(u(b))+260)) = d
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if t&15 != 0 {
		goto d
	}
	n = 0
	w = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if w == n {
		goto e
	}
d:
	x = Fn9547(m, d, 0)
	a = m.M
e:
	f = l0 + 6408 + l
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if y&15 != 0 {
		goto f
	}
	o = 0
	z = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(o), base.Ui32(i(10))))
	if z == o {
		goto g
	}
f:
	A = Fn9547(m, f, 0)
	a = m.M
g:
	C = Fn20557(m, b+12, l0+c*248)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn9550(m, f)
	a = m.M
	F = *I(p.Add(a, v(u(b))+24))
	e = *I(p.Add(a, v(u(b))+16))
	G = base.B2i32(e < 0)
	if e < 0 {
		goto h
	}
	g = e
i:
	if g == 0 {
		r = e
		goto j
	}
	H = *I(p.Add(a, v(u(b))+20))
	if e < 0 {
		goto k
	}
	h = b + 20
l:
	k = h
m:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	m.T0[L].(func(*base.Module, i, i))(m, l1, J)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto n
	}
	q = k + 4
	if q != h+g<<2 {
		k = q
		goto m
	}
	O = *I(p.Add(a, v(u(b))+16))
	r = O
j:
	if -1 < r {
		goto o
	}
	P = *I(p.Add(a, v(u(b))+20))
	Fn9058(m, P)
	a = m.M
o:
	Q = Fn9550(m, d)
	a = m.M
	c = c + 1
	goto b
c:
	m.G0 = b + 272
	return
a:
	V = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = Fn12971(m, b+260)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto p
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
p:
	return
n:
	R = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if -1 < S {
		goto q
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn9058(m, T)
	a = m.M
q:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
h:
	g = F
	goto i
k:
	h = H
	goto l
}
func Fn20712(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, d, q, w, x, y, j, z, k, e, f, A, l, B, C, D i
	var b, n, r, E, F, G, g, H, o, J, K, L, c, s, N, O i
	var P, h i
	t = m.G0
	d = t - 16
	m.G0 = d
	q = 1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = Fn16390(m, w, 20000, d+15)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		h = q
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17710128, 4)))
	k = *I(p.Add(a, v(u(l1))+4))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 1024, 4)))
	f = *I(p.Add(a, v(u(k))+12))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	l = *I(p.Add(a, v(u(f))+4))
	if u(A-l) < 24 {
		goto c
	}
	*I(p.Add(a, v(u(f))+4)) = l + 24
	b = l
d:
	if b == 0 {
		h = q
		goto b
	}
	if j != 0 {
		goto e
	}
	n = z
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
	*I(p.Add(a, v(u(b))+8)) = n
	if j != 0 {
		goto g
	}
	r = 2
h:
	*I(p.Add(a, v(u(b))+4)) = r
	*I(p.Add(a, u(b))) = 10273108
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 1748, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = E
	F = m.G1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+380)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	o = *I(p.Add(a, v(u(g))+4))
	if u(H-o) < 8 {
		goto i
	}
	*I(p.Add(a, v(u(g))+4)) = o + 8
	c = o
j:
	if c != 0 {
		goto k
	}
	s = 0
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 412, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = s
	h = s
b:
	m.G0 = d + 16
	return h
a:
	return 0
c:
	B = Fn52150(m, f, 24)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		b = B
		goto d
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = j
	goto f
g:
	r = 0
	goto h
i:
	J = Fn52150(m, g, 8)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		c = J
		goto j
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = b
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 412, 4)))
	*I(p.Add(a, v(u(e))+412)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = c
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 416, 4)))
	*I(p.Add(a, v(u(e))+416)) = P + 1
	h = 0
	goto b
}
func Fn21959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, b, w, x, y, e, f, z, A, C, g, D, E, n, F, o i
	var G, H, h, K, L, N, O, P, Q, l, R, q, S, T, U, V i
	var W, X, Y, Z, aa, c, ab, ac, d i
	var r, s j
	t = m.G0
	b = t - 32
	m.G0 = b
	w = Fn13023(m, l0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		d = 1
		goto b
	}
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4))) = y
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, 0, 17706024, 1))))
	if z != e {
		goto c
	}
	A = *I(p.Add(a, v(u(l0))+112))
	C = *I(p.Add(a, v(u(l0))+116))
	g = Fn27369(m, A, C, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+124)) = g
	if g == 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if E != 2 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 388, 4)))
	*I(p.Add(a, v(u(n))+388)) = F + 1
c:
	o = l0 + 112
	G = Fn23118(m, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		d = e
		goto b
	}
	h = Fn19379(m, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	r = *J(p.Add(a, v(u(l0))+112))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = r
	L = *I(p.Add(a, v(u(l0))+120))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*J(p.Add(a, v(u(b))+8)) = r
	P = m.T0[O].(func(*base.Module, i, i, i, i) i)(m, h, f, b+8, L)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = P
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	if c == 0 {
		d = e
		goto b
	}
	ab = Fn10068(m, c, l1, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = ab
b:
	m.G0 = b + 32
	return d
a:
	return 0
e:
	l = *I(p.Add(a, v(u(l0))+124))
	if l == 0 {
		goto f
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if R != 2 {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 388, 4)))
	*I(p.Add(a, v(u(q))+388)) = S + -1
g:
	T = *I(p.Add(a, v(u(l0))+120))
	U = Fn19371(m, 14772148, f, l, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = U
	goto d
f:
	s = *J(p.Add(a, v(u(l0))+112))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = s
	W = *I(p.Add(a, v(u(l0))+120))
	X = *I(p.Add(a, k[5]))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*J(p.Add(a, u(b))) = s
	Z = m.T0[Y].(func(*base.Module, i, i, i, i) i)(m, 14772152, f, b, W)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = Z
	goto d
}
func Fn22035(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, f, D, n, E, F, G, o, K, L, N, q, O, P, Q, r i
	var R, S, T, U, s, V, c, W, t, X, Y, Z, w, aa, ab, ac i
	var e, ad, x, ae, g, af, y, ag, z, ah, A, ai, k i
	var aj, ak, al, am, an, ao, d, C j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 352, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 4)))
	if f != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+352)) = l
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 356, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 356, 4))) = D
b:
	k = 1
c:
	return k
d:
	if l == 0 {
		goto b
	}
	n = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 188, 4)))
	aj = m.T0[F].(func(*base.Module, i) j)(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if aj != 0 {
		k = n
		goto c
	}
	o = *I(p.Add(a, v(u(l1))+352))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 188, 4)))
	ak = m.T0[L].(func(*base.Module, i) j)(m, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if ak != 0 {
		k = n
		goto c
	}
	q = *I(p.Add(a, v(u(l1))+352))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 132, 4)))
	al = m.T0[P].(func(*base.Module, i) j)(m, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+352))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 132, 4)))
	am = m.T0[S].(func(*base.Module, i) j)(m, r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if am <= al {
		goto e
	}
	U = *I(p.Add(a, v(u(l1))+352))
	*I(p.Add(a, v(u(l0))+352)) = U
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 356, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 356, 4)))
	if V != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+356)) = s
	goto b
a:
	return 0
f:
	if s == 0 {
		goto b
	}
	c = Fn9798(m, 128)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	t = *I(p.Add(a, v(u(l0))+356))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 132, 4)))
	an = m.T0[Y].(func(*base.Module, i) j)(m, t)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l1))+356))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 132, 4)))
	ao = m.T0[ab].(func(*base.Module, i) j)(m, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = d
	ad = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ad)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	x = 15060140
	*I(p.Add(a, v(u(c))+44)) = x
	*B(p.Add(a, v(u(c))+40)) = b(e)
	*I(p.Add(a, v(u(c))+36)) = e
	*I(p.Add(a, v(u(c))+32)) = x
	*I(p.Add(a, v(u(c))+28)) = e
	*J(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, u(c))) = 9948048
	ae = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(ae)
	*H(p.Add(a, v(u(c))+96)) = h(e)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = d
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = d
	*B(p.Add(a, v(u(c))+64)) = b(g)
	*J(p.Add(a, v(u(c))+56)) = d
	af = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if af&4096 != 0 {
		goto h
	}
	y = 3
i:
	*I(p.Add(a, v(u(c))+52)) = y
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = C
	ag = m.G1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ag+384)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = ah
	*I(p.Add(a, v(u(z))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = ao + an
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*J(p.Add(a, v(u(c))+112)) = 0
	A = 1
	*B(p.Add(a, v(u(c))+107)) = b(A)
	ai = 8
	*B(p.Add(a, v(u(c))+98)) = b(ai)
	*B(p.Add(a, v(u(c))+103)) = b(A)
	*I(p.Add(a, v(u(c))+80)) = 10
	*I(p.Add(a, u(c))) = 9928940
g:
	*I(p.Add(a, v(u(l0))+356)) = c
	goto b
h:
	y = g
	goto i
}
func Fn22527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var ax, b, F, ay, az, aA, U, V, W, G, J, aB, r, aC, aD, c i
	var X, aE, aF, aG, g, aH, aI, K, s, aJ, Y, Z, aK, aL, aM, aN i
	var aa, ab, h, aO, ac, E, t, L, aP, w, aQ, aR, d, ad, aS, aT i
	var aU, j, aV, aW, N, x, aX, ae, af, aY, aZ, a0, a1, ag, ah, k i
	var a2, ai, a3, a4, aj, ak, a5, O, P, a6, y, a7, a8, e, al, a9 i
	var ba, bb, l, bc, bd, Q, z, be, am, an, bf, bg, bh, bi, ao, ap i
	var n, bj, aq, bk, A, R, S, bl, C, bm, bn, f, ar, bo, bp, bq i
	var o, br, bs, T, D, bt, as, at, bu, bv, bw, bx, au, av, q, by i
	var aw i
	ax = m.G0
	b = ax - 16
	m.G0 = b
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if az != 1 {
		U = i(*B(p.Add(a, v(u(l0))+1)))
		V = i(u(U)>>1)&5 | U&245
	} else {
		aA = i(*B(p.Add(a, u(l0))))
		V = aA
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 48, 1))))
	if V != 0 {
	} else {
		if W&1 == 0 {
			ac = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
			E = 1
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = ac<<(uint(E)%32)&10 | ac&-6
			t = b + 12
			L = 64
			aP = m.G0
			w = aP - 16
			m.G0 = w
			aQ = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
			aR = *I(p.Add(a, v(u(F))+4))
			d = aR
			for {
				ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
				if ad != aQ {
					d = ad
					continue
				}
				break
				break
			}
			aS = i(*B(p.Add(a, v(u(d))+3)))
			aT = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+aS*20)), 4, 2))))
			aU = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
			j = Fn22522(m, d, aT, l2, aU)
			a = m.M
			aV = *I(p.Add(a, u(t)))
			aW = i(*B(p.Add(a, v(u(d))+1)))
			N = aV | aW
			*I(p.Add(a, u(t))) = N
			x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
			if x == 0 {
				k = j
			} else {
				aX = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
				if aX != 2 {
					k = j
				} else {
					ae = i(*B(p.Add(a, v(u(d))+3)))
					if L == ae {
						k = j
					} else {
						af = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
						aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 3, 1))))
						if ae+1 != aY {
							k = j
						} else {
							if N&10 != 0 {
								k = j
							} else {
								aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 48, 1))))
								if E == aZ {
									*I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4))) = N
									a1 = Fn22628(m, x, l1, l2, w+12, L, E)
									a = m.M
									ag = *I(p.Add(a, v(u(w))+12))
									*I(p.Add(a, u(t))) = ag<<1&10 | ag&-6
									ah = a1
								} else {
									a0 = Fn22629(m, x, l1, l2, t, L, E)
									a = m.M
									ah = a0
								}
								k = ah + j
							}
						}
					}
				}
			}
			m.G0 = w + 16
			a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
			*I(p.Add(a, u(l6))) = k + a2
			ai = *I(p.Add(a, v(u(b))+12))
			*I(p.Add(a, u(l3))) = i(u(ai)>>1)&5 | ai&-11
		} else {
			G = 64
			J = 1
			aB = m.G0
			r = aB - 16
			m.G0 = r
			aC = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
			aD = *I(p.Add(a, v(u(F))+4))
			c = aD
			for {
				X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
				if X != aC {
					c = X
					continue
				}
				break
				break
			}
			aE = i(*B(p.Add(a, v(u(c))+3)))
			aF = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+aE*20)), 4, 2))))
			aG = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
			g = Fn22521(m, c, aF, l2, aG)
			a = m.M
			aH = *I(p.Add(a, u(l3)))
			aI = i(*B(p.Add(a, u(c))))
			K = aH | aI
			*I(p.Add(a, u(l3))) = K
			s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
			if s == 0 {
				h = g
			} else {
				aJ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
				if aJ != 2 {
					h = g
				} else {
					Y = i(*B(p.Add(a, v(u(c))+3)))
					if G == Y {
						h = g
					} else {
						Z = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
						aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 3, 1))))
						if Y+1 != aK {
							h = g
						} else {
							if K&5 != 0 {
								h = g
							} else {
								aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 48, 1))))
								if J != aL {
									*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = K
									aN = Fn22629(m, s, l1, l2, r+12, G, J)
									a = m.M
									aa = *I(p.Add(a, v(u(r))+12))
									*I(p.Add(a, u(l3))) = i(u(aa)>>1)&5 | aa&-11
									ab = aN
								} else {
									aM = Fn22628(m, s, l1, l2, l3, G, J)
									a = m.M
									ab = aM
								}
								h = ab + g
							}
						}
					}
				}
			}
			m.G0 = r + 16
			aO = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
			*I(p.Add(a, u(l6))) = h + aO
		}
	}
	a3 = i(*B(p.Add(a, v(u(l0))+48)))
	if a3 != 1 {
		aj = i(*B(p.Add(a, u(l0))))
		ak = aj<<1&10 | aj&250
	} else {
		a4 = i(*B(p.Add(a, v(u(l0))+1)))
		ak = a4
	}
	if ak != 0 {
	} else {
		if W&1 == 0 {
			aq = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = i(u(aq)>>1)&5 | aq&-11
			bk = *I(p.Add(a, v(u(l0))+40))
			A = b + 8
			R = 64
			S = 0
			bl = m.G0
			C = bl - 16
			m.G0 = C
			bm = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
			bn = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 4, 4)))
			f = bn
			for {
				ar = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
				if ar != bm {
					f = ar
					continue
				}
				break
				break
			}
			bo = i(*B(p.Add(a, v(u(f))+3)))
			bp = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+bo*20)), 4, 2))))
			bq = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
			o = Fn22521(m, f, bp, l4, bq)
			a = m.M
			br = *I(p.Add(a, u(A)))
			bs = i(*B(p.Add(a, u(f))))
			T = br | bs
			*I(p.Add(a, u(A))) = T
			D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
			if D == 0 {
				q = o
			} else {
				bt = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
				if bt != 2 {
					q = o
				} else {
					as = i(*B(p.Add(a, v(u(f))+3)))
					if R == as {
						q = o
					} else {
						at = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
						bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 3, 1))))
						if as+1 != bu {
							q = o
						} else {
							if T&5 != 0 {
								q = o
							} else {
								bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 48, 1))))
								if S != bv {
									*I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4))) = T
									bx = Fn22629(m, D, l1, l4, C+12, R, S)
									a = m.M
									au = *I(p.Add(a, v(u(C))+12))
									*I(p.Add(a, u(A))) = i(u(au)>>1)&5 | au&-11
									av = bx
								} else {
									bw = Fn22628(m, D, l1, l4, A, R, S)
									a = m.M
									av = bw
								}
								q = av + o
							}
						}
					}
				}
			}
			m.G0 = C + 16
			by = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
			*I(p.Add(a, u(l7))) = q + by
			aw = *I(p.Add(a, v(u(b))+8))
			*I(p.Add(a, u(l5))) = aw<<1&10 | aw&-6
		} else {
			a5 = *I(p.Add(a, v(u(l0))+40))
			O = 64
			P = 0
			a6 = m.G0
			y = a6 - 16
			m.G0 = y
			a7 = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
			a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 4, 4)))
			e = a8
			for {
				al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
				if al != a7 {
					e = al
					continue
				}
				break
				break
			}
			a9 = i(*B(p.Add(a, v(u(e))+3)))
			ba = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+a9*20)), 4, 2))))
			bb = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
			l = Fn22522(m, e, ba, l4, bb)
			a = m.M
			bc = *I(p.Add(a, u(l5)))
			bd = i(*B(p.Add(a, v(u(e))+1)))
			Q = bc | bd
			*I(p.Add(a, u(l5))) = Q
			z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
			if z == 0 {
				n = l
			} else {
				be = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
				if be != 2 {
					n = l
				} else {
					am = i(*B(p.Add(a, v(u(e))+3)))
					if O == am {
						n = l
					} else {
						an = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
						bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 3, 1))))
						if am+1 != bf {
							n = l
						} else {
							if Q&10 != 0 {
								n = l
							} else {
								bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 48, 1))))
								if P == bg {
									*I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4))) = Q
									bi = Fn22628(m, z, l1, l4, y+12, O, P)
									a = m.M
									ao = *I(p.Add(a, v(u(y))+12))
									*I(p.Add(a, u(l5))) = ao<<1&10 | ao&-6
									ap = bi
								} else {
									bh = Fn22629(m, z, l1, l4, l5, O, P)
									a = m.M
									ap = bh
								}
								n = ap + l
							}
						}
					}
				}
			}
			m.G0 = y + 16
			bj = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
			*I(p.Add(a, u(l7))) = n + bj
		}
	}
	m.G0 = b + 16
	return
}
func Fn23173(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, D, E, F, g, r, G, s, H, t, J, h, K, L, N, w i
	var O, P, Q, R, T, U, e, V, c, W, x, y, z, A, k, f i
	var C, l, n, X, Y, Z, o, aa, ab, ac, ad, q i
	var ae j
	_, _ = Q, V
	d = l1
	D = m.G0
	if d == -1 {
		return 0
	}
	E = *I(p.Add(a, base.MemoryEA32(m, u(l0), 8, 12)))
	F = *I(p.Add(a, base.MemoryEA32(m, u(l0), 12, 16)))
	g = *I(p.Add(a, base.MemoryEA32(m, u(l0), 24, 28)))
	r = *I(p.Add(a, base.MemoryEA32(m, u(l0), 28, 32)))
	if g == r {
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA32(m, u(l0), 44, 48)))
	k = G
	f = g
	C = r
e:
	l = f + 1
	if u(l) < u(k) {
		goto f
	}
	n = l
g:
	*I(p.Add(a, v(u(l0))+44)) = n
	X = i(*B(p.Add(a, base.MemoryEA32(m, u(l0), 48, 49))))
	if X&8 == 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+16)) = n
	Y = *I(p.Add(a, v(u(l0))+32))
	Z = i(*S(p.Add(a, v(u(l0))+43)))
	if Z < 0 {
		goto i
	}
	o = l0 + 32
j:
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l0))+12)) = o + (F - E)
h:
	if f != C {
		goto k
	}
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA32(m, u(aa), 52, 56)))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, l0, d&255)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return ac
b:
	return q
d:
	s = -1
	H = i(*B(p.Add(a, base.MemoryEA32(m, u(l0), 48, 49))))
	if H&16 == 0 {
		q = s
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+20))
	J = *I(p.Add(a, v(u(l0))+44))
	h = l0 + 32
	Fn23174(m, h, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	L = *I(p.Add(a, v(u(l0))+40))
	N = i(*S(p.Add(a, v(u(l0))+43)))
	if N < 0 {
		goto l
	}
	w = 10
m:
	Fn23175(m, h, w, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	U = *I(p.Add(a, v(u(l0))+32))
	e = i(*S(p.Add(a, v(u(l0))+43)))
	V = base.B2i32(e < 0)
	if e < 0 {
		goto n
	}
	c = h
o:
	*I(p.Add(a, v(u(l0))+20)) = c
	W = *I(p.Add(a, v(u(l0))+36))
	if e < 0 {
		goto p
	}
	x = e
q:
	y = c + x
	*I(p.Add(a, v(u(l0))+28)) = y
	z = c + (J - t)
	*I(p.Add(a, v(u(l0))+44)) = z
	A = c + (g - t)
	*I(p.Add(a, v(u(l0))+24)) = A
	k = z
	f = A
	C = y
	goto e
c:
	P = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	if P == 0 {
		goto r
	}
	m.ExcPending = 1
a:
	return 0
l:
	w = L&2147483647 + -1
	goto m
r:
	m.G0 = D
	Q = Fn9042(m, i(ae))
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = s
	goto b
n:
	c = U
	goto o
p:
	x = W
	goto q
f:
	n = k
	goto g
i:
	o = Y
	goto j
k:
	*I(p.Add(a, v(u(l0))+24)) = l
	*B(p.Add(a, base.MemoryEA32(m, u(f), 0, 1))) = b(d)
	q = d & 255
	goto b
}
func Fn23262(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, w, x, y, z, A, d, C, h, D, E, F, G, H, J, K i
	var j, L, N, c, l, f, O, P, Q, R, S, T, n, V, W, X i
	var Y, Z, aa, e, ab, ac, ad, ae, af, ag, o, q, ah, ai, g, aj i
	var r, ak, al, s, am, an i
	_, _, _, _ = F, H, Y, ad
	t = m.G0
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if w != 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 36, 4)))
	Fn18603(m, y, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4584, 4)))
	if C != 0 {
		c = d
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8964, 4)))
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 69, 1))) = b(D)
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 72, 4)))
	if E != 3 {
		goto d
	}
	F = Fn28317(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	K = *I(p.Add(a, v(u(l0))+8))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8964, 4)))
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 69, 1))) = b(N)
	c = j
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4320, 4))) = 154017
	l = 0
	*I(p.Add(a, v(u(c))+v(k[6]))) = l
	f = *I(p.Add(a, v(u(c))+v(k[7])))
	if f == l {
		n = c
		goto f
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 108, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(3300), 4))), u(Q))
	S = *I(p.Add(a, v(u(l0))+8))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	n = T
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 6096, 4))) = 0
	Fn23920(m, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(l0))+8))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Y = Fn27269(m, X, 0, 1466707, 507292, 329)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(l0))+8))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4584, 4)))
	if ab != 0 {
		goto b
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6324, 1))))
	if ac != 1 {
		goto g
	}
	ad = Fn28315(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(l0))+8))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	o = ag + 776
	q = 0
	Fn15023(m, o, q, q)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn15023(m, o, 1, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	return l0
a:
	m.ExcPending = 0
	m.G0 = t
	Fn8954(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = Fn28316(m, d, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto e
g:
	g = e + 776
	aj = i(*B(p.Add(a, v(u(e))+1442)))
	if aj&24 != 0 {
		goto i
	}
	r = 0
	Fn15023(m, g, r, r)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn15023(m, g, 1, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
i:
	s = 0
	Fn15023(m, g, s, s)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
h:
	return 0
}
func Fn23826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, c, q, j, r, N, s, O, P, t, Q, e, w, x, R, y i
	var z, S, T, U, V, A, W, d, X, Y, g, k, Z, aa, ab, ac i
	var C, ad, h, D, E, F, l, n, G, H, o, J, ae, K, f i
	_ = X
	L = m.G0
	c = L - 736
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18399632, 4)))
	j = l1
f:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if r == 126 {
		goto g
	}
	if r != 47 {
		goto c
	}
	N = Fn9478(m, l1)
	a = m.M
	if u(N) < 511 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 750884
	s = 1680
	Fn52178(m, s, 0, c+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = s
b:
	m.G0 = c + 736
	return f
h:
	e = 0
i:
	w = l2 + e
	if l1+510-l1 == e {
		goto j
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(x)
	if x != 0 {
		e = e + 1
		goto i
	}
k:
	if e == 0 {
		goto d
	}
	y = l2 + e
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+-1)), 0, 1))))
	if z == 0 {
		goto e
	}
	if z == 47 {
		goto e
	}
	S = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(S)
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y+1)), 0, 1))) = b(T)
d:
	U = Fn52202(m, l2, c+592, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = l1
	A = 1007
	Fn52178(m, A, 0, c+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	f = A
	goto b
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l1
	*I(p.Add(a, u(c))) = 332432
	t = 1525
	Fn52178(m, t, 0, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = t
	goto b
g:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1, 1))))
	if P != 47 {
		goto c
	}
	if q != 0 {
		j = q
		goto f
	}
	goto c
a:
	return 0
j:
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2+e)), 0, 1))) = b(R)
	goto k
e:
	goto d
l:
	d = c + 64
	X = Fn9466(m, d, l2, 512)
	a = m.M
	Y = Fn9478(m, l2)
	a = m.M
	g = Y
m:
	k = 0
	if g == k {
		f = k
		goto b
	}
	Z = Fn52202(m, d, c+592, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto n
	}
	ab = Fn26155(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		f = k
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = l1
	C = 3632
	Fn52178(m, C, 0, c+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = C
	goto b
o:
	f = h
	goto b
n:
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g+d+-1)), 0, 1))) = b(h)
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if D == h {
		o = h
		goto p
	}
	E = 0
	F = D
	l = d
q:
	if F&255 == 47 {
		goto r
	}
	n = E
s:
	G = l + 1
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if H != 0 {
		E = n
		F = H
		l = G
		goto q
	}
	o = n
p:
	if o != 0 {
		goto t
	}
	J = 0
u:
	ae = Fn52068(m, d, d, d+J)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 4))) = ae - d
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	if u(K) < u(g) {
		g = K
		goto m
	}
	goto o
r:
	n = l
	goto s
t:
	J = o - d + 1
	goto u
}
func Fn24448(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, D, d, E, F, c, G, o, H, K, q, L, N, O, P, Q i
	var R, e, S, T, r, f, U, g, s, V, W, h, k, t, X, l i
	var Y, w, x, y, z, A, Z, C, aa i
	var ab, ac j
	_ = Q
	n = 0
	D = m.G0
	d = D - 80
	m.G0 = d
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn20689(m, d+12, E, F, n, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = o
	*J(p.Add(a, v(u(c))+52)) = 0
	*B(p.Add(a, v(u(c))+48)) = b(o)
	H = Fn24449(m, l0, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	q = 1
	if H != 0 {
		f = q
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	N = Fn24450(m, l0, c, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != 0 {
		f = q
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	Fn20793(m, e+124)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(c))+52))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 124, 4))) = T
	ac = *J(p.Add(a, v(u(c))+56))
	r = 0
	*I(p.Add(a, v(u(c))+60)) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 8))) = ac
	*J(p.Add(a, v(u(c))+52)) = 0
	f = r
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4))) = c + 52
	Fn20794(m, d+76)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(c))+20))
	s = *I(p.Add(a, v(u(c))+24))
	if g == s {
		goto d
	}
	V = *I(p.Add(a, v(u(c))+16))
	W = *I(p.Add(a, v(u(c))+36))
	h = g * 40
	k = g
e:
	t = base.I32_div_u_s(k, i(25))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(V+W<<2+t<<2)), 0, 4)))
	l = X + (h - t*1000)
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 4)))
	w = 1
	x = i(u(Y) >> (uint(w) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+12)), 0, 4))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4))) = x
	y = k + w
	if s != y {
		h = h + 40
		k = y
		goto e
	}
d:
	z = *I(p.Add(a, u(c)))
	A = 0
	*I(p.Add(a, u(c))) = A
	Z = *I(p.Add(a, v(u(c))+28))
	C = i(u(Z) >> 1)
	*I(p.Add(a, v(u(c))+24)) = C
	*I(p.Add(a, v(u(c))+20)) = C
	if z == A {
		goto f
	}
	Fn20692(m, c, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	m.G0 = d + 80
	return f
a:
	return 0
b:
	P = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Q = Fn24451(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto a
}
func Fn25182(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, b, r, s, T, U, t, g, V, W, X, w, x, y, z, Y i
	var l, f, h, c, Z, aa, A, C, ab, ac, ad, d, D, ae, af, ag i
	var n, E, ah, F, G, ai, aj, ak, H, o, k, K, al, L, N, O i
	var e, am, an, P, ao, ap, aq, q i
	var Q, R, ar, as j
	S = m.G0
	b = S - 32
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if r == s {
		z = 0
		goto e
	}
	T = *I(p.Add(a, u(l0)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	t = 0
	g = r
f:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T+U<<2+i(u(g)>>6)&67108860)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+g&255<<2)), 0, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 109, 1))))
	w = 1
	x = t + (X ^ w)
	y = g + w
	if s != y {
		t = x
		g = y
		goto f
	}
	z = x
e:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if z != Y {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l0
	l = b + 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	Q = 32
	R = base.I64_extend_i32_u(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = base.I64_extend_i32_u(h)<<(uint(Q)%64) | R
	c = *I(p.Add(a, v(u(f))+4))
	*J(p.Add(a, u(l))) = base.I64_extend_i32_u(c)<<(uint(Q)%64) | R
	if c == h {
		goto c
	}
	Z = *I(p.Add(a, u(f)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	A = 2
	C = Z + aa<<(uint(A)%32)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(c)>>6)&67108860)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+c&255<<(uint(A)%32))), 0, 4)))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 109, 1))))
	if ad != 1 {
		n = c
		goto b
	}
	d = c + 1
g:
	if h == d {
		goto h
	}
	D = 1
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(C+i(u(d)>>6)&67108860)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+d&255<<2)), 0, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 109, 1))))
	if ag != D {
		goto i
	}
	d = d + D
	goto g
a:
	m.G0 = b + 32
	return
j:
	E = *I(p.Add(a, v(u(b))+16))
	ah = *I(p.Add(a, v(u(b))+28))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	if E == F {
		goto a
	}
	G = *I(p.Add(a, v(u(b))+12))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	ak = *I(p.Add(a, v(u(l1))+4))
	H = *I(p.Add(a, v(u(b))+24))
	o = 0
	k = E
k:
	K = ak + o<<3
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ai+aj<<2+i(u(k)>>6)&67108860)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(al+k&255<<2)), 0, 4)))
	as = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 56, 8)))
	*J(p.Add(a, u(K))) = as
	*J(p.Add(a, v(u(L))+56)) = ar
	N = 1
	O = *I(p.Add(a, v(u(b))+12))
	e = k + N
l:
	if H != e {
		goto m
	}
	q = H
n:
	if q != F {
		o = o + N
		k = q
		goto k
	}
	goto a
c:
	goto j
b:
	*I(p.Add(a, v(u(l))+4)) = n
	goto c
i:
	n = d + 0
	goto b
h:
	n = h
	goto b
d:
	q = e + 0
	goto n
m:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	P = 2
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(am+an<<(uint(P)%32)+i(u(e)>>6)&67108860)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+e&255<<(uint(P)%32))), 0, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 109, 1))))
	if aq != 0 {
		e = e + 1
		goto l
	}
	goto d
	goto d
}
func Fn25246(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b6, b7, b8, b9, d, ca, cb, cc, cd, ce, cf, cg, ch, ad, ae i
	var ci, n, af, cj, ag, ah, ai, ck, o, aj, cl, ak, al, am, cm, q i
	var an, cn, ao, r, ap, co, cp, e, cq, cr, cs, ct, cu, cv, cw, cx i
	var aq, ar, cy, s, as, cz, at, au, av, cA, t, aw, cB, ax, ay, az i
	var cC, w, aA, cD, aB, x, aC, cE, cF, f, cG, cH, cI, cJ, cK, cL i
	var cM, cN, aD, aE, cO, y, aF, cP, aG, aH, aI, cQ, z, aJ, cR, aK i
	var aL, aM, cS, A, aN, cT, aO, C, aP, cU, cV, g, cW, cX, cY, cZ i
	var c0, c1, c2, c3, aQ, aR, c4, D, aS, c5, aT, aU, aV, c6, E, aW i
	var c7, aX, aY, aZ, c8, F, a0, c9, a1, G, a2, da, db, h, dc, dd i
	var de, df, dg, dh, di, dj, a3, a4, dk, H, a5, dl, a6, a7, a8, dm i
	var J, a9, dn, ba, bb, bc, do, K, bd, dp, be, L, bf, dq, bg, bh i
	var dr, N, bi, ds, j, dt, du, dv, dw, dx, dy, dz, dA, bj, bk, dB i
	var O, bl, dC, bm, bn, bo, dD, P, bp, dE, bq, br, bs, dF, Q, bt i
	var dG, bu, R, bv, dH, bw, bx, by, dI, S, bz, dJ, k, dK, dL, dM i
	var dN, dO, dP, dQ, dR, bA, bB, dS, T, bC, dT, bD, bE, bF, dU, U i
	var bG, dV, bH, bI, bJ, dW, V, bK, dX, bL, W, bM, dY, bN, bO, bP i
	var dZ, X, bQ, d0, l, d1, d2, d3, d4, d5, d6, d7, d8, bR, bS, d9 i
	var Y, bT, ea, bU, bV, bW, eb, Z, bX, ec, bY, bZ, b0, ed, aa, b1 i
	var ee, b2, ab, b3, ef, b4, ac, b5, eg i
	c = l0
K:
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	switch b6 + -10 {
	case 0:
		goto L
	default:
	case 3:
		goto M
	case 4:
		goto N
	case 5:
		goto O
	case 15:
		goto P
	case 16:
		goto Q
	case 17:
		goto R
	case 18:
		goto S
	case 19, 20, 21, 23, 26, 28, 29, 30, 31, 33, 34, 35:
		ac = 96
		goto s
	case 22:
		goto T
	case 25:
		goto U
	case 32:
		goto j
	}
i:
	return
B:
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 4)))
	c = eg
	goto K
s:
	b5 = c + ac
	goto B
j:
	ac = 100
	goto s
O:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 8, 4)))
	if bP == 0 {
		goto i
	}
	dZ = *I(p.Add(a, v(u(bO))+4))
	X = dZ
	bQ = bP << 2
V:
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	l = d0
W:
	d1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	switch d1 + -10 {
	case 0:
		goto X
	default:
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	case 15:
		goto ab
	case 16:
		goto ac
	case 17:
		goto ad
	case 18:
		goto ae
	case 19, 20, 21, 23, 26, 28, 29, 30, 31, 33, 34, 35:
		ab = 96
		goto t
	case 22:
		goto af
	case 25:
		goto ag
	case 32:
		goto k
	}
a:
	b4 = bQ + -4
	if b4 != 0 {
		X = X + 4
		bQ = b4
		goto V
	}
	goto i
N:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 8, 4)))
	if by == 0 {
		goto i
	}
	dI = *I(p.Add(a, v(u(bx))+4))
	S = dI
	bz = by << 2
ah:
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	k = dJ
ai:
	dK = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	switch dK + -10 {
	case 0:
		goto aj
	default:
	case 3:
		goto ak
	case 4:
		goto al
	case 5:
		goto am
	case 15:
		goto an
	case 16:
		goto ao
	case 17:
		goto ap
	case 18:
		goto aq
	case 19, 20, 21, 23, 26, 28, 29, 30, 31, 33, 34, 35:
		W = 96
		goto u
	case 22:
		goto ar
	case 25:
		goto as
	case 32:
		goto l
	}
b:
	bN = bz + -4
	if bN != 0 {
		S = S + 4
		bz = bN
		goto ah
	}
	goto i
M:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 8, 4)))
	if bh == 0 {
		goto i
	}
	dr = *I(p.Add(a, v(u(bg))+4))
	N = dr
	bi = bh << 2
at:
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	j = ds
au:
	dt = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	switch dt + -10 {
	case 0:
		goto av
	default:
	case 3:
		goto aw
	case 4:
		goto ax
	case 5:
		goto ay
	case 15:
		goto az
	case 16:
		goto aA
	case 17:
		goto aB
	case 18:
		goto aC
	case 19, 20, 21, 23, 26, 28, 29, 30, 31, 33, 34, 35:
		R = 96
		goto v
	case 22:
		goto aD
	case 25:
		goto aE
	case 32:
		goto m
	}
c:
	bw = bi + -4
	if bw != 0 {
		N = N + 4
		bi = bw
		goto at
	}
	goto i
U:
	b5 = c + 96
	goto B
T:
	db = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	h = db
aF:
	dc = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	switch dc + -10 {
	case 0:
		goto aG
	default:
	case 3:
		goto aH
	case 4:
		goto aI
	case 5:
		goto aJ
	case 15:
		goto aK
	case 16:
		goto aL
	case 17:
		goto aM
	case 18:
		goto aN
	case 19, 20, 21, 23, 26, 28, 29, 30, 31, 33, 34, 35:
		L = 96
		goto w
	case 22:
		goto aO
	case 25:
		goto aP
	case 32:
		goto n
	}
d:
	ac = 108
	goto s
S:
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	g = cV
aQ:
	cW = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	switch cW + -10 {
	case 0:
		goto aR
	default:
	case 3:
		goto aS
	case 4:
		goto aT
	case 5:
		goto aU
	case 15:
		goto aV
	case 16:
		goto aW
	case 17:
		goto aX
	case 18:
		goto aY
	case 19, 20, 21, 23, 26, 28, 29, 30, 31, 33, 34, 35:
		G = 96
		goto x
	case 22:
		goto aZ
	case 25:
		goto a0
	case 32:
		goto o
	}
e:
	goto j
R:
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	f = cF
a1:
	cG = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	switch cG + -10 {
	case 0:
		goto a2
	default:
	case 3:
		goto a3
	case 4:
		goto a4
	case 5:
		goto a5
	case 15:
		goto a6
	case 16:
		goto a7
	case 17:
		goto a8
	case 18:
		goto a9
	case 19, 20, 21, 23, 26, 28, 29, 30, 31, 33, 34, 35:
		C = 96
		goto y
	case 22:
		goto ba
	case 25:
		goto bb
	case 32:
		goto p
	}
f:
	goto j
Q:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	e = cp
bc:
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	switch cq + -10 {
	case 0:
		goto bd
	default:
	case 3:
		goto be
	case 4:
		goto bf
	case 5:
		goto bg
	case 15:
		goto bh
	case 16:
		goto bi
	case 17:
		goto bj
	case 18:
		goto bk
	case 19, 20, 21, 23, 26, 28, 29, 30, 31, 33, 34, 35:
		x = 96
		goto z
	case 22:
		goto bl
	case 25:
		goto bm
	case 32:
		goto q
	}
g:
	goto j
P:
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	d = b9
bn:
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	switch ca + -10 {
	case 0:
		goto bo
	default:
	case 3:
		goto bp
	case 4:
		goto bq
	case 5:
		goto br
	case 15:
		goto bs
	case 16:
		goto bt
	case 17:
		goto bu
	case 18:
		goto bv
	case 19, 20, 21, 23, 26, 28, 29, 30, 31, 33, 34, 35:
		r = 96
		goto A
	case 22:
		goto bw
	case 25:
		goto bx
	case 32:
		goto r
	}
h:
	goto j
L:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b8 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 1))) = b(b8)
	return
C:
	co = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	d = co
	goto bn
A:
	ap = d + r
	goto C
r:
	r = 100
	goto A
br:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	if am == 0 {
		goto h
	}
	cm = *I(p.Add(a, v(u(al))+4))
	q = cm
	an = am << 2
by:
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn25246(m, cn, l1)
	a = m.M
	ao = an + -4
	if ao != 0 {
		q = q + 4
		an = ao
		goto by
	}
	goto h
bq:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	if ai == 0 {
		goto h
	}
	ck = *I(p.Add(a, v(u(ah))+4))
	o = ck
	aj = ai << 2
bz:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn25246(m, cl, l1)
	a = m.M
	ak = aj + -4
	if ak != 0 {
		o = o + 4
		aj = ak
		goto bz
	}
	goto h
bp:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	if ae == 0 {
		goto h
	}
	ci = *I(p.Add(a, v(u(ad))+4))
	n = ci
	af = ae << 2
bA:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn25246(m, cj, l1)
	a = m.M
	ag = af + -4
	if ag != 0 {
		n = n + 4
		af = ag
		goto bA
	}
	goto h
bx:
	ap = d + 96
	goto C
bw:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn25246(m, ch, l1)
	a = m.M
	r = 108
	goto A
bv:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn25246(m, cg, l1)
	a = m.M
	goto r
bu:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn25246(m, cf, l1)
	a = m.M
	goto r
bt:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn25246(m, ce, l1)
	a = m.M
	goto r
bs:
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	Fn25246(m, cd, l1)
	a = m.M
	goto r
bo:
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	cc = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(cb)), 0, 1))) = b(cc)
	goto h
D:
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	e = cE
	goto bc
z:
	aC = e + x
	goto D
q:
	x = 100
	goto z
bg:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 4)))
	if az == 0 {
		goto g
	}
	cC = *I(p.Add(a, v(u(ay))+4))
	w = cC
	aA = az << 2
bB:
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Fn25246(m, cD, l1)
	a = m.M
	aB = aA + -4
	if aB != 0 {
		w = w + 4
		aA = aB
		goto bB
	}
	goto g
bf:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	if av == 0 {
		goto g
	}
	cA = *I(p.Add(a, v(u(au))+4))
	t = cA
	aw = av << 2
bC:
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn25246(m, cB, l1)
	a = m.M
	ax = aw + -4
	if ax != 0 {
		t = t + 4
		aw = ax
		goto bC
	}
	goto g
be:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4)))
	if ar == 0 {
		goto g
	}
	cy = *I(p.Add(a, v(u(aq))+4))
	s = cy
	as = ar << 2
bD:
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn25246(m, cz, l1)
	a = m.M
	at = as + -4
	if at != 0 {
		s = s + 4
		as = at
		goto bD
	}
	goto g
bm:
	aC = e + 96
	goto D
bl:
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	Fn25246(m, cx, l1)
	a = m.M
	x = 108
	goto z
bk:
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	Fn25246(m, cw, l1)
	a = m.M
	goto q
bj:
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	Fn25246(m, cv, l1)
	a = m.M
	goto q
bi:
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	Fn25246(m, cu, l1)
	a = m.M
	goto q
bh:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	Fn25246(m, ct, l1)
	a = m.M
	goto q
bd:
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	cs = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(cr)), 0, 1))) = b(cs)
	goto g
E:
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	f = cU
	goto a1
y:
	aP = f + C
	goto E
p:
	C = 100
	goto y
a5:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 4)))
	if aM == 0 {
		goto f
	}
	cS = *I(p.Add(a, v(u(aL))+4))
	A = cS
	aN = aM << 2
bE:
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn25246(m, cT, l1)
	a = m.M
	aO = aN + -4
	if aO != 0 {
		A = A + 4
		aN = aO
		goto bE
	}
	goto f
a4:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 100, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 8, 4)))
	if aI == 0 {
		goto f
	}
	cQ = *I(p.Add(a, v(u(aH))+4))
	z = cQ
	aJ = aI << 2
bF:
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Fn25246(m, cR, l1)
	a = m.M
	aK = aJ + -4
	if aK != 0 {
		z = z + 4
		aJ = aK
		goto bF
	}
	goto f
a3:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 8, 4)))
	if aE == 0 {
		goto f
	}
	cO = *I(p.Add(a, v(u(aD))+4))
	y = cO
	aF = aE << 2
bG:
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn25246(m, cP, l1)
	a = m.M
	aG = aF + -4
	if aG != 0 {
		y = y + 4
		aF = aG
		goto bG
	}
	goto f
bb:
	aP = f + 96
	goto E
ba:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	Fn25246(m, cN, l1)
	a = m.M
	C = 108
	goto y
a9:
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	Fn25246(m, cM, l1)
	a = m.M
	goto p
a8:
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	Fn25246(m, cL, l1)
	a = m.M
	goto p
a7:
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	Fn25246(m, cK, l1)
	a = m.M
	goto p
a6:
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	Fn25246(m, cJ, l1)
	a = m.M
	goto p
a2:
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	cI = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 1))) = b(cI)
	goto f
F:
	da = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	g = da
	goto aQ
x:
	a2 = g + G
	goto F
o:
	G = 100
	goto x
aU:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 100, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 8, 4)))
	if aZ == 0 {
		goto e
	}
	c8 = *I(p.Add(a, v(u(aY))+4))
	F = c8
	a0 = aZ << 2
bH:
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	Fn25246(m, c9, l1)
	a = m.M
	a1 = a0 + -4
	if a1 != 0 {
		F = F + 4
		a0 = a1
		goto bH
	}
	goto e
aT:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 100, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 8, 4)))
	if aV == 0 {
		goto e
	}
	c6 = *I(p.Add(a, v(u(aU))+4))
	E = c6
	aW = aV << 2
bI:
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Fn25246(m, c7, l1)
	a = m.M
	aX = aW + -4
	if aX != 0 {
		E = E + 4
		aW = aX
		goto bI
	}
	goto e
aS:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 8, 4)))
	if aR == 0 {
		goto e
	}
	c4 = *I(p.Add(a, v(u(aQ))+4))
	D = c4
	aS = aR << 2
bJ:
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	Fn25246(m, c5, l1)
	a = m.M
	aT = aS + -4
	if aT != 0 {
		D = D + 4
		aS = aT
		goto bJ
	}
	goto e
a0:
	a2 = g + 96
	goto F
aZ:
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4)))
	Fn25246(m, c3, l1)
	a = m.M
	G = 108
	goto x
aY:
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4)))
	Fn25246(m, c2, l1)
	a = m.M
	goto o
aX:
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4)))
	Fn25246(m, c1, l1)
	a = m.M
	goto o
aW:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4)))
	Fn25246(m, c0, l1)
	a = m.M
	goto o
aV:
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4)))
	Fn25246(m, cZ, l1)
	a = m.M
	goto o
aR:
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	cY = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(cX)), 0, 1))) = b(cY)
	goto e
G:
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	h = dq
	goto aF
w:
	bf = h + L
	goto G
n:
	L = 100
	goto w
aJ:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 100, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 8, 4)))
	if bc == 0 {
		goto d
	}
	do = *I(p.Add(a, v(u(bb))+4))
	K = do
	bd = bc << 2
bK:
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	Fn25246(m, dp, l1)
	a = m.M
	be = bd + -4
	if be != 0 {
		K = K + 4
		bd = be
		goto bK
	}
	goto d
aI:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 100, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 8, 4)))
	if a8 == 0 {
		goto d
	}
	dm = *I(p.Add(a, v(u(a7))+4))
	J = dm
	a9 = a8 << 2
bL:
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	Fn25246(m, dn, l1)
	a = m.M
	ba = a9 + -4
	if ba != 0 {
		J = J + 4
		a9 = ba
		goto bL
	}
	goto d
aH:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 104, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 8, 4)))
	if a4 == 0 {
		goto d
	}
	dk = *I(p.Add(a, v(u(a3))+4))
	H = dk
	a5 = a4 << 2
bM:
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	Fn25246(m, dl, l1)
	a = m.M
	a6 = a5 + -4
	if a6 != 0 {
		H = H + 4
		a5 = a6
		goto bM
	}
	goto d
aP:
	bf = h + 96
	goto G
aO:
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4)))
	Fn25246(m, dj, l1)
	a = m.M
	L = 108
	goto w
aN:
	di = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4)))
	Fn25246(m, di, l1)
	a = m.M
	goto n
aM:
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4)))
	Fn25246(m, dh, l1)
	a = m.M
	goto n
aL:
	dg = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4)))
	Fn25246(m, dg, l1)
	a = m.M
	goto n
aK:
	df = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4)))
	Fn25246(m, df, l1)
	a = m.M
	goto n
aG:
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	de = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(dd)), 0, 1))) = b(de)
	goto d
H:
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4)))
	j = dH
	goto au
v:
	bv = j + R
	goto H
m:
	R = 100
	goto v
ay:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 100, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 8, 4)))
	if bs == 0 {
		goto c
	}
	dF = *I(p.Add(a, v(u(br))+4))
	Q = dF
	bt = bs << 2
bN:
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	Fn25246(m, dG, l1)
	a = m.M
	bu = bt + -4
	if bu != 0 {
		Q = Q + 4
		bt = bu
		goto bN
	}
	goto c
ax:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 100, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 8, 4)))
	if bo == 0 {
		goto c
	}
	dD = *I(p.Add(a, v(u(bn))+4))
	P = dD
	bp = bo << 2
bO:
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Fn25246(m, dE, l1)
	a = m.M
	bq = bp + -4
	if bq != 0 {
		P = P + 4
		bp = bq
		goto bO
	}
	goto c
aw:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 104, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 8, 4)))
	if bk == 0 {
		goto c
	}
	dB = *I(p.Add(a, v(u(bj))+4))
	O = dB
	bl = bk << 2
bP:
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Fn25246(m, dC, l1)
	a = m.M
	bm = bl + -4
	if bm != 0 {
		O = O + 4
		bl = bm
		goto bP
	}
	goto c
aE:
	bv = j + 96
	goto H
aD:
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 96, 4)))
	Fn25246(m, dA, l1)
	a = m.M
	R = 108
	goto v
aC:
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 96, 4)))
	Fn25246(m, dz, l1)
	a = m.M
	goto m
aB:
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 96, 4)))
	Fn25246(m, dy, l1)
	a = m.M
	goto m
aA:
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 96, 4)))
	Fn25246(m, dx, l1)
	a = m.M
	goto m
az:
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 96, 4)))
	Fn25246(m, dw, l1)
	a = m.M
	goto m
av:
	du = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	dv = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(du)), 0, 1))) = b(dv)
	goto c
I:
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	k = dY
	goto ai
u:
	bM = k + W
	goto I
l:
	W = 100
	goto u
am:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 100, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 8, 4)))
	if bJ == 0 {
		goto b
	}
	dW = *I(p.Add(a, v(u(bI))+4))
	V = dW
	bK = bJ << 2
bQ:
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	Fn25246(m, dX, l1)
	a = m.M
	bL = bK + -4
	if bL != 0 {
		V = V + 4
		bK = bL
		goto bQ
	}
	goto b
al:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 100, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 8, 4)))
	if bF == 0 {
		goto b
	}
	dU = *I(p.Add(a, v(u(bE))+4))
	U = dU
	bG = bF << 2
bR:
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	Fn25246(m, dV, l1)
	a = m.M
	bH = bG + -4
	if bH != 0 {
		U = U + 4
		bG = bH
		goto bR
	}
	goto b
ak:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 8, 4)))
	if bB == 0 {
		goto b
	}
	dS = *I(p.Add(a, v(u(bA))+4))
	T = dS
	bC = bB << 2
bS:
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Fn25246(m, dT, l1)
	a = m.M
	bD = bC + -4
	if bD != 0 {
		T = T + 4
		bC = bD
		goto bS
	}
	goto b
as:
	bM = k + 96
	goto I
ar:
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4)))
	Fn25246(m, dR, l1)
	a = m.M
	W = 108
	goto u
aq:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4)))
	Fn25246(m, dQ, l1)
	a = m.M
	goto l
ap:
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4)))
	Fn25246(m, dP, l1)
	a = m.M
	goto l
ao:
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4)))
	Fn25246(m, dO, l1)
	a = m.M
	goto l
an:
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4)))
	Fn25246(m, dN, l1)
	a = m.M
	goto l
aj:
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	dM = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(dL)), 0, 1))) = b(dM)
	goto b
J:
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 0, 4)))
	l = ef
	goto W
t:
	b3 = l + ab
	goto J
k:
	ab = 100
	goto t
aa:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 100, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 8, 4)))
	if b0 == 0 {
		goto a
	}
	ed = *I(p.Add(a, v(u(bZ))+4))
	aa = ed
	b1 = b0 << 2
bT:
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	Fn25246(m, ee, l1)
	a = m.M
	b2 = b1 + -4
	if b2 != 0 {
		aa = aa + 4
		b1 = b2
		goto bT
	}
	goto a
Z:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 100, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 8, 4)))
	if bW == 0 {
		goto a
	}
	eb = *I(p.Add(a, v(u(bV))+4))
	Z = eb
	bX = bW << 2
bU:
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	Fn25246(m, ec, l1)
	a = m.M
	bY = bX + -4
	if bY != 0 {
		Z = Z + 4
		bX = bY
		goto bU
	}
	goto a
Y:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 8, 4)))
	if bS == 0 {
		goto a
	}
	d9 = *I(p.Add(a, v(u(bR))+4))
	Y = d9
	bT = bS << 2
bV:
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Fn25246(m, ea, l1)
	a = m.M
	bU = bT + -4
	if bU != 0 {
		Y = Y + 4
		bT = bU
		goto bV
	}
	goto a
ag:
	b3 = l + 96
	goto J
af:
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	Fn25246(m, d8, l1)
	a = m.M
	ab = 108
	goto t
ae:
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	Fn25246(m, d7, l1)
	a = m.M
	goto k
ad:
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	Fn25246(m, d6, l1)
	a = m.M
	goto k
ac:
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	Fn25246(m, d5, l1)
	a = m.M
	goto k
ab:
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	Fn25246(m, d4, l1)
	a = m.M
	goto k
X:
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d3 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d2)), 0, 1))) = b(d3)
	goto a
}
func Fn25993(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, d, G, l, n, H, K, e, L, q, f, r, c, N, b, s i
	var g, O, t, P, w, h, Q, x, R, y, z, o, S, T, A, B i
	var C, D, U, V, E, W i
	var X, Y, k, Z, aa, ab, ac j
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(F) {
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	l = *I(p.Add(a, v(u(d))+4))
	n = l1 << 6
	if u(G-l) < u(n) {
		goto b
	}
	*I(p.Add(a, v(u(d))+4)) = l + n
	e = l
c:
	if e != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	H = Fn52150(m, d, n)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		e = H
		goto c
	}
	return 0
d:
	L = *I(p.Add(a, v(u(l0))+8))
	if L == 0 {
		goto e
	}
	q = 0
	f = q
	r = q
f:
	c = e + f
	N = *I(p.Add(a, v(u(l0))+4))
	b = N + f
	X = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = X
	s = 8
	g = b + s
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 8))) = Y
	k = 0
	*J(p.Add(a, u(g))) = k
	*J(p.Add(a, u(b))) = k
	O = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(b))) = O
	t = 28
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 4))) = P
	w = 24
	h = b + w
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 4))) = Q
	x = 20
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b+x)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 4))) = R
	y = 16
	z = c + y
	o = b + y
	S = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = k
	T = *I(p.Add(a, u(z)))
	*I(p.Add(a, u(o))) = T
	A = 56
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(b+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+A)), 0, 8))) = Z
	B = 48
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(b+B)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+B)), 0, 8))) = aa
	C = 40
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(b+C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+C)), 0, 8))) = ab
	D = 32
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(b+D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+D)), 0, 8))) = ac
	U = *I(p.Add(a, u(h)))
	if U == 0 {
		goto g
	}
	*I(p.Add(a, u(h))) = 0
g:
	V = *I(p.Add(a, u(g)))
	if V == 0 {
		goto h
	}
	*I(p.Add(a, u(g))) = 0
h:
	E = r + 1
	W = *I(p.Add(a, v(u(l0))+8))
	if u(E) < u(W) {
		f = f + 64
		r = E
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = e
	goto a
}
func Fn26422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, c, o, K, x, f, y, q, L, r, N, g, h, s, z, A i
	var C, D, E, O, k, F, P, e, l, t, n, w, Q, R, d, T i
	var G, U, V, W, X, Y, Z, aa, ab, ac, H i
	var ad j
	J = m.G0
	c = J - 32
	m.G0 = c
	if l2&256 == 0 {
		goto b
	}
	o = Fn9478(m, l1)
	a = m.M
	if l0 == 0 {
		goto h
	}
	K = Fn9478(m, l0)
	a = m.M
	x = o + K
	f = c - (x+18)&-16
	m.G0 = f
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = y
	*I(p.Add(a, v(u(c))+4)) = l1
	*I(p.Add(a, u(c))) = 545311
	q = f + 1
	L = m.G0
	r = L - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = c
	if l0 == y {
		E = q
		goto c
	}
	N = *I(p.Add(a, v(u(r))+12))
	g = q
	h = l0
	s = N
d:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(z)
	if z == 0 {
		goto i
	}
	A = 1
	g = g + A
	h = h + A
	goto d
e:
	m.G0 = c + 32
	return H
b:
	H = 0
	goto e
a:
	Q = l2 & 127
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(Q)
	R = *I(p.Add(a, base.MemoryEA(m, 0, 17906092, 4)))
	d = Fn9782(m, c+20, n, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	G = Fn26423(m, R, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto j
	}
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < Z {
		goto k
	}
	aa = *I(p.Add(a, u(d)))
	ab = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
k:
	if G == 0 {
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	H = ac
	goto e
h:
	e = c - (o+17)&-16
	m.G0 = e
	l = o + 1
	if l == 0 {
		t = l
		n = e
		w = e
		goto a
	}
	base.MemoryCopy(m, e+1, l1, l)
	t = l
	n = e
	w = e
	goto a
l:
	k = q
m:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if F == 45 {
		goto n
	}
	if F != 0 {
		goto g
	}
	t = x + 2
	n = f
	w = f
	goto a
c:
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(O)
	goto l
o:
	E = g
	goto c
i:
	C = s + 4
	*I(p.Add(a, v(u(r))+12)) = C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if D != 0 {
		h = D
		s = C
		goto d
	}
	goto o
g:
	k = k + 1
	goto m
n:
	P = 95
	*B(p.Add(a, u(k))) = b(P)
	goto g
j:
	V = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = w
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < W {
		goto p
	}
	X = *I(p.Add(a, u(d)))
	Y = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, X, Y&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
f:
	return 0
	goto f
}
func Fn26513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, e, t, w, x, y, f, z, g, A, l, C, D, E, F i
	var n, G, H, J, h, o, K, L, N, O, j, P, k, Q, q, R i
	var S, T, U, r, V, W, X, d i
	s = m.G0
	c = s - 32
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 356, 4)))
	if e == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i) i)(m, e, l1, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto d
	}
	f = *I(p.Add(a, v(u(l0))+356))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 98, 1))))
	if z != 243 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 5
	*I(p.Add(a, v(u(c))+20)) = 15078284
	*I(p.Add(a, v(u(c))+16)) = 0
	g = 1
	*B(p.Add(a, v(u(c))+12)) = b(g)
	*I(p.Add(a, v(u(c))+8)) = 8
	A = *I(p.Add(a, base.MemoryEA(m, 12, 15078284, 4)))
	if A&4096 != 0 {
		goto e
	}
	l = 3
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l
	C = *I(p.Add(a, u(f)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 56, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i) i)(m, f, l1, c+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		d = g
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+356))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 96, 4)))
	m.T0[H].(func(*base.Module, i))(m, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	h = *I(p.Add(a, v(u(l0))+352))
	if h == 0 {
		goto g
	}
	o = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 44, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i) i)(m, h, l1, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto d
	}
	j = *I(p.Add(a, v(u(l0))+352))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 98, 1))))
	if P != 243 {
		d = o
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 5
	*I(p.Add(a, v(u(c))+20)) = 15078284
	*I(p.Add(a, v(u(c))+16)) = 0
	k = 1
	*B(p.Add(a, v(u(c))+12)) = b(k)
	*I(p.Add(a, v(u(c))+8)) = 8
	Q = *I(p.Add(a, base.MemoryEA(m, 12, 15078284, 4)))
	if Q&4096 != 0 {
		goto h
	}
	q = 3
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = q
	R = *I(p.Add(a, u(j)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 56, 4)))
	T = m.T0[S].(func(*base.Module, i, i, i) i)(m, j, l1, c+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		d = k
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+352))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 96, 4)))
	m.T0[W].(func(*base.Module, i))(m, r)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
g:
	d = 0
b:
	m.G0 = c + 32
	return d
d:
	d = 1
	goto b
a:
	return 0
e:
	l = g
	goto f
h:
	q = k
	goto i
}
func Fn26592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, F, d, q, G, H, c, K, L, N, O, e, P, k, Q, r i
	var s, R, h, t, S, w, T, U, x, V, l, n, W, X, g, Y i
	var Z, y, z, aa, ab, ac, A, ad, ae, o, af, ag, f, ah, C i
	var D, ai, aj j
	E = l2
	F = m.G0
	d = F - 32
	m.G0 = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = D
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 304, 4)))
	*J(p.Add(a, v(u(d))+8)) = D
	c = m.T0[H].(func(*base.Module, i, i, i) i)(m, q, d+8, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 224, 4)))
	m.T0[N].(func(*base.Module, i))(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = *I(p.Add(a, u(l1)))
	if c == e {
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 68, 4)))
	if P != 0 {
		goto h
	}
	k = e + 56
i:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = Q
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, v(u(d))+16)) = ai
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	s = *I(p.Add(a, v(u(l0))+36))
	if r == s {
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 364, 4)))
	h = R
	t = r - s
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if S == e {
		goto k
	}
	w = t + -1
	if w == 0 {
		goto b
	}
	h = h + 4
	t = w
	goto j
e:
	m.G0 = d + 32
	return C
c:
	C = 1
	goto e
a:
	return 0
d:
	C = 0
	goto e
h:
	k = e + 68
	goto i
l:
	l = *I(p.Add(a, v(u(l0))+36))
	n = *I(p.Add(a, v(u(l0))+40))
	if l == n {
		z = l
		goto f
	}
	W = *I(p.Add(a, v(u(l0))+32))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	g = l
m:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(W+X<<2+i(u(g)>>6)&67108860)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+g&255<<2)), 0, 4)))
	if Z == c {
		z = g
		goto f
	}
	y = g + 1
	if n != y {
		g = y
		goto m
	}
	f = c
g:
	*I(p.Add(a, u(l1))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 109, 1))) = b(E)
	aj = *J(p.Add(a, v(u(d))+16))
	*J(p.Add(a, v(u(f))+56)) = aj
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+64)), 0, 1))) = b(ah)
	goto d
b:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	*I(p.Add(a, v(u(c))+92)) = T + 1
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 4)))
	x = U + -1
	*I(p.Add(a, v(u(e))+92)) = x
	if x != 0 {
		goto b
	}
	V = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 1))) = b(V)
	goto l
k:
	*I(p.Add(a, u(h))) = c
	goto b
f:
	if z == n {
		f = c
		goto g
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 228, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 4)))
	A = Fn9693(m, 212, ac, 9685386)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if A == 0 {
		goto c
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	o = Fn13131(m, A, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 92, 4)))
	*I(p.Add(a, v(u(o))+92)) = ag + 1
	f = o
	goto g
}
func Fn27041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, E, f, F, l, n, c, d, G, b, H, J, K, L, o, N i
	var O, q, P, Q, R, r, T, U, g, V, W, X, s, t, Y, Z i
	var aa, ab, ac, w, ad, ae, x, af, ag, ah, y, ai, aj, h, ak, al i
	var am, z, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, j, A i
	var e, az, B, C, k i
	_ = az
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 168, 4)))
	f = m.T0[E].(func(*base.Module, i) i)(m, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if l == n {
		return 0
	}
	c = l
	d = 0
c:
	if d != l0 {
		goto d
	}
	return l0
a:
	return 0
e:
	return k
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	b = G + 4
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 56, 4)))
	K = m.T0[J].(func(*base.Module, i) i)(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		j = d
		goto f
	}
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	N = *I(p.Add(a, u(b)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	q = m.T0[O].(func(*base.Module, i) i)(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+-48)), 0, 4)))
	r = q + R
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	g = m.T0[U].(func(*base.Module, i) i)(m, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if X < 0 {
		goto g
	}
	s = g
h:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 104, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ac+d<<2)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 20, 4)))
	x = m.T0[ae].(func(*base.Module, i) i)(m, w+4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+-48)), 0, 4)))
	y = x + ah
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 20, 4)))
	h = m.T0[aj].(func(*base.Module, i) i)(m, y)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if am < 0 {
		goto i
	}
	z = h
j:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 112, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 32, 4)))
	ap = m.T0[ao].(func(*base.Module, i, i, i) i)(m, o, s, z)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		k = d
		goto b
	}
	ar = *I(p.Add(a, u(b)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 56, 4)))
	at = m.T0[as].(func(*base.Module, i) i)(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto k
	}
	av = *I(p.Add(a, u(b)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 72, 4)))
	ax = m.T0[aw].(func(*base.Module, i) i)(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		k = d
		goto b
	}
k:
	j = d + 1
f:
	A = c + 4
	e = *I(p.Add(a, v(u(f))+4))
	az = base.B2i32(c == e)
	if c == e {
		goto l
	}
	B = A
m:
	if c == e {
		goto n
	}
	C = A
o:
	if C != n {
		c = B
		d = j
		goto c
	}
	k = j
b:
	goto e
g:
	s = W
	goto h
i:
	z = al
	goto j
l:
	B = c
	goto m
n:
	C = e
	goto o
}
func Fn27429(m *base.Module, l0 int32) int32 {
	a := m.M
	var X, Y, f, w, x, g, b, Z, aa, y, ab, z, ac, ad, ae, A i
	var af, ag, ah, ai, aj, ak, al, am, an, ao, C, c, ap, aq, ar, as i
	var D, h, j, k, E, F, G, J, K, l, L, at, N, n, o, q i
	var O, P, Q, R, S, r, s, T, U, t, d, au, av, V, aw, ax i
	var ay, az, aA, aB, aC, W, e i
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 1))))
	if Y&2 == 0 {
		goto f
	}
	f = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if x == f {
		e = f
		goto b
	}
	g = w + 4
	b = x
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa+i(u(y)>>3))), 0, 1))))
	if i(u(ab)>>(uint(y&7)%32))&1 == 0 {
		goto h
	}
	z = *I(p.Add(a, v(u(b))+12))
	if z == 0 {
		goto i
	}
	ac = *I(p.Add(a, v(u(l0))+60))
	ad = *I(p.Add(a, v(u(b))+24))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 56, 4)))
	A = (z - ae) & 255
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac+A)), 0, 1))))
	ag = *I(p.Add(a, v(u(l0))+56))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag+A)), 0, 1))))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 106, 1))))
	if (af^ah)&ai != 0 {
		goto a
	}
i:
	aj = *I(p.Add(a, u(l0)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 368, 4)))
	al = *I(p.Add(a, u(b)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 196, 4)))
	an = m.T0[am].(func(*base.Module, i, i) i)(m, b, ak)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	if an != 0 {
		goto a
	}
h:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if C != 0 {
		g = g + 4
		b = C
		goto g
	}
	e = f
b:
	return e
a:
	return 1
f:
	c = *I(p.Add(a, u(l0)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 400, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 404, 4)))
	if ap != 0-aq {
		goto j
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	D = *I(p.Add(a, v(u(c))+304))
	h = 0
	if D == h {
		l = h
		goto d
	}
	j = ar
	k = as
	E = D
k:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if F != G {
		goto l
	}
	J = 1
	K = E + -1
	if K != 0 {
		j = j + J
		k = k + J
		E = K
		goto k
	}
	l = h
d:
	return base.B2i32(l != 0)
c:
	return 0
j:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	at = *I(p.Add(a, v(u(c))+368))
	N = *I(p.Add(a, v(u(c))+356))
	n = 0
	if N == n {
		r = n
		goto e
	}
	o = L
	q = L + at
	O = N
m:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if P != Q {
		goto n
	}
	R = 1
	S = O + -1
	if S != 0 {
		o = o + R
		q = q + R
		O = S
		goto m
	}
	r = n
e:
	if r != 0 {
		goto a
	}
	s = 0
	T = *I(p.Add(a, v(u(l0))+48))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if U == s {
		e = s
		goto b
	}
	t = T + 4
	d = U
o:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 2))))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(av+i(u(V)>>3))), 0, 1))))
	if i(u(aw)>>(uint(V&7)%32))&1 == 0 {
		goto p
	}
	ax = *I(p.Add(a, u(l0)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 368, 4)))
	az = *I(p.Add(a, u(d)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 196, 4)))
	aB = m.T0[aA].(func(*base.Module, i, i) i)(m, d, ay)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	if aB != 0 {
		goto a
	}
p:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if W != 0 {
		t = t + 4
		d = W
		goto o
	}
	e = s
	goto b
l:
	l = F - G
	goto d
n:
	r = P - Q
	goto e
}
func Fn27602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int64 {
	a := m.M
	var Z, g, t, aa, ab, E, ac, F, d, c, ad, h, ae, af, G, ag i
	var H, k, ah, w, l, ai, J, e, f, K, L, aj, n, o, N, x i
	var O, y, ak, al, am, an, P, Q, R, ao, S, T, q, z, U, V i
	var A, ap, aq, C, W, X, D, ar, as i
	var r, s, Y j
	Z = m.G0
	g = Z - 16
	m.G0 = g
	if l3 != 0 {
		goto f
	}
	t = 15078284
g:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 108, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 24, 4)))
	E = m.T0[ab].(func(*base.Module, i, i, i) i)(m, t, l1, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = F
	if E != 0 {
		goto h
	}
	Y = 0
i:
	m.G0 = g + 16
	return Y
f:
	t = l3
	goto g
a:
	return 0
h:
	d = l1 + E
	c = l1
	r = 0
j:
	if l3 == 0 {
		goto b
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 84, 4)))
	if u(ad) < 2 {
		goto b
	}
	if u(c) < u(d) {
		goto k
	}
	q = c
	z = 1
c:
	U = q
	V = z
	A = q - c
l:
	ap = Fn27604(m, l0, c, A, l3)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	C = U
	W = V
	X = A
	D = ap
m:
	if D != 0 {
		goto n
	}
	ar = *I(p.Add(a, u(l5)))
	if ar != 0 {
		s = r
		goto d
	}
	*I(p.Add(a, u(l5))) = X
	*I(p.Add(a, u(l4))) = c
	as = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))) = b(as)
	s = r
d:
	if u(C) < u(d) {
		c = C + W
		r = s
		goto j
	}
	Y = s
	goto i
b:
	if c == d {
		e = c
		goto e
	}
	l = c
o:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if ai == 44 {
		e = l
		goto e
	}
	J = l + 1
	if J != d {
		l = J
		goto o
	}
	e = d
e:
	f = e - c
	if l3 != 0 {
		U = e
		V = 1
		A = f
		goto l
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if L != 0 {
		goto p
	}
q:
	T = 0
r:
	C = e
	W = 1
	X = f
	D = T
	goto m
k:
	h = c
s:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 32, 4)))
	G = m.T0[af].(func(*base.Module, i, i, i, i) i)(m, l3, g+12, h, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	H = 1
	if H < G {
		goto t
	}
	k = H
u:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if ah == 44 {
		q = h
		z = k
		goto c
	}
	w = h + k
	if u(w) < u(d) {
		h = w
		goto s
	}
	q = w
	z = k
	goto c
t:
	k = G
	goto u
p:
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	n = L
	o = 1
v:
	if f == 0 {
		R = n
		goto w
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 44, 4)))
	x = n
	O = f
	y = c
x:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(N+ak)), 0, 1))))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(N+am)), 0, 1))))
	if al != an {
		goto y
	}
	P = 1
	Q = O + -1
	if Q != 0 {
		x = x + P
		O = Q
		y = y + P
		goto x
	}
	R = n + f
w:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if ao == 0 {
		T = o
		goto r
	}
y:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(K+o<<2)), 0, 4)))
	if S != 0 {
		n = S
		o = o + 1
		goto v
	}
	goto q
n:
	s = j(1)<<(uint(base.I64_extend_i32_u(D+-1))%64) | r
	goto d
}
func Fn28745(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, C, D, E, d, e, g, F, G, k, J, K, L, N, O, l i
	var n, h, P, o, q, Q, r, s, R, S, T, U, j, t, V, W i
	var c, w, x, y, X, Y, Z, aa, ab, ac, ad, z, ae, af, f, ag i
	var ah i
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 1))) = b(A)
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
	Fn28730(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+48))
	*I(p.Add(a, v(u(l0))+52)) = D
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 78, 1))))
	if E != 0 {
		goto f
	}
	d = 4
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	if e == 0 {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if g == 0 {
		goto d
	}
	F = *I(p.Add(a, u(e)))
	m.T0[F].(func(*base.Module, i, i, i))(m, l0, g, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = Fn28749(m, l0, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(e))+4))
	m.T0[K].(func(*base.Module, i, i, i, i))(m, l0, g, d, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
b:
	z = -1
	ae = i(*B(p.Add(a, v(u(l0))+84)))
	if ae != 4 {
		f = z
		goto c
	}
	af = 2
	*B(p.Add(a, v(u(l0))+84)) = b(af)
	f = z
c:
	ag = 0
	*B(p.Add(a, v(u(l0))+76)) = b(ag)
	Fn28730(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		return f
	}
a:
	return 0
f:
	d = 7
	goto g
e:
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, v(u(l0))+36))
	h = l + n
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+3)), 0, 1))))
	o = *I(p.Add(a, v(u(l0))+48))
	if P == o&255 {
		goto h
	}
	q = 0
	Fn52178(m, 1156, q, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
d:
	N = Fn28749(m, l0, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto b
	}
	goto e
h:
	r = 1
	s = o + r
	*I(p.Add(a, v(u(l0))+52)) = s
	*I(p.Add(a, v(u(l0))+48)) = s
	R = i(*B(p.Add(a, v(u(l0))+78)))
	if R != r {
		j = n
		goto i
	}
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+4)), 0, 2))))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+6)), 0, 1))))
	*I(p.Add(a, u(l1))) = S | T<<16
	U = *I(p.Add(a, v(u(l0))+36))
	j = U
i:
	t = l + j
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 2, 1))))
	c = V | W<<16
	if c == 0 {
		goto j
	}
	w = *I(p.Add(a, u(l1)))
	if u(w) < u(c) {
		goto k
	}
	x = w
l:
	y = x + j
	X = *I(p.Add(a, v(u(l0))+40))
	if u(y) < u(X) {
		goto m
	}
	Y = Fn28732(m, l0, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto b
	}
m:
	aa = Fn28749(m, l0, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto b
	}
j:
	ac = i(*B(p.Add(a, v(u(l0))+84)))
	if ac != 4 {
		f = c
		goto c
	}
	ad = 2
	*B(p.Add(a, v(u(l0))+84)) = b(ad)
	f = c
	goto c
k:
	x = c
	goto l
}
func Fn28882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ao, d, e, o, x, y, ap, aq, ar, z, as, at, au, k, A, C i
	var D, av, E, F, G, aw, ax, K, L, ay, N, O, q, az, P, aA i
	var aB, Q, R, S, T, U, V, aC, W, aD, aE, aF, aG, r, l, n i
	var X, Y, Z, aa, ab, aH, ac, ad, aI i
	var c, ae, aJ, af, ag, s, aK, t, aL, aM, w, aN, aO, aP, ah, f j
	var aQ, aR, aS, ai, aT, aU, aV, aj, ak, al, aW, am, g, an, aX, aY j
	var aZ, a0, a1 j
	_ = aF
	ao = m.G0
	d = ao - 64
	m.G0 = d
	e = d + 24
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	switch l1 + -7 {
	case 0, 5:
		goto h
	default:
	case 3:
		goto i
	case 4:
		goto j
	}
	base.MemoryFill(m, e, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))) = -1
b:
	switch l1 + -7 {
	case 0:
		goto k
	default:
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	}
a:
	m.G0 = d + 64
	return
h:
	Fn65700(m, e, c)
	a = m.M
	goto b
i:
	Fn65700(m, e, c)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))) = 0
	goto b
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))) = 2
	*I(p.Add(a, v(u(e))+8)) = 0
	*J(p.Add(a, u(e))) = 0
	ae = 63
	aJ = j(v(c) >> (uint(ae) % 64))
	*B(p.Add(a, v(u(e))+28)) = b(aJ)
	af = c >> (uint(ae) % 64)
	ag = c ^ af - af
	*I(p.Add(a, v(u(e))+24)) = base.I32_wrap_i64(ag) & 16777215
	o = base.I32_wrap_i64(j(v(ag) >> 24))
	x = 63
	*I(p.Add(a, v(u(e))+20)) = o & x
	*I(p.Add(a, v(u(e))+16)) = i(u(o)>>6) & x
	*I(p.Add(a, v(u(e))+12)) = i(u(o)>>12) & 1023
	goto b
k:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8))) = 1
	al = 63
	aW = j(v(c) >> (uint(al) % 64))
	*B(p.Add(a, v(u(d))+52)) = b(aW)
	*I(p.Add(a, v(u(d))+4)) = 0
	am = c >> (uint(al) % 64)
	g = c ^ am - am
	*I(p.Add(a, v(u(d))+48)) = base.I32_wrap_i64(g) & 16777215
	Q = 31
	*I(p.Add(a, v(u(d))+32)) = base.I32_wrap_i64(j(v(g)>>41)) & Q
	R = base.I32_wrap_i64(j(v(g) >> 24))
	S = 63
	*I(p.Add(a, v(u(d))+44)) = R & S
	*I(p.Add(a, v(u(d))+36)) = base.I32_wrap_i64(j(v(g)>>36)) & Q
	*I(p.Add(a, v(u(d))+40)) = i(u(R)>>6) & S
	T = base.I32_wrap_i64(j(v(g) >> 46))
	U = 13
	V = base.I32_div_u_s(T, U)
	*I(p.Add(a, v(u(d))+24)) = V
	*I(p.Add(a, v(u(d))+28)) = T - V*U
	aC = m.G1
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aC+384)), 0, 4)))
	aD = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(W)), 6328, 1))) = b(aD)
	aE = *I(p.Add(a, v(u(W))+1764))
	aF = Fn27291(m, d+24, aE, d+8, d+4)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto o
	}
	r = 8
	l = d + r
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	X = 24
	Y = 65280
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = n<<(uint(X)%32) | n&Y<<(uint(r)%32) | (i(u(n)>>(uint(r)%32))&Y | i(u(n)>>(uint(X)%32)))
	if 6 < u(l3) {
		goto c
	}
	Z = i(1) << (uint(l3) % 32)
	if Z&6 != 0 {
		goto p
	}
	if Z&24 != 0 {
		goto q
	}
	if i(1)<<(uint(l3)%32)&96 == 0 {
		goto c
	}
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	aX = j(v(an) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))) = b(aX)
	aa = base.I32_wrap_i64(an)
	ab = 8
	aH = aa<<(uint(ab)%32) | i(u(aa&65280)>>(uint(ab)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 5, 2))) = h(aH)
f:
	goto a
l:
	aj = c >> 63
	ak = c ^ aj - aj
	N = base.I32_wrap_i64(j(v(ak) >> 46))
	O = 13
	q = base.I32_div_u_s(N, O)
	az = i(u(q) >> 7)
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))) = b(az)
	P = (N - q*O) << 5
	aA = P | base.I32_wrap_i64(j(v(ak)>>41))&31
	*B(p.Add(a, u(l2))) = b(aA)
	aB = i(u(P|q<<9) >> 8)
	*B(p.Add(a, v(u(l2))+1)) = b(aB)
	goto a
n:
	ah = 24
	f = c >> (uint(ah) % 64)
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))) = b(f)
	aQ = j(v(f) >> 8)
	*B(p.Add(a, v(u(l2))+3)) = b(aQ)
	aR = j(v(f) >> 16)
	*B(p.Add(a, v(u(l2))+2)) = b(aR)
	aS = j(v(f) >> (uint(ah) % 64))
	*B(p.Add(a, v(u(l2))+1)) = b(aS)
	av = base.I32_wrap_i64(j(v(f)>>32)) ^ 128
	*B(p.Add(a, u(l2))) = b(av)
	if 6 < u(l3) {
		goto d
	}
	E = i(1) << (uint(l3) % 32)
	if E&6 != 0 {
		goto r
	}
	if E&24 != 0 {
		goto s
	}
	if i(1)<<(uint(l3)%32)&96 == 0 {
		goto d
	}
	ai = base.I64_rem_s(c, j(16777216))
	aT = j(v(ai) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 5, 1))) = b(aT)
	F = base.I32_wrap_i64(ai)
	G = 8
	aw = F<<(uint(G)%32) | i(u(F&65280)>>(uint(G)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 6, 2))) = h(aw)
g:
	goto a
m:
	if 6 < u(l3) {
		goto t
	}
	y = i(1) << (uint(l3) % 32)
	if y&6 != 0 {
		goto u
	}
	if y&24 != 0 {
		goto v
	}
	if i(1)<<(uint(l3)%32)&96 != 0 {
		goto w
	}
t:
	s = c >> 24
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))) = b(s)
	aK = j(v(s) >> 8)
	*B(p.Add(a, v(u(l2))+1)) = b(aK)
	ap = i(u(base.I32_wrap_i64(s))>>16) ^ 128
	*B(p.Add(a, u(l2))) = b(ap)
e:
	goto a
w:
	aP = j(v(c) >> 32)
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))) = b(aP)
	au = base.I32_wrap_i64(j(v(c)>>40)) ^ 128
	*B(p.Add(a, u(l2))) = b(au)
	k = base.I32_wrap_i64(c)
	A = 24
	C = 65280
	D = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 4))) = k<<(uint(A)%32) | k&C<<(uint(D)%32) | (i(u(k)>>(uint(D)%32))&C | i(u(k)>>(uint(A)%32)))
	goto e
v:
	w = c >> 24
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))) = b(w)
	aN = j(v(w) >> 8)
	*B(p.Add(a, v(u(l2))+1)) = b(aN)
	aO = base.I64_rem_s(c, j(16777216))
	z = base.I32_div_s(base.I32_wrap_i64(aO), i(100))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))) = b(z)
	as = i(u(base.I32_wrap_i64(w))>>16) ^ 128
	*B(p.Add(a, u(l2))) = b(as)
	at = i(u(z) >> 8)
	*B(p.Add(a, v(u(l2))+3)) = b(at)
	goto e
u:
	t = c >> 24
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))) = b(t)
	aL = j(v(t) >> 8)
	*B(p.Add(a, v(u(l2))+1)) = b(aL)
	aM = base.I64_rem_s(c, j(16777216))
	aq = base.I32_div_s(base.I32_wrap_i64(aM), i(10000))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 3, 1))) = b(aq)
	ar = i(u(base.I32_wrap_i64(t))>>16) ^ 128
	*B(p.Add(a, u(l2))) = b(ar)
	goto e
d:
	goto g
s:
	aV = base.I64_rem_s(c, j(16777216))
	K = base.I32_div_s(base.I32_wrap_i64(aV), i(100))
	L = 8
	ay = K<<(uint(L)%32) | i(u(K&65280)>>(uint(L)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 5, 2))) = h(ay)
	goto d
r:
	aU = base.I64_rem_s(c, j(16777216))
	ax = base.I32_div_s(base.I32_wrap_i64(aU), i(10000))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 5, 1))) = b(ax)
	goto g
o:
	return
c:
	goto f
q:
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	a1 = base.I64_div_s(a0, j(100))
	ac = base.I32_wrap_i64(a1)
	ad = 8
	aI = ac<<(uint(ad)%32) | i(u(ac&65280)>>(uint(ad)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 2))) = h(aI)
	goto c
p:
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	aZ = base.I64_div_s(aY, j(10000))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))) = b(aZ)
	goto f
}
func Fn29104(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, d, s, t, J, w, x, h, y, z, A, B, e, K, L i
	var f, j, N, c, O, g, k, l, n, o, P, C, D, Q, R, S i
	var T, U, V, W, E, q, F, G, r i
	H = m.G0
	b = H - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(s) <= u(d) {
		goto c
	}
	t = d + 4
	*I(p.Add(a, v(u(l0))+4)) = t
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = J
	r = t
a:
	*I(p.Add(a, v(u(l0))+4)) = r
	m.G0 = b + 32
	return
c:
	w = *I(p.Add(a, u(l0)))
	x = d - w
	h = x>>2 + 1
	if 1073741824 <= u(h) {
		goto d
	}
	y = l0 + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = y
	z = s - w
	A = z >> 1
	if u(h) < u(A) {
		goto e
	}
	B = h
f:
	if u(z) < 2147483644 {
		goto g
	}
	e = 1073741823
h:
	if e != 0 {
		goto i
	}
	f = 0
j:
	*I(p.Add(a, v(u(b))+12)) = f
	j = f + x
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = N
	*I(p.Add(a, v(u(b))+24)) = f + e<<2
	*I(p.Add(a, v(u(b))+16)) = j
	*I(p.Add(a, v(u(b))+20)) = j + 4
	c = b + 12
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	g = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = O + (g - k)
	if g == k {
		goto k
	}
	n = g
	o = l
l:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = P
	C = 4
	D = n + C
	if D != k {
		n = D
		o = o + C
		goto l
	}
k:
	*I(p.Add(a, v(u(c))+4)) = l
	*I(p.Add(a, v(u(l0))+4)) = g
	Q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = l
	*I(p.Add(a, v(u(c))+4)) = Q
	R = *I(p.Add(a, v(u(l0))+4))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = S
	*I(p.Add(a, v(u(c))+8)) = R
	T = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = U
	*I(p.Add(a, v(u(c))+12)) = T
	V = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(c))) = V
	E = *I(p.Add(a, v(u(b))+16))
	q = *I(p.Add(a, v(u(b))+20))
	if E == q {
		goto m
	}
	*I(p.Add(a, v(u(b))+20)) = q + (E-q+3)&-4
m:
	F = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, v(u(b))+12))
	if G == 0 {
		r = F
		goto a
	}
	Fn9058(m, G)
	a = m.M
	r = F
	goto a
d:
	Fn29120(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	K = Fn29118(m, y, e, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	f = K
	goto j
e:
	B = A
	goto f
g:
	e = B
	goto h
b:
	return
}
func Fn29760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, q, I, b, K, L, r, N, c, O, P, l, s, n, h, t i
	var w, Q, e, R, S, x, y, z, A, B, o, C, k, E, T, f i
	var U, V, F, G, g i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al d
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB j
	var aC, aD, aE, aF j
	H = m.G0
	q = H - 80
	m.G0 = q
	I = m.G0
	b = I - 16
	m.G0 = b
	W = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = W
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, u(b))) = X
	K = Fn29370(m, b+8, b)
	a = m.M
	if K == 0 {
		Y = *D(p.Add(a, v(u(b))+8))
		Z = *D(p.Add(a, u(b)))
		r = base.F64_lt(Y, Z)
	} else {
		L = Fn29770(m, l1, l0)
		a = m.M
		r = L
	}
	m.G0 = b + 16
	N = m.G0
	c = N - 16
	m.G0 = c
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aa
	ab = *D(p.Add(a, u(l1)))
	*D(p.Add(a, u(c))) = ab
	O = Fn29370(m, c+8, c)
	a = m.M
	if O == 0 {
		ac = *D(p.Add(a, v(u(c))+8))
		ad = *D(p.Add(a, u(c)))
		l = base.F64_lt(ac, ad)
	} else {
		P = Fn29770(m, l2, l1)
		a = m.M
		l = P
	}
	m.G0 = c + 16
	if r != 0 {
		if l == 0 {
			ay = *J(p.Add(a, u(l0)))
			az = *J(p.Add(a, u(l1)))
			*J(p.Add(a, u(l0))) = az
			o = 8
			C = l0 + o
			aA = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
			k = l1 + o
			aB = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
			*J(p.Add(a, u(C))) = aB
			*J(p.Add(a, u(l1))) = ay
			*J(p.Add(a, u(k))) = aA
			E = 1
			T = m.G0
			f = T - 16
			m.G0 = f
			ai = *D(p.Add(a, u(l2)))
			*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = ai
			aj = *D(p.Add(a, u(l1)))
			*D(p.Add(a, u(f))) = aj
			U = Fn29370(m, f+o, f)
			a = m.M
			if U == 0 {
				ak = *D(p.Add(a, v(u(f))+8))
				al = *D(p.Add(a, u(f)))
				F = base.F64_lt(ak, al)
			} else {
				V = Fn29770(m, l2, l1)
				a = m.M
				F = V
			}
			m.G0 = f + 16
			if F == 0 {
				g = E
			} else {
				aC = *J(p.Add(a, u(l1)))
				aD = *J(p.Add(a, u(l2)))
				*J(p.Add(a, u(l1))) = aD
				aE = *J(p.Add(a, u(k)))
				G = l2 + 8
				aF = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
				*J(p.Add(a, u(k))) = aF
				*J(p.Add(a, u(l2))) = aC
				*J(p.Add(a, u(G))) = aE
				g = E
			}
		} else {
			au = *J(p.Add(a, u(l0)))
			av = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l0))) = av
			z = 8
			A = l0 + z
			aw = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
			B = l2 + z
			ax = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
			*J(p.Add(a, u(A))) = ax
			*J(p.Add(a, u(l2))) = au
			*J(p.Add(a, u(B))) = aw
			g = 1
		}
	} else {
		s = 0
		if l == s {
			g = s
		} else {
			am = *J(p.Add(a, u(l1)))
			an = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = an
			n = 8
			h = l1 + n
			ao = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
			t = l2 + n
			ap = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
			*J(p.Add(a, u(h))) = ap
			*J(p.Add(a, u(l2))) = am
			*J(p.Add(a, u(t))) = ao
			w = 1
			Q = m.G0
			e = Q - 16
			m.G0 = e
			ae = *D(p.Add(a, u(l1)))
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ae
			af = *D(p.Add(a, u(l0)))
			*D(p.Add(a, u(e))) = af
			R = Fn29370(m, e+n, e)
			a = m.M
			if R == 0 {
				ag = *D(p.Add(a, v(u(e))+8))
				ah = *D(p.Add(a, u(e)))
				x = base.F64_lt(ag, ah)
			} else {
				S = Fn29770(m, l1, l0)
				a = m.M
				x = S
			}
			m.G0 = e + 16
			if x == 0 {
				g = w
			} else {
				aq = *J(p.Add(a, u(l0)))
				ar = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = ar
				y = l0 + 8
				as = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
				at = *J(p.Add(a, u(h)))
				*J(p.Add(a, u(y))) = at
				*J(p.Add(a, u(l1))) = aq
				*J(p.Add(a, u(h))) = as
				g = w
			}
		}
	}
	m.G0 = q + 80
	return g
}
func Fn29823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, b, x, y, V, e, W, X, z, n, Y, f, Z, aa, A, B i
	var q, ab, g, ac, ad, C, r, E, s, ae, h, af, ag, F, G, H i
	var K, L, o, c, N, O, P, Q, t, ah, k, ai, aj, R, S, w i
	var ak, l, al, am, T i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay j
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO d
	var aP, aQ, aR, aS, aT, aU, aV, aW d
	U = m.G0
	b = U - 48
	m.G0 = b
	x = 16
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+x)), 0, 8))) = an
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10841320
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = ao
	y = l1 + -24
	V = m.G0
	e = V - x
	m.G0 = e
	az = *D(p.Add(a, v(u(b))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = az
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	*D(p.Add(a, u(e))) = aA
	W = Fn29370(m, e+8, e)
	a = m.M
	if W == 0 {
		goto b
	}
	X = Fn29595(m, b, y)
	a = m.M
	z = X
c:
	m.G0 = e + 16
	if z != 0 {
		goto d
	}
	n = l0 + 24
e:
	if u(l1) <= u(n) {
		r = n
		goto a
	}
	Y = m.G0
	f = Y - 16
	m.G0 = f
	aD = *D(p.Add(a, v(u(b))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = aD
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*D(p.Add(a, u(f))) = aE
	Z = Fn29370(m, f+8, f)
	a = m.M
	if Z == 0 {
		goto f
	}
	aa = Fn29595(m, b, n)
	a = m.M
	A = aa
g:
	m.G0 = f + 16
	if A == 0 {
		n = n + 24
		goto e
	}
	r = n
a:
	if u(l1) <= u(r) {
		G = l1
		goto h
	}
	E = l1
i:
	s = E + -24
	ae = m.G0
	h = ae - 16
	m.G0 = h
	aL = *D(p.Add(a, v(u(b))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = aL
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	*D(p.Add(a, u(h))) = aM
	af = Fn29370(m, h+8, h)
	a = m.M
	if af == 0 {
		goto j
	}
	ag = Fn29595(m, b, s)
	a = m.M
	F = ag
k:
	m.G0 = h + 16
	if F != 0 {
		E = s
		goto i
	}
	G = s
h:
	H = 8
	K = b + 32
	L = b + 40
	o = G
	c = r
l:
	if u(o) <= u(c) {
		goto m
	}
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = ap
	N = 16
	O = c + N
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = aq
	P = o + N
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, u(O))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = as
	at = *J(p.Add(a, u(L)))
	*J(p.Add(a, u(P))) = at
	au = *J(p.Add(a, u(K)))
	*J(p.Add(a, v(u(o))+8)) = au
	Q = c
n:
	t = Q + 24
	ah = m.G0
	k = ah - 16
	m.G0 = k
	aP = *D(p.Add(a, v(u(b))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = aP
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*D(p.Add(a, u(k))) = aQ
	ai = Fn29370(m, k+8, k)
	a = m.M
	if ai == 0 {
		goto o
	}
	aj = Fn29595(m, b, t)
	a = m.M
	R = aj
p:
	m.G0 = k + 16
	if R == 0 {
		Q = t
		goto n
	}
	S = o
q:
	w = S + -24
	ak = m.G0
	l = ak - 16
	m.G0 = l
	aT = *D(p.Add(a, v(u(b))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = aT
	aU = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*D(p.Add(a, u(l))) = aU
	al = Fn29370(m, l+8, l)
	a = m.M
	if al == 0 {
		goto r
	}
	am = Fn29595(m, b, w)
	a = m.M
	T = am
s:
	m.G0 = l + 16
	if T != 0 {
		S = w
		goto q
	}
	o = w
	c = t
	goto l
d:
	B = l0
t:
	q = B + 24
	ab = m.G0
	g = ab - 16
	m.G0 = g
	aH = *D(p.Add(a, v(u(b))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aH
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*D(p.Add(a, u(g))) = aI
	ac = Fn29370(m, g+8, g)
	a = m.M
	if ac == 0 {
		goto u
	}
	ad = Fn29595(m, b, q)
	a = m.M
	C = ad
v:
	m.G0 = g + 16
	if C == 0 {
		B = q
		goto t
	}
	r = q
	goto a
b:
	aB = *D(p.Add(a, v(u(e))+8))
	aC = *D(p.Add(a, u(e)))
	z = base.F64_lt(aB, aC)
	goto c
f:
	aF = *D(p.Add(a, v(u(f))+8))
	aG = *D(p.Add(a, u(f)))
	A = base.F64_lt(aF, aG)
	goto g
u:
	aJ = *D(p.Add(a, v(u(g))+8))
	aK = *D(p.Add(a, u(g)))
	C = base.F64_lt(aJ, aK)
	goto v
j:
	aN = *D(p.Add(a, v(u(h))+8))
	aO = *D(p.Add(a, u(h)))
	F = base.F64_lt(aN, aO)
	goto k
m:
	if l0 == c+-24 {
		goto w
	}
	av = *J(p.Add(a, base.MemoryEA(m, v(u(c+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+H)), 0, 8))) = av
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = aw
w:
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(b+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-16)), 0, 8))) = ax
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 8))) = ay
	m.G0 = b + 48
	return c
o:
	aR = *D(p.Add(a, v(u(k))+8))
	aS = *D(p.Add(a, u(k)))
	R = base.F64_lt(aR, aS)
	goto p
r:
	aV = *D(p.Add(a, v(u(l))+8))
	aW = *D(p.Add(a, u(l)))
	T = base.F64_lt(aV, aW)
	goto s
}
func Fn29824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, c, z, A, C, y, o, W, f, X, Y, E, F, q, Z, g i
	var aa, ab, G, r, s, ac, h, ad, ae, H, t, K, L, e, n, N i
	var O, P, Q, w, af, k, ag, ah, R, S, x, ai, l, aj, ak, T i
	var U i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw j
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM d
	var aN, aO, aP, aQ d
	V = m.G0
	c = V - 48
	m.G0 = c
	z = 16
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l1+z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 8))) = al
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10841320
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = am
	A = 8
	C = 0
b:
	y = C + 24
	o = y + l1
	W = m.G0
	f = W - 16
	m.G0 = f
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = ax
	ay = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, u(f))) = ay
	X = Fn29370(m, f+8, f)
	a = m.M
	if X == 0 {
		goto c
	}
	Y = Fn29595(m, o, c)
	a = m.M
	E = Y
d:
	m.G0 = f + 16
	if E != 0 {
		C = y
		goto b
	}
	if y == 24 {
		goto e
	}
	F = l2
f:
	q = F + -24
	Z = m.G0
	g = Z - 16
	m.G0 = g
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aB
	aC = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, u(g))) = aC
	aa = Fn29370(m, g+8, g)
	a = m.M
	if aa == 0 {
		goto g
	}
	ab = Fn29595(m, q, c)
	a = m.M
	G = ab
h:
	m.G0 = g + 16
	if G == 0 {
		F = q
		goto f
	}
	t = q
a:
	K = c + 32
	L = c + 40
	e = o
	n = t
i:
	if u(n) <= u(e) {
		goto j
	}
	an = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = an
	N = 16
	O = e + N
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = ao
	P = n + N
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, u(O))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*J(p.Add(a, v(u(e))+8)) = aq
	ar = *J(p.Add(a, u(L)))
	*J(p.Add(a, u(P))) = ar
	as = *J(p.Add(a, u(K)))
	*J(p.Add(a, v(u(n))+8)) = as
	Q = e
k:
	w = Q + 24
	af = m.G0
	k = af - 16
	m.G0 = k
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = aJ
	aK = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, u(k))) = aK
	ag = Fn29370(m, k+8, k)
	a = m.M
	if ag == 0 {
		goto l
	}
	ah = Fn29595(m, w, c)
	a = m.M
	R = ah
m:
	m.G0 = k + 16
	if R != 0 {
		Q = w
		goto k
	}
	S = n
n:
	x = S + -24
	ai = m.G0
	l = ai - 16
	m.G0 = l
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = aN
	aO = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, u(l))) = aO
	aj = Fn29370(m, l+8, l)
	a = m.M
	if aj == 0 {
		goto o
	}
	ak = Fn29595(m, x, c)
	a = m.M
	T = ak
p:
	m.G0 = l + 16
	if T == 0 {
		S = x
		goto n
	}
	e = w
	n = x
	goto i
c:
	az = *D(p.Add(a, v(u(f))+8))
	aA = *D(p.Add(a, u(f)))
	E = base.F64_lt(az, aA)
	goto d
e:
	r = l2
q:
	if u(r) <= u(o) {
		t = r
		goto a
	}
	s = r + -24
	ac = m.G0
	h = ac - 16
	m.G0 = h
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = aF
	aG = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, u(h))) = aG
	ad = Fn29370(m, h+8, h)
	a = m.M
	if ad == 0 {
		goto r
	}
	ae = Fn29595(m, s, c)
	a = m.M
	H = ae
s:
	m.G0 = h + 16
	if H == 0 {
		r = s
		goto q
	}
	t = s
	goto a
g:
	aD = *D(p.Add(a, v(u(g))+8))
	aE = *D(p.Add(a, u(g)))
	G = base.F64_lt(aD, aE)
	goto h
r:
	aH = *D(p.Add(a, v(u(h))+8))
	aI = *D(p.Add(a, u(h)))
	H = base.F64_lt(aH, aI)
	goto s
j:
	U = e + -24
	if l1 == U {
		goto t
	}
	at = *J(p.Add(a, base.MemoryEA(m, v(u(e+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+A)), 0, 8))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8))) = au
t:
	av = *J(p.Add(a, base.MemoryEA(m, v(u(c+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+-16)), 0, 8))) = av
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 8))) = aw
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(t) <= u(o)))
	*I(p.Add(a, u(l0))) = U
	m.G0 = c + 48
	return
l:
	aL = *D(p.Add(a, v(u(k))+8))
	aM = *D(p.Add(a, u(k)))
	R = base.F64_lt(aL, aM)
	goto m
o:
	aP = *D(p.Add(a, v(u(l))+8))
	aQ = *D(p.Add(a, u(l)))
	T = base.F64_lt(aP, aQ)
	goto p
}
func Fn29880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, g, b, E, h, o, F, q, k, l, r i
	var G, H, I, n, f, K, e, c, s, t, L, N, O, w, x, y d
	var P, Q, R, z, A d
	var B j
	C = m.G0
	g = 16
	b = C - g
	m.G0 = b
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_abs(G)
	*J(p.Add(a, u(b))) = 4609753056924675352
	E = m.G0
	h = E - g
	m.G0 = h
	o = Fn29441(m, b+8, b, h+15)
	a = m.M
	m.G0 = h + g
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, v(u(b))+8)) = base.F64_abs(H)
	*J(p.Add(a, u(b))) = 4609753056924675352
	F = m.G0
	q = 16
	k = F - q
	m.G0 = k
	l = Fn29441(m, b+8, b, k+15)
	a = m.M
	m.G0 = k + q
	if o == 0 {
		goto b
	}
	if l == 0 {
		goto b
	}
	B = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = B
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = B
	I = *D(p.Add(a, u(l0)))
	e = I
	c = d(0)
a:
	if base.F64_ne(e, c) != 0 {
		goto e
	}
	s = *D(p.Add(a, u(l1)))
	t = *D(p.Add(a, u(l3)))
	if base.F64_gt(s, t) != 0 {
		z = t
		A = s
		goto c
	}
d:
	m.G0 = b + 16
	return
b:
	r = o ^ 1
	if l|r == 0 {
		n = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = n
		e = n
		c = n
		goto a
	}
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if l&r == 0 {
		K = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		e = f
		c = K
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = f
	e = f
	c = f
	goto a
c:
	*D(p.Add(a, u(l1))) = z
	*D(p.Add(a, u(l3))) = A
	goto d
e:
	if base.F64_gt(e, c) == 0 {
		w = c
		goto f
	}
	*D(p.Add(a, u(l0))) = c
	*D(p.Add(a, u(l2))) = e
	L = *D(p.Add(a, u(l1)))
	N = *D(p.Add(a, u(l3)))
	*D(p.Add(a, u(l1))) = N
	*D(p.Add(a, u(l3))) = L
	O = *D(p.Add(a, u(l2)))
	w = O
f:
	x = *D(p.Add(a, u(l0)))
	if base.F64_gt(base.F64_abs(base.F64_sub(x, w)), d(3.141592653589793)) == 0 {
		goto d
	}
	y = base.F64_add(x, d(6.283185307179586))
	*D(p.Add(a, u(l0))) = y
	P = *D(p.Add(a, u(l2)))
	*D(p.Add(a, u(l0))) = P
	*D(p.Add(a, u(l2))) = y
	Q = *D(p.Add(a, u(l3)))
	R = *D(p.Add(a, u(l1)))
	z = Q
	A = R
	goto c
}
func Fn30198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, e, z, A, f, B, g, h, c, k, l, C, D, n, o, q i
	var r, s, t, d, w, E, F, x, b i
	var G, H, I, K, L, N, O, P, Q, R, S, T, U, V, W, X j
	var Y, Z, aa, ab j
	y = m.G0
	e = y - 80
	m.G0 = e
	z = Fn30197(m, l1, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	f = Fn30197(m, l2, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if z != 0 {
		goto c
	}
	g = 0
	if f == g {
		b = g
		goto a
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, u(l1))) = H
	h = 8
	c = l1 + h
	I = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	k = l2 + h
	K = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(c))) = K
	*J(p.Add(a, u(l2))) = G
	*J(p.Add(a, u(k))) = I
	l = 1
	C = Fn30197(m, l1, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		b = l
		goto a
	}
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	N = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = N
	n = l0 + 8
	O = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	P = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(n))) = P
	*J(p.Add(a, u(l1))) = L
	*J(p.Add(a, u(c))) = O
	b = l
a:
	m.G0 = e + 80
	return b
b:
	return 0
c:
	if f != 0 {
		Q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
		R = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		*J(p.Add(a, u(l0))) = R
		o = 8
		q = l0 + o
		S = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
		r = l2 + o
		T = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
		*J(p.Add(a, u(q))) = T
		*J(p.Add(a, u(l2))) = Q
		*J(p.Add(a, u(r))) = S
		b = 1
		goto a
	}
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l0))) = V
	s = 8
	t = l0 + s
	W = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	d = l1 + s
	X = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, u(t))) = X
	*J(p.Add(a, u(l1))) = U
	*J(p.Add(a, u(d))) = W
	w = 1
	E = Fn30197(m, l2, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		b = w
		goto a
	}
	Y = *J(p.Add(a, u(l1)))
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, u(l1))) = Z
	aa = *J(p.Add(a, u(d)))
	x = l2 + 8
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, u(d))) = ab
	*J(p.Add(a, u(l2))) = Y
	*J(p.Add(a, u(x))) = aa
	b = w
	goto a
}
func Fn30402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, b, n, D, E, d, F, G, o, g, H, K, f, q, h, L i
	var N, r, s, t, w, e, c, x, y, z, A, k, O, P, B, l i
	var Q, R i
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad j
	C = m.G0
	b = C - 48
	m.G0 = b
	n = 16
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 8))) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10841392
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = T
	D = Fn30381(m, b, l1+-24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto c
	}
	d = l0 + 24
d:
	if u(l1) <= u(d) {
		f = d
		goto b
	}
	F = Fn30381(m, b, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		d = d + 24
		goto d
	}
	f = d
b:
	if u(l1) <= u(f) {
		r = l1
		goto e
	}
	q = l1
f:
	h = q + -24
	L = Fn30381(m, b, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		q = h
		goto f
	}
	r = h
e:
	s = 8
	t = b + 32
	w = b + 40
	e = r
	c = f
g:
	if u(e) <= u(c) {
		goto h
	}
	U = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = U
	x = 16
	y = c + x
	V = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = V
	z = e + x
	W = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, u(y))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = X
	Y = *J(p.Add(a, u(w)))
	*J(p.Add(a, u(z))) = Y
	Z = *J(p.Add(a, u(t)))
	*J(p.Add(a, v(u(e))+8)) = Z
	A = c
i:
	k = A + 24
	O = Fn30381(m, b, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		A = k
		goto i
	}
	B = e
j:
	l = B + -24
	Q = Fn30381(m, b, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		B = l
		goto j
	}
	e = l
	c = k
	goto g
c:
	o = l0
k:
	g = o + 24
	H = Fn30381(m, b, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		o = g
		goto k
	}
	f = g
	goto b
a:
	return 0
h:
	if l0 == c+-24 {
		goto l
	}
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = ab
l:
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(b+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-16)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 8))) = ad
	m.G0 = b + 48
	return c
}
func Fn30403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, c, r, s, t, k, f, H, K, w, l, L, N, g, n, O i
	var P, h, x, y, d, e, z, A, C, D, o, Q, R, E, q, S i
	var T, F i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af j
	G = m.G0
	c = G - 48
	m.G0 = c
	r = 16
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l1+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 8))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10841392
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = V
	s = 8
	t = 0
c:
	k = t + 24
	f = k + l1
	H = Fn30381(m, f, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		t = k
		goto c
	}
	if k == 24 {
		goto d
	}
	w = l2
e:
	l = w + -24
	L = Fn30381(m, l, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		w = l
		goto e
	}
	h = l
b:
	x = c + 32
	y = c + 40
	d = f
	e = h
f:
	if u(e) <= u(d) {
		goto g
	}
	W = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = W
	z = 16
	A = d + z
	X = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = X
	C = e + z
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, u(A))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, v(u(d))+8)) = Z
	aa = *J(p.Add(a, u(y)))
	*J(p.Add(a, u(C))) = aa
	ab = *J(p.Add(a, u(x)))
	*J(p.Add(a, v(u(e))+8)) = ab
	D = d
h:
	o = D + 24
	Q = Fn30381(m, o, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		D = o
		goto h
	}
	E = e
i:
	q = E + -24
	S = Fn30381(m, q, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		E = q
		goto i
	}
	d = o
	e = q
	goto f
a:
	return
d:
	g = l2
j:
	if u(g) <= u(f) {
		h = g
		goto b
	}
	n = g + -24
	O = Fn30381(m, n, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		g = n
		goto j
	}
	h = n
	goto b
g:
	F = d + -24
	if l1 == F {
		goto k
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(d+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+s)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8))) = ad
k:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+-16)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 8))) = af
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(base.B2i32(u(h) <= u(f)))
	*I(p.Add(a, u(l0))) = F
	m.G0 = c + 48
	return
}
func Fn37031(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, c, k, l, e, y, n, f, d, z, A, o, q, g, r, C i
	var D, E, F, G, H, h, s, K, L, N, O, P, Q, t, R, S i
	var w, T i
	var U, V j
	_, _, _ = E, G, N
	x = m.G0
	c = x - 32
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = -4
	e = k + l
	*I(p.Add(a, v(u(l0))+8)) = e
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = y + l
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, v(u(l0))+20)) = n
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if d != z {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+4))
	if e == A {
		goto a
	}
	o = l1 - f
	q = *I(p.Add(a, v(u(l0))+28))
	if q == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k+-8)), 0, 4)))
	if d != 1 {
		goto e
	}
	switch g + -4 {
	case 0, 3:
		goto d
	default:
	}
e:
	if d != 2 {
		goto f
	}
	if g&-3 == 5 {
		goto d
	}
f:
	if d != 3 {
		goto b
	}
	if g&-2 != 6 {
		goto b
	}
d:
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = r
	*I(p.Add(a, v(u(c))+8)) = f
	*I(p.Add(a, v(u(c))+4)) = r
	*I(p.Add(a, u(c))) = 10277712
	*J(p.Add(a, v(u(c))+16)) = base.I64_extend_i32_u(o)<<9&549755813376 | 2199023255579
	Fn23634(m, q, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	G = Fn23508(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
b:
	h = *I(p.Add(a, v(u(l0))+32))
	if h == 0 {
		goto a
	}
	switch d + -3 {
	case 0, 3:
		goto h
	default:
	}
a:
	m.G0 = c + 32
	return
g:
	D = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = Fn23508(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
c:
	return
h:
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(s)
	*I(p.Add(a, v(u(c))+12)) = s
	*I(p.Add(a, v(u(c))+8)) = 15060140
	*I(p.Add(a, v(u(c))+4)) = o
	*I(p.Add(a, u(c))) = f
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	L = *I(p.Add(a, v(u(l0))+36))
	N = Fn23603(m, h, K, d, c, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto i
	}
	S = i(*B(p.Add(a, v(u(c))+16)))
	if S != 1 {
		goto j
	}
	w = 0
	*I(p.Add(a, v(u(c))+12)) = w
	*B(p.Add(a, v(u(c))+16)) = b(w)
	T = *I(p.Add(a, u(c)))
	Fn9058(m, T)
	a = m.M
	*J(p.Add(a, u(c))) = 0
j:
	goto a
i:
	P = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if Q != 1 {
		goto k
	}
	t = 0
	*I(p.Add(a, v(u(c))+12)) = t
	*B(p.Add(a, v(u(c))+16)) = b(t)
	R = *I(p.Add(a, u(c)))
	Fn9058(m, R)
	a = m.M
	*J(p.Add(a, u(c))) = 0
k:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto c
}
func Fn37877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, w, x, y, k, z, l, A, C, E, F, G i
	var H, J, K, L, n, h, N, O, P, Q, R, S, T, U, V, W i
	var X, e i
	var o, Y, Z, f, g d
	var aa j
	_, _ = N, Q
	q = m.G0
	c = q - 64
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t != 0 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	k = m.T0[y].(func(*base.Module, i) i)(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(k)
	l = 0
	if k != 0 {
		e = l
		goto c
	}
	if l0 != 0 {
		goto e
	}
	o = d(0)
	f = o
	g = o
f:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = g
	*D(p.Add(a, v(u(c))+48)) = f
	*D(p.Add(a, v(u(c))+40)) = g
	*D(p.Add(a, v(u(c))+32)) = f
	*D(p.Add(a, v(u(c))+24)) = g
	*D(p.Add(a, v(u(c))+16)) = f
	*I(p.Add(a, v(u(c))+8)) = 10888904
	J = Fn37738(m, c+8, l1, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(J)
	e = l
c:
	m.G0 = c + 64
	return e
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(W)
	e = 0
	goto c
b:
	L = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	if L == 0 {
		goto h
	}
	m.ExcPending = 1
	goto a
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 116, 4)))
	Y = m.T0[C].(func(*base.Module, i) d)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 120, 4)))
	Z = m.T0[G].(func(*base.Module, i) d)(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	f = Y
	g = Z
	goto f
h:
	n = i(aa)
	m.G0 = c
	h = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = 10888876
	*I(p.Add(a, u(h))) = 0
	N = Fn9026(m, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	Q = Fn9042(m, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if P != 2 {
		goto i
	}
	S = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(S)
	Fn9043(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = 0
	goto c
i:
	Fn25233(m, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = 1
	goto c
g:
	return 0
}
func Fn39846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var z, b, A, B, C, E, c, F, G, H, K, L, N, O, P, e i
	var Q, R, S, g, h, k, l, n, o, q, r, s, T, U, V, W i
	var X, Y, Z, aa, f, ab, ac, ad, t i
	var ae, af, ag, ah, w, x, y d
	var ai j
	_ = W
	z = m.G0
	b = z - 80
	m.G0 = b
	if l0 == 0 {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 108, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if C == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l0
	*I(p.Add(a, u(b))) = 10889332
	c = 90
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = c
	*I(p.Add(a, v(u(b))+40)) = c
	*J(p.Add(a, v(u(b))+32)) = 4617315517961601024
	*I(p.Add(a, v(u(b))+28)) = c
	*I(p.Add(a, v(u(b))+8)) = l2
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*D(p.Add(a, v(u(b))+16)) = ae
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 116, 4)))
	af = m.T0[G].(func(*base.Module, i) d)(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 120, 4)))
	ag = m.T0[L].(func(*base.Module, i) d)(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = 32
	*D(p.Add(a, v(u(b))+64)) = ag
	*D(p.Add(a, v(u(b))+56)) = af
	O = Fn39755(m, b, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = O
	if e == 0 {
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	m.T0[R].(func(*base.Module, i))(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
c:
	t = 0
f:
	m.G0 = b + 80
	return t
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = T
	if f == 0 {
		goto c
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	m.T0[ac].(func(*base.Module, i))(m, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	goto c
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto g
a:
	V = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	if V == 0 {
		goto i
	}
	m.ExcPending = 1
	goto b
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l2
	*I(p.Add(a, u(b))) = 10889332
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = 90
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*D(p.Add(a, v(u(b))+16)) = ah
	*J(p.Add(a, v(u(b))+64)) = 4708583521799411664
	*J(p.Add(a, v(u(b))+56)) = 4708606483430899712
	w = d(1)
	x = *D(p.Add(a, v(u(l2))+16))
	if base.F64_lt(x, w) != 0 {
		goto j
	}
	y = x
k:
	*D(p.Add(a, v(u(b))+32)) = y
	g = *I(p.Add(a, u(l2)))
	h = 4
	if u(h) < u(g) {
		goto l
	}
	k = h
m:
	*I(p.Add(a, v(u(b))+28)) = k
	l = *I(p.Add(a, v(u(l2))+4))
	n = 4
	if u(n) < u(l) {
		goto n
	}
	o = n
o:
	*I(p.Add(a, v(u(b))+40)) = o
	q = *I(p.Add(a, v(u(l2))+8))
	r = 3
	if u(r) < u(q) {
		goto p
	}
	s = r
q:
	*I(p.Add(a, v(u(b))+48)) = s
	T = Fn39755(m, b, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto h
d:
	return 0
j:
	y = w
	goto k
l:
	k = g
	goto m
n:
	o = l
	goto o
p:
	s = q
	goto q
i:
	m.G0 = b
	W = Fn9042(m, i(ai))
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Fn25233(m, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	t = 1
	goto f
}
func Fn42247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bj, t, bk, U, ar, bl, L, V, aL, bm, W, as, bn, bo, X, at i
	var bp, bq, br, Y, au, bs, bt, Z, av, bu, ah, bv, bw, bx, by, bz i
	var bA, bB, N, aa, aM, O, ab, aN, P, ac, aO, bC, Q, ad, aP i
	var bD, T, bE, bF, bG, bH, ai, aQ, w, x, e, aw, f, aR, aS, bI d
	var bJ, aT, aU, ax, b, bK, aj, ak, bL, bM, bN, bO, s, bP, al, am d
	var bQ, bR, bS, bT, y, bU, c, bV, an, ao, bW, bX, bY, bZ, R, b0 d
	var ay, aV, ae, b1, ap, aq, b2, b3, b4, b5, S, af, ag, b6, aW, b7 d
	var z, A, g, az, h, aX, aY, b8, b9, aZ, a0, aA, aB, ca, C, E d
	var k, aC, l, a1, a2, cb, cc, a3, a4, aD, aE, F, G, n, aF, o d
	var a5, a6, cd, ce, a7, a8, aG, aH, cf, cg, H, K, q, aI, r, a9 d
	var ba, ch, ci, bb, bc, aJ, aK, bd d
	var be, cj, bf, bg, bh, bi j
	_, _ = by, bz
	bj = m.G0
	t = bj - 32
	m.G0 = t
	bD = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 8)))
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	bk = m.G0
	U = bk - 16
	m.G0 = U
	ar = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(T))>>32)) & 2147483647
	if 1072243195 < u(ar) {
		goto v
	}
	if u(ar) < 1044381696 {
		ai = T
		goto k
	}
	bE = Fn11988(m, T, d(0), 0)
	a = m.M
	ai = bE
k:
	m.G0 = U + 16
	aQ = *D(p.Add(a, v(u(l0))+304))
	w = base.F64_mul(ai, bD)
	be = base.I64_reinterpret_f64(w)
	L = base.I32_wrap_i64(j(v(be)>>32)) & 2147483647
	if u(L) < 1141899264 {
		goto w
	}
	if base.F64_ne(w, w) != 0 {
		ax = w
		goto l
	}
	b = base.F64_copysign(d(1.5707963267948966), w)
q:
	bm = m.G0
	W = bm - 16
	m.G0 = W
	as = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(as) {
		goto x
	}
	if u(as) < 1044816030 {
		s = d(1)
		goto a
	}
	bK = Fn11982(m, b, d(0))
	a = m.M
	s = bK
a:
	m.G0 = W + 16
	bo = m.G0
	X = bo - 16
	m.G0 = X
	at = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(at) {
		goto y
	}
	if u(at) < 1045430272 {
		y = b
		goto b
	}
	bP = Fn11985(m, b, d(0), 0)
	a = m.M
	y = bP
b:
	m.G0 = X + 16
	bU = Fn33775(m, base.F64_mul(aQ, s), y)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto e
	}
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	br = m.G0
	Y = br - 16
	m.G0 = Y
	au = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(au) {
		goto z
	}
	if u(au) < 1044816030 {
		R = d(1)
		goto c
	}
	bV = Fn11982(m, c, d(0))
	a = m.M
	R = bV
c:
	m.G0 = Y + 16
	b0 = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 8)))
	ay = base.F64_div(aQ, bU)
	aV = base.F64_mul(s, base.F64_mul(R, ay))
	ae = base.F64_sub(b0, aV)
	bt = m.G0
	Z = bt - 16
	m.G0 = Z
	av = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(av) {
		goto A
	}
	if u(av) < 1045430272 {
		S = c
		goto d
	}
	b1 = Fn11985(m, c, d(0), 0)
	a = m.M
	S = b1
d:
	m.G0 = Z + 16
	af = base.F64_mul(s, base.F64_mul(ay, S))
	ag = base.F64_mul(ay, y)
	b6 = *D(p.Add(a, v(u(l0))+320))
	if base.F64_lt(base.F64_sub(base.F64_sub(base.F64_mul(ae, aV), base.F64_mul(af, af)), base.F64_mul(base.F64_mul(ag, ag), b6)), d(0)) == 0 {
		goto B
	}
	ah = Fn41819(m, t+16, -20)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = 412316860517
	*I(p.Add(a, v(u(t))+4)) = 574052
	*I(p.Add(a, u(t))) = 243026
	Fn41820(m, ah, t)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if !(u(ar) < 2146435072) {
		ai = base.F64_sub(T, T)
		goto k
	}
	bl = Fn11984(m, T, U)
	a = m.M
	bF = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	bG = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 8)))
	bH = Fn11988(m, bF, bG, bl&1)
	a = m.M
	ai = bH
	goto k
l:
	b = ax
	goto q
w:
	if 1071382527 < u(L) {
		goto D
	}
	if 1044381696 <= u(L) {
		e = w
		V = -1
		goto f
	}
	ax = w
	goto l
f:
	aw = base.F64_mul(e, e)
	f = base.F64_mul(aw, aw)
	aR = base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	aS = base.F64_mul(aw, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(L) {
		goto E
	}
	b = base.F64_sub(e, base.F64_mul(e, base.F64_add(aR, aS)))
	goto q
D:
	x = base.F64_abs(w)
	if 1072889855 < u(L) {
		goto F
	}
	if 1072037887 < u(L) {
		goto G
	}
	e = base.F64_div(base.F64_add(base.F64_add(x, x), d(-1)), base.F64_add(x, d(2)))
	V = 0
	goto f
F:
	if 1073971199 < u(L) {
		goto H
	}
	e = base.F64_div(base.F64_add(x, d(-1.5)), base.F64_add(base.F64_mul(x, d(1.5)), d(1)))
	V = 2
	goto f
G:
	e = base.F64_div(base.F64_add(x, d(-1)), base.F64_add(x, d(1)))
	V = 1
	goto f
H:
	e = base.F64_div(d(-1), x)
	V = 3
	goto f
E:
	aL = V << 3
	bI = *D(p.Add(a, base.MemoryEA(m, v(u(aL)), 9826080, 8)))
	bJ = *D(p.Add(a, base.MemoryEA(m, v(u(aL)), 9826112, 8)))
	aT = base.F64_sub(bI, base.F64_sub(base.F64_sub(base.F64_mul(e, base.F64_add(aR, aS)), bJ), e))
	if be < 0 {
		goto I
	}
	aU = aT
J:
	ax = aU
	goto l
I:
	aU = base.F64_neg(aT)
	goto J
x:
	if !(u(as) < 2146435072) {
		s = base.F64_sub(b, b)
		goto a
	}
	bn = Fn11984(m, b, W)
	a = m.M
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 8)))
	ak = *D(p.Add(a, u(W)))
	switch bn & 3 {
	default:
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	}
	bL = Fn11982(m, ak, aj)
	a = m.M
	s = bL
	goto a
M:
	bO = Fn11985(m, ak, aj, 1)
	a = m.M
	s = bO
	goto a
L:
	bN = Fn11982(m, ak, aj)
	a = m.M
	s = base.F64_neg(bN)
	goto a
K:
	bM = Fn11985(m, ak, aj, 1)
	a = m.M
	s = base.F64_neg(bM)
	goto a
y:
	if !(u(at) < 2146435072) {
		y = base.F64_sub(b, b)
		goto b
	}
	bp = Fn11984(m, b, X)
	a = m.M
	al = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 8)))
	am = *D(p.Add(a, u(X)))
	switch bp & 3 {
	default:
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	}
	bQ = Fn11985(m, am, al, 1)
	a = m.M
	y = bQ
	goto b
P:
	bT = Fn11982(m, am, al)
	a = m.M
	y = base.F64_neg(bT)
	goto b
O:
	bS = Fn11985(m, am, al, 1)
	a = m.M
	y = base.F64_neg(bS)
	goto b
N:
	bR = Fn11982(m, am, al)
	a = m.M
	y = bR
	goto b
e:
	return
z:
	if !(u(au) < 2146435072) {
		R = base.F64_sub(c, c)
		goto c
	}
	bs = Fn11984(m, c, Y)
	a = m.M
	an = *D(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8)))
	ao = *D(p.Add(a, u(Y)))
	switch bs & 3 {
	default:
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	}
	bW = Fn11982(m, ao, an)
	a = m.M
	R = bW
	goto c
S:
	bZ = Fn11985(m, ao, an, 1)
	a = m.M
	R = bZ
	goto c
R:
	bY = Fn11982(m, ao, an)
	a = m.M
	R = base.F64_neg(bY)
	goto c
Q:
	bX = Fn11985(m, ao, an, 1)
	a = m.M
	R = base.F64_neg(bX)
	goto c
B:
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 8)))
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 1))))
	if bA != 1 {
		goto T
	}
	b7 = Fn33775(m, ag, ae)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto e
	}
	z = base.F64_div(af, b7)
	bf = base.I64_reinterpret_f64(z)
	N = base.I32_wrap_i64(j(v(bf)>>32)) & 2147483647
	if u(N) < 1141899264 {
		goto U
	}
	if base.F64_ne(z, z) != 0 {
		aA = z
		goto m
	}
	aB = base.F64_copysign(d(1.5707963267948966), z)
r:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(aW, aB)
	ca = *D(p.Add(a, v(u(l0))+336))
	C = base.F64_div(ag, ae)
	bg = base.I64_reinterpret_f64(C)
	O = base.I32_wrap_i64(j(v(bg)>>32)) & 2147483647
	if u(O) < 1141899264 {
		goto V
	}
	if base.F64_ne(C, C) != 0 {
		aD = C
		goto n
	}
	aE = base.F64_copysign(d(1.5707963267948966), C)
s:
	bd = base.F64_mul(ca, aE)
W:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = bd
	m.G0 = t + 32
	return
A:
	if !(u(av) < 2146435072) {
		S = base.F64_sub(c, c)
		goto d
	}
	bu = Fn11984(m, c, Z)
	a = m.M
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 8)))
	aq = *D(p.Add(a, u(Z)))
	switch bu & 3 {
	default:
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	}
	b2 = Fn11985(m, aq, ap, 1)
	a = m.M
	S = b2
	goto d
Z:
	b5 = Fn11982(m, aq, ap)
	a = m.M
	S = base.F64_neg(b5)
	goto d
Y:
	b4 = Fn11985(m, aq, ap, 1)
	a = m.M
	S = base.F64_neg(b4)
	goto d
X:
	b3 = Fn11982(m, aq, ap)
	a = m.M
	S = b3
	goto d
C:
	bx = i(m.ExcTag)
	cj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = t
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = 10891920
	by = Fn8971(m, ah+8)
	a = m.M
	bz = Fn8959(m, ah)
	a = m.M
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(cj)
		m.ExcPending = 1
	}
	goto e
T:
	F = base.F64_div(af, ae)
	bh = base.I64_reinterpret_f64(F)
	P = base.I32_wrap_i64(j(v(bh)>>32)) & 2147483647
	if u(P) < 1141899264 {
		goto aa
	}
	if base.F64_ne(F, F) != 0 {
		aG = F
		goto o
	}
	aH = base.F64_copysign(d(1.5707963267948966), F)
t:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(aH, aW)
	cf = *D(p.Add(a, v(u(l0))+336))
	cg = Fn33775(m, af, ae)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto e
	}
	H = base.F64_div(ag, cg)
	bi = base.I64_reinterpret_f64(H)
	Q = base.I32_wrap_i64(j(v(bi)>>32)) & 2147483647
	if u(Q) < 1141899264 {
		goto ab
	}
	if base.F64_ne(H, H) != 0 {
		aJ = H
		goto p
	}
	aK = base.F64_copysign(d(1.5707963267948966), H)
u:
	bd = base.F64_mul(cf, aK)
	goto W
m:
	aB = aA
	goto r
U:
	if 1071382527 < u(N) {
		goto ac
	}
	if 1044381696 <= u(N) {
		g = z
		aa = -1
		goto g
	}
	aA = z
	goto m
g:
	az = base.F64_mul(g, g)
	h = base.F64_mul(az, az)
	aX = base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	aY = base.F64_mul(az, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(N) {
		goto ad
	}
	aB = base.F64_sub(g, base.F64_mul(g, base.F64_add(aX, aY)))
	goto r
ac:
	A = base.F64_abs(z)
	if 1072889855 < u(N) {
		goto ae
	}
	if 1072037887 < u(N) {
		goto af
	}
	g = base.F64_div(base.F64_add(base.F64_add(A, A), d(-1)), base.F64_add(A, d(2)))
	aa = 0
	goto g
ae:
	if 1073971199 < u(N) {
		goto ag
	}
	g = base.F64_div(base.F64_add(A, d(-1.5)), base.F64_add(base.F64_mul(A, d(1.5)), d(1)))
	aa = 2
	goto g
af:
	g = base.F64_div(base.F64_add(A, d(-1)), base.F64_add(A, d(1)))
	aa = 1
	goto g
ag:
	g = base.F64_div(d(-1), A)
	aa = 3
	goto g
ad:
	aM = aa << 3
	b8 = *D(p.Add(a, base.MemoryEA(m, v(u(aM)), 9826080, 8)))
	b9 = *D(p.Add(a, base.MemoryEA(m, v(u(aM)), 9826112, 8)))
	aZ = base.F64_sub(b8, base.F64_sub(base.F64_sub(base.F64_mul(g, base.F64_add(aX, aY)), b9), g))
	if bf < 0 {
		goto ah
	}
	a0 = aZ
ai:
	aA = a0
	goto m
ah:
	a0 = base.F64_neg(aZ)
	goto ai
n:
	aE = aD
	goto s
V:
	if 1071382527 < u(O) {
		goto aj
	}
	if 1044381696 <= u(O) {
		k = C
		ab = -1
		goto h
	}
	aD = C
	goto n
h:
	aC = base.F64_mul(k, k)
	l = base.F64_mul(aC, aC)
	a1 = base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	a2 = base.F64_mul(aC, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(O) {
		goto ak
	}
	aE = base.F64_sub(k, base.F64_mul(k, base.F64_add(a1, a2)))
	goto s
aj:
	E = base.F64_abs(C)
	if 1072889855 < u(O) {
		goto al
	}
	if 1072037887 < u(O) {
		goto am
	}
	k = base.F64_div(base.F64_add(base.F64_add(E, E), d(-1)), base.F64_add(E, d(2)))
	ab = 0
	goto h
al:
	if 1073971199 < u(O) {
		goto an
	}
	k = base.F64_div(base.F64_add(E, d(-1.5)), base.F64_add(base.F64_mul(E, d(1.5)), d(1)))
	ab = 2
	goto h
am:
	k = base.F64_div(base.F64_add(E, d(-1)), base.F64_add(E, d(1)))
	ab = 1
	goto h
an:
	k = base.F64_div(d(-1), E)
	ab = 3
	goto h
ak:
	aN = ab << 3
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(aN)), 9826080, 8)))
	cc = *D(p.Add(a, base.MemoryEA(m, v(u(aN)), 9826112, 8)))
	a3 = base.F64_sub(cb, base.F64_sub(base.F64_sub(base.F64_mul(k, base.F64_add(a1, a2)), cc), k))
	if bg < 0 {
		goto ao
	}
	a4 = a3
ap:
	aD = a4
	goto n
ao:
	a4 = base.F64_neg(a3)
	goto ap
o:
	aH = aG
	goto t
aa:
	if 1071382527 < u(P) {
		goto aq
	}
	if 1044381696 <= u(P) {
		n = F
		ac = -1
		goto i
	}
	aG = F
	goto o
i:
	aF = base.F64_mul(n, n)
	o = base.F64_mul(aF, aF)
	a5 = base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	a6 = base.F64_mul(aF, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(P) {
		goto ar
	}
	aH = base.F64_sub(n, base.F64_mul(n, base.F64_add(a5, a6)))
	goto t
aq:
	G = base.F64_abs(F)
	if 1072889855 < u(P) {
		goto as
	}
	if 1072037887 < u(P) {
		goto at
	}
	n = base.F64_div(base.F64_add(base.F64_add(G, G), d(-1)), base.F64_add(G, d(2)))
	ac = 0
	goto i
as:
	if 1073971199 < u(P) {
		goto au
	}
	n = base.F64_div(base.F64_add(G, d(-1.5)), base.F64_add(base.F64_mul(G, d(1.5)), d(1)))
	ac = 2
	goto i
at:
	n = base.F64_div(base.F64_add(G, d(-1)), base.F64_add(G, d(1)))
	ac = 1
	goto i
au:
	n = base.F64_div(d(-1), G)
	ac = 3
	goto i
ar:
	aO = ac << 3
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(aO)), 9826080, 8)))
	ce = *D(p.Add(a, base.MemoryEA(m, v(u(aO)), 9826112, 8)))
	a7 = base.F64_sub(cd, base.F64_sub(base.F64_sub(base.F64_mul(n, base.F64_add(a5, a6)), ce), n))
	if bh < 0 {
		goto av
	}
	a8 = a7
aw:
	aG = a8
	goto o
av:
	a8 = base.F64_neg(a7)
	goto aw
p:
	aK = aJ
	goto u
ab:
	if 1071382527 < u(Q) {
		goto ax
	}
	if 1044381696 <= u(Q) {
		q = H
		ad = -1
		goto j
	}
	aJ = H
	goto p
j:
	aI = base.F64_mul(q, q)
	r = base.F64_mul(aI, aI)
	a9 = base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	ba = base.F64_mul(aI, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(Q) {
		goto ay
	}
	aK = base.F64_sub(q, base.F64_mul(q, base.F64_add(a9, ba)))
	goto u
ax:
	K = base.F64_abs(H)
	if 1072889855 < u(Q) {
		goto az
	}
	if 1072037887 < u(Q) {
		goto aA
	}
	q = base.F64_div(base.F64_add(base.F64_add(K, K), d(-1)), base.F64_add(K, d(2)))
	ad = 0
	goto j
az:
	if 1073971199 < u(Q) {
		goto aB
	}
	q = base.F64_div(base.F64_add(K, d(-1.5)), base.F64_add(base.F64_mul(K, d(1.5)), d(1)))
	ad = 2
	goto j
aA:
	q = base.F64_div(base.F64_add(K, d(-1)), base.F64_add(K, d(1)))
	ad = 1
	goto j
aB:
	q = base.F64_div(d(-1), K)
	ad = 3
	goto j
ay:
	aP = ad << 3
	ch = *D(p.Add(a, base.MemoryEA(m, v(u(aP)), 9826080, 8)))
	ci = *D(p.Add(a, base.MemoryEA(m, v(u(aP)), 9826112, 8)))
	bb = base.F64_sub(ch, base.F64_sub(base.F64_sub(base.F64_mul(q, base.F64_add(a9, ba)), ci), q))
	if bi < 0 {
		goto aC
	}
	bc = bb
aD:
	aJ = bc
	goto p
aC:
	bc = base.F64_neg(bb)
	goto aD
}
func Fn42889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bs, c, bt, F, am, bu, bv, G, an, bw, aN, T, ao, bx, H, ap i
	var by, bz, K, aq, bA, bB, L, ar, bC, bD, bE, N, as, bF, at, aO i
	var aP, aQ, U, au, V, bG, bH, bI, bJ, bK, av, aR, aS, W, O, X i
	var aw, e, bL, Y, Z, bM, bN, bO, bP, k, bQ, aa, ab, bR, bS, bT d
	var bU, o, f, aT, bV, aU, ax, ay, az, aV, aA, bW, aW, g, bX, ac d
	var ad, bY, bZ, b0, b1, l, b2, ae, af, b3, b4, b5, b6, q, b7, ag d
	var ah, b8, b9, ca, cb, b, n, y, z, A, r, aX, aY, s, t, aB d
	var aZ, a0, a1, a2, P, aC, a3, Q, aD, a4, ai, cc, aj, ak, cd, ce d
	var cf, cg, w, al, x, B, ch, a5, ci, a6, a7, cj, R, a8, a9, ba d
	var bb, bc, bd, aE, be, bf, aF, bg, bh, ck, C, aG, bi, aH, E, aI d
	var bj, aJ, cl, bk, bl, cm, cn, bm, co, cp, cq, S, cr, aK, h, cs d
	var ct, cu d
	var aL, bn, bo, bp, bq, cv, br, aM j
	_, _, _ = bD, bJ, bK
	bs = m.G0
	c = bs - 48
	m.G0 = c
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	e = base.F64_add(aw, aw)
	bt = m.G0
	F = bt - 16
	m.G0 = F
	am = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(am) {
		goto n
	}
	if u(am) < 1044816030 {
		k = d(1)
		goto b
	}
	bL = Fn11982(m, e, d(0))
	a = m.M
	k = bL
b:
	m.G0 = F + 16
	bv = m.G0
	G = bv - 16
	m.G0 = G
	an = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(an) {
		goto o
	}
	if u(an) < 1045430272 {
		o = e
		goto c
	}
	bQ = Fn11985(m, e, d(0), 0)
	a = m.M
	o = bQ
c:
	m.G0 = G + 16
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	aN = l0 + 360
	aT = d(0)
	bV = *D(p.Add(a, base.MemoryEA(m, v(u(aN)), 40, 8)))
	ax = aT
	az = bV
	ao = 32
	aA = aT
	aU = ax
	ay = az
	T = ao
	aV = aA
p:
	if T == -8 {
		goto q
	}
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(aN+T)), 0, 8)))
	aW = base.F64_add(base.F64_sub(base.F64_mul(base.F64_add(k, k), ay), aU), bW)
	ax = ay
	az = aW
	ao = T + -8
	aA = aW
	aU = ax
	ay = az
	T = ao
	aV = aA
	goto p
n:
	if !(u(am) < 2146435072) {
		k = base.F64_sub(e, e)
		goto b
	}
	bu = Fn11984(m, e, F)
	a = m.M
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	Z = *D(p.Add(a, u(F)))
	switch bu & 3 {
	default:
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	}
	bM = Fn11982(m, Z, Y)
	a = m.M
	k = bM
	goto b
t:
	bP = Fn11985(m, Z, Y, 1)
	a = m.M
	k = bP
	goto b
s:
	bO = Fn11982(m, Z, Y)
	a = m.M
	k = base.F64_neg(bO)
	goto b
r:
	bN = Fn11985(m, Z, Y, 1)
	a = m.M
	k = base.F64_neg(bN)
	goto b
o:
	if !(u(an) < 2146435072) {
		o = base.F64_sub(e, e)
		goto c
	}
	bw = Fn11984(m, e, G)
	a = m.M
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	ab = *D(p.Add(a, u(G)))
	switch bw & 3 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	bR = Fn11985(m, ab, aa, 1)
	a = m.M
	o = bR
	goto c
w:
	bU = Fn11982(m, ab, aa)
	a = m.M
	o = base.F64_neg(bU)
	goto c
v:
	bT = Fn11985(m, ab, aa, 1)
	a = m.M
	o = base.F64_neg(bT)
	goto c
u:
	bS = Fn11982(m, ab, aa)
	a = m.M
	o = bS
	goto c
x:
	bx = m.G0
	H = bx - 16
	m.G0 = H
	ap = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(ap) {
		goto y
	}
	if u(ap) < 1044816030 {
		l = d(1)
		goto d
	}
	bX = Fn11982(m, g, d(0))
	a = m.M
	l = bX
d:
	m.G0 = H + 16
	bz = m.G0
	K = bz - 16
	m.G0 = K
	aq = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(aq) {
		goto z
	}
	if u(aq) < 1044816030 {
		q = d(1)
		goto e
	}
	b2 = Fn11982(m, f, d(0))
	a = m.M
	q = b2
e:
	m.G0 = K + 16
	bB = m.G0
	L = bB - 16
	m.G0 = L
	ar = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(ar) {
		goto A
	}
	if u(ar) < 1045430272 {
		b = g
		goto f
	}
	b7 = Fn11985(m, g, d(0), 0)
	a = m.M
	b = b7
f:
	m.G0 = L + 16
	n = base.F64_mul(l, q)
	y = base.F64_abs(b)
	z = base.F64_abs(n)
	bD = base.B2i32(v(base.I64_reinterpret_f64(y)) < v(base.I64_reinterpret_f64(z)))
	if v(base.I64_reinterpret_f64(y)) < v(base.I64_reinterpret_f64(z)) {
		goto B
	}
	A = z
C:
	aL = base.I64_reinterpret_f64(A)
	bn = j(v(aL) >> 52)
	if bn == 2047 {
		a4 = A
		goto j
	}
	if v(base.I64_reinterpret_f64(y)) < v(base.I64_reinterpret_f64(z)) {
		goto D
	}
	r = y
E:
	if base.B2i32(aL == 0) == 0 {
		goto F
	}
	ai = r
h:
	bE = m.G0
	N = bE - 16
	m.G0 = N
	as = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(as) {
		goto G
	}
	if u(as) < 1045430272 {
		w = f
		goto g
	}
	cc = Fn11985(m, f, d(0), 0)
	a = m.M
	w = cc
g:
	m.G0 = N + 16
	al = base.F64_div(d(1), ai)
	x = base.F64_mul(base.F64_mul(l, w), al)
	B = base.F64_abs(x)
	bq = base.I64_reinterpret_f64(x)
	at = base.I32_wrap_i64(j(v(bq)>>52)) & 2047
	if u(at) < 1049 {
		goto H
	}
	ch = Fn9283(m, B)
	a = m.M
	R = base.F64_add(ch, d(0.6931471805599453))
i:
	if bq < 0 {
		goto I
	}
	a8 = R
J:
	aO = l0 + 456
	a9 = base.F64_add(al, al)
	ba = base.F64_mul(al, a9)
	bb = base.F64_mul(n, ba)
	bc = base.F64_mul(b, bb)
	bd = d(-1)
	aE = base.F64_add(base.F64_mul(n, bb), bd)
	be = base.F64_mul(x, a9)
	bf = base.F64_add(ba, bd)
	aP = c + 40
	aQ = 32
	aF = d(0)
	bg = base.F64_mul(base.F64_add(aE, aE), bf)
	bh = base.F64_mul(base.F64_mul(bc, d(-2)), be)
	ck = *D(p.Add(a, base.MemoryEA(m, v(u(aO)), 40, 8)))
	aG = ck
	aH = aF
	au = aQ
	aI = aF
	aJ = aF
	C = aG
	bi = aH
	U = au
	E = aI
	bj = aJ
K:
	if U == -8 {
		goto L
	}
	cl = *D(p.Add(a, base.MemoryEA(m, v(u(aO+U)), 0, 8)))
	aG = base.F64_add(base.F64_add(base.F64_mul(base.F64_neg(bh), E), base.F64_sub(base.F64_mul(bg, C), bi)), cl)
	aH = C
	au = U + -8
	aI = base.F64_add(base.F64_mul(bg, E), base.F64_sub(base.F64_mul(bh, C), bj))
	aJ = E
	C = aG
	bi = aH
	U = au
	E = aI
	bj = aJ
	goto K
q:
	g = base.F64_add(base.F64_mul(aV, o), aw)
	goto x
y:
	if !(u(ap) < 2146435072) {
		l = base.F64_sub(g, g)
		goto d
	}
	by = Fn11984(m, g, H)
	a = m.M
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	ad = *D(p.Add(a, u(H)))
	switch by & 3 {
	default:
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	}
	bY = Fn11982(m, ad, ac)
	a = m.M
	l = bY
	goto d
O:
	b1 = Fn11985(m, ad, ac, 1)
	a = m.M
	l = b1
	goto d
N:
	b0 = Fn11982(m, ad, ac)
	a = m.M
	l = base.F64_neg(b0)
	goto d
M:
	bZ = Fn11985(m, ad, ac, 1)
	a = m.M
	l = base.F64_neg(bZ)
	goto d
z:
	if !(u(aq) < 2146435072) {
		q = base.F64_sub(f, f)
		goto e
	}
	bA = Fn11984(m, f, K)
	a = m.M
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	af = *D(p.Add(a, u(K)))
	switch bA & 3 {
	default:
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	}
	b3 = Fn11982(m, af, ae)
	a = m.M
	q = b3
	goto e
R:
	b6 = Fn11985(m, af, ae, 1)
	a = m.M
	q = b6
	goto e
Q:
	b5 = Fn11982(m, af, ae)
	a = m.M
	q = base.F64_neg(b5)
	goto e
P:
	b4 = Fn11985(m, af, ae, 1)
	a = m.M
	q = base.F64_neg(b4)
	goto e
A:
	if !(u(ar) < 2146435072) {
		b = base.F64_sub(g, g)
		goto f
	}
	bC = Fn11984(m, g, L)
	a = m.M
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	ah = *D(p.Add(a, u(L)))
	switch bC & 3 {
	default:
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	}
	b8 = Fn11985(m, ah, ag, 1)
	a = m.M
	b = b8
	goto f
U:
	cb = Fn11982(m, ah, ag)
	a = m.M
	b = base.F64_neg(cb)
	goto f
T:
	ca = Fn11985(m, ah, ag, 1)
	a = m.M
	b = base.F64_neg(ca)
	goto f
S:
	b9 = Fn11982(m, ah, ag)
	a = m.M
	b = b9
	goto f
j:
	ai = a4
	goto h
B:
	A = y
	goto C
D:
	r = z
	goto E
F:
	bo = base.I64_reinterpret_f64(r)
	bp = j(v(bo) >> 52)
	if bp == 2047 {
		ai = r
		goto h
	}
	if !(base.I32_wrap_i64(bp)-base.I32_wrap_i64(bn) < 65) {
		ai = base.F64_add(y, z)
		goto h
	}
	if v(bo) < 6908521828386340864 {
		goto V
	}
	aX = d(1.90109156629516e-211)
	s = base.F64_mul(A, aX)
	t = base.F64_mul(r, aX)
	aB = d(5.260135901548374e+210)
k:
	aZ = base.F64_mul(t, t)
	a0 = base.F64_mul(s, s)
	a1 = d(1.34217729e+08)
	a2 = base.F64_mul(s, a1)
	P = base.F64_add(a2, base.F64_sub(s, a2))
	aC = base.F64_sub(s, P)
	a3 = base.F64_mul(t, a1)
	Q = base.F64_add(a3, base.F64_sub(t, a3))
	aD = base.F64_sub(t, Q)
	a4 = base.F64_mul(aB, base.F64_sqrt(base.F64_add(aZ, base.F64_add(a0, base.F64_add(base.F64_add(base.F64_mul(aC, aC), base.F64_add(base.F64_mul(base.F64_add(P, P), aC), base.F64_sub(base.F64_mul(P, P), a0))), base.F64_add(base.F64_mul(aD, aD), base.F64_add(base.F64_mul(base.F64_add(Q, Q), aD), base.F64_sub(base.F64_mul(Q, Q), aZ))))))))
	goto j
V:
	if 2580562586483294207 < v(aL) {
		s = A
		t = r
		aB = d(1)
		goto k
	}
	aY = d(5.260135901548374e+210)
	s = base.F64_mul(A, aY)
	t = base.F64_mul(r, aY)
	aB = d(1.90109156629516e-211)
	goto k
G:
	if !(u(as) < 2146435072) {
		w = base.F64_sub(f, f)
		goto g
	}
	bF = Fn11984(m, f, N)
	a = m.M
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 8)))
	ak = *D(p.Add(a, u(N)))
	switch bF & 3 {
	default:
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	}
	cd = Fn11985(m, ak, aj, 1)
	a = m.M
	w = cd
	goto g
Y:
	cg = Fn11982(m, ak, aj)
	a = m.M
	w = base.F64_neg(cg)
	goto g
X:
	cf = Fn11985(m, ak, aj, 1)
	a = m.M
	w = base.F64_neg(cf)
	goto g
W:
	ce = Fn11982(m, ak, aj)
	a = m.M
	w = ce
	goto g
H:
	if !(u(at) < 1024) {
		a5 = d(1)
		ci = Fn9283(m, base.F64_add(base.F64_add(B, B), base.F64_div(a5, base.F64_add(B, base.F64_sqrt(base.F64_add(base.F64_mul(x, x), a5))))))
		a = m.M
		R = ci
		goto i
	}
	if u(at) < 997 {
		R = B
		goto i
	}
	a6 = base.F64_mul(x, x)
	a7 = d(1)
	cj = Fn9284(m, base.F64_add(B, base.F64_div(a6, base.F64_add(base.F64_sqrt(base.F64_add(a6, a7)), a7))))
	a = m.M
	R = cj
	goto i
I:
	a8 = base.F64_neg(R)
	goto J
Z:
	cn = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	bm = base.F64_add(a8, cn)
	if base.F64_le(base.F64_abs(bm), d(2.623395162778)) != 0 {
		goto aa
	}
	V = Fn41819(m, c+16, -20)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto l
	}
	*J(p.Add(a, v(u(c))+8)) = 395136991612
	*I(p.Add(a, v(u(c))+4)) = 580436
	*I(p.Add(a, u(c))) = 246348
	Fn41820(m, V, c)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bk = base.F64_mul(bc, bf)
	bl = base.F64_mul(aE, be)
	*D(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = base.F64_sub(base.F64_mul(bk, C), base.F64_mul(bl, E))
	*D(p.Add(a, base.MemoryEA(m, v(u(c+aQ)), 0, 8))) = base.F64_add(base.F64_mul(bk, E), base.F64_mul(bl, C))
	cm = *D(p.Add(a, u(aP)))
	goto Z
aa:
	if base.F64_eq(n, n)&base.F64_eq(b, b) != 0 {
		goto ac
	}
	h = base.F64_add(b, n)
a:
	cs = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
	ct = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_add(base.F64_mul(cs, base.F64_add(h, cm)), ct)
	cu = *D(p.Add(a, v(u(l0))+296))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(bm, cu)
	m.G0 = c + 48
	return
l:
	return
ab:
	bI = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = 10891920
	bJ = Fn8971(m, V+8)
	a = m.M
	bK = Fn8959(m, V)
	a = m.M
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	goto l
ac:
	br = base.I64_reinterpret_f64(n)
	av = base.I32_wrap_i64(j(v(br) >> 32))
	aR = base.I32_wrap_i64(br)
	if av+-1072693248|aR == 0 {
		co = Fn11980(m, b)
		a = m.M
		h = co
		goto a
	}
	aS = i(u(av)>>30) & 2
	aM = base.I64_reinterpret_f64(b)
	W = aS | base.I32_wrap_i64(j(v(aM)>>63))
	O = base.I32_wrap_i64(j(v(aM)>>32)) & 2147483647
	if O|base.I32_wrap_i64(aM) != 0 {
		goto ad
	}
	switch W {
	default:
		aK = b
	case 2:
		goto ae
	case 3:
		goto af
	}
m:
	h = aK
	goto a
ad:
	X = av & 2147483647
	if X|aR != 0 {
		goto ag
	}
	h = base.F64_copysign(d(1.5707963267948966), b)
	goto a
af:
	h = d(-3.141592653589793)
	goto a
ae:
	h = d(3.141592653589793)
	goto a
ag:
	if X != 2146435072 {
		goto ah
	}
	if O == 2146435072 {
		cp = *D(p.Add(a, base.MemoryEA(m, v(u(W<<3)), 9826144, 8)))
		h = cp
		goto a
	}
	cr = *D(p.Add(a, base.MemoryEA(m, v(u(W<<3)), 9826176, 8)))
	aK = cr
	goto m
ah:
	if O == 2146435072 {
		goto ai
	}
	if u(O) <= u(X+67108864) {
		goto aj
	}
ai:
	h = base.F64_copysign(d(1.5707963267948966), b)
	goto a
aj:
	if aS == 0 {
		goto ak
	}
	if u(O+67108864) < u(X) {
		S = d(0)
		goto al
	}
ak:
	cq = Fn11980(m, base.F64_abs(base.F64_div(b, n)))
	a = m.M
	S = cq
al:
	switch W {
	default:
		aK = S
		goto m
	case 1:
		goto am
	case 2:
		goto an
	case 3:
	}
	h = base.F64_add(base.F64_add(S, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
an:
	h = base.F64_sub(d(3.141592653589793), base.F64_add(S, d(-1.2246467991473532e-16)))
	goto a
am:
	h = base.F64_neg(S)
	goto a
}
func Fn43208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, c, r, s, t, w, x, y, k, z, l, A, C, E, F, G i
	var H, J, K, L, n, h, N, O, P, Q, R, S, T, U, V, W i
	var X, e i
	var o, Y, Z, f, g d
	var aa j
	_, _ = N, Q
	q = m.G0
	c = q - 64
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t != 0 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	k = m.T0[y].(func(*base.Module, i) i)(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(k)
	l = 0
	if k != 0 {
		e = l
		goto c
	}
	if l0 != 0 {
		goto e
	}
	o = d(0)
	f = o
	g = o
f:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = g
	*D(p.Add(a, v(u(c))+48)) = f
	*D(p.Add(a, v(u(c))+40)) = g
	*D(p.Add(a, v(u(c))+32)) = f
	*D(p.Add(a, v(u(c))+24)) = g
	*D(p.Add(a, v(u(c))+16)) = f
	*I(p.Add(a, v(u(c))+8)) = 10995992
	J = Fn43135(m, c+8, l1, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(J)
	e = l
c:
	m.G0 = c + 64
	return e
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(W)
	e = 0
	goto c
b:
	L = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	if L == 0 {
		goto h
	}
	m.ExcPending = 1
	goto a
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 116, 4)))
	Y = m.T0[C].(func(*base.Module, i) d)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 120, 4)))
	Z = m.T0[G].(func(*base.Module, i) d)(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	f = Y
	g = Z
	goto f
h:
	n = i(aa)
	m.G0 = c
	h = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = 10995964
	*I(p.Add(a, u(h))) = 0
	N = Fn9026(m, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	Q = Fn9042(m, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if P != 2 {
		goto i
	}
	S = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(S)
	Fn9043(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = 0
	goto c
i:
	Fn25233(m, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = 1
	goto c
g:
	return 0
}
func Fn43802(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var n, e, o, q, r, k, d, s, t, w, x, b, y, z, A, C i
	var D, E, F, G, f, H, K, L, N, O, P, Q, R, l, S, T i
	var U, V, W, X, Y, c, Z, aa, ab, ac, g, ad, ae, af, h i
	var ag, ah, ai, aj j
	_ = K
	n = m.G0
	e = n - 16
	m.G0 = e
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	ag = m.T0[q].(func(*base.Module, i) j)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if v(l1) <= v(ag) {
		c = 0
		goto b
	}
	k = l0 + 96
	d = 0
c:
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	ah = m.T0[t].(func(*base.Module, i) j)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 8))) = ah
	x = i(*B(p.Add(a, v(u(l0))+272)))
	b = Fn43579(m, l0+80, k, x, e+15)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if b == 0 {
		c = d
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 15 {
		goto e
	}
	if d == 0 {
		goto f
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	m.T0[F].(func(*base.Module, i))(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	f = Fn8999(m, b, 11011604, 11011612, 176)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn43580(m, k, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	ai = m.T0[O].(func(*base.Module, i) j)(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if v(ai) < v(l1) {
		d = f
		goto c
	}
	c = f
b:
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto g
	}
	h = c
d:
	m.G0 = e + 16
	return h
a:
	return 0
h:
	c = d
	goto b
e:
	Q = *I(p.Add(a, u(b)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	l = m.T0[R].(func(*base.Module, i) i)(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, u(b)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 40, 4)))
	m.T0[U].(func(*base.Module, i))(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if l == 35 {
		goto i
	}
	if l != 4 {
		c = d
		goto b
	}
i:
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 20, 4)))
	aj = m.T0[X].(func(*base.Module, i) j)(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if v(aj) < v(l1) {
		goto c
	}
	goto h
g:
	g = 0
	if c == g {
		h = g
		goto d
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	m.T0[ae].(func(*base.Module, i))(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	h = g
	goto d
}
func Fn43910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, c, n, d, o, q, r, s, t, w, x, y, e, f, z, A i
	var C, D, E, F, g, G, H, K, L, N, O, P, Q, R, T, U i
	var h, V, W, X i
	var Y, k, Z, aa, ab j
	_, _ = C, N
	l = m.G0
	c = l - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	n = 1
	*B(p.Add(a, u(l0))) = b(n)
	d = l0 + 8
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if o < 0 {
		goto d
	}
	Y = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = Y
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = q
e:
	w = Fn15420(m, l0+20)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = k
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = y
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		goto f
	}
	z = m.T0[f].(func(*base.Module, i) i)(m, base.I32_wrap_i64(k))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*I(p.Add(a, u(c))) = z
f:
	C = Fn43911(m, l0+160, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	U = *I(p.Add(a, v(u(c))+12))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if h == 0 {
		goto h
	}
	V = *I(p.Add(a, u(c)))
	m.T0[h].(func(*base.Module, i))(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto i
	}
h:
	m.G0 = c + 16
	return l0
d:
	r = *I(p.Add(a, u(l2)))
	s = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, d, r, s)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto e
	}
c:
	return 0
a:
	P = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	if -1 < Q {
		goto j
	}
	R = *I(p.Add(a, v(u(l0))+8))
	T = *I(p.Add(a, v(u(l0))+16))
	Fn9018(m, R, T&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto c
b:
	L = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = Fn15421(m, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto a
g:
	E = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if g == 0 {
		goto k
	}
	G = *I(p.Add(a, u(c)))
	m.T0[g].(func(*base.Module, i))(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto l
	}
k:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto b
l:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn44263(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, c, d, N, O, P, t, e, Q, R, T, w, f, V, W, X i
	var x, z, g, Y, Z, aa, y, k, A, ab, ac, C, ad, ae, D, af i
	var ag, ah, E, ai, aj, s, ak, al, F, am, an, ao, G, ap, aq, ar i
	var as, at, au, K, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG i
	var aH, aI, l i
	var n, aJ, aK, o, aL, aM, q, aN, aO, r, aP, aQ j
	L = m.G0
	c = L - 32
	m.G0 = c
	d = c + 23
	n = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))))
	if 250 < v(n) {
		goto g
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(n)
	t = 1
c:
	e = c + 14
	o = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4))))
	if 250 < v(o) {
		goto h
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(o)
	w = 1
d:
	f = c + 9
	q = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))))
	if 250 < v(q) {
		goto i
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(q)
	x = 1
e:
	z = 1
	g = c + z
	r = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4))))
	if 250 < v(r) {
		goto j
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(r)
	y = 1
f:
	k = l0 + 192
	A = c + 23
	ab = Fn44031(m, k, l1, A, d+t-A)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		l = z
		goto b
	}
	C = 1
	ad = *I(p.Add(a, v(u(l0))+112))
	ae = i(*S(p.Add(a, v(u(l0))+123)))
	if ae < 0 {
		goto k
	}
	D = l0 + 112
l:
	af = *I(p.Add(a, v(u(l0))+128))
	ag = Fn44031(m, k, l1, D, af+1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		l = C
		goto b
	}
	E = c + 14
	ai = Fn44031(m, k, l1, E, e+w-E)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		l = C
		goto b
	}
	s = 1
	ak = *I(p.Add(a, v(u(l0))+136))
	al = i(*S(p.Add(a, v(u(l0))+147)))
	if al < 0 {
		goto m
	}
	F = l0 + 136
n:
	am = *I(p.Add(a, v(u(l0))+152))
	an = Fn44031(m, k, l1, F, am+1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		l = s
		goto b
	}
	G = c + 9
	ap = Fn44031(m, k, l1, G, f+x-G)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		l = s
		goto b
	}
	ar = *I(p.Add(a, v(u(l0))+164))
	as = *I(p.Add(a, v(u(l0))+160))
	at = Fn44031(m, k, l1, ar, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		l = s
		goto b
	}
	K = c + 1
	av = Fn44031(m, k, l1, K, g+y-K)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		l = s
		goto b
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	ay = *I(p.Add(a, v(u(l0))+168))
	az = Fn44031(m, k, l1, ax, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		l = s
		goto b
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	aC = *I(p.Add(a, v(u(l0))+160))
	aD = Fn44031(m, k, l1, aB, i(u(aC+7)>>3))
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		l = s
		goto b
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 4)))
	aH = Fn44031(m, k, l1, aF, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	l = aH
b:
	m.G0 = c + 32
	return l
g:
	if !(65535 < v(n)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 2))) = h(n)
		N = 252
		*B(p.Add(a, u(d))) = b(N)
		t = 3
		goto c
	}
	if !(16777215 < v(n)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(n)
		O = 253
		*B(p.Add(a, u(d))) = b(O)
		aJ = j(v(n) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(aJ)
		aK = j(v(n) >> 8)
		*B(p.Add(a, v(u(d))+2)) = b(aK)
		t = 4
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 8))) = n
	P = 254
	*B(p.Add(a, u(d))) = b(P)
	t = 9
	goto c
h:
	if !(65535 < v(o)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))) = h(o)
		Q = 252
		*B(p.Add(a, u(e))) = b(Q)
		w = 3
		goto d
	}
	if !(16777215 < v(o)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(o)
		R = 253
		*B(p.Add(a, u(e))) = b(R)
		aL = j(v(o) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))) = b(aL)
		aM = j(v(o) >> 8)
		*B(p.Add(a, v(u(e))+2)) = b(aM)
		w = 4
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 8))) = o
	T = 254
	*B(p.Add(a, u(e))) = b(T)
	w = 9
	goto d
i:
	if !(65535 < v(q)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 2))) = h(q)
		V = 252
		*B(p.Add(a, u(f))) = b(V)
		x = 3
		goto e
	}
	if !(16777215 < v(q)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))) = b(q)
		W = 253
		*B(p.Add(a, u(f))) = b(W)
		aN = j(v(q) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))) = b(aN)
		aO = j(v(q) >> 8)
		*B(p.Add(a, v(u(f))+2)) = b(aO)
		x = 4
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 8))) = q
	X = 254
	*B(p.Add(a, u(f))) = b(X)
	x = 9
	goto e
j:
	if !(65535 < v(r)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 2))) = h(r)
		Y = 252
		*B(p.Add(a, u(g))) = b(Y)
		y = 3
		goto f
	}
	if !(16777215 < v(r)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))) = b(r)
		Z = 253
		*B(p.Add(a, u(g))) = b(Z)
		aP = j(v(r) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))) = b(aP)
		aQ = j(v(r) >> 8)
		*B(p.Add(a, v(u(g))+2)) = b(aQ)
		y = 4
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 8))) = r
	aa = 254
	*B(p.Add(a, u(g))) = b(aa)
	y = 9
	goto f
a:
	return 0
k:
	D = ad
	goto l
m:
	F = ak
	goto n
}
func Fn44909(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) {
	a := m.M
	var q, r, h, k, l, c, e, A, n, C, D, R, S, s, T, E i
	var V, W, X, Y, f, o, Z, F, t, w, g, G, aa, ab, x, ac i
	var H, ad, ae, af, K, ag, ah, d, ai, aj, y i
	var L, N, O, z, P, ak, al, Q j
	_, _ = W, ae
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = q
	*B(p.Add(a, v(u(l0))+84)) = b(q)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if h == q {
		g = r
		goto a
	}
	L = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if l2 <= L {
		c = r
		e = h
		O = L
		goto e
	}
	k = h
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	if l == 0 {
		goto g
	}
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	if N < l2 {
		k = l
		goto f
	}
	c = k + 16
	e = l
	O = N
e:
	z = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	if l3 < z {
		g = c
		goto a
	}
	if z < l2 {
		goto h
	}
	P = l2
i:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if A == 0 {
		w = e
		Q = O
		goto j
	}
	n = e
	C = A
k:
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	if l3 < ak {
		t = n
		goto l
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if R != 0 {
		goto m
	}
	f = n
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	Z = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, v(u(f))+16)) = Z
	*I(p.Add(a, v(u(l0))+76)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = o
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if F != 0 {
		n = o
		C = F
		goto k
	}
	t = o
l:
	al = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	w = t
	Q = al
j:
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = P
	if l3 <= Q {
		y = c
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = l3
	y = c
c:
	*I(p.Add(a, u(l1))) = y
	return
a:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if aa == 0 {
		goto d
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 1))))
	if ab != 0 {
		goto d
	}
	x = G + 4
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if ac&15 != 0 {
		goto n
	}
	H = 0
	ad = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, x, i(4), 4))), base.Ui32(H), base.Ui32(i(10))))
	if ad == H {
		goto o
	}
n:
	ae = Fn9547(m, x, 0)
	a = m.M
o:
	af = 1
	*B(p.Add(a, v(u(l4))+4)) = b(af)
d:
	K = *I(p.Add(a, v(u(l0))+76))
	if K != 0 {
		d = K
		goto p
	}
	Fn44907(m, l0, 8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto q
	}
	ah = *I(p.Add(a, v(u(l0))+76))
	d = ah
p:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, v(u(l0))+76)) = ai
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, v(u(d))+16)) = aj
	*J(p.Add(a, v(u(d))+8)) = l3
	*J(p.Add(a, u(d))) = l2
	*I(p.Add(a, u(g))) = d
	y = g
	goto c
g:
	g = k + 16
	goto a
h:
	P = z
	goto i
m:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 1))))
	if S != 0 {
		f = n
		goto b
	}
	s = D + 4
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if T&15 != 0 {
		goto r
	}
	E = 0
	V = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(E), base.Ui32(i(10))))
	if V == E {
		goto s
	}
r:
	W = Fn9547(m, s, 0)
	a = m.M
s:
	X = 1
	*B(p.Add(a, v(u(l4))+4)) = b(X)
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = Y
	goto b
q:
	return
}
func Fn45239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, e, o, k, q, r, c, s, d, t, f, w, x, y, z i
	var A, C, D, E, F, G, H, J, K, L, N, g, l, O, P, Q i
	var R, T, V, h, W i
	var X, Y, Z j
	_, _, _, _ = r, P, T, W
	n = m.G0
	b = n - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 1126
	*I(p.Add(a, v(u(b))+40)) = 516290
	e = l0 + 3128
	*I(p.Add(a, v(u(b))+36)) = e
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if o&15 != 0 {
		goto d
	}
	k = 0
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(k), base.Ui32(i(10))))
	if q == k {
		goto e
	}
d:
	r = Fn9547(m, e, 0)
	a = m.M
e:
	c = Fn9646(m, b+24, 452691)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = Fn9646(m, b+12, 452520)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	f = Fn45245(m, l0, c, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < G {
		goto g
	}
	H = *I(p.Add(a, u(d)))
	J = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, H, J&2147483647)
	a = m.M
g:
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < K {
		goto h
	}
	L = *I(p.Add(a, u(c)))
	N = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, L, N&2147483647)
	a = m.M
h:
	g = 0
	if f == g {
		h = g
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if l == 0 {
		h = g
		goto c
	}
	O = *I(p.Add(a, u(f)))
	P = Fn28756(m, l1, O, l, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = l1
c:
	W = Fn9550(m, e)
	a = m.M
	m.G0 = b + 48
	return h
a:
	R = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = Fn12971(m, b+36)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto i
	}
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
i:
	return 0
b:
	C = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < D {
		goto j
	}
	E = *I(p.Add(a, u(c)))
	F = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
f:
	x = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < y {
		goto k
	}
	z = *I(p.Add(a, u(d)))
	A = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto b
}
func Fn45746(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var e u
	a := m.M
	var H, f, K, n, L, N, o, O, q, P, Q, r, s, R, t, S i
	var T, V, W, X, Y, Z, aa, ab, w, g, ac, ad, ae, d, h, af i
	var x, ag, ah, ai, aj, ak, al, am, an, y, ao, z, ap, A, aq, ar i
	var C, as, D, at, au, av, aw, ax, E, l, ay, az, aA, aB, c, F i
	var G i
	var aC, aD, aE, aF j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = N, R, aa, ad, ae, ah, ai, aq, ar, as, aw, az, aA
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = l1 + 14824
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[8]))), 0, 1))))
	if K&15 != 0 {
		goto g
	}
	n = 0
	L = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if L == n {
		goto h
	}
g:
	N = Fn9547(m, f, 0)
	a = m.M
h:
	c = l1 + i(k[9])
	o = l1 + 14248
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(556), 4)))))
	if O == 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 552, 4)))
	*I(p.Add(a, v(u(c))+552)) = q + 1
	P = *I(p.Add(a, v(u(c))+8))
	Q = *I(p.Add(a, v(u(c))+4))
	if Q < 0 {
		goto i
	}
	r = l1 + 14256
j:
	s = 536
	base.MemoryCopy(m, l0, r+q*s, s)
	R = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, o, i(556), 4))), base.Ui32(i(1))))
	t = *I(p.Add(a, v(u(c))+552))
	S = *I(p.Add(a, v(u(c))+544))
	if t != S {
		goto c
	}
	*I(p.Add(a, v(u(c))+552)) = 0
	T = *I(p.Add(a, v(u(c))+548))
	*I(p.Add(a, v(u(c))+548)) = T - t
c:
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(14804), 4)))))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 14792, 4)))
	if V != W+-1 {
		goto a
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 14809, 1))))
	if X != 1 {
		goto a
	}
	Y = 0
	*B(p.Add(a, v(u(l1))+v(k[10]))) = b(Y)
	F = l1 + i(k[11])
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if Z != 0 {
		goto k
	}
	aa = Fn9521(m, l1+14852, 1)
	a = m.M
a:
	ae = Fn9550(m, f)
	a = m.M
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(14804), 4)))))
	h = l2 + 8420
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+i(k[12]))), 0, 1))))
	if af&15 != 0 {
		goto l
	}
	x = 0
	ag = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(x), base.Ui32(i(10))))
	if ag == x {
		goto m
	}
l:
	ah = Fn9547(m, h, 0)
	a = m.M
m:
	ai = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l2, i(8416), 4))), base.Ui32(i(1))))
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8536, 8)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 40, 4)))
	aD = j(*U(p.Add(a, base.MemoryEA(m, v(u(aj)), 24, 4))))
	*J(p.Add(a, v(u(l2))+v(k[13]))) = aC - aD
	if d == 0 {
		goto d
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 14992, 4)))
	if u(ak) <= u(d) {
		goto d
	}
	al = *I(p.Add(a, v(u(l1))+v(k[14])))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12892, 4))) = al
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 14988, 4)))
	if u(d) <= u(y) {
		goto n
	}
	ao = *I(p.Add(a, v(u(l1))+v(k[15])))
	z = d - y
	*I(p.Add(a, v(u(l1))+v(k[15]))) = z
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 14996, 4)))
	A = z - ao
	*I(p.Add(a, v(u(l1))+v(k[16]))) = ap + A
	aq = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(12896), 4))), base.Ui32(A)))
	ar = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(13000), 4))), base.Ui32(i(1))))
f:
	aE = *J(p.Add(a, v(u(l2))+v(k[13])))
	aF = *J(p.Add(a, v(u(l2))+v(k[17])))
	if v(aF) <= v(aE) {
		goto b
	}
	at = i(*B(p.Add(a, v(u(l2))+v(k[18]))))
	if at != 1 {
		goto b
	}
	au = 0
	*B(p.Add(a, v(u(l2))+v(k[18]))) = b(au)
	G = l2 + i(k[19])
	av = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if av != 0 {
		goto o
	}
	aw = Fn9521(m, l2+8448, 1)
	a = m.M
b:
	aA = Fn9550(m, h)
	a = m.M
	aB = *I(p.Add(a, v(u(l1))+v(k[20])))
	*I(p.Add(a, v(u(l1))+v(k[20]))) = aB + 1
	return
i:
	r = P
	goto j
k:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	if ab == 0 {
		goto p
	}
	w = l1 + 14860
q:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[21]))), 0, 4)))
	ac = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4))), base.Ui32(g), base.Ui32(g+1)))
	if g != ac {
		goto q
	}
	ad = Fn9368(m, w, 1)
	a = m.M
p:
	goto a
d:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 14932, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12892, 4)))
	if am != an {
		goto e
	}
	*I(p.Add(a, v(u(l2))+v(k[22]))) = -1
	goto e
n:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 14996, 4)))
	if C == 0 {
		goto f
	}
	as = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l2, i(12896), 4))), base.Ui32(C)))
	D = 0
	*I(p.Add(a, v(u(l1))+v(k[15]))) = D
	*I(p.Add(a, v(u(l1))+v(k[16]))) = D
	goto f
o:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	if ax == 0 {
		goto r
	}
	E = l2 + 8456
s:
	e++
	if e&16383 == 0 {
		base.SpinRelax()
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2+i(k[23]))), 0, 4)))
	ay = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, E, i(0), 4))), base.Ui32(l), base.Ui32(l+1)))
	if l != ay {
		goto s
	}
	az = Fn9368(m, E, 1)
	a = m.M
r:
	goto b
}
func Fn46168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, b, h, k, t, w, c, l, x, y, n, z, A, B, C, D i
	var E, o, q, d, F, G, H, J, K, L, N, f, g, r, O, P i
	var e, Q, R, S, T, U, V, W, X, Y i
	var Z, aa j
	s = m.G0
	b = s - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != k {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if t != w {
		goto f
	}
	e = 0
b:
	if l3 == 0 {
		goto h
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	m.T0[R].(func(*base.Module, i))(m, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
h:
	m.G0 = b + 16
	return e
d:
	V = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if l3 == 0 {
		goto i
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	m.T0[X].(func(*base.Module, i))(m, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
i:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
c:
	return 0
a:
	T = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+12, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto d
f:
	c = h
j:
	if c == k {
		goto k
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+-160)), 0, 4)))
	n = l + y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 4)))
	B = m.T0[A].(func(*base.Module, i, i) i)(m, n, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	if B == 0 {
		c = c + 4
		goto j
	}
	e = 1
	goto b
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	D = Fn48002(m, l2, l3, b+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(b))+12))
	if D != 0 {
		f = o
		g = 1
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = q
	d = q
l:
	if d == 0 {
		goto e
	}
	F = Fn47983(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	H = *I(p.Add(a, v(u(b))+12))
	J = Fn47997(m, H, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto e
	}
	L = *I(p.Add(a, v(u(b))+8))
	d = L
	goto l
g:
	r = 0
	*I(p.Add(a, v(u(b))+12)) = r
	if f == r {
		e = g
		goto b
	}
	O = Fn47998(m, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn9018(m, O, 12)
	a = m.M
	e = g
	goto b
e:
	N = *I(p.Add(a, v(u(b))+12))
	f = N
	g = base.B2i32(d != 0)
	goto g
	goto c
}
func Fn46278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, c, r, s, d, t, w, x, y, z, A, B, e, C, D i
	var E, F, G, H, J, f, g, K, L, h, N, O, P, Q, R, S i
	var T, j, U, V, W, X, Y, Z, aa, k, l, ab, ac, n, ad, ae i
	var af, ag, ah, ai, aj, o, ak, al, am, an, ao, ap, aq i
	Fn46280(m, l0, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	d = m.T0[s].(func(*base.Module, i) i)(m, c+4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 176, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	e = m.T0[B].(func(*base.Module, i) i)(m, b+4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 176, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if u(F) <= u(y) {
		goto b
	}
	H = *I(p.Add(a, u(l2)))
	J = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = J
	*I(p.Add(a, u(l3))) = H
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, u(l2)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 20, 4)))
	h = m.T0[L].(func(*base.Module, i) i)(m, g+4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 176, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 20, 4)))
	j = m.T0[T].(func(*base.Module, i) i)(m, f+4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 176, 4)))
	X = m.T0[W].(func(*base.Module, i) i)(m, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if u(X) <= u(Q) {
		goto b
	}
	Z = *I(p.Add(a, u(l1)))
	aa = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = aa
	*I(p.Add(a, u(l2))) = Z
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, u(l1)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 20, 4)))
	n = m.T0[ac].(func(*base.Module, i) i)(m, l+4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 176, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, n)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 20, 4)))
	o = m.T0[aj].(func(*base.Module, i) i)(m, k+4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 176, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, o)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if u(an) <= u(ag) {
		goto b
	}
	ap = *I(p.Add(a, u(l0)))
	aq = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = aq
	*I(p.Add(a, u(l1))) = ap
b:
	return
a:
	return
}
func Fn46295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, e, f, g, h, j, k, l, c, n, o, q, r, s, t, w i
	var x, y, z, b, A, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad i
	var ae i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, d, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, u(l4)))
	c = m.T0[l].(func(*base.Module, i, i) i)(m, j, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	if c == 0 {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = q
	*I(p.Add(a, u(l2))) = o
	r = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, u(l4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, r, s)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = z
	*I(p.Add(a, u(l1))) = y
b:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	K = *I(p.Add(a, u(l2)))
	L = *I(p.Add(a, u(l4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, J, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto c
	}
	P = *I(p.Add(a, u(l2)))
	Q = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = Q
	*I(p.Add(a, u(l3))) = P
	R = *I(p.Add(a, u(l2)))
	S = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, u(l4)))
	U = m.T0[T].(func(*base.Module, i, i) i)(m, R, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	W = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = X
	*I(p.Add(a, u(l2))) = W
	Y = *I(p.Add(a, u(l1)))
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, u(l4)))
	ab = m.T0[aa].(func(*base.Module, i, i) i)(m, Y, Z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto c
	}
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = ae
	*I(p.Add(a, u(l1))) = ad
c:
	return
a:
	return
d:
	b = *I(p.Add(a, u(l0)))
	if c != 0 {
		A = *I(p.Add(a, u(l2)))
		*I(p.Add(a, u(l0))) = A
		*I(p.Add(a, u(l2))) = b
		goto b
	}
	B = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = B
	*I(p.Add(a, u(l1))) = b
	C = *I(p.Add(a, u(l2)))
	D = *I(p.Add(a, u(l4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, C, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = H
	*I(p.Add(a, u(l2))) = G
	goto b
}
func Fn46297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, e, f, g, h, j, k, l, c, n, o, q, r, s, t, w i
	var x, y, z, b, A, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad i
	var ae i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, d, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, u(l4)))
	c = m.T0[l].(func(*base.Module, i, i) i)(m, j, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	if c == 0 {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = q
	*I(p.Add(a, u(l2))) = o
	r = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, u(l4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, r, s)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = z
	*I(p.Add(a, u(l1))) = y
b:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	K = *I(p.Add(a, u(l2)))
	L = *I(p.Add(a, u(l4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, J, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto c
	}
	P = *I(p.Add(a, u(l2)))
	Q = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = Q
	*I(p.Add(a, u(l3))) = P
	R = *I(p.Add(a, u(l2)))
	S = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, u(l4)))
	U = m.T0[T].(func(*base.Module, i, i) i)(m, R, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	W = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = X
	*I(p.Add(a, u(l2))) = W
	Y = *I(p.Add(a, u(l1)))
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, u(l4)))
	ab = m.T0[aa].(func(*base.Module, i, i) i)(m, Y, Z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto c
	}
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = ae
	*I(p.Add(a, u(l1))) = ad
c:
	return
a:
	return
d:
	b = *I(p.Add(a, u(l0)))
	if c != 0 {
		A = *I(p.Add(a, u(l2)))
		*I(p.Add(a, u(l0))) = A
		*I(p.Add(a, u(l2))) = b
		goto b
	}
	B = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = B
	*I(p.Add(a, u(l1))) = b
	C = *I(p.Add(a, u(l2)))
	D = *I(p.Add(a, u(l4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, C, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = H
	*I(p.Add(a, u(l2))) = G
	goto b
}
func Fn46299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, e, f, g, h, j, k, l, c, n, o, q, r, s, t, w i
	var x, y, z, b, A, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad i
	var ae i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, d, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, u(l4)))
	c = m.T0[l].(func(*base.Module, i, i) i)(m, j, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	if c == 0 {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = q
	*I(p.Add(a, u(l2))) = o
	r = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, u(l4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, r, s)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = z
	*I(p.Add(a, u(l1))) = y
b:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	K = *I(p.Add(a, u(l2)))
	L = *I(p.Add(a, u(l4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, J, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto c
	}
	P = *I(p.Add(a, u(l2)))
	Q = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = Q
	*I(p.Add(a, u(l3))) = P
	R = *I(p.Add(a, u(l2)))
	S = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, u(l4)))
	U = m.T0[T].(func(*base.Module, i, i) i)(m, R, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	W = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = X
	*I(p.Add(a, u(l2))) = W
	Y = *I(p.Add(a, u(l1)))
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, u(l4)))
	ab = m.T0[aa].(func(*base.Module, i, i) i)(m, Y, Z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto c
	}
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = ae
	*I(p.Add(a, u(l1))) = ad
c:
	return
a:
	return
d:
	b = *I(p.Add(a, u(l0)))
	if c != 0 {
		A = *I(p.Add(a, u(l2)))
		*I(p.Add(a, u(l0))) = A
		*I(p.Add(a, u(l2))) = b
		goto b
	}
	B = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = B
	*I(p.Add(a, u(l1))) = b
	C = *I(p.Add(a, u(l2)))
	D = *I(p.Add(a, u(l4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, C, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = H
	*I(p.Add(a, u(l2))) = G
	goto b
}
func Fn46301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, e, f, g, h, j, k, l, c, n, o, q, r, s, t, w i
	var x, y, z, b, A, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad i
	var ae i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, d, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, u(l4)))
	c = m.T0[l].(func(*base.Module, i, i) i)(m, j, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	if c == 0 {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = q
	*I(p.Add(a, u(l2))) = o
	r = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, u(l4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, r, s)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = z
	*I(p.Add(a, u(l1))) = y
b:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	K = *I(p.Add(a, u(l2)))
	L = *I(p.Add(a, u(l4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, J, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto c
	}
	P = *I(p.Add(a, u(l2)))
	Q = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = Q
	*I(p.Add(a, u(l3))) = P
	R = *I(p.Add(a, u(l2)))
	S = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, u(l4)))
	U = m.T0[T].(func(*base.Module, i, i) i)(m, R, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	W = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = X
	*I(p.Add(a, u(l2))) = W
	Y = *I(p.Add(a, u(l1)))
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, u(l4)))
	ab = m.T0[aa].(func(*base.Module, i, i) i)(m, Y, Z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto c
	}
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = ae
	*I(p.Add(a, u(l1))) = ad
c:
	return
a:
	return
d:
	b = *I(p.Add(a, u(l0)))
	if c != 0 {
		A = *I(p.Add(a, u(l2)))
		*I(p.Add(a, u(l0))) = A
		*I(p.Add(a, u(l2))) = b
		goto b
	}
	B = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = B
	*I(p.Add(a, u(l1))) = b
	C = *I(p.Add(a, u(l2)))
	D = *I(p.Add(a, u(l4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, C, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = H
	*I(p.Add(a, u(l2))) = G
	goto b
}
func Fn46303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, e, f, g, h, j, k, l, c, n, o, q, r, s, t, w i
	var x, y, z, b, A, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad i
	var ae i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, d, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, u(l4)))
	c = m.T0[l].(func(*base.Module, i, i) i)(m, j, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	if c == 0 {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = q
	*I(p.Add(a, u(l2))) = o
	r = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, u(l4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, r, s)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = z
	*I(p.Add(a, u(l1))) = y
b:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	K = *I(p.Add(a, u(l2)))
	L = *I(p.Add(a, u(l4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, J, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto c
	}
	P = *I(p.Add(a, u(l2)))
	Q = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = Q
	*I(p.Add(a, u(l3))) = P
	R = *I(p.Add(a, u(l2)))
	S = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, u(l4)))
	U = m.T0[T].(func(*base.Module, i, i) i)(m, R, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	W = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = X
	*I(p.Add(a, u(l2))) = W
	Y = *I(p.Add(a, u(l1)))
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, u(l4)))
	ab = m.T0[aa].(func(*base.Module, i, i) i)(m, Y, Z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto c
	}
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = ae
	*I(p.Add(a, u(l1))) = ad
c:
	return
a:
	return
d:
	b = *I(p.Add(a, u(l0)))
	if c != 0 {
		A = *I(p.Add(a, u(l2)))
		*I(p.Add(a, u(l0))) = A
		*I(p.Add(a, u(l2))) = b
		goto b
	}
	B = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = B
	*I(p.Add(a, u(l1))) = b
	C = *I(p.Add(a, u(l2)))
	D = *I(p.Add(a, u(l4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, C, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = H
	*I(p.Add(a, u(l2))) = G
	goto b
}
func Fn46305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, e, f, g, h, j, k, l, c, n, o, q, r, s, t, w i
	var x, y, z, b, A, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad i
	var ae i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, d, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, u(l4)))
	c = m.T0[l].(func(*base.Module, i, i) i)(m, j, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	if c == 0 {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = q
	*I(p.Add(a, u(l2))) = o
	r = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, u(l4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, r, s)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = z
	*I(p.Add(a, u(l1))) = y
b:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	K = *I(p.Add(a, u(l2)))
	L = *I(p.Add(a, u(l4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, J, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto c
	}
	P = *I(p.Add(a, u(l2)))
	Q = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = Q
	*I(p.Add(a, u(l3))) = P
	R = *I(p.Add(a, u(l2)))
	S = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, u(l4)))
	U = m.T0[T].(func(*base.Module, i, i) i)(m, R, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	W = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = X
	*I(p.Add(a, u(l2))) = W
	Y = *I(p.Add(a, u(l1)))
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, u(l4)))
	ab = m.T0[aa].(func(*base.Module, i, i) i)(m, Y, Z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto c
	}
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = ae
	*I(p.Add(a, u(l1))) = ad
c:
	return
a:
	return
d:
	b = *I(p.Add(a, u(l0)))
	if c != 0 {
		A = *I(p.Add(a, u(l2)))
		*I(p.Add(a, u(l0))) = A
		*I(p.Add(a, u(l2))) = b
		goto b
	}
	B = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = B
	*I(p.Add(a, u(l1))) = b
	C = *I(p.Add(a, u(l2)))
	D = *I(p.Add(a, u(l4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, C, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = H
	*I(p.Add(a, u(l2))) = G
	goto b
}
func Fn46307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, e, f, g, h, j, k, l, c, n, o, q, r, s, t, w i
	var x, y, z, b, A, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad i
	var ae i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, d, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, u(l4)))
	c = m.T0[l].(func(*base.Module, i, i) i)(m, j, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	if c == 0 {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = q
	*I(p.Add(a, u(l2))) = o
	r = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, u(l4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, r, s)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = z
	*I(p.Add(a, u(l1))) = y
b:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	K = *I(p.Add(a, u(l2)))
	L = *I(p.Add(a, u(l4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, J, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto c
	}
	P = *I(p.Add(a, u(l2)))
	Q = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = Q
	*I(p.Add(a, u(l3))) = P
	R = *I(p.Add(a, u(l2)))
	S = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, u(l4)))
	U = m.T0[T].(func(*base.Module, i, i) i)(m, R, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	W = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = X
	*I(p.Add(a, u(l2))) = W
	Y = *I(p.Add(a, u(l1)))
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, u(l4)))
	ab = m.T0[aa].(func(*base.Module, i, i) i)(m, Y, Z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto c
	}
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = ae
	*I(p.Add(a, u(l1))) = ad
c:
	return
a:
	return
d:
	b = *I(p.Add(a, u(l0)))
	if c != 0 {
		A = *I(p.Add(a, u(l2)))
		*I(p.Add(a, u(l0))) = A
		*I(p.Add(a, u(l2))) = b
		goto b
	}
	B = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = B
	*I(p.Add(a, u(l1))) = b
	C = *I(p.Add(a, u(l2)))
	D = *I(p.Add(a, u(l4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, C, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = H
	*I(p.Add(a, u(l2))) = G
	goto b
}
func Fn46309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, e, f, g, h, j, k, l, c, n, o, q, r, s, t, w i
	var x, y, z, b, A, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad i
	var ae i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, d, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, u(l4)))
	c = m.T0[l].(func(*base.Module, i, i) i)(m, j, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	if c == 0 {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = q
	*I(p.Add(a, u(l2))) = o
	r = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, u(l4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, r, s)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = z
	*I(p.Add(a, u(l1))) = y
b:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	K = *I(p.Add(a, u(l2)))
	L = *I(p.Add(a, u(l4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, J, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto c
	}
	P = *I(p.Add(a, u(l2)))
	Q = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = Q
	*I(p.Add(a, u(l3))) = P
	R = *I(p.Add(a, u(l2)))
	S = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, u(l4)))
	U = m.T0[T].(func(*base.Module, i, i) i)(m, R, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	W = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = X
	*I(p.Add(a, u(l2))) = W
	Y = *I(p.Add(a, u(l1)))
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, u(l4)))
	ab = m.T0[aa].(func(*base.Module, i, i) i)(m, Y, Z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto c
	}
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = ae
	*I(p.Add(a, u(l1))) = ad
c:
	return
a:
	return
d:
	b = *I(p.Add(a, u(l0)))
	if c != 0 {
		A = *I(p.Add(a, u(l2)))
		*I(p.Add(a, u(l0))) = A
		*I(p.Add(a, u(l2))) = b
		goto b
	}
	B = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = B
	*I(p.Add(a, u(l1))) = b
	C = *I(p.Add(a, u(l2)))
	D = *I(p.Add(a, u(l4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, C, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = H
	*I(p.Add(a, u(l2))) = G
	goto b
}
func Fn46311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, e, f, g, h, j, k, l, c, n, o, q, r, s, t, w i
	var x, y, z, b, A, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad i
	var ae i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, d, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, u(l4)))
	c = m.T0[l].(func(*base.Module, i, i) i)(m, j, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	if c == 0 {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = q
	*I(p.Add(a, u(l2))) = o
	r = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, u(l4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, r, s)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = z
	*I(p.Add(a, u(l1))) = y
b:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	K = *I(p.Add(a, u(l2)))
	L = *I(p.Add(a, u(l4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, J, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto c
	}
	P = *I(p.Add(a, u(l2)))
	Q = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = Q
	*I(p.Add(a, u(l3))) = P
	R = *I(p.Add(a, u(l2)))
	S = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, u(l4)))
	U = m.T0[T].(func(*base.Module, i, i) i)(m, R, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	W = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = X
	*I(p.Add(a, u(l2))) = W
	Y = *I(p.Add(a, u(l1)))
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, u(l4)))
	ab = m.T0[aa].(func(*base.Module, i, i) i)(m, Y, Z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto c
	}
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = ae
	*I(p.Add(a, u(l1))) = ad
c:
	return
a:
	return
d:
	b = *I(p.Add(a, u(l0)))
	if c != 0 {
		A = *I(p.Add(a, u(l2)))
		*I(p.Add(a, u(l0))) = A
		*I(p.Add(a, u(l2))) = b
		goto b
	}
	B = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = B
	*I(p.Add(a, u(l1))) = b
	C = *I(p.Add(a, u(l2)))
	D = *I(p.Add(a, u(l4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, C, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = H
	*I(p.Add(a, u(l2))) = G
	goto b
}
func Fn46313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, e, f, g, h, j, k, l, c, n, o, q, r, s, t, w i
	var x, y, z, b, A, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad i
	var ae i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, d, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, u(l4)))
	c = m.T0[l].(func(*base.Module, i, i) i)(m, j, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	if c == 0 {
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = q
	*I(p.Add(a, u(l2))) = o
	r = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, u(l4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, r, s)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = z
	*I(p.Add(a, u(l1))) = y
b:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	K = *I(p.Add(a, u(l2)))
	L = *I(p.Add(a, u(l4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, J, K)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto c
	}
	P = *I(p.Add(a, u(l2)))
	Q = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = Q
	*I(p.Add(a, u(l3))) = P
	R = *I(p.Add(a, u(l2)))
	S = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, u(l4)))
	U = m.T0[T].(func(*base.Module, i, i) i)(m, R, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto c
	}
	W = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = X
	*I(p.Add(a, u(l2))) = W
	Y = *I(p.Add(a, u(l1)))
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, u(l4)))
	ab = m.T0[aa].(func(*base.Module, i, i) i)(m, Y, Z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto c
	}
	ad = *I(p.Add(a, u(l0)))
	ae = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = ae
	*I(p.Add(a, u(l1))) = ad
c:
	return
a:
	return
d:
	b = *I(p.Add(a, u(l0)))
	if c != 0 {
		A = *I(p.Add(a, u(l2)))
		*I(p.Add(a, u(l0))) = A
		*I(p.Add(a, u(l2))) = b
		goto b
	}
	B = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = B
	*I(p.Add(a, u(l1))) = b
	C = *I(p.Add(a, u(l2)))
	D = *I(p.Add(a, u(l4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, C, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = H
	*I(p.Add(a, u(l2))) = G
	goto b
}
func Fn46401(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, D, c, E, F, G, H, w, K, L, b, N, O, e, x, P i
	var f, y, Q, g, z, d, A, h, C, l, R, n, o, S, q, r i
	var T, U, V, W, X, Y, Z, s i
	var aa j
	_, _, _ = T, W, Y
	t = 0
	D = m.G0
	c = D - 32
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17821152, 4)))
	F = Fn14662(m, l0, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 256, 4)))
	if w == 0 {
		s = t
		goto b
	}
	K = m.T0[w].(func(*base.Module) i)(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		s = t
		goto b
	}
	b = Fn9626(m, c+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = 0
	x = Fn64572(m, O, 65536, e, e)
	a = m.M
	if x == e {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 2
d:
	P = *I(p.Add(a, u(b)))
	f = 0
	y = Fn64572(m, P, 2, f, f)
	a = m.M
	if y == f {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = 11018
e:
	Q = *I(p.Add(a, u(b)))
	g = 0
	z = Fn64572(m, Q, 128, g, g)
	a = m.M
	if z == g {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = 69
f:
	d = 33
g:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[24]))), 0, 1))))
	if A == 47 {
		goto c
	}
	if A == 92 {
		goto c
	}
	h = -1
	C = d + h
	if C != h {
		d = C
		goto g
	}
	l = h
h:
	R = *I(p.Add(a, u(b)))
	n = 0
	o = Fn64572(m, R, 64, n, n)
	a = m.M
	if o == n {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 32 - l
	*I(p.Add(a, u(o))) = l + 502920
i:
	S = *I(p.Add(a, u(b)))
	q = 0
	r = Fn64572(m, S, 256, q, q)
	a = m.M
	if r == q {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 29
	*I(p.Add(a, u(r))) = 24273
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l1
	T = Fn9627(m, b, 11018, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto k
	}
	Y = Fn9629(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = 1
b:
	m.G0 = c + 32
	return s
a:
	return 0
c:
	l = d
	goto h
k:
	V = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	W = Fn9629(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto a
}
func Fn46967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, c, l, n, d, g, e, o, q, h, r, f, s, t, w, x i
	var y, z, A, C, D, E, F, G, H i
	var K, L j
	_, _, _ = l, y, E
	k = m.G0
	c = k - 80
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	*I(p.Add(a, v(u(c))+56)) = 11027416
	*I(p.Add(a, v(u(c))+60)) = 1
	l = Fn12400(m, c+64, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = 16044116
	*I(p.Add(a, v(u(c))+8)) = l0
	base.MemoryFill(m, c+12, i(0), i(40))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4)))
	e = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(d))+1764)) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(a, v(u(c))+52)) = q
	*I(p.Add(a, v(u(l0))+184)) = c + 8
	*I(p.Add(a, v(u(c))+4)) = e
	*B(p.Add(a, v(u(c))+3)) = b(e)
	*B(p.Add(a, v(u(c))+2)) = b(e)
	h = Fn46968(m, l0, c+56, c+4, c+3, c+2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if h != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	s = i(*B(p.Add(a, v(u(c))+3)))
	if s != 0 {
		goto a
	}
	t = i(*B(p.Add(a, v(u(c))+2)))
	if t&1 != 0 {
		goto a
	}
	if f == 0 {
		goto a
	}
	Fn46969(m, c+8, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
a:
	*I(p.Add(a, v(u(d))+1764)) = g
	E = Fn46843(m, c+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+56)) = 11027416
	G = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < G {
		goto e
	}
	H = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, H)
	a = m.M
e:
	m.G0 = c + 80
	return h
b:
	A = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = 11027416
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < C {
		goto f
	}
	D = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, D)
	a = m.M
f:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
d:
	return 0
c:
	x = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4))) = g
	y = Fn46843(m, c+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto b
}
func Fn47149(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, b, f, l, n, T, g, o, q, h, r, s, t, w, x, U i
	var y, z, c, A, d, B, e, V, C, D, E, F, G, H, W, K i
	var L, N, O, P, k, Q i
	var X, Y, Z, aa, ab, ac, ad, ae, af, R j
	S = m.G0
	b = S - 48
	m.G0 = b
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, u(l1))) = Y
	f = 24
	l = b + f
	n = l1 + f
	T = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = T
	g = 16
	o = b + g
	q = l1 + g
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = Z
	h = 8
	r = b + h
	s = l1 + h
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = aa
	t = l0 + h
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, u(s))) = ab
	w = l0 + g
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, u(q))) = ac
	x = l0 + f
	U = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, u(n))) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = X
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = y
	z = *I(p.Add(a, v(u(l1))+32))
	if z == l1 {
		c = b
	} else {
		c = z
	}
	*I(p.Add(a, v(u(b))+32)) = c
	A = *I(p.Add(a, v(u(l1))+40))
	if A == l1 {
		d = b
	} else {
		d = A
	}
	*I(p.Add(a, v(u(b))+40)) = d
	B = *I(p.Add(a, v(u(l1))+36))
	if B == l1 {
		e = b
	} else {
		e = B
	}
	*I(p.Add(a, v(u(b))+36)) = e
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	*I(p.Add(a, v(u(l1))+44)) = V
	C = *I(p.Add(a, v(u(l0))+32))
	if C == l0 {
		D = l1
	} else {
		D = C
	}
	*I(p.Add(a, v(u(l1))+32)) = D
	E = *I(p.Add(a, v(u(l0))+36))
	if E == l0 {
		F = l1
	} else {
		F = E
	}
	*I(p.Add(a, v(u(l1))+36)) = F
	G = *I(p.Add(a, v(u(l0))+40))
	if G == l0 {
		H = l1
	} else {
		H = G
	}
	*I(p.Add(a, v(u(l1))+40)) = H
	*I(p.Add(a, v(u(l0))+44)) = y
	W = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(x))) = W
	ad = *J(p.Add(a, u(o)))
	*J(p.Add(a, u(w))) = ad
	ae = *J(p.Add(a, u(r)))
	*J(p.Add(a, u(t))) = ae
	af = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(l0))) = af
	if e == b {
		K = l0
	} else {
		K = e
	}
	*I(p.Add(a, v(u(l0))+36)) = K
	if d == b {
		L = l0
	} else {
		L = d
	}
	*I(p.Add(a, v(u(l0))+40)) = L
	if c == b {
		N = l0
	} else {
		N = c
	}
	*I(p.Add(a, v(u(l0))+32)) = N
	O = *I(p.Add(a, v(u(b))+32))
	if O == 0 {
	} else {
		P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 24, 4)))
		if P == 0 {
		} else {
			k = P
			for {
				Q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
				Fn9018(m, k, 32)
				a = m.M
				if Q != 0 {
					k = Q
					continue
				}
				break
				break
			}
		}
	}
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = R
	m.G0 = b + 48
	return
}
func Fn47505(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, d, s, t, J, w, x, h, y, z, A, B, e, K, L i
	var f, j, N, c, O, g, k, l, n, o, P, C, D, Q, R, S i
	var T, U, V, W, E, q, F, G, r i
	H = m.G0
	b = H - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(s) <= u(d) {
		goto c
	}
	t = d + 4
	*I(p.Add(a, v(u(l0))+4)) = t
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = J
	r = t
a:
	*I(p.Add(a, v(u(l0))+4)) = r
	m.G0 = b + 32
	return
c:
	w = *I(p.Add(a, u(l0)))
	x = d - w
	h = x>>2 + 1
	if 1073741824 <= u(h) {
		goto d
	}
	y = l0 + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = y
	z = s - w
	A = z >> 1
	if u(h) < u(A) {
		goto e
	}
	B = h
f:
	if u(z) < 2147483644 {
		goto g
	}
	e = 1073741823
h:
	if e != 0 {
		goto i
	}
	f = 0
j:
	*I(p.Add(a, v(u(b))+12)) = f
	j = f + x
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = N
	*I(p.Add(a, v(u(b))+24)) = f + e<<2
	*I(p.Add(a, v(u(b))+16)) = j
	*I(p.Add(a, v(u(b))+20)) = j + 4
	c = b + 12
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	g = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = O + (g - k)
	if g == k {
		goto k
	}
	n = g
	o = l
l:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = P
	C = 4
	D = n + C
	if D != k {
		n = D
		o = o + C
		goto l
	}
k:
	*I(p.Add(a, v(u(c))+4)) = l
	*I(p.Add(a, v(u(l0))+4)) = g
	Q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = l
	*I(p.Add(a, v(u(c))+4)) = Q
	R = *I(p.Add(a, v(u(l0))+4))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = S
	*I(p.Add(a, v(u(c))+8)) = R
	T = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = U
	*I(p.Add(a, v(u(c))+12)) = T
	V = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(c))) = V
	E = *I(p.Add(a, v(u(b))+16))
	q = *I(p.Add(a, v(u(b))+20))
	if E == q {
		goto m
	}
	*I(p.Add(a, v(u(b))+20)) = q + (E-q+3)&-4
m:
	F = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, v(u(b))+12))
	if G == 0 {
		r = F
		goto a
	}
	Fn9058(m, G)
	a = m.M
	r = F
	goto a
d:
	Fn47770(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	K = Fn47768(m, y, e, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	f = K
	goto j
e:
	B = A
	goto f
g:
	e = B
	goto h
b:
	return
}
func Fn47540(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, d, s, t, J, w, x, h, y, z, A, B, e, K, L i
	var f, j, N, c, O, g, k, l, n, o, P, C, D, Q, R, S i
	var T, U, V, W, E, q, F, G, r i
	H = m.G0
	b = H - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(s) <= u(d) {
		goto c
	}
	t = d + 4
	*I(p.Add(a, v(u(l0))+4)) = t
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = J
	r = t
a:
	*I(p.Add(a, v(u(l0))+4)) = r
	m.G0 = b + 32
	return
c:
	w = *I(p.Add(a, u(l0)))
	x = d - w
	h = x>>2 + 1
	if 1073741824 <= u(h) {
		goto d
	}
	y = l0 + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = y
	z = s - w
	A = z >> 1
	if u(h) < u(A) {
		goto e
	}
	B = h
f:
	if u(z) < 2147483644 {
		goto g
	}
	e = 1073741823
h:
	if e != 0 {
		goto i
	}
	f = 0
j:
	*I(p.Add(a, v(u(b))+12)) = f
	j = f + x
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = N
	*I(p.Add(a, v(u(b))+24)) = f + e<<2
	*I(p.Add(a, v(u(b))+16)) = j
	*I(p.Add(a, v(u(b))+20)) = j + 4
	c = b + 12
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	g = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = O + (g - k)
	if g == k {
		goto k
	}
	n = g
	o = l
l:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = P
	C = 4
	D = n + C
	if D != k {
		n = D
		o = o + C
		goto l
	}
k:
	*I(p.Add(a, v(u(c))+4)) = l
	*I(p.Add(a, v(u(l0))+4)) = g
	Q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = l
	*I(p.Add(a, v(u(c))+4)) = Q
	R = *I(p.Add(a, v(u(l0))+4))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = S
	*I(p.Add(a, v(u(c))+8)) = R
	T = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = U
	*I(p.Add(a, v(u(c))+12)) = T
	V = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(c))) = V
	E = *I(p.Add(a, v(u(b))+16))
	q = *I(p.Add(a, v(u(b))+20))
	if E == q {
		goto m
	}
	*I(p.Add(a, v(u(b))+20)) = q + (E-q+3)&-4
m:
	F = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, v(u(b))+12))
	if G == 0 {
		r = F
		goto a
	}
	Fn9058(m, G)
	a = m.M
	r = F
	goto a
d:
	Fn47781(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	K = Fn47779(m, y, e, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	f = K
	goto j
e:
	B = A
	goto f
g:
	e = B
	goto h
b:
	return
}
func Fn47567(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, d, s, t, J, w, x, h, y, z, A, B, e, K, L i
	var f, j, N, c, O, g, k, l, n, o, P, C, D, Q, R, S i
	var T, U, V, W, E, q, F, G, r i
	H = m.G0
	b = H - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(s) <= u(d) {
		goto c
	}
	t = d + 4
	*I(p.Add(a, v(u(l0))+4)) = t
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = J
	r = t
a:
	*I(p.Add(a, v(u(l0))+4)) = r
	m.G0 = b + 32
	return
c:
	w = *I(p.Add(a, u(l0)))
	x = d - w
	h = x>>2 + 1
	if 1073741824 <= u(h) {
		goto d
	}
	y = l0 + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = y
	z = s - w
	A = z >> 1
	if u(h) < u(A) {
		goto e
	}
	B = h
f:
	if u(z) < 2147483644 {
		goto g
	}
	e = 1073741823
h:
	if e != 0 {
		goto i
	}
	f = 0
j:
	*I(p.Add(a, v(u(b))+12)) = f
	j = f + x
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = N
	*I(p.Add(a, v(u(b))+24)) = f + e<<2
	*I(p.Add(a, v(u(b))+16)) = j
	*I(p.Add(a, v(u(b))+20)) = j + 4
	c = b + 12
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	g = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = O + (g - k)
	if g == k {
		goto k
	}
	n = g
	o = l
l:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = P
	C = 4
	D = n + C
	if D != k {
		n = D
		o = o + C
		goto l
	}
k:
	*I(p.Add(a, v(u(c))+4)) = l
	*I(p.Add(a, v(u(l0))+4)) = g
	Q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = l
	*I(p.Add(a, v(u(c))+4)) = Q
	R = *I(p.Add(a, v(u(l0))+4))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = S
	*I(p.Add(a, v(u(c))+8)) = R
	T = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = U
	*I(p.Add(a, v(u(c))+12)) = T
	V = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(c))) = V
	E = *I(p.Add(a, v(u(b))+16))
	q = *I(p.Add(a, v(u(b))+20))
	if E == q {
		goto m
	}
	*I(p.Add(a, v(u(b))+20)) = q + (E-q+3)&-4
m:
	F = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, v(u(b))+12))
	if G == 0 {
		r = F
		goto a
	}
	Fn9058(m, G)
	a = m.M
	r = F
	goto a
d:
	Fn47789(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	K = Fn47787(m, y, e, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	f = K
	goto j
e:
	B = A
	goto f
g:
	e = B
	goto h
b:
	return
}
func Fn47591(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, d, s, t, J, w, x, h, y, z, A, B, e, K, L i
	var f, j, N, c, O, g, k, l, n, o, P, C, D, Q, R, S i
	var T, U, V, W, E, q, F, G, r i
	H = m.G0
	b = H - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(s) <= u(d) {
		goto c
	}
	t = d + 4
	*I(p.Add(a, v(u(l0))+4)) = t
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = J
	r = t
a:
	*I(p.Add(a, v(u(l0))+4)) = r
	m.G0 = b + 32
	return
c:
	w = *I(p.Add(a, u(l0)))
	x = d - w
	h = x>>2 + 1
	if 1073741824 <= u(h) {
		goto d
	}
	y = l0 + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = y
	z = s - w
	A = z >> 1
	if u(h) < u(A) {
		goto e
	}
	B = h
f:
	if u(z) < 2147483644 {
		goto g
	}
	e = 1073741823
h:
	if e != 0 {
		goto i
	}
	f = 0
j:
	*I(p.Add(a, v(u(b))+12)) = f
	j = f + x
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = N
	*I(p.Add(a, v(u(b))+24)) = f + e<<2
	*I(p.Add(a, v(u(b))+16)) = j
	*I(p.Add(a, v(u(b))+20)) = j + 4
	c = b + 12
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	g = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = O + (g - k)
	if g == k {
		goto k
	}
	n = g
	o = l
l:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = P
	C = 4
	D = n + C
	if D != k {
		n = D
		o = o + C
		goto l
	}
k:
	*I(p.Add(a, v(u(c))+4)) = l
	*I(p.Add(a, v(u(l0))+4)) = g
	Q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = l
	*I(p.Add(a, v(u(c))+4)) = Q
	R = *I(p.Add(a, v(u(l0))+4))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = S
	*I(p.Add(a, v(u(c))+8)) = R
	T = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = U
	*I(p.Add(a, v(u(c))+12)) = T
	V = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(c))) = V
	E = *I(p.Add(a, v(u(b))+16))
	q = *I(p.Add(a, v(u(b))+20))
	if E == q {
		goto m
	}
	*I(p.Add(a, v(u(b))+20)) = q + (E-q+3)&-4
m:
	F = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, v(u(b))+12))
	if G == 0 {
		r = F
		goto a
	}
	Fn9058(m, G)
	a = m.M
	r = F
	goto a
d:
	Fn47792(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	K = Fn47790(m, y, e, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	f = K
	goto j
e:
	B = A
	goto f
g:
	e = B
	goto h
b:
	return
}
func Fn47618(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, d, s, t, J, w, x, h, y, z, A, B, e, K, L i
	var f, j, N, c, O, g, k, l, n, o, P, C, D, Q, R, S i
	var T, U, V, W, E, q, F, G, r i
	H = m.G0
	b = H - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(s) <= u(d) {
		goto c
	}
	t = d + 4
	*I(p.Add(a, v(u(l0))+4)) = t
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = J
	r = t
a:
	*I(p.Add(a, v(u(l0))+4)) = r
	m.G0 = b + 32
	return
c:
	w = *I(p.Add(a, u(l0)))
	x = d - w
	h = x>>2 + 1
	if 1073741824 <= u(h) {
		goto d
	}
	y = l0 + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = y
	z = s - w
	A = z >> 1
	if u(h) < u(A) {
		goto e
	}
	B = h
f:
	if u(z) < 2147483644 {
		goto g
	}
	e = 1073741823
h:
	if e != 0 {
		goto i
	}
	f = 0
j:
	*I(p.Add(a, v(u(b))+12)) = f
	j = f + x
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = N
	*I(p.Add(a, v(u(b))+24)) = f + e<<2
	*I(p.Add(a, v(u(b))+16)) = j
	*I(p.Add(a, v(u(b))+20)) = j + 4
	c = b + 12
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	g = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = O + (g - k)
	if g == k {
		goto k
	}
	n = g
	o = l
l:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = P
	C = 4
	D = n + C
	if D != k {
		n = D
		o = o + C
		goto l
	}
k:
	*I(p.Add(a, v(u(c))+4)) = l
	*I(p.Add(a, v(u(l0))+4)) = g
	Q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = l
	*I(p.Add(a, v(u(c))+4)) = Q
	R = *I(p.Add(a, v(u(l0))+4))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = S
	*I(p.Add(a, v(u(c))+8)) = R
	T = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = U
	*I(p.Add(a, v(u(c))+12)) = T
	V = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(c))) = V
	E = *I(p.Add(a, v(u(b))+16))
	q = *I(p.Add(a, v(u(b))+20))
	if E == q {
		goto m
	}
	*I(p.Add(a, v(u(b))+20)) = q + (E-q+3)&-4
m:
	F = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, v(u(b))+12))
	if G == 0 {
		r = F
		goto a
	}
	Fn9058(m, G)
	a = m.M
	r = F
	goto a
d:
	Fn47795(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	K = Fn47793(m, y, e, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	f = K
	goto j
e:
	B = A
	goto f
g:
	e = B
	goto h
b:
	return
}
func Fn47645(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, d, s, t, J, w, x, h, y, z, A, B, e, K, L i
	var f, j, N, c, O, g, k, l, n, o, P, C, D, Q, R, S i
	var T, U, V, W, E, q, F, G, r i
	H = m.G0
	b = H - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(s) <= u(d) {
		goto c
	}
	t = d + 4
	*I(p.Add(a, v(u(l0))+4)) = t
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = J
	r = t
a:
	*I(p.Add(a, v(u(l0))+4)) = r
	m.G0 = b + 32
	return
c:
	w = *I(p.Add(a, u(l0)))
	x = d - w
	h = x>>2 + 1
	if 1073741824 <= u(h) {
		goto d
	}
	y = l0 + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = y
	z = s - w
	A = z >> 1
	if u(h) < u(A) {
		goto e
	}
	B = h
f:
	if u(z) < 2147483644 {
		goto g
	}
	e = 1073741823
h:
	if e != 0 {
		goto i
	}
	f = 0
j:
	*I(p.Add(a, v(u(b))+12)) = f
	j = f + x
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = N
	*I(p.Add(a, v(u(b))+24)) = f + e<<2
	*I(p.Add(a, v(u(b))+16)) = j
	*I(p.Add(a, v(u(b))+20)) = j + 4
	c = b + 12
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	g = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = O + (g - k)
	if g == k {
		goto k
	}
	n = g
	o = l
l:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = P
	C = 4
	D = n + C
	if D != k {
		n = D
		o = o + C
		goto l
	}
k:
	*I(p.Add(a, v(u(c))+4)) = l
	*I(p.Add(a, v(u(l0))+4)) = g
	Q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = l
	*I(p.Add(a, v(u(c))+4)) = Q
	R = *I(p.Add(a, v(u(l0))+4))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = S
	*I(p.Add(a, v(u(c))+8)) = R
	T = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = U
	*I(p.Add(a, v(u(c))+12)) = T
	V = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(c))) = V
	E = *I(p.Add(a, v(u(b))+16))
	q = *I(p.Add(a, v(u(b))+20))
	if E == q {
		goto m
	}
	*I(p.Add(a, v(u(b))+20)) = q + (E-q+3)&-4
m:
	F = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, v(u(b))+12))
	if G == 0 {
		r = F
		goto a
	}
	Fn9058(m, G)
	a = m.M
	r = F
	goto a
d:
	Fn47798(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	K = Fn47796(m, y, e, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	f = K
	goto j
e:
	B = A
	goto f
g:
	e = B
	goto h
b:
	return
}
func Fn47675(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, d, s, t, J, w, x, h, y, z, A, B, e, K, L i
	var f, j, N, c, O, g, k, l, n, o, P, C, D, Q, R, S i
	var T, U, V, W, E, q, F, G, r i
	H = m.G0
	b = H - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(s) <= u(d) {
		goto c
	}
	t = d + 4
	*I(p.Add(a, v(u(l0))+4)) = t
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = J
	r = t
a:
	*I(p.Add(a, v(u(l0))+4)) = r
	m.G0 = b + 32
	return
c:
	w = *I(p.Add(a, u(l0)))
	x = d - w
	h = x>>2 + 1
	if 1073741824 <= u(h) {
		goto d
	}
	y = l0 + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = y
	z = s - w
	A = z >> 1
	if u(h) < u(A) {
		goto e
	}
	B = h
f:
	if u(z) < 2147483644 {
		goto g
	}
	e = 1073741823
h:
	if e != 0 {
		goto i
	}
	f = 0
j:
	*I(p.Add(a, v(u(b))+12)) = f
	j = f + x
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = N
	*I(p.Add(a, v(u(b))+24)) = f + e<<2
	*I(p.Add(a, v(u(b))+16)) = j
	*I(p.Add(a, v(u(b))+20)) = j + 4
	c = b + 12
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	g = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = O + (g - k)
	if g == k {
		goto k
	}
	n = g
	o = l
l:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = P
	C = 4
	D = n + C
	if D != k {
		n = D
		o = o + C
		goto l
	}
k:
	*I(p.Add(a, v(u(c))+4)) = l
	*I(p.Add(a, v(u(l0))+4)) = g
	Q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = l
	*I(p.Add(a, v(u(c))+4)) = Q
	R = *I(p.Add(a, v(u(l0))+4))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = S
	*I(p.Add(a, v(u(c))+8)) = R
	T = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = U
	*I(p.Add(a, v(u(c))+12)) = T
	V = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(c))) = V
	E = *I(p.Add(a, v(u(b))+16))
	q = *I(p.Add(a, v(u(b))+20))
	if E == q {
		goto m
	}
	*I(p.Add(a, v(u(b))+20)) = q + (E-q+3)&-4
m:
	F = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, v(u(b))+12))
	if G == 0 {
		r = F
		goto a
	}
	Fn9058(m, G)
	a = m.M
	r = F
	goto a
d:
	Fn47806(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	K = Fn47804(m, y, e, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	f = K
	goto j
e:
	B = A
	goto f
g:
	e = B
	goto h
b:
	return
}
func Fn47702(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, d, s, t, J, w, x, h, y, z, A, B, e, K, L i
	var f, j, N, c, O, g, k, l, n, o, P, C, D, Q, R, S i
	var T, U, V, W, E, q, F, G, r i
	H = m.G0
	b = H - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(s) <= u(d) {
		goto c
	}
	t = d + 4
	*I(p.Add(a, v(u(l0))+4)) = t
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = J
	r = t
a:
	*I(p.Add(a, v(u(l0))+4)) = r
	m.G0 = b + 32
	return
c:
	w = *I(p.Add(a, u(l0)))
	x = d - w
	h = x>>2 + 1
	if 1073741824 <= u(h) {
		goto d
	}
	y = l0 + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = y
	z = s - w
	A = z >> 1
	if u(h) < u(A) {
		goto e
	}
	B = h
f:
	if u(z) < 2147483644 {
		goto g
	}
	e = 1073741823
h:
	if e != 0 {
		goto i
	}
	f = 0
j:
	*I(p.Add(a, v(u(b))+12)) = f
	j = f + x
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = N
	*I(p.Add(a, v(u(b))+24)) = f + e<<2
	*I(p.Add(a, v(u(b))+16)) = j
	*I(p.Add(a, v(u(b))+20)) = j + 4
	c = b + 12
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	g = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = O + (g - k)
	if g == k {
		goto k
	}
	n = g
	o = l
l:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = P
	C = 4
	D = n + C
	if D != k {
		n = D
		o = o + C
		goto l
	}
k:
	*I(p.Add(a, v(u(c))+4)) = l
	*I(p.Add(a, v(u(l0))+4)) = g
	Q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = l
	*I(p.Add(a, v(u(c))+4)) = Q
	R = *I(p.Add(a, v(u(l0))+4))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = S
	*I(p.Add(a, v(u(c))+8)) = R
	T = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = U
	*I(p.Add(a, v(u(c))+12)) = T
	V = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(c))) = V
	E = *I(p.Add(a, v(u(b))+16))
	q = *I(p.Add(a, v(u(b))+20))
	if E == q {
		goto m
	}
	*I(p.Add(a, v(u(b))+20)) = q + (E-q+3)&-4
m:
	F = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, v(u(b))+12))
	if G == 0 {
		r = F
		goto a
	}
	Fn9058(m, G)
	a = m.M
	r = F
	goto a
d:
	Fn47809(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	K = Fn47807(m, y, e, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	f = K
	goto j
e:
	B = A
	goto f
g:
	e = B
	goto h
b:
	return
}
func Fn47728(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, d, s, t, J, w, x, h, y, z, A, B, e, K, L i
	var f, j, N, c, O, g, k, l, n, o, P, C, D, Q, R, S i
	var T, U, V, W, E, q, F, G, r i
	H = m.G0
	b = H - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(s) <= u(d) {
		goto c
	}
	t = d + 4
	*I(p.Add(a, v(u(l0))+4)) = t
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = J
	r = t
a:
	*I(p.Add(a, v(u(l0))+4)) = r
	m.G0 = b + 32
	return
c:
	w = *I(p.Add(a, u(l0)))
	x = d - w
	h = x>>2 + 1
	if 1073741824 <= u(h) {
		goto d
	}
	y = l0 + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = y
	z = s - w
	A = z >> 1
	if u(h) < u(A) {
		goto e
	}
	B = h
f:
	if u(z) < 2147483644 {
		goto g
	}
	e = 1073741823
h:
	if e != 0 {
		goto i
	}
	f = 0
j:
	*I(p.Add(a, v(u(b))+12)) = f
	j = f + x
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = N
	*I(p.Add(a, v(u(b))+24)) = f + e<<2
	*I(p.Add(a, v(u(b))+16)) = j
	*I(p.Add(a, v(u(b))+20)) = j + 4
	c = b + 12
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	g = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = O + (g - k)
	if g == k {
		goto k
	}
	n = g
	o = l
l:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = P
	C = 4
	D = n + C
	if D != k {
		n = D
		o = o + C
		goto l
	}
k:
	*I(p.Add(a, v(u(c))+4)) = l
	*I(p.Add(a, v(u(l0))+4)) = g
	Q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = l
	*I(p.Add(a, v(u(c))+4)) = Q
	R = *I(p.Add(a, v(u(l0))+4))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = S
	*I(p.Add(a, v(u(c))+8)) = R
	T = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = U
	*I(p.Add(a, v(u(c))+12)) = T
	V = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(c))) = V
	E = *I(p.Add(a, v(u(b))+16))
	q = *I(p.Add(a, v(u(b))+20))
	if E == q {
		goto m
	}
	*I(p.Add(a, v(u(b))+20)) = q + (E-q+3)&-4
m:
	F = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, v(u(b))+12))
	if G == 0 {
		r = F
		goto a
	}
	Fn9058(m, G)
	a = m.M
	r = F
	goto a
d:
	Fn47812(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	K = Fn47810(m, y, e, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	f = K
	goto j
e:
	B = A
	goto f
g:
	e = B
	goto h
b:
	return
}
func Fn47756(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, d, s, t, J, w, x, h, y, z, A, B, e, K, L i
	var f, j, N, c, O, g, k, l, n, o, P, C, D, Q, R, S i
	var T, U, V, W, E, q, F, G, r i
	H = m.G0
	b = H - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(s) <= u(d) {
		goto c
	}
	t = d + 4
	*I(p.Add(a, v(u(l0))+4)) = t
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = J
	r = t
a:
	*I(p.Add(a, v(u(l0))+4)) = r
	m.G0 = b + 32
	return
c:
	w = *I(p.Add(a, u(l0)))
	x = d - w
	h = x>>2 + 1
	if 1073741824 <= u(h) {
		goto d
	}
	y = l0 + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = y
	z = s - w
	A = z >> 1
	if u(h) < u(A) {
		goto e
	}
	B = h
f:
	if u(z) < 2147483644 {
		goto g
	}
	e = 1073741823
h:
	if e != 0 {
		goto i
	}
	f = 0
j:
	*I(p.Add(a, v(u(b))+12)) = f
	j = f + x
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = N
	*I(p.Add(a, v(u(b))+24)) = f + e<<2
	*I(p.Add(a, v(u(b))+16)) = j
	*I(p.Add(a, v(u(b))+20)) = j + 4
	c = b + 12
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	g = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = O + (g - k)
	if g == k {
		goto k
	}
	n = g
	o = l
l:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = P
	C = 4
	D = n + C
	if D != k {
		n = D
		o = o + C
		goto l
	}
k:
	*I(p.Add(a, v(u(c))+4)) = l
	*I(p.Add(a, v(u(l0))+4)) = g
	Q = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = l
	*I(p.Add(a, v(u(c))+4)) = Q
	R = *I(p.Add(a, v(u(l0))+4))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = S
	*I(p.Add(a, v(u(c))+8)) = R
	T = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = U
	*I(p.Add(a, v(u(c))+12)) = T
	V = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(c))) = V
	E = *I(p.Add(a, v(u(b))+16))
	q = *I(p.Add(a, v(u(b))+20))
	if E == q {
		goto m
	}
	*I(p.Add(a, v(u(b))+20)) = q + (E-q+3)&-4
m:
	F = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, v(u(b))+12))
	if G == 0 {
		r = F
		goto a
	}
	Fn9058(m, G)
	a = m.M
	r = F
	goto a
d:
	Fn47815(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	K = Fn47813(m, y, e, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	f = K
	goto j
e:
	B = A
	goto f
g:
	e = B
	goto h
b:
	return
}
func Fn47861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, t, w, x, y, z, f, A, B, g, C, D, E i
	var F, G, c, H, J, h, l, K, L, N, O, n, P, Q, o, R i
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, d, ag i
	var ah, e i
	var ai j
	_, _ = ae, ag
	q = 0
	r = m.G0
	b = r - 256
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA32(m, 0, 18385924, 18385928)))
	if 3 < s {
		goto g
	}
	t = Fn47844(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn47862(m, t, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = q
c:
	m.G0 = b + 256
	return e
g:
	y = *I(p.Add(a, base.MemoryEA32(m, u(l1), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA32(m, u(y+-48), 0, 4)))
	f = l1 + z
	A = *I(p.Add(a, base.MemoryEA32(m, u(f), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA32(m, u(A), 28, 32)))
	g = m.T0[B].(func(*base.Module, i) i)(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA32(m, u(g), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA32(m, u(D), 16, 20)))
	F = m.T0[E].(func(*base.Module, i) i)(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		e = 1
		goto c
	}
	c = Fn47148(m, b+8, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn51272(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA32(m, u(b), 0, 4))) = 11027012
	h = 0
	*I(p.Add(a, base.MemoryEA32(m, u(b), 4, 8))) = h
	l = *I(p.Add(a, base.MemoryEA32(m, u(l0), 6944, 6948)))
	if l == h {
		goto h
	}
	*I(p.Add(a, v(u(b))+4)) = l
h:
	*I(p.Add(a, v(u(l0))+v(k[25]))) = b
	K = Fn47146(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K != 0 {
		goto i
	}
	N = *I(p.Add(a, u(l1)))
	O = *I(p.Add(a, base.MemoryEA32(m, u(N+-48), 0, 4)))
	n = l1 + O
	P = *I(p.Add(a, base.MemoryEA32(m, u(n), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA32(m, u(P), 28, 32)))
	o = m.T0[Q].(func(*base.Module, i) i)(m, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA32(m, u(o), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA32(m, u(S), 20, 24)))
	U = m.T0[T].(func(*base.Module, i, i) i)(m, o, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U == 0 {
		goto j
	}
i:
	W = *I(p.Add(a, v(u(l0))+v(k[25])))
	X = *I(p.Add(a, base.MemoryEA32(m, u(W), 4, 8)))
	*I(p.Add(a, v(u(l0))+v(k[25]))) = X
	d = 1
d:
	ag = Fn47150(m, c)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		e = d
		goto c
	}
a:
	return 0
e:
	d = 0
	goto d
f:
	if ab != 0 {
		d = 1
		goto d
	}
	goto e
b:
	ad = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ae = Fn47150(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto a
j:
	Y = *I(p.Add(a, v(u(l0))+v(k[25])))
	Z = *I(p.Add(a, base.MemoryEA32(m, u(Y), 4, 8)))
	*I(p.Add(a, v(u(l0))+v(k[25]))) = Z
	aa = *I(p.Add(a, k[26]))
	if aa < 5 {
		goto e
	}
	ab = Fn46699(m, l0, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn47916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, s, t, w, x, y, z, f, A, B, g, C, D, E i
	var F, G, c, H, J, h, l, K, L, N, O, n, P, Q, o, R i
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, d, ag i
	var ah, e i
	var ai j
	_, _ = ae, ag
	q = 0
	r = m.G0
	b = r - 256
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if 3 < s {
		goto g
	}
	t = Fn47844(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn47917(m, t, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = q
c:
	m.G0 = b + 256
	return e
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+-48)), 0, 4)))
	f = l1 + z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	g = m.T0[B].(func(*base.Module, i) i)(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		e = 1
		goto c
	}
	c = Fn47148(m, b+8, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn51562(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11027012
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = h
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6944, 4)))
	if l == h {
		goto h
	}
	*I(p.Add(a, v(u(b))+4)) = l
h:
	*I(p.Add(a, v(u(l0))+v(k[25]))) = b
	K = Fn47146(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K != 0 {
		goto i
	}
	N = *I(p.Add(a, u(l1)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+-48)), 0, 4)))
	n = l1 + O
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 28, 4)))
	o = m.T0[Q].(func(*base.Module, i) i)(m, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 20, 4)))
	U = m.T0[T].(func(*base.Module, i, i) i)(m, o, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U == 0 {
		goto j
	}
i:
	W = *I(p.Add(a, v(u(l0))+v(k[25])))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	*I(p.Add(a, v(u(l0))+v(k[25]))) = X
	d = 1
d:
	ag = Fn47150(m, c)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		e = d
		goto c
	}
a:
	return 0
e:
	d = 0
	goto d
f:
	if ab != 0 {
		d = 1
		goto d
	}
	goto e
b:
	ad = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ae = Fn47150(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto a
j:
	Y = *I(p.Add(a, v(u(l0))+v(k[25])))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	*I(p.Add(a, v(u(l0))+v(k[25]))) = Z
	aa = *I(p.Add(a, k[26]))
	if aa < 5 {
		goto e
	}
	ab = Fn46701(m, l0, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn49477(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, q, r, s, t, w, x, y, z, A, B, C, D, E i
	var F, e, f, c, g, G, H, K, h, d, L, k, l, N, O, P i
	var Q, R, S i
	var T, V, W j
	_, _, _, _, _, _ = o, C, E, L, O, R
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn46689(m, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn48764(m, l2, l0+16, 406314, 4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	T = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = T
	Fn48766(m, l2, b+8, 263498, 12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	V = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))))
	*J(p.Add(a, v(u(b))+8)) = V
	Fn48766(m, l2, b+8, 407144, 11)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	W = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))))
	*J(p.Add(a, v(u(b))+8)) = W
	Fn48766(m, l2, b+8, 407129, 11)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn48764(m, l2, l0+48, 399502, 22)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn48764(m, l2, l0+60, 404175, 29)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn48764(m, l2, l0+72, 404823, 28)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn48764(m, l2, l0+84, 404539, 21)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn46690(m, l2, 5)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn46691(m, l2, 110997, 8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn48769(m, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if e == f {
		goto b
	}
	c = e
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 44, 4)))
	m.T0[H].(func(*base.Module, i, i, i))(m, g+4, l1, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = c + 4
	d = *I(p.Add(a, v(u(l0))+104))
	L = base.B2i32(c == d)
	if c == d {
		goto d
	}
	k = h
e:
	if c == d {
		goto f
	}
	l = h
g:
	if l != f {
		c = k
		goto c
	}
b:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, v(u(l2))+16)) = N + -8
	O = Fn48770(m, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(l2))+16))
	*I(p.Add(a, v(u(l2))+16)) = Q + -8
	R = Fn48911(m, l2)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
d:
	k = c
	goto e
f:
	l = d
	goto g
}
func Fn51939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, N, s, t, O, P, w, x, Q, R, T, U, V, f, W i
	var X, Y, k, y, l, Z, c, aa, z, g, ab, A, d, ac, e, n i
	var o, q, r, C, D, E, F, G, h, ad, ae, H, af, ag, K i
	var ah j
	_, _ = aa, ab
	L = m.G0
	b = L - 32
	m.G0 = b
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if N != 1 {
		goto c
	}
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, v(u(l0))+4))
	Fn41861(m, b+16, s, t, t-s)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if P != 1 {
		goto e
	}
	w = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, v(u(l1))+4))
	Fn41861(m, b, w, x, x-w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto f
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	X = *I(p.Add(a, u(b)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	k = Y
	y = W
	l = X
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	aa = base.B2i32(c < 0)
	if c < 0 {
		goto h
	}
	z = b + 16
i:
	g = base.I32_extend8_s(k)
	ab = base.B2i32(g < 0)
	if g < 0 {
		goto j
	}
	A = b
k:
	if g < 0 {
		goto l
	}
	d = k & 255
m:
	ac = *I(p.Add(a, v(u(b))+20))
	if c < 0 {
		goto n
	}
	e = c
o:
	if u(d) < u(e) {
		goto p
	}
	n = e
q:
	o = 0
	if n == o {
		h = o
		goto b
	}
	q = z
	r = A
	C = n
r:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if D != E {
		goto s
	}
	F = 1
	G = C + -1
	if G != 0 {
		q = q + F
		r = r + F
		C = G
		goto r
	}
	h = o
b:
	if -1 < g {
		H = c
		goto t
	}
	ad = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, l, ad&2147483647)
	a = m.M
	ae = i(*B(p.Add(a, v(u(b))+27)))
	H = ae
t:
	if -1 < base.I32_extend8_s(H) {
		goto u
	}
	af = *I(p.Add(a, v(u(b))+16))
	ag = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, af, ag&2147483647)
	a = m.M
u:
	m.G0 = b + 32
	if h != 0 {
		goto v
	}
	K = base.B2i32(u(d) < u(e)) - base.B2i32(u(e) < u(d))
w:
	return K
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	goto d
a:
	return 0
e:
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	k = f
	y = f
	l = f
	goto g
f:
	R = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < T {
		goto x
	}
	U = *I(p.Add(a, v(u(b))+16))
	V = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, U, V&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto a
h:
	z = Z
	goto i
j:
	A = l
	goto k
l:
	d = y
	goto m
n:
	e = ac
	goto o
p:
	n = d
	goto q
s:
	h = D - E
	goto b
v:
	K = h
	goto w
}
func Fn52321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, E, g, F, G, b, H, h, J, j, K, L, f, k, l, N i
	var o, O, P, q, Q, R, S, n, c, r, s, T, U, V, t, W i
	var w, x, y, X, z, Y, A, B, Z, C, D, d i
	e = 0
	if l1 == e {
		d = e
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, v(u(l0))+4))
	if u(E-g) < 16 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = g + 16
	b = g
d:
	if b == 0 {
		d = e
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+8))
	h = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	j = (J<<3 + 15) & -8
	if u(H-h) < u(j) {
		goto e
	}
	*I(p.Add(a, v(u(l0))+4)) = h + j
	f = h
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = f
	if f == 0 {
		d = e
		goto a
	}
	k = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(b))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f + k<<2 + 4
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if l == 0 {
		goto g
	}
	N = Fn9478(m, l)
	a = m.M
	o = Fn52155(m, l0, l, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = o
	if o == 0 {
		d = e
		goto a
	}
	P = *I(p.Add(a, u(l1)))
	q = P
h:
	if q != 0 {
		goto i
	}
	Q = *I(p.Add(a, v(u(b))+12))
	R = *I(p.Add(a, v(u(b))+8))
	A = Q
	B = R
j:
	Z = *I(p.Add(a, u(b)))
	C = Z << 2
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(B+C)), 0, 4))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(A+C)), 0, 4))) = D
	d = b
a:
	return d
c:
	F = Fn52150(m, l0, 16)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		b = F
		goto d
	}
b:
	return 0
e:
	K = Fn52150(m, l0, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	f = K
	goto f
g:
	*I(p.Add(a, v(u(b))+4)) = 0
	q = k
	goto h
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	n = 0
	c = n
	r = S
	s = n
k:
	T = *I(p.Add(a, v(u(l1))+8))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+c)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r+c)), 0, 4)))
	t = Fn52155(m, l0, U, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	w = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+c)), 0, 4))) = t
	if t == 0 {
		d = n
		goto a
	}
	x = *I(p.Add(a, v(u(b))+12))
	y = *I(p.Add(a, v(u(l1))+12))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(y+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x+c)), 0, 4))) = X
	z = s + 1
	Y = *I(p.Add(a, u(l1)))
	if u(z) < u(Y) {
		c = c + 4
		r = y
		s = z
		goto k
	}
	A = x
	B = w
	goto j
}
func Fn52863(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, r, s, c, t, w, d, x, y, z i
	var A, B, C, D, E, F, e, G, H, J, K, L, N, O, P, f i
	var Q, R, S, T, U, g, V, b i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = h << 4 & 512
	j = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 172, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 247 {
		goto f
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 172, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 248 {
		goto g
	}
f:
	*I(p.Add(a, u(l0))) = 512
c:
	return 6
g:
	c = 3
	t = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 168, 4)))
	d = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	switch d {
	case 0:
		goto h
	case 1, 2, 3, 8, 9, 10, 13, 14:
		goto c
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7, 11, 12, 17, 18, 19:
		goto l
	case 15:
		goto d
	case 16:
		goto e
	default:
	}
	switch d + -244 {
	case 0:
		goto c
	case 1, 5, 6, 7, 8:
		goto m
	case 2:
		b = c
		goto b
	default:
	case 9:
		goto d
	case 10:
		goto e
	case 11:
		goto n
	}
	Fn58989(m, 0, 518332, 8249)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	return b
l:
	R = *I(p.Add(a, u(l1)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 172, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = T + -7
	if 6 <= u(g) {
		b = c
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g<<2)), 11150448, 4)))
	b = V
	goto b
k:
	return 0
m:
	return 5
n:
	return 14
h:
	return 11
j:
	return 10
i:
	return 9
e:
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 152, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		b = c
		goto b
	}
	L = *I(p.Add(a, u(l1)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 308, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 15078284 {
		goto o
	}
	f = 13
p:
	return f
d:
	y = *I(p.Add(a, u(l1)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 152, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		b = 4
		goto b
	}
	C = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 308, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 15078284 {
		goto q
	}
	e = 12
r:
	return e
q:
	e = 1
	goto r
o:
	f = 2
	goto p
}
func Fn52987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, k, f, c, l, n, o, q, r, s, t, w, x, y i
	var z, A, B, C, D, E, F, G, d, H, J, K, L, N, O, P i
	var Q, R, T, U, e, V, W, X, Y, Z, aa, ab i
	var ac, ad j
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h+-48)), 0, 4)))
	f = l0 + k
	c = Fn11138(m, b+4, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	m.T0[o].(func(*base.Module, i, i))(m, f, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < w {
		goto c
	}
	x = *I(p.Add(a, u(c)))
	Fn9058(m, x)
	a = m.M
c:
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 56, 4)))
	m.T0[z].(func(*base.Module, i, i))(m, l0, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 128, 4)))
	m.T0[C].(func(*base.Module, i, i))(m, l0, 2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 120, 4)))
	m.T0[F].(func(*base.Module, i, i))(m, l0, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = Fn11138(m, b+4, 11149128)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 112, 4)))
	m.T0[K].(func(*base.Module, i, i))(m, l0, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < Q {
		goto e
	}
	R = *I(p.Add(a, u(d)))
	Fn9058(m, R)
	a = m.M
e:
	T = *I(p.Add(a, u(l0)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 164, 4)))
	e = m.T0[U].(func(*base.Module, i, i) i)(m, l0, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 60, 4)))
	m.T0[X].(func(*base.Module, i, i))(m, e, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, u(e)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 52, 4)))
	m.T0[aa].(func(*base.Module, i, i))(m, e, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.G0 = b + 16
	return l0
b:
	r = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < s {
		goto f
	}
	t = *I(p.Add(a, u(c)))
	Fn9058(m, t)
	a = m.M
f:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
a:
	return 0
d:
	N = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < O {
		goto g
	}
	P = *I(p.Add(a, u(d)))
	Fn9058(m, P)
	a = m.M
g:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn52992(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, s, t, v, b, d, e, w, x, y, z, A, B, C, D i
	var E, F, G, H, J, K, f, c, g, h, j, L, N, O, P, l i
	var n, o, Q, R i
	_, _, _ = t, C, J
	q = base.AtomicLoad32_8u(m, i(0), i(18405560))
	if q&1 != 0 {
		goto b
	}
	r = Fn8947(m, 18405560)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	t = 0
	v = *I(p.Add(a, base.MemoryEA(m, 0, 18514668, 4)))
	b = *I(p.Add(a, k[27]))
	if u(b) < 32769 {
		goto e
	}
	d = 4194304
f:
	if u(b) < 16385 {
		goto g
	}
	e = d
h:
	w = base.I32_div_u_s(e, b)
	x = base.I32_div_u_s(v&131071+-60, w<<1&16777212+64)
	*I(p.Add(a, k[28])) = x
	Fn8949(m, 18405560)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = base.AtomicLoad32_8u(m, i(0), i(18405568))
	if z&1 != 0 {
		goto c
	}
	A = Fn8947(m, 18405568)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto c
	}
	C = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18405556, 4)))
	*I(p.Add(a, base.MemoryEA(m, 0, 18405564, 4))) = D + 2
	Fn8949(m, 18405568)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	F = base.AtomicLoad32_8u(m, i(0), i(18405576))
	if F&1 != 0 {
		goto d
	}
	G = Fn8947(m, 18405576)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto d
	}
	J = 0
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18405564, 4)))
	f = 102
	c = *I(p.Add(a, k[28]))
	g = base.I32_div_u_s(f, c)
	h = f - g*c
	j = 1
	L = base.I32_div_u_s(h, i(u(c+j)>>(uint(j)%32)))
	*I(p.Add(a, base.MemoryEA(m, 0, 18405572, 4))) = K*g + h + L + 3
	Fn8949(m, 18405576)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	if u(l0) <= 1 {
		goto i
	}
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18405572, 4)))
	if u(O) < u(l0) {
		goto j
	}
	P = 0
	l = *I(p.Add(a, k[29]))
	n = base.I32_rem_u_s(l0+-2, l)
	o = 1
	return base.B2i32(n == P) | base.B2i32(n == i(u(l+o)>>(uint(o)%32)))
a:
	return 0
e:
	d = 2097152
	goto f
g:
	e = 1048576
	goto h
j:
	Fn58989(m, 254450, 501023, 303)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 838614, 501023, 302)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, g, d, w, x, e, j, h, l, n, o, q, y, z, A i
	var f, r, C, D, s, c, E i
	_ = y
	t = m.G0
	b = t - 80
	m.G0 = b
	g = 1
	if l1 == 0 {
		c = g
		goto a
	}
	d = Fn53194(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if d == 339 {
		c = g
		goto a
	}
	if 336 < u(d) {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d*24)), 14862396, 4)))
	if x&17 != 16 {
		goto c
	}
	e = 50
f:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[30]))), 0, 1))))
	if j == 47 {
		goto d
	}
	if j == 92 {
		goto d
	}
	h = -1
	l = e + h
	if l != h {
		e = l
		goto f
	}
	n = h
g:
	o = 64
	*I(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 4))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = 11053
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = 1048576
	*I(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 4))) = n + 518333
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = 21258
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 128
	*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = 11149128
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = 512
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 2
	*I(p.Add(a, u(b))) = 65536
	q = 1
	y = Fn16056(m, q, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = q
a:
	m.G0 = b + 80
	return c
h:
	Fn58989(m, 890439, 518332, 21263)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	c = 0
	goto a
e:
	if d != 338 {
		goto h
	}
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	f = -8064
i:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[31]))), 0, 4)))
	C = Fn9478(m, r)
	a = m.M
	D = Fn9478(m, l1)
	a = m.M
	s = Fn15754(m, A, r, C, l1, D)
	a = m.M
	if s == 0 {
		goto j
	}
	if f != 0 {
		f = f + 24
		goto i
	}
j:
	if s != 0 {
		c = g
		goto a
	}
	goto c
d:
	n = e
	goto g
}
func Fn53317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var n, Q, c, R, g, o, q, r, e, f, S, s, T, t, V, d i
	var w, W, x, y, z, A, X, C, k, D, Y, E, Z, F, aa, G i
	var K, L, N, ab, ac, ad, O, P, ae, af, ag, ah, ai, aj, l i
	var ak j
	n = 0
	Q = m.G0
	c = Q - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = n
	R = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u((n-R)&l0)), 34, 4)))
	o = 24
	q = 65280
	r = 8
	e = g<<(uint(o)%32) | g&q<<(uint(r)%32) | (i(u(g)>>(uint(r)%32))&q | i(u(g)>>(uint(o)%32)))
	f = Fn53374(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 3019
	*I(p.Add(a, v(u(c))+24)) = 509650
	ak = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = ak
	s = f + 128
	Fn58611(m, s, 0, c+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = Fn53755(m, l4, 8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 128
	d = c + 24
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+30)), 0, 1))))
	x = i(u(w)>>6) & 15
	if x != 0 {
		goto d
	}
	y = 16384
e:
	z = y & 130560
	A = W<<16&-131072 | z
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	C = i(u(w)>>1) & 15
	if C != 0 {
		goto f
	}
	k = A & 16645632
	D = z
g:
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))) = h(k)
	Y = i(u(k) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+30)), 0, 1))) = b(Y)
	*I(p.Add(a, u(d))) = D | X&-131072
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(128), 4)))))
	if E == 0 {
		goto h
	}
	if E != -268435456 {
		goto b
	}
h:
	if e != 0 {
		goto b
	}
	Fn56603(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	F = Fn53296(m, l0, e, d, l4, c+20)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(c))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 184, 4)))
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 2))))
	N = 8
	if (L<<(uint(N)%32)|i(u(L)>>(uint(N)%32)))&65535 == 3 {
		goto i
	}
	Fn53495(m, G, K, 3, l4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
i:
	if l3 == 0 {
		goto j
	}
	ac = Fn53303(m, f, d, F, l1, l2, 2, l4, l5)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = ac
c:
	m.G0 = c + 32
	return l
a:
	return 0
d:
	y = i(512) << (uint(x) % 32)
	goto e
f:
	k = A | 131072
	D = i(512) << (uint(C) % 32) & 130048
	goto g
j:
	O = 0
	P = 2
	ae = Fn53299(m, c+16, e, P, O, l4, P)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		l = O
		goto c
	}
	ag = Fn53303(m, f, d, F, l1, l2, 2, l4, l5)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(c))+16))
	Fn53483(m, e, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	l = ag
	goto c
}
func Fn53488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, c, e, k, b, l, n, o, q, r, s, t, w, x, y, z i
	var A, B, C, D, E, F, G, H, J, K, L, N, f, g, O, P i
	var Q, R, S, T, U, V, W, d, X, Y, Z, aa, ab, ac, ad, ae i
	var af, ag, ah i
	var ai, aj j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = l, o, r, t, x, A, C, E, G, J, L, O, Q, T, V, Y
	_, _, _ = aa, ad, af
	h = m.G0
	c = h - 160
	m.G0 = c
	e = Fn52838(m, c+8, 1, 12153)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150416
	b = e + 4
	l = Fn9639(m, b, 1515322, 29)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn8119(m, b, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn9639(m, b, 1526762, 10)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn8119(m, b, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn9639(m, b, 1522235, 13)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn9478(m, l2)
	a = m.M
	A = Fn9639(m, b, l2, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9639(m, b, 1512092, 54)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn8123(m, b, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9639(m, b, 1517962, 6)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = Fn8123(m, b, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn9639(m, b, 1521940, 11)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if l5 != 0 {
		goto d
	}
	f = 373731
e:
	if l5 != 0 {
		goto f
	}
	g = 5
g:
	O = Fn9639(m, b, f, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn9639(m, b, 1186607, 132)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	V = Fn59015(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	d = Fn52838(m, c+8, 1, 12154)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150416
	Y = Fn9639(m, d+4, 111592, 12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	aa = Fn53381(m, d, 1409169)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	af = Fn59015(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	Fn58989(m, 0, 512239, 7544)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
a:
	S = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = Fn59015(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto b
d:
	f = 492509
	goto e
f:
	g = 4
	goto g
c:
	ac = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ad = Fn59015(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto b
}
func Fn53670(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, l, n, o, q, r, s, t, e, w, x, y, c, z, A i
	var C, d, D, E, F, G, H, K, L, N, f i
	var O, P, g, Q j
	_, _ = s, K
	h = m.G0
	b = h - 32
	m.G0 = b
	if l1 != 0 {
		goto d
	}
	f = 1
e:
	m.G0 = b + 32
	return f
d:
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	l = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8816), 4))), u(l))
	n = base.AtomicLoad32_8u(m, l0, i(8844))
	if n != 1 {
		goto f
	}
	o = 0
	base.AtomicStore32_8(m, l0, i(8844), o)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8820, 4)))
	Fn57688(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[32])) = t + 1
f:
	e = i(*B(p.Add(a, v(u(l1))+21)))
	if u(e+-1) < 2 {
		goto g
	}
	if e != 0 {
		goto h
	}
	Fn58989(m, 0, 501420, 387)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 379
	*I(p.Add(a, v(u(b))+24)) = 504031
	P = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = P
	Fn53641(m, c, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = base.AtomicLoad32_8u(m, l1, i(20))
	if A != 0 {
		d = 0
		goto b
	}
	g = *J(p.Add(a, v(u(l1))+48))
	if g == 0 {
		d = 0
		goto b
	}
	if O != g {
		d = 0
		goto b
	}
	C = 3
	base.AtomicStore32_8(m, l1, i(20), C)
	d = 1
b:
	D = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(D))
	E = base.AtomicLoad32_8u(m, c, i(16))
	if E != 1 {
		goto i
	}
	F = 0
	base.AtomicStore32_8(m, c, i(16), F)
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = 0
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[32])) = L + 1
i:
	*I(p.Add(a, v(u(b))+20)) = 396
	*I(p.Add(a, v(u(b))+16)) = 504031
	Q = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = Q
	Fn52839(m, l0+8816, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = d
	goto e
h:
	c = l1 + 240
	goto c
g:
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	y = i(*B(p.Add(a, v(u(l1))+23)))
	c = x + y*9120 + 192
	goto c
}
func Fn53750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var h, q, r, c, l, d, f, e, s, t, w, x, g, n, y, z i
	var A, C, D, o i
	var E, F, G, H, K, L j
	h = l7
	q = 0
	r = m.G0
	c = r - 64
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA32(m, 0, 18408332, 18408336)))
	d = *I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4)))
	if l4 == q {
		goto b
	}
	g = d + 51200015
a:
	n = 0
	*I(p.Add(a, base.MemoryEA32(m, u(c), 52, 56))) = n
	*I(p.Add(a, v(u(c))+16)) = l1
	*I(p.Add(a, base.MemoryEA32(m, u(c), 60, 64))) = n
	*I(p.Add(a, v(u(c))+32)) = l4
	*I(p.Add(a, v(u(c))+28)) = l3
	*I(p.Add(a, v(u(c))+24)) = l2
	*B(p.Add(a, v(u(c))+48)) = b(h)
	*I(p.Add(a, v(u(c))+44)) = l6
	H = *J(p.Add(a, base.MemoryEA32(m, u(l5), 0, 8)))
	*J(p.Add(a, v(u(c))+36)) = H
	y = base.B2i32(u(g) < 399999) | base.B2i32(d == l)
	*B(p.Add(a, v(u(c))+20)) = b(y)
	*I(p.Add(a, v(u(c))+12)) = l0
	z = *I(p.Add(a, k[33]))
	A = *I(p.Add(a, base.MemoryEA32(m, u(l0), 4, 8)))
	K = j(*U(p.Add(a, base.MemoryEA32(m, 0, 18514296, 18514300))))
	L = base.I64_rem_u_s(base.I64_extend_i32_u(d)*1048577+base.I64_extend_i32_u(i(u(A)>>6))^1653893711, K)
	*I(p.Add(a, v(u(c))+56)) = z + base.I32_wrap_i64(L)*9120
	C = Fn53752(m, c+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	o = C
d:
	m.G0 = c + 64
	return o
b:
	f = d + 51200015
	if u(f) < 399999 {
		g = f
		goto a
	}
	if d == l {
		g = f
		goto a
	}
	e = 0
	*I(p.Add(a, base.MemoryEA32(m, u(c), 52, 56))) = e
	*B(p.Add(a, v(u(c))+20)) = b(e)
	*I(p.Add(a, v(u(c))+16)) = l1
	*I(p.Add(a, base.MemoryEA32(m, u(c), 60, 64))) = e
	*I(p.Add(a, v(u(c))+32)) = e
	*I(p.Add(a, v(u(c))+28)) = l3
	*I(p.Add(a, v(u(c))+24)) = l2
	*B(p.Add(a, v(u(c))+48)) = b(h)
	*I(p.Add(a, v(u(c))+44)) = l6
	E = *J(p.Add(a, base.MemoryEA32(m, u(l5), 0, 8)))
	*J(p.Add(a, v(u(c))+36)) = E
	*I(p.Add(a, v(u(c))+12)) = l0
	s = *I(p.Add(a, k[33]))
	t = *I(p.Add(a, base.MemoryEA32(m, u(l0), 4, 8)))
	F = j(*U(p.Add(a, base.MemoryEA32(m, 0, 18514296, 18514300))))
	G = base.I64_rem_u_s(base.I64_extend_i32_u(d)*1048577+base.I64_extend_i32_u(i(u(t)>>6))^1653893711, F)
	*I(p.Add(a, v(u(c))+56)) = s + base.I32_wrap_i64(G)*9120
	w = Fn53751(m, c+12)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		o = w
		goto d
	}
c:
	return 0
}
func Fn54569(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, f, g, x, y, h, z, n, A, B, C, D, o, d, E i
	var F, G, k, H, c, J, e, K, q, L, r, N, O, P, Q, R i
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae i
	var s, af, l, ag, t j
	_, _, _, _, _, _, _, _, _, _, _ = F, K, N, P, R, U, W, Y, aa, ad, ag
	w = m.G0
	b = w - 320
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	s = 0
	af = Fn9101(m, f, s, 1)
	a = m.M
	l = Fn9101(m, f, s, 2)
	a = m.M
	ag = Fn9101(m, f, af, 0)
	a = m.M
	g = l2 * l1
	if v(base.I64_extend_i32_u(g)) <= v(l) {
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+16))
	y = *I(p.Add(a, v(u(l0))+4))
	h = l0 + 4
	z = i(*S(p.Add(a, v(u(l0))+15)))
	if z < 0 {
		goto d
	}
	n = h
e:
	t = l & (0 - base.I64_extend_i32_u(l2))
	A = Fn57623(m, x, n, l2, t, g-base.I32_wrap_i64(t))
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 10 {
		goto f
	}
	C = *I(p.Add(a, v(u(l0))+4))
	D = i(*S(p.Add(a, v(u(l0))+15)))
	if D < 0 {
		goto g
	}
	o = h
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = o
	d = Fn52841(m, b+160, 1, 13563, b+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4))) = 1761
	*I(p.Add(a, v(u(d))+152)) = 507107
	*I(p.Add(a, u(d))) = 11200404
	F = Fn59017(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 320
	return
i:
	ad = Fn59015(m, k)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	goto b
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = y
	goto e
f:
	k = Fn52838(m, b+8, 3, 13549)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 11150376
	c = k + 4
	J = *I(p.Add(a, v(u(l0))+4))
	e = i(*S(p.Add(a, v(u(l0))+15)))
	K = base.B2i32(e < 0)
	if e < 0 {
		goto j
	}
	q = h
k:
	L = *I(p.Add(a, v(u(l0))+8))
	if e < 0 {
		goto l
	}
	r = e
m:
	N = Fn9639(m, c, q, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn9639(m, c, 1516053, 19)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn8119(m, c, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn9639(m, c, 1513715, 7)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9639(m, c, 1518619, 5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn8127(m, c, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn9639(m, c, 143606, 6)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto i
g:
	o = C
	goto h
j:
	q = J
	goto k
l:
	r = L
	goto m
c:
	return
}
func Fn54864(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, g, r, J, c, K, L, d, h, j, s, t, N i
	var w, O, P, Q, R, e, S, f, l, n, x, y, T, z, A, B i
	var U, V, o, C, W, q, D, X, E, Y, Z, aa i
	_ = Z
	F = m.G0
	b = F - 16
	m.G0 = b
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn9058(m, G)
	a = m.M
	if l1 == 0 {
		goto e
	}
	H = Fn9478(m, l1)
	a = m.M
	g = H + 1
	r = Fn9055(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if g == 0 {
		goto f
	}
	base.MemoryCopy(m, r, l1, g)
f:
	*I(p.Add(a, u(l0))) = r
c:
	m.G0 = b + 16
	return
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if u(c+50800016) < 50800000 {
		goto a
	}
	if c == 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if K&2048 != 0 {
		goto a
	}
	L = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if d == L {
		goto g
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	j = *I(p.Add(a, u(d)))
	if h != j {
		goto h
	}
	w = 0
i:
	if w != 0 {
		goto a
	}
g:
	if u(c+51200015) < 399999 {
		goto a
	}
	O = *I(p.Add(a, k[34]))
	if c == O {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	Q = Fn53475(m, P)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		*I(p.Add(a, u(l0))) = Q
		goto c
	}
b:
	return
a:
	e = *I(p.Add(a, v(u(l0))+28))
	if u(e+50800016) < 50800000 {
		B = e
		goto j
	}
	S = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if f == S {
		o = e
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	n = *I(p.Add(a, u(f)))
	if l != n {
		goto k
	}
	z = 0
l:
	A = *I(p.Add(a, v(u(l0))+28))
	if z == 0 {
		o = A
		goto d
	}
	B = A
j:
	U = Fn58696(m, B)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = U
	goto c
h:
	s = Fn9494(m, j, c, (h-j)>>2)
	a = m.M
	if s != 0 {
		goto m
	}
	t = h
n:
	N = *I(p.Add(a, v(u(d))+4))
	w = base.B2i32(t != N)
	goto i
m:
	t = s
	goto n
d:
	if o != -2 {
		goto o
	}
	C = *I(p.Add(a, k[35]))
	W = Fn9478(m, C)
	a = m.M
	q = W + 1
	D = Fn9055(m, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if q == 0 {
		goto p
	}
	base.MemoryCopy(m, D, C, q)
p:
	*I(p.Add(a, u(l0))) = D
	goto c
k:
	x = Fn9494(m, n, e, (l-n)>>2)
	a = m.M
	if x != 0 {
		goto q
	}
	y = l
r:
	T = *I(p.Add(a, v(u(f))+4))
	z = base.B2i32(y != T)
	goto l
q:
	y = x
	goto r
o:
	E = Fn9055(m, 34)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = o
	*I(p.Add(a, u(b))) = 11157024
	Z = Fn9424(m, E, 50706, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn54929(m *base.Module, l0 int32) {
	a := m.M
	var s, c, d, t, w, b, x, f, y, z, e, A, g, h, C, l i
	var n, D, o, E, F, G, H, K, L, N, O, P, Q, R, q, S i
	var r, T i
	var V, W j
	_, _ = Q, W
	s = m.G0
	c = s - 16
	m.G0 = c
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 1))))
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 2565
	*I(p.Add(a, v(u(c))+8)) = 340107
	V = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = V
	b = t + w*9120
	Fn52839(m, b+160, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = b + d
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 8884, 1))))
	if y != 0 {
		e = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b+d<<2)), 8888, 4)))
	e = base.B2i32(z != 0)
e:
	Fn54926(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
	base.AtomicStore32_8(m, l0, i(20), g)
	h = b + d<<2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8888, 4)))
	l = -1
	n = C + l
	*I(p.Add(a, v(u(h))+v(k[36]))) = n
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[37]))), 0, 1))))
	o = (D ^ l) & base.B2i32(n == g)
	if e != 0 {
		goto d
	}
	if o != 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b+d<<2)), 8900, 4)))
	W = Fn57690(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	K = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(160), 4))), u(K))
	L = base.AtomicLoad32_8u(m, b, i(188))
	if L != 1 {
		goto f
	}
	N = 0
	base.AtomicStore32_8(m, b, i(188), N)
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	Fn57688(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 0
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[32])) = R + 1
f:
	q = *I(p.Add(a, u(l0)))
	if u(q+51200015) < 399999 {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if q == S {
		goto b
	}
	r = *I(p.Add(a, k[38]))
	if 5 < u(r) {
		goto b
	}
	if i(1)<<(uint(r)%32)&46 == 0 {
		goto b
	}
	Fn54576(m, l0, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
a:
	return
d:
	if e&o != 1 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b+d<<2)), 8900, 4)))
	Fn57688(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn55400(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, c, n, o, q, r, s, b, f, t, w, x, y, z, A, C i
	var g, D, d, e, E, F, h, G, j, H, J, K, L, N, O, k i
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if n == o {
		goto f
	}
	Fn58989(m, 1464470, 509443, 367)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 16
	return k
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	r = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if r != 1 {
		goto g
	}
	Fn58989(m, 427958, 509443, 368)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	b = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	t = *I(p.Add(a, v(u(b))+68))
	if t == 0 {
		goto h
	}
	if f == 0 {
		goto i
	}
	w = *I(p.Add(a, v(u(b))+28))
	x = *I(p.Add(a, v(u(b))+32))
	if w == x {
		goto e
	}
j:
	g = Fn55165(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if g != 10 {
		k = g
		goto c
	}
	d = 0
k:
	e = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	F = *I(p.Add(a, v(u(e))+40))
	if u(d) < u((E-F)>>2) {
		goto l
	}
	k = 10
	goto c
e:
	Fn58989(m, 252053, 509443, 370)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	z = *I(p.Add(a, v(u(b))+28))
	A = *I(p.Add(a, v(u(b))+32))
	if base.B2i32(f == 0) == base.B2i32(z == A) {
		goto j
	}
	goto e
i:
	Fn58989(m, 205901, 509443, 369)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
l:
	h = Fn9055(m, 80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if h != 0 {
		goto m
	}
	j = Fn9036(m, 4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = 9706628
	Fn9040(m, j, 9706744, 3542)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
m:
	K = Fn55328(m, h, e, l0, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = K
	Fn55401(m, l0+4, c+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = d + 1
	goto k
d:
	return 0
}
func Fn56377(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, b, c, t, w, l, g, F, x, n, y, h, G, z, H, K i
	var L, N, O, P, Q, R, S, T, d, V, W, X, Y, e, Z, aa i
	var ab, ac, f, ad, ae, af, A, k, ag, ah, ai, aj, ak, al, am, an i
	var o i
	var ao, q, B, ap, r, C, aq, s, D, ar, as j
	_, _, _, _, _, _, _ = H, L, P, R, ah, ak, am
	E = m.G0
	b = E - 160
	m.G0 = b
	c = 0
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if t == w {
		goto c
	}
	l = t
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	F = base.AtomicLoad32_8u(m, g, i(30))
	if F == 1 {
		goto k
	}
	x = l + 4
	if x == w {
		goto c
	}
	l = x
	goto j
b:
	m.G0 = b + 160
	return o
l:
	k = Fn52838(m, b+8, 3, 13966)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 11150376
	ah = Fn9639(m, k+4, 79229, 38)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto m
	}
	am = Fn59015(m, k)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	o = 0
	goto b
c:
	if 9 < u(c) {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 1000000
	T = m.G0
	d = T - 16
	m.G0 = d
	q = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	if q < 1 {
		goto d
	}
	B = base.I64_div_u_s(q, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = B
	ap = B*3294967296 + q
	*U(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = u(ap)
	V = m.G1
o:
	W = Fn9094(m, d, d)
	a = m.M
	if W != -1 {
		goto d
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(V+28)), 0, 4)))
	if X == 27 {
		goto o
	}
d:
	m.G0 = d + 16
e:
	A = c + 1
	if A != 30 {
		c = A
		goto i
	}
	goto l
k:
	n = 0
	base.AtomicStore32_8(m, g, i(30), n)
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4))) = n
	*I(p.Add(a, u(l0))) = g
	y = 1
	if c == n {
		o = y
		goto b
	}
	h = Fn52838(m, b+8, 3, 13966)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150376
	z = h + 4
	H = Fn9639(m, z, 1537364, 34)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	L = Fn8123(m, z, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	R = Fn59015(m, h)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		o = y
		goto b
	}
a:
	return 0
f:
	O = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = Fn59015(m, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto a
n:
	if 19 < u(c) {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 10000000
	Y = m.G0
	e = Y - 16
	m.G0 = e
	r = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	if r < 1 {
		goto g
	}
	C = base.I64_div_u_s(r, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = C
	aq = C*3294967296 + r
	*U(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = u(aq)
	Z = m.G1
q:
	aa = Fn9094(m, e, e)
	a = m.M
	if aa != -1 {
		goto g
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(Z+28)), 0, 4)))
	if ab == 27 {
		goto q
	}
g:
	m.G0 = e + 16
	goto e
p:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 100000000
	ac = m.G0
	f = ac - 16
	m.G0 = f
	s = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	if s < 1 {
		goto h
	}
	D = base.I64_div_u_s(s, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = D
	ar = D*3294967296 + s
	*U(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = u(ar)
	ad = m.G1
r:
	ae = Fn9094(m, f, f)
	a = m.M
	if ae != -1 {
		goto h
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ad+28)), 0, 4)))
	if af == 27 {
		goto r
	}
h:
	m.G0 = f + 16
	goto e
m:
	aj = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ak = Fn59015(m, k)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto a
}
func Fn56557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, F, c, G, H, K, L, l, g, d, N, O, P, Q, R, n i
	var S, T, U, V, e, o, h, q, r, s, W, X, t, Y, Z, aa i
	var ab, w, f, x, k, y, z, A, ac, C i
	var D, ad, ae j
	E = l2
	F = m.G0
	c = F - 64
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))) = b(E)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = l1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	K = m.T0[H].(func(*base.Module, i, i, i) i)(m, l1, 1008265, 6)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		C = 1
		goto c
	}
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = D
	*J(p.Add(a, v(u(c))+32)) = D
	*I(p.Add(a, v(u(c))+48)) = 1065353216
	l = 0
	*I(p.Add(a, v(u(c))+28)) = l
	g = l
e:
	if g != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+24)) = 11173360
	*I(p.Add(a, v(u(c))+20)) = 23828
	d = Fn9012(m, 16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = c + 59
	*I(p.Add(a, v(u(d))+8)) = c + 60
	*I(p.Add(a, v(u(d))+4)) = c + 32
	*I(p.Add(a, u(d))) = c + 28
	*I(p.Add(a, v(u(c))+12)) = d
	O = Fn56882(m, l0+4, c+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	X = *I(p.Add(a, v(u(c))+24))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if t == 0 {
		goto g
	}
	Y = *I(p.Add(a, v(u(c))+12))
	m.T0[t].(func(*base.Module, i))(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto h
	}
g:
	if O != 0 {
		goto d
	}
	ab = *I(p.Add(a, v(u(c))+28))
	g = ab
	goto e
c:
	m.G0 = c + 64
	return C
a:
	return 0
d:
	w = 0
	f = c + 32
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if x == w {
		goto i
	}
	k = x
j:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9018(m, k, 44)
	a = m.M
	if y != 0 {
		k = y
		goto j
	}
i:
	z = *I(p.Add(a, u(f)))
	A = 0
	*I(p.Add(a, u(f))) = A
	if z == A {
		goto k
	}
	ac = *I(p.Add(a, v(u(f))+4))
	Fn9018(m, z, ac<<2)
	a = m.M
k:
	C = base.B2i32(g == w)
	goto c
b:
	V = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = c + 32
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if o == 0 {
		goto l
	}
	h = o
m:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9018(m, h, 44)
	a = m.M
	if q != 0 {
		h = q
		goto m
	}
l:
	r = *I(p.Add(a, u(e)))
	s = 0
	*I(p.Add(a, u(e))) = s
	if r == s {
		goto n
	}
	W = *I(p.Add(a, v(u(e))+4))
	Fn9018(m, r, W<<2)
	a = m.M
n:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto a
f:
	Q = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if n == 0 {
		goto o
	}
	S = *I(p.Add(a, v(u(c))+12))
	m.T0[n].(func(*base.Module, i))(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto p
	}
o:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto b
p:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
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
func Fn56666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, d, e, h, l, n, c, o, q, r, s, t, f, w, x i
	var y, z, A, C, D, E, F, G, H, K, L, N, O, P, Q, R i
	var S, T, V i
	var W, X j
	_, _ = L, T
	g = m.G0
	b = g - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(a, u(l1)))
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	Fn57561(m, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 1033
	*I(p.Add(a, v(u(b))+24)) = 518164
	W = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = W
	c = h + l*9120 + 32
	Fn52839(m, c, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+20)) = 1034
	*I(p.Add(a, v(u(b))+16)) = 518164
	X = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = X
	Fn53641(m, l1+240, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = i(*B(p.Add(a, v(u(l1))+21)))
	if r != 5 {
		goto b
	}
	s = *I(p.Add(a, u(l1)))
	if s != e {
		goto b
	}
	t = *I(p.Add(a, v(u(l1))+4))
	if t != d {
		goto b
	}
	f = Fn53646(m, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
	if f != 0 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	if x == 0 {
		goto c
	}
	y = i(*B(p.Add(a, v(u(l1))+21)))
	if y != 5 {
		goto c
	}
	z = *I(p.Add(a, u(l1)))
	if z != e {
		goto c
	}
	A = *I(p.Add(a, v(u(l1))+4))
	if A != d {
		goto c
	}
	C = Fn53646(m, l1, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
d:
	m.G0 = b + 32
	return
a:
	return
b:
	E = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(E))
	F = base.AtomicLoad32_8u(m, c, i(28))
	if F != 1 {
		goto e
	}
	G = 0
	base.AtomicStore32_8(m, c, i(28), G)
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[32])) = N + 1
e:
	O = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(240), 4))), u(O))
	P = base.AtomicLoad32_8u(m, l1, i(256))
	if P != 1 {
		goto d
	}
	Q = 0
	base.AtomicStore32_8(m, l1, i(256), Q)
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 244, 4)))
	Fn57688(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 0
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[32])) = V + 1
	goto d
c:
	if f != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn56718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, c, n, E, F, o, G, K, L, q, g, N, O, r, e, s i
	var f, t, k, P, d, w, x, Q, R, l, y, S, T, V, z, W i
	var X, Y, Z, A i
	var aa, C, ab j
	_, _ = G, P
	D = m.G0
	c = D - 32
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 48, 4)))
	o = i(u(F)>>1) & 15
	if o != 0 {
		goto c
	}
	aa = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aa
d:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if r == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	s = l1 + 4
	f = r
	t = s
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	P = base.B2i32(u(k) < u(e))
	if u(k) < u(e) {
		goto f
	}
	d = f
g:
	if u(k) < u(e) {
		goto h
	}
	w = 0
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f+w)), 0, 4)))
	if x != 0 {
		f = x
		t = d
		goto e
	}
	if d == s {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if u(Q) <= u(e) {
		goto j
	}
a:
	R = *I(p.Add(a, v(u(l0))+4))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = u(C)
	*I(p.Add(a, v(u(c))+16)) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 57
	*I(p.Add(a, v(u(c))+24)) = 500576
	ab = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = ab
	l = 0
	y = Fn53750(m, c+16, c+8, 1, l, l, c, R, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 184, 4)))
	*I(p.Add(a, v(u(c))+20)) = y
	V = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(c))+16)) = V
	z = c + 16
	Fn56717(m, c+24, l1, z, z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	A = T + base.I32_wrap_i64(j(v(C)>>32))
k:
	m.G0 = c + 32
	return A
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = i(512) << (uint(o) % 32) & 130048
	G = 0
	K = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	L = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	q = (K | L<<16) & 131071
	if q != 0 {
		goto l
	}
	g = 147456
m:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 2))) = h(g)
	N = i(u(g) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 1))) = b(N)
	goto d
l:
	g = q | 131072
	goto m
j:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 184, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	A = Y + Z
	goto k
f:
	d = t
	goto g
h:
	w = 4
	goto i
b:
	return 0
}
func Fn57115(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int32 {
	a := m.M
	var x, c, y, z, h, d, k, n, e, A, C, l, D, f, o, E i
	var g, F, q, r, s, G, H, J, K, L, N i
	var t, O, P, w j
	x = m.G0
	c = x - 512
	m.G0 = c
	y = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if y == 1 {
		goto b
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if z == 0 {
		goto c
	}
	base.MemoryFill(m, c, i(0), i(512))
	h = base.I32_wrap_i64(l2)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(h)
	*B(p.Add(a, v(u(c))+5)) = b(h)
	d = 8
	k = 1
	n = i(u(h)>>(uint(d)%32)) & k
	*B(p.Add(a, v(u(c))+6)) = b(n)
	*B(p.Add(a, v(u(c))+4)) = b(n)
	e = base.I32_wrap_i64(j(v(l2)>>9))&1073741823 + k
	*B(p.Add(a, v(u(c))+3)) = b(e)
	A = i(u(e) >> (uint(d) % 32))
	*B(p.Add(a, v(u(c))+2)) = b(A)
	C = i(u(e) >> 16)
	*B(p.Add(a, v(u(c))+1)) = b(C)
	l = 24
	D = i(u(e) >> (uint(l) % 32))
	*B(p.Add(a, u(c))) = b(D)
	f = base.I32_wrap_i64(j(v(l2)>>39)) + k
	o = 65280
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = f<<(uint(l)%32) | f&o<<(uint(d)%32) | (i(u(f)>>(uint(d)%32))&o | i(u(f)>>(uint(l)%32)))
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18411784), 4)))))
	g = m.T0[E].(func(*base.Module, i) i)(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = 24
	r = 65280
	s = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 508, 4))) = g<<(uint(q)%32) | g&r<<(uint(s)%32) | (i(u(g)>>(uint(s)%32))&r | i(u(g)>>(uint(q)%32)))
	t = l2 & -512
	O = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))))
	P = base.I64_rem_u_s(t, O)
	G = *I(p.Add(a, v(u(l0))+128))
	base.MemoryCopy(m, G+base.I32_wrap_i64(P), c, i(512))
	w = t - l3 + 2048
	Fn57293(m, w, 512)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = Fn57283(m, l1, w, 512, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.G0 = c + 512
	return J
c:
	Fn58989(m, 1467706, 510257, 510)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 427958, 510257, 509)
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
func Fn57174(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var l, b, n, o, c, q, r, s, t, w, x, e, y, f, z, g i
	var A, C, D, E, F, G, H, K, L, N, O, P, d, Q, h, R i
	var S, T, V, W, X, Y, Z, aa i
	var ab, ac, ad j
	_, _, _, _, _, _, _, _ = w, D, F, H, R, T, X, Z
	l = m.G0
	b = l - 320
	m.G0 = b
	Fn58918(m, l1, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	o = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(o))
	q = base.AtomicLoad32_8u(m, c, i(28))
	if q != 1 {
		goto b
	}
	r = 0
	base.AtomicStore32_8(m, c, i(28), r)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[32])) = x + 1
b:
	e = Fn57161(m, b+8, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = Fn57171(m, e, base.I32_wrap_i64(l2))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if f != 47 {
		goto f
	}
	g = Fn52838(m, b+168, 1, 13395)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150416
	F = Fn59015(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	H = Fn57162(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l3 == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4))) = 1470
	*I(p.Add(a, v(u(b))+160)) = 512443
	ac = *J(p.Add(a, v(u(b))+160))
	*J(p.Add(a, u(b))) = ac
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, L, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
g:
	if f != 10 {
		goto d
	}
	O = 0
	P = i(*B(p.Add(a, base.MemoryEA(m, 0, 18459668, 1))))
	if P&1 == O {
		goto d
	}
	d = Fn52838(m, b+8, 3, 12478)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150376
	h = d + 4
	R = Fn9639(m, h, 1549317, 17)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	T = Fn8127(m, h, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto e
	}
	Z = Fn59015(m, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	m.G0 = b + 320
	return f
a:
	return 0
c:
	C = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn57162(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto a
e:
	W = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = Fn59015(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
}
func Fn57921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	d := m.M
	var s, t, j, w, a, k, l, n, x, y, z, A, C, b, D, E i
	var F, G, H, e, I, f, J, K, g, N, o, h, O, q, c, L i
	var r, P, Q i
	if l4 == -1 {
		goto h
	}
	if l6 != -1 {
		goto i
	}
h:
	if l4 == l6 {
		r = 0
		goto b
	}
	s = -1
	if l2^base.B2i32(l4 == s) != 0 {
		goto j
	}
	t = s
k:
	return t
c:
	P = Fn57922(m, l0, l1, l2, l3, l4, l5, l6)
	d = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto l
	}
	return P
b:
	return r
i:
	switch l0 + -3 {
	case 0, 1:
		goto m
	case 2:
		goto n
	case 3, 4, 5:
		goto a
	default:
		goto c
	case 11, 12, 13:
		goto o
	}
j:
	t = 1
	goto k
e:
	if u(l4) < u(l6) {
		goto p
	}
	a = l6
q:
	if a == 0 {
		E = l3
		F = l5
		goto f
	}
	k = 0
	if a == k {
		b = k
		goto g
	}
	l = l3
	n = l5
	x = a
r:
	y = i(*B(p.Add(d, base.MemoryEA32(m, u(l), 0, 1))))
	z = i(*B(p.Add(d, base.MemoryEA32(m, u(n), 0, 1))))
	if y != z {
		goto s
	}
	A = 1
	C = x + -1
	if C != 0 {
		l = l + A
		n = n + A
		x = C
		goto r
	}
	b = k
g:
	if b == 0 {
		goto t
	}
	if l2 != 0 {
		goto u
	}
	D = 0 - b
v:
	return D
a:
	j = -1
	w = 1
	goto e
n:
	if l1&1024 == 0 {
		goto c
	}
	goto a
o:
	if l1&2048 == 0 {
		goto a
	}
	goto c
m:
	if l1&2147418112 == 4128768 {
		goto a
	}
	j = 32
	w = 0
	goto e
f:
	G = 0
	H = l4 - l6
	if u(l4) < u(H) {
		goto w
	}
	e = H
x:
	I = l6 - l4
	if u(l6) < u(I) {
		goto y
	}
	f = I
z:
	if e == f {
		r = G
		goto b
	}
	if w == 0 {
		goto A
	}
	J = e - f
	if l2 != 0 {
		goto B
	}
	K = 0 - J
C:
	return K
p:
	a = l4
	goto q
t:
	E = l3 + a
	F = l5 + a
	goto f
s:
	b = y - z
	goto g
u:
	D = b
	goto v
w:
	e = G
	goto x
y:
	f = 0
	goto z
A:
	if u(l6) < u(l4) {
		goto D
	}
	g = 1
E:
	N = i(*B(p.Add(d, base.MemoryEA32(m, u(F+g+-1), 0, 1))))
	o = j - N
	if o != 0 {
		c = o
		goto d
	}
	if u(g) < u(f) {
		g = g + 1
		goto E
	}
	c = o
d:
	if l2 != 0 {
		goto F
	}
	L = 0 - c
G:
	r = L
	goto b
B:
	K = J
	goto C
D:
	h = 1
H:
	O = i(*B(p.Add(d, base.MemoryEA32(m, u(E+h+-1), 0, 1))))
	q = O - j
	if q != 0 {
		c = q
		goto d
	}
	if u(h) < u(e) {
		h = h + 1
		goto H
	}
	c = q
	goto d
F:
	L = c
	goto G
l:
	return 0
}
func Fn58206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var N, c, b, O, P, f, g, w, Q, x, R, h, S, k, T, y i
	var U, z, V, A, W, l, X, e, n, Y, Z, C, D, aa, o, q i
	var ab, ac, E, ad, F, ae, G, r, af, s, ag, d, ah, ai, t, aj i
	var ak, al, am, an, J, ao, ap, K, aq, L, ar i
	var as, at, au, av, aw, ax j
	_ = am
	N = m.G0
	c = N - 16
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = P
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if f == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	if g == 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if w&64 == 0 {
		goto f
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = i(u(w)>>16) & 4095
	if x != 0 {
		s = x
		goto d
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	h = *I(p.Add(a, v(u(b))+20))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 49, 1))))
	if S&128 != 0 {
		goto g
	}
	k = -3
h:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	y = i(u(T)>>10) & 1023
	U = i(*B(p.Add(a, v(u(b))+32)))
	if U&64 == 0 {
		goto i
	}
	z = -1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	A = V & 1023
	if A == 0 {
		o = z
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 64, 4)))
	l = 24
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	e = X
	n = 0
j:
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 2))))
	if Y&4095 != 0 {
		goto e
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if Z != W+k*l+y*l+l {
		goto e
	}
	q = n
k:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if ab&4 == 0 {
		r = q
		goto l
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	E = ac + q*12
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 4)))
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 2))))
	if ae&4095 != 0 {
		goto m
	}
	G = F & 32767
n:
	r = G
l:
	if r != 0 {
		goto o
	}
	s = 0
d:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 220, 4)))
	if ag < 1 {
		goto a
	}
	d = Q + s
	as = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	at = j(*B(p.Add(a, u(d))))
	au = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	av = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	aw = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	ax = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))))
	ah = Fn54279(m, g, as<<32|at<<40|au<<24|av<<16|aw<<8|ax, c+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	if ah != 0 {
		goto a
	}
	t = 0
	aj = *I(p.Add(a, u(l1)))
	ak = *I(p.Add(a, v(u(l0))+12))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	am = Fn58477(m, aj, l4, ak, l2, g, l3, al, c+8, t, t)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	J = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, u(l1))) = J
	if J == 0 {
		L = t
		goto p
	}
a:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ap = i(*B(p.Add(a, v(u(l0))+16)))
	if ap != 0 {
		goto q
	}
	K = -6
r:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao+K)), 0, 1))))
	L = base.B2i32(aq&32 == 0)
p:
	m.G0 = c + 16
	return L
f:
	Fn58989(m, 0, 517356, 661)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	k = -2
	goto h
b:
	q = o
	goto k
i:
	D = 0
	aa = Fn54283(m, b, y+1+k, D, D)
	a = m.M
	o = aa
	goto b
e:
	C = n + 1
	if A != C {
		e = e + 12
		n = C
		goto j
	}
	o = z
	goto b
m:
	G = i(u(F) >> 16)
	goto n
o:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(R+r<<2)), 8, 4)))
	s = af & 268435455
	goto d
c:
	return 0
q:
	K = -5
	goto r
}
func Fn58356(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, e, w, x, y, z, A, k, b, l, C, D, g, E, n, o i
	var q, h, c, r, F, f, G, H, K, L, N, O, P, d, s, Q i
	var t, R, S i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 292, 4)))
	if j == 0 {
		goto e
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 220, 4)))
	if e == 0 {
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	x = *I(p.Add(a, v(u(e))+8))
	y = *I(p.Add(a, v(u(l1))+176))
	k = e
	b = w + x*y
	l = 0
g:
	C = i(*B(p.Add(a, v(u(l1))+196)))
	if C != 1 {
		goto h
	}
	Fn58347(m, l0, b, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
a:
	Q = *I(p.Add(a, v(u(l1))+180))
	t = Q + -1
	*I(p.Add(a, v(u(l1))+180)) = t
	R = *I(p.Add(a, v(u(l1))+176))
	*I(p.Add(a, v(u(l1))+176)) = R + 1
	if t != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l1))+176)) = 0
	if l != 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8))) = 0
f:
	return
e:
	z = *I(p.Add(a, v(u(l1))+176))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1+z<<2)), 144, 4)))
	k = 0
	b = A
	l = 1
	goto g
i:
	Fn58989(m, 312370, 512284, 3604)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g = *I(p.Add(a, v(u(l1))+128))
	if u(g) < 64 {
		goto j
	}
	E = *I(p.Add(a, v(u(l1))+16))
	n = i(u(E)>>17) & 1023
	if n == 0 {
		goto k
	}
	base.MemoryCopy(m, l0, b, n)
k:
	o = *I(p.Add(a, v(u(l1))+16))
	if o&130944 == 0 {
		goto a
	}
	q = 0
	h = q
	c = o
	r = q
l:
	F = *I(p.Add(a, v(u(l1))+20))
	f = F + h
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f+64)), 0, 4)))
	if G == 0 {
		goto m
	}
	if c&8 == 0 {
		d = c
		goto c
	}
	H = *I(p.Add(a, v(u(l1))+8))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 32, 4)))
	if K&8192 == 0 {
		d = c
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f+68)), 0, 4)))
	if L == 0 {
		goto d
	}
	d = c
c:
	s = r + 1
	if u(s) < u(i(u(d)>>7)&1023) {
		h = h + 72
		c = d
		r = s
		goto l
	}
	goto a
b:
	return
j:
	if g == 0 {
		goto a
	}
	base.MemoryCopy(m, l0, b, g)
	goto a
d:
	Fn58348(m, l0, b, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *I(p.Add(a, v(u(l1))+16))
	d = P
	goto c
m:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f+68)), 0, 4)))
	if N != 0 {
		goto i
	}
	goto d
	goto d
}
func Fn58671(m *base.Module, l0 int32) {
	a := m.M
	var C, d, q, D, E, f, r, g, s, t, c, F, w, h, G, H i
	var K, k, x, l, L, N, n, o, e, O, P, y i
	var Q, z, A, R j
	C = m.G0
	d = C - 32
	m.G0 = d
	q = Fn9055(m, 72)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = 859
	*I(p.Add(a, v(u(d))+20)) = 507017
	Q = *J(p.Add(a, v(u(d))+20))
	*J(p.Add(a, v(u(d))+8)) = Q
	Fn58606(m, q, d+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	z = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(8), 8))), v(z))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 136
	*J(p.Add(a, v(u(l0))+16)) = z
	f = 36
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))) = 0
	r = f + 12
	if r != 504 {
		f = r
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4))) = 48
	*J(p.Add(a, v(u(l0))+496)) = 0
	g = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+516+g)), 0, 4))) = 0
	s = g + 12
	if s != 468 {
		g = s
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = 2048
	t = 0
	c = Fn59055(m, t, 1032, t)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	w = c + 16
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = A
	h = c + 24
	G = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = G
	*I(p.Add(a, u(w))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4)))))
	K = H + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), u(K))
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	R = j(*U(p.Add(a, v(u(k))+28)))
	if v(base.I64_extend_i32_u(x)+8) <= v(R) {
		n = k
		o = x
		goto b
	}
	l = Fn59052(m, c, 8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if l != 0 {
		goto f
	}
	e = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = c
	O = Fn53860(m, 0, d+28)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = O
		y = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 984, 1))) = b(y)
		*I(p.Add(a, v(u(l0))+980)) = y
		*I(p.Add(a, v(u(l0))+976)) = e
		m.G0 = d + 32
		return
	}
a:
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4))) = o + 8
	e = n + o
	goto g
f:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	n = l
	o = N
	goto b
}
func Fn58690(m *base.Module) {
	a := m.M
	var y, e, q, z, r, A, C, c, h, D, E, l, F, s, f, G i
	var t, d, H, w, n, K, L, N, O i
	var g, P, Q, o, x j
	y = m.G0
	e = y - 16
	m.G0 = e
	q = Fn9060(m, 1, 392)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 92, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, 0, 18516460, 4))) = q
	A = Fn57687(m, r)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = *I(p.Add(a, k[39]))
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 8))) = g
	*I(p.Add(a, v(u(c))+80)) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 8))) = g
	h = -1
	*I(p.Add(a, v(u(c))+248)) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 368, 8))) = g
	*I(p.Add(a, v(u(c))+360)) = h
	*I(p.Add(a, v(u(c))+280)) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+272)), 0, 8))) = g
	P = Fn7923(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+368)) = P
	E = 0
	l = *I(p.Add(a, k[39]))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 388, 4))) = E
	*J(p.Add(a, v(u(l))+380)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 230
	*I(p.Add(a, v(u(e))+8)) = 515630
	Q = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(e))) = Q
	Fn58606(m, l+8, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	s = 0
	f = *I(p.Add(a, k[39]))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 356, 1))) = b(s)
	*I(p.Add(a, v(u(f))+352)) = s
	o = 0
	*J(p.Add(a, v(u(f))+328)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(f+336)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(f+341)), 0, 8))) = o
	Fn53123(m, f+328, 56, 515630, 232)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = 0
	d = Fn59055(m, t, 8192, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	w = d + 16
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = x
	n = d + 24
	K = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = K
	*I(p.Add(a, u(w))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = d
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	N = L + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), u(N))
b:
	O = *I(p.Add(a, k[39]))
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 376, 4))) = d
	m.G0 = e + 16
	return
a:
	return
}
func Fn58833(m *base.Module) {
	a := m.M
	var f, A, c, o, q, C, D, r, E, s, t, F, G, K, L, d i
	var l, g, w, x, N, O, P, y, z, Q, R, S, n, T, W, X i
	var Y, Z, aa, ab, ac, ad, ae, af i
	var k, e, ag, ah, ai j
	_, _, _, _, _, _ = C, F, N, Q, ac, ae
	f = 0
	A = m.G0
	c = A - 1168
	m.G0 = c
	o = c + 24
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = f
	q = c + 36
	*I(p.Add(a, u(o))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4))) = f
	*J(p.Add(a, v(u(c))+548)) = k
	*I(p.Add(a, v(u(c))+20)) = q
	C = 28
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
	r = 1
	E = D + r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), u(E))
	s = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = f
	t = c + 580
	*I(p.Add(a, u(s))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 560, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4))) = f
	*J(p.Add(a, v(u(c))+1092)) = k
	*I(p.Add(a, v(u(c))+564)) = t
	F = 572
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4)))))
	K = G + r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4))), u(K))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1108, 4))) = f
	*B(p.Add(a, v(u(c))+1106)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 4))) = f
	L = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if L != 0 {
		goto c
	}
	d = c + 16
	l = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	w = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(l)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	x = c + 580
	*I(p.Add(a, v(u(d))+548)) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = g
	*I(p.Add(a, u(w))) = x
	N = 556
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	P = O + l
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(P))
	*J(p.Add(a, u(d))) = e
	y = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = g
	z = c + 36
	*I(p.Add(a, v(u(d))+4)) = z
	*I(p.Add(a, u(y))) = z
	Q = 12
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	S = R + l
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(S))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1152, 8))) = 21474836480
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = 78
	*I(p.Add(a, v(u(c))+1160)) = 500776
	ag = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, v(u(c))+8)) = ag
	n = 0
	T = Fn53750(m, c+1152, 18514668, 2, n, n, c+8, c+16, n)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 184, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	ah = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, Y, i(184), 8)))))
	Fn57542(m, X+38, ah, c+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn57561(m, c+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	ae = Fn53157(m, c+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	m.G0 = c + 1168
	return
a:
	ab = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ac = Fn53157(m, c+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
b:
	return
}
func Fn58982(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, j, k, l, c, n, o, q, r, s, d, t, w i
	var x, y, z, e, A, B, C, D, E, F, G, H, J, K i
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if f != 9 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4)))
	if b == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if l1 != base.B2i32(u(g+-5) < 3) {
		goto d
	}
	h = *I(p.Add(a, v(u(l0))+384))
	Fn58802(m, h+60, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+392))
	Fn58976(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+392)) = 0
c:
	c = *I(p.Add(a, v(u(l0))+388))
	if c == 0 {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if l1 != base.B2i32(u(n+-5) < 3) {
		goto f
	}
	o = *I(p.Add(a, v(u(l0))+384))
	Fn58802(m, o+84, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+388))
	Fn58976(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+388)) = 0
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 404, 4)))
	if d == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if l1 != base.B2i32(u(t+-5) < 3) {
		goto h
	}
	w = *I(p.Add(a, v(u(l0))+396))
	Fn58802(m, w+60, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+404))
	Fn58976(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+404)) = 0
g:
	e = *I(p.Add(a, v(u(l0))+400))
	if e == 0 {
		goto i
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if l1 != base.B2i32(u(A+-5) < 3) {
		goto j
	}
	B = *I(p.Add(a, v(u(l0))+396))
	Fn58802(m, B+84, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+400))
	Fn58976(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+400)) = 0
i:
	return
j:
	Fn58989(m, 472799, 510481, 2028)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 472915, 510481, 2019)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 472858, 510481, 2009)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 472974, 510481, 1999)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 808915, 510481, 1996)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn59851(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, y, c, b, z, A, k, B, l, C, n, o, e, q, D, r i
	var E, F, s, G, f, t, w, K, L, N, O, x, P, Q, R, S i
	var T, U, V, W, X, Y, d i
	var Z, aa, ab j
	_ = N
	g = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	b = Fn60392(m, 144)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if b == 0 {
		d = g
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = 32
	A = 2
	*H(p.Add(a, v(u(b))+8)) = h(A)
	*I(p.Add(a, u(b))) = 11295544
	*I(p.Add(a, v(u(b))+100)) = b + 68
	*I(p.Add(a, v(u(b))+4)) = 11515044
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 8))) = Z
	k = Fn60621(m, b+116, 24359, 0, 8, c+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4))) = l
	C = *I(p.Add(a, v(u(c))+12))
	if l < C {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if n < 1 {
		goto f
	}
	o = 0
	e = o
	q = o
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(D+e)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 28, 4)))
	s = m.T0[F].(func(*base.Module, i) i)(m, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	f = *I(p.Add(a, v(u(c))+12))
	if 0 < f {
		goto h
	}
	t = 7
i:
	if s != 0 {
		goto j
	}
	w = t
k:
	*I(p.Add(a, v(u(c))+12)) = w
	Fn60631(m, k, s, c+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	x = q + 1
	if n != x {
		e = e + 4
		q = x
		goto g
	}
	P = *I(p.Add(a, v(u(c))+12))
	if 0 < P {
		goto d
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	*I(p.Add(a, v(u(b))+140)) = Q
	d = b
b:
	m.G0 = c + 16
	return d
a:
	return 0
f:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	*I(p.Add(a, v(u(b))+140)) = Y
	d = b
	goto b
c:
	U = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = Fn60537(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn60393(m, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto a
d:
	R = *I(p.Add(a, u(b)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	m.T0[S].(func(*base.Module, i))(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = 0
	goto b
e:
	L = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = Fn60622(m, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto c
h:
	t = f
	goto i
j:
	w = f
	goto k
	goto a
}
func Fn59856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, G, c, q, J, K, L, r, N, s, t, f, O, P, d, e i
	var b, Q, w, R, x, S, y, z, g, k, l, A, C, D, E, F i
	var n, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj j
	_, _, _, _, _, _ = U, W, Z, ab, ad, ag
	o = m.G0
	G = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 2))) = h(G)
	c = 11515044
	*I(p.Add(a, v(u(l0))+4)) = c
	q = 11294792
	*I(p.Add(a, u(l0))) = q
	J = Fn60348(m, l0+4, l1, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	L = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 2))) = h(L)
	*I(p.Add(a, v(u(l0))+72)) = c
	*I(p.Add(a, v(u(l0))+68)) = l4
	*I(p.Add(a, u(l0))) = 11295680
	r = Fn60348(m, l0+72, l2, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	s = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 2))) = h(s)
	*H(p.Add(a, v(u(l0))+140)) = h(s)
	*I(p.Add(a, v(u(l0))+200)) = c
	*I(p.Add(a, v(u(l0))+136)) = c
	t = l0 + 200
	f = l0 + 136
	Fn60339(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	if l3 == 0 {
		goto b
	}
	P = *I(p.Add(a, v(u(l0))+80))
	d = i(*T(p.Add(a, v(u(l0))+76)))
	if d < 0 {
		goto g
	}
	e = d >> 5
h:
	if e == 0 {
		goto b
	}
	b = i(*T(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 2))))
	if d&1 == 0 {
		goto i
	}
	if b&1 == 0 {
		goto c
	}
b:
	W = Fn60348(m, t, r, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	return l0
d:
	return 0
a:
	af = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = q
	ag = Fn60353(m, J)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto d
e:
	Y = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = o
	Z = Fn60353(m, t)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn60353(m, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn60353(m, r)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto a
g:
	e = P
	goto h
c:
	U = Fn60348(m, f, l3, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto e
	}
	goto b
i:
	if b&1 != 0 {
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	if b < 0 {
		goto j
	}
	w = b >> 5
k:
	if e != w {
		goto c
	}
	R = *I(p.Add(a, v(u(l0))+88))
	if d&2 != 0 {
		goto l
	}
	x = R
m:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	if b&2 != 0 {
		goto n
	}
	y = S
o:
	z = e << 1
	g = 0
	if z == g {
		n = g
		goto f
	}
	k = x
	l = y
	A = z
p:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if C != D {
		goto q
	}
	E = 1
	F = A + -1
	if F != 0 {
		k = k + E
		l = l + E
		A = F
		goto p
	}
	n = g
f:
	if n == 0 {
		goto b
	}
	goto c
j:
	w = Q
	goto k
l:
	x = l0 + 78
	goto m
n:
	y = l3 + 6
	goto o
q:
	n = C - D
	goto f
}
func Fn60599(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) {
	a := m.M
	var F, q, b, G, r, s, c, d, e, K, L, N, g, t, w, x i
	var l, O, P, Q, R, S, k, y, U, n, V, o, z, A, B i
	var f, C, D, E j
	_ = O
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if 0 < F {
		goto a
	}
	q = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	r = i(*T(p.Add(a, v(u(b))+4)))
	if r < q {
		goto g
	}
	s = r >> 5
h:
	f = base.I64_extend_i32_s(s)
	if l2 < f {
		goto i
	}
	C = f
j:
	if l2 < 0 {
		goto k
	}
	c = base.I32_wrap_i64(C)
l:
	if l1 < f {
		goto m
	}
	D = f
n:
	if l1 < 0 {
		goto o
	}
	d = base.I32_wrap_i64(D)
p:
	if c < d {
		goto q
	}
	if l3 < f {
		goto r
	}
	E = f
s:
	if l3 < 0 {
		goto t
	}
	e = base.I32_wrap_i64(E)
u:
	if e <= d {
		goto b
	}
	if c <= e {
		goto b
	}
q:
	*I(p.Add(a, u(l5))) = 8
	return
a:
	return
b:
	if l4 == 0 {
		goto v
	}
	K = *I(p.Add(a, u(b)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 20, 4)))
	m.T0[L].(func(*base.Module, i, i, i, i))(m, b, d, c, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if e < d {
		goto w
	}
	g = d
x:
	t = c - d
	if t != 2147483647 {
		goto d
	}
	if 0 < g {
		goto d
	}
	w = i(*H(p.Add(a, v(u(b))+4)))
	if w&1 != 0 {
		goto y
	}
	x = w & 30
z:
	*H(p.Add(a, v(u(b))+4)) = h(x)
	k = g
e:
	y = i(*H(p.Add(a, v(u(b))+4)))
	if y&17 != 0 {
		n = 0
		goto f
	}
	if y&2 == 0 {
		goto A
	}
	n = b + 6
f:
	*I(p.Add(a, v(u(l0))+48)) = n
	if l4 != 0 {
		goto B
	}
	V = *I(p.Add(a, v(u(l0))+44))
	o = V + (c - k)
	*I(p.Add(a, v(u(l0))+28)) = o
	*I(p.Add(a, v(u(l0))+44)) = o
	*J(p.Add(a, v(u(l0))+16)) = base.I64_extend_i32_s(o)
B:
	z = e + c - k
	if k < e {
		goto C
	}
	A = z
D:
	if l4 != 0 {
		goto E
	}
	B = z
F:
	*I(p.Add(a, v(u(l0))+40)) = B
	goto a
g:
	s = G
	goto h
i:
	C = l2
	goto j
k:
	c = q
	goto l
m:
	D = l1
	goto n
o:
	d = 0
	goto p
r:
	E = l3
	goto s
t:
	e = 0
	goto u
v:
	Q = *I(p.Add(a, u(b)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	m.T0[R].(func(*base.Module, i, i, i, i))(m, b, d, c, e)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		k = d
		goto e
	}
c:
	return
w:
	g = c
	goto x
d:
	l = 0
	O = Fn60381(m, b, g, t, l, l, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	k = g
	goto e
y:
	x = 2
	goto z
A:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	n = U
	goto f
C:
	A = e
	goto D
E:
	B = A
	goto F
}
func Fn60908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var H, b, J, h, c, K, L, e, N, O, P, q, r, s, t, d i
	var j, Q, R, f, S, T, U, w, x, y, z, A, k, C, D, V i
	var g, l, n, E, F, W, X, G, Y, Z, aa, o i
	H = m.G0
	b = H - 16
	m.G0 = b
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = J
f:
	if u(l2) <= u(h) {
		goto a
	}
	c = h
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	e = m.T0[L].(func(*base.Module, i, i, i, i) i)(m, l0, b+4, c, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	if O&7 != 0 {
		goto d
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if P&255 == 95 {
		goto d
	}
	q = 0
	if e != 0 {
		goto h
	}
	r = 1
i:
	if 0 < e {
		goto j
	}
	s = r
k:
	t = c + s
	if u(t) < u(l2) {
		c = t
		goto g
	}
	o = q
e:
	m.G0 = b + 16
	return o
a:
	o = 0
	goto e
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = c
	if u(c) < u(l2) {
		goto l
	}
	g = c
	l = c
	n = 0
	E = 0
m:
	F = g - l
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = F
	if l4 == 0 {
		goto n
	}
	W = *I(p.Add(a, base.MemoryEA(m, 0, 14887992, 4)))
	if u(n) < u(W) {
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, 0, 14887996, 4)))
	if u(X) <= u(n) {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = F
	*I(p.Add(a, v(u(b))+8)) = l
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18527588, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 296, 4)))
	Z = Fn52314(m, G, b+8, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z != 0 {
		goto c
	}
n:
	*I(p.Add(a, u(l1))) = g
	o = 1
	goto e
b:
	return 0
h:
	r = q - e
	goto i
j:
	s = e
	goto k
l:
	d = c
	j = 0
o:
	Q = *I(p.Add(a, v(u(l0))+108))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 4)))
	f = m.T0[R].(func(*base.Module, i, i, i, i) i)(m, l0, b+4, d, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = i(*B(p.Add(a, v(u(b))+4)))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	w = base.B2i32(T&7 == 0) & base.B2i32(U != 95)
	if w != 0 {
		C = d
		D = j
		goto p
	}
	x = 1
	y = j + x
	if f != 0 {
		goto q
	}
	z = x
r:
	if 0 < f {
		goto s
	}
	A = z
t:
	k = d + A
	if u(k) < u(l2) {
		d = k
		j = y
		goto o
	}
	C = k
	D = y
p:
	V = *I(p.Add(a, u(l3)))
	g = C
	l = V
	n = D
	E = w
	goto m
q:
	z = 0 - f
	goto r
s:
	A = f
	goto t
c:
	if E != 0 {
		h = g
		goto f
	}
	goto a
	goto a
}
func Fn60966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32 {
	a := m.M
	var N, O, P, r, s, c, j, Q, k, R, t, e, f, w, x, S i
	var T, U, V, g, W, l, X, Y, Z, y, aa, ab, z, ac, n, ad i
	var ae, af, A, ag, B, C, E, F, G, o, ah, ai, aj, ak, al, b i
	var h, H, J, K, am, q, L i
	var an, ao d
	_ = X
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 412, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+l1*68)), 32, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	s = -1
	c = l0 + 104
	j = Fn60964(m, l0, l1, l3, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if j == 0 {
		b = s
		goto b
	}
	k = Fn60964(m, l0, l1, l4, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if k == 0 {
		b = s
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if t == 0 {
		o = k
		goto d
	}
	e = k
	f = j
	w = t
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if x == 0 {
		goto f
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 112, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	g = m.T0[V].(func(*base.Module, i, i, i, i, i) i)(m, r, w, S, x, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if g != 0 {
		l = 0
		goto g
	}
	an = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	l = base.F64_gt(base.F64_abs(base.F64_sub(an, ao)), d(1e-05))
g:
	X = base.B2i32(g < 0)
	if g < 0 {
		goto h
	}
	if l == 0 {
		goto i
	}
h:
	Y = Fn60967(m, l0, l1, l2, f, l5)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 412, 4)))
	ab = *I(p.Add(a, v(u(y))+124))
	z = Fn61020(m, l0, aa+l1*68, l2, Y, ab+l1<<3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if z != 0 {
		b = z
		goto b
	}
i:
	n = 0
	ad = base.B2i32(n < g)
	if (ad|l)&1 == n {
		goto j
	}
	ae = Fn60967(m, l0, l1, l2, e, l5)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	A = Fn61190(m, l0, l1, l2, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if A != 0 {
		b = A
		goto b
	}
j:
	if g < 0 {
		goto k
	}
	B = 16
l:
	C = e + B
	if n < g {
		goto m
	}
	E = 16
n:
	F = f + E
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if G != 0 {
		e = C
		f = F
		w = G
		goto e
	}
	o = C
d:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if ah != 0 {
		goto o
	}
	b = 0
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if h == 0 {
		goto c
	}
	H = h + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = H
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	K = 0
	*I(p.Add(a, u(h))) = K
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = am - H
	if J == K {
		goto c
	}
	q = J
p:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9058(m, q)
	a = m.M
	if L != 0 {
		q = L
		goto p
	}
c:
	return b
a:
	return 0
f:
	ak = Fn60969(m, l0, l1, l2, f, l5)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	b = ak
	goto b
k:
	B = 0
	goto l
m:
	E = 0
	goto n
o:
	ai = Fn60968(m, l0, l1, l2, o, l5)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	b = ai
	goto b
}
func Fn61094(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 4)))
	if b&4 == 0 {
		if b&1 == 0 {
			*I(p.Add(a, v(u(l0))+492)) = 25291
			*I(p.Add(a, v(u(l0))+476)) = 25292
			*I(p.Add(a, v(u(l0))+496)) = 25293
			*I(p.Add(a, v(u(l0))+488)) = 25294
			*I(p.Add(a, v(u(l0))+484)) = 25295
			*I(p.Add(a, v(u(l0))+504)) = 25296
			*I(p.Add(a, v(u(l0))+480)) = 25297
			*I(p.Add(a, v(u(l0))+500)) = 25281
		} else {
			*I(p.Add(a, v(u(l0))+492)) = 25282
			*I(p.Add(a, v(u(l0))+476)) = 25283
			*I(p.Add(a, v(u(l0))+504)) = 25284
			*I(p.Add(a, v(u(l0))+496)) = 25285
			*I(p.Add(a, v(u(l0))+488)) = 25286
			*I(p.Add(a, v(u(l0))+500)) = 25280
			c = *I(p.Add(a, v(u(l0))+272))
			d = *I(p.Add(a, v(u(l0))+316))
			*I(p.Add(a, v(u(l0))+272)) = c + d
			e = *I(p.Add(a, v(u(l0))+312))
			if e == 0 {
				*I(p.Add(a, v(u(l0))+484)) = 25289
				*I(p.Add(a, v(u(l0))+480)) = 25290
			} else {
				*I(p.Add(a, v(u(l0))+480)) = 25287
				*I(p.Add(a, v(u(l0))+484)) = 25288
			}
		}
	} else {
		*I(p.Add(a, v(u(l0))+492)) = 25278
		*I(p.Add(a, v(u(l0))+476)) = 25279
		if b&16384 != 0 {
			if b&1 == 0 {
				*I(p.Add(a, v(u(l0))+500)) = 25281
			} else {
				*I(p.Add(a, v(u(l0))+500)) = 25280
			}
		} else {
			*I(p.Add(a, v(u(l0))+500)) = 0
		}
	}
	*I(p.Add(a, v(u(l0))+512)) = 25253
	*I(p.Add(a, v(u(l0))+508)) = 25254
	if b&32 != 0 {
	} else {
		*I(p.Add(a, v(u(l0))+500)) = 0
	}
	return
}
func Fn61463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, o, q, c, r, s, d, t, b, w, x, y, z, l, A, C i
	var e, f i
	var D, E, g, F, G, n j
	h = 0
	o = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691456, 1))))
	if o != 1 {
		goto c
	}
	q = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(q+544)), 0, 4)))
	if c == 0 {
		f = h
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 436, 1))))
	if r != 1 {
		f = h
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = c
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if s != 1 {
		d = 2
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = 0
	d = 3
d:
	t = i(*B(p.Add(a, k[40])))
	if t != 1 {
		e = d
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 448, 4)))
	if u(b) < u(c+1360) {
		goto e
	}
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18695404, 4)))
	*I(p.Add(a, k[41])) = x + 1
	return w
a:
	return f
b:
	*I(p.Add(a, v(u(l0))+8)) = l1
	*I(p.Add(a, u(l0))) = e
	f = l0
	goto a
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = b
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	E = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 504, 8)))
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = g
	l = 4
	*I(p.Add(a, v(u(b))+24)) = l
	*J(p.Add(a, v(u(b))+16)) = g
	*J(p.Add(a, u(b))) = E
	*I(p.Add(a, v(u(b))+48)) = z
	F = *J(p.Add(a, base.MemoryEA(m, v(u(b+-128)), 0, 8)))
	*J(p.Add(a, v(u(b))+32)) = F
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b+-112)), 0, 4)))
	*I(p.Add(a, v(u(b))+40)) = A
	G = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = G
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2<<2+i(k[42]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4))) = C
	n = *J(p.Add(a, v(u(c))+456))
	*J(p.Add(a, v(u(b))+8)) = n
	*J(p.Add(a, v(u(c))+456)) = n + 1
	*I(p.Add(a, v(u(c))+448)) = b + 136
	*I(p.Add(a, v(u(b))+80)) = 1
	*I(p.Add(a, v(u(b))+76)) = l4
	*I(p.Add(a, v(u(b))+72)) = l3
	e = d | l
	goto b
c:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if y == 1 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = 0
		e = 1
		goto b
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, v(u(l1))+32)) = D + 1
	return 0
}
func Fn61467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, o, q, c, r, s, d, t, b, w, x, y, z, l, A, C i
	var e, f i
	var D, E, g, F, G, n j
	h = 0
	o = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691456, 1))))
	if o != 1 {
		goto c
	}
	q = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(q+544)), 0, 4)))
	if c == 0 {
		f = h
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 436, 1))))
	if r != 1 {
		f = h
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if s != 1 {
		d = 2
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = 0
	d = 3
d:
	t = i(*B(p.Add(a, k[40])))
	if t != 1 {
		e = d
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 448, 4)))
	if u(b) < u(c+1360) {
		goto e
	}
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18695404, 4)))
	*I(p.Add(a, k[41])) = x + 1
	return w
a:
	return f
b:
	*I(p.Add(a, v(u(l0))+12)) = l2
	*I(p.Add(a, v(u(l0))+8)) = l1
	*I(p.Add(a, u(l0))) = e
	f = l0
	goto a
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = b
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	E = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 504, 8)))
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = g
	l = 4
	*I(p.Add(a, v(u(b))+24)) = l
	*J(p.Add(a, v(u(b))+16)) = g
	*J(p.Add(a, u(b))) = E
	*I(p.Add(a, v(u(b))+48)) = z
	F = *J(p.Add(a, base.MemoryEA(m, v(u(b+-128)), 0, 8)))
	*J(p.Add(a, v(u(b))+32)) = F
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b+-112)), 0, 4)))
	*I(p.Add(a, v(u(b))+40)) = A
	G = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = G
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3<<2+i(k[43]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4))) = C
	n = *J(p.Add(a, v(u(c))+456))
	*J(p.Add(a, v(u(b))+8)) = n
	*J(p.Add(a, v(u(c))+456)) = n + 1
	*I(p.Add(a, v(u(c))+448)) = b + 136
	*I(p.Add(a, v(u(b))+80)) = 3
	*I(p.Add(a, v(u(b))+76)) = l5
	*I(p.Add(a, v(u(b))+72)) = l4
	e = d | l
	goto b
c:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if y == 1 {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = 0
		e = 1
		goto b
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, v(u(l1))+32)) = D + 1
	return 0
}
func Fn61946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, S, e, f, T, w, g, o, V, W, X, x, Y, y, z, Z i
	var A, aa, ab, ac, C, ad, D, ae, E, q, F, r, c, s, d, G i
	var J, K, L, j, l, N, O, af, P, ag, ah, n, ai, aj, b, ak i
	var al, am, an, ao, ap, aq, ar, as, Q, at, au, av, aw, ax, t i
	_ = at
	R = 0
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18699112, 4)))
	if S == R {
		goto d
	}
	e = 164
	f = 1
e:
	T = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	g = w + e
	o = g + -8
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if V == T {
		goto f
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	X = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(X+384)), 0, 4)))
	if x != 0 {
		goto g
	}
	y = 0
h:
	if u(y+-1) < u(W) {
		z = 136
		goto i
	}
f:
	z = 128
i:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(w+z+e+-140)), 0, 4)))
	if Z != l1 {
		goto j
	}
	A = g + -140
	aa = *I(p.Add(a, u(o)))
	if aa == 0 {
		q = A
		goto k
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ac = m.G1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ac+384)), 0, 4)))
	if C != 0 {
		goto l
	}
	D = 0
m:
	ae = *I(p.Add(a, u(o)))
	if u(D+-1) < u(ab) {
		goto n
	}
	E = A
o:
	q = E
k:
	if l1 != 0 {
		goto p
	}
	P = 0
q:
	if P == 0 {
		t = f
		goto a
	}
j:
	ag = *I(p.Add(a, k[44]))
	if u(f) < u(ag) {
		e = e + 320
		f = f + 1
		goto e
	}
d:
	ah = 0
	n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ah, i(18701400), 4))), base.Ui32(i(1))))
	ai = *I(p.Add(a, k[44]))
	if u(ai) <= u(n) {
		goto r
	}
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	b = aj + n*320
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	Fn61902(m, b, l0, l1, ak, al, am, 4)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	ao = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 304, 4))) = ao
	ap = 257
	*H(p.Add(a, v(u(b))+4)) = h(ap)
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 18701324, 4)))
	*I(p.Add(a, v(u(b))+20)) = aq + n
	ar = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = ar & 37
	Fn61903(m, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	Q = 1
	at = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701396), 4))), base.Ui32(Q)))
	return n + Q
a:
	return t
g:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 1968, 4)))
	y = Y
	goto h
l:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 1968, 4)))
	D = ad
	goto m
n:
	E = ae
	goto o
p:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if F != 0 {
		goto s
	}
	N = l0
	O = 0
t:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	P = O - af
	goto q
s:
	r = q + 1
	c = l0
	s = l1 + -1
	d = F
u:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if d&255 != G {
		j = c
		l = d
		goto b
	}
	if G == 0 {
		j = c
		l = d
		goto b
	}
	if s == 0 {
		j = c
		l = d
		goto b
	}
	J = 1
	K = c + J
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if L != 0 {
		r = r + J
		c = K
		s = s + -1
		d = L
		goto u
	}
	j = K
	l = 0
b:
	N = j
	O = l & 255
	goto t
r:
	au = 0
	av = i(*B(p.Add(a, k[45])))
	if av != 1 {
		t = au
		goto a
	}
	aw = 0
	ax = *I(p.Add(a, base.MemoryEA(m, 0, 18699116, 4)))
	*I(p.Add(a, k[46])) = ax + 1
	t = aw
	goto a
c:
	return 0
}
func Fn61947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, T, f, g, V, w, h, o, W, X, Y, x, Z, y, z, aa i
	var A, ab, ac, ad, C, ae, D, af, E, q, F, r, d, s, e, G i
	var H, J, K, j, l, L, N, ag, O, ah, ai, n, aj, ak, al, c i
	var am, an, ao, P, Q, ap, R, aq, ar, as, at, au, t i
	_ = aq
	S = 0
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	if T == S {
		goto d
	}
	f = 164
	g = 1
e:
	V = 0
	w = *I(p.Add(a, k[47]))
	h = w + f
	o = h + -8
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if W == V {
		goto f
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Y = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(Y+384)), 0, 4)))
	if x != 0 {
		goto g
	}
	y = 0
h:
	if u(y+-1) < u(X) {
		z = 136
		goto i
	}
f:
	z = 128
i:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(w+z+f+-140)), 0, 4)))
	if aa != l2 {
		goto j
	}
	A = h + -140
	ab = *I(p.Add(a, u(o)))
	if ab == 0 {
		q = A
		goto k
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ad = m.G1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ad+384)), 0, 4)))
	if C != 0 {
		goto l
	}
	D = 0
m:
	af = *I(p.Add(a, u(o)))
	if u(D+-1) < u(ac) {
		goto n
	}
	E = A
o:
	q = E
k:
	if l2 != 0 {
		goto p
	}
	O = 0
q:
	if O == 0 {
		t = g
		goto a
	}
j:
	ah = *I(p.Add(a, k[48]))
	if u(g) < u(ah) {
		f = f + 256
		g = g + 1
		goto e
	}
d:
	ai = 0
	n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ai, i(18701408), 4))), base.Ui32(i(1))))
	aj = *I(p.Add(a, k[48]))
	if u(aj) <= u(n) {
		goto r
	}
	ak = 0
	al = *I(p.Add(a, k[47]))
	c = al + n<<8
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	Fn61902(m, c, l0, l2, am, ak, an, 6)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = l1
	P = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = P & 44
	Q = i(u(P)>>3) & 1
	*B(p.Add(a, v(u(c))+5)) = b(Q)
	*B(p.Add(a, v(u(c))+4)) = b(Q)
	Fn61903(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	R = 1
	aq = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701404), 4))), base.Ui32(R)))
	return n + R
a:
	return t
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 1968, 4)))
	y = Z
	goto h
l:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 1968, 4)))
	D = ae
	goto m
n:
	E = af
	goto o
p:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if F != 0 {
		goto s
	}
	L = l0
	N = 0
t:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	O = N - ag
	goto q
s:
	r = q + 1
	d = l0
	s = l2 + -1
	e = F
u:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if e&255 != G {
		j = d
		l = e
		goto b
	}
	if G == 0 {
		j = d
		l = e
		goto b
	}
	if s == 0 {
		j = d
		l = e
		goto b
	}
	H = 1
	J = d + H
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if K != 0 {
		r = r + H
		d = J
		s = s + -1
		e = K
		goto u
	}
	j = J
	l = 0
b:
	L = j
	N = l & 255
	goto t
r:
	ar = 0
	as = i(*B(p.Add(a, k[45])))
	if as != 1 {
		t = ar
		goto a
	}
	at = 0
	au = *I(p.Add(a, k[49]))
	*I(p.Add(a, k[49])) = au + 1
	t = at
	goto a
c:
	return 0
}
func Fn61948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, T, f, g, V, x, h, o, W, X, Y, y, Z, z, A, aa i
	var C, ab, ac, ad, D, ae, E, af, F, q, G, r, d, s, e, H i
	var J, K, L, j, l, N, O, ag, P, ah, ai, n, aj, ak, al, c i
	var am, an, ao, t, Q, ap, R, aq, ar, as, at, au, w i
	_ = aq
	S = 0
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if T == S {
		goto d
	}
	f = 164
	g = 1
e:
	V = 0
	x = *I(p.Add(a, k[50]))
	h = x + f
	o = h + -8
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if W == V {
		goto f
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Y = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(Y+384)), 0, 4)))
	if y != 0 {
		goto g
	}
	z = 0
h:
	if u(z+-1) < u(X) {
		A = 136
		goto i
	}
f:
	A = 128
i:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(x+A+f+-140)), 0, 4)))
	if aa != l1 {
		goto j
	}
	C = h + -140
	ab = *I(p.Add(a, u(o)))
	if ab == 0 {
		q = C
		goto k
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ad = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ad+384)), 0, 4)))
	if D != 0 {
		goto l
	}
	E = 0
m:
	af = *I(p.Add(a, u(o)))
	if u(E+-1) < u(ac) {
		goto n
	}
	F = C
o:
	q = F
k:
	if l1 != 0 {
		goto p
	}
	P = 0
q:
	if P == 0 {
		w = g
		goto a
	}
j:
	ah = *I(p.Add(a, k[51]))
	if u(g) < u(ah) {
		f = f + 192
		g = g + 1
		goto e
	}
d:
	ai = 0
	n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ai, i(18701416), 4))), base.Ui32(i(1))))
	aj = *I(p.Add(a, k[51]))
	if u(aj) <= u(n) {
		goto r
	}
	ak = 0
	al = *I(p.Add(a, k[50]))
	c = al + n*192
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	Fn61902(m, c, l0, l1, am, ak, an, 7)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = n
	t = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = t & 24614
	Q = 0
	*B(p.Add(a, v(u(c))+5)) = b(base.B2i32(t&16384 == Q))
	*B(p.Add(a, v(u(c))+4)) = b(base.B2i32(t&8192 == Q))
	Fn61903(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	R = 1
	aq = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701412), 4))), base.Ui32(R)))
	return n + R
a:
	return w
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 1968, 4)))
	z = Z
	goto h
l:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 1968, 4)))
	E = ae
	goto m
n:
	F = af
	goto o
p:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if G != 0 {
		goto s
	}
	N = l0
	O = 0
t:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	P = O - ag
	goto q
s:
	r = q + 1
	d = l0
	s = l1 + -1
	e = G
u:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if e&255 != H {
		j = d
		l = e
		goto b
	}
	if H == 0 {
		j = d
		l = e
		goto b
	}
	if s == 0 {
		j = d
		l = e
		goto b
	}
	J = 1
	K = d + J
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if L != 0 {
		r = r + J
		d = K
		s = s + -1
		e = L
		goto u
	}
	j = K
	l = 0
b:
	N = j
	O = l & 255
	goto t
r:
	ar = 0
	as = i(*B(p.Add(a, k[45])))
	if as != 1 {
		w = ar
		goto a
	}
	at = 0
	au = *I(p.Add(a, k[52]))
	*I(p.Add(a, k[52])) = au + 1
	w = at
	goto a
c:
	return 0
}
func Fn61949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, T, e, f, V, w, g, o, W, X, Y, x, Z, y, z, aa i
	var A, ab, ac, ad, C, ae, D, af, E, q, F, r, c, s, d, G i
	var J, K, L, j, l, N, O, ag, P, ah, ai, n, aj, ak, b, al i
	var am, an, ao, Q, ap, aq, ar, R, as, at, au, av, aw, t i
	_ = as
	S = 0
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18699128, 4)))
	if T == S {
		goto d
	}
	e = 164
	f = 1
e:
	V = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	g = w + e
	o = g + -8
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if W == V {
		goto f
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Y = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(Y+384)), 0, 4)))
	if x != 0 {
		goto g
	}
	y = 0
h:
	if u(y+-1) < u(X) {
		z = 136
		goto i
	}
f:
	z = 128
i:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(w+z+e+-140)), 0, 4)))
	if aa != l1 {
		goto j
	}
	A = g + -140
	ab = *I(p.Add(a, u(o)))
	if ab == 0 {
		q = A
		goto k
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ad = m.G1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ad+384)), 0, 4)))
	if C != 0 {
		goto l
	}
	D = 0
m:
	af = *I(p.Add(a, u(o)))
	if u(D+-1) < u(ac) {
		goto n
	}
	E = A
o:
	q = E
k:
	if l1 != 0 {
		goto p
	}
	P = 0
q:
	if P == 0 {
		t = f
		goto a
	}
j:
	ah = *I(p.Add(a, k[53]))
	if u(f) < u(ah) {
		e = e + 320
		f = f + 1
		goto e
	}
d:
	ai = 0
	n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ai, i(18701424), 4))), base.Ui32(i(1))))
	aj = *I(p.Add(a, k[53]))
	if u(aj) <= u(n) {
		goto r
	}
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	b = ak + n*320
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	Fn61902(m, b, l0, l1, al, am, an, 9)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	Q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 296, 4))) = Q
	*H(p.Add(a, v(u(b))+4)) = h(Q)
	ap = *I(p.Add(a, k[54]))
	*I(p.Add(a, v(u(b))+20)) = ap + n
	aq = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = aq & 101
	Fn61903(m, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	R = 1
	as = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701420), 4))), base.Ui32(R)))
	return n + R
a:
	return t
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 1968, 4)))
	y = Z
	goto h
l:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 1968, 4)))
	D = ae
	goto m
n:
	E = af
	goto o
p:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if F != 0 {
		goto s
	}
	N = l0
	O = 0
t:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	P = O - ag
	goto q
s:
	r = q + 1
	c = l0
	s = l1 + -1
	d = F
u:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if d&255 != G {
		j = c
		l = d
		goto b
	}
	if G == 0 {
		j = c
		l = d
		goto b
	}
	if s == 0 {
		j = c
		l = d
		goto b
	}
	J = 1
	K = c + J
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if L != 0 {
		r = r + J
		c = K
		s = s + -1
		d = L
		goto u
	}
	j = K
	l = 0
b:
	N = j
	O = l & 255
	goto t
r:
	at = 0
	au = i(*B(p.Add(a, k[45])))
	if au != 1 {
		t = at
		goto a
	}
	av = 0
	aw = *I(p.Add(a, base.MemoryEA(m, 0, 18699132, 4)))
	*I(p.Add(a, k[55])) = aw + 1
	t = av
	goto a
c:
	return 0
}
func Fn62104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, F, G, c, k, H, o, l, q, J, K, n, L, r, e, N i
	var d, g, s, h, t, j, w, O, x, P, Q, R, S, T, y, z i
	var V, W, X, Y, A, Z, C, D, f i
	E = l3
	F = l4
	G = m.G0
	c = G - 16
	m.G0 = c
	k = 128
	H = m.G1
	o = H + 544
	l = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if l == 0 {
		f = k
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 476, 4)))
	if q != 0 {
		r = q
		goto f
	}
	J = 0
	K = i(*B(p.Add(a, base.MemoryEA(m, 0, 18711120, 1))))
	if K == J {
		f = k
		goto a
	}
	n = Fn52043(m, 18711016)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l))+476)) = n
	if n == 0 {
		f = k
		goto a
	}
	r = n
f:
	e = Fn62105(m, 18528096, c, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = e
	if e != 0 {
		goto g
	}
	f = 135
a:
	m.G0 = c + 16
	return f
b:
	return 0
g:
	d = e + 4
	if d == l0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if 95 < u(g+-1) {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4))) = g
	if g == 0 {
		goto c
	}
	base.MemoryCopy(m, d, l0, g)
c:
	s = e + 104
	if s == l1 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 256, 4)))
	if 254 < u(h+-1) {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 356, 4))) = h
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, s, l1, h)
d:
	t = e + 364
	if t == l2 {
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if 95 < u(j+-1) {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 456, 4))) = j
	if j == 0 {
		goto e
	}
	base.MemoryCopy(m, t, l2, j)
k:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 465, 1))) = b(F)
	*B(p.Add(a, v(u(e))+464)) = b(E)
	w = Fn52057(m, 18710996, r, c+4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if w != 0 {
		goto l
	}
	x = *I(p.Add(a, u(o)))
	if x == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = x
	*I(p.Add(a, v(u(c))+8)) = 11541288
	Fn61628(m, 18540956, c+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
m:
	Q = *I(p.Add(a, v(u(c))+4))
	R = *I(p.Add(a, u(c)))
	S = R&-4 + 6
	T = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, Q, i(0), 4))), u(S))
	f = T
	goto a
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4))) = 0
	goto c
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 356, 4))) = 0
	goto d
e:
	goto k
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 456, 4))) = 0
	goto e
l:
	y = *I(p.Add(a, v(u(c))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 468, 4)))
	V = *I(p.Add(a, u(c)))
	W = V & -4
	X = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4))), u(W))
	Y = base.AtomicLoad32_8u(m, z, X)
	if Y != 1 {
		goto n
	}
	A = 0
	base.AtomicStore32_8(m, z, A, A)
n:
	Z = base.AtomicLoad32_8u(m, i(0), i(18528101))
	if Z != 1 {
		goto o
	}
	C = 0
	base.AtomicStore32_8(m, C, i(18528101), C)
o:
	if 0 < w {
		goto p
	}
	D = 128
q:
	f = D
	goto a
p:
	D = 121
	goto q
}
func Fn62109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, c, l, E, r, n, s, F, G, o, H, f, e, d, g, t i
	var h, w, j, x, J, q, K, L, y, N, O, P, Q, z, R, A i
	var S, C, T, k i
	_ = K
	D = m.G0
	c = D - 480
	m.G0 = c
	l = 128
	E = m.G1
	r = E + 544
	n = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if n == 0 {
		k = l
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 476, 4)))
	if s != 0 {
		f = s
		goto g
	}
	F = 0
	G = i(*B(p.Add(a, base.MemoryEA(m, 0, 18711120, 1))))
	if G == F {
		k = l
		goto b
	}
	o = Fn52043(m, 18711016)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, v(u(n))+476)) = o
	if o == 0 {
		k = l
		goto b
	}
	f = o
g:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 368, 4))) = e
	*B(p.Add(a, v(u(c))+12)) = b(e)
	*I(p.Add(a, v(u(c))+108)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 468, 4))) = e
	*B(p.Add(a, v(u(c))+112)) = b(e)
	*B(p.Add(a, v(u(c))+372)) = b(e)
	d = c + 12
	if d == l0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if 95 < u(g+-1) {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4))) = g
	if g == 0 {
		goto c
	}
	base.MemoryCopy(m, d, l0, g)
c:
	t = c + 112
	if t == l1 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 256, 4)))
	if 254 < u(h+-1) {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 356, 4))) = h
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, t, l1, h)
d:
	w = c + 372
	if w == l2 {
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if 95 < u(j+-1) {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 456, 4))) = j
	if j == 0 {
		goto e
	}
	base.MemoryCopy(m, w, l2, j)
k:
	x = Fn52062(m, 18710996, f, c+12, 460)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if u(x) < 2 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	K = Fn52061(m, 18710996, f, c+12, 460)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 468, 4)))
	N = 0
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4)))))
	P = O & -4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4))), u(P))
	Q = base.AtomicLoad32_8u(m, y, N)
	if Q != 1 {
		goto l
	}
	z = 0
	base.AtomicStore32_8(m, y, z, z)
l:
	R = base.AtomicLoad32_8u(m, i(0), i(18528101))
	if R != 1 {
		goto f
	}
	A = 0
	base.AtomicStore32_8(m, A, i(18528101), A)
f:
	S = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(8), 4))), u(S))
	C = *I(p.Add(a, u(r)))
	if C == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 4))) = C
	*I(p.Add(a, v(u(c))+472)) = 11541288
	Fn61628(m, 18540956, c+472)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
m:
	k = 0
b:
	m.G0 = c + 480
	return k
a:
	return 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4))) = 0
	goto c
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 356, 4))) = 0
	goto d
e:
	goto k
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 456, 4))) = 0
	goto e
}
func Fn62748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, b, n, g, K, L, N, o, O, q, r, s, P, Q, t, R i
	var w, x, S, T, c, V, y, W, d, z, X, Y, h i
	var Z, k, A, aa, ab, ac, ad, C, ae, D, l, E, F, e, G, af j
	var f j
	H = m.G0
	b = H - 48
	m.G0 = b
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(464), 4)))))
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 504, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = Z
	g = l2 + 24
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 156, 4)))
	if K != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = g
b:
	x = 128
f:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g+x)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = S
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = k
	*I(p.Add(a, v(u(b))+8)) = 11545108
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = k
	*J(p.Add(a, v(u(b))+32)) = -1
	T = *I(p.Add(a, v(u(l2))+20))
	*I(p.Add(a, v(u(b))+12)) = T
	c = b + 8
	V = i(*B(p.Add(a, v(u(l1))+2)))
	if V != 1 {
		goto a
	}
	y = *I(p.Add(a, v(u(l1))+12))
	if y == 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = y + W<<5
	A = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	if A == 0 {
		goto a
	}
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = aa + A
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, v(u(c))+16)) = ab + ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	if v(ad) <= v(C) {
		goto g
	}
	*J(p.Add(a, v(u(c))+24)) = C
g:
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	if v(D) <= v(ae) {
		goto a
	}
	*J(p.Add(a, v(u(c))+32)) = D
a:
	z = 134
	if n&3 != 2 {
		h = z
		goto c
	}
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(464), 4)))))
	if n != X {
		h = z
		goto c
	}
	l = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = l
	if l == 0 {
		goto d
	}
	E = *J(p.Add(a, v(u(b))+32))
	F = *J(p.Add(a, v(u(b))+40))
	if v(F) < v(E) {
		goto d
	}
	Y = *I(p.Add(a, v(u(l0))+12))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = e * F
	*J(p.Add(a, v(u(l0))+56)) = e * E
	G = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(l0))+48)) = e * G
	af = base.I64_div_u_s(G, l)
	*J(p.Add(a, v(u(l0))+64)) = e * af
h:
	h = 0
c:
	m.G0 = b + 48
	return h
e:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 164, 4)))
	N = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(N+384)), 0, 4)))
	if o != 0 {
		goto i
	}
	q = 0
j:
	r = *I(p.Add(a, v(u(l2))+156))
	if u(q+-1) < u(L) {
		goto k
	}
	s = g
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = s
	if r == 0 {
		goto b
	}
	P = *I(p.Add(a, v(u(l2))+164))
	Q = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(Q+384)), 0, 4)))
	if t != 0 {
		goto m
	}
	w = 0
n:
	if u(w+-1) < u(P) {
		x = 136
		goto f
	}
	goto b
i:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1968, 4)))
	q = O
	goto j
k:
	s = r
	goto l
m:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1968, 4)))
	w = R
	goto n
d:
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = f
	goto h
}
func Fn62889(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, P, Q, g, h, A, R, S, k, T, C, V, l, W, X, D i
	var b, Y, E, d, F, n, Z, aa, ab, o, c, ac, q, ad, r, s i
	var G, ae, af, ag, H, t, ah, ai, K, w, x, aj, ak, al, am, an i
	var ao, ap, y, L, aq, z, ar, as, at, N, au i
	var e, O j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4)))
	*I(p.Add(a, v(u(l0))+264)) = f
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4)))
	*I(p.Add(a, v(u(l0))+268)) = P
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(Q) <= u(f) {
		goto c
	}
	g = f
g:
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(g)>>6)&67108860, i(18574988), 4)))))
	if h == 0 {
		goto c
	}
	A = g & 255
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(72), 4)))))
	if u(R) <= u(A) {
		goto c
	}
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(68), 4)))))
	k = S + A*3904
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(464), 4)))))
	if T&3 != 2 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if V == 0 {
		goto h
	}
	l = C + 40
	e = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 504, 8)))
	W = base.B2i32(e == 0)
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	if X != 1 {
		goto i
	}
	b = W ^ 1
d:
	Y = *I(p.Add(a, v(u(l))+8))
	switch Y {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	default:
		E = 0
	}
o:
	d = E
b:
	if d == 0 {
		goto a
	}
h:
	F = *I(p.Add(a, v(u(l0))+268))
	if F == 0 {
		goto a
	}
	n = F
p:
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701412), 4)))))
	if u(Z) < u(n) {
		goto a
	}
	aa = 0
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 18701344, 4)))
	o = ab + n*192
	c = o + -192
	if c == aa {
		goto a
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+-184)), 0, 1))))
	if ac&2 != 0 {
		goto e
	}
	q = *I(p.Add(a, v(u(l0))+280))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if u(ad) < 2 {
		goto q
	}
	r = q + 64
	s = o + -168
	G = 128
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	if ae != 0 {
		goto r
	}
	w = G
	x = s
f:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s+w)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 656, 4)))
	al = i(*B(p.Add(a, v(u(r))+12)))
	am = *I(p.Add(a, v(u(r))+8))
	an = Fn63386(m, 0, x, aj, q+77, ak, al, am)
	a = m.M
	if an == 0 {
		goto e
	}
q:
	ao = Fn62886(m, l0, k, c)
	a = m.M
	if ao == 0 {
		goto s
	}
e:
	ap = *I(p.Add(a, v(u(l0))+268))
	y = ap + 1
	*I(p.Add(a, v(u(l0))+268)) = y
	if y != 0 {
		n = y
		goto p
	}
a:
	L = 1
	*I(p.Add(a, v(u(l0))+268)) = L
	aq = *I(p.Add(a, v(u(l0))+264))
	z = aq + L
	*I(p.Add(a, v(u(l0))+264)) = z
	ar = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if !(u(ar) <= u(z)) {
		g = z
		goto g
	}
c:
	N = 1
	*I(p.Add(a, v(u(l0))+268)) = N
	au = *I(p.Add(a, v(u(l0))+264))
	*I(p.Add(a, v(u(l0))+264)) = au + N
	return 137
s:
	as = *I(p.Add(a, v(u(l0))+264))
	*I(p.Add(a, v(u(l0))+272)) = as
	at = *I(p.Add(a, v(u(l0))+268))
	*I(p.Add(a, v(u(l0))+276)) = at + 1
	return 0
i:
	D = -1
	if e == 0 {
		b = D
		goto d
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	if v(e) < v(O) {
		b = D
		goto d
	}
	b = base.B2i32(v(O) < v(e))
	goto d
m:
	E = base.B2i32(0 < b)
	goto o
n:
	d = i(u(b) >> 31)
	goto b
l:
	d = base.B2i32(b < 1)
	goto b
k:
	d = base.B2i32(-1 < b)
	goto b
j:
	d = base.B2i32(b == 0)
	goto b
r:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	ag = Fn27273(m)
	a = m.M
	H = *I(p.Add(a, v(u(c))+156))
	if u(ag+-1) < u(af) {
		goto t
	}
	t = s
u:
	if H == 0 {
		w = G
		x = t
		goto f
	}
	ah = *I(p.Add(a, v(u(c))+164))
	ai = Fn27273(m)
	a = m.M
	if u(ai+-1) < u(ah) {
		goto v
	}
	K = 128
w:
	w = K
	x = t
	goto f
t:
	t = H
	goto u
v:
	K = 136
	goto w
}
func Fn63370(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a, c, d, e, f i
	var g j
	_ = e
	switch l1 {
	case 0:
		a = l0
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 9:
		goto j
	case 10:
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
	case 18:
		goto s
	case 19:
		goto t
	case 20:
		goto u
	case 21:
		goto v
	case 22:
		goto w
	case 23:
		goto x
	case 24:
		goto y
	case 25:
		goto z
	case 26:
		goto A
	case 27:
		goto B
	default:
	}
C:
	return
a:
	g = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8)))
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 32, 4)))
	e = m.T0[d].(func(*base.Module, i, j, i) i)(m, l2, g, 1)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto D
	}
	goto C
B:
	a = l0 + 216
	goto a
A:
	a = l0 + 208
	goto a
z:
	a = l0 + 200
	goto a
y:
	a = l0 + 192
	goto a
x:
	a = l0 + 184
	goto a
w:
	a = l0 + 176
	goto a
v:
	a = l0 + 168
	goto a
u:
	a = l0 + 160
	goto a
t:
	a = l0 + 152
	goto a
s:
	a = l0 + 144
	goto a
r:
	a = l0 + 136
	goto a
q:
	a = l0 + 128
	goto a
p:
	a = l0 + 120
	goto a
o:
	a = l0 + 112
	goto a
n:
	a = l0 + 104
	goto a
m:
	a = l0 + 96
	goto a
l:
	a = l0 + 88
	goto a
k:
	a = l0 + 80
	goto a
j:
	a = l0 + 72
	goto a
i:
	a = l0 + 56
	goto a
h:
	a = l0 + 48
	goto a
g:
	a = l0 + 40
	goto a
f:
	a = l0 + 64
	goto a
e:
	a = l0 + 32
	goto a
d:
	a = l0 + 24
	goto a
c:
	a = l0 + 16
	goto a
b:
	a = l0 + 8
	goto a
D:
	return
}
func Fn63537(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, b, g, c, G, H, K, h, L, k, l, n, N, O, o, P i
	var q, r, Q, R, s, S, t, T, w, V, W, X, Y, x, Z, aa i
	var ab, y, z, A, ac, C, d, D, ad, E, e, f i
	var ae j
	F = m.G0
	b = F - 64
	m.G0 = b
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(464), 4)))))
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 504, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = ae
	c = l2 + 24
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 156, 4)))
	if G != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = c
a:
	r = 128
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11545308
	R = *I(p.Add(a, v(u(l2))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = R
	s = b + 8
	base.MemoryFill(m, s, i(0), i(56))
	S = i(*B(p.Add(a, u(l1))))
	if S != 1 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 3840, 4)))
	if t == 0 {
		goto b
	}
	T = *I(p.Add(a, v(u(b))+4))
	Fn61604(m, t+T*36, b+8)
	a = m.M
b:
	w = 134
	if g&3 != 2 {
		f = w
		goto c
	}
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(464), 4)))))
	if g != V {
		f = w
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	X = *I(p.Add(a, v(u(b))+8))
	Y = *I(p.Add(a, v(u(b))+12))
	x = X - Y
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = W + x
	Z = *I(p.Add(a, v(u(b))+32))
	aa = *I(p.Add(a, v(u(b))+16))
	ab = *I(p.Add(a, v(u(b))+20))
	y = aa - ab
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = Z + y
	z = 0
	A = *I(p.Add(a, v(u(b))+28))
	ac = *I(p.Add(a, v(u(b))+40))
	C = A - ac
	if u(A) < u(C) {
		goto f
	}
	d = C
g:
	*I(p.Add(a, v(u(b))+28)) = d
	*I(p.Add(a, v(u(b))+48)) = x - d
	D = *I(p.Add(a, v(u(b))+36))
	ad = *I(p.Add(a, v(u(b))+44))
	E = D - ad
	if u(D) < u(E) {
		goto h
	}
	e = E
i:
	*I(p.Add(a, v(u(b))+36)) = e
	*I(p.Add(a, v(u(b))+56)) = y - e
	base.MemoryCopy(m, l0+40, s, i(56))
	f = z
c:
	m.G0 = b + 64
	return f
d:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 164, 4)))
	K = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(K+384)), 0, 4)))
	if h != 0 {
		goto j
	}
	k = 0
k:
	l = *I(p.Add(a, v(u(l2))+156))
	if u(k+-1) < u(H) {
		goto l
	}
	n = c
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = n
	if l == 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l2))+164))
	O = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(O+384)), 0, 4)))
	if o != 0 {
		goto n
	}
	q = 0
o:
	if u(q+-1) < u(N) {
		r = 136
		goto e
	}
	goto a
j:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1968, 4)))
	k = L
	goto k
l:
	n = l
	goto m
n:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1968, 4)))
	q = P
	goto o
f:
	d = z
	goto g
h:
	e = 0
	goto i
}
func Fn64552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, g, e, h, D, j, E, o, b, l, c, q, f, N, r, O i
	var P, Q, R, F, S, G, H, s, J, T, U, K, V, W, X, Y i
	var Z, t, w, x, y, z, A, n, C, aa, ab, ac, ad, d i
	_ = Q
	L = m.G0
	g = L - 16
	m.G0 = g
	if 1 <= l2 {
		goto e
	}
	d = 0
a:
	m.G0 = g + 16
	return d
e:
	e = l1 + l2
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	D = 0
	j = 1
	E = l1
	o = l1
f:
	b = o
	l = D
	c = E
	q = o
g:
	f = Fn65626(m, h, b, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if f == 0 {
		y = b
		z = l
		A = j
		n = c
		goto c
	}
	r = b + f
	if u(e) < u(r) {
		y = b
		z = l
		A = j
		n = c
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 108, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 40, 4)))
	Q = m.T0[P].(func(*base.Module, i, i, i, i) i)(m, h, g+12, b, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if f != 1 {
		goto d
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if F == 32 {
		goto h
	}
	if F == 95 {
		goto d
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if S&7 != 0 {
		goto d
	}
h:
	G = 1
	H = 0
	s = b + G
	if u(s) < u(e) {
		b = s
		l = H
		c = s
		q = q + G
		goto g
	}
	d = H
	goto a
c:
	C = 0
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if 1 < u(aa+-1) {
		d = C
		goto a
	}
	if z < 1 {
		d = C
		goto a
	}
	if A&1 == 0 {
		d = C
		goto a
	}
	ab = *I(p.Add(a, v(u(l0))+4))
	ac = m.T0[ab].(func(*base.Module, i, i, i, i) i)(m, l0, n, y-n, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	d = ac
	goto a
i:
	y = b + f
	z = t
	A = w
	n = x
	goto c
j:
	J = l + 1
	T = *I(p.Add(a, base.MemoryEA(m, 0, 23987724, 4)))
	if J != T {
		t = J
		w = j
		x = c
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4))) = c - l1
	U = *I(p.Add(a, v(u(l0))+4))
	K = m.T0[U].(func(*base.Module, i, i, i, i) i)(m, l0, c, f-c+q, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if K != 0 {
		d = K
		goto a
	}
	W = Fn65626(m, h, c, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = 0
	Z = *I(p.Add(a, k[56]))
	t = Z + -1
	w = Y
	x = c + W
k:
	if u(r) < u(e) {
		D = t
		j = w
		E = x
		o = r
		goto f
	}
	goto i
b:
	return 0
d:
	goto j
}
func Fn64717(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var w, d, f, x, c, y, k, n, z, o, A, C, D, E, F, G i
	var H, K, q, r, l, g, L, h, s, N, t, e i
	var O j
	_ = E
	w = m.G0
	d = w - 208
	m.G0 = d
	f = 1
	if l1 == 0 {
		e = f
		goto a
	}
	if l2 == 0 {
		e = f
		goto a
	}
	x = Fn9478(m, l1)
	a = m.M
	if v(base.I64_extend_i32_u(x)) < v(l2) {
		e = f
		goto a
	}
	c = Fn9014(m, 24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))) = b(k)
	*I(p.Add(a, v(u(c))+16)) = k
	*I(p.Add(a, v(u(c))+12)) = 15060140
	*I(p.Add(a, v(u(c))+8)) = k
	*J(p.Add(a, u(c))) = 1
	base.MemoryFill(m, d+12, i(0), i(196))
	n = Fn52009(m, l3, 32, 0, d+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if n != 0 {
		goto d
	}
	r = 20
e:
	l = r
f:
	g = c + l
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if L != 1 {
		goto g
	}
	h = 0
	*B(p.Add(a, u(g))) = b(h)
	*I(p.Add(a, base.MemoryEA(m, v(u(g+-4)), 0, 4))) = h
	s = g + -16
	N = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9058(m, N)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(g+-12)), 0, 4))) = h
	*I(p.Add(a, u(s))) = h
g:
	t = l + -20
	if t != 0 {
		l = t
		goto f
	}
h:
	Fn9019(m, c)
	a = m.M
	e = f
a:
	m.G0 = d + 208
	return e
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = o
	e = 0
	goto a
j:
	if A == 0 {
		goto i
	}
	q = *I(p.Add(a, u(c)))
	if q == 0 {
		goto h
	}
	r = q * 20
	goto e
b:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto j
c:
	D = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	if D == 0 {
		goto m
	}
	m.ExcPending = 1
	goto b
d:
	o = c + 4
	A = Fn28756(m, o, l1, base.I32_wrap_i64(l2), n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	goto l
m:
	m.G0 = d
	E = Fn9042(m, i(O))
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	Fn52473(m, 234061)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	e = f
	goto a
k:
	return 0
}
func Fn64735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, c, e, z, k, d, A, C, D, E, F, G, l, n, f, H i
	var o, q, K, h, L, r, N, O, s, P, Q, R, g, S, t, T i
	var U, V, W, w, X, x i
	var Y, Z, aa j
	_ = D
	y = m.G0
	c = y - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 0
	e = Fn9014(m, 24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 1))) = b(k)
	*I(p.Add(a, v(u(e))+16)) = k
	*I(p.Add(a, v(u(e))+12)) = 15060140
	*I(p.Add(a, v(u(e))+8)) = k
	*J(p.Add(a, u(e))) = 1
	d = e + 4
	*I(p.Add(a, v(u(c))+28)) = d
	Fn28772(m, c+8, l0, l1, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	g = c + 8
	if g == d {
		goto c
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if S != 1 {
		goto d
	}
	t = 0
	*I(p.Add(a, v(u(d))+12)) = t
	*B(p.Add(a, v(u(d))+16)) = b(t)
	T = *I(p.Add(a, u(d)))
	Fn9058(m, T)
	a = m.M
	*J(p.Add(a, u(d))) = 0
d:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	*B(p.Add(a, v(u(d))+16)) = b(U)
	Z = *J(p.Add(a, u(g)))
	*J(p.Add(a, u(d))) = Z
	aa = *J(p.Add(a, v(u(g))+8))
	*J(p.Add(a, v(u(d))+8)) = aa
	V = 0
	*B(p.Add(a, v(u(g))+16)) = b(V)
c:
	W = i(*B(p.Add(a, v(u(c))+24)))
	if W != 1 {
		goto e
	}
	w = 0
	*I(p.Add(a, v(u(c))+20)) = w
	*B(p.Add(a, v(u(c))+24)) = b(w)
	X = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, X)
	a = m.M
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = d
	x = 0
f:
	m.G0 = c + 32
	return x
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	if C != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	D = Fn9042(m, i(Y))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if F == 0 {
		goto h
	}
	G = *I(p.Add(a, v(u(c))+28))
	l = G + -4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		goto i
	}
	f = n * 20
j:
	H = *I(p.Add(a, v(u(c))+28))
	o = H + f
	q = o + -4
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if K != 1 {
		goto k
	}
	h = 0
	*B(p.Add(a, u(q))) = b(h)
	L = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(L+f+-8)), 0, 4))) = h
	r = o + -20
	N = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9058(m, N)
	a = m.M
	*I(p.Add(a, u(r))) = h
	O = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(O+f+-16)), 0, 4))) = h
k:
	s = f + -20
	if s != 0 {
		f = s
		goto j
	}
i:
	Fn9019(m, l)
	a = m.M
h:
	Fn52473(m, 202991)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	x = 1
	goto f
g:
	return 0
}
func Fn64949(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, q, r, s, t, w, x, y, c, z, A, B, d, C, D, E i
	var e, F, G, H, f, J, K, L, g, N, O, P, h, Q, R, S i
	var j, T, U, V, k, W, X, Y, l, Z, aa, ab, n, ac, ad, ae i
	var o, af, ag, ah i
	_, _, _, _, _, _, _, _, _, _, _, _ = x, A, D, G, K, O, R, U, X, aa, ad, ag
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	m.T0[r].(func(*base.Module, i))(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, t)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == 0 {
		goto f
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f == 0 {
		goto g
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	K = m.T0[J].(func(*base.Module, i) i)(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if g == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
h:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if h == 0 {
		goto i
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
i:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if j == 0 {
		goto j
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, j)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
j:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if k == 0 {
		goto k
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	X = m.T0[W].(func(*base.Module, i) i)(m, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
k:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if l == 0 {
		goto l
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, l)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
l:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if n == 0 {
		goto m
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	ad = m.T0[ac].(func(*base.Module, i) i)(m, n)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
m:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if o == 0 {
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, o)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn65381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var t, K, L, l, h, c, n, e, f, g, o, w, N, O, P, x i
	var j, y, Q, R, z, A, C, q, D, d, k, E, F, r, s, G i
	var H, J i
	if l2 != 0 {
		goto d
	}
	d = l7
	k = l8
a:
	E = d - l7
	*I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4))) = E
	F = l7 + l6
	if d == F {
		goto b
	}
	r = d
	s = k
e:
	G = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(G)
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(G)
	H = 1
	J = r + H
	if J != F {
		r = J
		s = s + H
		goto e
	}
b:
	return 0
d:
	t = l1 + l2
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	L = base.I32_div_u_s(l6, K)
	l = 255
	h = l1
	c = 0
	n = L
f:
	e = l8 + c
	f = l7 + c
	if l6 == c {
		d = f
		k = e
		goto a
	}
	if n == 0 {
		d = f
		k = e
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if g != l3&l {
		goto c
	}
	o = h + 1
	if o == t {
		goto c
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(w)
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(w)
	A = o
g:
	C = 1
	q = c + C
	D = A + C
	if D != t {
		h = D
		c = q
		n = n + -1
		goto f
	}
	d = l7 + q
	k = l8 + q
	goto a
c:
	if g != l4&l {
		goto h
	}
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(N)
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(O)
i:
	A = h
	goto g
h:
	if g != l5&l {
		goto j
	}
	P = *I(p.Add(a, v(u(l0))+12))
	if P&16 != 0 {
		goto k
	}
	x = l6
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4))) = l6
	j = 0
	y = l6 - c
m:
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l7+c+j)), 0, 1))) = b(Q)
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l8+c+j)), 0, 1))) = b(R)
	z = y + -1
	if z != 0 {
		j = j + 1
		y = z
		goto m
	}
	goto b
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(g)
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(g)
	goto i
k:
	x = c
	goto l
}
func Fn65603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, s, t, g, h, l, w, n, x, f, y, d, o, q, r, z i
	var A, e, C, D, E, F i
	c = l1
	if !(u(l2) < u(l3)) {
		return -101
	}
	if 127 < u(c) {
		goto c
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 14701280, 1))))
	if s != 0 {
		*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(c)
		return 1
	}
c:
	if !(u(l2+3) <= u(l3)) {
		return -103
	}
	t = 64
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(t)
	g = c + -192
	if 1343 < u(g) {
		goto d
	}
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(g<<1)), 14715040, 2))))
	if h != 0 {
		d = h
		goto a
	}
d:
	if c&-512 != 7680 {
		goto e
	}
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(c<<1+i(k[57]))), 0, 2))))
	if l != 0 {
		d = l
		goto a
	}
e:
	if c&-32 != 8544 {
		goto f
	}
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(c<<1+i(k[58]))), 0, 2))))
	d = w
a:
	o = 80
	q = base.I32_div_u_s(d&65535, o)
	r = 48
	z = q + r
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))) = b(z)
	A = d - q*o + r
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))) = b(A)
	return 3
b:
	if u(l2+6) <= u(l3) {
		goto g
	}
	return -105
f:
	n = c + -9392
	if 63 < u(n) {
		goto h
	}
	if u(c+-9450) < 4294967244 {
		goto b
	}
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(n<<1)), 14714784, 2))))
	d = x
	goto a
h:
	f = c + -65312
	if 63 < u(f) {
		goto b
	}
	if j(1)<<(uint(base.I64_extend_i32_u(f))%64)&-576460743847706623 != 0 {
		goto b
	}
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(f<<1)), 14714912, 2))))
	d = y
	goto a
g:
	e = 15
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c&e)), 14713664, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))) = b(C)
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(c)>>4)&e)), 14713664, 1))))
	*B(p.Add(a, v(u(l2))+3)) = b(D)
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(c)>>8)&e)), 14713664, 1))))
	*B(p.Add(a, v(u(l2))+2)) = b(E)
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(c)>>12)&e)), 14713664, 1))))
	*B(p.Add(a, v(u(l2))+1)) = b(F)
	return 5
}
func Fn66095(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, q, d, r, s, f, t, w, g, x, c, y, h, z, e i
	var A, k, B, C, l, n, D i
	var E, F, G, H, K, L j
	o = m.G0
	b = o - 32
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if q == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	*I(p.Add(a, v(u(b))+24)) = 28732
	E = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+16)) = E
	d = 16
	Fn66041(m, l0+d, l1+d, b+d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if s == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	*I(p.Add(a, v(u(b))+24)) = 28733
	F = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = F
	f = 32
	Fn66041(m, l0+f, l1+f, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	if w == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	*I(p.Add(a, v(u(b))+24)) = 28734
	G = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, u(b))) = G
	g = 48
	Fn66041(m, l0+g, l1+g, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	c = *I(p.Add(a, v(u(l1))+8))
	if c&15 == 0 {
		goto e
	}
	if c&1 == 0 {
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = 1
	*I(p.Add(a, v(u(l0))+8)) = y | h
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	if e&h == 0 {
		k = e
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e&-2)), 0, 4)))
	k = A
g:
	Fn66129(m, l0+64, z&-4, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	if c&2 == 0 {
		goto h
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = H
h:
	if c&4 == 0 {
		goto i
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = K
i:
	if c&8 == 0 {
		goto j
	}
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = L
j:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = C | c
e:
	l = *I(p.Add(a, v(u(l1))+4))
	if l&1 == 0 {
		goto k
	}
	n = 4
	Fn66281(m, l0+n, l&-2+n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
k:
	m.G0 = b + 32
	return
a:
	return
}
func Fn66462(m *base.Module, l0 int64) int32 {
	a := m.M
	var l, n, o, q, r, c, s, t, b, d, e, f, g, h, w, x i
	var y, j, z, k i
	_, _ = w, z
	l = base.AtomicLoad32_8u(m, i(0), i(23992980))
	if l != 1 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, 0, 23992972, 4)))
	o = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+376)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 68, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(r+n<<2)), 0, 4)))
	if c != 0 {
		b = c
		goto c
	}
b:
	s = Fn66470(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = s
c:
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(308), 4)))))
	e = 1
	if u(e) < u(d) {
		goto d
	}
	f = e
e:
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(312), 4))), u(f))
	g = 0
	base.AtomicStore32_8(m, b, i(316), g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 304, 4)))
	if h == g {
		goto f
	}
	w = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(i(1))))
f:
	x = Fn66464(m, b+48, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(b))+304))
	if j == 0 {
		goto g
	}
	z = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), base.Ui32(i(1))))
g:
	k = 0
	base.AtomicStore32_8(m, b, i(316), k)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(312), 4))), u(k))
	return x
a:
	return 0
d:
	f = d
	goto e
}
