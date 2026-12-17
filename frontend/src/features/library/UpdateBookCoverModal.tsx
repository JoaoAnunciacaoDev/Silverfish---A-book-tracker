import { useEffect, useState } from 'react'
import { updateBookCover } from '@/api/books'
import type { Book } from '@/types/book'
import { AlertCircle, BookOpen, ImagePlus, Loader2, Trash2, X } from 'lucide-react'

interface UpdateBookCoverModalProps {
  book: Book | null
  isOpen: boolean
  onClose: () => void
  onSuccess: (updatedBook: Book) => void
}

export function UpdateBookCoverModal({
  book,
  isOpen,
  onClose,
  onSuccess,
}: UpdateBookCoverModalProps) {
  const [coverUrl, setCoverUrl] = useState('')
  const [imageError, setImageError] = useState(false)
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    if (isOpen && book) {
      setCoverUrl(book.cover_url || '')
      setImageError(false)
      setError(null)
    }
  }, [isOpen, book])

  if (!isOpen || !book) return null

  const trimmedUrl = coverUrl.trim()

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError(null)

    if (trimmedUrl && !/^https?:\/\/.+/i.test(trimmedUrl)) {
      setError('Informe uma URL válida iniciada por http:// ou https://')
      return
    }

    try {
      setIsLoading(true)
      const res = await updateBookCover(book.id, trimmedUrl)
      onSuccess(res.book)
      onClose()
    } catch (err: unknown) {
      if (err instanceof Error) {
        setError(err.message)
      } else {
        setError('Erro ao atualizar a capa do livro')
      }
    } finally {
      setIsLoading(false)
    }
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-3 sm:p-4 bg-slate-950/80 backdrop-blur-xs">
      <div className="relative w-full max-w-md max-h-[90dvh] flex flex-col overflow-hidden bg-slate-900 border border-slate-800 rounded-2xl sm:rounded-3xl shadow-2xl animate-in fade-in zoom-in-95 duration-150">
        <div className="shrink-0 flex items-center justify-between px-4 py-3.5 sm:px-6 sm:py-4 border-b border-slate-800">
          <div className="flex items-center space-x-2.5 min-w-0">
            <div className="p-2 bg-emerald-500/10 text-emerald-400 rounded-xl border border-emerald-500/20 shrink-0">
              <ImagePlus className="w-5 h-5" />
            </div>
            <div className="min-w-0">
              <h3 className="text-base font-bold text-white">Alterar Capa do Livro</h3>
              <p className="text-xs text-slate-400 truncate">{book.title}</p>
            </div>
          </div>
          <button
            type="button"
            onClick={onClose}
            className="p-1.5 text-slate-400 hover:text-white rounded-lg hover:bg-slate-800 transition cursor-pointer shrink-0"
          >
            <X className="w-5 h-5" />
          </button>
        </div>

        <form onSubmit={handleSubmit} className="flex-1 min-h-0 flex flex-col overflow-hidden">
          <div className="flex-1 min-h-0 overflow-y-auto p-4 sm:p-6 space-y-4">
            {/* Pré-visualização da Capa */}
            <div className="flex flex-col items-center justify-center py-2">
              <div className="w-28 h-40 rounded-xl overflow-hidden bg-slate-800 border border-slate-700/60 flex items-center justify-center shadow-lg">
                {trimmedUrl && !imageError ? (
                  <img
                    src={trimmedUrl}
                    alt={`Prévia da capa de ${book.title}`}
                    onError={() => setImageError(true)}
                    className="w-full h-full object-cover"
                  />
                ) : (
                  <div className="flex flex-col items-center justify-center text-slate-500 p-3 text-center">
                    <BookOpen className="w-8 h-8 text-slate-600 mb-1.5" />
                    <span className="text-[11px] leading-tight font-medium">
                      {trimmedUrl && imageError ? 'Não foi possível carregar' : 'Sem capa'}
                    </span>
                  </div>
                )}
              </div>
              {trimmedUrl && imageError && (
                <p className="mt-2 text-[11px] text-amber-400 text-center">
                  Não conseguimos pré-visualizar esta URL. Verifique se o link aponta diretamente para uma imagem.
                </p>
              )}
            </div>

            {error && (
              <div className="p-3 bg-rose-500/10 border border-rose-500/20 rounded-xl text-rose-300 text-xs flex items-center space-x-2">
                <AlertCircle className="w-4 h-4 shrink-0" />
                <span>{error}</span>
              </div>
            )}

            <div className="space-y-1.5">
              <div className="flex items-center justify-between">
                <label className="text-xs font-medium text-slate-300">URL da Imagem da Capa</label>
                {trimmedUrl && (
                  <button
                    type="button"
                    onClick={() => {
                      setCoverUrl('')
                      setImageError(false)
                      setError(null)
                    }}
                    className="inline-flex items-center gap-1 text-[11px] text-rose-400 hover:text-rose-300 transition cursor-pointer"
                  >
                    <Trash2 className="w-3 h-3" />
                    <span>Remover capa</span>
                  </button>
                )}
              </div>
              <input
                type="url"
                value={coverUrl}
                onChange={(e) => {
                  setCoverUrl(e.target.value)
                  setImageError(false)
                  setError(null)
                }}
                placeholder="https://exemplo.com/capa-do-livro.jpg"
                className="w-full px-3 py-2 bg-slate-950/60 border border-slate-800 focus:border-emerald-500 rounded-xl text-sm text-white placeholder-slate-500 focus:outline-hidden transition"
              />
              <p className="text-[11px] text-slate-500">
                Cole o endereço direto de uma imagem (http:// ou https://) ou deixe em branco para remover a capa.
              </p>
            </div>
          </div>

          <div className="shrink-0 flex items-center justify-end space-x-3 px-4 py-3 sm:px-6 sm:py-4 border-t border-slate-800 bg-slate-900/95">
            <button
              type="button"
              onClick={onClose}
              disabled={isLoading}
              className="px-4 py-2 rounded-xl text-sm font-medium text-slate-400 hover:text-white hover:bg-slate-800 transition cursor-pointer"
            >
              Cancelar
            </button>
            <button
              type="submit"
              disabled={isLoading}
              className="inline-flex items-center space-x-2 px-5 py-2 rounded-xl bg-emerald-600 hover:bg-emerald-500 disabled:bg-slate-800 text-white font-medium text-sm transition cursor-pointer disabled:cursor-not-allowed"
            >
              {isLoading && <Loader2 className="w-4 h-4 animate-spin" />}
              <span>Salvar Capa</span>
            </button>
          </div>
        </form>
      </div>
    </div>
  )
}
