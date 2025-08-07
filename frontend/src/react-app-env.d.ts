// src/react-app-env.d.ts
declare namespace React {
  interface IframeHTMLAttributes<T> {
    credentials?: 'include' | 'omit' | 'same-origin';
  }
}