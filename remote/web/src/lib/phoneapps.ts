/** Nomes dos apps mais comuns; o celular só informa o pacote. */
const known: Record<string, string> = {
  'com.google.android.youtube': 'YouTube', 'com.google.android.apps.youtube.music': 'YouTube Music', 'com.netflix.mediaclient': 'Netflix',
  'com.amazon.avod.thirdpartyclient': 'Prime Video', 'com.disney.disneyplus': 'Disney+', 'com.spotify.music': 'Spotify', 'com.whatsapp': 'WhatsApp',
  'com.instagram.android': 'Instagram', 'com.facebook.katana': 'Facebook', 'com.zhiliaoapp.musically': 'TikTok', 'com.android.chrome': 'Chrome',
  'com.google.android.apps.photos': 'Google Fotos', 'com.google.android.apps.maps': 'Google Maps', 'com.google.android.gm': 'Gmail',
  'com.google.android.apps.docs': 'Google Drive', 'com.android.settings': 'Configurações', 'com.android.vending': 'Play Store',
}

/** "com.netflix.mediaclient/.ui.Launch" -> "Netflix"; app desconhecido fica com o nome do pacote. */
export const phoneAppName = (component: string) => {
  const pkg = component.split('/')[0]
  return known[pkg] ?? pkg
}

/** Opções da lista, com os apps conhecidos primeiro. */
export const phoneApps = (components: string[]) =>
  components.map((id) => ({ id, name: phoneAppName(id), known: id.split('/')[0] in known }))
    .sort((a, b) => Number(b.known) - Number(a.known) || a.name.localeCompare(b.name, 'pt-BR'))
