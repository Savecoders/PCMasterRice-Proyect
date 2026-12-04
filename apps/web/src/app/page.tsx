import { Catalog, type Search } from '../features/catalog/catalog';
import {
  AssemblyEditorialBanner,
  CategoryBento,
  EngineeringValueStrip,
  StoreHero,
} from '../features/catalog/sections';

export const dynamic = 'force-dynamic';

export default async function Home({
  searchParams,
}: {
  searchParams: Promise<Search>;
}) {
  const search = await searchParams;
  const isFiltered = Boolean(
    (typeof search.q === 'string' && search.q.trim()) ||
      (typeof search.category === 'string' && search.category.trim()) ||
      search.available === 'true'
  );

  return (
    <div className="space-y-10">
      {!isFiltered && <StoreHero />}
      <section id="catalogo" aria-label="Catálogo de productos">
        <Catalog search={search} />
      </section>
      {!isFiltered && (
        <>
          <CategoryBento />
          <EngineeringValueStrip />
          <AssemblyEditorialBanner />
        </>
      )}
    </div>
  );
}
