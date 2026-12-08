# Panduan Desain UI/UX, Aksesibilitas, Tipografi, dan Arsitektur Modul ERP (Standar SAP S/4HANA)

Dokumen ini disusun sebagai referensi arsitektur desain dan fungsional untuk pengembangan sistem ERP kelas enterprise yang terinspirasi dari **SAP S/4HANA** dan **SAP Fiori Design System (Horizon)**. Fokus utamanya adalah produktivitas kerja jangka panjang (8+ jam/hari), akurasi pembacaan data padat, aksesibilitas tinggi, serta kelengkapan proses bisnis terintegrasi.

---

## 1. Palet Warna Profesional & Ergonomis

Antarmuka ERP digunakan berjam-jam setiap hari untuk memproses tabel transaksi, jurnal akuntansi, dan formulir kompleks. Prinsip utama palet warna ERP adalah **Low-Fatigue Neutral Canvas** (latar belakang netral lembut untuk mengurangi silau) dengan **High-Signal Semantic Accents** (warna aksen hanya muncul untuk aksi utama dan status kritikal).

> **Prinsip Ergonomi Utama:** Hindari penggunaan putih murni (`#FFFFFF`) sebagai latar belakang seluruh layar bersamaan dengan teks hitam pekat (`#000000`), karena kontras ekstrem memicu efek *halation* (teks tampak berpendar) yang mempercepat kelelahan mata.

### A. Mode Terang (Light Mode — Rekomendasi Default Kantor)

#### 1. Permukaan & Netral (Canvas, Surface & Borders)
| Token | Hex | RGB | Penggunaan |
| :--- | :--- | :--- | :--- |
| `--bg-canvas` | `#F5F6F7` | `245, 246, 247` | Latar belakang utama halaman (*shell background*) |
| `--bg-surface` | `#FFFFFF` | `255, 255, 255` | Kartu (*card*), panel form, kontainer tabel, modal |
| `--bg-subtle` | `#EDF0F3` | `237, 240, 243` | Header tabel, sidebar sekunder, baris zebra (*alternate row*) |
| `--bg-hover` | `#E8EEF5` | `232, 238, 245` | State *hover* pada baris tabel atau item menu |
| `--bg-selected` | `#DCEBFE` | `220, 235, 254` | Baris tabel atau tab yang sedang aktif/dipilih |
| `--border-subtle` | `#D9E0E6` | `217, 224, 230` | Garis pemisah (*divider*), grid tabel |
| `--border-strong` | `#7A8A9A` | `122, 138, 154` | Border input form, checkbox, radio button (memenuhi rasio ≥ 3:1) |

#### 2. Warna Merek & Interaktif (Brand & Actions)
| Token | Hex | RGB | Penggunaan | Kontras vs `#FFFFFF` |
| :--- | :--- | :--- | :--- | :--- |
| `--brand-primary` | `#0057D2` | `0, 87, 210` | Tombol aksi utama (*Save, Post, Approve*), tautan aktif | **6.68:1** (AA+) |
| `--brand-primary-hover` | `#0044A6` | `0, 68, 166` | State *hover* tombol utama | **9.24:1** (AAA) |
| `--brand-primary-active` | `#003380` | `0, 51, 128` | State *pressed/active* | **12.16:1** (AAA) |
| `--brand-shell-header` | `#1B2A3A` | `27, 42, 58` | Top navigation bar (*Shell Bar*) untuk jangkar visual | **14.62:1** (AAA) |
| `--focus-ring` | `#0057D2` | `0, 87, 210` | Outline fokus navigasi keyboard (`2px solid`) | **6.68:1** |

#### 3. Hierarki Teks (Typography Colors)
| Token | Hex | Penggunaan | Kontras vs `#FFFFFF` | Kontras vs `#F5F6F7` |
| :--- | :--- | :--- | :--- | :--- |
| `--text-primary` | `#1D2D3E` | Teks utama, angka ledger, nilai input, heading | **13.85:1** (AAA) | **12.78:1** (AAA) |
| `--text-secondary` | `#4A5B6C` | Label form, header kolom tabel, metadata | **6.92:1** (AA+) | **6.38:1** (AA+) |
| `--text-muted` | `#5B6B7C` | *Helper text*, *placeholder*, timestamp | **5.39:1** (AA) | **4.97:1** (AA) |
| `--text-inverse` | `#FFFFFF` | Teks di atas tombol primer atau *Shell Bar* gelap | — | — |

