<template>
  <svg class="art" viewBox="0 0 302 146" fill="none" aria-hidden="true">
    <defs>
      <pattern id="dots" width="13" height="13" patternUnits="userSpaceOnUse">
        <circle cx="5" cy="5" r="1.15" fill="currentColor" opacity=".2"/>
      </pattern>
      <radialGradient id="fade">
        <stop offset=".4" stop-color="white"/><stop offset="1" stop-color="white" stop-opacity="0"/>
      </radialGradient>
      <mask id="dim"><rect width="302" height="146" fill="url(#fade)"/></mask>
      <linearGradient id="plate" x2=".3" y2="1">
        <stop stop-color="var(--panel)"/><stop offset="1" stop-color="var(--tint)"/>
      </linearGradient>
    </defs>
    <rect width="302" height="146" fill="url(#dots)" mask="url(#dim)"/>
    <g stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round">
      <path d="M108 53c22 30 64 30 86 0M112 91c22-15 56-15 78 0M108 78h86" />
      <path d="M123 68v10m14-4v4m28-4v4m14-10v14"/>
      <g v-for="(x,i) in [51,189]" :key="x" :transform="'translate('+x+' '+(i ? 36 : 42)+')'">
        <rect x="-4" y="4" width="62" height="62" rx="16" fill="var(--tint)" stroke="none"/>
        <rect width="62" height="62" rx="16" fill="url(#plate)" />
      </g>
      <g transform="translate(82 72)">
        <path d="M-14-10v21a14 5 0 0 0 28 0v-21" fill="var(--panel)"/>
        <ellipse cy="-10" rx="14" ry="5" fill="var(--tint)"/>
        <path d="M-14 0a14 5 0 0 0 28 0"/>
      </g>
      <path d="M217 52q2 14 15 17-13 1-15 15-2-14-15-15 13-3 15-17Z" fill="var(--tint)" stroke-width="2"/>
      <path d="M232 50v10m-5-5h10M48 26v8m-4-4h8m189 81v8m-4-4h8"/>
      <circle cx="152" cy="78" r="4" fill="var(--panel)"/>
    </g>
  </svg>
</template>
