import '@testing-library/jest-dom/vitest'
import { afterEach } from 'vitest'
import { cleanup } from '@testing-library/react'

// Testing Library only auto-unmounts when Vitest globals are enabled;
// do it explicitly so each test starts with an empty DOM.
afterEach(cleanup)
