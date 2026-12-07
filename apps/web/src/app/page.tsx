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
      (typeof search.brand === 'string' && search.brand.trim()) ||
      (typeof search.sort === 'string' && search.sort.trim()) ||
      (typeof search.minUsd === 'string' && search.minUsd.trim()) ||
      (typeof search.maxUsd === 'string' && search.maxUsd.trim()) ||
      (typeof search.minPrice === 'string' && search.minPrice.trim()) ||
      (typeof search.maxPrice === 'string' && search.maxPrice.trim()) ||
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
