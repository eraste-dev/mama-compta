/** Zone défilante à barre fine (SimpleBar) ; le défilement reste celui de l'appareil. */
import "simplebar-react/dist/simplebar.min.css";

import type { ReactNode } from "react";
import SimpleBar from "simplebar-react";

interface Props {
  children: ReactNode;
  "aria-live"?: "polite";
}

export function ScrollArea({ children, ...rest }: Props) {
  // SimpleBar exige une hauteur explicite : le cadre prend la place libre, la zone le remplit.
  return (
    <div className="scroll-area" {...rest}>
      <SimpleBar className="scroll-area-inner">{children}</SimpleBar>
    </div>
  );
}
