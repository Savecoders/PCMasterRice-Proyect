import { z } from 'zod';
import { socialSubjectPattern } from './social-providers';
import { customerSubjectPattern } from './customer-identity';

const cents = z.number().int().nonnegative().safe();

export const subjectSchema = z.union([
  z.enum(['demo-shopper', 'demo-other']),
  z.string().regex(socialSubjectPattern),
  z.string().regex(customerSubjectPattern),
]);
export type Subject = z.infer<typeof subjectSchema>;

export const productSchema = z.strictObject({
  sku: z.string().min(1),
  name: z.string(),
  brand: z.string(),
  category: z.string(),
  description: z.string(),
  priceCents: cents,
  availableQty: z.number().int().nonnegative(),
  restockEta: z.union([z.iso.date(), z.iso.datetime({ offset: true })]).nullable(),
  alternatives: z.array(z.string()),
  specs: z.record(z.string(), z.string()),
});

export const catalogSchema = z.strictObject({
  items: z.array(productSchema),
  categories: z.array(z.string()),
  brands: z.array(z.string()),
  page: z.number().int().positive(),
  hasMore: z.boolean(),
});

export const compareSchema = z.strictObject({
  items: z.array(productSchema),
});

export const builderSlotSchema = z.enum([
  'cpu',
  'motherboard',
  'ram',
  'gpu',
  'storage',
  'psu',
  'case',
  'monitor',
  'audio',
  'peripheral',
]);

export const builderSlotResultSchema = z.strictObject({
  slot: builderSlotSchema,
  required: z.boolean(),
  product: productSchema.nullable(),
});

export const builderIssueSchema = z.strictObject({
  code: z.string().min(1),
  severity: z.enum(['error', 'warning']),
  slots: z.array(builderSlotSchema),
  message: z.string(),
  alternatives: z.array(productSchema),
});

export const builderEvaluationSchema = z.strictObject({
  compatible: z.boolean(),
  completeCore: z.boolean(),
  allInStock: z.boolean(),
  totalCents: cents,
  currency: z.literal('USD'),
  estimatedWatts: z.number().int().nonnegative(),
  recommendedPsuWatts: z.number().int().nonnegative(),
  selectedPsuWatts: z.number().int().nonnegative(),
  slots: z.array(builderSlotResultSchema),
  issues: z.array(builderIssueSchema),
});

const builderSkuSchema = z.string().regex(/^[A-Z0-9-]{1,40}$/);

export const builderBatchSlotsSchema = z.strictObject({
  cpu: builderSkuSchema.optional(),
  motherboard: builderSkuSchema.optional(),
  ram: builderSkuSchema.optional(),
  gpu: builderSkuSchema.optional(),
  storage: builderSkuSchema.optional(),
  psu: builderSkuSchema.optional(),
  case: builderSkuSchema.optional(),
  monitor: builderSkuSchema.optional(),
  audio: builderSkuSchema.optional(),
  peripheral: builderSkuSchema.optional(),
});

export const waitlistSubscriptionSchema = z.strictObject({
  sku: builderSkuSchema,
  productName: z.string(),
  brand: z.string(),
  category: z.string(),
  priceCents: cents,
  availableQty: z.number().int().nonnegative(),
  restockEta: z.union([z.iso.date(), z.iso.datetime({ offset: true })]).nullable(),
  status: z.enum(['WAITING', 'NOTIFIED', 'CANCELLED']),
  position: z.number().int().positive(),
  queueLength: z.number().int().positive(),
  createdAt: z.iso.datetime({ offset: true }),
});

export const waitlistListSchema = z.strictObject({
  items: z.array(waitlistSubscriptionSchema).max(20),
});

export const waitlistRemovalSchema = z.strictObject({
  removed: z.literal(true),
});

