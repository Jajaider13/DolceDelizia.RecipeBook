import { Outlet } from "react-router-dom";
import { SidebarNav } from "../organisms/SidebarNav";
import { TopBar } from "../organisms/TopBar";
import { BottomNav } from "../organisms/BottomNav";
import { BotanicalBackdrop } from "../atoms/Decor";

export function MainLayout() {
  return (
    <div className="relative flex h-screen text-txt-main overflow-hidden">
      <BotanicalBackdrop />

      <div className="relative z-10 flex w-full h-full">
        <SidebarNav />
        <div className="flex flex-1 min-w-0 flex-col">
          <TopBar />
          <main className="flex-1 overflow-y-auto px-5 py-6 md:px-8 md:py-7 lg:px-10 lg:py-8 pb-24 md:pb-8">
            <div className="mx-auto w-full max-w-[1600px]">
              <Outlet />
            </div>
          </main>
        </div>
      </div>

      <BottomNav />
    </div>
  );
}
