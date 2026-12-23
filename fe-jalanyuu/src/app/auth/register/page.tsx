"use client";

import React, { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { IconArrowLeft, IconMap2 } from "@tabler/icons-react";
import { useApp } from "@/components/providers/AppProviders";
import { registerRequest } from "@/lib/api";

export default function RegisterPage() {
  const router = useRouter();
  const { loginAsUser, showToast } = useApp();
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    try {
      const res = await registerRequest(name, email, password);
      loginAsUser(res.user, res.token);
      router.push("/");
    } catch {
      loginAsUser({
        id: Date.now(),
        name,
        email,
        role: "user",
        level: 1,
        level_name: "NewBee",
        saved_count: 0,
      });
      showToast("Akun NewBee berhasil dibuat (mode demo).");
      router.push("/");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen flex items-center justify-center bg-[var(--bg-canvas)] px-4 py-10">
      <div className="w-full max-w-md rounded-3xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-7 shadow-2xl">
        <Link
          href="/"
          className="inline-flex items-center gap-1.5 text-xs font-bold text-[var(--text-secondary)] hover:text-[#F75726]"
        >
          <IconArrowLeft size={14} /> Kembali ke Peta
        </Link>

        <div className="mt-5 flex items-center gap-2.5">
          <div className="flex h-10 w-10 items-center justify-center rounded-xl bg-[#F75726] text-white">
            <IconMap2 size={22} />
          </div>
          <div>
            <h1 className="text-xl font-extrabold">Daftar Akun Baru</h1>
            <p className="text-xs text-[var(--text-secondary)]">
              Mulai petualangan dari Level 1 (NewBee)
            </p>
          </div>
        </div>

        <form onSubmit={handleSubmit} className="mt-6 space-y-4">
          <div>
            <label className="block text-xs font-bold mb-1">Nama Lengkap</label>
            <input
              type="text"
              required
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="Nadia Pratama"
              className="h-11 w-full rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-elevated)] px-3.5 text-sm focus:border-[#F75726] focus:outline-none"
            />
          </div>

          <div>
            <label className="block text-xs font-bold mb-1">Email</label>
            <input
              type="email"
              required
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="nama@email.com"
              className="h-11 w-full rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-elevated)] px-3.5 text-sm focus:border-[#F75726] focus:outline-none"
            />
          </div>

          <div>
            <label className="block text-xs font-bold mb-1">Kata Sandi</label>
            <input
              type="password"
              required
              minLength={6}
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="Minimal 6 karakter"
              className="h-11 w-full rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-elevated)] px-3.5 text-sm focus:border-[#F75726] focus:outline-none"
            />
          </div>

          <button
            type="submit"
            disabled={loading}
            className="w-full rounded-xl bg-[#F75726] py-3 text-sm font-bold text-white hover:opacity-95 disabled:opacity-60 cursor-pointer"
          >
            {loading ? "Mendaftarkan..." : "Daftar Sekarang"}
          </button>
        </form>

        <p className="mt-5 text-center text-xs text-[var(--text-secondary)]">
          Sudah punya akun?{" "}
          <Link
            href="/auth/login"
            className="font-bold text-[#F75726] hover:underline"
          >
            Masuk di sini
          </Link>
        </p>
      </div>
    </div>
  );
}
