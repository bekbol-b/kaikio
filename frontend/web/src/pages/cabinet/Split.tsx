import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { EmptyState, useDesktop } from "../../components/ui";

/**
 * A list with the open item beside it on a computer (clients, messages).
 * On a phone the open item takes the whole screen instead of the list.
 */
export default function Split({ list, detail, empty }: { list: ReactNode; detail?: ReactNode; empty: string }) {
  const { t } = useTranslation();
  if (!useDesktop()) return <>{detail ?? list}</>;
  return (
    <div className="grid grid-cols-[minmax(0,400px)_minmax(0,1fr)] items-start gap-6">
      <div className="min-w-0">{list}</div>
      <div className="min-w-0 pt-7">
        {detail ?? (
          <div className="pt-16">
            <EmptyState>{t(empty)}</EmptyState>
          </div>
        )}
      </div>
    </div>
  );
}
