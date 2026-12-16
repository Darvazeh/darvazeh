# Security

## Reporting a vulnerability

Please **do not** open a public issue. Use GitHub's [private vulnerability reporting](https://github.com/darvazeh/darvazeh/security/advisories/new). We aim to answer within a week.

## What Darvazeh does and does not protect

- By default Darvazeh uses **free public proxies**. Their operators can see which sites you connect to, and can see and change any traffic that is not HTTPS. **Do not use them for banking, passwords or personal data.** Use [your own server](docs/own-server.md) for that.
- The local relay listens only on `127.0.0.1`. Its control API requires a custom header, so websites can't drive it from your browser.
- The installer needs no root. Everything is in your home folder, and `scripts/uninstall.sh` restores your previous browser proxy settings.

---

## امنیت (فارسی)

مشکل امنیتی را در Issue عمومی ننویسید؛ از [گزارش خصوصی](https://github.com/darvazeh/darvazeh/security/advisories/new) استفاده کنید.

پروکسی‌های رایگان امن نیستند: صاحب سرور می‌تواند ببیند به چه سایت‌هایی وصل می‌شوید. برای بانک، رمز عبور و اطلاعات شخصی از [سرور شخصی خودتان](docs/own-server.md) استفاده کنید.
