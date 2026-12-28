// Outline icons that Astryx does not have, drawn like its own: 24 units, with a line of 1.5.
import type { ReactNode, SVGProps } from "react";

function outline(shape: ReactNode) {
  return function OutlineIcon(props: SVGProps<SVGSVGElement>) {
    return (
      <svg
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth={1.5}
        strokeLinecap="round"
        strokeLinejoin="round"
        aria-hidden="true"
        {...props}
      >
        {shape}
      </svg>
    );
  };
}

export const InboxIcon = outline(
  <path d="M3 13h5l1.5 3h5L16 13h5M5.5 5h13L21 13v6H3v-6z" />,
);
export const ProcessIcon = outline(
  <path d="M3 4h6v5H3zM15 15h6v5h-6zM6 9v8.5h9M9 6.5h9V15" />,
);
export const HomeIcon = outline(<path d="M4 11l8-7 8 7v9h-5v-6H9v6H4z" />);
export const AreasIcon = outline(
  <path d="M4 4h6v6H4zM14 4h6v6h-6zM4 14h6v6H4zM14 14h6v6h-6z" />,
);
export const PeopleIcon = outline(
  <path d="M9 11a3.5 3.5 0 1 0 0-7 3.5 3.5 0 0 0 0 7zM2.5 20c0-3.5 2.9-6 6.5-6s6.5 2.5 6.5 6M16 4.5a3.5 3.5 0 0 1 0 6M18 14.5c2.1.9 3.5 2.9 3.5 5.5" />,
);
export const PersonIcon = outline(
  <path d="M12 12a4 4 0 1 0 0-8 4 4 0 0 0 0 8zM4.5 21c0-3.9 3.4-6.5 7.5-6.5s7.5 2.6 7.5 6.5" />,
);
