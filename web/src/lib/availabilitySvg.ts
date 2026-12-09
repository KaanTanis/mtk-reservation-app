import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import AvailabilityPicture from '../components/AvailabilityPicture'
import type { Input } from './availability'

// Kept apart from availability.ts so react-dom/server is only downloaded when a picture is made.
export function availabilitySvg(input: Input): string {
  return renderToStaticMarkup(createElement(AvailabilityPicture, input))
}