#### 4. Warna Semantik & Status Transaksi (Semantic Colors)
Gunakan warna latar (*tint*) lembut dengan teks gelap agar status cepat dipindai tanpa mengganggu konsentrasi.

| Status | Teks / Ikon | Latar Badge (`Tint`) | Border | Contoh Penggunaan ERP |
| :--- | :--- | :--- | :--- | :--- |
| **Success (Positive)** | `#106238` | `#E6F4EC` | `#84C9A4` | *Posted, Approved, Paid, Stock Available, Goods Received* |
| **Warning (Critical/Pending)** | `#8A4B08` | `#FEF3E2` | `#EBB96E` | *Pending Approval, Low Stock, Due Soon, Partial Delivery* |
| **Error (Negative)** | `#B01E28` | `#FCEBEC` | `#E8999F` | *Rejected, Overdue, Blocked, Out of Stock, Validation Error* |
| **Info (Informative)** | `#0052A3` | `#E8F2FC` | `#91C2F2` | *In Process, Open, Submitted, Syncing* |
| **Neutral (Draft/Closed)** | `#475569` | `#F1F5F9` | `#CBD5E1` | *Draft, Archived, Cancelled, Closed* |

#### 5. Palet Visualisasi Data & Chart (Colorblind-Safe)
Urutan warna yang aman untuk penderita buta warna (*Deuteranopia/Protanopia*) pada grafik KPI, tren arus kas, dan komparasi cabang:
1. `#0057D2` (Enterprise Blue)
2. `#0D9488` (Teal)
3. `#D97706` (Amber Ochre)
4. `#7C3AED` (Deep Violet)
5. `#DB2777` (Magenta Rose)
6. `#475569` (Cool Slate)

---

### B. Mode Gelap (Dark Mode — Ergonomi Shift Malam / Gudang / NOC)

Hindari `#000000` murni; gunakan *dark blue-slate* untuk menjaga kedalaman elevasi dan kenyamanan mata di ruangan redup.

| Token | Hex | Penggunaan |
| :--- | :--- | :--- |
| `--dark-bg-canvas` | `#12171D` | Latar belakang utama |
| `--dark-bg-surface` | `#1B232C` | Kartu, panel form, tabel |
| `--dark-bg-subtle` | `#232D38` | Header tabel, baris zebra |
| `--dark-border-subtle` | `#323F4E` | Divider & garis grid tabel |
| `--dark-border-strong` | `#64748B` | Border input form |
| `--dark-text-primary` | `#EAEFF5` | Teks utama (kontras ~13.5:1 terhadap `#1B232C`) |
| `--dark-text-secondary` | `#A5B4C4` | Label & metadata (kontras ~7.2:1) |
| `--dark-brand-primary` | `#4DA3FF` | Tautan & aksi utama di latar gelap |
| `--dark-success-text` | `#5CE09B` | Status positif |
| `--dark-warning-text` | `#F7B955` | Status peringatan |
| `--dark-error-text` | `#FF7A85` | Status error/blokir |

---

### C. Implementasi CSS Variables (Siap Salin)

```css
:root {
  /* Surfaces */
  --erp-bg-canvas: #f5f6f7;
  --erp-bg-surface: #ffffff;
  --erp-bg-subtle: #edf0f3;
  --erp-bg-hover: #e8eef5;
  --erp-bg-selected: #dcebfe;
  --erp-border-subtle: #d9e0e6;
  --erp-border-strong: #7a8a9a;

  /* Brand */
  --erp-brand-primary: #0057d2;
  --erp-brand-primary-hover: #0044a6;
  --erp-brand-primary-active: #003380;
  --erp-shell-bg: #1b2a3a;

  /* Text */
  --erp-text-primary: #1d2d3e;
  --erp-text-secondary: #4a5b6c;
  --erp-text-muted: #5b6b7c;
  --erp-text-inverse: #ffffff;

  /* Semantic */
  --erp-success-fg: #106238;
  --erp-success-bg: #e6f4ec;
  --erp-warning-fg: #8a4b08;
  --erp-warning-bg: #fef3e2;
  --erp-error-fg: #b01e28;
  --erp-error-bg: #fcebec;
  --erp-info-fg: #0052a3;
  --erp-info-bg: #e8f2fc;
}

[data-theme="dark"] {
  --erp-bg-canvas: #12171d;
  --erp-bg-surface: #1b232c;
  --erp-bg-subtle: #232d38;
  --erp-bg-hover: #293543;
  --erp-bg-selected: #1e3a5f;
  --erp-border-subtle: #323f4e;
  --erp-border-strong: #64748b;

  --erp-brand-primary: #4da3ff;
  --erp-brand-primary-hover: #74b8ff;
  --erp-shell-bg: #0d1217;

  --erp-text-primary: #eaeff5;
  --erp-text-secondary: #a5b4c4;
  --erp-text-muted: #8496a9;
}
```

