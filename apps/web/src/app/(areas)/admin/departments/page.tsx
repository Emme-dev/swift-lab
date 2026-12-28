import type { Metadata } from "next";
import { DepartmentsPage } from "@/features/people/departments-page";
import { work } from "../../../../../messages/en-work";

export const metadata: Metadata = { title: work.departments.tab };

export default function Page() {
  return <DepartmentsPage />;
}
