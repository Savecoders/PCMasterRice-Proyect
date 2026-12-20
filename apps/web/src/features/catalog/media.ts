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
  "AUD-CLOUD3": {
    src: "/images/aud-cloud3.jpg",
    alt: "Headset inalámbrico negro mate con horquillas de aluminio cepillado y micrófono desmontable",
    width: 800,
    height: 600,
  },
  "AUD-WH720": {
    src: "/images/aud-wh720.jpg",
    alt: "Audífonos inalámbricos over-ear con cancelación activa de ruido en acabado carbón mate",
    width: 800,
    height: 600,
  },
  "KEY-K65": {
    src: "/images/key-k65.jpg",
    alt: "Teclado mecánico compacto 75% inalámbrico en aluminio negro mate con perilla giratoria",
    width: 800,
    height: 600,
  },
  "MOU-GPX2": {
    src: "/images/mou-gpx2.jpg",
    alt: "Mouse inalámbrico simétrico ultraligero en acabado negro mate",
    width: 800,
    height: 600,
  },
  "MON-G27Q": {
    src: "/images/mon-g27q.jpg",
    alt: "Monitor plano de 27 pulgadas QHD con biseles delgados y soporte de aluminio cepillado",
    width: 800,
    height: 600,
  },
  "GAD-DOCK7": {
    src: "/images/gad-dock7.jpg",
    alt: "Hub USB-C 8 en 1 de aluminio anodizado con cable trenzado",
    width: 800,
    height: 600,
  },
  "MB-B650M": {
    src: "/images/mb-b650m.jpg",
    alt: "Placa madre Micro-ATX AM5 en negro carbón con disipadores de aluminio cepillado",
    width: 800,
    height: 600,
  },
  "MB-B760M": {
    src: "/images/mb-b760m.jpg",
    alt: "Placa madre Micro-ATX LGA1700 en pizarra oscura con disipadores plateados",
    width: 800,
    height: 600,
  },
  "PSU-650": {
    src: "/images/psu-650.jpg",
    alt: "Fuente de poder ATX de 650 W totalmente modular en negro anodizado",
    width: 800,
    height: 600,
  },
  "PSU-450": {
    src: "/images/psu-450.jpg",
    alt: "Fuente de poder ATX compacta de 450 W en acabado grafito mate",
    width: 800,
    height: 600,
  },
  "CASE-4000D": {
    src: "/images/case-4000d.jpg",
    alt: "Gabinete Mid-Tower ATX negro mate con panel frontal perforado y vidrio templado",
    width: 800,
    height: 600,
  },
};

const categoryVisuals: Record<string, HardwareVisual> = {
  "Tarjetas gráficas": skuVisuals["GPU-4070"],
  Procesadores: skuVisuals["CPU-7600"],
  "Placas madre": skuVisuals["MB-B650M"],
  Memorias: skuVisuals["RAM-32G"],
  Almacenamiento: skuVisuals["SSD-1TB"],
  Fuentes: skuVisuals["PSU-650"],
  Gabinetes: skuVisuals["CASE-4000D"],
  "Audio y headsets": skuVisuals["AUD-CLOUD3"],
  Periféricos: skuVisuals["KEY-K65"],
  Monitores: skuVisuals["MON-G27Q"],
  "Gadgets y accesorios": skuVisuals["GAD-DOCK7"],
};

export function productVisual(sku: string, category: string, name: string): HardwareVisual {
  const match = skuVisuals[sku] ?? categoryVisuals[category] ?? skuVisuals["GPU-4060"];
  return { ...match, alt: name };
}

export function categoryVisual(category: string): HardwareVisual {
  return categoryVisuals[category] ?? skuVisuals["GPU-4060"];
}