---

## 2. Panduan Aksesibilitas & Kenyamanan Mata Jangka Panjang

Mengacu pada standar **WCAG 2.1 & 2.2 Level AA (dan AAA untuk data finansial)** serta standar ergonomi perangkat lunak perkantoran (**ISO 9241-110**).

### A. Standar Rasio Kontras
1. **Teks Normal (< 18px regular / < 14px bold):** Minimal **4.5:1** (WCAG AA). Untuk angka akuntansi, saldo, dan nilai kontrak, targetkan **≥ 7:1** (WCAG AAA).
2. **Teks Besar (≥ 18px regular atau ≥ 14px bold):** Minimal **3:1**.
3. **Komponen Non-Teks (WCAG 1.4.11):** Border input teks, checkbox, toggle, garis grafik, dan ikon interaktif wajib memiliki kontras minimal **3:1** terhadap latar di sekitarnya.
4. **Placeholder Bukan Label:** Jangan jadikan *placeholder* sebagai pengganti `<label>`. Selalu tampilkan label persisten di atas atau di samping field dengan rasio kontras ≥ 4.5:1.

### B. Jangan Bergantung pada Warna Saja (*Color Independence*)
Sekitar 8% pria mengalami defisiensi penglihatan warna (merah-hijau). Di sistem ERP:
- Selalu pasangkan **Warna + Ikon + Teks** pada setiap status transaksi:
  - Contoh: `[✓] Posted` (Hijau), `[!] Pending` (Kuning/Amber), `[×] Blocked` (Merah).
- Pada laporan keuangan, angka negatif jangan hanya berwarna merah; gunakan format tanda kurung `(12.500.000)` atau tanda minus `-12.500.000`.
- Pada grafik/chart, tambahkan pola garis berbeda (*solid vs dashed*) atau label nilai langsung (*data labels*).

### C. Ergonomi Visual untuk Penggunaan 8+ Jam
1. **Mode Kepadatan Adaptif (*Content Density*) — Pola SAP Fiori:**
   - **Compact Mode (Desktop / Power User):** Tinggi baris tabel `32px–36px`, input `32px`, padding ketat agar operator akuntansi/gudang dapat melihat lebih banyak transaksi tanpa *scrolling* berlebihan.
   - **Cozy Mode (Default / Tablet / Touch):** Tinggi baris tabel `44px–48px`, input `40px–44px` untuk mengurangi kesalahan klik.
2. **Alat Bantu Pelacakan Baris Tabel:**
   - Aktifkan **Row Hover Highlight** (`--bg-hover`) dan **Sticky First Columns** (misal: Nomor Dokumen / Kode Material tetap menempel saat tabel digeser horizontal).
   - Gunakan *zebra striping* sangat tipis (`#FFFFFF` dan `#F9FAFB`) hanya jika tabel memiliki lebih dari 6 kolom.
3. **Pengendalian Lebar Baris Teks (*Measure*):**
   - Untuk catatan, deskripsi barang, atau modal konfirmasi, batasi panjang teks maksimal **60–75 karakter per baris** agar mata tidak lelah berpindah baris.

### D. Aksesibilitas Keyboard & Power-User
Pengguna ERP profesional sering memasukkan ratusan transaksi per hari menggunakan keyboard.
- **Visible Focus Indicator:** Setiap elemen interaktif wajib memiliki cincin fokus jelas (`outline: 2px solid var(--erp-brand-primary); outline-offset: 2px;`). Jangan pernah menghapus `outline` tanpa pengganti yang setara.
- **Pintasan Global (*Shortcuts*):**
  - `Ctrl + K` / `/`: Buka *Command Bar* (pencarian cepat modul/kode transaksi ala SAP T-Code).
  - `Ctrl + S`: Simpan / Post dokumen.
  - `Esc`: Tutup modal/drawer atau batalkan mode edit sel.
  - Navigasi antar-sel tabel dengan tombol panah (`↑`, `↓`, `←`, `→`) dan `Tab` / `Shift + Tab`.
