'use client';
import { useEffect } from 'react';
import Link from 'next/link';
import { create } from 'zustand';
import { onCLS, onLCP, onINP, type Metric } from 'web-vitals';
const useMenu = create<{ open: boolean; toggle: () => void }>(set => ({ open: false, toggle: () => set(state => ({ open: !state.open })) }));
export function Navigation() {
  const { open, toggle } = useMenu();
  return <><button type="button" className="menu-toggle" aria-expanded={open} aria-controls="store-navigation" onClick={toggle}>Menú</button><nav id="store-navigation" aria-label="Principal" className={open ? 'navigation open' : 'navigation'}><Link href="/">Catálogo</Link><Link href="/orders" prefetch={false}>Mis pedidos</Link><Link href="/sign-in" prefetch={false}>Mi cuenta</Link><Link href="/cart" prefetch={false} className="cart-link">Carrito <span aria-hidden="true">↗</span></Link></nav></>;
}
let started = false;
export function Vitals() {
  useEffect(() => {
    if (started || !['localhost', '127.0.0.1', '[::1]'].includes(window.location.hostname)) return;
    started = true;
    const report = ({ name, value, rating, id }: Metric) => {
      const detail = { name, value, rating, id };
      document.documentElement.dataset[`vital${name}`] = String(value);
      window.dispatchEvent(new CustomEvent('pcmasterpiece:vital', { detail }));
    };
    onCLS(report); onLCP(report); onINP(report);
  }, []);
  return null;
}
