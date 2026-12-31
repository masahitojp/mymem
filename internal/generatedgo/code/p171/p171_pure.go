package p171

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p170"
	"sync/atomic"
	p "unsafe"
)

func Fn436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, J, b, K, f, g, L, l, N, t, w, O, P, n, Q, x i
	var y, c, R, S, T, o, U, V, W, X, Y, z, Z, aa, ab, A i
	var ac, ad, ae, q, af, ag, ah, ai, aj, r, ak, B, al, am, an, ao i
	var h, ap, aq, C, ar, as, D, at, au, E, av, aw, F, ax, ay, az i
	var G, aA, aB, aC, s, aD, aE, aF, aG, H, aH, aI, aJ, aK, aL, aM i
	var d, e, aN, aO, aP, aQ, j i
	_ = aP
	k = 0
	J = m.G0
	b = J - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	if l1 == k {
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = base.B2i32(l0 == 0)
	g = K
f:
	Fn2549(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if f != 0 {
		goto g
	}
	t = l0 + 128
	w = l0 + 124
h:
	if l2 != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 531860, 492, 408578)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 20, 786690, n, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = n
	e = 0
b:
	aN = *I(p.Add(a, v(u(b))+12))
	Fn5659(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn1260(m, e)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	j = d
d:
	m.G0 = b + 16
	return j
e:
	if l0 == 0 {
		j = k
		goto d
	}
	f = 0
	g = l0
	goto f
a:
	return 0
g:
	l = 0
	if l1 == l {
		j = l
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if N != 0 {
		j = l
		goto d
	}
	t = l1 + 3692
	w = l1 + 3688
	goto h
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	c = Fn1259(m, 9376888)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if c != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 531860, 498, 408578)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 20, 524295, o, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = o
	e = 0
	goto b
j:
	V = Fn1277(m, c, 108, 3, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if 0 < V {
		goto k
	}
	Fn2571(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn2573(m, 531860, 503, 408578)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 20, 524290, z, z)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = 0
	e = c
	goto b
k:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 560, 4)))
	A = Fn5661(m, aa, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = A
	if A != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 531860, 509, 408578)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 20, 524301, q, q)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = q
	e = c
	goto b
l:
	ag = Fn4239(m, c, b+12, x, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto m
	}
	Fn2571(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn2573(m, 531860, 515, 408578)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 20, 524297, r, r)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = r
	e = c
	goto b
m:
	B = *I(p.Add(a, v(u(b))+12))
	if f != 0 {
		goto n
	}
	al = Fn432(m, l0, B)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = al
o:
	ap = Fn2556(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto c
	}
	if h == 0 {
		goto c
	}
	if f != 0 {
		goto p
	}
	C = 0
	ar = Fn311(m, l0, 88, C, C)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	E = ar
q:
	if E == 0 {
		goto c
	}
r:
	av = *I(p.Add(a, u(g)))
	aw = *I(p.Add(a, v(u(g))+560))
	F = Fn5661(m, av, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = F
	if F != 0 {
		goto s
	}
	Fn2571(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn2573(m, 531860, 549, 408578)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	G = 0
	Fn2574(m, 20, 524301, G, G)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	d = h
	e = c
	goto b
n:
	an = Fn427(m, l1, B)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	h = an
	goto o
c:
	d = 0
	e = c
	goto b
p:
	D = 0
	at = Fn269(m, l1, 88, D, D)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	E = at
	goto q
t:
	Fn5659(m, s)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn2557(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 75497580 {
		goto c
	}
	Fn2549(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	d = h
	e = c
	goto b
u:
	aH = *I(p.Add(a, v(u(b))+8))
	Fn5659(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto c
s:
	aB = Fn4237(m, c, b+8, x, y)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(b))+8))
	if aB == 0 {
		goto t
	}
	if f != 0 {
		goto v
	}
	aD = Fn311(m, l0, 89, 0, s)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	H = aD
w:
	if H != 0 {
		goto r
	}
	goto u
v:
	aF = Fn269(m, l1, 89, 0, s)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	H = aF
	goto w
}
func Fn2181(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, e, N, O, B, P, C, Q, R, S, T, D, E i
	var f, F, g, o, q, b, h, c, k, z, d, G, A, r, s, H j
	var V, l, W, n, X, t, Y, w, Z, aa, x, ax, ab, J, K, ac j
	var ad, ae, af, ag, ah, ai, ay, aj, ak, y, az, al, am, aA, an, ao j
	var ap, aB, aq, ar, as, aC, aD, at, au, aE, av, aw, aF, aG j
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = 1
	f = base.I64_extend_i32_s(L << (uint(e) % 32))
	F = base.I64_extend_i32_s(L)
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	g = base.I64_extend_i32_s(N)
	O = *I(p.Add(a, v(u(l1))+8))
	o = base.I64_extend_i32_s(O << (uint(e) % 32))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	q = base.I64_extend_i32_s(B << (uint(e) % 32))
	P = *I(p.Add(a, v(u(l1))+4))
	b = base.I64_extend_i32_s(P << (uint(e) % 32))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	h = base.I64_extend_i32_s(C)
	Q = *I(p.Add(a, u(l1)))
	c = base.I64_extend_i32_s(Q << (uint(e) % 32))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	S = 19
	k = base.I64_extend_i32_s(R * S)
	z = base.I64_extend_i32_s(R)
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	D = 38
	d = base.I64_extend_i32_s(T * D)
	E = *I(p.Add(a, v(u(l1))+28))
	G = base.I64_extend_i32_s(E << (uint(e) % 32))
	A = base.I64_extend_i32_s(B)
	r = base.I64_extend_i32_s(O)
	s = base.I64_extend_i32_s(E * D)
	H = base.I64_extend_i32_s(E)
	V = f*b + r*r + g*c + s*H + k*base.I64_extend_i32_s(C<<(uint(e)%32)) + d*q
	l = 33554432
	W = V + l
	n = 26
	X = g*b + o*F + A*c + k*G + d*h + W>>(uint(n)%64)
	t = 16777216
	Y = X + t
	w = 25
	Z = f*F + g*o + q*b + h*c + k*z + d*G + Y>>(uint(w)%64)
	aa = Z + l
	x = 4227858432
	ax = Z - aa&x
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = u(ax)
	ab = base.I64_extend_i32_s(P)
	J = base.I64_extend_i32_s(C * S)
	K = base.I64_extend_i32_s(N << (uint(e) % 32))
	ac = base.I64_extend_i32_s(Q)
	ad = base.I64_extend_i32_s(B*D)*A + ac*ac + J*K + s*f + k*o + d*b
	ae = ad + l
	af = J*q + c*ab + s*g + k*f + d*r + ae>>(uint(n)%64)
	ag = af + t
	ah = r*c + b*ab + J*h + s*q + k*K + d*f + ag>>(uint(w)%64)
	ai = ah + l
	ay = ah - ai&x
	*U(p.Add(a, v(u(l0))+8)) = u(ay)
	aj = A*o + f*g + h*b + H*c + d*z + aa>>(uint(n)%64)
	ak = aj + t
	y = 4261412864
	az = aj - ak&y
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = u(az)
	al = F*c + b*r + s*h + k*q + d*g + ai>>(uint(n)%64)
	am = al + t
	aA = al - am&y
	*U(p.Add(a, v(u(l0))+12)) = u(aA)
	an = base.I64_extend_i32_s(T)
	ao = h*o + g*g + q*f + G*b + z*c + d*an + ak>>(uint(w)%64)
	ap = ao + l
	aB = ao - ap&x
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = u(aB)
	aq = -67108864
	ar = am>>(uint(w)%64) + (V - W&aq)
	as = ar + l
	aC = X - Y&y + j(v(as)>>(uint(n)%64))
	*U(p.Add(a, v(u(l0))+20)) = u(aC)
	aD = ar - as&x
	*U(p.Add(a, v(u(l0))+16)) = u(aD)
	at = h*f + K*A + H*o + z*b + an*c + ap>>(uint(n)%64)
	au = at + t
	aE = at - au&y
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = u(aE)
	av = au>>(uint(w)%64)*19 + (ad - ae&aq)
	aw = av + l
	aF = af - ag&y + j(v(aw)>>(uint(n)%64))
	*U(p.Add(a, v(u(l0))+4)) = u(aF)
	aG = av - aw&x
	*U(p.Add(a, u(l0))) = u(aG)
	return
}
func Fn2753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var Q, c, R, s, S, T, d, U, t, V, W, z, X, A, Y, Z i
	var C, aa, o, g, ab, ac, ad, w, ae, af, ag, D, q, E, ah, ai i
	var aj, ak, al, F, am, an, ao, e, ap, aq, ar, as, at, G, au, av i
	var aw, ax, h, ay, H, l, K, x, n, az, aA, aB, L, aC, N, aD i
	var aE, r, y, aF, aG, aH, aI, aJ, O, P, aK, aL, f i
	var aM, aN, aO j
	_, _ = aw, aE
	Q = m.G0
	c = Q - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = l1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = Fn2755(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, u(l0)))
	d = Fn3537(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = 0
	*I(p.Add(a, v(u(c))+56)) = t
	if s == t {
		goto h
	}
	if d != 0 {
		goto i
	}
h:
	Fn2571(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn2573(m, 528027, 278, 334537)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 6, 524550, z, z)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = t
b:
	m.G0 = c + 64
	return f
a:
	return 0
i:
	A = 0
	if A < l2 {
		goto j
	}
	Fn2571(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn2573(m, 528027, 287, 334537)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	C = 0
	Fn2574(m, 6, 786691, C, C)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = A
	goto b
j:
	if l4 != 0 {
		goto k
	}
	o = 9359917
l:
	if l3 == 0 {
		goto e
	}
	g = Fn3536(m, d, l3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	if 255 < u(l2) {
		goto m
	}
	if u(g) < 8388608 {
		goto n
	}
m:
	Fn2571(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn2573(m, 528027, 303, 334537)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 6, 786691, w, w)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = w
	goto b
k:
	o = l4
	goto l
f:
	x = *I(p.Add(a, v(u(c))+56))
	if l3|l == 0 {
		f = x
		goto b
	}
	if x != 0 {
		f = x
		goto b
	}
	if l3 != 0 {
		y = l3
		goto o
	}
	n = 0
	if d == n {
		r = n
		goto d
	}
	if l < 1 {
		r = n
		goto d
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	aA = Fn4026(m, az)
	a = m.M
	if aA == 0 {
		r = n
		goto d
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	L = Fn4798(m, aB, l+-1)
	a = m.M
	if L != 0 {
		goto p
	}
	N = 0
q:
	aD = *I(p.Add(a, v(u(d))+8))
	aE = Fn4028(m, aD)
	a = m.M
	r = N
d:
	y = r
o:
	Fn2571(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn2573(m, 528027, 376, 334537)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, u(l0)))
	aI = Fn3501(m, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if l4 != 0 {
		goto r
	}
	O = 1017381
s:
	*I(p.Add(a, v(u(c))+12)) = O
	*I(p.Add(a, v(u(c))+8)) = l
	if y != 0 {
		goto t
	}
	P = 1017381
u:
	*I(p.Add(a, v(u(c))+4)) = P
	*I(p.Add(a, u(c))) = aI
	Fn2574(m, 6, K, 1422143, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, v(u(c))+56))
	f = aL
	goto b
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = l7
	*I(p.Add(a, v(u(l0))+32)) = l6
	*I(p.Add(a, v(u(l0))+28)) = l5
	*I(p.Add(a, v(u(l0))+16)) = o
	*I(p.Add(a, v(u(l0))+12)) = l3
	*I(p.Add(a, v(u(l0))+8)) = q
	*I(p.Add(a, v(u(l0))+4)) = l2
	ah = 0
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 9490576, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = ai
	aM = *J(p.Add(a, k[0]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = aM
	aN = *J(p.Add(a, k[1]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = aN
	aj = i(*B(p.Add(a, v(u(l0))+24)))
	ak = aj & 254
	*B(p.Add(a, v(u(l0))+24)) = b(ak)
	aO = *J(p.Add(a, k[2]))
	*J(p.Add(a, v(u(c))+24)) = aO
	al = *I(p.Add(a, u(l0)))
	F = Fn3508(m, al, l2, c+60, ah, c+24, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+56)) = F
	if F == 0 {
		h = q
		goto c
	}
	if E != 0 {
		e = q
		goto v
	}
	an = Fn3536(m, d, l3)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	e = an
v:
	if e != 0 {
		goto w
	}
	Fn2571(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn2573(m, 528027, 352, 334537)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = l3
	Fn2574(m, 6, 524557, 445371, c+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, v(u(c))+56))
	m.T0[l7].(func(*base.Module, i))(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	G = 0
	*I(p.Add(a, v(u(c))+56)) = G
	h = G
c:
	ay = i(*B(p.Add(a, v(u(l0))+24)))
	if ay&1 != 0 {
		goto x
	}
	H = 524556
y:
	l = h
	K = H
	goto f
e:
	D = 0
	q = D
	E = D
	goto g
n:
	af = Fn4398(m, s, l1, g<<8|l2, o, c+56)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		l = g
		K = 524557
		goto f
	}
	q = g
	E = 1
	goto g
w:
	if 255 < u(l2) {
		h = e
		goto c
	}
	if 8388607 < u(e) {
		h = e
		goto c
	}
	au = *I(p.Add(a, v(u(c))+60))
	av = *I(p.Add(a, v(u(c))+56))
	aw = Fn4399(m, s, au, e<<8|l2, o, av, l6, l7)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	h = e
	goto c
x:
	H = 524557
	goto y
p:
	aC = Fn4798(m, L, n)
	a = m.M
	N = aC
	goto q
r:
	O = l4
	goto s
t:
	P = y
	goto u
}
func Fn2923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, c, E, F, k, G, H, J, l, K, L, N, n, O, o, P i
	var Q, e, R, S, T, V, W, q, X, Y, Z, aa, f, ab, ac, ad i
	var ae, af, g, ag, ah, ai, aj, r, ak, d, al, am, an, s, ao, ap i
	var t, aq, h, ar, as, w, at, j, au, x, av, aw, y, ax, ay, az i
	var aA, aB, z, aC, aD, aE, aF, aG, aH, aI, aJ, A, aK, aL, aM, C i
	var aN, aO, aP, aQ, b i
	D = m.G0
	c = D - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	if l0 != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 529822, 394, 37856)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 6, 786690, k, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	b = -1
b:
	m.G0 = c + 16
	return b
k:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	Fn3229(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+76)) = l1
	b = 1
	goto b
j:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if H&8 == 0 {
		goto d
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if J == 0 {
		goto d
	}
	l = *I(p.Add(a, v(u(l0))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	if K != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 529822, 402, 37856)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 6, 150, n, n)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		b = -2
		goto b
	}
a:
	return 0
e:
	aO = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(28), 4))), base.Ui32(i(1))))
	if 0 < aO {
		goto k
	}
	goto c
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if d == 0 {
		goto g
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	if al != 0 {
		goto h
	}
	am = *I(p.Add(a, v(u(d))+80))
	if am != 0 {
		goto h
	}
	an = *I(p.Add(a, v(u(d))+88))
	if an == 0 {
		goto g
	}
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	if s != 0 {
		goto m
	}
g:
	Fn2571(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn2573(m, 529822, 456, 37856)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 6, 150, t, t)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	b = -2
	goto b
l:
	if l2 == 0 {
		q = l
		goto n
	}
	o = -1
	P = *I(p.Add(a, v(u(l0))+4))
	Q = *I(p.Add(a, v(u(l0))+8))
	e = Fn3352(m, P, l1, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if e == 0 {
		b = o
		goto b
	}
	S = Fn3278(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn3351(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if S < 1 {
		b = o
		goto b
	}
	W = *I(p.Add(a, v(u(l0))+20))
	q = W
n:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	Y = *I(p.Add(a, v(u(l0))+16))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	aa = *I(p.Add(a, v(u(l0))+8))
	f = Fn2973(m, X, Z, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = f
	if f != 0 {
		goto o
	}
	g = 0
p:
	Fn2977(m, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	ah = *I(p.Add(a, v(u(l0))+24))
	ai = *I(p.Add(a, v(u(l0))+20))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 28, 4)))
	r = m.T0[aj].(func(*base.Module, i, i) i)(m, ah, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if 1 <= r {
		goto e
	}
	b = r
	goto b
o:
	ac = *I(p.Add(a, v(u(l0))+4))
	ad = *I(p.Add(a, v(u(l0))+8))
	ae = Fn3228(m, l1, ac, c+12, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = ae
	goto p
m:
	h = *I(p.Add(a, u(l0)))
	if h == 512 {
		goto f
	}
	if h == 1024 {
		goto f
	}
	if h == 2048 {
		goto f
	}
	Fn2571(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn2573(m, 529822, 462, 37856)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 6, 151, w, w)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
f:
	j = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, l0, 2, 0, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if !(1 <= j) {
		b = j
		goto b
	}
	if j == 2 {
		b = 1
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if x != 0 {
		goto q
	}
	Fn2571(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn2573(m, 529822, 475, 37856)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 6, 154, y, y)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
q:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if ay == az {
		goto r
	}
	Fn2571(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn2573(m, 529822, 480, 37856)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 6, 101, z, z)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
r:
	aD = Fn3226(m, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto i
	}
	aF = *I(p.Add(a, v(u(l0))+72))
	aG = Fn3227(m, aF, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn2573(m, 529822, 492, 37856)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	A = 0
	Fn2574(m, 6, 153, A, A)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto c
i:
	aL = *I(p.Add(a, v(u(l0))+64))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 100, 4)))
	C = m.T0[aM].(func(*base.Module, i, i, i, i) i)(m, l0, 2, 1, l1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if C < 1 {
		b = C
		goto b
	}
	goto e
	goto e
}
func Fn3117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var H, c, n, J, K, L, o, N, b, O, P, Q, q, R, r, S i
	var T, z, U, V, W, s, X, Y, e, A, Z, aa, d, ab, ac, ad i
	var t, ae, l, af, ag, ah, ai, aj, ak, al, B, am, an, ao, ap, aq i
	var ar, as, at, au, C, av, aw, ax, D, ay, az, aA, w, aB, f, aC i
	var aD, aE, x, aF, aG, aH, aI, aJ, aK, aL, y, aM, aN, g, E, F i
	var h, j, k, aO, aP, aQ, G i
	_, _ = an, ar
	H = m.G0
	c = H - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l5
	n = Fn2800(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if n != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn2573(m, 532146, 64, 37527)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 13, 108, o, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	E = o
g:
	F = 0
	h = E
	j = F
	k = F
b:
	Fn2714(m, k)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn3111(m, j)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn1199(m, h)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	G = 0
h:
	m.G0 = c + 32
	return G
f:
	b = Fn3110(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if b != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 532146, 69, 37527)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 13, 524301, q, q)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		E = q
		goto g
	}
a:
	return 0
i:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	S = Fn4136(m, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = S
	z = Fn1173(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = z
	if z != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn2573(m, 532146, 77, 37527)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 13, 524301, s, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = s
c:
	h = g
	j = b
	k = 0
	goto b
j:
	if l0 != 0 {
		goto k
	}
	e = 0
l:
	if e < 1 {
		goto d
	}
	if l4 == 0 {
		goto m
	}
	if e == 0 {
		goto d
	}
	base.MemoryCopy(m, c, l4, e)
d:
	d = Fn2713(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if d != 0 {
		goto n
	}
	Fn2571(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn2573(m, 532146, 92, 37527)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 13, 524294, t, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = t
	goto c
k:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = Y
	goto l
m:
	A = 0
	Z = Fn4483(m, l6, c, e, A)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z < 1 {
		g = A
		goto c
	}
	goto d
n:
	l = 0
	af = Fn2723(m, d, l0, l, l, c, l)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		h = l
		j = b
		k = d
		goto b
	}
	ah = *I(p.Add(a, v(u(r))+4))
	ai = Fn2784(m, d, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if 0 < ai {
		goto o
	}
	Fn2571(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn2573(m, 532146, 100, 37527)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	B = 0
	Fn2574(m, 13, 114, B, B)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = 0
	j = b
	k = d
	goto b
o:
	an = Fn2576(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if l5 != -1 {
		goto e
	}
	ap = Fn2721(m, d, 7, 0, c+28)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if 0 < ap {
		goto e
	}
	*I(p.Add(a, v(u(c))+28)) = 799
e:
	ar = Fn2578(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn2714(m, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if n != 37 {
		C = -1
		goto p
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = au
p:
	av = *I(p.Add(a, u(b)))
	Fn1199(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, v(u(c))+28))
	D = Fn3118(m, l1, l2, l3, ax, C, l6)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = D
	if D != 0 {
		goto q
	}
	Fn2571(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn2573(m, 532146, 130, 37527)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 13, 524301, w, w)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	g = w
	goto c
q:
	f = Fn1198(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if f != 0 {
		goto r
	}
	Fn2571(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn2573(m, 532146, 137, 37527)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 13, 524299, x, x)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	g = x
	goto c
r:
	aG = Fn4136(m, 161)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = aG
	aI = Fn1097(m, 9493496, b, f+4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto s
	}
	Fn2571(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn2573(m, 532146, 147, 37527)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 13, 524301, y, y)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	h = f
	j = b
	k = y
	goto b
s:
	Fn3111(m, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	G = f
	goto h
}
func Fn4148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, j, aF, N, aG, O, aH, ad, aI, ae, aJ, P, af, r, ag, ah i
	var ai, aK, aL, aM, aj, aN, Q, g, k, s, A, R, T, C, ak, al i
	var am, an, d, ao, l, q, t, U, V, ap, aO, aP, e, aq, aQ, D i
	var aR, aS, ar, w, aT, aU, aV, aW, aX, as, W, X, aY, Y, Z, f i
	var c, aa, at, au, E, aZ, F, a0, G, n, av, x, aw, ax, ay, a1 i
	var a2, ab, ac, a3, az, a4, a5, J, aA, y, aB, aC, aD, a6, a7, K i
	var L, a8, o, a9, z i
	_, _, _, _ = aL, a2, a4, a7
	aE = m.G0
	j = aE - 48
	m.G0 = j
	if l0 == 0 {
		goto f
	}
	if l1 < 1 {
		goto f
	}
	aF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(aF)
f:
	N = 0
	if l2 == N {
		z = N
		goto c
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if aG == 0 {
		z = N
		goto c
	}
	if l3 != 0 {
		goto d
	}
	O = Fn4149(m, l2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if O == 0 {
		goto d
	}
	ad = Fn4141(m, O)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if ad != 0 {
		P = ad
		goto o
	}
	ae = Fn4140(m, O)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if ae == 0 {
		goto d
	}
	P = ae
o:
	if l0 == 0 {
		goto p
	}
	af = 0
	r = af
q:
	ag = P + r
	ah = l0 + r
	if l1-base.B2i32(l1 != af) == r {
		goto r
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if ai != 0 {
		goto s
	}
t:
	aK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))) = b(aK)
u:
	aL = Fn9478(m, ag)
	a = m.M
p:
	aM = Fn9478(m, P)
	a = m.M
	z = aM
c:
	m.G0 = j + 48
	return z
d:
	aj = *I(p.Add(a, v(u(l2))+12))
	if 586 < aj {
		goto g
	}
	aN = *I(p.Add(a, v(u(l2))+16))
	Q = 0
	g = l0
	k = l1
	s = Q
	A = aj
	R = aN
	T = Q
	C = Q
h:
	if A < 1 {
		goto v
	}
	ak = 0
	al = ak
	am = A
	an = R
	d = C
	ao = ak
w:
	l = al
	q = am + -1
	t = an
	U = ao
x:
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if q != 0 {
		goto y
	}
	if V < 0 {
		o = d
		goto b
	}
y:
	ap = V & 127
	if l == 0 {
		goto z
	}
	aO = Fn1485(m, d, ap)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		e = U
		goto i
	}
	o = d
b:
	Fn1363(m, o)
	a = m.M
	a9 = m.ExcPending
	if a9 == 0 {
		z = -1
		goto c
	}
a:
	return 0
r:
	if l1 == 0 {
		goto u
	}
	goto t
s:
	*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))) = b(ai)
	r = r + 1
	goto q
g:
	o = 0
	goto b
v:
	Fn1363(m, C)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	z = s
	goto c
A:
	if T&1 != 0 {
		f = g
		c = k
		aa = s
		at = e
		goto B
	}
	if u(e) < 80 {
		goto C
	}
	if l == 0 {
		goto D
	}
	aV = Fn1486(m, d, 80)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		o = d
		goto b
	}
	W = 50
	X = e
j:
	if g == 0 {
		Y = g
		Z = k
		goto k
	}
	if k < 2 {
		Y = g
		Z = k
		goto k
	}
	aY = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))) = b(aY)
	*B(p.Add(a, u(g))) = b(W)
	Y = g + 1
	Z = k + -1
k:
	f = Y
	c = Z
	aa = s + 1
	at = X
B:
	au = t + 1
	if l == 0 {
		goto E
	}
	E = Fn2844(m, d)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if E == 0 {
		o = d
		goto b
	}
	F = Fn9478(m, E)
	a = m.M
	if f != 0 {
		goto F
	}
	ab = 0
	ac = c
l:
	Fn3734(m, E, 523176, 594)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	az = 1
	g = ab
	k = ac
	s = aa + F + az
	A = q
	R = au
	T = az
	C = d
	goto h
i:
	if -1 < V {
		goto A
	}
	if l != 0 {
		goto m
	}
	if u(e) < 33554432 {
		goto m
	}
	if d != 0 {
		D = d
		goto G
	}
	aq = Fn1365(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aq == 0 {
		goto g
	}
	D = aq
G:
	aR = Fn1373(m, D, e)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		ar = 1
		w = D
		goto n
	}
	o = D
	goto b
z:
	e = U | ap
	goto i
H:
	l = 0
	q = q + -1
	t = t + 1
	U = e << 7
	goto x
n:
	aT = Fn1475(m, w, w, 7)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		al = ar
		am = q
		an = t + 1
		d = w
		ao = e
		goto w
	}
	o = w
	goto b
m:
	if l == 0 {
		goto H
	}
	ar = l
	w = d
	goto n
C:
	aX = base.B2i32(39 < u(e))
	if 39 < u(e) {
		goto I
	}
	as = 0
J:
	W = aX | 48
	X = as + e
	goto j
D:
	W = 50
	X = e + -80
	goto j
I:
	as = -40
	goto J
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = at
	a4 = Fn1308(m, j+16, 26, 47875, j)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	J = Fn9478(m, j+16)
	a = m.M
	if f == 0 {
		K = f
		L = c
		goto e
	}
	if c < 1 {
		K = f
		L = c
		goto e
	}
	aA = 0
	y = aA
K:
	aB = j + 16 + y
	aC = f + y
	if c-base.B2i32(c != aA) == y {
		goto L
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if aD != 0 {
		goto M
	}
N:
	a6 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))) = b(a6)
O:
	a7 = Fn9478(m, aB)
	a = m.M
	if J <= c {
		goto P
	}
	K = f + c
	L = 0
e:
	g = K
	k = L
	s = J + aa
	A = q
	R = au
	T = 1
	C = d
	goto h
F:
	if c < 2 {
		G = f
		n = c
		goto Q
	}
	a0 = 46
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))) = h(a0)
	G = f + 1
	n = c + -1
Q:
	av = 0
	x = av
R:
	aw = E + x
	ax = G + x
	if n-base.B2i32(n != av) == x {
		goto S
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if ay != 0 {
		goto T
	}
U:
	a1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))) = b(a1)
V:
	a2 = Fn9478(m, aw)
	a = m.M
	if F <= n {
		goto W
	}
	ab = G + n
	ac = 0
	goto l
S:
	if n == 0 {
		goto V
	}
	goto U
T:
	*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))) = b(ay)
	x = x + 1
	goto R
W:
	ab = G + F
	ac = n - F
	goto l
L:
	if c == 0 {
		goto O
	}
	goto N
M:
	*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))) = b(aD)
	y = y + 1
	goto K
P:
	K = f + J
	L = c - J
	goto e
}
func Fn5975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, Q, c, z, A, k, R, S, T, U, h, C, V, W, X, Y i
	var D, Z, aa, ab, ac, ad, ae, e, af, ag, ah, ai, E, F, l, aj i
	var ak, al, am, n, o, q, G, H, an, ao, ap, aq, K, L, r, s i
	var t, w, ar, as, at, x, N, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, d, y, aE, aF, O, f i
	var aG, aH, aI, P, aJ, aK, aL, aM, aN j
	g = 0
	Q = m.G0
	c = Q - 64
	m.G0 = c
	if u(l5) < 16 {
		f = g
		goto c
	}
	if u(l3) < u(l5) {
		f = g
		goto c
	}
	if l1 != 0 {
		goto i
	}
	O = l5
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = O
	f = 1
c:
	m.G0 = c + 64
	return f
i:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
	if z&16 != 0 {
		f = g
		goto c
	}
	A = *I(p.Add(a, v(u(l0))+76))
	if z&2 == 0 {
		goto k
	}
	switch A {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto e
	default:
		f = g
		goto c
	}
d:
	aE = i(*B(p.Add(a, v(u(l0))+80)))
	aF = aE | 16
	*B(p.Add(a, v(u(l0))+80)) = b(aF)
	O = y
	goto j
b:
	if d == 0 {
		f = g
		goto c
	}
	y = d
	goto d
f:
	d = 0
	goto b
k:
	switch A {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto g
	default:
		f = g
		goto c
	}
e:
	ad = Fn5976(m, l0, l4, l1, l5)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	d = ad
	goto b
m:
	if l5&15 != 0 {
		goto e
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	ab = m.T0[aa].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l4, l5)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		y = l5
		goto d
	}
	f = g
	goto c
l:
	k = l5 & -16
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	T = m.T0[S].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l4, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto f
	}
	h = l5 & 15
	if h == 0 {
		d = k
		goto b
	}
	C = 16 - h
	if C == 0 {
		goto p
	}
	base.MemoryFill(m, c+48+h, i(0), C)
p:
	if h == 0 {
		goto q
	}
	base.MemoryCopy(m, c+48, l4+k, h)
q:
	V = *I(p.Add(a, v(u(l0))+112))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i, i) i)(m, l0, l1+k+h+-16, c+48, 16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto r
	}
	D = 0
s:
	d = D
	goto b
a:
	return 0
r:
	D = l5
	goto s
g:
	aC = Fn5978(m, l0, l4, l1, l5)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = aC
	goto b
o:
	if l5&15 != 0 {
		goto g
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 4)))
	aA = m.T0[az].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l4, l5)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		y = l5
		goto d
	}
	f = g
	goto c
n:
	e = l5 & 15
	if e != 0 {
		goto t
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	ah = m.T0[ag].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l4, l5)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto u
	}
	E = 0
v:
	d = E
	goto b
t:
	F = e | 16
	if l5 == F {
		n = l1
		o = l4
		goto w
	}
	l = l5 - F
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4)))
	al = m.T0[ak].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l4, l)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto f
	}
	n = l1 + l
	o = l4 + l
w:
	q = o + e
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 8)))
	aI = *J(p.Add(a, v(u(l0))+32))
	P = 0
	*J(p.Add(a, v(u(l0))+32)) = P
	G = l0 + 40
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(a, u(G))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = aJ
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = aH
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = aI
	*J(p.Add(a, v(u(c))+16)) = aG
	H = 0
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	ap = m.T0[ao].(func(*base.Module, i, i, i, i) i)(m, l0, c, q, 16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		d = H
		goto b
	}
	if e == 0 {
		goto x
	}
	base.MemoryCopy(m, c+32, o, e)
x:
	K = l0 + 32
	L = 16 - e
	if L == 0 {
		goto y
	}
	base.MemoryCopy(m, c+32+e, c+e, L)
y:
	r = c + 32
	s = c
	t = e
	w = n + 16
z:
	if t == 0 {
		goto h
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	at = ar ^ as
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(at)
	x = 1
	r = r + x
	s = s + x
	t = t + -1
	w = w + x
	goto z
u:
	E = l5
	goto v
h:
	N = l0 + 40
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = aK
	aL = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = aL
	au = *I(p.Add(a, v(u(l0))+112))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	aw = m.T0[av].(func(*base.Module, i, i, i, i) i)(m, l0, n, c+32, 16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		d = H
		goto b
	}
	aM = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(K))) = aM
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, u(N))) = aN
	d = l5
	goto b
	goto h
}
func Fn7978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, O, c, P, Q, R, T, U, h, V, l, W, X, Y, Z, aa i
	var r, d, f, ab, E, s, ac, n, ad, F, t, w, ae, af, ag, G i
	var ah, ai, x, aj, ak, al, H, am, y, e, g, an, K, z, ao, o i
	var ap, L, A, C, aq, ar, as, N, at, au, D, av, aw, ax, ay, az i
	var aA, aB, aC, aD, aE i
	var aF, aG, aH, aI, aJ, aK, aL j
	q = 0
	O = m.G0
	c = O - 32
	m.G0 = c
	P = i(*B(p.Add(a, base.MemoryEA(m, 0, 304370, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))) = b(P)
	Q = 5
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(Q)
	*B(p.Add(a, v(u(c))+5)) = b(q)
	R = *I(p.Add(a, k[3]))
	*I(p.Add(a, u(c))) = R
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = q
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if U < q {
		goto e
	}
	h = l0
f:
	V = m.G1
	l = V + 28
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(l))) = 0
	X = Fn9460(m, h, c+12, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = W
	if Z != 68 {
		goto g
	}
	aa = *I(p.Add(a, v(u(c))+4))
	r = i(*S(p.Add(a, v(u(c))+11)))
	if r < 0 {
		goto h
	}
	d = r
i:
	f = d + 14
	if u(f) < 2147483640 {
		goto j
	}
	Fn9654(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = T
	goto f
k:
	if l1 == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = H - h
l:
	aC = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aC {
		goto m
	}
	aD = *I(p.Add(a, u(c)))
	aE = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aD, aE&2147483647)
	a = m.M
m:
	m.G0 = c + 32
	return X
a:
	ay = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < az {
		goto n
	}
	aA = *I(p.Add(a, u(c)))
	aB = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	return 0
g:
	H = *I(p.Add(a, v(u(c))+12))
	if H != h {
		goto k
	}
	am = *I(p.Add(a, v(u(c))+4))
	y = i(*S(p.Add(a, v(u(c))+11)))
	if y < 0 {
		goto o
	}
	e = y
p:
	g = e + 15
	if u(g) < 2147483640 {
		goto q
	}
	Fn9654(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
j:
	if 10 < u(f) {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))) = b(f)
	n = c + 16
s:
	if d == 0 {
		t = n
		goto c
	}
	ad = *I(p.Add(a, u(c)))
	if r < 0 {
		goto t
	}
	F = c
u:
	base.MemoryCopy(m, n, F, d)
	t = n
c:
	w = t + d
	ae = 0
	aF = *J(p.Add(a, base.MemoryEA(m, 0, 424419, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = aF
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 14, 1))) = b(ae)
	aG = *J(p.Add(a, base.MemoryEA(m, 0, 424425, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w+6)), 0, 8))) = aG
	af = *I(p.Add(a, v(u(c))+16))
	ag = i(*S(p.Add(a, v(u(c))+27)))
	if ag < 0 {
		goto v
	}
	G = c + 16
w:
	Fn12960(m, G)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto x
	}
	goto b
h:
	d = aa
	goto i
r:
	E = f | 7 + 1
	s = Fn9012(m, E)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = f
	*I(p.Add(a, v(u(c))+16)) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = E | -2147483648
	if d == 0 {
		t = s
		goto c
	}
	n = s
	goto s
t:
	F = ad
	goto u
x:
	ai = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = c + 16
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < aj {
		goto y
	}
	ak = *I(p.Add(a, u(x)))
	al = *I(p.Add(a, v(u(x))+8))
	Fn9018(m, ak, al&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto a
v:
	G = af
	goto w
q:
	if 10 < u(g) {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))) = b(g)
	o = c + 16
A:
	if e == 0 {
		A = o
		goto d
	}
	ap = *I(p.Add(a, u(c)))
	if y < 0 {
		goto B
	}
	L = c
C:
	base.MemoryCopy(m, o, L, e)
	A = o
d:
	C = A + e
	aq = 0
	aI = *J(p.Add(a, k[4]))
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = aI
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 15, 1))) = b(aq)
	aJ = *J(p.Add(a, k[5]))
	*J(p.Add(a, base.MemoryEA(m, v(u(C+7)), 0, 8))) = aJ
	ar = *I(p.Add(a, v(u(c))+16))
	as = i(*S(p.Add(a, v(u(c))+27)))
	if as < 0 {
		goto D
	}
	N = c + 16
E:
	Fn50422(m, N)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto F
	}
	goto b
o:
	e = am
	goto p
z:
	K = g | 7 + 1
	z = Fn9012(m, K)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = g
	*I(p.Add(a, v(u(c))+16)) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = K | -2147483648
	if e == 0 {
		A = z
		goto d
	}
	o = z
	goto A
B:
	L = ap
	goto C
F:
	au = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = c + 16
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < av {
		goto G
	}
	aw = *I(p.Add(a, u(D)))
	ax = *I(p.Add(a, v(u(D))+8))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
G:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto a
D:
	N = ar
	goto E
}
func Fn7979(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var q, O, c, P, Q, R, T, U, h, V, l, W, X, Y, Z, r i
	var d, f, aa, E, s, ab, n, ac, F, t, w, ad, ae, af, G, ag i
	var ah, x, ai, aj, ak, H, al, y, e, g, am, K, z, an, o, ao i
	var L, A, C, ap, aq, ar, N, as, at, D, au, av, aw, ax, ay, az i
	var aA, aB, aC, aD i
	var aE, aF, aG, aH, aI, aJ, aK, aL j
	q = 0
	O = m.G0
	c = O - 32
	m.G0 = c
	P = i(*B(p.Add(a, base.MemoryEA(m, 0, 308722, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))) = b(P)
	Q = 5
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(Q)
	*B(p.Add(a, v(u(c))+5)) = b(q)
	R = *I(p.Add(a, k[6]))
	*I(p.Add(a, u(c))) = R
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = q
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if U < q {
		goto e
	}
	h = l0
f:
	V = m.G1
	l = V + 28
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(l))) = 0
	aE = Fn9459(m, h, c+12, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = W
	if Y != 68 {
		goto g
	}
	Z = *I(p.Add(a, v(u(c))+4))
	r = i(*S(p.Add(a, v(u(c))+11)))
	if r < 0 {
		goto h
	}
	d = r
i:
	f = d + 14
	if u(f) < 2147483640 {
		goto j
	}
	Fn9654(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = T
	goto f
k:
	if l1 == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = H - h
l:
	aB = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aB {
		goto m
	}
	aC = *I(p.Add(a, u(c)))
	aD = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
m:
	m.G0 = c + 32
	return aE
a:
	ax = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ay {
		goto n
	}
	az = *I(p.Add(a, u(c)))
	aA = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, az, aA&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	return 0
g:
	H = *I(p.Add(a, v(u(c))+12))
	if H != h {
		goto k
	}
	al = *I(p.Add(a, v(u(c))+4))
	y = i(*S(p.Add(a, v(u(c))+11)))
	if y < 0 {
		goto o
	}
	e = y
p:
	g = e + 15
	if u(g) < 2147483640 {
		goto q
	}
	Fn9654(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
j:
	if 10 < u(f) {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))) = b(f)
	n = c + 16
s:
	if d == 0 {
		t = n
		goto c
	}
	ac = *I(p.Add(a, u(c)))
	if r < 0 {
		goto t
	}
	F = c
u:
	base.MemoryCopy(m, n, F, d)
	t = n
c:
	w = t + d
	ad = 0
	aF = *J(p.Add(a, base.MemoryEA(m, 0, 424419, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = aF
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 14, 1))) = b(ad)
	aG = *J(p.Add(a, base.MemoryEA(m, 0, 424425, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w+6)), 0, 8))) = aG
	ae = *I(p.Add(a, v(u(c))+16))
	af = i(*S(p.Add(a, v(u(c))+27)))
	if af < 0 {
		goto v
	}
	G = c + 16
w:
	Fn12960(m, G)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto x
	}
	goto b
h:
	d = Z
	goto i
r:
	E = f | 7 + 1
	s = Fn9012(m, E)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = f
	*I(p.Add(a, v(u(c))+16)) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = E | -2147483648
	if d == 0 {
		t = s
		goto c
	}
	n = s
	goto s
t:
	F = ac
	goto u
x:
	ah = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = c + 16
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < ai {
		goto y
	}
	aj = *I(p.Add(a, u(x)))
	ak = *I(p.Add(a, v(u(x))+8))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto a
v:
	G = ae
	goto w
q:
	if 10 < u(g) {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))) = b(g)
	o = c + 16
A:
	if e == 0 {
		A = o
		goto d
	}
	ao = *I(p.Add(a, u(c)))
	if y < 0 {
		goto B
	}
	L = c
C:
	base.MemoryCopy(m, o, L, e)
	A = o
d:
	C = A + e
	ap = 0
	aI = *J(p.Add(a, k[4]))
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = aI
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 15, 1))) = b(ap)
	aJ = *J(p.Add(a, k[5]))
	*J(p.Add(a, base.MemoryEA(m, v(u(C+7)), 0, 8))) = aJ
	aq = *I(p.Add(a, v(u(c))+16))
	ar = i(*S(p.Add(a, v(u(c))+27)))
	if ar < 0 {
		goto D
	}
	N = c + 16
E:
	Fn50422(m, N)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto F
	}
	goto b
o:
	e = al
	goto p
z:
	K = g | 7 + 1
	z = Fn9012(m, K)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = g
	*I(p.Add(a, v(u(c))+16)) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = K | -2147483648
	if e == 0 {
		A = z
		goto d
	}
	o = z
	goto A
B:
	L = ao
	goto C
F:
	at = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = c + 16
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 11, 1))))
	if -1 < au {
		goto G
	}
	av = *I(p.Add(a, u(D)))
	aw = *I(p.Add(a, v(u(D))+8))
	Fn9018(m, av, aw&2147483647)
	a = m.M
G:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto a
D:
	N = aq
	goto E
}
func Fn7980(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var r, Q, c, R, T, U, V, W, l, X, n, Y, Z, aa, ab, s i
	var d, f, ac, F, t, ad, o, ae, G, w, x, af, ag, ah, K, ai i
	var aj, y, ak, al, am, L, an, z, e, g, ao, N, A, ap, q, aq i
	var O, C, D, ar, as, at, P, au, av, E, aw, ax, ay, az, aA, aB i
	var aC, aD, aE, aF i
	var aG, aH, aI, aJ, aK, aL, aM, aN j
	r = 0
	Q = m.G0
	c = Q - 32
	m.G0 = c
	R = i(*H(p.Add(a, base.MemoryEA(m, 0, 307928, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 2))) = h(R)
	T = 6
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(T)
	*B(p.Add(a, v(u(c))+6)) = b(r)
	U = *I(p.Add(a, k[7]))
	*I(p.Add(a, u(c))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = r
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if W < r {
		goto e
	}
	l = l0
f:
	X = m.G1
	n = X + 28
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(n))) = 0
	aG = Fn9458(m, l, c+12, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(n))) = Y
	if aa != 68 {
		goto g
	}
	ab = *I(p.Add(a, v(u(c))+4))
	s = i(*S(p.Add(a, v(u(c))+11)))
	if s < 0 {
		goto h
	}
	d = s
i:
	f = d + 14
	if u(f) < 2147483640 {
		goto j
	}
	Fn9654(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = V
	goto f
k:
	if l1 == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = L - l
l:
	aD = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aD {
		goto m
	}
	aE = *I(p.Add(a, u(c)))
	aF = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
m:
	m.G0 = c + 32
	return aG
a:
	az = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aA {
		goto n
	}
	aB = *I(p.Add(a, u(c)))
	aC = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	return 0
g:
	L = *I(p.Add(a, v(u(c))+12))
	if L != l {
		goto k
	}
	an = *I(p.Add(a, v(u(c))+4))
	z = i(*S(p.Add(a, v(u(c))+11)))
	if z < 0 {
		goto o
	}
	e = z
p:
	g = e + 15
	if u(g) < 2147483640 {
		goto q
	}
	Fn9654(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
j:
	if 10 < u(f) {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))) = b(f)
	o = c + 16
s:
	if d == 0 {
		w = o
		goto c
	}
	ae = *I(p.Add(a, u(c)))
	if s < 0 {
		goto t
	}
	G = c
u:
	base.MemoryCopy(m, o, G, d)
	w = o
c:
	x = w + d
	af = 0
	aH = *J(p.Add(a, base.MemoryEA(m, 0, 424419, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = aH
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 14, 1))) = b(af)
	aI = *J(p.Add(a, base.MemoryEA(m, 0, 424425, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+6)), 0, 8))) = aI
	ag = *I(p.Add(a, v(u(c))+16))
	ah = i(*S(p.Add(a, v(u(c))+27)))
	if ah < 0 {
		goto v
	}
	K = c + 16
w:
	Fn12960(m, K)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto x
	}
	goto b
h:
	d = ab
	goto i
r:
	F = f | 7 + 1
	t = Fn9012(m, F)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = f
	*I(p.Add(a, v(u(c))+16)) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = F | -2147483648
	if d == 0 {
		w = t
		goto c
	}
	o = t
	goto s
t:
	G = ae
	goto u
x:
	aj = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = c + 16
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < ak {
		goto y
	}
	al = *I(p.Add(a, u(y)))
	am = *I(p.Add(a, v(u(y))+8))
	Fn9018(m, al, am&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto a
v:
	K = ag
	goto w
q:
	if 10 < u(g) {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))) = b(g)
	q = c + 16
A:
	if e == 0 {
		C = q
		goto d
	}
	aq = *I(p.Add(a, u(c)))
	if z < 0 {
		goto B
	}
	O = c
C:
	base.MemoryCopy(m, q, O, e)
	C = q
d:
	D = C + e
	ar = 0
	aK = *J(p.Add(a, k[4]))
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = aK
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 15, 1))) = b(ar)
	aL = *J(p.Add(a, k[5]))
	*J(p.Add(a, base.MemoryEA(m, v(u(D+7)), 0, 8))) = aL
	as = *I(p.Add(a, v(u(c))+16))
	at = i(*S(p.Add(a, v(u(c))+27)))
	if at < 0 {
		goto D
	}
	P = c + 16
E:
	Fn50422(m, P)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto F
	}
	goto b
o:
	e = an
	goto p
z:
	N = g | 7 + 1
	A = Fn9012(m, N)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = g
	*I(p.Add(a, v(u(c))+16)) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = N | -2147483648
	if e == 0 {
		C = A
		goto d
	}
	q = A
	goto A
B:
	O = aq
	goto C
F:
	av = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = c + 16
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 11, 1))))
	if -1 < aw {
		goto G
	}
	ax = *I(p.Add(a, u(E)))
	ay = *I(p.Add(a, v(u(E))+8))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
G:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto a
D:
	P = as
	goto E
}
func Fn8232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var x, c, y, z, A, g, C, D, E, F, G, k, H, J, K, l i
	var L, n, o, N, O, P, Q, R, T, V, W, q, X, Y, Z, r i
	var aa, s, e, ab, ac, ad, ae, af, ag, ah, ai, aj, t, ak, al, am i
	var h, an, d, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, w i
	var aA, aB, aC, aD, aE, aF, f i
	var aG, aH, aI, aJ j
	_, _, _, _, _, _ = G, P, T, W, ad, af
	x = m.G0
	c = x - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = l1
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 1))))
	if y&1 != 0 {
		goto g
	}
	*I(p.Add(a, u(c))) = -1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	g = m.T0[A].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, u(c)))
	switch D {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 4
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(F)
	f = g
b:
	m.G0 = c + 48
	return f
c:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	T = Fn8423(m, c+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn8422(m, c+32, l3+28)
	a = m.M
	q = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(c))+40)) = 17640480
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640480), 4)))))
	if X == -1 {
		goto k
	}
	*I(p.Add(a, u(c))) = c + 40
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = c
	Fn7918(m, 17640480, c+44, 3642)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
k:
	Z = *I(p.Add(a, base.MemoryEA(m, 4, 17640480, 4)))
	r = Z + -1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	s = *I(p.Add(a, v(u(q))+8))
	if u((aa-s)>>2) <= u(r) {
		goto l
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s+r<<2)), 0, 4)))
	if e != 0 {
		goto m
	}
l:
	Fn8163(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	goto c
h:
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(R)
	f = g
	goto b
g:
	G = Fn8422(m, c+32, l3+28)
	a = m.M
	k = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 17640408
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640408), 4)))))
	if H == -1 {
		goto n
	}
	*I(p.Add(a, u(c))) = c + 40
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = c
	Fn7918(m, 17640408, c+44, 3642)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto e
	}
n:
	K = *I(p.Add(a, base.MemoryEA(m, 4, 17640408, 4)))
	l = K + -1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	n = *I(p.Add(a, v(u(k))+8))
	if u((L-n)>>2) <= u(l) {
		goto o
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+l<<2)), 0, 4)))
	if o != 0 {
		goto j
	}
o:
	Fn8163(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	goto c
a:
	return 0
i:
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(E)
	f = g
	goto b
e:
	O = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	P = Fn8423(m, c+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto a
m:
	af = Fn8423(m, c+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 24, 4)))
	m.T0[ai].(func(*base.Module, i, i))(m, c, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		h = c
		goto f
	}
	t = c | 12
	ak = *I(p.Add(a, u(e)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 28, 4)))
	m.T0[al].(func(*base.Module, i, i))(m, t, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		h = t
		goto f
	}
	ar = Fn8233(m, c+36, l2, c, c+24, o, l4, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto p
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(base.B2i32(ar == c))
	w = *I(p.Add(a, v(u(c))+36))
	aA = i(*S(p.Add(a, v(u(c))+23)))
	if 0 <= aA {
		goto q
	}
	aB = *I(p.Add(a, v(u(c))+12))
	aC = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aB, aC<<2)
	a = m.M
q:
	aD = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aD {
		f = w
		goto b
	}
	aE = *I(p.Add(a, u(c)))
	aF = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aE, aF<<2)
	a = m.M
	f = w
	goto b
d:
	ac = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ad = Fn8423(m, c+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto a
f:
	an = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if c == h {
		goto r
	}
	d = h + -12
s:
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(d+11)), 0, 1))))
	if -1 < ao {
		goto t
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	Fn9018(m, ap, aq<<2)
	a = m.M
t:
	if d != c {
		d = d + -12
		goto s
	}
r:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto a
p:
	at = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if 0 <= au {
		goto u
	}
	av = *I(p.Add(a, v(u(c))+12))
	aw = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, av, aw<<2)
	a = m.M
u:
	ax = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < ax {
		goto v
	}
	ay = *I(p.Add(a, u(c)))
	az = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ay, az<<2)
	a = m.M
v:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto a
}
func Fn9612(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) {
	a := m.M
	var aU, b, aa, ab, ac, c, ad, x, ae i
	var af, f, y, r, ag, d, ah, ai, aj, ak, al, am, z, g, an, ao j
	var A, B, ap, C, h, aq, ar, D, as, k, E, s, at, e, au, av j
	var aw, ax, ay, az, F, l, aA, aB, G, H, aC, I, n, aD, aE, K j
	var aF, aG, aH, L, aI, aJ, N, O, aV, aW, t, P, Q, R, o, S j
	var q, T, aK, U, aL, aM, V, aN, aO, aP, W, aQ, aR, aS, aT, X j
	var w, Y, Z j
	aU = m.G0
	b = aU - 16
	m.G0 = b
	if l4 == l2 {
		goto d
	}
	aa = base.B2i32(v(l4) <= v(l2))
e:
	if aa != 0 {
		goto f
	}
	if l5 != 0 {
		goto g
	}
	w = 0
a:
	Y = w
	Z = 0
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = Z
	m.G0 = b + 16
	return
f:
	af = 0
	if l4 != af {
		goto h
	}
	if v(l3) <= v(l2) {
		goto i
	}
	f = base.I64_clz(l3)
	y = l2<<(uint(f)%64) | j(v(j(v(l1)>>1))>>(uint(f^-1)%64))
	r = l3 << (uint(f) % 64)
	ag = 32
	d = j(v(r) >> (uint(ag) % 64))
	ah = base.I64_div_u_s(y, d)
	ai = l1 << (uint(f) % 64)
	aj = 4294967295
	ak = ai & aj
	al = j(v(ai) >> (uint(ag) % 64))
	am = r & aj
	z = y - ah*d
	g = ah
j:
	if 4294967295 < v(g) {
		goto k
	}
	if v(g*am) <= v(z<<32|al) {
		A = g
		goto l
	}
k:
	an = g + -1
	ao = z + d
	if v(ao) < 4294967296 {
		z = ao
		g = an
		goto j
	}
	A = an
l:
	B = al | y<<32 - A*r
	ap = base.I64_div_u_s(B, d)
	C = B - ap*d
	h = ap
m:
	if 4294967295 < v(h) {
		goto n
	}
	if v(h*am) <= v(C<<32|ak) {
		D = h
		goto o
	}
n:
	aq = h + -1
	ar = C + d
	if v(ar) < 4294967296 {
		C = ar
		h = aq
		goto m
	}
	D = aq
o:
	aF = j(v(B<<32|ak-D*r) >> (uint(f) % 64))
	aG = D
	aH = A
	L = 0
p:
	aI = aG + aH<<32
	if l5 == 0 {
		Y = aI
		Z = L
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8))) = 0
	*J(p.Add(a, u(l5))) = aF
	Y = aI
	Z = L
	goto b
d:
	aa = base.B2i32(v(l3) <= v(l1))
	goto e
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8))) = l2
	w = 0
	goto a
h:
	ab = base.I32_wrap_i64(base.I64_clz(l4))
	ac = base.I32_wrap_i64(base.I64_clz(l2))
	c = ab - ac
	if c < 0 {
		aS = l1
		aT = l2
		X = af
		goto q
	}
	if c&64 == 0 {
		goto r
	}
	N = 0
	O = l3 << (uint(base.I64_extend_i32_u(c+-64)) % 64)
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = O
	aV = *J(p.Add(a, u(b)))
	aW = *J(p.Add(a, v(u(b))+8))
	P = l1
	R = l2
	S = aW
	T = aV
	U = 0
	x = ab ^ -1 + ac
	t = P
	Q = R
	o = S
	q = T
	aK = U
	ad = x
s:
	aL = -1
	aM = o + (Q ^ aL) + base.I64_extend_i32_u(base.B2i32(v(q+(t^aL)) < v(q)))
	V = 63
	aN = aM >> (uint(V) % 64)
	aO = aN & q
	aP = Q - aN&o - base.I64_extend_i32_u(base.B2i32(v(t) < v(aO)))
	W = 1
	aQ = aK<<(uint(W)%64) | j(v(aM)>>(uint(V)%64))
	aR = t - aO
	ae = ad + 1
	if ae != 0 {
		P = aR
		R = aP
		S = j(v(o) >> (uint(W) % 64))
		T = j(v(q)>>(uint(W)%64)) | o<<(uint(V)%64)
		U = aQ
		x = ae
		t = P
		Q = R
		o = S
		q = T
		aK = U
		ad = x
		goto s
	}
	aS = aR
	aT = aP
	X = aQ
q:
	if l5 == 0 {
		w = X
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8))) = aT
	*J(p.Add(a, u(l5))) = aS
	w = X
	goto a
i:
	as = base.I64_div_u_s(l2, l3)
	k = base.I64_clz(l3)
	E = (l2-as*l3)<<(uint(k)%64) | j(v(j(v(l1)>>1))>>(uint(k^-1)%64))
	s = l3 << (uint(k) % 64)
	at = 32
	e = j(v(s) >> (uint(at) % 64))
	au = base.I64_div_u_s(E, e)
	av = l1 << (uint(k) % 64)
	aw = 4294967295
	ax = av & aw
	ay = j(v(av) >> (uint(at) % 64))
	az = s & aw
	F = E - au*e
	l = au
t:
	if 4294967295 < v(l) {
		goto u
	}
	if v(l*az) <= v(F<<32|ay) {
		G = l
		goto v
	}
u:
	aA = l + -1
	aB = F + e
	if v(aB) < 4294967296 {
		F = aB
		l = aA
		goto t
	}
	G = aA
v:
	H = E<<32 | ay - G*s
	aC = base.I64_div_u_s(H, e)
	I = H - aC*e
	n = aC
w:
	if 4294967295 < v(n) {
		goto x
	}
	if v(n*az) <= v(I<<32|ax) {
		K = n
		goto y
	}
x:
	aD = n + -1
	aE = I + e
	if v(aE) < 4294967296 {
		I = aE
		n = aD
		goto w
	}
	K = aD
y:
	aF = j(v(H<<32|ax-K*s) >> (uint(k) % 64))
	aG = K
	aH = G
	L = as
	goto p
r:
	if c == 0 {
		N = l3
		O = l4
		goto c
	}
	aJ = base.I64_extend_i32_u(c)
	N = l3 << (uint(aJ) % 64)
	O = j(v(l3)>>(uint(base.I64_extend_i32_u(64-c))%64)) | l4<<(uint(aJ)%64)
	goto c
}
func Fn12170(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, e, z, A, C i
	var ap, D, E, aq, f, ar, as, at, j, c, F, l, n, G, H, au i
	var J, av, K, aw, L, d, N, o, ax, O, q, P, ay, Q, az, aA i
	var aB, aC, R, S, r, T, aD, U, s, V, aE, W, aF, aG, aH, aI i
	var X, Y, t, Z, aJ, g, aK, aa, h, aL, aM, w, aN, aO, aP, aQ i
	var aR, aS, aT, ab, aU, aV, aW, x, ac, ad, aX, aY, aZ, a0, a1 i
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if y == 0 {
		goto g
	}
	ae = *I(p.Add(a, v(u(l0))+116))
	af = Fn12008(m, l1, y, ae, 15)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af != 0 {
		goto d
	}
g:
	ah = *I(p.Add(a, u(l0)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 664, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	al = *I(p.Add(a, v(u(l0))+116))
	am = *I(p.Add(a, v(u(l0))+128))
	an = Fn13018(m, l0, aj, al, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an != 0 {
		goto d
	}
	e = i(*B(p.Add(a, v(u(l0))+98)))
	z = e + -14
	A = z & 255
	if 5 < u(A) {
		goto h
	}
	if i(base.Ui32(i(57))>>(uint(A)%32))&1 != 0 {
		goto i
	}
h:
	if u(e) < 17 {
		goto j
	}
	C = e + -226
k:
	D = C
l:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D<<2+i(k[8]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = E
	if E != 0 {
		goto a
	}
	aq = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 1))) = b(aq)
	f = *I(p.Add(a, v(u(l0))+128))
	if f != 0 {
		goto m
	}
	ar = *I(p.Add(a, v(u(l0))+188))
	o = ar
n:
	if o == 0 {
		goto a
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 98, 1))))
	switch ax + -7 {
	case 0, 5:
		goto o
	default:
	case 4:
		goto p
	}
a:
	aX = *I(p.Add(a, v(u(l0))+128))
	aY = *I(p.Add(a, v(u(l0))+116))
	Fn12050(m, aX, aY, 117732)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = i(*B(p.Add(a, v(u(l0))+98)))
	if a0 != 245 {
		goto q
	}
	a1 = 15
	*B(p.Add(a, v(u(l0))+98)) = b(a1)
q:
	return 0
d:
	return 1
b:
	return 0
i:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(z&255<<2)), 9919072, 4)))
	D = ap
	goto l
j:
	C = e
	goto k
m:
	as = *I(p.Add(a, v(u(l0))+188))
	at = *I(p.Add(a, v(u(l0))+116))
	j = at
	c = as
	F = f
r:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 98, 1))))
	if 19 < u(n) {
		d = c
		goto c
	}
	if i(1)<<(uint(n)%32)&949376 == 0 {
		d = c
		goto c
	}
	if c == 0 {
		goto s
	}
	G = 0
	H = (n + -7) & 255
	if 6 < u(H) {
		J = G
		goto t
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(H<<2)), 9919096, 4)))
	J = au
t:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	K = (av + -7) & 255
	if 6 < u(K) {
		L = G
		goto u
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(K<<2)), 9919096, 4)))
	L = aw
u:
	if u(J) <= u(L) {
		d = c
		goto c
	}
s:
	*I(p.Add(a, v(u(l0))+188)) = l
	d = l
c:
	N = F + -1
	if N != 0 {
		j = j + 4
		c = d
		F = N
		goto r
	}
	o = d
	goto n
e:
	aK = *I(p.Add(a, v(u(l0))+188))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 98, 1))))
	if aa == 10 {
		goto a
	}
	if g == 0 {
		goto a
	}
	switch aa + -7 {
	case 0, 5:
		goto v
	default:
		h = 0
	case 4:
		goto w
	}
f:
	aL = *I(p.Add(a, v(u(l0))+80))
	aM = i(*B(p.Add(a, v(u(l0))+98)))
	if aM == 5 {
		goto x
	}
	w = aL
y:
	aN = *I(p.Add(a, u(l0)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 84, 4)))
	aP = m.T0[aO].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if aP != 0 {
		ab = w
		goto z
	}
	aR = *I(p.Add(a, v(u(l0))+44))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 88, 4)))
	aT = base.I32_div_u_s(w, aS)
	ab = aT
z:
	if u(h) <= u(ab) {
		goto a
	}
	aU = 31
	*B(p.Add(a, v(u(l0))+104)) = b(aU)
	aV = *I(p.Add(a, v(u(l0))+44))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 88, 4)))
	x = aW * h
	*I(p.Add(a, v(u(l0))+80)) = x
	if u(x) < 16777216 {
		goto A
	}
	ac = -5
B:
	if u(x) < 65536 {
		goto C
	}
	ad = ac
D:
	*B(p.Add(a, v(u(l0))+98)) = b(ad)
	goto a
o:
	if f == 0 {
		goto a
	}
	U = 0
	s = U
	V = U
E:
	aE = *I(p.Add(a, v(u(l0))+116))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aE+s)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 216, 4)))
	aH = m.T0[aG].(func(*base.Module, i) i)(m, W)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	X = i(*B(p.Add(a, v(u(l0))+192)))
	Y = aH & 255
	if u(Y) < u(X) {
		goto F
	}
	t = Y
G:
	*B(p.Add(a, v(u(l0))+192)) = b(t)
	Z = V + 1
	aJ = *I(p.Add(a, v(u(l0))+128))
	if u(Z) < u(aJ) {
		s = s + 4
		V = Z
		goto E
	}
	g = t
	goto e
p:
	if f == 0 {
		goto a
	}
	O = 0
	q = O
	P = O
H:
	ay = *I(p.Add(a, v(u(l0))+116))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(ay+q)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 212, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, Q)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	R = i(*B(p.Add(a, v(u(l0))+192)))
	S = aB & 255
	if u(S) < u(R) {
		goto I
	}
	r = S
J:
	*B(p.Add(a, v(u(l0))+192)) = b(r)
	T = P + 1
	aD = *I(p.Add(a, v(u(l0))+128))
	if u(T) < u(aD) {
		q = q + 4
		P = T
		goto H
	}
	g = r
	goto e
I:
	r = R
	goto J
F:
	t = X
	goto G
w:
	h = g + 11
	goto f
v:
	h = g + 20
	goto f
x:
	w = 22
	goto y
A:
	ac = -6
	goto B
C:
	ad = 15
	goto D
}
func Fn13853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, as, c, P, Q, at, R, S, x, T, y, au, av, aw, ax, ay i
	var d, az, U, V, f, g, aA, z, A, aB, aC, k, aD, W, l, X i
	var Y, aE, Z, aa, ab, ac, ad, n, aF, ae, e, aG, af, ag, o, q i
	var aH, C, D, aI, aJ, r, E, aK, F, G, ah, ai, aj, s, aL, ak i
	var aM, aN, t, K, al, am, an, L, ao, ap, aO, aP, aq i
	var ar, aQ, aR, aS, aT, aU, N, aV, aW, O j
	w = 0
	ar = 0
	as = m.G0
	c = as - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = w
	*J(p.Add(a, v(u(l0))+64)) = ar
	*I(p.Add(a, v(u(l0))+56)) = w
	*J(p.Add(a, v(u(l0))+48)) = ar
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+60)) = P
	*I(p.Add(a, v(u(l0))+44)) = P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	if Q != R {
		goto f
	}
	S = 0
	t = S
	K = S
g:
	if t != 0 {
		goto h
	}
	al = 0
i:
	am = 1
	Fn13854(m, K, K+t<<4, al, am)
	a = m.M
	an = *I(p.Add(a, v(u(l0))+64))
	L = *I(p.Add(a, v(u(l0))+68))
	if L != 0 {
		goto j
	}
	ao = 0
k:
	ap = 1
	Fn13855(m, an, an+L<<3, ao, ap)
	a = m.M
	aO = i(*B(p.Add(a, v(u(l0))+33)))
	aP = aO ^ ap
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 1))) = b(aP)
	aq = w
l:
	m.G0 = c + 48
	return aq
f:
	x = Q
m:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = y
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(y)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(y)
	*J(p.Add(a, v(u(c))+16)) = 0
	au = 257
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 2))) = h(au)
	*J(p.Add(a, v(u(c))+32)) = j(-9223372036854775807 - 1)
	av = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 792, 4)))
	ax = m.T0[aw].(func(*base.Module, i, i) i)(m, T, c+8)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto n
	}
	aQ = *J(p.Add(a, v(u(c))+16))
	if aQ < 1 {
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+52))
	az = *I(p.Add(a, v(u(l0))+56))
	if d != az {
		n = d
		goto c
	}
	U = d << 1
	V = 20
	if u(V) < u(U) {
		goto o
	}
	f = V
p:
	if u(f) <= u(d) {
		n = d
		goto c
	}
	g = *I(p.Add(a, v(u(l0))+44))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	z = *I(p.Add(a, v(u(g))+4))
	A = f << 4
	if u(aA-z) < u(A) {
		goto q
	}
	*I(p.Add(a, v(u(g))+4)) = z + A
	k = z
r:
	if k == 0 {
		goto b
	}
	aD = *I(p.Add(a, v(u(l0))+52))
	if aD != 0 {
		goto s
	}
	ad = 0
t:
	*I(p.Add(a, v(u(l0))+56)) = f
	*I(p.Add(a, v(u(l0))+48)) = k
	n = ad
c:
	*I(p.Add(a, v(u(l0))+52)) = n + 1
	aF = *I(p.Add(a, v(u(l0))+48))
	ae = aF + n<<4
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = aT
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae+8)), 0, 8))) = aU
b:
	N = *J(p.Add(a, v(u(c))+32))
	if N == j(-9223372036854775807-1) {
		goto d
	}
	e = *I(p.Add(a, v(u(l0))+68))
	aG = *I(p.Add(a, v(u(l0))+72))
	if e != aG {
		s = e
		O = N
		goto e
	}
	af = e << 1
	ag = 20
	if u(ag) < u(af) {
		goto u
	}
	o = ag
v:
	if u(o) <= u(e) {
		s = e
		O = N
		goto e
	}
	q = *I(p.Add(a, v(u(l0))+60))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	C = *I(p.Add(a, v(u(q))+4))
	D = o << 3
	if u(aH-C) < u(D) {
		goto w
	}
	*I(p.Add(a, v(u(q))+4)) = C + D
	r = C
x:
	if r == 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(l0))+68))
	if E == 0 {
		goto y
	}
	aK = *I(p.Add(a, v(u(l0))+64))
	F = aK
	G = r
	ah = E
z:
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = aV
	ai = 8
	aj = ah + -1
	if aj != 0 {
		F = F + ai
		G = G + ai
		ah = aj
		goto z
	}
y:
	*I(p.Add(a, v(u(l0))+72)) = o
	*I(p.Add(a, v(u(l0))+64)) = r
	aW = *J(p.Add(a, v(u(c))+32))
	s = E
	O = aW
e:
	*I(p.Add(a, v(u(l0))+68)) = s + 1
	aL = *I(p.Add(a, v(u(l0))+64))
	*J(p.Add(a, base.MemoryEA(m, v(u(aL+s<<3)), 0, 8))) = O
d:
	ak = *I(p.Add(a, u(x)))
	if ak != R {
		x = ak
		goto m
	}
	aM = *I(p.Add(a, v(u(l0))+48))
	aN = *I(p.Add(a, v(u(l0))+52))
	t = aN
	K = aM
	goto g
n:
	aq = 1
	goto l
a:
	return 0
o:
	f = U
	goto p
q:
	aB = Fn52150(m, g, A)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	k = aB
	goto r
s:
	W = 0
	l = W
	X = W
A:
	Y = k + l
	aE = *I(p.Add(a, v(u(l0))+48))
	Z = aE + l
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = aR
	aa = 8
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(Z+aa)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Y+aa)), 0, 8))) = aS
	ab = X + 1
	ac = *I(p.Add(a, v(u(l0))+52))
	if u(ab) < u(ac) {
		l = l + 16
		X = ab
		goto A
	}
	ad = ac
	goto t
u:
	o = af
	goto v
w:
	aI = Fn52150(m, q, D)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	r = aI
	goto x
h:
	al = 62 - base.I32_clz(t)<<1
	goto i
j:
	ao = 62 - base.I32_clz(L)<<(uint(am)%32)
	goto k
}
func Fn16635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, c, r, K, L, g, h, l, N, O, s, t, n, P, Q, w i
	var x, y, R, T, U, V, W, X, Y, Z, aa, ab, ac, ad, e, ae i
	var af, o, ag, ah, ai, aj, d, z, ak, al, am, an, A, C, ao, ap i
	var aq, ar, as, at, au, av, aw, ax, ay, f, az, aA, aB, aC, aD, D i
	var aE, aF, aG, aH, aI, aJ, aK, aL, E, aM, aN, aO, aP, aQ, aR, aS i
	var aT, F, aU, aV, aW, q, G i
	var aX, aY, aZ j
	_, _, _ = ar, au, ax
	H = m.G0
	c = H - 48
	m.G0 = c
	r = l0 + 488
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 492, 1))))
	if K == 0 {
		goto h
	}
	L = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 493, 1))) = b(L)
	g = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 6936, 4)))
	if h != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+16)) = 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = 0
	*J(p.Add(a, u(c))) = 0
c:
	ab = 0
	*B(p.Add(a, v(u(l0))+88)) = b(ab)
	ac = Fn16602(m, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac != 0 {
		f = 1
		goto d
	}
	e = *I(p.Add(a, v(u(l0))+8))
	Fn27324(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 205, 1))) = b(af)
	o = 1
	ag = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 372, 4))) = o
	ah = *I(p.Add(a, v(u(l0))+4))
	ai = Fn27316(m, ah, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai != 0 {
		f = o
		goto d
	}
	d = *I(p.Add(a, v(u(e))+4))
	z = 0
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 468, 4)))
	am = m.T0[al].(func(*base.Module, i, i, i) i)(m, d, z, z)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am == 0 {
		goto k
	}
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 260, 4))) = A
	*B(p.Add(a, v(u(d))+177)) = b(A)
	f = o
d:
	az = i(*B(p.Add(a, u(c))))
	if az&1 == 0 {
		goto l
	}
	aA = *I(p.Add(a, v(u(c))+4))
	aB = *I(p.Add(a, v(u(c))+8))
	aC = i(*B(p.Add(a, v(u(c))+2)))
	aD = i(*B(p.Add(a, v(u(c))+1)))
	if aD != 0 {
		goto m
	}
	D = 2
n:
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 10214465, 1))))
	Fn20663(m, aA, aB, aC, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto o
	}
l:
	aH = i(*B(p.Add(a, v(u(c))+16)))
	if aH&1 == 0 {
		goto p
	}
	aI = *I(p.Add(a, v(u(c))+20))
	aJ = *I(p.Add(a, v(u(c))+24))
	aK = i(*B(p.Add(a, v(u(c))+18)))
	aL = i(*B(p.Add(a, v(u(c))+17)))
	if aL != 0 {
		goto q
	}
	E = 2
r:
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 10214465, 1))))
	Fn20663(m, aI, aJ, aK, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto s
	}
p:
	aP = i(*B(p.Add(a, v(u(c))+32)))
	if aP&1 == 0 {
		q = f
		goto g
	}
	aQ = *I(p.Add(a, v(u(c))+36))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	aS = i(*B(p.Add(a, v(u(c))+34)))
	aT = i(*B(p.Add(a, v(u(c))+33)))
	if aT != 0 {
		goto t
	}
	F = 2
u:
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 10214465, 1))))
	Fn20663(m, aQ, aR, aS, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto v
	}
	q = f
g:
	m.G0 = c + 48
	return q
e:
	aw = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = Fn10058(m, c+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
a:
	return 0
w:
	f = ao
	goto d
f:
	at = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = Fn10058(m, c+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto e
	}
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto e
h:
	U = *I(p.Add(a, v(u(l0))+104))
	V = *I(p.Add(a, v(u(l0))+108))
	W = *I(p.Add(a, v(u(l0))+112))
	X = *I(p.Add(a, v(u(l0))+92))
	Y = *I(p.Add(a, v(u(l0))+8))
	Z = Fn16601(m, r, l1, U, V, W, X, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = Z
	goto g
i:
	G = g + i(k[9])
	l = g + 6936
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if N != 0 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+16)) = 0
	n = h
y:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if P != 0 {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = 0
	*J(p.Add(a, u(c))) = 0
	y = n
A:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if R == 0 {
		goto c
	}
	Fn20658(m, c, l, 0, 123816, 128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	goto c
x:
	Fn20658(m, c+32, l, 1, 0, 128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = t
	*J(p.Add(a, v(u(c))+16)) = 0
	if s == t {
		goto j
	}
	n = s
	goto y
z:
	Fn20658(m, c+16, l, 1, 36300, 128)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = x
	*J(p.Add(a, u(c))) = 0
	if w == x {
		goto c
	}
	y = w
	goto A
b:
	aq = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = Fn10058(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto f
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto f
k:
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 260, 4))) = C
	*B(p.Add(a, v(u(d))+177)) = b(C)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4))) = 1
	ao = Fn16632(m, l0, e, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto w
o:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	D = 3
	goto n
s:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	E = 3
	goto r
v:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	F = 3
	goto u
}
func Fn16967(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, c, E, F, G, H, J, K, L, N, O, e, P, Q, x, R i
	var S, T, l, U, V, W, X, Y, y, Z, aa, ab, ac, g, ad, ae i
	var q, af, ag, ah, ai, aj, z, ak, al, r, am, f, an, ao, A, ap i
	var aq, ar, n, as, at, au, av, o, aw, ax, ay, az, aA, aB, aC, s i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, C, aP, h, aQ i
	var aR, t, aS, aT, aU, k, aV, aW, w, aX, aY, aZ, d i
	var a0, a1, a2, a3 j
	_, _ = U, aH
	D = m.G0
	c = D - 32
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 236, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 228, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8964, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 72, 4)))
	if J != 3 {
		goto h
	}
	K = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(K)
	d = 1
a:
	m.G0 = c + 32
	return d
h:
	L = i(*B(p.Add(a, v(u(l0))+108)))
	if L != 1 {
		goto f
	}
	N = *I(p.Add(a, v(u(l0))+164))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 370, 1))))
	if O != 1 {
		goto f
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 1))))
	if P != 1 {
		goto i
	}
	Q = *I(p.Add(a, u(e)))
	l = Q
j:
	U = Fn28870(m, l, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	X = *I(p.Add(a, v(u(l))+8))
	if W != X {
		goto k
	}
	Y = 1
	*B(p.Add(a, v(u(l0))+106)) = b(Y)
	d = 0
	goto a
l:
	if au == 0 {
		goto m
	}
	aP = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aP)
	h = 1
	aQ = i(*B(p.Add(a, v(u(c))+24)))
	if aQ != h {
		d = h
		goto a
	}
	aR = i(*B(p.Add(a, v(u(c))+4)))
	if aR&1 != 0 {
		d = h
		goto a
	}
	t = *I(p.Add(a, u(c)))
	if t == 0 {
		d = h
		goto a
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	m.T0[aT].(func(*base.Module, i))(m, t)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	d = h
	goto a
k:
	C = 0
	*B(p.Add(a, v(u(l0))+106)) = b(C)
	d = C
	goto a
c:
	aG = i(m.ExcTag)
	a2 = j(m.ExcVals[0])
	m.ExcPending = 0
	if aG == 0 {
		goto n
	}
	m.ExcPending = 1
b:
	return 0
f:
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(y)
	*B(p.Add(a, v(u(c))+4)) = b(y)
	*I(p.Add(a, u(c))) = 0
	Z = *I(p.Add(a, v(u(l0))+116))
	aa = Fn17339(m, Z, 0, 355656, l0+212, l0+232, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	if aa == 0 {
		goto o
	}
	ac = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ac)
	g = 1
	ad = i(*B(p.Add(a, v(u(c))+24)))
	if ad != g {
		d = g
		goto a
	}
	ae = i(*B(p.Add(a, v(u(c))+4)))
	if ae&1 != 0 {
		d = g
		goto a
	}
	q = *I(p.Add(a, u(c)))
	if q == 0 {
		d = g
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	m.T0[ag].(func(*base.Module, i))(m, q)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	d = g
	goto a
i:
	x = Fn28850(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	S = 1
	*B(p.Add(a, v(u(e))+24)) = b(S)
	*I(p.Add(a, u(e))) = x
	T = 0
	*B(p.Add(a, v(u(e))+4)) = b(T)
	l = x
	goto j
d:
	aA = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if aB != 1 {
		goto e
	}
	aC = i(*B(p.Add(a, v(u(c))+4)))
	if aC&1 != 0 {
		goto e
	}
	s = *I(p.Add(a, u(c)))
	if s == 0 {
		goto e
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	m.T0[aE].(func(*base.Module, i))(m, s)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
e:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto c
o:
	ai = i(*B(p.Add(a, v(u(c))+24)))
	if ai != 1 {
		goto p
	}
	aj = *I(p.Add(a, u(c)))
	r = aj
q:
	am = 1
	*B(p.Add(a, v(u(c))+4)) = b(am)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 1))))
	if an != 1 {
		goto r
	}
	ao = *I(p.Add(a, u(f)))
	n = ao
s:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	at = *I(p.Add(a, v(u(n))+8))
	au = Fn28843(m, n, (as-at)>>2, r)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		o = 0
		goto g
	}
	goto l
p:
	z = Fn28850(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	al = 1
	*B(p.Add(a, v(u(c))+24)) = b(al)
	*I(p.Add(a, u(c))) = z
	r = z
	goto q
g:
	aw = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if o == 0 {
		goto t
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	m.T0[ay].(func(*base.Module, i))(m, o)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
t:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto d
r:
	A = Fn28850(m, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		o = r
		goto g
	}
	aq = 1
	*B(p.Add(a, v(u(f))+24)) = b(aq)
	*I(p.Add(a, u(f))) = A
	ar = 0
	*B(p.Add(a, v(u(f))+4)) = b(ar)
	n = A
	goto s
n:
	m.G0 = c
	aH = Fn9042(m, i(a2))
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	Fn25232(m, 355656)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto u
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(aN)
	Fn9043(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	d = 1
	goto a
u:
	aK = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		{
			m.ExcTag = u(aK)
			m.ExcVals[0] = v(a3)
			m.ExcPending = 1
		}
		goto b
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	k = 0
	*B(p.Add(a, v(u(l0))+106)) = b(k)
	aV = i(*B(p.Add(a, v(u(c))+24)))
	if aV != 1 {
		d = k
		goto a
	}
	aW = i(*B(p.Add(a, v(u(c))+4)))
	if aW&1 != 0 {
		d = k
		goto a
	}
	w = *I(p.Add(a, u(c)))
	if w == 0 {
		d = k
		goto a
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 4, 4)))
	m.T0[aY].(func(*base.Module, i))(m, w)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	d = k
	goto a
}
func Fn17629(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, Q, E, R, S, q, T, f, U, F, V, W, r, X, g i
	var Y, G, Z, aa, s, d, ab, t, H, ac, ad, ae, w, af, h, ag i
	var K, ah, ai, x, aj, k, ak, L, al, am, y, an, ao, ap, z, aq i
	var l, ar, N, as, at, A, au, n, av, O, aw, ax, C, ay, o, az i
	var P, aA, aB, D i
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL j
	c = l1
	if 127 < u(c) {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	E = *I(p.Add(a, v(u(e))+12))
	if 0 < Q-E {
		q = E
		goto c
	}
	Fn17613(m, e, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(e))+12))
	q = S
c:
	*I(p.Add(a, v(u(e))+12)) = q + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(c)
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = aC + 1
	return
b:
	if 2047 < u(c) {
		goto d
	}
	T = i(u(c)>>6) | -64
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	F = *I(p.Add(a, v(u(f))+12))
	if 0 < U-F {
		r = F
		goto e
	}
	Fn17613(m, f, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(f))+12))
	r = W
e:
	*I(p.Add(a, v(u(f))+12)) = r + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(T)
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = aD + 1
	X = c&63 | -128
	g = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	G = *I(p.Add(a, v(u(g))+12))
	if 0 < Y-G {
		s = G
		goto f
	}
	Fn17613(m, g, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(g))+12))
	s = aa
f:
	*I(p.Add(a, v(u(g))+12)) = s + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(X)
	aE = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+8)) = aE + 1
	return
a:
	return
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	t = *I(p.Add(a, v(u(d))+12))
	H = ab - t
	if 65535 < u(c) {
		goto g
	}
	ac = i(u(c)>>12) | -32
	if 0 < H {
		w = t
		goto h
	}
	Fn17613(m, d, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(d))+12))
	w = ae
h:
	*I(p.Add(a, v(u(d))+12)) = w + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(ac)
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = aF + 1
	af = i(u(c)>>6)&63 | -128
	h = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	K = *I(p.Add(a, v(u(h))+12))
	if 0 < ag-K {
		x = K
		goto i
	}
	Fn17613(m, h, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(h))+12))
	x = ai
i:
	*I(p.Add(a, v(u(h))+12)) = x + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(af)
	aG = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+8)) = aG + 1
	aj = c&63 | -128
	k = *I(p.Add(a, u(l0)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	L = *I(p.Add(a, v(u(k))+12))
	if 0 < ak-L {
		y = L
		goto j
	}
	Fn17613(m, k, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(k))+12))
	y = am
j:
	*I(p.Add(a, v(u(k))+12)) = y + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(aj)
	aH = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+8)) = aH + 1
	return
g:
	an = i(u(c)>>18) | -16
	if 0 < H {
		z = t
		goto k
	}
	Fn17613(m, d, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, v(u(d))+12))
	z = ap
k:
	*I(p.Add(a, v(u(d))+12)) = z + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(an)
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = aI + 1
	aq = i(u(c)>>12)&63 | -128
	l = *I(p.Add(a, u(l0)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	N = *I(p.Add(a, v(u(l))+12))
	if 0 < ar-N {
		A = N
		goto l
	}
	Fn17613(m, l, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, v(u(l))+12))
	A = at
l:
	*I(p.Add(a, v(u(l))+12)) = A + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(aq)
	aJ = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+8)) = aJ + 1
	au = i(u(c)>>6)&63 | -128
	n = *I(p.Add(a, u(l0)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	O = *I(p.Add(a, v(u(n))+12))
	if 0 < av-O {
		C = O
		goto m
	}
	Fn17613(m, n, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, v(u(n))+12))
	C = ax
m:
	*I(p.Add(a, v(u(n))+12)) = C + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(au)
	aK = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+8)) = aK + 1
	ay = c&63 | -128
	o = *I(p.Add(a, u(l0)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	P = *I(p.Add(a, v(u(o))+12))
	if 0 < az-P {
		D = P
		goto n
	}
	Fn17613(m, o, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, v(u(o))+12))
	D = aB
n:
	*I(p.Add(a, v(u(o))+12)) = D + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(ay)
	aL = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+8)) = aL + 1
	return
}
func Fn18748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var B, b, e, C, q, D, c, d, r, E, F, s, G, H, K, L i
	var N, g, O, P, Q, h, R, T, U, t, k, V, W, X, Y, Z i
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, w, x i
	var ao, ap, aq, ar, as, y, at, au, av, aw, ax, ay, az, aA, f, aB i
	var aC, aD, aE, z, l, A, n, o, aF i
	var aG, aH, aI, aJ, aK, aL j
	_, _ = az, aD
	B = m.G0
	b = B - 112
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = e
	base.MemoryFill(m, b+68, i(0), i(40))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = C
	*I(p.Add(a, v(u(e))+184)) = b + 64
	q = l2 + 4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = D
e:
	if c == q {
		goto f
	}
	d = c + 16
	if l3 == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	if r == 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if F < 0 {
		goto j
	}
	s = d
k:
	G = Fn23983(m, r, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+40)) = 0
	Fn18751(m, b+52, l4, d, d, b+40)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
l:
	z = *I(p.Add(a, v(u(c))+4))
	if z == 0 {
		goto m
	}
	l = z
n:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if A != 0 {
		l = A
		goto n
	}
	c = l
	goto e
f:
	aD = Fn46843(m, b+64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto g
	}
	m.G0 = b + 112
	return base.B2i32(c != q)
c:
	aB = i(*S(p.Add(a, v(u(b))+63)))
	if -1 < aB {
		goto o
	}
	aC = *I(p.Add(a, v(u(b))+52))
	Fn9058(m, aC)
	a = m.M
o:
	switch f {
	case 0, 3:
		goto l
	default:
		goto f
	}
p:
	f = 0
	goto c
a:
	ay = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	az = Fn46843(m, b+64)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto g
	}
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
g:
	return 0
d:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 480, 4)))
	g = Fn18321(m, b+40, L, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(l1))+16))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 484, 4)))
	h = Fn18321(m, b+28, P, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto h
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if U < 0 {
		goto q
	}
	t = d
r:
	k = Fn11138(m, b+16, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto i
	}
	Fn49204(m, b+52, g, h, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto s
	}
	ag = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < ag {
		goto t
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9058(m, ah)
	a = m.M
t:
	ai = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < ai {
		goto u
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9058(m, aj)
	a = m.M
u:
	ak = i(*S(p.Add(a, v(u(b))+51)))
	if -1 < ak {
		goto v
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, al)
	a = m.M
v:
	*I(p.Add(a, v(u(b))+28)) = 0
	am = Fn46934(m, e, b+52, b+28)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	w = 1
	if am != 0 {
		f = w
		goto c
	}
	x = *I(p.Add(a, v(u(b))+28))
	if x != 0 {
		goto w
	}
	*I(p.Add(a, v(u(b))+16)) = 8
	Fn18751(m, b+40, l4, d, d, b+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	f = 3
	goto c
j:
	s = E
	goto k
h:
	ad = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < ae {
		goto x
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, af)
	a = m.M
x:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto a
i:
	aa = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
	if -1 < ab {
		goto y
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9058(m, ac)
	a = m.M
y:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto h
q:
	t = T
	goto r
s:
	X = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < Y {
		goto z
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9058(m, Z)
	a = m.M
z:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto i
b:
	av = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 63, 1))))
	if -1 < aw {
		goto A
	}
	ax = *I(p.Add(a, v(u(b))+52))
	Fn9058(m, ax)
	a = m.M
A:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto a
w:
	ap = Fn46944(m, e, x)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap == 0 {
		goto B
	}
	ar = *I(p.Add(a, v(u(c))+16))
	as = i(*S(p.Add(a, v(u(c))+27)))
	aJ = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(b))+4)) = aJ
	if as < 0 {
		goto C
	}
	y = d
D:
	*I(p.Add(a, u(b))) = y
	Fn52178(m, 3626, 0, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	f = w
	goto c
B:
	*I(p.Add(a, v(u(b))+16)) = 9
	Fn18751(m, b+40, l4, d, d, b+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto p
C:
	y = ar
	goto D
m:
	n = c
E:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if base.B2i32(n == aF) == 0 {
		n = o
		goto E
	}
	c = o
	goto e
}
func Fn19069(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, l, q, aj, D, ak, al, am, h, N, an, ao, ap, f, aq, r i
	var ar, O, g, P, as, Q, R, at, au, S, T, s, t, av, aw, E i
	var n, ax, ay, az, w, c, aA, aB, aC, aD, aE, aF, aG, aH, V, aI i
	var aJ, e, aK, aL, aM, x, aN, aO, aP, aQ, y, aR, aS, W, X, aT i
	var z, aU, aV, aW, aX, F, aY, aZ, a0, a1, a2, Y, a3, a4, a5, a6 i
	var a7, a8, a9, ba, bb, bc, bd, G, H, A, Z, K, be, aa, bf, ab i
	var ac, bg, bh, bi, L, bj, bk, bl, ad, bm, bn, bo, bp, bq, br, bs i
	var C, bt, ae, bu, bv, bw, bx, by, bz, af, o, ag, bA, bB, bC, bD i
	var d i
	var ah, bE j
	_, _, _, _ = bh, bj, bv, bx
	ai = m.G0
	l = ai - 528
	m.G0 = l
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	D = *I(p.Add(a, v(u(q))+4))
	if u(aj-D) < 32 {
		goto g
	}
	*I(p.Add(a, v(u(q))+4)) = D + 32
	h = D
h:
	if h != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4))) = 0
	d = 1
b:
	m.G0 = l + 528
	return d
g:
	ak = Fn52150(m, q, 32)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		h = ak
		goto h
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
i:
	ah = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 8))) = ah
	*I(p.Add(a, base.MemoryEA(m, v(u(h+20)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 8))) = ah
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4))) = l0
	*I(p.Add(a, u(h))) = 10114928
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4))) = h
	N = 1
	an = Fn19070(m, l0, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		d = N
		goto b
	}
	ap = *I(p.Add(a, v(u(l0))+120))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 524, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4)))
	ar = m.G0
	O = 32
	g = ar - O
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4))) = f + O
	Fn13902(m, g+12, g+28)
	a = m.M
	P = *I(p.Add(a, v(u(g))+16))
	as = *I(p.Add(a, v(u(g))+28))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 8, 4)))
	if P == Q {
		c = 0
		goto d
	}
	R = *I(p.Add(a, v(u(g))+12))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 20, 4)))
	S = at + au<<2
	T = *I(p.Add(a, v(u(g))+24))
	s = P
	t = 0
j:
	if t == 0 {
		goto k
	}
	c = 0
d:
	m.G0 = g + 32
	if c == 0 {
		goto c
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 116, 4)))
	aC = m.T0[aB].(func(*base.Module, i) i)(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 23 {
		goto c
	}
	aE = *I(p.Add(a, u(l0)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 692, 4)))
	aG = m.T0[aF].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto c
	}
	V = 0
	Fn52178(m, 1242, V, V)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = N
	goto b
c:
	aJ = 1
	*B(p.Add(a, v(u(l0))+103)) = b(aJ)
	e = 0
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 1022, 1))))
	if aL&2 != 0 {
		d = e
		goto b
	}
	aM = *I(p.Add(a, v(u(l0))+120))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 16, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	aP = m.T0[aO].(func(*base.Module, i) i)(m, x)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 1 {
		F = x
		goto l
	}
	y = x
m:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 52, 4)))
	W = 2
	X = *I(p.Add(a, v(u(y))+36))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aR+aS<<(uint(W)%32)+i(u(X)>>6)&67108860)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(aT+X&255<<(uint(W)%32))), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	aW = m.T0[aV].(func(*base.Module, i) i)(m, z)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 1 {
		y = z
		goto m
	}
	F = z
l:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i) i)(m, F)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if u(a0+-2) < 3 {
		d = e
		goto b
	}
	if c == 0 {
		d = e
		goto b
	}
	a2 = *I(p.Add(a, v(u(f))+128))
	if a2 != 0 {
		d = e
		goto b
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))))
	if Y&4 != 0 {
		d = e
		goto b
	}
	if Y&8 != 0 {
		d = e
		goto b
	}
	a3 = *I(p.Add(a, v(u(f))+472))
	if a3 != 0 {
		d = e
		goto b
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 568, 4)))
	if a4 != 0 {
		d = e
		goto b
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 572, 4)))
	if a5 != 0 {
		d = e
		goto b
	}
	a6 = *I(p.Add(a, u(l0)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 692, 4)))
	a8 = m.T0[a7].(func(*base.Module, i) i)(m, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		d = e
		goto b
	}
	ba = *I(p.Add(a, v(u(l1))+1024))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 1168, 4)))
	if bb == 0 {
		goto n
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 52, 4)))
	G = 1249
	H = 0
	A = -40
o:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(k[10]))), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(k[11]))), 0, 4)))
	if G < K {
		goto e
	}
	if Z+K <= G {
		goto e
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 4, 4)))
	aa = 2
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be+(G-K)<<(uint(aa)%32)+H<<(uint(aa)%32))), 0, 4)))
	ac = bf
p:
	bg = *I(p.Add(a, v(u(f))+372))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bg
	bh = Fn9424(m, l+16, ac, l)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	L = 0
	bj = Fn24115(m, l1, 1249, L, L, l+16, L)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
n:
	bl = *I(p.Add(a, v(u(l0))+56))
	if bl == 0 {
		goto q
	}
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8)))
	*J(p.Add(a, v(u(c))+56)) = bE
	ad = 64
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+ad)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+ad)), 0, 1))) = b(bm)
q:
	bn = *I(p.Add(a, u(c)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 116, 4)))
	bp = m.T0[bo].(func(*base.Module, i) i)(m, c)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 15 {
		goto r
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4)))
	bs = *I(p.Add(a, v(u(l0))+120))
	C = l1 + 3268
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if bt&15 != 0 {
		goto s
	}
	ae = 0
	bu = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, C, i(4), 4))), base.Ui32(ae), base.Ui32(i(10))))
	if bu == ae {
		goto t
	}
s:
	bv = Fn9547(m, C, 0)
	a = m.M
t:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(br)), 20, 4))) = bw
	bx = Fn9550(m, C)
	a = m.M
r:
	by = *I(p.Add(a, v(u(l0))+120))
	Fn25500(m, by)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(f))+296))
	o = af
u:
	if o == 0 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4))) = r
	ag = *I(p.Add(a, v(u(o))+4))
	if ag != 0 {
		o = ag
		goto u
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 296, 4)))
	*I(p.Add(a, v(u(r))+296)) = af
	*I(p.Add(a, v(u(o))+4)) = bA
	*I(p.Add(a, v(u(f))+296)) = 0
v:
	bB = *I(p.Add(a, u(c)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 48, 4)))
	m.T0[bC].(func(*base.Module, i, i, i))(m, c, r, f)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	d = e
	goto b
w:
	c = E
	goto d
k:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(s)>>6)&67108860)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+s&255<<2)), 0, 4)))
	if t != 0 {
		goto x
	}
	E = aw
y:
	n = s + 1
z:
	if T != n {
		goto A
	}
	w = T
B:
	*I(p.Add(a, v(u(g))+16)) = w
	if w != Q {
		s = w
		t = E
		goto j
	}
	goto w
x:
	E = t
	goto y
C:
	w = n + 0
	goto B
A:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(n)>>6)&67108860)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+n&255<<2)), 0, 4)))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 109, 1))))
	if az != 0 {
		n = n + 1
		goto z
	}
	goto C
f:
	ac = 433701
	goto p
e:
	ab = A + 4
	if ab != 0 {
		H = Z + H
		A = ab
		goto o
	}
	goto f
	goto f
}
func Fn20223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aF, e, c, aG, N, C, O, aH, aI, P, aJ, aK, Q, R, D, aL i
	var aM, T, aN, q, U, aO, V, W, E, aP, aQ, X, aR, b, Y, n i
	var r, g, Z, o, F, aS, aT, aa, G, h, H, J, s, K, aU, aV i
	var ab, ac, ad, ae, t, w, aW, aX, aY, af, ag, ah, ai, aZ, aj, ak i
	var j, al, a0, a1, a2, a3, am, an, ao, a4, a5, ap, aq, ar, k, as i
	var a6, a7, a8, a9, at, au, ba, av, aw, ax, l, ay, bb, bc, bd, be i
	var az, aA, bf, x, aB, f, y, bg, z, bh, aC, L, aD, A, bi, aE i
	var d i
	aF = m.G0
	e = aF - 16
	m.G0 = e
	if u(l3) <= u(l2) {
		C = l2
		goto s
	}
	c = l2
t:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if aG != 32 {
		goto u
	}
	N = c + 1
	if N != l3 {
		c = N
		goto t
	}
	C = l3
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = C
	*I(p.Add(a, v(u(l1))+4)) = C
	d = 66
a:
	*I(p.Add(a, u(l1))) = d
	m.G0 = e + 16
	return
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = c
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 108, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 40, 4)))
	P = m.T0[aI].(func(*base.Module, i, i, i, i) i)(m, O, e+12, c, l3)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto d
	}
	if P < 1 {
		goto v
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if aK&3 != 0 {
		goto w
	}
	Q = i(*B(p.Add(a, u(c))))
	if Q != 95 {
		x = Q
		goto f
	}
w:
	R = *I(p.Add(a, v(u(l0))+68))
	D = c + P
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 108, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 40, 4)))
	T = m.T0[aM].(func(*base.Module, i, i, i, i) i)(m, R, e+12, D, l3)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto d
	}
	if T < 1 {
		b = D
		goto g
	}
	q = D
	U = T
x:
	aO = i(*B(p.Add(a, v(u(e))+12)))
	if aO&7 != 0 {
		goto h
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if u(V+-45) < 2 {
		goto h
	}
	if V != 95 {
		b = q
		goto g
	}
h:
	W = *I(p.Add(a, v(u(l0))+68))
	E = q + U
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 108, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 40, 4)))
	X = m.T0[aQ].(func(*base.Module, i, i, i, i) i)(m, W, e+12, E, l3)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto d
	}
	if 0 < X {
		q = E
		U = X
		goto x
	}
	b = E
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = b
	if u(l3) <= u(b) {
		goto b
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if Y == 58 {
		goto y
	}
	if Y != 40 {
		goto b
	}
	n = *I(p.Add(a, v(u(l1))+4))
	r = b - n
	switch r + -1 {
	case 0:
		goto i
	default:
	case 2:
		g = 14775232
		goto c
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	}
	g = 14775600
c:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if Z == 0 {
		goto i
	}
	o = g
	F = Z
C:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(o+16)), 0, 4)))
	if aS == 0 {
		goto j
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 4)))
	if r != aT {
		goto j
	}
	if r != 0 {
		goto D
	}
	af = 0
E:
	if af == 0 {
		goto F
	}
j:
	ag = o + 20
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if ah != 0 {
		o = ag
		F = ah
		goto C
	}
i:
	ai = 0
	*I(p.Add(a, v(u(l0))+48)) = ai
	aZ = 14774848
	aj = *I(p.Add(a, base.MemoryEA(m, 14774848, 4, 4)))
	if aj == ai {
		goto k
	}
	ak = b - n
	j = aZ
	al = aj
G:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(j+8)), 0, 4)))
	if ak != a0 {
		goto l
	}
	a1 = Fn9479(m, n, al, ak)
	a = m.M
	if a1 != 0 {
		goto l
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(j+12)), 0, 4)))
	*I(p.Add(a, v(u(l0))+44)) = a2
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	an = a3
H:
	d = an
	goto a
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = A + 1
	d = 115
	goto a
F:
	*I(p.Add(a, v(u(l0))+48)) = o
	d = 71
	goto a
f:
	aB = 1
	f = c + aB
	y = base.I32_extend8_s(x)
	if y < aB {
		goto m
	}
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 10193488, 1))))
	if bg == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = f
	d = y
	goto a
v:
	bf = i(*B(p.Add(a, u(c))))
	x = bf
	goto f
d:
	return
b:
	ba = 14775152
	av = *I(p.Add(a, v(u(l1))+4))
	aw = *I(p.Add(a, base.MemoryEA(m, 14775152, 4, 4)))
	if aw == 0 {
		goto n
	}
	ax = b - av
	l = ba
	ay = aw
J:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4)))
	if ax != bb {
		goto o
	}
	bc = Fn9479(m, av, ay, ax)
	a = m.M
	if bc != 0 {
		goto o
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l+12)), 0, 4)))
	*I(p.Add(a, v(u(l0))+44)) = bd
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aA = be
K:
	d = aA
	goto a
y:
	ao = b + 1
	if u(l3) <= u(ao) {
		goto b
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	if a4 != 58 {
		goto b
	}
	a5 = 14774928
	ap = *I(p.Add(a, v(u(l1))+4))
	aq = *I(p.Add(a, base.MemoryEA(m, 14774928, 4, 4)))
	if aq == 0 {
		goto p
	}
	ar = b - ap
	k = a5
	as = aq
L:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4)))
	if ar != a6 {
		goto q
	}
	a7 = Fn9479(m, ap, as, ar)
	a = m.M
	if a7 != 0 {
		goto q
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(k+12)), 0, 4)))
	*I(p.Add(a, v(u(l0))+44)) = a8
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	au = a9
M:
	d = au
	goto a
B:
	g = 14775520
	goto c
A:
	g = 14775408
	goto c
z:
	g = 14775296
	goto c
D:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if aa == 0 {
		ae = F
		goto N
	}
	G = n + 1
	h = F
	H = r + -1
	J = aa
O:
	s = J & 255
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if K == 0 {
		t = h
		w = s
		goto e
	}
	if H == 0 {
		t = h
		w = s
		goto e
	}
	if J&255 == K {
		goto P
	}
	aU = Fn9245(m, s)
	a = m.M
	aV = Fn9245(m, K)
	a = m.M
	if aU != aV {
		t = h
		w = s
		goto e
	}
P:
	ab = 1
	ac = h + ab
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if ad != 0 {
		G = G + ab
		h = ac
		H = H + -1
		J = ad
		goto O
	}
	ae = ac
N:
	t = ae
	w = 0
e:
	aW = Fn9245(m, w)
	a = m.M
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	aY = Fn9245(m, aX)
	a = m.M
	af = aW - aY
	goto E
k:
	an = 105
	goto H
l:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(j+20)), 0, 4)))
	if am != 0 {
		j = j + 16
		al = am
		goto G
	}
	goto k
p:
	au = 105
	goto M
q:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(k+20)), 0, 4)))
	if at != 0 {
		k = k + 16
		as = at
		goto L
	}
	goto p
n:
	aA = 105
	goto K
o:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l+20)), 0, 4)))
	if az != 0 {
		l = l + 16
		ay = az
		goto J
	}
	goto n
m:
	if u(y+-58) < 4294967286 {
		goto Q
	}
	if u(l3) <= u(f) {
		L = f
		goto r
	}
	z = f
R:
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if u(bh+-58) < 4294967286 {
		L = z
		goto r
	}
	aC = z + 1
	if u(aC) < u(l3) {
		z = aC
		goto R
	}
	L = l3
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = L
	d = 100
	goto a
Q:
	aD = x & 255
	if aD == 39 {
		goto S
	}
	if aD != 34 {
		goto T
	}
S:
	if u(l3) <= u(f) {
		goto U
	}
	A = f
V:
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if bi == x&255 {
		goto I
	}
	aE = A + 1
	if u(aE) < u(l3) {
		A = aE
		goto V
	}
U:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = l3
W:
	d = 65
	goto a
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = f
	goto W
}
func Fn20661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var H, d, J, n, K, L, N, O, P, Q, R, S, o, h, q, T i
	var r, s, U, w, x, V, W, j, y, X, Y, Z, aa, ab, ac, ad i
	var ae, af, ag, ah, ai, aj, ak, al, am, z, A, an, k, t, e, c i
	var ao, C, D, E, ap, f, aq, g, ar, as, l, F, G, at, au, av i
	var aw, ax, ay, az, aA, aB, aC i
	_, _, _, _, _, _, _, _, _, _, _ = Q, T, V, aa, ag, al, ao, ar, at, aw, aB
	H = m.G0
	d = H - 144
	m.G0 = d
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if J != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if n == 0 {
		goto f
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 3, 1))))
	L = 0
	*B(p.Add(a, v(u(n))+3)) = b(L)
	if K != 0 {
		goto g
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	O = *I(p.Add(a, v(u(l0))+92))
	if u(N) < u(O) {
		goto k
	}
	P = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l0))+96)) = P + 1
g:
	Fn20664(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+16))
	if o == 0 {
		goto f
	}
	h = 0
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))))
	T = base.B2i32(q == base.B2i32(l1 != h))
	if q == base.B2i32(l1 != h) {
		goto l
	}
	r = h
m:
	if l1 != 0 {
		j = r
		goto d
	}
	if q == base.B2i32(l1 != h) {
		j = r
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 148, 4)))
	w = U + 1
	*I(p.Add(a, v(u(s))+148)) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = w
	x = s + 152
	V = Fn9423(m, x, 24, 50691, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	y = x
n:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	Y = *I(p.Add(a, v(u(l0))+92))
	if u(X) < u(Y) {
		goto o
	}
	Z = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l0))+96)) = Z + 1
p:
	Fn20665(m, l0+92, y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(l0))+112))
	ae = *I(p.Add(a, v(u(l0))+92))
	if u(ad) < u(ae) {
		goto q
	}
	af = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l0))+96)) = af + 3
h:
	if l4 == 0 {
		goto i
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	aj = *I(p.Add(a, v(u(l0))+92))
	if u(ai) < u(aj) {
		goto r
	}
	ak = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l0))+96)) = ak + 1
i:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	if l5 == 0 {
		goto s
	}
	if u(A) < u(z) {
		goto t
	}
	an = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l0))+96)) = an + l3
e:
	if l4 == 0 {
		goto c
	}
	ay = *I(p.Add(a, v(u(l0))+112))
	az = *I(p.Add(a, v(u(l0))+92))
	if u(ay) < u(az) {
		goto u
	}
	aA = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l0))+96)) = aA + 1
c:
	m.G0 = d + 144
	return
d:
	if j == 0 {
		goto h
	}
	y = j
	goto n
f:
	j = l1
	goto d
k:
	Q = Fn9813(m, l0+100, 44)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto g
	}
a:
	return
l:
	r = l1
	goto m
o:
	aa = Fn9813(m, l0+100, 34)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto p
q:
	ag = Fn28764(m, l0+100, 1548889, 3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto h
r:
	al = Fn9813(m, l0+100, 34)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto i
s:
	if u(A) < u(z) {
		goto v
	}
	av = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l0))+96)) = av + l3
	goto e
t:
	if l3 != 0 {
		goto w
	}
	G = 0
x:
	at = Fn28764(m, l0+100, d+16, G)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto e
w:
	k = 0
	t = l2
	e = d + 16
y:
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	switch c + -9 {
	case 0:
		goto z
	case 1:
		goto A
	case 2, 3:
		goto B
	case 4:
		goto C
	default:
	}
	if c == 34 {
		f = c
		goto b
	}
	if c == 92 {
		f = c
		goto b
	}
B:
	if 31 < u(c) {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 808482140
	ao = base.B2i32(u(c) < 16)
	if u(c) < 16 {
		goto E
	}
	C = 49
F:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))) = b(C)
	D = base.I32_extend8_s(c)
	if u(c) < 16 {
		goto G
	}
	E = D + -16
H:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 10214469, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))) = b(ap)
	g = k + 6
j:
	if g < 123 {
		l = g
		goto I
	}
	ar = Fn28764(m, l0+100, d+16, g)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	l = 0
I:
	F = t + 1
	if u(F) < u(l2+l3) {
		k = l
		t = F
		e = d + 16 + l
		goto y
	}
	G = l
	goto x
D:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(c)
	g = k + 1
	goto j
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(f)
	aq = 92
	*B(p.Add(a, u(e))) = b(aq)
	g = k + 2
	goto j
z:
	f = 116
	goto b
C:
	f = 114
	goto b
A:
	f = 110
	goto b
E:
	C = 48
	goto F
G:
	E = D
	goto H
v:
	aw = Fn28764(m, l0+100, l2, l3)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto e
u:
	aB = Fn9813(m, l0+100, 34)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn22588(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, T, h, D, E, U, V, W, X, Y, j, F, s, Z, aa, ab i
	var ac, ad, ae, G, af, ag, ah, ai, aj, k, ak, H, al, l, J, d i
	var am, an, ao, ap, aq, ar, as, t, w, at, au, av, aw, ax, ay, az i
	var aA, aB, aC, aD, aE, n, K, aF, aG, aH, aI, aJ, o, x, aK, aL i
	var aM, aN, y, aO, aP, aQ, aR, aS, L, aT, aU, aV, aW, e, q, aX i
	var aY, aZ, a0, a1, N, a2, c, O, P, a3, a4, z, A, a5, Q, R i
	var a6, a7, a8, a9, ba, r, C, bb, S, bc, f i
	_, _, _, _ = aD, aI, aQ, aV
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(g)
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	*I(p.Add(a, v(u(l0))+72)) = T | 8
	h = *I(p.Add(a, v(u(l0))+8))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 344, 4)))
	E = *I(p.Add(a, v(u(h))+340))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 89, 1))))
	if U != g {
		goto h
	}
	V = Fn22507(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		f = g
		goto b
	}
	X = Fn22513(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		f = g
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+8))
	F = l0 + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 344, 4))) = F
	*I(p.Add(a, v(u(j))+340)) = F
	s = *I(p.Add(a, v(u(j))+4))
	if s == 0 {
		goto c
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 1706, 1))))
	if Z&1 == 0 {
		goto c
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 152, 4)))
	m.T0[ab].(func(*base.Module, i))(m, s)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	L = *I(p.Add(a, v(u(l0))+12))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 260, 4)))
	aV = m.T0[aU].(func(*base.Module, i, i) i)(m, L, 47)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+8))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aX = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(e))+4)) = aX
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1698, 1))))
	if aY != 0 {
		N = e
		goto i
	}
	aZ = *I(p.Add(a, v(u(l0))+16))
	Fn28161(m, e, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, v(u(l0))+8))
	N = a1
i:
	Fn28157(m, N)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = q
	O = *I(p.Add(a, v(u(l0))+24))
	P = *I(p.Add(a, v(u(l0))+36))
	if u(P) < u(O) {
		goto j
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 340, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	z = a4
	A = O
k:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = a5
	Q = 4
	R = A + Q
	if u(R) <= u(P) {
		z = z + Q
		A = R
		goto k
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 4))) = D
	*I(p.Add(a, v(u(c))+340)) = E
	if q == 0 {
		r = c
		goto e
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1706, 1))))
	if a6&1 == 0 {
		r = c
		goto e
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 152, 4)))
	m.T0[a8].(func(*base.Module, i))(m, q)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *I(p.Add(a, v(u(l0))+8))
	r = ba
e:
	C = 0
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 280, 4)))
	S = i(u(bb+31)>>3) & 536870908
	if S == C {
		f = C
		goto b
	}
	bc = *I(p.Add(a, v(u(r))+276))
	base.MemoryFill(m, bc, i(0), S)
	f = C
b:
	return f
h:
	ad = i(*B(p.Add(a, v(u(l0))+48)))
	if ad != 0 {
		f = 0
		goto b
	}
	ae = *I(p.Add(a, v(u(l0))+12))
	G = *I(p.Add(a, v(u(h))+4))
	af = *I(p.Add(a, u(h)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 220, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 4)))
	k = m.T0[aj].(func(*base.Module, i, i, i) i)(m, G, ag, ah)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = k
	if k != 0 {
		goto l
	}
	H = 0
	Fn52178(m, 1041, H, H)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	o = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 344, 4))) = D
	*I(p.Add(a, v(u(o))+340)) = E
	x = *I(p.Add(a, v(u(o))+4))
	if x == 0 {
		goto f
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1706, 1))))
	if aK&1 == 0 {
		goto f
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 152, 4)))
	m.T0[aM].(func(*base.Module, i))(m, x)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
f:
	y = *I(p.Add(a, v(u(l0))+12))
	if y == 0 {
		goto m
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	aQ = m.T0[aP].(func(*base.Module, i) i)(m, y)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
m:
	*I(p.Add(a, v(u(l0))+12)) = ae
	return 1
a:
	return 0
n:
	aS = 1
	*B(p.Add(a, v(u(l0))+48)) = b(aS)
	goto c
l:
	l = *I(p.Add(a, v(u(l0))+8))
	J = l0 + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 344, 4))) = J
	*I(p.Add(a, v(u(l))+340)) = J
	d = *I(p.Add(a, v(u(l))+4))
	if d == 0 {
		t = k
		w = d
		goto g
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1706, 1))))
	if am&1 == 0 {
		t = k
		w = d
		goto g
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 152, 4)))
	m.T0[ao].(func(*base.Module, i))(m, d)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, v(u(l0))+12))
	ar = *I(p.Add(a, v(u(l0))+8))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4)))
	t = aq
	w = as
g:
	at = *I(p.Add(a, v(u(l0))+4))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 456, 4)))
	av = Fn14789(m, t, at, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto d
	}
	ax = Fn22507(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto o
	}
	az = Fn22513(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto n
	}
o:
	aB = *I(p.Add(a, v(u(l0))+12))
	aC = *I(p.Add(a, v(u(l0))+4))
	aD = Fn14789(m, aB, aC, 2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 468, 4)))
	if K == 0 {
		goto p
	}
	Fn28420(m, K)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*I(p.Add(a, v(u(n))+468)) = 0
p:
	aG = *I(p.Add(a, u(n)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 464, 4)))
	aI = m.T0[aH].(func(*base.Module, i) i)(m, n)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn23856(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var al, c, H, am, g, h, an, ao, K, L, ap, aq, d, ar, f, as i
	var at, N, s, O, P, Q, l, au, av, R, S, t, aw, ax, T, U i
	var w, n, ay, az, aA, x, aB, V, aC, aD, aE, y, aF, aG, W, X i
	var aH, aI, Y, aJ, aK, aL, aM, Z, o, aN, aO, aP, aa, aQ, aR, aS i
	var aT, aU, z, A, q, ab, C, aV, ac, aW, ad, ae, aX, aY, aZ, a0 i
	var D, E, r, af, F, a1, ag, a2, ah, ai, a3, a4, a5, a6, a7, aj i
	var a8, a9, G, ba, bb, bc, bd, be, bf, bg, bh, bi, e, bj i
	var bk, ak, bl j
	_ = bc
	al = m.G0
	c = al - 1632
	m.G0 = c
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 68, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 132, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 524, 4)))
	base.MemoryCopy(m, c+1424, h, i(132))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 136, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1560, 4))) = an
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 140, 4)))
	K = *I(p.Add(a, v(u(h))+132))
	*I(p.Add(a, v(u(c))+1556)) = K
	if K != 0 {
		goto l
	}
	L = c + 1560
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1564, 4))) = L
	base.MemoryCopy(m, c+1568, h+144, i(57))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aq = *I(p.Add(a, v(u(l1))+12))
	d = Fn23848(m, c+1232, ap, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+1228)) = 0
	f = 1
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6323, 1))))
	if as != 0 {
		e = f
		goto a
	}
	at = *I(p.Add(a, v(u(l1))+1024))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 324, 4)))
	if N == 0 {
		goto e
	}
	s = 0
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	if P == s {
		w = s
		goto f
	}
	Q = O
	l = P
n:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 60, 4)))
	if au != 0 {
		goto d
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 4)))
	if av != 0 {
		goto d
	}
	R = l
o:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	if t == 0 {
		goto p
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 60, 4)))
	if aw != 0 {
		goto d
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 64, 4)))
	if ax == 0 {
		R = S
		goto o
	}
d:
	w = 1
f:
	if w == 0 {
		goto e
	}
	n = 0
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 14771396, 4)))
	az = Fn15060(m, l1, 512, ay, n, n, n, n)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az != 0 {
		e = f
		goto a
	}
e:
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 8)))
	if bk&4128 == 0 {
		goto q
	}
	x = 8224
r:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	V = 0
	aC = Fn15060(m, l1, x, aB, g+452, g+456, V, V)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if aC != 0 {
		e = f
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 4)))
	y = 0
	aF = Fn15060(m, l1, 18, aE, c+1228, y, y, y)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if aF != 0 {
		e = f
		goto a
	}
	W = *I(p.Add(a, v(u(c))+1560))
	if W == 0 {
		goto s
	}
	X = 0
	aH = Fn15133(m, l1, 13, W, X, -1, X)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if aH != 0 {
		e = f
		goto a
	}
s:
	Y = 0
	aJ = Fn15134(m, l1, x, g, Y, -1, Y)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if aJ != 0 {
		e = f
		goto a
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 4)))
	if aL == 0 {
		goto g
	}
	aM = *I(p.Add(a, v(u(c))+1228))
	Z = 18
	if aM&Z == Z {
		goto g
	}
	o = Fn12388(m, c+24)
	a = m.M
	aN = *I(p.Add(a, v(u(c))+1228))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 452, 4))) = aN
	aO = *I(p.Add(a, v(u(d))+184))
	*I(p.Add(a, v(u(o))+16)) = aO
	aP = *I(p.Add(a, v(u(d))+176))
	*I(p.Add(a, v(u(o))+12)) = aP
	aa = 0
	aQ = Fn15134(m, l1, 18, o, aa, -1, aa)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if aQ != 0 {
		e = f
		goto a
	}
g:
	aS = *I(p.Add(a, v(u(c))+1488))
	if aS == 0 {
		goto t
	}
	aT = *I(p.Add(a, v(u(l1))+1756))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 52, 4)))
	z = 1618
	A = 0
	q = -40
u:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[10]))), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[11]))), 0, 4)))
	if z < C {
		goto h
	}
	if ab+C <= z {
		goto h
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 4, 4)))
	ac = 2
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV+(z-C)<<(uint(ac)%32)+A<<(uint(ac)%32))), 0, 4)))
	ae = aW
v:
	*I(p.Add(a, v(u(c))+16)) = 750884
	Fn25222(m, l1, 1, 1618, ae, c+16)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
t:
	aY = *I(p.Add(a, v(u(c))+1492))
	if aY == 0 {
		goto w
	}
	aZ = *I(p.Add(a, v(u(l1))+1756))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 52, 4)))
	D = 1618
	E = 0
	r = -40
x:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[10]))), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[11]))), 0, 4)))
	if D < F {
		goto i
	}
	if af+F <= D {
		goto i
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 4, 4)))
	ag = 2
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1+(D-F)<<(uint(ag)%32)+E<<(uint(ag)%32))), 0, 4)))
	ai = a2
y:
	*I(p.Add(a, u(c))) = 750754
	Fn25222(m, l1, 1, 1618, ai, c)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
w:
	a4 = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818736, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6335, 1))) = b(a4)
	ak = 0
	*J(p.Add(a, v(u(c))+1488)) = ak
	*I(p.Add(a, v(u(c))+24)) = 9976296
	*J(p.Add(a, v(u(c))+28)) = ak
	a5 = *I(p.Add(a, v(u(l1))+1024))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 1042, 1))))
	if a6 != 0 {
		goto j
	}
	a7 = i(*B(p.Add(a, v(u(l1))+1434)))
	if a7&96 == 0 {
		goto j
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6944, 4)))
	if aj == 0 {
		goto z
	}
	*I(p.Add(a, v(u(c))+28)) = aj
z:
	*I(p.Add(a, v(u(l1))+v(k[12]))) = c + 24
j:
	a8 = *I(p.Add(a, v(u(d))+176))
	a9 = *I(p.Add(a, v(u(d))+184))
	G = Fn27120(m, l1, a8, a9, c+1424, g, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	be = *I(p.Add(a, v(u(l1))+1024))
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(be)), 1042, 1))))
	if bf != 0 {
		e = G
		goto a
	}
	bg = i(*B(p.Add(a, v(u(l1))+1434)))
	if bg&96 == 0 {
		e = G
		goto a
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6944, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 4, 4)))
	*I(p.Add(a, v(u(l1))+v(k[12]))) = bi
	e = G
a:
	*I(p.Add(a, v(u(c))+24)) = d + 124
	Fn20794(m, c+24)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto c
	}
	m.G0 = c + 1632
	return e
l:
	L = ao
	goto m
c:
	return 0
b:
	bb = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bc = Fn23857(m, d)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto c
	}
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto c
A:
	w = s
	goto f
p:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	if U != 0 {
		Q = T
		l = U
		goto n
	}
	goto A
q:
	x = 8192
	goto r
B:
	ae = 433701
	goto v
h:
	ad = q + 4
	if ad != 0 {
		A = ab + A
		q = ad
		goto u
	}
	goto B
k:
	ai = 433701
	goto y
i:
	ah = r + 4
	if ah != 0 {
		E = af + E
		r = ah
		goto x
	}
	goto k
	goto k
}
func Fn24054(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, c, x, ad, ae, y, af, ag, z, ah, ai, aj, ak, o, g, A i
	var al, am, an, C, q, r, D, E, F, ao, ap, aq, h, l, ar, as i
	var G, at, d, j, s, au, av, aw, H, e, J, ax, ay, az, aA, k i
	var K, L, N, aB, aC, aD, aE, aF, aG, t, O, aH, aI, aJ, aK, aL i
	var aM, P, Q, w, n, R, aN, aO, S, aP, T, aQ, aR, aS, aT, U i
	var V, W, aU, X, aV, Y, aW, aX, aY, aZ, Z, aa, ab, a0, a1, a2 i
	var a3, a4, f i
	ac = m.G0
	c = ac - 64
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6344, 4)))
	if x == 0 {
		goto k
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 68, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	z = Fn23186(m, x, af, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if z != 0 {
		goto l
	}
k:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = aj
	*I(p.Add(a, u(c))) = 921903
	Fn52178(m, 1305, 0, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
e:
	f = 1
b:
	m.G0 = c + 64
	return f
l:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 1340, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if g != 0 {
		goto m
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	if A != 0 {
		E = 0
		F = A
		goto f
	}
	al = *I(p.Add(a, v(u(l0))+16))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 64, 4)))
	an = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(am)), 24, 1))) = b(an)
n:
	f = 0
	goto b
a:
	return 0
o:
	if q == r {
		goto p
	}
	h = 0
	l = r
q:
	ar = *I(p.Add(a, u(g)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	G = 2
	at = *I(p.Add(a, base.MemoryEA(m, v(u(ar+as<<(uint(G)%32)+i(u(l)>>6)&67108860)), 0, 4)))
	d = at + l&255<<(uint(G)%32)
	j = o
r:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	if u(h) < u(s) {
		goto g
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 40, 4)))
	if u(au+s) <= u(h) {
		goto g
	}
	av = *I(p.Add(a, v(u(j))+36))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+(h-s)<<2)), 0, 4)))
	e = aw
s:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 116, 4)))
	az = m.T0[ay].(func(*base.Module, i) i)(m, J)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	k = *I(p.Add(a, u(d)))
	if az != 21 {
		goto t
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if K == 1 {
		goto u
	}
	L = 5
v:
	if K != 0 {
		goto w
	}
	N = 1
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 236, 4))) = N
t:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 103, 1))))
	if aB != 0 {
		t = k
		goto y
	}
	aC = *I(p.Add(a, u(k)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 44, 4)))
	aE = m.T0[aD].(func(*base.Module, i, i, i) i)(m, k, l1, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto e
	}
	aG = *I(p.Add(a, u(d)))
	t = aG
y:
	O = 1
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 544, 4)))
	aJ = m.T0[aI].(func(*base.Module, i, i) i)(m, t, O)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		f = O
		goto b
	}
	aL = *I(p.Add(a, u(d)))
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 98, 1))))
	if aM != 243 {
		goto c
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	Q = 2
	switch P {
	case 0:
		goto h
	case 1, 2, 3, 8, 9, 13, 16:
		w = Q
		goto i
	case 4, 5:
		goto z
	case 6, 7, 10, 11, 12, 14, 15, 17, 18, 19:
		goto j
	default:
	}
	switch P + -244 {
	case 0:
		w = Q
		goto i
	case 1, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto j
	case 2:
		goto h
	default:
	}
	w = -1
i:
	n = w
d:
	switch n {
	case 0:
		goto A
	case 1, 2, 4:
		goto B
	default:
	}
c:
	Z = 1
	aa = l + Z
	if aa != q {
		h = h + Z
		l = aa
		goto q
	}
p:
	ab = 1
	a0 = Fn26521(m, ae, l1, ab)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		f = ab
		goto b
	}
	a2 = *I(p.Add(a, v(u(l0))+16))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 64, 4)))
	a4 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 24, 1))) = b(a4)
	goto n
f:
	ao = *I(p.Add(a, v(u(l0))+28))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = E
	*I(p.Add(a, v(u(c))+24)) = F
	*I(p.Add(a, v(u(c))+20)) = ap
	*I(p.Add(a, v(u(c))+16)) = 921903
	Fn52178(m, 1318, 0, c+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto e
m:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	r = *I(p.Add(a, v(u(g))+4))
	D = q - r
	if C == D {
		goto o
	}
	E = D
	F = C
	goto f
C:
	e = 0
	goto s
g:
	H = *I(p.Add(a, v(u(j))+12))
	if H != 0 {
		j = H
		goto r
	}
	goto C
u:
	L = 4
	goto v
w:
	N = L
	goto x
A:
	U = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = 4
	V = 0
	*I(p.Add(a, v(u(c))+48)) = V
	*B(p.Add(a, v(u(c))+44)) = b(V)
	W = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 4)))
	*I(p.Add(a, v(u(c))+52)) = W
	aU = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(c))+40)) = aU
	X = 1
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	if aV&4096 != 0 {
		goto D
	}
	Y = 3
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = Y
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 56, 4)))
	aY = m.T0[aX].(func(*base.Module, i, i, i) i)(m, U, l1, c+40)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		f = X
		goto b
	}
	goto c
B:
	R = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = 5
	*I(p.Add(a, v(u(c))+52)) = 15078284
	*I(p.Add(a, v(u(c))+48)) = 0
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	*B(p.Add(a, v(u(c))+44)) = b(aN)
	aO = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(c))+40)) = aO
	S = 1
	aP = *I(p.Add(a, base.MemoryEA(m, 12, 15078284, 4)))
	if aP&4096 != 0 {
		goto F
	}
	T = 3
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = T
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 56, 4)))
	aS = m.T0[aR].(func(*base.Module, i, i, i) i)(m, R, l1, c+40)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto c
	}
	f = S
	goto b
j:
	n = 0
	goto d
z:
	n = 1
	goto d
h:
	n = 4
	goto d
F:
	T = S
	goto G
D:
	Y = X
	goto E
}
func Fn25234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, B, C, D, E, F, G, d, K, L, N, O, P i
	var Q, R, T, U, e, V, l, W, n, X, Y, Z, aa, ab, ac, ad i
	var ae, af, ag, c, h, ah, ai, aj, ak, o, k, al, q, am, an, ao i
	var f, ap, r, aq, s, ar, as, at, au, av, aw, t, ax, ay, az, aA i
	var aB, aC, aD, aE, aF, aG, aH, aI, g, aJ, w, aK, x, aL, aM, aN i
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = D, F, L, O, V, X, ai, ap, ar, ay, aD, aJ, aL, aV
	y = m.G0
	b = y - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	if z == 0 {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 52, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 40, 4)))
	D = Fn7951(m, l0, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn7953(m, l0, 1475971, 6)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = 0
f:
	K = *I(p.Add(a, v(u(l1))+4))
	if u(d) < u(K) {
		goto g
	}
	L = Fn7953(m, l0, 1475708, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
h:
	m.G0 = b + 16
	return
a:
	aZ = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < a0 {
		goto i
	}
	a1 = *I(p.Add(a, u(l0)))
	a2 = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, a1, a2&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	return
e:
	ag = *I(p.Add(a, v(u(l1))+16))
	c = 0
	h = ag
j:
	ah = *I(p.Add(a, v(u(l1))+4))
	if u(ah) <= u(c) {
		goto h
	}
	if c == 0 {
		goto k
	}
	ai = Fn7953(m, l0, 1553880, 2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
k:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 52, 4)))
	o = c * 24
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ak+o)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if al != 3 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 132, 4)))
	if q == 0 {
		goto b
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn13480(m, b+4, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	ap = base.B2i32(f < 0)
	if f < 0 {
		goto l
	}
	r = b + 4
m:
	aq = *I(p.Add(a, v(u(b))+8))
	if f < 0 {
		goto n
	}
	s = f
o:
	ar = Fn7953(m, l0, r, s)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto p
	}
	aA = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < aA {
		goto c
	}
	aB = *I(p.Add(a, v(u(b))+4))
	aC = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
c:
	aD = Fn7953(m, l0, 1021240, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(l1))+28))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF+c<<2)), 0, 4)))
	Fn13480(m, b+4, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	aJ = base.B2i32(g < 0)
	if g < 0 {
		goto q
	}
	w = b + 4
r:
	aK = *I(p.Add(a, v(u(b))+8))
	if g < 0 {
		goto s
	}
	x = g
t:
	aL = Fn7953(m, l0, w, x)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto u
	}
	aR = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < aR {
		goto v
	}
	aS = *I(p.Add(a, v(u(b))+4))
	aT = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, aS, aT&2147483647)
	a = m.M
v:
	if l3 == 0 {
		goto d
	}
	aU = *I(p.Add(a, v(u(l1))+48))
	if h != aU {
		goto d
	}
	aV = Fn7953(m, l0, 870346, 8)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
d:
	aX = *I(p.Add(a, v(u(l2))+52))
	aY = i(*H(p.Add(a, base.MemoryEA(m, v(u(aX+o)), 14, 2))))
	c = c + 1
	h = h + aY
	goto j
g:
	if d == 0 {
		goto w
	}
	O = Fn7953(m, l0, 1553880, 2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
w:
	Q = *I(p.Add(a, v(u(l1))+28))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+d<<2)), 0, 4)))
	Fn13480(m, b+4, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	V = base.B2i32(e < 0)
	if e < 0 {
		goto x
	}
	l = b + 4
y:
	W = *I(p.Add(a, v(u(b))+8))
	if e < 0 {
		goto z
	}
	n = e
A:
	X = Fn7953(m, l0, l, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto B
	}
	ad = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < ad {
		goto C
	}
	ae = *I(p.Add(a, v(u(b))+4))
	af = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, ae, af&2147483647)
	a = m.M
C:
	d = d + 1
	goto f
B:
	Z = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < aa {
		goto D
	}
	ab = *I(p.Add(a, v(u(b))+4))
	ac = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto a
x:
	l = U
	goto y
z:
	n = W
	goto A
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	ax = Fn9478(m, t)
	a = m.M
	ay = Fn7953(m, l0, t, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto c
p:
	at = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < au {
		goto E
	}
	av = *I(p.Add(a, v(u(b))+4))
	aw = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, av, aw&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto a
l:
	r = ao
	goto m
n:
	s = aq
	goto o
u:
	aN = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < aO {
		goto F
	}
	aP = *I(p.Add(a, v(u(b))+4))
	aQ = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, aP, aQ&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
	goto a
q:
	w = aI
	goto r
s:
	x = aK
	goto t
}
func Fn25442(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, b, r, s, c, Z, aa, t, ab, l, ac, ad, ae, af, ag, ah i
	var w, ai, aj, x, y, z, d, ak, al, A, am, e, B, C, f, an i
	var ao, D, ap, n, aq, ar, as, at, au, av, E, aw, ax, F, G, ay i
	var az, aA, aB, H, aC, K, aD, g, h, aE, aF, k, L, N, aG, O i
	var o, aH, aI, aJ, q, aK, aL, aM, aN, aO, aP, P, aQ, aR, aS, aT i
	var aU, aV, aW, aX, Q, aY, aZ, R, a0, S, a1, a2, a3, a4, a5, a6 i
	var a7, T i
	var U, V, W, X j
	Y = m.G0
	b = Y - 48
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if r == s {
		goto d
	}
	c = r
e:
	Z = *I(p.Add(a, v(u(l0))+28))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	t = 2
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(Z+aa<<(uint(t)%32)+i(u(c)>>6)&67108860)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ab+c&255<<(uint(t)%32))), 0, 4)))
	if l == 0 {
		goto f
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	U = 4294967632
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = U
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 300, 4)))
	*J(p.Add(a, v(u(b))+32)) = U
	if ae != 0 {
		goto g
	}
	w = 6
h:
	ai = m.T0[ah].(func(*base.Module, i, i, i, i) i)(m, l, b+32, w, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto b
	}
f:
	x = c + 1
	if s != x {
		c = x
		goto e
	}
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	z = *I(p.Add(a, v(u(l0))+64))
	if y == z {
		goto i
	}
	d = z
j:
	ak = *I(p.Add(a, v(u(l0))+60))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	A = 2
	am = *I(p.Add(a, base.MemoryEA(m, v(u(ak+al<<(uint(A)%32)+i(u(d)>>6)&67108860)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(am+d&255<<(uint(A)%32))), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if B == C {
		goto k
	}
	f = B
l:
	an = *I(p.Add(a, u(e)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	D = 2
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(an+ao<<(uint(D)%32)+i(u(f)>>6)&67108860)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ap+f&255<<(uint(D)%32))), 0, 4)))
	if n == 0 {
		goto m
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	as = m.T0[ar].(func(*base.Module, i) i)(m, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	V = 4294967632
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = V
	au = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 300, 4)))
	*J(p.Add(a, v(u(b))+24)) = V
	if as != 0 {
		goto n
	}
	E = 6
o:
	aw = m.T0[av].(func(*base.Module, i, i, i, i) i)(m, n, b+24, E, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto b
	}
m:
	F = f + 1
	if C != F {
		f = F
		goto l
	}
k:
	G = d + 1
	if G != y {
		d = G
		goto j
	}
p:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if H == aC {
		goto c
	}
	K = *I(p.Add(a, v(u(l0))+108))
	aD = *I(p.Add(a, v(u(l0))+112))
	if K == aD {
		goto c
	}
	g = H
	h = K
q:
	aE = *I(p.Add(a, v(u(l0))+136))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	k = 2
	L = 6
	N = 67108860
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aE+aF<<(uint(k)%32)+i(u(g)>>(uint(L)%32))&N)), 0, 4)))
	O = 255
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aG+g&O<<(uint(k)%32))), 0, 4)))
	aH = *I(p.Add(a, v(u(l0))+104))
	aI = *I(p.Add(a, v(u(l0))+124))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aH+aI<<(uint(k)%32)+i(u(h)>>(uint(L)%32))&N)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+h&O<<(uint(k)%32))), 0, 4)))
	if q == 0 {
		goto r
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	W = 4294967632
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = W
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 300, 4)))
	*J(p.Add(a, v(u(b))+16)) = W
	if aM != 0 {
		goto s
	}
	P = 6
t:
	aQ = m.T0[aP].(func(*base.Module, i, i, i, i) i)(m, q, b+16, P, l2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		goto b
	}
r:
	if o == 0 {
		goto u
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	aU = m.T0[aT].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	X = 4294967632
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = X
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 300, 4)))
	*J(p.Add(a, v(u(b))+8)) = X
	if aU != 0 {
		goto v
	}
	Q = 6
w:
	aY = m.T0[aX].(func(*base.Module, i, i, i, i) i)(m, o, b+8, Q, l2)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto b
	}
u:
	R = g + 1
	a0 = *I(p.Add(a, v(u(l0))+144))
	if R == a0 {
		goto c
	}
	S = h + 1
	a1 = *I(p.Add(a, v(u(l0))+112))
	if S != a1 {
		g = R
		h = S
		goto q
	}
c:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 68, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 16, 4)))
	a6 = m.T0[a5].(func(*base.Module, i, i) i)(m, l2, a3)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	T = a6
x:
	m.G0 = b + 48
	return T
b:
	T = 1
	goto x
a:
	return 0
g:
	w = 5
	goto h
i:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 68, 4)))
	aA = Fn25536(m, az, l2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto b
	}
	goto p
n:
	E = 5
	goto o
s:
	P = 5
	goto t
v:
	Q = 5
	goto w
}
func Fn25462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, X, d, Y, Z, aa, ab, ac, f, r, ad, g, s, t, ae, af i
	var w, x, ag, ah, ai, aj, ak, al, y, am, h, z, A, an, ao, C i
	var ap, aq, ar, as, at, au, D, E, av, l, F, G, aw, ax, H, ay i
	var az, aA, aB, aC, aD, K, aE, L, aF, e, aG, aH, aI, aJ, aK, aL i
	var N, aM, O, aN, aO, aP, aQ, aR, aS, aT, aU, aV, P, aW, Q, aX i
	var n, R, S, aY, aZ, T, a0, a1, a2, a3, a4, a5, U, V, a6, W i
	var a7, b i
	var o, a8, q j
	_, _, _, _ = ax, aE, aM, aZ
	c = 0
	X = m.G0
	d = X - 32
	m.G0 = d
	if l1 == c {
		b = c
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 1800, 4)))
	if Y != 0 {
		b = c
		goto b
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 194, 1))))
	if Z&4 == 0 {
		b = c
		goto b
	}
	aa = *I(p.Add(a, u(l3)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 444, 4)))
	if ab == 64 {
		b = c
		goto b
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1933, 1))))
	if ac != 1 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6224, 4)))
	if f == 512 {
		goto c
	}
	if f == 1024 {
		goto c
	}
	if f == 2048 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if r == 0 {
		goto i
	}
	ad = *I(p.Add(a, v(u(l2))+36))
	g = ad
	s = r << 2
	t = 0
j:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	w = t + base.B2i32(af == 0)
	x = s + -4
	if x != 0 {
		g = g + 4
		s = x
		t = w
		goto j
	}
	if w != 0 {
		goto c
	}
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 1105022
	Fn52178(m, 1235, 0, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
	b = 1
b:
	m.G0 = d + 32
	return b
f:
	b = 0
	goto b
c:
	ah = Fn25460(m, l3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		b = c
		goto b
	}
	aj = *I(p.Add(a, v(u(l0))+1024))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 324, 4)))
	if ak == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = 28150
	Fn52178(m, 1235, 0, d+16)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		goto d
	}
a:
	return 0
k:
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 136, 8)))
	if o&2 == 0 {
		q = o
		goto g
	}
	y = *I(p.Add(a, v(u(l2))+8))
	if y == 0 {
		q = o
		goto g
	}
	am = *I(p.Add(a, v(u(l2))+4))
	h = am
	z = y << 2
l:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if an != 1 {
		goto m
	}
	ao = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ap = *I(p.Add(a, u(A)))
	aq = *I(p.Add(a, k[13]))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 112, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 32, 4)))
	at = m.T0[as].(func(*base.Module, i, i, i) i)(m, C, ap, aq)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		b = ao
		goto b
	}
m:
	D = z + -4
	if D != 0 {
		h = h + 4
		z = D
		goto l
	}
	a8 = *J(p.Add(a, v(u(l2))+136))
	q = a8
g:
	if q&16 == 0 {
		goto h
	}
	E = *I(p.Add(a, v(u(l2))+8))
	if E == 0 {
		goto h
	}
	av = *I(p.Add(a, v(u(l2))+4))
	l = av
	F = E << 2
n:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if aw != 0 {
		goto o
	}
	ax = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ay = *I(p.Add(a, u(G)))
	az = *I(p.Add(a, k[14]))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 112, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 32, 4)))
	aC = m.T0[aB].(func(*base.Module, i, i, i) i)(m, H, ay, az)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto p
	}
o:
	K = F + -4
	if K != 0 {
		l = l + 4
		F = K
		goto n
	}
h:
	aE = 0
	L = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aF = *I(p.Add(a, v(u(l2))+112))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aH = *I(p.Add(a, k[13]))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 112, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 32, 4)))
	aK = m.T0[aJ].(func(*base.Module, i, i, i) i)(m, L, aG, aH)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto e
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if N == 0 {
		goto q
	}
	aM = 0
	O = *I(p.Add(a, k[15]))
	aN = *I(p.Add(a, k[13]))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 112, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 32, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, i, i) i)(m, O, N, aN)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		goto e
	}
q:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	if aS != 8 {
		goto e
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 1))))
	if aT&1 == 0 {
		goto e
	}
	aU = i(*B(p.Add(a, v(u(e))+36)))
	if aU&32 == 0 {
		goto e
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 1))))
	if aV != 1 {
		goto r
	}
e:
	P = 0
	Fn52178(m, 4110, P, P)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto d
p:
	W = 0
	Fn52178(m, 4111, W, W)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto d
r:
	Q = *I(p.Add(a, v(u(l2))+24))
	if Q == 0 {
		goto f
	}
	aX = *I(p.Add(a, v(u(l2))+20))
	n = aX
	R = Q << 2
s:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 4)))
	if aY == 3 {
		goto t
	}
	aZ = 0
	T = *I(p.Add(a, k[15]))
	a0 = *I(p.Add(a, u(S)))
	a1 = *I(p.Add(a, k[13]))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 112, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 32, 4)))
	a4 = m.T0[a3].(func(*base.Module, i, i, i) i)(m, T, a0, a1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		goto u
	}
t:
	U = R + -4
	if U == 0 {
		goto f
	}
	n = n + 4
	R = U
	goto s
u:
	V = 0
	Fn52178(m, 4110, V, V)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn25616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var F, c, n, d, f, o, g, G, K, L, q, r, s, N, O, P i
	var Q, R, t, k, w, e, S, T, ai, aj, V, ak, W, al, X, Y i
	var x, Z, aa, y, ab, ac, am, an, l, ao, z, A, ap, aq, C, ad i
	var D, ar, as, at, au, ae, af, ag, av, aw, ax, ay, az, aA, aB, ah i
	var E j
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 1))) = b(F)
	*I(p.Add(a, v(u(l0))+56)) = l8
	*I(p.Add(a, v(u(l0))+12)) = l2
	*I(p.Add(a, u(l0))) = l1
	base.MemoryFill(m, l0+152, i(0), i(52))
	base.MemoryFill(m, l0+70, i(0), i(58))
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+224)), 0, 8))) = E
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+232)), 0, 1))) = b(c)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 8))) = E
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+244)), 0, 1))) = b(c)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4))) = c
	*B(p.Add(a, v(u(l0))+212)) = b(c)
	*J(p.Add(a, v(u(l0))+204)) = 4294967295
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4))) = c
	*I(p.Add(a, v(u(l0))+272)) = l3
	*B(p.Add(a, v(u(l0))+262)) = b(c)
	*H(p.Add(a, v(u(l0))+260)) = h(c)
	*I(p.Add(a, v(u(l0))+280)) = l0 + 276
	*I(p.Add(a, v(u(l0))+276)) = 14814388
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, v(u(l0))+16)) = n
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	*I(p.Add(a, v(u(l0))+32)) = d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	*I(p.Add(a, v(u(l0))+20)) = f
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 4, 4)))
	*I(p.Add(a, v(u(l0))+256)) = c
	*I(p.Add(a, v(u(l0))+36)) = o
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	if g != 0 {
		goto d
	}
	K = 0
	L = F
e:
	*B(p.Add(a, v(u(l0))+69)) = b(K)
	*I(p.Add(a, v(u(l0))+24)) = L
	if d != o {
		w = f
		e = o
		goto a
	}
	q = 0
	if d == q {
		t = q
		goto b
	}
	r = n
	s = f
	N = d
f:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if O != P {
		goto g
	}
	Q = 1
	R = N + -1
	if R != 0 {
		r = r + Q
		s = s + Q
		N = R
		goto f
	}
	t = q
b:
	if t != 0 {
		w = f
		e = d
		goto a
	}
	k = 0
	*I(p.Add(a, v(u(l0))+20)) = k
	*I(p.Add(a, v(u(l0))+36)) = k
	w = k
	e = k
a:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 4, 4)))
	*I(p.Add(a, v(u(l0))+40)) = S
	T = 2147483647
	if S == 0 {
		V = T
		goto h
	}
	ai = *I(p.Add(a, u(l7)))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	V = aj
h:
	*I(p.Add(a, v(u(l0))+52)) = V
	if d == 0 {
		W = T
		goto i
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	W = ak
i:
	*I(p.Add(a, v(u(l0))+44)) = W
	if e != 0 {
		goto j
	}
	X = 2147483647
k:
	*I(p.Add(a, v(u(l0))+48)) = X
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 88, 4)))
	if u(e) < u(d) {
		goto l
	}
	x = e
m:
	if u(x) < u(Y) {
		goto n
	}
	Z = x
o:
	aa = Z + 1
	if u(g) < u(aa) {
		goto p
	}
	y = g
q:
	ab = 8
	if u(ab) < u(y) {
		goto r
	}
	ac = ab
s:
	am = m.G1
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+380)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	z = *I(p.Add(a, v(u(l))+4))
	A = (ac<<2 + 7) & -8
	if u(ao-z) < u(A) {
		goto t
	}
	*I(p.Add(a, v(u(l))+4)) = z + A
	C = z
u:
	*I(p.Add(a, v(u(l0))+60)) = C
	*I(p.Add(a, v(u(l0))+64)) = C
	ad = *I(p.Add(a, v(u(l0))+12))
	if ad == -1 {
		goto v
	}
	D = Fn52206(m, ad+1, 16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = D
	if D != 0 {
		goto w
	}
v:
	as = 1
	*B(p.Add(a, v(u(l0))+260)) = b(as)
	return l0
d:
	G = *I(p.Add(a, u(l5)))
	*I(p.Add(a, v(u(l0))+28)) = G + g
	K = 1
	L = G
	goto e
g:
	t = O - P
	goto b
j:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	X = al
	goto k
l:
	x = d
	goto m
n:
	Z = Y
	goto o
p:
	y = aa
	goto q
r:
	ac = y
	goto s
t:
	ap = Fn52150(m, l, A)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		C = ap
		goto u
	}
c:
	return 0
w:
	at = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+8)) = D + at
	au = *I(p.Add(a, u(l0)))
	if l9 != 0 {
		goto x
	}
	ae = au
y:
	if l10 != 0 {
		goto z
	}
	af = 1
A:
	if l9 != 0 {
		goto B
	}
	ag = af
C:
	av = *I(p.Add(a, v(u(l0))+208))
	aw = Fn52077(m, l0+72, ae, 0, ag, 0, 1, 16, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	if aw != 0 {
		ay = *I(p.Add(a, v(u(l0))+4))
		Fn9058(m, ay)
		a = m.M
		az = 1
		*B(p.Add(a, v(u(l0))+260)) = b(az)
		*I(p.Add(a, v(u(l0))+4)) = 0
		return l0
	}
	aA = 1
	*B(p.Add(a, v(u(l0))+71)) = b(aA)
	if l9 == 0 {
		goto D
	}
	*I(p.Add(a, v(u(l0))+160)) = 14863
D:
	aB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if aB == 1 {
		goto E
	}
	ah = 14864
	*I(p.Add(a, v(u(l0))+172)) = ah
	*I(p.Add(a, v(u(l0))+180)) = ah
E:
	return l0
x:
	ae = -1
	goto y
z:
	af = 4
	goto A
B:
	ag = 5
	goto C
}
func Fn25642(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var U, e, c, d, o, V, W, q, r, X, s, Y, t, w, Z, aa i
	var ab, ac, ad, x, ae, y, z, af, f, A, C, ag, D, E, F, ah i
	var k, G, ai, H, K, L, aj, l, N, ak, O, P, Q, al, n, R i
	var am, S, g, h, an i
	var ao, T, ap j
	U = m.G0
	e = U - 32
	m.G0 = e
	c = l0
	d = l1
e:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if o == 31 {
		goto f
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if W == 0 {
		t = o
		goto d
	}
a:
	m.G0 = e + 32
	return
c:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 4)))
	c = an
	d = g
	goto e
b:
	g = d
	h = 100
	goto c
d:
	w = 96
	switch t&255 + -13 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
		goto a
	case 12:
		goto j
	case 13:
		goto k
	case 14:
		goto l
	case 15:
		goto m
	case 16, 17, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		g = d
		h = w
		goto c
	case 19:
		goto n
	case 21:
		goto o
	case 22:
		goto p
	case 29:
		goto b
	}
f:
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = T
	*I(p.Add(a, v(u(e))+4)) = e + 8
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 31, 1))) = b(q)
	*I(p.Add(a, v(u(e))+24)) = e + 31
	*I(p.Add(a, v(u(e))+20)) = e + 4
	Fn13914(m, c, e+20)
	a = m.M
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	ap = *J(p.Add(a, v(u(e))+8))
	s = X | base.B2i32(ao&ap != T)
	*B(p.Add(a, u(r))) = b(s)
	if s&q != 0 {
		goto a
	}
	Y = i(*B(p.Add(a, u(c))))
	t = Y
	goto d
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	if Q == 0 {
		goto a
	}
	al = *I(p.Add(a, v(u(P))+4))
	n = al
	R = Q << 2
q:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn25642(m, am, d, l2)
	a = m.M
	S = R + -4
	if S != 0 {
		n = n + 4
		R = S
		goto q
	}
	goto a
h:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	if L == 0 {
		goto a
	}
	aj = *I(p.Add(a, v(u(K))+4))
	l = aj
	N = L << 2
r:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn25642(m, ak, d, l2)
	a = m.M
	O = N + -4
	if O != 0 {
		l = l + 4
		N = O
		goto r
	}
	goto a
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	if F == 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(E))+4))
	k = ah
	G = F << 2
s:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn25642(m, ai, d, l2)
	a = m.M
	H = G + -4
	if H != 0 {
		k = k + 4
		G = H
		goto s
	}
	goto a
p:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25642(m, ae, d, l2)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if z == 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(y))+4))
	f = af
	A = z * 36
t:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
	if C != d {
		goto u
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn25642(m, ag, C, l2)
	a = m.M
u:
	D = A + -36
	if D != 0 {
		f = f + 36
		A = D
		goto t
	}
	goto a
o:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	if x == d {
		g = x
		h = w
		goto c
	}
	goto a
n:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25642(m, ad, d, l2)
	a = m.M
	g = d
	h = 108
	goto c
m:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25642(m, ac, d, l2)
	a = m.M
	goto b
l:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25642(m, ab, d, l2)
	a = m.M
	goto b
k:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25642(m, aa, d, l2)
	a = m.M
	goto b
j:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn25642(m, Z, d, l2)
	a = m.M
	goto b
}
func Fn25654(m *base.Module, l0 int32) int32 {
	a := m.M
	var aj, c, ak, al, o, H, am, K, an, L, ao, ap, aq, x, d, ar i
	var q, as, y, N, z, O, P, at, au, e, f, g, A, Q, av, R i
	var aw, ax, T, ay, U, V, r, az, C, D, aA, aB, aC, aD, aE, s i
	var t, aF, W, w, E, h, l, n, X, Y, Z, aa, aG, ab, aH, F i
	var aI, aJ, aK, aL, ac, aM, ad, ae, aN, af, ag, aO, aP, aQ, aR, aS i
	var ah, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, ai, a5, a6 i
	var a7, G i
	var a8, a9 j
	_, _ = aD, aX
	aj = m.G0
	c = aj - 32
	m.G0 = c
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 6936, 4)))
	if H == 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if am == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = 0
	G = o + i(k[9])
	K = o + 6936
	Fn20658(m, c+16, K, 1, 0, 128)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = 0
	*J(p.Add(a, u(c))) = 0
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if ao == 0 {
		x = L
		goto i
	}
	Fn20658(m, c, K, 0, 215591, 128)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *I(p.Add(a, u(G)))
	x = aq
i:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 244, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	if ar == 0 {
		af = x
		goto j
	}
	q = *I(p.Add(a, v(u(o))+12))
	as = *I(p.Add(a, v(u(d))+48))
	y = 0
	N = y
	z = as
	O = y
	P = y
k:
	at = *I(p.Add(a, v(u(d))+36))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at+i(u(z)>>2)&1073741820)), 0, 4)))
	e = N
	f = O
	g = P
	A = 0
l:
	Q = au + z&15<<12 + A
	av = *I(p.Add(a, v(u(d))+24))
	if Q != av {
		goto m
	}
	*I(p.Add(a, v(u(d))+28)) = 0
	*J(p.Add(a, v(u(d))+20)) = 0
	Y = e
	Z = f
	aa = g
n:
	aG = *I(p.Add(a, v(u(d))+52))
	ab = aG + -1
	*I(p.Add(a, v(u(d))+52)) = ab
	aH = *I(p.Add(a, v(u(d))+48))
	F = aH + 1
	*I(p.Add(a, v(u(d))+48)) = F
	if u(F) < 32 {
		ad = F
		ae = ab
		goto o
	}
	aI = *I(p.Add(a, v(u(d))+36))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	Fn9018(m, aJ, 65536)
	a = m.M
	aK = *I(p.Add(a, v(u(d))+36))
	*I(p.Add(a, v(u(d))+36)) = aK + 4
	aL = *I(p.Add(a, v(u(d))+48))
	ac = aL + -16
	*I(p.Add(a, v(u(d))+48)) = ac
	aM = *I(p.Add(a, v(u(d))+52))
	ad = ac
	ae = aM
o:
	if ae != 0 {
		N = Y
		z = ad
		O = Z
		P = aa
		goto k
	}
	aN = *I(p.Add(a, u(G)))
	af = aN
j:
	ag = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 244, 4))) = ag
	aO = i(*B(p.Add(a, u(c))))
	if aO&1 == ag {
		goto p
	}
	aP = *I(p.Add(a, v(u(c))+4))
	aQ = *I(p.Add(a, v(u(c))+8))
	aR = i(*B(p.Add(a, v(u(c))+2)))
	aS = i(*B(p.Add(a, v(u(c))+1)))
	if aS != 0 {
		goto q
	}
	ah = 2
r:
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(ah)), 10214465, 1))))
	Fn20663(m, aP, aQ, aR, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto s
	}
p:
	a0 = i(*B(p.Add(a, v(u(c))+16)))
	if a0&1 == 0 {
		goto a
	}
	a1 = *I(p.Add(a, v(u(c))+20))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	a3 = i(*B(p.Add(a, v(u(c))+18)))
	a4 = i(*B(p.Add(a, v(u(c))+17)))
	if a4 != 0 {
		goto t
	}
	ai = 2
u:
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(ai)), 10214465, 1))))
	Fn20663(m, a1, a2, a3, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto v
	}
a:
	m.G0 = c + 32
	return l0
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aW = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aX = Fn10058(m, c+16)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto c
w:
	Y = h
	Z = l
	aa = n
	goto n
m:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if R != 10 {
		goto x
	}
	aw = i(*B(p.Add(a, u(c))))
	if aw&1 != 0 {
		goto y
	}
	h = 0
	l = f
	n = g
d:
	X = A + 1
	if X != 4096 {
		e = h
		f = l
		g = n
		A = X
		goto l
	}
	goto w
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(w+e)), 0, 1))) = b(R)
	h = e + 1
	l = w
	n = E
	goto d
g:
	if s != 0 {
		goto z
	}
	h = e
	l = f
	n = e
	goto d
h:
	aC = i(m.ExcTag)
	a8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aD = Fn10058(m, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(a8)
		m.ExcPending = 1
	}
	goto b
x:
	if e != g {
		w = f
		E = g
		goto e
	}
	U = e << 1
	V = 20
	if u(V) < u(U) {
		goto A
	}
	r = V
B:
	if u(e) < u(r) {
		goto C
	}
	w = f
	E = e
	goto e
y:
	ax = *I(p.Add(a, v(u(c))+4))
	T = 1
	Fn20661(m, ax, 0, f, e, T, T)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto h
	}
	h = 0
	l = f
	n = g
	goto d
C:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	C = *I(p.Add(a, v(u(q))+4))
	D = (r + 7) & -8
	if u(az-C) < u(D) {
		goto D
	}
	*I(p.Add(a, v(u(q))+4)) = C + D
	s = C
	goto g
A:
	r = U
	goto B
D:
	aA = Fn52150(m, q, D)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto h
	}
	s = aA
	goto g
z:
	if e == 0 {
		goto E
	}
	t = 0
F:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+t)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s+t)), 0, 1))) = b(aF)
	W = t + 1
	if e != W {
		t = W
		goto F
	}
E:
	w = s
	E = r
	goto e
s:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ah = 3
	goto r
f:
	return 0
v:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ai = 3
	goto u
}
func Fn25673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, b, L, N, O, P, Q, R, r, S, k, s, t, l, w, T i
	var U, x, f, n, V, W, X, Y, o, y, Z, aa, ab, z, ac, ad i
	var ae, af, A, h, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar i
	var as, at, au, av, aw, g, d, B, ax, ay, az, q, C, aA, aB, aC i
	var D, aD, aE, aF, aG, e, E, aH, aI, aJ, aK, aL, aM, aN, aO, F i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, G, a3 i
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, c i
	var bd, H, J j
	_ = X
	K = m.G0
	b = K - 16
	m.G0 = b
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 116, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 12 {
		goto e
	}
	Q = *I(p.Add(a, u(l3)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 672, 4)))
	r = m.T0[R].(func(*base.Module, i) i)(m, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = b + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*I(p.Add(a, v(u(b))+8)) = b + 4
	s = l3 + 164
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if l == 0 {
		goto g
	}
	if r != 14 {
		goto h
	}
	w = l3
i:
	T = Fn25673(m, l0, b+4, w, l)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		s = t
		goto f
	}
c:
	c = 1
b:
	m.G0 = b + 16
	return c
e:
	h = 0
	if l2 == l3 {
		c = h
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 84, 4)))
	if ag == 2 {
		c = h
		goto b
	}
	ah = *I(p.Add(a, u(l3)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 116, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 2 {
		c = h
		goto b
	}
	al = *I(p.Add(a, u(l3)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 672, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, l3)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 1 {
		goto j
	}
	ap = *I(p.Add(a, u(l3)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 672, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, l3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 2 {
		c = h
		goto b
	}
j:
	at = *I(p.Add(a, u(l3)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 668, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, l3)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	g = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 116, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 188, 4)))
	H = m.T0[ay].(func(*base.Module, i) j)(m, B)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if av != 0 {
		goto k
	}
	q = 0
l:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 188, 4)))
	J = m.T0[aB].(func(*base.Module, i) j)(m, C)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if H|J == 0 {
		c = g
		goto b
	}
	D = *I(p.Add(a, u(d)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 84, 4)))
	aF = m.T0[aE].(func(*base.Module, i) i)(m, D)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	e = q + 4
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 84, 4)))
	aJ = m.T0[aI].(func(*base.Module, i) i)(m, E)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aF != aJ {
		c = g
		goto b
	}
	if J != 0 {
		goto m
	}
	aL = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = aL
	aM = *I(p.Add(a, u(d)))
	aN = Fn13387(m, l0, b+4, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto c
	}
	F = *I(p.Add(a, v(u(b))+4))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 16, 4)))
	if aQ == 3 {
		goto n
	}
	Fn24138(m, l0, e, F)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
n:
	*I(p.Add(a, u(e))) = F
	aS = *I(p.Add(a, u(l3)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 224, 4)))
	m.T0[aT].(func(*base.Module, i))(m, l3)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, u(d)))
	aW = *I(p.Add(a, u(e)))
	aX = Fn25732(m, l0, l1, l2, l2, aV, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto c
	}
	c = g
	goto b
a:
	return 0
g:
	if r != 14 {
		goto d
	}
	x = *I(p.Add(a, v(u(b))+4))
	if x == k {
		goto d
	}
	f = x
o:
	if f == 0 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 668, 4)))
	X = m.T0[W].(func(*base.Module, i) i)(m, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 116, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 188, 4)))
	bd = m.T0[aa].(func(*base.Module, i) j)(m, y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if bd == 0 {
		goto p
	}
	z = *I(p.Add(a, v(u(f))+8))
	ac = *I(p.Add(a, u(o)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	ae = Fn25732(m, l0, b+4, z, z, ac, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto c
	}
p:
	A = *I(p.Add(a, v(u(f))+4))
	if A != k {
		f = A
		goto o
	}
d:
	c = 0
	goto b
h:
	w = l
	goto i
k:
	q = d
	goto l
m:
	if H != 0 {
		c = g
		goto b
	}
	aZ = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = aZ
	a0 = *I(p.Add(a, u(e)))
	a1 = Fn13387(m, l0, b+4, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(b))+4))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 16, 4)))
	if a4 == 3 {
		goto q
	}
	Fn24138(m, l0, d, G)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
q:
	*I(p.Add(a, u(d))) = G
	a6 = *I(p.Add(a, u(l3)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 224, 4)))
	m.T0[a7].(func(*base.Module, i))(m, l3)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, u(e)))
	ba = *I(p.Add(a, u(d)))
	bb = Fn25732(m, l0, l1, l2, l2, a9, ba)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		c = g
		goto b
	}
	goto c
	goto c
}
func Fn26328(m *base.Module, l0 int32) {
	a := m.M
	var ae, e, af, ag, J, r, ah, ai, K, aj, ak, al, L, N, s, am i
	var an, O, ao, C, P, ap, aq, ar, D, as, Q, at, au, f, av, aw i
	var g, ax, d, ay, az, aA, aB, aC, t, w, c, x, aD, l, R, T i
	var aE, n, U, y, aF, E, o, aG, F, aH, z, aI, q, V, aJ, A i
	var aK, G, W, aL, X, aM, aN, aO, aP, aQ, aR, aS, Y, aT, Z, aU i
	var aV, h, aa, ab, ac, aW, H, ad i
	var aX j
	ae = m.G0
	e = ae - 32
	m.G0 = e
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	Fn22981(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	J = *I(p.Add(a, v(u(l0))+68))
	if J == 0 {
		goto b
	}
	r = J
k:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 4)))
	K = m.T0[ai].(func(*base.Module, i) i)(m, r)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 968, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 972, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4))) = al
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if L != 0 {
		r = L
		goto k
	}
	N = *I(p.Add(a, v(u(l0))+68))
	if N == 0 {
		goto b
	}
	s = N
l:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 12, 4)))
	O = m.T0[an].(func(*base.Module, i) i)(m, s)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 968, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if P&32895 != 32773 {
		goto c
	}
	if P&256 == 0 {
		goto m
	}
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 17709732, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	D = ap + aq
n:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	Fn9058(m, as)
	a = m.M
	*I(p.Add(a, u(D))) = 0
c:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if Q != 0 {
		s = Q
		goto l
	}
b:
	at = *I(p.Add(a, v(u(l0))+8))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(au<<2+i(k[16]))), 0, 4)))
	av = *I(p.Add(a, u(l0)))
	aw = *I(p.Add(a, v(u(l0))+4))
	g = Fn9782(m, e+8, av, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = Fn26322(m, f, g)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto o
	}
	if d == 0 {
		goto p
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	w = *I(p.Add(a, u(d)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	x = base.I32_popcnt(c)
	if 1 < u(x) {
		goto q
	}
	l = (c + -1) & t
d:
	R = *I(p.Add(a, u(f)))
	T = R + l<<2
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	n = aE
r:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if U != d {
		n = U
		goto r
	}
	if n == f+12 {
		goto s
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if 1 < u(x) {
		goto t
	}
	E = y & (c + -1)
e:
	if E == l {
		z = w
		goto u
	}
s:
	if w == 0 {
		goto v
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if 1 < u(x) {
		goto w
	}
	F = o & (c + -1)
f:
	if F == l {
		q = o
		V = w
		goto g
	}
v:
	*I(p.Add(a, u(T))) = 0
	aH = *I(p.Add(a, u(d)))
	z = aH
u:
	if z != 0 {
		goto x
	}
	G = 0
h:
	*I(p.Add(a, u(n))) = G
	W = 0
	*I(p.Add(a, u(d))) = W
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	*I(p.Add(a, v(u(f))+20)) = aL + -1
	X = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 1))) = b(X)
	*I(p.Add(a, v(u(e))+20)) = W
	*I(p.Add(a, v(u(e))+24)) = f + 16
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+24)), 4, 1))))
	if aM != X {
		goto i
	}
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 19, 1))))
	if -1 < aN {
		goto i
	}
	aO = *I(p.Add(a, v(u(d))+8))
	aP = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, aO, aP&2147483647)
	a = m.M
i:
	Fn9058(m, d)
	a = m.M
p:
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aQ {
		goto y
	}
	aR = *I(p.Add(a, u(g)))
	aS = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aR, aS&2147483647)
	a = m.M
y:
	Y = *I(p.Add(a, v(u(l0))+12))
	if Y == 0 {
		goto z
	}
	Fn26339(m, Y)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
z:
	Z = 1
	*I(p.Add(a, v(u(l0))+16)) = Z
	aU = 0
	aV = *I(p.Add(a, base.MemoryEA(m, 0, 17906172, 4)))
	*I(p.Add(a, k[17])) = aV + Z
	h = l0 + 28
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if aa == aU {
		goto A
	}
	ab = 0
	*I(p.Add(a, u(h))) = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4))) = ab
	ac = 18399584
	*I(p.Add(a, v(u(h))+8)) = ac
	*I(p.Add(a, v(u(h))+4)) = ac
	aW = *I(p.Add(a, v(u(h))+16))
	*I(p.Add(a, v(u(h))+12)) = aW
	H = aa
B:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	Fn9058(m, H)
	a = m.M
	if ad != 0 {
		H = ad
		goto B
	}
A:
	m.G0 = e + 32
	return
a:
	return
m:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	D = ar
	goto n
o:
	az = i(m.ExcTag)
	aX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aA {
		goto C
	}
	aB = *I(p.Add(a, u(g)))
	aC = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
C:
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aX)
		m.ExcPending = 1
	}
	goto a
q:
	if u(t) < u(c) {
		l = t
		goto d
	}
	aD = base.I32_rem_u_s(t, c)
	l = aD
	goto d
g:
	if 1 < u(x) {
		goto D
	}
	A = q & (c + -1)
j:
	if A == l {
		G = V
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R+A<<2)), 0, 4))) = n
	aK = *I(p.Add(a, u(d)))
	G = aK
	goto h
t:
	if u(y) < u(c) {
		E = y
		goto e
	}
	aF = base.I32_rem_u_s(y, c)
	E = aF
	goto e
w:
	if u(o) < u(c) {
		F = o
		goto f
	}
	aG = base.I32_rem_u_s(o, c)
	F = aG
	goto f
x:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	q = aI
	V = z
	goto g
D:
	if u(q) < u(c) {
		A = q
		goto j
	}
	aJ = base.I32_rem_u_s(q, c)
	A = aJ
	goto j
}
func Fn27117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var Z, b, l, aa, f, ab, g, ac, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, A, ap, aq, n, ar, as, at, au, av, B, aw, ax i
	var s, ay, t, C, c, o, w, D, E, d, az, aA, x, aB, aC, aD i
	var F, aE, aF, aG, aH, G, aI, aJ, y, aK, aL, aM, H, aN, aO, aP i
	var aQ, aR, aS, z, aT, aU, J, K, e, aV, L, N, aW, aX, q, O i
	var aY, P, Q, aZ, R, a0, a1, T, U, a2, a3, a4, a5, V, r, W i
	var a6, X, Y, a7, a8, a9, h, ba, bb i
	var bc, bd, be j
	_, _, _, _ = aY, a6, a8, ba
	Z = m.G0
	b = Z - 80
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = l
	base.MemoryFill(m, b+36, i(0), i(40))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = aa
	*I(p.Add(a, v(u(l))+184)) = b + 32
	*I(p.Add(a, v(u(b))+28)) = 0
	f = Fn11138(m, b+16, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = Fn11138(m, b+4, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	ad = Fn46958(m, l, f, g, b+28)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto j
	}
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < al {
		goto k
	}
	am = *I(p.Add(a, u(g)))
	Fn9058(m, am)
	a = m.M
k:
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < an {
		goto l
	}
	ao = *I(p.Add(a, u(f)))
	Fn9058(m, ao)
	a = m.M
l:
	if ad != 0 {
		goto d
	}
	A = *I(p.Add(a, v(u(b))+28))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 320, 4)))
	n = m.T0[aq].(func(*base.Module, i) i)(m, A)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if as != at {
		goto e
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	if au != av {
		goto e
	}
	h = 0
b:
	ba = Fn46843(m, b+32)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto f
	}
	m.G0 = b + 80
	return h
d:
	h = 1
	goto b
a:
	a7 = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a8 = Fn46843(m, b+32)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto f
	}
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
f:
	return 0
c:
	ai = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aj {
		goto m
	}
	ak = *I(p.Add(a, u(f)))
	Fn9058(m, ak)
	a = m.M
m:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto a
j:
	af = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ag {
		goto n
	}
	ah = *I(p.Add(a, u(g)))
	Fn9058(m, ah)
	a = m.M
n:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto c
e:
	B = *I(p.Add(a, v(u(b))+28))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 320, 4)))
	s = m.T0[ax].(func(*base.Module, i) i)(m, B)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	C = *I(p.Add(a, u(s)))
	c = C
	o = C
	w = 0
o:
	if o == t {
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = E + 32
	az = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 84, 4)))
	x = m.T0[aA].(func(*base.Module, i) i)(m, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if aD < 0 {
		goto p
	}
	F = x
q:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 112, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 32, 4)))
	aG = m.T0[aF].(func(*base.Module, i, i, i) i)(m, D, F, l3)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto h
	}
	G = *I(p.Add(a, k[18]))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 92, 4)))
	y = m.T0[aJ].(func(*base.Module, i) i)(m, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if aM < 0 {
		goto r
	}
	H = y
s:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 112, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 32, 4)))
	aP = m.T0[aO].(func(*base.Module, i, i, i) i)(m, G, H, l4)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto h
	}
	aR = *I(p.Add(a, u(d)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 108, 4)))
	z = m.T0[aS].(func(*base.Module, i) i)(m, d)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	J = *I(p.Add(a, u(z)))
	K = J
	e = J
t:
	if K == aU {
		goto u
	}
	aV = *I(p.Add(a, v(u(b))+28))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if L != 0 {
		goto v
	}
	N = 0
w:
	aW = Fn27084(m, aV, d, N, l5)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto d
	}
	q = *I(p.Add(a, v(u(z))+4))
	O = e + 4
	aY = base.B2i32(e == q)
	if e == q {
		goto x
	}
	P = O
y:
	if e == q {
		goto z
	}
	Q = O
A:
	K = P
	e = Q
	goto t
i:
	r = *I(p.Add(a, v(u(s))+4))
	W = c + 4
	a6 = base.B2i32(c == r)
	if c == r {
		goto B
	}
	X = W
C:
	if c == r {
		goto D
	}
	Y = W
E:
	c = Y
	o = X
	w = V
	goto o
h:
	V = w
	goto i
g:
	T = base.B2i32(o != t)
	if o != t {
		h = T
		goto b
	}
	U = 1
	if (w^U)&U != 0 {
		h = T
		goto b
	}
	a2 = *I(p.Add(a, v(u(l0))+1028))
	a3 = *I(p.Add(a, v(u(b))+28))
	a4 = Fn46964(m, a2, a3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	h = a4
	goto b
p:
	F = aC
	goto q
r:
	H = aL
	goto s
u:
	aZ = *I(p.Add(a, v(u(b))+28))
	R = 0
	a0 = Fn27038(m, l0, l5, aZ, R, R, 1, d)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		V = 1
		goto i
	}
	goto g
v:
	N = L + 4
	goto w
x:
	P = q
	goto y
z:
	Q = e
	goto A
B:
	X = r
	goto C
D:
	Y = c
	goto E
}
func Fn28516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, e, ah, d, G, ai, g, aj, ak, H, K, n, o, al, x, r i
	var L, am, y, z, an, A, N, ao, O, ap, P, aq, Q, R, q, c i
	var ar, T, C, as, at, au, av, aw, ax, ay, az, aA, U, aB, aC, aD i
	var aE, aF, aG, V, W, X, aH, aI, aJ, h, aK, l, s, Y, Z, D i
	var aL, aM, aa, t, ab, aN, E, aO, ac, aP, aQ, ad, ae i
	var aR, aS, aT, aU, aV j
	var af, ag f
	_, _ = ay, aP
	w = m.G0
	e = Fn12247(m, 18365904, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18365908, 4)))
	if d != 0 {
		goto j
	}
	q = 0
b:
	c = Fn52206(m, 32, 1040)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto k
	}
	if c == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = e
	T = 0
	*I(p.Add(a, u(c))) = T
	C = c + 8
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if as < T {
		goto m
	}
	aR = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = aR
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = at
n:
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = aU
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = aE
	*J(p.Add(a, u(l3))) = 0
o:
	aF = 0
	af = *F(p.Add(a, base.MemoryEA(m, 0, 18365928, 4)))
	aG = *I(p.Add(a, k[19]))
	ag = base.F32_convert_i32_u(aG + 1)
	if d == aF {
		goto p
	}
	if base.F32_lt(base.F32_mul(af, base.F32_convert_i32_u(d)), ag) == 0 {
		l = d
		s = q
		goto c
	}
p:
	V = d<<1 | (base.B2i32(u(d) < 3) | base.B2i32(d&(d+-1) != 0))
	W = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(ag, af)))
	if u(W) < u(V) {
		goto q
	}
	X = W
r:
	Fn28534(m, 18365904, X)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto s
	}
	h = *I(p.Add(a, k[20]))
	if h&(h+-1) != 0 {
		goto t
	}
	l = h
	s = (h + -1) & e
c:
	Y = *I(p.Add(a, k[21]))
	Z = Y + s<<2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if D != 0 {
		goto u
	}
	aL = 0
	aM = *I(p.Add(a, k[22]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aM
	*I(p.Add(a, k[22])) = c
	*I(p.Add(a, u(Z))) = 18365916
	aa = *I(p.Add(a, u(c)))
	if aa == aL {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	ab = l + -1
	if l&ab != 0 {
		goto v
	}
	E = t & ab
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(Y+E<<2)), 0, 4))) = c
e:
	ac = 1
	aP = 0
	aQ = *I(p.Add(a, k[19]))
	*I(p.Add(a, k[19])) = aQ + ac
	ad = ac
	ae = c
w:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(ad)
	*I(p.Add(a, u(l0))) = ae
	return
a:
	return
j:
	G = base.I32_popcnt(d)
	if 1 < u(G) {
		goto x
	}
	g = (d + -1) & e
g:
	aj = 0
	ak = *I(p.Add(a, k[21]))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(ak+g<<2)), 0, 4)))
	if H == aj {
		q = g
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if K == 0 {
		q = g
		goto b
	}
	n = K
y:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o == e {
		goto z
	}
	if 1 < u(G) {
		goto A
	}
	x = o & (d + -1)
h:
	if x != g {
		q = g
		goto b
	}
B:
	R = *I(p.Add(a, u(n)))
	if R != 0 {
		n = R
		goto y
	}
	q = g
	goto b
x:
	if u(e) < u(d) {
		g = e
		goto g
	}
	ai = base.I32_rem_u_s(e, d)
	g = ai
	goto g
z:
	r = n + 8
	L = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if y < L {
		goto C
	}
	z = y
D:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if A < 0 {
		goto E
	}
	N = A
F:
	if z != N {
		Q = L
		goto G
	}
	ao = *I(p.Add(a, u(r)))
	if y < 0 {
		goto H
	}
	O = r
I:
	ap = *I(p.Add(a, u(l1)))
	if A < 0 {
		goto J
	}
	P = l1
K:
	aq = Fn9463(m, O, P, z)
	a = m.M
	Q = base.B2i32(aq == 0)
G:
	if Q == 0 {
		goto B
	}
	ad = 0
	ae = n
	goto w
A:
	if u(o) < u(d) {
		x = o
		goto h
	}
	al = base.I32_rem_u_s(o, d)
	x = al
	goto h
C:
	z = am
	goto D
E:
	N = an
	goto F
H:
	O = ao
	goto I
J:
	P = ap
	goto K
d:
	aD = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = w
	Fn9058(m, c)
	a = m.M
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	goto a
l:
	U = Fn9036(m, 4)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = 9706628
	Fn9040(m, U, 9706744, 3542)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto a
m:
	au = *I(p.Add(a, u(l2)))
	av = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, C, au, av)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		goto n
	}
	ax = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	if ax != 0 {
		m.ExcPending = 1
		goto d
	}
	m.G0 = w
	ay = Fn9042(m, i(aS))
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto d
	}
	Fn9043(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto d
	}
	goto o
i:
	goto a
s:
	aI = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = w
	Fn28533(m, C)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn9058(m, c)
	a = m.M
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto a
q:
	X = V
	goto r
t:
	if !(u(h) <= u(e)) {
		l = h
		s = e
		goto c
	}
	aK = base.I32_rem_u_s(e, h)
	l = h
	s = aK
	goto c
u:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aO
	*I(p.Add(a, u(D))) = c
	goto e
v:
	if u(t) < u(l) {
		E = t
		goto f
	}
	aN = base.I32_rem_u_s(t, l)
	E = aN
	goto f
}
func Fn36666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, c, k, l, n, z, A, C, E, F, o, G, H, J, K, L i
	var N, O, q, P, r, s, h, f, t, w, Q, R, S, T, U, V i
	var W, X, Y, x, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var aB, g i
	var e, aC, aD, aE, aF, aG, aH, aI, aJ d
	var aK, aL j
	_, _, _, _, _ = ad, af, as, aw, ay
	y = m.G0
	c = y - 176
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	l = *I(p.Add(a, v(u(l1))+8))
	n = k - l
	if 4 < u(n) {
		goto h
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 664, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	Fn52178(m, 3072, 0, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	g = 1
c:
	m.G0 = c + 176
	return g
h:
	o = 1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	switch G {
	case 0:
		goto i
	case 1, 2, 3:
		goto f
	default:
		g = o
		goto c
	}
a:
	return 0
f:
	r = 0
	s = k
	h = l
	f = r
j:
	if u((s-h)>>2) <= u(f) {
		g = r
		goto c
	}
	t = f << 2
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto k
	}
	U = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 664, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = 237356
	*I(p.Add(a, v(u(c))+84)) = 375756
	*I(p.Add(a, v(u(c))+80)) = W
	Fn52178(m, 3071, 0, c+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto e
i:
	if n == 8 {
		goto f
	}
	H = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 664, 4)))
	K = m.T0[J].(func(*base.Module, i) i)(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l1))+8))
	O = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = K
	q = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = q
	*I(p.Add(a, v(u(c))+100)) = (O - N) >> (uint(q) % 32)
	Fn52178(m, 3073, 0, c+96)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = o
	goto c
k:
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 1))) = b(x)
	Z = *I(p.Add(a, v(u(l1))+8))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+t)), 0, 4)))
	*I(p.Add(a, v(u(c))+144)) = aa
	*B(p.Add(a, v(u(c))+148)) = b(x)
	*I(p.Add(a, v(u(c))+132)) = 9780968
	*I(p.Add(a, v(u(c))+128)) = 5071
	*I(p.Add(a, v(u(c))+120)) = 9359917
	e = Fn28920(m, c+144, c+120, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto l
	}
	af = Fn36667(m, c+120)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	*D(p.Add(a, v(u(c))+136)) = e
	switch f {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
d:
	ay = Fn28885(m, c+144)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, v(u(l1))+8))
	aB = *I(p.Add(a, v(u(l1))+12))
	s = aB
	h = aA
	f = f + 1
	goto j
b:
	av = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aw = Fn28885(m, c+144)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto a
l:
	ac = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ad = Fn36667(m, c+120)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto b
o:
	Fn36669(m, l2, c+136)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto d
g:
	as = Fn28885(m, c+144)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	goto e
n:
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8)))
	if base.F64_lt(e, aG) != 0 {
		goto p
	}
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 8)))
	if base.F64_gt(e, aH) == 0 {
		goto o
	}
p:
	an = *I(p.Add(a, u(l0)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 664, 4)))
	ap = m.T0[ao].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	aI = *D(p.Add(a, v(u(l0))+200))
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = aJ
	*D(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = aI
	*I(p.Add(a, v(u(c))+56)) = ap
	*D(p.Add(a, v(u(c))+48)) = e
	Fn52178(m, 3617, 0, c+48)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto g
m:
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 8)))
	if base.F64_le(e, aC) != 0 {
		goto q
	}
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 8)))
	if base.F64_gt(e, aD) == 0 {
		goto r
	}
q:
	ah = *I(p.Add(a, u(l0)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 664, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	aE = *D(p.Add(a, v(u(l0))+184))
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = aF
	*D(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = aE
	*I(p.Add(a, v(u(c))+24)) = aj
	*D(p.Add(a, v(u(c))+16)) = e
	Fn52178(m, 3616, 0, c+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto g
r:
	Fn36668(m, l2, c+136)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn36766(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, c, W, A, X, Y, C, Z, aa, D, ab, ac, ad, E, ae, af i
	var ag, F, ah, ai, aj, ak, al, G, am, H, r, f, an, ao, ap, n i
	var aq, ar, as, at, au, g, av, aw, ax, J, ay, K, az, aA, aB, aC i
	var aD, L, aE, N, aF, aG, aH, aI, s, aJ, aK, aL, O, aM, t, P i
	var o, aN, aO, aP, aQ, Q, aR, R, w, aS, x, aT, aU, aV, h, aW i
	var aX, aY, aZ, k, a0, S, a1, a2, a3, a4, y, q, a5, a6, a7, e i
	var a8, a9, z, T, ba, bb, bc, l i
	var U d
	var bd, be, bf j
	_, _ = aX, a8
	V = m.G0
	c = V - 48
	m.G0 = c
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 144, 4)))
	C = m.T0[Y].(func(*base.Module, i, i) i)(m, A, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(l0))+116))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 128, 4)))
	U = m.T0[ac].(func(*base.Module, i) d)(m, D)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+116))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 106, 1))))
	if af != 0 {
		goto h
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(F)
	if F != 0 {
		l = 0
		goto d
	}
	if C != 0 {
		goto i
	}
	ah = *I(p.Add(a, u(l0)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 664, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aj
	Fn52178(m, 3037, 0, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	G = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(G)
	if G != 0 {
		H = 0
		goto j
	}
	am = Fn9923(m, l0)
	a = m.M
	H = am
j:
	l = H
d:
	m.G0 = c + 48
	return l
a:
	return 0
b:
	a8 = Fn35208(m, c+36)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(c))+40))
	T = 0
	*I(p.Add(a, v(u(c))+40)) = T
	if z == T {
		l = e
		goto d
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 4, 4)))
	m.T0[bb].(func(*base.Module, i))(m, z)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	l = e
	goto d
e:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 4, 4)))
	m.T0[a6].(func(*base.Module, i))(m, q)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	e = y
	goto b
h:
	a4 = 1
	*B(p.Add(a, v(u(l0))+106)) = b(a4)
	l = 0
	goto d
i:
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = r
	*I(p.Add(a, v(u(c))+40)) = r
	f = Fn9012(m, 48)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		k = r
		goto f
	}
	ao = m.G1
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+384)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = n
	base.MemoryFill(m, f+4, i(0), i(40))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4))) = aq
	*I(p.Add(a, v(u(n))+184)) = f
	*I(p.Add(a, v(u(c))+36)) = f
	ar = m.G1
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar+384)), 0, 4)))
	at = *I(p.Add(a, u(l0)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 664, 4)))
	g = m.T0[au].(func(*base.Module, i) i)(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		h = n
		goto c
	}
	aw = Fn36553(m, as, g, C, c+44, c+40, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		h = g
		goto c
	}
	if aw == 0 {
		goto k
	}
	J = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(J)
	if J != 0 {
		K = 0
		goto l
	}
	ay = Fn9923(m, l0)
	a = m.M
	K = ay
l:
	e = K
	goto b
f:
	a0 = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	S = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = S
	if k == S {
		goto m
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4)))
	m.T0[a2].(func(*base.Module, i))(m, k)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
m:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto a
c:
	aW = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aX = Fn35208(m, c+36)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		k = h
		goto f
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	k = aZ
	goto f
k:
	if base.F64_gt(U, d(0)) != 0 {
		goto n
	}
	az = *I(p.Add(a, u(l0)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 664, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		h = g
		goto c
	}
	*I(p.Add(a, v(u(c))+16)) = aB
	Fn52178(m, 1210, 0, c+16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		h = g
		goto c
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
	goto b
n:
	*I(p.Add(a, v(u(c))+32)) = 0
	aF = *I(p.Add(a, v(u(c))+40))
	aG = *I(p.Add(a, v(u(c))+44))
	aH = *I(p.Add(a, u(l0)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 664, 4)))
	s = m.T0[aI].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		w = g
		goto g
	}
	aK = Fn37530(m, aG, aF, U, s, c+32)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		w = s
		goto g
	}
	if aK == 0 {
		goto p
	}
	O = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(O)
	if O != 0 {
		t = 0
		goto q
	}
	aM = Fn9923(m, l0)
	a = m.M
	t = aM
q:
	P = *I(p.Add(a, v(u(c))+32))
	if P == 0 {
		e = t
		goto b
	}
	y = t
	q = P
	goto e
g:
	aS = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if x == 0 {
		goto r
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 4)))
	m.T0[aU].(func(*base.Module, i))(m, x)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
r:
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	h = w
	goto c
p:
	o = *I(p.Add(a, v(u(c))+32))
	if o == 0 {
		aN = 1
		*B(p.Add(a, v(u(l0))+106)) = b(aN)
		e = 0
		goto b
	}
	aO = *I(p.Add(a, v(u(c))+44))
	aP = Fn36558(m, aO, o, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		w = s
		goto g
	}
	if aP == 0 {
		y = l1
		q = o
		goto e
	}
	Q = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Q)
	if Q != 0 {
		R = 0
		goto s
	}
	aR = Fn9923(m, l0)
	a = m.M
	R = aR
s:
	y = R
	q = o
	goto e
	goto a
}
func Fn36793(m *base.Module, l0 int32) float64 {
	a := m.M
	var q, K, c, L, r, N, O, s, P, Q, R, t, S, T, U, V i
	var W, X, e, Y, Z, aa, k, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, w, al, am, an, ao, x, ap, aq, ar, as, y, at, au, av, aw i
	var ax, ay, az, aA, z, aB, A, aC, aD, aE, aF, aG, aH, aI, aJ, aK i
	var l, C, aL, aM, aN, aO, aP, aQ, f, aR, E, aS, aT, aU, aV, n i
	var F, aW, aX, aY, aZ, a0, g, a1, G, a2 i
	var H, a3, h, o d
	var a4, a5 j
	_, _ = aO, aZ
	q = 0
	K = m.G0
	c = K - 80
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))) = b(q)
	*I(p.Add(a, v(u(c))+72)) = q
	*I(p.Add(a, v(u(c))+68)) = 15060140
	*J(p.Add(a, v(u(c))+60)) = 0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 144, 4)))
	s = m.T0[O].(func(*base.Module, i, i) i)(m, r, c+60)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *I(p.Add(a, v(u(l0))+116))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(t)
	H = d(0)
	if t != 0 {
		o = H
		goto e
	}
	if s != 0 {
		goto g
	}
	S = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 664, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*I(p.Add(a, u(c))) = U
	Fn52178(m, 1815, 0, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(X)
	o = H
e:
	g = c + 60
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if a1 != 1 {
		goto h
	}
	G = 0
	*I(p.Add(a, v(u(g))+12)) = G
	*B(p.Add(a, v(u(g))+16)) = b(G)
	a2 = *I(p.Add(a, u(g)))
	Fn9058(m, a2)
	a = m.M
	*J(p.Add(a, u(g))) = 0
h:
	m.G0 = c + 80
	return o
c:
	n = *I(p.Add(a, v(u(c))+48))
	F = 0
	*I(p.Add(a, v(u(c))+48)) = F
	if n == F {
		goto i
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4)))
	m.T0[aX].(func(*base.Module, i))(m, n)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto d
	}
i:
	aZ = Fn35208(m, c+52)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto d
	}
	o = h
	goto e
j:
	aT = Fn39744(m, aF, aE, aI, c+40, l0+106)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto d
	}
	if aT == 0 {
		goto k
	}
	aV = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aV)
	h = d(0)
	goto c
b:
	aQ = i(m.ExcTag)
	a5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	f = c + 60
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if aR != 1 {
		goto l
	}
	E = 0
	*I(p.Add(a, v(u(f))+12)) = E
	*B(p.Add(a, v(u(f))+16)) = b(E)
	aS = *I(p.Add(a, u(f)))
	Fn9058(m, aS)
	a = m.M
	*J(p.Add(a, u(f))) = 0
l:
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(a5)
		m.ExcPending = 1
	}
d:
	return d(0)
g:
	e = Fn9012(m, 48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = m.G1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+384)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = k
	base.MemoryFill(m, e+4, i(0), i(40))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4))) = ab
	*I(p.Add(a, v(u(k))+184)) = e
	*I(p.Add(a, v(u(c))+52)) = e
	*I(p.Add(a, v(u(c))+48)) = 0
	ac = m.G1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+384)), 0, 4)))
	ae = *I(p.Add(a, u(l0)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 664, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn36553(m, ad, ag, s, c+56, c+48, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto m
	}
	ak = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ak)
	h = d(0)
	goto c
a:
	aK = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	C = 0
	*I(p.Add(a, v(u(c))+48)) = C
	if l == C {
		goto n
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	m.T0[aM].(func(*base.Module, i))(m, l)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto d
	}
n:
	aO = Fn35208(m, c+52)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto b
m:
	w = *I(p.Add(a, v(u(c))+48))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, w)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 3 {
		goto f
	}
	x = *I(p.Add(a, v(u(c))+48))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, x)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 6 {
		goto f
	}
	y = *I(p.Add(a, v(u(c))+48))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 12, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, y)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, u(l0)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 664, 4)))
	az = m.T0[ay].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+24)) = az
	z = av + -1
	if 6 < u(z) {
		A = 842672
		goto o
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(z<<2)), 10844992, 4)))
	A = aB
o:
	*I(p.Add(a, v(u(c))+20)) = A
	*I(p.Add(a, v(u(c))+16)) = 856288
	Fn52178(m, 3516, 0, c+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aD)
	h = d(0)
	goto c
f:
	aE = *I(p.Add(a, v(u(c))+48))
	aF = *I(p.Add(a, v(u(c))+56))
	aG = *I(p.Add(a, u(l0)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 664, 4)))
	aI = m.T0[aH].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto j
k:
	a3 = *D(p.Add(a, v(u(c))+40))
	h = a3
	goto c
}
func Fn42741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var K, b, L, N, O, P, h, Q, R, S, T, U, t, e, w, x i
	var y, V, l, n, W, X, Y, Z, aa, o, ab, ac, ad, ae, af, q i
	var ag, ah, c, z, ai, A, r, B, C, E, s, f, F, g, aj, G d
	var ak, al, am, an, ao, H, ap d
	var aq, ar, as j
	_, _, _, _, _, _ = T, U, Z, aa, ae, af
	K = m.G0
	b = K - 32
	m.G0 = b
	L = base.AtomicLoad32_8u(m, i(0), i(18375808))
	if L&1 != 0 {
		goto b
	}
	N = Fn8947(m, 18375808)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375800, 8))) = 4609753056924675352
	Fn8949(m, 18375808)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(ag, d(0.8487))
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	c = base.F64_abs(base.F64_div(ah, d(1.3523)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = c
	if base.F64_ge(c, d(1)) == 0 {
		goto f
	}
	if base.F64_gt(c, d(1.000001)) == 0 {
		goto g
	}
	h = Fn41819(m, b+16, -20)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 429496729781
	*I(p.Add(a, v(u(b))+4)) = 579101
	*I(p.Add(a, u(b))) = 244222
	Fn41820(m, h, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto h
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	ap = *D(p.Add(a, u(l4)))
	*D(p.Add(a, u(l4))) = base.F64_div(ap, H)
	m.G0 = b + 32
	return
f:
	t = base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_mul(c, d(18))))
	if 17 < u(t) {
		goto i
	}
	e = t
e:
	q = e<<5 + i(k[23])
	r = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	if base.F64_gt(r, c) == 0 {
		goto j
	}
	e = e + -1
	goto e
g:
	z = *D(p.Add(a, base.MemoryEA(m, 0, 18375800, 8)))
	ai = *D(p.Add(a, u(l3)))
	if base.F64_lt(ai, d(0)) != 0 {
		goto k
	}
	A = z
l:
	*D(p.Add(a, u(l5))) = A
	H = d(0.5322)
	goto d
h:
	S = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 10891920
	T = Fn8971(m, h+8)
	a = m.M
	U = Fn8959(m, h)
	a = m.M
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
k:
	A = base.F64_neg(z)
	goto l
i:
	o = Fn41819(m, b+16, -20)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 429496729790
	*I(p.Add(a, v(u(b))+4)) = 579101
	*I(p.Add(a, u(b))) = 244222
	Fn41820(m, o, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto m
	}
	goto c
n:
	C = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8)))
	E = *D(p.Add(a, v(u(q))+8))
	s = *D(p.Add(a, v(u(q))+16))
	f = base.F64_div(base.F64_mul(base.F64_sub(c, r), d(5)), base.F64_sub(B, r))
	x = -101
o:
	y = x + 1
	if y == 0 {
		goto p
	}
	F = base.F64_div(base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, C), s)), E)), base.F64_sub(r, c)), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(base.F64_mul(f, d(3)), C), base.F64_add(s, s))), E))
	g = base.F64_sub(f, F)
	if base.F64_lt(base.F64_abs(F), d(1e-08)) == 0 {
		f = g
		x = y
		goto o
	}
	aj = Fn41901(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	G = base.F64_mul(base.F64_add(g, base.F64_convert_i32_s(e*5)), aj)
	*D(p.Add(a, u(l5))) = G
	ak = *D(p.Add(a, u(l3)))
	if base.F64_lt(ak, d(0)) == 0 {
		goto q
	}
	*D(p.Add(a, u(l5))) = base.F64_neg(G)
q:
	l = e << 5
	al = *D(p.Add(a, base.MemoryEA(m, v(u(l+i(k[24]))), 0, 8)))
	am = *D(p.Add(a, base.MemoryEA(m, v(u(l+i(k[25]))), 0, 8)))
	an = *D(p.Add(a, base.MemoryEA(m, v(u(l+i(k[26]))), 0, 8)))
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l+i(k[27]))), 0, 8)))
	H = base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, al), am)), an)), ao)
	goto d
j:
	w = e + 1
	B = *D(p.Add(a, base.MemoryEA(m, v(u(w<<5+i(k[23]))), 0, 8)))
	if base.F64_le(B, c) != 0 {
		e = w
		goto e
	}
	goto n
p:
	n = Fn41819(m, b+16, -53)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 408021893328
	*I(p.Add(a, v(u(b))+4)) = 579101
	*I(p.Add(a, u(b))) = 244222
	Fn41820(m, n, b)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto c
	}
	Y = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 10891920
	Z = Fn8971(m, n+8)
	a = m.M
	aa = Fn8959(m, n)
	a = m.M
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto a
m:
	ad = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 10891920
	ae = Fn8971(m, o+8)
	a = m.M
	af = Fn8959(m, o)
	a = m.M
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto a
}
func Fn44224(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, as, c, G, at, J, l, K, L, N, O, au, P, Q, av, aw i
	var n, R, ax, ay, S, T, U, az, V, aA, f, W, aB, aC, aD, X i
	var o, q, aE, Y, aF, aG, aH, aI, Z, r, s, t, aa, ab, ac, ad i
	var ae, w, af, ag, x, d, k, aJ, y, h, aK, aL, aM, aN, z, aO i
	var aP, aQ, aR, ah, aS, ai, aj, ak, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, e, al, A, a5, C, D, a6, am, E, an, ao, ap i
	var aq, a7, a8, a9, ba, F, bb, bc, bd, be, ar i
	g = 0
	as = m.G0
	c = as - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(g)
	*B(p.Add(a, v(u(c))+14)) = b(g)
	*B(p.Add(a, v(u(c))+13)) = b(g)
	*B(p.Add(a, v(u(c))+12)) = b(g)
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 356, 4)))
	if at == g {
		f = G
		goto g
	}
	J = l0 + 56
	l = g
	K = 1
	L = c + 15
	N = c + 13
h:
	O = *I(p.Add(a, u(l0)))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 436, 1))))
	if au&1 != 0 {
		n = O
		goto i
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(J+l<<2)), 0, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	av = Q | 1
	*B(p.Add(a, u(P))) = b(av)
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(Q)
	aw = *I(p.Add(a, u(l0)))
	n = aw
i:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 360, 4)))
	if R == 0 {
		goto j
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(J+l<<2)), 0, 4)))
	ay = *I(p.Add(a, v(u(n))+356))
	S = -1
	T = ax + ay + S
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(U)
	az = i(j(U) | j(S<<(uint(R)%32)))
	*B(p.Add(a, u(T))) = b(az)
j:
	V = 1
	if K&V != 0 {
		l = V
		K = 0
		L = c + 14
		N = c + 12
		goto h
	}
	aA = *I(p.Add(a, u(l0)))
	f = aA
g:
	W = 0
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 404, 4)))
	aC = *I(p.Add(a, v(u(f))+400))
	aD = *I(p.Add(a, v(u(f))+396))
	if aB+aC != W-aD {
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(o) <= u(X) {
		goto k
	}
	q = X
l:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if aE != -1 {
		goto b
	}
	Y = q + 4
	if u(Y) < u(o) {
		q = Y
		goto l
	}
k:
	aF = *I(p.Add(a, v(u(l1))+8))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if aF|aG != -1 {
		goto b
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	Z = *I(p.Add(a, v(u(f))+304))
	r = 0
	if Z == r {
		w = r
		goto d
	}
	s = aH
	t = aI
	aa = Z
m:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if ab != ac {
		goto n
	}
	ad = 1
	ae = aa + -1
	if ae != 0 {
		s = s + ad
		t = t + ad
		aa = ae
		goto m
	}
	w = r
d:
	C = f
	D = base.B2i32(w != 0)
e:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 356, 4)))
	if a6 == 0 {
		goto o
	}
	am = l0 + 56
	E = 0
	an = 1
	ao = c + 15
	ap = c + 13
p:
	aq = *I(p.Add(a, u(l0)))
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 436, 1))))
	if a7&1 != 0 {
		F = aq
		goto q
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(am+E<<2)), 0, 4)))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 1))) = b(a9)
	ba = *I(p.Add(a, u(l0)))
	F = ba
q:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 360, 4)))
	if bb == 0 {
		goto r
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(am+E<<2)), 0, 4)))
	bd = *I(p.Add(a, v(u(F))+356))
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(bc+bd+-1)), 0, 1))) = b(be)
r:
	ar = 1
	if an&ar != 0 {
		E = ar
		an = 0
		ao = c + 14
		ap = c + 12
		goto p
	}
o:
	m.G0 = c + 16
	return D & 1
b:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if ag == 0 {
		C = f
		D = W
		goto e
	}
	x = af + 4
	d = ag
	k = 0
s:
	if k&1 != 0 {
		A = k
		goto f
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 2))))
	if u(aJ) <= u(y) {
		A = k
		goto f
	}
	h = 0
	aK = *I(p.Add(a, u(l1)))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK+i(u(y)>>3))), 0, 1))))
	if i(u(aL)>>(uint(y&7)%32))&1 == h {
		e = h
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	if aM == 0 {
		goto t
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 1))))
	if aN&1 == 0 {
		e = h
		goto a
	}
t:
	z = *I(p.Add(a, v(u(d))+12))
	if z != 0 {
		goto u
	}
	aO = i(*B(p.Add(a, v(u(d))+16)))
	if aO != 0 {
		goto v
	}
	aP = *I(p.Add(a, v(u(d))+24))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 1690, 1))))
	if aQ == 0 {
		goto w
	}
x:
	e = 1
a:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if al != 0 {
		x = x + 4
		d = al
		k = e
		goto s
	}
	A = e
f:
	a5 = *I(p.Add(a, u(l0)))
	C = a5
	D = A
	goto e
n:
	w = ab - ac
	goto d
c:
	aZ = *I(p.Add(a, u(l0)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 368, 4)))
	a1 = *I(p.Add(a, u(d)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 196, 4)))
	a3 = m.T0[a2].(func(*base.Module, i, i) i)(m, d, a0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto y
	}
	e = base.B2i32(a3 != 0)
	goto a
w:
	aX = *I(p.Add(a, v(u(d))+24))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 1690, 1))))
	if aY != 0 {
		e = h
		goto a
	}
	goto c
u:
	ah = i(*B(p.Add(a, v(u(d))+106)))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	ai = 255
	aj = ah & aS & ai
	ak = 0
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	aU = *I(p.Add(a, v(u(d))+24))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 56, 4)))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aT+(z-aV))), 0, 1))))
	if base.B2i32(aj != ak)^base.B2i32(ah&aW&ai != ak) != 0 {
		goto x
	}
	if aj == 0 {
		goto c
	}
	e = h
	goto a
v:
	aR = i(*B(p.Add(a, v(u(d))+17)))
	if aR == 0 {
		goto c
	}
	e = h
	goto a
y:
	return 0
}
func Fn44916(m *base.Module, l0 int32) int32 {
	a := m.M
	var ad, b, ae, D, E, h, F, af, t, G, H, ag, J, K, ah, e i
	var L, N, O, ai, c, l, n, aj, ak, al, w, x, am, an, P, ao i
	var Q, ap, d, aq, R, y, ar, as, o, at, f, au, av, T, q, aw i
	var ax, g, ay, U, az, V, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var aK, aL, aM, z, aN, aO, aP, r, W, X, aQ, aR, aS, aT, Y, A i
	var aU, aV, s, aW, aX, aY, aZ, a0, a1, a2, a3, a4, Z, C, aa, a5 i
	var ab i
	var a6, a7, ac, a8 j
	_ = aA
	ad = m.G0
	b = ad - 48
	m.G0 = b
	ae = *I(p.Add(a, base.MemoryEA(m, 36, 16043876, 4)))
	D = ae + 1
	E = l0 + -1
m:
	h = E + 1
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+F)), 0, 1))))
	if af&8 != 0 {
		E = h
		goto m
	}
	t = base.B2i32(F == 43)
n:
	G = t + 1
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 1))))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+H)), 0, 1))))
	if ag&8 != 0 {
		t = G
		goto n
	}
	J = h + G + -1
	K = H
o:
	ah = *I(p.Add(a, k[28]))
	e = J
	L = K
p:
	N = L & 255
	if N == 44 {
		goto q
	}
	if N == 0 {
		goto e
	}
	O = b + 28
	ai = m.G0
	c = ai - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = e
	*I(p.Add(a, v(u(c))+8)) = O
	if O != 0 {
		goto r
	}
	l = 0
s:
	n = 1
	switch i(4) {
	case 0:
		goto t
	default:
		d = n
	case 4:
		goto f
	case 6:
		goto u
	}
a:
	m.G0 = c + 16
	if d != 0 {
		goto b
	}
	aq = *I(p.Add(a, k[28]))
	R = e + 35
v:
	y = R + 1
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq+1+ar)), 0, 1))))
	if as&8 != 0 {
		R = y
		goto v
	}
	o = Fn9646(m, b+16, 9359917)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	f = y
g:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if au != 58 {
		goto w
	}
	av = *I(p.Add(a, k[28]))
	T = f
x:
	q = T + 1
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(av+1+aw)), 0, 1))))
	if ax&8 != 0 {
		T = q
		goto x
	}
	g = Fn9646(m, b+4, 9359917)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto h
	}
	U = Fn65734(m, g, q)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto i
	}
	V = q + U
	if U == 0 {
		goto y
	}
	aA = Fn9696(m, o, g)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto i
	}
	s = V
j:
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < aW {
		f = s
		goto g
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aY = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, aX, aY&2147483647)
	a = m.M
	f = s
	goto g
k:
	m.G0 = b + 48
	return ab
z:
	ab = 1
	goto k
e:
	goto z
q:
	Z = e
A:
	C = Z + 1
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah+1+aa)), 0, 1))))
	if a5&8 != 0 {
		Z = C
		goto A
	}
	e = C
	L = aa
	goto p
b:
	ab = 0
	goto k
r:
	l = c + 8
	goto s
l:
	d = 0
	goto a
f:
	w = 1
	x = -16
B:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(k[29]))), 0, 4)))
	an = Fn65746(m, am, c+12, l)
	a = m.M
	if an != 0 {
		d = w
		goto a
	}
	P = *I(p.Add(a, v(u(c))+12))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if ao != 45 {
		d = w
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = P + 1
	Q = x + 4
	if Q != 0 {
		x = Q
		goto B
	}
	ap = Fn65746(m, 6, c+12, l)
	a = m.M
	if ap != 0 {
		d = w
		goto a
	}
	goto l
u:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if ak != 123 {
		d = n
		goto a
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 37, 1))))
	if al != 125 {
		d = n
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = e + 1
	goto f
t:
	aj = Fn65746(m, 16, c+12, l)
	a = m.M
	if aj == 0 {
		goto l
	}
	d = n
	goto a
c:
	return 0
d:
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < aZ {
		goto C
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	a1 = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, a0, a1&2147483647)
	a = m.M
C:
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < a2 {
		goto b
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	a4 = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, a3, a4&2147483647)
	a = m.M
	goto b
y:
	ac = Fn9459(m, V, b+44, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	if 9223372036854775807 <= v(ac) {
		goto d
	}
	if ac == 0 {
		goto d
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	aP = *I(p.Add(a, k[28]))
	r = aO
D:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	X = r + 1
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP+1+W)), 0, 1))))
	if aQ&8 != 0 {
		r = X
		goto D
	}
	if W == 45 {
		goto E
	}
	s = r + 0
	goto j
w:
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < aK {
		goto F
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aM = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, aL, aM&2147483647)
	a = m.M
F:
	z = i(*B(p.Add(a, u(f))))
	if z == 44 {
		J = f
		K = z
		goto o
	}
	if z != 0 {
		goto b
	}
	goto e
h:
	aG = i(m.ExcTag)
	a7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < aH {
		goto G
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aJ = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
G:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(a7)
		m.ExcPending = 1
	}
	goto c
i:
	aC = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < aD {
		goto H
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aF = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
H:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
	goto h
E:
	a8 = Fn9459(m, X, b+44, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	if 9223372036854775807 <= v(a8) {
		goto d
	}
	aS = *I(p.Add(a, v(u(b))+44))
	aT = *I(p.Add(a, k[28]))
	Y = aS + -1
I:
	A = Y + 1
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aT+1+aU)), 0, 1))))
	if aV&8 != 0 {
		Y = A
		goto I
	}
	s = A
	goto j
}
func Fn45131(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, b, P, Q, R, S, T, V, W, X, x, Y, Z, aa, ab, h i
	var f, y, z, A, ac, ad, ae, af, C, ag, ah, d, ai, aj, l, D i
	var ak, n, E, c, F, o, al, am, an, G, e, ao, q, r, ap, aq i
	var s, t, ar, as, at, au, av, aw, ax, H, ay, az, aA, K, aB, aC i
	var aD, g, aE, w, aF, L, aG, aH, aI, aJ, aK i
	var aL, N, aM, aN j
	_, _, _, _, _ = at, aw, az, aB, aE
	O = m.G0
	b = O - 320
	m.G0 = b
	base.MemoryFill(m, b+80, i(0), i(240))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = 17711136
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6208, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = P
	if l2 != 0 {
		goto i
	}
	Q = *I(p.Add(a, v(u(l1))+v(k[30])))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+32)), 0, 4)))
	if R != 0 {
		goto j
	}
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = 1
j:
	S = *I(p.Add(a, v(u(l1))+v(k[31])))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = S
	aL = *J(p.Add(a, v(u(l1))+v(k[32])))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8))) = aL
	T = *I(p.Add(a, v(u(l1))+v(k[33])))
	*I(p.Add(a, v(u(b))+72)) = T
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6884, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 292, 4))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = 0
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = N
	*J(p.Add(a, v(u(b))+32)) = N
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 1))))
	if W != 1 {
		goto k
	}
	Fn45112(m, l0, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
k:
	x = *I(p.Add(a, v(u(l0))+4))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	if 0 < Z {
		h = 1
		goto d
	}
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if aa != 1 {
		h = 0
		goto d
	}
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	h = base.B2i32(ab == 0)
d:
	f = Y
	y = x
l:
	if f == 0 {
		K = 0
		goto e
	}
	z = f + 8
	if h != 0 {
		goto m
	}
	A = Fn26320(m, 0, z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = A
	if A == 0 {
		goto b
	}
	Fn45121(m, b+32, b+28)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
n:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 20, 4)))
	if C == 0 {
		goto b
	}
	ag = m.T0[C].(func(*base.Module, i) i)(m, b+72)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	d = Fn9626(m, b+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = 0
	D = Fn64572(m, aj, 65536, l, l)
	a = m.M
	if D == l {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 1
o:
	ak = *I(p.Add(a, u(d)))
	n = 0
	E = Fn64572(m, ak, 2, n, n)
	a = m.M
	if E == n {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 10207
p:
	c = 31
q:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[34]))), 0, 1))))
	if F == 47 {
		goto f
	}
	if F == 92 {
		goto f
	}
	c = c + -1
	goto q
g:
	if -1 < g {
		goto r
	}
	aK = *I(p.Add(a, v(u(b))+40))
	Fn9058(m, aK)
	a = m.M
r:
	m.G0 = b + 320
	return K
a:
	aH = i(m.ExcTag)
	aN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if -1 < aI {
		goto s
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	Fn9058(m, aJ)
	a = m.M
s:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(aN)
		m.ExcPending = 1
	}
	return 0
e:
	aB = Fn45111(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, v(u(b))+44))
	g = *I(p.Add(a, v(u(b))+36))
	aE = base.B2i32(g < 0)
	if g < 0 {
		goto t
	}
	w = g
u:
	if w == 0 {
		goto g
	}
	aF = *I(p.Add(a, v(u(b))+40))
	if g < 0 {
		goto v
	}
	L = b + 40
w:
	Fn26329(m, 0, L, w)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto g
x:
	az = Fn9629(m, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	K = 1
	goto e
b:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	f = ay
	y = H
	goto l
m:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if ae == 0 {
		goto b
	}
	goto n
f:
	o = 0
	if c == 26 {
		goto y
	}
	if c != 16 {
		e = o
		goto c
	}
y:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[35]))), 0, 1))))
	if al != 112 {
		e = o
		goto c
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[36]))), 0, 1))))
	if am != 108 {
		e = o
		goto c
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[37]))), 0, 1))))
	if an == 95 {
		goto z
	}
	G = 0
A:
	e = G
c:
	if e == 0 {
		goto h
	}
	ao = *I(p.Add(a, u(d)))
	q = 0
	r = Fn64572(m, ao, 512, q, q)
	a = m.M
	if r == q {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = e
	ap = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = ap
h:
	aq = *I(p.Add(a, u(d)))
	s = 0
	t = Fn64572(m, aq, 256, s, s)
	a = m.M
	if t == s {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 14
	*I(p.Add(a, u(t))) = 321785
B:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	*I(p.Add(a, u(b))) = as
	at = Fn45122(m, d, 480218, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto C
	}
	goto x
z:
	G = 305676
	goto A
C:
	av = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aw = Fn9629(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto a
t:
	w = aD
	goto u
v:
	L = aF
	goto w
}
func Fn45147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, c, R, S, T, V, W, X, y, Y, Z, z, aa, ab, ac, ad i
	var l, A, g, C, D, ae, af, ag, ah, E, ai, aj, e, ak, al, n i
	var F, am, o, G, d, H, q, an, ao, ap, K, f, aq, r, s, ar i
	var as, t, w, at, au, av, aw, ax, ay, az, L, aA, aB, aC, N, aD i
	var aE, aF, h, aG, x, aH, O, aI, aJ, aK, aL, aM i
	var aN, P, aO, aP j
	_, _, _, _, _ = av, ay, aB, aD, aG
	Q = m.G0
	c = Q - 112
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 7980, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = R
	*I(p.Add(a, v(u(c))+72)) = l2 + 1516
	*I(p.Add(a, v(u(c))+76)) = l2 + 1710
	*I(p.Add(a, v(u(c))+88)) = l2 + 9146
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 7992, 4)))
	*I(p.Add(a, v(u(c))+84)) = S
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 9664, 8)))
	*J(p.Add(a, v(u(c))+96)) = aN
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 9677, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(T)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4512, 4)))
	*I(p.Add(a, v(u(c))+64)) = V
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6208, 4)))
	*I(p.Add(a, v(u(c))+68)) = W
	X = i(*B(p.Add(a, v(u(l2))+1966)))
	if X != 0 {
		goto i
	}
	y = 1967
j:
	*I(p.Add(a, v(u(c))+80)) = l2 + y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = P
	*J(p.Add(a, v(u(c))+24)) = P
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 1))))
	if Y != 1 {
		goto k
	}
	Fn45112(m, l0, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
k:
	z = *I(p.Add(a, v(u(l0))+4))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	if 0 < ab {
		l = 1
		goto d
	}
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if ac != 1 {
		l = 0
		goto d
	}
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	l = base.B2i32(ad == 0)
d:
	A = z
	g = aa
l:
	if g == 0 {
		N = 0
		goto e
	}
	C = g + 8
	if l != 0 {
		goto m
	}
	D = Fn26320(m, 0, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+20)) = D
	if D == 0 {
		goto b
	}
	Fn45121(m, c+24, c+20)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
n:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	if E == 0 {
		goto b
	}
	ai = m.T0[E].(func(*base.Module, i) i)(m, c+64)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	e = Fn9626(m, c+4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = 0
	F = Fn64572(m, al, 65536, n, n)
	a = m.M
	if F == n {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 1
o:
	am = *I(p.Add(a, u(e)))
	o = 0
	G = Fn64572(m, am, 2, o, o)
	a = m.M
	if G == o {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 10207
p:
	d = 31
q:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[34]))), 0, 1))))
	if H == 47 {
		goto f
	}
	if H == 92 {
		goto f
	}
	d = d + -1
	goto q
i:
	y = 2097
	goto j
g:
	if -1 < h {
		goto r
	}
	aM = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, aM)
	a = m.M
r:
	m.G0 = c + 112
	return N
a:
	aJ = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if -1 < aK {
		goto s
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	Fn9058(m, aL)
	a = m.M
s:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	return 0
e:
	aD = Fn45111(m, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(c))+36))
	h = *I(p.Add(a, v(u(c))+28))
	aG = base.B2i32(h < 0)
	if h < 0 {
		goto t
	}
	x = h
u:
	if x == 0 {
		goto g
	}
	aH = *I(p.Add(a, v(u(c))+32))
	if h < 0 {
		goto v
	}
	O = c + 32
w:
	Fn26329(m, 0, O, x)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto g
x:
	aB = Fn9629(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	N = 1
	goto e
b:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	A = L
	g = aA
	goto l
m:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if ag == 0 {
		goto b
	}
	goto n
f:
	q = 0
	if d == 26 {
		goto y
	}
	if d != 16 {
		f = q
		goto c
	}
y:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[35]))), 0, 1))))
	if an != 112 {
		f = q
		goto c
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[36]))), 0, 1))))
	if ao != 108 {
		f = q
		goto c
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[37]))), 0, 1))))
	if ap == 95 {
		goto z
	}
	K = 0
A:
	f = K
c:
	if f == 0 {
		goto h
	}
	aq = *I(p.Add(a, u(e)))
	r = 0
	s = Fn64572(m, aq, 512, r, r)
	a = m.M
	if s == r {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = f
	ar = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = ar
h:
	as = *I(p.Add(a, u(e)))
	t = 0
	w = Fn64572(m, as, 256, t, t)
	a = m.M
	if w == t {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 12
	*I(p.Add(a, u(w))) = 69694
B:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	*I(p.Add(a, u(c))) = au
	av = Fn45122(m, e, 479255, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto C
	}
	goto x
z:
	K = 305676
	goto A
C:
	ax = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ay = Fn9629(m, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto a
t:
	x = aF
	goto u
v:
	O = aH
	goto w
}
func Fn45148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, c, R, S, T, V, W, X, y, Y, Z, z, aa, ab, ac, ad i
	var l, A, g, C, D, ae, af, ag, ah, E, ai, aj, e, ak, al, n i
	var F, am, o, G, d, H, q, an, ao, ap, K, f, aq, r, s, ar i
	var as, t, w, at, au, av, aw, ax, ay, az, L, aA, aB, aC, N, aD i
	var aE, aF, h, aG, x, aH, O, aI, aJ, aK, aL, aM i
	var aN, P, aO, aP j
	_, _, _, _, _ = av, ay, aB, aD, aG
	Q = m.G0
	c = Q - 112
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 7980, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = R
	*I(p.Add(a, v(u(c))+72)) = l2 + 1516
	*I(p.Add(a, v(u(c))+76)) = l2 + 1710
	*I(p.Add(a, v(u(c))+88)) = l2 + 9146
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 7992, 4)))
	*I(p.Add(a, v(u(c))+84)) = S
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 9664, 8)))
	*J(p.Add(a, v(u(c))+96)) = aN
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 9677, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(T)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4512, 4)))
	*I(p.Add(a, v(u(c))+64)) = V
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6208, 4)))
	*I(p.Add(a, v(u(c))+68)) = W
	X = i(*B(p.Add(a, v(u(l2))+1966)))
	if X != 0 {
		goto i
	}
	y = 1967
j:
	*I(p.Add(a, v(u(c))+80)) = l2 + y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = P
	*J(p.Add(a, v(u(c))+24)) = P
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 1))))
	if Y != 1 {
		goto k
	}
	Fn45112(m, l0, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
k:
	z = *I(p.Add(a, v(u(l0))+4))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	if 0 < ab {
		l = 1
		goto d
	}
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if ac != 1 {
		l = 0
		goto d
	}
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	l = base.B2i32(ad == 0)
d:
	A = z
	g = aa
l:
	if g == 0 {
		N = 0
		goto e
	}
	C = g + 8
	if l != 0 {
		goto m
	}
	D = Fn26320(m, 0, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+20)) = D
	if D == 0 {
		goto b
	}
	Fn45121(m, c+24, c+20)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
n:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	if E == 0 {
		goto b
	}
	ai = m.T0[E].(func(*base.Module, i) i)(m, c+64)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	e = Fn9626(m, c+4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = 0
	F = Fn64572(m, al, 65536, n, n)
	a = m.M
	if F == n {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 1
o:
	am = *I(p.Add(a, u(e)))
	o = 0
	G = Fn64572(m, am, 2, o, o)
	a = m.M
	if G == o {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 10207
p:
	d = 31
q:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[34]))), 0, 1))))
	if H == 47 {
		goto f
	}
	if H == 92 {
		goto f
	}
	d = d + -1
	goto q
i:
	y = 2097
	goto j
g:
	if -1 < h {
		goto r
	}
	aM = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, aM)
	a = m.M
r:
	m.G0 = c + 112
	return N
a:
	aJ = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if -1 < aK {
		goto s
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	Fn9058(m, aL)
	a = m.M
s:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	return 0
e:
	aD = Fn45111(m, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(c))+36))
	h = *I(p.Add(a, v(u(c))+28))
	aG = base.B2i32(h < 0)
	if h < 0 {
		goto t
	}
	x = h
u:
	if x == 0 {
		goto g
	}
	aH = *I(p.Add(a, v(u(c))+32))
	if h < 0 {
		goto v
	}
	O = c + 32
w:
	Fn26329(m, 0, O, x)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto g
x:
	aB = Fn9629(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	N = 1
	goto e
b:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	A = L
	g = aA
	goto l
m:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if ag == 0 {
		goto b
	}
	goto n
f:
	q = 0
	if d == 26 {
		goto y
	}
	if d != 16 {
		f = q
		goto c
	}
y:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[35]))), 0, 1))))
	if an != 112 {
		f = q
		goto c
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[36]))), 0, 1))))
	if ao != 108 {
		f = q
		goto c
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[37]))), 0, 1))))
	if ap == 95 {
		goto z
	}
	K = 0
A:
	f = K
c:
	if f == 0 {
		goto h
	}
	aq = *I(p.Add(a, u(e)))
	r = 0
	s = Fn64572(m, aq, 512, r, r)
	a = m.M
	if s == r {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = f
	ar = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = ar
h:
	as = *I(p.Add(a, u(e)))
	t = 0
	w = Fn64572(m, as, 256, t, t)
	a = m.M
	if w == t {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 11
	*I(p.Add(a, u(w))) = 248516
B:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	*I(p.Add(a, u(c))) = au
	av = Fn45122(m, e, 479897, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto C
	}
	goto x
z:
	K = 305676
	goto A
C:
	ax = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ay = Fn9629(m, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto a
t:
	x = aF
	goto u
v:
	O = aH
	goto w
}
func Fn45149(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, c, R, S, T, V, W, X, y, Y, Z, z, aa, ab, ac, ad i
	var l, A, g, C, D, ae, af, ag, ah, E, ai, aj, e, ak, al, n i
	var F, am, o, G, d, H, q, an, ao, ap, K, f, aq, r, s, ar i
	var as, t, w, at, au, av, aw, ax, ay, az, L, aA, aB, aC, N, aD i
	var aE, aF, h, aG, x, aH, O, aI, aJ, aK, aL, aM i
	var aN, P, aO, aP j
	_, _, _, _, _ = av, ay, aB, aD, aG
	Q = m.G0
	c = Q - 112
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 7980, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = R
	*I(p.Add(a, v(u(c))+72)) = l2 + 1516
	*I(p.Add(a, v(u(c))+76)) = l2 + 1710
	*I(p.Add(a, v(u(c))+88)) = l2 + 9146
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 7992, 4)))
	*I(p.Add(a, v(u(c))+84)) = S
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 9664, 8)))
	*J(p.Add(a, v(u(c))+96)) = aN
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 9677, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(T)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4512, 4)))
	*I(p.Add(a, v(u(c))+64)) = V
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6208, 4)))
	*I(p.Add(a, v(u(c))+68)) = W
	X = i(*B(p.Add(a, v(u(l2))+1966)))
	if X != 0 {
		goto i
	}
	y = 1967
j:
	*I(p.Add(a, v(u(c))+80)) = l2 + y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = P
	*J(p.Add(a, v(u(c))+24)) = P
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 1))))
	if Y != 1 {
		goto k
	}
	Fn45112(m, l0, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
k:
	z = *I(p.Add(a, v(u(l0))+4))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	if 0 < ab {
		l = 1
		goto d
	}
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if ac != 1 {
		l = 0
		goto d
	}
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	l = base.B2i32(ad == 0)
d:
	A = z
	g = aa
l:
	if g == 0 {
		N = 0
		goto e
	}
	C = g + 8
	if l != 0 {
		goto m
	}
	D = Fn26320(m, 0, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+20)) = D
	if D == 0 {
		goto b
	}
	Fn45121(m, c+24, c+20)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
n:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 4)))
	if E == 0 {
		goto b
	}
	ai = m.T0[E].(func(*base.Module, i) i)(m, c+64)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	e = Fn9626(m, c+4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = 0
	F = Fn64572(m, al, 65536, n, n)
	a = m.M
	if F == n {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 1
o:
	am = *I(p.Add(a, u(e)))
	o = 0
	G = Fn64572(m, am, 2, o, o)
	a = m.M
	if G == o {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 10207
p:
	d = 31
q:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[34]))), 0, 1))))
	if H == 47 {
		goto f
	}
	if H == 92 {
		goto f
	}
	d = d + -1
	goto q
i:
	y = 2097
	goto j
g:
	if -1 < h {
		goto r
	}
	aM = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, aM)
	a = m.M
r:
	m.G0 = c + 112
	return N
a:
	aJ = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if -1 < aK {
		goto s
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	Fn9058(m, aL)
	a = m.M
s:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	return 0
e:
	aD = Fn45111(m, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(c))+36))
	h = *I(p.Add(a, v(u(c))+28))
	aG = base.B2i32(h < 0)
	if h < 0 {
		goto t
	}
	x = h
u:
	if x == 0 {
		goto g
	}
	aH = *I(p.Add(a, v(u(c))+32))
	if h < 0 {
		goto v
	}
	O = c + 32
w:
	Fn26329(m, 0, O, x)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto g
x:
	aB = Fn9629(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	N = 1
	goto e
b:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	A = L
	g = aA
	goto l
m:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if ag == 0 {
		goto b
	}
	goto n
f:
	q = 0
	if d == 26 {
		goto y
	}
	if d != 16 {
		f = q
		goto c
	}
y:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[35]))), 0, 1))))
	if an != 112 {
		f = q
		goto c
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[36]))), 0, 1))))
	if ao != 108 {
		f = q
		goto c
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[37]))), 0, 1))))
	if ap == 95 {
		goto z
	}
	K = 0
A:
	f = K
c:
	if f == 0 {
		goto h
	}
	aq = *I(p.Add(a, u(e)))
	r = 0
	s = Fn64572(m, aq, 512, r, r)
	a = m.M
	if s == r {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = f
	ar = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = ar
h:
	as = *I(p.Add(a, u(e)))
	t = 0
	w = Fn64572(m, as, 256, t, t)
	a = m.M
	if w == t {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 13
	*I(p.Add(a, u(w))) = 69516
B:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	*I(p.Add(a, u(c))) = au
	av = Fn45122(m, e, 479204, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto C
	}
	goto x
z:
	K = 305676
	goto A
C:
	ax = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ay = Fn9629(m, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto a
t:
	x = aF
	goto u
v:
	O = aH
	goto w
}
func Fn45150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, c, R, S, T, V, W, X, y, Y, Z, z, aa, ab, ac, ad i
	var l, A, g, C, D, ae, af, ag, ah, E, ai, aj, e, ak, al, n i
	var F, am, o, G, d, H, q, an, ao, ap, K, f, aq, r, s, ar i
	var as, t, w, at, au, av, aw, ax, ay, az, L, aA, aB, aC, N, aD i
	var aE, aF, h, aG, x, aH, O, aI, aJ, aK, aL, aM i
	var aN, P, aO, aP j
	_, _, _, _, _ = av, ay, aB, aD, aG
	Q = m.G0
	c = Q - 112
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 7980, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = R
	*I(p.Add(a, v(u(c))+72)) = l2 + 1516
	*I(p.Add(a, v(u(c))+76)) = l2 + 1710
	*I(p.Add(a, v(u(c))+88)) = l2 + 9146
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 7992, 4)))
	*I(p.Add(a, v(u(c))+84)) = S
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 9664, 8)))
	*J(p.Add(a, v(u(c))+96)) = aN
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 9677, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(T)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4512, 4)))
	*I(p.Add(a, v(u(c))+64)) = V
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6208, 4)))
	*I(p.Add(a, v(u(c))+68)) = W
	X = i(*B(p.Add(a, v(u(l2))+1966)))
	if X != 0 {
		goto i
	}
	y = 1967
j:
	*I(p.Add(a, v(u(c))+80)) = l2 + y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = P
	*J(p.Add(a, v(u(c))+24)) = P
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 1))))
	if Y != 1 {
		goto k
	}
	Fn45112(m, l0, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
k:
	z = *I(p.Add(a, v(u(l0))+4))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	if 0 < ab {
		l = 1
		goto d
	}
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if ac != 1 {
		l = 0
		goto d
	}
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	l = base.B2i32(ad == 0)
d:
	A = z
	g = aa
l:
	if g == 0 {
		N = 0
		goto e
	}
	C = g + 8
	if l != 0 {
		goto m
	}
	D = Fn26320(m, 0, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+20)) = D
	if D == 0 {
		goto b
	}
	Fn45121(m, c+24, c+20)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
n:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 4)))
	if E == 0 {
		goto b
	}
	ai = m.T0[E].(func(*base.Module, i, i) i)(m, c+64, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	e = Fn9626(m, c+4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = 0
	F = Fn64572(m, al, 65536, n, n)
	a = m.M
	if F == n {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 1
o:
	am = *I(p.Add(a, u(e)))
	o = 0
	G = Fn64572(m, am, 2, o, o)
	a = m.M
	if G == o {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 10207
p:
	d = 31
q:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[34]))), 0, 1))))
	if H == 47 {
		goto f
	}
	if H == 92 {
		goto f
	}
	d = d + -1
	goto q
i:
	y = 2097
	goto j
g:
	if -1 < h {
		goto r
	}
	aM = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, aM)
	a = m.M
r:
	m.G0 = c + 112
	return N
a:
	aJ = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if -1 < aK {
		goto s
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	Fn9058(m, aL)
	a = m.M
s:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	return 0
e:
	aD = Fn45111(m, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(c))+36))
	h = *I(p.Add(a, v(u(c))+28))
	aG = base.B2i32(h < 0)
	if h < 0 {
		goto t
	}
	x = h
u:
	if x == 0 {
		goto g
	}
	aH = *I(p.Add(a, v(u(c))+32))
	if h < 0 {
		goto v
	}
	O = c + 32
w:
	Fn26329(m, 0, O, x)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto g
x:
	aB = Fn9629(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	N = 1
	goto e
b:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	A = L
	g = aA
	goto l
m:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if ag == 0 {
		goto b
	}
	goto n
f:
	q = 0
	if d == 26 {
		goto y
	}
	if d != 16 {
		f = q
		goto c
	}
y:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[35]))), 0, 1))))
	if an != 112 {
		f = q
		goto c
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[36]))), 0, 1))))
	if ao != 108 {
		f = q
		goto c
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[37]))), 0, 1))))
	if ap == 95 {
		goto z
	}
	K = 0
A:
	f = K
c:
	if f == 0 {
		goto h
	}
	aq = *I(p.Add(a, u(e)))
	r = 0
	s = Fn64572(m, aq, 512, r, r)
	a = m.M
	if s == r {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = f
	ar = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = ar
h:
	as = *I(p.Add(a, u(e)))
	t = 0
	w = Fn64572(m, as, 256, t, t)
	a = m.M
	if w == t {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 12
	*I(p.Add(a, u(w))) = 248440
B:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	*I(p.Add(a, u(c))) = au
	av = Fn45122(m, e, 479847, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto C
	}
	goto x
z:
	K = 305676
	goto A
C:
	ax = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ay = Fn9629(m, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto a
t:
	x = aF
	goto u
v:
	O = aH
	goto w
}
func Fn45151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, c, R, S, T, V, W, X, y, Y, Z, z, aa, ab, ac, ad i
	var l, A, g, C, D, ae, af, ag, ah, E, ai, aj, e, ak, al, n i
	var F, am, o, G, d, H, q, an, ao, ap, K, f, aq, r, s, ar i
	var as, t, w, at, au, av, aw, ax, ay, az, L, aA, aB, aC, N, aD i
	var aE, aF, h, aG, x, aH, O, aI, aJ, aK, aL, aM i
	var aN, P, aO, aP j
	_, _, _, _, _ = av, ay, aB, aD, aG
	Q = m.G0
	c = Q - 112
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 7980, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = R
	*I(p.Add(a, v(u(c))+72)) = l2 + 1516
	*I(p.Add(a, v(u(c))+76)) = l2 + 1710
	*I(p.Add(a, v(u(c))+88)) = l2 + 9146
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 7992, 4)))
	*I(p.Add(a, v(u(c))+84)) = S
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 9664, 8)))
	*J(p.Add(a, v(u(c))+96)) = aN
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 9677, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(T)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4512, 4)))
	*I(p.Add(a, v(u(c))+64)) = V
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6208, 4)))
	*I(p.Add(a, v(u(c))+68)) = W
	X = i(*B(p.Add(a, v(u(l2))+1966)))
	if X != 0 {
		goto i
	}
	y = 1967
j:
	*I(p.Add(a, v(u(c))+80)) = l2 + y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = P
	*J(p.Add(a, v(u(c))+24)) = P
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 1))))
	if Y != 1 {
		goto k
	}
	Fn45112(m, l0, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
k:
	z = *I(p.Add(a, v(u(l0))+4))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	if 0 < ab {
		l = 1
		goto d
	}
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if ac != 1 {
		l = 0
		goto d
	}
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	l = base.B2i32(ad == 0)
d:
	A = z
	g = aa
l:
	if g == 0 {
		N = 0
		goto e
	}
	C = g + 8
	if l != 0 {
		goto m
	}
	D = Fn26320(m, 0, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+20)) = D
	if D == 0 {
		goto b
	}
	Fn45121(m, c+24, c+20)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
n:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 20, 4)))
	if E == 0 {
		goto b
	}
	ai = m.T0[E].(func(*base.Module, i, i) i)(m, c+64, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	e = Fn9626(m, c+4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = 0
	F = Fn64572(m, al, 65536, n, n)
	a = m.M
	if F == n {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 1
o:
	am = *I(p.Add(a, u(e)))
	o = 0
	G = Fn64572(m, am, 2, o, o)
	a = m.M
	if G == o {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 10207
p:
	d = 31
q:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[34]))), 0, 1))))
	if H == 47 {
		goto f
	}
	if H == 92 {
		goto f
	}
	d = d + -1
	goto q
i:
	y = 2097
	goto j
g:
	if -1 < h {
		goto r
	}
	aM = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, aM)
	a = m.M
r:
	m.G0 = c + 112
	return N
a:
	aJ = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if -1 < aK {
		goto s
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	Fn9058(m, aL)
	a = m.M
s:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	return 0
e:
	aD = Fn45111(m, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(c))+36))
	h = *I(p.Add(a, v(u(c))+28))
	aG = base.B2i32(h < 0)
	if h < 0 {
		goto t
	}
	x = h
u:
	if x == 0 {
		goto g
	}
	aH = *I(p.Add(a, v(u(c))+32))
	if h < 0 {
		goto v
	}
	O = c + 32
w:
	Fn26329(m, 0, O, x)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto g
x:
	aB = Fn9629(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	N = 1
	goto e
b:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	A = L
	g = aA
	goto l
m:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if ag == 0 {
		goto b
	}
	goto n
f:
	q = 0
	if d == 26 {
		goto y
	}
	if d != 16 {
		f = q
		goto c
	}
y:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[35]))), 0, 1))))
	if an != 112 {
		f = q
		goto c
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[36]))), 0, 1))))
	if ao != 108 {
		f = q
		goto c
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[37]))), 0, 1))))
	if ap == 95 {
		goto z
	}
	K = 0
A:
	f = K
c:
	if f == 0 {
		goto h
	}
	aq = *I(p.Add(a, u(e)))
	r = 0
	s = Fn64572(m, aq, 512, r, r)
	a = m.M
	if s == r {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = f
	ar = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = ar
h:
	as = *I(p.Add(a, u(e)))
	t = 0
	w = Fn64572(m, as, 256, t, t)
	a = m.M
	if w == t {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 23
	*I(p.Add(a, u(w))) = 86201
B:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	*I(p.Add(a, u(c))) = au
	av = Fn45122(m, e, 479578, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto C
	}
	goto x
z:
	K = 305676
	goto A
C:
	ax = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ay = Fn9629(m, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto a
t:
	x = aF
	goto u
v:
	O = aH
	goto w
}
func Fn45152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var Q, c, R, S, T, V, W, X, y, Y, Z, z, aa, ab, ac, ad i
	var l, A, g, C, D, ae, af, ag, ah, E, ai, aj, e, ak, al, n i
	var F, am, o, G, d, H, q, an, ao, ap, K, f, aq, r, s, ar i
	var as, t, w, at, au, av, aw, ax, ay, az, L, aA, aB, aC, N, aD i
	var aE, aF, h, aG, x, aH, O, aI, aJ, aK, aL, aM i
	var aN, P, aO, aP j
	_, _, _, _, _ = av, ay, aB, aD, aG
	Q = m.G0
	c = Q - 112
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 7980, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = R
	*I(p.Add(a, v(u(c))+72)) = l2 + 1516
	*I(p.Add(a, v(u(c))+76)) = l2 + 1710
	*I(p.Add(a, v(u(c))+88)) = l2 + 9146
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 7992, 4)))
	*I(p.Add(a, v(u(c))+84)) = S
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 9664, 8)))
	*J(p.Add(a, v(u(c))+96)) = aN
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 9677, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(T)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4512, 4)))
	*I(p.Add(a, v(u(c))+64)) = V
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6208, 4)))
	*I(p.Add(a, v(u(c))+68)) = W
	X = i(*B(p.Add(a, v(u(l2))+1966)))
	if X != 0 {
		goto i
	}
	y = 1967
j:
	*I(p.Add(a, v(u(c))+80)) = l2 + y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = P
	*J(p.Add(a, v(u(c))+24)) = P
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 1))))
	if Y != 1 {
		goto k
	}
	Fn45112(m, l0, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
k:
	z = *I(p.Add(a, v(u(l0))+4))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	if 0 < ab {
		l = 1
		goto d
	}
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if ac != 1 {
		l = 0
		goto d
	}
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	l = base.B2i32(ad == 0)
d:
	A = z
	g = aa
l:
	if g == 0 {
		N = 0
		goto e
	}
	C = g + 8
	if l != 0 {
		goto m
	}
	D = Fn26320(m, 0, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+20)) = D
	if D == 0 {
		goto b
	}
	Fn45121(m, c+24, c+20)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
n:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 24, 4)))
	if E == 0 {
		goto b
	}
	ai = m.T0[E].(func(*base.Module, i, i, i, i, i) i)(m, c+64, l3, l4, l5, l6)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	e = Fn9626(m, c+4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = 0
	F = Fn64572(m, al, 65536, n, n)
	a = m.M
	if F == n {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 1
o:
	am = *I(p.Add(a, u(e)))
	o = 0
	G = Fn64572(m, am, 2, o, o)
	a = m.M
	if G == o {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 10207
p:
	d = 31
q:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[34]))), 0, 1))))
	if H == 47 {
		goto f
	}
	if H == 92 {
		goto f
	}
	d = d + -1
	goto q
i:
	y = 2097
	goto j
g:
	if -1 < h {
		goto r
	}
	aM = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, aM)
	a = m.M
r:
	m.G0 = c + 112
	return N
a:
	aJ = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if -1 < aK {
		goto s
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	Fn9058(m, aL)
	a = m.M
s:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	return 0
e:
	aD = Fn45111(m, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(c))+36))
	h = *I(p.Add(a, v(u(c))+28))
	aG = base.B2i32(h < 0)
	if h < 0 {
		goto t
	}
	x = h
u:
	if x == 0 {
		goto g
	}
	aH = *I(p.Add(a, v(u(c))+32))
	if h < 0 {
		goto v
	}
	O = c + 32
w:
	Fn26329(m, 0, O, x)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto g
x:
	aB = Fn9629(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	N = 1
	goto e
b:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	A = L
	g = aA
	goto l
m:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if ag == 0 {
		goto b
	}
	goto n
f:
	q = 0
	if d == 26 {
		goto y
	}
	if d != 16 {
		f = q
		goto c
	}
y:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[35]))), 0, 1))))
	if an != 112 {
		f = q
		goto c
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[36]))), 0, 1))))
	if ao != 108 {
		f = q
		goto c
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[37]))), 0, 1))))
	if ap == 95 {
		goto z
	}
	K = 0
A:
	f = K
c:
	if f == 0 {
		goto h
	}
	aq = *I(p.Add(a, u(e)))
	r = 0
	s = Fn64572(m, aq, 512, r, r)
	a = m.M
	if s == r {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = f
	ar = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = ar
h:
	as = *I(p.Add(a, u(e)))
	t = 0
	w = Fn64572(m, as, 256, t, t)
	a = m.M
	if w == t {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 16
	*I(p.Add(a, u(w))) = 78253
B:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	*I(p.Add(a, u(c))) = au
	av = Fn45122(m, e, 479524, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto C
	}
	goto x
z:
	K = 305676
	goto A
C:
	ax = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ay = Fn9629(m, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto a
t:
	x = aF
	goto u
v:
	O = aH
	goto w
}
func Fn45153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var Q, c, R, S, T, V, W, X, y, Y, Z, z, aa, ab, ac, ad i
	var l, A, g, C, D, ae, af, ag, ah, E, ai, aj, e, ak, al, n i
	var F, am, o, G, d, H, q, an, ao, ap, K, f, aq, r, s, ar i
	var as, t, w, at, au, av, aw, ax, ay, az, L, aA, aB, aC, N, aD i
	var aE, aF, h, aG, x, aH, O, aI, aJ, aK, aL, aM i
	var aN, P, aO, aP j
	_, _, _, _, _ = av, ay, aB, aD, aG
	Q = m.G0
	c = Q - 112
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 7980, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = R
	*I(p.Add(a, v(u(c))+72)) = l2 + 1516
	*I(p.Add(a, v(u(c))+76)) = l2 + 1710
	*I(p.Add(a, v(u(c))+88)) = l2 + 9146
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 7992, 4)))
	*I(p.Add(a, v(u(c))+84)) = S
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 9664, 8)))
	*J(p.Add(a, v(u(c))+96)) = aN
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 9677, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(T)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4512, 4)))
	*I(p.Add(a, v(u(c))+64)) = V
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6208, 4)))
	*I(p.Add(a, v(u(c))+68)) = W
	X = i(*B(p.Add(a, v(u(l2))+1966)))
	if X != 0 {
		goto i
	}
	y = 1967
j:
	*I(p.Add(a, v(u(c))+80)) = l2 + y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = P
	*J(p.Add(a, v(u(c))+24)) = P
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 1))))
	if Y != 1 {
		goto k
	}
	Fn45112(m, l0, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
k:
	z = *I(p.Add(a, v(u(l0))+4))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	if 0 < ab {
		l = 1
		goto d
	}
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if ac != 1 {
		l = 0
		goto d
	}
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	l = base.B2i32(ad == 0)
d:
	A = z
	g = aa
l:
	if g == 0 {
		N = 0
		goto e
	}
	C = g + 8
	if l != 0 {
		goto m
	}
	D = Fn26320(m, 0, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+20)) = D
	if D == 0 {
		goto b
	}
	Fn45121(m, c+24, c+20)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
n:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 28, 4)))
	if E == 0 {
		goto b
	}
	ai = m.T0[E].(func(*base.Module, i, i, i, i) i)(m, c+64, l3, l4, l5)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	e = Fn9626(m, c+4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = 0
	F = Fn64572(m, al, 65536, n, n)
	a = m.M
	if F == n {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 1
o:
	am = *I(p.Add(a, u(e)))
	o = 0
	G = Fn64572(m, am, 2, o, o)
	a = m.M
	if G == o {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 10207
p:
	d = 31
q:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[34]))), 0, 1))))
	if H == 47 {
		goto f
	}
	if H == 92 {
		goto f
	}
	d = d + -1
	goto q
i:
	y = 2097
	goto j
g:
	if -1 < h {
		goto r
	}
	aM = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, aM)
	a = m.M
r:
	m.G0 = c + 112
	return N
a:
	aJ = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if -1 < aK {
		goto s
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	Fn9058(m, aL)
	a = m.M
s:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	return 0
e:
	aD = Fn45111(m, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(c))+36))
	h = *I(p.Add(a, v(u(c))+28))
	aG = base.B2i32(h < 0)
	if h < 0 {
		goto t
	}
	x = h
u:
	if x == 0 {
		goto g
	}
	aH = *I(p.Add(a, v(u(c))+32))
	if h < 0 {
		goto v
	}
	O = c + 32
w:
	Fn26329(m, 0, O, x)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto g
x:
	aB = Fn9629(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	N = 1
	goto e
b:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	A = L
	g = aA
	goto l
m:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if ag == 0 {
		goto b
	}
	goto n
f:
	q = 0
	if d == 26 {
		goto y
	}
	if d != 16 {
		f = q
		goto c
	}
y:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[35]))), 0, 1))))
	if an != 112 {
		f = q
		goto c
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[36]))), 0, 1))))
	if ao != 108 {
		f = q
		goto c
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[37]))), 0, 1))))
	if ap == 95 {
		goto z
	}
	K = 0
A:
	f = K
c:
	if f == 0 {
		goto h
	}
	aq = *I(p.Add(a, u(e)))
	r = 0
	s = Fn64572(m, aq, 512, r, r)
	a = m.M
	if s == r {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = f
	ar = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = ar
h:
	as = *I(p.Add(a, u(e)))
	t = 0
	w = Fn64572(m, as, 256, t, t)
	a = m.M
	if w == t {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 17
	*I(p.Add(a, u(w))) = 78138
B:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	*I(p.Add(a, u(c))) = au
	av = Fn45122(m, e, 479360, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto C
	}
	goto x
z:
	K = 305676
	goto A
C:
	ax = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ay = Fn9629(m, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto a
t:
	x = aF
	goto u
v:
	O = aH
	goto w
}
func Fn45154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, c, R, S, T, V, W, X, y, Y, Z, z, aa, ab, ac, ad i
	var l, A, g, C, D, ae, af, ag, ah, E, ai, aj, e, ak, al, n i
	var F, am, o, G, d, H, q, an, ao, ap, K, f, aq, r, s, ar i
	var as, t, w, at, au, av, aw, ax, ay, az, L, aA, aB, aC, N, aD i
	var aE, aF, h, aG, x, aH, O, aI, aJ, aK, aL, aM i
	var aN, P, aO, aP j
	_, _, _, _, _ = av, ay, aB, aD, aG
	Q = m.G0
	c = Q - 112
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 7980, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = R
	*I(p.Add(a, v(u(c))+72)) = l2 + 1516
	*I(p.Add(a, v(u(c))+76)) = l2 + 1710
	*I(p.Add(a, v(u(c))+88)) = l2 + 9146
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 7992, 4)))
	*I(p.Add(a, v(u(c))+84)) = S
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 9664, 8)))
	*J(p.Add(a, v(u(c))+96)) = aN
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 9677, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(T)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4512, 4)))
	*I(p.Add(a, v(u(c))+64)) = V
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6208, 4)))
	*I(p.Add(a, v(u(c))+68)) = W
	X = i(*B(p.Add(a, v(u(l2))+1966)))
	if X != 0 {
		goto i
	}
	y = 1967
j:
	*I(p.Add(a, v(u(c))+80)) = l2 + y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = P
	*J(p.Add(a, v(u(c))+24)) = P
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 1))))
	if Y != 1 {
		goto k
	}
	Fn45112(m, l0, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
k:
	z = *I(p.Add(a, v(u(l0))+4))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	if 0 < ab {
		l = 1
		goto d
	}
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if ac != 1 {
		l = 0
		goto d
	}
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	l = base.B2i32(ad == 0)
d:
	A = z
	g = aa
l:
	if g == 0 {
		N = 0
		goto e
	}
	C = g + 8
	if l != 0 {
		goto m
	}
	D = Fn26320(m, 0, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+20)) = D
	if D == 0 {
		goto b
	}
	Fn45121(m, c+24, c+20)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
n:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 32, 4)))
	if E == 0 {
		goto b
	}
	ai = m.T0[E].(func(*base.Module, i) i)(m, c+64)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	e = Fn9626(m, c+4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = 0
	F = Fn64572(m, al, 65536, n, n)
	a = m.M
	if F == n {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 1
o:
	am = *I(p.Add(a, u(e)))
	o = 0
	G = Fn64572(m, am, 2, o, o)
	a = m.M
	if G == o {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 10207
p:
	d = 31
q:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[34]))), 0, 1))))
	if H == 47 {
		goto f
	}
	if H == 92 {
		goto f
	}
	d = d + -1
	goto q
i:
	y = 2097
	goto j
g:
	if -1 < h {
		goto r
	}
	aM = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, aM)
	a = m.M
r:
	m.G0 = c + 112
	return N
a:
	aJ = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if -1 < aK {
		goto s
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	Fn9058(m, aL)
	a = m.M
s:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	return 0
e:
	aD = Fn45111(m, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(c))+36))
	h = *I(p.Add(a, v(u(c))+28))
	aG = base.B2i32(h < 0)
	if h < 0 {
		goto t
	}
	x = h
u:
	if x == 0 {
		goto g
	}
	aH = *I(p.Add(a, v(u(c))+32))
	if h < 0 {
		goto v
	}
	O = c + 32
w:
	Fn26329(m, 0, O, x)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto g
x:
	aB = Fn9629(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	N = 1
	goto e
b:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	A = L
	g = aA
	goto l
m:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if ag == 0 {
		goto b
	}
	goto n
f:
	q = 0
	if d == 26 {
		goto y
	}
	if d != 16 {
		f = q
		goto c
	}
y:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[35]))), 0, 1))))
	if an != 112 {
		f = q
		goto c
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[36]))), 0, 1))))
	if ao != 108 {
		f = q
		goto c
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[37]))), 0, 1))))
	if ap == 95 {
		goto z
	}
	K = 0
A:
	f = K
c:
	if f == 0 {
		goto h
	}
	aq = *I(p.Add(a, u(e)))
	r = 0
	s = Fn64572(m, aq, 512, r, r)
	a = m.M
	if s == r {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = f
	ar = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = ar
h:
	as = *I(p.Add(a, u(e)))
	t = 0
	w = Fn64572(m, as, 256, t, t)
	a = m.M
	if w == t {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 17
	*I(p.Add(a, u(w))) = 369130
B:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	*I(p.Add(a, u(c))) = au
	av = Fn45122(m, e, 480372, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto C
	}
	goto x
z:
	K = 305676
	goto A
C:
	ax = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ay = Fn9629(m, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto a
t:
	x = aF
	goto u
v:
	O = aH
	goto w
}
func Fn45715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, c, t, w, ab, ac, x, l, n, y, ad, ae, af, d, z, A i
	var ag, ah, e, C, D, ai, aj, E, ak, F, G, H, o, q, al, K i
	var L, am, N, O, P, an, f, Q, ao, ap, aq, ar, R, S, as, at i
	var au, r, T, av, U, g, V, W, aw, ax, X, Y, ay, az, aA, aB i
	var aC, h, Z, aa, aD, aE, aF, aG i
	var aH, aI, aJ, aK j
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if s == 0 {
		goto a
	}
	c = 0
d:
	t = l0 + 6368 + c
	if c == 511 {
		goto e
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(w)
	if w != 0 {
		c = c + 1
		goto d
	}
f:
	ac = *I(p.Add(a, u(l2)))
	Fn9058(m, ac)
	a = m.M
	x = 0
	*I(p.Add(a, u(l2))) = x
	l = x
g:
	n = l0 + l
	if l == 511 {
		goto h
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[38]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[39]))), 0, 1))) = b(y)
	if y != 0 {
		l = l + 1
		goto g
	}
a:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 4)))
	if ae == 0 {
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	d = 0
i:
	z = l0 + 15000 + d
	if d == 511 {
		goto j
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(af+d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(A)
	if A != 0 {
		d = d + 1
		goto i
	}
k:
	aH = *J(p.Add(a, v(u(l2))+80))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 15512, 8))) = aH
	ah = *I(p.Add(a, v(u(l2))+72))
	e = 0
l:
	C = l0 + 15520 + e
	if e == 511 {
		goto m
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(D)
	if D != 0 {
		e = e + 1
		goto l
	}
n:
	aI = *J(p.Add(a, v(u(l2))+64))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16032, 8))) = aI
	aj = *I(p.Add(a, v(u(l2))+72))
	Fn9058(m, aj)
	a = m.M
	E = 0
	*I(p.Add(a, v(u(l2))+72)) = E
	ak = *I(p.Add(a, v(u(l2))+88))
	Fn9058(m, ak)
	a = m.M
	*I(p.Add(a, v(u(l2))+88)) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16040, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16056, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16068, 4)))
	if u(H) < u(G) {
		goto o
	}
	o = G
	q = F
p:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = al
	K = 4
	L = o + K
	if u(L) <= u(H) {
		o = L
		q = q + K
		goto p
	}
o:
	am = *I(p.Add(a, v(u(l0))+v(k[40])))
	N = i(u(am+31)>>3) & 536870908
	if N == 0 {
		goto q
	}
	base.MemoryFill(m, F, i(0), N)
q:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	P = *I(p.Add(a, v(u(l0))+v(k[41])))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12936, 4)))
	if u(an) <= u(O) {
		goto b
	}
	f = O
	Q = P
r:
	ao = *I(p.Add(a, v(u(l0))+v(k[42])))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao+i(u(f)>>3))), 0, 1))))
	if i(u(ap)>>(uint(f&7)%32))&1 == 0 {
		r = Q
		goto s
	}
	aq = *I(p.Add(a, v(u(l0))+v(k[43])))
	ar = *I(p.Add(a, v(u(l2))+96))
	R = f - ar
	S = aq + i(u(R)>>3)
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	at = i(j(as) | j(i(1)<<(uint(R&7)%32)))
	*B(p.Add(a, u(S))) = b(at)
	au = *I(p.Add(a, v(u(l0))+v(k[41])))
	r = au
s:
	T = f + 1
	av = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12936, 4)))
	if u(T) < u(av) {
		f = T
		Q = r
		goto r
	}
b:
	U = *I(p.Add(a, v(u(l2))+16))
	if U == 0 {
		goto c
	}
	g = 0
t:
	V = l0 + 5284 + g
	if g == 511 {
		goto u
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(U+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(W)
	if W != 0 {
		g = g + 1
		goto t
	}
c:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16040, 4)))
	X = *I(p.Add(a, v(u(l2))+56))
	Y = ax + i(u(X)>>3)
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	az = i(j(ay) | j(i(1)<<(uint(X&7)%32)))
	*B(p.Add(a, u(Y))) = b(az)
	aA = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16072, 4))) = aA
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	*J(p.Add(a, v(u(l0))+v(k[44]))) = aJ
	aB = *I(p.Add(a, v(u(l1))+40))
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 32, 8)))
	*J(p.Add(a, v(u(l0))+v(k[45]))) = aK
	aC = *I(p.Add(a, v(u(l0))+v(k[41])))
	h = 6368
v:
	Z = l0 + h
	if h == 6879 {
		goto w
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC+h)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(aa)
	if aa != 0 {
		h = h + 1
		goto v
	}
x:
	aE = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16105, 1))) = b(aE)
	aF = Fn45709(m, l0, l3)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto y
	}
	return aF
e:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(ab)
	goto f
h:
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[39]))), 0, 1))) = b(ad)
	goto a
j:
	ag = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(ag)
	goto k
m:
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(ai)
	goto n
u:
	aw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(aw)
	goto c
w:
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(aD)
	goto x
y:
	return 0
}
func Fn45889(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, c, d, A, n, C, D, E, F, G, H, K, L, N, O i
	var P, Q, R, S, T, W, e, X, o, q, Y, Z, aa, ab, ac, ad i
	var ae, r, af, ag, ah, ai, g, aj, s, ak, al, am, an, h, ao, ap i
	var aq, t, ar, as, at, au, av, aw, ax, w, ay, az, aA, aB, aC, aD i
	var aE, aF, l i
	var x, aG, y, aH, f, aI, aJ, aK, aL j
	_, _, _, _, _, _, _, _, _ = D, F, R, aa, ad, ao, av, aC, aE
	z = m.G0
	b = z - 64
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = d
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if A&15 != 0 {
		goto h
	}
	n = 0
	C = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if C == n {
		goto i
	}
h:
	D = Fn9547(m, d, 0)
	a = m.M
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 4)))
	F = Fn9550(m, d)
	a = m.M
	if E == 0 {
		goto j
	}
	l = 0
d:
	m.G0 = b + 64
	return l
j:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	K = m.T0[H].(func(*base.Module, i, i) i)(m, l1, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		l = 1
		goto d
	}
	*I(p.Add(a, v(u(b))+56)) = 11019372
	*I(p.Add(a, v(u(b))+52)) = 19045
	*I(p.Add(a, v(u(b))+44)) = l1
	*I(p.Add(a, v(u(b))+40)) = 10831568
	*I(p.Add(a, v(u(b))+48)) = b + 60
	N = base.AtomicLoad32_8u(m, i(0), i(18385236))
	if N&1 != 0 {
		goto e
	}
	O = Fn8947(m, 18385236)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto e
	}
	Q = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18385232, 4))) = 11019628
	*I(p.Add(a, k[46])) = 19046
	*I(p.Add(a, k[47])) = 11019500
	*I(p.Add(a, k[48])) = 19047
	R = Fn9255(m, 19048, Q, 1024)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn8949(m, 18385236)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = 0
k:
	if e == 32 {
		goto l
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 18385204, 8)))
	*J(p.Add(a, v(u(b))+24)) = x
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 18385212, 4)))
	*I(p.Add(a, v(u(b))+32)) = X
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 18385216, 4)))
	*I(p.Add(a, v(u(b))+36)) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if q == 0 {
		goto m
	}
	Y = m.T0[q].(func(*base.Module, i) i)(m, base.I32_wrap_i64(x))
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+24)) = Y
m:
	*I(p.Add(a, v(u(b))+20)) = 11019756
	*I(p.Add(a, v(u(b))+16)) = 19049
	*I(p.Add(a, v(u(b))+8)) = c
	*I(p.Add(a, v(u(b))+4)) = 10831568
	aa = Fn45173(m, c+144, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	ad = 0
	aG = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, ac, i(0), 8)))))
	y = 9223372036854775807
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4)))
	aH = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, ae, i(0), 8)))))
	f = aG & y
n:
	r = 1
	if f == aH&y {
		h = r
		goto f
	}
	af = *I(p.Add(a, v(u(c))+96))
	ag = *I(p.Add(a, v(u(c))+76))
	aI = j(*U(p.Add(a, v(u(c))+52)))
	aJ = base.I64_rem_u_s(f, aI)
	ah = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, af+ag*base.I32_wrap_i64(aJ), i(0), 4)))))
	ai = *I(p.Add(a, v(u(c))+36))
	g = ai + ah*56
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if aj == W {
		h = r
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if s == 0 {
		goto o
	}
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4)))))
	if ak == 2 {
		goto g
	}
o:
	al = *I(p.Add(a, v(u(b))+32))
	am = m.T0[al].(func(*base.Module, i, i, i) i)(m, b+24, g, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	if am == 0 {
		goto g
	}
	h = 0
f:
	ao = Fn28279(m, b+4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	aq = *I(p.Add(a, v(u(b))+36))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	if t == 0 {
		goto p
	}
	ar = *I(p.Add(a, v(u(b))+24))
	m.T0[t].(func(*base.Module, i))(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto q
	}
p:
	if h != 0 {
		e = e + 16
		goto k
	}
l:
	aE = Fn28279(m, b+40)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		l = base.B2i32(e != 32)
		goto d
	}
a:
	return 0
b:
	aB = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aC = Fn28279(m, b+40)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto a
c:
	au = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	av = Fn28279(m, b+4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	if w == 0 {
		goto r
	}
	ay = *I(p.Add(a, v(u(b))+24))
	m.T0[w].(func(*base.Module, i))(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto s
	}
r:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto b
g:
	f = f + 1
	goto n
q:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn46838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, b, P, e, Q, x, R, T, U, y, V, W, X, Y, Z, z i
	var aa, ab, ac, A, ad, ae, B, af, o, C, l, D, ag, E, f, F i
	var ah, q, ai, G, aj, ak, al, am, an, ao, ap, aq, ar, as, g, at i
	var h, au, c, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH i
	var aI, aJ, aK, aL, aM, H, K, n, aN, aO, L, aP, aQ, aR, aS, aT i
	var aU, aV, aW, aX, r, s, N, aY, aZ, a0, a1, a2, t, w, a3, a4 i
	var d, a5, a6, a7, a8, a9, ba, bb, bc i
	var bd, be, bf, bg, bh, bi, bj j
	_, _, _, _ = an, ap, a3, bb
	O = m.G0
	b = O - 96
	m.G0 = b
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	e = Fn46828(m, b+48, P, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	x = Fn48580(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+-60)), 0, 4)))
	y = x + U
	V = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	X = m.T0[W].(func(*base.Module, i) i)(m, y)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn47144(m, e, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	z = Fn48580(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+-60)), 0, 4)))
	A = z + ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	B = m.T0[ae].(func(*base.Module, i) i)(m, A)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	o = e + 16
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 4, 4)))
	if C == 0 {
		goto e
	}
	l = C
	D = o
j:
	ag = Fn25398(m, l+16, B)
	a = m.M
	E = base.I32_extend8_s(ag)
	if E < 0 {
		goto k
	}
	f = l
l:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(u(E)>>29)&4)), 0, 4)))
	if F != 0 {
		l = F
		D = f
		goto j
	}
	if f == o {
		goto e
	}
	ah = Fn25398(m, B, f+16)
	a = m.M
	if -1 < base.I32_extend8_s(ah) {
		q = f
		goto m
	}
e:
	q = o
m:
	if q != e+16 {
		goto n
	}
	G = 0
o:
	aj = Fn47146(m, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		t = 1
		w = l1
		goto d
	}
	al = 0
	am = i(*S(p.Add(a, base.MemoryEA(m, 0, 18385295, 1))))
	if am < al {
		goto p
	}
	an = 0
	ao = *I(p.Add(a, k[49]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = ao
	bd = *J(p.Add(a, k[50]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = bd
q:
	g = Fn11138(m, b+20, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto f
	}
	h = Fn11138(m, b+8, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto g
	}
	c = Fn48584(m, b+32, g, h)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto r
	}
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aF {
		goto s
	}
	aG = *I(p.Add(a, u(h)))
	Fn9058(m, aG)
	a = m.M
s:
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aH {
		goto t
	}
	aI = *I(p.Add(a, u(g)))
	Fn9058(m, aI)
	a = m.M
t:
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < aJ {
		goto u
	}
	aK = *I(p.Add(a, v(u(b))+32))
	Fn9058(m, aK)
	a = m.M
u:
	*I(p.Add(a, v(u(b))+20)) = 0
	aL = Fn48002(m, G, c, b+20)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		d = c
		goto c
	}
	H = *I(p.Add(a, v(u(b))+20))
	if aL != 0 {
		r = 1
		s = H
		goto h
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = K
	n = K
v:
	if n == 0 {
		goto i
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 48, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 52, 4)))
	bh = m.T0[aQ].(func(*base.Module, i) j)(m, L)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		d = c
		goto c
	}
	*J(p.Add(a, v(u(b))+32)) = bh
	Fn22829(m, l3, b+32)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		d = c
		goto c
	}
	aT = *I(p.Add(a, v(u(b))+20))
	aU = Fn47997(m, aT, b+8)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		d = c
		goto c
	}
	if aU != 0 {
		goto i
	}
	aW = *I(p.Add(a, v(u(b))+8))
	n = aW
	goto v
b:
	return 0
a:
	ba = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bb = Fn46829(m, e)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	goto b
k:
	f = D
	goto l
n:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	G = ai
	goto o
c:
	a5 = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn46049(m, b+20, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if d == 0 {
		goto w
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 12, 4)))
	m.T0[a8].(func(*base.Module, i))(m, d)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
w:
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto a
d:
	a3 = Fn46829(m, e)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		d = w
		goto c
	}
	m.G0 = b + 96
	return t
p:
	ap = 0
	aq = *I(p.Add(a, k[50]))
	ar = *I(p.Add(a, k[51]))
	Fn16351(m, b+32, aq, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto q
f:
	aC = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < aD {
		goto x
	}
	aE = *I(p.Add(a, v(u(b))+32))
	Fn9058(m, aE)
	a = m.M
x:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto a
g:
	az = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aA {
		goto y
	}
	aB = *I(p.Add(a, u(g)))
	Fn9058(m, aB)
	a = m.M
y:
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto f
r:
	aw = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ax {
		goto z
	}
	ay = *I(p.Add(a, u(h)))
	Fn9058(m, ay)
	a = m.M
z:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto g
h:
	N = 0
	*I(p.Add(a, v(u(b))+20)) = N
	if s == N {
		goto A
	}
	aY = Fn47998(m, s)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		d = c
		goto c
	}
	Fn9018(m, aY, 12)
	a = m.M
A:
	if c == 0 {
		t = r
		w = c
		goto d
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 12, 4)))
	m.T0[a1].(func(*base.Module, i))(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	t = r
	w = c
	goto d
i:
	aX = *I(p.Add(a, v(u(b))+20))
	r = base.B2i32(n != 0)
	s = aX
	goto h
	goto b
}
func Fn50582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, c, s, E, F, G, H, K, L, e, o, N, O, P, Q, R i
	var T, V, W, k, t, X, Y, Z, aa, ab, ac, f, q, ad, ae, af i
	var ag, ah, ai, aj, ak, l, w, al, am, an, ao, ap, aq, g, r, ar i
	var as, at, au, av, aw, ax, ay, n, x, az, aA, aB, aC, aD, aE, aF i
	var aG, aH, aI, aJ, aK, aL, aM, aN, y, z, aO, aP, aQ, aR, aS, aT i
	var aU, aV, aW, aX, aY, aZ, a0, A, a1, a2, a3, a4, a5, a6, a7, a8 i
	var a9, h, ba, bb, d i
	var bc, bd, be, bf, bg, C, bh, bi, bj j
	_, _ = aJ, aY
	D = m.G0
	c = D - 32
	m.G0 = c
	s = 1
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	E = Fn47984(m, l1, 0, bc)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		d = s
		goto b
	}
	G = Fn47988(m, l1, 2, l0+16, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		d = s
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 48, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if o == 0 {
		goto j
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	P = N & (O ^ -1)
	*B(p.Add(a, u(o))) = b(P)
	Q = *I(p.Add(a, u(l1)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 48, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	k = T
e:
	t = 1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 32, 4)))
	Z = m.T0[Y].(func(*base.Module, i, j, i) i)(m, k, 1, t)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		d = t
		goto b
	}
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	ab = *I(p.Add(a, u(l1)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 48, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if q == 0 {
		goto k
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	af = ad & (ae ^ -1)
	*B(p.Add(a, u(q))) = b(af)
	ag = *I(p.Add(a, u(l1)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 48, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 4)))
	l = ai
f:
	w = 1
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 32, 4)))
	an = m.T0[am].(func(*base.Module, i, j, i) i)(m, l, bd, w)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		d = w
		goto b
	}
	be = *J(p.Add(a, v(u(l0))+40))
	ap = *I(p.Add(a, u(l1)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 48, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if r == 0 {
		goto l
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 106, 1))))
	at = ar & (as ^ -1)
	*B(p.Add(a, u(r))) = b(at)
	au = *I(p.Add(a, u(l1)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 48, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 16, 4)))
	n = aw
g:
	x = 1
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 32, 4)))
	aB = m.T0[aA].(func(*base.Module, i, j, i) i)(m, n, be, x)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		d = x
		goto b
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 1))))
	if aD != 1 {
		goto m
	}
	aE = i(*S(p.Add(a, v(u(l0))+67)))
	if aE < 0 {
		goto n
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = aF
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = bf
h:
	aL = i(*B(p.Add(a, v(u(l0))+68)))
	aM = Fn47988(m, l1, 5, c+16, (aL^-1)&1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	if aM != 0 {
		h = 1
		goto d
	}
	y = 1
	bg = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 1))))
	if z != 0 {
		goto o
	}
	C = 0
p:
	aO = Fn47985(m, l1, 6, C, z^1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	if aO != 0 {
		h = y
		goto d
	}
	aQ = Fn47988(m, l1, 7, l0+80, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	if aQ != 0 {
		h = y
		goto d
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if aS != 1 {
		goto q
	}
	aT = i(*S(p.Add(a, v(u(l0))+107)))
	if aT < 0 {
		goto r
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = aU
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(l0+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = bh
i:
	a0 = i(*B(p.Add(a, v(u(l0))+108)))
	A = Fn47988(m, l1, 8, c, (a0^-1)&1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto s
	}
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < a8 {
		h = A
		goto d
	}
	a9 = *I(p.Add(a, u(c)))
	Fn9058(m, a9)
	a = m.M
	h = A
d:
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < ba {
		d = h
		goto b
	}
	bb = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, bb)
	a = m.M
	d = h
b:
	m.G0 = c + 32
	return d
a:
	return 0
j:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if V != 1 {
		k = e
		goto e
	}
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))) = b(W)
	k = e
	goto e
k:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if aj != 1 {
		l = f
		goto f
	}
	ak = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 17, 1))) = b(ak)
	l = f
	goto f
l:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if ax != 1 {
		n = g
		goto g
	}
	ay = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 17, 1))) = b(ay)
	n = g
	goto g
m:
	aJ = Fn11138(m, c+16, 9359917)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto h
n:
	aG = *I(p.Add(a, v(u(l0))+56))
	aH = *I(p.Add(a, v(u(l0))+60))
	Fn16351(m, c+16, aG, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto h
c:
	a5 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < a6 {
		goto t
	}
	a7 = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, a7)
	a = m.M
t:
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	goto a
o:
	C = bg
	goto p
q:
	aY = Fn11138(m, c, 9359917)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	goto i
r:
	aV = *I(p.Add(a, v(u(l0))+96))
	aW = *I(p.Add(a, v(u(l0))+100))
	Fn16351(m, c, aV, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	goto i
s:
	a2 = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < a3 {
		goto u
	}
	a4 = *I(p.Add(a, u(c)))
	Fn9058(m, a4)
	a = m.M
u:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto c
}
func Fn51277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, N, ay, az, aA, O, aB, aC, P, aD, A, Q, t, R, aE, S i
	var d, T, aF, B, e, aG, U, aH, aI, aJ, f, aK, g, aL, aM, V i
	var aN, aO, aP, W, aQ, aR, X, aS, C, Y, w, Z, aT, aa, h, ab i
	var aU, D, aV, ac, aW, aX, aY, k, aZ, a0, a1, ad, a2, a3, a4, ae i
	var a5, E, af, x, ag, a6, ah, l, ai, a7, F, a8, aj, a9, ba, bb i
	var n, bc, bd, be, ak, bf, bg, bh, al, bi, G, am, y, an, bj, ao i
	var o, ap, bk, H, bl, aq, bm, bn, bo, q, bp, bq, br, ar, bs, bt i
	var bu, as, bv, K, at, z, au, bw, av, r, aw, bx, L, by, ax, bz i
	var bA, bB, s, bC, bD, bE, bF, bG, b i
	var bH, bI, bJ, bK, bL j
	c = l1 + 12
	N = Fn48356(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az+-60)), 0, 4)))
	O = N + aA
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	P = m.T0[aC].(func(*base.Module, i) i)(m, O)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	A = l1 + 16
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if Q == 0 {
		goto c
	}
	t = Q
	R = A
h:
	aE = Fn25398(m, t+16, P)
	a = m.M
	S = base.I32_extend8_s(aE)
	if S < 0 {
		goto i
	}
	d = t
j:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(S)>>29)&4)), 0, 4)))
	if T != 0 {
		t = T
		R = d
		goto h
	}
	if d == A {
		goto c
	}
	aF = Fn25398(m, P, d+16)
	a = m.M
	if -1 < base.I32_extend8_s(aF) {
		B = d
		goto k
	}
c:
	B = A
k:
	e = l1 + 16
	if B != e {
		goto l
	}
	U = 0
m:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 60, 4)))
	bH = m.T0[aI].(func(*base.Module, i) j)(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	f = Fn9013(m, 24, 9685386)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if f == 0 {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = bH
	*J(p.Add(a, v(u(f))+4)) = 8589934594
	*I(p.Add(a, u(f))) = 11027352
n:
	g = 1
	aL = Fn46169(m, l0+412, l1, U, f)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		b = g
		goto b
	}
	V = Fn46598(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO+-60)), 0, 4)))
	W = V + aP
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	X = m.T0[aR].(func(*base.Module, i) i)(m, W)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	C = l1 + 16
	Y = *I(p.Add(a, v(u(c))+4))
	if Y == 0 {
		goto d
	}
	w = Y
	Z = C
o:
	aT = Fn25398(m, w+16, X)
	a = m.M
	aa = base.I32_extend8_s(aT)
	if aa < 0 {
		goto p
	}
	h = w
q:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(aa)>>29)&4)), 0, 4)))
	if ab != 0 {
		w = ab
		Z = h
		goto o
	}
	if h == C {
		goto d
	}
	aU = Fn25398(m, X, h+16)
	a = m.M
	if -1 < base.I32_extend8_s(aU) {
		D = h
		goto r
	}
d:
	D = C
r:
	if D != e {
		goto s
	}
	ac = 0
t:
	aW = *I(p.Add(a, u(l0)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 60, 4)))
	bI = m.T0[aX].(func(*base.Module, i) j)(m, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	k = Fn9013(m, 24, 9685386)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if k == 0 {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8))) = bI
	*J(p.Add(a, v(u(k))+4)) = 17179869186
	*I(p.Add(a, u(k))) = 11027352
u:
	a0 = Fn46168(m, l0+388, l1, ac, k)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		b = g
		goto b
	}
	ad = Fn48523(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	ae = m.T0[a4].(func(*base.Module, i) i)(m, ad)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	E = l1 + 16
	af = *I(p.Add(a, v(u(c))+4))
	if af == 0 {
		goto e
	}
	x = af
	ag = E
v:
	a6 = Fn25398(m, x+16, ae)
	a = m.M
	ah = base.I32_extend8_s(a6)
	if ah < 0 {
		goto w
	}
	l = x
x:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(ah)>>29)&4)), 0, 4)))
	if ai != 0 {
		x = ai
		ag = l
		goto v
	}
	if l == E {
		goto e
	}
	a7 = Fn25398(m, ae, l+16)
	a = m.M
	if -1 < base.I32_extend8_s(a7) {
		F = l
		goto y
	}
e:
	F = E
y:
	if F != e {
		goto z
	}
	aj = 0
A:
	a9 = *I(p.Add(a, u(l0)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 60, 4)))
	bJ = m.T0[ba].(func(*base.Module, i) j)(m, l0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	n = Fn9013(m, 24, 9685386)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if n == 0 {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8))) = bJ
	*J(p.Add(a, v(u(n))+4)) = 4294967297
	*I(p.Add(a, u(n))) = 11027352
B:
	bd = Fn46162(m, l0+352, l1, aj, n)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		b = g
		goto b
	}
	ak = Fn48434(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	al = m.T0[bh].(func(*base.Module, i) i)(m, ak)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	G = l1 + 16
	am = *I(p.Add(a, v(u(c))+4))
	if am == 0 {
		goto f
	}
	y = am
	an = G
C:
	bj = Fn25398(m, y+16, al)
	a = m.M
	ao = base.I32_extend8_s(bj)
	if ao < 0 {
		goto D
	}
	o = y
E:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(y+i(u(ao)>>29)&4)), 0, 4)))
	if ap != 0 {
		y = ap
		an = o
		goto C
	}
	if o == G {
		goto f
	}
	bk = Fn25398(m, al, o+16)
	a = m.M
	if -1 < base.I32_extend8_s(bk) {
		H = o
		goto F
	}
f:
	H = G
F:
	if H != e {
		goto G
	}
	aq = 0
H:
	bm = *I(p.Add(a, u(l0)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 60, 4)))
	bK = m.T0[bn].(func(*base.Module, i) j)(m, l0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	q = Fn9013(m, 24, 9685386)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if q == 0 {
		goto I
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8))) = bK
	*J(p.Add(a, v(u(q))+4)) = 8589934594
	*I(p.Add(a, u(q))) = 11027352
I:
	bq = Fn46156(m, l0+316, l1, aq, q)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		b = g
		goto b
	}
	ar = Fn48446(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	as = m.T0[bu].(func(*base.Module, i) i)(m, ar)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	K = l1 + 16
	at = *I(p.Add(a, v(u(c))+4))
	if at == 0 {
		goto g
	}
	z = at
	au = K
J:
	bw = Fn25398(m, z+16, as)
	a = m.M
	av = base.I32_extend8_s(bw)
	if av < 0 {
		goto K
	}
	r = z
L:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(av)>>29)&4)), 0, 4)))
	if aw != 0 {
		z = aw
		au = r
		goto J
	}
	if r == K {
		goto g
	}
	bx = Fn25398(m, as, r+16)
	a = m.M
	if -1 < base.I32_extend8_s(bx) {
		L = r
		goto M
	}
g:
	L = K
M:
	if L != e {
		goto N
	}
	ax = 0
O:
	bz = *I(p.Add(a, u(l0)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 60, 4)))
	bL = m.T0[bA].(func(*base.Module, i) j)(m, l0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	s = Fn9013(m, 24, 9685386)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if s == 0 {
		goto P
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8))) = bL
	*J(p.Add(a, v(u(s))+4)) = 4294967297
	*I(p.Add(a, u(s))) = 11027352
P:
	bD = Fn46158(m, l0+292, l1, ax, s)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		b = g
		goto b
	}
	bF = Fn48759(m, l0, l1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	b = bF
b:
	return b
l:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 28, 4)))
	U = aG
	goto m
a:
	return 0
i:
	d = R
	goto j
s:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 28, 4)))
	ac = aV
	goto t
p:
	h = Z
	goto q
z:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 28, 4)))
	aj = a8
	goto A
w:
	l = ag
	goto x
G:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 28, 4)))
	aq = bl
	goto H
D:
	o = an
	goto E
N:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 28, 4)))
	ax = by
	goto O
K:
	r = au
	goto L
}
func Fn51694(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, c, V, W, o, X, Y, Z, q, r, aa, ab, ac, h, ad, ae i
	var af, s, ag, ah, ai, aj, t, ak, al, w, am, an, x, ao, ap, aq i
	var ar, f, as, at, au, g, y, z, d, A, e, k, C, D, E, F i
	var G, av, H, K, aw, l, L, ax, N, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, O, aO, aP, aQ, aR, aS, P i
	var aT, aU, aV, aW, aX, Q, aY, aZ, a0, a1, a2, R, a3, a4, a5, a6 i
	var a7, a8, a9, ba, bb, bc, bd, be, bf, n i
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq j
	_, _, _, _ = au, aB, aF, a9
	T = m.G0
	c = T - 400
	m.G0 = c
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 48, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 52, 4)))
	bg = m.T0[Y].(func(*base.Module, i) j)(m, o)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	q = base.I32_wrap_i64(bg)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4))) = q
	if q&-2 == 2 {
		goto e
	}
	r = Fn48549(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	h = m.T0[ac].(func(*base.Module, i) i)(m, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 1306626
	if af < 0 {
		goto f
	}
	s = h
g:
	*I(p.Add(a, u(c))) = s
	Fn52178(m, 3506, 0, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	n = 1
b:
	m.G0 = c + 400
	return n
a:
	return 0
e:
	ah = Fn48760(m, l0, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		n = 1
		goto b
	}
	Fn47992(m, c+16, l1, 24)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	t = l0 + 152
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 163, 1))))
	if -1 < ak {
		goto h
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn9058(m, al)
	a = m.M
h:
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = bh
	w = c + 24
	am = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+160)), 0, 4))) = am
	Fn47992(m, c+16, l1, 25)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	x = l0 + 164
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 175, 1))))
	if -1 < ao {
		goto i
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn9058(m, ap)
	a = m.M
i:
	bi = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = bi
	aq = *I(p.Add(a, u(w)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+172)), 0, 4))) = aq
	Fn47992(m, c+388, l1, 30)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 399, 1))))
	as = *I(p.Add(a, v(u(c))+392))
	at = *I(p.Add(a, v(u(c))+388))
	*I(p.Add(a, v(u(c))+280)) = c + 288
	*I(p.Add(a, v(u(c))+8)) = c + 16
	au = base.B2i32(f < 0)
	if f < 0 {
		goto j
	}
	g = c + 388
k:
	if f < 0 {
		goto l
	}
	y = f
m:
	z = c + 288
	d = c + 284
	A = c + 16
	e = c + 12
	k = Fn9486(m, g, 64)
	a = m.M
	if k != 0 {
		goto n
	}
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = C
c:
	ax = *I(p.Add(a, u(d)))
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z+ax)), 0, 1))) = b(N)
	ay = *I(p.Add(a, u(e)))
	*B(p.Add(a, base.MemoryEA(m, v(u(A+ay)), 0, 1))) = b(N)
	az = *I(p.Add(a, v(u(c))+280))
	aA = *I(p.Add(a, v(u(c))+284))
	aB = Fn16368(m, l0+176, az, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto d
	}
	aD = *I(p.Add(a, v(u(c))+8))
	aE = *I(p.Add(a, v(u(c))+12))
	aF = Fn16368(m, l0+188, aD, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto d
	}
	aK = i(*S(p.Add(a, v(u(c))+399)))
	if -1 < aK {
		goto o
	}
	aL = *I(p.Add(a, v(u(c))+388))
	Fn9058(m, aL)
	a = m.M
o:
	aM = *I(p.Add(a, u(l1)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 48, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 108, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 52, 4)))
	bk = m.T0[aP].(func(*base.Module, i) j)(m, O)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+136)) = b(base.B2i32(bk == 2))
	aR = *I(p.Add(a, u(l1)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 48, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 104, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 52, 4)))
	bl = m.T0[aU].(func(*base.Module, i) j)(m, P)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*U(p.Add(a, v(u(l0))+140)) = u(bl)
	aW = *I(p.Add(a, u(l1)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 48, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 116, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 52, 4)))
	bm = m.T0[aZ].(func(*base.Module, i) j)(m, Q)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*U(p.Add(a, v(u(l0))+148)) = u(bm)
	a1 = *I(p.Add(a, u(l1)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 48, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 112, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 52, 4)))
	bn = m.T0[a4].(func(*base.Module, i) j)(m, R)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*U(p.Add(a, v(u(l0))+144)) = u(bn)
	bo = Fn47993(m, l1, 31)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 8))) = bo
	bp = Fn47993(m, l1, 32)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 8))) = bp
	Fn47992(m, c+16, l1, 33)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = Fn46556(m, l0+200, c+16)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto p
	}
	be = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < be {
		goto q
	}
	bf = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, bf)
	a = m.M
q:
	n = 0
	goto b
f:
	s = ae
	goto g
j:
	g = at
	goto k
l:
	y = as
	goto m
n:
	D = k - g
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = D
	E = y + (D ^ -1)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = E
	F = *I(p.Add(a, u(d)))
	if u(F) < 97 {
		H = F
		K = E
		goto r
	}
	G = 96
	*I(p.Add(a, u(d))) = G
	av = *I(p.Add(a, u(e)))
	H = G
	K = av
r:
	if u(K) < 256 {
		l = H
		goto s
	}
	*I(p.Add(a, u(e))) = 255
	aw = *I(p.Add(a, u(d)))
	l = aw
s:
	if l == 0 {
		goto t
	}
	base.MemoryCopy(m, z, g, l)
t:
	L = *I(p.Add(a, u(e)))
	if L == 0 {
		goto c
	}
	base.MemoryCopy(m, A, k+1, L)
	goto c
d:
	aH = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 399, 1))))
	if -1 < aI {
		goto u
	}
	aJ = *I(p.Add(a, v(u(c))+388))
	Fn9058(m, aJ)
	a = m.M
u:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	goto a
p:
	bb = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < bc {
		goto v
	}
	bd = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, bd)
	a = m.M
v:
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
	goto a
}
func Fn52585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, g, c, P, t, Q, R, e, d, w, S, l, x, T, y, q i
	var V, r, z, A, s, C, W, X, Y, Z, D, E, aa, ab, n, ac i
	var ad, F, G, K, o, L, ae, N, af, ag, ah, f i
	var k, ai, aj, ak j
	O = m.G0
	g = O - 16
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = l1
	c = Fn52576(m, l0, g+12, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = t
	*J(p.Add(a, v(u(c))+160)) = 0
	*B(p.Add(a, v(u(c))+157)) = b(t)
	*I(p.Add(a, u(c))) = 11147356
	Q = i(*B(p.Add(a, v(u(c))+82)))
	if Q != 1 {
		goto e
	}
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 175, 1))) = b(R)
	e = *I(p.Add(a, v(u(c))+12))
	d = *I(p.Add(a, v(u(c))+8))
	if u(e) < u(d) {
		goto f
	}
	k = *J(p.Add(a, v(u(c))+24))
	if 1 < v(k-base.I64_extend_i32_s(e-d)) {
		goto g
	}
f:
	w = 0
	*H(p.Add(a, v(u(c))+104)) = h(w)
	*I(p.Add(a, v(u(c))+32)) = 163899
	f = w
a:
	*B(p.Add(a, v(u(c))+82)) = b(f)
e:
	m.G0 = g + 16
	return c
c:
	return 0
g:
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	l = e + 2
	*I(p.Add(a, v(u(c))+12)) = l
	*H(p.Add(a, v(u(c))+104)) = h(S)
	x = 0
	T = *I(p.Add(a, v(u(c))+32))
	if T != 0 {
		f = x
		goto a
	}
	if u(l) < u(d) {
		goto h
	}
	if 49 < v(k-base.I64_extend_i32_s(l-d)) {
		goto i
	}
h:
	*I(p.Add(a, v(u(c))+32)) = 163899
	f = x
	goto a
i:
	base.MemoryCopy(m, c+106, l, i(50))
	y = 0
	*B(p.Add(a, v(u(c))+155)) = b(y)
	q = e + 52
	*I(p.Add(a, v(u(c))+12)) = q
	if u(q) < u(d) {
		goto j
	}
	if 3 < v(k-base.I64_extend_i32_s(q-d)) {
		goto k
	}
j:
	*J(p.Add(a, v(u(c))+96)) = 0
	*I(p.Add(a, v(u(c))+32)) = 163899
b:
	f = 0
	goto a
k:
	ai = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4))))
	V = 1
	*B(p.Add(a, v(u(c))+156)) = b(V)
	*J(p.Add(a, v(u(c))+96)) = ai
	r = e + 56
	*I(p.Add(a, v(u(c))+12)) = r
	if u(r) < u(d) {
		goto l
	}
	if k != base.I64_extend_i32_s(r-d) {
		goto m
	}
l:
	z = 0
	*B(p.Add(a, v(u(c))+157)) = b(z)
	*I(p.Add(a, v(u(c))+32)) = 163899
	f = z
	goto a
m:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 1))))
	*B(p.Add(a, v(u(c))+157)) = b(A)
	s = e + 57
	*I(p.Add(a, v(u(c))+12)) = s
	if !(18 < u(A)) {
		*I(p.Add(a, v(u(c))+32)) = 330759
		goto b
	}
	if u(s) < u(d) {
		goto n
	}
	C = d - s + base.I32_wrap_i64(k)
	if C != 0 {
		goto o
	}
n:
	*I(p.Add(a, v(u(c))+32)) = 330759
	goto b
o:
	Fn52584(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	X = i(*B(p.Add(a, v(u(c))+173)))
	Y = i(*B(p.Add(a, v(u(c))+172)))
	Z = i(*B(p.Add(a, v(u(c))+174)))
	D = C - base.B2i32(329216 < u(X<<8|Y<<16|Z))
	*B(p.Add(a, v(u(c))+175)) = b(D)
	E = c + 160
	Fn52667(m, c+8, E, D&255)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto p
	}
	ad = *I(p.Add(a, v(u(c))+32))
	if ad != 0 {
		f = y
		goto a
	}
	F = i(*B(p.Add(a, v(u(c))+173)))
	G = i(*B(p.Add(a, v(u(c))+172)))
	K = i(*B(p.Add(a, v(u(c))+174)))
	if u(F<<8|G<<16|K) < 329217 {
		N = 255
		goto q
	}
	o = *I(p.Add(a, v(u(c))+12))
	L = *I(p.Add(a, v(u(c))+8))
	if u(o) < u(L) {
		goto d
	}
	ak = *J(p.Add(a, v(u(c))+24))
	if ak == base.I64_extend_i32_s(o-L) {
		goto d
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	*I(p.Add(a, v(u(c))+12)) = o + 1
	N = ae
q:
	*I(p.Add(a, v(u(c))+88)) = N
	af = i(*B(p.Add(a, v(u(c))+157)))
	if u(af) < 19 {
		goto r
	}
	ag = *I(p.Add(a, v(u(c))+160))
	ah = *I(p.Add(a, v(u(c))+164))
	if ag != ah {
		goto s
	}
r:
	*I(p.Add(a, v(u(c))+32)) = 236247
	goto b
p:
	ab = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	n = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if n == 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = n
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4)))
	Fn9018(m, n, ac-n)
	a = m.M
t:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto c
d:
	*I(p.Add(a, v(u(c))+32)) = 163899
	goto b
s:
	if F|G|K != 0 {
		f = 1
		goto a
	}
	*I(p.Add(a, v(u(c))+32)) = 78577
	goto b
}
func Fn52966(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, D, b, E, F, G, H, K, L, N, O, P, Q, d, R, s i
	var e, t, T, U, l, w, V, x, W, X, Y, Z, aa, ab, ac, ad i
	var ae, n, af, ag, ah, ai, aj, ak, y, al, am, an, ao, ap, aq, o i
	var ar, as, at, au, av, aw, ax, c, ay, az, aA, aB, aC, aD, aE, aF i
	var aG, aH, aI, aJ, aK, z, aL, aM, aN, q, aO, aP, aQ, aR, aS, aT i
	var aU, aV, aW, aX, f, aY, aZ, r i
	var a0, a1, A, C, a2, h, a3, g, a4 j
	_, _, _, _ = aQ, aT, aW, aY
	k = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	if l1 == k {
		r = k
		goto f
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if E&1 != 0 {
		r = k
		goto f
	}
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 172, 4)))
	if G == 0 {
		goto j
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 104, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *I(p.Add(a, v(u(l0))+12))
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 96, 8)))
	Fn54136(m, L, a0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
j:
	Q = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = d
	base.MemoryFill(m, b+36, i(0), i(40))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = R
	*I(p.Add(a, v(u(d))+184)) = b + 32
	s = *I(p.Add(a, v(u(l0))+28))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 36, 4)))
	if e == 0 {
		goto g
	}
	t = 0
	if u(e+51200015) < 399999 {
		l = t
		goto h
	}
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if e == T {
		l = t
		goto h
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 48, 1))))
	l = base.B2i32(U&128 == 0)
h:
	*J(p.Add(a, v(u(b))+24)) = -1
	switch e + 2 {
	case 0:
		g = 1
		goto e
	default:
	case 2:
		goto g
	}
	if l == 0 {
		goto k
	}
	w = Fn53405(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+28))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 36, 4)))
	X = *I(p.Add(a, v(u(x))+20))
	Y = Fn54173(m, d, W, X, w, 0, b+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn9058(m, w)
	a = m.M
	if Y != 0 {
		goto c
	}
	a1 = *J(p.Add(a, v(u(b))+24))
	g = a1
e:
	z = *I(p.Add(a, v(u(l0))+28))
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 8))) = g
	Fn54166(m, l1, z)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, v(u(l0))+28))
	Fn54162(m, g, l1, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	q = 0
	aO = i(*B(p.Add(a, v(u(l0))+44)))
	if aO&12 == q {
		f = q
		goto d
	}
	aP = *I(p.Add(a, v(u(l0))+28))
	aQ = Fn54749(m, aP)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, v(u(l0))+28))
	aT = Fn54750(m, aS)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	f = q
d:
	aY = Fn46843(m, b+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	r = f
f:
	m.G0 = b + 80
	return r
b:
	return 0
c:
	f = 168
	goto d
a:
	aV = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aW = Fn46843(m, b+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto b
l:
	if az == 0 {
		goto m
	}
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aE {
		goto c
	}
	aF = *I(p.Add(a, u(c)))
	Fn9058(m, aF)
	a = m.M
	goto c
g:
	g = 2
	goto e
k:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 124, 4)))
	A = m.T0[ab].(func(*base.Module, i) j)(m, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if A != -1 {
		h = A
		goto i
	}
	ad = *I(p.Add(a, u(l1)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 164, 4)))
	n = m.T0[ae].(func(*base.Module, i) i)(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if n == 0 {
		goto n
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 124, 4)))
	C = m.T0[ah].(func(*base.Module, i) j)(m, n)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if C != -1 {
		h = C
		goto i
	}
n:
	aj = *I(p.Add(a, u(l1)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 36, 4)))
	y = m.T0[ak].(func(*base.Module, i) i)(m, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 148, 4)))
	a2 = m.T0[an].(func(*base.Module, i) j)(m, y)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	h = a2
i:
	*I(p.Add(a, v(u(b))+20)) = 0
	ap = Fn46975(m, d, h, b+20)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		f = 168
		goto d
	}
	o = *I(p.Add(a, v(u(b))+20))
	if o != 0 {
		goto o
	}
	ar = *I(p.Add(a, v(u(l0))+28))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 20, 4)))
	*I(p.Add(a, u(b))) = as
	Fn52178(m, 1812, 0, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = 197
	goto d
o:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 72, 4)))
	aw = m.T0[av].(func(*base.Module, i) i)(m, o)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = Fn11138(m, b+4, 459957)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn46405(m, aw, c, b+16)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		goto l
	}
	aB = i(m.ExcTag)
	a3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aC {
		goto p
	}
	aD = *I(p.Add(a, u(c)))
	Fn9058(m, aD)
	a = m.M
p:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(a3)
		m.ExcPending = 1
	}
	goto a
m:
	aG = *I(p.Add(a, v(u(l0))+28))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 36, 4)))
	aI = *I(p.Add(a, v(u(b))+16))
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aJ {
		goto q
	}
	aK = *I(p.Add(a, u(c)))
	Fn9058(m, aK)
	a = m.M
q:
	if aI != aH {
		goto c
	}
	g = h
	goto e
}
func Fn53512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, aj, c, ak, z, e, A, C, d, o, q, f, S, al, am, an i
	var ao, ap, aq, T, V, D, E, W, r, ar, as, X, at, au, av, aw i
	var F, s, Y, Z, ax, ay, az, aa, ab, aA, aB, aC, aD, aE, aF, aG i
	var aH, aI, aJ, aK, G, aL, aM, ac, ad, w, aN, aO, K, aP, y, ae i
	var L, aQ, N, af, ag, x, aR, aS, aT, O, P, Q, ah, ai, g, l i
	var aU i
	var t, n, aV, aW j
	_, _, _, _, _, _, _ = ap, ar, au, ax, aA, aI, aL
	R = 0
	aj = m.G0
	c = aj - 1248
	m.G0 = c
	Fn53366(m, l0, 9033)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		g = R
		l = R
		goto a
	}
	z = 0
	e = z
	A = l0 + 12
	C = z
	d = z
c:
	o = A
	q = C
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if f != 0 {
		goto f
	}
	S = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(S))
	al = base.AtomicLoad32_8u(m, l0, i(116))
	if al != 1 {
		goto g
	}
	am = 0
	base.AtomicStore32_8(m, l0, i(116), am)
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn57688(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		g = d
		l = e
		goto a
	}
	ap = 0
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = aq + 1
g:
	if d == q {
		ad = S
		goto h
	}
	T = c + 564
	V = c + 20
	D = d
	E = 0
i:
	W = c + 8
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = t
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = r
	*I(p.Add(a, u(W))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 4))) = r
	*J(p.Add(a, v(u(c))+532)) = t
	*I(p.Add(a, v(u(c))+4)) = V
	ar = 12
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	X = 1
	at = as + X
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(at))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c+552)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c+544)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1084, 4))) = r
	*J(p.Add(a, v(u(c))+1076)) = t
	*I(p.Add(a, v(u(c))+552)) = T
	*I(p.Add(a, v(u(c))+548)) = T
	au = 556
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	aw = av + X
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(aw))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1092, 4))) = r
	*B(p.Add(a, v(u(c))+1090)) = b(r)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1104, 4))) = r
	F = 1
	s = 0
	n = 0
	*J(p.Add(a, v(u(c))+544)) = n
	Y = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 8))) = n
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 1))) = b(F)
	*I(p.Add(a, v(u(c))+1084)) = s
	*J(p.Add(a, v(u(c))+1076)) = n
	Z = c + 564
	*I(p.Add(a, v(u(c))+548)) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = s
	*I(p.Add(a, u(Y))) = Z
	ax = 556
	ay = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	az = ay + F
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(az))
	*J(p.Add(a, u(c))) = n
	aa = c + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = n
	*I(p.Add(a, v(u(c))+540)) = s
	*J(p.Add(a, v(u(c))+532)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = s
	ab = c + 20
	*I(p.Add(a, v(u(c))+4)) = ab
	*I(p.Add(a, u(aa))) = ab
	aA = 12
	aB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	aC = aB + F
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(aC))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = n
	*H(p.Add(a, v(u(c))+1088)) = h(s)
	*B(p.Add(a, v(u(c))+1090)) = b(s)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	base.MemoryFill(m, c+1136, i(0), i(111))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aE = Fn53283(m, aD, c+1136, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto d
	}
	Fn57561(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto d
	}
	if aE == 0 {
		goto j
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = aK + 1
	G = E
k:
	aL = Fn53157(m, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		g = d
		l = e
		goto a
	}
	ac = D + 4
	if ac != q {
		D = ac
		E = G
		goto i
	}
	ad = G
h:
	if d == 0 {
		goto l
	}
	Fn9018(m, d, e-d)
	a = m.M
l:
	m.G0 = c + 1248
	return ad
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aU = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if g == 0 {
		goto m
	}
	Fn9018(m, g, l-g)
	a = m.M
m:
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	return 0
n:
	y = q - d
	ae = y >> 2
	L = ae + 1
	if u(L) < 1073741824 {
		goto o
	}
	Fn53513(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		g = d
		l = e
		goto a
	}
	goto e
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 212, 4)))
	if aN == 0 {
		o = f
		goto b
	}
	aO = base.AtomicLoad32_8u(m, w, i(32))
	if aO != 0 {
		o = f
		goto b
	}
	K = *I(p.Add(a, v(u(w))+20))
	if K == 0 {
		o = f
		goto b
	}
	aP = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if u(K+51200015) < 399999 {
		o = f
		goto b
	}
	if K == aP {
		o = f
		goto b
	}
	if u(e) <= u(q) {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = w
	o = f
	q = q + 4
	goto b
d:
	aH = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aI = Fn53157(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		g = d
		l = e
		goto a
	}
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	g = d
	l = e
	goto a
j:
	G = E + 1
	goto k
o:
	N = e - d
	af = N >> 1
	if u(L) < u(af) {
		goto p
	}
	ag = L
q:
	if u(N) < 2147483644 {
		goto r
	}
	x = 1073741823
s:
	if x != 0 {
		goto t
	}
	O = 0
u:
	P = O + y
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = w
	Q = P - ae<<2
	if y == 0 {
		goto v
	}
	base.MemoryCopy(m, Q, d, y)
v:
	ah = P + 4
	ai = O + x<<2
	if d == 0 {
		e = ai
		A = f
		C = ah
		d = Q
		goto c
	}
	Fn9018(m, d, N)
	a = m.M
	e = ai
	A = f
	C = ah
	d = Q
	goto c
t:
	if u(x) < 1073741824 {
		goto w
	}
	Fn9770(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		g = d
		l = e
		goto a
	}
	goto e
p:
	ag = af
	goto q
r:
	x = ag
	goto s
w:
	aS = Fn9012(m, x<<2)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		g = d
		l = e
		goto a
	}
	O = aS
	goto u
}
func Fn53757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var w u
	a := m.M
	var l, x, b, y, z, n, A, o, C, D, E, F, G, K, f, L i
	var N, O, P, Q, R, S, T, W, X, Y, Z, aa, q, d, g, r i
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq i
	var ar, s, as, t, at, c, au, av, aw, e i
	var ax, ay, az, aA, aB, aC, aD, aE j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = E, K, T, aa, al, an, ar, aw, aA, aB, aC, aD, aE
	l = l4
	x = m.G0
	b = x - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 4638
	*I(p.Add(a, v(u(b))+8)) = 513838
	ax = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = ax
	Fn53641(m, l1+240, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 21, 1))))
	switch z + -5 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	Fn58989(m, 946460, 513838, 4653)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	m.G0 = b + 16
	return e
h:
	K = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(16), 4))), base.Ui32(i(1))))
	f = i(*B(p.Add(a, v(u(l1))+21)))
	if u(f+-1) < 2 {
		goto e
	}
	if f == 5 {
		goto e
	}
	if f == 0 {
		goto j
	}
	Fn58989(m, 1434845, 501420, 575)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	n = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(240), 4))), u(n))
	A = base.AtomicLoad32_8u(m, l1, i(256))
	if A != 1 {
		e = n
		goto c
	}
	o = 0
	base.AtomicStore32_8(m, l1, i(256), o)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 244, 4)))
	Fn57688(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = F + 1
	e = o
	goto c
b:
	aw = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l1, i(16), 4))), base.Ui32(i(1))))
	e = 0
	goto c
j:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
	if ay != 0 {
		goto k
	}
	az = Fn7923(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l1))+96)) = az
k:
	O = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(240), 4))), u(O))
	P = base.AtomicLoad32_8u(m, l1, i(256))
	if P != 1 {
		goto l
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
	W = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = W + 1
l:
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	Y = i(*B(p.Add(a, v(u(l1))+23)))
	if l2 != 51 {
		goto m
	}
	Fn53743(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
m:
	switch l0 + -1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	Fn58989(m, 0, 513838, 4684)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	s = Fn53755(m, l5, 8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = l0
	t = X + Y*9120
	at = *I(p.Add(a, v(u(l1))+4))
	c = t + at&63<<6 + 504
	au = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4544, 4)))
	switch au + -1 {
	case 0, 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	default:
	}
	aA = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, c, i(0), 8))), base.Ui64(j(1))))
d:
	e = 1
	goto c
t:
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 162, 2))) = h(l)
	*I(p.Add(a, v(u(l1))+152)) = l3
	ap = m.G1
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+376)), 0, 4)))
	ar = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, l1, i(132), 4))), base.Ui32(aq)))
	goto f
o:
	r = 536870912
	ab = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4))), base.Ui32(r), base.Ui32(i(0))))
	if ab != r {
		goto u
	}
	ac = m.G1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+376)), 0, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(128), 4))), u(ad))
	ae = 1
	base.AtomicStore32_8(m, l1, i(117), ae)
g:
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 2))) = h(l)
	*I(p.Add(a, v(u(l1))+156)) = l3
	goto f
n:
	aa = base.AtomicFence(m)
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4)))))
	if q < 1 {
		goto b
	}
	d = q
v:
	w++
	if w&16383 == 0 {
		base.SpinRelax()
	}
	g = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4))), base.Ui32(d), base.Ui32(d+-1)))
	if g == d {
		goto t
	}
	if 0 < g {
		d = g
		goto v
	}
	goto b
u:
	af = base.AtomicLoad32_8u(m, l1, i(117))
	if af != 1 {
		goto b
	}
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(128), 4)))))
	ah = m.G1
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+376)), 0, 4)))
	if ag != ai {
		goto b
	}
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4)))))
	if aj == 0 {
		goto w
	}
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4)))))
	if ak != -268435456 {
		goto x
	}
w:
	al = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4))), base.Ui32(i(536870912))))
	goto g
x:
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4)))))
	if -536870912 < am {
		goto b
	}
	an = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4))), base.Ui32(i(1))))
	goto g
s:
	aE = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, c, i(0), 8))), base.Ui64(j(1))))
	goto d
r:
	aD = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, c, i(0), 8))), base.Ui64(j(1))))
	goto d
q:
	aC = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, c, i(0), 8))), base.Ui64(j(1))))
	goto d
p:
	aB = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, c, i(0), 8))), base.Ui64(j(1))))
	goto d
}
func Fn54394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int64 {
	a := m.M
	var at, c, au, C, av, D, aw, E, F, G, K, L, N, O, q, ax i
	var ay, P, az, Q, R, S, T, aA, V, t, W, aB, aC, w, X, g i
	var aD, aE, Y, aF, aG, aH, aI, d, x, l, Z, aa, aJ, aK, aL, ab i
	var ac, aM, aN, aO, ad, aP, aQ, k, ae, af, aR, aS, aT, aU, aV, r i
	var ag, ah, ai, aW, aX, aY, aZ, y, a0, a1, a2, a3, a4, a5, a6, a7 i
	var z, a8, a9, ba, aj i
	var s, n, e, bb, f, ak, al, am, an, ao, ap, aq, bc, bd, be, o j
	var bf, ar, as, bg, A j
	_, _, _, _, _, _, _, _ = aD, aG, aJ, aM, aY, a0, a4, a8
	at = m.G0
	c = at - 1168
	m.G0 = c
	au = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(au)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = aw
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(c))+1160)) = E
	F = C + -1
	if u(C) < u(F) {
		goto f
	}
	G = F
g:
	K = D - av
	if u(D) < u(K) {
		goto h
	}
	L = K
i:
	N = c + 580
	O = c + 36
	q = c + 1152
	ax = Fn53374(m, E)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 112, 4)))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+1158)), 0, 1))))
	Q = i(u(P)>>6) & 15
	if Q != 0 {
		goto j
	}
	R = 16384
k:
	S = R & 130560
	T = az<<16&-131072 | S
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	V = i(u(P)>>1) & 15
	if V != 0 {
		goto l
	}
	t = T & 16645632
	W = S
m:
	*H(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 2))) = h(t)
	aB = i(u(t) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1158)), 0, 1))) = b(aB)
	*I(p.Add(a, u(q))) = W | aA&-131072
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	w = 0
	s = base.I64_extend_i32_u(G) + base.I64_extend_i32_u(L)
n:
	X = c + 24
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = n
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = g
	*I(p.Add(a, u(X))) = O
	*J(p.Add(a, v(u(c))+16)) = n
	*I(p.Add(a, v(u(c))+556)) = g
	*J(p.Add(a, v(u(c))+548)) = n
	*I(p.Add(a, v(u(c))+20)) = O
	aD = 28
	aE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
	Y = 1
	aF = aE + Y
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), u(aF))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 8))) = n
	*I(p.Add(a, v(u(c))+1100)) = g
	*J(p.Add(a, v(u(c))+1092)) = n
	*I(p.Add(a, v(u(c))+568)) = N
	*I(p.Add(a, v(u(c))+564)) = N
	aG = 572
	aH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4)))))
	aI = aH + Y
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4))), u(aI))
	*I(p.Add(a, v(u(c))+1108)) = g
	*B(p.Add(a, v(u(c))+1106)) = b(g)
	*I(p.Add(a, v(u(c))+1120)) = g
	d = c + 16
	x = 1
	l = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	Z = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(x)
	*I(p.Add(a, v(u(d))+1084)) = l
	*J(p.Add(a, v(u(d))+1076)) = e
	aa = c + 580
	*I(p.Add(a, v(u(d))+548)) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = l
	*I(p.Add(a, u(Z))) = aa
	aJ = 556
	aK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aL = aK + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aL))
	*J(p.Add(a, u(d))) = e
	ab = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = l
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = l
	ac = c + 36
	*I(p.Add(a, v(u(d))+4)) = ac
	*I(p.Add(a, u(ab))) = ac
	aM = 12
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aO = aN + x
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aO))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(l)
	*B(p.Add(a, v(u(d))+1090)) = b(l)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*I(p.Add(a, v(u(c))+12)) = 4946
	*I(p.Add(a, v(u(c))+8)) = 507200
	bb = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = bb
	ad = 0
	aP = Fn53750(m, c+1160, q, 1, ad, 6, c, c+16, ad)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 184, 4)))
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 2))))
	af = 8
	if 2 < u((ae<<(uint(af)%32)|i(u(ae)>>(uint(af)%32))+-17853)&65535) {
		goto c
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 66, 8)))
	ak = 56
	al = 65280
	am = 40
	an = 16711680
	ao = 24
	ap = 4278190080
	aq = 8
	bc = *J(p.Add(a, u(l0)))
	if f<<(uint(ak)%64)|f&al<<(uint(am)%64)|(f&an<<(uint(ao)%64)|f&ap<<(uint(aq)%64))|(j(v(f)>>(uint(aq)%64))&ap|j(v(f)>>(uint(ao)%64))&an|(j(v(f)>>(uint(am)%64))&al|j(v(f)>>(uint(ak)%64)))) != bc {
		goto c
	}
	aR = i(*B(p.Add(a, v(u(k))+64)))
	aS = i(*B(p.Add(a, v(u(k))+65)))
	if aR<<8|aS == aC {
		goto o
	}
c:
	Fn57561(m, c+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	z = w
	ar = s
p:
	a8 = Fn53157(m, c+16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = 0
	*B(p.Add(a, u(l4))) = b(ba)
	if z != 0 {
		aj = z
		as = ar
		goto d
	}
	A = 10
e:
	m.G0 = c + 1168
	return A
f:
	G = 0
	goto g
h:
	L = 0
	goto i
a:
	return 0
j:
	R = i(512) << (uint(Q) % 32)
	goto k
l:
	t = T | 131072
	W = i(512) << (uint(V) % 32) & 130048
	goto m
d:
	bg = base.I64_div_s(as*l3, base.I64_extend_i32_u(aj))
	A = bg
	goto e
q:
	y = w + 1
	if y != 10 {
		goto r
	}
	a0 = Fn53157(m, c+16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = 0
	*B(p.Add(a, u(l4))) = b(a2)
	aj = 10
	as = o
	goto d
b:
	aX = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aY = Fn53157(m, c+16)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto a
o:
	aU = *I(p.Add(a, v(u(c))+1164))
	aV = *I(p.Add(a, v(u(l1))+8))
	if aU == aV {
		o = s
		goto s
	}
	bd = j(*B(p.Add(a, v(u(k))+54)))
	be = j(*B(p.Add(a, v(u(k))+55)))
	o = bd<<8 | be + s
s:
	r = *I(p.Add(a, v(u(k))+12))
	ag = 24
	ah = 65280
	ai = 8
	*I(p.Add(a, v(u(c))+1164)) = r<<(uint(ag)%32) | r&ah<<(uint(ai)%32) | (i(u(r)>>(uint(ai)%32))&ah | i(u(r)>>(uint(ag)%32)))
	Fn57561(m, c+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	goto q
r:
	a3 = *I(p.Add(a, v(u(c))+1164))
	if a3 == -1 {
		z = y
		ar = o
		goto p
	}
	a4 = Fn53157(m, c+16)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *I(p.Add(a, v(u(c))+1164))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if a6 != a7 {
		w = y
		s = o
		goto n
	}
	A = o
	goto e
}
func Fn54750(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, c, w, g, d, O, P, x, h, Q, o, q, R, S, T, y i
	var z, W, r, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, e, ai i
	var aj, ak, al, am, an, A, ao, l, ap, aq, ar, as, at, au, av, aw i
	var n, ax, ay, az, aA, aB, aC, C, aD, s, aE, aF, aG, D, aH, aI i
	var aJ, aK, aL, aM, aN, aO, E, F, aP, aQ, f, G, aR, aS, t i
	var aT, aU, aV, K, L, aW, aX, aY j
	_, _, _, _, _, _, _, _, _, _, _, _ = Y, aa, ac, ao, au, aB, aF, aI, aL, aN, aR, aX
	N = m.G0
	c = N - 880
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if w != 0 {
		goto h
	}
	t = 10
c:
	m.G0 = c + 880
	return t
h:
	g = c + 724
	d = w
i:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 33, 1))))
	if O&8 == 0 {
		f = 10
		goto b
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 1))))
	if P != 1 {
		f = 10
		goto b
	}
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 684, 4))) = x
	aT = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 696, 8))) = aT
	h = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 708, 4))) = h
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, v(u(c))+688)) = aU
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	*I(p.Add(a, v(u(c))+680)) = Q
	o = x
	q = 11156628
j:
	R = *I(p.Add(a, v(u(d))+60))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 6, 2))))
	y = T & 32767
	z = Fn52007(m, y, 16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if z != 0 {
		goto k
	}
	r = Fn52838(m, c+720, 1, 12286)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 11200404
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 876, 4))) = 295
	*I(p.Add(a, v(u(c))+872)) = 505868
	Y = Fn9639(m, g, 1516771, 33)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	aa = Fn8119(m, g, y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	aR = Fn59017(m, r)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if f != 10 {
		t = f
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 348, 4)))
	if G == 0 {
		t = f
		goto c
	}
	d = G
	goto i
l:
	aQ = 0
	*B(p.Add(a, v(u(d))+544)) = b(aQ)
	f = E
	goto b
k:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+704)) = ae
	Fn54699(m, c+680, c+16, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 724, 4))) = 182
	*I(p.Add(a, v(u(c))+720)) = 501622
	aV = *J(p.Add(a, v(u(c))+720))
	*J(p.Add(a, v(u(c))+8)) = aV
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, ag, c+8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = Fn54741(m, c+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 62, 1))))
	if aj&16 == 0 {
		goto m
	}
	Fn53909(m, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
m:
	Fn52872(m, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 0
	an = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if an&16 == am {
		goto f
	}
	A = 0
	ao = 18427480
	K = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, A, i(18427480), 8)))))
	L = K + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, A, i(18427480), 8))), v(L))
	aW = *J(p.Add(a, base.MemoryEA(m, 0, 18427488, 8)))
	if K < aW {
		goto f
	}
	*J(p.Add(a, k[53])) = L
f:
	aX = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, e, i(336), 8))), base.Ui64(j(1))))
	l = *I(p.Add(a, u(e)))
	ap = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), u(ap))
	aq = base.AtomicLoad32_8u(m, l, i(28))
	if aq != 1 {
		goto e
	}
	ar = 0
	base.AtomicStore32_8(m, l, i(28), ar)
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn57688(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = 0
	av = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = av + 1
e:
	aw = 0
	n = *I(p.Add(a, k[54]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), u(aw))
	ax = base.AtomicLoad32_8u(m, n, i(28))
	if ax != 1 {
		goto n
	}
	ay = 0
	base.AtomicStore32_8(m, n, i(28), ay)
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Fn57688(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = 0
	aC = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = aC + 1
n:
	C = Fn54217(m, h, e, z)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if C != 0 {
		E = 10
		goto o
	}
	s = Fn52838(m, c+720, 2, 12292)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 11150336
	aF = Fn9639(m, g, 1524802, 36)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto g
	}
	D = c + 16
	aH = Fn9478(m, D)
	a = m.M
	aI = Fn9639(m, g, D, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto g
	}
	aN = Fn59015(m, s)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	E = 1000
o:
	F = 0
	Fn53890(m, e, F, F)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if base.B2i32(u(o) < 5)&C != 0 {
		o = o + 1
		q = q + 8
		goto j
	}
	goto l
a:
	return 0
d:
	m.ExcPending = 0
	m.G0 = c
	ac = Fn59017(m, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aK = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aL = Fn59015(m, s)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto a
}
func Fn56232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, c, F, e, G, o, H, K, h, L, N, O, P, f, Q, R i
	var T, V, W, l, X, Y, Z, aa, ab, ac, ad, ae, q, af, r, d i
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, s, ar, as, t, at i
	var au, av, aw, ax, w, ay, az, x, aA, y, aB, z, aC, aD, n, A i
	var C, aE, aF, aG, aH, aI, aJ, aK, aL, g, aM, aN, aO, aP, aQ, aR i
	var aS, aT, D, aU, aV j
	_ = ab
	E = m.G0
	c = E - 1088
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 264, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	aS = *J(p.Add(a, v(u(o))+8))
	h = Fn54287(m, H, K, aS)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1084, 4))) = 9359
	*I(p.Add(a, v(u(c))+1080)) = 508076
	aT = *J(p.Add(a, v(u(c))+1080))
	*J(p.Add(a, v(u(c))+8)) = aT
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, N, c+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = *I(p.Add(a, v(u(l0))+20))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 62, 1))))
	if Q&16 == 0 {
		goto e
	}
	Fn53913(m, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 413, 1))) = b(T)
	V = *I(p.Add(a, v(u(f))+60))
	*I(p.Add(a, v(u(f))+60)) = V | 2097152
e:
	W = 0
	l = *I(p.Add(a, k[54]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), u(W))
	X = base.AtomicLoad32_8u(m, l, i(28))
	if X != 1 {
		goto f
	}
	Y = 0
	base.AtomicStore32_8(m, l, i(28), Y)
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn57688(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = 0
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = ac + 1
f:
	ad = *I(p.Add(a, v(u(l0))+20))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	q = 0
	Fn53890(m, ae, q, q)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1072)), 0, 4))) = r
	D = 0
	*J(p.Add(a, v(u(c))+1064)) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(c+1056)), 0, 4))) = r
	*J(p.Add(a, v(u(c))+1048)) = D
	d = Fn9646(m, c+528, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn54115(m, d, c+1064, c+1048)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto g
	}
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < am {
		goto h
	}
	an = *I(p.Add(a, u(d)))
	ao = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, an, ao&2147483647)
	a = m.M
h:
	ap = *I(p.Add(a, v(u(c))+1064))
	aq = i(*S(p.Add(a, v(u(c))+1075)))
	if aq < 0 {
		goto i
	}
	s = c + 1064
j:
	ar = *I(p.Add(a, v(u(c))+1048))
	as = i(*S(p.Add(a, v(u(c))+1059)))
	if as < 0 {
		goto k
	}
	t = c + 1048
l:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1500, 4)))
	au = Fn46534(m, e, 4, s, t, 0, at, 1, c+1044)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		g = 168
		goto c
	}
	aw = Fn56225(m, l0, l4, 0, c+528)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	w = 207
	if aw == 0 {
		g = w
		goto c
	}
	ay = Fn56225(m, l0, l4, 1, c+16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		g = w
		goto c
	}
	x = Fn52973(m, e, c+528, h, l3, l3, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if x != 0 {
		n = x
		goto d
	}
	y = Fn52973(m, e, c+16, c+528, l4, l4, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if y != 0 {
		n = y
		goto d
	}
	z = Fn52971(m, e, h, l3, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn56233(m, l0, base.B2i32(z != 0), h)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	n = z
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if A == 0 {
		g = n
		goto c
	}
	C = 0
	Fn53890(m, A, C, C)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = 0
	g = n
c:
	aM = i(*S(p.Add(a, v(u(c))+1059)))
	if -1 < aM {
		goto m
	}
	aN = *I(p.Add(a, v(u(c))+1048))
	aO = *I(p.Add(a, v(u(c))+1056))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
m:
	aP = i(*S(p.Add(a, v(u(c))+1075)))
	if -1 < aP {
		goto n
	}
	aQ = *I(p.Add(a, v(u(c))+1064))
	aR = *I(p.Add(a, v(u(c))+1072))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
n:
	m.G0 = c + 1088
	return g
b:
	return 0
a:
	aF = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1059, 1))))
	if -1 < aG {
		goto o
	}
	aH = *I(p.Add(a, v(u(c))+1048))
	aI = *I(p.Add(a, v(u(c))+1056))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
o:
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1075, 1))))
	if -1 < aJ {
		goto p
	}
	aK = *I(p.Add(a, v(u(c))+1064))
	aL = *I(p.Add(a, v(u(c))+1072))
	Fn9018(m, aK, aL&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto b
g:
	ai = i(m.ExcTag)
	aU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aj {
		goto q
	}
	ak = *I(p.Add(a, u(d)))
	al = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ak, al&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(aU)
		m.ExcPending = 1
	}
	goto a
i:
	s = ap
	goto j
k:
	t = ar
	goto l
}
func Fn56331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ac, c, ad, d, g, x, ae, k, y, z, A, C, af, ag, D i
	var E, l, F, n, G, K, o, L, N, ah, ai, aj, O, ak, al, am i
	var P, e, q, an, ao, Q, ap, aq, R, S, ar, r, as, T, at, au i
	var av, aw, U, V, ax, ay, W, az, aA, aB, X, Y, aC, aD, aE, aF i
	var s, aG, t, aH, Z, aI, f, aa, aJ, aK i
	var ab, aL j
	_, _ = al, aD
	w = 0
	ac = m.G0
	c = ac - 400
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = w
	ab = 0
	*J(p.Add(a, v(u(c))+388)) = ab
	*I(p.Add(a, v(u(c))+384)) = w
	*J(p.Add(a, v(u(c))+376)) = ab
	Fn56332(m, l0, l1, l2, c+388, c+376)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(c))+388))
	g = *I(p.Add(a, v(u(c))+392))
	if d != g {
		goto b
	}
	x = *I(p.Add(a, v(u(c))+376))
	ae = *I(p.Add(a, v(u(c))+380))
	if x != ae {
		goto b
	}
	f = x
	aa = 1
g:
	if f == 0 {
		goto h
	}
	aJ = *I(p.Add(a, v(u(c))+384))
	Fn9018(m, f, aJ-f)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	aK = *I(p.Add(a, v(u(c))+396))
	Fn9018(m, d, aK-d)
	a = m.M
i:
	m.G0 = c + 400
	return aa
c:
	aI = *I(p.Add(a, v(u(c))+376))
	f = aI
	aa = Z
	goto g
d:
	Z = 0
	goto c
a:
	aF = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 376, 4)))
	if s == 0 {
		goto j
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 384, 4)))
	Fn9018(m, s, aG-s)
	a = m.M
j:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 388, 4)))
	if t == 0 {
		goto k
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4)))
	Fn9018(m, t, aH-t)
	a = m.M
k:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	return 0
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 100, 4)))
	y = c + 372
	z = *I(p.Add(a, v(u(l3))+48))
	A = i(u(z)>>1) & 15
	if A == 0 {
		goto e
	}
	C = i(512) << (uint(A) % 32) & 130048
	af = *I(p.Add(a, base.MemoryEA(m, 0, 18514668, 4)))
	if u(af&131071) <= u(C) {
		goto e
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	D = C - i(u(ag)>>9)&2046
	E = 121
	if E < D {
		goto l
	}
	l = E
m:
	F = l + -122
	if u(l+-121) < u(F) {
		goto n
	}
	n = F
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = n
	L = i(u(n) >> 1)
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+368)), 0, 4))) = L
	N = *I(p.Add(a, v(u(c))+372))
	ah = *I(p.Add(a, v(u(c))+368))
	ai = Fn53936(m, l3, k, N, ah, c+364)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto q
	}
	O = Fn56333(m, c+212, l3+20, c+364, c+372)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = 11150416
	al = Fn59015(m, O)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
e:
	G = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if z&1 != 0 {
		goto r
	}
	K = -137
s:
	if G == 65536 {
		goto t
	}
	o = i(u(G+K) >> 1)
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = o
	L = o
	goto p
l:
	l = D
	goto m
n:
	n = 0
	goto o
r:
	K = -132
	goto s
t:
	o = 16383
	goto u
q:
	P = c + 162
	e = d
v:
	if e == g {
		Z = 1
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 132, 4)))
	if an == 0 {
		goto w
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 136, 1))))
	if ao != 1 {
		goto f
	}
w:
	Q = 0
	*I(p.Add(a, v(u(c))+208)) = Q
	Fn54170(m, Q, l3, q, c+204, c+200, c+196)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = 65535
	*H(p.Add(a, v(u(c))+192)) = h(aq)
	*I(p.Add(a, v(u(c))+188)) = -1
	R = 0
	*I(p.Add(a, v(u(c))+172)) = R
	S = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+176)) = S
	ar = i(*B(p.Add(a, v(u(c))+183)))
	r = *I(p.Add(a, v(u(c))+200))
	as = *I(p.Add(a, v(u(c))+204))
	T = ar<<24 | r&255 | as<<8&16776960
	*I(p.Add(a, v(u(c))+180)) = T
	if u(r) < 6 {
		goto x
	}
	if 1 < u(r+-12) {
		U = T
		V = R
		goto y
	}
x:
	Fn52803(m, i(u(S)>>16)&32767, c+168, c+164)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, v(u(c))+164))
	av = *I(p.Add(a, v(u(c))+168))
	aw = *I(p.Add(a, v(u(c))+180))
	U = aw
	V = (au*5 + av) << 24 & 520093696
y:
	*I(p.Add(a, v(u(c))+180)) = U&-520093697 | V
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	ay = ax & 128
	*B(p.Add(a, u(P))) = b(ay)
	W = 0
	*H(p.Add(a, v(u(c))+160)) = h(W)
	*I(p.Add(a, v(u(c))+156)) = W
	*I(p.Add(a, v(u(c))+152)) = c + 172
	Fn53934(m, l3, k, c+152, c+208)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, v(u(c))+364))
	aB = *I(p.Add(a, v(u(c))+208))
	X = aA + aB
	*I(p.Add(a, v(u(c))+364)) = X
	if u(X) <= u(N) {
		goto f
	}
	*I(p.Add(a, v(u(c))+172)) = (g - d) >> 2
	Y = Fn56334(m, c, c+172, l3+20, c+364, c+372)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = 11150416
	aD = Fn59015(m, Y)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto d
f:
	e = e + 4
	goto v
}
func Fn56336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ac, c, ad, d, g, x, ae, k, y, z, A, C, af, ag, D i
	var E, l, F, n, G, K, o, L, N, ah, ai, aj, O, ak, al, am i
	var P, e, q, an, ao, Q, ap, aq, R, S, ar, r, as, T, at, au i
	var av, aw, U, V, ax, ay, W, az, aA, aB, X, Y, aC, aD, aE, aF i
	var s, aG, t, aH, Z, aI, f, aa, aJ, aK i
	var ab, aL j
	_, _ = al, aD
	w = 0
	ac = m.G0
	c = ac - 400
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = w
	ab = 0
	*J(p.Add(a, v(u(c))+388)) = ab
	*I(p.Add(a, v(u(c))+384)) = w
	*J(p.Add(a, v(u(c))+376)) = ab
	Fn56332(m, l0, l1, l2, c+388, c+376)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(c))+388))
	g = *I(p.Add(a, v(u(c))+392))
	if d != g {
		goto b
	}
	x = *I(p.Add(a, v(u(c))+376))
	ae = *I(p.Add(a, v(u(c))+380))
	if x != ae {
		goto b
	}
	f = x
	aa = 1
g:
	if f == 0 {
		goto h
	}
	aJ = *I(p.Add(a, v(u(c))+384))
	Fn9018(m, f, aJ-f)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	aK = *I(p.Add(a, v(u(c))+396))
	Fn9018(m, d, aK-d)
	a = m.M
i:
	m.G0 = c + 400
	return aa
c:
	aI = *I(p.Add(a, v(u(c))+376))
	f = aI
	aa = Z
	goto g
d:
	Z = 0
	goto c
a:
	aF = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 376, 4)))
	if s == 0 {
		goto j
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 384, 4)))
	Fn9018(m, s, aG-s)
	a = m.M
j:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 388, 4)))
	if t == 0 {
		goto k
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4)))
	Fn9018(m, t, aH-t)
	a = m.M
k:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	return 0
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 100, 4)))
	y = c + 372
	z = *I(p.Add(a, v(u(l3))+48))
	A = i(u(z)>>1) & 15
	if A == 0 {
		goto e
	}
	C = i(512) << (uint(A) % 32) & 130048
	af = *I(p.Add(a, base.MemoryEA(m, 0, 18514668, 4)))
	if u(af&131071) <= u(C) {
		goto e
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	D = C - i(u(ag)>>9)&2046
	E = 121
	if E < D {
		goto l
	}
	l = E
m:
	F = l + -122
	if u(l+-121) < u(F) {
		goto n
	}
	n = F
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = n
	L = i(u(n) >> 1)
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+368)), 0, 4))) = L
	N = *I(p.Add(a, v(u(c))+372))
	ah = *I(p.Add(a, v(u(c))+368))
	ai = Fn53936(m, l3, k, N, ah, c+364)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto q
	}
	O = Fn56333(m, c+212, l3+20, c+364, c+372)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = 11150416
	al = Fn59015(m, O)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
e:
	G = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if z&1 != 0 {
		goto r
	}
	K = -137
s:
	if G == 65536 {
		goto t
	}
	o = i(u(G+K) >> 1)
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = o
	L = o
	goto p
l:
	l = D
	goto m
n:
	n = 0
	goto o
r:
	K = -132
	goto s
t:
	o = 16383
	goto u
q:
	P = c + 162
	e = d
v:
	if e == g {
		Z = 1
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 132, 4)))
	if an == 0 {
		goto w
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 136, 1))))
	if ao != 1 {
		goto f
	}
w:
	Q = 0
	*I(p.Add(a, v(u(c))+208)) = Q
	Fn54170(m, Q, l3, q, c+204, c+200, c+196)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = 65535
	*H(p.Add(a, v(u(c))+192)) = h(aq)
	*I(p.Add(a, v(u(c))+188)) = -1
	R = 0
	*I(p.Add(a, v(u(c))+172)) = R
	S = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+176)) = S
	ar = i(*B(p.Add(a, v(u(c))+183)))
	r = *I(p.Add(a, v(u(c))+200))
	as = *I(p.Add(a, v(u(c))+204))
	T = ar<<24 | r&255 | as<<8&16776960
	*I(p.Add(a, v(u(c))+180)) = T
	if u(r) < 6 {
		goto x
	}
	if 1 < u(r+-12) {
		U = T
		V = R
		goto y
	}
x:
	Fn52803(m, i(u(S)>>16)&32767, c+168, c+164)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, v(u(c))+164))
	av = *I(p.Add(a, v(u(c))+168))
	aw = *I(p.Add(a, v(u(c))+180))
	U = aw
	V = (au*5 + av) << 24 & 520093696
y:
	*I(p.Add(a, v(u(c))+180)) = U&-520093697 | V
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	ay = ax & 128
	*B(p.Add(a, u(P))) = b(ay)
	W = 0
	*H(p.Add(a, v(u(c))+160)) = h(W)
	*I(p.Add(a, v(u(c))+156)) = W
	*I(p.Add(a, v(u(c))+152)) = c + 172
	Fn53934(m, l3, k, c+152, c+208)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, v(u(c))+364))
	aB = *I(p.Add(a, v(u(c))+208))
	X = aA + aB
	*I(p.Add(a, v(u(c))+364)) = X
	if u(X) <= u(N) {
		goto f
	}
	*I(p.Add(a, v(u(c))+172)) = (g - d) >> 2
	Y = Fn56334(m, c, c+172, l3+20, c+364, c+372)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = 11150416
	aD = Fn59015(m, Y)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto d
f:
	e = e + 4
	goto v
}
func Fn57667(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, c, A, d, C, h, D, E, F, G, H, K, L, N, l, O i
	var n, P, Q, R, S, o, e, T, V, q, W, X, Y, r, Z, aa i
	var ab, ac, s, ad, ae, af, t, f, ag, w, ah, ai, aj, ak, al, am i
	var x, g, an, y, ao, ap, aq, ar, as i
	var at j
	_, _, _, _, _, _, _, _, _ = E, L, R, T, ab, ah, aj, al, ar
	z = m.G0
	c = z - 336
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 328, 4))) = 0
	A = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18424872, 4)))
	if d == A {
		goto d
	}
	base.MemoryFill(m, c+224, i(0), i(100))
	e = d
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = e
	*I(p.Add(a, v(u(c))+40)) = e
	*I(p.Add(a, v(u(c))+36)) = 18424880
	*I(p.Add(a, v(u(c))+32)) = 11179328
	T = Fn9423(m, c+224, 100, 51181, c+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = 0
	W = *I(p.Add(a, k[56]))
	X = Fn52325(m, W, c+224, q, l1, c+332, c+328, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 1 {
		goto b
	}
	r = *I(p.Add(a, v(u(c))+328))
	if r == 0 {
		goto f
	}
	Fn9058(m, r)
	a = m.M
	*I(p.Add(a, v(u(c))+328)) = 0
f:
	Z = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(c))+16)) = 11179328
	aa = *I(p.Add(a, k[57]))
	*I(p.Add(a, v(u(c))+20)) = aa
	*I(p.Add(a, v(u(c))+24)) = Z
	ab = Fn9423(m, c+224, 100, 51146, c+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	s = 0
	ad = *I(p.Add(a, k[56]))
	ae = Fn52325(m, ad, c+224, s, l1, c+332, c+328, s)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	t = ae
g:
	if t != -1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
	f = Fn52838(m, c+64, 1, 12661)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150416
	w = f + 4
	ah = Fn9639(m, w, 321307, 46)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn9639(m, w, 1337197, 23)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn59015(m, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	x = *I(p.Add(a, v(u(c))+328))
	if x == 0 {
		goto h
	}
	Fn9058(m, x)
	a = m.M
	*I(p.Add(a, v(u(c))+328)) = 0
h:
	if d != 0 {
		goto c
	}
	g = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(18405580), 4))), u(g))
	an = base.AtomicLoad32_8u(m, g, i(18405608))
	if an != 1 {
		goto c
	}
	y = 0
	base.AtomicStore32_8(m, y, i(18405608), y)
	ao = *I(p.Add(a, k[58]))
	Fn57688(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	ar = 0
	as = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = as + 1
c:
	m.G0 = c + 336
	return
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*I(p.Add(a, v(u(c))+220)) = 348
	*I(p.Add(a, v(u(c))+216)) = 517944
	at = *J(p.Add(a, v(u(c))+216))
	*J(p.Add(a, v(u(c))+56)) = at
	Fn52839(m, 18405580, c+56)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = *I(p.Add(a, k[55]))
	base.MemoryFill(m, c+224, i(0), i(100))
	if h != 0 {
		e = h
		goto e
	}
	D = 0
	*B(p.Add(a, base.MemoryEA(m, 0, 18424916, 1))) = b(D)
	base.MemoryCopy(m, i(18424880), i(17711136), i(36))
	*I(p.Add(a, v(u(c))+4)) = 18424880
	*I(p.Add(a, u(c))) = 11179328
	E = Fn9423(m, c+224, 100, 1075677, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	H = *I(p.Add(a, k[59]))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	L = m.T0[K].(func(*base.Module, i, i, i, i) i)(m, c+224, G, 11179338, 32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = 0
	O = *I(p.Add(a, k[56]))
	n = Fn52325(m, O, c+224, l, l1, c+332, c+328, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if n < 0 {
		t = n
		goto g
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if Q == 0 {
		goto b
	}
	R = 0
	S = *I(p.Add(a, k[55]))
	o = S + 1
	*I(p.Add(a, k[55])) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = o
	goto b
i:
	return
}
func Fn57793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, E, l, F, at, G, H, K, n, L, N, o, d, au, O, av i
	var g, P, Q, q, aw, R, S, r, ax, ay, s, az, t, w, T, x i
	var U, aA, V, aB, y, W, c, X, Y, Z, aa, ab, z, ac, ad, ae i
	var af, ag, e, A, aC, ah, ai, C, aD, aj, ak, al, am, h, D, aE i
	var aF, j, an, ao, f, aG, aH, ap, aI, aq, ar, aJ, aK, aL, as, aM i
	var aN, aO, aP i
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = l1
	*I(p.Add(a, v(u(l0))+36)) = 1
	if l1 == k {
		H = k
		goto e
	}
	E = k
	l = l1
f:
	F = E + 1
	Fn57794(m, l)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if G != 0 {
		E = F
		l = G
		goto f
	}
	H = F
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = H
	K = *I(p.Add(a, v(u(l0))+40))
	if K != 14862364 {
		c = K
		goto c
	}
	n = 0
	*I(p.Add(a, v(u(l0))+40)) = n
	L = *I(p.Add(a, v(u(l0))+48))
	if L == n {
		c = n
		goto c
	}
	N = 0
	o = L
g:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 80, 4)))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 49, 1))))
	if au&128 != 0 {
		goto h
	}
	O = 65533
i:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	if (O+i(u(av)>>10)&1023)&65535 == 0 {
		y = N
		goto j
	}
	g = 0
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	if g == 0 {
		r = P
		goto l
	}
	Q = g
	q = P
m:
	aw = Fn9478(m, q)
	a = m.M
	R = q + aw + 1
	S = Q + -1
	if S != 0 {
		Q = S
		q = R
		goto m
	}
	r = R
l:
	ax = *I(p.Add(a, base.MemoryEA(m, 0, 18425300, 4)))
	ay = Fn9478(m, r)
	a = m.M
	s = Fn57869(m, ax, r, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = 0
	t = *I(p.Add(a, v(u(l0))+40))
	if t != 0 {
		goto n
	}
	x = s
o:
	*I(p.Add(a, v(u(l0))+40)) = x
	U = g + 1
	aA = i(*B(p.Add(a, v(u(d))+49)))
	if aA&128 != 0 {
		goto p
	}
	V = 65533
q:
	aB = *I(p.Add(a, v(u(d))+52))
	if u(U) < u((V+i(u(aB)>>10)&1023)&65535) {
		g = U
		goto k
	}
	y = x
j:
	W = *I(p.Add(a, v(u(o))+8))
	if W != 0 {
		N = y
		o = W
		goto g
	}
	c = y
c:
	X = *I(p.Add(a, v(u(l0))+44))
	if X == 0 {
		goto r
	}
	Y = X
	Z = 0
s:
	aa = Z + 1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	if ab != 0 {
		Y = ab
		Z = aa
		goto s
	}
	z = 0
	if c == z {
		ag = z
		goto t
	}
	ac = z
	ad = c
u:
	ae = ac + 1
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	if af != 0 {
		ac = ae
		ad = af
		goto u
	}
	ag = ae
t:
	if ag != aa {
		goto v
	}
r:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8))) = 0
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 4))) = e
	if c == e {
		f = e
		goto b
	}
	A = c
w:
	Fn57795(m, l1, A)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	if ah != 0 {
		A = ah
		goto w
	}
	ai = *I(p.Add(a, v(u(l0))+40))
	if ai == 0 {
		f = e
		goto b
	}
	C = ai
x:
	Fn57792(m, l0, C)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	if aj != 0 {
		C = aj
		goto x
	}
	ak = *I(p.Add(a, v(u(l0))+40))
	if ak == 0 {
		f = e
		goto b
	}
	al = 0
	am = al
	h = ak
	D = al
y:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if aE != 16 {
		j = D
		goto z
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	j = D + base.B2i32(aF == 5)
z:
	an = am + 1
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if ao != 0 {
		am = an
		h = ao
		D = j
		goto y
	}
	if j != 0 {
		goto A
	}
	f = 0
b:
	*I(p.Add(a, v(u(l0))+72)) = l2
	*B(p.Add(a, v(u(l0))+88)) = b(f)
	if l2 == 0 {
		goto B
	}
	Fn57795(m, l1, l2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn57792(m, l0, l2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
B:
	if l3 == 0 {
		goto C
	}
	if l4 != 0 {
		goto D
	}
	ap = 0
	*B(p.Add(a, v(u(l0))+80)) = b(ap)
	*I(p.Add(a, v(u(l0))+56)) = 3
	aI = 1
	*B(p.Add(a, v(u(l0))+53)) = b(aI)
	*I(p.Add(a, v(u(l0))+76)) = ap
d:
	*I(p.Add(a, v(u(l0))+84)) = l5
	if l5 == 0 {
		goto E
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 36, 4)))
	Fn57795(m, l1, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
E:
	as = 0
	*I(p.Add(a, v(u(l0))+92)) = as
	*B(p.Add(a, v(u(l0))+90)) = b(as)
	Fn57835(m, l0)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		return l0
	}
a:
	return 0
h:
	O = 65534
	goto i
n:
	w = t
F:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if T != 0 {
		w = T
		goto F
	}
	*I(p.Add(a, v(u(w))+8)) = s
	x = t
	goto o
p:
	V = 65534
	goto q
D:
	Fn58989(m, 473040, 506371, 887)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn58989(m, 159947, 506371, 838)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn58989(m, 1415033, 506371, 869)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if an != j {
		goto G
	}
	f = 1
	goto b
C:
	*I(p.Add(a, v(u(l0))+56)) = 2
	aq = 0
	*B(p.Add(a, v(u(l0))+53)) = b(aq)
	if l4 != aq {
		ar = 0
		*I(p.Add(a, v(u(l0))+76)) = ar
		*B(p.Add(a, v(u(l0))+80)) = b(ar)
		goto d
	}
	aJ = 1
	*B(p.Add(a, v(u(l0))+80)) = b(aJ)
	goto d
}
func Fn57962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var at, au, G, av, J, aw, K, c, L, ax, ay, N, az, j, k, l i
	var O, P, aA, Q, R, f, d, S, T, aB, U, V, g, aC, W, X i
	var aD, Y, Z, n, o, aa, ab, q, r, s, t, aE, ac, aF, aG, w i
	var x, y, ad, aH, ae, aI, af, ag, aJ, aK, ah, ai, aL, aM, aN, e i
	var z, aj, A, aO, C, D, E, ak, al, aP, am, an, F, ao, aQ, ap i
	var aq, aR, aS, ar, as, aT, aU, h, aV i
	if l0 == 0 {
		c = l3
		goto c
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if at&4 == 0 {
		c = l3
		goto c
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	G = au + l3*12
	av = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 16, 4)))
	aw = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 2))))
	if aw&4095 != 0 {
		goto g
	}
	K = J & 32767
h:
	c = K
c:
	if l5 != -1 {
		goto i
	}
	L = l2 + 8
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(L+c<<2+4)), 0, 4)))
	if ax < 0 {
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if ay <= -1 {
		goto j
	}
	N = l1 + -6
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	j = az & 64
	k = 0
	if c == k {
		f = k
		goto d
	}
	if j == 0 {
		f = k
		goto d
	}
	l = l2 + 12
	O = c
	P = 0
k:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Q = i(u(aA)>>28)&1 + P
	R = O + -1
	if R != 0 {
		l = l + 4
		O = R
		P = Q
		goto k
	}
	f = Q
d:
	d = c - f
	S = 1
	T = l1 + -3
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	U = aB & S
	if c != f {
		goto l
	}
	if j != 0 {
		goto m
	}
	V = -6
n:
	q = S
	r = 0
	s = V
	t = l1
o:
	if U == 0 {
		goto p
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+(s-q))), 0, 1))))
	w = aE & 127
	x = r
	y = t
e:
	ad = w - x
	if ad == 0 {
		goto q
	}
	base.MemoryFill(m, y, i(0), ad)
q:
	aH = i(*B(p.Add(a, u(N))))
	ae = aH & 64
	aI = i(*B(p.Add(a, u(T))))
	if aI&1 == 0 {
		goto r
	}
	if ae != 0 {
		goto s
	}
	af = -7
t:
	ag = l1 + (af - d)
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	aK = aJ | 128
	*B(p.Add(a, u(ag))) = b(aK)
	return
g:
	K = i(u(J) >> 16)
	goto h
j:
	Fn58989(m, 1417453, 340853, 245)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	if c != 0 {
		goto v
	}
	e = 0
w:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2+c<<2+12)), 0, 4)))
	if -1 < z {
		goto x
	}
	A = l1 + e
y:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-6)), 0, 1))))
	C = aO & 64
	D = 0
	if c == D {
		F = D
		goto f
	}
	if C == 0 {
		F = D
		goto f
	}
	E = l2 + 12
	ak = c
	al = 0
z:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	am = i(u(aP)>>28)&1 + al
	an = ak + -1
	if an != 0 {
		E = E + 4
		ak = an
		al = am
		goto z
	}
	F = am
f:
	ao = c - F
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-3)), 0, 1))))
	if aQ&1 == 0 {
		goto A
	}
	if C != 0 {
		goto B
	}
	ap = -7
C:
	aq = l1 + (ap - ao)
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	aS = aR & 127
	*B(p.Add(a, u(aq))) = b(aS)
	h = A
b:
	if l5 == 0 {
		goto a
	}
	base.MemoryCopy(m, h, l4, l5)
	goto a
l:
	if j != 0 {
		goto D
	}
	g = -6
E:
	if U == 0 {
		goto F
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+(g-d))), 0, 1))))
	W = aC & 127
	n = W
	o = l1 + W
G:
	aa = 0
	ab = d + 1
	if ab == aa {
		w = aa
		x = n
		y = o
		goto e
	}
	q = ab
	r = n
	s = g
	t = o
	goto o
m:
	V = -7
	goto n
D:
	g = -7
	goto E
F:
	X = l1 + (g - d<<1)
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	Y = aD << 8 & 16128
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 1, 1))))
	n = Y | Z
	o = l1 + Y + Z
	goto G
p:
	ac = l1 + (s - q<<1)
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 1, 1))))
	w = aF<<8&16128 | aG
	x = r
	y = t
	goto e
r:
	if ae != 0 {
		goto H
	}
	ah = -6
I:
	ai = l1 + (ah - d<<1) + -2
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	aM = aL | 128
	*B(p.Add(a, u(ai))) = b(aM)
	return
s:
	af = -8
	goto t
H:
	ah = -7
	goto I
v:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l2+c<<2)), 8, 4)))
	e = aN & 268435455
	goto w
x:
	if z&805306368 != 0 {
		h = l1 + e
		goto b
	}
	aj = l1 + e
	if z&268435455-e != -1 {
		h = aj
		goto b
	}
	A = aj
	goto y
A:
	if C != 0 {
		goto J
	}
	ar = -6
K:
	as = l1 + (ar - ao<<1) + -2
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	aU = aT & 127
	*B(p.Add(a, u(as))) = b(aU)
	h = A
	goto b
B:
	ap = -8
	goto C
J:
	ar = -7
	goto K
u:
	return
}
func Fn58087(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, ak, z, al, d, am, c, A, e, an, ao, C, ap, D, aq, E i
	var ar, as, at, g, F, au, q, G, av, H, K, r, s, h, L, N i
	var O, P, aw, ax, Q, k, R, S, T, U, V, W, ay, X, az, aA i
	var l, n, Y, o, aB, Z, aa, ab, ac, f, aC, t, ad, aD, ae, w i
	var af, x, ag, aE, y, ah, aF, aG, aH, aI, aJ, aK, aL i
	var ai j
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if aj != 78540783 {
		goto d
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 4)))
	if ak != 78540783 {
		goto e
	}
	z = 26423527
	*I(p.Add(a, v(u(l0))+256)) = z
	*I(p.Add(a, u(l0))) = z
	al = i(*B(p.Add(a, v(u(l0))+93)))
	if al == 1 {
		goto f
	}
	d = *I(p.Add(a, v(u(l0))+72))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 140, 4)))
	Fn9058(m, am)
	a = m.M
	c = 0
	*I(p.Add(a, v(u(d))+140)) = c
	ai = 0
	*J(p.Add(a, v(u(d))+96)) = ai
	*I(p.Add(a, v(u(d))+8)) = c
	*I(p.Add(a, u(d))) = c
	*B(p.Add(a, v(u(d))+92)) = b(c)
	*I(p.Add(a, v(u(d))+128)) = c
	A = 8
	*I(p.Add(a, v(u(d))+88)) = A
	e = *I(p.Add(a, v(u(l0))+76))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 140, 4)))
	Fn9058(m, an)
	a = m.M
	*J(p.Add(a, v(u(e))+96)) = ai
	*I(p.Add(a, v(u(e))+8)) = c
	*I(p.Add(a, u(e))) = c
	*I(p.Add(a, v(u(e))+140)) = c
	*B(p.Add(a, v(u(e))+92)) = b(c)
	*I(p.Add(a, v(u(e))+128)) = c
	*I(p.Add(a, v(u(e))+88)) = A
	ao = *I(p.Add(a, v(u(l0))+20))
	Fn9058(m, ao)
	a = m.M
	C = *I(p.Add(a, v(u(l0))+64))
	if C == c {
		goto g
	}
	Fn57884(m, C)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
g:
	D = *I(p.Add(a, v(u(l0))+80))
	if D == 0 {
		goto h
	}
	Fn57884(m, D)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
h:
	E = *I(p.Add(a, v(u(l0))+68))
	if E == 0 {
		goto i
	}
	Fn57884(m, E)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
i:
	as = *I(p.Add(a, v(u(l0))+184))
	if as == 0 {
		goto j
	}
	Fn58078(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
j:
	g = *I(p.Add(a, v(u(l0))+188))
	if g == 0 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	Fn59059(m, g)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	q = F
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	Fn59057(m, g, q)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if G != 0 {
		q = G
		goto k
	}
b:
	H = *I(p.Add(a, v(u(l0))+144))
	if H == 0 {
		goto l
	}
	K = H + -4
	r = 0
	s = K
m:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	L = 24
	N = 65280
	O = 8
	if h<<(uint(L)%32)|h&N<<(uint(O)%32)|(i(u(h)>>(uint(O)%32))&N|i(u(h)>>(uint(L)%32))) != 465765687 {
		goto n
	}
	P = s + 4
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0+144+r)), 0, 4)))
	if P != aw {
		goto o
	}
	ax = *I(p.Add(a, v(u(l0))+132))
	Q = P + ax
	k = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	R = 24
	S = 65280
	T = 8
	if k<<(uint(R)%32)|k&S<<(uint(T)%32)|(i(u(k)>>(uint(T)%32))&S|i(u(k)>>(uint(R)%32))) != 465765687 {
		goto p
	}
	U = 4
	V = r + U
	if V != 32 {
		r = V
		s = Q + U
		goto m
	}
	Fn9058(m, K)
	a = m.M
l:
	W = *I(p.Add(a, v(u(l0))+252))
	if W == 0 {
		goto q
	}
	Fn54401(m, W, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
q:
	X = *I(p.Add(a, v(u(l0))+4))
	if X == 0 {
		goto r
	}
	Fn53890(m, X, l1, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
r:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 4)))
	if aA == 0 {
		goto s
	}
	l = l0 + 308
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		goto t
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if Y == n {
		ac = n
		goto u
	}
	o = Y
v:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	Fn58135(m, aB)
	a = m.M
	Z = *I(p.Add(a, v(u(o))+8))
	if Z == 0 {
		goto w
	}
	Fn9058(m, Z)
	a = m.M
w:
	aa = *I(p.Add(a, v(u(o))+4))
	ab = *I(p.Add(a, u(l)))
	if aa != ab {
		o = aa
		goto v
	}
	ac = ab
u:
	Fn58089(m, ac)
	a = m.M
t:
	f = *I(p.Add(a, u(l)))
	if f == 0 {
		goto x
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if aC == 0 {
		goto c
	}
	*I(p.Add(a, v(u(f))+8)) = 0
	t = *I(p.Add(a, v(u(f))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aD = *I(p.Add(a, u(f)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4))) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = ad
	if t == f {
		goto c
	}
	w = t
y:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	Fn9018(m, w, 12)
	a = m.M
	if af != f {
		w = af
		goto y
	}
c:
	Fn9058(m, f)
	a = m.M
x:
	*I(p.Add(a, u(l))) = 0
s:
	x = *I(p.Add(a, v(u(l0))+24))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	Fn59059(m, x)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if ag == 0 {
		goto z
	}
	y = ag
A:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	Fn59057(m, x, y)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if ah != 0 {
		y = ah
		goto A
	}
z:
	return
p:
	Fn58989(m, 842134, 511683, 989)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn58989(m, 558771, 511683, 985)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn58989(m, 842171, 511683, 981)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1469806, 511683, 948)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 978450, 511683, 941)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 978406, 511683, 940)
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
}
func Fn58923(m *base.Module, l0 int32) int32 {
	a := m.M
	var aX, g, aY, h, d, l, ac, z, A, B, ad, ae, af, ag, ah, x i
	var ai, aZ, r, aj, s, a0, ak, al, am, C, an, e, D, a1, ao, ap i
	var aq, ar, as, E, F, G, H, K, at, L, au, N, av, aw, ax, ay i
	var az, a2, q, n, o, aA, O, P, Q, aB, aC, aD, aE, aF, y, aG i
	var a3, t, aH, w, a4, aI, aJ, aK, R, aL, f, S, a5, aM, aN, aO i
	var aP, aQ, T, V, W, X, Y, aR, Z, aS, aa, aT, aU, aV, b, c i
	var ab, a6, a7, a8, a9, ba, bb, bc, aW i
	var bd j
	_, _, _ = a0, a4, bb
	aX = m.G0
	g = aX - 16
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = 389
	*I(p.Add(a, v(u(g))+8)) = 503479
	bd = *J(p.Add(a, v(u(g))+8))
	*J(p.Add(a, u(g))) = bd
	Fn52839(m, l0+32, g)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h == d {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ac = 2
	z = (d - h) >> (uint(ac) % 32)
	if z < ac {
		b = d
		c = l
		goto a
	}
	A = 0
	B = h
d:
	ad = 1
	ae = A << (uint(ad) % 32)
	af = ae | ad
	ag = 2
	ah = B + A<<(uint(ag)%32)
	x = ah + 4
	ai = ae + ag
	if ai < z {
		goto e
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	C = af
	an = aZ
	e = x
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4))) = an
	if C <= i(u(z+-2)>>1) {
		A = C
		B = e
		goto d
	}
	D = d + -4
	if e != D {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = l
	b = d
	c = l
a:
	*I(p.Add(a, v(u(l0))+20)) = b + -4
	ab = c
h:
	a6 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(32), 4))), u(a6))
	a7 = base.AtomicLoad32_8u(m, l0, i(60))
	if a7 != 1 {
		goto i
	}
	a8 = 0
	base.AtomicStore32_8(m, l0, i(60), a8)
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn57688(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	bb = 0
	bc = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = bc + 1
i:
	m.G0 = g + 16
	if ab != 0 {
		goto j
	}
	aW = 0
k:
	return aW
b:
	return 0
c:
	ay = *I(p.Add(a, v(u(l0))+12))
	az = *I(p.Add(a, u(l0)))
	if u(az) <= u(ay) {
		ab = 0
		goto h
	}
	Fn58925(m, l0, (az-ay)>>9)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+16))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	o = *I(p.Add(a, v(u(l0))+20))
	aA = 2
	O = (o - q) >> (uint(aA) % 32)
	if O < aA {
		b = o
		c = n
		goto a
	}
	P = 0
	Q = q
l:
	aB = 1
	aC = P << (uint(aB) % 32)
	aD = aC | aB
	aE = 2
	aF = Q + P<<(uint(aE)%32)
	y = aF + 4
	aG = aC + aE
	if aG < O {
		goto m
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	R = aD
	aL = a3
	f = y
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = aL
	if R <= i(u(O+-2)>>1) {
		P = R
		Q = f
		goto l
	}
	S = o + -4
	if f != S {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = n
	b = o
	c = n
	goto a
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aj = ah + 8
	s = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	a0 = base.B2i32(u(s) < u(r))
	if u(s) < u(r) {
		goto p
	}
	ak = af
q:
	if u(s) < u(r) {
		goto r
	}
	al = x
s:
	if u(s) < u(r) {
		goto t
	}
	am = r
u:
	C = ak
	an = am
	e = al
	goto f
p:
	ak = ai
	goto q
r:
	al = aj
	goto s
t:
	am = s
	goto u
g:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = a1
	*I(p.Add(a, u(D))) = l
	ao = 2
	ap = (e - h + 4) >> (uint(ao) % 32)
	if ap < ao {
		b = d
		c = l
		goto a
	}
	aq = i(u(ap+-2) >> 1)
	ar = h + aq<<2
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	E = *I(p.Add(a, u(e)))
	if u(as) <= u(E) {
		b = d
		c = l
		goto a
	}
	G = aq
	K = ar
	L = as
	N = e
	F = G
	H = K
	at = L
	au = N
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4))) = at
	if F == 0 {
		goto w
	}
	av = i(u(F+-1) >> 1)
	aw = h + av<<2
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	if u(E) < u(ax) {
		G = av
		K = aw
		L = ax
		N = H
		F = G
		H = K
		at = L
		au = N
		goto v
	}
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = E
	b = d
	c = l
	goto a
m:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aH = aF + 8
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	a4 = base.B2i32(u(w) < u(t))
	if u(w) < u(t) {
		goto x
	}
	aI = aD
y:
	if u(w) < u(t) {
		goto z
	}
	aJ = y
A:
	if u(w) < u(t) {
		goto B
	}
	aK = t
C:
	R = aI
	aL = aK
	f = aJ
	goto n
x:
	aI = aG
	goto y
z:
	aJ = aH
	goto A
B:
	aK = w
	goto C
o:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = a5
	*I(p.Add(a, u(S))) = n
	aM = 2
	aN = (f - q + 4) >> (uint(aM) % 32)
	if aN < aM {
		b = o
		c = n
		goto a
	}
	aO = i(u(aN+-2) >> 1)
	aP = q + aO<<2
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	T = *I(p.Add(a, u(f)))
	if u(aQ) <= u(T) {
		b = o
		c = n
		goto a
	}
	W = aO
	Y = aP
	Z = aQ
	aa = f
	V = W
	X = Y
	aR = Z
	aS = aa
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4))) = aR
	if V == 0 {
		goto E
	}
	aT = i(u(V+-1) >> 1)
	aU = q + aT<<2
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	if u(T) < u(aV) {
		W = aT
		Y = aU
		Z = aV
		aa = X
		V = W
		X = Y
		aR = Z
		aS = aa
		goto D
	}
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = T
	b = o
	c = n
	goto a
j:
	aW = ab + 8
	goto k
}
func Fn59460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, s, t, A, w, b, C, aa, e, ab, ac, ad, D, E, F, ae i
	var j, k, G, o, q, f, h, H, J, K, c, af, L, N, d, ag i
	var ah, ai, O, P, Q, aj, l, n, x, R, y, z, S, r, T, g i
	var U, ak, V, W, X, Y i
	if l2 == 0 {
		goto g
	}
	s = l2
	t = l1
h:
	A = s + 1
	if s < 5 {
		H = A
		J = t
		goto i
	}
	w = A
	b = t
j:
	C = i(u(w) >> 1)
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if aa <= l3 {
		goto k
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if 192 <= u(e) {
		goto l
	}
	j = e
	k = b + 2
a:
	f = C
	h = k + j
b:
	if 5 < f {
		w = f
		b = h
		goto j
	}
	H = f
	J = h
i:
	K = H + 1
	c = J
m:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if l3 != af {
		goto n
	}
	L = 1
	N = c + L
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if d&L == 0 {
		goto o
	}
	y = N
	z = 2
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = y
	return z
g:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	s = Z
	t = l1 + 1
	goto h
k:
	G = b + 2
	o = w - C
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if 192 <= u(q) {
		goto p
	}
	f = o
	h = G
	goto b
l:
	if !(239 < u(e)) {
		ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		j = e<<8 | ab + -49152
		k = b + 3
		goto a
	}
	if !(253 < u(e)) {
		ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
		j = e<<16 | ac<<8 | ad + -15728640
		k = b + 4
		goto a
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	E = i(*B(p.Add(a, v(u(b))+3)))
	F = i(*B(p.Add(a, v(u(b))+2)))
	if e == 254 {
		j = E<<8 | F<<16 | D
		k = b + 5
		goto a
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 1))))
	j = E<<16 | F<<24 | D<<8 | ae
	k = b + 6
	goto a
p:
	if !(239 < u(q)) {
		f = o
		h = b + 3
		goto b
	}
	if !(253 < u(q)) {
		f = o
		h = b + 4
		goto b
	}
	f = o
	h = G + q&1 + 3
	goto b
q:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if l3 != ak {
		goto r
	}
	V = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = g + V
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	if u(W) < 32 {
		Y = V
		goto f
	}
	return W&1 ^ 3
n:
	S = c + 2
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if 162 <= u(r) {
		goto s
	}
	g = S
d:
	U = K + -1
	if 2 < U {
		K = U
		c = g
		goto m
	}
	goto q
o:
	if 161 < u(d) {
		goto t
	}
	l = c + 2
	n = i(u(d)>>1) + -16
c:
	x = l + n
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if 32 <= u(R) {
		goto u
	}
	y = x
	z = 1
	goto e
t:
	if !(215 < u(d)) {
		ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
		l = c + 3
		n = d<<7 + ag + -20736
		goto c
	}
	if !(251 < u(d)) {
		ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
		ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
		l = c + 4
		n = d<<15 + ah<<8 | ai + -7077888
		goto c
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	P = i(*B(p.Add(a, v(u(c))+3)))
	Q = i(*B(p.Add(a, v(u(c))+2)))
	if d == 252 {
		l = c + 5
		n = P<<8 | Q<<16 | O
		goto c
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	l = c + 6
	n = P<<16 | Q<<24 | O<<8 | aj
	goto c
u:
	y = x
	z = R&1 ^ 3
	goto e
s:
	if !(215 < u(r)) {
		g = c + 3
		goto d
	}
	if !(251 < u(r)) {
		g = c + 4
		goto d
	}
	T = 1
	g = S + i(u(r)>>(uint(T)%32))&T + 3
	goto d
f:
	return Y
r:
	X = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = X
	Y = X
	goto f
}
func Fn60266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, av, aw, K, L, ax, ay, az, N, aA, O, P, Q, R, S, w i
	var e, aB, aC, b, c, aD, aE, U, V, W, X, k, z, aF, Y, aG i
	var Z, aH, A, g, l, aa, n, x, B, aI, aJ, aK, aL, C, o, ab i
	var aM, ac, aN, ad, ae, af, q, ag, D, E, F, ah, aO, aP, aQ, aR i
	var G, r, ai, aS, aj, aT, ak, J, al, am, an, h, s, d, ao, ap i
	var aq, y, j, ar, as, at, t, aU, au, aV, aW i
	_ = aF
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if f != l3 {
		goto h
	}
	av = Fn60258(m, l0, 65535)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto i
	}
	return 0
h:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if L == 0 {
		goto d
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if ax == 0 {
		goto d
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 36, 4)))
	N = m.T0[az].(func(*base.Module, i, i) i)(m, l1, f)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+44))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	if P < 1 {
		goto d
	}
	Q = 0
	R = O
	S = P
	w = Q
	e = Q
j:
	if S <= w {
		b = 0
		goto k
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB+w<<2)), 0, 4)))
	b = aC
k:
	c = i(*T(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 2))))
	if u(c) < 32 {
		j = e
		goto b
	}
	aD = base.B2i32(l3 <= f)
	if l3 <= f {
		goto l
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	X = c >> 5
	k = aE
	z = 0
m:
	aF = base.B2i32(c < 0)
	if c < 0 {
		goto n
	}
	Y = X
o:
	if u(Y) <= u(z) {
		A = 65535
		goto p
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if c&2 != 0 {
		goto q
	}
	Z = aG
r:
	aH = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z+z<<1)), 0, 2))))
	A = aH
p:
	if l3 <= f {
		goto s
	}
	if u(N) < u(A&65535) {
		t = e
		goto e
	}
s:
	if A&65535 != N {
		j = e
		goto b
	}
	if c < 0 {
		goto t
	}
	g = c >> 5
u:
	l = *I(p.Add(a, u(l2)))
	if l3 <= l {
		goto v
	}
	aa = l3 - l
	if aa < g {
		goto w
	}
	n = g
x:
	if n < 2 {
		h = c
		s = k
		d = n
		goto c
	}
	x = 1
	B = 2
y:
	aI = *I(p.Add(a, u(l1)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 36, 4)))
	aK = m.T0[aJ].(func(*base.Module, i, i) i)(m, l1, l+x)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(b))+8))
	o = i(*T(p.Add(a, v(u(b))+4)))
	if o < 0 {
		goto z
	}
	ab = o >> 5
A:
	if u(ab) <= u(x) {
		ad = 65535
		goto B
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if o&2 != 0 {
		goto C
	}
	ac = aM
D:
	aN = i(*H(p.Add(a, base.MemoryEA(m, v(u(ac+B)), 0, 2))))
	ad = aN
B:
	if aK != ad&65535 {
		am = o
		an = C
		goto f
	}
	ae = x + 1
	if n == ae {
		h = o
		s = C
		d = n
		goto c
	}
	x = ae
	B = B + 2
	goto y
i:
	if l4 != 0 {
		goto E
	}
	K = 2
F:
	return K
a:
	return 0
E:
	K = 1
	goto F
d:
	aV = Fn60195(m, l0, l1, l2, l3, l4)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	return aV
G:
	if t == 0 {
		goto d
	}
	aU = *I(p.Add(a, u(l2)))
	if f < l3 {
		goto H
	}
	au = 0 - t
I:
	*I(p.Add(a, u(l2))) = aU + au
	return 2
e:
	goto G
b:
	ar = w + 1
	as = *I(p.Add(a, v(u(l0))+44))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	if ar < at {
		R = as
		S = at
		w = ar
		e = j
		goto j
	}
	t = j
	goto e
l:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	V = c >> 5
	if c < 0 {
		goto J
	}
	W = V
K:
	X = V
	k = U
	z = W + -1
	goto m
J:
	W = U
	goto K
n:
	Y = k
	goto o
q:
	Z = b + 6
	goto r
t:
	g = k
	goto u
c:
	if l4 == 0 {
		goto g
	}
	ao = *I(p.Add(a, u(l2)))
	if f < l3 {
		goto L
	}
	ap = ao - l3
M:
	if d != ap {
		goto g
	}
	return 1
f:
	h = am
	s = an
	d = 0
	goto c
v:
	af = l - l3
	if af < g {
		goto N
	}
	q = g
O:
	if q < 2 {
		h = c
		s = k
		d = q
		goto c
	}
	ag = -1
	D = l + ag
	E = g + -2
	F = g<<1 + -4
	ah = q + ag
P:
	aO = *I(p.Add(a, u(l1)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 36, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, i) i)(m, l1, D)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(b))+8))
	r = i(*T(p.Add(a, v(u(b))+4)))
	if r < 0 {
		goto Q
	}
	ai = r >> 5
R:
	if u(ai) <= u(E) {
		ak = 65535
		goto S
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if r&2 != 0 {
		goto T
	}
	aj = aS
U:
	aT = i(*H(p.Add(a, base.MemoryEA(m, v(u(aj+F)), 0, 2))))
	ak = aT
S:
	if aQ != ak&65535 {
		am = r
		an = G
		goto f
	}
	J = -1
	al = ah + J
	if al == 0 {
		h = r
		s = G
		d = q
		goto c
	}
	D = D + J
	E = E + J
	F = F + -2
	ah = al
	goto P
w:
	n = aa
	goto x
z:
	ab = C
	goto A
C:
	ac = b + 6
	goto D
N:
	q = af
	goto O
Q:
	ai = G
	goto R
T:
	aj = b + 6
	goto U
g:
	if h < 0 {
		goto V
	}
	aq = h >> 5
W:
	if d != aq {
		j = e
		goto b
	}
	if e < d {
		goto X
	}
	y = e
Y:
	if aD == 0 {
		goto Z
	}
	j = y
	goto b
L:
	ap = l3 - ao
	goto M
V:
	aq = s
	goto W
X:
	y = d
	goto Y
Z:
	if d < e {
		t = y
		goto e
	}
	j = y
	goto b
H:
	au = t
	goto I
}
func Fn61196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var K, ao, c, L, ap, aq, ar, as, N, at, d, e, au, O, av, P i
	var h, aw, l, Q, R, s, t, w, x, T, y, ax, U, ay, V, az i
	var z, W, X, aA, aB, aC, aD, Y, Z, f, A, aE, aa, aF, C, aG i
	var ab, aH, aI, aJ, aK, D, aL, k, n, ac, aM, ad, g, ae, aN, aO i
	var af, ag, aP, o, ah, aQ, ai, aj, aR, q, aS, aT, aU, aV, E, F i
	var aW, ak, aX, al, G, aY, aZ, a0, a1, a2, am, a3, a4, a5, a6, a7 i
	var an, r i
	var J j
	K = 0
	ao = m.G0
	c = ao - 1136
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 412, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 4)))
	if ap+aq*68 != l1 {
		goto g
	}
	ar = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 563, 1))) = b(ar)
g:
	as = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 1))) = b(as)
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if -1 < N {
		d = K
		goto h
	}
	at = *I(p.Add(a, v(u(L))+300))
	d = at
h:
	if l5 == 0 {
		goto i
	}
	e = l3 + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1132, 4))) = e
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 1, 1))))
	O = N&255<<8&32512 | au
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 1))))
	if av&46 != 0 {
		goto j
	}
	P = -2
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 14, 2))))
	aw = base.I32_div_u_s(O+P, h)
	l = e + (aw+P)*h
	*I(p.Add(a, v(u(c))+8)) = l + h
	if h == 0 {
		f = l
		goto b
	}
	base.MemoryCopy(m, l4, l, h)
	f = l
b:
	A = -1
	if f == 0 {
		r = A
		goto c
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 1, 1))))
	aa = f - l3
	*B(p.Add(a, v(u(l3))+1)) = b(aa)
	aF = i(*B(p.Add(a, u(l3))))
	if d != 0 {
		goto k
	}
	C = 0
l:
	aG = i(u(aa+C) >> 8)
	*B(p.Add(a, u(l3))) = b(aG)
	ab = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = ab
	if d == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	aH = *I(p.Add(a, v(u(l0))+164))
	base.MemoryCopy(m, aH+2, ab-d, d)
d:
	J = Fn61136(m, l0, l1, 3)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if J == -1 {
		r = A
		goto c
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 1))))
	if aJ&40 != 0 {
		goto m
	}
	aK = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 14, 2))))
	q = aK
n:
	if q == 0 {
		goto o
	}
	base.MemoryCopy(m, l2, l4, q)
o:
	Fn61157(m, l0, l2+q, J)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	aU = m.T0[aT].(func(*base.Module, i, i, i, i) i)(m, l1, d, c+12, l4)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		r = A
		goto c
	}
	E = d + 2
	F = 0
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	ak = m.T0[aW].(func(*base.Module, i, i, i, i, i, i, i) i)(m, l1, d, F, F, F, l4, c+16)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	al = *I(p.Add(a, v(u(c))+12))
	G = l3 + aF<<8&32512 + aE - al
	if G == 0 {
		goto p
	}
	aY = *I(p.Add(a, v(u(l0))+164))
	base.MemoryCopy(m, aY+E+ak, al, G)
p:
	aZ = *I(p.Add(a, v(u(l0))+164))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	m.T0[a0].(func(*base.Module, i, i, i))(m, l1, aZ+E, c+16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, v(u(l0))+164))
	am = ak + E + G
	*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 1, 1))) = b(am)
	a3 = *I(p.Add(a, v(u(l0))+164))
	a4 = i(u(am+C) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 1))) = b(a4)
	a5 = *I(p.Add(a, v(u(l0))+164))
	a6 = Fn61134(m, l0, l1, J, 3, a5)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto q
	}
	an = 2
r:
	r = an
c:
	m.G0 = c + 1136
	return r
e:
	*I(p.Add(a, v(u(c))+8)) = Y
	f = Z
	goto b
i:
	aC = Fn61197(m, d, l1, l3, l4, c+1132, c+8)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	f = aC
	goto b
j:
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(Q)
	R = l3 + O + -2
	if !(u(e) < u(R)) {
		Y = e
		Z = Q
		goto e
	}
	t = 0
	x = e
	y = e
	s = t
	w = x
	T = y
s:
	if s == 0 {
		goto t
	}
	base.MemoryCopy(m, l4, c+16, s)
t:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	U = m.T0[ax].(func(*base.Module, i, i, i, i) i)(m, l1, 0, c+1132, c+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if U == 0 {
		goto u
	}
	V = *I(p.Add(a, v(u(c))+1132))
	if u(R) <= u(V) {
		Y = w
		Z = T
		goto e
	}
	t = U
	x = V
	y = w
	s = t
	w = x
	T = y
	goto s
u:
	az = *I(p.Add(a, u(l1)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 456, 4)))
	W = Fn9478(m, z)
	a = m.M
	if 64 < u(W) {
		goto v
	}
	X = z
w:
	*I(p.Add(a, u(c))) = X
	Fn52178(m, 126, 64, c)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		aB = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(aB+496)), 0, 4))) = 126
		f = 0
		goto b
	}
a:
	return 0
v:
	X = z + W + -64
	goto w
k:
	C = 32768
	goto l
m:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 1))))
	if aL != 0 {
		goto x
	}
	ai = D
	aj = l4
y:
	aR = i(*H(p.Add(a, base.MemoryEA(m, v(u(ai)), 16, 2))))
	q = aj - l4 + aR
	goto n
x:
	k = D
	n = l4
z:
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+14)), 0, 2))))
	if ac&16 != 0 {
		goto A
	}
	g = n
B:
	if ac&41 == 0 {
		goto C
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if ae == 255 {
		goto D
	}
	af = ae
	ag = 1
E:
	o = g + ag + af
f:
	ah = k + 28
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+48)), 0, 1))))
	if aQ != 0 {
		k = ah
		n = o
		goto z
	}
	ai = ah
	aj = o
	goto y
A:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	ad = n + 1
	if aM == 0 {
		o = ad
		goto f
	}
	g = ad
	goto B
C:
	aP = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 2))))
	o = g + aP
	goto f
D:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	af = aN<<8 | aO
	ag = 3
	goto E
q:
	an = -1
	goto r
}
func Fn62933(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, b, K, e, L, h, N, O, k, y, ah, ai, aj, P, ak, Q i
	var R, S, al, am, T, an, V, W, ao, ap, aq, X, ar, as, at, z i
	var A i
	var c, Y, f, B, d, C, D, l, E, n, g, Z, aa, ab, ac, au j
	var F, G, H, o, q, av, r, ad, ae, s, af, aw, t, w, ax, x j
	_ = as
	ag = m.G0
	b = ag - 96
	m.G0 = b
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	e = l0 + 24
	L = l1 + 440
	if e == L {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
	if 95 < u(h+-1) {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4))) = h
	if h == 0 {
		goto a
	}
	base.MemoryCopy(m, e, L, h)
a:
	N = l0 + 124
	O = l1 + 540
	if N == O {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 796, 4)))
	if 254 < u(k+-1) {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 356, 4))) = k
	if k == 0 {
		goto b
	}
	base.MemoryCopy(m, N, O, k)
b:
	y = l2 + 24
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 156, 4)))
	if ah != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 4))) = y
c:
	W = 128
k:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(y+W)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4))) = ao
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	*I(p.Add(a, u(b))) = 11545188
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = c
	Y = -1
	*J(p.Add(a, v(u(b))+24)) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = c
	*J(p.Add(a, v(u(b))+56)) = Y
	ap = *I(p.Add(a, v(u(l2))+20))
	*I(p.Add(a, v(u(b))+4)) = ap
	Fn62236(m, l1, 1, 0, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto l
	}
	X = 134
	if K&3 != 2 {
		A = X
		goto d
	}
	ar = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	if K != ar {
		A = X
		goto d
	}
	f = 0
	B = *J(p.Add(a, v(u(b))+48))
	d = *J(p.Add(a, v(u(b))+40))
	as = base.B2i32(d == f)
	if d == f {
		goto m
	}
	C = B
n:
	D = *J(p.Add(a, v(u(b))+56))
	if d == f {
		goto o
	}
	l = D
p:
	E = *J(p.Add(a, v(u(b))+64))
	if d == f {
		goto q
	}
	n = E
r:
	g = *J(p.Add(a, v(u(b))+8))
	at = base.B2i32(g == 0)
	if at == 0 {
		goto s
	}
	F = C
	G = l
	H = n
	o = d
t:
	z = *I(p.Add(a, v(u(l0))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 8))) = o
	if o == 0 {
		goto e
	}
	if v(H) < v(G) {
		goto e
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 424, 8))) = q * H
	*J(p.Add(a, v(u(l0))+408)) = q * G
	*J(p.Add(a, v(u(l0))+400)) = q * F
	av = base.I64_div_u_s(F, o)
	*J(p.Add(a, v(u(l0))+416)) = q * av
u:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 8))) = g
	if g == 0 {
		goto f
	}
	ad = *J(p.Add(a, v(u(b))+24))
	ae = *J(p.Add(a, v(u(b))+32))
	if v(ae) < v(ad) {
		goto f
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 8))) = s * ae
	*J(p.Add(a, v(u(l0))+448)) = s * ad
	af = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(l0))+440)) = s * af
	aw = base.I64_div_u_s(af, g)
	*J(p.Add(a, v(u(l0))+456)) = s * aw
v:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 8))) = d
	if d == f {
		goto g
	}
	if v(E) < v(D) {
		goto g
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 8))) = w * E
	*J(p.Add(a, v(u(l0))+488)) = w * D
	*J(p.Add(a, v(u(l0))+480)) = w * B
	ax = base.I64_div_u_s(B, d)
	*J(p.Add(a, v(u(l0))+496)) = w * ax
w:
	A = 0
d:
	m.G0 = b + 96
	return A
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4))) = 0
	goto a
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 356, 4))) = 0
	goto b
j:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 164, 4)))
	aj = m.G1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aj+384)), 0, 4)))
	if P != 0 {
		goto x
	}
	Q = 0
y:
	R = *I(p.Add(a, v(u(l2))+156))
	if u(Q+-1) < u(ai) {
		goto z
	}
	S = y
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 4))) = S
	if R == 0 {
		goto c
	}
	al = *I(p.Add(a, v(u(l2))+164))
	am = m.G1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(am+384)), 0, 4)))
	if T != 0 {
		goto B
	}
	V = 0
C:
	if u(V+-1) < u(al) {
		W = 136
		goto k
	}
	goto c
x:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 1968, 4)))
	Q = ak
	goto y
z:
	S = R
	goto A
B:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 1968, 4)))
	V = an
	goto C
l:
	return 0
m:
	C = f
	goto n
o:
	l = -1
	goto p
q:
	n = 0
	goto r
s:
	Z = *J(p.Add(a, v(u(b))+32))
	if v(Z) < v(n) {
		goto D
	}
	aa = Z
E:
	ab = *J(p.Add(a, v(u(b))+24))
	if v(l) < v(ab) {
		goto F
	}
	ac = ab
G:
	au = *J(p.Add(a, v(u(b))+16))
	F = au + C
	G = ac
	H = aa
	o = g + d
	goto t
D:
	aa = n
	goto E
F:
	ac = l
	goto G
e:
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+424)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+416)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+408)), 0, 8))) = r
	goto u
f:
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+464)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+456)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+448)), 0, 8))) = t
	goto v
g:
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+504)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+496)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+488)), 0, 8))) = x
	goto w
}
func Fn63491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, E, F, k, G, t, K, L, N, e, y, O, P, Q, l, R i
	var w, S, T, U, c, z, g, n, V, W, o, X, x, Y, Z, aa i
	var d, A, C, D, f i
	var q, r j
	s = m.G0
	switch l1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
		f = 0
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 720, 4))) = f
	return 0
e:
	V = m.G1
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+380)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	x = *I(p.Add(a, v(u(o))+4))
	if u(X-x) < 88 {
		goto f
	}
	*I(p.Add(a, v(u(o))+4)) = x + 88
	d = x
g:
	A = 0
	if d == A {
		f = A
		goto a
	}
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = C
	r = 0
	*J(p.Add(a, v(u(d))+24)) = r
	*I(p.Add(a, v(u(d))+12)) = C
	*J(p.Add(a, v(u(d))+4)) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8))) = r
	D = 1
	*B(p.Add(a, v(u(d))+52)) = b(D)
	*I(p.Add(a, v(u(d))+44)) = 967119
	*I(p.Add(a, u(d))) = 11563184
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 8))) = r
	*B(p.Add(a, v(u(d))+76)) = b(D)
	*I(p.Add(a, v(u(d))+68)) = 964849
	*I(p.Add(a, v(u(d))+40)) = 11549156
	*I(p.Add(a, v(u(d))+64)) = 11549208
	*I(p.Add(a, v(u(d))+20)) = d + 64
	*I(p.Add(a, v(u(d))+16)) = d + 40
	f = d
	goto a
d:
	P = m.G1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+380)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	w = *I(p.Add(a, v(u(l))+4))
	if u(R-w) < 1072 {
		goto h
	}
	*I(p.Add(a, v(u(l))+4)) = w + 1072
	c = w
i:
	z = 0
	if c == z {
		f = z
		goto a
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = g
	*I(p.Add(a, v(u(c))+12)) = g
	*J(p.Add(a, v(u(c))+4)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 923169
	*I(p.Add(a, u(c))) = 11563108
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 388, 4))) = g
	*I(p.Add(a, v(u(c))+56)) = 1011325
	n = 1
	*H(p.Add(a, v(u(c))+48)) = h(n)
	*I(p.Add(a, v(u(c))+36)) = 11561648
	*H(p.Add(a, v(u(c))+64)) = h(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 728, 4))) = g
	*B(p.Add(a, v(u(c))+404)) = b(n)
	*I(p.Add(a, v(u(c))+396)) = 928456
	*I(p.Add(a, v(u(c))+52)) = 11550144
	*I(p.Add(a, v(u(c))+28)) = c + 732
	*I(p.Add(a, v(u(c))+24)) = c + 392
	*I(p.Add(a, v(u(c))+20)) = c + 52
	*I(p.Add(a, v(u(c))+16)) = c + 36
	*I(p.Add(a, v(u(c))+392)) = 11550236
	*B(p.Add(a, v(u(c))+405)) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 736, 4))) = 929411
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1068, 4))) = g
	*H(p.Add(a, v(u(c))+744)) = h(n)
	*I(p.Add(a, v(u(c))+732)) = 11563292
	f = c
	goto a
c:
	E = m.G1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+380)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	t = *I(p.Add(a, v(u(k))+4))
	if u(G-t) < 64 {
		goto j
	}
	*I(p.Add(a, v(u(k))+4)) = t + 64
	e = t
k:
	y = 0
	if e == y {
		f = y
		goto a
	}
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 8))) = q
	*I(p.Add(a, v(u(e))+12)) = 0
	*J(p.Add(a, v(u(e))+4)) = q
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 1))) = b(O)
	*I(p.Add(a, v(u(e))+44)) = 860351
	*I(p.Add(a, u(e))) = 11562992
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8))) = q
	*I(p.Add(a, v(u(e))+40)) = 11559060
	*I(p.Add(a, v(u(e))+16)) = e + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(e+28)), 0, 8))) = q
	f = e
	goto a
j:
	K = Fn52150(m, k, 64)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		e = K
		goto k
	}
	m.ExcPending = 0
	m.G0 = s
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
h:
	S = Fn52150(m, l, 1072)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		c = S
		goto i
	}
	m.ExcPending = 0
	m.G0 = s
	Fn8954(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Y = Fn52150(m, o, 88)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		d = Y
		goto g
	}
	m.ExcPending = 0
	m.G0 = s
	Fn8954(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn65093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, g, h, j, k, l, n, o, q, r, s, c, t, w, x i
	var y, z, A, C, D, E, F, G, d i
	e = l1
	f = l2
	g = Fn9471(m, 403291, l3)
	a = m.M
	if g != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = h
a:
	d = 0
c:
	return d
b:
	j = Fn9471(m, 419542, l3)
	a = m.M
	if j == 0 {
		*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(e)
		goto a
	}
	k = Fn9471(m, 419389, l3)
	a = m.M
	if k == 0 {
		*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(f)
		goto a
	}
	l = Fn9471(m, 475173, l3)
	a = m.M
	if l == 0 {
		n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 82, 1))))
		o = n ^ 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(o)
		goto a
	}
	q = Fn9471(m, 418819, l3)
	a = m.M
	if q == 0 {
		r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(r)
		goto a
	}
	s = Fn9471(m, 389580, l3)
	a = m.M
	if s != 0 {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	switch c {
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
	case 13:
		goto r
	case 14:
		goto s
	case 15:
		goto t
	case 16:
		goto u
	case 17:
		goto v
	case 18:
		goto w
	case 19:
		goto x
	case 20:
		goto y
	default:
	}
	switch c + -243 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto E
	case 6:
		goto F
	case 7:
		goto G
	case 8:
		goto H
	case 9:
		goto I
	case 10:
		goto J
	case 11:
		goto K
	case 12:
		goto L
	default:
		d = 1
		goto c
	}
d:
	t = Fn9471(m, 330031, l3)
	a = m.M
	if t != 0 {
		goto M
	}
	w = Fn16375(m, l0, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = w
	return 0
L:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 8589934592
	goto a
K:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 4294967296
	goto a
J:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 2147483648
	goto a
I:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 1073741824
	goto a
H:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 536870912
	goto a
G:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 268435456
	goto a
F:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 134217728
	goto a
E:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 67108864
	goto a
D:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 33554432
	goto a
C:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 16777216
	goto a
B:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 8388608
	goto a
A:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 4194304
	goto a
z:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 2097152
	goto a
y:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 1048576
	goto a
x:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 524288
	goto a
w:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 262144
	goto a
v:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 131072
	goto a
u:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 65536
	goto a
t:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 32768
	goto a
s:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 16384
	goto a
r:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 8192
	goto a
q:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 4096
	goto a
p:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 2048
	goto a
o:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 1024
	goto a
n:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 512
	goto a
m:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 256
	goto a
l:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 128
	goto a
k:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 64
	goto a
j:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 32
	goto a
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 16
	goto a
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 8
	goto a
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 4
	goto a
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 2
	goto a
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 1
	goto a
M:
	y = Fn9471(m, 329984, l3)
	a = m.M
	if y != 0 {
		goto O
	}
	z = Fn16376(m, l0)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = z
		goto a
	}
N:
	return 0
O:
	C = Fn9471(m, 90411, l3)
	a = m.M
	if C == 0 {
		D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
		E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = E
		goto a
	}
	F = Fn9471(m, 136214, l3)
	a = m.M
	if F != 0 {
		return 1
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = G
	goto a
}
func Fn65597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, C, d, e, f, k, D, Z, aa, E, F, ab, G, ac, ad i
	var ae, b, c, l, J, af, K, ag, L, ah, ai, j, t, N, O, P i
	var Q, R, T, aj, ak, al, am, an, w, ao, ap, aq, ar, aA, as, at i
	var aB, n, aC, au, av, aD, x, aw, y, z, o, q, U, r, s, aE i
	var V, W, X, Y, ax, ay, az, A i
	_ = aE
	g = l3 + l4
	h = l1 + l2
	if l2 == 0 {
		o = l1
		q = l3
		goto c
	}
	if l4 == 0 {
		o = l1
		q = l3
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	d = l1
	e = l3
	f = 0
i:
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	D = k & 255
	if k <= -1 {
		goto j
	}
	b = D
	c = 1
a:
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	J = l & 255
	if -1 < l {
		j = J
		t = 1
		goto e
	}
	if 4294967263 < u(l) {
		goto k
	}
	if u(l) < 4294967234 {
		goto b
	}
	if u(g) < u(e+2) {
		goto b
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if af&192 != 128 {
		goto b
	}
	j = af&63 | J<<6&1984
	t = 2
e:
	if c < 1 {
		goto b
	}
	if t != 0 {
		goto l
	}
b:
	N = g - e
	O = h - d
	if N < O {
		goto m
	}
	P = O
n:
	Q = 0
	if P == Q {
		w = Q
		goto f
	}
	R = d
	T = e
	aj = P
o:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if ak != al {
		goto p
	}
	am = 1
	an = aj + -1
	if an != 0 {
		R = R + am
		T = T + am
		aj = an
		goto o
	}
	w = Q
f:
	if w != 0 {
		goto q
	}
	ao = O - N
r:
	return ao
c:
	U = 0
	r = h - o
	s = g - q
	if r == s {
		A = U
		goto d
	}
	aE = base.B2i32(u(r) < u(s))
	if u(r) < u(s) {
		goto s
	}
	V = o
t:
	if u(r) < u(s) {
		goto u
	}
	W = h
v:
	if u(W) <= u(V) {
		A = U
		goto d
	}
	if u(r) < u(s) {
		goto w
	}
	X = 1
x:
	Y = V
y:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if ax != 32 {
		goto z
	}
	ay = Y + 1
	if ay == W {
		A = U
		goto d
	}
	Y = ay
	goto y
A:
	o = z
	q = y
	goto c
j:
	if 4294967263 < u(k) {
		goto B
	}
	Z = 0
	if u(k) < 4294967234 {
		b = f
		c = Z
		goto a
	}
	if u(d+2) <= u(h) {
		goto C
	}
	b = f
	c = -102
	goto a
B:
	E = 0
	if 4294967279 < u(k) {
		b = f
		c = E
		goto a
	}
	if u(d+3) <= u(h) {
		goto D
	}
	b = f
	c = -103
	goto a
C:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if aa&192 != 128 {
		b = f
		c = Z
		goto a
	}
	b = aa&63 | D<<6&1984
	c = 2
	goto a
D:
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 2))))
	if F&49344 != 32896 {
		b = f
		c = E
		goto a
	}
	ab = D << 12 & 61440
	G = ab | F<<6&4032
	ac = G | i(u(F)>>8)&63
	if u(G) < 2048 {
		b = ac
		c = E
		goto a
	}
	if u(ab) < 57344 {
		goto E
	}
	ad = 3
F:
	if 55295 < u(G) {
		goto G
	}
	ae = 3
H:
	b = ac
	c = ae
	goto a
E:
	ad = 0
	goto F
G:
	ae = ad
	goto H
l:
	ap = *I(p.Add(a, v(u(l0))+12))
	aq = 65533
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if u(ar) < u(b) {
		n = aq
		goto g
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(aA+i(u(b)>>6)&67108860)), 0, 4)))
	if as != 0 {
		goto I
	}
	n = b
g:
	if u(ar) < u(j) {
		x = aq
		goto h
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(aC+i(u(j)>>6)&1020)), 0, 4)))
	if au != 0 {
		goto J
	}
	x = j
h:
	if n == x {
		goto K
	}
	if u(x) < u(n) {
		goto L
	}
	aw = -1
M:
	return aw
k:
	if 4294967279 < u(l) {
		goto b
	}
	if u(g) < u(e+3) {
		goto b
	}
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))))
	if K&49344 != 32896 {
		goto b
	}
	ag = J << 12 & 61440
	L = ag | K<<6&4032
	if u(L) < 2048 {
		goto b
	}
	if u(ag) < 57344 {
		goto N
	}
	ah = 3
O:
	if 55295 < u(L) {
		goto P
	}
	ai = 3
Q:
	j = L | i(u(K)>>8)&63
	t = ai
	goto e
N:
	ah = 0
	goto O
P:
	ai = ah
	goto Q
m:
	P = N
	goto n
p:
	w = ak - al
	goto f
q:
	ao = w
	goto r
I:
	if ap&32768 != 0 {
		goto R
	}
	at = 8
S:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(as+b&255*12+at)), 0, 4)))
	n = aB
	goto g
R:
	at = 4
	goto S
J:
	if ap&32768 != 0 {
		goto T
	}
	av = 8
U:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(au+j&255*12+av)), 0, 4)))
	x = aD
	goto h
T:
	av = 4
	goto U
K:
	y = e + t
	z = d + c
	if u(h) <= u(z) {
		o = z
		q = y
		goto c
	}
	if u(y) < u(g) {
		d = z
		e = y
		f = n
		goto i
	}
	goto A
L:
	aw = 1
	goto M
d:
	return A
s:
	V = q
	goto t
u:
	W = g
	goto v
w:
	X = -1
	goto x
z:
	if u(ax) < 32 {
		goto V
	}
	az = X
W:
	A = az
	goto d
V:
	az = 0 - X
	goto W
}
