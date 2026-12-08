import { DOCUMENT } from '@angular/common';
import { EnvironmentProviders, Injectable, effect, inject, signal } from '@angular/core';
import { definePreset } from '@primeuix/themes';
import Aura from '@primeuix/themes/aura';
import { providePrimeNG } from 'primeng/config';

/**
 * PrimeNG preset on top of Aura whose colours all point at the CSS variables in styles/base.css,
 * so the three display themes and the accent colour switch by changing two html attributes.
 */
const accent = (pct: number, mix: '#fff' | '#000') => `color-mix(in srgb, var(--x-accent) ${pct}%, ${mix})`;

const scheme = {
  surface: {
    0: 'var(--x-bg)',
    50: 'var(--x-surface)',
    100: 'var(--x-input)',
    200: 'var(--x-border)',
    300: 'var(--x-border-strong)',
    400: 'var(--x-muted)',
    500: 'var(--x-muted)',
    600: 'var(--x-muted)',
    700: 'var(--x-border)',
    800: 'var(--x-input)',
    900: 'var(--x-surface)',
    950: 'var(--x-bg)',
  },
  primary: {
    color: 'var(--x-accent)',
    contrastColor: 'var(--x-on-accent)',
    hoverColor: 'var(--x-accent-hover)',
    activeColor: accent(80, '#000'),
  },
  highlight: {
    background: 'var(--x-accent-soft)',
    focusBackground: accent(20, '#fff'),
    color: 'var(--x-text)',
    focusColor: 'var(--x-text)',
  },
  mask: { background: 'var(--x-mask)', color: 'var(--x-text)' },
  formField: {
    background: 'var(--x-bg)',
    disabledBackground: 'var(--x-input)',
    filledBackground: 'var(--x-input)',
    filledHoverBackground: 'var(--x-input)',
    filledFocusBackground: 'var(--x-bg)',
    borderColor: 'var(--x-border-strong)',
    hoverBorderColor: 'var(--x-border-strong)',
    focusBorderColor: 'var(--x-accent)',
    invalidBorderColor: 'var(--x-danger)',
    color: 'var(--x-text)',
    disabledColor: 'var(--x-muted)',
    placeholderColor: 'var(--x-muted)',
    invalidPlaceholderColor: 'var(--x-danger)',
    floatLabelColor: 'var(--x-muted)',
    floatLabelFocusColor: 'var(--x-accent)',
    floatLabelActiveColor: 'var(--x-muted)',
    floatLabelInvalidColor: 'var(--x-danger)',
    iconColor: 'var(--x-muted)',
    shadow: 'none',
  },
  text: {
    color: 'var(--x-text)',
    hoverColor: 'var(--x-text)',
    mutedColor: 'var(--x-muted)',
    hoverMutedColor: 'var(--x-text)',
  },
  content: {
    background: 'var(--x-bg)',
    hoverBackground: 'var(--x-hover-strong)',
    borderColor: 'var(--x-border)',
    color: 'var(--x-text)',
    hoverColor: 'var(--x-text)',
  },
  overlay: {
    select: { background: 'var(--x-elevated)', borderColor: 'var(--x-border)', color: 'var(--x-text)' },
    popover: { background: 'var(--x-elevated)', borderColor: 'var(--x-border)', color: 'var(--x-text)' },
    modal: { background: 'var(--x-elevated)', borderColor: 'var(--x-border)', color: 'var(--x-text)' },
  },
  list: {
    option: {
      focusBackground: 'var(--x-hover-strong)',
      selectedBackground: 'var(--x-accent-soft)',
      selectedFocusBackground: 'var(--x-accent-soft)',
      color: 'var(--x-text)',
      focusColor: 'var(--x-text)',
      selectedColor: 'var(--x-text)',
      selectedFocusColor: 'var(--x-text)',
      icon: { color: 'var(--x-muted)', focusColor: 'var(--x-text)' },
    },
    optionGroup: { background: 'transparent', color: 'var(--x-muted)' },
  },
  navigation: {
    item: {
      focusBackground: 'var(--x-hover-strong)',
      activeBackground: 'var(--x-hover-strong)',
      color: 'var(--x-text)',
      focusColor: 'var(--x-text)',
      activeColor: 'var(--x-text)',
      icon: { color: 'var(--x-text)', focusColor: 'var(--x-text)', activeColor: 'var(--x-text)' },
    },
    submenuLabel: { background: 'transparent', color: 'var(--x-muted)' },
    submenuIcon: { color: 'var(--x-muted)', focusColor: 'var(--x-text)', activeColor: 'var(--x-text)' },
  },
};