export const wishlistItemSchema = z.strictObject({
  sku: builderSkuSchema,
  name: z.string(),
  brand: z.string(),
  category: z.string(),
  priceCents: cents,
  availableQty: z.number().int().nonnegative(),
  restockEta: z.union([z.iso.date(), z.iso.datetime({ offset: true })]).nullable(),
  addedAt: z.iso.datetime({ offset: true }),
});

export const wishlistSchema = z.strictObject({
  id: z.string().min(1),
  name: z.string().min(1),
  items: z.array(wishlistItemSchema).max(20),
  totalCents: cents,
  inStockCount: z.number().int().nonnegative(),
  currency: z.literal('USD'),
  createdAt: z.iso.datetime({ offset: true }),
});

export const wishlistListSchema = z.strictObject({
  items: z.array(wishlistSchema).max(10),
});

export const bundleSchema = z.strictObject({
  code: z.string().regex(/^BUNDLE-[A-Z0-9-]{1,32}$/),
  title: z.string().min(1),
  subtitle: z.string(),
  discountPct: z.number().int().min(0).max(50),
  regularTotalCents: cents,
  discountCents: cents,
  bundleTotalCents: cents,
  currency: z.literal('USD'),
  allInStock: z.boolean(),
  items: z.array(productSchema).min(1),
});

export const bundleListSchema = z.strictObject({
  items: z.array(bundleSchema),
});

export const shippingZoneSchema = z.enum([
  'guayaquil_pickup',
  'guayaquil_urban',
  'quito_cuenca',
  'national_other',
]);

export const shippingZoneRuleSchema = z.strictObject({
  zone: shippingZoneSchema,
  label: z.string(),
  etaLabel: z.string(),
  baseCostCents: cents,
  pickup: z.boolean(),
  freeAboveCents: cents,
});

export const shippingQuoteSchema = z.strictObject({
  zone: shippingZoneSchema,
  label: z.string(),
  etaLabel: z.string(),
  costCents: cents,
  freeShippingApplied: z.boolean(),
  freeAboveCents: cents,
  warrantyMonths: z.number().int().positive(),
  warrantySummary: z.string(),
});

export const shippingEstimateSchema = z.strictObject({
  estimate: shippingQuoteSchema,
  zones: z.array(shippingZoneRuleSchema).min(1),
  currency: z.literal('USD'),
});

export const productReviewSchema = z.strictObject({
  id: z.number().int().positive(),
  rating: z.number().int().min(1).max(5),
  title: z.string(),
  body: z.string(),
  authorLabel: z.string(),
  verifiedPurchase: z.literal(true),
  createdAt: z.iso.datetime({ offset: true }),
});

export const productQuestionSchema = z.strictObject({
  id: z.number().int().positive(),
  question: z.string(),
  answer: z.string().nullable(),
  authorLabel: z.string(),
  createdAt: z.iso.datetime({ offset: true }),
  answeredAt: z.iso.datetime({ offset: true }).nullable(),
});

export const productCommunitySchema = z.strictObject({
  sku: builderSkuSchema,
  reviewCount: z.number().int().nonnegative(),
  averageRating: z.number().min(1).max(5).nullable(),
  viewerCanReview: z.boolean(),
  viewerHasReviewed: z.boolean(),
  reviews: z.array(productReviewSchema),
  questions: z.array(productQuestionSchema),
});

const lineSchema = z.strictObject({
  sku: z.string(),
  name: z.string(),
  quantity: z.number().int().min(1).max(10),
  unitPriceCents: cents,
});

export const cartSchema = z.strictObject({
  revision: z.string(),
  items: z.array(lineSchema).max(24),
  totalCents: cents,
  currency: z.literal('USD'),
});

export const statusSchema = z.enum([
  'PAYMENT_PROCESSING',
  'PAID_PENDING_FULFILLMENT',
  'CONFIRMED',
  'OUT_OF_STOCK_COMPENSATED',
]);

