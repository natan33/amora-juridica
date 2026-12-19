// Máscara do número CNJ: NNNNNNN-DD.AAAA.J.TR.OOOO (20 dígitos).
export function soDigitos(valor: string): string {
  return valor.replace(/\D/g, "").slice(0, 20);
}

export function mascarar(valor: string): string {
  const d = soDigitos(valor);
  const partes = [
    d.slice(0, 7),
    d.slice(7, 9),
    d.slice(9, 13),
    d.slice(13, 14),
    d.slice(14, 16),
    d.slice(16, 20),
  ];
  const separadores = ["-", ".", ".", ".", "."];
  let saida = partes[0];
  for (let i = 1; i < partes.length; i++) {
    if (partes[i]) saida += separadores[i - 1] + partes[i];
  }
  return saida;
}

export function completo(valor: string): boolean {
  return soDigitos(valor).length === 20;
}
