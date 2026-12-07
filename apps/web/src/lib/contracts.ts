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

export const checkoutSchema = z.strictObject({
  revision: z.string().min(1).max(256),
  expectedTotalCents: z.coerce.number().int().nonnegative().safe(),
});

export type Product = z.infer<typeof productSchema>;
export type Cart = z.infer<typeof cartSchema>;
export type Order = z.infer<typeof orderSchema>;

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
  bus: 'Bus de memoria',
  capacidad: 'Capacidad',
  carga_pd: 'Carga USB-C PD',
  certificacion: 'Certificación',
  chasis: 'Chasis',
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
  potencia: 'Potencia',
  psu_recomendada: 'Fuente recomendada',
  puertos: 'Puertos',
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