export const orderSchema = z.strictObject({
  id: z.string().min(1),
  status: statusSchema,
  items: z.array(lineSchema),
  totalCents: cents,
  currency: z.literal('USD'),
});

export const quantitySchema = z.strictObject({
  sku: z.string().min(1).max(128),
  quantity: z.coerce.number().int().min(0).max(10),
});

export const billingDocTypeSchema = z.enum([
  'CONSUMIDOR_FINAL',
  'RUC',
  'CEDULA',
]);

export const stripeSessionSchema = z.strictObject({
  sessionId: z.string().min(1),
  checkoutUrl: z.string().min(1),
});

export const checkoutSchema = z.strictObject({
  revision: z.string().min(1).max(256),
  expectedTotalCents: z.coerce.number().int().nonnegative().safe(),
});

export type Product = z.infer<typeof productSchema>;
export type Cart = z.infer<typeof cartSchema>;
export type Order = z.infer<typeof orderSchema>;
export type BuilderSlot = z.infer<typeof builderSlotSchema>;
export type BuilderEvaluation = z.infer<typeof builderEvaluationSchema>;
export type BuilderIssue = z.infer<typeof builderIssueSchema>;
export type WaitlistSubscription = z.infer<typeof waitlistSubscriptionSchema>;
export type Wishlist = z.infer<typeof wishlistSchema>;
export type WishlistItem = z.infer<typeof wishlistItemSchema>;
export type Bundle = z.infer<typeof bundleSchema>;
export type ShippingZone = z.infer<typeof shippingZoneSchema>;
export type ShippingEstimate = z.infer<typeof shippingEstimateSchema>;
export type ProductCommunity = z.infer<typeof productCommunitySchema>;

export const builderSlotsMeta: ReadonlyArray<{
  slot: BuilderSlot;
  number: string;
  label: string;
  hint: string;
  section: 'core' | 'setup';
  required: boolean;
  categories: readonly string[];
}> = [
  {
    slot: 'cpu',
    number: '01',
    label: 'Procesador (CPU)',
    hint: 'Define el socket y la plataforma base del equipo.',
    section: 'core',
    required: true,
    categories: ['Procesadores'],
  },
  {
    slot: 'motherboard',
    number: '02',
    label: 'Placa madre',
    hint: 'Debe coincidir con el socket del CPU y la generación de memoria.',
    section: 'core',
    required: true,
    categories: ['Placas madre'],
  },
  {
    slot: 'ram',
    number: '03',
    label: 'Memoria RAM',
    hint: 'Verifica que la generación DDR coincida con la placa madre.',
    section: 'core',
    required: true,
    categories: ['Memorias'],
  },
  {
    slot: 'gpu',
    number: '04',
    label: 'Tarjeta gráfica (GPU)',
    hint: 'Opcional si el CPU integra gráficos; determina la fuente recomendada.',
    section: 'core',
    required: false,
    categories: ['Tarjetas gráficas'],
  },
  {
    slot: 'storage',
    number: '05',
    label: 'Almacenamiento NVMe',
    hint: 'Unidad principal M.2 para sistema operativo y proyectos.',
    section: 'core',
    required: true,
    categories: ['Almacenamiento'],
  },
  {
    slot: 'psu',
    number: '06',
    label: 'Fuente de poder (PSU)',
    hint: 'Go calcula el consumo estimado y exige holgura segura.',
    section: 'core',
    required: true,
    categories: ['Fuentes'],
  },
  {
    slot: 'case',
    number: '07',
    label: 'Gabinete',
    hint: 'Se valida que admita el formato físico de la placa madre.',
    section: 'core',
    required: true,
    categories: ['Gabinetes'],
  },
  {
    slot: 'monitor',
    number: '08',
    label: 'Monitor',
    hint: 'Pantalla opcional para completar la estación de trabajo o juego.',
    section: 'setup',
    required: false,
    categories: ['Monitores'],
  },
  {
    slot: 'audio',
    number: '09',
    label: 'Audio y headsets',
    hint: 'Headsets inalámbricos o audífonos con cancelación activa.',
    section: 'setup',
    required: false,
    categories: ['Audio y headsets'],
  },
  {
    slot: 'peripheral',
    number: '10',
    label: 'Periféricos y gadgets',
    hint: 'Teclados mecánicos, mouse ultraligeros o hubs USB-C.',
    section: 'setup',
    required: false,
    categories: ['Periféricos', 'Gadgets y accesorios'],
  },
];