- **Target Sentuh & Klik:** Minimal `24×24px` (WCAG 2.2 AA) pada desktop *compact*, dan `44×44px` pada perangkat sentuh/scanner gudang.

### E. Dukungan Preferensi Sistem
- Hormati `prefers-reduced-motion: reduce` (matikan animasi transisi yang tidak perlu; antarmuka ERP harus terasa instan, bukan lambat karena animasi).
- Pastikan antarmuka tetap berfungsi baik saat pengguna memperbesar browser (**Zoom 150%–200%**) tanpa teks terpotong (*clipping*).
- Sediakan atribut ARIA (`aria-live="polite"` untuk notifikasi sukses/toast, `aria-invalid="true"` dan `aria-describedby` untuk pesan error validasi form).

---

## 3. Rekomendasi Gaya Font (Typography System)

Tipografi ERP bukan untuk estetika dekoratif, melainkan untuk **keterbacaan mikro (*micro-legibility*)** dan **kecepatan pemindaian angka**.

### A. Pilihan Font yang Direkomendasikan

| Peran | Rekomendasi Utama | Alternatif Sangat Baik | Alasan Pemilihan |
| :--- | :--- | :--- | :--- |
| **UI & Body (Sans-Serif)** | **Inter** atau **IBM Plex Sans** | **72** *(font resmi open-source SAP Fiori)*, **Source Sans 3** | *x-height* tinggi, bukaan huruf (*open counters*) jelas, membedakan `I`, `l`, `1`, sangat tajam di ukuran `12px–14px`. |
| **Angka Kode & ID (Monospace)** | **JetBrains Mono** atau **IBM Plex Mono** | **Roboto Mono**, **Fira Code** *(nonaktifkan ligature)* | Memiliki *slashed zero* (`0` vs `O`) untuk mencegah kesalahan baca pada Nomor PO, SKU, Batch Number, GL Account, dan Serial Number. |

### B. Aturan Wajib untuk Angka Keuangan & Tabel
Selalu terapkan properti CSS berikut pada seluruh sel tabel angka, kartu KPI, dan laporan keuangan:

```css
.erp-numeric {
  font-variant-numeric: tabular-nums lining-nums;
  text-align: right;
  white-space: nowrap;
}

.erp-code {
  font-family: 'IBM Plex Mono', 'JetBrains Mono', ui-monospace, monospace;
  font-feature-settings: "zero" 1; /* Slashed zero */
}
```
> **Mengapa `tabular-nums` krusial?** Memastikan lebar setiap digit (`0`–`9`) identik sehingga pemisah ribuan (`.`) dan desimal (`,`) selalu sejajar lurus secara vertikal pada kolom Debit, Kredit, dan Total.

### C. Skala Tipografi (Type Scale) ERP

| Level / Elemen | Ukuran (`px` / `rem`) | Weight | Line Height | Letter Spacing | Penggunaan |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Page Title** | `22px` (`1.375rem`) | `600` (SemiBold) | `1.3` | `-0.015em` | Judul halaman / Nama aplikasi Fiori |
| **KPI Metric Value** | `28px` (`1.75rem`) | `700` (Bold) | `1.15` | `-0.02em` | Angka utama pada KPI Tile / Dashboard |
| **Section Heading** | `16px` (`1rem`) | `600` (SemiBold) | `1.4` | `-0.01em` | Judul tab, grup form, judul kartu |
| **Body / Form Input** | `14px` (`0.875rem`) | `400` (Regular) | `1.5` | `0` | Teks standar, nilai input form, teks modal |
| **Table Cell (Compact)** | `13px` (`0.8125rem`) | `400` / `500` | `1.4` | `0` | Isi sel tabel transaksi padat |
| **Table Header / Label** | `12px` (`0.75rem`) | `600` (SemiBold) | `1.35` | `+0.02em` | Header kolom tabel, label input, badge status |
| **Caption / Helper** | `12px` (`0.75rem`) | `400` (Regular) | `1.4` | `0` | Pesan bantuan form, timestamp audit, catatan kaki |

