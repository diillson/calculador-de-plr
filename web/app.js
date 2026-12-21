// Calculador de PLR — interface web.
//
// Nenhuma regra de cálculo mora aqui: o formulário monta os mesmos argumentos
// da linha de comando e chama a CLI de verdade (Go compilado para
// WebAssembly). Este arquivo só cuida da tela.
'use strict';

const REPO = 'diillson/calculador-de-plr';
const PROGRAMA = 'calculador-de-plr';
const APELIDOS_PROGRAMA = new Set([PROGRAMA, './' + PROGRAMA, PROGRAMA + '.exe', '.\\' + PROGRAMA + '.exe', 'plr', 'plr_calculator', './plr_calculator']);
const MESES = ['', 'jan', 'fev', 'mar', 'abr', 'mai', 'jun', 'jul', 'ago', 'set', 'out', 'nov', 'dez'];
const MESES_LONGOS = ['', 'janeiro', 'fevereiro', 'março', 'abril', 'maio', 'junho', 'julho', 'agosto', 'setembro', 'outubro', 'novembro', 'dezembro'];
const TITULOS = { calcular: 'Calculadora', simular: 'Simulações', tabelas: 'Tabelas de IR', terminal: 'Terminal', baixar: 'Baixar' };

const $ = (s) => document.querySelector(s);
const $$ = (s) => [...document.querySelectorAll(s)];
const moeda = new Intl.NumberFormat('pt-BR', { style: 'currency', currency: 'BRL' });
const numero = new Intl.NumberFormat('pt-BR', { maximumFractionDigits: 2 });
const N2 = new Intl.NumberFormat('pt-BR', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
const R = (v) => moeda.format(v);
const pct = (v) => numero.format(v) + '%';
const curto = (v) => (v >= 1000 ? numero.format(Math.round(v / 100) / 10) + ' mil' : numero.format(v));
const escapar = (s) => String(s).replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]));
const periodo = (de, ate) => (de === ate ? MESES[de] : `${MESES[de]} a ${MESES[ate]}`);

const PADRAO = {
  modo: 'formula', salario: '7.000,00', multiplicador: '2', participacao: '83', meses: 12, inicio: 0,
  fixo: '', bruto: '', tabela: '', partModo: 'total', metas: [], metasPeso: false,
  aumentoOn: false, aumentos: [], criterio: 'proporcional', mesRef: 12,
  recebidoOn: false, jaRecebido: '', irRetido: '', pensaoOn: false, pensao: '',
};
const copiaPadrao = () => ({ ...PADRAO, aumentos: [], metas: [] });
const estado = copiaPadrao();
const CAMPOS_DINHEIRO = ['salario', 'fixo', 'bruto', 'jaRecebido', 'irRetido', 'pensao'];
let tabelas = [];
let ultimo = null;
let vista = 'calcular';
let resultadoVisivel = true;
const CORES_TRECHO = ['#3DE0FF', '#FFD23D', '#FF4D9D', '#8B5CFF', '#3DFFA0', '#FF8A3D'];
const CORES_FAIXA = ['#3DFFA0', '#3DE0FF', '#FFD23D', '#FF8A3D', '#FF4D9D'];
const COR = { bruto: '#FF8A3D', liq: '#3DFFA0', ir: '#FF4D9D', pen: '#8B5CFF', fora: '#3A3658' };
const comAlfa = (hex, a) => `rgba(${parseInt(hex.slice(1, 3), 16)},${parseInt(hex.slice(3, 5), 16)},${parseInt(hex.slice(5, 7), 16)},${a})`;

/* ================= núcleo (WASM) ================= */

async function carregarNucleo() {
  if (typeof Go === 'undefined') throw new Error('wasm_exec.js não foi carregado');
  const go = new Go();
  const pronto = new Promise((ok) => { globalThis.plrPronto = ok; });
  const resposta = await fetch('plr.wasm');
  if (!resposta.ok) throw new Error('plr.wasm: HTTP ' + resposta.status);
  const { instance } = await WebAssembly.instantiate(await resposta.arrayBuffer(), go.importObject);
  go.run(instance);
  await pronto;
}

