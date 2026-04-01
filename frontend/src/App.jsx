import React, { useEffect, useMemo, useState } from "react";
import "./index.css";

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || "http://localhost:8080";

async function request(path, options = {}) {
    const response = await fetch(`${API_BASE_URL}${path}`, {
        headers: {
            "Content-Type": "application/json",
            ...(options.headers || {}),
        },
        ...options,
    });

    const isJSON = response.headers.get("content-type")?.includes("application/json");
    const data = isJSON ? await response.json() : null;

    if (!response.ok) {
        throw new Error(data?.error || "Request failed");
    }

    return data;
}

function normalizePackInputs(values) {
    return values
        .map((value) => value.trim())
        .filter((value) => value !== "" && value !== "0")
        .map((value) => Number(value));
}

export default function App() {
    const [packInputs, setPackInputs] = useState(["", "", ""]);
    const [items, setItems] = useState("263");
    const [result, setResult] = useState(null);
    const [loadingPackSizes, setLoadingPackSizes] = useState(true);
    const [submittingPackSizes, setSubmittingPackSizes] = useState(false);
    const [calculating, setCalculating] = useState(false);
    const [error, setError] = useState("");
    const [success, setSuccess] = useState("");

    useEffect(() => {
        void loadPackSizes();
    }, []);

    async function loadPackSizes() {
        try {
            setLoadingPackSizes(true);
            setError("");

            const data = await request("/api/v1/pack-sizes");
            const sizes = Array.isArray(data.pack_sizes) ? data.pack_sizes : [];
            setPackInputs(sizes.length > 0 ? sizes.map(String) : ["", "", ""]);
        } catch (err) {
            setError(err.message || "Failed to load pack sizes");
        } finally {
            setLoadingPackSizes(false);
        }
    }

    function handlePackInputChange(index, value) {
        setPackInputs((current) => {
            const next = current.map((item, i) => (i === index ? value : item));

            if (value.trim() === "0") {
                const removed = next.filter((_, i) => i !== index);
                return removed.length > 0 ? removed : [""];
            }

            return next;
        });
    }

    function handlePackInputBlur(index) {
        setPackInputs((current) => {
            if ((current[index] || "").trim() !== "0") {
                return current;
            }

            const next = current.filter((_, i) => i !== index);
            return next.length > 0 ? next : [""];
        });
    }

    function addPackInputRow() {
        setPackInputs((current) => [...current, ""]);
    }

    function removePackInputRow(index) {
        setPackInputs((current) => {
            const next = current.filter((_, i) => i !== index);
            return next.length > 0 ? next : [""];
        });
    }

    async function handleSubmitPackSizes(event) {
        event.preventDefault();

        try {
            setSubmittingPackSizes(true);
            setError("");
            setSuccess("");

            const normalized = normalizePackInputs(packInputs);

            if (normalized.length === 0) {
                throw new Error("Please provide at least one pack size");
            }

            if (normalized.some((value) => !Number.isInteger(value) || value <= 0)) {
                throw new Error("Pack sizes must be positive integers");
            }

            const data = await request("/api/v1/pack-sizes", {
                method: "PUT",
                body: JSON.stringify({ pack_sizes: normalized }),
            });

            const sizes = Array.isArray(data.pack_sizes) ? data.pack_sizes : [];
            setPackInputs(sizes.length > 0 ? [...sizes.map(String), ""] : [""]);
            setSuccess("Pack sizes updated successfully");
            setResult(null);
        } catch (err) {
            setError(err.message || "Failed to update pack sizes");
        } finally {
            setSubmittingPackSizes(false);
        }
    }

    async function handleCalculate(event) {
        event.preventDefault();

        try {
            setCalculating(true);
            setError("");
            setSuccess("");
            setResult(null);

            const normalizedItems = Number(items);
            if (!Number.isInteger(normalizedItems) || normalizedItems <= 0) {
                throw new Error("Items must be a positive integer");
            }

            const data = await request("/api/v1/calculate", {
                method: "POST",
                body: JSON.stringify({ items: normalizedItems }),
            });

            setResult(data);
        } catch (err) {
            setError(err.message || "Failed to calculate packs");
        } finally {
            setCalculating(false);
        }
    }

    const visiblePackRows = useMemo(() => {
        return packInputs.length === 0 ? [""] : packInputs;
    }, [packInputs]);

    return (
        <div className="app">
            <div className="app__container">
                <h1 className="app__title">Order Packs Calculator</h1>

                {(error || success) && (
                    <div className="alerts">
                        {error && <div className="alert alert--error">{error}</div>}
                        {success && <div className="alert alert--success">{success}</div>}
                    </div>
                )}

                <section className="section section--narrow">
                    <div className="card">
                        <div className="card__header">Pack Sizes</div>

                        <form onSubmit={handleSubmitPackSizes}>
                            <div>
                                {visiblePackRows.map((value, index) => (
                                    <div key={index} className="pack-row">
                                        <input
                                            type="number"
                                            min="0"
                                            step="1"
                                            value={value}
                                            onChange={(event) => handlePackInputChange(index, event.target.value)}
                                            onBlur={() => handlePackInputBlur(index)}
                                            placeholder="Pack size"
                                            className="input input--pack"
                                            disabled={loadingPackSizes || submittingPackSizes}
                                        />

                                        <span className="pack-row__hint">Enter 0 to remove</span>

                                        <button
                                            type="button"
                                            onClick={() => removePackInputRow(index)}
                                            className="button button--secondary button--small"
                                            disabled={loadingPackSizes || submittingPackSizes}
                                        >
                                            Remove
                                        </button>
                                    </div>
                                ))}
                            </div>

                            <div className="actions">
                                <button
                                    type="button"
                                    onClick={addPackInputRow}
                                    className="button button--muted"
                                    disabled={loadingPackSizes || submittingPackSizes}
                                >
                                    Add new pack size input
                                </button>

                                <button
                                    type="submit"
                                    className="button button--primary"
                                    disabled={loadingPackSizes || submittingPackSizes}
                                >
                                    {submittingPackSizes ? "Saving..." : "Submit pack sizes change"}
                                </button>
                            </div>
                        </form>
                    </div>
                </section>

                <section className="section section--narrow">
                    <h2 className="section__title">Calculate packs for order</h2>

                    <form onSubmit={handleCalculate} className="calculate-form">
                        <label htmlFor="items" className="calculate-form__label">
                            Items:
                        </label>

                        <input
                            id="items"
                            type="number"
                            min="1"
                            step="1"
                            value={items}
                            onChange={(event) => setItems(event.target.value)}
                            className="input input--items"
                            disabled={calculating}
                        />

                        <button
                            type="submit"
                            className="button button--primary button--large"
                            disabled={calculating}
                        >
                            {calculating ? "Calculating..." : "Calculate"}
                        </button>
                    </form>

                    <div className="table-card">
                        <table className="result-table">
                            <thead>
                            <tr>
                                <th>Pack</th>
                                <th>Quantity</th>
                            </tr>
                            </thead>

                            <tbody>
                            {result?.breakdown?.length ? (
                                result.breakdown.map((item) => (
                                    <tr key={item.size}>
                                        <td>{item.size}</td>
                                        <td>{item.quantity}</td>
                                    </tr>
                                ))
                            ) : (
                                <tr>
                                    <td colSpan={2} className="result-table__empty">
                                        No calculation yet
                                    </td>
                                </tr>
                            )}
                            </tbody>
                        </table>
                    </div>

                    {result && (
                        <div className="summary-grid">
                            <div className="summary-grid__item">
                                <span className="summary-grid__label">Requested items:</span>
                                <span>{result.requested_items}</span>
                            </div>

                            <div className="summary-grid__item">
                                <span className="summary-grid__label">Total shipped:</span>
                                <span>{result.total_items_shipped}</span>
                            </div>

                            <div className="summary-grid__item">
                                <span className="summary-grid__label">Overfill:</span>
                                <span>{result.overfill}</span>
                            </div>

                            <div className="summary-grid__item">
                                <span className="summary-grid__label">Total packs:</span>
                                <span>{result.total_packs}</span>
                            </div>
                        </div>
                    )}
                </section>
            </div>
        </div>
    );
}