> **Batas Minimum:** Hindari menggunakan ukuran font di bawah `12px` (`0.75rem`) untuk data operasional demi menjaga kenyamanan mata jangka panjang.

---

## 4. Saran Modul & Fitur Identik dengan SAP S/4HANA

Di **SAP S/4HANA**, berbagai modul klasik telah disederhanakan dan disatukan dalam satu sumber kebenaran (*Single Source of Truth*), terutama melalui konsep **Universal Journal (`ACDOCA`)**, **Business Partner (`BP`)**, dan **Real-Time Analytics**. Berikut adalah daftar modul dan fitur utama yang direkomendasikan untuk arsitektur ERP Anda:

---

### 1. Finance (FI) & Controlling (CO) — *Inti: Universal Journal*
Fondasi yang menyatukan akuntansi finansial (eksternal) dan akuntansi manajemen (internal) dalam satu tabel jurnal terpadu secara *real-time*.

- **General Ledger (FI-GL):** Chart of Accounts (CoA), Jurnal Umum, Jurnal Penyesuaian & Akrual, *Parallel Ledgers* (IFRS / PSAK / Pajak), *Document Splitting*, *Foreign Currency Valuation*, dan Laporan Keuangan *real-time* (Neraca, Laba Rugi, Arus Kas, Trial Balance).
- **Accounts Payable (FI-AP):** Pencatatan tagihan vendor, *Automatic Payment Program* (batch transfer bank), *Down Payment*, *Withholding Tax* (PPh 23/4(2)), dan *Vendor Aging Report*.
- **Accounts Receivable (FI-AR):** Tagihan pelanggan, *Incoming Payment & Clearing*, *Dunning* (pengingat piutang otomatis), *Credit Limit Control*, dan *Customer Aging Report*.
- **Asset Accounting (FI-AA):** Akuisisi aset tetap, penyusutan otomatis (Garis Lurus / Saldo Menurun), transfer antar cabang, revaluasi, dan penghapusan/penjualan aset (*Retirement*).
- **Bank & Cash Management (TRM / FSCM):** Rekonsiliasi rekening koran otomatis (*Electronic Bank Statement*), *Cash Flow Forecasting*, dan manajemen likuiditas multi-bank.
- **Controlling & Margin Analysis (CO):**
  - *Cost Center Accounting (CCA):* Anggaran dan realisasi biaya per departemen.
  - *Profit Center Accounting (PCA):* Laba rugi per unit bisnis/cabang.
  - *Internal Orders:* Pelacakan biaya event, riset, atau proyek internal sementara.
  - *Product Costing & Material Ledger (CO-PC):* Perhitungan HPP (*Standard Cost* vs *Actual Costing* / *Moving Average*).
  - *Profitability Analysis (CO-PA):* Analisis margin berdasarkan produk, pelanggan, wilayah, dan saluran penjualan.

---

### 2. Sourcing & Procurement (MM — Materials Management)
Mengelola seluruh siklus pengadaan barang/jasa hingga pengelolaan persediaan.

- **Procurement Lifecycle:** *Purchase Requisition* (PR), *Request for Quotation* (RFQ) & perbandingan penawaran vendor, *Purchase Order* (PO), *Outline Agreements* (Kontrak & *Scheduling Agreement*).
- **Inventory Management (IM):** *Goods Receipt* (GR), *Goods Issue* (GI), *Stock Transfer* (antar gudang / antar plant), *Stock Reservation*, *Physical Inventory / Stock Opname*, dan *Consignment Stock*.
- **Logistics Invoice Verification (LIV):** Pencocokan 3 arah otomatis (**3-Way Matching**: PO vs Goods Receipt vs Vendor Invoice) dengan toleransi selisih harga/kuantitas.
- **Supplier Evaluation:** Penilaian performa vendor berdasarkan ketepatan waktu pengiriman, kualitas barang, dan harga.

---

### 3. Sales & Distribution (SD)
Mengelola proses komersial dari penawaran hingga penagihan dan retur pelanggan.

