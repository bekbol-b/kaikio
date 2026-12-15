import type { Blocks, ServiceBlock } from "../../blocks";
import type { Lang } from "../../api";

// Starting texts for a service description, by category, in the cabinet's
// language. The master picks one and edits it; nothing here reaches clients
// unless saved.
export const TEMPLATE_KINDS = ["brows", "lashes", "manicure", "barber", "haircut"] as const;
export type TemplateKind = (typeof TEMPLATE_KINDS)[number];

export const SERVICE_TEMPLATES: Record<Lang, Record<TemplateKind, Blocks<ServiceBlock>>> = {
  ru: {
    brows: {
      includes: "Консультация и подбор формы, коррекция воском или пинцетом, окрашивание краской или хной.",
      for_whom: "Тем, кто хочет аккуратные брови без ежедневной укладки.",
      lasts: "Форма — 3–4 недели, цвет — 1–2 недели на коже и до 4 недель на волосках.",
      prepare: "За 2 недели не выщипывайте брови сами. Приходите без макияжа на бровях.",
      aftercare: "Сутки не мочите брови и не наносите косметику, 3 дня без бани и солярия.",
    },
    lashes: {
      includes: "Снятие макияжа, подбор изгиба и длины, наращивание, расчёсывание.",
      for_whom: "Тем, кто не хочет каждый день красить ресницы.",
      lasts: "3–4 недели, коррекция через 2–3 недели.",
      prepare: "Приходите без туши и макияжа на глазах. Линзы лучше снять.",
      aftercare:
        "Сутки не мочите ресницы, не трите глаза и не спите лицом в подушку. Масляные средства держите подальше от ресниц.",
    },
    manicure: {
      includes: "Снятие старого покрытия, обработка кутикулы, форма, покрытие гель-лаком, масло для кутикулы.",
      for_whom: "Для натуральных ногтей любой длины.",
      lasts: "3–4 недели.",
      prepare: "Ничего особенного не нужно. Если на ногтях покрытие другого мастера, предупредите заранее.",
      aftercare: "Работайте с бытовой химией в перчатках, увлажняйте кутикулу маслом.",
    },
    barber: {
      includes: "Консультация, стрижка машинкой и ножницами, оформление бороды, горячее полотенце, укладка.",
      for_whom: "Для любой длины волос и бороды.",
      lasts: "Форма держится 3–4 недели.",
      prepare: "Приходите с чистыми волосами. Если есть фото с примером, покажите.",
      aftercare: "Подскажу средства для укладки и ухода за бородой.",
    },
    haircut: {
      includes: "Консультация, мытьё, стрижка, укладка феном.",
      for_whom: "Для любой длины и типа волос.",
      lasts: "Форму лучше обновлять через 6–8 недель.",
      prepare: "Если есть фото с примером, возьмите. Расскажите, чем окрашены волосы.",
      aftercare: "Подскажу уход и средства под ваш тип волос.",
    },
  },
  ky: {
    brows: {
      includes: "Консультация жана форма тандоо, балауыз же кычкач менен түзөтүү, боёк же хна менен боёо.",
      for_whom: "Күн сайын жасалгалабай эле тыкан каш каалагандарга.",
      lasts: "Форма 3–4 жума, түс териде 1–2 жума, кылдарда 4 жумага чейин сакталат.",
      prepare: "2 жума мурун кашты өзүңүз жулбаңыз. Кашка макияж жасабай келиңиз.",
      aftercare: "Бир сутка кашты суу кылбаңыз жана косметика сүртпөңүз, 3 күн мончого жана солярийге барбаңыз.",
    },
    lashes: {
      includes: "Макияжды тазалоо, ийилишин жана узундугун тандоо, кирпик улоо, тароо.",
      for_whom: "Күн сайын кирпикти боёгусу келбегендерге.",
      lasts: "3–4 жума, оңдоо 2–3 жумадан кийин.",
      prepare: "Кирпикке тушь, көзгө макияж жасабай келиңиз. Линзаны чечип алганыңыз жакшы.",
      aftercare:
        "Бир сутка кирпикти суу кылбаңыз, көздү ушалабаңыз, жаздыкка бетиңиз менен жатпаңыз. Майлуу каражаттарды кирпиктен алыс кармаңыз.",
    },
    manicure: {
      includes: "Эски жабууну алуу, кутикуланы иштетүү, форма берүү, гель-лак менен жабуу, кутикулага май.",
      for_whom: "Ар кандай узундуктагы табигый тырмактар үчүн.",
      lasts: "3–4 жума.",
      prepare: "Атайын даярдык керек эмес. Тырмагыңызда башка чебердин жабуусу болсо, алдын ала эскертиңиз.",
      aftercare: "Тиричилик химиясы менен колкап кийип иштеңиз, кутикуланы май менен нымдап туруңуз.",
    },
    barber: {
      includes: "Консультация, машинка жана кайчы менен чач алуу, сакалды кооздоо, ысык сүлгү, укладка.",
      for_whom: "Ар кандай узундуктагы чач жана сакал үчүн.",
      lasts: "Форма 3–4 жума сакталат.",
      prepare: "Таза чач менен келиңиз. Үлгү сүрөт болсо, көрсөтүңүз.",
      aftercare: "Укладка жана сакал багуу үчүн каражаттарды сунуштайм.",
    },
    haircut: {
      includes: "Консультация, чач жуу, кыркуу, фен менен укладка.",
      for_whom: "Ар кандай узундуктагы жана түрдөгү чач үчүн.",
      lasts: "Форманы 6–8 жумадан кийин жаңылаган жакшы.",
      prepare: "Үлгү сүрөт болсо, ала келиңиз. Чачыңыз эмне менен боёлгонун айтыңыз.",
      aftercare: "Чачыңыздын түрүнө жараша кам көрүүнү жана каражаттарды сунуштайм.",
    },
  },
  en: {
    brows: {
      includes: "Consultation and shape mapping, shaping with wax or tweezers, tinting with dye or henna.",
      for_whom: "For anyone who wants neat brows without styling them every day.",
      lasts: "The shape lasts 3–4 weeks; the tint 1–2 weeks on skin and up to 4 weeks on the hairs.",
      prepare: "Don't pluck your brows for 2 weeks before. Come without brow makeup.",
      aftercare: "Keep your brows dry and free of makeup for 24 hours; no sauna or tanning for 3 days.",
    },
    lashes: {
      includes: "Makeup removal, choosing the curl and length, extensions, brushing.",
      for_whom: "For anyone who doesn't want to put on mascara every day.",
      lasts: "3–4 weeks; a refill after 2–3 weeks.",
      prepare: "Come without mascara or eye makeup. It's best to take out contact lenses.",
      aftercare:
        "Keep your lashes dry for 24 hours, don't rub your eyes or sleep face down. Keep oily products away from your lashes.",
    },
    manicure: {
      includes: "Removing the old polish, cuticle care, shaping, gel polish, cuticle oil.",
      for_whom: "For natural nails of any length.",
      lasts: "3–4 weeks.",
      prepare: "Nothing special. If you have another master's gel on, let me know in advance.",
      aftercare: "Wear gloves for household cleaning and keep your cuticles moisturised with oil.",
    },
    barber: {
      includes: "Consultation, clipper and scissor cut, beard shaping, hot towel, styling.",
      for_whom: "For any hair and beard length.",
      lasts: "The shape holds for 3–4 weeks.",
      prepare: "Come with clean hair. If you have an example photo, show it.",
      aftercare: "I'll suggest products for styling and beard care.",
    },
    haircut: {
      includes: "Consultation, wash, cut, blow-dry.",
      for_whom: "For any hair length and type.",
      lasts: "Best refreshed in 6–8 weeks.",
      prepare: "Bring an example photo if you have one. Tell me what your hair is coloured with.",
      aftercare: "I'll suggest care and products for your hair type.",
    },
  },
};
