import { BotanicalDecor, Heart, Sparkles } from "../atoms/Decor";

export function HeroBanner() {
  return (
    <section className="relative overflow-hidden rounded-panel border border-brand-200 bg-hero-mesh px-6 py-5 md:px-8 md:py-6 shadow-card">
      <BotanicalDecor
        variant="cardCorner"
        className="absolute inset-0 w-full h-full object-cover object-right-bottom opacity-60 dark:opacity-55"
      />
      <div className="hidden sm:block pointer-events-none absolute -right-4 -top-5 w-36 h-36">
        <BotanicalDecor
          variant="hydrangea"
          className="w-full h-full object-contain opacity-85 dark:opacity-80 drop-shadow-sm"
        />
      </div>

      <div className="relative z-10 sm:pr-28 space-y-1">
        <div className="flex items-center gap-2">
          <Sparkles className="w-5 h-5 shrink-0" />
          <h1 className="font-brand text-4xl md:text-[2.6rem] leading-none text-brand-700">
            Dolce Delizia <Heart className="text-[0.72em] text-heart align-middle" />
          </h1>
        </div>
        <p className="text-small text-txt-muted">
          Recetas · Escalado preciso · Dulces momentos
        </p>
      </div>
    </section>
  );
}
