import { ProductDetail } from "../../../features/catalog/detail";
export const dynamic = "force-dynamic";
export default async function Page({ params }: { params: Promise<{ sku: string }> }) {
  return <ProductDetail sku={(await params).sku} />;
}
