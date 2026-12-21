import { Orders } from "../../../features/orders/orders";
export const dynamic = "force-dynamic";
export default async function Page({ params }: { params: Promise<{ id: string }> }) {
  return <Orders id={(await params).id} />;
}
