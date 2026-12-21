import { NowPlaying } from '../components/NowPlaying'
import { Icon } from '../components/Icon'

export function Mirror() {
  return (
    <>
      <div class="card">
        <h2><Icon name="cast" /> Espelhamento ao vivo</h2>
        <p class="muted" style={{ margin: 0, 'font-size': '13px' }}>
          Vídeo em tempo real com áudio e controle de qualidade chega no marco 2 (#5). Por enquanto, a prévia abaixo é atualizada por prints.
        </p>
      </div>
      <NowPlaying />
    </>
  )
}
