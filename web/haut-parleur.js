/* SPDX-License-Identifier: EUPL-1.2 */
/* Son de la machine : file d'un quart de seconde ; part quand 60 ms sont prêtes, se tait quand elle est vide. */
class HautParleur extends AudioWorkletProcessor {
  constructor() {
    super();
    this.f = new Float32Array(16384); this.lu = this.n = this.v = 0; this.va = false;
    this.port.onmessage = ({ data }) => { for (const s of data) { if (this.n >= 11025) break; this.f[this.lu + this.n++ & 16383] = s / 32768; } };
  }
  process(_, [[s]]) {
    if (this.n >= 2646) this.va = true;
    for (let i = 0; i < s.length; i++) {
      if (this.va && this.n) { this.v = this.f[this.lu]; this.lu = this.lu + 1 & 16383; this.n--; } else { this.va = false; this.v *= .995; }
      s[i] = this.v;
    }
    return true;
  }
}
registerProcessor('haut-parleur', HautParleur);
