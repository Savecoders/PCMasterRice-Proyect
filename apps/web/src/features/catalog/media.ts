export interface HardwareVisual {
  src: string;
  alt: string;
  width: number;
  height: number;
}

export const heroHardwareVisual: HardwareVisual = {
  src: "/images/hero-bento-studio.jpg",
  alt: "Componentes de hardware de alto rendimiento en estudio PcMasterPiece",
  width: 1024,
  height: 1024,
};

export const tileGunmetalGpuVisual: HardwareVisual = {
  src: "/images/tile-gunmetal-gpu.jpg",
  alt: "Detalle de tarjeta gráfica en aluminio cepillado sobre grafito oscuro",
  width: 1024,
  height: 1024,
};

const skuVisuals: Record<string, HardwareVisual> = {
  "GPU-4060": {
    src: "/images/gpu-4060.jpg",
    alt: "Tarjeta gráfica de doble ventilador en acabado grafito mate",
    width: 800,
    height: 600,
  },
  "GPU-4070": {
    src: "/images/gpu-4070.jpg",
    alt: "Tarjeta gráfica de triple ventilador en aluminio cepillado y grafito",
    width: 800,
    height: 600,
  },
  "CPU-7600": {
    src: "/images/cpu-7600.jpg",
    alt: "Procesador de escritorio AM5 con disipador metálico de precisión",
    width: 800,
    height: 600,
  },
  "RAM-32G": {
    src: "/images/ram-32g.jpg",
    alt: "Kit de dos módulos de memoria DDR5 en aluminio negro anodizado",
    width: 800,
    height: 600,
  },
  "SSD-1TB": {
    src: "/images/ssd-1tb.jpg",
    alt: "Unidad de estado sólido SSD NVMe M.2 en negro mate",
    width: 800,
    height: 600,
  },
  "PSU-750": {
    src: "/images/psu-750.jpg",
    alt: "Fuente de poder modular 80 PLUS Gold en acabado grafito mate",
    width: 800,
    height: 600,
  },
};

const categoryVisuals: Record<string, HardwareVisual> = {
  "Tarjetas gráficas": skuVisuals["GPU-4070"],
  Procesadores: skuVisuals["CPU-7600"],
  Memorias: skuVisuals["RAM-32G"],
  Almacenamiento: skuVisuals["SSD-1TB"],
  Fuentes: skuVisuals["PSU-750"],
};

export function productVisual(sku: string, category: string, name: string): HardwareVisual {
  const match = skuVisuals[sku] ?? categoryVisuals[category] ?? skuVisuals["GPU-4060"];
  return { ...match, alt: name };
}

export function categoryVisual(category: string): HardwareVisual {
  return categoryVisuals[category] ?? skuVisuals["GPU-4060"];
}
