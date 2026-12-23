"use client";

import React, { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { IconArrowLeft, IconMap2 } from "@tabler/icons-react";
import { useApp } from "@/components/providers/AppProviders";
import { loginRequest } from "@/lib/api";
import { DUMMY_ACCOUNTS } from "@/lib/dummy-accounts";

export default function LoginPage() {
  const router = useRouter();
  const { loginAsUser, showToast } = useApp();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);
    try {
      const res = await loginRequest(email, password);
      loginAsUser(res.user, res.token);
      router.push("/");
    } catch {
      // Demo fallback login when backend is offline
      loginAsUser({
        id: 2,
        name: email.split("@")[0] || "Traveler JalanYuuu",
        email,
        role: email.includes("admin")
          ? "admin"
          : email.includes("owner")
          ? "owner"
          : "user",
        level: 2,
        level_name: "Looker",
        saved_count: 46,
      });
      showToast("Masuk dalam mode demo lokal.");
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
            <h1 className="text-xl font-extrabold">Masuk JalanYuuu</h1>
            <p className="text-xs text-[var(--text-secondary)]">
              Explore Anywhere, Easily
            </p>
          </div>
        </div>

        <div className="mt-5">
          <label
            htmlFor="dummy-account-select"
            className="block text-xs font-bold mb-1"
          >
            Pilih Akun Dummy (Uji Cepat)
          </label>
          <select
            id="dummy-account-select"
            defaultValue=""
            onChange={(e) => {
              const found = DUMMY_ACCOUNTS.find((a) => a.id === e.target.value);
              if (found?.email && found?.password) {
                setEmail(found.email);
                setPassword(found.password);
              }
            }}
            className="h-10 w-full rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-elevated)] px-3 text-xs font-semibold text-[var(--text-primary)] focus:border-[#F75726] focus:outline-none"
          >
            <option value="" disabled>
              -- Pilih Level / Role Akun Dummy --
            </option>
            {DUMMY_ACCOUNTS.filter((a) => a.email).map((acc) => (
              <option key={acc.id} value={acc.id}>
                {acc.badge} — {acc.label} ({acc.email})
              </option>
            ))}
          </select>
        </div>

        <form onSubmit={handleSubmit} className="mt-4 space-y-4">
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
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="••••••••"
              className="h-11 w-full rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-elevated)] px-3.5 text-sm focus:border-[#F75726] focus:outline-none"
            />
          </div>

          <button
            type="submit"
            disabled={loading}
            className="w-full rounded-xl bg-[#F75726] py-3 text-sm font-bold text-white hover:opacity-95 disabled:opacity-60 cursor-pointer"
          >
            {loading ? "Memproses..." : "Masuk"}
          </button>
        </form>

        <p className="mt-5 text-center text-xs text-[var(--text-secondary)]">
          Belum punya akun?{" "}
          <Link
            href="/auth/register"
            className="font-bold text-[#F75726] hover:underline"
          >
            Daftar sebagai NewBee
          </Link>
        </p>
      </div>
    </div>
  );
}
