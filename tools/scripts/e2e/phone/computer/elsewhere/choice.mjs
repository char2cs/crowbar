import { Computer } from '../computer.mjs'
import { DockerComputer } from './docker-computer.mjs'
import { SshComputer } from './ssh-computer.mjs'

export const HERE = 'here'
export const DOCKER = 'docker'

export function computerOn(place) {
  if (place === HERE) return new Computer()
  if (place === DOCKER) return new DockerComputer()
  return new SshComputer(place)
}
