import * as DialogPrimitive from "@radix-ui/react-dialog";
import { X } from "lucide-react";
import { useTranslation } from "react-i18next";

import { AppearanceSection } from "@/components/AppearanceSection";
import { Button } from "@/components/ui/button";

interface AppearanceDrawerProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

/**
 * Slide-over appearance customizer drawer accessible from the top-right header.
 * Uses a light overlay so users can preview live backdrop, surface, and color changes behind it.
 */
export function AppearanceDrawer({ open, onOpenChange }: AppearanceDrawerProps) {
  const { t } = useTranslation();

  return (
    <DialogPrimitive.Root open={open} onOpenChange={onOpenChange}>
      <DialogPrimitive.Portal>
        <DialogPrimitive.Overlay className="fixed inset-0 z-50 bg-black/25 backdrop-blur-[1px] data-[state=open]:animate-in data-[state=closed]:animate-out data-[state=closed]:fade-out-0 data-[state=open]:fade-in-0" />
        <DialogPrimitive.Content className="fixed right-0 top-0 z-50 flex h-full max-h-[100dvh] w-full flex-col border-l bg-background/95 shadow-2xl backdrop-blur-md duration-200 data-[state=open]:animate-in data-[state=closed]:animate-out data-[state=closed]:fade-out-0 data-[state=open]:fade-in-0 data-[state=closed]:slide-out-to-right data-[state=open]:slide-in-from-right sm:max-w-lg sm:rounded-l-xl">
          <div className="flex shrink-0 items-start justify-between gap-3 border-b px-4 py-3.5 sm:px-5">
            <div className="min-w-0">
              <DialogPrimitive.Title className="text-base font-semibold leading-none tracking-tight">
                {t("profileTabs.appearance")}
              </DialogPrimitive.Title>
              <DialogPrimitive.Description className="mt-1 text-xs text-muted-foreground">
                {t("appearance.hint")}
              </DialogPrimitive.Description>
            </div>
            <DialogPrimitive.Close asChild>
              <Button variant="ghost" size="icon" className="h-9 w-9 shrink-0" aria-label={t("common.close")}>
                <X className="h-4 w-4" />
              </Button>
            </DialogPrimitive.Close>
          </div>
          <div className="flex-1 overflow-y-auto p-4 sm:p-5">
            <AppearanceSection />
          </div>
        </DialogPrimitive.Content>
      </DialogPrimitive.Portal>
    </DialogPrimitive.Root>
  );
}
