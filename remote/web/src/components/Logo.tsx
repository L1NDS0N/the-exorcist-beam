/** Marca The Exorcist Beam: projetor dispara o feixe e exorciza o fantasminha. animated = login. */
export function Logo(p: { size?: number; animated?: boolean }) {
  return (
    <svg class={p.animated ? 'logo animated' : 'logo'} width={p.size ?? 32} height={p.size ?? 32} viewBox="0 0 128 128" role="img" aria-label="The Exorcist Beam">
        <defs><linearGradient id="beam" x1="0" x2="1" y1="0" y2="0"><stop offset="0" stop-color="#CECBF6" stop-opacity=".95"/><stop offset="1" stop-color="#CECBF6" stop-opacity=".08"/></linearGradient></defs>
        <g class="beam"><polygon points="30,57 120,22 120,106 30,71" fill="url(#beam)"/></g>
        <g class="lens"><rect x="8" y="50" width="22" height="28" rx="7" fill="#2e2e38"/><circle cx="26" cy="64" r="9" fill="#CECBF6"/><circle cx="26" cy="64" r="4" fill="#26215C"/></g>
        <g class="ghost"><path d="M66 88V60a17 17 0 0 1 34 0v28l-5.7-5-5.6 5-5.7-5-5.6 5-5.7-5z" fill="#FAEEDA"/>
          <ellipse cx="77" cy="60" rx="2.6" ry="3.6" fill="#26215C"/><ellipse cx="89" cy="60" rx="2.6" ry="3.6" fill="#26215C"/><ellipse cx="83" cy="71" rx="3" ry="3.8" fill="#26215C"/></g>
        <g class="spark" fill="#F6D58E"><path d="M106 34l2 5 5 2-5 2-2 5-2-5-5-2 5-2z"/><path d="M58 40l1.4 3.6 3.6 1.4-3.6 1.4-1.4 3.6-1.4-3.6-3.6-1.4 3.6-1.4z"/></g>
    </svg>
  )
}
