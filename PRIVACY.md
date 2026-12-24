# Privacy information | اطلاعات حریم خصوصی

## Public website

The committed website is static HTML/CSS and image assets; there are no account forms, tracking scripts or client-side analytics in these source files. Clicking a release or guide takes you to GitHub. GitHub and any hosting infrastructure may process request metadata under their own privacy policies; this repository cannot verify or control that processing.

## Desktop application — preview limits

The public site describes a separately distributed desktop client. Its source is available in [source/](source/README.md). The exact data collection, retention, disk storage, diagnostic log contents, network destinations and deletion behaviour of the binary have not been independently verified. Therefore no no-logging, leak-proof, device-wide anonymity, encryption or guarantee about operational privacy is asserted.

Connection profiles may contain credentials, server details, subscription addresses or other sensitive material.

**Known source limitation (1.6.4 RC1):** The current source writes local profile and subscription data as ordinary JSON to `RealVPNX/profiles.json` under the operating system’s user configuration directory. The application does not encrypt that file. It may include connection credentials and subscription URLs. Treat the file, backups and any copies as sensitive, and do not send or upload them. This observation is from source inspection, not separate verification of the historical 1.6.3 binary. Encryption at rest remains a release gate.

Use only a verified trusted build and authorized test profiles; avoid entering real credentials into an unsigned preview. Do not send profile contents, subscription URLs, raw logs or API keys in public issue reports. Restore any changed proxy settings through the trusted version's safe exit and follow the verification guide.

## فارسی

وب‌سایت عمومی فقط HTML/CSS و تصاویر دارد؛ در سورس فعلی فرم حساب یا اسکریپت رهگیری و تحلیل کاربر وجود ندارد. لینک‌ها به GitHub می‌روند و میزبان می‌تواند بر اساس سیاست خودش اطلاعات درخواست را پردازش کند.

سورس برنامهٔ دسکتاپ در [پوشهٔ source](source/README.md) موجود است.

**محدودیت مشخص سورس ۱٫۶٫۴ RC1:** دادهٔ پروفایل و اشتراک به‌صورت JSON عادی در فایل `RealVPNX/profiles.json` در پوشهٔ تنظیمات کاربر سیستم‌عامل ذخیره می‌شود. برنامه این فایل را رمزگذاری نمی‌کند؛ ممکن است اطلاعات اتصال و لینک اشتراک در آن باشد. فایل، نسخه‌های پشتیبان و کپی‌های آن را حساس بدانید و ارسال یا آپلود نکنید. این مشاهده از بررسی سورس است، نه آزمون جداگانهٔ فایل اجرایی تاریخی ۱٫۶٫۳. رمزگذاری در حالت ذخیره‌سازی هنوز شرط انتشار است.

رفتار واقعی جمع‌آوری، نگهداری، حذف داده‌ها و مسیرهای شبکهٔ فایل اجرایی به‌طور مستقل تأیید نشده است؛ ادعای عدم ثبت اطلاعات، ناشناس‌سازی یا جلوگیری از نشت مطرح نمی‌شود. اطلاعات پروفایل، لینک اشتراک، کلید و گزارش خام را عمومی نکنید و دادهٔ واقعی را در نسخهٔ بدون امضا وارد نکنید.
