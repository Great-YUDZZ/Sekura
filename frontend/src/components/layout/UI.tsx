import { useLayoutEffect, useRef, type ReactNode } from "react";
import { X } from "lucide-react";

export function Logo() {
  return (
    <a href="/" className="brand">
      <img src="/sekura.svg" width="35" height="35" alt="" />
      Sekura
    </a>
  );
}

export function Modal({
  title,
  close,
  children,
  drawer = false,
}: {
  title: string;
  close: () => void;
  children: ReactNode;
  drawer?: boolean;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  useLayoutEffect(() => {
    const node = ref.current!;
    node.showModal();
    return () => node.close();
  }, []);
  function dismiss() {
    const node = ref.current;
    if (!node || matchMedia("(prefers-reduced-motion: reduce)").matches) {
      close();
      return;
    }
    if (node.dataset.closing) return;
    node.dataset.closing = "true";
    node.animate(
      [
        { opacity: 1 },
        {
          opacity: 0,
          transform: drawer ? "translateX(16px)" : "translateY(5px)",
        },
      ],
      { duration: 140, fill: "forwards" },
    ).onfinish = close;
  }
  return (
    <dialog
      ref={ref}
      aria-label={title}
      className={drawer ? "drawer" : ""}
      onCancel={(e) => {
        e.preventDefault();
        dismiss();
      }}
      onClick={(e) => {
        if (e.target === ref.current) dismiss();
      }}
    >
      <div className="p-6 space-y-5">
        <div className="flex justify-between gap-4 items-center">
          <h2 className="font-semibold text-lg">{title}</h2>
          <button className="btn icon" onClick={dismiss} aria-label="Tutup">
            <X />
          </button>
        </div>
        {children}
      </div>
    </dialog>
  );
}

export function Confirm({
  title,
  children,
  close,
  accept,
}: {
  title: string;
  children: ReactNode;
  close: () => void;
  accept: () => void;
}) {
  return (
    <Modal title={title} close={close}>
      <div className="text-sm">{children}</div>
      <div className="actions justify-end">
        <button className="btn" onClick={close}>
          Batal
        </button>
        <button
          className="btn primary"
          onClick={() => {
            close();
            accept();
          }}
        >
          Konfirmasi
        </button>
      </div>
    </Modal>
  );
}