- **Pre-Sales & Sales Order:** *Inquiry*, *Quotation*, *Sales Order* (SO), *Sales Contract*, dan *Scheduling Agreement*.
- **Pricing Engine (Condition Technique):** Skema harga bertingkat (harga dasar, diskon pelanggan, diskon volume, promo, biaya kirim, PPN/PPnBM).
- **Advanced Available-to-Promise (aATP):** Pengecekan ketersediaan stok *real-time* beserta alokasi pesanan prioritas (*Backorder Processing*).
- **Shipping & Delivery:** *Outbound Delivery*, *Picking & Packing*, *Goods Issue* (otomatis memotong stok dan mencatat jurnal HPP), surat jalan (*Delivery Note*).
- **Billing & Returns:** Pembuatan Faktur Penjualan (*Invoice*), integrasi Faktur Pajak, *Credit Memo*, *Debit Memo*, dan manajemen retur barang (*RMA*).

---

### 4. Supply Chain & Extended Warehouse Management (EWM & TM)
Untuk operasional logistik dan gudang bervolume tinggi.

- **Warehouse Structure:** Manajemen hingga level *Storage Type*, *Section*, dan *Storage Bin* (rak spesifik).
- **Inbound & Outbound Strategies:** Aturan *Putaway* otomatis dan strategi *Picking* (**FIFO, FEFO, LIFO**).
- **Traceability:** Manajemen **Batch/Lot Number**, tanggal kedaluwarsa (*Shelf-Life Expiration Date*), dan **Serial Number**.
- **RF / Barcode & Mobile Scanning:** Antarmuka khusus *handheld scanner* untuk penerimaan, pemindahan rak, *picking*, dan *cycle counting*.
- **Transportation Management (TM):** Manajemen pengiriman, penggabungan muatan (*Freight Order*), perhitungan ongkos angkut, dan pelacakan armada/kurir.

---

### 5. Manufacturing / Production Planning (PP)
Untuk perusahaan manufaktur atau perakitan (*discrete* maupun *process manufacturing*).

- **Master Data Produksi:** *Bill of Materials* (BOM / resep material multi-level), *Work Centers* (mesin/lini produksi), dan *Routings* (tahapan operasi & standar waktu).
- **MRP Live (Material Requirements Planning):** Perhitungan kebutuhan material dan jadwal produksi secara otomatis berdasarkan *Sales Order*, *Forecast*, stok saat ini, dan *lead time* pembelian.
- **Production Execution:** Konversi *Planned Order* menjadi *Production Order*, pengambilan bahan baku ke lantai produksi, pencatatan hasil produksi & *scrap* (*Order Confirmation*), serta penyelesaian barang jadi ke gudang.
- **Capacity Planning:** Penyeimbangan beban kerja mesin dan tenaga kerja (*Capacity Leveling*).

---

### 6. Quality Management (QM)
Memastikan standar mutu di seluruh rantai pasok.

- **Inspection Planning:** Penentuan parameter uji mutu untuk material masuk (pembelian), selama produksi (*in-process*), dan sebelum pengiriman.
- **Inspection Lots & Usage Decision:** Karantina otomatis stok baru (*Quality Inspection Stock*), input hasil pengujian, dan keputusan (*Release to Unrestricted*, *Return to Vendor*, atau *Scrap*).
- **Quality Notifications:** Pencatatan keluhan pelanggan/vendor dan tindakan perbaikan (**CAPA** — *Corrective and Preventive Action*).

---

### 7. Enterprise Asset Management / Plant Maintenance (EAM / PM)
Pemeliharaan mesin pabrik, armada, gedung, dan peralatan operasional.

- **Technical Objects:** Struktur *Functional Location* dan *Equipment Master* (riwayat perbaikan tiap mesin).
- **Maintenance Planning:** Jadwal pemeliharaan preventif berbasis waktu (bulanan) atau berbasis penggunaan (*counter/km/jam mesin*).
- **Maintenance Order:** Laporan kerusakan (*Notification*), surat perintah kerja teknisi (*Work Order*), integrasi pengambilan suku cadang dari modul MM, dan analitik **MTBF / MTTR**.

---

### 8. Human Capital Management (HCM)
Pengelolaan siklus hidup karyawan (setara SAP HCM / SuccessFactors).

- **Organizational & Employee Master:** Struktur organisasi, posisi, profil karyawan, kontrak kerja, dan dokumen personalia.
- **Time & Attendance:** Manajemen shift, integrasi mesin absensi/biometrik, lembur, dan pengajuan cuti/izin.
- **Payroll & Compliance:** Penggajian otomatis, tunjangan, potongan, kalkulasi pajak penghasilan (misal PPh 21) & jaminan sosial (BPJS), serta integrasi langsung jurnal gaji ke modul FI-GL.
- **Travel & Expense Management:** Pengajuan dinas dan *reimbursement* berbasis persetujuan berjenjang.

