package compare

// hunk is a run of changed words: a[as:ae] was replaced by b[bs:be]; either side may be empty.
type hunk struct{ as, ae, bs, be int }

// diffWords aligns two word lists with Myers' algorithm in linear space (the middle snake,
// then recursion). It gives up when more than limit words differ and reports truncated.
func diffWords(a, b []string, limit int) (hunks []hunk, truncated bool) {
	d := &differ{a: a, b: b, limit: limit}
	d.rec(0, len(a), 0, len(b))
	if d.over {
		return nil, true
	}
	// merge neighbours that touch
	var out []hunk
	for _, h := range d.hunks {
		if n := len(out); n > 0 && out[n-1].ae == h.as && out[n-1].be == h.bs {
			out[n-1].ae, out[n-1].be = h.ae, h.be
			continue
		}
		out = append(out, h)
	}
	return out, false
}

type differ struct {
	a, b   []string
	limit  int
	spent  int
	over   bool
	hunks  []hunk
	vf, vb []int
}

func (d *differ) emit(as, ae, bs, be int) {
	if as == ae && bs == be {
		return
	}
	d.hunks = append(d.hunks, hunk{as, ae, bs, be})
}

func (d *differ) rec(al, ah, bl, bh int) {
	if d.over {
		return
	}
	for al < ah && bl < bh && d.a[al] == d.b[bl] {
		al++
		bl++
	}
	for al < ah && bl < bh && d.a[ah-1] == d.b[bh-1] {
		ah--
		bh--
	}
	if al == ah || bl == bh {
		d.emit(al, ah, bl, bh)
		d.spent += (ah - al) + (bh - bl)
		if d.spent > d.limit {
			d.over = true
		}
		return
	}
	x, y, ok := d.middle(al, ah, bl, bh)
	if !ok {
		d.over = true
		return
	}
	d.rec(al, x, bl, y)
	d.rec(x, ah, y, bh)
}

// middle finds a point on an optimal path between the two ranges.
func (d *differ) middle(al, ah, bl, bh int) (int, int, bool) {
	n, m := ah-al, bh-bl
	delta := n - m
	odd := delta%2 != 0
	max := (n + m + 1) / 2
	size := 2*max + 2
	if len(d.vf) < size {
		d.vf, d.vb = make([]int, size), make([]int, size)
	}
	vf, vb := d.vf, d.vb
	off := max
	for i := range vf[:size] {
		vf[i], vb[i] = 0, 0
	}
	for dd := 0; dd <= max; dd++ {
		if dd > d.limit {
			return 0, 0, false
		}
		for k := -dd; k <= dd; k += 2 {
			var x int
			if k == -dd || (k != dd && vf[off+k-1] < vf[off+k+1]) {
				x = vf[off+k+1]
			} else {
				x = vf[off+k-1] + 1
			}
			y := x - k
			for x < n && y < m && d.a[al+x] == d.b[bl+y] {
				x++
				y++
			}
			vf[off+k] = x
			if odd {
				kb := delta - k
				if kb >= -(dd-1) && kb <= dd-1 && x+vb[off+kb] >= n {
					return al + x, bl + y, true
				}
			}
		}
		for k := -dd; k <= dd; k += 2 {
			var x int
			if k == -dd || (k != dd && vb[off+k-1] < vb[off+k+1]) {
				x = vb[off+k+1]
			} else {
				x = vb[off+k-1] + 1
			}
			y := x - k
			for x < n && y < m && d.a[ah-1-x] == d.b[bh-1-y] {
				x++
				y++
			}
			vb[off+k] = x
			if !odd {
				kf := delta - k
				if kf >= -dd && kf <= dd && vf[off+kf]+x >= n {
					return ah - x, bh - y, true
				}
			}
		}
	}
	return 0, 0, false
}
