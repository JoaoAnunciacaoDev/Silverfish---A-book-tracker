import { useState } from 'react'
import { Star } from 'lucide-react'

interface StarRatingProps {
  value: number
  onChange?: (val: number) => void
  max?: number
  readOnly?: boolean
  size?: 'sm' | 'md' | 'lg'
  showBadge?: boolean
  className?: string
}

export function StarRating({
  value,
  onChange,
  max = 10,
  readOnly = false,
  size = 'md',
  showBadge = true,
  className = '',
}: StarRatingProps) {
  const [hoverValue, setHoverValue] = useState<number | null>(null)

  const displayValue = hoverValue !== null ? hoverValue : value

  const iconSizes = {
    sm: 'w-3 h-3',
    md: 'w-4 h-4 sm:w-5 sm:h-5',
    lg: 'w-5 h-5 sm:w-6 sm:h-6',
  }

  const starIndices = Array.from({ length: max }, (_, i) => i + 1)

  const handleMouseMove = (starIdx: number, e: React.MouseEvent<HTMLDivElement>) => {
    if (readOnly) return
    const rect = e.currentTarget.getBoundingClientRect()
    const isLeftHalf = e.clientX - rect.left < rect.width / 2
    setHoverValue(isLeftHalf ? starIdx - 0.5 : starIdx)
  }

  const handleClick = (starIdx: number, e: React.MouseEvent<HTMLDivElement>) => {
    if (readOnly || !onChange) return
    const rect = e.currentTarget.getBoundingClientRect()
    const isLeftHalf = e.clientX - rect.left < rect.width / 2
    const targetVal = isLeftHalf ? starIdx - 0.5 : starIdx
    // Se clicar no mesmo valor, zera se for 0.5, ou define o valor
    onChange(targetVal)
  }

  return (
    <div className={`flex flex-wrap items-center gap-2 ${className}`}>
      <div
        className="flex items-center gap-0.5 sm:gap-1"
        onMouseLeave={() => !readOnly && setHoverValue(null)}
      >
        {starIndices.map((starIdx) => {
          const isFull = displayValue >= starIdx
          const isHalf = !isFull && displayValue >= starIdx - 0.5

          return (
            <div
              key={starIdx}
              onMouseMove={(e) => handleMouseMove(starIdx, e)}
              onClick={(e) => handleClick(starIdx, e)}
              className={`relative select-none transition-transform ${
                !readOnly ? 'cursor-pointer hover:scale-120' : ''
              }`}
              title={readOnly ? undefined : `${starIdx - 0.5} ou ${starIdx} estrelas`}
            >
              {isFull ? (
                <Star
                  className={`${iconSizes[size]} fill-amber-400 text-amber-400 drop-shadow-xs`}
                />
              ) : isHalf ? (
                <div className="relative">
                  {/* Fundo vazio */}
                  <Star className={`${iconSizes[size]} text-slate-700`} />
                  {/* Meia estrela sobreposta */}
                  <div className="absolute inset-0 overflow-hidden w-1/2">
                    <Star
                      className={`${iconSizes[size]} fill-amber-400 text-amber-400 drop-shadow-xs`}
                    />
                  </div>
                </div>
              ) : (
                <Star className={`${iconSizes[size]} text-slate-700 hover:text-slate-500`} />
              )}
            </div>
          )
        })}
      </div>

      {showBadge && (
        <div className="flex items-center gap-1.5 ml-1">
          <span className="font-mono font-extrabold text-amber-400 text-xs sm:text-sm bg-amber-500/10 border border-amber-500/20 px-2 py-0.5 rounded-lg">
            {displayValue.toFixed(1)} <span className="text-[10px] text-slate-400 font-normal">/ {max}</span>
          </span>

          {!readOnly && onChange && (
            <div className="flex items-center gap-1 text-[11px]">
              <button
                type="button"
                onClick={() => onChange(Math.max(0, parseFloat((value - 0.5).toFixed(1))))}
                disabled={value <= 0}
                className="px-1.5 py-0.5 bg-slate-900 border border-slate-800 hover:border-slate-700 rounded text-slate-300 hover:text-white disabled:opacity-40 cursor-pointer disabled:cursor-not-allowed"
                title="Diminuir 0.5"
              >
                -0.5
              </button>
              <button
                type="button"
                onClick={() => onChange(Math.min(max, parseFloat((value + 0.5).toFixed(1))))}
                disabled={value >= max}
                className="px-1.5 py-0.5 bg-slate-900 border border-slate-800 hover:border-slate-700 rounded text-slate-300 hover:text-white disabled:opacity-40 cursor-pointer disabled:cursor-not-allowed"
                title="Aumentar 0.5"
              >
                +0.5
              </button>
              {value > 0 && (
                <button
                  type="button"
                  onClick={() => onChange(0)}
                  className="text-[10px] text-slate-500 hover:text-slate-300 underline ml-1 cursor-pointer"
                >
                  Zerar
                </button>
              )}
            </div>
          )}
        </div>
      )}
    </div>
  )
}
