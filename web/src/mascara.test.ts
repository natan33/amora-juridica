import { describe, expect, it } from "vitest";
import { completo, mascarar, soDigitos } from "./mascara";

describe("máscara CNJ", () => {
  it("formata 20 dígitos", () => {
    expect(mascarar("00008323520184013202")).toBe("0000832-35.2018.4.01.3202");
  });
  it("formata enquanto digita", () => {
    expect(mascarar("0000832")).toBe("0000832");
    expect(mascarar("000083235")).toBe("0000832-35");
    expect(mascarar("0000832352018")).toBe("0000832-35.2018");
  });
  it("ignora letras e corta o excesso", () => {
    expect(soDigitos("abc0000832-35.2018.4.01.3202999")).toHaveLength(20);
  });
  it("completo só com 20 dígitos", () => {
    expect(completo("0000832-35.2018.4.01.3202")).toBe(true);
    expect(completo("0000832")).toBe(false);
  });
});