const chamar = (nome, ...args) => JSON.parse(globalThis.plr[nome](...args));
const calcularDireto = (entrada) => chamar('calcular', JSON.stringify(entrada));
const semAnsi = (s) => s.replace(/\x1b\[[0-9;]*m/g, '');
const lerNumero = (texto) => { const r = chamar('numero', String(texto)); return r.ok ? r.valor : null; };

/* ================= formulário → argumentos da CLI ================= */

const aumentosValidos = () => (estado.aumentoOn ? estado.aumentos.filter((a) => a.valor.trim()) : []);
const inicioPadrao = () => 13 - estado.meses;

// Metas preenchidas, já no formato que a CLI lê: NOME:PONTOS ou NOME:PESOxATINGIMENTO.
function metasValidas() {
  if (estado.partModo !== 'metas') return [];
  const lista = [];
  for (const m of estado.metas) {
    const nome = m.nome.replace(/[:;]/g, ' ').trim();
    const valor = estado.metasPeso
      ? (m.peso.trim() && m.ating.trim() ? `${m.peso.trim()}x${m.ating.trim()}` : '')
      : m.pontos.trim();
    if (valor) lista.push(nome ? `${nome}:${valor}` : valor);
  }
  return lista;
}
const inicioEfetivo = () => (estado.meses === 12 ? 1 : estado.inicio || inicioPadrao());

function argumentos() {
  const a = [];
  const por = (flag, valor) => { const v = String(valor).trim(); if (v) a.push(flag, v); };
  if (estado.modo === 'bruto') {
    por('--bruto', estado.bruto);
  } else {
    por('-s', estado.salario);
    por('-m', estado.multiplicador);
    if (estado.partModo === 'metas') for (const m of metasValidas()) a.push('--meta', m);
    else por('-p', estado.participacao);
    a.push('-t', String(estado.meses));
    if (estado.meses < 12 && inicioEfetivo() !== inicioPadrao()) a.push('--inicio', String(inicioEfetivo()));
    const aumentos = aumentosValidos();
    for (const au of aumentos) a.push('--aumento', `${MESES[au.mes]}:${au.valor.trim()}${au.tipo === 'pct' ? '%' : ''}`);
    if (aumentos.length && estado.criterio !== 'proporcional') a.push('--criterio', estado.criterio === 'mes' ? MESES[estado.mesRef] : 'final');
    por('--fixo', estado.fixo);
  }
  if (estado.recebidoOn) { por('--ja-recebido', estado.jaRecebido); por('--ir-retido', estado.irRetido); }
  if (estado.pensaoOn) por('--pensao', estado.pensao);
  if (estado.tabela && tabelas.length && estado.tabela !== tabelas[0].id) a.push('--tabela', estado.tabela);
  return a;
}

const citar = (s) => (/^[\w.,:\/=+%-]+$/.test(s) ? s : "'" + s.replace(/'/g, "'\\''") + "'");
const linhaDeComando = () => [PROGRAMA, ...argumentos().map(citar)].join(' ');

function faltaPreencher() {
  if (estado.modo === 'bruto') return estado.bruto.trim() ? '' : 'Informe o valor bruto da PLR para ver o resultado.';
  if (!estado.salario.trim()) return 'Informe o seu salário para ver o resultado.';
  if (!estado.multiplicador.trim()) return 'Informe o multiplicador da PLR.';
  if (estado.partModo === 'metas') return metasValidas().length ? '' : 'Informe quanto ao menos uma meta somou.';
  if (!estado.participacao.trim()) return 'Informe a participação.';
  return '';
}

function recalcular() {
  $('#comando').textContent = linhaDeComando();
  gravarLink();
  const falta = faltaPreencher();
  if (falta) return mostrarAviso(falta, false);
  const saida = globalThis.plr.executar([...argumentos(), '--json']);
  if (saida.codigo !== 0) {
    const texto = semAnsi(saida.saida).split('\n')[0].replace(/^erro:\s*/, '');
    return mostrarAviso(texto.charAt(0).toUpperCase() + texto.slice(1) + '.', true);
  }
  ultimo = JSON.parse(saida.saida);
  $('#erro').hidden = true;
  $('#resultado').classList.remove('invalido');
  desenhar(ultimo);
}

function mostrarAviso(texto, erro) {
  const el = $('#erro');
  el.textContent = texto.replace(/\.\.$/, '.');
  el.classList.toggle('erro', erro);
  el.hidden = false;
  $('#resultado').classList.add('invalido');
  $('#v-liquido').textContent = 'R$ —';
  animados.delete($('#v-liquido'));
  $('#v-bruto').textContent = 'R$ —';
  animados.delete($('#v-bruto'));
  $('#resumo').textContent = '';
  fluxo.atualizar(null, 0);
  atualizarPilula();
}

/* ================= resultado ================= */

const animados = new WeakMap();
function animar(el, alvo, formato) {
  const de = animados.get(el) ?? alvo;
  animados.set(el, alvo);
  if (de === alvo || matchMedia('(prefers-reduced-motion: reduce)').matches) { el.textContent = formato(alvo); return; }
  const inicio = performance.now();
  const passo = (agora) => {
    if (animados.get(el) !== alvo) return;
    const t = Math.min(1, (agora - inicio) / 280);
    el.textContent = formato(de + (alvo - de) * (1 - Math.pow(1 - t, 3)));
    if (t < 1) requestAnimationFrame(passo);
  };
  requestAnimationFrame(passo);
}

function desenhar(r) {
  const e = r.entrada;
  const naConta = e.pensao > 0 ? r.liquidoAposPensao : r.liquido;
  animar($('#v-liquido'), naConta, R);
  $('#resumo').textContent = r.imposto > 0
    ? `de ${R(r.bruto)} brutos · ${R(r.imposto)} de imposto (${pct(r.aliquotaEfetiva)})`
    : `de ${R(r.bruto)} brutos · sem imposto a reter`;
  animar($('#v-bruto'), r.bruto, R);
  $('#resumo-barra').textContent = 'Você recebe ' + R(naConta);
  atualizarPilula();
  $('#formula').textContent = r.formula;
  desenharMetas(r);

  const fatias = [['liq', 'Líquido', naConta], ['ir', 'Imposto', r.imposto], ['pen', 'Pensão', e.pensao]].filter((f) => f[2] > 0);
  $('#divisao').innerHTML = fatias.map((f) => `<i class="${f[0]}" style="flex-grow:${f[2]}"></i>`).join('');
  $('#divisao-legenda').innerHTML = fatias
    .map((f) => `<span><i class="cor-${f[0]}"></i>${f[1]} <b>${pct(r.bruto ? (f[2] / r.bruto) * 100 : 0)}</b></span>`).join('');

  fluxo.atualizar(r, naConta);
  desenharConta(r, naConta);
  desenharCriterios(r);
  desenharTrilho(r);
  desenharAno(r);
  desenharGrafico(r);
  desenharMeses(r);
}

// "Como chegamos nesse valor": a conta em linhas, na ordem em que acontece.
function desenharConta(r, naConta) {
  const e = r.entrada;
  const linhas = [];
  const linha = (rotulo, valor, classe = '', detalhe = '') =>
    linhas.push(`<div class="${classe}"><dt>${rotulo}${detalhe ? `<small>${detalhe}</small>` : ''}</dt><dd>${valor}</dd></div>`);

  if (e.bruto > 0) {
    linha('PLR bruta informada', R(r.bruto));
  } else {
    if (r.metas && r.metas.length) {
      linha('Participação', pct(r.participacaoPct), '', `soma de ${r.metas.length} ${r.metas.length === 1 ? 'meta' : 'metas'}`);
      r.metas.forEach((m, k) => linha(escapar(m.nome || `Meta ${k + 1}`) + (m.peso ? ` · peso ${pct(m.peso)} × ${pct(m.atingimento)}` : ''), pct(m.pontos), 'sub'));
    }
    const fator = `${numero.format(e.multiplicador)} × ${pct(r.participacaoPct)}`;
    const comAumento = e.aumentos && e.aumentos.length > 0;
    const fracao = e.meses < 12 ? ` × ${e.meses}/12` : '';
    if (comAumento && r.criterio === 'proporcional') {
      linha('PLR bruta', R(r.bruto), '', `cada mês com o seu salário × ${fator} ÷ 12`);
      for (const t of r.trechos) linha(`${periodo(t.de, t.ate)} · ${t.meses} ${t.meses === 1 ? 'mês' : 'meses'} a ${R(t.salario)}`, R(t.bruto), 'sub');
    } else {
      const salario = r.salarioReferencia || e.salario;
      const origem = comAumento ? (r.criterio === 'final' ? 'salário final ' : `salário de ${MESES_LONGOS[+r.criterio]} `) : '';
      linha('PLR bruta', R(r.bruto), '', `${origem}${R(salario)} × ${fator}${fracao}`);
    }
    if (e.fixo > 0) linha(`inclui parcela fixa${e.meses < 12 ? ` (${e.meses}/12 de ${R(e.fixo)})` : ''}`, R((e.fixo * e.meses) / 12), 'sub');
  }

  if (r.baseCalculo !== r.bruto) {
    if (e.jaRecebido > 0) linha('+ PLR já recebida no ano', R(e.jaRecebido), 'sub');
    if (e.pensao > 0) linha('− pensão alimentícia', R(e.pensao), 'sub');
    linha('Base do imposto', R(r.baseCalculo), '', 'o imposto olha para o total do ano');
  }

  const regra = r.aliquota
    ? `${r.faixa}ª faixa: ${pct(r.aliquota)} da base − ${R(r.deducao)}`
    : `1ª faixa: isenta até ${R(r.tabela.faixas[0].ate)}`;
  if (e.irRetido > 0 || e.jaRecebido > 0) {
    linha('Imposto de renda', '− ' + R(r.imposto), 'menos', regra);
    linha('imposto do ano inteiro', R(r.impostoAno), 'sub');
    linha('− já descontado antes', R(e.irRetido), 'sub');
  } else if (r.imposto > 0) {
    linha('Imposto de renda', '− ' + R(r.imposto), 'menos', regra);
  } else {
    linha('Imposto de renda', '<span class="etiqueta">isento</span>', '', regra);
  }
  if (e.pensao > 0) linha('Pensão alimentícia', '− ' + R(e.pensao), 'menos');
  linha('Você recebe', R(naConta), 'total');
  $('#conta').innerHTML = linhas.join('');

  $('#proxima').textContent = r.proxima
    ? `Faltam ${R(r.proxima.falta)} na base para entrar na faixa de ${pct(r.proxima.aliquota)}.`
    : `Você está na última faixa: cada real a mais de PLR paga ${pct(r.aliquota)}.`;
}

// Barra colorida com o quanto cada meta soma até a participação final.
function desenharMetas(r) {
  const metas = r.metas || [];
  const total = r.participacaoPct || 0;
  $('#metas-total').textContent = metas.length ? pct(total) : '—';
  const resto = Math.max(0, 100 - total);
  $('#metas-barra').innerHTML = metas.map((m, k) => `<i style="--c:${CORES_TRECHO[k % CORES_TRECHO.length]};flex-grow:${m.pontos}" title="${escapar(m.nome || 'Meta ' + (k + 1))}: ${pct(m.pontos)}"></i>`).join('')
    + (resto ? `<i class="resto" style="flex-grow:${resto}"></i>` : '');
}

function desenharCriterios(r) {
  const cartao = $('#cartao-criterios');
  const alts = r.alternativas || [];
  cartao.hidden = alts.length < 2;
  if (cartao.hidden) return;
  const atual = alts.find((a) => a.escolhida);
  $('#criterios').innerHTML = alts.map((a) => {
    const dif = a.liquido - atual.liquido;
    const nota = a.escolhida ? '<em>em uso</em>' : `<em class="${dif >= 0 ? 'mais' : 'menos'}">${dif >= 0 ? '+' : '−'} ${R(Math.abs(dif))}</em>`;
    return `<button type="button" data-criterio="${a.criterio}" aria-pressed="${a.escolhida}">
      <span>${escapar(a.descricao)}<small>${R(a.bruto)} brutos</small></span><b>${R(a.liquido)}${nota}</b></button>`;
  }).join('');
}

/* ---------- fluxo animado: meses → bruto → líquido, imposto e pensão ---------- */

const fluxo = {
  cv: null, ctx: null, w: 0, h: 0, r: null, naConta: 0, nos: [], elos: [], pts: [], pulso: 0, foco: null, antes: 0,
  parado: matchMedia('(prefers-reduced-motion: reduce)').matches,

  ligar() {
    this.cv = $('#fluxo');
    this.ctx = this.cv.getContext('2d');
    new ResizeObserver(() => { this.medir(); this.montar(); }).observe(this.cv);
    this.cv.addEventListener('pointermove', (ev) => this.apontar(ev));
    this.cv.addEventListener('pointerleave', () => { this.foco = null; $('#fluxo-dica').hidden = true; if (this.parado) this.pintar(0); });
    if (this.parado) return;
    const passo = (agora) => { requestAnimationFrame(passo); if (!document.hidden && vista === 'calcular') this.pintar(agora); };
    requestAnimationFrame(passo);
  },

  medir() {
    const caixa = this.cv.getBoundingClientRect();
    if (!caixa.width) return;
    const dpr = Math.min(2, window.devicePixelRatio || 1);
    this.w = caixa.width; this.h = caixa.height;
    this.cv.width = Math.round(caixa.width * dpr); this.cv.height = Math.round(caixa.height * dpr);
    this.ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  },

  atualizar(r, naConta) {
    this.r = r; this.naConta = naConta; this.pulso = 1;
    this.montar();
  },

  montar() {
    const { w, h, r } = this;
    this.nos = []; this.elos = []; this.pts = [];
    if (!w) return;
    if (!r) { this.ctx.clearRect(0, 0, w, h); return; }
    const e = r.entrada;
    const comMeses = !(e.bruto > 0) && r.trechos && r.trechos.length > 0;
    const bruto = { tipo: 'bruto', x: comMeses ? w * 0.46 : w * 0.22, y: h / 2, raio: 18, cor: COR.bruto, rotulo: 'BRUTO', valor: r.bruto };

    if (comMeses) {
      const porMes = new Array(13).fill(null);
      r.trechos.forEach((t, k) => { for (let m = t.de; m <= t.ate; m++) porMes[m] = { salario: t.salario, k }; });
      const maior = Math.max(...r.trechos.map((t) => t.salario));
      for (let m = 1; m <= 12; m++) {
        const d = porMes[m];
        const no = { tipo: 'mes', mes: m, x: 46, y: 16 + ((h - 32) * (m - 1)) / 11, raio: d ? 4.5 : 2.5, cor: d ? CORES_TRECHO[d.k % CORES_TRECHO.length] : COR.fora, salario: d ? d.salario : 0, rotulo: MESES[m] };
        this.nos.push(no);
        if (d) this.elos.push({ de: no, para: bruto, peso: d.salario / maior, cor: no.cor, larg: 1 + (d.salario / maior) * 4 });
      }
    }
    this.nos.push(bruto);

    const saidas = [['liq', 'LÍQUIDO', this.naConta], ['ir', 'IMPOSTO', r.imposto], ['pen', 'PENSÃO', e.pensao]].filter((x) => x[2] > 0);
    const alturas = { 1: [0.5], 2: [0.3, 0.76], 3: [0.2, 0.58, 0.86] }[saidas.length] || [];
    saidas.forEach((x, k) => {
      const parte = r.bruto ? x[2] / r.bruto : 0;
      const no = { tipo: x[0], x: w - 98, y: h * alturas[k], raio: 6 + Math.sqrt(parte) * 15, cor: COR[x[0]], rotulo: x[1], valor: x[2], parte };
      this.nos.push(no);
      this.elos.push({ de: bruto, para: no, peso: Math.max(0.1, parte), cor: no.cor, larg: 2 + parte * 20, saida: true });
    });

    const semear = (elos, total) => {
      const soma = elos.reduce((a, x) => a + x.peso, 0) || 1;
      for (const elo of elos) {
        const n = Math.max(2, Math.round((total * elo.peso) / soma));
        for (let k = 0; k < n; k++) this.pts.push({ elo, t: Math.random(), v: 0.16 + Math.random() * 0.2, d: Math.random() * 2 - 1, tam: 0.9 + Math.random() * 1.3 });
      }
    };
    semear(this.elos.filter((x) => !x.saida), 70);
    semear(this.elos.filter((x) => x.saida), 90);
    if (this.parado) this.pintar(0);
  },

  ponto(a, b, t) {
    const xm = (a.x + b.x) / 2, u = 1 - t;
    return [u * u * u * a.x + 3 * u * t * xm + t * t * t * b.x, u * u * (u + 3 * t) * a.y + t * t * (3 * u + t) * b.y];
  },

  pintar(agora) {
    const c = this.ctx, { w, h } = this;
    if (!w || !this.r) return;
    const dt = Math.min(0.05, (agora - (this.antes || agora)) / 1000);
    this.antes = agora;
    c.clearRect(0, 0, w, h);
    c.globalCompositeOperation = 'lighter';

    for (const elo of this.elos) {
      const forte = this.foco && (elo.de === this.foco || elo.para === this.foco);
      const xm = (elo.de.x + elo.para.x) / 2;
      const g = c.createLinearGradient(elo.de.x, 0, elo.para.x, 0);
      g.addColorStop(0, comAlfa(elo.de.cor, forte ? 0.5 : 0.2));
      g.addColorStop(1, comAlfa(elo.para.cor, forte ? 0.5 : 0.2));
      c.strokeStyle = g; c.lineWidth = elo.larg; c.lineCap = 'round';
      c.beginPath(); c.moveTo(elo.de.x, elo.de.y); c.bezierCurveTo(xm, elo.de.y, xm, elo.para.y, elo.para.x, elo.para.y); c.stroke();
    }

    for (const p of this.pts) {
      p.t += p.v * dt;
      if (p.t > 1) { p.t -= 1; p.d = Math.random() * 2 - 1; }
      const [x, y0] = this.ponto(p.elo.de, p.elo.para, p.t);
      const y = y0 + p.d * p.elo.larg * 0.42;
      const cor = p.elo.saida ? p.elo.cor : (p.t > 0.75 ? COR.bruto : p.elo.cor);
      const some = Math.min(1, p.t * 8, (1 - p.t) * 8);
      c.fillStyle = comAlfa(cor, 0.13 * some); c.beginPath(); c.arc(x, y, p.tam * 3.4, 0, 7); c.fill();
      c.fillStyle = comAlfa(cor, 0.95 * some); c.beginPath(); c.arc(x, y, p.tam, 0, 7); c.fill();
    }

    for (const no of this.nos) {
      if (no.tipo === 'mes' && !no.salario) continue;
      const vivo = no.tipo === 'bruto' ? 1 + this.pulso * 0.35 + Math.sin(agora / 520) * 0.05 : 1 + Math.sin(agora / 700 + no.y) * 0.04;
      const raio = no.raio * vivo * (no === this.foco ? 1.15 : 1);
      const halo = c.createRadialGradient(no.x, no.y, 0, no.x, no.y, raio * 3);
      halo.addColorStop(0, comAlfa(no.cor, 0.55)); halo.addColorStop(1, comAlfa(no.cor, 0));
      c.fillStyle = halo; c.beginPath(); c.arc(no.x, no.y, raio * 3, 0, 7); c.fill();
      no.raioAtual = raio;
    }
    c.globalCompositeOperation = 'source-over';

    for (const no of this.nos) {
      const raio = no.raioAtual || no.raio;
      if (no.tipo === 'mes') {
        c.fillStyle = no.salario ? no.cor : COR.fora; c.beginPath(); c.arc(no.x, no.y, no.raio, 0, 7); c.fill();
        c.font = '10px ui-monospace, Menlo, monospace'; c.textAlign = 'right'; c.textBaseline = 'middle';
        c.fillStyle = no.salario ? (no === this.foco ? '#fff' : '#a39fc4') : '#4a4570';
        c.fillText(no.rotulo, no.x - 11, no.y + 0.5);
        continue;
      }
      const nucleo = c.createRadialGradient(no.x - raio * 0.3, no.y - raio * 0.35, raio * 0.1, no.x, no.y, raio);
      nucleo.addColorStop(0, '#fff'); nucleo.addColorStop(0.35, no.cor); nucleo.addColorStop(1, comAlfa(no.cor, 0.55));
      c.fillStyle = nucleo; c.beginPath(); c.arc(no.x, no.y, raio, 0, 7); c.fill();
      c.textBaseline = 'middle';
      if (no.tipo === 'bruto') {
        c.font = '600 10px Inter, -apple-system, sans-serif'; c.textAlign = 'center'; c.fillStyle = '#a39fc4';
        c.fillText(no.rotulo, no.x, no.y + no.raio + 20);
      } else {
        const x = no.x + no.raio + 12;
        c.textAlign = 'left';
        c.font = '600 9.5px Inter, -apple-system, sans-serif'; c.fillStyle = '#a39fc4'; c.fillText(no.rotulo, x, no.y - 8);
        c.font = '700 14px Inter, -apple-system, sans-serif'; c.fillStyle = no.cor; c.fillText(pct(Math.round(no.parte * 1000) / 10), x, no.y + 8);
      }
    }
    this.pulso *= 0.92;
  },

  apontar(ev) {
    const caixa = this.cv.getBoundingClientRect();
    const x = ev.clientX - caixa.left, y = ev.clientY - caixa.top;
    let perto = null, menor = Infinity;
    for (const no of this.nos) {
      const d = Math.hypot(no.x - x, (no.y - y) * (no.tipo === 'mes' ? 1.6 : 1)) - no.raio;
      if (d < menor && d < (no.tipo === 'mes' ? 26 : 16)) { menor = d; perto = no; }
    }
    this.foco = perto;
    const dica = $('#fluxo-dica');
    dica.hidden = !perto;
    if (this.parado) this.pintar(0);
    if (!perto) return;
    if (perto.tipo === 'mes') dica.innerHTML = `<b>${MESES_LONGOS[perto.mes]}</b><br>` + (perto.salario ? `salário de ${R(perto.salario)}` : '<small>fora do período trabalhado</small>');
    else if (perto.tipo === 'bruto') dica.innerHTML = `<b>PLR bruta</b><br>${R(perto.valor)}`;
    else dica.innerHTML = `<b>${{ liq: 'Cai na conta', ir: 'Imposto de renda', pen: 'Pensão alimentícia' }[perto.tipo]}</b><br><span class="${perto.tipo === 'liq' ? 'c' : 'm'}">${R(perto.valor)}</span> <small>· ${pct(Math.round(perto.parte * 1000) / 10)} do bruto</small>`;
    dica.style.left = Math.min(Math.max(4, x + 14), caixa.width - dica.offsetWidth - 4) + 'px';
    dica.style.top = Math.max(4, y - dica.offsetHeight - 10) + 'px';
  },
};

/* ---------- simulações ---------- */

function intervalo(piso, ate) {
  if (!ate) return 'acima de ' + N2.format(piso);
  if (!piso) return 'até ' + N2.format(ate);
  return N2.format(piso + 0.01) + ' a ' + N2.format(ate);
}

function desenharTrilho(r) {
  const faixas = r.tabela.faixas;
  const i = r.faixa - 1;
  const piso = i ? faixas[i - 1].ate : 0;
  const dentro = faixas[i].ate ? (r.baseCalculo - piso) / (faixas[i].ate - piso) : 1 - Math.exp(-(r.baseCalculo - piso) / 25000);
  const posicao = ((i + Math.min(0.94, Math.max(0.06, dentro))) / faixas.length) * 100;

  $('#trilho').innerHTML = faixas.map((f, k) => `<div class="seg ${k < i ? 'passou' : ''} ${k === i ? 'ativa' : ''}" style="--c:${CORES_FAIXA[k % CORES_FAIXA.length]}">
      <b>${f.aliquota ? pct(f.aliquota) : 'Isento'}</b><small>${f.ate ? 'até ' + curto(f.ate) : 'sem teto'}</small></div>`).join('')
    + `<span class="agulha" style="left:clamp(70px, ${posicao}%, calc(100% - 70px))">Sua base: ${R(r.baseCalculo)}</span>`;

  $('#composicao tbody').innerHTML = r.composicao.map((p, k) => `<tr class="${k === i ? 'atual' : ''} ${p.base ? '' : 'vazia'}">
      <td>${intervalo(p.de, p.ate)}</td><td>${p.aliquota ? pct(p.aliquota) : 'isento'}</td><td>${R(p.base)}</td><td class="${p.imposto ? 'ir' : ''}">${R(p.imposto)}</td></tr>`).join('');
}

function desenharAno(r) {
  const cartao = $('#cartao-ano');
  cartao.hidden = r.entrada.bruto > 0;
  if (cartao.hidden) return;
  const porMes = new Array(13).fill(0);
  for (const t of r.trechos) for (let m = t.de; m <= t.ate; m++) porMes[m] = t.salario;
  const maior = Math.max(...porMes);
  const menor = Math.min(...porMes.filter(Boolean));
  const piso = menor * 0.5; // exagera a diferença para o degrau do aumento aparecer
  const inicios = new Map(r.trechos.map((t) => [t.de, t.salario]));
  const corDoMes = new Array(13).fill(COR.fora);
  r.trechos.forEach((t, k) => { for (let m = t.de; m <= t.ate; m++) corDoMes[m] = CORES_TRECHO[k % CORES_TRECHO.length]; });
  $('#ano').innerHTML = MESES.slice(1).map((nome, k) => {
    const m = k + 1;
    const fora = !porMes[m];
    const altura = fora ? 6 : 12 + ((porMes[m] - piso) / (maior - piso)) * 66;
    const rotulo = inicios.has(m) && r.trechos.length > 1 ? `<em>${curto(inicios.get(m))}</em>` : '';
    return `<div class="mes ${fora ? 'fora' : ''}" style="--c:${corDoMes[m]}" title="${fora ? 'Fora do período' : R(porMes[m])}">${rotulo}<i style="height:${altura}%"></i><span>${nome}</span></div>`;
  }).join('');
  const partes = r.trechos.map((t) => `${periodo(t.de, t.ate)}: ${R(t.salario)}`);
  $('#ano-legenda').textContent = partes.join(' · ') + (r.trechos.length > 1 ? ' · cada cor é um salário' : '') + (r.entrada.meses < 12 ? ' · em cinza, os meses que não contam' : '');
}

const G = { l: 50, r: 12, t: 16, b: 28, w: 560, h: 320 };
let grafico = null;

function simular(r, bruto) {
  const e = r.entrada;
  const resp = calcularDireto({ bruto, jaRecebido: e.jaRecebido, irRetido: e.irRetido, pensao: Math.min(e.pensao, bruto), tabela: e.tabela });
  return resp.ok ? resp.resultado : null;
}

function tetoRedondo(v) {
  const passo = Math.pow(10, Math.floor(Math.log10(v)));
  return [1, 1.5, 2, 2.5, 3, 4, 5, 6, 8, 10].map((m) => m * passo).find((x) => x >= v);
}

function desenharGrafico(r) {
  const xmax = tetoRedondo(Math.max(24000, r.bruto * 1.6));
  const X = (v) => G.l + (v / xmax) * (G.w - G.l - G.r);
  const Y = (v) => G.h - G.b - (v / xmax) * (G.h - G.t - G.b);

  const xs = new Set();
  for (let k = 1; k <= 110; k++) xs.add((xmax * k) / 110);
  const viradas = [];
  r.tabela.faixas.forEach((f) => {
    if (!f.ate) return;
    const x = f.ate - r.entrada.jaRecebido + r.entrada.pensao;
    if (x > 0 && x < xmax) { xs.add(x); xs.add(x + 0.01); viradas.push(x); }
  });
  const pontos = [...xs].sort((a, b) => a - b).map((x) => ({ x, s: simular(r, x) })).filter((p) => p.s);
  const caminho = (campo) => 'M' + X(0) + ',' + Y(0) + pontos.map((p) => `L${X(p.x).toFixed(1)},${Y(p.s[campo]).toFixed(1)}`).join('');

  let svg = `<defs>
    <linearGradient id="g-liq" gradientUnits="userSpaceOnUse" x1="${G.l}" x2="${G.w}" y1="0" y2="0"><stop offset="0" stop-color="#3DFFA0"/><stop offset="1" stop-color="#3DE0FF"/></linearGradient>
    <linearGradient id="g-ir" gradientUnits="userSpaceOnUse" x1="${G.l}" x2="${G.w}" y1="0" y2="0"><stop offset="0" stop-color="#FFD23D"/><stop offset="0.5" stop-color="#FF8A3D"/><stop offset="1" stop-color="#FF4D9D"/></linearGradient>
    <linearGradient id="g-area" x1="0" x2="0" y1="0" y2="1"><stop offset="0" stop-color="#3DFFA0" stop-opacity="0.28"/><stop offset="1" stop-color="#3DFFA0" stop-opacity="0"/></linearGradient></defs>`;
  for (let k = 0; k <= 4; k++) {
    const v = (xmax * k) / 4;
    svg += `<line class="eixo" x1="${G.l}" x2="${G.w - G.r}" y1="${Y(v)}" y2="${Y(v)}"/><text x="${G.l - 8}" y="${Y(v) + 4}" text-anchor="end">${curto(v)}</text>`;
    if (k) svg += `<text x="${X(v)}" y="${G.h - 8}" text-anchor="${k === 4 ? 'end' : 'middle'}">${curto(v)}</text>`;
  }
  for (const x of viradas) svg += `<line class="virada" x1="${X(x)}" x2="${X(x)}" y1="${G.t}" y2="${G.h - G.b}"/>`;
  svg += `<path class="area" d="${caminho('liquido')}L${X(pontos[pontos.length - 1].x)},${Y(0)}Z"/>`;
  svg += `<path class="liq" d="${caminho('liquido')}"/><path class="ir" d="${caminho('imposto')}"/>`;
  svg += `<g id="g-mira"><line class="mira" y1="${G.t}" y2="${G.h - G.b}"/><circle class="ponto" r="5"/><circle class="ponto ir" r="4.5"/></g>`;
  $('#grafico').innerHTML = svg;

  grafico = { r, xmax, X, Y };
  posicionarMira(r.bruto, false);
}

function posicionarMira(bruto, comDica, evento) {
  if (!grafico) return;
  const s = simular(grafico.r, bruto);
  if (!s) return;
  const { X, Y } = grafico;
  const g = $('#g-mira');
  g.querySelector('line').setAttribute('x1', X(bruto)); g.querySelector('line').setAttribute('x2', X(bruto));
  const [c1, c2] = g.querySelectorAll('circle');
  c1.setAttribute('cx', X(bruto)); c1.setAttribute('cy', Y(s.liquido));
  c2.setAttribute('cx', X(bruto)); c2.setAttribute('cy', Y(s.imposto));
  const dica = $('#dica');
  dica.hidden = !comDica;
  if (comDica) {
    dica.innerHTML = `<b>PLR bruta de ${R(bruto)}</b><br><span class="c">Líquido ${R(s.liquido)}</span><br><span class="m">Imposto ${R(s.imposto)} (${pct(s.aliquotaEfetiva)})</span>`;
    const caixa = $('.grafico-envelope').getBoundingClientRect();
    const x = evento.clientX - caixa.left;
    dica.style.left = Math.min(Math.max(4, x + 14), caixa.width - dica.offsetWidth - 4) + 'px';
    dica.style.top = Math.max(4, evento.clientY - caixa.top - dica.offsetHeight - 12) + 'px';
  }
}

function desenharMeses(r) {
  const cartao = $('#cartao-meses');
  cartao.hidden = r.entrada.bruto > 0;
  if (cartao.hidden) return;
  const linhas = [];
  for (let m = 1; m <= 12; m++) {
    const resp = calcularDireto({ ...r.entrada, meses: m, inicio: 0 });
    if (resp.ok) linhas.push(resp.resultado);
  }
  const maior = Math.max(...linhas.map((l) => l.liquido), 1);
  $('#meses-tabela tbody').innerHTML = linhas.map((l) => `<tr class="${l.entrada.meses === r.entrada.meses ? 'atual' : ''}">
    <td>${l.entrada.meses} ${l.entrada.meses === 1 ? 'mês' : 'meses'}</td><td>${R(l.bruto)}</td><td class="${l.imposto ? 'ir' : ''}">${R(l.imposto)}</td><td class="liq">${R(l.liquido)}</td>
    <td class="mini"><i style="width:${(l.liquido / maior) * 100}%"></i></td></tr>`).join('');
}

/* ---------- tabelas oficiais ---------- */

function desenharTabelas(idAtivo) {
  $('#tabelas-abas').innerHTML = tabelas.map((t) => `<button role="tab" aria-selected="${t.id === idAtivo}" data-id="${t.id}">${escapar(t.nome)}</button>`).join('');
  const t = tabelas.find((x) => x.id === idAtivo);
  let piso = 0;
  const linhas = t.faixas.map((f) => {
    const html = `<tr><td>${intervalo(piso, f.ate)}</td><td>${f.aliquota ? pct(f.aliquota) : 'isento'}</td><td>${R(f.deducao)}</td></tr>`;
    piso = f.ate;
    return html;
  }).join('');
  $('#tabelas-conteudo').innerHTML = `<h2 class="titulo-cartao">${escapar(t.nome)}${t.atual ? '<span class="etiqueta selo">em vigor</span>' : ''}</h2>
    <div class="rolagem"><table class="dados"><thead><tr><th>PLR recebida no ano (R$)</th><th>Alíquota</th><th>Parcela a deduzir</th></tr></thead><tbody>${linhas}</tbody></table></div>
    <p class="base-legal">${escapar(t.vigencia)}. ${escapar(t.baseLegal)}.</p>`;
}

/* ================= formulário ================= */

function refletirAumentos() {
  $('#lista-aumentos').innerHTML = estado.aumentos.map((a, i) => `<div class="aumento" data-i="${i}">
      <select data-campo="mes" aria-label="Mês em que o aumento começou">${MESES_LONGOS.slice(2).map((nome, k) => `<option value="${k + 2}" ${a.mes === k + 2 ? 'selected' : ''}>${nome}</option>`).join('')}</select>
      <span>${a.tipo === 'pct' ? 'aumento de' : 'passou a'}</span>
      <span class="campo ${a.tipo === 'pct' ? 'sufixo' : 'dinheiro'}">${a.tipo === 'pct' ? '' : '<i>R$</i>'}<input data-campo="valor" inputmode="decimal" value="${escapar(a.valor)}" placeholder="${a.tipo === 'pct' ? '0' : '0,00'}" aria-label="${a.tipo === 'pct' ? 'Percentual de aumento' : 'Novo salário'}">${a.tipo === 'pct' ? '<i>%</i>' : ''}</span>
      <span class="tipo"><button type="button" data-tipo="valor" aria-pressed="${a.tipo !== 'pct'}">R$</button><button type="button" data-tipo="pct" aria-pressed="${a.tipo === 'pct'}">%</button></span>
      <button type="button" class="remover" aria-label="Remover este aumento" title="Remover">×</button>
    </div>`).join('');
}

// Troca as metas entre "soma X pontos" e "peso × atingido" sem perder o que já foi digitado.
function converterMetas(paraPeso) {
  for (const m of estado.metas) {
    if (paraPeso) {
      if (!m.peso.trim() && m.pontos.trim()) { m.peso = m.pontos; m.ating = '100'; }
    } else {
      const peso = lerNumero(m.peso), ating = lerNumero(m.ating);
      if (m.peso.trim() && m.ating.trim() && peso !== null && ating !== null) m.pontos = numero.format((peso * ating) / 100);
    }
  }
}

function refletirMetas() {
  const peso = estado.metasPeso;
  const campo = (nome, valor, rotulo) => `<span class="campo"><input data-campo="${nome}" inputmode="decimal" value="${escapar(valor)}" placeholder="0" aria-label="${rotulo}"><i>%</i></span>`;
  const cabecalho = `<div class="metas-cabecalho"><span>Meta</span>${peso ? '<span>Peso</span><span class="largo">Atingido</span>' : '<span>Soma</span>'}</div>`;
  $('#lista-metas').innerHTML = cabecalho + estado.metas.map((m, i) => `<div class="meta" data-i="${i}">
      <i class="cor" style="--c:${CORES_TRECHO[i % CORES_TRECHO.length]}"></i>
      <input class="nome" data-campo="nome" value="${escapar(m.nome)}" placeholder="Meta ${i + 1}" maxlength="30" aria-label="Nome da meta ${i + 1}">
      ${peso ? campo('peso', m.peso, 'Peso da meta em %') + '<span class="vezes">×</span>' + campo('ating', m.ating, 'Quanto da meta foi atingido em %') : campo('pontos', m.pontos, 'Quantos pontos percentuais a meta soma')}
      <button type="button" class="remover" aria-label="Remover esta meta" title="Remover">×</button>
    </div>`).join('');
}

function refletirEstado() {
  for (const c of [...CAMPOS_DINHEIRO, 'multiplicador', 'participacao']) $('#f-' + c).value = estado[c];
  const p = lerNumero(estado.participacao); if (p !== null) $('#r-participacao').value = p <= 1 ? p * 100 : p;
  $('#r-meses').value = estado.meses;
  $('#meses-valor').textContent = estado.meses + '/12';
  refletirChips(true);
  pintarRanges();
  $('#f-tabela').value = estado.tabela || tabelas[0].id;

  const bruto = estado.modo === 'bruto';
  $('#grupo-formula').hidden = bruto;
  $('#grupo-bruto').hidden = !bruto;
  $('#linha-fixo').hidden = bruto;
  for (const b of $$('#formulario > .segmentado button')) b.setAttribute('aria-selected', String(b.dataset.modo === estado.modo));

  const parcial = estado.meses < 12;
  $('#linha-inicio').hidden = !parcial;
  if (parcial) {
    const ultimoInicio = inicioPadrao();
    if (inicioEfetivo() > ultimoInicio) estado.inicio = 0;
    $('#f-inicio').innerHTML = MESES_LONGOS.slice(1, ultimoInicio + 1).map((nome, k) => `<option value="${k + 1}" ${inicioEfetivo() === k + 1 ? 'selected' : ''}>${nome}</option>`).join('');
  }
  const ini = inicioEfetivo();
  $('#periodo-rotulo').textContent = parcial ? (estado.meses === 1 ? `só ${MESES_LONGOS[ini]}` : `de ${MESES_LONGOS[ini]} a ${MESES_LONGOS[ini + estado.meses - 1]}`) : 'o ano inteiro';

  const porMetas = estado.partModo === 'metas';
  for (const b of $$('#modo-part button')) b.setAttribute('aria-pressed', String(b.dataset.part === estado.partModo));
  $('#part-total').hidden = porMetas;
  $('#part-metas').hidden = !porMetas;
  $('#part-ajuda').textContent = porMetas ? (estado.metasPeso ? 'peso × atingido de cada meta' : 'quanto cada meta somou') : 'o total que a empresa divulgou';
  $('#c-metas-peso').checked = estado.metasPeso;
  refletirMetas();

  $('#c-aumento').checked = estado.aumentoOn;
  $('#bloco-aumento').hidden = !estado.aumentoOn;
  $('#salario-ajuda').textContent = estado.aumentoOn ? 'o do começo do ano, antes do aumento' : 'bruto mensal';
  refletirAumentos();
  for (const radio of $$('input[name="criterio"]')) radio.checked = radio.value === estado.criterio;
  $('#f-mesref').value = estado.mesRef;

  $('#c-recebido').checked = estado.recebidoOn; $('#bloco-recebido').hidden = !estado.recebidoOn;
  $('#c-pensao').checked = estado.pensaoOn; $('#bloco-pensao').hidden = !estado.pensaoOn;
}

// Marca o atalho do multiplicador que bate com o valor; fora dos atalhos, vale o campo "outro".
function refletirChips(ajustarCampo) {
  const atual = lerNumero(estado.multiplicador);
  let achou = false;
  for (const b of $$('#chips-mult button')) {
    const igual = atual !== null && lerNumero(b.dataset.mult) === atual;
    b.setAttribute('aria-pressed', String(igual));
    achou = achou || igual;
  }
  const campo = $('#f-multiplicador');
  if (ajustarCampo) campo.value = achou ? '' : estado.multiplicador;
  campo.parentElement.classList.toggle('ativo', !achou && campo.value.trim() !== '');
}

function pintarRanges() {
  for (const r of $$('input[type="range"]')) r.style.setProperty('--p', ((r.value - r.min) / (r.max - r.min)) * 100 + '%');
}

// Ao sair de um campo de dinheiro, mostra o valor como o programa entendeu.
function formatarDinheiro(texto) {
  const v = lerNumero(texto);
  return v === null || v < 0 ? texto : N2.format(v);
}

function ligarFormulario() {
  for (const c of [...CAMPOS_DINHEIRO, 'multiplicador', 'participacao']) {
    const campo = $('#f-' + c);
    campo.addEventListener('input', () => {
      estado[c] = campo.value;
      if (c === 'participacao') { const v = lerNumero(campo.value); if (v !== null) $('#r-participacao').value = v <= 1 ? v * 100 : v; pintarRanges(); }
      if (c === 'multiplicador') refletirChips(false);
      recalcular();
    });
    if (CAMPOS_DINHEIRO.includes(c)) campo.addEventListener('blur', () => { if (campo.value.trim()) { campo.value = estado[c] = formatarDinheiro(campo.value); recalcular(); } });
    campo.addEventListener('focus', () => campo.select());
  }
  $('#r-participacao').addEventListener('input', (ev) => { estado.participacao = $('#f-participacao').value = String(ev.target.value); pintarRanges(); recalcular(); });
  $('#r-meses').addEventListener('input', (ev) => { estado.meses = Number(ev.target.value); estado.inicio = 0; refletirEstado(); recalcular(); });
  $('#chips-mult').addEventListener('click', (ev) => {
    const b = ev.target.closest('button');
    if (!b) return;
    estado.multiplicador = b.dataset.mult;
    refletirChips(true); recalcular();
  });

  $('#modo-part').addEventListener('click', (ev) => {
    const modo = ev.target.dataset.part;
    if (!modo || modo === estado.partModo) return;
    estado.partModo = modo;
    // Ao abrir as metas pela primeira vez, a primeira já vem com o total atual: o resultado não muda sozinho.
    if (modo === 'metas' && !estado.metas.length) estado.metas.push({ nome: '', pontos: estado.participacao.trim(), peso: '100', ating: estado.participacao.trim() });
    if (modo === 'total' && ultimo && ultimo.metas && ultimo.metas.length) estado.participacao = numero.format(ultimo.participacaoPct);
    refletirEstado(); recalcular();
  });
  const listaMetas = $('#lista-metas');
  listaMetas.addEventListener('input', (ev) => {
    const linha = ev.target.closest('.meta');
    if (!linha || !ev.target.dataset.campo) return;
    estado.metas[Number(linha.dataset.i)][ev.target.dataset.campo] = ev.target.value;
    recalcular();
  });
  listaMetas.addEventListener('click', (ev) => {
    if (!ev.target.classList.contains('remover')) return;
    estado.metas.splice(Number(ev.target.closest('.meta').dataset.i), 1);
    if (!estado.metas.length) estado.partModo = 'total';
    refletirEstado(); recalcular();
  });
  $('#b-mais-meta').addEventListener('click', () => {
    estado.metas.push({ nome: '', pontos: '', peso: '', ating: '' });
    refletirMetas();
    $(`.meta[data-i="${estado.metas.length - 1}"] .nome`)?.focus();
  });
  $('#c-metas-peso').addEventListener('change', (ev) => { estado.metasPeso = ev.target.checked; converterMetas(estado.metasPeso); refletirEstado(); recalcular(); });
  $('#f-inicio').addEventListener('change', (ev) => { estado.inicio = Number(ev.target.value); refletirEstado(); recalcular(); });
  $('#f-tabela').addEventListener('change', (ev) => { estado.tabela = ev.target.value; desenharTabelas(estado.tabela); recalcular(); });

  for (const b of $$('#formulario > .segmentado button')) {
    b.addEventListener('click', () => {
      if (b.dataset.modo === 'bruto' && !estado.bruto && ultimo) estado.bruto = N2.format(ultimo.bruto);
      estado.modo = b.dataset.modo;
      refletirEstado(); recalcular();
    });
  }

  const chave = (id, campo, aoLigar) => $(id).addEventListener('change', (ev) => { estado[campo] = ev.target.checked; if (ev.target.checked && aoLigar) aoLigar(); refletirEstado(); recalcular(); return ev; });
  chave('#c-aumento', 'aumentoOn', () => { if (!estado.aumentos.length) estado.aumentos.push({ mes: 7, valor: '', tipo: 'valor' }); setTimeout(() => $('#lista-aumentos input')?.focus(), 0); });
  chave('#c-recebido', 'recebidoOn', () => setTimeout(() => $('#f-jaRecebido').focus(), 0));
  chave('#c-pensao', 'pensaoOn', () => setTimeout(() => $('#f-pensao').focus(), 0));

  const lista = $('#lista-aumentos');
  const itemDe = (el) => estado.aumentos[Number(el.closest('.aumento').dataset.i)];
  lista.addEventListener('input', (ev) => { if (ev.target.dataset.campo === 'valor') { itemDe(ev.target).valor = ev.target.value; recalcular(); } });
  lista.addEventListener('change', (ev) => { if (ev.target.dataset.campo === 'mes') { itemDe(ev.target).mes = Number(ev.target.value); recalcular(); } });
  lista.addEventListener('focusout', (ev) => {
    if (ev.target.dataset.campo !== 'valor' || !ev.target.value.trim()) return;
    const item = itemDe(ev.target);
    if (item.tipo !== 'pct') { ev.target.value = item.valor = formatarDinheiro(ev.target.value); recalcular(); }
  });
  lista.addEventListener('click', (ev) => {
    const linha = ev.target.closest('.aumento');
    if (!linha) return;
    const i = Number(linha.dataset.i);
    if (ev.target.dataset.tipo) { if (estado.aumentos[i].tipo !== ev.target.dataset.tipo) { estado.aumentos[i].tipo = ev.target.dataset.tipo; estado.aumentos[i].valor = ''; } }
    else if (ev.target.classList.contains('remover')) { estado.aumentos.splice(i, 1); if (!estado.aumentos.length) estado.aumentoOn = false; }
    else return;
    refletirEstado(); recalcular();
    if (ev.target.dataset.tipo) $(`.aumento[data-i="${i}"] input`)?.focus();
  });
  $('#b-mais-aumento').addEventListener('click', () => {
    const usados = new Set(estado.aumentos.map((a) => a.mes));
    let mes = Math.min(12, Math.max(2, ...estado.aumentos.map((a) => a.mes + 1)));
    while (usados.has(mes) && mes > 2) mes--;
    estado.aumentos.push({ mes, valor: '', tipo: 'valor' });
    refletirEstado();
    $(`.aumento[data-i="${estado.aumentos.length - 1}"] input`)?.focus();
  });
  for (const radio of $$('input[name="criterio"]')) radio.addEventListener('change', () => { estado.criterio = radio.value; recalcular(); });
  $('#f-mesref').addEventListener('change', (ev) => { estado.mesRef = Number(ev.target.value); estado.criterio = 'mes'; refletirEstado(); recalcular(); });

  $('#criterios').addEventListener('click', (ev) => {
    const b = ev.target.closest('button');
    if (!b) return;
    const c = b.dataset.criterio;
    if (c === 'proporcional' || c === 'final') estado.criterio = c; else { estado.criterio = 'mes'; estado.mesRef = Number(c); }
    refletirEstado(); recalcular();
  });

  $('#b-limpar').addEventListener('click', () => { Object.assign(estado, copiaPadrao()); refletirEstado(); desenharTabelas(tabelas[0].id); recalcular(); });
  $('#b-link').addEventListener('click', (ev) => copiar(location.href, ev.currentTarget));
  $('#b-copiar').addEventListener('click', (ev) => copiar(linhaDeComando(), ev.currentTarget));
  $('#b-rodar').addEventListener('click', () => { irPara('terminal'); terminal.executar(linhaDeComando()); });
  $('#tabelas-abas').addEventListener('click', (ev) => { if (ev.target.dataset.id) desenharTabelas(ev.target.dataset.id); });
}

async function copiar(texto, botao) {
  const original = botao.textContent;
  try { await navigator.clipboard.writeText(texto); botao.textContent = 'Copiado ✓'; } catch { botao.textContent = 'Não foi possível copiar'; }
  setTimeout(() => { botao.textContent = original; }, 1400);
}

/* ---------- navegação e aparência ---------- */

function atualizarPilula() {
  const semResultado = !ultimo || $('#resultado').classList.contains('invalido');
  $('#resumo-barra').hidden = semResultado || (vista === 'calcular' && resultadoVisivel);
}

function irPara(nova) {
  if (!TITULOS[nova]) return;
  vista = nova;
  for (const s of $$('.vista')) s.hidden = s.id !== 'vista-' + nova;
  for (const b of $$('#nav button')) {
    if (b.dataset.vista === nova) b.setAttribute('aria-current', 'page'); else b.removeAttribute('aria-current');
  }
  atualizarPilula();
  if (nova === 'terminal') $('#terminal-entrada').focus({ preventScroll: true });
}

function ligarNavegacao() {
  $('#nav').addEventListener('click', (ev) => { const b = ev.target.closest('button'); if (b) irPara(b.dataset.vista); });
  $('#resumo-barra').addEventListener('click', () => { irPara('calcular'); $('#resultado').scrollIntoView({ block: 'start' }); });
  new IntersectionObserver((itens) => { resultadoVisivel = itens[0].isIntersecting; atualizarPilula(); }, { threshold: 0.15 }).observe($('#resultado'));
}

/* ---------- link compartilhável ---------- */

function gravarLink() {
  const q = new URLSearchParams();
  const por = (chave, valor, padrao) => { if (String(valor) !== String(padrao)) q.set(chave, valor); };
  por('modo', estado.modo, PADRAO.modo);
  if (estado.modo === 'bruto') por('b', estado.bruto, '');
  else {
    por('s', estado.salario, PADRAO.salario); por('m', estado.multiplicador, PADRAO.multiplicador);
    if (estado.partModo === 'metas') q.set('me', metasValidas().join(';')); else por('p', estado.participacao, PADRAO.participacao);
    por('t', estado.meses, 12); if (estado.meses < 12) por('ini', inicioEfetivo(), inicioPadrao());
    por('f', estado.fixo, '');
    const aumentos = aumentosValidos();
    if (aumentos.length) {
      q.set('au', aumentos.map((a) => `${a.mes}:${a.valor.trim()}${a.tipo === 'pct' ? '%' : ''}`).join(';'));
      if (estado.criterio !== 'proporcional') q.set('cr', estado.criterio === 'mes' ? estado.mesRef : 'final');
    }
  }
  if (estado.recebidoOn) { por('jr', estado.jaRecebido, ''); por('ir', estado.irRetido, ''); }
  if (estado.pensaoOn) por('pe', estado.pensao, '');
  por('tab', estado.tabela, '');
  const hash = q.toString();
  history.replaceState(null, '', hash ? '#' + hash : location.pathname + location.search);
}

function lerLink() {
  const q = new URLSearchParams(location.hash.slice(1));
  const texto = (chave) => (q.get(chave) || '').slice(0, 40);
  const inteiro = (chave, min, max) => { const n = parseInt(q.get(chave), 10); return n >= min && n <= max ? n : null; };
  if (q.get('modo') === 'bruto') estado.modo = 'bruto';
  for (const [chave, campo] of [['s', 'salario'], ['m', 'multiplicador'], ['p', 'participacao'], ['f', 'fixo'], ['b', 'bruto'], ['jr', 'jaRecebido'], ['ir', 'irRetido'], ['pe', 'pensao']]) {
    if (q.has(chave)) estado[campo] = texto(chave);
  }
  estado.meses = inteiro('t', 1, 12) ?? estado.meses;
  estado.inicio = inteiro('ini', 1, 12) ?? 0;
  estado.recebidoOn = q.has('jr') || q.has('ir');
  estado.pensaoOn = q.has('pe');
  if (tabelas.some((t) => t.id === q.get('tab'))) estado.tabela = q.get('tab');
  for (const parte of (q.get('au') || '').split(';').slice(0, 11)) {
    const m = /^(\d{1,2}):(.{1,20})$/.exec(parte.trim());
    if (!m || +m[1] < 2 || +m[1] > 12) continue;
    const pc = m[2].endsWith('%');
    estado.aumentos.push({ mes: +m[1], valor: pc ? m[2].slice(0, -1) : m[2], tipo: pc ? 'pct' : 'valor' });
  }
  estado.aumentoOn = estado.aumentos.length > 0;
  for (const parte of (q.get('me') || '').split(';').slice(0, 20)) {
    const texto = parte.trim().slice(0, 60);
    if (!texto) continue;
    const corte = texto.lastIndexOf(':');
    const valor = texto.slice(corte + 1).trim();
    const meta = { nome: corte >= 0 ? texto.slice(0, corte).trim().slice(0, 30) : '', pontos: '', peso: '', ating: '' };
    const partes = valor.split(/[x×*]/i);
    if (partes.length === 2) { meta.peso = partes[0].trim(); meta.ating = partes[1].trim(); estado.metasPeso = true; } else meta.pontos = valor;
    estado.metas.push(meta);
  }
  if (estado.metas.length) estado.partModo = 'metas';
  if (estado.metasPeso) converterMetas(true);
  if (q.get('cr') === 'final') estado.criterio = 'final';
  else if (inteiro('cr', 1, 12)) { estado.criterio = 'mes'; estado.mesRef = inteiro('cr', 1, 12); }
}

/* ================= terminal ================= */

const CLASSES_ANSI = { 1: 'a-negrito', 2: 'a-fraco', 31: 'a-vermelho', 32: 'a-verde', 33: 'a-ambar', 35: 'a-magenta', 36: 'a-ciano' };

function ansiParaHtml(texto) {
  let html = '';
  let aberto = false;
  for (const parte of texto.split(/(\x1b\[[0-9;]*m)/)) {
    const m = /^\x1b\[([0-9;]*)m$/.exec(parte);
    if (!m) { html += escapar(parte); continue; }
    if (aberto) { html += '</span>'; aberto = false; }
    const classes = m[1].split(';').map((c) => CLASSES_ANSI[c]).filter(Boolean);
    if (classes.length) { html += `<span class="${classes.join(' ')}">`; aberto = true; }
  }
  return html + (aberto ? '</span>' : '');
}

function dividirArgumentos(linha) {
  const args = [];
  let atual = null, aspas = null;
  for (const c of linha) {
    if (aspas) { if (c === aspas) aspas = null; else atual += c; }
    else if (c === '"' || c === "'") { aspas = c; atual ??= ''; }
    else if (/\s/.test(c)) { if (atual !== null) { args.push(atual); atual = null; } }
    else atual = (atual ?? '') + c;
  }
  if (atual !== null) args.push(atual);
  return args;
}

const terminal = {
  historico: [], cursor: 0, roteiro: null,

  escrever(html) {
    const saida = $('#terminal-saida');
    saida.insertAdjacentHTML('beforeend', html);
    saida.scrollTop = saida.scrollHeight;
  },
  prompt(texto) { $('#terminal-prompt').textContent = texto; },
  limpar() { $('#terminal-saida').innerHTML = ''; },

  executar(linha) {
    linha = linha.trim();
    if (this.roteiro) return this.responder(linha);
    this.escrever(`<span class="eco">${escapar(linha)}</span>\n`);
    if (!linha) return;
    this.historico.push(linha); this.cursor = this.historico.length;
    const [programa, ...args] = dividirArgumentos(linha);
    if (programa === 'clear' || programa === 'cls') return this.limpar();
    if (programa === 'help' || programa === 'ajuda') return this.rodar(['--help']);
    if (!APELIDOS_PROGRAMA.has(programa)) {
      return this.escrever(ansiParaHtml(`\x1b[31mcomando não encontrado:\x1b[0m ${programa}\n\x1b[2mAqui só existe o ${PROGRAMA}. Tente: ${PROGRAMA} --help\x1b[0m\n`));
    }
    if (args.length === 0) return this.iniciarRoteiro();
    this.rodar(args);
  },

  rodar(args) { this.escrever(ansiParaHtml(globalThis.plr.executar(args).saida)); },

  // Modo perguntas: o mesmo roteiro e as mesmas validações do terminal real.
  iniciarRoteiro() {
    this.roteiro = { perguntas: chamar('perguntas'), i: -1, args: [], valores: {} };
    this.escrever(ansiParaHtml('\n \x1b[35m▍\x1b[0m \x1b[1;36mCALCULADOR DE PLR\x1b[0m\n \x1b[2m  Responda as perguntas. Valores como 7000 ou 7.000,50. Ctrl+C cancela.\x1b[0m\n\n'));
    this.proxima();
  },
  proxima() {
    const ro = this.roteiro;
    const pula = (q) => (q.depende && !(ro.valores[q.depende] > 0)) || (q.sem && ro.valores[q.sem] > 0);
    do { ro.i++; } while (ro.i < ro.perguntas.length && pula(ro.perguntas[ro.i]));
    if (ro.i >= ro.perguntas.length) {
      this.roteiro = null; this.prompt('%');
      this.rodar(ro.args);
      this.escrever(ansiParaHtml(`\x1b[2m   equivale a: ${[PROGRAMA, ...ro.args.map(citar)].join(' ')}\x1b[0m\n\n`));
      return;
    }
    this.prompt('› ' + ro.perguntas[ro.i].texto + ':');
  },
  responder(linha) {
    const ro = this.roteiro, q = ro.perguntas[ro.i];
    this.escrever(ansiParaHtml(`   \x1b[35m›\x1b[0m ${q.texto}: `) + `<span class="eco resposta">${escapar(linha)}</span>\n`);
    if (!linha && q.opcional) return this.proxima();
    const resp = chamar('validar', q.flag, linha);
    if (!resp.ok) return this.escrever(ansiParaHtml(`     \x1b[1;31m${resp.erro}\x1b[0m\n`));
    ro.args.push('--' + q.flag, resp.arg); ro.valores[q.flag] = resp.valor;
    this.proxima();
  },
  cancelar() {
    if (!this.roteiro) return;
    this.roteiro = null; this.prompt('%');
    this.escrever(ansiParaHtml('\x1b[2m^C\x1b[0m\n'));
  },

  ligar() {
    const entrada = $('#terminal-entrada');
    $('#terminal-form').addEventListener('submit', (ev) => { ev.preventDefault(); const v = entrada.value; entrada.value = ''; this.executar(v); });
    entrada.addEventListener('keydown', (ev) => {
      if (ev.key === 'c' && ev.ctrlKey) { ev.preventDefault(); entrada.value = ''; this.cancelar(); }
      else if (ev.key === 'l' && ev.ctrlKey) { ev.preventDefault(); this.limpar(); }
      else if (ev.key === 'ArrowUp' && !this.roteiro && this.cursor > 0) { ev.preventDefault(); entrada.value = this.historico[--this.cursor]; }
      else if (ev.key === 'ArrowDown' && !this.roteiro && this.cursor < this.historico.length) { ev.preventDefault(); entrada.value = this.historico[++this.cursor] ?? ''; }
    });
    $('#terminal').addEventListener('click', (ev) => { if (!getSelection().toString() && ev.target.tagName !== 'INPUT') entrada.focus({ preventScroll: true }); });
    $('#sugestoes').addEventListener('click', (ev) => {
      if (!ev.target.dataset.cmd) return;
      this.cancelar();
      this.executar(ev.target.dataset.cmd);
      entrada.focus({ preventScroll: true });
    });
  },
};

/* ================= downloads ================= */

const PACOTES = [
  { so: 'darwin', arq: 'arm64', ext: 'tar.gz', nome: 'macOS', detalhe: 'Apple Silicon (M1 ou mais novo)' },
  { so: 'darwin', arq: 'amd64', ext: 'tar.gz', nome: 'macOS', detalhe: 'Intel' },
  { so: 'linux', arq: 'amd64', ext: 'tar.gz', nome: 'Linux', detalhe: 'x86-64' },
  { so: 'linux', arq: 'arm64', ext: 'tar.gz', nome: 'Linux', detalhe: 'ARM64' },
  { so: 'windows', arq: 'amd64', ext: 'zip', nome: 'Windows', detalhe: 'x86-64' },
  { so: 'windows', arq: 'arm64', ext: 'zip', nome: 'Windows', detalhe: 'ARM64' },
];
const arquivoDe = (p) => `${PROGRAMA}_${p.so}_${p.arq}.${p.ext}`;
const BASE_RELEASE = `https://github.com/${REPO}/releases`;

const INSTALAR = {
  'macOS e Linux': `curl -fsSL "${BASE_RELEASE}/latest/download/${PROGRAMA}_$(uname -s | tr A-Z a-z)_$(uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/').tar.gz" | tar -xz
./${PROGRAMA} -s 7000 -m 2 -p 83 --aumento jul:8500`,
  'Windows': `iwr ${BASE_RELEASE}/latest/download/${PROGRAMA}_windows_amd64.zip -OutFile plr.zip
Expand-Archive plr.zip -DestinationPath . -Force
.\\${PROGRAMA}.exe -s 7000 -m 2 -p 83 --aumento jul:8500`,
  'Com Go': `go install github.com/${REPO}@latest
${PROGRAMA} -s 7000 -m 2 -p 83 --aumento jul:8500`,
};

async function detectarPlataforma() {
  const ua = navigator.userAgent;
  const so = /Windows/i.test(ua) ? 'windows' : /Mac/i.test(ua) ? 'darwin' : /Linux|Android|CrOS/i.test(ua) ? 'linux' : null;
  let arq = so === 'darwin' ? 'arm64' : 'amd64';
  try {
    const dados = await navigator.userAgentData?.getHighEntropyValues(['architecture']);
    if (dados?.architecture) arq = dados.architecture === 'arm' ? 'arm64' : 'amd64';
  } catch { /* navegador sem a API: fica o palpite */ }
  return { so, arq };
}

async function desenharDownloads() {
  const plataforma = await detectarPlataforma();
  const pintar = (publicados) => {
    $('#downloads').innerHTML = PACOTES.map((p) => {
      const arquivo = arquivoDe(p);
      const existe = !publicados || publicados.has(arquivo);
      const seu = p.so === plataforma.so && p.arq === plataforma.arq;
      const href = existe ? `${BASE_RELEASE}/latest/download/${arquivo}` : `${BASE_RELEASE}/latest`;
      return `<a class="download ${seu ? 'seu' : ''}" href="${href}" rel="noopener"><b>${p.nome}</b><small>${p.detalhe}</small><small>${existe ? arquivo : 'Disponível na página de releases'}</small>${seu ? '<em>Recomendado para este computador</em>' : ''}</a>`;
    }).join('');
  };
  pintar(null);

  const abas = Object.keys(INSTALAR);
  const mostrar = (aba) => {
    $('#instalar-abas').innerHTML = abas.map((a) => `<button role="tab" aria-selected="${a === aba}" data-aba="${a}">${a}</button>`).join('');
    $('#instalar-codigo').textContent = INSTALAR[aba];
  };
  mostrar(plataforma.so === 'windows' ? abas[1] : abas[0]);
  $('#instalar-abas').addEventListener('click', (ev) => { if (ev.target.dataset.aba) mostrar(ev.target.dataset.aba); });

  try {
    const resp = await fetch(`https://api.github.com/repos/${REPO}/releases/latest`, { headers: { Accept: 'application/vnd.github+json' } });
    if (!resp.ok) return;
    const release = await resp.json();
    $('#baixar-versao').textContent = release.tag_name || '';
    pintar(new Set((release.assets || []).map((a) => a.name)));
  } catch { /* sem rede ou limite da API: os links diretos continuam valendo */ }
}

/* ================= partida ================= */

async function iniciar() {
  try {
    await carregarNucleo();
  } catch (erro) {
    $('#carga').classList.add('falhou');
    $('#carga-texto').textContent = location.protocol === 'file:'
      ? 'A calculadora não abre direto do disco. Rode "make servir" e abra o endereço indicado.'
      : 'Não foi possível carregar a calculadora (' + erro.message + '). Recarregue a página.';
    return;
  }

  tabelas = chamar('tabelas');
  $('#f-tabela').innerHTML = tabelas.map((t) => `<option value="${t.id}">${escapar(t.nome)}${t.atual ? ' (em vigor)' : ''}</option>`).join('');
  $('#f-mesref').innerHTML = MESES_LONGOS.slice(1).map((nome, k) => `<option value="${k + 1}">${nome}</option>`).join('');
  $('#versao-app').textContent = 'Versão ' + String(globalThis.plr.versao).replace(/^v/, '');
  $('#tabela-vigente').textContent = 'Tabela de IR em vigor: ' + tabelas[0].nome.toLowerCase();

  lerLink();
  fluxo.ligar();
  refletirEstado();
  ligarFormulario();
  ligarNavegacao();
  terminal.ligar();
  desenharTabelas(estado.tabela || tabelas[0].id);
  recalcular();

  const svg = $('#grafico');
  svg.addEventListener('pointermove', (ev) => {
    if (!grafico) return;
    const caixa = svg.getBoundingClientRect();
    const bruto = ((((ev.clientX - caixa.left) / caixa.width) * G.w - G.l) / (G.w - G.l - G.r)) * grafico.xmax;
    if (bruto > 0 && bruto <= grafico.xmax) posicionarMira(Math.round(bruto), true, ev);
  });
  svg.addEventListener('pointerleave', () => { if (grafico) posicionarMira(grafico.r.bruto, false); });

  terminal.executar(PROGRAMA + ' --version');
  terminal.historico = []; terminal.cursor = 0;

  $('#carga').classList.add('some');
  desenharDownloads();
}

iniciar();