export const catalogSortOptions = [
  { value: '', label: 'Código SKU (A–Z)' },
  { value: 'price_asc', label: 'Precio: menor a mayor' },
  { value: 'price_desc', label: 'Precio: mayor a menor' },
  { value: 'available', label: 'Mayor stock primero' },
] as const;

export const maxCompareSkus = 4;

export const specLabels: Record<string, string> = {
  anc: 'Cancelación de ruido',
  arquitectura: 'Arquitectura',
  autonomia: 'Autonomía',
  bahias: 'Bahías de almacenamiento',
  bus: 'Bus de memoria',
  capacidad: 'Capacidad',
  carga_pd: 'Carga USB-C PD',
  certificacion: 'Certificación',
  chasis: 'Chasis',
  chipset: 'Chipset',
  compatibilidad: 'Compatibilidad',
  conector_gpu: 'Conector GPU',
  conexion: 'Conectividad',
  consumo: 'Consumo',
  dpi_max: 'DPI máximo',
  drivers: 'Drivers',
  escritura_seq: 'Escritura secuencial',
  ethernet: 'Red Ethernet',
  formato: 'Formato',
  frecuencia: 'Frecuencia',
  frecuencia_boost: 'Frecuencia boost',
  gpu_max: 'Largo máximo de GPU',
  graficos: 'Gráficos integrados',
  hot_swap: 'Hot-swap',
  interfaz: 'Interfaz',
  keycaps: 'Keycaps',
  latencia: 'Latencia',
  lectores: 'Lectores',
  lectura_seq: 'Lectura secuencial',
  memoria: 'Memoria soportada',
  microfono: 'Micrófono',
  modular: 'Cableado',
  nucleos: 'Núcleos / hilos',
  panel: 'Panel',
  perfil: 'Perfil',
  peso: 'Peso',
  placas_compatibles: 'Placas compatibles',
  potencia: 'Potencia',
  psu_recomendada: 'Fuente recomendada',
  puertos: 'Puertos',
  ranuras_m2: 'Ranuras M.2',
  resistencia: 'Resistencia',
  resolucion: 'Resolución',
  salidas: 'Salidas de video',
  sensor: 'Sensor',
  socket: 'Socket',
  switches: 'Switches',
  tamano: 'Tamaño',
  tdp: 'TDP',
  tiempo_respuesta: 'Tiempo de respuesta',
  tipo: 'Tipo',
  velocidad: 'Velocidad',
  ventilador: 'Ventilador',
  ventiladores: 'Ventiladores incluidos',
  video: 'Salida de video',
  voltaje: 'Voltaje',
  vram: 'VRAM',
};

export function formatSpecLabel(key: string): string {
  if (Object.hasOwn(specLabels, key)) {
    return specLabels[key];
  }
  const cleaned = key.replaceAll('_', ' ').trim();
  return cleaned ? cleaned[0].toUpperCase() + cleaned.slice(1) : key;
}

export const money = (value: number) =>
  new Intl.NumberFormat('es-EC', { style: 'currency', currency: 'USD' }).format(value / 100);

export const statusLabels: Record<Order['status'], string> = {
  PAYMENT_PROCESSING: 'Pago en proceso',
  PAID_PENDING_FULFILLMENT: 'Pagado · pendiente de preparación',
  CONFIRMED: 'Confirmado',
  OUT_OF_STOCK_COMPENSATED: 'Sin stock · compensado',
};
