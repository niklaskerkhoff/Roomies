import { useEffect } from 'react'
import { create } from 'zustand'
import { Button } from '.'

interface Toast {
  id: number
  text: string
  action?: { label: string; run: () => void }
}

interface ToastState {
  toast: Toast | null
  show(text: string, action?: Toast['action']): void
  hide(): void
}

export const useToast = create<ToastState>()((set, get) => ({
  toast: null,
  show: (text, action) => set({ toast: { id: (get().toast?.id ?? 0) + 1, text, action } }),
  hide: () => set({ toast: null }),
}))

const VISIBLE_MS = 6000

/** Shows the latest message above the navigation. */
export function ToastHost() {
  const { toast, hide } = useToast()
  useEffect(() => {
    if (!toast) return
    const timer = setTimeout(hide, VISIBLE_MS)
    return () => clearTimeout(timer)
  }, [toast, hide])
  return (
    <div className="toast-host" role="status">
      {toast && (
        <div className="toast" key={toast.id}>
          <span className="grow">{toast.text}</span>
          {toast.action && (
            <Button onClick={() => { toast.action?.run(); hide() }}>{toast.action.label}</Button>
          )}
        </div>
      )}
    </div>
  )
}
