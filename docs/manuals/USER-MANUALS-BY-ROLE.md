# Manuales de Usuario y Guías Rápidas por Rol — Tecnosmart / PcMasterPiece

Guía operativa para los 6 perfiles internos del **ERP Tecnosmart (`erp-web` + `erp-api`)** y los clientes del **Storefront PcMasterPiece (`apps/web` + `apps/api`)**.

---

## 1. Perfiles del ERP (`erp-web`)

### 1.1 Gerencia General (`GERENCIA`)
- **Acceso:** Semáforo MIS (`/`), Inventario (`/inventory`), Catálogo (`/catalog`), Ensamblaje (`/assembly`), Ventas (`/sales`), Compras (`/procurement`), Contabilidad (`/accounting`) y Bitácora de Auditoría (`GET /api/v1/iam/audit`).
- **Flujo diario:**
  1. Revisar KPIs gerenciales (quiebres, pedidos web confirmados vs. compensados, costo de compras de emergencia y lead time real).
  2. En **Compras y OC**, aprobar o rechazar solicitudes en estado `PENDING_CEO` (montos superiores al umbral administrativo de `$2.000,00 USD`).

### 1.2 Ventas (`VENTAS`)
- **Acceso:** Semáforo MIS (`/`), Inventario (`/inventory`), Catálogo (`/catalog`) y Ventas y FIFO (`/sales`).
- **Flujo diario:**
  1. Consultar stock de 3 estados (`Físico`, `Reservado`, `Disponible`) antes de confirmar ventas físicas.
  2. Ante un SKU agotado: revisar alternativos compatibles y fecha estimada de reposición (`in_transit_qty`), registrar reserva en tránsito o inscribir al cliente en la **Lista de Espera FIFO**.
  3. Usar **Enviar alerta crítica Ventas → Logística** cuando un producto estratégico muestre alta demanda.

### 1.3 Logística y Bodega (`LOGISTICA`)
- **Acceso:** Semáforo MIS, Inventario y Escáner (`/inventory`), Catálogo Maestro (`/catalog`) y Compras (`/procurement`).
- **Flujo diario:**
  1. Mantener políticas de stock (`min_stock`, `safety_stock`, `reorder_point`) por SKU.
  2. En **Estación de escaneo rápido (USB-HID)**: seleccionar `Ingreso (+1)` o `Despacho (-1)` y escanear con el lector físico de código de barras sin perder el foco. Cada movimiento genera una fila inmutable en `inventory_movements` y publica `inventory.stock.updated` hacia el e-commerce.
  3. Revisar solicitudes `AUTO_GENERATED` en **Compras y OC** y recibir mercancía contra Órdenes de Compra (`PO_ISSUED`), disparando automáticamente el aviso FIFO a Ventas.

### 1.4 Administración y Contabilidad (`ADMINISTRACION`)
- **Acceso:** Semáforo MIS, Ventas (lectura), Compras (`/procurement`) y Contabilidad / SRI (`/accounting`).
- **Flujo diario:**
  1. Aprobar solicitudes en estado `LOGISTICS_REVIEWED`: montos `<= $2.000 USD` pasan directo a `APPROVED`; superiores escalan a `PENDING_CEO`.
  2. Emitir Órdenes de Compra (`PO_ISSUED`) sobre solicitudes aprobadas.
  3. Registrar facturas de proveedores ejecutando **conciliación 3-Way Match** (OC + Recepción + Factura). Si concilia (`MATCHED`), el sistema genera automáticamente la clave de acceso de 49 dígitos a través de `FiscalProviderPort` (SRI Ecuador) y habilita el pago.

### 1.5 Atención al Cliente (`ATENCION_CLIENTE`)
- **Acceso (solo lectura):** Semáforo MIS, Inventario, Catálogo y Ventas/FIFO.
- **Uso:** Consultar estado de pedidos, stock disponible, alternativos y fechas estimadas de reposición para atender reclamos sin modificar saldos.

### 1.6 Tecnología y Ensamblaje (`TECNOLOGIA`)
- **Acceso:** Catálogo, Inventario y Ensamblaje PC (`/assembly`).
- **Flujo diario:**
  1. Crear orden de ensamblaje (`DRAFT`) y presionar **Reservar** (`RESERVED`) para bloquear componentes e impedir sobreventa física o web.
  2. Al finalizar el armado, presionar **Consumir** (`CONSUMED`, genera movimiento `ASSEMBLY_CONSUMPTION`); si el cliente desiste, presionar **Liberar** (`CANCELLED`, restituye `available_qty` de inmediato).

---

## 2. Guía Rápida del Cliente Storefront (`PcMasterPiece`)
1. **Explorar y comparar:** Filtrar por categoría, marca, precio y especificaciones en `/`, buscar con `⌘K` / `Ctrl+K`, o comparar hasta 4 SKUs lado a lado en `/compare`.
2. **Armador guiado (`/builder`):** Armar una PC con validación de compatibilidad en Go (socket, DDR y fuente PSU) y enviar el armado completo al carrito en un paso.
3. **Listas y avisos:** Guardar configuraciones en `/wishlists` o suscribirse a reposición FIFO en `/waitlist` cuando un SKU esté agotado.
4. **Checkout, envío y garantía:** Consultar envío referencial para Ecuador (retiro Guayaquil o envío nacional gratis desde `$300 USD`), elegir comprobante SRI (`Consumidor final`, `Cédula` o `RUC`), completar pago y seguir estados asíncronos + garantía directa de 12 meses / referencia RMA en `/orders`.
