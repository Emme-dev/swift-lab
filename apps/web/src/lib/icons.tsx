// Outline icons that Astryx does not have, drawn like its own: 24 units, with a line of 1.5.
import type { ReactNode, SVGProps } from "react";

export function outline(shape: ReactNode) {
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

export const CheckIcon = outline(<path d="M20 6L9 17l-5-5" />);
export const EyeIcon = outline(
  <path d="M2 12c2-4.4 5.8-7 10-7s8 2.6 10 7c-2 4.4-5.8 7-10 7S4 16.4 2 12zM12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6z" />,
);
export const EyeOffIcon = outline(
  <path d="M2 12c2-4.4 5.8-7 10-7s8 2.6 10 7c-2 4.4-5.8 7-10 7S4 16.4 2 12zM12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6zM4 4l16 16" />,
);
export const ThemeIcon = outline(
  <path d="M12 2v2M14.8 16.4a6 6 0 1 1-7.2-7.2c.6-.2 1 .7.7 1.2a4 4 0 0 0 5.3 5.3c.6-.3 1.4.1 1.2.7M16 12a4 4 0 0 0-4-4M19 5l-1.3 1.3M20 12h2" />,
);
export const CloudAlertIcon = outline(
  <path d="M12 12v4M12 20h.01M17 18h.5a4.5 4.5 0 0 0 0-9h-1.8A7 7 0 1 0 7 17.7" />,
);
/** The companies' names stand beside these, so neither needs its own colours. */
export const GoogleIcon = outline(
  <path d="M12 12h8.5a8.5 8.5 0 1 1-2.6-6.1" />,
);
export const MicrosoftIcon = outline(
  <path d="M4 6l6.5-1v6H4zM13.5 4.6L20 3.5V11h-6.5zM4 13.5h6.5v6L4 18.5zM13.5 13.5H20V21l-6.5-1.1z" />,
);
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
