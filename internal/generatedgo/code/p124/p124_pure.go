package p124

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p123"
	"sync/atomic"
	p "unsafe"
)

func Fn1547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ac, c, w, ad, ae, x, af, e, y, ag, ah, z, ai, aj, ak, A i
	var al, am, an, C, ao, ap, aq, D, ar, as, at, au, av, aw, E, ax i
	var ay, az, F, aA, s, o, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK i
	var G, aL, q, k, H, J, K, f, j, g, L, aM, t, aN, aO, aP i
	var N, aQ, h, aR, aS, aT, aU, aV, O, aW, P, Q, aX, aY, R, aZ i
	var S, a0, T, U, a1, a2, V, a3, W, a4, X, a5, a6, a7, Y, a8 i
	var Z, l, n, r, a9, aa, ba, ab, bb, bc, bd, d i
	_ = bc
	ac = m.G0
	c = ac - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l4
	*I(p.Add(a, v(u(c))+40)) = 0
	if l2 != -1 {
		e = l2
		goto f
	}
	w = Fn9478(m, l1)
	a = m.M
	if u(w) < 2147483647 {
		e = w
		goto f
	}
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 524026, 58, 23317)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 13, 151, x, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = -1
b:
	m.G0 = c + 48
	return d
f:
	if l4 != 0 {
		goto j
	}
	*I(p.Add(a, v(u(c))+44)) = 10246
j:
	y = -1
	if y < e {
		goto k
	}
	Fn2571(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn2573(m, 524026, 66, 23317)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 13, 524550, z, z)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		d = y
		goto b
	}
a:
	return 0
k:
	if e != 2147483647 {
		goto l
	}
	Fn2571(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn2573(m, 524026, 69, 23317)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	A = 0
	Fn2574(m, 13, 151, A, A)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = -1
	goto b
l:
	switch l3 + -4096 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	default:
	case 4:
		goto p
	}
	Fn2571(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn2573(m, 524026, 107, 23317)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	F = 0
	Fn2574(m, 13, 160, F, F)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	d = -1
	goto b
e:
	if l5 < 1 {
		goto g
	}
	if l5 <= o {
		goto g
	}
	Fn2571(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn2573(m, 524026, 112, 23317)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = l5
	Fn2574(m, 13, 152, 451401, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = -1
	goto b
h:
	*I(p.Add(a, v(u(c))+32)) = s
	o = s
	goto e
q:
	s = i(u(e) >> 1)
	goto h
n:
	*I(p.Add(a, v(u(c))+32)) = e
	o = e
	goto e
m:
	*I(p.Add(a, v(u(c))+32)) = 0
	as = Fn1549(m, l1, e, 4096, 444, c+32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as < 0 {
		goto r
	}
	au = *I(p.Add(a, v(u(c))+32))
	o = au
	goto e
p:
	if e&3 == 0 {
		goto s
	}
	Fn2571(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn2573(m, 524026, 86, 23317)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	D = 0
	Fn2574(m, 13, 133, D, D)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = -1
	goto b
o:
	if e&1 == 0 {
		goto q
	}
	Fn2571(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn2573(m, 524026, 78, 23317)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	C = 0
	Fn2574(m, 13, 129, C, C)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = -1
	goto b
s:
	s = i(u(e) >> 2)
	goto h
r:
	Fn2571(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn2573(m, 524026, 97, 23317)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	E = 0
	Fn2574(m, 13, 134, E, E)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = -1
	goto b
g:
	if l6 < 1 {
		goto i
	}
	if o <= l6 {
		goto i
	}
	Fn2571(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn2573(m, 524026, 118, 23317)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = l6
	Fn2574(m, 13, 151, 451389, c+16)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = -1
	goto b
i:
	aH = Fn1549(m, l1, e, l3, 445, c+44)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if -1 < aH {
		goto t
	}
	Fn2571(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn2573(m, 524026, 125, 23317)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	G = 0
	Fn2574(m, 13, 124, G, G)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	d = -1
	goto b
t:
	q = 4097
	k = *I(p.Add(a, v(u(c))+44))
	if k&1 == 0 {
		goto u
	}
	f = 18
	j = q
c:
	if l0 == 0 {
		d = f
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g == 0 {
		goto v
	}
	L = 0
	Fn1074(m, g, L, L)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = f
	h = g
w:
	if l3 != j {
		goto x
	}
	aR = Fn1068(m, h, l1, e)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		d = f
		goto b
	}
	if g != 0 {
		goto y
	}
	Fn1071(m, h)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 0
y:
	Fn2571(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn2573(m, 524026, 175, 23317)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	O = 0
	Fn2574(m, 13, 524301, O, O)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	d = -1
	goto b
u:
	if k&2 != 0 {
		f = 19
		j = q
		goto c
	}
	if k&16 != 0 {
		f = 22
		j = q
		goto c
	}
	if k&4 != 0 {
		f = 20
		j = q
		goto c
	}
	if k&2048 != 0 {
		f = 30
		j = 4098
		goto c
	}
	H = k & 256
	if H != 0 {
		goto z
	}
	J = 4096
A:
	if H != 0 {
		goto B
	}
	K = 12
C:
	f = K
	j = J
	goto c
z:
	J = 4100
	goto A
B:
	K = 28
	goto C
v:
	t = Fn1072(m, f)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if t != 0 {
		goto D
	}
	Fn2571(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn2573(m, 524026, 163, 23317)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	N = 0
	Fn2574(m, 13, 524301, N, N)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	d = -1
	goto b
D:
	*I(p.Add(a, u(l0))) = t
	h = t
	goto w
x:
	P = 0
	switch j + -4096 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	default:
		l = P
		n = P
	case 4:
		goto H
	}
d:
	r = Fn3730(m, l+1, 524026, 227)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+36)) = r
	if r != 0 {
		goto I
	}
	aa = -1
	if g != 0 {
		d = aa
		goto b
	}
	Fn1071(m, h)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 0
	d = aa
	goto b
F:
	Z = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, v(u(c))+40)) = Z
	l = Z
	n = 450
	goto d
E:
	*I(p.Add(a, v(u(c))+40)) = 0
	a5 = Fn1549(m, l1, e, l3, 448, c+40)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 < 0 {
		goto J
	}
	a7 = *I(p.Add(a, v(u(c))+40))
	l = a7
	n = 449
	goto d
H:
	U = *I(p.Add(a, v(u(c))+32))
	if U < 536870912 {
		goto K
	}
	Fn2571(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn2573(m, 524026, 203, 23317)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	V = 0
	Fn2574(m, 13, 151, V, V)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	W = -1
	if g != 0 {
		d = W
		goto b
	}
	Fn1071(m, h)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 0
	d = W
	goto b
G:
	Q = *I(p.Add(a, v(u(c))+32))
	if Q < 1073741824 {
		goto L
	}
	Fn2571(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn2573(m, 524026, 190, 23317)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	R = 0
	Fn2574(m, 13, 151, R, R)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	S = -1
	if g != 0 {
		d = S
		goto b
	}
	Fn1071(m, h)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 0
	d = S
	goto b
L:
	T = Q << 1
	*I(p.Add(a, v(u(c))+40)) = T
	l = T
	n = 446
	goto d
K:
	X = U << 2
	*I(p.Add(a, v(u(c))+40)) = X
	l = X
	n = 447
	goto d
J:
	Y = -1
	if g != 0 {
		d = Y
		goto b
	}
	Fn1071(m, h)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 0
	d = Y
	goto b
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = r
	ab = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, u(h))) = ab
	bb = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r+ab)), 0, 1))) = b(bb)
	bc = Fn1549(m, l1, e, l3, n, c+36)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	d = f
	goto b
}
func Fn8272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var au, c, F, av, aw, ax, ay, G, az, H, d, J, aA, aB, aC, aD i
	var K, aE, L, h, aF, aG, aH, N, aI, aJ, aK, aL, O, P, f, aM i
	var aN, aO, aP, aQ, aR, Q, aS, aT, aU, aV, aW, R, y, l, T, aX i
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, n, a7, a8, a9, ba, bb, bc i
	var bd, be, bf, bg, g, e, bh, V, W, bi, bj, bk, bl, bm, bn, X i
	var q, r, bo, bp, Y, Z, bq, br, bs, bt, aa, s, t, k, z, ab i
	var ac, w, x, bu, bv, ad, ae, af, bw, ag, bx, by, ah, bz, ai, aj i
	var bA, ak, al, A, C, bB, bC, bD, bE, bF, am, D, o, an, bG, bH i
	var bI, bJ, ao, ap, E, bK, bL, bM, bN, bO, bP, aq, ar, bQ, bR, bS i
	var bT, bU, bV, bW, as, at, bX, bY, bZ, b0 i
	var b1, b2, b3 j
	_, _, _, _ = a5, bg, bl, bN
	au = m.G0
	c = au - 32
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	av = 17640416
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = av
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640416), 4)))))
	if aw == -1 {
		goto k
	}
	*I(p.Add(a, v(u(c))+12)) = c + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = c + 12
	Fn7918(m, 17640416, c+28, 3642)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
k:
	ay = *I(p.Add(a, base.MemoryEA(m, 4, 17640416, 4)))
	G = ay + -1
	az = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	H = *I(p.Add(a, v(u(F))+8))
	if u((az-H)>>2) <= u(G) {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(H+G<<2)), 0, 4)))
	if d == 0 {
		goto c
	}
	J = *I(p.Add(a, u(l6)))
	aA = 17640472
	*I(p.Add(a, v(u(c))+24)) = aA
	aB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640472), 4)))))
	if aB == -1 {
		goto l
	}
	*I(p.Add(a, v(u(c))+12)) = c + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = c + 12
	Fn7918(m, 17640472, c+28, 3642)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto m
	}
l:
	aD = *I(p.Add(a, base.MemoryEA(m, 4, 17640472, 4)))
	K = aD + -1
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 12, 4)))
	L = *I(p.Add(a, v(u(J))+8))
	if u((aE-L)>>2) <= u(K) {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(L+K<<2)), 0, 4)))
	if h == 0 {
		goto c
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 20, 4)))
	m.T0[aG].(func(*base.Module, i, i))(m, c+12, h)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = l3
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	switch N + -43 {
	case 0, 2:
		goto n
	default:
		f = l0
	}
o:
	if l2-f <= 1 {
		goto e
	}
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if aM != 48 {
		goto e
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	if aN|32 != 120 {
		goto e
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 28, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, i) i)(m, d, 48)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Q = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = Q + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(aQ)
	aS = i(*S(p.Add(a, v(u(f))+1)))
	aT = *I(p.Add(a, u(d)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 28, 4)))
	aV = m.T0[aU].(func(*base.Module, i, i) i)(m, d, aS)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	R = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = R + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(aV)
	y = f + 2
	l = y
p:
	if u(l2) <= u(l) {
		g = l
		e = y
		goto d
	}
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	aX = base.AtomicLoad32_8u(m, i(0), i(17640228))
	if aX&1 != 0 {
		goto g
	}
	aY = Fn8947(m, 17640228)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto g
	}
	a0 = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4))) = a0
	Fn8949(m, 17640228)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
g:
	a5 = *I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4)))
	if base.B2i32(u(T+-48) < 10)|base.B2i32(u(T|32+-97) < 6) == 0 {
		g = l
		e = y
		goto d
	}
	l = l + 1
	goto p
b:
	return
a:
	bX = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bY = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < bY {
		goto r
	}
	bZ = *I(p.Add(a, v(u(c))+12))
	b0 = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, bZ, b0&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(bX)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto b
d:
	bh = *I(p.Add(a, v(u(c))+16))
	V = i(*S(p.Add(a, v(u(c))+23)))
	if V < 0 {
		goto s
	}
	W = V
t:
	if W != 0 {
		goto u
	}
	bi = *I(p.Add(a, u(l5)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 32, 4)))
	bl = m.T0[bk].(func(*base.Module, i, i, i, i) i)(m, d, e, g, bi)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = bn + (g - e)
f:
	o = g
v:
	if u(l2) <= u(o) {
		E = o
		goto w
	}
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if an != 46 {
		goto x
	}
	bG = *I(p.Add(a, u(h)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 12, 4)))
	bI = m.T0[bH].(func(*base.Module, i) i)(m, h)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ao = *I(p.Add(a, u(l5)))
	ap = 1
	*I(p.Add(a, u(l5))) = ao + ap
	*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))) = b(bI)
	E = o + ap
w:
	bK = *I(p.Add(a, u(l5)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 32, 4)))
	bN = m.T0[bM].(func(*base.Module, i, i, i, i) i)(m, d, E, l2, bK)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *I(p.Add(a, u(l5)))
	aq = bP + (l2 - E)
	*I(p.Add(a, u(l5))) = aq
	if l1 == l2 {
		goto y
	}
	ar = l3 + (l1 - l0)
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = ar
	bQ = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < bQ {
		goto A
	}
	bR = *I(p.Add(a, v(u(c))+12))
	bS = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, bR, bS&2147483647)
	a = m.M
A:
	m.G0 = c + 32
	return
e:
	n = f
B:
	if u(l2) <= u(n) {
		g = n
		e = f
		goto d
	}
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	a8 = base.AtomicLoad32_8u(m, i(0), i(17640228))
	if a8&1 != 0 {
		goto h
	}
	a9 = Fn8947(m, 17640228)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		goto h
	}
	bb = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4))) = bb
	Fn8949(m, 17640228)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
h:
	bg = *I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4)))
	if base.B2i32(u(a7+-48) < 10) == 0 {
		g = n
		e = f
		goto d
	}
	n = n + 1
	goto B
c:
	Fn8163(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto b
n:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 28, 4)))
	aK = m.T0[aJ].(func(*base.Module, i, i) i)(m, d, base.I32_extend8_s(N))
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	O = *I(p.Add(a, u(l5)))
	P = 1
	*I(p.Add(a, u(l5))) = O + P
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(aK)
	f = l0 + P
	goto o
q:
	a2 = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn8950(m, 17640228)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	goto a
C:
	bd = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn8950(m, 17640228)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	{
		m.ExcTag = u(bd)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto a
u:
	if e == g {
		goto i
	}
	X = g + -1
	if u(X) <= u(e) {
		goto i
	}
	q = X
	r = e
D:
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	*B(p.Add(a, u(r))) = b(bp)
	*B(p.Add(a, u(q))) = b(bo)
	Y = r + 1
	Z = q + -1
	if u(Y) < u(Z) {
		q = Z
		r = Y
		goto D
	}
i:
	bq = *I(p.Add(a, u(h)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 16, 4)))
	bs = m.T0[br].(func(*base.Module, i) i)(m, h)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aa = 0
	s = e
	t = aa
	k = aa
E:
	if u(s) < u(g) {
		goto F
	}
	z = l3 + (e - l0)
	ab = *I(p.Add(a, u(l5)))
	if z == ab {
		goto f
	}
	ac = ab + -1
	if u(ac) <= u(z) {
		goto f
	}
	w = z
	x = ac
G:
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	*B(p.Add(a, u(w))) = b(bv)
	*B(p.Add(a, u(x))) = b(bu)
	ad = w + 1
	ae = x + -1
	if u(ad) < u(ae) {
		w = ad
		x = ae
		goto G
	}
	goto f
s:
	W = bh
	goto t
F:
	af = *I(p.Add(a, v(u(c))+12))
	bw = i(*S(p.Add(a, v(u(c))+23)))
	if bw < 0 {
		goto H
	}
	ag = c + 12
I:
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(ag+k)), 0, 1))))
	if bx < 1 {
		A = t
		C = k
		goto j
	}
	by = i(*S(p.Add(a, v(u(c))+23)))
	if by < 0 {
		goto J
	}
	ah = c + 12
K:
	bz = i(*S(p.Add(a, base.MemoryEA(m, v(u(ah+k)), 0, 1))))
	if t != bz {
		A = t
		C = k
		goto j
	}
	ai = *I(p.Add(a, u(l5)))
	*I(p.Add(a, u(l5))) = ai + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))) = b(bs)
	aj = 0
	bA = *I(p.Add(a, v(u(c))+16))
	ak = i(*S(p.Add(a, v(u(c))+23)))
	if ak < aj {
		goto L
	}
	al = ak
M:
	A = aj
	C = k + base.B2i32(u(k) < u(al+-1))
j:
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 28, 4)))
	bE = m.T0[bD].(func(*base.Module, i, i) i)(m, d, bB)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	am = *I(p.Add(a, u(l5)))
	D = 1
	*I(p.Add(a, u(l5))) = am + D
	*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))) = b(bE)
	s = s + D
	t = A + D
	k = C
	goto E
H:
	ag = af
	goto I
J:
	ah = af
	goto K
L:
	al = bA
	goto M
x:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 28, 4)))
	bV = m.T0[bU].(func(*base.Module, i, i) i)(m, d, an)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	as = *I(p.Add(a, u(l5)))
	at = 1
	*I(p.Add(a, u(l5))) = as + at
	*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))) = b(bV)
	o = o + at
	goto v
y:
	ar = aq
	goto z
}
func Fn8289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ay, c, G, az, aA, aB, aC, H, aD, J, d, K, aE, aF, aG, aH i
	var L, aI, N, h, aJ, aK, aL, O, aM, aN, aO, aP, P, f, aQ, aR i
	var aS, aT, aU, aV, Q, aW, aX, aY, aZ, a0, R, A, l, T, a1, a2 i
	var a3, a4, a5, a6, a7, a8, a9, ba, n, bb, bc, bd, be, bf, bg, bh i
	var bi, bj, bk, g, e, bl, V, W, bm, bn, bo, bp, bq, br, X, Y i
	var r, s, bs, bt, Z, aa, bu, bv, bw, bx, ab, t, w, k, C, q i
	var ac, x, y, by, bz, ad, ae, af, bA, ag, bB, bC, ah, bD, ai, aj i
	var bE, ak, al, D, E, bF, bG, bH, bI, bJ, am, an, z, o, ao, ap i
	var bK, bL, bM, bN, aq, ar, F, as, bO, bP, bQ, bR, bS, at, au, av i
	var bT, bU, bV, bW, bX, bY, bZ, aw, ax, b0, b1, b2, b3 i
	var b4, b5, b6 j
	_, _, _, _ = a9, bk, bp, bQ
	ay = m.G0
	c = ay - 32
	m.G0 = c
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	az = 17640408
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = az
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640408), 4)))))
	if aA == -1 {
		goto k
	}
	*I(p.Add(a, v(u(c))+12)) = c + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = c + 12
	Fn7918(m, 17640408, c+28, 3642)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
k:
	aC = *I(p.Add(a, base.MemoryEA(m, 4, 17640408, 4)))
	H = aC + -1
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	J = *I(p.Add(a, v(u(G))+8))
	if u((aD-J)>>2) <= u(H) {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(J+H<<2)), 0, 4)))
	if d == 0 {
		goto c
	}
	K = *I(p.Add(a, u(l6)))
	aE = 17640480
	*I(p.Add(a, v(u(c))+24)) = aE
	aF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640480), 4)))))
	if aF == -1 {
		goto l
	}
	*I(p.Add(a, v(u(c))+12)) = c + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = c + 12
	Fn7918(m, 17640480, c+28, 3642)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto m
	}
l:
	aH = *I(p.Add(a, base.MemoryEA(m, 4, 17640480, 4)))
	L = aH + -1
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	N = *I(p.Add(a, v(u(K))+8))
	if u((aI-N)>>2) <= u(L) {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(N+L<<2)), 0, 4)))
	if h == 0 {
		goto c
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 20, 4)))
	m.T0[aK].(func(*base.Module, i, i))(m, c+12, h)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = l3
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	switch O + -43 {
	case 0, 2:
		goto n
	default:
		f = l0
	}
o:
	if l2-f <= 1 {
		goto e
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if aQ != 48 {
		goto e
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
	if aR|32 != 120 {
		goto e
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 44, 4)))
	aU = m.T0[aT].(func(*base.Module, i, i) i)(m, d, 48)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Q = *I(p.Add(a, u(l5)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = aU
	*I(p.Add(a, u(l5))) = Q + 4
	aW = i(*S(p.Add(a, v(u(f))+1)))
	aX = *I(p.Add(a, u(d)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 44, 4)))
	aZ = m.T0[aY].(func(*base.Module, i, i) i)(m, d, aW)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	R = *I(p.Add(a, u(l5)))
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = aZ
	*I(p.Add(a, u(l5))) = R + 4
	A = f + 2
	l = A
p:
	if u(l2) <= u(l) {
		g = l
		e = A
		goto d
	}
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	a1 = base.AtomicLoad32_8u(m, i(0), i(17640228))
	if a1&1 != 0 {
		goto g
	}
	a2 = Fn8947(m, 17640228)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto g
	}
	a4 = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4))) = a4
	Fn8949(m, 17640228)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
g:
	a9 = *I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4)))
	if base.B2i32(u(T+-48) < 10)|base.B2i32(u(T|32+-97) < 6) == 0 {
		g = l
		e = A
		goto d
	}
	l = l + 1
	goto p
b:
	return
a:
	b0 = i(m.ExcTag)
	b6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))))
	if -1 < b1 {
		goto r
	}
	b2 = *I(p.Add(a, v(u(c))+12))
	b3 = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, b2, b3&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(b0)
		m.ExcVals[0] = v(b6)
		m.ExcPending = 1
	}
	goto b
d:
	bl = *I(p.Add(a, v(u(c))+16))
	V = i(*S(p.Add(a, v(u(c))+23)))
	if V < 0 {
		goto s
	}
	W = V
t:
	if W != 0 {
		goto u
	}
	bm = *I(p.Add(a, u(l5)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 48, 4)))
	bp = m.T0[bo].(func(*base.Module, i, i, i, i) i)(m, d, e, g, bm)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *I(p.Add(a, u(l5)))
	X = br + (g-e)<<2
	*I(p.Add(a, u(l5))) = X
	z = X
f:
	o = g
	ao = z
v:
	if u(l2) <= u(o) {
		F = o
		as = ao
		goto w
	}
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if ap != 46 {
		goto x
	}
	bK = *I(p.Add(a, u(h)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 12, 4)))
	bM = m.T0[bL].(func(*base.Module, i) i)(m, h)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aq = *I(p.Add(a, u(l5)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4))) = bM
	ar = aq + 4
	*I(p.Add(a, u(l5))) = ar
	F = o + 1
	as = ar
w:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 48, 4)))
	bQ = m.T0[bP].(func(*base.Module, i, i, i, i) i)(m, d, F, l2, as)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *I(p.Add(a, u(l5)))
	at = 2
	au = bS + (l2-F)<<(uint(at)%32)
	*I(p.Add(a, u(l5))) = au
	if l1 == l2 {
		goto y
	}
	av = l3 + (l1-l0)<<(uint(at)%32)
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = av
	bT = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < bT {
		goto A
	}
	bU = *I(p.Add(a, v(u(c))+12))
	bV = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, bU, bV&2147483647)
	a = m.M
A:
	m.G0 = c + 32
	return
e:
	n = f
B:
	if u(l2) <= u(n) {
		g = n
		e = f
		goto d
	}
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	bc = base.AtomicLoad32_8u(m, i(0), i(17640228))
	if bc&1 != 0 {
		goto h
	}
	bd = Fn8947(m, 17640228)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto h
	}
	bf = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4))) = bf
	Fn8949(m, 17640228)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
h:
	bk = *I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4)))
	if base.B2i32(u(bb+-48) < 10) == 0 {
		g = n
		e = f
		goto d
	}
	n = n + 1
	goto B
c:
	Fn8163(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto b
n:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 44, 4)))
	aO = m.T0[aN].(func(*base.Module, i, i) i)(m, d, base.I32_extend8_s(O))
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	P = *I(p.Add(a, u(l5)))
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = aO
	*I(p.Add(a, u(l5))) = P + 4
	f = l0 + 1
	goto o
q:
	a6 = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn8950(m, 17640228)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto a
C:
	bh = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn8950(m, 17640228)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(b5)
		m.ExcPending = 1
	}
	goto a
u:
	if e == g {
		goto i
	}
	Y = g + -1
	if u(Y) <= u(e) {
		goto i
	}
	r = Y
	s = e
D:
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	*B(p.Add(a, u(s))) = b(bt)
	*B(p.Add(a, u(r))) = b(bs)
	Z = s + 1
	aa = r + -1
	if u(Z) < u(aa) {
		r = aa
		s = Z
		goto D
	}
i:
	bu = *I(p.Add(a, u(h)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 16, 4)))
	bw = m.T0[bv].(func(*base.Module, i) i)(m, h)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ab = 0
	t = e
	w = ab
	k = ab
E:
	if u(t) < u(g) {
		goto F
	}
	C = l3 + (e-l0)<<2
	q = *I(p.Add(a, u(l5)))
	if C == q {
		z = q
		goto f
	}
	ac = q + -4
	if u(ac) <= u(C) {
		z = q
		goto f
	}
	x = C
	y = ac
G:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, u(x))) = bz
	*I(p.Add(a, u(y))) = by
	ad = x + 4
	ae = y + -4
	if u(ad) < u(ae) {
		x = ad
		y = ae
		goto G
	}
	z = q
	goto f
s:
	W = bl
	goto t
F:
	af = *I(p.Add(a, v(u(c))+12))
	bA = i(*S(p.Add(a, v(u(c))+23)))
	if bA < 0 {
		goto H
	}
	ag = c + 12
I:
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(ag+k)), 0, 1))))
	if bB < 1 {
		D = w
		E = k
		goto j
	}
	bC = i(*S(p.Add(a, v(u(c))+23)))
	if bC < 0 {
		goto J
	}
	ah = c + 12
K:
	bD = i(*S(p.Add(a, base.MemoryEA(m, v(u(ah+k)), 0, 1))))
	if w != bD {
		D = w
		E = k
		goto j
	}
	ai = *I(p.Add(a, u(l5)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = bw
	*I(p.Add(a, u(l5))) = ai + 4
	aj = 0
	bE = *I(p.Add(a, v(u(c))+16))
	ak = i(*S(p.Add(a, v(u(c))+23)))
	if ak < aj {
		goto L
	}
	al = ak
M:
	D = aj
	E = k + base.B2i32(u(k) < u(al+-1))
j:
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 44, 4)))
	bI = m.T0[bH].(func(*base.Module, i, i) i)(m, d, bF)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	am = *I(p.Add(a, u(l5)))
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = bI
	*I(p.Add(a, u(l5))) = am + 4
	an = 1
	t = t + an
	w = D + an
	k = E
	goto E
H:
	ag = af
	goto I
J:
	ah = af
	goto K
L:
	al = bE
	goto M
x:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 44, 4)))
	bY = m.T0[bX].(func(*base.Module, i, i) i)(m, d, ap)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aw = *I(p.Add(a, u(l5)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4))) = bY
	ax = aw + 4
	*I(p.Add(a, u(l5))) = ax
	o = o + 1
	ao = ax
	goto v
y:
	av = au
	goto z
}
func Fn9062(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, U, E, h, c, aO, n, G, aP, aQ, w, V, W, X, Y, Z i
	var o, x, H, y, aa, ab, ac, ad, f, ae, af, aR, aS, aT, aU, K i
	var L, b, e, z, aV, aW, aX, ag, aY, ah, ai, aZ, a0, F, A, q i
	var N, a1, a2, B, aj, ak, al, am, an, r, C, O, D, ao, ap, g i
	var aq, ar, a3, a4, a5, a6, P, Q, l, as, at, au, av, a7, R, aw i
	var ax, S, ay, az, aA, aB, aC, aD, aE, t, aF, aG, aH, aI, a8, T i
	var s, a9, aJ, aK, aL, aM, aN i
	_, _, _, _, _, _ = aP, aS, aW, aZ, a1, a4
	d = l0 + l1
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if U&1 != 0 {
		b = l0
		e = l1
		goto a
	}
	if U&2 == 0 {
		goto e
	}
	E = *I(p.Add(a, u(l0)))
	h = E + l1
	c = l0 - E
	aO = *I(p.Add(a, base.MemoryEA(m, 0, 17642648, 4)))
	if c == aO {
		goto k
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if 255 < u(E) {
		goto l
	}
	G = *I(p.Add(a, v(u(c))+8))
	if n != G {
		goto m
	}
	aP = 0
	aQ = *I(p.Add(a, k[0]))
	*I(p.Add(a, k[0])) = aQ & base.I32_rotl(i(-2), i(u(E)>>3))
	b = c
	e = h
a:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if z&2 != 0 {
		goto n
	}
	aV = *I(p.Add(a, base.MemoryEA(m, 0, 17642652, 4)))
	if d != aV {
		goto o
	}
	aW = 0
	*I(p.Add(a, k[1])) = b
	aX = *I(p.Add(a, k[2]))
	ag = aX + e
	*I(p.Add(a, k[2])) = ag
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = ag | 1
	aY = *I(p.Add(a, k[3]))
	if b == aY {
		ah = 0
		*I(p.Add(a, k[4])) = ah
		*I(p.Add(a, k[3])) = ah
		return
	}
e:
	return
c:
	if w == 0 {
		b = c
		e = h
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	af = ae << 2
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 17642932, 4)))
	if c != aR {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(af+i(k[5]))), 0, 4))) = f
	if f != 0 {
		goto f
	}
	aS = 0
	aT = *I(p.Add(a, k[6]))
	*I(p.Add(a, k[6])) = aT & base.I32_rotl(i(-2), ae)
	b = c
	e = h
	goto a
q:
	f = 0
	goto c
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = G
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4))) = n
	b = c
	e = h
	goto a
k:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	ad = 3
	if ac&ad != ad {
		b = c
		e = h
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = ac & -2
	*I(p.Add(a, k[4])) = h
	*I(p.Add(a, u(d))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = h | 1
	return
l:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if n != c {
		V = *I(p.Add(a, v(u(c))+8))
		*I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4))) = n
		*I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = V
		f = n
		goto c
	}
	W = *I(p.Add(a, v(u(c))+20))
	if W == 0 {
		goto r
	}
	Y = W
	Z = c + 20
s:
	x = Y
	y = Z
	o = x
	H = y
g:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	if aa != 0 {
		x = aa
		y = o + 20
		o = x
		H = y
		goto g
	}
	ab = *I(p.Add(a, v(u(o))+16))
	if ab != 0 {
		x = ab
		y = o + 16
		o = x
		H = y
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 0
	f = o
	goto c
r:
	X = *I(p.Add(a, v(u(c))+16))
	if X == 0 {
		goto q
	}
	Y = X
	Z = c + 16
	goto s
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = w
	K = *I(p.Add(a, v(u(c))+16))
	if K == 0 {
		goto t
	}
	*I(p.Add(a, v(u(f))+16)) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4))) = f
t:
	L = *I(p.Add(a, v(u(c))+20))
	if L == 0 {
		b = c
		e = h
		goto a
	}
	*I(p.Add(a, v(u(f))+20)) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4))) = f
	b = c
	e = h
	goto a
p:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	if aU != c {
		goto u
	}
	*I(p.Add(a, v(u(w))+16)) = f
v:
	if f == 0 {
		b = c
		e = h
		goto a
	}
	goto f
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4))) = f
	goto v
h:
	if 255 < u(l) {
		goto w
	}
	as = l & -8
	aM = as + i(k[7])
	at = as + 17642668
	au = *I(p.Add(a, base.MemoryEA(m, 0, 17642628, 4)))
	av = i(1) << (uint(i(u(l)>>3)) % 32)
	if au&av != 0 {
		goto x
	}
	*I(p.Add(a, k[0])) = i(j(au) | j(av))
	R = at
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(aM)), 8, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = at
	*I(p.Add(a, v(u(b))+8)) = R
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+A)), 0, 4))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = A | 1
	if b != ai {
		l = A
		goto h
	}
	*I(p.Add(a, k[4])) = A
	return
d:
	if B == 0 {
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	ar = aq << 2
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 17642932, 4)))
	if d != a3 {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ar+i(k[5]))), 0, 4))) = g
	if g != 0 {
		goto i
	}
	a4 = 0
	a5 = *I(p.Add(a, k[6]))
	*I(p.Add(a, k[6])) = a5 & base.I32_rotl(i(-2), aq)
	goto b
A:
	g = 0
	goto d
n:
	*I(p.Add(a, v(u(d))+4)) = z & -2
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = e | 1
	l = e
	goto h
o:
	ai = *I(p.Add(a, k[3]))
	if d == ai {
		aZ = 0
		*I(p.Add(a, k[3])) = b
		a0 = *I(p.Add(a, k[4]))
		F = a0 + e
		*I(p.Add(a, k[4])) = F
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = F | 1
		*I(p.Add(a, base.MemoryEA(m, v(u(b+F)), 0, 4))) = F
		return
	}
	A = z&-8 + e
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if 255 < u(z) {
		goto B
	}
	N = *I(p.Add(a, v(u(d))+8))
	if q != N {
		goto C
	}
	a1 = 0
	a2 = *I(p.Add(a, k[0]))
	*I(p.Add(a, k[0])) = a2 & base.I32_rotl(i(-2), i(u(z)>>3))
	goto b
B:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if q == d {
		goto D
	}
	aj = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = aj
	g = q
	goto d
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4))) = q
	goto b
D:
	ak = *I(p.Add(a, v(u(d))+20))
	if ak == 0 {
		goto E
	}
	am = ak
	an = d + 20
F:
	C = am
	D = an
	r = C
	O = D
j:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	if ao != 0 {
		C = ao
		D = r + 20
		r = C
		O = D
		goto j
	}
	ap = *I(p.Add(a, v(u(r))+16))
	if ap != 0 {
		C = ap
		D = r + 16
		r = C
		O = D
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = 0
	g = r
	goto d
E:
	al = *I(p.Add(a, v(u(d))+16))
	if al == 0 {
		goto A
	}
	am = al
	an = d + 16
	goto F
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4))) = B
	P = *I(p.Add(a, v(u(d))+16))
	if P == 0 {
		goto G
	}
	*I(p.Add(a, v(u(g))+16)) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 24, 4))) = g
G:
	Q = *I(p.Add(a, v(u(d))+20))
	if Q == 0 {
		goto b
	}
	*I(p.Add(a, v(u(g))+20)) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 24, 4))) = g
	goto b
z:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 4)))
	if a6 != d {
		goto H
	}
	*I(p.Add(a, v(u(B))+16)) = g
I:
	if g == 0 {
		goto b
	}
	goto i
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 20, 4))) = g
	goto I
w:
	if 16777215 < u(l) {
		t = 31
		goto J
	}
	aw = 8
	ax = i(u(l) >> (uint(aw) % 32))
	S = 16
	ay = i(u(ax+1048320)>>(uint(S)%32)) & aw
	az = ax << (uint(ay) % 32)
	aA = i(u(i(j(az)+j(i(520192))))>>(uint(S)%32)) & 4
	aB = az << (uint(aA) % 32)
	aC = i(u(i(j(aB)+j(i(245760))))>>(uint(S)%32)) & 2
	aD = i(u(aB<<(uint(aC)%32))>>15) - (aA | ay | aC)
	aE = 1
	t = aD<<(uint(aE)%32) | i(u(l)>>(uint(aD+21)%32))&aE + 28
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = t
	*J(p.Add(a, v(u(b))+16)) = 0
	aF = t << 2
	aN = aF + i(k[5])
	aG = *I(p.Add(a, base.MemoryEA(m, 0, 17642632, 4)))
	aH = i(1) << (uint(t) % 32)
	if aG&aH != 0 {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4))) = b
	*I(p.Add(a, k[6])) = i(j(aG) | j(aH))
	*I(p.Add(a, v(u(b))+24)) = aF + 17642932
	*I(p.Add(a, v(u(b))+8)) = b
	*I(p.Add(a, v(u(b))+12)) = b
	return
x:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 8, 4)))
	R = a7
	goto y
K:
	if t == 31 {
		goto L
	}
	aI = 25 - i(u(t)>>1)
M:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	T = l << (uint(aI) % 32)
	s = a8
N:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if a9&-8 == l {
		goto O
	}
	aJ = s + i(u(T)>>29)&4
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 16, 4)))
	if aK != 0 {
		T = T << 1
		s = aK
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ+16)), 0, 4))) = b
	*I(p.Add(a, v(u(b))+24)) = s
	*I(p.Add(a, v(u(b))+12)) = b
	*I(p.Add(a, v(u(b))+8)) = b
	return
L:
	aI = 0
	goto M
O:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 4))) = b
	*I(p.Add(a, v(u(s))+8)) = b
	*I(p.Add(a, v(u(b))+24)) = 0
	*I(p.Add(a, v(u(b))+12)) = s
	*I(p.Add(a, v(u(b))+8)) = aL
	goto e
}
func Fn9436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64 {
	a := m.M
	var a9, q, G, ba, bb, bc, bd, r, H, K, be, bf, bg, bh, s, g i
	var L, bi, bj, bk, bl, z, N, bm, bn, bo, bp, O, au, bq, av, br i
	var bs, bt, P, bu, bv, bw, bx, by, bz, aw, Q, R, T, ax, ay, U i
	var bA, bB, bC, bD, az, V, W, X, Y, bE, bF, bG, bH, A, Z, bI i
	var aA, b, h, aa, aB, aC, ab, bJ, bK, bL, bM, ac, ad, ae, af, ag i
	var aD, aE, ah, bN, bO, bP, bQ, t, aF, aG, ai, aH, aI, aj, bR, bS i
	var bT, bU, ak, aJ, aK, al, am, an, aL, ao, bV, bW, bX, bY, C, aM i
	var c, d, bZ, ap, b0, b1, b2, b3, aN, b4, b5, aO, w, b6, b7, b8 i
	var aq, b9, aP, aQ, ca, ar, aR, aS, x, aT, aU, as, D, at, aV, aW j
	var l, aX, n, aY, aZ, E, a0, a1, a2, a3, a4, cb, y, a5, a6, a7 j
	var F, e, o, cc, a8, f j
	a9 = m.G0
	q = a9 - 16
	m.G0 = q
	if 36 < u(l1) {
		goto f
	}
	if l1 == 1 {
		goto f
	}
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if G == ba {
		goto n
	}
	*I(p.Add(a, v(u(l0))+4)) = G + 1
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	r = bb
o:
	if u(r+-9) < 5 {
		goto g
	}
	switch r + -32 {
	case 0:
		goto g
	default:
	case 11, 13:
		goto p
	}
	s = r
	g = 0
h:
	if base.B2i32(l1 != 0)&base.B2i32(l1 != 16) != 0 {
		goto i
	}
	if s != 48 {
		goto i
	}
	L = *I(p.Add(a, v(u(l0))+4))
	bi = *I(p.Add(a, v(u(l0))+100))
	if L == bi {
		goto q
	}
	*I(p.Add(a, v(u(l0))+4)) = L + 1
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	z = bj
r:
	if z&-33 != 88 {
		goto s
	}
	N = *I(p.Add(a, v(u(l0))+4))
	bm = *I(p.Add(a, v(u(l0))+100))
	if N == bm {
		goto t
	}
	*I(p.Add(a, v(u(l0))+4)) = N + 1
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	O = bn
u:
	au = 16
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+i(k[8]))), 0, 1))))
	if u(bq) < u(au) {
		b = au
		h = O
		goto e
	}
	aq = 0
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	if b9 < aq {
		goto v
	}
	av = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = av + -1
	if l2 == 0 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+4)) = av + -2
	f = aq
c:
	m.G0 = q + 16
	return f
d:
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	if cc < 0 {
		goto w
	}
	b6 = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = b6 + -1
w:
	if v(o) < v(l3) {
		goto k
	}
	if base.I32_wrap_i64(l3)&1 != 0 {
		goto l
	}
	if w != 0 {
		goto l
	}
	b7 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(b7+28)), 0, 4))) = 68
	f = l3 + -1
	goto c
a:
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[8]))), 0, 1))))
	if u(c) <= u(bZ) {
		w = g
		o = e
		goto d
	}
x:
	ap = *I(p.Add(a, v(u(l0))+4))
	b0 = *I(p.Add(a, v(u(l0))+100))
	if ap == b0 {
		goto y
	}
	*I(p.Add(a, v(u(l0))+4)) = ap + 1
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	aN = b1
z:
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN+i(k[8]))), 0, 1))))
	if u(b4) < u(c) {
		goto x
	}
	b5 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(b5+28)), 0, 4))) = 68
	if l3&1 == 0 {
		goto A
	}
	aO = 0
B:
	w = aO
	o = l3
	goto d
e:
	if b&(b+-1) == 0 {
		goto C
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[8]))), 0, 1))))
	if u(b) <= u(aa) {
		af = h
		as = 0
		ag = aa
		goto D
	}
	aB = 0
	aC = aa
E:
	ab = *I(p.Add(a, v(u(l0))+4))
	bJ = *I(p.Add(a, v(u(l0))+100))
	if ab == bJ {
		goto F
	}
	*I(p.Add(a, v(u(l0))+4)) = ab + 1
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	ac = bK
G:
	ad = aC + aB*b
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac+i(k[8]))), 0, 1))))
	if u(b) <= u(ae) {
		goto H
	}
	if u(ad) < 119304647 {
		aB = ad
		aC = ae
		goto E
	}
H:
	af = ac
	as = base.I64_extend_i32_u(ad)
	ag = ae
D:
	if u(b) <= u(ag) {
		c = b
		d = af
		e = as
		goto a
	}
	D = base.I64_extend_i32_u(b)
	aD = af
	at = as
	aE = ag
I:
	aV = at * D
	aW = base.I64_extend_i32_u(aE) & 255
	if v(aW^-1) < v(aV) {
		c = b
		d = aD
		e = at
		goto a
	}
	ah = *I(p.Add(a, v(u(l0))+4))
	bN = *I(p.Add(a, v(u(l0))+100))
	if ah == bN {
		goto J
	}
	*I(p.Add(a, v(u(l0))+4)) = ah + 1
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	t = bO
K:
	l = aV + aW
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[8]))), 0, 1))))
	if u(b) <= u(aF) {
		c = b
		d = t
		e = l
		goto a
	}
	aX = 0
	n = 32
	aY = j(v(l) >> (uint(n) % 64))
	aZ = j(v(D) >> (uint(n) % 64))
	E = 4294967295
	a0 = l & E
	a1 = D & E
	a2 = a0 * a1
	a3 = j(v(a2)>>(uint(n)%64)) + a0*aZ
	a4 = a3&E + aY*a1
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = aX*D + aX*l + aY*aZ + j(v(a3)>>(uint(n)%64)) + j(v(a4)>>(uint(n)%64))
	*J(p.Add(a, u(q))) = a4<<(uint(n)%64) | a2&E
	cb = *J(p.Add(a, v(u(q))+8))
	if cb != 0 {
		c = b
		d = t
		e = l
		goto a
	}
	aD = t
	at = l
	aE = aF
	goto I
f:
	bI = m.G1
	aA = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(bI+aA)), 0, 4))) = aA
	f = 0
	goto c
p:
	if r == 45 {
		goto L
	}
	H = 0
M:
	K = *I(p.Add(a, v(u(l0))+4))
	be = *I(p.Add(a, v(u(l0))+100))
	if K == be {
		goto N
	}
	*I(p.Add(a, v(u(l0))+4)) = K + 1
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	s = bf
	g = H
	goto h
n:
	bc = Fn9435(m, l0)
	a = m.M
	bd = m.ExcPending
	if bd == 0 {
		r = bc
		goto o
	}
b:
	return 0
L:
	H = -1
	goto M
N:
	bg = Fn9435(m, l0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	s = bg
	g = H
	goto h
m:
	if Q != 10 {
		b = Q
		h = R
		goto e
	}
	T = R + -48
	if 9 < u(T) {
		X = T
		ar = 0
		goto O
	}
	ax = T
	ay = 0
P:
	U = *I(p.Add(a, v(u(l0))+4))
	bA = *I(p.Add(a, v(u(l0))+100))
	if U == bA {
		goto Q
	}
	*I(p.Add(a, v(u(l0))+4)) = U + 1
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	az = bB
R:
	V = ay*10 + ax
	W = az + -48
	if 9 < u(W) {
		goto S
	}
	if u(V) < 429496729 {
		ax = W
		ay = V
		goto P
	}
S:
	X = W
	ar = base.I64_extend_i32_u(V)
O:
	if 9 < u(X) {
		w = g
		o = ar
		goto d
	}
	aR = ar * 10
	aS = base.I64_extend_i32_u(X)
T:
	Y = *I(p.Add(a, v(u(l0))+4))
	bE = *I(p.Add(a, v(u(l0))+100))
	if Y == bE {
		goto U
	}
	*I(p.Add(a, v(u(l0))+4)) = Y + 1
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	A = bF
V:
	x = aR + aS
	Z = A + -48
	if 9 < u(Z) {
		goto W
	}
	if v(x) < 1844674407370955162 {
		goto X
	}
W:
	if 9 < u(Z) {
		w = g
		o = x
		goto d
	}
	c = 10
	d = A
	e = x
	goto a
i:
	if l1 != 0 {
		goto Y
	}
	P = 10
Z:
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[8]))), 0, 1))))
	if u(bu) < u(P) {
		Q = P
		R = s
		goto m
	}
	aQ = 0
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	if ca < aQ {
		goto aa
	}
	bv = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = bv + -1
aa:
	*J(p.Add(a, v(u(l0))+104)) = 0
	bw = *I(p.Add(a, v(u(l0))+40))
	bx = *I(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = base.I64_extend_i32_s(bw - bx)
	by = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+100)) = by
	bz = m.G1
	aw = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(bz+aw)), 0, 4))) = aw
	f = aQ
	goto c
q:
	bk = Fn9435(m, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	z = bk
	goto r
s:
	if l1 != 0 {
		Q = l1
		R = z
		goto m
	}
	b = 8
	h = z
	goto e
t:
	bo = Fn9435(m, l0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	O = bo
	goto u
j:
	aP = 0
	*J(p.Add(a, v(u(l0))+104)) = aP
	br = *I(p.Add(a, v(u(l0))+40))
	bs = *I(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = base.I64_extend_i32_s(br - bs)
	bt = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+100)) = bt
	f = aP
	goto c
v:
	if l2 != 0 {
		f = aq
		goto c
	}
	goto j
Y:
	P = l1
	goto Z
Q:
	bC = Fn9435(m, l0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	az = bC
	goto R
ab:
	c = 10
	d = A
	e = x
	goto a
U:
	bG = Fn9435(m, l0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	A = bG
	goto V
X:
	aT = x * 10
	aU = base.I64_extend_i32_u(Z)
	if v(aT) <= v(aU^-1) {
		aR = aT
		aS = aU
		goto T
	}
	goto ab
C:
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(i(u(b*23)>>5)&7)), 9721537, 1))))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[8]))), 0, 1))))
	if u(b) <= u(ai) {
		am = ai
		an = h
		y = 0
		goto ac
	}
	aH = ai
	aI = 0
ad:
	aj = *I(p.Add(a, v(u(l0))+4))
	bR = *I(p.Add(a, v(u(l0))+100))
	if aj == bR {
		goto ae
	}
	*I(p.Add(a, v(u(l0))+4)) = aj + 1
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	ak = bS
af:
	aJ = aI << (uint(aG) % 32)
	aK = i(j(aH) | j(aJ))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak+i(k[8]))), 0, 1))))
	if u(b) <= u(al) {
		goto ag
	}
	if u(aJ) < 134217728 {
		aH = al
		aI = aK
		goto ad
	}
ag:
	am = al
	an = ak
	y = base.I64_extend_i32_u(aK)
ac:
	if u(b) <= u(am) {
		c = b
		d = an
		e = y
		goto a
	}
	a5 = base.I64_extend_i32_u(aG)
	a6 = j(base.Ui64(j(-1)) >> (uint(a5) % 64))
	if v(a6) < v(y) {
		c = b
		d = an
		e = y
		goto a
	}
	aL = am
	a7 = y
ah:
	ao = *I(p.Add(a, v(u(l0))+4))
	bV = *I(p.Add(a, v(u(l0))+100))
	if ao == bV {
		goto ai
	}
	*I(p.Add(a, v(u(l0))+4)) = ao + 1
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	C = bW
aj:
	F = a7<<(uint(a5)%64) | base.I64_extend_i32_u(aL)&255
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+i(k[8]))), 0, 1))))
	if u(b) <= u(aM) {
		c = b
		d = C
		e = F
		goto a
	}
	if v(F) <= v(a6) {
		aL = aM
		a7 = F
		goto ah
	}
	c = b
	d = C
	e = F
	goto a
F:
	bL = Fn9435(m, l0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	ac = bL
	goto G
J:
	bP = Fn9435(m, l0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	t = bP
	goto K
ae:
	bT = Fn9435(m, l0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	ak = bT
	goto af
ai:
	bX = Fn9435(m, l0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	C = bX
	goto aj
y:
	b2 = Fn9435(m, l0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	aN = b2
	goto z
A:
	aO = g
	goto B
k:
	a8 = base.I64_extend_i32_s(w)
	f = o ^ a8 - a8
	goto c
l:
	if v(o) <= v(l3) {
		goto k
	}
	b8 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(b8+28)), 0, 4))) = 68
	f = l3
	goto c
}
func Fn15134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ae, aM, c, aN, af, aO, ag, aP, x, r, R, T, s, ah, d, ai i
	var aQ, g, aj, aR, U, aS, V, aT, aU, aV, aW, aX, W, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, a6, a7, ak, al, a8, a9, ba, bb, am, an, y i
	var X, ao, l, ap, bc, n, aq, Y, bd, be, bf, bg, bh, bi, bj, bk i
	var bl, bm, bn, ar, bo, bp, bq, br, z, bs, A, bt, bu, bv, bw, bx i
	var Z, by, as, bz, bA, bB, bC, bD, t, C, D, at, bE, bF, bG, bH i
	var au, e, bI, bJ, bK, av, bL, aw, ax, bM, bN, bO, ay, az, bP, bQ i
	var bR, bS, bT, aA, bU, aB, bV, bW, aC, bX, bY, aa, o, bZ, b0, b1 i
	var b2, b3, b4, q, b5, b6, b7, b8, b9, aD, ca, f, cb, cc, E, F i
	var aE, ab, G, ac, w, ad, cd, K, ce, L, cf, aF, cg, aG, aH, ch i
	var N, aI, aJ, ci, cj, aK, ck, aL, cl, cm, O, cn, P, Q, co i
	var cp, cq, cr, cs, ct, cu j
	_ = cf
	ae = 0
	aM = m.G0
	c = aM - 208
	m.G0 = c
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 16, 4)))
	if af == ae {
		ag = ae
		goto l
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ag = aO
l:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = 0
	*J(p.Add(a, v(u(c))+188)) = 0
	x = c + 40
	r = l2
	R = l4
	T = aP
	s = l1
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = r
	if r == 0 {
		goto e
	}
	if r == ag {
		goto e
	}
	if R == 0 {
		goto e
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 116, 4)))
	if ah != 0 {
		goto n
	}
	d = r
o:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 204, 4)))
	if ai != 0 {
		g = ai
		goto p
	}
	aQ = *I(p.Add(a, v(u(l0))+v(k[9])))
	g = aQ
p:
	aj = *I(p.Add(a, v(u(d))+12))
	aR = *I(p.Add(a, v(u(d))+16))
	U = Fn15129(m, d+456, aj, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if U == 0 {
		goto q
	}
	V = d + 452
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 8, 4)))
	aV = m.T0[aU].(func(*base.Module, i, i, i, i) i)(m, U, l1, V, l3)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	switch aV {
	case 0:
		goto r
	case 1:
		E = g
		F = s
		goto f
	default:
	}
q:
	W = Fn9646(m, c+32, aj)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 824, 4)))
	a0 = Fn15645(m, g, aZ, W)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto s
	}
	au = -1
	e = l1 & (a0 ^ au)
	bI = i(*S(p.Add(a, v(u(c))+43)))
	if au < bI {
		goto t
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	bK = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, bJ, bK&2147483647)
	a = m.M
t:
	if e != 0 {
		goto u
	}
	f = 0
b:
	cb = *I(p.Add(a, v(u(c))+200))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 4, 4)))
	r = cc
	R = R + -1
	T = g
	s = f
	goto m
c:
	Q = *I(p.Add(a, v(u(c))+188))
	if Q == 0 {
		goto v
	}
	*I(p.Add(a, v(u(c))+192)) = Q
	co = *I(p.Add(a, v(u(c))+196))
	Fn9018(m, Q, co-Q)
	a = m.M
v:
	m.G0 = c + 208
	return P
a:
	cm = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4)))
	if O == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4))) = O
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4)))
	Fn9018(m, O, cn-O)
	a = m.M
w:
	{
		m.ExcTag = u(cm)
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
	return 0
f:
	aE = 1
	if l5 != 0 {
		P = aE
		goto c
	}
	ab = c + 32
	if F == 0 {
		aJ = ab
		goto x
	}
	G = F
	ac = 0
	w = ab
y:
	if G&1 == 0 {
		N = w
		goto i
	}
	ad = 0
	cd = *I(p.Add(a, base.MemoryEA(m, 0, 17823956, 4)))
	K = cd + ac
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(K+4)), 0, 4)))
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(K+11)), 0, 1))))
	cf = base.B2i32(L < ad)
	if L < ad {
		goto z
	}
	aF = L
A:
	if 127 <= u(w-ab+aF) {
		N = w
		goto i
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if L < ad {
		goto B
	}
	aG = K
C:
	aH = Fn9465(m, w, aG)
	a = m.M
	ch = 8236
	*H(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 2))) = h(ch)
	N = aH + 2
i:
	aI = 1
	if u(aI) < u(G) {
		G = i(u(G) >> (uint(aI) % 32))
		ac = ac + 12
		w = N
		goto y
	}
	aJ = N + -2
x:
	ci = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))) = b(ci)
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 60, 4)))
	aK = *I(p.Add(a, v(u(c))+200))
	if aK != 0 {
		goto D
	}
	aL = 258350
E:
	*I(p.Add(a, v(u(c))+12)) = aL
	*I(p.Add(a, v(u(c))+8)) = cj
	*I(p.Add(a, v(u(c))+4)) = E + 100
	*I(p.Add(a, u(c))) = c + 32
	Fn52178(m, 1142, 0, c)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	P = aE
	goto c
e:
	a6 = *I(p.Add(a, v(u(c))+188))
	a7 = *I(p.Add(a, v(u(c))+192))
	if a6 == a7 {
		goto j
	}
	ak = 0
	*I(p.Add(a, v(u(c))+200)) = ak
	*B(p.Add(a, v(u(c))+40)) = b(ak)
	*I(p.Add(a, v(u(c))+32)) = l0
	al = 1
	*I(p.Add(a, v(u(c))+36)) = al
	a8 = Fn15792(m, c+32, l5^1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto d
	}
	if a8 == 0 {
		t = al
		C = T
		D = s
		goto g
	}
	ba = *I(p.Add(a, v(u(c))+192))
	bb = *I(p.Add(a, v(u(c))+188))
	am = T
	an = s
	y = bb
F:
	if y != ba {
		goto G
	}
	t = 0
	C = am
	D = an
g:
	at = 1
	bE = i(*B(p.Add(a, v(u(c))+40)))
	if bE != at {
		goto H
	}
	*I(p.Add(a, v(u(c))+160)) = 9969724
	bF = *I(p.Add(a, v(u(c))+32))
	Fn15035(m, bF+776, c+160)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto I
	}
H:
	if t == 0 {
		goto j
	}
	if t != 8 {
		P = at
		goto c
	}
	E = C
	F = D
	goto f
n:
	d = ah
	goto o
r:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	*I(p.Add(a, u(V))) = aX | 12351
	f = s
	goto b
s:
	a2 = i(m.ExcTag)
	cp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < a3 {
		goto J
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	a5 = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, a4, a5&2147483647)
	a = m.M
J:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(cp)
		m.ExcPending = 1
	}
	goto a
j:
	P = 0
	goto c
d:
	bz = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if bA != 1 {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4))) = 9969724
	bB = *I(p.Add(a, v(u(c))+32))
	Fn15035(m, bB+776, c+204)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto L
	}
K:
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	goto a
G:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, v(u(c))+200)) = X
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 116, 4)))
	if ao != 0 {
		goto M
	}
	l = X
N:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 204, 4)))
	if ap != 0 {
		n = ap
		goto O
	}
	bc = *I(p.Add(a, v(u(l0))+v(k[9])))
	n = bc
O:
	aq = *I(p.Add(a, v(u(l))+12))
	Y = Fn9646(m, c+160, aq)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto d
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 824, 4)))
	bf = Fn15645(m, n, be, Y)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto P
	}
	bl = i(*S(p.Add(a, v(u(c))+171)))
	if -1 < bl {
		goto Q
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	bn = *I(p.Add(a, v(u(c))+168))
	Fn9018(m, bm, bn&2147483647)
	a = m.M
Q:
	ar = 0
	bo = *I(p.Add(a, base.MemoryEA(m, 0, 17822424, 4)))
	bp = *I(p.Add(a, v(u(n))+20))
	bq = *I(p.Add(a, v(u(n))+40))
	br = *I(p.Add(a, v(u(l))+16))
	z = Fn15137(m, bo, bp, bq, aq, n+100, br, ar, ar)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto d
	}
	A = l1 & (bf ^ -1)
	if z != 0 {
		goto R
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 452, 4)))
	t = 8
	C = n
	D = A & (bt ^ -1)
	goto g
M:
	l = ao
	goto N
P:
	bh = i(m.ExcTag)
	cq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 171, 1))))
	if -1 < bi {
		goto S
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	bk = *I(p.Add(a, v(u(c))+168))
	Fn9018(m, bj, bk&2147483647)
	a = m.M
S:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(cq)
		m.ExcPending = 1
	}
	goto d
R:
	if l3 != 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 444, 4))) = z
	bu = 0
	bv = *I(p.Add(a, k[10]))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 448, 4))) = bv
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 452, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 36, 4)))
	Z = bw | bx
	*I(p.Add(a, v(u(l))+452)) = Z
	if A&(Z^-1) == bu {
		goto k
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 56, 4)))
	as = A & (by | Z ^ -1)
	if as != 0 {
		t = 8
		C = n
		D = as
		goto g
	}
k:
	am = n
	an = A
	y = y + 4
	goto F
L:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 452, 4)))
	if e&(av^-1) == 0 {
		f = e
		goto b
	}
	bL = *I(p.Add(a, v(u(d))+144))
	aw = 0
	ax = *I(p.Add(a, v(u(d))+172))
	if base.B2i32(bL != aw)&base.B2i32(ax == aw) != 0 {
		f = e
		goto b
	}
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1070, 1))))
	if bM&1 != 0 {
		f = e
		goto b
	}
	bN = *I(p.Add(a, v(u(d))+120))
	if bN != 0 {
		f = e
		goto b
	}
	bO = *I(p.Add(a, v(u(d))+156))
	if bO != 0 {
		f = e
		goto b
	}
	if ax != 0 {
		goto h
	}
	ay = *I(p.Add(a, v(u(d))+100))
	if ay == 0 {
		goto h
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	if az == 0 {
		goto h
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 332, 4)))
	if bP != 0 {
		*I(p.Add(a, v(u(d))+452)) = av | 12351
		f = e
		goto b
	}
h:
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 840, 4)))
	bR = *I(p.Add(a, v(u(g))+836))
	if bQ == bR {
		goto T
	}
	bS = 0
	*I(p.Add(a, v(u(d))+444)) = bS
	bT = *I(p.Add(a, base.MemoryEA(m, 0, 17822372, 4)))
	*I(p.Add(a, v(u(d))+448)) = bT
	aA = *I(p.Add(a, v(u(d))+12))
	*I(p.Add(a, v(u(c))+180)) = aA
	bU = Fn9478(m, aA)
	a = m.M
	*I(p.Add(a, v(u(c))+184)) = bU
	aB = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(c))+172)) = aB
	bV = Fn9478(m, aB)
	a = m.M
	*I(p.Add(a, v(u(c))+176)) = bV
	cs = *J(p.Add(a, v(u(c))+180))
	*J(p.Add(a, v(u(c))+24)) = cs
	ct = *J(p.Add(a, v(u(c))+172))
	*J(p.Add(a, v(u(c))+16)) = ct
	Fn15654(m, c+32, g, c+24, c+16)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aC = *I(p.Add(a, v(u(c))+32))
	if l3 == 0 {
		goto U
	}
	bX = *I(p.Add(a, v(u(c))+36))
	if bX|aC != 0 {
		goto V
	}
U:
	bY = *I(p.Add(a, v(u(d))+452))
	aa = bY | aC
	*I(p.Add(a, v(u(d))+452)) = aa
	if e&(aa^-1) != 0 {
		goto W
	}
V:
	o = *I(p.Add(a, v(u(c))+44))
	if o == 0 {
		goto X
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn15122(m, x, bZ)
	a = m.M
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	Fn15122(m, x, b0)
	a = m.M
	b1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 27, 1))))
	if -1 < b1 {
		goto Y
	}
	b2 = *I(p.Add(a, v(u(o))+16))
	b3 = *I(p.Add(a, v(u(o))+24))
	Fn9018(m, b2, b3&2147483647)
	a = m.M
Y:
	Fn9018(m, o, 32)
	a = m.M
X:
	f = e
	goto b
T:
	Fn15138(m, c+188, c+200)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	f = e
	goto b
W:
	b4 = *I(p.Add(a, v(u(c))+36))
	q = *I(p.Add(a, v(u(c))+44))
	if q == 0 {
		goto Z
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn15122(m, x, b5)
	a = m.M
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	Fn15122(m, x, b6)
	a = m.M
	b7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 27, 1))))
	if -1 < b7 {
		goto aa
	}
	b8 = *I(p.Add(a, v(u(q))+16))
	b9 = *I(p.Add(a, v(u(q))+24))
	Fn9018(m, b8, b9&2147483647)
	a = m.M
aa:
	Fn9018(m, q, 32)
	a = m.M
Z:
	aD = e & (b4 | aa ^ -1)
	if aD == 0 {
		f = e
		goto b
	}
	E = g
	F = aD
	goto f
z:
	aF = ce
	goto A
B:
	aG = cg
	goto C
D:
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 16, 4)))
	aL = ck
	goto E
}
func Fn15808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var R, bR, c, bS, ax, ay, bT, bU, az, aA, bV, aB, aC, bW, bX, aD i
	var aE, bY, aF, aG, bZ, b0, aH, aI, b1, b2, b3, b4, aJ, S, b5, b6 i
	var b7, aK, b8, aL, b9, aM, aN, ca, cb, aO, cc, t, T, aP, V, W i
	var X, w, aQ, aR, cd, aS, Y, aT, Z, aa, ab, x, aU, aV, ce, aW i
	var cf, ac, cg, aX, ch, l, ad, ci, cj, ck, y, aY, aZ, a0, d, n i
	var f, z, cl, a1, cm, a2, a3, cn, co, cp, A, cq, a4, cr, cs, ct i
	var cu, C, a5, cv, a6, a7, cw, cx, a8, cy, g, ae, cz, cA, af, ag i
	var ah, ai, cB, o, cC, a9, cD, ba, cE, cF, D, cG, bb, bc, aj, cH i
	var bd, be, cI, cJ, q, cK, cL, cM, ak, cN, r, cO, bf, cP, bg, cQ i
	var cR, E, cS, bh, cT, cU, cV, F, bi, bj, bk, s, e, al, bl, cW i
	var bm, cX, bn, bo, cY, cZ, c0, G, c1, bp, c2, c3, c4, c5, H, bq i
	var c6, br, bs, c7, c8, bt, c9, h, K, da, db, dc, dd, de, df, dg i
	var dh, di, bu, dj, dk, dl, bv, bw, dm, bx, by, dn, bz, bA, do, bB i
	var bC, dp, am, dq, dr, ds, L, dt, an, bD, ao, ap, aq, N, bE, bF i
	var du, bG, bH, ar, as, bI, at, au, av, O, bJ, bK, dv, bL, dw, dx i
	var P, dy, dz, dA, dB, aw, dC, dD, dE, dF, dG, dH, bM, Q, dI, dJ i
	var bN i
	var bO, bP, dK, dL, dM, dN, dO, bQ, dP, dQ, dR, dS j
	_, _, _, _, _ = cl, cW, dj, dG, dI
	R = 0
	bR = m.G0
	c = bR - 96
	m.G0 = c
	if l2 == R {
		ax = R
		goto w
	}
	bS = Fn9478(m, l2)
	a = m.M
	ax = bS
w:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l2 == ay {
		goto x
	}
	bT = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if bU != 1 {
		goto y
	}
	az = 0
	*I(p.Add(a, v(u(l1))+12)) = az
	*B(p.Add(a, v(u(l1))+16)) = b(az)
	Fn9058(m, ay)
	a = m.M
y:
	aA = 0
	*B(p.Add(a, v(u(l1))+16)) = b(aA)
	*I(p.Add(a, v(u(l1))+12)) = aA
	*I(p.Add(a, v(u(l1))+4)) = ax
	*I(p.Add(a, u(l1))) = l2
	*I(p.Add(a, v(u(l1))+8)) = bT
x:
	if l3 == 0 {
		aB = R
		goto z
	}
	bV = Fn9478(m, l3)
	a = m.M
	aB = bV
z:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if l3 == aC {
		goto A
	}
	bW = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))))
	if bX != 1 {
		goto B
	}
	aD = 0
	*I(p.Add(a, v(u(l1))+32)) = aD
	*B(p.Add(a, v(u(l1))+36)) = b(aD)
	Fn9058(m, aC)
	a = m.M
B:
	aE = 0
	*B(p.Add(a, v(u(l1))+36)) = b(aE)
	*I(p.Add(a, v(u(l1))+32)) = aE
	*I(p.Add(a, v(u(l1))+24)) = aB
	*I(p.Add(a, v(u(l1))+20)) = l3
	*I(p.Add(a, v(u(l1))+28)) = bW
A:
	if l4 != 0 {
		goto C
	}
	aF = 0
D:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if l4 == aG {
		goto E
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 1))))
	if b0 != 1 {
		goto F
	}
	aH = 0
	*I(p.Add(a, v(u(l1))+52)) = aH
	*B(p.Add(a, v(u(l1))+56)) = b(aH)
	Fn9058(m, aG)
	a = m.M
F:
	aI = 0
	*B(p.Add(a, v(u(l1))+56)) = b(aI)
	*I(p.Add(a, v(u(l1))+52)) = aI
	*I(p.Add(a, v(u(l1))+44)) = aF
	*I(p.Add(a, v(u(l1))+40)) = l4
	*I(p.Add(a, v(u(l1))+48)) = bZ
E:
	b1 = *I(p.Add(a, v(u(l1))+24))
	if b1 == 0 {
		goto G
	}
	b2 = *I(p.Add(a, v(u(l1))+20))
	S = b2
H:
	b5 = Fn9478(m, S)
	a = m.M
	b6 = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 1))))
	if b7 != 1 {
		goto I
	}
	aK = 0
	*I(p.Add(a, v(u(l1))+72)) = aK
	*B(p.Add(a, v(u(l1))+76)) = b(aK)
	b8 = *I(p.Add(a, v(u(l1))+60))
	Fn9058(m, b8)
	a = m.M
I:
	aL = 0
	*B(p.Add(a, v(u(l1))+76)) = b(aL)
	*I(p.Add(a, v(u(l1))+72)) = aL
	*I(p.Add(a, v(u(l1))+64)) = b5
	*I(p.Add(a, v(u(l1))+60)) = S
	*I(p.Add(a, v(u(l1))+68)) = b6
	b9 = i(*B(p.Add(a, base.MemoryEA(m, 0, 17822428, 1))))
	if b9 != 0 {
		goto J
	}
	aM = 228328
	aN = 61366
	ca = *I(p.Add(a, k[11]))
	cb = i(*B(p.Add(a, v(u(l1))+76)))
	if cb != 1 {
		goto K
	}
	aO = 0
	*I(p.Add(a, v(u(l1))+72)) = aO
	*B(p.Add(a, v(u(l1))+76)) = b(aO)
	cc = *I(p.Add(a, v(u(l1))+60))
	Fn9058(m, cc)
	a = m.M
K:
	t = 0
	*B(p.Add(a, v(u(l1))+76)) = b(t)
	*I(p.Add(a, v(u(l1))+72)) = t
	*I(p.Add(a, v(u(l1))+64)) = t
	*I(p.Add(a, v(u(l1))+60)) = 9359917
	*I(p.Add(a, v(u(l1))+68)) = ca
	T = Fn9478(m, aM)
	a = m.M
	if T == t {
		goto L
	}
	aP = 95
	if u(T) < u(aP) {
		goto M
	}
	V = aP
N:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 196, 4))) = V
	W = aM
	X = V
	w = l1 + 100
O:
	if X == 0 {
		goto P
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(aQ)
	aR = 1
	if aQ != 0 {
		W = W + aR
		X = X + -1
		w = w + aR
		goto O
	}
j:
	Y = Fn9478(m, aN)
	a = m.M
	if Y == 0 {
		goto Q
	}
	aT = 255
	if u(Y) < u(aT) {
		goto R
	}
	Z = aT
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 820, 4))) = Z
	aa = Z
	ab = aN
	x = l1 + 564
T:
	if aa == 0 {
		goto U
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(aU)
	aV = 1
	if aU != 0 {
		aa = aa + -1
		ab = ab + aV
		x = x + aV
		goto T
	}
k:
	cf = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 853, 1))) = b(cf)
	*I(p.Add(a, v(u(l1))+824)) = 2147483647
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 872, 4)))
	if ac == 0 {
		goto l
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4260, 4)))
	if cg != l1 {
		goto l
	}
	aX = 1
	base.AtomicStore32_8(m, ac, i(9081), aX)
	ch = *I(p.Add(a, v(u(l1))+872))
	base.AtomicStore32_8(m, ch, i(9082), aX)
l:
	bN = 0
V:
	m.G0 = c + 96
	return bN
C:
	bY = Fn9478(m, l4)
	a = m.M
	aF = bY
	goto D
G:
	b3 = *I(p.Add(a, v(u(l1))+40))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if b4 != 0 {
		goto W
	}
	aJ = 9359917
X:
	S = aJ
	goto H
W:
	aJ = b3
	goto X
J:
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 828, 4))) = l
	*J(p.Add(a, v(u(l1))+820)) = 0
	*B(p.Add(a, v(u(l1))+564)) = b(l)
	*I(p.Add(a, v(u(l1))+196)) = l
	*B(p.Add(a, v(u(l1))+100)) = b(l)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))) = b(l)
	ad = 1
	*I(p.Add(a, v(u(c))+88)) = ad
	*I(p.Add(a, v(u(c))+84)) = l0
	ci = Fn15792(m, c+84, 0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto d
	}
	if ci == 0 {
		Q = ad
		goto e
	}
	ck = 0
	y = *I(p.Add(a, k[12]))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	aZ = *I(p.Add(a, v(u(y))+4))
	if aZ < ck {
		goto Y
	}
	a0 = y + 8
Z:
	d = a0
	n = y
	f = aZ
	z = aY
aa:
	cl = base.B2i32(f < 0)
	if f < 0 {
		goto ab
	}
	a1 = n + 8
ac:
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	if f < 0 {
		goto ad
	}
	a2 = f
ae:
	if d == a1+a2*232 {
		Q = ad
		goto e
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	if a3 != 0 {
		goto af
	}
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if cn == 0 {
		goto m
	}
	af = n
	ag = f
	ah = z
n:
	d = d + 232
	n = af
	f = ag
	z = ah
	goto aa
L:
	aS = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 196, 4))) = aS
	*B(p.Add(a, v(u(l1))+100)) = b(aS)
	goto j
M:
	V = T
	goto N
P:
	cd = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(cd)
	goto j
Q:
	aW = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 820, 4))) = aW
	*B(p.Add(a, v(u(l1))+564)) = b(aW)
	goto k
R:
	Z = Y
	goto S
U:
	ce = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(ce)
	goto k
e:
	dI = Fn15793(m, c+84)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto o
	}
	bN = Q
	goto V
p:
	*I(p.Add(a, v(u(l1))+828)) = bM
	Q = aw
	goto e
d:
	dF = i(m.ExcTag)
	dS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dG = Fn15793(m, c+84)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto o
	}
	{
		m.ExcTag = u(dF)
		m.ExcVals[0] = v(dS)
		m.ExcPending = 1
	}
o:
	return 0
Y:
	a0 = aY
	goto Z
ag:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 836, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 840, 4)))
	if ai == cB {
		D = ai
		goto ah
	}
	o = ai
ai:
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9058(m, cC)
	a = m.M
	bO = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = bO
	a9 = o + 8
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	Fn9058(m, cD)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 8))) = bO
	ba = o + 16
	cE = *I(p.Add(a, v(u(l1))+840))
	if ba != cE {
		o = ba
		goto ai
	}
	cF = *I(p.Add(a, v(u(l1))+836))
	D = cF
ah:
	*J(p.Add(a, v(u(l1))+836)) = 0
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 844, 4)))
	bb = 0
	*I(p.Add(a, v(u(l1))+844)) = bb
	if D == bb {
		goto aj
	}
	Fn9018(m, D, cG-D)
	a = m.M
aj:
	*I(p.Add(a, v(u(c))+80)) = 0
	*J(p.Add(a, v(u(c))+72)) = 0
	bc = c + 56
	aj = *I(p.Add(a, v(u(d))+48))
	if aj != 0 {
		goto ak
	}
	bP = 0
al:
	*J(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 8))) = bP | base.I64_extend_i32_u(aj)
	dK = j(*U(p.Add(a, v(u(d))+4)))
	bd = *I(p.Add(a, u(d)))
	if bd != 0 {
		goto am
	}
	be = 9359917
an:
	*J(p.Add(a, base.MemoryEA(m, v(u(bc)), 8, 8))) = dK<<32 | base.I64_extend_i32_u(be)
	Fn15256(m, c+56, c+72)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto f
	}
	cJ = *I(p.Add(a, v(u(c))+72))
	q = cJ
ao:
	cK = *I(p.Add(a, v(u(c))+76))
	if q == cK {
		goto q
	}
	dL = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, v(u(c))+48)) = dL
	dM = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, v(u(c))+40)) = dM
	dN = *J(p.Add(a, v(u(c))+48))
	*J(p.Add(a, v(u(c))+16)) = dN
	dO = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+8)) = dO
	cL = Fn15646(m, l1, c+16, c+8, 0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto f
	}
	if cL == 0 {
		q = q + 16
		goto ao
	}
	ak = *I(p.Add(a, v(u(l1))+836))
	cN = *I(p.Add(a, v(u(l1))+840))
	if ak == cN {
		E = ak
		goto ap
	}
	r = ak
aq:
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9058(m, cO)
	a = m.M
	bQ = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = bQ
	bf = r + 8
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	Fn9058(m, cP)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 8))) = bQ
	bg = r + 16
	cQ = *I(p.Add(a, v(u(l1))+840))
	if bg != cQ {
		r = bg
		goto aq
	}
	cR = *I(p.Add(a, v(u(l1))+836))
	E = cR
ap:
	*J(p.Add(a, v(u(l1))+836)) = 0
	cS = *I(p.Add(a, v(u(l1))+844))
	bh = 0
	*I(p.Add(a, v(u(l1))+844)) = bh
	if E == bh {
		goto q
	}
	Fn9018(m, E, cS-E)
	a = m.M
q:
	cT = *I(p.Add(a, v(u(l1))+840))
	cU = *I(p.Add(a, v(u(l1))+836))
	if cT != cU {
		goto r
	}
	cV = 0
	F = *I(p.Add(a, k[13]))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	bj = *I(p.Add(a, v(u(F))+4))
	if bj < cV {
		goto ar
	}
	bk = F + 8
as:
	s = bj
	e = bk
	al = F
	bl = bi
at:
	cW = base.B2i32(s < 0)
	if s < 0 {
		goto au
	}
	bm = al + 8
av:
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4)))
	if s < 0 {
		goto aw
	}
	bn = s
ax:
	if e == bm+bn*36 {
		goto s
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	if bo == 0 {
		goto ay
	}
	if l2 == 0 {
		goto a
	}
	cY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if cY == 0 {
		goto a
	}
	cZ = Fn9471(m, l2, bo)
	a = m.M
	if cZ != 0 {
		goto a
	}
ay:
	c0 = m.G0
	G = c0 - 16
	m.G0 = G
	if l4 == 0 {
		goto g
	}
	c1 = *I(p.Add(a, v(u(e))+12))
	if c1 == 0 {
		goto g
	}
	bp = Fn15750(m, l4, G+12)
	a = m.M
	if bp == 0 {
		goto g
	}
	c2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 1))))
	if c2 != 0 {
		goto g
	}
	c3 = *I(p.Add(a, v(u(e))+12))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	c5 = *I(p.Add(a, v(u(e))+8))
	h = base.B2i32(c3&c4 == c5)
b:
	m.G0 = G + 16
	if h == 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if K == 0 {
		goto i
	}
	if l5 == 0 {
		goto a
	}
	da = base.AtomicLoad32_8u(m, i(0), i(17692616))
	if da != 1 {
		goto az
	}
	db = Fn9471(m, l5, K)
	a = m.M
	if db == 0 {
		goto i
	}
a:
	am = *I(p.Add(a, k[13]))
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4)))
	dr = *I(p.Add(a, v(u(am))+4))
	s = dr
	e = e + 36
	al = am
	bl = dq
	goto at
ab:
	a1 = z
	goto ac
ad:
	a2 = cm
	goto ae
m:
	cp = m.G0
	A = cp - 16
	m.G0 = A
	if l4 == 0 {
		goto h
	}
	cq = *I(p.Add(a, v(u(d))+12))
	if cq == 0 {
		goto h
	}
	a4 = Fn15750(m, l4, A+12)
	a = m.M
	if a4 == 0 {
		goto h
	}
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 1))))
	if cr != 0 {
		goto h
	}
	cs = *I(p.Add(a, v(u(d))+12))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	cu = *I(p.Add(a, v(u(d))+8))
	g = base.B2i32(cs&ct == cu)
c:
	m.G0 = A + 16
	if g != 0 {
		goto ag
	}
	ae = *I(p.Add(a, k[12]))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4)))
	cA = *I(p.Add(a, v(u(ae))+4))
	af = ae
	ag = cA
	ah = cz
	goto n
af:
	co = Fn9471(m, l2, a3)
	a = m.M
	if co != 0 {
		af = n
		ag = f
		ah = z
		goto n
	}
	goto m
h:
	C = *I(p.Add(a, u(d)))
	if C == 0 {
		g = 1
		goto c
	}
	if l3 == 0 {
		goto aA
	}
	a5 = 0
	cv = *I(p.Add(a, k[11]))
	a6 = Fn15753(m, cv, l3, C)
	a = m.M
	a7 = base.B2i32(a6 == a5)
	if a6 == a5 {
		g = a7
		goto c
	}
	if l4 == 0 {
		g = a7
		goto c
	}
aB:
	cw = Fn9478(m, l4)
	a = m.M
	cx = Fn9478(m, C)
	a = m.M
	a8 = 0
	cy = Fn52146(m, l4, cw, C, cx, a8, 92, 95, 37)
	a = m.M
	g = base.B2i32(cy == a8)
	goto c
aA:
	if l4 != 0 {
		goto aB
	}
	g = 0
	goto c
ak:
	cH = Fn9478(m, aj)
	a = m.M
	bP = base.I64_extend_i32_u(cH) << 32
	goto al
am:
	be = bd
	goto an
r:
	if l2 == 0 {
		goto t
	}
	an = Fn9478(m, l2)
	a = m.M
	if an == 0 {
		goto t
	}
	bD = 95
	if u(an) < u(bD) {
		goto aC
	}
	ao = bD
aD:
	*I(p.Add(a, v(u(l1))+196)) = ao
	ap = l2
	aq = ao
	N = l1 + 100
aE:
	if aq == 0 {
		goto aF
	}
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(bE)
	bF = 1
	if bE != 0 {
		ap = ap + bF
		aq = aq + -1
		N = N + bF
		goto aE
	}
u:
	bH = *I(p.Add(a, u(d)))
	if bH != 0 {
		goto aG
	}
	ar = 9359917
aH:
	as = Fn9478(m, ar)
	a = m.M
	if as == 0 {
		goto aI
	}
	bI = 255
	if u(as) < u(bI) {
		goto aJ
	}
	at = bI
aK:
	*I(p.Add(a, v(u(l1))+820)) = at
	au = ar
	av = at
	O = l1 + 564
aL:
	if av == 0 {
		goto aM
	}
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(bJ)
	bK = 1
	if bJ != 0 {
		au = au + bK
		av = av + -1
		O = O + bK
		goto aL
	}
v:
	dw = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 1))))
	*B(p.Add(a, v(u(l1))+832)) = b(dw)
	dx = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 125, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 852, 1))) = b(dx)
	P = *I(p.Add(a, v(u(c))+72))
	if P == 0 {
		goto aN
	}
	*I(p.Add(a, v(u(c))+76)) = P
	dy = *I(p.Add(a, v(u(c))+80))
	Fn9018(m, P, dy-P)
	a = m.M
aN:
	dz = *I(p.Add(a, v(u(l1))+840))
	dA = *I(p.Add(a, v(u(l1))+836))
	if dz != dA {
		goto aO
	}
	Q = 0
	goto e
f:
	ds = i(m.ExcTag)
	dQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if L == 0 {
		goto aP
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = L
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	Fn9018(m, L, dt-L)
	a = m.M
aP:
	{
		m.ExcTag = u(ds)
		m.ExcVals[0] = v(dQ)
		m.ExcPending = 1
	}
	goto d
ar:
	bk = bi
	goto as
s:
	dg = *I(p.Add(a, v(u(d))+24))
	dh = *I(p.Add(a, k[14]))
	Fn15809(m, c+32, dh, d)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l1))+824)) = dg
	bu = l1 + 860
	if bu == c+32 {
		goto aQ
	}
	dj = Fn15676(m, bu, c+32)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto aR
	}
aQ:
	bz = c + 32
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 4, 4)))
	if bA == 0 {
		goto aS
	}
	do = Fn15674(m, bA)
	a = m.M
	Fn9018(m, do, 20)
	a = m.M
aS:
	*I(p.Add(a, v(u(bz))+4)) = 0
	bB = c + 32
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 4, 4)))
	if bC == 0 {
		goto aT
	}
	dp = Fn15674(m, bC)
	a = m.M
	Fn9018(m, dp, 20)
	a = m.M
aT:
	*I(p.Add(a, v(u(bB))+4)) = 0
	goto r
au:
	bm = bl
	goto av
aw:
	bn = cX
	goto ax
g:
	H = *I(p.Add(a, u(e)))
	if H == 0 {
		h = 1
		goto b
	}
	if l3 == 0 {
		goto aU
	}
	bq = 0
	c6 = *I(p.Add(a, k[11]))
	br = Fn15753(m, c6, l3, H)
	a = m.M
	bs = base.B2i32(br == bq)
	if br == bq {
		h = bs
		goto b
	}
	if l4 == 0 {
		h = bs
		goto b
	}
aV:
	c7 = Fn9478(m, l4)
	a = m.M
	c8 = Fn9478(m, H)
	a = m.M
	bt = 0
	c9 = Fn52146(m, l4, c7, H, c8, bt, 92, 95, 37)
	a = m.M
	h = base.B2i32(c9 == bt)
	goto b
aU:
	if l4 != 0 {
		goto aV
	}
	h = 0
	goto b
i:
	df = *I(p.Add(a, v(u(e))+24))
	*I(p.Add(a, v(u(l1))+828)) = df
	goto s
az:
	dc = Fn9478(m, l5)
	a = m.M
	dd = Fn9478(m, K)
	a = m.M
	de = Fn52146(m, l5, dc, K, dd, 0, 92, 95, 37)
	a = m.M
	if de != 0 {
		goto a
	}
	goto i
aR:
	dl = i(m.ExcTag)
	dP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bv = c + 32
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 4, 4)))
	if bw == 0 {
		goto aW
	}
	dm = Fn15674(m, bw)
	a = m.M
	Fn9018(m, dm, 20)
	a = m.M
aW:
	*I(p.Add(a, v(u(bv))+4)) = 0
	bx = c + 32
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 4, 4)))
	if by == 0 {
		goto aX
	}
	dn = Fn15674(m, by)
	a = m.M
	Fn9018(m, dn, 20)
	a = m.M
aX:
	*I(p.Add(a, v(u(bx))+4)) = 0
	{
		m.ExcTag = u(dl)
		m.ExcVals[0] = v(dP)
		m.ExcPending = 1
	}
	goto f
t:
	bG = 0
	*I(p.Add(a, v(u(l1))+196)) = bG
	*B(p.Add(a, v(u(l1))+100)) = b(bG)
	goto u
aC:
	ao = an
	goto aD
aF:
	du = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(du)
	goto u
aI:
	bL = 0
	*I(p.Add(a, v(u(l1))+820)) = bL
	*B(p.Add(a, v(u(l1))+564)) = b(bL)
	goto v
aG:
	ar = bH
	goto aH
aJ:
	at = as
	goto aK
aM:
	dv = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(dv)
	goto v
aO:
	Fn15648(m, l1)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto d
	}
	aw = 0
	if l5 == aw {
		bM = aw
		goto p
	}
	*I(p.Add(a, v(u(c))+24)) = l5
	dC = Fn9478(m, l5)
	a = m.M
	*I(p.Add(a, v(u(c))+28)) = dC
	dR = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = dR
	dD = Fn15650(m, l1, c, 1)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto d
	}
	bM = dD
	goto p
}
func Fn16095(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, c, k, ak, al, am, E, an, F, d, G, ao, ap, aq, ar, as i
	var H, K, at, au, av, aw, ax, ay, az, aA, aB, l, L, aC, q, aD i
	var N, aE, O, aF, x, r, P, aG, aH, s, aI, Q, aJ, y, R, aK i
	var aL, g, aM, aN, aO, aP, aQ, aR, T, aS, aT, aU, aV, aW, aX, aY i
	var z, e, aZ, a0, a1, a2, a3, A, U, a4, a5, a6, a7, f, a8, a9 i
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, V, bo i
	var bp, bq, br, bs, n, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, W i
	var bD, bE, bF, bG, bH, h, bI, bJ, bK, bL, bM, bN, bO, X, bP, bQ i
	var t, bR, C, bS, w, Y, bT, Z, o, D, bU, aa, bV, bW, ab, bX i
	var bY, bZ, ac, ad, b0, ae, af, b1, b2, b3, b4, b5, ag, b6, b7, b8 i
	var ah, b9, ca, cb, cc, cd, ce, cf, cg, ch, ai i
	var ci, cj, ck, cl, cm, cn, co j
	_, _, _ = aD, aI, bR
	aj = m.G0
	c = aj - 864
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 1))))
	if ak != 1 {
		z = k
		goto e
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 46, 1))))
	if al != 0 {
		z = k
		goto e
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	E = *I(p.Add(a, u(l2)))
	an = base.I32_div_s(am-E, i(24))
	F = *I(p.Add(a, v(u(k))+40))
	if u(an) < u(F) {
		goto b
	}
	d = E + F*24
	G = d + -24
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(d+-13)), 0, 1))))
	if ao < 0 {
		goto h
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d+-16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 4))) = ap
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = ci
i:
	H = d + -12
	K = c + 108
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(d+-1)), 0, 1))))
	if at < 0 {
		goto j
	}
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = cj
	au = *I(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+116)), 0, 4))) = au
k:
	l = c + 96
	L = 12
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	aD = base.B2i32(q < 0)
	if q < 0 {
		goto l
	}
	N = q
m:
	switch N {
	case 0:
		x = L
		goto f
	case 1:
		goto n
	default:
	}
o:
	x = 0
f:
	r = l + x
	P = *I(p.Add(a, v(u(l0))+8))
	aG = *I(p.Add(a, v(u(l0))+4))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	aI = base.B2i32(s < 0)
	if s < 0 {
		goto p
	}
	Q = r
q:
	aJ = *I(p.Add(a, v(u(r))+4))
	if s < 0 {
		goto r
	}
	y = s
s:
	R = Fn52155(m, aG, Q, y)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = R
	if R != 0 {
		goto u
	}
	T = 0
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = T
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 119, 1))))
	if -1 < aS {
		goto w
	}
	aT = *I(p.Add(a, v(u(c))+108))
	aU = *I(p.Add(a, v(u(c))+116))
	Fn9018(m, aT, aU&2147483647)
	a = m.M
w:
	aV = i(*S(p.Add(a, v(u(c))+107)))
	if -1 < aV {
		goto x
	}
	aW = *I(p.Add(a, v(u(c))+96))
	aX = *I(p.Add(a, v(u(c))+104))
	Fn9018(m, aW, aX&2147483647)
	a = m.M
x:
	aY = *I(p.Add(a, v(u(l0))+8))
	z = aY
e:
	e = Fn26321(m, 0, z, 7)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if e != 0 {
		goto y
	}
	a0 = *I(p.Add(a, v(u(l0))+8))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = a1
	Fn52178(m, 1524, 0, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
b:
	ai = 1
z:
	m.G0 = c + 864
	return ai
h:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(d+-20)), 0, 4)))
	Fn7948(m, c+96, aq, ar)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		goto i
	}
a:
	return 0
j:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 4)))
	Fn7948(m, K, av, aw)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		goto k
	}
	ay = i(m.ExcTag)
	ck = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	if -1 < az {
		goto A
	}
	aA = *I(p.Add(a, v(u(c))+96))
	aB = *I(p.Add(a, v(u(c))+104))
	Fn9018(m, aA, aB&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(ck)
		m.ExcPending = 1
	}
	goto a
t:
	aL = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	g = c + 96
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 23, 1))))
	if -1 < aM {
		goto B
	}
	aN = *I(p.Add(a, v(u(g))+12))
	aO = *I(p.Add(a, v(u(g))+20))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
B:
	aP = i(*S(p.Add(a, v(u(g))+11)))
	if -1 < aP {
		goto C
	}
	aQ = *I(p.Add(a, u(g)))
	aR = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
C:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	goto a
n:
	aE = *I(p.Add(a, u(l)))
	if q < 0 {
		goto D
	}
	O = l
E:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if aF == 42 {
		x = L
		goto f
	}
	goto o
l:
	N = aC
	goto m
D:
	O = aE
	goto E
p:
	Q = aH
	goto q
r:
	y = aJ
	goto s
u:
	T = y
	goto v
y:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	if U&3 == 0 {
		goto F
	}
	a4 = *I(p.Add(a, u(l0)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 48, 4)))
	a6 = m.T0[a5].(func(*base.Module, i) i)(m, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+8))
	if a6 == 0 {
		goto G
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = a8
	Fn52178(m, 4054, 0, c+32)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn26325(m, 0, e)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
H:
	ce = i(*S(p.Add(a, v(u(c))+107)))
	if -1 < ce {
		goto I
	}
	cf = *I(p.Add(a, v(u(c))+96))
	cg = *I(p.Add(a, v(u(c))+104))
	Fn9018(m, cf, cg&2147483647)
	a = m.M
I:
	Fn26325(m, 0, e)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto b
J:
	ca = i(*S(p.Add(a, v(u(c))+107)))
	if -1 < ca {
		goto K
	}
	cb = *I(p.Add(a, v(u(c))+96))
	cc = *I(p.Add(a, v(u(c))+104))
	Fn9018(m, cb, cc&2147483647)
	a = m.M
K:
	Fn26325(m, 0, e)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto b
d:
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 1))))
	if bI != 1 {
		goto L
	}
	bJ = *I(p.Add(a, v(u(h))+12))
	bK = *I(p.Add(a, v(u(h))+8))
	base.MemoryFill(m, c+96, i(0), i(766))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = 766
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+80)) = 0
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 47, 1))))
	if bL != 1 {
		o = bJ
		D = bK
		goto M
	}
	bM = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4276, 1))) = b(bM)
	bN = *I(p.Add(a, v(u(l1))+1948))
	Fn16133(m, c+80, bN)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto c
	}
	X = *I(p.Add(a, v(u(l0))+8))
	bP = *I(p.Add(a, v(u(l0))+4))
	bQ = *I(p.Add(a, v(u(c))+80))
	t = i(*S(p.Add(a, v(u(c))+91)))
	bR = base.B2i32(t < 0)
	if t < 0 {
		goto N
	}
	C = c + 80
O:
	bS = *I(p.Add(a, v(u(c))+84))
	if t < 0 {
		goto P
	}
	w = t
Q:
	Y = Fn52155(m, bP, C, w)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 4))) = Y
	if Y != 0 {
		goto R
	}
	Z = 0
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 20, 4))) = Z
	o = w
	D = C
M:
	bU = *I(p.Add(a, v(u(A))+12))
	aa = m.T0[bU].(func(*base.Module, i, i, i, i) i)(m, c+96, c+92, D, o)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
	if aa == 0 {
		goto T
	}
	Fn26325(m, 0, e)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto c
	}
U:
	b6 = i(*S(p.Add(a, v(u(c))+91)))
	if -1 < b6 {
		goto V
	}
	b7 = *I(p.Add(a, v(u(c))+80))
	b8 = *I(p.Add(a, v(u(c))+88))
	Fn9018(m, b7, b8&2147483647)
	a = m.M
V:
	if aa != 0 {
		goto b
	}
L:
	ah = 0
	Fn26325(m, ah, e)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ai = ah
	goto z
F:
	n = *I(p.Add(a, v(u(l0))+8))
	if U&4 == 0 {
		h = n
		goto d
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	if bt != 0 {
		goto W
	}
	bu = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 52, 1))) = b(bu)
W:
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 1))))
	if bv != 1 {
		h = n
		goto d
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 4, 4)))
	Fn16079(m, c+96, bx)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	bB = *I(p.Add(a, v(u(l0))+8))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	*I(p.Add(a, v(u(c))+20)) = bC
	if bA < 0 {
		goto X
	}
	W = c + 96
Y:
	*I(p.Add(a, v(u(c))+16)) = W
	Fn52178(m, 4053, 0, c+16)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto Z
	}
	goto J
G:
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 1))))
	if bb != 0 {
		goto aa
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 53, 1))))
	if bc != 1 {
		goto ab
	}
aa:
	bd = *I(p.Add(a, u(f)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = bd
	Fn52178(m, 4054, 0, c+48)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn26325(m, 0, e)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
ab:
	bg = i(*B(p.Add(a, v(u(A))+24)))
	if bg&2 == 0 {
		h = f
		goto d
	}
	bh = *I(p.Add(a, u(f)))
	bi = *I(p.Add(a, v(u(f))+40))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 4, 4)))
	Fn16079(m, c+96, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	*I(p.Add(a, v(u(c))+68)) = bi
	*I(p.Add(a, v(u(c))+64)) = bh
	if bn < 0 {
		goto ac
	}
	V = c + 96
ad:
	*I(p.Add(a, v(u(c))+72)) = V
	Fn52178(m, 4052, 0, c+64)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto ae
	}
	goto H
ac:
	V = bm
	goto ad
ae:
	bp = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	if -1 < bq {
		goto af
	}
	br = *I(p.Add(a, v(u(c))+96))
	bs = *I(p.Add(a, v(u(c))+104))
	Fn9018(m, br, bs&2147483647)
	a = m.M
af:
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
	goto a
X:
	W = bz
	goto Y
Z:
	bE = i(m.ExcTag)
	cn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	if -1 < bF {
		goto ag
	}
	bG = *I(p.Add(a, v(u(c))+96))
	bH = *I(p.Add(a, v(u(c))+104))
	Fn9018(m, bG, bH&2147483647)
	a = m.M
ag:
	{
		m.ExcTag = u(bE)
		m.ExcVals[0] = v(cn)
		m.ExcPending = 1
	}
	goto a
ah:
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = af
	if af != 0 {
		goto ai
	}
	ag = 0
aj:
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 4))) = ag
	goto U
c:
	b2 = i(m.ExcTag)
	co = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 91, 1))))
	if -1 < b3 {
		goto ak
	}
	b4 = *I(p.Add(a, v(u(c))+80))
	b5 = *I(p.Add(a, v(u(c))+88))
	Fn9018(m, b4, b5&2147483647)
	a = m.M
ak:
	{
		m.ExcTag = u(b2)
		m.ExcVals[0] = v(co)
		m.ExcPending = 1
	}
	goto a
N:
	C = bQ
	goto O
P:
	w = bS
	goto Q
R:
	Z = w
	goto S
T:
	ab = *I(p.Add(a, v(u(c))+92))
	if ab != 0 {
		goto al
	}
	ac = 9359917
am:
	if o == 0 {
		goto g
	}
	if o == 0 {
		goto g
	}
	base.MemoryFill(m, D, i(0), o)
g:
	ad = *I(p.Add(a, v(u(l0))+8))
	b0 = *I(p.Add(a, v(u(l0))+4))
	ae = *I(p.Add(a, v(u(c))+92))
	af = Fn52155(m, b0, ac, ae)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto c
	}
	goto ah
al:
	bX = *I(p.Add(a, v(u(l0))+4))
	bY = Fn52155(m, bX, c+96, ab)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto c
	}
	ac = bY
	goto am
ai:
	ag = ae
	goto aj
}
func Fn16344(m *base.Module, l0 int32) int32 {
	a := m.M
	var bM, bN, c, bO, bP, bQ, bR, l, bS, bT, bU, aD, aE, ab, bV, aF i
	var f, bW, ac, bX, n, bY, aG, bZ, aH, b0, b1, y, b2, aI, b3, ad i
	var b4, b5, aJ, b6, aK, b7, b8, b9, ca, cb, cc, z, aL, aM, d, aN i
	var ae, A, cd, aO, ce, aP, cf, C, cg, D, aQ, af, E, ch, ag, ci i
	var F, cj, aR, aS, ck, ah, aT, ai, h, aj, o, aU, aV, aW, aX, G i
	var H, aY, aZ, cl, a0, a1, cm, ak, a2, al, k, am, an, K, ao, cn i
	var co, a3, a4, a5, a6, L, N, cp, cq, cr, a7, a8, cs, O, ct, a9 i
	var cu, ba, cv, bb, P, cw, bc, cx, bd, cy, cz, cA, be, cB, cC, cD i
	var cE, cF, cG, cH, bf, bg, cI, cJ, cK, cL, cM, cN, cO, cP, bh, bi i
	var Q, cQ, cR, bj, g, ap, cS, q, cT, bk, cU, bl, cV, cW, R, cX i
	var bm, bn, bo, aq, cY, bp, bq, T, r, br, ar, cZ, bs, c0, as, bt i
	var c1, at, c2, bu, U, s, bv, au, c3, bw, c4, av, bx, c5, e, c6 i
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm i
	var dn, do, dp, dq, dr, ds, by, V, t, bz, aw, dt, bA, du, ax, bB i
	var dv, dw, bC, W, w, bD, ay, dx, bE, dy, az, bF, dz, dA, dB, dC i
	var dD, X, dE, dF, dG, dH, dI, dJ, Y, bG, Z, x, bH, aA, dK, bI i
	var dL, aB, bJ, dM, dN, dO, dP, aa, dQ, aC, dR, dS, dT, dU i
	var bK, dV, dW, dX, dY, bL, dZ, d0, d1, d2, d3 j
	_, _, _, _ = cg, cj, ct, cw
	bM = 0
	bN = m.G0
	c = bN - 192
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 1))) = b(bM)
	*I(p.Add(a, v(u(c))+180)) = 1
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, v(u(c))+176)) = bO
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	bQ = Fn15792(m, c+176, bP)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto j
	}
	if bQ != 0 {
		goto o
	}
	aC = 1
k:
	dR = i(*B(p.Add(a, v(u(c))+184)))
	if dR != 1 {
		goto p
	}
	*I(p.Add(a, v(u(c))+84)) = 9969724
	dS = *I(p.Add(a, v(u(c))+176))
	Fn15035(m, dS+776, c+84)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto q
	}
p:
	m.G0 = c + 192
	return aC
c:
	*I(p.Add(a, v(u(c))+84)) = c + 140
	bG = c + 84
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if x == 0 {
		goto r
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	if x == bH {
		aB = x
		bJ = Z
		goto s
	}
	aA = bH + -40
t:
	dK = Fn15513(m, aA)
	a = m.M
	if x != dK {
		aA = aA + -40
		goto t
	}
	bI = *I(p.Add(a, u(bG)))
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	aB = dL
	bJ = bI
s:
	*I(p.Add(a, v(u(Z))+4)) = x
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 8, 4)))
	Fn9018(m, aB, dM-aB)
	a = m.M
r:
	dN = i(*S(p.Add(a, v(u(c))+163)))
	if -1 < dN {
		goto u
	}
	dO = *I(p.Add(a, v(u(c))+152))
	dP = *I(p.Add(a, v(u(c))+160))
	Fn9018(m, dO, dP&2147483647)
	a = m.M
u:
	aa = *I(p.Add(a, v(u(c))+164))
	if aa == 0 {
		aC = Y
		goto k
	}
	*I(p.Add(a, v(u(c))+168)) = aa
	dQ = *I(p.Add(a, v(u(c))+172))
	Fn9018(m, aa, dQ-aa)
	a = m.M
	aC = Y
	goto k
j:
	dF = i(m.ExcTag)
	d3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dG = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 1))))
	if dG != 1 {
		goto v
	}
	*I(p.Add(a, v(u(c))+164)) = 9969724
	dH = *I(p.Add(a, v(u(c))+176))
	Fn15035(m, dH+776, c+164)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto w
	}
v:
	{
		m.ExcTag = u(dF)
		m.ExcVals[0] = v(d3)
		m.ExcPending = 1
	}
l:
	return 0
o:
	l = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(c))+172)) = 0
	*J(p.Add(a, v(u(c))+164)) = 0
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 840, 4)))
	bT = *I(p.Add(a, v(u(l))+836))
	Fn16347(m, c+164, (bS-bT)>>4)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	aD = *I(p.Add(a, v(u(l))+836))
	aE = *I(p.Add(a, v(u(l))+840))
	if aD == aE {
		goto x
	}
	ab = aD
y:
	Fn15101(m, c+164, ab)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	aF = ab + 16
	if aF != aE {
		ab = aF
		goto y
	}
x:
	f = *I(p.Add(a, v(u(l0))+4))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 836, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 840, 4))) = bW
	ac = *I(p.Add(a, v(u(f))+836))
	bX = *I(p.Add(a, v(u(f))+840))
	if ac == bX {
		y = ac
		goto z
	}
	n = ac
A:
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9058(m, bY)
	a = m.M
	bK = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = bK
	aG = n + 8
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	Fn9058(m, bZ)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = bK
	aH = n + 16
	b0 = *I(p.Add(a, v(u(f))+840))
	if aH != b0 {
		n = aH
		goto A
	}
	b1 = *I(p.Add(a, v(u(f))+836))
	y = b1
z:
	*J(p.Add(a, v(u(f))+836)) = 0
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 844, 4)))
	aI = 0
	*I(p.Add(a, v(u(f))+844)) = aI
	if y == aI {
		goto B
	}
	Fn9018(m, y, b2-y)
	a = m.M
B:
	b3 = *I(p.Add(a, u(l0)))
	ad = Fn26130(m, b3)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	Fn15093(m, c+152, ad)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	*J(p.Add(a, v(u(c))+140)) = 0
	aJ = 0
	*I(p.Add(a, v(u(c))+148)) = aJ
	b6 = *I(p.Add(a, base.MemoryEA(m, 0, 17821776, 4)))
	aK = Fn15069(m, b6, c+152)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto d
	}
	if aK == 0 {
		Y = aJ
		goto c
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 20, 4)))
	*I(p.Add(a, v(u(c))+136)) = b8
	Fn15094(m, c+136, c+140)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+132)) = 0
	*J(p.Add(a, v(u(c))+124)) = 0
	Fn15062(m, c+124)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *I(p.Add(a, v(u(c))+128))
	cc = *I(p.Add(a, v(u(c))+124))
	z = cc
C:
	if z != cb {
		goto D
	}
	aL = *I(p.Add(a, v(u(c))+144))
	aM = *I(p.Add(a, v(u(c))+140))
	if aL == aM {
		goto e
	}
	d = aM
	aN = aL
	ae = 0
E:
	if d == aN {
		goto F
	}
	A = *I(p.Add(a, v(u(l0))+12))
	if A == 0 {
		goto f
	}
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	if cd == 0 {
		goto f
	}
	aO = *I(p.Add(a, u(A)))
	ce = *I(p.Add(a, v(u(A))+4))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 4)))
	if aO == aP {
		goto f
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	cg = base.B2i32(C < 0)
	if C < 0 {
		goto G
	}
	D = C
H:
	aQ = d + 12
	af = aO
I:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if ch != D {
		goto g
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
	cj = base.B2i32(F < 0)
	if F < 0 {
		goto J
	}
	aR = F
K:
	if ag != aR {
		goto g
	}
	aS = *I(p.Add(a, u(E)))
	ck = *I(p.Add(a, u(d)))
	if C < 0 {
		goto L
	}
	ah = d
M:
	if D != 0 {
		goto N
	}
	a0 = 0
O:
	if a0 != 0 {
		goto g
	}
	a1 = *I(p.Add(a, v(u(E))+8))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	if F < 0 {
		goto P
	}
	ak = aQ
Q:
	if ag != 0 {
		goto R
	}
	a7 = 0
S:
	if a7 == 0 {
		at = ae
		goto m
	}
g:
	a8 = *I(p.Add(a, u(af)))
	if a8 != aP {
		af = a8
		goto I
	}
f:
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	ct = base.B2i32(O < 0)
	if O < 0 {
		goto T
	}
	a9 = d
U:
	*I(p.Add(a, v(u(c))+76)) = a9
	cu = *I(p.Add(a, v(u(d))+4))
	if O < 0 {
		goto V
	}
	ba = O
W:
	*I(p.Add(a, v(u(c))+80)) = ba
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	bb = d + 12
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
	cw = base.B2i32(P < 0)
	if P < 0 {
		goto X
	}
	bc = bb
Y:
	*I(p.Add(a, v(u(c))+68)) = bc
	cx = *I(p.Add(a, v(u(d))+16))
	if P < 0 {
		goto Z
	}
	bd = P
aa:
	*I(p.Add(a, v(u(c))+72)) = bd
	cy = *I(p.Add(a, v(u(l0))+4))
	dV = *J(p.Add(a, v(u(c))+76))
	*J(p.Add(a, v(u(c))+48)) = dV
	dW = *J(p.Add(a, v(u(c))+68))
	*J(p.Add(a, v(u(c))+40)) = dW
	cz = Fn15646(m, cy, c+48, c+40, 1)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 0 {
		goto ab
	}
	at = 0
m:
	c2 = *I(p.Add(a, v(u(c))+144))
	d = d + 40
	aN = c2
	ae = at
	goto E
b:
	dD = i(m.ExcTag)
	d2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	if X == 0 {
		goto ac
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = X
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4)))
	Fn9018(m, X, dE-X)
	a = m.M
ac:
	{
		m.ExcTag = u(dD)
		m.ExcVals[0] = v(d2)
		m.ExcPending = 1
	}
	goto j
d:
	dw = i(m.ExcTag)
	d1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = c + 140
	bC = c + 124
	W = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if w == 0 {
		goto ad
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if w == bD {
		az = w
		bF = W
		goto ae
	}
	ay = bD + -40
af:
	dx = Fn15513(m, ay)
	a = m.M
	if w != dx {
		ay = ay + -40
		goto af
	}
	bE = *I(p.Add(a, u(bC)))
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 0, 4)))
	az = dy
	bF = bE
ae:
	*I(p.Add(a, v(u(W))+4)) = w
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 8, 4)))
	Fn9018(m, az, dz-az)
	a = m.M
ad:
	dA = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 163, 1))))
	if -1 < dA {
		goto ag
	}
	dB = *I(p.Add(a, v(u(c))+152))
	dC = *I(p.Add(a, v(u(c))+160))
	Fn9018(m, dB, dC&2147483647)
	a = m.M
ag:
	{
		m.ExcTag = u(dw)
		m.ExcVals[0] = v(d1)
		m.ExcPending = 1
	}
	goto b
a:
	ds = i(m.ExcTag)
	d0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4))) = c + 124
	by = c + 188
	V = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if t == 0 {
		goto ah
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	if t == bz {
		ax = t
		bB = V
		goto ai
	}
	aw = bz + -36
aj:
	dt = Fn15513(m, aw)
	a = m.M
	if t != dt {
		aw = aw + -36
		goto aj
	}
	bA = *I(p.Add(a, u(by)))
	du = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4)))
	ax = du
	bB = bA
ai:
	*I(p.Add(a, v(u(V))+4)) = t
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 8, 4)))
	Fn9018(m, ax, dv-ax)
	a = m.M
ah:
	{
		m.ExcTag = u(ds)
		m.ExcVals[0] = v(d0)
		m.ExcPending = 1
	}
	goto d
D:
	e = Fn15512(m, c+84, z)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = 0
	*B(p.Add(a, v(u(c))+120)) = b(c7)
	Fn15253(m, c+140, e)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto ak
	}
	dj = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 35, 1))))
	if -1 < dj {
		goto al
	}
	dk = *I(p.Add(a, v(u(e))+24))
	dl = *I(p.Add(a, v(u(e))+32))
	Fn9018(m, dk, dl&2147483647)
	a = m.M
al:
	dm = i(*S(p.Add(a, v(u(e))+23)))
	if -1 < dm {
		goto am
	}
	dn = *I(p.Add(a, v(u(e))+12))
	do = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, dn, do&2147483647)
	a = m.M
am:
	dp = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < dp {
		goto an
	}
	dq = *I(p.Add(a, u(e)))
	dr = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, dq, dr&2147483647)
	a = m.M
an:
	z = z + 36
	goto C
e:
	*I(p.Add(a, v(u(c))+84)) = c + 124
	bu = c + 84
	U = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if s == 0 {
		goto ao
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if s == bv {
		av = s
		bx = U
		goto ap
	}
	au = bv + -36
aq:
	c3 = Fn15513(m, au)
	a = m.M
	if s != c3 {
		au = au + -36
		goto aq
	}
	bw = *I(p.Add(a, u(bu)))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4)))
	av = c4
	bx = bw
ap:
	*I(p.Add(a, v(u(U))+4)) = s
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 8, 4)))
	Fn9018(m, av, c5-av)
	a = m.M
ao:
	Y = 0
	goto c
n:
	g = *I(p.Add(a, v(u(l0))+4))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 836, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 840, 4)))
	if ap == cS {
		R = ap
		goto ar
	}
	q = ap
as:
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9058(m, cT)
	a = m.M
	bL = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = bL
	bk = q + 8
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	Fn9058(m, cU)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 8))) = bL
	bl = q + 16
	cV = *I(p.Add(a, v(u(g))+840))
	if bl != cV {
		q = bl
		goto as
	}
	cW = *I(p.Add(a, v(u(g))+836))
	R = cW
ar:
	*J(p.Add(a, v(u(g))+836)) = 0
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 844, 4)))
	bm = 0
	*I(p.Add(a, v(u(g))+844)) = bm
	if R == bm {
		goto at
	}
	Fn9018(m, R, cX-R)
	a = m.M
at:
	bn = *I(p.Add(a, v(u(c))+164))
	bo = *I(p.Add(a, v(u(c))+168))
	if bn == bo {
		goto au
	}
	aq = bn
av:
	Fn15101(m, l+836, aq)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	bp = aq + 16
	if bp != bo {
		aq = bp
		goto av
	}
au:
	*I(p.Add(a, v(u(c))+84)) = c + 124
	bq = c + 84
	T = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if r == 0 {
		goto aw
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	if r == br {
		as = r
		bt = T
		goto ax
	}
	ar = br + -36
ay:
	cZ = Fn15513(m, ar)
	a = m.M
	if r != cZ {
		ar = ar + -36
		goto ay
	}
	bs = *I(p.Add(a, u(bq)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	as = c0
	bt = bs
ax:
	*I(p.Add(a, v(u(T))+4)) = r
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 8, 4)))
	Fn9018(m, as, c1-as)
	a = m.M
aw:
	Y = 1
	goto c
F:
	if ae&1 != 0 {
		goto n
	}
	cJ = *I(p.Add(a, v(u(l0))+4))
	Fn15648(m, cJ)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *I(p.Add(a, u(l0)))
	dX = *J(p.Add(a, base.MemoryEA(m, v(u(cL)), 1072, 8)))
	*J(p.Add(a, v(u(c))+56)) = dX
	cM = *I(p.Add(a, v(u(l0))+4))
	dY = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+8)) = dY
	cN = Fn15650(m, cM, c+8, 0)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(cP)), 828, 4))) = cN
	bh = *I(p.Add(a, v(u(c))+164))
	bi = *I(p.Add(a, v(u(c))+168))
	if bh == bi {
		goto e
	}
	Q = bh
az:
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	Fn9058(m, cQ)
	a = m.M
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(Q+8)), 0, 4)))
	Fn9058(m, cR)
	a = m.M
	bj = Q + 16
	if bj != bi {
		Q = bj
		goto az
	}
	goto e
G:
	D = cf
	goto H
J:
	aR = ci
	goto K
L:
	ah = ck
	goto M
N:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 1))))
	if aT != 0 {
		goto aA
	}
	aY = ah
	aZ = 0
aB:
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 1))))
	a0 = aZ - cl
	goto O
aA:
	ai = aS + 1
	h = ah
	aj = D + -1
	o = aT
aC:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if o&255 != aU {
		G = h
		H = o
		goto h
	}
	if aU == 0 {
		G = h
		H = o
		goto h
	}
	if aj == 0 {
		G = h
		H = o
		goto h
	}
	aV = 1
	aW = h + aV
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	if aX != 0 {
		ai = ai + aV
		h = aW
		aj = aj + -1
		o = aX
		goto aC
	}
	G = aW
	H = 0
h:
	aY = G
	aZ = H & 255
	goto aB
P:
	ak = cm
	goto Q
R:
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 1))))
	if a2 == 0 {
		a6 = ak
		goto aD
	}
	al = a1 + 1
	k = ak
	am = ag + -1
	an = a2
aE:
	K = an & 255
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if ao == 0 {
		L = k
		N = K
		goto i
	}
	if am == 0 {
		L = k
		N = K
		goto i
	}
	if an&255 == ao {
		goto aF
	}
	cn = Fn9245(m, K)
	a = m.M
	co = Fn9245(m, ao)
	a = m.M
	if cn != co {
		L = k
		N = K
		goto i
	}
aF:
	a3 = 1
	a4 = k + a3
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if a5 != 0 {
		al = al + a3
		k = a4
		am = am + -1
		an = a5
		goto aE
	}
	a6 = a4
aD:
	L = a6
	N = 0
i:
	cp = Fn9245(m, N)
	a = m.M
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	cr = Fn9245(m, cq)
	a = m.M
	a7 = cp - cr
	goto S
T:
	a9 = cs
	goto U
V:
	ba = cu
	goto W
X:
	bc = cv
	goto Y
Z:
	bd = cx
	goto aa
ab:
	be = 1
	cB = i(*B(p.Add(a, v(u(l0))+16)))
	if cB != be {
		at = be
		goto m
	}
	cC = *I(p.Add(a, u(d)))
	cD = i(*S(p.Add(a, v(u(d))+11)))
	cE = *I(p.Add(a, v(u(d))+12))
	cF = i(*S(p.Add(a, v(u(d))+23)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	*I(p.Add(a, v(u(c))+28)) = cH
	*I(p.Add(a, v(u(c))+24)) = cG
	if cF < 0 {
		goto aG
	}
	bf = bb
aH:
	*I(p.Add(a, v(u(c))+20)) = bf
	if cD < 0 {
		goto aI
	}
	bg = d
aJ:
	*I(p.Add(a, v(u(c))+16)) = bg
	Fn52178(m, 3530, 0, c+16)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto n
aG:
	bf = cE
	goto aH
aI:
	bg = cC
	goto aJ
ak:
	c9 = i(m.ExcTag)
	dZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	da = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 35, 1))))
	if -1 < da {
		goto aK
	}
	db = *I(p.Add(a, v(u(e))+24))
	dc = *I(p.Add(a, v(u(e))+32))
	Fn9018(m, db, dc&2147483647)
	a = m.M
aK:
	dd = i(*S(p.Add(a, v(u(e))+23)))
	if -1 < dd {
		goto aL
	}
	de = *I(p.Add(a, v(u(e))+12))
	df = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, de, df&2147483647)
	a = m.M
aL:
	dg = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < dg {
		goto aM
	}
	dh = *I(p.Add(a, u(e)))
	di = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, dh, di&2147483647)
	a = m.M
aM:
	{
		m.ExcTag = u(c9)
		m.ExcVals[0] = v(dZ)
		m.ExcPending = 1
	}
	goto a
w:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16577(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bj, g, bk, bl, c, l, d, e, f, ai, N, aj, bm, ak, O, P i
	var al, bn, am, an, bo, bp, bq, br, ao, bs, ap, bt, Q, bu, bv, aq i
	var bw, bx, by, bz, ar, as, R, bA, bB, bC, T, at, bD, au, x, U i
	var bE, V, bF, bG, bH, av, n, bI, bJ, bK, bL, bM, aw, bN, W, ax i
	var ay, X, az, aA, bO, bP, bQ, y, aB, bR, z, aC, bS, bT, bU, bV i
	var aD, bW, bX, bY, bZ, A, C, aE, aF, aG, b0, Y, aH, b1, b2, b3 i
	var b4, b5, aI, Z, b6, aJ, b7, aK, b8, b9, aL, ca, aM, cb, aa, aN i
	var cc, cd, aO, ce, cf, aP, cg, aQ, ch, aR, ci, cj, ck, aS, cl, cm i
	var cn, aT, D, o, E, q, F, G, aU, co, aV, cp, aW, aX, ab, cq i
	var aY, cr, cs, ct, aZ, ac, a0, ad, a1, ae, a2, cu, cv, cw, cx, k i
	var a3, a4, a5, cy, af, a6, cz, cA, a7, r, ag, cB, cC, a8, a9, ba i
	var cD, cE, cF, cG, K, bb, cH, bc, cI, cJ, cK, cL, L, s, t i
	var bd, be, bf, ah, bg, bh, w, bi j
	_, _, _, _, _ = bB, bY, b3, cw, cJ
	bj = m.G0
	g = bj - 16
	m.G0 = g
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))))
	if bk != 0 {
		goto o
	}
	bl = i(*B(p.Add(a, v(u(l0))+4)))
	c = l0
	l = l1
	d = g
	e = l0 + 16
	f = l0 + 432
	ai = bl
p:
	N = ai & 255
	switch N + -1 {
	case 0, 3:
		goto q
	case 1, 4:
		goto r
	case 2:
		goto s
	default:
		o = c
		E = l
		q = d
		F = e
		G = f
	}
e:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 1))))
	if aU != N {
		c = o
		l = E
		d = q
		e = F
		f = G
		ai = aU
		goto p
	}
	L = q
f:
	s = L
	t = 0
b:
	m.G0 = s + 16
	return t
i:
	s = g
	t = -1
	goto b
o:
	co = i(*B(p.Add(a, v(u(l0))+4)))
	switch co + -2 {
	case 0:
		goto t
	default:
		L = g
		goto f
	case 4:
		goto u
	}
c:
	*B(p.Add(a, v(u(c))+4)) = b(D)
	o = c
	E = l
	q = d
	F = e
	G = f
	goto e
d:
	s = d
	t = 1
	goto b
q:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 472, 4)))
	aQ = cg + 1
	*I(p.Add(a, v(u(c))+472)) = aQ
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1044, 4)))
	aR = *I(p.Add(a, v(u(c))+468))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch+aR<<4)), 4, 4)))
	cj = *I(p.Add(a, v(u(c))+396))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(ci+cj<<3)), 0, 4)))
	if u(ck) < u(aQ) {
		goto v
	}
	aS = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = aS
	cl = *I(p.Add(a, v(u(c))+456))
	cm = Fn18649(m, cl+aR*1120+560, f, aS, d+8)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != 0 {
		goto d
	}
	o = c
	E = l
	q = d
	F = e
	G = f
	goto e
r:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4)))
	ao = br
w:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 472, 4)))
	ap = bs + 1
	*I(p.Add(a, v(u(c))+472)) = ap
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1044, 4)))
	Q = *I(p.Add(a, v(u(c))+468))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt+Q<<4)), 4, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu+ao<<3)), 4, 4)))
	if u(bv) < u(ap) {
		goto x
	}
	aq = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = aq
	bw = *I(p.Add(a, v(u(c))+456))
	bx = Fn18649(m, bw+Q*1120, f, aq, d+4)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *I(p.Add(a, v(u(d))+4))
	ar = *I(p.Add(a, v(u(c))+396))
	if bz == ar {
		goto y
	}
	as = 0
z:
	if bx != 0 {
		goto A
	}
	R = as
B:
	if R == 0 {
		ao = ar
		goto w
	}
	if R == 8 {
		o = c
		E = l
		q = d
		F = e
		G = f
		goto e
	}
	goto d
s:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 392, 4)))
	if aj == 0 {
		goto C
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1044, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1048, 4)))
	O = 0
D:
	if ak == 0 {
		goto E
	}
	P = bm + 4
	al = ak
F:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bn+O<<3)), 4, 4))) = 0
	am = al + -1
	if am != 0 {
		P = P + 16
		al = am
		goto F
	}
E:
	an = O + 1
	if an != aj {
		O = an
		goto D
	}
C:
	bo = Fn16593(m, c, l)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		goto d
	}
	Fn16594(m, c)
	a = m.M
	bq = m.ExcPending
	if bq == 0 {
		D = 4
		goto c
	}
a:
	return 0
x:
	bA = *I(p.Add(a, v(u(c))+456))
	bB = Fn18646(m, bA+Q*1120+560)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(c))+368))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	if at != 0 {
		goto G
	}
	z = T
	aC = 0
H:
	bS = *I(p.Add(a, v(u(c))+1044))
	bT = *I(p.Add(a, v(u(c))+468))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bS+bT<<4)), 4, 4)))
	bV = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, base.MemoryEA(m, v(u(bU+bV<<3)), 0, 4))) = aC
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	if aD == 0 {
		goto I
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	Fn9018(m, aD, bW<<3)
	a = m.M
I:
	bX = Fn16576(m, z)
	a = m.M
	bY = Fn16566(m, bX)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(c))+384))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if C == 0 {
		goto j
	}
	aE = C + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = aE
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aG = 0
	*I(p.Add(a, u(C))) = aG
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4))) = b0 - aE
	if aF == aG {
		goto j
	}
	Y = aF
J:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Fn9058(m, Y)
	a = m.M
	if aH != 0 {
		Y = aH
		goto J
	}
j:
	b1 = *I(p.Add(a, v(u(c))+456))
	b2 = *I(p.Add(a, v(u(c))+468))
	b3 = Fn18647(m, b1+b2*1120+560)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
g:
	*I(p.Add(a, v(u(c))+472)) = 0
	b5 = *I(p.Add(a, v(u(c))+468))
	aI = b5 + 1
	*I(p.Add(a, v(u(c))+468)) = aI
	Z = *I(p.Add(a, v(u(c))+460))
	if u(Z) <= u(aI) {
		goto K
	}
	b6 = i(*B(p.Add(a, v(u(c))+4)))
	if b6 == 2 {
		goto L
	}
	aJ = 4
M:
	D = aJ
	goto c
y:
	as = 8
	goto z
A:
	R = 1
	goto B
G:
	bD = *I(p.Add(a, u(T)))
	au = 0
	x = au
	U = au
N:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD+i(u(x)>>7)&33554428)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(bE+x&511<<3)), 4, 4)))
	if V == 0 {
		y = U
		goto h
	}
	Fn18651(m, e, V)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = Fn20685(m, e, f)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		goto g
	}
	av = U
	n = V
O:
	bI = *I(p.Add(a, v(u(c))+456))
	bJ = *I(p.Add(a, v(u(c))+468))
	bK = *I(p.Add(a, v(u(c))+396))
	bL = Fn18648(m, bI+bJ*1120+560, f, 0, bK)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		goto P
	}
	aw = 0
	Fn52178(m, 1878, aw, aw)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto g
Q:
	bR = *I(p.Add(a, v(u(c))+368))
	z = bR
	aC = y
	goto H
h:
	aB = x + 1
	if aB != at {
		x = aB
		U = y
		goto N
	}
	goto Q
P:
	W = av + 1
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	bd = base.I64_extend_i32_u(ax)
	if ax < 0 {
		goto R
	}
	w = bd & 255
k:
	if w == 0 {
		y = W
		goto h
	}
	bi = 1
	aA = n + base.I32_wrap_i64(j(v(w)>>(uint(bi)%64))^(0-w&bi))
	Fn18651(m, e, aA)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = Fn20685(m, e, f)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		av = W
		n = aA
		goto O
	}
	goto g
R:
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))))
	be = base.I64_extend_i32_u(ay)&255<<7 | bd&127
	if -1 < ay {
		w = be
		goto k
	}
	X = n + 2
	bf = be
	ah = 14
S:
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	bg = (base.I64_extend_i32_u(az)&255+-1)<<(uint(ah)%64) + bf
	if 0 <= az {
		w = bg
		goto k
	}
	bh = ah + 7
	if bh == 70 {
		y = W
		goto h
	}
	X = X + 1
	bf = bg
	ah = bh
	goto S
K:
	*I(p.Add(a, v(u(c))+468)) = 0
	b7 = *I(p.Add(a, v(u(c))+396))
	aK = b7 + 1
	*I(p.Add(a, v(u(c))+396)) = aK
	b8 = *I(p.Add(a, v(u(c))+392))
	if u(b8) <= u(aK) {
		goto T
	}
	b9 = i(*B(p.Add(a, v(u(c))+4)))
	if b9 == 2 {
		goto U
	}
	aL = 4
V:
	D = aL
	goto c
L:
	aJ = 1
	goto M
T:
	ca = 3
	*B(p.Add(a, v(u(c))+4)) = b(ca)
	aM = 0
	*I(p.Add(a, v(u(c))+396)) = aM
	if Z == aM {
		goto W
	}
	cb = *I(p.Add(a, v(u(c))+456))
	aa = cb
	aN = Z * 1120
X:
	cc = Fn18644(m, aa, e, 0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc != 0 {
		goto d
	}
	aO = aN + -1120
	if aO != 0 {
		aa = aa + 1120
		aN = aO
		goto X
	}
W:
	ce = Fn18644(m, c+480, e, 0)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != 0 {
		goto Y
	}
	aP = -1
Z:
	s = d
	t = aP
	goto b
U:
	aL = 1
	goto V
Y:
	aP = 1
	goto Z
v:
	*I(p.Add(a, v(u(c))+472)) = 0
	if N == 1 {
		goto aa
	}
	aT = 5
ab:
	D = aT
	goto c
aa:
	aT = 2
	goto ab
t:
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 4)))
	cJ = Fn20686(m, l0+16, cI)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = 6
	*B(p.Add(a, v(u(l0))+4)) = b(cL)
	L = g
	goto f
u:
	aV = 1
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	aW = cp + aV
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1044, 4)))
	ab = *I(p.Add(a, v(u(l0))+468))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(aX+ab<<4)), 4, 4)))
	aY = *I(p.Add(a, v(u(l0))+396))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cq+aY<<3)), 4, 4)))
	if u(aW) <= u(cr) {
		a8 = ab
		a9 = aW
		goto l
	}
	cs = *I(p.Add(a, v(u(l0))+392))
	ct = *I(p.Add(a, v(u(l0))+460))
	aZ = ab
	ac = aY
ac:
	a0 = aZ + 1
	if u(a0) < u(ct) {
		r = a0
		ag = ac
		goto m
	}
	ad = ac + 1
	*I(p.Add(a, v(u(l0))+396)) = ad
	if u(ad) < u(cs) {
		r = 0
		ag = ad
		goto m
	}
	a1 = 0
	*H(p.Add(a, v(u(l0))+4)) = h(a1)
	*J(p.Add(a, v(u(l0))+468)) = 0
	ae = *I(p.Add(a, v(u(l0))+368))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 16, 4)))
	if a2 == a1 {
		goto ad
	}
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 20, 4)))
	Fn9018(m, a2, cu<<3)
	a = m.M
ad:
	cv = Fn16576(m, ae)
	a = m.M
	cw = Fn16566(m, cv)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+384))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if a3 == 0 {
		goto ae
	}
	a4 = 0
	*I(p.Add(a, u(k))) = a4
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4))) = a4
	a5 = 18399584
	*I(p.Add(a, v(u(k))+8)) = a5
	*I(p.Add(a, v(u(k))+4)) = a5
	cy = *I(p.Add(a, v(u(k))+16))
	*I(p.Add(a, v(u(k))+12)) = cy
	af = a3
af:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	Fn9058(m, af)
	a = m.M
	if a6 != 0 {
		af = a6
		goto af
	}
ae:
	cz = *I(p.Add(a, v(u(l0))+460))
	if cz == 0 {
		goto ag
	}
	Fn14374(m, l0+452, 0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
ag:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1048, 4)))
	if a7 == 0 {
		goto i
	}
	cG = *I(p.Add(a, v(u(l0))+1044))
	K = cG + 8
	bb = a7
ah:
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if cH == 0 {
		goto ai
	}
	*I(p.Add(a, u(K))) = 0
ai:
	bc = bb + -1
	if bc != 0 {
		K = K + 16
		bb = bc
		goto ah
	}
	*I(p.Add(a, v(u(l0))+1048)) = 0
	goto i
l:
	*I(p.Add(a, v(u(l0))+472)) = a9
	ba = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = ba
	cD = *I(p.Add(a, v(u(l0))+456))
	cE = Fn18649(m, cD+a8*1120, l0+432, ba, g+12)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE == 0 {
		L = g
		goto f
	}
	s = g
	t = aV
	goto b
n:
	*I(p.Add(a, v(u(l0))+468)) = r
	a8 = r
	a9 = 1
	goto l
m:
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(aX+r<<4)), 4, 4)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB+ag<<3)), 4, 4)))
	if cC == 0 {
		aZ = r
		ac = ag
		goto ac
	}
	goto n
	goto n
}
func Fn19265(m *base.Module, l0 int32) int32 {
	a := m.M
	var aE, c, n, r, s, aF, ae, aG, aH, aI, L, aJ, N, aK, aL, z i
	var h, aM, aN, af, ag, aO, aP, O, aQ, aR, aS, aT, aU, P, Q, f i
	var A, aV, R, aW, aX, T, aY, ah, aZ, a0, a1, a2, V, a3, a4, W i
	var a5, a6, a7, a8, a9, ba, ai, l, C, aj, ak, al, bb, X, am, Y i
	var bc, bd, t, an, be, bf, bg, bh, bi, ao, bj, w, bk, bl, bm, Z i
	var aa, ap, E, bn, bo, bp, aq, bq, br, bs, bt, bu, ar, as, bv, x i
	var at, bw, F, bx, by, bz, bA, bB, e, bC, bD, bE, G, g, au, bF i
	var bG, bH, bI, bJ, bK, bL, av, aw, ab, bM, bN, bO, bP, ax, bQ, bR i
	var bS, bT, o, bU, bV, bW, H, bX, bY, bZ, q, b0, b1, ay, ac, b2 i
	var y, b3, b4, b5, b6, b7, az, b8, b9, ca, cb, cc, cd, ce, cf, aA i
	var cg, ch, ci, cj, aB, ad, ck i
	var cl, cm, cn, co, aC, K, cp, aD, cq, cr, cs j
	var ct d
	_, _, _, _, _, _, _, _ = aT, a0, a4, a7, bK, bO, bV, bY
	aE = m.G0
	c = aE - 48
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = n + 6936
	s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 6936, 4)))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 1))))
	if aF != 1 {
		goto t
	}
	if s != 0 {
		goto u
	}
	ae = 1
	*B(p.Add(a, v(u(l0))+60)) = b(ae)
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 6940, 4)))
	*I(p.Add(a, v(u(n))+v(k[15]))) = aG + ae
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = 0
	P = r
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+16)) = 0
	Q = P
i:
	f = Q
	A = l0 + 12
j:
	*J(p.Add(a, v(u(c))+8)) = 0
	aV = *I(p.Add(a, v(u(l0))+12))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 160, 8)))
	cm = *J(p.Add(a, v(u(R))+152))
	aW = *I(p.Add(a, u(R)))
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(aW)), 112, 8)))
	aX = *I(p.Add(a, v(u(l0))+4))
	T = aX + 3268
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if aY&15 != 0 {
		goto v
	}
	ah = 0
	aZ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, T, i(4), 4))), base.Ui32(ah), base.Ui32(i(10))))
	if aZ == ah {
		goto w
	}
v:
	a0 = Fn9547(m, T, 0)
	a = m.M
w:
	a1 = *I(p.Add(a, v(u(l0))+12))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	V = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(a2)), 116, 4))) = V
	a3 = *I(p.Add(a, v(u(l0))+4))
	a4 = Fn9550(m, a3+3268)
	a = m.M
	W = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(l0))+56)) = V
	if W == V {
		goto x
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	a7 = m.T0[a6].(func(*base.Module, i) i)(m, W)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
x:
	a9 = *I(p.Add(a, v(u(l0))+12))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	ai = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ba)), 144, 4))) = ai
	l = l0 + 16
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if C == ai {
		goto k
	}
	aj = C + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = aj
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	al = 0
	*I(p.Add(a, u(C))) = al
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4))) = bb - aj
	if ak == al {
		goto k
	}
	X = ak
y:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Fn9058(m, X)
	a = m.M
	if am != 0 {
		X = am
		goto y
	}
k:
	Y = 1
	bc = *I(p.Add(a, v(u(l0))+4))
	bd = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	co = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 128, 8)))
	aC = -1
	an = *I(p.Add(a, v(u(t))+8))
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 172, 1))))
	bf = *I(p.Add(a, v(u(t))+120))
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 1692, 1))))
	bh = *I(p.Add(a, u(t)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	ao = Fn22553(m, bc, l, l, co, cn, cm&(cl^aC), aC, 0, Y, an, be, bf, c+8, bg, bi, c+4)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		o = f
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8964, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 72, 4)))
	if bl == 3 {
		y = Y
		goto c
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	aa = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 144, 4))) = aa
	if aa == 0 {
		goto z
	}
	ap = 0
	E = Fn13925(m, w, l, aa, ap, ap)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		o = f
		goto a
	}
	if E == 0 {
		y = Y
		goto c
	}
	bo = *I(p.Add(a, v(u(l0))+4))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 8964, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 72, 4)))
	bq = base.B2i32(aq == 3)
	if aq == 3 {
		goto l
	}
	br = *I(p.Add(a, u(A)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4)))
	bt = *I(p.Add(a, v(u(c))+4))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 1))))
	if u((bu+-13)&255) < 3 {
		goto A
	}
	ar = 6
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(bs)), 116, 4))) = ar
	if ao == -1 {
		goto l
	}
	as = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(l0))+56)) = E
	if as != 0 {
		ab = as
		goto m
	}
n:
	ax = *I(p.Add(a, v(u(l0))+56))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 8, 4)))
	bS = m.T0[bR].(func(*base.Module, i) i)(m, ax)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		o = f
		goto a
	}
	y = bS
c:
	b3 = i(*B(p.Add(a, v(u(c))+16)))
	if b3&1 == 0 {
		goto C
	}
	b4 = *I(p.Add(a, v(u(c))+20))
	b5 = *I(p.Add(a, v(u(c))+24))
	b6 = i(*B(p.Add(a, v(u(c))+18)))
	b7 = i(*B(p.Add(a, v(u(c))+17)))
	if b7 != 0 {
		goto D
	}
	az = 2
E:
	b8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(az)), 10214465, 1))))
	Fn20663(m, b4, b5, b6, b8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto F
	}
C:
	cb = i(*B(p.Add(a, v(u(c))+32)))
	if cb&1 == 0 {
		goto G
	}
	cc = *I(p.Add(a, v(u(c))+36))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	ce = i(*B(p.Add(a, v(u(c))+34)))
	cf = i(*B(p.Add(a, v(u(c))+33)))
	if cf != 0 {
		goto H
	}
	aA = 2
I:
	cg = i(*S(p.Add(a, base.MemoryEA(m, v(u(aA)), 10214465, 1))))
	Fn20663(m, cc, cd, ce, cg)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto J
	}
G:
	if f == 0 {
		goto d
	}
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(f))+4)) = cj + -1
	aB = *I(p.Add(a, u(f)))
	if aB == 0 {
		goto d
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	if ad == 0 {
		goto d
	}
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	*I(p.Add(a, v(u(ad))+4)) = ck + -1
d:
	m.G0 = c + 48
	return y
e:
	b0 = i(m.ExcTag)
	cs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if q == 0 {
		goto f
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	*I(p.Add(a, v(u(q))+4)) = b1 + -1
	ay = *I(p.Add(a, u(q)))
	if ay == 0 {
		goto f
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	if ac == 0 {
		goto f
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	*I(p.Add(a, v(u(ac))+4)) = b2 + -1
f:
	{
		m.ExcTag = u(b0)
		m.ExcVals[0] = v(cs)
		m.ExcPending = 1
	}
b:
	return 0
g:
	bX = i(m.ExcTag)
	cr = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bY = Fn10058(m, c+32)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		q = H
		goto e
	}
	{
		m.ExcTag = u(bX)
		m.ExcVals[0] = v(cr)
		m.ExcPending = 1
	}
	q = H
	goto e
a:
	bU = i(m.ExcTag)
	cq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bV = Fn10058(m, c+16)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		H = o
		goto g
	}
	{
		m.ExcTag = u(bU)
		m.ExcVals[0] = v(cq)
		m.ExcPending = 1
	}
	H = o
	goto g
o:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if aM == 0 {
		P = h
		goto h
	}
	Fn20658(m, c+32, r, 1, 0, 128)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto K
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[16]))), 0, 4)))
	ag = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = ag
	*J(p.Add(a, v(u(c))+16)) = 0
	if af == ag {
		Q = h
		goto i
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if aO == 0 {
		Q = h
		goto i
	}
	Fn20658(m, c+16, r, 1, 40365, 128)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto L
	}
	O = l0 + 12
	aQ = i(*B(p.Add(a, v(u(c))+16)))
	if aQ&1 == 0 {
		f = h
		A = O
		goto j
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 4, 4)))
	aT = Fn20670(m, c+16, aS)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		o = h
		goto a
	}
	f = h
	A = O
	goto j
t:
	aL = 1
	*B(p.Add(a, v(u(l0))+60)) = b(aL)
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = 0
	if s == z {
		P = z
		goto h
	}
	h = z
	goto o
u:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 224, 1))))
	if aH&4 != 0 {
		N = 0
		goto p
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 6940, 4)))
	*I(p.Add(a, v(u(n))+v(k[15]))) = aI + 1
	L = *I(p.Add(a, u(s)))
	if L == 0 {
		N = r
		goto p
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	*I(p.Add(a, v(u(L))+4)) = aJ + 1
	N = r
p:
	aK = 1
	*B(p.Add(a, v(u(l0))+60)) = b(aK)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = 0
	h = N
	goto o
K:
	q = h
	goto e
L:
	H = h
	goto g
m:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	bO = m.T0[bN].(func(*base.Module, i) i)(m, ab)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	goto n
q:
	aw = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(l0))+56)) = av
	if aw == 0 {
		goto n
	}
	ab = aw
	goto m
r:
	av = 0
	goto q
l:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	bK = m.T0[bJ].(func(*base.Module, i) i)(m, E)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	y = bq
	goto c
z:
	*I(p.Add(a, v(u(Z))+116)) = 5
	if ao != -1 {
		goto M
	}
	y = 0
	goto c
A:
	ar = 10
	goto B
M:
	bv = *I(p.Add(a, v(u(l0))+24))
	x = *I(p.Add(a, v(u(l0))+20))
	at = bv - x
	bw = *I(p.Add(a, v(u(Z))+12))
	F = *I(p.Add(a, v(u(l0))+8))
	bx = *I(p.Add(a, v(u(w))+1024))
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 96, 1))))
	if by != 1 {
		goto N
	}
	if u(at) < 120 {
		goto O
	}
	*I(p.Add(a, v(u(l0))+20)) = x + 120
	e = x
P:
	if e != 0 {
		goto Q
	}
	goto r
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = F
	*I(p.Add(a, v(u(g))+4)) = w
	*I(p.Add(a, u(g))) = 10108604
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8))) = 0
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 56, 4)))
	*I(p.Add(a, v(u(g))+12)) = bF
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	*I(p.Add(a, v(u(g))+24)) = bG
	ct = *D(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 8)))
	*D(p.Add(a, v(u(g))+16)) = ct
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 200, 4)))
	if bH != 0 {
		goto R
	}
	aD = -1
S:
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 8))) = 0
	*J(p.Add(a, v(u(g))+40)) = aD
	av = au
	goto q
Q:
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = K
	*I(p.Add(a, v(u(e))+8)) = 9957064
	*I(p.Add(a, u(e))) = 9956956
	*I(p.Add(a, v(u(e))+4)) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 8))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(e+56)), 0, 4))) = 0
	g = e + 64
	au = e
	goto s
N:
	if u(at) < 56 {
		goto T
	}
	*I(p.Add(a, v(u(l0))+20)) = x + 56
	G = x
U:
	if G == 0 {
		goto r
	}
	g = G
	au = G
	goto s
O:
	bz = Fn52150(m, l, 120)
	a = m.M
	bA = m.ExcPending
	if bA == 0 {
		e = bz
		goto P
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		o = f
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bC = Fn52150(m, l, 56)
	a = m.M
	bD = m.ExcPending
	if bD == 0 {
		G = bC
		goto U
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		o = f
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cp = *J(p.Add(a, v(u(F))+192))
	aD = cp
	goto S
F:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	az = 3
	goto E
J:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aA = 3
	goto I
}
func Fn20523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, c, af, aQ, d, aR, aS, aT, aU, aV, aW, aX, e, ag, ah, aY i
	var aZ, ai, a0, r, z, aj, A, C, D, s, ak, al, a1, am, E, an i
	var F, G, H, t, ao, ap, a2, aq, a3, K, a4, ar, a5, a6, L, a7 i
	var h, a8, as, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl i
	var bm, bn, l, bo, at, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz i
	var n, bA, au, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, av, N i
	var bM, aw, g, ax, ay, az, aA, bN, bO, bP, bQ, bR, O, aB, aC, bS i
	var bT, bU, f, bV, bW, P, aD, bX, Q, aE, o, aF, R, bY, bZ, b0 i
	var aG, q, b1, T, V, b2, b3, W, aH, w, aI, X, aJ, Y, b4, Z i
	var aa, b5, ab, ac, aK, b6, b7, b8, b9, ca, cb, cc, aL, cd, aM, x i
	var ad, ce, cf, cg, ch, ci, cj, ck, cl, ae, aN, cm, cn, co, cp, cq i
	var cr, aO i
	var cs, ct, cu, cv, cw, cx, cy, y, cz, cA, cB, cC, cD, cE j
	_, _, _, _ = aW, ca, cd, cm
	aP = m.G0
	c = aP - 256
	m.G0 = c
	af = Fn9012(m, 9272)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	d = Fn24075(m, af, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 6224, 4))) = l3
	aT = Fn24124(m, d)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 12, 4)))
	aW = Fn28729(m, aV+5216, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(d))+v(k[9])))
	ag = 228328
	ah = 61366
	aY = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 76, 1))))
	if aZ != 1 {
		goto o
	}
	ai = 0
	*I(p.Add(a, v(u(e))+72)) = ai
	*B(p.Add(a, v(u(e))+76)) = b(ai)
	a0 = *I(p.Add(a, v(u(e))+60))
	Fn9058(m, a0)
	a = m.M
o:
	r = 0
	*B(p.Add(a, v(u(e))+76)) = b(r)
	*I(p.Add(a, v(u(e))+72)) = r
	*I(p.Add(a, v(u(e))+64)) = r
	*I(p.Add(a, v(u(e))+60)) = 9359917
	*I(p.Add(a, v(u(e))+68)) = aY
	z = Fn9478(m, ag)
	a = m.M
	if z == r {
		goto p
	}
	aj = 95
	if u(z) < u(aj) {
		goto q
	}
	A = aj
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 196, 4))) = A
	C = ag
	D = A
	s = e + 100
s:
	if D == 0 {
		goto t
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(ak)
	al = 1
	if ak != 0 {
		C = C + al
		D = D + -1
		s = s + al
		goto s
	}
c:
	E = Fn9478(m, ah)
	a = m.M
	if E == 0 {
		goto u
	}
	an = 255
	if u(E) < u(an) {
		goto v
	}
	F = an
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 820, 4))) = F
	G = F
	H = ah
	t = e + 564
x:
	if G == 0 {
		goto y
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(ao)
	ap = 1
	if ao != 0 {
		G = G + -1
		H = H + ap
		t = t + ap
		goto x
	}
d:
	a3 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 853, 1))) = b(a3)
	*I(p.Add(a, v(u(e))+824)) = 2147483647
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 872, 4)))
	if K == 0 {
		goto e
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4260, 4)))
	if a4 != e {
		goto e
	}
	ar = 1
	base.AtomicStore32_8(m, K, i(9081), ar)
	a5 = *I(p.Add(a, v(u(e))+872))
	base.AtomicStore32_8(m, a5, i(9082), ar)
e:
	a6 = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	L = Fn20551(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+3124)) = d + 4444
	*I(p.Add(a, v(u(d))+3120)) = L
	*I(p.Add(a, v(u(d))+1712)) = L
	*I(p.Add(a, v(u(d))+v(k[17]))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = l1
	*I(p.Add(a, v(u(c))+48)) = l0
	*I(p.Add(a, v(u(c))+44)) = l2
	*I(p.Add(a, v(u(c))+40)) = d
	h = Fn9646(m, c+60, 428288)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	as = Fn22976(m, h)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto f
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 20, 4)))
	ct = m.T0[bb].(func(*base.Module, i) j)(m, as)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto f
	}
	*J(p.Add(a, v(u(d))+1432)) = ct
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bh {
		goto z
	}
	bi = *I(p.Add(a, u(h)))
	bj = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, bi, bj&2147483647)
	a = m.M
z:
	base.MemoryFill(m, c+60, i(0), i(196))
	bk = Fn52008(m, 326505, 0, c+60)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+1744)) = bk
	base.MemoryFill(m, c+60, i(0), i(196))
	bm = Fn52008(m, 326505, 0, c+60)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+1752)) = bm
	l = Fn9646(m, c+60, 389395)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	at = Fn22976(m, l)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto g
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 20, 4)))
	cv = m.T0[br].(func(*base.Module, i) j)(m, at)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto g
	}
	*U(p.Add(a, v(u(d))+1684)) = u(cv)
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bx {
		goto A
	}
	by = *I(p.Add(a, u(l)))
	bz = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, by, bz&2147483647)
	a = m.M
A:
	n = Fn9646(m, c+60, 249924)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	au = Fn22976(m, n)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto h
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 20, 4)))
	cx = m.T0[bD].(func(*base.Module, i) j)(m, au)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto h
	}
	*B(p.Add(a, v(u(d))+1768)) = b(base.B2i32(cx != 0))
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bJ {
		goto B
	}
	bK = *I(p.Add(a, u(n)))
	bL = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, bK, bL&2147483647)
	a = m.M
B:
	av = 0
	*B(p.Add(a, v(u(d))+1944)) = b(av)
	N = c + 60
	bM = m.G0
	aw = 48
	g = bM - aw
	m.G0 = g
	ax = g + 16
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = y
	ay = g + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8))) = y
	az = g + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8))) = y
	aA = g + 40
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4))) = av
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = y
	cz = *J(p.Add(a, v(u(g))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = cz
	cA = *J(p.Add(a, u(ax)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 8))) = cA
	cB = *J(p.Add(a, u(ay)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 8))) = cB
	cC = *J(p.Add(a, u(az)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+84)), 0, 8))) = cC
	bN = *I(p.Add(a, u(aA)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+92)), 0, 4))) = bN
	Fn9507(m)
	a = m.M
	bO = *I(p.Add(a, k[18]))
	*I(p.Add(a, u(N))) = bO
	bP = *I(p.Add(a, k[19]))
	*I(p.Add(a, v(u(N))+4)) = bP
	Fn9508(m)
	a = m.M
	m.G0 = g + aw
	*I(p.Add(a, base.MemoryEA(m, v(u(c+60)), 12, 4))) = 0
	*I(p.Add(a, v(u(c))+36)) = 0
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4))) = bQ
	bR = *I(p.Add(a, v(u(c))+36))
	O = *I(p.Add(a, k[20]))
	if u(O) <= u(bR) {
		goto i
	}
	aB = c + 60
	if u(O+-1073743872) < 3221225472 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(aB)), 8, 4))) = 0
i:
	aC = 0
	*I(p.Add(a, v(u(c))+32)) = aC
	bS = *I(p.Add(a, k[21]))
	bT = Fn61424(m, bS, aC, c+32, c+60, 11995, c+40)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		goto C
	}
	f = Fn9626(m, c+16)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	P = 0
	aD = Fn64572(m, bW, 65536, P, P)
	a = m.M
	if aD == P {
		goto D
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8))) = 2
D:
	bX = *I(p.Add(a, u(f)))
	Q = 0
	aE = Fn64572(m, bX, 2, Q, Q)
	a = m.M
	if aE == Q {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8))) = 10001
E:
	o = 0
F:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[22]))), 0, 1))))
	if aF == 47 {
		goto j
	}
	if aF == 92 {
		goto j
	}
	o = o + -1
	goto F
n:
	aS = i(m.ExcTag)
	cs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, af, 9272)
	a = m.M
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(cs)
		m.ExcPending = 1
	}
a:
	return 0
p:
	am = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 196, 4))) = am
	*B(p.Add(a, v(u(e))+100)) = b(am)
	goto c
q:
	A = z
	goto r
t:
	a1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(a1)
	goto c
u:
	aq = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 820, 4))) = aq
	*B(p.Add(a, v(u(e))+564)) = b(aq)
	goto d
v:
	F = E
	goto w
y:
	a2 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(a2)
	goto d
f:
	bd = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < be {
		goto G
	}
	bf = *I(p.Add(a, u(h)))
	bg = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, bf, bg&2147483647)
	a = m.M
G:
	{
		m.ExcTag = u(bd)
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
	goto a
g:
	bt = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bu {
		goto H
	}
	bv = *I(p.Add(a, u(l)))
	bw = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, bv, bw&2147483647)
	a = m.M
H:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto a
h:
	bF = i(m.ExcTag)
	cy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bG = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bG {
		goto I
	}
	bH = *I(p.Add(a, u(n)))
	bI = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, bH, bI&2147483647)
	a = m.M
I:
	{
		m.ExcTag = u(bF)
		m.ExcVals[0] = v(cy)
		m.ExcPending = 1
	}
	goto a
k:
	m.G0 = c + 256
	return aO & 1
J:
	cE = j(*I(p.Add(a, u(aK))))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 4)))
	ae = 0
	aN = Fn64572(m, cl, 16, ae, ae)
	a = m.M
	if aN == ae {
		goto K
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8))) = cE
K:
	cm = Fn9629(m, f)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn24123(m, d)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *I(p.Add(a, u(d)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 4, 4)))
	m.T0[cq].(func(*base.Module, i))(m, d)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aO = 1
	goto k
C:
	cc = *I(p.Add(a, v(u(c))+32))
	aL = 0
	cd = Fn9538(m, cc, aL, aL)
	a = m.M
	aM = *I(p.Add(a, v(u(d))+8))
	if aM == 0 {
		goto L
	}
	x = aM
M:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	ce = *I(p.Add(a, u(x)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 12, 4)))
	m.T0[cf].(func(*base.Module, i))(m, x)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+8)) = ad
	if ad != 0 {
		x = ad
		goto M
	}
L:
	ch = *I(p.Add(a, u(d)))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 4, 4)))
	m.T0[ci].(func(*base.Module, i))(m, d)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	aO = ck
	goto k
j:
	R = 0
	if o != -7 {
		q = R
		goto b
	}
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[23]))), 0, 1))))
	if bY != 112 {
		q = R
		goto b
	}
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[24]))), 0, 1))))
	if bZ != 108 {
		q = R
		goto b
	}
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[25]))), 0, 1))))
	if b0 == 95 {
		goto N
	}
	aG = 0
O:
	q = aG
b:
	if q == 0 {
		goto l
	}
	b1 = *I(p.Add(a, u(f)))
	T = 0
	V = Fn64572(m, b1, 512, T, T)
	a = m.M
	if V == T {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = q
	b2 = Fn9478(m, q)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = b2
l:
	b3 = *I(p.Add(a, u(f)))
	W = 0
	aH = Fn64572(m, b3, 128, W, W)
	a = m.M
	if aH == W {
		goto P
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8))) = 445
P:
	w = 29
Q:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(k[26]))), 0, 1))))
	if aI == 47 {
		goto m
	}
	if aI == 92 {
		goto m
	}
	X = -1
	aJ = w + X
	if aJ != X {
		w = aJ
		goto Q
	}
	Y = X
R:
	b4 = *I(p.Add(a, u(f)))
	Z = 0
	aa = Fn64572(m, b4, 64, Z, Z)
	a = m.M
	if aa == Z {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4))) = 28 - Y
	*I(p.Add(a, u(aa))) = Y + 510351
S:
	b5 = *I(p.Add(a, u(f)))
	ab = 0
	ac = Fn64572(m, b5, 256, ab, ab)
	a = m.M
	if ac == ab {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = 20
	*I(p.Add(a, u(ac))) = 489669
T:
	aK = m.G4
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	*I(p.Add(a, u(c))) = b6
	b7 = Fn9627(m, f, 10001, c)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto U
	}
	goto J
N:
	aG = 305676
	goto O
U:
	b9 = i(m.ExcTag)
	cD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ca = Fn9629(m, f)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	{
		m.ExcTag = u(b9)
		m.ExcVals[0] = v(cD)
		m.ExcPending = 1
	}
	goto a
m:
	Y = w
	goto R
}
func Fn20732(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, aA, k, n, d, c, aB, K, L, N, O, aC, P, aD, aE, aF i
	var t, aG, o, aH, aI, aJ, aK, aL, aM, aN, aO, Q, aP, aQ, aR, aS i
	var R, aT, aU, aV, aW, q, aX, aY, S, aZ, a0, a1, a2, a3, a4, w i
	var T, U, V, a5, a6, a7, W, X, a8, a9, Y, Z, ba, bb, bc, bd i
	var be, x, bf, aa, e, l, y, ab, bg, bh, ac, bi, bj, bk, bl, bm i
	var bn, ad, bo, bp, bq, br, bs, bt, ae, bu, bv, bw, bx, by, bz, bA i
	var bB, bC, af, ag, bD, bE, f, ah, ai, bF, aj, bG, bH, bI, bJ, bK i
	var bL, ak, al, am, an, ao, bM, bN, bO, bP, bQ, r, bR, z, bS, bT i
	var bU, g, bV, A, bW, s, C, ap, bX, bY, D, E, aq, bZ, F, b0 i
	var ar, as, at, au, av, b1, aw, b2 i
	var b3, ax, b4, b5, ay, b6, az j
	_ = bP
	G = 0
	aA = m.G0
	k = aA - 80
	m.G0 = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 76, 4)))
	c = Fn20689(m, k+32, l1, d, G, G)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 4))) = d + 144
	*J(p.Add(a, v(u(d))+140)) = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if K != 0 {
		goto l
	}
	L = 74
m:
	*I(p.Add(a, v(u(n))+4)) = L
	N = *I(p.Add(a, v(u(l0))+28))
	O = 1
	aC = i(u(N)>>2) & O
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1042, 1))) = b(aC)
	if N&O == 0 {
		goto n
	}
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8)))
	ax = 4194304
	*J(p.Add(a, v(u(d))+544)) = b3 | ax
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 552, 8)))
	*J(p.Add(a, v(u(d))+552)) = b4 | ax
n:
	P = *I(p.Add(a, v(u(l0))+20))
	if P == 0 {
		t = K
		goto o
	}
	aD = Fn10178(m, P, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto b
	}
	aF = *I(p.Add(a, v(u(l0))+32))
	t = aF
o:
	if t != 0 {
		goto p
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	o = aG
q:
	aH = *I(p.Add(a, v(u(l0))+44))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if o == aH+aI<<2 {
		goto g
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aK = Fn20731(m, l0, c, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto b
	}
	o = o + 4
	goto q
c:
	return 0
l:
	L = 7
	goto m
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if C == ap {
		goto r
	}
	bX = *I(p.Add(a, v(u(c))+16))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	D = C
	E = C * 40
s:
	aq = base.I32_div_u_s(D, i(25))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bX+bY<<2+aq<<2)), 0, 4)))
	F = bZ + (E - aq*1000)
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(F+16)), 0, 4)))
	ar = 1
	as = i(u(b0) >> (uint(ar) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(F+12)), 0, 4))) = as
	*I(p.Add(a, base.MemoryEA(m, v(u(F+8)), 0, 4))) = as
	at = D + ar
	if ap != at {
		D = at
		E = E + 40
		goto s
	}
r:
	au = *I(p.Add(a, u(c)))
	av = 0
	*I(p.Add(a, u(c))) = av
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	aw = i(u(b1) >> 1)
	*I(p.Add(a, v(u(c))+24)) = aw
	*I(p.Add(a, v(u(c))+20)) = aw
	if au == av {
		goto t
	}
	Fn20692(m, c, au)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto c
	}
t:
	m.G0 = k + 80
	return s
b:
	s = 0
	goto d
h:
	r = *I(p.Add(a, v(u(l1))+12))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	z = *I(p.Add(a, v(u(r))+4))
	if u(bR-z) < 32 {
		goto u
	}
	*I(p.Add(a, v(u(r))+4)) = z + 32
	g = z
v:
	if g == 0 {
		goto b
	}
	bV = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 10, 1))) = b(bV)
	A = 0
	*H(p.Add(a, v(u(g))+8)) = h(A)
	*I(p.Add(a, v(u(g))+4)) = A
	*I(p.Add(a, u(g))) = 10739928
	bW = *I(p.Add(a, v(u(l0))+32))
	az = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 8))) = az
	*J(p.Add(a, base.MemoryEA(m, v(u(g+18)), 0, 8))) = az
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4))) = l0 + 88
	*B(p.Add(a, v(u(g))+26)) = b(base.B2i32(bW == A))
	s = g
	goto d
w:
	if bM != 0 {
		goto b
	}
	goto h
a:
	bO = i(m.ExcTag)
	b6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	bP = Fn20728(m, c)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto c
	}
	{
		m.ExcTag = u(bO)
		m.ExcVals[0] = v(b6)
		m.ExcPending = 1
	}
	goto c
g:
	aO = *I(p.Add(a, v(u(l0))+32))
	if aO != 0 {
		goto x
	}
	b5 = *J(p.Add(a, v(u(d))+128))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = b5
	Q = d + 136
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+96)), 0, 4))) = aP
	*I(p.Add(a, u(Q))) = d + 132
	*J(p.Add(a, v(u(d))+128)) = 0
	*I(p.Add(a, v(u(n))+12)) = n + 8
	*I(p.Add(a, v(u(n))+8)) = 0
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 6384, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aR)), 148, 8))) = 12884901889
y:
	a3 = Fn20734(m, c, l0+60)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 132, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 268, 4))) = T
	*I(p.Add(a, v(u(w))+264)) = T
z:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if U != 0 {
		goto A
	}
	W = 0
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 568, 4))) = W
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if X == 0 {
		goto C
	}
	a8 = Fn10178(m, X, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		goto b
	}
C:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if Y == 0 {
		goto D
	}
	Z = l0 + 84
	ba = Fn10068(m, Y, c, Z)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		goto b
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	*I(p.Add(a, v(u(d))+352)) = bc
	bd = *I(p.Add(a, v(u(n))+52))
	*I(p.Add(a, v(u(n))+52)) = bd | 1
D:
	be = *I(p.Add(a, v(u(l0))+32))
	if be != 0 {
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if x == 0 {
		goto f
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 132, 4)))
	e = x
E:
	if aa == 0 {
		ai = x
		goto i
	}
	l = aa
	y = 0
F:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 577, 1))))
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 578, 1))))
	if bg != 1 {
		goto G
	}
	if ab&1 != 0 {
		goto e
	}
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 578, 1))))
	if bh != 1 {
		goto j
	}
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	bi = *I(p.Add(a, v(u(e))+16))
	bj = *I(p.Add(a, v(u(l))+16))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 112, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 32, 4)))
	bm = m.T0[bl].(func(*base.Module, i, i, i) i)(m, ac, bi, bj)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		goto e
	}
H:
	bA = *I(p.Add(a, v(u(e))+12))
	bB = *I(p.Add(a, v(u(l))+12))
	bC = Fn9471(m, bA, bB)
	a = m.M
	af = bC
I:
	if af != 0 {
		goto e
	}
	if y == 0 {
		f = l
		goto k
	}
	ag = 0
	bD = *I(p.Add(a, v(u(l))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = bD
	Fn52178(m, 1066, ag, k+16)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	s = ag
	goto d
p:
	aM = Fn20731(m, l0, c, t)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto b
	}
	goto g
x:
	aS = *I(p.Add(a, v(u(d))+132))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 312, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 316, 4)))
	if R != aT {
		q = R
		goto J
	}
	aU = Fn20733(m, d+304)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto K
	}
	aW = *I(p.Add(a, v(u(d))+312))
	q = aW
J:
	*I(p.Add(a, v(u(d))+312)) = q + 1
	aX = *I(p.Add(a, v(u(d))+304))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 324, 4)))
	S = 2
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aX+aY<<(uint(S)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aZ+q&255<<(uint(S)%32))), 0, 4))) = aS
K:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 6384, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a1)), 148, 8))) = 12884901889
	a2 = *I(p.Add(a, v(u(l0))+32))
	if a2 != 0 {
		goto z
	}
	goto y
A:
	V = l0 + 76
	a5 = Fn10068(m, U, c, V)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		goto b
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	W = a7
	goto B
f:
	ao = *I(p.Add(a, v(u(l0))+24))
	if ao == 0 {
		goto h
	}
	bM = Fn10178(m, ao, c)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto w
L:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 144, 4)))
	if bH == 0 {
		goto M
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 172, 4)))
	if bI == 0 {
		goto N
	}
M:
	bJ = *I(p.Add(a, v(u(f))+16))
	*I(p.Add(a, v(u(e))+16)) = bJ
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 484, 4)))
	*I(p.Add(a, v(u(e))+484)) = bK
N:
	bL = i(*B(p.Add(a, v(u(e))+495)))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 495, 1))) = b(bL)
	ay = *J(p.Add(a, v(u(e))+436))
	*J(p.Add(a, v(u(f))+436)) = ay
	*I(p.Add(a, v(u(e))+116)) = f
	ak = base.I32_wrap_i64(ay)
	if ak == 10 {
		goto O
	}
	al = 4
P:
	if 5 < ak {
		goto Q
	}
	am = 3
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 628, 4))) = am
	an = *I(p.Add(a, u(e)))
	if an != 0 {
		e = an
		goto E
	}
	goto f
i:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 16, 4)))
	aj = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = 915678
	*I(p.Add(a, u(k))) = bF
	Fn52178(m, 1109, aj, k)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	s = aj
	goto d
S:
	if f != 0 {
		goto L
	}
	ai = e
	goto i
k:
	ah = *I(p.Add(a, u(l)))
	if ah != 0 {
		l = ah
		y = f
		goto F
	}
	goto S
e:
	f = y
	goto k
j:
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	bu = *I(p.Add(a, v(u(e))+16))
	bv = *I(p.Add(a, v(u(l))+16))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 112, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 32, 4)))
	by = m.T0[bx].(func(*base.Module, i, i, i) i)(m, ae, bu, bv)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto e
	}
	goto H
G:
	if ab&1 == 0 {
		goto j
	}
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	bo = *I(p.Add(a, v(u(e))+20))
	bp = *I(p.Add(a, v(u(l))+20))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 112, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 32, 4)))
	bs = m.T0[br].(func(*base.Module, i, i, i) i)(m, ad, bo, bp)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	af = bs
	goto I
O:
	al = 5
	goto P
Q:
	am = al
	goto R
u:
	bS = Fn52150(m, r, 32)
	a = m.M
	bT = m.ExcPending
	if bT == 0 {
		g = bS
		goto v
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn23635(m *base.Module, l0 int32) {
	a := m.M
	var a5, c, am, d, e, an, ao, a6, l, ap, a7, aq, ar, as, x, f i
	var g, at, y, n, au, av, aw, ax, R, a8, a9, r, s, ay, ba, h i
	var S, o, bb, bc, az, bd, be, bf, bg, bh, bi, bj, aA, z, aB, aC i
	var T, aD, U, V, bk, W, bl, X, k, Y, bm, Z, t, bn, bo, A i
	var aE, aa, w, C, bp, D, aF, aG, aH, bq, ab, E, br, F, bs, G i
	var aI, aJ, ac, aK, ad, ae, bt, H, bu, bv, K, bw, bx, q, by, bz i
	var aL, aM, L, aN, aO, af, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ i
	var bK, ag, ah, ai, aj, bL, bM, N, aP, bN, aQ, aR, bO, bP, O, bQ i
	var bR, P, bS, bT, aS, aT, aU, aV i
	var ak, aW, aX, Q, bU, bV, aY, bW, bX, aZ, a0, al, a1, a2, bY, bZ j
	var b0, a3, a4, b1 j
	_, _ = a7, bp
	a5 = m.G0
	c = a5 - 64
	m.G0 = c
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = ak | 2199023255552
	am = 4
	d = i(u(base.I32_wrap_i64(ak))>>(uint(am)%32)) & 31
	if u(am) < u(d) {
		goto l
	}
	if i(1)<<(uint(d)%32)&26 != 0 {
		goto b
	}
l:
	if d == 2 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if e == 0 {
		goto b
	}
	if ak&8796093022208 == 0 {
		goto b
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if an == 0 {
		goto b
	}
	aW = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = aW
	ao = c + 48
	*I(p.Add(a, v(u(c))+44)) = ao
	a6 = *I(p.Add(a, v(u(l0))+8))
	l = c + 36
	*I(p.Add(a, v(u(c))+32)) = l
	*J(p.Add(a, v(u(c))+36)) = aW
	ap = 0
	*I(p.Add(a, v(u(c))+28)) = ap
	a7 = base.B2i32(d == 31)
	if d == 31 {
		goto m
	}
	aq = c + 32
n:
	if d == 31 {
		goto o
	}
	ar = 5
p:
	if d == 31 {
		goto q
	}
	as = c + 28
r:
	x = 0
	f = a6
	g = x
	at = x
	y = x
	n = x
s:
	if u(g) < u(an) {
		goto t
	}
	aX = *J(p.Add(a, v(u(l0))+16))
	au = *I(p.Add(a, v(u(c))+52))
	if au == 0 {
		al = aX
		goto e
	}
	av = base.I32_wrap_i64(j(v(aX)>>9)) & 1073741823
	if d == 31 {
		goto u
	}
	aw = 4
v:
	if av != 0 {
		goto w
	}
	ax = aw
x:
	R = ax + y
	a8 = Fn52206(m, R+41, 8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	r = a8 + 9
	s = r + R
	Q = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = Q
	ay = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s+31)), 0, 1))) = b(ay)
	*J(p.Add(a, base.MemoryEA(m, v(u(s+23)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(s+16)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(s+8)), 0, 8))) = Q
	ba = *I(p.Add(a, v(u(c))+44))
	h = ba
	S = ay
	o = r
f:
	if h != ao {
		goto y
	}
	bb = *I(p.Add(a, v(u(e))+16))
	if u(bb+-1) <= u(S) {
		goto g
	}
	bc = *I(p.Add(a, v(u(l0))+8))
	bU = *J(p.Add(a, v(u(l0))+16))
	az = bc + base.I32_wrap_i64(j(v(bU)>>9))&1073741823 - f
	if az == 0 {
		goto g
	}
	base.MemoryCopy(m, o, f, az)
g:
	if d == 31 {
		goto z
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = bd + au
z:
	be = *I(p.Add(a, v(u(l0))+28))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 16, 4)))
	Fn23617(m, l0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn23616(m, l0, r, R)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if d != 31 {
		goto A
	}
	bi = *I(p.Add(a, v(u(l0))+8))
	Fn23538(m, l0, bi, bf)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
A:
	bV = *J(p.Add(a, v(u(l0))+16))
	aY = bV & -9
	*J(p.Add(a, v(u(l0))+16)) = aY
	aA = *I(p.Add(a, v(u(c))+32))
	if aA == l {
		al = aY
		goto e
	}
	z = aA
B:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	if aB == 0 {
		goto C
	}
	Fn9058(m, aB+-9)
	a = m.M
C:
	aC = *I(p.Add(a, v(u(z))+4))
	if aC == 0 {
		goto D
	}
	T = aC
E:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if aD != 0 {
		T = aD
		goto E
	}
	W = T
F:
	if W != l {
		z = W
		goto B
	}
	bW = *J(p.Add(a, v(u(l0))+16))
	al = bW
e:
	*J(p.Add(a, v(u(l0))+16)) = al & -8796093022209
	H = *I(p.Add(a, v(u(c))+36))
	if H == 0 {
		goto G
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	Fn23565(m, bu)
	a = m.M
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	Fn23565(m, bv)
	a = m.M
	Fn9018(m, H, 28)
	a = m.M
G:
	K = *I(p.Add(a, v(u(c))+48))
	if K == 0 {
		goto b
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	Fn23566(m, bw)
	a = m.M
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	Fn23566(m, bx)
	a = m.M
	Fn9018(m, K, 28)
	a = m.M
b:
	m.G0 = c + 64
	return
m:
	aq = ap
	goto n
o:
	ar = 0
	goto p
q:
	as = 0
	goto r
h:
	f = aS
	g = g + 1
	at = aT
	y = aU
	n = aV
	goto s
i:
	aS = f
	aT = 0
	aU = y
	aV = g
	goto h
H:
	aS = ah
	aT = 1
	aU = y + ar + aQ
	aV = n
	goto h
a:
	bP = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if O == 0 {
		goto I
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Fn23565(m, bQ)
	a = m.M
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	Fn23565(m, bR)
	a = m.M
	Fn9018(m, O, 28)
	a = m.M
I:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if P == 0 {
		goto J
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Fn23566(m, bS)
	a = m.M
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	Fn23566(m, bT)
	a = m.M
	Fn9018(m, P, 28)
	a = m.M
J:
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	return
t:
	q = Fn23546(m, e, g)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	a2 = a1 & 496
	if a2 == 48 {
		goto K
	}
	if a1&8 == 0 {
		goto c
	}
	goto i
u:
	aw = 0
	goto v
w:
	ax = av
	goto x
y:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	X = *I(p.Add(a, v(u(h))+20))
	k = *I(p.Add(a, v(u(h))+16))
	Y = Fn23546(m, e, k)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if X == 0 {
		t = o
		goto L
	}
	Z = bl - X
	if Z == 0 {
		goto M
	}
	base.MemoryCopy(m, o, X, Z)
M:
	t = o + Z
L:
	bX = *J(p.Add(a, v(u(l0))+16))
	aZ = 496
	if bX&aZ == aZ {
		A = t
		goto N
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 16, 4)))
	bo = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(bo)
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 1, 4))) = i(u(bn)>>4) & 31
	A = t + 5
N:
	aE = *I(p.Add(a, v(u(c))+36))
	if aE == 0 {
		goto j
	}
	aa = l
	w = aE
O:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	bp = base.B2i32(u(C) < u(k))
	if u(C) < u(k) {
		goto P
	}
	D = w
Q:
	if u(C) < u(k) {
		goto R
	}
	aF = 0
S:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(w+aF)), 0, 4)))
	if aG != 0 {
		aa = D
		w = aG
		goto O
	}
	if D == l {
		goto j
	}
	if u(C) < u(k) {
		goto T
	}
	aH = w
U:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 16, 4)))
	if u(bq) <= u(k) {
		ab = D
		goto V
	}
j:
	ab = l
V:
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 16, 8)))
	if a0&496 == 48 {
		goto W
	}
	E = base.I32_wrap_i64(j(v(a0)>>9)) & 1073741823
	if E == 0 {
		G = E
		goto d
	}
	br = *I(p.Add(a, v(u(Y))+8))
	base.MemoryCopy(m, A, br, E)
	G = E
d:
	aI = A + G
	aJ = *I(p.Add(a, v(u(h))+4))
	if aJ == 0 {
		goto X
	}
	ac = aJ
Y:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if aK != 0 {
		ac = aK
		goto Y
	}
	h = ac
	S = k
	o = aI
	goto f
D:
	U = z
Z:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if U != bk {
		U = V
		goto Z
	}
	W = V
	goto F
P:
	D = aa
	goto Q
R:
	aF = 4
	goto S
T:
	aH = aa
	goto U
W:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 24, 4)))
	if F == 0 {
		G = F
		goto d
	}
	bs = *I(p.Add(a, v(u(ab))+20))
	base.MemoryCopy(m, A, bs, F)
	G = F
	goto d
X:
	ad = h
aa:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if base.B2i32(ad == bt) == 0 {
		ad = ae
		goto aa
	}
	h = ae
	S = k
	o = aI
	goto f
c:
	if g != 0 {
		goto ab
	}
	L = *I(p.Add(a, v(u(l0))+8))
	if L != 0 {
		goto ac
	}
	aN = aq
ad:
	if L != 0 {
		goto ae
	}
	aO = as
af:
	ah = f
	ai = aN
	aj = aO
k:
	a3 = *J(p.Add(a, v(u(q))+16))
	if a3&496 == 48 {
		goto ag
	}
	aQ = base.I32_wrap_i64(j(v(a3)>>9)) & 1073741823
ah:
	*I(p.Add(a, v(u(c))+20)) = ai
	*I(p.Add(a, v(u(c))+16)) = aj
	*I(p.Add(a, v(u(c))+12)) = g
	aR = c + 12
	Fn23568(m, c+56, c+44, aR, aR)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto H
K:
	bz = *I(p.Add(a, v(u(q))+8))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 8, 4)))
	aM = *I(p.Add(a, v(u(l0))+8))
	if u(aL) <= u(aM) {
		goto c
	}
	bY = *J(p.Add(a, v(u(l0))+16))
	if u(aL) < u(aM+base.I32_wrap_i64(j(v(bY)>>9))&1073741823) {
		goto i
	}
	goto c
ab:
	af = 0
	if (at|base.B2i32(f == af))&1 == af {
		goto ai
	}
	ah = f
	ai = af
	aj = 0
	goto k
ac:
	aN = L + 4
	goto ad
ae:
	aO = L
	goto af
ai:
	if a2 != 48 {
		goto aj
	}
	bA = Fn23546(m, e, n)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 8, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 8, 4)))
	bE = Fn23546(m, e, n)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(bE)), 16, 8)))
	ag = bD + base.I32_wrap_i64(j(v(bZ)>>9))&1073741823 + -4
ak:
	ah = ag
	ai = ag
	aj = f
	goto k
aj:
	bG = Fn23546(m, e, n)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 8, 4)))
	bJ = Fn23546(m, e, n)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(bJ)), 16, 8)))
	ag = bI + base.I32_wrap_i64(j(v(b0)>>9))&1073741823
	goto ak
ag:
	*I(p.Add(a, v(u(c))+24)) = 0
	bL = Fn23494(m, q, c+24)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	a4 = *J(p.Add(a, v(u(q))+16))
	N = *I(p.Add(a, v(u(c))+24))
	if base.I32_wrap_i64(j(v(a4)>>9))&1073741823 == N {
		goto al
	}
	*J(p.Add(a, v(u(q))+16)) = base.I64_extend_i32_u(N&1073741823)<<9 | a4&-4947802324481
al:
	*I(p.Add(a, v(u(c))+20)) = N
	*I(p.Add(a, v(u(c))+16)) = bL
	*I(p.Add(a, v(u(c))+12)) = g
	aP = c + 12
	Fn23567(m, c+56, c+32, aP, aP)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aQ = N
	goto ah
}
func Fn25232(m *base.Module, l0 int32) {
	a := m.M
	var y, b, z, A, c, e, B, C, d, f, D, E, F, G, H, J i
	var K, L, N, g, O, P, Q, R, S, T, U, V, W, h, X, Y i
	var Z, aa, ab, ac, ad, ae, af, k, ag, ah, ai, aj, ak, al, am, an i
	var ao, l, ap, aq, ar, as, at, au, av, aw, ax, n, ay, az, aA, aB i
	var aC, aD, aE, aF, aG, o, aH, aI, aJ, aK, aL, aM, aN, aO, aP, q i
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, r, aZ, a0, a1, a2, a3, a4 i
	var a5, a6, a7, s, a8, a9, ba, bb, bc, bd, be, bf, bg, t, bh, bi i
	var bj, bk, bl, bm, bn, bo, bp, w, bq, br, bs, bt, bu, bv, bw, bx i
	var by, x, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM i
	var bN, bO, bP i
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 j
	_ = B
	y = m.G0
	b = y - 192
	m.G0 = b
	Fn9045(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = i(m.ExcTag)
	bQ = j(m.ExcVals[0])
	m.ExcPending = 0
	if A == 0 {
		goto d
	}
	m.ExcPending = 1
a:
	return
d:
	c = i(bQ)
	m.G0 = b
	e = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 10754856
	*I(p.Add(a, u(e))) = 0
	B = Fn9026(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if d != 13 {
		goto e
	}
	f = Fn9042(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l0
	*I(p.Add(a, u(b))) = G
	Fn52178(m, 3044, 0, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto f
	}
	Fn9043(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
b:
	m.G0 = b + 192
	return
e:
	if d != 12 {
		goto g
	}
	g = Fn9042(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l0
	*I(p.Add(a, v(u(b))+16)) = R
	Fn52178(m, 3045, 0, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto h
	}
	Fn9043(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
f:
	K = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		{
			m.ExcTag = u(K)
			m.ExcVals[0] = v(bR)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if d != 11 {
		goto i
	}
	h = Fn9042(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = l0
	*I(p.Add(a, v(u(b))+32)) = aa
	Fn52178(m, 3046, 0, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto j
	}
	Fn9043(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
h:
	U = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		{
			m.ExcTag = u(U)
			m.ExcVals[0] = v(bS)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if d != 10 {
		goto k
	}
	k = Fn9042(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, k)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = l0
	*I(p.Add(a, v(u(b))+48)) = aj
	Fn52178(m, 3047, 0, b+48)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto l
	}
	Fn9043(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
j:
	ad = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		{
			m.ExcTag = u(ad)
			m.ExcVals[0] = v(bT)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if d != 9 {
		goto m
	}
	l = Fn9042(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4)))
	as = m.T0[ar].(func(*base.Module, i) i)(m, l)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = l0
	*I(p.Add(a, v(u(b))+64)) = as
	Fn52178(m, 3048, 0, b+64)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto n
	}
	Fn9043(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto b
l:
	am = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		{
			m.ExcTag = u(am)
			m.ExcVals[0] = v(bU)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if d != 8 {
		goto o
	}
	n = Fn9042(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 8, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, n)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = l0
	*I(p.Add(a, v(u(b))+80)) = aB
	Fn52178(m, 3049, 0, b+80)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto p
	}
	Fn9043(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
n:
	av = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		{
			m.ExcTag = u(av)
			m.ExcVals[0] = v(bV)
			m.ExcPending = 1
		}
		goto a
	}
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
o:
	if d != 7 {
		goto q
	}
	o = Fn9042(m, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 8, 4)))
	aK = m.T0[aJ].(func(*base.Module, i) i)(m, o)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4))) = l0
	*I(p.Add(a, v(u(b))+96)) = aK
	Fn52178(m, 3050, 0, b+96)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto r
	}
	Fn9043(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
p:
	aE = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		{
			m.ExcTag = u(aE)
			m.ExcVals[0] = v(bW)
			m.ExcPending = 1
		}
		goto a
	}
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
q:
	if d != 6 {
		goto s
	}
	q = Fn9042(m, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 4)))
	aT = m.T0[aS].(func(*base.Module, i) i)(m, q)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4))) = l0
	*I(p.Add(a, v(u(b))+112)) = aT
	Fn52178(m, 3051, 0, b+112)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto t
	}
	Fn9043(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
r:
	aN = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		{
			m.ExcTag = u(aN)
			m.ExcVals[0] = v(bX)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if d != 5 {
		goto u
	}
	r = Fn9042(m, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 8, 4)))
	a2 = m.T0[a1].(func(*base.Module, i) i)(m, r)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4))) = l0
	*I(p.Add(a, v(u(b))+128)) = a2
	Fn52178(m, 3052, 0, b+128)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto v
	}
	Fn9043(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
t:
	aW = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	aX = m.ExcPending
	if aX == 0 {
		{
			m.ExcTag = u(aW)
			m.ExcVals[0] = v(bY)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if d != 4 {
		goto w
	}
	s = Fn9042(m, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 8, 4)))
	bb = m.T0[ba].(func(*base.Module, i) i)(m, s)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 148, 4))) = l0
	*I(p.Add(a, v(u(b))+144)) = bb
	Fn52178(m, 3852, 0, b+144)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto x
	}
	Fn9043(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
v:
	a5 = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	a6 = m.ExcPending
	if a6 == 0 {
		{
			m.ExcTag = u(a5)
			m.ExcVals[0] = v(bZ)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if d != 3 {
		goto y
	}
	t = Fn9042(m, c)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 8, 4)))
	bk = m.T0[bj].(func(*base.Module, i) i)(m, t)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4))) = l0
	*I(p.Add(a, v(u(b))+160)) = bk
	Fn52178(m, 3053, 0, b+160)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto z
	}
	Fn9043(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
x:
	be = i(m.ExcTag)
	b0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	bf = m.ExcPending
	if bf == 0 {
		{
			m.ExcTag = u(be)
			m.ExcVals[0] = v(b0)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	w = Fn9042(m, c)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if d != 2 {
		goto A
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 8, 4)))
	bt = m.T0[bs].(func(*base.Module, i) i)(m, w)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 180, 4))) = l0
	*I(p.Add(a, v(u(b))+176)) = bt
	Fn52178(m, 3054, 0, b+176)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto B
	}
	Fn9043(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
z:
	bn = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	bo = m.ExcPending
	if bo == 0 {
		{
			m.ExcTag = u(bn)
			m.ExcVals[0] = v(b1)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	x = 0
	Fn52178(m, 1105, x, x)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto C
	}
	Fn9043(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
B:
	bw = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	bx = m.ExcPending
	if bx == 0 {
		{
			m.ExcTag = u(bw)
			m.ExcVals[0] = v(b2)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bA = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	bB = m.ExcPending
	if bB == 0 {
		{
			m.ExcTag = u(bA)
			m.ExcVals[0] = v(b3)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn25750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	e := m.M
	var a6, c, j, a, f, s, k, y, l, g, a7, a8, a9, an, ao, z i
	var A, t, o, n, ap, ba, bb, bc, aq, L, ar, as, bd, N, O, P i
	var at, au, be, av, bf, B, Q, aw, ax, ay, bg, az, aA, bh, bi, R i
	var S, T, aB, aC, aD, bj, C, U, aE, aF, aG, bk, w, d, b, x i
	var aH, V, aI, W, X, bl, aJ, Y, aK, D, aL, aM, E, Z, aa, aN i
	var F, ab, aO, ac, aP, aQ, q, r, ad, aR, ae, aS, aT, af, h, aU i
	var aV, aW, bm, bn, aX, aY, aZ, a0, ag, G, ah, H, J, K, ai, a1 i
	var a2, a3, aj, ak, bo, al, bp, a4, a5, am i
	a6 = m.G0
	c = a6 - 80
	m.G0 = c
	if l5 == 0 {
		goto a
	}
	j = l0
	a = l1
	f = l2
	s = l4
	k = l5
f:
	if s <= l7 {
		goto d
	}
	if k <= l7 {
		goto d
	}
	if s == 0 {
		goto a
	}
	y = j
	l = s
	g = j
g:
	a7 = *I(p.Add(e, base.MemoryEA(m, v(u(l3)), 0, 4)))
	a8 = m.T0[a7].(func(*base.Module, i, i) i)(m, a, g)
	e = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if a8 != 0 {
		goto h
	}
	an = 72
	ao = l + -1
	if ao != 0 {
		y = y + an
		l = ao
		g = g + an
		goto g
	}
a:
	m.G0 = c + 80
	return
i:
	if a == f {
		goto a
	}
	G = 0
j:
	base.MemoryCopy(m, l6+G, a+G, i(72))
	ah = G + 72
	if a+ah != f {
		G = ah
		goto j
	}
	H = a
	J = f + -72
	K = l6 + ah
k:
	if H != j {
		goto l
	}
	ai = 0
m:
	a1 = ai + -72
	a2 = K + a1
	base.MemoryCopy(m, J+ai, a2, i(72))
	if a2 != l6 {
		ai = a1
		goto m
	}
	goto a
h:
	if k <= l {
		goto n
	}
	ar = base.I32_div_s(k, i(2))
	as = a + ar*72
	if g != a {
		goto o
	}
	aw = a
	ax = a
	ay = g
p:
	bg = base.I32_div_s(ax-aw, i(72))
	w = ar
	d = as
	b = ay
	x = bg
q:
	if b == a {
		h = d
		goto c
	}
	if a == d {
		h = b
		goto c
	}
	aH = b + 72
	if aH != a {
		goto r
	}
	base.MemoryCopy(m, c+8, b, i(72))
	V = d - a
	if V == 0 {
		goto s
	}
	base.MemoryCopy(m, b, aH, V)
s:
	aI = b + V
	base.MemoryCopy(m, aI, c+8, i(72))
	h = aI
c:
	aU = k - w
	aV = l - x
	aW = w + x
	if k-aW+l <= aW {
		goto t
	}
	Fn25750(m, g, b, h, l3, x, w, l6, l7)
	e = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	aX = h
	aY = d
	aZ = f
	a0 = aV
	ag = aU
u:
	if ag != 0 {
		j = aX
		a = aY
		f = aZ
		s = a0
		k = ag
		goto f
	}
	goto a
d:
	if k < s {
		goto i
	}
	if j == a {
		goto a
	}
	z = 0
v:
	base.MemoryCopy(m, l6+z, j+z, i(72))
	A = z + 72
	if j+A != a {
		z = A
		goto v
	}
	t = j
	o = a
	n = l6
w:
	if o != f {
		goto x
	}
	ap = l6 - n + A
	if ap == 0 {
		goto a
	}
	base.MemoryCopy(m, t, n, ap)
	goto a
b:
	return
x:
	ba = *I(p.Add(e, base.MemoryEA(m, v(u(l3)), 0, 4)))
	bb = m.T0[ba].(func(*base.Module, i, i) i)(m, o, n)
	e = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	if bb == 0 {
		goto y
	}
	base.MemoryCopy(m, t, o, i(72))
	aq = o + 72
	L = n
z:
	if l6+A != L {
		t = t + 72
		o = aq
		n = L
		goto w
	}
	goto a
y:
	base.MemoryCopy(m, t, n, i(72))
	aq = o
	L = n + 72
	goto z
n:
	if l != 1 {
		goto A
	}
	base.MemoryCopy(m, c+8, g, i(72))
	base.MemoryCopy(m, g, a, i(72))
	base.MemoryCopy(m, a, c+8, i(72))
	goto a
o:
	bd = base.I32_div_s(a-y, i(72))
	N = g
	O = bd
B:
	P = i(u(O) >> 1)
	at = 72
	au = N + P*at
	be = *I(p.Add(e, u(l3)))
	av = m.T0[be].(func(*base.Module, i, i) i)(m, as, au)
	e = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	if av != 0 {
		goto C
	}
	B = au + at
D:
	if av != 0 {
		goto E
	}
	Q = O + (P ^ -1)
F:
	if Q != 0 {
		N = B
		O = Q
		goto B
	}
	aw = y
	ax = B
	ay = B
	goto p
C:
	B = N
	goto D
E:
	Q = P
	goto F
A:
	az = base.I32_div_s(l, i(2))
	aA = g + az*72
	if f != a {
		goto G
	}
	aE = f
	aF = f
	aG = a
H:
	bk = base.I32_div_s(aE-aF, i(72))
	w = bk
	d = aG
	b = aA
	x = az
	goto q
G:
	bh = *I(p.Add(e, u(l3)))
	bi = base.I32_div_s(f-a, i(72))
	R = a
	S = bi
I:
	T = i(u(S) >> 1)
	aB = 72
	aC = R + T*aB
	aD = m.T0[bh].(func(*base.Module, i, i) i)(m, aC, aA)
	e = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	if aD != 0 {
		goto J
	}
	C = R
K:
	if aD != 0 {
		goto L
	}
	U = T
M:
	if U != 0 {
		R = C
		S = U
		goto I
	}
	aE = C
	aF = a
	aG = C
	goto H
J:
	C = aC + aB
	goto K
L:
	U = S + (T ^ -1)
	goto M
r:
	if a+72 != d {
		goto N
	}
	W = d + -72
	base.MemoryCopy(m, c+8, W, i(72))
	X = W - b
	bl = base.I32_div_s(X, i(-72))
	aJ = d + bl*72
	if W == b {
		goto e
	}
	if X == 0 {
		goto e
	}
	base.MemoryCopy(m, aJ, b, X)
e:
	base.MemoryCopy(m, b, c+8, i(72))
	h = aJ
	goto c
N:
	Y = a - b
	aK = 72
	D = base.I32_div_s(Y, aK)
	aL = d - a
	aM = base.I32_div_s(aL, aK)
	if D != aM {
		goto O
	}
	E = 0
P:
	Z = b + E
	base.MemoryCopy(m, c+8, Z, i(72))
	aa = a + E
	base.MemoryCopy(m, Z, aa, i(72))
	base.MemoryCopy(m, aa, c+8, i(72))
	if Z+72 == a {
		goto Q
	}
	aN = 72
	if aa+aN != d {
		E = E + aN
		goto P
	}
Q:
	h = a
	goto c
O:
	ab = aM
	ac = D
	F = ab
	aO = ac
R:
	aP = base.I32_rem_s(aO, F)
	if aP != 0 {
		ab = aP
		ac = F
		F = ab
		aO = ac
		goto R
	}
	aQ = b + F*72
S:
	q = aQ + -72
	base.MemoryCopy(m, c+8, q, i(72))
	ad = q + Y
	ae = q
	r = ad
	aR = ae
T:
	base.MemoryCopy(m, aR, r, i(72))
	aS = 72
	aT = base.I32_div_s(d-r, aS)
	if D < aT {
		goto U
	}
	af = b + (D-aT)*aS
V:
	if af != q {
		ad = af
		ae = r
		r = ad
		aR = ae
		goto T
	}
	base.MemoryCopy(m, r, c+8, i(72))
	if q != b {
		aQ = q
		goto S
	}
	h = b + aL
	goto c
U:
	af = r + Y
	goto V
t:
	Fn25750(m, h, d, f, l3, aV, aU, l6, l7)
	e = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	aX = g
	aY = b
	aZ = h
	a0 = x
	ag = w
	goto u
l:
	a3 = -72
	aj = K + a3
	ak = H + a3
	bo = *I(p.Add(e, base.MemoryEA(m, v(u(l3)), 0, 4)))
	al = m.T0[bo].(func(*base.Module, i, i) i)(m, aj, ak)
	e = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	if al != 0 {
		goto W
	}
	a4 = aj
X:
	base.MemoryCopy(m, J, a4, i(72))
	if al != 0 {
		goto Y
	}
	a5 = H
Z:
	if al != 0 {
		goto aa
	}
	am = aj
ab:
	if am != l6 {
		H = a5
		J = J + -72
		K = am
		goto k
	}
	goto a
W:
	a4 = ak
	goto X
Y:
	a5 = ak
	goto Z
aa:
	am = K
	goto ab
}
func Fn25894(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, c, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, z, aD i
	var d, W, A, aE, X, aF, aG, Y, aH, aI, s, aJ, C, aK, aL, aM i
	var f, aN, aO, aP, aQ, Z, aR, aa, aS, D, E, aT, aU, aV, aW, aX i
	var aY, aZ, t, a0, F, a1, a2, a3, g, a4, a5, a6, ab, G, a7, a8 i
	var a9, o, ac, ba, bb, bc, ad, bd, ae, af, be, bf, K, ag, bg, bh i
	var bi, bj, bk, w, bl, L, bm, bn, bo, k, bp, bq, br, ah, N, bs i
	var bt, O, bu, bv, x, bw, P, bx, by, bz, l, bA, bB, bC, ai, Q i
	var q, e, bD, bE, bF, bG, bH, bI, bJ, bK, bL, R, aj, bM, bN, bO i
	var bP, y, bQ, S, bR, bS, bT, n, bU, bV, bW, bX, bY, T i
	var bZ, b0, ak, b1, al, am, an, b2, b3, ao, b4, r, ap, b5, b6, b7 j
	var V j
	aq = m.G0
	c = aq - 16
	m.G0 = c
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 116, 4)))
	at = m.T0[as].(func(*base.Module, i) i)(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 2 {
		T = l0
		goto d
	}
	av = *I(p.Add(a, u(l0)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 672, 4)))
	ax = m.T0[aw].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 19 {
		T = l0
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	*I(p.Add(a, v(u(c))+8)) = c + 4
	az = *I(p.Add(a, u(l0)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 188, 4)))
	bZ = m.T0[aA].(func(*base.Module, i) j)(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if bZ != 0 {
		goto e
	}
	b0 = Fn10145(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if base.I32_wrap_i64(b0) != 0 {
		goto e
	}
	z = Fn9798(m, 168)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if z == 0 {
		goto h
	}
	ak = 0
	d = Fn12990(m, z)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = ak
	W = 1
	*I(p.Add(a, v(u(d))+136)) = W
	*B(p.Add(a, v(u(d))+132)) = b(W)
	A = 0
	*I(p.Add(a, v(u(d))+128)) = A
	*I(p.Add(a, v(u(d))+112)) = A
	aE = 8
	*B(p.Add(a, v(u(d))+98)) = b(aE)
	*I(p.Add(a, u(d))) = 9918340
	*B(p.Add(a, v(u(d))+104)) = b(A)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+116)) = d + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = ak
	b1 = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	al = b1 * 21
	if base.I32_wrap_i64(j(v(al)>>32)) != 0 {
		goto i
	}
	X = base.I32_wrap_i64(al)
j:
	*I(p.Add(a, v(u(d))+80)) = X
	aF = 8
	*B(p.Add(a, v(u(d))+98)) = b(aF)
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 1))) = b(aG)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	am = 0
	*J(p.Add(a, v(u(d))+144)) = am
	Y = 1
	*I(p.Add(a, v(u(d))+80)) = Y
	*H(p.Add(a, v(u(d))+103)) = h(Y)
	*I(p.Add(a, u(d))) = 9756752
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = am
h:
	aH = m.G1
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+380)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	C = *I(p.Add(a, v(u(s))+4))
	if u(aJ-C) < 8 {
		goto k
	}
	*I(p.Add(a, v(u(s))+4)) = C + 8
	f = C
l:
	if f != 0 {
		goto m
	}
	aN = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4))) = 0
b:
	bX = Fn25244(m, c+4)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	T = bX
d:
	m.G0 = c + 16
	return T
a:
	return 0
e:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	if aQ == 0 {
		goto n
	}
	Z = *I(p.Add(a, v(u(l0))+164))
	aR = *I(p.Add(a, v(u(l0))+168))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	if Z == aa {
		goto b
	}
	aS = m.G1
	D = Z
o:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 188, 4)))
	an = m.T0[aU].(func(*base.Module, i) j)(m, E)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if an != an&b2 {
		goto f
	}
	aW = *I(p.Add(a, v(u(l0))+176))
	aX = Fn25916(m, E, aW, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aS+380)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	F = *I(p.Add(a, v(u(t))+4))
	if u(a0-F) < 8 {
		goto p
	}
	*I(p.Add(a, v(u(t))+4)) = F + 8
	g = F
q:
	if g != 0 {
		goto r
	}
	a4 = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4))) = 0
f:
	ab = *I(p.Add(a, u(D)))
	if ab != aa {
		D = ab
		goto o
	}
	goto b
i:
	X = -1
	goto j
k:
	aK = Fn52150(m, s, 8)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		f = aK
		goto l
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = z
	aO = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4))) = f
	*I(p.Add(a, v(u(c))+8)) = f
	aP = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = aP + 1
	goto b
n:
	b3 = *J(p.Add(a, v(u(l0))+144))
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	G = *I(p.Add(a, v(u(l0))+164))
	a7 = *I(p.Add(a, v(u(l0))+168))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	if G == a8 {
		O = G
		goto s
	}
	a9 = m.G1
	o = G
t:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 188, 4)))
	b4 = m.T0[bb].(func(*base.Module, i) j)(m, ac)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if b4&ao == 0 {
		goto c
	}
	ad = *I(p.Add(a, u(o)))
	bd = *I(p.Add(a, v(u(l0))+168))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	if ad == ae {
		goto c
	}
	af = *I(p.Add(a, v(u(o))+4))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 156, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 24, 4)))
	K = ad
u:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 156, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 24, 4)))
	if bf != bh {
		goto v
	}
	bi = Fn25916(m, af, ag, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(a9+380)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	L = *I(p.Add(a, v(u(w))+4))
	if u(bl-L) < 8 {
		goto w
	}
	*I(p.Add(a, v(u(w))+4)) = L + 8
	k = L
x:
	if k != 0 {
		goto y
	}
	bp = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4))) = 0
c:
	N = *I(p.Add(a, u(o)))
	bs = *I(p.Add(a, v(u(l0))+168))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	if N != bt {
		o = N
		goto t
	}
	O = N
s:
	if v(base.I64_popcnt(ao&b3)) < 3 {
		goto z
	}
	bu = m.G1
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu+380)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	P = *I(p.Add(a, v(u(x))+4))
	if u(bw-P) < 8 {
		goto A
	}
	*I(p.Add(a, v(u(x))+4)) = P + 8
	l = P
B:
	if l != 0 {
		goto C
	}
	bA = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4))) = 0
	goto b
p:
	a1 = Fn52150(m, t, 8)
	a = m.M
	a2 = m.ExcPending
	if a2 == 0 {
		g = a1
		goto q
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = aX
	a5 = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4))) = g
	*I(p.Add(a, v(u(c))+8)) = g
	a6 = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = a6 + 1
	goto f
v:
	ah = *I(p.Add(a, u(K)))
	if ah != ae {
		K = ah
		goto u
	}
	goto c
w:
	bm = Fn52150(m, w, 8)
	a = m.M
	bn = m.ExcPending
	if bn == 0 {
		k = bm
		goto x
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = bi
	bq = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4))) = k
	*I(p.Add(a, v(u(c))+8)) = k
	br = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = br + 1
	goto c
z:
	ai = *I(p.Add(a, v(u(l0))+164))
	if ai == O {
		goto b
	}
	Q = ai
	q = 0
	r = 0
D:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 188, 4)))
	ap = m.T0[bE].(func(*base.Module, i) j)(m, e)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	b5 = *J(p.Add(a, u(l1)))
	if ap != ap&b5 {
		R = q
		V = r
		goto g
	}
	bG = *I(p.Add(a, u(e)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 188, 4)))
	b6 = m.T0[bH].(func(*base.Module, i) j)(m, e)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if b6&r != 0 {
		R = q
		V = r
		goto g
	}
	bJ = *I(p.Add(a, u(e)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 188, 4)))
	b7 = m.T0[bK].(func(*base.Module, i) j)(m, e)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if q != 0 {
		goto E
	}
	R = e
	V = b7 | r
g:
	aj = *I(p.Add(a, u(Q)))
	if aj != O {
		Q = aj
		q = R
		r = V
		goto D
	}
	goto b
A:
	bx = Fn52150(m, x, 8)
	a = m.M
	by = m.ExcPending
	if by == 0 {
		l = bx
		goto B
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = l0
	bB = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4))) = l
	*I(p.Add(a, v(u(c))+8)) = l
	bC = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = bC + 1
	goto b
E:
	bM = Fn25916(m, q, e, l0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = m.G1
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(bO+380)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	S = *I(p.Add(a, v(u(y))+4))
	if u(bQ-S) < 8 {
		goto F
	}
	*I(p.Add(a, v(u(y))+4)) = S + 8
	n = S
G:
	if n != 0 {
		goto H
	}
	bU = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(bU)), 0, 4))) = 0
	goto b
F:
	bR = Fn52150(m, y, 8)
	a = m.M
	bS = m.ExcPending
	if bS == 0 {
		n = bR
		goto G
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = bM
	bV = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(bV)), 0, 4))) = n
	*I(p.Add(a, v(u(c))+8)) = n
	bW = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = bW + 1
	goto b
}
func Fn29080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, c, o, d, Y, Z, g, aa, w, ab, x, ac, ad, ae, af, ag i
	var ah, q, y, ai, aj, ak, z, al, am, e, an, ao, h, ap, A, aq i
	var C, ar, as, at, D, E, au, av, f, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, k, aG, aH, l, aI, F, aJ, G, aK, aL, aM, n, aN i
	var H, aO, K, aP, aQ, aR, L, N, aS, aT, r, aU, aV, aW, s, aX i
	var O, t, aY, aZ, a0, P, a1, a2, a3, a4, a5, a6, Q, a7, a8, a9 i
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, R, bl, bm, bn, bo i
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, T, bz, bA, bB, bC, bD i
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT i
	var bU, bV, bW, U, bX, bY, bZ, b0, b1, V, b2, b3, b4 i
	var b5, b6, b7, b8, W, b9, ca, cb, cc, cd, ce j
	_, _, _, _, _, _ = aa, ap, aC, aI, aK, aN
	X = m.G0
	c = X - 48
	m.G0 = c
	o = l0 + 4
	d = Fn11138(m, c+12, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	aa = base.B2i32(g < 0)
	if g < 0 {
		goto d
	}
	w = d
e:
	ab = *I(p.Add(a, v(u(d))+4))
	if g < 0 {
		goto f
	}
	x = g
g:
	ac = Fn52155(m, o, w, x)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = ac
	ah = *I(p.Add(a, v(u(d))+4))
	q = i(*S(p.Add(a, v(u(d))+11)))
	if q < 0 {
		goto i
	}
	y = q
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = y
	if -1 < q {
		goto k
	}
	ai = *I(p.Add(a, u(d)))
	Fn9058(m, ai)
	a = m.M
k:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj+-48)), 0, 4)))
	z = l2 + ak
	al = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 20, 4)))
	e = m.T0[am].(func(*base.Module, i) i)(m, z)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	ap = base.B2i32(h < 0)
	if h < 0 {
		goto l
	}
	A = e
m:
	aq = *I(p.Add(a, v(u(e))+4))
	if h < 0 {
		goto n
	}
	C = h
o:
	ar = Fn52155(m, o, A, C)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = *I(p.Add(a, v(u(e))+4))
	D = i(*S(p.Add(a, v(u(e))+11)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = ar
	if D < 0 {
		goto p
	}
	E = D
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = E
	au = *I(p.Add(a, u(l2)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 56, 4)))
	f = m.T0[av].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if ax < 0 {
		goto r
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = ay
	b6 = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = b6
s:
	aC = Fn12956(m, c+32, 1015363, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	aE = *I(p.Add(a, u(l2)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 60, 4)))
	k = m.T0[aF].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	aI = base.B2i32(l < 0)
	if l < 0 {
		goto t
	}
	F = k
u:
	aJ = *I(p.Add(a, v(u(k))+4))
	if l < 0 {
		goto v
	}
	G = l
w:
	aK = Fn12956(m, c+32, F, G)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	aN = base.B2i32(n < 0)
	if n < 0 {
		goto x
	}
	H = c + 32
y:
	aO = *I(p.Add(a, v(u(c))+36))
	if n < 0 {
		goto z
	}
	K = n
A:
	aP = Fn52155(m, o, H, K)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = aP
	aR = *I(p.Add(a, v(u(c))+36))
	L = i(*S(p.Add(a, v(u(c))+43)))
	if L < 0 {
		goto B
	}
	N = L
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = N
	aS = *I(p.Add(a, u(l2)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 68, 4)))
	r = m.T0[aT].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if aW < 0 {
		goto D
	}
	s = r
E:
	*I(p.Add(a, v(u(c))+12)) = s
	aX = Fn9478(m, s)
	a = m.M
	O = 0
	*B(p.Add(a, v(u(c))+28)) = b(O)
	*I(p.Add(a, v(u(c))+24)) = O
	*I(p.Add(a, v(u(c))+20)) = 15078284
	*I(p.Add(a, v(u(c))+16)) = aX
	t = Fn28376(m, l1, c+12)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = t
	if t == 0 {
		goto F
	}
	aZ = *I(p.Add(a, u(l2)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 160, 4)))
	P = m.T0[a0].(func(*base.Module, i) i)(m, l2)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 1))) = b(P)
	if P != 0 {
		goto G
	}
	a2 = *I(p.Add(a, u(l2)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 148, 4)))
	b7 = m.T0[a3].(func(*base.Module, i) j)(m, l2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+104)) = b7
G:
	a5 = *I(p.Add(a, u(l2)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 176, 4)))
	Q = m.T0[a6].(func(*base.Module, i) i)(m, l2)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 121, 1))) = b(Q)
	if Q != 0 {
		goto H
	}
	a8 = *I(p.Add(a, u(l2)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 164, 4)))
	b8 = m.T0[a9].(func(*base.Module, i) j)(m, l2)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+112)) = b8
H:
	bb = *I(p.Add(a, u(l2)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 120, 4)))
	bd = m.T0[bc].(func(*base.Module, i) i)(m, l2)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		W = 0
		goto I
	}
	bf = *I(p.Add(a, u(l2)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 108, 4)))
	bh = m.T0[bg].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	W = base.I64_extend_i32_u(bh)
I:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = W
	bj = *I(p.Add(a, u(l2)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 104, 4)))
	R = m.T0[bk].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+122)) = b(R)
	b9 = *J(p.Add(a, v(u(l0))+128))
	if R|base.B2i32(b9 != 0) != 0 {
		goto J
	}
	bm = *I(p.Add(a, u(l2)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 92, 4)))
	ca = m.T0[bn].(func(*base.Module, i) j)(m, l2)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+96)) = ca
J:
	bp = *I(p.Add(a, u(l2)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 136, 4)))
	br = m.T0[bq].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		T = 0
		goto K
	}
	bt = *I(p.Add(a, u(l2)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 124, 4)))
	bv = m.T0[bu].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = Fn46317(m, bv)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	T = bx
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4))) = T
	bz = *I(p.Add(a, u(l2)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 232, 4)))
	bB = m.T0[bA].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto L
	}
	bD = *I(p.Add(a, u(l2)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 220, 4)))
	cb = m.T0[bE].(func(*base.Module, i) j)(m, l2)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+88)) = cb
L:
	bG = *I(p.Add(a, u(l2)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 180, 4)))
	bI = m.T0[bH].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = Fn46315(m, bI)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+76)) = bK
	bM = *I(p.Add(a, u(l2)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 244, 4)))
	cc = m.T0[bN].(func(*base.Module, i) j)(m, l2)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+80)) = cc
	bP = *I(p.Add(a, u(l2)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 196, 4)))
	bR = m.T0[bQ].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = Fn46316(m, bR)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+72)) = bT
F:
	b1 = i(*B(p.Add(a, v(u(c))+28)))
	if b1 != 1 {
		goto M
	}
	V = 0
	*I(p.Add(a, v(u(c))+24)) = V
	*B(p.Add(a, v(u(c))+28)) = b(V)
	b2 = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, b2)
	a = m.M
M:
	b3 = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < b3 {
		goto N
	}
	b4 = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, b4)
	a = m.M
N:
	m.G0 = c + 48
	return base.B2i32(t == 0)
h:
	ae = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < af {
		goto O
	}
	ag = *I(p.Add(a, u(d)))
	Fn9058(m, ag)
	a = m.M
O:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(b5)
		m.ExcPending = 1
	}
b:
	return 0
d:
	w = Z
	goto e
f:
	x = ab
	goto g
i:
	y = ah
	goto j
l:
	A = ao
	goto m
n:
	C = aq
	goto o
p:
	E = at
	goto q
r:
	az = *I(p.Add(a, u(f)))
	aA = *I(p.Add(a, v(u(f))+4))
	Fn16351(m, c+32, az, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto s
c:
	bY = i(m.ExcTag)
	ce = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < bZ {
		goto P
	}
	b0 = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, b0)
	a = m.M
P:
	{
		m.ExcTag = u(bY)
		m.ExcVals[0] = v(ce)
		m.ExcPending = 1
	}
	goto b
t:
	F = aH
	goto u
v:
	G = aJ
	goto w
x:
	H = aM
	goto y
z:
	K = aO
	goto A
B:
	N = aR
	goto C
D:
	s = aV
	goto E
a:
	bV = i(m.ExcTag)
	cd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if bW != 1 {
		goto Q
	}
	U = 0
	*I(p.Add(a, v(u(c))+24)) = U
	*B(p.Add(a, v(u(c))+28)) = b(U)
	bX = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, bX)
	a = m.M
	*J(p.Add(a, v(u(c))+12)) = 0
Q:
	{
		m.ExcTag = u(bV)
		m.ExcVals[0] = v(cd)
		m.ExcPending = 1
	}
	goto c
}
func Fn37753(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, c, q, T, f, g, r, U, e, s, t, aL, V, aM, W, aN i
	var aO, aP, aQ, aR, X, aS, aT, Y, aU, C, E, F, Z, aV, G, K i
	var L, aa, ab, aW, aX, w, ac, k, N, ad, ae, af, aY, aZ, O, a0 i
	var a1, ag, ah, ai, a2, a3, aj, a4, ak, a5, a6, z, a7, al, a8, a9 i
	var ba, bb, n, bc, bd, be, bf, A, bg, bh, bi, am, l, P, an, ao i
	var ap, bj, bk, Q, bl, bm, aq, ar, bn, bo, as, bp, at, bq, br, au i
	var bs, av, bt, bu, bv, bw, x, bx, by, bz, aw, bA, bB, ax, bC, bD i
	var bE, bF, bG, bH, bI, bJ, y, bK, ay, bL, bM, az, bN, bO, R, bP i
	var bQ, bR, aA, bS, aB, bT, bU, bV, aC, bW, bX, aD, bY, bZ, S, b0 i
	var b1, b2, aE, b3, aF, b4, b5, b6, b7, b8, aG, b9, ca, aH, cb, cc i
	var aI, cd, ce, aJ, cf, o i
	var cg, ch, ci, cj, ck, cl, cm, cn d
	var co, cp j
	_, _ = bB, bG
	aK = m.G0
	c = aK - 304
	m.G0 = c
	q = 1
	T = 24
	f = l1 + T
	g = l2 + T
	cg = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	ch = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	if base.F64_lt(cg, ch) != 0 {
		r = q
		goto d
	}
	ci = *D(p.Add(a, u(f)))
	cj = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	if base.F64_gt(ci, cj) != 0 {
		r = q
		goto d
	}
	ck = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	cl = *D(p.Add(a, v(u(g))+8))
	if base.F64_lt(ck, cl) != 0 {
		r = q
		goto d
	}
	cm = *D(p.Add(a, v(u(f))+8))
	cn = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	if base.F64_gt(cm, cn) != 0 {
		r = q
		goto d
	}
	r = 0
d:
	if r != 0 {
		o = q
		goto c
	}
	U = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	s = *I(p.Add(a, v(u(l0))+24))
	t = *I(p.Add(a, v(u(l0))+20))
	aL = *I(p.Add(a, v(u(l0))+16))
	V = *I(p.Add(a, v(u(l0))+12))
	aM = *I(p.Add(a, v(u(l0))+8))
	W = *I(p.Add(a, v(u(l0))+4))
	aN = *I(p.Add(a, u(l0)))
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aO != U {
		goto h
	}
	aP = *I(p.Add(a, v(u(l1))+64))
	aQ = *I(p.Add(a, v(u(l1))+68))
	if u(aP+1) < u(aQ) {
		o = U
		goto c
	}
h:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aR != 1 {
		goto i
	}
	X = 1
	aS = *I(p.Add(a, v(u(l2))+64))
	aT = *I(p.Add(a, v(u(l2))+68))
	if u(aS+X) < u(aT) {
		o = X
		goto c
	}
i:
	Y = *I(p.Add(a, v(u(l1))+16))
	if -1 < Y {
		goto j
	}
	C = W + 4
k:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 4))) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, v(u(c))+296)) = F
	Z = *I(p.Add(a, v(u(l2))+16))
	if -1 < Z {
		goto l
	}
	G = V + 4
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	*I(p.Add(a, v(u(c))+292)) = K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	*I(p.Add(a, v(u(c))+288)) = L
	aa = *I(p.Add(a, u(l2)))
	ab = *I(p.Add(a, u(l1)))
	aW = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+284)) = aW
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+280)) = aX
	w = 0
	*I(p.Add(a, v(u(c))+276)) = w
	*I(p.Add(a, v(u(c))+272)) = w
	*I(p.Add(a, v(u(c))+268)) = w
	ac = c + 296
	k = c + 276
	N = c + 272
	ad = c + 268
	ae = c + 284
	af = c + 280
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	aZ = *I(p.Add(a, v(u(l1))+56))
	O = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = aY + (w-aZ)*O
	a0 = *I(p.Add(a, u(ac)))
	a1 = *I(p.Add(a, v(u(l1))+60))
	ag = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = a0 + (w-a1)*O + ag
	ah = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = ah + ag
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = ah
n:
	ai = *I(p.Add(a, u(k)))
	a2 = *I(p.Add(a, u(ad)))
	if ai == a2 {
		goto e
	}
	a3 = Fn29510(m, ab, ai+-24, l1+O, g, t)
	a = m.M
	if a3 == 0 {
		goto e
	}
	aj = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = aj + -24
	*I(p.Add(a, u(N))) = aj
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	ak = 1
	*I(p.Add(a, u(ae))) = a4 + ak
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = a5 + ak
	goto n
c:
	m.G0 = c + 304
	return o
j:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	C = aU + Y*24
	goto k
l:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 28, 4)))
	G = aV + Z*24
	goto m
o:
	z = 1
	*B(p.Add(a, v(u(c))+264)) = b(z)
	*I(p.Add(a, v(u(c))+260)) = E
	*I(p.Add(a, v(u(c))+256)) = F
	a7 = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+252)) = a7
	Fn30981(m, c+252, z)
	a = m.M
	al = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+276)) = al
	*I(p.Add(a, v(u(c))+272)) = al + -24
	Fn30981(m, c+252, 1)
	a = m.M
p:
	a8 = *I(p.Add(a, v(u(c))+272))
	a9 = *I(p.Add(a, v(u(c))+268))
	if a8 == a9 {
		o = z
		goto c
	}
	ba = *I(p.Add(a, v(u(c))+276))
	bb = Fn29510(m, 0-ab, ba+-24, f, g, t)
	a = m.M
	if bb != 0 {
		o = z
		goto c
	}
	n = 0
	*B(p.Add(a, v(u(c))+248)) = b(n)
	bc = 1
	*B(p.Add(a, v(u(c))+244)) = b(bc)
	*I(p.Add(a, v(u(c))+240)) = E
	*I(p.Add(a, v(u(c))+236)) = F
	bd = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+232)) = bd
	be = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+220)) = be
	*I(p.Add(a, v(u(c))+216)) = l1
	bf = *I(p.Add(a, v(u(c))+272))
	A = -24
	*I(p.Add(a, v(u(c))+228)) = bf + A
	bg = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+224)) = bg + A
	bh = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+212)) = bh
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+208)) = bi
	*I(p.Add(a, v(u(c))+204)) = n
	*I(p.Add(a, v(u(c))+200)) = n
	*I(p.Add(a, v(u(c))+196)) = n
	am = c + 288
	l = c + 204
	P = c + 200
	an = c + 196
	ao = c + 212
	ap = c + 208
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bk = *I(p.Add(a, v(u(l2))+56))
	Q = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bj + (n-bk)*Q
	bl = *I(p.Add(a, u(am)))
	bm = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = bl + (n-bm)*Q + A
	aq = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = aq + A
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = aq
q:
	ar = *I(p.Add(a, u(l)))
	bn = *I(p.Add(a, u(an)))
	if ar == bn {
		goto f
	}
	bo = Fn29510(m, aa, ar+-24, l2+Q, f, t)
	a = m.M
	if bo == 0 {
		goto f
	}
	as = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = as + -24
	*I(p.Add(a, u(P))) = as
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	at = 1
	*I(p.Add(a, u(ao))) = bp + at
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	*I(p.Add(a, u(ap))) = bq + at
	goto q
e:
	a6 = *I(p.Add(a, u(N)))
	*I(p.Add(a, u(k))) = a6
	goto o
r:
	o = 0
	goto c
s:
	au = 1
	*B(p.Add(a, v(u(c))+192)) = b(au)
	*I(p.Add(a, v(u(c))+188)) = K
	*I(p.Add(a, v(u(c))+184)) = L
	bs = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+180)) = bs
	Fn30981(m, c+180, au)
	a = m.M
	av = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+204)) = av
	*I(p.Add(a, v(u(c))+200)) = av + -24
	Fn30981(m, c+180, 1)
	a = m.M
t:
	bt = *I(p.Add(a, v(u(c))+200))
	bu = *I(p.Add(a, v(u(c))+196))
	if bt == bu {
		goto g
	}
	bv = *I(p.Add(a, v(u(c))+204))
	bw = Fn29510(m, 0-aa, bv+-24, g, f, t)
	a = m.M
	if bw != 0 {
		goto g
	}
	x = 0
	*B(p.Add(a, v(u(c))+176)) = b(x)
	*B(p.Add(a, v(u(c))+172)) = b(x)
	*I(p.Add(a, v(u(c))+168)) = K
	*I(p.Add(a, v(u(c))+164)) = L
	bx = *I(p.Add(a, v(u(c))+180))
	*I(p.Add(a, v(u(c))+160)) = bx
	by = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+148)) = by
	bz = *I(p.Add(a, v(u(c))+200))
	aw = -24
	*I(p.Add(a, v(u(c))+156)) = bz + aw
	bA = *I(p.Add(a, v(u(c))+204))
	*I(p.Add(a, v(u(c))+152)) = bA + aw
	*I(p.Add(a, v(u(c))+144)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(x)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(x)
	*I(p.Add(a, v(u(c))+16)) = x
	bB = Fn35543(m, c+32)
	a = m.M
	ax = -1
	*I(p.Add(a, v(u(c))+52)) = ax
	*I(p.Add(a, v(u(c))+36)) = aN
	*I(p.Add(a, v(u(c))+108)) = ax
	*I(p.Add(a, v(u(c))+92)) = aM
	bC = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+48)) = bC
	co = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = co
	bD = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+104)) = bD
	cp = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+96)) = cp
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	bF = *I(p.Add(a, u(s)))
	bG = Fn37211(m, c+216, c+144, c, aL, t, s)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto u
	}
	bI = *I(p.Add(a, u(s)))
	bJ = *I(p.Add(a, v(u(s))+4))
	y = bI + (bE - bF)
v:
	if y == bJ {
		goto w
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(y+32)), 0, 4)))
	switch bK + -1 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	default:
	}
a:
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(y+88)), 0, 4)))
	switch bV + -1 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	default:
	}
b:
	y = y + 144
	goto v
f:
	br = *I(p.Add(a, u(P)))
	*I(p.Add(a, u(l))) = br
	goto s
g:
	cc = *I(p.Add(a, v(u(c))+276))
	aI = -24
	*I(p.Add(a, v(u(c))+276)) = cc + aI
	cd = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = cd + aI
	ce = *I(p.Add(a, v(u(c))+284))
	aJ = 1
	*I(p.Add(a, v(u(c))+284)) = ce + aJ
	Fn30981(m, c+252, aJ)
	a = m.M
	cf = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+280)) = cf + 1
	goto p
u:
	return 0
w:
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b6)), 9, 1))))
	if b7 != 0 {
		goto r
	}
	b8 = *I(p.Add(a, v(u(c))+204))
	aG = -24
	*I(p.Add(a, v(u(c))+204)) = b8 + aG
	b9 = *I(p.Add(a, v(u(c))+200))
	*I(p.Add(a, v(u(c))+200)) = b9 + aG
	ca = *I(p.Add(a, v(u(c))+212))
	aH = 1
	*I(p.Add(a, v(u(c))+212)) = ca + aH
	Fn30981(m, c+180, aH)
	a = m.M
	cb = *I(p.Add(a, v(u(c))+208))
	*I(p.Add(a, v(u(c))+208)) = cb + 1
	goto t
z:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 1))))
	if 246 < u((bT+-58)&255) {
		goto a
	}
	bU = 49
	*B(p.Add(a, v(u(aB))+4)) = b(bU)
	goto a
A:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 1))))
	if 246 < u((bP+-58)&255) {
		aA = R
		goto F
	}
	bQ = 49
	*B(p.Add(a, v(u(R))+4)) = b(bQ)
	bR = *I(p.Add(a, u(e)))
	aA = bR
F:
	bS = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 9, 1))) = b(bS)
	goto a
y:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 1))))
	if 245 < u((bN+-58)&255) {
		goto a
	}
	bO = 48
	*B(p.Add(a, v(u(az))+4)) = b(bO)
	goto a
x:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 4, 1))))
	if 245 < u((bL+-58)&255) {
		goto a
	}
	bM = 48
	*B(p.Add(a, v(u(ay))+4)) = b(bM)
	goto a
D:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 1))))
	if 246 < u((b4+-58)&255) {
		goto b
	}
	b5 = 49
	*B(p.Add(a, v(u(aF))+4)) = b(b5)
	goto b
E:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 1))))
	if 246 < u((b0+-58)&255) {
		aE = S
		goto G
	}
	b1 = 49
	*B(p.Add(a, v(u(S))+4)) = b(b1)
	b2 = *I(p.Add(a, u(e)))
	aE = b2
G:
	b3 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 9, 1))) = b(b3)
	goto b
C:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 1))))
	if 245 < u((bY+-58)&255) {
		goto b
	}
	bZ = 48
	*B(p.Add(a, v(u(aD))+4)) = b(bZ)
	goto b
B:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 1))))
	if 245 < u((bW+-58)&255) {
		goto b
	}
	bX = 48
	*B(p.Add(a, v(u(aC))+4)) = b(bX)
	goto b
}
func Fn43736(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32 {
	a := m.M
	var aH, c, aI, d, aJ, e, aK, aL, s, ai, aM, t, aj, aN, w, ak i
	var n, al, x, am, y, aO, z, A, aP, C, D, aQ, aR, aS, aT, aU i
	var an, aV, aW, aX, aY, f, aZ, a0, E, ao, a1, F, ap, a2, G, aq i
	var o, ar, H, as, K, a3, L, N, a4, O, P, a5, a6, a7, a8, a9 i
	var g, ba, bb, Q, at, bc, R, au, bd, S, av, q, aw, T, ax, U i
	var be, V, W, bf, X, Y, bg, bh, bi, bj, bk, bl, bm, bn, ay, bo i
	var bp, bq, br, az, bs, bt, bu, bv, h, bw, bx, Z, aA, by, aa, aB i
	var bz, ab, aC, r, aD, ac, aE, ad, bA, ae, af, bB, ag, ah, bC, bD i
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, l, aF, bR i
	var bS, bT, aG i
	var bU, bV, bW, bX, bY j
	_, _, _, _, _, _, _, _, _, _, _, _ = aQ, aT, a5, a8, bg, bj, bl, bC, bF, bL, bN, bP
	aH = m.G0
	c = aH - 64
	m.G0 = c
	aI = *I(p.Add(a, base.MemoryEA(m, 0, 17708584, 4)))
	d = Fn43639(m, aI, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if d != 0 {
		goto i
	}
	e = Fn9626(m, c+48)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	s = 0
	ai = Fn64572(m, aL, 65536, s, s)
	a = m.M
	if ai == s {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = 1
j:
	aM = *I(p.Add(a, u(e)))
	t = 0
	aj = Fn64572(m, aM, 2, t, t)
	a = m.M
	if aj == t {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = 10856
k:
	aN = *I(p.Add(a, u(e)))
	w = 0
	ak = Fn64572(m, aN, 128, w, w)
	a = m.M
	if ak == w {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = 7026
l:
	n = 26
m:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[27]))), 0, 1))))
	if al == 47 {
		goto d
	}
	if al == 92 {
		goto d
	}
	x = -1
	am = n + x
	if am != x {
		n = am
		goto m
	}
	y = x
n:
	aO = *I(p.Add(a, u(e)))
	z = 0
	A = Fn64572(m, aO, 64, z, z)
	a = m.M
	if A == z {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 25 - y
	*I(p.Add(a, u(A))) = y + 513228
o:
	aP = *I(p.Add(a, u(e)))
	C = 0
	D = Fn64572(m, aP, 256, C, C)
	a = m.M
	if D == C {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 24
	*I(p.Add(a, u(D))) = 408719
p:
	aQ = Fn9627(m, e, 10856, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto q
	}
	bP = Fn9629(m, e)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	l = 0
c:
	if d == 0 {
		aG = l
		goto r
	}
	aF = l
s:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 8, 4)))
	m.T0[bS].(func(*base.Module, i))(m, d)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	aG = aF
r:
	m.G0 = c + 64
	return aG
t:
	bN = Fn9629(m, f)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	l = 0
	goto c
u:
	bL = Fn9629(m, h)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	l = 0
	goto c
v:
	aF = 1
	goto s
a:
	bH = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if d == 0 {
		goto w
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 8, 4)))
	m.T0[bJ].(func(*base.Module, i))(m, d)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
w:
	{
		m.ExcTag = u(bH)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
b:
	return 0
i:
	if v(l3) <= v(l2) {
		goto e
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 12, 4)))
	aX = m.T0[aW].(func(*base.Module, i, j) i)(m, an, l2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto x
	}
	f = Fn9626(m, c+48)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	E = 0
	ao = Fn64572(m, a0, 65536, E, E)
	a = m.M
	if ao == E {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = 1
y:
	a1 = *I(p.Add(a, u(f)))
	F = 0
	ap = Fn64572(m, a1, 2, F, F)
	a = m.M
	if ap == F {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = 10857
z:
	a2 = *I(p.Add(a, u(f)))
	G = 0
	aq = Fn64572(m, a2, 128, G, G)
	a = m.M
	if aq == G {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = 7033
A:
	o = 26
B:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[27]))), 0, 1))))
	if ar == 47 {
		goto f
	}
	if ar == 92 {
		goto f
	}
	H = -1
	as = o + H
	if as != H {
		o = as
		goto B
	}
	K = H
C:
	a3 = *I(p.Add(a, u(f)))
	L = 0
	N = Fn64572(m, a3, 64, L, L)
	a = m.M
	if N == L {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = 25 - K
	*I(p.Add(a, u(N))) = K + 513228
D:
	a4 = *I(p.Add(a, u(f)))
	O = 0
	P = Fn64572(m, a4, 256, O, O)
	a = m.M
	if P == O {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = 24
	*I(p.Add(a, u(P))) = 408719
E:
	a5 = Fn9627(m, f, 10857, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto F
	}
	goto t
d:
	y = n
	goto n
q:
	aS = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aT = Fn9629(m, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	goto a
e:
	if l4 == 0 {
		l = 1
		goto c
	}
	bn = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))) = b(bn)
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 16, 4)))
	bq = m.T0[bp].(func(*base.Module, i, j) i)(m, ay, 21)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		goto G
	}
	az = *I(p.Add(a, v(u(d))+20))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	bu = m.T0[bt].(func(*base.Module, i, i, j) i)(m, az, c+47, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		goto v
	}
G:
	h = Fn9626(m, c+48)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Z = 0
	aA = Fn64572(m, bx, 65536, Z, Z)
	a = m.M
	if aA == Z {
		goto H
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8))) = 1
H:
	by = *I(p.Add(a, u(h)))
	aa = 0
	aB = Fn64572(m, by, 2, aa, aa)
	a = m.M
	if aB == aa {
		goto I
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8))) = 10859
I:
	bz = *I(p.Add(a, u(h)))
	ab = 0
	aC = Fn64572(m, bz, 128, ab, ab)
	a = m.M
	if aC == ab {
		goto J
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8))) = 7044
J:
	r = 26
K:
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[27]))), 0, 1))))
	if aD == 47 {
		goto g
	}
	if aD == 92 {
		goto g
	}
	ac = -1
	aE = r + ac
	if aE != ac {
		r = aE
		goto K
	}
	ad = ac
L:
	bA = *I(p.Add(a, u(h)))
	ae = 0
	af = Fn64572(m, bA, 64, ae, ae)
	a = m.M
	if af == ae {
		goto M
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4))) = 25 - ad
	*I(p.Add(a, u(af))) = ad + 513228
M:
	bB = *I(p.Add(a, u(h)))
	ag = 0
	ah = Fn64572(m, bB, 256, ag, ag)
	a = m.M
	if ah == ag {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4))) = 24
	*I(p.Add(a, u(ah))) = 408719
N:
	bC = Fn9627(m, h, 10859, 0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto O
	}
	goto u
x:
	*J(p.Add(a, v(u(d))+8)) = l2
	g = Fn9626(m, c+48)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Q = 0
	at = Fn64572(m, bb, 65536, Q, Q)
	a = m.M
	if at == Q {
		goto P
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = 3
P:
	bc = *I(p.Add(a, u(g)))
	R = 0
	au = Fn64572(m, bc, 2, R, R)
	a = m.M
	if au == R {
		goto Q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = 10858
Q:
	bd = *I(p.Add(a, u(g)))
	S = 0
	av = Fn64572(m, bd, 128, S, S)
	a = m.M
	if av == S {
		goto R
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = 7037
R:
	q = 26
S:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[27]))), 0, 1))))
	if aw == 47 {
		goto h
	}
	if aw == 92 {
		goto h
	}
	T = -1
	ax = q + T
	if ax != T {
		q = ax
		goto S
	}
	U = T
T:
	be = *I(p.Add(a, u(g)))
	V = 0
	W = Fn64572(m, be, 64, V, V)
	a = m.M
	if W == V {
		goto U
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = 25 - U
	*I(p.Add(a, u(W))) = U + 513228
U:
	bf = *I(p.Add(a, u(g)))
	X = 0
	Y = Fn64572(m, bf, 256, X, X)
	a = m.M
	if Y == X {
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = 24
	*I(p.Add(a, u(Y))) = 408719
V:
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = l3
	*I(p.Add(a, u(c))) = l1
	bg = Fn9627(m, g, 10858, c)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto W
	}
	bl = Fn9629(m, g)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto e
f:
	K = o
	goto C
F:
	a7 = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a8 = Fn9629(m, f)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto a
h:
	U = q
	goto T
W:
	bi = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bj = Fn9629(m, g)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	{
		m.ExcTag = u(bi)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
	goto a
g:
	ad = r
	goto L
O:
	bE = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bF = Fn9629(m, h)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	{
		m.ExcTag = u(bE)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto a
}
func Fn45365(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, al, c, am, an, ao, ap, aq, K, L, n, N, ar, as, at, au i
	var av, O, g, aw, ax, P, Q, ay, az, aA, R, T, x, aB, V, aC i
	var aD, aE, aF, o, t, aG, aH, aI, aJ, W, k, aK, aL, X, Y, aM i
	var aN, aO, Z, aa, y, aP, ab, aQ, aR, aS, aT, aU, aV, aW, aX, l i
	var ac, aY, z, aZ, a0, A, ad, q, w, a1, a2, ae, af, r, C, D i
	var d, a3, ag, a4, E, ah, a5, ai, a6, a7, a8, a9, ba, e, bb, bc i
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs i
	var s, f, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG i
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW i
	var bX, bY, F, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb i
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl i
	var cm, cn, co, cp, aj, cq, cr, G, cs, ct, cu, cv, cw, cx j
	_, _, _ = bz, cg, cj
	ak = 0
	al = m.G0
	c = al - 3312
	m.G0 = c
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(am+an*1200)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3308, 4))) = 1
	*H(p.Add(a, v(u(c))+232)) = h(ak)
	*J(p.Add(a, v(u(c))+224)) = 4294967296
	ap = Fn45974(m, c+224, ao, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	if ap != 0 {
		goto l
	}
	K = c + 44
	L = c + 32
	n = c + 192
m:
	*I(p.Add(a, v(u(c))+192)) = 0
	base.MemoryFill(m, c+152, i(0), i(36))
	N = 1
	*B(p.Add(a, v(u(c))+216)) = b(N)
	*B(p.Add(a, v(u(c))+196)) = b(N)
	ar = *I(p.Add(a, v(u(l0))+12))
	as = *I(p.Add(a, v(u(l0))+72))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(ar+as*1200)), 100, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 48, 4)))
	*I(p.Add(a, v(u(c))+20)) = au
	*I(p.Add(a, v(u(c))+64)) = l0
	*I(p.Add(a, v(u(c))+68)) = c + 20
	cm = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+8)) = cm
	Fn45352(m, c+152, c+8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto g
	}
	O = 0
	*I(p.Add(a, v(u(c))+148)) = O
	*I(p.Add(a, v(u(c))+144)) = O
	g = c + 112
	aw = 11015792
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 1))))
	if ax != 1 {
		goto n
	}
	P = *I(p.Add(a, u(n)))
	Q = Fn28902(m, P+8, aw)
	a = m.M
	if Q != P+12 {
		goto o
	}
	ay = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 1))) = b(ay)
	*I(p.Add(a, u(g))) = 0
	x = c + 116
p:
	aB = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(aB)
	V = x
q:
	aC = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(aC)
r:
	o = *I(p.Add(a, v(u(c))+112))
	t = i(*B(p.Add(a, v(u(c))+136)))
	if t != 1 {
		goto h
	}
	if o != 0 {
		goto h
	}
	aG = Fn28892(m, c+112)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		s = 1
		f = 0
		goto a
	}
	if aG == 14 {
		goto i
	}
h:
	aI = Fn28892(m, c+112)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		s = t
		f = o
		goto a
	}
	if aI != 2 {
		goto i
	}
	if t != 0 {
		goto s
	}
	W = c + 112
t:
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	*U(p.Add(a, v(u(c))+148)) = u(cn)
i:
	k = c + 64
	aK = 11015800
	aL = i(*B(p.Add(a, v(u(n))+24)))
	if aL != 1 {
		goto u
	}
	X = *I(p.Add(a, u(n)))
	Y = Fn28902(m, X+8, aK)
	a = m.M
	if Y != X+12 {
		goto v
	}
	aM = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 1))) = b(aM)
	*I(p.Add(a, u(k))) = 0
	y = c + 68
w:
	aP = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(aP)
	ab = y
x:
	aQ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))) = b(aQ)
y:
	if t == 0 {
		goto d
	}
	aU = i(*B(p.Add(a, v(u(c))+116)))
	if aU&1 != 0 {
		goto d
	}
	if o == 0 {
		goto d
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 4, 4)))
	m.T0[aW].(func(*base.Module, i))(m, o)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
d:
	l = i(*B(p.Add(a, v(u(c))+88)))
	*B(p.Add(a, v(u(c))+136)) = b(l)
	if l != 0 {
		goto z
	}
	co = *J(p.Add(a, base.MemoryEA(m, v(u(c+78)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+126)), 0, 8))) = co
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = cp
	aj = *J(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+112)) = aj
	ac = base.I32_wrap_i64(aj)
	q = ac
	w = base.B2i32(ac == 0)
j:
	a1 = Fn28892(m, c+112)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		s = l
		f = q
		goto a
	}
	ae = l ^ 1
	if a1 != 2 {
		r = q
		C = w
		D = ae
		goto k
	}
	if l != 0 {
		goto A
	}
	af = c + 112
B:
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	*U(p.Add(a, v(u(c))+144)) = u(cq)
	r = q
	C = w
	D = ae
k:
	d = Fn45353(m, c+20, c+152, c+164, c+176, c+148, c+144)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		s = l
		f = r
		goto a
	}
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	G = 0
	*J(p.Add(a, u(d))) = G
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	*J(p.Add(a, u(L))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(c+76)), 0, 8))) = cs
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = ct
	*J(p.Add(a, u(K))) = G
	ag = d + 8
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = a4
	E = 0
	*I(p.Add(a, u(ag))) = E
	ah = c + 40
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	*I(p.Add(a, u(ah))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c+84)), 0, 4))) = a5
	ai = c + 52
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4))) = a6
	*I(p.Add(a, u(ai))) = E
	*J(p.Add(a, v(u(c))+64)) = cr
	a7 = *I(p.Add(a, v(u(c))+56))
	*I(p.Add(a, v(u(c))+100)) = a7
	a8 = *I(p.Add(a, v(u(c))+60))
	*I(p.Add(a, v(u(c))+104)) = a8
	Fn45354(m, l1, c+64)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto C
	}
	bB = i(*S(p.Add(a, v(u(c))+99)))
	if -1 < bB {
		goto D
	}
	bC = *I(p.Add(a, v(u(c))+88))
	bD = *I(p.Add(a, v(u(c))+96))
	Fn9018(m, bC, bD&2147483647)
	a = m.M
D:
	bE = i(*S(p.Add(a, v(u(c))+87)))
	if -1 < bE {
		goto E
	}
	bF = *I(p.Add(a, v(u(c))+76))
	bG = *I(p.Add(a, v(u(c))+84))
	Fn9018(m, bF, bG&2147483647)
	a = m.M
E:
	bH = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < bH {
		goto F
	}
	bI = *I(p.Add(a, v(u(c))+64))
	bJ = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, bI, bJ&2147483647)
	a = m.M
F:
	bK = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < bK {
		goto G
	}
	bL = *I(p.Add(a, v(u(c))+44))
	bM = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, bL, bM&2147483647)
	a = m.M
G:
	bN = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < bN {
		goto H
	}
	bO = *I(p.Add(a, v(u(c))+32))
	bP = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, bO, bP&2147483647)
	a = m.M
H:
	bQ = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < bQ {
		goto I
	}
	bR = *I(p.Add(a, u(d)))
	bS = *I(p.Add(a, v(u(c))+28))
	Fn9018(m, bR, bS&2147483647)
	a = m.M
I:
	bT = i(*B(p.Add(a, v(u(c))+116)))
	if (D|bT|C)&1 != 0 {
		goto J
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 4, 4)))
	m.T0[bV].(func(*base.Module, i))(m, r)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
J:
	bX = i(*B(p.Add(a, v(u(c))+216)))
	if bX != 1 {
		goto e
	}
	bY = i(*B(p.Add(a, v(u(c))+196)))
	if bY&1 != 0 {
		goto e
	}
	F = *I(p.Add(a, v(u(c))+192))
	if F == 0 {
		goto e
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 4, 4)))
	m.T0[b0].(func(*base.Module, i))(m, F)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
e:
	b2 = i(*S(p.Add(a, v(u(c))+187)))
	if -1 < b2 {
		goto K
	}
	b3 = *I(p.Add(a, v(u(c))+176))
	b4 = *I(p.Add(a, v(u(c))+184))
	Fn9018(m, b3, b4&2147483647)
	a = m.M
K:
	b5 = i(*S(p.Add(a, v(u(c))+175)))
	if -1 < b5 {
		goto L
	}
	b6 = *I(p.Add(a, v(u(c))+164))
	b7 = *I(p.Add(a, v(u(c))+172))
	Fn9018(m, b6, b7&2147483647)
	a = m.M
L:
	b8 = i(*S(p.Add(a, v(u(c))+163)))
	if -1 < b8 {
		goto M
	}
	b9 = *I(p.Add(a, v(u(c))+152))
	ca = *I(p.Add(a, v(u(c))+160))
	Fn9018(m, b9, ca&2147483647)
	a = m.M
M:
	cb = Fn45977(m, c+224)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto c
	}
	if cb == 0 {
		goto m
	}
l:
	cd = Fn45976(m, c+224)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto c
	}
	cj = Fn45976(m, c+224)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto N
	}
	m.G0 = c + 3312
	return cd
c:
	cf = i(m.ExcTag)
	cx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cg = Fn45976(m, c+224)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto O
	}
	{
		m.ExcTag = u(cf)
		m.ExcVals[0] = v(cx)
		m.ExcPending = 1
	}
b:
	return 0
g:
	by = i(m.ExcTag)
	cw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bz = Fn45312(m, c+152)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto c
	}
	{
		m.ExcTag = u(by)
		m.ExcVals[0] = v(cw)
		m.ExcPending = 1
	}
	goto c
n:
	aD = *I(p.Add(a, base.MemoryEA(m, 11015792, 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, 11015792, 4, 4)))
	Fn28800(m, g, n, aD, aE)
	a = m.M
	aF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 1))) = b(aF)
	goto r
o:
	az = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 1))) = b(az)
	aA = 0
	*B(p.Add(a, v(u(g))+4)) = b(aA)
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 28, 4)))
	*I(p.Add(a, u(g))) = R
	T = c + 116
	if R != 0 {
		V = T
		goto q
	}
	x = T
	goto p
a:
	bt = i(m.ExcTag)
	cv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if s == 0 {
		goto f
	}
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 1))))
	if bu&1 != 0 {
		goto f
	}
	if f == 0 {
		goto f
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 4, 4)))
	m.T0[bw].(func(*base.Module, i))(m, f)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
f:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(cv)
		m.ExcPending = 1
	}
	goto g
s:
	W = o + 8
	goto t
u:
	aR = *I(p.Add(a, base.MemoryEA(m, 11015800, 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, 11015800, 4, 4)))
	Fn28800(m, k, n, aR, aS)
	a = m.M
	aT = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 1))) = b(aT)
	goto y
v:
	aN = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 1))) = b(aN)
	aO = 0
	*B(p.Add(a, v(u(k))+4)) = b(aO)
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 28, 4)))
	*I(p.Add(a, u(k))) = Z
	aa = c + 68
	if Z != 0 {
		ab = aa
		goto x
	}
	y = aa
	goto w
z:
	aY = i(*B(p.Add(a, v(u(c))+68)))
	*B(p.Add(a, v(u(c))+116)) = b(aY)
	z = *I(p.Add(a, v(u(c))+64))
	*I(p.Add(a, v(u(c))+112)) = z
	if z != 0 {
		q = z
		w = 0
		goto j
	}
	aZ = Fn28892(m, c+112)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		s = 1
		f = 0
		goto a
	}
	A = 0
	ad = 1
	if aZ == 14 {
		r = A
		C = ad
		D = A
		goto k
	}
	q = A
	w = ad
	goto j
A:
	af = q + 8
	goto B
C:
	ba = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = c + 64
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 35, 1))))
	if -1 < bb {
		goto P
	}
	bc = *I(p.Add(a, v(u(e))+24))
	bd = *I(p.Add(a, v(u(e))+32))
	Fn9018(m, bc, bd&2147483647)
	a = m.M
P:
	be = i(*S(p.Add(a, v(u(e))+23)))
	if -1 < be {
		goto Q
	}
	bf = *I(p.Add(a, v(u(e))+12))
	bg = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, bf, bg&2147483647)
	a = m.M
Q:
	bh = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < bh {
		goto R
	}
	bi = *I(p.Add(a, u(e)))
	bj = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, bi, bj&2147483647)
	a = m.M
R:
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < bk {
		goto S
	}
	bl = *I(p.Add(a, v(u(d))+24))
	bm = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, bl, bm&2147483647)
	a = m.M
S:
	bn = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < bn {
		goto T
	}
	bo = *I(p.Add(a, v(u(d))+12))
	bp = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, bo, bp&2147483647)
	a = m.M
T:
	bq = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bq {
		goto U
	}
	br = *I(p.Add(a, u(d)))
	bs = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, br, bs&2147483647)
	a = m.M
U:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
	s = l
	f = r
	goto a
O:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn46789(m *base.Module, l0 int32) int32 {
	a := m.M
	var ay, c, o, s, az, aA, aB, e, aC, aD, t, ac, aE, w, ad, g i
	var ae, x, aF, aG, aH, af, l, aI, y, z, aJ, aK, A, ag, q, ah i
	var C, ai, D, aL, E, F, aM, G, H, aN, aO, aP, aQ, aR, aS, aj i
	var aT, aU, aV, K, ak, al, L, am, aW, aX, aY, aZ, a0, a1, a2, a3 i
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj i
	var bk, f, bl, bm, N, an, bn, O, ao, h, ap, P, bo, bp, bq, aq i
	var n, br, Q, R, bs, bt, S, ar, r, as, T, at, au, av, V, bu i
	var W, X, bv, aw, Y, bw, Z, bx, by, bz, bA, bB, bC, bD, bE, bF i
	var bG, bH, bI, bJ, bK, bL, bM, bN, d, bO, bP, bQ, bR, bS, bT, bU i
	var aa, bV, bW i
	var ax, ab, bX, bY, bZ, b0 j
	_, _, _, _, _, _, _, _, _ = aN, aQ, aT, bC, bF, bK, bM, bT, bV
	ay = m.G0
	c = ay - 80
	m.G0 = c
	if l0 != 0 {
		goto o
	}
	ab = 0
p:
	o = *I(p.Add(a, base.MemoryEA32(m, 0, 18385280, 18385284)))
	s = *I(p.Add(a, base.MemoryEA32(m, u(l0), 1028, 1032)))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 32, 36))) = s
	base.MemoryFill(m, c+36, i(0), i(40))
	az = *I(p.Add(a, base.MemoryEA32(m, u(s), 184, 188)))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 76, 80))) = az
	*I(p.Add(a, v(u(s))+184)) = c + 32
	aA = Fn46764(m, l0, 1, 80300)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	if aA == 0 {
		goto q
	}
	e = Fn9626(m, c+16)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	aD = *I(p.Add(a, base.MemoryEA32(m, u(e), 0, 4)))
	t = 0
	ac = Fn64572(m, aD, 65536, t, t)
	a = m.M
	if ac == t {
		goto r
	}
	*J(p.Add(a, base.MemoryEA32(m, u(ac), 0, 8))) = 1
r:
	aE = *I(p.Add(a, u(e)))
	w = 0
	ad = Fn64572(m, aE, 2, w, w)
	a = m.M
	if ad == w {
		goto s
	}
	*J(p.Add(a, base.MemoryEA32(m, u(ad), 0, 8))) = 10334
s:
	g = 54
t:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[28]))), 0, 1))))
	if ae == 47 {
		goto h
	}
	if ae == 92 {
		goto h
	}
	g = g + -1
	goto t
o:
	ax = *J(p.Add(a, base.MemoryEA32(m, u(l0), 1440, 1448)))
	*J(p.Add(a, v(u(l0))+1440)) = ax&-524545 | 524288
	ab = ax
	goto p
e:
	bV = Fn46843(m, c+32)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA32(m, u(l0), 1440, 1448))) = ab
	m.G0 = c + 80
	return aa
u:
	bT = Fn9629(m, e)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto d
	}
	aa = 1
	goto e
b:
	bO = 0
	bP = 1
	*B(p.Add(a, k[29])) = b(bP)
	bQ = *I(p.Add(a, v(u(l0))+v(k[30])))
	bR = *I(p.Add(a, base.MemoryEA32(m, u(bQ), 4, 8)))
	*I(p.Add(a, v(u(l0))+v(k[30]))) = bR
	bS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bO, i(14844664), 4)))))
	if bS != 19132 {
		aa = d
		goto e
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(14844664), 4))), u(K))
	aa = d
	goto e
v:
	bM = Fn9629(m, f)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto d
	}
	d = 0
	goto b
c:
	bJ = i(m.ExcTag)
	b0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bK = Fn46843(m, c+32)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto d
	}
	if l0 == 0 {
		goto w
	}
	*J(p.Add(a, base.MemoryEA32(m, u(l0), 1440, 1448))) = ab
w:
	{
		m.ExcTag = u(bJ)
		m.ExcVals[0] = v(b0)
		m.ExcPending = 1
	}
d:
	return 0
q:
	aS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(14844664), 4)))))
	if aS == 4207 {
		K = 0
		goto x
	}
	aj = 0
	aT = 14844664
	aU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aj, i(14844664), 4)))))
	aV = 19132
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aj, i(14844664), 4))), u(aV))
	K = aU
x:
	*I(p.Add(a, v(u(c))+8)) = 10212984
	ak = 0
	*I(p.Add(a, v(u(c))+12)) = ak
	al = *I(p.Add(a, base.MemoryEA32(m, u(l0), 6944, 6948)))
	if al == ak {
		goto y
	}
	*I(p.Add(a, v(u(c))+12)) = al
y:
	L = 0
	am = 1
	*I(p.Add(a, base.MemoryEA32(m, 0, 18385924, 18385928))) = am
	*B(p.Add(a, v(u(l0))+v(k[31]))) = b(L)
	*B(p.Add(a, v(u(l0))+1716)) = b(L)
	*B(p.Add(a, v(u(l0))+1768)) = b(am)
	*B(p.Add(a, k[29])) = b(L)
	*I(p.Add(a, v(u(l0))+v(k[30]))) = c + 8
	Fn46770(m, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn46771(m, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		d = 1
		goto b
	}
	aZ = Fn46772(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		d = 1
		goto b
	}
	a1 = Fn46776(m, l0, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		d = 1
		goto b
	}
	a3 = Fn46790(m, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		d = 1
		goto b
	}
	a5 = *I(p.Add(a, base.MemoryEA32(m, u(o), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA32(m, u(a5), 40, 44)))
	a7 = m.T0[a6].(func(*base.Module, i, i) i)(m, o, l0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = Fn46777(m, l0, 2, a7)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		d = 1
		goto b
	}
	bb = Fn51901(m, l0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		d = 1
		goto b
	}
	bd = Fn51934(m, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		d = 1
		goto b
	}
	bf = Fn46791(m, l0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		d = 1
		goto b
	}
	bh = Fn46780(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		d = 1
		goto b
	}
	bj = Fn46781(m, l0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 0 {
		d = 1
		goto b
	}
	*I(p.Add(a, k[32])) = 10
	f = Fn9626(m, c+16)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, base.MemoryEA32(m, u(f), 0, 4)))
	N = 0
	an = Fn64572(m, bm, 65536, N, N)
	a = m.M
	if an == N {
		goto z
	}
	*J(p.Add(a, base.MemoryEA32(m, u(an), 0, 8))) = 3
z:
	bn = *I(p.Add(a, u(f)))
	O = 0
	ao = Fn64572(m, bn, 2, O, O)
	a = m.M
	if ao == O {
		goto A
	}
	*J(p.Add(a, base.MemoryEA32(m, u(ao), 0, 8))) = 10006
A:
	h = 54
B:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[28]))), 0, 1))))
	if ap == 47 {
		goto i
	}
	if ap == 92 {
		goto i
	}
	h = h + -1
	goto B
h:
	x = 0
	if j(1)<<(uint(base.I64_extend_i32_u(g+-3))%64)&72569914916864 == 0 {
		l = x
		goto f
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[33]))), 0, 1))))
	if aF != 112 {
		l = x
		goto f
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[34]))), 0, 1))))
	if aG != 108 {
		l = x
		goto f
	}
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[35]))), 0, 1))))
	if aH == 95 {
		goto C
	}
	af = 0
D:
	l = af
f:
	if l == 0 {
		goto j
	}
	aI = *I(p.Add(a, u(e)))
	y = 0
	z = Fn64572(m, aI, 512, y, y)
	a = m.M
	if z == y {
		goto j
	}
	*I(p.Add(a, base.MemoryEA32(m, u(z), 0, 4))) = l
	aJ = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA32(m, u(z), 4, 8))) = aJ
j:
	aK = *I(p.Add(a, u(e)))
	A = 0
	ag = Fn64572(m, aK, 128, A, A)
	a = m.M
	if ag == A {
		goto E
	}
	*J(p.Add(a, base.MemoryEA32(m, u(ag), 0, 8))) = 921
E:
	q = 50
F:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[35]))), 0, 1))))
	if ah == 47 {
		goto k
	}
	if ah == 92 {
		goto k
	}
	C = -1
	ai = q + C
	if ai != C {
		q = ai
		goto F
	}
	D = C
G:
	aL = *I(p.Add(a, u(e)))
	E = 0
	F = Fn64572(m, aL, 64, E, E)
	a = m.M
	if F == E {
		goto H
	}
	*I(p.Add(a, base.MemoryEA32(m, u(F), 4, 8))) = 49 - D
	*I(p.Add(a, u(F))) = D + 508394
H:
	aM = *I(p.Add(a, u(e)))
	G = 0
	H = Fn64572(m, aM, 256, G, G)
	a = m.M
	if H == G {
		goto I
	}
	*I(p.Add(a, base.MemoryEA32(m, u(H), 4, 8))) = 18
	*I(p.Add(a, u(H))) = 22674
I:
	aN = Fn9627(m, e, 10334, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto J
	}
	goto u
C:
	af = 305676
	goto D
J:
	aP = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aQ = Fn9629(m, e)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto c
k:
	D = q
	goto G
a:
	bH = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(14844664), 4)))))
	if bI != 19132 {
		goto K
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(14844664), 4))), u(K))
K:
	{
		m.ExcTag = u(bH)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto c
i:
	P = 0
	if j(1)<<(uint(base.I64_extend_i32_u(h+-3))%64)&72569914916864 == 0 {
		n = P
		goto g
	}
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[33]))), 0, 1))))
	if bo != 112 {
		n = P
		goto g
	}
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[34]))), 0, 1))))
	if bp != 108 {
		n = P
		goto g
	}
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[35]))), 0, 1))))
	if bq == 95 {
		goto L
	}
	aq = 0
M:
	n = aq
g:
	if n == 0 {
		goto l
	}
	br = *I(p.Add(a, u(f)))
	Q = 0
	R = Fn64572(m, br, 512, Q, Q)
	a = m.M
	if R == Q {
		goto l
	}
	*I(p.Add(a, base.MemoryEA32(m, u(R), 0, 4))) = n
	bs = Fn9478(m, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA32(m, u(R), 4, 8))) = bs
l:
	bt = *I(p.Add(a, u(f)))
	S = 0
	ar = Fn64572(m, bt, 128, S, S)
	a = m.M
	if ar == S {
		goto N
	}
	*J(p.Add(a, base.MemoryEA32(m, u(ar), 0, 8))) = 975
N:
	r = 50
O:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[35]))), 0, 1))))
	if as == 47 {
		goto m
	}
	if as == 92 {
		goto m
	}
	T = -1
	at = r + T
	if at != T {
		r = at
		goto O
	}
	au = T
P:
	av = au + 508394
	V = 0
	bu = *I(p.Add(a, u(f)))
	W = Fn64572(m, bu, 64, V, V)
	a = m.M
	if W == V {
		goto Q
	}
	if av != 0 {
		goto R
	}
	X = 9359917
S:
	*I(p.Add(a, base.MemoryEA32(m, u(W), 0, 4))) = X
	bv = Fn9478(m, X)
	a = m.M
	*I(p.Add(a, base.MemoryEA32(m, u(W), 4, 8))) = bv
Q:
	aw = 22674
	Y = 0
	bw = *I(p.Add(a, u(f)))
	Z = Fn64572(m, bw, 256, Y, Y)
	a = m.M
	if Z == Y {
		goto T
	}
	*I(p.Add(a, base.MemoryEA32(m, u(Z), 0, 4))) = aw
	bx = Fn9478(m, aw)
	a = m.M
	*I(p.Add(a, base.MemoryEA32(m, u(Z), 4, 8))) = bx
T:
	by = *I(p.Add(a, u(o)))
	bz = *I(p.Add(a, base.MemoryEA32(m, u(by), 40, 44)))
	bA = m.T0[bz].(func(*base.Module, i, i) i)(m, o, l0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto n
	}
	*I(p.Add(a, u(c))) = bA
	bC = Fn9627(m, f, 10006, c)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto n
	}
	goto v
L:
	aq = 305676
	goto M
n:
	bE = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bF = Fn9629(m, f)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	{
		m.ExcTag = u(bE)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto a
m:
	au = r
	goto P
R:
	X = av
	goto S
}
func Fn48045(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, b, e, c, G, H, K, f, L, N, B, g, O, P, C, Q i
	var R, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, h i
	var ah, ai, D, l, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au i
	var av, aw, ax, ay, az, aA, n, aB, o, aC, aD, aE, aF, aG, aH, aI i
	var aJ, aK, aL, aM, aN, q, aO, r, aP, aQ, aR, aS, aT, aU, aV, aW i
	var aX, aY, aZ, a0, s, a1, a2, a3, a4, a5, a6, a7, t, a8, a9, ba i
	var bb, bc, bd, be, w, bf, bg, bh, bi, bj, bk, bl, x, bm, bn, bo i
	var bp, bq, br, bs, y, bt, E, bu, bv, bw, bx, by, bz, z, bA, bB i
	var bC, bD, bE, bF, bG, d, bH, bI, bJ, bK, bL, bM, bN, bO i
	var A, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 j
	var b4, b5 j
	_ = H
	F = m.G0
	b = F - 48
	m.G0 = b
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = A
	*I(p.Add(a, v(u(l0))+4)) = 11028624
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	*I(p.Add(a, v(u(l0))+20)) = l0 + 24
	*I(p.Add(a, v(u(l0))+32)) = l0 + 36
	e = l0 + 44
	base.MemoryFill(m, e, i(0), i(38))
	*I(p.Add(a, u(l0))) = 11029204
	c = l0 + 4
	Fn48046(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn12400(m, l0+8, 18388548)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = Fn11138(m, b+36, 895344)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if N != 0 {
		goto h
	}
	B = 9359917
i:
	g = Fn11138(m, b+12, B)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	Fn48047(m, b+24, 405052, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	C = 0
	Fn48023(m, c, C, f, b+24, C)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto j
	}
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < ab {
		goto k
	}
	ac = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, ac)
	a = m.M
k:
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ad {
		goto l
	}
	ae = *I(p.Add(a, u(g)))
	Fn9058(m, ae)
	a = m.M
l:
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < af {
		goto m
	}
	ag = *I(p.Add(a, u(f)))
	Fn9058(m, ag)
	a = m.M
m:
	h = Fn11138(m, b+36, 1011216)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, k[36]))
	if ai != 0 {
		goto n
	}
	D = 9359917
o:
	l = Fn11138(m, b+12, D)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	Fn48047(m, b+24, 405256, l)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto e
	}
	Fn48023(m, c, 1, h, b+24, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto p
	}
	av = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < av {
		goto q
	}
	aw = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, aw)
	a = m.M
q:
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < ax {
		goto r
	}
	ay = *I(p.Add(a, u(l)))
	Fn9058(m, ay)
	a = m.M
r:
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < az {
		goto s
	}
	aA = *I(p.Add(a, u(h)))
	Fn9058(m, aA)
	a = m.M
s:
	n = Fn11138(m, b+36, 928345)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	o = Fn11138(m, b+24, 405274)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto f
	}
	Fn48023(m, c, 2, n, o, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto t
	}
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aK {
		goto u
	}
	aL = *I(p.Add(a, u(o)))
	Fn9058(m, aL)
	a = m.M
u:
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aM {
		goto v
	}
	aN = *I(p.Add(a, u(n)))
	Fn9058(m, aN)
	a = m.M
v:
	q = Fn11138(m, b+36, 918631)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	r = Fn11138(m, b+24, 1031906)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto g
	}
	Fn48023(m, c, 3, q, r, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto w
	}
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aX {
		goto x
	}
	aY = *I(p.Add(a, u(r)))
	Fn9058(m, aY)
	a = m.M
x:
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aZ {
		goto y
	}
	a0 = *I(p.Add(a, u(q)))
	Fn9058(m, a0)
	a = m.M
y:
	s = Fn11138(m, b+36, 519275)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn25388(m, e, s)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto z
	}
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a6 {
		goto A
	}
	a7 = *I(p.Add(a, u(s)))
	Fn9058(m, a7)
	a = m.M
A:
	t = Fn11138(m, b+36, 458708)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn25388(m, e, t)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto B
	}
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bd {
		goto C
	}
	be = *I(p.Add(a, u(t)))
	Fn9058(m, be)
	a = m.M
C:
	w = Fn11138(m, b+36, 458956)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn25388(m, e, w)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto D
	}
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bk {
		goto E
	}
	bl = *I(p.Add(a, u(w)))
	Fn9058(m, bl)
	a = m.M
E:
	x = Fn11138(m, b+36, 455897)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn25388(m, e, x)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto F
	}
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < br {
		goto G
	}
	bs = *I(p.Add(a, u(x)))
	Fn9058(m, bs)
	a = m.M
G:
	y = Fn11138(m, b+36, 1433145)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	E = l0 + 56
	Fn25388(m, E, y)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto H
	}
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < by {
		goto I
	}
	bz = *I(p.Add(a, u(y)))
	Fn9058(m, bz)
	a = m.M
I:
	z = Fn11138(m, b+36, 1428477)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn25388(m, E, z)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto J
	}
	bN = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bN {
		goto K
	}
	bO = *I(p.Add(a, u(z)))
	Fn9058(m, bO)
	a = m.M
K:
	m.G0 = b + 48
	return l0
a:
	bF = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11029252
	bG = m.G0
	d = bG - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11028624
	bH = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < bH {
		goto L
	}
	bI = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, bI)
	a = m.M
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l0 + 56
	Fn23093(m, d+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + 44
	Fn23093(m, d+12)
	a = m.M
	bJ = *I(p.Add(a, v(u(c))+32))
	Fn46651(m, l0+32, bJ)
	a = m.M
	bK = *I(p.Add(a, v(u(c))+20))
	Fn46652(m, l0+20, bK)
	a = m.M
	*I(p.Add(a, u(c))) = 11028864
	bL = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < bL {
		goto M
	}
	bM = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, bM)
	a = m.M
M:
	m.G0 = d + 16
	{
		m.ExcTag = u(bF)
		m.ExcVals[0] = v(b5)
		m.ExcPending = 1
	}
	return 0
b:
	Y = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < Z {
		goto N
	}
	aa = *I(p.Add(a, u(f)))
	Fn9058(m, aa)
	a = m.M
N:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto a
h:
	B = 323968
	goto i
c:
	V = i(m.ExcTag)
	bQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < W {
		goto O
	}
	X = *I(p.Add(a, u(g)))
	Fn9058(m, X)
	a = m.M
O:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(bQ)
		m.ExcPending = 1
	}
	goto b
j:
	R = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < T {
		goto P
	}
	U = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, U)
	a = m.M
P:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
	goto c
d:
	as = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < at {
		goto Q
	}
	au = *I(p.Add(a, u(h)))
	Fn9058(m, au)
	a = m.M
Q:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	goto a
n:
	D = 323968
	goto o
e:
	ap = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aq {
		goto R
	}
	ar = *I(p.Add(a, u(l)))
	Fn9058(m, ar)
	a = m.M
R:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
	goto d
p:
	am = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < an {
		goto S
	}
	ao = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, ao)
	a = m.M
S:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
	goto e
f:
	aH = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aI {
		goto T
	}
	aJ = *I(p.Add(a, u(n)))
	Fn9058(m, aJ)
	a = m.M
T:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
	goto a
t:
	aE = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aF {
		goto U
	}
	aG = *I(p.Add(a, u(o)))
	Fn9058(m, aG)
	a = m.M
U:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto f
g:
	aU = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aV {
		goto V
	}
	aW = *I(p.Add(a, u(q)))
	Fn9058(m, aW)
	a = m.M
V:
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto a
w:
	aR = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aS {
		goto W
	}
	aT = *I(p.Add(a, u(r)))
	Fn9058(m, aT)
	a = m.M
W:
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto g
z:
	a3 = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a4 {
		goto X
	}
	a5 = *I(p.Add(a, u(s)))
	Fn9058(m, a5)
	a = m.M
X:
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto a
B:
	ba = i(m.ExcTag)
	b0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bb {
		goto Y
	}
	bc = *I(p.Add(a, u(t)))
	Fn9058(m, bc)
	a = m.M
Y:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(b0)
		m.ExcPending = 1
	}
	goto a
D:
	bh = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bi {
		goto Z
	}
	bj = *I(p.Add(a, u(w)))
	Fn9058(m, bj)
	a = m.M
Z:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	goto a
F:
	bo = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bp {
		goto aa
	}
	bq = *I(p.Add(a, u(x)))
	Fn9058(m, bq)
	a = m.M
aa:
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto a
H:
	bv = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bw {
		goto ab
	}
	bx = *I(p.Add(a, u(y)))
	Fn9058(m, bx)
	a = m.M
ab:
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto a
J:
	bC = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bD = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bD {
		goto ac
	}
	bE = *I(p.Add(a, u(z)))
	Fn9058(m, bE)
	a = m.M
ac:
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto a
}
func Fn48134(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, b, B, c, F, G, H, e, K, f, L, D, N, O, P, Q i
	var R, T, U, V, W, X, Y, g, Z, h, aa, ab, ac, ad, ae, af i
	var ag, ah, ai, aj, ak, al, k, am, l, an, ao, ap, aq, ar, as, at i
	var au, av, aw, ax, ay, n, az, o, aA, aB, aC, aD, aE, aF, aG, aH i
	var aI, aJ, aK, aL, q, aM, r, aN, aO, aP, aQ, aR, aS, aT, aU, aV i
	var aW, aX, aY, s, aZ, a0, a1, a2, a3, a4, a5, t, a6, a7, a8, a9 i
	var ba, bb, bc, w, bd, A, be, bf, bg, bh, bi, bj, x, bk, bl, bm i
	var bn, bo, bp, bq, y, br, bs, bt, bu, bv, bw, bx, z, by, bz, bA i
	var bB, bC, bD, bE, d, bF, bG, bH, bI, bJ, bK, bL, bM i
	var C, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 j
	var b2, b3 j
	_ = G
	E = m.G0
	b = E - 32
	m.G0 = b
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = C
	*I(p.Add(a, v(u(l0))+4)) = 11028624
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	*I(p.Add(a, v(u(l0))+20)) = l0 + 24
	*I(p.Add(a, v(u(l0))+32)) = l0 + 36
	B = l0 + 44
	base.MemoryFill(m, B, i(0), i(38))
	*I(p.Add(a, u(l0))) = 11031092
	c = l0 + 4
	Fn48135(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn12400(m, l0+8, 18388836)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = Fn11138(m, b+20, 953040)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = Fn11138(m, b+8, 1472925)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	D = 0
	Fn48023(m, c, D, e, f, D)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto g
	}
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < V {
		goto h
	}
	W = *I(p.Add(a, u(f)))
	Fn9058(m, W)
	a = m.M
h:
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < X {
		goto i
	}
	Y = *I(p.Add(a, u(e)))
	Fn9058(m, Y)
	a = m.M
i:
	g = Fn11138(m, b+20, 931491)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = Fn11138(m, b+8, 405061)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	Fn48023(m, c, 1, g, h, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto j
	}
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ai {
		goto k
	}
	aj = *I(p.Add(a, u(h)))
	Fn9058(m, aj)
	a = m.M
k:
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ak {
		goto l
	}
	al = *I(p.Add(a, u(g)))
	Fn9058(m, al)
	a = m.M
l:
	k = Fn11138(m, b+20, 889057)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	l = Fn11138(m, b+8, 404465)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	Fn48023(m, c, 2, k, l, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto m
	}
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < av {
		goto n
	}
	aw = *I(p.Add(a, u(l)))
	Fn9058(m, aw)
	a = m.M
n:
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ax {
		goto o
	}
	ay = *I(p.Add(a, u(k)))
	Fn9058(m, ay)
	a = m.M
o:
	n = Fn11138(m, b+20, 903514)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	o = Fn11138(m, b+8, 1472154)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto e
	}
	Fn48023(m, c, 3, n, o, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto p
	}
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aI {
		goto q
	}
	aJ = *I(p.Add(a, u(o)))
	Fn9058(m, aJ)
	a = m.M
q:
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aK {
		goto r
	}
	aL = *I(p.Add(a, u(n)))
	Fn9058(m, aL)
	a = m.M
r:
	q = Fn11138(m, b+20, 924244)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	r = Fn11138(m, b+8, 1463684)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto f
	}
	Fn48023(m, c, 4, q, r, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto s
	}
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aV {
		goto t
	}
	aW = *I(p.Add(a, u(r)))
	Fn9058(m, aW)
	a = m.M
t:
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aX {
		goto u
	}
	aY = *I(p.Add(a, u(q)))
	Fn9058(m, aY)
	a = m.M
u:
	s = Fn11138(m, b+20, 150949)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn25388(m, B, s)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto v
	}
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a4 {
		goto w
	}
	a5 = *I(p.Add(a, u(s)))
	Fn9058(m, a5)
	a = m.M
w:
	t = Fn11138(m, b+20, 456649)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn25388(m, B, t)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto x
	}
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < bb {
		goto y
	}
	bc = *I(p.Add(a, u(t)))
	Fn9058(m, bc)
	a = m.M
y:
	w = Fn11138(m, b+20, 870865)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	A = l0 + 56
	Fn25388(m, A, w)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto z
	}
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bi {
		goto A
	}
	bj = *I(p.Add(a, u(w)))
	Fn9058(m, bj)
	a = m.M
A:
	x = Fn11138(m, b+20, 1493744)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn25388(m, A, x)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto B
	}
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bp {
		goto C
	}
	bq = *I(p.Add(a, u(x)))
	Fn9058(m, bq)
	a = m.M
C:
	y = Fn11138(m, b+20, 1492322)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn25388(m, A, y)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto D
	}
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bw {
		goto E
	}
	bx = *I(p.Add(a, u(y)))
	Fn9058(m, bx)
	a = m.M
E:
	z = Fn11138(m, b+20, 1477001)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn25388(m, A, z)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto F
	}
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bL {
		goto G
	}
	bM = *I(p.Add(a, u(z)))
	Fn9058(m, bM)
	a = m.M
G:
	m.G0 = b + 32
	return l0
a:
	bD = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11031140
	bE = m.G0
	d = bE - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11028624
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < bF {
		goto H
	}
	bG = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, bG)
	a = m.M
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l0 + 56
	Fn23093(m, d+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + 44
	Fn23093(m, d+12)
	a = m.M
	bH = *I(p.Add(a, v(u(c))+32))
	Fn46651(m, l0+32, bH)
	a = m.M
	bI = *I(p.Add(a, v(u(c))+20))
	Fn46652(m, l0+20, bI)
	a = m.M
	*I(p.Add(a, u(c))) = 11028864
	bJ = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < bJ {
		goto I
	}
	bK = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, bK)
	a = m.M
I:
	m.G0 = d + 16
	{
		m.ExcTag = u(bD)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	return 0
b:
	R = i(m.ExcTag)
	bO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < T {
		goto J
	}
	U = *I(p.Add(a, u(e)))
	Fn9058(m, U)
	a = m.M
J:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(bO)
		m.ExcPending = 1
	}
	goto a
g:
	O = i(m.ExcTag)
	bN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < P {
		goto K
	}
	Q = *I(p.Add(a, u(f)))
	Fn9058(m, Q)
	a = m.M
K:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(bN)
		m.ExcPending = 1
	}
	goto b
c:
	af = i(m.ExcTag)
	bQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ag {
		goto L
	}
	ah = *I(p.Add(a, u(g)))
	Fn9058(m, ah)
	a = m.M
L:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(bQ)
		m.ExcPending = 1
	}
	goto a
j:
	ac = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ad {
		goto M
	}
	ae = *I(p.Add(a, u(h)))
	Fn9058(m, ae)
	a = m.M
M:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
	goto c
d:
	as = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < at {
		goto N
	}
	au = *I(p.Add(a, u(k)))
	Fn9058(m, au)
	a = m.M
N:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
	goto a
m:
	ap = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aq {
		goto O
	}
	ar = *I(p.Add(a, u(l)))
	Fn9058(m, ar)
	a = m.M
O:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto d
e:
	aF = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aG {
		goto P
	}
	aH = *I(p.Add(a, u(n)))
	Fn9058(m, aH)
	a = m.M
P:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	goto a
p:
	aC = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aD {
		goto Q
	}
	aE = *I(p.Add(a, u(o)))
	Fn9058(m, aE)
	a = m.M
Q:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
	goto e
f:
	aS = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aT {
		goto R
	}
	aU = *I(p.Add(a, u(q)))
	Fn9058(m, aU)
	a = m.M
R:
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
	goto a
s:
	aP = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aQ {
		goto S
	}
	aR = *I(p.Add(a, u(r)))
	Fn9058(m, aR)
	a = m.M
S:
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto f
v:
	a1 = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	if -1 < a2 {
		goto T
	}
	a3 = *I(p.Add(a, u(s)))
	Fn9058(m, a3)
	a = m.M
T:
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto a
x:
	a8 = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if -1 < a9 {
		goto U
	}
	ba = *I(p.Add(a, u(t)))
	Fn9058(m, ba)
	a = m.M
U:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto a
z:
	bf = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if -1 < bg {
		goto V
	}
	bh = *I(p.Add(a, u(w)))
	Fn9058(m, bh)
	a = m.M
V:
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto a
B:
	bm = i(m.ExcTag)
	b0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if -1 < bn {
		goto W
	}
	bo = *I(p.Add(a, u(x)))
	Fn9058(m, bo)
	a = m.M
W:
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(b0)
		m.ExcPending = 1
	}
	goto a
D:
	bt = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if -1 < bu {
		goto X
	}
	bv = *I(p.Add(a, u(y)))
	Fn9058(m, bv)
	a = m.M
X:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	goto a
F:
	bA = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if -1 < bB {
		goto Y
	}
	bC = *I(p.Add(a, u(z)))
	Fn9058(m, bC)
	a = m.M
Y:
	{
		m.ExcTag = u(bA)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto a
}
func Fn52891(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, dh, bf, di, bg, dj, X, bh, dk, Y, dl, bi, dm, dn, bj, bk i
	var bl, do, c, A, o, C, n, dp, dq, bm, dr, ds, t, N, dt, du i
	var dv, dw, bn, bo, dx, dy, dz, dA, bp, dB, bq, dC, Z, dD, br, aa i
	var bs, dE, dF, ab, e, h, O, g, dG, D, bt, dH, dI, dJ, bu, dK i
	var dL, bv, bw, dM, ac, ad, bx, dN, ae, by, af, dO, dP, bz, dQ, dR i
	var bA, bB, dS, ag, ah, bC, dT, ai, dU, dV, bD, dW, dX, bE, bF, dY i
	var aj, ak, bG, dZ, al, bH, bI, bJ, am, bK, an, ao, w, d0, bL, d1 i
	var d2, ap, d3, d4, bM, bN, d5, aq, ar, bO, d6, as, d7, d8, bP, bQ i
	var bR, d9, ea, bS, eb, ec, ed, ee, bT, at, au, bU, bV, ef, bW, eg i
	var eh, bX, av, ei, bY, q, bZ, aw, P, ej, ax, ek, Q, b0, el, b1 i
	var em, ay, en, b2, eo, E, ep, b3, eq, b4, b5, er, az, aA, b6, aB i
	var k, d, aC, F, es, R, b7, b8, et, eu, b9, ev, ew, ca, cb, ex i
	var aD, aE, cc, ey, aF, cd, S, ez, eA, ce, eB, eC, cf, cg, eD, aG i
	var aH, ch, eE, aI, aJ, eF, eG, ci, eH, eI, cj, ck, eJ, aK, aL, cl i
	var eK, aM, cm, cn, co, aN, aO, cp, aP, x, eL, cq, eM, eN, aQ, eO i
	var eP, cr, cs, eQ, aR, aS, ct, eR, aT, eS, eT, cu, cv, cw, eU, eV i
	var cx, eW, eX, eY, eZ, cy, aU, aV, cz, cA, e0, cB, e1, e2, cC, aW i
	var e3, cD, r, e4, cE, e5, e6, e7, G, cF, e8, cG, e9, cH, aX, f i
	var l, aY, H, fa, J, fb, cI, y, cJ, fc, cK, K, fd, fe, cL, ff i
	var fg, cM, cN, fh, aZ, a0, cO, fi, a1, fj, fk, cP, fl, fm, cQ, cR i
	var fn, a2, a3, cS, fo, a4, cT, fp, fq, cU, fr, fs, cV, cW, ft, a5 i
	var a6, cX, fu, a7, cY, a8, cZ, fv, fw, c0, c1, c2, fx, fy, c3, fz i
	var fA, fB, fC, c4, a9, ba, c5, c6, fD, c7, fE, fF, c8, bb, fG, c9 i
	var s, T, U, V, L, fH, fI, z, fJ, da, fK, db, fL, bc, fM, dc i
	var fN, bd, dd, be, de, fO, df, W, fP, dg, fQ i
	_ = dq
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	if l1 != 0 {
		goto L
	}
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 116, 4)))
	if dh != 3 {
		goto M
	}
L:
	bf = 0
	di = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(di)), 100, 4)))
	c = bg
	A = bf
	o = 1
	C = bf
	n = bg
l:
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	dq = base.B2i32(c == n)
	if c == n {
		goto N
	}
	bm = 0
O:
	*I(p.Add(a, v(u(j))+16)) = dp&-134217729 | bm
	dr = *I(p.Add(a, v(u(l0))+8))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(dr)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ds)), 364, 4)))
	N = *I(p.Add(a, v(u(l0))+504))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	if dt != 0 {
		goto P
	}
	du = Fn9055(m, t*72)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto d
	}
	*I(p.Add(a, v(u(N))+20)) = du
P:
	dw = *I(p.Add(a, v(u(N))+16))
	if o != 0 {
		goto Q
	}
	bn = 32
R:
	*I(p.Add(a, v(u(N))+16)) = dw&-97 | bn
	bo = *I(p.Add(a, v(u(l0))+504))
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 16, 4)))
	dy = *I(p.Add(a, v(u(l0))+8))
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(dy)), 0, 4)))
	dA = *I(p.Add(a, base.MemoryEA(m, v(u(dz)), 356, 4)))
	*I(p.Add(a, v(u(bo))+16)) = dx&-134086657 | dA<<17&134086656
	bp = *I(p.Add(a, v(u(l0))+504))
	dB = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 16, 4)))
	*I(p.Add(a, v(u(bp))+16)) = dB & -268435457
	bq = *I(p.Add(a, v(u(l0))+504))
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 16, 4)))
	*I(p.Add(a, v(u(bq))+16)) = dC & -536870913
	Z = *I(p.Add(a, v(u(l0))+504))
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 4)))
	*I(p.Add(a, v(u(Z))+16)) = dD & -130945
	br = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 128, 4))) = br
	aa = *I(p.Add(a, v(u(l0))+504))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 232, 4))) = br
	bs = *I(p.Add(a, v(u(l0))+276))
	if bs == 64 {
		goto m
	}
	dE = *I(p.Add(a, v(u(l0))+304))
	if bs != dE {
		goto m
	}
	if t == 0 {
		cG = aa
		goto S
	}
	dF = *I(p.Add(a, v(u(l0))+8))
	ab = 0
	e = ab
	h = dF
	O = ab
	g = ab
T:
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(dG+O)), 0, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 132, 4)))
	if bt == 0 {
		goto U
	}
	dH = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 136, 1))))
	if dH != 0 {
		goto V
	}
	dI = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if dI&64 == 0 {
		goto W
	}
	ae = 1
n:
	bH = ae
X:
	bI = i(*B(p.Add(a, v(u(D))+136)))
	if bI != 0 {
		goto Y
	}
	bJ = e
Z:
	am = bH
	bK = bI ^ 1
	an = bJ
aa:
	ao = *I(p.Add(a, v(u(l0))+504))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4)))
	if c == w {
		goto ab
	}
	d0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 1))))
	if d0&64 == 0 {
		goto ac
	}
	as = 1
o:
	if as != 0 {
		goto p
	}
	E = h
q:
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 48, 4)))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(ep+O)), 0, 4)))
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 132, 4)))
	if eq == 0 {
		az = e
		aA = E
		goto r
	}
	b4 = b3
	b5 = E
ad:
	er = i(*B(p.Add(a, base.MemoryEA(m, v(u(b4)), 136, 1))))
	az = e + (er ^ 1)
	aA = b5
r:
	b6 = g + 1
	if t != b6 {
		e = az
		h = aA
		O = O + 4
		g = b6
		goto T
	}
	aB = 0
	k = aB
	d = aB
	aC = aB
ae:
	F = *I(p.Add(a, v(u(l0))+8))
	es = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 48, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(es+aC)), 0, 4)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 132, 4)))
	if b7 == 0 {
		goto af
	}
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 136, 1))))
	if b8 != 0 {
		goto ag
	}
	et = i(*B(p.Add(a, v(u(c))+32)))
	if et&64 == 0 {
		goto ah
	}
	aF = 1
s:
	cm = aF
	cn = d
ai:
	co = k - d
	aN = cm
	aO = cn
	cp = b8 ^ 1
aj:
	aP = *I(p.Add(a, v(u(l0))+504))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 4)))
	if c == x {
		goto ak
	}
	eL = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 1))))
	if eL&64 == 0 {
		goto al
	}
	aT = 1
t:
	if aT == 0 {
		goto u
	}
	G = d
e:
	cF = k + 1
	if t != cF {
		k = cF
		d = G
		aC = aC + 4
		goto ae
	}
	e8 = *I(p.Add(a, v(u(l0))+504))
	cG = e8
S:
	e9 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(cG)), 228, 1))) = b(e9)
v:
	if c == n {
		goto g
	}
	be = *I(p.Add(a, v(u(l0))+504))
	de = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 16, 4)))
	if de&134217728 == 0 {
		goto g
	}
	if de&130944 == 0 {
		goto g
	}
	fO = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 20, 4)))
	df = 0
	W = fO + 4
am:
	fP = *I(p.Add(a, base.MemoryEA(m, v(u(W+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = fP
	dg = df + 1
	fQ = *I(p.Add(a, v(u(be))+16))
	if u(dg) < u(i(u(fQ)>>7)&1023) {
		df = dg
		W = W + 72
		goto am
	}
g:
	return
M:
	dj = *I(p.Add(a, v(u(j))+48))
	switch dj + -1 {
	case 0:
		bi = 1
		goto an
	case 1:
		goto ao
	default:
	}
	bi = 0
an:
	dm = *I(p.Add(a, v(u(j))+4))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(dm)), 100, 4)))
	bj = bi
	bk = 0
	bl = dn
ap:
	do = *I(p.Add(a, v(u(j))+8))
	c = do
	A = bk
	o = 0
	C = bj
	n = bl
	goto l
ao:
	X = 0
	bh = 1
	dk = *I(p.Add(a, v(u(j))+4))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(dk)), 100, 4)))
	dl = i(*B(p.Add(a, v(u(j))+16)))
	if dl&8 != 0 {
		bj = X
		bk = bh
		bl = Y
		goto ap
	}
	c = Y
	A = X
	o = bh
	C = X
	n = Y
	goto l
N:
	bm = 134217728
	goto O
d:
	return
Q:
	bn = 0
	goto R
m:
	cH = 0
	*B(p.Add(a, v(u(aa))+228)) = b(cH)
	if t == cH {
		goto v
	}
	aX = 0
	f = aX
	l = aX
	aY = aX
aq:
	H = *I(p.Add(a, v(u(l0))+8))
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 48, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(fa+aY)), 0, 4)))
	fb = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 132, 4)))
	if fb == 0 {
		goto ar
	}
	cI = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 136, 1))))
	if o == 0 {
		goto as
	}
	y = *I(p.Add(a, v(u(l0))+504))
	if cI&1 != 0 {
		cK = y
		goto w
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	if cJ&8 != 0 {
		goto at
	}
	T = J
	U = 1
	V = y
h:
	L = Fn52893(m, V, n, c, H, T, l-f, f)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto d
	}
	fI = *I(p.Add(a, v(u(l0))+504))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(fI)), 8, 4)))
	if z == 0 {
		goto f
	}
	fJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 1))))
	if U^1|i(u(fJ&64)>>6) != 0 {
		goto f
	}
	if L == 0 {
		goto f
	}
	if z == 0 {
		goto f
	}
	da = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 64, 4)))
	if z != c {
		goto au
	}
	fK = *I(p.Add(a, v(u(L))+4))
	bc = fK
av:
	if bc != -1 {
		dc = bc
		goto aw
	}
	fM = Fn54283(m, z, f, 1, base.B2i32(da != 0))
	a = m.M
	dc = fM
aw:
	*I(p.Add(a, v(u(L))+12)) = dc
f:
	fN = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 64, 4)))
	bd = base.B2i32(fN != 0)
x:
	dd = l + 1
	if t != dd {
		f = f + bd
		l = dd
		aY = aY + 4
		goto aq
	}
	goto v
V:
	dU = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if dU&64 == 0 {
		goto ax
	}
	al = 1
y:
	bH = al
	goto X
U:
	by = 0
	af = g - e
	dO = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if dO&64 == by {
		goto ay
	}
	ai = 1
z:
	am = ai
	bK = by
	an = af
	goto aa
W:
	dJ = *I(p.Add(a, v(u(c))+20))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(dJ)), 68, 4)))
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	dL = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if dL&4 != 0 {
		goto az
	}
	bv = 10
aA:
	bw = i(u(dK)>>(uint(bv)%32)) & 1023
	if bw == 0 {
		ae = 0
		goto n
	}
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	ac = dM
	ad = bw + -1
aB:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	dN = base.B2i32(bu+e*40 == bx)
	if bu+e*40 == bx {
		goto aC
	}
	if ad != 0 {
		ac = ac + 12
		ad = ad + -1
		goto aB
	}
aC:
	ae = dN
	goto n
az:
	bv = 20
	goto aA
ay:
	dP = *I(p.Add(a, v(u(c))+20))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(dP)), 64, 4)))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	dR = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if dR&4 != 0 {
		goto aD
	}
	bA = 10
aE:
	bB = i(u(dQ)>>(uint(bA)%32)) & 1023
	if bB == 0 {
		ai = 0
		goto z
	}
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	ag = dS
	ah = bB + -1
aF:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	dT = base.B2i32(bz+af*24 == bC)
	if bz+af*24 == bC {
		goto aG
	}
	if ah != 0 {
		ag = ag + 12
		ah = ah + -1
		goto aF
	}
aG:
	ai = dT
	goto z
aD:
	bA = 20
	goto aE
ax:
	dV = *I(p.Add(a, v(u(c))+20))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(dV)), 64, 4)))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	dX = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if dX&4 != 0 {
		goto aH
	}
	bE = 10
aI:
	bF = i(u(dW)>>(uint(bE)%32)) & 1023
	if bF == 0 {
		al = 0
		goto y
	}
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	aj = dY
	ak = bF + -1
aJ:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	dZ = base.B2i32(bD+(g-e)*24 == bG)
	if bD+(g-e)*24 == bG {
		goto aK
	}
	if ak != 0 {
		aj = aj + 12
		ak = ak + -1
		goto aJ
	}
aK:
	al = dZ
	goto y
aH:
	bE = 20
	goto aI
Y:
	bJ = g - e
	goto Z
p:
	if o == 0 {
		goto aL
	}
	bZ = D
aM:
	aw = g - e
	P = Fn52893(m, ao, n, c, h, bZ, aw, 0)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto d
	}
	ax = *I(p.Add(a, v(u(l0))+504))
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 232, 4)))
	*I(p.Add(a, v(u(ax))+232)) = ek + 1
	Q = *I(p.Add(a, v(u(ax))+8))
	if P == 0 {
		goto A
	}
	if Q == 0 {
		goto A
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 64, 4)))
	if Q != c {
		goto aN
	}
	el = *I(p.Add(a, v(u(P))+4))
	ay = el
aO:
	if ay != -1 {
		b2 = ay
		goto aP
	}
	en = Fn54283(m, Q, aw, 1, base.B2i32(b0 != 0))
	a = m.M
	b2 = en
aP:
	*I(p.Add(a, v(u(P))+12)) = b2
A:
	eo = *I(p.Add(a, v(u(l0))+8))
	E = eo
	goto q
ab:
	if am == 0 {
		E = h
		goto q
	}
	goto p
ac:
	bL = *I(p.Add(a, v(u(w))+20))
	if bK == 0 {
		goto aQ
	}
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 68, 4)))
	ap = d1 + an*40
aR:
	d3 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	d4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 47, 1))))
	if d4&4 != 0 {
		goto aS
	}
	bM = 10
aT:
	bN = i(u(d3)>>(uint(bM)%32)) & 1023
	if bN != 0 {
		goto aU
	}
	as = 0
	goto o
aQ:
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 64, 4)))
	ap = d2 + an*24
	goto aR
aU:
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 60, 4)))
	aq = d5
	ar = bN + -1
aV:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	d6 = base.B2i32(ap == bO)
	if ap == bO {
		goto aW
	}
	if ar != 0 {
		aq = aq + 12
		ar = ar + -1
		goto aV
	}
aW:
	as = d6
	goto o
aS:
	bM = 20
	goto aT
aL:
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 16, 4)))
	d8 = *I(p.Add(a, v(u(h))+48))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(d8+g<<2)), 0, 4)))
	if am != 0 {
		goto aX
	}
	bQ = 0
	if i(u(d7&8)>>3) == bQ {
		goto B
	}
	q = bQ
a:
	if q != 0 {
		bZ = q
		goto aM
	}
	if bt == 0 {
		az = e
		aA = h
		goto r
	}
	b4 = D
	b5 = h
	goto ad
i:
	q = bP
	goto a
B:
	bR = i(1) << (uint(g&7) % 32)
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 340, 4)))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(d9)), 0, 4)))
	bS = i(u(g) >> 3)
	eb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ea+bS)), 0, 1))))
	if bR&eb != 0 {
		goto i
	}
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 344, 4)))
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(ec)), 0, 4)))
	ee = i(*B(p.Add(a, base.MemoryEA(m, v(u(ed+bS)), 0, 1))))
	bT = bR & ee
	if bT != 0 {
		goto aY
	}
	at = 0
aZ:
	if C == 0 {
		q = at
		goto a
	}
	if bT != 0 {
		q = at
		goto a
	}
	au = 0
	bU = *I(p.Add(a, v(u(c))+20))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 100, 4)))
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 36, 4)))
	bW = i(u(ef)>>13) & 1023
	if bW == au {
		q = au
		goto a
	}
	eg = *I(p.Add(a, v(u(bU))+64))
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 60, 4)))
	bX = bW
	av = eh
a0:
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if eg+(g-e)*24 == ei {
		goto i
	}
	bY = bX + -1
	if bY == 0 {
		q = au
		goto a
	}
	bX = bY
	av = av + 12
	goto a0
aX:
	if A != 0 {
		goto i
	}
	goto B
aY:
	at = bP
	goto aZ
aN:
	b1 = 0
	em = Fn54283(m, Q, aw, b1, base.B2i32(b0 != b1))
	a = m.M
	ay = em
	goto aO
ag:
	aJ = k - d
	eF = i(*B(p.Add(a, v(u(c))+32)))
	if eF&64 == 0 {
		goto a1
	}
	aM = 1
C:
	cm = aM
	cn = aJ
	goto ai
af:
	cd = 0
	S = k - d
	ez = i(*B(p.Add(a, v(u(c))+32)))
	if ez&64 == cd {
		goto a2
	}
	aI = 1
D:
	co = S
	aN = aI
	aO = S
	cp = cd
	goto aj
ah:
	eu = *I(p.Add(a, v(u(c))+20))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(eu)), 68, 4)))
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	ew = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if ew&4 != 0 {
		goto a3
	}
	ca = 10
a4:
	cb = i(u(ev)>>(uint(ca)%32)) & 1023
	if cb == 0 {
		aF = 0
		goto s
	}
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	aD = ex
	aE = cb + -1
a5:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	ey = base.B2i32(b9+d*40 == cc)
	if b9+d*40 == cc {
		goto a6
	}
	if aE != 0 {
		aD = aD + 12
		aE = aE + -1
		goto a5
	}
a6:
	aF = ey
	goto s
a3:
	ca = 20
	goto a4
a2:
	eA = *I(p.Add(a, v(u(c))+20))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(eA)), 64, 4)))
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	eC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if eC&4 != 0 {
		goto a7
	}
	cf = 10
a8:
	cg = i(u(eB)>>(uint(cf)%32)) & 1023
	if cg == 0 {
		aI = 0
		goto D
	}
	eD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	aG = eD
	aH = cg + -1
a9:
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	eE = base.B2i32(ce+S*24 == ch)
	if ce+S*24 == ch {
		goto ba
	}
	if aH != 0 {
		aG = aG + 12
		aH = aH + -1
		goto a9
	}
ba:
	aI = eE
	goto D
a7:
	cf = 20
	goto a8
a1:
	eG = *I(p.Add(a, v(u(c))+20))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(eG)), 64, 4)))
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	eI = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if eI&4 != 0 {
		goto bb
	}
	cj = 10
bc:
	ck = i(u(eH)>>(uint(cj)%32)) & 1023
	if ck == 0 {
		aM = 0
		goto C
	}
	eJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	aK = eJ
	aL = ck + -1
bd:
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	eK = base.B2i32(ci+aJ*24 == cl)
	if ci+aJ*24 == cl {
		goto be
	}
	if aL != 0 {
		aK = aK + 12
		aL = aL + -1
		goto bd
	}
be:
	aM = eK
	goto C
bb:
	cj = 20
	goto bc
u:
	if o == 0 {
		goto bf
	}
	cE = R
bg:
	e5 = Fn52893(m, aP, n, c, F, cE, co, d)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto d
	}
	e7 = *I(p.Add(a, base.MemoryEA(m, v(u(e5)), 64, 4)))
	G = d + base.B2i32(e7 != 0)
	goto e
ak:
	if aN != 0 {
		G = d
		goto e
	}
	goto u
al:
	cq = *I(p.Add(a, v(u(x))+20))
	if cp == 0 {
		goto bh
	}
	eM = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 68, 4)))
	aQ = eM + aO*40
bi:
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	eP = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 47, 1))))
	if eP&4 != 0 {
		goto bj
	}
	cr = 10
bk:
	cs = i(u(eO)>>(uint(cr)%32)) & 1023
	if cs != 0 {
		goto bl
	}
	aT = 0
	goto t
bh:
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 64, 4)))
	aQ = eN + aO*24
	goto bi
bl:
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 60, 4)))
	aR = eQ
	aS = cs + -1
bm:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	eR = base.B2i32(aQ == ct)
	if aQ == ct {
		goto bn
	}
	if aS != 0 {
		aR = aR + 12
		aS = aS + -1
		goto bm
	}
bn:
	aT = eR
	goto t
bj:
	cr = 20
	goto bk
bf:
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 16, 4)))
	eT = *I(p.Add(a, v(u(F))+48))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(eT+k<<2)), 0, 4)))
	if aN != 0 {
		goto bo
	}
	cv = 0
	if i(u(eS&8)>>3) == cv {
		goto E
	}
	r = cv
b:
	if r != 0 {
		cE = r
		goto bg
	}
	if b7 == 0 {
		G = d
		goto e
	}
	e4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 136, 1))))
	G = d + (e4 ^ 1)
	goto e
j:
	r = cu
	goto b
E:
	cw = i(1) << (uint(k&7) % 32)
	eU = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 340, 4)))
	eV = *I(p.Add(a, base.MemoryEA(m, v(u(eU)), 0, 4)))
	cx = i(u(k) >> 3)
	eW = i(*B(p.Add(a, base.MemoryEA(m, v(u(eV+cx)), 0, 1))))
	if cw&eW != 0 {
		goto j
	}
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 344, 4)))
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(eX)), 0, 4)))
	eZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(eY+cx)), 0, 1))))
	cy = cw & eZ
	if cy != 0 {
		goto bp
	}
	aU = 0
bq:
	if C == 0 {
		r = aU
		goto b
	}
	if cy != 0 {
		r = aU
		goto b
	}
	aV = 0
	cz = *I(p.Add(a, v(u(c))+20))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 100, 4)))
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 36, 4)))
	cB = i(u(e0)>>13) & 1023
	if cB == aV {
		r = aV
		goto b
	}
	e1 = *I(p.Add(a, v(u(cz))+64))
	e2 = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 60, 4)))
	cC = cB
	aW = e2
br:
	e3 = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	if e1+(k-d)*24 == e3 {
		goto j
	}
	cD = cC + -1
	if cD == 0 {
		r = aV
		goto b
	}
	cC = cD
	aW = aW + 12
	goto br
bo:
	if A != 0 {
		goto j
	}
	goto E
bp:
	aU = cu
	goto bq
F:
	cZ = *I(p.Add(a, v(u(l0))+504))
	fv = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 16, 4)))
	fw = *I(p.Add(a, v(u(H))+48))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(fw+l<<2)), 0, 4)))
	if cY != 0 {
		goto bs
	}
	c1 = 0
	if i(u(fv&8)>>3) == c1 {
		goto G
	}
	s = c1
c:
	if s == 0 {
		bd = a8
		goto x
	}
	T = s
	U = a8
	V = cZ
	goto h
H:
	cT = 0
	fp = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if fp&64 == cT {
		goto bt
	}
	a7 = 1
I:
	cY = a7
	a8 = cT
	goto F
as:
	if cI&1 != 0 {
		goto H
	}
	fj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if fj&64 == 0 {
		goto bu
	}
	a4 = 1
J:
	cY = a4
	a8 = 1
	goto F
at:
	K = *I(p.Add(a, v(u(y))+8))
	fd = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 32, 1))))
	if fd&64 == 0 {
		goto bv
	}
	a1 = 1
K:
	if a1 != 0 {
		T = J
		U = 1
		V = y
		goto h
	}
	*I(p.Add(a, v(u(y))+16)) = cJ&-97 | 32
	bd = 1
	goto x
w:
	T = J
	U = 0
	V = cK
	goto h
ar:
	if o == 0 {
		goto H
	}
	fc = *I(p.Add(a, v(u(l0))+504))
	cK = fc
	goto w
bv:
	fe = *I(p.Add(a, v(u(K))+20))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(fe)), 68, 4)))
	ff = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	fg = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 47, 1))))
	if fg&4 != 0 {
		goto bw
	}
	cM = 10
bx:
	cN = i(u(ff)>>(uint(cM)%32)) & 1023
	if cN == 0 {
		a1 = 0
		goto K
	}
	fh = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 60, 4)))
	aZ = fh
	a0 = cN + -1
by:
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	fi = base.B2i32(cL+f*40 == cO)
	if cL+f*40 == cO {
		goto bz
	}
	if a0 != 0 {
		aZ = aZ + 12
		a0 = a0 + -1
		goto by
	}
bz:
	a1 = fi
	goto K
bw:
	cM = 20
	goto bx
bu:
	fk = *I(p.Add(a, v(u(c))+20))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(fk)), 68, 4)))
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	fm = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if fm&4 != 0 {
		goto bA
	}
	cQ = 10
bB:
	cR = i(u(fl)>>(uint(cQ)%32)) & 1023
	if cR == 0 {
		a4 = 0
		goto J
	}
	fn = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	a2 = fn
	a3 = cR + -1
bC:
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	fo = base.B2i32(cP+f*40 == cS)
	if cP+f*40 == cS {
		goto bD
	}
	if a3 != 0 {
		a2 = a2 + 12
		a3 = a3 + -1
		goto bC
	}
bD:
	a4 = fo
	goto J
bA:
	cQ = 20
	goto bB
bt:
	fq = *I(p.Add(a, v(u(c))+20))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(fq)), 64, 4)))
	fr = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	fs = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if fs&4 != 0 {
		goto bE
	}
	cV = 10
bF:
	cW = i(u(fr)>>(uint(cV)%32)) & 1023
	if cW == 0 {
		a7 = 0
		goto I
	}
	ft = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	a5 = ft
	a6 = cW + -1
bG:
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	fu = base.B2i32(cU+(l-f)*24 == cX)
	if cU+(l-f)*24 == cX {
		goto bH
	}
	if a6 != 0 {
		a5 = a5 + 12
		a6 = a6 + -1
		goto bG
	}
bH:
	a7 = fu
	goto I
bE:
	cV = 20
	goto bF
k:
	s = c0
	goto c
G:
	c2 = i(1) << (uint(l&7) % 32)
	fx = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 340, 4)))
	fy = *I(p.Add(a, base.MemoryEA(m, v(u(fx)), 0, 4)))
	c3 = i(u(l) >> 3)
	fz = i(*B(p.Add(a, base.MemoryEA(m, v(u(fy+c3)), 0, 1))))
	if c2&fz != 0 {
		goto k
	}
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 344, 4)))
	fB = *I(p.Add(a, base.MemoryEA(m, v(u(fA)), 0, 4)))
	fC = i(*B(p.Add(a, base.MemoryEA(m, v(u(fB+c3)), 0, 1))))
	c4 = c2 & fC
	if c4 != 0 {
		goto bI
	}
	a9 = 0
bJ:
	if C == 0 {
		s = a9
		goto c
	}
	if c4 != 0 {
		s = a9
		goto c
	}
	ba = 0
	c5 = *I(p.Add(a, v(u(c))+20))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u(c5)), 100, 4)))
	fD = *I(p.Add(a, base.MemoryEA(m, v(u(c6)), 36, 4)))
	c7 = i(u(fD)>>13) & 1023
	if c7 == ba {
		s = ba
		goto c
	}
	fE = *I(p.Add(a, v(u(c5))+64))
	fF = *I(p.Add(a, base.MemoryEA(m, v(u(c6)), 60, 4)))
	c8 = c7
	bb = fF
bK:
	fG = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	if fE+(l-f)*24 == fG {
		goto k
	}
	c9 = c8 + -1
	if c9 == 0 {
		s = ba
		goto c
	}
	c8 = c9
	bb = bb + 12
	goto bK
bs:
	if A != 0 {
		goto k
	}
	goto G
bI:
	a9 = c0
	goto bJ
au:
	db = 0
	fL = Fn54283(m, z, f, db, base.B2i32(da != db))
	a = m.M
	bc = fL
	goto av
}
func Fn53620(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dg, q, f, dh, s, di, ag, dj, bg, dk, ah, dl, bh, dm, w, dn i
	var x, bi, bj, bk, ai, bl, bm, do, bn, dp, c, dq, aj, dr, bo, ds i
	var ak, dt, bp, du, y, dv, z, bq, br, bs, al, bt, h, dw, am, dx i
	var bu, dy, an, dz, bv, dA, A, dB, C, bw, bx, by, ao, bz, bA, ap i
	var dC, bB, dD, dE, aq, dF, bC, dG, ar, dH, bD, dI, D, dJ, E, bE i
	var bF, bG, as, bH, dK, bI, dL, bJ, dM, bK, dN, at, dO, bL, dP, dQ i
	var au, dR, bM, dS, av, dT, bN, dU, F, dV, G, bO, bP, bQ, aw, bR i
	var dW, bS, dX, k, l, n, t, dY, ax, dZ, bT, d0, ay, d1, bU, d2 i
	var H, d3, K, bV, bW, bX, az, bY, aA, d4, bZ, d5, d6, aB, d7, b0 i
	var d8, aC, d9, b1, ea, L, eb, N, b2, b3, b4, aD, b5, ec, b6, ed i
	var ee, aE, ef, b7, eg, aF, eh, b8, ei, O, ej, P, b9, ca, cb, aG i
	var cc, cd, ek, aH, el, em, aI, en, ce, eo, aJ, ep, cf, eq, Q, er i
	var R, cg, ch, ci, aK, cj, es, ck, et, d, eu, aL, ev, cl, ew, aM i
	var ex, cm, ey, T, ez, U, cn, co, cp, aN, cq, g, eA, aO, eB, cr i
	var eC, aP, eD, cs, eE, V, eF, W, ct, cu, cv, aQ, cw, cx, cy, eG i
	var aR, eH, eI, aS, eJ, cz, eK, aT, eL, cA, eM, X, eN, Y, cB, cC i
	var cD, aU, cE, eO, cF, eP, cG, eQ, cH, eR, aV, eS, cI, eT, eU, aW i
	var eV, cJ, eW, aX, eX, cK, eY, Z, eZ, aa, cL, cM, cN, aY, cO, cP i
	var e0, e1, cQ, cR, ab, a8, o, a9, ba, bb, bc, bd, e2, aZ, e3, cS i
	var e4, a0, e5, cT, e6, ac, e7, ad, cU, cV, cW, a1, cX, cY, cZ, c0 i
	var e8, a2, r, c1, c2, e9, fa, fb, c3, fc, c4, a3, fd, a4, fe, c5 i
	var ff, a5, fg, c6, fh, ae, fi, af, c7, c8, c9, a6, da, be, bf, fj i
	var fk, fl, a7, db, fm, dc, dd, de, df, e i
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC j
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS j
	var fT j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dj, dl, dr, dt, dx, dz, dF, dH, dR, dT, dZ, d1, d7, d9, ef, eh
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = en, ep, ev, ex, eB, eD, eJ, eL, eV, eX, e3, e5, fe, fg
	dg = m.G0
	q = dg - 256
	m.G0 = q
	f = 1
	dh = base.I32_div_s(l1-l0, i(12))
	switch dh {
	case 0, 1:
		e = f
		goto a
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	default:
	}
	d = l0 + 12
	eu = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	ev = base.B2i32(aL < 0)
	if aL < 0 {
		goto x
	}
	cl = d
y:
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	ex = base.B2i32(aM < 0)
	if aM < 0 {
		goto z
	}
	cm = l0
A:
	ey = *I(p.Add(a, v(u(l0))+4))
	if aM < 0 {
		goto B
	}
	T = aM
C:
	ez = *I(p.Add(a, v(u(d))+4))
	if aL < 0 {
		goto D
	}
	U = aL
E:
	if u(T) < u(U) {
		goto F
	}
	cn = U
G:
	co = Fn9463(m, cl, cm, cn)
	a = m.M
	if co != 0 {
		aN = co
		goto c
	}
	if U == T {
		aN = 0
		goto c
	}
	if u(U) < u(T) {
		goto H
	}
	cp = 1
I:
	aN = cp
c:
	cq = 0
	g = l0 + 24
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	eB = base.B2i32(aO < 0)
	if aO < 0 {
		goto J
	}
	cr = g
K:
	eC = *I(p.Add(a, u(d)))
	aP = i(*S(p.Add(a, v(u(d))+11)))
	eD = base.B2i32(aP < 0)
	if aP < 0 {
		goto L
	}
	cs = d
M:
	eE = *I(p.Add(a, v(u(d))+4))
	if aP < 0 {
		goto N
	}
	V = aP
O:
	eF = *I(p.Add(a, v(u(g))+4))
	if aO < 0 {
		goto P
	}
	W = aO
Q:
	if u(V) < u(W) {
		goto R
	}
	ct = W
S:
	cu = Fn9463(m, cr, cs, ct)
	a = m.M
	if cu != 0 {
		aQ = cu
		goto d
	}
	if W == V {
		aQ = 0
		goto d
	}
	if u(W) < u(V) {
		goto T
	}
	cv = 1
U:
	aQ = cv
d:
	cw = 0
	cx = base.I32_extend8_s(base.B2i32(cw < aQ) - base.B2i32(aQ < cw))
	if base.I32_extend8_s(base.B2i32(cq < aN)-base.B2i32(aN < cq)) < 0 {
		goto V
	}
	if -1 < cx {
		goto b
	}
	fH = *J(p.Add(a, u(g)))
	fI = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(g))) = fI
	*J(p.Add(a, u(d))) = fH
	cy = l0 + 32
	eG = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 0, 4)))
	aR = l0 + 20
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	*I(p.Add(a, u(cy))) = eH
	*I(p.Add(a, u(aR))) = eG
	eI = *I(p.Add(a, u(d)))
	aS = i(*S(p.Add(a, v(u(d))+11)))
	eJ = base.B2i32(aS < 0)
	if aS < 0 {
		goto W
	}
	cz = d
X:
	eK = *I(p.Add(a, u(l0)))
	aT = i(*S(p.Add(a, v(u(l0))+11)))
	eL = base.B2i32(aT < 0)
	if aT < 0 {
		goto Y
	}
	cA = l0
Z:
	eM = *I(p.Add(a, v(u(l0))+4))
	if aT < 0 {
		goto aa
	}
	X = aT
ab:
	eN = *I(p.Add(a, v(u(d))+4))
	if aS < 0 {
		goto ac
	}
	Y = aS
ad:
	if u(X) < u(Y) {
		goto ae
	}
	cB = Y
af:
	cC = Fn9463(m, cz, cA, cB)
	a = m.M
	if cC != 0 {
		aU = cC
		goto e
	}
	if Y == X {
		aU = 0
		goto e
	}
	if u(Y) < u(X) {
		goto ag
	}
	cD = 1
ah:
	aU = cD
e:
	cE = 0
	if -1 < base.I32_extend8_s(base.B2i32(cE < aU)-base.B2i32(aU < cE)) {
		goto b
	}
	fJ = *J(p.Add(a, u(d)))
	fK = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(d))) = fK
	*J(p.Add(a, u(l0))) = fJ
	eO = *I(p.Add(a, u(aR)))
	cF = l0 + 8
	eP = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 0, 4)))
	*I(p.Add(a, u(aR))) = eP
	*I(p.Add(a, u(cF))) = eO
b:
	cQ = l0 + 36
	if cQ == l1 {
		e = f
		goto a
	}
	cR = 0
	a8 = g
	a9 = cQ
	bb = cR
	bd = cR
	ab = a8
	o = a9
	ba = bb
	bc = bd
ai:
	e2 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	e3 = base.B2i32(aZ < 0)
	if aZ < 0 {
		goto aj
	}
	cS = o
ak:
	e4 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(ab)), 11, 1))))
	e5 = base.B2i32(a0 < 0)
	if a0 < 0 {
		goto al
	}
	cT = ab
am:
	e6 = *I(p.Add(a, v(u(ab))+4))
	if a0 < 0 {
		goto an
	}
	ac = a0
ao:
	e7 = *I(p.Add(a, v(u(o))+4))
	if aZ < 0 {
		goto ap
	}
	ad = aZ
aq:
	if u(ac) < u(ad) {
		goto ar
	}
	cU = ad
as:
	cV = Fn9463(m, cS, cT, cU)
	a = m.M
	if cV != 0 {
		a1 = cV
		goto f
	}
	if ad == ac {
		a1 = 0
		goto f
	}
	if u(ad) < u(ac) {
		goto at
	}
	cW = 1
au:
	a1 = cW
f:
	cX = 0
	if -1 < base.I32_extend8_s(base.B2i32(cX < a1)-base.B2i32(a1 < cX)) {
		dd = bc
		goto g
	}
	fR = *J(p.Add(a, u(o)))
	*J(p.Add(a, u(o))) = 0
	cY = 8
	cZ = q + cY
	c0 = o + cY
	e8 = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 0, 4))) = e8
	*I(p.Add(a, u(c0))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = fR
	a2 = ba
av:
	r = l0 + a2
	c1 = r + 24
	c2 = r + 36
	e9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r+47)), 0, 1))))
	if -1 < e9 {
		goto aw
	}
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 0, 4)))
	fb = *I(p.Add(a, base.MemoryEA(m, v(u(r+44)), 0, 4)))
	Fn9018(m, fa, fb&2147483647)
	a = m.M
aw:
	fS = *J(p.Add(a, base.MemoryEA(m, v(u(c1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c2)), 0, 8))) = fS
	c3 = 0
	*B(p.Add(a, u(c1))) = b(c3)
	fc = *I(p.Add(a, base.MemoryEA(m, v(u(r+32)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+44)), 0, 4))) = fc
	*B(p.Add(a, base.MemoryEA(m, v(u(r+35)), 0, 1))) = b(c3)
	if a2 != -24 {
		goto ax
	}
	a7 = l0
h:
	fT = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 8))) = fT
	db = 8
	fm = *I(p.Add(a, u(cZ)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a7+db)), 0, 4))) = fm
	dc = bc + 1
	if dc != db {
		dd = dc
		goto g
	}
	e = base.B2i32(o+12 == l1)
a:
	m.G0 = q + 256
	return e
w:
	k = l0 + 12
	l = l0 + 24
	n = l0 + 36
	Fn53619(m, l0, k, l, n)
	a = m.M
	t = l1 + -12
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	dZ = base.B2i32(ax < 0)
	if ax < 0 {
		goto ay
	}
	bT = t
az:
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	d1 = base.B2i32(ay < 0)
	if ay < 0 {
		goto aA
	}
	bU = n
aB:
	d2 = *I(p.Add(a, v(u(n))+4))
	if ay < 0 {
		goto aC
	}
	H = ay
aD:
	d3 = *I(p.Add(a, v(u(t))+4))
	if ax < 0 {
		goto aE
	}
	K = ax
aF:
	if u(H) < u(K) {
		goto aG
	}
	bV = K
aH:
	bW = Fn9463(m, bT, bU, bV)
	a = m.M
	if bW != 0 {
		az = bW
		goto i
	}
	if K == H {
		az = 0
		goto i
	}
	if u(K) < u(H) {
		goto aI
	}
	bX = 1
aJ:
	az = bX
i:
	bY = 0
	if -1 < base.I32_extend8_s(base.B2i32(bY < az)-base.B2i32(az < bY)) {
		e = f
		goto a
	}
	fz = *J(p.Add(a, u(n)))
	fA = *J(p.Add(a, u(t)))
	*J(p.Add(a, u(n))) = fA
	aA = l0 + 44
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	bZ = l1 + -4
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 4)))
	*I(p.Add(a, u(aA))) = d5
	*J(p.Add(a, u(t))) = fz
	*I(p.Add(a, u(bZ))) = d4
	d6 = *I(p.Add(a, u(n)))
	aB = i(*S(p.Add(a, v(u(n))+11)))
	d7 = base.B2i32(aB < 0)
	if aB < 0 {
		goto aK
	}
	b0 = n
aL:
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	d9 = base.B2i32(aC < 0)
	if aC < 0 {
		goto aM
	}
	b1 = l
aN:
	ea = *I(p.Add(a, v(u(l))+4))
	if aC < 0 {
		goto aO
	}
	L = aC
aP:
	eb = *I(p.Add(a, v(u(n))+4))
	if aB < 0 {
		goto aQ
	}
	N = aB
aR:
	if u(L) < u(N) {
		goto aS
	}
	b2 = N
aT:
	b3 = Fn9463(m, b0, b1, b2)
	a = m.M
	if b3 != 0 {
		aD = b3
		goto j
	}
	if N == L {
		aD = 0
		goto j
	}
	if u(N) < u(L) {
		goto aU
	}
	b4 = 1
aV:
	aD = b4
j:
	b5 = 0
	if -1 < base.I32_extend8_s(base.B2i32(b5 < aD)-base.B2i32(aD < b5)) {
		e = f
		goto a
	}
	fB = *J(p.Add(a, u(n)))
	fC = *J(p.Add(a, u(l)))
	*J(p.Add(a, u(n))) = fC
	*J(p.Add(a, u(l))) = fB
	ec = *I(p.Add(a, u(aA)))
	b6 = l0 + 32
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 4)))
	*I(p.Add(a, u(aA))) = ed
	*I(p.Add(a, u(b6))) = ec
	ee = *I(p.Add(a, u(l)))
	aE = i(*S(p.Add(a, v(u(l))+11)))
	ef = base.B2i32(aE < 0)
	if aE < 0 {
		goto aW
	}
	b7 = l
aX:
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	eh = base.B2i32(aF < 0)
	if aF < 0 {
		goto aY
	}
	b8 = k
aZ:
	ei = *I(p.Add(a, v(u(k))+4))
	if aF < 0 {
		goto a0
	}
	O = aF
a1:
	ej = *I(p.Add(a, v(u(l))+4))
	if aE < 0 {
		goto a2
	}
	P = aE
a3:
	if u(O) < u(P) {
		goto a4
	}
	b9 = P
a5:
	ca = Fn9463(m, b7, b8, b9)
	a = m.M
	if ca != 0 {
		aG = ca
		goto k
	}
	if P == O {
		aG = 0
		goto k
	}
	if u(P) < u(O) {
		goto a6
	}
	cb = 1
a7:
	aG = cb
k:
	cc = 0
	if -1 < base.I32_extend8_s(base.B2i32(cc < aG)-base.B2i32(aG < cc)) {
		e = f
		goto a
	}
	fD = *J(p.Add(a, u(l)))
	fE = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(l))) = fE
	*J(p.Add(a, u(k))) = fD
	cd = l0 + 32
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 4)))
	aH = l0 + 20
	el = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	*I(p.Add(a, u(cd))) = el
	*I(p.Add(a, u(aH))) = ek
	em = *I(p.Add(a, u(k)))
	aI = i(*S(p.Add(a, v(u(k))+11)))
	en = base.B2i32(aI < 0)
	if aI < 0 {
		goto a8
	}
	ce = k
a9:
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	ep = base.B2i32(aJ < 0)
	if aJ < 0 {
		goto ba
	}
	cf = l0
bb:
	eq = *I(p.Add(a, v(u(l0))+4))
	if aJ < 0 {
		goto bc
	}
	Q = aJ
bd:
	er = *I(p.Add(a, v(u(k))+4))
	if aI < 0 {
		goto be
	}
	R = aI
bf:
	if u(Q) < u(R) {
		goto bg
	}
	cg = R
bh:
	ch = Fn9463(m, ce, cf, cg)
	a = m.M
	if ch != 0 {
		aK = ch
		goto l
	}
	if R == Q {
		aK = 0
		goto l
	}
	if u(R) < u(Q) {
		goto bi
	}
	ci = 1
bj:
	aK = ci
l:
	cj = 0
	if -1 < base.I32_extend8_s(base.B2i32(cj < aK)-base.B2i32(aK < cj)) {
		e = f
		goto a
	}
	fF = *J(p.Add(a, u(k)))
	fG = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(k))) = fG
	*J(p.Add(a, u(l0))) = fF
	es = *I(p.Add(a, u(aH)))
	ck = l0 + 8
	et = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 0, 4)))
	*I(p.Add(a, u(aH))) = et
	*I(p.Add(a, u(ck))) = es
	e = f
	goto a
v:
	Fn53619(m, l0, l0+12, l0+24, l1+-12)
	a = m.M
	e = f
	goto a
u:
	c = l0 + 12
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	dr = base.B2i32(aj < 0)
	if aj < 0 {
		goto bk
	}
	bo = c
bl:
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	dt = base.B2i32(ak < 0)
	if ak < 0 {
		goto bm
	}
	bp = l0
bn:
	du = *I(p.Add(a, v(u(l0))+4))
	if ak < 0 {
		goto bo
	}
	y = ak
bp:
	dv = *I(p.Add(a, v(u(c))+4))
	if aj < 0 {
		goto bq
	}
	z = aj
br:
	if u(y) < u(z) {
		goto bs
	}
	bq = z
bt:
	br = Fn9463(m, bo, bp, bq)
	a = m.M
	if br != 0 {
		al = br
		goto m
	}
	if z == y {
		al = 0
		goto m
	}
	if u(z) < u(y) {
		goto bu
	}
	bs = 1
bv:
	al = bs
m:
	bt = 0
	h = l1 + -12
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	dx = base.B2i32(am < 0)
	if am < 0 {
		goto bw
	}
	bu = h
bx:
	dy = *I(p.Add(a, u(c)))
	an = i(*S(p.Add(a, v(u(c))+11)))
	dz = base.B2i32(an < 0)
	if an < 0 {
		goto by
	}
	bv = c
bz:
	dA = *I(p.Add(a, v(u(c))+4))
	if an < 0 {
		goto bA
	}
	A = an
bB:
	dB = *I(p.Add(a, v(u(h))+4))
	if am < 0 {
		goto bC
	}
	C = am
bD:
	if u(A) < u(C) {
		goto bE
	}
	bw = C
bF:
	bx = Fn9463(m, bu, bv, bw)
	a = m.M
	if bx != 0 {
		ao = bx
		goto n
	}
	if C == A {
		ao = 0
		goto n
	}
	if u(C) < u(A) {
		goto bG
	}
	by = 1
bH:
	ao = by
n:
	bz = 0
	bA = base.I32_extend8_s(base.B2i32(bz < ao) - base.B2i32(ao < bz))
	if base.I32_extend8_s(base.B2i32(bt < al)-base.B2i32(al < bt)) < 0 {
		goto bI
	}
	if -1 < bA {
		e = f
		goto a
	}
	fp = *J(p.Add(a, u(c)))
	fq = *J(p.Add(a, u(h)))
	*J(p.Add(a, u(c))) = fq
	ap = l0 + 20
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	bB = l1 + -4
	dD = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	*I(p.Add(a, u(ap))) = dD
	*J(p.Add(a, u(h))) = fp
	*I(p.Add(a, u(bB))) = dC
	dE = *I(p.Add(a, u(c)))
	aq = i(*S(p.Add(a, v(u(c))+11)))
	dF = base.B2i32(aq < 0)
	if aq < 0 {
		goto bJ
	}
	bC = c
bK:
	dG = *I(p.Add(a, u(l0)))
	ar = i(*S(p.Add(a, v(u(l0))+11)))
	dH = base.B2i32(ar < 0)
	if ar < 0 {
		goto bL
	}
	bD = l0
bM:
	dI = *I(p.Add(a, v(u(l0))+4))
	if ar < 0 {
		goto bN
	}
	D = ar
bO:
	dJ = *I(p.Add(a, v(u(c))+4))
	if aq < 0 {
		goto bP
	}
	E = aq
bQ:
	if u(D) < u(E) {
		goto bR
	}
	bE = E
bS:
	bF = Fn9463(m, bC, bD, bE)
	a = m.M
	if bF != 0 {
		as = bF
		goto o
	}
	if E == D {
		as = 0
		goto o
	}
	if u(E) < u(D) {
		goto bT
	}
	bG = 1
bU:
	as = bG
o:
	bH = 0
	if -1 < base.I32_extend8_s(base.B2i32(bH < as)-base.B2i32(as < bH)) {
		e = f
		goto a
	}
	fr = *J(p.Add(a, u(c)))
	fs = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(c))) = fs
	*J(p.Add(a, u(l0))) = fr
	dK = *I(p.Add(a, u(ap)))
	bI = l0 + 8
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 4)))
	*I(p.Add(a, u(ap))) = dL
	*I(p.Add(a, u(bI))) = dK
	e = f
	goto a
t:
	s = l1 + -12
	di = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 11, 1))))
	dj = base.B2i32(ag < 0)
	if ag < 0 {
		goto bV
	}
	bg = s
bW:
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	dl = base.B2i32(ah < 0)
	if ah < 0 {
		goto bX
	}
	bh = l0
bY:
	dm = *I(p.Add(a, v(u(l0))+4))
	if ah < 0 {
		goto bZ
	}
	w = ah
b0:
	dn = *I(p.Add(a, v(u(s))+4))
	if ag < 0 {
		goto b1
	}
	x = ag
b2:
	if u(w) < u(x) {
		goto b3
	}
	bi = x
b4:
	bj = Fn9463(m, bg, bh, bi)
	a = m.M
	if bj != 0 {
		ai = bj
		goto p
	}
	if x == w {
		ai = 0
		goto p
	}
	if u(x) < u(w) {
		goto b5
	}
	bk = 1
b6:
	ai = bk
p:
	bl = 0
	if -1 < base.I32_extend8_s(base.B2i32(bl < ai)-base.B2i32(ai < bl)) {
		e = f
		goto a
	}
	fn = *J(p.Add(a, u(l0)))
	fo = *J(p.Add(a, u(s)))
	*J(p.Add(a, u(l0))) = fo
	bm = l0 + 8
	do = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	bn = l1 + -4
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	*I(p.Add(a, u(bm))) = dp
	*J(p.Add(a, u(s))) = fn
	*I(p.Add(a, u(bn))) = do
	e = f
	goto a
bV:
	bg = di
	goto bW
bX:
	bh = dk
	goto bY
bZ:
	w = dm
	goto b0
b1:
	x = dn
	goto b2
b3:
	bi = w
	goto b4
b5:
	bk = -1
	goto b6
bk:
	bo = dq
	goto bl
bm:
	bp = ds
	goto bn
bo:
	y = du
	goto bp
bq:
	z = dv
	goto br
bs:
	bq = y
	goto bt
bu:
	bs = -1
	goto bv
bw:
	bu = dw
	goto bx
by:
	bv = dy
	goto bz
bA:
	A = dA
	goto bB
bC:
	C = dB
	goto bD
bE:
	bw = A
	goto bF
bG:
	by = -1
	goto bH
bI:
	if -1 < bA {
		goto b7
	}
	ft = *J(p.Add(a, u(l0)))
	fu = *J(p.Add(a, u(h)))
	*J(p.Add(a, u(l0))) = fu
	bJ = l0 + 8
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4)))
	bK = l1 + -4
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 4)))
	*I(p.Add(a, u(bJ))) = dN
	*J(p.Add(a, u(h))) = ft
	*I(p.Add(a, u(bK))) = dM
	e = f
	goto a
bJ:
	bC = dE
	goto bK
bL:
	bD = dG
	goto bM
bN:
	D = dI
	goto bO
bP:
	E = dJ
	goto bQ
bR:
	bE = D
	goto bS
bT:
	bG = -1
	goto bU
b7:
	fv = *J(p.Add(a, u(c)))
	fw = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(c))) = fw
	*J(p.Add(a, u(l0))) = fv
	at = l0 + 20
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	bL = l0 + 8
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 4)))
	*I(p.Add(a, u(at))) = dP
	*I(p.Add(a, u(bL))) = dO
	dQ = *I(p.Add(a, u(h)))
	au = i(*S(p.Add(a, v(u(h))+11)))
	dR = base.B2i32(au < 0)
	if au < 0 {
		goto b8
	}
	bM = h
b9:
	dS = *I(p.Add(a, u(c)))
	av = i(*S(p.Add(a, v(u(c))+11)))
	dT = base.B2i32(av < 0)
	if av < 0 {
		goto ca
	}
	bN = c
cb:
	dU = *I(p.Add(a, v(u(c))+4))
	if av < 0 {
		goto cc
	}
	F = av
cd:
	dV = *I(p.Add(a, v(u(h))+4))
	if au < 0 {
		goto ce
	}
	G = au
cf:
	if u(F) < u(G) {
		goto cg
	}
	bO = G
ch:
	bP = Fn9463(m, bM, bN, bO)
	a = m.M
	if bP != 0 {
		aw = bP
		goto q
	}
	if G == F {
		aw = 0
		goto q
	}
	if u(G) < u(F) {
		goto ci
	}
	bQ = 1
cj:
	aw = bQ
q:
	bR = 0
	if -1 < base.I32_extend8_s(base.B2i32(bR < aw)-base.B2i32(aw < bR)) {
		e = f
		goto a
	}
	fx = *J(p.Add(a, u(c)))
	fy = *J(p.Add(a, u(h)))
	*J(p.Add(a, u(c))) = fy
	dW = *I(p.Add(a, u(at)))
	bS = l1 + -4
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 0, 4)))
	*I(p.Add(a, u(at))) = dX
	*J(p.Add(a, u(h))) = fx
	*I(p.Add(a, u(bS))) = dW
	e = f
	goto a
b8:
	bM = dQ
	goto b9
ca:
	bN = dS
	goto cb
cc:
	F = dU
	goto cd
ce:
	G = dV
	goto cf
cg:
	bO = F
	goto ch
ci:
	bQ = -1
	goto cj
ay:
	bT = dY
	goto az
aA:
	bU = d0
	goto aB
aC:
	H = d2
	goto aD
aE:
	K = d3
	goto aF
aG:
	bV = H
	goto aH
aI:
	bX = -1
	goto aJ
aK:
	b0 = d6
	goto aL
aM:
	b1 = d8
	goto aN
aO:
	L = ea
	goto aP
aQ:
	N = eb
	goto aR
aS:
	b2 = L
	goto aT
aU:
	b4 = -1
	goto aV
aW:
	b7 = ee
	goto aX
aY:
	b8 = eg
	goto aZ
a0:
	O = ei
	goto a1
a2:
	P = ej
	goto a3
a4:
	b9 = O
	goto a5
a6:
	cb = -1
	goto a7
a8:
	ce = em
	goto a9
ba:
	cf = eo
	goto bb
bc:
	Q = eq
	goto bd
be:
	R = er
	goto bf
bg:
	cg = Q
	goto bh
bi:
	ci = -1
	goto bj
x:
	cl = eu
	goto y
z:
	cm = ew
	goto A
B:
	T = ey
	goto C
D:
	U = ez
	goto E
F:
	cn = T
	goto G
H:
	cp = -1
	goto I
J:
	cr = eA
	goto K
L:
	cs = eC
	goto M
N:
	V = eE
	goto O
P:
	W = eF
	goto Q
R:
	ct = V
	goto S
T:
	cv = -1
	goto U
V:
	if -1 < cx {
		goto ck
	}
	fL = *J(p.Add(a, u(g)))
	fM = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(g))) = fM
	*J(p.Add(a, u(l0))) = fL
	cG = l0 + 32
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(cG)), 0, 4)))
	cH = l0 + 8
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 4)))
	*I(p.Add(a, u(cG))) = eR
	*I(p.Add(a, u(cH))) = eQ
	goto b
W:
	cz = eI
	goto X
Y:
	cA = eK
	goto Z
aa:
	X = eM
	goto ab
ac:
	Y = eN
	goto ad
ae:
	cB = X
	goto af
ag:
	cD = -1
	goto ah
ck:
	fN = *J(p.Add(a, u(d)))
	fO = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(d))) = fO
	*J(p.Add(a, u(l0))) = fN
	aV = l0 + 20
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	cI = l0 + 8
	eT = *I(p.Add(a, base.MemoryEA(m, v(u(cI)), 0, 4)))
	*I(p.Add(a, u(aV))) = eT
	*I(p.Add(a, u(cI))) = eS
	eU = *I(p.Add(a, u(g)))
	aW = i(*S(p.Add(a, v(u(g))+11)))
	eV = base.B2i32(aW < 0)
	if aW < 0 {
		goto cl
	}
	cJ = g
cm:
	eW = *I(p.Add(a, u(d)))
	aX = i(*S(p.Add(a, v(u(d))+11)))
	eX = base.B2i32(aX < 0)
	if aX < 0 {
		goto cn
	}
	cK = d
co:
	eY = *I(p.Add(a, v(u(d))+4))
	if aX < 0 {
		goto cp
	}
	Z = aX
cq:
	eZ = *I(p.Add(a, v(u(g))+4))
	if aW < 0 {
		goto cr
	}
	aa = aW
cs:
	if u(Z) < u(aa) {
		goto ct
	}
	cL = aa
cu:
	cM = Fn9463(m, cJ, cK, cL)
	a = m.M
	if cM != 0 {
		aY = cM
		goto r
	}
	if aa == Z {
		aY = 0
		goto r
	}
	if u(aa) < u(Z) {
		goto cv
	}
	cN = 1
cw:
	aY = cN
r:
	cO = 0
	if -1 < base.I32_extend8_s(base.B2i32(cO < aY)-base.B2i32(aY < cO)) {
		goto b
	}
	fP = *J(p.Add(a, u(g)))
	fQ = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(g))) = fQ
	*J(p.Add(a, u(d))) = fP
	cP = l0 + 32
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(cP)), 0, 4)))
	e1 = *I(p.Add(a, u(aV)))
	*I(p.Add(a, u(cP))) = e1
	*I(p.Add(a, u(aV))) = e0
	goto b
cl:
	cJ = eU
	goto cm
cn:
	cK = eW
	goto co
cp:
	Z = eY
	goto cq
cr:
	aa = eZ
	goto cs
ct:
	cL = Z
	goto cu
cv:
	cN = -1
	goto cw
cx:
	e = 1
	goto a
g:
	de = 12
	df = o + de
	if df != l1 {
		a8 = o
		a9 = df
		bb = ba + de
		bd = dd
		ab = a8
		o = a9
		ba = bb
		bc = bd
		goto ai
	}
	goto cx
aj:
	cS = e2
	goto ak
al:
	cT = e4
	goto am
an:
	ac = e6
	goto ao
ap:
	ad = e7
	goto aq
ar:
	cU = ac
	goto as
at:
	cW = -1
	goto au
cy:
	be = l0 + c4
	bf = be + 36
	fj = i(*S(p.Add(a, base.MemoryEA(m, v(u(be+47)), 0, 1))))
	if -1 < fj {
		a7 = bf
		goto h
	}
	fk = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	fl = *I(p.Add(a, base.MemoryEA(m, v(u(be+44)), 0, 4)))
	Fn9018(m, fk, fl&2147483647)
	a = m.M
	a7 = bf
	goto h
ax:
	c4 = a2 + -12
	a3 = r + 12
	fd = *I(p.Add(a, u(q)))
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	fe = base.B2i32(a4 < 0)
	if a4 < 0 {
		goto cz
	}
	c5 = q
cA:
	ff = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(a3)), 11, 1))))
	fg = base.B2i32(a5 < 0)
	if a5 < 0 {
		goto cB
	}
	c6 = a3
cC:
	fh = *I(p.Add(a, v(u(a3))+4))
	if a5 < 0 {
		goto cD
	}
	ae = a5
cE:
	fi = *I(p.Add(a, v(u(q))+4))
	if a4 < 0 {
		goto cF
	}
	af = a4
cG:
	if u(ae) < u(af) {
		goto cH
	}
	c7 = af
cI:
	c8 = Fn9463(m, c5, c6, c7)
	a = m.M
	if c8 != 0 {
		a6 = c8
		goto s
	}
	if af == ae {
		a6 = 0
		goto s
	}
	if u(af) < u(ae) {
		goto cJ
	}
	c9 = 1
cK:
	a6 = c9
s:
	da = 0
	if base.I32_extend8_s(base.B2i32(da < a6)-base.B2i32(a6 < da)) < 0 {
		a2 = c4
		goto av
	}
	goto cy
cz:
	c5 = fd
	goto cA
cB:
	c6 = ff
	goto cC
cD:
	ae = fh
	goto cE
cF:
	af = fi
	goto cG
cH:
	c7 = ae
	goto cI
cJ:
	c9 = -1
	goto cK
}
func Fn54594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, c, ae, af, ag, ah, ai, aj, ak, al, w, am, f, an, q, x i
	var g, y, ao, ap, z, aq, ar, A, C, D, as, at, E, au, av, aw i
	var F, G, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, H, aJ i
	var h, aK, aL, aM, K, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX i
	var aY, r, aZ, L, a0, a1, a2, l, a3, N, a4, O, s, a5, P, a6 i
	var n, d, a7, o, a8, Q, a9, R, ba, bb, bc, bd, be, bf, bg, bh i
	var bi, bj, bk, bl, bm, bn, T, bo, bp, bq, br, bs, t, bt, bu, bv i
	var bw, bx, by, U, V, bz, bA, bB, W, bC, bD, X, bE, bF, Y, bG i
	var bH, bI, bJ, bK, bL, Z, aa, bM, bN, bO, bP, bQ, ab, ac, bR, bS i
	var bT, bU, e, bV, bW, bX i
	var bY, bZ, b0, b1, b2 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ag, ai, an, as, ay, aC, aE, a3, a8, ba, bp, bu, bA, bN, bT
	ad = m.G0
	c = ad - 688
	m.G0 = c
	ae = 0
	af = i(*S(p.Add(a, base.MemoryEA(m, 0, 14853839, 1))))
	if af < ae {
		goto g
	}
	ag = 0
	ah = *I(p.Add(a, k[39]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+672)), 0, 4))) = ah
	bY = *J(p.Add(a, k[37]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 664, 8))) = bY
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 664, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 668, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 675, 1))))
	an = base.B2i32(f < 0)
	if f < 0 {
		goto i
	}
	q = f
j:
	if q == 0 {
		A = w
		C = f
		goto k
	}
	if f < 0 {
		goto l
	}
	x = c + 664
m:
	g = x
	y = q
n:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if ao != 92 {
		goto o
	}
	ap = 47
	*B(p.Add(a, u(g))) = b(ap)
o:
	z = y + -1
	if z != 0 {
		g = g + 1
		y = z
		goto n
	}
	aq = *I(p.Add(a, v(u(c))+664))
	ar = i(*B(p.Add(a, v(u(c))+675)))
	A = aq
	C = ar
k:
	if base.I32_extend8_s(C) < 0 {
		goto p
	}
	D = c + 664
q:
	as = Fn57587(m, D, c+687, c+680)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 680, 4)))
	if 8 < u(E) {
		goto c
	}
	if i(1)<<(uint(E)%32)&439 == 0 {
		goto c
	}
	au = 0
	av = *I(p.Add(a, k[37]))
	aw = i(*S(p.Add(a, k[40])))
	if aw < au {
		goto r
	}
	F = 14853828
s:
	*I(p.Add(a, v(u(c))+496)) = F
	G = Fn52841(m, c+512, 1, 13535, c+496)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 11150416
	ay = Fn59015(m, G)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = 110
b:
	bV = i(*S(p.Add(a, v(u(c))+675)))
	if -1 < bV {
		goto t
	}
	bW = *I(p.Add(a, v(u(c))+664))
	bX = *I(p.Add(a, v(u(c))+672))
	Fn9018(m, bW, bX&2147483647)
	a = m.M
t:
	m.G0 = c + 688
	return e
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = 11150376
	bT = Fn59015(m, ac)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto d
	}
	e = 10
	goto b
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ai = 0
	aj = *I(p.Add(a, k[37]))
	ak = *I(p.Add(a, k[38]))
	Fn7948(m, c+664, aj, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto h
i:
	q = am
	goto j
l:
	x = w
	goto m
p:
	D = A
	goto q
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l0
	aA = 0
	aB = i(*S(p.Add(a, k[40])))
	if aB < aA {
		goto v
	}
	aC = 0
	aD = *I(p.Add(a, k[39]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+488)), 0, 4))) = aD
	bZ = *J(p.Add(a, k[37]))
	*J(p.Add(a, v(u(c))+480)) = bZ
w:
	Fn7959(m, c+480, 47)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	H = c + 488
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+504)), 0, 4))) = aJ
	*I(p.Add(a, u(H))) = 0
	b0 = *J(p.Add(a, v(u(c))+480))
	*J(p.Add(a, v(u(c))+496)) = b0
	*J(p.Add(a, v(u(c))+480)) = 0
	h = Fn7953(m, c+496, 545272, 4)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	aM = *I(p.Add(a, u(h)))
	*J(p.Add(a, u(h))) = 0
	K = h + 8
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, u(K))) = 0
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 15, 1))))
	if -1 < aO {
		goto x
	}
	aP = *I(p.Add(a, v(u(l1))+4))
	aQ = *I(p.Add(a, v(u(l1))+12))
	Fn9018(m, aP, aQ&2147483647)
	a = m.M
x:
	*I(p.Add(a, v(u(l1))+12)) = aN
	*I(p.Add(a, v(u(l1))+8)) = aL
	*I(p.Add(a, v(u(l1))+4)) = aM
	aR = i(*S(p.Add(a, v(u(c))+507)))
	if -1 < aR {
		goto y
	}
	aS = *I(p.Add(a, v(u(c))+496))
	aT = *I(p.Add(a, v(u(c))+504))
	Fn9018(m, aS, aT&2147483647)
	a = m.M
y:
	aU = i(*S(p.Add(a, v(u(c))+491)))
	if -1 < aU {
		goto z
	}
	aV = *I(p.Add(a, v(u(c))+480))
	aW = *I(p.Add(a, v(u(c))+488))
	Fn9018(m, aV, aW&2147483647)
	a = m.M
z:
	aX = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	Fn7986(m, c+468, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	r = Fn7953(m, c+468, 545311, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	L = r + 8
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+488)), 0, 4))) = a0
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(c))+480)) = b1
	*J(p.Add(a, u(r))) = 0
	*I(p.Add(a, u(L))) = 0
	Fn7981(m, c+456, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, v(u(c))+456))
	l = i(*S(p.Add(a, v(u(c))+467)))
	a3 = base.B2i32(l < 0)
	if l < 0 {
		goto A
	}
	N = c + 456
B:
	a4 = *I(p.Add(a, v(u(c))+460))
	if l < 0 {
		goto C
	}
	O = l
D:
	s = Fn7953(m, c+480, N, O)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	P = s + 8
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+504)), 0, 4))) = a6
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, v(u(c))+496)) = b2
	*J(p.Add(a, u(s))) = 0
	n = 0
	*I(p.Add(a, u(P))) = n
	d = l1 + 4
	a7 = *I(p.Add(a, v(u(c))+496))
	o = i(*S(p.Add(a, v(u(c))+507)))
	a8 = base.B2i32(o < n)
	if o < n {
		goto E
	}
	Q = c + 496
F:
	a9 = *I(p.Add(a, v(u(c))+500))
	if o < n {
		goto G
	}
	R = o
H:
	ba = Fn7953(m, d, Q, R)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = i(*S(p.Add(a, v(u(c))+507)))
	if -1 < bc {
		goto I
	}
	bd = *I(p.Add(a, v(u(c))+496))
	be = *I(p.Add(a, v(u(c))+504))
	Fn9018(m, bd, be&2147483647)
	a = m.M
I:
	bf = i(*S(p.Add(a, v(u(c))+467)))
	if -1 < bf {
		goto J
	}
	bg = *I(p.Add(a, v(u(c))+456))
	bh = *I(p.Add(a, v(u(c))+464))
	Fn9018(m, bg, bh&2147483647)
	a = m.M
J:
	bi = i(*S(p.Add(a, v(u(c))+491)))
	if -1 < bi {
		goto K
	}
	bj = *I(p.Add(a, v(u(c))+480))
	bk = *I(p.Add(a, v(u(c))+488))
	Fn9018(m, bj, bk&2147483647)
	a = m.M
K:
	bl = i(*S(p.Add(a, v(u(c))+479)))
	if -1 < bl {
		goto L
	}
	bm = *I(p.Add(a, v(u(c))+468))
	bn = *I(p.Add(a, v(u(c))+476))
	Fn9018(m, bm, bn&2147483647)
	a = m.M
L:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3<<2)), 14853712, 4)))
	bo = Fn9478(m, T)
	a = m.M
	bp = Fn7953(m, d, T, bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *I(p.Add(a, v(u(l1))+4))
	bs = i(*S(p.Add(a, v(u(l1))+15)))
	if bs < 0 {
		goto M
	}
	t = d
N:
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 687, 1))))
	if bt != 1 {
		goto O
	}
	bu = Fn57587(m, t, c+480, c+680)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *I(p.Add(a, v(u(c))+680))
	switch bw + -3 {
	case 0:
		goto e
	default:
	case 2:
		X = 55
		goto f
	}
	bx = *I(p.Add(a, v(u(l1))+4))
	by = i(*S(p.Add(a, v(u(l1))+15)))
	if by < 0 {
		goto P
	}
	U = d
Q:
	*I(p.Add(a, v(u(c))+496)) = U
	V = Fn52841(m, c+304, 1, 13536, c+496)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = 11150416
	bA = Fn59015(m, V)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	e = 65
	goto b
r:
	F = av
	goto s
v:
	aE = 0
	aF = *I(p.Add(a, k[37]))
	aG = *I(p.Add(a, k[38]))
	Fn7948(m, c+480, aF, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto w
A:
	N = a2
	goto B
C:
	O = a4
	goto D
E:
	Q = a7
	goto F
G:
	R = a9
	goto H
M:
	t = br
	goto N
f:
	bE = *I(p.Add(a, v(u(l1))+4))
	bF = i(*S(p.Add(a, v(u(l1))+15)))
	if bF < 0 {
		goto R
	}
	Y = d
S:
	bG = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	bH = Fn57598(m, Y, X, l2, bG, c+468)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = bH
	bJ = i(*B(p.Add(a, v(u(c))+468)))
	if bJ != 0 {
		goto T
	}
	bK = *I(p.Add(a, v(u(l1))+4))
	bL = i(*S(p.Add(a, v(u(l1))+15)))
	if bL < 0 {
		goto U
	}
	Z = d
V:
	*I(p.Add(a, v(u(c))+496)) = Z
	aa = Fn52841(m, c+152, 1, 13538, c+496)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = 11150416
	bN = Fn59015(m, aa)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	e = 100
	goto b
e:
	bD = *I(p.Add(a, base.MemoryEA(m, 0, 18407724, 4)))
	if bD <= l0 {
		e = 1504
		goto b
	}
	X = 52
	goto f
O:
	W = Fn57585(m, t)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if W != 10 {
		e = W
		goto b
	}
	goto e
P:
	U = bx
	goto Q
R:
	Y = bE
	goto S
T:
	bP = *I(p.Add(a, v(u(l1))+4))
	bQ = i(*S(p.Add(a, v(u(l1))+15)))
	if bQ < 0 {
		goto W
	}
	ab = d
X:
	*I(p.Add(a, v(u(c))+496)) = ab
	ac = Fn52841(m, c, 3, 13532, c+496)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto u
U:
	Z = bK
	goto V
W:
	ab = bP
	goto X
d:
	return 0
}
func Fn55092(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dY, c, bW, dZ, d0, d1, d2, d3, d4, d5, ar, d6, d7, d8, d9, ea i
	var eb, ec, ed, ee, ef, eg, a3, eh, C, ei, D, T, U, t, a4, bX i
	var ej, as, bY, bZ, at, ek, au, b0, b1, av, el, aw, b2, b3, b4, ax i
	var em, b5, E, d, e, en, a5, bu, eo, b6, b7, b8, bv, bw, a6, V i
	var W, a7, b9, ep, ca, X, cb, cc, Y, w, a8, cd, eq, ay, ce, cf i
	var az, er, aA, cg, ch, aB, es, aC, ci, cj, ck, aD, et, cl, F, f i
	var g, eu, a9, bx, ev, cm, cn, co, by, bz, ba, Z, aa, bb, cp, ew i
	var cq, ab, bA, bB, cr, cs, ct, cu, cv, cw, cx, cy, x, ac, bc, cz i
	var ex, aE, cA, cB, aF, ey, aG, cC, cD, aH, ez, aI, cE, cF, cG, aJ i
	var eA, cH, G, h, k, eB, bd, bC, eC, cI, cJ, cK, bD, bE, be, ad i
	var ae, bf, cL, eD, cM, af, bF, bG, cN, cO, cP, cQ, cR, cS, cT, cU i
	var eE, eF, bg, eG, H, eH, K, Q, L, ag, y, bh, cV, eI, aK, cW i
	var cX, aL, eJ, aM, cY, cZ, aN, eK, aO, c0, c1, c2, aP, eL, c3, N i
	var l, n, eM, bi, bH, eN, c4, c5, c6, bI, bJ, bj, ah, ai, bk, c7 i
	var eO, c8, aj, bK, bL, c9, da, db, dc, dd, de, df, dg, eP, ak, z i
	var bl, dh, eQ, aQ, di, dj, aR, eR, aS, dk, dl, aT, eS, aU, dm, dn i
	var do, aV, eT, dp, O, o, q, eU, bm, bM, eV, dq, dr, ds, bN, bO i
	var bn, al, am, bo, dt, eW, du, an, bP, bQ, dv, dw, dx, dy, dz, dA i
	var dB, dC, eX, eY, eZ, A, ao, bp, dD, e0, aW, dE, dF, aX, e1, aY i
	var dG, dH, aZ, e2, a0, dI, dJ, dK, a1, e3, dL, P, r, s, e4, bq i
	var bR, e5, dM, dN, dO, bS, bT, br, ap, aq, bs, dP, e6, dQ, a2, dR i
	var dS, bU, dT, R, e7, dU, e8, e9, fa, fb, fc, dV, dW, bV, fd, fe i
	var ff, fg, fh, bt, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft i
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ i
	var fK, fL, fM, fN, fO, fP, fQ, fR, fS i
	var fT, fU, fV, fW, fX, fY, dX, fZ, f0, f1, f2, f3 j
	_, _, _, _, _, _, _ = eh, eG, fd, fg, fj, fm, fr
	dY = m.G0
	c = dY - 224
	m.G0 = c
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	dZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if dZ < 0 {
		goto R
	}
	d0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = d0
	fT = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = fT
S:
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 0, 4)))
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 4, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(d5)), 0, 4)))
	d6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(ar)), 19, 1))))
	if d6 < 0 {
		goto T
	}
	d7 = *I(p.Add(a, base.MemoryEA(m, v(u(ar+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = d7
	fU = *J(p.Add(a, base.MemoryEA(m, v(u(ar+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = fU
U:
	eb = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if eb < 0 {
		goto V
	}
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = ec
	fV = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = fV
W:
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	eh = base.B2i32(a3 < 0)
	if a3 < 0 {
		goto X
	}
	C = c + 24
Y:
	ei = *I(p.Add(a, v(u(c))+28))
	if a3 < 0 {
		goto Z
	}
	D = a3
aa:
	T = C + D
	if D < 8 {
		goto o
	}
	U = D
	t = C
ab:
	a4 = U + -7
	bX = 0
	if t&3 == bX {
		goto B
	}
	if a4 == 0 {
		goto B
	}
	ej = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if ej != 105 {
		goto ac
	}
	V = t
	W = a4
i:
	a7 = V
	b9 = W
ad:
	ep = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 1))))
	if ep != 105 {
		goto ae
	}
	X = a7
af:
	if X == 0 {
		goto o
	}
	fW = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	if fW == 6874014074445718121 {
		goto ag
	}
	cb = X + 1
	cc = T - cb
	if 8 <= cc {
		U = cc
		t = cb
		goto ab
	}
o:
	if D < 6 {
		goto a
	}
	Y = D
	w = C
ah:
	a8 = Y + -5
	cd = 0
	if w&3 == cd {
		goto C
	}
	if a8 == 0 {
		goto C
	}
	eq = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if eq != 97 {
		goto ai
	}
	Z = w
	aa = a8
j:
	bb = Z
	cp = aa
aj:
	ew = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 1))))
	if ew != 97 {
		goto ak
	}
	ab = bb
al:
	if ab == 0 {
		goto p
	}
	bA = ab
	bB = 11158701
	cr = 6
am:
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 1))))
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 1))))
	if cs != ct {
		goto an
	}
	cu = 1
	cv = cr + -1
	if cv != 0 {
		bA = bA + cu
		bB = bB + cu
		cr = cv
		goto am
	}
	cw = 0
ao:
	if cw == 0 {
		goto ap
	}
	cx = ab + 1
	cy = T - cx
	if 6 <= cy {
		Y = cy
		w = cx
		goto ah
	}
p:
	if D == 6 {
		goto a
	}
	x = C
	ac = D
aq:
	bc = ac + -6
	cz = 0
	if x&3 == cz {
		goto D
	}
	if bc == 0 {
		goto D
	}
	ex = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if ex != 100 {
		goto ar
	}
	ad = x
	ae = bc
k:
	bf = ad
	cL = ae
as:
	eD = i(*B(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 1))))
	if eD != 100 {
		goto at
	}
	af = bf
au:
	if af == 0 {
		goto a
	}
	bF = af
	bG = 11158708
	cN = 7
av:
	cO = i(*B(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 1))))
	cP = i(*B(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 1))))
	if cO != cP {
		goto aw
	}
	cQ = 1
	cR = cN + -1
	if cR != 0 {
		bF = bF + cQ
		bG = bG + cQ
		cN = cR
		goto av
	}
	cS = 0
ax:
	if cS == 0 {
		goto ay
	}
	cT = af + 1
	cU = T - cT
	if 7 <= cU {
		x = cT
		ac = cU
		goto aq
	}
a:
	fK = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < fK {
		goto az
	}
	fL = *I(p.Add(a, v(u(c))+24))
	fM = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, fL, fM&2147483647)
	a = m.M
az:
	fN = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if -1 < fN {
		goto aA
	}
	fO = *I(p.Add(a, v(u(c))+40))
	fP = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, fO, fP&2147483647)
	a = m.M
aA:
	fQ = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < fQ {
		goto aB
	}
	fR = *I(p.Add(a, v(u(c))+8))
	fS = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, fR, fS&2147483647)
	a = m.M
aB:
	m.G0 = c + 224
	return
R:
	d1 = *I(p.Add(a, u(l1)))
	d2 = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, c+8, d1, d2)
	a = m.M
	d3 = m.ExcPending
	if d3 == 0 {
		goto S
	}
aC:
	return
aD:
	fG = i(*S(p.Add(a, base.MemoryEA(m, v(u(R)), 11, 1))))
	if -1 < fG {
		goto aE
	}
	fH = *I(p.Add(a, u(R)))
	fI = *I(p.Add(a, v(u(R))+8))
	Fn9018(m, fH, fI&2147483647)
	a = m.M
aE:
	fJ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 36, 4)))
	if u(fJ) <= u(dU) {
		goto a
	}
	*I(p.Add(a, v(u(L))+36)) = dU
	goto a
E:
	fC = i(m.ExcTag)
	f3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fD = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < fD {
		goto aF
	}
	fE = *I(p.Add(a, v(u(c))+8))
	fF = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, fE, fF&2147483647)
	a = m.M
aF:
	{
		m.ExcTag = u(fC)
		m.ExcVals[0] = v(f3)
		m.ExcPending = 1
	}
	goto aC
T:
	d8 = *I(p.Add(a, v(u(ar))+8))
	d9 = *I(p.Add(a, v(u(ar))+12))
	Fn7948(m, c+40, d8, d9)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto E
	}
	goto U
F:
	fy = i(m.ExcTag)
	f2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fz = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 51, 1))))
	if -1 < fz {
		goto aG
	}
	fA = *I(p.Add(a, v(u(c))+40))
	fB = *I(p.Add(a, v(u(c))+48))
	Fn9018(m, fA, fB&2147483647)
	a = m.M
aG:
	{
		m.ExcTag = u(fy)
		m.ExcVals[0] = v(f2)
		m.ExcPending = 1
	}
	goto E
V:
	ed = *I(p.Add(a, v(u(c))+8))
	ee = *I(p.Add(a, v(u(c))+12))
	Fn7948(m, c+24, ed, ee)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto F
	}
	goto W
X:
	C = eg
	goto Y
Z:
	D = ei
	goto aa
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 4))) = c + 40
	Fn55108(m, c+56, d4+144, c+40, c+208)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto b
	}
	eF = *I(p.Add(a, v(u(c))+24))
	bg = i(*S(p.Add(a, v(u(c))+35)))
	eG = base.B2i32(bg < 0)
	if bg < 0 {
		goto aH
	}
	H = c + 24
aI:
	eH = *I(p.Add(a, v(u(c))+28))
	if bg < 0 {
		goto aJ
	}
	K = bg
aK:
	Q = H + K
	L = *I(p.Add(a, v(u(c))+56))
	if K < 6 {
		goto G
	}
	ag = K
	y = H
aL:
	bh = ag + -5
	cV = 0
	if y&3 == cV {
		goto H
	}
	if bh == 0 {
		goto H
	}
	eI = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if eI != 97 {
		goto aM
	}
	ah = y
	ai = bh
l:
	bk = ah
	c7 = ai
aN:
	eO = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 1))))
	if eO != 97 {
		goto aO
	}
	aj = bk
aP:
	if aj == 0 {
		goto r
	}
	bK = aj
	bL = 11158701
	c9 = 6
aQ:
	da = i(*B(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 1))))
	db = i(*B(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 1))))
	if da != db {
		goto aR
	}
	dc = 1
	dd = c9 + -1
	if dd != 0 {
		bK = bK + dc
		bL = bL + dc
		c9 = dd
		goto aQ
	}
	de = 0
aS:
	if de == 0 {
		goto aT
	}
	df = aj + 1
	dg = Q - df
	if 6 <= dg {
		ag = dg
		y = df
		goto aL
	}
r:
	if K == 6 {
		goto G
	}
	ak = K
	z = H
aU:
	bl = ak + -6
	dh = 0
	if z&3 == dh {
		goto I
	}
	if bl == 0 {
		goto I
	}
	eQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if eQ != 100 {
		goto aV
	}
	al = z
	am = bl
m:
	bo = al
	dt = am
aW:
	eW = i(*B(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 1))))
	if eW != 100 {
		goto aX
	}
	an = bo
aY:
	if an == 0 {
		goto s
	}
	bP = an
	bQ = 11158708
	dv = 7
aZ:
	dw = i(*B(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 1))))
	dx = i(*B(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 1))))
	if dw != dx {
		goto a0
	}
	dy = 1
	dz = dv + -1
	if dz != 0 {
		bP = bP + dy
		bQ = bQ + dy
		dv = dz
		goto aZ
	}
	dA = 0
a1:
	if dA == 0 {
		goto a2
	}
	dB = an + 1
	dC = Q - dB
	if 7 <= dC {
		ak = dC
		z = dB
		goto aU
	}
s:
	eZ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 28, 4)))
	*I(p.Add(a, v(u(L))+28)) = eZ + 1
	if K < 8 {
		goto t
	}
	A = H
	ao = K
a3:
	bp = ao + -7
	dD = 0
	if A&3 == dD {
		goto J
	}
	if bp == 0 {
		goto J
	}
	e0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if e0 != 105 {
		goto a4
	}
	ap = A
	aq = bp
n:
	bs = ap
	dP = aq
a5:
	e6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 1))))
	if e6 != 105 {
		goto a6
	}
	a2 = bs
a7:
	if a2 == 0 {
		goto t
	}
	fX = *J(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 8)))
	if fX == 6874014074445718121 {
		bU = a2
		goto a8
	}
	dR = a2 + 1
	dS = Q - dR
	if 7 < dS {
		A = dR
		ao = dS
		goto a3
	}
t:
	bU = Q
a8:
	if bU == Q {
		goto a9
	}
	dT = bU - H + 8
ba:
	R = Fn7955(m, c+208, c+24, dT, -1, c+223)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto K
	}
	dU = Fn7975(m, R, 0, 10)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto bb
	}
	goto aD
ag:
	if X == T {
		goto o
	}
	if X-C != -1 {
		goto q
	}
	goto o
u:
	X = 0
	goto af
c:
	if E == 0 {
		goto u
	}
	en = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if en == 105 {
		bw = d
		a6 = e
		goto L
	}
	if u(e) < 4 {
		bw = d
		a6 = e
		goto L
	}
	a5 = d
	bu = e
bc:
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	b6 = eo ^ 1768515945
	b7 = -2139062144
	if (16843008-b6|b6)&b7 != b7 {
		V = a5
		W = bu
		goto i
	}
	b8 = a5 + 4
	bv = bu + -4
	if 3 < u(bv) {
		a5 = b8
		bu = bv
		goto bc
	}
	bw = b8
	a6 = bv
L:
	if a6 == 0 {
		goto u
	}
	V = bw
	W = a6
	goto i
B:
	E = base.B2i32(a4 != bX)
	d = t
	e = a4
	goto c
ac:
	as = U + -8
	bY = 0
	bZ = base.B2i32(as != bY)
	at = t + 1
	if at&3 == bY {
		E = bZ
		d = at
		e = as
		goto c
	}
	if as == 0 {
		E = bZ
		d = at
		e = as
		goto c
	}
	ek = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	if ek == 105 {
		V = at
		W = as
		goto i
	}
	au = U + -9
	b0 = 0
	b1 = base.B2i32(au != b0)
	av = t + 2
	if av&3 == b0 {
		E = b1
		d = av
		e = au
		goto c
	}
	if au == 0 {
		E = b1
		d = av
		e = au
		goto c
	}
	el = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if el == 105 {
		V = av
		W = au
		goto i
	}
	aw = U + -10
	b2 = 0
	b3 = base.B2i32(aw != b2)
	b4 = 3
	ax = t + b4
	if ax&b4 == b2 {
		E = b3
		d = ax
		e = aw
		goto c
	}
	if aw == 0 {
		E = b3
		d = ax
		e = aw
		goto c
	}
	em = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	if em == 105 {
		V = ax
		W = aw
		goto i
	}
	b5 = U + -11
	E = base.B2i32(b5 != 0)
	d = t + 4
	e = b5
	goto c
ae:
	ca = b9 + -1
	if ca != 0 {
		a7 = a7 + 1
		b9 = ca
		goto ad
	}
	goto u
ap:
	if ab == T {
		goto p
	}
	if ab-C != -1 {
		goto q
	}
	goto p
v:
	ab = 0
	goto al
d:
	if F == 0 {
		goto v
	}
	eu = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if eu == 97 {
		bz = f
		ba = g
		goto M
	}
	if u(g) < 4 {
		bz = f
		ba = g
		goto M
	}
	a9 = f
	bx = g
bd:
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	cm = ev ^ 1633771873
	cn = -2139062144
	if (16843008-cm|cm)&cn != cn {
		Z = a9
		aa = bx
		goto j
	}
	co = a9 + 4
	by = bx + -4
	if 3 < u(by) {
		a9 = co
		bx = by
		goto bd
	}
	bz = co
	ba = by
M:
	if ba == 0 {
		goto v
	}
	Z = bz
	aa = ba
	goto j
C:
	F = base.B2i32(a8 != cd)
	f = w
	g = a8
	goto d
ai:
	ay = Y + -6
	ce = 0
	cf = base.B2i32(ay != ce)
	az = w + 1
	if az&3 == ce {
		F = cf
		f = az
		g = ay
		goto d
	}
	if ay == 0 {
		F = cf
		f = az
		g = ay
		goto d
	}
	er = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if er == 97 {
		Z = az
		aa = ay
		goto j
	}
	aA = Y + -7
	cg = 0
	ch = base.B2i32(aA != cg)
	aB = w + 2
	if aB&3 == cg {
		F = ch
		f = aB
		g = aA
		goto d
	}
	if aA == 0 {
		F = ch
		f = aB
		g = aA
		goto d
	}
	es = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	if es == 97 {
		Z = aB
		aa = aA
		goto j
	}
	aC = Y + -8
	ci = 0
	cj = base.B2i32(aC != ci)
	ck = 3
	aD = w + ck
	if aD&ck == ci {
		F = cj
		f = aD
		g = aC
		goto d
	}
	if aC == 0 {
		F = cj
		f = aD
		g = aC
		goto d
	}
	et = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))))
	if et == 97 {
		Z = aD
		aa = aC
		goto j
	}
	cl = Y + -9
	F = base.B2i32(cl != 0)
	f = w + 4
	g = cl
	goto d
ak:
	cq = cp + -1
	if cq != 0 {
		bb = bb + 1
		cp = cq
		goto aj
	}
	goto v
an:
	cw = cs - ct
	goto ao
ay:
	if af == T {
		goto a
	}
	if af-C == -1 {
		goto a
	}
	goto q
w:
	af = 0
	goto au
e:
	if G == 0 {
		goto w
	}
	eB = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if eB == 100 {
		bE = h
		be = k
		goto N
	}
	if u(k) < 4 {
		bE = h
		be = k
		goto N
	}
	bd = h
	bC = k
be:
	eC = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4)))
	cI = eC ^ 1684300900
	cJ = -2139062144
	if (16843008-cI|cI)&cJ != cJ {
		ad = bd
		ae = bC
		goto k
	}
	cK = bd + 4
	bD = bC + -4
	if 3 < u(bD) {
		bd = cK
		bC = bD
		goto be
	}
	bE = cK
	be = bD
N:
	if be == 0 {
		goto w
	}
	ad = bE
	ae = be
	goto k
D:
	G = base.B2i32(bc != cz)
	h = x
	k = bc
	goto e
ar:
	aE = ac + -7
	cA = 0
	cB = base.B2i32(aE != cA)
	aF = x + 1
	if aF&3 == cA {
		G = cB
		h = aF
		k = aE
		goto e
	}
	if aE == 0 {
		G = cB
		h = aF
		k = aE
		goto e
	}
	ey = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 1))))
	if ey == 100 {
		ad = aF
		ae = aE
		goto k
	}
	aG = ac + -8
	cC = 0
	cD = base.B2i32(aG != cC)
	aH = x + 2
	if aH&3 == cC {
		G = cD
		h = aH
		k = aG
		goto e
	}
	if aG == 0 {
		G = cD
		h = aH
		k = aG
		goto e
	}
	ez = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	if ez == 100 {
		ad = aH
		ae = aG
		goto k
	}
	aI = ac + -9
	cE = 0
	cF = base.B2i32(aI != cE)
	cG = 3
	aJ = x + cG
	if aJ&cG == cE {
		G = cF
		h = aJ
		k = aI
		goto e
	}
	if aI == 0 {
		G = cF
		h = aJ
		k = aI
		goto e
	}
	eA = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 1))))
	if eA == 100 {
		ad = aJ
		ae = aI
		goto k
	}
	cH = ac + -10
	G = base.B2i32(cH != 0)
	h = x + 4
	k = cH
	goto e
at:
	cM = cL + -1
	if cM != 0 {
		bf = bf + 1
		cL = cM
		goto as
	}
	goto w
aw:
	cS = cO - cP
	goto ax
b:
	fu = i(m.ExcTag)
	f1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fv = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < fv {
		goto bf
	}
	fw = *I(p.Add(a, v(u(c))+24))
	fx = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, fw, fx&2147483647)
	a = m.M
bf:
	{
		m.ExcTag = u(fu)
		m.ExcVals[0] = v(f1)
		m.ExcPending = 1
	}
	goto F
aH:
	H = eF
	goto aI
aJ:
	K = eH
	goto aK
G:
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 28, 4)))
	*I(p.Add(a, v(u(L))+28)) = eY + 1
	goto t
aT:
	if aj == Q {
		goto r
	}
	if aj-H == -1 {
		goto r
	}
	eP = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 1))) = b(eP)
	goto a
x:
	aj = 0
	goto aP
f:
	if N == 0 {
		goto x
	}
	eM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if eM == 97 {
		bJ = l
		bj = n
		goto O
	}
	if u(n) < 4 {
		bJ = l
		bj = n
		goto O
	}
	bi = l
	bH = n
bg:
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	c4 = eN ^ 1633771873
	c5 = -2139062144
	if (16843008-c4|c4)&c5 != c5 {
		ah = bi
		ai = bH
		goto l
	}
	c6 = bi + 4
	bI = bH + -4
	if 3 < u(bI) {
		bi = c6
		bH = bI
		goto bg
	}
	bJ = c6
	bj = bI
O:
	if bj == 0 {
		goto x
	}
	ah = bJ
	ai = bj
	goto l
H:
	N = base.B2i32(bh != cV)
	l = y
	n = bh
	goto f
aM:
	aK = ag + -6
	cW = 0
	cX = base.B2i32(aK != cW)
	aL = y + 1
	if aL&3 == cW {
		N = cX
		l = aL
		n = aK
		goto f
	}
	if aK == 0 {
		N = cX
		l = aL
		n = aK
		goto f
	}
	eJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))))
	if eJ == 97 {
		ah = aL
		ai = aK
		goto l
	}
	aM = ag + -7
	cY = 0
	cZ = base.B2i32(aM != cY)
	aN = y + 2
	if aN&3 == cY {
		N = cZ
		l = aN
		n = aM
		goto f
	}
	if aM == 0 {
		N = cZ
		l = aN
		n = aM
		goto f
	}
	eK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 1))))
	if eK == 97 {
		ah = aN
		ai = aM
		goto l
	}
	aO = ag + -8
	c0 = 0
	c1 = base.B2i32(aO != c0)
	c2 = 3
	aP = y + c2
	if aP&c2 == c0 {
		N = c1
		l = aP
		n = aO
		goto f
	}
	if aO == 0 {
		N = c1
		l = aP
		n = aO
		goto f
	}
	eL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	if eL == 97 {
		ah = aP
		ai = aO
		goto l
	}
	c3 = ag + -9
	N = base.B2i32(c3 != 0)
	l = y + 4
	n = c3
	goto f
aO:
	c8 = c7 + -1
	if c8 != 0 {
		bk = bk + 1
		c7 = c8
		goto aN
	}
	goto x
aR:
	de = da - db
	goto aS
a2:
	if an == Q {
		goto s
	}
	if an-H == -1 {
		goto s
	}
	eX = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 33, 1))) = b(eX)
	goto a
y:
	an = 0
	goto aY
g:
	if O == 0 {
		goto y
	}
	eU = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if eU == 100 {
		bO = o
		bn = q
		goto P
	}
	if u(q) < 4 {
		bO = o
		bn = q
		goto P
	}
	bm = o
	bM = q
bh:
	eV = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 4)))
	dq = eV ^ 1684300900
	dr = -2139062144
	if (16843008-dq|dq)&dr != dr {
		al = bm
		am = bM
		goto m
	}
	ds = bm + 4
	bN = bM + -4
	if 3 < u(bN) {
		bm = ds
		bM = bN
		goto bh
	}
	bO = ds
	bn = bN
P:
	if bn == 0 {
		goto y
	}
	al = bO
	am = bn
	goto m
I:
	O = base.B2i32(bl != dh)
	o = z
	q = bl
	goto g
aV:
	aQ = ak + -7
	di = 0
	dj = base.B2i32(aQ != di)
	aR = z + 1
	if aR&3 == di {
		O = dj
		o = aR
		q = aQ
		goto g
	}
	if aQ == 0 {
		O = dj
		o = aR
		q = aQ
		goto g
	}
	eR = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 1))))
	if eR == 100 {
		al = aR
		am = aQ
		goto m
	}
	aS = ak + -8
	dk = 0
	dl = base.B2i32(aS != dk)
	aT = z + 2
	if aT&3 == dk {
		O = dl
		o = aT
		q = aS
		goto g
	}
	if aS == 0 {
		O = dl
		o = aT
		q = aS
		goto g
	}
	eS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 1))))
	if eS == 100 {
		al = aT
		am = aS
		goto m
	}
	aU = ak + -9
	dm = 0
	dn = base.B2i32(aU != dm)
	do = 3
	aV = z + do
	if aV&do == dm {
		O = dn
		o = aV
		q = aU
		goto g
	}
	if aU == 0 {
		O = dn
		o = aV
		q = aU
		goto g
	}
	eT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 1))))
	if eT == 100 {
		al = aV
		am = aU
		goto m
	}
	dp = ak + -10
	O = base.B2i32(dp != 0)
	o = z + 4
	q = dp
	goto g
aX:
	du = dt + -1
	if du != 0 {
		bo = bo + 1
		dt = du
		goto aW
	}
	goto y
a0:
	dA = dw - dx
	goto a1
z:
	a2 = 0
	goto a7
h:
	if P == 0 {
		goto z
	}
	e4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if e4 == 105 {
		bT = r
		br = s
		goto Q
	}
	if u(s) < 4 {
		bT = r
		br = s
		goto Q
	}
	bq = r
	bR = s
bi:
	e5 = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4)))
	dM = e5 ^ 1768515945
	dN = -2139062144
	if (16843008-dM|dM)&dN != dN {
		ap = bq
		aq = bR
		goto n
	}
	dO = bq + 4
	bS = bR + -4
	if 3 < u(bS) {
		bq = dO
		bR = bS
		goto bi
	}
	bT = dO
	br = bS
Q:
	if br == 0 {
		goto z
	}
	ap = bT
	aq = br
	goto n
J:
	P = base.B2i32(bp != dD)
	r = A
	s = bp
	goto h
a4:
	aW = ao + -8
	dE = 0
	dF = base.B2i32(aW != dE)
	aX = A + 1
	if aX&3 == dE {
		P = dF
		r = aX
		s = aW
		goto h
	}
	if aW == 0 {
		P = dF
		r = aX
		s = aW
		goto h
	}
	e1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 1))))
	if e1 == 105 {
		ap = aX
		aq = aW
		goto n
	}
	aY = ao + -9
	dG = 0
	dH = base.B2i32(aY != dG)
	aZ = A + 2
	if aZ&3 == dG {
		P = dH
		r = aZ
		s = aY
		goto h
	}
	if aY == 0 {
		P = dH
		r = aZ
		s = aY
		goto h
	}
	e2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 1))))
	if e2 == 105 {
		ap = aZ
		aq = aY
		goto n
	}
	a0 = ao + -10
	dI = 0
	dJ = base.B2i32(a0 != dI)
	dK = 3
	a1 = A + dK
	if a1&dK == dI {
		P = dJ
		r = a1
		s = a0
		goto h
	}
	if a0 == 0 {
		P = dJ
		r = a1
		s = a0
		goto h
	}
	e3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 1))))
	if e3 == 105 {
		ap = a1
		aq = a0
		goto n
	}
	dL = ao + -11
	P = base.B2i32(dL != 0)
	r = A + 4
	s = dL
	goto h
a6:
	dQ = dP + -1
	if dQ != 0 {
		bs = bs + 1
		dP = dQ
		goto a5
	}
	goto z
K:
	dV = i(m.ExcTag)
	dX = j(m.ExcVals[0])
	m.ExcPending = 0
	if dV == 0 {
		goto bj
	}
	m.ExcPending = 1
	goto b
a9:
	dT = 7
	goto ba
bb:
	e9 = i(m.ExcTag)
	fY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fa = i(*S(p.Add(a, base.MemoryEA(m, v(u(R)), 11, 1))))
	if -1 < fa {
		goto bk
	}
	fb = *I(p.Add(a, u(R)))
	fc = *I(p.Add(a, v(u(R))+8))
	Fn9018(m, fb, fc&2147483647)
	a = m.M
bk:
	{
		m.ExcTag = u(e9)
		m.ExcVals[0] = v(fY)
		m.ExcPending = 1
	}
	goto K
bj:
	dW = i(dX)
	m.G0 = c
	bV = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(bV)), 4, 4))) = 11158540
	*I(p.Add(a, u(bV))) = 0
	fd = Fn9026(m, dW)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto b
	}
	ff = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 8, 4)))
	if ff != 1 {
		goto bl
	}
	fg = Fn9042(m, dW)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto b
	}
	bt = Fn52838(m, c+56, 1, 13582)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4))) = 11150416
	fj = Fn9639(m, bt+4, 11158692, 8)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto bm
	}
	fr = Fn59015(m, bt)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto b
	}
	goto a
bl:
	{
		m.ExcTag = u(dV)
		m.ExcVals[0] = v(dX)
		m.ExcPending = 1
	}
	goto b
A:
	fo = i(m.ExcTag)
	f0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto bn
	}
	{
		m.ExcTag = u(fo)
		m.ExcVals[0] = v(f0)
		m.ExcPending = 1
	}
	goto b
bm:
	fl = i(m.ExcTag)
	fZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fm = Fn59015(m, bt)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto A
	}
	{
		m.ExcTag = u(fl)
		m.ExcVals[0] = v(fZ)
		m.ExcPending = 1
	}
	goto A
bn:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55666(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32, l5 int32) int32 {
	a := m.M
	var D, aK, c, d, E, aL, aM, T, aN, V, W, aO, f, X, aP, aQ i
	var aR, Y, aS, aT, aU, aV, e, aW, aX, s, aY, Z, aZ, aa, a0, a1 i
	var a2, a3, a4, a5, a6, t, a7, ab, a8, ac, a9, ba, bb, bc, bd, be i
	var ad, w, ae, bf, af, x, F, bg, bh, ag, bi, ah, ai, bj, q, bk i
	var bl, l, G, H, bm, bn, aj, bo, ak, al, bp, n, bq, br, bs, bt i
	var am, K, an, y, bu, bv, bw, ao, bx, by, bz, ap, bA, bB, bC, bD i
	var aq, bE, bF, bG, bH, ar, bI, bJ, bK, bL, bM, L, h, bN, as, bO i
	var z, N, O, at, au, bP, bQ, bR, bS, r, av, bT, aw, bU, ax, bV i
	var bW, bX, ay, bY, bZ, b0, b1, az, b2, b3, aA, b4, aB, P, b5, b6 i
	var b7, b8, aC, b9, ca, aD, cb, cc, cd, ce, cf, cg, A, ch, ci, C i
	var cj, aE, ck, aF, cl, cm, cn, co, cp, g, cq, cr, cs, ct, cu, cv i
	var cw, cx, cy, cz, cA, cB, cC, o, cD, cE, cF, Q i
	var cG, cH, aG, R, aH, aI, aJ, cI, cJ, cK, cL j
	_, _, _, _, _, _, _, _, _, _, _ = aU, aY, a0, a2, a7, a9, bQ, cj, cl, co, cy
	D = 0
	aK = m.G0
	c = aK - 224
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6952, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	switch aL + -2 {
	case 0, 1:
		goto t
	case 2:
		goto u
	default:
		f = D
	}
e:
	if f != 0 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 37287
	X = 3863
	Fn52178(m, X, 0, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto f
	}
	Q = X
i:
	m.G0 = c + 224
	return Q
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 8))) = 0
	Fn55634(m, f, c+208)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if 1 < u(aR+-5) {
		goto w
	}
	Y = 0
	*I(p.Add(a, v(u(c))+204)) = Y
	*I(p.Add(a, v(u(c))+200)) = Y
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 12, 4)))
	aU = m.T0[aT].(func(*base.Module, i, i, i) i)(m, l5, c+204, c+200)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	e = Fn9646(m, c+188, 1547609)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, v(u(c))+208))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 219, 1))))
	aY = base.B2i32(s < 0)
	if s < 0 {
		goto x
	}
	Z = c + 208
y:
	aZ = *I(p.Add(a, v(u(c))+212))
	if s < 0 {
		goto z
	}
	aa = s
A:
	a0 = Fn7953(m, e, Z, aa)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		g = e
		goto b
	}
	a2 = Fn7953(m, e, 1548150, 11)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		g = e
		goto b
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 4)))
	Fn7985(m, c+32, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		g = e
		goto b
	}
	a6 = *I(p.Add(a, v(u(c))+32))
	t = i(*S(p.Add(a, v(u(c))+43)))
	a7 = base.B2i32(t < 0)
	if t < 0 {
		goto B
	}
	ab = c + 32
C:
	a8 = *I(p.Add(a, v(u(c))+36))
	if t < 0 {
		goto D
	}
	ac = t
E:
	a9 = Fn7953(m, e, ab, ac)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto F
	}
	ce = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < ce {
		goto G
	}
	cf = *I(p.Add(a, v(u(c))+32))
	cg = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, cf, cg&2147483647)
	a = m.M
G:
	A = Fn52838(m, c+32, 3, 13793)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		g = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 11150376
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	cj = base.B2i32(C < 0)
	if C < 0 {
		goto H
	}
	aE = e
I:
	ck = *I(p.Add(a, v(u(e))+4))
	if C < 0 {
		goto J
	}
	aF = C
K:
	cl = Fn9639(m, A+4, aE, aF)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto L
	}
	cy = Fn59015(m, A)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto f
	}
	cA = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < cA {
		goto j
	}
	cB = *I(p.Add(a, u(e)))
	cC = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, cB, cC&2147483647)
	a = m.M
j:
	o = 0
d:
	cD = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 219, 1))))
	if -1 < cD {
		Q = o
		goto i
	}
	cE = *I(p.Add(a, v(u(c))+208))
	cF = *I(p.Add(a, v(u(c))+216))
	Fn9018(m, cE, cF&2147483647)
	a = m.M
	Q = o
	goto i
k:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(W+E<<2)), 0, 4)))
	f = aO
	goto e
u:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 316, 4)))
	V = *I(p.Add(a, v(u(d))+312))
	if u((aN-V)>>2) <= u(E) {
		f = D
		goto e
	}
	W = V
	goto k
t:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	T = *I(p.Add(a, v(u(d))+96))
	if u(E) < u((aM-T)>>2) {
		W = T
		goto k
	}
	f = D
	goto e
f:
	return 0
a:
	cu = i(m.ExcTag)
	cL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cv = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 219, 1))))
	if -1 < cv {
		goto M
	}
	cw = *I(p.Add(a, v(u(c))+208))
	cx = *I(p.Add(a, v(u(c))+216))
	Fn9018(m, cw, cx&2147483647)
	a = m.M
M:
	{
		m.ExcTag = u(cu)
		m.ExcVals[0] = v(cL)
		m.ExcPending = 1
	}
	goto f
b:
	cq = i(m.ExcTag)
	cK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cr = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < cr {
		goto N
	}
	cs = *I(p.Add(a, u(g)))
	ct = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, cs, ct&2147483647)
	a = m.M
N:
	{
		m.ExcTag = u(cq)
		m.ExcVals[0] = v(cK)
		m.ExcPending = 1
	}
	goto a
w:
	ad = base.B2i32(l2 == 0)
	w = *I(p.Add(a, v(u(d))+68))
	ae = ad & base.B2i32(w == 3)
	if w != 4 {
		af = 0
		goto O
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4)))
	af = ad & base.B2i32(bf == 0)
O:
	if ae == 0 {
		goto P
	}
	cH = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if v(l3) <= v(cH) {
		goto c
	}
	x = *I(p.Add(a, v(u(l1))+32))
	F = 0
	bg = *I(p.Add(a, v(u(d))+68))
	switch bg + -2 {
	case 0, 1:
		goto Q
	case 2:
		goto R
	default:
		q = F
	}
g:
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8)))
	if v(l3) <= v(aG) {
		goto c
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	bl = *I(p.Add(a, v(u(d))+96))
	R = l3
	l = x + 1
	aH = aG
	G = q + 24
S:
	if u((bk-bl)>>2) <= u(l) {
		goto l
	}
	H = 0
	bm = *I(p.Add(a, v(u(d))+68))
	switch bm + -2 {
	case 0, 1:
		goto T
	case 2:
		goto U
	default:
		n = H
	}
h:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	if bq != br {
		goto l
	}
	aI = R - aH
	aJ = *J(p.Add(a, v(u(n))+24))
	if v(aJ) < v(aI) {
		R = aI
		l = l + 1
		aH = aJ
		G = n + 24
		goto S
	}
c:
	am = 105
V:
	K = l0 + 180
	an = *I(p.Add(a, v(u(l1))+28))
	if an != -1 {
		ar = an
		goto m
	}
	*I(p.Add(a, v(u(c))+44)) = 9916788
	*I(p.Add(a, v(u(c))+40)) = 23477
	y = Fn55588(m, l0, l1, f, am, 1, c+32)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto n
	}
	if y == 0 {
		goto W
	}
	bv = *I(p.Add(a, v(u(c))+208))
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 219, 1))))
	if bw < 0 {
		goto X
	}
	ao = c + 208
Y:
	Fn55461(m, K, y, ao)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto n
	}
	ca = *I(p.Add(a, v(u(c))+44))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 4, 4)))
	if aD == 0 {
		o = y
		goto d
	}
	cb = *I(p.Add(a, v(u(c))+32))
	m.T0[aD].(func(*base.Module, i))(m, cb)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto Z
	}
	o = y
	goto d
x:
	Z = aX
	goto y
z:
	aa = aZ
	goto A
F:
	bb = i(m.ExcTag)
	cG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < bc {
		goto aa
	}
	bd = *I(p.Add(a, v(u(c))+32))
	be = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, bd, be&2147483647)
	a = m.M
aa:
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(cG)
		m.ExcPending = 1
	}
	g = e
	goto b
B:
	ab = a6
	goto C
D:
	ac = a8
	goto E
l:
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = R
	goto c
P:
	if u(w+-3) < 2 {
		goto c
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 4)))
	if bs == -1 {
		goto c
	}
	bt = i(*B(p.Add(a, v(u(f))+45)))
	if bt != 0 {
		goto c
	}
	am = 104
	goto V
o:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+x<<2)), 0, 4)))
	q = bj
	goto g
R:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 316, 4)))
	ah = *I(p.Add(a, v(u(d))+312))
	if u((bi-ah)>>2) <= u(x) {
		q = F
		goto g
	}
	ai = ah
	goto o
Q:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	ag = *I(p.Add(a, v(u(d))+96))
	if u(x) < u((bh-ag)>>2) {
		ai = ag
		goto o
	}
	q = F
	goto g
p:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(al+l<<2)), 0, 4)))
	n = bp
	goto h
U:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 316, 4)))
	ak = *I(p.Add(a, v(u(d))+312))
	if u((bo-ak)>>2) <= u(l) {
		n = H
		goto h
	}
	al = ak
	goto p
T:
	bn = *I(p.Add(a, v(u(d))+100))
	aj = *I(p.Add(a, v(u(d))+96))
	if u(l) < u((bn-aj)>>2) {
		al = aj
		goto p
	}
	n = H
	goto h
m:
	bI = Fn57616(m, 0, ar, l2)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto ab
	}
	if bI != 0 {
		goto ac
	}
	bK = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 219, 1))))
	bL = *I(p.Add(a, v(u(c))+208))
	bM = m.G4
	L = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 0, 4)))
	h = c + 32
	bN = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(bN)
	as = L + -120
	if 89 < u(as) {
		goto ad
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(as<<2)), 11141184, 4)))
	z = h
	N = bO
	O = 127
ae:
	if O == 0 {
		goto af
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(at)
	au = 1
	if at != 0 {
		z = z + au
		N = N + au
		O = O + -1
		goto ae
	}
q:
	bR = i(*B(p.Add(a, u(h))))
	if bR == 0 {
		goto ag
	}
	bS = Fn9471(m, h, 276951)
	a = m.M
	if bS != 0 {
		goto r
	}
ag:
	r = 0
ah:
	av = h + r
	if 127 == r {
		goto ai
	}
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[41]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))) = b(bT)
	aw = r + 1
	if aw != 14 {
		r = aw
		goto ah
	}
r:
	*I(p.Add(a, v(u(c))+24)) = h
	*I(p.Add(a, v(u(c))+20)) = L
	if bK < 0 {
		goto aj
	}
	ax = c + 208
ak:
	*I(p.Add(a, v(u(c))+16)) = ax
	Fn52178(m, 1024, 0, c+16)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *I(p.Add(a, v(u(c))+208))
	bX = i(*S(p.Add(a, v(u(c))+219)))
	if bX < 0 {
		goto al
	}
	ay = c + 208
am:
	Fn55461(m, K, 1024, ay)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	o = 1024
	goto d
W:
	bD = *I(p.Add(a, v(u(c))+44))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 4, 4)))
	if aq == 0 {
		goto an
	}
	bE = *I(p.Add(a, v(u(c))+32))
	m.T0[aq].(func(*base.Module, i))(m, bE)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto ao
	}
an:
	bH = *I(p.Add(a, v(u(l1))+28))
	ar = bH
	goto m
n:
	by = i(m.ExcTag)
	cI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 4, 4)))
	if ap == 0 {
		goto ap
	}
	bA = *I(p.Add(a, v(u(c))+32))
	m.T0[ap].(func(*base.Module, i))(m, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto aq
	}
ap:
	{
		m.ExcTag = u(by)
		m.ExcVals[0] = v(cI)
		m.ExcPending = 1
	}
	goto a
X:
	ao = bv
	goto Y
aq:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		g = l1
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		g = l1
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	goto a
ac:
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))))
	if bZ != 1 {
		goto s
	}
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 40, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 48, 4)))
	az = b0 | b1
	*I(p.Add(a, v(u(l5))+40)) = az
	if w == 4 {
		goto s
	}
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 52, 4)))
	*I(p.Add(a, v(u(l5))+40)) = b2 | az
s:
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 28, 4))) = b3
	aA = i(*B(p.Add(a, v(u(f))+45)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 84, 4)))
	if b4 == 0 {
		aB = aA
		goto ar
	}
	aB = ae | af | aA
ar:
	P = Fn55589(m, l0, l5, l1, l4, aB&1, l2)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	*I(p.Add(a, v(u(l1))+48)) = b6 + l4
	if P == 0 {
		goto j
	}
	b7 = *I(p.Add(a, v(u(c))+208))
	b8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 219, 1))))
	if b8 < 0 {
		goto as
	}
	aC = c + 208
at:
	Fn55461(m, K, P, aC)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	o = P
	goto d
ad:
	bQ = Fn9475(m, L, h, 128)
	a = m.M
	goto q
af:
	bP = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(bP)
	goto q
ai:
	bU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))) = b(bU)
	goto r
aj:
	ax = bL
	goto ak
al:
	ay = bW
	goto am
as:
	aC = b7
	goto at
Z:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		g = l1
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cn = i(m.ExcTag)
	cJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	co = Fn59015(m, A)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		g = e
		goto b
	}
	{
		m.ExcTag = u(cn)
		m.ExcVals[0] = v(cJ)
		m.ExcPending = 1
	}
	g = e
	goto b
H:
	aE = ci
	goto I
J:
	aF = ck
	goto K
}
func Fn56366(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aU, c, G, ad, g, ae, aV, aW, aX, aY, d, aZ, af, ag, a0, K i
	var L, ah, ai, aj, a1, a2, N, ak, a3, al, am, a4, an, a5, O, a6 i
	var a7, a8, a9, ba, ao, bb, ap, bc, aq, ar, as, at, bd, au, P, av i
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt i
	var l, bu, bv, bw, bx, aw, by, Q, bz, x, ax, bA, bB, bC, bD, ay i
	var bE, bF, bG, bH, az, R, aA, bI, aB, bJ, bK, y, bL, q, z, T i
	var bM, A, bN, bO, aC, n, bP, bQ, bR, bS, bT, bU, bV, bW, r, bX i
	var aD, bY, bZ, b0, b1, aE, b2, b3, b4, b5, o, b6, b7, b8, b9, ca i
	var cb, f, W, aF, X, s, C, cc, cd, ce, aG, Y, Z, cf, aa, cg i
	var aH, ch, ci, cj, aI, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, t i
	var cu, w, aJ, aK, ab, D, aL, cv, cw, cx, cy, cz, aM, cA, aN, e i
	var cB, cC, cD, aO, E, cE, F, cF, aP, cG, cH, cI, aQ i
	var cJ, aR, cK, ac, cL, aS, cM, cN, cO, aT, cP, cQ j
	_, _, _ = bF, bN, bR
	aU = m.G0
	c = aU - 96
	m.G0 = c
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if G == ad {
		aQ = G
		goto f
	}
	g = G
k:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 16, 4)))
	aW = *I(p.Add(a, v(u(ae))+12))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	*I(p.Add(a, v(u(l0))+124)) = (aV-aW)>>2 + aX
	aY = base.AtomicLoad32_8u(m, l0, i(85))
	if aY != 0 {
		goto l
	}
	d = *I(p.Add(a, u(g)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 88, 4)))
	if af == 0 {
		goto d
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 264, 4)))
	if ag == 0 {
		goto d
	}
	a0 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ag, i(6288), 4)))))
	if a0 == 0 {
		goto d
	}
	t = 12
c:
	Fn56364(m, l0, t)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
l:
	w = *I(p.Add(a, u(g)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	if aJ == aK {
		e = w
		goto m
	}
	ab = aJ
n:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 21, 1))))
	if cv == 5 {
		goto o
	}
	Fn53643(m, aL)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*I(p.Add(a, v(u(D))+24)) = 0
	cx = base.AtomicLoad32_8u(m, D, i(100))
	if cx != 0 {
		goto p
	}
	cy = Fn56369(m, D)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	Fn9058(m, cy)
	a = m.M
p:
	aM = ab + 4
	if aM != aK {
		ab = aM
		goto n
	}
	cA = *I(p.Add(a, v(u(w))+12))
	*I(p.Add(a, v(u(w))+16)) = cA
	aN = *I(p.Add(a, u(g)))
	if aN == 0 {
		goto g
	}
	e = aN
m:
	cB = base.AtomicLoad32_8u(m, e, i(29))
	if cB != 1 {
		goto q
	}
	cC = base.AtomicLoad32_8u(m, e, i(30))
	if cC == 1 {
		goto r
	}
	cD = 1
	base.AtomicStore32_8(m, e, i(30), cD)
g:
	aP = g + 4
	if aP == ad {
		goto s
	}
	g = aP
	goto k
f:
	*I(p.Add(a, v(u(l0))+96)) = aQ
	m.G0 = c + 96
	return
s:
	cI = *I(p.Add(a, v(u(l0))+92))
	aQ = cI
	goto f
r:
	Fn58989(m, 1469902, 341038, 1515)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn58989(m, 946559, 501420, 692)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = *I(p.Add(a, v(u(d))+16))
	L = *I(p.Add(a, v(u(d))+12))
	if K == L {
		t = 10
		goto c
	}
	ah = 1
	Fn56367(m, L, K, 62-base.I32_clz((K-L)>>2)<<(uint(ah)%32), ah)
	a = m.M
	ai = *I(p.Add(a, v(u(d))+12))
	aj = *I(p.Add(a, v(u(d))+16))
	if ai == aj {
		goto t
	}
	a1 = *I(p.Add(a, v(u(d))+8))
	a2 = *I(p.Add(a, v(u(d))+4))
	N = ai
u:
	ak = 1000
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 36, 4)))
	if u(al) < u(a2) {
		t = ak
		goto c
	}
	if u(a1) <= u(al) {
		t = ak
		goto c
	}
	am = N + 4
	if am != aj {
		N = am
		goto u
	}
t:
	a4 = *I(p.Add(a, v(u(d))+24))
	an = d + 4
	Fn56368(m, a4, an, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	O = c + 44
	a6 = 0
	a7 = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	a8 = *I(p.Add(a, v(u(d))+24))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 80, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 24, 4)))
	ao = Fn53429(m, a7, ba, a6)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 112, 4)))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+50)), 0, 1))))
	aq = i(u(ap)>>6) & 15
	if aq != 0 {
		goto v
	}
	ar = 16384
w:
	as = ar & 130560
	at = bc<<16&-131072 | as
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	au = i(u(ap)>>1) & 15
	if au != 0 {
		goto x
	}
	P = at & 16645632
	av = as
y:
	*H(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 2))) = h(P)
	be = i(u(P) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+50)), 0, 1))) = b(be)
	*I(p.Add(a, u(O))) = av | bd&-131072
	Fn53430(m, ao)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = 0
	bh = *I(p.Add(a, k[42]))
	bi = *I(p.Add(a, v(u(d))+24))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 80, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 24, 4)))
	bl = Fn53429(m, bh, bk, bg)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn53430(m, bl)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = 0
	bp = *I(p.Add(a, k[42]))
	bq = *I(p.Add(a, v(u(d))+12))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 4, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 24, 4)))
	l = Fn53429(m, bp, bt, bo)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if l1 == 0 {
		goto z
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 4)))
	bw = *I(p.Add(a, v(u(d))+4))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aw = Fn9646(m, c+84, bx)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto A
	}
	Q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = Q
	*J(p.Add(a, v(u(c))+72)) = 0
	*I(p.Add(a, v(u(c))+56)) = Q
	*B(p.Add(a, v(u(c))+52)) = b(Q)
	*I(p.Add(a, v(u(c))+48)) = 2
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 84, 4)))
	*I(p.Add(a, v(u(c))+44)) = bz
	x = c + 8
	ax = *I(p.Add(a, v(u(d))+12))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 4, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 20, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 48, 4)))
	ay = i(u(bD)>>1) & 15
	if ay != 0 {
		goto B
	}
	cJ = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = cJ
C:
	bK = *I(p.Add(a, v(u(c))+8))
	y = bK & 131071
	bL = *I(p.Add(a, v(u(d))+16))
	q = ax
	z = bw
D:
	if q != bL {
		goto E
	}
	aI = 10
F:
	Fn53430(m, l)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	cp = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 95, 1))))
	if -1 < cp {
		goto G
	}
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	cr = *I(p.Add(a, v(u(c))+92))
	Fn9018(m, cq, cr&2147483647)
	a = m.M
G:
	cs = *I(p.Add(a, v(u(d))+24))
	Fn56368(m, cs, an, 0)
	a = m.M
	ct = m.ExcPending
	if ct == 0 {
		t = aI
		goto c
	}
a:
	return
v:
	ar = i(512) << (uint(aq) % 32)
	goto w
x:
	P = at | 131072
	av = i(512) << (uint(au) % 32) & 130048
	goto y
b:
	cl = i(m.ExcTag)
	cQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	cm = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 95, 1))))
	if -1 < cm {
		goto H
	}
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	co = *I(p.Add(a, v(u(c))+92))
	Fn9018(m, cn, co&2147483647)
	a = m.M
H:
	{
		m.ExcTag = u(cl)
		m.ExcVals[0] = v(cQ)
		m.ExcPending = 1
	}
	goto a
h:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn58989(m, 206882, 518209, 392)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	goto a
B:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, u(x))) = bE&-131072 | i(512)<<(uint(ay)%32)&130048
	bF = 0
	bG = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	bH = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	az = (bG | bH<<16) & 131071
	if az != 0 {
		goto I
	}
	R = 147456
J:
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 2))) = h(R)
	aA = c + 14
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	aB = 16
	bJ = i(u(bI<<(uint(aB)%32)&16515072|R) >> (uint(aB) % 32))
	*B(p.Add(a, u(aA))) = b(bJ)
	goto C
I:
	R = az | 131072
	goto J
E:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 24, 4)))
	bN = 0
	bO = *I(p.Add(a, k[43]))
	aC = *I(p.Add(a, k[44]))
	aR = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, aC, i(64), 8)))))
	if -1 < aR {
		ac = aR
		goto K
	}
	cK = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, aC, i(72), 8)))))
	ac = cK
K:
	cL = base.I64_div_u_s(ac, j(496))
	aS = ac + cL<<4 + 12
	n = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	bP = base.B2i32(u(A+51200015) < 399999)
	if u(A+51200015) < 399999 {
		r = n
		goto e
	}
	bQ = *I(p.Add(a, k[43]))
	if A == bQ {
		r = n
		goto e
	}
	bR = 0
	bS = *I(p.Add(a, k[45]))
	cM = j(*U(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	cN = j(*U(p.Add(a, k[46])))
	cO = base.I64_rem_u_s(cM*1048577+base.I64_extend_i32_u(i(u(bT)>>6))^1653893711, cN)
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(bS+base.I32_wrap_i64(cO)*9120)), 8928, 8)))
	if aT == 9223372036854775807 {
		r = n
		goto e
	}
	bU = *I(p.Add(a, k[47]))
	Fn55010(m, bU, n, aT, aS, 1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	bW = *I(p.Add(a, v(u(T))+24))
	r = bW
e:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 184, 4)))
	aD = 0
	Fn54931(m, r, bX, aD, aS, bP|base.B2i32(A == bO), aD)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	bZ = *I(p.Add(a, u(q)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 24, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 184, 4)))
	*I(p.Add(a, v(u(c))+40)) = b1
	aE = 0
	if bv&8192 == aE {
		o = aE
		goto L
	}
	*I(p.Add(a, v(u(c))+60)) = l + 216
	*I(p.Add(a, v(u(c))+68)) = l + 252
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 212, 4)))
	*I(p.Add(a, v(u(c))+56)) = b2
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 248, 4)))
	*I(p.Add(a, v(u(c))+64)) = b3
	b4 = Fn57592(m, c+44, c+40, y)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	o = b4
L:
	b6 = i(*B(p.Add(a, v(u(l1))+8)))
	if b6 != 0 {
		goto M
	}
	Fn58989(m, 293604, 518209, 443)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	goto h
M:
	b8 = *I(p.Add(a, v(u(l1))+24))
	if u(z) <= u(b8) {
		goto N
	}
	Fn58989(m, 254582, 518209, 444)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	goto h
N:
	*I(p.Add(a, v(u(c))+32)) = y
	*J(p.Add(a, v(u(c))+24)) = base.I64_extend_i32_u(z * y)
	*I(p.Add(a, v(u(c))+16)) = y
	ca = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, v(u(c))+12)) = ca
	cb = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(c))+8)) = cb
	f = c + 8
	W = 10
	aF = W
	X = 0
O:
	s = Fn57594(m, f, c+44)
	a = m.M
	if 0 <= s {
		goto P
	}
	Y = 100
	Z = X
i:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	if Z == cf {
		goto Q
	}
	aa = 100
R:
	if aa != 10 {
		aI = aa
		goto F
	}
	if o == 0 {
		goto j
	}
	cg = 0
	base.AtomicStore32_8(m, o, i(72), cg)
	aH = *I(p.Add(a, k[48]))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	if u(o) < u(ch) {
		goto S
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	if u(o) <= u(ci+-76) {
		goto j
	}
S:
	Fn9058(m, o)
	a = m.M
j:
	q = q + 4
	z = z + 1
	goto D
T:
	Y = W
	Z = C
	goto i
P:
	C = s + X
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	if C == cc {
		Y = W
		Z = C
		goto i
	}
	cP = *J(p.Add(a, v(u(f))+16))
	*J(p.Add(a, v(u(f))+16)) = cP + base.I64_extend_i32_u(s)
	cd = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(f))+8)) = cd - s
	ce = *I(p.Add(a, v(u(f))+4))
	*I(p.Add(a, v(u(f))+4)) = ce + s
	aG = aF + -1
	if aG != 0 {
		aF = aG
		X = C
		goto O
	}
	goto T
Q:
	aa = Y
	goto R
q:
	aO = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = aO
	*I(p.Add(a, v(u(e))+8)) = -1
	*J(p.Add(a, u(e))) = -1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if E == aO {
		goto U
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4))) = E
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	Fn9018(m, E, cE-E)
	a = m.M
U:
	F = *I(p.Add(a, v(u(e))+12))
	if F == 0 {
		goto V
	}
	*I(p.Add(a, v(u(e))+16)) = F
	cF = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, F, cF-F)
	a = m.M
V:
	Fn9058(m, e)
	a = m.M
	goto g
}
func Fn56467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var am, e, an, ao, h, ap, aq, ar, as, at, au, av, q, aw, n, ax i
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO, E, aP, aQ, aR, aS, aT, F, G, c, r, d, aU, H, aV, aW i
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, l, a6, a7, a8, a9, ba, bb i
	var bc, bd, s, y, be, bf, bg, bh, bi, K, L, N, bj, bk, bl, bm i
	var bn, bo, bp, bq, o, O, P, Q, br, bs, bt, bu, bv, bw, bx, by i
	var R, bz, bA, bB, bC, S, bD, bE, bF, bG, f, z, bH, bI, bJ, bK i
	var bL, bM, t, A, bN, bO, bP, bQ, bR, T, V, W, bS, bT, bU, bV i
	var bW, bX, bY, bZ, b0, b1, b2, b3, X, b4, b5, b6, b7, Y, b8, b9 i
	var ca, cb, Z, cc, cd, ce, cf, aa, cg, ch, ci, cj, ab, ck, cl, cm i
	var cn, ac, co, cp, cq, cr, ad, cs, ct, cu, cv, cw, cx, cy, cz, ae i
	var cA, cB, cC, cD, af, cE, cF, cG, cH, cI, cJ, cK, cL, ag, cM, cN i
	var cO, cP, ah, cQ, cR, cS, cT, ai, cU, cV, cW, cX, g, cY, cZ, c0 i
	var c1, c2, w, C, c3, c4, c5, c6, c7, aj, ak, al, c8, c9, da, db i
	var dc, dd, de, df, dg, dh, x, di, D, dj, dk, dl, dm, dn, do, dp i
	var dq, dr, ds, dt, du, dv i
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL j
	var dM, dN, dO, dP, dQ, dR, dS, dT j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = as, ax, aA, aC, aE, aG, aJ, aM, bL, dj, dm, do, dr, dt
	am = m.G0
	e = am - 176
	m.G0 = e
	an = Fn15245(m, l0, 256)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto i
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	ap = 0
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 18515272, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = 906
	*I(p.Add(a, v(u(e))+16)) = 507017
	dw = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, v(u(e))+8)) = dw
	Fn58611(m, aq, ap, e+8)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn58668(m, 18515272)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn58675(m, 18515272)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, 0, 18516256, 1))))
	if av != 1 {
		goto j
	}
	q = Fn52838(m, e+16, 2, 12424)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 11150336
	n = q + 4
	ax = Fn9639(m, n, 1517859, 8)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	az = Fn9478(m, h)
	a = m.M
	aA = Fn9639(m, n, h, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	aC = Fn9639(m, n, 1520289, 34)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	aE = Fn8119(m, n, 16777216)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	aG = Fn9639(m, n, 143606, 6)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	aM = Fn59015(m, q)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn58673(m, 18515272)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
k:
	E = *I(p.Add(a, k[11]))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 112, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 32, 4)))
	aR = m.T0[aQ].(func(*base.Module, i, i, i) i)(m, E, h, 34040)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto h
	}
	aT = 0
	F = *I(p.Add(a, k[49]))
	if F == aT {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 48, 4)))
	r = 0
l:
	d = Fn58676(m, 18515272, 0, r)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	dy = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 32, 4)))
	aX = m.T0[aW].(func(*base.Module, i, j, i) i)(m, H, dy, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto b
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	a1 = Fn56519(m, aZ, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto b
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	dz = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	dA = base.I64_div_s(dz, j(1000000))
	a4 = Fn56520(m, a3, dA)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	dB = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
	if dB == 0 {
		goto m
	}
	a6 = *I(p.Add(a, v(u(d))+24))
	a7 = Fn58677(m, a6, e+16, 126)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = Fn56519(m, l, a7)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto b
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	dC = *J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8)))
	dD = base.I64_div_s(dC, j(1000000))
	bc = Fn56520(m, bb, dD)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(c))+16))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	if y == 0 {
		goto n
	}
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 106, 1))))
	bg = be & (bf ^ -1)
	*B(p.Add(a, u(y))) = b(bg)
d:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	dE = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 32, 4)))
	bB = m.T0[bA].(func(*base.Module, i, j, i) i)(m, R, dE, 1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	dF = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4))))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 32, 4)))
	bF = m.T0[bE].(func(*base.Module, i, j, i) i)(m, S, dF, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	if z == 0 {
		goto o
	}
	bH = Fn9478(m, z)
	a = m.M
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 24, 4)))
	bL = m.T0[bK].(func(*base.Module, i, i, i, i) i)(m, f, z, bH, bI)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(c))+28))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	if A == 0 {
		goto p
	}
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 106, 1))))
	bP = bN & (bO ^ -1)
	*B(p.Add(a, u(A))) = b(bP)
e:
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	b2 = Fn56519(m, b0, b1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 != 0 {
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	dG = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4))))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 32, 4)))
	b6 = m.T0[b5].(func(*base.Module, i, j, i) i)(m, X, dG, 1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != 0 {
		goto b
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	dH = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4))))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 32, 4)))
	ca = m.T0[b9].(func(*base.Module, i, j, i) i)(m, Y, dH, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca != 0 {
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	dI = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 4))))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc)), 32, 4)))
	ce = m.T0[cd].(func(*base.Module, i, j, i) i)(m, Z, dI, 1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != 0 {
		goto b
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	dJ = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4))))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 32, 4)))
	ci = m.T0[ch].(func(*base.Module, i, j, i) i)(m, aa, dJ, 1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci != 0 {
		goto b
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	dK = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4))))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(ck)), 32, 4)))
	cm = m.T0[cl].(func(*base.Module, i, j, i) i)(m, ab, dK, 1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != 0 {
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	dL = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 8)))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 32, 4)))
	cq = m.T0[cp].(func(*base.Module, i, j, i) i)(m, ac, dL, 1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq != 0 {
		goto b
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	dM = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4))))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 32, 4)))
	cu = m.T0[ct].(func(*base.Module, i, j, i) i)(m, ad, dM, 1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu != 0 {
		goto b
	}
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	cy = Fn56519(m, cw, cx)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy != 0 {
		goto b
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	dN = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 1))))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 32, 4)))
	cC = m.T0[cB].(func(*base.Module, i, j, i) i)(m, ae, dN, 1)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC != 0 {
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	dO = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 113, 1))))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 32, 4)))
	cG = m.T0[cF].(func(*base.Module, i, j, i) i)(m, af, dO, 1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG != 0 {
		goto b
	}
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4)))
	cK = Fn56519(m, cI, cJ)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK != 0 {
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	dP = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 1))))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(cM)), 32, 4)))
	cO = m.T0[cN].(func(*base.Module, i, j, i) i)(m, ag, dP, 1)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO != 0 {
		goto b
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	dQ = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 124, 4))))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 32, 4)))
	cS = m.T0[cR].(func(*base.Module, i, j, i) i)(m, ah, dQ, 1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if cS != 0 {
		goto b
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	dR = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 4))))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 32, 4)))
	cW = m.T0[cV].(func(*base.Module, i, j, i) i)(m, ai, dR, 1)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	cY = i(*B(p.Add(a, v(u(d))+48)))
	if cY != 1 {
		goto q
	}
	dS = j(*U(p.Add(a, v(u(d))+52)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ)), 32, 4)))
	c1 = m.T0[c0].(func(*base.Module, i, j, i) i)(m, g, dS, 1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 != 0 {
		goto b
	}
	w = *I(p.Add(a, v(u(c))+96))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	if C == 0 {
		goto r
	}
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	c4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 106, 1))))
	c5 = c3 & (c4 ^ -1)
	*B(p.Add(a, u(C))) = b(c5)
f:
	dg = Fn26892(m, l0, G)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg != 0 {
		goto b
	}
	if F+-1 != r {
		r = r + 1
		goto l
	}
b:
	Fn58674(m, 18515272)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
i:
	m.G0 = e + 176
	return 0
a:
	return 0
h:
	x = Fn52838(m, e+16, 1, 12425)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 11150416
	D = x + 4
	dj = Fn9639(m, D, 1545262, 62)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto g
	}
	dl = Fn9478(m, h)
	a = m.M
	dm = Fn9639(m, D, h, dl)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto g
	}
	do = Fn9639(m, D, 1161818, 93)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto g
	}
	dt = Fn59015(m, x)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto b
j:
	Fn58673(m, 18515272)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if h == 0 {
		goto h
	}
	goto k
c:
	aI = i(m.ExcTag)
	dx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	aJ = Fn59015(m, q)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(dx)
		m.ExcPending = 1
	}
	goto a
m:
	K = 0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if L == K {
		goto s
	}
	N = L + K
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 106, 1))))
	bl = bj | bk
	*B(p.Add(a, u(N))) = b(bl)
t:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	O = 0
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if P == O {
		goto u
	}
	Q = P + O
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 106, 1))))
	bt = br | bs
	*B(p.Add(a, u(Q))) = b(bt)
v:
	goto d
n:
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 1))))
	if bh != 1 {
		goto d
	}
	bi = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 17, 1))) = b(bi)
	goto d
s:
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 1))))
	if bm != 1 {
		goto w
	}
	bn = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 17, 1))) = b(bn)
	bo = m.G1
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo+384)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4))) = bq
w:
	goto t
u:
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 1))))
	if bu != 1 {
		goto x
	}
	bv = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 17, 1))) = b(bv)
	bw = m.G1
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw+384)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4))) = by
x:
	goto v
o:
	T = 0
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if V == T {
		goto y
	}
	W = V + T
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	bU = bS | bT
	*B(p.Add(a, u(W))) = b(bU)
z:
	goto e
p:
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 1))))
	if bQ != 1 {
		goto e
	}
	bR = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 17, 1))) = b(bR)
	goto e
y:
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if bV != 1 {
		goto A
	}
	bW = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 17, 1))) = b(bW)
	bX = m.G1
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX+384)), 0, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = bZ
A:
	goto z
q:
	aj = 0
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if ak == aj {
		goto B
	}
	al = ak + aj
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 106, 1))))
	da = c8 | c9
	*B(p.Add(a, u(al))) = b(da)
C:
	goto f
r:
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 1))))
	if c6 != 1 {
		goto f
	}
	c7 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 17, 1))) = b(c7)
	goto f
B:
	db = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if db != 1 {
		goto D
	}
	dc = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 17, 1))) = b(dc)
	dd = m.G1
	de = *I(p.Add(a, base.MemoryEA(m, v(u(dd+384)), 0, 4)))
	df = *I(p.Add(a, base.MemoryEA(m, v(u(de)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4))) = df
D:
	goto C
g:
	dq = i(m.ExcTag)
	dT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	dr = Fn59015(m, x)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	{
		m.ExcTag = u(dq)
		m.ExcVals[0] = v(dT)
		m.ExcPending = 1
	}
	goto a
}
func Fn56790(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32, l5 int32) {
	a := m.M
	var ay, c, P, az, aA, aB, aC, aD, aE, aF, aG, o, w, Y, g, x i
	var aH, aI, r, aJ, y, Z, z, aK, aL, aM, d, aN, aO, aP, aQ, aR i
	var aS, aa, aT, aU, aV, s, aW, ab, aX, aY, aZ, ac, A, C, D, E i
	var F, a0, a1, ad, a2, a3, a4, ae, Q, a5, af, a6, G, ag, R, a7 i
	var K, a8, S, a9, ah, L, ai, aj, T, ba, bb, ak, al, bc, l, bd i
	var be, bf, bg, e, W, q, am, an, bh, bi, bj, ao, ap, bk, bl, bm i
	var aq, bn, bo, bp, t, bq, ar, br, X, as, bs, N, bt, bu, bv, bw i
	var bx, by, O, at, au, av, bz, bA, bB, bC, aw, bD, bE, bF, bG, bH i
	var bI, bJ, bK i
	var f, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ j
	var b0, b1, ax, n, b2, b3, b4, b5, b6, b7, b8 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aH, aK, aN, aQ, a2, bh, bk, bF, bJ, bL, bM, bN, bO, bP, b2, b3
	_, _, _ = b4, b5, b6
	ay = m.G0
	c = ay - 1216
	m.G0 = c
	if l5 == 0 {
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 60, 4)))
	if P == 0 {
		goto d
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	aA = *I(p.Add(a, u(P)))
	if az == aA {
		goto d
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	aD = Fn56773(m, aB, l1, aC, l5)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto e
	}
	if aD == 10 {
		goto f
	}
	Fn58989(m, 795263, 515724, 54)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bI = i(m.ExcTag)
	b8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bJ = Fn53157(m, c+72)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto e
	}
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(b8)
		m.ExcPending = 1
	}
e:
	return
l:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto g
f:
	m.G0 = c + 1216
	return
d:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 1100, 4)))
	w = c + 80
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = f
	Y = c + 88
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = g
	x = c + 92
	*I(p.Add(a, u(w))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 612, 4))) = g
	*J(p.Add(a, v(u(c))+604)) = f
	*I(p.Add(a, v(u(c))+76)) = x
	aH = 84
	aI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(84), 4)))))
	r = 1
	aJ = aI + r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(84), 4))), u(aJ))
	y = c + 624
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = f
	Z = c + 632
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = g
	z = c + 636
	*I(p.Add(a, u(y))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 616, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1156, 4))) = g
	*J(p.Add(a, v(u(c))+1148)) = f
	*I(p.Add(a, v(u(c))+620)) = z
	aK = 628
	aL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(628), 4)))))
	aM = aL + r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(628), 4))), u(aM))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = g
	*B(p.Add(a, v(u(c))+1162)) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1176, 4))) = g
	d = c + 72
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = f
	*J(p.Add(a, u(y))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(r)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = f
	*I(p.Add(a, v(u(d))+548)) = z
	*I(p.Add(a, u(Z))) = g
	*I(p.Add(a, u(y))) = z
	aN = 556
	aO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aP = aO + r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aP))
	*J(p.Add(a, u(d))) = f
	*J(p.Add(a, u(w))) = f
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = f
	*I(p.Add(a, u(Y))) = g
	*I(p.Add(a, v(u(d))+4)) = x
	*I(p.Add(a, u(w))) = x
	aQ = 12
	aR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aS = aR + r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aS))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = f
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	aa = *I(p.Add(a, v(u(c))+1172))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa<<2+o)), 14862256, 1))))
	if aT != 1 {
		goto m
	}
	*I(p.Add(a, v(u(c))+1172)) = o
m:
	if o != 2 {
		goto h
	}
	if aa != 2 {
		goto h
	}
	aU = i(*B(p.Add(a, v(u(c))+1162)))
	if aU != 1 {
		goto n
	}
	aV = *I(p.Add(a, v(u(c))+1164))
	s = aV<<6&8128 + 18416584
	aW = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch aW + -1 {
	case 0, 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	default:
	}
	bL = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, s, i(0), 8))), base.Ui64(j(1))))
b:
	ab = 0
	*I(p.Add(a, v(u(c))+1164)) = ab
	*B(p.Add(a, v(u(c))+1162)) = b(ab)
n:
	*I(p.Add(a, v(u(c))+1172)) = 2
h:
	Fn56669(m, l0, c+72)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn57541(m, aY+16, 0, 4, c+72)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(l0))+36))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	D = 24
	E = 65280
	F = 8
	*I(p.Add(a, v(u(c))+68)) = C<<(uint(D)%32) | C&E<<(uint(F)%32) | (i(u(C)>>(uint(F)%32))&E | i(u(C)>>(uint(D)%32)))
	*I(p.Add(a, v(u(c))+64)) = A<<(uint(D)%32) | A&E<<(uint(F)%32) | (i(u(A)>>(uint(F)%32))&E | i(u(A)>>(uint(D)%32)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 48, 4)))
	ad = i(u(a1)>>1) & 15
	if ad != 0 {
		goto s
	}
	bQ = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, v(u(c))+56)) = bQ
t:
	*I(p.Add(a, v(u(c))+52)) = l1
	G = 0
	*I(p.Add(a, v(u(c))+44)) = G
	ag = c + 72
	*I(p.Add(a, v(u(c))+48)) = ag
	*I(p.Add(a, v(u(c))+20)) = 353
	*I(p.Add(a, v(u(c))+16)) = 504256
	bR = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+8)) = bR
	R = Fn53750(m, c+64, c+56, 2, G, G, c+8, ag, G)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+44)) = R
	K = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 184, 4)))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 72, 1))))
	S = 8
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 73, 1))))
	ah = a8<<(uint(S)%32) | a9
	*I(p.Add(a, v(u(c))+36)) = ah
	L = *I(p.Add(a, v(u(K))+68))
	ai = 24
	aj = 65280
	T = L<<(uint(ai)%32) | L&aj<<(uint(S)%32) | (i(u(L)>>(uint(S)%32))&aj | i(u(L)>>(uint(ai)%32)))
	*I(p.Add(a, v(u(c))+32)) = T
	if T == -1 {
		goto i
	}
	if 37 < u(ah) {
		goto i
	}
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto g
r:
	bP = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, s, i(0), 8))), base.Ui64(j(1))))
	goto b
q:
	bO = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, s, i(0), 8))), base.Ui64(j(1))))
	goto b
p:
	bN = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, s, i(0), 8))), base.Ui64(j(1))))
	goto b
o:
	bM = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, s, i(0), 8))), base.Ui64(j(1))))
	goto b
s:
	*I(p.Add(a, v(u(c))+56)) = i(512) << (uint(ad) % 32) & 130048
	a2 = 0
	a3 = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	ae = (a3 | a4<<16) & 131071
	if ae != 0 {
		goto u
	}
	Q = 147456
v:
	*H(p.Add(a, v(u(c))+60)) = h(Q)
	a5 = i(*B(p.Add(a, v(u(c))+62)))
	af = 16
	a6 = i(u(a5<<(uint(af)%32)&16515072|Q) >> (uint(af) % 32))
	*B(p.Add(a, v(u(c))+62)) = b(a6)
	goto t
u:
	Q = ae | 131072
	goto v
i:
	bb = *I(p.Add(a, k[50]))
	if u((bb+-1)&(K+68)) < 38 {
		goto l
	}
	ak = R
	al = T
w:
	if al == -1 {
		goto x
	}
	bc = *I(p.Add(a, v(u(c))+48))
	l = Fn56741(m, c+44, c+32, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+28)) = 0
	*I(p.Add(a, v(u(c))+24)) = l1
	*I(p.Add(a, v(u(c))+16)) = l
	bS = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 1))))
	bT = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 29, 1))))
	bU = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 30, 1))))
	bV = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 31, 1))))
	bW = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 1))))
	bX = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 33, 1))))
	*I(p.Add(a, v(u(c))+20)) = c + 72
	if l2 != bX|(bT<<32|bS<<40|bU<<24|bV<<16|bW<<8) {
		goto j
	}
	bY = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 41, 1))))
	bZ = j(*B(p.Add(a, v(u(l))+40)))
	b0 = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 42, 1))))
	b1 = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 43, 1))))
	if v(bY<<16|bZ<<24|b0<<8|b1) < v(l3) {
		goto j
	}
	Fn56761(m, c+1208, c+16, l1, c+44)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
y:
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1208, 8)))
	*J(p.Add(a, v(u(c))+32)) = ax
	Fn57561(m, c+72)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	e = c + 72
	W = 1
	q = 0
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 8))) = n
	am = c + 624
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1120, 8))) = n
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1128, 1))) = b(W)
	*I(p.Add(a, v(u(e))+1084)) = q
	*J(p.Add(a, v(u(e))+1076)) = n
	an = c + 636
	*I(p.Add(a, v(u(e))+548)) = an
	*I(p.Add(a, base.MemoryEA(m, v(u(c+632)), 0, 4))) = q
	*I(p.Add(a, u(am))) = an
	bh = 556
	bi = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	bj = bi + W
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(bj))
	*J(p.Add(a, u(e))) = n
	ao = c + 80
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = n
	*I(p.Add(a, v(u(e))+540)) = q
	*J(p.Add(a, v(u(e))+532)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = q
	ap = c + 92
	*I(p.Add(a, v(u(e))+4)) = ap
	*I(p.Add(a, u(ao))) = ap
	bk = 12
	bl = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	bm = bl + W
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(bm))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = n
	*H(p.Add(a, v(u(e))+1088)) = h(q)
	*B(p.Add(a, v(u(e))+1090)) = b(q)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	aq = *I(p.Add(a, v(u(c))+1172))
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq<<2+o)), 14862256, 1))))
	if bn != 1 {
		goto z
	}
	*I(p.Add(a, v(u(c))+1172)) = o
z:
	if o != 2 {
		goto k
	}
	if aq != 2 {
		goto k
	}
	bo = i(*B(p.Add(a, v(u(c))+1162)))
	if bo != 1 {
		goto A
	}
	bp = *I(p.Add(a, v(u(c))+1164))
	t = bp<<6&8128 + 18416584
	bq = *I(p.Add(a, base.MemoryEA(m, 18416520, 8200, 4)))
	switch bq + -1 {
	case 0, 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	default:
	}
	b2 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, t, i(0), 8))), base.Ui64(j(1))))
c:
	ar = 0
	*I(p.Add(a, v(u(c))+1164)) = ar
	*B(p.Add(a, v(u(c))+1162)) = b(ar)
A:
	*I(p.Add(a, v(u(c))+1172)) = 2
k:
	br = *I(p.Add(a, v(u(c))+48))
	*I(p.Add(a, v(u(c))+1212)) = 353
	*I(p.Add(a, v(u(c))+1208)) = 504256
	b7 = *J(p.Add(a, v(u(c))+1208))
	*J(p.Add(a, u(c))) = b7
	X = 0
	as = Fn53750(m, c+64, c+56, 2, X, X, c, br, X)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+44)) = as
	ak = as
	al = base.I32_wrap_i64(ax)
	goto w
x:
	if l4 == 11 {
		goto F
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 184, 4)))
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 65, 1))))
	bu = i(*B(p.Add(a, v(u(N))+64)))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 66, 1))))
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 67, 1))))
	if bt|bu|bv|bw != 0 {
		goto G
	}
F:
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 46, 1))))
	if bx&192 == 0 {
		goto H
	}
	by = *I(p.Add(a, v(u(l0))+36))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 4, 4)))
	at = 24
	au = 65280
	av = 8
	Fn58154(m, l1, O<<(uint(at)%32)|O&au<<(uint(av)%32)|(i(u(O)>>(uint(av)%32))&au|i(u(O)>>(uint(at)%32))))
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
H:
	Fn56750(m, c+44)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
G:
	Fn56669(m, l0, c+72)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *I(p.Add(a, v(u(l0))+36))
	aw = 4
	Fn57541(m, bC+aw, -1, aw, c+72)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn57561(m, c+72)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = Fn53157(m, c+72)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto f
j:
	Fn56719(m, c+1208, c+16)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto y
E:
	b6 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, t, i(0), 8))), base.Ui64(j(1))))
	goto c
D:
	b5 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, t, i(0), 8))), base.Ui64(j(1))))
	goto c
C:
	b4 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, t, i(0), 8))), base.Ui64(j(1))))
	goto c
B:
	b3 = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, t, i(0), 8))), base.Ui64(j(1))))
	goto c
}
func Fn57318(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32 {
	a := m.M
	var n, X, au, z, A, q, Y, Z, d, av, aw, g, aa, ab, ax, ay j
	var r, az, o, ac, ad, C, D, aA, aB j
	var aC, aD, aE, e, aF, aG, ae, aH, aI, aJ, aK, aL, aM, af, aN, aO i
	var aP, aQ, aR, aS, aT, E, ag, h, ah, F, ai, G, H, aU, s, aj i
	var l, aV, aW, aX, f, aY, aZ, a0, a1, a2, c, K, a3, a4, a5, a6 i
	var a7, ak, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl i
	var bm, bn, bo, bp, bq, br, bs, bt, L, N, bu, bv, bw, O, bx, al i
	var by, am, P, an, bz, bA, bB, Q, R, ao, t, S, bC, w, bD, bE i
	var T, bF, x, ap, bG, y, bH, aq, ar, as, at, bI, bJ, bK, W i
	_, _, _, _, _, _, _, _, _ = aO, aR, a4, ba, bd, bs, bv, bA, bK
	n = l1
	aC = l3
	aD = 0
	aE = m.G0
	e = aE - 160
	m.G0 = e
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	if aF == aD {
		goto k
	}
	if v(n) <= 511 {
		goto l
	}
	if v(n) <= 8191 {
		goto m
	}
	if v(l2) < v(n) {
		goto n
	}
	aG = 0
	ae = *I(p.Add(a, k[51]))
	if ae == aG {
		goto o
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 32, 4)))
	if u(aH+-1) <= 1 {
		goto p
	}
o:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2608, 4)))
	if aI != 6 {
		goto q
	}
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2624, 1))))
	if aJ&1 == 0 {
		goto r
	}
	aK = Fn57576(m, 18416520, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto s
	}
	aM = 0
	*B(p.Add(a, k[52])) = b(aM)
r:
	X = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(704), 8))), v(X))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(768), 8))), v(X))
	*J(p.Add(a, v(u(l0))+2600)) = l2
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2856), 8))), v(n))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2720, 8))) = n
	base.AtomicStore32_8(m, l0, i(2745), aC)
	au = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if au <= -1 {
		goto t
	}
	z = *J(p.Add(a, v(u(l0))+2600))
	A = j(v(z)>>9) * 496
	af = base.I32_wrap_i64(z) & 511
	if u(af) < 12 {
		q = A
		goto f
	}
	if u(af) < 509 {
		goto u
	}
	q = A + 496
f:
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8))), v(q))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(72), 8))), v(q))
	Y = l2 & 511
	if Y == 0 {
		goto v
	}
	Z = l2
w:
	if Y == 508 {
		goto x
	}
	d = Z
y:
	if v(d) <= 8192 {
		goto z
	}
	aN = *I(p.Add(a, v(u(l0))+196))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, aN, i(0), 8))), v(d))
	aO = Fn54952(m, l0+192, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	av = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(256), 8)))))
	if av != d {
		goto A
	}
	aQ = *I(p.Add(a, v(u(l0))+388))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, aQ, i(0), 8))), v(d))
	aR = Fn54952(m, l0+384, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aw = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(448), 8)))))
	if aw != d {
		goto B
	}
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8))), v(d))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(896), 8))), v(d))
	*J(p.Add(a, v(u(l0))+1096)) = 0
	g = d & -512
	aa = j(*U(p.Add(a, v(u(l0))+144)))
	ab = base.I64_rem_u_s(g, aa)
	if v(aa) < v(ab+512) {
		goto C
	}
	aT = *I(p.Add(a, v(u(l0))+128))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0+1648)), 4, 4)))
	ag = l0 + 1656
	if E == ag {
		aj = E
		goto g
	}
	h = E
D:
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 8)))
	if v(g) < v(ax) {
		goto E
	}
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8)))
	if v(g) < v(ay) {
		aj = h
		goto g
	}
E:
	ah = *I(p.Add(a, v(u(h))+4))
	if ah == 0 {
		goto F
	}
	F = ah
G:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if ai != 0 {
		F = ai
		goto G
	}
	s = F
H:
	if s != ag {
		h = s
		goto D
	}
	l = s
I:
	if l == l0+1656 {
		goto J
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 4)))
	f = Fn57273(m, e+8, aV, aW, 1, aX, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if aZ != 0 {
		goto K
	}
	Fn58989(m, 1467706, 513418, 781)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = e + 160
	return W
h:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))))
	N = i(*B(p.Add(a, v(u(c))+6)))
	bu = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18411784), 4)))))
	bv = m.T0[bu].(func(*base.Module, i) i)(m, c)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	O = L | N<<8
	bx = 0
	al = *I(p.Add(a, k[53]))
	if al == bx {
		goto c
	}
	o = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 144, 8)))
	if v(o) <= v(g) {
		goto c
	}
	if v(g+512) <= v(o) {
		goto c
	}
	if o&511 == base.I64_extend_i32_u(O)&65535 {
		goto c
	}
	if 4294966799 < u(base.I32_wrap_i64(o)&508+-508) {
		ac = o
		goto i
	}
	Fn58989(m, 1411169, 513418, 686)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bs = Fn57280(m, f)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if ak != 10 {
		W = ak
		goto d
	}
	goto h
k:
	Fn58989(m, 205307, 513418, 713)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn58989(m, 908493, 513418, 714)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn58989(m, 843782, 513418, 715)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn58989(m, 259970, 513418, 716)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn58989(m, 1469422, 513418, 717)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn58989(m, 776610, 513418, 726)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn58989(m, 1084989, 513418, 730)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
t:
	Fn58989(m, 1088214, 513418, 742)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	q = z&511 + A + -12
	goto f
z:
	Fn58989(m, 843691, 513418, 751)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Z = l2 | 12
	goto w
x:
	d = l2 + 16
	goto y
A:
	Fn58989(m, 259735, 513418, 755)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn58989(m, 259678, 513418, 759)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn58989(m, 361995, 513418, 771)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn58989(m, 1470454, 513418, 779)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	l = aj
	goto I
F:
	G = h
M:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if G != aU {
		G = H
		goto M
	}
	s = H
	goto H
N:
	bc = 0
	*B(p.Add(a, base.MemoryEA(m, 0, 18514300, 1))) = b(bc)
	bd = Fn57280(m, f)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto h
b:
	a9 = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	ba = Fn57280(m, f)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
K:
	r = Fn55115(m, l+24, g)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	Fn57293(m, r, 512)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	c = aT + base.I32_wrap_i64(ab)
	K = Fn57282(m, f, r, 512, c, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if K == 10 {
		goto N
	}
	if K == 105 {
		goto O
	}
	a4 = Fn57280(m, f)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	W = K
	goto d
O:
	a6 = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 18514300, 1))) = b(a6)
	Fn57293(m, r, 512)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	ak = Fn57282(m, f, r, 512, c, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	goto L
e:
	*B(p.Add(a, v(u(c))+7)) = b(Q)
	*B(p.Add(a, v(u(c))+6)) = b(R)
	*B(p.Add(a, v(u(c))+5)) = b(d)
	ao = base.I32_wrap_i64(d)
	t = 8
	S = 1
	bC = i(u(ao)>>(uint(t)%32)) & S
	*B(p.Add(a, v(u(c))+4)) = b(bC)
	ad = j(v(d) >> 9)
	w = base.I32_wrap_i64(ad)&1073741823 + S
	*B(p.Add(a, v(u(c))+3)) = b(w)
	bD = i(u(w) >> (uint(t) % 32))
	*B(p.Add(a, v(u(c))+2)) = b(bD)
	bE = i(u(w) >> 16)
	*B(p.Add(a, v(u(c))+1)) = b(bE)
	T = 24
	bF = i(u(w) >> (uint(T) % 32))
	*B(p.Add(a, u(c))) = b(bF)
	x = base.I32_wrap_i64(j(v(d)>>39)) + S
	ap = 65280
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = x<<(uint(T)%32) | x&ap<<(uint(t)%32) | (i(u(x)>>(uint(t)%32))&ap | i(u(x)>>(uint(T)%32)))
	bG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18411784), 4)))))
	y = m.T0[bG].(func(*base.Module, i) i)(m, c)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aq = 24
	ar = 65280
	as = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 508, 4))) = y<<(uint(aq)%32) | y&ar<<(uint(as)%32) | (i(u(y)>>(uint(as)%32))&ar | i(u(y)>>(uint(aq)%32)))
	C = ad * 496
	at = ao & 511
	if u(at) < 12 {
		D = C
		goto j
	}
	if u(at) < 509 {
		goto P
	}
	D = C + 496
j:
	aA = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(136), 8)))))
	aB = D + aA + -1024
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(512), 8))), v(aB))
	bI = Fn57255(m, l0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = base.AtomicFence(m)
	W = bI
	goto d
i:
	am = base.I32_wrap_i64(ac)
	P = am & 511
	if P == 0 {
		Q = L
		R = N
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = O & 65535
	*I(p.Add(a, u(e))) = P
	an = Fn53727(m, e+8, 2, 13412, e+4, e)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = 11150336
	bA = Fn59015(m, an)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Q = am
	R = i(u(P) >> 8)
	goto e
c:
	if O&65535 != 0 {
		Q = L
		R = N
		goto e
	}
	ac = d
	goto i
P:
	D = d&511 + C + -12
	goto j
}
func Fn59044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var aO, d, ag, ah, ai, f, aP, aj, y, aQ, aR, aS, z, ak, A, aT i
	var aU, C, D, c, al, aV, E, F, aW, e, aX, n, aY, s, aZ, G i
	var a0, K, am, an, ao, ap, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba i
	var bb, aq, ar, g, l, bc, bd, o, be, t, bf, as, bg, at, bh, w i
	var L, N, O, P, au, av, aw, ax, ay, Q, bi, bj, bk, bl, bm, bn i
	var bo, bp, bq, br, az, bs, bt, bu, bv, bw, aA, bx, by, bz, bA, aB i
	var aC, R, bB, bC, T, bD, bE, bF, bG, bH, aD, aE, bI, aF, V, bJ i
	var W, X, aG, Y, bK, bL, Z, aa, aH, ab, aI, ac, ad, bM, bN, ae i
	var af, aJ, q, bO, bP, x, aK, bQ, bR, bS, bT, bU, bV, aL, bW, bX i
	var bY i
	var aM, bZ, b0, b1, b2, b3, b4, b5, b6, r, aN j
	_, _, _, _, _ = aZ, a4, a6, bd, bf
	aO = m.G0
	d = aO - 48
	m.G0 = d
	if 255 < u(l5) {
		goto b
	}
	ag = i(u(l5)>>1) & 15
	if l5&32 == 0 {
		goto l
	}
	if l5&1 == 0 {
		goto b
	}
	if u(ag) < 6 {
		goto e
	}
b:
	Fn58989(m, 1453446, 511382, 191)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ah = 192
	if l5&ah == ah {
		goto b
	}
	if 2047 < u(l6) {
		goto b
	}
	if u(l5) < 128 {
		goto m
	}
	if l6&16 != 0 {
		goto b
	}
m:
	ai = 0
	f = Fn59055(m, ai, 100, ai)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if f == 0 {
		goto n
	}
	aj = f + 16
	aM = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = aM
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = aM
	y = f + 24
	aQ = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = aQ
	*I(p.Add(a, u(aj))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = f
	aR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4)))))
	aS = aR + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4))), u(aS))
n:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 4)))
	bZ = j(*U(p.Add(a, v(u(z))+28)))
	if v(base.I64_extend_i32_u(ak)+416) <= v(bZ) {
		C = z
		D = ak
		goto f
	}
	A = Fn59052(m, f, 416)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if A != 0 {
		goto o
	}
	c = 0
p:
	base.MemoryFill(m, c, i(0), i(416))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = l6<<8 | l5
	al = 1
	aV = Fn9478(m, l0)
	a = m.M
	E = aV + al
	F = Fn9055(m, E)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if E == 0 {
		goto q
	}
	base.MemoryCopy(m, F, l0, E)
q:
	*I(p.Add(a, v(u(c))+20)) = F
	e = Fn9646(m, d+4, F)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	n = 0
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	aZ = base.B2i32(s < n)
	if s < n {
		goto r
	}
	G = s
s:
	if u(G) <= u(n) {
		ao = -1
		goto t
	}
	a0 = *I(p.Add(a, u(e)))
	if s < n {
		goto u
	}
	K = e
v:
	am = Fn9462(m, K+n, 47, G-n)
	a = m.M
	if am != 0 {
		goto w
	}
	an = -1
x:
	ao = an
t:
	if ao == -1 {
		T = al
		goto g
	}
	ap = i(*S(p.Add(a, v(u(e))+11)))
	a1 = *I(p.Add(a, v(u(e))+4))
	a2 = 0
	a3 = i(*S(p.Add(a, base.MemoryEA(m, 0, 18517067, 1))))
	if a3 < a2 {
		goto y
	}
	a4 = 0
	a5 = *I(p.Add(a, k[54]))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 4))) = a5
	b0 = *J(p.Add(a, k[55]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = b0
z:
	ba = Fn7962(m, d+32, 9359917)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto c
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 43, 1))))
	if ba == 0 {
		aB = aq
		goto h
	}
	if ap < 0 {
		goto A
	}
	ar = ap
B:
	g = 18517068
	l = aq
C:
	bc = *I(p.Add(a, v(u(d))+36))
	bd = base.B2i32(base.I32_extend8_s(l) < 0)
	if base.I32_extend8_s(l) < 0 {
		goto D
	}
	o = l & 255
E:
	if u(ar) <= u(o) {
		goto d
	}
	be = *I(p.Add(a, u(e)))
	t = i(*S(p.Add(a, v(u(e))+11)))
	bf = base.B2i32(t < 0)
	if t < 0 {
		goto F
	}
	as = e
G:
	bg = *I(p.Add(a, v(u(d))+32))
	if base.I32_extend8_s(l) < 0 {
		goto H
	}
	at = d + 32
I:
	bh = *I(p.Add(a, v(u(e))+4))
	if t < 0 {
		goto J
	}
	w = t
K:
	if u(w) < u(o) {
		goto L
	}
	L = o
M:
	N = 0
	if L == N {
		Q = N
		goto i
	}
	O = as
	P = at
	au = L
N:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if av != aw {
		goto O
	}
	ax = 1
	ay = au + -1
	if ay != 0 {
		O = O + ax
		P = P + ax
		au = ay
		goto N
	}
	Q = N
i:
	if u(w) < u(o) {
		goto d
	}
	if Q != 0 {
		goto d
	}
	aC = l
	R = 1
P:
	if -1 < base.I32_extend8_s(aC) {
		T = R
		goto g
	}
	bB = *I(p.Add(a, v(u(d))+32))
	bC = *I(p.Add(a, v(u(d))+40))
	Fn9018(m, bB, bC&2147483647)
	a = m.M
	T = R
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 1))) = b(T)
	bD = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < bD {
		goto Q
	}
	bE = *I(p.Add(a, u(e)))
	bF = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, bE, bF&2147483647)
	a = m.M
Q:
	bG = *I(p.Add(a, v(u(c))+60))
	*I(p.Add(a, v(u(c))+60)) = l4<<10&1047552 | l3&1023 | bG&-1048576
	bH = *I(p.Add(a, v(u(c))+48))
	if bH&32768 != 0 {
		goto R
	}
	aD = 3
S:
	aE = 1023
	bI = *I(p.Add(a, v(u(c))+56))
	aF = (aD+l2)&aE | bI&-1024
	*I(p.Add(a, v(u(c))+56)) = aF
	V = aF - l3
	bJ = *I(p.Add(a, v(u(c))+52))
	*I(p.Add(a, v(u(c))+52)) = V<<20&1072693248 | bJ&-1073740801 | V<<10&1047552
	*J(p.Add(a, v(u(c))+40)) = -1
	*I(p.Add(a, v(u(c))+36)) = l1
	W = (V&aE + l7) * 24
	X = *I(p.Add(a, v(u(f))+20))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4)))
	b5 = j(*U(p.Add(a, v(u(X))+28)))
	if v(base.I64_extend_i32_u(W)+base.I64_extend_i32_u(aG)) <= v(b5) {
		Z = X
		aa = aG
		goto j
	}
	Y = Fn59052(m, f, W)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if Y != 0 {
		goto T
	}
	aH = 0
U:
	*I(p.Add(a, v(u(c))+64)) = aH
	ab = *I(p.Add(a, v(u(f))+20))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 40, 4)))
	ac = l3 * 40
	b6 = j(*U(p.Add(a, v(u(ab))+28)))
	if v(base.I64_extend_i32_u(aI)+base.I64_extend_i32_u(ac)) <= v(b6) {
		ae = ab
		af = aI
		goto k
	}
	ad = Fn59052(m, f, ac)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if ad != 0 {
		goto V
	}
	aJ = 0
W:
	q = 0
	*I(p.Add(a, u(c))) = q
	*I(p.Add(a, v(u(c))+68)) = aJ
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), u(q))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 4))) = q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(204), 4))), u(q))
	bO = Fn56947(m, f, q)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 4))) = x
	*I(p.Add(a, v(u(c))+284)) = x
	*I(p.Add(a, v(u(c))+276)) = bO
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(280), 4))), u(x))
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 384, 8))) = r
	*I(p.Add(a, v(u(c))+312)) = -1
	*J(p.Add(a, v(u(c))+304)) = r
	*J(p.Add(a, v(u(c))+288)) = r
	*J(p.Add(a, v(u(c))+120)) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c+392)), 0, 8))) = r
	aK = *I(p.Add(a, v(u(c))+48))
	if aK&3584 == x {
		goto X
	}
	bQ = Fn54806(m, c)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+320)) = bQ
	bS = Fn54717(m, c)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, base.MemoryEA(m, v(u(bU)), 44, 4))) = bS
	bV = *I(p.Add(a, v(u(c))+48))
	aL = bV
Y:
	if aL&128 == 0 {
		goto Z
	}
	Fn54319(m, c)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
Z:
	aN = 0
	*J(p.Add(a, v(u(c))+192)) = aN
	*J(p.Add(a, v(u(c))+180)) = aN
	bX = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 2))) = h(bX)
	*I(p.Add(a, v(u(c))+176)) = c + 180
	*I(p.Add(a, v(u(c))+188)) = c + 192
	m.G0 = d + 48
	return c
l:
	if ag != 0 {
		goto b
	}
	goto e
a:
	return 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4))) = D + 416
	c = C + D
	goto p
o:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 4)))
	C = A
	D = aU
	goto f
r:
	G = aY
	goto s
u:
	K = a0
	goto v
w:
	an = am - K
	goto x
h:
	aC = aB
	R = 0
	goto P
c:
	bx = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < by {
		goto aa
	}
	bz = *I(p.Add(a, u(e)))
	bA = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, bz, bA&2147483647)
	a = m.M
aa:
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto a
y:
	a6 = 0
	a7 = *I(p.Add(a, k[55]))
	a8 = *I(p.Add(a, k[56]))
	Fn7948(m, d+32, a7, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	goto z
A:
	ar = a1
	goto B
d:
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(g+11)), 0, 1))))
	if bi < 0 {
		goto ab
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = bj
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, v(u(d))+16)) = b1
	az = l
ac:
	if -1 < base.I32_extend8_s(az) {
		goto ad
	}
	bs = *I(p.Add(a, v(u(d))+32))
	bt = *I(p.Add(a, v(u(d))+40))
	Fn9018(m, bs, bt&2147483647)
	a = m.M
ad:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 4))) = bu
	b3 = *J(p.Add(a, v(u(d))+16))
	*J(p.Add(a, v(u(d))+32)) = b3
	bv = Fn7962(m, d+32, 9359917)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto c
	}
	aA = i(*B(p.Add(a, v(u(d))+43)))
	if bv == 0 {
		aB = aA
		goto h
	}
	g = g + 12
	l = aA
	goto C
D:
	o = bc
	goto E
F:
	as = be
	goto G
H:
	at = bg
	goto I
J:
	w = bh
	goto K
L:
	L = w
	goto M
O:
	Q = av - aw
	goto i
ab:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	Fn7948(m, d+16, bk, bl)
	a = m.M
	bm = m.ExcPending
	if bm == 0 {
		br = i(*B(p.Add(a, v(u(d))+43)))
		az = br
		goto ac
	}
	bn = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 43, 1))))
	if -1 < bo {
		goto ae
	}
	bp = *I(p.Add(a, v(u(d))+32))
	bq = *I(p.Add(a, v(u(d))+40))
	Fn9018(m, bp, bq&2147483647)
	a = m.M
ae:
	{
		m.ExcTag = u(bn)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto c
R:
	aD = 2
	goto S
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 40, 4))) = aa + W
	aH = Z + aa
	goto U
T:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 40, 4)))
	Z = Y
	aa = bL
	goto j
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 40, 4))) = af + ac
	aJ = ae + af
	goto W
V:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 40, 4)))
	ae = ad
	af = bN
	goto k
X:
	*I(p.Add(a, v(u(c))+320)) = 0
	aL = aK
	goto Y
}
func Fn60535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var aa, cc, e, cd, aR, aS, aT, aU, aV, aW, ag, ah, ai, aj, ak, al i
	var am, an, ao, ap, aq, ar, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 i
	var ab, a7, as, at, au, av, aw, ax, ay, az, r, aA, aB, F, G, J i
	var aC, K, a8, a9, ba, ac, bb, bc, bd, ce, cf, y, s, w, k, b i
	var L, N, O, aD, be, bf, bg, ad, bh, bi, bj, cg, ch, z, t, g i
	var x, f, bk, bl, aE, bm, ae, bn, bo, ci, bp, bq, br, c, cj, bs i
	var bt, bu, d, aF, ck, bv, cl, cm, cn, P, Q, bw, A, bx, o, by i
	var bz, aG, bA, bB, bC, co, bD, cp, cq, aH, bE, bF, bG, bH, cr, bI i
	var cs, ct, R, bJ, l, bK, cu, bL, bM, bN, bO, bP, bQ, aI, bR, cv i
	var cw, cx, S, bS, aJ, aK, cy, bT, cz, cA, cB, U, V, bU, C, bV i
	var q, bW, bX, aL, bY, bZ, b0, cC, b1, cD, cE, aM, b2, b3, b4, b5 i
	var cF, b6, cG, cH, W, b7, n, b8, cI, aN, aO, aP, af, b9, cJ, cK i
	var cL, X, ca, cM, cN, Y, cO, cP, D, E, Z, cb, aQ i
	_ = ci
	aa = 0
	cc = m.G0
	e = cc - 192
	m.G0 = e
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	if aa < cd {
		aQ = aa
		goto k
	}
	if l5 == 0 {
		goto H
	}
	aR = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = aR
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = aR
H:
	if l3 == -1 {
		goto I
	}
	aS = l2 + l3<<1
J:
	if l1 == -1 {
		goto K
	}
	aT = l0 + l1<<1
L:
	aU = l4 & 4096
	aV = 8
	aW = 0
	ag = aW
	ah = aW
	ai = aS
	aj = aT
	ak = l2
	al = l0
	am = l2
	an = l0
	ao = l0
	ap = l2
	aq = aa
	ar = aa
p:
	aX = ag
	aY = ah
	aZ = ai
	a0 = aj
	a1 = ak
	a2 = al
	a3 = am
	a4 = an
	a5 = ap
	a6 = -1
	ab = aq
	a7 = ar
M:
	as = aX
	at = aY
	au = aZ
	av = a0
	aw = a1
	ax = a2
	ay = a3
	az = a4
	r = a5
	aA = a6
	aB = -1
	F = a7
N:
	if -1 < aB {
		y = as
		s = av
		w = ax
		k = az
		b = aB
		goto q
	}
	G = as
	J = av
	aC = ax
	K = az
O:
	if K == J {
		goto P
	}
	a8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	a9 = 0
	if base.B2i32(aU == a9)&base.B2i32(J != a9) != 0 {
		goto r
	}
	if a8 != 0 {
		goto r
	}
P:
	if G != 0 {
		goto Q
	}
	y = 0
	s = J
	w = aC
	k = K
	b = -1
q:
	if -1 < aA {
		z = at
		t = au
		g = aw
		x = ay
		f = aA
		goto s
	}
	L = at
	N = au
	O = aw
	aD = ay
R:
	if O == N {
		goto S
	}
	be = i(*H(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 2))))
	bf = 0
	if base.B2i32(aU == bf)&base.B2i32(N != bf) != 0 {
		goto t
	}
	if be != 0 {
		goto t
	}
S:
	if L != 0 {
		goto T
	}
	z = 0
	t = N
	g = O
	x = aD
	f = -1
s:
	if b != f {
		goto U
	}
	bk = 0
	if b < bk {
		Z = bk
		goto f
	}
	if k == s {
		goto V
	}
	bl = 0
W:
	if y != 0 {
		goto X
	}
	aE = k
Y:
	if aE == 0 {
		ag = y
		ah = z
		ai = t
		aj = s
		ak = g
		al = w
		am = x
		an = k
		ap = r
		aq = ab
		ar = F
		goto p
	}
	if g == t {
		goto Z
	}
	bm = 0
aa:
	if z != 0 {
		goto ab
	}
	ae = g
ac:
	if ae != 0 {
		goto ad
	}
	bn = ao
ae:
	if ae != 0 {
		goto af
	}
	bo = r
ag:
	ag = y
	ah = z
	ai = t
	aj = s
	ak = g
	al = w
	am = x
	an = k
	ao = bn
	ap = bo
	aq = ab
	ar = F
	goto p
k:
	m.G0 = e + 192
	return aQ
I:
	aS = 0
	goto J
K:
	aT = 0
	goto L
f:
	if l5 == 0 {
		aQ = Z
		goto k
	}
	cb = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = (ao - l0) >> (uint(cb) % 32)
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = (r - l2) >> (uint(cb) % 32)
	aQ = Z
	goto k
ah:
	if l4&32768 == 0 {
		D = f
		E = b
		goto e
	}
	if u(b) < 55296 {
		D = f
		E = b
		goto e
	}
	if u(f) < 55296 {
		D = f
		E = b
		goto e
	}
	if 56319 < u(b) {
		goto u
	}
	if k == s {
		goto u
	}
	cM = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	if cM&64512 == 56320 {
		Y = b
		goto v
	}
u:
	if b&2147482624 != 56320 {
		goto w
	}
	if w == k+-2 {
		goto w
	}
	cN = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+-4)), 0, 2))))
	if cN&64512 == 55296 {
		Y = b
		goto v
	}
w:
	Y = b + -10240
v:
	if 56319 < u(f) {
		goto x
	}
	if g == t {
		goto x
	}
	cO = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if cO&64512 == 56320 {
		D = f
		E = Y
		goto e
	}
x:
	if f&2147482624 != 56320 {
		goto y
	}
	if x == g+-2 {
		goto y
	}
	cP = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+-4)), 0, 2))))
	if cP&64512 == 55296 {
		D = f
		E = Y
		goto e
	}
y:
	D = f + -10240
	E = Y
e:
	Z = E - D
	goto f
r:
	y = G
	s = J
	w = aC
	k = K + 2
	b = a8
	goto q
Q:
	ba = G
	ac = e + 160 | aV + G*12
ai:
	bb = ba + -1
	bc = ac + -12
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ac+-20)), 0, 4)))
	if bd == 0 {
		ba = bb
		ac = bc
		goto ai
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(ac+-16)), 0, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	G = bb
	J = cf
	aC = bd
	K = ce
	goto O
t:
	z = L
	t = N
	g = O + 2
	x = aD
	f = be
	goto s
T:
	bg = L
	ad = e + 128 | aV + L*12
aj:
	bh = bg + -1
	bi = ad + -12
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ad+-20)), 0, 4)))
	if bj == 0 {
		bg = bh
		ad = bi
		goto aj
	}
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(ad+-16)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 0, 4)))
	L = bh
	N = ch
	O = cg
	aD = bj
	goto R
U:
	if 0 <= b {
		goto ak
	}
	Z = -1
	goto f
V:
	bl = ab
	goto W
X:
	aE = bl
	goto Y
Z:
	bm = F
	goto aa
ab:
	ae = bm
	goto ac
ad:
	bn = aE
	goto ae
af:
	bo = ae
	goto ag
ak:
	if !(0 <= f) {
		Z = 1
		goto f
	}
	ci = base.B2i32(b&2147481600 != 55296)
	if b&2147481600 != 55296 {
		c = b
		goto c
	}
	if b&1024 != 0 {
		goto al
	}
	if k == s {
		c = b
		goto c
	}
	bp = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	if bp&64512 != 56320 {
		c = b
		goto c
	}
	c = b<<10 + bp + -56613888
c:
	cj = base.B2i32(f&2147481600 != 55296)
	if f&2147481600 != 55296 {
		d = f
		goto d
	}
	if f&1024 != 0 {
		goto am
	}
	if g == t {
		d = f
		goto d
	}
	bs = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if bs&64512 != 56320 {
		d = f
		goto d
	}
	d = f<<10 + bs + -56613888
d:
	if y != 0 {
		goto z
	}
	aF = e + 188
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4))) = 0
	if 55295 < u(c) {
		goto an
	}
	ck = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(c)>>4)&268435454)), 11302144, 2))))
	P = ck<<2 + c&31
g:
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(P<<1)), 11302144, 2))))
	if Q&8 != 0 {
		goto ao
	}
	if Q&2 == 0 {
		R = c
		goto l
	}
	R = c + base.I32_extend16_s(Q)>>7
l:
	if R == c {
		goto ap
	}
	bJ = 0
aq:
	l = R ^ bJ
a:
	if l < 0 {
		goto z
	}
	if b&2147481600 != 55296 {
		bL = g
		bM = r
		bN = f
		goto A
	}
	if b&1024 != 0 {
		goto ar
	}
	bO = g
	bP = r
	bQ = f
	aI = k + 2
as:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 168, 4))) = s
	*I(p.Add(a, v(u(e))+164)) = aI
	*I(p.Add(a, v(u(e))+160)) = w
	if 31 < u(l) {
		goto at
	}
	if l != 0 {
		goto au
	}
	S = 0
h:
	bS = 1
	aJ = e + 64
	aX = bS
	aY = z
	aZ = t
	a0 = aJ + S<<(uint(bS)%32)
	a1 = bO
	a2 = aJ
	a3 = x
	a4 = aJ
	a5 = bP
	a6 = bQ
	ab = aI
	a7 = F
	goto M
al:
	bq = k + -4
	if u(bq) < u(w) {
		c = b
		goto c
	}
	br = i(*H(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 2))))
	if br&64512 != 55296 {
		c = b
		goto c
	}
	c = b + br<<10 + -56613888
	goto c
am:
	bt = g + -4
	if u(bt) < u(x) {
		d = f
		goto d
	}
	bu = i(*H(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 2))))
	if bu&64512 != 55296 {
		d = f
		goto d
	}
	d = f + bu<<10 + -56613888
	goto d
z:
	if z != 0 {
		goto B
	}
	aK = e + 188
	*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4))) = 0
	if 55295 < u(d) {
		goto av
	}
	cy = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(d)>>4)&268435454)), 11302144, 2))))
	U = cy<<2 + d&31
i:
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(U<<1)), 11302144, 2))))
	if V&8 != 0 {
		goto aw
	}
	if V&2 == 0 {
		W = d
		goto m
	}
	W = d + base.I32_extend16_s(V)>>7
m:
	if W == d {
		goto ax
	}
	b7 = 0
ay:
	n = W ^ b7
b:
	if n < 0 {
		goto B
	}
	if cj == 0 {
		goto az
	}
	aN = k
	aO = r
	aP = b
	af = g
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 4))) = t
	*I(p.Add(a, v(u(e))+132)) = af
	*I(p.Add(a, v(u(e))+128)) = x
	if 31 < u(n) {
		goto aA
	}
	if n != 0 {
		goto aB
	}
	X = 0
j:
	ca = 1
	as = y
	at = ca
	au = e + X<<(uint(ca)%32)
	av = s
	aw = e
	ax = w
	ay = e
	az = aN
	r = aO
	aA = -1
	aB = aP
	F = af
	goto N
an:
	if 65535 < u(c) {
		goto aC
	}
	if u(c) < 56320 {
		goto aD
	}
	bv = 0
aE:
	cl = i(*H(p.Add(a, base.MemoryEA(m, v(u(bv+i(u(c)>>4)&268435454)), 11302144, 2))))
	P = cl<<2 + c&31
	goto g
aC:
	if u(c) <= 1114111 {
		goto aF
	}
	P = 3596
	goto g
aD:
	bv = 640
	goto aE
aF:
	if !(u(c) <= 919551) {
		P = 13368
		goto g
	}
	cm = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(c)>>10)&4194302)), 11306304, 2))))
	cn = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(c)>>4)&126+cm<<1)), 11302144, 2))))
	P = cn<<2 + c&31
	goto g
D:
	l = 105
	goto a
aG:
	l = c ^ -1
	goto a
ao:
	bw = i(u(Q)>>3) & 8190
	A = bw + 11298050
	bx = i(*T(p.Add(a, base.MemoryEA(m, v(u(bw)), 11298048, 2))))
	o = bx & 65535
	if -1 < bx {
		goto aH
	}
	if l4&7 != 0 {
		goto aI
	}
	if c == 73 {
		goto D
	}
	if c == 304 {
		*I(p.Add(a, u(aF))) = 11296400
		l = 2
		goto a
	}
n:
	if o&512 == 0 {
		goto aJ
	}
	l = c ^ -1
	goto a
aK:
	if c == 304 {
		goto D
	}
	goto n
aH:
	if o&128 == 0 {
		goto n
	}
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(o&127)), 11296144, 1))))
	bz = 2
	if o&256 != 0 {
		goto aL
	}
	aG = A + by<<1
aM:
	bA = i(*H(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 2))))
	bB = i(u(bA)>>4) & 15
	if bB == 0 {
		goto n
	}
	*I(p.Add(a, u(aF))) = aG + bA&15<<1 + 2
	l = bB
	goto a
aI:
	if c != 73 {
		goto aK
	}
	l = 305
	goto a
aL:
	aG = A + by<<(uint(bz)%32) + bz
	goto aM
aJ:
	if Q&2 == 0 {
		goto E
	}
	if o&16 == 0 {
		goto E
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(o&15)), 11296144, 1))))
	if o&256 != 0 {
		goto aN
	}
	co = i(*H(p.Add(a, base.MemoryEA(m, v(u(A+bC<<1)), 0, 2))))
	aH = co
aO:
	if o&1024 != 0 {
		goto aP
	}
	bE = aH
aQ:
	l = bE + c
	goto a
E:
	if o&2 == 0 {
		goto aR
	}
	bF = 1
aS:
	bG = -1
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(j(bG<<(uint(bF)%32))^j(bG))&o)), 11296144, 1))))
	if o&256 != 0 {
		goto aT
	}
	cr = i(*H(p.Add(a, base.MemoryEA(m, v(u(A+bH<<1)), 0, 2))))
	R = cr
	goto l
aN:
	bD = A + bC<<2
	cp = i(*H(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 2))))
	cq = i(*H(p.Add(a, base.MemoryEA(m, v(u(bD)), 2, 2))))
	aH = cp<<16 | cq
	goto aO
aP:
	bE = 0 - aH
	goto aQ
aR:
	if o&1 == 0 {
		goto aG
	}
	bF = 0
	goto aS
aT:
	bI = A + bH<<2
	cs = i(*H(p.Add(a, base.MemoryEA(m, v(u(bI)), 0, 2))))
	ct = i(*H(p.Add(a, base.MemoryEA(m, v(u(bI)), 2, 2))))
	R = cs<<16 | ct
	goto l
ap:
	bJ = -1
	goto aq
A:
	bO = bL
	bP = bM
	bQ = bN
	aI = k
	goto as
ar:
	bK = -2
	cu = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+-4)), 0, 2))))
	bL = g + bK
	bM = r + bK
	bN = cu
	goto A
at:
	if 65535 < u(l) {
		goto aU
	}
	*H(p.Add(a, v(u(e))+64)) = h(l)
	S = 1
	goto h
au:
	bR = l << 1
	if bR == 0 {
		S = l
		goto h
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 188, 4)))
	base.MemoryCopy(m, e+64, cv, bR)
	S = l
	goto h
aU:
	cw = l&1023 | 56320
	*H(p.Add(a, v(u(e))+66)) = h(cw)
	cx = i(u(l)>>10) + -10304
	*H(p.Add(a, v(u(e))+64)) = h(cx)
	S = 2
	goto h
B:
	goto ah
av:
	if 65535 < u(d) {
		goto aV
	}
	if u(d) < 56320 {
		goto aW
	}
	bT = 0
aX:
	cz = i(*H(p.Add(a, base.MemoryEA(m, v(u(bT+i(u(d)>>4)&268435454)), 11302144, 2))))
	U = cz<<2 + d&31
	goto i
aV:
	if u(d) <= 1114111 {
		goto aY
	}
	U = 3596
	goto i
aW:
	bT = 640
	goto aX
aY:
	if !(u(d) <= 919551) {
		U = 13368
		goto i
	}
	cA = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(d)>>10)&4194302)), 11306304, 2))))
	cB = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(d)>>4)&126+cA<<1)), 11302144, 2))))
	U = cB<<2 + d&31
	goto i
F:
	n = 105
	goto b
aZ:
	n = d ^ -1
	goto b
aw:
	bU = i(u(V)>>3) & 8190
	C = bU + 11298050
	bV = i(*T(p.Add(a, base.MemoryEA(m, v(u(bU)), 11298048, 2))))
	q = bV & 65535
	if -1 < bV {
		goto a0
	}
	if l4&7 != 0 {
		goto a1
	}
	if d == 73 {
		goto F
	}
	if d == 304 {
		*I(p.Add(a, u(aK))) = 11296400
		n = 2
		goto b
	}
o:
	if q&512 == 0 {
		goto a2
	}
	n = d ^ -1
	goto b
a3:
	if d == 304 {
		goto F
	}
	goto o
a0:
	if q&128 == 0 {
		goto o
	}
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(q&127)), 11296144, 1))))
	bX = 2
	if q&256 != 0 {
		goto a4
	}
	aL = C + bW<<1
a5:
	bY = i(*H(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 2))))
	bZ = i(u(bY)>>4) & 15
	if bZ == 0 {
		goto o
	}
	*I(p.Add(a, u(aK))) = aL + bY&15<<1 + 2
	n = bZ
	goto b
a1:
	if d != 73 {
		goto a3
	}
	n = 305
	goto b
a4:
	aL = C + bW<<(uint(bX)%32) + bX
	goto a5
a2:
	if V&2 == 0 {
		goto G
	}
	if q&16 == 0 {
		goto G
	}
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q&15)), 11296144, 1))))
	if q&256 != 0 {
		goto a6
	}
	cC = i(*H(p.Add(a, base.MemoryEA(m, v(u(C+b0<<1)), 0, 2))))
	aM = cC
a7:
	if q&1024 != 0 {
		goto a8
	}
	b2 = aM
a9:
	n = b2 + d
	goto b
G:
	if q&2 == 0 {
		goto ba
	}
	b3 = 1
bb:
	b4 = -1
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(j(b4<<(uint(b3)%32))^j(b4))&q)), 11296144, 1))))
	if q&256 != 0 {
		goto bc
	}
	cF = i(*H(p.Add(a, base.MemoryEA(m, v(u(C+b5<<1)), 0, 2))))
	W = cF
	goto m
a6:
	b1 = C + b0<<2
	cD = i(*H(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 2))))
	cE = i(*H(p.Add(a, base.MemoryEA(m, v(u(b1)), 2, 2))))
	aM = cD<<16 | cE
	goto a7
a8:
	b2 = 0 - aM
	goto a9
ba:
	if q&1 == 0 {
		goto aZ
	}
	b3 = 0
	goto bb
bc:
	b6 = C + b5<<2
	cG = i(*H(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 2))))
	cH = i(*H(p.Add(a, base.MemoryEA(m, v(u(b6)), 2, 2))))
	W = cG<<16 | cH
	goto m
ax:
	b7 = -1
	goto ay
az:
	if f&1024 == 0 {
		aN = k
		aO = r
		aP = b
		af = g + 2
		goto C
	}
	b8 = -2
	cI = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+-4)), 0, 2))))
	aN = k + b8
	aO = r + b8
	aP = cI
	af = g
	goto C
aA:
	if 65535 < u(n) {
		goto bd
	}
	*H(p.Add(a, u(e))) = h(n)
	X = 1
	goto j
aB:
	b9 = n << 1
	if b9 == 0 {
		X = n
		goto j
	}
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 188, 4)))
	base.MemoryCopy(m, e, cJ, b9)
	X = n
	goto j
bd:
	cK = n&1023 | 56320
	*H(p.Add(a, v(u(e))+2)) = h(cK)
	cL = i(u(n)>>10) + -10304
	*H(p.Add(a, u(e))) = h(cL)
	X = 2
	goto j
}
func Fn61156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var aT, bD, f, aU, bE, ab, aV, bF, bG, bH, ac, G, J, K, bI, bJ i
	var bK, ad, aW, ae, af, aX, ag, h, aY, ah, o, y, L, aZ, N, O i
	var z, j, a0, ai, a1, a2, q, bL, bM, P, k, a3, bN, bO, a4, a5 i
	var d, c, A, e, bP, bQ, bR, Q, R, a6, a7, bS, C, T, a8, bT i
	var a9, r, ba, bU, bV, bW, aj, ak, al, bb, bX, bc, bd, bY, be, l i
	var bZ, am, bf, bg, b0, b1, U, bh, bi, n, g, an, ao, ap, aq, b2 i
	var b3, bj, bk, bl, ar, as, at, b4, b5, b6, b7, bm, bn, bo, bp, V i
	var D, E, au, av, bq, aw, W, b8, ax, ay, b9, az, aA, br, bs, bt i
	var aB, ca, bu, bv, bw, bx, aC, cb, X, by, s, t, w, x, Y, aD i
	var bz, aE, aF, cc, aG, Z, aH, aI, aJ, bA, aK, aL, aa, aM, aN, aO i
	var cd, bB, aP, F, aQ, aR, aS, bC i
	_, _ = bI, bP
	aT = 0
	bD = m.G0
	f = bD - 1136
	m.G0 = f
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 48, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 18, 1))) = b(aT)
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	if -1 < aV {
		ac = aT
		goto q
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 300, 4)))
	ac = bH
q:
	G = l2 + aV<<8&32512 + bF
	J = l2 + ac + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = J
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	bI = base.B2i32(K == 255)
	if K == 255 {
		goto r
	}
	ad = K
	aW = 1
s:
	if u(J) < u(G) {
		goto t
	}
	ae = 0
	aK = aU
	aL = J
	aa = -1
	aM = ae
	aN = ae
	aO = ae
c:
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 14, 1))))
	if cd&128 != 0 {
		goto u
	}
	bB = aa
v:
	aP = aL
	F = aM
	aQ = aN
	aR = aO
	aS = bB
d:
	if F == 0 {
		goto e
	}
	if F == 0 {
		goto e
	}
	base.MemoryCopy(m, aQ, aR, F)
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 1))) = b(base.B2i32(aP == G))
	bC = aS
w:
	m.G0 = f + 1136
	return bC
r:
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 1, 1))))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 2, 1))))
	ad = bJ<<8 | bK
	aW = 3
	goto s
t:
	if K == 255 {
		goto x
	}
	af = 1
y:
	aX = ad + af
	ag = l4 - aX
	if ag < 0 {
		goto z
	}
	h = ad
A:
	if l5&264 != 0 {
		goto B
	}
	aY = 1
C:
	ah = l3 + aW
	o = 0
	y = J
	L = o
	aZ = -1
	N = o
	O = o
	z = o
	j = o
	a0 = o
	ai = o
D:
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	a2 = base.I32_extend8_s(a1)
	q = *I(p.Add(a, v(u(l1))+32))
	bL = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 2))))
	if u(bL) < 127 {
		goto E
	}
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 1, 1))))
	P = a1<<8&32512 | bM
	k = y + 2
F:
	if a2 <= -1 {
		goto G
	}
	d = 0
	c = k
	A = P
f:
	e = d + A
	bP = base.B2i32(254 < u(e))
	if u(e) < 255 {
		goto H
	}
	bQ = 255
	*B(p.Add(a, v(u(f))+16)) = b(bQ)
	bR = i(u(e) >> 8)
	*B(p.Add(a, v(u(f))+17)) = b(bR)
H:
	if 254 < u(e) {
		goto I
	}
	Q = 1
J:
	if 254 < u(e) {
		goto K
	}
	R = f + 16 | 2
L:
	*B(p.Add(a, v(u(f))+18)) = b(e)
	if u(d) <= u(L) {
		goto g
	}
	a6 = d - L
	if a6 == 0 {
		goto g
	}
	base.MemoryCopy(m, R+Q+L, z, a6)
g:
	a7 = c + A
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 1))))
	if bS != 0 {
		goto M
	}
	bc = a7
	bd = q
N:
	bY = i(*H(p.Add(a, base.MemoryEA(m, v(u(bd)), 44, 2))))
	be = bc + bY
	l = be + ac
	if u(l) <= u(G) {
		goto O
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(bZ)), 456, 4)))
	bf = Fn9478(m, am)
	a = m.M
	if 64 < u(bf) {
		goto P
	}
	bg = am
Q:
	*I(p.Add(a, u(f))) = bg
	Fn52178(m, 126, 64, f)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto h
	}
	b1 = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(b1+496)), 0, 4))) = 126
	bC = 32738
	goto w
x:
	af = 3
	goto y
z:
	h = l4 - af
	goto A
B:
	aY = -1
	goto C
i:
	aK = q
	aL = l
	aa = bA
	aM = N
	aN = O
	aO = z
	goto c
j:
	bA = 1
	goto i
b:
	if Z == 0 {
		goto R
	}
	aP = l
	F = aI
	aQ = aG
	aR = aH
	aS = Z
	goto d
S:
	if Y != 0 {
		goto T
	}
	aG = aF
	Z = aD
	aH = c
	aI = U
	goto b
E:
	P = a2 & 127
	k = y + 1
	goto F
G:
	if P == 0 {
		d = a0
		c = k
		A = 0
		goto f
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if a3 == 255 {
		goto U
	}
	a4 = k + 1
	a5 = a3
V:
	d = P
	c = a4
	A = a5
	goto f
U:
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))))
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))))
	a4 = k + 3
	a5 = bN<<8 | bO
	goto V
I:
	Q = 3
	goto J
K:
	R = f + 16
	goto L
M:
	C = q
	T = a7
W:
	a8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(C+42)), 0, 2))))
	if a8&16 != 0 {
		goto X
	}
	r = T
Y:
	if a8&41 == 0 {
		goto Z
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if ba == 255 {
		goto aa
	}
	aj = ba
	ak = r + 1
k:
	al = ak + aj
ab:
	bb = C + 28
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+76)), 0, 1))))
	if bX != 0 {
		C = bb
		T = al
		goto W
	}
	bc = al
	bd = bb
	goto N
X:
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	a9 = T + 1
	if bT == 0 {
		al = a9
		goto ab
	}
	r = a9
	goto Y
Z:
	bW = i(*H(p.Add(a, base.MemoryEA(m, v(u(C+44)), 0, 2))))
	aj = bW
	ak = r
	goto k
aa:
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1, 1))))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 2, 1))))
	aj = bU<<8 | bV
	ak = r + 3
	goto k
O:
	U = be - c
	if u(ai) < u(d) {
		Y = aZ
		aD = j
		bz = ai
		goto l
	}
	bh = h - d
	if u(h) < u(bh) {
		goto ac
	}
	bi = bh
ad:
	if u(h) < u(e) {
		goto ae
	}
	n = A
af:
	g = n + d
	an = ah + d
	if ab == 0 {
		goto ag
	}
	if n != 0 {
		goto ah
	}
ai:
	D = an
	E = c
m:
	if u(h) <= u(e) {
		goto aj
	}
	au = -1
	av = 0
	bq = i(*B(p.Add(a, v(u(q))+20)))
	switch bq + -15 {
	case 0, 2:
		goto ak
	case 1:
		s = av
		t = au
		w = j
		x = g
		goto a
	default:
	}
	if bq != 1 {
		s = av
		t = au
		w = j
		x = g
		goto a
	}
ak:
	aw = D + (h - e)
	W = D
al:
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if b8 != 32 {
		ay = W
		goto am
	}
	ax = W + 1
	if u(ax) < u(aw) {
		W = ax
		goto al
	}
	ay = ax
am:
	if ay == aw {
		bw = aw
		goto n
	}
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	if 32 <= u(b9) {
		s = av
		t = au
		w = j
		x = g
		goto a
	}
	goto j
P:
	bg = am + bf + -64
	goto Q
h:
	return 0
l:
	aE = Q + d
	if aE == 0 {
		goto an
	}
	base.MemoryCopy(m, l7, R, aE)
an:
	*I(p.Add(a, u(l6))) = l
	aF = l7 + aE
	if u(l) < u(G) {
		y = l
		L = d
		aZ = Y
		N = U
		O = aF
		z = c
		j = aD
		a0 = e
		ai = bz
		goto D
	}
	goto S
ac:
	bi = 0
	goto ad
ae:
	n = bi
	goto af
a:
	Y = t
	aD = w
	bz = x - s
	goto l
o:
	if V <= 0 {
		s = bp
		t = V
		w = j
		x = g
		goto a
	}
	bA = V
	goto i
ah:
	ar = an
	as = n
	at = c
ao:
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab+b4)), 0, 1))))
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab+b6)), 0, 1))))
	bm = b5 - b7
	if bm != 0 {
		bp = as
		V = bm
		goto o
	}
	bn = 1
	bo = as + -1
	if bo == 0 {
		D = ah + g
		E = c + n
		goto m
	}
	ar = ar + bn
	as = bo
	at = at + bn
	goto ao
ag:
	if n == 0 {
		goto ai
	}
	ao = an
	ap = n
	aq = c
ap:
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))))
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))))
	bj = b2 - b3
	if bj != 0 {
		bp = ap
		V = bj
		goto o
	}
	bk = 1
	bl = ap + -1
	if bl == 0 {
		D = ah + g
		E = c + n
		goto m
	}
	ao = ao + bk
	ap = bl
	aq = aq + bk
	goto ap
p:
	if l5&258 != 0 {
		goto aq
	}
	X = j
ar:
	if -1 < X {
		aG = O
		Z = X
		aH = z
		aI = N
		goto b
	}
	by = 0
	s = by
	t = by
	w = X
	x = g
	goto a
n:
	if ag < 1 {
		goto p
	}
	bx = 0
	aC = Fn55796(m, q+28, E, bw, ag, l5, f+8)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto h
	}
	if aC < 0 {
		s = bx
		t = bx
		w = aC
		x = g
		goto a
	}
	aG = O
	Z = aC
	aH = z
	aI = N
	goto b
aj:
	if u(e) <= u(h) {
		bw = D
		goto n
	}
	if i(u(l5)>>7)&base.B2i32(l4 == aX) != 0 {
		goto p
	}
	az = g
	aA = E
as:
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if br != 32 {
		bu = br
		bv = az
		goto at
	}
	bs = 1
	bt = az + bs
	aB = aA + bs
	if u(aB) < u(E+(e-h)) {
		az = bt
		aA = aB
		goto as
	}
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	bu = ca
	bv = bt
at:
	if 32 < u(bu&255) {
		goto j
	}
	s = 0
	t = -1
	w = j
	x = bv
	goto a
aq:
	X = aY
	goto ar
T:
	cc = *I(p.Add(a, v(u(l1))+32))
	aK = cc
	aL = l
	aa = Y
	aM = U
	aN = aF
	aO = c
	goto c
R:
	aJ = Q + d
	if aJ == 0 {
		goto au
	}
	base.MemoryCopy(m, l7, R, aJ)
au:
	aP = l
	F = U
	aQ = l7 + aJ
	aR = c
	aS = 0
	goto d
u:
	bB = 0 - aa
	goto v
}
func Fn61189(m *base.Module, l0 int32, l1 int32) int32 {
	var g u
	a := m.M
	var c, bm, bn, au, av, aw, bo, bp, bq, br, bs, bt, bu, bv, bw, bx i
	var by, ax, V, ay, bz, az, bA, bB, bC, bD, aA, bE, q, bF, W, X i
	var C, Y, Z, aB, bG, bH, bI, aC, bJ, aD, bK, h, E, bL, aE, bM i
	var bN, bO, bP, bQ, bR, bS, bT, bU, G, w, bV, aF, aa, aG, ab, bW i
	var bX, aH, aI, aJ, bY, bZ, b0, b1, b2, b3, aK, b4, b5, b6, aL, aM i
	var b7, b8, aN, b9, e, ca, aO, cb, cc, aP, aQ, aR, aS, cd, ce, cf i
	var cg, ch, ci, cj, K, x, ck, aT, ac, aU, ad, cl, cm, o, cn, ae i
	var aV, co, cp, cq, aW, cr, cs, ct, aX, aY, af, ag, ah, ai, aZ, cu i
	var cv, cw, L, cx, r, N, l, aj, ak, a0, cy, cz, cA, s, cB, cC i
	var cD, cE, cF, O, y, cG, a1, al, a2, am, cH, cI, cJ, cK, cL, cM i
	var an, cN, cO, P, z, cP, a3, ao, a4, ap, cQ, cR, cS, Q, A, cT i
	var a5, aq, a6, ar, cU, cV, as, cW, cX, cY, cZ, a7, at, c0, c1, c2 i
	var a8 i
	var a9, c3, n, c4, c5, c6, c7, c8, c9, R, da, ba, db, bb, dc, dd j
	var de, df, dg, dh, di, dj, dk, dl, t, bc, bd, be, k, bf, dm, dn j
	var bg, bh, bi f
	var bj, bk, bl d
	_, _, _, _, _, _, _, _, _ = bI, bX, cf, cm, cA, cI, cR, cV, c1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 529, 1))))
	if bm&128 != 0 {
		bn = m.G1
		au = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(bn+496)), 0, 4))) = au
		return au
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 602, 1))))
	aw = 1
	bo = Fn61077(m, l0, aw, aw)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		bq = m.G1
		br = *I(p.Add(a, base.MemoryEA(m, v(u(bq+496)), 0, 4)))
		return br
	}
	a9 = *J(p.Add(a, v(u(c))+88))
	if a9 == -1 {
		goto z
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 561, 1))))
	if bs != 1 {
		n = a9
		goto A
	}
z:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(bt)), 40, 8)))
	n = c3
A:
	c4 = *J(p.Add(a, v(u(c))+256))
	if c4 != 1 {
		goto e
	}
	c5 = *J(p.Add(a, v(u(c))+248))
	if c5 != 1 {
		goto e
	}
	bu = *I(p.Add(a, v(u(l0))+4))
	c6 = *J(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 8)))
	if c6 != 1 {
		goto e
	}
	as = 135
i:
	cW = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(cW+496)), 0, 4))) = as
j:
	cX = 0
	cY = *I(p.Add(a, base.MemoryEA(m, 0, 14890220, 4)))
	cZ = m.G1
	a7 = cZ + 496
	at = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	if cY < cX {
		goto B
	}
	Fn61084(m, 1, l0, l1, n, at)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
B:
	c1 = Fn61078(m, l0, 1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*I(p.Add(a, u(a7))) = at
	a8 = at
C:
	return a8
a:
	return 0
e:
	bv = *I(p.Add(a, v(u(l0))+4))
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(bv)), 32, 8)))
	c8 = *J(p.Add(a, v(u(c))+240))
	if !(v(c7) < v(c8)) {
		as = 136
		goto i
	}
	bw = Fn61079(m, l0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != 0 {
		goto j
	}
	c9 = *J(p.Add(a, v(u(c))+152))
	if c9 == 0 {
		goto k
	}
	by = i(*B(p.Add(a, v(u(c))+19)))
	if by == 0 {
		goto k
	}
	ax = 0
	V = ax
	ay = ax
D:
	bz = *I(p.Add(a, v(u(c))+416))
	az = bz + V
	bA = Fn61186(m, az, l1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = Fn61185(m, l0, az, l1, bA, -1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != 0 {
		goto j
	}
	aA = ay + 1
	bE = i(*B(p.Add(a, v(u(c))+19)))
	if u(aA) < u(bE) {
		V = V + 12
		ay = aA
		goto D
	}
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	bF = *I(p.Add(a, v(u(c))+304))
	if bF != 0 {
		goto E
	}
	aI = 0
F:
	aJ = *I(p.Add(a, v(u(c))+500))
	if aJ == 0 {
		goto G
	}
	bY = m.T0[aJ].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4))) = bY
G:
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 1))))
	if b0&32 != 0 {
		goto H
	}
	b1 = *I(p.Add(a, v(u(c))+480))
	b2 = m.T0[b1].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 != 0 {
		o = aI
		goto l
	}
	aK = *I(p.Add(a, v(u(l0))+4))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 48, 4)))
	b5 = *I(p.Add(a, v(u(l0))+280))
	*I(p.Add(a, v(u(aK))+48)) = b4 + b5
H:
	b6 = *I(p.Add(a, v(u(c))+308))
	if b6 == 0 {
		goto I
	}
	aL = *I(p.Add(a, u(l0)))
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(aL)), 96, 8)))
	aM = *I(p.Add(a, u(l0)))
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 412, 4)))
	b8 = *I(p.Add(a, v(u(aM))+308))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(b7+b8*68+-36)), 0, 4)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 4, 4)))
	e = l1 + b9
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 20, 1))))
	switch ca + -2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto N
	default:
		be = 0
	case 6:
		goto O
	case 7:
		goto P
	case 8:
		goto Q
	case 9:
		goto R
	case 10:
		goto S
	case 11:
		goto T
	case 12:
		goto U
	}
V:
	k = be
b:
	if v(k) < v(bb) {
		goto W
	}
	bf = k
X:
	*J(p.Add(a, v(u(aL))+96)) = bf
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4))) = 1031
	*J(p.Add(a, v(u(l0))+224)) = n
	aR = *I(p.Add(a, v(u(l0))+4))
	dm = *J(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 8)))
	*J(p.Add(a, u(aR))) = dm + 1
	aS = 0
	cd = *I(p.Add(a, base.MemoryEA(m, 0, 14890220, 4)))
	if cd < aS {
		goto Y
	}
	Fn61084(m, 1, l0, l1, n, 0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
Y:
	cf = Fn61078(m, l0, 1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = i(*B(p.Add(a, v(u(c))+596)))
	if ch != 1 {
		a8 = aS
		goto C
	}
	Fn61073(m, l0)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	return 0
l:
	cn = m.G1
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(cn+496)), 0, 4)))
	aV = ae + -128
	if 30 < u(aV) {
		goto Z
	}
	if i(1)<<(uint(aV)%32)&1073741953 != 0 {
		goto m
	}
Z:
	if ae == 121 {
		goto m
	}
	co = *I(p.Add(a, u(l0)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 456, 4)))
	Fn61061(m, 126, cp)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aW = *I(p.Add(a, u(l0)))
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 200, 1))))
	cs = cr | 2
	*B(p.Add(a, v(u(aW))+200)) = b(cs)
	Fn60824(m, l0, 0, 514145, 195)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4))) = 1029
	as = ae
	goto i
n:
	if E == 0 {
		goto f
	}
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 732, 4)))
	K = cj + h*36
aa:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	aT = 0
	ac = x & 2147483647
	if ac == 1 {
		goto ab
	}
	aU = x + -1
ac:
	if ac == 2147483647 {
		goto ad
	}
	ad = aU
ae:
	cl = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, K, i(0), 4))), base.Ui32(x), base.Ui32(ad)))
	if x != cl {
		goto aa
	}
	if ad != 0 {
		goto f
	}
	if ck != 0 {
		goto af
	}
	if -1 < x {
		goto f
	}
af:
	cm = Fn9368(m, K, ac)
	a = m.M
f:
	o = h
	goto l
E:
	W = 0
	X = W
	C = W
	Y = W
	R = 0
	Z = 24
ag:
	da = *J(p.Add(a, v(u(c))+152))
	if j(v(da)>>(uint(R)%64))&1 == 0 {
		goto g
	}
	if av&1 != 0 {
		goto ah
	}
	h = base.I32_wrap_i64(R)
	E = 0
o:
	bL = *I(p.Add(a, v(u(c))+412))
	aE = bL + h*68
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 6, 1))))
	if bM&128 == 0 {
		goto ai
	}
	bN = Fn60970(m, l0, h, q, l1, n)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		goto p
	}
	goto n
aj:
	aI = aH
	goto F
g:
	aH = C + 1
	ba = R + 1
	db = j(*U(p.Add(a, v(u(c))+304)))
	if v(ba) < v(db) {
		X = X + 36
		C = aH
		Y = Y + 352
		R = ba
		Z = Z + 68
		goto ag
	}
	goto aj
ah:
	aB = *I(p.Add(a, v(u(l0))+96))
	if aB == 0 {
		goto ak
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aB+Y)), 0, 4)))
	if bG != 0 {
		h = C
		E = 0
		goto o
	}
ak:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 732, 4)))
	bI = Fn9563(m, bH+X, 0)
	a = m.M
	aC = 1
	bJ = *I(p.Add(a, v(u(c))+412))
	aD = bJ + Z
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	*I(p.Add(a, u(aD))) = bK + aC
	h = C
	E = aC
	goto o
p:
	if E == 0 {
		goto g
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 732, 4)))
	G = bU + h*36
al:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	aF = 0
	aa = w & 2147483647
	if aa == 1 {
		goto am
	}
	aG = w + -1
an:
	if aa == 2147483647 {
		goto ao
	}
	ab = aG
ap:
	bW = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, G, i(0), 4))), base.Ui32(w), base.Ui32(ab)))
	if w != bW {
		goto al
	}
	if ab != 0 {
		goto q
	}
	if bV != 0 {
		goto aq
	}
	if -1 < w {
		goto q
	}
aq:
	bX = Fn9368(m, G, aa)
	a = m.M
q:
	goto g
ai:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 60, 4)))
	bQ = Fn61062(m, l0, h, q, l1, n)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = m.T0[bP].(func(*base.Module, i, i, i, i) i)(m, l0, h, q, bQ)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != 0 {
		goto n
	}
	goto p
am:
	aG = aF
	goto an
ao:
	ab = aF
	goto ap
d:
	bc = 0
	if bc < t {
		goto ar
	}
	bd = bc
as:
	be = bd
	goto V
U:
	dl = j(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	t = dl
	goto d
R:
	dk = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	k = dk
	goto b
Q:
	dj = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	t = dj
	goto d
N:
	bj = d(0)
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	if base.F64_le(bk, bj) != 0 {
		goto at
	}
	bl = bk
au:
	k = base.I64_trunc_sat_f64_u(bl)
	goto b
M:
	bg = f(0)
	bh = *F(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if base.F32_le(bh, bg) != 0 {
		goto av
	}
	bi = bh
aw:
	k = base.I64_trunc_sat_f32_u(bi)
	goto b
T:
	dh = j(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	di = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	k = dh | di<<16
	goto b
S:
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	cb = i(*B(p.Add(a, u(e))))
	cc = i(*B(p.Add(a, v(u(e))+1)))
	aP = aO&255<<16 | cb | cc<<8
	if aO < 0 {
		goto ax
	}
	aQ = aP
ay:
	t = base.I64_extend_i32_s(aQ)
	goto d
P:
	dg = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))))
	k = dg
	goto b
L:
	df = j(*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))))
	t = df
	goto d
O:
	de = j(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	k = de
	goto b
K:
	dd = j(*T(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	t = dd
	goto d
J:
	dc = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	k = dc
	goto b
ax:
	aQ = aP | -16777216
	goto ay
av:
	bi = bg
	goto aw
at:
	bl = bj
	goto au
ar:
	bd = t
	goto as
W:
	bf = bb
	goto X
ab:
	aU = aT
	goto ac
ad:
	ad = aT
	goto ae
m:
	aX = *I(p.Add(a, v(u(l0))+96))
	if aX == 0 {
		goto r
	}
	aY = *I(p.Add(a, v(u(c))+304))
	if aY == 0 {
		goto r
	}
	af = aX
	ag = 1
	ah = 0
	ai = aY
az:
	if af == 0 {
		L = ai
		goto s
	}
	aZ = af + ah
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	if cu == 0 {
		L = ai
		goto s
	}
	Fn52310(m, aZ, 1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *I(p.Add(a, v(u(c))+304))
	L = cw
s:
	if !(u(L) <= u(ag)) {
		cx = *I(p.Add(a, v(u(l0))+96))
		af = cx
		ag = ag + 1
		ah = ah + 352
		ai = L
		goto az
	}
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 4))) = o
	if o == 0 {
		goto c
	}
	r = o*36 + -36
	N = o*68 + -4
	l = o + -1
	aj = o*352 + -352
aA:
	dn = *J(p.Add(a, v(u(c))+152))
	if j(v(dn)>>(uint(base.I64_extend_i32_u(l))%64))&1 == 0 {
		goto h
	}
	ak = 0
	if av&1 == ak {
		s = ak
		goto t
	}
	a0 = *I(p.Add(a, v(u(l0))+96))
	if a0 == 0 {
		goto aB
	}
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(a0+aj)), 0, 4)))
	if cy != 0 {
		s = ak
		goto t
	}
aB:
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 732, 4)))
	cA = Fn9563(m, cz+r, 0)
	a = m.M
	s = 1
t:
	cB = *I(p.Add(a, v(u(c))+412))
	cC = i(*B(p.Add(a, base.MemoryEA(m, v(u(cB+N+-58)), 0, 1))))
	if cC&128 == 0 {
		goto aC
	}
	cD = Fn60971(m, l0, l, q, l1, n)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD == 0 {
		goto aD
	}
	if s == 0 {
		goto c
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 732, 4)))
	O = cF + r
aE:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	cG = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	a1 = 0
	al = y & 2147483647
	if al == 1 {
		goto aF
	}
	a2 = y + -1
aG:
	if al == 2147483647 {
		goto aH
	}
	am = a2
aI:
	cH = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, O, i(0), 4))), base.Ui32(y), base.Ui32(am)))
	if y != cH {
		goto aE
	}
	if am != 0 {
		goto u
	}
	if cG != 0 {
		goto aJ
	}
	if -1 < y {
		goto u
	}
aJ:
	cI = Fn9368(m, O, al)
	a = m.M
u:
	goto c
v:
	r = r + -36
	N = N + -68
	l = l + -1
	aj = aj + -352
	goto aA
aK:
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 732, 4)))
	Q = cS + r
aL:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	a5 = 0
	aq = A & 2147483647
	if aq == 1 {
		goto aM
	}
	a6 = A + -1
aN:
	if aq == 2147483647 {
		goto aO
	}
	ar = a6
aP:
	cU = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, Q, i(0), 4))), base.Ui32(A), base.Ui32(ar)))
	if A != cU {
		goto aL
	}
	if ar != 0 {
		goto w
	}
	if cT != 0 {
		goto aQ
	}
	if -1 < A {
		goto w
	}
aQ:
	cV = Fn9368(m, Q, aq)
	a = m.M
w:
	goto c
h:
	if l != 0 {
		goto v
	}
	goto c
x:
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 732, 4)))
	P = cO + r
aR:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	a3 = 0
	ao = z & 2147483647
	if ao == 1 {
		goto aS
	}
	a4 = z + -1
aT:
	if ao == 2147483647 {
		goto aU
	}
	ap = a4
aV:
	cQ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, P, i(0), 4))), base.Ui32(z), base.Ui32(ap)))
	if z != cQ {
		goto aR
	}
	if ap != 0 {
		goto y
	}
	if cP != 0 {
		goto aW
	}
	if -1 < z {
		goto y
	}
aW:
	cR = Fn9368(m, P, ao)
	a = m.M
y:
	goto h
aD:
	if s == 0 {
		goto h
	}
	goto x
aC:
	cJ = Fn61062(m, l0, l, q, l1, n)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *I(p.Add(a, v(u(c))+412))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cL+N)), 0, 4)))
	an = m.T0[cM].(func(*base.Module, i, i, i, i) i)(m, l0, l, q, cJ)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if s&base.B2i32(an != 0) != 0 {
		goto aK
	}
	if an != 0 {
		goto aX
	}
	if s^1 == 0 {
		goto x
	}
aX:
	if l == 0 {
		goto c
	}
	if an != 0 {
		goto c
	}
	goto v
aF:
	a2 = a1
	goto aG
aH:
	am = a1
	goto aI
aS:
	a4 = a3
	goto aT
aU:
	ap = a3
	goto aV
aM:
	a6 = a5
	goto aN
aO:
	ar = a5
	goto aP
}
func Fn62534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aX, g, c, aY, k, aZ, e, ak, a0, n, a1, al, am, a2, x, a3 i
	var an, a4, E, o, y, a5, X, a6, z, a7, ao, ap, aq, Y, Z, aa i
	var ar, as, at, au, av, ab, aw, A, a8, d, a9, ax, ba, bb, ac, ay i
	var az, bc, bd, be, bf, bg, bh, bi, aA, bj, aB, aC, t, bk, bl, q i
	var C, w, bm, G, aD, bn, bo, ad, H, bp, h, aE, bq, br, bs, ae i
	var af, bt, aF, bu, bv, bw, bx, by, bz, bA, bB, aG, ag, bC, aH, bD i
	var bE, K, L, N, aI, bF, O, aJ, r, P, Q, R, bG, D, T, bH i
	var bI, bJ, bK, bL, U, ah, aK, l, aL, bM, s, V, aM, aN, ai, bN i
	var aO, W, aP, bO, aj, bP, bQ, bR, bS, bT, aQ, aR, aS, aT, bU, bV i
	var aU i
	var bW, bX, bY, bZ j
	var aV, aW, b0 f
	_, _ = a3, a7
	aX = m.G0
	g = aX - 32
	m.G0 = g
	c = Fn9782(m, g+8, l1, l2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	k = Fn12247(m, l0, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e != 0 {
		goto v
	}
	A = 0
d:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = Fn61767(m, a8, 20, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if d != 0 {
		goto w
	}
	ax = Fn9036(m, 4)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4))) = 9706628
	Fn9040(m, ax, 9706744, 3542)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
i:
	if -1 < base.I32_extend8_s(aS) {
		goto x
	}
	bU = *I(p.Add(a, u(c)))
	bV = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bU, bV&2147483647)
	a = m.M
x:
	m.G0 = g + 32
	if base.I32_extend8_s(aR) < 0 {
		goto y
	}
	aU = aQ + 8
z:
	return aU
v:
	ak = base.I32_popcnt(e)
	if 1 < u(ak) {
		goto A
	}
	n = (e + -1) & k
j:
	a1 = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(a1+n<<2)), 0, 4)))
	if al == 0 {
		A = n
		goto d
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if am == 0 {
		A = n
		goto d
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	a3 = base.B2i32(x < 0)
	if x < 0 {
		goto B
	}
	an = c
C:
	a4 = *I(p.Add(a, v(u(c))+4))
	if x < 0 {
		goto D
	}
	E = x
E:
	o = am
F:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if y == k {
		goto G
	}
	if 1 < u(ak) {
		goto H
	}
	X = y & (e + -1)
k:
	if X == n {
		goto g
	}
	A = n
	goto d
A:
	if u(k) < u(e) {
		n = k
		goto j
	}
	a0 = base.I32_rem_u_s(k, e)
	n = a0
	goto j
B:
	an = a2
	goto C
D:
	E = a4
	goto E
I:
	A = n
	goto d
g:
	aw = *I(p.Add(a, u(o)))
	if aw != 0 {
		o = aw
		goto F
	}
	goto I
G:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 19, 1))))
	a7 = base.B2i32(z < 0)
	if z < 0 {
		goto J
	}
	ao = z
K:
	if ao != E {
		goto g
	}
	ap = *I(p.Add(a, v(u(o))+8))
	if z < 0 {
		goto L
	}
	aq = o + 8
M:
	Y = 0
	if E == Y {
		ab = Y
		goto l
	}
	Z = aq
	aa = an
	ar = E
N:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	if as != at {
		goto O
	}
	au = 1
	av = ar + -1
	if av != 0 {
		Z = Z + au
		aa = aa + au
		ar = av
		goto N
	}
	ab = Y
l:
	if ab == 0 {
		aQ = o
		aR = z
		aS = x
		aT = ap
		goto i
	}
	goto g
H:
	if u(y) < u(e) {
		X = y
		goto k
	}
	a5 = base.I32_rem_u_s(y, e)
	X = a5
	goto k
J:
	ao = a6
	goto K
L:
	aq = ap
	goto M
O:
	ab = as - at
	goto l
e:
	aM = *I(p.Add(a, u(l0)))
	aN = aM + V<<2
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	if ai != 0 {
		goto P
	}
	bN = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, u(d))) = bN
	*I(p.Add(a, v(u(l0))+12)) = d
	*I(p.Add(a, u(aN))) = l0 + 12
	aO = *I(p.Add(a, u(d)))
	if aO == 0 {
		goto m
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	aP = s + -1
	if s&aP != 0 {
		goto Q
	}
	aj = W & aP
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(aM+aj<<2)), 0, 4))) = d
m:
	bQ = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = bQ + 1
	bR = i(*B(p.Add(a, v(u(c))+11)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 19, 1))))
	aQ = d
	aR = bT
	aS = bR
	aT = bS
	goto i
f:
	aL = l + -1
	if l&aL != 0 {
		goto R
	}
	s = l
	V = aL & k
	goto e
S:
	aH = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = af
	if aH == 0 {
		K = af
		goto T
	}
	Fn62536(m, C, aH)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *I(p.Add(a, u(l0)))
	K = bE
T:
	*I(p.Add(a, v(u(l0))+4)) = h
	if ae == 0 {
		goto U
	}
	base.MemoryFill(m, K, i(0), ae)
U:
	L = *I(p.Add(a, v(u(l0))+12))
	if L == 0 {
		goto o
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	aI = base.I32_popcnt(h)
	if 1 < u(aI) {
		goto V
	}
	O = N & (h + -1)
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(K+O<<2)), 0, 4))) = l0 + 12
	aJ = *I(p.Add(a, u(L)))
	if aJ == 0 {
		goto o
	}
	r = aJ
	P = L
	Q = O
W:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if 1 < u(aI) {
		goto X
	}
	D = R & (h + -1)
q:
	if D != Q {
		goto Y
	}
	U = r
	ah = Q
r:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if aK != 0 {
		r = aK
		P = U
		Q = ah
		goto W
	}
o:
	l = h
	goto f
Z:
	aG = *I(p.Add(a, u(l0)))
	ag = 0
	*I(p.Add(a, u(l0))) = ag
	if aG == ag {
		goto aa
	}
	Fn62536(m, C, aG)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
aa:
	*I(p.Add(a, u(C))) = 0
	l = ag
	goto f
b:
	by = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	bz = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < bz {
		goto ab
	}
	bA = *I(p.Add(a, u(c)))
	bB = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bA, bB&2147483647)
	a = m.M
ab:
	{
		m.ExcTag = u(by)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto a
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = k
	ac = 0
	*I(p.Add(a, u(d))) = ac
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 1))) = b(ac)
	*I(p.Add(a, v(u(g))+24)) = l0 + 16
	ay = d + 8
	az = g + 24
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if bc < ac {
		goto ac
	}
	bW = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8))) = bW
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = bd
ad:
	aV = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	aA = 1
	*B(p.Add(a, v(u(g))+28)) = b(aA)
	bj = *I(p.Add(a, v(u(l0))+20))
	aW = base.F32_convert_i32_u(bj + aA)
	if e == 0 {
		goto ae
	}
	if base.F32_lt(base.F32_mul(aV, base.F32_convert_i32_u(e)), aW) == 0 {
		s = e
		V = A
		goto e
	}
ae:
	aB = e<<1 | (base.B2i32(u(e) < 3) | base.B2i32(e&(e+-1) != 0))
	aC = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(aW, aV)))
	if u(aC) < u(aB) {
		goto af
	}
	t = aC
ag:
	if t == 1 {
		q = 2
		goto s
	}
	if t&(t+-1) != 0 {
		goto ah
	}
	q = t
s:
	C = l0 + 4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if u(w) < u(q) {
		h = q
		goto t
	}
	if u(w) <= u(q) {
		l = w
		goto f
	}
	bm = *I(p.Add(a, v(u(l0))+20))
	b0 = *F(p.Add(a, v(u(l0))+24))
	G = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(bm), b0)))
	if u(w) < 3 {
		goto u
	}
	if 1 < u(base.I32_popcnt(w)) {
		goto u
	}
	if u(G) < 2 {
		goto ai
	}
	aD = i(1) << (uint(32-base.I32_clz(G+-1)) % 32)
aj:
	ad = aD
ak:
	if u(ad) < u(q) {
		goto al
	}
	H = ad
am:
	if u(H) < u(w) {
		goto an
	}
	bp = *I(p.Add(a, u(C)))
	l = bp
	goto f
ac:
	be = *I(p.Add(a, u(c)))
	bf = *I(p.Add(a, v(u(c))+4))
	Fn7948(m, ay, be, bf)
	a = m.M
	bg = m.ExcPending
	if bg == 0 {
		goto ad
	}
	bh = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4))) = 0
	Fn62535(m, az, d)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto b
c:
	bw = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4))) = 0
	Fn62535(m, az, d)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto b
af:
	t = aB
	goto ag
ah:
	bk = Fn7927(m, t)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto c
	}
	q = bk
	goto s
t:
	if u(h) < 1073741824 {
		goto ao
	}
	aE = Fn9036(m, 4)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4))) = 9706648
	Fn9040(m, aE, 9706704, 3542)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto c
	}
	goto h
u:
	bn = Fn7927(m, G)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto c
	}
	ad = bn
	goto ak
ai:
	aD = G
	goto aj
an:
	if H == 0 {
		goto Z
	}
	h = H
	goto t
al:
	H = q
	goto am
ao:
	bs = *I(p.Add(a, v(u(l0))+8))
	ae = h << 2
	af = Fn61767(m, bs, ae, 0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto c
	}
	if af != 0 {
		goto S
	}
	aF = Fn9036(m, 4)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4))) = 9706628
	Fn9040(m, aF, 9706744, 3542)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto c
	}
	goto h
V:
	if u(N) < u(h) {
		O = N
		goto p
	}
	bF = base.I32_rem_u_s(N, h)
	O = bF
	goto p
X:
	if u(R) < u(h) {
		D = R
		goto q
	}
	bG = base.I32_rem_u_s(R, h)
	D = bG
	goto q
Y:
	T = K + D<<2
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if bH == 0 {
		*I(p.Add(a, u(T))) = P
		U = r
		ah = D
		goto r
	}
	bI = *I(p.Add(a, u(r)))
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = bI
	bJ = *I(p.Add(a, u(T)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 0, 4)))
	*I(p.Add(a, u(r))) = bK
	bL = *I(p.Add(a, u(T)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 4))) = r
	U = P
	ah = Q
	goto r
R:
	if !(u(l) <= u(k)) {
		s = l
		V = k
		goto e
	}
	bM = base.I32_rem_u_s(k, l)
	s = l
	V = bM
	goto e
P:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	*I(p.Add(a, u(d))) = bP
	*I(p.Add(a, u(ai))) = d
	goto m
Q:
	if u(W) < u(s) {
		aj = W
		goto n
	}
	bO = base.I32_rem_u_s(W, s)
	aj = bO
	goto n
y:
	aU = aT
	goto z
}
func Fn63660(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aZ, c, a0, V, g, G, w, a1, W, X, r, l, a2, Y, a3, Z i
	var x, y, aa, ab, K, z, a4, ac, a5, L, a6, ad, ae, N, n, O i
	var s, af, ag, ah, ai, A, C, aj, ak, a7, al, am, an, ao, D, a8 i
	var a9, ap, aq, ar, as, P, ba, bb, o, Q, at, bc, au, av, bd, be i
	var aw, bf, ax, ay, az, aA, aB, aC, bg, bh, aD, bi, aE, aF, bj, aG i
	var aH, bk, aI, aJ, aK, aL, aM, bl, aN, d, bm, bn, aO, q, f, bo i
	var bp, bq, R, br, bs, aP, bt, bu, bv, bw, E, bx, aQ, by, aR, T i
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, aS, bM, bN i
	var bO, bP, bQ, bR, bS, aT, aU, aV, t, bT, F, aW, aX, bU, bV, bW i
	var bX, bY, bZ, aY, e i
	var b0, b1, b2, b3, b4 j
	_, _ = bx, bT
	aZ = m.G0
	c = aZ - 48
	m.G0 = c
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 640, 4)))
	if a0 != 0 {
		goto m
	}
	e = 137
a:
	m.G0 = c + 48
	return e
m:
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(464), 4)))))
	g = 134
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18701332, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
	if u(w) < u(G) {
		e = g
		goto a
	}
	a1 = *I(p.Add(a, k[57]))
	if u(G+a1<<8) <= u(w) {
		e = g
		goto a
	}
	if w == 0 {
		e = g
		goto a
	}
	if (w-G)&255 != 0 {
		e = g
		goto a
	}
	W = *I(p.Add(a, v(u(l1))+520))
	if W == 0 {
		e = g
		goto a
	}
	*J(p.Add(a, v(u(l0))+32)) = base.I64_extend_i32_u(W)
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(1408), 4)))))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1768, 4)))
	l = *I(p.Add(a, v(u(l1))+1508))
	a2 = *I(p.Add(a, v(u(l1))+536))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 8, 4)))
	if Y&512 != 0 {
		goto n
	}
	a3 = i(*B(p.Add(a, v(u(l1))+540)))
	if a3 != 1 {
		goto o
	}
n:
	Z = 228345
	if l == 0 {
		x = Z
		goto b
	}
	if Y&1 == 0 {
		x = Z
		goto b
	}
p:
	aa = l0 + 40
	ab = l1 + 1412
	if aa == ab {
		goto c
	}
	if 95 < u(l+-1) {
		goto q
	}
	*I(p.Add(a, v(u(l0))+136)) = l
	if l == 0 {
		goto c
	}
	base.MemoryCopy(m, aa, ab, l)
c:
	*I(p.Add(a, v(u(l0))+404)) = r
	if 261 < u(r) {
		e = g
		goto a
	}
	K = l0 + 404
	if r == 0 {
		z = K
		goto d
	}
	if r == 0 {
		z = K
		goto d
	}
	base.MemoryCopy(m, l0+140, l1+1512, r)
	z = K
d:
	if X&3 != 2 {
		goto r
	}
	a4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(1408), 4)))))
	if X == a4 {
		goto s
	}
r:
	ac = 0
	*I(p.Add(a, v(u(l0))+404)) = ac
	*I(p.Add(a, v(u(l0))+136)) = ac
s:
	a5 = *I(p.Add(a, v(u(l0))+640))
	if a5 != 1 {
		goto t
	}
	L = *I(p.Add(a, v(u(l0))+136))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 740, 4)))
	if L != a6 {
		e = g
		goto a
	}
	ad = l0 + 644
	if L != 0 {
		goto u
	}
	al = 0
v:
	if al != 0 {
		e = g
		goto a
	}
t:
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(2200), 4)))))
	an = l0 + 408
	ao = l1 + 1772
	if an == ao {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1964, 4)))
	if 191 < u(D+-1) {
		goto w
	}
	*I(p.Add(a, v(u(l0))+600)) = D
	if D == 0 {
		goto e
	}
	base.MemoryCopy(m, an, ao, D)
e:
	*I(p.Add(a, v(u(l0))+624)) = l1 + 2212
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 3236, 4)))
	*I(p.Add(a, v(u(l0))+628)) = a8
	if am&3 != 2 {
		goto x
	}
	a9 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(2200), 4)))))
	if am == a9 {
		goto y
	}
x:
	ap = 0
	*I(p.Add(a, v(u(l0))+628)) = ap
	*I(p.Add(a, v(u(l0))+600)) = ap
y:
	aq = *I(p.Add(a, v(u(l1))+2184))
	ar = 34
	if u(aq) < u(ar) {
		goto z
	}
	as = ar
A:
	*I(p.Add(a, v(u(l0))+604)) = as
	b0 = *J(p.Add(a, v(u(l1))+2192))
	*J(p.Add(a, v(u(l0))+608)) = b0
	P = *I(p.Add(a, v(u(l1))+2204))
	if P == 0 {
		goto f
	}
	ba = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701404), 4)))))
	if u(ba) < u(P) {
		goto f
	}
	bb = *I(p.Add(a, base.MemoryEA(m, 0, 18701340, 4)))
	o = bb + P<<8
	if o == 256 {
		goto f
	}
	Q = o + -232
	at = o + -100
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	if bc != 0 {
		goto B
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(o+-84)), 0, 4)))
	*I(p.Add(a, v(u(l0))+616)) = Q + au
	aC = au
C:
	aG = aC
	aH = 128
D:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(Q+aH)), 0, 4)))
	aI = bk - aG
	aJ = 64
	if u(aI) < u(aJ) {
		goto E
	}
	aK = aJ
F:
	aL = aK
G:
	*I(p.Add(a, v(u(l0))+620)) = aL
	aM = *I(p.Add(a, v(u(l0))+404))
	if aM == 0 {
		goto g
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 3772, 4)))
	if bl == 0 {
		goto g
	}
	aN = l0 + 140
	d = Fn9782(m, c+36, aN, aM)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto H
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if aO < 0 {
		goto I
	}
	q = aO
J:
	f = Fn14961(m, c+12, q+1, c)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto i
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if bq < 0 {
		goto K
	}
	R = f
L:
	if q == 0 {
		goto j
	}
	if q == 0 {
		goto j
	}
	br = *I(p.Add(a, u(d)))
	bs = i(*S(p.Add(a, v(u(d))+11)))
	if bs < 0 {
		goto M
	}
	aP = d
N:
	base.MemoryCopy(m, R, aP, q)
j:
	bt = 58
	*H(p.Add(a, base.MemoryEA(m, v(u(R+q)), 0, 2))) = h(bt)
	bu = *I(p.Add(a, v(u(l1))+3772))
	Fn7985(m, c, bu)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto k
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	bx = base.B2i32(E < 0)
	if E < 0 {
		goto O
	}
	aQ = c
P:
	by = *I(p.Add(a, v(u(c))+4))
	if E < 0 {
		goto Q
	}
	aR = E
R:
	T = Fn7953(m, f, aQ, aR)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto S
	}
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*J(p.Add(a, u(T))) = 0
	aS = T + 8
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	*I(p.Add(a, u(aS))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = bM
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = b4
	bN = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < bN {
		goto T
	}
	bO = *I(p.Add(a, u(c)))
	bP = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bO, bP&2147483647)
	a = m.M
T:
	bQ = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < bQ {
		goto U
	}
	bR = *I(p.Add(a, u(f)))
	bS = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bR, bS&2147483647)
	a = m.M
U:
	aT = *I(p.Add(a, v(u(c))+28))
	aU = 261
	if aT < aU {
		goto V
	}
	aV = aU
W:
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	bT = base.B2i32(t < 0)
	if t < 0 {
		goto X
	}
	F = t
Y:
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = F
	aW = *I(p.Add(a, v(u(c))+24))
	if F == 0 {
		goto Z
	}
	if t < 0 {
		goto aa
	}
	aX = c + 24
ab:
	base.MemoryCopy(m, aN, aX, F)
Z:
	if -1 < t {
		goto ac
	}
	bU = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, aW, bU&2147483647)
	a = m.M
ac:
	bV = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < bV {
		goto g
	}
	bW = *I(p.Add(a, u(d)))
	bX = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bW, bX&2147483647)
	a = m.M
g:
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3240, 1))))
	*B(p.Add(a, v(u(l0))+632)) = b(bY)
	if V&3 != 2 {
		e = g
		goto a
	}
	bZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(464), 4)))))
	if V == bZ {
		goto ad
	}
	aY = 134
ae:
	e = aY
	goto a
b:
	y = Fn9478(m, x)
	a = m.M
	if 95 < u(y+-1) {
		goto af
	}
	*I(p.Add(a, v(u(l0))+136)) = y
	if y == 0 {
		goto l
	}
	base.MemoryCopy(m, l0+40, x, y)
l:
	*I(p.Add(a, v(u(l0))+404)) = 0
	z = l0 + 404
	goto d
o:
	if l != 0 {
		goto p
	}
	x = 228483
	goto b
af:
	*I(p.Add(a, v(u(l0))+136)) = 0
	goto l
q:
	*I(p.Add(a, v(u(l0))+136)) = 0
	goto c
u:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 1))))
	if ae != 0 {
		goto ag
	}
	aj = ad
	ak = 0
ah:
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	al = ak - a7
	goto v
ag:
	N = l0 + 41
	n = ad
	O = L + -1
	s = ae
ai:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if s&255 != af {
		A = n
		C = s
		goto h
	}
	if af == 0 {
		A = n
		C = s
		goto h
	}
	if O == 0 {
		A = n
		C = s
		goto h
	}
	ag = 1
	ah = n + ag
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if ai != 0 {
		N = N + ag
		n = ah
		O = O + -1
		s = ai
		goto ai
	}
	A = ah
	C = 0
h:
	aj = A
	ak = C & 255
	goto ah
w:
	*I(p.Add(a, v(u(l0))+600)) = 0
	goto e
z:
	as = aq
	goto A
f:
	*I(p.Add(a, v(u(l0))+616)) = 9359917
	aL = 0
	goto G
aj:
	bg = *I(p.Add(a, u(av)))
	bh = m.G1
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(bh+384)), 0, 4)))
	if aD != 0 {
		goto ak
	}
	aE = 0
al:
	if u(aE+-1) < u(bg) {
		goto am
	}
	aF = 128
an:
	bj = *I(p.Add(a, u(aA)))
	aG = bj
	aH = aF
	goto D
B:
	av = o + -92
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	be = m.G1
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(be+384)), 0, 4)))
	if aw != 0 {
		goto ao
	}
	ax = 0
ap:
	ay = *I(p.Add(a, u(at)))
	if u(ax+-1) < u(bd) {
		goto aq
	}
	az = Q
ar:
	aA = o + -84
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	*I(p.Add(a, v(u(l0))+616)) = az + aB
	if ay != 0 {
		goto aj
	}
	aC = aB
	goto C
ao:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 1968, 4)))
	ax = bf
	goto ap
aq:
	az = ay
	goto ar
ak:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 1968, 4)))
	aE = bi
	goto al
am:
	aF = 136
	goto an
E:
	aK = aI
	goto F
i:
	bI = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < bJ {
		goto as
	}
	bK = *I(p.Add(a, u(d)))
	bL = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bK, bL&2147483647)
	a = m.M
as:
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
H:
	return 0
I:
	q = bn
	goto J
K:
	R = bp
	goto L
M:
	aP = br
	goto N
k:
	bE = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bF {
		goto at
	}
	bG = *I(p.Add(a, u(f)))
	bH = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bG, bH&2147483647)
	a = m.M
at:
	{
		m.ExcTag = u(bE)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto i
S:
	bA = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < bB {
		goto au
	}
	bC = *I(p.Add(a, u(c)))
	bD = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bC, bD&2147483647)
	a = m.M
au:
	{
		m.ExcTag = u(bA)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	goto k
O:
	aQ = bw
	goto P
Q:
	aR = by
	goto R
V:
	aV = aT
	goto W
X:
	F = aV
	goto Y
aa:
	aX = aW
	goto ab
ad:
	aY = 0
	goto ae
}
func Fn65639(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aR, c, g, ar, as, at, j, aS, e, aT, au, aU, aV, f, av, aw i
	var aW, k, aX, ax, ay, az, Z, aA, aB, aa, ab, O, P, aY, ac, aZ i
	var Q, ad, a0, ae, a1, aC, r, af, a2, a3, A, a4, aD, ag, C, a5 i
	var R, a6, ah, ai, a7, aE, S, aF, a8, n, a9, G, ba, l, T, aG i
	var bb, bc, bd, aH, aI, be, bf, bg, bh, s, bi, bj, bk, aJ, aK, U i
	var aj, bl, ak, aL, bm, bn, t, w, bo, bp, bq, x, V, br, D, bs i
	var bt, J, E, al, bu, aM, aN, am, W, K, y, aO, L, z, bv, X i
	var bw, bx, by, F, aP, bz, N, aQ, an, ao, ap, bA, Y, bB, q, o i
	var bC, aq i
	_, _, _ = aX, aY, bw
	aR = m.G0
	c = aR - 1856
	m.G0 = c
	g = l2 - base.F64_lt(l0, d(0))
	ar = 6
	if g < ar {
		goto w
	}
	as = ar
x:
	if l1 == 1 {
		goto y
	}
	at = as
z:
	j = Fn65637(m, l0, 4, at, c+1852, c+1848, c+1844, c)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto e
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1852, 4)))
	if e != 9999 {
		goto A
	}
	if u(j) < u(c) {
		goto B
	}
	if u(j) < u(c+1840) {
		goto C
	}
B:
	Fn9058(m, j)
	a = m.M
C:
	aT = 48
	*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 2))) = h(aT)
	au = 1
	if l4 == 0 {
		aq = au
		goto i
	}
	aU = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(aU)
	aq = au
i:
	m.G0 = c + 1856
	return aq
w:
	as = g
	goto x
y:
	at = g
	goto z
e:
	return 0
A:
	if l4 == 0 {
		goto D
	}
	aV = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(aV)
D:
	f = l3 + l2
	if u(e+-101) < 4294967097 {
		goto E
	}
	av = 1
F:
	aw = av + base.B2i32(u(e+-11) < 4294967277)
	aW = *I(p.Add(a, v(u(c))+1844))
	k = aW - j
	if e < 1 {
		goto G
	}
	aX = base.B2i32(e < k)
	if e < k {
		goto H
	}
	ax = e
I:
	if g < ax {
		goto j
	}
	if u(e) < 16 {
		goto b
	}
	if e < k {
		goto b
	}
	*I(p.Add(a, v(u(c))+1852)) = e + -1
	aa = g
	ab = 0
k:
	O = aw ^ -1 - base.B2i32(1 < k) + aa
	P = 0
	aY = base.B2i32(P < O)
	if P < O {
		goto J
	}
	ac = P
K:
	if l4 == 0 {
		Q = ac
		goto l
	}
	if P < O {
		Q = ac
		goto l
	}
	aZ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(aZ)
	Q = 0
l:
	if k <= Q {
		r = j
		af = k
		goto m
	}
	if u(j) < u(c) {
		goto L
	}
	if u(j) < u(c+1840) {
		goto M
	}
L:
	Fn9058(m, j)
	a = m.M
M:
	ad = Fn65637(m, l0, 4, Q, c+1852, c+1848, c+1844, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto e
	}
	ae = *I(p.Add(a, v(u(c))+1852))
	*I(p.Add(a, v(u(c))+1852)) = ae + -1
	a1 = *I(p.Add(a, v(u(c))+1844))
	aC = a1 - ad
	if 0 < ae {
		r = ad
		af = aC
		goto m
	}
	*I(p.Add(a, v(u(c))+1852)) = 1 - ae
	r = ad
	af = aC
m:
	if l2 < 1 {
		A = l3
		goto n
	}
	a2 = *I(p.Add(a, v(u(c))+1848))
	if a2 == 0 {
		A = l3
		goto n
	}
	a3 = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(a3)
	A = l3 + 1
n:
	if u(A) < u(f) {
		goto N
	}
	ag = r
	C = A
O:
	if af < 2 {
		n = C
		goto c
	}
	if u(f) <= u(C) {
		n = C
		goto c
	}
	a5 = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(a5)
	R = C + 1
	a6 = *I(p.Add(a, v(u(c))+1844))
	if u(a6) <= u(ag) {
		n = R
		goto c
	}
	if u(f) <= u(R) {
		n = R
		goto c
	}
	ah = ag
	ai = R
P:
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))) = b(a7)
	aE = 1
	S = ai + aE
	aF = ah + aE
	a8 = *I(p.Add(a, v(u(c))+1844))
	if u(a8) <= u(aF) {
		n = S
		goto c
	}
	if u(S) < u(f) {
		ah = aF
		ai = S
		goto P
	}
	n = S
c:
	if u(f) <= u(n) {
		G = n
		goto Q
	}
	a9 = 101
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(a9)
	G = n + 1
Q:
	if ab&base.B2i32(u(G) < u(f)) != 1 {
		l = G
		goto R
	}
	ba = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(ba)
	l = G + 1
R:
	T = *I(p.Add(a, v(u(c))+1852))
	if T < 100 {
		goto o
	}
	if u(f) <= u(l) {
		goto o
	}
	aG = 100
	bb = base.I32_div_u_s(T, aG)
	bc = bb + 48
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(bc)
	bd = *I(p.Add(a, v(u(c))+1852))
	aH = base.I32_rem_s(bd, aG)
	*I(p.Add(a, v(u(c))+1852)) = aH
	aI = l + 1
	if u(f) <= u(aI) {
		s = aI
		goto f
	}
	be = base.I32_div_s(base.I32_extend8_s(aH), i(10))
	bf = be + 48
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))) = b(bf)
	s = l + 2
f:
	if u(f) <= u(s) {
		q = s
		o = r
		goto a
	}
	bi = *I(p.Add(a, v(u(c))+1852))
	bj = base.I32_rem_s(bi, i(10))
	bk = bj + 48
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(bk)
	q = s + 1
	o = r
a:
	if u(o) < u(c) {
		goto S
	}
	if u(o) < u(c+1840) {
		goto T
	}
S:
	Fn9058(m, o)
	a = m.M
T:
	bC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(bC)
	aq = q - l3
	goto i
E:
	av = 2
	goto F
b:
	aJ = 1
	if e < aJ {
		goto U
	}
	aK = aJ
V:
	U = base.B2i32(e < k) ^ -1 + (g + aK)
	if k <= U {
		t = j
		w = k
		goto W
	}
	if e < U {
		goto X
	}
	aj = e
Y:
	if l4 == 0 {
		ak = aj
		goto p
	}
	if e <= U {
		ak = aj
		goto p
	}
	bl = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(bl)
	ak = e
p:
	if u(j) < u(c) {
		goto Z
	}
	if u(j) < u(c+1840) {
		goto aa
	}
Z:
	Fn9058(m, j)
	a = m.M
aa:
	aL = Fn65637(m, l0, 5, ak-e, c+1852, c+1848, c+1844, c)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto e
	}
	bn = *I(p.Add(a, v(u(c))+1844))
	t = aL
	w = bn - aL
W:
	if w != 0 {
		goto ab
	}
	bo = 48
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(bo)
	q = l3 + 1
	o = t
	goto a
g:
	aB = 1
	*I(p.Add(a, v(u(c))+1852)) = aB - e
	aa = g + -1
	ab = aB
	goto k
q:
	if -15 < e {
		goto b
	}
	goto g
r:
	if g < e {
		goto s
	}
	if -2 < e {
		goto ac
	}
	if (base.B2i32(e != -2)|Z)&1 != 0 {
		goto g
	}
	goto b
j:
	Z = 0
	goto r
G:
	ay = 2
	az = k - e + ay
	if ay-e < g {
		goto ad
	}
	if az <= g {
		goto q
	}
	Z = base.B2i32(aw+3 <= g)
	goto r
H:
	ax = k + 1
	goto I
ad:
	if az <= g {
		goto q
	}
	goto j
s:
	*I(p.Add(a, v(u(c))+1852)) = e + -1
	aA = 0
	if e <= aA {
		goto g
	}
	aa = g
	ab = aA
	goto k
ac:
	if Z == 0 {
		goto b
	}
	goto s
J:
	ac = O
	goto K
N:
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(a4)
	aD = 1
	ag = r + aD
	C = A + aD
	goto O
o:
	if T < 10 {
		goto ae
	}
	if !(u(f) <= u(l)) {
		bg = base.I32_div_u_s(T, i(10))
		bh = bg + 48
		*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(bh)
		s = l + 1
		goto f
	}
ae:
	s = l
	goto f
U:
	aK = e
	goto V
X:
	aj = U
	goto Y
ab:
	if l2 < 1 {
		x = l3
		goto t
	}
	bp = *I(p.Add(a, v(u(c))+1848))
	if bp == 0 {
		x = l3
		goto t
	}
	bq = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(bq)
	x = l3 + 1
t:
	V = *I(p.Add(a, v(u(c))+1852))
	if 0 < V {
		K = V
		y = x
		goto d
	}
	if u(f) <= u(x) {
		D = x
		goto af
	}
	br = 48
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(br)
	D = x + 1
af:
	if w < 1 {
		J = V
		E = D
		goto u
	}
	if u(f) <= u(D) {
		J = V
		E = D
		goto u
	}
	bs = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(bs)
	bt = *I(p.Add(a, v(u(c))+1852))
	J = bt
	E = D + 1
u:
	if -1 < J {
		K = J
		y = E
		goto d
	}
	if u(f) <= u(E) {
		K = J
		y = E
		goto d
	}
	al = E
ag:
	bu = 48
	*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))) = b(bu)
	aM = *I(p.Add(a, v(u(c))+1852))
	aN = 1
	am = aM + aN
	*I(p.Add(a, v(u(c))+1852)) = am
	W = al + aN
	if -2 < aM {
		K = am
		y = W
		goto d
	}
	if u(W) < u(f) {
		al = W
		goto ag
	}
	K = am
	y = W
d:
	aO = 1
	if w < aO {
		goto v
	}
	if u(f) <= u(y) {
		goto v
	}
	L = y
	z = 1
ah:
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+z+-1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(bv)
	X = L + 1
	bw = base.B2i32(w <= z)
	if w <= z {
		F = X
		goto h
	}
	bx = *I(p.Add(a, v(u(c))+1852))
	if z != bx {
		F = X
		goto h
	}
	if u(f) <= u(X) {
		F = X
		goto h
	}
	by = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 1, 1))) = b(by)
	F = L + 2
h:
	aP = z + 1
	if w <= z {
		goto ai
	}
	if u(F) < u(f) {
		L = F
		z = aP
		goto ah
	}
ai:
	bz = *I(p.Add(a, v(u(c))+1852))
	N = F
	aQ = bz
	an = aP
aj:
	if aQ < an {
		q = N
		o = t
		goto a
	}
	if u(f) <= u(N) {
		q = N
		o = t
		goto a
	}
	ao = N
	ap = an
ak:
	bA = 48
	*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))) = b(bA)
	Y = ao + 1
	bB = *I(p.Add(a, v(u(c))+1852))
	if bB <= ap {
		q = Y
		o = t
		goto a
	}
	if u(Y) < u(f) {
		ao = Y
		ap = ap + 1
		goto ak
	}
	q = Y
	o = t
	goto a
v:
	N = y
	aQ = K
	an = aO
	goto aj
}