export const ErkekPreset = definePreset(Aura, {
  primitive: { borderRadius: { none: '0', xs: '2px', sm: '4px', md: '4px', lg: '8px', xl: '16px' } },
  semantic: {
    primary: {
      50: accent(10, '#fff'),
      100: accent(20, '#fff'),
      200: accent(40, '#fff'),
      300: accent(60, '#fff'),
      400: accent(80, '#fff'),
      500: 'var(--x-accent)',
      600: accent(90, '#000'),
      700: accent(80, '#000'),
      800: accent(70, '#000'),
      900: accent(60, '#000'),
      950: accent(50, '#000'),
    },
    focusRing: { width: '2px', style: 'solid', color: 'var(--x-accent)', offset: '2px', shadow: 'none' },
    colorScheme: { light: scheme, dark: scheme },
  },
  components: {
    button: { root: { borderRadius: '9999px', paddingX: '1rem', paddingY: '0.5rem', label: { fontWeight: '700' } } },
    dialog: { root: { borderRadius: '16px', shadow: 'none' }, header: { padding: '0.75rem 1rem' } },
    menu: { root: { borderRadius: '12px', shadow: 'var(--x-shadow)' }, item: { padding: '0.75rem 1rem' } },
    toast: { root: { borderRadius: '4px' } },
    tooltip: { root: { background: 'rgb(91 112 131 / 0.9)', color: '#fff', borderRadius: '2px', padding: '2px 4px' } },
  },
});

/** Root providers for PrimeNG with the Erkek preset; base.css declares `@layer base, primeng`. */
export function provideErkekTheme(): EnvironmentProviders {
  return providePrimeNG({
    ripple: false,
    theme: {
      preset: ErkekPreset,
      options: { darkModeSelector: '.x-dark', cssLayer: { name: 'primeng', order: 'base, primeng' } },
    },
  });
}

export type DisplayTheme = 'light' | 'dim' | 'dark';
export type AccentColor = 'blue' | 'yellow' | 'pink' | 'purple' | 'orange' | 'green';

export const ACCENTS: { id: AccentColor; color: string }[] = [
  { id: 'blue', color: '#1d9bf0' },
  { id: 'yellow', color: '#ffd400' },
  { id: 'pink', color: '#f91880' },
  { id: 'purple', color: '#7856ff' },
  { id: 'orange', color: '#ff7a00' },
  { id: 'green', color: '#00ba7c' },
];

const STORAGE_KEY = 'erkek.display';

/** The display settings (theme + accent), saved per browser and applied to <html>. */
@Injectable({ providedIn: 'root' })
export class ThemeService {
  private readonly doc = inject(DOCUMENT);
  readonly theme = signal<DisplayTheme>('light');
  readonly accent = signal<AccentColor>('blue');

  constructor() {
    const saved = this.load();
    const prefersDark = typeof matchMedia !== 'undefined' && matchMedia('(prefers-color-scheme: dark)').matches;
    this.theme.set(saved.theme ?? (prefersDark ? 'dark' : 'light'));
    this.accent.set(saved.accent ?? 'blue');
    effect(() => {
      const html = this.doc.documentElement;
      html.dataset['theme'] = this.theme();
      html.dataset['accent'] = this.accent();
      html.classList.toggle('x-dark', this.theme() !== 'light');
      try {
        localStorage.setItem(STORAGE_KEY, JSON.stringify({ theme: this.theme(), accent: this.accent() }));
      } catch {
        /* storage unavailable */
      }
    });
  }

  private load(): { theme?: DisplayTheme; accent?: AccentColor } {
    try {
      return JSON.parse(localStorage.getItem(STORAGE_KEY) ?? '{}');
    } catch {
      return {};
    }
  }
}
