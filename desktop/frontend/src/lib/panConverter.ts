export interface RoundPan {
  diametroCm: number;
  altoCm?: number;
  cantidad?: number;
}

export interface PanConversionResult {
  valid: boolean;
  factor: number;
  baseVolumeCm3: number;
  targetVolumeCm3: number;
  summary: string;
}

export const PAN_DIAMETER_PRESETS = [14, 16, 18, 20, 22, 24, 26, 28];

function formatPanLabel(p: RoundPan): string {
  const qty = p.cantidad && p.cantidad > 1 ? `${p.cantidad}× ` : "";
  const h = p.altoCm && p.altoCm > 0 ? `×${p.altoCm}` : "";
  return `${qty}Ø${p.diametroCm}${h} cm`;
}

export function calculateRoundPanConversion(
  base: RoundPan,
  targets: RoundPan[],
): PanConversionResult {
  const baseQty = base.cantidad && base.cantidad > 0 ? base.cantidad : 1;
  if (!base.diametroCm || base.diametroCm <= 0) {
    return {
      valid: false,
      factor: 1,
      baseVolumeCm3: 0,
      targetVolumeCm3: 0,
      summary: "",
    };
  }

  const validTargets = targets.filter(
    (t) => t.diametroCm > 0 && (t.cantidad ?? 1) > 0,
  );
  if (validTargets.length === 0) {
    return {
      valid: false,
      factor: 1,
      baseVolumeCm3: 0,
      targetVolumeCm3: 0,
      summary: "",
    };
  }

  const baseH = base.altoCm && base.altoCm > 0 ? base.altoCm : 0;
  const anyTargetHasH = validTargets.some((t) => t.altoCm && t.altoCm > 0);
  const effectiveBaseH = baseH > 0 ? baseH : anyTargetHasH ? 8 : 1;

  const baseArea = Math.PI * (base.diametroCm / 2) ** 2;
  const baseVol = baseArea * effectiveBaseH * baseQty;

  let targetVol = 0;
  for (const t of validTargets) {
    const qty = t.cantidad && t.cantidad > 0 ? t.cantidad : 1;
    const h = t.altoCm && t.altoCm > 0 ? t.altoCm : effectiveBaseH;
    const area = Math.PI * (t.diametroCm / 2) ** 2;
    targetVol += area * h * qty;
  }

  if (baseVol <= 0 || targetVol <= 0) {
    return {
      valid: false,
      factor: 1,
      baseVolumeCm3: 0,
      targetVolumeCm3: 0,
      summary: "",
    };
  }

  const rawFactor = targetVol / baseVol;
  const factor = Math.max(0.01, Math.round(rawFactor * 100) / 100);

  const targetDesc = validTargets.map(formatPanLabel).join(" + ");
  const summary = `${formatPanLabel(base)} → ${targetDesc}`;

  return {
    valid: true,
    factor,
    baseVolumeCm3: Math.round(baseVol),
    targetVolumeCm3: Math.round(targetVol),
    summary,
  };
}
