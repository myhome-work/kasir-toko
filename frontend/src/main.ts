import "./style.css";

interface Barang {
  id: number;
  nama: string;
  harga: number;
  stok: number;
}

interface Transaksi {
  id: number;
  barang_id: number;
  nama_barang: string;
  jumlah: number;
  total_harga: number;
}

const tabelBarang = document.getElementById("tabel-barang") as HTMLTableSectionElement;
const tabelTransaksi = document.getElementById("tabel-transaksi") as HTMLTableSectionElement;
const formBarang = document.getElementById("form-barang") as HTMLFormElement;
const formTransaksi = document.getElementById("form-transaksi") as HTMLFormElement;

let daftarBarang: Barang[] = [];

async function loadBarang(): Promise<void> {
  const res = await fetch("/barang");
  const data: Barang[] | null = await res.json();
  daftarBarang = data ?? [];
  tabelBarang.innerHTML = daftarBarang
    .map(
      (b) => `<tr>
        <td>${b.id}</td>
        <td>${b.nama}</td>
        <td>Rp ${b.harga.toLocaleString("id-ID")}</td>
        <td>${b.stok}</td>
        <td>
          <button type="button" class="btn-edit" data-id="${b.id}">Edit</button>
          <button type="button" class="btn-hapus" data-id="${b.id}">Hapus</button>
        </td>
      </tr>`
    )
    .join("");
}

async function loadTransaksi(): Promise<void> {
  const res = await fetch("/transaksi");
  const data: Transaksi[] | null = await res.json();
  tabelTransaksi.innerHTML = (data ?? [])
    .map(
      (t) => `<tr>
        <td>${t.id}</td>
        <td>${t.nama_barang}</td>
        <td>${t.jumlah}</td>
        <td>Rp ${t.total_harga.toLocaleString("id-ID")}</td>
      </tr>`
    )
    .join("");
}

tabelBarang.addEventListener("click", async (e) => {
  const target = e.target as HTMLElement;
  const id = Number(target.dataset.id);
  if (!id) return;

  if (target.classList.contains("btn-edit")) {
    const barang = daftarBarang.find((b) => b.id === id);
    if (!barang) return;

    const nama = prompt("Nama barang:", barang.nama);
    if (nama === null) return;
    const hargaStr = prompt("Harga:", String(barang.harga));
    if (hargaStr === null) return;
    const stokStr = prompt("Stok:", String(barang.stok));
    if (stokStr === null) return;

    const res = await fetch(`/barang?id=${id}`, {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        nama: nama.trim(),
        harga: Number(hargaStr),
        stok: Number(stokStr),
      }),
    });

    if (!res.ok) {
      alert(await res.text());
      return;
    }

    await loadBarang();
  }

  if (target.classList.contains("btn-hapus")) {
    if (!confirm(`Hapus barang ID ${id}?`)) return;

    const res = await fetch(`/barang?id=${id}`, {
      method: "DELETE",
    });

    if (!res.ok) {
      alert(await res.text());
      return;
    }

    await loadBarang();
  }
});

formBarang.addEventListener("submit", async (e) => {
  e.preventDefault();
  const nama = (document.getElementById("nama") as HTMLInputElement).value;
  const harga = Number((document.getElementById("harga") as HTMLInputElement).value);
  const stok = Number((document.getElementById("stok") as HTMLInputElement).value);

  const res = await fetch("/barang", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ nama, harga, stok }),
  });

  if (!res.ok) {
    alert(await res.text());
    return;
  }

  formBarang.reset();
  await loadBarang();
});

formTransaksi.addEventListener("submit", async (e) => {
  e.preventDefault();
  const barang_id = Number((document.getElementById("barang-id") as HTMLInputElement).value);
  const jumlah = Number((document.getElementById("jumlah") as HTMLInputElement).value);

  const res = await fetch("/transaksi", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ barang_id, jumlah }),
  });

  if (!res.ok) {
    alert(await res.text());
    return;
  }

  formTransaksi.reset();
  await loadBarang();
  await loadTransaksi();
});

loadBarang();
loadTransaksi();
