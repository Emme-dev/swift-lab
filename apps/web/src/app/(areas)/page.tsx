import { cookies } from "next/headers";
import { StartPage } from "@/features/session/start-page";
import { choiceCookies } from "@/lib/choices";

export default async function HomePage() {
  const area = (await cookies()).get(choiceCookies.area)?.value;
  return <StartPage lastArea={area} />;
}