---

### 9. Project System (PS) / Enterprise Project Management
Untuk bisnis berbasis proyek (konstruksi, EPC, konsultan, IT, atau proyek CapEx internal).

- **Work Breakdown Structure (WBS):** Pemecahan proyek menjadi hierarki tugas dan pusat biaya.
- **Project Budgeting & Availability Control:** Peringatan atau pemblokiran otomatis jika PR/PO proyek melebihi anggaran WBS.
- **Milestone & Project Billing:** Penagihan bertahap berdasarkan progres (*Percentage of Completion* / termin).

---

### 10. Fondasi Lintas Modul (Cross-Application & Platform — Identik S/4HANA)
Fitur arsitektur ini adalah pembeda utama antara aplikasi bisnis biasa dengan ERP setara SAP S/4HANA:

| Fitur Fondasi | Padanan SAP S/4HANA | Fungsi Utama |
| :--- | :--- | :--- |
| **Business Partner (BP)** | `BP` Transaction | Satu entitas master terpadu yang bisa berperan sebagai Pelanggan, Vendor, Karyawan, atau Bank sekaligus (menghilangkan duplikasi data). |
| **Command Bar & App Finder** | SAP Fiori Launchpad + T-Code | Pencarian cepat transaksi/modul lewat kode pendek (misal `VA01`, `ME21N`, `FB50`) atau kata kunci. |
| **Flexible Approval Workflow** | SAP Flexible Workflow | Mesin persetujuan dinamis berbasis nominal, departemen, atau jenis dokumen (PR, PO, Jurnal, Cuti) dengan notifikasi dan delegasi. |
| **Document Flow (End-to-End)** | SAP Document Flow | Visualisasi rantai dokumen yang saling terhubung (misal: `Quotation → Sales Order → Delivery → Billing → Payment → Journal Entry`). |
| **RBAC & Segregation of Duties** | `PFCG` / SAP GRC | Kontrol akses granular hingga level objek/field, perusahaan (*Company Code*), gudang (*Plant*), serta pencegahan konflik wewenang (pembuat PO tidak boleh menyetujui PO sendiri). |
| **Audit Trail & Change Logs** | Change Documents (`CDHDR`/`CDPOS`) | Pencatatan permanen siapa, kapan, nilai lama, dan nilai baru untuk setiap perubahan data master maupun transaksi. |
| **Multi-Entity & Multi-Currency** | Company Code / Parallel Currency | Mendukung banyak anak perusahaan dalam satu sistem, kurs otomatis, dan konsolidasi laporan lintas mata uang. |
| **Embedded Real-Time Analytics** | SAP Fiori Overview Pages | Dashboard KPI operasional yang langsung membaca data transaksi secara *real-time* dengan kemampuan *drill-down* hingga ke nomor dokumen sumber. |

---

### 11. Peta Integrasi Proses Bisnis Inti (End-to-End Flows)

Pastikan modul-modul di atas terhubung otomatis pada 5 alur bisnis utama ERP berikut:

1. **Procure-to-Pay (P2P):** `PR (MM) → PO (MM) → Goods Receipt (MM/EWM + Jurnal Otomatis FI) → Invoice Verification (MM/FI-AP) → Payment (FI-AP/Bank)`
2. **Order-to-Cash (O2C):** `Quotation (SD) → Sales Order & aATP (SD) → Outbound Delivery & Picking (EWM/SD + Jurnal HPP FI) → Billing (SD/FI-AR) → Incoming Payment (FI-AR)`
3. **Plan-to-Produce (P2M):** `Demand/SO → MRP Live (PP) → Production Order (PP) → Material Issue (MM) → Quality Inspection (QM) → Goods Receipt Finished Goods (MM/CO-PC)`
4. **Record-to-Report (R2R):** `Jurnal Otomatis Lintas Modul → Rekonsiliasi & Akrual (FI-GL) → Depresiasi Aset (FI-AA) → Period-End Closing → Laporan Keuangan & Margin Analysis (FI/CO)`
5. **Hire-to-Retire (H2R):** `Rekrutmen & Onboarding (HCM) → Absensi & Cuti → Payroll Run → Jurnal Beban Gaji Otomatis (FI-GL/CO) → Offboarding`
